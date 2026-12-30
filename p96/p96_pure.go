package p96

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p86"
	"math"
	"unsafe"
)

func Fn591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, dU, dV, dW, dX, dY, w, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var f, u, c, O, P, B, Q, cb, C, d8, d9, ea, eb, ec, ed, ee int32
	var h, ef, eg, cc, cd, t, eh, ei, ce, cf, R, S, bc, ej, an, bd int32
	var be, ek, cg, el, em, ch, en, ci, eo, ao, bf, cj, ck, ep, H, bg int32
	var cl, eq, bh, bi, bj, cm, ap, bk, x, bl, i, g, e, er, cn, co int32
	var cp, bm, bn, es, et, cq, eu, cr, aq, d, ev, bo, T, ew, cs, ct int32
	var bp, ex, ey, ez, cu, A, eA, bq, eB, eC, eD, eE, eF, br, eG, eH int32
	var eI, v, cv, cw, eJ, eK, eL, eM, eN, eO, eP, U, eQ, eR, cx, ar int32
	var I, eS, eT, eU, V, eV, cy, eW, cz, eX, eY, bs, eZ, W, e0, cA int32
	var e1, cB, e2, bt, e3, as, e4, e5, e6, cC, e7, e8, cD, at, cE, e9 int32
	var fa, fb, cF, fc, au, av, aw, fd, fe, ff, fg, fh, fi, bu, fj, fk int32
	var fl, cG, fm, ax, fn, cH, ay, fo, cI, cJ, fp, fq, cK, bv, az, aA int32
	var X, fr, cL, fs, ft, fu, fv, fw, aB, fx, fy, fz, fA, D, bw, bx int32
	var cM, fB, fC, fD, fE, fF, fG, fH, cN, fI, fJ, fK, fL, cO, fM, Y int32
	var fN, cP, fO, fP, fQ, by, fR, cQ, fS, fT, aC, aD, fU, cR, fV, fW int32
	var cS, fX, fY, fZ, f0, f1, f2, f3, aE, f4, f5, f6, aF, f7, bz, f8 int32
	var cT, bA, bB, f9, aG, ga, bC, cU, cV, gb, gc, cW, aH, aI, aJ, gd int32
	var cX, ge, gf, gg, gh, gi, aK, gj, gk, gl, gm, E, bD, bE, cY, gn int32
	var gp, gq, gr, gs, gt, gu, cZ, gv, gw, gx, gy, c0, gz, Z, gA, c1 int32
	var gB, gC, gD, bF, gE, c2, gF, gG, aL, aM, gH, c3, gI, gJ, c4, gK int32
	var gL, gM, gN, gO, gP, gQ, aN, gR, gS, gT, aO, gU, aP, gV, c5, c6 int32
	var c7, c8, gW, bG, c9, da, gX, gY, db, aQ, aR, aS, gZ, bH, g0, g1 int32
	var g2, g3, g4, aT, g5, g6, g7, g8, F, bI, bJ, dc, g9, ha, hb, hc int32
	var hd, he, hf, dd, hg, hh, hi, hj, de, hk, aa, hl, df, hm, hn, ho int32
	var bK, hp, dg, hq, hr, aU, aV, hs, dh, ht, hu, di, hv, hw, hx, hy int32
	var hz, hA, hB, aW, hC, hD, hE, aX, hF, aY, hG, bL, dj, dk, hH, hI int32
	var dl, aZ, bM, bN, hJ, bO, hK, hL, hM, hN, hO, a0, hP, hQ, hR, hS int32
	var G, bP, bQ, dm, hT, hU, hV, hW, hX, hY, hZ, dn, h0, h1, h2, h3 int32
	var do, h4, ab, h5, dp, h6, h7, h8, bR, h9, dq, ia, ib, a1, a2, ic int32
	var dr, id, ie, ds, ig, ih, ii, ij, ik, il, im, a3, in, io, ip, a4 int32
	var iq, dt, a5, ac, ad, ir, du, is, it, a6, bS, iu, iv, iw, ix, iy int32
	var iz, iA, iB, a7, iC, iD, iE, iF, iG, iH, iI, bT, iJ, dv, iK, iL int32
	var bU, iM, dw, iN, iO, dx, dy, iP, iQ, iR, iS, iT, dz, iU, iV, iW int32
	var iX, iY, iZ, i0, J, K, ae, af, i1, i2, dA, a8, dB, dC, i3, dD int32
	var i4, i5, i6, i7, i8, dE, i9, ja, L, dF, jb, jc, jd, je, jf, jg int32
	var jh, bV, ji, jj, jk, a9, jl, dG, jm, jn, dH, jo, jp, bW, jq, jr int32
	var dI, js, jt, dJ, dK, ju, jv, jw, jx, jy, jz, dL, jA, jB, jC, jD int32
	var jE, dM, dN, bX, dO, dP, jF, ag, ah, N, ai, aj, ak, al, am, jG int32
	var jH, jI, ba, bY, bZ, b0, b1, b2, b3, b4, jJ, jK, jL, jM, jN, jO int32
	var b5, jP, jQ, jR, bb, b6, b7, jS, jT, jU, jV, jW, jX, jY, b8, jZ int32
	var dQ, j0, j1, b9, j2, dR, j3, j4, dS, dT, j5, j6, j7, j8, j9, ka int32
	var ca, kb, kc, kd, ke, kf, j, k, l, n, o, p, q, r, s, kg int32
	var kh, ki, kj, kk, kl, y, km, kn, ko int32
	_ = jr
	z = 0
	dU = m.G1
	if dU == 2 {
		goto r
	}
	f = l0
	u = l1
	c = l2
	O = z
	P = z
	B = z
	Q = z
	cb = z
	C = z
s:
	d8 = m.G1
	if d8 == 2 {
		goto t
	}
	h = z
u:
	ef = m.G1
	if ef == 0 {
		goto v
	}
	cd = z
	t = cb
w:
	eh = m.G1
	if eh == 0 {
		goto x
	}
	R = O
	S = P
	bc = Q
y:
	ej = m.G1
	if ej == 0 {
		goto z
	}
	be = bc
A:
	ek = m.G1
	cg = 0
	if base.B2i32(ek == cg)|base.B2i32(h == cg) != 0 {
		goto B
	}
C:
	em = m.G1
	if em == 0 {
		goto D
	}
	ch = be
E:
	en = m.G1
	if en == 0 {
		goto F
	}
	ap = f
	bk = u
	x = R
	bl = S
	i = B
	g = ch
	e = C
G:
	er = m.G1
	if er == 0 {
		goto H
	}
	bn = ap
I:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(h == 1) != 0 {
		goto J
	}
	cr = bl
K:
	aq = bn
	d = cr
g:
	ev = m.G1
	if ev == 0 {
		goto L
	}
	bo = aq
	T = bk
M:
	ew = m.G1
	if ew == 0 {
		goto N
	}
	bp = bo
O:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(h == 2) != 0 {
		goto P
	}
	cu = bp
Q:
	A = cu
k:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(h == 3) != 0 {
		goto R
	}
	ax = x
S:
	fn = m.G1
	if fn == 0 {
		goto T
	}
	ay = T
U:
	fo = m.G1
	if fo == 0 {
		goto V
	}
	az = A
	aA = ay
	X = ax
W:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(h == 4) != 0 {
		goto X
	}
	bz = az
Y:
	f8 = m.G1
	if f8 == 0 {
		a5 = bz
		ac = aA
		ad = X
		goto Z
	}
	cT = bz
	bA = aA
	bB = X
aa:
	f9 = m.G1
	if f9 != 0 {
		goto ab
	}
	aG = base.B2i32(d < 0)
ac:
	ga = m.G1
	if ga == 0 {
		goto ad
	}
	aH = aG
	aI = bA
	aJ = bB
ae:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(h == 5) != 0 {
		goto af
	}
	aP = aH
ag:
	gV = m.G1
	if aP != 0 {
		goto ah
	}
	c5 = 1
ai:
	if c5 == 0 {
		J = aP
		K = aI
		ae = c
		af = aJ
		goto h
	}
	c6 = aP
	c7 = aI
	c8 = aJ
aj:
	gW = m.G1
	if gW == 0 {
		goto ak
	}
	aQ = c6
	aR = c7
	aS = c8
al:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(h == 6) != 0 {
		goto am
	}
	aY = aQ
an:
	hG = m.G1
	if hG == 0 {
		goto ao
	}
	aZ = aY
	bM = aR
	bN = aS
ap:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(h == 7) != 0 {
		goto aq
	}
	dt = aZ
ar:
	a5 = dt
	ac = bM
	ad = bN
Z:
	ir = m.G1
	if ir == 0 {
		goto as
	}
	a6 = a5
	bS = c
at:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(h == 8) != 0 {
		goto au
	}
av:
	i0 = m.G1
	if i0 == 0 {
		goto aw
	}
	J = a6
	K = ac
	ae = bS
	af = ad
h:
	i1 = m.G1
	i2 = m.G1
	if i2 != 0 {
		goto ax
	}
	dA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = dA
	dB = base.B2i32(dA == 0)
ay:
	if dB != 0 {
		goto az
	}
	dC = 1
aA:
	if dC != 0 {
		goto aB
	}
aC:
	jE = m.G1
	if jE == 0 {
		goto aD
	}
aE:
	dM = J
	dN = K
	bX = ae
	dO = af
	dP = a8
aF:
	jF = m.G1
	if jF == 0 {
		goto aG
	}
	ag = dM
	ah = dN
	N = bX
	ai = dO
	aj = dP
	ak = i
	al = g
	am = e
i:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(h == 10) != 0 {
		goto aH
	}
aI:
	jI = m.G1
	if jI == 0 {
		goto aJ
	}
	ba = ag
	bY = ah
	bZ = N
	b0 = ai
	b1 = aj
	b2 = ak
	b3 = al
	b4 = am
l:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(h == 11) != 0 {
		goto aK
	}
aL:
	kf = m.G1
	if kf == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 36
	dY = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(w)))
	d0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	d7 = *(*int32)(unsafe.Add(a, uint32(w)+32))
	f = dZ
	u = d0
	c = d1
	O = d2
	P = d3
	B = d7
	Q = d4
	cb = d5
	C = d6
	goto s
a:
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = s
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 4
	kl = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = p
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 36
	m.StepsLeft = b
	return 0
t:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	h = ee
	goto u
v:
	eg = m.G0
	cc = eg - 16
	m.G0 = cc
	cd = base.B2i32(c == 0)
	t = cc
	goto w
x:
	if cd != 0 {
		ag = f
		ah = u
		N = c
		ai = O
		aj = P
		ak = B
		al = Q
		am = C
		goto i
	}
	if c&3 != 0 {
		ag = f
		ah = u
		N = c
		ai = O
		aj = P
		ak = B
		al = Q
		am = C
		goto i
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	if ei&31 != 12 {
		ag = f
		ah = u
		N = c
		ai = O
		aj = P
		ak = B
		al = Q
		am = C
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cf = ce & -2
	R = cf
	S = ce
	bc = cf
	goto y
z:
	an = bc
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == 25612324 {
		ch = an
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(an)+52))
	if bd != 0 {
		an = bd
		goto aN
	}
	be = bd
	goto A
B:
	m.StepsLeft = b - 1
	Fn5076(m, R, 25612324)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		j = f
		k = u
		l = c
		n = R
		o = S
		p = B
		q = be
		r = C
		s = 0
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ci = c + 20
	if S&1 == 0 {
		goto aO
	}
	ao = ci
aP:
	if f <= 0 {
		ba = f
		bY = u
		bZ = c
		b0 = R
		b1 = S
		b2 = B
		b3 = ao
		b4 = C
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bf
	cj = 1
	ck = 2
	if f != cj {
		goto aQ
	}
	H = cj
	bg = ck
aR:
	if uint32(f) <= uint32(H) {
		goto aS
	}
	cl = H << 2
	eq = *(*int32)(unsafe.Add(a, uint32(cl+u)))
	bh = H + 1
	bi = eq
	bj = cl
aT:
	cm = base.B2i32(f != bh)
	if f != bh {
		ba = f
		bY = cm
		bZ = c
		b0 = bi
		b1 = bj
		b2 = bf
		b3 = ao
		b4 = bg
		goto l
	}
	ap = base.B2i32(f != 1)
	bk = cm
	x = bi
	bl = bj
	i = bf
	g = ao
	e = bg
	goto G
aO:
	eo = *(*int32)(unsafe.Add(a, uint32(ci)))
	ao = eo
	goto aP
aQ:
	ep = *(*int32)(unsafe.Add(a, uint32(u)+4))
	H = 2
	bg = ep
	goto aR
aS:
	bh = H
	bi = ck
	bj = H
	goto aT
H:
	if ap == 0 {
		aq = ap
		d = 438
		goto g
	}
	cn = base.B2i32(e != 2)
	if cn == 0 {
		aq = cn
		d = -1
		goto g
	}
	co = 1
	cp = 0
	bm = base.B2i32(e&co == cp)
	if bm == cp {
		aq = bm
		d = e >> (uint(co) % 32)
		goto g
	}
	bn = bm
	goto I
J:
	m.StepsLeft = b - 1
	et = Fn7407(m, e)
	a = m.M
	b = m.StepsLeft
	cq = 1
	eu = m.G1
	if eu == cq {
		j = bn
		k = bk
		l = c
		n = x
		o = bl
		p = i
		q = g
		r = e
		s = cq
		goto a
	}
	cr = et
	goto K
L:
	bo = 0
	T = base.B2i32(x == 2)
	goto M
N:
	if T != 0 {
		A = bo
		goto k
	}
	cs = 0
	ct = base.B2i32(x&1 == cs)
	if ct != cs {
		bp = ct
		goto O
	}
	A = x >> 1
	goto k
P:
	m.StepsLeft = b - 1
	ey = Fn7407(m, x)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		j = bp
		k = T
		l = c
		n = x
		o = d
		p = i
		q = g
		r = e
		s = 2
		goto a
	}
	cu = ey
	goto Q
R:
	bq = 0
	eB = m.G1
	if eB == 2 {
		goto aU
	}
	v = i
	cv = bq
	cw = bq
aV:
	eJ = m.G1
	if eJ == 2 {
		goto aW
	}
	U = bq
aX:
	eQ = m.G1
	if eQ == 0 {
		goto aY
	}
	ar = cv
	I = cw
aZ:
	eS = m.G1
	if eS == 0 {
		goto a0
	}
	V = ar
a1:
	eV = m.G1
	if V != 0 {
		goto a2
	}
	cy = 1
a3:
	if cy != 0 {
		goto a4
	}
	W = V
a5:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(U == 1) != 0 {
		goto a6
	}
	bt = v
a7:
	e3 = m.G1
	if e3 == 0 {
		goto a8
	}
	as = bt
a9:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(U == 2) != 0 {
		goto ba
	}
	cC = as
bb:
	e7 = m.G1
	if e7 == 0 {
		goto bc
	}
	cD = cC
bd:
	at = cD
	cE = W
be:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(U == 3) != 0 {
		goto bf
	}
	cF = at
bg:
	fc = m.G1
	if fc == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fm = m.G1
	if fm == 1 {
		j = A
		k = T
		l = c
		n = x
		o = d
		p = i
		q = g
		r = e
		s = 3
		goto a
	}
	ax = cG
	goto S
aU:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 12
	eF = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(br)))
	eH = *(*int32)(unsafe.Add(a, uint32(br)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(br)+4))
	v = eG
	cv = eI
	cw = eH
	goto aV
b:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = aw
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = au
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = I
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 12
	cG = 0
	goto m
aW:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	U = eP
	goto aX
aY:
	eR = m.G0
	cx = eR - 16
	m.G0 = cx
	ar = base.B2i32(v == 0)
	I = cx
	goto aZ
a0:
	if ar != 0 {
		goto n
	}
	if v&3 != 0 {
		goto n
	}
	eT = *(*int32)(unsafe.Add(a, uint32(v)))
	if eT&31 == 5 {
		at = v
		cE = ar
		goto be
	}
n:
	eU = *(*int32)(unsafe.Add(a, _consts[0]))
	V = eU
	goto a1
a2:
	cy = eV
	goto a3
a4:
	eW = m.G1
	cz = 0
	if base.B2i32(eW == cz)|base.B2i32(U == cz) != 0 {
		goto bi
	}
	bs = V
bj:
	eZ = m.G1
	if eZ == 0 {
		goto bk
	}
bl:
	W = bs
	goto a5
bi:
	m.StepsLeft = b - 1
	eX = Fn9946(m, 25246307, 7)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		au = v
		av = V
		aw = 0
		goto b
	}
	bs = eX
	goto bj
bk:
	*(*int32)(unsafe.Add(a, _consts[0])) = bs
	goto bl
a6:
	cA = 0
	m.StepsLeft = b - 1
	e1 = Fn11015(m, v, W, cA, cA, v)
	a = m.M
	b = m.StepsLeft
	cB = 1
	e2 = m.G1
	if e2 == cB {
		au = v
		av = W
		aw = cB
		goto b
	}
	bt = e1
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bt
	as = I + 12
	goto a9
ba:
	m.StepsLeft = b - 1
	e5 = Fn9568(m, as)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		au = as
		av = W
		aw = 2
		goto b
	}
	cC = e5
	goto bb
bc:
	e8 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cD = e8
	goto bd
bf:
	m.StepsLeft = b - 1
	fa = Fn5397(m, at)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		au = at
		av = cE
		aw = 3
		goto b
	}
	cF = fa
	goto bg
bh:
	m.G0 = I + 16
	cG = cF
	goto m
T:
	cH = t + 12
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(cH))) = ax
	ay = base.B2i32(A&536870912 == 0)
	goto U
V:
	if ay != 0 {
		cT = A
		bA = ay
		bB = ax
		goto aa
	}
	cI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cJ = cI + 16
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+1)))
	if fp&32 != 0 {
		goto bm
	}
	cK = cJ
bn:
	if A&503316480 == 335544320 {
		goto bo
	}
	bv = -536870913
bp:
	az = bv & A
	aA = bv
	X = cK
	goto W
bm:
	fq = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = fq
	goto bn
bo:
	bv = -771751937
	goto bp
X:
	cL = 0
	fs = m.G1
	if fs == 2 {
		goto bq
	}
	D = X
	bw = az
	bx = d
	cM = cL
br:
	fB = m.G1
	if fB == 2 {
		goto bs
	}
	cN = cL
bt:
	fI = m.G1
	if fI == 0 {
		goto bu
	}
	aC = D
	aD = cM
bv:
	fU = m.G1
	cR = 0
	if base.B2i32(fU == cR)|base.B2i32(cN == cR) != 0 {
		goto bw
	}
	cS = aC
bx:
	fX = m.G1
	if fX == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f7 = m.G1
	if f7 == 1 {
		j = az
		k = aA
		l = c
		n = X
		o = d
		p = i
		q = g
		r = e
		s = 4
		goto a
	}
	bz = aF
	goto Y
bq:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 16
	fw = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(aB)))
	fy = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	D = fx
	bw = fA
	bx = fy
	cM = fz
	goto br
bz:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = 0
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aD
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 16
	aF = 0
	goto c
bs:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	cN = fH
	goto bt
bu:
	if D != 0 {
		goto bA
	}
bB:
	m.StepsLeft = b - 1
	fK = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fK))) = 28
	aF = 0
	goto c
bC:
	m.StepsLeft = b - 1
	fL = Fn12676(m, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cO = Fn12689(m, fL<<1+10)
	a = m.M
	b = m.StepsLeft
	if cO == 0 {
		goto bD
	}
	m.StepsLeft = b - 1
	Y = Fn12671(m, cO, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fN = Fn12676(m, Y)
	a = m.M
	b = m.StepsLeft
	cP = fN + Y
	fO = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	*(*uint8)(unsafe.Add(a, uint32(cP)+4)) = uint8(fO)
	fP = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(cP))) = fP
	m.StepsLeft = b - 1
	fQ = Fn12676(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	by = Fn12671(m, fQ+Y+1, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fR = Fn12676(m, by)
	a = m.M
	b = m.StepsLeft
	cQ = by + fR
	fS = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(cQ)+4)) = uint8(fS)
	fT = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fT
	aC = by
	aD = Y
	goto bv
bA:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if fJ != 0 {
		goto bC
	}
	goto bB
bD:
	m.StepsLeft = b - 1
	fM = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fM))) = 48
	aF = 0
	goto c
bw:
	m.StepsLeft = b - 1
	fV = Fn241(m, aD, aC, bw, bx)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		goto bz
	}
	cS = fV
	goto bx
by:
	m.StepsLeft = b - 1
	Fn12692(m, aD)
	a = m.M
	b = m.StepsLeft
	aF = cS
	goto c
ab:
	aG = cT
	goto ac
ad:
	if aG != 0 {
		c6 = aG
		c7 = bA
		c8 = bB
		goto aj
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cU = bC + 16
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+1)))
	gb = base.B2i32(cV&32 == 0)
	if cV&32 == 0 {
		goto bE
	}
	gc = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = gc
bF:
	aH = cW
	aI = gb
	aJ = bC
	goto ae
bE:
	cW = cU
	goto bF
af:
	cX = 0
	ge = m.G1
	if ge == 2 {
		goto bG
	}
	E = aH
	bD = 268439552
	bE = d
	cY = cX
bH:
	gn = m.G1
	if gn == 2 {
		goto bI
	}
	cZ = cX
bJ:
	gv = m.G1
	if gv == 0 {
		goto bK
	}
	aL = E
	aM = cY
bL:
	gH = m.G1
	c3 = 0
	if base.B2i32(gH == c3)|base.B2i32(cZ == c3) != 0 {
		goto bM
	}
	c4 = aL
bN:
	gK = m.G1
	if gK == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	gU = m.G1
	if gU == 1 {
		j = aH
		k = aI
		l = c
		n = aJ
		o = d
		p = i
		q = g
		r = e
		s = 5
		goto a
	}
	aP = aO
	goto ag
bG:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 16
	gi = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(aK)))
	gk = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	E = gj
	bD = gm
	bE = gk
	cY = gl
	goto bH
bP:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = 0
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aL
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = aM
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 16
	aO = 0
	goto d
bI:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cZ = gu
	goto bJ
bK:
	if E != 0 {
		goto bQ
	}
bR:
	m.StepsLeft = b - 1
	gx = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gx))) = 28
	aO = 0
	goto d
bS:
	m.StepsLeft = b - 1
	gy = Fn12676(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c0 = Fn12689(m, gy<<1+10)
	a = m.M
	b = m.StepsLeft
	if c0 == 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	Z = Fn12671(m, c0, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gA = Fn12676(m, Z)
	a = m.M
	b = m.StepsLeft
	c1 = gA + Z
	gB = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	*(*uint8)(unsafe.Add(a, uint32(c1)+4)) = uint8(gB)
	gC = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c1))) = gC
	m.StepsLeft = b - 1
	gD = Fn12676(m, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bF = Fn12671(m, gD+Z+1, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gE = Fn12676(m, bF)
	a = m.M
	b = m.StepsLeft
	c2 = bF + gE
	gF = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c2)+4)) = uint8(gF)
	gG = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c2))) = gG
	aL = bF
	aM = Z
	goto bL
bQ:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if gw != 0 {
		goto bS
	}
	goto bR
bT:
	m.StepsLeft = b - 1
	gz = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gz))) = 48
	aO = 0
	goto d
bM:
	m.StepsLeft = b - 1
	gI = Fn241(m, aM, aL, bD, bE)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		goto bP
	}
	c4 = gI
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn12692(m, aM)
	a = m.M
	b = m.StepsLeft
	aO = c4
	goto d
ah:
	c5 = gV
	goto ai
ak:
	bG = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c9 = bG + 16
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+1)))
	gX = base.B2i32(da&32 == 0)
	if da&32 == 0 {
		goto bU
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = gY
bV:
	aQ = db
	aR = gX
	aS = bG
	goto al
bU:
	db = c9
	goto bV
am:
	bH = 0
	g0 = m.G1
	if g0 == 2 {
		goto bW
	}
	F = aQ
	bI = 268435456
	bJ = bH
	dc = bH
bX:
	g9 = m.G1
	if g9 == 2 {
		goto bY
	}
	dd = bH
bZ:
	hg = m.G1
	if hg == 0 {
		goto b0
	}
	aU = F
	aV = dc
b1:
	hs = m.G1
	dh = 0
	if base.B2i32(hs == dh)|base.B2i32(dd == dh) != 0 {
		goto b2
	}
	di = aU
b3:
	hv = m.G1
	if hv == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	hF = m.G1
	if hF == 1 {
		j = aQ
		k = aR
		l = c
		n = aS
		o = d
		p = i
		q = g
		r = e
		s = 6
		goto a
	}
	aY = aX
	goto an
bW:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 16
	g4 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	g6 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	F = g5
	bI = g8
	bJ = g6
	dc = g7
	goto bX
b5:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = 0
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aU
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = aV
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 16
	aX = 0
	goto e
bY:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	dd = hf
	goto bZ
b0:
	if F != 0 {
		goto b6
	}
b7:
	m.StepsLeft = b - 1
	hi = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(hi))) = 28
	aX = 0
	goto e
b8:
	m.StepsLeft = b - 1
	hj = Fn12676(m, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	de = Fn12689(m, hj<<1+10)
	a = m.M
	b = m.StepsLeft
	if de == 0 {
		goto b9
	}
	m.StepsLeft = b - 1
	aa = Fn12671(m, de, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hl = Fn12676(m, aa)
	a = m.M
	b = m.StepsLeft
	df = hl + aa
	hm = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	*(*uint8)(unsafe.Add(a, uint32(df)+4)) = uint8(hm)
	hn = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(df))) = hn
	m.StepsLeft = b - 1
	ho = Fn12676(m, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bK = Fn12671(m, ho+aa+1, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hp = Fn12676(m, bK)
	a = m.M
	b = m.StepsLeft
	dg = bK + hp
	hq = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(dg)+4)) = uint8(hq)
	hr = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(dg))) = hr
	aU = bK
	aV = aa
	goto b1
b6:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if hh != 0 {
		goto b8
	}
	goto b7
b9:
	m.StepsLeft = b - 1
	hk = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(hk))) = 48
	aX = 0
	goto e
b2:
	m.StepsLeft = b - 1
	ht = Fn241(m, aV, aU, bI, bJ)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		goto b5
	}
	di = ht
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn12692(m, aV)
	a = m.M
	b = m.StepsLeft
	aX = di
	goto e
ao:
	if aY != 0 {
		J = aY
		K = aR
		ae = c
		af = aS
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dj = bL + 16
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+1)))
	hH = base.B2i32(dk&32 == 0)
	if dk&32 == 0 {
		goto ca
	}
	hI = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = hI
cb:
	aZ = dl
	bM = hH
	bN = bL
	goto ap
ca:
	dl = dj
	goto cb
aq:
	bO = 0
	hK = m.G1
	if hK == 2 {
		goto cc
	}
	G = aZ
	bP = 67108864
	bQ = bO
	dm = bO
cd:
	hT = m.G1
	if hT == 2 {
		goto ce
	}
	dn = bO
cf:
	h0 = m.G1
	if h0 == 0 {
		goto cg
	}
	a1 = G
	a2 = dm
ch:
	ic = m.G1
	dr = 0
	if base.B2i32(ic == dr)|base.B2i32(dn == dr) != 0 {
		goto ci
	}
	ds = a1
cj:
	ig = m.G1
	if ig == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	iq = m.G1
	if iq == 1 {
		j = aZ
		k = bM
		l = c
		n = bN
		o = d
		p = i
		q = g
		r = e
		s = 7
		goto a
	}
	dt = a4
	goto ar
cc:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 16
	hO = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(a0)))
	hQ = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	hS = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	G = hP
	bP = hS
	bQ = hQ
	dm = hR
	goto cd
cl:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = 0
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a1
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = a2
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 16
	a4 = 0
	goto f
ce:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	dn = hZ
	goto cf
cg:
	if G != 0 {
		goto cm
	}
cn:
	m.StepsLeft = b - 1
	h2 = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h2))) = 28
	a4 = 0
	goto f
co:
	m.StepsLeft = b - 1
	h3 = Fn12676(m, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	do = Fn12689(m, h3<<1+10)
	a = m.M
	b = m.StepsLeft
	if do == 0 {
		goto cp
	}
	m.StepsLeft = b - 1
	ab = Fn12671(m, do, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h5 = Fn12676(m, ab)
	a = m.M
	b = m.StepsLeft
	dp = h5 + ab
	h6 = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	*(*uint8)(unsafe.Add(a, uint32(dp)+4)) = uint8(h6)
	h7 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(dp))) = h7
	m.StepsLeft = b - 1
	h8 = Fn12676(m, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bR = Fn12671(m, h8+ab+1, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h9 = Fn12676(m, bR)
	a = m.M
	b = m.StepsLeft
	dq = bR + h9
	ia = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(dq)+4)) = uint8(ia)
	ib = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ib
	a1 = bR
	a2 = ab
	goto ch
cm:
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if h1 != 0 {
		goto co
	}
	goto cn
cp:
	m.StepsLeft = b - 1
	h4 = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h4))) = 48
	a4 = 0
	goto f
ci:
	m.StepsLeft = b - 1
	id = Fn241(m, a2, a1, bP, bQ)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		goto cl
	}
	ds = id
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn12692(m, a2)
	a = m.M
	b = m.StepsLeft
	a4 = ds
	goto f
as:
	if a5 != 0 {
		J = a5
		K = ac
		ae = c
		af = ad
		goto h
	}
	du = 2
	is = base.B2i32(d == -1)
	if d == -1 {
		dM = is
		dN = ac
		bX = du
		dO = ad
		dP = d
		goto aF
	}
	it = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a6 = it
	bS = du
	goto at
au:
	iv = m.G1
	if iv == 2 {
		goto cq
	}
	a7 = a6
cr:
	iC = m.G1
	if iC == 2 {
		goto cs
	}
	bT = 0
ct:
	iJ = m.G1
	dv = 0
	if base.B2i32(iJ == dv)|base.B2i32(bT == dv) != 0 {
		goto cu
	}
	bU = a7
cv:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(bT == 1) != 0 {
		goto cw
	}
cx:
	iO = m.G1
	if iO == 0 {
		goto cy
	}
cz:
	iZ = m.G1
	if iZ == 1 {
		j = a6
		k = ac
		l = bS
		n = ad
		o = d
		p = i
		q = g
		r = e
		s = 8
		goto a
	}
	goto av
cq:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 4
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	a7 = iB
	goto cr
o:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = dy
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	dz = 4
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + dz
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = dx
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + dz
	goto cz
cs:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	bT = iI
	goto ct
cu:
	m.StepsLeft = b - 1
	iK = Fn5170(m, a7)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		dx = a7
		dy = 0
		goto o
	}
	bU = iK
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn5210(m, bU)
	a = m.M
	b = m.StepsLeft
	dw = 1
	iN = m.G1
	if iN == dw {
		dx = bU
		dy = dw
		goto o
	}
	goto cx
cy:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	a8 = d
	dB = K
	goto ay
az:
	dC = i1
	goto aA
aB:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(h == 9) != 0 {
		goto cA
	}
cB:
	goto aC
cA:
	dD = 0
	i4 = m.G1
	if i4 == 2 {
		goto cC
	}
	L = a8
	dF = dD
cD:
	jb = m.G1
	if jb == 2 {
		goto cE
	}
	bV = dD
cF:
	ji = m.G1
	if ji == 0 {
		goto cG
	}
	a9 = dF
cH:
	jl = m.G1
	dG = 0
	if base.B2i32(jl == dG)|base.B2i32(bV == dG) != 0 {
		goto cI
	}
	dH = a9
cJ:
	jo = m.G1
	if jo == 0 {
		goto cK
	}
	bW = dH
cL:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(bV == 1) != 0 {
		goto cM
	}
cN:
	jt = m.G1
	if jt == 0 {
		goto cO
	}
j:
	jD = m.G1
	if jD == 1 {
		j = J
		k = K
		l = ae
		n = af
		o = a8
		p = i
		q = g
		r = e
		s = 9
		goto a
	}
	goto cB
cC:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 8
	i8 = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(i8)))
	i9 = *(*int32)(unsafe.Add(a, uint32(dE)))
	ja = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	L = i9
	dF = ja
	goto cD
p:
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = dK
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 4
	jz = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = L
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = dJ
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 8
	goto j
cE:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 4
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	bV = jh
	goto cF
cG:
	if L != 0 {
		jk = *(*int32)(unsafe.Add(a, uint32(L)))
		a9 = jk
		goto cH
	}
	m.StepsLeft = b - 1
	jj = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(jj))) = 28
	goto j
cI:
	m.StepsLeft = b - 1
	jm = Fn12447(m, a9)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		dJ = a9
		dK = 0
		goto p
	}
	dH = jm
	goto cJ
cK:
	jp = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bW = jp
	goto cL
cM:
	m.StepsLeft = b - 1
	jr = Fn12447(m, bW)
	a = m.M
	b = m.StepsLeft
	dI = 1
	js = m.G1
	if js == dI {
		dJ = bW
		dK = dI
		goto p
	}
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn12692(m, L)
	a = m.M
	b = m.StepsLeft
	goto j
aD:
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	goto aE
aG:
	m.G0 = t + 16
	m.StepsLeft = b
	return bX
aH:
	m.StepsLeft = b - 1
	Fn5077(m, N, 25237804)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		j = ag
		k = ah
		l = N
		n = ai
		o = aj
		p = ak
		q = al
		r = am
		s = 10
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	jK = m.G1
	if jK == 2 {
		goto cP
	}
	bb = ba
	b6 = 1
	b7 = 3
cQ:
	jS = m.G1
	if jS == 2 {
		goto cR
	}
	b8 = 0
cS:
	jZ = m.G1
	dQ = 0
	if base.B2i32(jZ == dQ)|base.B2i32(b8 == dQ) != 0 {
		goto cT
	}
	b9 = bb
cU:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(b8 == 1) != 0 {
		goto cV
	}
cW:
	j4 = m.G1
	if j4 == 0 {
		goto cX
	}
cY:
	ke = m.G1
	if ke == 1 {
		j = ba
		k = bY
		l = bZ
		n = b0
		o = b1
		p = b2
		q = b3
		r = b4
		s = 11
		goto a
	}
	goto aL
cP:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 12
	jO = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(b5)))
	jQ = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	bb = jP
	b6 = jQ
	b7 = jR
	goto cQ
q:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = dT
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 4
	ka = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = dS
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = b7
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 12
	goto cY
cR:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 4
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	b8 = jY
	goto cS
cT:
	m.StepsLeft = b - 1
	j0 = Fn10800(m, bb, b6, b7)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		dS = bb
		dT = 0
		goto q
	}
	b9 = j0
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn5210(m, b9)
	a = m.M
	b = m.StepsLeft
	dR = 1
	j3 = m.G1
	if j3 == dR {
		dS = b9
		dT = dR
		goto q
	}
	goto cW
cX:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1893(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, dU, dV, dW, dX, dY, I, dZ, d0, d1, d2, d3, c, bU, bV, v int32
	var bW, d4, d5, d6, d7, d8, d9, ea, d, eb, ec, bX, bY, al, am, w int32
	var ed, bZ, ee, b0, J, ef, eg, eh, ei, ej, K, ek, el, em, en, eo int32
	var an, b1, b2, b3, b4, ep, eq, er, es, et, eu, ev, ao, ew, ex, b5 int32
	var b6, b7, aY, ey, ez, L, N, O, ap, eA, b8, aq, eB, b9, eC, eD int32
	var P, eE, ca, x, cb, eF, cc, ar, eG, eH, cd, eI, y, eJ, aZ, eK int32
	var as, eL, eM, a0, eN, eO, ce, eP, a1, a2, a3, a4, eQ, eR, eS, eT int32
	var eU, eV, Q, eW, eX, eY, cf, eZ, o, e0, cg, e1, e2, ch, a5, e3 int32
	var e4, at, e5, e6, ci, a6, cj, e7, ck, a7, e8, au, p, e9, fa, fb int32
	var a8, cl, fc, av, l, fd, fe, aw, ff, cm, fg, fh, fi, fj, fk, cn int32
	var fl, fm, r, z, fn, fo, fp, fq, fr, fs, ft, co, fu, cp, fv, fw int32
	var cq, fx, fy, fz, fA, fB, fC, fD, fE, cr, fF, fG, fH, cs, ct, fI int32
	var cu, fJ, fK, cv, cw, ax, fL, s, fM, fN, fO, cx, fP, fQ, ay, fR int32
	var fS, az, fT, fU, fV, fW, aA, fX, fY, fZ, aB, cy, cz, cA, a9, ba int32
	var f0, R, f1, f2, f3, f4, f5, S, f6, f7, f8, f9, ga, aC, cB, cC int32
	var cD, cE, gb, gc, gd, ge, gf, gg, gh, aD, gi, gj, cF, cG, cH, bb int32
	var gk, gl, T, U, V, aE, gm, cI, aF, gn, cJ, gp, gq, W, gr, cK int32
	var A, cL, gs, cM, aG, gt, gu, cN, gv, B, gw, bc, gx, aH, gy, gz int32
	var bd, gA, gB, cO, gC, be, bf, bg, bh, gD, gE, gF, gG, gH, gI, X int32
	var gJ, gK, gL, cP, gM, k, gN, cQ, gO, cR, cS, gP, bi, cT, Y, gQ int32
	var cU, cV, bj, gR, gS, gT, bk, cW, gU, cX, cY, gV, bl, gW, cZ, c0 int32
	var c1, c2, bm, aI, bn, aJ, gX, bo, gY, aK, bp, gZ, bq, g0, g1, g2 int32
	var g3, g4, c3, g5, g6, Z, c4, g7, g8, g9, ha, hb, hc, hd, br, he int32
	var hf, c5, aa, c6, hg, hh, c7, hi, hj, hk, hl, bs, hm, c8, hn, ho int32
	var c9, da, hp, hq, hr, hs, ht, hu, db, hv, hw, hx, hy, hz, C, bt int32
	var bu, bv, hA, ab, hB, hC, hD, hE, hF, ac, hG, hH, hI, hJ, hK, aL int32
	var dc, dd, de, df, hL, hM, hN, hO, hP, hQ, hR, aM, hS, hT, dg, dh int32
	var di, bw, hU, hV, ad, ae, af, aN, hW, dj, aO, hX, dk, hY, hZ, ag int32
	var h0, dl, D, dm, h1, dn, aP, h2, h3, do, h4, E, h5, bx, h6, aQ int32
	var h7, h8, by, h9, ia, dp, ib, bz, bA, bB, bC, ic, id, ie, ig, ih int32
	var ii, ah, ij, ik, il, dq, im, q, in, dr, io, ip, ds, t, bD, aR int32
	var dt, iq, bE, du, ir, ai, bF, is, it, iu, bG, dv, iv, iw, dw, ix int32
	var u, aS, n, aT, iy, aU, iz, iA, iB, iC, iD, bH, iE, iF, iG, j int32
	var dx, dy, iH, iI, iJ, iK, iL, iM, iN, dz, iO, dA, aV, bI, dB, iP int32
	var dC, dD, bJ, aW, iQ, dE, bK, iR, dF, iS, iT, bL, iU, iV, iW, iX int32
	var dG, dH, F, bM, iY, dI, iZ, bN, dJ, i0, i1, i2, i3, i4, i5, i6 int32
	var i7, i8, bO, i9, ja, jb, aj, jc, bP, jd, dK, bQ, bR, je, bS, bT int32
	var jf, dL, G, dM, jg, jh, ji, jj, dN, dO, dP, dQ, aX, dR, jk, dS int32
	var jl, jm, dT, jn, jo, e, f, g, h, i, jp, jq, jr, js, jt, ju int32
	var ak, jv, jw, jx int32
	H = 0
	dU = m.G1
	if dU == 2 {
		goto s
	}
	c = l0
	bU = H
	bV = H
	v = H
	bW = H
t:
	d4 = m.G1
	if d4 == 2 {
		goto u
	}
	d = H
v:
	eb = m.G1
	if eb == 0 {
		goto w
	}
	al = bU
	am = bV
	w = bW
x:
	ed = m.G1
	if al != 0 {
		goto y
	}
	bZ = 1
z:
	if bZ != 0 {
		goto A
	}
	a5 = am
B:
	e3 = m.G1
	if e3 == 0 {
		goto C
	}
	at = al
D:
	e5 = m.G1
	if e5 == 0 {
		goto E
	}
	au = at
	p = a5
F:
	e9 = m.G1
	if e9 == 0 {
		goto G
	}
	av = au
	l = v
H:
	fd = m.G1
	if fd == 0 {
		goto I
	}
	aw = av
J:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 1) != 0 {
		goto K
	}
	cu = p
L:
	fJ = m.G1
	if fJ == 0 {
		goto M
	}
	cv = cu
N:
	cw = aw
	ax = cv
O:
	fL = m.G1
	if fL != 0 {
		goto P
	}
	s = w + 12
Q:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 2) != 0 {
		goto R
	}
	cx = ax
S:
	fP = m.G1
	if fP == 0 {
		goto T
	}
	ay = cx
U:
	fR = m.G1
	if fR == 0 {
		goto V
	}
	az = ay
W:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(d == 3) != 0 {
		goto X
	}
Y:
	fV = m.G1
	if fV == 0 {
		goto Z
	}
	aA = az
aa:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(d == 4) != 0 {
		goto ab
	}
ac:
	fZ = m.G1
	if fZ == 0 {
		goto ad
	}
	cz = s
	cA = aA
ae:
	a9 = cz
	ba = cA
af:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(d == 5) != 0 {
		goto ag
	}
	k = ba
ah:
	gN = m.G1
	if gN == 0 {
		goto ai
	}
	cT = a9
	Y = k
aj:
	gQ = m.G1
	if gQ == 0 {
		goto ak
	}
	bj = cT
al:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(d == 6) != 0 {
		goto am
	}
an:
	gT = m.G1
	if gT == 0 {
		goto ao
	}
	c0 = bj
	c1 = Y
	c2 = l
ap:
	bm = c
	aI = c0
	bn = c1
	aJ = c2
i:
	gX = m.G1
	if gX == 0 {
		goto aq
	}
	aK = bm
	bp = bn
ar:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(d == 7) != 0 {
		goto as
	}
at:
	hz = m.G1
	if hz == 0 {
		goto au
	}
	C = aK
	bt = aI
	bu = bp
	bv = aJ
av:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(d == 8) != 0 {
		goto aw
	}
	q = bu
ax:
	in = m.G1
	if in == 0 {
		goto ay
	}
	t = C
	bD = bt
	aR = q
	dt = bv
az:
	iq = m.G1
	if iq == 0 {
		goto aA
	}
	ai = bD
	bF = dt
aB:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(d == 9) != 0 {
		goto aC
	}
aD:
	iu = m.G1
	if iu == 0 {
		goto aE
	}
	u = t
	aS = ai
	n = aR
	aT = bF
j:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(d == 10) != 0 {
		goto aF
	}
	bP = aT
aG:
	jd = m.G1
	if jd == 0 {
		goto aH
	}
	bQ = aS
	bR = bP
aI:
	je = m.G1
	if je == 0 {
		goto aJ
	}
	G = bQ
	dM = bR
aK:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(d == 11) != 0 {
		goto aL
	}
aM:
	ji = m.G1
	if ji != 0 {
		goto aN
	}
	jj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dN = 16384
	if dN <= G {
		goto aO
	}
	dO = G
aP:
	dP = jj
	dQ = dO
aQ:
	aX = dP
	dR = dQ
aR:
	jk = m.G1
	if jk == 0 {
		goto aS
	}
b:
	jo = m.G1
	if jo == 0 {
		goto aT
	}
aU:
	m.StepsLeft = b
	return
s:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 20
	dY = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(I)))
	d0 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c = dZ
	bU = d3
	bV = d2
	v = d0
	bW = d1
	goto t
a:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = i
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = e
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = w
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 20
	m.StepsLeft = b
	return
u:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	d = ea
	goto v
w:
	ec = m.G0
	bX = ec - 16
	m.G0 = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = base.B2i32(bY != 2)
	am = bY
	w = bX
	goto x
y:
	bZ = ed
	goto z
A:
	ee = m.G1
	b0 = 0
	if base.B2i32(ee == b0)|base.B2i32(d == b0) != 0 {
		goto aV
	}
	o = am
aW:
	e0 = m.G1
	if e0 == 0 {
		goto aX
	}
	a5 = o
	goto B
aV:
	J = 0
	ef = m.G1
	if ef == 2 {
		goto aY
	}
	an = 1024
	b1 = J
	b2 = J
	b3 = J
	b4 = J
aZ:
	ep = m.G1
	if ep == 2 {
		goto a0
	}
	ao = J
a1:
	ew = m.G1
	if ew == 0 {
		goto a2
	}
	L = b1
	N = b2
	O = b3
	ap = b4
a3:
	eA = m.G1
	if eA == 0 {
		goto a4
	}
	aq = an
a5:
	eB = m.G1
	b9 = 0
	if base.B2i32(eB == b9)|base.B2i32(ao == b9) != 0 {
		goto a6
	}
	P = L
a7:
	eE = m.G1
	if eE == 0 {
		goto a8
	}
	x = aq
	cb = P
a9:
	eF = m.G1
	if eF == 0 {
		goto ba
	}
	ar = cb
bb:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(ao == 1) != 0 {
		goto bc
	}
	y = ar
bd:
	eJ = m.G1
	if eJ == 0 {
		goto be
	}
	aZ = N
bf:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(ao == 2) != 0 {
		goto bg
	}
	a0 = x
bh:
	eN = m.G1
	if eN == 0 {
		goto bi
	}
bj:
	ce = y
bk:
	eP = m.G1
	if eP == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eZ = m.G1
	if eZ == 1 {
		e = c
		f = al
		g = am
		h = v
		i = 0
		goto a
	}
	o = cf
	goto aW
aY:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 20
	ej = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(K)))
	el = *(*int32)(unsafe.Add(a, uint32(K)+8))
	em = *(*int32)(unsafe.Add(a, uint32(K)+12))
	en = *(*int32)(unsafe.Add(a, uint32(K)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(K)+4))
	an = ek
	b1 = eo
	b2 = el
	b3 = em
	b4 = en
	goto aZ
f:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = a4
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = a1
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = ap
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 20
	cf = 0
	goto k
a0:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ao = ev
	goto a1
a2:
	ex = m.G0
	b5 = ex - 16
	m.G0 = b5
	b6 = an + 17
	b7 = 24
	if uint32(b7) < uint32(b6) {
		goto bm
	}
	aY = b7
bn:
	m.StepsLeft = b - 1
	ey = Fn5755(m, aY)
	a = m.M
	b = m.StepsLeft
	ez = *(*int32)(unsafe.Add(a, _consts[5]))
	L = base.B2i32(ey == 0)
	N = aY
	O = b5
	ap = ez
	goto a3
bm:
	aY = b6
	goto bn
a4:
	if L != 0 {
		x = an
		cb = L
		goto a9
	}
	m.StepsLeft = b - 1
	b8 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = b8
	aq = b8
	goto a5
a6:
	m.StepsLeft = b - 1
	eC = Fn5601(m, aq, ap, 5, N)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		a1 = aq
		a2 = L
		a3 = N
		a4 = 0
		goto f
	}
	P = eC
	goto a7
a8:
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(P+16))) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(P+12))) = ca
	ce = P
	goto bk
ba:
	m.StepsLeft = b - 1
	cc = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cc
	ar = cc
	goto bb
bc:
	m.StepsLeft = b - 1
	eH = Fn5601(m, ar, ap, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cd = 1
	eI = m.G1
	if eI == cd {
		a1 = x
		a2 = ar
		a3 = N
		a4 = cd
		goto f
	}
	y = eH
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(y+20))) = x
	*(*int64)(unsafe.Add(a, uint32(y+12))) = 0
	aZ = y + 16
	goto bf
bg:
	as = 1
	m.StepsLeft = b - 1
	eL = Fn5803(m, as, x, as, as)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == as {
		a1 = x
		a2 = y
		a3 = aZ
		a4 = 2
		goto f
	}
	a0 = eL
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	eO = 0
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(eO)
	goto bj
bl:
	m.G0 = O + 16
	cf = ce
	goto k
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	cg = o + 16
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if e1&32 != 0 {
		goto bo
	}
	ch = cg
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ch
	if o == 0 {
		goto l
	}
	if o&3 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 0
l:
	goto b
bo:
	e2 = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = e2
	goto bp
C:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	at = e4 & 16
	goto D
E:
	if at != 0 {
		u = c
		aS = at
		n = a5
		aT = v
		goto j
	}
	e6 = m.G0
	ci = 16
	a6 = e6 - ci
	m.G0 = a6
	m.StepsLeft = b - 1
	cj = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = cj
	e7 = *(*int32)(unsafe.Add(a, uint32(cj+8)))
	m.StepsLeft = b - 1
	ck = Fn10781(m, e7)
	a = m.M
	b = m.StepsLeft
	m.G0 = a6 + ci
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e8 = base.B2i32(base.B2i32(ck != 0) == 0)
	if base.B2i32(ck != 0) == 0 {
		u = c
		aS = e8
		n = a7
		aT = v
		goto j
	}
	au = base.B2i32(a7 == 2)
	p = a7
	goto F
G:
	if au != 0 {
		C = c
		bt = au
		bu = p
		bv = v
		goto av
	}
	fa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a8 = fa - fb
	cl = base.B2i32(a8 < 16384)
	if a8 < 16384 {
		t = c
		bD = a8
		aR = p
		dt = cl
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	av = fc & 32
	l = cl
	goto H
I:
	if av != 0 {
		cw = av
		ax = p
		goto O
	}
	fe = *(*int32)(unsafe.Add(a, _consts[5]))
	aw = fe
	goto J
K:
	cm = 0
	fg = m.G1
	if fg == 2 {
		goto bq
	}
	r = p
	z = aw
br:
	fn = m.G1
	if fn == 2 {
		goto bs
	}
	co = cm
bt:
	fu = m.G1
	if fu != 0 {
		goto bu
	}
	cp = base.B2i32(r == 0)
bv:
	fv = m.G1
	if fv == 0 {
		goto bw
	}
bx:
	fw = m.G1
	cq = 0
	if base.B2i32(fw == cq)|base.B2i32(co == cq) != 0 {
		goto by
	}
c:
	fy = m.G1
	if fy == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ct = 1
	fI = m.G1
	if fI == ct {
		e = c
		f = aw
		g = p
		h = l
		i = ct
		goto a
	}
	cu = cs
	goto L
bq:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 8
	fk = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(cn)))
	fm = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	r = fl
	z = fm
	goto br
bA:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = r
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = z
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 8
	cs = 0
	goto m
bs:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	co = ft
	goto bt
bu:
	cp = cm
	goto bv
bw:
	if cp != 0 {
		goto c
	}
	if r&3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = z
	if z == 0 {
		goto c
	}
	if z&3 != 0 {
		goto c
	}
	goto bx
by:
	m.StepsLeft = b - 1
	Fn5606(m, r, z)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		goto bA
	}
	goto c
bz:
	cs = r
	goto m
M:
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = fK
	goto N
P:
	s = cw
	goto Q
R:
	m.StepsLeft = b - 1
	fN = Fn5252(m, 453, ax, s)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		e = c
		f = s
		g = ax
		h = l
		i = 2
		goto a
	}
	cx = fN
	goto S
T:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ay = fQ & 32
	goto U
V:
	if ay != 0 {
		fS = *(*int32)(unsafe.Add(a, uint32(c)+4))
		az = fS
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	a9 = s
	ba = ay
	goto af
X:
	m.StepsLeft = b - 1
	Fn9517(m, az)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		e = c
		f = s
		g = az
		h = l
		i = 3
		goto a
	}
	goto Y
Z:
	fW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = fW
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn9514(m, aA, 0)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		e = c
		f = s
		g = aA
		h = l
		i = 4
		goto a
	}
	goto ac
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = base.B2i32(aB != 2)
	if aB != 2 {
		cT = cy
		Y = aB
		goto aj
	}
	cz = cy
	cA = aB
	goto ae
ag:
	R = 0
	f1 = m.G1
	if f1 == 2 {
		goto bB
	}
	aC = 16384
	cB = R
	cC = R
	cD = R
	cE = R
bC:
	gb = m.G1
	if gb == 2 {
		goto bD
	}
	aD = R
bE:
	gi = m.G1
	if gi == 0 {
		goto bF
	}
	T = cB
	U = cC
	V = cD
	aE = cE
bG:
	gm = m.G1
	if gm == 0 {
		goto bH
	}
	aF = aC
bI:
	gn = m.G1
	cJ = 0
	if base.B2i32(gn == cJ)|base.B2i32(aD == cJ) != 0 {
		goto bJ
	}
	W = T
bK:
	gr = m.G1
	if gr == 0 {
		goto bL
	}
	A = aF
	cL = W
bM:
	gs = m.G1
	if gs == 0 {
		goto bN
	}
	aG = cL
bO:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(aD == 1) != 0 {
		goto bP
	}
	B = aG
bQ:
	gw = m.G1
	if gw == 0 {
		goto bR
	}
	bc = U
bS:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(aD == 2) != 0 {
		goto bT
	}
	bd = A
bU:
	gA = m.G1
	if gA == 0 {
		goto bV
	}
bW:
	cO = B
bX:
	gC = m.G1
	if gC == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gM = m.G1
	if gM == 1 {
		e = c
		f = a9
		g = ba
		h = l
		i = 5
		goto a
	}
	k = cP
	goto ah
bB:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 20
	f5 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(S)))
	f7 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aC = f6
	cB = ga
	cC = f7
	cD = f8
	cE = f9
	goto bC
g:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = bh
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(X))) = be
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = aE
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 20
	cP = 0
	goto n
bD:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	aD = gh
	goto bE
bF:
	gj = m.G0
	cF = gj - 16
	m.G0 = cF
	cG = aC + 17
	cH = 24
	if uint32(cH) < uint32(cG) {
		goto bZ
	}
	bb = cH
b0:
	m.StepsLeft = b - 1
	gk = Fn5755(m, bb)
	a = m.M
	b = m.StepsLeft
	gl = *(*int32)(unsafe.Add(a, _consts[5]))
	T = base.B2i32(gk == 0)
	U = bb
	V = cF
	aE = gl
	goto bG
bZ:
	bb = cG
	goto b0
bH:
	if T != 0 {
		A = aC
		cL = T
		goto bM
	}
	m.StepsLeft = b - 1
	cI = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = cI
	aF = cI
	goto bI
bJ:
	m.StepsLeft = b - 1
	gp = Fn5601(m, aF, aE, 5, U)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		be = aF
		bf = T
		bg = U
		bh = 0
		goto g
	}
	W = gp
	goto bK
bL:
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(W+16))) = uint8(cK)
	*(*int32)(unsafe.Add(a, uint32(W+12))) = cK
	cO = W
	goto bX
bN:
	m.StepsLeft = b - 1
	cM = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cM
	aG = cM
	goto bO
bP:
	m.StepsLeft = b - 1
	gu = Fn5601(m, aG, aE, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cN = 1
	gv = m.G1
	if gv == cN {
		be = A
		bf = aG
		bg = U
		bh = cN
		goto g
	}
	B = gu
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(B+20))) = A
	*(*int64)(unsafe.Add(a, uint32(B+12))) = 0
	bc = B + 16
	goto bS
bT:
	aH = 1
	m.StepsLeft = b - 1
	gy = Fn5803(m, aH, A, aH, aH)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == aH {
		be = A
		bf = B
		bg = bc
		bh = 2
		goto g
	}
	bd = gy
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	gB = 0
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(gB)
	goto bW
bY:
	m.G0 = V + 16
	cP = cO
	goto n
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	cQ = k + 16
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	cR = 0
	cS = base.B2i32(gO&32 == cR)
	if cS == cR {
		goto b1
	}
	bi = cQ
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16384
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bi
	if k == 0 {
		goto o
	}
	if k&3 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 0
o:
	bm = k
	aI = bi
	bn = k
	aJ = cS
	goto i
b1:
	gP = *(*int32)(unsafe.Add(a, uint32(cQ)))
	bi = gP
	goto b2
ak:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cV = base.B2i32(cU == 16384)
	if cU == 16384 {
		bm = c
		aI = cV
		bn = Y
		aJ = l
		goto i
	}
	bj = cV
	goto al
am:
	m.StepsLeft = b - 1
	Fn9572(m, Y, 16384)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		e = c
		f = bj
		g = Y
		h = l
		i = 6
		goto a
	}
	goto an
ao:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = bk + 16
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+1)))
	cX = 0
	cY = base.B2i32(gU&32 == cX)
	if cY == cX {
		goto b3
	}
	bl = cW
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16384
	gW = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	cZ = bl + gW
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cZ
	c0 = bl
	c1 = cZ
	c2 = cY
	goto ap
b3:
	gV = *(*int32)(unsafe.Add(a, uint32(cW)))
	bl = gV
	goto b4
aq:
	bo = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gY = base.B2i32(bo == 0)
	if bo == 0 {
		goto b
	}
	aK = bo
	bp = gY
	goto ar
as:
	bq = 0
	g0 = m.G1
	if g0 == 2 {
		goto b5
	}
	Z = aK
	c4 = bq
b6:
	g7 = m.G1
	if g7 == 2 {
		goto b7
	}
	br = bq
b8:
	he = m.G1
	if he == 0 {
		goto b9
	}
	aa = c4
	c6 = bq
ca:
	hg = m.G1
	if hg == 0 {
		goto cb
	}
cc:
	hh = m.G1
	c7 = 0
	if base.B2i32(hh == c7)|base.B2i32(br == c7) != 0 {
		goto cd
	}
ce:
	hj = m.G1
	if hj == 0 {
		goto cf
	}
cg:
	hk = m.G1
	if hk == 0 {
		goto ch
	}
	bs = aa
ci:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(br == 1) != 0 {
		goto cj
	}
ck:
	ho = m.G1
	if ho == 0 {
		goto cl
	}
cm:
	hy = m.G1
	if hy == 1 {
		e = aK
		f = aI
		g = bp
		h = aJ
		i = 7
		goto a
	}
	goto at
b5:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 8
	g4 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(c3)))
	g6 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	Z = g5
	c4 = g6
	goto b6
p:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = da
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(db))) = Z
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = c9
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 8
	goto cm
b7:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	br = hd
	goto b8
b9:
	hf = m.G0
	c5 = hf - 16
	m.G0 = c5
	aa = c5
	c6 = base.B2i32(4294967287 < uint32(Z-9))
	goto ca
cb:
	if c6 != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn5066(m, 25295284, aa)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		c9 = aa
		da = 0
		goto p
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	m.StepsLeft = b - 1
	hl = Fn5220(m)
	a = m.M
	b = m.StepsLeft
	bs = hl
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn5245(m, bs, Z)
	a = m.M
	b = m.StepsLeft
	c8 = 1
	hn = m.G1
	if hn == c8 {
		c9 = bs
		da = c8
		goto p
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	ab = 0
	hB = m.G1
	if hB == 2 {
		goto cn
	}
	aL = 16384
	dc = ab
	dd = ab
	de = ab
	df = ab
co:
	hL = m.G1
	if hL == 2 {
		goto cp
	}
	aM = ab
cq:
	hS = m.G1
	if hS == 0 {
		goto cr
	}
	ad = dc
	ae = dd
	af = de
	aN = df
cs:
	hW = m.G1
	if hW == 0 {
		goto ct
	}
	aO = aL
cu:
	hX = m.G1
	dk = 0
	if base.B2i32(hX == dk)|base.B2i32(aM == dk) != 0 {
		goto cv
	}
	ag = ad
cw:
	h0 = m.G1
	if h0 == 0 {
		goto cx
	}
	D = aO
	dm = ag
cy:
	h1 = m.G1
	if h1 == 0 {
		goto cz
	}
	aP = dm
cA:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(aM == 1) != 0 {
		goto cB
	}
	E = aP
cC:
	h5 = m.G1
	if h5 == 0 {
		goto cD
	}
	bx = ae
cE:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(aM == 2) != 0 {
		goto cF
	}
	by = D
cG:
	h9 = m.G1
	if h9 == 0 {
		goto cH
	}
cI:
	dp = E
cJ:
	ib = m.G1
	if ib == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	im = m.G1
	if im == 1 {
		e = C
		f = bt
		g = bu
		h = bv
		i = 8
		goto a
	}
	q = dq
	goto ax
cn:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 20
	hF = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(ac)))
	hH = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	hK = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aL = hG
	dc = hK
	dd = hH
	de = hI
	df = hJ
	goto co
h:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = bC
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bz
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = aN
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 20
	dq = 0
	goto q
cp:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	aM = hR
	goto cq
cr:
	hT = m.G0
	dg = hT - 16
	m.G0 = dg
	dh = aL + 17
	di = 24
	if uint32(di) < uint32(dh) {
		goto cL
	}
	bw = di
cM:
	m.StepsLeft = b - 1
	hU = Fn5755(m, bw)
	a = m.M
	b = m.StepsLeft
	hV = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = base.B2i32(hU == 0)
	ae = bw
	af = dg
	aN = hV
	goto cs
cL:
	bw = dh
	goto cM
ct:
	if ad != 0 {
		D = aL
		dm = ad
		goto cy
	}
	m.StepsLeft = b - 1
	dj = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = dj
	aO = dj
	goto cu
cv:
	m.StepsLeft = b - 1
	hY = Fn5601(m, aO, aN, 5, ae)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		bz = aO
		bA = ad
		bB = ae
		bC = 0
		goto h
	}
	ag = hY
	goto cw
cx:
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+16))) = uint8(dl)
	*(*int32)(unsafe.Add(a, uint32(ag+12))) = dl
	dp = ag
	goto cJ
cz:
	m.StepsLeft = b - 1
	dn = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = dn
	aP = dn
	goto cA
cB:
	m.StepsLeft = b - 1
	h3 = Fn5601(m, aP, aN, 8197, 24)
	a = m.M
	b = m.StepsLeft
	do = 1
	h4 = m.G1
	if h4 == do {
		bz = D
		bA = aP
		bB = ae
		bC = do
		goto h
	}
	E = h3
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(E+20))) = D
	*(*int64)(unsafe.Add(a, uint32(E+12))) = 0
	bx = E + 16
	goto cE
cF:
	aQ = 1
	m.StepsLeft = b - 1
	h7 = Fn5803(m, aQ, D, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == aQ {
		bz = D
		bA = E
		bB = bx
		bC = 2
		goto h
	}
	by = h7
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	ia = 0
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(ia)
	goto cI
cK:
	m.G0 = af + 16
	dq = dp
	goto q
ay:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = q
	dr = q + 16
	io = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if io&32 != 0 {
		goto cN
	}
	ds = dr
cO:
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = 16384
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = ds
	if q == 0 {
		goto r
	}
	if q&3 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 0
r:
	goto b
cN:
	ip = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = ip
	goto cO
aA:
	bE = 16384 - bD
	du = *(*int32)(unsafe.Add(a, uint32(t)+36))
	ir = base.B2i32(bE == du)
	if bE == du {
		goto b
	}
	ai = bE
	bF = ir
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn9572(m, aR, ai)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		e = t
		f = ai
		g = aR
		h = bF
		i = 9
		goto a
	}
	goto aD
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dv = bG + 16
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+1)))
	if iv&32 != 0 {
		goto cP
	}
	dw = dv
cQ:
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = ai
	ix = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = dw + ix
	goto b
cP:
	iw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = iw
	goto cQ
aF:
	aU = 0
	iz = m.G1
	if iz == 2 {
		goto cR
	}
	j = n
	dx = aU
	dy = aU
cS:
	iH = m.G1
	if iH == 2 {
		goto cT
	}
	dz = aU
cU:
	iO = m.G1
	if iO == 0 {
		goto cV
	}
	aV = dx
	bI = dy
	dB = aU
cW:
	iP = m.G1
	if iP == 0 {
		goto cX
	}
	bJ = aV
	aW = bI
cY:
	iQ = m.G1
	if aW != 0 {
		goto cZ
	}
	dE = 1
c0:
	bK = 0
	iR = m.G1
	if base.B2i32(iR == bK)|base.B2i32(dz == bK) != 0 {
		goto c1
	}
	dF = bK
c2:
	if dF != 0 {
		goto c3
	}
	bL = bJ
c4:
	iU = m.G1
	if iU == 0 {
		goto c5
	}
	dG = bL
	dH = aW
c6:
	F = dG
	bM = dH
c7:
	iY = m.G1
	if iY == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	jc = m.G1
	if jc == 1 {
		e = u
		f = aS
		g = n
		h = aT
		i = 10
		goto a
	}
	bP = aj
	goto aG
cR:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 12
	iD = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(bH)))
	iF = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	j = iE
	dx = iF
	dy = iG
	goto cS
c9:
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = 0
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 4
	i8 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = j
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = aW
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 12
	aj = 0
	goto d
cT:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	dz = iN
	goto cU
cV:
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = dA
	bI = -17
	dB = base.B2i32(uint32(dA&532676608) < 12582912)
	goto cW
cX:
	if dB != 0 {
		F = aV
		bM = bI
		goto c7
	}
	dC = 127
	dD = int32(uint32(aV)>>22) & dC
	bJ = dD
	aW = base.B2i32(dD != dC)
	goto cY
cZ:
	dE = iQ
	goto c0
c1:
	dF = dE
	goto c2
c3:
	m.StepsLeft = b - 1
	iS = Fn4561(m, j)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		goto c9
	}
	bL = iS
	goto c4
c5:
	m.StepsLeft = b - 1
	iV = Fn4568(m, bL)
	a = m.M
	b = m.StepsLeft
	iW = *(*int32)(unsafe.Add(a, uint32(iV+12)))
	iX = *(*int32)(unsafe.Add(a, uint32(j)))
	dG = iX
	dH = -16 - iW
	goto c6
c8:
	if F&8192 == 0 {
		goto da
	}
	if F&1073745920 != 0 {
		goto db
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aj = i2
	goto d
da:
	if j == 0 {
		goto e
	}
	if j&3 != 0 {
		goto e
	}
	if F&31 != 26 {
		goto e
	}
	if F&118810 == 53274 {
		goto e
	}
	if F&131072 != 0 {
		goto dc
	}
	dI = 1610612736
dd:
	bN = dI
de:
	dJ = 66584576
	if bN&dJ != dJ {
		goto df
	}
	m.StepsLeft = b - 1
	i0 = Fn5597(m, j)
	a = m.M
	b = m.StepsLeft
	aj = i0 + bM
	goto d
e:
	iZ = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bN = iZ
	goto de
dc:
	dI = 1879048193
	goto dd
df:
	aj = bM + (int32(uint32(bN)>>17)&508 + 12)
	goto d
db:
	i1 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	aj = i1
	goto d
aH:
	dK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bQ = dK
	bR = base.B2i32(uint32(bP-dK) <= 16383)
	goto aI
aJ:
	if bR == 0 {
		aX = n
		dR = 16384
		goto aR
	}
	bS = base.I32_div_s(bQ, int32(2))
	bT = 2048
	jf = base.B2i32(bT < bS)
	if bT < bS {
		goto dg
	}
	dL = bT
dh:
	G = dL
	dM = jf
	goto aK
dg:
	dL = bS
	goto dh
aL:
	m.StepsLeft = b - 1
	Fn9572(m, n, G)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		e = u
		f = G
		g = n
		h = dM
		i = 11
		goto a
	}
	goto aM
aN:
	dP = n
	dQ = G
	goto aQ
aO:
	dO = dN
	goto aP
aS:
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = dR
	dS = aX + 16
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	if jl&32 != 0 {
		goto di
	}
	dT = dS
dj:
	jn = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = dT + jn
	goto b
di:
	jm = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = jm
	goto dj
aT:
	m.G0 = w + 16
	goto aU
}
func Fn2332(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, aP, aQ, aR, aS, aT, v, aU, aV, aW, aX, aY, f, R, ab, ac int32
	var n, aZ, a0, a1, a2, a3, a4, a5, g, a6, a7, a8, D, b, a9, o int32
	var ba, bb, ad, bc, ae, bd, w, h, be, af, bf, ag, bg, bh, bi, bj int32
	var bk, E, bl, bm, F, bn, bo, ah, bp, S, bq, br, ai, bs, bt, aj int32
	var ak, al, am, T, bu, bv, G, bw, bx, r, s, q, by, an, H, U int32
	var bz, ao, ap, d, aq, bA, bB, bC, bD, I, p, bE, bF, bG, bH, V int32
	var bI, bJ, ar, bK, as, bL, x, bM, at, bN, bO, bP, bQ, bR, J, bS int32
	var bT, K, bU, bV, bW, W, bX, bY, au, bZ, b0, av, aw, ax, ay, X int32
	var b1, b2, L, b3, b4, y, z, b5, Y, az, aA, aB, A, b6, aC, N int32
	var e, b7, b8, b9, aD, ca, aE, cb, B, cc, aF, cd, ce, cf, cg, ch int32
	var O, ci, cj, P, ck, cl, cm, Z, cn, co, cp, cq, cr, aG, aH, aI int32
	var cs, ct, Q, cu, cv, t, cw, cx, aJ, aa, aK, aL, cy, cz, cA, aM int32
	var aN, cB, aO, cC, i, j, k, l, cD, cE, cF, cG, cH, cI, C, cJ int32
	var cK, cL int32
	_, _, _, _, _, _ = br, bs, bY, bZ, co, cq
	u = 0
	aP = m.G1
	if aP == 2 {
		goto e
	}
	f = l0
	R = u
	ab = u
	ac = u
	n = u
f:
	aZ = m.G1
	if aZ == 2 {
		goto g
	}
	g = u
h:
	a6 = m.G1
	if a6 == 0 {
		goto i
	}
	D = ab
	b = ac
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	w = R
	h = D
l:
	be = m.G1
	if w != 0 {
		goto m
	}
	af = 1
n:
	if af != 0 {
		goto o
	}
p:
	bi = m.G1
	if bi == 0 {
		goto q
	}
	E = w
r:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	F = E
t:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	S = F
v:
	bq = m.G1
	if bq == 0 {
		goto w
	}
	ak = S
	al = n
x:
	am = ak
	T = al
y:
	bu = m.G1
	if bu == 0 {
		goto z
	}
	G = am
A:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
C:
	r = G
	s = h
	q = T
b:
	by = m.G1
	if by == 0 {
		goto D
	}
	H = r
	U = s
E:
	bz = m.G1
	if H != 0 {
		goto F
	}
	ao = 1
G:
	if ao != 0 {
		goto H
	}
	aA = H
	aB = U
	A = q
I:
	b6 = m.G1
	if b6 == 0 {
		goto J
	}
	N = aA
	e = aB
K:
	b7 = m.G1
	if b7 == 0 {
		goto L
	}
	B = N
M:
	cc = m.G1
	if B != 0 {
		goto N
	}
	aF = 1
O:
	if aF != 0 {
		goto P
	}
Q:
	cg = m.G1
	if cg == 0 {
		goto R
	}
	O = B
S:
	ci = m.G1
	if ci == 0 {
		goto T
	}
	P = O
U:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(g == 8) != 0 {
		goto V
	}
	Z = P
W:
	cn = m.G1
	if cn == 0 {
		goto X
	}
	aH = Z
Y:
	aI = aH
Z:
	cs = m.G1
	if cs == 0 {
		goto aa
	}
	Q = aI
ab:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(g == 9) != 0 {
		goto ac
	}
ad:
	t = Q
c:
	cw = m.G1
	cx = m.G1
	if cx != 0 {
		goto ae
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+76))
	aa = aJ
	aK = base.B2i32(aJ == 0)
af:
	if aK != 0 {
		goto ag
	}
	aL = 1
ah:
	if aL != 0 {
		goto ai
	}
aj:
	cA = m.G1
	if cA == 0 {
		goto ak
	}
al:
	m.StepsLeft = c
	return
e:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = aU
	R = aY
	ab = aV
	ac = aW
	n = aX
	goto f
a:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = l
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = k
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 20
	m.StepsLeft = c
	return
g:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	g = a5
	goto h
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	D = base.B2i32(a8 == 0)
	b = a7
	goto j
k:
	if D != 0 {
		r = R
		s = D
		q = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+200))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(ba) <= uint32(o) {
		goto am
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bb) <= uint32(o) {
		goto an
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(o) < uint32(bc)) {
		ae = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(o))) = ae
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = o
		r = ae
		s = o
		q = n
		goto b
	}
am:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+552))
	w = base.B2i32(bd == 0)
	h = o
	goto l
an:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = o
	r = ad
	s = o
	q = n
	goto b
m:
	af = be
	goto n
o:
	bf = m.G1
	ag = 0
	if base.B2i32(bf == ag)|base.B2i32(g == ag) != 0 {
		goto ao
	}
ap:
	bh = m.G1
	if bh == 0 {
		r = w
		s = h
		q = n
		goto b
	}
	goto p
ao:
	m.StepsLeft = c - 1
	Fn2242(m, b, h)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		i = w
		j = h
		k = n
		l = 0
		goto a
	}
	goto ap
q:
	bj = base.B2i32(h == 0)
	if h == 0 {
		r = bj
		s = h
		q = n
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, _consts[6]))
	E = base.B2i32(bk == 0)
	goto r
s:
	if E != 0 {
		am = E
		T = n
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, _consts[7]))
	F = bm
	goto t
u:
	m.StepsLeft = c - 1
	bo = m.T0[F].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c = m.StepsLeft
	ah = 1
	bp = m.G1
	if bp == ah {
		i = F
		j = h
		k = n
		l = ah
		goto a
	}
	S = bo
	goto v
w:
	br = 28480488
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = ai - S
	bs = 28480524
	bt = *(*int32)(unsafe.Add(a, _consts[9]))
	aj = bt - 1
	*(*int32)(unsafe.Add(a, _consts[9])) = aj
	ak = aj
	al = ai
	goto x
z:
	bv = *(*int32)(unsafe.Add(a, _consts[10]))
	G = bv
	goto A
B:
	m.StepsLeft = c - 1
	m.T0[G].(func(*base.Module, int32))(m, h)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		i = G
		j = h
		k = T
		l = 2
		goto a
	}
	goto C
D:
	an = *(*int32)(unsafe.Add(a, uint32(f)+124))
	H = base.B2i32(an == 0)
	U = an
	goto E
F:
	ao = bz
	goto G
H:
	ap = H
	d = U
	aq = q
aq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bA = m.G1
	if bA == 0 {
		goto ar
	}
	I = ap
	p = aq
as:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 3) != 0 {
		goto at
	}
au:
	bG = m.G1
	if bG == 0 {
		goto av
	}
	V = I
aw:
	bI = m.G1
	if bI == 0 {
		goto ax
	}
	x = V
ay:
	bM = m.G1
	if x != 0 {
		goto az
	}
	at = 1
aA:
	if at != 0 {
		goto aB
	}
aC:
	bQ = m.G1
	if bQ == 0 {
		goto aD
	}
	J = x
aE:
	bS = m.G1
	if bS == 0 {
		goto aF
	}
	K = J
aG:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 5) != 0 {
		goto aH
	}
	W = K
aI:
	bX = m.G1
	if bX == 0 {
		goto aJ
	}
	aw = W
	ax = p
aK:
	ay = aw
	X = ax
aL:
	b1 = m.G1
	if b1 == 0 {
		goto aM
	}
	L = ay
aN:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 6) != 0 {
		goto aO
	}
aP:
	y = L
	z = X
d:
	b5 = m.G1
	if b5 == 0 {
		goto aQ
	}
	az = d
aR:
	aA = y
	aB = az
	A = z
	goto I
ar:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = bD
	p = bC
	goto as
at:
	m.StepsLeft = c - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, b, I)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = I
		j = d
		k = p
		l = 3
		goto a
	}
	goto au
av:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+380))
	V = base.B2i32(uint32(bH) <= uint32(d))
	goto aw
ax:
	if V != 0 {
		goto aS
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bJ) <= uint32(d) {
		goto aT
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(bK)) {
		as = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = as
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		y = as
		z = p
		goto d
	}
aS:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+552))
	x = base.B2i32(bL == 0)
	goto ay
aT:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	y = ar
	z = p
	goto d
az:
	at = bM
	goto aA
aB:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(g == 4) != 0 {
		goto aU
	}
aV:
	bP = m.G1
	if bP == 0 {
		y = x
		z = p
		goto d
	}
	goto aC
aU:
	m.StepsLeft = c - 1
	Fn2242(m, b, d)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		i = x
		j = d
		k = p
		l = 4
		goto a
	}
	goto aV
aD:
	bR = *(*int32)(unsafe.Add(a, _consts[6]))
	J = base.B2i32(bR == 0)
	goto aE
aF:
	if J != 0 {
		ay = J
		X = p
		goto aL
	}
	bT = *(*int32)(unsafe.Add(a, _consts[7]))
	K = bT
	goto aG
aH:
	m.StepsLeft = c - 1
	bV = m.T0[K].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		i = K
		j = d
		k = p
		l = 5
		goto a
	}
	W = bV
	goto aI
aJ:
	bY = 28480488
	au = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = au - W
	bZ = 28480524
	b0 = *(*int32)(unsafe.Add(a, _consts[9]))
	av = b0 - 1
	*(*int32)(unsafe.Add(a, _consts[9])) = av
	aw = av
	ax = au
	goto aK
aM:
	b2 = *(*int32)(unsafe.Add(a, _consts[10]))
	L = b2
	goto aN
aO:
	m.StepsLeft = c - 1
	m.T0[L].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		i = L
		j = d
		k = X
		l = 6
		goto a
	}
	goto aP
aQ:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+124))
	if Y != 0 {
		ap = y
		d = Y
		aq = z
		goto aq
	}
	az = Y
	goto aR
J:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+72))
	N = base.B2i32(aC == 0)
	e = aC
	goto K
L:
	if N != 0 {
		t = N
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(b8) <= uint32(e) {
		goto aW
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(b9) <= uint32(e) {
		goto aX
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(e) < uint32(ca)) {
		aE = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = aE
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
		t = aE
		goto c
	}
aW:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+552))
	B = base.B2i32(cb == 0)
	goto M
aX:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e
	t = aD
	goto c
N:
	aF = cc
	goto O
P:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 7) != 0 {
		goto aY
	}
aZ:
	cf = m.G1
	if cf == 0 {
		t = B
		goto c
	}
	goto Q
aY:
	m.StepsLeft = c - 1
	Fn2242(m, b, e)
	a = m.M
	c = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		i = B
		j = e
		k = A
		l = 7
		goto a
	}
	goto aZ
R:
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	O = base.B2i32(ch == 0)
	goto S
T:
	if O != 0 {
		aI = O
		goto Z
	}
	cj = *(*int32)(unsafe.Add(a, _consts[7]))
	P = cj
	goto U
V:
	m.StepsLeft = c - 1
	cl = m.T0[P].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		i = P
		j = e
		k = A
		l = 8
		goto a
	}
	Z = cl
	goto W
X:
	co = 28480488
	cp = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = cp - Z
	cq = 28480524
	cr = *(*int32)(unsafe.Add(a, _consts[9]))
	aG = cr - 1
	*(*int32)(unsafe.Add(a, _consts[9])) = aG
	aH = aG
	goto Y
aa:
	ct = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = ct
	goto ab
ac:
	m.StepsLeft = c - 1
	m.T0[Q].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		i = Q
		j = e
		k = A
		l = 9
		goto a
	}
	goto ad
ae:
	aa = e
	aK = t
	goto af
ag:
	aL = cw
	goto ah
ai:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 10) != 0 {
		goto a0
	}
a1:
	goto aj
a0:
	m.StepsLeft = c - 1
	Fn2488(m, b, aa)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		i = t
		j = aa
		k = A
		l = 10
		goto a
	}
	goto a1
ak:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+328))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aM - aN
	if aM == aN {
		goto a2
	}
	aO = 0
a3:
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(aO)
	cC = *(*int32)(unsafe.Add(a, uint32(f)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cC
	goto al
a2:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+334)))
	aO = cB
	goto a3
}
func Fn2401(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bk, bl, bm, bn, bo, v, bp, bq, br, bs, bt, bu, c, I, i int32
	var ag, ah, ai, bv, bw, bx, by, bz, bA, bB, j, bC, bD, J, bE, aA int32
	var bF, aB, bG, bH, bI, bJ, d, bK, bL, K, bM, L, bN, aC, N, bO int32
	var aj, A, aD, aE, aF, aG, ak, aH, aI, aJ, al, aK, aL, bP, B, aM int32
	var aN, aO, e, am, k, bQ, O, bR, h, bS, bT, bU, aP, bV, aQ, bW int32
	var C, bX, aR, bY, aS, bZ, b0, b1, b2, P, b3, b4, Q, b5, b6, b7 int32
	var an, b8, b9, aT, ca, cb, aU, aV, aW, aX, R, cc, cd, D, ce, cf int32
	var cg, S, ao, ch, ci, w, x, y, cj, ck, T, cl, aY, cm, cn, co int32
	var cp, cq, cr, aZ, a0, U, a1, cs, f, V, a2, l, ct, W, cu, a3 int32
	var cv, ap, X, cw, a4, cx, a5, Y, cy, cz, cA, aq, cB, cC, a6, a7 int32
	var ar, cD, Z, cE, cF, E, a8, cG, cH, as, cI, a9, ba, at, cJ, cK int32
	var bb, cL, au, cM, bc, u, aa, cN, bd, cO, cP, be, cQ, cR, av, cS int32
	var ab, aw, cT, cU, cV, bf, ac, ax, cW, F, cX, bg, ad, ae, cY, cZ int32
	var ay, c0, bh, af, c1, n, o, p, q, r, s, c2, c3, c4, c5, c6 int32
	var c7, z, c8, c9, da int32
	var db, G, az, dc, g, bi, bj, t int64
	_, _ = b9, ca
	H = 0
	bk = m.G1
	if bk == 2 {
		goto k
	}
	c = l0
	I = l1
	G = l2
	i = l3
	ag = H
	ah = H
	ai = H
l:
	bv = m.G1
	if bv == 2 {
		goto m
	}
	j = H
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	J = I
p:
	bE = m.G1
	if J != 0 {
		goto q
	}
	aA = 1
r:
	if aA != 0 {
		goto s
	}
t:
	bI = m.G1
	if bI == 0 {
		goto u
	}
	d = J
v:
	bK = m.G1
	if bK == 0 {
		goto w
	}
	g = G
	e = ag
	am = ah
	k = ai
x:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	O = am
z:
	bR = m.G1
	if bR == 0 {
		goto A
	}
	h = O
B:
	bS = m.G1
	if bS == 0 {
		goto C
	}
	C = i
D:
	bX = m.G1
	if C != 0 {
		goto E
	}
	aR = 1
F:
	if aR != 0 {
		goto G
	}
H:
	b1 = m.G1
	if b1 == 0 {
		goto I
	}
	P = C
J:
	b3 = m.G1
	if b3 == 0 {
		goto K
	}
	Q = P
L:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(j == 2) != 0 {
		goto M
	}
	an = Q
N:
	b8 = m.G1
	if b8 == 0 {
		goto O
	}
	aV = an
	aW = e
P:
	aX = aV
	R = aW
Q:
	cc = m.G1
	if cc == 0 {
		goto R
	}
	D = aX
S:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(j == 3) != 0 {
		goto T
	}
U:
	cg = m.G1
	if cg == 0 {
		w = D
		x = R
		y = h
		goto b
	}
	S = D
	ao = R
V:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(j == 4) != 0 {
		goto W
	}
X:
	w = S
	x = ao
	y = h
b:
	cj = m.G1
	if cj == 0 {
		goto Y
	}
	T = d
Z:
	cl = m.G1
	if T != 0 {
		goto aa
	}
	aY = 1
ab:
	if aY != 0 {
		goto ac
	}
ad:
	cp = m.G1
	if cp == 0 {
		goto ae
	}
h:
	cr = m.G1
	if cr == 0 {
		goto af
	}
	f = T
	V = w
	a2 = x
	l = y
ag:
	ct = m.G1
	if ct != 0 {
		goto ah
	}
	W = base.B2i32(V != -1)
ai:
	cu = m.G1
	if cu == 0 {
		goto aj
	}
	ap = V
	X = W
ak:
	cw = m.G1
	if cw == 0 {
		goto al
	}
	Y = ap
am:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(j == 6) != 0 {
		goto an
	}
	aq = X
ao:
	cB = m.G1
	if cB == 0 {
		goto ap
	}
	a6 = aq
aq:
	a7 = Y
	ar = a6
ar:
	cD = m.G1
	if cD == 0 {
		goto as
	}
	E = a7
	a8 = ar
at:
	cG = m.G1
	if cG == 0 {
		goto au
	}
	as = a8
av:
	cI = m.G1
	if cI|as == 0 {
		goto aw
	}
	at = as
ax:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(j == 7) != 0 {
		goto ay
	}
az:
	bb = at
aA:
	cL = m.G1
	if cL == 0 {
		goto aB
	}
	au = bb
aC:
	cM = m.G1
	if cM == 0 {
		goto aD
	}
	u = E
	aa = au
aE:
	cN = m.G1
	if cN == 0 {
		goto aF
	}
	ab = u
	aw = aa
aG:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(j == 8) != 0 {
		goto aH
	}
	bf = aw
aI:
	ac = ab
	ax = bf
i:
	cW = m.G1
	if cW == 0 {
		goto aJ
	}
	F = ac
aK:
	cX = m.G1
	if cX == 0 {
		goto aL
	}
	bg = l
aM:
	ad = F
	ae = bg
e:
	cY = m.G1
	if cY == 0 {
		goto aN
	}
aO:
	ay = ad
j:
	c0 = m.G1
	if c0 != 0 {
		goto aP
	}
	bh = 0
aQ:
	af = bh
f:
	c1 = m.G1
	if c1 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 32
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	db = *(*int64)(unsafe.Add(a, uint32(v)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	br = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bp
	I = bu
	G = db
	i = bq
	ag = br
	ah = bs
	ai = bt
	goto l
a:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = s
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = n
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = r
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 32
	m.StepsLeft = b
	return 0
m:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	j = bB
	goto n
o:
	if I != 0 {
		d = I
		goto v
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	J = base.B2i32(bD&144 == 0)
	goto p
q:
	aA = bE
	goto r
s:
	bF = m.G1
	aB = 0
	if base.B2i32(bF == aB)|base.B2i32(j == aB) != 0 {
		goto aS
	}
aT:
	bH = m.G1
	if bH == 0 {
		ay = i
		goto j
	}
	goto t
aS:
	m.StepsLeft = b - 1
	Fn2316(m, c)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		n = J
		t = G
		o = i
		p = ag
		q = ah
		r = ai
		s = 0
		goto a
	}
	goto aT
u:
	bJ = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bJ)
	ay = i
	goto j
w:
	if G < 0 {
		goto aU
	}
	az = G
	aN = 2
aV:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dc = int64(*(*int32)(unsafe.Add(a, uint32(aO)+128)))
	g = az
	e = aO
	am = aN
	k = base.B2i32(az <= dc)
	goto x
aU:
	if d&3 == 0 {
		A = d
		goto c
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bL == 0 {
		goto aW
	}
	K = d + 1
	if K&3 == 0 {
		A = K
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bM == 0 {
		B = K
		goto d
	}
	L = d + 2
	if L&3 == 0 {
		A = L
		goto c
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bN == 0 {
		B = L
		goto d
	}
	aC = 3
	N = d + aC
	if N&aC == 0 {
		A = N
		goto c
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bO == 0 {
		B = N
		goto d
	}
	aj = d + 4
	if aj&3 != 0 {
		B = aj
		goto d
	}
	A = aj
c:
	aD = A - 5
	aE = A - 4
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = 4
	aG = aD + aF
	ak = aE + aF
	aH = *(*int32)(unsafe.Add(a, uint32(ak)))
	aI = -2139062144
	if (16843008-aH|aH)&aI == aI {
		aD = aG
		aE = ak
		goto aX
	}
	aJ = aG
	al = ak
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = 1
	aL = aJ + aK
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bP != 0 {
		aJ = aL
		al = al + aK
		goto aY
	}
	B = aL
d:
	aM = B - d
aZ:
	az = base.I64_extend_i32_u(aM)
	aN = 514
	goto aV
aW:
	aM = 0
	goto aZ
y:
	if k != 0 {
		f = d
		V = i
		a2 = e
		l = am
		goto ag
	}
	O = base.B2i32(4294967293 < uint32(i-1))
	goto z
A:
	if O != 0 {
		w = i
		x = e
		y = O
		goto b
	}
	h = base.B2i32(i != 1420)
	goto B
C:
	if h != 0 {
		S = i
		ao = e
		goto V
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if uint32(bT) <= uint32(d) {
		goto a0
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(bU) <= uint32(d) {
		goto a1
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if !(uint32(d) < uint32(bV)) {
		aQ = *(*int32)(unsafe.Add(a, uint32(e)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = aQ
		*(*int32)(unsafe.Add(a, uint32(e)+360)) = d
		w = aQ
		x = e
		y = h
		goto b
	}
a0:
	bW = *(*int32)(unsafe.Add(a, uint32(e)+552))
	C = base.B2i32(bW == 0)
	goto D
a1:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = d
	w = aP
	x = e
	y = h
	goto b
E:
	aR = bX
	goto F
G:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(j == 1) != 0 {
		goto a2
	}
a3:
	b0 = m.G1
	if b0 == 0 {
		w = C
		x = e
		y = h
		goto b
	}
	goto H
a2:
	m.StepsLeft = b - 1
	Fn2242(m, e, d)
	a = m.M
	b = m.StepsLeft
	aS = 1
	bZ = m.G1
	if bZ == aS {
		n = d
		t = g
		o = C
		p = e
		q = h
		r = k
		s = aS
		goto a
	}
	goto a3
I:
	b2 = *(*int32)(unsafe.Add(a, _consts[6]))
	P = base.B2i32(b2 == 0)
	goto J
K:
	if P != 0 {
		aX = P
		R = e
		goto Q
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = b4
	goto L
M:
	m.StepsLeft = b - 1
	b6 = m.T0[Q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		n = d
		t = g
		o = Q
		p = e
		q = h
		r = k
		s = 2
		goto a
	}
	an = b6
	goto N
O:
	b9 = 28480488
	aT = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = aT - an
	ca = 28480524
	cb = *(*int32)(unsafe.Add(a, _consts[9]))
	aU = cb - 1
	*(*int32)(unsafe.Add(a, _consts[9])) = aU
	aV = aU
	aW = aT
	goto P
R:
	cd = *(*int32)(unsafe.Add(a, _consts[10]))
	D = cd
	goto S
T:
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		n = d
		t = g
		o = D
		p = R
		q = h
		r = k
		s = 3
		goto a
	}
	goto U
W:
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		n = d
		t = g
		o = S
		p = ao
		q = h
		r = k
		s = 4
		goto a
	}
	goto X
Y:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	T = base.B2i32(ck&144 == 0)
	goto Z
aa:
	aY = cl
	goto ab
ac:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(j == 5) != 0 {
		goto a4
	}
a5:
	co = m.G1
	if co == 0 {
		goto h
	}
	goto ad
a4:
	m.StepsLeft = b - 1
	Fn2316(m, c)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		n = T
		t = g
		o = w
		p = x
		q = y
		r = k
		s = 5
		goto a
	}
	goto a5
ae:
	cq = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(cq)
	goto h
af:
	aZ = 18
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if a0 == 0 {
		af = aZ
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(a0)+288))
	if U == 0 {
		af = aZ
		goto f
	}
	a1 = 18
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = a1
	cs = *(*int32)(unsafe.Add(a, uint32(U)+40))
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = cs + 1
	m.StepsLeft = b
	return a1
ah:
	W = a2
	goto ai
aj:
	if W != 0 {
		E = V
		a8 = W
		goto at
	}
	bi = 31
	if uint64(g) <= uint64(bi) {
		goto a6
	}
	bj = g
a7:
	a3 = base.I32_wrap_i64(bj) + 1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = base.B2i32(cv < a3)
	X = a3
	goto ak
a6:
	bj = bi
	goto a7
al:
	if ap != 0 {
		Y = 7
		goto am
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a4
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	a5 = cx & 45
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(a5)
	a7 = a5
	ar = a4
	goto ar
an:
	m.StepsLeft = b - 1
	cz = Fn2312(m, c, X, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		n = f
		t = g
		o = Y
		p = X
		q = l
		r = k
		s = 6
		goto a
	}
	aq = cz
	goto ao
ap:
	if aq != 0 {
		af = Y
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a6 = cC
	goto aq
as:
	Z = base.I32_wrap_i64(g)
	if Z != 0 {
		goto a8
	}
a9:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+cE))) = uint8(cF)
	ad = Z
	ae = l
	goto e
a8:
	base.MemoryCopy(m, ar, f, Z)
	goto a9
au:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	as = cH & 144
	goto av
aw:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ba = base.B2i32(a9 == 0)
	if a9 == 0 {
		bb = ba
		goto aA
	}
	at = ba
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2384(m, c)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		n = f
		t = g
		o = E
		p = at
		q = l
		r = k
		s = 7
		goto a
	}
	goto az
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	au = base.B2i32(E != 1420)
	goto aC
aD:
	if au != 0 {
		F = E
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	bc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = bc
	aa = base.B2i32(bc == 0)
	goto aE
aF:
	if aa != 0 {
		av = aa
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)+384))
	cO = base.B2i32(uint32(bd) <= uint32(f))
	if uint32(bd) <= uint32(f) {
		av = cO
		goto g
	}
	cP = *(*int32)(unsafe.Add(a, uint32(u)+372))
	if uint32(cP) <= uint32(f) {
		ac = u
		ax = 128
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(u)+376))
	cQ = base.B2i32(uint32(f) < uint32(be))
	if uint32(f) < uint32(be) {
		av = cQ
		goto g
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(u)+334)))
	ac = u
	ax = cR
	goto i
g:
	cS = *(*int32)(unsafe.Add(a, _consts[7]))
	ab = cS
	aw = av
	goto aG
aH:
	m.StepsLeft = b - 1
	cU = m.T0[ab].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		n = f
		t = g
		o = ab
		p = aw
		q = l
		r = k
		s = 8
		goto a
	}
	bf = cU
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ax
	ad = ac
	ae = l
	goto e
aL:
	if F != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = F
		bg = l | 4096
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	ad = F
	ae = l | 8192
	goto e
aN:
	cZ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(cZ)
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(g)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ae)
	goto aO
aP:
	bh = ay
	goto aQ
aR:
	m.StepsLeft = b
	return af
}
func Fn2973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, aZ, a0, a1, a2, a3, f, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, e, E, w, aa, ab, ac, ad, i, ae, az, af, aA int32
	var F, bh, bi, bj, bk, bl, bm, bn, j, bo, bp, aB, bq, N, G, br int32
	var aC, bs, bt, g, aD, bu, b, bv, bw, O, bx, by, aE, bz, d, bA int32
	var aF, bB, bC, bD, P, bE, aG, bF, bG, bH, bI, bJ, ag, bK, bL, bM int32
	var Q, H, ah, bN, bO, bP, bQ, bR, bS, bT, ai, bU, aH, bV, bW, l int32
	var bX, bY, aI, bZ, b0, b1, b2, aJ, aK, b3, b4, b5, b6, b7, b8, aj int32
	var b9, ca, cb, ak, cc, aL, al, x, cd, ce, cf, cg, am, an, ch, aM int32
	var I, J, ci, aN, cj, ck, cl, ao, cm, R, cn, co, S, cp, cq, T int32
	var cr, cs, ct, A, cu, cv, cw, U, y, cx, cy, cz, v, cA, cB, V int32
	var cC, cD, cE, ap, cF, cG, cH, aq, cI, cJ, cK, ar, cL, aO, as, at int32
	var cM, cN, W, cO, cP, cQ, aP, X, Y, Z, cR, au, k, av, cS, K int32
	var B, L, cT, aQ, aR, cU, aw, ax, cV, ay, cW, cX, cY, aS, aT, cZ int32
	var n, o, p, q, r, s, t, u, c0, c1, c2, c3, c4, c5, h, c6 int32
	var c7, c8 int32
	var C, aU, aV, aW, aX, z, aY int64
	_, _ = cG, cJ
	D = 0
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	e = l0
	E = l1
	w = l2
	aa = l3
	ab = l4
	ac = l5
	ad = l6
	i = l7
	ae = l8
	az = D
	af = D
	aA = D
	F = D
i:
	bh = m.G1
	if bh == 2 {
		goto j
	}
	j = D
k:
	bo = m.G1
	if bo == 0 {
		goto l
	}
	N = az
	G = aA
m:
	br = m.G1
	aC = 0
	if base.B2i32(br == aC)|base.B2i32(j == aC) != 0 {
		goto n
	}
	g = af
o:
	if g != 0 {
		goto p
	}
	aD = G + 12
q:
	bu = m.G1
	if bu != 0 {
		goto r
	}
	b = aD
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
	O = E
u:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	d = O
w:
	bA = m.G1
	if bA == 0 {
		goto x
	}
	P = F
y:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	aL = d
A:
	al = aL
	x = P
B:
	cd = m.G1
	if cd == 0 {
		goto C
	}
	an = al
D:
	ch = m.G1
	if ch == 0 {
		goto E
	}
	I = an
	J = w
F:
	ci = m.G1
	if I != 0 {
		goto G
	}
	aN = 1
H:
	if aN != 0 {
		goto I
	}
	R = J
J:
	cn = m.G1
	if cn == 0 {
		goto K
	}
	S = I
L:
	cp = m.G1
	if cp == 0 {
		goto M
	}
	T = S
N:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(j == 4) != 0 {
		goto O
	}
	A = T
P:
	cu = m.G1
	if cu == 0 {
		goto Q
	}
	U = R
	y = i
R:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(j == 5) != 0 {
		goto S
	}
	v = A
T:
	cA = m.G1
	if cA == 0 {
		goto U
	}
	V = U
V:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(j == 6) != 0 {
		goto W
	}
	ap = V
X:
	cF = m.G1
	if cF == 0 {
		goto Y
	}
	aO = v
	as = ap
	at = y
Z:
	cM = m.G1
	if cM == 0 {
		goto aa
	}
	W = aO
ab:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(j == 7) != 0 {
		goto ac
	}
	aP = as
ad:
	X = W
	Y = aP
	Z = at
ae:
	cR = m.G1
	if cR == 0 {
		goto af
	}
	au = X
	k = Y
	av = Z
e:
	cS = m.G1
	if cS == 0 {
		goto ag
	}
ah:
	K = au
	B = k
	L = av
b:
	cT = m.G1
	if cT == 0 {
		goto ai
	}
	aw = e
	ax = K
aj:
	cV = m.G1
	if cV == 0 {
		goto ak
	}
	ay = ax
al:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(j == 8) != 0 {
		goto am
	}
an:
	cY = m.G1
	if cY != 0 {
		goto ao
	}
	aS = 0
ap:
	aT = aS
aq:
	cZ = m.G1
	if cZ == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 52
	a3 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+40))
	be = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = a4
	E = bg
	w = a5
	aa = a6
	ab = a7
	ac = a8
	ad = a9
	i = ba
	ae = bb
	az = bc
	af = bd
	aA = be
	F = bf
	goto i
a:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = u
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = t
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 52
	m.StepsLeft = c
	return 0
j:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	j = bn
	goto k
l:
	bp = m.G0
	aB = bp - 80
	m.G0 = aB
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	N = bq
	G = aB
	goto m
n:
	m.StepsLeft = c - 1
	bs = Fn2267(m, N, 68)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		n = e
		o = E
		p = w
		q = i
		r = N
		s = af
		t = F
		u = 0
		goto a
	}
	g = bs
	goto o
p:
	aD = g
	goto q
r:
	b = N
	goto s
t:
	if E != 0 {
		al = E
		x = F
		goto B
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	O = bw
	goto u
v:
	m.StepsLeft = c - 1
	by = Fn2267(m, O, 53)
	a = m.M
	c = m.StepsLeft
	aE = 1
	bz = m.G1
	if bz == aE {
		n = e
		o = O
		p = w
		q = i
		r = b
		s = g
		t = F
		u = aE
		goto a
	}
	d = by
	goto w
x:
	if d != 0 {
		goto as
	}
at:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	P = bD
	goto y
as:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(d))) = C
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = C
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aF
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = C
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(aF)
	bB = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(bB)
	bC = 180
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 52
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	goto at
z:
	aG = 0
	bF = m.G1
	if bF == 2 {
		goto au
	}
	Q = P
	H = d
	ah = aG
av:
	bN = m.G1
	if bN == 2 {
		goto aw
	}
	ai = aG
ax:
	bU = m.G1
	aH = 0
	if base.B2i32(bU == aH)|base.B2i32(ai == aH) != 0 {
		goto ay
	}
	l = ah
az:
	bX = m.G1
	if bX == 0 {
		goto aA
	}
aB:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(ai == 1) != 0 {
		goto aC
	}
aD:
	b0 = m.G1
	if b0 == 0 {
		goto aE
	}
aF:
	b1 = m.G1
	if b1 == 0 {
		goto aG
	}
f:
	b2 = m.G1
	if b2 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cc = m.G1
	if cc == 1 {
		n = e
		o = d
		p = w
		q = i
		r = b
		s = g
		t = P
		u = 2
		goto a
	}
	aL = ak
	goto A
au:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 12
	bJ = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(ag)))
	bL = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	Q = bK
	H = bM
	ah = bL
	goto av
g:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aK
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = Q
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aJ
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	ak = 0
	goto c
aw:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ai = bT
	goto ax
ay:
	m.StepsLeft = c - 1
	bV = Fn2267(m, Q, 72)
	a = m.M
	c = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		aJ = ah
		aK = 0
		goto g
	}
	l = bV
	goto az
aA:
	if l != 0 {
		goto aF
	}
	if H == 0 {
		goto f
	}
	goto aB
aC:
	m.StepsLeft = c - 1
	Fn2243(m, Q, H)
	a = m.M
	c = m.StepsLeft
	aI = 1
	bZ = m.G1
	if bZ == aI {
		aJ = l
		aK = aI
		goto g
	}
	goto aD
aE:
	ak = l
	goto c
aG:
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	goto f
aH:
	ak = l
	goto c
C:
	ce = 139
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	cf = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(cf)
	cg = *(*int32)(unsafe.Add(a, uint32(e)+100))
	am = cg + 1
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	an = am
	goto D
E:
	if w != 0 {
		K = an
		B = w
		L = i
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	I = base.B2i32(aM == 0)
	J = aM
	goto F
G:
	aN = ci
	goto H
I:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(j == 3) != 0 {
		goto aI
	}
	ao = J
aJ:
	cm = m.G1
	if cm == 0 {
		X = I
		Y = ao
		Z = i
		goto ae
	}
	R = ao
	goto J
aI:
	m.StepsLeft = c - 1
	ck = Fn2267(m, J, 56)
	a = m.M
	c = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		n = e
		o = I
		p = J
		q = i
		r = b
		s = g
		t = x
		u = 3
		goto a
	}
	ao = ck
	goto aJ
K:
	co = *(*int32)(unsafe.Add(a, _consts[6]))
	S = base.B2i32(co == 0)
	goto L
M:
	if S != 0 {
		aO = S
		as = R
		at = i
		goto Z
	}
	cq = *(*int32)(unsafe.Add(a, _consts[11]))
	T = cq
	goto N
O:
	m.StepsLeft = c - 1
	cs = m.T0[T].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	c = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		n = e
		o = T
		p = R
		q = i
		r = b
		s = g
		t = x
		u = 4
		goto a
	}
	A = cs
	goto P
Q:
	cv = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(cv) <= 55 {
		goto aK
	}
aL:
	aU = *(*int64)(unsafe.Add(a, _consts[13]))
	if aU <= 0 {
		goto d
	}
	aV = base.I64_extend_i32_s(A)
	aW = int64(*(*uint32)(unsafe.Add(a, _consts[8])))
	if aU-aV <= aW {
		goto aM
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 0
d:
	cw = *(*int32)(unsafe.Add(a, _consts[15]))
	U = 0
	y = cw
	goto R
aK:
	*(*int32)(unsafe.Add(a, _consts[12])) = 56
	goto aL
aM:
	*(*int32)(unsafe.Add(a, _consts[14])) = 1
	aX = *(*int64)(unsafe.Add(a, _consts[16]))
	if aX == 0 {
		goto d
	}
	if aW < aX-aV {
		goto d
	}
	K = A
	B = 0
	L = i
	goto b
S:
	m.StepsLeft = c - 1
	cy = m.T0[y].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		n = e
		o = A
		p = U
		q = y
		r = b
		s = g
		t = x
		u = 5
		goto a
	}
	v = cy
	goto T
U:
	if v == 0 {
		K = v
		B = U
		L = y
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, _consts[7]))
	V = cB
	goto V
W:
	m.StepsLeft = c - 1
	cD = m.T0[V].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	c = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		n = e
		o = v
		p = V
		q = y
		r = b
		s = g
		t = x
		u = 6
		goto a
	}
	ap = cD
	goto X
Y:
	cG = 28480488
	cH = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = cH + ap
	*(*int32)(unsafe.Add(a, _consts[8])) = aq
	cI = *(*int32)(unsafe.Add(a, _consts[17]))
	if uint32(cI) < uint32(aq) {
		goto aN
	}
aO:
	cJ = 28480524
	cK = *(*int32)(unsafe.Add(a, _consts[9]))
	ar = cK + 1
	*(*int32)(unsafe.Add(a, _consts[9])) = ar
	cL = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(cL) < uint32(ar) {
		goto aP
	}
aQ:
	au = v
	k = v
	av = y
	goto e
aN:
	*(*int32)(unsafe.Add(a, _consts[17])) = aq
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[18])) = ar
	goto aQ
aa:
	cN = *(*int32)(unsafe.Add(a, _consts[15]))
	W = cN
	goto ab
ac:
	m.StepsLeft = c - 1
	cP = m.T0[W].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	c = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		n = e
		o = W
		p = as
		q = at
		r = b
		s = g
		t = x
		u = 7
		goto a
	}
	aP = cP
	goto ad
af:
	if Y != 0 {
		au = X
		k = Y
		av = Z
		goto e
	}
	K = X
	B = 0
	L = Z
	goto b
ag:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(k))) = z
	goto ah
ai:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+83)))
	aw = aR
	ax = base.B2i32(cU == aQ)
	goto aj
ak:
	if ax != 0 {
		aT = g
		goto aq
	}
	ay = base.B2i32(b != G+12)
	goto al
am:
	m.StepsLeft = c - 1
	Fn2832(m, aw, b, ay)
	a = m.M
	c = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		n = aw
		o = ay
		p = B
		q = L
		r = b
		s = g
		t = x
		u = 8
		goto a
	}
	goto an
ao:
	aS = g
	goto ap
ar:
	m.G0 = G + 80
	m.StepsLeft = c
	return aT
}
func Fn2994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bn, bo, bp, bq, br, h, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var O, W, H, P, aK, w, e, B, x, bB, bC, bD, bE, bF, bG, bH int32
	var i, bI, bJ, c, bK, Q, bL, aL, bM, aM, bN, bO, av, bP, X, bQ int32
	var bR, Y, bS, bT, Z, bU, bV, aN, bW, R, bX, bY, bZ, aa, ab, b0 int32
	var b1, b2, k, b3, b4, b5, ac, aw, b6, b7, b8, ad, b9, ca, cb, ax int32
	var cc, cd, ce, ae, cf, aO, ay, az, cg, ch, af, ci, cj, ck, aP, aA int32
	var ag, aB, cl, d, aQ, C, cm, ah, y, aR, cn, co, cp, aS, cq, aT int32
	var cr, ai, aC, S, aj, cs, ct, cu, I, cv, aU, cw, cx, cy, cz, aV int32
	var aD, aW, aX, aY, cA, aZ, T, f, J, D, l, cB, U, cC, aE, a0 int32
	var E, K, cD, cE, cF, g, cG, a1, ak, cH, L, al, am, a2, aF, cI int32
	var a3, a4, a5, an, ao, ap, cJ, a6, aG, a7, a8, a9, cK, cL, ba, bb int32
	var bc, aq, bd, cM, be, cN, cO, cP, cQ, ar, cR, n, o, p, q, r int32
	var s, t, u, cS, cT, cU, cV, cW, cX, j, cY, cZ, c0 int32
	var c1, z, bf, bg, bh, bi, aH, bj, as, V, aI, aJ, at, N, bk, F int64
	var G, au, bl, bm, v int64
	_, _, _ = ca, cd, cP
	A = 0
	bn = m.G1
	if bn == 2 {
		goto g
	}
	O = l0
	W = l1
	H = l2
	P = A
	aK = A
	w = A
	e = A
	z = 0
	B = A
	x = A
h:
	bB = m.G1
	if bB == 2 {
		goto i
	}
	i = A
j:
	bI = m.G1
	if bI == 0 {
		goto k
	}
	c = aK
l:
	bK = m.G1
	if bK == 0 {
		goto m
	}
	Q = W
n:
	bL = m.G1
	if Q != 0 {
		goto o
	}
	aL = 1
p:
	if aL != 0 {
		goto q
	}
	X = P
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	Y = Q
t:
	bS = m.G1
	if bS == 0 {
		goto u
	}
	Z = Y
v:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	R = Z
x:
	bX = m.G1
	if bX == 0 {
		goto y
	}
	aa = X
	V = z
	ab = B
z:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	k = R
B:
	b3 = m.G1
	if b3 == 0 {
		goto C
	}
	ac = aa
	aw = ab
D:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
	ad = aw
F:
	b9 = m.G1
	if b9 == 0 {
		goto G
	}
	aO = k
	ay = ac
	aI = V
	az = ad
H:
	cg = m.G1
	if cg == 0 {
		goto I
	}
	af = aO
J:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
	aP = ay
L:
	aA = af
	ag = aP
	aJ = aI
	aB = az
M:
	cl = m.G1
	if cl == 0 {
		goto N
	}
	d = aA
	aQ = ag
	at = aJ
	C = aB
O:
	cm = m.G1
	if cm == 0 {
		goto P
	}
	aC = aQ
	S = w
	N = at
	aj = x
Q:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(i == 5) != 0 {
		goto R
	}
	I = aC
S:
	cv = m.G1
	if I != 0 {
		goto T
	}
	aU = 1
U:
	if aU == 0 {
		goto V
	}
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(i == 6) != 0 {
		goto W
	}
X:
	cz = m.G1
	if cz == 0 {
		goto Y
	}
	aV = d
	aD = I
	aW = S
	bk = N
	aX = C
	aY = aj
Z:
	cA = m.G1
	if cA == 0 {
		goto aa
	}
	aZ = aY
ab:
	T = aV
	f = aD
	J = aW
	F = bk
	D = aX
	l = aZ
b:
	cB = m.G1
	if cB == 0 {
		goto ac
	}
	U = T
ad:
	cC = m.G1
	if cC == 0 {
		goto ae
	}
	E = U
	K = J
	G = F
af:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 7) != 0 {
		goto ag
	}
	g = e
ah:
	cG = m.G1
	if cG == 0 {
		goto ai
	}
	an = E
	ao = K
	ap = g
	au = G
d:
	cJ = m.G1
	if cJ == 0 {
		goto aj
	}
	a6 = an
	aG = c
	a7 = ao
	a8 = ap
	bl = au
	a9 = D
ak:
	cK = m.G1
	if cK == 0 {
		goto al
	}
am:
	ba = a6
	bb = aG
	bc = a7
	aq = a8
	bm = bl
	bd = a9
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
ap:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(i == 8) != 0 {
		goto aq
	}
ar:
	ar = f
e:
	cR = m.G1
	if cR == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 44
	br = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c1 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+32))
	by = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+40))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = bs
	W = bA
	H = bt
	P = bu
	aK = bv
	w = bw
	e = bx
	z = c1
	B = by
	x = bz
	goto h
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = u
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = t
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 44
	m.StepsLeft = b
	return 0
i:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	i = bH
	goto j
k:
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	c = bJ
	goto l
m:
	if W != 0 {
		d = W
		aQ = P
		at = z
		C = B
		goto O
	}
	Q = base.B2i32(c == 0)
	goto n
o:
	aL = bL
	goto p
q:
	bM = m.G1
	aM = 0
	if base.B2i32(bM == aM)|base.B2i32(i == aM) != 0 {
		goto at
	}
	av = P
au:
	bP = m.G1
	if bP == 0 {
		aA = Q
		ag = av
		aJ = z
		aB = B
		goto M
	}
	X = av
	goto r
at:
	m.StepsLeft = b - 1
	bN = Fn2267(m, c, 8)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		n = Q
		o = P
		p = c
		q = w
		r = e
		v = z
		s = B
		t = x
		u = 0
		goto a
	}
	av = bN
	goto au
s:
	bR = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = base.B2i32(bR == 0)
	goto t
u:
	if Y != 0 {
		aO = Y
		ay = X
		aI = z
		az = B
		goto H
	}
	bT = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = bT
	goto v
w:
	m.StepsLeft = b - 1
	bV = m.T0[Z].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	aN = 1
	bW = m.G1
	if bW == aN {
		n = Z
		o = X
		p = c
		q = w
		r = e
		v = z
		s = B
		t = x
		u = aN
		goto a
	}
	R = bV
	goto x
y:
	bY = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(bY) <= 7 {
		goto av
	}
aw:
	bf = *(*int64)(unsafe.Add(a, _consts[13]))
	if bf <= 0 {
		as = z
		goto f
	}
	bg = base.I64_extend_i32_s(R)
	bh = bf - bg
	bi = int64(*(*uint32)(unsafe.Add(a, _consts[8])))
	if bh <= bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 0
	as = bh
f:
	bZ = *(*int32)(unsafe.Add(a, _consts[15]))
	aa = 0
	V = as
	ab = bZ
	goto z
av:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8
	goto aw
ax:
	*(*int32)(unsafe.Add(a, _consts[14])) = 1
	aH = *(*int64)(unsafe.Add(a, _consts[16]))
	if aH == 0 {
		as = aH
		goto f
	}
	bj = aH - bg
	if bi < bj {
		as = bj
		goto f
	}
	ar = 0
	goto e
A:
	m.StepsLeft = b - 1
	b1 = m.T0[ab].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		n = R
		o = aa
		p = c
		q = w
		r = e
		v = V
		s = ab
		t = x
		u = 2
		goto a
	}
	k = b1
	goto B
C:
	b4 = base.B2i32(k == 0)
	if k == 0 {
		ar = aa
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[7]))
	ac = b5
	aw = b4
	goto D
E:
	m.StepsLeft = b - 1
	b7 = m.T0[ac].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		n = k
		o = ac
		p = c
		q = w
		r = e
		v = V
		s = aw
		t = x
		u = 3
		goto a
	}
	ad = b7
	goto F
G:
	ca = 28480488
	cb = *(*int32)(unsafe.Add(a, _consts[8]))
	ax = ad + cb
	*(*int32)(unsafe.Add(a, _consts[8])) = ax
	cc = *(*int32)(unsafe.Add(a, _consts[17]))
	if uint32(cc) < uint32(ax) {
		goto ay
	}
az:
	cd = 28480524
	ce = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = ce + 1
	*(*int32)(unsafe.Add(a, _consts[9])) = ae
	cf = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(cf) < uint32(ae) {
		goto aA
	}
aB:
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	T = k
	f = k
	J = ae
	F = V
	D = ad
	l = 0
	goto b
ay:
	*(*int32)(unsafe.Add(a, _consts[17])) = ax
	goto az
aA:
	*(*int32)(unsafe.Add(a, _consts[18])) = ae
	goto aB
I:
	ch = *(*int32)(unsafe.Add(a, _consts[15]))
	af = ch
	goto J
K:
	m.StepsLeft = b - 1
	cj = m.T0[af].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		n = af
		o = ay
		p = c
		q = w
		r = e
		v = aI
		s = az
		t = x
		u = 4
		goto a
	}
	aP = cj
	goto L
N:
	if ag != 0 {
		aV = aA
		aD = ag
		aW = w
		bk = aJ
		aX = aB
		aY = x
		goto Z
	}
	m.StepsLeft = b
	return 0
P:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	y = ah<<2 + 8
	aR = *(*int32)(unsafe.Add(a, uint32(c)+380))
	cn = base.B2i32(uint32(aR) <= uint32(d))
	if uint32(aR) <= uint32(d) {
		ai = cn
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(co) <= uint32(d) {
		goto aC
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+376))
	cq = base.B2i32(uint32(d) < uint32(aS))
	if uint32(d) < uint32(aS) {
		ai = cq
		goto c
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+334)))
	cr = base.B2i32(uint32(aT) < uint32(y))
	if uint32(aT) < uint32(y) {
		ai = cr
		goto c
	}
	T = d
	f = d
	J = y
	F = at
	D = C
	l = ah
	goto b
c:
	aC = ai
	S = y
	N = base.I64_extend_i32_u(y)
	aj = ah
	goto Q
aC:
	cp = base.B2i32(129 <= uint32(y))
	if 129 <= uint32(y) {
		ai = cp
		goto c
	}
	T = d
	f = d
	J = y
	F = at
	D = C
	l = ah
	goto b
R:
	m.StepsLeft = b - 1
	ct = Fn2268(m, c, d, N)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		n = d
		o = aC
		p = c
		q = S
		r = e
		v = N
		s = C
		t = aj
		u = 5
		goto a
	}
	I = ct
	goto S
T:
	aU = cv
	goto U
V:
	cw = *(*int32)(unsafe.Add(a, uint32(I)))
	T = d
	f = I
	J = S
	F = N
	D = C
	l = cw
	goto b
W:
	m.StepsLeft = b - 1
	Fn2244(m, c, d)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		n = d
		o = I
		p = c
		q = S
		r = e
		v = N
		s = C
		t = aj
		u = 6
		goto a
	}
	goto X
Y:
	m.StepsLeft = b
	return 0
aa:
	*(*int64)(unsafe.Add(a, uint32(aD))) = 0
	aZ = 0
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	U = base.B2i32(H == 0)
	goto ad
ae:
	if U != 0 {
		an = U
		ao = J
		ap = e
		au = F
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	if aE == 0 {
		an = U
		ao = aE
		ap = e
		au = F
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	E = a0
	K = aE
	G = base.I64_extend_i32_u(a0) + 1
	goto af
ag:
	m.StepsLeft = b - 1
	cE = Fn2267(m, c, G)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		n = E
		o = f
		p = c
		q = K
		r = e
		v = G
		s = D
		t = l
		u = 7
		goto a
	}
	g = cE
	goto ah
ai:
	if g == 0 {
		an = E
		ao = K
		ap = g
		au = G
		goto d
	}
	if E != 0 {
		goto aD
	}
aE:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(E+g))) = uint8(a1)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cH = int32(*(*int8)(unsafe.Add(a, uint32(ak)+uint32(_consts[19]))))
	if a1 <= cH {
		ba = ak
		bb = c
		bc = K
		aq = g
		bm = G
		bd = D
		goto an
	}
	if ak == 91 {
		goto aF
	}
	L = ak
aG:
	al = 1
	am = g
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(al+g))))
	if L == a2 {
		goto aI
	}
	a3 = al
	a4 = a2
aJ:
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(a4)
	a5 = 1
	al = a3 + a5
	am = am + a5
	goto aH
aD:
	base.MemoryCopy(m, g, K, E)
	goto aE
aF:
	L = 93
	goto aG
aI:
	aF = al + 1
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(g+aF))))
	if L != cI {
		a6 = aF
		aG = am
		a7 = L
		a8 = g
		bl = G
		a9 = L
		goto ak
	}
	a3 = aF
	a4 = L
	goto aJ
aj:
	*(*int32)(unsafe.Add(a, uint32(f+l<<2+4))) = 0
	m.StepsLeft = b
	return f
al:
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(cL)
	goto am
ao:
	be = 2
	*(*int32)(unsafe.Add(a, uint32(f+l<<(uint(be)%32)+4))) = aq
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(O)+242)))
	if uint32(cN) < uint32(be) {
		ar = f
		goto e
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	cP = Fn2983(m, O, aq, H)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		n = ba
		o = f
		p = bb
		q = bc
		r = aq
		v = bm
		s = bd
		t = l
		u = 8
		goto a
	}
	goto ar
as:
	m.StepsLeft = b
	return ar
}
func Fn3066(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, da, db, dc, dd, de, i, df, dg, dh, di, dj, dk, e, v, bd int32
	var an, ao, be, dl, dm, dn, do, dp, dq, dr, ap, ds, dt, bf, w, bg int32
	var bh, H, du, aq, bi, dv, ar, as, at, bj, bk, dw, au, av, bl, bm int32
	var bn, bo, bp, dx, bq, br, bs, d, n, o, bt, bu, dy, bv, I, p int32
	var dz, dA, bw, dB, dC, f, dD, dE, dF, dG, dH, aw, dI, ax, dJ, ay int32
	var J, dK, bx, dL, dM, by, bz, x, dN, bA, bB, bC, bD, dO, az, bE int32
	var aA, dP, q, c, dQ, dR, r, bF, y, aB, K, L, bG, bH, dS, bI int32
	var bJ, bK, bL, aC, bM, dT, dU, bN, dV, aD, aE, bO, aF, N, bP, bQ int32
	var dW, dX, aG, bR, bS, O, dY, aH, dZ, bT, d0, aI, d1, aJ, d2, P int32
	var bU, bV, z, A, aK, Q, R, bW, bX, d3, bY, bZ, b0, b1, aL, b2 int32
	var d4, d5, b3, d6, aM, aN, b4, aO, S, b5, b6, d7, d8, aP, b7, b8 int32
	var T, d9, aQ, ea, eb, g, ec, U, ed, V, ee, b9, W, ef, aR, s int32
	var ca, cb, cc, cd, aS, ce, cf, cg, aT, ch, ci, eg, B, cj, X, ck int32
	var cl, eh, cm, Y, cn, Z, aU, co, C, D, aV, aa, ab, cp, cq, ei int32
	var cr, cs, ct, cu, aW, cv, ej, ek, cw, el, aX, aY, cx, aZ, ac, cy int32
	var cz, em, en, a0, cA, cB, ad, eo, a1, ep, eq, h, er, ae, es, af int32
	var et, cC, ag, eu, a2, t, cD, cE, cF, cG, a3, cH, cI, cJ, a4, cK int32
	var cL, ev, E, cM, ah, cN, a5, cO, ew, a6, a7, cP, l, ex, cQ, cR int32
	var cS, cT, ey, ez, eA, eB, eC, eD, j, eE, eF, eG int32
	var a8, eH, eI, eJ, cU, cV, cW, cX, ai, aj, a9, cY, cZ, c0, ak, c1 int64
	var c2, c3, c4, c5, ba, F, G, c6, al, am, bb, c7, c8, bc, c9, k int64
	var eK, eL int64
	_, _ = dR, d2
	u = 0
	a8 = 0
	da = m.G1
	if da == 2 {
		goto m
	}
	e = l0
	v = l1
	bd = u
	an = u
	ao = u
	cU = a8
	cV = a8
	be = u
	cW = a8
n:
	dl = m.G1
	if dl == 2 {
		goto o
	}
	ap = u
p:
	ds = m.G1
	if ds == 0 {
		goto q
	}
	bq = bd
	br = an
	bs = ao
	c4 = cU
	c5 = cV
	d = be
	ba = cW
r:
	n = v
	o = bq
	bt = br
	bu = bs
	F = c4
	G = c5
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = m.G1
	if dy == 0 {
		goto t
	}
	I = bt
	p = bu
u:
	dz = m.G1
	if dz == 0 {
		goto v
	}
	al = F
	am = G
w:
	dA = m.G1
	bw = 0
	if base.B2i32(dA == bw)|base.B2i32(ap == bw) != 0 {
		goto x
	}
	f = p
y:
	dD = m.G1
	if dD == 0 {
		goto z
	}
	ay = n
	J = o
A:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(ap == 1) != 0 {
		goto B
	}
C:
	dM = m.G1
	if dM == 0 {
		goto D
	}
	bB = ay
	bC = J
	bD = f
	bb = al
	c7 = am
E:
	dO = m.G1
	if dO != 0 {
		goto F
	}
	c8 = bb + 1
G:
	az = bB
	bE = bC
	aA = bD
	bc = c8
	c9 = c7
H:
	dP = m.G1
	if dP == 0 {
		goto I
	}
	q = az
	c = aA
	k = bc
J:
	dQ = m.G1
	if dQ == 0 {
		goto K
	}
L:
	l = c
a:
	ex = m.G1
	if ex == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 48
	de = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(i)))
	dg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	di = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eH = *(*int64)(unsafe.Add(a, uint32(i)+20))
	eI = *(*int64)(unsafe.Add(a, uint32(i)+28))
	dj = *(*int32)(unsafe.Add(a, uint32(i)+36))
	eJ = *(*int64)(unsafe.Add(a, uint32(i)+40))
	dk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = df
	v = dk
	bd = dg
	an = dh
	ao = di
	cU = eH
	cV = eI
	be = dj
	cW = eJ
	goto n
i:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = cT
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cS
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = al
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = ba
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 48
	m.StepsLeft = b
	return 0
o:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ap = dr
	goto p
q:
	dt = m.G0
	bf = dt - 16
	m.G0 = bf
	w = int32(*(*int16)(unsafe.Add(a, uint32(v)+34)))
	if w <= 0 {
		goto N
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if w == 1 {
		goto O
	}
	bh = 0
	H = bg
	cX = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = *(*int32)(unsafe.Add(a, uint32(H)))
	aq = du
	ai = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bi != 34 {
		goto R
	}
	cZ = ai + 1
S:
	aq = aq + 1
	ai = cZ + 1
	goto Q
N:
	bo = an
	bp = ao
	c3 = 2
T:
	dx = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = dx
	br = bo
	bs = bp
	c4 = 0
	c5 = base.I64_extend_i32_s(w)
	d = bf
	ba = c3
	goto r
j:
	bo = bm
	bp = bn
	c3 = c2 + 2
	goto T
k:
	dw = *(*int32)(unsafe.Add(a, uint32(bk)))
	au = dw
	ak = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bl = base.B2i32(av == 34)
	if bl == 0 {
		goto V
	}
	c1 = ak + 1
W:
	au = au + 1
	ak = c1 + 1
	goto U
O:
	bk = bg
	c0 = 0
	goto k
R:
	if bi != 0 {
		cZ = ai
		goto S
	}
	dv = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ar = dv
	aj = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as != 34 {
		goto Y
	}
	cY = aj + 1
Z:
	ar = ar + 1
	aj = cY + 1
	goto X
Y:
	if as != 0 {
		cY = aj
		goto Z
	}
	at = H + 24
	a9 = aj + (ai + cX + 7) + 7
	bj = bh + 2
	if w&32766 != bj {
		bh = bj
		H = at
		cX = a9
		goto P
	}
	if w&1 == 0 {
		bm = as
		bn = at
		c2 = a9
		goto j
	}
	bk = at
	c0 = a9
	goto k
V:
	if av != 0 {
		c1 = ak
		goto W
	}
	bm = av
	bn = bl
	c2 = c0 + ak + 7
	goto j
t:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	I = bv
	p = base.B2i32(bv == 34)
	goto u
v:
	if p != 0 {
		bB = n
		bC = o
		bD = p
		bb = F
		c7 = G
		goto E
	}
	if I != 0 {
		az = n
		bE = o
		aA = p
		bc = F
		c9 = G
		goto H
	}
	c6 = F + ba
	al = c6
	am = c6 + G*6 + 35
	goto w
x:
	m.StepsLeft = b - 1
	dB = Fn2251(m, am)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		cQ = n
		cR = o
		cS = p
		cT = 0
		goto i
	}
	f = dB
	goto y
z:
	if f != 0 {
		q = n
		c = f
		k = al
		goto J
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if dE != 0 {
		l = f
		goto a
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if dF != 0 {
		l = f
		goto a
	}
	dG = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if 0 < dH {
		goto aa
	}
ab:
	aw = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(aw)
	dI = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = dI + 1
	ax = *(*int32)(unsafe.Add(a, uint32(e)+288))
	dJ = base.B2i32(ax == aw)
	if ax == aw {
		l = f
		goto a
	}
	ay = dJ
	J = ax
	goto A
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = 1
	goto ab
B:
	m.StepsLeft = b - 1
	Fn2311(m, J, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dL = m.G1
	if dL == bx {
		cQ = ay
		cR = J
		cS = f
		cT = bx
		goto i
	}
	goto C
D:
	by = *(*int32)(unsafe.Add(a, uint32(e)+288))
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = 7
	bz = *(*int32)(unsafe.Add(a, uint32(by)+164))
	if bz == 0 {
		l = f
		goto a
	}
	x = bz
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 7
	dN = *(*int32)(unsafe.Add(a, uint32(x)+40))
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = dN + 1
	bA = *(*int32)(unsafe.Add(a, uint32(x)+164))
	if bA != 0 {
		x = bA
		goto ac
	}
	l = f
	goto a
F:
	c8 = bb
	goto G
I:
	n = az
	o = bE + 1
	bt = I
	bu = aA
	F = bc + 1
	G = c9
	goto s
K:
	dR = base.B2i32(k < 50)
	r = 0
	eK = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(c)+5)) = eK
	eL = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(c))) = eL
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 13
	bF = d + 12
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = *(*int32)(unsafe.Add(a, uint32(bF)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if K == r {
		goto ad
	}
	L = r
	bG = K
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = bG & 255
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[19]))))
	bI = base.B2i32(bH != 95) & base.B2i32(dS&6 == 0)
	if bI != 0 {
		goto af
	}
	bJ = L + 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(L+(y+1)))))
	if bK != 0 {
		L = bJ
		bG = bK
		goto ae
	}
	bL = bJ
ag:
	if 245 < uint32((K-58)&255) {
		goto f
	}
	aC = bL
	bM = bI
ah:
	m.StepsLeft = b - 1
	dT = Fn2517(m, y, aC)
	a = m.M
	b = m.StepsLeft
	if bM != 0 {
		goto f
	}
	if aC == 0 {
		goto f
	}
	if dT == 60 {
		aD = aB
		aE = K
		bO = r
		goto ai
	}
f:
	dU = 34
	*(*uint8)(unsafe.Add(a, uint32(c+aB))) = uint8(dU)
	bN = 1
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aD = aB + bN
	aE = dV
	bO = bN
ai:
	if aE&255 != 0 {
		goto aj
	}
	O = aD
ak:
	if bO != 0 {
		goto al
	}
	aH = O
am:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c+aH))) = uint8(dZ)
	*(*int32)(unsafe.Add(a, uint32(bF))) = aH
	bT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d0 = 40
	*(*uint8)(unsafe.Add(a, uint32(c+bT))) = uint8(d0)
	aI = bT + 1
	d1 = int32(*(*int16)(unsafe.Add(a, uint32(q)+34)))
	if d1 <= 0 {
		a6 = aI
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d2 = base.B2i32(k < 50)
	if k < 50 {
		goto an
	}
	P = 3
ao:
	if P != 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P + aI
	bV = d + 12
	z = *(*int32)(unsafe.Add(a, uint32(aJ)))
	A = 0
	aK = *(*int32)(unsafe.Add(a, uint32(bV)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if Q == A {
		goto ar
	}
	R = A
	bW = Q
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = bW & 255
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[19]))))
	bY = base.B2i32(bX != 95) & base.B2i32(d3&6 == 0)
	if bY != 0 {
		goto at
	}
	bZ = R + 1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(R+(z+1)))))
	if b0 != 0 {
		R = bZ
		bW = b0
		goto as
	}
	b1 = bZ
au:
	if 245 < uint32((Q-58)&255) {
		goto g
	}
	aL = b1
	b2 = bY
av:
	m.StepsLeft = b - 1
	d4 = Fn2517(m, z, aL)
	a = m.M
	b = m.StepsLeft
	if b2 != 0 {
		goto g
	}
	if aL == 0 {
		goto g
	}
	if d4 == 60 {
		aM = aK
		aN = Q
		b4 = A
		goto aw
	}
g:
	d5 = 34
	*(*uint8)(unsafe.Add(a, uint32(c+aK))) = uint8(d5)
	b3 = 1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aM = aK + b3
	aN = d6
	b4 = b3
aw:
	if aN&255 != 0 {
		goto ax
	}
	T = aM
ay:
	if b4 != 0 {
		goto az
	}
	aQ = T
aA:
	ea = 0
	*(*uint8)(unsafe.Add(a, uint32(c+aQ))) = uint8(ea)
	*(*int32)(unsafe.Add(a, uint32(bV))) = aQ
	eb = int32(*(*int8)(unsafe.Add(a, uint32(aJ)+5)))
	g = *(*int32)(unsafe.Add(a, uint32(eb<<2)+uint32(_consts[22])))
	if g != 0 {
		goto aB
	}
	X = r
aC:
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if X != 0 {
		goto aD
	}
aE:
	cl = X + ck
	eh = int32(*(*int16)(unsafe.Add(a, uint32(q)+34)))
	if eh < 2 {
		a6 = cl
		goto l
	}
	if k < 50 {
		goto aF
	}
	cm = 25384371
aG:
	if k < 50 {
		goto aH
	}
	Y = 4
aI:
	cn = 1
	Z = aJ + 17
	aU = cl
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y != 0 {
		goto aK
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Y + aU
	co = d + 12
	C = *(*int32)(unsafe.Add(a, uint32(Z-5)))
	D = 0
	aV = *(*int32)(unsafe.Add(a, uint32(co)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aa == D {
		goto aM
	}
	ab = D
	cp = aa
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = cp & 255
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[19]))))
	cr = base.B2i32(cq != 95) & base.B2i32(ei&6 == 0)
	if cr != 0 {
		goto aO
	}
	cs = ab + 1
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ab+(C+1)))))
	if ct != 0 {
		ab = cs
		cp = ct
		goto aN
	}
	cu = cs
aP:
	if 245 < uint32((aa-58)&255) {
		goto h
	}
	aW = cu
	cv = cr
aQ:
	m.StepsLeft = b - 1
	ej = Fn2517(m, C, aW)
	a = m.M
	b = m.StepsLeft
	if cv != 0 {
		goto h
	}
	if aW == 0 {
		goto h
	}
	if ej == 60 {
		aX = aV
		aY = aa
		cx = D
		goto aR
	}
h:
	ek = 34
	*(*uint8)(unsafe.Add(a, uint32(c+aV))) = uint8(ek)
	cw = 1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aX = aV + cw
	aY = el
	cx = cw
aR:
	if aY&255 != 0 {
		goto aS
	}
	ad = aX
aT:
	if cx != 0 {
		goto aU
	}
	a1 = ad
aV:
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(c+a1))) = uint8(ep)
	*(*int32)(unsafe.Add(a, uint32(co))) = a1
	eq = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	h = *(*int32)(unsafe.Add(a, uint32(eq<<2)+uint32(_consts[22])))
	if h != 0 {
		goto aW
	}
	ah = 0
aX:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ah != 0 {
		goto aY
	}
aZ:
	a5 = ah + cN
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a5
	cO = cn + 1
	ew = int32(*(*int16)(unsafe.Add(a, uint32(q)+34)))
	if cO < ew {
		cn = cO
		Z = Z + 12
		aU = a5
		goto aJ
	}
	a6 = a5
l:
	if k < 50 {
		goto a0
	}
	a7 = 3
a1:
	if a7 == 0 {
		l = c
		goto a
	}
	if k < 50 {
		goto a2
	}
	cP = 25366968
a3:
	base.MemoryCopy(m, a6+c, cP, a7)
	goto L
ad:
	aC = r
	bM = r
	goto ah
af:
	bL = L
	goto ag
aj:
	aF = y
	N = aD
	bP = aE
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(c+N))) = uint8(bP)
	bQ = N + 1
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if dW != 34 {
		goto a5
	}
	dX = 34
	*(*uint8)(unsafe.Add(a, uint32(c+bQ))) = uint8(dX)
	aG = N + 2
a6:
	bR = aF + 1
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if bS != 0 {
		aF = bR
		N = aG
		bP = bS
		goto a4
	}
	O = aG
	goto ak
a5:
	aG = bQ
	goto a6
al:
	dY = 34
	*(*uint8)(unsafe.Add(a, uint32(c+O))) = uint8(dY)
	aH = O + 1
	goto am
an:
	P = 0
	goto ao
ap:
	if k < 50 {
		goto a7
	}
	bU = 25384372
a8:
	base.MemoryCopy(m, aI+c, bU, P)
	goto aq
a7:
	bU = 25404065
	goto a8
ar:
	aL = A
	b2 = A
	goto av
at:
	b1 = R
	goto au
ax:
	aO = z
	S = aM
	b5 = aN
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(c+S))) = uint8(b5)
	b6 = S + 1
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if d7 != 34 {
		goto ba
	}
	d8 = 34
	*(*uint8)(unsafe.Add(a, uint32(c+b6))) = uint8(d8)
	aP = S + 2
bb:
	b7 = aO + 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if b8 != 0 {
		aO = b7
		S = aP
		b5 = b8
		goto a9
	}
	T = aP
	goto ay
ba:
	aP = b6
	goto bb
az:
	d9 = 34
	*(*uint8)(unsafe.Add(a, uint32(c+T))) = uint8(d9)
	aQ = T + 1
	goto aA
aB:
	if g&3 == 0 {
		s = g
		goto b
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ec == 0 {
		goto bc
	}
	U = g + 1
	if U&3 == 0 {
		s = U
		goto b
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if ed == 0 {
		B = U
		goto c
	}
	V = g + 2
	if V&3 == 0 {
		s = V
		goto b
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if ee == 0 {
		B = V
		goto c
	}
	b9 = 3
	W = g + b9
	if W&b9 == 0 {
		s = W
		goto b
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ef == 0 {
		B = W
		goto c
	}
	aR = g + 4
	if aR&3 != 0 {
		B = aR
		goto c
	}
	s = aR
b:
	ca = s - 5
	cb = s - 4
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = 4
	cd = ca + cc
	aS = cb + cc
	ce = *(*int32)(unsafe.Add(a, uint32(aS)))
	cf = -2139062144
	if (16843008-ce|ce)&cf == cf {
		ca = cd
		cb = aS
		goto bd
	}
	cg = cd
	aT = aS
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = 1
	ci = cg + ch
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if eg != 0 {
		cg = ci
		aT = aT + ch
		goto be
	}
	B = ci
c:
	cj = B - g
bf:
	X = cj & 1073741823
	goto aC
bc:
	cj = 0
	goto bf
aD:
	base.MemoryCopy(m, ck+c, g, X)
	goto aE
aF:
	cm = 25348839
	goto aG
aH:
	Y = 1
	goto aI
aK:
	base.MemoryCopy(m, aU+c, cm, Y)
	goto aL
aM:
	aW = D
	cv = D
	goto aQ
aO:
	cu = ab
	goto aP
aS:
	aZ = C
	ac = aX
	cy = aY
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(c+ac))) = uint8(cy)
	cz = ac + 1
	em = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if em != 34 {
		goto bh
	}
	en = 34
	*(*uint8)(unsafe.Add(a, uint32(c+cz))) = uint8(en)
	a0 = ac + 2
bi:
	cA = aZ + 1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if cB != 0 {
		aZ = cA
		ac = a0
		cy = cB
		goto bg
	}
	ad = a0
	goto aT
bh:
	a0 = cz
	goto bi
aU:
	eo = 34
	*(*uint8)(unsafe.Add(a, uint32(c+ad))) = uint8(eo)
	a1 = ad + 1
	goto aV
aW:
	if h&3 == 0 {
		t = h
		goto d
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if er == 0 {
		goto bj
	}
	ae = h + 1
	if ae&3 == 0 {
		t = ae
		goto d
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if es == 0 {
		E = ae
		goto e
	}
	af = h + 2
	if af&3 == 0 {
		t = af
		goto d
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if et == 0 {
		E = af
		goto e
	}
	cC = 3
	ag = h + cC
	if ag&cC == 0 {
		t = ag
		goto d
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if eu == 0 {
		E = ag
		goto e
	}
	a2 = h + 4
	if a2&3 != 0 {
		E = a2
		goto e
	}
	t = a2
d:
	cD = t - 5
	cE = t - 4
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = 4
	cG = cD + cF
	a3 = cE + cF
	cH = *(*int32)(unsafe.Add(a, uint32(a3)))
	cI = -2139062144
	if (16843008-cH|cH)&cI == cI {
		cD = cG
		cE = a3
		goto bk
	}
	cJ = cG
	a4 = a3
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = 1
	cL = cJ + cK
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if ev != 0 {
		cJ = cL
		a4 = a4 + cK
		goto bl
	}
	E = cL
e:
	cM = E - h
bm:
	ah = cM & 1073741823
	goto aX
bj:
	cM = 0
	goto bm
aY:
	base.MemoryCopy(m, c+cN, h, ah)
	goto aZ
a0:
	a7 = 2
	goto a1
a2:
	cP = 25366969
	goto a3
M:
	m.G0 = d + 16
	m.StepsLeft = b
	return l
}
func Fn3091(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, be, bf, bg, bh, bi, h, bj, bk, bl, bm, bn, bo, bp, bq, c int32
	var u, r, am, R, S, an, ao, br, bs, bt, bu, bv, bw, bx, f, by int32
	var ap, bz, aq, bA, T, C, D, bB, ar, bC, as, at, U, bD, au, bE int32
	var bF, av, aw, d, bG, v, V, ax, W, ay, az, aA, aB, X, aC, bH int32
	var bI, aD, aE, aF, aG, aH, aI, aJ, aK, I, bJ, bK, Y, Z, J, aL int32
	var aM, aN, bL, aO, aa, aP, ab, ac, bM, K, ad, w, bN, bO, aQ, ae int32
	var bP, bQ, aR, bR, aS, aT, bS, x, y, aU, aV, bT, af, bU, bV, bW int32
	var bX, bY, E, aW, aX, z, e, bZ, b0, b1, b2, b3, b4, L, b5, b6 int32
	var b7, b8, b9, ca, s, cb, cc, ag, cd, A, B, aY, aZ, ce, a0, cf int32
	var cg, ch, ci, cj, F, a1, a2, a3, ck, cl, G, cm, cn, co, cp, cq int32
	var cr, cs, a4, t, ct, a5, N, cu, a6, ah, ai, cv, a7, cw, cx, a8 int32
	var cy, H, cz, cA, a9, cB, ba, bb, O, aj, ak, cC, cD, al, cE, cF int32
	var P, Q, bc, bd, cG, cH, cI, cJ, cK, cL, i, j, k, l, n, o int32
	var p, cM, cN, cO, cP, cQ, cR, q, cS, cT, cU int32
	_, _ = bU, cf
	g = 0
	be = m.G1
	if be == 2 {
		goto h
	}
	c = l0
	u = l1
	r = l2
	am = g
	R = g
	S = g
	an = g
	ao = g
i:
	br = m.G1
	if br == 2 {
		goto j
	}
	f = g
k:
	by = m.G1
	if by == 0 {
		goto l
	}
	T = am
	C = an
	D = ao
m:
	bB = m.G1
	if bB == 0 {
		goto n
	}
	U = T
o:
	bD = m.G1
	au = 0
	if base.B2i32(bD == au)|base.B2i32(f == au) != 0 {
		goto p
	}
	av = C
q:
	aw = U
	d = av
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	K = aw
	ad = R
	w = S
t:
	bN = m.G1
	bO = m.G1
	if bO != 0 {
		goto u
	}
	if K != 0 {
		z = K
		e = ad
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if aQ == 0 {
		goto b
	}
	ae = aQ
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+24)))
	if bP != 0 {
		goto e
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+34)))
	if bQ&8 != 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aR != 0 {
		ae = aR
		goto v
	}
b:
	m.StepsLeft = b
	return
h:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 32
	bi = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = bj
	u = bq
	r = bk
	am = bl
	R = bm
	S = bn
	an = bo
	ao = bp
	goto i
a:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = p
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = D
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 32
	m.StepsLeft = b
	return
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
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+33)))
	if bz&64 == 0 {
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+43)))
	if aq != 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = aq
	C = bA
	D = ap
	goto m
n:
	if C != 0 {
		aw = T
		d = C
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ar == 0 {
		goto w
	}
	at = ar
x:
	U = at
	goto o
w:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	as = bC | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(as)
	at = as
	goto x
p:
	m.StepsLeft = b - 1
	bE = Fn2467(m, c)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = c
		j = u
		k = U
		l = R
		n = S
		o = C
		p = 0
		goto a
	}
	av = bE
	goto q
s:
	v = *(*int32)(unsafe.Add(a, uint32(r)+60))
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if ax == 0 {
		goto y
	}
	W = V + 1
	ay = ax
	az = g
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = (az + ay&223) * -1640531535
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aB != 0 {
		W = W + 1
		ay = aB
		az = aA
		goto z
	}
	X = aA
A:
	aC = *(*int32)(unsafe.Add(a, uint32(v)+68))
	if aC != 0 {
		goto B
	}
	aE = v + 60
	aF = v - -64
C:
	aG = 28480884
	aH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aH == 0 {
		ab = aG
		ac = v
		goto d
	}
	aI = v
	aJ = aF
	aK = aH
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bJ = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if X != bJ {
		aa = aI
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Y = V
	Z = bK
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if J == aL {
		goto F
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[23]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[23]))))
	bL = base.B2i32(aM != aN)
	if aM != aN {
		aa = bL
		goto f
	}
G:
	aO = 1
	Y = Y + aO
	Z = Z + aO
	goto E
y:
	X = g
	goto A
B:
	bH = *(*int32)(unsafe.Add(a, uint32(v)+56))
	bI = base.I32_rem_u_s(X, bH)
	aD = aC + bI<<3
	aE = aD
	aF = aD + 4
	goto C
d:
	bM = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	K = bM
	ad = 0
	w = ac
	goto t
H:
	ab = aG
	ac = aa
	goto d
f:
	aP = aK - 1
	if aP != 0 {
		aI = aa
		aJ = I
		aK = aP
		goto D
	}
	goto H
F:
	if J != 0 {
		goto G
	}
	ab = I
	ac = J
	goto d
c:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
J:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 2) != 0 {
		goto K
	}
	L = u
L:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	b7 = m.G1
	if b7 == 0 {
		goto O
	}
	s = L
P:
	cb = m.G1
	cc = m.G1
	if cc != 0 {
		goto Q
	}
	if s != 0 {
		O = c
		aj = z
		ak = w
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+108))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+112))
	A = ag
	B = ag + 2
	aY = base.B2i32(ag < cd)
R:
	if aY != 0 {
		goto S
	}
	aZ = 1
T:
	if aZ != 0 {
		goto U
	}
V:
	ci = m.G1
	if ci == 0 {
		goto W
	}
	a2 = A
X:
	a3 = a2
Y:
	ck = m.G1
	if ck == 0 {
		goto Z
	}
	G = a3
aa:
	cm = m.G1
	if cm == 0 {
		goto ab
	}
ac:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
	a4 = G
ae:
	t = a4
af:
	ct = m.G1
	if ct == 0 {
		goto ag
	}
	ah = c
	ai = B
ah:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
	a8 = ah
aj:
	cy = m.G1
	if cy == 0 {
		goto ak
	}
	ba = a8
	bb = ai
al:
	O = ba
	aj = t
	ak = bb
g:
	cC = m.G1
	cD = m.G1
	if cD != 0 {
		goto am
	}
	if e == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(al)+64))
	cF = *(*int32)(unsafe.Add(a, uint32(al)+68))
	P = e ^ -1
	Q = al
	bc = base.B2i32(0 <= cE+cF)
an:
	if bc != 0 {
		goto ao
	}
	bd = 1
ap:
	if bd != 0 {
		goto aq
	}
ar:
	cJ = m.G1
	if cJ == 0 {
		goto as
	}
at:
	goto b
u:
	x = K
	y = ad
	aU = r
au:
	if aU != 0 {
		goto av
	}
	aV = 1
aw:
	if aV != 0 {
		goto ax
	}
ay:
	bX = m.G1
	if bX == 0 {
		goto az
	}
	aX = x
aA:
	z = aX
	e = y
	goto c
aB:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aS = bR - 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+108))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+112))
	x = aT
	y = aS
	aU = base.B2i32(aT < bS)
	goto au
e:
	goto aB
av:
	aV = bN
	goto aw
ax:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 1) != 0 {
		goto aC
	}
aD:
	bW = m.G1
	if bW == 0 {
		z = x
		e = y
		goto c
	}
	goto ay
aC:
	af = 1
	m.StepsLeft = b - 1
	bU = Fn2482(m, d, 50, af, y, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == af {
		i = c
		j = u
		k = x
		l = y
		n = w
		o = d
		p = af
		goto a
	}
	goto aD
az:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = x + 1
	bY = *(*int32)(unsafe.Add(a, uint32(d)+104))
	E = bY + x*20
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(E))) = 4294967346
	aX = E
	goto aA
I:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	b1 = b0 | 1
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(b1)
	goto J
K:
	m.StepsLeft = b - 1
	b3 = Fn3243(m, D, u, 0)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		i = c
		j = u
		k = z
		l = e
		n = w
		o = d
		p = 2
		goto a
	}
	L = b3
	goto L
M:
	m.StepsLeft = b - 1
	Fn2987(m, c, L, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		i = c
		j = L
		k = z
		l = e
		n = w
		o = d
		p = 3
		goto a
	}
	goto N
O:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	b9 = b8 & 65534
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(b9)
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(D)+34)))
	s = ca & 8
	goto P
Q:
	A = z
	B = w
	aY = s
	goto R
S:
	aZ = cb
	goto T
U:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 4) != 0 {
		goto aE
	}
aF:
	ch = m.G1
	if ch == 0 {
		a3 = A
		goto Y
	}
	goto V
aE:
	a0 = 0
	m.StepsLeft = b - 1
	cf = Fn2482(m, d, 50, a0, B, a0)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		i = c
		j = s
		k = A
		l = e
		n = B
		o = d
		p = 4
		goto a
	}
	goto aF
W:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = A + 1
	cj = *(*int32)(unsafe.Add(a, uint32(d)+104))
	F = cj + A*20
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(F))) = 50
	a2 = F
	goto X
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = cl
	goto aa
ab:
	if G != 0 {
		t = G
		goto af
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if cn == 0 {
		goto aG
	}
aH:
	goto ac
aG:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	cp = co | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(cp)
	goto aH
ad:
	m.StepsLeft = b - 1
	cr = Fn2467(m, c)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		i = c
		j = s
		k = G
		l = e
		n = B
		o = d
		p = 5
		goto a
	}
	a4 = cr
	goto ae
ag:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if a5 != 0 {
		goto aI
	}
	N = c
aJ:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(N)+27)))
	a6 = cu | 2
	*(*uint16)(unsafe.Add(a, uint32(N)+27)) = uint16(a6)
	ah = a6
	ai = N
	goto ah
aI:
	N = a5
	goto aJ
ai:
	a7 = 0
	m.StepsLeft = b - 1
	cw = Fn3045(m, t, 71, 787, 2, a7, a7, -1)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		i = ah
		j = s
		k = t
		l = e
		n = ai
		o = d
		p = 6
		goto a
	}
	a8 = cw
	goto aj
ak:
	H = *(*int32)(unsafe.Add(a, uint32(t)+108))
	cz = base.B2i32(H <= 0)
	if H <= 0 {
		O = cz
		aj = t
		ak = H
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)+104))
	a9 = cA + H*20 - 18
	cB = 4
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(cB)
	ba = a9
	bb = H
	goto al
am:
	P = aj
	Q = e
	bc = O
	goto an
ao:
	bd = cC
	goto ap
aq:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 7) != 0 {
		goto aK
	}
aL:
	cI = m.G1
	if cI == 0 {
		goto aM
	}
	goto ar
aK:
	m.StepsLeft = b - 1
	Fn3235(m, Q, d, P)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		i = O
		j = s
		k = P
		l = Q
		n = ak
		o = d
		p = 7
		goto a
	}
	goto aL
aM:
	m.StepsLeft = b
	return
as:
	cK = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(cK+P<<2))) = cL
	goto at
}
func Fn3500(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, dc, dd, de, df, dg, u, dh, di, dj, dk, dl, dm, af, bS, a6 int32
	var bT, bU, j, dn, do, dp, dq, dr, ds, dt, f, du, dv, A, bV, dw int32
	var bW, dx, bX, bY, dy, k, g, B, c, dz, ay, dA, bZ, az, a7, a8 int32
	var a9, dB, b0, dC, L, N, dD, ag, dE, b1, dF, dG, dH, dI, dJ, aA int32
	var dK, dL, dM, dN, ba, bb, aB, b2, dO, dP, dQ, dR, dS, dT, dU, b3 int32
	var dV, dW, bc, bd, dX, b4, dY, dZ, d0, d1, d2, d3, d4, d5, aC, d6 int32
	var d7, d8, b5, d9, ea, x, ah, b6, eb, b7, b8, b9, C, ec, ed, ca int32
	var ai, ee, ef, eg, eh, D, aj, ak, aD, ei, cb, ej, ek, el, em, en int32
	var aE, eo, ep, eq, er, be, bf, aF, cc, es, et, eu, ev, ew, ex, ey int32
	var cd, ez, eA, bg, bh, eB, ce, eC, eD, eE, eF, eG, eH, eI, eJ, aG int32
	var eK, eL, eM, eN, eO, e, bi, bj, eP, al, eQ, eR, eS, eT, eU, am int32
	var eV, eW, eX, eY, eZ, d, cf, cg, bk, aH, e0, e1, e2, e3, e4, e5 int32
	var e6, bl, e7, ch, y, aI, e8, e9, O, aJ, fa, bm, fb, ci, cj, ck int32
	var aK, aL, fc, cl, cm, fd, fe, bn, ff, cn, fg, fh, fi, fj, co, fk int32
	var cp, cq, aM, aN, bo, bp, fl, fm, fn, aO, cr, cs, bq, fo, ct, fp int32
	var fq, fr, br, fs, ft, cu, cv, fu, cw, cx, cy, cz, cA, fv, fw, fx int32
	var fy, fz, fA, an, fB, fC, fD, P, fE, Q, fF, cB, bs, E, fG, fH int32
	var fI, cC, cD, cE, cF, bt, bu, bv, fJ, fK, fL, fM, fN, fO, cG, fP int32
	var fQ, aP, aQ, fR, fS, fT, fU, fV, fW, fX, fY, cH, fZ, f0, cI, f1 int32
	var f2, f3, f4, f5, f6, f7, f8, cJ, f9, ga, gb, bw, gc, cK, ao, F int32
	var h, gd, aR, ge, gf, gg, cL, gh, cM, aS, aT, aU, cN, bx, gi, gj int32
	var gk, gl, by, cO, bz, gm, gn, cP, R, ap, cQ, cR, gp, gq, gr, cS int32
	var bA, S, gs, gt, gu, cT, bB, bC, bD, gv, cU, gw, gx, cV, bE, aV int32
	var gy, cW, aq, ar, as, gz, cX, gA, gB, gC, gD, gE, aW, gF, gG, gH int32
	var gI, bF, bG, aX, cY, gJ, gK, gL, gM, gN, gO, gP, cZ, gQ, gR, bH int32
	var bI, gS, c0, gT, gU, gV, gW, gX, gY, gZ, g0, aY, g1, g2, g3, g4 int32
	var g5, c1, bJ, bK, bL, g6, aZ, g7, g8, g9, ha, hb, hc, a0, hd, he int32
	var hf, G, bM, a1, hg, hh, hi, hj, hk, hl, hm, hn, ho, c2, hp, hq int32
	var at, hr, c3, hs, ht, hu, hv, hw, hx, hy, hz, hA, a2, hB, hC, hD int32
	var hE, T, U, V, W, hF, bN, hG, c4, hH, hI, l, n, o, p, q int32
	var hJ, hK, hL, hM, hN, hO, v, hP, hQ, hR int32
	var c5, hS, hT, w, i, c6, X, c7, hU, c8, hV, z, a3, a4, c9, Y int64
	var Z, au, av, bO, bP, hW, da, bQ, aa, ab, r, s int64
	var hX, H, hY, hZ, db, I, ac, ad, J, a5, K, aw, bR, ae, t float64
	_ = eh
	ax = 0
	c5 = 0
	dc = m.G1
	if dc == 2 {
		goto o
	}
	af = l0
	bS = l1
	a6 = l2
	bT = ax
	bU = ax
	j = ax
	w = c5
	H = float64(0)
	i = c5
p:
	dn = m.G1
	if dn == 2 {
		goto q
	}
	f = ax
r:
	du = m.G1
	if du == 0 {
		goto s
	}
	k = bS
	g = a6
	B = bT
	c = bU
t:
	dz = m.G1
	if dz == 0 {
		goto u
	}
	ay = B
v:
	dA = m.G1
	if dA == 0 {
		goto w
	}
	a8 = g
	a9 = ay
x:
	dB = m.G1
	b0 = 0
	if base.B2i32(dB == b0)|base.B2i32(f == b0) != 0 {
		goto y
	}
	db = H
z:
	L = a8
	N = a9
	X = w
	I = db
f:
	dD = m.G1
	if dD == 0 {
		goto A
	}
	ag = k
B:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
D:
	ea = m.G1
	if ea == 0 {
		T = ag
		U = L
		V = N
		W = j
		aa = X
		ae = I
		ab = i
		goto d
	}
	x = ag
	ah = L
	b6 = N
	c7 = X
	ac = I
E:
	eb = m.G1
	if eb == 0 {
		goto F
	}
	aj = x
	ak = ah
	aD = b6
	a3 = c7
	a5 = ac
G:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
I:
	eO = m.G1
	if eO == 0 {
		T = aj
		U = ak
		V = aD
		W = j
		aa = a3
		ae = a5
		ab = i
		goto d
	}
	e = aj
	bi = ak
	bj = aD
	a4 = a3
	K = a5
J:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	Q = bi
L:
	fF = m.G1
	if fF == 0 {
		goto M
	}
	bs = bj
	E = j
N:
	fG = m.G1
	if fG == 0 {
		goto O
	}
	bu = bs
	bv = E
P:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
	cK = bu
R:
	ao = e
	F = bv
	h = cK
e:
	gd = m.G1
	if gd == 0 {
		goto S
	}
	aR = ao
	Y = a4
	Z = i
T:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(f == 5) != 0 {
		goto U
	}
	cL = aR
V:
	gh = m.G1
	if gh == 0 {
		goto W
	}
	R = cL
	ap = Q
	cQ = h
	cR = F
	au = Y
	aw = K
	av = Z
X:
	gp = m.G1
	if gp == 0 {
		goto Y
	}
	bA = cQ
	S = cR
Z:
	gs = m.G1
	if gs == 0 {
		goto aa
	}
	bC = ap
	bD = bA
ab:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
	cV = bD
ad:
	bE = bC
	aV = cV
h:
	gy = m.G1
	if gy == 0 {
		goto ae
	}
	aq = R
	ar = bE
	as = aV
af:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(f == 7) != 0 {
		goto ag
	}
ah:
	g5 = m.G1
	if g5 == 0 {
		T = aq
		U = ar
		V = as
		W = S
		aa = au
		ae = aw
		ab = av
		goto d
	}
	c1 = aq
	bJ = ar
	bK = as
	bL = S
	bO = au
	bR = aw
	bP = av
ai:
	g6 = m.G1
	if g6 != 0 {
		goto aj
	}
	aZ = c + 40
ak:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(f == 8) != 0 {
		goto al
	}
am:
	T = aZ
	U = bJ
	V = bK
	W = bL
	aa = bO
	ae = bR
	ab = bP
d:
	hF = m.G1
	if hF != 0 {
		goto an
	}
	bN = c + 40
ao:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(f == 9) != 0 {
		goto ap
	}
aq:
	hI = m.G1
	if hI == 0 {
		goto ar
	}
as:
	m.StepsLeft = b
	return
o:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 48
	dg = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(u)))
	di = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(u)+20))
	hS = *(*int64)(unsafe.Add(a, uint32(u)+24))
	hX = *(*float64)(unsafe.Add(a, uint32(u)+32))
	hT = *(*int64)(unsafe.Add(a, uint32(u)+40))
	dm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	af = dh
	bS = dm
	a6 = di
	bT = dj
	bU = dk
	j = dl
	w = hS
	H = hX
	i = hT
	goto p
a:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = q
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(v))) = af
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = r
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = s
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 48
	m.StepsLeft = b
	return
q:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	f = dt
	goto r
s:
	dv = m.G0
	A = dv + -64
	m.G0 = A
	bV = 0
	*(*uint16)(unsafe.Add(a, uint32(A)+60)) = uint16(bV)
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = bV
	*(*int64)(unsafe.Add(a, uint32(A)+44)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(af)))
	bW = *(*int32)(unsafe.Add(a, uint32(dw)+20))
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = bW
	dx = *(*int32)(unsafe.Add(a, uint32(bW)+128))
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = dx
	bX = *(*int32)(unsafe.Add(a, uint32(a6)))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bX)+16)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bY&63)+uint32(_consts[24]))))
	k = bX
	g = bY
	B = dy - 1
	c = A
	goto t
u:
	switch B {
	case 0:
		x = k
		ah = g
		b6 = B
		c7 = w
		ac = H
		goto E
	case 1:
	case 2:
		R = k
		ap = g
		cQ = B
		cR = j
		au = w
		aw = H
		av = i
		goto X
	case 3:
		e = k
		bi = g
		bj = B
		a4 = w
		K = H
		goto J
	default:
		c1 = k
		bJ = g
		bK = B
		bL = j
		bO = w
		bR = H
		bP = i
		goto ai
	}
	ay = base.B2i32(g&8 == 0)
	goto v
w:
	if ay == 0 {
		goto at
	}
	bZ = 0
	az = base.B2i32(g&36 == bZ)
	if az == bZ {
		goto au
	}
	a7 = g & 18
	if a7 == 0 {
		L = a7
		N = az
		X = w
		I = float64(0)
		goto f
	}
	a8 = a7
	a9 = az
	goto x
at:
	hY = *(*float64)(unsafe.Add(a, uint32(k)))
	L = g
	N = ay
	X = w
	I = hY
	goto f
au:
	c6 = *(*int64)(unsafe.Add(a, uint32(k)))
	L = g
	N = az
	X = c6
	I = base.F64_convert_i64_s(c6)
	goto f
y:
	m.StepsLeft = b - 1
	hZ = Fn2259(m, k)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		l = k
		n = a8
		o = a9
		p = j
		r = w
		t = H
		s = i
		q = 0
		goto a
	}
	db = hZ
	goto z
A:
	*(*float64)(unsafe.Add(a, uint32(c))) = I
	ag = c + 40
	goto B
C:
	b1 = 0
	dF = m.G1
	if dF == 2 {
		goto av
	}
	ba = ag
	bb = 25252792
	aB = c
	b2 = b1
aw:
	dO = m.G1
	if dO == 2 {
		goto ax
	}
	b3 = b1
ay:
	dV = m.G1
	if dV == 0 {
		goto az
	}
	bd = b2
aA:
	dX = m.G1
	b4 = 0
	if base.B2i32(dX == b4)|base.B2i32(b3 == b4) != 0 {
		goto aB
	}
aC:
	dZ = m.G1
	if dZ == 0 {
		goto aD
	}
i:
	b5 = 1
	d9 = m.G1
	if d9 == b5 {
		l = ag
		n = L
		o = N
		p = j
		r = X
		t = I
		s = i
		q = b5
		goto a
	}
	goto D
av:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 16
	dJ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(aA)))
	dL = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	ba = dK
	bb = dL
	aB = dM
	b2 = dN
	goto aw
aE:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ba
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bd
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 16
	goto i
ax:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	b3 = dU
	goto ay
az:
	dW = m.G0
	bc = dW - 16
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = aB
	bd = bc
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2256(m, ba, bb, aB)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aE
	}
	goto aC
aD:
	m.G0 = bd + 16
	goto i
F:
	b7 = 0
	b8 = base.B2i32(ah&36 == b7)
	if b8 == b7 {
		goto aF
	}
	b9 = 0
	C = base.B2i32(ah&8 == b9)
	if C == b9 {
		goto aG
	}
	c8 = 0
	if ah&18 == 0 {
		D = C
		z = c8
		J = ac
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ec == 0 {
		D = C
		z = c8
		J = ac
		goto b
	}
	ed = m.G0
	ca = 16
	ai = ed - ca
	m.G0 = ai
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(x)+18)))
	m.StepsLeft = b - 1
	eh = Fn2460(m, ee, ai+8, ef, eg)
	a = m.M
	b = m.StepsLeft
	hV = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	m.G0 = ai + ca
	D = C
	z = hV
	J = ac
b:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	aj = c + 40
	ak = c + 16
	aD = D
	a3 = z
	a5 = J
	goto G
aF:
	hU = *(*int64)(unsafe.Add(a, uint32(x)))
	D = b8
	z = hU
	J = ac
	goto b
aG:
	ad = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.F64_lt(ad, float64(-9.223372036854775e+18)) != 0 {
		goto aH
	}
	if base.F64_gt(ad, float64(9.223372036854775e+18)) != 0 {
		goto aI
	}
	D = C
	z = base.I64_trunc_sat_f64_s(ad)
	J = ad
	goto b
aH:
	D = C
	z = int64(-9223372036854775807 - 1)
	J = ad
	goto b
aI:
	D = C
	z = 9223372036854775807
	J = ad
	goto b
H:
	cb = 0
	ej = m.G1
	if ej == 2 {
		goto aJ
	}
	be = aj
	bf = 25283445
	aF = ak
	cc = cb
aK:
	es = m.G1
	if es == 2 {
		goto aL
	}
	cd = cb
aM:
	ez = m.G1
	if ez == 0 {
		goto aN
	}
	bh = cc
aO:
	eB = m.G1
	ce = 0
	if base.B2i32(eB == ce)|base.B2i32(cd == ce) != 0 {
		goto aP
	}
aQ:
	eD = m.G1
	if eD == 0 {
		goto aR
	}
j:
	eN = m.G1
	if eN == 1 {
		l = aj
		n = ak
		o = aD
		p = j
		r = a3
		t = a5
		s = i
		q = 2
		goto a
	}
	goto I
aJ:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 16
	en = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(aE)))
	ep = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	er = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	be = eo
	bf = ep
	aF = eq
	cc = er
	goto aK
aS:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = be
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bh
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 16
	goto j
aL:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	cd = ey
	goto aM
aN:
	eA = m.G0
	bg = eA - 16
	m.G0 = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = aF
	bh = bg
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2256(m, be, bf, aF)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto aS
	}
	goto aQ
aR:
	m.G0 = bh + 16
	goto j
K:
	al = 0
	eQ = m.G1
	if eQ == 2 {
		goto aT
	}
	d = e
	cf = al
	cg = al
	bk = al
	aH = al
aU:
	e0 = m.G1
	if e0 == 2 {
		goto aV
	}
	bl = al
aW:
	e7 = m.G1
	if e7 == 0 {
		goto aX
	}
	y = cf
	aI = cg
aY:
	e8 = m.G1
	if e8 == 0 {
		goto aZ
	}
	O = aI
	aJ = bk
a0:
	fa = m.G1
	if fa == 0 {
		goto a1
	}
	aK = aJ
	aL = aH
a2:
	fc = m.G1
	cl = 0
	if base.B2i32(fc == cl)|base.B2i32(bl == cl) != 0 {
		goto a3
	}
	bn = y
a4:
	ff = m.G1
	if ff == 0 {
		goto a5
	}
	cp = bn
	cq = O
a6:
	aM = cp
	aN = cq
	bo = aK
	bp = aL
k:
	fl = m.G1
	if fl == 0 {
		goto a7
	}
	aO = aM
	cr = aN
	cs = bo
	bq = bp
a8:
	fo = m.G1
	if fo == 0 {
		goto a9
	}
ba:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(bl == 1) != 0 {
		goto bb
	}
	cu = bq
bc:
	cv = cu
bd:
	fu = m.G1
	if fu == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fE = m.G1
	if fE == 1 {
		l = e
		n = bi
		o = bj
		p = j
		r = a4
		t = K
		s = i
		q = 3
		goto a
	}
	Q = P
	goto L
aT:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 20
	eU = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(am)))
	eW = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(am)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(am)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	d = eV
	cf = eZ
	cg = eW
	bk = eX
	aH = eY
	goto aU
l:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = cA
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(an))) = d
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = cy
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = cz
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 20
	P = 0
	goto c
aV:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bl = e6
	goto aW
aX:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	y = ch
	aI = base.B2i32(ch&18 == 0)
	goto aY
aZ:
	if aI != 0 {
		aO = y
		cr = aI
		cs = bk
		bq = aH
		goto a8
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = e9
	aJ = base.B2i32(y&1024 == 0)
	goto a0
a1:
	if aJ != 0 {
		aM = y
		aN = O
		bo = aJ
		bp = aH
		goto k
	}
	bm = 0
	fb = *(*int32)(unsafe.Add(a, uint32(d)))
	ci = fb + O
	if ci <= bm {
		goto bf
	}
	ck = ci
bg:
	aK = ck
	aL = bm
	goto a2
bf:
	cj = 1
	if y&16 == 0 {
		aM = y
		aN = O
		bo = cj
		bp = bm
		goto k
	}
	ck = cj
	goto bg
a3:
	cm = 1
	m.StepsLeft = b - 1
	fd = Fn2312(m, d, aK, cm)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == cm {
		cw = y
		cx = O
		cy = aK
		cz = aL
		cA = 0
		goto l
	}
	bn = fd
	goto a4
a5:
	if bn != 0 {
		cv = aL
		goto bd
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if cn != 0 {
		goto bh
	}
bi:
	fi = *(*int32)(unsafe.Add(a, uint32(d)))
	fj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	co = fi + fj
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = co
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	cp = fk & -1537
	cq = co
	goto a6
bh:
	fg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryFill(m, fg+fh, int32(0), cn)
	goto bi
a7:
	fm = aM | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(fm)
	if aN != 0 {
		fn = *(*int32)(unsafe.Add(a, uint32(d)+8))
		P = fn
		goto c
	}
	P = 0
	goto c
a9:
	ct = 514
	if aO&ct != ct {
		goto bj
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if fp == 1 {
		fq = *(*int32)(unsafe.Add(a, uint32(d)+8))
		P = fq
		goto c
	}
bj:
	if aO&1 == 0 {
		goto ba
	}
	P = 0
	goto c
bb:
	br = 1
	m.StepsLeft = b - 1
	fs = Fn2260(m, d, br)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == br {
		cw = aO
		cx = cr
		cy = cs
		cz = bq
		cA = br
		goto l
	}
	cu = fs
	goto bc
be:
	P = cv
	goto c
M:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	bs = base.B2i32(cB&2 == 0)
	E = cB
	goto N
O:
	if bs != 0 {
		goto bk
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if fH == 1 {
		fI = *(*int32)(unsafe.Add(a, uint32(e)+12))
		ao = e
		F = E
		h = fI
		goto e
	}
bk:
	if E&16 != 0 {
		goto bl
	}
	cF = 0
	bt = E & 1
	if bt != 0 {
		ao = e
		F = bt
		h = cF
		goto e
	}
	bu = cF
	bv = bt
	goto P
bl:
	cC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cD = base.B2i32(E&1024 == 0)
	if E&1024 == 0 {
		ao = e
		F = cD
		h = cC
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = cE
	F = cD
	h = cC + cE
	goto e
Q:
	fK = m.G1
	if fK == 2 {
		goto bm
	}
	aP = e
	aQ = 1
bn:
	fR = m.G1
	fS = m.G1
	if fS == 2 {
		goto bo
	}
	cH = 0
bp:
	if base.B2i32(fR == 0)|base.B2i32(cH == 0) != 0 {
		goto bq
	}
	cI = aQ
br:
	f1 = m.G1
	if f1 == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gc = m.G1
	if gc == 1 {
		l = e
		n = Q
		o = bu
		p = bv
		r = a4
		t = K
		s = i
		q = 4
		goto a
	}
	cK = bw
	goto R
bm:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 8
	fO = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(cG)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	aP = fP
	aQ = fQ
	goto bn
bt:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = 0
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aP
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = aQ
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 8
	bw = 0
	goto g
bo:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	cH = fY
	goto bp
bq:
	m.StepsLeft = b - 1
	fZ = Fn2260(m, aP, aQ)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto bt
	}
	cI = fZ
	goto br
bs:
	if cI != 0 {
		f2 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
		bw = f2
		goto g
	}
	bw = 0
	goto g
S:
	c9 = base.I64_extend_i32_s(h) << 1
	aR = c + 40
	Y = c9
	Z = c9 + 4
	goto T
U:
	m.StepsLeft = b - 1
	gf = Fn2261(m, aR, Z)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		l = aR
		n = Q
		o = h
		p = F
		r = Y
		t = K
		s = Z
		q = 5
		goto a
	}
	cL = gf
	goto V
W:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if cM != 0 {
		T = cM
		U = Q
		V = h
		W = F
		aa = Y
		ae = K
		ab = Z
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 0 < h {
		goto bu
	}
	cO = h
bv:
	bz = base.I32_wrap_i64(Y)
	gm = 39
	*(*uint16)(unsafe.Add(a, uint32(aS+bz+2))) = uint16(gm)
	gn = 10072
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(gn)
	cP = bz + 3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cP
	T = cP
	U = bz
	V = cO
	W = aS
	aa = Y
	ae = K
	ab = Z
	goto d
bu:
	aT = aS + 3
	aU = Q
	cN = h
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = 1
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(gi)>>4))+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(aT-bx))) = uint8(gj)
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk&15)+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(gl)
	by = cN - bx
	if by != 0 {
		aT = aT + 2
		aU = aU + bx
		cN = by
		goto bw
	}
	cO = by
	goto bv
Y:
	gq = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+8))
	cS = 514
	bA = base.B2i32(ap&cS != cS)
	S = gr
	goto Z
aa:
	if bA != 0 {
		goto bx
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(R)+18)))
	if gt == 1 {
		gu = *(*int32)(unsafe.Add(a, uint32(R)+8))
		bE = ap
		aV = gu
		goto h
	}
bx:
	cT = 0
	bB = ap & 1
	if bB != 0 {
		bE = bB
		aV = cT
		goto h
	}
	bC = bB
	bD = cT
	goto ab
ac:
	cU = 1
	m.StepsLeft = b - 1
	gw = Fn2260(m, R, cU)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == cU {
		l = R
		n = bC
		o = bD
		p = S
		r = au
		t = aw
		s = av
		q = 6
		goto a
	}
	cV = gw
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aV
	if S != 0 {
		goto by
	}
	cW = 25312491
bz:
	aq = c + 40
	ar = cW
	as = c + 32
	goto af
by:
	cW = 25312494
	goto bz
ag:
	cX = 0
	gA = m.G1
	if gA == 2 {
		goto bA
	}
	bF = aq
	bG = ar
	aX = as
	cY = cX
bB:
	gJ = m.G1
	if gJ == 2 {
		goto bC
	}
	cZ = cX
bD:
	gQ = m.G1
	if gQ == 0 {
		goto bE
	}
	bI = cY
bF:
	gS = m.G1
	c0 = 0
	if base.B2i32(gS == c0)|base.B2i32(cZ == c0) != 0 {
		goto bG
	}
bH:
	gU = m.G1
	if gU == 0 {
		goto bI
	}
m:
	g4 = m.G1
	if g4 == 1 {
		l = aq
		n = ar
		o = as
		p = S
		r = au
		t = aw
		s = av
		q = 7
		goto a
	}
	goto ah
bA:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 16
	gE = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(aW)))
	gG = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	bF = gF
	bG = gG
	aX = gH
	cY = gI
	goto bB
bJ:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = 0
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = bF
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bI
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 16
	goto m
bC:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	cZ = gP
	goto bD
bE:
	gR = m.G0
	bH = gR - 16
	m.G0 = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = aX
	bI = bH
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn2256(m, bF, bG, aX)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		goto bJ
	}
	goto bH
bI:
	m.G0 = bI + 16
	goto m
aj:
	aZ = c1
	goto ak
al:
	g8 = m.G1
	if g8 == 2 {
		goto bK
	}
	G = aZ
	bM = 25315852
	a1 = 4
	da = 0
bL:
	hg = m.G1
	if hg != 0 {
		goto bM
	}
	bQ = base.I64_extend_i32_s(a1)
bN:
	hh = m.G1
	hi = m.G1
	if hi == 2 {
		goto bO
	}
	c2 = 0
bP:
	if base.B2i32(hh == 0)|base.B2i32(c2 == 0) != 0 {
		goto bQ
	}
	at = a1
bR:
	hr = m.G1
	c3 = 0
	if base.B2i32(hr == c3)&base.B2i32(c3 < at) != 0 {
		goto bS
	}
n:
	hE = m.G1
	if hE == 1 {
		l = aZ
		n = bJ
		o = bK
		p = bL
		r = bO
		t = bR
		s = bP
		q = 8
		goto a
	}
	goto am
bK:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 20
	hc = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(a0)))
	he = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	hW = *(*int64)(unsafe.Add(a, uint32(a0)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	G = hd
	bM = hf
	a1 = he
	da = hW
	goto bL
bT:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = 0
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = G
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(a2)+12)) = bQ
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 20
	goto n
bM:
	bQ = da
	goto bN
bO:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	c2 = ho
	goto bP
bQ:
	m.StepsLeft = b - 1
	hp = Fn2261(m, G, bQ)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		goto bT
	}
	at = hp
	goto bR
bS:
	if at != 0 {
		goto bU
	}
bV:
	hu = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = at + hu
	goto n
bU:
	hs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(G)+16))
	base.MemoryCopy(m, hs+ht, bM, at)
	goto bV
an:
	bN = T
	goto ao
ap:
	c4 = 1
	m.StepsLeft = b - 1
	Fn2414(m, af, bN, c4)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == c4 {
		l = bN
		n = U
		o = V
		p = W
		r = aa
		t = ae
		s = ab
		q = 9
		goto a
	}
	goto aq
ar:
	m.G0 = c - -64
	goto as
}
func Fn3800(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, cN, cO, cP, cQ, cR, g, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var C, s, D, bf, bg, bh, bi, bj, bk, c1, c2, c3, c4, c5, c6, c7 int32
	var y, c8, c9, ab, av, bl, d, bm, aw, bn, bo, bp, bq, k, ax, br int32
	var bs, bt, ay, bu, E, bv, ac, bw, az, bx, by, aA, ad, bz, bA, bB int32
	var bC, bD, bE, da, bF, l, db, F, ae, af, G, aB, e, aC, t, dc int32
	var dd, bG, bH, aD, bI, de, bJ, bK, bL, ag, aE, aF, aG, aH, df, bM int32
	var dg, dh, j, b, H, bN, u, di, bO, bP, ah, x, z, dj, dk, bQ int32
	var dl, dm, A, I, dn, bR, do, dp, bS, dq, ai, dr, bT, aj, ds, dt int32
	var du, B, dv, dw, dx, bU, aI, aJ, ak, dy, dz, bV, aK, aL, aM, dA int32
	var bW, aN, bX, dB, dC, aO, aP, aQ, f, aR, aS, bY, J, bZ, n, aT int32
	var b0, b1, b2, aU, b3, K, b4, al, b5, aV, b6, b7, aW, am, b8, b9 int32
	var ca, cb, cc, cd, dD, ce, o, dE, L, N, an, dF, cf, cg, ch, ci int32
	var ao, aX, aY, aZ, a0, a1, dG, cj, a2, dH, dI, dJ, O, dK, ck, dL int32
	var a3, dM, dN, p, q, a4, cl, cm, cn, a5, co, P, cp, ap, cq, a6 int32
	var cr, cs, a7, aq, ct, cu, cv, cw, cx, cy, dO, cz, r, cA, dP, dQ int32
	var cB, dR, dS, cC, dT, a8, a9, cD, dU, dV, dW, Q, R, S, T, U int32
	var V, W, X, Y, dX, dY, dZ, d0, d1, d2, h, d3, d4, d5 int32
	var ba, d6, d7, d8, cE, cF, cG, cH, ar, cI, cJ, cK, i, as, bb, at int64
	var v, bc, bd, be, d9, cL, au, cM, Z, aa int64
	w = 0
	ba = 0
	cN = m.G1
	if cN == 2 {
		goto j
	}
	C = l0
	s = l1
	D = l2
	bf = w
	bg = w
	bh = w
	bi = w
	bj = w
	cE = ba
	bk = w
	cF = ba
	cG = ba
k:
	c1 = m.G1
	if c1 == 2 {
		goto l
	}
	y = w
m:
	c8 = m.G1
	if c8 == 0 {
		goto n
	}
	af = bf
	G = bg
	aB = bh
	e = bi
	aC = bj
	i = cE
	t = bk
	as = cF
	bb = cG
o:
	dc = m.G1
	if dc == 0 {
		goto p
	}
	ag = C
	aE = s
	aF = D
	aG = af
	aH = G
q:
	df = m.G1
	bM = 0
	if base.B2i32(df == bM)|base.B2i32(y == bM) != 0 {
		goto r
	}
s:
	dh = m.G1
	if dh == 0 {
		goto e
	}
	j = ag
	b = aE
	H = aF
	bN = aG
	u = aH
t:
	di = m.G1
	if di == 0 {
		goto u
	}
	ah = bN
	x = aB
	z = aC
v:
	dj = m.G1
	if dj == 0 {
		goto w
	}
	A = H
	I = ah
	v = as
x:
	dn = m.G1
	if I != 0 {
		goto y
	}
	bR = 1
z:
	if bR != 0 {
		goto A
	}
	aj = I
B:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(y == 2) != 0 {
		goto C
	}
	B = x
D:
	dv = m.G1
	if dv == 0 {
		goto E
	}
	bU = A
F:
	aI = bU
	aJ = aj
	ak = B
	bc = v
G:
	dy = m.G1
	if dy == 0 {
		goto H
	}
	aK = aI
	aL = aJ
	aM = ak
	bd = bc
h:
	dA = m.G1
	if dA == 0 {
		goto I
	}
J:
	bW = aK
	aN = aL
	bX = aM
	be = bd
K:
	dB = m.G1
	if dB == 0 {
		goto L
	}
	ao = bW
	aX = aN
	aY = u
	aZ = bX
	a0 = z
	a1 = t
M:
	dG = m.G1
	if ao != 0 {
		goto N
	}
	cj = 1
O:
	if cj != 0 {
		goto P
	}
	a3 = aY
	au = i
Q:
	dM = m.G1
	if dM == 0 {
		goto R
	}
	cA = a3
	cM = au
S:
	dP = m.G1
	if dP == 0 {
		goto T
	}
	a8 = j
	a9 = b
	cD = cA
U:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(y == 4) != 0 {
		goto V
	}
e:
	dW = m.G1
	if dW == 0 {
		goto W
	}
X:
	m.StepsLeft = c
	return
j:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 60
	cR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	cT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(g)+28))
	d6 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+40))
	d7 = *(*int64)(unsafe.Add(a, uint32(g)+44))
	d8 = *(*int64)(unsafe.Add(a, uint32(g)+52))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = cS
	s = c0
	D = cT
	bf = cU
	bg = cV
	bh = cW
	bi = cX
	bj = cY
	cE = d6
	bk = cZ
	cF = d7
	cG = d8
	goto k
d:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = Y
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = W
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(h)+44)) = aa
	*(*int64)(unsafe.Add(a, uint32(h)+52)) = bb
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 60
	m.StepsLeft = c
	return
l:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	y = c7
	goto m
n:
	c9 = m.G0
	ab = c9 - 48
	m.G0 = ab
	av = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(av)))
	cH = *(*int64)(unsafe.Add(a, uint32(s)+24))
	d = bl + base.I32_wrap_i64(cH)
	bm = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	aw = bm & 255
	if 0 <= bm {
		F = aw
		ae = d
		ar = 1
		goto f
	}
	bn = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	bo = bn & 255
	if 0 <= bn {
		goto Y
	}
	bp = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if 0 <= bp {
		goto Z
	}
	k = ab + 40
	ax = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 0 <= ax {
		goto aa
	}
	br = 255
	bs = ax & br
	bt = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	ay = bt & br
	if 0 <= bt {
		goto ab
	}
	bu = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	E = (bu&127 | bs<<14) & 2080895
	if 0 <= bu {
		goto ac
	}
	bv = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	ac = (ay<<14 | bv&127) & 2080895
	if 0 <= bv {
		goto ad
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	az = bw | E<<14
	bx = base.I32_extend8_s(bw)
	if 0 <= bx {
		goto ae
	}
	by = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	aA = by&255 | ac<<14
	ad = ac | E<<7
	if 0 <= by {
		goto af
	}
	bz = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	bA = bz&255 | az<<14
	if 0 <= bz {
		goto ag
	}
	bC = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	bD = bC&255 | aA<<14
	bE = bA & 2080895
	if 0 <= bC {
		goto ah
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	bF = 15
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bD<<8&532709120|(da|bE<<(uint(bF)%32))) | base.I64_extend_i32_u(int32(uint32(bx)>>3)&bF|ad<<4)<<32
	l = 9
a:
	db = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	F = db & 2147483647
	ae = d
	ar = base.I64_extend_i32_u(l)
f:
	cI = ar + cH
	cJ = cI + base.I64_extend_i32_u(F)
	cK = int64(*(*int32)(unsafe.Add(a, uint32(av)+8)))
	af = base.B2i32(cK < cJ)
	G = F
	aB = av
	e = ab
	aC = ae
	i = cJ
	t = bl
	as = cK
	bb = cI
	goto o
Y:
	F = bo | aw<<7&16256
	ae = d
	ar = 2
	goto f
Z:
	bq = bo << 7 & 16256
	F = bq | aw<<14&2080768 | bp
	ae = bq
	ar = 3
	goto f
aa:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(ax) & 255
	l = 1
	goto a
ab:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bs<<7&16256 | ay)
	l = 2
	goto a
ac:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(E | ay<<7&16256)
	l = 3
	goto a
ad:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(ac | E<<7)
	l = 4
	goto a
ae:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(az|ac<<7) | base.I64_extend_i32_u(int32(uint32(E)>>18))<<32
	l = 5
	goto a
af:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aA|az<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ad)>>18))<<32
	l = 6
	goto a
ag:
	bB = 7
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bA&-266354561|aA<<(uint(bB)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ad)>>11))<<32
	l = bB
	goto a
ah:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bD&-266354561|bE<<7) | base.I64_extend_i32_u(int32(uint32(ad)>>4))<<32
	l = 8
	goto a
p:
	if af != 0 {
		aD = af
		goto i
	}
	dd = base.B2i32(G == 0)
	if G == 0 {
		aD = dd
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(s)+76))
	bH = base.B2i32(D <= bG)
	if D <= bG {
		j = C
		b = s
		H = D
		bN = bH
		u = G
		goto t
	}
	aD = bH
i:
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = 267
	bI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	de = *(*int32)(unsafe.Add(a, uint32(s)))
	bJ = *(*int32)(unsafe.Add(a, uint32(de)))
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	ag = bK
	aE = bJ
	aF = bL
	aG = aD
	aH = bI
	goto q
r:
	m.StepsLeft = c - 1
	Fn3714(m, ag, 25372394, e)
	a = m.M
	c = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		Q = ag
		R = aE
		S = aF
		T = aG
		U = aH
		V = aB
		W = aC
		Z = i
		X = t
		aa = as
		Y = 0
		goto d
	}
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	bO = H + u
	bP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ah = bO
	x = bP
	z = base.B2i32(uint32(bP) < uint32(bO))
	goto v
w:
	if z == 0 {
		goto ai
	}
	if x != 0 {
		goto aj
	}
	bQ = 64
ak:
	at = base.I64_extend_i32_s(bQ)
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(at) < uint64(base.I64_extend_i32_u(ah)) {
		at = at << 1
		goto al
	}
	dl = *(*int32)(unsafe.Add(a, _consts[26]))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	A = dm
	I = dl
	v = at
	goto x
ai:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aI = H
	aJ = ah
	ak = dk
	bc = as
	goto G
aj:
	bQ = x
	goto ak
y:
	bR = dn
	goto z
A:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(y == 1) != 0 {
		goto am
	}
	ai = I
an:
	dr = m.G1
	if ai != 0 {
		goto ao
	}
	bT = 1
ap:
	if bT == 0 {
		aK = A
		aL = ai
		aM = x
		bd = v
		goto h
	}
	aj = ai
	goto B
am:
	m.StepsLeft = c - 1
	dp = Fn2247(m)
	a = m.M
	c = m.StepsLeft
	bS = 1
	dq = m.G1
	if dq == bS {
		Q = j
		R = b
		S = A
		T = I
		U = u
		V = x
		W = z
		Z = i
		X = t
		aa = v
		Y = bS
		goto d
	}
	ai = dp
	goto an
ao:
	bT = dr
	goto ap
C:
	m.StepsLeft = c - 1
	dt = Fn2254(m, A, v)
	a = m.M
	c = m.StepsLeft
	du = m.G1
	if du == 1 {
		Q = j
		R = b
		S = A
		T = aj
		U = u
		V = x
		W = z
		Z = i
		X = t
		aa = v
		Y = 2
		goto d
	}
	B = dt
	goto D
E:
	dw = base.B2i32(B == 0)
	if B == 0 {
		aK = dw
		aL = aj
		aM = B
		bd = v
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(v)
	dx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bU = dx
	goto F
H:
	if u != 0 {
		goto aq
	}
ar:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bV = u + dz
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	bW = bV
	aN = aJ
	bX = ak
	be = bc
	goto K
aq:
	base.MemoryCopy(m, aI+ak, t+base.I32_wrap_i64(bb), u)
	goto ar
I:
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 7
	goto J
L:
	*(*uint32)(unsafe.Add(a, uint32(b)+44)) = uint32(i)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	dC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dC
	aO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if aQ <= aO {
		goto as
	}
	f = aO + t
	aR = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	aS = aR & 255
	if 0 <= aR {
		L = 1
		N = aS
		an = aR
		goto g
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	J = bY & 255
	if 0 <= bY {
		goto at
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	if 0 <= bZ {
		goto au
	}
	n = e + 40
	aT = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= aT {
		goto av
	}
	b0 = 255
	b1 = aT & b0
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	aU = b2 & b0
	if 0 <= b2 {
		goto aw
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	K = (b3&127 | b1<<14) & 2080895
	if 0 <= b3 {
		goto ax
	}
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	al = (aU<<14 | b4&127) & 2080895
	if 0 <= b4 {
		goto ay
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	aV = b5 | K<<14
	b6 = base.I32_extend8_s(b5)
	if 0 <= b6 {
		goto az
	}
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	aW = b7&255 | al<<14
	am = al | K<<7
	if 0 <= b7 {
		goto aA
	}
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	b9 = b8&255 | aV<<14
	if 0 <= b8 {
		goto aB
	}
	cb = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	cc = cb&255 | aW<<14
	cd = b9 & 2080895
	if 0 <= cb {
		goto aC
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	ce = 15
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(cc<<8&532709120|(dD|cd<<(uint(ce)%32))) | base.I64_extend_i32_u(int32(uint32(b6)>>3)&ce|am<<4)<<32
	o = 9
b:
	dE = *(*int32)(unsafe.Add(a, uint32(e)+40))
	L = o
	N = dE & 2147483647
	an = J
g:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO + L
	dF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N + dF
	cf = L
	cg = N
	ch = an
	ci = f
aD:
	d9 = int64(*(*int32)(unsafe.Add(a, uint32(aP)+8)))
	ao = base.B2i32(i < d9)
	aX = cf
	aY = aP
	aZ = cg
	a0 = ch
	a1 = ci
	goto M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ + 1
	cf = aN
	cg = aQ
	ch = z
	ci = t
	goto aD
at:
	L = 2
	N = J | aS<<7&16256
	an = J
	goto g
au:
	L = 3
	N = aS<<14&2080768 | J<<7&16256 | bZ
	an = J
	goto g
av:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(aT) & 255
	o = 1
	goto b
aw:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(b1<<7&16256 | aU)
	o = 2
	goto b
ax:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(K | aU<<7&16256)
	o = 3
	goto b
ay:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(al | K<<7)
	o = 4
	goto b
az:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(aV|al<<7) | base.I64_extend_i32_u(int32(uint32(K)>>18))<<32
	o = 5
	goto b
aA:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(aW|aV<<7&266354560) | base.I64_extend_i32_u(int32(uint32(am)>>18))<<32
	o = 6
	goto b
aB:
	ca = 7
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(b9&-266354561|aW<<(uint(ca)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(am)>>11))<<32
	o = ca
	goto b
aC:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(cc&-266354561|cd<<7) | base.I64_extend_i32_u(int32(uint32(am)>>4))<<32
	o = 8
	goto b
N:
	cj = dG
	goto O
P:
	a2 = aY
aE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(y == 3) != 0 {
		goto aF
	}
aG:
	dJ = m.G1
	if dJ == 0 {
		goto aH
	}
	ck = a2
aI:
	dL = m.G1
	if dL != 0 {
		goto aJ
	}
	cL = 4
aK:
	a3 = ck
	au = cL
	goto Q
aF:
	m.StepsLeft = c - 1
	Fn3777(m, j, b)
	a = m.M
	c = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		Q = j
		R = b
		S = ao
		T = aX
		U = a2
		V = aZ
		W = a0
		Z = i
		X = a1
		aa = be
		Y = 3
		goto d
	}
	goto aG
aH:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O == 0 {
		cA = O
		cM = i
		goto S
	}
	dK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if dK <= 4 {
		a2 = O
		goto aE
	}
	ck = O
	goto aI
aJ:
	cL = i
	goto aK
R:
	dN = *(*int32)(unsafe.Add(a, uint32(a3)))
	p = dN + base.I32_wrap_i64(au)
	q = b + 88
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if 0 <= a4 {
		goto aL
	}
	cl = 255
	cm = a4 & cl
	cn = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	a5 = cn & cl
	if 0 <= cn {
		goto aM
	}
	co = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	P = (co&127 | cm<<14) & 2080895
	if 0 <= co {
		goto aN
	}
	cp = int32(*(*int8)(unsafe.Add(a, uint32(p)+3)))
	ap = (a5<<14 | cp&127) & 2080895
	if 0 <= cp {
		goto aO
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	a6 = cq | P<<14
	cr = base.I32_extend8_s(cq)
	if 0 <= cr {
		goto aP
	}
	cs = int32(*(*int8)(unsafe.Add(a, uint32(p)+5)))
	a7 = cs&255 | ap<<14
	aq = ap | P<<7
	if 0 <= cs {
		goto aQ
	}
	ct = int32(*(*int8)(unsafe.Add(a, uint32(p)+6)))
	cu = ct&255 | a6<<14
	if 0 <= ct {
		goto aR
	}
	cw = int32(*(*int8)(unsafe.Add(a, uint32(p)+7)))
	cx = cw&255 | a7<<14
	cy = cu & 2080895
	if 0 <= cw {
		goto aS
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	cz = 15
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(cx<<8&532709120|(dO|cy<<(uint(cz)%32))) | base.I64_extend_i32_u(int32(uint32(cr)>>3)&cz|aq<<4)<<32
	r = 9
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au + base.I64_extend_i32_u(r)
	goto e
aL:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(a4) & 255
	r = 1
	goto c
aM:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(cm<<7&16256 | a5)
	r = 2
	goto c
aN:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(P | a5<<7&16256)
	r = 3
	goto c
aO:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(ap | P<<7)
	r = 4
	goto c
aP:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(a6|ap<<7) | base.I64_extend_i32_u(int32(uint32(P)>>18))<<32
	r = 5
	goto c
aQ:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(a7|a6<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aq)>>18))<<32
	r = 6
	goto c
aR:
	cv = 7
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(cu&-266354561|a7<<(uint(cv)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aq)>>11))<<32
	r = cv
	goto c
aS:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(cx&-266354561|cy<<7) | base.I64_extend_i32_u(int32(uint32(aq)>>4))<<32
	r = 8
	goto c
T:
	dQ = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if dQ != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 267
	cB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(b)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	cC = *(*int32)(unsafe.Add(a, uint32(j)))
	dT = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dT
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dS
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cB
	a8 = cC
	a9 = e + 16
	cD = cB
	goto U
V:
	m.StepsLeft = c - 1
	Fn3714(m, a8, 25372394, a9)
	a = m.M
	c = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		Q = a8
		R = a9
		S = ao
		T = aX
		U = cD
		V = aZ
		W = a0
		Z = cM
		X = a1
		aa = be
		Y = 4
		goto d
	}
	goto e
W:
	m.G0 = e + 48
	goto X
}
func Fn3812(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, a8, a9, ba, bb, bc, p, bd, be, bf, bg, bh, bi, c, d, ac int32
	var ay, w, az, bj, bk, bl, bm, bn, bo, bp, e, bq, br, aA, bs, bt int32
	var bu, f, I, A, bv, bw, B, bx, aB, by, aC, bz, bA, J, bB, aD int32
	var ad, bC, bD, aE, bE, K, bF, aF, ae, bG, L, bH, bI, af, aG, aH int32
	var aI, aJ, ag, ah, bJ, ai, aK, C, N, bK, aL, bL, bM, x, D, bN int32
	var aM, bO, bP, bQ, O, bR, aN, aj, bS, bT, bU, q, bV, aO, ak, al int32
	var bW, am, an, bX, aP, E, r, bY, aQ, bZ, b0, y, F, b1, aR, b2 int32
	var b3, b4, P, b5, aS, ao, b6, b7, b8, s, b9, aT, ap, aq, ca, ar int32
	var as, cb, cc, o, Q, cd, aU, at, ce, cf, cg, g, ch, ci, R, cj int32
	var S, ck, cl, cm, T, cn, aV, co, cp, U, cq, au, aW, cr, aX, cs int32
	var ct, aY, aZ, cu, cv, V, cw, cx, W, cy, cz, cA, av, cB, cC, cD int32
	var cE, cF, a0, a1, a2, cG, cH, X, cI, cJ, a3, a4, cK, cL, cM, cN int32
	var aw, cO, a5, cP, cQ, cR, h, i, j, k, l, cS, cT, cU, cV, cW int32
	var cX, t, cY, cZ, c0 int32
	var c1, G, Y, u, Z, aa, v, ab, a6, z, a7, c2, ax, n int64
	_, _, _ = cC, cE, cP
	H = 0
	a8 = m.G1
	if a8 == 2 {
		goto h
	}
	c = l0
	d = l1
	ac = l2
	ay = H
	w = H
	G = 0
	az = H
i:
	bj = m.G1
	if bj == 2 {
		goto j
	}
	e = H
k:
	bq = m.G1
	if bq == 0 {
		goto l
	}
	f = ac
	I = ay
	A = az
m:
	bv = m.G1
	if bv == 0 {
		goto n
	}
	B = I
o:
	bx = m.G1
	if B != 0 {
		goto p
	}
	aB = 1
q:
	if aB != 0 {
		goto r
	}
	ad = B
s:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	K = ad
u:
	bF = m.G1
	if K != 0 {
		goto v
	}
	aF = 1
w:
	if aF == 0 {
		L = K
		goto x
	}
	ae = K
y:
	bG = m.G1
	if bG == 0 {
		goto z
	}
	L = ae
x:
	bH = m.G1
	if bH == 0 {
		goto A
	}
	aJ = w
B:
	ag = L
	ah = aJ
c:
	bJ = m.G1
	if bJ == 0 {
		goto C
	}
	C = ag
	N = ah
D:
	bK = m.G1
	if bK == 0 {
		goto E
	}
	x = C
	D = N
	u = G
F:
	bN = m.G1
	if D != 0 {
		goto G
	}
	aM = 1
H:
	if aM != 0 {
		goto I
	}
	aj = D
J:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	q = x
L:
	bV = m.G1
	if bV == 0 {
		goto M
	}
	ak = q
	al = aj
d:
	bW = m.G1
	if bW == 0 {
		goto N
	}
O:
	am = ak
	an = al
	Z = u
e:
	bX = m.G1
	if bX == 0 {
		goto P
	}
	E = am
	r = an
Q:
	bY = m.G1
	if bY == 0 {
		goto R
	}
	y = f
	F = E
	v = Z
S:
	b1 = m.G1
	if F != 0 {
		goto T
	}
	aR = 1
U:
	if aR != 0 {
		goto V
	}
	ao = F
W:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(e == 5) != 0 {
		goto X
	}
	s = y
Y:
	b9 = m.G1
	if b9 == 0 {
		goto Z
	}
	ap = s
	aq = ao
f:
	ca = m.G1
	if ca == 0 {
		goto aa
	}
ab:
	ar = ap
	as = aq
	ab = v
g:
	cb = m.G1
	if cb == 0 {
		goto ac
	}
	o = ar
	Q = as
ad:
	cd = m.G1
	if cd == 0 {
		goto ae
	}
	at = Q
	z = ab
af:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(e == 6) != 0 {
		goto ag
	}
	g = at
ah:
	ch = m.G1
	if ch == 0 {
		goto ai
	}
	R = r
aj:
	cj = m.G1
	if cj == 0 {
		goto ak
	}
	S = R
al:
	ck = m.G1
	if ck == 0 {
		goto am
	}
	T = S
an:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(e == 7) != 0 {
		goto ao
	}
	U = T
ap:
	cq = m.G1
	if cq == 0 {
		goto aq
	}
	aW = U
ar:
	cr = m.G1
	if cr == 0 {
		goto as
	}
	aX = aW
at:
	cs = m.G1
	if cs == 0 {
		goto au
	}
	aY = aX
av:
	aZ = aY
aw:
	cu = m.G1
	if cu == 0 {
		goto ax
	}
	V = aZ
ay:
	cw = m.G1
	if cw == 0 {
		goto az
	}
	W = V
aA:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 8) != 0 {
		goto aB
	}
	av = W
aC:
	cB = m.G1
	if cB == 0 {
		goto aD
	}
	a1 = av
aE:
	a2 = a1
aF:
	cG = m.G1
	if cG == 0 {
		goto aG
	}
	X = a2
aH:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 9) != 0 {
		goto aI
	}
aJ:
	a3 = g
	a4 = X
	a7 = z
aK:
	cK = m.G1
	if cK == 0 {
		goto aL
	}
	aw = c
	ax = a7
aM:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 10) != 0 {
		goto aN
	}
b:
	cR = m.G1
	if cR == 0 {
		goto aO
	}
aP:
	m.StepsLeft = b
	return
h:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 32
	bc = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	be = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+16))
	c1 = *(*int64)(unsafe.Add(a, uint32(p)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(p)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = bd
	d = bi
	ac = be
	ay = bg
	w = bf
	G = c1
	az = bh
	goto i
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = l
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = A
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 32
	m.StepsLeft = b
	return
j:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	e = bp
	goto k
l:
	br = m.G0
	aA = br - 16
	m.G0 = aA
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+124))
	base.MemoryFill(m, d, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	bu = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f = bt + 20
	I = bu
	A = aA
	goto m
n:
	if I != 0 {
		ag = I
		ah = w
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, _consts[26]))
	B = bw
	goto o
p:
	aB = bx
	goto q
r:
	by = m.G1
	aC = 0
	if base.B2i32(by == aC)|base.B2i32(e == aC) != 0 {
		goto aQ
	}
	J = B
aR:
	bB = m.G1
	if J != 0 {
		goto aS
	}
	aD = 1
aT:
	if aD == 0 {
		ae = J
		goto y
	}
	ad = J
	goto s
aQ:
	m.StepsLeft = b - 1
	bz = Fn2247(m)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		h = c
		i = f
		j = B
		k = w
		n = G
		l = 0
		goto a
	}
	J = bz
	goto aR
aS:
	aD = bB
	goto aT
t:
	m.StepsLeft = b - 1
	bD = Fn2254(m, 0, 32)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bE = m.G1
	if bE == aE {
		h = c
		i = f
		j = ad
		k = w
		n = G
		l = aE
		goto a
	}
	K = bD
	goto u
v:
	aF = bF
	goto w
z:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 7
	ag = ae
	ah = w
	goto c
A:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+68))
	af = bI << 5
	aG = 32 - af
	if aG != 0 {
		goto aU
	}
	aI = af
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = L
	aJ = aI
	goto B
aU:
	aH = L + af
	base.MemoryFill(m, aH, int32(0), aG)
	aI = aH
	goto aV
C:
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ai
	*(*uint8)(unsafe.Add(a, uint32(d)+58)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai
	aK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	C = aK
	N = base.B2i32(uint32(f) <= uint32(aK))
	goto D
E:
	if N != 0 {
		am = C
		an = N
		Z = G
		goto e
	}
	if C != 0 {
		goto aW
	}
	aL = 64
aX:
	Y = base.I64_extend_i32_s(aL)
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(Y) < uint64(base.I64_extend_i32_u(f)) {
		Y = Y << 1
		goto aY
	}
	bL = *(*int32)(unsafe.Add(a, _consts[26]))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	x = bM
	D = bL
	u = Y
	goto F
aW:
	aL = C
	goto aX
G:
	aM = bN
	goto H
I:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(e == 2) != 0 {
		goto aZ
	}
	O = D
a0:
	bR = m.G1
	if O != 0 {
		goto a1
	}
	aN = 1
a2:
	if aN == 0 {
		ak = x
		al = O
		goto d
	}
	aj = O
	goto J
aZ:
	m.StepsLeft = b - 1
	bP = Fn2247(m)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		h = c
		i = f
		j = x
		k = D
		n = u
		l = 2
		goto a
	}
	O = bP
	goto a0
a1:
	aN = bR
	goto a2
K:
	m.StepsLeft = b - 1
	bT = Fn2254(m, x, u)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		h = c
		i = f
		j = x
		k = aj
		n = u
		l = 3
		goto a
	}
	q = bT
	goto L
M:
	aO = base.B2i32(q == 0)
	if q == 0 {
		ak = q
		al = aO
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*uint32)(unsafe.Add(a, uint32(d)+32)) = uint32(u)
	am = q
	an = aO
	Z = u
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 7
	goto O
P:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	E = aP
	r = base.B2i32(uint32(f) <= uint32(aP))
	goto Q
R:
	if r != 0 {
		ar = f
		as = E
		ab = Z
		goto g
	}
	if E != 0 {
		goto a3
	}
	aQ = 64
a4:
	aa = base.I64_extend_i32_s(aQ)
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(aa) < uint64(base.I64_extend_i32_u(f)) {
		aa = aa << 1
		goto a5
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[26]))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = b0
	F = bZ
	v = aa
	goto S
a3:
	aQ = E
	goto a4
T:
	aR = b1
	goto U
V:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 4) != 0 {
		goto a6
	}
	P = F
a7:
	b5 = m.G1
	if P != 0 {
		goto a8
	}
	aS = 1
a9:
	if aS == 0 {
		ap = y
		aq = P
		goto f
	}
	ao = P
	goto W
a6:
	m.StepsLeft = b - 1
	b3 = Fn2247(m)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		h = c
		i = y
		j = F
		k = r
		n = v
		l = 4
		goto a
	}
	P = b3
	goto a7
a8:
	aS = b5
	goto a9
X:
	m.StepsLeft = b - 1
	b7 = Fn2254(m, y, v)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		h = c
		i = y
		j = ao
		k = r
		n = v
		l = 5
		goto a
	}
	s = b7
	goto Y
Z:
	aT = base.B2i32(s == 0)
	if s == 0 {
		ap = s
		aq = aT
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*uint32)(unsafe.Add(a, uint32(d)+20)) = uint32(v)
	ar = s
	as = aT
	ab = v
	goto g
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 7
	goto ab
ac:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+68))
	o = c + 68
	Q = cc
	goto ad
ae:
	if Q != 0 {
		a3 = Q
		a4 = r
		a7 = ab
		goto aK
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = a6
	at = aU
	z = a6
	goto af
ag:
	m.StepsLeft = b - 1
	cf = Fn2272(m, 25361536, A)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		h = c
		i = o
		j = at
		k = r
		n = z
		l = 6
		goto a
	}
	g = cf
	goto ah
ai:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+44))
	R = ci
	goto aj
ak:
	if R != 0 {
		aX = R
		goto at
	}
	S = base.B2i32(g == 0)
	goto al
am:
	if S != 0 {
		aW = S
		goto ar
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	T = cm
	goto an
ao:
	aV = 0
	m.StepsLeft = b - 1
	co = Fn2298(m, T, g, -1, 165, aV, o, aV)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		h = c
		i = o
		j = g
		k = T
		n = z
		l = 7
		goto a
	}
	U = co
	goto ap
aq:
	if U == 1 {
		goto ba
	}
	au = U
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = au
	aZ = au
	goto aw
ba:
	au = 11
	goto bb
as:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 7
	goto b
au:
	ct = base.B2i32(g == 0)
	if g == 0 {
		goto b
	}
	aY = ct
	goto av
ax:
	cv = *(*int32)(unsafe.Add(a, _consts[6]))
	V = base.B2i32(cv == 0)
	goto ay
az:
	if V != 0 {
		a2 = V
		goto aF
	}
	cx = *(*int32)(unsafe.Add(a, _consts[7]))
	W = cx
	goto aA
aB:
	m.StepsLeft = b - 1
	cz = m.T0[W].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		h = c
		i = o
		j = g
		k = W
		n = z
		l = 8
		goto a
	}
	av = cz
	goto aC
aD:
	cC = 28480488
	cD = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = cD - av
	cE = 28480524
	cF = *(*int32)(unsafe.Add(a, _consts[9]))
	a0 = cF - 1
	*(*int32)(unsafe.Add(a, _consts[9])) = a0
	a1 = a0
	goto aE
aG:
	cH = *(*int32)(unsafe.Add(a, _consts[10]))
	X = cH
	goto aH
aI:
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		h = c
		i = o
		j = g
		k = X
		n = z
		l = 9
		goto a
	}
	goto aJ
aL:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cL != 0 {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 4
	c2 = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	cN = *(*int32)(unsafe.Add(a, uint32(o)))
	aw = cN
	ax = c2
	goto aM
aN:
	a5 = 1
	m.StepsLeft = b - 1
	cP = Fn2441(m, aw, a5, ax)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == a5 {
		h = aw
		i = o
		j = a3
		k = a4
		n = ax
		l = 10
		goto a
	}
	goto b
aO:
	m.G0 = A + 16
	goto aP
}
func Fn3981(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, a0, a1, a2, a3, a4, j, a5, a6, a7, a8, a9, ba, bb, t, f int32
	var u, ao, ap, aq, ar, bc, bd, be, bf, bg, bh, bi, h, bj, bk, as int32
	var K, bl, at, g, i, e, A, bm, L, bn, B, N, bo, au, bp, bq int32
	var O, P, br, av, b, d, bs, x, bt, aw, bu, ax, bv, bw, bx, by int32
	var k, ay, bz, Q, az, bA, bB, bC, aA, aB, bD, bE, R, S, l, C int32
	var bF, aC, bG, T, aD, bH, bI, aE, bJ, bK, U, aF, aG, V, W, bL int32
	var aH, D, X, bM, bN, bO, bP, aI, E, Y, bQ, aJ, y, bR, aK, aL int32
	var aM, Z, aN, aO, aP, aQ, aR, aS, aT, aa, v, aU, aV, ab, ac, bS int32
	var z, aW, aX, ad, bT, aY, F, ae, bU, af, ag, bV, bW, ah, bX, aZ int32
	var ai, aj, ak, bY, bZ, G, H, b0, b1, b2, I, al, am, an, b3, b4 int32
	var b5, n, o, p, q, r, b6, b7, b8, b9, ca, cb, s, cc, cd, ce int32
	var J int64
	w = 0
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	t = l0
	f = l1
	u = l2
	ao = w
	ap = w
	aq = w
	ar = w
i:
	bc = m.G1
	if bc == 2 {
		goto j
	}
	h = w
k:
	bj = m.G1
	if bj == 0 {
		goto l
	}
	g = ao
	i = ap
	e = aq
	A = ar
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	B = t
	N = A
o:
	bo = m.G1
	au = 0
	if base.B2i32(bo == au)|base.B2i32(h == au) != 0 {
		goto p
	}
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	O = B
	P = N
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	av = P
u:
	b = O
	d = av
v:
	bs = m.G1
	if bs == 0 {
		goto w
	}
	x = f
x:
	bt = m.G1
	if x != 0 {
		goto y
	}
	aw = 1
z:
	if aw != 0 {
		goto A
	}
B:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
D:
	by = m.G1
	if by == 0 {
		goto E
	}
	l = x
	C = g
F:
	bF = m.G1
	if bF == 0 {
		goto G
	}
	D = l
	X = C
H:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
J:
	bO = m.G1
	if bO == 0 {
		goto K
	}
	aI = D
L:
	E = aI
	Y = X
M:
	bQ = m.G1
	if bQ == 0 {
		goto N
	}
	F = E
	ae = Y
O:
	bU = m.G1
	if bU == 0 {
		goto P
	}
	ag = F
Q:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
S:
	ah = ag
b:
	bX = m.G1
	if bX == 0 {
		goto T
	}
	aZ = b
	ai = ah
	aj = ae
	ak = d
U:
	bY = m.G1
	if bY == 0 {
		goto V
	}
	G = aZ
	H = ai
W:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(h == 5) != 0 {
		goto X
	}
Y:
	b2 = m.G1
	if b2 == 0 {
		goto Z
	}
	I = G
	al = H
	am = aj
	an = ak
c:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
ab:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
	m.StepsLeft = c
	return
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 28
	a4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+24))
	t = a5
	f = a6
	u = a7
	ao = a8
	ap = bb
	aq = a9
	ar = ba
	goto i
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = r
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = i
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 28
	m.StepsLeft = c
	return
j:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	h = bi
	goto k
l:
	bk = m.G0
	as = bk - 32
	m.G0 = as
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if K&8192 != 0 {
		goto ad
	}
	bl = *(*int32)(unsafe.Add(a, uint32(t+12)))
	at = bl
ae:
	g = K
	i = at
	e = as
	A = base.B2i32(0 <= f)
	goto m
ad:
	at = int32(uint32(K)>>15) & 127
	goto ae
n:
	if A != 0 {
		O = t
		P = A
		goto s
	}
	L = f + i
	if 0 <= L {
		b = t
		d = L
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0 - i
	bn = *(*int32)(unsafe.Add(a, _consts[27]))
	B = bn
	N = L
	goto o
p:
	m.StepsLeft = c - 1
	Fn5036(m, B, 25284477, e)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		n = B
		o = f
		p = g
		q = N
		r = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if 536870911 <= uint32(f) {
		aZ = O
		ai = f
		aj = g
		ak = P
		goto U
	}
	av = f
	goto u
w:
	if b == 0 {
		I = b
		al = f
		am = g
		an = d
		goto c
	}
	if g&2048|b&3 != 0 {
		I = b
		al = f
		am = g
		an = d
		goto c
	}
	x = base.B2i32(g&16415 != 16389)
	goto x
y:
	aw = bt
	goto z
A:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 1) != 0 {
		goto af
	}
ag:
	goto B
af:
	m.StepsLeft = c - 1
	Fn9517(m, b)
	a = m.M
	c = m.StepsLeft
	ax = 1
	bv = m.G1
	if bv == ax {
		n = b
		o = x
		p = g
		q = d
		r = ax
		goto a
	}
	goto ag
C:
	m.StepsLeft = c - 1
	Fn3957(m, b)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		n = b
		o = x
		p = g
		q = d
		r = 2
		goto a
	}
	goto D
E:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k&8192 != 0 {
		goto ah
	}
	if k&16777216 != 0 {
		goto ai
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+16)))
	R = k
	S = bE
d:
	l = R
	C = base.B2i32(d < S)
	goto F
ah:
	if k&31 == 26 {
		goto aj
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Q = bz
ak:
	az = 66584576
	if Q&az != az {
		goto al
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(bA+16))))
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = bC
	aB = bB - 12
am:
	R = aA
	S = int32(uint32(aB) >> 2)
	goto d
aj:
	if k&131072 != 0 {
		goto an
	}
	ay = 1610612736
ao:
	Q = ay
	goto ak
an:
	ay = 1879048193
	goto ao
al:
	aA = k
	aB = int32(uint32(Q)>>17) & 508
	goto am
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(b+12)))
	R = k
	S = bD
	goto d
G:
	if C != 0 {
		E = l
		Y = C
		goto M
	}
	if l&8192 != 0 {
		goto ap
	}
	if l&16777216 != 0 {
		goto aq
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+16)))
	U = bK
e:
	aF = base.I32_div_s(U, int32(2))
	aG = 16
	if aG < aF {
		goto ar
	}
	V = aG
as:
	W = 536870911 - d
	bL = base.I32_div_s(W, int32(2))
	if V < W {
		goto at
	}
	aH = bL
au:
	D = d + aH
	X = W
	goto H
ap:
	if l&31 == 26 {
		goto av
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+8)))
	T = bG
aw:
	aD = 66584576
	if T&aD != aD {
		goto ax
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bH+16))))
	aE = bI - 12
ay:
	U = int32(uint32(aE) >> 2)
	goto e
av:
	if l&131072 != 0 {
		goto az
	}
	aC = 1610612736
aA:
	T = aC
	goto aw
az:
	aC = 1879048193
	goto aA
ax:
	aE = int32(uint32(T)>>17) & 508
	goto ay
aq:
	bJ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	U = bJ
	goto e
ar:
	V = aF
	goto as
at:
	aH = V
	goto au
I:
	m.StepsLeft = c - 1
	Fn3982(m, b, D)
	a = m.M
	c = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		n = b
		o = D
		p = X
		q = d
		r = 3
		goto a
	}
	goto J
K:
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = bP
	goto L
N:
	if i < d {
		goto aB
	}
	z = E
	aW = Y
aC:
	if d < i {
		ad = z
		goto f
	}
	if z&8192 != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d + 1
	ad = z
f:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = b
	if ad&8192 != 0 {
		goto aE
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aY = bT
aF:
	*(*int32)(unsafe.Add(a, uint32(aY+d<<2))) = u
	F = base.B2i32(u == 0)
	ae = aW
	goto O
aB:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = b
	aJ = d - i
	y = aJ + 1
	if E&8192 != 0 {
		goto aG
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aK = bR
aH:
	if y == 0 {
		ac = y
		goto g
	}
	aL = i<<2 + aK
	aM = y & 7
	if aM != 0 {
		goto aI
	}
	aT = aL
	aa = y
aJ:
	if uint32(aJ) < 7 {
		ac = aa
		goto g
	}
	v = aT
	aU = aa
aK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	J = 8589934594
	*(*int64)(unsafe.Add(a, uint32(v))) = J
	*(*int64)(unsafe.Add(a, uint32(v+24))) = J
	*(*int64)(unsafe.Add(a, uint32(v+16))) = J
	aV = 8
	*(*int64)(unsafe.Add(a, uint32(v+aV))) = J
	ab = aU - aV
	if ab != 0 {
		v = v + 32
		aU = ab
		goto aK
	}
	ac = ab
g:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 28
	bS = *(*int32)(unsafe.Add(a, uint32(b)))
	z = bS
	aW = ac
	goto aC
aG:
	aK = b + 12
	goto aH
aI:
	Z = aL
	aN = y
	aO = aM
aL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 2
	aP = Z + 4
	aQ = 1
	aR = aN - aQ
	aS = aO - aQ
	if aS != 0 {
		Z = aP
		aN = aR
		aO = aS
		goto aL
	}
	aT = aP
	aa = aR
	goto aJ
aD:
	aX = d<<15 + 32768 | z&-4161537
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	ad = aX
	goto f
aE:
	aY = b + 12
	goto aF
P:
	if F != 0 {
		ah = F
		goto b
	}
	af = u & 3
	if af != 0 {
		ah = af
		goto b
	}
	ag = af
	goto Q
R:
	m.StepsLeft = c - 1
	Fn5606(m, b, u)
	a = m.M
	c = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		n = b
		o = ag
		p = ae
		q = d
		r = 4
		goto a
	}
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 28
	m.G0 = e + 32
	m.StepsLeft = c
	return
V:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	bZ = *(*int32)(unsafe.Add(a, _consts[27]))
	G = bZ
	H = e + 16
	goto W
X:
	m.StepsLeft = c - 1
	Fn5036(m, G, 25252479, H)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		n = G
		o = H
		p = aj
		q = ak
		r = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = c - 1
	Fn5180(m, I)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		n = I
		o = al
		p = am
		q = an
		r = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, df, dg, dh, di, dj, n, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, dv, c, E, as, p, q, bk, bl, bm, bn, bo, bp, bq, dw int32
	var dx, dy, dz, dA, dB, dC, e, dD, br, bs, bt, k, bu, S, at, F int32
	var bv, bw, l, T, dE, au, dF, bx, U, G, dG, V, dH, by, av, dI int32
	var bz, dJ, dK, bA, dL, dM, bB, aw, W, dN, dO, bC, bD, X, d, dP int32
	var bE, dQ, H, dR, dS, dT, bF, dU, bG, dV, bH, bI, Y, dW, dX, dY int32
	var dZ, d0, d1, bJ, d2, d3, ax, Z, d4, d5, d6, d7, d8, d9, ea, ay int32
	var eb, bK, ec, ed, az, ee, ef, bL, eg, bM, bN, eh, ei, ej, ek, el int32
	var em, bO, en, eo, ep, eq, er, bP, es, bQ, aA, et, bR, eu, ev, ew int32
	var ex, ey, aa, ez, eA, eB, eC, ab, aB, aC, bS, eD, eE, eF, eG, eH int32
	var eI, eJ, bT, eK, eL, aD, eM, bU, aE, eN, eO, bV, eP, eQ, eR, eS int32
	var eT, eU, eV, ac, eW, eX, eY, bW, eZ, aF, e0, ad, e1, bX, e2, e3 int32
	var e4, e5, e6, e7, e8, v, e9, fa, fb, fc, fd, fe, ff, bY, fg, bZ int32
	var fh, fi, fj, b0, fk, fl, b1, b2, fm, fn, fo, fp, fq, fr, b3, fs int32
	var ft, fu, fv, fw, b4, fx, I, fy, b5, aG, fz, b6, fA, fB, fC, fD int32
	var fE, fF, fG, w, fH, fI, fJ, fK, fL, fM, fN, b7, fO, b8, fP, fQ int32
	var fR, b9, fS, fT, ca, cb, fU, fV, fW, fX, fY, fZ, cc, f0, f1, f2 int32
	var f3, f4, cd, f5, P, f6, ce, cf, x, J, f7, f8, f9, cg, ga, ch int32
	var ci, ae, gb, gc, gd, ge, gf, gg, cj, gh, gi, aH, af, gj, gk, gl int32
	var gm, gn, gp, gq, aI, gr, ck, gs, gt, aJ, gu, gv, cl, gw, cm, cn int32
	var gx, gy, gz, gA, gB, gC, co, gD, gE, gF, gG, gH, cp, K, cq, gI int32
	var cr, cs, ct, cu, aK, ag, aL, gJ, aM, gK, gL, gM, gN, gO, L, gP int32
	var gQ, gR, gS, gT, gU, ah, ai, aN, aj, aO, cv, gV, Q, gW, gX, gY int32
	var gZ, g0, g1, g2, aP, g3, cw, aQ, g4, g5, r, g6, g7, cx, R, g8 int32
	var aR, aS, cy, g9, aT, cz, ha, cA, hb, hc, cB, cC, cD, cE, hd, he int32
	var hf, hg, hh, hi, N, hj, hk, hl, cF, hm, cG, s, y, cH, hn, ak int32
	var ho, cI, al, hp, cJ, hq, hr, hs, ht, hu, am, hv, hw, hx, hy, an int32
	var aU, aV, cK, hz, hA, hB, hC, hD, hE, hF, cL, hG, hH, aW, hI, cM int32
	var aX, hJ, hK, cN, hL, hM, hN, hO, hP, hQ, hR, ao, hS, hT, hU, cO int32
	var hV, aY, hW, ap, O, hX, aZ, hY, hZ, h0, h1, h2, a0, h3, h4, h5 int32
	var t, cP, a1, h6, h7, h8, h9, ia, ib, ic, a2, id, ie, cQ, cR, ig int32
	var a3, a4, ih, cS, a5, ii, ij, z, ik, a6, il, im, in, io, cT, ip int32
	var cU, cV, iq, cW, cX, cY, ir, is, it, iu, iv, iw, a7, ix, iy, iz int32
	var a8, iA, A, iB, iC, iD, cZ, iE, c0, c1, a9, iF, iG, iH, iI, iJ int32
	var iK, c2, iL, iM, ba, aq, iN, iO, iP, iQ, iR, iS, iT, bb, iU, c3 int32
	var iV, iW, bc, iX, iY, c4, iZ, c5, c6, i0, i1, i2, i3, i4, i5, c7 int32
	var i6, i7, i8, i9, bd, be, bf, ja, B, C, D, jb, c8, c9, da, jc int32
	var bg, bh, bi, jd, je, ar, jf, jg, jh, db, dc, dd, de, ji, jj, bj int32
	var jk, jl, jm, f, g, h, i, j, jn, jo, jp, jq, jr, js, o, jt int32
	var ju, jv int32
	_, _, _ = ef, gv, iY
	u = 0
	df = m.G1
	if df == 2 {
		goto z
	}
	c = l0
	E = l1
	as = l2
	p = l3
	q = l4
	bk = u
	bl = u
	bm = u
	bn = u
	bo = u
	bp = u
	bq = u
A:
	dw = m.G1
	if dw == 2 {
		goto B
	}
	e = u
C:
	dD = m.G1
	if dD == 0 {
		goto D
	}
	bt = bk
	k = bm
	bu = bo
	S = bp
	at = bq
E:
	F = as
	bv = bt
	bw = bl
	l = bn
	T = bu
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = m.G1
	if dE == 0 {
		goto G
	}
	U = bv
	G = bw
H:
	dG = m.G1
	if dG == 0 {
		goto I
	}
	V = U
J:
	dH = m.G1
	if dH == 0 {
		goto K
	}
	av = V
L:
	dI = m.G1
	bz = 0
	if base.B2i32(dI == bz)|base.B2i32(e == bz) != 0 {
		goto M
	}
	bA = av
N:
	dL = m.G1
	if dL == 0 {
		goto O
	}
	bB = G
P:
	aw = bA
	W = bB
e:
	dN = m.G1
	if dN == 0 {
		goto Q
	}
	X = aw
	d = W
R:
	dP = m.G1
	if dP == 0 {
		goto S
	}
	H = X
T:
	dR = m.G1
	if dR == 0 {
		goto U
	}
V:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(e == 1) != 0 {
		goto W
	}
	bG = H
X:
	dV = m.G1
	if dV == 0 {
		goto Y
	}
	Y = bG
Z:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(e == 2) != 0 {
		goto aa
	}
ab:
	er = m.G1
	if er == 0 {
		bd = Y
		be = d
		bf = l
		goto f
	}
	bP = Y
ac:
	es = m.G1
	if es == 0 {
		goto ad
	}
	aA = bP
ae:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 3) != 0 {
		goto af
	}
	aF = aA
ag:
	e0 = m.G1
	if e0 == 0 {
		B = aF
		C = d
		D = l
		goto b
	}
	ad = aF
g:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(e == 4) != 0 {
		goto ah
	}
	I = ad
ai:
	fy = m.G1
	if fy == 0 {
		goto aj
	}
	aG = I
ak:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(e == 5) != 0 {
		goto al
	}
	P = aG
am:
	f6 = m.G1
	if f6 == 0 {
		goto an
	}
	cf = l
ao:
	x = P
	J = cf
ap:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(e == 6) != 0 {
		goto aq
	}
	cg = d
ar:
	ga = m.G1
	if ga == 0 {
		goto as
	}
	ae = cg
at:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(e == 7) != 0 {
		goto au
	}
av:
	gH = m.G1
	if gH == 0 {
		bd = x
		be = ae
		bf = J
		goto f
	}
	cp = x
	K = ae
	cq = J
aw:
	gI = m.G1
	if gI == 0 {
		goto ax
	}
	ct = cp
	cu = cq
ay:
	aK = ct
	ag = K
	aL = cu
az:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(e == 8) != 0 {
		goto aA
	}
	cG = aK
aB:
	s = cG
	y = ag
	cH = aL
aC:
	hn = m.G1
	if hn != 0 {
		goto aD
	}
	ak = base.B2i32(s == 2)
aE:
	ho = m.G1
	if ho == 0 {
		goto aF
	}
	al = ak
aG:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(e == 9) != 0 {
		goto aH
	}
	aY = s
aI:
	hW = m.G1
	if hW == 0 {
		B = aY
		C = y
		D = al
		goto b
	}
	ap = aY
	O = al
aJ:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(e == 10) != 0 {
		goto aK
	}
	A = y
aL:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(e == 11) != 0 {
		goto aM
	}
	cZ = ap
aN:
	iE = m.G1
	if iE == 0 {
		goto aO
	}
	a9 = cZ
aP:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(e == 12) != 0 {
		goto aQ
	}
aR:
	bd = a9
	be = A
	bf = O
f:
	ja = m.G1
	if ja == 0 {
		goto aS
	}
aT:
	B = bd
	C = be
	D = bf
b:
	jb = m.G1
	if jb == 0 {
		goto aU
	}
	c8 = B
	c9 = C
	da = D
aV:
	jc = m.G1
	if jc == 0 {
		goto aW
	}
	bg = c8
	bh = c9
	bi = da
aX:
	jd = m.G1
	if jd == 0 {
		goto aY
	}
	ar = c
aZ:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(e == 13) != 0 {
		goto a0
	}
a1:
	jh = m.G1
	if jh == 0 {
		goto a2
	}
	db = ar
	dc = bg
	dd = bh
	de = bi
a3:
	ji = m.G1
	if ji == 0 {
		goto a4
	}
	bj = db
a5:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(e == 14) != 0 {
		goto a6
	}
a7:
	jm = m.G1
	if jm == 0 {
		goto a8
	}
	m.StepsLeft = b
	return
z:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 48
	dj = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	dl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(n)+16))
	do = *(*int32)(unsafe.Add(a, uint32(n)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(n)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(n)+28))
	dr = *(*int32)(unsafe.Add(a, uint32(n)+32))
	ds = *(*int32)(unsafe.Add(a, uint32(n)+36))
	dt = *(*int32)(unsafe.Add(a, uint32(n)+40))
	du = *(*int32)(unsafe.Add(a, uint32(n)+44))
	dv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = dk
	E = dv
	as = dl
	p = dm
	q = dn
	bk = do
	bl = dp
	bm = dq
	bn = dr
	bo = ds
	bp = dt
	bq = du
	goto A
a:
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = j
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 4
	js = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = at
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 48
	m.StepsLeft = b
	return
B:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	e = dC
	goto C
D:
	br = m.G0
	bs = br - 16
	m.G0 = bs
	bt = br
	k = bs
	bu = as << 2
	S = c + 12
	at = c + 20
	goto E
G:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au&8192 != 0 {
		goto a9
	}
	dF = *(*int32)(unsafe.Add(a, uint32(S)))
	bx = dF
ba:
	U = base.B2i32(bx <= F)
	G = au
	goto H
a9:
	bx = int32(uint32(au)>>15) & 127
	goto ba
I:
	if U != 0 {
		c8 = U
		c9 = G
		da = l
		goto aV
	}
	V = base.B2i32(E == 2)
	goto J
K:
	if V != 0 {
		aw = V
		W = G
		goto e
	}
	by = base.B2i32(F <= 0)
	if F <= 0 {
		aw = by
		W = G
		goto e
	}
	av = by
	goto L
M:
	m.StepsLeft = b - 1
	dJ = Fn9607(m, p, E)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		f = c
		g = av
		h = G
		i = l
		j = 0
		goto a
	}
	bA = dJ
	goto N
O:
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = dM
	goto P
Q:
	if W&8192 != 0 {
		goto bb
	}
	dO = *(*int32)(unsafe.Add(a, uint32(at)))
	bC = dO
bc:
	bD = *(*int32)(unsafe.Add(a, uint32(bC+T)))
	X = base.B2i32(bD == 0)
	d = bD
	goto R
bb:
	bC = S
	goto bc
S:
	if X != 0 {
		ad = X
		goto g
	}
	bE = d & 3
	if bE != 0 {
		ad = bE
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d)))
	H = dQ&31 - 5
	goto T
U:
	switch H {
	case 0:
	default:
		aG = H
		goto ak
	case 2:
		bP = H
		goto ac
	}
	goto V
W:
	m.StepsLeft = b - 1
	dT = Fn9607(m, p, d)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dU = m.G1
	if dU == bF {
		f = c
		g = H
		h = d
		i = l
		j = bF
		goto a
	}
	bG = dT
	goto X
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	bI = base.B2i32(bH == 0)
	if bH == 0 {
		B = bI
		C = d
		D = l
		goto b
	}
	Y = bI
	goto Z
aa:
	dX = m.G1
	if dX == 2 {
		goto bd
	}
	ax = p
	Z = d
be:
	d4 = m.G1
	if d4 == 2 {
		goto bf
	}
	ay = 0
bg:
	eb = m.G1
	bK = 0
	if base.B2i32(eb == bK)|base.B2i32(ay == bK) != 0 {
		goto bh
	}
	az = Z
bi:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(ay == 1) != 0 {
		goto bj
	}
h:
	eq = m.G1
	if eq == 1 {
		f = c
		g = Y
		h = d
		i = l
		j = 2
		goto a
	}
	goto ab
bd:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 8
	d1 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ax = d2
	Z = d3
	goto be
i:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bN
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ax
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = bM
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 8
	goto h
bf:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	ay = ea
	goto bg
bh:
	m.StepsLeft = b - 1
	ec = Fn4561(m, Z)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		bM = Z
		bN = 0
		goto i
	}
	az = ec
	goto bi
bj:
	m.StepsLeft = b - 1
	ef = Fn4593(m, ax, az)
	a = m.M
	b = m.StepsLeft
	bL = 1
	eg = m.G1
	if eg == bL {
		bM = az
		bN = bL
		goto i
	}
	goto h
ad:
	bQ = base.B2i32(c == d)
	if c == d {
		bg = bQ
		bh = d
		bi = l
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	aA = bQ
	goto ae
af:
	bR = 0
	eu = m.G1
	if eu == 2 {
		goto bk
	}
	ab = 1909
	aB = d
	aC = k
	bS = bR
bl:
	eD = m.G1
	if eD == 2 {
		goto bm
	}
	bT = bR
bn:
	eK = m.G1
	if eK == 0 {
		goto bo
	}
	aD = bS
bp:
	eM = m.G1
	bU = 0
	if base.B2i32(eM == bU)|base.B2i32(bT == bU) != 0 {
		goto bq
	}
	bV = ab
br:
	eP = m.G1
	if eP == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eZ = m.G1
	if eZ == 1 {
		f = c
		g = aA
		h = d
		i = l
		j = 3
		goto a
	}
	aF = bW
	goto ag
bk:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 16
	ey = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(aa)))
	eA = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = ez
	aB = eA
	aC = eB
	bS = eC
	goto bl
bt:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = aE
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aD
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 16
	bW = 0
	goto j
bm:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bT = eJ
	goto bn
bo:
	m.StepsLeft = b - 1
	eL = Fn5257(m)
	a = m.M
	b = m.StepsLeft
	aD = eL
	goto bp
bq:
	aE = 0
	m.StepsLeft = b - 1
	eN = Fn10206(m, ab, aB, aE, aC, aE, aD)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bt
	}
	bV = eN
	goto br
bs:
	bW = bV
	goto j
ah:
	bX = 0
	e2 = m.G1
	if e2 == 2 {
		goto bu
	}
	v = d
bv:
	e9 = m.G1
	if e9 == 2 {
		goto bw
	}
	bY = bX
bx:
	fg = m.G1
	if fg != 0 {
		goto by
	}
	bZ = base.B2i32(v == 0)
bz:
	fh = m.G1
	if fh == 0 {
		goto bA
	}
bB:
	fj = m.G1
	b0 = 0
	if base.B2i32(fj == b0)|base.B2i32(bY == b0) != 0 {
		goto bC
	}
	b1 = v
bD:
	b2 = b1
bE:
	fm = m.G1
	if fm == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fx = m.G1
	if fx == 1 {
		f = c
		g = ad
		h = d
		i = l
		j = 4
		goto a
	}
	I = b4
	goto ai
bu:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	v = e8
	goto bv
bG:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	b3 = 4
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + b3
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = v
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + b3
	b4 = 0
	goto k
bw:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	bY = ff
	goto bx
by:
	bZ = bX
	goto bz
bA:
	if bZ != 0 {
		goto l
	}
	if v&3 != 0 {
		goto l
	}
	fi = *(*int32)(unsafe.Add(a, uint32(v)))
	if fi&31 == 5 {
		b2 = v
		goto bE
	}
l:
	goto bB
bC:
	m.StepsLeft = b - 1
	fk = Fn7625(m, v, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto bG
	}
	b1 = fk
	goto bD
bF:
	b4 = b2
	goto k
aj:
	b5 = base.B2i32(I != 2)
	if I != 2 {
		x = I
		J = b5
		goto ap
	}
	aK = I
	ag = d
	aL = b5
	goto az
al:
	b6 = 0
	fA = m.G1
	if fA == 2 {
		goto bH
	}
	w = d
bI:
	fH = m.G1
	if fH == 2 {
		goto bJ
	}
	b7 = b6
bK:
	fO = m.G1
	if fO != 0 {
		goto bL
	}
	b8 = base.B2i32(w == 0)
bM:
	fP = m.G1
	if fP == 0 {
		goto bN
	}
bO:
	fR = m.G1
	b9 = 0
	if base.B2i32(fR == b9)|base.B2i32(b7 == b9) != 0 {
		goto bP
	}
	ca = w
bQ:
	cb = ca
bR:
	fU = m.G1
	if fU == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f5 = m.G1
	if f5 == 1 {
		f = c
		g = aG
		h = d
		i = l
		j = 5
		goto a
	}
	P = cd
	goto am
bH:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	w = fG
	goto bI
bT:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	cc = 4
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + cc
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = w
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + cc
	cd = 0
	goto m
bJ:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	b7 = fN
	goto bK
bL:
	b8 = b6
	goto bM
bN:
	if b8 != 0 {
		goto n
	}
	if w&3 != 0 {
		goto n
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if fQ&31 == 5 {
		cb = w
		goto bR
	}
n:
	goto bO
bP:
	m.StepsLeft = b - 1
	fS = Fn7625(m, w, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto bT
	}
	ca = fS
	goto bQ
bS:
	cd = cb
	goto m
an:
	ce = base.B2i32(P == 2)
	if P == 2 {
		cp = P
		K = d
		cq = ce
		goto aw
	}
	cf = ce
	goto ao
aq:
	m.StepsLeft = b - 1
	f8 = Fn9607(m, p, x)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		f = c
		g = x
		h = d
		i = J
		j = 6
		goto a
	}
	cg = f8
	goto ar
as:
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	ci = base.B2i32(ch == 0)
	if ch == 0 {
		B = x
		C = ci
		D = J
		goto b
	}
	ae = ci
	goto at
au:
	gc = m.G1
	if gc == 2 {
		goto bU
	}
	aH = p
	af = x
bV:
	gj = m.G1
	if gj == 2 {
		goto bW
	}
	aI = 0
bX:
	gr = m.G1
	ck = 0
	if base.B2i32(gr == ck)|base.B2i32(aI == ck) != 0 {
		goto bY
	}
	aJ = af
bZ:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(aI == 1) != 0 {
		goto b0
	}
o:
	gG = m.G1
	if gG == 1 {
		f = c
		g = x
		h = ae
		i = J
		j = 7
		goto a
	}
	goto av
bU:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 8
	gg = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(cj)))
	gi = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	aH = gh
	af = gi
	goto bV
p:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = cn
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aH
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cm
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 8
	goto o
bW:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	aI = gq
	goto bX
bY:
	m.StepsLeft = b - 1
	gs = Fn4561(m, af)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		cm = af
		cn = 0
		goto p
	}
	aJ = gs
	goto bZ
b0:
	m.StepsLeft = b - 1
	gv = Fn4593(m, aH, aJ)
	a = m.M
	b = m.StepsLeft
	cl = 1
	gw = m.G1
	if gw == cl {
		cm = aJ
		cn = cl
		goto p
	}
	goto o
ax:
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	cs = base.B2i32(cr&31 == 7)
	if cr&31 == 7 {
		s = K
		y = K
		cH = cs
		goto aC
	}
	ct = K
	cu = cs
	goto ay
aA:
	aM = 0
	gK = m.G1
	if gK == 2 {
		goto b1
	}
	ah = ag
	ai = 7
	aN = 25170098
	aj = 3361
	aO = aM
	cv = aM
b2:
	gV = m.G1
	if gV != 0 {
		goto b3
	}
	Q = 2
b4:
	gW = m.G1
	if gW == 2 {
		goto b5
	}
	aP = aM
b6:
	g3 = m.G1
	cw = 0
	if base.B2i32(g3 == cw)|base.B2i32(aP == cw) != 0 {
		goto b7
	}
	r = aO
b8:
	g6 = m.G1
	if g6 == 0 {
		goto b9
	}
	aT = ai
	cz = Q
ca:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(aP == 1) != 0 {
		goto cb
	}
cc:
	hc = m.G1
	if hc == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hm = m.G1
	if hm == 1 {
		f = c
		g = aK
		h = ag
		i = aL
		j = 8
		goto a
	}
	cG = cF
	goto aB
r:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = cE
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ah
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = cD
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = cC
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 24
	cF = 0
	goto q
b1:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 24
	gO = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(L)))
	gQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(L)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(L)+16))
	gU = *(*int32)(unsafe.Add(a, uint32(L)+20))
	ah = gP
	ai = gQ
	aN = gR
	aj = gS
	aO = gT
	cv = gU
	goto b2
b3:
	Q = cv
	goto b4
b5:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	aP = g2
	goto b6
b7:
	aQ = 0
	m.StepsLeft = b - 1
	g4 = Fn11014(m, ah, aj, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		cB = ai
		cC = Q
		cD = aO
		cE = aQ
		goto r
	}
	r = g4
	goto b8
b9:
	switch r - 2 {
	case 0, 8:
		cy = Q
		goto ce
	default:
	}
	if r == 0 {
		goto s
	}
	if r&3 != 0 {
		goto s
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(r)))
	aR = Q
	aS = g7 & 31
t:
	if aS != ai {
		goto cf
	}
	cy = r
ce:
	cF = cy
	goto q
cf:
	m.StepsLeft = b - 1
	g9 = Fn9956(m, aj)
	a = m.M
	b = m.StepsLeft
	aT = g9
	cz = aR
	goto ca
s:
	cx = 1
	R = base.I32_rotl(r, int32(31))
	if base.B2i32(uint32(R) <= 5)&(int32(base.Ui32(int32(43))>>(uint(R)%32))&cx) == 0 {
		aR = R
		aS = r&cx | 20
		goto t
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[28])))
	aR = R
	aS = g8
	goto t
cb:
	m.StepsLeft = b - 1
	Fn5102(m, ah, aN, aT, r)
	a = m.M
	b = m.StepsLeft
	cA = 1
	hb = m.G1
	if hb == cA {
		cB = aT
		cC = cz
		cD = r
		cE = cA
		goto r
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	ak = cH
	goto aE
aF:
	if ak != 0 {
		ap = s
		O = ak
		goto aJ
	}
	cI = base.B2i32(c == s)
	if c == s {
		db = c
		dc = s
		dd = y
		de = cI
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	al = cI
	goto aG
aH:
	cJ = 0
	hq = m.G1
	if hq == 2 {
		goto cg
	}
	an = 1909
	aU = y
	aV = k
	cK = cJ
ch:
	hz = m.G1
	if hz == 2 {
		goto ci
	}
	cL = cJ
cj:
	hG = m.G1
	if hG == 0 {
		goto ck
	}
	aW = cK
cl:
	hI = m.G1
	cM = 0
	if base.B2i32(hI == cM)|base.B2i32(cL == cM) != 0 {
		goto cm
	}
	cN = an
cn:
	hL = m.G1
	if hL == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hV = m.G1
	if hV == 1 {
		f = c
		g = s
		h = y
		i = al
		j = 9
		goto a
	}
	aY = cO
	goto aI
cg:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 16
	hu = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(am)))
	hw = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(am)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = hv
	aU = hw
	aV = hx
	cK = hy
	goto ch
cp:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = aX
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aW
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 16
	cO = 0
	goto u
ci:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	cL = hF
	goto cj
ck:
	m.StepsLeft = b - 1
	hH = Fn5257(m)
	a = m.M
	b = m.StepsLeft
	aW = hH
	goto cl
cm:
	aX = 0
	m.StepsLeft = b - 1
	hJ = Fn10206(m, an, aU, aX, aV, aX, aW)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		goto cp
	}
	cN = hJ
	goto cn
co:
	cO = cN
	goto u
aK:
	aZ = 0
	hY = m.G1
	if hY == 2 {
		goto cq
	}
	t = y
	cP = aZ
	a1 = aZ
cr:
	h6 = m.G1
	if h6 == 2 {
		goto cs
	}
	a2 = aZ
ct:
	id = m.G1
	if id == 0 {
		goto cu
	}
	a4 = cP
cv:
	ih = m.G1
	cS = 0
	if base.B2i32(ih == cS)|base.B2i32(a2 == cS) != 0 {
		goto cw
	}
	z = a4
cx:
	ik = m.G1
	if ik != 0 {
		goto cy
	}
	a6 = base.B2i32(z == 0)
cz:
	il = m.G1
	if il == 0 {
		goto cA
	}
cB:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(a2 == 1) != 0 {
		goto cC
	}
	cU = z
cD:
	cV = cU
cE:
	iq = m.G1
	if iq == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	iA = m.G1
	if iA == 1 {
		f = c
		g = ap
		h = y
		i = O
		j = 10
		goto a
	}
	A = a8
	goto aL
cq:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 12
	h2 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	h4 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	t = h3
	cP = h5
	a1 = h4
	goto cr
v:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = cY
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 4
	iw = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = t
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = cX
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 12
	a8 = 0
	goto c
cs:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	a2 = ic
	goto ct
cu:
	ie = base.B2i32(t == 0)
	if t == 0 {
		a3 = ie
		goto d
	}
	cQ = t & 3
	if cQ != 0 {
		a3 = cQ
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	ig = base.B2i32(cR&31 != 5)
	if cR&31 != 5 {
		a3 = ig
		goto d
	}
	a8 = t
	goto c
d:
	a4 = a3
	goto cv
cw:
	a5 = 0
	m.StepsLeft = b - 1
	ii = Fn10834(m, t, 3473, a5, a5)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		cW = a4
		cX = a1
		cY = a5
		goto v
	}
	z = ii
	goto cx
cy:
	a6 = a1
	goto cz
cA:
	if a6 != 0 {
		goto w
	}
	if z&3 != 0 {
		goto w
	}
	im = *(*int32)(unsafe.Add(a, uint32(z)))
	if im&31 == 5 {
		cV = z
		goto cE
	}
w:
	goto cB
cC:
	m.StepsLeft = b - 1
	io = Fn7595(m, t)
	a = m.M
	b = m.StepsLeft
	cT = 1
	ip = m.G1
	if ip == cT {
		cW = z
		cX = a6
		cY = cT
		goto v
	}
	cU = io
	goto cD
cF:
	a8 = cV
	goto c
aM:
	m.StepsLeft = b - 1
	iC = Fn9607(m, p, A)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		f = c
		g = ap
		h = A
		i = O
		j = 11
		goto a
	}
	cZ = iC
	goto aN
aO:
	c0 = *(*int32)(unsafe.Add(a, uint32(q)))
	c1 = base.B2i32(c0 == 0)
	if c0 == 0 {
		B = c1
		C = A
		D = O
		goto b
	}
	a9 = c1
	goto aP
aQ:
	iG = m.G1
	if iG == 2 {
		goto cG
	}
	ba = p
	aq = A
cH:
	iN = m.G1
	if iN == 2 {
		goto cI
	}
	bb = 0
cJ:
	iU = m.G1
	c3 = 0
	if base.B2i32(iU == c3)|base.B2i32(bb == c3) != 0 {
		goto cK
	}
	bc = aq
cL:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(bb == 1) != 0 {
		goto cM
	}
x:
	i9 = m.G1
	if i9 == 1 {
		f = c
		g = a9
		h = A
		i = O
		j = 12
		goto a
	}
	goto aR
cG:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 8
	iK = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(iK)))
	iL = *(*int32)(unsafe.Add(a, uint32(c2)))
	iM = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	ba = iL
	aq = iM
	goto cH
y:
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = c6
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 4
	i5 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ba
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = c5
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 8
	goto x
cI:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 4
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	bb = iT
	goto cJ
cK:
	m.StepsLeft = b - 1
	iV = Fn4561(m, aq)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		c5 = aq
		c6 = 0
		goto y
	}
	bc = iV
	goto cL
cM:
	m.StepsLeft = b - 1
	iY = Fn4593(m, ba, bc)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	iZ = m.G1
	if iZ == c4 {
		c5 = bc
		c6 = c4
		goto y
	}
	goto x
aS:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto aT
aU:
	F = F + 1
	bv = B
	bw = C
	l = D
	T = T + 4
	goto F
aW:
	m.G0 = k + 16
	m.StepsLeft = b
	return
aY:
	je = *(*int32)(unsafe.Add(a, _consts[29]))
	ar = je
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn5036(m, ar, 25234248, 0)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		f = ar
		g = bg
		h = bh
		i = bi
		j = 13
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	jj = *(*int32)(unsafe.Add(a, _consts[29]))
	bj = jj
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn5036(m, bj, 25234248, 0)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		f = bj
		g = dc
		h = dd
		i = de
		j = 14
		goto a
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, dA, dB, dC, dD, dE, k, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, c, g, h, bX, bY, aO, aP, bZ, b0, b1, dP, dQ, dR, dS, dT int32
	var dU, dV, i, dW, dX, b2, aQ, dY, b3, ai, aR, O, D, aS, dZ, aT int32
	var b4, d0, b5, aU, b6, d1, b7, b8, aj, aV, ak, P, d2, b9, aW, d3 int32
	var d4, d5, d6, d7, ca, d8, d9, E, cb, ea, eb, ec, ed, ee, ef, eg int32
	var aX, eh, cc, al, cd, ei, am, ej, ce, ek, el, aY, em, Q, cf, en int32
	var eo, aZ, ep, eq, cg, er, ch, es, ci, cj, ck, et, eu, ev, ew, ex int32
	var ey, cl, ez, eA, eB, a0, eC, an, eD, cm, cn, a1, a2, a3, eE, co int32
	var cp, ao, a4, a5, a6, eF, eG, cq, cr, cs, ap, F, e, d, R, eH int32
	var ct, eI, cu, a7, cv, eJ, eK, S, j, eL, eM, a8, cw, eN, cx, eO int32
	var eP, aq, cy, cz, cA, eQ, cB, cC, ar, T, eR, a9, eS, eT, eU, eV int32
	var eW, G, eX, eY, eZ, e0, e1, e2, as, ba, bb, bc, bd, cD, e3, e4 int32
	var e5, e6, e7, e8, e9, cE, fa, fb, be, fc, cF, fd, fe, cG, ff, fg int32
	var fh, fi, fj, fk, fl, H, fm, fn, fo, cH, cI, fp, bf, fq, at, I int32
	var au, fr, cJ, bg, fs, U, ft, fu, fv, fw, fx, V, fy, fz, fA, fB int32
	var fC, W, J, cK, cL, bh, fD, fE, fF, fG, fH, fI, fJ, av, fK, fL int32
	var cM, fM, fN, bi, y, fO, aw, fP, cN, fQ, fR, ax, fS, fT, ay, fU int32
	var fV, cO, fW, bj, fX, fY, fZ, bk, bl, bm, f0, cP, f1, f2, f3, bn int32
	var bo, bp, bq, br, f4, f5, f6, f7, f8, f9, X, ga, gb, gc, gd, bs int32
	var bt, bu, z, ge, cQ, K, B, az, gf, gg, Y, gh, cR, gi, gj, gk int32
	var bv, gl, cS, gm, aA, gn, cT, gp, gq, cU, gr, Z, cV, aB, bw, aa int32
	var gs, gt, gu, gv, cW, ab, gw, cX, gx, aC, aD, gy, aE, aF, gz, cY int32
	var cZ, c0, c1, L, bx, aG, gA, gB, gC, c2, v, A, f, by, c3, gD int32
	var gE, c4, gF, ac, w, gG, c5, gH, gI, gJ, bz, gK, bA, bB, gL, gM int32
	var gN, aH, gO, c6, c7, c8, gP, c9, da, bC, gQ, bD, gR, gS, gT, gU int32
	var gV, bE, gW, gX, gY, ad, db, dc, gZ, g0, g1, g2, g3, g4, g5, dd int32
	var g6, de, g7, aI, aJ, g8, df, bF, g9, ha, C, hb, bG, dg, hc, dh int32
	var di, hd, he, hf, hg, hh, hi, bH, hj, hk, hl, dj, hm, bI, hn, bJ int32
	var ho, aK, hp, bK, dk, aL, dl, dm, dn, do, dp, dq, dr, ds, dt, hq int32
	var du, ae, N, af, ag, ah, hr, bL, bM, aM, bN, bO, bP, bQ, hs, dv int32
	var ht, hu, hv, hw, hx, bR, hy, hz, hA, aN, bS, bT, hB, hC, hD, hE int32
	var hF, hG, hH, bU, hI, dw, hJ, hK, bV, hL, dx, hM, hN, dy, dz, hO int32
	var hP, hQ, hR, hS, hT, bW, hU, hV, hW, hX, hY, l, n, o, p, q int32
	var r, s, t, hZ, h0, h1, h2, h3, h4, u, h5, h6, h7 int32
	_ = f1
	x = 0
	dA = m.G1
	if dA == 2 {
		goto q
	}
	c = l0
	g = l1
	h = l2
	bX = x
	bY = x
	aO = x
	aP = x
	bZ = x
	b0 = x
	b1 = x
r:
	dP = m.G1
	if dP == 2 {
		goto s
	}
	i = x
t:
	dW = m.G1
	if dW == 0 {
		goto u
	}
	ai = bX
	aR = bY
	O = bZ
	D = b0
	aS = b1
v:
	dZ = m.G1
	if dZ == 0 {
		goto w
	}
	aj = ai
	aV = aR
	ak = aO
	P = aP
x:
	d2 = m.G1
	b9 = 0
	if base.B2i32(d2 == b9)|base.B2i32(i == b9) != 0 {
		goto y
	}
	an = aV
z:
	eD = m.G1
	if eD == 0 {
		goto A
	}
	cn = aj
	a1 = an
	a2 = ak
	a3 = P
B:
	eE = m.G1
	if eE == 0 {
		goto C
	}
	ao = cn
	a4 = a1
	a5 = a2
	a6 = a3
e:
	eF = m.G1
	if eF != 0 {
		goto D
	}
	eG = *(*int32)(unsafe.Add(a, uint32(g)))
	cq = eG
	cr = 0
	cs = base.B2i32(ao == 1)
E:
	ap = ao
	F = a4
	e = cq
	d = cr
	R = cs
f:
	eH = m.G1
	if eH == 0 {
		goto F
	}
	S = ap
	j = R
G:
	eL = m.G1
	if eL == 0 {
		goto H
	}
	ar = S
	T = F
I:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
	bf = g
K:
	fq = m.G1
	if fq == 0 {
		ae = c
		N = bf
		af = ar
		ag = T
		ah = j
		goto b
	}
	at = bf
	I = ar
	au = T
L:
	fr = m.G1
	if fr == 0 {
		goto M
	}
	bg = c
N:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(i == 2) != 0 {
		goto O
	}
P:
	bs = bg
	bt = at
	bu = I
	z = au
g:
	ge = m.G1
	if ge == 0 {
		goto Q
	}
	K = bs
	B = bt
	az = bu
R:
	gf = m.G1
	if gf == 0 {
		goto S
	}
	Y = az
T:
	gh = m.G1
	if Y != 0 {
		goto U
	}
	cR = 1
V:
	if cR != 0 {
		goto W
	}
	cS = Y
X:
	gm = m.G1
	if gm != 0 {
		goto Y
	}
	aA = O + 12
Z:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(i == 4) != 0 {
		goto aa
	}
	cU = aA
ab:
	gr = m.G1
	if gr == 0 {
		goto ac
	}
	aB = K
	bw = cU
	aa = z
ad:
	gs = m.G1
	if gs|aB == 0 {
		ab = aa >> 1
		goto ae
	}
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(i == 5) != 0 {
		goto af
	}
	cW = aB
ag:
	ab = cW
ae:
	gw = m.G1
	if gw == 0 {
		goto ah
	}
	cZ = ab
	c0 = bw
	c1 = aa
ai:
	L = cZ
	bx = c0
	aG = c1
h:
	gA = m.G1
	if gA == 0 {
		goto aj
	}
	c2 = B
	v = bx
	A = j
ak:
	f = L
	by = c2
	c3 = aG
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = m.G1
	if gD == 0 {
		goto am
	}
	ac = by
	w = c3
an:
	gG = m.G1
	if ac != 0 {
		goto ao
	}
	c5 = 1
ap:
	if c5 != 0 {
		goto aq
	}
	bB = ac
ar:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(i == 7) != 0 {
		goto as
	}
	aH = bB
at:
	gO = m.G1
	if gO == 0 {
		goto au
	}
	c7 = aH
av:
	c8 = c7
aw:
	gP = m.G1
	if gP == 0 {
		goto ax
	}
	bC = c8
ay:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(i == 8) != 0 {
		goto az
	}
	bI = bC
aA:
	hn = m.G1
	if hn == 0 {
		ae = f
		N = bI
		af = v
		ag = w
		ah = A
		goto b
	}
	bJ = bI
i:
	ho = m.G1
	if ho == 0 {
		goto aB
	}
	dm = f
	dn = bJ
	do = w
aC:
	dp = dm
	dq = dn
	dr = v
	ds = do
	dt = A
aD:
	hq = m.G1
	if hq != 0 {
		goto aE
	}
	du = 2
aF:
	ae = dp
	N = du
	af = dr
	ag = ds
	ah = dt
b:
	hr = m.G1
	if hr == 0 {
		goto aG
	}
	bL = ae
	bM = N
	aM = af
	bN = ag
	bO = ah
	bP = e
	bQ = d
j:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(i == 9) != 0 {
		goto aH
	}
aI:
	hY = m.G1
	if hY == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 40
	dE = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	dG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(k)+28))
	dM = *(*int32)(unsafe.Add(a, uint32(k)+32))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+36))
	dO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = dF
	g = dO
	h = dG
	bX = dH
	bY = dI
	aO = dJ
	aP = dK
	bZ = dL
	b0 = dM
	b1 = dN
	goto r
a:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = t
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = aS
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 40
	m.StepsLeft = b
	return 0
s:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	i = dV
	goto t
u:
	dX = m.G0
	b2 = dX - 16
	m.G0 = b2
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aQ&8192 != 0 {
		goto aK
	}
	dY = *(*int32)(unsafe.Add(a, uint32(h+12)))
	b3 = dY
aL:
	ai = base.B2i32(c <= 0)
	aR = aQ
	O = b2
	D = 1
	aS = b3
	goto v
aK:
	b3 = int32(uint32(aQ)>>15) & 127
	goto aL
w:
	if ai != 0 {
		cn = ai
		a1 = aR
		a2 = aO
		a3 = aP
		goto B
	}
	aT = 2
	b4 = *(*int32)(unsafe.Add(a, uint32(c<<(uint(aT)%32)+g-4)))
	d0 = m.G0
	b5 = 16
	aU = d0 - b5
	m.G0 = aU
	m.StepsLeft = b - 1
	b6 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = b6
	d1 = *(*int32)(unsafe.Add(a, uint32(b6+8)))
	m.StepsLeft = b - 1
	b7 = Fn10780(m, d1)
	a = m.M
	b = m.StepsLeft
	m.G0 = aU + b5
	b8 = base.B2i32(b7 == 0)
	if b7 == 0 {
		ao = c
		a4 = aT
		a5 = b8
		a6 = b4
		goto e
	}
	aj = c
	aV = aT
	ak = b8
	P = b4
	goto x
y:
	aW = 0
	d3 = m.G1
	if d3 == 2 {
		goto aM
	}
	E = P
	cb = aW
aN:
	ea = m.G1
	if ea == 2 {
		goto aO
	}
	aX = aW
aP:
	eh = m.G1
	if eh == 0 {
		goto aQ
	}
	al = cb
	cd = aW
aR:
	ei = m.G1
	if ei == 0 {
		goto aS
	}
	am = al
aT:
	ej = m.G1
	ce = 0
	if base.B2i32(ej == ce)|base.B2i32(aX == ce) != 0 {
		goto aU
	}
	aY = E
aV:
	em = m.G1
	if em == 0 {
		goto aW
	}
	Q = aY
	cf = am
aX:
	en = m.G1
	if en == 0 {
		goto aY
	}
	aZ = cf
aZ:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(aX == 1) != 0 {
		goto a0
	}
	ch = Q
a1:
	es = m.G1
	if es == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eC = m.G1
	if eC == 1 {
		l = c
		n = g
		o = aj
		p = aV
		q = ak
		r = P
		s = D
		t = 0
		goto a
	}
	an = a0
	goto z
aM:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 8
	d7 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(ca)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	E = d8
	cb = d9
	goto aN
k:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ck
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ci
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = cj
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 8
	a0 = 0
	goto c
aO:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	aX = eg
	goto aP
aQ:
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	al = cc
	cd = cc & 32768
	goto aR
aS:
	if cd != 0 {
		Q = E
		cf = al
		goto aX
	}
	am = int32(uint32(al)>>16) & 15
	goto aT
aU:
	m.StepsLeft = b - 1
	ek = Fn5956(m, E, am)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		ci = E
		cj = am
		ck = 0
		goto k
	}
	aY = ek
	goto aV
aW:
	a0 = aY
	goto c
aY:
	eo = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	aZ = eo
	goto aZ
a0:
	m.StepsLeft = b - 1
	eq = Fn5956(m, Q, aZ)
	a = m.M
	b = m.StepsLeft
	cg = 1
	er = m.G1
	if er == cg {
		ci = Q
		cj = aZ
		ck = cg
		goto k
	}
	ch = eq
	goto a1
a2:
	a0 = ch
	goto c
A:
	cm = aj - 1
	if cm != 0 {
		ao = cm
		a4 = an
		a5 = ak
		a6 = P
		goto e
	}
	ap = 0
	F = an
	e = 2
	d = D
	R = 1
	goto f
C:
	co = 0
	if !(c < co) {
		cp = 2
		ap = co
		F = cp
		e = cp
		d = D
		R = 1
		goto f
	}
	bL = c
	bM = g
	aM = c
	bN = a1
	bO = a2
	bP = a3
	bQ = D
	goto j
D:
	cq = a6
	cr = D
	cs = a5
	goto E
F:
	if R == 0 {
		bL = c
		bM = g
		aM = ap
		bN = F
		bO = R
		bP = e
		bQ = d
		goto j
	}
	ct = 0
	eI = m.G0
	cu = 16
	a7 = eI - cu
	m.G0 = a7
	m.StepsLeft = b - 1
	cv = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = cv
	eJ = *(*int32)(unsafe.Add(a, uint32(cv+8)))
	m.StepsLeft = b - 1
	eK = Fn10781(m, eJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = a7 + cu
	S = base.B2i32(eK != ct)
	j = base.B2i32(d == ct)
	goto G
H:
	if j != 0 {
		at = g
		I = S
		au = F
		goto L
	}
	if S != 0 {
		bs = c
		bt = g
		bu = S
		z = F
		goto g
	}
	eM = m.G0
	a8 = eM - 16
	m.G0 = a8
	m.StepsLeft = b - 1
	cw = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = cw
	eN = *(*int32)(unsafe.Add(a, uint32(cw+8)))
	m.StepsLeft = b - 1
	cx = Fn10805(m, eN)
	a = m.M
	b = m.StepsLeft
	if cx != 0 {
		goto a3
	}
	aq = 0
a4:
	m.G0 = a8 + 16
	cy = 0
	cz = base.B2i32(aq&1 == cy)
	if cz == cy {
		goto a5
	}
	m.StepsLeft = b - 1
	eQ = Fn9954(m, aq)
	a = m.M
	b = m.StepsLeft
	cB = cz
	cC = eQ
a6:
	ar = cB
	T = cC
	goto I
a3:
	eO = *(*int32)(unsafe.Add(a, uint32(cx+8)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO+32)))
	aq = eP
	goto a4
a5:
	cA = aq << 8
	cB = cA
	cC = cA | 14
	goto a6
J:
	a9 = 0
	eS = m.G1
	if eS == 2 {
		goto a7
	}
	as = h
	ba = T
	bb = c
	bc = g
	bd = a9
	cD = a9
a8:
	e3 = m.G1
	if e3 == 2 {
		goto a9
	}
	cE = a9
ba:
	fa = m.G1
	if fa == 0 {
		goto bb
	}
	be = cD
bc:
	fc = m.G1
	cF = 0
	if base.B2i32(fc == cF)|base.B2i32(cE == cF) != 0 {
		goto bd
	}
	cG = as
be:
	ff = m.G1
	if ff == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cI = 1
	fp = m.G1
	if fp == cI {
		l = c
		n = g
		o = ar
		p = T
		q = j
		r = e
		s = d
		t = cI
		goto a
	}
	bf = cH
	goto K
a7:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 24
	eW = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(G)))
	eY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	as = eX
	ba = eY
	bb = eZ
	bc = e0
	bd = e1
	cD = e2
	goto a8
bg:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = 0
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(H))) = as
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = be
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 24
	cH = 0
	goto l
a9:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	cE = e9
	goto ba
bb:
	m.StepsLeft = b - 1
	fb = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	be = fb
	goto bc
bd:
	m.StepsLeft = b - 1
	fd = Fn4870(m, as, ba, bb, bc, bd, be)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		goto bg
	}
	cG = fd
	goto be
bf:
	cH = cG
	goto l
M:
	cJ = base.B2i32(I == 0)
	if I == 0 {
		bs = cJ
		bt = at
		bu = I
		z = au
		goto g
	}
	bg = cJ
	goto N
O:
	U = 0
	ft = m.G1
	if ft == 2 {
		goto bh
	}
	W = 25288605
	J = U
	cK = U
	cL = U
	bh = U
bi:
	fD = m.G1
	if fD == 2 {
		goto bj
	}
	av = U
bk:
	fK = m.G1
	if fK == 0 {
		goto bl
	}
	bi = cK
	y = cL
bm:
	fO = m.G1
	if fO == 0 {
		goto bn
	}
	aw = bi
bo:
	fP = m.G1
	cN = 0
	if base.B2i32(fP == cN)|base.B2i32(av == cN) != 0 {
		goto bp
	}
	ax = aw
bq:
	fS = m.G1
	if fS == 0 {
		goto br
	}
	ay = bh
bs:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(av == 1) != 0 {
		goto bt
	}
	bj = J
bu:
	fX = m.G1
	if fX == 0 {
		goto bv
	}
	bk = W
	bl = bj
	bm = ax
bw:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(av == 2) != 0 {
		goto bx
	}
m:
	f3 = m.G1
	if f3 == 0 {
		goto by
	}
n:
	gd = m.G1
	if gd == 1 {
		l = bg
		n = at
		o = I
		p = au
		q = j
		r = e
		s = d
		t = 2
		goto a
	}
	goto P
bh:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 20
	fx = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(V)))
	fz = *(*int32)(unsafe.Add(a, uint32(V)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(V)+16))
	fC = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = fy
	J = fC
	cK = fz
	cL = fA
	bh = fB
	goto bi
d:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = br
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bn
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bq
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 20
	goto n
bj:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	av = fJ
	goto bk
bl:
	fL = m.G0
	cM = fL - 16
	m.G0 = cM
	m.StepsLeft = b - 1
	fM = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	bi = base.B2i32(fN == 2)
	y = cM
	goto bm
bn:
	if bi != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = J
	aw = y + 8
	goto bo
bp:
	m.StepsLeft = b - 1
	fQ = Fn11098(m, aw)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		bn = W
		bo = J
		bp = aw
		bq = bh
		br = 0
		goto d
	}
	ax = fQ
	goto bq
br:
	fT = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ay = fT
	goto bs
bt:
	m.StepsLeft = b - 1
	fV = Fn5044(m, 0, ax, ay, W, J)
	a = m.M
	b = m.StepsLeft
	cO = 1
	fW = m.G1
	if fW == cO {
		bn = W
		bo = J
		bp = ax
		bq = ay
		br = cO
		goto d
	}
	bj = fV
	goto bu
bv:
	fY = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bj
	fZ = *(*int32)(unsafe.Add(a, _consts[31]))
	bk = fY
	bl = fZ
	bm = y + 12
	goto bw
bx:
	cP = 1
	m.StepsLeft = b - 1
	f1 = Fn10953(m, bk, bl, cP, bm)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == cP {
		bn = bk
		bo = bl
		bp = bm
		bq = ay
		br = 2
		goto d
	}
	goto m
by:
	m.G0 = y + 16
	goto n
Q:
	cQ = 2
	K = aS - 1
	B = cQ
	az = base.B2i32(z == cQ)
	goto R
S:
	if az != 0 {
		L = K
		bx = az
		aG = z
		goto h
	}
	gg = *(*int32)(unsafe.Add(a, _consts[32]))
	Y = gg
	goto T
U:
	cR = gh
	goto V
W:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(i == 3) != 0 {
		goto bz
	}
	bv = Y
bA:
	gl = m.G1
	if gl == 0 {
		goto bB
	}
bC:
	cS = bv
	goto X
bz:
	m.StepsLeft = b - 1
	gj = Fn9946(m, 25184438, 6)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		l = K
		n = B
		o = Y
		p = z
		q = j
		r = e
		s = d
		t = 3
		goto a
	}
	bv = gj
	goto bA
bB:
	*(*int32)(unsafe.Add(a, _consts[32])) = bv
	goto bC
Y:
	aA = cS
	goto Z
aa:
	cT = 1
	m.StepsLeft = b - 1
	gp = Fn4452(m, z, 28481088, 0, cT, aA)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == cT {
		l = K
		n = B
		o = aA
		p = z
		q = j
		r = e
		s = d
		t = 4
		goto a
	}
	cU = gp
	goto ab
ac:
	Z = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cV = base.B2i32(Z == 10)
	if Z == 10 {
		L = K
		bx = cV
		aG = Z
		goto h
	}
	aB = base.B2i32(Z&1 == 0)
	bw = cV
	aa = Z
	goto ad
af:
	m.StepsLeft = b - 1
	gu = Fn7407(m, aa)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		l = aB
		n = B
		o = bw
		p = aa
		q = j
		r = e
		s = d
		t = 5
		goto a
	}
	cW = gu
	goto ag
ah:
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	if cX&8192 != 0 {
		goto bD
	}
	gx = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aC = gx
bE:
	if ab < 0 {
		goto bF
	}
	aE = ab
bG:
	aF = aC - 1
	gz = base.B2i32(aE < aF)
	if aE < aF {
		goto bH
	}
	cY = aF
bI:
	cZ = cY
	c0 = gz
	c1 = aF
	goto ai
bD:
	aC = int32(uint32(cX)>>15) & 127
	goto bE
bF:
	aD = ab + aC
	gy = base.B2i32(aD < 0)
	if aD < 0 {
		dp = aD
		dq = B
		dr = gy
		ds = aC
		dt = j
		goto aD
	}
	aE = aD
	goto bG
bH:
	cY = aE
	goto bI
aj:
	gB = base.B2i32(L < 0)
	if L < 0 {
		ae = L
		N = B
		af = gB
		ag = aG
		ah = j
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(h)))
	c2 = gC
	v = h + 12
	A = h + 20
	goto ak
am:
	if by&8192 != 0 {
		goto bJ
	}
	gE = *(*int32)(unsafe.Add(a, uint32(A)))
	c4 = gE
bK:
	gF = *(*int32)(unsafe.Add(a, uint32(c4+f<<2)))
	ac = base.B2i32(d == 0)
	w = gF
	goto an
bJ:
	c4 = v
	goto bK
ao:
	c5 = gG
	goto ap
aq:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(i == 6) != 0 {
		goto bL
	}
	bz = ac
bM:
	gK = m.G1
	if gK == 0 {
		goto bN
	}
	bB = bz
	goto ar
bL:
	m.StepsLeft = b - 1
	gI = Fn11033(m, w)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		l = f
		n = ac
		o = v
		p = w
		q = A
		r = e
		s = d
		t = 6
		goto a
	}
	bz = gI
	goto bM
bN:
	bA = bz & -3
	if bA != 0 {
		c8 = bA
		goto aw
	}
	bJ = bA
	goto i
as:
	m.StepsLeft = b - 1
	gM = Fn4031(m, w, e)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		l = f
		n = bB
		o = v
		p = w
		q = A
		r = e
		s = d
		t = 7
		goto a
	}
	aH = gM
	goto at
au:
	c6 = base.B2i32(aH == 0)
	if aH == 0 {
		bJ = c6
		goto i
	}
	c7 = c6
	goto av
ax:
	c9 = base.B2i32(1073741823 < uint32(f))
	if c9 != 0 {
		bC = c9
		goto ay
	}
	da = 1
	ae = f
	N = f<<(uint(da)%32) | da
	af = v
	ag = w
	ah = A
	goto b
az:
	bD = 0
	gR = m.G1
	if gR == 2 {
		goto bO
	}
	ad = f
	db = bD
	dc = bD
bP:
	gZ = m.G1
	if gZ == 2 {
		goto bQ
	}
	dd = bD
bR:
	g6 = m.G1
	if g6 == 0 {
		goto bS
	}
	aI = db
	aJ = dc
bT:
	g8 = m.G1
	df = 0
	if base.B2i32(g8 == df)|base.B2i32(dd == df) != 0 {
		goto bU
	}
	C = aI
bV:
	hb = m.G1
	if hb == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hm = m.G1
	if hm == 1 {
		l = f
		n = bC
		o = v
		p = w
		q = A
		r = e
		s = d
		t = 8
		goto a
	}
	bI = dj
	goto aA
bO:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 12
	gV = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(bE)))
	gX = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	ad = gW
	db = gX
	dc = gY
	goto bP
bX:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = 0
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ad
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = aJ
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 12
	dj = 0
	goto o
bQ:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	dd = g5
	goto bR
bS:
	de = ad >> 31
	g7 = *(*int32)(unsafe.Add(a, _consts[33]))
	aI = g7
	aJ = de ^ ad - de
	goto bT
bU:
	bF = 1
	m.StepsLeft = b - 1
	g9 = Fn4174(m, aI, bF, bF)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == bF {
		goto bX
	}
	C = g9
	goto bV
bW:
	bG = *(*int32)(unsafe.Add(a, uint32(C)))
	if bG&16384 != 0 {
		goto bY
	}
	hc = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = aJ
	dh = bG
	di = 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = di
	if ad < 0 {
		goto b0
	}
b1:
	dj = C
	goto o
bY:
	dg = bG&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(C))) = dg
	dh = dg
	di = aJ
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(C))) = dh & -8193
	goto b1
aB:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if aK&8192 != 0 {
		goto b2
	}
	hp = *(*int32)(unsafe.Add(a, uint32(v)))
	bK = hp
b3:
	if f < bK {
		goto b4
	}
	dk = bK
b5:
	aL = dk - 1
	dl = base.B2i32(0 <= aL)
	if 0 <= aL {
		f = aL
		by = aK
		c3 = dl
		goto al
	}
	dm = aL
	dn = aK
	do = dl
	goto aC
b2:
	bK = int32(uint32(aK)>>15) & 127
	goto b3
b4:
	dk = f
	goto b5
aE:
	du = dq
	goto aF
aG:
	m.G0 = O + 16
	m.StepsLeft = b
	return N
aH:
	dv = 0
	ht = m.G1
	if ht == 2 {
		goto b6
	}
	aN = aM
	bS = dv
	bT = 1
b7:
	hB = m.G1
	if hB == 2 {
		goto b8
	}
	bU = dv
b9:
	hI = m.G1
	dw = 0
	if base.B2i32(hI == dw)|base.B2i32(bU == dw) != 0 {
		goto ca
	}
	bV = aN
cb:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(bU == 1) != 0 {
		goto cc
	}
cd:
	hN = m.G1
	if hN == 0 {
		goto ce
	}
cf:
	hX = m.G1
	if hX == 1 {
		l = bL
		n = bM
		o = aM
		p = bN
		q = bO
		r = bP
		s = bQ
		t = 9
		goto a
	}
	goto aI
b6:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 12
	hx = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(bR)))
	hz = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	aN = hy
	bS = hz
	bT = hA
	goto b7
p:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = dz
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = dy
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = bT
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 12
	goto cf
b8:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 4
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	bU = hH
	goto b9
ca:
	m.StepsLeft = b - 1
	hJ = Fn10800(m, aN, bS, bT)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		dy = aN
		dz = 0
		goto p
	}
	bV = hJ
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn5210(m, bV)
	a = m.M
	b = m.StepsLeft
	dx = 1
	hM = m.G1
	if hM == dx {
		dy = bV
		dz = dx
		goto p
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4095(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bR, bS, bT, bU, bV, d, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, h, a4, a5, T, ae, af, ag, ah, ai, a6 int32
	var a7, aj, ak, al, am, cb, cc, cd, ce, cf, cg, ch, o, ci, cj, a8 int32
	var a9, aD, U, O, ck, V, cl, ba, aE, bb, cm, an, ao, cn, bc, bd int32
	var co, cp, l, cq, cr, be, cs, bf, bg, aF, ap, ct, bh, bi, cu, cv int32
	var bj, W, aG, aH, i, cw, bk, bl, bm, bn, p, t, j, bo, bp, X int32
	var Y, bq, aI, g, br, q, r, cx, bs, aJ, cy, aq, cz, cA, bt, bu int32
	var cB, bv, bw, ar, aK, aL, s, cC, cD, cE, f, cF, bx, as, P, n int32
	var cG, cH, by, cI, at, k, cJ, cK, cL, J, cM, bz, Q, bA, cN, cO int32
	var au, cP, cQ, cR, av, cS, cT, cU, aw, bB, aM, aN, cV, aO, bC, Z int32
	var K, cW, cX, aa, ax, cY, ay, aP, aQ, cZ, c0, c1, az, aR, aS, L int32
	var R, c2, bD, bE, bF, bG, ab, ac, N, bH, S, bI, c3, bJ, c4, c5 int32
	var bK, c6, aT, bL, c7, c8, bM, c9, aU, aA, ad, da, db, dc, bN, aV int32
	var bO, bP, bQ, aW, aX, aB, aY, aZ, a0, a1, a2, dd, a3, de, aC, df int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, dg int32
	var dh, di, dj, dk, dl, e, dm, dn, do int32
	c = 0
	bR = m.G1
	if bR == 2 {
		goto j
	}
	h = l0
	a4 = c
	a5 = c
	T = c
	ae = c
	af = c
	ag = c
	ah = c
	ai = c
	a6 = c
	a7 = c
	aj = c
	ak = c
	al = c
	am = c
k:
	cb = m.G1
	if cb == 2 {
		goto l
	}
	o = c
m:
	ci = m.G1
	if ci == 0 {
		goto n
	}
	aD = a4
	U = a5
	O = a6
o:
	ck = m.G1
	if ck == 0 {
		goto p
	}
	an = aD
	ao = a7
q:
	cn = m.G1
	bc = 0
	if base.B2i32(cn == bc)|base.B2i32(o == bc) != 0 {
		goto r
	}
	l = T
s:
	cq = m.G1
	if cq == 0 {
		goto t
	}
	aF = h
	ap = an
u:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
w:
	cv = m.G1
	if cv == 0 {
		goto x
	}
	W = aF
	aG = ap
	aH = l
	i = ao
c:
	cw = m.G1
	if cw == 0 {
		goto y
	}
	bl = aH
	bm = ae
	bn = ah
	p = aj
	t = am
z:
	j = W
	bo = aG
	bp = U
	X = bl
	Y = bm
	bq = af
	aI = ag
	g = bn
	br = ai
	q = ak
	r = al
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = m.G1
	if cx == 0 {
		goto B
	}
	ar = bo
	aK = bp
	aL = bq
	s = br
C:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(o == 2) != 0 {
		goto D
	}
	f = aI
E:
	cF = m.G1
	if cF == 0 {
		goto F
	}
	as = ar
	P = aK
	n = aL
G:
	cG = m.G1
	if cG == 0 {
		goto H
	}
	at = as
	k = Y
I:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(o == 3) != 0 {
		goto J
	}
	J = X
K:
	cM = m.G1
	if cM == 0 {
		goto L
	}
	bz = at
M:
	Q = bz
	bA = P
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = m.G1
	if cN == 0 {
		goto O
	}
	au = bA
P:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(o == 4) != 0 {
		goto Q
	}
	av = au
R:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(o == 5) != 0 {
		goto S
	}
T:
	cU = m.G1
	if cU == 0 {
		goto U
	}
	aM = Q
	aN = av
V:
	cV = m.G1
	if cV == 0 {
		az = j
		aR = aM
		aS = aN
		L = J
		R = k
		goto d
	}
	aO = aM
	bC = aN
	Z = J
	K = k
W:
	cW = m.G1
	if cW == 0 {
		goto X
	}
	ay = j
	aP = aO
	aQ = bC
Y:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(o == 6) != 0 {
		goto Z
	}
aa:
	c1 = m.G1
	if c1 == 0 {
		goto ab
	}
	az = ay
	aR = aP
	aS = aQ
	L = Z
	R = K
d:
	c2 = m.G1
	if c2 == 0 {
		goto ac
	}
	bF = aR
	bG = n
	ab = q
	ac = r
ad:
	N = bF
	bH = aS
	S = bG
	bI = s
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = m.G1
	if c3 == 0 {
		goto af
	}
	aA = bH
	ad = bI
ag:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(o == 7) != 0 {
		goto ah
	}
ai:
	dc = m.G1
	if dc == 0 {
		goto aj
	}
	bP = aA
	bQ = S
ak:
	aW = az
	aX = bP
	aB = L
	aY = R
	aZ = bQ
	a0 = ad
	a1 = ab
	a2 = ac
e:
	dd = m.G1
	if dd == 0 {
		goto al
	}
am:
	aC = aB
b:
	df = m.G1
	if df == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 60
	bV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = bW
	a4 = ca
	a5 = bX
	T = b9
	ae = bY
	af = bZ
	ag = b0
	ah = b1
	ai = b2
	a6 = b3
	a7 = b4
	aj = b5
	ak = b6
	al = b7
	am = b8
	goto k
a:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = I
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = H
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 60
	m.StepsLeft = b
	return 0
l:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	o = ch
	goto m
n:
	cj = m.G0
	a8 = cj - 16
	m.G0 = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = a9
	U = a9 & 8192
	O = a8
	goto o
p:
	if U == 0 {
		goto ao
	}
	ba = int32(uint32(aD) >> 15)
	aE = ba & 127
	if aE != 0 {
		W = h
		aG = ba
		aH = T
		i = aE
		goto c
	}
	bb = aE
ap:
	cm = *(*int32)(unsafe.Add(a, _consts[34]))
	an = cm
	ao = bb
	goto q
ao:
	V = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if V == 0 {
		bb = V
		goto ap
	}
	cl = base.B2i32(0 < V)
	if 0 < V {
		W = h
		aG = cl
		aH = T
		i = V
		goto c
	}
	aC = 0
	goto b
r:
	bd = 0
	m.StepsLeft = b - 1
	co = Fn3964(m, an, bd)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		u = h
		v = an
		w = U
		x = T
		y = ae
		z = af
		A = ag
		B = ah
		C = ai
		D = ao
		E = aj
		F = ak
		G = al
		H = am
		I = bd
		goto a
	}
	l = co
	goto s
t:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cr&32 != 0 {
		goto aq
	}
	be = h + 20
	cs = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = be
	bg = cs
ar:
	aF = bf
	ap = bg
	goto u
aq:
	bf = h
	bg = h + 12
	goto ar
v:
	bh = 0
	m.StepsLeft = b - 1
	Fn3968(m, l, bh, bh, ap, l)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cu = m.G1
	if cu == bi {
		u = aF
		v = ap
		w = U
		x = l
		y = ae
		z = af
		A = ag
		B = ah
		C = ai
		D = ao
		E = aj
		F = ak
		G = al
		H = am
		I = bi
		goto a
	}
	goto w
x:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if bj&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l+12))) = 0
		aC = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bj & -4161537
	aC = l
	goto b
y:
	bk = 0
	bl = bk
	bm = -1
	bn = bk
	p = W + 12
	t = W + 20
	goto z
B:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	aJ = bs & 8192
	if aJ != 0 {
		goto as
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = cy
at:
	cz = base.B2i32(aq <= g)
	if aq <= g {
		goto au
	}
	if aJ != 0 {
		goto av
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	bt = cA
aw:
	bu = g << 2
	cB = *(*int32)(unsafe.Add(a, uint32(bt+bu)))
	bv = bu
	bw = cB
ax:
	ar = bw
	aK = bv
	aL = aq
	s = aJ
	goto C
as:
	aq = int32(uint32(bs)>>15) & 127
	goto at
au:
	bv = cz
	bw = 2
	goto ax
av:
	bt = p
	goto aw
D:
	m.StepsLeft = b - 1
	cD = Fn7622(m, ar, 7, 25170098, 3361)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		u = j
		v = ar
		w = aK
		x = X
		y = Y
		z = aL
		A = aI
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 2
		goto a
	}
	f = cD
	goto E
F:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	as = bx & 8192
	P = base.B2i32(0 <= Y)
	n = bx
	goto G
H:
	if P != 0 {
		aO = as
		bC = P
		Z = X
		K = Y
		goto W
	}
	if as != 0 {
		goto ay
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	by = cH
az:
	cI = *(*int32)(unsafe.Add(a, _consts[34]))
	at = cI
	k = by
	goto I
ay:
	by = int32(uint32(n)>>15) & 127
	goto az
J:
	m.StepsLeft = b - 1
	cK = Fn3964(m, at, k)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		u = j
		v = at
		w = P
		x = X
		y = k
		z = n
		A = f
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 3
		goto a
	}
	J = cK
	goto K
L:
	if k <= 0 {
		aW = j
		aX = P
		aB = J
		aY = k
		aZ = n
		a0 = s
		a1 = q
		a2 = r
		goto e
	}
	bz = 0
	goto M
O:
	cO = *(*int32)(unsafe.Add(a, _consts[34]))
	au = cO
	goto P
Q:
	m.StepsLeft = b - 1
	cQ = Fn3964(m, au, i)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		u = j
		v = Q
		w = au
		x = J
		y = k
		z = n
		A = f
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 4
		goto a
	}
	av = cQ
	goto R
S:
	m.StepsLeft = b - 1
	Fn3981(m, J, Q, av)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		u = j
		v = Q
		w = av
		x = J
		y = k
		z = n
		A = f
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 5
		goto a
	}
	goto T
U:
	aw = Q + 1
	bB = base.B2i32(k != aw)
	if k != aw {
		Q = aw
		bA = bB
		goto N
	}
	aM = aw
	aN = bB
	goto V
X:
	if aO != 0 {
		goto aA
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aa = cX
aB:
	ax = base.B2i32(K != aa)
	if ax == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aa
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = K
	cY = *(*int32)(unsafe.Add(a, _consts[27]))
	ay = cY
	aP = aa
	aQ = ax
	goto Y
aA:
	aa = int32(uint32(n)>>15) & 127
	goto aB
aC:
	if K != 0 {
		az = j
		aR = aa
		aS = ax
		L = Z
		R = K
		goto d
	}
	aW = j
	aX = ax
	aB = Z
	aY = 0
	aZ = n
	a0 = s
	a1 = q
	a2 = r
	goto e
Z:
	m.StepsLeft = b - 1
	Fn5036(m, ay, 25358944, O)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		u = ay
		v = aP
		w = aQ
		x = Z
		y = K
		z = n
		A = f
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bD = 12
	bE = 0
	bF = bE
	bG = bE
	ab = f + bD
	ac = L + bD
	goto ad
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if bJ&8192 == 0 {
		goto aD
	}
	if uint32(N) < uint32(int32(uint32(bJ)>>15)&127) {
		bK = ac
		goto f
	}
	aT = 2
g:
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if bL&8192 == 0 {
		goto aE
	}
	if uint32(N) < uint32(int32(uint32(bL)>>15)&127) {
		bM = ab
		goto h
	}
	aU = 2
i:
	aA = aU
	ad = aT
	goto ag
f:
	c6 = *(*int32)(unsafe.Add(a, uint32(bK+S)))
	aT = c6
	goto g
aF:
	c5 = *(*int32)(unsafe.Add(a, uint32(L+20)))
	bK = c5
	goto f
aD:
	c4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if N < c4 {
		goto aF
	}
	aT = 2
	goto g
h:
	c9 = *(*int32)(unsafe.Add(a, uint32(bM+S)))
	aU = c9
	goto i
aG:
	c8 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bM = c8
	goto h
aE:
	c7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if N < c7 {
		goto aG
	}
	aU = 2
	goto i
ah:
	m.StepsLeft = b - 1
	Fn3981(m, ad, g, aA)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		u = az
		v = N
		w = aA
		x = L
		y = R
		z = S
		A = f
		B = g
		C = ad
		D = i
		E = p
		F = ab
		G = ac
		H = t
		I = 7
		goto a
	}
	goto ai
aj:
	bN = S + 4
	aV = N + 1
	bO = base.B2i32(R != aV)
	if R != aV {
		N = aV
		bH = bO
		S = bN
		bI = ad
		goto ae
	}
	bP = bO
	bQ = bN
	goto ak
al:
	a3 = g + 1
	de = base.B2i32(a3 != i)
	if a3 != i {
		j = aW
		bo = de
		bp = aX
		X = aB
		Y = aY
		bq = aZ
		aI = f
		g = a3
		br = a0
		q = a1
		r = a2
		goto A
	}
	goto am
an:
	m.G0 = O + 16
	m.StepsLeft = b
	return aC
}
func Fn4404(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cY, cZ, c0, c1, c2, l, c3, c4, c5, c6, c7, c8, c9, da, e int32
	var x, bx, ab, O, B, by, C, db, dc, dd, de, df, dg, dh, g, di int32
	var dj, bz, dk, ac, f, dl, a1, bA, a2, dm, bB, a3, dn, do, dp, dq int32
	var dr, bC, ds, dt, bD, bE, du, dv, dw, dx, dy, dz, dA, bF, dB, dC int32
	var bG, dD, ad, ae, dE, dF, bH, af, dG, bI, dH, dI, bJ, a4, dJ, dK int32
	var dL, dM, dN, dO, dP, bK, dQ, dR, dS, bL, dT, h, dU, dV, bM, bN int32
	var dW, ag, D, dX, ah, dY, dZ, ai, P, Q, d0, d1, bO, d2, aj, d3 int32
	var bP, d4, bQ, bR, ak, al, E, am, bS, d5, bT, a5, R, an, y, ao int32
	var d6, bU, d7, d, ap, d8, a6, bV, a7, d9, a8, ea, eb, ec, ed, ee int32
	var bW, ef, eg, bX, bY, eh, ei, ej, ek, el, em, en, bZ, eo, ep, b0 int32
	var eq, aq, ar, er, es, b1, as, et, b2, eu, ev, b3, a9, ew, ex, ey int32
	var ez, eA, eB, eC, b4, eD, eE, eF, b5, eG, i, eH, eI, b6, b7, eJ int32
	var at, F, eK, au, eL, eM, av, S, T, eN, eO, eP, aw, eQ, b8, eR int32
	var b9, ca, ax, ay, G, az, eS, cb, cc, cd, ce, ba, bb, bc, bd, aA int32
	var eT, cf, aB, be, eU, bf, eV, cg, z, ch, c, aC, bg, U, A, eW int32
	var eX, bh, eY, bi, ci, cj, bj, H, eZ, bk, e0, e1, e2, e3, e4, ck int32
	var e5, e6, cl, cm, e7, e8, e9, fa, fb, fc, fd, cn, fe, ff, co, fg int32
	var aD, aE, fh, fi, cp, aF, fj, cq, fk, fl, cr, bl, fm, fn, fo, fp int32
	var fq, fr, fs, cs, ft, fu, fv, ct, fw, j, fx, fy, fz, fA, cu, I int32
	var aG, fB, aH, fC, fD, aI, V, W, fE, fF, fG, aJ, fH, cv, fI, cw int32
	var cx, J, aK, aL, aM, fJ, cy, cz, cA, cB, bm, X, aN, aO, fK, cC int32
	var cD, fL, Y, aP, fM, bn, bo, cE, cF, bp, K, fN, bq, fO, fP, fQ int32
	var fR, fS, cG, fT, fU, cH, cI, fV, fW, fX, fY, fZ, f0, f1, cJ, f2 int32
	var f3, cK, f4, aQ, aR, f5, f6, cL, aS, f7, cM, f8, f9, cN, br, ga int32
	var gb, gc, gd, ge, gf, gg, cO, gh, gi, gj, cP, gk, k, gl, gm, cQ int32
	var gn, cR, L, aT, gp, aU, gq, gr, aV, Z, aa, gs, gt, gu, aW, gv int32
	var cS, gw, cT, cU, N, aX, aY, aZ, cV, gx, cW, bs, bt, bu, bv, bw int32
	var gy, cX, a0, gz, n, o, p, q, r, s, t, u, gA, gB, gC, gD int32
	var gE, gF, v, gG, gH, gI int32
	w = 0
	cY = m.G1
	if cY == 2 {
		goto w
	}
	e = l0
	x = l1
	bx = w
	ab = w
	O = w
	B = w
	by = w
	C = w
x:
	db = m.G1
	if db == 2 {
		goto y
	}
	g = w
z:
	di = m.G1
	if di == 0 {
		goto A
	}
	ac = bx
	f = by
B:
	dl = m.G1
	if dl == 0 {
		goto C
	}
	a2 = ac
D:
	dm = m.G1
	bB = 0
	if base.B2i32(dm == bB)|base.B2i32(g == bB) != 0 {
		goto E
	}
	h = a2
F:
	dU = m.G1
	if dU == 0 {
		goto G
	}
	ag = ab
	D = O
H:
	dX = m.G1
	if dX == 0 {
		goto I
	}
	ai = h
	P = ag
	Q = B
J:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(g == 1) != 0 {
		goto K
	}
	aj = ai
L:
	d3 = m.G1
	if d3 == 0 {
		goto M
	}
	bQ = aj
	bR = D
N:
	ak = bQ
	al = P
	E = bR
	am = Q
b:
	if E != 0 {
		goto O
	}
	bS = e + 16
P:
	d5 = m.G1
	if d5 != 0 {
		goto Q
	}
	bT = bS
R:
	a5 = ak
	R = al
	an = E
	y = am
	ao = bT
g:
	d6 = m.G1
	if d6 == 0 {
		goto S
	}
	d = ao
	ap = a5
T:
	d8 = m.G1
	if d8 == 0 {
		goto U
	}
	a7 = ap
V:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(g == 2) != 0 {
		goto W
	}
	i = a7
X:
	eH = m.G1
	if eH == 0 {
		goto Y
	}
	at = R
	F = an
Z:
	eK = m.G1
	if eK == 0 {
		goto aa
	}
	av = i
	S = at
	T = y
ab:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(g == 3) != 0 {
		goto ac
	}
	aw = av
ad:
	eQ = m.G1
	if eQ == 0 {
		goto ae
	}
	b9 = aw
	ca = F
af:
	ax = b9
	ay = S
	G = ca
	az = T
c:
	eS = m.G1
	if eS != 0 {
		goto ag
	}
	cb = d + 16
	if G != 0 {
		goto ah
	}
	cc = cb
ai:
	cd = cb
	ce = cc
aj:
	ba = cd
	bb = ax
	bc = ay
	bd = az
	aA = ce
h:
	eT = m.G1
	if eT == 0 {
		goto ak
	}
	aB = ba
	be = bb
al:
	eU = m.G1
	if eU == 0 {
		goto am
	}
	cg = be
	z = aA
an:
	ch = aB
	c = x
	aC = cg
	bg = bc
	U = bd
	A = C
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = m.G1
	if eW == 0 {
		goto ap
	}
	bh = ch
aq:
	eY = m.G1
	if eY == 0 {
		goto ar
	}
	bj = bh
	H = bg
as:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(g == 4) != 0 {
		goto at
	}
	j = aC
au:
	fx = m.G1
	if fx == 0 {
		goto av
	}
	I = bj
	aG = U
aw:
	fB = m.G1
	if fB == 0 {
		goto ax
	}
	aI = j
	V = H
	W = aG
ay:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 5) != 0 {
		goto az
	}
	aJ = aI
aA:
	fH = m.G1
	if fH == 0 {
		goto aB
	}
	cw = I
	cx = aJ
aC:
	J = cw
	aK = cx
	aL = V
	aM = W
d:
	fJ = m.G1
	if fJ != 0 {
		goto aD
	}
	cy = c + 16
	if J != 0 {
		goto aE
	}
	cz = cy
aF:
	cA = cy
	cB = cz
aG:
	bm = cA
	X = aL
	aN = aM
	aO = cB
i:
	fK = m.G1
	if fK == 0 {
		goto aH
	}
	Y = aO
	aP = bm
aI:
	fM = m.G1
	if fM == 0 {
		goto aJ
	}
	bp = aP
	K = aN
aK:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(g == 6) != 0 {
		goto aL
	}
	k = X
aM:
	gl = m.G1
	if gl == 0 {
		goto aN
	}
	L = bp
	aT = A
aO:
	gp = m.G1
	if gp == 0 {
		goto aP
	}
	aV = k
	Z = K
	aa = aT
aQ:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(g == 7) != 0 {
		goto aR
	}
	aW = aV
aS:
	gv = m.G1
	if gv == 0 {
		goto aT
	}
	cT = L
	cU = aW
aU:
	N = cT
	aX = cU
	aY = Z
	aZ = aa
e:
	if N != 0 {
		goto aV
	}
	cV = c + 16
aW:
	gx = m.G1
	if gx != 0 {
		goto aX
	}
	cW = cV
aY:
	bs = N
	bt = aX
	bu = aY
	bv = aZ
	bw = cW
j:
	gy = m.G1
	if gy == 0 {
		goto aZ
	}
a0:
	a0 = Y
f:
	gz = m.G1
	if gz == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 32
	c2 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(l)))
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	da = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = c3
	x = da
	bx = c4
	ab = c5
	O = c6
	B = c7
	by = c8
	C = c9
	goto x
a:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = u
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = t
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 32
	m.StepsLeft = b
	return 0
y:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	g = dh
	goto z
A:
	dj = m.G0
	bz = dj - 16
	m.G0 = bz
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	ac = base.B2i32(dk&1 == 0)
	f = bz
	goto B
C:
	if ac == 0 {
		goto a2
	}
	bA = ac
a3:
	a5 = bA
	R = ab
	an = O
	y = B
	ao = e + 16
	goto g
a4:
	a2 = a1
	goto D
a2:
	a1 = *(*int32)(unsafe.Add(a, uint32(e+96)))
	if a1 != 0 {
		goto a4
	}
	bA = a1
	goto a3
E:
	a3 = 0
	dn = m.G1
	if dn == 2 {
		goto a5
	}
	bD = a3
	bE = a3
a6:
	du = m.G1
	if du == 2 {
		goto a7
	}
	bF = a3
a8:
	dB = m.G1
	if dB == 0 {
		goto a9
	}
	ad = bD
	ae = bE
ba:
	dE = m.G1
	if dE == 0 {
		goto bb
	}
	af = ad
bc:
	dG = m.G1
	bI = 0
	if base.B2i32(dG == bI)|base.B2i32(bF == bI) != 0 {
		goto bd
	}
	bJ = af
be:
	a4 = bJ
k:
	dJ = m.G1
	if dJ == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dT = m.G1
	if dT == 1 {
		n = e
		o = x
		p = a2
		q = ab
		r = O
		s = B
		t = C
		u = 0
		goto a
	}
	h = bL
	goto F
a5:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(bC)))
	dt = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bD = ds
	bE = dt
	goto a6
bg:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = af
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = ae
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 8
	bL = 0
	goto l
a7:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bF = dA
	goto a8
a9:
	dC = m.G0
	bG = dC - 16
	m.G0 = bG
	dD = *(*int32)(unsafe.Add(a, _consts[35]))
	ad = dD
	ae = bG
	goto ba
bb:
	if ad == 0 {
		goto bh
	}
	dF = *(*int32)(unsafe.Add(a, _consts[36]))
	if dF == 0 {
		a4 = ad
		goto k
	}
	m.StepsLeft = b - 1
	bH = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bH
	af = bH
	goto bc
bh:
	a4 = 28490368
	goto k
bd:
	m.StepsLeft = b - 1
	dH = Fn11147(m, af)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto bg
	}
	bJ = dH
	goto be
bf:
	m.G0 = ae + 16
	bL = a4
	goto l
G:
	if h == 0 {
		goto m
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	if dV != 0 {
		goto m
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(h+73))))
	if bM == 0 {
		a5 = h
		R = bM
		an = O
		y = B
		ao = e + 16
		goto g
	}
m:
	bN = 0
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	ag = base.B2i32(dW&1 == bN)
	D = bN
	goto H
I:
	if ag != 0 {
		ak = h
		al = ag
		E = D
		am = B
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+96)))
	dY = base.B2i32(ah == 0)
	if ah == 0 {
		ak = h
		al = ah
		E = D
		am = dY
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = dZ
	P = ah
	Q = f + 12
	goto J
K:
	m.StepsLeft = b - 1
	d1 = Fn9383(m, P, ai, Q)
	a = m.M
	b = m.StepsLeft
	bO = 1
	d2 = m.G1
	if d2 == bO {
		n = e
		o = x
		p = ai
		q = P
		r = D
		s = Q
		t = C
		u = bO
		goto a
	}
	aj = d1
	goto L
M:
	bP = base.B2i32(aj == 0)
	if aj == 0 {
		ak = bP
		al = P
		E = D
		am = Q
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bQ = bP
	bR = d4
	goto N
O:
	bS = E
	goto P
Q:
	bT = e
	goto R
S:
	bU = *(*int32)(unsafe.Add(a, uint32(ao+44)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+2)))
	d = bU
	ap = base.B2i32(d7&1 == 0)
	goto T
U:
	if ap == 0 {
		goto bi
	}
	bV = ap
bj:
	ba = d
	bb = bV
	bc = R
	bd = y
	aA = d + 16
	goto h
bk:
	a7 = a6
	goto V
bi:
	a6 = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if a6 != 0 {
		goto bk
	}
	bV = a6
	goto bj
W:
	a8 = 0
	ea = m.G1
	if ea == 2 {
		goto bl
	}
	bX = a8
	bY = a8
bm:
	eh = m.G1
	if eh == 2 {
		goto bn
	}
	bZ = a8
bo:
	eo = m.G1
	if eo == 0 {
		goto bp
	}
	aq = bX
	ar = bY
bq:
	er = m.G1
	if er == 0 {
		goto br
	}
	as = aq
bs:
	et = m.G1
	b2 = 0
	if base.B2i32(et == b2)|base.B2i32(bZ == b2) != 0 {
		goto bt
	}
	b3 = as
bu:
	a9 = b3
n:
	ew = m.G1
	if ew == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eG = m.G1
	if eG == 1 {
		n = d
		o = x
		p = a7
		q = R
		r = an
		s = y
		t = C
		u = 2
		goto a
	}
	i = b5
	goto X
bl:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 8
	ee = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(bW)))
	eg = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	bX = ef
	bY = eg
	goto bm
bw:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = as
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = ar
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 8
	b5 = 0
	goto o
bn:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	bZ = en
	goto bo
bp:
	ep = m.G0
	b0 = ep - 16
	m.G0 = b0
	eq = *(*int32)(unsafe.Add(a, _consts[35]))
	aq = eq
	ar = b0
	goto bq
br:
	if aq == 0 {
		goto bx
	}
	es = *(*int32)(unsafe.Add(a, _consts[36]))
	if es == 0 {
		a9 = aq
		goto n
	}
	m.StepsLeft = b - 1
	b1 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = b1
	as = b1
	goto bs
bx:
	a9 = 28490368
	goto n
bt:
	m.StepsLeft = b - 1
	eu = Fn11147(m, as)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto bw
	}
	b3 = eu
	goto bu
bv:
	m.G0 = ar + 16
	b5 = a9
	goto o
Y:
	if i == 0 {
		goto p
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(i+72))))
	if eI != 0 {
		goto p
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+73))))
	if b6 == 0 {
		ba = d
		bb = i
		bc = b6
		bd = y
		aA = d + 16
		goto h
	}
p:
	b7 = 0
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	at = base.B2i32(eJ&1 == b7)
	F = b7
	goto Z
aa:
	if at != 0 {
		ax = i
		ay = at
		G = F
		az = y
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+96)))
	eL = base.B2i32(au == 0)
	if au == 0 {
		ax = i
		ay = au
		G = F
		az = eL
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(i)))
	av = eM
	S = au
	T = f + 12
	goto ab
ac:
	m.StepsLeft = b - 1
	eO = Fn9383(m, S, av, T)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		n = d
		o = x
		p = av
		q = S
		r = F
		s = T
		t = C
		u = 3
		goto a
	}
	aw = eO
	goto ad
ae:
	b8 = base.B2i32(aw == 0)
	if aw == 0 {
		ax = b8
		ay = S
		G = F
		az = T
		goto c
	}
	eR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b9 = b8
	ca = eR
	goto af
ag:
	cd = d
	ce = G
	goto aj
ah:
	cc = G
	goto ai
ak:
	cf = 0
	aB = cf
	be = base.B2i32(x == cf)
	goto al
am:
	if be != 0 {
		a0 = aB
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	eV = base.B2i32(bf == 0)
	if bf == 0 {
		a0 = aB
		goto f
	}
	cg = eV
	z = bf
	goto an
ap:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bh = base.B2i32(eX&1 == 0)
	goto aq
ar:
	if bh == 0 {
		goto by
	}
	cj = bg
bz:
	bm = aC
	X = cj
	aN = U
	aO = c + 16
	goto i
bA:
	bj = ci
	H = bi
	goto as
by:
	bi = c + 96
	ci = *(*int32)(unsafe.Add(a, uint32(bi)))
	if ci != 0 {
		goto bA
	}
	cj = bi
	goto bz
at:
	bk = 0
	e0 = m.G1
	if e0 == 2 {
		goto bB
	}
	cl = bk
	cm = bk
bC:
	e7 = m.G1
	if e7 == 2 {
		goto bD
	}
	cn = bk
bE:
	fe = m.G1
	if fe == 0 {
		goto bF
	}
	aD = cl
	aE = cm
bG:
	fh = m.G1
	if fh == 0 {
		goto bH
	}
	aF = aD
bI:
	fj = m.G1
	cq = 0
	if base.B2i32(fj == cq)|base.B2i32(cn == cq) != 0 {
		goto bJ
	}
	cr = aF
bK:
	bl = cr
q:
	fm = m.G1
	if fm == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fw = m.G1
	if fw == 1 {
		n = bj
		o = c
		p = aC
		q = H
		r = z
		s = U
		t = A
		u = 4
		goto a
	}
	j = ct
	goto au
bB:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 8
	e4 = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ck)))
	e6 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cl = e5
	cm = e6
	goto bC
bM:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aF
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = aE
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 8
	ct = 0
	goto r
bD:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	cn = fd
	goto bE
bF:
	ff = m.G0
	co = ff - 16
	m.G0 = co
	fg = *(*int32)(unsafe.Add(a, _consts[35]))
	aD = fg
	aE = co
	goto bG
bH:
	if aD == 0 {
		goto bN
	}
	fi = *(*int32)(unsafe.Add(a, _consts[36]))
	if fi == 0 {
		bl = aD
		goto q
	}
	m.StepsLeft = b - 1
	cp = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cp
	aF = cp
	goto bI
bN:
	bl = 28490368
	goto q
bJ:
	m.StepsLeft = b - 1
	fk = Fn11147(m, aF)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto bM
	}
	cr = fk
	goto bK
bL:
	m.G0 = aE + 16
	ct = bl
	goto r
av:
	if j == 0 {
		goto s
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(j+72))))
	if fy != 0 {
		goto s
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(j+73))))
	if fz == 0 {
		bm = j
		X = H
		aN = U
		aO = c + 16
		goto i
	}
s:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cu = 0
	I = cu
	aG = base.B2i32(fA&1 == cu)
	goto aw
ax:
	if aG != 0 {
		J = I
		aK = j
		aL = H
		aM = aG
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	fC = base.B2i32(aH == 0)
	if aH == 0 {
		J = I
		aK = j
		aL = aH
		aM = fC
		goto d
	}
	fD = *(*int32)(unsafe.Add(a, uint32(j)))
	aI = fD
	V = aH
	W = f + 12
	goto ay
az:
	m.StepsLeft = b - 1
	fF = Fn9383(m, V, aI, W)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		n = I
		o = c
		p = aI
		q = V
		r = z
		s = W
		t = A
		u = 5
		goto a
	}
	aJ = fF
	goto aA
aB:
	cv = base.B2i32(aJ == 0)
	if aJ == 0 {
		J = I
		aK = cv
		aL = V
		aM = W
		goto d
	}
	fI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cw = fI
	cx = cv
	goto aC
aD:
	cA = aK
	cB = J
	goto aG
aE:
	cz = J
	goto aF
aH:
	cC = *(*int32)(unsafe.Add(a, uint32(aO+16)))
	cD = base.B2i32(z == cC)
	if z == cC {
		a0 = cD
		goto f
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	Y = cD
	aP = base.B2i32(fL&1 == 0)
	goto aI
aJ:
	if aP == 0 {
		goto bO
	}
	cE = aP
	cF = aN
bP:
	bs = cE
	bt = X
	bu = cF
	bv = A
	bw = c + 16
	goto j
bQ:
	bp = bo
	K = bn
	goto aK
bO:
	bn = c + 96
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bo != 0 {
		goto bQ
	}
	cE = bo
	cF = bn
	goto bP
aL:
	bq = 0
	fO = m.G1
	if fO == 2 {
		goto bR
	}
	cH = bq
	cI = bq
bS:
	fV = m.G1
	if fV == 2 {
		goto bT
	}
	cJ = bq
bU:
	f2 = m.G1
	if f2 == 0 {
		goto bV
	}
	aQ = cH
	aR = cI
bW:
	f5 = m.G1
	if f5 == 0 {
		goto bX
	}
	aS = aQ
bY:
	f7 = m.G1
	cM = 0
	if base.B2i32(f7 == cM)|base.B2i32(cJ == cM) != 0 {
		goto bZ
	}
	cN = aS
b0:
	br = cN
t:
	ga = m.G1
	if ga == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gk = m.G1
	if gk == 1 {
		n = Y
		o = c
		p = bp
		q = X
		r = z
		s = K
		t = A
		u = 6
		goto a
	}
	k = cP
	goto aM
bR:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 8
	fS = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(cG)))
	fU = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	cH = fT
	cI = fU
	goto bS
b2:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = 0
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aS
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = aR
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 8
	cP = 0
	goto u
bT:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	cJ = f1
	goto bU
bV:
	f3 = m.G0
	cK = f3 - 16
	m.G0 = cK
	f4 = *(*int32)(unsafe.Add(a, _consts[35]))
	aQ = f4
	aR = cK
	goto bW
bX:
	if aQ == 0 {
		goto b3
	}
	f6 = *(*int32)(unsafe.Add(a, _consts[36]))
	if f6 == 0 {
		br = aQ
		goto t
	}
	m.StepsLeft = b - 1
	cL = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = cL
	aS = cL
	goto bY
b3:
	br = 28490368
	goto t
bZ:
	m.StepsLeft = b - 1
	f8 = Fn11147(m, aS)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		goto b2
	}
	cN = f8
	goto b0
b1:
	m.G0 = aR + 16
	cP = br
	goto u
aN:
	if k == 0 {
		goto v
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(k+72))))
	if gm != 0 {
		goto v
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(k+73))))
	if cQ == 0 {
		bs = cQ
		bt = k
		bu = K
		bv = A
		bw = c + 16
		goto j
	}
v:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cR = 0
	L = cR
	aT = base.B2i32(gn&1 == cR)
	goto aO
aP:
	if aT != 0 {
		N = L
		aX = k
		aY = K
		aZ = aT
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(K)))
	gq = base.B2i32(aU == 0)
	if aU == 0 {
		N = L
		aX = k
		aY = aU
		aZ = gq
		goto e
	}
	gr = *(*int32)(unsafe.Add(a, uint32(k)))
	aV = gr
	Z = aU
	aa = f + 12
	goto aQ
aR:
	m.StepsLeft = b - 1
	gt = Fn9383(m, Z, aV, aa)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		n = Y
		o = c
		p = L
		q = aV
		r = z
		s = Z
		t = aa
		u = 7
		goto a
	}
	aW = gt
	goto aS
aT:
	cS = base.B2i32(aW == 0)
	if aW == 0 {
		N = L
		aX = cS
		aY = Z
		aZ = aa
		goto e
	}
	gw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cT = gw
	cU = cS
	goto aU
aV:
	cV = N
	goto aW
aX:
	cW = c
	goto aY
aZ:
	cX = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	if cX != 0 {
		ch = Y
		c = cX
		aC = bs
		bg = bt
		U = bu
		A = bv
		goto ao
	}
	goto a0
a1:
	m.G0 = f + 16
	m.StepsLeft = b
	return a0
}
func Fn4569(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cA, cB, cC, cD, cE, r, cF, cG, cH, cI, cJ, cK, cL, c, e int32
	var a9, V, ba, s, n, cM, cN, cO, cP, cQ, cR, cS, o, cT, cU, bb int32
	var cV, W, d, cW, X, cX, bc, F, cY, cZ, c0, c1, c2, Y, c3, c4 int32
	var c5, c6, Z, bd, be, bf, c7, c8, c9, da, db, dc, dd, bg, de, df int32
	var az, bh, bi, bj, bk, bl, dg, aa, dh, bm, ab, bn, ac, di, bo, dj int32
	var bp, bq, br, bs, bt, dk, aA, aB, dl, bu, aC, dm, dn, do, dp, dq int32
	var dr, ds, dt, ad, du, dv, dw, dx, bv, dy, bw, ae, dz, bx, G, af int32
	var dA, H, dB, dC, by, dD, ag, dE, dF, ah, I, dG, bz, bA, dH, aD int32
	var dI, aE, aF, J, K, bB, bC, bD, bE, aG, aH, bF, bG, aI, L, aJ int32
	var k, dJ, dK, ai, dL, aj, dM, bH, ak, dN, aK, C, bI, bJ, bK, bL int32
	var aL, bM, bN, bO, aM, bP, bQ, dO, N, bR, bS, bT, D, bU, aN, al int32
	var am, dP, dQ, dR, aO, dS, O, an, ao, dT, dU, dV, dW, bV, ap, bW int32
	var dX, bX, p, dY, h, dZ, d0, bY, d1, bZ, aq, P, Q, R, d2, d3 int32
	var ar, d4, as, d5, b0, at, d6, aP, E, b1, b2, b3, b4, aQ, b5, b6 int32
	var b7, aR, b8, b9, d7, S, aS, ca, cb, cc, aT, cd, aU, d8, ce, cf int32
	var cg, ch, d9, aV, aW, aX, ci, T, aY, au, aZ, a0, ea, eb, ec, cj int32
	var l, f, i, g, j, ed, ee, q, ef, ck, eg, eh, a1, ei, cl, ej int32
	var U, ek, av, el, a2, em, a3, en, cm, eo, a4, a5, a6, aw, ep, eq int32
	var cn, co, er, cp, a7, es, et, ax, ay, eu, ev, ew, cq, cr, cs, ex int32
	var ey, a8, ez, eA, eB, t, u, v, w, x, y, z, eC, eD, eE, eF int32
	var eG, eH, A, eI, eJ, eK int32
	var ct, cu, cv, cw, cx, cy, cz int64
	B = 0
	cA = m.G1
	if cA == 2 {
		goto n
	}
	c = l0
	e = l1
	a9 = B
	V = B
	ba = B
	s = B
	n = B
o:
	cM = m.G1
	if cM == 2 {
		goto p
	}
	o = B
q:
	cT = m.G1
	if cT == 0 {
		goto r
	}
	W = a9
	d = ba
s:
	cW = m.G1
	if cW == 0 {
		goto t
	}
	X = W
u:
	cX = m.G1
	bc = 0
	if base.B2i32(cX == bc)|base.B2i32(o == bc) != 0 {
		goto v
	}
w:
	bv = X
x:
	dy = m.G1
	if dy == 0 {
		goto y
	}
	ae = bv
z:
	dz = m.G1
	if dz == 0 {
		goto A
	}
	G = ae
	af = V
B:
	dA = m.G1
	if dA == 0 {
		goto C
	}
	H = af
D:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(o == 1) != 0 {
		goto E
	}
	ag = G
F:
	dE = m.G1
	if dE == 0 {
		goto G
	}
	aI = ag
	L = H
	aJ = s
	k = n
H:
	dJ = m.G1
	if dJ == 0 {
		goto I
	}
	aN = aI
	al = L
	am = aJ
J:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(o == 2) != 0 {
		goto K
	}
	aO = aN
L:
	dS = m.G1
	if dS == 0 {
		l = e
		f = aO
		i = al
		g = am
		j = k
		goto a
	}
	O = aO
	an = al
	ao = am
M:
	dT = m.G1
	if dT == 0 {
		goto N
	}
	aq = O
	P = an
	Q = ao
	R = k
g:
	d2 = m.G1
	if d2 == 0 {
		goto O
	}
	cb = aq
P:
	cc = cb
	aT = P
	cd = Q
	aU = R
Q:
	d8 = m.G1
	if d8 == 0 {
		goto R
	}
	ce = cc
	cf = aT
	cg = cd
	ch = aU
S:
	d9 = m.G1
	if d9 == 0 {
		goto T
	}
	aY = ce
	au = cf
	aZ = cg
	a0 = ch
U:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(o == 3) != 0 {
		goto V
	}
	cj = aY
W:
	l = e
	f = cj
	i = au
	g = aZ
	j = a0
a:
	ed = m.G1
	if ed == 0 {
		goto X
	}
	U = l
Y:
	ek = m.G1
	if ek == 0 {
		goto Z
	}
	av = U
aa:
	el = m.G1
	if el == 0 {
		goto ab
	}
	a6 = av
	aw = g
ac:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(o == 4) != 0 {
		goto ad
	}
ae:
	cn = a6
	co = aw
af:
	er = m.G1
	if er == 0 {
		goto ag
	}
	cp = cn
	a7 = co
ah:
	es = m.G1
	if es == 0 {
		goto ai
	}
	ax = c
	ay = cp
aj:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(o == 5) != 0 {
		goto ak
	}
al:
	ew = m.G1
	if ew == 0 {
		goto am
	}
	cq = ax
	cr = ay
	cs = a7
an:
	ex = m.G1
	if ex == 0 {
		goto ao
	}
	a8 = cq
ap:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(o == 6) != 0 {
		goto aq
	}
ar:
	eB = m.G1
	if eB == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 28
	cE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(r)))
	cG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = cF
	e = cL
	a9 = cG
	V = cH
	ba = cI
	s = cJ
	n = cK
	goto o
b:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = z
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(A))) = t
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = y
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 28
	m.StepsLeft = b
	return 0
p:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	o = cS
	goto q
r:
	cU = m.G0
	bb = cU - 96
	m.G0 = bb
	cV = *(*int32)(unsafe.Add(a, _consts[37]))
	W = cV
	d = bb
	goto s
t:
	if W != 0 {
		bv = W
		goto x
	}
	X = d + 28
	goto u
v:
	F = 0
	cY = m.G1
	if cY == 2 {
		goto at
	}
	Z = X
	bd = F
	be = F
	bf = F
au:
	c7 = m.G1
	if c7 == 2 {
		goto av
	}
	bg = F
aw:
	de = m.G1
	if de == 0 {
		goto ax
	}
	bm = F
	ab = bd
	bn = be
	ac = bf
ay:
	di = m.G1
	if di == 0 {
		goto az
	}
	aB = bn
aA:
	dl = m.G1
	bu = 0
	if base.B2i32(dl == bu)|base.B2i32(bg == bu) != 0 {
		goto aB
	}
h:
	dn = m.G1
	if dn == 0 {
		goto aC
	}
i:
	dx = m.G1
	if dx == 1 {
		t = c
		u = e
		v = X
		w = V
		x = s
		y = n
		z = 0
		goto b
	}
	goto w
at:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 16
	c2 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = c3
	bd = c6
	be = c4
	bf = c5
	goto au
aD:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = aC
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ab
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 16
	goto i
av:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bg = dd
	goto aw
ax:
	df = m.G0
	az = df - 16
	m.G0 = az
	bh = *(*int32)(unsafe.Add(a, _consts[38]))
	bi = *(*int32)(unsafe.Add(a, _consts[37]))
	if bi != 0 {
		aa = bi
		goto j
	}
	m.StepsLeft = b - 1
	bj = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bj
	bk = 0
	bl = *(*int32)(unsafe.Add(a, uint32(bj+28)))
	if bl == bk {
		aa = bk
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	aa = dg
j:
	dh = *(*int32)(unsafe.Add(a, uint32(bh+44)))
	bm = base.B2i32(aa != dh)
	ab = az
	bn = aa
	ac = bh
	goto ay
az:
	if bm == 0 {
		goto aE
	}
	bq = *(*int32)(unsafe.Add(a, _consts[37]))
	if bq != 0 {
		aA = bq
		goto k
	}
	m.StepsLeft = b - 1
	br = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = br
	bs = 0
	bt = *(*int32)(unsafe.Add(a, uint32(br+28)))
	if bt == bs {
		aA = bs
		goto k
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bt+12)))
	aA = dk
k:
	aB = aA
	goto aA
aE:
	bo = ac + 48
	dj = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = dj + 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	*(*int32)(unsafe.Add(a, uint32(Z))) = bp
	goto h
aB:
	aC = 0
	m.StepsLeft = b - 1
	Fn11437(m, aB, ac, aC, aC, Z)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto aD
	}
	goto h
aC:
	m.G0 = ab + 16
	goto i
y:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bw
	ae = base.B2i32(c == bw)
	goto z
A:
	if ae != 0 {
		cc = ae
		aT = V
		cd = s
		aU = n
		goto Q
	}
	bx = *(*int32)(unsafe.Add(a, _consts[39]))
	G = bx
	af = base.B2i32(bx == 0)
	goto B
C:
	if af != 0 {
		aq = G
		P = af
		Q = s
		R = n
		goto g
	}
	H = d + 32
	goto D
E:
	m.StepsLeft = b - 1
	dC = Fn9383(m, G, c, H)
	a = m.M
	b = m.StepsLeft
	by = 1
	dD = m.G1
	if dD == by {
		t = c
		u = e
		v = G
		w = H
		x = s
		y = n
		z = by
		goto b
	}
	ag = dC
	goto F
G:
	dF = base.B2i32(ag == 0)
	if ag == 0 {
		aq = dF
		P = H
		Q = s
		R = n
		goto g
	}
	ah = 0
	I = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dG = base.B2i32(I < ah)
	if I < ah {
		aq = I
		P = dG
		Q = ah
		R = n
		goto g
	}
	bz = I & 16777215
	bA = *(*int32)(unsafe.Add(a, _consts[40]))
	if bz < bA {
		goto aF
	}
	aD = ah
aG:
	dI = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	aE = c
	aF = dI
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if K != 0 {
		goto aI
	}
	bB = 0
aJ:
	if bB == 0 {
		goto aK
	}
	bE = 1
	if uint32((J-65)&255) < 26 {
		goto aL
	}
	aG = J
aM:
	if uint32((K-65)&255) < 26 {
		goto aN
	}
	aH = K
aO:
	if aG == aH&255 {
		aE = aE + bE
		aF = aF + bE
		goto aH
	}
	if base.I32_extend8_s(aH) < base.I32_extend8_s(aG) {
		goto aP
	}
	bF = -1
aQ:
	bG = bF
aR:
	aI = I
	L = base.B2i32(bG == 0)
	aJ = aD
	k = bA
	goto H
aF:
	dH = *(*int32)(unsafe.Add(a, uint32(bz<<4)+uint32(_consts[41])))
	aD = dH
	goto aG
aI:
	bB = J
	goto aJ
aK:
	if K&255 != 0 {
		goto aS
	}
	bC = 0
aT:
	if J != 0 {
		goto aU
	}
	bD = bC
aV:
	bG = bD
	goto aR
aS:
	bC = -1
	goto aT
aU:
	bD = 1
	goto aV
aL:
	aG = J | 32
	goto aM
aN:
	aH = K | 32
	goto aO
aP:
	bF = 1
	goto aQ
I:
	if L != 0 {
		O = aI
		an = L
		ao = aJ
		goto M
	}
	if c&3 == 0 {
		C = c
		goto c
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dK == 0 {
		goto aW
	}
	ai = c + 1
	if ai&3 == 0 {
		C = ai
		goto c
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if dL == 0 {
		N = ai
		goto d
	}
	aj = c + 2
	if aj&3 == 0 {
		C = aj
		goto c
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if dM == 0 {
		N = aj
		goto d
	}
	bH = 3
	ak = c + bH
	if ak&bH == 0 {
		C = ak
		goto c
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if dN == 0 {
		N = ak
		goto d
	}
	aK = c + 4
	if aK&3 != 0 {
		N = aK
		goto d
	}
	C = aK
c:
	bI = C - 5
	bJ = C - 4
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = 4
	bL = bI + bK
	aL = bJ + bK
	bM = *(*int32)(unsafe.Add(a, uint32(aL)))
	bN = -2139062144
	if (16843008-bM|bM)&bN == bN {
		bI = bL
		bJ = aL
		goto aX
	}
	bO = bL
	aM = aL
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = 1
	bQ = bO + bP
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if dO != 0 {
		bO = bQ
		aM = aM + bP
		goto aY
	}
	N = bQ
d:
	bR = N - c
aZ:
	if 63 < uint32(bR) {
		goto a0
	}
	bS = 0
	bT = k + 1
	if 256 < bT {
		goto a1
	}
	D = bT
a2:
	bU = base.B2i32(D < 0)
	if D < 0 {
		l = e
		f = D
		i = bU
		g = bS
		j = k
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = D
	aN = D
	al = bU
	am = bS
	goto J
aW:
	bR = 0
	goto aZ
a0:
	l = e
	f = -1
	i = L
	g = 0
	j = k
	goto a
a1:
	D = -2
	goto a2
K:
	m.StepsLeft = b - 1
	dQ = Fn4570(m, 28494652, k, c, e)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		t = c
		u = e
		v = aN
		w = al
		x = am
		y = k
		z = 2
		goto b
	}
	aO = dQ
	goto L
N:
	dU = *(*int32)(unsafe.Add(a, uint32(ao+68)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU&16777215<<4)+uint32(_consts[42])))
	if dV == 0 {
		goto a3
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(ao+71))))
	if dW&1 != 0 {
		l = e
		f = -3
		i = an
		g = 0
		j = k
		goto a
	}
a3:
	bV = 0
	ap = O << 4
	bW = ap + 28494652
	dX = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[42])))
	if dX != 0 {
		l = e
		f = O
		i = an
		g = bV
		j = bW
		goto a
	}
	bX = 8
	p = e + bX
	dY = *(*int32)(unsafe.Add(a, uint32(p)+56))
	ct = *(*int64)(unsafe.Add(a, uint32(p)))
	cu = *(*int64)(unsafe.Add(a, uint32(p)+8))
	cv = *(*int64)(unsafe.Add(a, uint32(p)+16))
	cw = *(*int64)(unsafe.Add(a, uint32(p)+24))
	cx = *(*int64)(unsafe.Add(a, uint32(p)+32))
	cy = *(*int64)(unsafe.Add(a, uint32(p)+40))
	cz = *(*int64)(unsafe.Add(a, uint32(p)+48))
	h = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[41])))
	dZ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(h+56))) = cz
	*(*int64)(unsafe.Add(a, uint32(h+48))) = cy
	*(*int64)(unsafe.Add(a, uint32(h+40))) = cx
	*(*int64)(unsafe.Add(a, uint32(h+32))) = cw
	*(*int64)(unsafe.Add(a, uint32(h+24))) = cv
	*(*int64)(unsafe.Add(a, uint32(h+16))) = cu
	bY = h + bX
	*(*int64)(unsafe.Add(a, uint32(bY))) = ct
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ct
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cu
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cv
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = cw
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = cx
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = cy
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = cz
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = dY
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(h - -64))) = d1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[42]))) = bZ
	l = bZ
	f = O
	i = h
	g = bV
	j = bW
	goto a
O:
	if c&3 == 0 {
		E = c
		goto e
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if d3 == 0 {
		goto a4
	}
	ar = c + 1
	if ar&3 == 0 {
		E = ar
		goto e
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if d4 == 0 {
		S = ar
		goto f
	}
	as = c + 2
	if as&3 == 0 {
		E = as
		goto e
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if d5 == 0 {
		S = as
		goto f
	}
	b0 = 3
	at = c + b0
	if at&b0 == 0 {
		E = at
		goto e
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if d6 == 0 {
		S = at
		goto f
	}
	aP = c + 4
	if aP&3 != 0 {
		S = aP
		goto f
	}
	E = aP
e:
	b1 = E - 5
	b2 = E - 4
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = 4
	b4 = b1 + b3
	aQ = b2 + b3
	b5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	b6 = -2139062144
	if (16843008-b5|b5)&b6 == b6 {
		b1 = b4
		b2 = aQ
		goto a5
	}
	b7 = b4
	aR = aQ
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = 1
	b9 = b7 + b8
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if d7 != 0 {
		b7 = b9
		aR = aR + b8
		goto a6
	}
	S = b9
f:
	aS = S - c
a7:
	ca = base.B2i32(uint32(aS) <= 63)
	if uint32(aS) <= 63 {
		ce = ca
		cf = P
		cg = Q
		ch = R
		goto S
	}
	cb = ca
	goto P
a4:
	aS = 0
	goto a7
R:
	l = e
	f = -1
	i = aT
	g = 1
	j = aU
	goto a
T:
	aV = 1
	aW = *(*int32)(unsafe.Add(a, _consts[40]))
	aX = aW + aV
	ci = base.B2i32(256 < aX)
	if 256 < aX {
		goto a8
	}
	T = aX
a9:
	if T < 0 {
		l = e
		f = T
		i = aW
		g = aV
		j = ci
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = T
	aY = T
	au = aW
	aZ = aV
	a0 = ci
	goto U
a8:
	T = -2
	goto a9
V:
	m.StepsLeft = b - 1
	eb = Fn4570(m, 28494652, au, c, e)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		t = c
		u = e
		v = aY
		w = au
		x = aZ
		y = a0
		z = 3
		goto b
	}
	cj = eb
	goto W
X:
	ee = *(*int32)(unsafe.Add(a, _consts[37]))
	if ee == 0 {
		goto ba
	}
bb:
	U = f + 3
	goto Y
ba:
	q = *(*int32)(unsafe.Add(a, _consts[38]))
	ef = *(*int32)(unsafe.Add(a, uint32(q+184)))
	ck = *(*int32)(unsafe.Add(a, uint32(q+44)))
	if ef != ck {
		goto l
	}
	eg = *(*int32)(unsafe.Add(a, uint32(q+188)))
	eh = *(*int32)(unsafe.Add(a, uint32(q+48)))
	if eg != eh {
		goto l
	}
	m.StepsLeft = b - 1
	Fn10052(m, q, ck)
	a = m.M
	b = m.StepsLeft
l:
	a1 = q + 48
	ei = *(*int32)(unsafe.Add(a, uint32(a1)))
	cl = ei - 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cl
	*(*int32)(unsafe.Add(a, uint32(d+28))) = cl
	ej = *(*int32)(unsafe.Add(a, uint32(a1)))
	if ej == 0 {
		goto bc
	}
bd:
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(q+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, q+40)
	a = m.M
	b = m.StepsLeft
	goto bd
Z:
	switch U {
	case 0:
		cp = U
		a7 = g
		goto ah
	case 1:
		cq = c
		cr = U
		cs = g
		goto an
	default:
	}
	av = base.B2i32(g == 0)
	goto aa
ab:
	if av != 0 {
		cn = av
		co = g
		goto af
	}
	a2 = 0
	em = base.B2i32(f < a2)
	if f < a2 {
		a4 = em
		a5 = a2
		goto m
	}
	a3 = f & 16777215
	en = *(*int32)(unsafe.Add(a, _consts[40]))
	if en <= a3 {
		a4 = a3
		a5 = 0
		goto m
	}
	cm = a3 << 4
	eo = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[41])))
	a4 = cm + 28494660
	a5 = eo
m:
	a6 = a4
	aw = a5
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4571(m, c, aw)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		t = c
		u = a6
		v = f
		w = i
		x = aw
		y = j
		z = 4
		goto b
	}
	goto ae
ag:
	m.G0 = d + 96
	m.StepsLeft = b
	return f
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	et = *(*int32)(unsafe.Add(a, _consts[29]))
	ax = et
	ay = d + 16
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5036(m, ax, 25289522, ay)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		t = ax
		u = ay
		v = f
		w = i
		x = a7
		y = j
		z = 5
		goto b
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(d))) = 256
	ey = *(*int32)(unsafe.Add(a, _consts[43]))
	a8 = ey
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5036(m, a8, 25360291, d)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		t = a8
		u = cr
		v = f
		w = i
		x = cs
		y = j
		z = 6
		goto b
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bi, bj, bk, bl, bm, e, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, c, n, o, y, ak, al, am, an, ao, ap, bx, by, bz, bA, bB int32
	var bC, bD, aq, bE, ar, as, at, g, bF, Q, bG, au, av, z, aw, ax int32
	var bH, R, ay, az, aA, aB, aC, aD, d, j, k, p, aE, S, bI, A int32
	var bJ, aF, aG, bK, bL, q, bM, T, U, bN, V, bO, aH, bP, aI, aJ int32
	var aK, bQ, B, bR, aL, bS, bT, W, i, X, Y, aM, t, bU, C, bV int32
	var aN, aO, D, aP, aQ, aR, bW, E, bX, Z, aS, aT, aa, ab, aU, bY int32
	var F, bZ, ac, b0, b1, r, ad, G, l, aV, ae, H, u, aW, aX, aY int32
	var aZ, a0, a1, b2, I, b3, af, ag, J, a2, K, a3, a4, ah, a5, b4 int32
	var L, b5, a6, ai, a7, b6, N, b7, aj, b8, O, P, s, v, w, b9 int32
	var ca, a8, a9, ba, bb, bc, bd, cb, be, cc, bf, bg, cd, bh, x, ce int32
	var cf, cg, ch, ci, cj, ck, f, cl, cm, cn int32
	h = 0
	bi = m.G1
	if bi == 2 {
		goto d
	}
	c = l0
	n = l1
	o = l2
	y = l3
	ak = h
	al = h
	am = h
	an = h
	ao = h
	ap = h
e:
	bx = m.G1
	if bx == 2 {
		goto f
	}
	aq = h
g:
	bE = m.G1
	if bE == 0 {
		goto h
	}
	at = ak
	g = an
i:
	bF = m.G1
	if bF == 0 {
		goto j
	}
	aB = n
	aC = at
	aD = al
	d = am
	j = ao
	k = ap
k:
	p = aB
	aE = aC
	S = aD
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	if bI == 0 {
		goto m
	}
	A = aE
n:
	bJ = m.G1
	aF = 0
	if base.B2i32(bJ == aF)|base.B2i32(aq == aF) != 0 {
		goto o
	}
	q = S
p:
	bM = m.G1
	if bM == 0 {
		goto q
	}
	U = p
r:
	bN = m.G1
	if bN == 0 {
		aH = U
		goto s
	}
	V = U
t:
	bO = m.G1
	if bO == 0 {
		goto u
	}
v:
	aH = V
s:
	bP = m.G1
	if bP == 0 {
		goto w
	}
	B = aH
x:
	bR = m.G1
	if bR == 0 {
		goto y
	}
	bh = q
z:
	x = bh
a:
	ce = m.G1
	if ce == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 40
	bm = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	br = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bn
	n = bw
	o = bo
	y = bp
	ak = bq
	al = br
	am = bs
	an = bt
	ao = bu
	ap = bv
	goto e
B:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aG
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = k
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 40
	m.StepsLeft = b
	return 0
f:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	aq = bD
	goto g
h:
	ar = m.G0
	as = ar - 16
	m.G0 = as
	at = ar
	g = as
	goto i
j:
	if n == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Q = Fn12689(m, 24)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto D
	}
	if o == 0 {
		goto E
	}
	bG = *(*int32)(unsafe.Add(a, _consts[37]))
	if bG == 0 {
	}
E:
	au = *(*int32)(unsafe.Add(a, uint32(c+8)))
	av = *(*int32)(unsafe.Add(a, _consts[44]))
	z = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if z != 0 {
		goto F
	}
	az = n
	aA = z
G:
	aB = az
	aC = av
	aD = aA
	d = Q
	j = au
	k = av + au
	goto k
C:
	*(*int32)(unsafe.Add(a, _consts[45])) = 6
	x = 0
	goto a
D:
	*(*int32)(unsafe.Add(a, _consts[45])) = 48
	x = 0
	goto a
F:
	aw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(z) <= uint32(aw) {
		goto H
	}
	R = z - aw
	if uint32(n) < uint32(R) {
		goto I
	}
	ay = R
J:
	az = ay
	aA = R
	goto G
H:
	ax = 0
	if o == ax {
		goto K
	}
	bH = *(*int32)(unsafe.Add(a, _consts[37]))
	if bH == 0 {
	}
K:
	m.StepsLeft = b - 1
	Fn12692(m, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[45])) = 6
	x = ax
	goto a
I:
	ay = n
	goto J
m:
	*(*int32)(unsafe.Add(a, _consts[45])) = 0
	A = p * k
	goto n
o:
	aG = 0
	m.StepsLeft = b - 1
	bK = Fn12381(m, aG, A, 3, 131106, -1, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto B
	}
	q = bK
	goto p
q:
	if q != -1 {
		V = p
		goto t
	}
	T = int32(uint32(p) >> 1)
	if T != 0 {
		p = T
		aE = A
		S = q
		goto l
	}
	U = T
	goto r
u:
	if q != 0 {
		B = V
		goto x
	}
	goto v
w:
	aI = *(*int32)(unsafe.Add(a, _consts[45]))
	if aI != 0 {
		goto L
	}
	aJ = 48
M:
	aK = 0
	if o == aK {
		goto N
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[37]))
	if bQ == 0 {
	}
N:
	m.StepsLeft = b - 1
	Fn12692(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[45])) = aJ
	x = aK
	goto a
L:
	aJ = aI
	goto M
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(d+16))) = c
	*(*int32)(unsafe.Add(a, uint32(d+12))) = B
	*(*int32)(unsafe.Add(a, uint32(d+8))) = k
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(d+aL))) = j
	bS = *(*int32)(unsafe.Add(a, uint32(c+aL)))
	bT = *(*int32)(unsafe.Add(a, _consts[46]))
	W = bT
	i = 0
	X = bS
	Y = h
	aM = B
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if W == 0 {
		goto P
	}
	D = W
Q:
	aP = *(*int32)(unsafe.Add(a, _consts[44]))
	aQ = 0
	if D <= aQ {
		goto R
	}
	aR = aQ
S:
	r = D
	ad = D
	G = aP
	l = aR
c:
	aV = 0
	if ad <= aV {
		goto T
	}
	ae = aV
U:
	H = ae + l + t
	u = H + i
	*(*int32)(unsafe.Add(a, uint32(u))) = t + l + i
	aW = u + 8
	*(*int32)(unsafe.Add(a, uint32(aW))) = j
	if r != 0 {
		goto V
	}
	a1 = 12
	b2 = m.G0
	I = b2 - 16
	m.G0 = I
	m.StepsLeft = b - 1
	Fn10150(m, I+a1)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if uint32(g+a1) < uint32(b3) {
		goto W
	}
	af = -1
X:
	*(*int32)(unsafe.Add(a, _consts[46])) = af
	m.G0 = I + 16
	ag = *(*int32)(unsafe.Add(a, _consts[44]))
	J = u + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	K = u + 4
	a3 = 0
	if af <= a3 {
		goto Y
	}
	a4 = a3
Z:
	*(*int32)(unsafe.Add(a, uint32(K))) = i + (t + (l + a4))
	ah = *(*int32)(unsafe.Add(a, _consts[46]))
	if ah != 0 {
		goto aa
	}
	a5 = 12
	b4 = m.G0
	L = b4 - 16
	m.G0 = L
	m.StepsLeft = b - 1
	Fn10150(m, L+a5)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if uint32(g+a5) < uint32(b5) {
		goto ab
	}
	a6 = -1
ac:
	*(*int32)(unsafe.Add(a, _consts[46])) = a6
	m.G0 = L + 16
	ai = *(*int32)(unsafe.Add(a, _consts[46]))
	if ai != 0 {
		goto ad
	}
	a7 = 12
	b6 = m.G0
	N = b6 - 16
	m.G0 = N
	m.StepsLeft = b - 1
	Fn10150(m, N+a7)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if uint32(g+a7) < uint32(b7) {
		goto ae
	}
	aj = -1
af:
	*(*int32)(unsafe.Add(a, _consts[46])) = aj
	m.G0 = N + 16
	b8 = *(*int32)(unsafe.Add(a, _consts[46]))
	O = aj
	P = b8
	s = ag
	v = K
	w = J
b:
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = b9 - s
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	a8 = 0
	if a8 < O {
		goto ag
	}
	a9 = a8 - s
ah:
	*(*int32)(unsafe.Add(a, uint32(v))) = ca + a9
	ba = i + H
	*(*int32)(unsafe.Add(a, uint32(ba+24))) = X
	*(*int32)(unsafe.Add(a, uint32(ba+16))) = c
	bb = i + k
	bc = 1
	bd = aM - bc
	if bd != 0 {
		W = P
		i = bb
		X = u
		Y = Y + bc
		aM = bd
		goto O
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = cb
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	be = c + 12
	cc = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = cc + B
	bf = c + 4
	bg = bb + (H - k)
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	if y != 0 {
		goto ai
	}
aj:
	if o == 0 {
		goto ak
	}
	cd = *(*int32)(unsafe.Add(a, _consts[37]))
	if cd == 0 {
	}
ak:
	bh = d
	goto z
al:
	bW = m.G0
	E = bW - 16
	m.G0 = E
	m.StepsLeft = b - 1
	Fn10150(m, E+12)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(g+8) < uint32(bX) {
		goto am
	}
	Z = -1
an:
	*(*int32)(unsafe.Add(a, _consts[46])) = Z
	m.G0 = E + 16
	aS = *(*int32)(unsafe.Add(a, _consts[44]))
	aT = 0
	if Z <= aT {
		goto ao
	}
	aa = aT
ap:
	ab = *(*int32)(unsafe.Add(a, _consts[46]))
	if ab != 0 {
		goto aq
	}
	aU = 12
	bY = m.G0
	F = bY - 16
	m.G0 = F
	m.StepsLeft = b - 1
	Fn10150(m, F+aU)
	a = m.M
	b = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if uint32(g+aU) < uint32(bZ) {
		goto ar
	}
	ac = -1
as:
	*(*int32)(unsafe.Add(a, _consts[46])) = ac
	m.G0 = F + 16
	b0 = *(*int32)(unsafe.Add(a, _consts[44]))
	b1 = *(*int32)(unsafe.Add(a, _consts[46]))
	r = b1
	ad = ac
	G = b0
	l = aa
	goto c
P:
	bU = m.G0
	C = bU - 16
	m.G0 = C
	m.StepsLeft = b - 1
	Fn10150(m, C+12)
	a = m.M
	b = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if uint32(g+8) < uint32(bV) {
		goto at
	}
	aN = -1
au:
	*(*int32)(unsafe.Add(a, _consts[46])) = aN
	m.G0 = C + 16
	aO = *(*int32)(unsafe.Add(a, _consts[46]))
	if aO == 0 {
		goto al
	}
	D = aO
	goto Q
at:
	aN = 1
	goto au
R:
	aR = aP
	goto S
am:
	Z = 1
	goto an
ao:
	aa = aS
	goto ap
aq:
	r = ab
	ad = ab
	G = aS
	l = aa
	goto c
ar:
	ac = 1
	goto as
T:
	ae = j - G
	goto U
V:
	aX = i + H
	*(*int32)(unsafe.Add(a, uint32(aX+12))) = j
	aY = 0
	if r <= aY {
		goto av
	}
	aZ = aY
aw:
	*(*int32)(unsafe.Add(a, uint32(aX+4))) = l + aZ + t + i
	a0 = ae + (l + (k*Y + t))
	O = r
	P = r
	s = G
	v = a0 + 4
	w = a0 + 12
	goto b
av:
	aZ = j
	goto aw
W:
	af = 1
	goto X
Y:
	a4 = a2
	goto Z
aa:
	O = ah
	P = ah
	s = ag
	v = K
	w = J
	goto b
ab:
	a6 = 1
	goto ac
ad:
	O = ai
	P = ai
	s = ag
	v = K
	w = J
	goto b
ae:
	aj = 1
	goto af
ag:
	a9 = s
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(bf))) = X
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	goto aj
A:
	m.G0 = g + 16
	m.StepsLeft = b
	return x
}
func Fn5726(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c2, c3, c4, c5, c6, e, c7, c8, c9, da, db, dc, dd, de, df int32
	var dg, dh, di, dj, r, s, bw, bx, aC, aD, t, Z, aE, aF, T, k int32
	var l, dk, dl, dm, dn, do, dp, dq, n, dr, ds, by, dt, c, aa, du int32
	var bz, aG, dv, bA, U, dw, dx, dy, dz, dA, ab, dB, dC, dD, dE, ac int32
	var bB, bC, bD, dF, dG, dH, dI, dJ, dK, dL, bE, dM, dN, aH, bF, bG int32
	var bH, bI, bJ, dO, ad, dP, bK, ae, bL, af, dQ, bM, dR, bN, bO, bP int32
	var bQ, bR, dS, aI, aJ, dT, bS, aK, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var ag, d2, d3, d4, d5, d6, d7, aL, d8, bT, aM, bU, aN, aO, bV, d9 int32
	var V, ea, eb, W, ec, ed, bW, ee, ef, eg, eh, bX, ei, bY, ah, bZ int32
	var ej, X, ai, d, h, i, ek, b0, el, em, en, b1, b2, b3, aj, ak int32
	var aP, eo, aQ, ep, eq, er, es, et, u, eu, ev, ew, ex, ey, ez, aR int32
	var aS, aT, al, b4, b5, eA, eB, eC, eD, eE, eF, eG, b6, eH, eI, aU int32
	var b7, aV, aW, eJ, b8, eK, eL, b9, eM, eN, eO, eP, eQ, eR, eS, v int32
	var eT, eU, eV, ca, eW, cb, eX, cc, aX, cd, aY, am, w, x, eY, ce int32
	var o, cf, cg, eZ, ch, p, an, e0, e1, e2, ci, ao, ap, e3, aZ, e4 int32
	var e5, e6, e7, e8, y, e9, fa, fb, fc, fd, fe, a0, a1, a2, aq, cj int32
	var ck, ff, fg, fh, fi, fj, fk, fl, cl, fm, fn, a3, cm, a4, a5, fo int32
	var cn, fp, fq, co, fr, fs, ft, fu, fv, fw, fx, z, fy, fz, fA, cp int32
	var fB, cq, a6, a7, fC, cr, q, ar, fD, fE, fF, cs, as, at, fG, a8 int32
	var fH, fI, fJ, fK, fL, A, fM, fN, fO, fP, fQ, fR, a9, ba, bb, au int32
	var ct, cu, fS, fT, fU, fV, fW, fX, fY, cv, fZ, f0, bc, cw, bd, be int32
	var f1, cx, f2, f3, cy, f4, f5, f6, f7, f8, f9, ga, B, gb, gc, gd int32
	var cz, ge, cA, bf, av, gf, aw, cB, cC, cD, cE, cF, cG, gg, cH, cI int32
	var bg, bh, cJ, gh, cK, cL, cM, bi, ax, bj, bk, cN, cO, gi, gj, cP int32
	var bl, ay, gk, gl, cQ, az, bm, gm, bn, gn, gp, gq, gr, gs, C, gt int32
	var gu, gv, gw, gx, gy, bo, bp, bq, aA, cR, cS, gz, gA, gB, gC, gD int32
	var gE, gF, cT, gG, gH, br, cU, bs, bt, gI, cV, gJ, gK, cW, gL, gM int32
	var gN, gO, gP, gQ, gR, D, gS, gT, gU, cX, gV, cY, gW, gX, cZ, aB int32
	var gY, bu, gZ, g0, g1, j, g2, c0, g3, g4, bv, g5, c1, g6, E, F int32
	var G, H, I, J, K, L, N, O, P, g7, g8, g9, ha, hb, hc, f int32
	var hd, he, hf int32
	var Y, Q, R, S int64
	g = 0
	c2 = m.G1
	if c2 == 2 {
		goto p
	}
	r = l0
	s = l1
	bw = g
	bx = g
	aC = g
	aD = g
	t = g
	Z = g
	aE = g
	aF = g
	T = g
	k = g
	l = g
q:
	dk = m.G1
	if dk == 2 {
		goto r
	}
	n = g
s:
	dr = m.G1
	if dr == 0 {
		goto t
	}
	c = bw
	aa = bx
u:
	du = m.G1
	if aa != 0 {
		goto v
	}
	bz = 1
w:
	aG = 0
	dv = m.G1
	if base.B2i32(dv == aG)|base.B2i32(n == aG) != 0 {
		goto x
	}
	bA = aG
y:
	if bA != 0 {
		goto z
	}
A:
	d6 = m.G1
	if d6 == 0 {
		goto B
	}
	X = aa
	ai = aC
	d = aD
	h = aE
	i = aF
C:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(n == 1) != 0 {
		goto D
	}
E:
	em = m.G1
	if em == 0 {
		goto F
	}
	aj = X
	ak = ai
	aP = Z
G:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(n == 2) != 0 {
		goto H
	}
	cb = aj
I:
	eX = m.G1
	if eX == 0 {
		goto J
	}
	aY = cb
	am = ak
	w = aP
	x = T
K:
	eY = m.G1
	if am != 0 {
		goto L
	}
	ce = 1
M:
	if ce != 0 {
		goto N
	}
	cE = aY
	cF = am
	cG = t
O:
	gg = m.G1
	if gg == 0 {
		goto P
	}
	bg = cE
	bh = cG
	cJ = w
Q:
	gh = m.G1
	if gh == 0 {
		goto R
	}
	cL = bg
	cM = cF
	bi = l
S:
	ax = cL
	bj = cM
	bk = cJ
	cN = x
	cO = k
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = m.G1
	if gi == 0 {
		goto U
	}
	bl = cN
	ay = cO
V:
	gk = m.G1
	if gk == 0 {
		goto W
	}
	az = bk
	bm = bl
X:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(n == 5) != 0 {
		goto Y
	}
	cY = az
Z:
	gW = m.G1
	if gW == 0 {
		goto aa
	}
	cZ = cY
ab:
	aB = cZ
ac:
	gY = m.G1
	if gY == 0 {
		goto ad
	}
c:
	g0 = m.G1
	if g0 == 0 {
		goto ae
	}
af:
	m.StepsLeft = b
	return
p:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 52
	c6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	da = *(*int32)(unsafe.Add(a, uint32(e)+16))
	db = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	de = *(*int32)(unsafe.Add(a, uint32(e)+32))
	df = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dg = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+44))
	di = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = c7
	s = dj
	bw = c8
	bx = c9
	aC = da
	aD = db
	t = dc
	Z = dd
	aE = de
	aF = df
	T = dg
	k = dh
	l = di
	goto q
a:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = P
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = O
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 52
	m.StepsLeft = b
	return
r:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	n = dq
	goto s
t:
	ds = m.G0
	by = ds + -64
	m.G0 = by
	dt = *(*int32)(unsafe.Add(a, _consts[37]))
	c = by
	aa = dt
	goto u
v:
	bz = du
	goto w
x:
	bA = bz
	goto y
z:
	U = 0
	dw = m.G1
	if dw == 2 {
		goto ag
	}
	ac = c
	bB = U
	bC = U
	bD = U
ah:
	dF = m.G1
	if dF == 2 {
		goto ai
	}
	bE = U
aj:
	dM = m.G1
	if dM == 0 {
		goto ak
	}
	bK = U
	ae = bB
	bL = bC
	af = bD
al:
	dQ = m.G1
	if dQ == 0 {
		goto am
	}
	aJ = bL
an:
	dT = m.G1
	bS = 0
	if base.B2i32(dT == bS)|base.B2i32(bE == bS) != 0 {
		goto ao
	}
d:
	dV = m.G1
	if dV == 0 {
		goto ap
	}
e:
	d5 = m.G1
	if d5 == 1 {
		E = aa
		F = aC
		G = aD
		H = t
		I = Z
		J = aE
		K = aF
		L = T
		N = k
		O = l
		P = 0
		goto a
	}
	goto A
ag:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 16
	dA = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(ab)))
	dC = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = dB
	bB = dE
	bC = dC
	bD = dD
	goto ah
aq:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = aK
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ae
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 16
	goto e
ai:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bE = dL
	goto aj
ak:
	dN = m.G0
	aH = dN - 16
	m.G0 = aH
	bF = *(*int32)(unsafe.Add(a, _consts[38]))
	bG = *(*int32)(unsafe.Add(a, _consts[37]))
	if bG != 0 {
		ad = bG
		goto f
	}
	m.StepsLeft = b - 1
	bH = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bH
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	if bJ == bI {
		ad = bI
		goto f
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	ad = dO
f:
	dP = *(*int32)(unsafe.Add(a, uint32(bF+44)))
	bK = base.B2i32(ad != dP)
	ae = aH
	bL = ad
	af = bF
	goto al
am:
	if bK == 0 {
		goto ar
	}
	bO = *(*int32)(unsafe.Add(a, _consts[37]))
	if bO != 0 {
		aI = bO
		goto g
	}
	m.StepsLeft = b - 1
	bP = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bP
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, uint32(bP+28)))
	if bR == bQ {
		aI = bQ
		goto g
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	aI = dS
g:
	aJ = aI
	goto an
ar:
	bM = af + 48
	dR = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = dR + 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	*(*int32)(unsafe.Add(a, uint32(ac))) = bN
	goto d
ao:
	aK = 0
	m.StepsLeft = b - 1
	Fn11437(m, aJ, af, aK, aK, ac)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		goto aq
	}
	goto d
ap:
	m.G0 = ae + 16
	goto e
B:
	d7 = *(*int32)(unsafe.Add(a, _consts[37]))
	if d7 != 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, _consts[38]))
	d8 = *(*int32)(unsafe.Add(a, uint32(aL+184)))
	bT = *(*int32)(unsafe.Add(a, uint32(aL+44)))
	if d8 == bT {
		goto h
	}
	m.StepsLeft = b - 1
	Fn10050(m, aL, bT)
	a = m.M
	b = m.StepsLeft
h:
	aM = c + 8
	bU = *(*int32)(unsafe.Add(a, _consts[37]))
	if bU == 0 {
		goto as
	}
	V = bU
at:
	if V == 0 {
		W = V
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, _consts[47]))
	if ea != 0 {
		W = V
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(V+328)))
	ah = eb
au:
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aM))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	bZ = ah + 16
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(bZ))))
	X = bZ
	ai = ej
	d = c + 24
	h = ah
	i = aM
	goto C
b:
	ec = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if ec == 1 {
		goto av
	}
aw:
	if W == 0 {
		goto ax
	}
	bX = W + 328
ay:
	ei = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = ei
az:
	ah = bY
	goto au
as:
	aN = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	aO = 0
	if aN == aO {
		W = aO
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	if bV == 0 {
		W = aO
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	V = d9
	goto at
av:
	ed = *(*int32)(unsafe.Add(a, _consts[38]))
	bW = ed + 616
	ee = *(*int32)(unsafe.Add(a, uint32(bW)))
	if ee != 0 {
		bX = bW
		goto ay
	}
	goto aw
ax:
	ef = *(*int32)(unsafe.Add(a, _consts[38]))
	eg = *(*int32)(unsafe.Add(a, uint32(ef+32)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg+328)))
	bY = eh
	goto az
D:
	m.StepsLeft = b - 1
	Fn5648(m, h)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	el = m.G1
	if el == b0 {
		E = X
		F = ai
		G = d
		H = t
		I = Z
		J = h
		K = i
		L = T
		N = k
		O = l
		P = b0
		goto a
	}
	goto E
F:
	en = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	b1 = 32
	b2 = en | b1
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(b2)
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = Y
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(ai&b1 == 0))
	b3 = c + 4
	aj = b3
	ak = b3
	aP = b2
	goto G
H:
	aQ = 0
	ep = m.G1
	if ep == 2 {
		goto aA
	}
	aR = 2801
	aS = aj
	aT = 2802
	al = ak
	b4 = aQ
	b5 = aQ
aB:
	eA = m.G1
	if eA == 2 {
		goto aC
	}
	b6 = aQ
aD:
	eH = m.G1
	if eH == 0 {
		goto aE
	}
	aV = b4
	aW = b5
aF:
	eJ = m.G1
	b8 = 0
	if base.B2i32(eJ == b8)|base.B2i32(b6 == b8) != 0 {
		goto aG
	}
	b9 = al
aH:
	eM = m.G1
	if eM == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eW = m.G1
	if eW == 1 {
		E = aj
		F = ak
		G = d
		H = t
		I = aP
		J = h
		K = i
		L = T
		N = k
		O = l
		P = 2
		goto a
	}
	cb = ca
	goto I
aA:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 24
	et = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(u)))
	ev = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(u)+20))
	aR = eu
	aS = ev
	aT = ew
	al = ex
	b4 = ez
	b5 = ey
	goto aB
aJ:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = 0
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aV
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 24
	ca = 0
	goto i
aC:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	b6 = eG
	goto aD
aE:
	eI = m.G0
	aU = eI - 16
	m.G0 = aU
	m.StepsLeft = b - 1
	b7 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = b7
	aV = b7
	aW = aU
	goto aF
aG:
	m.StepsLeft = b - 1
	eK = Fn5253(m, aV, aR, aS, aT, al)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		goto aJ
	}
	b9 = eK
	goto aH
aI:
	m.G0 = aW + 16
	ca = b9
	goto i
J:
	cc = *(*int32)(unsafe.Add(a, _consts[38]))
	aX = cc + 8
	cd = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cd
	am = base.B2i32(cd == aX)
	w = aX
	x = cc
	goto K
L:
	ce = eY
	goto M
N:
	o = aY
	cf = am
	cg = t
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = m.G1
	if eZ == 0 {
		goto aL
	}
	p = cf
	an = cg
aM:
	e0 = m.G1
	if e0 == 0 {
		goto aN
	}
	ao = p
	ap = an
aO:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(n == 3) != 0 {
		goto aP
	}
	cq = ao
aQ:
	a6 = cq
	a7 = ap
j:
	fC = m.G1
	if fC == 0 {
		goto aR
	}
	q = a6
	ar = a7
aS:
	fD = m.G1
	if fD == 0 {
		goto aT
	}
	as = q
	at = ar
aU:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(n == 4) != 0 {
		goto aV
	}
	cA = as
aW:
	bf = cA
	av = at
k:
	gf = m.G1
	if gf == 0 {
		goto aX
	}
	cC = o
	cD = bf
aY:
	cE = cC
	cF = cD
	cG = av
	goto O
aL:
	ch = *(*int32)(unsafe.Add(a, uint32(o+60)))
	p = ch
	an = base.B2i32(ch == 0)
	goto aM
aN:
	if an != 0 {
		a6 = p
		a7 = an
		goto j
	}
	e1 = base.B2i32(p == h)
	if p == h {
		a6 = p
		a7 = e1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = Q
	*(*int64)(unsafe.Add(a, uint32(d))) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	e2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(e2)
	ci = c + 4
	ao = ci
	ap = ci
	goto aO
aP:
	aZ = 0
	e4 = m.G1
	if e4 == 2 {
		goto aZ
	}
	a0 = 2801
	a1 = ao
	a2 = 2802
	aq = ap
	cj = aZ
	ck = aZ
a0:
	ff = m.G1
	if ff == 2 {
		goto a1
	}
	cl = aZ
a2:
	fm = m.G1
	if fm == 0 {
		goto a3
	}
	a4 = cj
	a5 = ck
a4:
	fo = m.G1
	cn = 0
	if base.B2i32(fo == cn)|base.B2i32(cl == cn) != 0 {
		goto a5
	}
	co = aq
a6:
	fr = m.G1
	if fr == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fB = m.G1
	if fB == 1 {
		E = o
		F = ao
		G = d
		H = ap
		I = w
		J = h
		K = i
		L = x
		N = k
		O = l
		P = 3
		goto a
	}
	cq = cp
	goto aQ
aZ:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 24
	e8 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(y)))
	fa = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(y)+20))
	a0 = e9
	a1 = fa
	a2 = fb
	aq = fc
	cj = fe
	ck = fd
	goto a0
a8:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = 0
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = a4
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 24
	cp = 0
	goto l
a1:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	cl = fl
	goto a2
a3:
	fn = m.G0
	a3 = fn - 16
	m.G0 = a3
	m.StepsLeft = b - 1
	cm = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = cm
	a4 = cm
	a5 = a3
	goto a4
a5:
	m.StepsLeft = b - 1
	fp = Fn5253(m, a4, a0, a1, a2, aq)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		goto a8
	}
	co = fp
	goto a6
a7:
	m.G0 = a5 + 16
	cp = co
	goto l
aR:
	cr = *(*int32)(unsafe.Add(a, uint32(o - -64)))
	q = cr
	ar = base.B2i32(cr == 0)
	goto aS
aT:
	if ar != 0 {
		bf = q
		av = ar
		goto k
	}
	fE = base.B2i32(q == h)
	if q == h {
		bf = q
		av = fE
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	R = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = R
	*(*int64)(unsafe.Add(a, uint32(d))) = R
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	fF = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(fF)
	cs = c + 4
	as = cs
	at = cs
	goto aU
aV:
	a8 = 0
	fH = m.G1
	if fH == 2 {
		goto a9
	}
	a9 = 2801
	ba = as
	bb = 2802
	au = at
	ct = a8
	cu = a8
ba:
	fS = m.G1
	if fS == 2 {
		goto bb
	}
	cv = a8
bc:
	fZ = m.G1
	if fZ == 0 {
		goto bd
	}
	bd = ct
	be = cu
be:
	f1 = m.G1
	cx = 0
	if base.B2i32(f1 == cx)|base.B2i32(cv == cx) != 0 {
		goto bf
	}
	cy = au
bg:
	f4 = m.G1
	if f4 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ge = m.G1
	if ge == 1 {
		E = o
		F = as
		G = d
		H = at
		I = w
		J = h
		K = i
		L = x
		N = k
		O = l
		P = 4
		goto a
	}
	cA = cz
	goto aW
a9:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 24
	fL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(A)))
	fN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(A)+20))
	a9 = fM
	ba = fN
	bb = fO
	au = fP
	ct = fR
	cu = fQ
	goto ba
bi:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = 0
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = bd
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 24
	cz = 0
	goto m
bb:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	cv = fY
	goto bc
bd:
	f0 = m.G0
	bc = f0 - 16
	m.G0 = bc
	m.StepsLeft = b - 1
	cw = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = cw
	bd = cw
	be = bc
	goto be
bf:
	m.StepsLeft = b - 1
	f2 = Fn5253(m, bd, a9, ba, bb, au)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		goto bi
	}
	cy = f2
	goto bg
bh:
	m.G0 = be + 16
	cz = cy
	goto m
aX:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	cB = base.B2i32(w != aw)
	if w != aw {
		o = aw
		cf = cB
		cg = av
		goto aK
	}
	cC = aw
	cD = cB
	goto aY
P:
	cH = x + 584
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	bg = base.B2i32(cI == 0)
	bh = cH
	cJ = cI
	goto Q
R:
	if bg != 0 {
		goto c
	}
	cK = 0
	cL = cK
	cM = cK
	bi = x + 580
	goto S
U:
	gj = *(*int32)(unsafe.Add(a, uint32(bi)))
	cP = *(*int32)(unsafe.Add(a, uint32(gj+ax)))
	bl = cP
	ay = base.B2i32(cP == h)
	goto V
W:
	if ay != 0 {
		aB = bk
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	S = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = S
	*(*int64)(unsafe.Add(a, uint32(d))) = S
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	gl = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(gl)
	cQ = c + 4
	az = cQ
	bm = cQ
	goto X
Y:
	bn = 0
	gn = m.G1
	if gn == 2 {
		goto bj
	}
	bo = 2801
	bp = az
	bq = 2802
	aA = bm
	cR = bn
	cS = bn
bk:
	gz = m.G1
	if gz == 2 {
		goto bl
	}
	cT = bn
bm:
	gG = m.G1
	if gG == 0 {
		goto bn
	}
	bs = cR
	bt = cS
bo:
	gI = m.G1
	cV = 0
	if base.B2i32(gI == cV)|base.B2i32(cT == cV) != 0 {
		goto bp
	}
	cW = aA
bq:
	gL = m.G1
	if gL == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gV = m.G1
	if gV == 1 {
		E = ax
		F = bj
		G = d
		H = bh
		I = az
		J = h
		K = i
		L = bm
		N = ay
		O = bi
		P = 5
		goto a
	}
	cY = cX
	goto Z
bj:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 24
	gs = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(C)))
	gu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(C)+16))
	gy = *(*int32)(unsafe.Add(a, uint32(C)+20))
	bo = gt
	bp = gu
	bq = gv
	aA = gw
	cR = gy
	cS = gx
	goto bk
bs:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = 0
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bs
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 24
	cX = 0
	goto n
bl:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	cT = gF
	goto bm
bn:
	gH = m.G0
	br = gH - 16
	m.G0 = br
	m.StepsLeft = b - 1
	cU = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = cU
	bs = cU
	bt = br
	goto bo
bp:
	m.StepsLeft = b - 1
	gJ = Fn5253(m, bs, bo, bp, bq, aA)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		goto bs
	}
	cW = gJ
	goto bq
br:
	m.G0 = bt + 16
	cX = cW
	goto n
aa:
	gX = *(*int32)(unsafe.Add(a, uint32(bh)))
	cZ = gX
	goto ab
ad:
	bu = bj + 1
	gZ = base.B2i32(uint32(bu) < uint32(aB))
	if uint32(bu) < uint32(aB) {
		ax = ax + 12
		bj = bu
		bk = aB
		cN = gZ
		cO = ay
		goto T
	}
	goto c
ae:
	g1 = *(*int32)(unsafe.Add(a, _consts[37]))
	if g1 == 0 {
		goto bt
	}
bu:
	m.G0 = c - -64
	goto af
bt:
	j = *(*int32)(unsafe.Add(a, _consts[38]))
	g2 = *(*int32)(unsafe.Add(a, uint32(j+184)))
	c0 = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if g2 != c0 {
		goto o
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(j+188)))
	g4 = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if g3 != g4 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn10052(m, j, c0)
	a = m.M
	b = m.StepsLeft
o:
	bv = j + 48
	g5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	c1 = g5 - 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = c1
	*(*int32)(unsafe.Add(a, uint32(c))) = c1
	g6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if g6 == 0 {
		goto bv
	}
bw:
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(j+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, j+40)
	a = m.M
	b = m.StepsLeft
	goto bw
}
func Fn5789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var R, dV, dW, dX, dY, dZ, x, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var S, L, g, cl, az, cm, N, O, ab, d9, ea, eb, ec, ed, ee, ef int32
	var w, eg, eh, cn, be, h, ei, ej, ek, bf, co, el, cp, cq, em, cr int32
	var b, aA, en, cs, bg, eo, ep, eq, er, es, ac, et, eu, ev, ew, ex int32
	var ey, T, aB, bh, aC, ct, cu, ez, eA, eB, eC, eD, eE, eF, cv, eG int32
	var eH, cw, aD, j, eI, cx, cy, eJ, cz, bi, bj, bk, eK, cA, eL, eM int32
	var bl, eN, eO, eP, bm, eQ, eR, eS, eT, eU, eV, eW, ad, eX, eY, eZ int32
	var cB, e0, i, e1, aE, e2, aF, aG, aH, e3, bn, e4, e5, e6, e7, e8 int32
	var ae, e9, fa, fb, fc, fd, fe, U, aI, bo, aJ, cC, cD, ff, fg, fh int32
	var fi, fj, fk, fl, cE, fm, fn, cF, aK, k, fo, cG, cH, fp, cI, bp int32
	var bq, br, fq, cJ, fr, fs, bs, ft, fu, fv, bt, fw, fx, fy, fz, fA int32
	var fB, fC, af, fD, fE, fF, cK, cL, fG, bu, fH, aL, as, ag, fI, fJ int32
	var aM, fK, fL, fM, at, fN, aN, fO, bv, au, fP, bw, cM, fQ, fR, bx int32
	var cN, fS, fT, by, cO, fU, fV, cP, aO, bz, bA, cQ, fW, fX, ah, aP int32
	var aQ, fY, bB, fZ, f0, f1, f2, f3, ai, f4, f5, f6, f7, f8, f9, V int32
	var aR, bC, aS, cR, cS, ga, gb, gc, gd, ge, gf, gg, cT, gh, gi, cU int32
	var aT, l, gj, cV, cW, gk, cX, bD, bE, bF, gl, cY, gm, gn, bG, gp int32
	var gq, gr, bH, gs, gt, gu, gv, gw, gx, gy, aj, gz, gA, gB, cZ, gC int32
	var bI, gD, y, r, e, c0, c1, gE, bJ, c2, bK, c3, gF, aU, gG, aV int32
	var gH, gI, c4, gJ, gK, gL, gM, c5, gN, c6, gO, bL, gP, ak, aW, W int32
	var gQ, gR, aX, c7, gS, c8, bM, s, al, X, gT, c9, gU, gV, av, gW int32
	var z, P, A, gX, gY, gZ, da, db, g0, bN, dc, g1, dd, de, g2, df int32
	var c, aY, bO, bP, g3, bQ, g4, g5, g6, g7, g8, am, g9, ha, hb, hc int32
	var hd, he, Y, aZ, bR, a0, dg, dh, hf, hg, hh, hi, hj, hk, hl, di int32
	var hm, hn, dj, a1, n, ho, dk, dl, hp, dm, bS, bT, bU, hq, dn, hr int32
	var hs, bV, ht, hu, hv, bW, hw, hx, hy, hz, hA, hB, hC, an, hD, hE int32
	var hF, do, hG, aw, hH, hI, dp, t, f, p, q, hJ, a2, hK, hL, hM int32
	var hN, hO, a3, hP, hQ, hR, hS, u, dq, dr, ds, hT, hU, hV, hW, hX int32
	var hY, hZ, dt, h0, h1, du, dv, a4, ax, Z, h2, ao, h3, h4, dw, h5 int32
	var h6, h7, bX, h8, h9, ia, ib, ic, id, bY, ie, ig, dx, bZ, ih, ii int32
	var ay, ij, dy, Q, ik, il, im, in, io, ip, iq, a5, ir, is, it, dz int32
	var iu, a6, iv, b0, b1, a7, iw, b2, ix, iy, iz, iA, iB, b3, iC, iD int32
	var iE, a8, dA, dB, iF, iG, iH, iI, iJ, iK, iL, dC, iM, iN, b4, b5 int32
	var b6, iO, dD, iP, iQ, dE, iR, iS, iT, iU, iV, iW, iX, b7, iY, iZ int32
	var i0, dF, i1, ap, i2, b8, b9, i3, ca, cb, i4, i5, dG, a9, cc, cd int32
	var dH, dI, dJ, i6, ce, i7, i8, i9, ja, jb, aq, jc, jd, je, jf, jg int32
	var jh, aa, ba, cf, bb, dK, dL, ji, jj, jk, jl, jm, jn, jo, dM, jp int32
	var jq, dN, bc, o, jr, dO, dP, js, dQ, cg, ch, ci, jt, dR, ju, jv int32
	var cj, jw, jx, jy, ck, jz, jA, jB, jC, jD, jE, jF, ar, jG, jH, jI int32
	var dS, jJ, dT, jK, dU, v, jL, B, C, D, E, F, G, H, I, J int32
	var jM, jN, jO, jP, jQ, jR, K, jS, jT, jU int32
	var bd, jV, jW, jX int64
	R = 0
	dV = m.G1
	if dV == 2 {
		goto A
	}
	S = l0
	L = l1
	g = l2
	cl = R
	az = R
	cm = R
	N = R
	O = R
	ab = R
B:
	d9 = m.G1
	if d9 == 2 {
		goto C
	}
	w = R
D:
	eg = m.G1
	if eg == 0 {
		goto E
	}
	be = cl
	h = cm
F:
	ei = m.G1
	if ei == 0 {
		goto G
	}
	aA = be
H:
	en = m.G1
	cs = 0
	if base.B2i32(en == cs)|base.B2i32(w == cs) != 0 {
		goto I
	}
	i = az
J:
	e1 = m.G1
	if e1 == 0 {
		goto K
	}
	aE = aA
L:
	e2 = m.G1
	if e2 == 0 {
		goto M
	}
	aF = S
	aG = L
	aH = g
N:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(w == 1) != 0 {
		goto O
	}
	bu = aF
P:
	fH = m.G1
	if fH == 0 {
		goto Q
	}
	aL = bu
	as = aG
	ag = aH
R:
	fI = m.G1
	if fI == 0 {
		goto S
	}
	aM = aE
T:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(w == 2) != 0 {
		goto U
	}
	at = ag
V:
	fN = m.G1
	if fN == 0 {
		goto W
	}
	aP = aL
	aQ = at
X:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(w == 3) != 0 {
		goto Y
	}
	bI = aP
Z:
	gD = m.G1
	if gD == 0 {
		goto aa
	}
	y = bI
	r = as
	e = aQ
	c0 = aM
	c1 = i
ab:
	gE = m.G1
	if gE == 0 {
		goto ac
	}
	ak = c0
	aW = c1
	W = ab
ad:
	gQ = m.G1
	if gQ == 0 {
		goto ae
	}
	bM = ak
	s = aW
	al = N
	X = O
af:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(w == 4) != 0 {
		goto ag
	}
	av = bM
ah:
	gW = m.G1
	if gW == 0 {
		goto ai
	}
	aY = av
	bO = al
	bP = X
aj:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(w == 5) != 0 {
		goto ak
	}
	aw = s
al:
	hH = m.G1
	if hH == 0 {
		goto am
	}
	dp = aY
an:
	t = dp
	f = aw
	p = bO
	q = bP
d:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(w == 6) != 0 {
		goto ao
	}
	a6 = t
ap:
	iv = m.G1
	if iv == 0 {
		goto aq
	}
	a7 = e
ar:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(w == 7) != 0 {
		goto as
	}
	ap = a7
at:
	i2 = m.G1
	if i2 == 0 {
		goto au
	}
	a9 = y
	cc = r
	cd = ap
	dH = a6
	dI = p
	dJ = W
av:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(w == 8) != 0 {
		goto aw
	}
	dT = a9
ax:
	jK = m.G1
	if jK != 0 {
		goto ay
	}
	dU = dT + f
az:
	v = dU
c:
	jL = m.G1
	if jL == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 36
	dZ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(x)))
	d1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	d7 = *(*int32)(unsafe.Add(a, uint32(x)+32))
	d8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	S = d0
	L = d8
	g = d1
	cl = d2
	az = d3
	cm = d4
	N = d5
	O = d6
	ab = d7
	goto B
e:
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = J
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 4
	jR = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(K))) = B
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = I
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 36
	m.StepsLeft = d
	return 0
C:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	w = ef
	goto D
E:
	eh = m.G0
	cn = eh - 80
	m.G0 = cn
	be = base.B2i32(g == 0)
	h = cn
	goto F
G:
	if be == 0 {
		goto aB
	}
aC:
	if g == 0 {
		goto i
	}
	if g&3 != 0 {
		goto i
	}
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	co = ek & 31
aD:
	switch co {
	case 0:
		cr = 25320054
		goto j
	case 1:
		goto aE
	case 2:
		goto aF
	case 3:
		goto aG
	case 4:
		goto aH
	case 5:
		goto aI
	case 6:
		goto aJ
	case 7:
		goto aK
	case 8:
		goto aL
	case 9:
		goto aM
	case 10:
		goto aN
	case 11:
		goto aO
	case 12:
		goto aP
	case 13:
		goto aQ
	case 14:
		goto aR
	case 15:
		goto aS
	default:
	case 17:
		goto aT
	case 18:
		goto aU
	case 19:
		goto aV
	case 20:
		goto aW
	case 21:
		goto aX
	case 22:
		goto aY
	case 26:
		goto aZ
	case 28:
		goto a0
	case 29:
		goto a1
	case 30:
		goto a2
	}
	b = 25226791
a:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = b
	aA = h + 32
	goto H
aB:
	ej = base.B2i32(g&3 == 0)
	if g&3 == 0 {
		y = S
		r = L
		e = g
		c0 = ej
		c1 = az
		goto ab
	}
	goto aC
j:
	b = cr
	goto a
a3:
	em = *(*int32)(unsafe.Add(a, uint32(bf<<2)+uint32(_consts[50])))
	cr = em
	goto j
i:
	bf = base.I32_rotl(g, int32(31))
	if base.B2i32(uint32(bf) <= 5)&(int32(base.Ui32(int32(43))>>(uint(bf)%32))&1) != 0 {
		goto a3
	}
	co = g&1 | 20
	goto aD
aP:
	if g == 0 {
		goto a4
	}
	el = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cp = *(*int32)(unsafe.Add(a, uint32(el&-2)))
	if cp != 0 {
		goto a5
	}
	cq = 25327999
a6:
	b = cq
	goto a
a1:
	b = 25320900
	goto a
a2:
	b = 25326554
	goto a
a0:
	b = 25308439
	goto a
aZ:
	b = 25312927
	goto a
aY:
	b = 25318768
	goto a
aX:
	b = 25315441
	goto a
aW:
	b = 25315671
	goto a
aV:
	b = 25319658
	goto a
aU:
	b = 25319289
	goto a
aT:
	b = 25316035
	goto a
aS:
	b = 25316761
	goto a
aR:
	b = 25304426
	goto a
aQ:
	b = 25317523
	goto a
aO:
	b = 25320608
	goto a
aN:
	b = 25315450
	goto a
aM:
	b = 25307402
	goto a
aL:
	b = 25317491
	goto a
aK:
	b = 25304136
	goto a
aJ:
	b = 25312610
	goto a
aI:
	b = 25317903
	goto a
aH:
	b = 25307542
	goto a
aG:
	b = 25320531
	goto a
aF:
	b = 25308383
	goto a
aE:
	b = 25307526
	goto a
a4:
	b = 25327999
	goto a
a5:
	cq = cp
	goto a6
I:
	bg = 0
	eo = m.G1
	if eo == 2 {
		goto a7
	}
	T = S
	aB = L
	bh = 25208578
	aC = aA
	ct = bg
	cu = bg
a8:
	ez = m.G1
	if ez == 2 {
		goto a9
	}
	cv = bg
ba:
	eG = m.G1
	if eG == 0 {
		goto bb
	}
	aD = ct
	j = cu
bc:
	eI = m.G1
	if eI == 0 {
		goto bd
	}
	bj = aB
	bk = aD
be:
	eK = m.G1
	cA = 0
	if base.B2i32(eK == cA)|base.B2i32(cv == cA) != 0 {
		goto bf
	}
	bl = bk
bg:
	eN = m.G1
	if eN == 0 {
		goto bh
	}
bi:
	bm = bl
k:
	eQ = m.G1
	if eQ == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e0 = m.G1
	if e0 == 1 {
		B = S
		C = L
		D = g
		E = aA
		F = az
		G = N
		H = O
		I = ab
		J = 0
		goto e
	}
	i = cB
	goto J
a7:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 24
	es = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(ac)))
	eu = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	T = et
	aB = eu
	bh = ev
	aC = ew
	ct = ey
	cu = ex
	goto a8
bk:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = T
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = bk
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 24
	cB = 0
	goto l
a9:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	cv = eF
	goto ba
bb:
	eH = m.G0
	cw = eH - 32
	m.G0 = cw
	aD = base.B2i32(T == 0)
	j = cw
	goto bc
bd:
	if aD == 0 {
		goto bl
	}
	cy = aD
bm:
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = T
	eJ = 520
	*(*uint16)(unsafe.Add(a, uint32(j)+12)) = uint16(eJ)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 4427
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = cz
	if T != 0 {
		goto bn
	}
	bi = cz
bo:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bi
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bi
	bj = j + 4
	bk = cy
	goto be
bl:
	cx = -1
	if aB <= 0 {
		bm = cx
		goto k
	}
	cy = cx
	goto bm
bn:
	bi = aB - 1
	goto bo
bf:
	m.StepsLeft = d - 1
	eL = Fn9360(m, bj, bh, aC)
	a = m.M
	d = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		goto bk
	}
	bl = eL
	goto bg
bh:
	if T == 0 {
		bm = bl
		goto k
	}
	eO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eP = 0
	*(*uint8)(unsafe.Add(a, uint32(eO))) = uint8(eP)
	goto bi
bj:
	m.G0 = j + 32
	cB = bm
	goto l
K:
	if uint32(L) <= uint32(i) {
		v = i
		goto c
	}
	aE = base.B2i32(g&1 == 0)
	goto L
M:
	if aE != 0 {
		aL = S
		as = L
		ag = g
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = g >> 1
	aF = h + 16
	aG = L - i
	aH = S + i
	goto N
O:
	bn = 0
	e4 = m.G1
	if e4 == 2 {
		goto bp
	}
	U = aH
	aI = aG
	bo = 25284591
	aJ = aF
	cC = bn
	cD = bn
bq:
	ff = m.G1
	if ff == 2 {
		goto br
	}
	cE = bn
bs:
	fm = m.G1
	if fm == 0 {
		goto bt
	}
	aK = cC
	k = cD
bu:
	fo = m.G1
	if fo == 0 {
		goto bv
	}
	bq = aI
	br = aK
bw:
	fq = m.G1
	cJ = 0
	if base.B2i32(fq == cJ)|base.B2i32(cE == cJ) != 0 {
		goto bx
	}
	bs = br
by:
	ft = m.G1
	if ft == 0 {
		goto bz
	}
bA:
	bt = bs
m:
	fw = m.G1
	if fw == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cL = 1
	fG = m.G1
	if fG == cL {
		B = aF
		C = aG
		D = aH
		E = aE
		F = i
		G = N
		H = O
		I = ab
		J = cL
		goto e
	}
	bu = cK
	goto P
bp:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 24
	e8 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	fa = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	U = e9
	aI = fa
	bo = fb
	aJ = fc
	cC = fe
	cD = fd
	goto bq
bC:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = 0
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(af))) = U
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = br
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 24
	cK = 0
	goto n
br:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	cE = fl
	goto bs
bt:
	fn = m.G0
	cF = fn - 32
	m.G0 = cF
	aK = base.B2i32(U == 0)
	k = cF
	goto bu
bv:
	if aK == 0 {
		goto bD
	}
	cH = aK
bE:
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = U
	fp = 520
	*(*uint16)(unsafe.Add(a, uint32(k)+12)) = uint16(fp)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 4427
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = cI
	if U != 0 {
		goto bF
	}
	bp = cI
bG:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bp
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bp
	bq = k + 4
	br = cH
	goto bw
bD:
	cG = -1
	if aI <= 0 {
		bt = cG
		goto m
	}
	cH = cG
	goto bE
bF:
	bp = aI - 1
	goto bG
bx:
	m.StepsLeft = d - 1
	fr = Fn9360(m, bq, bo, aJ)
	a = m.M
	d = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto bC
	}
	bs = fr
	goto by
bz:
	if U == 0 {
		bt = bs
		goto m
	}
	fu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fv = 0
	*(*uint8)(unsafe.Add(a, uint32(fu))) = uint8(fv)
	goto bA
bB:
	m.G0 = k + 32
	cK = bt
	goto n
Q:
	v = bu + i
	goto c
S:
	fJ = base.B2i32(ag&254 != 14)
	if ag&254 != 14 {
		v = i
		goto c
	}
	aM = fJ
	goto T
U:
	m.StepsLeft = d - 1
	fL = Fn9936(m, ag)
	a = m.M
	d = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		B = aL
		C = as
		D = ag
		E = aM
		F = i
		G = N
		H = O
		I = ab
		J = 2
		goto e
	}
	at = fL
	goto V
W:
	aN = 0
	fO = m.G0
	bv = fO - 16
	if 174 < uint32(at) {
		goto bH
	}
	au = at
bI:
	if au == 0 {
		ah = aN
		goto g
	}
	fP = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(fP) <= uint32(au) {
		ah = aN
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = bw
	cM = bw + 20
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bw+16))))
	if fQ&1 == 0 {
		goto bJ
	}
	bx = cM
bK:
	cN = int32(uint32(au) >> 9)
	fS = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(fS) <= uint32(cN) {
		aO = aN
		goto o
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	by = *(*int32)(unsafe.Add(a, uint32(fT+cN<<2)))
	if by == 0 {
		aO = aN
		goto o
	}
	cO = by + 20
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(by+16))))
	if fU&1 == 0 {
		goto bL
	}
	cP = cO
bM:
	aO = cP + au&511<<3 + 8
o:
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = bv + 12
	bz = 0
	if aO == bz {
		ah = bz
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	if bA == 0 {
		ah = bz
		goto g
	}
	cQ = bA + 16
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+1)))
	if fW&32 == 0 {
		ah = cQ
		goto g
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cQ)))
	ah = fX
g:
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	aP = as - i
	aQ = aL + i
	goto X
bH:
	au = int32(uint32(at) >> 4)
	goto bI
bJ:
	fR = *(*int32)(unsafe.Add(a, uint32(cM)))
	bx = fR
	goto bK
bL:
	fV = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = fV
	goto bM
Y:
	bB = 0
	fZ = m.G1
	if fZ == 2 {
		goto bN
	}
	V = aQ
	aR = aP
	bC = 25208532
	aS = h
	cR = bB
	cS = bB
bO:
	ga = m.G1
	if ga == 2 {
		goto bP
	}
	cT = bB
bQ:
	gh = m.G1
	if gh == 0 {
		goto bR
	}
	aT = cR
	l = cS
bS:
	gj = m.G1
	if gj == 0 {
		goto bT
	}
	bE = aR
	bF = aT
bU:
	gl = m.G1
	cY = 0
	if base.B2i32(gl == cY)|base.B2i32(cT == cY) != 0 {
		goto bV
	}
	bG = bF
bW:
	gp = m.G1
	if gp == 0 {
		goto bX
	}
bY:
	bH = bG
p:
	gs = m.G1
	if gs == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gC = m.G1
	if gC == 1 {
		B = aP
		C = as
		D = aQ
		E = aM
		F = i
		G = N
		H = O
		I = ab
		J = 3
		goto e
	}
	bI = cZ
	goto Z
bN:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 24
	f3 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	f5 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	f9 = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	V = f4
	aR = f5
	bC = f6
	aS = f7
	cR = f9
	cS = f8
	goto bO
b0:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = V
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = bF
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 24
	cZ = 0
	goto q
bP:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	cT = gg
	goto bQ
bR:
	gi = m.G0
	cU = gi - 32
	m.G0 = cU
	aT = base.B2i32(V == 0)
	l = cU
	goto bS
bT:
	if aT == 0 {
		goto b1
	}
	cW = aT
b2:
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = V
	gk = 520
	*(*uint16)(unsafe.Add(a, uint32(l)+12)) = uint16(gk)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 4427
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = cX
	if V != 0 {
		goto b3
	}
	bD = cX
b4:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bD
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bD
	bE = l + 4
	bF = cW
	goto bU
b1:
	cV = -1
	if aR <= 0 {
		bH = cV
		goto p
	}
	cW = cV
	goto b2
b3:
	bD = aR - 1
	goto b4
bV:
	m.StepsLeft = d - 1
	gm = Fn9360(m, bE, bC, aS)
	a = m.M
	d = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		goto b0
	}
	bG = gm
	goto bW
bX:
	if V == 0 {
		bH = bG
		goto p
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gr = 0
	*(*uint8)(unsafe.Add(a, uint32(gq))) = uint8(gr)
	goto bY
bZ:
	m.G0 = l + 32
	cZ = bH
	goto q
aa:
	v = bI + i
	goto c
ac:
	bJ = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[37]))
	if c2 == bJ {
		goto b5
	}
	aU = c2
b6:
	if aU != 0 {
		goto b7
	}
b8:
	aV = aU
r:
	gH = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if gH == 1 {
		goto b9
	}
ca:
	if aV == 0 {
		goto cb
	}
	c5 = aV + 328
cc:
	gN = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = gN
cd:
	bL = c6
ce:
	gP = *(*int32)(unsafe.Add(a, uint32(bL+536)))
	ak = bL
	aW = 0
	W = base.B2i32(uint32(e) < uint32(gP))
	goto ad
cf:
	gO = *(*int32)(unsafe.Add(a, uint32(aU+328)))
	bL = gO
	goto ce
b5:
	bK = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = bK
	if bK == 0 {
		aV = bJ
		goto r
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bK+28)))
	if c3 == 0 {
		aV = bJ
		goto r
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c3+12)))
	aU = gF
	goto b6
b7:
	gG = *(*int32)(unsafe.Add(a, _consts[47]))
	if gG == 0 {
		goto cf
	}
	goto b8
b9:
	gI = *(*int32)(unsafe.Add(a, _consts[38]))
	c4 = gI + 616
	gJ = *(*int32)(unsafe.Add(a, uint32(c4)))
	if gJ != 0 {
		c5 = c4
		goto cc
	}
	goto ca
cb:
	gK = *(*int32)(unsafe.Add(a, _consts[38]))
	gL = *(*int32)(unsafe.Add(a, uint32(gK+32)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL+328)))
	c6 = gM
	goto cd
ae:
	if W != 0 {
		t = ak
		f = aW
		p = N
		q = O
		goto d
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ak+540)))
	if uint32(gR) < uint32(e) {
		t = ak
		f = aW
		p = N
		q = O
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ak+524)))
	c7 = 0
	if aX != 0 {
		goto cg
	}
	c8 = c7
ch:
	bM = aX
	s = c7
	al = c8
	X = aX + 8
	goto af
cg:
	gS = *(*int32)(unsafe.Add(a, uint32(aX)))
	c8 = gS
	goto ch
ag:
	c9 = 4
	m.StepsLeft = d - 1
	gU = Fn12648(m, e, X, al, c9, 2799)
	a = m.M
	d = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		B = y
		C = r
		D = e
		E = bM
		F = s
		G = al
		H = X
		I = W
		J = c9
		goto e
	}
	av = gU
	goto ah
ai:
	if av == 0 {
		t = av
		f = s
		p = al
		q = X
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(av)))
	if z == 0 {
		t = z
		f = s
		p = al
		q = X
		goto d
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(z+18))))
	if P == 0 {
		t = z
		f = s
		p = P
		q = X
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if uint32(e) < uint32(A) {
		t = z
		f = s
		p = P
		q = A
		goto d
	}
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(z+16))))
	if uint32(A+P*gX) <= uint32(e) {
		t = z
		f = s
		p = P
		q = A
		goto d
	}
	bd = *(*int64)(unsafe.Add(a, uint32(z+8)))
	gY = base.B2i32(uint64(bd) <= uint64(bd*base.I64_extend_i32_u(e-A)&281474976710655))
	if uint64(bd) <= uint64(bd*base.I64_extend_i32_u(e-A)&281474976710655) {
		t = gY
		f = s
		p = P
		q = A
		goto d
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(e)))
	da = gZ & 31
	if uint32(da) <= 30 {
		goto ci
	}
cj:
	if e == 0 {
		goto s
	}
	if e&3 != 0 {
		goto s
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(e)))
	dc = g0 & 31
ck:
	switch dc {
	case 0:
		df = 25320054
		goto t
	case 1:
		goto cl
	case 2:
		goto cm
	case 3:
		goto cn
	case 4:
		goto co
	case 5:
		goto cp
	case 6:
		goto cq
	case 7:
		goto cr
	case 8:
		goto cs
	case 9:
		goto ct
	case 10:
		goto cu
	case 11:
		goto cv
	case 12:
		goto cw
	case 13:
		goto cx
	case 14:
		goto cy
	case 15:
		goto cz
	default:
	case 17:
		goto cA
	case 18:
		goto cB
	case 19:
		goto cC
	case 20:
		goto cD
	case 21:
		goto cE
	case 22:
		goto cF
	case 26:
		goto cG
	case 28:
		goto cH
	case 29:
		goto cI
	case 30:
		goto cJ
	}
	c = 25226791
b:
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = e
	aY = h - -64
	bO = P
	bP = A
	goto aj
ci:
	db = int32(1) << (uint(da) % 32) & 1610612737
	if db != 0 {
		t = db
		f = s
		p = P
		q = A
		goto d
	}
	goto cj
t:
	c = df
	goto b
cK:
	g2 = *(*int32)(unsafe.Add(a, uint32(bN<<2)+uint32(_consts[50])))
	df = g2
	goto t
s:
	bN = base.I32_rotl(e, int32(31))
	if base.B2i32(uint32(bN) <= 5)&(int32(base.Ui32(int32(43))>>(uint(bN)%32))&1) != 0 {
		goto cK
	}
	dc = e&1 | 20
	goto ck
cw:
	if e == 0 {
		goto cL
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	dd = *(*int32)(unsafe.Add(a, uint32(g1&-2)))
	if dd != 0 {
		goto cM
	}
	de = 25327999
cN:
	c = de
	goto b
cI:
	c = 25320900
	goto b
cJ:
	c = 25326554
	goto b
cH:
	c = 25308439
	goto b
cG:
	c = 25312927
	goto b
cF:
	c = 25318768
	goto b
cE:
	c = 25315441
	goto b
cD:
	c = 25315671
	goto b
cC:
	c = 25319658
	goto b
cB:
	c = 25319289
	goto b
cA:
	c = 25316035
	goto b
cz:
	c = 25316761
	goto b
cy:
	c = 25304426
	goto b
cx:
	c = 25317523
	goto b
cv:
	c = 25320608
	goto b
cu:
	c = 25315450
	goto b
ct:
	c = 25307402
	goto b
cs:
	c = 25317491
	goto b
cr:
	c = 25304136
	goto b
cq:
	c = 25312610
	goto b
cp:
	c = 25317903
	goto b
co:
	c = 25307542
	goto b
cn:
	c = 25320531
	goto b
cm:
	c = 25308383
	goto b
cl:
	c = 25307526
	goto b
cL:
	c = 25327999
	goto b
cM:
	de = dd
	goto cN
ak:
	bQ = 0
	g4 = m.G1
	if g4 == 2 {
		goto cO
	}
	Y = y
	aZ = r
	bR = 25342818
	a0 = aY
	dg = bQ
	dh = bQ
cP:
	hf = m.G1
	if hf == 2 {
		goto cQ
	}
	di = bQ
cR:
	hm = m.G1
	if hm == 0 {
		goto cS
	}
	a1 = dg
	n = dh
cT:
	ho = m.G1
	if ho == 0 {
		goto cU
	}
	bT = aZ
	bU = a1
cV:
	hq = m.G1
	dn = 0
	if base.B2i32(hq == dn)|base.B2i32(di == dn) != 0 {
		goto cW
	}
	bV = bU
cX:
	ht = m.G1
	if ht == 0 {
		goto cY
	}
cZ:
	bW = bV
u:
	hw = m.G1
	if hw == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hG = m.G1
	if hG == 1 {
		B = y
		C = r
		D = e
		E = aY
		F = s
		G = bO
		H = bP
		I = W
		J = 5
		goto e
	}
	aw = do
	goto al
cO:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 24
	g8 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(g8)))
	g9 = *(*int32)(unsafe.Add(a, uint32(am)))
	ha = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(am)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(am)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(am)+16))
	he = *(*int32)(unsafe.Add(a, uint32(am)+20))
	Y = g9
	aZ = ha
	bR = hb
	a0 = hc
	dg = he
	dh = hd
	goto cP
c1:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = 0
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(an))) = Y
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = bU
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 24
	do = 0
	goto v
cQ:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	di = hl
	goto cR
cS:
	hn = m.G0
	dj = hn - 32
	m.G0 = dj
	a1 = base.B2i32(Y == 0)
	n = dj
	goto cT
cU:
	if a1 == 0 {
		goto c2
	}
	dl = a1
c3:
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Y
	hp = 520
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(hp)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 4427
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = dm
	if Y != 0 {
		goto c4
	}
	bS = dm
c5:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bS
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bS
	bT = n + 4
	bU = dl
	goto cV
c2:
	dk = -1
	if aZ <= 0 {
		bW = dk
		goto u
	}
	dl = dk
	goto c3
c4:
	bS = aZ - 1
	goto c5
cW:
	m.StepsLeft = d - 1
	hr = Fn9360(m, bT, bR, a0)
	a = m.M
	d = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		goto c1
	}
	bV = hr
	goto cX
cY:
	if Y == 0 {
		bW = bV
		goto u
	}
	hu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hv = 0
	*(*uint8)(unsafe.Add(a, uint32(hu))) = uint8(hv)
	goto cZ
c0:
	m.G0 = n + 32
	do = bW
	goto v
am:
	hI = base.B2i32(uint32(r) <= uint32(aw))
	if uint32(r) <= uint32(aw) {
		v = aw
		goto c
	}
	dp = hI
	goto an
ao:
	a2 = 0
	hK = m.G1
	if hK == 2 {
		goto c6
	}
	u = e
	dq = a2
	dr = a2
	ds = a2
c7:
	hT = m.G1
	if hT == 2 {
		goto c8
	}
	dt = a2
c9:
	h0 = m.G1
	if h0 == 0 {
		goto da
	}
	a4 = dq
	ax = dr
	Z = ds
db:
	h2 = m.G1
	if h2 == 0 {
		goto dc
	}
	ao = a4
dd:
	h3 = m.G1
	if h3 == 0 {
		goto de
	}
df:
	h4 = m.G1
	dw = 0
	if base.B2i32(h4 == dw)|base.B2i32(dt == dw) != 0 {
		goto dg
	}
dh:
	h6 = m.G1
	if h6 == 0 {
		goto di
	}
dj:
	h7 = m.G1
	if h7 == 0 {
		goto dk
	}
dl:
	id = m.G1
	if id == 0 {
		goto dm
	}
	dx = ao
dn:
	bZ = dx
do:
	ih = m.G1
	if ih == 0 {
		goto dp
	}
	ay = bZ
h:
	ij = m.G1
	if ij != 0 {
		goto dq
	}
	dy = 1
dr:
	Q = dy
f:
	ik = m.G1
	if ik == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iu = m.G1
	if iu == 1 {
		B = y
		C = r
		D = e
		E = t
		F = f
		G = p
		H = q
		I = W
		J = 6
		goto e
	}
	a6 = dz
	goto ap
c6:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 16
	hO = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(a3)))
	hQ = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	u = hP
	dq = hQ
	dr = hS
	ds = hR
	goto c7
dt:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = 0
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 4
	iq = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = u
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ax
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 16
	dz = 0
	goto w
c8:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	dt = hZ
	goto c9
da:
	h1 = m.G0
	du = h1 - 16
	m.G0 = du
	dv = *(*int32)(unsafe.Add(a, uint32(u)))
	a4 = base.B2i32(dv == 0)
	ax = dv
	Z = du
	goto db
dc:
	if a4 != 0 {
		ay = a4
		goto h
	}
	ao = ax & 31
	goto dd
de:
	switch ao {
	case 0, 26, 28, 29, 30:
		ay = ao
		goto h
	case 1:
		goto dl
	case 2:
		goto dj
	default:
		bZ = ao
		goto do
	case 27:
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(Z))) = 27
	goto df
dg:
	m.StepsLeft = d - 1
	Fn5066(m, 25170498, Z)
	a = m.M
	d = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		goto dt
	}
	goto dh
di:
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	bX = 1
	h8 = *(*int32)(unsafe.Add(a, _consts[53]))
	if h8 == u {
		Q = bX
		goto f
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if h9 == 0 {
		ay = bX
		goto h
	}
	if ax&8223 != 8194 {
		goto du
	}
	ia = *(*int32)(unsafe.Add(a, uint32(u+68)))
	ib = *(*int32)(unsafe.Add(a, _consts[54]))
	if ia == ib {
		Q = bX
		goto f
	}
	m.StepsLeft = d - 1
	ic = Fn4383(m, u)
	a = m.M
	d = m.StepsLeft
	Q = ic
	goto f
du:
	Q = 0
	goto f
dm:
	bY = 1
	ie = *(*int32)(unsafe.Add(a, _consts[55]))
	if ie == u {
		Q = bY
		goto f
	}
	ig = *(*int32)(unsafe.Add(a, _consts[54]))
	if ig == u {
		Q = bY
		goto f
	}
	dx = bY
	goto dn
dp:
	ii = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if ii == 0 {
		ay = bZ
		goto h
	}
	Q = 0
	goto f
dq:
	dy = ay
	goto dr
ds:
	m.G0 = Z + 16
	dz = Q
	goto w
aq:
	if a6 != 0 {
		v = f
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if b0 == 0 {
		goto dv
	}
	if b0&-3 == 0 {
		v = f
		goto c
	}
	a7 = b0
	goto ar
dv:
	if uint32(r) <= uint32(f+20) {
		v = f
		goto c
	}
	b1 = y + f
	jV = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b1)+13)) = jV
	jW = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b1)+8)) = jW
	jX = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b1))) = jX
	v = f
	goto c
as:
	b2 = 0
	ix = m.G1
	if ix == 2 {
		goto dw
	}
	a8 = a7
	dA = b2
	dB = b2
dx:
	iF = m.G1
	if iF == 2 {
		goto dy
	}
	dC = b2
dz:
	iM = m.G1
	if iM == 0 {
		goto dA
	}
	b5 = dA
	b6 = dB
dB:
	iO = m.G1
	dD = 0
	if base.B2i32(iO == dD)|base.B2i32(dC == dD) != 0 {
		goto dC
	}
	dE = a8
dD:
	iR = m.G1
	if iR == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	i1 = m.G1
	if i1 == 1 {
		B = y
		C = r
		D = a7
		E = a6
		F = f
		G = p
		H = q
		I = W
		J = 7
		goto e
	}
	ap = dF
	goto at
dw:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 12
	iB = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(b3)))
	iD = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	a8 = iC
	dA = iE
	dB = iD
	goto dx
dF:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = 0
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = a8
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = b5
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 12
	dF = 0
	goto x
dy:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 4
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	dC = iL
	goto dz
dA:
	iN = m.G0
	b4 = iN - 16
	m.G0 = b4
	b5 = b4 + 15
	b6 = b4
	goto dB
dC:
	m.StepsLeft = d - 1
	iP = Fn10553(m, a8, b5)
	a = m.M
	d = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		goto dF
	}
	dE = iP
	goto dD
dE:
	m.G0 = b6 + 16
	dF = dE
	goto x
au:
	if ap == 2 {
		v = f
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	b9 = 0
	i3 = base.B2i32(b9 < b8)
	if b9 < b8 {
		goto dG
	}
	ca = b9
dH:
	cb = ap + 16
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	if i4&32 != 0 {
		goto dI
	}
	dG = cb
dJ:
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = dG
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = ca
	a9 = y + f
	cc = r - f
	cd = h + 48
	dH = cb
	dI = ca
	dJ = i3
	goto av
dG:
	ca = b8
	goto dH
dI:
	i5 = *(*int32)(unsafe.Add(a, uint32(cb)))
	dG = i5
	goto dJ
aw:
	ce = 0
	i7 = m.G1
	if i7 == 2 {
		goto dK
	}
	aa = a9
	ba = cc
	cf = 25377631
	bb = cd
	dK = ce
	dL = ce
dL:
	ji = m.G1
	if ji == 2 {
		goto dM
	}
	dM = ce
dN:
	jp = m.G1
	if jp == 0 {
		goto dO
	}
	bc = dK
	o = dL
dP:
	jr = m.G1
	if jr == 0 {
		goto dQ
	}
	ch = ba
	ci = bc
dR:
	jt = m.G1
	dR = 0
	if base.B2i32(jt == dR)|base.B2i32(dM == dR) != 0 {
		goto dS
	}
	cj = ci
dT:
	jw = m.G1
	if jw == 0 {
		goto dU
	}
dV:
	ck = cj
y:
	jz = m.G1
	if jz == 0 {
		goto dW
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	jJ = m.G1
	if jJ == 1 {
		B = a9
		C = cc
		D = cd
		E = dH
		F = f
		G = dI
		H = q
		I = dJ
		J = 8
		goto e
	}
	dT = dS
	goto ax
dK:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 24
	jb = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(jb)))
	jc = *(*int32)(unsafe.Add(a, uint32(aq)))
	jd = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	je = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	jf = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	jh = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	aa = jc
	ba = jd
	cf = je
	bb = jf
	dK = jh
	dL = jg
	goto dL
dX:
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = 0
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 4
	jF = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aa
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = ci
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 24
	dS = 0
	goto z
dM:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 4
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	dM = jo
	goto dN
dO:
	jq = m.G0
	dN = jq - 32
	m.G0 = dN
	bc = base.B2i32(aa == 0)
	o = dN
	goto dP
dQ:
	if bc == 0 {
		goto dY
	}
	dP = bc
dZ:
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aa
	js = 520
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(js)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 4427
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = dQ
	if aa != 0 {
		goto d0
	}
	cg = dQ
d1:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = cg
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cg
	ch = o + 4
	ci = dP
	goto dR
dY:
	dO = -1
	if ba <= 0 {
		ck = dO
		goto y
	}
	dP = dO
	goto dZ
d0:
	cg = ba - 1
	goto d1
dS:
	m.StepsLeft = d - 1
	ju = Fn9360(m, ch, cf, bb)
	a = m.M
	d = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		goto dX
	}
	cj = ju
	goto dT
dU:
	if aa == 0 {
		ck = cj
		goto y
	}
	jx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jy = 0
	*(*uint8)(unsafe.Add(a, uint32(jx))) = uint8(jy)
	goto dV
dW:
	m.G0 = o + 32
	dS = ck
	goto z
ay:
	dU = f
	goto az
aA:
	m.G0 = h + 80
	m.StepsLeft = d
	return v
}
func Fn5813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, be, bf, bg, bh, bi, w, bj, bk, bl, bm, bn, bo, bp, d, aS int32
	var aT, aL, J, ah, K, bq, br, bs, bt, bu, bv, bw, e, bx, by, aU int32
	var x, ai, c, bz, aV, aW, bA, aj, y, bB, bC, V, bD, aX, bE, bF int32
	var L, bG, bH, bI, ak, al, bJ, aY, bK, bL, W, o, z, p, bM, bN int32
	var am, bO, an, aZ, ao, aM, bP, bQ, aN, aO, bR, a0, A, ap, bS, a1 int32
	var a2, bT, aq, B, bU, bV, X, bW, bX, bY, N, bZ, b0, b1, ar, as int32
	var b2, b3, b4, at, q, O, r, b5, a3, C, au, b6, a4, a5, b7, av int32
	var D, b8, b9, Y, ca, cb, cc, P, cd, ce, cf, aw, ax, cg, ch, ci int32
	var ay, s, Q, t, cj, a6, E, az, ck, a7, a8, cl, aA, F, cm, cn int32
	var Z, co, cp, cq, R, cr, cs, ct, aB, aC, cu, cv, cw, aD, u, S int32
	var v, cx, a9, G, aE, cy, ba, bb, cz, aF, H, cA, cB, aa, cC, cD int32
	var cE, T, cF, cG, cH, aG, aH, cI, cJ, cK, aI, ab, ac, ad, cL, bc int32
	var U, aP, cM, bd, cN, aJ, ae, cO, cP, aK, cQ, cR, cS, af, cT, cU int32
	var cV, aQ, aR, cW, cX, cY, f, g, h, i, j, k, l, n, cZ, c0 int32
	var c1, c2, c3, c4, I, c5, c6, c7 int32
	ag = 0
	be = m.G1
	if be == 2 {
		goto i
	}
	d = l0
	aS = l1
	aT = l2
	aL = l3
	J = ag
	ah = ag
	K = ag
j:
	bq = m.G1
	if bq == 2 {
		goto k
	}
	e = ag
l:
	bx = m.G1
	if bx == 0 {
		goto m
	}
	x = aS
	ai = aT
	c = aL
n:
	bz = m.G1
	if bz == 0 {
		goto o
	}
	aj = ai
	y = ah
p:
	bB = m.G1
	if bB == 0 {
		goto q
	}
	V = aj
r:
	bD = m.G1
	aX = 0
	if base.B2i32(bD == aX)|base.B2i32(e == aX) != 0 {
		goto s
	}
t:
	bF = m.G1
	if bF == 0 {
		W = V
		o = J
		z = y
		p = K
		goto b
	}
	L = V
u:
	bG = m.G1
	if bG == 0 {
		goto v
	}
	ak = J
	al = K
w:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	bL = m.G1
	if bL == 0 {
		goto z
	}
A:
	W = L
	o = ak
	z = y
	p = al
b:
	bM = m.G1
	if bM == 0 {
		goto B
	}
	am = x
C:
	bO = m.G1
	if bO == 0 {
		goto D
	}
	ao = am
	aM = W
E:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
G:
	aN = ao
	aO = aM
h:
	bR = m.G1
	if bR == 0 {
		goto H
	}
	A = aN
	ap = aO
I:
	bS = m.G1
	if bS == 0 {
		goto J
	}
	aq = ap
	B = z
K:
	bU = m.G1
	if bU == 0 {
		goto L
	}
	X = aq
M:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
O:
	bY = m.G1
	if bY == 0 {
		at = X
		q = o
		O = B
		r = p
		goto c
	}
	N = X
P:
	bZ = m.G1
	if bZ == 0 {
		goto Q
	}
	ar = o
	as = p
R:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
T:
	b4 = m.G1
	if b4 == 0 {
		goto U
	}
V:
	at = N
	q = ar
	O = B
	r = as
c:
	b5 = m.G1
	if b5 == 0 {
		goto W
	}
	C = A
	au = at
X:
	b6 = m.G1
	if b6 == 0 {
		goto Y
	}
	av = au
	D = O
Z:
	b8 = m.G1
	if b8 == 0 {
		goto aa
	}
	Y = av
ab:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 5) != 0 {
		goto ac
	}
ad:
	cc = m.G1
	if cc == 0 {
		ay = Y
		s = q
		Q = D
		t = r
		goto d
	}
	P = Y
ae:
	cd = m.G1
	if cd == 0 {
		goto af
	}
	aw = q
	ax = r
ag:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 6) != 0 {
		goto ah
	}
ai:
	ci = m.G1
	if ci == 0 {
		goto aj
	}
ak:
	ay = P
	s = aw
	Q = D
	t = ax
d:
	cj = m.G1
	if cj == 0 {
		goto al
	}
	E = C
	az = ay
am:
	ck = m.G1
	if ck == 0 {
		goto an
	}
	aA = az
	F = Q
ao:
	cm = m.G1
	if cm == 0 {
		goto ap
	}
	Z = aA
aq:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(e == 7) != 0 {
		goto ar
	}
as:
	cq = m.G1
	if cq == 0 {
		aD = Z
		u = s
		S = F
		v = t
		goto e
	}
	R = Z
at:
	cr = m.G1
	if cr == 0 {
		goto au
	}
	aB = s
	aC = t
av:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 8) != 0 {
		goto aw
	}
ax:
	cw = m.G1
	if cw == 0 {
		goto ay
	}
az:
	aD = R
	u = aB
	S = F
	v = aC
e:
	cx = m.G1
	if cx == 0 {
		goto aA
	}
	G = E
	aE = aD
aB:
	cy = m.G1
	if cy == 0 {
		goto aC
	}
	aF = aE
	H = S
aD:
	cA = m.G1
	if cA == 0 {
		goto aE
	}
	aa = aF
aF:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(e == 9) != 0 {
		goto aG
	}
aH:
	cE = m.G1
	if cE == 0 {
		aI = aa
		ab = u
		ac = H
		ad = v
		goto f
	}
	T = aa
aI:
	cF = m.G1
	if cF == 0 {
		goto aJ
	}
	aG = u
	aH = v
aK:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 10) != 0 {
		goto aL
	}
aM:
	cK = m.G1
	if cK == 0 {
		goto aN
	}
aO:
	aI = T
	ab = aG
	ac = H
	ad = aH
f:
	cL = m.G1
	if cL == 0 {
		goto aP
	}
	U = d
	aP = G
aQ:
	cM = m.G1
	if cM == 0 {
		goto aR
	}
	aJ = aP
	ae = aI
aS:
	cO = m.G1
	if cO == 0 {
		goto aT
	}
	aK = aJ
aU:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 11) != 0 {
		goto aV
	}
aW:
	cS = m.G1
	if cS == 0 {
		goto aX
	}
	af = aK
aY:
	cT = m.G1
	if cT == 0 {
		goto aZ
	}
	aQ = c
	aR = ac
a0:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 12) != 0 {
		goto a1
	}
a2:
	cY = m.G1
	if cY == 0 {
		goto a3
	}
g:
	m.StepsLeft = b
	return
i:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 28
	bi = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+24))
	d = bj
	aS = bk
	aT = bl
	aL = bm
	J = bp
	ah = bn
	K = bo
	goto j
a:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = n
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = j
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 28
	m.StepsLeft = b
	return
k:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	e = bw
	goto l
m:
	by = *(*int32)(unsafe.Add(a, uint32(aL)))
	aU = *(*int32)(unsafe.Add(a, uint32(d+4)))
	x = aU
	ai = base.B2i32(aU == 0)
	c = by
	goto n
o:
	if ai != 0 {
		W = ai
		o = J
		z = ah
		p = K
		goto b
	}
	aV = x & 3
	if aV != 0 {
		W = aV
		o = J
		z = ah
		p = K
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bA = *(*int32)(unsafe.Add(a, uint32(aW)))
	aj = bA
	y = aW
	goto p
q:
	if aj != 0 {
		L = aj
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	V = bC
	goto r
s:
	m.StepsLeft = b - 1
	Fn5666(m, V, x)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		f = d
		g = x
		h = V
		i = c
		j = J
		k = y
		l = K
		n = 0
		goto a
	}
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(L+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	ak = bI
	al = bH
	goto w
x:
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32, int32))(m, x, ak)
	a = m.M
	b = m.StepsLeft
	aY = 1
	bK = m.G1
	if bK == aY {
		f = d
		g = x
		h = L
		i = c
		j = ak
		k = y
		l = al
		n = aY
		goto a
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	goto A
B:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d+78))))
	am = base.B2i32(bN&12 != 4)
	goto C
D:
	if am != 0 {
		aN = am
		aO = W
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aZ = base.B2i32(an == 0)
	if an == 0 {
		aN = an
		aO = aZ
		goto h
	}
	ao = an
	aM = aZ
	goto E
F:
	m.StepsLeft = b - 1
	Fn9993(m, ao, 2832, c)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		f = d
		g = ao
		h = aM
		i = c
		j = o
		k = z
		l = p
		n = 2
		goto a
	}
	goto G
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(d+52)))
	A = a0
	ap = base.B2i32(a0 == 0)
	goto I
J:
	if ap != 0 {
		at = ap
		q = o
		O = z
		r = p
		goto c
	}
	a1 = A & 3
	if a1 != 0 {
		at = a1
		q = o
		O = z
		r = p
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bT = *(*int32)(unsafe.Add(a, uint32(a2)))
	aq = bT
	B = a2
	goto K
L:
	if aq != 0 {
		N = aq
		goto P
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	X = bV
	goto M
N:
	m.StepsLeft = b - 1
	Fn5666(m, X, A)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		f = d
		g = A
		h = X
		i = c
		j = o
		k = B
		l = p
		n = 3
		goto a
	}
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(N)))
	ar = b1
	as = b0
	goto R
S:
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32, int32))(m, A, ar)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		f = d
		g = A
		h = N
		i = c
		j = ar
		k = B
		l = as
		n = 4
		goto a
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(B))) = N
	goto V
W:
	a3 = *(*int32)(unsafe.Add(a, uint32(d+56)))
	C = a3
	au = base.B2i32(a3 == 0)
	goto X
Y:
	if au != 0 {
		ay = au
		s = q
		Q = O
		t = r
		goto d
	}
	a4 = C & 3
	if a4 != 0 {
		ay = a4
		s = q
		Q = O
		t = r
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	av = b7
	D = a5
	goto Z
aa:
	if av != 0 {
		P = av
		goto ae
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = b9
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5666(m, Y, C)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		f = d
		g = C
		h = Y
		i = c
		j = q
		k = D
		l = r
		n = 5
		goto a
	}
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(P+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	aw = cf
	ax = ce
	goto ag
ah:
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32, int32))(m, C, aw)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		f = d
		g = C
		h = P
		i = c
		j = aw
		k = D
		l = ax
		n = 6
		goto a
	}
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(D))) = P
	goto ak
al:
	a6 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	E = a6
	az = base.B2i32(a6 == 0)
	goto am
an:
	if az != 0 {
		aD = az
		u = s
		S = Q
		v = t
		goto e
	}
	a7 = E & 3
	if a7 != 0 {
		aD = a7
		u = s
		S = Q
		v = t
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(a8)))
	aA = cl
	F = a8
	goto ao
ap:
	if aA != 0 {
		R = aA
		goto at
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = cn
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5666(m, Z, E)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		f = d
		g = E
		h = Z
		i = c
		j = s
		k = F
		l = t
		n = 7
		goto a
	}
	goto as
au:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(R+4)))
	ct = *(*int32)(unsafe.Add(a, uint32(R)))
	aB = ct
	aC = cs
	goto av
aw:
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32, int32))(m, E, aB)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		f = d
		g = E
		h = R
		i = c
		j = aB
		k = F
		l = aC
		n = 8
		goto a
	}
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(F))) = R
	goto az
aA:
	a9 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	G = a9
	aE = base.B2i32(a9 == 0)
	goto aB
aC:
	if aE != 0 {
		aI = aE
		ab = u
		ac = S
		ad = v
		goto f
	}
	ba = G & 3
	if ba != 0 {
		aI = ba
		ab = u
		ac = S
		ad = v
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cz = *(*int32)(unsafe.Add(a, uint32(bb)))
	aF = cz
	H = bb
	goto aD
aE:
	if aF != 0 {
		T = aF
		goto aI
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = cB
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5666(m, aa, G)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		f = d
		g = G
		h = aa
		i = c
		j = u
		k = H
		l = v
		n = 9
		goto a
	}
	goto aH
aJ:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(T+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(T)))
	aG = cH
	aH = cG
	goto aK
aL:
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32, int32))(m, G, aG)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		f = d
		g = G
		h = T
		i = c
		j = aG
		k = H
		l = aH
		n = 10
		goto a
	}
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(H))) = T
	goto aO
aP:
	bc = *(*int32)(unsafe.Add(a, uint32(d+40)))
	U = bc
	aP = base.B2i32(bc == 0)
	goto aQ
aR:
	if aP != 0 {
		goto g
	}
	if U&3 != 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cN = *(*int32)(unsafe.Add(a, uint32(bd)))
	aJ = cN
	ae = bd
	goto aS
aT:
	if aJ != 0 {
		af = aJ
		goto aY
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = cP
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5666(m, aK, U)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		f = U
		g = aK
		h = ae
		i = c
		j = ab
		k = ac
		l = ad
		n = 11
		goto a
	}
	goto aW
aX:
	m.StepsLeft = b
	return
aZ:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(af+4)))
	cV = *(*int32)(unsafe.Add(a, uint32(af)))
	aQ = cV
	aR = cU
	goto a0
a1:
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32, int32))(m, U, aQ)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		f = U
		g = af
		h = ae
		i = aQ
		j = ab
		k = aR
		l = ad
		n = 12
		goto a
	}
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	goto g
}
func Fn6429(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, cC, cD, cE, cF, cG, D, cH, cI, cJ, cK, cL, cM, d, bB, z int32
	var ah, v, bC, cN, cO, cP, cQ, cR, cS, cT, e, cU, cV, bD, E, A int32
	var cW, ai, P, aT, cX, bE, aU, cY, bF, cZ, c0, aj, bG, ak, p, w int32
	var c1, bH, c2, aV, n, c3, c4, bI, c5, al, c6, c7, am, c8, bJ, an int32
	var aW, Q, B, c9, da, db, R, dc, ao, dd, de, bK, aX, bL, df, dg int32
	var S, ap, dh, T, di, dj, dk, dl, dm, F, dn, do, dp, dq, dr, ds int32
	var aq, ar, as, bM, aY, bN, dt, du, dv, dw, dx, dy, dz, aZ, dA, dB int32
	var bO, at, au, dC, bP, dD, dE, U, dF, dG, bQ, bR, dH, dI, bS, dJ int32
	var av, dK, bT, dL, bU, dM, dN, bV, dO, bW, a0, dP, bX, bY, dQ, dR int32
	var dS, dT, dU, dV, G, dW, dX, dY, bZ, dZ, a1, d0, l, a2, c, d1 int32
	var a3, b0, aw, o, d2, a4, ax, V, a5, d3, b1, d4, d5, d6, a6, W int32
	var b2, b3, d7, b4, d8, H, X, I, d9, b5, ea, eb, ec, ed, ee, a7 int32
	var ef, eg, eh, ay, a8, az, ei, ej, ek, el, em, en, eo, a9, ep, b6 int32
	var eq, er, es, b7, et, eu, b8, ev, ew, ex, ey, ez, eA, ba, eB, eC int32
	var eD, b9, eE, aA, eF, eG, eH, eI, J, bb, x, y, eJ, ca, cb, Y int32
	var eK, eL, eM, Z, eN, aB, eO, eP, cc, bc, cd, eQ, eR, aC, aD, eS int32
	var aa, eT, eU, eV, eW, eX, K, eY, eZ, e0, e1, e2, e3, aE, aF, aG int32
	var ce, bd, cf, e4, e5, e6, e7, e8, e9, fa, be, fb, fc, cg, ch, aH int32
	var fd, ci, fe, ff, ab, fg, fh, cj, ck, fi, fj, cl, fk, aI, fl, fm int32
	var fn, fo, fp, cm, fq, fr, cn, co, fs, ft, fu, fv, fw, fx, L, fy int32
	var fz, fA, fB, fC, q, r, s, t, u, fD, N, ac, ad, ae, af, fE int32
	var fF, fG, cp, bf, bg, bh, bi, fH, fI, aJ, fJ, fK, fL, cq, bj, bk int32
	var bl, aK, fM, fN, aL, fO, fP, fQ, fR, fS, fT, bm, fU, fV, fW, aM int32
	var bn, bo, fX, fY, fZ, f0, f1, f2, f3, bp, f4, cr, f5, f6, bq, f7 int32
	var cs, f8, f9, ct, cu, ga, gb, gc, gd, ge, gf, br, gg, gh, gi, gj int32
	var gk, cv, bs, bt, bu, bv, gl, gm, aN, gn, gp, gq, aO, aP, ag, aQ int32
	var aR, gr, gs, gt, cw, bw, bx, by, bz, gu, gv, aS, gw, gx, gy, cx int32
	var cy, cz, cA, cB, gz, gA, bA, gB, gC, gD, f, g, h, i, j, k int32
	var gE, gF, gG, gH, gI, gJ, O, gK, gL, gM int32
	_ = es
	C = 0
	cC = m.G1
	if cC == 2 {
		goto o
	}
	d = l0
	bB = C
	z = C
	ah = C
	v = C
	bC = C
p:
	cN = m.G1
	if cN == 2 {
		goto q
	}
	e = C
r:
	cU = m.G1
	if cU == 0 {
		goto s
	}
	E = bB
	A = bC
t:
	cW = m.G1
	if cW == 0 {
		goto u
	}
	P = E
	aT = ah
v:
	cX = m.G1
	if P != 0 {
		goto w
	}
	bE = 1
x:
	aU = 0
	cY = m.G1
	if base.B2i32(cY == aU)|base.B2i32(e == aU) != 0 {
		goto y
	}
	bF = aU
z:
	if bF != 0 {
		goto A
	}
B:
	c0 = m.G1
	if c0 == 0 {
		goto C
	}
	ak = P
	p = z
	w = aT
D:
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
	aV = ak
	n = v
F:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
	al = aV
H:
	c6 = m.G1
	if c6 == 0 {
		goto I
	}
	am = al
J:
	c8 = m.G1
	if c8 == 0 {
		goto K
	}
	Q = am
	B = w
L:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 2) != 0 {
		goto M
	}
	R = d
N:
	dc = m.G1
	if dc == 0 {
		goto O
	}
	S = R
	ap = Q
P:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 3) != 0 {
		goto Q
	}
	a1 = ap
R:
	d0 = m.G1
	if d0 == 0 {
		goto S
	}
	l = S
	a2 = a1
	c = B
T:
	d1 = m.G1
	if d1 == 0 {
		goto U
	}
	aw = a2
	o = p
V:
	d2 = m.G1
	if d2 == 0 {
		goto W
	}
	V = aw
	a5 = n
X:
	d3 = m.G1
	if V != 0 {
		goto Y
	}
	b1 = 1
Z:
	if b1 != 0 {
		goto aa
	}
ab:
	d6 = m.G1
	if d6 == 0 {
		goto ac
	}
	H = V
	X = o
	I = a5
ad:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(e == 5) != 0 {
		goto ae
	}
	aA = l
af:
	eF = m.G1
	if eF == 0 {
		goto ag
	}
ah:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 6) != 0 {
		goto ai
	}
aj:
	eI = m.G1
	if eI == 0 {
		q = aA
		r = H
		s = X
		t = c
		u = I
		goto b
	}
	J = aA
	bb = H
	x = X
	y = I
e:
	eJ = m.G1
	if eJ == 0 {
		goto ak
	}
	Y = bb
al:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(e == 7) != 0 {
		goto am
	}
	Z = J
an:
	eN = m.G1
	if eN == 0 {
		goto ao
	}
	aC = Z
	aD = Y
ap:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(e == 8) != 0 {
		goto aq
	}
ar:
	fC = m.G1
	if fC == 0 {
		goto as
	}
at:
	q = aC
	r = aD
	s = x
	t = c
	u = y
b:
	fD = m.G1
	if fD == 0 {
		goto au
	}
	N = q
	ac = r
	ad = s
	ae = t
	af = u
c:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(e == 9) != 0 {
		goto av
	}
aw:
	fG = m.G1
	if fG == 0 {
		goto ax
	}
	cp = N
	bf = ac
	bg = ad
	bh = ae
	bi = af
ay:
	fH = m.G1
	if fH == 0 {
		goto az
	}
	aJ = cp
aA:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(e == 10) != 0 {
		goto aB
	}
aC:
	fL = m.G1
	if fL == 0 {
		goto aD
	}
	cq = aJ
	bj = bf
	bk = bg
	bl = bh
	aK = bi
aE:
	fM = m.G1
	if fM == 0 {
		goto aF
	}
	aL = cq
aG:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(e == 11) != 0 {
		goto aH
	}
aI:
	gk = m.G1
	if gk == 0 {
		goto aJ
	}
	cv = aL
	bs = bj
	bt = bk
	bu = bl
	bv = aK
aK:
	gl = m.G1
	if gl == 0 {
		goto aL
	}
	aN = cv
aM:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(e == 12) != 0 {
		goto aN
	}
aO:
	gq = m.G1
	if gq == 0 {
		goto aP
	}
	aO = aN
	aP = bs
	ag = bt
	aQ = bu
	aR = bv
f:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(e == 13) != 0 {
		goto aQ
	}
aR:
	gt = m.G1
	if gt == 0 {
		goto aS
	}
	cw = aO
	bw = aP
	bx = ag
	by = aQ
	bz = aR
aT:
	gu = m.G1
	if gu == 0 {
		goto aU
	}
	aS = cw
aV:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(e == 14) != 0 {
		goto aW
	}
aX:
	gy = m.G1
	if gy == 0 {
		goto aY
	}
	cx = aS
	cy = bw
	cz = bx
	cA = by
	cB = bz
aZ:
	gz = m.G1
	if gz == 0 {
		goto a0
	}
	bA = cx
a1:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(e == 15) != 0 {
		goto a2
	}
a3:
	gD = m.G1
	if gD == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 24
	cG = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(D)))
	cI = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(D)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = cH
	bB = cM
	z = cI
	ah = cJ
	v = cK
	bC = cL
	goto p
a:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = k
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(O))) = f
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = A
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 24
	m.StepsLeft = b
	return 0
q:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	e = cT
	goto r
s:
	cV = m.G0
	bD = cV - 144
	m.G0 = bD
	E = base.B2i32(d == 0)
	A = bD
	goto t
u:
	if E != 0 {
		N = d
		ac = E
		ad = z
		ae = ah
		af = v
		goto c
	}
	if d&3 != 0 {
		N = d
		ac = E
		ad = z
		ae = ah
		af = v
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai&2048 != 0 {
		N = d
		ac = E
		ad = z
		ae = ai
		af = v
		goto c
	}
	P = base.B2i32(ai&16415 != 16389)
	aT = ai
	goto v
w:
	bE = cX
	goto x
y:
	bF = bE
	goto z
A:
	m.StepsLeft = b - 1
	Fn9517(m, d)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		f = d
		g = P
		h = z
		i = aT
		j = v
		k = 0
		goto a
	}
	goto B
C:
	aj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aj == 0 {
		cp = d
		bf = P
		bg = z
		bh = aj
		bi = v
		goto ay
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	ak = base.B2i32(bG < 0)
	p = bG
	w = aj
	goto D
E:
	if ak != 0 {
		q = d
		r = ak
		s = p
		t = w
		u = v
		goto b
	}
	bH = w + 24
	c2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	aV = bH
	n = c2
	goto F
G:
	m.StepsLeft = b - 1
	c4 = Fn12427(m, p, A)
	a = m.M
	b = m.StepsLeft
	bI = 1
	c5 = m.G1
	if c5 == bI {
		f = d
		g = aV
		h = p
		i = w
		j = n
		k = bI
		goto a
	}
	al = c4
	goto H
I:
	if al < 0 {
		cq = d
		bj = al
		bk = p
		bl = w
		aK = n
		goto aE
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	am = base.B2i32(c7&61440 != 49152)
	goto J
K:
	if am != 0 {
		l = d
		a2 = am
		c = w
		goto T
	}
	bJ = w + 12
	an = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = an & -2
	aW = an & 2
	if aW != 0 {
		q = d
		r = aW
		s = p
		t = an
		u = n
		goto b
	}
	Q = aW
	B = an
	goto L
M:
	m.StepsLeft = b - 1
	da = Fn6308(m, d)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		f = d
		g = Q
		h = p
		i = B
		j = n
		k = 2
		goto a
	}
	R = da
	goto N
O:
	if R == 0 {
		q = R
		r = Q
		s = p
		t = B
		u = n
		goto b
	}
	ao = R + 16
	dd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if dd == 0 {
		q = ao
		r = Q
		s = p
		t = B
		u = n
		goto b
	}
	de = m.G0
	bK = 16
	aX = de - bK
	m.G0 = aX
	m.StepsLeft = b - 1
	bL = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = bL
	df = *(*int32)(unsafe.Add(a, uint32(bL+28)))
	*(*int32)(unsafe.Add(a, uint32(df+144))) = 2
	m.G0 = aX + bK
	dg = *(*int32)(unsafe.Add(a, uint32(ao)))
	S = ao
	ap = dg
	goto P
Q:
	T = 0
	di = m.G1
	if di == 2 {
		goto a5
	}
	aq = ap
	ar = A
	as = T
	bM = T
	aY = T
	bN = T
a6:
	dt = m.G1
	if dt == 2 {
		goto a7
	}
	aZ = T
a8:
	dA = m.G1
	if dA == 0 {
		goto a9
	}
	at = bM
	au = bN
ba:
	dC = m.G1
	bP = 0
	if base.B2i32(dC == bP)|base.B2i32(aZ == bP) != 0 {
		goto bb
	}
	U = as
bc:
	dF = m.G1
	dG = m.G1
	if dG != 0 {
		goto bd
	}
	bQ = base.B2i32(U == 2)
be:
	if bQ != 0 {
		goto bf
	}
	bR = 1
bg:
	if bR == 0 {
		a0 = at
		goto g
	}
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(aZ == 1) != 0 {
		goto bh
	}
	av = aY
bi:
	dK = m.G1
	if dK == 0 {
		goto bj
	}
	bW = at
bk:
	a0 = bW
g:
	dP = m.G1
	if dP == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dZ = m.G1
	if dZ == 1 {
		f = S
		g = ap
		h = p
		i = B
		j = n
		k = 3
		goto a
	}
	a1 = bZ
	goto R
a5:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 24
	dm = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(F)))
	do = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ds = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aq = dn
	ar = ds
	as = do
	bM = dp
	aY = dr
	bN = dq
	goto a6
i:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bY
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aq
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aY
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 24
	bZ = 0
	goto h
a7:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aZ = dz
	goto a8
a9:
	dB = m.G0
	bO = dB - 16
	m.G0 = bO
	at = 0
	au = bO
	goto ba
bb:
	m.StepsLeft = b - 1
	dD = Fn8189(m, aq, as)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		bX = as
		bY = 0
		goto i
	}
	U = dD
	goto bc
bd:
	bQ = aq
	goto be
bf:
	bR = dF
	goto bg
bh:
	m.StepsLeft = b - 1
	dI = Fn5081(m, U, 27855868)
	a = m.M
	b = m.StepsLeft
	bS = 1
	dJ = m.G1
	if dJ == bS {
		bX = U
		bY = bS
		goto i
	}
	av = dI
	goto bi
bj:
	bT = *(*int32)(unsafe.Add(a, uint32(av)))
	if ar != 0 {
		goto bm
	}
bn:
	bU = -1
	if bT == bU {
		goto bo
	}
	m.StepsLeft = b - 1
	bV = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bV
	dO = *(*int32)(unsafe.Add(a, uint32(bV+28)))
	*(*int32)(unsafe.Add(a, uint32(dO+144))) = U
	bW = bT
	goto bk
bm:
	dL = *(*int32)(unsafe.Add(a, uint32(av+4)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = dL
	goto bn
bo:
	dM = *(*int32)(unsafe.Add(a, uint32(av+8)))
	m.StepsLeft = b - 1
	dN = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dN))) = dM
	a0 = bU
	goto g
bl:
	m.G0 = au + 16
	bZ = a0
	goto h
S:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	q = S
	r = a1
	s = p
	t = B
	u = n
	goto b
U:
	a3 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a3 == 0 {
		cv = l
		bs = a2
		bt = a3
		bu = c
		bv = n
		goto aK
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(a3 - -64)))
	aw = base.B2i32(b0 == 0)
	o = b0
	goto V
W:
	if aw != 0 {
		J = l
		bb = aw
		x = o
		y = n
		goto e
	}
	a4 = base.B2i32(l == o)
	if l == o {
		J = l
		bb = a4
		x = o
		y = n
		goto e
	}
	if o&3 != 0 {
		aO = l
		aP = a4
		ag = o
		aQ = c
		aR = n
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if ax&2048 != 0 {
		aO = l
		aP = a4
		ag = o
		aQ = c
		aR = ax
		goto f
	}
	V = base.B2i32(ax&16415 != 16389)
	a5 = ax
	goto X
Y:
	b1 = d3
	goto Z
aa:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(e == 4) != 0 {
		goto bp
	}
bq:
	goto ab
bp:
	m.StepsLeft = b - 1
	Fn9517(m, o)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		f = l
		g = V
		h = o
		i = c
		j = a5
		k = 4
		goto a
	}
	goto bq
ac:
	a6 = o + 12
	W = *(*int32)(unsafe.Add(a, uint32(a6)))
	if W == 0 {
		cw = l
		bw = V
		bx = W
		by = c
		bz = a6
		goto aT
	}
	b2 = 16
	b3 = c + b2
	d7 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(W+b2))) = d7
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = b4
	*(*int32)(unsafe.Add(a, uint32(l+12))) = W
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	d8 = *(*int32)(unsafe.Add(a, _consts[60]))
	H = d8
	X = W
	I = a6
	goto ad
ae:
	b5 = 2
	ea = m.G1
	if ea == b5 {
		goto br
	}
	ay = l
	a8 = H
	az = b5
bs:
	ei = m.G1
	if ei == 2 {
		goto bt
	}
	a9 = 0
bu:
	ep = m.G1
	b6 = 0
	if base.B2i32(ep == b6)|base.B2i32(a9 == b6) != 0 {
		goto bv
	}
bw:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(a9 == 1) != 0 {
		goto bx
	}
by:
	eu = m.G1
	if eu == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eE = m.G1
	if eE == 1 {
		f = l
		g = H
		h = X
		i = c
		j = I
		k = 5
		goto a
	}
	aA = b9
	goto af
br:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 12
	ee = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(a7)))
	eg = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	ay = ef
	a8 = eg
	az = eh
	goto bs
k:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = b8
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ay
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = az
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 12
	b9 = 0
	goto j
bt:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	a9 = eo
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn10658(m, ay)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		b8 = 0
		goto k
	}
	goto bw
bx:
	m.StepsLeft = b - 1
	es = Fn10662(m, ay, a8, az)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	et = m.G1
	if et == b7 {
		b8 = b7
		goto k
	}
	goto by
bz:
	b9 = az
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn6304(m, c, 0)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = aA
		g = H
		h = X
		i = c
		j = I
		k = 6
		goto a
	}
	goto aj
ak:
	ca = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cb = base.B2i32(ca&34 == 2)
	if ca&34 == 2 {
		cx = J
		cy = cb
		cz = x
		cA = c
		cB = y
		goto aZ
	}
	Y = cb
	goto al
am:
	m.StepsLeft = b - 1
	eL = Fn6308(m, J)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		f = J
		g = Y
		h = x
		i = c
		j = y
		k = 7
		goto a
	}
	Z = eL
	goto an
ao:
	if Z == 0 {
		q = Z
		r = Y
		s = x
		t = c
		u = y
		goto b
	}
	aB = Z + 16
	eO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if eO == 0 {
		q = aB
		r = Y
		s = x
		t = c
		u = y
		goto b
	}
	eP = m.G0
	cc = 16
	bc = eP - cc
	m.G0 = bc
	m.StepsLeft = b - 1
	cd = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = cd
	eQ = *(*int32)(unsafe.Add(a, uint32(cd+28)))
	*(*int32)(unsafe.Add(a, uint32(eQ+144))) = 2
	m.G0 = bc + cc
	eR = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = aB
	aD = eR
	goto ap
aq:
	aa = 0
	eT = m.G1
	if eT == 2 {
		goto bA
	}
	aE = aD
	aF = A
	aG = aa
	ce = aa
	bd = aa
	cf = aa
bB:
	e4 = m.G1
	if e4 == 2 {
		goto bC
	}
	be = aa
bD:
	fb = m.G1
	if fb == 0 {
		goto bE
	}
	ch = ce
	aH = cf
bF:
	fd = m.G1
	ci = 0
	if base.B2i32(fd == ci)|base.B2i32(be == ci) != 0 {
		goto bG
	}
	ab = aG
bH:
	fg = m.G1
	fh = m.G1
	if fh != 0 {
		goto bI
	}
	cj = base.B2i32(ab == 2)
bJ:
	if cj != 0 {
		goto bK
	}
	ck = 1
bL:
	if ck == 0 {
		goto d
	}
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(be == 1) != 0 {
		goto bM
	}
	aI = bd
bN:
	fl = m.G1
	if fl == 0 {
		goto bO
	}
d:
	fr = m.G1
	if fr == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fB = m.G1
	if fB == 1 {
		f = aC
		g = aD
		h = x
		i = c
		j = y
		k = 8
		goto a
	}
	goto ar
bA:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 24
	eX = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(K)))
	eZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	e3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aE = eY
	aF = e3
	aG = eZ
	ce = e0
	bd = e2
	cf = e1
	goto bB
m:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = co
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aE
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ch
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bd
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 24
	goto l
bC:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	be = fa
	goto bD
bE:
	fc = m.G0
	cg = fc - 16
	m.G0 = cg
	ch = 0
	aH = cg
	goto bF
bG:
	m.StepsLeft = b - 1
	fe = Fn8189(m, aE, aG)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		cn = aG
		co = 0
		goto m
	}
	ab = fe
	goto bH
bI:
	cj = aE
	goto bJ
bK:
	ck = fg
	goto bL
bM:
	m.StepsLeft = b - 1
	fj = Fn5081(m, ab, 27855868)
	a = m.M
	b = m.StepsLeft
	cl = 1
	fk = m.G1
	if fk == cl {
		cn = ab
		co = cl
		goto m
	}
	aI = fj
	goto bN
bO:
	fm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aF != 0 {
		goto bQ
	}
bR:
	if fm == -1 {
		goto bS
	}
	m.StepsLeft = b - 1
	cm = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = cm
	fq = *(*int32)(unsafe.Add(a, uint32(cm+28)))
	*(*int32)(unsafe.Add(a, uint32(fq+144))) = ab
	goto d
bQ:
	fn = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = fn
	goto bR
bS:
	fo = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	m.StepsLeft = b - 1
	fp = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fp))) = fo
	goto d
bP:
	m.G0 = aH + 16
	goto l
as:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	goto at
au:
	m.G0 = A + 144
	m.StepsLeft = b
	return 2
av:
	m.StepsLeft = b - 1
	Fn5180(m, N)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		f = N
		g = ac
		h = ad
		i = ae
		j = af
		k = 9
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	fI = *(*int32)(unsafe.Add(a, _consts[59]))
	aJ = fI
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5036(m, aJ, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		f = aJ
		g = bf
		h = bg
		i = bh
		j = bi
		k = 10
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	fN = *(*int32)(unsafe.Add(a, _consts[45]))
	aL = fN
	goto aG
aH:
	fP = m.G1
	if fP == 2 {
		goto bT
	}
	aM = 25185222
	bn = aL
	bo = aK
bU:
	fX = m.G1
	if fX == 2 {
		goto bV
	}
	bp = 0
bW:
	f4 = m.G1
	cr = 0
	if base.B2i32(f4 == cr)|base.B2i32(bp == cr) != 0 {
		goto bX
	}
	bq = aM
bY:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(bp == 1) != 0 {
		goto bZ
	}
b0:
	f9 = m.G1
	if f9 == 0 {
		goto b1
	}
b2:
	gj = m.G1
	if gj == 1 {
		f = aL
		g = bj
		h = bk
		i = bl
		j = aK
		k = 11
		goto a
	}
	goto aI
bT:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 12
	fT = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(bm)))
	fV = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	aM = fU
	bn = fV
	bo = fW
	goto bU
n:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = cu
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ct
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = bo
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 12
	goto b2
bV:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	bp = f3
	goto bW
bX:
	m.StepsLeft = b - 1
	f5 = Fn5172(m, aM, bn, bo)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		ct = aM
		cu = 0
		goto n
	}
	bq = f5
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn5210(m, bq)
	a = m.M
	b = m.StepsLeft
	cs = 1
	f8 = m.G1
	if f8 == cs {
		ct = bq
		cu = cs
		goto n
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	gm = *(*int32)(unsafe.Add(a, _consts[59]))
	aN = gm
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5036(m, aN, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		f = aN
		g = bs
		h = bt
		i = bu
		j = bv
		k = 12
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.StepsLeft = b - 1
	Fn5180(m, ag)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		f = aO
		g = aP
		h = ag
		i = aQ
		j = aR
		k = 13
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	gv = *(*int32)(unsafe.Add(a, _consts[59]))
	aS = gv
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn5036(m, aS, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		f = aS
		g = bw
		h = bx
		i = by
		j = bz
		k = 14
		goto a
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	gA = *(*int32)(unsafe.Add(a, _consts[59]))
	bA = gA
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn5036(m, bA, 25252083, 0)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		f = bA
		g = cy
		h = cz
		i = cA
		j = cB
		k = 15
		goto a
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, dn, do, dp, dq, dr, z, ds, dt, du, dv, dw, dx, dy, A, F int32
	var c, b0, b1, aS, b2, dz, dA, dB, dC, dD, dE, dF, f, dG, dH, b3 int32
	var ag, ah, t, dI, dJ, aT, L, b4, b5, N, ai, d, aU, O, dK, dL int32
	var b6, dM, dN, b7, g, dO, aV, dP, aW, aj, b8, aX, P, aY, dQ, b9 int32
	var dR, dS, dT, dU, dV, dW, dX, w, dY, dZ, d0, d1, d2, d3, d4, ca int32
	var d5, cb, d6, d7, d8, cc, d9, ea, cd, ce, eb, ec, ed, ee, ef, eg int32
	var cf, eh, ei, ej, ek, el, cg, ch, em, h, en, eo, Q, ci, ep, eq int32
	var er, aZ, es, cj, et, ak, eu, ev, ck, x, a0, a1, ew, ex, ey, cl int32
	var y, a2, ez, R, eA, eB, eC, eD, cm, eE, eF, cn, al, co, cp, cq int32
	var am, an, S, eG, ao, eH, eI, eJ, eK, eL, ap, eM, eN, eO, eP, B int32
	var cr, cs, ct, eQ, eR, eS, eT, eU, eV, eW, aq, eX, a3, ar, T, a4 int32
	var eY, cu, cv, a5, as, eZ, cw, a6, e0, cx, e1, e2, a7, e3, e4, cy int32
	var e5, cz, cA, cB, at, e6, e7, U, e8, e9, cC, fa, a8, fb, a9, fc int32
	var fd, ba, bb, bc, bd, fe, ff, fg, fh, fi, fj, au, fk, fl, fm, fn int32
	var fo, cD, fp, fq, be, cE, fr, cF, cG, e, C, i, s, fs, bf, V int32
	var ft, cH, fu, fv, fw, G, av, bg, D, aw, fx, cI, fy, W, fz, fA int32
	var fB, bh, fC, cJ, bi, fD, ax, fE, bj, fF, fG, fH, fI, fJ, ay, fK int32
	var fL, fM, fN, j, bk, bl, cK, fO, fP, fQ, fR, fS, fT, fU, X, fV int32
	var Y, fW, fX, az, aA, cL, cM, fY, cN, fZ, f0, f1, cO, H, f2, f3 int32
	var f4, cP, f5, bm, f6, I, Z, f7, f8, f9, cQ, cR, ga, gb, bn, gc int32
	var gd, ge, aB, aC, aD, gf, gg, gh, gi, gj, gk, aE, gl, gm, gn, cS int32
	var gp, cT, bo, aF, gq, cU, gr, gs, gt, gu, gv, bp, gw, gx, gy, u int32
	var v, bq, gz, gA, gB, gC, gD, gE, gF, aG, gG, cV, gH, gI, cW, br int32
	var cX, gJ, cY, gK, bs, cZ, c0, gL, aH, c1, c2, bt, bu, gM, c3, gN int32
	var gO, bv, gP, c4, c5, aI, gQ, gR, gS, gT, aJ, aK, gU, c6, gV, gW int32
	var c7, c8, c9, gX, gY, bw, gZ, g0, g1, bx, by, bz, bA, g2, g3, g4 int32
	var g5, g6, g7, bB, g8, g9, ha, bC, hb, bD, hc, aa, aL, aM, aN, aO int32
	var aP, hd, da, he, hf, hg, hh, hi, bE, hj, hk, hl, aQ, bF, bG, hm int32
	var hn, ho, hp, hq, hr, hs, bH, ht, db, hu, hv, bI, hw, dc, hx, hy int32
	var dd, de, hz, hA, hB, hC, hD, hE, bJ, hF, hG, hH, hI, hJ, ab, ac int32
	var J, ad, ae, af, hK, hL, hM, df, bK, bL, bM, bN, bO, hN, hO, aR int32
	var hP, hQ, hR, bP, bQ, bR, bS, bT, bU, hS, bV, hT, hU, hV, hW, hX int32
	var dg, hY, hZ, dh, di, h0, h1, h2, h3, h4, h5, h6, dj, h7, h8, bW int32
	var dk, bX, bY, h9, dl, ia, ib, ic, id, ie, ig, ih, ii, dm, ij, ik int32
	var il, im, in, io, bZ, ip, iq, ir, k, l, n, o, p, q, r, is int32
	var it, iu, iv, iw, ix, E, iy, iz, iA int32
	_ = eB
	K = 0
	dn = m.G1
	if dn == 2 {
		goto s
	}
	A = l0
	F = l1
	c = l2
	b0 = K
	b1 = K
	aS = K
	b2 = K
t:
	dz = m.G1
	if dz == 2 {
		goto u
	}
	f = K
v:
	dG = m.G1
	if dG == 0 {
		goto w
	}
	ag = b0
	ah = b1
	t = b2
x:
	dI = m.G1
	if dI == 0 {
		goto y
	}
	N = A
	ai = F
	d = ag
	aU = ah
	O = aS
z:
	dK = m.G1
	if dK|ai == 0 {
		g = N >> 1
		goto A
	}
	dL = m.G1
	b6 = 0
	if base.B2i32(dL == b6)|base.B2i32(f == b6) != 0 {
		goto B
	}
	b7 = ai
C:
	g = b7
A:
	dO = m.G1
	if dO != 0 {
		goto D
	}
	aV = d & -3
E:
	dP = m.G1
	if dP == 0 {
		goto F
	}
	aX = aV
	P = aU
	aY = O
G:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 1) != 0 {
		goto H
	}
	h = aX
I:
	en = m.G1
	eo = m.G1
	if eo != 0 {
		goto J
	}
	Q = base.B2i32(h != 2)
K:
	if Q != 0 {
		goto L
	}
	ci = 1
M:
	if ci != 0 {
		goto N
	}
	cj = P
O:
	et = m.G1
	if et == 0 {
		goto P
	}
	x = d
	a0 = cj
	a1 = Q
Q:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(f == 3) != 0 {
		goto R
	}
S:
	ey = m.G1
	if ey == 0 {
		goto T
	}
	y = a0
	a2 = a1
U:
	ez = m.G1
	if ez == 0 {
		goto V
	}
	R = a2
W:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
Y:
	eD = m.G1
	if eD == 0 {
		goto Z
	}
	cp = x
	cq = y
aa:
	am = cp
	an = cq
	S = R
k:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
ac:
	fo = m.G1
	if fo == 0 {
		goto ad
	}
	cF = am
	cG = an
ae:
	e = h
	C = cF
	i = cG
	s = S
b:
	fs = m.G1
	if fs == 0 {
		goto af
	}
	V = C
ag:
	ft = m.G1
	if V != 0 {
		goto ah
	}
	cH = 1
ai:
	if cH != 0 {
		goto aj
	}
ak:
	fw = m.G1
	if fw == 0 {
		goto al
	}
	bg = g
	D = c
	aw = V
am:
	fx = m.G1
	if fx == 0 {
		goto an
	}
	W = bg
ao:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(f == 7) != 0 {
		goto ap
	}
	bh = aw
aq:
	fC = m.G1
	if fC == 0 {
		bo = W
		aF = bh
		goto ar
	}
	cJ = W
	bi = bh
as:
	fD = m.G1
	if fD != 0 {
		goto at
	}
	ax = t + 20
au:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(f == 8) != 0 {
		goto av
	}
	cT = bi
aw:
	bo = ax
	aF = cT
ar:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(f == 9) != 0 {
		goto ax
	}
	bD = e
ay:
	hc = m.G1
	if hc == 0 {
		goto az
	}
	aa = bD
	aL = bo
	aM = D
	aN = aF
	aO = i
	aP = s
l:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(f == 10) != 0 {
		goto aA
	}
aB:
	hJ = m.G1
	if hJ == 0 {
		goto aC
	}
	ab = aa
	ac = aL
	J = aM
	ad = aN
	ae = aO
	af = aP
d:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(f == 11) != 0 {
		goto aD
	}
aE:
	hM = m.G1
	if hM == 0 {
		goto aF
	}
	df = ab
	bK = ac
	bL = J
	bM = ad
	bN = ae
	bO = af
aG:
	hN = m.G1
	if hN == 0 {
		goto aH
	}
	aR = df
aI:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(f == 12) != 0 {
		goto aJ
	}
aK:
	hR = m.G1
	if hR == 0 {
		goto aL
	}
	bP = aR
	bQ = bK
	bR = bL
	bS = bM
	bT = bN
	bU = bO
aM:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(f == 13) != 0 {
		goto aN
	}
aO:
	in = m.G1
	if in == 0 {
		goto aP
	}
	bZ = bP
aQ:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(f == 14) != 0 {
		goto aR
	}
aS:
	ir = m.G1
	if ir == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 28
	dr = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(z)))
	dt = *(*int32)(unsafe.Add(a, uint32(z)+8))
	du = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dy = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = ds
	F = dy
	c = dt
	b0 = du
	b1 = dv
	aS = dw
	b2 = dx
	goto t
a:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = r
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = t
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 28
	m.StepsLeft = b
	return 0
u:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	f = dF
	goto v
w:
	dH = m.G0
	b3 = dH - 32
	m.G0 = b3
	ag = base.B2i32(A <= 0)
	ah = 1
	t = b3
	goto x
y:
	if ag != 0 {
		aa = A
		aL = F
		aM = c
		aN = ag
		aO = ah
		aP = aS
		goto l
	}
	if A != 1 {
		goto aU
	}
	aT = 2
	L = ah
aV:
	b4 = base.B2i32(L == 0)
	if L == 0 {
		aa = A
		aL = F
		aM = c
		aN = aT
		aO = L
		aP = b4
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(F)))
	N = b5
	ai = base.B2i32(b5&1 == 0)
	d = aT
	aU = L
	O = b4
	goto z
aU:
	dJ = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aT = dJ
	L = base.B2i32(A == 2)
	goto aV
B:
	m.StepsLeft = b - 1
	dM = Fn7407(m, N)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		k = N
		l = ai
		n = c
		o = d
		p = aU
		q = O
		r = 0
		goto a
	}
	b7 = dM
	goto C
D:
	aV = N
	goto E
F:
	if aV == 0 {
		goto aW
	}
	aW = 1
	if d&aW != 0 {
		goto aX
	}
	aj = 6
	b8 = base.B2i32(d == aj)
	if d == aj {
		e = aj
		C = d
		i = aW
		s = b8
		goto b
	}
	aX = aj
	P = aW
	aY = b8
	goto G
aW:
	e = d
	C = d
	i = 0
	s = O
	goto b
aX:
	e = d
	C = d
	i = d >> 1
	s = O
	goto b
H:
	b9 = 0
	dR = m.G1
	if dR == 2 {
		goto aY
	}
	w = d
aZ:
	dY = m.G1
	if dY == 2 {
		goto a0
	}
	ca = b9
a1:
	d5 = m.G1
	if d5 != 0 {
		goto a2
	}
	cb = base.B2i32(w == 0)
a3:
	d6 = m.G1
	if d6 == 0 {
		goto a4
	}
a5:
	d8 = m.G1
	cc = 0
	if base.B2i32(d8 == cc)|base.B2i32(ca == cc) != 0 {
		goto a6
	}
	cd = w
a7:
	ce = cd
a8:
	eb = m.G1
	if eb == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ch = 1
	em = m.G1
	if em == ch {
		k = aX
		l = g
		n = c
		o = d
		p = P
		q = aY
		r = ch
		goto a
	}
	h = cg
	goto I
aY:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	w = dX
	goto aZ
ba:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	cf = 4
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + cf
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = w
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + cf
	cg = 0
	goto m
a0:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	ca = d4
	goto a1
a2:
	cb = b9
	goto a3
a4:
	if cb != 0 {
		goto n
	}
	if w&3 != 0 {
		goto n
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if d7&31 == 5 {
		ce = w
		goto a8
	}
n:
	goto a5
a6:
	m.StepsLeft = b - 1
	d9 = Fn7625(m, w, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto ba
	}
	cd = d9
	goto a7
a9:
	cg = ce
	goto m
J:
	Q = aY
	goto K
L:
	ci = en
	goto M
N:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(f == 2) != 0 {
		goto bb
	}
	aZ = P
bc:
	es = m.G1
	if es == 0 {
		goto bd
	}
	cj = aZ
	goto O
bb:
	m.StepsLeft = b - 1
	eq = Fn7407(m, d)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		k = h
		l = g
		n = c
		o = d
		p = P
		q = Q
		r = 2
		goto a
	}
	aZ = eq
	goto bc
bd:
	e = d
	C = d
	i = aZ
	s = Q
	goto b
P:
	ak = g - 1
	eu = base.B2i32(3 < uint32(ak))
	if 3 < uint32(ak) {
		goto be
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[61])))
	ck = ev
bf:
	x = ck
	a0 = ak
	a1 = eu
	goto Q
be:
	ck = 256
	goto bf
R:
	m.StepsLeft = b - 1
	Fn9517(m, h)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		k = h
		l = g
		n = c
		o = x
		p = a0
		q = a1
		r = 3
		goto a
	}
	goto S
T:
	cl = *(*int32)(unsafe.Add(a, uint32(h+12)))
	y = cl
	a2 = base.B2i32(cl <= x)
	goto U
V:
	if a2 != 0 {
		R = x + 1
		goto W
	}
	am = x
	an = y
	S = y
	goto k
X:
	m.StepsLeft = b - 1
	eB = Fn9476(m, h, R)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		k = h
		l = g
		n = c
		o = x
		p = y
		q = R
		r = 4
		goto a
	}
	goto Y
Z:
	cm = h + 16
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if eE&32 != 0 {
		goto bg
	}
	cn = cm
bh:
	al = x - y
	if al == 0 {
		am = al
		an = y
		S = R
		goto k
	}
	co = cn + y
	base.MemoryFill(m, co, int32(0), al)
	cp = al
	cq = co
	goto aa
bg:
	eF = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = eF
	goto bh
ab:
	ao = 0
	eH = m.G1
	if eH == 2 {
		goto bi
	}
	B = h
	cr = ao
	cs = ao
	ct = ao
bj:
	eQ = m.G1
	if eQ == 2 {
		goto bk
	}
	aq = ao
bl:
	eX = m.G1
	if eX == 0 {
		goto bm
	}
	ar = cr
	T = cs
	a4 = ct
bn:
	eY = m.G1
	if eY == 0 {
		goto bo
	}
	a5 = ar
	as = a4
bp:
	eZ = m.G1
	if as != 0 {
		goto bq
	}
	cw = 1
br:
	a6 = 0
	e0 = m.G1
	if base.B2i32(e0 == a6)|base.B2i32(aq == a6) != 0 {
		goto bs
	}
	cx = a6
bt:
	if cx != 0 {
		goto bu
	}
	a7 = a5
bv:
	e3 = m.G1
	if e3 == 0 {
		goto bw
	}
	cz = a7
	cA = as
bx:
	cB = cz
	at = cA
by:
	e6 = m.G1
	if e6 == 0 {
		goto bz
	}
	U = cB
bA:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(aq == 1) != 0 {
		goto bB
	}
	a8 = T
bC:
	fb = m.G1
	if fb != 0 {
		goto bD
	}
	a9 = a8 - U
bE:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(aq == 2) != 0 {
		goto bF
	}
e:
	fn = m.G1
	if fn == 1 {
		k = h
		l = g
		n = c
		o = am
		p = an
		q = S
		r = 5
		goto a
	}
	goto ac
bi:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 16
	eL = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(ap)))
	eN = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	B = eM
	cr = eP
	cs = eN
	ct = eO
	goto bj
f:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = bd
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(au))) = B
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bc
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 16
	goto e
bk:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	aq = eW
	goto bl
bm:
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if a3&8192 != 0 {
		goto e
	}
	ar = a3
	T = base.B2i32(uint32(a3&532676608) < 12582912)
	a4 = 1
	goto bn
bo:
	if T != 0 {
		cB = ar
		at = a4
		goto by
	}
	cu = 127
	cv = int32(uint32(ar)>>22) & cu
	a5 = cv
	as = base.B2i32(cv != cu)
	goto bp
bq:
	cw = eZ
	goto br
bs:
	cx = cw
	goto bt
bu:
	m.StepsLeft = b - 1
	e1 = Fn4561(m, B)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		ba = a5
		bb = T
		bc = as
		bd = 0
		goto f
	}
	a7 = e1
	goto bv
bw:
	m.StepsLeft = b - 1
	e4 = Fn4568(m, a7)
	a = m.M
	b = m.StepsLeft
	cy = e4 + 12
	e5 = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = cy
	cA = e5
	goto bx
bz:
	e7 = *(*int32)(unsafe.Add(a, uint32(B+12)))
	U = e7
	goto bA
bB:
	m.StepsLeft = b - 1
	e9 = Fn9468(m, B)
	a = m.M
	b = m.StepsLeft
	cC = 1
	fa = m.G1
	if fa == cC {
		ba = U
		bb = T
		bc = at
		bd = cC
		goto f
	}
	a8 = e9
	goto bC
bD:
	a9 = a8
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn9463(m, B, U, a9, at)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		ba = U
		bb = a9
		bc = at
		bd = 2
		goto f
	}
	goto e
ad:
	cD = h + 16
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if fp&32 != 0 {
		goto bG
	}
	be = cD
bH:
	cE = be + S - 1
	fr = 17
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(fr)
	cF = cE
	cG = be
	goto ae
bG:
	fq = *(*int32)(unsafe.Add(a, uint32(cD)))
	be = fq
	goto bH
af:
	if c == 0 {
		ab = e
		ac = g
		J = c
		ad = C
		ae = i
		af = s
		goto d
	}
	if c&3 != 0 {
		ab = e
		ac = g
		J = c
		ad = C
		ae = i
		af = s
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf&2048 != 0 {
		ab = e
		ac = g
		J = c
		ad = bf
		ae = i
		af = s
		goto d
	}
	V = base.B2i32(bf&16415 != 16389)
	goto ag
ah:
	cH = ft
	goto ai
aj:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(f == 6) != 0 {
		goto bI
	}
bJ:
	goto ak
bI:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		k = e
		l = g
		n = c
		o = V
		p = i
		q = s
		r = 6
		goto a
	}
	goto bJ
al:
	G = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if G == 0 {
		df = e
		bK = g
		bL = G
		bM = V
		bN = i
		bO = s
		goto aG
	}
	av = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if av < 0 {
		bP = e
		bQ = g
		bR = G
		bS = av
		bT = i
		bU = s
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 3281
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = t + 8
	bg = base.B2i32(e == 0)
	D = G
	aw = av
	goto am
an:
	if bg != 0 {
		goto o
	}
	if e&3 != 0 {
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	fy = base.B2i32(cI&31 == 5)
	if cI&31 == 5 {
		cJ = fy
		bi = aw
		goto as
	}
o:
	W = t + 8
	goto ao
ap:
	m.StepsLeft = b - 1
	fA = Fn10161(m, D, 3281, W, 0)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		k = e
		l = W
		n = D
		o = aw
		p = i
		q = s
		r = 7
		goto a
	}
	bh = fA
	goto aq
at:
	ax = cJ
	goto au
av:
	bj = 0
	fF = m.G1
	if fF == 2 {
		goto bK
	}
	j = e
	bk = 3280
	bl = ax
	cK = bj
bL:
	fO = m.G1
	if fO == 2 {
		goto bM
	}
	X = bj
bN:
	fV = m.G1
	if fV != 0 {
		goto bO
	}
	Y = base.B2i32(j == 0)
bP:
	fW = m.G1
	fX = m.G1
	if fX != 0 {
		goto bQ
	}
	if Y != 0 {
		I = j
		Z = Y
		goto g
	}
	if j&3 != 0 {
		I = j
		Z = Y
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if az&2048 != 0 {
		I = j
		Z = az
		goto g
	}
	aA = az
	cL = base.B2i32(az&16415 != 16389)
bR:
	if cL != 0 {
		goto bS
	}
	cM = 1
bT:
	if cM != 0 {
		goto bU
	}
	H = aA
bV:
	f2 = m.G1
	if f2 == 0 {
		goto bW
	}
bX:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(X == 1) != 0 {
		goto bY
	}
	bm = j
bZ:
	f6 = m.G1
	if f6 == 0 {
		goto b0
	}
	I = bm
	Z = H
g:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(X == 2) != 0 {
		goto b1
	}
b2:
	f9 = m.G1
	if f9 == 0 {
		goto b3
	}
	cQ = I
	cR = Z
b4:
	ga = m.G1
	if ga == 0 {
		goto b5
	}
	bn = cQ
b6:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(X == 3) != 0 {
		goto b7
	}
b8:
	ge = m.G1
	if ge == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gp = m.G1
	if gp == 1 {
		k = e
		l = ax
		n = D
		o = bi
		p = i
		q = s
		r = 8
		goto a
	}
	cT = cS
	goto aw
bK:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 16
	fJ = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(ay)))
	fL = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	j = fK
	bk = fL
	bl = fM
	cK = fN
	goto bL
c:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = aD
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aC
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 16
	cS = 0
	goto p
bM:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	X = fU
	goto bN
bO:
	Y = cK
	goto bP
bQ:
	aA = Y
	cL = bj
	goto bR
bS:
	cM = fW
	goto bT
bU:
	fY = m.G1
	cN = 0
	if base.B2i32(fY == cN)|base.B2i32(X == cN) != 0 {
		goto ca
	}
cb:
	f0 = m.G1
	if f0 != 0 {
		goto cc
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(j)))
	cO = f1
cd:
	H = cO
	goto bV
ca:
	m.StepsLeft = b - 1
	Fn9517(m, j)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		aB = j
		aC = aA
		aD = 0
		goto c
	}
	goto cb
cc:
	cO = aA
	goto cd
bW:
	if H&524288 != 0 {
		cQ = j
		cR = H
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H | 524288
	goto bX
bY:
	m.StepsLeft = b - 1
	f4 = Fn5254(m, bk, bl, 3274, j)
	a = m.M
	b = m.StepsLeft
	cP = 1
	f5 = m.G1
	if f5 == cP {
		aB = j
		aC = H
		aD = cP
		goto c
	}
	bm = f4
	goto bZ
b0:
	cS = bm
	goto p
b1:
	m.StepsLeft = b - 1
	Fn5180(m, I)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		aB = I
		aC = Z
		aD = 2
		goto c
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	gb = *(*int32)(unsafe.Add(a, _consts[62]))
	bn = gb
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn5036(m, bn, 25250345, 0)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		aB = bn
		aC = cR
		aD = 3
		goto c
	}
	goto b8
b9:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	cU = 0
	gr = m.G1
	if gr == 2 {
		goto ce
	}
	u = aF
	v = e
	bq = D
cf:
	gz = m.G1
	if gz == 2 {
		goto cg
	}
	aG = cU
ch:
	gG = m.G1
	if gG != 0 {
		goto ci
	}
	cV = base.B2i32(u < 0)
cj:
	gH = m.G1
	if gH == 0 {
		goto ck
	}
	bt = v
	bu = bq
cl:
	gM = m.G1
	c3 = 0
	if base.B2i32(gM == c3)|base.B2i32(aG == c3) != 0 {
		goto cm
	}
	bv = u
cn:
	gP = m.G1
	if gP == 0 {
		goto co
	}
	c4 = bv
	c5 = bt
	aI = bu
cp:
	gQ = m.G1
	if gQ == 0 {
		goto cq
	}
	aJ = c4
	aK = c5
cr:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(aG == 1) != 0 {
		goto cs
	}
ct:
	gW = m.G1
	if gW == 0 {
		goto cu
	}
	c7 = aJ
	c8 = aK
	c9 = aI
cv:
	gX = m.G1
	if gX == 0 {
		goto cw
	}
	bw = c7
cx:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(aG == 2) != 0 {
		goto cy
	}
cz:
	g1 = m.G1
	if g1 == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hb = m.G1
	if hb == 1 {
		k = e
		l = bo
		n = D
		o = aF
		p = i
		q = s
		r = 9
		goto a
	}
	bD = bC
	goto ay
ce:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 12
	gv = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(bp)))
	gx = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	u = gw
	v = gx
	bq = gy
	goto cf
i:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = bA
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bx
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = bz
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 12
	bC = 0
	goto h
cg:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	aG = gF
	goto ch
ci:
	cV = cU
	goto cj
ck:
	if cV != 0 {
		c4 = u
		c5 = v
		aI = bq
		goto cp
	}
	gI = base.B2i32(v == 0)
	if v == 0 {
		aH = gI
		goto j
	}
	cW = v & 3
	if cW != 0 {
		aH = cW
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if br&31 != 5 {
		aH = br
		goto j
	}
	cX = v + 16
	if br&8192 != 0 {
		goto cB
	}
	cY = cX
cC:
	gK = *(*int32)(unsafe.Add(a, uint32(v+12)))
	bs = cY + gK - 1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	c0 = base.B2i32(cZ != 17)
	if cZ != 17 {
		c7 = u
		c8 = bs
		c9 = c0
		goto cv
	}
	gL = 0
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(gL)
	aH = c0
j:
	c1 = base.B2i32(1073741823 < uint32(u))
	if c1 == 0 {
		goto cD
	}
	bt = c1
	bu = aH
	goto cl
cB:
	gJ = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = gJ
	goto cC
cD:
	c2 = 1
	bC = u<<(uint(c2)%32) | c2
	goto h
cm:
	m.StepsLeft = b - 1
	gN = Fn4195(m, u)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		bx = u
		by = bt
		bz = bu
		bA = 0
		goto i
	}
	bv = gN
	goto cn
co:
	bC = bv
	goto h
cq:
	m.StepsLeft = b - 1
	gR = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(aI+24)))
	aJ = gS
	aK = gT
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn5171(m, 25248099, aJ, aK)
	a = m.M
	b = m.StepsLeft
	c6 = 1
	gV = m.G1
	if gV == c6 {
		bx = aJ
		by = aK
		bz = aI
		bA = c6
		goto i
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	gY = *(*int32)(unsafe.Add(a, _consts[29]))
	bw = gY
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn5036(m, bw, 25250057, 0)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		bx = bw
		by = c8
		bz = c9
		bA = 2
		goto i
	}
	goto cz
cA:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.G0 = t + 32
	m.StepsLeft = b
	return bD
aA:
	da = 2
	he = m.G1
	if he == da {
		goto cE
	}
	aQ = aa
	bF = 1
	bG = da
cF:
	hm = m.G1
	if hm == 2 {
		goto cG
	}
	bH = 0
cH:
	ht = m.G1
	db = 0
	if base.B2i32(ht == db)|base.B2i32(bH == db) != 0 {
		goto cI
	}
	bI = aQ
cJ:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(bH == 1) != 0 {
		goto cK
	}
cL:
	hy = m.G1
	if hy == 0 {
		goto cM
	}
cN:
	hI = m.G1
	if hI == 1 {
		k = aa
		l = aL
		n = aM
		o = aN
		p = aO
		q = aP
		r = 10
		goto a
	}
	goto aB
cE:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 12
	hi = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(bE)))
	hk = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	aQ = hj
	bF = hk
	bG = hl
	goto cF
q:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = de
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dd
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = bG
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 12
	goto cN
cG:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	bH = hs
	goto cH
cI:
	m.StepsLeft = b - 1
	hu = Fn10800(m, aQ, bF, bG)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		dd = aQ
		de = 0
		goto q
	}
	bI = hu
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn5210(m, bI)
	a = m.M
	b = m.StepsLeft
	dc = 1
	hx = m.G1
	if hx == dc {
		dd = bI
		de = dc
		goto q
	}
	goto cL
cM:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.StepsLeft = b - 1
	Fn5180(m, J)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		k = ab
		l = ac
		n = J
		o = ad
		p = ae
		q = af
		r = 11
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	hO = *(*int32)(unsafe.Add(a, _consts[59]))
	aR = hO
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5036(m, aR, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		k = aR
		l = bK
		n = bL
		o = bM
		p = bN
		q = bO
		r = 12
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	bV = 0
	hT = m.G1
	if hT == 2 {
		goto cO
	}
	dh = bV
	di = bV
cP:
	h0 = m.G1
	if h0 == 2 {
		goto cQ
	}
	dj = bV
cR:
	h7 = m.G1
	if h7 == 0 {
		goto cS
	}
	bX = dh
	bY = di
cT:
	h9 = m.G1
	dl = 0
	if base.B2i32(h9 == dl)|base.B2i32(dj == dl) != 0 {
		goto cU
	}
cV:
	ib = m.G1
	if ib == 0 {
		goto cW
	}
r:
	im = m.G1
	if im == 1 {
		k = bP
		l = bQ
		n = bR
		o = bS
		p = bT
		q = bU
		r = 13
		goto a
	}
	goto aO
cO:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 8
	hX = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(dg)))
	hZ = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	dh = hZ
	di = hY
	goto cP
cX:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = 0
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bY
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = bX
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 8
	goto r
cQ:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 4
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	dj = h6
	goto cR
cS:
	h8 = m.G0
	bW = h8 - 16
	m.G0 = bW
	m.StepsLeft = b - 1
	dk = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = dk
	bX = dk
	bY = bW
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn10145(m, bX)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		goto cX
	}
	goto cV
cW:
	m.G0 = bY + 16
	goto r
aP:
	io = *(*int32)(unsafe.Add(a, _consts[59]))
	bZ = io
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5036(m, bZ, 27750368, 0)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		k = bZ
		l = bQ
		n = bR
		o = bS
		p = bT
		q = bU
		r = 14
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6664(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bI, bJ, bK, bL, bM, y, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var s, e, bf, bg, O, P, d, Q, g, bW, bX, bY, bZ, b0, b1, b2 int32
	var f, b3, b4, bh, H, c, b5, b6, bi, bj, az, E, F, b7, R, bk int32
	var aA, aB, aC, b8, bl, b9, ca, S, T, cb, bm, cc, U, cd, bn, bo int32
	var V, aD, z, am, ce, W, bp, aE, aF, aG, cf, bq, cg, ch, br, w int32
	var ci, bs, cj, bt, G, X, t, ck, cl, cm, an, cn, co, cp, ao, I int32
	var u, cq, cr, cs, ap, ct, cu, aq, cv, cw, bu, cx, bv, J, A, B int32
	var v, cy, cz, cA, x, cB, cC, bw, bx, aH, ar, as, cD, at, aI, aJ int32
	var cE, cF, cG, by, cH, bz, cI, bA, bB, bC, K, bD, cJ, cK, bE, cL int32
	var cM, aK, cN, cO, cP, cQ, aL, au, cR, cS, cT, cU, L, Y, Z, aa int32
	var ab, ac, ad, ae, cV, cW, cX, af, N, ag, ah, ai, aj, ak, al, cY int32
	var cZ, c0, bF, aM, aN, aO, aP, aQ, aR, aS, c1, c2, av, c3, c4, c5 int32
	var bG, aT, aU, aV, aW, aX, aY, aZ, c6, c7, aw, c8, c9, da, bH, a0 int32
	var a1, a2, a3, a4, a5, a6, db, dc, ax, dd, de, df, a7, a8, a9, ba int32
	var bb, bc, ay, bd, be, dg, dh, di, h, i, j, k, l, n, o, p int32
	var q, r, dj, dk, dl, dm, dn, do, C, dp, dq, dr int32
	D = 0
	bI = m.G1
	if bI == 2 {
		goto f
	}
	s = l0
	e = l1
	bf = D
	bg = D
	O = D
	P = D
	d = D
	Q = D
	g = D
g:
	bW = m.G1
	if bW == 2 {
		goto h
	}
	f = D
i:
	b3 = m.G1
	if b3 == 0 {
		goto j
	}
	H = bf
	c = bg
k:
	b5 = m.G1
	if b5 == 0 {
		goto l
	}
	az = H
	E = O
	F = P
m:
	b7 = m.G1
	if b7 == 0 {
		goto n
	}
	aB = az
	aC = Q
o:
	b8 = m.G1
	bl = 0
	if base.B2i32(b8 == bl)|base.B2i32(f == bl) != 0 {
		goto p
	}
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	S = aB
	T = aC
s:
	cb = m.G1
	if cb == 0 {
		goto t
	}
	V = s
	aD = S
	z = E
	am = F
u:
	ce = m.G1
	if ce == 0 {
		goto v
	}
	aF = aD
	aG = T
w:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	br = aF
	w = aG
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	G = e
	X = br
	t = am
C:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	an = V
E:
	cn = m.G1
	if cn == 0 {
		goto F
	}
	ao = an
	I = X
	u = g
G:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	ap = ao
I:
	ct = m.G1
	if ct == 0 {
		goto J
	}
	J = ap
	A = G
	B = I
	v = z
K:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	x = d
M:
	cB = m.G1
	if cB == 0 {
		goto N
	}
	aH = J
	ar = t
	as = w
O:
	cD = m.G1
	if cD == 0 {
		goto P
	}
	aJ = aH
Q:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	cG = m.G1
	if cG == 0 {
		goto T
	}
	by = aJ
U:
	cH = m.G1
	if cH == 0 {
		goto V
	}
	L = by
	Y = A
	Z = B
	aa = v
	ab = ar
	ac = x
	ad = as
	ae = u
b:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
X:
	cX = m.G1
	if cX == 0 {
		goto Y
	}
	af = L
	N = Y
	ag = Z
	ah = aa
	ai = ab
	aj = ac
	ak = ad
	al = ae
c:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 7) != 0 {
		goto Z
	}
aa:
	c0 = m.G1
	if c0 == 0 {
		goto ab
	}
	bF = af
	aM = N
	aN = ag
	aO = ah
	aP = ai
	aQ = aj
	aR = ak
	aS = al
ac:
	c1 = m.G1
	if c1 == 0 {
		goto ad
	}
	av = bF
ae:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 8) != 0 {
		goto af
	}
ag:
	c5 = m.G1
	if c5 == 0 {
		goto ah
	}
	bG = av
	aT = aM
	aU = aN
	aV = aO
	aW = aP
	aX = aQ
	aY = aR
	aZ = aS
ai:
	c6 = m.G1
	if c6 == 0 {
		goto aj
	}
	aw = bG
ak:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 9) != 0 {
		goto al
	}
am:
	da = m.G1
	if da == 0 {
		goto an
	}
	bH = aw
	a0 = aT
	a1 = aU
	a2 = aV
	a3 = aW
	a4 = aX
	a5 = aY
	a6 = aZ
ao:
	db = m.G1
	if db == 0 {
		goto ap
	}
	ax = bH
aq:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(f == 10) != 0 {
		goto ar
	}
as:
	df = m.G1
	if df == 0 {
		goto at
	}
	a7 = ax
	a8 = a0
	a9 = a1
	ba = c
	bb = a2
	bc = a3
	ay = a4
	bd = a5
	be = a6
d:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 11) != 0 {
		goto au
	}
av:
	di = m.G1
	if di == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 36
	bM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	bO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	s = bN
	e = bV
	bf = bO
	bg = bP
	O = bQ
	P = bR
	d = bT
	Q = bS
	g = bU
	goto g
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = r
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = q
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 36
	m.StepsLeft = b
	return 0
h:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	f = b2
	goto i
j:
	b4 = m.G0
	bh = b4 - 16
	m.G0 = bh
	H = base.B2i32(s == 0)
	c = bh
	goto k
l:
	if H != 0 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	if s&3 != 0 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if b6&31 != 12 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s+16)))
	bj = bi & -2
	az = bj
	E = bi
	F = bj
	goto m
n:
	R = az
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = base.B2i32(R == 27750592)
	if R == 27750592 {
		S = R
		T = bk
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if aA != 0 {
		R = aA
		goto ax
	}
	aB = aA
	aC = bk
	goto o
p:
	m.StepsLeft = b - 1
	Fn5076(m, F, 27750592)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		h = s
		i = e
		j = aB
		k = c
		l = E
		n = F
		o = d
		p = aC
		q = g
		r = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bm = s + 20
	if E&1 == 0 {
		goto ay
	}
	U = bm
az:
	if e == 0 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	if e&3 != 0 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if cd&31 != 12 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bo = bn & -2
	V = U
	aD = bo
	z = bn
	am = bo
	goto u
ay:
	cc = *(*int32)(unsafe.Add(a, uint32(bm)))
	U = cc
	goto az
v:
	W = aD
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = base.B2i32(W == 27750592)
	if W == 27750592 {
		br = W
		w = bp
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if aE != 0 {
		W = aE
		goto aA
	}
	aF = aE
	aG = bp
	goto w
x:
	m.StepsLeft = b - 1
	Fn5076(m, am, 27750592)
	a = m.M
	b = m.StepsLeft
	bq = 1
	cg = m.G1
	if cg == bq {
		h = V
		i = e
		j = aF
		k = c
		l = z
		n = am
		o = d
		p = aG
		q = g
		r = bq
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bs = e + 20
	if z&1 == 0 {
		goto aB
	}
	bt = bs
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	G = bt
	X = c + 12
	t = c + 8
	goto C
aB:
	cj = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = cj
	goto aC
D:
	m.StepsLeft = b - 1
	cl = Fn6597(m, V, X, t)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		h = V
		i = G
		j = X
		k = c
		l = z
		n = t
		o = d
		p = w
		q = g
		r = 2
		goto a
	}
	an = cl
	goto E
F:
	co = base.B2i32(an == 0)
	if an == 0 {
		bF = co
		aM = G
		aN = X
		aO = z
		aP = t
		aQ = d
		aR = w
		aS = g
		goto ac
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ao = c + 12
	I = c + 4
	u = cp
	goto G
H:
	m.StepsLeft = b - 1
	cr = Fn6597(m, G, ao, I)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		h = ao
		i = G
		j = I
		k = c
		l = z
		n = t
		o = d
		p = w
		q = u
		r = 3
		goto a
	}
	ap = cr
	goto I
J:
	cu = base.B2i32(ap == 0)
	if ap == 0 {
		bG = cu
		aT = G
		aU = I
		aV = z
		aW = t
		aX = d
		aY = w
		aZ = u
		goto ai
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = base.B2i32(aq == 0)
	if aq == 0 {
		bH = cv
		a0 = aq
		a1 = I
		a2 = z
		a3 = t
		a4 = d
		a5 = w
		a6 = u
		goto ao
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cx = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(bu) < uint32(cx) {
		goto aD
	}
	bv = 4
aE:
	J = bv
	A = aq
	B = cw
	v = bu
	goto K
aD:
	bv = 2
	goto aE
L:
	m.StepsLeft = b - 1
	cz = Fn6591(m, 0, v, J)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		h = J
		i = A
		j = B
		k = c
		l = v
		n = t
		o = d
		p = w
		q = u
		r = 4
		goto a
	}
	x = cz
	goto M
N:
	if x&3 != 0 {
		a7 = J
		a8 = A
		a9 = B
		ba = c
		bb = v
		bc = t
		ay = x
		bd = w
		be = u
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	if cC&31 != 12 {
		a7 = J
		a8 = A
		a9 = B
		ba = c
		bb = v
		bc = t
		ay = x
		bd = w
		be = u
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bx = bw & -2
	aH = bx
	ar = bw
	as = bx
	goto O
P:
	at = aH
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 27750592 {
		by = at
		goto U
	}
	aI = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if aI != 0 {
		at = aI
		goto aF
	}
	aJ = aI
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5076(m, as, 27750592)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		h = aJ
		i = A
		j = B
		k = c
		l = v
		n = ar
		o = x
		p = as
		q = u
		r = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bz = x + 20
	if ar&1 == 0 {
		goto aG
	}
	bA = bz
aH:
	if v == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = 0
	if v != 1 {
		goto aI
	}
	au = bC
aJ:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(au+u))))
	cS = base.I32_rem_u_s(au, A)
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(B+cS))))
	cU = cR & cT
	*(*uint8)(unsafe.Add(a, uint32(au+bB))) = uint8(cU)
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return x
aG:
	cI = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = cI
	goto aH
aI:
	K = bC
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = K + bB
	cJ = base.I32_rem_u_s(K, A)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+B))))
	bE = K + u
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	cM = cK & cL
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(cM)
	aK = 1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bE+aK))))
	cO = base.I32_rem_u_s(K+aK, A)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO+B))))
	cQ = cN & cP
	*(*uint8)(unsafe.Add(a, uint32(bD+aK))) = uint8(cQ)
	aL = K + 2
	if v&-2 != aL {
		K = aL
		goto aK
	}
	if v&1 == 0 {
		goto e
	}
	au = aL
	goto aJ
W:
	m.StepsLeft = b - 1
	Fn5077(m, L, 25218793)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		h = L
		i = Y
		j = Z
		k = c
		l = aa
		n = ab
		o = ac
		p = ad
		q = ae
		r = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	Fn5077(m, N, 25218793)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		h = af
		i = N
		j = ag
		k = c
		l = ah
		n = ai
		o = aj
		p = ak
		q = al
		r = 7
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	c2 = *(*int32)(unsafe.Add(a, _consts[64]))
	av = c2
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5036(m, av, 25376763, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		h = av
		i = aM
		j = aN
		k = c
		l = aO
		n = aP
		o = aQ
		p = aR
		q = aS
		r = 8
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	c7 = *(*int32)(unsafe.Add(a, _consts[64]))
	aw = c7
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5036(m, aw, 25376763, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		h = aw
		i = aT
		j = aU
		k = c
		l = aV
		n = aW
		o = aX
		p = aY
		q = aZ
		r = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dc = *(*int32)(unsafe.Add(a, _consts[65]))
	ax = dc
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5036(m, ax, 25375548, 0)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		h = ax
		i = a0
		j = a1
		k = c
		l = a2
		n = a3
		o = a4
		p = a5
		q = a6
		r = 10
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn5077(m, ay, 25218793)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		h = a7
		i = a8
		j = a9
		k = ba
		l = bb
		n = bc
		o = ay
		p = bd
		q = be
		r = 11
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6665(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bI, bJ, bK, bL, bM, y, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var s, e, bf, bg, O, P, d, Q, g, bW, bX, bY, bZ, b0, b1, b2 int32
	var f, b3, b4, bh, H, c, b5, b6, bi, bj, az, E, F, b7, R, bk int32
	var aA, aB, aC, b8, bl, b9, ca, S, T, cb, bm, cc, U, cd, bn, bo int32
	var V, aD, z, am, ce, W, bp, aE, aF, aG, cf, bq, cg, ch, br, w int32
	var ci, bs, cj, bt, G, X, t, ck, cl, cm, an, cn, co, cp, ao, I int32
	var u, cq, cr, cs, ap, ct, cu, aq, cv, cw, bu, cx, bv, J, A, B int32
	var v, cy, cz, cA, x, cB, cC, bw, bx, aH, ar, as, cD, at, aI, aJ int32
	var cE, cF, cG, by, cH, bz, cI, bA, bB, bC, K, bD, cJ, cK, bE, cL int32
	var cM, aK, cN, cO, cP, cQ, aL, au, cR, cS, cT, cU, L, Y, Z, aa int32
	var ab, ac, ad, ae, cV, cW, cX, af, N, ag, ah, ai, aj, ak, al, cY int32
	var cZ, c0, bF, aM, aN, aO, aP, aQ, aR, aS, c1, c2, av, c3, c4, c5 int32
	var bG, aT, aU, aV, aW, aX, aY, aZ, c6, c7, aw, c8, c9, da, bH, a0 int32
	var a1, a2, a3, a4, a5, a6, db, dc, ax, dd, de, df, a7, a8, a9, ba int32
	var bb, bc, ay, bd, be, dg, dh, di, h, i, j, k, l, n, o, p int32
	var q, r, dj, dk, dl, dm, dn, do, C, dp, dq, dr int32
	D = 0
	bI = m.G1
	if bI == 2 {
		goto f
	}
	s = l0
	e = l1
	bf = D
	bg = D
	O = D
	P = D
	d = D
	Q = D
	g = D
g:
	bW = m.G1
	if bW == 2 {
		goto h
	}
	f = D
i:
	b3 = m.G1
	if b3 == 0 {
		goto j
	}
	H = bf
	c = bg
k:
	b5 = m.G1
	if b5 == 0 {
		goto l
	}
	az = H
	E = O
	F = P
m:
	b7 = m.G1
	if b7 == 0 {
		goto n
	}
	aB = az
	aC = Q
o:
	b8 = m.G1
	bl = 0
	if base.B2i32(b8 == bl)|base.B2i32(f == bl) != 0 {
		goto p
	}
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	S = aB
	T = aC
s:
	cb = m.G1
	if cb == 0 {
		goto t
	}
	V = s
	aD = S
	z = E
	am = F
u:
	ce = m.G1
	if ce == 0 {
		goto v
	}
	aF = aD
	aG = T
w:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	br = aF
	w = aG
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	G = e
	X = br
	t = am
C:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	an = V
E:
	cn = m.G1
	if cn == 0 {
		goto F
	}
	ao = an
	I = X
	u = g
G:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	ap = ao
I:
	ct = m.G1
	if ct == 0 {
		goto J
	}
	J = ap
	A = G
	B = I
	v = z
K:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	x = d
M:
	cB = m.G1
	if cB == 0 {
		goto N
	}
	aH = J
	ar = t
	as = w
O:
	cD = m.G1
	if cD == 0 {
		goto P
	}
	aJ = aH
Q:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	cG = m.G1
	if cG == 0 {
		goto T
	}
	by = aJ
U:
	cH = m.G1
	if cH == 0 {
		goto V
	}
	L = by
	Y = A
	Z = B
	aa = v
	ab = ar
	ac = x
	ad = as
	ae = u
b:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
X:
	cX = m.G1
	if cX == 0 {
		goto Y
	}
	af = L
	N = Y
	ag = Z
	ah = aa
	ai = ab
	aj = ac
	ak = ad
	al = ae
c:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 7) != 0 {
		goto Z
	}
aa:
	c0 = m.G1
	if c0 == 0 {
		goto ab
	}
	bF = af
	aM = N
	aN = ag
	aO = ah
	aP = ai
	aQ = aj
	aR = ak
	aS = al
ac:
	c1 = m.G1
	if c1 == 0 {
		goto ad
	}
	av = bF
ae:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 8) != 0 {
		goto af
	}
ag:
	c5 = m.G1
	if c5 == 0 {
		goto ah
	}
	bG = av
	aT = aM
	aU = aN
	aV = aO
	aW = aP
	aX = aQ
	aY = aR
	aZ = aS
ai:
	c6 = m.G1
	if c6 == 0 {
		goto aj
	}
	aw = bG
ak:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 9) != 0 {
		goto al
	}
am:
	da = m.G1
	if da == 0 {
		goto an
	}
	bH = aw
	a0 = aT
	a1 = aU
	a2 = aV
	a3 = aW
	a4 = aX
	a5 = aY
	a6 = aZ
ao:
	db = m.G1
	if db == 0 {
		goto ap
	}
	ax = bH
aq:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(f == 10) != 0 {
		goto ar
	}
as:
	df = m.G1
	if df == 0 {
		goto at
	}
	a7 = ax
	a8 = a0
	a9 = a1
	ba = c
	bb = a2
	bc = a3
	ay = a4
	bd = a5
	be = a6
d:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 11) != 0 {
		goto au
	}
av:
	di = m.G1
	if di == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 36
	bM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	bO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	s = bN
	e = bV
	bf = bO
	bg = bP
	O = bQ
	P = bR
	d = bT
	Q = bS
	g = bU
	goto g
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = r
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = q
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 36
	m.StepsLeft = b
	return 0
h:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	f = b2
	goto i
j:
	b4 = m.G0
	bh = b4 - 16
	m.G0 = bh
	H = base.B2i32(s == 0)
	c = bh
	goto k
l:
	if H != 0 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	if s&3 != 0 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if b6&31 != 12 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s+16)))
	bj = bi & -2
	az = bj
	E = bi
	F = bj
	goto m
n:
	R = az
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = base.B2i32(R == 27750592)
	if R == 27750592 {
		S = R
		T = bk
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if aA != 0 {
		R = aA
		goto ax
	}
	aB = aA
	aC = bk
	goto o
p:
	m.StepsLeft = b - 1
	Fn5076(m, F, 27750592)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		h = s
		i = e
		j = aB
		k = c
		l = E
		n = F
		o = d
		p = aC
		q = g
		r = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bm = s + 20
	if E&1 == 0 {
		goto ay
	}
	U = bm
az:
	if e == 0 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	if e&3 != 0 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if cd&31 != 12 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bo = bn & -2
	V = U
	aD = bo
	z = bn
	am = bo
	goto u
ay:
	cc = *(*int32)(unsafe.Add(a, uint32(bm)))
	U = cc
	goto az
v:
	W = aD
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = base.B2i32(W == 27750592)
	if W == 27750592 {
		br = W
		w = bp
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if aE != 0 {
		W = aE
		goto aA
	}
	aF = aE
	aG = bp
	goto w
x:
	m.StepsLeft = b - 1
	Fn5076(m, am, 27750592)
	a = m.M
	b = m.StepsLeft
	bq = 1
	cg = m.G1
	if cg == bq {
		h = V
		i = e
		j = aF
		k = c
		l = z
		n = am
		o = d
		p = aG
		q = g
		r = bq
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bs = e + 20
	if z&1 == 0 {
		goto aB
	}
	bt = bs
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	G = bt
	X = c + 12
	t = c + 8
	goto C
aB:
	cj = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = cj
	goto aC
D:
	m.StepsLeft = b - 1
	cl = Fn6597(m, V, X, t)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		h = V
		i = G
		j = X
		k = c
		l = z
		n = t
		o = d
		p = w
		q = g
		r = 2
		goto a
	}
	an = cl
	goto E
F:
	co = base.B2i32(an == 0)
	if an == 0 {
		bF = co
		aM = G
		aN = X
		aO = z
		aP = t
		aQ = d
		aR = w
		aS = g
		goto ac
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ao = c + 12
	I = c + 4
	u = cp
	goto G
H:
	m.StepsLeft = b - 1
	cr = Fn6597(m, G, ao, I)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		h = ao
		i = G
		j = I
		k = c
		l = z
		n = t
		o = d
		p = w
		q = u
		r = 3
		goto a
	}
	ap = cr
	goto I
J:
	cu = base.B2i32(ap == 0)
	if ap == 0 {
		bG = cu
		aT = G
		aU = I
		aV = z
		aW = t
		aX = d
		aY = w
		aZ = u
		goto ai
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = base.B2i32(aq == 0)
	if aq == 0 {
		bH = cv
		a0 = aq
		a1 = I
		a2 = z
		a3 = t
		a4 = d
		a5 = w
		a6 = u
		goto ao
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cx = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(bu) < uint32(cx) {
		goto aD
	}
	bv = 4
aE:
	J = bv
	A = aq
	B = cw
	v = bu
	goto K
aD:
	bv = 2
	goto aE
L:
	m.StepsLeft = b - 1
	cz = Fn6591(m, 0, v, J)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		h = J
		i = A
		j = B
		k = c
		l = v
		n = t
		o = d
		p = w
		q = u
		r = 4
		goto a
	}
	x = cz
	goto M
N:
	if x&3 != 0 {
		a7 = J
		a8 = A
		a9 = B
		ba = c
		bb = v
		bc = t
		ay = x
		bd = w
		be = u
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	if cC&31 != 12 {
		a7 = J
		a8 = A
		a9 = B
		ba = c
		bb = v
		bc = t
		ay = x
		bd = w
		be = u
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bx = bw & -2
	aH = bx
	ar = bw
	as = bx
	goto O
P:
	at = aH
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 27750592 {
		by = at
		goto U
	}
	aI = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if aI != 0 {
		at = aI
		goto aF
	}
	aJ = aI
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5076(m, as, 27750592)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		h = aJ
		i = A
		j = B
		k = c
		l = v
		n = ar
		o = x
		p = as
		q = u
		r = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bz = x + 20
	if ar&1 == 0 {
		goto aG
	}
	bA = bz
aH:
	if v == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = 0
	if v != 1 {
		goto aI
	}
	au = bC
aJ:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(au+u))))
	cS = base.I32_rem_u_s(au, A)
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(B+cS))))
	cU = cR | cT
	*(*uint8)(unsafe.Add(a, uint32(au+bB))) = uint8(cU)
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return x
aG:
	cI = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = cI
	goto aH
aI:
	K = bC
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = K + bB
	cJ = base.I32_rem_u_s(K, A)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+B))))
	bE = K + u
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	cM = cK | cL
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(cM)
	aK = 1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bE+aK))))
	cO = base.I32_rem_u_s(K+aK, A)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO+B))))
	cQ = cN | cP
	*(*uint8)(unsafe.Add(a, uint32(bD+aK))) = uint8(cQ)
	aL = K + 2
	if v&-2 != aL {
		K = aL
		goto aK
	}
	if v&1 == 0 {
		goto e
	}
	au = aL
	goto aJ
W:
	m.StepsLeft = b - 1
	Fn5077(m, L, 25218793)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		h = L
		i = Y
		j = Z
		k = c
		l = aa
		n = ab
		o = ac
		p = ad
		q = ae
		r = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	Fn5077(m, N, 25218793)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		h = af
		i = N
		j = ag
		k = c
		l = ah
		n = ai
		o = aj
		p = ak
		q = al
		r = 7
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	c2 = *(*int32)(unsafe.Add(a, _consts[64]))
	av = c2
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5036(m, av, 25376763, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		h = av
		i = aM
		j = aN
		k = c
		l = aO
		n = aP
		o = aQ
		p = aR
		q = aS
		r = 8
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	c7 = *(*int32)(unsafe.Add(a, _consts[64]))
	aw = c7
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5036(m, aw, 25376763, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		h = aw
		i = aT
		j = aU
		k = c
		l = aV
		n = aW
		o = aX
		p = aY
		q = aZ
		r = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dc = *(*int32)(unsafe.Add(a, _consts[65]))
	ax = dc
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5036(m, ax, 25375548, 0)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		h = ax
		i = a0
		j = a1
		k = c
		l = a2
		n = a3
		o = a4
		p = a5
		q = a6
		r = 10
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn5077(m, ay, 25218793)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		h = a7
		i = a8
		j = a9
		k = ba
		l = bb
		n = bc
		o = ay
		p = bd
		q = be
		r = 11
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6666(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bI, bJ, bK, bL, bM, y, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var s, e, bf, bg, O, P, d, Q, g, bW, bX, bY, bZ, b0, b1, b2 int32
	var f, b3, b4, bh, H, c, b5, b6, bi, bj, az, E, F, b7, R, bk int32
	var aA, aB, aC, b8, bl, b9, ca, S, T, cb, bm, cc, U, cd, bn, bo int32
	var V, aD, z, am, ce, W, bp, aE, aF, aG, cf, bq, cg, ch, br, w int32
	var ci, bs, cj, bt, G, X, t, ck, cl, cm, an, cn, co, cp, ao, I int32
	var u, cq, cr, cs, ap, ct, cu, aq, cv, cw, bu, cx, bv, J, A, B int32
	var v, cy, cz, cA, x, cB, cC, bw, bx, aH, ar, as, cD, at, aI, aJ int32
	var cE, cF, cG, by, cH, bz, cI, bA, bB, bC, K, bD, cJ, cK, bE, cL int32
	var cM, aK, cN, cO, cP, cQ, aL, au, cR, cS, cT, cU, L, Y, Z, aa int32
	var ab, ac, ad, ae, cV, cW, cX, af, N, ag, ah, ai, aj, ak, al, cY int32
	var cZ, c0, bF, aM, aN, aO, aP, aQ, aR, aS, c1, c2, av, c3, c4, c5 int32
	var bG, aT, aU, aV, aW, aX, aY, aZ, c6, c7, aw, c8, c9, da, bH, a0 int32
	var a1, a2, a3, a4, a5, a6, db, dc, ax, dd, de, df, a7, a8, a9, ba int32
	var bb, bc, ay, bd, be, dg, dh, di, h, i, j, k, l, n, o, p int32
	var q, r, dj, dk, dl, dm, dn, do, C, dp, dq, dr int32
	D = 0
	bI = m.G1
	if bI == 2 {
		goto f
	}
	s = l0
	e = l1
	bf = D
	bg = D
	O = D
	P = D
	d = D
	Q = D
	g = D
g:
	bW = m.G1
	if bW == 2 {
		goto h
	}
	f = D
i:
	b3 = m.G1
	if b3 == 0 {
		goto j
	}
	H = bf
	c = bg
k:
	b5 = m.G1
	if b5 == 0 {
		goto l
	}
	az = H
	E = O
	F = P
m:
	b7 = m.G1
	if b7 == 0 {
		goto n
	}
	aB = az
	aC = Q
o:
	b8 = m.G1
	bl = 0
	if base.B2i32(b8 == bl)|base.B2i32(f == bl) != 0 {
		goto p
	}
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	S = aB
	T = aC
s:
	cb = m.G1
	if cb == 0 {
		goto t
	}
	V = s
	aD = S
	z = E
	am = F
u:
	ce = m.G1
	if ce == 0 {
		goto v
	}
	aF = aD
	aG = T
w:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	br = aF
	w = aG
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	G = e
	X = br
	t = am
C:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	an = V
E:
	cn = m.G1
	if cn == 0 {
		goto F
	}
	ao = an
	I = X
	u = g
G:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	ap = ao
I:
	ct = m.G1
	if ct == 0 {
		goto J
	}
	J = ap
	A = G
	B = I
	v = z
K:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	x = d
M:
	cB = m.G1
	if cB == 0 {
		goto N
	}
	aH = J
	ar = t
	as = w
O:
	cD = m.G1
	if cD == 0 {
		goto P
	}
	aJ = aH
Q:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	cG = m.G1
	if cG == 0 {
		goto T
	}
	by = aJ
U:
	cH = m.G1
	if cH == 0 {
		goto V
	}
	L = by
	Y = A
	Z = B
	aa = v
	ab = ar
	ac = x
	ad = as
	ae = u
b:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
X:
	cX = m.G1
	if cX == 0 {
		goto Y
	}
	af = L
	N = Y
	ag = Z
	ah = aa
	ai = ab
	aj = ac
	ak = ad
	al = ae
c:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 7) != 0 {
		goto Z
	}
aa:
	c0 = m.G1
	if c0 == 0 {
		goto ab
	}
	bF = af
	aM = N
	aN = ag
	aO = ah
	aP = ai
	aQ = aj
	aR = ak
	aS = al
ac:
	c1 = m.G1
	if c1 == 0 {
		goto ad
	}
	av = bF
ae:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 8) != 0 {
		goto af
	}
ag:
	c5 = m.G1
	if c5 == 0 {
		goto ah
	}
	bG = av
	aT = aM
	aU = aN
	aV = aO
	aW = aP
	aX = aQ
	aY = aR
	aZ = aS
ai:
	c6 = m.G1
	if c6 == 0 {
		goto aj
	}
	aw = bG
ak:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 9) != 0 {
		goto al
	}
am:
	da = m.G1
	if da == 0 {
		goto an
	}
	bH = aw
	a0 = aT
	a1 = aU
	a2 = aV
	a3 = aW
	a4 = aX
	a5 = aY
	a6 = aZ
ao:
	db = m.G1
	if db == 0 {
		goto ap
	}
	ax = bH
aq:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(f == 10) != 0 {
		goto ar
	}
as:
	df = m.G1
	if df == 0 {
		goto at
	}
	a7 = ax
	a8 = a0
	a9 = a1
	ba = c
	bb = a2
	bc = a3
	ay = a4
	bd = a5
	be = a6
d:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 11) != 0 {
		goto au
	}
av:
	di = m.G1
	if di == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 36
	bM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	bO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	s = bN
	e = bV
	bf = bO
	bg = bP
	O = bQ
	P = bR
	d = bT
	Q = bS
	g = bU
	goto g
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = r
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = q
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 36
	m.StepsLeft = b
	return 0
h:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	f = b2
	goto i
j:
	b4 = m.G0
	bh = b4 - 16
	m.G0 = bh
	H = base.B2i32(s == 0)
	c = bh
	goto k
l:
	if H != 0 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	if s&3 != 0 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if b6&31 != 12 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s+16)))
	bj = bi & -2
	az = bj
	E = bi
	F = bj
	goto m
n:
	R = az
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = base.B2i32(R == 27750592)
	if R == 27750592 {
		S = R
		T = bk
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if aA != 0 {
		R = aA
		goto ax
	}
	aB = aA
	aC = bk
	goto o
p:
	m.StepsLeft = b - 1
	Fn5076(m, F, 27750592)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		h = s
		i = e
		j = aB
		k = c
		l = E
		n = F
		o = d
		p = aC
		q = g
		r = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bm = s + 20
	if E&1 == 0 {
		goto ay
	}
	U = bm
az:
	if e == 0 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	if e&3 != 0 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if cd&31 != 12 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bo = bn & -2
	V = U
	aD = bo
	z = bn
	am = bo
	goto u
ay:
	cc = *(*int32)(unsafe.Add(a, uint32(bm)))
	U = cc
	goto az
v:
	W = aD
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = base.B2i32(W == 27750592)
	if W == 27750592 {
		br = W
		w = bp
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if aE != 0 {
		W = aE
		goto aA
	}
	aF = aE
	aG = bp
	goto w
x:
	m.StepsLeft = b - 1
	Fn5076(m, am, 27750592)
	a = m.M
	b = m.StepsLeft
	bq = 1
	cg = m.G1
	if cg == bq {
		h = V
		i = e
		j = aF
		k = c
		l = z
		n = am
		o = d
		p = aG
		q = g
		r = bq
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bs = e + 20
	if z&1 == 0 {
		goto aB
	}
	bt = bs
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	G = bt
	X = c + 12
	t = c + 8
	goto C
aB:
	cj = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = cj
	goto aC
D:
	m.StepsLeft = b - 1
	cl = Fn6597(m, V, X, t)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		h = V
		i = G
		j = X
		k = c
		l = z
		n = t
		o = d
		p = w
		q = g
		r = 2
		goto a
	}
	an = cl
	goto E
F:
	co = base.B2i32(an == 0)
	if an == 0 {
		bF = co
		aM = G
		aN = X
		aO = z
		aP = t
		aQ = d
		aR = w
		aS = g
		goto ac
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ao = c + 12
	I = c + 4
	u = cp
	goto G
H:
	m.StepsLeft = b - 1
	cr = Fn6597(m, G, ao, I)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		h = ao
		i = G
		j = I
		k = c
		l = z
		n = t
		o = d
		p = w
		q = u
		r = 3
		goto a
	}
	ap = cr
	goto I
J:
	cu = base.B2i32(ap == 0)
	if ap == 0 {
		bG = cu
		aT = G
		aU = I
		aV = z
		aW = t
		aX = d
		aY = w
		aZ = u
		goto ai
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = base.B2i32(aq == 0)
	if aq == 0 {
		bH = cv
		a0 = aq
		a1 = I
		a2 = z
		a3 = t
		a4 = d
		a5 = w
		a6 = u
		goto ao
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cx = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(bu) < uint32(cx) {
		goto aD
	}
	bv = 4
aE:
	J = bv
	A = aq
	B = cw
	v = bu
	goto K
aD:
	bv = 2
	goto aE
L:
	m.StepsLeft = b - 1
	cz = Fn6591(m, 0, v, J)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		h = J
		i = A
		j = B
		k = c
		l = v
		n = t
		o = d
		p = w
		q = u
		r = 4
		goto a
	}
	x = cz
	goto M
N:
	if x&3 != 0 {
		a7 = J
		a8 = A
		a9 = B
		ba = c
		bb = v
		bc = t
		ay = x
		bd = w
		be = u
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	if cC&31 != 12 {
		a7 = J
		a8 = A
		a9 = B
		ba = c
		bb = v
		bc = t
		ay = x
		bd = w
		be = u
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bx = bw & -2
	aH = bx
	ar = bw
	as = bx
	goto O
P:
	at = aH
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 27750592 {
		by = at
		goto U
	}
	aI = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if aI != 0 {
		at = aI
		goto aF
	}
	aJ = aI
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5076(m, as, 27750592)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		h = aJ
		i = A
		j = B
		k = c
		l = v
		n = ar
		o = x
		p = as
		q = u
		r = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bz = x + 20
	if ar&1 == 0 {
		goto aG
	}
	bA = bz
aH:
	if v == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = 0
	if v != 1 {
		goto aI
	}
	au = bC
aJ:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(au+u))))
	cS = base.I32_rem_u_s(au, A)
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(B+cS))))
	cU = cR ^ cT
	*(*uint8)(unsafe.Add(a, uint32(au+bB))) = uint8(cU)
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return x
aG:
	cI = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = cI
	goto aH
aI:
	K = bC
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = K + bB
	cJ = base.I32_rem_u_s(K, A)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+B))))
	bE = K + u
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	cM = cK ^ cL
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(cM)
	aK = 1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bE+aK))))
	cO = base.I32_rem_u_s(K+aK, A)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO+B))))
	cQ = cN ^ cP
	*(*uint8)(unsafe.Add(a, uint32(bD+aK))) = uint8(cQ)
	aL = K + 2
	if v&-2 != aL {
		K = aL
		goto aK
	}
	if v&1 == 0 {
		goto e
	}
	au = aL
	goto aJ
W:
	m.StepsLeft = b - 1
	Fn5077(m, L, 25218793)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		h = L
		i = Y
		j = Z
		k = c
		l = aa
		n = ab
		o = ac
		p = ad
		q = ae
		r = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	Fn5077(m, N, 25218793)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		h = af
		i = N
		j = ag
		k = c
		l = ah
		n = ai
		o = aj
		p = ak
		q = al
		r = 7
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	c2 = *(*int32)(unsafe.Add(a, _consts[64]))
	av = c2
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5036(m, av, 25376763, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		h = av
		i = aM
		j = aN
		k = c
		l = aO
		n = aP
		o = aQ
		p = aR
		q = aS
		r = 8
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	c7 = *(*int32)(unsafe.Add(a, _consts[64]))
	aw = c7
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5036(m, aw, 25376763, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		h = aw
		i = aT
		j = aU
		k = c
		l = aV
		n = aW
		o = aX
		p = aY
		q = aZ
		r = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dc = *(*int32)(unsafe.Add(a, _consts[65]))
	ax = dc
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5036(m, ax, 25375548, 0)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		h = ax
		i = a0
		j = a1
		k = c
		l = a2
		n = a3
		o = a4
		p = a5
		q = a6
		r = 10
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn5077(m, ay, 25218793)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		h = a7
		i = a8
		j = a9
		k = ba
		l = bb
		n = bc
		o = ay
		p = bd
		q = be
		r = 11
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cB, cC, cD, cE, cF, w, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var t, e, c, bl, bm, bn, aE, bo, aF, cP, cQ, cR, cS, cT, cU, cV int32
	var f, cW, cX, bp, cY, bq, aG, g, x, G, cZ, br, bs, c0, y, s int32
	var c1, bt, c2, c3, c4, c5, c6, c7, c8, H, c9, da, db, dc, dd, de int32
	var df, bu, dg, bv, dh, aH, di, bw, bx, dj, dk, dl, dm, dn, do, dp int32
	var by, dq, dr, ds, dt, du, aI, dv, Z, dw, aa, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, ab, dG, dH, dI, dJ, dK, dL, dM, dN, bz, bA, dO int32
	var dP, bB, dQ, dR, dS, dT, dU, dV, bC, dW, dX, dY, dZ, d0, bD, bE int32
	var d1, bF, r, d2, ac, d3, d4, z, d5, d6, d7, d8, d9, ea, eb, ec int32
	var I, ed, ee, ef, eg, eh, ei, ej, bG, ek, bH, el, aJ, em, bI, bJ int32
	var en, eo, ep, eq, er, es, et, bK, eu, ev, ew, ex, ey, aK, ez, ad int32
	var eA, ae, eB, eC, eD, eE, eF, eG, eH, eI, eJ, af, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, bL, bM, eS, eT, bN, eU, eV, eW, eX, eY, eZ, bO int32
	var e0, e1, e2, e3, e4, bP, e5, bQ, L, e6, bR, e7, ag, aL, e8, e9 int32
	var fa, aM, bS, ah, fb, bT, bU, bV, bW, D, E, bX, fc, ai, bY, u int32
	var J, fd, fe, ff, fg, fh, fi, fj, fk, K, fl, fm, fn, fo, fp, fq int32
	var fr, bZ, fs, b0, ft, aN, fu, b1, b2, fv, fw, fx, fy, fz, fA, fB int32
	var b3, fC, fD, fE, fF, fG, aO, fH, aj, fI, b4, b5, aP, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, ak, fR, fS, fT, fU, fV, fW, fX, fY, b6, b7 int32
	var fZ, f0, b8, f1, f2, f3, f4, f5, f6, b9, f7, f8, f9, ga, gb, ca int32
	var gc, aQ, gd, cb, aR, aS, aT, aU, aV, ge, gf, al, gg, gh, gi, cc int32
	var aW, aX, aY, aZ, a0, gj, gk, am, gl, gm, gn, cd, a1, a2, a3, a4 int32
	var a5, gp, gq, an, gr, gs, gt, ao, R, S, ap, aq, ar, gu, ce, A int32
	var v, d, a6, B, a7, gv, cf, N, O, gw, as, gx, P, gy, gz, T int32
	var U, cg, ch, at, V, au, av, gA, gB, gC, ci, gD, cj, ck, aw, W int32
	var X, Y, gE, cl, cm, a8, a9, ba, bb, gF, cn, gG, gH, gI, gJ, gK int32
	var co, gL, gM, ax, cp, gN, gO, gP, gQ, gR, gS, gT, cq, gU, gV, ay int32
	var gW, cr, bc, gX, gY, Q, gZ, cs, g0, ct, g1, g2, g3, g4, g5, g6 int32
	var cu, g7, g8, g9, cv, ha, cw, cx, cy, cz, cA, bd, hb, be, az, aA int32
	var aB, aC, hc, hd, aD, he, hf, hg, bf, bg, bh, bi, bj, hh, hi, bk int32
	var hj, hk, hl, h, i, j, k, l, n, o, p, q, hm, hn, ho, hp int32
	var hq, hr, C, hs, ht, hu int32
	F = 0
	cB = m.G1
	if cB == 2 {
		goto q
	}
	t = l0
	e = l1
	c = l2
	bl = F
	bm = F
	bn = F
	aE = F
	bo = F
	aF = F
r:
	cP = m.G1
	if cP == 2 {
		goto s
	}
	f = F
t:
	cW = m.G1
	if cW == 0 {
		goto u
	}
	aG = bl
	g = bm
	x = bn
	G = bo
v:
	cZ = m.G1
	if cZ == 0 {
		goto w
	}
	y = aG
	s = aF
x:
	c1 = m.G1
	bt = 0
	if base.B2i32(c1 == bt)|base.B2i32(f == bt) != 0 {
		goto y
	}
	Z = aE
z:
	dw = m.G1
	if dw == 0 {
		goto A
	}
	aa = Z
B:
	dx = m.G1
	if dx|aa != 0 {
		goto C
	}
	r = y >> 1
D:
	d2 = m.G1
	if d2 != 0 {
		goto E
	}
	ac = base.B2i32(uint32(x) < 3)
F:
	d3 = m.G1
	if d3 == 0 {
		goto G
	}
	z = ac
H:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
	ad = x
J:
	eA = m.G1
	if eA == 0 {
		goto K
	}
	ae = ad
L:
	eB = m.G1
	if eB|ae != 0 {
		goto M
	}
	L = z >> 1
N:
	e6 = m.G1
	if e6 == 0 {
		goto O
	}
	ag = t
	aL = ae
P:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
R:
	fa = m.G1
	if fa == 0 {
		goto S
	}
	aM = ag
	bS = L
	ah = aL
T:
	fb = m.G1
	if fb == 0 {
		goto U
	}
	bV = bS
	bW = ah
V:
	D = aM
	E = bV
	bX = bW
W:
	fc = m.G1
	if fc == 0 {
		goto X
	}
	u = bX
	J = s
Y:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
	aj = g
aa:
	fI = m.G1
	if fI == 0 {
		goto ab
	}
	aP = aj
ac:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(f == 6) != 0 {
		goto ad
	}
	aQ = aP
ae:
	gd = m.G1
	if gd == 0 {
		A = D
		v = E
		d = aQ
		a6 = u
		B = r
		a7 = J
		goto j
	}
	cb = D
	aR = E
	aS = aQ
	aT = u
	aU = r
	aV = J
af:
	ge = m.G1
	if ge == 0 {
		goto ag
	}
	al = cb
ah:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(f == 7) != 0 {
		goto ai
	}
aj:
	gi = m.G1
	if gi == 0 {
		goto ak
	}
	cc = al
	aW = aR
	aX = aS
	aY = aT
	aZ = aU
	a0 = aV
al:
	gj = m.G1
	if gj == 0 {
		goto am
	}
	am = cc
an:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(f == 8) != 0 {
		goto ao
	}
ap:
	gn = m.G1
	if gn == 0 {
		goto aq
	}
	cd = am
	a1 = aW
	a2 = aX
	a3 = aY
	a4 = aZ
	a5 = a0
ar:
	gp = m.G1
	if gp == 0 {
		goto as
	}
	an = cd
at:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(f == 9) != 0 {
		goto au
	}
av:
	gt = m.G1
	if gt == 0 {
		goto aw
	}
	ao = an
	R = a1
	S = a2
	ap = a3
	aq = a4
	ar = a5
b:
	gu = m.G1
	if gu != 0 {
		goto ax
	}
	ce = S - R
ay:
	A = ao
	v = R
	d = ce
	a6 = ap
	B = aq
	a7 = ar
j:
	gv = m.G1
	if gv == 0 {
		goto az
	}
	N = a6
	O = a7
aA:
	gw = m.G1
	if gw == 0 {
		goto aB
	}
	P = e
aC:
	gy = m.G1
	if gy == 0 {
		goto aD
	}
	at = A
	V = P
	au = c
	av = v
aE:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(f == 10) != 0 {
		goto aF
	}
	ci = at
aG:
	gD = m.G1
	if gD == 0 {
		goto aH
	}
	ck = ci
aI:
	aw = ck
	W = V
	X = au
	Y = av
c:
	gE = m.G1
	if gE == 0 {
		goto aJ
	}
	a8 = aw
	a9 = W
	ba = X
	bb = Y
aK:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(f == 11) != 0 {
		goto aL
	}
	cw = d
aM:
	cx = a8
	cy = a9
	cz = ba
	cA = bb
	bd = cw
aN:
	hb = m.G1
	if hb == 0 {
		goto aO
	}
	be = cx
	az = cy
	aA = cz
	aB = cA
	aC = bd
k:
	hc = m.G1
	if hc == 0 {
		goto aP
	}
	aD = be
aQ:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(f == 12) != 0 {
		goto aR
	}
aS:
	hg = m.G1
	if hg == 0 {
		goto aT
	}
	bf = aD
	bg = az
	bh = aA
	bi = aB
	bj = aC
l:
	hh = m.G1
	if hh == 0 {
		goto aU
	}
	bk = bf
aV:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(f == 13) != 0 {
		goto aW
	}
aX:
	hl = m.G1
	if hl == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 36
	cF = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(w)))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(w)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(w)+32))
	cO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	t = cG
	e = cO
	c = cH
	bl = cI
	bm = cJ
	bn = cK
	aE = cL
	bo = cM
	aF = cN
	goto r
a:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = q
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = p
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 36
	m.StepsLeft = b
	return 0
s:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	f = cV
	goto t
u:
	cX = m.G0
	bp = cX - 16
	m.G0 = bp
	cY = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aG = base.B2i32(0 < bq)
	g = cY
	x = bq
	G = bp
	goto v
w:
	if aG != 0 {
		bs = *(*int32)(unsafe.Add(a, uint32(c+16)))
		c0 = *(*int32)(unsafe.Add(a, uint32(bs)))
		y = c0
		s = bs
		goto x
	}
	br = 0
	ao = t
	R = br
	S = g
	ap = x
	aq = br
	ar = aF
	goto b
y:
	c2 = m.G1
	if c2 == 2 {
		goto aZ
	}
	H = y
a0:
	c9 = m.G1
	if c9 == 2 {
		goto a1
	}
	bu = 0
a2:
	dg = m.G1
	if dg == 0 {
		goto a3
	}
	aH = H
a4:
	di = m.G1
	bw = 0
	if base.B2i32(di == bw)|base.B2i32(bu == bw) != 0 {
		goto a5
	}
a6:
	dk = m.G1
	if dk == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dv = m.G1
	if dv == 1 {
		h = t
		i = e
		j = c
		k = y
		l = g
		n = x
		o = aE
		p = s
		q = 0
		goto a
	}
	Z = aI
	goto z
aZ:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	H = c8
	goto a0
a8:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bx
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	by = 4
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + by
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aH
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + by
	aI = 0
	goto d
a1:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bu = df
	goto a2
a3:
	if H&1 != 0 {
		goto a9
	}
	if H == 0 {
		goto e
	}
	if H&2 != 0 {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if bv&31 != 10 {
		goto e
	}
	aI = base.B2i32(bv&8192 == 0)
	goto d
a9:
	aI = int32(uint32(H) >> 31)
	goto d
e:
	dh = *(*int32)(unsafe.Add(a, _consts[66]))
	aH = dh
	goto a4
a5:
	bx = 0
	m.StepsLeft = b - 1
	Fn5036(m, aH, 25218600, bx)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto a8
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if Z != 0 {
		cb = t
		aR = y
		aS = g
		aT = x
		aU = Z
		aV = s
		goto af
	}
	aa = base.B2i32(y&1 == 0)
	goto B
C:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(f == 1) != 0 {
		goto ba
	}
	bF = aa
bb:
	r = bF
	goto D
ba:
	dz = m.G1
	if dz == 2 {
		goto bc
	}
	ab = y
bd:
	dG = m.G1
	dH = m.G1
	if dH == 2 {
		goto be
	}
	bz = 0
bf:
	if base.B2i32(dG == 0)|base.B2i32(bz == 0) != 0 {
		goto bg
	}
	bB = ab
bh:
	dQ = m.G1
	if dQ == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bE = 1
	d1 = m.G1
	if d1 == bE {
		h = t
		i = e
		j = c
		k = y
		l = g
		n = x
		o = aa
		p = s
		q = bE
		goto a
	}
	bF = bD
	goto bb
bc:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	ab = dF
	goto bd
bj:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bA
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bC = 4
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + bC
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = ab
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + bC
	bD = 0
	goto m
be:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bz = dN
	goto bf
bg:
	bA = 0
	m.StepsLeft = b - 1
	dO = Fn7433(m, ab, bA)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto bj
	}
	bB = dO
	goto bh
bi:
	bD = bB
	goto m
E:
	ac = y
	goto F
G:
	if ac != 0 {
		aM = t
		bS = ac
		ah = x
		goto T
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	z = d4
	goto H
I:
	d6 = m.G1
	if d6 == 2 {
		goto bk
	}
	I = z
bl:
	ed = m.G1
	if ed == 2 {
		goto bm
	}
	bG = 0
bn:
	ek = m.G1
	if ek == 0 {
		goto bo
	}
	aJ = I
bp:
	em = m.G1
	bI = 0
	if base.B2i32(em == bI)|base.B2i32(bG == bI) != 0 {
		goto bq
	}
br:
	eo = m.G1
	if eo == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ez = m.G1
	if ez == 1 {
		h = t
		i = e
		j = c
		k = z
		l = g
		n = x
		o = r
		p = s
		q = 2
		goto a
	}
	ad = aK
	goto J
bk:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	I = ec
	goto bl
bt:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bJ
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bK = 4
	*(*int32)(unsafe.Add(a, uint32(er))) = et + bK
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = aJ
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + bK
	aK = 0
	goto f
bm:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	bG = ej
	goto bn
bo:
	if I&1 != 0 {
		goto bu
	}
	if I == 0 {
		goto g
	}
	if I&2 != 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(I)))
	if bH&31 != 10 {
		goto g
	}
	aK = base.B2i32(bH&8192 == 0)
	goto f
bu:
	aK = int32(uint32(I) >> 31)
	goto f
g:
	el = *(*int32)(unsafe.Add(a, _consts[66]))
	aJ = el
	goto bp
bq:
	bJ = 0
	m.StepsLeft = b - 1
	Fn5036(m, aJ, 25218600, bJ)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto bt
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if ad != 0 {
		cc = t
		aW = z
		aX = g
		aY = ad
		aZ = r
		a0 = s
		goto al
	}
	ae = base.B2i32(z&1 == 0)
	goto L
M:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 3) != 0 {
		goto bv
	}
	bQ = z
bw:
	L = bQ
	goto N
bv:
	eD = m.G1
	if eD == 2 {
		goto bx
	}
	af = z
by:
	eK = m.G1
	eL = m.G1
	if eL == 2 {
		goto bz
	}
	bL = 0
bA:
	if base.B2i32(eK == 0)|base.B2i32(bL == 0) != 0 {
		goto bB
	}
	bN = af
bC:
	eU = m.G1
	if eU == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	e5 = m.G1
	if e5 == 1 {
		h = t
		i = e
		j = c
		k = z
		l = g
		n = ae
		o = r
		p = s
		q = 3
		goto a
	}
	bQ = bP
	goto bw
bx:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	af = eJ
	goto by
bE:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = bM
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	bO = 4
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + bO
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = af
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + bO
	bP = 0
	goto n
bz:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bL = eR
	goto bA
bB:
	bM = 0
	m.StepsLeft = b - 1
	eS = Fn7433(m, af, bM)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		goto bE
	}
	bN = eS
	goto bC
bD:
	bP = bN
	goto n
O:
	bR = base.B2i32(uint32(L) <= uint32(g))
	if uint32(L) <= uint32(g) {
		D = t
		E = L
		bX = bR
		goto W
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[29]))
	ag = e7
	aL = bR
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5036(m, ag, 25375648, 0)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		h = ag
		i = e
		j = c
		k = L
		l = g
		n = aL
		o = r
		p = s
		q = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bT = 0
	bU = base.B2i32(ah == 1)
	if ah == 1 {
		ao = aM
		R = bT
		S = g
		ap = bU
		aq = r
		ar = s
		goto b
	}
	bV = bT
	bW = bU
	goto V
X:
	ai = *(*int32)(unsafe.Add(a, uint32(s+4)))
	bY = base.B2i32(ai == 2)
	if ai == 2 {
		ao = D
		R = E
		S = g
		ap = ai
		aq = r
		ar = bY
		goto b
	}
	u = ai
	J = bY
	goto Y
Z:
	fe = m.G1
	if fe == 2 {
		goto bF
	}
	K = u
bG:
	fl = m.G1
	if fl == 2 {
		goto bH
	}
	bZ = 0
bI:
	fs = m.G1
	if fs == 0 {
		goto bJ
	}
	aN = K
bK:
	fu = m.G1
	b1 = 0
	if base.B2i32(fu == b1)|base.B2i32(bZ == b1) != 0 {
		goto bL
	}
bM:
	fw = m.G1
	if fw == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fH = m.G1
	if fH == 1 {
		h = D
		i = e
		j = c
		k = E
		l = g
		n = u
		o = r
		p = J
		q = 5
		goto a
	}
	aj = aO
	goto aa
bF:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	K = fk
	goto bG
bO:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = b2
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	b3 = 4
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + b3
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = aN
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + b3
	aO = 0
	goto h
bH:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	bZ = fr
	goto bI
bJ:
	if K&1 != 0 {
		goto bP
	}
	if K == 0 {
		goto i
	}
	if K&2 != 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if b0&31 != 10 {
		goto i
	}
	aO = base.B2i32(b0&8192 == 0)
	goto h
bP:
	aO = int32(uint32(K) >> 31)
	goto h
i:
	ft = *(*int32)(unsafe.Add(a, _consts[66]))
	aN = ft
	goto bK
bL:
	b2 = 0
	m.StepsLeft = b - 1
	Fn5036(m, aN, 25218600, b2)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bO
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if aj != 0 {
		cd = D
		a1 = E
		a2 = aj
		a3 = u
		a4 = r
		a5 = J
		goto ar
	}
	b4 = 0
	b5 = base.B2i32(u&1 == b4)
	if b5 != b4 {
		aP = b5
		goto ac
	}
	A = D
	v = E
	d = u >> 1
	a6 = u
	B = r
	a7 = J
	goto j
ad:
	fK = m.G1
	if fK == 2 {
		goto bQ
	}
	ak = u
bR:
	fR = m.G1
	fS = m.G1
	if fS == 2 {
		goto bS
	}
	b6 = 0
bT:
	if base.B2i32(fR == 0)|base.B2i32(b6 == 0) != 0 {
		goto bU
	}
	b8 = ak
bV:
	f1 = m.G1
	if f1 == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gc = m.G1
	if gc == 1 {
		h = D
		i = e
		j = c
		k = E
		l = aP
		n = u
		o = r
		p = J
		q = 6
		goto a
	}
	aQ = ca
	goto ae
bQ:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	ak = fQ
	goto bR
bX:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = b7
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	b9 = 4
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + b9
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ak
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + b9
	ca = 0
	goto o
bS:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	b6 = fY
	goto bT
bU:
	b7 = 0
	m.StepsLeft = b - 1
	fZ = Fn7433(m, ak, b7)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto bX
	}
	b8 = fZ
	goto bV
bW:
	ca = b8
	goto o
ag:
	gf = *(*int32)(unsafe.Add(a, _consts[29]))
	al = gf
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5036(m, al, 25376029, 0)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		h = al
		i = e
		j = c
		k = aR
		l = aS
		n = aT
		o = aU
		p = aV
		q = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	gk = *(*int32)(unsafe.Add(a, _consts[29]))
	am = gk
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5036(m, am, 25376029, 0)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		h = am
		i = e
		j = c
		k = aW
		l = aX
		n = aY
		o = aZ
		p = a0
		q = 8
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	gq = *(*int32)(unsafe.Add(a, _consts[29]))
	an = gq
	goto at
au:
	m.StepsLeft = b - 1
	Fn5036(m, an, 25376080, 0)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		h = an
		i = e
		j = c
		k = a1
		l = a2
		n = a3
		o = a4
		p = a5
		q = 9
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	ce = S
	goto ay
az:
	cf = d + B
	N = cf
	O = base.B2i32(uint32(cf) < uint32(B))
	goto aA
aB:
	if O != 0 {
		be = A
		az = e
		aA = c
		aB = v
		aC = d
		goto k
	}
	if uint32(e) < uint32(N) {
		be = A
		az = e
		aA = c
		aB = v
		aC = d
		goto k
	}
	as = v + d
	if uint32(as) < uint32(v) {
		bf = A
		bg = as
		bh = c
		bi = v
		bj = d
		goto l
	}
	gx = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if uint32(gx) < uint32(as) {
		bf = A
		bg = as
		bh = c
		bi = v
		bj = d
		goto l
	}
	P = base.B2i32(d == 0)
	goto aC
aD:
	if P != 0 {
		aw = A
		W = P
		X = c
		Y = v
		goto c
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c+4)))
	T = v + gz
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = T
	U = A + B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = d
	if !(uint32(d) <= 1048575) {
		ch = G + 4
		at = ch
		V = ch
		au = T
		av = U
		goto aE
	}
	cg = base.B2i32(d == 0)
	if d == 0 {
		aw = cg
		W = P
		X = T
		Y = U
		goto c
	}
	base.MemoryCopy(m, U, T, d)
	aw = cg
	W = P
	X = T
	Y = U
	goto c
aF:
	m.StepsLeft = b - 1
	gB = Fn10151(m, 3378, at, 3379, V, 4)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		h = at
		i = V
		j = au
		k = av
		l = d
		n = N
		o = B
		p = O
		q = 10
		goto a
	}
	ci = gB
	goto aG
aH:
	cj = base.B2i32(1073741823 < uint32(d))
	if 1073741823 < uint32(d) {
		a8 = cj
		a9 = V
		ba = au
		bb = av
		goto aK
	}
	ck = cj
	goto aI
aJ:
	cl = 1
	cm = d << (uint(cl) % 32)
	cx = cm
	cy = W
	cz = X
	cA = Y
	bd = cm | cl
	goto aN
aL:
	cn = 0
	gG = m.G1
	if gG == 2 {
		goto bY
	}
	ax = d
	cp = cn
bZ:
	gN = m.G1
	if gN == 2 {
		goto b0
	}
	cq = cn
b1:
	gU = m.G1
	if gU == 0 {
		goto b2
	}
	ay = cp
b3:
	gW = m.G1
	cr = 0
	if base.B2i32(gW == cr)|base.B2i32(cq == cr) != 0 {
		goto b4
	}
	Q = ay
b5:
	gZ = m.G1
	if gZ == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ha = m.G1
	if ha == 1 {
		h = a8
		i = a9
		j = ba
		k = bb
		l = d
		n = N
		o = B
		p = O
		q = 11
		goto a
	}
	cw = cv
	goto aM
bY:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 8
	gK = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(co)))
	gM = *(*int32)(unsafe.Add(a, uint32(co)+4))
	ax = gL
	cp = gM
	goto bZ
b7:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = 0
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ax
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = ay
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 8
	cv = 0
	goto p
b0:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	cq = gT
	goto b1
b2:
	gV = *(*int32)(unsafe.Add(a, _consts[33]))
	ay = gV
	goto b3
b4:
	bc = 1
	m.StepsLeft = b - 1
	gX = Fn4174(m, ay, bc, bc)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == bc {
		goto b7
	}
	Q = gX
	goto b5
b6:
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cs&16384 != 0 {
		goto b8
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = ax
	ct = 1
b9:
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = ct
	cv = Q
	goto p
b8:
	*(*int32)(unsafe.Add(a, uint32(Q))) = cs&-16744449 | 32768
	ct = ax
	goto b9
aO:
	m.G0 = G + 16
	m.StepsLeft = b
	return bd
aP:
	hd = *(*int32)(unsafe.Add(a, _consts[29]))
	aD = hd
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5036(m, aD, 25375846, 0)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		h = aD
		i = az
		j = aA
		k = aB
		l = aC
		n = N
		o = B
		p = O
		q = 12
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	hi = *(*int32)(unsafe.Add(a, _consts[29]))
	bk = hi
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn5036(m, bk, 25375144, 0)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		h = bk
		i = bg
		j = bh
		k = bi
		l = bj
		n = N
		o = B
		p = O
		q = 13
		goto a
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, bI, bJ, bK, bL, bM, w, bN, bO, bP, bQ, bR, bS, bT, bU, f int32
	var d, c, t, g, a0, a1, a2, bV, bW, bX, bY, bZ, b0, b1, h, b2 int32
	var b3, a3, a4, b4, i, e, D, a5, b5, b6, a6, b7, a7, a8, a9, aB int32
	var b8, ba, b9, ca, K, cb, cc, bb, cd, Z, ce, bc, cf, cg, ch, ci int32
	var cj, aa, ck, cl, cm, cn, aC, aD, ab, bd, co, cp, cq, cr, cs, ct int32
	var cu, aE, cv, cw, ac, cx, be, cy, cz, ad, bf, cA, aF, cB, bg, cC int32
	var cD, bh, bi, bj, cE, cF, cG, cH, cI, cJ, ae, cK, cL, cM, bk, cN int32
	var r, cO, cP, cQ, af, cR, cS, cT, bl, cU, cV, cW, ag, E, ah, ai int32
	var cX, bm, cY, cZ, L, c0, bn, bo, aG, bp, aH, aI, aJ, c1, c2, c3 int32
	var F, N, aj, O, G, aK, c4, c5, bq, c6, c7, br, T, ak, c8, bs int32
	var c9, da, H, db, bt, bu, u, x, v, y, z, A, dc, dd, de, al int32
	var df, I, P, B, Q, J, R, dg, dh, di, dj, am, dk, dl, U, an int32
	var V, ao, ap, aq, dm, dn, do, ar, dp, dq, aL, aM, as, aN, aO, aP int32
	var dr, ds, W, at, aQ, au, aR, av, dt, du, bv, bw, dv, bx, dw, by int32
	var bz, aS, aw, dx, bA, dy, dz, X, dA, bB, aT, bC, bD, bE, ax, Y int32
	var aU, ay, aV, aW, dB, dC, dD, aX, az, aY, aZ, dE, bF, dF, dG, aA int32
	var dH, bG, bH, s, dI, j, k, l, n, o, p, q, dJ, dK, dL, dM int32
	var dN, dO, C, dP, dQ, dR int32
	S = 0
	bI = m.G1
	if bI == 2 {
		goto i
	}
	f = l0
	d = l1
	c = l2
	t = l3
	g = l4
	a0 = S
	a1 = S
	a2 = S
j:
	bV = m.G1
	if bV == 2 {
		goto k
	}
	h = S
l:
	b2 = m.G1
	if b2 == 0 {
		goto m
	}
	i = a0
	e = a1
	D = a2
	a5 = S
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	aB = t
p:
	b8 = m.G1
	ba = 0
	if base.B2i32(b8 == ba)|base.B2i32(h == ba) != 0 {
		goto q
	}
	K = aB
r:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	Z = i
t:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
	r = Z
v:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(h == 3) != 0 {
		goto w
	}
	af = K
x:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(h == 4) != 0 {
		goto y
	}
	bl = af
z:
	cU = m.G1
	if cU == 0 {
		goto A
	}
	ag = c
	E = bl
	ah = g
	ai = e
B:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(h == 5) != 0 {
		goto C
	}
	L = ag
D:
	c0 = m.G1
	if c0 == 0 {
		goto E
	}
	aH = d
	aI = ah
	aJ = ai
F:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(h == 6) != 0 {
		goto G
	}
H:
	c3 = m.G1
	if c3 == 0 {
		s = E
		goto b
	}
	F = aH
	N = L
	aj = E
	O = aI
	G = r
	aK = aJ
I:
	c4 = m.G1
	if c4 == 0 {
		goto J
	}
	T = aj
	ak = aK
K:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(h == 7) != 0 {
		goto L
	}
	H = ak
M:
	db = m.G1
	if db == 0 {
		goto N
	}
	u = F
	x = N
	v = T
	y = O
	z = G
	A = H
c:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(h == 8) != 0 {
		goto O
	}
	al = A
P:
	df = m.G1
	if df == 0 {
		goto Q
	}
	I = u
	P = x
	B = v
	Q = y
	J = z
	R = al
d:
	dg = m.G1
	if dg|J == 0 {
		aL = I
		aM = P
		as = B
		aN = Q
		aO = J
		aP = R
		goto R
	}
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(h == 9) != 0 {
		goto S
	}
	am = J
T:
	dk = m.G1
	if dk == 0 {
		goto U
	}
	U = I
	an = P
	V = B
	ao = Q
	ap = am
	aq = R
V:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 10) != 0 {
		goto W
	}
	ar = ap
X:
	dp = m.G1
	if dp == 0 {
		goto Y
	}
	aL = U
	aM = an
	as = V
	aN = ao
	aO = ar
	aP = aq
R:
	dr = m.G1
	if dr == 0 {
		goto Z
	}
	W = aL
	at = aM
	aQ = as
	au = aN
	aR = aO
	av = aP
e:
	dt = m.G1
	if dt == 0 {
		goto aa
	}
	aS = aQ
	aw = aR
ab:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(h == 11) != 0 {
		goto ac
	}
	X = aw
ad:
	dA = m.G1
	if dA == 0 {
		goto ae
	}
	bD = aS
	bE = av
af:
	ax = W
	Y = at
	aU = bD
	ay = au
	aV = X
	aW = bE
f:
	dB = m.G1
	if dB == 0 {
		goto ag
	}
	az = Y
	aY = aU
	aZ = aV
ah:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(h == 12) != 0 {
		goto ai
	}
	aA = az
aj:
	dH = m.G1
	if dH == 0 {
		goto ak
	}
al:
	s = aY
b:
	dI = m.G1
	if dI == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 32
	bM = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(w)))
	bO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(w)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(w)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = bN
	d = bU
	c = bO
	t = bP
	g = bQ
	a0 = bR
	a1 = bS
	a2 = bT
	goto j
a:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = q
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = D
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 32
	m.StepsLeft = b
	return 0
k:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	h = b1
	goto l
m:
	b3 = m.G0
	a3 = b3 - 32
	m.G0 = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	b4 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	i = b4
	e = a4
	D = a3
	a5 = base.B2i32(a4 == 0)
	goto n
o:
	if a5 != 0 {
		F = d
		N = c
		aj = t
		O = g
		G = i
		aK = e
		goto I
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	a6 = int32(uint32(b6)>>8) & 127
	switch a6 - 95 {
	case 0, 14:
		goto an
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		u = d
		x = c
		v = t
		y = g
		z = i
		A = e
		goto c
	default:
	}
	if a6 != 59 {
		u = d
		x = c
		v = t
		y = g
		z = i
		A = e
		goto c
	}
an:
	if i == 0 {
		u = d
		x = c
		v = t
		y = g
		z = i
		A = e
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	a7 = int32(uint32(b7)>>8) & 127
	switch a7 - 95 {
	case 0, 14:
		goto ao
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		u = d
		x = c
		v = t
		y = g
		z = i
		A = e
		goto c
	default:
	}
	if a7 != 59 {
		u = d
		x = c
		v = t
		y = g
		z = i
		A = e
		goto c
	}
ao:
	a8 = 0
	a9 = base.B2i32(t == a8)
	if a9 != a8 {
		aB = a9
		goto p
	}
	s = 1
	goto b
q:
	m.StepsLeft = b - 1
	b9 = Fn6957(m, e)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		j = d
		k = c
		l = aB
		n = g
		o = i
		p = e
		q = 0
		goto a
	}
	K = b9
	goto r
s:
	m.StepsLeft = b - 1
	cc = Fn6957(m, i)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cd = m.G1
	if cd == bb {
		j = d
		k = c
		l = K
		n = g
		o = i
		p = e
		q = bb
		goto a
	}
	Z = cc
	goto t
u:
	bc = 0
	cf = m.G1
	if cf == 2 {
		goto ap
	}
	aC = K
	aD = Z
	ab = g
	bd = bc
aq:
	co = m.G1
	if co == 2 {
		goto ar
	}
	aE = bc
as:
	cv = m.G1
	if cv == 0 {
		goto at
	}
	ac = bd
au:
	cx = m.G1
	be = 0
	if base.B2i32(cx == be)|base.B2i32(aE == be) != 0 {
		goto av
	}
	ad = ac
aw:
	if ab != 0 {
		goto ax
	}
	bf = 0
ay:
	cA = m.G1
	if cA != 0 {
		goto az
	}
	aF = bf
aA:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(aE == 1) != 0 {
		goto aB
	}
aC:
	cD = m.G1
	if cD == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cN = m.G1
	if cN == 1 {
		j = d
		k = c
		l = K
		n = g
		o = Z
		p = e
		q = 2
		goto a
	}
	r = bk
	goto v
ap:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aa)))
	cl = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aC = ck
	aD = cn
	ab = cl
	bd = cm
	goto aq
h:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = bj
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aC
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bi
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 16
	bk = 0
	goto g
ar:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aE = cu
	goto as
at:
	cw = *(*int32)(unsafe.Add(a, _consts[67]))
	ac = cw
	goto au
av:
	m.StepsLeft = b - 1
	cy = Fn7591(m, ac)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		bh = ab
		bi = ac
		bj = 0
		goto h
	}
	ad = cy
	goto aw
ax:
	bf = 6
	goto ay
az:
	aF = ab
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn8553(m, ad, aC, aD, aF)
	a = m.M
	b = m.StepsLeft
	bg = 1
	cC = m.G1
	if cC == bg {
		bh = aF
		bi = ad
		bj = bg
		goto h
	}
	goto aC
aD:
	bk = ad
	goto g
w:
	m.StepsLeft = b - 1
	cP = Fn7602(m, r)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		j = d
		k = c
		l = K
		n = g
		o = r
		p = e
		q = 3
		goto a
	}
	af = cP
	goto x
y:
	m.StepsLeft = b - 1
	cS = Fn8359(m, af)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		j = d
		k = c
		l = af
		n = g
		o = r
		p = e
		q = 4
		goto a
	}
	bl = cS
	goto z
A:
	cV = *(*int32)(unsafe.Add(a, uint32(c+20)))
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = r
	ag = cW >> 15
	E = 1
	ah = D + 16
	ai = cV
	goto B
C:
	bm = 1
	m.StepsLeft = b - 1
	cY = Fn6736(m, f, ag, ai, 7, bm, ah)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == bm {
		j = d
		k = ag
		l = E
		n = ah
		o = r
		p = ai
		q = 5
		goto a
	}
	L = cY
	goto D
E:
	bn = L + 8
	bo = d + 12
	aG = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = aG
	*(*int32)(unsafe.Add(a, uint32(bo))) = L
	*(*int32)(unsafe.Add(a, uint32(aG+4))) = L
	if r == 0 {
		s = E
		goto b
	}
	bp = r & 3
	if bp != 0 {
		s = E
		goto b
	}
	aH = bp
	aI = bn
	aJ = aG
	goto F
G:
	m.StepsLeft = b - 1
	Fn5606(m, f, r)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		j = aH
		k = L
		l = E
		n = aI
		o = r
		p = aJ
		q = 6
		goto a
	}
	goto H
J:
	if aj != 0 {
		I = F
		P = N
		B = aj
		Q = O
		J = G
		R = aK
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bq = *(*int32)(unsafe.Add(a, uint32(c5 - -64)))
	if bq == 0 {
		goto aE
	}
	br = bq
aF:
	T = 0
	ak = br
	goto K
aE:
	c6 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+36)))
	br = c7
	goto aF
L:
	bs = 0
	m.StepsLeft = b - 1
	c9 = Fn6733(m, f, ak, -1, 14, bs, bs)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		j = F
		k = N
		l = T
		n = O
		o = G
		p = ak
		q = 7
		goto a
	}
	H = c9
	goto M
N:
	bt = F + 12
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = bu
	*(*int32)(unsafe.Add(a, uint32(bt))) = H
	*(*int32)(unsafe.Add(a, uint32(bu+4))) = H
	if G != 0 {
		U = F
		an = N
		V = T
		ao = O
		ap = G
		aq = H
		goto V
	}
	W = F
	at = N
	aQ = T
	au = O
	aR = G
	av = H
	goto e
O:
	m.StepsLeft = b - 1
	dd = Fn6743(m, f, u, A, v)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		j = u
		k = x
		l = v
		n = y
		o = z
		p = A
		q = 8
		goto a
	}
	al = dd
	goto P
Q:
	if al != 0 {
		I = u
		P = x
		B = v
		Q = y
		J = z
		R = al
		goto d
	}
	s = 0
	goto b
S:
	m.StepsLeft = b - 1
	di = Fn6743(m, f, I, J, B)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		j = I
		k = P
		l = B
		n = Q
		o = J
		p = R
		q = 9
		goto a
	}
	am = di
	goto T
U:
	if am == 0 {
		goto aG
	}
	dl = base.B2i32(B == 0)
	if B == 0 {
		ax = I
		Y = P
		aU = dl
		ay = Q
		aV = am
		aW = R
		goto f
	}
	s = 1
	goto b
aG:
	s = 0
	goto b
W:
	m.StepsLeft = b - 1
	dn = Fn6743(m, f, U, ap, 0)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		j = U
		k = an
		l = V
		n = ao
		o = ap
		p = aq
		q = 10
		goto a
	}
	ar = dn
	goto X
Y:
	dq = base.B2i32(ar == 0)
	if ar == 0 {
		s = V
		goto b
	}
	ax = U
	Y = an
	aU = V
	ay = ao
	aV = dq
	aW = aq
	goto f
Z:
	ds = base.B2i32(as == 0)
	if as == 0 {
		W = aL
		at = aM
		aQ = ds
		au = aN
		aR = aO
		av = aP
		goto e
	}
	s = 1
	goto b
aa:
	du = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bv = du - -64
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw == 0 {
		goto aH
	}
	by = bv
	bz = bw
aI:
	aS = by
	aw = bz
	goto ab
aH:
	dv = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bx = dv + 36
	dw = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = bx
	bz = dw
	goto aI
ac:
	bA = 0
	m.StepsLeft = b - 1
	dy = Fn6733(m, f, aw, -1, 14, bA, bA)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		j = W
		k = at
		l = aS
		n = au
		o = aw
		p = av
		q = 11
		goto a
	}
	X = dy
	goto ad
ae:
	bB = W + 12
	aT = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(X+8))) = aT
	*(*int32)(unsafe.Add(a, uint32(bB))) = X
	bC = aT + 4
	*(*int32)(unsafe.Add(a, uint32(bC))) = X
	bD = bC
	bE = aT
	goto af
ag:
	dC = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	dD = *(*int32)(unsafe.Add(a, uint32(Y)))
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ay<<(uint(aX)%32) | aX
	az = dD >> 15
	aY = aX
	aZ = dC
	goto ah
ai:
	bF = 1
	m.StepsLeft = b - 1
	dF = Fn6736(m, f, az, aZ, 55, bF, D)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == bF {
		j = ax
		k = az
		l = aY
		n = ay
		o = aZ
		p = aW
		q = 12
		goto a
	}
	aA = dF
	goto aj
ak:
	bG = ax + 12
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(aA+8))) = bH
	*(*int32)(unsafe.Add(a, uint32(bG))) = aA
	*(*int32)(unsafe.Add(a, uint32(bH+4))) = aA
	goto al
am:
	m.G0 = D + 32
	m.StepsLeft = b
	return s
}
func Fn7421(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bh, dZ, d0, d1, d2, d3, Q, d4, d5, d6, d7, c, t, bi, ci, d8 int32
	var d9, ea, eb, ec, ed, ee, d, ef, k, eg, eh, cj, ao, ck, R, bj int32
	var ei, cl, ej, ek, bk, el, ap, cm, em, cn, S, bl, en, eo, co, ep int32
	var bm, eq, bn, bo, er, es, et, bp, eu, aq, cp, ev, cq, ar, bq, ew int32
	var ex, ey, br, ez, cr, cs, ct, T, eA, as, eB, at, bs, U, cu, cv int32
	var eC, bt, eD, bu, au, cw, cx, cy, av, bv, bw, bx, eE, by, eF, eG int32
	var eH, eI, eJ, bz, eK, eL, eM, V, cz, cA, eN, eO, eP, eQ, eR, eS int32
	var eT, cB, eU, cC, eV, aw, ax, eW, cD, bA, eX, eY, x, eZ, bB, cE int32
	var e0, cF, cG, e1, e2, e3, e4, e5, e6, bC, e7, e8, e9, cH, fa, bD int32
	var fb, F, cI, G, bE, fc, fd, bF, cJ, cK, bG, cL, cM, bH, W, ay int32
	var fe, bI, ff, fg, fh, fi, fj, bJ, fk, fl, fm, X, cN, cO, fn, fo int32
	var fp, fq, fr, fs, ft, cP, fu, cQ, fv, az, aA, fw, cR, bK, fx, fy int32
	var y, fz, bL, cS, fA, cT, cU, fB, fC, fD, fE, fF, fG, bM, fH, fI int32
	var fJ, cV, fK, bN, fL, aB, Y, Z, aa, fM, fN, aC, fO, fP, fQ, H int32
	var bO, z, aD, fR, aE, fS, aF, cW, cX, cY, fT, aG, bP, bQ, fU, fV int32
	var fW, ab, bR, bS, fX, bT, aH, aI, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var aJ, f6, f7, f8, f9, ga, gb, gc, bU, gd, cZ, ge, gf, I, gg, gh int32
	var gi, gj, c0, gk, c1, gl, c2, c3, gm, gn, gp, gq, gr, c4, gs, gt int32
	var gu, gv, gw, c5, gx, bV, gy, J, aK, K, bW, gz, aL, gA, bX, gB int32
	var gC, gD, gE, gF, aM, gG, gH, gI, gJ, L, A, c6, c7, gK, gL, gM int32
	var gN, gO, gP, gQ, ac, gR, gS, c8, n, aN, gT, c9, gU, da, gV, gW int32
	var bY, gX, p, gY, ad, gZ, g0, g1, g2, db, g3, bZ, g4, ae, g5, aO int32
	var aP, g6, dc, g7, g8, g9, ha, aQ, hb, dd, hc, hd, de, b0, he, aR int32
	var aS, aT, aU, hf, hg, hh, hi, hj, hk, aV, hl, hm, hn, df, ho, aW int32
	var hp, b1, hq, hr, hs, ht, hu, aX, hv, hw, hx, hy, N, B, dg, dh int32
	var hz, hA, hB, hC, hD, hE, hF, af, hG, hH, di, o, aY, hI, dj, hJ int32
	var dk, hK, hL, b2, hM, q, hN, ag, hO, hP, hQ, hR, dl, hS, b3, hT int32
	var ah, hU, aZ, a0, hV, dm, hW, hX, hY, hZ, a1, h0, dn, h1, h2, do int32
	var b4, h3, a2, a3, a4, a5, h4, h5, h6, h7, h8, h9, a6, ia, ib, ic int32
	var dp, id, dq, l, a7, r, s, ie, dr, ig, ai, ds, ih, ii, ij, b5 int32
	var ik, dt, il, a8, im, b6, in, io, ip, iq, ir, is, du, it, iu, a9 int32
	var b7, iv, iw, ix, iy, iz, iA, iB, iC, dv, iD, iE, dw, iF, iG, iH int32
	var iI, iJ, iK, iL, dx, iM, iN, iO, dy, iP, dz, u, iQ, iR, iS, O int32
	var iT, ba, iU, dA, dB, dC, dD, dE, b8, bb, iV, b9, iW, iX, iY, iZ int32
	var i0, ca, i1, i2, i3, aj, dF, dG, i4, i5, i6, i7, i8, i9, ja, dH int32
	var jb, dI, jc, bc, bd, jd, dJ, cb, je, jf, C, jg, cc, dK, jh, dL int32
	var dM, ji, jj, jk, jl, jm, jn, cd, jo, jp, jq, dN, jr, ce, js, dO int32
	var be, jt, ju, jv, jw, jx, jy, jz, jA, bf, jB, jC, jD, jE, jF, jG int32
	var jH, cf, jI, dP, jJ, jK, P, jL, jM, jN, jO, dQ, jP, dR, jQ, dS int32
	var dT, jR, jS, jT, jU, jV, dU, jW, jX, jY, jZ, j0, dV, j1, dW, cg int32
	var j2, e, f, g, h, i, j3, j4, j5, j6, j7, j8, ak, j9, ka, kb int32
	var kc, v, dX, bg, ch, dY, al, D, am, E, an, w, j float64
	_ = eC
	bh = 0
	dZ = m.G1
	if dZ == 2 {
		goto x
	}
	c = l0
	t = l1
	bi = bh
	ci = bh
	v = float64(0)
y:
	d8 = m.G1
	if d8 == 2 {
		goto z
	}
	d = bh
A:
	ef = m.G1
	if ef != 0 {
		goto B
	}
	k = c & 1
C:
	eg = m.G1
	if eg == 0 {
		goto D
	}
	R = t
	bj = bi
E:
	ei = m.G1
	cl = 0
	if base.B2i32(ei == cl)|base.B2i32(d == cl) != 0 {
		goto F
	}
	bk = bj
G:
	el = m.G1
	if el == 0 {
		H = c
		bO = R
		z = bk
		aD = k
		E = v
		goto i
	}
	ap = R
	cm = bk
H:
	em = m.G1
	if em == 0 {
		goto I
	}
	S = ap
	bl = cm
	bg = v
J:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(d == 1) != 0 {
		goto K
	}
	bm = bl
L:
	eq = m.G1
	if eq == 0 {
		ct = S
		T = bm
		D = bg
		goto M
	}
	bn = S
	bo = bm
	ch = bg
N:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(d == 2) != 0 {
		goto O
	}
	bp = bo
P:
	eu = m.G1
	if eu != 0 {
		goto Q
	}
	dY = base.F64_convert_i32_s(bp)
R:
	aq = bn
	cp = bp
	al = dY
S:
	ev = m.G1
	if ev == 0 {
		goto T
	}
	ar = aq
	bq = cp
U:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(d == 3) != 0 {
		goto V
	}
	br = bq
W:
	ez = m.G1
	if ez == 0 {
		goto X
	}
	cs = ar
Y:
	ct = cs
	T = br
	D = al
M:
	eA = m.G1
	if eA != 0 {
		goto Z
	}
	as = base.B2i32(T&1 == 0)
aa:
	eB = m.G1
	if eB == 0 {
		goto ab
	}
	av = c
	bv = as
	bw = T
	bx = k
ac:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(d == 4) != 0 {
		goto ad
	}
	bD = av
ae:
	fb = m.G1
	if fb == 0 {
		goto af
	}
	F = bD
	cI = bv
	G = bw
	bE = bx
ag:
	fc = m.G1
	if fc == 0 {
		goto ah
	}
	bH = F
	W = cI
	ay = bE
ai:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(d == 5) != 0 {
		goto aj
	}
	bN = bH
ak:
	fL = m.G1
	if fL == 0 {
		l = bN
		a7 = W
		r = G
		s = ay
		w = D
		goto e
	}
	aB = bN
	Y = W
	Z = G
	aa = ay
	am = D
f:
	fM = m.G1
	if fM == 0 {
		goto al
	}
	aC = aB
am:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(d == 6) != 0 {
		goto an
	}
ao:
	fQ = m.G1
	if fQ == 0 {
		goto ap
	}
	H = aC
	bO = Y
	z = Z
	aD = aa
	E = am
i:
	fR = m.G1
	if fR != 0 {
		goto aq
	}
	aE = H & 2
ar:
	fS = m.G1
	if fS == 0 {
		goto as
	}
	aG = H
	bP = aE
	bQ = aD
at:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(d == 7) != 0 {
		goto au
	}
av:
	fW = m.G1
	if fW == 0 {
		goto aw
	}
	ab = aG
	bR = bP
	bS = bQ
ax:
	fX = m.G1
	if fX == 0 {
		goto ay
	}
	aH = bR
	aI = bS
az:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(d == 8) != 0 {
		goto aA
	}
	bV = ab
aB:
	gy = m.G1
	if gy == 0 {
		l = bV
		a7 = aH
		r = z
		s = aI
		w = E
		goto e
	}
	J = bV
	aK = aH
	K = z
	bW = aI
	an = E
j:
	gz = m.G1
	if gz != 0 {
		goto aC
	}
	aL = 0
aD:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(d == 9) != 0 {
		goto aE
	}
	aW = aK
aF:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(d == 10) != 0 {
		goto aG
	}
	dq = J
aH:
	l = dq
	a7 = aW
	r = K
	s = aL
	w = an
e:
	ie = m.G1
	dr = 1
	ig = m.G1
	if ig != 0 {
		goto aI
	}
	ai = base.B2i32(l&dr == 0)
aJ:
	if ai != 0 {
		goto aK
	}
	ds = dr
aL:
	if ds != 0 {
		goto aM
	}
	dt = ai
aN:
	il = m.G1
	if il == 0 {
		goto aO
	}
	b6 = dt
aP:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(d == 12) != 0 {
		goto aQ
	}
	dz = b6
aR:
	u = dz
b:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(d == 13) != 0 {
		goto aS
	}
	O = r
aT:
	iT = m.G1
	if iT == 0 {
		goto aU
	}
	ba = l
aV:
	iU = m.G1
	if iU == 0 {
		goto aW
	}
	b8 = ba
	bb = O
aX:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(d == 14) != 0 {
		goto aY
	}
	ce = b8
aZ:
	js = m.G1
	if js == 0 {
		goto a0
	}
	dO = ce
	be = bb
a1:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(d == 15) != 0 {
		goto a2
	}
	dW = be
a3:
	cg = dW
k:
	j2 = m.G1
	if j2 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 24
	d3 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	d5 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	kc = *(*float64)(unsafe.Add(a, uint32(Q)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c = d4
	t = d7
	bi = d5
	ci = d6
	v = kc
	goto y
a:
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = i
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 4
	j8 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = e
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = h
	*(*float64)(unsafe.Add(a, uint32(ak)+16)) = j
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 24
	m.StepsLeft = b
	return 0
z:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	d = ee
	goto A
B:
	k = ci
	goto C
D:
	if k != 0 {
		ap = t
		cm = bi
		goto H
	}
	eh = base.B2i32(c == 0)
	if c == 0 {
		aB = c
		Y = t
		Z = eh
		aa = k
		am = v
		goto f
	}
	cj = c & 2
	if cj != 0 {
		aB = c
		Y = t
		Z = cj
		aa = k
		am = v
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao&31 != 10 {
		aB = c
		Y = t
		Z = ao
		aa = k
		am = v
		goto f
	}
	ck = base.B2i32(ao&8192 == 0)
	if ao&8192 == 0 {
		bn = t
		bo = ck
		ch = v
		goto N
	}
	R = 0 - t
	bj = ck
	goto E
F:
	m.StepsLeft = b - 1
	ej = Fn7415(m, 10, R)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		e = c
		f = R
		g = bj
		h = k
		j = v
		i = 0
		goto a
	}
	bk = ej
	goto G
I:
	dX = float64(4)
	cn = base.B2i32(c < 2)
	if c < 2 {
		aq = ap
		cp = cn
		al = dX
		goto S
	}
	S = 0 - ap
	bl = cn
	bg = dX
	goto J
K:
	m.StepsLeft = b - 1
	eo = Fn7415(m, 10, S)
	a = m.M
	b = m.StepsLeft
	co = 1
	ep = m.G1
	if ep == co {
		e = c
		f = S
		g = bl
		h = k
		j = bg
		i = co
		goto a
	}
	bm = eo
	goto L
O:
	m.StepsLeft = b - 1
	es = Fn4282(m, c)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		e = c
		f = bn
		g = bo
		h = k
		j = ch
		i = 2
		goto a
	}
	bp = es
	goto P
Q:
	dY = ch
	goto R
T:
	cq = 1
	if base.F64_lt(al, base.F64_add(base.F64_mul(base.F64_convert_i32_s(aq), float64(-0.415241)), float64(-0.125))) != 0 {
		cg = cq
		goto k
	}
	ar = 0 - aq
	bq = cq
	goto U
V:
	m.StepsLeft = b - 1
	ex = Fn7415(m, 10, ar)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		e = c
		f = ar
		g = bq
		h = k
		j = al
		i = 3
		goto a
	}
	br = ex
	goto W
X:
	cr = base.B2i32(k == 0)
	if k == 0 {
		H = c
		bO = cr
		z = br
		aD = k
		E = al
		goto i
	}
	cs = cr
	goto Y
Z:
	as = ct
	goto aa
ab:
	if as != 0 {
		F = c
		cI = as
		G = T
		bE = k
		goto ag
	}
	at = 0
	bs = 1
	U = c >> (uint(bs) % 32)
	cu = T >> (uint(bs) % 32)
	cv = cu + U - bs
	eC = base.B2i32(U < at)
	if U < at {
		goto a5
	}
	bt = cv
a6:
	eD = base.I32_rem_s(bt, cu)
	bu = bt - eD
	if U < at {
		goto a7
	}
	au = bu
a8:
	cw = 0
	cx = base.B2i32(au+1073741824 < cw)
	if cx == cw {
		goto a9
	}
	av = au
	bv = cx
	bw = bu
	bx = cv
	goto ac
a5:
	bt = at - U
	goto a6
a7:
	au = 0 - bu
	goto a8
a9:
	cy = 1
	m.StepsLeft = b
	return au<<(uint(cy)%32) | cy
ad:
	by = 0
	eF = m.G1
	if eF == 2 {
		goto ba
	}
	V = av
	cz = by
	cA = by
bb:
	eN = m.G1
	if eN == 2 {
		goto bc
	}
	cB = by
bd:
	eU = m.G1
	if eU == 0 {
		goto be
	}
	aw = cz
	ax = cA
bf:
	eW = m.G1
	cD = 0
	if base.B2i32(eW == cD)|base.B2i32(cB == cD) != 0 {
		goto bg
	}
	x = aw
bh:
	eZ = m.G1
	if eZ == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fa = m.G1
	if fa == 1 {
		e = av
		f = bv
		g = bw
		h = bx
		j = D
		i = 4
		goto a
	}
	bD = cH
	goto ae
ba:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 12
	eJ = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(bz)))
	eL = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	V = eK
	cz = eL
	cA = eM
	goto bb
bj:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = V
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = ax
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 12
	cH = 0
	goto l
bc:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	cB = eT
	goto bd
be:
	cC = V >> 31
	eV = *(*int32)(unsafe.Add(a, _consts[33]))
	aw = eV
	ax = cC ^ V - cC
	goto bf
bg:
	bA = 1
	m.StepsLeft = b - 1
	eX = Fn4174(m, aw, bA, bA)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == bA {
		goto bj
	}
	x = eX
	goto bh
bi:
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	if bB&16384 != 0 {
		goto bk
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = ax
	cF = bB
	cG = 1
bl:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = cG
	if V < 0 {
		goto bm
	}
bn:
	cH = x
	goto l
bk:
	cE = bB&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	cF = cE
	cG = ax
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(x))) = cF & -8193
	goto bn
af:
	m.StepsLeft = b
	return bD
ah:
	fd = base.B2i32(0 <= F)
	if 0 <= F {
		J = F
		aK = fd
		K = G
		bW = bE
		an = D
		goto j
	}
	bF = 1
	cJ = 0
	cK = F >> (uint(bF) % 32)
	bG = cJ - cK
	cL = base.B2i32(cK == -1073741824)
	if cL != cJ {
		bH = cL
		W = bG
		ay = bF
		goto ai
	}
	cM = 1
	l = bG<<(uint(cM)%32) | cM
	a7 = bG
	r = G
	s = bF
	w = D
	goto e
aj:
	bI = 0
	ff = m.G1
	if ff == 2 {
		goto bo
	}
	X = W
	cN = bI
	cO = bI
bp:
	fn = m.G1
	if fn == 2 {
		goto bq
	}
	cP = bI
br:
	fu = m.G1
	if fu == 0 {
		goto bs
	}
	az = cN
	aA = cO
bt:
	fw = m.G1
	cR = 0
	if base.B2i32(fw == cR)|base.B2i32(cP == cR) != 0 {
		goto bu
	}
	y = az
bv:
	fz = m.G1
	if fz == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fK = m.G1
	if fK == 1 {
		e = bH
		f = W
		g = G
		h = ay
		j = D
		i = 5
		goto a
	}
	bN = cV
	goto ak
bo:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 12
	fj = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(bJ)))
	fl = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	X = fk
	cN = fl
	cO = fm
	goto bp
bx:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = 0
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = X
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = aA
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 12
	cV = 0
	goto m
bq:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	cP = ft
	goto br
bs:
	cQ = X >> 31
	fv = *(*int32)(unsafe.Add(a, _consts[33]))
	az = fv
	aA = cQ ^ X - cQ
	goto bt
bu:
	bK = 1
	m.StepsLeft = b - 1
	fx = Fn4174(m, az, bK, bK)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == bK {
		goto bx
	}
	y = fx
	goto bv
bw:
	bL = *(*int32)(unsafe.Add(a, uint32(y)))
	if bL&16384 != 0 {
		goto by
	}
	fA = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = aA
	cT = bL
	cU = 1
bz:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = cU
	if X < 0 {
		goto bA
	}
bB:
	cV = y
	goto m
by:
	cS = bL&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(y))) = cS
	cT = cS
	cU = aA
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(y))) = cT & -8193
	goto bB
al:
	fN = *(*int32)(unsafe.Add(a, _consts[66]))
	aC = fN
	goto am
an:
	m.StepsLeft = b - 1
	Fn5036(m, aC, 25218600, 0)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		e = aC
		f = Y
		g = Z
		h = aa
		j = am
		i = 6
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	aE = bO
	goto ar
as:
	if aE == 0 {
		goto bC
	}
	cX = aE
	cY = aD
bD:
	fT = *(*int32)(unsafe.Add(a, _consts[66]))
	aG = fT
	bP = cX
	bQ = cY
	goto at
bC:
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	cW = base.B2i32(aF&31 == 10)
	if aF&31 == 10 {
		ab = H
		bR = aF
		bS = cW
		goto ax
	}
	cX = aF
	cY = cW
	goto bD
au:
	m.StepsLeft = b - 1
	Fn5036(m, aG, 25218600, 0)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		e = aG
		f = bP
		g = z
		h = bQ
		j = E
		i = 7
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	bT = bR & 8192
	if bT != 0 {
		J = ab
		aK = bT
		K = z
		bW = bS
		an = E
		goto j
	}
	aH = bT
	aI = 1
	goto az
aA:
	fZ = m.G1
	if fZ == 2 {
		goto bE
	}
	aJ = ab
bF:
	f6 = m.G1
	if f6 == 2 {
		goto bG
	}
	bU = 0
bH:
	gd = m.G1
	cZ = 0
	if base.B2i32(gd == cZ)|base.B2i32(bU == cZ) != 0 {
		goto bI
	}
	I = aJ
bJ:
	gg = m.G1
	if gg == 0 {
		goto bK
	}
bL:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(bU == 1) != 0 {
		goto bM
	}
	c1 = I
bN:
	gl = m.G1
	if gl == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gx = m.G1
	if gx == 1 {
		e = ab
		f = aH
		g = z
		h = aI
		j = E
		i = 8
		goto a
	}
	bV = c5
	goto aB
bE:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	aJ = f5
	goto bF
o:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = c3
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	c4 = 4
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + c4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = c2
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + c4
	c5 = 0
	goto n
bG:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	bU = gc
	goto bH
bI:
	m.StepsLeft = b - 1
	ge = Fn4190(m, aJ)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		c2 = aJ
		c3 = 0
		goto o
	}
	I = ge
	goto bJ
bK:
	gh = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = gh ^ 8192
	goto bL
bM:
	m.StepsLeft = b - 1
	gj = Fn4193(m, I)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	gk = m.G1
	if gk == c0 {
		c2 = I
		c3 = c0
		goto o
	}
	c1 = gj
	goto bN
bO:
	c5 = c1
	goto n
aC:
	aL = bW
	goto aD
aE:
	bX = 0
	gB = m.G1
	if gB == 2 {
		goto bP
	}
	L = K
	A = 3
	c6 = bX
	c7 = bX
bQ:
	gK = m.G1
	if gK == 2 {
		goto bR
	}
	ac = bX
bS:
	gR = m.G1
	if gR == 0 {
		goto bT
	}
	n = c6
	aN = c7
bU:
	gT = m.G1
	if aN != 0 {
		goto bV
	}
	c9 = 1
bW:
	if c9 != 0 {
		goto bX
	}
	p = L
bY:
	gY = m.G1
	if gY != 0 {
		goto bZ
	}
	ad = base.B2i32(p == 0)
b0:
	gZ = m.G1
	if gZ == 0 {
		goto b1
	}
b2:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(ac == 1) != 0 {
		goto b3
	}
	bZ = p
b4:
	g4 = m.G1
	if g4 == 0 {
		b0 = bZ
		goto p
	}
	ae = bZ
g:
	g5 = m.G1
	if g5 == 0 {
		goto b5
	}
	aO = ae
	aP = A
b6:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(ac == 2) != 0 {
		goto b7
	}
b8:
	g8 = m.G1
	if g8 == 0 {
		goto b9
	}
	aQ = aO
ca:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(ac == 3) != 0 {
		goto cb
	}
	de = aQ
cc:
	b0 = de
p:
	he = m.G1
	if he == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ho = m.G1
	if ho == 1 {
		e = J
		f = aK
		g = K
		h = aL
		j = an
		i = 9
		goto a
	}
	aW = df
	goto aF
bP:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 16
	gF = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(aM)))
	gH = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	L = gG
	A = gJ
	c6 = gH
	c7 = gI
	goto bQ
c:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = aU
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aR
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = aT
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 16
	df = 0
	goto q
bR:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	ac = gQ
	goto bS
bT:
	gS = m.G0
	c8 = gS - 16
	m.G0 = c8
	n = c8
	aN = base.B2i32(L&1 == 0)
	goto bU
bV:
	c9 = gT
	goto bW
bX:
	gU = m.G1
	da = 0
	if base.B2i32(gU == da)|base.B2i32(ac == da) != 0 {
		goto ce
	}
	bY = L
cf:
	gX = m.G1
	if gX == 0 {
		b0 = bY
		goto p
	}
	p = bY
	goto bY
ce:
	m.StepsLeft = b - 1
	gV = Fn7426(m, L, A)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		aR = L
		aS = A
		aT = aN
		aU = 0
		goto c
	}
	bY = gV
	goto cf
bZ:
	ad = aN
	goto b0
b1:
	if ad != 0 {
		ae = p
		goto g
	}
	if p&2 != 0 {
		ae = p
		goto g
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if g0&31 != 10 {
		ae = p
		goto g
	}
	goto b2
b3:
	m.StepsLeft = b - 1
	g2 = Fn4253(m, p, A)
	a = m.M
	b = m.StepsLeft
	db = 1
	g3 = m.G1
	if g3 == db {
		aR = p
		aS = A
		aT = ad
		aU = db
		goto c
	}
	bZ = g2
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	aO = n + 12
	aP = n + 8
	goto b6
b7:
	dc = 1
	m.StepsLeft = b - 1
	Fn7386(m, aO, aP, dc)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == dc {
		aR = aO
		aS = aP
		aT = ad
		aU = 2
		goto c
	}
	goto b8
b9:
	g9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aQ = ha
	goto ca
cb:
	dd = 1
	m.StepsLeft = b - 1
	hc = Fn10834(m, aQ, 45, dd, n)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == dd {
		aR = aQ
		aS = aP
		aT = ad
		aU = 3
		goto c
	}
	de = hc
	goto cc
cd:
	m.G0 = n + 16
	df = b0
	goto q
aG:
	b1 = 0
	hq = m.G1
	if hq == 2 {
		goto cg
	}
	N = J
	B = aW
	dg = b1
	dh = b1
ch:
	hz = m.G1
	if hz == 2 {
		goto ci
	}
	af = b1
cj:
	hG = m.G1
	if hG == 0 {
		goto ck
	}
	o = dg
	aY = dh
cl:
	hI = m.G1
	if aY != 0 {
		goto cm
	}
	dj = 1
cn:
	if dj != 0 {
		goto co
	}
	q = N
cp:
	hN = m.G1
	if hN != 0 {
		goto cq
	}
	ag = base.B2i32(q == 0)
cr:
	hO = m.G1
	if hO == 0 {
		goto cs
	}
ct:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(af == 1) != 0 {
		goto cu
	}
	b3 = q
cv:
	hT = m.G1
	if hT == 0 {
		b4 = b3
		goto r
	}
	ah = b3
h:
	hU = m.G1
	if hU == 0 {
		goto cw
	}
	aZ = ah
	a0 = B
cx:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(af == 2) != 0 {
		goto cy
	}
cz:
	hX = m.G1
	if hX == 0 {
		goto cA
	}
	a1 = aZ
cB:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(af == 3) != 0 {
		goto cC
	}
	do = a1
cD:
	b4 = do
r:
	h3 = m.G1
	if h3 == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	id = m.G1
	if id == 1 {
		e = J
		f = aW
		g = K
		h = aL
		j = an
		i = 10
		goto a
	}
	dq = dp
	goto aH
cg:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 16
	hu = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(aX)))
	hw = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	N = hv
	B = hy
	dg = hw
	dh = hx
	goto ch
d:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = a5
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a2
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = a4
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 16
	dp = 0
	goto s
ci:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	af = hF
	goto cj
ck:
	hH = m.G0
	di = hH - 16
	m.G0 = di
	o = di
	aY = base.B2i32(N&1 == 0)
	goto cl
cm:
	dj = hI
	goto cn
co:
	hJ = m.G1
	dk = 0
	if base.B2i32(hJ == dk)|base.B2i32(af == dk) != 0 {
		goto cF
	}
	b2 = N
cG:
	hM = m.G1
	if hM == 0 {
		b4 = b2
		goto r
	}
	q = b2
	goto cp
cF:
	m.StepsLeft = b - 1
	hK = Fn7425(m, N, B)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		a2 = N
		a3 = B
		a4 = aY
		a5 = 0
		goto d
	}
	b2 = hK
	goto cG
cq:
	ag = aY
	goto cr
cs:
	if ag != 0 {
		ah = q
		goto h
	}
	if q&2 != 0 {
		ah = q
		goto h
	}
	hP = *(*int32)(unsafe.Add(a, uint32(q)))
	if hP&31 != 10 {
		ah = q
		goto h
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	hR = Fn4248(m, q, B)
	a = m.M
	b = m.StepsLeft
	dl = 1
	hS = m.G1
	if hS == dl {
		a2 = q
		a3 = B
		a4 = ag
		a5 = dl
		goto d
	}
	b3 = hR
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = B
	aZ = o + 12
	a0 = o + 8
	goto cx
cy:
	dm = 1
	m.StepsLeft = b - 1
	Fn7386(m, aZ, a0, dm)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == dm {
		a2 = aZ
		a3 = a0
		a4 = ag
		a5 = 2
		goto d
	}
	goto cz
cA:
	hY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a1 = hZ
	goto cB
cC:
	dn = 1
	m.StepsLeft = b - 1
	h1 = Fn10834(m, a1, 43, dn, o)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == dn {
		a2 = a1
		a3 = a0
		a4 = ag
		a5 = 3
		goto d
	}
	do = h1
	goto cD
cE:
	m.G0 = o + 16
	dp = b4
	goto s
aI:
	ai = a7
	goto aJ
aK:
	ds = ie
	goto aL
aM:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(d == 11) != 0 {
		goto cH
	}
	b5 = ai
cI:
	ik = m.G1
	if ik == 0 {
		u = b5
		goto b
	}
	dt = b5
	goto aN
cH:
	m.StepsLeft = b - 1
	ii = Fn7418(m, l, r, 47)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		e = l
		f = ai
		g = r
		h = s
		j = w
		i = 11
		goto a
	}
	b5 = ii
	goto cI
aO:
	a8 = 2
	if l == 0 {
		u = a8
		goto b
	}
	if l&2 != 0 {
		u = a8
		goto b
	}
	im = *(*int32)(unsafe.Add(a, uint32(l)))
	if im&31 != 10 {
		u = a8
		goto b
	}
	b6 = a8
	goto aP
aQ:
	io = m.G1
	if io == 2 {
		goto cJ
	}
	a9 = l
	b7 = r
cK:
	iv = m.G1
	iw = m.G1
	if iw == 2 {
		goto cL
	}
	dv = 0
cM:
	if base.B2i32(iv == 0)|base.B2i32(dv == 0) != 0 {
		goto cN
	}
	dw = a9
cO:
	iF = m.G1
	if iF == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iP = m.G1
	if iP == 1 {
		e = l
		f = b6
		g = r
		h = s
		j = w
		i = 12
		goto a
	}
	dz = dy
	goto aR
cJ:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 8
	is = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(du)))
	iu = *(*int32)(unsafe.Add(a, uint32(du)+4))
	a9 = it
	b7 = iu
	goto cK
cQ:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = 0
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = a9
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = b7
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 8
	dy = 0
	goto t
cL:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	dv = iC
	goto cM
cN:
	m.StepsLeft = b - 1
	iD = Fn4258(m, a9, b7, 47)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		goto cQ
	}
	dw = iD
	goto cO
cP:
	dy = dw
	goto t
aS:
	m.StepsLeft = b - 1
	iR = Fn7419(m, u, r)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		e = l
		f = u
		g = r
		h = s
		j = w
		i = 13
		goto a
	}
	O = iR
	goto aT
aU:
	if s == 0 {
		cg = O
		goto k
	}
	ba = base.B2i32(O&1 == 0)
	goto aV
aW:
	if ba != 0 {
		dO = ba
		be = O
		goto a1
	}
	dA = 0
	dB = O >> 1
	dC = dA - dB
	dD = base.B2i32(dB == -1073741824)
	if dD != dA {
		b8 = dD
		bb = dC
		goto aX
	}
	dE = 1
	m.StepsLeft = b
	return dC<<(uint(dE)%32) | dE
aY:
	b9 = 0
	iW = m.G1
	if iW == 2 {
		goto cR
	}
	aj = bb
	dF = b9
	dG = b9
cS:
	i4 = m.G1
	if i4 == 2 {
		goto cT
	}
	dH = b9
cU:
	jb = m.G1
	if jb == 0 {
		goto cV
	}
	bc = dF
	bd = dG
cW:
	jd = m.G1
	dJ = 0
	if base.B2i32(jd == dJ)|base.B2i32(dH == dJ) != 0 {
		goto cX
	}
	C = bc
cY:
	jg = m.G1
	if jg == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jr = m.G1
	if jr == 1 {
		e = b8
		f = u
		g = bb
		h = s
		j = w
		i = 14
		goto a
	}
	ce = dN
	goto aZ
cR:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 12
	i0 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(i0)))
	i1 = *(*int32)(unsafe.Add(a, uint32(ca)))
	i2 = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	aj = i1
	dF = i2
	dG = i3
	goto cS
c0:
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = 0
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 4
	jn = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aj
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = bd
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 12
	dN = 0
	goto u
cT:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	dH = ja
	goto cU
cV:
	dI = aj >> 31
	jc = *(*int32)(unsafe.Add(a, _consts[33]))
	bc = jc
	bd = dI ^ aj - dI
	goto cW
cX:
	cb = 1
	m.StepsLeft = b - 1
	je = Fn4174(m, bc, cb, cb)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == cb {
		goto c0
	}
	C = je
	goto cY
cZ:
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	if cc&16384 != 0 {
		goto c1
	}
	jh = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = bd
	dL = cc
	dM = 1
c2:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = dM
	if aj < 0 {
		goto c3
	}
c4:
	dN = C
	goto u
c1:
	dK = cc&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(C))) = dK
	dL = dK
	dM = bd
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(C))) = dL & -8193
	goto c4
a0:
	m.StepsLeft = b
	return ce
a2:
	ju = m.G1
	if ju == 2 {
		goto c5
	}
	bf = be
c6:
	jB = m.G1
	if jB == 2 {
		goto c7
	}
	cf = 0
c8:
	jI = m.G1
	dP = 0
	if base.B2i32(jI == dP)|base.B2i32(cf == dP) != 0 {
		goto c9
	}
	P = bf
da:
	jL = m.G1
	if jL == 0 {
		goto db
	}
dc:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(cf == 1) != 0 {
		goto dd
	}
	dR = P
de:
	jQ = m.G1
	if jQ == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	j1 = m.G1
	if j1 == 1 {
		e = dO
		f = u
		g = be
		h = s
		j = w
		i = 15
		goto a
	}
	dW = dV
	goto a3
c5:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	bf = jA
	goto c6
w:
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = dT
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	dU = 4
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + dU
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = dS
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + dU
	dV = 0
	goto v
c7:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	cf = jH
	goto c8
c9:
	m.StepsLeft = b - 1
	jJ = Fn4190(m, bf)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		dS = bf
		dT = 0
		goto w
	}
	P = jJ
	goto da
db:
	jM = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = jM ^ 8192
	goto dc
dd:
	m.StepsLeft = b - 1
	jO = Fn4193(m, P)
	a = m.M
	b = m.StepsLeft
	dQ = 1
	jP = m.G1
	if jP == dQ {
		dS = P
		dT = dQ
		goto w
	}
	dR = jO
	goto de
df:
	dV = dR
	goto v
a4:
	m.StepsLeft = b
	return cg
}
func Fn7422(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, cy, cz, cA, cB, cC, E, cD, cE, cF, cG, cH, d, u, bu, bv int32
	var bw, cI, cJ, cK, cL, cM, cN, cO, f, cP, bx, aT, t, F, cQ, ac int32
	var cR, by, bz, bA, aU, cS, bB, cT, cU, aV, cV, G, cW, bC, cX, bD int32
	var cY, A, cZ, c0, c1, c2, bE, H, c3, I, c4, ad, c5, c6, c7, v int32
	var c8, ae, c9, da, bF, aW, bG, bH, bI, db, aX, bJ, dc, af, bK, bL int32
	var bM, ag, aY, aZ, a0, dd, a1, de, df, dg, dh, di, a2, dj, dk, dl int32
	var J, bN, bO, dm, dn, do, dp, dq, dr, ds, bP, dt, bQ, du, ah, ai int32
	var dv, bR, a3, dw, dx, w, dy, a4, bS, dz, bT, bU, dA, dB, dC, dD int32
	var dE, dF, a5, dG, dH, dI, bV, dJ, a6, dK, c, e, a7, K, dL, dM int32
	var bW, bX, bY, bZ, a8, a9, ba, L, dN, dO, dP, j, dQ, b0, bb, bc int32
	var b1, aj, dR, bd, dS, dT, dU, dV, dW, ak, dX, dY, dZ, d0, B, x int32
	var b2, b3, d1, d2, d3, d4, d5, d6, d7, N, d8, d9, b4, g, al, ea int32
	var b5, eb, b6, ec, ed, be, ee, k, ef, O, eg, eh, ei, ej, b7, ek int32
	var bf, el, P, em, am, an, en, b8, eo, ep, eq, er, ao, es, b9, et int32
	var eu, ca, bg, ev, ap, aq, ar, as, ew, ex, ey, ez, eA, eB, at, eC int32
	var eD, eE, cb, eF, au, eG, bh, eH, eI, eJ, eK, eL, av, eM, eN, eO int32
	var eP, C, y, cc, cd, eQ, eR, eS, eT, eU, eV, eW, Q, eX, eY, ce int32
	var h, aw, eZ, cf, e0, cg, e1, e2, bi, e3, l, e4, R, e5, e6, e7 int32
	var e8, ch, e9, bj, fa, S, fb, ax, ay, fc, ci, fd, fe, ff, fg, az int32
	var fh, cj, fi, fj, ck, bk, fk, aA, aB, aC, aD, fl, fm, fn, fo, fp int32
	var fq, aE, fr, fs, ft, cl, fu, cm, bl, bm, bn, aF, fv, aG, T, U int32
	var V, fw, fx, aH, fy, fz, fA, W, bo, aI, bp, fB, bq, fC, fD, fE int32
	var fF, fG, aJ, fH, fI, fJ, fK, D, z, cn, co, fL, fM, fN, fO, fP int32
	var fQ, fR, X, fS, fT, cp, i, aK, fU, cq, fV, cr, fW, fX, br, fY int32
	var n, fZ, Y, f0, f1, f2, f3, cs, f4, bs, f5, Z, f6, aL, aM, f7 int32
	var ct, f8, f9, ga, gb, aN, gc, cu, gd, ge, cv, bt, gf, aO, aP, aQ int32
	var aR, gg, gh, gi, gj, gk, gl, aS, gm, gn, gp, cw, gq, cx, gr, o int32
	var p, q, r, s, gs, gt, gu, gv, gw, gx, aa, gy, gz, gA int32
	ab = 0
	cy = m.G1
	if cy == 2 {
		goto v
	}
	d = l0
	u = l1
	bu = ab
	bv = ab
	bw = ab
w:
	cI = m.G1
	if cI == 2 {
		goto x
	}
	f = ab
y:
	cP = m.G1
	if cP == 0 {
		goto z
	}
	aT = bu
	t = bv
	F = bw
A:
	cQ = m.G1
	if cQ == 0 {
		goto B
	}
	ac = aT
C:
	cR = m.G1
	if cR == 0 {
		goto D
	}
	aU = ac
E:
	cS = m.G1
	bB = 0
	if base.B2i32(cS == bB)|base.B2i32(f == bB) != 0 {
		goto F
	}
	aV = aU
G:
	cV = m.G1
	if cV == 0 {
		H = aV
		goto e
	}
	G = aV
f:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 1) != 0 {
		goto H
	}
	A = G
I:
	cZ = m.G1
	if base.B2i32(cZ == 0)&(A&1) != 0 {
		goto J
	}
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 2) != 0 {
		goto K
	}
	bE = A
L:
	H = bE
e:
	c3 = m.G1
	if c3 == 0 {
		goto M
	}
	I = H
N:
	c4 = m.G1
	if c4 == 0 {
		goto O
	}
	ad = u
P:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 3) != 0 {
		goto Q
	}
	v = ad
R:
	c8 = m.G1
	if c8 != 0 {
		goto S
	}
	ae = base.B2i32(F == 0)
T:
	c9 = m.G1
	if c9 == 0 {
		goto U
	}
	ag = d
	aY = v
	aZ = ae
	a0 = t
V:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(f == 4) != 0 {
		goto W
	}
	a6 = ag
X:
	dK = m.G1
	if dK == 0 {
		goto Y
	}
	c = a6
	e = aY
	a7 = aZ
	K = a0
k:
	dL = m.G1
	if dL == 0 {
		goto Z
	}
	ba = a7
	L = K
aa:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
	j = ba
ac:
	dQ = m.G1
	if dQ == 0 {
		goto ad
	}
	aj = L
ae:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
	au = e
ag:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(f == 7) != 0 {
		goto ah
	}
	cm = aj
ai:
	bl = c
	bm = au
	bn = j
	aF = cm
l:
	fv = m.G1
	if fv == 0 {
		goto aj
	}
	aG = bl
	T = bm
	U = bn
	V = aF
g:
	fw = m.G1
	if fw == 0 {
		goto ak
	}
	aH = aG
al:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(f == 8) != 0 {
		goto am
	}
an:
	fA = m.G1
	if fA == 0 {
		goto ao
	}
	W = aH
	bo = T
	aI = U
	bp = V
m:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(f == 9) != 0 {
		goto ap
	}
	cx = W
aq:
	gr = m.G1
	if gr == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 20
	cC = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	cE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d = cD
	u = cH
	bu = cE
	bv = cF
	bw = cG
	goto w
a:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = s
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = o
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = F
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 20
	m.StepsLeft = b
	return 0
x:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	f = cO
	goto y
z:
	bx = 1
	aT = 4
	t = bx
	F = d & bx
	goto A
B:
	if F != 0 {
		H = aT
		goto e
	}
	ac = base.B2i32(d == 0)
	goto C
D:
	if ac != 0 {
		G = ac
		goto f
	}
	by = d & 2
	if by != 0 {
		G = by
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = base.B2i32(bz&31 != 10)
	if bz&31 != 10 {
		G = bA
		goto f
	}
	aU = bA
	goto E
F:
	m.StepsLeft = b - 1
	cT = Fn4282(m, d)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		o = d
		p = u
		q = aU
		r = t
		s = 0
		goto a
	}
	aV = cT
	goto G
H:
	bC = 0
	m.StepsLeft = b - 1
	cX = Fn10834(m, d, 3121, bC, bC)
	a = m.M
	b = m.StepsLeft
	bD = 1
	cY = m.G1
	if cY == bD {
		o = d
		p = u
		q = G
		r = t
		s = bD
		goto a
	}
	A = cX
	goto I
J:
	H = A >> 1
	goto e
K:
	m.StepsLeft = b - 1
	c1 = Fn7407(m, A)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		o = d
		p = u
		q = A
		r = t
		s = 2
		goto a
	}
	bE = c1
	goto L
M:
	I = base.F64_lt(base.F64_convert_i32_s(H), base.F64_add(base.F64_mul(base.F64_convert_i32_s(u), float64(-0.415241)), float64(-0.125)))
	goto N
O:
	if I != 0 {
		bl = d
		bm = u
		bn = I
		aF = t
		goto l
	}
	ad = 0 - u
	goto P
Q:
	m.StepsLeft = b - 1
	c6 = Fn7415(m, 10, ad)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		o = d
		p = ad
		q = I
		r = t
		s = 3
		goto a
	}
	v = c6
	goto R
S:
	ae = I
	goto T
U:
	if ae != 0 {
		c = d
		e = v
		a7 = ae
		K = t
		goto k
	}
	da = base.B2i32(v&1 == 0)
	if v&1 == 0 {
		c = d
		e = v
		a7 = da
		K = t
		goto k
	}
	bF = 1
	aW = d >> (uint(bF) % 32)
	bG = d >> 31
	bH = aW ^ bG
	bI = bH - bG
	db = base.I32_rem_s(bI, v>>(uint(bF)%32))
	aX = 0
	bJ = bI - db
	dc = base.B2i32(aW < aX)
	if aW < aX {
		goto as
	}
	af = bJ
at:
	bK = 0
	bL = base.B2i32(af+1073741824 < bK)
	if bL == bK {
		goto au
	}
	ag = af
	aY = bL
	aZ = dc
	a0 = bH
	goto V
as:
	af = aX - bJ
	goto at
au:
	bM = 1
	m.StepsLeft = b
	return af<<(uint(bM)%32) | bM
W:
	a1 = 0
	de = m.G1
	if de == 2 {
		goto av
	}
	J = ag
	bN = a1
	bO = a1
aw:
	dm = m.G1
	if dm == 2 {
		goto ax
	}
	bP = a1
ay:
	dt = m.G1
	if dt == 0 {
		goto az
	}
	ah = bN
	ai = bO
aA:
	dv = m.G1
	bR = 0
	if base.B2i32(dv == bR)|base.B2i32(bP == bR) != 0 {
		goto aB
	}
	w = ah
aC:
	dy = m.G1
	if dy == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dJ = m.G1
	if dJ == 1 {
		o = ag
		p = aY
		q = aZ
		r = a0
		s = 4
		goto a
	}
	a6 = bV
	goto X
av:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 12
	di = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(a2)))
	dk = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	J = dj
	bN = dk
	bO = dl
	goto aw
aE:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = J
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = ai
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	bV = 0
	goto n
ax:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bP = ds
	goto ay
az:
	bQ = J >> 31
	du = *(*int32)(unsafe.Add(a, _consts[33]))
	ah = du
	ai = bQ ^ J - bQ
	goto aA
aB:
	a3 = 1
	m.StepsLeft = b - 1
	dw = Fn4174(m, ah, a3, a3)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == a3 {
		goto aE
	}
	w = dw
	goto aC
aD:
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a4&16384 != 0 {
		goto aF
	}
	dz = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = ai
	bT = a4
	bU = 1
aG:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = bU
	if J < 0 {
		goto aH
	}
aI:
	bV = w
	goto n
aF:
	bS = a4&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	bT = bS
	bU = ai
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(w))) = bT & -8193
	goto aI
Y:
	m.StepsLeft = b
	return a6
Z:
	dM = base.B2i32(e == 0)
	if e == 0 {
		a8 = dM
		a9 = K
		goto o
	}
	bW = e & 3
	if bW != 0 {
		a8 = bW
		a9 = K
		goto o
	}
	bX = 1
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	bZ = base.B2i32(bY&31 == 4)
	if bY&31 == 4 {
		bl = c
		bm = e
		bn = bZ
		aF = bX
		goto l
	}
	a8 = bZ
	a9 = bX
o:
	ba = a8
	L = a9
	goto aa
ab:
	m.StepsLeft = b - 1
	dO = Fn7423(m, c, e)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		o = c
		p = e
		q = ba
		r = L
		s = 5
		goto a
	}
	j = dO
	goto ac
ad:
	if F != 0 {
		goto aJ
	}
	if c == 0 {
		aG = c
		T = e
		U = j
		V = L
		goto g
	}
	if c&2 != 0 {
		aG = c
		T = e
		U = j
		V = L
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb&31 != 10 {
		aG = c
		T = e
		U = j
		V = bb
		goto g
	}
	bc = bb & 8192
	if bc != 0 {
		W = c
		bo = e
		aI = j
		bp = bc
		goto m
	}
	b1 = bc
aK:
	aj = b1
	goto ae
aJ:
	b0 = base.B2i32(c < 0)
	if c < 0 {
		b1 = b0
		goto aK
	}
	W = c
	bo = e
	aI = j
	bp = b0
	goto m
af:
	bd = 0
	dS = m.G1
	if dS == 2 {
		goto aL
	}
	B = e
	x = j
	b2 = bd
	b3 = bd
aM:
	d1 = m.G1
	if d1 == 2 {
		goto aN
	}
	N = bd
aO:
	d8 = m.G1
	if d8 == 0 {
		goto aP
	}
	g = b2
	al = b3
aQ:
	ea = m.G1
	if al != 0 {
		goto aR
	}
	b5 = 1
aS:
	if b5 != 0 {
		goto aT
	}
	k = B
aU:
	ef = m.G1
	if ef != 0 {
		goto aV
	}
	O = base.B2i32(k == 0)
aW:
	eg = m.G1
	if eg == 0 {
		goto aX
	}
aY:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(N == 1) != 0 {
		goto aZ
	}
	bf = k
a0:
	el = m.G1
	if el == 0 {
		bg = bf
		goto p
	}
	P = bf
h:
	em = m.G1
	if em == 0 {
		goto a1
	}
	am = P
	an = x
a2:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(N == 2) != 0 {
		goto a3
	}
a4:
	ep = m.G1
	if ep == 0 {
		goto a5
	}
	ao = am
a6:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(N == 3) != 0 {
		goto a7
	}
	ca = ao
a8:
	bg = ca
p:
	ev = m.G1
	if ev == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eF = m.G1
	if eF == 1 {
		o = c
		p = e
		q = j
		r = aj
		s = 6
		goto a
	}
	au = cb
	goto ag
aL:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 16
	dW = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(ak)))
	dY = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	B = dX
	x = d0
	b2 = dY
	b3 = dZ
	goto aM
b:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = as
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(at))) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = ar
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	cb = 0
	goto q
aN:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	N = d7
	goto aO
aP:
	d9 = m.G0
	b4 = d9 - 16
	m.G0 = b4
	g = b4
	al = base.B2i32(B&1 == 0)
	goto aQ
aR:
	b5 = ea
	goto aS
aT:
	eb = m.G1
	b6 = 0
	if base.B2i32(eb == b6)|base.B2i32(N == b6) != 0 {
		goto ba
	}
	be = B
bb:
	ee = m.G1
	if ee == 0 {
		bg = be
		goto p
	}
	k = be
	goto aU
ba:
	m.StepsLeft = b - 1
	ec = Fn7426(m, B, x)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		ap = B
		aq = x
		ar = al
		as = 0
		goto b
	}
	be = ec
	goto bb
aV:
	O = al
	goto aW
aX:
	if O != 0 {
		P = k
		goto h
	}
	if k&2 != 0 {
		P = k
		goto h
	}
	eh = *(*int32)(unsafe.Add(a, uint32(k)))
	if eh&31 != 10 {
		P = k
		goto h
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	ej = Fn4253(m, k, x)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	ek = m.G1
	if ek == b7 {
		ap = k
		aq = x
		ar = O
		as = b7
		goto b
	}
	bf = ej
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	am = g + 12
	an = g + 8
	goto a2
a3:
	b8 = 1
	m.StepsLeft = b - 1
	Fn7386(m, am, an, b8)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == b8 {
		ap = am
		aq = an
		ar = O
		as = 2
		goto b
	}
	goto a4
a5:
	eq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = eq
	er = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ao = er
	goto a6
a7:
	b9 = 1
	m.StepsLeft = b - 1
	et = Fn10834(m, ao, 45, b9, g)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == b9 {
		ap = ao
		aq = an
		ar = O
		as = 3
		goto b
	}
	ca = et
	goto a8
a9:
	m.G0 = g + 16
	cb = bg
	goto q
ah:
	bh = 0
	eH = m.G1
	if eH == 2 {
		goto bc
	}
	C = c
	y = au
	cc = bh
	cd = bh
bd:
	eQ = m.G1
	if eQ == 2 {
		goto be
	}
	Q = bh
bf:
	eX = m.G1
	if eX == 0 {
		goto bg
	}
	h = cc
	aw = cd
bh:
	eZ = m.G1
	if aw != 0 {
		goto bi
	}
	cf = 1
bj:
	if cf != 0 {
		goto bk
	}
	l = C
bl:
	e4 = m.G1
	if e4 != 0 {
		goto bm
	}
	R = base.B2i32(l == 0)
bn:
	e5 = m.G1
	if e5 == 0 {
		goto bo
	}
bp:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(Q == 1) != 0 {
		goto bq
	}
	bj = l
br:
	fa = m.G1
	if fa == 0 {
		bk = bj
		goto r
	}
	S = bj
i:
	fb = m.G1
	if fb == 0 {
		goto bs
	}
	ax = S
	ay = y
bt:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(Q == 2) != 0 {
		goto bu
	}
bv:
	fe = m.G1
	if fe == 0 {
		goto bw
	}
	az = ax
bx:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(Q == 3) != 0 {
		goto by
	}
	ck = az
bz:
	bk = ck
r:
	fk = m.G1
	if fk == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fu = m.G1
	if fu == 1 {
		o = c
		p = au
		q = j
		r = aj
		s = 7
		goto a
	}
	cm = cl
	goto ai
bc:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 16
	eL = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(av)))
	eN = *(*int32)(unsafe.Add(a, uint32(av)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(av)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(av)+4))
	C = eM
	y = eP
	cc = eN
	cd = eO
	goto bd
c:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = aD
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aA
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aC
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	cl = 0
	goto s
be:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	Q = eW
	goto bf
bg:
	eY = m.G0
	ce = eY - 16
	m.G0 = ce
	h = ce
	aw = base.B2i32(C&1 == 0)
	goto bh
bi:
	cf = eZ
	goto bj
bk:
	e0 = m.G1
	cg = 0
	if base.B2i32(e0 == cg)|base.B2i32(Q == cg) != 0 {
		goto bB
	}
	bi = C
bC:
	e3 = m.G1
	if e3 == 0 {
		bk = bi
		goto r
	}
	l = bi
	goto bl
bB:
	m.StepsLeft = b - 1
	e1 = Fn7425(m, C, y)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		aA = C
		aB = y
		aC = aw
		aD = 0
		goto c
	}
	bi = e1
	goto bC
bm:
	R = aw
	goto bn
bo:
	if R != 0 {
		S = l
		goto i
	}
	if l&2 != 0 {
		S = l
		goto i
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if e6&31 != 10 {
		S = l
		goto i
	}
	goto bp
bq:
	m.StepsLeft = b - 1
	e8 = Fn4248(m, l, y)
	a = m.M
	b = m.StepsLeft
	ch = 1
	e9 = m.G1
	if e9 == ch {
		aA = l
		aB = y
		aC = R
		aD = ch
		goto c
	}
	bj = e8
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	ax = h + 12
	ay = h + 8
	goto bt
bu:
	ci = 1
	m.StepsLeft = b - 1
	Fn7386(m, ax, ay, ci)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == ci {
		aA = ax
		aB = ay
		aC = R
		aD = 2
		goto c
	}
	goto bv
bw:
	ff = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	az = fg
	goto bx
by:
	cj = 1
	m.StepsLeft = b - 1
	fi = Fn10834(m, az, 43, cj, h)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == cj {
		aA = az
		aB = ay
		aC = R
		aD = 3
		goto c
	}
	ck = fi
	goto bz
bA:
	m.G0 = h + 16
	cl = bk
	goto s
aj:
	m.StepsLeft = b
	return aF
ak:
	fx = *(*int32)(unsafe.Add(a, _consts[66]))
	aH = fx
	goto al
am:
	m.StepsLeft = b - 1
	Fn5036(m, aH, 25218600, 0)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		o = aH
		p = T
		q = U
		r = V
		s = 8
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	bq = 0
	fC = m.G1
	if fC == 2 {
		goto bD
	}
	D = W
	z = aI
	cn = bq
	co = bq
bE:
	fL = m.G1
	if fL == 2 {
		goto bF
	}
	X = bq
bG:
	fS = m.G1
	if fS == 0 {
		goto bH
	}
	i = cn
	aK = co
bI:
	fU = m.G1
	if aK != 0 {
		goto bJ
	}
	cq = 1
bK:
	if cq != 0 {
		goto bL
	}
	n = D
bM:
	fZ = m.G1
	if fZ != 0 {
		goto bN
	}
	Y = base.B2i32(n == 0)
bO:
	f0 = m.G1
	if f0 == 0 {
		goto bP
	}
bQ:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(X == 1) != 0 {
		goto bR
	}
	bs = n
bS:
	f5 = m.G1
	if f5 == 0 {
		bt = bs
		goto t
	}
	Z = bs
j:
	f6 = m.G1
	if f6 == 0 {
		goto bT
	}
	aL = Z
	aM = z
bU:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(X == 2) != 0 {
		goto bV
	}
bW:
	f9 = m.G1
	if f9 == 0 {
		goto bX
	}
	aN = aL
bY:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(X == 3) != 0 {
		goto bZ
	}
	cv = aN
b0:
	bt = cv
t:
	gf = m.G1
	if gf == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gq = m.G1
	if gq == 1 {
		o = W
		p = bo
		q = aI
		r = bp
		s = 9
		goto a
	}
	cx = cw
	goto aq
bD:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 16
	fG = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	fI = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	D = fH
	z = fK
	cn = fI
	co = fJ
	goto bE
d:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = aR
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = aQ
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 16
	cw = 0
	goto u
bF:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	X = fR
	goto bG
bH:
	fT = m.G0
	cp = fT - 16
	m.G0 = cp
	i = cp
	aK = base.B2i32(D&1 == 0)
	goto bI
bJ:
	cq = fU
	goto bK
bL:
	fV = m.G1
	cr = 0
	if base.B2i32(fV == cr)|base.B2i32(X == cr) != 0 {
		goto b2
	}
	br = D
b3:
	fY = m.G1
	if fY == 0 {
		bt = br
		goto t
	}
	n = br
	goto bM
b2:
	m.StepsLeft = b - 1
	fW = Fn7426(m, D, z)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		aO = D
		aP = z
		aQ = aK
		aR = 0
		goto d
	}
	br = fW
	goto b3
bN:
	Y = aK
	goto bO
bP:
	if Y != 0 {
		Z = n
		goto j
	}
	if n&2 != 0 {
		Z = n
		goto j
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if f1&31 != 10 {
		Z = n
		goto j
	}
	goto bQ
bR:
	m.StepsLeft = b - 1
	f3 = Fn4253(m, n, z)
	a = m.M
	b = m.StepsLeft
	cs = 1
	f4 = m.G1
	if f4 == cs {
		aO = n
		aP = z
		aQ = Y
		aR = cs
		goto d
	}
	bs = f3
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	aL = i + 12
	aM = i + 8
	goto bU
bV:
	ct = 1
	m.StepsLeft = b - 1
	Fn7386(m, aL, aM, ct)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == ct {
		aO = aL
		aP = aM
		aQ = Y
		aR = 2
		goto d
	}
	goto bW
bX:
	ga = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aN = gb
	goto bY
bZ:
	cu = 1
	m.StepsLeft = b - 1
	gd = Fn10834(m, aN, 45, cu, i)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == cu {
		aO = aN
		aP = aM
		aQ = Y
		aR = 3
		goto d
	}
	cv = gd
	goto b0
b1:
	m.G0 = i + 16
	cw = bt
	goto u
ar:
	m.StepsLeft = b
	return cx
}
func Fn7456(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, ea, eb, ec, ed, ee, L, ef, eg, eh, ei, C, z, b0, b1, ej int32
	var ek, el, em, en, eo, ep, f, eq, er, b2, am, d, es, V, et, b3 int32
	var b4, W, p, an, eu, b5, ao, ev, b6, a7, ew, ex, ey, ez, eA, a8 int32
	var eB, eC, eD, X, b7, b8, eE, eF, eG, eH, eI, eJ, eK, b9, eL, ca int32
	var eM, ap, aq, eN, cb, a9, eO, eP, D, eQ, ba, cc, eR, cd, ce, eS int32
	var eT, eU, eV, eW, eX, bb, eY, eZ, e0, cf, e1, Y, e2, cg, e3, e4 int32
	var e5, e6, e7, ch, e8, e9, ar, ci, fa, fb, fc, fd, fe, ff, fg, cj int32
	var fh, fi, as, at, fj, ck, fk, fl, cl, fm, fn, fo, fp, fq, fr, fs int32
	var cm, ft, fu, fv, cn, co, fw, bc, fx, Z, bd, fy, au, aa, be, av int32
	var aw, ab, ac, bf, fz, cp, fA, fB, fC, fD, fE, cq, fF, fG, ax, cr int32
	var fH, fI, fJ, fK, fL, fM, fN, cs, fO, fP, ay, az, fQ, ct, fR, fS int32
	var cu, fT, fU, fV, fW, fX, fY, fZ, cv, f0, f1, f2, cw, f3, bg, f4 int32
	var E, h, cx, f5, aA, f6, cy, f7, F, f8, aB, f9, bh, ga, gb, gc int32
	var gd, ge, bi, gf, gg, gh, ad, cz, cA, gi, gj, gk, gl, gm, gn, gp int32
	var cB, gq, cC, gr, aC, aD, gs, cD, bj, gt, gu, G, gv, bk, cE, gw int32
	var cF, cG, gx, gy, gz, gA, gB, gC, bl, gD, gE, gF, cH, gG, ae, gH int32
	var gI, gJ, bm, gK, aE, H, gL, bn, cI, cJ, bo, cK, cL, cM, cN, bp int32
	var aF, cO, cP, cQ, bq, aG, cR, cS, br, cT, cU, aH, cV, cW, cX, cY int32
	var aI, bs, gM, gN, cZ, c0, bt, gO, c1, gP, gQ, gR, gS, gT, c2, gU int32
	var bu, gV, gW, gX, gY, gZ, g0, g1, bv, g2, c3, g3, g4, aJ, g5, g6 int32
	var c4, g7, c5, g8, c6, c7, g9, ha, hb, hc, hd, he, c8, hf, hg, hh int32
	var c9, hi, da, bw, hj, db, hk, aK, aL, hl, bx, hm, hn, ho, hp, hq int32
	var N, hr, hs, ht, hu, hv, hw, by, aM, aN, aO, dc, dd, hx, hy, hz int32
	var hA, hB, hC, hD, bz, hE, hF, bA, de, hG, hH, hI, aP, aQ, bB, hJ int32
	var df, dg, hK, hL, A, hM, hN, dh, aR, aS, bC, hO, di, dj, dk, hP int32
	var dl, dm, dn, do, hQ, dp, hR, hS, dq, dr, ds, dt, hT, hU, hV, hW int32
	var hX, hY, O, hZ, h0, h1, du, h2, r, h3, aT, h4, dv, h5, bD, bE int32
	var h6, h7, aU, h8, h9, af, ag, ia, dw, ib, ic, id, ie, ig, dx, ih int32
	var ii, aV, dy, ij, ik, il, im, in, io, ip, dz, iq, ir, aW, aX, is int32
	var dA, it, iu, dB, iv, iw, ix, iy, iz, iA, iB, dC, iC, iD, iE, dD int32
	var iF, bF, iG, ah, ai, P, iH, aY, Q, iI, dE, iJ, iK, iL, iM, aj int32
	var iN, dF, iO, iP, bG, iQ, s, I, dG, iR, aZ, iS, bH, iT, iU, iV int32
	var dH, u, v, t, iW, bI, bJ, bK, iX, dI, iY, iZ, i0, i1, i2, i3 int32
	var i4, dJ, i5, i6, i7, i8, i9, ja, jb, dK, jc, jd, bL, je, dL, dM int32
	var jf, jg, jh, ji, jj, jk, jl, dN, jm, jn, jo, jp, jq, jr, js, i int32
	var j, k, l, jt, ju, jv, jw, jx, jy, R, jz, jA, jB int32
	var dO, jC, jD, c, e, g, w, dP, dQ, ak, dR, a0, a1, a2, a3, dS float64
	var a4, dT, dU, bM, dV, dW, bN, dX, q, B, jE, bO, J, K, S, T float64
	var x, y, bP, bQ, n, o float64
	var al, bR, U, dY, dZ, d0, d1, bS, d2, d3, d4, bT, bU, bV, d5, d6 int64
	var bW, bX, a5, bY, d7, bZ, d8, d9 int64
	a6 = 0
	dO = float64(0)
	ea = m.G1
	if ea == 2 {
		goto x
	}
	C = l0
	z = l1
	b0 = a6
	b1 = a6
	c = dO
	e = dO
y:
	ej = m.G1
	if ej == 2 {
		goto z
	}
	f = a6
A:
	eq = m.G1
	if eq == 0 {
		goto B
	}
	am = b0
	d = b1
C:
	es = m.G1
	if es == 0 {
		goto D
	}
	V = am
E:
	et = m.G1
	if et == 0 {
		goto F
	}
	W = C
	p = z
	an = V
G:
	eu = m.G1
	if eu == 0 {
		goto H
	}
	ao = an
I:
	ev = m.G1
	b6 = 0
	if base.B2i32(ev == b6)|base.B2i32(f == b6) != 0 {
		goto J
	}
	Y = W
K:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(f == 1) != 0 {
		goto L
	}
	bc = ao
M:
	fx = m.G1
	if fx == 0 {
		u = Y
		v = p
		t = bc
		x = c
		y = e
		goto b
	}
	Z = Y
	bd = bc
g:
	fy = m.G1
	if fy == 0 {
		goto N
	}
	ab = Z
	ac = p
	bf = bd
O:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(f == 2) != 0 {
		goto P
	}
	bg = bf
Q:
	f4 = m.G1
	if f4 == 0 {
		u = ab
		v = ac
		t = bg
		x = c
		y = e
		goto b
	}
	E = ab
	h = ac
	cx = bg
R:
	f5 = m.G1
	if f5 != 0 {
		goto S
	}
	aA = base.B2i32(h == 0)
T:
	f6 = m.G1
	if f6 == 0 {
		goto U
	}
	F = aA
V:
	f8 = m.G1
	if f8 == 0 {
		goto W
	}
	aB = E
X:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(f == 3) != 0 {
		goto Y
	}
	ae = aB
Z:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(f == 4) != 0 {
		goto aa
	}
	bm = F
ab:
	gK = m.G1
	if gK == 0 {
		u = ae
		v = h
		t = bm
		x = c
		y = e
		goto b
	}
	aE = ae
	H = bm
ac:
	gL = m.G1
	if gL == 0 {
		goto ad
	}
	aI = aE
	bs = h
	q = c
	B = e
ae:
	gM = m.G1
	if gM == 0 {
		goto af
	}
	bt = aI
ag:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(f == 5) != 0 {
		goto ah
	}
	da = bt
ai:
	bw = da
aj:
	hj = m.G1
	if hj == 0 {
		goto ak
	}
	aK = bw
	aL = bs
al:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(f == 6) != 0 {
		goto am
	}
	r = aK
an:
	h3 = m.G1
	if h3 == 0 {
		goto ao
	}
	aT = aL
ap:
	h4 = m.G1
	if h4 == 0 {
		goto aq
	}
	bE = aT
ar:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(f == 7) != 0 {
		goto as
	}
at:
	aU = bE
d:
	h8 = m.G1
	if h8 == 0 {
		goto au
	}
	af = r
	ag = aU
av:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(f == 8) != 0 {
		goto aw
	}
	bF = H
ax:
	iG = m.G1
	if iG == 0 {
		u = af
		v = ag
		t = bF
		x = q
		y = B
		goto b
	}
	ah = af
	ai = ag
	P = bF
	J = q
	K = B
e:
	iH = m.G1
	if iH == 0 {
		goto ay
	}
	aY = ah
	Q = ai
az:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(f == 9) != 0 {
		goto aA
	}
aB:
	iK = m.G1
	if iK == 0 {
		goto aC
	}
	aj = aY
aD:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(f == 10) != 0 {
		goto aE
	}
	bG = P
aF:
	iQ = m.G1
	if iQ == 0 {
		u = aj
		v = Q
		t = bG
		x = J
		y = K
		goto b
	}
	s = aj
	I = Q
	dG = bG
	S = J
	T = K
aG:
	iR = m.G1
	if iR == 0 {
		goto aH
	}
	bH = dG
aI:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(f == 11) != 0 {
		goto aJ
	}
	dH = bH
aK:
	u = s
	v = I
	t = dH
	x = S
	y = T
b:
	iW = m.G1
	if iW == 0 {
		goto aL
	}
	bI = u
	bJ = v
	bK = t
	bP = x
	bQ = y
h:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(f == 12) != 0 {
		goto aM
	}
aN:
	js = m.G1
	if js == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 32
	ee = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(L)))
	eg = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(L)+12))
	jC = *(*float64)(unsafe.Add(a, uint32(L)+16))
	jD = *(*float64)(unsafe.Add(a, uint32(L)+24))
	ei = *(*int32)(unsafe.Add(a, uint32(L)+4))
	C = ef
	z = ei
	b0 = eg
	b1 = eh
	c = jC
	e = jD
	goto y
a:
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = l
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 4
	jy = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = d
	*(*float64)(unsafe.Add(a, uint32(R)+16)) = n
	*(*float64)(unsafe.Add(a, uint32(R)+24)) = o
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 32
	m.StepsLeft = b
	return 0
z:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	f = ep
	goto A
B:
	er = m.G0
	b2 = er - 16
	m.G0 = b2
	am = base.B2i32(C&1 == 0)
	d = b2
	goto C
D:
	if am != 0 {
		s = C
		I = z
		dG = am
		S = c
		T = e
		goto aG
	}
	V = base.B2i32(z&1 == 0)
	goto E
F:
	if V != 0 {
		E = C
		h = z
		cx = V
		goto R
	}
	if z == 1 {
		bI = C
		bJ = z
		bK = V
		bP = c
		bQ = e
		goto h
	}
	b3 = 1
	b4 = C >> (uint(b3) % 32)
	W = b4
	p = z >> (uint(b3) % 32)
	an = base.B2i32(b4 != -1073741824)
	goto G
H:
	if an != 0 {
		Z = W
		bd = an
		goto g
	}
	b5 = base.B2i32(p != -1)
	if p != -1 {
		Z = W
		bd = b5
		goto g
	}
	ao = b5
	goto I
J:
	a7 = 0
	ew = m.G1
	if ew == 2 {
		goto aP
	}
	X = 1073741824
	b7 = a7
	b8 = a7
aQ:
	eE = m.G1
	if eE == 2 {
		goto aR
	}
	b9 = a7
aS:
	eL = m.G1
	if eL == 0 {
		goto aT
	}
	ap = b7
	aq = b8
aU:
	eN = m.G1
	cb = 0
	if base.B2i32(eN == cb)|base.B2i32(b9 == cb) != 0 {
		goto aV
	}
	D = ap
aW:
	eQ = m.G1
	if eQ == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e1 = m.G1
	if e1 == 1 {
		i = W
		j = p
		k = ao
		n = c
		o = e
		l = 0
		goto a
	}
	Y = cf
	goto K
aP:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 12
	eA = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(a8)))
	eC = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	X = eB
	b7 = eC
	b8 = eD
	goto aQ
aY:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = 0
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = X
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = aq
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 12
	cf = 0
	goto i
aR:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	b9 = eK
	goto aS
aT:
	ca = X >> 31
	eM = *(*int32)(unsafe.Add(a, _consts[33]))
	ap = eM
	aq = ca ^ X - ca
	goto aU
aV:
	a9 = 1
	m.StepsLeft = b - 1
	eO = Fn4174(m, ap, a9, a9)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == a9 {
		goto aY
	}
	D = eO
	goto aW
aX:
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if ba&16384 != 0 {
		goto aZ
	}
	eR = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = aq
	cd = ba
	ce = 1
a0:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = ce
	if X < 0 {
		goto a1
	}
a2:
	cf = D
	goto i
aZ:
	cc = ba&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(D))) = cc
	cd = cc
	ce = aq
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(D))) = cd & -8193
	goto a2
L:
	cg = 0
	e3 = m.G1
	if e3 == 2 {
		goto a3
	}
	ar = 1
	ci = cg
a4:
	fa = m.G1
	if fa == 2 {
		goto a5
	}
	cj = cg
a6:
	fh = m.G1
	if fh == 0 {
		goto a7
	}
	at = ci
a8:
	fj = m.G1
	ck = 0
	if base.B2i32(fj == ck)|base.B2i32(cj == ck) != 0 {
		goto a9
	}
	cl = ar
ba:
	fm = m.G1
	if fm == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	co = 1
	fw = m.G1
	if fw == co {
		i = Y
		j = p
		k = ao
		n = c
		o = e
		l = co
		goto a
	}
	bc = cn
	goto M
a3:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 8
	e7 = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(ch)))
	e9 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	ar = e8
	ci = e9
	goto a4
bc:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = ar
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = at
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 8
	cn = 0
	goto j
a5:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	cj = fg
	goto a6
a7:
	fi = m.G0
	as = fi - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(as))) = Y
	at = as
	goto a8
a9:
	m.StepsLeft = b - 1
	fk = Fn3966(m, 2, at)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto bc
	}
	cl = fk
	goto ba
bb:
	m.G0 = at + 16
	cn = cl
	goto j
N:
	au = base.I32_div_s(Z, p)
	aa = Z - au*p
	if 0 < p {
		goto bd
	}
	if aa <= 0 {
		be = aa
		av = au
		goto k
	}
be:
	be = aa + p
	av = au - 1
k:
	aw = 1
	ab = be<<(uint(aw)%32) | aw
	ac = av<<(uint(aw)%32) | aw
	bf = av
	goto O
bd:
	if aa < 0 {
		goto be
	}
	be = aa
	av = au
	goto k
P:
	cp = 0
	fA = m.G1
	if fA == 2 {
		goto bf
	}
	ax = ab
	cr = cp
bg:
	fH = m.G1
	if fH == 2 {
		goto bh
	}
	cs = cp
bi:
	fO = m.G1
	if fO == 0 {
		goto bj
	}
	az = cr
bk:
	fQ = m.G1
	ct = 0
	if base.B2i32(fQ == ct)|base.B2i32(cs == ct) != 0 {
		goto bl
	}
	cu = ax
bm:
	fT = m.G1
	if fT == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f3 = m.G1
	if f3 == 1 {
		i = ab
		j = ac
		k = bf
		n = c
		o = e
		l = 2
		goto a
	}
	bg = cw
	goto Q
bf:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 8
	fE = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(cq)))
	fG = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	ax = fF
	cr = fG
	goto bg
bo:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = 0
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = ax
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = az
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 8
	cw = 0
	goto l
bh:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	cs = fN
	goto bi
bj:
	fP = m.G0
	ay = fP - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay))) = ac
	az = ay
	goto bk
bl:
	m.StepsLeft = b - 1
	fR = Fn3966(m, 2, az)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		goto bo
	}
	cu = fR
	goto bm
bn:
	m.G0 = az + 16
	cw = cu
	goto l
S:
	aA = cx
	goto T
U:
	if aA != 0 {
		ah = E
		ai = h
		P = aA
		J = c
		K = e
		goto e
	}
	cy = h & 2
	if cy != 0 {
		ah = E
		ai = h
		P = cy
		J = c
		K = e
		goto e
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(h)))
	F = f7&31 - 4
	goto V
W:
	switch F {
	case 0:
		aE = E
		H = F
		goto ac
	default:
		ah = E
		ai = h
		P = F
		J = c
		K = e
		goto e
	case 6:
	}
	aB = E >> 1
	goto X
Y:
	bh = 0
	ga = m.G1
	if ga == 2 {
		goto bp
	}
	ad = aB
	cz = bh
	cA = bh
bq:
	gi = m.G1
	if gi == 2 {
		goto br
	}
	cB = bh
bs:
	gq = m.G1
	if gq == 0 {
		goto bt
	}
	aC = cz
	aD = cA
bu:
	gs = m.G1
	cD = 0
	if base.B2i32(gs == cD)|base.B2i32(cB == cD) != 0 {
		goto bv
	}
	G = aC
bw:
	gv = m.G1
	if gv == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gG = m.G1
	if gG == 1 {
		i = aB
		j = h
		k = F
		n = c
		o = e
		l = 3
		goto a
	}
	ae = cH
	goto Z
bp:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 12
	ge = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(bi)))
	gg = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	ad = gf
	cz = gg
	cA = gh
	goto bq
by:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = 0
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ad
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = aD
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 12
	cH = 0
	goto m
br:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	cB = gp
	goto bs
bt:
	cC = ad >> 31
	gr = *(*int32)(unsafe.Add(a, _consts[33]))
	aC = gr
	aD = cC ^ ad - cC
	goto bu
bv:
	bj = 1
	m.StepsLeft = b - 1
	gt = Fn4174(m, aC, bj, bj)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == bj {
		goto by
	}
	G = gt
	goto bw
bx:
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if bk&16384 != 0 {
		goto bz
	}
	gw = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = aD
	cF = bk
	cG = 1
bA:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = cG
	if ad < 0 {
		goto bB
	}
bC:
	cH = G
	goto m
bz:
	cE = bk&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(G))) = cE
	cF = cE
	cG = aD
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(G))) = cF & -8193
	goto bC
aa:
	m.StepsLeft = b - 1
	gI = Fn4264(m, ae, h)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		i = ae
		j = h
		k = F
		n = c
		o = e
		l = 4
		goto a
	}
	bm = gI
	goto ab
ad:
	g = *(*float64)(unsafe.Add(a, uint32(h+12)))
	bn = base.F64_eq(g, g)
	if bn == 0 {
		goto bD
	}
	if base.F64_eq(g, float64(0)) != 0 {
		bI = aE
		bJ = bn
		bK = H
		bP = c
		bQ = g
		goto h
	}
	cI = aE >> 1
	w = base.F64_convert_i32_s(cI)
	al = base.I64_reinterpret_f64(g)
	bR = al << 1
	if bR == 0 {
		goto n
	}
	if base.F64_ne(g, g) != 0 {
		goto n
	}
	U = base.I64_reinterpret_f64(w)
	cJ = 2047
	bo = base.I32_wrap_i64(int64(uint64(U)>>52)) & cJ
	if bo != cJ {
		goto bE
	}
n:
	dP = base.F64_mul(w, g)
	ak = base.F64_div(dP, dP)
c:
	cV = base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000)))
	if cV != 0 {
		goto bF
	}
	dR = w
bG:
	if cI != 0 {
		goto bH
	}
	a0 = w
bI:
	a1 = base.F64_div(base.F64_sub(w, a0), g)
	d9 = base.I64_reinterpret_f64(a1)
	cW = base.I32_wrap_i64(int64(uint64(d9)>>52)) & 2047
	if uint32(cW) <= 1074 {
		goto bJ
	}
	dU = a1
bK:
	bM = dU
bL:
	cX = base.F64_lt(base.F64_mul(g, a0), float64(0))
	if cX != 0 {
		goto bM
	}
	dV = bM
bN:
	if cX != 0 {
		goto bO
	}
	dW = math.Float64frombits(uint64(0x8000000000000000))
bP:
	cY = cV
	bN = dV
	dX = base.F64_add(a0, dW)
bQ:
	aI = base.B2i32(base.F64_lt(bN, float64(1.073741824e+09)) == 0)
	bs = cY
	q = bN
	B = dX
	goto ae
bD:
	cY = bn
	bN = g
	dX = g
	goto bQ
bE:
	dY = U << 1
	if uint64(dY) <= uint64(bR) {
		goto bR
	}
	cK = base.I32_wrap_i64(int64(uint64(al)>>52)) & 2047
	if bo == 0 {
		goto bS
	}
	aF = bo
	bS = U&4503599627370495 | 4503599627370496
bT:
	if cK == 0 {
		goto bU
	}
	aG = cK
	bT = al&4503599627370495 | 4503599627370496
bV:
	if aG < aF {
		goto bW
	}
	bW = bS
	br = aF
bX:
	bX = bW - bT
	if bX < 0 {
		a5 = bW
		goto o
	}
	if bX != 0 {
		a5 = bX
		goto o
	}
	ak = base.F64_mul(w, float64(0))
	goto c
bR:
	if bR == dY {
		goto bY
	}
	dQ = w
bZ:
	ak = dQ
	goto c
bY:
	dQ = base.F64_mul(w, float64(0))
	goto bZ
bS:
	cL = 0
	dZ = U << 12
	if 0 <= dZ {
		goto b0
	}
	bp = cL
b1:
	aF = bp
	bS = U << (uint(base.I64_extend_i32_u(1-bp)) % 64)
	goto bT
b0:
	d0 = dZ
	cM = cL
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = cM - 1
	d1 = d0 << 1
	if 0 <= d1 {
		d0 = d1
		cM = cN
		goto b2
	}
	bp = cN
	goto b1
bU:
	cO = 0
	d2 = al << 12
	if 0 <= d2 {
		goto b3
	}
	bq = cO
b4:
	aG = bq
	bT = al << (uint(base.I64_extend_i32_u(1-bq)) % 64)
	goto bV
b3:
	d3 = d2
	cP = cO
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = cP - 1
	d4 = d3 << 1
	if 0 <= d4 {
		d3 = d4
		cP = cQ
		goto b5
	}
	bq = cQ
	goto b4
bW:
	bU = bS
	cR = aF
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = bU - bT
	if bV < 0 {
		d5 = bU
		goto p
	}
	if bV != 0 {
		d5 = bV
		goto p
	}
	ak = base.F64_mul(w, float64(0))
	goto c
b7:
	bW = d6
	br = aG
	goto bX
p:
	d6 = d5 << 1
	cS = cR - 1
	if aG < cS {
		bU = d6
		cR = cS
		goto b6
	}
	goto b7
o:
	if uint64(a5) <= 4503599627370495 {
		goto b8
	}
	bZ = a5
	aH = br
b9:
	if 0 < aH {
		goto ca
	}
	d8 = int64(uint64(bZ) >> (uint(base.I64_extend_i32_u(1-aH)) % 64))
cb:
	ak = base.F64_reinterpret_i64(U&int64(-9223372036854775807-1) | d8)
	goto c
b8:
	bY = a5
	cT = br
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = cT - 1
	d7 = bY << 1
	if uint64(bY) < 2251799813685248 {
		bY = d7
		cT = cU
		goto cc
	}
	bZ = d7
	aH = cU
	goto b9
ca:
	d8 = bZ - 4503599627370496 | base.I64_extend_i32_u(aH)<<52
	goto cb
bF:
	dR = ak
	goto bG
bH:
	a0 = dR
	goto bI
bJ:
	if uint32(cW) <= 1021 {
		goto cd
	}
	a2 = base.F64_abs(a1)
	a3 = base.F64_sub(base.F64_add(base.F64_add(a2, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), a2)
	if base.F64_gt(a3, float64(0.5)) != 0 {
		goto ce
	}
	dS = base.F64_add(a2, a3)
	if base.F64_le(a3, float64(-0.5)) == 0 {
		a4 = dS
		goto q
	}
	a4 = base.F64_add(dS, float64(1))
q:
	if d9 < 0 {
		goto cf
	}
	dT = a4
cg:
	dU = dT
	goto bK
cd:
	bM = base.F64_mul(a1, float64(0))
	goto bL
ce:
	a4 = base.F64_add(base.F64_add(a2, a3), float64(-1))
	goto q
cf:
	dT = base.F64_neg(a4)
	goto cg
bM:
	dV = base.F64_add(bM, float64(-1))
	goto bN
bO:
	dW = g
	goto bP
af:
	if aI != 0 {
		c0 = aI
		goto r
	}
	gN = base.B2i32(base.F64_ge(q, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(q, float64(-1.073741824e+09)) == 0 {
		c0 = gN
		goto r
	}
	cZ = 1
	bw = base.I32_trunc_sat_f64_s(q)<<(uint(cZ)%32) | cZ
	goto aj
r:
	bt = c0
	goto ag
ah:
	c1 = 0
	gP = m.G1
	if gP == 2 {
		goto ch
	}
	bO = q
	bu = c1
ci:
	gV = m.G1
	if gV == 2 {
		goto cj
	}
	bv = c1
ck:
	g2 = m.G1
	c3 = 0
	if base.B2i32(g2 == c3)|base.B2i32(bv == c3) != 0 {
		goto cl
	}
	aJ = bu
cm:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(bv == 1) != 0 {
		goto cn
	}
	c5 = aJ
co:
	g8 = m.G1
	if g8 == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hi = m.G1
	if hi == 1 {
		i = bt
		j = bs
		k = H
		n = q
		o = B
		l = 5
		goto a
	}
	da = c9
	goto ai
ch:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 12
	gT = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(gT)))
	jE = *(*float64)(unsafe.Add(a, uint32(c2)))
	gU = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	bO = jE
	bu = gU
	goto ci
t:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = c7
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*float64)(unsafe.Add(a, uint32(c8))) = bO
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = c6
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	c9 = 0
	goto s
cj:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	bv = g1
	goto ck
cl:
	m.StepsLeft = b - 1
	g3 = Fn4232(m, bO)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		c6 = bu
		c7 = 0
		goto t
	}
	aJ = g3
	goto cm
cn:
	m.StepsLeft = b - 1
	g6 = Fn4193(m, aJ)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	g7 = m.G1
	if g7 == c4 {
		c6 = aJ
		c7 = c4
		goto t
	}
	c5 = g6
	goto co
cp:
	c9 = c5
	goto s
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bw
	db = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = db
	hk = *(*int32)(unsafe.Add(a, _consts[68]))
	aK = db
	aL = hk
	goto al
am:
	bx = 0
	hm = m.G1
	if hm == 2 {
		goto cq
	}
	by = aK
	aM = aL
	aN = 4
	aO = 20
	dc = bx
	dd = bx
cr:
	hx = m.G1
	if hx == 2 {
		goto cs
	}
	bz = bx
ct:
	hE = m.G1
	if hE == 0 {
		goto cu
	}
	aP = by
	aQ = dc
	bB = dd
cv:
	hJ = m.G1
	df = 0
	if base.B2i32(hJ == df)|base.B2i32(bz == df) != 0 {
		goto cw
	}
	A = aP
cx:
	hM = m.G1
	hN = m.G1
	if hN != 0 {
		goto cy
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if A&3 != 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if aR&31 != 26 {
		goto f
	}
	if aR&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aR & -131078
	dj = aR
	dk = dh
cz:
	hP = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	dl = dj
	dm = dk
	dn = base.B2i32(hP&64 == 0)
cA:
	if dn != 0 {
		goto cB
	}
	do = 1
cC:
	if do != 0 {
		goto cD
	}
cE:
	hS = m.G1
	if hS == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	h2 = m.G1
	if h2 == 1 {
		i = aK
		j = aL
		k = H
		n = q
		o = B
		l = 6
		goto a
	}
	r = du
	goto an
cq:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 24
	hq = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(N)))
	hs = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(N)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(N)+16))
	hv = *(*int32)(unsafe.Add(a, uint32(N)+20))
	hw = *(*int32)(unsafe.Add(a, uint32(N)+4))
	by = hr
	aM = hw
	aN = hs
	aO = ht
	dc = hu
	dd = hv
	goto cr
v:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = dt
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(O))) = dq
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = dr
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ds
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = bB
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 24
	du = 0
	goto u
cs:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	bz = hD
	goto ct
cu:
	hF = m.G0
	bA = hF - 16
	m.G0 = bA
	de = 12
	hG = *(*int32)(unsafe.Add(a, uint32(by+28)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG+de)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH+328)))
	aP = hI
	aQ = bA
	bB = bA + de
	goto cv
cw:
	dg = 1
	m.StepsLeft = b - 1
	hK = Fn5599(m, aP, aM, aN, dg, aO, bB)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == dg {
		dq = aP
		dr = aN
		ds = aO
		dt = 0
		goto v
	}
	A = hK
	goto cx
cy:
	dl = aN
	dm = aO
	dn = aM
	goto cA
f:
	aS = int32(uint32(dh-12) >> 2)
	bC = 127
	hO = base.B2i32(uint32(aS) < uint32(bC))
	if uint32(aS) < uint32(bC) {
		goto cG
	}
	di = bC
cH:
	*(*int32)(unsafe.Add(a, uint32(A+8))) = di<<19 | 1610612736
	dj = hO
	dk = aS
	goto cz
cG:
	di = aS
	goto cH
cB:
	do = hM
	goto cC
cD:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(bz == 1) != 0 {
		goto cI
	}
cJ:
	goto cE
cI:
	m.StepsLeft = b - 1
	Fn5600(m, A)
	a = m.M
	b = m.StepsLeft
	dp = 1
	hR = m.G1
	if hR == dp {
		dq = A
		dr = dl
		ds = dm
		dt = dp
		goto v
	}
	goto cJ
cF:
	m.G0 = aQ + 16
	du = A
	goto u
ao:
	*(*float64)(unsafe.Add(a, uint32(r+12))) = B
	aT = base.B2i32(r == 0)
	goto ap
aq:
	if aT != 0 {
		aU = aT
		goto d
	}
	dv = r & 3
	if dv != 0 {
		aU = dv
		goto d
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	bD = h5 & 8
	if bD != 0 {
		aU = bD
		goto d
	}
	bE = bD
	goto ar
as:
	m.StepsLeft = b - 1
	Fn10560(m, r)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		i = r
		j = bE
		k = H
		n = q
		o = B
		l = 7
		goto a
	}
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = h9
	ag = r
	goto av
aw:
	dw = 0
	ib = m.G1
	if ib == 2 {
		goto cK
	}
	aV = ag
	dy = dw
cL:
	ij = m.G1
	if ij == 2 {
		goto cM
	}
	dz = dw
cN:
	iq = m.G1
	if iq == 0 {
		goto cO
	}
	aX = dy
cP:
	is = m.G1
	dA = 0
	if base.B2i32(is == dA)|base.B2i32(dz == dA) != 0 {
		goto cQ
	}
	dB = aV
cR:
	iv = m.G1
	if iv == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iF = m.G1
	if iF == 1 {
		i = af
		j = ag
		k = H
		n = q
		o = B
		l = 8
		goto a
	}
	bF = dD
	goto ax
cK:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 8
	ig = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(dx)))
	ii = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	aV = ih
	dy = ii
	goto cL
cT:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = 0
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = aV
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = aX
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 8
	dD = 0
	goto w
cM:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	dz = ip
	goto cN
cO:
	ir = m.G0
	aW = ir - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW))) = af
	aX = aW
	goto cP
cQ:
	m.StepsLeft = b - 1
	it = Fn3966(m, 2, aX)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		goto cT
	}
	dB = it
	goto cR
cS:
	m.G0 = aX + 16
	dD = dB
	goto w
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	aY = d + 12
	Q = d + 8
	goto az
aA:
	dE = 1
	m.StepsLeft = b - 1
	Fn7386(m, aY, Q, dE)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == dE {
		i = aY
		j = Q
		k = P
		n = J
		o = K
		l = 9
		goto a
	}
	goto aB
aC:
	iL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = iM
	goto aD
aE:
	dF = 1
	m.StepsLeft = b - 1
	iO = Fn10834(m, aj, 3713, dF, d)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == dF {
		i = aj
		j = Q
		k = P
		n = J
		o = K
		l = 10
		goto a
	}
	bG = iO
	goto aF
aH:
	aZ = 2
	if s == 0 {
		u = s
		v = I
		t = aZ
		x = S
		y = T
		goto b
	}
	if s&2 != 0 {
		u = s
		v = I
		t = aZ
		x = S
		y = T
		goto b
	}
	iS = *(*int32)(unsafe.Add(a, uint32(s)))
	if iS&31 != 10 {
		u = s
		v = I
		t = aZ
		x = S
		y = T
		goto b
	}
	bH = aZ
	goto aI
aJ:
	m.StepsLeft = b - 1
	iU = Fn4264(m, s, I)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		i = s
		j = I
		k = bH
		n = S
		o = T
		l = 11
		goto a
	}
	dH = iU
	goto aK
aL:
	m.G0 = d + 16
	m.StepsLeft = b
	return t
aM:
	dI = 0
	iY = m.G1
	if iY == 2 {
		goto cU
	}
	dJ = dI
cV:
	i5 = m.G1
	if i5 == 2 {
		goto cW
	}
	dK = dI
cX:
	jc = m.G1
	if jc == 0 {
		goto cY
	}
	bL = dJ
cZ:
	je = m.G1
	dL = 0
	if base.B2i32(je == dL)|base.B2i32(dK == dL) != 0 {
		goto c0
	}
c1:
	jg = m.G1
	if jg == 0 {
		goto c2
	}
c3:
	jr = m.G1
	if jr == 1 {
		i = bI
		j = bJ
		k = bK
		n = bP
		o = bQ
		l = 12
		goto a
	}
	goto aN
cU:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 4
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	dJ = i4
	goto cV
c4:
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = dM
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	dN = 4
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + dN
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = bL
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + dN
	goto c3
cW:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 4
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	dK = jb
	goto cX
cY:
	jd = *(*int32)(unsafe.Add(a, _consts[70]))
	bL = jd
	goto cZ
c0:
	dM = 0
	m.StepsLeft = b - 1
	Fn5036(m, bL, 25341776, dM)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		goto c4
	}
	goto c1
c2:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7505(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cJ, cK, cL, cM, cN, w, cO, cP, cQ, cR, cS, cT, cU, cV, ab int32
	var ac, P, bH, bI, d, h, e, cW, cX, cY, cZ, c0, c1, c2, g, c3 int32
	var c4, bJ, ad, f, c5, Q, bK, c6, ae, af, aL, aM, c7, bL, c8, c9 int32
	var x, y, s, ag, da, bM, bN, aN, db, aO, dc, dd, de, df, dg, aP int32
	var dh, di, dj, ah, F, bO, dk, dl, dm, dn, do, dp, dq, bP, dr, ds int32
	var bQ, G, dt, bR, du, dv, z, dw, bS, bT, dx, dy, aQ, bU, ai, aR int32
	var R, aS, bV, bW, dz, aT, dA, bX, aU, dB, dC, dD, dE, dF, dG, aV int32
	var dH, dI, dJ, bY, bZ, dK, aj, dL, b0, aW, dM, b1, dN, dO, dP, dQ int32
	var dR, b2, dS, dT, S, aX, dU, dV, dW, dX, dY, dZ, d0, aY, d1, b3 int32
	var d2, d3, T, d4, d5, b4, d6, aZ, d7, b5, d8, d9, b6, b7, b8, ea int32
	var eb, ec, ed, ee, ef, b9, eg, eh, ei, ca, ej, cb, U, A, c, t int32
	var ek, ak, el, a0, cc, cd, em, en, a1, al, eo, am, ep, eq, er, ce int32
	var es, et, V, eu, a2, ev, ew, ex, ey, ez, an, eA, eB, eC, eD, ao int32
	var a3, cf, cg, eE, eF, eG, eH, eI, eJ, eK, ch, eL, eM, eN, a4, a5 int32
	var eO, ci, eP, eQ, cj, eR, eS, eT, eU, eV, eW, eX, ap, eY, eZ, e0 int32
	var ck, e1, a6, e2, aq, a7, e3, cl, e4, e5, e6, e7, e8, a8, e9, fa int32
	var fb, ar, a9, ba, fc, fd, fe, ff, fg, fh, fi, bb, fj, cm, fk, fl int32
	var bc, fm, cn, fn, fo, co, cp, fp, fq, fr, fs, ft, fu, bd, fv, fw int32
	var fx, fy, fz, cq, W, fA, fB, as, fC, fD, fE, at, fF, fG, cr, B int32
	var au, fH, fI, fJ, r, fK, X, fL, fM, fN, av, aw, fO, fP, fQ, u int32
	var cs, fR, ct, be, fS, bf, fT, fU, fV, fW, fX, ax, fY, fZ, f0, f1 int32
	var ay, bg, bh, cu, f2, f3, f4, f5, f6, f7, f8, cv, f9, ga, bi, gb int32
	var cw, gc, gd, cx, ge, gf, gg, gh, gi, gj, gk, az, gl, gm, gn, cy int32
	var gp, v, gq, bj, gr, gs, gt, cz, Y, aA, D, gu, gv, gw, cA, gx int32
	var gy, gz, bk, gA, aB, H, gB, gC, gD, Z, gE, gF, gG, aC, aD, gH int32
	var gI, gJ, cB, bl, bm, bn, bo, bp, gK, aE, gL, bq, gM, gN, gO, gP int32
	var gQ, aF, gR, gS, gT, gU, aG, br, cC, cD, gV, gW, gX, gY, gZ, g0 int32
	var g1, cE, g2, g3, g4, bs, bt, g5, cF, g6, g7, cG, g8, g9, ha, hb int32
	var hc, hd, he, aH, hf, hg, hh, cH, hi, cI, bu, aI, bv, bw, bx, by int32
	var hj, aa, I, J, K, L, N, O, hk, hl, aJ, hm, hn, ho, bz, bA int32
	var aK, bB, bC, bD, bE, hp, hq, bF, bG, hr, hs, ht, i, j, k, l int32
	var n, o, p, q, hu, hv, hw, hx, hy, hz, C, hA, hB, hC int32
	E = 0
	cJ = m.G1
	if cJ == 2 {
		goto o
	}
	ab = l0
	ac = l1
	P = l2
	bH = E
	bI = E
	d = E
	h = E
	e = E
p:
	cW = m.G1
	if cW == 2 {
		goto q
	}
	g = E
r:
	c3 = m.G1
	if c3 == 0 {
		goto s
	}
	ad = bH
	f = bI
t:
	c5 = m.G1
	if c5 == 0 {
		goto u
	}
	ae = ab
	af = ac
	aL = P
	aM = ad
v:
	c7 = m.G1
	bL = 0
	if base.B2i32(c7 == bL)|base.B2i32(g == bL) != 0 {
		goto w
	}
x:
	c9 = m.G1
	if c9 == 0 {
		goto y
	}
	x = ae
	y = af
	s = aL
	ag = aM
z:
	da = m.G1
	if da == 0 {
		goto A
	}
	aN = ag
B:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
	aj = aN
D:
	dL = m.G1
	if dL == 0 {
		goto E
	}
	aW = aj
F:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	cb = s
H:
	U = x
	A = y
	c = cb
	t = aW
I:
	ek = m.G1
	if ek == 0 {
		goto J
	}
	ak = U
K:
	el = m.G1
	if el == 0 {
		goto L
	}
	am = ak
M:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
O:
	er = m.G1
	if er == 0 {
		goto P
	}
	ce = am
Q:
	es = m.G1
	if es == 0 {
		goto R
	}
	V = ce
S:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 4) != 0 {
		goto T
	}
	a6 = A
U:
	e2 = m.G1
	if e2 == 0 {
		bu = V
		aI = a6
		bv = t
		bw = d
		bx = h
		by = e
		goto c
	}
	aq = V
	a7 = a6
V:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
X:
	fz = m.G1
	if fz == 0 {
		goto Y
	}
	cq = aq
	W = a7
Z:
	fA = m.G1
	if fA == 0 {
		goto aa
	}
	as = cq
ab:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(g == 6) != 0 {
		goto ac
	}
	at = as
ad:
	fF = m.G1
	if fF == 0 {
		goto ae
	}
	cr = at
af:
	B = cr
	au = W
d:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
	r = h
ah:
	fK = m.G1
	if fK != 0 {
		goto ai
	}
	X = r + 401
aj:
	fL = m.G1
	if fL == 0 {
		goto ak
	}
	av = B
	aw = X
al:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(g == 8) != 0 {
		goto am
	}
an:
	fQ = m.G1
	if fQ == 0 {
		goto ao
	}
	u = av
	cs = aw
ap:
	fR = m.G1
	if fR == 0 {
		goto aq
	}
	be = cs
ar:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(g == 9) != 0 {
		goto as
	}
	v = be
at:
	gq = m.G1
	if gq == 0 {
		goto au
	}
	Y = t
	aA = d
	D = e
av:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(g == 10) != 0 {
		goto aw
	}
	cA = aA
ax:
	gx = m.G1
	if gx == 0 {
		goto ay
	}
	aB = Y
	H = cA
az:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(g == 11) != 0 {
		goto aA
	}
	Z = aB
aB:
	gE = m.G1
	if gE == 0 {
		goto aC
	}
	aC = u
	aD = v
aD:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(g == 12) != 0 {
		goto aE
	}
aF:
	gJ = m.G1
	if gJ == 0 {
		goto aG
	}
	cB = aC
	bl = aD
	bm = Z
	bn = H
	bo = r
	bp = D
aH:
	gK = m.G1
	if gK != 0 {
		goto aI
	}
	aE = f + 79
aJ:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(g == 13) != 0 {
		goto aK
	}
	cI = bl
aL:
	bu = aE
	aI = cI
	bv = bm
	bw = bn
	bx = bo
	by = bp
c:
	hj = m.G1
	if hj == 0 {
		goto aM
	}
	aa = bu
	I = aI
	J = c
	K = bv
	L = bw
	N = bx
	O = by
b:
	hk = m.G1
	if hk == 0 {
		goto aN
	}
	aJ = aa
aO:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(g == 14) != 0 {
		goto aP
	}
aQ:
	ho = m.G1
	if ho == 0 {
		goto aR
	}
	bz = aJ
	bA = I
	aK = J
	bB = K
	bC = L
	bD = N
	bE = O
e:
	hp = m.G1
	if hp == 0 {
		goto aS
	}
	bF = bz
	bG = bA
aT:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(g == 15) != 0 {
		goto aU
	}
aV:
	ht = m.G1
	if ht == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 32
	cN = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(w)))
	cP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(w)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ab = cO
	ac = cV
	P = cP
	bH = cR
	bI = cQ
	d = cS
	h = cT
	e = cU
	goto p
a:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = q
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = p
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 32
	m.StepsLeft = b
	return 0
q:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	g = c2
	goto r
s:
	c4 = m.G0
	bJ = c4 - 80
	m.G0 = bJ
	ad = base.B2i32(P&1 == 0)
	f = bJ
	goto t
u:
	if ad != 0 {
		x = ab
		y = ac
		s = P
		ag = ad
		goto z
	}
	Q = P >> 1
	bK = base.B2i32(0 <= Q)
	if 0 <= Q {
		U = ab
		A = ac
		c = Q
		t = bK
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = Q
	c6 = *(*int32)(unsafe.Add(a, _consts[71]))
	ae = c6
	af = f - -64
	aL = Q
	aM = bK
	goto v
w:
	m.StepsLeft = b - 1
	Fn5036(m, ae, 25273732, af)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		i = ae
		j = af
		k = aL
		l = aM
		n = d
		o = h
		p = e
		q = 0
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if s == 0 {
		aa = x
		I = y
		J = s
		K = ag
		L = d
		N = h
		O = e
		goto b
	}
	if s&2 != 0 {
		aa = x
		I = y
		J = s
		K = ag
		L = d
		N = h
		O = e
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	bN = base.B2i32(bM&8223 != 8202)
	if bM&8223 != 8202 {
		aa = x
		I = y
		J = s
		K = bN
		L = d
		N = h
		O = e
		goto b
	}
	aN = bN
	goto B
C:
	aO = 0
	dc = m.G1
	if dc == 2 {
		goto aX
	}
	ah = s
	F = aO
	bO = aO
aY:
	dk = m.G1
	if dk == 2 {
		goto aZ
	}
	bP = aO
a0:
	dr = m.G1
	if dr == 0 {
		goto a1
	}
	G = bO
a2:
	dt = m.G1
	bR = 0
	if base.B2i32(dt == bR)|base.B2i32(bP == bR) != 0 {
		goto a3
	}
	z = ah
a4:
	dw = m.G1
	if dw == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bZ = 1
	dK = m.G1
	if dK == bZ {
		i = x
		j = y
		k = s
		l = aN
		n = d
		o = h
		p = e
		q = bZ
		goto a
	}
	aj = bY
	goto D
aX:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(aP)))
	di = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ah = dh
	F = dj
	bO = di
	goto aY
a6:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ah
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = G
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	bY = 0
	goto f
aZ:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bP = dq
	goto a0
a1:
	ds = m.G0
	bQ = ds - 16
	m.G0 = bQ
	G = bQ
	goto a2
a3:
	m.StepsLeft = b - 1
	du = Fn7627(m, ah)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto a6
	}
	z = du
	goto a4
a5:
	if z&1 != 0 {
		goto a7
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if bT&16384 == 0 {
		goto a8
	}
	aQ = z + 12
	bU = int32(uint32(bT)>>15) & 511
a9:
	ai = aQ
	aR = bU<<2 + aQ
ba:
	R = aR
	aS = ai - aR
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(R) <= uint32(ai) {
		goto bc
	}
	bV = 4
	bW = R - bV
	dz = *(*int32)(unsafe.Add(a, uint32(bW)))
	if dz == 0 {
		R = bW
		aS = aS + bV
		goto bb
	}
bc:
	if R == ai {
		goto bd
	}
	dA = *(*int32)(unsafe.Add(a, uint32(R-4)))
	bX = base.I32_clz(dA)
	if F != 0 {
		goto be
	}
bf:
	aU = 0 - (aS + int32(uint32(bX)>>3))
g:
	m.G0 = G + 16
	bY = aU
	goto f
a7:
	bS = z >> 31
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = z>>1 ^ bS - bS
	ai = G + 12
	aR = G + 16
	goto ba
a8:
	dx = *(*int32)(unsafe.Add(a, uint32(z+16)))
	dy = *(*int32)(unsafe.Add(a, uint32(z+12)))
	aQ = dx
	bU = dy
	goto a9
bd:
	aT = 0
	if F == aT {
		aU = aT
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	aU = aT
	goto g
be:
	*(*int32)(unsafe.Add(a, uint32(F))) = bX & 7
	goto bf
E:
	b0 = base.B2i32(4 < uint32(aj))
	if 4 < uint32(aj) {
		aa = x
		I = y
		J = s
		K = b0
		L = d
		N = h
		O = e
		goto b
	}
	aW = b0
	goto F
G:
	b1 = 0
	dN = m.G1
	if dN == 2 {
		goto bg
	}
	S = s
	aX = b1
bh:
	dU = m.G1
	if dU == 2 {
		goto bi
	}
	aY = b1
bj:
	d1 = m.G1
	b3 = 0
	if base.B2i32(d1 == b3)|base.B2i32(aY == b3) != 0 {
		goto bk
	}
	T = aX
bl:
	d4 = m.G1
	if d4 == 0 {
		goto bm
	}
	aZ = S
bn:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(aY == 1) != 0 {
		goto bo
	}
bp:
	d9 = m.G1
	if d9 == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ej = m.G1
	if ej == 1 {
		i = x
		j = y
		k = s
		l = aW
		n = d
		o = h
		p = e
		q = 2
		goto a
	}
	cb = ca
	goto H
bg:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 8
	dR = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(b2)))
	dT = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	S = dS
	aX = dT
	goto bh
i:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = b8
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = b6
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b7
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 8
	ca = 0
	goto h
bi:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aY = d0
	goto bj
bk:
	m.StepsLeft = b - 1
	d2 = Fn4226(m, S, 25248694)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		b6 = S
		b7 = aX
		b8 = 0
		goto i
	}
	T = d2
	goto bl
bm:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if d5&32 != 0 {
		goto br
	}
	if 2147483648 < uint32(T) {
		goto bs
	}
	b4 = 0 - T
bt:
	ca = b4
	goto h
bs:
	d6 = *(*int32)(unsafe.Add(a, _consts[71]))
	aZ = d6
	goto bn
br:
	b4 = T
	goto bt
bo:
	m.StepsLeft = b - 1
	Fn5036(m, aZ, 25248671, 0)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	d8 = m.G1
	if d8 == b5 {
		b6 = aZ
		b7 = T
		b8 = b5
		goto i
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	switch U {
	case 0:
	case 1:
		cq = U
		W = A
		goto Z
	default:
		aq = U
		a7 = A
		goto V
	}
	ak = base.B2i32(uint32(c) < 256)
	goto K
L:
	if ak != 0 {
		ce = ak
		goto Q
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[72]))
	if a0 != 0 {
		al = a0
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, _consts[73]))
	if cc < 0 {
		al = a0
		goto j
	}
	cd = cc & 16777215
	em = *(*int32)(unsafe.Add(a, _consts[40]))
	if cd < em {
		goto bu
	}
	a1 = 0
bv:
	*(*int32)(unsafe.Add(a, _consts[72])) = a1
	al = a1
j:
	if al != 0 {
		B = al
		au = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	eo = *(*int32)(unsafe.Add(a, _consts[71]))
	am = eo
	goto M
bu:
	en = *(*int32)(unsafe.Add(a, uint32(cd<<4)+uint32(_consts[41])))
	a1 = en
	goto bv
N:
	m.StepsLeft = b - 1
	Fn5036(m, am, 25273686, f)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		i = am
		j = A
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*uint8)(unsafe.Add(a, uint32(f)+79)) = uint8(c)
	et = base.B2i32(127 < uint32(c))
	if 127 < uint32(c) {
		cB = et
		bl = A
		bm = t
		bn = d
		bo = h
		bp = e
		goto aH
	}
	V = f + 79
	goto S
T:
	a2 = 0
	ev = m.G1
	if ev == 2 {
		goto bw
	}
	ao = V
	a3 = 1
	cf = a2
	cg = a2
bx:
	eE = m.G1
	if eE == 2 {
		goto by
	}
	ch = a2
bz:
	eL = m.G1
	if eL == 0 {
		goto bA
	}
	a4 = cf
	a5 = cg
bB:
	eO = m.G1
	ci = 0
	if base.B2i32(eO == ci)|base.B2i32(ch == ci) != 0 {
		goto bC
	}
	cj = ao
bD:
	eR = m.G1
	if eR == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e1 = m.G1
	if e1 == 1 {
		i = V
		j = A
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 4
		goto a
	}
	a6 = ck
	goto U
bw:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 16
	ez = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(an)))
	eB = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = eA
	a3 = eB
	cf = eD
	cg = eC
	goto bx
bF:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = 0
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = a4
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 16
	ck = 0
	goto k
by:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	ch = eK
	goto bz
bA:
	eM = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	eN = Fn4613(m)
	a = m.M
	b = m.StepsLeft
	a4 = eM
	a5 = eN
	goto bB
bC:
	m.StepsLeft = b - 1
	eP = Fn9473(m, a4, ao, a3, a5)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		goto bF
	}
	cj = eP
	goto bD
bE:
	ck = cj
	goto k
W:
	cl = 0
	e4 = m.G1
	if e4 == 2 {
		goto bG
	}
	ar = aq
	a9 = cl
	ba = 1
bH:
	fc = m.G1
	if fc == 2 {
		goto bI
	}
	bb = cl
bJ:
	fj = m.G1
	cm = 0
	if base.B2i32(fj == cm)|base.B2i32(bb == cm) != 0 {
		goto bK
	}
	bc = ar
bL:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(bb == 1) != 0 {
		goto bM
	}
bN:
	fo = m.G1
	if fo == 0 {
		goto bO
	}
bP:
	fy = m.G1
	if fy == 1 {
		i = aq
		j = a7
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 5
		goto a
	}
	goto X
bG:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 12
	e8 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	fa = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ar = e9
	a9 = fa
	ba = fb
	goto bH
l:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = cp
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = co
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = ba
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 12
	goto bP
bI:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	bb = fi
	goto bJ
bK:
	m.StepsLeft = b - 1
	fk = Fn10800(m, ar, a9, ba)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		co = ar
		cp = 0
		goto l
	}
	bc = fk
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn5210(m, bc)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fn = m.G1
	if fn == cn {
		co = bc
		cp = cn
		goto l
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	fB = *(*int32)(unsafe.Add(a, uint32(W)))
	as = fB
	goto ab
ac:
	m.StepsLeft = b - 1
	fD = Fn4565(m, as)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		i = as
		j = W
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 6
		goto a
	}
	at = fD
	goto ad
ae:
	if at != 0 {
		B = at
		au = W
		goto d
	}
	fG = *(*int32)(unsafe.Add(a, _consts[74]))
	cr = fG
	goto af
ag:
	m.StepsLeft = b - 1
	fI = Fn4608(m, c, B)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		i = B
		j = au
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 7
		goto a
	}
	r = fI
	goto ah
ai:
	X = au
	goto aj
ak:
	switch X {
	case 0:
		bz = B
		bA = X
		aK = c
		bB = t
		bC = d
		bD = r
		bE = e
		goto e
	case 1:
	default:
		u = B
		cs = X
		goto ap
	}
	fM = *(*int32)(unsafe.Add(a, uint32(B+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = fM
	fN = *(*int32)(unsafe.Add(a, _consts[71]))
	av = fN
	aw = f + 32
	goto al
am:
	m.StepsLeft = b - 1
	Fn5036(m, av, 25202754, aw)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		i = av
		j = aw
		k = c
		l = t
		n = d
		o = r
		p = e
		q = 8
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	ct = base.B2i32(r == 0)
	if r == 0 {
		bz = u
		bA = ct
		aK = c
		bB = t
		bC = d
		bD = r
		bE = e
		goto e
	}
	be = ct
	goto ar
as:
	bf = 0
	fT = m.G1
	if fT == 2 {
		goto bQ
	}
	ay = bf
	bg = r
	bh = u
	cu = bf
bR:
	f2 = m.G1
	if f2 == 2 {
		goto bS
	}
	cv = bf
bT:
	f9 = m.G1
	if f9 == 0 {
		goto bU
	}
	bi = cu
bV:
	gb = m.G1
	cw = 0
	if base.B2i32(gb == cw)|base.B2i32(cv == cw) != 0 {
		goto bW
	}
	cx = ay
bX:
	ge = m.G1
	if ge == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gp = m.G1
	if gp == 1 {
		i = u
		j = be
		k = c
		l = t
		n = d
		o = r
		p = e
		q = 9
		goto a
	}
	v = cy
	goto at
bQ:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 16
	fX = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(ax)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = fY
	bg = fZ
	bh = f0
	cu = f1
	goto bR
bZ:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = 0
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bi
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 16
	cy = 0
	goto m
bS:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	cv = f8
	goto bT
bU:
	ga = *(*int32)(unsafe.Add(a, _consts[5]))
	bi = ga
	goto bV
bW:
	m.StepsLeft = b - 1
	gc = Fn9473(m, bi, ay, bg, bh)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		goto bZ
	}
	cx = gc
	goto bX
bY:
	cy = cx
	goto m
au:
	bj = v + 16
	gr = *(*int32)(unsafe.Add(a, uint32(u+28)))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if gs&32 != 0 {
		goto b0
	}
	cz = bj
b1:
	Y = bj
	aA = cz
	D = gr
	goto av
b0:
	gt = *(*int32)(unsafe.Add(a, uint32(bj)))
	cz = gt
	goto b1
aw:
	m.StepsLeft = b - 1
	gv = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, u)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		i = u
		j = v
		k = c
		l = Y
		n = aA
		o = r
		p = D
		q = 10
		goto a
	}
	cA = gv
	goto ax
ay:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if gy&32 != 0 {
		goto b2
	}
	bk = Y
b3:
	gA = *(*int32)(unsafe.Add(a, uint32(v+12)))
	aB = bk
	H = gA + bk
	goto az
b2:
	gz = *(*int32)(unsafe.Add(a, uint32(Y)))
	bk = gz
	goto b3
aA:
	m.StepsLeft = b - 1
	gC = Fn4605(m, aB, H, u)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		i = u
		j = v
		k = c
		l = aB
		n = H
		o = r
		p = D
		q = 11
		goto a
	}
	Z = gC
	goto aB
aC:
	if Z == r {
		bu = u
		aI = v
		bv = Z
		bw = H
		bx = r
		by = D
		goto c
	}
	gF = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = gF
	gG = *(*int32)(unsafe.Add(a, _consts[71]))
	aC = gG
	aD = f + 16
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5036(m, aC, 25202754, aD)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		i = aC
		j = aD
		k = c
		l = Z
		n = H
		o = r
		p = D
		q = 12
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	aE = cB
	goto aJ
aK:
	bq = 0
	gM = m.G1
	if gM == 2 {
		goto b4
	}
	aG = aE
	br = 1
	cC = bq
	cD = bq
b5:
	gV = m.G1
	if gV == 2 {
		goto b6
	}
	cE = bq
b7:
	g2 = m.G1
	if g2 == 0 {
		goto b8
	}
	bs = cC
	bt = cD
b9:
	g5 = m.G1
	cF = 0
	if base.B2i32(g5 == cF)|base.B2i32(cE == cF) != 0 {
		goto ca
	}
	cG = aG
cb:
	g8 = m.G1
	if g8 == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hi = m.G1
	if hi == 1 {
		i = aE
		j = bl
		k = c
		l = bm
		n = bn
		o = bo
		p = bp
		q = 13
		goto a
	}
	cI = cH
	goto aL
b4:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 16
	gQ = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(aF)))
	gS = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = gR
	br = gS
	cC = gU
	cD = gT
	goto b5
cd:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bs
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 16
	cH = 0
	goto n
b6:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	cE = g1
	goto b7
b8:
	g3 = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	g4 = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	bs = g3
	bt = g4
	goto b9
ca:
	m.StepsLeft = b - 1
	g6 = Fn9473(m, bs, aG, br, bt)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		goto cd
	}
	cG = g6
	goto cb
cc:
	cH = cG
	goto n
aM:
	m.G0 = f + 80
	m.StepsLeft = b
	return aI
aN:
	hl = *(*int32)(unsafe.Add(a, _consts[71]))
	aJ = hl
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5036(m, aJ, 25273707, 0)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		i = aJ
		j = I
		k = J
		l = K
		n = L
		o = N
		p = O
		q = 14
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aK
	hq = *(*int32)(unsafe.Add(a, _consts[71]))
	bF = hq
	bG = f + 48
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5036(m, bF, 25273686, bG)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		i = bF
		j = bG
		k = aK
		l = bB
		n = bC
		o = bD
		p = bE
		q = 15
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, cO, cP, cQ, cR, cS, A, cT, cU, cV, cW, cX, cY, cZ, c0, T int32
	var c, y, br, ad, bs, O, aF, c1, c2, c3, c4, c5, c6, c7, j, c8 int32
	var c9, bt, ae, P, da, Q, db, bu, bv, dc, dd, de, df, dg, dh, di int32
	var E, dj, dk, dl, dm, dn, do, dp, bw, dq, bx, dr, ds, dt, by, du int32
	var dv, bz, bA, dw, dx, dy, dz, dA, dB, bB, dC, dD, dE, dF, dG, bC int32
	var dH, U, dI, aG, dJ, dK, af, aH, dL, bD, dM, dN, B, aI, aJ, dO int32
	var bE, bF, V, x, dP, bG, ag, bH, dQ, bI, dR, dS, bJ, bK, bL, ah int32
	var aK, ai, dT, bM, dU, dV, dW, dX, dY, bN, dZ, aL, d0, d1, d2, d3 int32
	var d4, d5, d6, aM, d7, bO, d8, d9, aj, ea, eb, bP, ec, bQ, ed, bR int32
	var bS, ee, ef, eg, eh, ei, ej, bT, ek, el, em, bU, en, aN, eo, h int32
	var W, ak, ep, aO, bV, eq, bW, aP, g, er, bX, bY, aQ, es, bZ, et int32
	var eu, aR, ev, aS, ew, b0, X, R, ex, b1, aT, ey, b2, ez, eA, eB int32
	var eC, eD, b3, eE, eF, aU, aV, eG, eH, eI, eJ, eK, eL, eM, eN, b4 int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, b5, eW, eX, eY, eZ, e0, e, e1 int32
	var e2, e3, d, e4, e5, b6, b7, e6, aW, al, e7, b8, aX, e8, e9, fa int32
	var fb, fc, aY, fd, fe, ff, G, b9, ca, fg, fh, fi, fj, fk, fl, fm int32
	var aZ, fn, fo, cb, a0, am, fp, fq, an, fr, cc, fs, ft, a1, fu, fv int32
	var ao, fw, cd, fx, fy, a2, fz, ce, cf, cg, ch, fA, fB, fC, fD, fE int32
	var fF, a3, fG, fH, fI, fJ, fK, ci, fL, fM, fN, fO, fP, fQ, fR, F int32
	var fS, fT, fU, fV, fW, fX, fY, cj, fZ, ck, f0, f1, f2, cl, f3, f4 int32
	var cm, cn, f5, f6, f7, f8, f9, ga, co, gb, gc, gd, ge, gf, cp, gg int32
	var S, gh, gi, cq, cr, gj, cs, gk, gl, a4, gm, ap, gn, ct, gp, gq int32
	var gr, Y, gs, cu, a5, gt, gu, gv, gw, gx, a6, gy, gz, gA, H, cv int32
	var cw, gB, gC, gD, gE, gF, gG, gH, a7, gI, gJ, cx, a8, aq, gK, gL int32
	var ar, gM, cy, gN, gO, a9, gP, gQ, as, gR, cz, gS, gT, ba, gU, cA int32
	var cB, cC, cD, gV, gW, gX, gY, gZ, g0, bb, g1, g2, g3, g4, g5, at int32
	var cE, bc, bd, g6, g7, g8, be, bf, g9, ha, cF, hb, hc, I, hd, bg int32
	var he, hf, hg, hh, hi, J, hj, hk, hl, hm, hn, ho, hp, Z, au, av int32
	var bh, aw, bi, bj, hq, hr, hs, ht, hu, hv, hw, ax, hx, cG, bk, hy int32
	var hz, ay, hA, az, hB, bl, hC, hD, cH, bm, hE, cI, hF, hG, aA, hH int32
	var cJ, hI, hJ, hK, bn, bo, bp, hL, hM, hN, hO, hP, hQ, K, hR, hS int32
	var hT, cK, hU, C, hV, hW, cL, cM, cN, k, l, i, n, o, hX, aa int32
	var aB, ab, aC, aD, hY, hZ, h0, q, r, s, t, u, v, h1, h2, h3 int32
	var h4, h5, h6, D, h7, h8, h9 int32
	var ia, L, z, ac, ib, bq, f, p, aE, w float64
	N = 0
	cO = m.G1
	if cO == 2 {
		goto y
	}
	T = l0
	c = l1
	y = l2
	br = N
	ad = N
	bs = N
	L = float64(0)
	O = N
	aF = N
z:
	c1 = m.G1
	if c1 == 2 {
		goto A
	}
	j = N
B:
	c8 = m.G1
	if c8 == 0 {
		goto C
	}
	ae = br
	P = bs
D:
	da = m.G1
	if da == 0 {
		goto E
	}
	Q = ae
F:
	db = m.G1
	bu = 0
	if base.B2i32(db == bu)|base.B2i32(j == bu) != 0 {
		goto G
	}
	U = T
H:
	dI = m.G1
	if dI == 0 {
		goto I
	}
	af = U
	aH = ad
J:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(j == 1) != 0 {
		goto K
	}
L:
	dN = m.G1
	if dN == 0 {
		goto M
	}
	B = af
	aI = Q
	aJ = aH
f:
	dO = m.G1
	if dO == 0 {
		goto N
	}
	V = aI
	x = aJ
O:
	dP = m.G1
	if dP == 0 {
		goto P
	}
	ah = B
	aK = V
	ac = L
	ai = O
Q:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(j == 2) != 0 {
		goto R
	}
	aN = aK
S:
	eo = m.G1
	if eo == 0 {
		k = ah
		l = c
		i = aN
		n = x
		p = ac
		o = ai
		goto a
	}
	h = ah
	W = aN
	f = ac
	ak = ai
g:
	ep = m.G1
	if ep == 0 {
		goto T
	}
	aP = W
	g = ak
U:
	er = m.G1
	if er == 0 {
		goto V
	}
	aQ = aP
W:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(j == 3) != 0 {
		goto X
	}
	aR = aQ
Y:
	ev = m.G1
	if ev == 0 {
		k = h
		l = c
		i = aR
		n = x
		p = f
		o = g
		goto a
	}
	aS = aR
h:
	ew = m.G1
	if ew == 0 {
		goto Z
	}
	X = aS
	R = x
aa:
	ex = m.G1
	if ex == 0 {
		goto ab
	}
	aT = h
ac:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(j == 4) != 0 {
		goto ad
	}
ae:
	e0 = m.G1
	if e0 == 0 {
		goto af
	}
	e = aT
ag:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(j == 5) != 0 {
		goto ah
	}
	d = R
ai:
	e4 = m.G1
	if e4 == 0 {
		goto aj
	}
	al = X
ak:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(j == 6) != 0 {
		goto al
	}
am:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(j == 7) != 0 {
		goto an
	}
	S = al
ao:
	gh = m.G1
	gi = m.G1
	if gi != 0 {
		goto ap
	}
	cq = base.B2i32(S == 2)
aq:
	if cq != 0 {
		goto ar
	}
	cr = 1
as:
	if cr != 0 {
		goto at
	}
	ap = S
au:
	gn = m.G1
	if y != 0 {
		goto av
	}
	ct = 1
aw:
	if ct != 0 {
		goto ax
	}
	be = c
	bf = ap
ay:
	g9 = m.G1
	if g9 == 0 {
		goto az
	}
	I = be
aA:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(j == 12) != 0 {
		goto aB
	}
	C = bf
aC:
	hV = m.G1
	if hV == 0 {
		goto aD
	}
	cN = e
aE:
	k = cN
	l = I
	i = C
	n = d
	p = f
	o = g
a:
	hX = m.G1
	if hX == 0 {
		goto aF
	}
	aa = k
	aB = l
	ab = i
	aC = n
	aE = p
	aD = o
c:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(j == 13) != 0 {
		goto aG
	}
aH:
	h0 = m.G1
	if h0 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 40
	cS = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(A)))
	cU = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ia = *(*float64)(unsafe.Add(a, uint32(A)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(A)+32))
	cZ = *(*int32)(unsafe.Add(a, uint32(A)+36))
	c0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	T = cT
	c = c0
	y = cU
	br = cV
	ad = cW
	bs = cX
	L = ia
	O = cY
	aF = cZ
	goto z
b:
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = v
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 4
	h6 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = P
	*(*float64)(unsafe.Add(a, uint32(D)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = aF
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 40
	m.StepsLeft = b
	return 0
A:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	j = c7
	goto B
C:
	c9 = m.G0
	bt = c9 - 16
	m.G0 = bt
	ae = base.B2i32(c == 0)
	P = bt
	goto D
E:
	if ae != 0 {
		B = T
		aI = ae
		aJ = ad
		goto f
	}
	Q = 2
	goto F
G:
	bv = 0
	dc = m.G1
	if dc == 2 {
		goto aJ
	}
	E = T
aK:
	dj = m.G1
	if dj == 2 {
		goto aL
	}
	bw = bv
aM:
	dq = m.G1
	if dq != 0 {
		goto aN
	}
	bx = base.B2i32(E == 0)
aO:
	dr = m.G1
	if dr == 0 {
		goto aP
	}
aQ:
	dt = m.G1
	by = 0
	if base.B2i32(dt == by)|base.B2i32(bw == by) != 0 {
		goto aR
	}
	bz = E
aS:
	bA = bz
aT:
	dw = m.G1
	if dw == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dH = m.G1
	if dH == 1 {
		q = T
		r = c
		s = Q
		t = ad
		w = L
		u = O
		v = 0
		goto b
	}
	U = bC
	goto H
aJ:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	E = di
	goto aK
aV:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + bB
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = E
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + bB
	bC = 0
	goto i
aL:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bw = dp
	goto aM
aN:
	bx = bv
	goto aO
aP:
	if bx != 0 {
		goto j
	}
	if E&3 != 0 {
		goto j
	}
	ds = *(*int32)(unsafe.Add(a, uint32(E)))
	if ds&31 == 5 {
		bA = E
		goto aT
	}
j:
	goto aQ
aR:
	m.StepsLeft = b - 1
	du = Fn7625(m, E, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aV
	}
	bz = du
	goto aS
aU:
	bC = bA
	goto i
I:
	aG = base.B2i32(U != 2)
	if U != 2 {
		B = U
		aI = Q
		aJ = aG
		goto f
	}
	dJ = base.B2i32(y == 0)
	if y == 0 {
		k = dJ
		l = c
		i = Q
		n = aG
		p = L
		o = O
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, _consts[29]))
	af = dK
	aH = aG
	goto J
K:
	m.StepsLeft = b - 1
	Fn5036(m, af, 25257338, 0)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dM = m.G1
	if dM == bD {
		q = af
		r = c
		s = Q
		t = aH
		w = L
		u = O
		v = bD
		goto b
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bE = 0
	bF = base.B2i32(B == bE)
	V = bF
	x = bF | base.B2i32(B&3 != bE)
	goto O
P:
	if x != 0 {
		h = B
		W = V
		f = L
		ak = O
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	ag = base.B2i32(bG&31 != 4)
	if bG&31 != 4 {
		h = B
		W = V
		f = L
		ak = ag
		goto g
	}
	z = *(*float64)(unsafe.Add(a, uint32(B+12)))
	if y == 0 {
		goto aW
	}
	bI = V
aX:
	dR = base.B2i32(base.F64_lt(z, float64(1.073741824e+09)) == 0)
	if base.F64_lt(z, float64(1.073741824e+09)) == 0 {
		bL = dR
		goto k
	}
	dS = base.B2i32(base.F64_ge(z, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(z, float64(-1.073741824e+09)) == 0 {
		bL = dS
		goto k
	}
	bJ = 1
	bK = base.I32_trunc_sat_f64_s(z) << (uint(bJ) % 32)
	k = bK
	l = c
	i = bK | bJ
	n = x
	p = z
	o = ag
	goto a
aW:
	bH = 2
	dQ = base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(z)&9223372036854775807))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(z)&9223372036854775807) {
		k = dQ
		l = c
		i = bH
		n = x
		p = z
		o = ag
		goto a
	}
	bI = bH
	goto aX
k:
	ah = bL
	aK = bI
	ac = z
	ai = ag
	goto Q
R:
	bM = 0
	dU = m.G1
	if dU == 2 {
		goto aY
	}
	bq = ac
	aL = bM
aZ:
	d0 = m.G1
	if d0 == 2 {
		goto a0
	}
	aM = bM
a1:
	d7 = m.G1
	bO = 0
	if base.B2i32(d7 == bO)|base.B2i32(aM == bO) != 0 {
		goto a2
	}
	aj = aL
a3:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(aM == 1) != 0 {
		goto a4
	}
	bQ = aj
a5:
	ed = m.G1
	if ed == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	en = m.G1
	if en == 1 {
		q = ah
		r = c
		s = aK
		t = x
		w = ac
		u = ai
		v = 2
		goto b
	}
	aN = bU
	goto S
aY:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 12
	dY = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(dY)))
	ib = *(*float64)(unsafe.Add(a, uint32(bN)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	bq = ib
	aL = dZ
	goto aZ
m:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bS
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*float64)(unsafe.Add(a, uint32(bT))) = bq
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = bR
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	bU = 0
	goto l
a0:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	aM = d6
	goto a1
a2:
	m.StepsLeft = b - 1
	d8 = Fn4232(m, bq)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		bR = aL
		bS = 0
		goto m
	}
	aj = d8
	goto a3
a4:
	m.StepsLeft = b - 1
	eb = Fn4193(m, aj)
	a = m.M
	b = m.StepsLeft
	bP = 1
	ec = m.G1
	if ec == bP {
		bR = aj
		bS = bP
		goto m
	}
	bQ = eb
	goto a5
a6:
	bU = bQ
	goto l
T:
	if h&1 != 0 {
		goto a7
	}
	aO = int32(uint32(h&2)>>1) | W
	if aO != 0 {
		bW = W
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	eq = base.B2i32(bV&31 != 10)
	if bV&31 != 10 {
		bW = eq
		goto n
	}
	k = h
	l = c
	i = h
	n = x
	p = f
	o = aO
	goto a
a7:
	k = h
	l = c
	i = h
	n = x
	p = f
	o = ak
	goto a
n:
	aP = bW
	g = aO
	goto U
V:
	if x != 0 {
		aS = aP
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	bY = base.B2i32(bX&31 != 5)
	if bX&31 != 5 {
		aS = bY
		goto h
	}
	aQ = bY
	goto W
X:
	bZ = 1
	m.StepsLeft = b - 1
	et = Fn4214(m, h, c, bZ, y)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == bZ {
		q = h
		r = c
		s = aQ
		t = x
		w = f
		u = g
		v = 3
		goto b
	}
	aR = et
	goto Y
Z:
	b0 = 2
	X = b0
	R = base.B2i32(h != b0)
	goto aa
ab:
	if R != 0 {
		e = h
		goto ag
	}
	b1 = base.B2i32(y == 0)
	if y == 0 {
		k = b1
		l = c
		i = X
		n = R
		p = f
		o = g
		goto a
	}
	aT = b1
	goto ac
ad:
	b2 = 2
	ez = m.G1
	if ez == b2 {
		goto a8
	}
	aU = b2
	aV = 25218643
a9:
	eG = m.G1
	eH = m.G1
	if eH == 2 {
		goto ba
	}
	b4 = 0
bb:
	if base.B2i32(eG == 0)|base.B2i32(b4 == 0) != 0 {
		goto bc
	}
bd:
	eP = m.G1
	if eP == 0 {
		goto be
	}
bf:
	eZ = m.G1
	if eZ == 1 {
		q = aT
		r = c
		s = X
		t = R
		w = f
		u = g
		v = 4
		goto b
	}
	goto ae
a8:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 8
	eD = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(b3)))
	eF = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	aU = eE
	aV = eF
	goto a9
bg:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aU
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = aV
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 8
	goto bf
ba:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	b4 = eN
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5099(m, aU, aV, 25176511)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bg
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b - 1
	e2 = Fn5252(m, 3673, e, 0)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		q = e
		r = c
		s = X
		t = R
		w = f
		u = g
		v = 5
		goto b
	}
	d = e2
	goto ai
aj:
	if d&1 != 0 {
		goto bh
	}
	e5 = base.B2i32(d == 0)
	if d == 0 {
		aW = e5
		goto d
	}
	b6 = d & 2
	if b6 != 0 {
		aW = b6
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	e6 = base.B2i32(b7&31 != 10)
	if b7&31 != 10 {
		aW = e6
		goto d
	}
	k = e
	l = c
	i = d
	n = d
	p = f
	o = g
	goto a
bh:
	k = e
	l = c
	i = d
	n = d
	p = f
	o = g
	goto a
d:
	al = aW
	goto ak
al:
	b8 = 2
	aX = 0
	e8 = m.G1
	if e8 == b8 {
		goto bi
	}
	G = b8
	b9 = aX
	ca = aX
bj:
	fg = m.G1
	if fg == 2 {
		goto bk
	}
	aZ = aX
bl:
	fn = m.G1
	if fn == 0 {
		goto bm
	}
	a0 = b9
	am = ca
bn:
	fp = m.G1
	if fp == 0 {
		goto bo
	}
	an = a0
bp:
	fr = m.G1
	cc = 0
	if base.B2i32(fr == cc)|base.B2i32(aZ == cc) != 0 {
		goto bq
	}
	a1 = an
br:
	fu = m.G1
	if fu == 0 {
		goto bs
	}
	ao = G
bt:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(aZ == 1) != 0 {
		goto bu
	}
bv:
	fy = m.G1
	if fy == 0 {
		goto bw
	}
	a2 = ao
o:
	fz = m.G1
	if fz == 0 {
		goto bx
	}
p:
	fJ = m.G1
	if fJ == 1 {
		q = e
		r = c
		s = al
		t = d
		w = f
		u = g
		v = 6
		goto b
	}
	goto am
bi:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 12
	fc = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(aY)))
	fe = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	G = fd
	b9 = ff
	ca = fe
	goto bj
q:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = ch
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cf
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = am
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 12
	goto p
bk:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	aZ = fm
	goto bl
bm:
	fo = m.G0
	cb = fo - 16
	m.G0 = cb
	a0 = base.B2i32(G == 2)
	am = cb
	goto bn
bo:
	if a0 != 0 {
		a2 = G
		goto o
	}
	fq = *(*int32)(unsafe.Add(a, _consts[75]))
	an = fq
	goto bp
bq:
	m.StepsLeft = b - 1
	fs = Fn7598(m, G, an)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		cf = G
		cg = an
		ch = 0
		goto q
	}
	a1 = fs
	goto br
bs:
	if a1 != 0 {
		a2 = G
		goto o
	}
	fv = *(*int32)(unsafe.Add(a, _consts[66]))
	ao = fv
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn5036(m, ao, 25377127, 0)
	a = m.M
	b = m.StepsLeft
	cd = 1
	fx = m.G1
	if fx == cd {
		cf = ao
		cg = a1
		ch = cd
		goto q
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	m.StepsLeft = b - 1
	ce = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(ce+76))) = a2
	m.G0 = am + 16
	goto p
an:
	ci = 0
	fL = m.G1
	if fL == 2 {
		goto by
	}
	F = e
bz:
	fS = m.G1
	if fS == 2 {
		goto bA
	}
	cj = ci
bB:
	fZ = m.G1
	if fZ != 0 {
		goto bC
	}
	ck = base.B2i32(F == 0)
bD:
	f0 = m.G1
	if f0 == 0 {
		goto bE
	}
bF:
	f2 = m.G1
	cl = 0
	if base.B2i32(f2 == cl)|base.B2i32(cj == cl) != 0 {
		goto bG
	}
	cm = F
bH:
	cn = cm
bI:
	f5 = m.G1
	if f5 == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gg = m.G1
	if gg == 1 {
		q = e
		r = c
		s = al
		t = d
		w = f
		u = g
		v = 7
		goto b
	}
	S = cp
	goto ao
by:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	F = fR
	goto bz
bK:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = 0
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	co = 4
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + co
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = F
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + co
	cp = 0
	goto r
bA:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	cj = fY
	goto bB
bC:
	ck = ci
	goto bD
bE:
	if ck != 0 {
		goto s
	}
	if F&3 != 0 {
		goto s
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if f1&31 == 5 {
		cn = F
		goto bI
	}
s:
	goto bF
bG:
	m.StepsLeft = b - 1
	f3 = Fn7625(m, F, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		goto bK
	}
	cm = f3
	goto bH
bJ:
	cp = cn
	goto r
ap:
	cq = aF
	goto aq
ar:
	cr = gh
	goto as
at:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(j == 8) != 0 {
		goto bL
	}
	a4 = S
bM:
	gm = m.G1
	if gm == 0 {
		k = e
		l = c
		i = a4
		n = d
		p = f
		o = g
		goto a
	}
	ap = a4
	goto au
bL:
	cs = 1
	m.StepsLeft = b - 1
	gk = Fn4214(m, S, c, cs, y)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == cs {
		q = e
		r = c
		s = S
		t = d
		w = f
		u = g
		v = 8
		goto b
	}
	a4 = gk
	goto bM
av:
	ct = gn
	goto aw
ax:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(j == 9) != 0 {
		goto bN
	}
	Y = ap
bO:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(j == 10) != 0 {
		goto bP
	}
bQ:
	g5 = m.G1
	if g5 == 0 {
		goto bR
	}
	bc = c
	bd = Y
bS:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(j == 11) != 0 {
		goto bT
	}
bU:
	g8 = m.G1
	if g8 == 0 {
		goto bV
	}
	be = bc
	bf = bd
	goto ay
bN:
	m.StepsLeft = b - 1
	gq = Fn5252(m, 3674, e, 0)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		q = e
		r = c
		s = ap
		t = d
		w = f
		u = g
		v = 9
		goto b
	}
	Y = gq
	goto bO
bP:
	cu = 2
	a5 = 0
	gt = m.G1
	if gt == cu {
		goto bW
	}
	H = cu
	cv = a5
	cw = a5
bX:
	gB = m.G1
	if gB == 2 {
		goto bY
	}
	a7 = a5
bZ:
	gI = m.G1
	if gI == 0 {
		goto b0
	}
	a8 = cv
	aq = cw
b1:
	gK = m.G1
	if gK == 0 {
		goto b2
	}
	ar = a8
b3:
	gM = m.G1
	cy = 0
	if base.B2i32(gM == cy)|base.B2i32(a7 == cy) != 0 {
		goto b4
	}
	a9 = ar
b5:
	gP = m.G1
	if gP == 0 {
		goto b6
	}
	as = H
b7:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(a7 == 1) != 0 {
		goto b8
	}
b9:
	gT = m.G1
	if gT == 0 {
		goto ca
	}
	ba = as
t:
	gU = m.G1
	if gU == 0 {
		goto cb
	}
u:
	g4 = m.G1
	if g4 == 1 {
		q = e
		r = c
		s = Y
		t = d
		w = f
		u = g
		v = 10
		goto b
	}
	goto bQ
bW:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 12
	gx = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(a6)))
	gz = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	H = gy
	cv = gA
	cw = gz
	goto bX
v:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = cD
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cB
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = aq
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 12
	goto u
bY:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	a7 = gH
	goto bZ
b0:
	gJ = m.G0
	cx = gJ - 16
	m.G0 = cx
	a8 = base.B2i32(H == 2)
	aq = cx
	goto b1
b2:
	if a8 != 0 {
		ba = H
		goto t
	}
	gL = *(*int32)(unsafe.Add(a, _consts[75]))
	ar = gL
	goto b3
b4:
	m.StepsLeft = b - 1
	gN = Fn7598(m, H, ar)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		cB = H
		cC = ar
		cD = 0
		goto v
	}
	a9 = gN
	goto b5
b6:
	if a9 != 0 {
		ba = H
		goto t
	}
	gQ = *(*int32)(unsafe.Add(a, _consts[66]))
	as = gQ
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn5036(m, as, 25377127, 0)
	a = m.M
	b = m.StepsLeft
	cz = 1
	gS = m.G1
	if gS == cz {
		cB = as
		cC = a9
		cD = cz
		goto v
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	m.StepsLeft = b - 1
	cA = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(cA+76))) = ba
	m.G0 = aq + 16
	goto u
bR:
	if Y != 2 {
		k = e
		l = c
		i = Y
		n = d
		p = f
		o = g
		goto a
	}
	at = 2
	cE = base.B2i32(d == at)
	if d == at {
		k = e
		l = cE
		i = at
		n = d
		p = f
		o = g
		goto a
	}
	bc = cE
	bd = at
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn5102(m, e, 25218643, 25178080, d)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		q = e
		r = bc
		s = bd
		t = d
		w = f
		u = g
		v = 11
		goto b
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	if g != 0 {
		goto cc
	}
	ha = *(*int32)(unsafe.Add(a, uint32(e)))
	if ha&31 == 10 {
		k = e
		l = be
		i = e
		n = d
		p = f
		o = g
		goto a
	}
cc:
	cF = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = cF
	hb = *(*int32)(unsafe.Add(a, uint32(cF+8)))
	hc = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = hc
	I = hb
	goto aA
aB:
	bg = 0
	he = m.G1
	if he == 2 {
		goto cd
	}
	Z = e
	au = 25218643
	av = 3489
	bh = 1
	aw = -1
	bi = bg
	bj = bg
ce:
	hq = m.G1
	if hq == 2 {
		goto cf
	}
	ax = bg
cg:
	hx = m.G1
	cG = 0
	if base.B2i32(hx == cG)|base.B2i32(ax == cG) != 0 {
		goto ch
	}
	ay = bi
ci:
	hA = m.G1
	if hA != 0 {
		goto cj
	}
	az = base.B2i32(ay != 10)
ck:
	hB = m.G1
	if hB == 0 {
		goto cl
	}
	bm = ay
cm:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(ax == 1) != 0 {
		goto cn
	}
co:
	hG = m.G1
	if hG == 0 {
		goto cp
	}
	aA = bm
w:
	hH = m.G1
	if hH == 0 {
		goto cq
	}
	cJ = aA
cr:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(ax == 2) != 0 {
		goto cs
	}
ct:
	hK = m.G1
	if hK == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hU = m.G1
	if hU == 1 {
		q = e
		r = I
		s = bf
		t = d
		w = f
		u = g
		v = 12
		goto b
	}
	C = cK
	goto aC
cd:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 28
	hi = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(J)))
	hk = *(*int32)(unsafe.Add(a, uint32(J)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(J)+12))
	hm = *(*int32)(unsafe.Add(a, uint32(J)+16))
	hn = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ho = *(*int32)(unsafe.Add(a, uint32(J)+24))
	hp = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Z = hj
	au = hp
	av = hk
	bh = hl
	aw = hm
	bi = hn
	bj = ho
	goto ce
e:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = bp
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(K))) = Z
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = bn
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = bo
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 28
	cK = 0
	goto x
cf:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	ax = hw
	goto cg
ch:
	bk = 0
	m.StepsLeft = b - 1
	hy = Fn11014(m, Z, av, bk, bk)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		bn = bi
		bo = bj
		bp = bk
		goto e
	}
	ay = hy
	goto ci
cj:
	az = bj
	goto ck
cl:
	if az != 0 {
		aA = ay
		goto w
	}
	bl = 2
	if bh == 0 {
		aA = bl
		goto w
	}
	if aw < 0 {
		goto cv
	}
	cH = aw
cw:
	if uint32(cH) <= 6 {
		cJ = bl
		goto cr
	}
	bm = bl
	goto cm
cv:
	m.StepsLeft = b - 1
	hC = Fn9956(m, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hD = Fn7621(m, hC)
	a = m.M
	b = m.StepsLeft
	cH = hD
	goto cw
cn:
	m.StepsLeft = b - 1
	Fn5101(m, Z, au)
	a = m.M
	b = m.StepsLeft
	cI = 1
	hF = m.G1
	if hF == cI {
		bn = bm
		bo = az
		bp = cI
		goto e
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	cK = aA
	goto x
cs:
	m.StepsLeft = b - 1
	Fn5098(m, Z, au)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		bn = cJ
		bo = az
		bp = 2
		goto e
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	if C&1 == 0 {
		goto cx
	}
cy:
	cL = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cL
	cM = cL + 8
	*(*int32)(unsafe.Add(a, uint32(cM))) = I
	cN = cM
	goto aE
cx:
	if C == 0 {
		aa = e
		aB = I
		ab = C
		aC = d
		aE = f
		aD = g
		goto c
	}
	if C&2 != 0 {
		aa = e
		aB = I
		ab = C
		aC = d
		aE = f
		aD = g
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(C)))
	if hW&31 != 10 {
		aa = e
		aB = I
		ab = C
		aC = d
		aE = f
		aD = g
		goto c
	}
	goto cy
aF:
	m.G0 = P + 16
	m.StepsLeft = b
	return i
aG:
	m.StepsLeft = b - 1
	Fn5102(m, aa, 25218643, 25245540, ab)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		q = aa
		r = aB
		s = ab
		t = aC
		w = aE
		u = aD
		v = 13
		goto b
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7765(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ba, bb, bc, bd, be, s, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var d, f, ar, as, X, at, E, F, au, bo, bp, bq, br, bs, bt, bu int32
	var e, bv, bw, av, bx, aw, by, ax, ay, az, aA, bz, Y, aB, bA, Z int32
	var t, o, aa, bB, aC, bC, bD, c, bE, aD, ab, bF, bG, aE, bH, q int32
	var bI, bJ, bK, bL, ac, bM, aF, aG, bN, K, p, bO, L, bP, bQ, N int32
	var bR, bS, bT, bU, r, bV, bW, bX, bY, u, bZ, b0, O, b1, P, b2 int32
	var b3, aH, b4, z, b5, A, b6, ad, G, b7, b8, b9, ae, af, aI, ag int32
	var ah, ai, Q, aj, B, ca, cb, cc, v, cd, ce, aJ, cf, cg, ak, ch int32
	var al, aK, aL, am, ci, cj, H, C, D, ck, aM, R, y, cl, aN, cm int32
	var an, aO, S, T, cn, co, cp, aP, cq, aQ, aR, cr, U, ao, aS, aT int32
	var ap, I, J, cs, ct, aU, cu, aV, V, aW, aX, cv, cw, cx, aY, aZ int32
	var a0, cy, a1, cz, cA, cB, cC, cD, a2, cE, cF, aq, W, cG, cH, cI int32
	var cJ, cK, cL, cM, a3, cN, cO, a4, cP, a5, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, a6, cY, cZ, c0, c1, c2, g, h, i, j, k, l, n, c3 int32
	var c4, c5, c6, c7, c8, w, c9, da, db int32
	var a7, a8, a9 int64
	x = 0
	ba = m.G1
	if ba == 2 {
		goto g
	}
	d = l0
	f = l1
	ar = x
	as = x
	X = x
	at = x
	E = x
	F = x
	au = x
h:
	bo = m.G1
	if bo == 2 {
		goto i
	}
	e = x
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	Z = ar
	t = as
	o = at
	aa = au
l:
	bB = m.G1
	aC = 0
	if base.B2i32(bB == aC)|base.B2i32(e == aC) != 0 {
		goto m
	}
	c = X
n:
	bE = m.G1
	if bE == 0 {
		goto o
	}
	ab = Z
p:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	q = ab
r:
	bI = m.G1
	if bI == 0 {
		goto s
	}
t:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	ac = F
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	K = E
	p = ac
x:
	bO = m.G1
	if bO == 0 {
		goto y
	}
	L = K
z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
B:
	N = L
C:
	bR = m.G1
	if bR == 0 {
		goto D
	}
E:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
	r = q
G:
	bV = m.G1
	if bV == 0 {
		goto H
	}
I:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
	u = N
K:
	bZ = m.G1
	if bZ == 0 {
		goto L
	}
	O = t
M:
	b1 = m.G1
	if b1 == 0 {
		goto N
	}
	P = O
O:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 6) != 0 {
		goto P
	}
Q:
	aH = P
R:
	b4 = m.G1
	if b4 == 0 {
		goto S
	}
	z = aH
T:
	b5 = m.G1
	if b5 == 0 {
		goto U
	}
	Q = f
	aj = r
	B = z
V:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 7) != 0 {
		goto W
	}
	v = aj
X:
	cd = m.G1
	if cd == 0 {
		goto Y
	}
Z:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(e == 8) != 0 {
		goto aa
	}
	ak = Q
ab:
	ch = m.G1
	if ch == 0 {
		goto ac
	}
	am = ak
ad:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(e == 9) != 0 {
		goto ae
	}
af:
	H = am
	C = v
	D = B
b:
	ck = m.G1
	if ck == 0 {
		goto ag
	}
	R = H
	y = C
ah:
	cl = m.G1
	if cl == 0 {
		goto ai
	}
	S = R
	T = D
aj:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(e == 10) != 0 {
		goto ak
	}
al:
	cp = m.G1
	if cp == 0 {
		goto am
	}
	aQ = S
	aR = T
an:
	cr = m.G1
	if cr == 0 {
		goto ao
	}
	aS = aQ
	aT = aR
ap:
	ap = aS
	I = y
	J = aT
d:
	cs = m.G1
	ct = m.G1
	if ct != 0 {
		goto aq
	}
	aU = d + 88
	cu = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cu << 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	V = aV
	aW = base.B2i32(I&256 == 0)
ar:
	if aW != 0 {
		goto as
	}
	aX = 1
at:
	if aX != 0 {
		goto au
	}
av:
	cx = m.G1
	if cx == 0 {
		goto aw
	}
	aY = V
	aZ = I
	a0 = J
ax:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 12) != 0 {
		goto ay
	}
az:
	c2 = m.G1
	if c2 == 0 {
		goto aA
	}
	m.StepsLeft = b
	return
g:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 36
	be = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(s)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = bf
	f = bn
	ar = bg
	as = bh
	X = bi
	at = bj
	E = bk
	F = bl
	au = bm
	goto h
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = n
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = aa
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 36
	m.StepsLeft = b
	return
i:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	e = bu
	goto j
k:
	bw = m.G0
	av = bw - 48
	m.G0 = av
	if f != 0 {
		goto aB
	}
	aw = 0
aC:
	by = m.G0
	ax = *(*int32)(unsafe.Add(a, _consts[37]))
	if ax != 0 {
		Y = ax
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(by-16)+12)) = ay
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if aA == az {
		Y = az
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	Y = bz
e:
	aB = Y + 312
	bA = *(*int32)(unsafe.Add(a, uint32(aB)))
	Z = aB
	t = aw
	o = av
	aa = bA
	goto l
aB:
	bx = *(*int32)(unsafe.Add(a, uint32(d+236)))
	aw = base.B2i32(bx != 0)
	goto aC
m:
	m.StepsLeft = b - 1
	bC = Fn5775(m, 32)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		g = f
		h = Z
		i = t
		j = X
		k = E
		l = F
		n = 0
		goto a
	}
	c = bC
	goto n
o:
	aD = *(*int32)(unsafe.Add(a, uint32(d+128)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aD
	ab = aD
	goto p
q:
	m.StepsLeft = b - 1
	bG = Fn5775(m, 16)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bH = m.G1
	if bH == aE {
		g = f
		h = ab
		i = t
		j = c
		k = E
		l = F
		n = aE
		goto a
	}
	q = bG
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 34359738368
	goto t
u:
	m.StepsLeft = b - 1
	bK = Fn5699(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		g = f
		h = q
		i = t
		j = c
		k = E
		l = F
		n = 2
		goto a
	}
	ac = bK
	goto v
w:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	aG = d + 241
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	K = base.B2i32(bN&1 == aF)
	p = aG
	goto x
y:
	if K != 0 {
		N = K
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 15421
	L = o + 32
	goto z
A:
	m.StepsLeft = b - 1
	Fn7755(m, d, 25391784, L)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		g = f
		h = q
		i = t
		j = c
		k = L
		l = p
		n = 3
		goto a
	}
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	goto E
F:
	m.StepsLeft = b - 1
	bT = Fn5775(m, 16)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		g = f
		h = q
		i = t
		j = c
		k = N
		l = p
		n = 4
		goto a
	}
	r = bT
	goto G
H:
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 34359738368
	goto I
J:
	m.StepsLeft = b - 1
	bX = Fn5699(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = f
		h = r
		i = t
		j = c
		k = N
		l = p
		n = 5
		goto a
	}
	u = bX
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(r))) = u
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	O = base.B2i32(b0&1 == 0)
	goto M
N:
	if O != 0 {
		aH = O
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 15422
	P = o + 16
	goto O
P:
	m.StepsLeft = b - 1
	Fn7755(m, d, 25391784, P)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		g = f
		h = r
		i = P
		j = c
		k = u
		l = p
		n = 6
		goto a
	}
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	z = aa & -3
	goto T
U:
	if f == 0 {
		goto aD
	}
	A = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(d+236)))
	ad = base.B2i32(b6 == A) & base.B2i32(z != A)
	G = *(*int32)(unsafe.Add(a, uint32(d+148)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if b7 != 45 {
		goto f
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if b8 != 101 {
		goto f
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a8
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a8
	ae = base.B2i32(b9 != 0)
	af = ae & ad
	if af != 0 {
		ag = af
		ah = A
		ai = ae
		goto c
	}
	H = af
	C = A
	D = ae
	goto b
c:
	Q = ag
	aj = ah
	B = ai
	goto V
aD:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a7
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a7
	if z != 0 {
		ag = f
		ah = r
		ai = z
		goto c
	}
	H = f
	C = 0
	D = z
	goto b
f:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a9
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a9
	aI = base.B2i32(ad == 0)
	if ad == 0 {
		H = aI
		C = A
		D = G
		goto b
	}
	ag = aI
	ah = A
	ai = G
	goto c
W:
	m.StepsLeft = b - 1
	cb = Fn5775(m, 16)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		g = Q
		h = aj
		i = B
		j = c
		k = u
		l = p
		n = 7
		goto a
	}
	v = cb
	goto X
Y:
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 34359738368
	goto Z
aa:
	aJ = 8
	m.StepsLeft = b - 1
	cf = Fn5699(m, aJ, 4)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		g = Q
		h = v
		i = B
		j = c
		k = u
		l = p
		n = aJ
		goto a
	}
	ak = cf
	goto ab
ac:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+241))))
	aL = base.B2i32(aK&1 == al)
	if aK&1 == al {
		H = aL
		C = v
		D = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o))) = 15431
	am = aL
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn7755(m, d, 25391784, o)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		g = am
		h = v
		i = B
		j = c
		k = u
		l = p
		n = 9
		goto a
	}
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(d+240))))
	R = aM & 16384
	y = aM
	goto ah
ai:
	if R != 0 {
		aQ = R
		aR = D
		goto an
	}
	aN = d + 92
	cm = *(*int32)(unsafe.Add(a, uint32(aN)))
	an = cm << 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = an
	aO = base.B2i32(y&256 == 0)
	if y&256 == 0 {
		ap = an
		I = y
		J = aO
		goto d
	}
	S = an
	T = aO
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn7757(m, d, S, 25356128, 694)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		g = S
		h = y
		i = T
		j = c
		k = u
		l = p
		n = 10
		goto a
	}
	goto al
am:
	aP = d + 240
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	ap = aP
	I = cq
	J = T
	goto d
ao:
	U = d + 96
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if ao != 0 {
		aY = U
		aZ = y
		a0 = ao
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(U))) = 1
	aS = U
	aT = ao
	goto ap
aq:
	V = ap
	aW = J
	goto ar
as:
	aX = cs
	goto at
au:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 11) != 0 {
		goto aE
	}
aF:
	goto av
aE:
	m.StepsLeft = b - 1
	Fn7757(m, d, V, 25356147, 15437)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		g = V
		h = I
		i = J
		j = c
		k = u
		l = p
		n = 11
		goto a
	}
	goto aF
aw:
	*(*int32)(unsafe.Add(a, uint32(d+128))) = c
	m.G0 = o + 48
	m.StepsLeft = b
	return
ay:
	a1 = 0
	cz = m.G1
	if cz == 2 {
		goto aG
	}
	aq = 25236348
	W = a1
aH:
	cG = m.G1
	if cG == 2 {
		goto aI
	}
	a3 = a1
aJ:
	cN = m.G1
	if cN == 0 {
		goto aK
	}
aL:
	cP = m.G1
	a5 = 0
	if base.B2i32(cP == a5)|base.B2i32(a3 == a5) != 0 {
		goto aM
	}
aN:
	cR = m.G1
	if cR == 0 {
		goto aO
	}
aP:
	c1 = m.G1
	if c1 == 1 {
		g = aY
		h = aZ
		i = a0
		j = c
		k = u
		l = p
		n = 12
		goto a
	}
	goto az
aG:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(a2)))
	cF = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	aq = cE
	W = cF
	goto aH
aQ:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = aq
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = W
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 8
	goto aP
aI:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	a3 = cM
	goto aJ
aK:
	cO = m.G0
	a4 = cO - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = W
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5064(m, aq, W)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aQ
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, cI, cJ, cK, cL, cM, h, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, ae, as, g, e, c, f, l, bo, bp, d, cX, cY, cZ, c0, c1 int32
	var c2, c3, q, c4, bq, at, C, c5, br, c6, bs, au, aP, c7, bt, bu int32
	var c8, c9, aQ, da, af, r, db, av, dc, bv, bw, W, dd, de, bx, aw int32
	var df, aR, dg, dh, aS, di, ag, dj, s, by, n, ax, bz, bA, aT, bB int32
	var aU, dk, dl, aV, ay, bC, bD, dm, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var D, bM, X, ah, dn, do, dp, bN, ai, E, t, dq, bO, dr, bP, ds int32
	var dt, az, du, bQ, bR, dv, aW, bS, bT, bU, aX, aY, aZ, a0, a1, dw int32
	var aA, aj, a2, i, a3, bV, dx, bW, aB, aC, j, aD, bX, bY, a4, bZ int32
	var Y, dy, b0, b1, a5, b2, b3, a6, b4, b5, dz, b6, b7, b8, aE, a7 int32
	var F, aF, a8, a9, G, dA, b9, ca, cb, u, Z, aa, cc, dB, dC, cd int32
	var dD, ak, o, H, dE, ce, dF, cf, dG, dH, aG, dI, cg, ba, dJ, bb int32
	var ch, ci, cj, bc, ck, cl, cm, cn, aH, aI, aJ, aK, aL, aM, dK, co int32
	var dL, dM, aN, dN, cp, al, am, an, I, J, ao, ab, K, dO, cq, cr int32
	var L, bd, ap, dP, dQ, dR, ac, ad, dS, cs, dT, dU, aq, dV, ct, be int32
	var cu, cv, dW, v, w, x, y, z, p, A, B, dX, aO, bf, bg, bh int32
	var bi, bj, bk, bl, dY, cw, dZ, cx, cy, cz, bm, cA, cB, cC, cD, bn int32
	var cE, cF, d0, cG, d1, d2, cH, d3, N, O, P, Q, R, S, T, U int32
	var V, d4, d5, d6, d7, d8, d9, k, ea, eb, ec int32
	ar = 0
	cI = m.G1
	if cI == 2 {
		goto g
	}
	ae = l0
	as = l1
	g = l2
	e = l3
	c = l4
	f = l5
	l = l6
	bo = ar
	bp = ar
	d = ar
h:
	cX = m.G1
	if cX == 2 {
		goto i
	}
	q = ar
j:
	c4 = m.G1
	if c4 == 0 {
		goto k
	}
	at = bo
	C = bp
l:
	c5 = m.G1
	if c5 == 0 {
		goto m
	}
	au = ae
	aP = as
n:
	c7 = m.G1
	bt = 0
	if base.B2i32(c7 == bt)|base.B2i32(q == bt) != 0 {
		goto o
	}
	aQ = au
p:
	da = m.G1
	if da == 0 {
		goto q
	}
	af = aQ
	r = aP
r:
	db = m.G1
	if db != 0 {
		goto s
	}
	av = base.B2i32(e == 0)
t:
	dc = m.G1
	if dc == 0 {
		goto u
	}
	W = av
v:
	dd = m.G1
	if dd == 0 {
		goto w
	}
	aw = af
x:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(q == 1) != 0 {
		goto y
	}
	aS = aw
z:
	di = m.G1
	if di == 0 {
		goto A
	}
	ag = aS
B:
	dj = m.G1
	if dj == 0 {
		goto C
	}
	bF = ag
	bG = r
	bH = g
	bI = W
	bJ = C
D:
	bK = bF
	bL = bG
	D = bH
	bM = e
	X = bI
	ah = bJ
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = m.G1
	if dn == 0 {
		goto F
	}
	ai = bK
	E = bL
	t = bM
G:
	dq = m.G1
	if ai != 0 {
		goto H
	}
	bO = 1
I:
	if bO != 0 {
		goto J
	}
	bR = X
K:
	dv = m.G1
	if dv == 0 {
		goto L
	}
	aY = ai
	aZ = D
	a0 = bR
	a1 = ah
M:
	dw = m.G1
	if dw == 0 {
		bm = aY
		cA = E
		cB = aZ
		cC = t
		cD = c
		bn = a0
		cE = a1
		cF = d
		goto N
	}
	aA = aY
	aj = E
	a2 = aZ
	i = t
	a3 = a0
	bV = a1
O:
	dx = m.G1
	if dx == 0 {
		goto P
	}
	aE = aA
	a7 = aj
	F = a2
	aF = i
	a8 = c
	a9 = a3
	G = bV
Q:
	dA = m.G1
	if dA == 0 {
		goto R
	}
	b9 = aF
S:
	ca = aE
	cb = a7
	u = b9
	Z = a8
	aa = a9
	cc = d
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = m.G1
	if dB == 0 {
		goto U
	}
	ak = ca
	o = cb
	H = cc
V:
	dE = m.G1
	ce = 0
	if H&base.B2i32(dE == ce) == ce {
		goto W
	}
	ba = aa
X:
	dJ = m.G1
	if dJ == 0 {
		goto Y
	}
	ck = ak
	cl = u
	cm = Z
	cn = ba
Z:
	aH = ck
	aI = o
	aJ = cl
	aK = cm
	aL = cn
	aM = H
aa:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(q == 4) != 0 {
		goto ab
	}
	aN = aL
ac:
	dN = m.G1
	if aN != 0 {
		goto ad
	}
	cp = 1
ae:
	if cp == 0 {
		v = aH
		w = aI
		x = F
		y = aJ
		z = aK
		p = aN
		A = G
		B = aM
		goto a
	}
	al = aH
	am = aI
	an = F
	I = aJ
	J = aK
	ao = aN
	ab = G
	K = aM
c:
	dO = m.G1
	if dO|ab == 0 {
		goto af
	}
	cq = al
	cr = am
	L = an
	bd = ao
	ap = ab
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = m.G1
	if dP == 0 {
		goto ah
	}
	ac = cq
	ad = cr
ai:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(q == 5) != 0 {
		goto aj
	}
	aq = bd
ak:
	dV = m.G1
	if dV == 0 {
		goto al
	}
	cu = L
	cv = ap
am:
	dW = m.G1
	if dW == 0 {
		goto an
	}
	v = ac
	w = ad
	x = cu
	y = I
	z = J
	p = aq
	A = cv
	B = K
a:
	dX = m.G1
	if dX == 0 {
		goto ao
	}
	aO = v
	bf = w
	bg = x
	bh = y
	bi = z
	bj = p
	bk = A
	bl = B
d:
	dY = m.G1
	if dY == 0 {
		goto ap
	}
	cy = aO
	cz = bj
aq:
	bm = cy
	cA = bf
	cB = bg
	cC = bh
	cD = bi
	bn = cz
	cE = bk
	cF = bl
N:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(q == 6) != 0 {
		goto ar
	}
	cH = bm
as:
	d3 = m.G1
	if d3 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 40
	cM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	cO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cT = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cU = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = cN
	as = cW
	g = cO
	e = cP
	c = cQ
	f = cR
	l = cS
	bo = cT
	bp = cU
	d = cV
	goto h
b:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = V
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = U
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 40
	m.StepsLeft = b
	return 0
i:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	q = c3
	goto j
k:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	at = bq
	C = as | e
	goto l
m:
	if C != 0 {
		af = ae
		r = as
		goto r
	}
	br = base.B2i32(g|c == 0)
	if g|c == 0 {
		v = ae
		w = br
		x = g
		y = e
		z = c
		p = at
		A = C
		B = d
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if c6 <= 1 {
		goto au
	}
	bs = 0
av:
	au = bs
	aP = br
	goto n
au:
	bs = 128
	goto av
o:
	bu = 1
	m.StepsLeft = b - 1
	c8 = Fn9022(m, f, l, au, -1, bu)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == bu {
		N = au
		O = aP
		P = g
		Q = e
		R = c
		S = at
		T = C
		U = d
		V = 0
		goto b
	}
	aQ = c8
	goto p
q:
	m.StepsLeft = b
	return aQ
s:
	av = at
	goto t
u:
	if r != 0 {
		goto aw
	}
	bv = 1
ax:
	if bv == 0 {
		aA = af
		aj = r
		a2 = g
		i = e
		a3 = av
		bV = C
		goto O
	}
	if e != 0 {
		goto ay
	}
	bw = c
az:
	W = base.B2i32(bw == 0)
	goto v
aw:
	bv = av
	goto ax
ay:
	bw = g
	goto az
w:
	if W != 0 {
		ag = af
		goto B
	}
	de = *(*int32)(unsafe.Add(a, uint32(af+12)))
	if de <= 1 {
		goto aA
	}
	bx = 0
aB:
	aw = bx
	goto x
aA:
	bx = 128
	goto aB
y:
	aR = 1
	m.StepsLeft = b - 1
	dg = Fn9022(m, f, l, aw, -1, aR)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == aR {
		N = aw
		O = r
		P = g
		Q = e
		R = c
		S = W
		T = C
		U = d
		V = aR
		goto b
	}
	aS = dg
	goto z
A:
	m.StepsLeft = b
	return aS
C:
	if e != 0 {
		goto aC
	}
	s = r
aD:
	if e != 0 {
		goto aE
	}
	by = g
aF:
	if by == 0 {
		goto aG
	}
	if s == 0 {
		aO = ag
		bf = r
		bg = g
		bh = e
		bi = c
		bj = W
		bk = s
		bl = d
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	ay = *(*int32)(unsafe.Add(a, uint32(aV)))
	bC = base.B2i32(ay <= 0)
	if ay <= 0 {
		aO = ag
		bf = bC
		bg = aV
		bh = e
		bi = c
		bj = W
		bk = ay
		bl = d
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	dm = base.B2i32(1 < bD)
	if 1 < bD {
		goto aH
	}
	bE = 128
aI:
	bF = dm
	bG = bC
	bH = aV + 8
	bI = bE
	bJ = ay
	goto D
aC:
	s = e
	goto aD
aE:
	by = c
	goto aF
aG:
	m.StepsLeft = b - 1
	n = Fn12690(m, 12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n == 0 {
		goto aJ
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if ax == 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	bz = Fn12689(m, ax)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto e
	}
	aT = -5
aL:
	if aT != 0 {
		v = ax
		w = r
		x = n
		y = e
		z = c
		p = aT
		A = s
		B = d
		goto a
	}
	bB = 4
	aU = *(*int32)(unsafe.Add(a, uint32(s+bB)))
	*(*int32)(unsafe.Add(a, uint32(n+bB))) = aU
	if aU != 0 {
		goto aM
	}
aN:
	m.StepsLeft = b
	return 0
aJ:
	m.StepsLeft = b
	return -5
e:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(n+4))) = bA
	*(*int32)(unsafe.Add(a, uint32(n+8))) = ax
	aT = bA
	goto aL
aK:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto e
aM:
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	base.MemoryCopy(m, dk, dl, aU)
	goto aN
aH:
	bE = 0
	goto aI
F:
	do = *(*int32)(unsafe.Add(a, uint32(D)))
	dp = *(*int32)(unsafe.Add(a, uint32(D-4)))
	bN = dp - 1
	ai = base.B2i32(uint32(bN) < uint32(X))
	E = bN
	t = do
	goto G
H:
	bO = dq
	goto I
J:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(q == 2) != 0 {
		goto aO
	}
	az = X
aP:
	du = m.G1
	if az != 0 {
		goto aQ
	}
	bQ = 1
aR:
	if bQ == 0 {
		v = ai
		w = E
		x = D
		y = t
		z = c
		p = az
		A = ah
		B = d
		goto a
	}
	bR = az
	goto K
aO:
	bP = 1
	m.StepsLeft = b - 1
	ds = Fn9022(m, f, l, X, E, bP)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == bP {
		N = ai
		O = E
		P = D
		Q = t
		R = c
		S = X
		T = ah
		U = d
		V = 2
		goto b
	}
	az = ds
	goto aP
aQ:
	bQ = du
	goto aR
L:
	aW = base.B2i32(t != -1)
	if aW == 0 {
		goto aS
	}
	bS = D + 8
	bT = 1
	bU = t + bT
	aX = ah - bT
	if aX != 0 {
		bK = aW
		bL = E
		D = bS
		bM = t
		X = bU
		ah = aX
		goto E
	}
	aY = aW
	aZ = bS
	a0 = bU
	a1 = aX
	goto M
aS:
	m.StepsLeft = b
	return 0
P:
	if a2 == 0 {
		goto aT
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	b2 = a5 + 4
	b3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if c != 0 {
		al = aA
		am = aj
		an = b2
		I = a5
		J = c
		ao = a3
		ab = b3
		K = d
		goto c
	}
	a6 = aj
	b4 = b2
	b5 = b3
aU:
	dz = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	if dz <= 1 {
		goto aV
	}
	b6 = 0
aW:
	b7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aE = base.B2i32(b8 <= 0)
	a7 = a6
	F = b4
	aF = b7
	a8 = b8
	a9 = b6
	G = b5
	goto Q
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(aj)))
	aB = bW + 4
	aC = *(*int32)(unsafe.Add(a, uint32(bW)))
	if c != 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	j = Fn12690(m, 12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	if j == 0 {
		goto aY
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aD == 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	bX = Fn12689(m, aD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	if bX != 0 {
		goto f
	}
	a4 = -5
a0:
	if a4 != 0 {
		v = aD
		w = j
		x = aB
		y = i
		z = c
		p = a4
		A = aC
		B = d
		goto a
	}
	bZ = 4
	Y = *(*int32)(unsafe.Add(a, uint32(i+bZ)))
	*(*int32)(unsafe.Add(a, uint32(j+bZ))) = Y
	dy = base.B2i32(Y == 0)
	if Y == 0 {
		al = dy
		am = j
		an = aB
		I = i
		J = c
		ao = Y
		ab = aC
		K = d
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	base.MemoryCopy(m, b0, b1, Y)
	al = b0
	am = b1
	an = aB
	I = i
	J = c
	ao = Y
	ab = aC
	K = d
	goto c
aX:
	a6 = i
	b4 = aB
	b5 = aC
	goto aU
aY:
	m.StepsLeft = b
	return -5
f:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(j+4))) = bY
	*(*int32)(unsafe.Add(a, uint32(j+8))) = aD
	a4 = bY
	goto a0
aZ:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto f
aV:
	b6 = 128
	goto aW
R:
	if aE != 0 {
		aH = aE
		aI = a7
		aJ = aF
		aK = a8
		aL = a9
		aM = d
		goto aa
	}
	b9 = aF + 8
	goto S
U:
	dC = *(*int32)(unsafe.Add(a, uint32(u-4)))
	cd = dC - 1
	dD = *(*int32)(unsafe.Add(a, uint32(u)))
	ak = cd
	o = dD
	H = base.B2i32(uint32(cd) < uint32(aa))
	goto V
W:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(q == 3) != 0 {
		goto a1
	}
	aG = aa
a2:
	dI = m.G1
	if aG != 0 {
		goto a3
	}
	cg = 1
a4:
	if cg == 0 {
		v = ak
		w = o
		x = F
		y = u
		z = Z
		p = aG
		A = G
		B = H
		goto a
	}
	ba = aG
	goto X
a1:
	cf = 1
	m.StepsLeft = b - 1
	dG = Fn9022(m, f, l, aa, ak, cf)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == cf {
		N = ak
		O = o
		P = F
		Q = u
		R = Z
		S = aa
		T = G
		U = H
		V = 3
		goto b
	}
	aG = dG
	goto a2
a3:
	cg = dI
	goto a4
Y:
	bb = base.B2i32(o == -1)
	if o == -1 {
		al = bb
		am = o
		an = F
		I = u
		J = Z
		ao = ba
		ab = G
		K = H
		goto c
	}
	ch = u + 8
	ci = 1
	cj = o + ci
	bc = Z - ci
	if bc != 0 {
		ca = bb
		cb = o
		u = ch
		Z = bc
		aa = cj
		cc = H
		goto T
	}
	ck = bb
	cl = ch
	cm = bc
	cn = cj
	goto Z
ab:
	co = 1
	m.StepsLeft = b - 1
	dL = Fn9022(m, f, l, aL, -1, co)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == co {
		N = aH
		O = aI
		P = F
		Q = aJ
		R = aK
		S = aL
		T = G
		U = aM
		V = 4
		goto b
	}
	aN = dL
	goto ac
ad:
	cp = dN
	goto ae
af:
	m.StepsLeft = b
	return 0
ah:
	dQ = *(*int32)(unsafe.Add(a, uint32(L+4)))
	dR = *(*int32)(unsafe.Add(a, uint32(L)))
	ac = dR
	ad = dQ
	goto ai
aj:
	cs = 1
	m.StepsLeft = b - 1
	dT = Fn9022(m, f, l, ac, ad, cs)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == cs {
		N = ac
		O = ad
		P = L
		Q = I
		R = J
		S = bd
		T = ap
		U = K
		V = 5
		goto b
	}
	aq = dT
	goto ak
al:
	if aq != 0 {
		v = ac
		w = ad
		x = L
		y = I
		z = J
		p = aq
		A = ap
		B = K
		goto a
	}
	ct = L + 8
	be = ap - 1
	if be != 0 {
		cq = ac
		cr = ad
		L = ct
		bd = aq
		ap = be
		goto ag
	}
	cu = ct
	cv = be
	goto am
an:
	m.StepsLeft = b
	return 0
ao:
	m.StepsLeft = b
	return p
ap:
	cw = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	dZ = base.B2i32(1 < cw)
	if 1 < cw {
		goto a5
	}
	cx = 128
a6:
	cy = dZ
	cz = cx
	goto aq
a5:
	cx = 0
	goto a6
ar:
	cG = 1
	m.StepsLeft = b - 1
	d1 = Fn9022(m, f, l, bn, -1, cG)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == cG {
		N = bm
		O = cA
		P = cB
		Q = cC
		R = cD
		S = bn
		T = cE
		U = cF
		V = 6
		goto b
	}
	cH = d1
	goto as
at:
	m.StepsLeft = b
	return cH
}
func Fn9451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cC, cD, cE, cF, cG, e, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, x, R, S, aT, bu, aU, X, bv, aV int32
	var Y, Z, aa, ab, ac, ad, ae, cX, cY, cZ, c0, c1, c2, c3, r, c4 int32
	var bw, bx, k, aW, c5, by, c6, c7, af, c8, aX, bz, c9, da, aY, bA int32
	var db, dc, au, ag, ah, dd, de, bB, df, l, dg, dh, di, av, dj, dk int32
	var dl, aZ, dm, bC, a0, bD, bE, n, a1, a2, a3, f, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, dn, bF, bG, bH, bI, bJ, bK, s, t, u, j int32
	var bL, bM, bN, bO, bP, o, v, bQ, do, p, ai, aj, T, aw, ak, dp int32
	var dq, y, z, ax, bR, dr, bS, bT, ds, al, ay, d, c, i, dt, bU int32
	var du, bV, az, aA, dv, dw, am, dx, dy, dz, bW, dA, bd, be, dB, bX int32
	var bY, an, dC, bZ, aB, dD, ao, dE, dF, dG, dH, dI, aC, dJ, dK, dL int32
	var dM, aD, b0, b1, b2, dN, dO, dP, dQ, dR, dS, dT, b3, dU, dV, bf int32
	var b4, b5, b6, b7, b8, dW, aE, dX, b9, aF, ca, aG, dY, cb, dZ, cc int32
	var cd, ce, cf, cg, d0, bg, bh, d1, ch, bi, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, aH, ea, eb, ec, ed, ee, ci, cj, w, ef, ck, eg, eh, bj int32
	var ei, cl, ej, cm, aI, U, ek, bk, cn, el, bl, em, ap, bm, en, aq int32
	var eo, bn, co, bo, cp, ep, aJ, eq, bp, er, es, aK, aL, et, eu, ev int32
	var ew, ex, aM, ey, ez, cq, eA, V, aN, aO, eB, eC, cr, eD, eE, eF int32
	var aP, eG, eH, eI, bq, eJ, br, eK, cs, aQ, aR, eL, ct, eM, eN, eO int32
	var ar, W, as, at, q, eP, cu, cv, cw, bs, eQ, bt, cx, cy, cz, cA int32
	var cB, aS, eR, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, eS, eT, eU, eV, eW, eX, g, eY, eZ, e0 int32
	var e1 int64
	h = 0
	cC = m.G1
	if cC == 2 {
		goto q
	}
	x = l0
	R = l1
	S = l2
	aT = h
	bu = h
	aU = h
	X = h
	bv = h
	aV = h
	Y = h
	Z = h
	aa = h
	ab = h
	ac = h
	ad = h
	ae = h
r:
	cX = m.G1
	if cX == 2 {
		goto s
	}
	r = h
t:
	c4 = m.G1
	if c4 == 0 {
		goto u
	}
	k = bu
	aW = bv
v:
	c5 = m.G1
	by = 0
	if base.B2i32(c5 == by)|base.B2i32(r == by) != 0 {
		goto w
	}
	af = aV
x:
	c8 = m.G1
	if c8 == 0 {
		goto y
	}
	au = aT
	ag = aU
	ah = aW
z:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(r == 1) != 0 {
		goto A
	}
	l = af
B:
	dg = m.G1
	if dg == 0 {
		goto C
	}
	av = R
D:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(r == 2) != 0 {
		goto E
	}
	aZ = av
F:
	dm = m.G1
	if dm == 0 {
		goto G
	}
	bE = aZ
	n = Y
H:
	a1 = x
	a2 = bE
	a3 = S
	f = au
	a4 = ag
	a5 = X
	a6 = ah
	a7 = Z
	a8 = aa
	a9 = ab
	ba = ac
	bb = ad
	bc = ae
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = m.G1
	if dn == 0 {
		goto I
	}
	bI = a2
	bJ = a7
	bK = a8
	s = ba
	t = bb
	u = bc
J:
	j = a1
	bL = bI
	bM = a3
	bN = a4
	bO = a5
	bP = a6
	o = bJ
	v = bK
	bQ = a9
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = m.G1
	if do != 0 {
		goto L
	}
	p = o << 3
M:
	ai = bL
	aj = bM
	T = bN
	aw = bO
	ak = bP
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = m.G1
	if dp == 0 {
		goto N
	}
	al = ai
	ay = aj
	d = T
	c = aw
	i = ak
O:
	dt = m.G1
	if dt == 0 {
		goto P
	}
	az = al
	aA = ay
Q:
	dv = m.G1
	if dv == 0 {
		goto R
	}
	am = az
S:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(r == 3) != 0 {
		goto T
	}
U:
	dz = m.G1
	if dz == 0 {
		aI = am
		U = aA
		goto e
	}
	bW = am
V:
	dA = m.G1
	if dA == 0 {
		goto W
	}
	bY = bW
	an = aA
X:
	dC = m.G1
	if dC == 0 {
		goto Y
	}
	aB = bY
Z:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(r == 4) != 0 {
		goto aa
	}
ab:
	ee = m.G1
	if ee == 0 {
		goto ac
	}
	cm = aB
ad:
	aI = cm
	U = an
e:
	ek = m.G1
	if ek == 0 {
		goto ae
	}
	ap = aI
	bm = U
af:
	en = m.G1
	if en == 0 {
		goto ag
	}
ah:
	eD = m.G1
	if eD == 0 {
		goto ai
	}
	aP = bm
aj:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(r == 5) != 0 {
		goto ak
	}
	bq = aP
al:
	eJ = m.G1
	if eJ == 0 {
		goto am
	}
	aQ = j
	aR = ap
an:
	eL = m.G1
	if aQ != 0 {
		goto ao
	}
	ct = 1
ap:
	if ct != 0 {
		goto aq
	}
ar:
	eO = m.G1
	if eO == 0 {
		goto as
	}
	ar = aQ
	W = aR
	as = d
	at = c
	q = i
d:
	eP = m.G1
	if eP == 0 {
		goto at
	}
	aS = l
f:
	eR = m.G1
	if eR == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + -64
	cG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+56))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+60))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = cH
	R = cW
	S = cI
	aT = cJ
	bu = cK
	aU = cL
	X = cM
	bv = cN
	aV = cO
	Y = cP
	Z = cQ
	aa = cR
	ab = cS
	ac = cT
	ad = cU
	ae = cV
	goto r
a:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = Q
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = P
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - -64
	m.StepsLeft = b
	return 0
s:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	r = c3
	goto t
u:
	bw = m.G0
	bx = bw - 16
	m.G0 = bx
	k = bx
	aW = bw
	goto v
w:
	m.StepsLeft = b - 1
	c6 = Fn9450(m, x, R)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		A = x
		B = R
		C = S
		D = aT
		E = aU
		F = X
		G = aW
		H = aV
		I = Y
		J = Z
		K = aa
		L = ab
		N = ac
		O = ad
		P = ae
		Q = 0
		goto a
	}
	af = c6
	goto x
y:
	if af != 0 {
		aS = af
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aX
	bz = aX + 20
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+16))))
	if c9&1 == 0 {
		goto av
	}
	aY = bz
aw:
	bA = aY + 12
	db = *(*int32)(unsafe.Add(a, uint32(bA)))
	dc = *(*int32)(unsafe.Add(a, uint32(db+8)))
	au = aY
	ag = bA
	ah = dc
	goto z
av:
	da = *(*int32)(unsafe.Add(a, uint32(bz)))
	aY = da
	goto aw
A:
	m.StepsLeft = b - 1
	de = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, R, S)
	a = m.M
	b = m.StepsLeft
	bB = 1
	df = m.G1
	if df == bB {
		A = x
		B = R
		C = S
		D = au
		E = ag
		F = X
		G = ah
		H = af
		I = Y
		J = Z
		K = aa
		L = ab
		N = ac
		O = ad
		P = ae
		Q = bB
		goto a
	}
	l = de
	goto B
C:
	dh = *(*int32)(unsafe.Add(a, uint32(ag)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	av = di
	goto D
E:
	m.StepsLeft = b - 1
	dk = m.T0[av].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		A = x
		B = av
		C = S
		D = au
		E = ag
		F = X
		G = ah
		H = l
		I = Y
		J = Z
		K = aa
		L = ab
		N = ac
		O = ad
		P = ae
		Q = 2
		goto a
	}
	aZ = dk
	goto F
G:
	bC = 2147483647
	a0 = aZ & bC
	if a0 != 0 {
		goto ax
	}
	bD = bC
ay:
	bE = a0
	n = bD
	goto H
ax:
	bD = a0
	goto ay
I:
	bF = f + 4
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = bG - 1
	bI = bG
	bJ = bH & n
	bK = 0
	s = f + 16
	t = bF
	u = bH
	goto J
L:
	p = bQ
	goto M
N:
	dq = *(*int32)(unsafe.Add(a, uint32(s)))
	y = p + dq
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto az
	}
	dr = base.B2i32(n == z&2147483647)
	if n == z&2147483647 {
		bS = z
		goto h
	}
	ar = j
	W = y
	as = T
	at = dr
	q = z
	goto d
h:
	bT = y + 4
	ds = *(*int32)(unsafe.Add(a, uint32(bT)))
	al = y
	ay = z
	d = bT
	c = ds
	i = bS
	goto O
az:
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if ax != 0 {
		goto aA
	}
	bR = n
aB:
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	if ax != 0 {
		ai = y
		aj = z
		T = ax
		ak = n
		goto c
	}
	bS = n
	goto h
aA:
	bR = ax
	goto aB
P:
	switch c {
	case 0:
	case 1:
		ar = j
		W = al
		as = d
		at = c
		q = i
		goto d
	case 2:
		bY = al
		an = ay
		goto X
	default:
		ap = al
		bm = ay
		goto af
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bU + 1
	du = *(*int32)(unsafe.Add(a, uint32(t)))
	bV = du * 3
	az = base.B2i32(uint32(bU<<2) < uint32(bV))
	aA = bV
	goto Q
R:
	if az != 0 {
		bW = az
		goto V
	}
	dw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	am = dw
	goto S
T:
	m.StepsLeft = b - 1
	Fn9452(m, am, j)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		A = j
		B = am
		C = aA
		D = f
		E = d
		F = c
		G = i
		H = l
		I = n
		J = o
		K = v
		L = p
		N = s
		O = t
		P = u
		Q = 3
		goto a
	}
	goto U
W:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd != 0 {
		goto aC
	}
	be = l
aD:
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if bd == 0 {
		goto aE
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	bX = dB - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	ai = bX
	aj = be
	T = d
	aw = c
	ak = i
	goto c
aC:
	be = bd
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 12
	aS = l
	goto f
Y:
	bZ = *(*int32)(unsafe.Add(a, _consts[37]))
	if bZ != 0 {
		aI = bZ
		U = an
		goto e
	}
	aB = k + 8
	goto Z
aa:
	ao = 0
	dE = m.G1
	if dE == 2 {
		goto aF
	}
	aD = aB
	b0 = ao
	b1 = ao
	b2 = ao
aG:
	dN = m.G1
	if dN == 2 {
		goto aH
	}
	b3 = ao
aI:
	dU = m.G1
	if dU == 0 {
		goto aJ
	}
	b9 = ao
	aF = b0
	ca = b1
	aG = b2
aK:
	dY = m.G1
	if dY == 0 {
		goto aL
	}
	bh = ca
aM:
	d1 = m.G1
	ch = 0
	if base.B2i32(d1 == ch)|base.B2i32(b3 == ch) != 0 {
		goto aN
	}
i:
	d3 = m.G1
	if d3 == 0 {
		goto aO
	}
j:
	ed = m.G1
	if ed == 1 {
		A = j
		B = aB
		C = an
		D = f
		E = d
		F = c
		G = i
		H = l
		I = n
		J = o
		K = v
		L = p
		N = s
		O = t
		P = u
		Q = 4
		goto a
	}
	goto ab
aF:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 16
	dI = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	dK = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = dJ
	b0 = dM
	b1 = dK
	b2 = dL
	goto aG
aP:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = bi
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = aF
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 16
	goto j
aH:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	b3 = dT
	goto aI
aJ:
	dV = m.G0
	bf = dV - 16
	m.G0 = bf
	b4 = *(*int32)(unsafe.Add(a, _consts[38]))
	b5 = *(*int32)(unsafe.Add(a, _consts[37]))
	if b5 != 0 {
		aE = b5
		goto k
	}
	m.StepsLeft = b - 1
	b6 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = b6
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(b6+28)))
	if b8 == b7 {
		aE = b7
		goto k
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	aE = dW
k:
	dX = *(*int32)(unsafe.Add(a, uint32(b4+44)))
	b9 = base.B2i32(aE != dX)
	aF = bf
	ca = aE
	aG = b4
	goto aK
aL:
	if b9 == 0 {
		goto aQ
	}
	cd = *(*int32)(unsafe.Add(a, _consts[37]))
	if cd != 0 {
		bg = cd
		goto l
	}
	m.StepsLeft = b - 1
	ce = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = ce
	cf = 0
	cg = *(*int32)(unsafe.Add(a, uint32(ce+28)))
	if cg == cf {
		bg = cf
		goto l
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(cg+12)))
	bg = d0
l:
	bh = bg
	goto aM
aQ:
	cb = aG + 48
	dZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = dZ + 1
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	*(*int32)(unsafe.Add(a, uint32(aD))) = cc
	goto i
aN:
	bi = 0
	m.StepsLeft = b - 1
	Fn11437(m, bh, aG, bi, bi, aD)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		goto aP
	}
	goto i
aO:
	m.G0 = aF + 16
	goto j
ac:
	ci = *(*int32)(unsafe.Add(a, _consts[37]))
	if ci != 0 {
		aI = ci
		U = an
		goto e
	}
	cj = k + 8
	w = *(*int32)(unsafe.Add(a, _consts[38]))
	ef = *(*int32)(unsafe.Add(a, uint32(w+184)))
	ck = *(*int32)(unsafe.Add(a, uint32(w+44)))
	if ef != ck {
		goto m
	}
	eg = *(*int32)(unsafe.Add(a, uint32(w+188)))
	eh = *(*int32)(unsafe.Add(a, uint32(w+48)))
	if eg != eh {
		goto m
	}
	m.StepsLeft = b - 1
	Fn10052(m, w, ck)
	a = m.M
	b = m.StepsLeft
m:
	bj = w + 48
	ei = *(*int32)(unsafe.Add(a, uint32(bj)))
	cl = ei - 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = cl
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl
	ej = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ej == 0 {
		goto aR
	}
aS:
	cm = cj
	goto ad
aR:
	*(*int32)(unsafe.Add(a, uint32(w+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, w+40)
	a = m.M
	b = m.StepsLeft
	goto aS
ae:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bk
	cn = bk + 20
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bk+16))))
	bl = el & 1
	if bl != 0 {
		a1 = j
		a2 = bl
		a3 = U
		f = cn
		a4 = d
		a5 = c
		a6 = i
		a7 = o
		a8 = v
		a9 = p
		ba = s
		bb = t
		bc = u
		goto g
	}
	em = *(*int32)(unsafe.Add(a, uint32(cn)))
	a1 = j
	a2 = bl
	a3 = U
	f = em
	a4 = d
	a5 = c
	a6 = i
	a7 = o
	a8 = v
	a9 = p
	ba = s
	bb = t
	bc = u
	goto g
ag:
	if c&3 != 0 {
		goto n
	}
	aq = 0
	eo = m.G0
	bn = eo - 16
	m.G0 = bn
	if c == aq {
		V = aq
		goto b
	}
	if c&3 != 0 {
		V = aq
		goto b
	}
	co = *(*int32)(unsafe.Add(a, _consts[37]))
	if co == 0 {
		goto aT
	}
	aJ = co
aU:
	if aJ != 0 {
		goto aV
	}
aW:
	bp = aJ
o:
	m.StepsLeft = b - 1
	er = Fn5582(m, bp)
	a = m.M
	b = m.StepsLeft
	aK = er
aX:
	aL = 0
	et = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if et == aL {
		goto p
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu+36)))
	if ev == aK {
		goto p
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(aK+16))))
	if ew&128 == 0 {
		V = aL
		goto b
	}
p:
	ex = *(*int32)(unsafe.Add(a, uint32(aK+1340)))
	if ex == 0 {
		V = aL
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aM+28))))
	if ey&1 == 0 {
		V = aL
		goto b
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(aM+8)))
	ez = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	cq = base.I32_wrap_i64(int64(uint64(e1*base.I64_extend_i32_u(c-ez)) >> 48))
	eA = *(*int32)(unsafe.Add(a, uint32(aM+int32(uint32(cq)>>3)&8188+316)))
	V = int32(uint32(eA^-1)>>(uint(cq)%32)) & 1
b:
	m.G0 = bn + 16
	if V == 0 {
		goto n
	}
	if bm < 0 {
		ar = j
		W = ap
		as = d
		at = c
		q = i
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == aN {
		goto aY
	}
	aO = aN
aZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	eB = base.B2i32(aN != c)
	if aN != c {
		ai = eB
		aj = aO
		T = d
		aw = c
		ak = i
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(f)))
	cr = eC - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cr
	ai = cr
	aj = aO
	T = d
	aw = c
	ak = i
	goto c
n:
	goto ah
a0:
	es = *(*int32)(unsafe.Add(a, uint32(aJ+328)))
	aK = es
	goto aX
aT:
	m.StepsLeft = b - 1
	bo = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = bo
	if bo == 0 {
		bp = aq
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(bo+28)))
	if cp == 0 {
		bp = aq
		goto o
	}
	ep = *(*int32)(unsafe.Add(a, uint32(cp+12)))
	aJ = ep
	goto aU
aV:
	eq = *(*int32)(unsafe.Add(a, _consts[47]))
	if eq == 0 {
		goto a0
	}
	goto aW
aY:
	aO = 0
	goto aZ
ai:
	eE = *(*int32)(unsafe.Add(a, uint32(f+12)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE+4)))
	aP = eF
	goto aj
ak:
	m.StepsLeft = b - 1
	eH = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, l, c)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		A = j
		B = ap
		C = aP
		D = f
		E = d
		F = c
		G = i
		H = l
		I = n
		J = o
		K = v
		L = p
		N = s
		O = t
		P = u
		Q = 5
		goto a
	}
	bq = eH
	goto al
am:
	if bq == 0 {
		ar = j
		W = ap
		as = d
		at = c
		q = i
		goto d
	}
	br = 12
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + br
	eK = *(*int32)(unsafe.Add(a, uint32(f+br)))
	cs = *(*int32)(unsafe.Add(a, uint32(eK+br)))
	aQ = base.B2i32(cs == 0)
	aR = cs
	goto an
ao:
	ct = eL
	goto ap
aq:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(r == 6) != 0 {
		goto a1
	}
a2:
	goto ar
a1:
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		A = aQ
		B = aR
		C = bq
		D = f
		E = d
		F = c
		G = i
		H = l
		I = n
		J = o
		K = v
		L = p
		N = s
		O = t
		P = u
		Q = 6
		goto a
	}
	goto a2
as:
	aS = c
	goto f
at:
	cu = 0
	cv = base.B2i32(q < cu)
	if cv == cu {
		goto a3
	}
	cx = cv
	cy = at
	cz = q
a4:
	cA = v + 1
	cB = cA + o
	j = ar
	bL = cB
	bM = cx
	bN = as
	bO = cy
	bP = cz
	o = u & cB
	v = cA
	bQ = p
	goto K
a3:
	cw = q | -2147483648
	bs = *(*int32)(unsafe.Add(a, uint32(W)))
	eQ = base.B2i32(q == bs)
	if q == bs {
		goto a5
	}
	bt = bs
a6:
	*(*int32)(unsafe.Add(a, uint32(W))) = bt
	cx = bt
	cy = cw
	cz = eQ
	goto a4
a5:
	bt = cw
	goto a6
au:
	m.G0 = k + 16
	m.StepsLeft = b
	return aS
}
func Fn9478(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, b9, ca, cb, cc, cd, i, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, c, d, a5, a6, a7, aD, aE, aF, g, h, co, cp, cq, cr, cs int32
	var ct, cu, r, cv, a8, aG, ag, ah, cw, a9, ba, ai, aH, cx, bb, aI int32
	var cy, bc, cz, cA, aj, cB, bd, be, cC, cD, aJ, cE, bf, n, bg, cF int32
	var bh, bi, aK, bj, cG, aL, bk, bl, bm, cH, cI, bn, V, o, q, j int32
	var f, cJ, cK, bo, cL, cM, W, bp, X, cN, bq, br, aM, w, cO, cP int32
	var cQ, ak, cR, bs, Y, al, cS, bt, aN, cT, bu, bv, am, cU, aO, cV int32
	var cW, bw, an, aP, cX, cY, cZ, Z, c0, bx, by, c1, c2, bz, bA, bB int32
	var bC, e, s, aQ, bD, c3, c4, bE, p, t, aa, c5, aR, c6, ao, aS int32
	var ap, aq, c7, bF, bG, ar, as, c8, bH, c9, da, db, bI, at, dc, bJ int32
	var bK, dd, de, aT, bL, df, bM, bN, bO, aU, dg, bP, bQ, aV, x, y int32
	var z, A, dh, aW, aX, aY, au, ab, B, di, dj, dk, dl, dm, dn, aZ int32
	var do, dp, ac, bR, u, dq, bS, C, D, E, v, F, G, H, I, J int32
	var dr, bT, bU, bV, bW, bX, bY, bZ, b0, b1, ds, av, dt, du, dv, dw int32
	var dx, a0, dy, dz, dA, aw, a1, b2, dB, dC, dD, dE, dF, dG, dH, ad int32
	var dI, dJ, b3, dK, b4, a2, dL, dM, ae, dN, b5, b6, dO, dP, b7, dQ int32
	var ax, af, dR, dS, dT, b8, dU, ay, dV, dW, az, dX, dY, dZ, a3, d0 int32
	var d1, d2, aA, aB, aC, d3, d4, d5, d6, d7, d8, a4, d9, ea, eb, ec int32
	var ed, K, L, N, O, P, Q, R, S, T, U, ee, ef, eg, eh, ei int32
	var ej, k, ek, el, em int32
	l = 0
	b9 = m.G1
	if b9 == 2 {
		goto n
	}
	c = l0
	d = l1
	a5 = l
	a6 = l
	a7 = l
	aD = l
	aE = l
	aF = l
	g = l
	h = l
o:
	co = m.G1
	if co == 2 {
		goto p
	}
	r = l
q:
	cv = m.G1
	if cv == 0 {
		goto r
	}
	aG = a5
	ag = a6
	ah = a7
s:
	cw = m.G1
	if cw == 0 {
		goto t
	}
	ai = aG
	aH = ah
u:
	cx = m.G1
	if ai != 0 {
		goto v
	}
	bb = 1
w:
	aI = 0
	cy = m.G1
	if base.B2i32(cy == aI)|base.B2i32(r == aI) != 0 {
		goto x
	}
	bc = aI
y:
	if bc != 0 {
		goto z
	}
	aj = aH
A:
	cB = m.G1
	if cB == 0 {
		goto B
	}
	bf = ai
C:
	n = bf
	bg = aj
D:
	cF = m.G1
	if cF == 0 {
		goto E
	}
	V = ag
	o = bg
	q = aD
	j = aE
	f = aF
F:
	cJ = m.G1
	if cJ == 0 {
		goto G
	}
	aM = n
	w = o
H:
	cO = m.G1
	if cO == 0 {
		goto I
	}
	ak = aM
J:
	cR = m.G1
	if cR == 0 {
		goto K
	}
	am = ak
L:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(r == 1) != 0 {
		goto M
	}
	bw = d
N:
	an = bw
	aP = am
O:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(r == 2) != 0 {
		goto P
	}
	Z = an
Q:
	c0 = m.G1
	if c0 == 0 {
		goto R
	}
	bA = aP
	bB = V
	bC = w
S:
	e = Z
	s = bA
	aQ = bB
	bD = bC
T:
	c3 = m.G1
	if c3 == 0 {
		goto U
	}
	p = aQ
	t = bD
	aa = q
V:
	c5 = m.G1
	if c5 == 0 {
		goto W
	}
	ao = aa
	aS = j
	ap = g
	aq = h
X:
	c7 = m.G1
	if c7 == 0 {
		goto Y
	}
	ar = p
	as = aS
Z:
	c8 = m.G1
	if as != 0 {
		goto aa
	}
	bH = 1
ab:
	if bH != 0 {
		goto ac
	}
	at = ar
ad:
	dc = m.G1
	if dc == 0 {
		goto ae
	}
	bM = at
	bN = as
af:
	bO = bM
	aU = bN
ag:
	dg = m.G1
	if dg == 0 {
		goto ah
	}
	bQ = bO
ai:
	aV = bQ
	x = ao
	y = aU
	z = ap
	A = aq
h:
	dh = m.G1
	if dh == 0 {
		goto aj
	}
	au = s
	ab = aV
	B = f
ak:
	di = m.G1
	if di == 0 {
		goto al
	}
am:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(r == 4) != 0 {
		goto an
	}
f:
	dl = m.G1
	if dl == 0 {
		goto ao
	}
	bS = au
ap:
	C = e
	D = bS
	E = ab
	v = t
	F = x
	G = y
	H = B
	I = z
	J = A
b:
	dr = m.G1
	if dr == 0 {
		goto aq
	}
	bT = C
	bU = D
	bV = E
	bW = v
	bX = F
	bY = G
	bZ = H
	b0 = I
	b1 = J
ar:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(r == 5) != 0 {
		goto as
	}
at:
	ed = m.G1
	if ed == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 40
	cd = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = ce
	d = cn
	a5 = cf
	a6 = cg
	a7 = ch
	aD = ci
	aE = cj
	aF = ck
	g = cl
	h = cm
	goto o
a:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = U
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = T
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 40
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
	r = cu
	goto q
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = 1
	ag = base.B2i32(uint32(a8&532676608) < 12582912)
	ah = a8
	goto s
t:
	if ag != 0 {
		n = aG
		bg = ah
		goto D
	}
	a9 = 127
	ba = int32(uint32(ah)>>22) & a9
	ai = base.B2i32(ba != a9)
	aH = ba
	goto u
v:
	bb = cx
	goto w
x:
	bc = bb
	goto y
z:
	m.StepsLeft = b - 1
	cz = Fn4561(m, d)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		K = d
		L = ai
		N = ag
		O = aH
		P = aD
		Q = aE
		R = aF
		S = g
		T = h
		U = 0
		goto a
	}
	aj = cz
	goto A
B:
	bd = 0
	if aj < bd {
		aJ = bd
		goto i
	}
	be = aj & 16777215
	cC = *(*int32)(unsafe.Add(a, _consts[40]))
	if cC <= be {
		aJ = 0
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(be<<4)+uint32(_consts[41])))
	aJ = cD
i:
	cE = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	bf = cE
	goto C
E:
	bh = c & 3
	bi = d + 12
	if c == 0 {
		goto c
	}
	if bh != 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK&31 != 26 {
		goto c
	}
	if aK&127002 == 53274 {
		goto c
	}
	if aK&131072 != 0 {
		goto av
	}
	bj = 1610612736
aw:
	aL = bj
ax:
	bk = *(*int32)(unsafe.Add(a, uint32(bi)))
	bl = bk + n
	bm = 66584576
	if aL&bm != bm {
		goto ay
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(cH+16))))
	bn = cI
az:
	V = bi
	o = bk
	q = base.B2i32(bn-16 < bl)
	j = bl
	f = bh
	goto F
c:
	cG = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aL = cG
	goto ax
av:
	bj = 1879048193
	goto aw
ay:
	bn = int32(uint32(aL)>>17)&508 + 12
	goto az
G:
	if q != 0 {
		bq = *(*int32)(unsafe.Add(a, uint32(d)))
		br = 12288
		aM = base.B2i32(bq&br != br)
		w = bq
		goto H
	}
	if c == 0 {
		goto j
	}
	if f != 0 {
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cK & -1073754113
j:
	bo = d + 16
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cL&32 != 0 {
		goto aA
	}
	W = bo
aB:
	bp = c + 16
	if o == 0 {
		goto k
	}
	if o == 0 {
		goto k
	}
	base.MemoryCopy(m, bp, W, o)
k:
	X = bp + o
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cN)
	if n < 2 {
		C = X
		D = n
		E = W
		v = o
		F = q
		G = j
		H = f
		I = g
		J = h
		goto b
	}
	if n == 0 {
		C = X
		D = n
		E = W
		v = o
		F = q
		G = j
		H = f
		I = g
		J = h
		goto b
	}
	base.MemoryFill(m, X, int32(0), n)
	C = X
	D = n
	E = W
	v = o
	F = q
	G = j
	H = f
	I = g
	J = h
	goto b
aA:
	cM = *(*int32)(unsafe.Add(a, uint32(bo)))
	W = cM
	goto aB
I:
	if aM != 0 {
		ak = base.B2i32(w&18432 == 2048)
		goto J
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cQ = *(*int32)(unsafe.Add(a, uint32(d+20)))
	e = cQ
	s = cP
	aQ = V
	bD = w
	goto T
K:
	if ak != 0 {
		an = d
		aP = ak
		goto O
	}
	if d == 0 {
		goto l
	}
	if d&3 != 0 {
		goto l
	}
	Y = d + 4
d:
	al = *(*int32)(unsafe.Add(a, uint32(Y)))
	if al == 0 {
		goto aC
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if cS&8220 != 0 {
		goto aD
	}
	bu = al
aE:
	bv = bu
aF:
	am = bv
	goto L
l:
	switch d {
	case 0:
		Y = 28506244
		goto d
	default:
	case 2:
		goto aG
	case 6:
		goto aH
	}
	if d&1 != 0 {
		goto aI
	}
	bs = 28507740
aJ:
	Y = bs
	goto d
aH:
	Y = 28506240
	goto d
aG:
	Y = 28506236
	goto d
aI:
	bs = 28506172
	goto aJ
aC:
	bv = 0
	goto aF
aD:
	bt = al
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(bt+20)))
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if cT&8220 != 0 {
		bt = aN
		goto aK
	}
	bu = aN
	goto aE
M:
	aO = 1
	m.StepsLeft = b - 1
	cV = Fn9480(m, am, d, aO)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == aO {
		K = d
		L = am
		N = V
		O = w
		P = q
		Q = j
		R = f
		S = g
		T = h
		U = aO
		goto a
	}
	bw = cV
	goto N
P:
	m.StepsLeft = b - 1
	cY = Fn9481(m, an)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		K = an
		L = aP
		N = V
		O = w
		P = q
		Q = j
		R = f
		S = g
		T = h
		U = 2
		goto a
	}
	Z = cY
	goto Q
R:
	bx = Z + 16
	by = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	c1 = base.B2i32(by&32 == 0)
	if by&32 == 0 {
		goto aL
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = c2
aM:
	bA = bz
	bB = Z + 12
	bC = c1
	goto S
aL:
	bz = bx
	goto aM
U:
	c4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	p = bE
	t = c4
	aa = base.B2i32(bE&1073754112 != 8192)
	goto V
W:
	if aa != 0 {
		aV = p
		x = aa
		y = j
		z = g
		A = h
		goto h
	}
	if p&131072 != 0 {
		bT = e
		bU = s
		bV = p
		bW = t
		bX = aa
		bY = j
		bZ = f
		b0 = g
		b1 = h
		goto ar
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aR == s {
		aV = p
		x = aR
		y = j
		z = g
		A = h
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ao = aR
	aS = 1
	ap = c6
	aq = base.B2i32(uint32(p&532676608) < 12582912)
	goto X
Y:
	if aq != 0 {
		bO = p
		aU = aS
		goto ag
	}
	bF = 127
	bG = int32(uint32(p)>>22) & bF
	ar = bG
	as = base.B2i32(bG != bF)
	goto Z
aa:
	bH = c8
	goto ab
ac:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(r == 3) != 0 {
		goto aN
	}
	bI = ar
aO:
	at = bI
	goto ad
aN:
	m.StepsLeft = b - 1
	da = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		K = e
		L = s
		N = ar
		O = t
		P = ao
		Q = as
		R = f
		S = ap
		T = aq
		U = 3
		goto a
	}
	bI = da
	goto aO
ae:
	bJ = 0
	if at < bJ {
		aT = bJ
		goto m
	}
	bK = at & 16777215
	dd = *(*int32)(unsafe.Add(a, _consts[40]))
	if dd <= bK {
		aT = 0
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(bK<<4)+uint32(_consts[41])))
	aT = de
m:
	bL = aT + 12
	df = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = bL
	bN = df
	goto af
ah:
	bP = aU + ap
	m.StepsLeft = b - 1
	Fn5800(m, ao, bP)
	a = m.M
	b = m.StepsLeft
	bQ = bP
	goto ai
aj:
	aW = 0
	aX = base.B2i32(f == aW) & base.B2i32(c != aW)
	if aX == aW {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = s
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aY | 8192
	if aY < 0 {
		C = e
		D = aY
		E = aX
		v = t
		F = x
		G = y
		H = f
		I = z
		J = A
		goto b
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	au = base.B2i32(e == 0)
	ab = aX
	B = e & 3
	goto ak
aP:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = s
	goto aQ
al:
	if au != 0 {
		goto f
	}
	if B != 0 {
		goto f
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn5606(m, c, e)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		K = e
		L = au
		N = ab
		O = t
		P = x
		Q = y
		R = B
		S = z
		T = A
		U = 4
		goto a
	}
	goto f
ao:
	if ab != 0 {
		goto aR
	}
aS:
	dn = m.G0
	aZ = dn - 16
	m.G0 = aZ
	do = *(*int32)(unsafe.Add(a, _consts[37]))
	if do == 0 {
		goto aT
	}
aU:
	m.G0 = aZ + 16
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac&131072 != 0 {
		u = ac
		goto g
	}
	if e == 0 {
		u = ac
		goto g
	}
	if B != 0 {
		u = ac
		goto g
	}
	bR = ac | 131072
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	u = bR
g:
	dq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if dq|u&262144 != 0 {
		C = e
		D = u
		E = ab
		v = t
		F = x
		G = y
		H = B
		I = z
		J = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u | 262144
	bS = u
	goto ap
aR:
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dm | 4096
	goto aS
aT:
	m.StepsLeft = b - 1
	dp = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = dp
	goto aU
aq:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = v
	m.StepsLeft = b
	return c
as:
	av = 0
	dt = m.G1
	if dt == 2 {
		goto aV
	}
	aw = 25177192
	a1 = av
	b2 = av
aW:
	dB = m.G1
	if dB == 2 {
		goto aX
	}
	ad = av
aY:
	dI = m.G1
	if dI == 0 {
		goto aZ
	}
	b4 = av
	a2 = b2
a0:
	dL = m.G1
	if dL == 0 {
		goto a1
	}
	ae = a1
a2:
	dN = m.G1
	b5 = 0
	if base.B2i32(dN == b5)|base.B2i32(ad == b5) != 0 {
		goto a3
	}
	b7 = aw
a4:
	dQ = m.G1
	if dQ == 0 {
		goto a5
	}
	ax = b7
	af = ae
a6:
	dR = m.G1
	if dR == 0 {
		goto a7
	}
a8:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(ad == 1) != 0 {
		goto a9
	}
	ay = af
ba:
	dV = m.G1
	if dV == 0 {
		goto bb
	}
	az = ax
bc:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(ad == 2) != 0 {
		goto bd
	}
	a3 = az
be:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(ad == 3) != 0 {
		goto bf
	}
bg:
	d2 = m.G1
	if d2 == 0 {
		goto bh
	}
bi:
	ec = m.G1
	if ec == 1 {
		K = bT
		L = bU
		N = bV
		O = bW
		P = bX
		Q = bY
		R = bZ
		S = b0
		T = b1
		U = 5
		goto a
	}
	goto at
aV:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 12
	dx = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(a0)))
	dz = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	aw = dy
	a1 = dz
	b2 = dA
	goto aW
e:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = aC
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = aA
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a2
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 12
	goto bi
aX:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	ad = dH
	goto aY
aZ:
	dJ = m.G0
	b3 = dJ - 16
	m.G0 = b3
	m.StepsLeft = b - 1
	dK = Fn10166(m)
	a = m.M
	b = m.StepsLeft
	b4 = dK
	a2 = b3
	goto a0
a1:
	if b4 != 0 {
		ax = aw
		af = a1
		goto a6
	}
	dM = *(*int32)(unsafe.Add(a, _consts[77]))
	ae = dM
	goto a2
a3:
	b6 = 1
	m.StepsLeft = b - 1
	dO = Fn12637(m, 25398514, 34, b6, ae)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == b6 {
		aA = aw
		aB = ae
		aC = 0
		goto e
	}
	b7 = dO
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn11432(m, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = af
	goto a8
a9:
	m.StepsLeft = b - 1
	dT = Fn9365(m, ax, af)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	dU = m.G1
	if dU == b8 {
		aA = ax
		aB = af
		aC = b8
		goto e
	}
	ay = dT
	goto ba
bb:
	dW = *(*int32)(unsafe.Add(a, _consts[78]))
	az = dW
	goto bc
bd:
	m.StepsLeft = b - 1
	dY = Fn5040(m, az, ay)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		aA = az
		aB = ay
		aC = 2
		goto e
	}
	a3 = dY
	goto be
bf:
	m.StepsLeft = b - 1
	Fn5236(m, a3)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		aA = a3
		aB = ay
		aC = 3
		goto e
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, bn, bo, bp, bq, br, v, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, b, K, aa, aM, S, r, s, L, aN, t, u, bD, bE, bF int32
	var bG, bH, bI, bJ, f, bK, bL, aO, T, U, bM, bN, aP, bO, bP, aQ int32
	var e, bQ, bR, aR, bS, ab, bT, bU, bV, N, aS, bW, O, bX, bY, bZ int32
	var b0, aT, d, b1, b2, V, b3, aU, b4, at, b5, b6, b7, b8, b9, ca int32
	var cb, A, cc, cd, ce, cf, cg, ch, ci, ac, cj, aV, au, aW, ck, cl int32
	var aX, cm, cn, aY, co, cp, cq, av, cr, cs, ct, cu, cv, aZ, cw, cx int32
	var cy, cz, cA, cB, cC, x, cD, cE, a0, cF, cG, ad, W, aw, X, cH int32
	var a1, a2, ae, af, cI, a3, cJ, cK, cL, a4, ag, cM, a5, a6, cN, cO int32
	var ax, a7, cP, a8, a9, ay, ah, cQ, cR, P, Q, C, D, cS, ba, B int32
	var Y, cT, cU, bb, bc, ai, aj, ak, cV, bd, cW, cX, cY, be, al, cZ int32
	var bf, bg, bh, bi, c0, c1, az, am, bj, bk, G, E, an, y, H, I int32
	var c2, c3, ao, aA, c4, c5, c6, aB, c7, bl, J, aC, aD, c8, F, c9 int32
	var da, db, R, dc, dd, de, ap, df, dg, dh, di, aq, dj, dk, bm, dl int32
	var Z, aE, aF, ar, aG, aH, aI, dm, dn, as, do, dp, dq, aJ, aK, aL int32
	var dr, ds, g, h, i, j, k, l, n, o, p, q, dt, du, dv, dw int32
	var dx, dy, w, dz, dA, dB int32
	z = 0
	bn = m.G1
	if bn == 2 {
		goto k
	}
	b = l0
	K = l1
	aa = l2
	aM = z
	S = z
	r = z
	s = z
	L = z
	aN = z
	t = z
	u = z
l:
	bD = m.G1
	if bD == 2 {
		goto m
	}
	f = z
n:
	bK = m.G1
	if bK == 0 {
		goto o
	}
	T = aM
	U = aN
p:
	bM = m.G1
	if bM|T != 0 {
		goto q
	}
	e = K >> 1
r:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	ab = T
t:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	N = ab
v:
	aS = 1
	bW = m.G1
	if bW != 0 {
		goto w
	}
	O = base.B2i32(N&aS == 0)
x:
	bX = m.G1
	if O|bX == 0 {
		d = N >> (uint(aS) % 32)
		goto y
	}
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
	aT = L
A:
	d = aT
y:
	b1 = m.G1
	if b1 == 0 {
		goto B
	}
	V = N
C:
	b3 = m.G1
	if V != 0 {
		goto D
	}
	aU = 1
E:
	if aU == 0 {
		P = V
		Q = O
		C = r
		D = s
		goto c
	}
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	cC = m.G1
	if cC == 0 {
		goto H
	}
	ad = V
	W = O
	aw = r
	X = s
I:
	cH = m.G1
	if cH == 0 {
		goto J
	}
	ae = ad
	af = aw
K:
	cI = m.G1
	if af != 0 {
		goto L
	}
	a3 = 1
M:
	if a3 != 0 {
		goto N
	}
	ag = ae
O:
	cM = m.G1
	if cM == 0 {
		goto P
	}
	a8 = ag
	a9 = af
Q:
	ay = a8
	ah = a9
R:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
T:
	P = ay
	Q = W
	C = ah
	D = X
c:
	cS = m.G1
	if cS == 0 {
		goto U
	}
	B = P
	Y = Q
V:
	cT = m.G1
	if cT == 0 {
		goto W
	}
	ai = Y
	aj = C
	ak = D
X:
	cV = m.G1
	if ak != 0 {
		goto Y
	}
	bd = 1
Z:
	if bd != 0 {
		goto aa
	}
	al = aj
ab:
	cZ = m.G1
	if cZ == 0 {
		goto ac
	}
	G = e
	E = ai
	an = al
	y = ak
	H = t
	I = u
ad:
	c2 = m.G1
	if c2 == 0 {
		goto ae
	}
	ao = B
	aA = an
af:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 8) != 0 {
		goto ag
	}
	aB = G
ah:
	c7 = m.G1
	if c7 == 0 {
		goto ai
	}
	J = aB
	aC = ao
	aD = aA
aj:
	c8 = m.G1
	if c8 != 0 {
		goto ak
	}
	F = aC + E
al:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 9) != 0 {
		goto am
	}
	R = aD
an:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 10) != 0 {
		goto ao
	}
	ap = E
ap:
	df = m.G1
	if df == 0 {
		goto aq
	}
ar:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 11) != 0 {
		goto as
	}
	aq = J
at:
	dj = m.G1
	if dj == 0 {
		goto au
	}
	Z = aq
	aE = F
	aF = ap
	ar = R
	aG = y
	aH = H
	aI = I
g:
	dm = m.G1
	if dm == 0 {
		goto av
	}
	as = b
aw:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 12) != 0 {
		goto ax
	}
ay:
	dq = m.G1
	if dq == 0 {
		goto az
	}
	aJ = as
	aK = Z
	aL = ar
h:
	dr = m.G1
	if dr == 0 {
		goto aA
	}
b:
	ds = m.G1
	if ds == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 44
	br = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+24))
	by = *(*int32)(unsafe.Add(a, uint32(v)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(v)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+36))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b = bs
	K = bC
	aa = bt
	aM = bu
	S = bv
	r = bw
	s = bx
	L = by
	aN = bz
	t = bA
	u = bB
	goto l
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = q
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = p
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 44
	m.StepsLeft = c
	return 0
m:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	f = bJ
	goto n
o:
	bL = m.G0
	aO = bL - 16
	m.G0 = aO
	T = base.B2i32(K&1 == 0)
	U = aO
	goto p
q:
	bN = m.G1
	aP = 0
	if base.B2i32(bN == aP)|base.B2i32(f == aP) != 0 {
		goto aC
	}
	aQ = K
aD:
	e = aQ
	goto r
aC:
	m.StepsLeft = c - 1
	bO = Fn7407(m, K)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		g = b
		h = K
		i = T
		j = S
		k = r
		l = s
		n = L
		o = t
		p = u
		q = 0
		goto a
	}
	aQ = bO
	goto aD
s:
	m.StepsLeft = c - 1
	bR = Fn7627(m, aa)
	a = m.M
	c = m.StepsLeft
	aR = 1
	bS = m.G1
	if bS == aR {
		g = b
		h = e
		i = T
		j = S
		k = r
		l = s
		n = L
		o = t
		p = u
		q = aR
		goto a
	}
	ab = bR
	goto t
u:
	m.StepsLeft = c - 1
	bU = Fn7468(m, ab, 511)
	a = m.M
	c = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = b
		h = e
		i = ab
		j = S
		k = r
		l = s
		n = L
		o = t
		p = u
		q = 2
		goto a
	}
	N = bU
	goto v
w:
	O = S
	goto x
z:
	m.StepsLeft = c - 1
	bZ = Fn7407(m, N)
	a = m.M
	c = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		g = b
		h = e
		i = N
		j = O
		k = r
		l = s
		n = L
		o = t
		p = u
		q = 3
		goto a
	}
	aT = bZ
	goto A
B:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	V = base.B2i32(b2&1074288640 == 0)
	goto C
D:
	aU = b3
	goto E
F:
	at = 0
	b5 = m.G1
	if b5 == 2 {
		goto aE
	}
	A = b
aF:
	cc = m.G1
	if cc == 2 {
		goto aG
	}
	ac = at
aH:
	cj = m.G1
	if cj == 0 {
		goto aI
	}
	au = at
	aW = at
aJ:
	ck = m.G1
	if ck == 0 {
		goto aK
	}
aL:
	cl = m.G1
	aX = 0
	if base.B2i32(cl == aX)|base.B2i32(ac == aX) != 0 {
		goto aM
	}
d:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(ac == 1) != 0 {
		goto aN
	}
aO:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(ac == 2) != 0 {
		goto aP
	}
e:
	cB = m.G1
	if cB == 1 {
		g = b
		h = e
		i = V
		j = O
		k = r
		l = s
		n = d
		o = t
		p = u
		q = 4
		goto a
	}
	goto G
aE:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	A = cb
	goto aF
f:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = av
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + aZ
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = A
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + aZ
	goto e
aG:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ac = ci
	goto aH
aI:
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if aV&542720 == 0 {
		goto e
	}
	au = aV
	aW = base.B2i32(A == 0)
	goto aJ
aK:
	if aW != 0 {
		goto d
	}
	if A&3 != 0 {
		goto d
	}
	if au&16415 != 16389 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au & -16411
	goto aL
aM:
	m.StepsLeft = c - 1
	Fn5182(m, A)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		av = 0
		goto f
	}
	goto d
aN:
	m.StepsLeft = c - 1
	Fn9557(m, A)
	a = m.M
	c = m.StepsLeft
	aY = 1
	co = m.G1
	if co == aY {
		av = aY
		goto f
	}
	goto aO
aP:
	m.StepsLeft = c - 1
	Fn9558(m, A)
	a = m.M
	c = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		av = 2
		goto f
	}
	goto e
H:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	cD = base.B2i32(x&8192 == 0)
	if x&8192 == 0 {
		P = x
		Q = cD
		C = r
		D = s
		goto c
	}
	cE = base.B2i32(b == 0)
	if b == 0 {
		P = x
		Q = cE
		C = r
		D = s
		goto c
	}
	a0 = b & 3
	if a0 != 0 {
		P = x
		Q = a0
		C = r
		D = s
		goto c
	}
	cF = base.B2i32(x&1073745920 == 0)
	if x&1073745920 == 0 {
		P = x
		Q = cF
		C = r
		D = s
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ad = x
	W = cG
	aw = 1
	X = base.B2i32(uint32(x&532676608) < 12582912)
	goto I
J:
	if X != 0 {
		ay = ad
		ah = aw
		goto R
	}
	a1 = 127
	a2 = int32(uint32(ad)>>22) & a1
	ae = a2
	af = base.B2i32(a2 != a1)
	goto K
L:
	a3 = cI
	goto M
N:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(f == 5) != 0 {
		goto aQ
	}
	a4 = ae
aR:
	ag = a4
	goto O
aQ:
	m.StepsLeft = c - 1
	cK = Fn4561(m, b)
	a = m.M
	c = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		g = b
		h = e
		i = ae
		j = W
		k = af
		l = X
		n = d
		o = t
		p = u
		q = 5
		goto a
	}
	a4 = cK
	goto aR
P:
	a5 = 0
	if ag < a5 {
		ax = a5
		goto i
	}
	a6 = ag & 16777215
	cN = *(*int32)(unsafe.Add(a, _consts[40]))
	if cN <= a6 {
		ax = 0
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a6<<4)+uint32(_consts[41])))
	ax = cO
i:
	a7 = ax + 12
	cP = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = a7
	a9 = cP
	goto Q
S:
	m.StepsLeft = c - 1
	Fn9463(m, b, W, 0, ah)
	a = m.M
	c = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		g = b
		h = e
		i = ay
		j = W
		k = ah
		l = X
		n = d
		o = t
		p = u
		q = 6
		goto a
	}
	goto T
U:
	ba = *(*int32)(unsafe.Add(a, uint32(b+12)))
	B = ba
	Y = base.B2i32(e < 0-ba)
	goto V
W:
	if Y != 0 {
		Z = e
		aE = B
		aF = Y
		ar = C
		aG = D
		aH = t
		aI = u
		goto g
	}
	if B <= e {
		Z = e
		aE = B
		aF = Y
		ar = C
		aG = D
		aH = t
		aI = u
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)))
	bb = 127
	bc = int32(uint32(cU)>>22) & bb
	ai = e >> 31 & B
	aj = bc
	ak = base.B2i32(bc != bb)
	goto X
Y:
	bd = cV
	goto Z
aa:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 7) != 0 {
		goto aS
	}
	be = aj
aT:
	al = be
	goto ab
aS:
	m.StepsLeft = c - 1
	cX = Fn4561(m, b)
	a = m.M
	c = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		g = b
		h = e
		i = B
		j = ai
		k = aj
		l = ak
		n = d
		o = t
		p = u
		q = 7
		goto a
	}
	be = cX
	goto aT
ac:
	bf = e + ai
	bg = b + 16
	bh = 0
	if al < bh {
		az = bh
		goto j
	}
	bi = al & 16777215
	c0 = *(*int32)(unsafe.Add(a, _consts[40]))
	if c0 <= bi {
		az = 0
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bi<<4)+uint32(_consts[41])))
	az = c1
j:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am&8192 != 0 {
		bj = am & 3145728
		bk = *(*int32)(unsafe.Add(a, uint32(bg)))
		G = bk + bf
		E = bk
		an = am
		y = az
		H = bj
		I = base.B2i32(bj == 2097152)
		goto ad
	}
	aJ = b
	aK = bf + bg
	aL = am
	goto h
ae:
	if I != 0 {
		J = G
		aC = B
		aD = an
		goto aj
	}
	if H != 1048576 {
		aJ = b
		aK = G
		aL = an
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(d)
	c3 = base.B2i32(d&128 == 0)
	if d&128 == 0 {
		goto b
	}
	ao = B + E
	aA = c3
	goto af
ag:
	m.StepsLeft = c - 1
	c5 = Fn4605(m, G, ao, y)
	a = m.M
	c = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		g = b
		h = G
		i = ao
		j = E
		k = aA
		l = y
		n = d
		o = H
		p = I
		q = 8
		goto a
	}
	aB = c5
	goto ah
ai:
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(aB <= 0) {
		*(*int32)(unsafe.Add(a, uint32(b))) = bl&-3145729 | 2097152
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bl | 3145728
	goto b
ak:
	F = aC
	goto al
am:
	m.StepsLeft = c - 1
	da = Fn8916(m, y, E, J, F)
	a = m.M
	c = m.StepsLeft
	db = m.G1
	if db == 1 {
		g = b
		h = J
		i = F
		j = E
		k = aD
		l = y
		n = d
		o = H
		p = I
		q = 9
		goto a
	}
	R = da
	goto an
ao:
	m.StepsLeft = c - 1
	dd = Fn4605(m, R, F, y)
	a = m.M
	c = m.StepsLeft
	de = m.G1
	if de == 1 {
		g = b
		h = J
		i = F
		j = E
		k = R
		l = y
		n = d
		o = H
		p = I
		q = 10
		goto a
	}
	ap = dd
	goto ap
aq:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(d)
	goto ar
as:
	m.StepsLeft = c - 1
	dh = Fn4605(m, R, F, y)
	a = m.M
	c = m.StepsLeft
	di = m.G1
	if di == 1 {
		g = b
		h = J
		i = F
		j = ap
		k = R
		l = y
		n = d
		o = H
		p = I
		q = 11
		goto a
	}
	aq = dh
	goto at
au:
	if aq <= 0 {
		goto aU
	}
	if d&128 != 0 {
		goto aV
	}
	bm = 0
aW:
	if bm != 0 {
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dl & -3145729
	goto b
aU:
	dk = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dk | 3145728
	goto b
aV:
	bm = base.B2i32(aq == ap)
	goto aW
av:
	*(*int32)(unsafe.Add(a, uint32(U))) = Z
	dn = *(*int32)(unsafe.Add(a, _consts[27]))
	as = dn
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn5036(m, as, 25249772, U)
	a = m.M
	c = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		g = as
		h = Z
		i = aE
		j = aF
		k = ar
		l = aG
		n = d
		o = aH
		p = aI
		q = 12
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL & -3145729
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(d)
	goto b
aB:
	m.G0 = U + 16
	m.StepsLeft = c
	return aa
}
func Fn9676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, dO, dP, dQ, dR, dS, I, dT, dU, dV, dW, dX, dY, ag, r, s int32
	var b9, ca, n, dZ, d0, d1, d2, d3, d4, d5, c, d6, d7, cb, ah, o int32
	var d8, cc, t, at, d9, cd, ce, cf, ea, J, ai, eb, cg, a5, ec, ed int32
	var ee, ef, eg, au, eh, ei, ej, ek, av, a6, a7, a8, el, em, en, eo int32
	var ep, eq, er, es, ch, ci, cj, et, eu, ck, ev, ew, ex, ey, ez, eA int32
	var eB, aw, eC, eD, eE, cl, eF, a9, eG, cm, cn, eH, K, eI, C, eJ int32
	var eK, eL, eM, co, eN, eO, ba, eP, cp, eQ, bb, eR, eS, cq, L, eT int32
	var eU, cr, eV, eW, cs, ct, bc, eX, eY, bd, be, N, eZ, e0, e1, e2 int32
	var e3, e4, cu, e5, e6, ax, bf, e7, e8, e9, fa, fb, fc, fd, fe, cv int32
	var ff, fg, cw, fh, fi, fj, fk, fl, fm, fn, cx, fo, fp, fq, cy, cz int32
	var fr, ay, fs, bg, ft, fu, fv, fw, fx, az, fy, fz, fA, fB, u, j int32
	var cA, cB, fC, fD, fE, fF, fG, fH, fI, bh, fJ, cC, O, D, fK, fL int32
	var bi, bj, P, fM, cD, cE, bk, cF, fN, bl, fO, bm, bn, fP, fQ, aA int32
	var aB, bo, aC, fR, cG, fS, fT, cH, Q, R, E, S, fU, cI, cJ, cK int32
	var cL, fV, fW, bp, fX, cM, fY, fZ, cN, cO, cP, cQ, cR, f0, f1, f2 int32
	var f3, f4, f5, aD, f6, f7, f8, cS, f9, bq, ga, T, aj, U, ak, gb int32
	var gc, aE, gd, cT, ge, gf, br, gg, aF, bs, bt, bu, gh, cU, gi, gj int32
	var gk, gl, gm, bv, gn, gp, gq, aG, bw, bx, gr, gs, gt, gu, gv, gw int32
	var gx, by, gy, cV, gz, gA, bz, gB, cW, gC, gD, cX, cY, gE, gF, gG int32
	var gH, gI, gJ, bA, gK, gL, gM, gN, gO, cZ, bB, v, w, gP, c0, p int32
	var aH, gQ, aI, gR, c1, gS, y, gT, gU, bC, gV, gW, gX, gY, gZ, aJ int32
	var g0, g1, g2, g3, aK, bD, bE, bF, g4, g5, g6, g7, g8, g9, ha, hb int32
	var c2, c3, c4, hc, hd, c5, he, hf, hg, hh, hi, hj, hk, aL, hl, hm int32
	var hn, c6, ho, bG, hp, c7, c8, hq, V, hr, F, hs, ht, hu, hv, c9 int32
	var hw, hx, bH, hy, da, hz, bI, hA, hB, db, W, hC, hD, dc, hE, hF int32
	var dd, de, bJ, hG, hH, bK, bL, X, hI, hJ, hK, hL, hM, hN, df, hO int32
	var hP, aM, bM, hQ, hR, hS, hT, hU, hV, hW, hX, dg, hY, hZ, dh, h0 int32
	var h1, h2, h3, h4, h5, h6, di, h7, h8, h9, dj, ia, aN, ib, bN, ic int32
	var id, ie, ig, ih, aO, ii, ij, ik, il, x, k, dk, dl, im, in, io int32
	var ip, iq, ir, is, bO, it, dm, Y, G, iu, iv, bP, bQ, Z, iw, dn int32
	var do, bR, dp, ix, bS, iy, bT, bU, iz, iA, aP, aQ, bV, aR, iB, dq int32
	var iC, iD, dr, aa, ab, H, ac, iE, ds, dt, du, dv, iF, iG, bW, iH int32
	var dw, iI, iJ, dx, dy, dz, dA, dB, iK, iL, iM, iN, iO, iP, aS, iQ int32
	var iR, iS, dC, iT, bX, iU, ad, bY, al, iV, dD, iW, iX, bZ, iY, iZ int32
	var aT, i0, i1, i2, b0, i3, z, am, l, i4, i5, i6, an, i7, ae, A int32
	var i8, i9, ja, ao, jb, jc, jd, aU, aV, je, jf, jg, aW, jh, dE, ji int32
	var jj, jk, b1, ap, b2, aq, jl, jm, jn, b3, jo, aX, b4, b5, jp, jq int32
	var jr, dF, dG, B, dH, aY, aZ, js, ar, a0, jt, ju, jv, a1, jw, dI int32
	var dJ, jx, jy, b6, a2, b7, a3, jz, jA, jB, dK, dL, a4, b8, dM, dN int32
	var jC, jD, q, jE, d, e, f, g, h, i, jF, jG, jH, jI, jJ, jK int32
	var af, jL, jM, jN int32
	as = 0
	dO = m.G1
	if dO == 2 {
		goto x
	}
	ag = l0
	r = l1
	s = l2
	b9 = as
	ca = as
	n = as
y:
	dZ = m.G1
	if dZ == 2 {
		goto z
	}
	c = as
A:
	d6 = m.G1
	if d6 == 0 {
		goto B
	}
	ah = b9
	o = ca
C:
	d8 = m.G1
	if d8 == 0 {
		goto D
	}
	t = ag
	at = ah
E:
	d9 = m.G1
	if d9 == 0 {
		goto F
	}
	J = r
	ai = at
G:
	eb = m.G1
	cg = 0
	if base.B2i32(eb == cg)|base.B2i32(c == cg) != 0 {
		goto H
	}
	a9 = t
I:
	eG = m.G1
	if eG == 0 {
		goto J
	}
	be = a9
	N = s
K:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(c == 1) != 0 {
		goto L
	}
	ay = be
M:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(c == 2) != 0 {
		goto N
	}
	bq = J
O:
	ga = m.G1
	if ga == 0 {
		q = bq
		goto b
	}
	T = ay
	aj = bq
	U = N
	ak = ai
e:
	gb = m.G1
	if gb == 0 {
		goto P
	}
	aE = aj
Q:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(c == 3) != 0 {
		goto R
	}
	br = aE
S:
	gg = m.G1
	if gg == 0 {
		q = br
		goto b
	}
	aF = T
	bs = br
	bt = U
	bu = ak
T:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(c == 4) != 0 {
		goto U
	}
V:
	gO = m.G1
	if gO == 0 {
		goto W
	}
	cZ = aF
	bB = bs
	v = bt
	w = bu
X:
	gP = m.G1
	if gP == 0 {
		goto Y
	}
	p = cZ
	aH = bB
Z:
	gQ = m.G1
	if gQ == 0 {
		goto aa
	}
	aI = aH
ab:
	gR = m.G1
	if gR == 0 {
		goto ac
	}
	y = aI
ad:
	gT = m.G1
	if gT == 0 {
		goto ae
	}
af:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(c == 5) != 0 {
		goto ag
	}
	bG = p
ah:
	hp = m.G1
	if hp == 0 {
		goto ai
	}
	bL = bG
	X = v
aj:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(c == 6) != 0 {
		goto ak
	}
	aN = bL
al:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(c == 7) != 0 {
		goto am
	}
	bX = y
an:
	iU = m.G1
	if iU == 0 {
		q = bX
		goto b
	}
	ad = aN
	bY = bX
	al = X
ao:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(c == 8) != 0 {
		goto ap
	}
	bZ = bY
aq:
	iY = m.G1
	if iY == 0 {
		goto ar
	}
	aT = bZ
as:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(c == 9) != 0 {
		goto at
	}
	b0 = aT
au:
	i3 = m.G1
	if i3 == 0 {
		q = b0
		goto b
	}
	z = ad
	am = b0
	l = al
f:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(c == 10) != 0 {
		goto av
	}
	an = am
aw:
	i7 = m.G1
	if i7 == 0 {
		goto ax
	}
	ae = w
	A = n
ay:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(c == 11) != 0 {
		goto az
	}
	ao = an
aA:
	jb = m.G1
	if jb == 0 {
		goto aB
	}
	aU = z
	aV = ao
aC:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(c == 12) != 0 {
		goto aD
	}
	aW = aU
aE:
	jh = m.G1
	if jh == 0 {
		goto aF
	}
	ap = aW
	b2 = aV
	aq = ae
aG:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(c == 13) != 0 {
		goto aH
	}
	b3 = b2
aI:
	jo = m.G1
	if jo == 0 {
		dL = ap
		a4 = b3
		b8 = l
		dM = aq
		dN = A
		goto aJ
	}
	aX = ap
	b4 = b3
	b5 = aq
aK:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(c == 14) != 0 {
		goto aL
	}
	dF = aX
aM:
	dG = b4
	B = l
	dH = b5
	aY = A
	aZ = dF
aN:
	js = m.G1
	if js == 0 {
		goto aO
	}
	ar = dG
	a0 = dH
aP:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(c == 15) != 0 {
		goto aQ
	}
	a1 = aZ
aR:
	jw = m.G1
	if jw == 0 {
		goto aS
	}
	a2 = a1
	b7 = ar
	a3 = a0
aT:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(c == 16) != 0 {
		goto aU
	}
	dK = b7
aV:
	dL = a2
	a4 = dK
	b8 = B
	dM = a3
	dN = aY
aJ:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(c == 17) != 0 {
		goto aW
	}
aX:
	q = a4
b:
	jE = m.G1
	if jE == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 24
	dS = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(I)))
	dU = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(I)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(I)+20))
	dY = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ag = dT
	r = dY
	s = dU
	b9 = dV
	ca = dW
	n = dX
	goto y
a:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = i
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 4
	jK = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(af))) = d
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = h
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 24
	m.StepsLeft = b
	return 0
z:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	c = d5
	goto A
B:
	d7 = m.G0
	cb = d7 - 16
	m.G0 = cb
	ah = ag - 1
	o = cb
	goto C
D:
	switch ah {
	case 0:
		cZ = ag
		bB = r
		v = s
		w = ah
		goto X
	case 1:
	default:
		aF = ag
		bs = r
		bt = s
		bu = ah
		goto T
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	t = cc
	at = base.B2i32(cc == 0)
	goto E
F:
	if at != 0 {
		T = t
		aj = r
		U = s
		ak = at
		goto e
	}
	cd = t & 3
	if cd != 0 {
		T = t
		aj = r
		U = s
		ak = cd
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	cf = base.B2i32(ce&31 != 6)
	if ce&31 != 6 {
		T = t
		aj = r
		U = s
		ak = cf
		goto e
	}
	ea = *(*int32)(unsafe.Add(a, uint32(r+4)))
	J = ea
	ai = cf
	goto G
H:
	a5 = 0
	ec = m.G1
	if ec == 2 {
		goto aZ
	}
	av = t
	a6 = s
	a7 = a5
	a8 = a5
a0:
	el = m.G1
	em = m.G1
	if em == 2 {
		goto a1
	}
	ch = a5
a2:
	if base.B2i32(el == 0)|base.B2i32(ch == 0) != 0 {
		goto a3
	}
	ck = av
a4:
	ev = m.G1
	if ev == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eF = m.G1
	if eF == 1 {
		d = t
		e = J
		f = s
		g = ai
		h = n
		i = 0
		goto a
	}
	a9 = cl
	goto I
aZ:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 16
	eg = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(au)))
	ei = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = eh
	a6 = ei
	a7 = ej
	a8 = ek
	goto a0
a6:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = cj
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = a8
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	cl = 0
	goto k
a1:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	ch = es
	goto a2
a3:
	ci = 1
	cj = 0
	m.StepsLeft = b - 1
	et = Fn8741(m, av, a6, a7, a8, ci, cj)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == ci {
		goto a6
	}
	ck = et
	goto a4
a5:
	cl = ck
	goto k
J:
	cm = 0
	cn = base.B2i32(cm <= a9)
	if cn == cm {
		goto a7
	}
	eH = m.G0
	K = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(eH-16)+12)) = K
	eI = *(*int32)(unsafe.Add(a, uint32(K+8)))
	C = eI
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if eJ != 0 {
		goto a9
	}
ba:
	eL = *(*int32)(unsafe.Add(a, uint32(C+16)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	if eM&2147418113 == 1717960705 {
		goto bb
	}
	co = C + 28
	eN = *(*int32)(unsafe.Add(a, uint32(K)))
	eO = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if uint32(co) < uint32(eN+eO<<2) {
		C = co
		goto a8
	}
g:
	cs = K + 68
bc:
	ct = 2
	bc = *(*int32)(unsafe.Add(a, uint32(cs)))
	if bc == 0 {
		bd = ct
		goto l
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if eX&126976 != 8192 {
		bd = ct
		goto l
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	bd = eY
l:
	be = cn
	N = bd
	goto K
a7:
	q = 2
	goto b
m:
	cs = L - 8
	goto bc
h:
	eT = *(*int32)(unsafe.Add(a, uint32(K - -64)))
	if eT == L {
		goto g
	}
	eU = *(*int32)(unsafe.Add(a, uint32(L)))
	cr = 5
	if eU&cr != cr {
		goto m
	}
	eV = *(*int32)(unsafe.Add(a, uint32(L+4)))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+1)))
	if eW&1 == 0 {
		goto m
	}
	goto g
bb:
	eS = *(*int32)(unsafe.Add(a, uint32(C+8)))
	cq = *(*int32)(unsafe.Add(a, uint32(eS+4)))
	if cq == 0 {
		goto g
	}
	L = cq
	goto h
bd:
	ba = *(*int32)(unsafe.Add(a, uint32(C+16)))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if eP&2 != 0 {
		L = ba
		goto h
	}
	cp = ba
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(cp-4)))
	bb = eQ & -4
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if eR&2 == 0 {
		cp = bb
		goto be
	}
	L = bb
	goto h
a9:
	eK = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if eK != 0 {
		goto bd
	}
	goto ba
L:
	e0 = m.G1
	if e0 == 2 {
		goto bf
	}
	ax = N
	bf = J
bg:
	e7 = m.G1
	e8 = m.G1
	if e8 == 2 {
		goto bh
	}
	cv = 0
bi:
	if base.B2i32(e7 == 0)|base.B2i32(cv == 0) != 0 {
		goto bj
	}
	cw = ax
bk:
	fh = m.G1
	if fh == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cz = 1
	fr = m.G1
	if fr == cz {
		d = be
		e = J
		f = N
		g = ai
		h = n
		i = cz
		goto a
	}
	ay = cy
	goto M
bf:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 8
	e4 = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(cu)))
	e6 = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	ax = e5
	bf = e6
	goto bg
bm:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = ax
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = bf
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 8
	cy = 0
	goto n
bh:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	cv = fe
	goto bi
bj:
	m.StepsLeft = b - 1
	ff = Fn8722(m, ax, bf)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		goto bm
	}
	cw = ff
	goto bk
bl:
	cy = cw
	goto n
N:
	bg = 0
	ft = m.G1
	if ft == 2 {
		goto bn
	}
	u = ay
	j = N
	cA = bg
	cB = bg
bo:
	fC = m.G1
	if fC == 2 {
		goto bp
	}
	bh = bg
bq:
	fJ = m.G1
	if fJ == 0 {
		goto br
	}
	O = cA
	D = cB
bs:
	fK = m.G1
	if fK == 0 {
		goto bt
	}
	aA = u
	aB = j
	bo = O
	aC = D
bu:
	fR = m.G1
	cG = 0
	if base.B2i32(fR == cG)|base.B2i32(bh == cG) != 0 {
		goto bv
	}
	cH = bo
bw:
	Q = aA
	R = aB
	E = cH
	S = aC
c:
	fU = m.G1
	if fU == 0 {
		goto bx
	}
	cI = Q
	cJ = R
	cK = E
	cL = S
by:
	fV = m.G1
	if fV == 0 {
		goto bz
	}
	bp = cI
bA:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(bh == 1) != 0 {
		goto bB
	}
bC:
	fZ = m.G1
	if fZ == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f9 = m.G1
	if f9 == 1 {
		d = ay
		e = J
		f = N
		g = ai
		h = n
		i = 2
		goto a
	}
	bq = cS
	goto O
bn:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 16
	fx = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(az)))
	fz = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(az)+4))
	u = fy
	j = fB
	cA = fz
	cB = fA
	goto bo
p:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = cR
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = cN
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = cQ
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 16
	cS = 0
	goto o
bp:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	bh = fI
	goto bq
br:
	cC = 2
	O = cC
	D = base.B2i32(j == cC)
	goto bs
bt:
	if D != 0 {
		Q = u
		R = j
		E = O
		S = D
		goto c
	}
	fL = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if fL == 0 {
		cI = u
		cJ = j
		cK = O
		cL = D
		goto by
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if bi <= u {
		Q = u
		R = j
		E = O
		S = D
		goto c
	}
	if u < 0 {
		goto bE
	}
	P = u
bF:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if fM&32 == 0 {
		goto bG
	}
	cF = 2
	fN = *(*int32)(unsafe.Add(a, uint32(j+44)))
	bl = *(*int32)(unsafe.Add(a, uint32(fN+P<<(uint(cF)%32))))
	if bl == -1 {
		Q = P
		R = j
		E = cF
		S = bl
		goto c
	}
	fO = *(*int32)(unsafe.Add(a, uint32(j+48)))
	bm = bl
	bn = fO
bH:
	fP = *(*int32)(unsafe.Add(a, uint32(j+12)))
	fQ = *(*int32)(unsafe.Add(a, uint32(bn+P<<2)))
	aA = fQ - bm
	aB = fP
	bo = bn
	aC = bm
	goto bu
bE:
	bj = u + bi
	if bj <= 0 {
		Q = bj
		R = j
		E = O
		S = D
		goto c
	}
	P = bj
	goto bF
bG:
	cD = 2
	cE = j + 36
	bk = *(*int32)(unsafe.Add(a, uint32(cE+P<<(uint(cD)%32))))
	if bk == -1 {
		Q = P
		R = j
		E = cD
		S = bk
		goto c
	}
	bm = bk
	bn = cE + bi<<2
	goto bH
bv:
	m.StepsLeft = b - 1
	fS = Fn9590(m, aB, aC, aA)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		cN = aA
		cO = aB
		cP = bo
		cQ = aC
		cR = 0
		goto p
	}
	cH = fS
	goto bw
bx:
	cS = E
	goto o
bz:
	fW = *(*int32)(unsafe.Add(a, _consts[66]))
	bp = fW
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn5036(m, bp, 25299985, 0)
	a = m.M
	b = m.StepsLeft
	cM = 1
	fY = m.G1
	if fY == cM {
		cN = bp
		cO = cJ
		cP = cK
		cQ = cL
		cR = cM
		goto p
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	gc = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	aE = gc
	goto Q
R:
	cT = 1
	m.StepsLeft = b - 1
	ge = Fn9596(m, U, T, aE, cT)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == cT {
		d = T
		e = aE
		f = U
		g = ak
		h = n
		i = 3
		goto a
	}
	br = ge
	goto S
U:
	cU = 2
	gi = m.G1
	if gi == cU {
		goto bI
	}
	aG = aF
	bw = 1
	bx = cU
bJ:
	gr = m.G1
	if gr == 2 {
		goto bK
	}
	by = 0
bL:
	gy = m.G1
	cV = 0
	if base.B2i32(gy == cV)|base.B2i32(by == cV) != 0 {
		goto bM
	}
	bz = aG
bN:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(by == 1) != 0 {
		goto bO
	}
bP:
	gD = m.G1
	if gD == 0 {
		goto bQ
	}
bR:
	gN = m.G1
	if gN == 1 {
		d = aF
		e = bs
		f = bt
		g = bu
		h = n
		i = 4
		goto a
	}
	goto V
bI:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 12
	gm = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(bv)))
	gp = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	aG = gn
	bw = gp
	bx = gq
	goto bJ
q:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = cY
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = cX
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = bx
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 12
	goto bR
bK:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	by = gx
	goto bL
bM:
	m.StepsLeft = b - 1
	gz = Fn10800(m, aG, bw, bx)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		cX = aG
		cY = 0
		goto q
	}
	bz = gz
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn5210(m, bz)
	a = m.M
	b = m.StepsLeft
	cW = 1
	gC = m.G1
	if gC == cW {
		cX = bz
		cY = cW
		goto q
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	c0 = *(*int32)(unsafe.Add(a, uint32(bB)))
	p = c0
	aH = base.B2i32(c0&1 == 0)
	goto Z
aa:
	if aH == 0 {
		dG = aH
		B = v
		dH = w
		aY = n
		aZ = p >> 1
		goto aN
	}
	aI = base.B2i32(p == 0)
	goto ab
ac:
	if aI != 0 {
		z = p
		am = aI
		l = v
		goto f
	}
	c1 = p & 2
	if c1 != 0 {
		z = p
		am = c1
		l = v
		goto f
	}
	gS = *(*int32)(unsafe.Add(a, uint32(p)))
	y = gS&31 - 5
	goto ad
ae:
	switch y {
	case 0:
		ad = p
		bY = y
		al = v
		goto ao
	case 1:
	default:
		z = p
		am = y
		l = v
		goto f
	}
	goto af
ag:
	bC = 0
	gV = m.G1
	if gV == 2 {
		goto bS
	}
	aK = p
	bD = v
	bE = bC
	bF = bC
bT:
	g4 = m.G1
	g5 = m.G1
	if g5 == 2 {
		goto bU
	}
	c2 = bC
bV:
	if base.B2i32(g4 == 0)|base.B2i32(c2 == 0) != 0 {
		goto bW
	}
	c5 = aK
bX:
	he = m.G1
	if he == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ho = m.G1
	if ho == 1 {
		d = p
		e = y
		f = v
		g = w
		h = n
		i = 5
		goto a
	}
	bG = c6
	goto ah
bS:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 16
	gZ = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = g0
	bD = g1
	bE = g2
	bF = g3
	goto bT
bZ:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = c4
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bF
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 16
	c6 = 0
	goto r
bU:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	c2 = hb
	goto bV
bW:
	c3 = 1
	c4 = 0
	m.StepsLeft = b - 1
	hc = Fn8741(m, aK, bD, bE, bF, c3, c4)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == c3 {
		goto bZ
	}
	c5 = hc
	goto bX
bY:
	c6 = c5
	goto r
ai:
	c7 = 0
	c8 = base.B2i32(c7 <= bG)
	if c8 == c7 {
		goto b0
	}
	hq = m.G0
	V = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(hq-16)+12)) = V
	hr = *(*int32)(unsafe.Add(a, uint32(V+8)))
	F = hr
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = *(*int32)(unsafe.Add(a, uint32(F)))
	if hs != 0 {
		goto b2
	}
b3:
	hu = *(*int32)(unsafe.Add(a, uint32(F+16)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	if hv&2147418113 == 1717960705 {
		goto b4
	}
	c9 = F + 28
	hw = *(*int32)(unsafe.Add(a, uint32(V)))
	hx = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if uint32(c9) < uint32(hw+hx<<2) {
		F = c9
		goto b1
	}
i:
	dd = V + 68
b5:
	de = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(dd)))
	if bJ == 0 {
		bK = de
		goto s
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if hG&126976 != 8192 {
		bK = de
		goto s
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	bK = hH
s:
	bL = c8
	X = bK
	goto aj
b0:
	q = 2
	goto b
t:
	dd = W - 8
	goto b5
j:
	hC = *(*int32)(unsafe.Add(a, uint32(V - -64)))
	if hC == W {
		goto i
	}
	hD = *(*int32)(unsafe.Add(a, uint32(W)))
	dc = 5
	if hD&dc != dc {
		goto t
	}
	hE = *(*int32)(unsafe.Add(a, uint32(W+4)))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+1)))
	if hF&1 == 0 {
		goto t
	}
	goto i
b4:
	hB = *(*int32)(unsafe.Add(a, uint32(F+8)))
	db = *(*int32)(unsafe.Add(a, uint32(hB+4)))
	if db == 0 {
		goto i
	}
	W = db
	goto j
b6:
	bH = *(*int32)(unsafe.Add(a, uint32(F+16)))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if hy&2 != 0 {
		W = bH
		goto j
	}
	da = bH
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = *(*int32)(unsafe.Add(a, uint32(da-4)))
	bI = hz & -4
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if hA&2 == 0 {
		da = bI
		goto b7
	}
	W = bI
	goto j
b2:
	ht = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if ht != 0 {
		goto b6
	}
	goto b3
ak:
	hJ = m.G1
	if hJ == 2 {
		goto b8
	}
	aM = X
	bM = 1
b9:
	hQ = m.G1
	hR = m.G1
	if hR == 2 {
		goto ca
	}
	dg = 0
cb:
	if base.B2i32(hQ == 0)|base.B2i32(dg == 0) != 0 {
		goto cc
	}
	dh = aM
cd:
	h0 = m.G1
	if h0 == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ia = m.G1
	if ia == 1 {
		d = bL
		e = y
		f = X
		g = w
		h = n
		i = 6
		goto a
	}
	aN = dj
	goto al
b8:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 8
	hN = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = *(*int32)(unsafe.Add(a, uint32(df)))
	hP = *(*int32)(unsafe.Add(a, uint32(df)+4))
	aM = hO
	bM = hP
	goto b9
cf:
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = 0
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 4
	h6 = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(di))) = aM
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = bM
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 8
	dj = 0
	goto u
ca:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	dg = hX
	goto cb
cc:
	m.StepsLeft = b - 1
	hY = Fn8722(m, aM, bM)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		goto cf
	}
	dh = hY
	goto cd
ce:
	dj = dh
	goto u
am:
	bN = 0
	ic = m.G1
	if ic == 2 {
		goto cg
	}
	x = aN
	k = X
	dk = bN
	dl = bN
ch:
	im = m.G1
	if im == 2 {
		goto ci
	}
	bO = bN
cj:
	it = m.G1
	if it == 0 {
		goto ck
	}
	Y = dk
	G = dl
cl:
	iu = m.G1
	if iu == 0 {
		goto cm
	}
	aP = x
	aQ = k
	bV = Y
	aR = G
cn:
	iB = m.G1
	dq = 0
	if base.B2i32(iB == dq)|base.B2i32(bO == dq) != 0 {
		goto co
	}
	dr = bV
cp:
	aa = aP
	ab = aQ
	H = dr
	ac = aR
d:
	iE = m.G1
	if iE == 0 {
		goto cq
	}
	ds = aa
	dt = ab
	du = H
	dv = ac
cr:
	iF = m.G1
	if iF == 0 {
		goto cs
	}
	bW = ds
ct:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(bO == 1) != 0 {
		goto cu
	}
cv:
	iJ = m.G1
	if iJ == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iT = m.G1
	if iT == 1 {
		d = aN
		e = y
		f = X
		g = w
		h = n
		i = 7
		goto a
	}
	bX = dC
	goto an
cg:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 16
	ih = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(aO)))
	ij = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	il = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	x = ii
	k = il
	dk = ij
	dl = ik
	goto ch
w:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = dB
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = dx
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = dA
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 16
	dC = 0
	goto v
ci:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 4
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	bO = is
	goto cj
ck:
	dm = 2
	Y = dm
	G = base.B2i32(k == dm)
	goto cl
cm:
	if G != 0 {
		aa = x
		ab = k
		H = Y
		ac = G
		goto d
	}
	iv = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if iv == 0 {
		ds = x
		dt = k
		du = Y
		dv = G
		goto cr
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k+28)))
	if bP <= x {
		aa = x
		ab = k
		H = Y
		ac = G
		goto d
	}
	if x < 0 {
		goto cx
	}
	Z = x
cy:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if iw&32 == 0 {
		goto cz
	}
	dp = 2
	ix = *(*int32)(unsafe.Add(a, uint32(k+44)))
	bS = *(*int32)(unsafe.Add(a, uint32(ix+Z<<(uint(dp)%32))))
	if bS == -1 {
		aa = Z
		ab = k
		H = dp
		ac = bS
		goto d
	}
	iy = *(*int32)(unsafe.Add(a, uint32(k+48)))
	bT = bS
	bU = iy
cA:
	iz = *(*int32)(unsafe.Add(a, uint32(k+12)))
	iA = *(*int32)(unsafe.Add(a, uint32(bU+Z<<2)))
	aP = iA - bT
	aQ = iz
	bV = bU
	aR = bT
	goto cn
cx:
	bQ = x + bP
	if bQ <= 0 {
		aa = bQ
		ab = k
		H = Y
		ac = G
		goto d
	}
	Z = bQ
	goto cy
cz:
	dn = 2
	do = k + 36
	bR = *(*int32)(unsafe.Add(a, uint32(do+Z<<(uint(dn)%32))))
	if bR == -1 {
		aa = Z
		ab = k
		H = dn
		ac = bR
		goto d
	}
	bT = bR
	bU = do + bP<<2
	goto cA
co:
	m.StepsLeft = b - 1
	iC = Fn9590(m, aQ, aR, aP)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		dx = aP
		dy = aQ
		dz = bV
		dA = aR
		dB = 0
		goto w
	}
	dr = iC
	goto cp
cq:
	dC = H
	goto v
cs:
	iG = *(*int32)(unsafe.Add(a, _consts[66]))
	bW = iG
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn5036(m, bW, 25299985, 0)
	a = m.M
	b = m.StepsLeft
	dw = 1
	iI = m.G1
	if iI == dw {
		dx = bW
		dy = dt
		dz = du
		dA = dv
		dB = dw
		goto w
	}
	goto cv
cw:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dD = 0
	m.StepsLeft = b - 1
	iW = Fn9637(m, al, ad, dD, dD)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		d = ad
		e = bY
		f = al
		g = w
		h = n
		i = 8
		goto a
	}
	bZ = iW
	goto aq
ar:
	if bZ != -1 {
		iZ = *(*int32)(unsafe.Add(a, _consts[5]))
		aT = iZ
		goto as
	}
	q = 2
	goto b
at:
	m.StepsLeft = b - 1
	i1 = Fn9510(m, aT, ad)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		d = ad
		e = aT
		f = al
		g = w
		h = n
		i = 9
		goto a
	}
	b0 = i1
	goto au
av:
	m.StepsLeft = b - 1
	i5 = Fn9563(m, l, 0)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		d = z
		e = am
		f = l
		g = w
		h = n
		i = 10
		goto a
	}
	an = i5
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = an
	ae = o + 8
	A = o + 4
	goto ay
az:
	m.StepsLeft = b - 1
	i9 = Fn8556(m, z, ae, A, an, 0)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		d = z
		e = an
		f = l
		g = ae
		h = A
		i = 11
		goto a
	}
	ao = i9
	goto aA
aB:
	switch ao {
	case 0:
		aX = z
		b4 = ao
		b5 = ae
		goto aK
	default:
	case 2:
		q = ao
		goto b
	}
	jc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = jd
	aU = o + 12
	aV = jc
	goto aC
aD:
	m.StepsLeft = b - 1
	jf = Fn9592(m, l, aV, aU)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		d = aU
		e = aV
		f = l
		g = ae
		h = A
		i = 12
		goto a
	}
	aW = jf
	goto aE
aF:
	if aW == 0 {
		goto cB
	}
	dE = l + 16
	ji = *(*int32)(unsafe.Add(a, uint32(o)+12))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if jj&32 != 0 {
		goto cC
	}
	b1 = dE
cD:
	ap = aW - b1
	b2 = b1
	aq = ji
	goto aG
cB:
	q = 2
	goto b
cC:
	jk = *(*int32)(unsafe.Add(a, uint32(dE)))
	b1 = jk
	goto cD
aH:
	m.StepsLeft = b - 1
	jm = Fn9591(m, l, ap, aq)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		d = ap
		e = b2
		f = l
		g = aq
		h = A
		i = 13
		goto a
	}
	b3 = jm
	goto aI
aL:
	m.StepsLeft = b - 1
	jq = Fn7407(m, aX)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		d = aX
		e = b4
		f = l
		g = b5
		h = A
		i = 14
		goto a
	}
	dF = jq
	goto aM
aO:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1
	ar = 2
	a0 = o + 12
	goto aP
aQ:
	m.StepsLeft = b - 1
	ju = Fn9592(m, B, aZ, a0)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		d = aZ
		e = ar
		f = B
		g = a0
		h = aY
		i = 15
		goto a
	}
	a1 = ju
	goto aR
aS:
	if a1 == 0 {
		q = ar
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if dI == 0 {
		q = ar
		goto b
	}
	dJ = B + 16
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if jx&32 != 0 {
		goto cE
	}
	b6 = dJ
cF:
	a2 = a1 - b6
	b7 = b6
	a3 = dI
	goto aT
cE:
	jy = *(*int32)(unsafe.Add(a, uint32(dJ)))
	b6 = jy
	goto cF
aU:
	m.StepsLeft = b - 1
	jA = Fn9591(m, B, a2, a3)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		d = a2
		e = b7
		f = B
		g = a3
		h = aY
		i = 16
		goto a
	}
	dK = jA
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn9571(m, a4, b8)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		d = dL
		e = a4
		f = b8
		g = dM
		h = dN
		i = 17
		goto a
	}
	goto aX
aY:
	m.G0 = o + 16
	m.StepsLeft = b
	return q
}
func Fn9819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cU, cV, cW, cX, cY, e, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, o, aM, d, bI, W, aq, bJ, O, H, I, J, K int32
	var L, dc, dd, de, df, dg, dh, di, i, dj, dk, bK, dl, p, c, dm int32
	var dn, X, do, bL, dp, dq, aN, dr, Y, ar, ds, bM, dt, bN, bO, du int32
	var aO, aP, P, dv, Q, dw, dx, dy, dz, dA, Z, dB, dC, dD, dE, dF int32
	var aQ, aR, aa, bP, bQ, dG, dH, dI, dJ, dK, dL, dM, aS, dN, dO, aT int32
	var bR, dP, aU, bS, as, dQ, dR, at, dS, bT, bU, dT, dU, aV, dV, dW int32
	var dX, dY, aW, dZ, d0, bV, d1, bW, d2, bX, bY, bZ, d3, d4, d5, d6 int32
	var d7, d8, ab, d9, ea, eb, b0, b1, ec, ac, ed, b2, au, f, aX, ee int32
	var b3, b4, b5, j, b6, R, N, aY, E, b7, av, aZ, a0, ef, b8, b9 int32
	var a1, aw, ad, a2, eg, eh, ei, F, ej, ca, cb, ek, cc, ax, ay, G int32
	var k, l, el, em, en, n, eo, ae, ep, eq, a3, cd, az, a4, er, a5 int32
	var ce, cf, aA, a6, a7, es, et, eu, S, aB, a8, ev, cg, ch, aC, ci int32
	var T, af, U, ag, ew, ex, ah, ai, ey, ez, eA, a9, eB, eC, ba, aj int32
	var aD, ak, aE, V, al, aF, am, an, ao, eD, eE, aG, eF, eG, eH, ap int32
	var eI, cj, eJ, eK, bb, bc, bd, aH, be, bf, aI, eL, ck, cl, bg, cm int32
	var cn, co, cp, cq, bh, bi, bj, bk, bl, bm, bn, aJ, bo, bp, bq, eM int32
	var br, cr, aK, bs, eN, cs, ct, eO, cu, cv, cw, cx, cy, cz, bt, cA int32
	var cB, cC, cD, cE, cF, eP, cG, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, eQ, eR, aL, eS, eT, eU, bH, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, eV, eW, eX, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, eY, eZ, e0, e1, e2, e3, g int32
	var e4, e5, e6 int32
	h = 0
	cU = m.G1
	if cU == 2 {
		goto f
	}
	o = l0
	aM = l1
	d = l2
	bI = h
	W = h
	aq = h
	bJ = h
	O = h
	H = h
	I = h
	J = h
	K = h
	L = h
g:
	dc = m.G1
	if dc == 2 {
		goto h
	}
	i = h
i:
	dj = m.G1
	if dj == 0 {
		goto j
	}
	p = bI
	c = bJ
k:
	dm = m.G1
	if dm == 0 {
		goto l
	}
	X = aM
m:
	do = m.G1
	bL = 0
	if base.B2i32(do == bL)|base.B2i32(i == bL) != 0 {
		goto n
	}
	aN = aq
o:
	dr = m.G1
	if dr == 0 {
		cw = o
		cx = X
		cy = p
		cz = W
		bt = aN
		cA = O
		cB = H
		cC = I
		cD = J
		cE = K
		cF = L
		goto p
	}
	Y = X
	ar = aN
q:
	ds = m.G1
	if ds == 0 {
		goto r
	}
	aP = o
	P = W
s:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	ac = aP
u:
	ed = m.G1
	if ed == 0 {
		goto v
	}
	au = p
	f = ar
	aX = O
w:
	ee = m.G1
	if ee == 0 {
		goto x
	}
	b3 = au
	b4 = aX
	b5 = I
	j = J
y:
	b6 = ac
	R = Y
	N = b3
	aY = P
	E = b4
	b7 = H
	av = b5
	aZ = K
	a0 = L
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = m.G1
	if ef == 0 {
		goto A
	}
	aw = b6
	ad = aY
	a2 = b7
B:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	F = aw
D:
	ej = m.G1
	if ej == 0 {
		goto E
	}
	ax = ad
	ay = a2
	G = av
	k = aZ
	l = a0
F:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
	n = ax
H:
	eo = m.G1
	if eo != 0 {
		goto I
	}
	ae = base.B2i32(n < 0)
J:
	ep = m.G1
	if ep == 0 {
		goto K
	}
	aA = F
	a6 = R
	a7 = N
L:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	eu = m.G1
	if eu == 0 {
		goto O
	}
	S = aA
	aB = a6
	a8 = a7
P:
	ev = m.G1
	if ev == 0 {
		goto Q
	}
	T = a8
	af = n
	U = E
	ag = ae
R:
	ew = m.G1
	if ew == 0 {
		goto S
	}
	ah = S
	ai = aB
T:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(i == 5) != 0 {
		goto U
	}
	a9 = f
V:
	eB = m.G1
	if eB == 0 {
		goto W
	}
	ba = ah
	aj = ai
	aD = T
	ak = af
	aE = a9
	V = U
	al = ag
	aF = G
	am = j
	an = k
	ao = l
b:
	eD = m.G1
	if eD == 0 {
		goto X
	}
	aG = ba
Y:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(i == 6) != 0 {
		goto Z
	}
	ap = aE
aa:
	eI = m.G1
	if eI == 0 {
		goto ab
	}
	cm = aG
	cn = aD
	co = ak
	cp = V
	cq = aF
ac:
	bh = cm
	bi = aj
	bj = cn
	bk = co
	bl = ap
	bm = cp
	bn = al
	aJ = cq
	bo = am
	bp = an
	bq = ao
c:
	eM = m.G1
	if eM == 0 {
		goto ad
	}
	cu = bh
	cv = bj
ae:
	cw = cu
	cx = bi
	cy = cv
	cz = bk
	bt = bl
	cA = bm
	cB = bn
	cC = aJ
	cD = bo
	cE = bp
	cF = bq
p:
	eP = m.G1
	if eP == 0 {
		goto af
	}
	cG = cw
	bu = cx
	bv = d
	bw = cy
	bx = cz
	by = bt
	bz = c
	bA = cA
	bB = i
	bC = cB
	bD = cC
	bE = cD
	bF = cE
	bG = cF
ag:
	eQ = m.G1
	if eQ == 0 {
		goto ah
	}
	aL = cG
ai:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(bB == 7) != 0 {
		goto aj
	}
ak:
	eU = m.G1
	if eU == 0 {
		goto al
	}
	bH = aL
	cH = bu
	cI = bv
	cJ = bw
	cK = bx
	cL = by
	cM = bz
	cN = bA
	cO = bB
	cP = bC
	cQ = bD
	cR = bE
	cS = bF
	cT = bG
am:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(cO == 8) != 0 {
		goto an
	}
ao:
	eX = m.G1
	if eX == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 52
	cY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	da = *(*int32)(unsafe.Add(a, uint32(e)+48))
	db = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = cZ
	aM = db
	d = c0
	bI = c1
	W = c2
	aq = c4
	bJ = c3
	O = c5
	H = c6
	I = c7
	J = c8
	K = c9
	L = da
	goto g
a:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = D
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = C
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 52
	m.StepsLeft = b
	return 0
h:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	i = di
	goto i
j:
	dk = m.G0
	bK = dk - 16
	m.G0 = bK
	dl = *(*int32)(unsafe.Add(a, uint32(o+12)))
	p = dl
	c = bK
	goto k
l:
	if p != 0 {
		Y = aM
		ar = aq
		goto q
	}
	dn = *(*int32)(unsafe.Add(a, _consts[5]))
	X = dn
	goto m
n:
	m.StepsLeft = b - 1
	dp = Fn9510(m, X, o)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		q = o
		r = X
		s = d
		t = p
		u = W
		v = aq
		w = c
		x = O
		y = H
		z = I
		A = J
		B = K
		C = L
		D = 0
		goto a
	}
	aN = dp
	goto o
r:
	if 2147483628 <= p {
		cG = o
		bu = Y
		bv = d
		bw = p
		bx = W
		by = ar
		bz = c
		bA = O
		bB = i
		bC = H
		bD = I
		bE = J
		bF = K
		bG = L
		goto ag
	}
	bM = o + 16
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	bN = 0
	bO = base.B2i32(dt&32 == bN)
	if bO == bN {
		goto aq
	}
	aO = bM
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aO
	aP = bO
	P = aO
	goto s
aq:
	du = *(*int32)(unsafe.Add(a, uint32(bM)))
	aO = du
	goto ar
t:
	Q = 0
	dw = m.G1
	if dw == 2 {
		goto as
	}
	aQ = Q
	aR = Q
	aa = 27864756
	bP = Q
	bQ = Q
at:
	dG = m.G1
	if dG == 2 {
		goto au
	}
	aS = Q
av:
	dN = m.G1
	if dN == 0 {
		goto aw
	}
	aU = bP
	bS = Q
	as = bQ
ax:
	dQ = m.G1
	if dQ == 0 {
		goto ay
	}
	at = aQ
az:
	dS = m.G1
	bT = 0
	if base.B2i32(dS == bT)|base.B2i32(aS == bT) != 0 {
		goto aA
	}
aB:
	dU = m.G1
	if dU == 0 {
		goto aC
	}
	aV = at
aD:
	dV = m.G1
	if dV == 0 {
		goto aE
	}
	aW = as
aF:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aS == 1) != 0 {
		goto aG
	}
	bW = aa
aH:
	d2 = m.G1
	if d2 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b1 = 1
	ec = m.G1
	if ec == b1 {
		q = aP
		r = Y
		s = d
		t = p
		u = P
		v = ar
		w = c
		x = O
		y = H
		z = I
		A = J
		B = K
		C = L
		D = b1
		goto a
	}
	ac = b0
	goto u
as:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 20
	dA = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(Z)))
	dC = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	aQ = dB
	aR = dC
	aa = dD
	bP = dF
	bQ = dE
	goto at
e:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bZ
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bX
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = aU
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 20
	b0 = 0
	goto d
au:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	aS = dM
	goto av
aw:
	dO = m.G0
	aT = dO - 16
	m.G0 = aT
	m.StepsLeft = b - 1
	bR = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bR
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aa+60))))
	aU = aT
	bS = base.B2i32(dP&2 == 0)
	as = bR
	goto ax
ay:
	if bS != 0 {
		aV = aQ
		goto aD
	}
	dR = *(*int32)(unsafe.Add(a, _consts[66]))
	at = dR
	goto az
aA:
	bU = 0
	m.StepsLeft = b - 1
	Fn5036(m, at, 25300009, bU)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		bX = at
		bY = as
		bZ = bU
		goto e
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	dW = *(*int32)(unsafe.Add(a, uint32(as+28)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+12)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+328)))
	aW = dY
	goto aF
aG:
	m.StepsLeft = b - 1
	d0 = Fn5610(m, aW, aV, 0, aR, aa, 24)
	a = m.M
	b = m.StepsLeft
	bV = 1
	d1 = m.G1
	if d1 == bV {
		bX = aV
		bY = aW
		bZ = bV
		goto e
	}
	bW = d0
	goto aH
aI:
	m.G0 = aU + 16
	b0 = bW
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	b2 = p + P
	au = base.B2i32(uint32(b2) <= uint32(P))
	f = b2
	aX = 0
	goto w
x:
	if au != 0 {
		ba = ac
		aj = Y
		aD = au
		ak = P
		aE = f
		V = aX
		al = H
		aF = I
		am = J
		an = K
		ao = L
		goto b
	}
	b3 = 1
	b4 = 0
	b5 = ac + 20
	j = d - -64
	goto y
A:
	b8 = f - aY
	b9 = base.I32_div_u_s(int32(2147483627), N)
	if uint32(b9) < uint32(b8) {
		goto aJ
	}
	a1 = N*b8 + 20
aK:
	aw = a1 + 12
	ad = a1
	a2 = b9
	goto B
aJ:
	a1 = 2147483647
	goto aK
C:
	m.StepsLeft = b - 1
	eh = Fn5775(m, aw)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		q = aw
		r = R
		s = d
		t = N
		u = ad
		v = f
		w = c
		x = E
		y = a2
		z = av
		A = j
		B = aZ
		C = a0
		D = 2
		goto a
	}
	F = eh
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(av))) = F
	*(*int32)(unsafe.Add(a, uint32(F))) = ad
	ca = F + 8
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = 12
	ek = *(*int32)(unsafe.Add(a, uint32(j)))
	cc = F + cb
	ax = cc + ad
	ay = cc
	G = ca
	k = c + cb
	l = ek
	goto F
G:
	m.StepsLeft = b - 1
	em = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, R, k, f, ay, ax, d)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		q = F
		r = R
		s = d
		t = N
		u = ax
		v = f
		w = c
		x = E
		y = ay
		z = G
		A = j
		B = k
		C = l
		D = 3
		goto a
	}
	n = em
	goto H
I:
	ae = ay
	goto J
K:
	if base.B2i32(ae == 0)&base.B2i32(n <= E^2147483647) != 0 {
		S = F
		aB = R
		a8 = N
		goto P
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = eq + 20
	cd = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	if cd != 0 {
		goto aL
	}
	a5 = a3
aM:
	ce = *(*int32)(unsafe.Add(a, _consts[29]))
	cf = base.B2i32(n < 0)
	if n < 0 {
		bH = ce
		cH = cf
		cI = d
		cJ = a5
		cK = n
		cL = f
		cM = c
		cN = E
		cO = i
		cP = ae
		cQ = G
		cR = j
		cS = k
		cT = l
		goto am
	}
	aA = ce
	a6 = cf
	a7 = a5
	goto L
aL:
	az = cd
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(az+8)))
	er = *(*int32)(unsafe.Add(a, uint32(az)))
	m.StepsLeft = b - 1
	Fn5800(m, az, er+12)
	a = m.M
	b = m.StepsLeft
	if a4 != 0 {
		az = a4
		goto aN
	}
	a5 = a4
	goto aM
M:
	m.StepsLeft = b - 1
	Fn5036(m, aA, 25252416, 0)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		q = aA
		r = a6
		s = d
		t = a7
		u = n
		v = f
		w = c
		x = E
		y = ae
		z = G
		A = j
		B = k
		C = l
		D = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(S+4))) = n
	cg = a8 + 1
	ch = n + E
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ci = base.B2i32(uint32(aC) < uint32(f))
	if uint32(aC) < uint32(f) {
		b6 = S
		R = aB
		N = cg
		aY = aC
		E = ch
		b7 = ci
		av = G
		aZ = k
		a0 = l
		goto z
	}
	T = cg
	af = aC
	U = ch
	ag = ci
	goto R
S:
	if T != 2 {
		ba = S
		aj = aB
		aD = T
		ak = af
		aE = f
		V = U
		al = ag
		aF = G
		am = j
		an = k
		ao = l
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = S + 12
	ai = ex
	goto T
U:
	m.StepsLeft = b - 1
	ez = Fn9473(m, ai, ah, U, d)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		q = ah
		r = ai
		s = d
		t = T
		u = af
		v = f
		w = c
		x = U
		y = ag
		z = G
		A = j
		B = k
		C = l
		D = 5
		goto a
	}
	a9 = ez
	goto V
W:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bh = ah
	bi = ai
	bj = T
	bk = af
	bl = a9
	bm = U
	bn = ag
	aJ = eC
	bo = j
	bp = k
	bq = l
	goto c
X:
	eE = *(*int32)(unsafe.Add(a, _consts[5]))
	aG = eE
	goto Y
Z:
	m.StepsLeft = b - 1
	eG = Fn9473(m, aG, 0, V, d)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		q = aG
		r = aj
		s = d
		t = aD
		u = ak
		v = aE
		w = c
		x = V
		y = al
		z = aF
		A = am
		B = an
		C = ao
		D = 6
		goto a
	}
	ap = eG
	goto aa
ab:
	cj = ap + 16
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	if eJ&32 != 0 {
		goto aO
	}
	bb = cj
aP:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+20)))
	if bd == 0 {
		bh = bd
		bi = aj
		bj = bb
		bk = ak
		bl = ap
		bm = V
		bn = al
		aJ = bc
		bo = am
		bp = an
		bq = ao
		goto c
	}
	aH = bd
	be = bb
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = aH + 4
	aI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if aI != 0 {
		goto aR
	}
	ck = 0
aS:
	cl = ck + be
	bg = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	if bg != 0 {
		aH = bg
		be = cl
		goto aQ
	}
	cm = bg
	cn = cl
	co = aI
	cp = bf
	cq = bc
	goto ac
aO:
	eK = *(*int32)(unsafe.Add(a, uint32(cj)))
	bb = eK
	goto aP
aR:
	if aI != 0 {
		goto aT
	}
aU:
	eL = *(*int32)(unsafe.Add(a, uint32(bf)))
	ck = eL
	goto aS
aT:
	base.MemoryCopy(m, be, aH+12, aI)
	goto aU
ad:
	br = aJ + 20
	cr = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	if cr != 0 {
		goto aV
	}
	cs = br
aW:
	ct = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ct
	eO = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = eO
	cv = cs
	goto ae
aV:
	aK = cr
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	eN = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.StepsLeft = b - 1
	Fn5800(m, aK, eN+12)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		aK = bs
		goto aX
	}
	cs = bs
	goto aW
af:
	m.G0 = c + 16
	m.StepsLeft = b
	return bt
ah:
	eR = *(*int32)(unsafe.Add(a, _consts[29]))
	aL = eR
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5036(m, aL, 25252416, 0)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		q = aL
		r = bu
		s = bv
		t = bw
		u = bx
		v = by
		w = bz
		x = bA
		y = bC
		z = bD
		A = bE
		B = bF
		C = bG
		D = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn5036(m, bH, 25284964, 0)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		q = bH
		r = cH
		s = cI
		t = cJ
		u = cK
		v = cL
		w = cM
		x = cN
		y = cP
		z = cQ
		A = cR
		B = cS
		C = cT
		D = 8
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, dB, dC, dD, dE, dF, x, dG, dH, dI, dJ, dK, dL, dM, dN, y int32
	var f, c, cf, cg, V, ch, t, dO, dP, dQ, dR, dS, dT, dU, h, dV int32
	var dW, a8, W, e, g, dX, am, an, ao, dY, ci, dZ, cj, d0, d1, d2 int32
	var ck, i, d3, d4, cl, d, d5, d6, a9, ap, d7, cm, d8, d9, C, ea int32
	var X, cn, co, cp, ba, z, eb, bb, ec, cq, aq, ed, J, ee, ef, eg int32
	var eh, ei, D, ej, ek, el, em, en, eo, ep, bc, Y, bd, cr, cs, ar int32
	var as, eq, er, es, et, eu, ev, ew, at, ex, ey, ct, au, av, ez, eA int32
	var aw, eB, cu, cv, eC, eD, Z, eE, cw, ax, eF, cx, eG, cy, eH, E int32
	var eI, cz, eJ, cA, be, bf, eK, eL, eM, bg, eN, bh, bi, bj, bk, bl int32
	var eO, eP, eQ, eR, eS, eT, F, eU, eV, eW, cB, eX, cC, eY, eZ, cD int32
	var ay, bm, e0, cE, cF, u, az, bn, e1, e2, aA, cG, bo, cH, cI, cJ int32
	var cK, cL, K, cM, cN, cO, e3, aB, L, A, e4, e5, e6, e7, aC, e8 int32
	var cP, e9, fa, fb, fc, aD, fd, cQ, aa, aE, fe, cR, bp, ff, cS, aF int32
	var fg, bq, fh, br, fi, bs, cT, fj, cU, bt, cV, fk, fl, bu, fm, bv int32
	var cW, fn, v, aG, fo, cX, fp, fq, fr, fs, ft, cY, fu, fv, aH, cZ int32
	var fw, fx, fy, fz, fA, fB, fC, c0, fD, fE, bw, fF, c1, fG, fH, c2 int32
	var fI, fJ, fK, fL, fM, fN, fO, c3, fP, fQ, fR, c4, fS, G, fT, aI int32
	var fU, c5, aJ, aK, ab, c6, ac, aL, fV, fW, aM, fX, fY, fZ, c7, f0 int32
	var aN, f1, f2, f3, c8, bx, f4, c9, da, db, by, dc, dd, de, bz, aO int32
	var aP, aQ, aR, aS, f5, f6, f7, aT, f8, f9, ga, gb, gc, gd, ge, gf int32
	var bA, gg, gh, gi, gj, gk, gl, gm, gn, df, gp, gq, gr, gs, gt, gu int32
	var gv, dg, gw, gx, gy, gz, gA, gB, gC, dh, bB, bC, bD, ad, bE, bF int32
	var bG, gD, bH, gE, bI, di, gF, dj, gG, bJ, dk, bK, bL, bM, bN, aU int32
	var bO, bP, bQ, gH, ae, af, N, ag, ah, ai, aj, ak, gI, gJ, gK, dl int32
	var aV, w, aW, aX, aY, aZ, a0, gL, dm, al, a1, gM, dn, bR, gN, do int32
	var a2, gO, bS, gP, bT, gQ, bU, dp, gR, dq, bV, dr, gS, gT, bW, gU int32
	var bX, ds, a3, gV, gW, gX, a4, gY, gZ, g0, g1, g2, g3, g4, g5, bY int32
	var g6, g7, g8, g9, ha, hb, hc, hd, dt, he, hf, hg, hh, hi, hj, hk int32
	var du, hl, hm, hn, ho, hp, hq, hr, H, O, P, Q, R, S, T, U int32
	var hs, bZ, ht, hu, hv, hw, hx, b0, hy, hz, hA, a5, b1, b2, hB, hC int32
	var hD, hE, hF, hG, hH, b3, hI, dv, hJ, hK, b4, hL, dw, hM, hN, dx int32
	var dy, hO, hP, hQ, hR, hS, hT, b5, hU, hV, hW, hX, hY, a6, b6, b7 int32
	var b8, b9, ca, cb, cc, hZ, h0, h1, cd, h2, h3, h4, h5, h6, h7, h8 int32
	var h9, ce, ia, ib, ic, id, ie, ig, ih, ii, dz, ij, ik, il, im, in int32
	var io, ip, dA, iq, ir, is, it, iu, iv, iw, j, k, l, n, o, p int32
	var q, r, s, ix, iy, iz, iA, iB, iC, B, iD, iE, iF int32
	var a7 int64
	I = 0
	dB = m.G1
	if dB == 2 {
		goto r
	}
	y = l0
	f = l1
	c = l2
	cf = I
	cg = I
	V = I
	ch = I
	t = I
s:
	dO = m.G1
	if dO == 2 {
		goto t
	}
	h = I
u:
	dV = m.G1
	if dV == 0 {
		goto v
	}
	W = cf
	e = cg
	g = ch
w:
	dX = m.G1
	if dX == 0 {
		goto x
	}
	an = W
	ao = V
y:
	dY = m.G1
	if ao != 0 {
		goto z
	}
	ci = 1
A:
	if ci != 0 {
		goto B
	}
	i = an
C:
	d3 = m.G1
	if d3 == 0 {
		goto D
	}
	d = ao
E:
	d5 = m.G1
	if d5 == 0 {
		goto F
	}
	ap = y
G:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
I:
	d9 = m.G1
	if d9 == 0 {
		bK = ap
		bL = f
		bM = c
		bN = i
		aU = e
		bO = d
		bP = g
		bQ = t
		goto g
	}
	C = ap
J:
	ea = m.G1
	if ea == 0 {
		goto K
	}
	ba = C
	z = t
L:
	eb = m.G1
	if eb == 0 {
		goto M
	}
	bb = ba
N:
	ec = m.G1
	if ec == 0 {
		goto O
	}
	aq = bb
P:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(h == 2) != 0 {
		goto Q
	}
	cC = aq
R:
	eY = m.G1
	if eY == 0 {
		goto S
	}
	cD = i
T:
	ay = cC
	bm = cD
U:
	e0 = m.G1
	if e0 == 0 {
		goto V
	}
	cF = g
W:
	u = ay
	az = bm
	bn = cF
h:
	e1 = m.G1
	if e1 == 0 {
		goto X
	}
	aB = f
	L = az
	A = bn
Y:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(h == 3) != 0 {
		goto Z
	}
aa:
	e6 = m.G1
	if e6 == 0 {
		goto ab
	}
	aC = aB
ac:
	e8 = m.G1
	if aC != 0 {
		goto ad
	}
	cP = 1
ae:
	if cP != 0 {
		goto af
	}
ag:
	fb = m.G1
	if fb == 0 {
		goto ah
	}
	aD = aC
ai:
	fd = m.G1
	if fd == 0 {
		goto aj
	}
	v = aD
	aG = c
ak:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(h == 5) != 0 {
		goto al
	}
	G = L
am:
	fT = m.G1
	if fT != 0 {
		goto an
	}
	aI = base.B2i32(d <= 0)
ao:
	fU = m.G1
	if fU == 0 {
		goto ap
	}
	c5 = e
	aJ = A
	aK = z
aq:
	ab = u
	c6 = aI
	ac = c5
	aL = d
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = m.G1
	if fV == 0 {
		goto as
	}
	aM = c6
at:
	fX = m.G1
	if fX == 0 {
		goto au
	}
	aN = aM
av:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(h == 6) != 0 {
		goto aw
	}
	c8 = aN
ax:
	bx = c8
ay:
	f4 = m.G1
	if f4 == 0 {
		goto az
	}
	dc = ab
	dd = ac
	de = aL
aA:
	bz = dc
	aO = bx
	aP = dd
	aQ = de
	aR = aJ
	aS = aK
aB:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(h == 7) != 0 {
		goto aC
	}
	aT = bz
aD:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(h == 8) != 0 {
		goto aE
	}
aF:
	gC = m.G1
	if gC == 0 {
		goto aG
	}
	dh = aT
	bB = v
	bC = aO
	bD = G
	ad = aP
	bE = aQ
	bF = aR
	bG = aS
aH:
	gD = m.G1
	if gD == 0 {
		goto aI
	}
	dk = dh
aJ:
	bK = dk
	bL = bB
	bM = bC
	bN = bD
	aU = ad
	bO = bE
	bP = bF
	bQ = bG
g:
	gH = m.G1
	if gH == 0 {
		goto aK
	}
	ae = bK
	af = bL
	N = bM
	ag = bN
	ah = aU
	ai = bO
	aj = bP
	ak = bQ
e:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(h == 9) != 0 {
		goto aL
	}
aM:
	gK = m.G1
	if gK == 0 {
		goto aN
	}
	dl = ae
	aV = af
	w = N
	aW = ag
	aX = ah
	aY = ai
	aZ = aj
	a0 = ak
aO:
	gL = m.G1
	if gL == 0 {
		goto aP
	}
	a3 = dl
aQ:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(h == 10) != 0 {
		goto aR
	}
	a4 = a3
aS:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(h == 11) != 0 {
		goto aT
	}
aU:
	hr = m.G1
	if hr == 0 {
		goto aV
	}
	H = a4
	O = aV
	P = w
	Q = aW
	R = aX
	S = aY
	T = aZ
	U = a0
b:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(h == 12) != 0 {
		goto aW
	}
aX:
	hY = m.G1
	if hY == 0 {
		goto aY
	}
	a6 = H
	b6 = O
	b7 = P
	b8 = Q
	b9 = R
	ca = S
	cb = T
	cc = U
aZ:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(h == 13) != 0 {
		goto a0
	}
	cd = a6
a1:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(h == 14) != 0 {
		goto a2
	}
a3:
	iw = m.G1
	if iw == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 32
	dF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(x)))
	dH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(x)+28))
	dN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = dG
	f = dN
	c = dH
	cf = dI
	cg = dJ
	V = dK
	ch = dL
	t = dM
	goto s
a:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = s
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = r
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 32
	m.StepsLeft = b
	return 0
t:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	h = dU
	goto u
v:
	dW = m.G0
	a8 = dW - 32
	m.G0 = a8
	W = base.B2i32(c == 0)
	e = a8
	g = a8
	goto w
x:
	if W != 0 {
		ae = y
		af = f
		N = c
		ag = W
		ah = e
		ai = V
		aj = g
		ak = t
		goto e
	}
	if c&3 != 0 {
		ae = y
		af = f
		N = c
		ag = W
		ah = e
		ai = V
		aj = g
		ak = t
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&2048 != 0 {
		ae = y
		af = f
		N = c
		ag = am
		ah = e
		ai = V
		aj = g
		ak = t
		goto e
	}
	an = am
	ao = base.B2i32(am&16415 != 16389)
	goto y
z:
	ci = dY
	goto A
B:
	dZ = m.G1
	cj = 0
	if base.B2i32(dZ == cj)|base.B2i32(h == cj) != 0 {
		goto a5
	}
a6:
	d1 = m.G1
	if d1 != 0 {
		goto a7
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = d2
a8:
	i = ck
	goto C
a5:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		j = y
		k = f
		l = c
		n = an
		o = e
		p = ao
		q = g
		r = t
		s = 0
		goto a
	}
	goto a6
a7:
	ck = an
	goto a8
D:
	if i&1040384 != 0 {
		goto a9
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cl = d4
ba:
	d = cl
	goto E
a9:
	cl = int32(uint32(i)>>13) & 127
	goto ba
F:
	if y != 0 {
		C = y
		goto J
	}
	d6 = base.B2i32(0 < d)
	if 0 < d {
		dl = d6
		aV = f
		w = c
		aW = i
		aX = e
		aY = d
		aZ = g
		a0 = t
		goto aO
	}
	a9 = i & 2048
	if a9 != 0 {
		bK = a9
		bL = f
		bM = c
		bN = i
		aU = e
		bO = d
		bP = g
		bQ = t
		goto g
	}
	ap = a9
	goto G
H:
	m.StepsLeft = b - 1
	Fn10560(m, c)
	a = m.M
	b = m.StepsLeft
	cm = 1
	d8 = m.G1
	if d8 == cm {
		j = ap
		k = f
		l = c
		n = i
		o = e
		p = d
		q = g
		r = t
		s = cm
		goto a
	}
	goto I
K:
	if 1 < C {
		H = C
		O = f
		P = c
		Q = i
		R = e
		S = d
		T = g
		U = t
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if X == 0 {
		H = C
		O = f
		P = c
		Q = i
		R = e
		S = d
		T = g
		U = X
		goto b
	}
	if X&3 != 0 {
		H = C
		O = f
		P = c
		Q = i
		R = e
		S = d
		T = g
		U = X
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(X)))
	co = base.B2i32(cn&31 != 8)
	if cn&31 != 8 {
		H = C
		O = f
		P = c
		Q = i
		R = e
		S = d
		T = g
		U = co
		goto b
	}
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cp
	ba = base.B2i32(cp < d)
	z = co
	goto L
M:
	if ba != 0 {
		bb = base.B2i32(1023 < uint32(d))
		goto N
	}
	u = 0
	az = i
	bn = g
	goto h
O:
	if bb != 0 {
		aq = e + 28
		goto P
	}
	cq = g - (d+15)&-16
	m.G0 = cq
	ay = cq
	bm = i
	goto U
Q:
	J = 0
	ee = m.G1
	if ee == 2 {
		goto bb
	}
	bc = aq
	Y = d
	bd = J
	cr = J
	cs = J
	ar = J
	as = J
bc:
	eq = m.G1
	if eq == 2 {
		goto bd
	}
	at = J
be:
	ex = m.G1
	if ex == 0 {
		goto bf
	}
	au = cr
	av = cs
bg:
	ez = m.G1
	if ez == 0 {
		goto bh
	}
	aw = bc
bi:
	eB = m.G1
	cu = 0
	if base.B2i32(eB == cu)|base.B2i32(at == cu) != 0 {
		goto bj
	}
bk:
	eD = m.G1
	if eD == 0 {
		goto bl
	}
	Z = aw
bm:
	eE = m.G1
	if eE == 0 {
		goto bn
	}
	ax = au
bo:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(at == 1) != 0 {
		goto bp
	}
	E = ax
bq:
	eI = m.G1
	if eI == 0 {
		goto br
	}
	be = ar
	bf = as
bs:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(at == 2) != 0 {
		goto bt
	}
	bg = Z
bu:
	eN = m.G1
	if eN == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eX = m.G1
	if eX == 1 {
		j = aq
		k = f
		l = c
		n = i
		o = e
		p = d
		q = g
		r = z
		s = 2
		goto a
	}
	cC = cB
	goto R
bb:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 28
	ei = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(D)))
	ek = *(*int32)(unsafe.Add(a, uint32(D)+8))
	el = *(*int32)(unsafe.Add(a, uint32(D)+12))
	em = *(*int32)(unsafe.Add(a, uint32(D)+16))
	en = *(*int32)(unsafe.Add(a, uint32(D)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(D)+24))
	ep = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bc = ej
	Y = ep
	bd = ek
	cr = el
	cs = em
	ar = en
	as = eo
	goto bc
f:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = bl
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = bk
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 28
	cB = 0
	goto i
bd:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	at = ew
	goto be
bf:
	ey = m.G0
	ct = ey - 16
	m.G0 = ct
	au = base.B2i32(0 <= Y)
	av = ct
	goto bg
bh:
	if au != 0 {
		Z = bc
		goto bm
	}
	eA = *(*int32)(unsafe.Add(a, _consts[29]))
	aw = eA
	goto bi
bj:
	cv = 0
	m.StepsLeft = b - 1
	Fn5036(m, aw, 25356664, cv)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		bh = aw
		bi = au
		bj = ar
		bk = as
		bl = cv
		goto f
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	m.StepsLeft = b - 1
	cw = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = cw
	ax = cw
	goto bo
bp:
	cx = 0
	m.StepsLeft = b - 1
	eG = Fn5598(m, ax, cx, 32794, 1610612736, cx, 16)
	a = m.M
	b = m.StepsLeft
	cy = 1
	eH = m.G1
	if eH == cy {
		bh = Z
		bi = ax
		bj = ar
		bk = as
		bl = cy
		goto f
	}
	E = eG
	goto bq
br:
	m.StepsLeft = b - 1
	Fn5608(m, E)
	a = m.M
	b = m.StepsLeft
	cz = E + 12
	eJ = 0
	*(*uint8)(unsafe.Add(a, uint32(cz))) = uint8(eJ)
	cA = E + 4
	*(*int64)(unsafe.Add(a, uint32(cA))) = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = E
	be = cz
	bf = cA
	goto bs
bt:
	m.StepsLeft = b - 1
	eL = Fn5775(m, Y)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		bh = Z
		bi = E
		bj = be
		bk = bf
		bl = 2
		goto f
	}
	bg = eL
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(E+8))) = Y
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(bd)
	m.G0 = av + 16
	cB = bg
	goto i
S:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	cD = eZ
	goto T
V:
	cE = base.B2i32(d == 0)
	if d == 0 {
		u = ay
		az = bm
		bn = cE
		goto h
	}
	base.MemoryFill(m, ay, int32(0), d)
	cF = cE
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	if az&1040384 != 0 {
		goto bw
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aA = e2
bx:
	if d == 0 {
		goto j
	}
	cG = d & 7
	if cG == 0 {
		goto by
	}
	bo = aA
	cH = cG
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = 2
	cI = bo + 4
	cJ = cH - 1
	if cJ != 0 {
		bo = cI
		cH = cJ
		goto bz
	}
	cK = cI
	cL = d & -8
bA:
	if uint32(d) < 8 {
		goto j
	}
	K = cK
	cM = cL
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(K))) = a7
	*(*int64)(unsafe.Add(a, uint32(K+24))) = a7
	*(*int64)(unsafe.Add(a, uint32(K+16))) = a7
	cN = 8
	*(*int64)(unsafe.Add(a, uint32(K+cN))) = a7
	cO = cM - cN
	if cO != 0 {
		K = K + 32
		cM = cO
		goto bB
	}
j:
	e3 = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = e3
	L = aA
	A = e + 12
	goto Y
bw:
	aA = c + 16
	goto bx
by:
	cK = aA
	cL = d
	goto bA
Z:
	m.StepsLeft = b - 1
	Fn5944(m, aB, 4650, A)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		j = u
		k = aB
		l = c
		n = L
		o = e
		p = d
		q = A
		r = z
		s = 3
		goto a
	}
	goto aa
ab:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aC = e7 & 8
	goto ac
ad:
	cP = e8
	goto ae
af:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(h == 4) != 0 {
		goto bC
	}
bD:
	goto ag
bC:
	m.StepsLeft = b - 1
	Fn10560(m, c)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		j = u
		k = aC
		l = c
		n = L
		o = e
		p = d
		q = A
		r = z
		s = 4
		goto a
	}
	goto bD
ah:
	fc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aD = base.B2i32(fc <= 0)
	goto ai
aj:
	if aD != 0 {
		dh = u
		bB = aD
		bC = c
		bD = L
		ad = e
		bE = d
		bF = A
		bG = z
		goto aH
	}
	if c == 0 {
		goto k
	}
	if c&3 != 0 {
		goto k
	}
	aa = c + 4
c:
	aE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aE == 0 {
		goto bE
	}
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if fe&8220 != 0 {
		goto bF
	}
	cS = aE
bG:
	aF = cS
bH:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aF+94))))
	if fg&32 == 0 {
		goto bI
	}
	bs = aF
bJ:
	cT = 2
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+2)))
	if fj&1 != 0 {
		goto bK
	}
	cU = 96
bL:
	bt = *(*int32)(unsafe.Add(a, uint32(bs+cU)))
	if bt == 2 {
		bv = cT
		goto l
	}
	cV = bt + 20
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bt+16))))
	if fk&1 == 0 {
		goto bM
	}
	bu = cV
bN:
	if bu == 0 {
		bv = cT
		goto l
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = fm
l:
	cW = bv
bO:
	fn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	v = cW
	aG = fn
	goto ak
k:
	switch c {
	case 0:
		aa = 28506244
		goto c
	default:
	case 2:
		goto bP
	case 6:
		goto bQ
	}
	if c&1 != 0 {
		goto bR
	}
	cQ = 28507740
bS:
	aa = cQ
	goto c
bQ:
	aa = 28506240
	goto c
bP:
	aa = 28506236
	goto c
bR:
	cQ = 28506172
	goto bS
bE:
	aF = 0
	goto bH
bF:
	cR = aE
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(cR+20)))
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	if ff&8220 != 0 {
		cR = bp
		goto bT
	}
	cS = bp
	goto bG
bI:
	bq = aF
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bq)))
	if fh&8223 != 8194 {
		goto bV
	}
	m.StepsLeft = b - 1
	br = Fn7578(m, bq)
	a = m.M
	b = m.StepsLeft
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(br+94))))
	if fi&32 == 0 {
		bq = br
		goto bU
	}
	bs = br
	goto bJ
bV:
	cW = 2
	goto bO
bK:
	cU = 104
	goto bL
bM:
	fl = *(*int32)(unsafe.Add(a, uint32(cV)))
	bu = fl
	goto bN
al:
	cX = 0
	fp = m.G1
	if fp == 2 {
		goto bW
	}
	aH = aG
	cZ = cX
bX:
	fw = m.G1
	if fw == 2 {
		goto bY
	}
	c0 = cX
bZ:
	fD = m.G1
	if fD == 0 {
		goto b0
	}
	bw = cZ
b1:
	fF = m.G1
	c1 = 0
	if base.B2i32(fF == c1)|base.B2i32(c0 == c1) != 0 {
		goto b2
	}
	c2 = aH
b3:
	fI = m.G1
	if fI == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fS = m.G1
	if fS == 1 {
		j = u
		k = v
		l = aG
		n = L
		o = e
		p = d
		q = A
		r = z
		s = 5
		goto a
	}
	G = c4
	goto am
bW:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 8
	ft = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(cY)))
	fv = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	aH = fu
	cZ = fv
	goto bX
b5:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = aH
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = bw
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 8
	c4 = 0
	goto m
bY:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	c0 = fC
	goto bZ
b0:
	fE = *(*int32)(unsafe.Add(a, _consts[34]))
	bw = fE
	goto b1
b2:
	m.StepsLeft = b - 1
	fG = Fn3964(m, bw, aH)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		goto b5
	}
	c2 = fG
	goto b3
b4:
	c4 = c2
	goto m
an:
	aI = aG
	goto ao
ap:
	if aI != 0 {
		bz = u
		aO = aI
		aP = e
		aQ = d
		aR = A
		aS = z
		goto aB
	}
	c5 = 0
	aJ = v + 12
	aK = v + 20
	goto aq
as:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aM = fW
	goto at
au:
	if aM != 0 {
		bx = aM
		goto ay
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if fY&32 != 0 {
		goto b6
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	c7 = fZ
b7:
	f0 = *(*int32)(unsafe.Add(a, uint32(c7+ac)))
	aN = f0
	goto av
b6:
	c7 = aJ
	goto b7
aw:
	m.StepsLeft = b - 1
	f2 = Fn3984(m, G, aN)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		j = ab
		k = v
		l = aN
		n = G
		o = ac
		p = aL
		q = aJ
		r = aK
		s = 6
		goto a
	}
	c8 = f2
	goto ax
az:
	c9 = ac + 4
	da = 1
	db = ab + da
	by = aL - da
	if by != 0 {
		ab = db
		c6 = bx
		ac = c9
		aL = by
		goto ar
	}
	dc = db
	dd = c9
	de = by
	goto aA
aC:
	m.StepsLeft = b - 1
	f6 = Fn4451(m, 25249001, G)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		j = bz
		k = v
		l = aO
		n = G
		o = aP
		p = aQ
		q = aR
		r = aS
		s = 7
		goto a
	}
	aT = f6
	goto aD
aE:
	f9 = m.G1
	if f9 == 2 {
		goto b8
	}
	bA = aT
b9:
	gg = m.G1
	gh = m.G1
	if gh == 2 {
		goto ca
	}
	df = 0
cb:
	if base.B2i32(gg == 0)|base.B2i32(df == 0) != 0 {
		goto cc
	}
cd:
	gq = m.G1
	if gq == 0 {
		goto ce
	}
cf:
	gB = m.G1
	if gB == 1 {
		j = aT
		k = v
		l = aO
		n = G
		o = aP
		p = aQ
		q = aR
		r = aS
		s = 8
		goto a
	}
	goto aF
b8:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	bA = gf
	goto b9
cg:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = 0
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	dg = 4
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + dg
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = bA
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + dg
	goto cf
ca:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	df = gn
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn5234(m, bA, 6, 10)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		goto cg
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	bH = ad + 28
	gE = *(*int32)(unsafe.Add(a, uint32(bH)))
	if gE == 0 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	di = 0
	*(*int32)(unsafe.Add(a, uint32(bH))) = di
	if bI == di {
		goto n
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	dj = bI + 4
	gG = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int64)(unsafe.Add(a, uint32(dj))) = 0
	m.StepsLeft = b - 1
	Fn5800(m, gG, gF)
	a = m.M
	b = m.StepsLeft
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if bJ != 0 {
		a6 = bJ
		b6 = bB
		b7 = bC
		b8 = bD
		b9 = ad
		ca = bE
		cb = bF
		cc = bG
		goto aZ
	}
	dk = bJ
	goto aJ
aK:
	m.G0 = aU + 32
	m.StepsLeft = b
	return 2
aL:
	m.StepsLeft = b - 1
	Fn5180(m, N)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		j = ae
		k = af
		l = N
		n = ag
		o = ah
		p = ai
		q = aj
		r = ak
		s = 9
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	if w == 0 {
		goto o
	}
	if w&3 != 0 {
		goto o
	}
	al = w + 4
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if a1 == 0 {
		goto ch
	}
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if gM&8220 != 0 {
		goto ci
	}
	do = a1
cj:
	a2 = do
ck:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(a2+94))))
	if gO&32 == 0 {
		goto cl
	}
	bU = a2
cm:
	dp = 2
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+2)))
	if gR&1 != 0 {
		goto cn
	}
	dq = 96
co:
	bV = *(*int32)(unsafe.Add(a, uint32(bU+dq)))
	if bV == 2 {
		bX = dp
		goto p
	}
	dr = bV + 20
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(bV+16))))
	if gS&1 == 0 {
		goto cp
	}
	bW = dr
cq:
	if bW == 0 {
		bX = dp
		goto p
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = gU
p:
	ds = bX
cr:
	a3 = ds
	goto aQ
o:
	switch w {
	case 0:
		al = 28506244
		goto d
	default:
	case 2:
		goto cs
	case 6:
		goto ct
	}
	if w&1 != 0 {
		goto cu
	}
	dm = 28507740
cv:
	al = dm
	goto d
ct:
	al = 28506240
	goto d
cs:
	al = 28506236
	goto d
cu:
	dm = 28506172
	goto cv
ch:
	a2 = 0
	goto ck
ci:
	dn = a1
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(dn+20)))
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(bR))))
	if gN&8220 != 0 {
		dn = bR
		goto cw
	}
	do = bR
	goto cj
cl:
	bS = a2
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bS)))
	if gP&8223 != 8194 {
		goto cy
	}
	m.StepsLeft = b - 1
	bT = Fn7578(m, bS)
	a = m.M
	b = m.StepsLeft
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(bT+94))))
	if gQ&32 == 0 {
		bS = bT
		goto cx
	}
	bU = bT
	goto cm
cy:
	ds = 2
	goto cr
cn:
	dq = 104
	goto co
cp:
	gT = *(*int32)(unsafe.Add(a, uint32(dr)))
	bW = gT
	goto cq
aR:
	m.StepsLeft = b - 1
	gW = Fn4451(m, 25249001, a3)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		j = a3
		k = aV
		l = w
		n = aW
		o = aX
		p = aY
		q = aZ
		r = a0
		s = 10
		goto a
	}
	a4 = gW
	goto aS
aT:
	gZ = m.G1
	if gZ == 2 {
		goto cz
	}
	bY = a4
cA:
	g6 = m.G1
	g7 = m.G1
	if g7 == 2 {
		goto cB
	}
	dt = 0
cC:
	if base.B2i32(g6 == 0)|base.B2i32(dt == 0) != 0 {
		goto cD
	}
cE:
	hf = m.G1
	if hf == 0 {
		goto cF
	}
cG:
	hq = m.G1
	if hq == 1 {
		j = a4
		k = aV
		l = w
		n = aW
		o = aX
		p = aY
		q = aZ
		r = a0
		s = 11
		goto a
	}
	goto aU
cz:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	bY = g5
	goto cA
cH:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = 0
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	du = 4
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + du
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = bY
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + du
	goto cG
cB:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	dt = hd
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn5234(m, bY, 6, 10)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		goto cH
	}
	goto cE
cF:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	bZ = 0
	ht = m.G1
	if ht == 2 {
		goto cI
	}
	a5 = H
	b1 = bZ
	b2 = bZ
cJ:
	hB = m.G1
	if hB == 2 {
		goto cK
	}
	b3 = bZ
cL:
	hI = m.G1
	dv = 0
	if base.B2i32(hI == dv)|base.B2i32(b3 == dv) != 0 {
		goto cM
	}
	b4 = a5
cN:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(b3 == 1) != 0 {
		goto cO
	}
cP:
	hN = m.G1
	if hN == 0 {
		goto cQ
	}
cR:
	hX = m.G1
	if hX == 1 {
		j = H
		k = O
		l = P
		n = Q
		o = R
		p = S
		q = T
		r = U
		s = 12
		goto a
	}
	goto aX
cI:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 12
	hx = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(b0)))
	hz = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	a5 = hy
	b1 = hz
	b2 = hA
	goto cJ
q:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = dy
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = dx
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b2
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 12
	goto cR
cK:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 4
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	b3 = hH
	goto cL
cM:
	m.StepsLeft = b - 1
	hJ = Fn10800(m, a5, b1, b2)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		dx = a5
		dy = 0
		goto q
	}
	b4 = hJ
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn5210(m, b4)
	a = m.M
	b = m.StepsLeft
	dw = 1
	hM = m.G1
	if hM == dw {
		dx = b4
		dy = dw
		goto q
	}
	goto cP
cQ:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	m.StepsLeft = b - 1
	h0 = Fn4451(m, 25226791, a6)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		j = a6
		k = b6
		l = b7
		n = b8
		o = b9
		p = ca
		q = cb
		r = cc
		s = 13
		goto a
	}
	cd = h0
	goto a1
a2:
	h3 = m.G1
	if h3 == 2 {
		goto cS
	}
	ce = cd
cT:
	ia = m.G1
	ib = m.G1
	if ib == 2 {
		goto cU
	}
	dz = 0
cV:
	if base.B2i32(ia == 0)|base.B2i32(dz == 0) != 0 {
		goto cW
	}
cX:
	ik = m.G1
	if ik == 0 {
		goto cY
	}
cZ:
	iv = m.G1
	if iv == 1 {
		j = cd
		k = b6
		l = b7
		n = b8
		o = b9
		p = ca
		q = cb
		r = cc
		s = 14
		goto a
	}
	goto a3
cS:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ce = h9
	goto cT
c0:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = 0
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	dA = 4
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + dA
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = ce
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + dA
	goto cZ
cU:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	dz = ii
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn5234(m, ce, 6, 10)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		goto c0
	}
	goto cX
cY:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10560(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, dB, dC, dD, dE, dF, v, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var c, bM, bN, ah, bO, bP, bQ, g, ai, dP, dQ, dR, dS, dT, dU, dV int32
	var h, dW, dX, bR, aN, F, dY, bS, aO, bT, N, aj, ak, al, dZ, am int32
	var d0, bU, O, d1, d2, d3, d4, d5, an, d6, d7, d8, d9, ao, bV, bW int32
	var bX, ea, eb, ec, ed, ee, ef, eg, bY, eh, ei, aP, bZ, b0, b1, b2 int32
	var b3, ej, ap, ek, b4, aq, b5, ar, el, b6, em, b7, b8, b9, ca, cb int32
	var en, aQ, aR, eo, cc, aS, ep, eq, er, es, et, eu, ev, ew, as, ex int32
	var ey, ez, eA, aT, eB, eC, G, cd, aU, P, at, eD, ce, cf, aV, cg int32
	var aW, s, aX, aY, aZ, i, eE, eF, ch, a0, ci, cj, Q, t, d, e int32
	var eG, eH, a1, eI, eJ, eK, eL, eM, ck, eN, eO, cl, cm, eP, eQ, eR int32
	var eS, eT, eU, eV, cn, eW, eX, co, eY, au, av, eZ, e0, cp, aw, e1 int32
	var cq, e2, e3, cr, a2, e4, e5, e6, e7, e8, e9, fa, cs, fb, fc, fd int32
	var ct, cu, fe, y, ff, fg, cv, a3, a4, a5, fh, fi, fj, cw, a6, ax int32
	var fk, cx, H, D, fl, cy, fm, fn, fo, fp, I, fq, fr, fs, ft, fu int32
	var J, fv, fw, fx, fy, fz, fA, a7, ay, a8, cz, cA, cB, fB, fC, fD int32
	var fE, fF, fG, fH, cC, fI, fJ, a9, fK, fL, cD, cE, az, ba, bb, bc int32
	var bd, fM, cF, cG, fN, fO, cH, fP, fQ, fR, fS, fT, fU, fV, K, fW int32
	var fX, fY, cI, fZ, f, f0, f1, f2, f3, aA, f4, f5, be, f6, f7, f8 int32
	var f9, ga, cJ, gb, gc, cK, cL, gd, ge, gf, gg, gh, gi, gj, cM, gk int32
	var gl, cN, gm, aB, aC, gn, gp, cO, aD, gq, cP, gr, gs, cQ, bf, gt int32
	var gu, gv, gw, gx, gy, gz, cR, gA, gB, gC, cS, gD, z, gE, gF, cT int32
	var bg, bh, bi, gG, gH, gI, cU, bj, A, gJ, cV, gK, R, w, gL, gM int32
	var gN, gO, cW, cX, bk, gP, bl, cY, bm, cZ, gQ, aE, gR, bn, gS, gT int32
	var c0, S, gU, gV, gW, c1, c2, c3, c4, gX, c5, c6, bo, bp, gY, T int32
	var gZ, g0, g1, g2, g3, U, g4, g5, g6, g7, g8, bq, V, c7, c8, c9 int32
	var g9, ha, hb, hc, hd, he, hf, aF, hg, hh, da, hi, E, br, hj, W int32
	var hk, bs, db, hl, bt, bu, aG, dc, hm, aH, X, hn, dd, ho, hp, bv int32
	var hq, aI, de, hr, aJ, hs, ht, df, hu, dg, dh, hv, hw, hx, hy, hz int32
	var hA, bw, bx, by, hB, hC, hD, hE, hF, hG, Y, hH, hI, hJ, hK, di int32
	var Z, aK, aa, hL, L, bz, hM, dj, aL, bA, bB, bC, bD, bE, hN, dk int32
	var aM, dl, bF, dm, dn, hO, hP, ab, ac, ad, ae, af, ag, hQ, hR, B int32
	var hS, do, hT, hU, bG, hV, dp, hW, bH, hX, dq, hY, dr, hZ, h0, h1 int32
	var h2, h3, h4, h5, ds, h6, h7, h8, h9, ia, ib, ic, dt, id, du, dv int32
	var bI, bJ, C, bK, ie, ig, ih, ii, dw, dx, bL, ij, dy, ik, il, dz int32
	var im, in, io, ip, iq, dA, ir, is, it, iu, iv, iw, ix, j, k, l int32
	var n, o, p, q, r, iy, iz, iA, iB, iC, iD, x, iE, iF, iG int32
	var iH int64
	_, _ = ht, hy
	u = 0
	dB = m.G1
	if dB == 2 {
		goto C
	}
	c = l0
	bM = u
	bN = u
	ah = u
	bO = u
	bP = u
	bQ = u
	g = u
	ai = u
D:
	dP = m.G1
	if dP == 2 {
		goto E
	}
	h = u
F:
	dW = m.G1
	if dW == 0 {
		goto G
	}
	aN = bN
	F = bP
H:
	dY = m.G1
	if dY == 0 {
		goto I
	}
	N = bM
	aj = aN
	ak = bO
	al = bQ
J:
	dZ = m.G1
	if dZ == 0 {
		goto K
	}
	am = N
L:
	d0 = m.G1
	bU = 0
	if base.B2i32(d0 == bU)|base.B2i32(h == bU) != 0 {
		goto M
	}
N:
	aT = am
l:
	eB = m.G1
	if eB == 0 {
		goto O
	}
	s = aT
	aX = aj
	aY = ah
	aZ = ak
	i = al
P:
	eE = m.G1
	if eE == 0 {
		goto Q
	}
	Q = aX
	t = aY
	d = aZ
	e = ai
R:
	eG = m.G1
	if eG|Q == 0 {
		a6 = Q
		ax = c + 16
		goto m
	}
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(h == 1) != 0 {
		goto S
	}
	y = s
T:
	ff = m.G1
	if ff == 0 {
		goto U
	}
	a5 = Q
V:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(h == 2) != 0 {
		goto W
	}
	cw = y
X:
	a6 = a5
	ax = cw
m:
	fk = m.G1
	if fk == 0 {
		goto Y
	}
	H = ax
	D = a6
Z:
	fl = m.G1
	if D != 0 {
		goto aa
	}
	cy = 1
ab:
	if cy != 0 {
		goto ac
	}
ad:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(h == 4) != 0 {
		goto ae
	}
	f = H
af:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(h == 5) != 0 {
		goto ag
	}
ah:
	f2 = m.G1
	if f2 == 0 {
		goto ai
	}
	aA = D
aj:
	f4 = m.G1
	if f4|aA == 0 {
		bj = t
		A = c + 16
		goto n
	}
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(h == 6) != 0 {
		goto ak
	}
	z = aA
al:
	gE = m.G1
	if gE == 0 {
		goto am
	}
	bi = t
an:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(h == 7) != 0 {
		goto ao
	}
	cU = z
ap:
	bj = bi
	A = cU
n:
	gJ = m.G1
	if gJ == 0 {
		goto aq
	}
	R = bj
	w = g
ar:
	gL = m.G1
	if gL == 0 {
		goto as
	}
at:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(h == 8) != 0 {
		goto au
	}
f:
	gO = m.G1
	if gO == 0 {
		goto av
	}
	bp = f
aw:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(h == 9) != 0 {
		goto ax
	}
ay:
	di = bp
	Z = A
	aK = R
	aa = w
az:
	hL = m.G1
	if hL == 0 {
		goto aA
	}
	aL = di
	bA = Z
	bB = aK
	bC = d
	bD = aa
	bE = e
aB:
	hN = m.G1
	if hN == 0 {
		goto aC
	}
	dk = aL
	aM = bA
	dl = bB
	bF = bC
	dm = bD
	dn = bE
aD:
	hO = m.G1
	if hO == 0 {
		goto aE
	}
aF:
	ab = dk
	ac = aM
	ad = dl
	ae = bF
	af = dm
	ag = dn
d:
	hQ = m.G1
	if hQ == 0 {
		goto aG
	}
	dq = ab
aH:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(h == 10) != 0 {
		goto aI
	}
b:
	ix = m.G1
	if ix == 0 {
		goto aJ
	}
aK:
	m.StepsLeft = b
	return
C:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 36
	dF = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(v)))
	dH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	dN = *(*int32)(unsafe.Add(a, uint32(v)+32))
	dO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = dG
	bM = dO
	bN = dH
	ah = dI
	bO = dJ
	bP = dK
	bQ = dL
	g = dM
	ai = dN
	goto D
a:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = r
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = q
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 36
	m.StepsLeft = b
	return
E:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	h = dV
	goto F
G:
	dX = m.G0
	bR = dX - 16
	m.G0 = bR
	aN = base.B2i32(c == 0)
	F = bR
	goto H
I:
	if aN != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aO
	bT = *(*int32)(unsafe.Add(a, _consts[37]))
	N = base.B2i32(bS&256 == aO)
	aj = int32(uint32(bS) >> 8)
	ak = base.B2i32(bT == aO)
	al = bT
	goto J
K:
	if N != 0 {
		aT = N
		goto l
	}
	if al != 0 {
		aT = N
		goto l
	}
	am = F + 12
	goto L
M:
	O = 0
	d1 = m.G1
	if d1 == 2 {
		goto aL
	}
	ao = am
	bV = O
	bW = O
	bX = O
aM:
	ea = m.G1
	if ea == 2 {
		goto aN
	}
	bY = O
aO:
	eh = m.G1
	if eh == 0 {
		goto aP
	}
	b4 = O
	aq = bV
	b5 = bW
	ar = bX
aQ:
	el = m.G1
	if el == 0 {
		goto aR
	}
	aR = b5
aS:
	eo = m.G1
	cc = 0
	if base.B2i32(eo == cc)|base.B2i32(bY == cc) != 0 {
		goto aT
	}
o:
	eq = m.G1
	if eq == 0 {
		goto aU
	}
p:
	eA = m.G1
	if eA == 1 {
		j = am
		k = aj
		l = ah
		n = ak
		o = al
		p = g
		q = ai
		r = 0
		goto a
	}
	goto N
aL:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 16
	d5 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(an)))
	d7 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = d6
	bV = d9
	bW = d7
	bX = d8
	goto aM
aV:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = aS
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aq
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 16
	goto p
aN:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bY = eg
	goto aO
aP:
	ei = m.G0
	aP = ei - 16
	m.G0 = aP
	bZ = *(*int32)(unsafe.Add(a, _consts[38]))
	b0 = *(*int32)(unsafe.Add(a, _consts[37]))
	if b0 != 0 {
		ap = b0
		goto q
	}
	m.StepsLeft = b - 1
	b1 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = b1
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(b1+28)))
	if b3 == b2 {
		ap = b2
		goto q
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b3+12)))
	ap = ej
q:
	ek = *(*int32)(unsafe.Add(a, uint32(bZ+44)))
	b4 = base.B2i32(ap != ek)
	aq = aP
	b5 = ap
	ar = bZ
	goto aQ
aR:
	if b4 == 0 {
		goto aW
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[37]))
	if b8 != 0 {
		aQ = b8
		goto r
	}
	m.StepsLeft = b - 1
	b9 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = b9
	ca = 0
	cb = *(*int32)(unsafe.Add(a, uint32(b9+28)))
	if cb == ca {
		aQ = ca
		goto r
	}
	en = *(*int32)(unsafe.Add(a, uint32(cb+12)))
	aQ = en
r:
	aR = aQ
	goto aS
aW:
	b6 = ar + 48
	em = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = em + 1
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	*(*int32)(unsafe.Add(a, uint32(ao))) = b7
	goto o
aT:
	aS = 0
	m.StepsLeft = b - 1
	Fn11437(m, aR, ar, aS, aS, ao)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto aV
	}
	goto o
aU:
	m.G0 = aq + 16
	goto p
O:
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	G = eC
	cd = ah
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = G | 2048
	if G != aU {
		goto aY
	}
	ce = cd
	cf = aU
aZ:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 == 5 {
		goto a0
	}
	aW = aV
a1:
	s = aW
	aX = base.B2i32(aW&31 != 26)
	aY = ce
	aZ = cf
	i = aj & ak
	goto P
aY:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if G == P {
		goto a2
	}
	at = P
a3:
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	eD = base.B2i32(G != P)
	if G != P {
		G = P
		cd = at
		goto aX
	}
	ce = at
	cf = eD
	goto aZ
a2:
	at = aU
	goto a3
a0:
	cg = aV & -16411
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	aW = cg
	goto a1
Q:
	if aX == 0 {
		goto a4
	}
a5:
	ch = c + 8
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = a0 | 134217728
	cj = base.B2i32(s&30 != 2)
	if s&30 != 2 {
		dk = s
		aM = ch
		dl = cj
		bF = ci
		dm = g
		dn = a0
		goto aD
	}
	Q = base.B2i32(s&16384 == 0)
	t = cj
	d = ci
	e = a0
	goto R
a4:
	eF = base.B2i32(s&127002 != 53274)
	if s&127002 != 53274 {
		aL = s
		bA = eF
		bB = aY
		bC = aZ
		bD = g
		bE = ai
		goto aB
	}
	goto a5
S:
	a1 = 0
	eI = m.G1
	if eI == 2 {
		goto a6
	}
	cl = a1
	cm = a1
a7:
	eP = m.G1
	if eP == 2 {
		goto a8
	}
	cn = a1
a9:
	eW = m.G1
	if eW == 0 {
		goto ba
	}
	au = cl
	av = cm
bb:
	eZ = m.G1
	if eZ == 0 {
		goto bc
	}
	aw = au
bd:
	e1 = m.G1
	cq = 0
	if base.B2i32(e1 == cq)|base.B2i32(cn == cq) != 0 {
		goto be
	}
	cr = aw
bf:
	a2 = cr
s:
	e4 = m.G1
	if e4 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cu = 1
	fe = m.G1
	if fe == cu {
		j = s
		k = Q
		l = t
		n = d
		o = i
		p = g
		q = e
		r = cu
		goto a
	}
	y = ct
	goto T
a6:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 8
	eM = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(ck)))
	eO = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cl = eN
	cm = eO
	goto a7
bh:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = 0
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aw
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = av
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 8
	ct = 0
	goto t
a8:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	cn = eV
	goto a9
ba:
	eX = m.G0
	co = eX - 16
	m.G0 = co
	eY = *(*int32)(unsafe.Add(a, _consts[35]))
	au = eY
	av = co
	goto bb
bc:
	if au == 0 {
		goto bi
	}
	e0 = *(*int32)(unsafe.Add(a, _consts[36]))
	if e0 == 0 {
		a2 = au
		goto s
	}
	m.StepsLeft = b - 1
	cp = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = cp
	aw = cp
	goto bd
bi:
	a2 = 28490368
	goto s
be:
	m.StepsLeft = b - 1
	e2 = Fn11147(m, aw)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		goto bh
	}
	cr = e2
	goto bf
bg:
	m.G0 = av + 16
	ct = a2
	goto t
U:
	fg = base.B2i32(y == 0)
	if y == 0 {
		a4 = fg
		goto g
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(y+72))))
	if cv != 0 {
		a4 = cv
		goto g
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(y+73))))
	if a3 != 0 {
		a4 = a3
		goto g
	}
	a6 = a3
	ax = c + 16
	goto m
g:
	a5 = a4
	goto V
W:
	m.StepsLeft = b - 1
	fi = Fn10626(m, c, y)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		j = y
		k = a5
		l = t
		n = d
		o = i
		p = g
		q = e
		r = 2
		goto a
	}
	cw = fi
	goto X
Y:
	cx = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	H = cx
	D = base.B2i32(cx == 0)
	goto Z
aa:
	cy = fl
	goto ab
ac:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(h == 3) != 0 {
		goto bj
	}
bk:
	fo = m.G1
	if fo == 0 {
		di = H
		Z = D
		aK = t
		aa = g
		goto az
	}
	goto ad
bj:
	m.StepsLeft = b - 1
	Fn10560(m, H)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		j = H
		k = D
		l = t
		n = d
		o = i
		p = g
		q = e
		r = 3
		goto a
	}
	goto bk
ae:
	I = 0
	fq = m.G1
	if fq == 2 {
		goto bl
	}
	a7 = c
	ay = I
	a8 = I
	cz = I
	cA = I
	cB = I
bm:
	fB = m.G1
	if fB == 2 {
		goto bn
	}
	cC = I
bo:
	fI = m.G1
	if fI == 0 {
		goto bp
	}
	az = ay
	ba = a8
	bb = cz
	bc = cA
	bd = cB
bq:
	fM = m.G1
	cF = 0
	if base.B2i32(fM == cF)|base.B2i32(cC == cF) != 0 {
		goto br
	}
	cH = az
bs:
	fP = m.G1
	if fP == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fZ = m.G1
	if fZ == 1 {
		j = H
		k = D
		l = t
		n = d
		o = i
		p = g
		q = e
		r = 4
		goto a
	}
	f = cI
	goto af
bl:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 24
	fu = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(J)))
	fw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(J)+20))
	a7 = fv
	ay = fw
	a8 = fx
	cz = fA
	cA = fy
	cB = fz
	goto bm
bu:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = bb
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 24
	cI = 0
	goto u
bn:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	cC = fH
	goto bo
bp:
	fJ = m.G0
	a9 = fJ - 16
	m.G0 = a9
	fK = *(*int32)(unsafe.Add(a, _consts[79]))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(fK+ay&524287*20+17))))
	m.StepsLeft = b - 1
	cD = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = cD
	if a8 != 0 {
		goto bv
	}
	cE = 53274
bw:
	az = ay & -1610612737
	ba = cE
	bb = cD
	bc = a9
	bd = fL<<2 + 12
	goto bq
bv:
	cE = 53530
	goto bw
br:
	cG = 1
	m.StepsLeft = b - 1
	fN = Fn5598(m, bb, a7, ba, az, cG, bd)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == cG {
		goto bu
	}
	cH = fN
	goto bs
bt:
	m.G0 = bc + 16
	cI = cH
	goto u
ag:
	m.StepsLeft = b - 1
	Fn10560(m, f)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		j = f
		k = D
		l = t
		n = d
		o = i
		p = g
		q = e
		r = 5
		goto a
	}
	goto ah
ai:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aA = base.B2i32(f3&64 == 0)
	goto aj
ak:
	be = 0
	f6 = m.G1
	if f6 == 2 {
		goto bx
	}
	cK = be
	cL = be
by:
	gd = m.G1
	if gd == 2 {
		goto bz
	}
	cM = be
bA:
	gk = m.G1
	if gk == 0 {
		goto bB
	}
	aB = cK
	aC = cL
bC:
	gn = m.G1
	if gn == 0 {
		goto bD
	}
	aD = aB
bE:
	gq = m.G1
	cP = 0
	if base.B2i32(gq == cP)|base.B2i32(cM == cP) != 0 {
		goto bF
	}
	cQ = aD
bG:
	bf = cQ
v:
	gt = m.G1
	if gt == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gD = m.G1
	if gD == 1 {
		j = f
		k = aA
		l = t
		n = d
		o = i
		p = g
		q = e
		r = 6
		goto a
	}
	z = cS
	goto al
bx:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 8
	ga = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(cJ)))
	gc = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	cK = gb
	cL = gc
	goto by
bI:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = 0
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aD
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = aC
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 8
	cS = 0
	goto w
bz:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	cM = gj
	goto bA
bB:
	gl = m.G0
	cN = gl - 16
	m.G0 = cN
	gm = *(*int32)(unsafe.Add(a, _consts[35]))
	aB = gm
	aC = cN
	goto bC
bD:
	if aB == 0 {
		goto bJ
	}
	gp = *(*int32)(unsafe.Add(a, _consts[36]))
	if gp == 0 {
		bf = aB
		goto v
	}
	m.StepsLeft = b - 1
	cO = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = cO
	aD = cO
	goto bE
bJ:
	bf = 28490368
	goto v
bF:
	m.StepsLeft = b - 1
	gr = Fn11147(m, aD)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		goto bI
	}
	cQ = gr
	goto bG
bH:
	m.G0 = aC + 16
	cS = bf
	goto w
am:
	gF = base.B2i32(z == 0)
	if z == 0 {
		bh = gF
		goto h
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(z+72))))
	if cT != 0 {
		bh = cT
		goto h
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(z+73))))
	if bg != 0 {
		bh = bg
		goto h
	}
	bj = bg
	A = c + 16
	goto n
h:
	bi = bh
	goto an
ao:
	m.StepsLeft = b - 1
	gH = Fn10626(m, c, z)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		j = f
		k = z
		l = bi
		n = d
		o = i
		p = g
		q = e
		r = 7
		goto a
	}
	cU = gH
	goto ap
aq:
	cV = A + 8
	gK = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = f
	R = base.B2i32(f == 0)
	w = gK
	goto ar
as:
	if R != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn5606(m, c, f)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		j = f
		k = A
		l = R
		n = d
		o = i
		p = w
		q = e
		r = 8
		goto a
	}
	goto f
av:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(A+12))) = cW
	if w == cW {
		bo = f
		goto x
	}
	cX = base.B2i32(f == w)
	if f == w {
		bo = cX
		goto x
	}
	bk = 0
	gP = m.G0
	bl = gP - 16
	m.G0 = bl
	cY = *(*int32)(unsafe.Add(a, _consts[37]))
	if cY == bk {
		goto bK
	}
	aE = cY
bL:
	if aE != 0 {
		goto bM
	}
bN:
	bn = aE
y:
	m.StepsLeft = b - 1
	gS = Fn5582(m, bn)
	a = m.M
	b = m.StepsLeft
	c0 = gS
bO:
	S = *(*int32)(unsafe.Add(a, uint32(w&-65536)))
	gU = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if gU != 0 {
		goto bP
	}
bQ:
	iH = *(*int64)(unsafe.Add(a, uint32(S+8)))
	gW = *(*int32)(unsafe.Add(a, uint32(S+4)))
	c1 = base.I32_wrap_i64(int64(uint64(iH*base.I64_extend_i32_u(w-gW)) >> 48))
	c2 = int32(1) << (uint(c1) % 32)
	c3 = S + int32(uint32(c1)>>3)&8188 + 1596
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if c2&c4 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4 & int32(int64(c2)^int64(int32(-1)))
	gX = *(*int32)(unsafe.Add(a, uint32(S+36)))
	c5 = gX + 512
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if c6 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6 - 1
i:
	m.G0 = bl + 16
	bo = cX
x:
	bp = bo
	goto aw
bR:
	gT = *(*int32)(unsafe.Add(a, uint32(aE+328)))
	c0 = gT
	goto bO
bK:
	m.StepsLeft = b - 1
	bm = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = bm
	if bm == 0 {
		bn = bk
		goto y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bm+28)))
	if cZ == 0 {
		bn = bk
		goto y
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(cZ+12)))
	aE = gQ
	goto bL
bM:
	gR = *(*int32)(unsafe.Add(a, _consts[47]))
	if gR == 0 {
		goto bR
	}
	goto bN
bP:
	gV = *(*int32)(unsafe.Add(a, uint32(S+36)))
	if gV != c0 {
		goto i
	}
	goto bQ
ax:
	T = 0
	gZ = m.G1
	if gZ == 2 {
		goto bS
	}
	bq = c
	V = A
	c7 = T
	c8 = T
	c9 = T
bT:
	g9 = m.G1
	if g9 == 2 {
		goto bU
	}
	aF = T
bV:
	hg = m.G1
	if hg == 0 {
		goto bW
	}
	E = c7
	br = c8
bX:
	hj = m.G1
	if hj == 0 {
		goto bY
	}
	bu = br
	aG = c9
	dc = T
bZ:
	hm = m.G1
	if hm == 0 {
		goto b0
	}
	aH = bu
	X = aG
b1:
	hn = m.G1
	dd = 0
	if base.B2i32(hn == dd)|base.B2i32(aF == dd) != 0 {
		goto b2
	}
	bv = aH
b3:
	hq = m.G1
	if hq == 0 {
		dg = bv
		dh = X
		goto b4
	}
	aI = bv
	de = X
b5:
	hr = m.G1
	if hr != 0 {
		goto b6
	}
	aJ = E + 15
b7:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(aF == 1) != 0 {
		goto b8
	}
b9:
	dg = aI
	dh = aJ
b4:
	hv = m.G1
	if hv == 0 {
		goto ca
	}
cb:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(aF == 2) != 0 {
		goto cc
	}
e:
	hA = m.G1
	if hA == 0 {
		goto cd
	}
z:
	hK = m.G1
	if hK == 1 {
		j = bp
		k = A
		l = R
		n = d
		o = i
		p = w
		q = e
		r = 9
		goto a
	}
	goto ay
bS:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 20
	g3 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(U)))
	g5 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	bq = g4
	V = g5
	c7 = g8
	c8 = g6
	c9 = g7
	goto bT
j:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = by
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bq
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = E
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 20
	goto z
bU:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	aF = hf
	goto bV
bW:
	hh = m.G0
	da = hh - 16
	m.G0 = da
	hi = *(*int32)(unsafe.Add(a, uint32(V+12)))
	E = da
	br = hi
	goto bX
bY:
	if br != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if W == 0 {
		goto e
	}
	hk = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+15)) = uint8(hk)
	if W&3 != 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(W)))
	if bs&31 != 26 {
		goto k
	}
	if bs&127002 == 53274 {
		goto k
	}
	if bs&131072 != 0 {
		goto ce
	}
	db = 1610612736
cf:
	bt = db
cg:
	bu = bt
	aG = W
	dc = base.B2i32(bt&67108864 == 0)
	goto bZ
k:
	hl = *(*int32)(unsafe.Add(a, uint32(W+8)))
	bt = hl
	goto cg
ce:
	db = 1879048193
	goto cf
b0:
	if dc != 0 {
		aI = bu
		de = aG
		goto b5
	}
	aH = aG + 12
	X = E + 15
	goto b1
b2:
	m.StepsLeft = b - 1
	ho = Fn9404(m, aH, 4942, X)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		bw = aH
		bx = X
		by = 0
		goto j
	}
	bv = ho
	goto b3
b6:
	aJ = de
	goto b7
b8:
	m.StepsLeft = b - 1
	ht = Fn9312(m, aI, 4943, aJ)
	a = m.M
	b = m.StepsLeft
	df = 1
	hu = m.G1
	if hu == df {
		bw = aI
		bx = aJ
		by = df
		goto j
	}
	goto b9
ca:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(E)+15)))
	if hw != 1 {
		goto e
	}
	goto cb
cc:
	m.StepsLeft = b - 1
	hy = Fn10617(m, bq, V)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		bw = dg
		bx = dh
		by = 2
		goto j
	}
	goto e
cd:
	m.G0 = E + 16
	goto z
aA:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L&31 != 26 {
		goto A
	}
	if L&127002 == 53274 {
		goto A
	}
	if e&268435456 != 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L & -131078
	ab = L
	ac = Z
	ad = aK
	ae = d
	af = aa
	ag = e
	goto d
A:
	bz = c + 8
	hM = *(*int32)(unsafe.Add(a, uint32(bz)))
	dj = hM & 1677197312
	*(*int32)(unsafe.Add(a, uint32(bz))) = dj | d&-1677197313
	ab = bz
	ac = Z
	ad = dj
	ae = d
	af = aa
	ag = e
	goto d
ch:
	*(*int32)(unsafe.Add(a, uint32(c))) = L | 131072
	ab = L
	ac = Z
	ad = aK
	ae = d
	af = aa
	ag = e
	goto d
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	ab = aL
	ac = bA
	ad = bB
	ae = bC
	af = bD
	ag = bE
	goto d
aE:
	hP = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bF&-1677197313 | hP&1677197312
	goto aF
aG:
	hR = *(*int32)(unsafe.Add(a, _consts[37]))
	if base.B2i32(hR == 0)&i != 0 {
		goto ci
	}
cj:
	bH = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bH == 0 {
		goto b
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if hX&8223 != 8194 {
		goto b
	}
	dq = bH
	goto aH
ci:
	B = *(*int32)(unsafe.Add(a, _consts[38]))
	hS = *(*int32)(unsafe.Add(a, uint32(B+184)))
	do = *(*int32)(unsafe.Add(a, uint32(B+44)))
	if hS != do {
		goto B
	}
	hT = *(*int32)(unsafe.Add(a, uint32(B+188)))
	hU = *(*int32)(unsafe.Add(a, uint32(B+48)))
	if hT != hU {
		goto B
	}
	m.StepsLeft = b - 1
	Fn10052(m, B, do)
	a = m.M
	b = m.StepsLeft
B:
	bG = B + 48
	hV = *(*int32)(unsafe.Add(a, uint32(bG)))
	dp = hV - 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = dp
	*(*int32)(unsafe.Add(a, uint32(F+12))) = dp
	hW = *(*int32)(unsafe.Add(a, uint32(bG)))
	if hW == 0 {
		goto ck
	}
cl:
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(B+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, B+40)
	a = m.M
	b = m.StepsLeft
	goto cl
aI:
	dr = 0
	hZ = m.G1
	if hZ == 2 {
		goto cm
	}
	ds = dr
cn:
	h6 = m.G1
	if h6 == 2 {
		goto co
	}
	dt = dr
cp:
	id = m.G1
	if id == 0 {
		goto cq
	}
	dv = ds
cr:
	bJ = c
	bK = dv
	bI = bJ
	C = bK
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = m.G1
	ig = m.G1
	if ig != 0 {
		goto ct
	}
	ih = *(*int32)(unsafe.Add(a, uint32(C)))
	if ih&10240 != 8192 {
		goto c
	}
	ii = *(*int32)(unsafe.Add(a, uint32(C+68)))
	if ii != bI {
		goto c
	}
	dw = C & 3
cu:
	if dw != 0 {
		goto cv
	}
	dx = 1
cw:
	bL = 0
	ij = m.G1
	if base.B2i32(ij == bL)|base.B2i32(dt == bL) != 0 {
		goto cx
	}
	dy = bL
cy:
	if dy != 0 {
		goto cz
	}
cA:
	il = m.G1
	if il == 0 {
		goto cB
	}
c:
	iw = m.G1
	if iw == 1 {
		j = dq
		k = ac
		l = ad
		n = ae
		o = i
		p = af
		q = ag
		r = 10
		goto a
	}
	goto b
cm:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 4
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	ds = h5
	goto cn
cC:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = 0
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	dA = 4
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + dA
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = C
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + dA
	goto c
co:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	dt = ic
	goto cp
cq:
	du = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if du == 0 {
		goto c
	}
	dv = du
	goto cr
ct:
	dw = bI
	goto cu
cv:
	dx = ie
	goto cw
cx:
	dy = dx
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn10560(m, C)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		goto cC
	}
	goto cA
cB:
	dz = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if dz != 0 {
		bJ = C
		bK = dz
		bI = bJ
		C = bK
		goto cs
	}
	goto c
aJ:
	m.G0 = F + 16
	goto aK
}
func Fn10653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, bF, bG, bH, bI, bJ, u, bK, bL, bM, bN, bO, d, n, o, p int32
	var aX, bP, bQ, bR, bS, bT, bU, bV, e, bW, bX, aY, b, ai, bY, aZ int32
	var a0, a1, bZ, G, a2, aj, H, q, b0, I, b1, a3, a4, b2, b3, b4 int32
	var b5, b6, J, b7, b8, b9, ca, ak, al, K, a5, cb, cc, cd, ce, cf int32
	var cg, ch, a6, ci, cj, v, am, an, ck, a7, ao, cl, cm, a8, cn, co int32
	var cp, cq, cr, cs, ct, L, cu, cv, cw, a9, cx, ba, cy, w, cz, N int32
	var cA, cB, bb, cC, bc, cD, l, ap, aq, cE, ar, cF, cG, as, bd, be int32
	var at, O, r, cH, P, cI, bf, cJ, cK, cL, cM, cN, au, cO, cP, cQ int32
	var x, av, bg, cR, cS, cT, cU, cV, cW, cX, aw, cY, cZ, s, ax, ay int32
	var c0, bh, bi, c1, c2, az, c3, aA, c4, c5, aB, c6, bj, c7, c8, c9 int32
	var bk, bl, da, db, dc, dd, de, df, aC, dg, dh, di, dj, dk, y, dl int32
	var Q, dm, dn, do, bm, dp, R, S, T, dq, dr, ds, j, dt, aD, aE int32
	var bn, du, aF, z, U, t, dv, V, dw, bo, dx, dy, dz, dA, dB, W int32
	var dC, dD, dE, dF, aG, aH, X, bp, dG, dH, dI, dJ, dK, dL, dM, bq int32
	var dN, dO, A, aI, aJ, dP, br, aK, dQ, dR, bs, dS, dT, dU, dV, dW int32
	var dX, dY, Y, dZ, d0, d1, bt, d2, bu, d3, aL, aM, d4, Z, d5, d6 int32
	var d7, bv, d8, aa, ab, ac, d9, ea, eb, k, ec, aN, aO, bw, ed, aP int32
	var B, ad, C, ee, ae, ef, bx, eg, eh, ei, ej, ek, af, el, em, en int32
	var eo, aQ, aR, ag, by, ep, eq, er, es, et, eu, ev, bz, ew, ex, D int32
	var aS, aT, ey, bA, aU, ez, eA, bB, eB, eC, eD, eE, eF, eG, eH, ah int32
	var eI, eJ, eK, bC, eL, bD, eM, aV, bE, eN, aW, eO, eP, eQ, eR, f int32
	var g, h, i, eS, eT, eU, eV, eW, eX, E, eY, eZ, e0 int32
	_ = eP
	F = 0
	bF = m.G1
	if bF == 2 {
		goto j
	}
	d = l0
	n = l1
	o = l2
	p = l3
	aX = F
k:
	bP = m.G1
	if bP == 2 {
		goto l
	}
	e = F
m:
	bW = m.G1
	if bW == 0 {
		goto n
	}
	b = aX
	ai = F
o:
	bY = m.G1
	if bY == 0 {
		goto p
	}
	a0 = F
	a1 = ai
q:
	bZ = m.G1
	if bZ == 0 {
		goto r
	}
	aj = d
	H = n
	q = p
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	I = aj
u:
	b1 = m.G1
	a3 = 0
	if base.B2i32(b1 == a3)|base.B2i32(e == a3) != 0 {
		goto v
	}
	ba = I
w:
	cy = m.G1
	if cy == 0 {
		goto a
	}
	w = ba
x:
	cz = m.G1
	if cz == 0 {
		goto y
	}
	N = H
z:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	bc = w
B:
	cD = m.G1
	if cD == 0 {
		goto a
	}
	l = bc
	ap = N
	aq = q
C:
	cE = m.G1
	if cE == 0 {
		goto D
	}
	at = l
	O = ap
	r = aq
E:
	cH = m.G1
	if cH == 0 {
		goto F
	}
	P = at
G:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
I:
	dk = m.G1
	if dk == 0 {
		goto a
	}
	y = P
J:
	dl = m.G1
	if dl == 0 {
		goto K
	}
	Q = O
L:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
	bm = y
N:
	dp = m.G1
	if dp == 0 {
		goto a
	}
	R = bm
	S = Q
	T = r
O:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
	j = R
Q:
	dt = m.G1
	if dt == 0 {
		goto R
	}
	z = j
	U = S
	t = T
S:
	dv = m.G1
	if dv == 0 {
		goto T
	}
	V = U
U:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
	bu = z
W:
	d3 = m.G1
	if d3 == 0 {
		goto a
	}
	aL = bu
	aM = V
X:
	d4 = m.G1
	if d4 == 0 {
		goto Y
	}
	Z = aL
Z:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
	bv = Z
ab:
	d8 = m.G1
	if d8 == 0 {
		goto a
	}
	aa = bv
	ab = aM
	ac = t
ac:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
	k = aa
ae:
	ec = m.G1
	if ec == 0 {
		goto af
	}
	B = k
	ad = ab
	C = ac
ag:
	ee = m.G1
	if ee == 0 {
		goto ah
	}
	ae = ad
ai:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(e == 8) != 0 {
		goto aj
	}
	bD = B
ak:
	eM = m.G1
	if eM == 0 {
		goto a
	}
	aV = bD
	bE = ae
al:
	eN = m.G1
	if eN == 0 {
		goto am
	}
	aW = aV
an:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(e == 9) != 0 {
		goto ao
	}
a:
	eR = m.G1
	if eR == 0 {
		goto ap
	}
aq:
	m.StepsLeft = c
	return
j:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	bL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d = bK
	n = bL
	o = bM
	p = bN
	aX = bO
	goto k
b:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = i
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = b
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 20
	m.StepsLeft = c
	return
l:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	e = bV
	goto m
n:
	bX = m.G0
	aY = bX - 32
	m.G0 = aY
	b = aY
	ai = base.B2i32(d == 0)
	goto o
p:
	if ai != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = aZ&31 - 1
	a1 = aZ
	goto q
r:
	switch a0 {
	case 0:
		l = d
		ap = n
		aq = p
		goto C
	case 1, 2:
		R = d
		S = n
		T = p
		goto O
	default:
		aa = d
		ab = n
		ac = p
		goto ac
	case 25:
	}
	if a1&127007 != 53274 {
		goto a
	}
	G = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(G)
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	a2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aj = a2
	H = base.B2i32(a2&67108864 == G)
	q = d + 12
	goto s
t:
	if H != 0 {
		w = aj
		goto x
	}
	I = b + 4
	goto u
v:
	a4 = 0
	b2 = m.G1
	if b2 == 2 {
		goto ar
	}
	ak = q
	al = 4946
	K = I
	a5 = a4
as:
	cb = m.G1
	if cb == 2 {
		goto at
	}
	a6 = a4
au:
	ci = m.G1
	if ci == 0 {
		goto av
	}
	am = al
	an = a5
aw:
	ck = m.G1
	a7 = 0
	if base.B2i32(ck == a7)|base.B2i32(a6 == a7) != 0 {
		goto ax
	}
	a8 = K
ay:
	cn = m.G1
	if cn == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cx = m.G1
	if cx == 1 {
		f = I
		g = H
		h = q
		i = 0
		goto b
	}
	ba = a9
	goto w
ar:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 16
	b6 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	b8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ak = b7
	al = b8
	K = b9
	a5 = ca
	goto as
aA:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = ao
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ak
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = an
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	a9 = 0
	goto e
at:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	a6 = ch
	goto au
av:
	cj = m.G0
	v = cj - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = al
	am = v + 8
	an = v
	goto aw
ax:
	ao = 0
	m.StepsLeft = c - 1
	cl = Fn9403(m, ak, 4430, ao, am, ao)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto aA
	}
	a8 = cl
	goto ay
az:
	m.G0 = an + 16
	a9 = a8
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	N = b + 4
	goto z
A:
	m.StepsLeft = c - 1
	cB = Fn9312(m, w, 4947, N)
	a = m.M
	c = m.StepsLeft
	bb = 1
	cC = m.G1
	if cC == bb {
		f = w
		g = N
		h = q
		i = bb
		goto b
	}
	bc = cB
	goto B
D:
	ar = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(ar)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l+11))))
	if cF&96 != 0 {
		goto aB
	}
	as = l
aC:
	if as != 0 {
		goto aD
	}
	bd = 0
aE:
	be = *(*int32)(unsafe.Add(a, uint32(l+8)))
	at = be
	O = base.B2i32(be&67108864 == 0)
	r = bd
	goto E
aB:
	cG = *(*int32)(unsafe.Add(a, uint32(l+12)))
	as = cG
	goto aC
aD:
	bd = as + 12
	goto aE
F:
	if O != 0 {
		y = at
		goto J
	}
	P = b + 4
	goto G
H:
	bf = 0
	cJ = m.G1
	if cJ == 2 {
		goto aF
	}
	x = r
	av = 4946
	bg = bf
aG:
	cR = m.G1
	if cR == 2 {
		goto aH
	}
	aw = bf
aI:
	cY = m.G1
	if cY == 0 {
		goto aJ
	}
	ax = av
	ay = bg
aK:
	c0 = m.G1
	bh = 0
	if base.B2i32(c0 == bh)|base.B2i32(aw == bh) != 0 {
		goto aL
	}
	az = x
aM:
	c3 = m.G1
	if c3 != 0 {
		goto aN
	}
	aA = base.B2i32(az == 0)
aO:
	c4 = m.G1
	if c4 == 0 {
		goto aP
	}
	aB = aA
aQ:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(aw == 1) != 0 {
		goto aR
	}
aS:
	c8 = m.G1
	if c8 == 0 {
		goto aT
	}
aU:
	c9 = m.G1
	if c9 == 0 {
		goto aV
	}
f:
	dj = m.G1
	if dj == 1 {
		f = P
		g = O
		h = r
		i = 2
		goto b
	}
	goto I
aF:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 12
	cN = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(au)))
	cP = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(au)+8))
	x = cO
	av = cP
	bg = cQ
	goto aG
g:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bl
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bk
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = ay
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 12
	goto f
aH:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aw = cX
	goto aI
aJ:
	cZ = m.G0
	s = cZ - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = x
	ax = s + 4
	ay = s
	goto aK
aL:
	bi = 0
	m.StepsLeft = c - 1
	c1 = Fn9406(m, x, 2887, ax, bi)
	a = m.M
	c = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		bk = x
		bl = bi
		goto g
	}
	az = c1
	goto aM
aN:
	aA = az
	goto aO
aP:
	if aA != 0 {
		goto aU
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[62]))
	aB = c5
	goto aQ
aR:
	m.StepsLeft = c - 1
	Fn5036(m, aB, 25231493, 0)
	a = m.M
	c = m.StepsLeft
	bj = 1
	c7 = m.G1
	if c7 == bj {
		bk = aB
		bl = bj
		goto g
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.G0 = ay + 16
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	Q = b + 4
	goto L
M:
	m.StepsLeft = c - 1
	dn = Fn9312(m, y, 4947, Q)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == 1 {
		f = y
		g = Q
		h = r
		i = 3
		goto b
	}
	bm = dn
	goto N
P:
	m.StepsLeft = c - 1
	dr = Fn10629(m, R)
	a = m.M
	c = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		f = R
		g = S
		h = T
		i = 4
		goto b
	}
	j = dr
	goto Q
R:
	if j == 0 {
		goto a
	}
	aD = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(aD)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if j&3 != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if aE&31 != 26 {
		goto c
	}
	if aE&127002 == 53274 {
		goto c
	}
	if aE&131072 != 0 {
		goto aW
	}
	bn = 1610612736
aX:
	aF = bn
aY:
	z = j + 12
	U = base.B2i32(aF&67108864 == 0)
	t = aF
	goto S
c:
	du = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aF = du
	goto aY
aW:
	bn = 1879048193
	goto aX
T:
	if U != 0 {
		aL = z
		aM = U
		goto X
	}
	V = b + 4
	goto U
V:
	bo = 0
	dx = m.G1
	if dx == 2 {
		goto aZ
	}
	aG = z
	aH = 4946
	X = V
	bp = bo
a0:
	dG = m.G1
	if dG == 2 {
		goto a1
	}
	bq = bo
a2:
	dN = m.G1
	if dN == 0 {
		goto a3
	}
	aI = aH
	aJ = bp
a4:
	dP = m.G1
	br = 0
	if base.B2i32(dP == br)|base.B2i32(bq == br) != 0 {
		goto a5
	}
	bs = X
a6:
	dS = m.G1
	if dS == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d2 = m.G1
	if d2 == 1 {
		f = z
		g = V
		h = t
		i = 5
		goto b
	}
	bu = bt
	goto W
aZ:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 16
	dB = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(W)))
	dD = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aG = dC
	aH = dD
	X = dE
	bp = dF
	goto a0
a8:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = aK
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aJ
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 16
	bt = 0
	goto h
a1:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bq = dM
	goto a2
a3:
	dO = m.G0
	A = dO - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aH
	aI = A + 8
	aJ = A
	goto a4
a5:
	aK = 0
	m.StepsLeft = c - 1
	dQ = Fn9403(m, aG, 4430, aK, aI, aK)
	a = m.M
	c = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto a8
	}
	bs = dQ
	goto a6
a7:
	m.G0 = aJ + 16
	bt = bs
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	Z = b + 4
	goto Z
aa:
	m.StepsLeft = c - 1
	d6 = Fn9312(m, t, 4947, Z)
	a = m.M
	c = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		f = Z
		g = aM
		h = t
		i = 6
		goto b
	}
	bv = d6
	goto ab
ad:
	m.StepsLeft = c - 1
	ea = Fn10629(m, aa)
	a = m.M
	c = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		f = aa
		g = ab
		h = ac
		i = 7
		goto b
	}
	k = ea
	goto ae
af:
	if k == 0 {
		goto a
	}
	aN = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(aN)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if k&3 != 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if aO&31 != 26 {
		goto d
	}
	if aO&127002 == 53274 {
		goto d
	}
	if aO&131072 != 0 {
		goto a9
	}
	bw = 1610612736
ba:
	aP = bw
bb:
	B = k + 12
	ad = base.B2i32(aP&67108864 == 0)
	C = aP
	goto ag
d:
	ed = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aP = ed
	goto bb
a9:
	bw = 1879048193
	goto ba
ah:
	if ad != 0 {
		aV = B
		bE = ad
		goto al
	}
	ae = b + 4
	goto ai
aj:
	bx = 0
	eg = m.G1
	if eg == 2 {
		goto bc
	}
	aQ = B
	aR = 4946
	ag = ae
	by = bx
bd:
	ep = m.G1
	if ep == 2 {
		goto be
	}
	bz = bx
bf:
	ew = m.G1
	if ew == 0 {
		goto bg
	}
	aS = aR
	aT = by
bh:
	ey = m.G1
	bA = 0
	if base.B2i32(ey == bA)|base.B2i32(bz == bA) != 0 {
		goto bi
	}
	bB = ag
bj:
	eB = m.G1
	if eB == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eL = m.G1
	if eL == 1 {
		f = B
		g = ae
		h = C
		i = 8
		goto b
	}
	bD = bC
	goto ak
bc:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 16
	ek = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	em = *(*int32)(unsafe.Add(a, uint32(af)+4))
	en = *(*int32)(unsafe.Add(a, uint32(af)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aQ = el
	aR = em
	ag = en
	by = eo
	goto bd
bl:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = aU
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aQ
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aT
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 16
	bC = 0
	goto i
be:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bz = ev
	goto bf
bg:
	ex = m.G0
	D = ex - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aR
	aS = D + 8
	aT = D
	goto bh
bi:
	aU = 0
	m.StepsLeft = c - 1
	ez = Fn9403(m, aQ, 4430, aU, aS, aU)
	a = m.M
	c = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto bl
	}
	bB = ez
	goto bj
bk:
	m.G0 = aT + 16
	bC = bB
	goto i
am:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	aW = b + 4
	goto an
ao:
	m.StepsLeft = c - 1
	eP = Fn9312(m, C, 4947, aW)
	a = m.M
	c = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		f = aW
		g = bE
		h = C
		i = 9
		goto b
	}
	goto a
ap:
	m.G0 = b + 32
	goto aq
}
func Fn12074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, a9, ba, bb, bc, bd, g, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, F, d, z, e, I, K, aF, aG, aH, aI, aJ, aK int32
	var T, br, bs, bt, bu, bv, bw, bx, j, by, bz, ax, bA, aL, aM, aN int32
	var c, U, L, N, n, O, bB, aO, bC, bD, bE, h, bF, bG, bH, V int32
	var W, X, Y, bI, aP, bJ, P, G, H, y, bK, bL, bM, Z, bN, bO int32
	var aa, bP, Q, aQ, bQ, aR, bR, bS, ab, ac, ad, ae, bT, bU, af, D int32
	var k, l, bV, aS, bW, bX, aT, bY, ag, bZ, b0, b1, aU, b2, ah, A int32
	var b3, E, ay, ai, b4, b5, b6, aj, b7, b8, b9, ca, B, ak, cb, cc int32
	var cd, ce, aV, aW, aX, aY, al, cf, cg, ch, aZ, a0, a1, az, R, S int32
	var ci, am, cj, a2, ck, cl, an, cm, ao, ap, cn, a3, co, cp, aq, J int32
	var ar, as, at, au, av, cq, aA, aB, cr, cs, ct, cu, cv, cw, o, p int32
	var q, r, s, t, u, v, w, cx, cy, cz, cA, cB, cC, i, cD, cE int32
	var cF int32
	var cG, f, a4, aC, cH, aw, a5, aD, a6, a7, aE, a8, x int64
	C = 0
	a9 = m.G1
	if a9 == 2 {
		goto f
	}
	F = l0
	d = l1
	z = l2
	e = l3
	I = l4
	K = l5
	aF = C
	aG = C
	aH = C
	aI = C
	aJ = C
	aK = C
	f = 0
	T = C
g:
	br = m.G1
	if br == 2 {
		goto h
	}
	j = C
i:
	by = m.G1
	if by == 0 {
		goto j
	}
	c = aF
	U = aG
	L = aH
	N = aI
	n = aJ
	O = aK
k:
	bB = m.G1
	aO = 0
	if base.B2i32(bB == aO)|base.B2i32(j == aO) != 0 {
		goto l
	}
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	h = U
o:
	bF = m.G1
	if bF == 0 {
		goto p
	}
	V = L
	W = N
	X = O
	Y = T
q:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
s:
	P = V
	G = W
	H = X
	y = Y
t:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
v:
	bM = m.G1
	if bM != 0 {
		goto w
	}
	Z = base.B2i32(z != 2)
x:
	bN = m.G1
	if bN == 0 {
		goto y
	}
	aa = Z
z:
	bP = m.G1
	if bP == 0 {
		goto A
	}
	ab = aa
	ac = P
	ad = G
	ae = H
B:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	af = ab
	D = ac
	k = ad
	l = ae
b:
	bV = m.G1
	if bV == 0 {
		goto E
	}
	ag = af
F:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
H:
	b1 = m.G1
	if b1 == 0 {
		goto I
	}
	ah = ag
	A = h
J:
	b3 = m.G1
	if b3 == 0 {
		goto K
	}
	E = D
L:
	ay = ah
	ai = n
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(j == 5) != 0 {
		goto N
	}
O:
	b6 = m.G1
	if b6 != 0 {
		goto P
	}
	aj = c + 16
Q:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(j == 6) != 0 {
		goto R
	}
S:
	b9 = m.G1
	if b9 == 0 {
		goto T
	}
	B = aj
	ak = ai
U:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(j == 7) != 0 {
		goto V
	}
W:
	cd = m.G1
	if cd == 0 {
		goto X
	}
	al = ak
Y:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(j == 8) != 0 {
		goto Z
	}
aa:
	ch = m.G1
	if ch == 0 {
		goto ab
	}
	a1 = B
ac:
	az = a1
	R = E
	S = al
e:
	ci = m.G1
	if ci != 0 {
		goto ad
	}
	am = c + 24
ae:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(j == 9) != 0 {
		goto af
	}
	an = am
ag:
	cm = m.G1
	if cm == 0 {
		goto ah
	}
	ao = an
	ap = e
	aC = f
ai:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(j == 10) != 0 {
		goto aj
	}
ak:
	cp = m.G1
	if cp == 0 {
		goto al
	}
	aq = ao
	J = ap
	ar = A
	as = R
	at = k
	au = S
	av = l
	aw = aC
c:
	cq = m.G1
	if cq == 0 {
		goto am
	}
	aA = aq
	aB = ar
	aD = aw
an:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(j == 11) != 0 {
		goto ao
	}
ap:
	ct = m.G1
	if ct == 0 {
		goto aq
	}
	a7 = aD
ar:
	aE = a7
as:
	cu = m.G1
	if cu == 0 {
		goto at
	}
	a8 = aE
au:
	cv = m.G1
	if cv == 0 {
		goto av
	}
d:
	cw = m.G1
	if cw == 0 {
		goto aw
	}
ax:
	m.StepsLeft = b
	return
f:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 60
	bd = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cG = *(*int64)(unsafe.Add(a, uint32(g)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = be
	d = bq
	z = bf
	e = bg
	I = bh
	K = bi
	aF = bj
	aG = bk
	aH = bl
	aI = bm
	aJ = bn
	aK = bo
	f = cG
	T = bp
	goto g
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = w
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = u
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = v
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 60
	m.StepsLeft = b
	return
h:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	j = bx
	goto i
j:
	bz = m.G0
	ax = bz - 48
	m.G0 = ax
	if z != 2 {
		goto ay
	}
	aL = 1
az:
	if z == 18 {
		goto aA
	}
	aM = base.B2i32(uint32(z) < 6)
aB:
	aN = K + 1
	c = ax
	U = ax + 40
	L = aL
	N = I&4 | aM
	n = aN
	O = aN & 65535
	goto k
ay:
	bA = *(*int32)(unsafe.Add(a, uint32(d+196)))
	aL = base.B2i32(bA != 165)
	goto az
aA:
	aM = I & 1
	goto aB
l:
	m.StepsLeft = b - 1
	Fn12150(m, U, d, e, N, 94, O)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		o = z
		p = e
		q = U
		r = L
		s = N
		t = n
		u = O
		x = f
		v = T
		w = 0
		goto a
	}
	goto m
n:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = bE
	goto o
p:
	if L != 0 {
		P = L
		G = N
		H = O
		y = T
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(h+12)))
	V = d + 4
	W = d + 276
	X = bG
	Y = bH
	goto q
r:
	m.StepsLeft = b - 1
	Fn11631(m, V, W, X, Y, 288)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bJ = m.G1
	if bJ == aP {
		o = z
		p = e
		q = h
		r = V
		s = W
		t = n
		u = X
		x = f
		v = Y
		w = aP
		goto a
	}
	goto s
u:
	m.StepsLeft = b - 1
	Fn12165(m, d, h)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		o = z
		p = e
		q = h
		r = P
		s = G
		t = n
		u = H
		x = f
		v = y
		w = 2
		goto a
	}
	goto v
w:
	Z = z
	goto x
y:
	if Z != 0 {
		aq = Z
		J = e
		ar = h
		as = P
		at = G
		au = n
		av = H
		aw = f
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d+196)))
	aa = base.B2i32(bO != 3)
	goto z
A:
	if aa != 0 {
		af = aa
		D = P
		k = G
		l = H
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aQ = base.B2i32(6 < uint32(Q))
	if 6 < uint32(Q) {
		af = Q
		D = aQ
		k = G
		l = H
		goto b
	}
	bQ = base.B2i32(int32(1)<<(uint(Q)%32)&88 == 0)
	if int32(1)<<(uint(Q)%32)&88 == 0 {
		af = bQ
		D = aQ
		k = G
		l = H
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+200)))
	bR = *(*int32)(unsafe.Add(a, uint32(d+172)))
	bS = *(*int32)(unsafe.Add(a, uint32(d+204)))
	ab = bS - aR
	ac = d + 4
	ad = d + 276
	ae = aR - bR
	goto B
C:
	m.StepsLeft = b - 1
	Fn11631(m, ac, ad, ae, ab, 146)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		o = ab
		p = e
		q = h
		r = ac
		s = ad
		t = n
		u = ae
		x = f
		v = y
		w = 3
		goto a
	}
	goto D
E:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bW = base.B2i32(aS == 4)
	if aS == 4 {
		aq = bW
		J = e
		ar = h
		as = D
		at = k
		au = n
		av = l
		aw = f
		goto c
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if bX != 140 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	ag = c + 24
	goto F
aC:
	aT = *(*int32)(unsafe.Add(a, uint32(d+196)))
	bY = base.B2i32(aT != 3)
	if aT != 3 {
		aq = bY
		J = e
		ar = h
		as = D
		at = k
		au = n
		av = l
		aw = f
		goto c
	}
	goto aD
G:
	m.StepsLeft = b - 1
	Fn12106(m, d, ag, h)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		o = ag
		p = e
		q = h
		r = D
		s = k
		t = n
		u = l
		x = f
		v = y
		w = 4
		goto a
	}
	goto H
I:
	aU = d + 196
	b2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	ah = base.B2i32(b2 != 3)
	A = aU
	goto J
K:
	if ah != 0 {
		az = ah
		R = D
		S = n
		goto e
	}
	E = n & 65535
	goto L
N:
	m.StepsLeft = b - 1
	Fn11936(m, d)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		o = ay
		p = e
		q = A
		r = E
		s = k
		t = ai
		u = l
		x = f
		v = y
		w = 5
		goto a
	}
	goto O
P:
	aj = ay
	goto Q
R:
	m.StepsLeft = b - 1
	Fn12150(m, aj, d, e, 0, 25, E)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		o = aj
		p = e
		q = A
		r = E
		s = k
		t = ai
		u = l
		x = f
		v = y
		w = 6
		goto a
	}
	goto S
T:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = ca
	ak = c + 24
	goto U
V:
	m.StepsLeft = b - 1
	Fn12106(m, d, ak, B)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		o = B
		p = e
		q = A
		r = E
		s = k
		t = ak
		u = l
		x = f
		v = y
		w = 7
		goto a
	}
	goto W
X:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	aV = base.B2i32(ce != 51)
	if aV == 0 {
		goto aE
	}
	aY = aV
aF:
	al = aY
	goto Y
aE:
	aW = *(*int32)(unsafe.Add(a, uint32(B+16)))
	aX = base.B2i32(aW == 0)
	if aW == 0 {
		az = B
		R = E
		S = aX
		goto e
	}
	aY = aX
	goto aF
Z:
	m.StepsLeft = b - 1
	Fn12165(m, d, B)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		o = B
		p = e
		q = A
		r = E
		s = k
		t = al
		u = l
		x = f
		v = y
		w = 8
		goto a
	}
	goto aa
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	a0 = base.B2i32(aZ == 3)
	if aZ == 3 {
		ay = a0
		ai = al
		goto M
	}
	a1 = a0
	goto ac
ad:
	am = az
	goto ae
af:
	a2 = 0
	m.StepsLeft = b - 1
	ck = Fn12107(m, d, a2, am, a2)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		o = am
		p = e
		q = A
		r = R
		s = k
		t = S
		u = l
		x = f
		v = y
		w = 9
		goto a
	}
	an = ck
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = an
	if e == 17 {
		a4 = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = a4
		ao = c + 24
		ap = c + 8
		aC = a4
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(F))) = an
	goto d
aj:
	a3 = 1
	m.StepsLeft = b - 1
	Fn12079(m, ao, d, ap, a3, I, K)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == a3 {
		o = ao
		p = ap
		q = A
		r = R
		s = k
		t = S
		u = l
		x = aC
		v = y
		w = 10
		goto a
	}
	goto ak
al:
	cH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aE = cH
	goto as
am:
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c))) = a5
	aA = c + 24
	aB = base.B2i32(J == 17)
	aD = a5
	goto an
ao:
	m.StepsLeft = b - 1
	Fn12079(m, aA, d, c, aB, I, K)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		o = aA
		p = J
		q = aB
		r = as
		s = at
		t = au
		u = av
		x = aD
		v = y
		w = 11
		goto a
	}
	goto ap
aq:
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if J != 17 {
		a8 = a6
		goto au
	}
	a7 = a6
	goto ar
at:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 9
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(aE)
	goto d
av:
	*(*int64)(unsafe.Add(a, uint32(F))) = a8
	goto d
aw:
	m.G0 = c + 48
	goto ax
}
func Fn12090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, bL, bM, bN, bO, bP, g, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, e, k, b, a0, a1, ay, R, S, T, U, V, W int32
	var X, b3, b4, b5, b6, b7, b8, b9, l, ca, a2, a3, c, az, cb, a4 int32
	var a5, cc, cd, J, ce, Y, cf, cg, ch, Z, aa, ab, ac, ci, a6, cj int32
	var a7, a8, a9, ba, ck, cl, aA, bb, cm, bc, bd, cn, be, co, ad, ae int32
	var af, ag, ah, o, p, q, r, cp, ai, cq, cr, f, cs, bf, bg, ct int32
	var bh, aB, n, K, s, cu, bi, cv, cw, cx, cy, t, cz, aC, bj, bk int32
	var cA, bl, bm, bn, bo, cB, Q, L, aj, aD, cC, bp, cD, ak, al, cE int32
	var cF, cG, bq, cH, br, cI, cJ, am, an, ao, ap, cK, aE, cL, cM, cN int32
	var cO, cP, N, cQ, cR, cS, cT, cU, cV, aq, aF, aG, aH, aI, bs, cW int32
	var cX, cY, cZ, c0, c1, c2, bt, c3, bu, u, bv, c4, c5, aJ, bw, bx int32
	var ar, c6, by, c7, c8, bz, v, c9, da, db, dc, dd, de, df, dg, O int32
	var dh, di, dj, bA, dk, bB, aK, aL, aM, aN, dl, dm, as, at, au, dn int32
	var bC, do, dp, dq, dr, ds, av, dt, du, dv, dw, aw, aO, aP, aQ, dx int32
	var dy, dz, dA, dB, dC, dD, dE, bD, dF, dG, bE, dH, dI, dJ, dK, dL int32
	var dM, dN, ax, dO, dP, dQ, bF, dR, aR, dS, aS, aT, aU, aV, aW, aX int32
	var aY, dT, bG, dU, dV, dW, dX, dY, dZ, d0, bH, d1, d2, d3, d4, d5 int32
	var d6, d7, bI, d8, d9, P, aZ, ea, bJ, eb, ec, ed, ee, ef, eg, eh int32
	var ei, bK, ej, ek, el, em, en, eo, ep, w, x, y, z, A, B, C int32
	var D, E, F, G, H, I, eq, er, es, et, eu, ev, h, ew, ex, ey int32
	var i, ez, eA, eB, eC, eD, eE int64
	_ = eb
	j = 0
	bL = m.G1
	if bL == 2 {
		goto g
	}
	e = l0
	k = l1
	b = l2
	a0 = j
	a1 = j
	ay = j
	R = j
	S = j
	T = j
	U = j
	V = j
	W = j
	X = j
h:
	b3 = m.G1
	if b3 == 2 {
		goto i
	}
	l = j
j:
	ca = m.G1
	if ca == 0 {
		goto k
	}
	c = a0
	az = a1
l:
	cb = m.G1
	a4 = 0
	if base.B2i32(cb == a4)|base.B2i32(l == a4) != 0 {
		goto m
	}
	J = ay
n:
	ce = m.G1
	if ce != 0 {
		goto o
	}
	Y = base.B2i32(J == 0)
p:
	cf = m.G1
	if cf == 0 {
		goto q
	}
	Z = Y
	aa = J
	ab = R
	ac = S
r:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	a7 = Z
	a8 = aa
	a9 = ab
	ba = ac
u:
	ck = m.G1
	if ck == 0 {
		goto v
	}
	ad = a7
	ae = a8
	af = a9
	ag = ba
	ah = T
	o = U
	p = V
	q = W
	r = X
w:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
	f = ae
y:
	cs = m.G1
	if cs == 0 {
		goto z
	}
	aB = ad
	n = af
	K = ag
	s = ah
A:
	cu = m.G1
	if cu == 0 {
		goto B
	}
	Q = k
	L = aB
	aj = n
	aD = K
C:
	cC = m.G1
	if cC == 0 {
		goto D
	}
	ak = aj
	al = aD
E:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(l == 3) != 0 {
		goto F
	}
G:
	cG = m.G1
	if cG == 0 {
		goto H
	}
	am = Q
	an = ak
	ao = al
	ap = s
I:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(l == 4) != 0 {
		goto J
	}
	bB = am
K:
	aK = an
	aL = ao
	aM = ap
	aN = bB
L:
	dl = m.G1
	if dl == 0 {
		goto M
	}
	as = e
	at = aN
	au = b
N:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(l == 5) != 0 {
		goto O
	}
	aR = as
P:
	dS = m.G1
	if dS == 0 {
		goto Q
	}
	aS = aR
	aT = at
	aU = au
	aV = L
	aW = aK
	aX = aL
	aY = aM
c:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(l == 6) != 0 {
		goto R
	}
S:
	ep = m.G1
	if ep == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 52
	bP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+40))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = bQ
	k = b2
	b = bR
	a0 = bS
	a1 = bT
	ay = bU
	R = bV
	S = bW
	T = bX
	U = bY
	V = bZ
	W = b0
	X = b1
	goto h
a:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = I
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = H
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 52
	m.StepsLeft = d
	return 0
i:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	l = b9
	goto j
k:
	a2 = m.G0
	a3 = a2 - 112
	m.G0 = a3
	c = a3
	az = a2
	goto l
m:
	a5 = 1
	m.StepsLeft = d - 1
	cc = Fn12078(m, e, k, a5)
	a = m.M
	d = m.StepsLeft
	cd = m.G1
	if cd == a5 {
		w = e
		x = k
		y = b
		z = az
		A = ay
		B = R
		C = S
		D = T
		E = U
		F = V
		G = W
		H = X
		I = 0
		goto a
	}
	J = cc
	goto n
o:
	Y = az
	goto p
q:
	if Y != 0 {
		a7 = Y
		a8 = J
		a9 = R
		ba = S
		goto u
	}
	cg = *(*int32)(unsafe.Add(a, uint32(J+8)))
	ch = *(*int32)(unsafe.Add(a, uint32(J+12)))
	Z = e + 4
	aa = ch
	ab = e + 276
	ac = cg
	goto r
s:
	m.StepsLeft = d - 1
	Fn11631(m, Z, ab, ac, aa, 295)
	a = m.M
	d = m.StepsLeft
	a6 = 1
	cj = m.G1
	if cj == a6 {
		w = e
		x = k
		y = b
		z = Z
		A = aa
		B = ab
		C = ac
		D = T
		E = U
		F = V
		G = W
		H = X
		I = a6
		goto a
	}
	goto t
v:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if cl == 134 {
		goto U
	}
	aA = 0
V:
	bb = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if bb != 0 {
		goto W
	}
X:
	bc = aA | 256
Y:
	bd = e + 28
	cn = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = cn + 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = i
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	ad = be
	ae = bc
	af = co
	ag = c + 56
	ah = c + 48
	o = c + 40
	p = c + 32
	q = c + 24
	r = c + 16
	goto w
U:
	aA = 32
	goto V
W:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	if cm != 12 {
		bc = aA
		goto Y
	}
	goto X
x:
	ai = 0
	m.StepsLeft = d - 1
	cq = Fn11697(m, af, ad, ae, ag, ai, ah, ai, o, p, ai, q, r, ai)
	a = m.M
	d = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		w = e
		x = k
		y = b
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = o
		F = p
		G = q
		H = r
		I = 2
		goto a
	}
	f = cq
	goto y
z:
	bf = 8
	bg = *(*int32)(unsafe.Add(a, uint32(k+bf)))
	*(*int32)(unsafe.Add(a, uint32(f+bf))) = bg
	ct = *(*int32)(unsafe.Add(a, uint32(b+32)))
	bh = *(*int32)(unsafe.Add(a, uint32(b+36)))
	aB = base.B2i32(bh == 0)
	n = ct
	K = bh
	s = bg
	goto A
B:
	if aB == 0 {
		goto Z
	}
	if n != 0 {
		goto aa
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if cy == 0 {
		goto ab
	}
	t = b + 16
b:
	if t == 0 {
		aS = e
		aT = k
		aU = b
		aV = t
		aW = n
		aX = K
		aY = s
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(t+4)))
	bj = t
	bk = cz
ac:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = k
	cA = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f+32))) = bl
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bk + (cA - s)
	bm = b + 28
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(f+36))) = n - bl + bn
	ez = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f+40))) = ez
	bo = b + 8
	cB = *(*int32)(unsafe.Add(a, uint32(bo)))
	Q = bo
	L = bm
	aj = cB
	aD = bn
	goto C
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aC == 0 {
		aS = e
		aT = k
		aU = b
		aV = b
		aW = n
		aX = aC
		aY = s
		goto c
	}
	bj = b
	bk = aC
	goto ac
Z:
	if n != 0 {
		goto ad
	}
ae:
	t = K + 8
	goto b
ad:
	bi = b + 28
	cv = *(*int32)(unsafe.Add(a, uint32(bi)))
	cw = *(*int32)(unsafe.Add(a, uint32(K+12)))
	cx = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if uint32(cw+cx) < uint32(cv+n) {
		t = bi
		goto b
	}
	goto ae
aa:
	t = b + 28
	goto b
D:
	bp = 0
	if aj == bp {
		aK = aj
		aL = aD
		aM = s
		aN = bp
		goto L
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = e + 156
	al = cD
	goto E
F:
	m.StepsLeft = d - 1
	Fn11674(m, ak, al, Q)
	a = m.M
	d = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		w = e
		x = Q
		y = b
		z = L
		A = f
		B = ak
		C = al
		D = s
		E = o
		F = p
		G = q
		H = r
		I = 3
		goto a
	}
	goto G
H:
	bq = e + 28
	cH = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = cH + 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	eA = *(*int64)(unsafe.Add(a, uint32(b+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(c))) = eB
	am = c + 8
	an = br
	ao = cI
	ap = cJ
	goto I
J:
	aE = 0
	cL = m.G1
	if cL == 2 {
		goto af
	}
	aq = ap
	aF = an
	aG = ao
	aH = am
	aI = c
	bs = aE
ag:
	cW = m.G1
	if cW == 2 {
		goto ah
	}
	bt = aE
ai:
	c3 = m.G1
	if c3 == 0 {
		goto aj
	}
	u = bs
	bv = aE
ak:
	c4 = m.G1
	if c4 == 0 {
		goto al
	}
am:
	c6 = m.G1
	by = 0
	if base.B2i32(c6 == by)|base.B2i32(bt == by) != 0 {
		goto an
	}
	bz = u
ao:
	v = bz
ap:
	c9 = m.G1
	if c9 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dk = m.G1
	if dk == 1 {
		w = e
		x = am
		y = b
		z = L
		A = f
		B = an
		C = ao
		D = ap
		E = o
		F = p
		G = q
		H = r
		I = 4
		goto a
	}
	bB = bA
	goto K
af:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 24
	cP = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(N)))
	cR = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(N)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(N)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aq = cQ
	aF = cV
	aG = cR
	aH = cS
	aI = cT
	bs = cU
	goto ag
ar:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aq
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = u
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 24
	bA = 0
	goto d
ah:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	bt = c2
	goto ai
aj:
	bu = *(*int32)(unsafe.Add(a, uint32(aq)))
	u = bu
	bv = base.B2i32(bu == 0)
	goto ak
al:
	if bv != 0 {
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(u+8)))
	bw = c5 - aJ
	bx = u + aJ
	ar = (-12 - bx) & 3
	if uint32(bw) < uint32(ar) {
		goto e
	}
	if !(uint32(bw-ar) < 24) {
		*(*int32)(unsafe.Add(a, uint32(u+8))) = ar + aJ + 24
		v = ar + (bx + 12)
		goto ap
	}
e:
	goto am
an:
	m.StepsLeft = d - 1
	c7 = Fn11565(m, aq, 24, 4)
	a = m.M
	d = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto ar
	}
	bz = c7
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aF
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(aG)
	da = 5
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(da)
	eC = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = eD
	bA = v
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(f+48))) = aN
	eE = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(f+52))) = eE
	dm = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(f+68))) = dm
	as = e + 364
	at = f + 28
	au = e + 4
	goto N
O:
	bC = 2
	do = m.G1
	if do == bC {
		goto as
	}
	aw = au
	aO = as
	aP = 25303147
	aQ = bC
at:
	dx = m.G1
	dy = m.G1
	if dy == 2 {
		goto au
	}
	bD = 0
av:
	if base.B2i32(dx == 0)|base.B2i32(bD == 0) != 0 {
		goto aw
	}
	bE = aw
ax:
	dH = m.G1
	if dH == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dR = m.G1
	if dR == 1 {
		w = as
		x = at
		y = au
		z = L
		A = f
		B = aK
		C = aL
		D = aM
		E = o
		F = p
		G = q
		H = r
		I = 5
		goto a
	}
	aR = bF
	goto P
as:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(av)))
	du = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(av)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = dt
	aO = du
	aP = dv
	aQ = dw
	goto at
az:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = aQ
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 16
	bF = 0
	goto f
au:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bD = dE
	goto av
aw:
	m.StepsLeft = d - 1
	dF = Fn11619(m, aw, aO, aP, aQ, 2)
	a = m.M
	d = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto az
	}
	bE = dF
	goto ax
ay:
	bF = bE
	goto f
Q:
	*(*int32)(unsafe.Add(a, uint32(at))) = aR
	m.G0 = c + 112
	m.StepsLeft = d
	return f
R:
	bG = 0
	dU = m.G1
	if dU == 2 {
		goto aA
	}
	bH = bG
aB:
	d1 = m.G1
	if d1 == 2 {
		goto aC
	}
	bI = bG
aD:
	d8 = m.G1
	if d8 == 0 {
		goto aE
	}
	aZ = bH
aF:
	ea = m.G1
	bJ = 0
	if base.B2i32(ea == bJ)|base.B2i32(bI == bJ) != 0 {
		goto aG
	}
aH:
	ed = m.G1
	if ed == 0 {
		goto aI
	}
aJ:
	eo = m.G1
	if eo == 1 {
		w = aS
		x = aT
		y = aU
		z = aV
		A = f
		B = aW
		C = aX
		D = aY
		E = o
		F = p
		G = q
		H = r
		I = 6
		goto a
	}
	goto S
aA:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	bH = d0
	goto aB
aK:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bK = 4
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + bK
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = aZ
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + bK
	goto aJ
aC:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bI = d7
	goto aD
aE:
	d9 = m.G0
	P = d9 - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 3046
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 25259046
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 25298746
	*(*int32)(unsafe.Add(a, uint32(P))) = 25373210
	aZ = P
	goto aF
aG:
	m.StepsLeft = d - 1
	eb = Fn12631(m, 28475104, 25402088, aZ)
	a = m.M
	d = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto aK
	}
	goto aH
aI:
	m.StepsLeft = d - 1
	Fn12484(m)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, dI, dJ, dK, dL, dM, z, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, R, S, bP, bQ, G, H, w, x, a7, h, I, y int32
	var a8, d0, d1, d2, d3, d4, d5, d6, g, d7, d8, bR, e, al, d9, bS int32
	var ea, eb, bT, a9, bU, ec, ed, ac, am, E, ee, bV, ef, bW, ba, eg int32
	var eh, ei, ej, ek, bX, el, em, W, bY, en, eo, ep, eq, er, es, et int32
	var bb, eu, bZ, an, b0, ev, ao, ew, b1, ex, ey, bc, ez, ad, b2, eA int32
	var eB, bd, eC, eD, b3, eE, b4, eF, b5, b6, b7, eG, eH, eI, eJ, eK int32
	var eL, b8, eM, eN, eO, be, eP, ap, eQ, b9, T, L, eR, ca, eS, X int32
	var aq, eT, cb, eU, eV, eW, eX, eY, eZ, e0, bf, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, cc, cd, e9, fa, ar, fb, fc, fd, fe, ff, fg, ce, fh int32
	var fi, fj, fk, fl, cf, cg, fm, c, fn, ch, as, fo, fp, fq, fr, fs int32
	var at, ft, fu, fv, fw, O, ae, ci, cj, fx, fy, fz, fA, fB, fC, fD int32
	var bg, fE, fF, ck, fG, cl, fH, cm, au, J, cn, fI, af, fJ, co, fK int32
	var fL, bh, fM, fN, cp, bi, fO, cq, cr, fP, fQ, bj, fR, cs, fS, fT int32
	var ct, cu, cv, cw, fU, fV, fW, fX, fY, fZ, av, f0, f1, f2, cx, f3 int32
	var aw, f4, f5, bk, f6, f7, f8, f9, ga, ag, gb, gc, gd, ge, gf, bl int32
	var bm, bn, bo, bp, gg, gh, gi, gj, gk, gl, gm, bq, gn, cy, gp, gq int32
	var K, gr, gs, gt, cz, gu, cA, gv, gw, cB, cC, gx, gy, gz, gA, gB int32
	var gC, ah, gD, gE, gF, cD, gG, d, gH, ai, gI, cE, gJ, gK, gL, gM int32
	var gN, gO, gP, br, gQ, gR, gS, gT, gU, gV, gW, gX, cF, cG, gY, gZ int32
	var cH, g0, g1, g2, g3, g4, g5, cI, g6, g7, g8, g9, ha, cJ, hb, f int32
	var hc, hd, he, A, hf, hg, Y, ax, U, hh, hi, hj, cK, ay, B, hk int32
	var hl, hm, hn, ho, az, hp, cL, hq, hr, hs, ht, hu, cM, hv, hw, aA int32
	var cN, hx, bs, hy, hz, hA, hB, hC, hD, hE, hF, cO, hG, hH, bt, hI int32
	var cP, cQ, cR, hJ, hK, cS, hL, hM, hN, hO, hP, hQ, cT, hR, hS, hT int32
	var cU, hU, C, hV, hW, hX, aB, hY, cV, hZ, h0, h1, h2, h3, cW, h4 int32
	var h5, aC, cX, h6, h7, h8, h9, ia, ib, ic, cY, id, ie, bu, ig, cZ int32
	var ih, ii, c0, ij, ik, il, im, in, io, ip, c1, iq, ir, is, c2, it int32
	var N, iu, bv, c3, c4, c5, iv, c6, aD, Z, aE, bw, iw, c7, ix, iy int32
	var iz, iA, iB, c8, iC, iD, aF, c9, iE, iF, iG, iH, iI, iJ, iK, da int32
	var iL, iM, bx, iN, db, iO, iP, dc, iQ, iR, iS, iT, iU, iV, iW, dd int32
	var iX, iY, iZ, de, i0, P, df, i1, aG, i2, dg, i3, i4, i5, i6, i7 int32
	var dh, i8, i9, aH, di, ja, jb, jc, jd, je, jf, jg, dj, jh, ji, by int32
	var jj, dk, jk, jl, dl, jm, jn, jo, jp, jq, jr, js, dm, jt, ju, jv int32
	var dn, jw, V, jx, jy, jz, aI, aJ, jA, jB, jC, Q, jD, jE, jF, aK int32
	var aL, jG, jH, jI, jJ, jK, aa, ab, jL, jM, jN, jO, jP, aM, aN, jQ int32
	var jR, jS, aO, jT, jU, jV, jW, aP, aQ, aR, jX, jY, jZ, do, bz, bA int32
	var bB, bC, bD, bE, bF, aj, j0, j1, j2, j3, j4, aS, dp, aT, dq, j5 int32
	var dr, aU, ds, j6, dt, du, j7, bG, dv, j8, dw, j9, ka, dx, dy, dz int32
	var kb, dA, kc, bH, kd, ke, kf, kg, kh, ki, kj, kk, bI, kl, km, kn int32
	var ko, kp, kq, kr, ks, dB, kt, ku, kv, kw, kx, ky, kz, dC, kA, kB int32
	var kC, kD, kE, kF, kG, ak, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, kH, dD, kI, kJ, kK, kL, kM, bJ, kN, kO, kP, a6, bK, bL, kQ int32
	var kR, kS, kT, kU, kV, kW, bM, kX, dE, kY, kZ, bN, k0, dF, k1, k2 int32
	var dG, dH, k3, k4, k5, k6, k7, k8, bO, k9, la, lb, lc, ld, i, j int32
	var k, l, n, o, p, q, r, s, t, u, v, le, lf, lg, lh, li int32
	var lj, D, lk, ll, lm int32
	F = 0
	dI = m.G1
	if dI == 2 {
		goto t
	}
	R = l0
	S = l1
	bP = l2
	bQ = F
	G = F
	H = F
	w = F
	x = F
	a7 = F
	h = F
	I = F
	y = F
	a8 = F
u:
	d0 = m.G1
	if d0 == 2 {
		goto v
	}
	g = F
w:
	d7 = m.G1
	if d7 == 0 {
		goto x
	}
	e = bP
	al = bQ
y:
	d9 = m.G1
	if d9 == 0 {
		goto z
	}
	ac = al
	am = a7
	E = a8
A:
	ee = m.G1
	if ac != 0 {
		goto B
	}
	bV = 1
C:
	if bV == 0 {
		T = R
		L = am
		goto d
	}
	ef = m.G1
	bW = 0
	if base.B2i32(ef == bW)|base.B2i32(g == bW) != 0 {
		goto D
	}
	ap = am
E:
	eQ = m.G1
	if eQ == 0 {
		goto F
	}
	T = R
	L = ap
d:
	eR = m.G1
	if eR == 0 {
		goto G
	}
	X = S
	aq = ac
H:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(g == 1) != 0 {
		goto I
	}
	c = T
J:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	aw = aq
L:
	f4 = m.G1
	if f4 == 0 {
		goto M
	}
N:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	d = X
P:
	gH = m.G1
	if gH != 0 {
		goto Q
	}
	ai = e + 24
R:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	f = L
T:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(g == 5) != 0 {
		goto U
	}
	A = I
V:
	hf = m.G1
	if hf == 0 {
		goto W
	}
	Y = ai
	ax = G
	U = H
X:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(g == 6) != 0 {
		goto Y
	}
Z:
	hj = m.G1
	if hj == 0 {
		goto aa
	}
	ay = ax
	B = E
ab:
	hk = m.G1
	if hk == 0 {
		goto ac
	}
	az = ay
ad:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(g == 7) != 0 {
		goto ae
	}
	C = y
af:
	hV = m.G1
	if hV == 0 {
		goto ag
	}
	aB = az
ah:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(g == 8) != 0 {
		goto ai
	}
	N = U
aj:
	iu = m.G1
	if iu == 0 {
		goto ak
	}
	aD = Y
	Z = aB
	aE = w
	bw = x
al:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(g == 9) != 0 {
		goto am
	}
	P = bw
an:
	if Z != 0 {
		goto ao
	}
	df = 0
ap:
	i1 = m.G1
	if i1 != 0 {
		goto aq
	}
	aG = df
ar:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(g == 10) != 0 {
		goto as
	}
	V = Z
at:
	jx = m.G1
	if jx == 0 {
		goto au
	}
	aI = aG
	aJ = aE
av:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(g == 11) != 0 {
		goto aw
	}
	Q = aI
ax:
	jD = m.G1
	if jD == 0 {
		goto ay
	}
	aK = aJ
	aL = h
az:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(g == 12) != 0 {
		goto aA
	}
aB:
	jI = m.G1
	if jI == 0 {
		goto aC
	}
	aa = aK
	ab = aL
aD:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(g == 13) != 0 {
		goto aE
	}
aF:
	jN = m.G1
	if jN == 0 {
		goto aG
	}
	aM = V
	aN = N
aH:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(g == 14) != 0 {
		goto aI
	}
	aO = aN
aJ:
	jT = m.G1
	if jT == 0 {
		goto aK
	}
	aP = aM
	aQ = P
	aR = A
aL:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(g == 15) != 0 {
		goto aM
	}
	do = Q
aN:
	bz = aP
	bA = aO
	bB = aa
	bC = aQ
	bD = ab
	bE = aR
	bF = C
	aj = do
aO:
	j0 = m.G1
	if j0 == 0 {
		goto aP
	}
	bH = c
aQ:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(g == 16) != 0 {
		goto aR
	}
aS:
	kG = m.G1
	if kG == 0 {
		goto aT
	}
	ak = bH
	aV = d
	aW = aj
	aX = bz
	aY = bA
	aZ = bB
	a0 = bC
	a1 = f
	a2 = bD
	a3 = bE
	a4 = bF
	a5 = B
b:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(g == 17) != 0 {
		goto aU
	}
aV:
	ld = m.G1
	if ld == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 52
	dM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(z)))
	dO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dT = *(*int32)(unsafe.Add(a, uint32(z)+28))
	dU = *(*int32)(unsafe.Add(a, uint32(z)+32))
	dV = *(*int32)(unsafe.Add(a, uint32(z)+36))
	dW = *(*int32)(unsafe.Add(a, uint32(z)+40))
	dX = *(*int32)(unsafe.Add(a, uint32(z)+44))
	dY = *(*int32)(unsafe.Add(a, uint32(z)+48))
	dZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	R = dN
	S = dZ
	bP = dO
	bQ = dP
	G = dQ
	H = dR
	w = dS
	x = dT
	a7 = dU
	h = dV
	I = dW
	y = dY
	a8 = dX
	goto u
a:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = v
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = t
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 52
	m.StepsLeft = b
	return 0
v:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	g = d6
	goto w
x:
	d8 = m.G0
	bR = d8 - 32
	m.G0 = bR
	e = bR
	al = base.B2i32(R <= 0)
	goto y
z:
	if al != 0 {
		ak = R
		aV = S
		aW = al
		aX = G
		aY = H
		aZ = w
		a0 = x
		a1 = a7
		a2 = h
		a3 = I
		a4 = y
		a5 = a8
		goto b
	}
	bS = 2
	ea = *(*int32)(unsafe.Add(a, uint32(R<<(uint(bS)%32)+S-4)))
	eb = m.G0
	bT = 16
	a9 = eb - bT
	m.G0 = a9
	m.StepsLeft = b - 1
	bU = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = bU
	ec = *(*int32)(unsafe.Add(a, uint32(bU+8)))
	m.StepsLeft = b - 1
	ed = Fn10780(m, ec)
	a = m.M
	b = m.StepsLeft
	m.G0 = a9 + bT
	ac = base.B2i32(ed == 0)
	am = bS
	E = ea
	goto A
B:
	bV = ee
	goto C
D:
	ba = 0
	eg = m.G1
	if eg == 2 {
		goto aX
	}
	W = E
	bY = ba
aY:
	en = m.G1
	if en == 2 {
		goto aZ
	}
	bb = ba
a0:
	eu = m.G1
	if eu == 0 {
		goto a1
	}
	an = bY
	b0 = ba
a2:
	ev = m.G1
	if ev == 0 {
		goto a3
	}
	ao = an
a4:
	ew = m.G1
	b1 = 0
	if base.B2i32(ew == b1)|base.B2i32(bb == b1) != 0 {
		goto a5
	}
	bc = W
a6:
	ez = m.G1
	if ez == 0 {
		goto a7
	}
	ad = bc
	b2 = ao
a8:
	eA = m.G1
	if eA == 0 {
		goto a9
	}
	bd = b2
ba:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(bb == 1) != 0 {
		goto bb
	}
	b4 = ad
bc:
	eF = m.G1
	if eF == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eP = m.G1
	if eP == 1 {
		i = R
		j = S
		k = ac
		l = G
		n = H
		o = w
		p = x
		q = am
		r = h
		s = I
		t = y
		u = E
		v = 0
		goto a
	}
	ap = be
	goto E
aX:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 8
	ek = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(bX)))
	em = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	W = el
	bY = em
	goto aY
e:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = b7
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b5
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b6
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	be = 0
	goto c
aZ:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bb = et
	goto a0
a1:
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	an = bZ
	b0 = bZ & 32768
	goto a2
a3:
	if b0 != 0 {
		ad = W
		b2 = an
		goto a8
	}
	ao = int32(uint32(an)>>16) & 15
	goto a4
a5:
	m.StepsLeft = b - 1
	ex = Fn5956(m, W, ao)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		b5 = W
		b6 = ao
		b7 = 0
		goto e
	}
	bc = ex
	goto a6
a7:
	be = bc
	goto c
a9:
	eB = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	bd = eB
	goto ba
bb:
	m.StepsLeft = b - 1
	eD = Fn5956(m, ad, bd)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	eE = m.G1
	if eE == b3 {
		b5 = ad
		b6 = bd
		b7 = b3
		goto e
	}
	b4 = eD
	goto bc
bd:
	be = b4
	goto c
F:
	b9 = R - 1
	if b9 != 0 {
		T = b9
		L = ap
		goto d
	}
	ak = 0
	aV = S
	aW = ac
	aX = G
	aY = H
	aZ = w
	a0 = x
	a1 = ap
	a2 = h
	a3 = I
	a4 = y
	a5 = E
	goto b
G:
	ca = base.B2i32(T != 1)
	if T != 1 {
		ak = T
		aV = S
		aW = ca
		aX = G
		aY = H
		aZ = w
		a0 = x
		a1 = L
		a2 = h
		a3 = I
		a4 = y
		a5 = E
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(S)))
	X = eS
	aq = ca
	goto H
I:
	cb = 0
	eU = m.G1
	if eU == 2 {
		goto be
	}
	bf = cb
bf:
	e1 = m.G1
	e2 = m.G1
	if e2 == 2 {
		goto bg
	}
	cc = cb
bh:
	if base.B2i32(e1 == 0)|base.B2i32(cc == 0) != 0 {
		goto bi
	}
	ar = bf
bj:
	fb = m.G1
	if fb == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cg = 1
	fm = m.G1
	if fm == cg {
		i = T
		j = X
		k = aq
		l = G
		n = H
		o = w
		p = x
		q = L
		r = h
		s = I
		t = y
		u = E
		v = cg
		goto a
	}
	c = cf
	goto J
be:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	bf = e0
	goto bf
bl:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = 0
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	ce = 4
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + ce
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = bf
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + ce
	cf = 0
	goto f
bg:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	cc = e8
	goto bh
bi:
	cd = 1
	m.StepsLeft = b - 1
	e9 = Fn5614(m, cd, 52)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == cd {
		goto bl
	}
	ar = e9
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = 1
	cf = ar
	goto f
K:
	ch = 2
	as = 0
	fo = m.G1
	if fo == ch {
		goto bm
	}
	O = c
	ae = ch
	ci = as
	cj = as
bn:
	fx = m.G1
	if fx == 2 {
		goto bo
	}
	bg = as
bp:
	fE = m.G1
	if fE == 0 {
		goto bq
	}
	au = ci
	J = cj
	cn = as
br:
	fI = m.G1
	if fI == 0 {
		goto bs
	}
	af = ae
bt:
	fJ = m.G1
	co = 0
	if base.B2i32(fJ == co)|base.B2i32(bg == co) != 0 {
		goto bu
	}
	bh = au
bv:
	fM = m.G1
	if fM == 0 {
		goto bw
	}
bx:
	cp = af
	bi = bh
by:
	fO = m.G1
	if fO == 0 {
		goto bz
	}
	cq = cp
	cr = bi
bA:
	fP = m.G1
	if fP == 0 {
		goto bB
	}
	bj = O
bC:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(bg == 1) != 0 {
		goto bD
	}
bE:
	fT = m.G1
	if fT == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f3 = m.G1
	if f3 == 1 {
		i = c
		j = X
		k = aq
		l = G
		n = H
		o = w
		p = x
		q = L
		r = h
		s = I
		t = y
		u = E
		v = 2
		goto a
	}
	aw = cx
	goto L
bm:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 16
	fs = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(at)))
	fu = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(at)+12))
	O = ft
	ae = fu
	ci = fw
	cj = fv
	goto bn
h:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = cw
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ct
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = cv
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 16
	cx = 0
	goto g
bo:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	bg = fD
	goto bp
bq:
	fF = m.G0
	ck = fF - 16
	m.G0 = ck
	m.StepsLeft = b - 1
	Fn11830(m, O, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fG = Fn11834(m, O, 27869828, 3)
	a = m.M
	b = m.StepsLeft
	if fG != 0 {
		goto i
	}
	cl = int32(*(*int8)(unsafe.Add(a, _consts[80])))
	if 51 <= cl {
		goto bG
	}
bH:
	m.StepsLeft = b - 1
	Fn11836(m, O)
	a = m.M
	b = m.StepsLeft
i:
	cm = 2
	au = cm
	J = ck
	cn = base.B2i32(ae != cm)
	goto br
j:
	m.StepsLeft = b - 1
	Fn11837(m, O)
	a = m.M
	b = m.StepsLeft
	goto i
bG:
	if cl != 51 {
		goto j
	}
	fH = int32(*(*int8)(unsafe.Add(a, _consts[81])))
	if 50 < fH {
		goto j
	}
	goto bH
bs:
	if base.B2i32(cn == 0)&base.B2i32(L == 2) != 0 {
		cp = ae
		bi = au
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	af = J + 4
	goto bt
bu:
	m.StepsLeft = b - 1
	fK = Fn5252(m, 5311, af, J)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		ct = O
		cu = af
		cv = au
		cw = 0
		goto h
	}
	bh = fK
	goto bv
bw:
	fN = *(*int32)(unsafe.Add(a, uint32(J)))
	if fN != 0 {
		cq = af
		cr = bh
		goto bA
	}
	goto bx
bz:
	m.G0 = J + 16
	cx = bi
	goto g
bB:
	m.StepsLeft = b - 1
	Fn11824(m, O)
	a = m.M
	b = m.StepsLeft
	fQ = *(*int32)(unsafe.Add(a, uint32(J)))
	bj = fQ
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn5244(m, bj)
	a = m.M
	b = m.StepsLeft
	cs = 1
	fS = m.G1
	if fS == cs {
		ct = bj
		cu = cq
		cv = cr
		cw = cs
		goto h
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aw
	goto N
O:
	bk = 0
	f6 = m.G1
	if f6 == 2 {
		goto bI
	}
	bl = X
	bm = 5306
	bn = 5307
	bo = bk
	bp = bk
bJ:
	gg = m.G1
	if gg == 2 {
		goto bK
	}
	bq = bk
bL:
	gn = m.G1
	cy = 0
	if base.B2i32(gn == cy)|base.B2i32(bq == cy) != 0 {
		goto bM
	}
	K = bo
bN:
	gr = m.G1
	if gr == 0 {
		goto bO
	}
bP:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(bq == 1) != 0 {
		goto bQ
	}
	cA = bp
bR:
	gv = m.G1
	if gv == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gG = m.G1
	if gG == 1 {
		i = c
		j = X
		k = aw
		l = G
		n = H
		o = w
		p = x
		q = L
		r = h
		s = I
		t = y
		u = E
		v = 3
		goto a
	}
	d = cD
	goto P
bI:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 20
	ga = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(ag)))
	gc = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bl = gb
	bm = gf
	bn = gc
	bo = gd
	bp = ge
	goto bJ
l:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = cC
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bl
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cB
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = bp
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 20
	cD = 0
	goto k
bK:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	bq = gm
	goto bL
bM:
	m.StepsLeft = b - 1
	gp = Fn5775(m, 32)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		cB = bo
		cC = 0
		goto l
	}
	K = gp
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
	goto bP
bQ:
	m.StepsLeft = b - 1
	gt = Fn11570(m)
	a = m.M
	b = m.StepsLeft
	cz = 1
	gu = m.G1
	if gu == cz {
		cB = K
		cC = cz
		goto l
	}
	cA = gt
	goto bR
bS:
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+28)) = uint8(gw)
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = bn
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = bm
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = bl
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cA
	cD = K
	goto k
Q:
	ai = aw
	goto R
S:
	cE = 0
	gJ = m.G1
	if gJ == 2 {
		goto bT
	}
	br = cE
bU:
	gQ = m.G1
	gR = m.G1
	if gR == 2 {
		goto bV
	}
	cF = cE
bW:
	if base.B2i32(gQ == 0)|base.B2i32(cF == 0) != 0 {
		goto bX
	}
	cH = br
bY:
	g0 = m.G1
	if g0 == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hb = m.G1
	if hb == 1 {
		i = c
		j = d
		k = ai
		l = G
		n = H
		o = w
		p = x
		q = L
		r = h
		s = I
		t = y
		u = E
		v = 4
		goto a
	}
	f = cJ
	goto T
bT:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	br = gP
	goto bU
b0:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = 0
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	cI = 4
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + cI
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = br
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + cI
	cJ = 0
	goto m
bV:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	cF = gX
	goto bW
bX:
	cG = 1
	m.StepsLeft = b - 1
	gY = Fn5614(m, cG, 12)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == cG {
		goto b0
	}
	cH = gY
	goto bY
bZ:
	cJ = cH
	goto m
U:
	m.StepsLeft = b - 1
	hd = Fn11943(m, ai, f, d, c)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		i = c
		j = d
		k = ai
		l = G
		n = H
		o = w
		p = x
		q = f
		r = h
		s = I
		t = y
		u = E
		v = 5
		goto a
	}
	A = hd
	goto V
W:
	hg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Y = 0
	ax = e + 16
	U = hg
	goto X
Y:
	m.StepsLeft = b - 1
	Fn12282(m, ax, U, c, 0)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		i = c
		j = d
		k = Y
		l = ax
		n = U
		o = w
		p = x
		q = f
		r = h
		s = A
		t = y
		u = E
		v = 6
		goto a
	}
	goto Z
aa:
	cK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ay = base.B2i32(cK == 0)
	B = cK
	goto ab
ac:
	if ay != 0 {
		hm = *(*int32)(unsafe.Add(a, uint32(e)+24))
		hn = *(*int32)(unsafe.Add(a, uint32(hm+336)))
		ho = *(*int32)(unsafe.Add(a, uint32(hn)))
		az = ho
		goto ad
	}
	hl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bz = ay
	bA = U
	bB = w
	bC = x
	bD = h
	bE = A
	bF = y
	aj = hl
	goto aO
ae:
	cL = 0
	hq = m.G1
	if hq == 2 {
		goto b1
	}
	aA = az
	cN = cL
b2:
	hx = m.G1
	if hx != 0 {
		goto b3
	}
	bs = 0
b4:
	hy = m.G1
	hz = m.G1
	if hz == 2 {
		goto b5
	}
	cO = cL
b6:
	if base.B2i32(hy == 0)|base.B2i32(cO == 0) != 0 {
		goto b7
	}
	bt = aA
b8:
	hI = m.G1
	if hI == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hU = m.G1
	if hU == 1 {
		i = c
		j = d
		k = Y
		l = az
		n = U
		o = w
		p = x
		q = f
		r = h
		s = A
		t = y
		u = B
		v = 7
		goto a
	}
	C = cU
	goto af
ca:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = 0
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aA
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = bs
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 8
	cU = 0
	goto n
b1:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 8
	hu = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(cM)))
	hw = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	aA = hv
	cN = hw
	goto b2
b3:
	bs = cN
	goto b4
b5:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	cO = hF
	goto b6
b7:
	m.StepsLeft = b - 1
	hG = Fn4562(m, aA)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		goto ca
	}
	bt = hG
	goto b8
b9:
	cP = 0
	if cP < bt {
		goto cb
	}
	cQ = cP
cc:
	cR = cQ & 16777215
	hJ = *(*int32)(unsafe.Add(a, _consts[40]))
	if cR < hJ {
		goto cd
	}
	cS = bs
ce:
	cU = cS
	goto n
cb:
	cQ = bt
	goto cc
cd:
	hK = *(*int32)(unsafe.Add(a, uint32(cR<<4)+uint32(_consts[41])))
	cS = hK
	goto ce
ag:
	hW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	hX = *(*int32)(unsafe.Add(a, uint32(hW+216)))
	aB = hX
	goto ah
ai:
	cV = 0
	hZ = m.G1
	if hZ == 2 {
		goto cf
	}
	aC = aB
	cX = cV
cg:
	h6 = m.G1
	if h6 == 2 {
		goto ch
	}
	cY = cV
ci:
	id = m.G1
	if id == 0 {
		goto cj
	}
	bu = cX
ck:
	ig = m.G1
	cZ = 0
	if base.B2i32(ig == cZ)|base.B2i32(cY == cZ) != 0 {
		goto cl
	}
	c0 = aC
cm:
	ij = m.G1
	if ij == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	it = m.G1
	if it == 1 {
		i = c
		j = d
		k = Y
		l = aB
		n = U
		o = w
		p = x
		q = f
		r = h
		s = A
		t = C
		u = B
		v = 8
		goto a
	}
	N = c2
	goto aj
cf:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 8
	h3 = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(cW)))
	h5 = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	aC = h4
	cX = h5
	goto cg
co:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = 0
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aC
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = bu
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 8
	c2 = 0
	goto o
ch:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	cY = ic
	goto ci
cj:
	ie = *(*int32)(unsafe.Add(a, _consts[34]))
	bu = ie
	goto ck
cl:
	m.StepsLeft = b - 1
	ih = Fn3964(m, bu, aC)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		goto co
	}
	c0 = ih
	goto cm
cn:
	c2 = c0
	goto o
ak:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(bv+240)))
	c4 = 0
	c5 = base.B2i32(c3 == c4)
	if c5 == c4 {
		goto cp
	}
	c6 = Y
cq:
	aD = c6
	Z = c3
	aE = c5
	bw = bv
	goto al
cp:
	iv = *(*int32)(unsafe.Add(a, uint32(bv+216)))
	c6 = iv
	goto cq
am:
	c7 = 0
	ix = m.G1
	if ix == 2 {
		goto cr
	}
	aF = aD
	c9 = c7
cs:
	iE = m.G1
	if iE == 2 {
		goto ct
	}
	da = c7
cu:
	iL = m.G1
	if iL == 0 {
		goto cv
	}
	bx = c9
cw:
	iN = m.G1
	db = 0
	if base.B2i32(iN == db)|base.B2i32(da == db) != 0 {
		goto cx
	}
	dc = aF
cy:
	iQ = m.G1
	if iQ == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i0 = m.G1
	if i0 == 1 {
		i = c
		j = d
		k = aD
		l = Z
		n = N
		o = aE
		p = bw
		q = f
		r = h
		s = A
		t = C
		u = B
		v = 9
		goto a
	}
	P = de
	goto an
cr:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 8
	iB = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(c8)))
	iD = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	aF = iC
	c9 = iD
	goto cs
cA:
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = 0
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 4
	iW = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aF
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = bx
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 8
	de = 0
	goto p
ct:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 4
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	da = iK
	goto cu
cv:
	iM = *(*int32)(unsafe.Add(a, _consts[34]))
	bx = iM
	goto cw
cx:
	m.StepsLeft = b - 1
	iO = Fn3964(m, bx, aF)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		goto cA
	}
	dc = iO
	goto cy
cz:
	de = dc
	goto p
ao:
	df = Z + 1
	goto ap
aq:
	aG = aD
	goto ar
as:
	dg = 0
	i3 = m.G1
	if i3 == 2 {
		goto cB
	}
	aH = aG
	di = dg
cC:
	ja = m.G1
	if ja == 2 {
		goto cD
	}
	dj = dg
cE:
	jh = m.G1
	if jh == 0 {
		goto cF
	}
	by = di
cG:
	jj = m.G1
	dk = 0
	if base.B2i32(jj == dk)|base.B2i32(dj == dk) != 0 {
		goto cH
	}
	dl = aH
cI:
	jm = m.G1
	if jm == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jw = m.G1
	if jw == 1 {
		i = c
		j = d
		k = aG
		l = Z
		n = N
		o = aE
		p = P
		q = f
		r = h
		s = A
		t = C
		u = B
		v = 10
		goto a
	}
	V = dn
	goto at
cB:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 8
	i7 = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(i7)))
	i8 = *(*int32)(unsafe.Add(a, uint32(dh)))
	i9 = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	aH = i8
	di = i9
	goto cC
cK:
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = 0
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 4
	js = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aH
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = by
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 8
	dn = 0
	goto q
cD:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 4
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	dj = jg
	goto cE
cF:
	ji = *(*int32)(unsafe.Add(a, _consts[34]))
	by = ji
	goto cG
cH:
	m.StepsLeft = b - 1
	jk = Fn3964(m, by, aH)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		goto cK
	}
	dl = jk
	goto cI
cJ:
	dn = dl
	goto q
au:
	jy = *(*int32)(unsafe.Add(a, uint32(e)+24))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(c+50))))
	aI = jy
	aJ = jz
	goto av
aw:
	m.StepsLeft = b - 1
	jB = Fn12248(m, aI, C, N, P, V, aJ)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		i = c
		j = d
		k = aI
		l = V
		n = N
		o = aJ
		p = P
		q = f
		r = h
		s = A
		t = C
		u = B
		v = 11
		goto a
	}
	Q = jB
	goto ax
ay:
	jE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(c+50))))
	aK = jE
	aL = jF
	goto az
aA:
	m.StepsLeft = b - 1
	Fn12286(m, aK, N, Q, aL)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		i = c
		j = d
		k = Q
		l = V
		n = N
		o = aK
		p = P
		q = f
		r = aL
		s = A
		t = C
		u = B
		v = 12
		goto a
	}
	goto aB
aC:
	jJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(c+50))))
	aa = jJ
	ab = jK
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn12287(m, aa, N, P, V, ab)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		i = c
		j = d
		k = Q
		l = V
		n = N
		o = aa
		p = P
		q = f
		r = ab
		s = A
		t = C
		u = B
		v = 13
		goto a
	}
	goto aF
aG:
	jO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(c+50))))
	aM = jO
	aN = jP
	goto aH
aI:
	m.StepsLeft = b - 1
	jR = Fn12249(m, aM, A, C, Q, aN)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		i = c
		j = d
		k = Q
		l = aM
		n = aN
		o = aa
		p = P
		q = f
		r = ab
		s = A
		t = C
		u = B
		v = 14
		goto a
	}
	aO = jR
	goto aJ
aK:
	jU = *(*int32)(unsafe.Add(a, _consts[82]))
	jV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(c+50))))
	aP = jU
	aQ = jV
	aR = jW
	goto aL
aM:
	m.StepsLeft = b - 1
	jY = Fn12288(m, aP, aQ, aO, C, Q, aR)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		i = c
		j = d
		k = Q
		l = aP
		n = aO
		o = aa
		p = aQ
		q = f
		r = ab
		s = aR
		t = C
		u = B
		v = 15
		goto a
	}
	do = jY
	goto aN
aP:
	j1 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch j1 - 2 {
	case 0:
		goto cL
	default:
	case 2:
		goto cM
	}
r:
	m.StepsLeft = b - 1
	Fn5800(m, d, 32)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	Fn11594(m, aS+424)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11567(m, aS+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11567(m, aS+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5800(m, aS, 576)
	a = m.M
	b = m.StepsLeft
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	if dp != 0 {
		goto cN
	}
cO:
	dr = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if dr != 0 {
		goto cP
	}
cQ:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = b - 1
	Fn5800(m, f, 12)
	a = m.M
	b = m.StepsLeft
	dt = 0
	du = c + 32
	j7 = *(*int32)(unsafe.Add(a, uint32(du)))
	if j7 != 0 {
		goto cR
	}
	dz = 0
cS:
	kb = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn5800(m, kb, dz)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5800(m, c, 52)
	a = m.M
	b = m.StepsLeft
	dA = e + 28
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dA
	kc = *(*int32)(unsafe.Add(a, uint32(dA)))
	if B == 0 {
		goto cT
	}
	bH = kc
	goto aQ
cM:
	j4 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn11595(m, j4)
	a = m.M
	b = m.StepsLeft
	goto r
cL:
	j2 = *(*int32)(unsafe.Add(a, uint32(d)))
	j3 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn5800(m, j2, j3)
	a = m.M
	b = m.StepsLeft
	goto r
cN:
	aT = dp
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aT)))
	j5 = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	m.StepsLeft = b - 1
	Fn5800(m, aT, j5+12)
	a = m.M
	b = m.StepsLeft
	if dq != 0 {
		aT = dq
		goto cU
	}
	goto cO
cP:
	aU = dr
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aU)))
	j6 = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	m.StepsLeft = b - 1
	Fn5800(m, aU, j6+12)
	a = m.M
	b = m.StepsLeft
	if ds != 0 {
		aU = ds
		goto cV
	}
	goto cQ
cR:
	bG = dt
	dv = dt
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	dw = j8 + bG
	j9 = *(*int32)(unsafe.Add(a, uint32(dw+4)))
	ka = *(*int32)(unsafe.Add(a, uint32(dw)))
	m.StepsLeft = b - 1
	Fn5800(m, j9, ka<<3)
	a = m.M
	b = m.StepsLeft
	dx = dv + 1
	dy = *(*int32)(unsafe.Add(a, uint32(du)))
	if uint32(dx) < uint32(dy) {
		bG = bG + 12
		dv = dx
		goto cW
	}
	dz = dy * 12
	goto cS
cT:
	m.G0 = e + 32
	m.StepsLeft = b
	return aj
aR:
	ke = m.G1
	if ke == 2 {
		goto cX
	}
	bI = aj
cY:
	kl = m.G1
	km = m.G1
	if km == 2 {
		goto cZ
	}
	dB = 0
c0:
	if base.B2i32(kl == 0)|base.B2i32(dB == 0) != 0 {
		goto c1
	}
c2:
	ku = m.G1
	if ku == 0 {
		goto c3
	}
c4:
	kF = m.G1
	if kF == 1 {
		i = bH
		j = d
		k = aj
		l = bz
		n = bA
		o = bB
		p = bC
		q = f
		r = bD
		s = bE
		t = bF
		u = B
		v = 16
		goto a
	}
	goto aS
cX:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 4
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	bI = kk
	goto cY
c5:
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = 0
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	dC = 4
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + dC
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = bI
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + dC
	goto c4
cZ:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 4
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	dB = ks
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn5234(m, bI, 6, 10)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		goto c5
	}
	goto c2
c3:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	dD = 1
	kI = m.G1
	if kI == 2 {
		goto c6
	}
	a6 = ak
	bK = dD
	bL = dD
c7:
	kQ = m.G1
	if kQ == 2 {
		goto c8
	}
	bM = 0
c9:
	kX = m.G1
	dE = 0
	if base.B2i32(kX == dE)|base.B2i32(bM == dE) != 0 {
		goto da
	}
	bN = a6
db:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(bM == 1) != 0 {
		goto dc
	}
dd:
	k2 = m.G1
	if k2 == 0 {
		goto de
	}
df:
	lc = m.G1
	if lc == 1 {
		i = ak
		j = aV
		k = aW
		l = aX
		n = aY
		o = aZ
		p = a0
		q = a1
		r = a2
		s = a3
		t = a4
		u = a5
		v = 17
		goto a
	}
	goto aV
c6:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 12
	kM = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(kM)))
	kN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	kO = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	a6 = kN
	bK = kO
	bL = kP
	goto c7
s:
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = dH
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 4
	k8 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = dG
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = bL
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 12
	goto df
c8:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 4
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	bM = kW
	goto c9
da:
	m.StepsLeft = b - 1
	kY = Fn10800(m, a6, bK, bL)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		dG = a6
		dH = 0
		goto s
	}
	bN = kY
	goto db
dc:
	m.StepsLeft = b - 1
	Fn5210(m, bN)
	a = m.M
	b = m.StepsLeft
	dF = 1
	k1 = m.G1
	if k1 == dF {
		dG = bN
		dH = dF
		goto s
	}
	goto dd
de:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12708(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var aB, bi, b, K, aC, aD, aE, aF, aG, bj, aH, t, L, aI, bk, aJ int32
	var u, N, aK, h, f, aL, i, aM, aN, aO int32
	var aP, j, p, g, aQ, aR, q, aS, r, aT, O, aU, aV, aW, P, Q int64
	var aX, bl, R, S, T, aY, aZ, a0, U, V, bm, bn, v, w, W, X int64
	var Y, a1, a2, e, x, y, a3, a4, z, A, Z, aa, B, C, ab, D int64
	var a5, ac, E, ad, ae, a6, af, ag, a7, ah, ai, aj, ak, a8, al, am int64
	var an, ao, a9, F, G, H, ap, aq, I, k, l, n, o, ba, ar, as int64
	var bb, at, au, bc, av, aw, bd, ax, ay, bo, bp, bq, br, bs, bt, bu int64
	var bv, az, J, s, be, aA, bf, bg, bh, c, d int64
	_, _ = bj, bk
	aB = 0
	bi = m.G0
	b = bi - 96
	m.G0 = b
	aP = 281474976710655
	j = l4 & aP
	p = (l2 ^ l4) & int64(-9223372036854775807-1)
	g = l2 & aP
	aQ = int64(uint64(g) >> 32)
	aR = 48
	K = 32767
	aC = base.I32_wrap_i64(int64(uint64(l4)>>(uint(aR)%64))) & K
	aD = base.I32_wrap_i64(int64(uint64(l2)>>(uint(aR)%64))) & K
	if 4294934530 <= uint32(aD-K) {
		goto i
	}
j:
	q = l2 & 9223372036854775807
	aS = 9223090561878065152
	if q == aS {
		goto k
	}
	aE = base.B2i32(uint64(q) < uint64(aS))
l:
	if aE == 0 {
		goto m
	}
	r = l4 & 9223372036854775807
	aT = 9223090561878065152
	if r == aT {
		goto n
	}
	aF = base.B2i32(uint64(r) < uint64(aT))
o:
	if aF == 0 {
		goto p
	}
	if l1|(q^9223090561878065152) == 0 {
		goto q
	}
	if l3|(r^9223090561878065152) == 0 {
		goto r
	}
	if l1|q == 0 {
		goto s
	}
	if r|l3 == 0 {
		goto t
	}
	if uint64(q) <= 281474976710655 {
		goto u
	}
	R = l1
	S = aQ
	T = g
	L = aB
v:
	if 281474976710655 < uint64(r) {
		v = R
		w = l3
		W = j
		X = S
		Y = T
		N = L
		goto b
	}
	aI = b - -64
	bk = base.B2i32(j == 0)
	if j == 0 {
		goto w
	}
	aY = j
x:
	if j == 0 {
		goto y
	}
	aZ = 0
z:
	aJ = base.I32_wrap_i64(base.I64_clz(aY) + aZ)
	u = aJ - 15
	if u&64 != 0 {
		goto A
	}
	if u == 0 {
		U = l3
		V = j
		goto c
	}
	a0 = base.I64_extend_i32_u(u)
	U = l3 << (uint(a0) % 64)
	V = j<<(uint(a0)%64) | int64(uint64(l3)>>(uint(base.I64_extend_i32_u(64-u))%64))
c:
	*(*int64)(unsafe.Add(a, uint32(aI))) = U
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = V
	bm = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+64))
	v = R
	w = bn
	W = bm
	X = S
	Y = T
	N = L - aJ + 16
b:
	aK = aC + aD + N - 16383
	a1 = 15
	a2 = W << (uint(a1) % 64)
	e = 32
	x = int64(uint64(a2)>>(uint(e)%64)) | 2147483648
	y = int64(uint64(v) >> (uint(e) % 64))
	a3 = x * y
	a4 = w << (uint(a1) % 64)
	z = int64(uint64(a4) >> (uint(e) % 64))
	A = X | 65536
	Z = a3 + z*A
	aa = 4294967295
	B = (int64(uint64(w)>>49) | a2) & aa
	C = Y & aa
	ab = Z + B*C
	D = a4 & 4294934528
	a5 = D * C
	ac = a5 + y*z
	E = v & aa
	ad = ac + B*E
	ae = ab + (base.I64_extend_i32_u(base.B2i32(uint64(ac) < uint64(a5))) + base.I64_extend_i32_u(base.B2i32(uint64(ad) < uint64(ac))))
	a6 = B * A
	af = a6 + x*C
	ag = ae + af<<(uint(e)%64)
	a7 = D * A
	ah = a7 + z*C
	ai = ah + E*x
	aj = ai + B*y
	ak = ag + (int64(uint64(aj)>>(uint(e)%64)) | (base.I64_extend_i32_u(base.B2i32(uint64(aj) < uint64(ai)))+(base.I64_extend_i32_u(base.B2i32(uint64(ah) < uint64(a7)))+base.I64_extend_i32_u(base.B2i32(uint64(ai) < uint64(ah)))))<<(uint(e)%64))
	a8 = y * D
	al = a8 + E*z
	am = ad + (int64(uint64(al)>>(uint(e)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(al) < uint64(a8)))<<(uint(e)%64))
	an = am + aj<<(uint(e)%64)
	ao = ak + (base.I64_extend_i32_u(base.B2i32(uint64(am) < uint64(ad))) + base.I64_extend_i32_u(base.B2i32(uint64(an) < uint64(am))))
	a9 = al << (uint(e) % 64)
	F = a9 + E*D
	G = an + base.I64_extend_i32_u(base.B2i32(uint64(F) < uint64(a9)))
	H = ao + base.I64_extend_i32_u(base.B2i32(uint64(G) < uint64(an)))
	ap = base.I64_extend_i32_u(base.B2i32(uint64(Z) < uint64(a3))) + base.I64_extend_i32_u(base.B2i32(uint64(ab) < uint64(Z))) + x*A + base.I64_extend_i32_u(base.B2i32(uint64(ae) < uint64(ab))) + (base.I64_extend_i32_u(base.B2i32(uint64(af) < uint64(a6)))<<(uint(e)%64) | int64(uint64(af)>>(uint(e)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(ag) < uint64(ae))) + base.I64_extend_i32_u(base.B2i32(uint64(ak) < uint64(ag))) + base.I64_extend_i32_u(base.B2i32(uint64(ao) < uint64(ak))) + base.I64_extend_i32_u(base.B2i32(uint64(H) < uint64(ao)))
	if ap&281474976710656 != 0 {
		goto B
	}
	aq = 63
	I = 1
	k = F << (uint(I) % 64)
	l = int64(uint64(F)>>(uint(aq)%64)) | G<<(uint(I)%64)
	n = ap<<(uint(I)%64) | int64(uint64(H)>>(uint(aq)%64))
	o = H<<(uint(I)%64) | int64(uint64(G)>>(uint(aq)%64))
	h = aK
C:
	if 32767 <= h {
		goto D
	}
	if h <= 0 {
		goto E
	}
	az = k
	J = l
	s = o
	be = n&281474976710655 | base.I64_extend_i32_u(h)<<48
F:
	aA = p | be
	bf = 0
	if J == int64(-9223372036854775807-1) {
		goto G
	}
	aO = base.B2i32(bf <= J)
H:
	if aO == 0 {
		goto I
	}
	if az|(J^int64(-9223372036854775807-1)) != 0 {
		goto J
	}
	bh = s + s&1
	c = bh
	d = aA + base.I64_extend_i32_u(base.B2i32(uint64(bh) < uint64(s)))
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	m.G0 = b + 96
	return
i:
	if 4294934529 < uint32(aC-32767) {
		v = l1
		w = l3
		W = j
		X = aQ
		Y = g
		N = aB
		goto b
	}
	goto j
k:
	aE = base.B2i32(l1 == 0)
	goto l
m:
	c = l1
	d = l2 | 140737488355328
	goto a
n:
	aF = base.B2i32(l3 == 0)
	goto o
p:
	c = l3
	d = l4 | 140737488355328
	goto a
q:
	if r|l3 != 0 {
		c = 0
		d = p | 9223090561878065152
		goto a
	}
	c = 0
	d = 9223231299366420480
	goto a
r:
	O = 0
	if l1|q != O {
		c = O
		d = p | 9223090561878065152
		goto a
	}
	c = O
	d = 9223231299366420480
	goto a
s:
	c = 0
	d = p
	goto a
t:
	c = 0
	d = p
	goto a
u:
	aG = b + 80
	bj = base.B2i32(g == 0)
	if g == 0 {
		goto K
	}
	aU = g
L:
	if g == 0 {
		goto M
	}
	aV = 0
N:
	aH = base.I32_wrap_i64(base.I64_clz(aU) + aV)
	t = aH - 15
	if t&64 != 0 {
		goto O
	}
	if t == 0 {
		P = l1
		Q = g
		goto d
	}
	aW = base.I64_extend_i32_u(t)
	P = l1 << (uint(aW) % 64)
	Q = g<<(uint(aW)%64) | int64(uint64(l1)>>(uint(base.I64_extend_i32_u(64-t))%64))
d:
	*(*int64)(unsafe.Add(a, uint32(aG))) = P
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = Q
	aX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	R = bl
	S = int64(uint64(aX) >> 32)
	T = aX
	L = 16 - aH
	goto v
K:
	aU = l1
	goto L
M:
	aV = 64
	goto N
O:
	P = 0
	Q = l1 << (uint(base.I64_extend_i32_u(t+-64)) % 64)
	goto d
w:
	aY = l3
	goto x
y:
	aZ = 64
	goto z
A:
	U = 0
	V = l3 << (uint(base.I64_extend_i32_u(u+-64)) % 64)
	goto c
B:
	k = F
	l = G
	n = ap
	o = H
	h = aK + 1
	goto C
D:
	c = 0
	d = p | 9223090561878065152
	goto a
E:
	f = 1 - h
	if !(uint32(f) <= 127) {
		c = 0
		d = p
		goto a
	}
	aL = b + 48
	i = h + 127
	if i&64 != 0 {
		goto P
	}
	if i == 0 {
		ar = k
		as = l
		goto e
	}
	ba = base.I64_extend_i32_u(i)
	ar = k << (uint(ba) % 64)
	as = l<<(uint(ba)%64) | int64(uint64(k)>>(uint(base.I64_extend_i32_u(64-i))%64))
e:
	*(*int64)(unsafe.Add(a, uint32(aL))) = ar
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = as
	aM = b + 32
	if i&64 != 0 {
		goto Q
	}
	if i == 0 {
		at = o
		au = n
		goto f
	}
	bb = base.I64_extend_i32_u(i)
	at = o << (uint(bb) % 64)
	au = n<<(uint(bb)%64) | int64(uint64(o)>>(uint(base.I64_extend_i32_u(64-i))%64))
f:
	*(*int64)(unsafe.Add(a, uint32(aM))) = at
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = au
	aN = b + 16
	if f&64 != 0 {
		goto R
	}
	if f == 0 {
		av = k
		aw = l
		goto g
	}
	bc = base.I64_extend_i32_u(f)
	av = l<<(uint(base.I64_extend_i32_u(64-f))%64) | int64(uint64(k)>>(uint(bc)%64))
	aw = int64(uint64(l) >> (uint(bc) % 64))
g:
	*(*int64)(unsafe.Add(a, uint32(aN))) = av
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = aw
	if f&64 != 0 {
		goto S
	}
	if f == 0 {
		ax = o
		ay = n
		goto h
	}
	bd = base.I64_extend_i32_u(f)
	ax = n<<(uint(base.I64_extend_i32_u(64-f))%64) | int64(uint64(o)>>(uint(bd)%64))
	ay = int64(uint64(n) >> (uint(bd) % 64))
h:
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	bo = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	br = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bu = *(*int64)(unsafe.Add(a, uint32(b)))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	az = base.I64_extend_i32_u(base.B2i32(bo|bp != 0)) | (bq | br)
	J = bs | bt
	s = bu
	be = bv
	goto F
P:
	ar = 0
	as = k << (uint(base.I64_extend_i32_u(h+63)) % 64)
	goto e
Q:
	at = 0
	au = o << (uint(base.I64_extend_i32_u(h+63)) % 64)
	goto f
R:
	av = int64(uint64(l) >> (uint(base.I64_extend_i32_u(f+-64)) % 64))
	aw = 0
	goto g
S:
	ax = int64(uint64(n) >> (uint(base.I64_extend_i32_u(f+-64)) % 64))
	ay = 0
	goto h
G:
	aO = base.B2i32(az == bf)
	goto H
I:
	bg = s + 1
	c = bg
	d = aA + base.I64_extend_i32_u(base.B2i32(bg == 0))
	goto a
J:
	c = s
	d = aA
	goto a
}
