package p84

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p74"
	"unsafe"
)

func Fn66(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, eT, eU, eV, eW, eX, q, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, e9, fa, fb, fc, db, e, v, c, d, g, dc, h, r, N int32
	var p, k, i, b9, s, fd, fe, ff, fg, fh, fi, fj, j, fk, fl, dd int32
	var bq, f, fm, fn, de, fo, fp, fq, fr, fs, ft, fu, br, fv, fw, fx int32
	var fy, fz, fA, fB, fC, df, dg, fD, fE, dh, fF, fG, fH, fI, fJ, fK int32
	var di, fL, fM, fN, fO, fP, dj, fQ, dk, l, fR, bs, fS, dl, dm, fT int32
	var fU, dn, do, fV, fW, dp, ab, fX, bt, fY, ca, dq, dr, cb, cc, n int32
	var fZ, cd, f0, f1, f2, f3, f4, ce, f5, f6, f7, ac, ds, dt, f8, f9 int32
	var ga, gb, gc, gd, ge, cf, gf, du, gg, dv, gh, bu, aj, gi, dw, gj int32
	var gk, T, gl, gm, gn, dx, cg, gp, dy, gq, gr, dz, dA, dB, dC, gs int32
	var gt, gu, gv, gw, gx, ch, gy, gz, gA, ci, dD, gB, t, gC, dE, bv int32
	var ar, O, gD, bw, gE, gF, gG, gH, gI, bx, gJ, gK, gL, gM, by, cj int32
	var dF, dG, gN, gO, gP, gQ, gR, gS, gT, dH, gU, gV, gW, ck, cl, gX int32
	var dI, gY, gZ, dJ, g0, g1, g2, g3, g4, g5, g6, bz, g7, g8, g9, dK int32
	var ha, Q, hb, hc, cm, hd, he, hf, hg, hh, cn, hi, hj, hk, bA, co int32
	var dL, hl, hm, hn, ho, hp, hq, hr, dM, hs, ht, cp, hu, dN, dO, hv int32
	var hw, dP, hx, hy, hz, hA, hB, hC, hD, cq, hE, hF, hG, dQ, hH, U int32
	var hI, hJ, V, W, dR, bB, bC, bD, hK, hL, hM, dS, ak, dT, dU, ae int32
	var bE, ad, X, hN, hO, bF, cr, cs, ct, hP, hQ, as, hR, bG, dV, cu int32
	var cv, hS, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, hT, dW, hU int32
	var hV, hW, hX, hY, cw, hZ, h0, h1, aE, cx, dX, h2, h3, h4, h5, h6 int32
	var h7, h8, cy, h9, ia, bH, dY, ib, dZ, d0, ic, id, ie, ig, cz, ih int32
	var d1, ii, ij, d2, d3, ik, il, im, in, io, ip, cA, iq, ir, is, it int32
	var iu, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, iv, d4, iw, ix int32
	var iy, iz, iA, cB, iB, iC, iD, aQ, cC, d5, iE, iF, iG, iH, iI, iJ int32
	var iK, cD, iL, iM, bI, d6, iN, d7, d8, iO, iP, iQ, iR, cE, iS, d9 int32
	var iT, iU, ea, eb, iV, iW, iX, iY, iZ, i0, cF, i1, i2, i3, i4, i5 int32
	var aR, aS, al, aT, aU, aV, aW, aX, aY, aZ, a0, i6, ec, i7, i8, i9 int32
	var ja, jb, cG, jc, jd, je, a1, cH, ed, jf, jg, jh, ji, jj, jk, jl int32
	var cI, jm, jn, bJ, ee, jo, ef, eg, jp, jq, jr, js, cJ, jt, eh, ju int32
	var jv, ei, ej, jw, jx, jy, jz, jA, jB, cK, jC, jD, jE, jF, jG, cL int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, jH int32
	var jI, bZ, jJ, jK, jL, cM, am, cN, af, cO, cP, o, an, cQ, Y, Z int32
	var ag, S, a2, ah, ai, jM, ek, jN, jO, R, el, jP, jQ, cR, em, jR int32
	var jS, cS, jT, en, eo, jU, jV, cT, b0, ep, jW, ao, eq, cU, jX, er int32
	var aa, es, a3, jY, cV, et, b1, eu, cW, jZ, ev, ew, ex, ey, j0, ez int32
	var j1, eA, cX, cY, cZ, c0, c1, eB, eC, eD, eE, eF, eG, eH, b2, ap int32
	var a4, a5, c2, a6, a7, a8, a9, j2, eI, j3, j4, b3, j5, eJ, j6, c3 int32
	var j7, b4, eK, c4, b5, j8, j9, ka, c5, b6, kb, kc, b7, kd, ke, kf int32
	var ba, bb, bc, bd, aq, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var kg, eL, kh, ki, kj, kk, kl, c6, km, kn, ko, bp, c7, eM, kp, kq int32
	var kr, ks, kt, ku, kv, c8, kw, kx, b8, eN, ky, eO, eP, kz, kA, kB int32
	var kC, c9, kD, eQ, kE, kF, eR, eS, kG, kH, kI, kJ, kK, kL, da, kM int32
	var kN, kO, kP, kQ, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, kR, kS, kT, kU, kV, kW, u, kX, kY, kZ int32
	P = 0
	eT = m.G1
	if eT == 2 {
		goto t
	}
	db = l0
	e = l1
	v = l2
	c = l3
	d = l4
	g = P
	dc = P
	h = P
	r = P
	N = P
	p = P
	k = P
	i = P
	b9 = P
	s = P
u:
	fd = m.G1
	if fd == 2 {
		goto v
	}
	j = P
w:
	fk = m.G1
	if fk == 0 {
		goto x
	}
	bq = db
	f = dc
y:
	fm = m.G1
	if fm|bq != 0 {
		goto z
	}
	l = v >> 1
A:
	fR = m.G1
	if fR != 0 {
		goto B
	}
	bs = base.B2i32(e == 0)
C:
	fS = m.G1
	if fS == 0 {
		goto D
	}
	cb = bs
	cc = v
	n = N
E:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(j == 1) != 0 {
		goto F
	}
	t = r
G:
	gC = m.G1
	if gC == 0 {
		goto H
	}
	bv = cb
	ar = cc
	O = s
I:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(j == 2) != 0 {
		goto J
	}
	Q = p
K:
	hb = m.G1
	if hb == 0 {
		goto L
	}
M:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(j == 3) != 0 {
		goto N
	}
	U = k
O:
	hI = m.G1
	if hI == 0 {
		goto P
	}
	V = bv
Q:
	W = ar
	dR = d
	bB = g
	bC = h
	bD = i
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hK = m.G1
	if hK == 0 {
		goto S
	}
	ae = dR
	bE = bB
	ad = bC
	X = bD
T:
	hN = m.G1
	if hN == 0 {
		goto U
	}
	ct = bE
V:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(j == 4) != 0 {
		goto W
	}
X:
	as = ct
h:
	hR = m.G1
	if hR == 0 {
		goto Y
	}
	cu = W
	cv = ae
Z:
	hS = m.G1
	if hS == 0 {
		cM = V
		am = e
		cN = cu
		af = c
		cO = cv
		cP = as
		o = f
		an = j
		cQ = ad
		Y = t
		Z = n
		ag = Q
		S = U
		a2 = X
		ah = l
		ai = O
		goto i
	}
	at = V
	au = cu
	av = cv
	aw = as
	ax = ad
	ay = t
	az = n
	aA = Q
	aB = U
	aC = X
	aD = O
c:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(j == 5) != 0 {
		goto aa
	}
ab:
	iu = m.G1
	if iu == 0 {
		goto ac
	}
	aF = at
	aG = au
	aH = av
	aI = aw
	aJ = ax
	aK = ay
	aL = az
	aM = aA
	aN = aB
	aO = aC
	aP = aD
d:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(j == 6) != 0 {
		goto ad
	}
ae:
	i5 = m.G1
	if i5 == 0 {
		goto af
	}
	aR = aF
	aS = aG
	al = aH
	aT = aI
	aU = aJ
	aV = aK
	aW = aL
	aX = aM
	aY = aN
	aZ = aO
	a0 = aP
e:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(j == 7) != 0 {
		goto ag
	}
ah:
	jG = m.G1
	if jG == 0 {
		goto ai
	}
	cL = aR
	bK = e
	bL = aS
	bM = c
	bN = al
	bO = aT
	bP = f
	bQ = j
	bR = aU
	bS = aV
	bT = aW
	bU = aX
	bV = aY
	bW = aZ
	bX = l
	bY = a0
j:
	jH = m.G1
	if jH == 0 {
		goto aj
	}
	bZ = cL
ak:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(bQ == 8) != 0 {
		goto al
	}
am:
	jL = m.G1
	if jL == 0 {
		goto an
	}
	cM = bZ
	am = bK
	cN = bL
	af = bM
	cO = bN
	cP = bO
	o = bP
	an = bQ
	cQ = bR
	Y = bS
	Z = bT
	ag = bU
	S = bV
	a2 = bW
	ah = bX
	ai = bY
i:
	jM = m.G1
	if jM == 0 {
		goto ao
	}
	b2 = cM
	ap = am
	a4 = cN
	a5 = af
	c2 = cO
	a6 = cP
	a7 = cQ
	a8 = ag
	a9 = a2
ap:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(an == 9) != 0 {
		goto aq
	}
	b3 = c2
ar:
	j5 = m.G1
	if j5 == 0 {
		goto as
	}
	c3 = b2
at:
	j7 = m.G1
	if j7 == 0 {
		goto au
	}
	c4 = c3
	b5 = b3
av:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(an == 10) != 0 {
		goto aw
	}
ax:
	ka = m.G1
	if ka == 0 {
		goto ay
	}
	c5 = c4
	b6 = b5
k:
	kb = m.G1
	if kb == 0 {
		goto az
	}
	b7 = c5
aA:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(an == 11) != 0 {
		goto aB
	}
aC:
	kf = m.G1
	if kf == 0 {
		goto aD
	}
	ba = b7
	bb = ap
	bc = a4
	bd = a5
	aq = b6
	be = a6
	bf = o
	bg = an
	bh = a7
	bi = Y
	bj = Z
	bk = a8
	bl = S
	bm = a9
	bn = ah
	bo = ai
b:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(bg == 12) != 0 {
		goto aE
	}
aF:
	kQ = m.G1
	if kQ == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 60
	eX = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(q)))
	eZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	e3 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	e4 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	e5 = *(*int32)(unsafe.Add(a, uint32(q)+32))
	e6 = *(*int32)(unsafe.Add(a, uint32(q)+36))
	e7 = *(*int32)(unsafe.Add(a, uint32(q)+40))
	e8 = *(*int32)(unsafe.Add(a, uint32(q)+44))
	e9 = *(*int32)(unsafe.Add(a, uint32(q)+48))
	fa = *(*int32)(unsafe.Add(a, uint32(q)+52))
	fb = *(*int32)(unsafe.Add(a, uint32(q)+56))
	fc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	db = eY
	e = fc
	v = eZ
	c = e0
	d = e1
	g = e2
	dc = e3
	h = e4
	r = e6
	N = e5
	p = e7
	k = e8
	i = e9
	b9 = fa
	s = fb
	goto u
a:
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = L
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 4
	kW = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(u)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = K
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + 60
	m.StepsLeft = b
	return 0
v:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	j = fj
	goto w
x:
	fl = m.G0
	dd = fl - 32
	m.G0 = dd
	bq = base.B2i32(v&1 == 0)
	f = dd
	goto y
z:
	fn = m.G1
	de = 0
	if base.B2i32(fn == de)|base.B2i32(j == de) != 0 {
		goto aH
	}
	dk = b9
aI:
	l = dk
	goto A
aH:
	fo = m.G1
	if fo == 2 {
		goto aJ
	}
	br = v
aK:
	fv = m.G1
	fw = m.G1
	if fw == 2 {
		goto aL
	}
	df = 0
aM:
	if base.B2i32(fv == 0)|base.B2i32(df == 0) != 0 {
		goto aN
	}
	dh = br
aO:
	fF = m.G1
	if fF == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fQ = m.G1
	if fQ == 1 {
		w = bq
		x = e
		y = v
		z = c
		A = d
		B = g
		C = f
		D = h
		E = r
		F = N
		G = p
		H = k
		I = i
		J = b9
		K = s
		L = 0
		goto a
	}
	dk = dj
	goto aI
aJ:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	br = fu
	goto aK
aQ:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = dg
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	di = 4
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + di
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = br
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + di
	dj = 0
	goto l
aL:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	df = fC
	goto aM
aN:
	dg = 0
	m.StepsLeft = b - 1
	fD = Fn7510(m, br, dg)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		goto aQ
	}
	dh = fD
	goto aO
aP:
	dj = dh
	goto l
B:
	bs = bq
	goto C
D:
	if bs != 0 {
		at = bs
		au = v
		av = d
		aw = g
		ax = h
		ay = r
		az = N
		aA = p
		aB = k
		aC = i
		aD = s
		goto c
	}
	dl = e & 3
	if dl != 0 {
		at = dl
		au = v
		av = d
		aw = g
		ax = h
		ay = r
		az = N
		aA = p
		aB = k
		aC = i
		aD = s
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(e)))
	fT = base.B2i32(dm&31 != 5)
	if dm&31 != 5 {
		at = fT
		au = v
		av = d
		aw = g
		ax = h
		ay = r
		az = N
		aA = p
		aB = k
		aC = i
		aD = s
		goto c
	}
	fU = base.B2i32(c == 0)
	if c == 0 {
		aF = fU
		aG = v
		aH = d
		aI = g
		aJ = h
		aK = r
		aL = N
		aM = p
		aN = k
		aO = i
		aP = s
		goto d
	}
	dn = c & 3
	if dn != 0 {
		aF = dn
		aG = v
		aH = d
		aI = g
		aJ = h
		aK = r
		aL = N
		aM = p
		aN = k
		aO = i
		aP = s
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	fV = base.B2i32(do&31 != 5)
	if do&31 != 5 {
		aF = fV
		aG = v
		aH = d
		aI = g
		aJ = h
		aK = r
		aL = N
		aM = p
		aN = k
		aO = i
		aP = s
		goto d
	}
	fW = base.B2i32(d == 0)
	if d == 0 {
		aR = fW
		aS = v
		al = d
		aT = g
		aU = h
		aV = r
		aW = N
		aX = p
		aY = k
		aZ = i
		a0 = s
		goto e
	}
	dp = d & 3
	if dp != 0 {
		aR = dp
		aS = v
		al = d
		aT = g
		aU = h
		aV = r
		aW = N
		aX = p
		aY = k
		aZ = i
		a0 = s
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	fX = base.B2i32(ab&31 != 7)
	if ab&31 != 7 {
		aR = fX
		aS = ab
		al = d
		aT = g
		aU = h
		aV = r
		aW = N
		aX = p
		aY = k
		aZ = i
		a0 = s
		goto e
	}
	if ab&8192 != 0 {
		goto aR
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fY = base.B2i32(4096 < bt)
	if 4096 < bt {
		cL = fY
		bK = e
		bL = ab
		bM = c
		bN = d
		bO = g
		bP = f
		bQ = j
		bR = h
		bS = r
		bT = bt
		bU = p
		bV = k
		bW = i
		bX = l
		bY = s
		goto j
	}
	ca = bt
aS:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dr = base.B2i32(65537 <= dq)
	if 65537 <= dq {
		cL = dr
		bK = e
		bL = ab
		bM = c
		bN = d
		bO = g
		bP = f
		bQ = j
		bR = h
		bS = r
		bT = ca
		bU = p
		bV = k
		bW = i
		bX = l
		bY = s
		goto j
	}
	cb = dr
	cc = ab
	n = ca
	goto E
aR:
	ca = int32(uint32(ab)>>15) & 127
	goto aS
F:
	cd = 0
	f0 = m.G1
	if f0 == 2 {
		goto aT
	}
	ac = d
	ds = cd
	dt = cd
aU:
	f8 = m.G1
	if f8 == 2 {
		goto aV
	}
	cf = cd
aW:
	gf = m.G1
	if gf == 0 {
		goto aX
	}
	bu = ds
	aj = dt
aY:
	gi = m.G1
	dw = 0
	if base.B2i32(gi == dw)|base.B2i32(cf == dw) != 0 {
		goto aZ
	}
	T = bu
a0:
	gl = m.G1
	if gl == 0 {
		goto a1
	}
	cg = ac
a2:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(cf == 1) != 0 {
		goto a3
	}
a4:
	gr = m.G1
	if gr == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dD = 1
	gB = m.G1
	if gB == dD {
		w = cb
		x = e
		y = cc
		z = c
		A = d
		B = g
		C = f
		D = h
		E = r
		F = n
		G = p
		H = k
		I = i
		J = l
		K = s
		L = dD
		goto a
	}
	t = ci
	goto G
aT:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 12
	f4 = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(ce)))
	f6 = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	ac = f5
	ds = f7
	dt = f6
	goto aU
m:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = dC
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = dA
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = aj
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 12
	ci = 0
	goto f
aV:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	cf = ge
	goto aW
aX:
	du = *(*int32)(unsafe.Add(a, uint32(ac)))
	if du&8192 != 0 {
		goto a6
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	dv = gg
a7:
	gh = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = gh
	aj = dv
	goto aY
a6:
	dv = int32(uint32(du)>>15) & 127
	goto a7
aZ:
	m.StepsLeft = b - 1
	gj = Fn4026(m, bu, aj)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		dA = ac
		dB = bu
		dC = 0
		goto m
	}
	T = gj
	goto a0
a1:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if gm&32 != 0 {
		goto a8
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	dx = gn
a9:
	cg = dx
	goto a2
a8:
	dx = ac + 12
	goto a9
a3:
	m.StepsLeft = b - 1
	Fn4030(m, T, 0, aj, cg, T)
	a = m.M
	b = m.StepsLeft
	dy = 1
	gq = m.G1
	if gq == dy {
		dA = cg
		dB = T
		dC = dy
		goto m
	}
	goto a4
a5:
	dz = *(*int32)(unsafe.Add(a, uint32(T)))
	if dz&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(T+12))) = aj
		ci = T
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dz&-4161537 | aj<<15
	ci = T
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = t
	dE = n * 12
	bv = dE
	ar = 0
	O = dE + 32
	goto I
J:
	bw = 0
	gE = m.G1
	if gE == 2 {
		goto ba
	}
	by = bw
	cj = O
	dF = bw
	dG = bw
bb:
	gN = m.G1
	if gN == 2 {
		goto bc
	}
	dH = bw
bd:
	gU = m.G1
	if gU == 0 {
		goto be
	}
	ck = dF
	cl = dG
bf:
	gX = m.G1
	dI = 0
	if base.B2i32(gX == dI)|base.B2i32(dH == dI) != 0 {
		goto bg
	}
	dJ = by
bh:
	g0 = m.G1
	if g0 == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ha = m.G1
	if ha == 1 {
		w = bv
		x = e
		y = ar
		z = c
		A = d
		B = g
		C = f
		D = h
		E = t
		F = n
		G = p
		H = k
		I = i
		J = l
		K = O
		L = 2
		goto a
	}
	Q = dK
	goto K
ba:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 16
	gI = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	gK = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	by = gJ
	cj = gK
	dF = gM
	dG = gL
	goto bb
bj:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = 0
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = by
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = ck
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 16
	dK = 0
	goto n
bc:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	dH = gT
	goto bd
be:
	gV = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	gW = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	ck = gV
	cl = gW
	goto bf
bg:
	m.StepsLeft = b - 1
	gY = Fn9554(m, ck, by, cj, cl)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		goto bj
	}
	dJ = gY
	goto bh
bi:
	dK = dJ
	goto n
L:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Q
	goto M
N:
	cm = 0
	hd = m.G1
	if hd == 2 {
		goto bk
	}
	bA = cm
	co = 65536
	dL = cm
bl:
	hl = m.G1
	if hl == 2 {
		goto bm
	}
	dM = cm
bn:
	hs = m.G1
	if hs == 0 {
		goto bo
	}
	cp = dL
bp:
	hu = m.G1
	dN = 0
	if base.B2i32(hu == dN)|base.B2i32(dM == dN) != 0 {
		goto bq
	}
	dP = bA
br:
	hx = m.G1
	if hx == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hH = m.G1
	if hH == 1 {
		w = bv
		x = e
		y = ar
		z = c
		A = d
		B = g
		C = f
		D = h
		E = t
		F = n
		G = Q
		H = k
		I = i
		J = l
		K = O
		L = 3
		goto a
	}
	U = dQ
	goto O
bk:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 12
	hh = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(cn)))
	hj = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	bA = hi
	co = hj
	dL = hk
	goto bl
bt:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = dO
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = bA
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = cp
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 12
	dQ = 0
	goto o
bm:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	dM = hr
	goto bn
bo:
	ht = *(*int32)(unsafe.Add(a, _consts[1]))
	cp = ht
	goto bp
bq:
	dO = 0
	m.StepsLeft = b - 1
	hv = Fn9585(m, cp, bA, co, dO)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		goto bt
	}
	dP = hv
	goto br
bs:
	dQ = dP
	goto o
P:
	hJ = base.B2i32(n <= 0)
	if n <= 0 {
		cM = hJ
		am = e
		cN = ar
		af = c
		cO = d
		cP = g
		o = f
		an = j
		cQ = h
		Y = t
		Z = n
		ag = Q
		S = U
		a2 = i
		ah = l
		ai = O
		goto i
	}
	V = t + 12
	goto Q
S:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if hL&32 != 0 {
		goto bu
	}
	hM = *(*int32)(unsafe.Add(a, uint32(t)+20))
	dS = hM
bv:
	ak = *(*int32)(unsafe.Add(a, uint32(dS+W<<2)))
	if ak == 0 {
		ba = V
		bb = e
		bc = W
		bd = c
		aq = ak
		be = bB
		bf = f
		bg = j
		bh = bC
		bi = t
		bj = n
		bk = Q
		bl = U
		bm = bD
		bn = l
		bo = O
		goto b
	}
	if ak&3 != 0 {
		ba = V
		bb = e
		bc = W
		bd = c
		aq = ak
		be = bB
		bf = f
		bg = j
		bh = bC
		bi = t
		bj = n
		bk = Q
		bl = U
		bm = bD
		bn = l
		bo = O
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ak)))
	dU = dT & 31
	ae = ak
	bE = base.B2i32(dU == 12)
	ad = dT
	X = dU
	goto T
bu:
	dS = V
	goto bv
U:
	if bE == 0 {
		goto bw
	}
	hO = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	bF = hO & -2
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bF == 25404948 {
		as = bF
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bF)+52))
	if cr != 0 {
		bF = cr
		goto bx
	}
	if X != 5 {
		ba = V
		bb = e
		bc = W
		bd = c
		aq = ae
		be = cr
		bf = f
		bg = j
		bh = ad
		bi = t
		bj = n
		bk = Q
		bl = U
		bm = X
		bn = l
		bo = O
		goto b
	}
by:
	cs = ad & 2048
	if cs != 0 {
		as = cs
		goto h
	}
	ct = cs
	goto V
bw:
	if X != 5 {
		ba = V
		bb = e
		bc = W
		bd = c
		aq = ae
		be = bE
		bf = f
		bg = j
		bh = ad
		bi = t
		bj = n
		bk = Q
		bl = U
		bm = X
		bn = l
		bo = O
		goto b
	}
	goto by
W:
	m.StepsLeft = b - 1
	Fn9598(m, ae)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		w = V
		x = e
		y = W
		z = c
		A = ae
		B = ct
		C = f
		D = ad
		E = t
		F = n
		G = Q
		H = U
		I = X
		J = l
		K = O
		L = 4
		goto a
	}
	goto X
Y:
	bG = W + 1
	dV = base.B2i32(n != bG)
	if n != bG {
		W = bG
		dR = dV
		bB = as
		bC = ad
		bD = X
		goto R
	}
	cu = bG
	cv = dV
	goto Z
aa:
	dW = 0
	hU = m.G1
	if hU == 2 {
		goto bz
	}
	aE = e
	cx = 5
	dX = dW
bA:
	h2 = m.G1
	if h2 == 2 {
		goto bB
	}
	cy = dW
bC:
	h9 = m.G1
	ia = m.G1
	if ia != 0 {
		goto bD
	}
	bH = base.B2i32(aE != 10)
bE:
	if bH != 0 {
		goto bF
	}
	dY = 1
bG:
	if dY != 0 {
		goto bH
	}
bI:
	ie = m.G1
	if ie == 0 {
		goto bJ
	}
	cz = bH
bK:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(cy == 1) != 0 {
		goto bL
	}
bM:
	ij = m.G1
	if ij == 0 {
		goto bN
	}
bO:
	it = m.G1
	if it == 1 {
		w = at
		x = e
		y = au
		z = c
		A = av
		B = aw
		C = f
		D = ax
		E = ay
		F = az
		G = aA
		H = aB
		I = aC
		J = l
		K = aD
		L = 5
		goto a
	}
	goto ab
bz:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 12
	hY = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = *(*int32)(unsafe.Add(a, uint32(cw)))
	h0 = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	aE = hZ
	cx = h0
	dX = h1
	goto bA
p:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = d3
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aE
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = d2
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 12
	goto bO
bB:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	cy = h8
	goto bC
bD:
	bH = dX
	goto bE
bF:
	dY = h9
	goto bG
bH:
	ib = m.G1
	dZ = 0
	if base.B2i32(ib == dZ)|base.B2i32(cy == dZ) != 0 {
		goto bP
	}
bQ:
	id = m.G1
	if id == 0 {
		goto bR
	}
	goto bI
bP:
	d0 = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, d0)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		d2 = bH
		d3 = d0
		goto p
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	m.StepsLeft = b - 1
	ig = Fn5143(m, aE)
	a = m.M
	b = m.StepsLeft
	cz = ig
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn5142(m, aE, cz, cx)
	a = m.M
	b = m.StepsLeft
	d1 = 1
	ii = m.G1
	if ii == d1 {
		d2 = cz
		d3 = d1
		goto p
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	d4 = 0
	iw = m.G1
	if iw == 2 {
		goto bS
	}
	aQ = c
	cC = 5
	d5 = d4
bT:
	iE = m.G1
	if iE == 2 {
		goto bU
	}
	cD = d4
bV:
	iL = m.G1
	iM = m.G1
	if iM != 0 {
		goto bW
	}
	bI = base.B2i32(aQ != 10)
bX:
	if bI != 0 {
		goto bY
	}
	d6 = 1
bZ:
	if d6 != 0 {
		goto b0
	}
b1:
	iQ = m.G1
	if iQ == 0 {
		goto b2
	}
	cE = bI
b3:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(cD == 1) != 0 {
		goto b4
	}
b5:
	iU = m.G1
	if iU == 0 {
		goto b6
	}
b7:
	i4 = m.G1
	if i4 == 1 {
		w = aF
		x = e
		y = aG
		z = c
		A = aH
		B = aI
		C = f
		D = aJ
		E = aK
		F = aL
		G = aM
		H = aN
		I = aO
		J = l
		K = aP
		L = 6
		goto a
	}
	goto ae
bS:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 12
	iA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iB = *(*int32)(unsafe.Add(a, uint32(cB)))
	iC = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	aQ = iB
	cC = iC
	d5 = iD
	goto bT
q:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = eb
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aQ
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = ea
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 12
	goto b7
bU:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 4
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	cD = iK
	goto bV
bW:
	bI = d5
	goto bX
bY:
	d6 = iL
	goto bZ
b0:
	iN = m.G1
	d7 = 0
	if base.B2i32(iN == d7)|base.B2i32(cD == d7) != 0 {
		goto b8
	}
b9:
	iP = m.G1
	if iP == 0 {
		goto ca
	}
	goto b1
b8:
	d8 = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, d8)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		ea = bI
		eb = d8
		goto q
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	m.StepsLeft = b - 1
	iR = Fn5143(m, aQ)
	a = m.M
	b = m.StepsLeft
	cE = iR
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn5142(m, aQ, cE, cC)
	a = m.M
	b = m.StepsLeft
	d9 = 1
	iT = m.G1
	if iT == d9 {
		ea = cE
		eb = d9
		goto q
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ec = 0
	i7 = m.G1
	if i7 == 2 {
		goto cb
	}
	a1 = al
	cH = 7
	ed = ec
cc:
	jf = m.G1
	if jf == 2 {
		goto cd
	}
	cI = ec
ce:
	jm = m.G1
	jn = m.G1
	if jn != 0 {
		goto cf
	}
	bJ = base.B2i32(a1 != 10)
cg:
	if bJ != 0 {
		goto ch
	}
	ee = 1
ci:
	if ee != 0 {
		goto cj
	}
ck:
	jr = m.G1
	if jr == 0 {
		goto cl
	}
	cJ = bJ
cm:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(cI == 1) != 0 {
		goto cn
	}
co:
	jv = m.G1
	if jv == 0 {
		goto cp
	}
cq:
	jF = m.G1
	if jF == 1 {
		w = aR
		x = e
		y = aS
		z = c
		A = al
		B = aT
		C = f
		D = aU
		E = aV
		F = aW
		G = aX
		H = aY
		I = aZ
		J = l
		K = a0
		L = 7
		goto a
	}
	goto ah
cb:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 12
	jb = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(jb)))
	jc = *(*int32)(unsafe.Add(a, uint32(cG)))
	jd = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	je = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	a1 = jc
	cH = jd
	ed = je
	goto cc
r:
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = ej
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 4
	jB = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = a1
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = ei
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 12
	goto cq
cd:
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji - 4
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	cI = jl
	goto ce
cf:
	bJ = ed
	goto cg
ch:
	ee = jm
	goto ci
cj:
	jo = m.G1
	ef = 0
	if base.B2i32(jo == ef)|base.B2i32(cI == ef) != 0 {
		goto cr
	}
cs:
	jq = m.G1
	if jq == 0 {
		goto ct
	}
	goto ck
cr:
	eg = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, eg)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		ei = bJ
		ej = eg
		goto r
	}
	goto cs
ct:
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	m.StepsLeft = b - 1
	js = Fn5143(m, a1)
	a = m.M
	b = m.StepsLeft
	cJ = js
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn5142(m, a1, cJ, cH)
	a = m.M
	b = m.StepsLeft
	eh = 1
	ju = m.G1
	if ju == eh {
		ei = cJ
		ej = eh
		goto r
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	jI = *(*int32)(unsafe.Add(a, _consts[2]))
	bZ = jI
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5099(m, bZ, 25273788, 0)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		w = bZ
		x = bK
		y = bL
		z = bM
		A = bN
		B = bO
		C = bP
		D = bR
		E = bS
		F = bT
		G = bU
		H = bV
		I = bW
		J = bX
		K = bY
		L = 8
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	ek = ag + 16
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if jN&32 != 0 {
		goto cu
	}
	R = ek
cv:
	el = am + 16
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if jP&32 != 0 {
		goto cw
	}
	cR = el
cx:
	em = af + 16
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if jR&32 != 0 {
		goto cy
	}
	cS = em
cz:
	jT = *(*int32)(unsafe.Add(a, uint32(am)+12))
	en = S + 16
	eo = *(*int32)(unsafe.Add(a, uint32(af)+12))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if jU&32 != 0 {
		goto cA
	}
	cT = en
cB:
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = 65536
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = cT
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = eo
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cS
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = jT
	*(*int32)(unsafe.Add(a, uint32(R))) = cR
	if 0 < Z {
		goto cC
	}
	eB = cS
	eC = af
	eD = cR
	eE = cT
	eF = eo
	eG = ag
	eH = a2
cD:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	b2 = o + 16
	ap = o + 12
	a4 = eB
	a5 = eC
	c2 = eD
	a6 = eE
	a7 = eF
	a8 = eG
	a9 = eH
	goto ap
cu:
	jO = *(*int32)(unsafe.Add(a, uint32(ek)))
	R = jO
	goto cv
cw:
	jQ = *(*int32)(unsafe.Add(a, uint32(el)))
	cR = jQ
	goto cx
cy:
	jS = *(*int32)(unsafe.Add(a, uint32(em)))
	cS = jS
	goto cz
cA:
	jV = *(*int32)(unsafe.Add(a, uint32(en)))
	cT = jV
	goto cB
cC:
	b0 = R + 32
	ep = Y + 12
	jW = *(*int32)(unsafe.Add(a, uint32(Y)))
	ao = 0
	eq = ag
	cU = a2
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jW&8192 != 0 {
		goto cF
	}
	jX = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	er = jX
cG:
	aa = *(*int32)(unsafe.Add(a, uint32(er+ao<<2)))
	es = aa & 3
	if aa == 0 {
		b1 = cU
		goto g
	}
	if es != 0 {
		b1 = cU
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if a3&31 != 12 {
		b1 = a3
		goto g
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	cV = jY & -2
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cV == 25404948 {
		goto cI
	}
	et = *(*int32)(unsafe.Add(a, uint32(cV)+52))
	if et != 0 {
		cV = et
		goto cH
	}
	b1 = a3
g:
	eu = aa + 16
	cW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cW&8192 != 0 {
		goto cJ
	}
	ev = eu
cK:
	*(*int32)(unsafe.Add(a, uint32(ao*12+b0))) = ev
	ew = 1
	if es != 0 {
		goto cL
	}
	ex = int32(uint32(cW)>>11) & ew
cM:
	if aa != 0 {
		goto cN
	}
	ey = 1
cO:
	j0 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	eA = ey
	cX = cW
	cY = b1
	cZ = j0
cP:
	c0 = ao*12 + b0
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = cZ
	c1 = ao + 1
	if Z != c1 {
		ao = c1
		eq = cX
		cU = cY
		goto cE
	}
	eB = cZ
	eC = ep
	eD = c1
	eE = b0
	eF = c0
	eG = cX
	eH = cY
	goto cD
cF:
	er = ep
	goto cG
cI:
	ez = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	*(*int32)(unsafe.Add(a, uint32(b0+ao*12))) = ez + 16
	j1 = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	eA = int32(uint32(a3)>>11) & 1
	cX = eq
	cY = a3
	cZ = j1
	goto cP
cJ:
	jZ = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = jZ
	goto cK
cL:
	ex = ew
	goto cM
cN:
	ey = ex
	goto cO
aq:
	eI = 1
	m.StepsLeft = b - 1
	j3 = Fn12544(m, 1196578114, b2, eI, ap)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == eI {
		w = b2
		x = ap
		y = a4
		z = a5
		A = c2
		B = a6
		C = o
		D = a7
		E = Y
		F = Z
		G = a8
		H = S
		I = a9
		J = ah
		K = ai
		L = 9
		goto a
	}
	b3 = j3
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 28
	eJ = o + 24
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = eJ
	j6 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	c3 = j6
	goto at
au:
	if b3 != 0 {
		c5 = c3
		b6 = b3
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eK = base.B2i32(uint32(b4-65537) < 4294901760)
	if uint32(b4-65537) < 4294901760 {
		c5 = eK
		b6 = b4
		goto k
	}
	c4 = eK
	b5 = b4
	goto av
aw:
	m.StepsLeft = b - 1
	Fn9595(m, S, b5)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		w = c4
		x = ap
		y = a4
		z = a5
		A = b5
		B = a6
		C = o
		D = a7
		E = Y
		F = Z
		G = a8
		H = S
		I = a9
		J = ah
		K = ai
		L = 10
		goto a
	}
	goto ax
ay:
	m.G0 = o + 32
	m.StepsLeft = b
	return S
az:
	kc = *(*int32)(unsafe.Add(a, _consts[3]))
	b7 = kc
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5099(m, b7, 25291726, 0)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		w = b7
		x = ap
		y = a4
		z = a5
		A = b6
		B = a6
		C = o
		D = a7
		E = Y
		F = Z
		G = a8
		H = S
		I = a9
		J = ah
		K = ai
		L = 11
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	eL = 0
	kh = m.G1
	if kh == 2 {
		goto cQ
	}
	bp = aq
	c7 = 5
	eM = eL
cR:
	kp = m.G1
	if kp == 2 {
		goto cS
	}
	c8 = eL
cT:
	kw = m.G1
	kx = m.G1
	if kx != 0 {
		goto cU
	}
	b8 = base.B2i32(bp != 10)
cV:
	if b8 != 0 {
		goto cW
	}
	eN = 1
cX:
	if eN != 0 {
		goto cY
	}
cZ:
	kB = m.G1
	if kB == 0 {
		goto c0
	}
	c9 = b8
c1:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(c8 == 1) != 0 {
		goto c2
	}
c3:
	kF = m.G1
	if kF == 0 {
		goto c4
	}
c5:
	kP = m.G1
	if kP == 1 {
		w = ba
		x = bb
		y = bc
		z = bd
		A = aq
		B = be
		C = bf
		D = bh
		E = bi
		F = bj
		G = bk
		H = bl
		I = bm
		J = bn
		K = bo
		L = 12
		goto a
	}
	goto aF
cQ:
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk - 12
	kl = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(kl)))
	km = *(*int32)(unsafe.Add(a, uint32(c6)))
	kn = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	bp = km
	c7 = kn
	eM = ko
	goto cR
s:
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = eS
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + 4
	kL = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(da))) = bp
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = eR
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO + 12
	goto c5
cS:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 4
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	c8 = kv
	goto cT
cU:
	b8 = eM
	goto cV
cW:
	eN = kw
	goto cX
cY:
	ky = m.G1
	eO = 0
	if base.B2i32(ky == eO)|base.B2i32(c8 == eO) != 0 {
		goto c6
	}
c7:
	kA = m.G1
	if kA == 0 {
		goto c8
	}
	goto cZ
c6:
	eP = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, eP)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		eR = b8
		eS = eP
		goto s
	}
	goto c7
c8:
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	m.StepsLeft = b - 1
	kC = Fn5143(m, bp)
	a = m.M
	b = m.StepsLeft
	c9 = kC
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn5142(m, bp, c9, c7)
	a = m.M
	b = m.StepsLeft
	eQ = 1
	kE = m.G1
	if kE == eQ {
		eR = c9
		eS = eQ
		goto s
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn679(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, cc, cd, ce, cf, cg, e, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, c, f, d, aT, an, ao, aU, n, o, ap, p, cs, ct, cu int32
	var cv, cw, cx, cy, q, cz, aV, aW, aq, r, cA, aX, cB, cC, ar, cD int32
	var as, cE, at, aY, au, av, cF, cG, cH, aZ, Q, I, R, h, cI, a0 int32
	var cJ, a1, a2, a3, S, aw, cK, a4, cL, cM, l, T, cN, a5, U, t int32
	var cO, a6, cP, a7, a8, a9, V, ax, cQ, cR, cS, u, W, cT, cU, X int32
	var cV, cW, ba, Y, cX, bb, cY, Z, i, ay, j, az, cZ, c0, c1, aA int32
	var c2, bc, c3, J, aa, v, c4, aB, K, L, N, c5, c6, c7, bd, be int32
	var bf, bg, bh, c8, aC, bi, bj, c9, ab, bk, bl, ac, da, bm, aD, bn int32
	var aE, bo, bp, s, aF, ad, aG, w, aH, x, bq, br, bs, bt, aI, ae int32
	var bu, af, O, bv, bw, bx, by, aJ, aK, bz, bA, bB, bC, bD, aL, ag int32
	var bE, aM, bF, db, bG, bH, bI, dc, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, aN, bY, bZ, dd, b0, aO, P, de, aP int32
	var ah, df, ai, aj, dg, b1, b2, ak, aQ, dh, al, am, b3, di, dj, dk int32
	var b4, dl, dm, b5, b6, dn, b7, b8, do, dp, y, z, A, B, C, D int32
	var E, F, G, H, dq, dr, ds, dt, du, dv, g, dw, dx, dy int32
	var aR, dz, dA, dB, dC, dD, dE, b9, dF, dG, ca, cb, aS, dH int64
	k = 0
	cc = m.G1
	if cc == 2 {
		goto g
	}
	c = l0
	f = l1
	d = l2
	aT = k
	an = k
	ao = k
	aU = k
	n = k
	o = k
	ap = k
	p = k
h:
	cs = m.G1
	if cs == 2 {
		goto i
	}
	q = k
j:
	cz = m.G1
	if cz == 0 {
		goto k
	}
	aq = aT
	r = aU
l:
	cA = m.G1
	aX = 0
	if base.B2i32(cA == aX)|base.B2i32(q == aX) != 0 {
		goto m
	}
	ar = aq
n:
	cD = m.G1
	if cD != 0 {
		goto o
	}
	as = base.B2i32(ar == 0)
p:
	cE = m.G1
	if cE == 0 {
		goto q
	}
	Q = as
	I = an
	R = ao
	h = ap
r:
	cI = m.G1
	if cI == 0 {
		goto s
	}
	S = f
	aw = Q
t:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(q == 1) != 0 {
		goto u
	}
v:
	cM = m.G1
	if cM == 0 {
		goto a
	}
	l = S
	T = aw
c:
	cN = m.G1
	if cN == 0 {
		goto w
	}
	U = T
	t = R
x:
	cO = m.G1
	if cO == 0 {
		goto y
	}
	V = d
	ax = U
z:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(q == 2) != 0 {
		goto A
	}
B:
	cS = m.G1
	if cS == 0 {
		goto a
	}
	u = V
	W = ax
d:
	cT = m.G1
	if cT == 0 {
		goto C
	}
	Z = l
	i = u
	ay = W
	j = I
	az = t
D:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(q == 3) != 0 {
		goto E
	}
	aA = Z
F:
	c2 = m.G1
	if c2 == 0 {
		goto G
	}
	J = aA
	aa = ay
	v = az
H:
	c4 = m.G1
	if c4 == 0 {
		goto I
	}
	K = aa
	L = n
	N = p
J:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(q == 4) != 0 {
		goto K
	}
L:
	c7 = m.G1
	if c7 == 0 {
		goto M
	}
	bf = K
	bg = L
	bh = N
N:
	c8 = m.G1
	if c8 == 0 {
		goto O
	}
	bJ = J
	bK = i
	bL = bf
	bM = j
	bN = v
	bO = bg
	bP = o
	bQ = h
	bR = bh
P:
	bS = bJ
	bT = bK
	bU = bL
	bV = bM
	bW = bN
	bX = bO
	aN = bP
	bY = bQ
	bZ = bR
Q:
	dd = m.G1
	if dd == 0 {
		goto R
	}
	aO = bS
	P = bT
S:
	de = m.G1
	if de == 0 {
		goto T
	}
	aP = aO
	ah = bV
U:
	df = m.G1
	if df == 0 {
		goto V
	}
	al = aP
	am = P
	b3 = aN
W:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(q == 5) != 0 {
		goto X
	}
	b4 = am
Y:
	dl = m.G1
	if dl == 0 {
		goto Z
	}
	b6 = al
aa:
	dn = m.G1
	if dn == 0 {
		goto ab
	}
f:
	do = m.G1
	if do == 0 {
		goto ac
	}
a:
	dp = m.G1
	if dp == 0 {
		goto ad
	}
ae:
	m.StepsLeft = b
	return
g:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 44
	cg = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+28))
	co = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ch
	f = cr
	d = ci
	aT = cj
	an = ck
	ao = cl
	aU = cm
	n = cn
	o = co
	ap = cp
	p = cq
	goto h
b:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = H
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = G
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 44
	m.StepsLeft = b
	return
i:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	q = cy
	goto j
k:
	aV = m.G0
	aW = aV - 256
	m.G0 = aW
	aq = aV
	r = aW
	goto l
m:
	m.StepsLeft = b - 1
	cB = Fn665(m, c, f, d, 3)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		y = f
		z = d
		A = aq
		B = an
		C = ao
		D = n
		E = o
		F = ap
		G = p
		H = 0
		goto b
	}
	ar = cB
	goto n
o:
	as = ar
	goto p
q:
	if as != 0 {
		goto a
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	aY = base.I32_extend16_s(at)
	if at == 1 {
		goto e
	}
	if at == 65535 {
		goto e
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if au == 65535 {
		goto e
	}
	if au != 1 {
		goto af
	}
e:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	cF = int32(*(*int16)(unsafe.Add(a, uint32(d)+12)))
	if base.B2i32(aY <= av) != base.B2i32(av < cF) {
		goto ag
	}
	cH = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cH)
	goto a
af:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = base.B2i32(aZ != 1)
	I = au
	R = aY
	h = aZ
	goto r
ag:
	cG = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cG)
	goto a
s:
	if Q != 0 {
		l = f
		T = Q
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cJ = base.B2i32(a0 != 1)
	if a0 != 1 {
		l = f
		T = cJ
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = base.B2i32(a1 != 1)
	if a1 != 1 {
		l = f
		T = a2
		goto c
	}
	if 0 < R {
		goto ah
	}
	a3 = -10
ai:
	S = a3
	aw = a2
	goto t
ah:
	a3 = 10
	goto ai
u:
	m.StepsLeft = b - 1
	Fn680(m, c, d, S)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cL = m.G1
	if cL == a4 {
		y = S
		z = d
		A = aw
		B = I
		C = R
		D = n
		E = o
		F = h
		G = p
		H = a4
		goto b
	}
	goto v
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = base.B2i32(a5 != 1)
	t = a5
	goto x
y:
	if U != 0 {
		u = d
		W = U
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cP = base.B2i32(a6 != 1)
	if a6 != 1 {
		u = d
		W = cP
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a8 = base.B2i32(a7 != 1)
	if a7 != 1 {
		u = d
		W = a8
		goto d
	}
	if 0 < base.I32_extend16_s(I) {
		goto aj
	}
	a9 = -10
ak:
	V = a9
	ax = a8
	goto z
aj:
	a9 = 10
	goto ak
A:
	m.StepsLeft = b - 1
	Fn680(m, c, l, V)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		y = l
		z = V
		A = ax
		B = I
		C = t
		D = n
		E = o
		F = h
		G = p
		H = 2
		goto b
	}
	goto B
C:
	cU = base.B2i32(uint32(h) < uint32(t))
	if uint32(h) < uint32(t) {
		goto al
	}
	X = l
am:
	cV = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cV
	cW = int32(*(*int16)(unsafe.Add(a, uint32(X)+12)))
	ba = base.B2i32(cW <= 0)
	if uint32(h) < uint32(t) {
		goto an
	}
	Y = u
ao:
	cX = int32(*(*int16)(unsafe.Add(a, uint32(Y)+12)))
	if ba^base.B2i32(0 < cX) != 0 {
		goto ap
	}
	bb = -2
aq:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bb)
	cY = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	Z = cY
	i = Y
	ay = ba
	j = X
	az = cU
	goto D
al:
	X = u
	goto am
an:
	Y = l
	goto ao
ap:
	bb = 2
	goto aq
E:
	m.StepsLeft = b - 1
	c0 = Fn666(m, c, Z)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		y = Z
		z = i
		A = ay
		B = j
		C = az
		D = n
		E = o
		F = h
		G = p
		H = 3
		goto b
	}
	aA = c0
	goto F
G:
	if aA == 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	J = c3
	aa = base.B2i32(uint32(bc) < 450)
	v = bc
	goto H
I:
	if aa != 0 {
		bf = aa
		bg = n
		bh = p
		goto N
	}
	aB = 16
	K = c + aB
	L = i + aB
	N = j + aB
	goto J
K:
	m.StepsLeft = b - 1
	Fn681(m, J, v, N, L, K)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		y = J
		z = i
		A = K
		B = j
		C = v
		D = L
		E = o
		F = h
		G = N
		H = 4
		goto b
	}
	goto L
M:
	bd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bS = bd
	bT = be
	bU = K
	bV = j
	bW = v
	bX = L
	aN = bd + be
	bY = h
	bZ = N
	goto Q
O:
	aC = J + v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC
	bi = c + 16
	bj = aC << 2
	if bj != 0 {
		goto ar
	}
as:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = 1
	bk = c9 - ab
	bl = 4
	ac = int32(uint32(bk) >> (uint(bl) % 32))
	da = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bm = da - ab
	aD = int32(uint32(bm) >> (uint(bl) % 32))
	bn = 6
	aE = 16
	bo = 15
	bp = i + ac<<(uint(bn)%32)
	s = aD
	aF = (ac+aD)<<(uint(bn)%32) + c + 12
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != aD {
		goto au
	}
	ad = bm&bo + ab
av:
	aG = bp
	w = ac
	aH = aF
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w != ac {
		goto ax
	}
	x = bk&bo + ab
ay:
	bq = ad + x
	br = bq << 3
	bs = br - 8
	if bs != 0 {
		goto az
	}
aA:
	bt = x & 30
	aI = r
	ae = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(j+aE+s<<6+ae<<2))))
	bu = 0
	if x != 1 {
		goto aC
	}
	aK = bu
aD:
	bz = 3
	bA = r + ae<<(uint(bz)%32) + aK<<(uint(bz)%32)
	dD = *(*int64)(unsafe.Add(a, uint32(bA)))
	dE = int64(*(*uint32)(unsafe.Add(a, uint32(i+aE+w<<6+aK<<2))))
	*(*int64)(unsafe.Add(a, uint32(bA))) = dD + aR*dE
aE:
	bB = aI + 8
	bC = ae + 1
	if ad != bC {
		aI = bB
		ae = bC
		goto aB
	}
	bD = (s + w) << 6
	aL = r - aE + br
	ag = aH + bq<<2
	bE = x + (ad - 1)
	b9 = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int64)(unsafe.Add(a, uint32(aL)))
	dG = int64(*(*uint32)(unsafe.Add(a, uint32(ag))))
	ca = dF + (b9 + dG)
	cb = 1000000000
	aS = base.I64_div_u_s(ca, cb)
	dH = ca - aS*cb
	*(*uint32)(unsafe.Add(a, uint32(ag))) = uint32(dH)
	aM = bE - 1
	if 0 < aM {
		aL = aL - 8
		ag = ag - 4
		bE = aM
		b9 = aS
		goto aF
	}
	bF = bD + bi
	db = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = db + base.I32_wrap_i64(aS)
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	bH = -64
	bI = aG + bH
	if 0 < w {
		aG = bI
		w = w - 1
		aH = aH + bH
		goto aw
	}
	dc = base.B2i32(0 < s)
	if 0 < s {
		s = s - 1
		aF = aF + -64
		goto at
	}
	bJ = bG
	bK = dc
	bL = bB
	bM = aM
	bN = bD
	bO = bI
	bP = aC
	bQ = bt
	bR = bp
	goto P
ar:
	base.MemoryFill(m, bi, int32(0), bj)
	goto as
au:
	ad = 16
	goto av
ax:
	x = 16
	goto ay
az:
	base.MemoryFill(m, r, int32(0), bs)
	goto aA
aC:
	af = aG
	O = aI
	bv = bu
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int64)(unsafe.Add(a, uint32(O)))
	bw = 16
	dA = int64(*(*uint32)(unsafe.Add(a, uint32(af+bw))))
	*(*int64)(unsafe.Add(a, uint32(O))) = dz + aR*dA
	bx = 8
	by = O + bx
	dB = *(*int64)(unsafe.Add(a, uint32(by)))
	dC = int64(*(*uint32)(unsafe.Add(a, uint32(af+20))))
	*(*int64)(unsafe.Add(a, uint32(by))) = dB + aR*dC
	aJ = bv + 2
	if bt != aJ {
		af = af + bx
		O = O + bw
		bv = aJ
		goto aG
	}
	if x&1 == 0 {
		goto aE
	}
	aK = aJ
	goto aD
R:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	aO = base.B2i32(3 < uint32(b0))
	P = b0
	goto S
T:
	if base.B2i32(aO == 0)&base.B2i32(P != 2) != 0 {
		goto f
	}
	switch P - 65533 {
	case 0, 2:
		goto f
	default:
	}
	aP = base.I32_extend16_s(P)
	ah = c + 16
	goto U
V:
	ai = aN
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 0 {
		b6 = aP
		goto aa
	}
	aj = ai - 1
	dg = *(*int32)(unsafe.Add(a, uint32(ah+aj<<2)))
	if dg == 0 {
		ai = aj
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	b1 = c + 12
	b2 = 1
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = b2 - 1
	aQ = b1 + 4
	dh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if dh == 0 {
		b1 = aQ
		b2 = ak
		goto aI
	}
	if ak == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak + aj + 1
	al = aQ
	am = ak
	b3 = aj
	goto W
X:
	m.StepsLeft = b - 1
	dj = Fn666(m, c, am)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		y = al
		z = am
		A = bU
		B = ah
		C = bW
		D = bX
		E = b3
		F = bY
		G = bZ
		H = 5
		goto b
	}
	b4 = dj
	goto Y
Z:
	if b4 == 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = dm << 2
	if b5 == 0 {
		goto a
	}
	base.MemoryCopy(m, ah, al, b5)
	goto a
ab:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b7
	if b6 <= b7 {
		goto aJ
	}
	b8 = 1
aK:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(b8)
	goto a
aJ:
	b8 = -1
	goto aK
ac:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto a
ad:
	m.G0 = r + 256
	goto ae
}
func Fn831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, dK, dL, dM, dN, dO, D, dP, dQ, dR, dS, dT, dU, dV, c, e int32
	var E, b1, au, R, b2, dW, dX, dY, dZ, d0, d1, d2, q, d3, d4, b3 int32
	var d5, ad, d, d6, av, d7, b4, b5, d8, b6, b7, d9, ae, b8, ea, s int32
	var eb, aw, ec, ax, ed, b9, ay, ee, a7, S, ca, cb, cc, cd, a8, ce int32
	var cf, cg, a9, ch, ci, ef, af, F, eg, cj, G, eh, ei, ck, ba, ag int32
	var ej, bb, ek, cl, ah, ai, T, cm, cn, co, cp, bc, el, em, cq, bd int32
	var en, be, bf, cr, eo, ep, eq, az, cs, ct, er, bg, cu, cv, cw, cx int32
	var bh, es, et, cy, bi, eu, bj, bk, cz, ev, ew, ex, aA, cA, cB, cC int32
	var cD, cE, cF, bl, ey, ez, cG, bm, eA, bn, bo, cH, eB, eC, eD, aB int32
	var cI, bp, eE, eF, eG, cJ, eH, bq, br, x, r, eI, aC, cK, eJ, cL int32
	var cM, cN, bs, U, eK, cO, cP, bt, eL, eM, aD, eN, eO, bu, eP, eQ int32
	var cQ, eR, aE, eS, eT, cR, bv, H, eU, cS, eV, aj, eW, cT, eX, cU int32
	var cV, eY, eZ, aF, e0, e1, e2, e3, ak, e4, al, e5, cW, cX, e6, e7 int32
	var aG, e8, bw, cY, e9, aH, fa, cZ, c0, fb, fc, aI, fd, fe, c1, bx int32
	var V, ff, fg, fh, aJ, fi, fj, aK, c2, c3, c4, am, fk, aL, c5, c6 int32
	var by, bz, bA, bB, fl, W, bC, X, Y, fm, fn, an, fo, aM, fp, c7 int32
	var c8, fq, fr, aN, fs, ft, c9, bD, aO, fu, fv, fw, aP, fx, fy, da int32
	var bE, aQ, fz, fA, fB, aR, fC, fD, I, J, K, L, N, fE, t, C int32
	var bF, bG, bH, O, bI, u, bJ, db, z, bK, fF, v, fG, dc, dd, fH int32
	var fI, bL, fJ, A, fK, aS, fL, aT, fM, de, aU, fN, bM, Z, df, dg int32
	var dh, di, bN, dj, dk, dl, bO, dm, dn, fO, ao, do, aV, aW, fP, fQ int32
	var fR, bP, fS, B, fT, aX, fU, aY, fV, dp, aZ, fW, bQ, aa, dq, dr int32
	var ds, dt, bR, du, dv, dw, bS, dx, dy, fX, ap, dz, a0, ab, fY, dA int32
	var fZ, f0, a1, f1, f2, bT, f3, f4, f5, bU, f6, a2, dB, dC, dD, dE int32
	var w, a3, aq, bV, ar, as, at, y, f7, a4, f8, f9, ga, a5, gb, gc int32
	var bW, P, gd, dF, dG, ge, gf, bX, gg, dH, gh, bY, gi, gj, gk, dI int32
	var gl, a6, bZ, b0, gm, dJ, f, g, gn, h, i, j, k, l, n, o int32
	var p, gp, gq, gr, gs, gt, gu, Q, gv, gw, gx int32
	var gy, gz, gA int64
	ac = 0
	dK = m.G1
	if dK == 2 {
		goto x
	}
	c = l0
	e = l1
	E = l2
	b1 = ac
	au = ac
	R = ac
	b2 = ac
y:
	dW = m.G1
	if dW == 2 {
		goto z
	}
	q = ac
A:
	d3 = m.G1
	if d3 == 0 {
		goto B
	}
	ad = b1
	d = b2
C:
	d6 = m.G1
	if d6 == 0 {
		goto D
	}
	bq = E
	br = ad
	x = au
	r = R
E:
	eI = m.G1
	if eI == 0 {
		goto F
	}
	bs = bq
	U = br
G:
	eK = m.G1
	cO = 0
	if base.B2i32(eK == cO)|base.B2i32(q == cO) != 0 {
		goto H
	}
	aD = bs
I:
	eN = m.G1
	if eN == 0 {
		goto J
	}
	bu = aD
K:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(q == 1) != 0 {
		goto L
	}
	aE = bu
M:
	eS = m.G1
	if eS == 0 {
		goto N
	}
	cR = aE
O:
	bv = cR
	H = U
o:
	eU = m.G1
	if eU == 0 {
		goto P
	}
	aj = bv
Q:
	eW = m.G1
	if aj != 0 {
		goto R
	}
	cT = 1
S:
	if cT != 0 {
		goto T
	}
	c4 = aj
	am = H
U:
	fk = m.G1
	if fk == 0 {
		goto V
	}
	by = c4
	bz = am
	bA = x
	bB = r
W:
	fl = m.G1
	if fl == 0 {
		goto X
	}
	W = by
	bC = bz
	X = bA
	Y = bB
Y:
	fm = m.G1
	if fm == 0 {
		goto Z
	}
	an = e
aa:
	fo = m.G1
	if fo == 0 {
		goto ab
	}
	aM = bC
ac:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(q == 6) != 0 {
		goto ad
	}
	aN = an
ae:
	fs = m.G1
	if fs == 0 {
		goto af
	}
	bD = aN
	aO = aM
ag:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(q == 7) != 0 {
		goto ah
	}
	aP = bD
ai:
	fx = m.G1
	if fx == 0 {
		goto aj
	}
	da = aP
ak:
	bE = da
	aQ = aO
al:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(q == 8) != 0 {
		goto am
	}
	aR = bE
an:
	fC = m.G1
	if fC == 0 {
		goto ao
	}
	I = aR
	J = W
	K = aQ
	L = X
	N = Y
c:
	fE = m.G1
	if fE == 0 {
		goto ap
	}
	t = c
	C = I
	bF = J
	bG = K
	bH = L
	O = q
	bI = N
	u = d
p:
	bJ = bF
	db = bG
	z = bH
	bK = bI
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = m.G1
	if fF != 0 {
		goto ar
	}
	v = 0
as:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(O == 9) != 0 {
		goto at
	}
	bL = bJ
au:
	fJ = m.G1
	if fJ == 0 {
		goto av
	}
	aV = bL
	aW = bK
aw:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(O == 10) != 0 {
		goto ax
	}
	bP = aV
ay:
	fS = m.G1
	if fS == 0 {
		goto az
	}
	a0 = bP
	ab = aW
aA:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(O == 11) != 0 {
		goto aB
	}
	a1 = a0
aC:
	f1 = m.G1
	if f1 == 0 {
		goto aD
	}
	bT = a1
aE:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(O == 12) != 0 {
		goto aF
	}
	bU = bT
aG:
	f6 = m.G1
	if f6 == 0 {
		goto aH
	}
	dD = bU
	dE = z
aI:
	w = t
	a3 = C
	aq = dD
	bV = v
	ar = dE
	as = O
	at = ab
	y = u
q:
	f7 = m.G1
	if f7 != 0 {
		goto aJ
	}
	a4 = 0
aK:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(as == 13) != 0 {
		goto aL
	}
	a5 = a3
aM:
	gb = m.G1
	if gb == 0 {
		goto aN
	}
	bW = a5
	P = a4
aO:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(as == 14) != 0 {
		goto aP
	}
	bX = bW
aQ:
	gg = m.G1
	if gg == 0 {
		goto aR
	}
	bY = bX
aS:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(as == 15) != 0 {
		goto aT
	}
	dI = bY
aU:
	gl = m.G1
	if dI|gl == 0 {
		f = P
		g = y
		goto a
	}
	a6 = w
	bZ = P
	b0 = y
r:
	gm = m.G1
	if gm == 0 {
		goto aV
	}
	dJ = bZ
aW:
	f = dJ
	g = b0
a:
	gn = m.G1
	if gn == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 28
	dO = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(D)))
	dQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(D)+20))
	dU = *(*int32)(unsafe.Add(a, uint32(D)+24))
	dV = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = dP
	e = dV
	E = dQ
	b1 = dR
	au = dS
	R = dT
	b2 = dU
	goto y
b:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = p
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = o
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 28
	m.StepsLeft = b
	return 0
z:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	q = d2
	goto A
B:
	d4 = m.G0
	b3 = d4 - 32
	m.G0 = b3
	d5 = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = d5 - 2
	d = b3
	goto C
D:
	switch ad {
	case 0:
		W = E
		bC = ad
		X = au
		Y = R
		goto Y
	case 1:
	default:
		by = E
		bz = ad
		bA = au
		bB = R
		goto W
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if av == 0 {
		goto s
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(av)))
	b4 = base.B2i32(d7 != 1)
	if b4 == 0 {
		goto aY
	}
	b6 = av
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25255968
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	I = e
	J = E
	K = b6
	L = b4
	N = R
	goto c
s:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b7 != d9 {
		goto a0
	}
a1:
	bg = 0
	gz = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gz
	cu = d + 16
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if cw == cx {
		goto t
	}
	bh = cw
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.StepsLeft = b - 1
	et = Fn12747(m, cv, es)
	a = m.M
	b = m.StepsLeft
	if et != 0 {
		goto a3
	}
	cA = 1
a4:
	cB = cA
a5:
	if cB == 0 {
		f = bg
		g = d
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gA
	cC = d + 8
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if cE == cF {
		goto u
	}
	bl = cE
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.StepsLeft = b - 1
	ez = Fn12747(m, cD, ey)
	a = m.M
	b = m.StepsLeft
	if ez != 0 {
		goto a7
	}
	cI = 1
a8:
	bp = cI
a9:
	eE = base.B2i32(bp == 0)
	if bp == 0 {
		f = bg
		g = d
		goto a
	}
	if E == 0 {
		goto v
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if eF != 0 {
		goto v
	}
	eG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cJ = eG
ba:
	eH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bq = eH
	br = bg
	x = eE
	r = cJ
	goto E
aY:
	b5 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	d8 = base.B2i32(4294967293 < uint32(b5-3))
	if 4294967293 < uint32(b5-3) {
		goto s
	}
	b6 = d8
	goto aZ
a0:
	ae = b7
	b8 = R
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	if s&3 == 0 {
		S = s
		goto d
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if eb == 0 {
		goto bc
	}
	aw = s + 1
	if aw&3 == 0 {
		S = aw
		goto d
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if ec == 0 {
		af = aw
		goto e
	}
	ax = s + 2
	if ax&3 == 0 {
		S = ax
		goto d
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if ed == 0 {
		af = ax
		goto e
	}
	b9 = 3
	ay = s + b9
	if ay&b9 == 0 {
		S = ay
		goto d
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if ee == 0 {
		af = ay
		goto e
	}
	a7 = s + 4
	if a7&3 != 0 {
		af = a7
		goto e
	}
	S = a7
d:
	ca = S - 5
	cb = S - 4
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = 4
	cd = ca + cc
	a8 = cb + cc
	ce = *(*int32)(unsafe.Add(a, uint32(a8)))
	cf = -2139062144
	if (16843008-ce|ce)&cf == cf {
		ca = cd
		cb = a8
		goto bd
	}
	cg = cd
	a9 = a8
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = 1
	ci = cg + ch
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if ef != 0 {
		cg = ci
		a9 = a9 + ch
		goto be
	}
	af = ci
e:
	F = af - s
bf:
	if F == 0 {
		ah = F
		ai = b8
		T = 25166393
		goto f
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	cj = base.B2i32(eg == 33)
	if cj == 0 {
		ah = F
		ai = cj
		T = 25371214
		goto f
	}
	G = s + F - 1
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if eh != 33 {
		ah = F
		ai = G
		T = 25371245
		goto f
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	ck = base.B2i32(F < 3)
	if ck == 0 {
		goto bg
	}
	cl = ck
bh:
	if ei&255 != 0 {
		goto bi
	}
	ah = cl
	ai = G
	T = 25166275
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	I = e
	J = E
	K = T
	L = ah
	N = ai
	goto c
bi:
	gy = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gy
	cm = d + 24
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if co == cp {
		goto w
	}
	bc = co
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.StepsLeft = b - 1
	em = Fn12747(m, cn, el)
	a = m.M
	b = m.StepsLeft
	if em != 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25256036
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
bl:
	cs = 0
bm:
	if cs == 0 {
		f = 0
		g = d
		goto a
	}
	ct = ae + 8
	er = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ct != er {
		ae = ct
		b8 = G
		goto bb
	}
	goto a1
bc:
	F = 0
	goto bf
bn:
	ah = ej
	ai = G
	T = 25168885
	goto f
bg:
	ba = s + 1
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if uint32((ag-48)&255) < 10 {
		goto k
	}
	if uint32((ag&223-65)&255) < 26 {
		goto k
	}
	if ag == 95 {
		goto k
	}
	ej = base.B2i32(ag != 45)
	if ag != 45 {
		goto bn
	}
k:
	bb = ba + 1
	ek = base.B2i32(uint32(bb) < uint32(G))
	if uint32(bb) < uint32(G) {
		ba = bb
		goto bo
	}
	cl = ek
	goto bh
w:
	m.StepsLeft = b - 1
	bd = Fn276(m, cn)
	a = m.M
	b = m.StepsLeft
	en = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	m.StepsLeft = b - 1
	be = Fn276(m, en)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		goto l
	}
	if be == 0 {
		goto l
	}
	bf = c + 136
	cr = *(*int32)(unsafe.Add(a, uint32(c)+136))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if cr == eo {
		goto bp
	}
	az = cr
bq:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(az))) = bd
	*(*int32)(unsafe.Add(a, uint32(bf))) = az + 8
	cs = 1
	goto bm
bk:
	cq = bc + 8
	if cp != cq {
		bc = cq
		goto bj
	}
	goto w
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	m.StepsLeft = b - 1
	Fn275(m, bd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn275(m, be)
	a = m.M
	b = m.StepsLeft
	goto bl
bp:
	m.StepsLeft = b - 1
	ep = Fn279(m, c+128, bf, c+132)
	a = m.M
	b = m.StepsLeft
	if ep == 0 {
		goto l
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bf)))
	az = eq
	goto bq
br:
	cA = 0
	goto a4
t:
	m.StepsLeft = b - 1
	bi = Fn276(m, cv)
	a = m.M
	b = m.StepsLeft
	eu = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	m.StepsLeft = b - 1
	bj = Fn276(m, eu)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		goto m
	}
	if bj == 0 {
		goto m
	}
	bk = c + 136
	cz = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if cz == ev {
		goto bs
	}
	aA = cz
bt:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(aA))) = bi
	*(*int32)(unsafe.Add(a, uint32(bk))) = aA + 8
	cB = 1
	goto a5
a3:
	cy = bh + 8
	if cx != cy {
		bh = cy
		goto a2
	}
	goto t
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	m.StepsLeft = b - 1
	Fn275(m, bi)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn275(m, bj)
	a = m.M
	b = m.StepsLeft
	goto br
bs:
	m.StepsLeft = b - 1
	ew = Fn279(m, c+128, bk, c+132)
	a = m.M
	b = m.StepsLeft
	if ew == 0 {
		goto m
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bk)))
	aA = ex
	goto bt
bu:
	cI = 0
	goto a8
u:
	m.StepsLeft = b - 1
	bm = Fn276(m, cD)
	a = m.M
	b = m.StepsLeft
	eA = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	m.StepsLeft = b - 1
	bn = Fn276(m, eA)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		goto n
	}
	if bn == 0 {
		goto n
	}
	bo = c + 136
	cH = *(*int32)(unsafe.Add(a, uint32(c)+136))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if cH == eB {
		goto bv
	}
	aB = cH
bw:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(aB))) = bm
	*(*int32)(unsafe.Add(a, uint32(bo))) = aB + 8
	bp = 1
	goto a9
a7:
	cG = bl + 8
	if cF != cG {
		bl = cG
		goto a6
	}
	goto u
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	m.StepsLeft = b - 1
	Fn275(m, bm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn275(m, bn)
	a = m.M
	b = m.StepsLeft
	goto bu
bv:
	m.StepsLeft = b - 1
	eC = Fn279(m, c+128, bo, c+132)
	a = m.M
	b = m.StepsLeft
	if eC == 0 {
		goto n
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bo)))
	aB = eD
	goto bw
v:
	cJ = 0
	goto ba
F:
	if bq == 0 {
		goto bx
	}
	cL = br
by:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+180))
	cN = base.B2i32(cM == 0)
	if cM == 0 {
		bv = cN
		H = cL
		goto o
	}
	bs = cN
	U = 0
	goto G
bx:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eJ = base.B2i32(aC == cK)
	if aC == cK {
		bv = eJ
		H = aC
		goto o
	}
	cL = aC
	goto by
H:
	cP = 1
	bt = 0
	m.StepsLeft = b - 1
	eL = Fn834(m, c, 25348661, cP, bt, bt)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == cP {
		h = c
		i = e
		j = bs
		k = U
		l = x
		n = r
		o = d
		p = bt
		goto b
	}
	aD = eL
	goto I
J:
	eO = base.B2i32(aD == 0)
	if aD == 0 {
		f = U
		g = d
		goto a
	}
	bu = eO
	goto K
L:
	m.StepsLeft = b - 1
	eQ = Fn833(m, c)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	eR = m.G1
	if eR == cQ {
		h = c
		i = e
		j = bu
		k = U
		l = x
		n = r
		o = d
		p = cQ
		goto b
	}
	aE = eQ
	goto M
N:
	eT = base.B2i32(aE == 0)
	if aE == 0 {
		f = U
		g = d
		goto a
	}
	cR = eT
	goto O
P:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = cS
	eV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = base.B2i32(eV == cS)
	goto Q
R:
	cT = eW
	goto S
T:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(q == 2) != 0 {
		goto bz
	}
	aF = aj
bA:
	e0 = m.G1
	if e0 == 0 {
		goto bB
	}
	ak = aF
bC:
	e4 = m.G1
	if e4 == 0 {
		goto bD
	}
	al = H
bE:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(q == 3) != 0 {
		goto bF
	}
	aG = ak
bG:
	e8 = m.G1
	if e8 == 0 {
		goto bH
	}
	bw = aG
	cY = al
bI:
	e9 = m.G1
	if e9 != 0 {
		goto bJ
	}
	aH = 0
bK:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(q == 4) != 0 {
		goto bL
	}
	aI = bw
bM:
	fd = m.G1
	if fd == 0 {
		goto bN
	}
	c1 = aI
bO:
	bx = c1
	V = aH
bP:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(q == 5) != 0 {
		goto bQ
	}
	aJ = bx
bR:
	fi = m.G1
	if fi == 0 {
		goto bS
	}
	c4 = aJ
	am = V
	goto U
bz:
	cU = 1
	cV = 0
	m.StepsLeft = b - 1
	eY = Fn834(m, c, 25316451, cU, cV, cV)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == cU {
		h = c
		i = e
		j = aj
		k = H
		l = x
		n = r
		o = d
		p = 2
		goto b
	}
	aF = eY
	goto bA
bB:
	e1 = base.B2i32(aF == 0)
	if aF == 0 {
		I = e
		J = e1
		K = H
		L = x
		N = r
		goto c
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	ak = base.B2i32(e3 != 1)
	goto bC
bD:
	if ak != 0 {
		bw = ak
		cY = H
		goto bI
	}
	al = 0
	goto bE
bF:
	cW = 1
	cX = 0
	m.StepsLeft = b - 1
	e6 = Fn834(m, c, 25340834, cW, cX, cX)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == cW {
		h = c
		i = e
		j = ak
		k = al
		l = x
		n = r
		o = d
		p = 3
		goto b
	}
	aG = e6
	goto bG
bH:
	if aG != 0 {
		bx = aG
		V = al
		goto bP
	}
	f = al
	g = d
	goto a
bJ:
	aH = cY
	goto bK
bL:
	cZ = 1
	c0 = 0
	m.StepsLeft = b - 1
	fb = Fn834(m, c, 25340190, cZ, c0, c0)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == cZ {
		h = c
		i = e
		j = bw
		k = aH
		l = x
		n = r
		o = d
		p = 4
		goto b
	}
	aI = fb
	goto bM
bN:
	fe = base.B2i32(aI == 0)
	if aI == 0 {
		f = aH
		g = d
		goto a
	}
	c1 = fe
	goto bO
bQ:
	m.StepsLeft = b - 1
	fg = Fn833(m, c)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		h = c
		i = e
		j = bx
		k = V
		l = x
		n = r
		o = d
		p = 5
		goto b
	}
	aJ = fg
	goto bR
bS:
	fj = base.B2i32(aJ == 0)
	if aJ == 0 {
		I = e
		J = fj
		K = V
		L = x
		N = r
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c3 = base.B2i32(aK == c2)
	if aK == c2 {
		w = c
		a3 = e
		aq = c3
		bV = V
		ar = aK
		as = q
		at = r
		y = d
		goto q
	}
	t = c
	C = e
	bF = c3
	bG = V
	bH = aK
	O = q
	bI = r
	u = d
	goto p
V:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c6 = base.B2i32(aL != c5)
	if aL != c5 {
		t = c
		C = e
		bF = c6
		bG = am
		bH = aL
		O = q
		bI = r
		u = d
		goto p
	}
	if r != 0 {
		a6 = c
		bZ = am
		b0 = d
		goto r
	}
	w = c
	a3 = e
	aq = c6
	bV = am
	ar = aL
	as = q
	at = r
	y = d
	goto q
X:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25326486
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	I = e
	J = by
	K = bz
	L = bA
	N = bB
	goto c
Z:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+180))
	an = base.B2i32(fn != 2)
	goto aa
ab:
	if an != 0 {
		bE = an
		aQ = bC
		goto al
	}
	aM = 0
	goto ac
ad:
	c7 = 1
	c8 = 0
	m.StepsLeft = b - 1
	fq = Fn834(m, c, 25348661, c7, c8, c8)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == c7 {
		h = c
		i = an
		j = W
		k = aM
		l = X
		n = Y
		o = d
		p = 6
		goto b
	}
	aN = fq
	goto ae
af:
	ft = base.B2i32(aN == 0)
	if aN == 0 {
		f = aM
		g = d
		goto a
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = c9
	bD = ft
	aO = c9
	goto ag
ah:
	m.StepsLeft = b - 1
	fv = Fn833(m, c)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		h = c
		i = bD
		j = W
		k = aO
		l = X
		n = Y
		o = d
		p = 7
		goto b
	}
	aP = fv
	goto ai
aj:
	fy = base.B2i32(aP == 0)
	if aP == 0 {
		f = aO
		g = d
		goto a
	}
	da = fy
	goto ak
am:
	m.StepsLeft = b - 1
	fA = Fn1788(m, c)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		h = c
		i = bE
		j = W
		k = aQ
		l = X
		n = Y
		o = d
		p = 8
		goto b
	}
	aR = fA
	goto an
ao:
	fD = base.B2i32(aR == 0)
	if aR == 0 {
		I = fD
		J = W
		K = aQ
		L = X
		N = Y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 17
	f = 1
	g = d
	goto a
ap:
	f = 0
	g = d
	goto a
ar:
	v = db
	goto as
at:
	dc = 1
	dd = 0
	m.StepsLeft = b - 1
	fH = Fn834(m, t, 25319191, dc, dd, dd)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == dc {
		h = t
		i = C
		j = bJ
		k = v
		l = z
		n = bK
		o = u
		p = 9
		goto b
	}
	bL = fH
	goto au
av:
	if bL == 0 {
		f = v
		g = u
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A&3 == 0 {
		Z = A
		goto g
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if fK == 0 {
		goto bT
	}
	aS = A + 1
	if aS&3 == 0 {
		Z = aS
		goto g
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if fL == 0 {
		ao = aS
		goto h
	}
	aT = A + 2
	if aT&3 == 0 {
		Z = aT
		goto g
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if fM == 0 {
		ao = aT
		goto h
	}
	de = 3
	aU = A + de
	if aU&de == 0 {
		Z = aU
		goto g
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if fN == 0 {
		ao = aU
		goto h
	}
	bM = A + 4
	if bM&3 != 0 {
		ao = bM
		goto h
	}
	Z = bM
g:
	df = Z - 5
	dg = Z - 4
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = 4
	di = df + dh
	bN = dg + dh
	dj = *(*int32)(unsafe.Add(a, uint32(bN)))
	dk = -2139062144
	if (16843008-dj|dj)&dk == dk {
		df = di
		dg = bN
		goto bU
	}
	dl = di
	bO = bN
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = 1
	dn = dl + dm
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if fO != 0 {
		dl = dn
		bO = bO + dm
		goto bV
	}
	ao = dn
h:
	do = ao - A
bW:
	aV = do
	aW = A
	goto aw
bT:
	do = 0
	goto bW
ax:
	m.StepsLeft = b - 1
	fQ = Fn840(m, t, aW, aV)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		h = t
		i = C
		j = aV
		k = v
		l = z
		n = aW
		o = u
		p = 10
		goto b
	}
	bP = fQ
	goto ay
az:
	if bP == 0 {
		f = v
		g = u
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if B&3 == 0 {
		aa = B
		goto i
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if fT == 0 {
		goto bX
	}
	aX = B + 1
	if aX&3 == 0 {
		aa = aX
		goto i
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if fU == 0 {
		ap = aX
		goto j
	}
	aY = B + 2
	if aY&3 == 0 {
		aa = aY
		goto i
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if fV == 0 {
		ap = aY
		goto j
	}
	dp = 3
	aZ = B + dp
	if aZ&dp == 0 {
		aa = aZ
		goto i
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if fW == 0 {
		ap = aZ
		goto j
	}
	bQ = B + 4
	if bQ&3 != 0 {
		ap = bQ
		goto j
	}
	aa = bQ
i:
	dq = aa - 5
	dr = aa - 4
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = 4
	dt = dq + ds
	bR = dr + ds
	du = *(*int32)(unsafe.Add(a, uint32(bR)))
	dv = -2139062144
	if (16843008-du|du)&dv == dv {
		dq = dt
		dr = bR
		goto bY
	}
	dw = dt
	bS = bR
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = 1
	dy = dw + dx
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if fX != 0 {
		dw = dy
		bS = bS + dx
		goto bZ
	}
	ap = dy
j:
	dz = ap - B
b0:
	a0 = dz
	ab = B
	goto aA
bX:
	dz = 0
	goto b0
aB:
	dA = 1
	m.StepsLeft = b - 1
	fZ = Fn841(m, t, ab, a0, dA)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == dA {
		h = t
		i = C
		j = a0
		k = v
		l = z
		n = ab
		o = u
		p = 11
		goto b
	}
	a1 = fZ
	goto aC
aD:
	f2 = base.B2i32(a1 == 0)
	if a1 == 0 {
		f = v
		g = u
		goto a
	}
	bT = f2
	goto aE
aF:
	m.StepsLeft = b - 1
	f4 = Fn833(m, t)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		h = t
		i = C
		j = bT
		k = v
		l = z
		n = ab
		o = u
		p = 12
		goto b
	}
	bU = f4
	goto aG
aH:
	if bU == 0 {
		f = v
		g = u
		goto a
	}
	a2 = z + 8
	dB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dC = base.B2i32(a2 != dB)
	if a2 != dB {
		bJ = dC
		db = v
		z = a2
		bK = ab
		goto aq
	}
	dD = dC
	dE = a2
	goto aI
aJ:
	a4 = bV
	goto aK
aL:
	m.StepsLeft = b - 1
	f9 = Fn833(m, w)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		h = w
		i = a3
		j = aq
		k = a4
		l = ar
		n = at
		o = y
		p = 13
		goto b
	}
	a5 = f9
	goto aM
aN:
	gc = base.B2i32(a5 == 0)
	if a5 == 0 {
		f = a4
		g = y
		goto a
	}
	bW = gc
	P = 0
	goto aO
aP:
	dF = 1
	dG = 0
	m.StepsLeft = b - 1
	ge = Fn834(m, w, 25349594, dF, dG, dG)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == dF {
		h = w
		i = bW
		j = aq
		k = P
		l = ar
		n = at
		o = y
		p = 14
		goto b
	}
	bX = ge
	goto aQ
aR:
	if bX == 0 {
		f = P
		g = y
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(w)+64))
	gh = base.B2i32(dH == 0)
	if dH == 0 {
		a6 = w
		bZ = P
		b0 = y
		goto r
	}
	bY = gh
	goto aS
aT:
	m.StepsLeft = b - 1
	gj = Fn833(m, w)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		h = w
		i = bY
		j = aq
		k = P
		l = ar
		n = at
		o = y
		p = 15
		goto b
	}
	dI = gj
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(a6)+180)) = 0
	*(*int32)(unsafe.Add(a, uint32(a6)+96)) = 3
	dJ = 1
	goto aW
aX:
	m.G0 = g + 32
	m.StepsLeft = b
	return f
}
func Fn1551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, gd, ge, gf, gg, gh, C, gi, gj, gk, gl, gm, gn, gp, gq, A int32
	var ad, o, dq, bE, bF, dr, ds, gr, gs, gt, gu, gv, gw, gx, d, gy int32
	var gz, dt, du, aH, aI, y, gA, dv, gB, R, aJ, dw, gC, bG, bH, ae int32
	var dx, af, ag, aK, w, n, t, gD, dy, gE, dz, dA, gF, gG, gH, gI int32
	var gJ, dB, gK, gL, q, dC, gM, gN, gO, gP, gQ, gR, gS, S, gT, ah int32
	var gU, bI, ai, gV, dD, bJ, gW, dE, gX, gY, gZ, dF, g0, I, g1, g2 int32
	var g3, dG, g4, aj, g5, g6, g7, bK, g8, g9, aL, ha, hb, hc, bL, bM int32
	var hd, he, bN, hf, hg, hh, ak, al, am, hi, hj, hk, hl, hm, hn, dH int32
	var ho, hp, hq, dI, hr, bO, hs, dJ, ht, aM, hu, hv, hw, dK, hx, dL int32
	var an, hy, dM, dN, dO, u, hz, dP, bP, J, hA, aN, hB, bQ, hC, hD int32
	var hE, hF, hG, dQ, hH, hI, aO, dR, hJ, hK, hL, hM, hN, hO, hP, dS int32
	var hQ, dT, K, dU, hR, hS, hT, dV, hU, hV, bR, hW, dW, hX, hY, hZ int32
	var h0, h1, h2, h3, dX, h4, h5, h6, dY, h7, dZ, h8, h9, aP, ia, ib int32
	var ic, id, T, ie, aQ, ig, ih, ii, ij, ik, aR, il, im, in, io, D int32
	var U, ao, d0, ip, iq, ir, is, it, iu, iv, bS, iw, V, ix, iy, d1 int32
	var d2, d3, aS, aT, iz, bT, d4, iA, d5, iB, iC, iD, d6, iE, d7, aU int32
	var aV, iF, iG, bU, iH, d8, iI, iJ, d9, ea, eb, ec, iK, iL, iM, iN int32
	var iO, iP, aW, iQ, iR, iS, ed, iT, L, iU, iV, aX, iW, iX, ee, ef int32
	var r, bV, bW, iY, eg, iZ, i0, i1, i2, i3, eh, i4, i5, s, ei, i6 int32
	var i7, i8, i9, ja, jb, jc, W, jd, ap, je, bX, aq, jf, ej, bY, jg int32
	var ek, jh, ji, jj, el, jk, N, jl, jm, jn, em, jo, ar, jp, jq, jr int32
	var bZ, js, jt, aY, ju, jv, jw, b0, b1, jx, jy, b2, jz, jA, jB, as int32
	var at, au, jC, jD, jE, jF, jG, jH, en, jI, jJ, jK, eo, jL, c, jM int32
	var jN, aZ, X, jO, b3, a0, ep, b4, b5, jP, eq, b6, b7, b8, jQ, a1 int32
	var jR, jS, jT, jU, jV, b9, jW, jX, jY, a2, ca, er, jZ, j0, j1, j2 int32
	var j3, j4, j5, es, j6, j7, cb, j8, et, eu, j9, ka, ev, kb, kc, kd int32
	var ke, kf, kg, kh, cc, ki, kj, kk, ew, kl, cd, km, ex, p, ey, kn int32
	var ez, eA, eB, a3, E, v, ko, kp, av, kq, eC, kr, eD, ks, kt, ku int32
	var kv, kw, eE, kx, ky, a4, eF, kz, ce, kA, kB, kC, kD, kE, kF, kG int32
	var kH, eG, kI, kJ, cf, kK, eH, kL, kM, cg, kN, kO, kP, kQ, kR, kS int32
	var eI, kT, kU, kV, eJ, kW, eK, F, kX, kY, aw, eL, kZ, a5, k0, k1 int32
	var k2, k3, k4, ch, k5, k6, k7, a6, ci, eM, k8, k9, la, lb, lc, ld int32
	var le, eN, lf, lg, cj, lh, eO, eP, li, lj, eQ, lk, ll, lm, ln, lo int32
	var lp, lq, ck, lr, ls, lt, eR, lu, ax, lv, lw, lx, ly, lz, lA, eS int32
	var lB, lC, ay, az, lD, lE, lF, lG, lH, lI, lJ, cl, lK, eT, lL, eU int32
	var eV, lM, lN, cm, lO, a7, lP, lQ, cn, lR, lS, eW, lT, eX, lU, eY int32
	var eZ, e0, lV, lW, lX, lY, lZ, l3, e1, l4, l5, l6, co, l7, e2, l8 int32
	var O, cp, l9, ma, mb, e3, mc, a8, md, me, mf, mg, mh, mi, e4, mj int32
	var mk, aA, aB, ml, mm, mn, mo, mp, mq, mr, cq, ms, e5, mt, e6, e7 int32
	var mu, mv, cr, mw, a9, mx, my, cs, mz, mA, e8, mB, e9, mC, fa, fb int32
	var fc, mD, mE, mF, mG, mH, mI, fd, mJ, mK, mL, ct, mM, fe, mN, aC int32
	var cu, Y, mO, cv, cw, cx, cy, ba, bb, mP, ff, mQ, mR, mS, mT, mU int32
	var fg, mV, mW, bc, fh, mX, cz, mY, mZ, m0, m1, m2, m3, m4, m5, fi int32
	var m6, m7, cA, m8, fj, m9, na, cB, nb, nc, nd, ne, nf, ng, fk, nh int32
	var ni, nj, fl, nk, cC, nl, aD, bd, be, Z, cD, fm, nm, fn, bf, nn int32
	var fo, fp, fq, fr, fs, z, cE, cF, x, aa, cG, no, np, nq, ft, nr int32
	var fu, ns, nt, cH, fv, fw, nu, nv, fx, nw, nx, fy, cI, bg, bh, bi int32
	var ny, nz, bj, nA, nB, nC, nD, nE, nF, fz, nG, nH, cJ, bk, nI, nJ int32
	var nK, nL, nM, nN, nO, cK, nP, fA, nQ, nR, cL, nS, nT, fB, nU, fC int32
	var fD, nV, nW, nX, nY, nZ, n0, fE, n1, n2, n3, n4, fF, n5, fG, fH int32
	var fI, fJ, fK, fL, n6, n7, fM, G, cM, cN, B, cO, bl, n8, n9, fN int32
	var oa, fO, cP, ob, cQ, bm, ab, ac, aE, fP, fQ, oc, bn, od, oe, of int32
	var og, oh, bo, oi, oj, ok, ol, bp, cR, cS, fR, om, on, oo, op, oq int32
	var or, os, fS, ot, ou, ov, cT, cU, ow, fT, ox, oy, fU, oz, oA, oB int32
	var oC, oD, oE, oF, bq, oG, oH, oI, fV, oJ, cV, oK, br, oL, oM, oN int32
	var fW, cW, aF, cX, cY, cZ, c0, oO, oP, oQ, aG, bs, bt, bu, bv, bw int32
	var bx, oR, fX, fY, oS, oT, oU, oV, oW, c1, oX, oY, oZ, by, c2, c3 int32
	var o0, o1, o2, o3, o4, o5, o6, c4, o7, fZ, o8, o9, c5, pa, f0, pb int32
	var pc, f1, f2, pd, pe, pf, pg, ph, pi, c6, pj, pk, pl, pm, pn, f3 int32
	var c7, c8, bz, c9, da, db, po, pp, bA, pq, pr, ps, f4, dc, dd, de int32
	var df, dg, dh, pt, pu, bB, pv, pw, px, f5, di, dj, dk, dl, dm, dn int32
	var py, pz, bC, pA, pB, pC, bD, do, f6, dp, f7, f8, f9, pD, pE, pF int32
	var ga, gb, pG, gc, P, pH, e, f, g, h, i, j, k, l, pI, pJ int32
	var pK, pL, pM, pN, H, pO, pP, pQ int32
	_ = nT
	Q = 0
	gd = m.G1
	if gd == 2 {
		goto H
	}
	A = l0
	ad = l1
	o = l2
	dq = Q
	bE = Q
	bF = Q
	dr = Q
	ds = Q
I:
	gr = m.G1
	if gr == 2 {
		goto J
	}
	d = Q
K:
	gy = m.G1
	if gy == 0 {
		goto L
	}
	aH = dq
	aI = dr
	y = ds
M:
	gA = m.G1
	if gA == 0 {
		goto N
	}
	af = A
	ag = ad
	aK = aH
	w = bE
	n = bF
	t = aI
O:
	gD = m.G1
	if af != 0 {
		goto P
	}
	dy = 1
Q:
	if dy != 0 {
		goto R
	}
	dJ = af
S:
	ht = m.G1
	if ht != 0 {
		goto T
	}
	aM = base.B2i32(n&1 == 0)
U:
	hu = m.G1
	if aM|hu != 0 {
		goto V
	}
	an = n >> 1
W:
	hy = m.G1
	if hy == 0 {
		goto X
	}
	dN = aM
Y:
	dO = dN
	u = an
Z:
	hz = m.G1
	if hz == 0 {
		goto aa
	}
	bP = dO
	J = ag
ab:
	hA = m.G1
	if hA == 0 {
		goto ac
	}
	aN = bP
ad:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(d == 2) != 0 {
		goto ae
	}
	dZ = aN
af:
	h8 = m.G1
	if h8 == 0 {
		goto ag
	}
	aP = dZ
ah:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(d == 3) != 0 {
		goto ai
	}
aj:
	ic = m.G1
	if ic == 0 {
		goto ak
	}
	T = aP
al:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(d == 4) != 0 {
		goto am
	}
	L = w
an:
	iU = m.G1
	if iU == 0 {
		goto ao
	}
	ee = T
	ef = J
ap:
	r = ee
	bV = ef
	bW = L
aq:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(d == 5) != 0 {
		goto ar
	}
	c = bW
as:
	jM = m.G1
	if jM == 0 {
		goto at
	}
	aZ = bV
	X = o
au:
	jO = m.G1
	if jO == 0 {
		goto av
	}
	b6 = aZ
	b7 = X
	b8 = t
aw:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(d == 6) != 0 {
		goto ax
	}
	cd = b6
ay:
	km = m.G1
	if km == 0 {
		P = cd
		goto b
	}
	ex = cd
	p = b7
	ey = b8
az:
	kn = m.G1
	if kn == 0 {
		goto aA
	}
	a3 = ex
	E = u
	v = ey
aB:
	ko = m.G1
	if ko == 0 {
		goto aC
	}
	av = n
aD:
	kq = m.G1
	if av != 0 {
		goto aE
	}
	eC = 1
aF:
	if eC != 0 {
		goto aG
	}
	F = av
aH:
	kX = m.G1
	kY = m.G1
	if kY != 0 {
		goto aI
	}
	aw = base.B2i32(r != 2)
aJ:
	if aw != 0 {
		goto aK
	}
	eL = 1
aL:
	if eL != 0 {
		goto aM
	}
	O = r
	cp = aw
aN:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(d == 10) != 0 {
		goto aO
	}
	e3 = cp
aP:
	mc = m.G1
	if mc != 0 {
		goto aQ
	}
	a8 = O
aR:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(d == 11) != 0 {
		goto aS
	}
	fe = O
aT:
	mN = m.G1
	if mN == 0 {
		P = a8
		goto b
	}
	aC = fe
	cu = a8
	Y = F
aU:
	mO = m.G1
	if mO == 0 {
		goto aV
	}
	cy = aC
	ba = cu
	bb = E
aW:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(d == 12) != 0 {
		goto aX
	}
	cC = cy
aY:
	nl = m.G1
	if nl == 0 {
		G = cC
		cM = ba
		cN = p
		B = bb
		cO = Y
		bl = v
		goto j
	}
	aD = cC
	bd = ba
	be = p
	Z = bb
	cD = Y
	fm = v
aZ:
	nm = m.G1
	if nm == 0 {
		goto a0
	}
	fp = bd
	fq = be
	fr = Z
	fs = fm
a1:
	z = aD
	cE = fp
	cF = fq
	x = fr
	aa = cD
	cG = fs
a2:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(d == 13) != 0 {
		goto a3
	}
	ft = cE
a4:
	nr = m.G1
	if nr == 0 {
		goto a5
	}
	bg = ft
	bh = cF
	bi = cG
a6:
	ny = m.G1
	if ny == 0 {
		goto a7
	}
	bj = bg
a8:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(d == 14) != 0 {
		goto a9
	}
ba:
	fF = bj
bb:
	n5 = m.G1
	if n5 == 0 {
		goto bc
	}
	fG = z
	fH = fF
	fI = bh
	fJ = x
	fK = aa
	fL = bi
bd:
	n6 = m.G1
	if n6 == 0 {
		goto be
	}
	fM = fG
bf:
	G = fM
	cM = fH
	cN = fI
	B = fJ
	cO = fK
	bl = fL
j:
	n8 = m.G1
	n9 = m.G1
	if n9 != 0 {
		goto bg
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	oa = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cP = oa - fO
	ob = base.B2i32(B < cP)
	if B < cP {
		goto bh
	}
	cQ = cP
bi:
	bm = fO
	ab = fN
	ac = cQ
	aE = ob
	fP = base.B2i32(0 < cQ)
bj:
	if fP != 0 {
		goto bk
	}
	fQ = 1
bl:
	if fQ != 0 {
		goto bm
	}
	br = bm
bn:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(d == 16) != 0 {
		goto bo
	}
	fW = br
bp:
	cW = G
	aF = fW
	cX = ab
	cY = B
	cZ = ac
	c0 = aE
k:
	oO = m.G1
	if oO == 0 {
		goto bq
	}
	aG = cW
	bs = aF
	bt = cX
	bu = cY
	bv = c
	bw = cZ
	bx = c0
l:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(d == 17) != 0 {
		goto br
	}
bs:
	pn = m.G1
	if pn == 0 {
		goto bt
	}
	f3 = aG
	c7 = bs
	c8 = bt
	bz = bu
	c9 = bv
	da = bw
	db = bx
bu:
	po = m.G1
	if po == 0 {
		goto bv
	}
	bA = f3
bw:
	pq = m.G1
	if base.B2i32(pq == 0)|base.B2i32(d == 18) != 0 {
		goto bx
	}
by:
	ps = m.G1
	if ps == 0 {
		goto bz
	}
	f4 = bA
	dc = c7
	dd = c8
	de = bz
	df = c9
	dg = da
	dh = db
bA:
	pt = m.G1
	if pt == 0 {
		goto bB
	}
	bB = f4
bC:
	pv = m.G1
	if base.B2i32(pv == 0)|base.B2i32(d == 19) != 0 {
		goto bD
	}
bE:
	px = m.G1
	if px == 0 {
		goto bF
	}
	f5 = bB
	di = dc
	dj = dd
	dk = de
	dl = df
	dm = dg
	dn = dh
bG:
	py = m.G1
	if py == 0 {
		goto bH
	}
	bC = f5
bI:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(d == 20) != 0 {
		goto bJ
	}
bK:
	pC = m.G1
	if pC == 0 {
		goto bL
	}
	bD = bC
	do = di
	f6 = dj
	dp = dk
	f7 = dl
	f8 = dm
	f9 = dn
bM:
	pD = m.G1
	if base.B2i32(pD == 0)|base.B2i32(d == 21) != 0 {
		goto bN
	}
	ga = do
bO:
	if dp != 0 {
		goto bP
	}
	gb = bD
bQ:
	pG = m.G1
	if pG != 0 {
		goto bR
	}
	gc = gb
bS:
	P = gc
b:
	pH = m.G1
	if pH == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 32
	gh = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(C)))
	gj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(C)+16))
	gm = *(*int32)(unsafe.Add(a, uint32(C)+20))
	gn = *(*int32)(unsafe.Add(a, uint32(C)+24))
	gp = *(*int32)(unsafe.Add(a, uint32(C)+28))
	gq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	A = gi
	ad = gq
	o = gj
	dq = gk
	bE = gl
	bF = gn
	dr = gm
	ds = gp
	goto I
a:
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = l
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM + 4
	pN = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = y
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ + 32
	m.StepsLeft = b
	return 0
J:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	d = gx
	goto K
L:
	gz = m.G0
	dt = gz - 16
	m.G0 = dt
	du = 0
	aH = du
	aI = base.B2i32(A < du)
	y = dt
	goto M
N:
	if aI != 0 {
		aG = A
		bs = ad
		bt = o
		bu = aH
		bv = bE
		bw = bF
		bx = aI
		goto l
	}
	dv = 2
	if A != 0 {
		goto bU
	}
	R = aH
	aJ = dv
bV:
	if uint32(A) <= uint32(R) {
		goto bW
	}
	dw = R << 2
	gC = *(*int32)(unsafe.Add(a, uint32(dw+ad)))
	bG = dw
	bH = gC
	ae = R + 1
bX:
	dx = base.B2i32(A != ae)
	if A != ae {
		aG = A
		bs = dx
		bt = o
		bu = bG
		bv = bH
		bw = aJ
		bx = ae
		goto l
	}
	af = base.B2i32(aJ != 2)
	ag = dx
	aK = bG
	w = bH
	n = aJ
	t = ae
	goto O
bU:
	gB = *(*int32)(unsafe.Add(a, uint32(ad)))
	R = 1
	aJ = gB
	goto bV
bW:
	bG = R
	bH = dv
	ae = R
	goto bX
P:
	dy = gD
	goto Q
R:
	gE = m.G1
	dz = 0
	if base.B2i32(gE == dz)|base.B2i32(d == dz) != 0 {
		goto bY
	}
	bO = af
bZ:
	hs = m.G1
	if hs == 0 {
		goto b0
	}
	dJ = bO
	goto S
bY:
	dA = 0
	gF = m.G1
	if gF == 2 {
		goto b1
	}
	q = o
	dC = dA
b2:
	gM = m.G1
	if gM == 2 {
		goto b3
	}
	S = dA
b4:
	gT = m.G1
	if gT != 0 {
		goto b5
	}
	ah = base.B2i32(q == 0)
b6:
	gU = m.G1
	if gU == 0 {
		goto b7
	}
	ai = ah
b8:
	gV = m.G1
	if ai != 0 {
		goto b9
	}
	dD = 1
ca:
	bJ = 0
	gW = m.G1
	if base.B2i32(gW == bJ)|base.B2i32(S == bJ) != 0 {
		goto cb
	}
	dE = bJ
cc:
	if dE != 0 {
		goto cd
	}
ce:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(S == 1) != 0 {
		goto cf
	}
	I = ai
cg:
	g1 = m.G1
	if g1 == 0 {
		goto ch
	}
	aj = I
e:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(S == 2) != 0 {
		goto ci
	}
cj:
	g7 = m.G1
	if g7 == 0 {
		goto ck
	}
	bK = aj
cl:
	g8 = m.G1
	if g8 == 0 {
		goto cm
	}
	aL = q
cn:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(S == 3) != 0 {
		goto co
	}
cp:
	hc = m.G1
	if hc == 0 {
		goto cq
	}
	bL = aL
	bM = bK
m:
	hd = m.G1
	if hd == 0 {
		goto cr
	}
	bN = bL
cs:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(S == 4) != 0 {
		goto ct
	}
cu:
	hh = m.G1
	if hh == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hr = m.G1
	if hr == 1 {
		e = af
		f = ag
		g = o
		h = aK
		i = w
		j = n
		k = t
		l = 0
		goto a
	}
	bO = dI
	goto bZ
b1:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 8
	gJ = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(dB)))
	gL = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	q = gK
	dC = gL
	goto b2
c:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = am
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = ak
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = al
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 8
	dI = 0
	goto n
b3:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	S = gS
	goto b4
b5:
	ah = dC
	goto b6
b7:
	if ah != 0 {
		aj = ah
		goto e
	}
	if q&3 != 0 {
		aj = ah
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(q)))
	if bI&2048 != 0 {
		aj = bI
		goto e
	}
	ai = base.B2i32(bI&16415 != 16389)
	goto b8
b9:
	dD = gV
	goto ca
cb:
	dE = dD
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn9598(m, q)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		ak = q
		al = ai
		am = 0
		goto c
	}
	goto ce
cf:
	m.StepsLeft = b - 1
	gZ = Fn5144(m, q, 25746460)
	a = m.M
	b = m.StepsLeft
	dF = 1
	g0 = m.G1
	if g0 == dF {
		ak = q
		al = ai
		am = dF
		goto c
	}
	I = gZ
	goto cg
ch:
	if I == 0 {
		bK = I
		goto cl
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if g2&1 == 0 {
		bL = q
		bM = I
		goto m
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(g3)+16)))
	g4 = base.B2i32(dG&1 == 0)
	if dG&1 == 0 {
		bL = g4
		bM = I
		goto m
	}
	dI = I
	goto n
ci:
	m.StepsLeft = b - 1
	Fn5243(m, q)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		ak = q
		al = aj
		am = 2
		goto c
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	g9 = *(*int32)(unsafe.Add(a, _consts[6]))
	aL = g9
	goto cn
co:
	m.StepsLeft = b - 1
	Fn5099(m, aL, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		ak = aL
		al = bK
		am = 3
		goto c
	}
	goto cp
cq:
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	he = *(*int32)(unsafe.Add(a, _consts[6]))
	bN = he
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn5099(m, bN, 25252640, 0)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		ak = bN
		al = bM
		am = 4
		goto c
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	dO = bO
	u = 0
	goto Z
T:
	aM = dJ
	goto U
V:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(d == 1) != 0 {
		goto cw
	}
	dL = aK
cx:
	an = dL
	goto W
cw:
	m.StepsLeft = b - 1
	hw = Fn7484(m, n)
	a = m.M
	b = m.StepsLeft
	dK = 1
	hx = m.G1
	if hx == dK {
		e = aM
		f = ag
		g = o
		h = aK
		i = w
		j = n
		k = t
		l = dK
		goto a
	}
	dL = hw
	goto cx
X:
	dM = base.B2i32(an < 0)
	if an < 0 {
		f3 = dM
		c7 = ag
		c8 = o
		bz = an
		c9 = w
		da = n
		db = t
		goto bu
	}
	dN = dM
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = w
	dP = 2
	bP = dP
	J = base.B2i32(w == dP)
	goto ab
ac:
	if J != 0 {
		r = bP
		bV = J
		bW = w
		goto aq
	}
	aN = y + 12
	goto ad
ae:
	bQ = 0
	hC = m.G1
	if hC == 2 {
		goto cy
	}
	aO = aN
	dR = bQ
cz:
	hJ = m.G1
	if hJ == 2 {
		goto cA
	}
	dS = bQ
cB:
	hQ = m.G1
	if hQ == 0 {
		goto cC
	}
	K = dR
	dU = bQ
cD:
	hR = m.G1
	if hR == 0 {
		goto cE
	}
cF:
	hT = m.G1
	dV = 0
	if base.B2i32(hT == dV)|base.B2i32(dS == dV) != 0 {
		goto cG
	}
	bR = K
cH:
	hW = m.G1
	if hW == 0 {
		goto cI
	}
cJ:
	dW = bR
cK:
	hX = m.G1
	if hX == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h7 = m.G1
	if h7 == 1 {
		e = aN
		f = J
		g = o
		h = u
		i = w
		j = n
		k = t
		l = 2
		goto a
	}
	dZ = dY
	goto af
cy:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 8
	hG = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(hG)))
	hH = *(*int32)(unsafe.Add(a, uint32(dQ)))
	hI = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	aO = hH
	dR = hI
	goto cz
cM:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = 0
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = aO
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = K
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 8
	dY = 0
	goto o
cA:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	dS = hP
	goto cB
cC:
	dT = *(*int32)(unsafe.Add(a, uint32(aO)))
	K = dT
	dU = base.B2i32(dT == 0)
	goto cD
cE:
	if dU != 0 {
		goto p
	}
	if K&3 != 0 {
		goto p
	}
	hS = *(*int32)(unsafe.Add(a, uint32(K)))
	if hS&31 == 5 {
		dW = K
		goto cK
	}
p:
	goto cF
cG:
	m.StepsLeft = b - 1
	hU = Fn7699(m, K, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		goto cM
	}
	bR = hU
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(aO))) = bR
	goto cJ
cL:
	dY = dW
	goto o
ag:
	h9 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aP = h9
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn9598(m, aP)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		e = aP
		f = J
		g = o
		h = u
		i = w
		j = n
		k = t
		l = 3
		goto a
	}
	goto aj
ak:
	id = *(*int32)(unsafe.Add(a, uint32(y)+12))
	T = id
	goto al
am:
	aQ = 0
	ig = m.G1
	if ig == 2 {
		goto cN
	}
	D = o
	U = 25746460
	ao = aQ
	d0 = aQ
cO:
	ip = m.G1
	if ip == 2 {
		goto cP
	}
	bS = aQ
cQ:
	iw = m.G1
	if iw != 0 {
		goto cR
	}
	V = base.B2i32(D == 0)
cS:
	ix = m.G1
	if ix == 0 {
		goto cT
	}
	d3 = aQ
	aS = ao
	aT = V
cU:
	iz = m.G1
	if iz == 0 {
		goto cV
	}
cW:
	iA = m.G1
	d5 = 0
	if base.B2i32(iA == d5)|base.B2i32(bS == d5) != 0 {
		goto cX
	}
cY:
	iC = m.G1
	if iC == 0 {
		goto cZ
	}
c0:
	iD = m.G1
	if iD == 0 {
		goto c1
	}
	aU = aS
	aV = aT
f:
	iF = m.G1
	if iF == 0 {
		goto c2
	}
	bU = U
c3:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(bS == 1) != 0 {
		goto c4
	}
c5:
	iJ = m.G1
	if iJ == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	iT = m.G1
	if iT == 1 {
		e = T
		f = J
		g = o
		h = u
		i = w
		j = n
		k = t
		l = 4
		goto a
	}
	L = ed
	goto an
cN:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 16
	ik = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(aR)))
	im = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	in = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	io = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	D = il
	U = im
	ao = io
	d0 = in
	goto cO
r:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = ec
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = D
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = eb
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = ea
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 16
	ed = 0
	goto q
cP:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	bS = iv
	goto cQ
cR:
	V = d0
	goto cS
cT:
	if V != 0 {
		aU = ao
		aV = V
		goto f
	}
	if D&3 != 0 {
		aU = ao
		aV = V
		goto f
	}
	iy = *(*int32)(unsafe.Add(a, uint32(D)))
	if iy&31 != 12 {
		aU = ao
		aV = V
		goto f
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(D+16)))
	d2 = d1 & -2
	d3 = d2
	aS = d1
	aT = d2
	goto cU
cV:
	bT = d3
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == bT {
		goto c0
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bT+52)))
	if d4 != 0 {
		bT = d4
		goto c7
	}
	goto cW
cX:
	m.StepsLeft = b - 1
	Fn5139(m, aT, U)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		d9 = U
		ea = aS
		eb = aT
		ec = 0
		goto r
	}
	goto cY
cZ:
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	d6 = D + 20
	if aS&1 != 0 {
		goto c8
	}
	iE = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = iE
c9:
	ed = d7
	goto q
c8:
	d7 = d6
	goto c9
c2:
	iG = *(*int32)(unsafe.Add(a, uint32(U)))
	bU = iG
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn5140(m, D, bU)
	a = m.M
	b = m.StepsLeft
	d8 = 1
	iI = m.G1
	if iI == d8 {
		d9 = bU
		ea = aU
		eb = aV
		ec = d8
		goto r
	}
	goto c5
c6:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	iV = base.B2i32(L == 0)
	if L == 0 {
		f4 = T
		dc = iV
		dd = o
		de = u
		df = L
		dg = n
		dh = t
		goto bA
	}
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	iW = base.B2i32(aX == T)
	if aX == T {
		f5 = iW
		di = aX
		dj = o
		dk = u
		dl = L
		dm = n
		dn = t
		goto bG
	}
	iX = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ee = iX
	ef = aX
	goto ap
ar:
	eg = 0
	iZ = m.G1
	if iZ == 2 {
		goto da
	}
	s = o
	ei = eg
db:
	i6 = m.G1
	if i6 == 2 {
		goto dc
	}
	W = eg
dd:
	jd = m.G1
	if jd != 0 {
		goto de
	}
	ap = base.B2i32(s == 0)
df:
	je = m.G1
	if je == 0 {
		goto dg
	}
	aq = ap
dh:
	jf = m.G1
	if aq != 0 {
		goto di
	}
	ej = 1
dj:
	bY = 0
	jg = m.G1
	if base.B2i32(jg == bY)|base.B2i32(W == bY) != 0 {
		goto dk
	}
	ek = bY
dl:
	if ek != 0 {
		goto dm
	}
dn:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(W == 1) != 0 {
		goto do
	}
	N = aq
dp:
	jl = m.G1
	if jl == 0 {
		goto dq
	}
	ar = N
g:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(W == 2) != 0 {
		goto dr
	}
ds:
	jr = m.G1
	if jr == 0 {
		goto dt
	}
	bZ = ar
du:
	js = m.G1
	if js == 0 {
		goto dv
	}
	aY = s
dw:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(W == 3) != 0 {
		goto dx
	}
dy:
	jw = m.G1
	if jw == 0 {
		goto dz
	}
	b0 = aY
	b1 = bZ
s:
	jx = m.G1
	if jx == 0 {
		goto dA
	}
	b2 = b0
dB:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(W == 4) != 0 {
		goto dC
	}
dD:
	jB = m.G1
	if jB == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jL = m.G1
	if jL == 1 {
		e = r
		f = bV
		g = o
		h = u
		i = bW
		j = n
		k = t
		l = 5
		goto a
	}
	c = eo
	goto as
da:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 8
	i3 = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(i3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(eh)))
	i5 = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	s = i4
	ei = i5
	goto db
d:
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = au
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 4
	jH = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(en))) = as
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = at
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 8
	eo = 0
	goto t
dc:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 4
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	W = jc
	goto dd
de:
	ap = ei
	goto df
dg:
	if ap != 0 {
		ar = ap
		goto g
	}
	if s&3 != 0 {
		ar = ap
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if bX&2048 != 0 {
		ar = bX
		goto g
	}
	aq = base.B2i32(bX&16415 != 16389)
	goto dh
di:
	ej = jf
	goto dj
dk:
	ek = ej
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn9598(m, s)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		as = s
		at = aq
		au = 0
		goto d
	}
	goto dn
do:
	m.StepsLeft = b - 1
	jj = Fn5144(m, s, 25746460)
	a = m.M
	b = m.StepsLeft
	el = 1
	jk = m.G1
	if jk == el {
		as = s
		at = aq
		au = el
		goto d
	}
	N = jj
	goto dp
dq:
	if N == 0 {
		bZ = N
		goto du
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if jm&1 == 0 {
		b0 = s
		b1 = N
		goto s
	}
	jn = *(*int32)(unsafe.Add(a, uint32(s)+20))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(jn)+16)))
	jo = base.B2i32(em&1 == 0)
	if em&1 == 0 {
		b0 = jo
		b1 = N
		goto s
	}
	eo = N
	goto t
dr:
	m.StepsLeft = b - 1
	Fn5243(m, s)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		as = s
		at = ar
		au = 2
		goto d
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	jt = *(*int32)(unsafe.Add(a, _consts[6]))
	aY = jt
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn5099(m, aY, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		as = aY
		at = bZ
		au = 3
		goto d
	}
	goto dy
dz:
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	jy = *(*int32)(unsafe.Add(a, _consts[6]))
	b2 = jy
	goto dB
dC:
	m.StepsLeft = b - 1
	Fn5099(m, b2, 25252640, 0)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		as = b2
		at = b1
		au = 4
		goto d
	}
	goto dD
dE:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	jN = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = base.B2i32(n == 2)
	X = jN
	goto au
av:
	if aZ != 0 {
		ex = aZ
		p = X
		ey = t
		goto az
	}
	if X != 2 {
		goto dF
	}
	b4 = X
	b5 = t
dG:
	jP = base.B2i32(r != 2)
	if r != 2 {
		bD = r
		do = jP
		f6 = b4
		dp = u
		f7 = c
		f8 = n
		f9 = b5
		goto bM
	}
	eq = 2
	if u != 0 {
		P = eq
		goto b
	}
	b6 = eq
	b7 = b4
	b8 = b5
	goto aw
dF:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ep = base.B2i32(b3 < a0)
	if b3 < a0 {
		aD = r
		bd = b3
		be = a0
		Z = u
		cD = n
		fm = ep
		goto aZ
	}
	b4 = a0
	b5 = ep
	goto dG
ax:
	a1 = 0
	jR = m.G1
	if jR == 2 {
		goto dH
	}
	a2 = a1
	ca = a1
	er = a1
dI:
	jZ = m.G1
	if jZ == 2 {
		goto dJ
	}
	es = a1
dK:
	j6 = m.G1
	if j6 == 0 {
		goto dL
	}
	cb = er
dM:
	j8 = m.G1
	et = 0
	if base.B2i32(j8 == et)|base.B2i32(es == et) != 0 {
		goto dN
	}
	ev = a2
dO:
	kb = m.G1
	if kb == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	kl = m.G1
	if kl == 1 {
		e = r
		f = b6
		g = b7
		h = u
		i = c
		j = n
		k = b8
		l = 6
		goto a
	}
	cd = ew
	goto ay
dH:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 12
	jV = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(b9)))
	jX = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	a2 = jW
	ca = jX
	er = jY
	goto dI
dQ:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = eu
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 4
	kh = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = a2
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = cb
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 12
	ew = 0
	goto u
dJ:
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 - 4
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	es = j5
	goto dK
dL:
	j7 = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = j7
	goto dM
dN:
	eu = 0
	m.StepsLeft = b - 1
	j9 = Fn9585(m, cb, a2, ca, eu)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		goto dQ
	}
	ev = j9
	goto dO
dP:
	ew = ev
	goto u
aA:
	ez = 2
	if p == ez {
		P = ez
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a3 = eA
	E = eB
	v = base.B2i32(eA < eB)
	goto aB
aC:
	if v != 0 {
		aC = r
		cu = a3
		Y = n
		goto aU
	}
	kp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = kp
	goto aD
aE:
	eC = kq
	goto aF
aG:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(d == 7) != 0 {
		goto dR
	}
	eK = av
dS:
	F = eK
	goto aH
dR:
	eD = 0
	ks = m.G1
	if ks == 2 {
		goto dT
	}
	a4 = p
	eF = eD
dU:
	kz = m.G1
	if kz != 0 {
		goto dV
	}
	ce = 0
dW:
	kA = m.G1
	kB = m.G1
	if kB == 2 {
		goto dX
	}
	eG = eD
dY:
	if base.B2i32(kA == 0)|base.B2i32(eG == 0) != 0 {
		goto dZ
	}
	cf = a4
d0:
	kK = m.G1
	if kK == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	kW = m.G1
	if kW == 1 {
		e = r
		f = a3
		g = p
		h = E
		i = c
		j = av
		k = v
		l = 7
		goto a
	}
	eK = eJ
	goto dS
d2:
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = 0
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 4
	kS = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = a4
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = ce
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 8
	eJ = 0
	goto v
dT:
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv - 8
	kw = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(kw)))
	kx = *(*int32)(unsafe.Add(a, uint32(eE)))
	ky = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	a4 = kx
	eF = ky
	goto dU
dV:
	ce = eF
	goto dW
dX:
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE - 4
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	eG = kH
	goto dY
dZ:
	m.StepsLeft = b - 1
	kI = Fn4623(m, a4)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		goto d2
	}
	cf = kI
	goto d0
d1:
	if cf < 0 {
		cg = ce
		goto w
	}
	eH = cf & 16777215
	kL = *(*int32)(unsafe.Add(a, _consts[7]))
	if kL <= eH {
		cg = 0
		goto w
	}
	kM = *(*int32)(unsafe.Add(a, uint32(eH<<4)+uint32(_consts[8])))
	cg = kM
w:
	eJ = cg
	goto v
aI:
	aw = a3
	goto aJ
aK:
	eL = kX
	goto aL
aM:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(d == 8) != 0 {
		goto d3
	}
	ax = aw
d4:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(d == 9) != 0 {
		goto d5
	}
	e2 = r
d6:
	l8 = m.G1
	if l8 == 0 {
		P = ax
		goto b
	}
	O = e2
	cp = ax
	goto aN
d3:
	a5 = 0
	k0 = m.G1
	if k0 == 2 {
		goto d7
	}
	a6 = a5
	ci = a5
	eM = a5
d8:
	k8 = m.G1
	if k8 == 2 {
		goto d9
	}
	eN = a5
ea:
	lf = m.G1
	if lf == 0 {
		goto eb
	}
	cj = eM
ec:
	lh = m.G1
	eO = 0
	if base.B2i32(lh == eO)|base.B2i32(eN == eO) != 0 {
		goto ed
	}
	eQ = a6
ee:
	lk = m.G1
	if lk == 0 {
		goto ef
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	lu = m.G1
	if lu == 1 {
		e = r
		f = aw
		g = p
		h = E
		i = c
		j = F
		k = v
		l = 8
		goto a
	}
	ax = eR
	goto d4
d7:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 12
	k4 = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(k4)))
	k5 = *(*int32)(unsafe.Add(a, uint32(ch)))
	k6 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	k7 = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	a6 = k5
	ci = k6
	eM = k7
	goto d8
eg:
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = eP
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 4
	lq = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = a6
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = cj
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 12
	eR = 0
	goto x
d9:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 4
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	eN = le
	goto ea
eb:
	lg = *(*int32)(unsafe.Add(a, _consts[1]))
	cj = lg
	goto ec
ed:
	eP = 0
	m.StepsLeft = b - 1
	li = Fn9585(m, cj, a6, ci, eP)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		goto eg
	}
	eQ = li
	goto ee
ef:
	eR = eQ
	goto x
d5:
	lw = m.G1
	if lw == 2 {
		goto eh
	}
	ay = ax
	az = F
ei:
	lD = m.G1
	if lD == 2 {
		goto ej
	}
	cl = 0
ek:
	lK = m.G1
	if az != 0 {
		goto el
	}
	eT = 1
em:
	if eT != 0 {
		goto en
	}
	a7 = ay
eo:
	lP = m.G1
	if lP == 0 {
		goto ep
	}
	cn = az
eq:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(cl == 1) != 0 {
		goto er
	}
	eX = a7
es:
	lU = m.G1
	if lU == 0 {
		goto et
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	l7 = m.G1
	if l7 == 1 {
		e = r
		f = ax
		g = p
		h = E
		i = c
		j = F
		k = v
		l = 9
		goto a
	}
	e2 = co
	goto d6
eh:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 8
	lA = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(lA)))
	lB = *(*int32)(unsafe.Add(a, uint32(eS)))
	lC = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	ay = lB
	az = lC
	goto ei
y:
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = e0
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + 4
	l3 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = eY
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = eZ
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 + 8
	co = 0
	goto h
ej:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	cl = lJ
	goto ek
el:
	eT = lK
	goto em
en:
	lL = m.G1
	eU = 0
	if base.B2i32(lL == eU)|base.B2i32(cl == eU) != 0 {
		goto eu
	}
	cm = ay
ev:
	lO = m.G1
	if lO == 0 {
		goto ew
	}
	a7 = cm
	goto eo
eu:
	eV = 0
	m.StepsLeft = b - 1
	lM = Fn4656(m, ay, eV)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		eY = ay
		eZ = az
		e0 = eV
		goto y
	}
	cm = lM
	goto ev
ew:
	co = cm
	goto h
ep:
	lQ = *(*int32)(unsafe.Add(a, uint32(az+68)))
	cn = lQ & 16777215
	goto eq
er:
	m.StepsLeft = b - 1
	lS = Fn4656(m, a7, cn)
	a = m.M
	b = m.StepsLeft
	eW = 1
	lT = m.G1
	if lT == eW {
		eY = a7
		eZ = cn
		e0 = eW
		goto y
	}
	eX = lS
	goto es
et:
	co = eX
	goto h
aO:
	m.StepsLeft = b - 1
	ma = Fn9557(m, O, 0)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		e = O
		f = cp
		g = p
		h = E
		i = c
		j = F
		k = v
		l = 10
		goto a
	}
	e3 = ma
	goto aP
aQ:
	a8 = e3
	goto aR
aS:
	me = m.G1
	if me == 2 {
		goto ex
	}
	aA = O
	aB = F
ey:
	ml = m.G1
	if ml == 2 {
		goto ez
	}
	cq = 0
eA:
	ms = m.G1
	if aB != 0 {
		goto eB
	}
	e5 = 1
eC:
	if e5 != 0 {
		goto eD
	}
	a9 = aA
eE:
	mx = m.G1
	if mx == 0 {
		goto eF
	}
	cs = aB
eG:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(cq == 1) != 0 {
		goto eH
	}
	e9 = a9
eI:
	mC = m.G1
	if mC == 0 {
		goto eJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	mM = m.G1
	if mM == 1 {
		e = O
		f = a8
		g = p
		h = E
		i = c
		j = F
		k = v
		l = 11
		goto a
	}
	fe = ct
	goto aT
ex:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 8
	mi = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(mi)))
	mj = *(*int32)(unsafe.Add(a, uint32(e4)))
	mk = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	aA = mj
	aB = mk
	goto ey
z:
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = fc
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH + 4
	mI = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = fa
	*(*int32)(unsafe.Add(a, uint32(fd)+4)) = fb
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL + 8
	ct = 0
	goto i
ez:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 4
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	cq = mr
	goto eA
eB:
	e5 = ms
	goto eC
eD:
	mt = m.G1
	e6 = 0
	if base.B2i32(mt == e6)|base.B2i32(cq == e6) != 0 {
		goto eK
	}
	cr = aA
eL:
	mw = m.G1
	if mw == 0 {
		goto eM
	}
	a9 = cr
	goto eE
eK:
	e7 = 0
	m.StepsLeft = b - 1
	mu = Fn4656(m, aA, e7)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		fa = aA
		fb = aB
		fc = e7
		goto z
	}
	cr = mu
	goto eL
eM:
	ct = cr
	goto i
eF:
	my = *(*int32)(unsafe.Add(a, uint32(aB+68)))
	cs = my & 16777215
	goto eG
eH:
	m.StepsLeft = b - 1
	mA = Fn4656(m, a9, cs)
	a = m.M
	b = m.StepsLeft
	e8 = 1
	mB = m.G1
	if mB == e8 {
		fa = a9
		fb = cs
		fc = e8
		goto z
	}
	e9 = mA
	goto eI
eJ:
	ct = e9
	goto i
aV:
	cv = E - cu
	cw = base.B2i32(aC != 2)
	if aC != 2 {
		z = aC
		cE = cw
		cF = p
		x = cv
		aa = Y
		cG = v
		goto a2
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cx != 0 {
		G = cx
		cM = cw
		cN = p
		B = cv
		cO = Y
		bl = v
		goto j
	}
	cy = cx
	ba = cw
	bb = cv
	goto aW
aX:
	ff = 0
	mQ = m.G1
	if mQ == 2 {
		goto eN
	}
	bc = p
	fh = ff
eO:
	mX = m.G1
	if mX != 0 {
		goto eP
	}
	cz = 0
eQ:
	mY = m.G1
	mZ = m.G1
	if mZ == 2 {
		goto eR
	}
	fi = ff
eS:
	if base.B2i32(mY == 0)|base.B2i32(fi == 0) != 0 {
		goto eT
	}
	cA = bc
eU:
	m8 = m.G1
	if m8 == 0 {
		goto eV
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	nk = m.G1
	if nk == 1 {
		e = cy
		f = ba
		g = p
		h = bb
		i = c
		j = Y
		k = v
		l = 12
		goto a
	}
	cC = fl
	goto aY
eW:
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = 0
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 4
	ng = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = bc
	*(*int32)(unsafe.Add(a, uint32(fk)+4)) = cz
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 8
	fl = 0
	goto A
eN:
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT - 8
	mU = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(mU)))
	mV = *(*int32)(unsafe.Add(a, uint32(fg)))
	mW = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	bc = mV
	fh = mW
	goto eO
eP:
	cz = fh
	goto eQ
eR:
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 - 4
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	fi = m5
	goto eS
eT:
	m.StepsLeft = b - 1
	m6 = Fn4623(m, bc)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		goto eW
	}
	cA = m6
	goto eU
eV:
	if cA < 0 {
		cB = cz
		goto B
	}
	fj = cA & 16777215
	m9 = *(*int32)(unsafe.Add(a, _consts[7]))
	if m9 <= fj {
		cB = 0
		goto B
	}
	na = *(*int32)(unsafe.Add(a, uint32(fj<<4)+uint32(_consts[8])))
	cB = na
B:
	fl = cB
	goto A
a0:
	fn = base.B2i32(aD == 2)
	if aD == 2 {
		fG = aD
		fH = bd
		fI = be
		fJ = Z
		fK = cD
		fL = fn
		goto bd
	}
	bf = be - bd
	nn = base.B2i32(Z < bf)
	if Z < bf {
		goto eX
	}
	fo = bf
eY:
	fp = nn
	fq = bf
	fr = fo
	fs = fn
	goto a1
eX:
	fo = Z
	goto eY
a3:
	m.StepsLeft = b - 1
	np = Fn9557(m, z, x)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		e = z
		f = cE
		g = cF
		h = x
		i = c
		j = aa
		k = cG
		l = 13
		goto a
	}
	ft = np
	goto a4
a5:
	fu = z + 16
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if ns&32 != 0 {
		goto eZ
	}
	cH = fu
e0:
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	fw = fv + 16
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+1)))
	if nu&32 != 0 {
		goto e1
	}
	fx = fw
e2:
	nw = base.B2i32(x == 0)
	if x == 0 {
		cI = nw
		goto C
	}
	nx = base.B2i32(x == 0)
	if x == 0 {
		cI = nx
		goto C
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	base.MemoryCopy(m, cH, fy+fx, x)
	cI = fy
C:
	bg = base.B2i32(aa != 2)
	bh = cH
	bi = cI
	goto a6
eZ:
	nt = *(*int32)(unsafe.Add(a, uint32(fu)))
	cH = nt
	goto e0
e1:
	nv = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = nv
	goto e2
a7:
	if bg != 0 {
		fF = bg
		goto bb
	}
	nz = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = nz
	goto a8
a9:
	nB = m.G1
	if nB == 2 {
		goto e3
	}
	cJ = z
	bk = bj
e4:
	nI = m.G1
	if nI == 2 {
		goto e5
	}
	cK = 0
e6:
	nP = m.G1
	fA = 0
	if base.B2i32(nP == fA)|base.B2i32(cK == fA) != 0 {
		goto e7
	}
	cL = bk
e8:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(cK == 1) != 0 {
		goto e9
	}
D:
	n4 = m.G1
	if n4 == 1 {
		e = z
		f = bj
		g = bh
		h = x
		i = c
		j = aa
		k = bi
		l = 14
		goto a
	}
	goto ba
e3:
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE - 8
	nF = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(nF)))
	nG = *(*int32)(unsafe.Add(a, uint32(fz)))
	nH = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	cJ = nG
	bk = nH
	goto e4
E:
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = fD
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ + 4
	n0 = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = cJ
	*(*int32)(unsafe.Add(a, uint32(fE)+4)) = fC
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 + 8
	goto D
e5:
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL - 4
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	cK = nO
	goto e6
e7:
	m.StepsLeft = b - 1
	nQ = Fn4623(m, bk)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		fC = bk
		fD = 0
		goto E
	}
	cL = nQ
	goto e8
e9:
	m.StepsLeft = b - 1
	nT = Fn4656(m, cJ, cL)
	a = m.M
	b = m.StepsLeft
	fB = 1
	nU = m.G1
	if nU == fB {
		fC = cL
		fD = fB
		goto E
	}
	goto D
bc:
	cW = z
	aF = z
	cX = bh
	cY = x
	cZ = aa
	c0 = bi
	goto k
be:
	n7 = *(*int32)(unsafe.Add(a, _consts[9]))
	fM = n7
	goto bf
bg:
	bm = cM
	ab = cN
	ac = cO
	aE = bl
	fP = bl
	goto bj
bh:
	cQ = B
	goto bi
bk:
	fQ = n8
	goto bl
bm:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(d == 15) != 0 {
		goto fa
	}
	cV = bm
fb:
	oK = m.G1
	if oK == 0 {
		cW = G
		aF = cV
		cX = ab
		cY = B
		cZ = ac
		c0 = aE
		goto k
	}
	br = cV
	goto bn
fa:
	bn = 0
	od = m.G1
	if od == 2 {
		goto fc
	}
	bp = bn
	cR = bn
	cS = G
	fR = bn
fd:
	om = m.G1
	if om == 2 {
		goto fe
	}
	fS = bn
ff:
	ot = m.G1
	if ot == 0 {
		goto fg
	}
	cT = cS
	cU = fR
fh:
	ow = m.G1
	fT = 0
	if base.B2i32(ow == fT)|base.B2i32(fS == fT) != 0 {
		goto fi
	}
	fU = bp
fj:
	oz = m.G1
	if oz == 0 {
		goto fk
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	oJ = m.G1
	if oJ == 1 {
		e = G
		f = bm
		g = ab
		h = B
		i = c
		j = ac
		k = aE
		l = 15
		goto a
	}
	cV = fV
	goto fb
fc:
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og - 16
	oh = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(oh)))
	oi = *(*int32)(unsafe.Add(a, uint32(bo)))
	oj = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	ok = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	ol = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = oi
	cR = oj
	cS = ok
	fR = ol
	goto fd
fl:
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = 0
	oC = m.G2
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = oE + 4
	oF = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = cU
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI + 16
	fV = 0
	goto F
fe:
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op - 4
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	fS = os
	goto ff
fg:
	ou = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	ov = Fn4619(m, cS)
	a = m.M
	b = m.StepsLeft
	cT = ov
	cU = ou
	goto fh
fi:
	m.StepsLeft = b - 1
	ox = Fn9585(m, cU, bp, cR, cT)
	a = m.M
	b = m.StepsLeft
	oy = m.G1
	if oy == 1 {
		goto fl
	}
	fU = ox
	goto fj
fk:
	fV = fU
	goto F
bo:
	m.StepsLeft = b - 1
	oM = Fn1575(m, ab, br, ac, G)
	a = m.M
	b = m.StepsLeft
	oN = m.G1
	if oN == 1 {
		e = G
		f = br
		g = ab
		h = B
		i = c
		j = ac
		k = aE
		l = 16
		goto a
	}
	fW = oM
	goto bp
bq:
	oP = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	oQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = oP + oQ
	P = aF
	goto b
br:
	fX = 0
	fY = 2
	oS = m.G1
	if oS == fY {
		goto fm
	}
	by = aG
	c2 = fX
	c3 = fY
fn:
	o0 = m.G1
	if o0 == 2 {
		goto fo
	}
	c4 = fX
fp:
	o7 = m.G1
	fZ = 0
	if base.B2i32(o7 == fZ)|base.B2i32(c4 == fZ) != 0 {
		goto fq
	}
	c5 = by
fr:
	pa = m.G1
	if base.B2i32(pa == 0)|base.B2i32(c4 == 1) != 0 {
		goto fs
	}
ft:
	pc = m.G1
	if pc == 0 {
		goto fu
	}
fv:
	pm = m.G1
	if pm == 1 {
		e = aG
		f = bs
		g = bt
		h = bu
		i = bv
		j = bw
		k = bx
		l = 17
		goto a
	}
	goto bs
fm:
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV - 12
	oW = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(oW)))
	oX = *(*int32)(unsafe.Add(a, uint32(c1)))
	oY = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	oZ = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	by = oX
	c2 = oY
	c3 = oZ
	goto fn
G:
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = f2
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph + 4
	pi = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = f1
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(c6)+8)) = c3
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + 12
	goto fv
fo:
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 - 4
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	c4 = o6
	goto fp
fq:
	m.StepsLeft = b - 1
	o8 = Fn10881(m, by, c2, c3)
	a = m.M
	b = m.StepsLeft
	o9 = m.G1
	if o9 == 1 {
		f1 = by
		f2 = 0
		goto G
	}
	c5 = o8
	goto fr
fs:
	m.StepsLeft = b - 1
	Fn5273(m, c5)
	a = m.M
	b = m.StepsLeft
	f0 = 1
	pb = m.G1
	if pb == f0 {
		f1 = c5
		f2 = f0
		goto G
	}
	goto ft
fu:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	pp = *(*int32)(unsafe.Add(a, _consts[2]))
	bA = pp
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn5099(m, bA, 25235944, y)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		e = bA
		f = c7
		g = c8
		h = bz
		i = c9
		j = da
		k = db
		l = 18
		goto a
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	pu = *(*int32)(unsafe.Add(a, _consts[6]))
	bB = pu
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn5099(m, bB, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	pw = m.G1
	if pw == 1 {
		e = bB
		f = dc
		g = dd
		h = de
		i = df
		j = dg
		k = dh
		l = 19
		goto a
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	pz = *(*int32)(unsafe.Add(a, _consts[2]))
	bC = pz
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn5099(m, bC, 25250176, 0)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		e = bC
		f = di
		g = dj
		h = dk
		i = dl
		j = dm
		k = dn
		l = 20
		goto a
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	m.StepsLeft = b - 1
	pE = Fn9557(m, bD, 0)
	a = m.M
	b = m.StepsLeft
	pF = m.G1
	if pF == 1 {
		e = bD
		f = do
		g = f6
		h = dp
		i = f7
		j = f8
		k = f9
		l = 21
		goto a
	}
	ga = pE
	goto bO
bP:
	gb = 2
	goto bQ
bR:
	gc = ga
	goto bS
bT:
	m.G0 = y + 16
	m.StepsLeft = b
	return P
}
func Fn1579(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, fm, fn, fo, fp, fq, F, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA, fB, h, L, aP, bB, aQ, c4, c5, N, A, U, c6, fC, fD, fE int32
	var fF, fG, fH, fI, i, fJ, fK, bC, fL, aR, e, S, fM, c7, c8, c9 int32
	var bD, bE, fN, da, bF, fO, fP, fQ, fR, fS, bG, fT, fU, fV, O, db int32
	var bH, fW, fX, fY, fZ, f0, f1, f2, bI, f3, f4, dc, dd, f5, bJ, bK int32
	var f6, de, bL, f7, f8, V, f9, bM, ga, gb, gc, gd, df, ge, dg, dh int32
	var gf, di, dj, dk, gg, gh, gi, gj, gk, gl, bN, gm, gn, gp, bO, gq int32
	var bP, gr, f, bQ, gs, C, gt, dl, gu, gv, gw, gx, gy, dm, gz, gA int32
	var w, dn, gB, gC, gD, gE, gF, gG, gH, Z, gI, ak, gJ, bR, al, gK int32
	var do, bS, gL, dp, gM, gN, gO, dq, gP, W, gQ, gR, gS, dr, gT, am int32
	var gU, gV, gW, bT, gX, gY, aS, gZ, g0, g1, bU, bV, g2, g3, bW, g4 int32
	var g5, g6, an, ao, ap, g7, g8, g9, ha, hb, hc, ds, hd, he, hf, dt int32
	var du, hg, G, hh, dv, aT, aa, hi, hj, aq, hk, dw, hl, dx, hm, hn int32
	var ho, hp, hq, dy, hr, hs, aU, dz, ht, bX, hu, hv, hw, hx, hy, hz int32
	var hA, hB, dA, hC, hD, bY, hE, dB, hF, hG, bZ, hH, hI, hJ, hK, hL int32
	var hM, dC, hN, hO, hP, dD, hQ, dE, d, hR, dF, hS, hT, hU, hV, hW int32
	var dG, hX, hY, aV, dH, hZ, b0, h0, h1, h2, h3, h4, h5, h6, h7, dI int32
	var h8, h9, b1, ia, dJ, ib, ic, b2, id, ie, ig, ih, ii, ij, dK, ik int32
	var il, im, dL, in, g, io, b3, ip, b4, dM, b5, T, iq, ir, is, it int32
	var iu, iv, b6, iw, ix, iy, aW, b7, b8, iz, iA, iB, iC, iD, iE, iF int32
	var iG, dN, dO, iH, iI, dP, iJ, iK, iL, iM, iN, iO, iP, b9, iQ, iR int32
	var iS, dQ, iT, P, iU, aX, iV, iW, dR, ca, iX, dS, iY, iZ, i0, i1 int32
	var i2, dT, i3, i4, aY, dU, i5, i6, i7, i8, i9, ja, jb, dV, jc, jd int32
	var dW, ar, je, jf, cb, dX, jg, cc, dY, cd, jh, dZ, ji, jj, ce, jk int32
	var jl, jm, jn, jo, jp, jq, d0, jr, js, jt, d1, ju, aZ, jv, jw, jx int32
	var d2, as, at, jy, jz, d3, jA, jB, jC, jD, jE, d4, jF, jG, x, d5 int32
	var jH, jI, jJ, jK, jL, jM, jN, ab, jO, au, jP, cf, av, jQ, d6, cg int32
	var jR, d7, jS, jT, jU, d8, jV, X, jW, jX, jY, d9, jZ, aw, j0, j1 int32
	var j2, ch, j3, j4, a0, j5, j6, j7, ci, cj, j8, j9, ck, ka, kb, kc int32
	var ax, ay, az, kd, ke, kf, kg, kh, ki, ea, kj, kk, kl, eb, km, a1 int32
	var kn, ec, ed, ee, a2, c, B, aA, ko, cl, ef, eg, j, cm, Q, aB int32
	var kp, cn, eh, ei, co, a3, kq, kr, ks, kt, a4, ku, ej, kv, kw, kx int32
	var ky, kz, cp, kA, kB, kC, D, aC, aD, kD, kE, kF, kG, kH, kI, kJ int32
	var ac, kK, cq, kL, kM, ek, el, em, cr, kN, en, kO, kP, kQ, eo, kR int32
	var ad, kS, kT, a5, kU, kV, ep, eq, kW, ae, kX, kY, kZ, er, k0, k1 int32
	var a6, k2, k3, k4, a7, k5, k6, cs, k7, k8, k9, aE, aF, la, lb, lc int32
	var ld, le, lf, ct, lg, lh, li, lj, lk, ll, es, v, et, lm, ln, lo int32
	var y, a8, lp, cu, eu, cv, af, lq, lr, ev, ew, ls, lt, ex, a9, ba int32
	var lu, lv, lw, lx, ly, lz, bb, lA, lB, lC, lD, bc, cw, cx, cy, lE int32
	var lF, lG, lH, lI, lJ, lK, ey, lL, lM, cz, lN, ez, eA, lO, lP, eB int32
	var lQ, lR, lS, lT, lU, lV, lW, bd, lX, lY, lZ, eC, l2, cA, l3, cB int32
	var aG, l4, l5, l6, cC, l7, Y, H, z, l8, eD, cD, R, l9, cE, eE int32
	var be, ma, mb, mc, eF, cF, md, eG, me, mf, mg, mh, mi, cG, mj, mk int32
	var ml, E, aH, aI, mm, mn, mo, mp, mq, mr, ms, ag, mt, cH, mu, mv int32
	var eH, eI, eJ, cI, mw, eK, mx, my, mz, eL, mA, ah, mB, mC, bf, mD int32
	var mE, eM, eN, mF, ai, mG, mH, mI, eO, mJ, mK, bg, mL, mM, mN, bh int32
	var mO, mP, cJ, mQ, mR, mS, aJ, aK, mT, mU, mV, mW, mX, mY, cK, mZ int32
	var m0, m1, m2, m3, m4, eP, aj, eQ, m5, m6, eR, eS, K, aL, eT, eU int32
	var m7, m8, m9, eV, na, cL, nb, eW, nc, nd, cM, eX, eY, eZ, ne, e0 int32
	var e1, e2, bi, aM, aN, nf, ng, nh, e3, e4, ni, nj, bj, e5, nk, nl int32
	var bk, nm, e6, e7, bl, bm, bn, bo, bp, bq, nn, no, e8, e9, fa, br int32
	var bs, bt, aO, bu, bv, bw, bx, by, np, fb, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, nq, nr, bz, ns, nt, nu, fc, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, nv, nw, bA, nx, ny, nz, fd, fe, ff, fg, fh, fi, fj, fk, fl int32
	var nA, nB, c3, nC, nD, nE, k, l, n, o, p, q, r, s, t, u int32
	var nF, nG, nH, nI, nJ, nK, I, nL, nM, nN int32
	var nO, nP int64
	J = 0
	fm = m.G1
	if fm == 2 {
		goto L
	}
	h = l0
	L = l1
	aP = J
	bB = J
	aQ = J
	c4 = J
	c5 = J
	N = J
	A = J
	U = J
	c6 = J
M:
	fC = m.G1
	if fC == 2 {
		goto N
	}
	i = J
O:
	fJ = m.G1
	if fJ == 0 {
		goto P
	}
	aR = c4
	e = c5
	S = c6
Q:
	fM = m.G1
	if fM == 0 {
		goto R
	}
	bE = aR
S:
	fN = m.G1
	da = 0
	if base.B2i32(fN == da)|base.B2i32(i == da) != 0 {
		goto T
	}
	bP = L
U:
	gr = m.G1
	if gr == 0 {
		goto V
	}
W:
	f = bP
	bQ = bE
X:
	gs = m.G1
	if gs != 0 {
		goto Y
	}
	C = 0
Z:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(i == 1) != 0 {
		goto aa
	}
	G = aQ
ab:
	hh = m.G1
	if hh == 0 {
		goto ac
	}
	aT = aP
	aa = bQ
ad:
	hi = m.G1
	if hi == 0 {
		goto ae
	}
	aq = aT
af:
	hk = m.G1
	if aq != 0 {
		goto ag
	}
	dw = 1
ah:
	if dw != 0 {
		goto ai
	}
	d = aq
aj:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(i == 3) != 0 {
		goto ak
	}
	g = U
al:
	io = m.G1
	if io != 0 {
		goto am
	}
	b3 = base.B2i32(d != g)
an:
	ip = m.G1
	if ip == 0 {
		goto ao
	}
	b5 = b3
	T = N
ap:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(i == 4) != 0 {
		goto aq
	}
	P = b5
ar:
	iU = m.G1
	if iU != 0 {
		goto as
	}
	aX = base.B2i32(T == g)
at:
	iV = m.G1
	if iV == 0 {
		goto au
	}
	ca = aX
av:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(i == 5) != 0 {
		goto aw
	}
	aZ = ca
ax:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(i == 6) != 0 {
		goto ay
	}
	d2 = f
az:
	as = d2
	at = aZ
f:
	jy = m.G1
	if jy == 0 {
		goto aA
	}
aB:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(i == 7) != 0 {
		goto aC
	}
	a1 = at
aD:
	kn = m.G1
	if kn == 0 {
		goto aE
	}
	ee = as
aF:
	a2 = ee
	c = a1
	B = P
	aA = T
g:
	ko = m.G1
	if ko == 0 {
		goto aG
	}
	j = a2
	cm = C
	Q = aA
	aB = A
aH:
	kp = m.G1
	if kp == 0 {
		goto aI
	}
	co = cm
	a3 = aB
aJ:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(i == 8) != 0 {
		goto aK
	}
aL:
	ks = m.G1
	if ks == 0 {
		goto aM
	}
	a4 = co
aN:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(i == 9) != 0 {
		goto aO
	}
aP:
	lk = m.G1
	if lk == 0 {
		goto aQ
	}
	es = a4
aR:
	v = es
	et = a3
aS:
	lm = m.G1
	if lm == 0 {
		goto aT
	}
	y = Q
	a8 = et
aU:
	lp = m.G1
	if lp == 0 {
		goto aV
	}
	cv = h
	af = a8
aW:
	lq = m.G1
	if lq == 0 {
		goto aX
	}
	a9 = cv
	ba = B
aY:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(i == 10) != 0 {
		goto aZ
	}
	cA = a9
a0:
	l3 = m.G1
	if l3 == 0 {
		bl = cA
		bm = d
		bn = v
		bo = ba
		bp = af
		bq = g
		goto h
	}
	cB = cA
	aG = ba
a1:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(i == 11) != 0 {
		goto a2
	}
	cC = cB
a3:
	l7 = m.G1
	if l7 == 0 {
		bl = cC
		bm = d
		bn = v
		bo = aG
		bp = af
		bq = g
		goto h
	}
	Y = cC
	H = aG
	z = af
a4:
	l8 = m.G1
	if l8 == 0 {
		goto a5
	}
	cD = d
	R = g
a6:
	l9 = m.G1
	if l9 == 0 {
		goto a7
	}
	be = cD
a8:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(i == 12) != 0 {
		goto a9
	}
ba:
	mc = m.G1
	if mc == 0 {
		goto bb
	}
	cF = v
bc:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(i == 13) != 0 {
		goto bd
	}
be:
	m3 = m.G1
	if m3 == 0 {
		goto bf
	}
	eP = be
bg:
	aj = eP
	eQ = cF
bh:
	m5 = m.G1
	m6 = m.G1
	if m6 != 0 {
		goto bi
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	eS = j + z
	K = eR
	aL = eS
	eT = base.B2i32(eS <= eR)
bj:
	if eT != 0 {
		goto bk
	}
	eU = 1
bl:
	if eU == 0 {
		bi = K
		aM = aj
		aN = aL
		goto r
	}
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(i == 14) != 0 {
		goto bm
	}
	eV = aL
bn:
	na = m.G1
	if na == 0 {
		goto bo
	}
	e0 = K
	e1 = aj
	e2 = eV
bp:
	bi = e0
	aM = e1
	aN = e2
r:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(i == 15) != 0 {
		goto bq
	}
br:
	nh = m.G1
	if nh == 0 {
		goto bs
	}
	e6 = bi
	e7 = aM
bt:
	bl = e6
	bm = e7
	bn = aN
	bo = H
	bp = z
	bq = R
h:
	nn = m.G1
	if nn == 0 {
		goto bu
	}
	e9 = bl
	fa = bn
bv:
	br = e9
	bs = j
	bt = bm
	aO = fa
	bu = c
	bv = bo
	bw = y
	bx = bp
	by = bq
i:
	np = m.G1
	if np == 0 {
		goto bw
	}
	fb = br
	cN = bs
	cO = bt
	cP = aO
	cQ = bu
	cR = bv
	cS = bw
	cT = bx
	cU = by
bx:
	nq = m.G1
	if nq == 0 {
		goto by
	}
	bz = fb
bz:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(i == 16) != 0 {
		goto bA
	}
bB:
	nu = m.G1
	if nu == 0 {
		goto bC
	}
	fc = bz
	cV = cN
	cW = cO
	cX = cP
	cY = cQ
	cZ = cR
	c0 = cS
	c1 = cT
	c2 = cU
bD:
	nv = m.G1
	if nv == 0 {
		goto bE
	}
	bA = fc
bF:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(i == 17) != 0 {
		goto bG
	}
bH:
	nz = m.G1
	if nz == 0 {
		goto bI
	}
	fd = bA
	fe = cV
	ff = cW
	fg = cX
	fh = cY
	fi = cZ
	fj = c0
	fk = c1
	fl = c2
bJ:
	nA = m.G1
	if nA == 0 {
		goto bK
	}
	c3 = fd
bL:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(i == 18) != 0 {
		goto bM
	}
bN:
	nE = m.G1
	if nE == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 44
	fq = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(F)))
	fs = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(F)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(F)+20))
	fw = *(*int32)(unsafe.Add(a, uint32(F)+24))
	fx = *(*int32)(unsafe.Add(a, uint32(F)+28))
	fy = *(*int32)(unsafe.Add(a, uint32(F)+32))
	fz = *(*int32)(unsafe.Add(a, uint32(F)+36))
	fA = *(*int32)(unsafe.Add(a, uint32(F)+40))
	fB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	h = fr
	L = fB
	aP = fs
	bB = ft
	aQ = fu
	c4 = fw
	c5 = fv
	N = fx
	A = fy
	U = fz
	c6 = fA
	goto M
a:
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = u
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ + 4
	nK = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(I))) = k
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = S
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN + 44
	m.StepsLeft = b
	return 0
N:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	i = fI
	goto O
P:
	fK = m.G0
	bC = fK - 48
	m.G0 = bC
	*(*int32)(unsafe.Add(a, uint32(bC)+32)) = L
	fL = *(*int32)(unsafe.Add(a, _consts[9]))
	aR = base.B2i32(L == 0)
	e = bC
	S = fL
	goto Q
R:
	if aR != 0 {
		bD = aR
		goto s
	}
	c7 = L & 3
	if c7 != 0 {
		bD = c7
		goto s
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(L)))
	c9 = base.B2i32(c8&31 == 5)
	if c8&31 == 5 {
		f = L
		bQ = c9
		goto X
	}
	bD = c9
s:
	bE = bD
	goto S
T:
	bF = 0
	fO = m.G1
	if fO == 2 {
		goto bP
	}
	O = L
	db = bF
	bH = bF
bQ:
	fW = m.G1
	if fW == 2 {
		goto bR
	}
	bI = bF
bS:
	f3 = m.G1
	if f3 == 0 {
		goto bT
	}
	bK = db
bU:
	f6 = m.G1
	de = 0
	if base.B2i32(f6 == de)|base.B2i32(bI == de) != 0 {
		goto bV
	}
	V = bK
bW:
	f9 = m.G1
	if f9 != 0 {
		goto bX
	}
	bM = base.B2i32(V == 0)
bY:
	ga = m.G1
	if ga == 0 {
		goto bZ
	}
b0:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(bI == 1) != 0 {
		goto b1
	}
	dg = V
b2:
	dh = dg
b3:
	gf = m.G1
	if gf == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gq = m.G1
	if gq == 1 {
		k = h
		l = L
		n = aP
		o = bB
		p = aQ
		q = bE
		r = N
		s = A
		t = U
		u = 0
		goto a
	}
	bP = bO
	goto U
bP:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 12
	fS = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(bG)))
	fU = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	O = fT
	db = fV
	bH = fU
	goto bQ
t:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = dk
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = O
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = dj
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 12
	bO = 0
	goto j
bR:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	bI = f2
	goto bS
bT:
	f4 = base.B2i32(O == 0)
	if O == 0 {
		bJ = f4
		goto k
	}
	dc = O & 3
	if dc != 0 {
		bJ = dc
		goto k
	}
	dd = *(*int32)(unsafe.Add(a, uint32(O)))
	f5 = base.B2i32(dd&31 != 5)
	if dd&31 != 5 {
		bJ = f5
		goto k
	}
	bO = O
	goto j
k:
	bK = bJ
	goto bU
bV:
	bL = 0
	m.StepsLeft = b - 1
	f7 = Fn10915(m, O, 3473, bL, bL)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		di = bK
		dj = bH
		dk = bL
		goto t
	}
	V = f7
	goto bW
bX:
	bM = bH
	goto bY
bZ:
	if bM != 0 {
		goto u
	}
	if V&3 != 0 {
		goto u
	}
	gb = *(*int32)(unsafe.Add(a, uint32(V)))
	if gb&31 == 5 {
		dh = V
		goto b3
	}
u:
	goto b0
b1:
	m.StepsLeft = b - 1
	gd = Fn7672(m, O)
	a = m.M
	b = m.StepsLeft
	df = 1
	ge = m.G1
	if ge == df {
		di = V
		dj = bM
		dk = df
		goto t
	}
	dg = gd
	goto b2
b4:
	bO = dh
	goto j
V:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bP
	goto W
Y:
	C = bB
	goto Z
aa:
	dl = 0
	gu = m.G1
	if gu == 2 {
		goto b5
	}
	w = h
	dn = dl
b6:
	gB = m.G1
	if gB == 2 {
		goto b7
	}
	Z = dl
b8:
	gI = m.G1
	if gI != 0 {
		goto b9
	}
	ak = base.B2i32(w == 0)
ca:
	gJ = m.G1
	if gJ == 0 {
		goto cb
	}
	al = ak
cc:
	gK = m.G1
	if al != 0 {
		goto cd
	}
	do = 1
ce:
	bS = 0
	gL = m.G1
	if base.B2i32(gL == bS)|base.B2i32(Z == bS) != 0 {
		goto cf
	}
	dp = bS
cg:
	if dp != 0 {
		goto ch
	}
ci:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(Z == 1) != 0 {
		goto cj
	}
	W = al
ck:
	gQ = m.G1
	if gQ == 0 {
		goto cl
	}
	am = W
l:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(Z == 2) != 0 {
		goto cm
	}
cn:
	gW = m.G1
	if gW == 0 {
		goto co
	}
	bT = am
cp:
	gX = m.G1
	if gX == 0 {
		goto cq
	}
	aS = w
cr:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(Z == 3) != 0 {
		goto cs
	}
ct:
	g1 = m.G1
	if g1 == 0 {
		goto cu
	}
	bU = aS
	bV = bT
v:
	g2 = m.G1
	if g2 == 0 {
		goto cv
	}
	bW = bU
cw:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(Z == 4) != 0 {
		goto cx
	}
cy:
	g6 = m.G1
	if g6 == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	du = 1
	hg = m.G1
	if hg == du {
		k = h
		l = f
		n = aP
		o = C
		p = aQ
		q = bQ
		r = N
		s = A
		t = U
		u = du
		goto a
	}
	G = dt
	goto ab
b5:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 8
	gy = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(dm)))
	gA = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	w = gz
	dn = gA
	goto b6
b:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ap
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = an
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = ao
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 8
	dt = 0
	goto w
b7:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	Z = gH
	goto b8
b9:
	ak = dn
	goto ca
cb:
	if ak != 0 {
		am = ak
		goto l
	}
	if w&3 != 0 {
		am = ak
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if bR&2048 != 0 {
		am = bR
		goto l
	}
	al = base.B2i32(bR&16415 != 16389)
	goto cc
cd:
	do = gK
	goto ce
cf:
	dp = do
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn9598(m, w)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		an = w
		ao = al
		ap = 0
		goto b
	}
	goto ci
cj:
	m.StepsLeft = b - 1
	gO = Fn5144(m, w, 25746460)
	a = m.M
	b = m.StepsLeft
	dq = 1
	gP = m.G1
	if gP == dq {
		an = w
		ao = al
		ap = dq
		goto b
	}
	W = gO
	goto ck
cl:
	if W == 0 {
		bT = W
		goto cp
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if gR&2 == 0 {
		bU = w
		bV = W
		goto v
	}
	gS = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(gS)+16)))
	gT = base.B2i32(dr&2 == 0)
	if dr&2 == 0 {
		bU = gT
		bV = W
		goto v
	}
	dt = W
	goto w
cm:
	m.StepsLeft = b - 1
	Fn5243(m, w)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		an = w
		ao = am
		ap = 2
		goto b
	}
	goto cn
co:
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	gY = *(*int32)(unsafe.Add(a, _consts[6]))
	aS = gY
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn5099(m, aS, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		an = aS
		ao = bT
		ap = 3
		goto b
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	g3 = *(*int32)(unsafe.Add(a, _consts[6]))
	bW = g3
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn5099(m, bW, 25249461, 0)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		an = bW
		ao = bV
		ap = 4
		goto b
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	dv = *(*int32)(unsafe.Add(a, uint32(G)))
	aT = base.B2i32(dv == 2)
	aa = dv
	goto ad
ae:
	if aT != 0 {
		br = h
		bs = f
		bt = aT
		aO = C
		bu = G
		bv = aa
		bw = N
		bx = A
		by = U
		goto i
	}
	hj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aq = hj
	goto af
ag:
	dw = hk
	goto ah
ai:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(i == 2) != 0 {
		goto cA
	}
	dE = aq
cB:
	d = dE
	goto aj
cA:
	dx = 0
	hm = m.G1
	if hm == 2 {
		goto cC
	}
	aU = aa
	dz = dx
cD:
	ht = m.G1
	if ht != 0 {
		goto cE
	}
	bX = 0
cF:
	hu = m.G1
	hv = m.G1
	if hv == 2 {
		goto cG
	}
	dA = dx
cH:
	if base.B2i32(hu == 0)|base.B2i32(dA == 0) != 0 {
		goto cI
	}
	bY = aU
cJ:
	hE = m.G1
	if hE == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hQ = m.G1
	if hQ == 1 {
		k = h
		l = f
		n = aq
		o = C
		p = G
		q = aa
		r = N
		s = A
		t = U
		u = 2
		goto a
	}
	dE = dD
	goto cB
cL:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = 0
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	hM = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = aU
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = bX
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 8
	dD = 0
	goto x
cC:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 8
	hq = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(dy)))
	hs = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	aU = hr
	dz = hs
	goto cD
cE:
	bX = dz
	goto cF
cG:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	dA = hB
	goto cH
cI:
	m.StepsLeft = b - 1
	hC = Fn4623(m, aU)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		goto cL
	}
	bY = hC
	goto cJ
cK:
	if bY < 0 {
		bZ = bX
		goto y
	}
	dB = bY & 16777215
	hF = *(*int32)(unsafe.Add(a, _consts[7]))
	if hF <= dB {
		bZ = 0
		goto y
	}
	hG = *(*int32)(unsafe.Add(a, uint32(dB<<4)+uint32(_consts[8])))
	bZ = hG
y:
	dD = bZ
	goto x
ak:
	dF = 0
	hS = m.G1
	if hS == 2 {
		goto cM
	}
	aV = f
	dH = dF
cN:
	hZ = m.G1
	if hZ != 0 {
		goto cO
	}
	b0 = 0
cP:
	h0 = m.G1
	h1 = m.G1
	if h1 == 2 {
		goto cQ
	}
	dI = dF
cR:
	if base.B2i32(h0 == 0)|base.B2i32(dI == 0) != 0 {
		goto cS
	}
	b1 = aV
cT:
	ia = m.G1
	if ia == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	in = m.G1
	if in == 1 {
		k = h
		l = f
		n = d
		o = C
		p = G
		q = aa
		r = N
		s = A
		t = U
		u = 3
		goto a
	}
	g = dL
	goto al
cV:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = 0
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 4
	ij = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = aV
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = b0
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 8
	dL = 0
	goto z
cM:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 8
	hW = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(dG)))
	hY = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	aV = hX
	dH = hY
	goto cN
cO:
	b0 = dH
	goto cP
cQ:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	dI = h7
	goto cR
cS:
	m.StepsLeft = b - 1
	h8 = Fn4623(m, aV)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		goto cV
	}
	b1 = h8
	goto cT
cU:
	if b1 < 0 {
		b2 = b0
		goto A
	}
	dJ = b1 & 16777215
	ib = *(*int32)(unsafe.Add(a, _consts[7]))
	if ib <= dJ {
		b2 = 0
		goto A
	}
	ic = *(*int32)(unsafe.Add(a, uint32(dJ<<4)+uint32(_consts[8])))
	b2 = ic
A:
	dL = b2
	goto z
am:
	b3 = aa
	goto an
ao:
	if b3 == 0 {
		goto cW
	}
	if d == S {
		goto cX
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[10]))
	dM = base.B2i32(b4 != d)
	if dM == 0 {
		goto cY
	}
	b5 = dM
	T = b4
	goto ap
cW:
	a2 = f
	c = G
	B = f
	aA = N
	goto g
cX:
	a2 = f
	c = G
	B = f
	aA = N
	goto g
cY:
	a2 = f
	c = G
	B = f
	aA = b4
	goto g
aq:
	ir = m.G1
	if ir == 2 {
		goto cZ
	}
	aW = f
	b7 = g
	b8 = d
c0:
	iz = m.G1
	iA = m.G1
	if iA == 2 {
		goto c1
	}
	dN = 0
c2:
	if base.B2i32(iz == 0)|base.B2i32(dN == 0) != 0 {
		goto c3
	}
	dP = aW
c4:
	iJ = m.G1
	if iJ == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	iT = m.G1
	if iT == 1 {
		k = h
		l = f
		n = d
		o = C
		p = G
		q = b5
		r = T
		s = A
		t = g
		u = 4
		goto a
	}
	P = dQ
	goto ar
cZ:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 12
	iv = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = *(*int32)(unsafe.Add(a, uint32(b6)))
	ix = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	aW = iw
	b7 = ix
	b8 = iy
	goto c0
c6:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = dO
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aW
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = b8
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 12
	dQ = 0
	goto B
c1:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 4
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	dN = iG
	goto c2
c3:
	dO = 0
	m.StepsLeft = b - 1
	iH = Fn9590(m, aW, b7, b8, dO, 2)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		goto c6
	}
	dP = iH
	goto c4
c5:
	dQ = dP
	goto B
as:
	aX = G
	goto at
au:
	if aX != 0 {
		as = f
		at = aX
		goto f
	}
	iW = base.B2i32(f != P)
	if f != P {
		as = f
		at = iW
		goto f
	}
	dR = base.B2i32(g == S)
	if g == S {
		as = f
		at = dR
		goto f
	}
	ca = dR
	goto av
aw:
	dS = 0
	iY = m.G1
	if iY == 2 {
		goto c7
	}
	aY = d
	dU = dS
c8:
	i5 = m.G1
	if i5 == 2 {
		goto c9
	}
	dV = dS
da:
	jc = m.G1
	if jc == 0 {
		goto db
	}
	ar = dU
dc:
	je = m.G1
	if je == 0 {
		goto dd
	}
	cd = aY
de:
	jh = m.G1
	dZ = 0
	if base.B2i32(jh == dZ)|base.B2i32(dV == dZ) != 0 {
		goto df
	}
dg:
	jj = m.G1
	if jj == 0 {
		goto dh
	}
	ce = cd
C:
	jk = m.G1
	if jk == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ju = m.G1
	if ju == 1 {
		k = h
		l = f
		n = d
		o = C
		p = ca
		q = P
		r = T
		s = A
		t = g
		u = 5
		goto a
	}
	aZ = d1
	goto ax
c7:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 8
	i2 = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(i2)))
	i3 = *(*int32)(unsafe.Add(a, uint32(dT)))
	i4 = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	aY = i3
	dU = i4
	goto c8
dj:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = 0
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = cd
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = ar
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 8
	d1 = 0
	goto D
c9:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 4
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	dV = jb
	goto da
db:
	jd = m.G0
	dW = jd - 16
	m.G0 = dW
	ar = dW
	goto dc
dd:
	if aY == 0 {
		goto dk
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aY+68)))
	cb = jf & 16777215
	dX = base.B2i32(255 < uint32(cb))
	if dX == 0 {
		goto dl
	}
	dY = dX
dm:
	*(*int32)(unsafe.Add(a, uint32(ar))) = cb
	cd = dY
	goto de
dk:
	ce = 2
	goto C
dl:
	jg = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	cc = Fn4056(m, jg, cb)
	a = m.M
	b = m.StepsLeft
	if cc != 2 {
		ce = cc
		goto C
	}
	dY = cc
	goto dm
df:
	m.StepsLeft = b - 1
	Fn5129(m, 25184161, ar)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		goto dj
	}
	goto dg
dh:
	base.Wasm_trap_unreachable()
	for {
	}
di:
	m.G0 = ar + 16
	d1 = ce
	goto D
ay:
	m.StepsLeft = b - 1
	jw = Fn4661(m, aZ, f)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		k = h
		l = f
		n = d
		o = C
		p = aZ
		q = P
		r = T
		s = A
		t = g
		u = 6
		goto a
	}
	d2 = jw
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = P
	goto aB
aC:
	d3 = 0
	jA = m.G1
	if jA == 2 {
		goto dn
	}
	x = h
	d5 = d3
do:
	jH = m.G1
	if jH == 2 {
		goto dp
	}
	ab = d3
dq:
	jO = m.G1
	if jO != 0 {
		goto dr
	}
	au = base.B2i32(x == 0)
ds:
	jP = m.G1
	if jP == 0 {
		goto dt
	}
	av = au
du:
	jQ = m.G1
	if av != 0 {
		goto dv
	}
	d6 = 1
dw:
	cg = 0
	jR = m.G1
	if base.B2i32(jR == cg)|base.B2i32(ab == cg) != 0 {
		goto dx
	}
	d7 = cg
dy:
	if d7 != 0 {
		goto dz
	}
dA:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(ab == 1) != 0 {
		goto dB
	}
	X = av
dC:
	jW = m.G1
	if jW == 0 {
		goto dD
	}
	aw = X
m:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(ab == 2) != 0 {
		goto dE
	}
dF:
	j2 = m.G1
	if j2 == 0 {
		goto dG
	}
	ch = aw
dH:
	j3 = m.G1
	if j3 == 0 {
		goto dI
	}
	a0 = x
dJ:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(ab == 3) != 0 {
		goto dK
	}
dL:
	j7 = m.G1
	if j7 == 0 {
		goto dM
	}
	ci = a0
	cj = ch
E:
	j8 = m.G1
	if j8 == 0 {
		goto dN
	}
	ck = ci
dO:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(ab == 4) != 0 {
		goto dP
	}
dQ:
	kc = m.G1
	if kc == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	km = m.G1
	if km == 1 {
		k = h
		l = as
		n = d
		o = C
		p = at
		q = P
		r = T
		s = A
		t = g
		u = 7
		goto a
	}
	a1 = eb
	goto aD
dn:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 8
	jE = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(jE)))
	jF = *(*int32)(unsafe.Add(a, uint32(d4)))
	jG = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	x = jF
	d5 = jG
	goto do
c:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = az
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 4
	ki = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ax
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = ay
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 8
	eb = 0
	goto F
dp:
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK - 4
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	ab = jN
	goto dq
dr:
	au = d5
	goto ds
dt:
	if au != 0 {
		aw = au
		goto m
	}
	if x&3 != 0 {
		aw = au
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	if cf&2048 != 0 {
		aw = cf
		goto m
	}
	av = base.B2i32(cf&16415 != 16389)
	goto du
dv:
	d6 = jQ
	goto dw
dx:
	d7 = d6
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn9598(m, x)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		ax = x
		ay = av
		az = 0
		goto c
	}
	goto dA
dB:
	m.StepsLeft = b - 1
	jU = Fn5144(m, x, 25746460)
	a = m.M
	b = m.StepsLeft
	d8 = 1
	jV = m.G1
	if jV == d8 {
		ax = x
		ay = av
		az = d8
		goto c
	}
	X = jU
	goto dC
dD:
	if X == 0 {
		ch = X
		goto dH
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if jX&2 == 0 {
		ci = x
		cj = X
		goto E
	}
	jY = *(*int32)(unsafe.Add(a, uint32(x)+20))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(jY)+16)))
	jZ = base.B2i32(d9&2 == 0)
	if d9&2 == 0 {
		ci = jZ
		cj = X
		goto E
	}
	eb = X
	goto F
dE:
	m.StepsLeft = b - 1
	Fn5243(m, x)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		ax = x
		ay = aw
		az = 2
		goto c
	}
	goto dF
dG:
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	j4 = *(*int32)(unsafe.Add(a, _consts[6]))
	a0 = j4
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn5099(m, a0, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		ax = a0
		ay = ch
		az = 3
		goto c
	}
	goto dL
dM:
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	j9 = *(*int32)(unsafe.Add(a, _consts[6]))
	ck = j9
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn5099(m, ck, 25249461, 0)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		ax = ck
		ay = cj
		az = 4
		goto c
	}
	goto dQ
dR:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	ec = *(*int32)(unsafe.Add(a, uint32(a1)))
	ed = base.B2i32(ec == 2)
	if ec == 2 {
		br = h
		bs = ed
		bt = d
		aO = C
		bu = a1
		bv = P
		bw = T
		bx = A
		by = g
		goto i
	}
	ee = ed
	goto aF
aG:
	cl = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if cl == 0 {
		br = h
		bs = cl
		bt = d
		aO = C
		bu = c
		bv = B
		bw = aA
		bx = A
		by = g
		goto i
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	eg = 2
	j = cl
	cm = eg
	Q = ef
	aB = base.B2i32(ef == eg)
	goto aH
aI:
	if aB != 0 {
		v = cm
		et = aB
		goto aS
	}
	cn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cn&2048 != 0 {
		fb = h
		cN = j
		cO = d
		cP = cn
		cQ = c
		cR = B
		cS = Q
		cT = aB
		cU = g
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = Q
	eh = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = eh
	ei = int32(uint32(cn)>>14) & 1
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(ei)
	co = ei
	a3 = eh
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn9598(m, Q)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		k = h
		l = j
		n = d
		o = co
		p = c
		q = B
		r = Q
		s = a3
		t = g
		u = 8
		goto a
	}
	goto aL
aM:
	kt = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = kt
	nO = *(*int64)(unsafe.Add(a, uint32(e)+36))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = nO
	a4 = e + 16
	goto aN
aO:
	ej = 0
	kv = m.G1
	if kv == 2 {
		goto dS
	}
	D = h
	aC = c
	aD = a4
dT:
	kD = m.G1
	if kD == 2 {
		goto dU
	}
	ac = ej
dV:
	kK = m.G1
	if kK != 0 {
		goto dW
	}
	cq = base.B2i32(D == 0)
dX:
	kL = m.G1
	kM = m.G1
	if kM != 0 {
		goto dY
	}
	if cq != 0 {
		ae = D
		goto n
	}
	if D&3 != 0 {
		ae = D
		goto n
	}
	ek = *(*int32)(unsafe.Add(a, uint32(D)))
	if ek&2048 != 0 {
		ae = D
		goto n
	}
	el = base.B2i32(ek&16415 != 16389)
dZ:
	if el != 0 {
		goto d0
	}
	em = 1
d1:
	cr = 0
	kN = m.G1
	if base.B2i32(kN == cr)|base.B2i32(ac == cr) != 0 {
		goto d2
	}
	en = cr
d3:
	if en != 0 {
		goto d4
	}
d5:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(ac == 1) != 0 {
		goto d6
	}
	ad = D
d7:
	kS = m.G1
	if kS == 0 {
		goto d8
	}
	ae = ad
n:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(ac == 2) != 0 {
		goto d9
	}
ea:
	kZ = m.G1
	if kZ == 0 {
		goto eb
	}
	er = ae
ec:
	k0 = m.G1
	if k0 == 0 {
		goto ed
	}
	a6 = er
ee:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(ac == 3) != 0 {
		goto ef
	}
eg:
	k4 = m.G1
	if k4 == 0 {
		goto eh
	}
	a7 = a6
o:
	k5 = m.G1
	if k5 == 0 {
		goto ei
	}
	cs = a7
ej:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(ac == 4) != 0 {
		goto ek
	}
el:
	k9 = m.G1
	if k9 == 0 {
		goto em
	}
G:
	lj = m.G1
	if lj == 1 {
		k = h
		l = j
		n = d
		o = a4
		p = c
		q = B
		r = Q
		s = a3
		t = g
		u = 9
		goto a
	}
	goto aP
dS:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 12
	kz = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(kz)))
	kA = *(*int32)(unsafe.Add(a, uint32(cp)))
	kB = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	D = kA
	aC = kB
	aD = kC
	goto dT
d:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = aF
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 4
	lf = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aE
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = aD
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 12
	goto G
dU:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	ac = kJ
	goto dV
dW:
	cq = ej
	goto dX
dY:
	el = cq
	goto dZ
d0:
	em = kL
	goto d1
d2:
	en = em
	goto d3
d4:
	m.StepsLeft = b - 1
	Fn9598(m, D)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		aE = D
		aF = 0
		goto d
	}
	goto d5
d6:
	m.StepsLeft = b - 1
	kQ = Fn5144(m, D, 25746460)
	a = m.M
	b = m.StepsLeft
	eo = 1
	kR = m.G1
	if kR == eo {
		aE = D
		aF = eo
		goto d
	}
	ad = kQ
	goto d7
d8:
	if ad == 0 {
		er = ad
		goto ec
	}
	kT = base.B2i32(ad != aC)
	if ad != aC {
		a7 = kT
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if a5 == 2 {
		goto H
	}
	kU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if kU != a5 {
		a7 = a5
		goto o
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+8)))
	if kV != 1 {
		goto H
	}
	ep = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	kW = base.B2i32(ep != eq)
	if ep != eq {
		a7 = kW
		goto o
	}
H:
	goto G
d9:
	m.StepsLeft = b - 1
	Fn5243(m, ae)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		aE = ae
		aF = 2
		goto d
	}
	goto ea
eb:
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	k1 = *(*int32)(unsafe.Add(a, _consts[6]))
	a6 = k1
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn5099(m, a6, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		aE = a6
		aF = 3
		goto d
	}
	goto eg
eh:
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	k6 = *(*int32)(unsafe.Add(a, _consts[6]))
	cs = k6
	goto ej
ek:
	m.StepsLeft = b - 1
	Fn5099(m, cs, 25292407, 0)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		aE = cs
		aF = 4
		goto d
	}
	goto el
em:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	ll = *(*int32)(unsafe.Add(a, uint32(c)))
	es = ll
	goto aR
aT:
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	lo = *(*int32)(unsafe.Add(a, uint32(v)+12))
	y = lo
	a8 = base.B2i32(ln&64 == 0)
	goto aU
aV:
	if a8 == 0 {
		goto en
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cu != y {
		Y = h
		H = B
		z = cu
		goto a4
	}
	eu = cu
eo:
	cv = base.B2i32(d == S)
	af = eu
	goto aW
en:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	eu = a8
	goto eo
aX:
	if cv == 0 {
		goto ep
	}
eq:
	ev = B + 16
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	ls = base.B2i32(ew&32 == 0)
	if ew&32 == 0 {
		goto er
	}
	lt = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = lt
es:
	a9 = ex
	ba = ls
	goto aY
ep:
	lr = base.B2i32(g != S)
	if g != S {
		cB = lr
		aG = B
		goto a1
	}
	goto eq
er:
	ex = ev
	goto es
aZ:
	lv = m.G1
	if lv == 2 {
		goto et
	}
	bc = v
	cw = a9
	cx = j
	cy = d
eu:
	lE = m.G1
	if lE == 2 {
		goto ev
	}
	ey = 0
ew:
	lL = m.G1
	if lL == 0 {
		goto ex
	}
	cz = cy
ey:
	lN = m.G1
	ez = 0
	if base.B2i32(lN == ez)|base.B2i32(ey == ez) != 0 {
		goto ez
	}
	eB = bc
eA:
	lQ = m.G1
	if lQ == 0 {
		goto eB
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	l2 = m.G1
	if l2 == 1 {
		k = a9
		l = j
		n = d
		o = v
		p = c
		q = ba
		r = y
		s = af
		t = g
		u = 10
		goto a
	}
	cA = eC
	goto a0
et:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 16
	lz = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = *(*int32)(unsafe.Add(a, uint32(bb)))
	lB = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	lD = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bc = lA
	cw = lB
	cx = lC
	cy = lD
	goto eu
eC:
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = eA
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 4
	lW = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = cz
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + 16
	eC = 0
	goto I
ev:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 4
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	ey = lK
	goto ew
ex:
	m.StepsLeft = b - 1
	lM = Fn4619(m, cy)
	a = m.M
	b = m.StepsLeft
	cz = lM
	goto ey
ez:
	eA = 0
	m.StepsLeft = b - 1
	lO = Fn9686(m, bc, cw, cx, cz, eA)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		goto eC
	}
	eB = lO
	goto eA
eB:
	eC = eB
	goto I
a2:
	m.StepsLeft = b - 1
	l5 = Fn9688(m, v, aG)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		k = cB
		l = j
		n = d
		o = v
		p = c
		q = aG
		r = y
		s = af
		t = g
		u = 11
		goto a
	}
	cC = l5
	goto a3
a5:
	if z^2147483647 < j {
		fc = Y
		cV = j
		cW = d
		cX = v
		cY = c
		cZ = H
		c0 = y
		c1 = z
		c2 = g
		goto bD
	}
	eD = 2
	cD = eD
	R = base.B2i32(v == eD)
	goto a6
a7:
	if R != 0 {
		aj = cD
		eQ = v
		goto bh
	}
	cE = *(*int32)(unsafe.Add(a, uint32(v)))
	if cE&2048 != 0 {
		fd = Y
		fe = j
		ff = cE
		fg = v
		fh = c
		fi = H
		fj = y
		fk = z
		fl = R
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = v
	eE = int32(uint32(cE)>>14) & 1
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(eE)
	be = eE
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn9598(m, v)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		k = Y
		l = j
		n = be
		o = v
		p = c
		q = H
		r = y
		s = z
		t = R
		u = 12
		goto a
	}
	goto ba
bb:
	eF = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eF
	nP = *(*int64)(unsafe.Add(a, uint32(e)+36))
	*(*int64)(unsafe.Add(a, uint32(e))) = nP
	cF = eF
	goto bc
bd:
	eG = 0
	me = m.G1
	if me == 2 {
		goto eD
	}
	E = Y
	aH = c
	aI = e
eE:
	mm = m.G1
	if mm == 2 {
		goto eF
	}
	ag = eG
eG:
	mt = m.G1
	if mt != 0 {
		goto eH
	}
	cH = base.B2i32(E == 0)
eI:
	mu = m.G1
	mv = m.G1
	if mv != 0 {
		goto eJ
	}
	if cH != 0 {
		ai = E
		goto p
	}
	if E&3 != 0 {
		ai = E
		goto p
	}
	eH = *(*int32)(unsafe.Add(a, uint32(E)))
	if eH&2048 != 0 {
		ai = E
		goto p
	}
	eI = base.B2i32(eH&16415 != 16389)
eK:
	if eI != 0 {
		goto eL
	}
	eJ = 1
eM:
	cI = 0
	mw = m.G1
	if base.B2i32(mw == cI)|base.B2i32(ag == cI) != 0 {
		goto eN
	}
	eK = cI
eO:
	if eK != 0 {
		goto eP
	}
eQ:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(ag == 1) != 0 {
		goto eR
	}
	ah = E
eS:
	mB = m.G1
	if mB == 0 {
		goto eT
	}
	ai = ah
p:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(ag == 2) != 0 {
		goto eU
	}
eV:
	mI = m.G1
	if mI == 0 {
		goto eW
	}
	eO = ai
eX:
	mJ = m.G1
	if mJ == 0 {
		goto eY
	}
	bg = eO
eZ:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(ag == 3) != 0 {
		goto e0
	}
e1:
	mN = m.G1
	if mN == 0 {
		goto e2
	}
	bh = bg
q:
	mO = m.G1
	if mO == 0 {
		goto e3
	}
	cJ = bh
e4:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(ag == 4) != 0 {
		goto e5
	}
e6:
	mS = m.G1
	if mS == 0 {
		goto e7
	}
J:
	m2 = m.G1
	if m2 == 1 {
		k = Y
		l = j
		n = be
		o = cF
		p = c
		q = H
		r = y
		s = z
		t = R
		u = 13
		goto a
	}
	goto be
eD:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 12
	mi = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(mi)))
	mj = *(*int32)(unsafe.Add(a, uint32(cG)))
	mk = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	E = mj
	aH = mk
	aI = ml
	goto eE
e:
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = aK
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + 4
	mY = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aJ
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = aI
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 12
	goto J
eF:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 4
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	ag = ms
	goto eG
eH:
	cH = eG
	goto eI
eJ:
	eI = cH
	goto eK
eL:
	eJ = mu
	goto eM
eN:
	eK = eJ
	goto eO
eP:
	m.StepsLeft = b - 1
	Fn9598(m, E)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		aJ = E
		aK = 0
		goto e
	}
	goto eQ
eR:
	m.StepsLeft = b - 1
	mz = Fn5144(m, E, 25746460)
	a = m.M
	b = m.StepsLeft
	eL = 1
	mA = m.G1
	if mA == eL {
		aJ = E
		aK = eL
		goto e
	}
	ah = mz
	goto eS
eT:
	if ah == 0 {
		eO = ah
		goto eX
	}
	mC = base.B2i32(ah != aH)
	if ah != aH {
		bh = mC
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bf == 2 {
		goto K
	}
	mD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if mD != bf {
		bh = bf
		goto q
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+8)))
	if mE != 1 {
		goto K
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	mF = base.B2i32(eM != eN)
	if eM != eN {
		bh = mF
		goto q
	}
K:
	goto J
eU:
	m.StepsLeft = b - 1
	Fn5243(m, ai)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		aJ = ai
		aK = 2
		goto e
	}
	goto eV
eW:
	base.Wasm_trap_unreachable()
	for {
	}
eY:
	mK = *(*int32)(unsafe.Add(a, _consts[6]))
	bg = mK
	goto eZ
e0:
	m.StepsLeft = b - 1
	Fn5099(m, bg, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		aJ = bg
		aK = 3
		goto e
	}
	goto e1
e2:
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	mP = *(*int32)(unsafe.Add(a, _consts[6]))
	cJ = mP
	goto e4
e5:
	m.StepsLeft = b - 1
	Fn5099(m, cJ, 25292407, 0)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		aJ = cJ
		aK = 4
		goto e
	}
	goto e6
e7:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	m4 = *(*int32)(unsafe.Add(a, uint32(c)))
	eP = m4
	goto bg
bi:
	K = Y
	aL = eQ
	eT = y
	goto bj
bk:
	eU = m5
	goto bl
bm:
	m.StepsLeft = b - 1
	m8 = Fn9557(m, aj, aL)
	a = m.M
	b = m.StepsLeft
	m9 = m.G1
	if m9 == 1 {
		k = K
		l = j
		n = aj
		o = aL
		p = c
		q = H
		r = y
		s = z
		t = R
		u = 14
		goto a
	}
	eV = m8
	goto bn
bo:
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	nb = base.B2i32(z <= K)
	if z <= K {
		bi = K
		aM = cL
		aN = nb
		goto r
	}
	eW = cL + 16
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+1)))
	if nc&32 != 0 {
		goto e8
	}
	cM = eW
e9:
	eX = z - K
	if eX != 0 {
		goto fa
	}
	eZ = K
fb:
	ne = *(*int32)(unsafe.Add(a, uint32(c)))
	e0 = eZ
	e1 = ne
	e2 = cM
	goto bp
e8:
	nd = *(*int32)(unsafe.Add(a, uint32(eW)))
	cM = nd
	goto e9
fa:
	eY = K + cM
	base.MemoryFill(m, eY, int32(0), eX)
	eZ = eY
	goto fb
bq:
	m.StepsLeft = b - 1
	Fn9598(m, aM)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		k = bi
		l = j
		n = aM
		o = aN
		p = c
		q = H
		r = y
		s = z
		t = R
		u = 15
		goto a
	}
	goto br
bs:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	e4 = e3 + 16
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(e3)+1)))
	if ni&32 != 0 {
		goto fc
	}
	bj = e4
fd:
	e5 = H + 16
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if nk&32 != 0 {
		goto fe
	}
	bk = e5
ff:
	if j == 0 {
		bl = bk
		bm = bj
		bn = aN
		bo = H
		bp = z
		bq = R
		goto h
	}
	nm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	base.MemoryCopy(m, bj+nm, bk, j)
	e6 = bk
	e7 = bj
	goto bt
fc:
	nj = *(*int32)(unsafe.Add(a, uint32(e4)))
	bj = nj
	goto fd
fe:
	nl = *(*int32)(unsafe.Add(a, uint32(e5)))
	bk = nl
	goto ff
bu:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = e + 32
	no = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e8 = j + no
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e8
	e9 = e8
	fa = j
	goto bv
bw:
	m.G0 = e + 48
	m.StepsLeft = b
	return aO
by:
	nr = *(*int32)(unsafe.Add(a, _consts[6]))
	bz = nr
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn5099(m, bz, 25250545, 0)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == 1 {
		k = bz
		l = cN
		n = cO
		o = cP
		p = cQ
		q = cR
		r = cS
		s = cT
		t = cU
		u = 16
		goto a
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	nw = *(*int32)(unsafe.Add(a, _consts[2]))
	bA = nw
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn5099(m, bA, 25252996, 0)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		k = bA
		l = cV
		n = cW
		o = cX
		p = cY
		q = cZ
		r = c0
		s = c1
		t = c2
		u = 17
		goto a
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	nB = *(*int32)(unsafe.Add(a, _consts[6]))
	c3 = nB
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn5099(m, c3, 25250545, 0)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		k = c3
		l = fe
		n = ff
		o = fg
		p = fh
		q = fi
		r = fj
		s = fk
		t = fl
		u = 18
		goto a
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, dB, dC, dD, dE, dF, k, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var b, q, l, aY, aZ, N, am, a0, r, dP, dQ, dR, dS, dT, dU, dV int32
	var n, dW, an, dX, ao, dY, dZ, ap, aq, d0, bP, bQ, d1, d2, bR, d3 int32
	var d4, a1, ar, d5, d6, as, at, au, d7, d8, d9, bS, O, ea, bT, bU int32
	var bV, bW, eb, ec, a2, d, e, av, s, h, ed, aw, ee, bX, bY, a3 int32
	var P, I, ef, eg, bZ, Q, ax, eh, b0, ei, ej, b1, ek, b2, i, b3 int32
	var el, b4, em, b5, b6, b7, a4, b8, en, a5, b9, ca, R, ay, az, eo int32
	var cb, ep, eq, er, cc, j, cd, es, et, eu, ev, ce, ew, cf, cg, ch int32
	var ci, cj, a6, ck, cl, cm, ex, cn, a7, a8, a9, ey, aA, ez, eA, co int32
	var cp, cq, ba, bb, aB, S, eB, cr, T, aC, eC, cs, ct, cu, eD, eE int32
	var U, eF, eG, eH, eI, eJ, V, eK, eL, eM, eN, eO, f, cv, cw, cx int32
	var cy, eP, eQ, eR, eS, eT, eU, eV, bc, eW, aD, aE, D, bd, cz, eX int32
	var cA, be, eY, W, aF, X, J, eZ, bf, bg, Y, e0, cB, e1, e2, Z int32
	var e3, cC, cD, cE, aG, e4, cF, bh, e5, e6, cG, e7, bi, e8, cH, cI int32
	var cJ, cK, e9, fa, fb, fc, fd, fe, aa, ff, fg, fh, bj, fi, cL, cM int32
	var cN, ab, fj, cO, bk, bl, bm, bn, fk, cP, cQ, cR, bo, bp, bq, br int32
	var fl, fm, fn, bs, fo, fp, cS, o, bt, aH, bu, fq, cT, fr, cU, cV int32
	var K, E, fs, aI, t, ft, cW, aJ, fu, ac, bv, fv, fw, fx, fy, fz int32
	var fA, cX, fB, fC, aK, aL, fD, fE, fF, fG, fH, fI, fJ, fK, cY, fL int32
	var fM, cZ, fN, fO, fP, fQ, fR, fS, fT, c0, fU, fV, fW, c1, fX, aM int32
	var fY, c2, bw, bx, fZ, aN, f0, f1, c3, c4, c5, by, aO, aP, aQ, f2 int32
	var c6, ad, aR, f3, c7, c8, c9, f4, ae, f5, f6, f7, f8, f9, af, ga int32
	var gb, gc, gd, ge, g, da, db, dc, dd, gf, gg, gh, gi, gj, gk, gl int32
	var bz, gm, aS, aT, F, bA, de, gn, df, bB, gp, ag, aU, ah, L, gq int32
	var bC, bD, ai, gr, dg, gs, gt, aj, gu, dh, di, dj, aV, gv, dk, bE int32
	var gw, gx, dl, gy, bF, gz, dm, dn, do, dp, gA, gB, gC, gD, gE, gF int32
	var ak, gG, gH, gI, bG, gJ, dq, dr, ds, al, gK, dt, du, bH, dv, bI int32
	var gL, dw, gM, bJ, aW, bK, dx, gN, gO, gP, bL, gQ, gR, dy, aX, G int32
	var gS, bM, dz, dA, gT, gU, u, v, w, x, y, z, A, B, C, gV int32
	var gW, gX, gY, gZ, g0, p, g1, g2, g3 int32
	var bN, g4, g5, g6, bO, g7, g8, g9, ha, hb, hc, hd, he, hf int64
	H = 0
	dB = m.G1
	if dB == 2 {
		goto k
	}
	b = l0
	q = l1
	l = l2
	aY = l3
	aZ = H
	N = H
	am = H
	a0 = H
	r = H
l:
	dP = m.G1
	if dP == 2 {
		goto m
	}
	n = H
n:
	dW = m.G1
	if dW != 0 {
		goto o
	}
	an = base.B2i32(aY == 0)
p:
	dX = m.G1
	if dX == 0 {
		goto q
	}
	ap = an
	aq = aZ
r:
	d0 = m.G1
	bP = 0
	if base.B2i32(d0 == bP)|base.B2i32(n == bP) != 0 {
		goto s
	}
	bR = ap
t:
	d3 = m.G1
	if d3 == 0 {
		goto u
	}
	as = bR
	at = aq
	au = N
b:
	d7 = m.G1
	if d7 == 0 {
		goto v
	}
	a2 = q
	d = l
	e = as
	av = at
	s = au
	h = a0
w:
	ed = m.G1
	if ed == 0 {
		goto x
	}
	a3 = a2
	P = av
	I = am
y:
	ef = m.G1
	if ef == 0 {
		goto z
	}
	Q = a3
	ax = P
A:
	eh = m.G1
	if eh|ax == 0 {
		goto B
	}
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(n == 1) != 0 {
		goto C
	}
	b2 = Q
D:
	i = b2
	b3 = ax
E:
	el = m.G1
	if el == 0 {
		goto F
	}
	a4 = i
	b8 = b3
G:
	en = m.G1
	if en == 0 {
		goto H
	}
	R = a4
	ay = b8
	az = s
I:
	eo = m.G1
	if eo|az == 0 {
		goto J
	}
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(n == 2) != 0 {
		goto K
	}
	cc = R
L:
	j = cc
	cd = az
M:
	es = m.G1
	if es == 0 {
		goto N
	}
	ci = cd
	cj = I
O:
	a6 = j
	ck = ay
	cl = ci
	cm = cj
P:
	ex = m.G1
	if ex == 0 {
		goto Q
	}
R:
	cn = a6
	a7 = ck
	a8 = cl
	a9 = cm
S:
	ey = m.G1
	if ey != 0 {
		goto T
	}
	aA = base.B2i32(4096 < uint32(d))
U:
	ez = m.G1
	if ez == 0 {
		goto V
	}
	ba = aA
	bb = a7
	aB = a8
	S = a9
W:
	eB = m.G1
	if eB == 0 {
		goto X
	}
	T = ba
	aC = bb
Y:
	eC = m.G1
	if eC|aC == 0 {
		goto Z
	}
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(n == 3) != 0 {
		goto aa
	}
	cL = T
ab:
	cM = aC
	cN = aB
	ab = cL
ac:
	fj = m.G1
	if fj == 0 {
		goto ad
	}
	bl = ab
	bm = cM
	bn = cN
ae:
	fk = m.G1
	if fk == 0 {
		goto af
	}
	bo = bl
	bp = bm
	bq = bn
	br = S
ag:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(n == 4) != 0 {
		goto ah
	}
	bs = bo
ai:
	fo = m.G1
	if fo == 0 {
		goto aj
	}
	cS = bq
ak:
	o = bs
	bt = bp
	aH = cS
	bu = br
g:
	fq = m.G1
	if fq == 0 {
		goto al
	}
	cU = o
	cV = bt
	K = aH
	E = bu
am:
	fs = m.G1
	if fs == 0 {
		goto an
	}
	aI = cU
	t = cV
ao:
	ft = m.G1
	if ft == 0 {
		goto ap
	}
	ac = aI
	bv = r
aq:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(n == 5) != 0 {
		goto ar
	}
	aM = K
as:
	fY = m.G1
	if fY == 0 {
		goto at
	}
	c2 = ac
	bw = aM
	bx = bv
au:
	fZ = m.G1
	if fZ != 0 {
		goto av
	}
	aN = base.B2i32(4096 < uint32(t))
aw:
	f0 = m.G1
	if f0 == 0 {
		goto ax
	}
	by = aN
	aO = t
	aP = bw
	aQ = bx
ay:
	f2 = m.G1
	if f2 == 0 {
		goto az
	}
	ad = by
	aR = aO
aA:
	f3 = m.G1
	if f3|aR == 0 {
		goto aB
	}
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(n == 6) != 0 {
		goto aC
	}
	dq = aP
aD:
	dr = ad
	ds = aR
	al = dq
aE:
	gK = m.G1
	if gK == 0 {
		goto aF
	}
	bH = dr
	dv = ds
	bI = al
aG:
	gL = m.G1
	if gL == 0 {
		goto aH
	}
	bJ = bH
	aW = dv
	bK = bI
	dx = aQ
aI:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(n == 7) != 0 {
		goto aJ
	}
	bL = bK
aK:
	gQ = m.G1
	if gQ == 0 {
		goto aL
	}
	dy = bJ
aM:
	aX = dy
	G = bL
c:
	gS = m.G1
	if gS == 0 {
		goto aN
	}
d:
	m.StepsLeft = c
	return
k:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 36
	dF = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(k)))
	dH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(k)+28))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+32))
	dO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b = dG
	q = dO
	l = dH
	aY = dI
	aZ = dJ
	N = dK
	am = dL
	a0 = dM
	r = dN
	goto l
a:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = C
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = B
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 36
	m.StepsLeft = c
	return
m:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	n = dV
	goto n
o:
	an = aY
	goto p
q:
	if an != 0 {
		as = an
		at = aZ
		au = N
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dY = base.B2i32(ao == 2)
	if ao == 2 {
		as = ao
		at = dY
		au = N
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ap = ao
	aq = dZ
	goto r
s:
	bQ = 1
	m.StepsLeft = c - 1
	d1 = Fn2009(m, b, ap, aq, bQ)
	a = m.M
	c = m.StepsLeft
	d2 = m.G1
	if d2 == bQ {
		u = q
		v = l
		w = ap
		x = aq
		y = N
		z = am
		A = a0
		B = r
		C = 0
		goto a
	}
	bR = d1
	goto t
u:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = d4 - a1
	d5 = base.B2i32(uint32(ar) < uint32(l))
	if uint32(ar) < uint32(l) {
		as = ar
		at = a1
		au = d5
		goto b
	}
	if q == 0 {
		goto d
	}
	if l != 0 {
		goto aO
	}
aP:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + d6
	m.StepsLeft = c
	return
aO:
	base.MemoryCopy(m, a1, q, l)
	goto aP
v:
	if q == 0 {
		goto aQ
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = d9 - bS
	if O != 0 {
		goto aR
	}
aS:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bT = ea + O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bT
	bU = l - O
	bV = bT
	bW = q + O
aT:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a2 = ec
	d = bU
	e = b + 8
	av = bV
	s = eb
	h = bW
	goto w
aQ:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bU = l
	bV = d8
	bW = 0
	goto aT
aR:
	base.MemoryCopy(m, bS, q, O)
	goto aS
x:
	if a2 == 0 {
		goto aU
	}
	bX = am
aV:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a3 = bY
	P = base.B2i32(e != bY)
	I = bX
	goto y
aU:
	aw = av - s
	ee = base.B2i32(4096 < uint32(aw))
	if 4096 < uint32(aw) {
		cU = ee
		cV = av
		K = s
		E = aw
		goto am
	}
	bX = aw
	goto aV
z:
	if P != 0 {
		a4 = a3
		b8 = P
		goto G
	}
	eg = base.B2i32(s == 0)
	if s == 0 {
		cn = eg
		a7 = P
		a8 = s
		a9 = I
		goto S
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Q = bZ
	ax = base.B2i32(bZ == 0)
	goto A
B:
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b0
	i = Q
	b3 = b0
	goto E
C:
	m.StepsLeft = c - 1
	ej = Fn5838(m, 24)
	a = m.M
	c = m.StepsLeft
	b1 = 1
	ek = m.G1
	if ek == b1 {
		u = Q
		v = d
		w = e
		x = ax
		y = s
		z = I
		A = h
		B = r
		C = b1
		goto a
	}
	b2 = ej
	goto D
F:
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bN
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(i))) = bN
	g4 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(i))) = g6
	b4 = b + 16
	em = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b5 = base.B2i32(b4 != em)
	if b5 == 0 {
		goto aW
	}
	b7 = b5
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	a6 = i
	ck = b7
	cl = b4
	cm = I
	goto P
aW:
	b6 = i + 8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b6
	b7 = b6
	goto aX
H:
	a5 = a4
aY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if e != b9 {
		a5 = b9
		goto aY
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+36))
	R = ca
	ay = a5
	az = base.B2i32(ca == 0)
	goto I
J:
	cb = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cb
	j = R
	cd = cb
	goto M
K:
	m.StepsLeft = c - 1
	eq = Fn5838(m, 24)
	a = m.M
	c = m.StepsLeft
	er = m.G1
	if er == 1 {
		u = R
		v = d
		w = e
		x = ay
		y = az
		z = I
		A = h
		B = r
		C = 2
		goto a
	}
	cc = eq
	goto L
N:
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bO
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(j))) = bO
	et = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if et == eu {
		goto aZ
	}
a0:
	g7 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(j))) = g9
	ce = b + 16
	ew = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cf = base.B2i32(ce != ew)
	if cf == 0 {
		goto a1
	}
	ch = cf
a2:
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = j
	ci = ch
	cj = ce
	goto O
aZ:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ev
	goto a0
a1:
	cg = j + 8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cg
	ch = cg
	goto a2
Q:
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = e
	goto R
T:
	aA = cn
	goto U
V:
	if aA != 0 {
		bo = aA
		bp = a7
		bq = a8
		br = a9
		goto ag
	}
	eA = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(eA)
	co = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cq = co - cp
	ba = cp
	bb = co
	aB = cq
	S = base.B2i32(uint32(d) <= uint32(cq))
	goto W
X:
	if S != 0 {
		bl = ba
		bm = bb
		bn = aB
		goto ae
	}
	cr = *(*int32)(unsafe.Add(a, _consts[12]))
	T = cr
	aC = base.B2i32(cr == 0)
	goto Y
Z:
	cs = base.I32_ctz(T)
	ct = base.I32_rotl(int32(-2), cs)
	*(*int32)(unsafe.Add(a, _consts[12])) = ct & T
	cu = cs << 12
	eD = *(*int32)(unsafe.Add(a, _consts[13]))
	cM = cu
	cN = ct
	ab = cu + eD
	goto ac
aa:
	U = 0
	eF = m.G1
	if eF == 2 {
		goto a3
	}
	f = 28492160
	cv = U
	cw = U
	cx = U
	cy = U
a4:
	eP = m.G1
	if eP == 2 {
		goto a5
	}
	bc = U
a6:
	eW = m.G1
	if eW == 0 {
		goto a7
	}
	W = cv
	aF = cw
	X = cx
	J = cy
a8:
	eZ = m.G1
	if eZ == 0 {
		goto a9
	}
	bg = W
	Y = aF
ba:
	e0 = m.G1
	cB = 0
	if base.B2i32(e0 == cB)|base.B2i32(bc == cB) != 0 {
		goto bb
	}
	Z = bg
bc:
	e3 = m.G1
	if e3 == 0 {
		goto bd
	}
	cC = X
be:
	cD = Z
	cE = Y
	aG = cC
bf:
	e4 = m.G1
	if e4 == 0 {
		goto bg
	}
	bh = cD
bh:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(bc == 1) != 0 {
		goto bi
	}
	bi = bh
bj:
	e8 = m.G1
	if e8 == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fi = m.G1
	if fi == 1 {
		u = T
		v = d
		w = e
		x = aC
		y = aB
		z = S
		A = h
		B = r
		C = 3
		goto a
	}
	cL = bj
	goto ab
a3:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 20
	eJ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(V)))
	eL = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(V)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(V)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(V)+4))
	f = eK
	cv = eO
	cw = eL
	cx = eM
	cy = eN
	goto a4
h:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = cK
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = f
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = J
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 20
	bj = 0
	goto e
a5:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bc = eV
	goto a6
a7:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aD != aE {
		goto bl
	}
	be = aD
bm:
	eY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = be
	aF = base.B2i32(eY != be)
	X = aE
	J = aD
	goto a8
bl:
	D = aD
bn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if bd != 0 {
		goto bo
	}
	cA = D + 8
	if aE != cA {
		D = cA
		goto bn
	}
	be = aE
	goto bm
bo:
	cz = base.I32_ctz(bd)
	*(*int32)(unsafe.Add(a, uint32(D))) = base.I32_rotl(int32(-2), cz) & bd
	eX = *(*int32)(unsafe.Add(a, uint32(D+4)))
	ha = *(*int64)(unsafe.Add(a, uint32(f)))
	hb = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(f))) = hb
	*(*int64)(unsafe.Add(a, uint32(D))) = ha
	bj = eX + cz<<12
	goto e
a9:
	if aF != 0 {
		cD = W
		cE = aF
		aG = X
		goto bf
	}
	if W == J {
		goto bp
	}
	bf = int32(uint32(W-J) >> 2)
bq:
	bg = bf
	Y = bf << 3
	goto ba
bp:
	bf = 8
	goto bq
bb:
	m.StepsLeft = c - 1
	e1 = Fn5860(m, J, Y)
	a = m.M
	c = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		cH = bg
		cI = Y
		cJ = X
		cK = 0
		goto h
	}
	Z = e1
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Z + Y
	cC = X - J + Z
	goto be
bg:
	cF = aG + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cF
	hc = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = hc
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967294
	bh = cF
	goto bh
bi:
	m.StepsLeft = c - 1
	e6 = Fn5838(m, 131072)
	a = m.M
	c = m.StepsLeft
	cG = 1
	e7 = m.G1
	if e7 == cG {
		cH = bh
		cI = cE
		cJ = aG
		cK = cG
		goto h
	}
	bi = e6
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bi
	bj = bi
	goto e
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 16
	cO = 4096
	bk = ab + cO
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bk
	o = ab
	bt = bk
	aH = cO
	bu = S
	goto g
af:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bm
	cP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cQ
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cR = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cR
	o = bl
	bt = cR
	aH = bn
	bu = cQ
	goto g
ah:
	m.StepsLeft = c - 1
	fm = Fn5838(m, d)
	a = m.M
	c = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		u = bo
		v = d
		w = e
		x = bp
		y = bq
		z = br
		A = h
		B = r
		C = 4
		goto a
	}
	bs = fm
	goto ai
aj:
	fp = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(fp)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bs
	cS = d
	goto ak
al:
	if h != 0 {
		goto br
	}
	cT = o
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + aH
	fr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if e != fr {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	m.StepsLeft = c
	return
br:
	if d != 0 {
		goto bt
	}
bu:
	cT = o + d
	goto bs
bt:
	base.MemoryCopy(m, o, h, d)
	goto bu
an:
	aI = base.B2i32(K == 0)
	t = d + E
	goto ao
ap:
	if aI != 0 {
		c2 = aI
		bw = K
		bx = r
		goto au
	}
	cW = E
bv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aJ = cW << 1
	fu = base.B2i32(uint32(aJ) < uint32(t))
	if uint32(aJ) < uint32(t) {
		cW = aJ
		goto bv
	}
	ac = aJ
	bv = fu
	goto aq
ar:
	fw = m.G1
	if fw == 2 {
		goto bw
	}
	aK = K
	aL = ac
bx:
	fD = m.G1
	fE = m.G1
	if fE == 2 {
		goto by
	}
	cY = 0
bz:
	if base.B2i32(fD == 0)|base.B2i32(cY == 0) != 0 {
		goto bA
	}
	cZ = aK
bB:
	fN = m.G1
	if fN == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fX = m.G1
	if fX == 1 {
		u = ac
		v = d
		w = e
		x = t
		y = K
		z = E
		A = h
		B = bv
		C = 5
		goto a
	}
	aM = c1
	goto as
bw:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 8
	fA = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(cX)))
	fC = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	aK = fB
	aL = fC
	goto bx
bD:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = 0
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = aK
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = aL
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 8
	c1 = 0
	goto i
by:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	cY = fK
	goto bz
bA:
	m.StepsLeft = c - 1
	fL = Fn5858(m, aK, aL, aL)
	a = m.M
	c = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		goto bD
	}
	cZ = fL
	goto bB
bC:
	c1 = cZ
	goto i
at:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM
	aX = ac
	G = aM
	goto c
av:
	aN = c2
	goto aw
ax:
	if aN != 0 {
		bJ = aN
		aW = t
		bK = bw
		dx = bx
		goto aI
	}
	f1 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(f1)
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c5 = c3 - c4
	by = c5
	aO = base.B2i32(uint32(t) <= uint32(c5))
	aP = c4
	aQ = c3
	goto ay
az:
	if aO != 0 {
		bH = by
		dv = aO
		bI = aP
		goto aG
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[12]))
	ad = c6
	aR = base.B2i32(c6 == 0)
	goto aA
aB:
	c7 = base.I32_ctz(ad)
	*(*int32)(unsafe.Add(a, _consts[12])) = base.I32_rotl(int32(-2), c7) & ad
	c8 = *(*int32)(unsafe.Add(a, _consts[13]))
	c9 = c7 << 12
	dr = c8
	ds = c9
	al = c8 + c9
	goto aE
aC:
	ae = 0
	f5 = m.G1
	if f5 == 2 {
		goto bE
	}
	g = 28492160
	da = ae
	db = ae
	dc = ae
	dd = ae
bF:
	gf = m.G1
	if gf == 2 {
		goto bG
	}
	bz = ae
bH:
	gm = m.G1
	if gm == 0 {
		goto bI
	}
	ag = da
	aU = db
	ah = dc
	L = dd
bJ:
	gq = m.G1
	if gq == 0 {
		goto bK
	}
	bD = ag
	ai = aU
bL:
	gr = m.G1
	dg = 0
	if base.B2i32(gr == dg)|base.B2i32(bz == dg) != 0 {
		goto bM
	}
	aj = bD
bN:
	gu = m.G1
	if gu == 0 {
		goto bO
	}
	dh = ah
bP:
	di = aj
	dj = ai
	aV = dh
bQ:
	gv = m.G1
	if gv == 0 {
		goto bR
	}
	bE = di
bS:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(bz == 1) != 0 {
		goto bT
	}
	bF = bE
bU:
	gz = m.G1
	if gz == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gJ = m.G1
	if gJ == 1 {
		u = ad
		v = d
		w = e
		x = aR
		y = aP
		z = E
		A = h
		B = aQ
		C = 6
		goto a
	}
	dq = bG
	goto aD
bE:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 20
	f9 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(af)))
	gb = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(af)+16))
	ge = *(*int32)(unsafe.Add(a, uint32(af)+4))
	g = ga
	da = ge
	db = gb
	dc = gc
	dd = gd
	goto bF
j:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = dp
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = g
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = dm
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = do
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = L
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 20
	bG = 0
	goto f
bG:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	bz = gl
	goto bH
bI:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aS != aT {
		goto bW
	}
	bB = aS
bX:
	gp = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ag = bB
	aU = base.B2i32(gp != bB)
	ah = aT
	L = aS
	goto bJ
bW:
	F = aS
bY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if bA != 0 {
		goto bZ
	}
	df = F + 8
	if aT != df {
		F = df
		goto bY
	}
	bB = aT
	goto bX
bZ:
	de = base.I32_ctz(bA)
	*(*int32)(unsafe.Add(a, uint32(F))) = base.I32_rotl(int32(-2), de) & bA
	gn = *(*int32)(unsafe.Add(a, uint32(F+4)))
	hd = *(*int64)(unsafe.Add(a, uint32(g)))
	he = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(g))) = he
	*(*int64)(unsafe.Add(a, uint32(F))) = hd
	bG = gn + de<<12
	goto f
bK:
	if aU != 0 {
		di = ag
		dj = aU
		aV = ah
		goto bQ
	}
	if ag == L {
		goto b0
	}
	bC = int32(uint32(ag-L) >> 2)
b1:
	bD = bC
	ai = bC << 3
	goto bL
b0:
	bC = 8
	goto b1
bM:
	m.StepsLeft = c - 1
	gs = Fn5860(m, L, ai)
	a = m.M
	c = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		dm = bD
		dn = ai
		do = ah
		dp = 0
		goto j
	}
	aj = gs
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aj + ai
	dh = ah - L + aj
	goto bP
bR:
	dk = aV + 8
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dk
	hf = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = hf
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967294
	bE = dk
	goto bS
bT:
	m.StepsLeft = c - 1
	gx = Fn5838(m, 131072)
	a = m.M
	c = m.StepsLeft
	dl = 1
	gy = m.G1
	if gy == dl {
		dm = bE
		dn = dj
		do = aV
		dp = dl
		goto j
	}
	bF = gx
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bF
	bG = bF
	goto f
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 16
	dt = 4096
	du = al + dt
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = du
	aX = dt
	G = al
	goto c
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aQ
	dw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gM = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gM
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 16
	aX = bH
	G = bI
	goto c
aJ:
	m.StepsLeft = c - 1
	gO = Fn5838(m, aW)
	a = m.M
	c = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		u = bJ
		v = d
		w = e
		x = aW
		y = bK
		z = E
		A = h
		B = dx
		C = 7
		goto a
	}
	bL = gO
	goto aK
aL:
	gR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(gR)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bL
	dy = aW
	goto aM
aN:
	bM = G + E
	if h != 0 {
		goto b2
	}
	dz = bM
b3:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if dA == e {
		goto b4
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX + G
	goto d
b2:
	if d != 0 {
		goto b6
	}
b7:
	dz = d + bM
	goto b3
b6:
	base.MemoryCopy(m, bM, h, d)
	goto b7
b4:
	gT = *(*int32)(unsafe.Add(a, uint32(b)))
	gU = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(b))) = G + (gT - gU)
	goto b5
}
func Fn2366(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, cD, cE, cF, cG, cH, k, cI, cJ, cK, cL, cM, cN, cO, cP, c int32
	var af, S, i, aI, aJ, aK, aL, cQ, cR, cS, cT, cU, cV, cW, l, cX int32
	var cY, ag, cZ, bl, c0, bm, c1, c2, c3, c4, d, c5, aM, E, bn, aN int32
	var c6, ah, c7, ai, c8, bo, aj, c9, aO, J, bp, bq, br, bs, aP, bt int32
	var bu, bv, aQ, bw, bx, da, T, by, ak, db, dc, bz, bA, bB, U, V int32
	var z, n, e, h, dd, al, de, am, df, an, dg, dh, di, bC, dj, bD int32
	var bE, bF, ao, dk, bG, dl, dm, aR, dn, do, ap, dp, dq, aq, dr, ds int32
	var dt, aS, du, dv, dw, dx, dy, bH, bI, bJ, ar, dz, dA, W, dB, dC int32
	var dD, aT, aU, dE, dF, F, G, dG, dH, as, dI, bK, dJ, dK, dL, dM int32
	var dN, dO, bL, bM, at, bN, dP, g, K, A, dQ, au, dR, bO, dS, av int32
	var aw, dT, bP, dU, bQ, dV, dW, dX, aV, dY, dZ, bR, X, bS, d0, ax int32
	var Y, bT, d1, d2, aW, d3, bU, bV, aX, d4, d5, bW, d6, ay, d7, bX int32
	var B, az, d8, bY, d9, ea, bZ, b0, b1, aY, eb, aA, aZ, ec, ed, ee int32
	var b2, a0, aB, ef, aC, b3, eg, a1, b4, b5, Z, aa, ab, L, eh, b6 int32
	var H, b7, b8, a2, b9, ca, a3, cb, a4, ei, a5, ej, ek, el, em, en int32
	var a6, eo, ep, eq, f, cc, cd, er, es, et, eu, ev, ew, ex, a7, ey int32
	var ce, I, a8, ez, aD, eA, eB, eC, cf, cg, ch, aE, aF, eD, ci, cj int32
	var eE, eF, a9, eG, ck, eH, eI, eJ, eK, eL, cl, cm, ac, ba, eM, eN int32
	var eO, eP, eQ, eR, cn, eS, aG, eT, eU, co, aH, eV, eW, cp, bb, eX int32
	var cq, cr, cs, eY, eZ, e0, e1, e2, e3, bc, e4, e5, e6, ct, e7, bd int32
	var e8, e9, be, cu, fa, fb, bf, fc, fd, fe, ff, cv, C, fg, p, q int32
	var r, s, t, u, v, w, fh, fi, fj, fk, fl, fm, o, fn, fo, fp int32
	var cw, fq, fr, fs, ad, bg, bh, ft, N, bi, bj, cx, O, j, D, cy int64
	var cz, cA, bk, cB, cC, P, Q, ae, x, y int64
	_, _ = dv, dx
	R = 0
	cw = 0
	cD = m.G1
	if cD == 2 {
		goto q
	}
	c = l0
	af = l1
	ad = l2
	S = l3
	i = l4
	aI = R
	aJ = R
	aK = R
	bg = cw
	bh = cw
	aL = R
r:
	cQ = m.G1
	if cQ == 2 {
		goto s
	}
	l = R
t:
	cX = m.G1
	if cX == 0 {
		goto u
	}
	ag = af
v:
	cZ = m.G1
	if ag != 0 {
		goto w
	}
	bl = 1
x:
	if bl != 0 {
		goto y
	}
z:
	c3 = m.G1
	if c3 == 0 {
		goto A
	}
	d = ag
B:
	c5 = m.G1
	if c5 == 0 {
		goto C
	}
	z = aI
	n = aJ
	e = aK
	j = bg
	D = bh
	h = aL
D:
	dd = m.G1
	if dd == 0 {
		goto E
	}
	al = S
F:
	de = m.G1
	if de == 0 {
		goto G
	}
	am = al
H:
	df = m.G1
	if df == 0 {
		goto I
	}
	an = am
J:
	dg = m.G1
	if dg == 0 {
		goto K
	}
	ao = an
L:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(l == 1) != 0 {
		goto M
	}
N:
	dm = m.G1
	if dm == 0 {
		F = ao
		G = n
		goto c
	}
	aR = ao
i:
	dn = m.G1
	if dn == 0 {
		goto O
	}
	ap = aR
P:
	dp = m.G1
	if dp == 0 {
		goto Q
	}
	aq = ap
R:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(l == 2) != 0 {
		goto S
	}
	aS = n
T:
	du = m.G1
	if du == 0 {
		goto U
	}
	bI = aq
V:
	bJ = bI
	ar = aS
W:
	dz = m.G1
	if dz == 0 {
		goto X
	}
	W = bJ
Y:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(l == 3) != 0 {
		goto Z
	}
aa:
	dD = m.G1
	if dD == 0 {
		F = W
		G = ar
		goto c
	}
	aT = W
	aU = ar
ab:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(l == 4) != 0 {
		goto ac
	}
ad:
	F = aT
	G = aU
c:
	dG = m.G1
	if dG == 0 {
		goto ae
	}
	as = d
af:
	dI = m.G1
	if as != 0 {
		goto ag
	}
	bK = 1
ah:
	if bK != 0 {
		goto ai
	}
aj:
	dM = m.G1
	if dM == 0 {
		goto ak
	}
j:
	dO = m.G1
	if dO == 0 {
		goto al
	}
	g = as
	K = F
	A = G
am:
	dQ = m.G1
	if dQ != 0 {
		goto an
	}
	au = base.B2i32(i != -1)
ao:
	dR = m.G1
	if dR == 0 {
		goto ap
	}
	av = i
	aw = au
	P = D
aq:
	dT = m.G1
	if dT|aw == 0 {
		goto ar
	}
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(l == 6) != 0 {
		goto as
	}
	aV = av
at:
	dY = m.G1
	if dY == 0 {
		goto au
	}
	bR = aV
av:
	X = bR
	bS = aw
aw:
	d0 = m.G1
	if d0 == 0 {
		goto ax
	}
	Y = X
	bT = bS
	Q = P
ay:
	d1 = m.G1
	if d1 == 0 {
		goto az
	}
	aW = bT
aA:
	d3 = m.G1
	if d3|aW == 0 {
		goto aB
	}
	aX = aW
aC:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(l == 7) != 0 {
		goto aD
	}
aE:
	bW = aX
aF:
	d6 = m.G1
	if d6 == 0 {
		goto aG
	}
	ay = bW
aH:
	d7 = m.G1
	if d7 == 0 {
		goto aI
	}
	B = Y
	az = ay
aJ:
	d8 = m.G1
	if d8 == 0 {
		goto aK
	}
	aA = B
	aZ = az
aL:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(l == 8) != 0 {
		goto aM
	}
	b2 = aZ
aN:
	a0 = aA
	aB = b2
aO:
	ef = m.G1
	if ef == 0 {
		goto aP
	}
	aC = a0
	b3 = aB
aQ:
	eg = m.G1
	if eg == 0 {
		goto aR
	}
	b4 = g
	b5 = h
aS:
	Z = b4
	aa = aC
	ab = b3
	ae = Q
	L = b5
d:
	eh = m.G1
	if eh == 0 {
		goto aT
	}
	a3 = Z
	cb = aa
	a4 = A
aU:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(l == 9) != 0 {
		goto aV
	}
	bd = a3
aW:
	e8 = m.G1
	if e8 == 0 {
		goto aX
	}
	cv = bd
aY:
	C = cv
b:
	fg = m.G1
	if fg == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 56
	cH = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(k)))
	fq = *(*int64)(unsafe.Add(a, uint32(k)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(k)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(k)+32))
	fr = *(*int64)(unsafe.Add(a, uint32(k)+36))
	fs = *(*int64)(unsafe.Add(a, uint32(k)+44))
	cO = *(*int32)(unsafe.Add(a, uint32(k)+52))
	cP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = cI
	af = cP
	ad = fq
	S = cJ
	i = cK
	aI = cL
	aJ = cM
	aK = cN
	bg = fr
	bh = fs
	aL = cO
	goto r
a:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = w
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(o)+36)) = x
	*(*int64)(unsafe.Add(a, uint32(o)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = v
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 56
	m.StepsLeft = b
	return 0
s:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	l = cW
	goto t
u:
	if af != 0 {
		d = af
		goto B
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	ag = base.B2i32(cY&144 == 0)
	goto v
w:
	bl = cZ
	goto x
y:
	c0 = m.G1
	bm = 0
	if base.B2i32(c0 == bm)|base.B2i32(l == bm) != 0 {
		goto a0
	}
a1:
	c2 = m.G1
	if c2 == 0 {
		goto a2
	}
	goto z
a0:
	m.StepsLeft = b - 1
	Fn2367(m, c)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		p = ag
		q = S
		r = i
		s = aI
		t = aJ
		u = aK
		x = bg
		y = bh
		v = aL
		w = 0
		goto a
	}
	goto a1
a2:
	m.StepsLeft = b
	return 0
A:
	c4 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(c4)
	m.StepsLeft = b
	return 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aM != 0 {
		goto a3
	}
	N = 1000000000
a4:
	E = S & 31
	if ad < 0 {
		goto a5
	}
	if E != 0 {
		goto a6
	}
	bz = 16
a7:
	bA = 1
	if uint32(E) <= uint32(bA) {
		goto a8
	}
	bB = E
a9:
	U = bB
	O = ad
	V = bz
e:
	z = base.B2i32(O <= N)
	n = U
	e = aM
	j = O
	D = N
	h = V
	goto D
a3:
	ft = int64(*(*int32)(unsafe.Add(a, uint32(aM)+128)))
	N = ft
	goto a4
a5:
	bn = 1
	if E != bn {
		goto ba
	}
	if d&3 == 0 {
		J = d
		goto f
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if c6 == 0 {
		goto bb
	}
	ah = d + 1
	if ah&3 == 0 {
		J = ah
		goto f
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if c7 == 0 {
		T = ah
		goto g
	}
	ai = d + 2
	if ai&3 == 0 {
		J = ai
		goto f
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if c8 == 0 {
		T = ai
		goto g
	}
	bo = 3
	aj = d + bo
	if aj&bo == 0 {
		J = aj
		goto f
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if c9 == 0 {
		T = aj
		goto g
	}
	aO = d + 4
	if aO&3 != 0 {
		T = aO
		goto g
	}
	J = aO
f:
	bp = J - 5
	bq = J - 4
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 4
	bs = bp + br
	aP = bq + br
	bt = *(*int32)(unsafe.Add(a, uint32(aP)))
	bu = -2139062144
	if (16843008-bt|bt)&bu == bu {
		bp = bs
		bq = aP
		goto bc
	}
	bv = bs
	aQ = aP
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = 1
	bx = bv + bw
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if da != 0 {
		bv = bx
		aQ = aQ + bw
		goto bd
	}
	T = bx
g:
	by = T - d
be:
	U = bn
	O = base.I64_extend_i32_u(by)
	V = 514
	goto e
bf:
	ak = d
	bj = bi
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ak+1))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if db|dc == 0 {
		goto bh
	}
	cx = bj + 2
	if cx <= N {
		ak = ak + 2
		bj = cx
		goto bg
	}
	U = E
	O = N&9223372036854775806 + 2
	V = aN
	goto e
ba:
	bi = 0
	aN = 514
	if bi <= N {
		goto bf
	}
	U = E
	O = bi
	V = aN
	goto e
bb:
	by = 0
	goto be
bh:
	U = E
	O = bj
	V = aN
	goto e
a6:
	bz = 2
	goto a7
a8:
	bB = bA
	goto a9
E:
	if z != 0 {
		g = d
		K = S
		A = n
		goto am
	}
	al = base.B2i32(4294967293 < uint32(i-1))
	goto F
G:
	if al != 0 {
		F = al
		G = n
		goto c
	}
	am = base.B2i32(i != 1450)
	goto H
I:
	if am != 0 {
		aT = am
		aU = n
		goto ab
	}
	an = base.B2i32(e == 0)
	goto J
K:
	if an != 0 {
		aR = an
		goto i
	}
	dh = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if uint32(dh) <= uint32(d) {
		goto bi
	}
	di = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(di) <= uint32(d) {
		goto bj
	}
	dj = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if !(uint32(d) < uint32(dj)) {
		bD = *(*int32)(unsafe.Add(a, uint32(e)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = bD
		*(*int32)(unsafe.Add(a, uint32(e)+360)) = d
		F = bD
		G = n
		goto c
	}
bi:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+552))
	bF = base.B2i32(bE == 0)
	if bE == 0 {
		aR = bF
		goto i
	}
	ao = bF
	goto L
bj:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = d
	F = bC
	G = n
	goto c
M:
	m.StepsLeft = b - 1
	Fn2290(m, e, d)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dl = m.G1
	if dl == bG {
		p = d
		q = ao
		r = i
		s = z
		t = n
		u = e
		x = j
		y = D
		v = h
		w = bG
		goto a
	}
	goto N
O:
	do = *(*int32)(unsafe.Add(a, _consts[14]))
	ap = base.B2i32(do == 0)
	goto P
Q:
	if ap != 0 {
		bJ = ap
		ar = n
		goto W
	}
	dq = *(*int32)(unsafe.Add(a, _consts[15]))
	aq = dq
	goto R
S:
	m.StepsLeft = b - 1
	ds = m.T0[aq].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		p = d
		q = aq
		r = i
		s = z
		t = n
		u = e
		x = j
		y = D
		v = h
		w = 2
		goto a
	}
	aS = ds
	goto T
U:
	dv = 28492568
	dw = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = dw - aS
	dx = 28492604
	dy = *(*int32)(unsafe.Add(a, _consts[17]))
	bH = dy - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = bH
	bI = bH
	goto V
X:
	dA = *(*int32)(unsafe.Add(a, _consts[18]))
	W = dA
	goto Y
Z:
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		p = d
		q = W
		r = i
		s = z
		t = ar
		u = e
		x = j
		y = D
		v = h
		w = 3
		goto a
	}
	goto aa
ac:
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		p = d
		q = aT
		r = i
		s = z
		t = aU
		u = e
		x = j
		y = D
		v = h
		w = 4
		goto a
	}
	goto ad
ae:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	as = base.B2i32(dH&144 == 0)
	goto af
ag:
	bK = dI
	goto ah
ai:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(l == 5) != 0 {
		goto bk
	}
bl:
	dL = m.G1
	if dL == 0 {
		goto j
	}
	goto aj
bk:
	m.StepsLeft = b - 1
	Fn2367(m, c)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		p = as
		q = F
		r = i
		s = z
		t = G
		u = e
		x = j
		y = D
		v = h
		w = 5
		goto a
	}
	goto bl
ak:
	dN = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(dN)
	goto j
al:
	bL = 18
	bM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bM == 0 {
		C = bL
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(bM)+288))
	if at == 0 {
		C = bL
		goto b
	}
	bN = 18
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bN
	dP = *(*int32)(unsafe.Add(a, uint32(at)+40))
	*(*int32)(unsafe.Add(a, uint32(at)+40)) = dP + 1
	m.StepsLeft = b
	return bN
an:
	au = z
	goto ao
ap:
	if au != 0 {
		Y = i
		bT = au
		Q = D
		goto ay
	}
	if A == 1 {
		goto bm
	}
	cy = 2
bn:
	cz = 0
	if ad < cz {
		goto bo
	}
	cA = cz
bp:
	bk = j + cA
	cB = 32
	if cB < bk {
		goto bq
	}
	cC = cB
br:
	bO = base.I32_wrap_i64(cC)
	dS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	av = bO
	aw = base.B2i32(dS < bO)
	P = bk
	goto aq
bm:
	cy = 1
	goto bn
bo:
	cA = cy
	goto bp
bq:
	cC = bk
	goto br
ar:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bP
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	bQ = dU & 45
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bQ)
	X = bP
	bS = bQ
	goto aw
as:
	m.StepsLeft = b - 1
	dW = Fn2363(m, c, av, 0)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		p = g
		q = K
		r = av
		s = aw
		t = A
		u = e
		x = j
		y = P
		v = h
		w = 6
		goto a
	}
	aV = dW
	goto at
au:
	if aV == 0 {
		dZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
		bR = dZ
		goto av
	}
	m.StepsLeft = b
	return 7
ax:
	ax = base.I32_wrap_i64(P)
	if ax == 0 {
		Z = g
		aa = X
		ab = ax
		ae = P
		L = h
		goto d
	}
	base.MemoryCopy(m, X, g, ax)
	Z = g
	aa = X
	ab = ax
	ae = P
	L = h
	goto d
az:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	aW = d2 & 144
	goto aA
aB:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bV = base.B2i32(bU == 0)
	if bU == 0 {
		bW = bV
		goto aF
	}
	aX = bV
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2435(m, c)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		p = g
		q = K
		r = Y
		s = aX
		t = A
		u = e
		x = j
		y = Q
		v = h
		w = 7
		goto a
	}
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	ay = base.B2i32(Y != 1450)
	goto aH
aI:
	if ay != 0 {
		aC = Y
		b3 = ay
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	B = bX
	az = base.B2i32(bX == 0)
	goto aJ
aK:
	if az != 0 {
		aY = az
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)+384))
	d9 = base.B2i32(uint32(bY) <= uint32(g))
	if uint32(bY) <= uint32(g) {
		aY = d9
		goto h
	}
	ea = *(*int32)(unsafe.Add(a, uint32(B)+372))
	if uint32(ea) <= uint32(g) {
		a0 = B
		aB = 128
		goto aO
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+376))
	b0 = base.B2i32(uint32(g) < uint32(bZ))
	if uint32(g) < uint32(bZ) {
		aY = b0
		goto h
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(B)+334)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b1
	Z = b1
	aa = B
	ab = b0
	ae = Q
	L = h
	goto d
h:
	eb = *(*int32)(unsafe.Add(a, _consts[15]))
	aA = eb
	aZ = aY
	goto aL
aM:
	m.StepsLeft = b - 1
	ed = m.T0[aA].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		p = g
		q = K
		r = aA
		s = aZ
		t = A
		u = e
		x = j
		y = Q
		v = h
		w = 8
		goto a
	}
	b2 = ed
	goto aN
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	Z = g
	aa = a0
	ab = aB
	ae = Q
	L = h
	goto d
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aC
	if aC != 0 {
		goto bs
	}
	a1 = 8192
bt:
	b4 = a1
	b5 = h | a1
	goto aS
bs:
	a1 = 4096
	goto bt
aT:
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(A)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(L)
	b6 = base.I32_wrap_i64(j) & 2147483647
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b6
	H = 0
	if base.I32_extend8_s(K) < H {
		C = H
		goto b
	}
	if uint32(A) < 2 {
		C = H
		goto b
	}
	if uint32(b6) < 2 {
		C = H
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+1)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if a2 != 255 {
		goto k
	}
	if b8&255 != 254 {
		goto k
	}
	ca = 2
bu:
	a3 = H
	cb = a2
	a4 = ca
	goto aU
k:
	if a2 != 254 {
		C = H
		goto b
	}
	b9 = 255
	if b8&b9 != b9 {
		C = H
		goto b
	}
	ca = 3
	goto bu
aV:
	a5 = 0
	ej = m.G1
	if ej == 2 {
		goto bv
	}
	f = c
	cc = a5
	cd = a5
bw:
	er = m.G1
	if er == 2 {
		goto bx
	}
	a7 = a5
by:
	ey = m.G1
	if ey == 0 {
		goto bz
	}
	I = cc
	a8 = cd
bA:
	ez = m.G1
	if ez == 0 {
		goto bB
	}
	aD = a8
bC:
	eA = m.G1
	if eA == 0 {
		goto bD
	}
	aE = I
	aF = aD
bE:
	eD = m.G1
	ci = 0
	if base.B2i32(eD == ci)|base.B2i32(a7 == ci) != 0 {
		goto bF
	}
	a9 = aF
bG:
	eG = m.G1
	if eG == 0 {
		goto bH
	}
	cm = aE
bI:
	ac = cm
	ba = a9
l:
	eM = m.G1
	if eM == 0 {
		goto bJ
	}
bK:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(a7 == 1) != 0 {
		goto bL
	}
	aG = ac
bM:
	eT = m.G1
	if eT == 0 {
		goto bN
	}
	co = aG
bO:
	aH = co
m:
	eV = m.G1
	if eV == 0 {
		goto bP
	}
	cp = aH
bQ:
	bb = cp
n:
	eX = m.G1
	if eX == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	e7 = m.G1
	if e7 == 1 {
		p = a3
		q = K
		r = cb
		s = ab
		t = a4
		u = e
		x = j
		y = ae
		v = L
		w = 9
		goto a
	}
	bd = ct
	goto aW
bv:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 12
	en = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(a6)))
	ep = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	f = eo
	cc = eq
	cd = ep
	goto bw
p:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = cs
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = f
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = cr
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 12
	ct = 0
	goto o
bx:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	a7 = ex
	goto by
bz:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	I = ce
	a8 = base.B2i32(ce&18 == 0)
	goto bA
bB:
	if a8 != 0 {
		aH = I
		goto m
	}
	aD = base.B2i32(I&1024 == 0)
	goto bC
bD:
	if aD != 0 {
		ac = I
		ba = aD
		goto l
	}
	eB = *(*int32)(unsafe.Add(a, uint32(f)))
	eC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cf = eB + eC
	if cf <= 0 {
		goto bS
	}
	ch = cf
bT:
	aE = 7
	aF = ch
	goto bE
bS:
	cg = 1
	if I&16 == 0 {
		ac = I
		ba = cg
		goto l
	}
	ch = cg
	goto bT
bF:
	cj = 1
	m.StepsLeft = b - 1
	eE = Fn2363(m, f, aF, cj)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == cj {
		cq = aE
		cr = aF
		cs = 0
		goto p
	}
	a9 = eE
	goto bG
bH:
	if a9 != 0 {
		bb = aE
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if ck != 0 {
		goto bU
	}
bV:
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	eK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eJ + eK
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	cl = eL & -1537
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cl)
	cm = cl
	goto bI
bU:
	eH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryFill(m, eH+eI, int32(0), ck)
	goto bV
bJ:
	eN = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if eN != 0 {
		goto bW
	}
bX:
	goto bK
bW:
	eO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if eO == eP {
		aH = ac
		goto m
	}
	goto bX
bL:
	m.StepsLeft = b - 1
	eR = Fn2449(m, f)
	a = m.M
	b = m.StepsLeft
	cn = 1
	eS = m.G1
	if eS == cn {
		cq = ac
		cr = ba
		cs = cn
		goto p
	}
	aG = eR
	goto bM
bN:
	if aG != 0 {
		bb = aG
		goto n
	}
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	co = eU
	goto bO
bP:
	eW = aH & 49151
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(eW)
	cp = 0
	goto bQ
bR:
	ct = bb
	goto o
aX:
	if bd != 0 {
		goto bY
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	be = e9 - 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = be
	if be != 0 {
		goto bZ
	}
b0:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(fa+fb))) = uint8(bf)
	fc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(fc+fd+1))) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(a4)
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	ff = fe | 512
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ff)
	cv = bf
	goto aY
bY:
	m.StepsLeft = b
	return 7
bZ:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	base.MemoryCopy(m, cu, cu+2, be)
	goto b0
aZ:
	m.StepsLeft = b
	return C
}
func Fn2556(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bO, bP, bQ, bR, bS, y, bT, bU, bV, bW, bX, bY, bZ, b0, d int32
	var G, aZ, a0, a1, a2, D, z, b1, b2, b3, b4, b5, b6, b7, f, b8 int32
	var b9, L, aw, a3, ax, ca, X, c, Y, ay, cb, az, N, a4, cc, a5 int32
	var Z, aa, O, cd, a6, a7, a8, H, I, P, ce, a9, cf, cg, ch, ba int32
	var ci, cj, ck, cl, cm, Q, w, bb, cn, co, bc, aA, cp, cq, aB, E int32
	var e, cr, ab, cs, ct, cu, cv, bd, aC, cw, cx, cy, be, R, o, cz int32
	var cA, cB, ac, cC, cD, ad, aD, cE, aE, cF, bf, ae, af, s, cG, bg int32
	var cH, cI, cJ, bh, cK, cL, S, cM, cN, cO, cP, cQ, bi, aF, cR, cS int32
	var ag, T, bj, bk, ah, ai, aj, cT, bl, bm, u, cU, bn, bo, ak, al int32
	var v, cV, bp, cW, cX, p, cY, cZ, c0, bq, c1, br, c2, U, x, c3 int32
	var bs, c4, c5, c6, c7, c8, am, c9, da, an, db, dc, dd, aG, de, df int32
	var dg, dh, di, bt, bu, bv, dj, dk, ao, dl, dm, J, K, q, t, dn int32
	var bw, bx, ap, F, do, dp, V, dq, by, dr, ds, dt, bz, aH, du, dv int32
	var bA, dw, bB, aq, A, dx, bC, dy, ar, bD, aI, dz, dA, aJ, dB, W int32
	var dC, dD, dE, aK, dF, bE, aL, dG, aM, dH, dI, dJ, dK, dL, bF, dM int32
	var dN, r, as, dO, dP, dQ, dR, dS, dT, dU, bG, dV, dW, at, bH, dX int32
	var dY, bI, au, dZ, bJ, d0, aN, aO, aP, d1, bK, d2, d3, bL, d4, d5 int32
	var d6, d7, d8, d9, ea, eb, bM, ec, ed, ee, aQ, ef, aR, eg, aS, aT int32
	var aU, aV, aW, aX, eh, aY, ei, bN, ej, av, ek, g, h, i, j, k int32
	var l, n, el, em, en, eo, ep, eq, B, er, es, et int32
	var eu, ev int64
	_, _ = df, dh
	C = 0
	bO = m.G1
	if bO == 2 {
		goto j
	}
	d = l0
	G = l1
	aZ = C
	a0 = C
	a1 = C
	a2 = C
	D = C
	z = C
k:
	b1 = m.G1
	if b1 == 2 {
		goto l
	}
	f = C
m:
	b8 = m.G1
	if b8 == 0 {
		goto n
	}
	X = aZ
	c = a0
	Y = a1
	ay = a2
o:
	cb = m.G1
	if cb == 0 {
		goto p
	}
	Z = X
	aa = Y
	O = ay
q:
	cd = m.G1
	if cd == 0 {
		goto r
	}
	H = G
	I = Z
	P = aa
s:
	ce = m.G1
	a9 = 0
	if base.B2i32(ce == a9)|base.B2i32(f == a9) != 0 {
		goto t
	}
u:
	cg = m.G1
	if cg == 0 {
		goto v
	}
w:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	cj = m.G1
	if cj == 0 {
		goto z
	}
A:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
C:
	cm = m.G1
	if cm == 0 {
		av = I
		goto c
	}
	Q = H
	w = I
	bb = P
D:
	cn = m.G1
	if cn == 0 {
		goto E
	}
	aB = bb
	E = O
	e = D
F:
	cr = m.G1
	if cr == 0 {
		goto G
	}
	ab = aB
H:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
J:
	cu = m.G1
	if cu == 0 {
		goto K
	}
	bd = ab
L:
	aC = bd
M:
	cw = m.G1
	if cw == 0 {
		goto N
	}
	R = aC
	o = z
O:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
	ac = Q
Q:
	cC = m.G1
	if cC == 0 {
		goto R
	}
	ad = ac
	aD = R
S:
	cE = m.G1
	if cE == 0 {
		goto T
	}
	ae = ad
	af = aD
	s = E
U:
	cG = m.G1
	if ae != 0 {
		goto V
	}
	bg = 1
W:
	if bg != 0 {
		goto X
	}
Y:
	cJ = m.G1
	if cJ == 0 {
		goto Z
	}
	bj = ae
	bk = af
aa:
	ah = bj
	ai = bk
	aj = s
e:
	cT = m.G1
	if cT == 0 {
		goto ab
	}
	bl = ah
	bm = ai
	u = aj
ac:
	cU = m.G1
	if cU == 0 {
		goto ad
	}
	ak = bl
	al = w
	v = bm
ae:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
ag:
	cX = m.G1
	if cX == 0 {
		goto ah
	}
	U = ak
	x = al
ai:
	c3 = m.G1
	if U != 0 {
		goto aj
	}
	bs = 1
ak:
	if bs != 0 {
		goto al
	}
am:
	c7 = m.G1
	if c7 == 0 {
		goto an
	}
	am = U
ao:
	c9 = m.G1
	if c9 == 0 {
		goto ap
	}
	an = am
aq:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 8) != 0 {
		goto ar
	}
	aG = an
as:
	de = m.G1
	if de == 0 {
		goto at
	}
	bu = aG
au:
	bv = bu
av:
	dj = m.G1
	if dj == 0 {
		goto aw
	}
	ao = bv
ax:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(f == 9) != 0 {
		goto ay
	}
az:
	J = ao
	K = x
	q = v
	t = u
b:
	dn = m.G1
	if dn == 0 {
		goto aA
	}
	ap = J
	F = K
aB:
	do = m.G1
	if do == 0 {
		goto aC
	}
	V = ap
aD:
	dq = m.G1
	if V != 0 {
		goto aE
	}
	by = 1
aF:
	if by != 0 {
		goto aG
	}
	aH = V
aH:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(f == 11) != 0 {
		goto aI
	}
aJ:
	bA = aH
aK:
	dw = m.G1
	if dw == 0 {
		goto aL
	}
	aq = bA
	A = F
aM:
	dx = m.G1
	if dx == 0 {
		goto aN
	}
	aI = aq
aO:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 12) != 0 {
		goto aP
	}
aQ:
	aJ = aI
f:
	dB = m.G1
	if dB != 0 {
		goto aR
	}
	W = c + 48
aS:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 13) != 0 {
		goto aT
	}
aU:
	dE = m.G1
	if dE == 0 {
		goto aV
	}
	aL = A
aW:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 14) != 0 {
		goto aX
	}
	aR = aL
aY:
	eg = m.G1
	if eg == 0 {
		av = aR
		goto c
	}
	aS = W
	aT = aR
	aU = q
	aV = t
	aW = e
	aX = o
g:
	eh = m.G1
	if eh != 0 {
		goto aZ
	}
	aY = 1
a0:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(f == 15) != 0 {
		goto a1
	}
a2:
	av = aY
c:
	ek = m.G1
	if ek == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 32
	bS = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(y)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = bT
	G = b0
	aZ = bU
	a0 = bV
	a1 = bW
	a2 = bX
	D = bY
	z = bZ
	goto k
a:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = n
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(B))) = d
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = l
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 32
	m.StepsLeft = b
	return 0
l:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	f = b7
	goto m
n:
	b9 = m.G0
	L = b9 - 352
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+48)) = 0
	aw = G
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eu = Fn2506(m, aw, L+48)
	a = m.M
	b = m.StepsLeft
	a3 = aw + base.I32_wrap_i64(eu)
	ax = *(*int32)(unsafe.Add(a, uint32(L)+48))
	ca = base.B2i32(ax&-2 == 184)
	if ax&-2 == 184 {
		aw = a3
		goto a4
	}
	X = a3
	c = L
	Y = base.B2i32(ax != 17)
	ay = ca
	goto o
p:
	if Y != 0 {
		aS = G
		aT = X
		aU = Y
		aV = ay
		aW = D
		aX = z
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	az = X
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ev = Fn2506(m, az, c+48)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a4 = base.B2i32(N&-2 == 184)
	if N&-2 == 184 {
		az = az + base.I32_wrap_i64(ev)
		goto a5
	}
	cc = base.B2i32(N != 16)
	if N != 16 {
		aS = G
		aT = cc
		aU = N
		aV = a4
		aW = D
		aX = z
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+428))
	Z = a5
	aa = base.B2i32(a5 == 0)
	O = a4
	goto q
r:
	if aa == 0 {
		goto a6
	}
	a8 = aa
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25338190
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 167136
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25261882
	H = c + 16
	I = 21
	P = a8
	goto s
a6:
	a6 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	a7 = base.B2i32(a6 == 0)
	if a6 == 0 {
		Q = G
		w = Z
		bb = a7
		goto D
	}
	a8 = a7
	goto a7
t:
	m.StepsLeft = b - 1
	Fn2284(m, 21, 25303715, H)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		g = H
		h = I
		i = P
		j = O
		k = D
		l = z
		n = 0
		goto a
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 21
	goto w
x:
	m.StepsLeft = b - 1
	Fn2370(m, d, 21)
	a = m.M
	b = m.StepsLeft
	ba = 1
	ci = m.G1
	if ci == ba {
		g = H
		h = I
		i = P
		j = O
		k = D
		l = z
		n = ba
		goto a
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25338190
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 167138
	*(*int32)(unsafe.Add(a, uint32(c))) = 25261882
	goto A
B:
	m.StepsLeft = b - 1
	Fn2284(m, 21, 25303715, c)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		g = H
		h = I
		i = P
		j = O
		k = D
		l = z
		n = 2
		goto a
	}
	goto C
E:
	co = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bc = c + 48
	aA = 0
	base.MemoryFill(m, bc|4, aA, int32(128))
	base.MemoryFill(m, c+252, aA, int32(100))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	cp = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = cp
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = bc
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	aB = 1
	E = base.B2i32(cq == aA)
	e = co
	goto F
G:
	if E != 0 {
		aC = aB
		goto M
	}
	ab = c + 48
	goto H
I:
	m.StepsLeft = b - 1
	Fn2362(m, ab, 25167818, 0)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		g = Q
		h = w
		i = ab
		j = E
		k = e
		l = z
		n = 3
		goto a
	}
	goto J
K:
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+75)))
	bd = cv | 1
	goto L
N:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+201)))
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+201)) = uint8(cy)
	*(*uint16)(unsafe.Add(a, uint32(c)+75)) = uint16(aC)
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+290)) = uint8(be)
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(be)
	R = c + 48
	o = cx
	goto O
P:
	m.StepsLeft = b - 1
	cA = Fn2557(m, R, Q)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		g = Q
		h = w
		i = R
		j = E
		k = e
		l = o
		n = 4
		goto a
	}
	ac = cA
	goto Q
R:
	if ac != 0 {
		bl = ac
		bm = R
		u = E
		goto ac
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = cD
	aD = 0
	goto S
T:
	if ad != 0 {
		ah = ad
		ai = aD
		aj = E
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+316))
	cF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cF
	bf = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	ae = base.B2i32(bf == 0)
	af = bf
	s = aE
	goto U
V:
	bg = cG
	goto W
X:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 5) != 0 {
		goto a8
	}
a9:
	goto Y
a8:
	m.StepsLeft = b - 1
	Fn2539(m, d, af)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		g = ae
		h = w
		i = af
		j = s
		k = e
		l = o
		n = 5
		goto a
	}
	goto a9
Z:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(s)+34)))
	*(*uint16)(unsafe.Add(a, uint32(e)+34)) = uint16(bh)
	*(*uint16)(unsafe.Add(a, uint32(e)+36)) = uint16(bh)
	cK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cL = *(*int32)(unsafe.Add(a, uint32(s)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cK | cL&640
	S = 0
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = S
	*(*uint16)(unsafe.Add(a, uint32(s)+34)) = uint16(S)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+28)))
	if cM&128 == S {
		ag = S
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(w)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+52))
	if cQ == 0 {
		ag = S
		goto h
	}
	bi = s + 8
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(bi)))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+55)))
	if cR&3 != 2 {
		bi = aF + 20
		goto ba
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+50)))
	ag = base.B2i32(cS != 1)
h:
	T = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if T == 0 {
		ah = T
		ai = ag
		aj = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	bj = T
	bk = ag
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 1
	J = ah
	K = w
	q = ai
	t = aj
	goto b
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bn
	if bn != 0 {
		goto bb
	}
	bo = 0
bc:
	ak = bo
	al = c + 32
	v = 1
	goto ae
bb:
	bo = 25209015
	goto bc
af:
	bp = 1
	m.StepsLeft = b - 1
	Fn2377(m, d, bp, ak, al)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == bp {
		g = ak
		h = al
		i = v
		j = u
		k = e
		l = o
		n = 6
		goto a
	}
	goto ag
ah:
	p = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cY = base.B2i32(p == 0)
	if p == 0 {
		J = cY
		K = p
		q = v
		t = u
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(cZ) <= uint32(p) {
		goto bd
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(c0) <= uint32(p) {
		goto be
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(p) < uint32(c1)) {
		br = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(p))) = br
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = p
		J = br
		K = p
		q = v
		t = u
		goto b
	}
bd:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+552))
	U = base.B2i32(c2 == 0)
	x = p
	goto ai
be:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = p
	J = bq
	K = p
	q = v
	t = u
	goto b
aj:
	bs = c3
	goto ak
al:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 7) != 0 {
		goto bf
	}
bg:
	c6 = m.G1
	if c6 == 0 {
		J = U
		K = x
		q = v
		t = u
		goto b
	}
	goto am
bf:
	m.StepsLeft = b - 1
	Fn2290(m, d, x)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		g = U
		h = x
		i = v
		j = u
		k = e
		l = o
		n = 7
		goto a
	}
	goto bg
an:
	c8 = *(*int32)(unsafe.Add(a, _consts[14]))
	am = base.B2i32(c8 == 0)
	goto ao
ap:
	if am != 0 {
		bv = am
		goto av
	}
	da = *(*int32)(unsafe.Add(a, _consts[15]))
	an = da
	goto aq
ar:
	m.StepsLeft = b - 1
	dc = m.T0[an].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		g = an
		h = x
		i = v
		j = u
		k = e
		l = o
		n = 8
		goto a
	}
	aG = dc
	goto as
at:
	df = 28492568
	dg = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = dg - aG
	dh = 28492604
	di = *(*int32)(unsafe.Add(a, _consts[17]))
	bt = di - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = bt
	bu = bt
	goto au
aw:
	dk = *(*int32)(unsafe.Add(a, _consts[18]))
	ao = dk
	goto ax
ay:
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		g = ao
		h = x
		i = v
		j = u
		k = e
		l = o
		n = 9
		goto a
	}
	goto az
aA:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+290)) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ap = base.B2i32(bx == bw)
	F = bx
	goto aB
aC:
	if ap != 0 {
		bA = ap
		goto aK
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(F)+151)))
	V = base.B2i32(dp == 0)
	goto aD
aE:
	by = dq
	goto aF
aG:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(f == 10) != 0 {
		goto bh
	}
	bz = V
bi:
	aH = bz
	goto aH
bh:
	m.StepsLeft = b - 1
	ds = Fn2360(m, F)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		g = V
		h = F
		i = q
		j = t
		k = e
		l = o
		n = 10
		goto a
	}
	bz = ds
	goto bi
aI:
	m.StepsLeft = b - 1
	Fn2288(m, F)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		g = aH
		h = F
		i = q
		j = t
		k = e
		l = o
		n = 11
		goto a
	}
	goto aJ
aL:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+316))
	aq = base.B2i32(bB == 0)
	A = bB
	goto aM
aN:
	if aq != 0 {
		aJ = aq
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if bC == 0 {
		goto bj
	}
	bD = bC
bk:
	aI = bD
	goto aO
bj:
	dy = *(*int32)(unsafe.Add(a, uint32(A)+24))
	ar = dy - 1
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = ar
	if ar != 0 {
		aJ = ar
		goto f
	}
	bD = ar
	goto bk
aP:
	m.StepsLeft = b - 1
	Fn2287(m, d, A)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		g = aI
		h = A
		i = q
		j = t
		k = e
		l = o
		n = 12
		goto a
	}
	goto aQ
aR:
	W = aJ
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn2383(m, W)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		g = W
		h = A
		i = q
		j = t
		k = e
		l = o
		n = 13
		goto a
	}
	goto aU
aV:
	*(*uint8)(unsafe.Add(a, uint32(d)+201)) = uint8(o)
	if q == 0 {
		goto bl
	}
	bE = A
bm:
	aL = bE
	goto aW
bl:
	aK = 0
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	if dF == aK {
		av = aK
		goto c
	}
	bE = aK
	goto bm
aX:
	aM = 0
	dH = m.G1
	if dH == 2 {
		goto bn
	}
	r = d
	as = q
bo:
	dO = m.G1
	if dO == 2 {
		goto bp
	}
	bG = aM
bq:
	dV = m.G1
	if dV == 0 {
		goto br
	}
	at = aM
	bH = aM
bs:
	dX = m.G1
	if dX == 0 {
		goto bt
	}
	aP = as
bu:
	d1 = m.G1
	bK = 0
	if base.B2i32(d1 == bK)|base.B2i32(bG == bK) != 0 {
		goto bv
	}
bw:
	d3 = m.G1
	if d3 == 0 {
		goto bx
	}
	bL = aP
by:
	d4 = m.G1
	if d4 == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ef = m.G1
	if ef == 1 {
		g = W
		h = aL
		i = q
		j = t
		k = e
		l = o
		n = 14
		goto a
	}
	aR = aQ
	goto aY
bn:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 8
	dL = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(bF)))
	dN = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	r = dM
	as = dN
	goto bo
bA:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = r
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aP
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 8
	aQ = 0
	goto d
bp:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bG = dU
	goto bq
br:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	at = dW
	bH = base.B2i32(as == 3082)
	goto bs
bt:
	if bH|at&255 == 0 {
		bL = as
		goto by
	}
	dY = base.B2i32(at&255 == 0)
	if at&255 == 0 {
		aO = dY
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(r)+220))
	if bI != 0 {
		aO = bI
		goto i
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(r)+320)) = au
	*(*uint8)(unsafe.Add(a, uint32(r)+83)) = uint8(au)
	dZ = *(*int32)(unsafe.Add(a, uint32(r)+328))
	bJ = dZ - 1
	*(*int32)(unsafe.Add(a, uint32(r)+328)) = bJ
	if bJ == au {
		goto bB
	}
	aN = au
bC:
	*(*uint16)(unsafe.Add(a, uint32(r)+332)) = uint16(aN)
	aO = aN
i:
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = 7
	aP = aO
	goto bu
bB:
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+334)))
	aN = d0
	goto bC
bv:
	m.StepsLeft = b - 1
	Fn2370(m, r, 7)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		goto bA
	}
	goto bw
bx:
	aQ = 7
	goto d
bz:
	d5 = *(*int32)(unsafe.Add(a, uint32(r)+72))
	aQ = bL & d5
	goto d
aZ:
	aY = aT
	goto a0
a1:
	bN = 1
	m.StepsLeft = b - 1
	Fn2377(m, d, bN, 25213473, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == bN {
		g = aS
		h = aY
		i = aU
		j = aV
		k = aW
		l = aX
		n = 15
		goto a
	}
	goto a2
a3:
	m.G0 = c + 352
	m.StepsLeft = b
	return av
}
func Fn2695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c4, c5, c6, c7, c8, f, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, c, k, l, e, L, bk, bL, bM, bN, bO, aL, bP, dl int32
	var dm, dn, do, dp, dq, dr, n, ds, dt, bl, du, bQ, bR, dv, dw, o int32
	var aM, aN, h, D, dx, bS, dy, dz, aO, dA, dB, dC, dD, dE, aP, aQ int32
	var ab, dF, dG, bT, dH, aR, dI, bU, bV, as, dJ, ac, dK, bm, dL, ad int32
	var E, bn, bW, bX, bY, dM, bZ, b0, bo, dN, b1, b2, b3, bp, bq, b4 int32
	var dO, ae, af, aS, aT, Q, d, dP, ag, dQ, dR, dS, at, dT, br, b5 int32
	var bs, aU, b6, b7, b8, aV, b9, ca, dU, cb, cc, cd, bt, ce, aW, cf int32
	var aX, cg, dV, ch, dW, dX, dY, ci, cj, au, bu, bv, ck, cl, dZ, cm int32
	var cn, co, cp, cq, bw, av, aw, F, G, d0, d1, ax, cr, d2, d3, d4 int32
	var aY, d5, cs, bx, d6, aZ, d7, by, d8, ah, a0, d9, ct, ea, eb, ec int32
	var ay, ed, cu, cv, ee, bz, a1, az, ef, eg, bA, a2, eh, ei, cw, bB int32
	var cx, cy, aA, i, H, ej, cz, cA, R, a3, S, ek, aB, cB, el, em int32
	var a4, T, ai, en, eo, ep, aC, eq, er, a5, cC, aD, a6, es, bC, et int32
	var eu, ev, ew, ex, aE, ey, ez, eA, eB, eC, cD, aF, bD, cE, cF, eD int32
	var eE, eF, eG, eH, eI, eJ, cG, U, cH, cI, eK, cJ, a7, aj, eL, eM int32
	var cK, cL, bE, eN, cM, cN, eO, eP, ak, eQ, cO, cP, a8, a9, eR, cQ int32
	var eS, eT, eU, eV, eW, eX, aG, eY, eZ, e0, e1, e2, al, am, N, V int32
	var ba, e3, bF, e4, e5, e6, bb, bc, bG, e7, cR, e8, e9, bd, fa, fb int32
	var fc, p, be, cS, fd, W, bH, fe, ff, fg, fh, cT, cU, cV, aH, aI int32
	var an, ao, O, X, fi, cW, cX, fj, fk, bf, bg, aJ, fl, fm, fn, fo int32
	var bI, fp, fq, j, fr, q, r, s, t, u, v, w, x, y, z, A int32
	var fs, ft, fu, fv, fw, fx, g, fy, fz, fA int32
	var cY, fB, fC, cZ, bh, fD, bi, fE, bj, c0, fF, c1, bJ, I, aK, J int64
	var c2, fG, c3, P, bK, Y, ap, Z, aa, aq, ar, fH, fI, B, C int64
	K = 0
	cY = 0
	c4 = m.G1
	if c4 == 2 {
		goto o
	}
	c = l0
	k = l1
	l = l2
	e = l3
	L = l4
	bk = K
	bL = K
	bM = K
	bN = K
	bO = K
	aL = K
	cZ = cY
	bP = K
	bh = cY
p:
	dl = m.G1
	if dl == 2 {
		goto q
	}
	n = K
r:
	ds = m.G1
	if ds == 0 {
		goto s
	}
	o = bL
	aM = bM
	aN = bN
	h = bO
	bi = cZ
	D = bP
t:
	dx = m.G1
	bS = 0
	if base.B2i32(dx == bS)|base.B2i32(n == bS) != 0 {
		goto u
	}
	aO = bk
v:
	dA = m.G1
	if dA == 0 {
		goto w
	}
	aP = aO
	aQ = aM
	ab = aN
	bj = bi
x:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
	aR = aP
z:
	dI = m.G1
	if dI == 0 {
		goto A
	}
	aS = aR
	aT = aQ
	Q = ab
	d = aL
	bJ = bj
	I = bh
B:
	dP = m.G1
	if dP == 0 {
		goto C
	}
	ag = aT
	aK = bJ
D:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(n == 2) != 0 {
		goto E
	}
	at = aS
F:
	dT = m.G1
	if dT == 0 {
		goto G
	}
	cm = L
	cn = at
	co = o
	cp = ag
	cq = Q
H:
	bw = cm
	av = cn
	aw = co
	F = cp
	G = cq
	J = aK
i:
	d0 = m.G1
	d1 = m.G1
	if d1 != 0 {
		goto I
	}
	ax = base.B2i32(l == 0)
J:
	if ax != 0 {
		goto K
	}
	cr = 1
L:
	if cr != 0 {
		goto M
	}
	bx = av
N:
	d6 = m.G1
	if d6 == 0 {
		goto O
	}
	ah = l
	a0 = aw
P:
	d9 = m.G1
	if ah != 0 {
		goto Q
	}
	ct = 1
R:
	if ct != 0 {
		goto S
	}
	cv = a0
T:
	ee = m.G1
	if ee == 0 {
		goto U
	}
	a1 = ah
	az = cv
V:
	ef = m.G1
	if ef == 0 {
		goto W
	}
	bA = a1
	a2 = az
j:
	eh = m.G1
	if eh != 0 {
		goto X
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	cw = 0
	bB = base.B2i32(ei == cw)
	if bB == cw {
		aA = bB
		i = a2
		P = J
		H = 1
		goto d
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	fG = *(*int64)(unsafe.Add(a, uint32(k)))
	cx = bB
	c3 = c2
	cy = base.B2i32(fG <= c2)
Y:
	aA = cx
	i = a2
	P = c3
	H = cy
d:
	ej = m.G1
	if ej == 0 {
		goto Z
	}
	R = aA
	a3 = ax
	S = bx
aa:
	ek = m.G1
	if ek == 0 {
		goto ab
	}
	a4 = H
	T = e
	ai = a3
	Y = P
	ap = I
ac:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(n == 5) != 0 {
		goto ad
	}
	aC = S
ae:
	eq = m.G1
	if eq == 0 {
		goto af
	}
	aD = a4
	a6 = R
ag:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(n == 6) != 0 {
		goto ah
	}
ai:
	e2 = m.G1
	if e2 == 0 {
		aH = aD
		aI = a6
		an = T
		ao = ai
		O = aC
		X = i
		aq = Y
		ar = ap
		goto e
	}
	al = aD
	am = a6
	N = T
	V = ai
	ba = aC
	Z = Y
	aa = ap
g:
	e3 = m.G1
	if e3 == 0 {
		goto aj
	}
	bb = al
	bc = am
	bG = ba
ak:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(n == 7) != 0 {
		goto al
	}
	bd = bG
am:
	fa = m.G1
	if fa == 0 {
		goto an
	}
	cT = bb
	cU = bd
	cV = i
ao:
	aH = cT
	aI = bc
	an = N
	ao = V
	O = cU
	X = cV
	aq = Z
	ar = aa
e:
	fi = m.G1
	if fi == 0 {
		goto ap
	}
	bf = aH
	bg = aI
	aJ = X
aq:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(n == 8) != 0 {
		goto ar
	}
as:
	fn = m.G1
	if fn == 0 {
		goto at
	}
	bI = c
au:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(n == 9) != 0 {
		goto av
	}
aw:
	j = O
a:
	fr = m.G1
	if fr == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + -64
	c8 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	da = *(*int32)(unsafe.Add(a, uint32(f)+8))
	db = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	de = *(*int32)(unsafe.Add(a, uint32(f)+24))
	df = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dg = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dh = *(*int32)(unsafe.Add(a, uint32(f)+36))
	di = *(*int32)(unsafe.Add(a, uint32(f)+40))
	fB = *(*int64)(unsafe.Add(a, uint32(f)+44))
	dj = *(*int32)(unsafe.Add(a, uint32(f)+52))
	fC = *(*int64)(unsafe.Add(a, uint32(f)+56))
	dk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = c9
	k = dk
	l = da
	e = db
	L = dc
	bk = dd
	bL = de
	bM = df
	bN = dg
	bO = dh
	aL = di
	cZ = fB
	bP = dj
	bh = fC
	goto p
b:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = A
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(g)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = D
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = C
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - -64
	m.StepsLeft = b
	return 0
q:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	n = dr
	goto r
s:
	dt = m.G0
	bl = dt - 16
	m.G0 = bl
	du = *(*int32)(unsafe.Add(a, uint32(c)+224))
	fD = *(*int64)(unsafe.Add(a, uint32(k)))
	if e != 0 {
		goto ay
	}
	bQ = 72
az:
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+c)))
	dv = *(*int32)(unsafe.Add(a, uint32(bR)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	o = bR
	aM = dw
	aN = bl + 12
	h = bl
	bi = fD
	D = du
	goto t
ay:
	bQ = 68
	goto az
u:
	m.StepsLeft = b - 1
	dy = m.T0[aM].(func(*base.Module, int32, int32, int32, int64) int32)(m, o, aN, 4, bi)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		q = c
		r = k
		s = l
		t = e
		u = L
		v = bk
		w = o
		x = aM
		y = aN
		z = aL
		B = bi
		C = bh
		A = 0
		goto b
	}
	aO = dy
	goto v
w:
	if aO != 0 {
		j = aO
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fE = *(*int64)(unsafe.Add(a, uint32(k)))
	dC = *(*int32)(unsafe.Add(a, uint32(o)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+168))
	aP = dE
	aQ = dD
	ab = dB
	bj = fE + 4
	goto x
y:
	m.StepsLeft = b - 1
	dG = m.T0[aQ].(func(*base.Module, int32, int32, int32, int64) int32)(m, o, D, aP, bj)
	a = m.M
	b = m.StepsLeft
	bT = 1
	dH = m.G1
	if dH == bT {
		q = c
		r = k
		s = l
		t = e
		u = L
		v = aP
		w = o
		x = aQ
		y = ab
		z = aL
		B = bj
		C = bh
		A = bT
		goto b
	}
	aR = dG
	goto z
A:
	if aR != 0 {
		j = aR
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(k)))
	fF = *(*int64)(unsafe.Add(a, uint32(c)+168))
	c1 = c0 + (fF + base.I64_extend_i32_u(e<<2+4))
	*(*int64)(unsafe.Add(a, uint32(k))) = c1
	bU = 101
	bV = 16711935
	as = base.I32_rotr(ab, int32(24))&bV | base.I32_rotr(ab&bV, int32(8))
	if as == 0 {
		j = bU
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if as == dJ {
		j = bU
		goto a
	}
	ac = 0
	dK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(dK) < uint32(as) {
		j = ac
		goto a
	}
	if l == 0 {
		ae = ac
		af = ab
		goto c
	}
	bm = as - 1
	dL = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(dL) <= uint32(bm) {
		ae = ac
		af = bm
		goto c
	}
	ad = l
	E = bm
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if bn == 0 {
		goto aB
	}
	bW = base.I32_div_u_s(E, bn)
	bX = E - bW*bn
	bY = *(*int32)(unsafe.Add(a, uint32(bW<<2+ad)+12))
	if bY != 0 {
		ad = bY
		E = bX
		goto aA
	}
	ae = ac
	af = bX
c:
	aS = ae
	aT = base.B2i32(e == 0)
	Q = af
	d = as
	bJ = c0
	I = c1
	goto B
aB:
	dM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 4001 <= uint32(dM) {
		goto aC
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>3)+ad)+12)))
	if int32(uint32(dO)>>(uint(E&7)%32))&1 != 0 {
		j = ac
		goto a
	}
	ae = ac
	af = E
	goto c
aC:
	bZ = ad + 12
	b0 = base.I32_rem_u_s(E, int32(125))
	bo = *(*int32)(unsafe.Add(a, uint32(bZ+b0<<2)))
	dN = base.B2i32(bo == 0)
	if bo == 0 {
		ae = dN
		af = E
		goto c
	}
	b1 = 0
	b2 = bo
	b3 = b0
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E+1 == b2 {
		j = b1
		goto a
	}
	bp = b3 + 1
	if bp == 125 {
		goto aE
	}
	bq = bp
aF:
	b4 = *(*int32)(unsafe.Add(a, uint32(bZ+bq<<2)))
	if b4 != 0 {
		b2 = b4
		b3 = bq
		goto aD
	}
	ae = b1
	af = bp
	goto c
aE:
	bq = 0
	goto aF
C:
	if aT != 0 {
		bw = L
		av = aS
		aw = o
		F = aT
		G = Q
		J = bJ
		goto i
	}
	ag = h + 4
	aK = I - 4
	goto D
E:
	m.StepsLeft = b - 1
	dR = Fn2697(m, o, aK, ag)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		q = c
		r = k
		s = l
		t = e
		u = L
		v = aS
		w = o
		x = ag
		y = Q
		z = d
		B = aK
		C = I
		A = 2
		goto b
	}
	at = dR
	goto F
G:
	if at != 0 {
		j = at
		goto a
	}
	if L != 0 {
		bw = L
		av = at
		aw = o
		F = ag
		G = Q
		J = aK
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	bs = b5 - 200
	if bs <= 0 {
		au = br
		bu = ag
		bv = Q
		goto k
	}
	aU = b5 - 201
	b6 = base.I32_div_u_s(aU, int32(200))
	b7 = 3
	if b6&b7 != b7 {
		goto aG
	}
	cd = bs
	bt = br
	ce = Q
aH:
	if uint32(aU) < 600 {
		au = bt
		bu = aU
		bv = ce
		goto k
	}
	aW = cd - 600
	cf = bt
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = aW + D
	cg = 600
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aX+cg))))
	ch = cf + dV
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(aX+200))))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+400))))
	ci = dW + (dX + (ch + dY))
	cj = 800
	if cj < aW+cg {
		aW = aW - cj
		cf = ci
		goto aI
	}
	au = ci
	bu = aU
	bv = ch
k:
	ck = 101
	cl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dZ = base.B2i32(au != cl)
	if au != cl {
		j = ck
		goto a
	}
	cm = dZ
	cn = ck
	co = au
	cp = bu
	cq = bv
	goto H
aG:
	b8 = (b6 + 1) & 3
	aV = bs
	b9 = br
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = aV - 200
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aV+D))))
	cb = b9 + dU
	cc = b8 - 1
	if cc != 0 {
		b8 = cc
		aV = ca
		b9 = cb
		goto aJ
	}
	cd = ca
	bt = cb
	ce = aV
	goto aH
I:
	ax = bw
	goto J
K:
	cr = d0
	goto L
M:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(n == 3) != 0 {
		goto aK
	}
	aY = av
aL:
	d5 = m.G1
	if aY != 0 {
		goto aM
	}
	cs = 1
aN:
	if cs == 0 {
		j = aY
		goto a
	}
	bx = aY
	goto N
aK:
	m.StepsLeft = b - 1
	d3 = Fn2625(m, l, d)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		q = c
		r = k
		s = l
		t = e
		u = ax
		v = av
		w = aw
		x = F
		y = G
		z = d
		B = J
		C = I
		A = 3
		goto b
	}
	aY = d3
	goto aL
aM:
	cs = d5
	goto aN
O:
	if d != 1 {
		by = aw
		goto l
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+20)))
	d7 = int32(*(*int16)(unsafe.Add(a, uint32(c)+150)))
	if aZ == d7 {
		by = aZ
		goto l
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+150)) = uint16(aZ)
	by = aZ
l:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+232))
	ah = d8
	a0 = by
	goto P
Q:
	ct = d9
	goto R
S:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(n == 4) != 0 {
		goto aO
	}
	ay = a0
aP:
	ed = m.G1
	if ed == 0 {
		goto aQ
	}
	cv = ay
	goto T
aO:
	m.StepsLeft = b - 1
	eb = Fn2698(m, c, d)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		q = c
		r = k
		s = ah
		t = e
		u = ax
		v = bx
		w = a0
		x = F
		y = G
		z = d
		B = J
		C = I
		A = 4
		goto b
	}
	ay = eb
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ay
	cu = base.B2i32(e == 0)
	if e == 0 {
		a1 = cu
		az = ay
		goto V
	}
	bA = cu
	a2 = ay
	goto j
U:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bz
	if e != 0 {
		bA = ah
		a2 = bz
		goto j
	}
	aA = ah
	i = bz
	P = J
	H = 1
	goto d
W:
	if az != 0 {
		eg = int32(*(*uint8)(unsafe.Add(a, uint32(az)+28)))
		aA = a1
		i = az
		P = J
		H = base.B2i32(eg&8 == 0)
		goto d
	}
	aA = a1
	i = 0
	P = J
	H = 1
	goto d
X:
	cx = bA
	c3 = J
	cy = k
	goto Y
Z:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	R = cA
	a3 = base.B2i32(cA == 0)
	S = cz
	goto aa
ab:
	if a3 != 0 {
		al = H
		am = R
		N = e
		V = a3
		ba = S
		Z = P
		aa = I
		goto g
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32(aB) <= 3 {
		goto aR
	}
	el = base.B2i32(H == 0)
	if H == 0 {
		al = el
		am = R
		N = e
		V = aB
		ba = S
		Z = P
		aa = I
		goto g
	}
aS:
	bK = *(*int64)(unsafe.Add(a, uint32(c)+168))
	em = *(*int32)(unsafe.Add(a, uint32(R)+12))
	a4 = em
	T = base.I32_wrap_i64(bK)
	ai = aB
	Y = bK * base.I64_extend_i32_u(d-1)
	ap = bK
	goto ac
aR:
	cB = base.B2i32(aB == 0) & H
	if cB != 0 {
		goto aS
	}
	al = cB
	am = R
	N = e
	V = aB
	ba = S
	Z = P
	aa = I
	goto g
ad:
	m.StepsLeft = b - 1
	eo = m.T0[a4].(func(*base.Module, int32, int32, int32, int64) int32)(m, S, D, T, Y)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		q = c
		r = a4
		s = R
		t = T
		u = ai
		v = S
		w = i
		x = F
		y = G
		z = d
		B = Y
		C = ap
		A = 5
		goto b
	}
	aC = eo
	goto ae
af:
	er = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(er) < uint32(d) {
		goto aT
	}
aU:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cC = base.B2i32(a5 == 0)
	if a5 == 0 {
		aH = a5
		aI = cC
		an = T
		ao = ai
		O = aC
		X = i
		aq = Y
		ar = ap
		goto e
	}
	aD = a5
	a6 = cC
	goto ag
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	goto aU
ah:
	bC = 0
	et = m.G1
	if et == 2 {
		goto aV
	}
	cD = aD
	aF = d
	bD = D
	cE = bC
	cF = bC
aW:
	eD = m.G1
	if eD == 2 {
		goto aX
	}
	cG = bC
aY:
	U = cD
	cH = cE
	cI = cF
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = m.G1
	if eK == 0 {
		goto a0
	}
	a7 = cH
	aj = cI
a1:
	eL = m.G1
	if eL == 0 {
		goto a2
	}
	bE = a7
a3:
	eN = m.G1
	cM = 0
	if base.B2i32(eN == cM)|base.B2i32(cG == cM) != 0 {
		goto a4
	}
	ak = bE
a5:
	eQ = m.G1
	if eQ == 0 {
		goto a6
	}
	cP = aj
a7:
	a8 = ak
	a9 = cP
h:
	eR = m.G1
	if eR == 0 {
		goto a8
	}
m:
	e1 = m.G1
	if e1 == 1 {
		q = c
		r = aD
		s = a6
		t = T
		u = ai
		v = aC
		w = i
		x = F
		y = G
		z = d
		B = Y
		C = ap
		A = 6
		goto b
	}
	goto ai
aV:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 20
	ex = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(aE)))
	ez = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cD = ey
	aF = eC
	bD = ez
	cE = eA
	cF = eB
	goto aW
a9:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = 0
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = U
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = aj
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 20
	goto m
aX:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	cG = eJ
	goto aY
a0:
	cJ = *(*int32)(unsafe.Add(a, uint32(U)+32))
	a7 = cJ
	aj = base.B2i32(cJ == 0)
	goto a1
a2:
	if aj == 0 {
		goto ba
	}
bb:
	cK = *(*int32)(unsafe.Add(a, uint32(U)+20))
	cL = base.B2i32(uint32(cK) <= uint32(aF))
	if uint32(cK) <= uint32(aF) {
		a8 = cL
		a9 = aj
		goto h
	}
	bE = cL
	goto a3
ba:
	eM = base.B2i32(1 < uint32(a7&255-5))
	if 1 < uint32(a7&255-5) {
		a8 = eM
		a9 = aj
		goto h
	}
	goto bb
a4:
	cN = 1
	m.StepsLeft = b - 1
	eO = Fn2388(m, U, aF, bD, cN)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == cN {
		goto a9
	}
	ak = eO
	goto a5
a6:
	cO = base.B2i32(ak == 0)
	if ak == 0 {
		a8 = ak
		a9 = cO
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = ak
	cP = cO
	goto a7
a8:
	cQ = *(*int32)(unsafe.Add(a, uint32(U)+48))
	if cQ != 0 {
		U = cQ
		cH = a8
		cI = a9
		goto aZ
	}
	goto m
aj:
	bF = 0
	if N != 0 {
		aH = al
		aI = am
		an = N
		ao = V
		O = bF
		X = i
		aq = Z
		ar = aa
		goto e
	}
	if i != 0 {
		aH = al
		aI = am
		an = N
		ao = V
		O = bF
		X = i
		aq = Z
		ar = aa
		goto e
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	e5 = e4 | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(e5)
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+220))
	bb = e6
	bc = h + 8
	bG = bF
	goto ak
al:
	cR = 1
	m.StepsLeft = b - 1
	e8 = m.T0[bb].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, d, bc, cR)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == cR {
		q = c
		r = bb
		s = bc
		t = N
		u = V
		v = bG
		w = i
		x = F
		y = G
		z = d
		B = Z
		C = aa
		A = 7
		goto b
	}
	bd = e8
	goto am
an:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	fc = fb & 253
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(fc)
	if bd != 0 {
		j = bd
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(p)+28)))
	if be&17 == 0 {
		goto f
	}
	cS = be & 65519
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(cS)
	if be&1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = 0
	fd = cS ^ 3
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(fd)
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = bH
	if bH != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = p
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(W)+40)))
	if fe == 0 {
		goto n
	}
	ff = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+41)) = uint8(ff)
n:
	*(*int32)(unsafe.Add(a, uint32(W))) = p
	if be&8 != 0 {
		goto f
	}
	fg = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if fg != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = p
f:
	fh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cT = p
	cU = 0
	cV = fh
	goto ao
bc:
	*(*int32)(unsafe.Add(a, uint32(bH)+44)) = p
	goto n
ap:
	if X == 0 {
		j = O
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if cX != 0 {
		goto bd
	}
be:
	fj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(c)+216))
	bf = fk
	bg = fj
	aJ = cW
	goto aq
bd:
	base.MemoryCopy(m, cW, D, cX)
	goto be
ar:
	m.StepsLeft = b - 1
	m.T0[bf].(func(*base.Module, int32))(m, bg)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		q = c
		r = bf
		s = bg
		t = an
		u = ao
		v = O
		w = aJ
		x = F
		y = G
		z = d
		B = aq
		C = ar
		A = 8
		goto b
	}
	goto as
at:
	if d == 1 {
		goto bf
	}
bg:
	fo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bI = fo
	goto au
bf:
	fH = *(*int64)(unsafe.Add(a, uint32(aJ)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(aJ)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = fI
	goto bg
av:
	m.StepsLeft = b - 1
	Fn2355(m, bI)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		q = bI
		r = bf
		s = bg
		t = an
		u = ao
		v = O
		w = aJ
		x = F
		y = G
		z = d
		B = aq
		C = ar
		A = 9
		goto b
	}
	goto aw
ax:
	m.G0 = h + 16
	m.StepsLeft = b
	return j
}
func Fn3296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cb, cc, cd, ce, cf, i, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, d, f, ac, g, S, ad, bg, bh, C, aO, bi int32
	var aP, aQ, D, cu, cv, cw, cx, cy, cz, cA, l, cB, cC, bj, cD, cE int32
	var ae, e, j, cF, bk, cG, bl, bm, aR, cH, bn, cI, cJ, af, cK, cL int32
	var bo, bp, c, cM, cN, bq, br, bs, ag, ah, ai, h, cO, cP, aj, z int32
	var cQ, aS, cR, cS, cT, bt, bu, aT, aU, cU, aV, cV, aW, ak, cW, al int32
	var cX, bv, T, aX, cY, cZ, c0, bw, bx, c1, by, c2, am, an, c3, ao int32
	var c4, c5, c6, aY, c7, ap, bz, c8, aZ, bA, N, bB, aq, a0, c9, ar int32
	var da, db, dc, dd, bC, bD, as, at, A, n, de, df, bE, au, av, dg int32
	var dh, U, aw, di, a1, dj, dk, dl, bF, bG, a2, a3, dm, bH, dn, a4 int32
	var F, do, V, dp, dq, W, dr, ds, dt, X, du, dv, bI, dw, O, bJ int32
	var bK, dx, dy, dz, a5, dA, a6, dB, dC, P, bL, bM, ax, G, H, dD int32
	var dE, bN, ay, az, dF, dG, aA, Y, dH, dI, dJ, dK, bO, bP, a7, dL int32
	var bQ, dM, a8, dN, I, dO, bR, aB, dP, dQ, dR, Q, dS, bS, dT, aC int32
	var Z, dU, bT, dV, dW, dX, a9, dY, aD, dZ, bU, R, bV, bW, bX, aE int32
	var aa, aF, aG, d0, d1, bY, d2, aH, bZ, b0, d3, ba, d4, d5, d6, d7 int32
	var d8, J, d9, ea, eb, ec, ed, ee, ef, E, aI, aJ, aK, aL, bb, b1 int32
	var eg, eh, ei, ej, ek, el, em, b2, en, eo, b3, ep, aM, b4, b5, eq int32
	var b6, er, es, bc, et, aN, eu, ev, K, bd, be, ew, ex, ey, ez, b7 int32
	var eA, eB, eC, eD, eE, eF, eG, L, eH, eI, eJ, b8, eK, b9, eL, bf int32
	var eM, eN, ab, eO, ca, eP, eQ, o, p, q, r, s, t, u, v, w int32
	var x, y, eR, eS, eT, eU, eV, eW, k, eX, eY, eZ int32
	B = 0
	cb = m.G1
	if cb == 2 {
		goto k
	}
	d = l0
	f = l1
	ac = l2
	g = l3
	S = l4
	ad = B
	bg = B
	bh = B
	C = B
	aO = B
	bi = B
	aP = B
	aQ = B
	D = B
l:
	cu = m.G1
	if cu == 2 {
		goto m
	}
	l = B
n:
	cB = m.G1
	if cB == 0 {
		goto o
	}
	ae = bg
	e = bh
	j = bi
p:
	cF = m.G1
	if cF == 0 {
		goto q
	}
	aR = ae
r:
	cH = m.G1
	bn = 0
	if base.B2i32(cH == bn)|base.B2i32(l == bn) != 0 {
		goto s
	}
	af = aR
t:
	cK = m.G1
	if cK == 0 {
		goto u
	}
	bo = ad
v:
	bp = bo
	c = af
w:
	cM = m.G1
	if cM == 0 {
		goto x
	}
	ag = bp
	ah = aO
	ai = aP
	h = aQ
y:
	cO = m.G1
	if cO == 0 {
		goto z
	}
	aj = ag
	z = ai
A:
	cQ = m.G1
	if cQ == 0 {
		goto B
	}
	aT = aj
	aU = ah
C:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
E:
	aW = aT
	ak = aU
f:
	cW = m.G1
	if cW != 0 {
		goto F
	}
	al = base.B2i32(g == 0)
G:
	cX = m.G1
	if cX == 0 {
		goto H
	}
	T = al
	aX = ak
I:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(l == 2) != 0 {
		goto J
	}
K:
	c0 = m.G1
	if c0 == 0 {
		goto L
	}
	bw = T
	bx = aX
M:
	c1 = m.G1
	if c1 == 0 {
		goto N
	}
	am = bw
	an = bx
O:
	c3 = m.G1
	if c3 == 0 {
		goto P
	}
	ao = an
Q:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(l == 3) != 0 {
		goto R
	}
	aY = am
S:
	c7 = m.G1
	if c7 == 0 {
		as = aY
		at = C
		A = ao
		n = z
		goto b
	}
	ap = aY
	bz = ao
T:
	c8 = m.G1
	if c8 == 0 {
		goto U
	}
	bB = ap
	aq = bz
	a0 = z
V:
	c9 = m.G1
	if c9 == 0 {
		goto W
	}
	ar = bB
X:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(l == 4) != 0 {
		goto Y
	}
Z:
	dc = m.G1
	if dc == 0 {
		goto aa
	}
	bC = aq
	bD = a0
ab:
	as = ar
	at = C
	A = bC
	n = bD
b:
	de = m.G1
	if de == 0 {
		goto ac
	}
	au = as
	av = at
ad:
	dg = m.G1
	if dg == 0 {
		goto ae
	}
	U = au
	aw = av
af:
	di = m.G1
	if di == 0 {
		goto ag
	}
	a2 = aw
	a3 = D
ah:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(l == 5) != 0 {
		goto ai
	}
aj:
	a4 = a2
	F = a3
g:
	do = m.G1
	if do != 0 {
		goto ak
	}
	V = base.B2i32(g == 0)
al:
	dp = m.G1
	if dp == 0 {
		goto am
	}
	W = U
an:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(l == 6) != 0 {
		goto ao
	}
ap:
	dt = m.G1
	if dt == 0 {
		ax = W
		G = V
		H = F
		goto c
	}
	X = W
aq:
	du = m.G1
	dv = m.G1
	if dv != 0 {
		goto ar
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+112))
	O = bI
	bJ = base.B2i32(bI < dw)
as:
	if bJ != 0 {
		goto at
	}
	bK = 1
au:
	if bK != 0 {
		goto av
	}
	a6 = X
aw:
	dB = m.G1
	if dB == 0 {
		goto ax
	}
	bM = O
ay:
	ax = a6
	G = bM
	H = F
c:
	dD = m.G1
	if dD == 0 {
		goto az
	}
	ay = ax
	az = j
aA:
	dF = m.G1
	if dF == 0 {
		goto aB
	}
	aA = ay
	Y = az
aC:
	dH = m.G1
	if dH == 0 {
		goto aD
	}
	a7 = aA
aE:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(l == 8) != 0 {
		goto aF
	}
aG:
	a8 = a7
h:
	dN = m.G1
	if dN != 0 {
		goto aH
	}
	I = base.B2i32(g == 0)
aI:
	dO = m.G1
	if dO == 0 {
		goto aJ
	}
	aB = Y
aK:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(l == 9) != 0 {
		goto aL
	}
aM:
	dR = m.G1
	if dR == 0 {
		aE = d
		aa = g
		aF = I
		aG = aB
		goto d
	}
	Q = aB
aN:
	dS = m.G1
	if dS == 0 {
		goto aO
	}
	aC = d
	Z = g
aP:
	dU = m.G1
	if Z != 0 {
		goto aQ
	}
	bT = 1
aR:
	if bT != 0 {
		goto aS
	}
	aD = aC
aT:
	dZ = m.G1
	if dZ == 0 {
		goto aU
	}
	bW = aD
	bX = Z
aV:
	aE = bW
	aa = bX
	aF = I
	aG = Q
d:
	d0 = m.G1
	d1 = m.G1
	if d1 != 0 {
		goto aW
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+108))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aH = bY
	bZ = base.B2i32(bY < d2)
aX:
	if bZ != 0 {
		goto aY
	}
	b0 = 1
aZ:
	if b0 != 0 {
		goto a0
	}
	bf = aH
a1:
	eM = m.G1
	if eM == 0 {
		goto a2
	}
i:
	eO = m.G1
	if eO == 0 {
		goto a3
	}
e:
	eQ = m.G1
	if eQ == 0 {
		goto a4
	}
a5:
	m.StepsLeft = b
	return
k:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 56
	cf = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+32))
	co = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cp = *(*int32)(unsafe.Add(a, uint32(i)+40))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+44))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+48))
	cs = *(*int32)(unsafe.Add(a, uint32(i)+52))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = cg
	f = ct
	ac = ch
	g = ci
	S = cj
	ad = ck
	bg = cl
	bh = cm
	C = cn
	aO = co
	bi = cp
	aP = cq
	aQ = cr
	D = cs
	goto l
a:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = y
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = x
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 56
	m.StepsLeft = b
	return
m:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	l = cA
	goto n
o:
	cC = m.G0
	bj = cC + -64
	m.G0 = bj
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = cE
	e = bj
	j = cD
	goto p
q:
	if ae != 0 {
		bp = ad
		c = ae
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if bk == 0 {
		goto a6
	}
	bm = bk
a7:
	aR = bm
	goto r
a6:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	bl = cG | 128
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(bl)
	bm = bl
	goto a7
s:
	m.StepsLeft = b - 1
	cI = Fn2518(m, d)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		o = d
		p = g
		q = ad
		r = aR
		s = C
		t = aO
		u = j
		v = aP
		w = aQ
		x = D
		y = 0
		goto a
	}
	af = cI
	goto t
u:
	cL = base.B2i32(af == 0)
	if af == 0 {
		goto e
	}
	bo = cL
	goto v
x:
	cN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bq = cN + f<<4
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.StepsLeft = b - 1
	bs = Fn2525(m, j, 25340421, br)
	a = m.M
	b = m.StepsLeft
	ag = base.B2i32(bs == 0)
	ah = br
	ai = bs
	h = bq
	goto y
z:
	if ag != 0 {
		bB = ag
		aq = ah
		a0 = ai
		goto V
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	aj = base.B2i32(f == 1)
	z = cP
	goto A
B:
	if aj != 0 {
		aW = aj
		ak = ah
		goto f
	}
	aS = f << 4
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(aS+cS)+4))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+9)))
	bu = base.B2i32(bt == 0)
	if bt == 0 {
		aW = bu
		ak = aS
		goto f
	}
	aT = bu
	aU = aS
	goto C
D:
	aV = 1
	m.StepsLeft = b - 1
	Fn3312(m, d, f, z, aV, 25340421)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == aV {
		o = d
		p = g
		q = aT
		r = c
		s = C
		t = aU
		u = j
		v = z
		w = h
		x = D
		y = aV
		goto a
	}
	goto E
F:
	al = aW
	goto G
H:
	if al != 0 {
		bw = al
		bx = ak
		goto M
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 25340421
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bv
	T = e + 48
	aX = bv
	goto I
J:
	m.StepsLeft = b - 1
	Fn3118(m, d, 25312837, T)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		o = d
		p = g
		q = T
		r = c
		s = C
		t = aX
		u = j
		v = z
		w = h
		x = D
		y = 2
		goto a
	}
	goto K
L:
	as = T
	at = C
	A = 0
	n = z
	goto b
N:
	by = *(*int32)(unsafe.Add(a, uint32(c)+108))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	am = by
	an = base.B2i32(by < c2)
	goto O
P:
	if an != 0 {
		ap = am
		bz = an
		goto T
	}
	ao = 0
	goto Q
R:
	m.StepsLeft = b - 1
	c5 = Fn2533(m, c, 149, z, f, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		o = d
		p = g
		q = am
		r = c
		s = C
		t = ao
		u = j
		v = z
		w = h
		x = D
		y = 3
		goto a
	}
	aY = c5
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ap + 1
	aZ = 0
	bA = *(*int32)(unsafe.Add(a, uint32(c)+104))
	N = bA + ap*20
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(N))) = 149
	as = N
	at = bA
	A = aZ
	n = z
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 25187769
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 25340421
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aq
	ar = e + 32
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3118(m, d, 25353349, ar)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		o = d
		p = g
		q = ar
		r = c
		s = C
		t = aq
		u = j
		v = a0
		w = h
		x = D
		y = 4
		goto a
	}
	goto Z
aa:
	dd = *(*int32)(unsafe.Add(a, uint32(d)+184))
	bC = 16
	bD = dd
	goto ab
ac:
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	bE = Fn2525(m, j, 25338616, df)
	a = m.M
	b = m.StepsLeft
	au = bE
	av = base.B2i32(bE == 0)
	goto ad
ae:
	if av != 0 {
		ax = au
		G = av
		H = D
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(au)+20))
	U = dh
	aw = base.B2i32(f == 1)
	goto af
ag:
	if aw != 0 {
		a4 = aw
		F = D
		goto g
	}
	a1 = f << 4
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(a1+dk)+4))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+9)))
	bG = base.B2i32(bF == 0)
	if bF == 0 {
		a4 = bG
		F = a1
		goto g
	}
	a2 = bG
	a3 = a1
	goto ah
ai:
	bH = 1
	m.StepsLeft = b - 1
	Fn3312(m, d, f, U, bH, 25338616)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == bH {
		o = d
		p = g
		q = U
		r = c
		s = a2
		t = A
		u = j
		v = n
		w = h
		x = a3
		y = 5
		goto a
	}
	goto aj
ak:
	V = a4
	goto al
am:
	if V != 0 {
		X = U
		goto aq
	}
	dq = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 25338616
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dq
	W = e + 16
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3118(m, d, 25312837, W)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		o = d
		p = g
		q = W
		r = c
		s = V
		t = A
		u = j
		v = n
		w = h
		x = F
		y = 6
		goto a
	}
	goto ap
ar:
	O = V
	bJ = F
	goto as
at:
	bK = du
	goto au
av:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(l == 7) != 0 {
		goto a8
	}
	a5 = X
a9:
	dA = m.G1
	if dA == 0 {
		ax = a5
		G = O
		H = F
		goto c
	}
	a6 = a5
	goto aw
a8:
	m.StepsLeft = b - 1
	dy = Fn2533(m, c, 149, X, f, 0)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		o = d
		p = g
		q = X
		r = c
		s = O
		t = A
		u = j
		v = n
		w = h
		x = F
		y = 7
		goto a
	}
	a5 = dy
	goto a9
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = O + 1
	dC = *(*int32)(unsafe.Add(a, uint32(c)+104))
	P = dC + O*20
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(P))) = 149
	bM = P
	goto ay
az:
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	bN = Fn2525(m, j, 25339101, dE)
	a = m.M
	b = m.StepsLeft
	ay = base.B2i32(bN == 0)
	az = bN
	goto aA
aB:
	if ay != 0 {
		aE = d
		aa = g
		aF = ay
		aG = az
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(az)+20))
	aA = base.B2i32(f == 1)
	Y = dG
	goto aC
aD:
	if aA != 0 {
		a8 = aA
		goto h
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+f<<4)+4))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+9)))
	bP = base.B2i32(bO == 0)
	if bO == 0 {
		a8 = bP
		goto h
	}
	a7 = bP
	goto aE
aF:
	bQ = 1
	m.StepsLeft = b - 1
	Fn3312(m, d, f, Y, bQ, 25339101)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == bQ {
		o = d
		p = g
		q = a7
		r = c
		s = G
		t = A
		u = Y
		v = n
		w = h
		x = H
		y = 8
		goto a
	}
	goto aG
aH:
	I = a8
	goto aI
aJ:
	if I != 0 {
		Q = Y
		goto aN
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25339101
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	aB = bR
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3118(m, d, 25312837, e)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		o = d
		p = g
		q = I
		r = c
		s = G
		t = A
		u = aB
		v = n
		w = h
		x = H
		y = 9
		goto a
	}
	goto aM
aO:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aC = bS
	Z = base.B2i32(bS < dT)
	goto aP
aQ:
	bT = dU
	goto aR
aS:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(l == 10) != 0 {
		goto ba
	}
	a9 = aC
bb:
	dY = m.G1
	if dY == 0 {
		aE = a9
		aa = Z
		aF = I
		aG = Q
		goto d
	}
	aD = a9
	goto aT
ba:
	m.StepsLeft = b - 1
	dW = Fn2533(m, c, 149, Q, f, 0)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		o = aC
		p = Z
		q = I
		r = c
		s = G
		t = A
		u = Q
		v = n
		w = h
		x = H
		y = 10
		goto a
	}
	a9 = dW
	goto bb
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aD + 1
	bU = *(*int32)(unsafe.Add(a, uint32(c)+104))
	R = bU + aD*20
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bV
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = 149
	bW = R
	bX = bU
	goto aV
aW:
	aH = aE
	bZ = aa
	goto aX
aY:
	b0 = d0
	goto aZ
a0:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(l == 11) != 0 {
		goto bc
	}
	b9 = aH
bd:
	eL = m.G1
	if eL == 0 {
		goto i
	}
	bf = b9
	goto a1
bc:
	ba = 0
	d4 = m.G1
	if d4 == 2 {
		goto be
	}
	E = c
	aI = 114
	aJ = ac
	aK = n
	aL = f
	bb = 3
	b1 = ba
bf:
	eg = m.G1
	if eg == 2 {
		goto bg
	}
	b2 = ba
bh:
	en = m.G1
	eo = m.G1
	if eo != 0 {
		goto bi
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(E)+108))
	ep = *(*int32)(unsafe.Add(a, uint32(E)+112))
	aM = b3
	b4 = base.B2i32(b3 < ep)
bj:
	if b4 != 0 {
		goto bk
	}
	b5 = 1
bl:
	if b5 != 0 {
		goto bm
	}
	aN = aM
bn:
	eu = m.G1
	if eu == 0 {
		goto bo
	}
bp:
	be = aN
bq:
	ew = m.G1
	if ew == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eK = m.G1
	if eK == 1 {
		o = aH
		p = aa
		q = aF
		r = c
		s = G
		t = A
		u = aG
		v = n
		w = h
		x = H
		y = 11
		goto a
	}
	b9 = b8
	goto bd
be:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 28
	d8 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(J)))
	ea = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ef = *(*int32)(unsafe.Add(a, uint32(J)+24))
	E = d9
	aI = ea
	aJ = eb
	aK = ec
	aL = ed
	bb = ee
	b1 = ef
	goto bf
bs:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(L))) = E
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = aM
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 28
	b8 = 0
	goto j
bg:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	b2 = em
	goto bh
bi:
	aM = b1
	b4 = ba
	goto bj
bk:
	b5 = en
	goto bl
bm:
	eq = m.G1
	b6 = 0
	if base.B2i32(eq == b6)|base.B2i32(b2 == b6) != 0 {
		goto bt
	}
	bc = aM
bu:
	et = m.G1
	if et == 0 {
		be = bc
		goto bq
	}
	aN = bc
	goto bn
bt:
	m.StepsLeft = b - 1
	er = Fn2533(m, E, aI, aJ, aK, aL)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		goto bs
	}
	bc = er
	goto bu
bo:
	*(*int32)(unsafe.Add(a, uint32(E)+108)) = aN + 1
	ev = *(*int32)(unsafe.Add(a, uint32(E)+104))
	K = ev + aN*20
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aJ
	*(*uint16)(unsafe.Add(a, uint32(K)+2)) = uint16(bd)
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(K)+1)) = uint8(bd)
	goto bp
br:
	ex = *(*int32)(unsafe.Add(a, uint32(E)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+83)))
	if ey == 0 {
		goto bv
	}
bw:
	b8 = be
	goto j
bv:
	ez = *(*int32)(unsafe.Add(a, uint32(E)+104))
	b7 = ez + be*20
	*(*int32)(unsafe.Add(a, uint32(b7)+16)) = bb
	eA = 253
	*(*uint8)(unsafe.Add(a, uint32(b7)+1)) = uint8(eA)
	goto bw
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bf + 1
	eN = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ab = eN + bf*20
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = 3
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ab))) = 64882
	goto i
a3:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if ca <= 0 {
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*uint16)(unsafe.Add(a, uint32(eP+ca*20-18))) = uint16(A)
	goto e
a4:
	m.G0 = e - -64
	goto a5
}
func Fn3405(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ek, el, em, en, eo, h, ep, eq, er, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, eB, w, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, eC, eD, eE, eF, eG, eH, eI, cu, eJ, eK, eL, eM, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, bk, cE, cF, cG, bl, bm, cH, cI, cJ, cK int32
	var eN, cL, bn, eO, cM, cN, cO, cP, cQ, cR, cS, c, cT, bo, bp, bq int32
	var br, t, ay, N, O, F, az, bs, aA, eP, eQ, aB, eR, cU, cV, cW int32
	var cX, cY, cZ, P, Q, d, R, aC, eS, eT, aD, eU, c0, c1, bt, eV int32
	var aE, eW, c2, aF, eX, c3, bu, aG, eY, S, eZ, bv, bw, bx, by, bz int32
	var bA, T, U, aH, e0, c4, c5, e1, e2, aI, e3, c6, c7, V, G, W int32
	var e4, e5, e6, e7, c8, e8, aJ, e9, c9, fa, H, aK, fb, u, aL, da int32
	var db, fc, bB, dc, dd, bC, fd, aM, bD, fe, ff, fg, fh, q, aN, v int32
	var aO, fi, bE, fj, fk, fl, fm, fn, aP, fo, fp, fq, fr, X, x, de int32
	var bF, fs, ft, fu, fv, fw, fx, fy, aQ, fz, fA, aR, fB, Y, fC, aS int32
	var df, dg, fD, bG, dh, bH, Z, aT, fE, di, fF, fG, aa, fH, ab, dj int32
	var dk, fI, ac, fJ, aU, dl, dm, fK, bI, dn, bJ, aV, bK, fL, fM, do int32
	var fN, aW, fO, dp, y, I, z, fP, fQ, fR, dq, bL, fS, bM, bN, bO int32
	var bP, fT, fU, fV, fW, fX, fY, aX, fZ, f0, f1, dr, ds, f2, J, f3 int32
	var f4, f5, f6, aY, ad, bQ, dt, du, dv, f7, dw, bR, A, f8, bS, aZ int32
	var bT, f9, ga, gb, bU, dx, ae, gc, dy, dz, gd, dA, dB, dC, dD, dE int32
	var dF, dG, r, s, i, e, ge, af, dH, gf, ag, a0, gg, dI, gh, gi int32
	var gj, gk, a1, f, o, gl, a2, gm, gn, gp, ah, gq, dJ, gr, K, dK int32
	var ai, dL, a3, dM, gs, dN, bV, gt, gu, gv, aj, B, gw, dO, gx, gy int32
	var gz, bW, gA, bX, gB, bY, gC, gD, gE, gF, gG, a4, gH, gI, gJ, gK int32
	var ak, C, dP, bZ, gL, gM, gN, gO, gP, gQ, gR, a5, gS, gT, a6, gU int32
	var al, gV, a7, dQ, dR, gW, b0, dS, b1, am, a8, gX, dT, gY, gZ, an int32
	var g0, ao, dU, dV, g1, ap, g2, a9, dW, dX, g3, b2, dY, b3, ba, b4 int32
	var g4, g5, dZ, g6, bb, g7, d0, D, L, E, g8, g9, ha, d1, b5, hb int32
	var b6, b7, b8, b9, hc, hd, he, hf, hg, hh, bc, hi, hj, hk, d2, hl int32
	var d3, bd, hm, hn, d4, be, ca, ho, hp, bf, aq, bg, cb, hq, cc, d5 int32
	var hr, d6, ar, bh, bi, as, hs, ht, bj, hu, d7, hv, cd, d8, hw, p int32
	var j, k, l, hx, d9, ce, ea, eb, ec, ed, ee, cf, cg, ef, ch, hy int32
	var eg, hz, eh, hA, ei, ej, hB, at, au, av, aw, ax, hC, hD, hE, hF int32
	var hG, hH, n, hI, hJ, hK int32
	g = 0
	ek = m.G1
	if ek == 2 {
		goto v
	}
	w = l0
	ci = g
	cj = g
	ck = g
	cl = g
	cm = g
	cn = g
	co = g
	cp = g
	cq = g
	cr = g
	cs = g
	ct = g
w:
	eC = m.G1
	if eC == 2 {
		goto x
	}
	cu = g
y:
	eJ = m.G1
	if eJ == 0 {
		goto z
	}
	cv = cl
	cw = cn
	cx = co
	cy = cp
	cz = cq
A:
	cA = w
	cB = ci
	cC = cj
	cD = ck
	bk = cv
	cE = cm
	cF = cw
	cG = cx
	bl = cy
	bm = cz
	cH = cu
	cI = cr
	cJ = cs
	cK = ct
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = m.G1
	if eN == 0 {
		goto C
	}
	cO = cB
	cP = bk
	cQ = cI
	cR = cJ
	cS = cK
D:
	c = cA
	cT = cO
	bo = cC
	bp = cD
	bq = cP
	br = cE
	t = cF
	ay = cG
	N = bl
	O = bm
	F = cH
	az = cQ
	bs = cR
	aA = cS
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = m.G1
	if eP == 0 {
		goto F
	}
	aB = cT
G:
	eR = m.G1
	if eR == 0 {
		goto H
	}
	cW = aB
	cX = bo
	cY = bq
I:
	cZ = cW
	P = cX
	Q = bp
	d = cY
	R = br
	aC = ay
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = m.G1
	if eS == 0 {
		goto K
	}
	aD = cZ
L:
	eU = m.G1
	if eU == 0 {
		goto M
	}
	bt = aD
N:
	eV = m.G1
	if eV == 0 {
		goto O
	}
	bA = bt
	T = P
	U = Q
	aH = R
P:
	e0 = m.G1
	c4 = 0
	if base.B2i32(e0 == c4)|base.B2i32(F == c4) != 0 {
		goto Q
	}
	aI = bA
R:
	e3 = m.G1
	if aI != 0 {
		goto S
	}
	c6 = 1
T:
	if c6 == 0 {
		p = aI
		j = T
		k = U
		l = aH
		goto a
	}
	c7 = aI
	V = T
	G = U
	W = aH
U:
	e4 = m.G1
	if e4 == 0 {
		goto V
	}
	aJ = c7
W:
	e9 = m.G1
	if e9 == 0 {
		goto X
	}
	q = aJ
	aN = V
	v = G
	aO = W
Y:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(F == 1) != 0 {
		goto Z
	}
	J = aN
aa:
	f3 = m.G1
	if f3 == 0 {
		goto ab
	}
	dD = q
	dE = J
	dF = v
	dG = aO
ac:
	r = dD
	s = dE
	i = dF
	e = dG
b:
	ge = m.G1
	if ge == 0 {
		goto ad
	}
	ag = r
	a0 = s
ae:
	gg = m.G1
	if gg == 0 {
		goto af
	}
	a1 = ag
	f = a0
	o = i
ag:
	gl = m.G1
	if gl == 0 {
		goto ah
	}
	a2 = a1
ai:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(F == 2) != 0 {
		goto aj
	}
	ah = a2
ak:
	gq = m.G1
	if gq == 0 {
		goto al
	}
	dJ = ah
am:
	gr = m.G1
	if gr == 0 {
		goto an
	}
	aj = dJ
	B = e
ao:
	gw = m.G1
	if aj != 0 {
		goto ap
	}
	dO = 1
aq:
	if dO != 0 {
		goto ar
	}
	bX = aj
as:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(F == 4) != 0 {
		goto at
	}
	d3 = bX
au:
	bd = d3
av:
	hm = m.G1
	if hm == 0 {
		goto aw
	}
	d4 = bd
ax:
	be = d4
	ca = B
l:
	ho = m.G1
	if ho == 0 {
		goto ay
	}
	ar = be
	bh = f
	bi = o
	as = ca
h:
	hs = m.G1
	if hs == 0 {
		goto az
	}
	p = ar
	j = bh
	k = bi
	l = as
a:
	hx = m.G1
	if hx == 0 {
		goto aA
	}
	ec = p
	ed = d
aB:
	ee = ec
	cf = j
	cg = k
	ef = ed
	ch = l
aC:
	hy = m.G1
	if hy == 0 {
		goto aD
	}
aE:
	hz = m.G1
	if hz == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 52
	eo = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(h)))
	eq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	er = *(*int32)(unsafe.Add(a, uint32(h)+12))
	es = *(*int32)(unsafe.Add(a, uint32(h)+16))
	et = *(*int32)(unsafe.Add(a, uint32(h)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ev = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ew = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ex = *(*int32)(unsafe.Add(a, uint32(h)+36))
	ey = *(*int32)(unsafe.Add(a, uint32(h)+40))
	ez = *(*int32)(unsafe.Add(a, uint32(h)+44))
	eA = *(*int32)(unsafe.Add(a, uint32(h)+48))
	eB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = ep
	ci = eB
	cj = eq
	ck = er
	cl = es
	cm = et
	cn = eu
	co = ev
	cp = ew
	cq = ex
	cr = ey
	cs = ez
	ct = eA
	goto w
c:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = ax
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = az
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = bs
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = aA
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 52
	m.StepsLeft = b
	return 0
x:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	cu = eI
	goto y
z:
	eK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(w)+16))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(w)+25)))
	cv = eM
	cw = eK
	cx = eL
	cy = w + 72
	cz = w + 28
	goto A
C:
	cL = 1
	bn = bk&255 - cL
	eO = *(*int32)(unsafe.Add(a, uint32(bm+bn<<2)))
	cM = bl + bn<<(uint(cL)%32)
	cN = int32(*(*int16)(unsafe.Add(a, uint32(cM))))
	cO = cM
	cP = bn
	cQ = eO
	cR = base.B2i32(cN != -2)
	cS = cN
	goto D
F:
	eQ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aB = base.B2i32(eQ <= ay)
	goto G
H:
	if aB != 0 {
		ee = aB
		cf = bo
		cg = bp
		ef = bq
		ch = br
		goto aC
	}
	cU = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cV = ay * 48
	cW = cU
	cX = cV
	cY = cU + cV
	goto I
K:
	eT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aD = base.B2i32(az != eT)
	goto L
M:
	if aD != 0 {
		p = aD
		j = P
		k = Q
		l = R
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c1 = base.B2i32(aA != c0)
	if aA != c0 {
		p = c1
		j = P
		k = Q
		l = R
		goto a
	}
	bt = c1
	goto N
O:
	if bs != 0 {
		c7 = bt
		V = P
		G = Q
		W = R
		goto U
	}
	aE = 0
	eW = *(*int32)(unsafe.Add(a, uint32(d)))
	c2 = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	if c2 == aE {
		bu = aE
		goto m
	}
	aF = c2
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+5)))
	if eX&32 == 0 {
		bu = aF
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if c3 != 0 {
		aF = c3
		goto aG
	}
	bu = 0
m:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eY = base.B2i32(aG == 0)
	if aG == 0 {
		bx = aG
		by = aE
		bz = eY
		goto n
	}
	S = aG
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+5)))
	bv = eZ & 32
	if bv == 0 {
		goto aI
	}
	bw = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if bw != 0 {
		S = bw
		goto aH
	}
	bx = bw
	by = aE
	bz = bv
n:
	bA = bx
	T = by
	U = bu
	aH = bz
	goto P
aI:
	bx = S
	by = S
	bz = bv
	goto n
Q:
	c5 = 0
	m.StepsLeft = b - 1
	e1 = Fn3334(m, c5, U, T, az)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		at = bA
		au = T
		av = U
		aw = aH
		ax = c5
		goto c
	}
	aI = e1
	goto R
S:
	c6 = e3
	goto T
V:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if 2 <= uint32(e5) {
		goto aJ
	}
aK:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	aJ = base.B2i32(e8&8 == 0)
	goto W
aJ:
	e6 = *(*int32)(unsafe.Add(a, uint32(d)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+4)))
	c8 = e7 & 1
	if c8 != 0 {
		p = c8
		j = V
		k = G
		l = W
		goto a
	}
	goto aK
X:
	if aJ != 0 {
		r = aJ
		s = V
		i = G
		e = W
		goto b
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	fa = base.B2i32(10 < uint32(c9))
	if 10 < uint32(c9) {
		r = fa
		s = V
		i = G
		e = W
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(H)+16))
	fb = base.B2i32(aK == 0)
	if aK == 0 {
		r = aK
		s = fb
		i = G
		e = H
		goto b
	}
	u = aK
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aL&532480 == 0 {
		goto aM
	}
	da = 0
	db = base.B2i32(aL&524288 == da)
	if db == da {
		goto aN
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bB != 114 {
		aM = bB
		goto o
	}
	dc = bB
	dd = u + 12
aO:
	bC = *(*int32)(unsafe.Add(a, uint32(dd)))
	if bC != 0 {
		u = bC
		goto aL
	}
	r = bC
	s = dc
	i = aL
	e = H
	goto b
o:
	bD = aL & 32
	if bD != 0 {
		r = u
		s = aM
		i = bD
		e = H
		goto b
	}
	fe = base.B2i32(aM&255 != 168)
	if aM&255 != 168 {
		r = u
		s = fe
		i = bD
		e = H
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(t)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	q = u
	aN = fh
	v = ff
	aO = H
	goto Y
aM:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aM = fd
	goto o
aN:
	fc = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dc = db
	dd = fc + 8
	goto aO
Z:
	bE = 0
	fj = m.G1
	if fj == 2 {
		goto aP
	}
	X = aN
	x = aO
	de = bE
	bF = bE
aQ:
	fs = m.G1
	if fs == 2 {
		goto aR
	}
	aQ = bE
aS:
	fz = m.G1
	if fz == 0 {
		goto aT
	}
	aR = de
aU:
	fB = m.G1
	if fB == 0 {
		goto aV
	}
	bH = x
	Z = aR
	aT = bF
aW:
	fE = m.G1
	di = 0
	if base.B2i32(fE == di)|base.B2i32(aQ == di) != 0 {
		goto aX
	}
	aa = bH
aY:
	fH = m.G1
	if fH == 0 {
		goto aZ
	}
	ab = aa
	dj = Z
	dk = aT
a0:
	fI = m.G1
	if fI == 0 {
		goto a1
	}
	bJ = ab
	aV = dj
	bK = dk
a2:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(aQ == 1) != 0 {
		goto a3
	}
	aW = bJ
a4:
	fO = m.G1
	if aW != 0 {
		goto a5
	}
	dp = 1
a6:
	if dp == 0 {
		bL = aW
		goto p
	}
	y = aW
	I = aV
	z = bK
d:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(aQ == 2) != 0 {
		goto a7
	}
	dq = y
a8:
	bL = dq
p:
	fS = m.G1
	if fS == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ds = 1
	f2 = m.G1
	if f2 == ds {
		at = q
		au = aN
		av = v
		aw = aO
		ax = ds
		goto c
	}
	J = dr
	goto aa
aP:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 16
	fn = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(aP)))
	fp = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	X = fo
	x = fr
	de = fp
	bF = fq
	goto aQ
i:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = bP
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = X
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = bO
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 16
	dr = 0
	goto q
aR:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	aQ = fy
	goto aS
aT:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(x)+5)))
	aR = base.B2i32(fA&4 == 0)
	goto aU
aV:
	if aR != 0 {
		ab = x
		dj = aR
		dk = bF
		goto a0
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+5)))
	if fC&2 != 0 {
		goto ba
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)+12))
	df = 0
	dg = base.B2i32(aS == df)
	if dg == df {
		goto bb
	}
	dh = dg
bc:
	bH = dh
	Z = Y
	aT = aS
	goto aW
ba:
	y = x
	I = Y
	z = Y
	goto d
bb:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+5)))
	bG = fD & 2
	if bG != 0 {
		y = bG
		I = Y
		z = aS
		goto d
	}
	dh = bG
	goto bc
aX:
	m.StepsLeft = b - 1
	fF = Fn2565(m, X, Z)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		bM = bH
		bN = Z
		bO = aT
		bP = 0
		goto i
	}
	aa = fF
	goto aY
aZ:
	if aa == 0 {
		y = aa
		I = Z
		z = aT
		goto d
	}
	bL = aa
	goto p
a1:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+5)))
	if fJ&2 != 0 {
		goto bd
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	dl = 0
	dm = base.B2i32(aU == dl)
	if dm == dl {
		goto be
	}
	dn = dm
bf:
	bJ = dn
	aV = ac
	bK = aU
	goto a2
bd:
	y = ab
	I = ac
	z = ac
	goto d
be:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+5)))
	bI = fK & 2
	if bI != 0 {
		y = bI
		I = ac
		z = aU
		goto d
	}
	dn = bI
	goto bf
a3:
	m.StepsLeft = b - 1
	fM = Fn2565(m, X, aV)
	a = m.M
	b = m.StepsLeft
	do = 1
	fN = m.G1
	if fN == do {
		bM = bJ
		bN = aV
		bO = bK
		bP = do
		goto i
	}
	aW = fM
	goto a4
a5:
	dp = fO
	goto a6
a7:
	m.StepsLeft = b - 1
	fQ = Fn2565(m, X, z)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		bM = y
		bN = I
		bO = z
		bP = 2
		goto i
	}
	dq = fQ
	goto a8
a9:
	dr = bL
	goto q
ab:
	if J == 0 {
		bR = v
		goto j
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if f4 == 1465 {
		bR = v
		goto j
	}
	f5 = base.B2i32(v == 0)
	if v == 0 {
		r = q
		s = J
		i = v
		e = f5
		goto b
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(J)))
	aY = f6
	ad = v
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bQ == dt {
		goto bh
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[19]))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+uint32(_consts[19]))))
	f7 = base.B2i32(du != dv)
	if du != dv {
		r = q
		s = aY
		i = ad
		e = f7
		goto b
	}
bi:
	dw = 1
	aY = aY + dw
	ad = ad + dw
	goto bg
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if A == 0 {
		goto bj
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	bS = N
	aZ = O
	bT = 0
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if f9 == f8 {
		goto bl
	}
bm:
	bU = bT + 1
	if A != bU {
		bS = bS + 2
		aZ = aZ + 4
		bT = bU
		goto bk
	}
	dy = bU
bn:
	dz = 1
	gd = A + dz
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(gd)
	dA = *(*int32)(unsafe.Add(a, uint32(q)+28))
	*(*int32)(unsafe.Add(a, uint32(O+A<<2))) = dA
	dB = N + A<<(uint(dz)%32)
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(q)+32)))
	*(*uint16)(unsafe.Add(a, uint32(dB))) = uint16(dC)
	dD = dC
	dE = dB
	dF = dA
	dG = dy
	goto ac
bh:
	if bQ != 0 {
		goto bi
	}
	bR = ad
	goto j
r:
	gc = base.B2i32(ae != A)
	if ae != A {
		r = q
		s = gc
		i = dx
		e = ae
		goto b
	}
	dy = ae
	goto bn
bj:
	dx = bR
	ae = 0
	goto r
bl:
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(bS))))
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(q)+32)))
	if ga == gb {
		dx = aZ
		ae = bT
		goto r
	}
	goto bm
ad:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gf = base.B2i32(af&dH == 0)
	if af&dH == 0 {
		p = af
		j = gf
		k = i
		l = e
		goto a
	}
	ag = af
	a0 = af & 256
	goto ae
af:
	if a0 != 0 {
		ar = ag
		bh = a0
		bi = i
		as = e
		goto h
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gh = base.B2i32(dI == 0)
	if dI == 0 {
		ar = ag
		bh = gh
		bi = i
		as = e
		goto h
	}
	gi = int32(*(*int8)(unsafe.Add(a, uint32(c)+24)))
	gj = *(*int32)(unsafe.Add(a, uint32(t)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	a1 = base.B2i32(ag&1 == 0)
	f = gi
	o = gk
	goto ag
ah:
	if a1 != 0 {
		dJ = a1
		goto am
	}
	a2 = f & 255
	goto ai
aj:
	m.StepsLeft = b - 1
	gn = Fn3469(m, o, d, a2)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		at = a2
		au = f
		av = o
		aw = e
		ax = 2
		goto c
	}
	ah = gn
	goto ak
al:
	if ah != 0 {
		be = ah
		ca = e
		goto l
	}
	p = ah
	j = f
	k = o
	l = e
	goto a
an:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	dK = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	ai = Fn3230(m, dK)
	a = m.M
	b = m.StepsLeft
	dL = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if dL != 0 {
		goto bo
	}
	if ai == 0 {
		goto e
	}
	bV = ai
bp:
	if bV < 66 {
		goto e
	}
	if bV != 66 {
		goto bq
	}
	gu = base.B2i32(f != 66)
	if f != 66 {
		p = gu
		j = f
		k = o
		l = K
		goto a
	}
e:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	aj = base.B2i32(gv != 177)
	B = K
	goto ao
bo:
	m.StepsLeft = b - 1
	a3 = Fn3230(m, dL)
	a = m.M
	b = m.StepsLeft
	if ai < 65 {
		goto s
	}
	if a3 < 65 {
		goto s
	}
	dM = 67
	if base.B2i32(uint32(ai) < uint32(dM))&base.B2i32(uint32(a3) < uint32(dM)) != 0 {
		goto e
	}
	gs = base.B2i32(f <= 66)
	if f <= 66 {
		p = gs
		j = f
		k = o
		l = K
		goto a
	}
	goto e
s:
	if a3 < 65 {
		goto br
	}
	dN = a3
bs:
	bV = dN | 64
	goto bp
br:
	dN = ai
	goto bs
bq:
	gt = base.B2i32(f <= 66)
	if f <= 66 {
		p = gt
		j = f
		k = o
		l = K
		goto a
	}
	goto e
ap:
	dO = gw
	goto aq
ar:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(F == 3) != 0 {
		goto bt
	}
	bW = aj
bu:
	gA = m.G1
	if gA == 0 {
		bd = bW
		goto av
	}
	bX = bW
	goto as
bt:
	m.StepsLeft = b - 1
	gy = Fn2563(m, o, B)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		at = aj
		au = f
		av = o
		aw = B
		ax = 3
		goto c
	}
	bW = gy
	goto bu
at:
	bY = 0
	gC = m.G1
	if gC == 2 {
		goto bv
	}
	ak = o
	C = B
	dP = bY
	bZ = bY
bw:
	gL = m.G1
	if gL == 2 {
		goto bx
	}
	a5 = bY
by:
	gS = m.G1
	if gS == 0 {
		goto bz
	}
	a6 = dP
bA:
	gU = m.G1
	if gU == 0 {
		goto bB
	}
	b1 = C
	am = a6
	a8 = bZ
bC:
	gX = m.G1
	dT = 0
	if base.B2i32(gX == dT)|base.B2i32(a5 == dT) != 0 {
		goto bD
	}
	an = b1
bE:
	g0 = m.G1
	if g0 == 0 {
		goto bF
	}
	ao = an
	dU = am
	dV = a8
bG:
	g1 = m.G1
	if g1 == 0 {
		goto bH
	}
	b3 = ao
	ba = dU
	b4 = dV
bI:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(a5 == 1) != 0 {
		goto bJ
	}
	bb = b3
bK:
	g7 = m.G1
	if bb != 0 {
		goto bL
	}
	d0 = 1
bM:
	if d0 == 0 {
		b5 = bb
		goto t
	}
	D = bb
	L = ba
	E = b4
f:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(a5 == 2) != 0 {
		goto bN
	}
	d1 = D
bO:
	b5 = d1
t:
	hb = m.G1
	if hb == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hl = m.G1
	if hl == 1 {
		at = bX
		au = f
		av = o
		aw = B
		ax = 4
		goto c
	}
	d3 = d2
	goto au
bv:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 16
	gG = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(a4)))
	gI = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	ak = gH
	C = gK
	dP = gI
	bZ = gJ
	goto bw
k:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = b9
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 4
	hh = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ak
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = b8
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 16
	d2 = 0
	goto u
bx:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	a5 = gR
	goto by
bz:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	a6 = base.B2i32(gT&4 == 0)
	goto bA
bB:
	if a6 != 0 {
		ao = C
		dU = a6
		dV = bZ
		goto bG
	}
	al = *(*int32)(unsafe.Add(a, uint32(C)+16))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(al)+5)))
	if gV&2 != 0 {
		goto bQ
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dQ = 0
	dR = base.B2i32(a7 == dQ)
	if dR == dQ {
		goto bR
	}
	dS = dR
bS:
	b1 = dS
	am = al
	a8 = a7
	goto bC
bQ:
	D = C
	L = al
	E = al
	goto f
bR:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+5)))
	b0 = gW & 2
	if b0 != 0 {
		D = b0
		L = al
		E = a7
		goto f
	}
	dS = b0
	goto bS
bD:
	m.StepsLeft = b - 1
	gY = Fn2565(m, ak, am)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		b6 = b1
		b7 = am
		b8 = a8
		b9 = 0
		goto k
	}
	an = gY
	goto bE
bF:
	if an == 0 {
		D = an
		L = am
		E = a8
		goto f
	}
	b5 = an
	goto t
bH:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+5)))
	if g2&2 != 0 {
		goto bT
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	dW = 0
	dX = base.B2i32(a9 == dW)
	if dX == dW {
		goto bU
	}
	dY = dX
bV:
	b3 = dY
	ba = ap
	b4 = a9
	goto bI
bT:
	D = ao
	L = ap
	E = ap
	goto f
bU:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+5)))
	b2 = g3 & 2
	if b2 != 0 {
		D = b2
		L = ap
		E = a9
		goto f
	}
	dY = b2
	goto bV
bJ:
	m.StepsLeft = b - 1
	g5 = Fn2565(m, ak, ba)
	a = m.M
	b = m.StepsLeft
	dZ = 1
	g6 = m.G1
	if g6 == dZ {
		b6 = b3
		b7 = ba
		b8 = b4
		b9 = dZ
		goto k
	}
	bb = g5
	goto bK
bL:
	d0 = g7
	goto bM
bN:
	m.StepsLeft = b - 1
	g9 = Fn2565(m, ak, E)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		b6 = D
		b7 = L
		b8 = E
		b9 = 2
		goto k
	}
	d1 = g9
	goto bO
bP:
	d2 = b5
	goto u
aw:
	if bd != 0 {
		hn = *(*int32)(unsafe.Add(a, uint32(bd)))
		d4 = hn
		goto ax
	}
	be = 27722045
	ca = B
	goto l
ay:
	hp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bf = be
	aq = hp
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bg == cb {
		goto bX
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[19]))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[19]))))
	hr = base.B2i32(cc != d5)
	if cc != d5 {
		p = bf
		j = hr
		k = aq
		l = cc
		goto a
	}
bY:
	d6 = 1
	bf = bf + d6
	aq = aq + d6
	goto bW
bX:
	if bg != 0 {
		goto bY
	}
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	ar = hq
	bh = bg
	bi = aq
	as = cb
	goto h
az:
	if ar&130 == 0 {
		goto g
	}
	ht = *(*int32)(unsafe.Add(a, uint32(d)))
	bj = *(*int32)(unsafe.Add(a, uint32(ht)+16))
	if bj == 0 {
		goto g
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if hu != 168 {
		goto g
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(O)))
	hv = *(*int32)(unsafe.Add(a, uint32(bj)+28))
	if d7 != hv {
		goto g
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+32)))
	hw = base.B2i32(cd == d8)
	if cd == d8 {
		p = hw
		j = cd
		k = d7
		l = as
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC + 1
	m.StepsLeft = b
	return d
aA:
	d9 = d + 48
	ce = aC + 1
	ea = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eb = base.B2i32(ce < ea)
	if ce < ea {
		cZ = eb
		P = j
		Q = k
		d = d9
		R = l
		aC = ce
		goto J
	}
	ec = eb
	ed = d9
	goto aB
aD:
	eg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if eg != 0 {
		cT = ee
		bo = cf
		bp = cg
		bq = ef
		br = ch
		t = eg
		ay = 0
		goto E
	}
	goto aE
aF:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	ei = base.B2i32(uint32(eh) < uint32(hA))
	if ei != 0 {
		ej = eh + 1
		*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(ej)
		hB = *(*int32)(unsafe.Add(a, uint32(c)))
		cA = c
		cB = ei
		cC = cf
		cD = cg
		bk = ej
		cE = ch
		cF = hB
		cG = 0
		bl = N
		bm = O
		cH = F
		cI = az
		cJ = bs
		cK = aA
		goto B
	}
	m.StepsLeft = b
	return 0
}
func Fn3572(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, cB, cC, cD, cE, cF, u, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, v, bk, z, bl, bm, bn, ah, bo, bp, ai, cQ, cR, cS, cT, cU int32
	var cV, cW, d, cX, cY, bq, cZ, c0, aJ, br, F, aj, aK, e, L, A int32
	var c1, aL, bs, c2, c3, bt, aM, aN, aO, c4, bu, bv, c5, c6, bw, ak int32
	var s, c7, bx, G, al, c8, am, an, c9, by, bz, da, aP, aQ, aR, aS int32
	var db, aT, dc, dd, bA, ao, ap, f, de, aU, bB, N, aV, H, aq, df int32
	var T, bC, dg, dh, bD, aW, aX, di, bE, dj, dk, bF, w, g, dl, bG int32
	var I, ar, dm, aY, bH, dn, do, aZ, a0, dp, bI, dq, dr, bJ, h, as int32
	var ds, dt, bK, a1, r, du, dv, a2, dw, bL, dx, dy, dz, dA, dB, at int32
	var dC, dD, dE, dF, a3, a4, U, bM, dG, dH, dI, dJ, dK, dL, dM, bN int32
	var dN, dO, a5, a6, dP, bO, dQ, dR, bP, dS, dT, dU, dV, dW, dX, dY int32
	var au, dZ, d0, d1, bQ, d2, c, d3, bR, d4, bS, d5, d6, d7, d8, d9 int32
	var bT, ea, eb, O, a7, ec, ed, ee, ef, eg, eh, ei, a8, ej, ek, bU int32
	var el, V, bV, bW, em, bX, en, eo, ep, eq, er, a9, es, bY, et, t int32
	var ba, eu, ev, ew, ex, bZ, ey, b0, bb, ez, b1, eA, eB, b2, b3, W int32
	var eC, b4, b5, b6, b7, eD, eE, eF, eG, eH, eI, b8, eJ, eK, eL, eM int32
	var eN, eO, av, eP, b9, eQ, eR, x, eS, eT, X, eU, eV, eW, eX, eY int32
	var eZ, Y, e0, ca, e1, e2, e3, e4, e5, aw, e6, e7, ax, e8, e9, fa int32
	var bc, fb, fc, cb, fd, fe, cc, cd, ce, cf, bd, ff, fg, ay, fh, fi int32
	var B, Z, fj, fk, C, fl, fm, fn, be, fo, fp, aa, cg, fq, fr, fs int32
	var ab, ft, fu, az, aA, aB, aC, ch, ci, fv, cj, ck, cl, cm, fw, J int32
	var ac, aD, aE, fx, cn, fy, co, fz, fA, fB, fC, fD, cp, fE, P, fF int32
	var fG, fH, fI, fJ, fK, fL, cq, fM, fN, fO, cr, cs, bf, fP, ct, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, cu, fZ, f0, f1, f2, f3, f4, f5 int32
	var ad, ae, af, ag, f6, f7, f8, aF, f9, ga, cv, bg, bh, aG, E, aH int32
	var gb, gc, gd, aI, ge, gf, K, gg, cw, gh, gi, cx, gj, gk, gl, cy int32
	var Q, gm, R, S, bi, cz, gn, cA, gp, gq, gr, i, j, k, l, n int32
	var o, p, q, gs, gt, gu, gv, gw, gx, y, gy, gz, gA int32
	var gB, bj int64
	_, _ = fc, fd
	D = 0
	cB = m.G1
	if cB == 2 {
		goto q
	}
	v = l0
	bk = l1
	z = l2
	bl = D
	bm = D
	bn = D
	ah = D
	bo = D
	bp = D
	ai = D
r:
	cQ = m.G1
	if cQ == 2 {
		goto s
	}
	d = D
t:
	cX = m.G1
	if cX == 0 {
		goto u
	}
	F = bk
	aj = bl
	aK = bm
	e = bn
	L = bo
	A = bp
v:
	c1 = m.G1
	if c1 == 0 {
		goto w
	}
	aN = aj
	aO = aK
x:
	c4 = m.G1
	bu = 0
	if base.B2i32(c4 == bu)|base.B2i32(d == bu) != 0 {
		goto y
	}
	bw = aO
z:
	ak = aN
	s = bw
e:
	c7 = m.G1
	if c7 == 0 {
		goto A
	}
	G = F
	al = ak
B:
	c8 = m.G1
	if c8 == 0 {
		goto C
	}
	aR = al
	aS = ah
D:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(d == 1) != 0 {
		goto E
	}
	bA = L
F:
	ao = aR
	ap = aS
	f = bA
f:
	de = m.G1
	if de == 0 {
		goto G
	}
	N = G
	aV = ao
	H = ap
	aq = ai
H:
	df = m.G1
	if df == 0 {
		goto I
	}
	aW = aV
	aX = aq
J:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(d == 2) != 0 {
		goto K
	}
	bF = aW
L:
	w = bF
	g = aX
g:
	dl = m.G1
	if dl == 0 {
		goto M
	}
	I = z
	ar = H
N:
	dm = m.G1
	if dm == 0 {
		goto O
	}
	a0 = ar
P:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(d == 3) != 0 {
		goto Q
	}
	bJ = N
R:
	h = bJ
	as = a0
h:
	ds = m.G1
	if ds == 0 {
		goto S
	}
	a1 = I
	r = as
T:
	du = m.G1
	if du == 0 {
		goto U
	}
	a2 = a1
V:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(d == 4) != 0 {
		goto W
	}
	c = a2
X:
	d3 = m.G1
	if c != 0 {
		goto Y
	}
	bR = 1
Z:
	if bR != 0 {
		goto aa
	}
ab:
	eO = m.G1
	if eO != 0 {
		goto ac
	}
	av = A + 12
ad:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
	x = av
af:
	eS = m.G1
	if eS == 0 {
		goto ag
	}
	X = w
ah:
	eU = m.G1
	if eU == 0 {
		goto ai
	}
	Y = X
aj:
	e0 = m.G1
	if Y != 0 {
		goto ak
	}
	ca = 1
al:
	if ca != 0 {
		goto am
	}
an:
	e4 = m.G1
	if e4 == 0 {
		goto ao
	}
	aw = Y
ap:
	e6 = m.G1
	if e6 == 0 {
		goto aq
	}
	ax = aw
ar:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(d == 8) != 0 {
		goto as
	}
	bc = ax
at:
	fb = m.G1
	if fb == 0 {
		goto au
	}
	cd = bc
	ce = f
av:
	cf = cd
	bd = ce
aw:
	ff = m.G1
	if ff == 0 {
		goto ax
	}
	ay = cf
ay:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(d == 9) != 0 {
		goto az
	}
aA:
	B = ay
	Z = bd
i:
	fj = m.G1
	if fj == 0 {
		goto aB
	}
	C = Z
aC:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(d == 10) != 0 {
		goto aD
	}
	be = c
aE:
	fo = m.G1
	fp = m.G1
	if fp != 0 {
		goto aF
	}
	aa = base.B2i32(be != 100)
aG:
	if aa != 0 {
		goto aH
	}
	cg = 1
aI:
	if cg == 0 {
		ad = h
		ae = aa
		af = B
		ag = x
		goto j
	}
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(d == 11) != 0 {
		goto aJ
	}
	ab = aa
aK:
	ft = m.G1
	if ft == 0 {
		goto aL
	}
	J = h
	ac = ab
	aD = B
	aE = x
aM:
	fx = m.G1
	if ac != 0 {
		goto aN
	}
	cn = 1
aO:
	if cn != 0 {
		goto aP
	}
aQ:
	f4 = m.G1
	if f4 == 0 {
		goto aR
	}
aS:
	ad = J
	ae = ac
	af = aD
	ag = aE
j:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(d == 13) != 0 {
		goto aT
	}
	aF = ag
aU:
	f9 = m.G1
	if f9 == 0 {
		goto aV
	}
	cv = ad
aW:
	bg = cv
	bh = ae
	aG = af
	E = aF
	aH = C
aX:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(d == 14) != 0 {
		goto aY
	}
	aI = bg
aZ:
	ge = m.G1
	if ge == 0 {
		goto a0
	}
	K = bh
a1:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(d == 15) != 0 {
		goto a2
	}
	cx = aI
a3:
	gj = m.G1
	if gj == 0 {
		goto a4
	}
	bi = cx
	cz = K
a5:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(d == 16) != 0 {
		goto a6
	}
k:
	gq = m.G1
	if gq == 0 {
		goto a7
	}
b:
	gr = m.G1
	if gr == 0 {
		goto a8
	}
a9:
	m.StepsLeft = b
	return
q:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 40
	cF = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	cH = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(u)+32))
	cO = *(*int32)(unsafe.Add(a, uint32(u)+36))
	cP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = cG
	bk = cP
	z = cH
	bl = cI
	bm = cJ
	bn = cK
	ah = cL
	bo = cM
	bp = cN
	ai = cO
	goto r
a:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = q
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(y))) = v
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = p
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 40
	m.StepsLeft = b
	return
s:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	d = cW
	goto t
u:
	cY = m.G0
	bq = cY - 16
	m.G0 = bq
	cZ = *(*int32)(unsafe.Add(a, uint32(v)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+20))
	aJ = 0
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	F = br
	aj = base.B2i32(br == aJ)
	aK = aJ
	e = c0
	L = aJ
	A = bq
	goto v
w:
	if aj != 0 {
		ak = aj
		s = aK
		goto e
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(F)+16)))
	bs = 514
	if aL&bs != bs {
		goto ba
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+18)))
	if c2 == 1 {
		c3 = *(*int32)(unsafe.Add(a, uint32(F)+8))
		ak = aL
		s = c3
		goto e
	}
ba:
	bt = 0
	aM = aL & 1
	if aM != 0 {
		ak = aM
		s = bt
		goto e
	}
	aN = aM
	aO = bt
	goto x
y:
	bv = 1
	m.StepsLeft = b - 1
	c5 = Fn2311(m, F, bv)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == bv {
		i = F
		j = z
		k = aN
		l = aO
		n = ah
		o = L
		p = ai
		q = 0
		goto a
	}
	bw = c5
	goto z
A:
	bx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	G = bx
	al = base.B2i32(bx == 0)
	goto B
C:
	if al != 0 {
		ao = al
		ap = ah
		f = L
		goto f
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(G)+16)))
	an = 514
	c9 = base.B2i32(am&an != an)
	if am&an != an {
		aP = c9
		goto l
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(G)+18)))
	bz = base.B2i32(by != 1)
	if by != 1 {
		aP = bz
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ao = am
	ap = bz
	f = da
	goto f
l:
	aQ = am & 1
	if aQ != 0 {
		ao = aQ
		ap = aP
		f = L
		goto f
	}
	aR = aQ
	aS = aP
	goto D
E:
	aT = 1
	m.StepsLeft = b - 1
	dc = Fn2311(m, G, aT)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == aT {
		i = G
		j = z
		k = aR
		l = s
		n = aS
		o = L
		p = ai
		q = aT
		goto a
	}
	bA = dc
	goto F
G:
	aU = 0
	bB = *(*int32)(unsafe.Add(a, uint32(z)+8))
	N = aU
	aV = aU
	H = bB
	aq = base.B2i32(bB == aU)
	goto H
I:
	if aq != 0 {
		w = aV
		g = aq
		goto g
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(H)+16)))
	bC = 514
	if T&bC != bC {
		goto bb
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(H)+18)))
	if dg == 1 {
		dh = *(*int32)(unsafe.Add(a, uint32(H)+8))
		w = dh
		g = T
		goto g
	}
bb:
	bD = 0
	if T&1 != 0 {
		w = bD
		g = T
		goto g
	}
	aW = bD
	aX = T
	goto J
K:
	bE = 1
	m.StepsLeft = b - 1
	dj = Fn2311(m, H, bE)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == bE {
		i = N
		j = z
		k = aW
		l = s
		n = H
		o = f
		p = aX
		q = 2
		goto a
	}
	bF = dj
	goto L
M:
	bG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	I = bG
	ar = base.B2i32(bG == 0)
	goto N
O:
	if ar != 0 {
		h = N
		as = ar
		goto h
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(I)+16)))
	bH = 514
	if aY&bH != bH {
		goto bc
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(I)+18)))
	if dn == 1 {
		do = *(*int32)(unsafe.Add(a, uint32(I)+8))
		h = do
		as = aY
		goto h
	}
bc:
	aZ = aY & 1
	if aZ != 0 {
		h = N
		as = aZ
		goto h
	}
	a0 = aZ
	goto P
Q:
	bI = 1
	m.StepsLeft = b - 1
	dq = Fn2311(m, I, bI)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == bI {
		i = N
		j = I
		k = w
		l = s
		n = a0
		o = f
		p = g
		q = 3
		goto a
	}
	bJ = dq
	goto R
S:
	dt = *(*int32)(unsafe.Add(a, uint32(e)+388))
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(e)+388)) = bK
	a1 = base.B2i32(s == bK)
	r = dt
	goto T
U:
	if a1 != 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	if w == 0 {
		goto b
	}
	dv = base.B2i32(h == 0)
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	a2 = dv
	goto V
W:
	bL = 0
	dx = m.G1
	if dx == 2 {
		goto bd
	}
	a3 = e
	a4 = 25341099
	U = A
	bM = bL
be:
	dG = m.G1
	if dG == 2 {
		goto bf
	}
	bN = bL
bg:
	dN = m.G1
	if dN == 0 {
		goto bh
	}
	a6 = bM
bi:
	dP = m.G1
	bO = 0
	if base.B2i32(dP == bO)|base.B2i32(bN == bO) != 0 {
		goto bj
	}
	bP = U
bk:
	dS = m.G1
	if dS == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d2 = m.G1
	if d2 == 1 {
		i = h
		j = a2
		k = w
		l = s
		n = r
		o = f
		p = g
		q = 4
		goto a
	}
	c = bQ
	goto X
bd:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 16
	dB = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(at)))
	dD = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(at)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(at)+12))
	a3 = dC
	a4 = dD
	U = dE
	bM = dF
	goto be
bm:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(au))) = a3
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a6
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 16
	bQ = 0
	goto m
bf:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bN = dM
	goto bg
bh:
	dO = m.G0
	a5 = dO - 16
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = U
	a6 = a5
	goto bi
bj:
	m.StepsLeft = b - 1
	dQ = Fn2380(m, a3, a4, U)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto bm
	}
	bP = dQ
	goto bk
bl:
	m.G0 = a6 + 16
	bQ = bP
	goto m
Y:
	bR = d3
	goto Z
aa:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(d == 5) != 0 {
		goto bn
	}
bo:
	eN = m.G1
	if eN == 0 {
		goto b
	}
	goto ab
bn:
	bS = 0
	d5 = m.G1
	if d5 == 2 {
		goto bp
	}
	O = v
	a7 = bS
bq:
	ec = m.G1
	if ec == 2 {
		goto br
	}
	a8 = bS
bs:
	ej = m.G1
	ek = m.G1
	if ek != 0 {
		goto bt
	}
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+17)))
	V = bU
	bV = base.B2i32(el&144 == 0)
bu:
	if bV != 0 {
		goto bv
	}
	bW = 1
bw:
	if bW != 0 {
		goto bx
	}
by:
	eq = m.G1
	if eq == 0 {
		goto bz
	}
bA:
	a9 = V
bB:
	es = m.G1
	if es == 0 {
		goto bC
	}
	t = O
	ba = a9
bD:
	eu = m.G1
	if eu == 0 {
		goto bE
	}
	bb = ba
bF:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(a8 == 1) != 0 {
		goto bG
	}
bH:
	eB = m.G1
	if eB == 0 {
		goto bI
	}
c:
	eM = m.G1
	if eM == 1 {
		i = h
		j = c
		k = w
		l = s
		n = r
		o = f
		p = g
		q = 5
		goto a
	}
	goto bo
bp:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(bT)))
	eb = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	O = ea
	a7 = eb
	goto bq
n:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = b7
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b5
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b6
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 8
	goto c
br:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	a8 = ei
	goto bs
bt:
	V = a7
	bV = a7
	goto bu
bv:
	bW = ej
	goto bw
bx:
	em = m.G1
	bX = 0
	if base.B2i32(em == bX)|base.B2i32(a8 == bX) != 0 {
		goto bJ
	}
bK:
	eo = m.G1
	if eo == 0 {
		goto bL
	}
	goto by
bJ:
	m.StepsLeft = b - 1
	Fn2367(m, V)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		b5 = O
		b6 = V
		b7 = 0
		goto n
	}
	goto bK
bL:
	ep = *(*int32)(unsafe.Add(a, uint32(O)))
	a9 = ep
	goto bB
bz:
	er = 1
	*(*uint16)(unsafe.Add(a, uint32(V)+16)) = uint16(er)
	goto bA
bC:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = 7
	bY = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+83)))
	t = bY
	ba = et
	goto bD
bE:
	if ba != 0 {
		goto c
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(t)+84)))
	if ev != 0 {
		goto c
	}
	ew = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+83)) = uint8(ew)
	ex = *(*int32)(unsafe.Add(a, uint32(t)+220))
	if 0 < ex {
		goto bM
	}
bN:
	bZ = 0
	*(*uint16)(unsafe.Add(a, uint32(t)+332)) = uint16(bZ)
	ey = *(*int32)(unsafe.Add(a, uint32(t)+328))
	*(*int32)(unsafe.Add(a, uint32(t)+328)) = ey + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+288))
	if b0 == bZ {
		goto c
	}
	bb = b0
	goto bF
bM:
	*(*int32)(unsafe.Add(a, uint32(t)+320)) = 1
	goto bN
bG:
	m.StepsLeft = b - 1
	Fn2362(m, bb, 25167818, 0)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	eA = m.G1
	if eA == b1 {
		b5 = t
		b6 = bb
		b7 = b1
		goto n
	}
	goto bH
bI:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+288))
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = 7
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+164))
	if b3 == 0 {
		goto c
	}
	W = b3
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 7
	eC = *(*int32)(unsafe.Add(a, uint32(W)+40))
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = eC + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(W)+164))
	if b4 != 0 {
		W = b4
		goto bO
	}
	goto c
ac:
	av = s
	goto ad
ae:
	b9 = 0
	m.StepsLeft = b - 1
	eQ = Fn2349(m, e, c, -1, 128, b9, av, b9)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		i = h
		j = c
		k = w
		l = av
		n = r
		o = f
		p = g
		q = 6
		goto a
	}
	x = eQ
	goto af
ag:
	eT = *(*int32)(unsafe.Add(a, uint32(e)+380))
	X = base.B2i32(uint32(eT) <= uint32(c))
	goto ah
ai:
	if X != 0 {
		goto bP
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(eV) <= uint32(c) {
		goto bQ
	}
	eX = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if !(uint32(c) < uint32(eX)) {
		eY = *(*int32)(unsafe.Add(a, uint32(e)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = eY
		*(*int32)(unsafe.Add(a, uint32(e)+360)) = c
		B = X
		Z = f
		goto i
	}
bP:
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+552))
	Y = base.B2i32(eZ == 0)
	goto aj
bQ:
	eW = *(*int32)(unsafe.Add(a, uint32(e)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = eW
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = c
	B = X
	Z = f
	goto i
ak:
	ca = e0
	goto al
am:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(d == 7) != 0 {
		goto bR
	}
bS:
	e3 = m.G1
	if e3 == 0 {
		B = Y
		Z = f
		goto i
	}
	goto an
bR:
	m.StepsLeft = b - 1
	Fn2290(m, e, c)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		i = h
		j = c
		k = Y
		l = x
		n = r
		o = f
		p = g
		q = 7
		goto a
	}
	goto bS
ao:
	e5 = *(*int32)(unsafe.Add(a, _consts[14]))
	aw = base.B2i32(e5 == 0)
	goto ap
aq:
	if aw != 0 {
		cf = aw
		bd = f
		goto aw
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[15]))
	ax = e7
	goto ar
as:
	m.StepsLeft = b - 1
	e9 = m.T0[ax].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		i = h
		j = c
		k = ax
		l = x
		n = r
		o = f
		p = g
		q = 8
		goto a
	}
	bc = e9
	goto at
au:
	fc = 28492568
	cb = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = cb - bc
	fd = 28492604
	fe = *(*int32)(unsafe.Add(a, _consts[17]))
	cc = fe - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = cc
	cd = cc
	ce = cb
	goto av
ax:
	fg = *(*int32)(unsafe.Add(a, _consts[18]))
	ay = fg
	goto ay
az:
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		i = h
		j = c
		k = ay
		l = x
		n = r
		o = bd
		p = g
		q = 9
		goto a
	}
	goto aA
aB:
	if x != 0 {
		bg = h
		bh = c
		aG = B
		E = x
		aH = Z
		goto aX
	}
	fk = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = fk
	goto aC
aD:
	m.StepsLeft = b - 1
	fm = Fn2350(m, C)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		i = h
		j = c
		k = B
		l = x
		n = r
		o = C
		p = g
		q = 10
		goto a
	}
	be = fm
	goto aE
aF:
	aa = be
	goto aG
aH:
	cg = fo
	goto aI
aJ:
	m.StepsLeft = b - 1
	fr = Fn2372(m, C, 0)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		i = h
		j = aa
		k = B
		l = x
		n = r
		o = C
		p = g
		q = 11
		goto a
	}
	ab = fr
	goto aK
aL:
	fu = base.B2i32(ab == 0)
	if ab == 0 {
		ck = B
		cl = fu
		goto o
	}
	az = h
	aA = ab
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if aB == aC {
		goto bU
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[19]))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[19]))))
	fv = base.B2i32(ch != ci)
	if ch != ci {
		ck = aB
		cl = fv
		goto o
	}
bV:
	cj = 1
	az = az + cj
	aA = aA + cj
	goto bT
o:
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+17)))
	J = cm
	ac = base.B2i32(fw&144 == 0)
	aD = ck
	aE = cl
	goto aM
bU:
	if aC != 0 {
		goto bV
	}
	ad = az
	ae = aA
	af = aB
	ag = aC
	goto j
aN:
	cn = fx
	goto aO
aP:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(d == 12) != 0 {
		goto bW
	}
bX:
	f3 = m.G1
	if f3 == 0 {
		ad = J
		ae = ac
		af = aD
		ag = aE
		goto j
	}
	goto aQ
bW:
	co = 0
	fz = m.G1
	if fz == 2 {
		goto bY
	}
	P = J
	bj = 1
bZ:
	fF = m.G1
	if fF == 2 {
		goto b0
	}
	cq = co
b1:
	fM = m.G1
	fN = m.G1
	if fN != 0 {
		goto b2
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(P)+17)))
	cr = base.B2i32(fO&144 == 0)
b3:
	if cr != 0 {
		goto b4
	}
	cs = 1
b5:
	bf = 0
	fP = m.G1
	if base.B2i32(fP == bf)|base.B2i32(cq == bf) != 0 {
		goto b6
	}
	ct = bf
b7:
	if ct != 0 {
		goto b8
	}
b9:
	fR = m.G1
	if fR == 0 {
		goto ca
	}
p:
	f2 = m.G1
	if f2 == 1 {
		i = J
		j = ac
		k = aD
		l = aE
		n = r
		o = C
		p = g
		q = 12
		goto a
	}
	goto bX
bY:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 12
	fD = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(cp)))
	gB = *(*int64)(unsafe.Add(a, uint32(cp)+4))
	P = fE
	bj = gB
	goto bZ
cb:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = P
	*(*int64)(unsafe.Add(a, uint32(cu)+4)) = bj
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 12
	goto p
b0:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	cq = fL
	goto b1
b2:
	cr = co
	goto b3
b4:
	cs = fM
	goto b5
b6:
	ct = cs
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn2367(m, P)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto cb
	}
	goto b9
ca:
	fS = 4
	*(*uint16)(unsafe.Add(a, uint32(P)+16)) = uint16(fS)
	*(*int64)(unsafe.Add(a, uint32(P))) = bj
	goto p
aR:
	f5 = 4
	*(*uint16)(unsafe.Add(a, uint32(J)+16)) = uint16(f5)
	*(*int64)(unsafe.Add(a, uint32(J))) = 1
	goto aS
aT:
	m.StepsLeft = b - 1
	f7 = Fn2356(m, C)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		i = ad
		j = ae
		k = af
		l = ag
		n = r
		o = C
		p = g
		q = 13
		goto a
	}
	aF = f7
	goto aU
aV:
	ga = base.B2i32(aF == 0)
	if aF == 0 {
		goto k
	}
	cv = ga
	goto aW
aY:
	m.StepsLeft = b - 1
	gc = Fn2373(m, e)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		i = bg
		j = bh
		k = aG
		l = E
		n = r
		o = aH
		p = g
		q = 14
		goto a
	}
	aI = gc
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = 1
	gf = *(*int32)(unsafe.Add(a, uint32(v)))
	K = gf
	goto a1
a2:
	cw = 1
	m.StepsLeft = b - 1
	gh = Fn2366(m, K, aI, -1, cw, -1)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == cw {
		i = aI
		j = K
		k = aG
		l = E
		n = r
		o = aH
		p = g
		q = 15
		goto a
	}
	cx = gh
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = E
	gk = *(*int32)(unsafe.Add(a, uint32(v)))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+16)))
	if gl&1 == 0 {
		goto k
	}
	switch E - 100 {
	case 0:
		goto cc
	case 1:
		goto cd
	default:
	}
	if E == 516 {
		R = 25317892
		S = K
		goto d
	}
	cy = 25213596
	Q = E & 255
	if 28 < uint32(Q) {
		R = cy
		S = Q
		goto d
	}
	if int32(1)<<(uint(Q)%32)&21037060 != 0 {
		R = cy
		S = Q
		goto d
	}
	gm = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[20])))
	R = gm
	S = Q
d:
	bi = R
	cz = S
	goto a5
cd:
	R = 25271930
	S = K
	goto d
cc:
	R = 25271908
	S = K
	goto d
a6:
	cA = 1
	m.StepsLeft = b - 1
	Fn2451(m, v, bi, -1, cA, 0)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == cA {
		i = bi
		j = cz
		k = aG
		l = E
		n = r
		o = aH
		p = g
		q = 16
		goto a
	}
	goto k
a7:
	*(*int32)(unsafe.Add(a, uint32(e)+388)) = r
	goto b
a8:
	m.G0 = A + 16
	goto a9
}
func Fn4176(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, eP, eQ, eR, eS, eT, z, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var e3, e4, e5, e6, am, af, aF, cz, cA, bG, aG, cB, g, k, d, e int32
	var f, e7, e8, e9, fa, fb, fc, fd, j, fe, ff, aZ, E, aH, G, fg int32
	var fh, cC, fi, fj, cD, h, fk, fl, cE, bH, cF, fm, fn, a0, fo, cG int32
	var fp, bI, cH, fq, cI, fr, fs, a1, ft, cJ, aI, aJ, fu, cK, fv, fw int32
	var fx, fy, fz, an, fA, fB, fC, fD, fE, fF, a2, bJ, bK, bL, bM, cL int32
	var fG, fH, fI, fJ, fK, fL, fM, cM, fN, fO, bN, fP, cN, fQ, fR, cO int32
	var fS, fT, fU, fV, fW, fX, fY, ao, fZ, f0, f1, cP, cQ, f2, bO, f3 int32
	var c, cR, aK, f4, a3, f5, bP, cS, a4, O, I, f6, f7, aL, ap, f8 int32
	var cT, f9, a5, ga, gb, gc, gd, ge, aq, gf, gg, gh, gi, gj, gk, ar int32
	var a6, a7, cU, cV, cW, gl, gm, gn, gp, gq, gr, gs, bQ, gt, gu, a8 int32
	var cX, cY, gv, gw, gx, a9, aM, bR, gy, cZ, c0, gz, gA, P, gB, gC int32
	var c1, as, bS, ba, bT, gD, c2, c3, c4, c5, gE, c6, c7, c8, c9, da int32
	var gF, db, gG, gH, dc, dd, de, df, dg, gI, gJ, gK, gL, gM, gN, at int32
	var gO, gP, gQ, dh, gR, bb, gS, gT, gU, bU, gV, bc, gW, di, ag, gX int32
	var bV, gY, gZ, g0, g1, g2, au, g3, g4, g5, g6, g7, g8, bW, bd, be int32
	var bf, dj, dk, g9, ha, hb, hc, hd, he, hf, bX, hg, hh, bY, dl, hi int32
	var hj, hk, bg, bh, bZ, hl, dm, dn, hm, hn, Q, ho, hp, do, bi, bj int32
	var b0, hq, dp, dq, dr, hr, ds, dt, du, dv, hs, dw, ht, hu, dx, dy int32
	var dz, dA, hv, hw, hx, hy, hz, hA, av, hB, hC, hD, dB, hE, ah, hF int32
	var dC, dD, aw, ax, hG, hH, hI, aN, hJ, hK, hL, hM, b1, hN, dE, dF int32
	var dG, dH, dI, hO, dJ, dK, dL, ai, J, K, ay, R, b2, dM, hP, bk int32
	var hQ, hR, b3, dN, b4, aO, aP, hS, dO, hT, hU, bl, hV, hW, hX, dP int32
	var hY, hZ, b5, az, aA, aQ, i, A, aB, h0, bm, h1, dQ, dR, bn, bo int32
	var h2, aR, h3, h4, h5, h6, h7, aj, h8, h9, ia, ib, ic, id, ie, b6 int32
	var aS, b7, dS, dT, bp, bq, ig, ih, ii, ij, ik, il, im, br, in, io int32
	var dU, bs, bt, ip, iq, bu, ir, dV, dW, is, it, aT, iu, dX, bv, iv int32
	var dY, iw, dZ, ix, ak, iy, d0, iz, d1, b8, b9, iA, iB, iC, ca, iD int32
	var cb, cc, cd, ce, cf, iE, iF, iG, iH, iI, iJ, al, iK, iL, iM, d2 int32
	var iN, d3, iO, iP, d4, d5, aU, cg, F, iQ, iR, d6, ch, bw, iS, d7 int32
	var iT, iU, aC, iV, d8, d9, S, aV, aW, aX, B, L, ci, ea, iW, cj int32
	var eb, ec, ck, ed, ee, ef, cl, eg, eh, H, ei, ej, ek, cm, cn, bx int32
	var co, T, iX, el, em, aD, aE, cp, iY, iZ, i0, i1, by, i2, bz, en int32
	var i3, i4, bA, i5, i6, i7, bB, bC, cq, cr, i8, eo, ep, aY, eq, bD int32
	var i9, bE, er, cs, es, et, eu, ev, ja, ct, jb, cu, ew, jc, ex, jd int32
	var je, N, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, jf, ey, ez int32
	var eA, eB, eC, cv, eD, eE, eF, eG, eH, eI, jg, eJ, jh, ji, jj, jk int32
	var jl, eK, jm, jn, cw, eL, jo, jp, jq, jr, js, jt, ju, eM, jv, jw int32
	var bF, jx, cx, cy, jy, eN, jz, jA, jB, jC, jD, jE, jF, jG, eO, jH int32
	var jI, jJ, jK, jL, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, jM, jN, jO, jP, jQ, jR, C, jS, jT, jU int32
	D = 0
	eP = m.G1
	if eP == 2 {
		goto o
	}
	am = l0
	af = l1
	aF = D
	cz = D
	cA = D
	bG = D
	aG = D
	cB = D
	g = D
	k = D
	d = D
	e = D
	f = D
p:
	e7 = m.G1
	if e7 == 2 {
		goto q
	}
	j = D
r:
	fe = m.G1
	if fe == 0 {
		goto s
	}
	E = cz
	aH = cA
	G = cB
t:
	fg = m.G1
	if fg|aH != 0 {
		goto u
	}
	h = af >> 1
v:
	fk = m.G1
	if fk == 0 {
		goto w
	}
	a0 = af
x:
	fo = m.G1
	if fo == 0 {
		goto y
	}
	aI = a0
	aJ = aH
z:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(j == 1) != 0 {
		goto A
	}
	bO = am
B:
	f3 = m.G1
	if f3 == 0 {
		N = bO
		U = aI
		V = aF
		W = E
		X = aJ
		Y = h
		Z = aG
		aa = g
		ab = k
		ac = d
		ad = e
		ae = f
		goto b
	}
	c = bO
	cR = aI
	aK = aJ
C:
	f4 = m.G1
	if f4 == 0 {
		goto D
	}
	a4 = cR
	O = aF
	I = aG
E:
	f6 = m.G1
	if f6 == 0 {
		goto F
	}
	aL = a4
	ap = aK
G:
	f8 = m.G1
	if ap != 0 {
		goto H
	}
	cT = 1
I:
	if cT != 0 {
		goto J
	}
	bc = aL
K:
	gW = m.G1
	if gW == 0 {
		goto L
	}
	ag = ap
M:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(j == 4) != 0 {
		goto N
	}
	ah = bc
O:
	hF = m.G1
	if hF == 0 {
		goto P
	}
	aw = O
	ax = E
Q:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(j == 5) != 0 {
		goto R
	}
	aN = I
S:
	hJ = m.G1
	if hJ == 0 {
		goto T
	}
U:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(j == 6) != 0 {
		goto V
	}
	b1 = ah
W:
	hN = m.G1
	if hN == 0 {
		N = c
		U = b1
		V = aw
		W = ax
		X = ag
		Y = h
		Z = aN
		aa = g
		ab = k
		ac = d
		ad = e
		ae = f
		goto b
	}
	dE = b1
	dF = aw
	dG = ax
	dH = ag
	dI = aN
X:
	hO = m.G1
	if hO == 0 {
		goto Y
	}
	dK = dE
	dL = dG
	ai = dH
	J = h
Z:
	K = dK
	ay = dF
	R = dL
	b2 = dI
	dM = k
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = m.G1
	if hP == 0 {
		goto ab
	}
	b4 = ay
	aO = b2
	aP = dM
ac:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(j == 7) != 0 {
		goto ad
	}
	bl = b4
ae:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(j == 8) != 0 {
		goto af
	}
	dP = bl
ag:
	hY = m.G1
	if hY == 0 {
		goto ah
	}
	b5 = K
	az = dP
	aA = R
	aQ = ai
	i = J
	A = aO
	aB = aP
ai:
	h0 = m.G1
	if h0 == 0 {
		goto aj
	}
	bm = b5
ak:
	h1 = m.G1
	if h1 == 0 {
		goto al
	}
	bn = bm
	bo = aQ
am:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(j == 9) != 0 {
		goto an
	}
	d3 = g
ao:
	iO = m.G1
	if iO == 0 {
		goto ap
	}
	d4 = az
aq:
	d5 = bn
	aU = d4
	cg = bo
	F = d3
ar:
	iQ = m.G1
	if iQ == 0 {
		goto as
	}
	ch = d5
	bw = aA
at:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(j == 10) != 0 {
		goto au
	}
	aC = d
av:
	iV = m.G1
	if iV == 0 {
		goto aw
	}
	d9 = aU
	S = aB
	aV = e
	aW = f
ax:
	aX = c
	B = ch
	L = d9
	ci = bw
	ea = cg
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iW = m.G1
	if iW == 0 {
		goto az
	}
	bx = L
	co = ci
	T = ea
aA:
	iX = m.G1
	if iX == 0 {
		goto aB
	}
	em = bx
	aD = co
aC:
	aE = B
	cp = em
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = m.G1
	if iY == 0 {
		goto aE
	}
aF:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(j == 11) != 0 {
		goto aG
	}
	by = cp
aH:
	i2 = m.G1
	if i2 == 0 {
		goto aI
	}
aJ:
	i3 = m.G1
	if i3 == 0 {
		goto aK
	}
	bA = aX
aL:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(j == 12) != 0 {
		goto aM
	}
aN:
	i7 = m.G1
	if i7 == 0 {
		goto aO
	}
	bB = bA
	bC = aE
	cq = by
	cr = aD
f:
	i8 = m.G1
	if i8 == 0 {
		goto aP
	}
	es = bC
	et = cq
	eu = cr
	ev = T
aQ:
	ja = m.G1
	if ja == 0 {
		goto aR
	}
aS:
	N = bB
	U = es
	V = et
	W = eu
	X = ev
	Y = i
	Z = A
	aa = F
	ab = S
	ac = aC
	ad = aV
	ae = aW
b:
	jf = m.G1
	if jf == 0 {
		goto aT
	}
	ey = N
	ez = U
	eA = V
	eB = W
	eC = X
	cv = Y
	eD = Z
	eE = aa
	eF = ab
	eG = ac
	eH = ad
	eI = ae
aU:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(j == 13) != 0 {
		goto aV
	}
aW:
	jL = m.G1
	if jL == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 52
	eT = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(z)))
	eV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eY = *(*int32)(unsafe.Add(a, uint32(z)+20))
	eZ = *(*int32)(unsafe.Add(a, uint32(z)+24))
	e0 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	e1 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	e2 = *(*int32)(unsafe.Add(a, uint32(z)+36))
	e3 = *(*int32)(unsafe.Add(a, uint32(z)+40))
	e4 = *(*int32)(unsafe.Add(a, uint32(z)+44))
	e5 = *(*int32)(unsafe.Add(a, uint32(z)+48))
	e6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	am = eU
	af = e6
	aF = eV
	cz = eW
	cA = eX
	bG = eY
	aG = e0
	cB = eZ
	g = e1
	k = e2
	d = e3
	e = e4
	f = e5
	goto p
a:
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = y
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 4
	jR = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(C))) = l
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = x
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 52
	m.StepsLeft = b
	return 0
q:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	j = fd
	goto r
s:
	ff = m.G0
	aZ = ff - 16
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = af
	E = aZ
	aH = base.B2i32(af&1 == 0)
	G = aZ
	goto t
u:
	fh = m.G1
	cC = 0
	if base.B2i32(fh == cC)|base.B2i32(j == cC) != 0 {
		goto aY
	}
	cD = bG
aZ:
	h = cD
	goto v
aY:
	m.StepsLeft = b - 1
	fi = Fn7484(m, af)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		l = am
		n = af
		o = aF
		p = E
		q = aH
		r = bG
		s = aG
		t = g
		u = k
		v = d
		w = e
		x = f
		y = 0
		goto a
	}
	cD = fi
	goto aZ
w:
	fl = m.G0
	cE = 16
	bH = fl - cE
	m.G0 = bH
	m.StepsLeft = b - 1
	cF = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = cF
	fm = *(*int32)(unsafe.Add(a, uint32(cF+8)))
	m.StepsLeft = b - 1
	fn = Fn10862(m, fm)
	a = m.M
	b = m.StepsLeft
	m.G0 = bH + cE
	a0 = base.B2i32(fn != 0)
	goto x
y:
	if a0 != 0 {
		c = am
		cR = a0
		aK = aH
		goto C
	}
	cG = 8
	fp = m.G0
	bI = fp - 16
	m.G0 = bI
	m.StepsLeft = b - 1
	cH = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = cH
	fq = *(*int32)(unsafe.Add(a, uint32(cH+cG)))
	m.StepsLeft = b - 1
	cI = Fn10886(m, fq)
	a = m.M
	b = m.StepsLeft
	if cI != 0 {
		goto a0
	}
	a1 = 0
a1:
	m.G0 = bI + 16
	if a1&1 != 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	ft = Fn10035(m, a1)
	a = m.M
	b = m.StepsLeft
	cJ = ft
a3:
	aI = cJ
	aJ = G + cG
	goto z
a0:
	fr = *(*int32)(unsafe.Add(a, uint32(cI+8)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr+32)))
	a1 = fs
	goto a1
a2:
	cJ = a1<<8 | 14
	goto a3
A:
	cK = 0
	fv = m.G1
	if fv == 2 {
		goto a4
	}
	a2 = am
	bJ = aI
	bK = 1
	bL = aJ
	bM = 2066
	cL = cK
a5:
	fG = m.G1
	if fG == 2 {
		goto a6
	}
	cM = cK
a7:
	fN = m.G1
	if fN == 0 {
		goto a8
	}
	bN = cL
a9:
	fP = m.G1
	cN = 0
	if base.B2i32(fP == cN)|base.B2i32(cM == cN) != 0 {
		goto ba
	}
	cO = a2
bb:
	fS = m.G1
	if fS == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cQ = 1
	f2 = m.G1
	if f2 == cQ {
		l = am
		n = aI
		o = aF
		p = E
		q = aJ
		r = h
		s = aG
		t = g
		u = k
		v = d
		w = e
		x = f
		y = cQ
		goto a
	}
	bO = cP
	goto B
a4:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 24
	fz = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(an)))
	fB = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(an)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(an)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(an)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(an)+20))
	a2 = fA
	bJ = fB
	bK = fC
	bL = fD
	bM = fE
	cL = fF
	goto a5
bd:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = a2
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = bN
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 24
	cP = 0
	goto g
a6:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	cM = fM
	goto a7
a8:
	m.StepsLeft = b - 1
	fO = Fn5310(m)
	a = m.M
	b = m.StepsLeft
	bN = fO
	goto a9
ba:
	m.StepsLeft = b - 1
	fQ = Fn4933(m, a2, bJ, bK, bL, bM, bN)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		goto bd
	}
	cO = fQ
	goto bb
bc:
	cP = cO
	goto g
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3&8192 != 0 {
		goto be
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bP = f5
bf:
	cS = base.B2i32(h < 0)
	if h < 0 {
		N = c
		U = cS
		V = a3
		W = E
		X = aK
		Y = h
		Z = bP
		aa = g
		ab = k
		ac = d
		ad = e
		ae = f
		goto b
	}
	a4 = cS
	O = a3
	I = bP
	goto E
be:
	bP = int32(uint32(a3)>>15) & 127
	goto bf
F:
	switch h {
	case 0:
	case 1:
		dE = a4
		dF = O
		dG = E
		dH = aK
		dI = I
		goto X
	default:
		b5 = a4
		az = O
		aA = E
		aQ = aK
		i = h
		A = I
		aB = k
		goto ai
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = f7
	ap = 0
	goto G
H:
	cT = f8
	goto I
J:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(j == 2) != 0 {
		goto bg
	}
	bb = aL
bh:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(j == 3) != 0 {
		goto bi
	}
	bU = bb
bj:
	gV = m.G1
	if gV == 0 {
		N = c
		U = bU
		V = O
		W = E
		X = ap
		Y = h
		Z = I
		aa = g
		ab = k
		ac = d
		ad = e
		ae = f
		goto b
	}
	bc = bU
	goto K
bg:
	a5 = 0
	ga = m.G1
	if ga == 2 {
		goto bk
	}
	ar = aL
	a6 = 8199
	a7 = 24
	cU = a5
	cV = a5
	cW = a5
bl:
	gl = m.G1
	if gl == 2 {
		goto bm
	}
	bQ = a5
bn:
	gt = m.G1
	if gt == 0 {
		goto bo
	}
	a9 = cU
	aM = cV
	bR = cW
bp:
	gy = m.G1
	cZ = 0
	if base.B2i32(gy == cZ)|base.B2i32(bQ == cZ) != 0 {
		goto bq
	}
	P = a7
br:
	gB = m.G1
	gC = m.G1
	if gC != 0 {
		goto bs
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if P&3 != 0 {
		bS = ar
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if as&31 != 26 {
		bS = as
		goto c
	}
	if as&127002 == 53274 {
		bS = as
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = as & -131078
	c3 = as
	c4 = c1
	c5 = aM
bt:
	gE = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	c6 = c3
	c7 = c4
	c8 = c5
	c9 = base.B2i32(gE&64 == 0)
bu:
	if c9 != 0 {
		goto bv
	}
	da = 1
bw:
	if da != 0 {
		goto bx
	}
by:
	gH = m.G1
	if gH == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gR = m.G1
	if gR == 1 {
		l = c
		n = aL
		o = O
		p = E
		q = ap
		r = h
		s = I
		t = g
		u = k
		v = d
		w = e
		x = f
		y = 2
		goto a
	}
	bb = dh
	goto bh
bk:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 24
	ge = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(aq)))
	gg = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	gj = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	gk = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = gf
	a6 = gk
	a7 = gg
	cU = gh
	cV = gi
	cW = gj
	goto bl
i:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = dg
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(at))) = dc
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = de
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = df
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = bR
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 24
	dh = 0
	goto h
bm:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	bQ = gs
	goto bn
bo:
	gu = m.G0
	a8 = gu - 16
	m.G0 = a8
	m.StepsLeft = b - 1
	cX = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = cX
	cY = 12
	gv = *(*int32)(unsafe.Add(a, uint32(cX+28)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv+cY)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw+328)))
	a9 = a8
	aM = gx
	bR = a8 + cY
	goto bp
bq:
	c0 = 1
	m.StepsLeft = b - 1
	gz = Fn5662(m, aM, ar, a6, c0, a7, bR)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == c0 {
		dc = ar
		dd = a6
		de = a7
		df = aM
		dg = 0
		goto i
	}
	P = gz
	goto br
bs:
	c6 = ar
	c7 = a6
	c8 = aM
	c9 = ar
	goto bu
c:
	ba = int32(uint32(c1-12) >> 2)
	bT = 127
	gD = base.B2i32(uint32(ba) < uint32(bT))
	if uint32(ba) < uint32(bT) {
		goto bA
	}
	c2 = bT
bB:
	*(*int32)(unsafe.Add(a, uint32(P+8))) = c2<<19 | 1610612736
	c3 = bS
	c4 = ba
	c5 = gD
	goto bt
bA:
	c2 = ba
	goto bB
bv:
	da = gB
	goto bw
bx:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(bQ == 1) != 0 {
		goto bC
	}
bD:
	goto by
bC:
	m.StepsLeft = b - 1
	Fn5663(m, P)
	a = m.M
	b = m.StepsLeft
	db = 1
	gG = m.G1
	if gG == db {
		dc = c6
		dd = c7
		de = P
		df = c8
		dg = db
		goto i
	}
	goto bD
bz:
	m.G0 = a9 + 16
	dh = P
	goto h
bi:
	m.StepsLeft = b - 1
	gT = Fn11114(m, bb)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		l = c
		n = bb
		o = O
		p = E
		q = ap
		r = h
		s = I
		t = g
		u = k
		v = d
		w = e
		x = f
		y = 3
		goto a
	}
	bU = gT
	goto bj
L:
	di = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = di
	ag = di
	goto M
N:
	bV = 0
	gY = m.G1
	if gY == 2 {
		goto bE
	}
	bW = ag
	bd = bc
	be = 7
	bf = 24
	dj = bV
	dk = bV
bF:
	g9 = m.G1
	if g9 == 2 {
		goto bG
	}
	bX = bV
bH:
	hg = m.G1
	if hg == 0 {
		goto bI
	}
	bg = bW
	bh = dj
	bZ = dk
bJ:
	hl = m.G1
	dm = 0
	if base.B2i32(hl == dm)|base.B2i32(bX == dm) != 0 {
		goto bK
	}
	Q = bg
bL:
	ho = m.G1
	hp = m.G1
	if hp != 0 {
		goto bM
	}
	do = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if Q&3 != 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bi&31 != 26 {
		goto d
	}
	if bi&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bi & -131078
	dq = bi
	dr = do
bN:
	hr = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	ds = dq
	dt = dr
	du = base.B2i32(hr&64 == 0)
bO:
	if du != 0 {
		goto bP
	}
	dv = 1
bQ:
	if dv != 0 {
		goto bR
	}
bS:
	hu = m.G1
	if hu == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hE = m.G1
	if hE == 1 {
		l = c
		n = bc
		o = O
		p = E
		q = ag
		r = h
		s = I
		t = g
		u = k
		v = d
		w = e
		x = f
		y = 4
		goto a
	}
	ah = dB
	goto O
bE:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 24
	g2 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(au)))
	g4 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(au)+16))
	g7 = *(*int32)(unsafe.Add(a, uint32(au)+20))
	g8 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bW = g3
	bd = g8
	be = g4
	bf = g5
	dj = g6
	dk = g7
	goto bF
k:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = dA
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(av))) = dx
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = bZ
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 24
	dB = 0
	goto j
bG:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	bX = hf
	goto bH
bI:
	hh = m.G0
	bY = hh - 16
	m.G0 = bY
	dl = 12
	hi = *(*int32)(unsafe.Add(a, uint32(bW+28)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi+dl)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj+328)))
	bg = hk
	bh = bY
	bZ = bY + dl
	goto bJ
bK:
	dn = 1
	m.StepsLeft = b - 1
	hm = Fn5662(m, bg, bd, be, dn, bf, bZ)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == dn {
		dx = bg
		dy = be
		dz = bf
		dA = 0
		goto k
	}
	Q = hm
	goto bL
bM:
	ds = be
	dt = bf
	du = bd
	goto bO
d:
	bj = int32(uint32(do-12) >> 2)
	b0 = 127
	hq = base.B2i32(uint32(bj) < uint32(b0))
	if uint32(bj) < uint32(b0) {
		goto bU
	}
	dp = b0
bV:
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = dp<<19 | 1610612736
	dq = hq
	dr = bj
	goto bN
bU:
	dp = bj
	goto bV
bP:
	dv = ho
	goto bQ
bR:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(bX == 1) != 0 {
		goto bW
	}
bX:
	goto bS
bW:
	m.StepsLeft = b - 1
	Fn5663(m, Q)
	a = m.M
	b = m.StepsLeft
	dw = 1
	ht = m.G1
	if ht == dw {
		dx = Q
		dy = ds
		dz = dt
		dA = dw
		goto k
	}
	goto bX
bT:
	m.G0 = bh + 16
	dB = Q
	goto j
P:
	dC = ah + 20
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = ah + 12
	*(*int64)(unsafe.Add(a, uint32(dD))) = 0
	aw = dD
	ax = dC
	goto Q
R:
	m.StepsLeft = b - 1
	hH = Fn5762(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		l = c
		n = ah
		o = aw
		p = ax
		q = ag
		r = h
		s = I
		t = g
		u = k
		v = d
		w = e
		x = f
		y = 5
		goto a
	}
	aN = hH
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	*(*int32)(unsafe.Add(a, uint32(ax))) = aN
	goto U
V:
	m.StepsLeft = b - 1
	hL = Fn11114(m, ah)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		l = c
		n = ah
		o = aw
		p = ax
		q = ag
		r = h
		s = aN
		t = g
		u = k
		v = d
		w = e
		x = f
		y = 6
		goto a
	}
	b1 = hL
	goto W
Y:
	dJ = 0
	dK = dJ
	dL = dJ
	ai = c + 20
	J = c + 12
	goto Z
ab:
	bk = ay & 8192
	if bk == 0 {
		goto bY
	}
	if uint32(int32(uint32(ay)>>15)&127) <= uint32(K) {
		N = c
		U = K
		V = ay
		W = R
		X = ai
		Y = J
		Z = J
		aa = g
		ab = bk
		ac = d
		ad = e
		ae = f
		goto b
	}
	b3 = J
bZ:
	dN = *(*int32)(unsafe.Add(a, uint32(R+b3)))
	*(*int32)(unsafe.Add(a, uint32(G))) = dN
	b4 = dN
	aO = b3
	aP = bk
	goto ac
bY:
	hQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if hQ <= K {
		N = c
		U = K
		V = ay
		W = R
		X = ai
		Y = J
		Z = b2
		aa = g
		ab = bk
		ac = d
		ad = e
		ae = f
		goto b
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ai)))
	b3 = hR
	goto bZ
ad:
	dO = 1
	m.StepsLeft = b - 1
	hT = Fn4028(m, dO, G)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == dO {
		l = c
		n = K
		o = b4
		p = R
		q = ai
		r = J
		s = aO
		t = g
		u = aP
		v = d
		w = e
		x = f
		y = 7
		goto a
	}
	bl = hT
	goto ae
af:
	m.StepsLeft = b - 1
	hW = Fn11114(m, bl)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		l = c
		n = K
		o = bl
		p = R
		q = ai
		r = J
		s = aO
		t = g
		u = aP
		v = d
		w = e
		x = f
		y = 8
		goto a
	}
	dP = hW
	goto ag
ah:
	hZ = *(*int32)(unsafe.Add(a, uint32(c)))
	K = K + 1
	ay = hZ
	R = R + 4
	b2 = aO
	dM = aP
	goto aa
aj:
	if A == 0 {
		N = c
		U = b5
		V = az
		W = aA
		X = aQ
		Y = i
		Z = A
		aa = g
		ab = aB
		ac = d
		ad = e
		ae = f
		goto b
	}
	bm = base.B2i32(255 < uint32(i))
	goto ak
al:
	if bm == 0 {
		goto b0
	}
	if 1073741824 <= uint32(i) {
		ey = c
		ez = bm
		eA = az
		eB = aA
		eC = aQ
		cv = i
		eD = A
		eE = g
		eF = aB
		eG = d
		eH = e
		eI = f
		goto aU
	}
	bn = G + 12
	bo = i << 2
	goto am
b0:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 0
	dQ = (i<<2 + 15) & -16
	dR = aA - dQ
	m.G0 = dR
	d5 = dQ
	aU = az
	cg = aQ
	F = dR
	goto ar
an:
	aR = 0
	h3 = m.G1
	if h3 == 2 {
		goto b1
	}
	b6 = bn
	aS = bo
	b7 = 1
	dS = aR
	dT = aR
	bp = aR
	bq = aR
b2:
	ig = m.G1
	if ig == 2 {
		goto b3
	}
	br = aR
b4:
	in = m.G1
	if in == 0 {
		goto b5
	}
	bs = dS
	bt = dT
b6:
	ip = m.G1
	if ip == 0 {
		goto b7
	}
	bu = b6
b8:
	ir = m.G1
	dV = 0
	if base.B2i32(ir == dV)|base.B2i32(br == dV) != 0 {
		goto b9
	}
ca:
	it = m.G1
	if it == 0 {
		goto cb
	}
	aT = bu
cc:
	iu = m.G1
	if iu == 0 {
		goto cd
	}
	bv = bs
ce:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(br == 1) != 0 {
		goto cf
	}
	ak = bv
cg:
	iy = m.G1
	if iy == 0 {
		goto ch
	}
	b8 = bp
	b9 = bq
ci:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(br == 2) != 0 {
		goto cj
	}
	ca = aT
ck:
	iD = m.G1
	if iD == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	iN = m.G1
	if iN == 1 {
		l = c
		n = bn
		o = az
		p = aA
		q = bo
		r = i
		s = A
		t = g
		u = aB
		v = d
		w = e
		x = f
		y = 9
		goto a
	}
	d3 = d2
	goto ao
b1:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 28
	h7 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(h7)))
	h8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	h9 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	ic = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	id = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	ie = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	b6 = h8
	aS = ie
	b7 = h9
	dS = ia
	dT = ib
	bp = ic
	bq = id
	goto b2
e:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = cf
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(al))) = cb
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = cd
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = ce
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 28
	d2 = 0
	goto l
b3:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 4
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	br = im
	goto b4
b5:
	io = m.G0
	dU = io - 16
	m.G0 = dU
	bs = base.B2i32(0 <= aS)
	bt = dU
	goto b6
b7:
	if bs != 0 {
		aT = b6
		goto cc
	}
	iq = *(*int32)(unsafe.Add(a, _consts[2]))
	bu = iq
	goto b8
b9:
	dW = 0
	m.StepsLeft = b - 1
	Fn5099(m, bu, 25357458, dW)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		cb = bu
		cc = bs
		cd = bp
		ce = bq
		cf = dW
		goto e
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	m.StepsLeft = b - 1
	dX = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = dX
	bv = dX
	goto ce
cf:
	dY = 0
	m.StepsLeft = b - 1
	iw = Fn5661(m, bv, dY, 32794, 1610612736, dY, 16)
	a = m.M
	b = m.StepsLeft
	dZ = 1
	ix = m.G1
	if ix == dZ {
		cb = aT
		cc = bv
		cd = bp
		ce = bq
		cf = dZ
		goto e
	}
	ak = iw
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn5671(m, ak)
	a = m.M
	b = m.StepsLeft
	d0 = ak + 12
	iz = 0
	*(*uint8)(unsafe.Add(a, uint32(d0))) = uint8(iz)
	d1 = ak + 4
	*(*int64)(unsafe.Add(a, uint32(d1))) = 0
	*(*int32)(unsafe.Add(a, uint32(aT))) = ak
	b8 = d0
	b9 = d1
	goto ci
cj:
	m.StepsLeft = b - 1
	iB = Fn5838(m, aS)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		cb = aT
		cc = ak
		cd = b8
		ce = b9
		cf = 2
		goto e
	}
	ca = iB
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = aS
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(b7)
	m.G0 = bt + 16
	d2 = ca
	goto l
ap:
	iP = *(*int32)(unsafe.Add(a, uint32(c)))
	d4 = iP
	goto aq
as:
	if aU&8192 != 0 {
		goto cm
	}
	iR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d6 = iR
cn:
	ch = 0
	bw = d6
	goto at
cm:
	d6 = int32(uint32(aU)>>15) & 127
	goto cn
au:
	d7 = 0
	m.StepsLeft = b - 1
	iT = Fn4058(m, c, d7, d7, bw)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		l = c
		n = ch
		o = aU
		p = bw
		q = cg
		r = i
		s = A
		t = F
		u = aB
		v = d
		w = e
		x = f
		y = 10
		goto a
	}
	aC = iT
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	d8 = 1
	d9 = d8
	S = i - d8
	aV = F - 4
	aW = i - 2
	goto ax
az:
	if S <= L {
		cm = ci
		cn = L
		goto m
	}
	cj = (i + (L ^ -1)) & 7
	eb = 0
	ec = base.B2i32(cj == eb)
	if ec == eb {
		goto co
	}
	cl = L
	eg = ec
cp:
	if uint32(aW-L) < 7 {
		cm = eg
		cn = S
		goto m
	}
	eh = S - cl
	H = F + cl<<2
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = B
	*(*int32)(unsafe.Add(a, uint32(H+28))) = B
	*(*int32)(unsafe.Add(a, uint32(H+24))) = B
	*(*int32)(unsafe.Add(a, uint32(H+20))) = B
	*(*int32)(unsafe.Add(a, uint32(H+16))) = B
	*(*int32)(unsafe.Add(a, uint32(H+12))) = B
	ei = 8
	*(*int32)(unsafe.Add(a, uint32(H+ei))) = B
	*(*int32)(unsafe.Add(a, uint32(H+4))) = B
	ej = H + 32
	ek = eh - ei
	if ek != 0 {
		eh = ek
		H = ej
		goto cq
	}
	cm = ej
	cn = S
m:
	bx = base.B2i32(A <= B)
	co = cm
	T = cn
	goto aA
co:
	ck = F + L<<2
	ed = cj
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = B
	ee = ck + 4
	ef = ed - 1
	if ef != 0 {
		ck = ee
		ed = ef
		goto cr
	}
	cl = L + cj
	eg = ee
	goto cp
aB:
	if bx != 0 {
		bB = aX
		bC = B
		cq = bx
		cr = co
		goto f
	}
	el = T << 2
	em = el
	aD = F + el
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	goto aF
aG:
	m.StepsLeft = b - 1
	i0 = Fn4211(m, aC, i, F)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		l = aX
		n = aE
		o = cp
		p = aD
		q = T
		r = i
		s = A
		t = F
		u = S
		v = aC
		w = aV
		x = aW
		y = 11
		goto a
	}
	by = i0
	goto aH
aI:
	if by == 0 {
		goto aJ
	}
	bz = aE + 1
	en = base.B2i32(A == bz)
	if A == bz {
		bB = aX
		bC = bz
		cq = en
		cr = aD
		goto f
	}
	aE = bz
	cp = en
	goto aD
aK:
	i4 = *(*int32)(unsafe.Add(a, _consts[3]))
	bA = i4
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5099(m, bA, 25290443, 0)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		l = bA
		n = aE
		o = by
		p = aD
		q = T
		r = i
		s = A
		t = F
		u = S
		v = aC
		w = aV
		x = aW
		y = 12
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	eo = bC
	ep = T + 1
	aY = aV + T<<2
	eq = T
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = ep - 1
	if !(0 < bD) {
		es = eo
		et = bD
		eu = aY
		ev = eq
		goto aQ
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	bE = i9 + 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = bE
	er = aY - 4
	cs = base.B2i32(bE < A)
	if cs == 0 {
		eo = bE
		ep = bD
		aY = er
		eq = cs
		goto cs
	}
	aX = bB
	B = bE
	L = bD
	ci = er
	ea = cs
	goto ay
aR:
	ct = G + 12
	jb = *(*int32)(unsafe.Add(a, uint32(ct)))
	if jb == 0 {
		goto n
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(ct))) = ew
	if cu == ew {
		goto n
	}
	jc = *(*int32)(unsafe.Add(a, uint32(cu+8)))
	ex = cu + 4
	jd = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int64)(unsafe.Add(a, uint32(ex))) = 0
	m.StepsLeft = b - 1
	Fn5863(m, jd, jc)
	a = m.M
	b = m.StepsLeft
n:
	je = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aC+4))) = je
	goto aS
aT:
	m.G0 = G + 16
	m.StepsLeft = b
	return N
aV:
	eJ = 0
	jh = m.G1
	if jh == 2 {
		goto ct
	}
	cw = cv
	eL = eJ
cu:
	jo = m.G1
	if jo == 2 {
		goto cv
	}
	eM = eJ
cw:
	jv = m.G1
	if jv == 0 {
		goto cx
	}
	cx = cw
	cy = eL
cy:
	jy = m.G1
	eN = 0
	if base.B2i32(jy == eN)|base.B2i32(eM == eN) != 0 {
		goto cz
	}
cA:
	jA = m.G1
	if jA == 0 {
		goto cB
	}
cC:
	jK = m.G1
	if jK == 1 {
		l = ey
		n = ez
		o = eA
		p = eB
		q = eC
		r = cv
		s = eD
		t = eE
		u = eF
		v = eG
		w = eH
		x = eI
		y = 13
		goto a
	}
	goto aW
ct:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 8
	jl = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(jl)))
	jm = *(*int32)(unsafe.Add(a, uint32(eK)))
	jn = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	cw = jm
	eL = jn
	goto cu
cD:
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = 0
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 4
	jG = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = cx
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = cy
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 8
	goto cC
cv:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 4
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	eM = ju
	goto cw
cx:
	jw = m.G0
	bF = jw - 16
	m.G0 = bF
	*(*int32)(unsafe.Add(a, uint32(bF))) = cw
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = 4
	jx = *(*int32)(unsafe.Add(a, _consts[2]))
	cx = jx
	cy = bF
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn5099(m, cx, 25350631, cy)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		goto cD
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, cV, cW, cX, cY, cZ, n, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, F, f, c, j, g, aH, bA, bB, aI, aJ, W, db, dc, dd int32
	var de, df, dg, dh, l, di, bC, aK, aL, G, dj, bD, dk, dl, dm, aM int32
	var dn, aN, bE, bF, bG, bH, aO, bI, aP, Z, aQ, ai, bJ, bK, bL, bM int32
	var e, i, k, do, dp, dq, aj, dr, ds, bN, dt, d, du, dv, dw, bO int32
	var H, dx, dy, dz, P, dA, dB, dC, bP, dD, aR, aa, aS, dE, dF, dG int32
	var aT, dH, dI, aU, bQ, ak, ab, al, bR, bS, dJ, bT, ac, am, dK, dL int32
	var dM, ad, dN, bU, bV, bW, an, ao, ap, aq, dO, dP, dQ, ar, dR, dS int32
	var dT, I, dU, dV, dW, bX, dX, dY, aV, bY, bZ, b0, b1, b2, as, at int32
	var au, ae, av, aw, dZ, b3, aW, aX, aY, aZ, a0, a1, a2, d0, d1, ax int32
	var d2, d3, d4, b4, b5, b6, b7, ay, b8, b9, a3, d5, ca, cb, cc, cd int32
	var ce, a4, a5, A, a6, B, Q, R, S, d6, a7, a8, cf, cg, d7, T int32
	var az, a9, d8, d9, ea, J, eb, ec, ed, X, aA, ch, ci, K, af, C int32
	var h, U, L, D, N, ee, cj, ef, eg, ag, ba, bb, bc, eh, bd, be int32
	var ck, cl, bf, aB, bg, bh, bi, bj, ei, ej, ek, bk, el, bl, bm, bn int32
	var bo, bp, aC, bq, br, bs, em, cm, en, eo, ep, eq, er, cn, es, et int32
	var bt, co, eu, ev, ew, ex, ey, ez, eA, cp, eB, eC, aD, eD, bu, bv int32
	var eE, cq, eF, eG, eH, eI, eJ, eK, eL, eM, cr, eN, eO, eP, eQ, eR int32
	var cs, ct, cu, cv, aE, cw, cx, cy, cz, eS, cA, cB, cC, cD, cE, ah int32
	var E, cF, cG, cH, cI, eT, bw, eU, eV, aF, cJ, aG, cK, Y, cL, bx int32
	var cM, cN, cO, cP, eW, cQ, cR, cS, cT, by, cU, eX, eY, V, eZ, o int32
	var p, q, r, s, t, u, v, w, x, y, e0, e1, e2, e3, e4, e5 int32
	var z, e6, e7, e8 int32
	var e9, bz int64
	O = 0
	cV = m.G1
	if cV == 2 {
		goto h
	}
	F = l0
	f = l1
	c = l2
	j = l3
	g = l4
	aH = O
	bA = O
	bB = O
	aI = O
	aJ = O
	W = O
i:
	db = m.G1
	if db == 2 {
		goto j
	}
	l = O
k:
	di = m.G1
	if di == 0 {
		goto l
	}
	aL = bA
	G = bB
m:
	dj = m.G1
	bD = 0
	if base.B2i32(dj == bD)|base.B2i32(l == bD) != 0 {
		goto n
	}
o:
	dl = m.G1
	if dl == 0 {
		goto p
	}
	aM = aL
q:
	dn = m.G1
	if dn == 0 {
		goto r
	}
	bM = aH
	e = aM
	i = aI
	k = aJ
s:
	do = m.G1
	if do == 0 {
		goto t
	}
	aj = bM
u:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
	d = aj
w:
	du = m.G1
	if du == 0 {
		goto x
	}
	H = W
y:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(l == 2) != 0 {
		goto z
	}
	P = j
A:
	dA = m.G1
	if dA == 0 {
		goto B
	}
	aa = F
	aS = f
C:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
E:
	dG = m.G1
	if dG == 0 {
		goto F
	}
	ak = aa
	ab = aS
	al = P
	bR = d
	bS = H
G:
	dJ = m.G1
	if dJ == 0 {
		goto H
	}
	ac = bR
	am = bS
I:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(l == 4) != 0 {
		goto J
	}
	ad = al
K:
	dN = m.G1
	if dN == 0 {
		goto L
	}
	bV = ak
M:
	bW = bV
	an = ab
	ao = ad
	ap = ac
	aq = am
N:
	dO = m.G1
	if dO == 0 {
		goto O
	}
	ar = bW
P:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(l == 5) != 0 {
		goto Q
	}
	I = ap
R:
	dU = m.G1
	if dU == 0 {
		goto S
	}
	bZ = ar
	b0 = an
	b1 = ao
	b2 = e
T:
	as = bZ
	at = b0
	au = b1
	ae = I
	av = b2
	aw = aq
U:
	dZ = m.G1
	if dZ == 0 {
		goto V
	}
	b3 = as
	aW = at
	aX = au
	aY = ae
	aZ = av
	a0 = i
	a1 = k
	a2 = aw
W:
	d0 = m.G1
	if d0 == 0 {
		goto X
	}
	ax = b3
Y:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(l == 6) != 0 {
		goto Z
	}
aa:
	d4 = m.G1
	if d4 == 0 {
		goto ab
	}
	b4 = ax
	b5 = aW
	b6 = aX
	b7 = aY
	ay = aZ
	b8 = a0
	b9 = a1
	a3 = a2
ac:
	d5 = m.G1
	if d5 == 0 {
		goto ad
	}
	cc = b4
	cd = b6
	ce = ay
ae:
	a4 = cc
	a5 = b5
	A = cd
	a6 = b7
	B = ce
	Q = b8
	R = b9
	S = a3
e:
	d6 = m.G1
	if d6 == 0 {
		goto af
	}
	T = a4
	az = a5
	a9 = a6
ag:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(l == 7) != 0 {
		goto ah
	}
	J = a9
ai:
	eb = m.G1
	if eb == 0 {
		goto aj
	}
	ch = az
	ci = B
ak:
	K = T
	af = ch
	C = A
	h = J
	U = ci
	L = Q
	D = R
	N = S
c:
	ee = m.G1
	if ee == 0 {
		goto al
	}
	bh = af
	bi = g
	bj = U
am:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(l == 8) != 0 {
		goto an
	}
	bk = h
ao:
	el = m.G1
	if el == 0 {
		V = bk
		goto b
	}
	bl = K
	bm = bh
	bn = C
	bo = bi
	bp = bk
	aC = bj
	bq = L
	br = D
	bs = N
ap:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(l == 9) != 0 {
		goto aq
	}
ar:
	eR = m.G1
	if eR == 0 {
		goto as
	}
	cs = bl
	ct = bm
	cu = bn
	cv = bo
	aE = bp
	cw = aC
	cx = bq
	cy = br
	cz = bs
at:
	eS = m.G1
	if eS == 0 {
		goto au
	}
	cB = cv
av:
	cC = cs
	cD = ct
	cE = cu
	ah = cB
	E = aE
	cF = cw
	cG = cx
	cH = cy
	cI = cz
aw:
	eT = m.G1
	if eT == 0 {
		goto ax
	}
	cR = cC
	cS = cD
	cT = c
	by = cE
	cU = cF
ay:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(l == 10) != 0 {
		goto az
	}
aA:
	V = E
b:
	eZ = m.G1
	if eZ == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 44
	cZ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+36))
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+40))
	da = *(*int32)(unsafe.Add(a, uint32(n)+4))
	F = c0
	f = da
	c = c1
	j = c2
	g = c3
	aH = c4
	bA = c5
	bB = c6
	aI = c7
	aJ = c8
	W = c9
	goto i
a:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = y
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = x
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 44
	m.StepsLeft = b
	return 0
j:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	l = dh
	goto k
l:
	bC = m.G0
	aK = bC - 16
	m.G0 = aK
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 0
	aL = bC
	G = aK
	goto m
n:
	m.StepsLeft = b - 1
	Fn4263(m, f, c, j, g, 2035)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		o = F
		p = f
		q = c
		r = j
		s = g
		t = aH
		u = aL
		v = aI
		w = aJ
		x = W
		y = 0
		goto a
	}
	goto o
p:
	dm = base.I32_div_u_s(int32(536870908), c)
	aM = base.B2i32(uint32(dm) < uint32(f))
	goto q
r:
	if aM == 0 {
		goto aC
	}
	bF = 7
	bG = f & bF
	bH = bG * (j & bF)
	aO = 3
	bI = f*c - (int32(uint32(j)>>(uint(aO)%32))*bG + int32(uint32(f)>>(uint(aO)%32))*j)
	aP = bI << (uint(aO) % 32) & 248
	Z = bH - aP
	aQ = int32(uint32(bI)>>2) & 1073741816
	if uint32(bH) <= uint32(aP) {
		goto aD
	}
	ai = aQ - int32(uint32(Z)>>5)
aE:
	if 2147483647 <= uint32(ai) {
		b3 = F
		aW = f
		aX = j
		aY = Z
		aZ = ai
		a0 = aQ
		a1 = aP
		a2 = W
		goto W
	}
	bJ = Z
	bK = ai
	bL = Z & 31
aF:
	bM = bJ
	e = bK
	i = bL
	k = g & 256
	goto s
aC:
	aN = (c<<3 - j) * f
	bE = aN + 31
	bJ = aN
	bK = int32(uint32(bE) >> 5)
	bL = bE&-32 - aN
	goto aF
aD:
	ai = aQ - int32(uint32(Z+256)>>5) + 8
	goto aE
t:
	if k == 0 {
		goto aG
	}
aH:
	dq = *(*int32)(unsafe.Add(a, _consts[23]))
	aj = dq
	goto u
aG:
	dp = base.B2i32(uint32(e) < 3)
	if uint32(e) < 3 {
		ak = F
		ab = f
		al = j
		bR = dp
		bS = W
		goto G
	}
	goto aH
v:
	m.StepsLeft = b - 1
	ds = Fn4236(m, aj, e, 0)
	a = m.M
	b = m.StepsLeft
	bN = 1
	dt = m.G1
	if dt == bN {
		o = F
		p = f
		q = c
		r = j
		s = g
		t = aj
		u = e
		v = i
		w = k
		x = W
		y = bN
		goto a
	}
	d = ds
	goto w
x:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dv&64 != 0 {
		goto aI
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bO = dw
aJ:
	H = bO
	goto y
aI:
	bO = d + 12
	goto aJ
z:
	m.StepsLeft = b - 1
	dy = Fn4264(m, H, e, F, f, c, j, g, i)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		o = F
		p = f
		q = c
		r = j
		s = g
		t = d
		u = e
		v = i
		w = k
		x = H
		y = 2
		goto a
	}
	P = dy
	goto A
B:
	dB = base.B2i32(P != -2)
	if P != -2 {
		as = dB
		at = f
		au = P
		ae = d
		av = e
		aw = H
		goto U
	}
	dC = base.B2i32(d == 0)
	if d == 0 {
		bW = dC
		an = f
		ao = P
		ap = d
		aq = H
		goto N
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if bP&16384 == 0 {
		goto aK
	}
	aR = int32(uint32(bP)>>15) & 511
aL:
	aa = aR + 1
	aS = aR
	goto C
aK:
	dD = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aR = dD
	goto aL
D:
	m.StepsLeft = b - 1
	Fn4247(m, d, aa)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		o = aa
		p = aS
		q = c
		r = P
		s = g
		t = d
		u = e
		v = i
		w = k
		x = H
		y = 3
		goto a
	}
	goto E
F:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aT&16384 == 0 {
		goto aM
	}
	aU = d + 12
	bQ = int32(uint32(aT)>>15) & 511
aN:
	*(*int32)(unsafe.Add(a, uint32(bQ<<2+aU-4))) = 1
	K = aa
	af = aT
	C = -2
	h = d
	U = aU
	L = i
	D = k
	N = H
	goto c
aM:
	dH = *(*int32)(unsafe.Add(a, uint32(d+16)))
	dI = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aU = dH
	bQ = dI
	goto aN
H:
	bT = G + 8
	ac = bT
	am = bT
	goto I
J:
	m.StepsLeft = b - 1
	dL = Fn4264(m, ac, e, ak, ab, c, al, g, i)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		o = ak
		p = ab
		q = c
		r = al
		s = g
		t = ac
		u = e
		v = i
		w = k
		x = am
		y = 4
		goto a
	}
	ad = dL
	goto K
L:
	bU = base.B2i32(ad != -2)
	if ad != -2 {
		a4 = bU
		a5 = ab
		A = ad
		a6 = ac
		B = e
		Q = i
		R = k
		S = am
		goto e
	}
	bV = bU
	goto M
O:
	dP = base.B2i32(e != 2)
	if e != 2 {
		b4 = dP
		b5 = an
		b6 = ao
		b7 = ap
		ay = e
		b8 = i
		b9 = k
		a3 = aq
		goto ac
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[23]))
	ar = dQ
	goto P
Q:
	m.StepsLeft = b - 1
	dS = Fn4236(m, ar, 3, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		o = ar
		p = an
		q = c
		r = ao
		s = g
		t = ap
		u = e
		v = i
		w = k
		x = aq
		y = 5
		goto a
	}
	I = dS
	goto R
S:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if dV&64 != 0 {
		goto aO
	}
	dW = *(*int32)(unsafe.Add(a, uint32(I+16)))
	bX = dW
aP:
	e9 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(bX))) = e9
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if dX&64 != 0 {
		goto aQ
	}
	dY = *(*int32)(unsafe.Add(a, uint32(I+16)))
	aV = dY
aR:
	bY = aV + 8
	*(*int32)(unsafe.Add(a, uint32(bY))) = 1
	bZ = bY
	b0 = aV
	b1 = -2
	b2 = 3
	goto T
aO:
	bX = I + 12
	goto aP
aQ:
	aV = I + 12
	goto aR
V:
	if ae != 0 {
		K = as
		af = at
		C = au
		h = ae
		U = av
		L = i
		D = k
		N = aw
		goto c
	}
	a4 = as
	a5 = at
	A = au
	a6 = ae
	B = av
	Q = i
	R = k
	S = aw
	goto e
X:
	d1 = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = d1
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5099(m, ax, 25218676, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		o = ax
		p = aW
		q = c
		r = aX
		s = g
		t = aY
		u = aZ
		v = a0
		w = a1
		x = a2
		y = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ca = a3 + ay<<2
	cb = 1
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	cc = ca
	cd = -2
	ce = ay + cb
	goto ae
af:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bz = base.I64_extend_i32_u(a7) | base.I64_extend_i32_u(a8)<<32
	if bz == 0 {
		goto aS
	}
	if A <= 0 {
		goto f
	}
	if 1073741823 < uint64(bz) {
		goto f
	}
	cf = 1
	V = a7<<(uint(cf)%32) | cf
	goto b
aS:
	V = 1
	goto b
f:
	if 0 <= A {
		goto g
	}
	if a8 < 0 {
		goto g
	}
	if !(1073741824 < bz) {
		cg = 1
		V = cg - a7<<(uint(cg)%32)
		goto b
	}
g:
	d7 = *(*int32)(unsafe.Add(a, _consts[23]))
	T = d7
	az = int32(uint32(A^-1) >> 31)
	a9 = a8
	goto ag
ah:
	m.StepsLeft = b - 1
	d9 = Fn4236(m, T, B, az)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		o = T
		p = az
		q = c
		r = A
		s = g
		t = a9
		u = B
		v = Q
		w = R
		x = S
		y = 7
		goto a
	}
	J = d9
	goto ai
aj:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if ec&64 != 0 {
		goto aT
	}
	ed = *(*int32)(unsafe.Add(a, uint32(J+16)))
	X = ed
aU:
	if 1073741824 <= uint32(B) {
		bl = T
		bm = X
		bn = A
		bo = g
		bp = J
		aC = B
		bq = Q
		br = R
		bs = S
		goto ap
	}
	if B == 0 {
		K = T
		af = X
		C = A
		h = J
		U = B
		L = Q
		D = R
		N = S
		goto c
	}
	aA = B << 2
	if aA == 0 {
		K = T
		af = X
		C = A
		h = J
		U = aA
		L = Q
		D = R
		N = S
		goto c
	}
	base.MemoryCopy(m, X, G+8, aA)
	ch = X
	ci = aA
	goto ak
aT:
	X = J + 12
	goto aU
al:
	if D == 0 {
		be = U
		goto d
	}
	if C == 0 {
		be = U
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if cj&16384 == 0 {
		goto aV
	}
	ag = int32(uint32(cj)>>15) & 511
	ba = h + 12
aW:
	if ag == 0 {
		cs = K
		ct = ba
		cu = C
		cv = g
		aE = h
		cw = ag
		cx = L
		cy = D
		cz = N
		goto at
	}
	bb = ba + ag<<2 - 4
	bc = ag
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bb)))
	if eh != 0 {
		be = bc
		goto d
	}
	bd = bc - 1
	if bd != 0 {
		bb = bb - 4
		bc = bd
		goto aX
	}
	bf = bd
	aB = 8192
aY:
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aB | bg&-8193
	if D != 0 {
		cC = K
		cD = aB
		cE = C
		ah = bg
		E = h
		cF = bf
		cG = L
		cH = D
		cI = N
		goto aw
	}
	bh = aB
	bi = bg
	bj = bf
	goto am
d:
	ck = 0
	if ck <= C {
		goto aZ
	}
	cl = ck
a0:
	bf = be
	aB = cl
	goto aY
aV:
	ef = *(*int32)(unsafe.Add(a, uint32(h+12)))
	eg = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ag = ef
	ba = eg
	goto aW
aZ:
	cl = 8192
	goto a0
an:
	m.StepsLeft = b - 1
	ej = Fn4255(m, h)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		o = K
		p = bh
		q = c
		r = C
		s = bi
		t = h
		u = bj
		v = L
		w = D
		x = N
		y = 8
		goto a
	}
	bk = ej
	goto ao
aq:
	cm = 0
	en = m.G1
	if en == 2 {
		goto a1
	}
	bt = 4
	co = cm
a2:
	eu = m.G1
	if eu == 2 {
		goto a3
	}
	cp = cm
a4:
	eB = m.G1
	if eB == 0 {
		goto a5
	}
	bu = bt
	bv = co
a6:
	eE = m.G1
	cq = 0
	if base.B2i32(eE == cq)|base.B2i32(cp == cq) != 0 {
		goto a7
	}
a8:
	eG = m.G1
	if eG == 0 {
		goto a9
	}
ba:
	eQ = m.G1
	if eQ == 1 {
		o = bl
		p = bm
		q = c
		r = bn
		s = bo
		t = bp
		u = aC
		v = bq
		w = br
		x = bs
		y = 9
		goto a
	}
	goto ar
a1:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 8
	er = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(cn)))
	et = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	bt = es
	co = et
	goto a2
bb:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = bu
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = bv
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 8
	goto ba
a3:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	cp = eA
	goto a4
a5:
	eC = m.G0
	aD = eC - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD))) = bt
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aC
	eD = *(*int32)(unsafe.Add(a, _consts[2]))
	bu = eD
	bv = aD
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn5099(m, bu, 25350631, bv)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto bb
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	cA = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = cA | 8192
	cB = cA
	goto av
ax:
	bw = ah & 16384
	if bw != 0 {
		goto bc
	}
	eU = *(*int32)(unsafe.Add(a, uint32(E+12)))
	eV = *(*int32)(unsafe.Add(a, uint32(E+16)))
	aF = eU
	cJ = eV
bd:
	if aF == 0 {
		V = E
		goto b
	}
	aG = aF<<2 + cJ - 4
	cK = c
	Y = aF
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 1 {
		cN = aG
		cO = cK
		cP = Y
		goto bf
	}
	cL = Y - 1
	bx = *(*int32)(unsafe.Add(a, uint32(aG)))
	cM = aG - 4
	if bx == 0 {
		aG = cM
		cK = bx
		Y = cL
		goto be
	}
	cN = cM
	cO = bx
	cP = cL
bf:
	if bw == 0 {
		goto bg
	}
	cQ = int32(uint32(ah)>>15) & 511
bh:
	if uint32(cQ) <= uint32(Y) {
		V = E
		goto b
	}
	cR = bw
	cS = cN
	cT = cO
	by = Y
	cU = cP
	goto ay
bc:
	aF = int32(uint32(ah)>>15) & 511
	cJ = E + 12
	goto bd
bg:
	eW = *(*int32)(unsafe.Add(a, uint32(E+12)))
	cQ = eW
	goto bh
az:
	m.StepsLeft = b - 1
	Fn4247(m, E, by)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		o = cR
		p = cS
		q = cT
		r = by
		s = ah
		t = E
		u = cU
		v = cG
		w = cH
		x = cI
		y = 10
		goto a
	}
	goto aA
aB:
	m.G0 = G + 16
	m.StepsLeft = b
	return V
}
func Fn4483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, eK, eL, eM, eN, eO, t, eP, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var G, aq, B, C, bB, cv, cw, H, r, eY, eZ, e0, e1, e2, e3, e4 int32
	var f, e5, e6, cx, D, d, e7, e8, cy, cz, cA, bC, e, e9, cB, bD int32
	var fa, fb, fc, fd, fe, cC, ff, fg, bE, bF, fh, fi, fj, fk, fl, fm int32
	var fn, bG, fo, cD, fp, fq, bH, fr, fs, cE, ft, I, fu, cF, cG, fv int32
	var fw, fx, fy, fz, fA, cH, fB, fC, fD, cI, fE, bI, fF, ar, fG, as int32
	var fH, cJ, cK, g, cL, Z, E, fI, bJ, bK, fJ, at, aa, fK, cM, fL int32
	var fM, fN, au, fO, bL, bM, cN, cO, bN, J, fP, bO, fQ, fR, fS, fT int32
	var fU, cP, fV, fW, cQ, cR, fX, fY, fZ, f0, f1, f2, f3, cS, f4, f5 int32
	var cT, f6, av, aw, f7, f8, cU, ax, f9, cV, ga, gb, cW, bP, gc, gd int32
	var ge, gf, gg, gh, gi, cX, gj, gk, gl, cY, gm, u, gn, gp, cZ, gq int32
	var c0, K, ay, gr, az, gs, gt, aA, ab, ac, gu, gv, gw, aB, gx, c1 int32
	var gy, c2, c3, L, aC, aD, aE, c4, gz, c5, bQ, aF, aG, aH, aI, gA int32
	var bR, bS, c6, c7, c8, c9, da, db, dc, gB, dd, bT, c, N, O, z int32
	var gC, aJ, gD, gE, bU, gF, de, bV, gG, bW, gH, gI, gJ, gK, gL, df int32
	var gM, gN, dg, dh, gO, gP, gQ, gR, gS, gT, gU, di, gV, gW, dj, gX int32
	var aK, aL, gY, gZ, dk, aM, g0, dl, g1, g2, dm, bX, g3, g4, g5, g6 int32
	var g7, g8, g9, dn, ha, hb, hc, do, hd, v, he, hf, hg, hh, dp, P int32
	var aN, hi, aO, hj, hk, aP, ad, ae, hl, hm, hn, aQ, ho, dq, hp, dr int32
	var ds, Q, aR, aS, aT, hq, dt, du, dv, dw, R, S, A, aU, hr, hs int32
	var dx, ht, aV, hu, bY, dy, bZ, hv, b0, hw, hx, hy, hz, hA, dz, hB int32
	var hC, dA, dB, hD, hE, hF, hG, hH, hI, hJ, dC, hK, hL, dD, hM, aW int32
	var aX, hN, hO, dE, aY, hP, dF, hQ, hR, dG, b1, hS, hT, hU, hV, hW int32
	var hX, hY, dH, hZ, h0, h1, dI, h2, w, h3, h4, dJ, h5, dK, T, aZ int32
	var h6, a0, h7, h8, a1, af, ag, h9, ia, ib, a2, ic, dL, id, dM, dN int32
	var U, a3, a4, a5, dO, ie, dP, b2, b3, b4, b5, a6, ig, dQ, ih, dR int32
	var dS, dT, b6, ah, a7, s, a8, ii, ij, a9, dU, dV, q, ba, ai, F int32
	var ik, bb, il, im, in, bc, dW, dX, bd, be, io, b7, b8, dY, dZ, b9 int32
	var V, ip, ca, iq, ir, is, it, iu, d0, iv, iw, d1, d2, ix, iy, iz int32
	var iA, iB, iC, iD, d3, iE, iF, d4, iG, bf, bg, iH, iI, d5, bh, iJ int32
	var d6, iK, iL, d7, cb, iM, iN, iO, iP, iQ, iR, iS, d8, iT, iU, iV int32
	var d9, iW, x, iX, iY, ea, iZ, eb, W, bi, i0, bj, i1, i2, bk, aj int32
	var ak, i3, i4, i5, bl, i6, ec, i7, ed, ee, X, bm, bn, bo, ef, i8 int32
	var eg, cc, bp, bq, br, bs, i9, cd, ce, eh, ei, cf, bt, al, am, an int32
	var ja, jb, jc, bu, jd, ej, je, jf, jg, jh, ji, ek, jj, jk, bv, el int32
	var jl, jm, jn, jo, jp, jq, jr, em, js, jt, cg, ju, en, jv, jw, eo int32
	var jx, jy, jz, jA, jB, jC, jD, ep, jE, jF, jG, eq, jH, ao, jI, jJ int32
	var bw, jK, er, jL, jM, jN, jO, jP, bx, jQ, jR, jS, jT, ch, ci, by int32
	var es, jU, jV, jW, jX, jY, jZ, j0, et, j1, j2, ap, cj, ck, j3, eu int32
	var cl, j4, j5, ev, j6, j7, j8, j9, ka, kb, kc, bz, kd, ke, kf, ew int32
	var kg, ex, kh, cm, ki, cn, kj, ey, co, ez, eA, eB, eC, eD, eE, kk int32
	var eF, kl, km, kn, ko, kp, cp, kq, kr, ks, bA, cq, cr, kt, ku, kv int32
	var kw, kx, ky, kz, cs, kA, eG, kB, kC, ct, kD, eH, kE, kF, eI, eJ int32
	var kG, kH, kI, kJ, kK, kL, cu, kM, kN, kO, kP, kQ, h, i, j, k int32
	var l, n, o, p, kR, kS, kT, kU, kV, kW, y, kX, kY, kZ int32
	Y = 0
	eK = m.G1
	if eK == 2 {
		goto D
	}
	G = l0
	aq = l1
	B = l2
	C = l3
	bB = l4
	cv = Y
	cw = Y
	H = Y
	r = Y
E:
	eY = m.G1
	if eY == 2 {
		goto F
	}
	f = Y
G:
	e5 = m.G1
	if e5 == 0 {
		goto H
	}
	D = cv
	d = cw
I:
	e7 = m.G1
	if e7 == 0 {
		goto J
	}
	bC = G
	e = aq
K:
	e9 = m.G1
	cB = 0
	if base.B2i32(e9 == cB)|base.B2i32(f == cB) != 0 {
		goto L
	}
	bI = bC
M:
	fF = m.G1
	if fF == 0 {
		goto N
	}
	ar = bI
O:
	fG = m.G1
	if fG == 0 {
		goto P
	}
	as = ar
Q:
	fH = m.G1
	if as != 0 {
		goto R
	}
	cJ = 1
S:
	if cJ != 0 {
		goto T
	}
	c8 = as
	c9 = B
	da = C
	db = D
	dc = H
U:
	gB = m.G1
	if gB != 0 {
		goto V
	}
	dd = 0
W:
	bT = c8
	c = dd
	N = da
	O = db
	z = dc
f:
	gC = m.G1
	if gC != 0 {
		goto X
	}
	aJ = base.B2i32(e == 0)
Y:
	gD = m.G1
	if gD == 0 {
		goto Z
	}
	bU = aJ
aa:
	gF = m.G1
	if gF == 0 {
		goto ab
	}
	bV = bU
ac:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(f == 4) != 0 {
		goto ad
	}
	v = N
ae:
	he = m.G1
	if he == 0 {
		goto af
	}
	P = bV
	aN = O
ag:
	hi = m.G1
	if hi == 0 {
		goto ah
	}
	aP = v
	ad = aN
	ae = z
ai:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(f == 5) != 0 {
		goto aj
	}
	aQ = aP
ak:
	ho = m.G1
	if ho == 0 {
		goto al
	}
	dr = P
	ds = aQ
am:
	Q = dr
	aR = ds
	aS = ad
	aT = ae
b:
	hq = m.G1
	if hq != 0 {
		goto an
	}
	dt = c + 16
	if Q != 0 {
		goto ao
	}
	du = dt
ap:
	dv = dt
	dw = du
aq:
	R = dv
	S = aS
	A = aT
	aU = dw
g:
	hr = m.G1
	if hr == 0 {
		goto ar
	}
	aV = aU
as:
	hu = m.G1
	if hu == 0 {
		goto at
	}
	bZ = aV
au:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(f == 6) != 0 {
		goto av
	}
	w = R
aw:
	h3 = m.G1
	if h3 == 0 {
		goto ax
	}
	T = bZ
	aZ = S
ay:
	h6 = m.G1
	if h6 == 0 {
		goto az
	}
	a1 = w
	af = aZ
	ag = A
aA:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(f == 7) != 0 {
		goto aB
	}
	a2 = a1
aC:
	ic = m.G1
	if ic == 0 {
		goto aD
	}
	dM = T
	dN = a2
aE:
	U = dM
	a3 = dN
	a4 = af
	a5 = ag
c:
	if U != 0 {
		goto aF
	}
	dO = c + 16
aG:
	ie = m.G1
	if ie != 0 {
		goto aH
	}
	dP = dO
aI:
	b2 = U
	b3 = a3
	b4 = a4
	b5 = a5
	a6 = dP
h:
	ig = m.G1
	if ig == 0 {
		goto aJ
	}
	dR = b2
	dS = a6
	dT = b4
aK:
	b6 = dR
	ah = dS
	a7 = b3
	s = dT
	a8 = b5
i:
	ii = m.G1
	ij = m.G1
	if ij != 0 {
		goto aL
	}
	a9 = base.B2i32(ah == 0)
aM:
	if a9 != 0 {
		goto aN
	}
	dU = 1
aO:
	if dU == 0 {
		cf = a9
		bt = ah
		al = a7
		am = a8
		an = r
		goto j
	}
	dV = a9
	q = ah
	ba = a7
	ai = a8
	F = r
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = m.G1
	if ik != 0 {
		goto aQ
	}
	bb = d + 4
aR:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(f == 8) != 0 {
		goto aS
	}
aT:
	in = m.G1
	if in == 0 {
		goto aU
	}
	bd = bb
	be = ba
aV:
	io = m.G1
	if io == 0 {
		goto aW
	}
	b9 = bd
	V = ai
aX:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(f == 9) != 0 {
		goto aY
	}
	x = be
aZ:
	iX = m.G1
	if iX == 0 {
		goto a0
	}
	W = b9
	bi = F
a1:
	i0 = m.G1
	if i0 == 0 {
		goto a2
	}
	bk = x
	aj = V
	ak = bi
a3:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(f == 10) != 0 {
		goto a4
	}
	bl = bk
a5:
	i6 = m.G1
	if i6 == 0 {
		goto a6
	}
	ed = W
	ee = bl
a7:
	X = ed
	bm = ee
	bn = aj
	bo = ak
d:
	if X != 0 {
		goto a8
	}
	ef = q + 16
a9:
	i8 = m.G1
	if i8 != 0 {
		goto ba
	}
	eg = ef
bb:
	cc = X
	bp = bm
	bq = bn
	br = bo
	bs = eg
k:
	i9 = m.G1
	if i9 == 0 {
		goto bc
	}
	eh = cc
	ei = bs
bd:
	cf = eh
	bt = ei
	al = bp
	am = bq
	an = br
j:
	ja = m.G1
	if ja == 0 {
		goto be
	}
	bu = cf
bf:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(f == 11) != 0 {
		goto bg
	}
	ao = bt
bh:
	jI = m.G1
	if jI == 0 {
		goto bi
	}
	bw = bu
bj:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(f == 12) != 0 {
		goto bk
	}
	ex = bw
bl:
	kh = m.G1
	if kh == 0 {
		goto bm
	}
	co = ex
	ez = e
	eA = ao
	eB = al
	eC = s
	eD = am
	eE = an
bn:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(f == 13) != 0 {
		goto bo
	}
bp:
	kQ = m.G1
	if kQ == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 36
	eO = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(t)))
	eQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(t)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(t)+20))
	eU = *(*int32)(unsafe.Add(a, uint32(t)+24))
	eV = *(*int32)(unsafe.Add(a, uint32(t)+28))
	eW = *(*int32)(unsafe.Add(a, uint32(t)+32))
	eX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	G = eP
	aq = eX
	B = eQ
	C = eR
	bB = eS
	cv = eT
	cw = eU
	H = eV
	r = eW
	goto E
a:
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = p
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 4
	kW = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = o
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + 36
	m.StepsLeft = b
	return 0
F:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	f = e4
	goto G
H:
	e6 = m.G0
	cx = e6 - 16
	m.G0 = cx
	D = base.B2i32(2 <= uint32(G))
	d = cx
	goto I
J:
	if D != 0 {
		co = G
		ez = aq
		eA = B
		eB = C
		eC = D
		eD = H
		eE = r
		goto bn
	}
	if G != 0 {
		goto br
	}
	cz = G
	cA = 1
bs:
	bC = cz
	e = cA
	goto K
br:
	e8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	cy = e8 & -3
	cz = cy
	cA = base.B2i32(cy != 0)
	goto bs
L:
	bD = 0
	fa = m.G1
	if fa == 2 {
		goto bt
	}
	bE = bD
	bF = bD
bu:
	fh = m.G1
	if fh == 2 {
		goto bv
	}
	bG = bD
bw:
	fo = m.G1
	cD = 0
	if base.B2i32(fo == cD)|base.B2i32(bG == cD) != 0 {
		goto bx
	}
	bH = bF
by:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(bG == 1) != 0 {
		goto bz
	}
	I = bE
bA:
	fu = m.G1
	if fu == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fE = m.G1
	if fE == 1 {
		h = bC
		i = e
		j = B
		k = C
		l = D
		n = H
		o = r
		p = 0
		goto a
	}
	bI = cI
	goto M
bt:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 8
	fe = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(cC)))
	fg = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	bE = ff
	bF = fg
	goto bu
m:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = cG
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = bE
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = cF
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 8
	cI = 0
	goto l
bv:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bG = fn
	goto bw
bx:
	m.StepsLeft = b - 1
	fp = Fn5838(m, 48)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		cF = bF
		cG = 0
		goto m
	}
	bH = fp
	goto by
bz:
	m.StepsLeft = b - 1
	fs = Fn5838(m, 24)
	a = m.M
	b = m.StepsLeft
	cE = 1
	ft = m.G1
	if ft == cE {
		cF = bH
		cG = cE
		goto m
	}
	I = fs
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bH
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 27875744
	*(*int64)(unsafe.Add(a, uint32(I))) = 770
	cI = I
	goto l
N:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bI
	ar = base.B2i32(C == 0)
	goto O
P:
	if ar != 0 {
		bT = ar
		c = B
		N = C
		O = D
		z = H
		goto f
	}
	as = base.B2i32(B == 0)
	goto Q
R:
	cJ = fH
	goto S
T:
	cK = as
	g = B
	cL = C
	Z = D
	E = H
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = m.G1
	if fI == 0 {
		goto bD
	}
	at = cK
	aa = cL
bE:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(f == 1) != 0 {
		goto bF
	}
bG:
	fM = m.G1
	if fM == 0 {
		goto bH
	}
	au = at
bI:
	fO = m.G1
	if fO == 0 {
		goto bJ
	}
	bN = au
	J = Z
bK:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(f == 2) != 0 {
		goto bL
	}
	u = aa
bM:
	gn = m.G1
	if gn == 0 {
		goto bN
	}
	K = bN
	ay = E
bO:
	gr = m.G1
	if gr == 0 {
		goto bP
	}
	aA = u
	ab = J
	ac = ay
bQ:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(f == 3) != 0 {
		goto bR
	}
	aB = aA
bS:
	gx = m.G1
	if gx == 0 {
		goto bT
	}
	c2 = K
	c3 = aB
bU:
	L = c2
	aC = c3
	aD = ab
	aE = ac
e:
	if L != 0 {
		goto bV
	}
	c4 = g + 16
bW:
	gz = m.G1
	if gz != 0 {
		goto bX
	}
	c5 = c4
bY:
	bQ = L
	aF = aC
	aG = aD
	aH = aE
	aI = c5
n:
	gA = m.G1
	if gA == 0 {
		goto bZ
	}
	c6 = bQ
	c7 = aI
b0:
	c8 = c6
	c9 = c7
	da = aF
	db = aG
	dc = aH
	goto U
bD:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	bK = base.B2i32(bJ&8223 == 8194)
	if bK == 0 {
		goto b1
	}
b2:
	at = d + 4
	aa = bK
	goto bE
b1:
	fJ = base.B2i32(bJ&31 != 28)
	if bJ&31 != 28 {
		bT = fJ
		c = g
		N = bK
		O = Z
		z = E
		goto f
	}
	goto b2
bF:
	m.StepsLeft = b - 1
	Fn4484(m, g, at)
	a = m.M
	b = m.StepsLeft
	cM = 1
	fL = m.G1
	if fL == cM {
		h = at
		i = e
		j = g
		k = aa
		l = Z
		n = E
		o = r
		p = cM
		goto a
	}
	goto bG
bH:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	au = base.B2i32(fN&1 == 0)
	goto bI
bJ:
	if au == 0 {
		goto b3
	}
	cN = au
	cO = Z
b4:
	bQ = cN
	aF = aa
	aG = cO
	aH = E
	aI = g + 16
	goto n
b5:
	bN = bM
	J = bL
	goto bK
b3:
	bL = g + 96
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if bM != 0 {
		goto b5
	}
	cN = bM
	cO = bL
	goto b4
bL:
	bO = 0
	fQ = m.G1
	if fQ == 2 {
		goto b6
	}
	cQ = bO
	cR = bO
b7:
	fX = m.G1
	if fX == 2 {
		goto b8
	}
	cS = bO
b9:
	f4 = m.G1
	if f4 == 0 {
		goto ca
	}
	av = cQ
	aw = cR
cb:
	f7 = m.G1
	if f7 == 0 {
		goto cc
	}
	ax = av
cd:
	f9 = m.G1
	cV = 0
	if base.B2i32(f9 == cV)|base.B2i32(cS == cV) != 0 {
		goto ce
	}
	cW = ax
cf:
	bP = cW
o:
	gc = m.G1
	if gc == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gm = m.G1
	if gm == 1 {
		h = bN
		i = e
		j = g
		k = aa
		l = J
		n = E
		o = r
		p = 2
		goto a
	}
	u = cY
	goto bM
b6:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 8
	fU = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(cP)))
	fW = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	cQ = fV
	cR = fW
	goto b7
ch:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = 0
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = ax
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = aw
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 8
	cY = 0
	goto p
b8:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	cS = f3
	goto b9
ca:
	f5 = m.G0
	cT = f5 - 16
	m.G0 = cT
	f6 = *(*int32)(unsafe.Add(a, _consts[24]))
	av = f6
	aw = cT
	goto cb
cc:
	if av == 0 {
		goto ci
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[25]))
	if f8 == 0 {
		bP = av
		goto o
	}
	m.StepsLeft = b - 1
	cU = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = cU
	ax = cU
	goto cd
ci:
	bP = 28502544
	goto o
ce:
	m.StepsLeft = b - 1
	ga = Fn11228(m, ax)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		goto ch
	}
	cW = ga
	goto cf
cg:
	m.G0 = aw + 16
	cY = bP
	goto p
bN:
	if u == 0 {
		goto q
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(u+72))))
	if gp != 0 {
		goto q
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(u+73))))
	if cZ == 0 {
		bQ = cZ
		aF = u
		aG = J
		aH = E
		aI = g + 16
		goto n
	}
q:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	c0 = 0
	K = c0
	ay = base.B2i32(gq&1 == c0)
	goto bO
bP:
	if ay != 0 {
		L = K
		aC = u
		aD = J
		aE = ay
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	gs = base.B2i32(az == 0)
	if az == 0 {
		L = K
		aC = u
		aD = az
		aE = gs
		goto e
	}
	gt = *(*int32)(unsafe.Add(a, uint32(u)))
	aA = gt
	ab = az
	ac = d + 12
	goto bQ
bR:
	m.StepsLeft = b - 1
	gv = Fn9464(m, ab, aA, ac)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		h = K
		i = e
		j = g
		k = aA
		l = ab
		n = ac
		o = r
		p = 3
		goto a
	}
	aB = gv
	goto bS
bT:
	c1 = base.B2i32(aB == 0)
	if aB == 0 {
		L = K
		aC = c1
		aD = ab
		aE = ac
		goto e
	}
	gy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c2 = gy
	c3 = c1
	goto bU
bV:
	c4 = L
	goto bW
bX:
	c5 = g
	goto bY
bZ:
	bR = aI + 4
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if bS != 0 {
		cK = bR
		g = bS
		cL = aF
		Z = aG
		E = aH
		goto bC
	}
	c6 = bR
	c7 = bS
	goto b0
V:
	dd = c9
	goto W
X:
	aJ = bT
	goto Y
Z:
	if aJ != 0 {
		gE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		bU = base.B2i32(gE&1 == 0)
		goto aa
	}
	b6 = aJ
	ah = c
	a7 = N
	s = 1
	a8 = z
	goto i
ab:
	if bU == 0 {
		goto cj
	}
ck:
	R = N
	S = O
	A = z
	aU = c + 16
	goto g
cl:
	bV = de
	goto ac
cj:
	de = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if de != 0 {
		goto cl
	}
	goto ck
ad:
	bW = 0
	gH = m.G1
	if gH == 2 {
		goto cm
	}
	dg = bW
	dh = bW
cn:
	gO = m.G1
	if gO == 2 {
		goto co
	}
	di = bW
cp:
	gV = m.G1
	if gV == 0 {
		goto cq
	}
	aK = dg
	aL = dh
cr:
	gY = m.G1
	if gY == 0 {
		goto cs
	}
	aM = aK
ct:
	g0 = m.G1
	dl = 0
	if base.B2i32(g0 == dl)|base.B2i32(di == dl) != 0 {
		goto cu
	}
	dm = aM
cv:
	bX = dm
r:
	g3 = m.G1
	if g3 == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hd = m.G1
	if hd == 1 {
		h = bV
		i = e
		j = c
		k = N
		l = O
		n = z
		o = r
		p = 4
		goto a
	}
	v = do
	goto ae
cm:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 8
	gL = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(df)))
	gN = *(*int32)(unsafe.Add(a, uint32(df)+4))
	dg = gM
	dh = gN
	goto cn
cx:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = 0
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = aM
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = aL
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 8
	do = 0
	goto s
co:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	di = gU
	goto cp
cq:
	gW = m.G0
	dj = gW - 16
	m.G0 = dj
	gX = *(*int32)(unsafe.Add(a, _consts[24]))
	aK = gX
	aL = dj
	goto cr
cs:
	if aK == 0 {
		goto cy
	}
	gZ = *(*int32)(unsafe.Add(a, _consts[25]))
	if gZ == 0 {
		bX = aK
		goto r
	}
	m.StepsLeft = b - 1
	dk = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = dk
	aM = dk
	goto ct
cy:
	bX = 28502544
	goto r
cu:
	m.StepsLeft = b - 1
	g1 = Fn11228(m, aM)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		goto cx
	}
	dm = g1
	goto cv
cw:
	m.G0 = aL + 16
	do = bX
	goto s
af:
	if v == 0 {
		goto t
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(v+72))))
	if hf != 0 {
		goto t
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(v+73))))
	if hg == 0 {
		R = v
		S = O
		A = z
		aU = c + 16
		goto g
	}
t:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	dp = 0
	P = dp
	aN = base.B2i32(hh&1 == dp)
	goto ag
ah:
	if aN != 0 {
		Q = P
		aR = v
		aS = aN
		aT = z
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+96)))
	hj = base.B2i32(aO == 0)
	if aO == 0 {
		Q = P
		aR = v
		aS = aO
		aT = hj
		goto b
	}
	hk = *(*int32)(unsafe.Add(a, uint32(v)))
	aP = hk
	ad = aO
	ae = d + 12
	goto ai
aj:
	m.StepsLeft = b - 1
	hm = Fn9464(m, ad, aP, ae)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		h = P
		i = e
		j = c
		k = aP
		l = ad
		n = ae
		o = r
		p = 5
		goto a
	}
	aQ = hm
	goto ak
al:
	dq = base.B2i32(aQ == 0)
	if aQ == 0 {
		Q = P
		aR = dq
		aS = ad
		aT = ae
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dr = hp
	ds = dq
	goto am
an:
	dv = aR
	dw = Q
	goto aq
ao:
	du = Q
	goto ap
ar:
	hs = *(*int32)(unsafe.Add(a, uint32(aU+44)))
	dx = base.B2i32(c != hs)
	if dx != 0 {
		ht = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		aV = base.B2i32(ht&1 == 0)
		goto as
	}
	b6 = dx
	ah = c
	a7 = R
	s = 1
	a8 = A
	goto i
at:
	if aV == 0 {
		goto cz
	}
	dy = aV
cA:
	b2 = dy
	b3 = R
	b4 = S
	b5 = A
	a6 = c + 16
	goto h
cB:
	bZ = bY
	goto au
cz:
	bY = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if bY != 0 {
		goto cB
	}
	dy = bY
	goto cA
av:
	b0 = 0
	hw = m.G1
	if hw == 2 {
		goto cC
	}
	dA = b0
	dB = b0
cD:
	hD = m.G1
	if hD == 2 {
		goto cE
	}
	dC = b0
cF:
	hK = m.G1
	if hK == 0 {
		goto cG
	}
	aW = dA
	aX = dB
cH:
	hN = m.G1
	if hN == 0 {
		goto cI
	}
	aY = aW
cJ:
	hP = m.G1
	dF = 0
	if base.B2i32(hP == dF)|base.B2i32(dC == dF) != 0 {
		goto cK
	}
	dG = aY
cL:
	b1 = dG
u:
	hS = m.G1
	if hS == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	h2 = m.G1
	if h2 == 1 {
		h = bZ
		i = e
		j = c
		k = R
		l = S
		n = A
		o = r
		p = 6
		goto a
	}
	w = dI
	goto aw
cC:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 8
	hA = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = *(*int32)(unsafe.Add(a, uint32(dz)))
	hC = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	dA = hB
	dB = hC
	goto cD
cN:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = 0
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = aY
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = aX
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 8
	dI = 0
	goto v
cE:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 4
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	dC = hJ
	goto cF
cG:
	hL = m.G0
	dD = hL - 16
	m.G0 = dD
	hM = *(*int32)(unsafe.Add(a, _consts[24]))
	aW = hM
	aX = dD
	goto cH
cI:
	if aW == 0 {
		goto cO
	}
	hO = *(*int32)(unsafe.Add(a, _consts[25]))
	if hO == 0 {
		b1 = aW
		goto u
	}
	m.StepsLeft = b - 1
	dE = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = dE
	aY = dE
	goto cJ
cO:
	b1 = 28502544
	goto u
cK:
	m.StepsLeft = b - 1
	hQ = Fn11228(m, aY)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		goto cN
	}
	dG = hQ
	goto cL
cM:
	m.G0 = aX + 16
	dI = b1
	goto v
ax:
	if w == 0 {
		goto w
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(w+72))))
	if h4 != 0 {
		goto w
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(w+73))))
	if dJ == 0 {
		b2 = dJ
		b3 = w
		b4 = S
		b5 = A
		a6 = c + 16
		goto h
	}
w:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	dK = 0
	T = dK
	aZ = base.B2i32(h5&1 == dK)
	goto ay
az:
	if aZ != 0 {
		U = T
		a3 = w
		a4 = aZ
		a5 = A
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	h7 = base.B2i32(a0 == 0)
	if a0 == 0 {
		U = T
		a3 = w
		a4 = a0
		a5 = h7
		goto c
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(w)))
	a1 = h8
	af = a0
	ag = d + 12
	goto aA
aB:
	m.StepsLeft = b - 1
	ia = Fn9464(m, af, a1, ag)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		h = T
		i = e
		j = c
		k = a1
		l = af
		n = ag
		o = r
		p = 7
		goto a
	}
	a2 = ia
	goto aC
aD:
	dL = base.B2i32(a2 == 0)
	if a2 == 0 {
		U = T
		a3 = dL
		a4 = af
		a5 = ag
		goto c
	}
	id = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dM = id
	dN = dL
	goto aE
aF:
	dO = U
	goto aG
aH:
	dP = c
	goto aI
aJ:
	dQ = a6 + 44
	ih = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = dQ
	dS = ih
	dT = 0
	goto aK
aL:
	a9 = b6
	goto aM
aN:
	dU = ii
	goto aO
aQ:
	bb = dV
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn4484(m, q, bb)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		h = bb
		i = e
		j = q
		k = ba
		l = s
		n = ai
		o = F
		p = 8
		goto a
	}
	goto aT
aU:
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if e == 0 {
		goto cP
	}
	dX = ba
cQ:
	bd = base.B2i32(bc&65536 == 0)
	be = dX
	goto aV
cP:
	dW = base.B2i32(s&base.B2i32(bc&31 == 28) == 0)
	if s&base.B2i32(bc&31 == 28) == 0 {
		cf = bc
		bt = q
		al = dW
		am = ai
		an = F
		goto j
	}
	dX = dW
	goto cQ
aW:
	if bd == 0 {
		goto cR
	}
	dY = bd
	dZ = ai
cS:
	cc = dY
	bp = be
	bq = dZ
	br = F
	bs = q + 16
	goto k
cT:
	b9 = b8
	V = b7
	goto aX
cR:
	b7 = q + 96
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b8 != 0 {
		goto cT
	}
	dY = b8
	dZ = b7
	goto cS
aY:
	ca = 0
	iq = m.G1
	if iq == 2 {
		goto cU
	}
	d1 = ca
	d2 = ca
cV:
	ix = m.G1
	if ix == 2 {
		goto cW
	}
	d3 = ca
cX:
	iE = m.G1
	if iE == 0 {
		goto cY
	}
	bf = d1
	bg = d2
cZ:
	iH = m.G1
	if iH == 0 {
		goto c0
	}
	bh = bf
c1:
	iJ = m.G1
	d6 = 0
	if base.B2i32(iJ == d6)|base.B2i32(d3 == d6) != 0 {
		goto c2
	}
	d7 = bh
c3:
	cb = d7
x:
	iM = m.G1
	if iM == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	iW = m.G1
	if iW == 1 {
		h = b9
		i = e
		j = q
		k = be
		l = s
		n = V
		o = F
		p = 9
		goto a
	}
	x = d9
	goto aZ
cU:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 8
	iu = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(iu)))
	iv = *(*int32)(unsafe.Add(a, uint32(d0)))
	iw = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	d1 = iv
	d2 = iw
	goto cV
c5:
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = 0
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 4
	iS = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = bh
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = bg
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 8
	d9 = 0
	goto y
cW:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	d3 = iD
	goto cX
cY:
	iF = m.G0
	d4 = iF - 16
	m.G0 = d4
	iG = *(*int32)(unsafe.Add(a, _consts[24]))
	bf = iG
	bg = d4
	goto cZ
c0:
	if bf == 0 {
		goto c6
	}
	iI = *(*int32)(unsafe.Add(a, _consts[25]))
	if iI == 0 {
		cb = bf
		goto x
	}
	m.StepsLeft = b - 1
	d5 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = d5
	bh = d5
	goto c1
c6:
	cb = 28502544
	goto x
c2:
	m.StepsLeft = b - 1
	iK = Fn11228(m, bh)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		goto c5
	}
	d7 = iK
	goto c3
c4:
	m.G0 = bg + 16
	d9 = cb
	goto y
a0:
	if x == 0 {
		goto z
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(x+72))))
	if iY != 0 {
		goto z
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(x+73))))
	if ea == 0 {
		cc = ea
		bp = x
		bq = V
		br = F
		bs = q + 16
		goto k
	}
z:
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	eb = 0
	W = eb
	bi = base.B2i32(iZ&1 == eb)
	goto a1
a2:
	if bi != 0 {
		X = W
		bm = x
		bn = V
		bo = bi
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(V)))
	i1 = base.B2i32(bj == 0)
	if bj == 0 {
		X = W
		bm = x
		bn = bj
		bo = i1
		goto d
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(x)))
	bk = i2
	aj = bj
	ak = d + 12
	goto a3
a4:
	m.StepsLeft = b - 1
	i4 = Fn9464(m, aj, bk, ak)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		h = W
		i = e
		j = q
		k = bk
		l = s
		n = aj
		o = ak
		p = 10
		goto a
	}
	bl = i4
	goto a5
a6:
	ec = base.B2i32(bl == 0)
	if bl == 0 {
		X = W
		bm = ec
		bn = aj
		bo = ak
		goto d
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ed = i7
	ee = ec
	goto a7
a8:
	ef = X
	goto a9
ba:
	eg = q
	goto bb
bc:
	cd = bs + 4
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ce != 0 {
		dV = cd
		q = ce
		ba = bp
		ai = bq
		F = br
		goto aP
	}
	eh = cd
	ei = ce
	goto bd
be:
	jb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(jb+12)))
	bu = jc
	goto bf
bg:
	ej = 0
	je = m.G1
	if je == 2 {
		goto c7
	}
	bv = bu
	el = ej
c8:
	jl = m.G1
	if jl == 2 {
		goto c9
	}
	em = ej
da:
	js = m.G1
	if js == 0 {
		goto db
	}
	cg = el
dc:
	ju = m.G1
	en = 0
	if base.B2i32(ju == en)|base.B2i32(em == en) != 0 {
		goto dd
	}
	eo = bv
de:
	jx = m.G1
	if jx == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	jH = m.G1
	if jH == 1 {
		h = bu
		i = e
		j = bt
		k = al
		l = s
		n = am
		o = an
		p = 11
		goto a
	}
	ao = eq
	goto bh
c7:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 8
	ji = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ji)))
	jj = *(*int32)(unsafe.Add(a, uint32(ek)))
	jk = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	bv = jj
	el = jk
	goto c8
dg:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = 0
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = bv
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = cg
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 8
	eq = 0
	goto A
c9:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	em = jr
	goto da
db:
	jt = *(*int32)(unsafe.Add(a, _consts[0]))
	cg = jt
	goto dc
dd:
	m.StepsLeft = b - 1
	jv = Fn4026(m, cg, bv)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		goto dg
	}
	eo = jv
	goto de
df:
	eq = eo
	goto A
bi:
	jJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = jJ
	goto bj
bk:
	er = 0
	jL = m.G1
	if jL == 2 {
		goto dh
	}
	ch = bw
	ci = bB
	by = ao
	es = er
di:
	jU = m.G1
	if jU == 2 {
		goto dj
	}
	et = er
dk:
	j1 = m.G1
	if j1 == 0 {
		goto dl
	}
	cj = ci
	ck = es
dm:
	j3 = m.G1
	eu = 0
	if base.B2i32(j3 == eu)|base.B2i32(et == eu) != 0 {
		goto dn
	}
	ev = by
do:
	j6 = m.G1
	if j6 == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	kg = m.G1
	if kg == 1 {
		h = bw
		i = e
		j = ao
		k = al
		l = s
		n = am
		o = an
		p = 12
		goto a
	}
	ex = ew
	goto bl
dh:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 16
	jP = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(jP)))
	jQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	jR = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	jT = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ch = jQ
	ci = jR
	by = jS
	es = jT
	goto di
dq:
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = cl
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 4
	kc = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = ch
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = ck
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 16
	ew = 0
	goto B
dj:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 4
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	et = j0
	goto dk
dl:
	j2 = m.G0
	ap = j2 - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ci
	cj = ap + 8
	ck = ap
	goto dm
dn:
	cl = 0
	m.StepsLeft = b - 1
	j4 = Fn9484(m, ch, 4482, cl, cj, cl)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		goto dq
	}
	ev = j4
	goto do
dp:
	m.G0 = ck + 16
	ew = ev
	goto B
bm:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(cm+20)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if 5 <= uint32(cn) {
		goto dr
	}
	ey = 0
ds:
	m.StepsLeft = b - 1
	Fn5863(m, ki, int32(int64(ey)+int64(int32(12)<<(uint(cn)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, cm, 24)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 16
	m.StepsLeft = b
	return ao
dr:
	kj = *(*int32)(unsafe.Add(a, uint32(cn<<3)+uint32(_consts[26])))
	ey = kj << 2
	goto ds
bo:
	eF = 0
	kl = m.G1
	if kl == 2 {
		goto dt
	}
	bA = co
	cq = eF
	cr = 1
du:
	kt = m.G1
	if kt == 2 {
		goto dv
	}
	cs = eF
dw:
	kA = m.G1
	eG = 0
	if base.B2i32(kA == eG)|base.B2i32(cs == eG) != 0 {
		goto dx
	}
	ct = bA
dy:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(cs == 1) != 0 {
		goto dz
	}
dA:
	kF = m.G1
	if kF == 0 {
		goto dB
	}
dC:
	kP = m.G1
	if kP == 1 {
		h = co
		i = ez
		j = eA
		k = eB
		l = eC
		n = eD
		o = eE
		p = 13
		goto a
	}
	goto bp
dt:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 12
	kp = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(kp)))
	kq = *(*int32)(unsafe.Add(a, uint32(cp)))
	kr = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	bA = kq
	cq = kr
	cr = ks
	goto du
C:
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = eJ
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + 4
	kL = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = eI
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = cr
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO + 12
	goto dC
dv:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 4
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	cs = kz
	goto dw
dx:
	m.StepsLeft = b - 1
	kB = Fn10881(m, bA, cq, cr)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		eI = bA
		eJ = 0
		goto C
	}
	ct = kB
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn5273(m, ct)
	a = m.M
	b = m.StepsLeft
	eH = 1
	kE = m.G1
	if kE == eH {
		eI = ct
		eJ = eH
		goto C
	}
	goto dA
dB:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4549(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, eJ, eK, eL, eM, eN, ad, eO, eP, eQ, eR, d, cO, cP, bG, eS int32
	var eT, eU, eV, eW, eX, eY, j, eZ, cQ, e, aJ, e0, t, bH, e1, e2 int32
	var ae, cR, cS, e3, cT, bI, bJ, e4, af, cU, e5, aK, cV, bK, bL, ag int32
	var ah, e6, cW, aL, e7, e8, e9, fa, fb, ai, fc, fd, fe, ff, fg, R int32
	var aM, cX, cY, cZ, fh, fi, fj, fk, fl, fm, fn, bM, fo, fp, I, c0 int32
	var aj, aN, aO, fq, c1, fr, fs, ak, ft, bN, fu, bO, aP, fv, fw, c2 int32
	var aQ, c3, fx, bP, fy, fz, bQ, fA, c4, c5, c6, fB, c7, c8, c9, fC int32
	var fD, fE, fF, fG, fH, al, fI, fJ, fK, da, fL, am, fM, bR, aR, aS int32
	var fN, bS, an, aT, aU, fO, db, dc, S, T, J, fP, dd, c, aV, fQ int32
	var A, i, fR, fS, de, df, fT, aW, fU, aX, fV, dg, dh, bT, ao, fW int32
	var aY, fX, fY, fZ, f0, f1, ap, f2, f3, f4, f5, f6, U, aZ, di, dj int32
	var dk, f7, f8, f9, ga, gb, gc, gd, bU, ge, gf, K, dl, aq, a0, a1 int32
	var gg, dm, gh, gi, ar, gj, bV, gk, bW, a2, gl, gm, dn, a3, do, gn int32
	var bX, gp, gq, bY, gr, dp, dq, dr, gs, ds, dt, du, gt, gu, gv, gw int32
	var gx, gy, as, gz, gA, gB, dv, dw, gC, a4, gD, gE, at, dx, gF, bZ int32
	var V, b0, a5, gG, dy, dz, B, L, N, gH, gI, a6, gJ, gK, gL, gM int32
	var gN, gO, a7, gP, gQ, a8, b1, gR, gS, gT, gU, gV, gW, gX, a9, gY int32
	var dA, gZ, g0, dB, g1, g2, g3, g4, g5, dC, g6, b2, g7, g8, g9, ha int32
	var hb, hc, ba, hd, he, hf, dD, hg, b3, hh, C, au, av, y, hi, dE int32
	var hj, bb, bc, hk, dF, hl, hm, hn, ho, hp, dG, hq, hr, k, dH, hs int32
	var ht, hu, hv, hw, hx, hy, W, hz, b4, hA, hB, dI, dJ, dK, b5, hC int32
	var dL, hD, hE, b6, hF, D, dM, hG, hH, O, hI, hJ, hK, dN, hL, b7 int32
	var hM, bd, hN, hO, hP, b8, hQ, be, hR, hS, hT, b9, hU, X, bf, hV int32
	var hW, ca, hX, dO, hY, hZ, dP, h0, aw, ax, ay, h1, h2, h3, h4, h5 int32
	var h6, dQ, h7, h8, h9, Y, ia, f, ib, bg, ic, cb, id, bh, az, ie int32
	var dR, dS, dT, bi, ig, dU, ih, ii, ij, ik, il, cc, im, in, cd, ce int32
	var io, ip, iq, ir, is, it, iu, iv, dV, dW, dX, iw, ix, iy, iz, iA int32
	var iB, iC, iD, cf, iE, iF, iG, iH, iI, bj, iJ, iK, iL, iM, iN, bk int32
	var iO, iP, iQ, dY, dZ, d0, iR, iS, iT, iU, iV, iW, iX, cg, iY, iZ int32
	var ch, d1, i0, bl, bm, ci, i1, d2, i2, i3, E, i4, cj, i5, i6, i7 int32
	var d3, i8, i9, d4, d5, d6, ja, jb, jc, jd, je, jf, bn, jg, jh, ji int32
	var d7, jj, ck, jk, aA, jl, d8, jm, jn, cl, jo, z, aB, Z, F, jp int32
	var jq, bo, jr, d9, js, jt, ju, jv, jw, ea, jx, jy, l, eb, jz, jA int32
	var jB, jC, jD, jE, jF, aa, jG, cm, jH, jI, ec, ed, ee, cn, jJ, ef int32
	var jK, jL, co, jM, G, eg, jN, jO, P, jP, jQ, jR, eh, jS, cp, jT int32
	var bp, jU, jV, jW, cq, jX, bq, jY, jZ, j0, cr, j1, ab, br, j2, j3 int32
	var cs, j4, ei, j5, j6, ej, j7, aC, aD, aE, j8, j9, ka, kb, kc, kd int32
	var ek, ke, kf, kg, ac, kh, g, ki, bs, kj, ct, kk, bt, bu, kl, el int32
	var em, en, bv, km, eo, kn, ko, kp, kq, kr, cu, ks, kt, cv, cw, ku int32
	var kv, kw, kx, ky, kz, kA, kB, ep, eq, er, kC, kD, kE, kF, kG, kH int32
	var kI, kJ, cx, kK, kL, kM, kN, kO, bw, kP, kQ, kR, kS, kT, bx, kU int32
	var kV, kW, es, et, eu, kX, kY, kZ, k0, k1, k2, k3, cy, k4, k5, cz int32
	var ev, k6, by, bz, cA, k7, ew, k8, k9, H, la, cB, lb, lc, ld, ex int32
	var le, lf, ey, ez, eA, lg, lh, li, lj, lk, ll, bA, lm, ln, lo, eB int32
	var lp, cC, lq, aF, lr, eC, ls, lt, eD, lu, u, lv, n, o, p, q int32
	var r, lw, lx, ly, lz, lA, lB, aG, lC, lD, lE int32
	var lF, v, cD, h, cE, Q, eE, lG, lH, cF, bB, lI, bC, lJ, cG, lK float64
	var cH, cI, cJ, w, lL, cK, lM, eF, eG, bD, lN, cL, aH, x, lO, cM float64
	var lP, eH, eI, bE, lQ, cN, bF, s float64
	aI = 0
	eJ = m.G1
	if eJ == 2 {
		goto M
	}
	d = l0
	cO = aI
	cP = aI
	bG = aI
	v = float64(0)
N:
	eS = m.G1
	if eS == 2 {
		goto O
	}
	j = aI
P:
	eZ = m.G1
	if eZ == 0 {
		goto Q
	}
	e = cO
	aJ = cP
R:
	e0 = m.G1
	if e0 == 0 {
		goto S
	}
	t = aJ
	bH = bG
T:
	e1 = m.G1
	if e1 == 0 {
		goto U
	}
	ag = t
	ah = bH
V:
	e6 = m.G1
	cW = 0
	if base.B2i32(e6 == cW)|base.B2i32(j == cW) != 0 {
		goto W
	}
	am = e
X:
	fM = m.G1
	if fM == 0 {
		goto Y
	}
	bR = am
	aR = ag
	aS = ah
Z:
	fN = m.G1
	if fN == 0 {
		goto aa
	}
	an = bR
	aT = aR
	aU = aS
t:
	fO = m.G1
	if fO == 0 {
		goto ab
	}
	dc = an
ac:
	S = dc
	T = aT
	J = aU
	h = v
e:
	fP = m.G1
	if fP == 0 {
		goto ad
	}
	c = S
	aV = T
ae:
	fQ = m.G1
	if fQ == 0 {
		goto af
	}
	A = aV
	i = J
ag:
	fR = m.G1
	if fR == 0 {
		goto ah
	}
	ao = A
ai:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(j == 1) != 0 {
		goto aj
	}
	a4 = c
ak:
	gD = m.G1
	if gD == 0 {
		goto al
	}
	at = a4
	dx = ao
am:
	gF = m.G1
	if gF == 0 {
		goto an
	}
	V = at
	b0 = dx
	a5 = i
u:
	gG = m.G1
	if gG == 0 {
		goto ao
	}
	dz = b0
ap:
	B = V
	L = dz
	N = a5
	Q = h
f:
	gH = m.G1
	if gH == 0 {
		goto aq
	}
	a6 = d
ar:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(j == 2) != 0 {
		goto as
	}
	b3 = B
at:
	hh = m.G1
	if hh == 0 {
		u = b3
		goto b
	}
	C = a6
	au = b3
	av = L
	y = N
	w = Q
i:
	hi = m.G1
	if hi == 0 {
		goto au
	}
	bb = au
	bc = av
av:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(j == 3) != 0 {
		goto aw
	}
	f = bb
ax:
	ib = m.G1
	if ib == 0 {
		goto ay
	}
	bh = C
	az = bc
az:
	ie = m.G1
	if ie == 0 {
		goto aA
	}
	bi = bh
aB:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(j == 4) != 0 {
		goto aC
	}
	bD = w
aD:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(j == 5) != 0 {
		goto aE
	}
	ck = bi
aF:
	jk = m.G1
	if jk == 0 {
		goto aG
	}
	aA = ck
	aH = bD
o:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(j == 6) != 0 {
		goto aH
	}
	cl = aA
aI:
	jo = m.G1
	if jo == 0 {
		goto aJ
	}
	z = cl
	aB = f
	Z = az
	F = y
	x = aH
j:
	jp = m.G1
	if jp == 0 {
		goto aK
	}
	bo = aB
aL:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(j == 7) != 0 {
		goto aM
	}
	g = bo
aN:
	ki = m.G1
	if ki == 0 {
		goto aO
	}
	bt = z
	bu = Z
aP:
	kl = m.G1
	if kl == 0 {
		goto aQ
	}
	bv = bt
aR:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(j == 8) != 0 {
		goto aS
	}
	bE = x
aT:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(j == 9) != 0 {
		goto aU
	}
	cC = bv
aV:
	lq = m.G1
	if lq == 0 {
		goto aW
	}
	aF = cC
	bF = bE
p:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(j == 10) != 0 {
		goto aX
	}
	eD = aF
aY:
	lu = m.G1
	if lu == 0 {
		goto aZ
	}
	u = g
b:
	lv = m.G1
	if lv == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 24
	eN = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(ad)))
	eP = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	lF = *(*float64)(unsafe.Add(a, uint32(ad)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	d = eO
	cO = eR
	cP = eP
	bG = eQ
	v = lF
	goto N
a:
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = r
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA + 4
	lB = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = n
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = q
	*(*float64)(unsafe.Add(a, uint32(aG)+16)) = s
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + 24
	m.StepsLeft = b
	return 0
O:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	j = eY
	goto P
Q:
	cQ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	e = cQ
	aJ = cQ & 1
	goto R
S:
	if aJ != 0 {
		an = e
		aT = aJ
		aU = bG
		goto t
	}
	t = e & 2
	bH = base.B2i32(e == 0)
	goto T
U:
	if bH != 0 {
		goto v
	}
	if t != 0 {
		goto v
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = e2&31 - 4
	switch ae {
	case 0:
		bR = e
		aR = t
		aS = ae
		goto Z
	default:
	case 6:
		an = e
		aT = t
		aU = ae
		goto t
	case 11:
		goto a1
	}
v:
	e3 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	cT = e3 & 32
	if cT != 0 {
		bK = t
		bL = cT
		goto w
	}
	bI = 0
	bJ = base.B2i32(e == bI)
	e4 = base.B2i32(bJ == base.B2i32(t == bI))
	if bJ == base.B2i32(t == bI) {
		S = e
		T = e4
		J = bJ
		h = v
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cU = *(*int32)(unsafe.Add(a, _consts[1]))
	e5 = base.B2i32(af == cU)
	if af == cU {
		bK = af
		bL = e5
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, _consts[29]))
	cV = base.B2i32(aK == af)
	if aK == af {
		S = e
		T = cV
		J = aK
		h = v
		goto e
	}
	bK = cV
	bL = aK
w:
	ag = bK
	ah = bL
	goto V
a1:
	cR = *(*int32)(unsafe.Add(a, uint32(e+12)))
	cS = base.B2i32(cR == 1)
	if cR == 1 {
		z = d
		aB = cS
		Z = t
		F = ae
		x = v
		goto j
	}
	S = cS
	T = t
	J = ae
	h = v
	goto e
W:
	aL = 0
	e7 = m.G1
	if e7 == 2 {
		goto a2
	}
	R = e
	aM = 1
	cX = aL
	cY = aL
	cZ = aL
a3:
	fh = m.G1
	if fh == 2 {
		goto a4
	}
	bM = aL
a5:
	fo = m.G1
	if fo == 0 {
		goto a6
	}
	aj = cX
	aN = cY
	aO = cZ
a7:
	fq = m.G1
	c1 = 0
	if base.B2i32(fq == c1)|base.B2i32(bM == c1) != 0 {
		goto a8
	}
	ak = aN
a9:
	ft = m.G1
	if ft != 0 {
		goto ba
	}
	bN = base.B2i32(ak == 0)
bb:
	fu = m.G1
	if fu == 0 {
		goto bc
	}
	c3 = ak
bd:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(bM == 1) != 0 {
		goto be
	}
	bQ = R
bf:
	fA = m.G1
	if fA != 0 {
		goto bg
	}
	if bQ&-3 != 0 {
		goto bh
	}
	c4 = 0
bi:
	c5 = c4
bj:
	c6 = c5
bk:
	fB = m.G1
	if fB == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fL = m.G1
	if fL == 1 {
		n = d
		o = e
		p = ag
		q = ah
		s = v
		r = 0
		goto a
	}
	am = da
	goto X
a2:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 20
	fb = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(ai)))
	fd = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	R = fc
	aM = fg
	cX = fd
	cY = fe
	cZ = ff
	goto a3
y:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = c9
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(al))) = R
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = c8
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 20
	da = 0
	goto x
a4:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bM = fn
	goto a5
a6:
	fp = m.G0
	I = fp - 32
	m.G0 = I
	c0 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = c0
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 303130
	aj = I
	aN = c0
	aO = I + 8
	goto a7
a8:
	m.StepsLeft = b - 1
	fr = Fn10914(m, aN, R, 140, aO)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		c7 = aN
		c8 = aO
		c9 = 0
		goto y
	}
	ak = fr
	goto a9
ba:
	bN = aO
	goto bb
bc:
	if bN != 0 {
		aQ = ak
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if bO == 0 {
		aQ = bO
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if fv&15 != 1 {
		aQ = aP
		goto k
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	if fw != 3729 {
		aQ = aP
		goto k
	}
	if R == aM {
		goto bm
	}
	c2 = 0
bn:
	c6 = c2
	goto bk
k:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aM
	c3 = aQ
	goto bd
bm:
	c2 = 6
	goto bn
be:
	bP = 1
	m.StepsLeft = b - 1
	fy = Fn10915(m, R, 140, bP, aj)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == bP {
		c7 = c3
		c8 = bN
		c9 = bP
		goto y
	}
	bQ = fy
	goto bf
bg:
	c5 = bQ
	goto bj
bh:
	c4 = 6
	goto bi
bl:
	m.G0 = aj + 32
	da = c6
	goto x
Y:
	if am != 0 {
		z = d
		aB = am
		Z = ag
		F = ah
		x = v
		goto j
	}
	S = am
	T = ag
	J = ah
	h = v
	goto e
aa:
	cD = *(*float64)(unsafe.Add(a, uint32(bR+12)))
	bS = base.F64_ne(cD, float64(0))
	if bS != 0 {
		S = bS
		T = aR
		J = aS
		h = cD
		goto e
	}
	z = d
	aB = bS
	Z = aR
	F = aS
	x = cD
	goto j
ab:
	db = base.B2i32(an == 1)
	if an == 1 {
		z = d
		aB = db
		Z = aT
		F = aU
		x = v
		goto j
	}
	dc = db
	goto ac
ad:
	dd = *(*int32)(unsafe.Add(a, uint32(d+16)))
	c = dd
	aV = dd & 1
	goto ae
af:
	if aV != 0 {
		V = c
		b0 = aV
		a5 = J
		goto u
	}
	A = c & 2
	i = base.B2i32(c == 0)
	goto ag
ah:
	if i != 0 {
		goto z
	}
	if A != 0 {
		goto z
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c)))
	switch fS&31 - 4 {
	case 0:
		at = c
		dx = A
		goto am
	default:
	case 6:
		V = c
		b0 = A
		a5 = i
		goto u
	case 11:
		goto bo
	}
z:
	fT = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if fT&32 != 0 {
		bT = A
		goto A
	}
	aW = 0
	fU = base.B2i32(base.B2i32(A == aW) == base.B2i32(c == aW))
	if base.B2i32(A == aW) == base.B2i32(c == aW) {
		B = c
		L = fU
		N = i
		Q = h
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fV = *(*int32)(unsafe.Add(a, _consts[1]))
	if aX == fV {
		bT = aX
		goto A
	}
	dg = *(*int32)(unsafe.Add(a, _consts[29]))
	dh = base.B2i32(dg == aX)
	if dg == aX {
		B = c
		L = dh
		N = i
		Q = h
		goto f
	}
	bT = dh
A:
	ao = bT
	goto ai
bo:
	de = *(*int32)(unsafe.Add(a, uint32(c+12)))
	df = base.B2i32(de == 1)
	if de == 1 {
		C = d
		au = c
		av = df
		y = i
		w = h
		goto i
	}
	B = c
	L = df
	N = i
	Q = h
	goto f
aj:
	aY = 0
	fX = m.G1
	if fX == 2 {
		goto bp
	}
	U = c
	aZ = 1
	di = aY
	dj = aY
	dk = aY
bq:
	f7 = m.G1
	if f7 == 2 {
		goto br
	}
	bU = aY
bs:
	ge = m.G1
	if ge == 0 {
		goto bt
	}
	aq = di
	a0 = dj
	a1 = dk
bu:
	gg = m.G1
	dm = 0
	if base.B2i32(gg == dm)|base.B2i32(bU == dm) != 0 {
		goto bv
	}
	ar = a0
bw:
	gj = m.G1
	if gj != 0 {
		goto bx
	}
	bV = base.B2i32(ar == 0)
by:
	gk = m.G1
	if gk == 0 {
		goto bz
	}
	do = ar
bA:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(bU == 1) != 0 {
		goto bB
	}
	bY = U
bC:
	gr = m.G1
	if gr != 0 {
		goto bD
	}
	if bY&-3 != 0 {
		goto bE
	}
	dp = 0
bF:
	dq = dp
bG:
	dr = dq
bH:
	gs = m.G1
	if gs == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dw = 1
	gC = m.G1
	if gC == dw {
		n = d
		o = c
		p = ao
		q = i
		s = h
		r = dw
		goto a
	}
	a4 = dv
	goto ak
bp:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 20
	f1 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	f3 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	f6 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	U = f2
	aZ = f6
	di = f3
	dj = f4
	dk = f5
	goto bq
C:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = du
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(as))) = U
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = ds
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = dt
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 20
	dv = 0
	goto B
br:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	bU = gd
	goto bs
bt:
	gf = m.G0
	K = gf - 32
	m.G0 = K
	dl = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = dl
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 303130
	aq = K
	a0 = dl
	a1 = K + 8
	goto bu
bv:
	m.StepsLeft = b - 1
	gh = Fn10914(m, a0, U, 140, a1)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		ds = a0
		dt = a1
		du = 0
		goto C
	}
	ar = gh
	goto bw
bx:
	bV = a1
	goto by
bz:
	if bV != 0 {
		a3 = ar
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	if bW == 0 {
		a3 = bW
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(bW+8)))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if gl&15 != 1 {
		a3 = a2
		goto l
	}
	gm = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	if gm != 3729 {
		a3 = a2
		goto l
	}
	if U == aZ {
		goto bJ
	}
	dn = 0
bK:
	dr = dn
	goto bH
l:
	*(*int32)(unsafe.Add(a, uint32(aq))) = aZ
	do = a3
	goto bA
bJ:
	dn = 6
	goto bK
bB:
	bX = 1
	m.StepsLeft = b - 1
	gp = Fn10915(m, U, 140, bX, aq)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == bX {
		ds = do
		dt = bV
		du = bX
		goto C
	}
	bY = gp
	goto bC
bD:
	dq = bY
	goto bG
bE:
	dp = 6
	goto bF
bI:
	m.G0 = aq + 32
	dv = dr
	goto B
al:
	if a4 != 0 {
		C = d
		au = a4
		av = ao
		y = i
		w = h
		goto i
	}
	gE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	B = gE
	L = ao
	N = i
	Q = h
	goto f
an:
	cE = *(*float64)(unsafe.Add(a, uint32(at+12)))
	bZ = base.F64_ne(cE, float64(0))
	if bZ != 0 {
		B = at
		L = bZ
		N = i
		Q = cE
		goto f
	}
	C = d
	au = at
	av = bZ
	y = i
	w = cE
	goto i
ao:
	dy = base.B2i32(V == 1)
	if V == 1 {
		C = d
		au = V
		av = dy
		y = a5
		w = h
		goto i
	}
	dz = dy
	goto ap
aq:
	gI = *(*int32)(unsafe.Add(a, uint32(d+12)))
	a6 = gI
	goto ar
as:
	eE = float64(0)
	gK = m.G1
	if gK == 2 {
		goto bL
	}
	a8 = a6
	b1 = B
	cF = eE
	bB = eE
bM:
	gR = m.G1
	if gR == 2 {
		goto bN
	}
	a9 = 0
bO:
	gY = m.G1
	dA = 0
	if base.B2i32(gY == dA)|base.B2i32(a9 == dA) != 0 {
		goto bP
	}
	bC = cF
bQ:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(a9 == 1) != 0 {
		goto bR
	}
	cG = bB
bS:
	g2 = m.G1
	if g2 == 0 {
		goto bT
	}
	cH = bC
bU:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(a9 == 2) != 0 {
		goto bV
	}
	dC = a8
bW:
	g6 = m.G1
	if g6 == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	hg = m.G1
	if hg == 1 {
		n = a6
		o = B
		p = L
		q = N
		s = Q
		r = 2
		goto a
	}
	b3 = dD
	goto at
bL:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 24
	gO = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(a7)))
	lG = *(*float64)(unsafe.Add(a, uint32(a7)+8))
	lH = *(*float64)(unsafe.Add(a, uint32(a7)+16))
	gQ = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = gP
	b1 = gQ
	cF = lG
	bB = lH
	goto bM
q:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = b2
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a8
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = b1
	*(*float64)(unsafe.Add(a, uint32(ba)+8)) = cI
	*(*float64)(unsafe.Add(a, uint32(ba)+16)) = cJ
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 24
	dD = 0
	goto D
bN:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	a9 = gX
	goto bO
bP:
	m.StepsLeft = b - 1
	lI = Fn7724(m, a8)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		cI = cF
		cJ = bB
		b2 = 0
		goto q
	}
	bC = lI
	goto bQ
bR:
	m.StepsLeft = b - 1
	lJ = Fn7724(m, b1)
	a = m.M
	b = m.StepsLeft
	dB = 1
	g1 = m.G1
	if g1 == dB {
		cI = bC
		cJ = bB
		b2 = dB
		goto q
	}
	cG = lJ
	goto bS
bT:
	m.StepsLeft = b - 1
	lK = Fn12666(m, bC, cG)
	a = m.M
	b = m.StepsLeft
	cH = lK
	goto bU
bV:
	m.StepsLeft = b - 1
	g4 = Fn7620(m, cH)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		cI = cH
		cJ = cG
		b2 = 2
		goto q
	}
	dC = g4
	goto bW
bX:
	dD = dC
	goto D
au:
	dE = C + 12
	hj = *(*int32)(unsafe.Add(a, uint32(dE)))
	bb = hj
	bc = dE
	goto av
aw:
	dF = 0
	hl = m.G1
	if hl == 2 {
		goto bY
	}
	k = bb
	dH = dF
bZ:
	hs = m.G1
	if hs == 2 {
		goto b0
	}
	W = dF
b1:
	hz = m.G1
	if hz != 0 {
		goto b2
	}
	b4 = k & 1
b3:
	hA = m.G1
	if b4|hA == 0 {
		goto b4
	}
	b5 = b4
b5:
	hC = m.G1
	dL = 0
	if base.B2i32(hC == dL)|base.B2i32(W == dL) != 0 {
		goto b6
	}
	b6 = k
b7:
	hF = m.G1
	if hF == 0 {
		goto b8
	}
	D = b6
	dM = b5
b9:
	hG = m.G1
	if hG == 0 {
		goto ca
	}
	O = dM
cb:
	hI = m.G1
	if hI == 0 {
		goto cc
	}
cd:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(W == 1) != 0 {
		goto ce
	}
	b7 = D
cf:
	hM = m.G1
	if hM == 0 {
		goto cg
	}
	bd = b7
ch:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(W == 2) != 0 {
		goto ci
	}
	b8 = bd
cj:
	hQ = m.G1
	if hQ == 0 {
		goto ck
	}
	be = b8
cl:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(W == 3) != 0 {
		goto cm
	}
	b9 = be
cn:
	hU = m.G1
	if hU == 0 {
		goto co
	}
	X = b9
	bf = O
r:
	hV = m.G1
	if hV == 0 {
		goto cp
	}
	ca = bf
cq:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(W == 4) != 0 {
		goto cr
	}
	dP = X
cs:
	h0 = m.G1
	if h0 == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ia = m.G1
	if ia == 1 {
		n = C
		o = bb
		p = bc
		q = y
		s = w
		r = 3
		goto a
	}
	f = Y
	goto ax
bY:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 8
	hp = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(dG)))
	hr = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	k = hq
	dH = hr
	goto bZ
g:
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = ay
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 4
	h6 = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aw
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = ax
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 8
	Y = 0
	goto c
b0:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	W = hy
	goto b1
b2:
	b4 = dH
	goto b3
b4:
	hB = base.B2i32(k == 0)
	if k == 0 {
		X = k
		bf = hB
		goto r
	}
	dI = k & 2
	if dI != 0 {
		X = k
		bf = dI
		goto r
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(k)))
	dK = base.B2i32(dJ&31 != 10)
	if dJ&31 != 10 {
		D = k
		dM = dK
		goto b9
	}
	b5 = dK
	goto b5
b6:
	m.StepsLeft = b - 1
	hD = Fn7550(m, k)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		aw = k
		ax = b5
		ay = 0
		goto g
	}
	b6 = hD
	goto b7
b8:
	Y = b6
	goto c
ca:
	hH = *(*int32)(unsafe.Add(a, uint32(D)))
	O = hH&31 - 4
	goto cb
cc:
	switch O {
	case 0:
	default:
		X = D
		bf = O
		goto r
	case 10:
		be = D
		goto cl
	case 11:
		bd = D
		goto ch
	}
	goto cd
ce:
	m.StepsLeft = b - 1
	hK = Fn7487(m, D)
	a = m.M
	b = m.StepsLeft
	dN = 1
	hL = m.G1
	if hL == dN {
		aw = D
		ax = O
		ay = dN
		goto g
	}
	b7 = hK
	goto cf
cg:
	Y = b7
	goto c
ci:
	m.StepsLeft = b - 1
	hO = Fn8714(m, bd)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		aw = bd
		ax = O
		ay = 2
		goto g
	}
	b8 = hO
	goto cj
ck:
	Y = b8
	goto c
cm:
	m.StepsLeft = b - 1
	hS = Fn4549(m, be)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		aw = be
		ax = O
		ay = 3
		goto g
	}
	b9 = hS
	goto cn
co:
	Y = b9
	goto c
cp:
	hW = *(*int32)(unsafe.Add(a, _consts[27]))
	ca = hW
	goto cq
cr:
	dO = 0
	m.StepsLeft = b - 1
	hY = Fn10915(m, X, ca, dO, dO)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		aw = X
		ax = ca
		ay = 4
		goto g
	}
	dP = hY
	goto cs
ct:
	Y = dP
	goto c
ay:
	bg = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bg == 0 {
		goto E
	}
	if bg&3 != 0 {
		goto E
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bg)))
	if ic&31 == 4 {
		u = f
		goto b
	}
E:
	cb = *(*int32)(unsafe.Add(a, uint32(C+16)))
	if cb == 0 {
		u = f
		goto b
	}
	if cb&3 != 0 {
		u = f
		goto b
	}
	id = *(*int32)(unsafe.Add(a, uint32(cb)))
	if id&31 != 4 {
		u = f
		goto b
	}
	bh = base.B2i32(f == 0)
	az = bg
	goto az
aA:
	if bh != 0 {
		aA = bh
		aH = w
		goto o
	}
	dR = f & 3
	if dR != 0 {
		aA = dR
		aH = w
		goto o
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f)))
	dT = base.B2i32(dS&31 != 5)
	if dS&31 != 5 {
		aA = dT
		aH = w
		goto o
	}
	bi = dT
	goto aB
aC:
	dU = 0
	ih = m.G1
	if ih == 2 {
		goto cu
	}
	cd = f
	ce = dU
	cK = float64(0)
cv:
	io = m.G1
	ip = m.G1
	if ip == 2 {
		goto cw
	}
	dV = dU
cx:
	if base.B2i32(io == 0)|base.B2i32(dV == 0) != 0 {
		goto cy
	}
	eF = cK
cz:
	ix = m.G1
	if ix == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	iH = m.G1
	if iH == 1 {
		n = bi
		o = f
		p = az
		q = y
		s = w
		r = 4
		goto a
	}
	bD = eG
	goto aD
cu:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 16
	il = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(cc)))
	lL = *(*float64)(unsafe.Add(a, uint32(cc)+8))
	in = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	cd = im
	ce = in
	cK = lL
	goto cv
cB:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = dX
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = cd
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = ce
	*(*float64)(unsafe.Add(a, uint32(cf)+8)) = cK
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 16
	eG = float64(0)
	goto F
cw:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	dV = iv
	goto cx
cy:
	dW = 1
	dX = 0
	m.StepsLeft = b - 1
	lM = Fn7716(m, cd, ce, dW, dX)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == dW {
		goto cB
	}
	eF = lM
	goto cz
cA:
	eG = eF
	goto F
aE:
	bj = 0
	iJ = m.G1
	if iJ == 2 {
		goto cC
	}
	cL = bD
	dY = bj
	dZ = bj
	d0 = bj
cD:
	iR = m.G1
	if iR == 2 {
		goto cE
	}
	cg = bj
cF:
	iY = m.G1
	if iY == 0 {
		goto cG
	}
	bl = dY
	bm = dZ
	ci = d0
cH:
	i1 = m.G1
	d2 = 0
	if base.B2i32(i1 == d2)|base.B2i32(cg == d2) != 0 {
		goto cI
	}
	E = bl
cJ:
	i4 = m.G1
	if i4 == 0 {
		goto cK
	}
	cj = bm
cL:
	i5 = m.G1
	if i5 == 0 {
		goto cM
	}
cN:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(cg == 1) != 0 {
		goto cO
	}
m:
	i9 = m.G1
	if i9 == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	jj = m.G1
	if jj == 1 {
		n = bi
		o = f
		p = az
		q = y
		s = bD
		r = 5
		goto a
	}
	ck = d7
	goto aF
cC:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 20
	iN = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(iN)))
	lN = *(*float64)(unsafe.Add(a, uint32(bk)))
	iO = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	iQ = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	cL = lN
	dY = iQ
	dZ = iO
	d0 = iP
	goto cD
H:
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = d6
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 4
	jf = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*float64)(unsafe.Add(a, uint32(bn))) = cL
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = d4
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = d5
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = ci
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 20
	d7 = 0
	goto G
cE:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	cg = iX
	goto cF
cG:
	iZ = m.G0
	ch = iZ - 16
	m.G0 = ch
	m.StepsLeft = b - 1
	d1 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = d1
	i0 = *(*int32)(unsafe.Add(a, _consts[30]))
	bl = d1
	bm = i0
	ci = ch
	goto cH
cI:
	m.StepsLeft = b - 1
	i2 = Fn5664(m, bl, bm, 4, 20)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		d4 = bl
		d5 = bm
		d6 = 0
		goto H
	}
	E = i2
	goto cJ
cK:
	*(*float64)(unsafe.Add(a, uint32(E+12))) = cL
	cj = base.B2i32(E == 0)
	goto cL
cM:
	if cj != 0 {
		goto m
	}
	if E&3 != 0 {
		goto m
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if i6&8 != 0 {
		goto m
	}
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn10641(m, E)
	a = m.M
	b = m.StepsLeft
	d3 = 1
	i8 = m.G1
	if i8 == d3 {
		d4 = E
		d5 = cj
		d6 = d3
		goto H
	}
	goto m
cP:
	m.G0 = ci + 16
	d7 = E
	goto G
aG:
	m.StepsLeft = b
	return ck
aH:
	d8 = 0
	m.StepsLeft = b - 1
	jm = Fn10915(m, f, 3505, d8, d8)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		n = aA
		o = f
		p = az
		q = y
		s = aH
		r = 6
		goto a
	}
	cl = jm
	goto aI
aJ:
	m.StepsLeft = b
	return cl
aK:
	jq = *(*int32)(unsafe.Add(a, uint32(z+16)))
	bo = jq
	goto aL
aM:
	d9 = 0
	js = m.G1
	if js == 2 {
		goto cQ
	}
	l = bo
	eb = d9
cR:
	jz = m.G1
	if jz == 2 {
		goto cS
	}
	aa = d9
cT:
	jG = m.G1
	if jG != 0 {
		goto cU
	}
	cm = l & 1
cV:
	jH = m.G1
	if cm|jH == 0 {
		goto cW
	}
	cn = cm
cX:
	jJ = m.G1
	ef = 0
	if base.B2i32(jJ == ef)|base.B2i32(aa == ef) != 0 {
		goto cY
	}
	co = l
cZ:
	jM = m.G1
	if jM == 0 {
		goto c0
	}
	G = co
	eg = cn
c1:
	jN = m.G1
	if jN == 0 {
		goto c2
	}
	P = eg
c3:
	jP = m.G1
	if jP == 0 {
		goto c4
	}
c5:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(aa == 1) != 0 {
		goto c6
	}
	cp = G
c7:
	jT = m.G1
	if jT == 0 {
		goto c8
	}
	bp = cp
c9:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(aa == 2) != 0 {
		goto da
	}
	cq = bp
db:
	jX = m.G1
	if jX == 0 {
		goto dc
	}
	bq = cq
dd:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(aa == 3) != 0 {
		goto de
	}
	cr = bq
df:
	j1 = m.G1
	if j1 == 0 {
		goto dg
	}
	ab = cr
	br = P
s:
	j2 = m.G1
	if j2 == 0 {
		goto dh
	}
	cs = br
di:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(aa == 4) != 0 {
		goto dj
	}
	ej = ab
dk:
	j7 = m.G1
	if j7 == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	kh = m.G1
	if kh == 1 {
		n = z
		o = bo
		p = Z
		q = F
		s = x
		r = 7
		goto a
	}
	g = ac
	goto aN
cQ:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 8
	jw = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(jw)))
	jx = *(*int32)(unsafe.Add(a, uint32(ea)))
	jy = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	l = jx
	eb = jy
	goto cR
h:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = aE
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 4
	kd = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = aC
	*(*int32)(unsafe.Add(a, uint32(ek)+4)) = aD
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 8
	ac = 0
	goto d
cS:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	aa = jF
	goto cT
cU:
	cm = eb
	goto cV
cW:
	jI = base.B2i32(l == 0)
	if l == 0 {
		ab = l
		br = jI
		goto s
	}
	ec = l & 2
	if ec != 0 {
		ab = l
		br = ec
		goto s
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l)))
	ee = base.B2i32(ed&31 != 10)
	if ed&31 != 10 {
		G = l
		eg = ee
		goto c1
	}
	cn = ee
	goto cX
cY:
	m.StepsLeft = b - 1
	jK = Fn7550(m, l)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		aC = l
		aD = cn
		aE = 0
		goto h
	}
	co = jK
	goto cZ
c0:
	ac = co
	goto d
c2:
	jO = *(*int32)(unsafe.Add(a, uint32(G)))
	P = jO&31 - 4
	goto c3
c4:
	switch P {
	case 0:
	default:
		ab = G
		br = P
		goto s
	case 10:
		bq = G
		goto dd
	case 11:
		bp = G
		goto c9
	}
	goto c5
c6:
	m.StepsLeft = b - 1
	jR = Fn7487(m, G)
	a = m.M
	b = m.StepsLeft
	eh = 1
	jS = m.G1
	if jS == eh {
		aC = G
		aD = P
		aE = eh
		goto h
	}
	cp = jR
	goto c7
c8:
	ac = cp
	goto d
da:
	m.StepsLeft = b - 1
	jV = Fn8714(m, bp)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		aC = bp
		aD = P
		aE = 2
		goto h
	}
	cq = jV
	goto db
dc:
	ac = cq
	goto d
de:
	m.StepsLeft = b - 1
	jZ = Fn4549(m, bq)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		aC = bq
		aD = P
		aE = 3
		goto h
	}
	cr = jZ
	goto df
dg:
	ac = cr
	goto d
dh:
	j3 = *(*int32)(unsafe.Add(a, _consts[27]))
	cs = j3
	goto di
dj:
	ei = 0
	m.StepsLeft = b - 1
	j5 = Fn10915(m, ab, cs, ei, ei)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		aC = ab
		aD = cs
		aE = 4
		goto h
	}
	ej = j5
	goto dk
dl:
	ac = ej
	goto d
aO:
	bs = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if bs == 0 {
		u = g
		goto b
	}
	if bs&3 != 0 {
		u = g
		goto b
	}
	kj = *(*int32)(unsafe.Add(a, uint32(bs)))
	if kj&31 != 4 {
		u = g
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(z+16)))
	if ct == 0 {
		goto I
	}
	if ct&3 != 0 {
		goto I
	}
	kk = *(*int32)(unsafe.Add(a, uint32(ct)))
	if kk&31 == 4 {
		u = g
		goto b
	}
I:
	bt = base.B2i32(g == 0)
	bu = bs
	goto aP
aQ:
	if bt != 0 {
		aF = bt
		bF = x
		goto p
	}
	el = g & 3
	if el != 0 {
		aF = el
		bF = x
		goto p
	}
	em = *(*int32)(unsafe.Add(a, uint32(g)))
	en = base.B2i32(em&31 != 5)
	if em&31 != 5 {
		aF = en
		bF = x
		goto p
	}
	bv = en
	goto aR
aS:
	eo = 0
	kn = m.G1
	if kn == 2 {
		goto dm
	}
	cv = g
	cw = eo
	cM = float64(0)
dn:
	ku = m.G1
	kv = m.G1
	if kv == 2 {
		goto do
	}
	ep = eo
dp:
	if base.B2i32(ku == 0)|base.B2i32(ep == 0) != 0 {
		goto dq
	}
	eH = cM
dr:
	kD = m.G1
	if kD == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	kN = m.G1
	if kN == 1 {
		n = bv
		o = g
		p = bu
		q = F
		s = x
		r = 8
		goto a
	}
	bE = eI
	goto aT
dm:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 16
	kr = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = *(*int32)(unsafe.Add(a, uint32(cu)))
	lO = *(*float64)(unsafe.Add(a, uint32(cu)+8))
	kt = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	cv = ks
	cw = kt
	cM = lO
	goto dn
dt:
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = er
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 4
	kJ = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cv
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = cw
	*(*float64)(unsafe.Add(a, uint32(cx)+8)) = cM
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 16
	eI = float64(0)
	goto J
do:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 4
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	ep = kB
	goto dp
dq:
	eq = 1
	er = 0
	m.StepsLeft = b - 1
	lP = Fn7716(m, cv, cw, eq, er)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == eq {
		goto dt
	}
	eH = lP
	goto dr
ds:
	eI = eH
	goto J
aU:
	bw = 0
	kP = m.G1
	if kP == 2 {
		goto du
	}
	cN = bE
	es = bw
	et = bw
	eu = bw
dv:
	kX = m.G1
	if kX == 2 {
		goto dw
	}
	cy = bw
dx:
	k4 = m.G1
	if k4 == 0 {
		goto dy
	}
	by = es
	bz = et
	cA = eu
dz:
	k7 = m.G1
	ew = 0
	if base.B2i32(k7 == ew)|base.B2i32(cy == ew) != 0 {
		goto dA
	}
	H = by
dB:
	la = m.G1
	if la == 0 {
		goto dC
	}
	cB = bz
dD:
	lb = m.G1
	if lb == 0 {
		goto dE
	}
dF:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(cy == 1) != 0 {
		goto dG
	}
n:
	lf = m.G1
	if lf == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	lp = m.G1
	if lp == 1 {
		n = bv
		o = g
		p = bu
		q = F
		s = bE
		r = 9
		goto a
	}
	cC = eB
	goto aV
du:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 20
	kT = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(kT)))
	lQ = *(*float64)(unsafe.Add(a, uint32(bx)))
	kU = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	kV = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	kW = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	cN = lQ
	es = kW
	et = kU
	eu = kV
	goto dv
L:
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = eA
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + 4
	ll = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*float64)(unsafe.Add(a, uint32(bA))) = cN
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = ey
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = ez
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = cA
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 20
	eB = 0
	goto K
dw:
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 - 4
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	cy = k3
	goto dx
dy:
	k5 = m.G0
	cz = k5 - 16
	m.G0 = cz
	m.StepsLeft = b - 1
	ev = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = ev
	k6 = *(*int32)(unsafe.Add(a, _consts[30]))
	by = ev
	bz = k6
	cA = cz
	goto dz
dA:
	m.StepsLeft = b - 1
	k8 = Fn5664(m, by, bz, 4, 20)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		ey = by
		ez = bz
		eA = 0
		goto L
	}
	H = k8
	goto dB
dC:
	*(*float64)(unsafe.Add(a, uint32(H+12))) = cN
	cB = base.B2i32(H == 0)
	goto dD
dE:
	if cB != 0 {
		goto n
	}
	if H&3 != 0 {
		goto n
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if lc&8 != 0 {
		goto n
	}
	goto dF
dG:
	m.StepsLeft = b - 1
	Fn10641(m, H)
	a = m.M
	b = m.StepsLeft
	ex = 1
	le = m.G1
	if le == ex {
		ey = H
		ez = cB
		eA = ex
		goto L
	}
	goto n
dH:
	m.G0 = cA + 16
	eB = H
	goto K
aW:
	m.StepsLeft = b
	return cC
aX:
	eC = 0
	m.StepsLeft = b - 1
	ls = Fn10915(m, g, 3505, eC, eC)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		n = aF
		o = g
		p = bu
		q = F
		s = bF
		r = 10
		goto a
	}
	eD = ls
	goto aY
aZ:
	m.StepsLeft = b
	return eD
a0:
	m.StepsLeft = b
	return u
}
func Fn4557(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, a7, a8, a9, ba, bb, am, bc, bd, c, an, be, bf, bg, bh, bi int32
	var bj, bk, i, bl, D, bm, bn, ao, ap, aq, E, bo, ar, F, bp, bq int32
	var br, bs, bt, G, bu, bv, bw, j, as, H, bx, by, bz, bA, bB, bC int32
	var bD, I, bE, s, bF, at, J, au, av, K, L, bG, aw, bH, bI, N int32
	var bJ, k, ax, bK, l, O, bL, bM, bN, bO, ay, bP, az, t, bQ, aA int32
	var aB, aC, aD, bR, bS, bT, bU, bV, bW, P, bX, bY, bZ, u, b0, Q int32
	var b1, e, aE, b2, b3, g, b4, b5, R, b6, b7, b8, b9, ca, v, cb int32
	var cc, cd, S, aF, aG, ce, cf, cg, ch, ci, cj, ck, T, cl, cm, U int32
	var aH, cn, w, x, V, co, aI, cp, cq, f, cr, W, cs, ct, cu, aJ int32
	var cv, cw, aK, aL, aM, cx, cy, cz, cA, cB, cC, y, cD, cE, cF, aN int32
	var aO, cG, X, cH, z, cI, Y, cJ, cK, cL, cM, cN, Z, cO, cP, cQ int32
	var d, aP, aQ, cR, cS, cT, cU, cV, cW, cX, aa, cY, aR, h, ab, cZ int32
	var c0, c1, aS, aT, ac, c2, aU, c3, c4, ad, c5, aV, o, c6, c7, A int32
	var ae, c8, c9, aW, da, aX, af, db, aY, aZ, a0, a1, dc, dd, de, df int32
	var dg, dh, ag, di, dj, dk, a2, dl, ah, dm, B, dn, do, dp, ai, dq int32
	var n, C, dr, ds, aj, dt, a3, du, dv, a4, dw, p, q, r, dx, dy int32
	var dz, dA, dB, dC, a5, dD, dE, dF int32
	var dG, a6, dH, ak float64
	al = 0
	a7 = m.G1
	if a7 == 2 {
		goto n
	}
	c = l0
	an = al
o:
	be = m.G1
	if be == 2 {
		goto p
	}
	i = al
q:
	bl = m.G1
	if bl != 0 {
		goto r
	}
	D = c & 1
s:
	bm = m.G1
	if D|bm == 0 {
		goto t
	}
	E = D
u:
	bo = m.G1
	ar = 0
	if base.B2i32(bo == ar)|base.B2i32(i == ar) != 0 {
		goto v
	}
	Q = c
w:
	b1 = m.G1
	if b1 == 0 {
		goto x
	}
	e = Q
	aE = E
y:
	b2 = m.G1
	if b2 == 0 {
		goto z
	}
	g = aE
A:
	b4 = m.G1
	if b4 == 0 {
		goto B
	}
C:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	X = e
E:
	cH = m.G1
	if cH == 0 {
		goto F
	}
	z = X
G:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(i == 2) != 0 {
		goto H
	}
	ah = z
I:
	dm = m.G1
	if dm == 0 {
		goto J
	}
	B = ah
K:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(i == 3) != 0 {
		goto L
	}
	ai = B
M:
	dq = m.G1
	if dq == 0 {
		goto N
	}
	n = ai
	C = g
e:
	dr = m.G1
	if dr == 0 {
		goto O
	}
	aj = C
P:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(i == 4) != 0 {
		goto Q
	}
	a4 = n
R:
	dw = m.G1
	if dw == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 8
	bb = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	bd = *(*int32)(unsafe.Add(a, uint32(am)+4))
	c = bc
	an = bd
	goto o
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = r
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = p
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = q
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 8
	m.StepsLeft = b
	return 0
p:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	i = bk
	goto q
r:
	D = an
	goto s
t:
	bn = base.B2i32(c == 0)
	if c == 0 {
		n = c
		C = bn
		goto e
	}
	ao = c & 2
	if ao != 0 {
		n = c
		C = ao
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = base.B2i32(ap&31 != 10)
	if ap&31 != 10 {
		e = c
		aE = aq
		goto y
	}
	E = aq
	goto u
v:
	F = 0
	bp = m.G1
	if bp == 2 {
		goto T
	}
	j = c
	as = F
	H = F
U:
	bx = m.G1
	if bx == 2 {
		goto V
	}
	I = F
W:
	bE = m.G1
	if bE != 0 {
		goto X
	}
	s = base.B2i32(j&1 == 0)
Y:
	bF = m.G1
	if bF == 0 {
		goto Z
	}
	K = j
	L = s
aa:
	bG = m.G1
	aw = 0
	if base.B2i32(bG == aw)|base.B2i32(I == aw) != 0 {
		goto ab
	}
	N = K
ac:
	bJ = m.G1
	if bJ == 0 {
		goto ad
	}
	k = N
	ax = L
ae:
	bK = m.G1
	if bK == 0 {
		goto af
	}
	l = ax
	O = H
ag:
	bL = m.G1
	if bL == 0 {
		goto ah
	}
ai:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(I == 1) != 0 {
		goto aj
	}
	az = l
ak:
	t = az
f:
	bQ = m.G1
	if bQ == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b0 = m.G1
	if b0 == 1 {
		p = c
		q = E
		r = 0
		goto a
	}
	Q = u
	goto w
T:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 12
	bt = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(G)))
	bv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	j = bu
	as = bw
	H = bv
	goto U
g:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aD
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aA
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aC
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 12
	u = 0
	goto b
V:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	I = bD
	goto W
X:
	s = as
	goto Y
Z:
	if s != 0 {
		k = j
		ax = s
		goto ae
	}
	at = j >> 31
	J = j>>1 ^ at - at
	au = base.B2i32(1073741823 < uint32(J))
	if au != 0 {
		K = J
		L = au
		goto aa
	}
	av = 1
	u = J<<(uint(av)%32) | av
	goto b
ab:
	m.StepsLeft = b - 1
	bH = Fn4257(m, 1073741824)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		aA = K
		aB = L
		aC = H
		aD = 0
		goto g
	}
	N = bH
	goto ac
ad:
	u = N
	goto b
af:
	l = 2
	O = base.B2i32(k == 0)
	goto ag
ah:
	if O != 0 {
		t = l
		goto f
	}
	if k&2 != 0 {
		t = l
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if bM&31 != 10 {
		t = l
		goto f
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	bO = Fn4342(m, k)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bP = m.G1
	if bP == ay {
		aA = k
		aB = l
		aC = O
		aD = ay
		goto g
	}
	az = bO
	goto ak
al:
	u = t
	goto b
x:
	m.StepsLeft = b
	return Q
z:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	g = b3&31 - 4
	goto A
B:
	switch g {
	case 0:
	default:
		n = e
		C = g
		goto e
	case 10:
		B = e
		goto K
	case 11:
		z = e
		goto G
	}
	goto C
D:
	R = 0
	b6 = m.G1
	if b6 == 2 {
		goto am
	}
	S = e
	aF = R
	aG = R
	a6 = float64(0)
an:
	ce = m.G1
	if ce == 2 {
		goto ao
	}
	T = R
ap:
	cl = m.G1
	if cl == 0 {
		goto aq
	}
	w = S
	x = aF
	V = aG
	ak = a6
ar:
	co = m.G1
	aI = 0
	if base.B2i32(co == aI)|base.B2i32(T == aI) != 0 {
		goto as
	}
	f = w
at:
	cr = m.G1
	if cr == 0 {
		goto au
	}
	W = x
av:
	cs = m.G1
	if cs == 0 {
		goto aw
	}
ax:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(T == 1) != 0 {
		goto ay
	}
c:
	cw = m.G1
	if cw == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aO = 1
	cG = m.G1
	if cG == aO {
		p = e
		q = g
		r = aO
		goto a
	}
	X = aN
	goto E
am:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 20
	ca = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(v)))
	dG = *(*float64)(unsafe.Add(a, uint32(v)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+8))
	S = cb
	aF = cc
	aG = cd
	a6 = dG
	goto an
i:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aM
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = V
	*(*float64)(unsafe.Add(a, uint32(y)+12)) = ak
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 20
	aN = 0
	goto h
ao:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	T = ck
	goto ap
aq:
	cm = m.G0
	U = cm - 16
	m.G0 = U
	dH = *(*float64)(unsafe.Add(a, uint32(S+12)))
	m.StepsLeft = b - 1
	aH = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aH
	cn = *(*int32)(unsafe.Add(a, _consts[30]))
	w = aH
	x = cn
	V = U
	ak = dH
	goto ar
as:
	m.StepsLeft = b - 1
	cp = Fn5664(m, w, x, 4, 20)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		aK = w
		aL = x
		aM = 0
		goto i
	}
	f = cp
	goto at
au:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = base.F64_abs(ak)
	W = base.B2i32(f == 0)
	goto av
aw:
	if W != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ct&8 != 0 {
		goto c
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn10641(m, f)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cv = m.G1
	if cv == aJ {
		aK = f
		aL = W
		aM = aJ
		goto i
	}
	goto c
az:
	m.G0 = V + 16
	aN = f
	goto h
F:
	m.StepsLeft = b
	return X
H:
	Y = 0
	cJ = m.G1
	if cJ == 2 {
		goto aA
	}
	d = z
	aP = Y
	aQ = Y
aB:
	cR = m.G1
	if cR == 2 {
		goto aC
	}
	aa = Y
aD:
	cY = m.G1
	if cY == 0 {
		goto aE
	}
	h = aP
	ab = aQ
aF:
	cZ = m.G1
	if cZ == 0 {
		goto aG
	}
	ac = ab
aH:
	c2 = m.G1
	aU = 0
	if base.B2i32(c2 == aU)|base.B2i32(aa == aU) != 0 {
		goto aI
	}
	ad = ac
aJ:
	c5 = m.G1
	if c5 == 0 {
		goto aK
	}
	A = d
	ae = h
aL:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(aa == 1) != 0 {
		goto aM
	}
	aX = A
aN:
	af = aX
j:
	db = m.G1
	if db == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dl = m.G1
	if dl == 1 {
		p = z
		q = g
		r = 2
		goto a
	}
	ah = a2
	goto I
aA:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 12
	cN = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(Z)))
	cP = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	d = cO
	aP = cQ
	aQ = cP
	goto aB
l:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = a1
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aY
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = a0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	a2 = 0
	goto k
aC:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aa = cX
	goto aD
aE:
	aR = *(*int32)(unsafe.Add(a, uint32(d+12)))
	h = aR
	ab = base.B2i32(aR&1 == 0)
	goto aF
aG:
	if ab == 0 {
		goto aP
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	aS = c1 & 32
	if aS != 0 {
		af = d
		goto j
	}
	aT = aS
aQ:
	ac = aT
	goto aH
aP:
	c0 = base.B2i32(h < 0)
	if h < 0 {
		aT = c0
		goto aQ
	}
	af = d
	goto j
aI:
	m.StepsLeft = b - 1
	c3 = Fn7550(m, h)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aY = d
		aZ = h
		a0 = ac
		a1 = 0
		goto l
	}
	ad = c3
	goto aJ
aK:
	if d == 0 {
		goto m
	}
	if d&3 != 0 {
		goto m
	}
	o = d + 4
d:
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	c7 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	A = c7
	ae = c6
	goto aL
m:
	switch d {
	case 0:
		o = 28518452
		goto d
	default:
	case 2:
		goto aR
	case 6:
		goto aS
	}
	if d&1 != 0 {
		goto aT
	}
	aV = 28520028
aU:
	o = aV
	goto d
aS:
	o = 28518448
	goto d
aR:
	o = 28518444
	goto d
aT:
	aV = 28518380
	goto aU
aM:
	m.StepsLeft = b - 1
	c9 = Fn8701(m, ae, ad, A)
	a = m.M
	b = m.StepsLeft
	aW = 1
	da = m.G1
	if da == aW {
		aY = A
		aZ = ae
		a0 = ad
		a1 = aW
		goto l
	}
	aX = c9
	goto aN
aO:
	a2 = af
	goto k
J:
	m.StepsLeft = b
	return ah
L:
	m.StepsLeft = b - 1
	do = Fn4549(m, B)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		p = B
		q = g
		r = 3
		goto a
	}
	ai = do
	goto M
N:
	m.StepsLeft = b
	return ai
O:
	ds = *(*int32)(unsafe.Add(a, _consts[27]))
	aj = ds
	goto P
Q:
	a3 = 0
	m.StepsLeft = b - 1
	du = Fn10915(m, n, aj, a3, a3)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		p = n
		q = aj
		r = 4
		goto a
	}
	a4 = du
	goto R
S:
	m.StepsLeft = b
	return a4
}
func Fn5906(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, df, dg, dh, di, dj, x, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, bh, aV, D, E, bi, aW, bj, ar, P, J, F, dv, dw, dx int32
	var dy, dz, dA, dB, d, dC, dD, aX, aY, bk, as, dE, aZ, bl, dF, at int32
	var a0, dG, a1, au, dH, dI, bm, dJ, dK, dL, dM, bn, dN, bo, dO, bp int32
	var bq, G, H, I, a2, dP, br, bs, dQ, dR, dS, dT, dU, dV, dW, bt int32
	var dX, dY, dZ, d0, d1, d2, d3, bu, d4, d5, av, d6, bv, d7, d8, a3 int32
	var d9, ea, eb, ec, ed, ee, bw, ef, eg, eh, ei, ej, bx, ek, c, el int32
	var by, em, en, eo, ep, eq, er, es, bz, et, eu, ev, ew, ex, ey, ez int32
	var bA, eA, eB, aw, eC, bB, eD, eE, a4, eF, eG, eH, eI, eJ, eK, bC int32
	var eL, eM, eN, eO, eP, bD, bE, eQ, e, eR, bF, eS, eT, eU, eV, eW int32
	var eX, eY, bG, eZ, e0, e1, e2, e3, e4, e5, bH, e6, e7, ax, e8, bI int32
	var e9, fa, a5, fb, fc, fd, fe, ff, fg, bJ, fh, fi, fj, fk, fl, bK int32
	var fm, f, fn, bL, fo, fp, fq, fr, fs, ft, fu, bM, fv, fw, fx, fy int32
	var fz, fA, fB, bN, fC, fD, ay, fE, bO, fF, fG, a6, fH, fI, fJ, fK int32
	var fL, fM, bP, fN, fO, fP, fQ, fR, bQ, fS, s, fT, bR, fU, fV, fW int32
	var fX, fY, fZ, f0, bS, f1, f2, f3, f4, f5, f6, f7, bT, f8, f9, az int32
	var ga, bU, gb, gc, a7, gd, ge, gf, gg, gh, gi, bV, gj, gk, gl, gm int32
	var gn, bW, gp, t, u, bX, aA, aB, v, gq, gr, Q, gs, bY, gt, gu int32
	var gv, R, gw, bZ, S, T, b0, gx, gy, b1, gz, gA, gB, gC, gD, b2 int32
	var gE, gF, aC, b3, gG, gH, gI, gJ, gK, gL, gM, b4, gN, gO, aD, gP int32
	var b5, a8, gQ, gR, K, gS, b6, gT, b7, gU, gV, gW, gX, gY, gZ, b8 int32
	var g0, g1, g2, b9, g3, ca, aE, g4, g5, g6, cb, cc, cd, aF, g7, ce int32
	var g8, U, V, g9, cf, ha, hb, hc, W, hd, cg, X, Y, ch, he, hf int32
	var ci, hg, hh, hi, hj, hk, cj, hl, hm, aG, ck, hn, ho, hp, hq, hr int32
	var hs, ht, cl, hu, hv, aH, hw, cm, a9, hx, hy, L, hz, cn, hA, co int32
	var hB, hC, hD, hE, hF, hG, cp, hH, hI, hJ, cq, hK, cr, aI, hL, hM int32
	var hN, cs, ct, cu, aJ, hO, cv, hP, Z, aa, hQ, cw, hR, hS, hT, ab int32
	var hU, cx, ac, ad, cy, hV, hW, cz, hX, hY, hZ, h0, h1, cA, h2, h3 int32
	var aK, cB, h4, h5, h6, h7, h8, h9, ia, cC, ib, ic, aL, id, cD, ba int32
	var ie, ig, N, ih, cE, ii, cF, ij, ik, il, im, in, io, cG, ip, iq int32
	var ir, cH, is, cI, aM, it, iu, iv, cJ, cK, cL, aN, iw, cM, ix, ae int32
	var af, iy, cN, iz, iA, iB, ag, iC, cO, ah, ai, cP, iD, iE, cQ, iF int32
	var iG, iH, iI, iJ, cR, iK, iL, aO, cS, iM, iN, iO, iP, iQ, iR, iS int32
	var cT, iT, iU, aP, iV, cU, bb, iW, iX, O, iY, cV, iZ, cW, i0, i1 int32
	var i2, i3, i4, i5, cX, i6, i7, i8, cY, i9, cZ, aQ, ja, jb, jc, c0 int32
	var z, A, jd, c1, aR, c2, c3, B, C, je, jf, aj, jg, c4, jh, ji int32
	var jj, bc, jk, ak, jl, jm, c5, aS, jn, jo, jp, c6, jq, jr, al, js int32
	var c7, jt, ju, jv, bd, jw, am, jx, jy, c8, aT, jz, jA, jB, c9, jC int32
	var jD, an, jE, da, jF, jG, jH, be, jI, ao, jJ, jK, db, aU, jL, jM int32
	var jN, dc, jO, jP, ap, jQ, dd, jR, jS, jT, bf, jU, aq, jV, jW, de int32
	var bg, jX, jY, jZ, j0, g, h, i, j, k, l, n, o, p, q, r int32
	var j1, j2, j3, j4, j5, j6, y, j7, j8, j9 int32
	_, _ = jb, jY
	w = 0
	df = m.G1
	if df == 2 {
		goto l
	}
	bh = l0
	aV = w
	D = w
	E = w
	bi = w
	aW = w
	bj = w
	ar = w
	P = w
	J = w
	F = w
m:
	dv = m.G1
	if dv == 2 {
		goto n
	}
	d = w
o:
	dC = m.G1
	if dC == 0 {
		goto p
	}
	G = bh
	H = aV
	I = bi
	a2 = bj
q:
	dP = m.G1
	br = 0
	if base.B2i32(dP == br)|base.B2i32(d == br) != 0 {
		goto r
	}
	c = aW
s:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
	e = ar
u:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(d == 2) != 0 {
		goto v
	}
	f = P
w:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(d == 3) != 0 {
		goto x
	}
	s = J
y:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(d == 4) != 0 {
		goto z
	}
	t = F
A:
	u = G
	bX = H
	aA = D
	aB = E
	v = I
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = m.G1
	if gq == 0 {
		goto C
	}
	Q = bX
D:
	gs = m.G1
	if Q != 0 {
		goto E
	}
	bY = 1
F:
	if bY != 0 {
		goto G
	}
	cc = Q
	cd = aA
	aF = aB
H:
	g7 = m.G1
	if g7 == 0 {
		goto I
	}
	U = cc
	V = cd
J:
	g9 = m.G1
	if V != 0 {
		goto K
	}
	cf = 1
L:
	if cf != 0 {
		goto M
	}
	ct = U
	cu = V
	aJ = aF
N:
	hO = m.G1
	if hO == 0 {
		goto O
	}
	Z = ct
	aa = cu
P:
	hQ = m.G1
	if aa != 0 {
		goto Q
	}
	cw = 1
R:
	if cw != 0 {
		goto S
	}
	cK = Z
	cL = aa
	aN = aJ
T:
	iw = m.G1
	if iw == 0 {
		goto U
	}
	ae = cK
	af = cL
V:
	iy = m.G1
	if af != 0 {
		goto W
	}
	cN = 1
X:
	if cN != 0 {
		goto Y
	}
	c0 = ae
	z = af
	A = aN
Z:
	jd = m.G1
	if jd == 0 {
		goto aa
	}
	c3 = u
	B = c0
	C = v
ab:
	je = m.G1
	if je == 0 {
		goto ac
	}
	aj = c3
ad:
	jg = m.G1
	if aj != 0 {
		goto ae
	}
	c4 = 1
af:
	if c4 != 0 {
		goto ag
	}
	ak = aj
ah:
	jl = m.G1
	if jl == 0 {
		goto ai
	}
	aS = ak
aj:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(d == 18) != 0 {
		goto ak
	}
	c6 = aS
al:
	jq = m.G1
	if jq == 0 {
		goto am
	}
	al = c6
an:
	js = m.G1
	if al != 0 {
		goto ao
	}
	c7 = 1
ap:
	if c7 != 0 {
		goto aq
	}
	am = al
ar:
	jx = m.G1
	if jx == 0 {
		goto as
	}
	aT = am
at:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(d == 20) != 0 {
		goto au
	}
	c9 = aT
av:
	jC = m.G1
	if jC == 0 {
		goto aw
	}
	an = c9
ax:
	jE = m.G1
	if an != 0 {
		goto ay
	}
	da = 1
az:
	if da != 0 {
		goto aA
	}
	ao = an
aB:
	jJ = m.G1
	if jJ == 0 {
		goto aC
	}
	aU = ao
aD:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(d == 22) != 0 {
		goto aE
	}
	dc = aU
aF:
	jO = m.G1
	if jO == 0 {
		goto aG
	}
	ap = dc
aH:
	jQ = m.G1
	if ap != 0 {
		goto aI
	}
	dd = 1
aJ:
	if dd != 0 {
		goto aK
	}
	aq = ap
aL:
	jV = m.G1
	if jV == 0 {
		goto aM
	}
	bg = aq
aN:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(d == 24) != 0 {
		goto aO
	}
aP:
	j0 = m.G1
	if j0 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 44
	dj = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(x)))
	dl = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(x)+16))
	do = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(x)+28))
	dr = *(*int32)(unsafe.Add(a, uint32(x)+32))
	ds = *(*int32)(unsafe.Add(a, uint32(x)+36))
	dt = *(*int32)(unsafe.Add(a, uint32(x)+40))
	du = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bh = dk
	aV = du
	D = dl
	E = dn
	bi = dm
	aW = do
	bj = dp
	ar = dq
	P = dr
	J = ds
	F = dt
	goto m
a:
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = r
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 4
	j6 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = a2
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = q
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 44
	m.StepsLeft = b
	return 0
n:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	d = dB
	goto o
p:
	dD = m.G0
	aX = dD - 16
	m.G0 = aX
	aY = 0
	bk = *(*int32)(unsafe.Add(a, _consts[31]))
	if bk == aY {
		goto aR
	}
	at = bk
	a0 = aV
aS:
	if at != 0 {
		goto aT
	}
aU:
	a1 = a0
	au = at
b:
	dH = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if dH == 1 {
		goto aV
	}
aW:
	if au == 0 {
		goto aX
	}
	bn = au + 328
aY:
	dN = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = dN
aZ:
	bp = a1
	bq = bo
a0:
	G = bq + 816
	H = bp
	I = 0
	a2 = aX
	goto q
a1:
	dO = *(*int32)(unsafe.Add(a, uint32(at+328)))
	bp = a0
	bq = dO
	goto a0
aR:
	as = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = as
	dE = base.B2i32(as == 0)
	if as == 0 {
		a1 = dE
		au = aY
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(as+28)))
	bl = base.B2i32(aZ == 0)
	if aZ == 0 {
		a1 = bl
		au = aY
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	at = dF
	a0 = bl
	goto aS
aT:
	dG = *(*int32)(unsafe.Add(a, _consts[33]))
	if dG == 0 {
		goto a1
	}
	goto aU
aV:
	dI = *(*int32)(unsafe.Add(a, _consts[34]))
	bm = dI + 616
	dJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if dJ != 0 {
		bn = bm
		goto aY
	}
	goto aW
aX:
	dK = *(*int32)(unsafe.Add(a, _consts[34]))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+32)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+328)))
	bo = dM
	goto aZ
r:
	bs = 0
	dQ = m.G1
	if dQ == 2 {
		goto a2
	}
	bt = bs
a3:
	dX = m.G1
	if dX == 2 {
		goto a4
	}
	bu = bs
a5:
	d4 = m.G1
	if d4 == 0 {
		goto a6
	}
	av = bt
a7:
	d6 = m.G1
	bv = 0
	if base.B2i32(d6 == bv)|base.B2i32(bu == bv) != 0 {
		goto a8
	}
	a3 = av
a9:
	d9 = m.G1
	if d9 == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ek = m.G1
	if ek == 1 {
		g = G
		h = H
		i = D
		j = E
		k = I
		l = aW
		n = ar
		o = P
		p = J
		q = F
		r = 0
		goto a
	}
	c = bx
	goto s
a2:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bt = dW
	goto a3
bb:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	bw = 4
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + bw
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = av
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + bw
	bx = 0
	goto c
a4:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bu = d3
	goto a5
a6:
	d5 = *(*int32)(unsafe.Add(a, _consts[35]))
	av = d5
	goto a7
a8:
	m.StepsLeft = b - 1
	d7 = Fn5665(m, av, 8, 40)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto bb
	}
	a3 = d7
	goto a9
ba:
	*(*int64)(unsafe.Add(a, uint32(a3+12))) = 2
	bx = a3
	goto c
t:
	by = 0
	em = m.G1
	if em == 2 {
		goto bc
	}
	bz = by
bd:
	et = m.G1
	if et == 2 {
		goto be
	}
	bA = by
bf:
	eA = m.G1
	if eA == 0 {
		goto bg
	}
	aw = bz
bh:
	eC = m.G1
	bB = 0
	if base.B2i32(eC == bB)|base.B2i32(bA == bB) != 0 {
		goto bi
	}
	a4 = aw
bj:
	eF = m.G1
	if eF == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bE = 1
	eQ = m.G1
	if eQ == bE {
		g = G
		h = H
		i = D
		j = E
		k = I
		l = c
		n = ar
		o = P
		p = J
		q = F
		r = bE
		goto a
	}
	e = bD
	goto u
bc:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bz = es
	goto bd
bl:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	bC = 4
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + bC
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = aw
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + bC
	bD = 0
	goto d
be:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	bA = ez
	goto bf
bg:
	eB = *(*int32)(unsafe.Add(a, _consts[35]))
	aw = eB
	goto bh
bi:
	m.StepsLeft = b - 1
	eD = Fn5665(m, aw, 8, 40)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto bl
	}
	a4 = eD
	goto bj
bk:
	*(*int64)(unsafe.Add(a, uint32(a4+12))) = 2
	bD = a4
	goto d
v:
	bF = 0
	eS = m.G1
	if eS == 2 {
		goto bm
	}
	bG = bF
bn:
	eZ = m.G1
	if eZ == 2 {
		goto bo
	}
	bH = bF
bp:
	e6 = m.G1
	if e6 == 0 {
		goto bq
	}
	ax = bG
br:
	e8 = m.G1
	bI = 0
	if base.B2i32(e8 == bI)|base.B2i32(bH == bI) != 0 {
		goto bs
	}
	a5 = ax
bt:
	fb = m.G1
	if fb == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fm = m.G1
	if fm == 1 {
		g = G
		h = H
		i = D
		j = E
		k = I
		l = c
		n = e
		o = P
		p = J
		q = F
		r = 2
		goto a
	}
	f = bK
	goto w
bm:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	bG = eY
	goto bn
bv:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = 0
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	bJ = 4
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + bJ
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = ax
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + bJ
	bK = 0
	goto e
bo:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	bH = e5
	goto bp
bq:
	e7 = *(*int32)(unsafe.Add(a, _consts[35]))
	ax = e7
	goto br
bs:
	m.StepsLeft = b - 1
	e9 = Fn5665(m, ax, 8, 40)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		goto bv
	}
	a5 = e9
	goto bt
bu:
	*(*int64)(unsafe.Add(a, uint32(a5+12))) = 2
	bK = a5
	goto e
x:
	bL = 0
	fo = m.G1
	if fo == 2 {
		goto bw
	}
	bM = bL
bx:
	fv = m.G1
	if fv == 2 {
		goto by
	}
	bN = bL
bz:
	fC = m.G1
	if fC == 0 {
		goto bA
	}
	ay = bM
bB:
	fE = m.G1
	bO = 0
	if base.B2i32(fE == bO)|base.B2i32(bN == bO) != 0 {
		goto bC
	}
	a6 = ay
bD:
	fH = m.G1
	if fH == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fS = m.G1
	if fS == 1 {
		g = G
		h = H
		i = D
		j = E
		k = I
		l = c
		n = e
		o = f
		p = J
		q = F
		r = 3
		goto a
	}
	s = bQ
	goto y
bw:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	bM = fu
	goto bx
bF:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = 0
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	bP = 4
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + bP
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = ay
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + bP
	bQ = 0
	goto f
by:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	bN = fB
	goto bz
bA:
	fD = *(*int32)(unsafe.Add(a, _consts[35]))
	ay = fD
	goto bB
bC:
	m.StepsLeft = b - 1
	fF = Fn5665(m, ay, 8, 40)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		goto bF
	}
	a6 = fF
	goto bD
bE:
	*(*int64)(unsafe.Add(a, uint32(a6+12))) = 2
	bQ = a6
	goto f
z:
	bR = 0
	fU = m.G1
	if fU == 2 {
		goto bG
	}
	bS = bR
bH:
	f1 = m.G1
	if f1 == 2 {
		goto bI
	}
	bT = bR
bJ:
	f8 = m.G1
	if f8 == 0 {
		goto bK
	}
	az = bS
bL:
	ga = m.G1
	bU = 0
	if base.B2i32(ga == bU)|base.B2i32(bT == bU) != 0 {
		goto bM
	}
	a7 = az
bN:
	gd = m.G1
	if gd == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gp = m.G1
	if gp == 1 {
		g = G
		h = H
		i = D
		j = E
		k = I
		l = c
		n = e
		o = f
		p = s
		q = F
		r = 4
		goto a
	}
	t = bW
	goto A
bG:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	bS = f0
	goto bH
bP:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = 0
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	bV = 4
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + bV
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = az
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + bV
	bW = 0
	goto g
bI:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	bT = f7
	goto bJ
bK:
	f9 = *(*int32)(unsafe.Add(a, _consts[35]))
	az = f9
	goto bL
bM:
	m.StepsLeft = b - 1
	gb = Fn5665(m, az, 8, 40)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		goto bP
	}
	a7 = gb
	goto bN
bO:
	*(*int64)(unsafe.Add(a, uint32(a7+12))) = 2
	bW = a7
	goto g
C:
	gr = *(*int32)(unsafe.Add(a, uint32(u)))
	Q = base.B2i32(gr == 0)
	goto D
E:
	bY = gs
	goto F
G:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(d == 5) != 0 {
		goto bQ
	}
	R = Q
bR:
	gw = m.G1
	if gw == 0 {
		goto bS
	}
	S = aA
	T = aB
bT:
	b0 = 1
	gx = m.G1
	if gx|T == 0 {
		aE = S<<(uint(b0)%32) | b0
		goto bU
	}
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(d == 6) != 0 {
		goto bV
	}
	ca = S
bW:
	aE = ca
bU:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(d == 7) != 0 {
		goto bX
	}
	cb = R
bY:
	cc = cb
	cd = aE
	aF = T
	goto H
bQ:
	m.StepsLeft = b - 1
	gu = Fn5920(m, v)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		g = u
		h = Q
		i = aA
		j = aB
		k = v
		l = c
		n = e
		o = f
		p = s
		q = t
		r = 5
		goto a
	}
	R = gu
	goto bR
bS:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	S = bZ
	T = base.B2i32(1073741823 < uint32(bZ))
	goto bT
bV:
	b1 = 0
	gz = m.G1
	if gz == 2 {
		goto bZ
	}
	aC = S
	b3 = b1
b0:
	gG = m.G1
	if gG == 2 {
		goto b1
	}
	b4 = b1
b2:
	gN = m.G1
	if gN == 0 {
		goto b3
	}
	aD = b3
b4:
	gP = m.G1
	b5 = 0
	if base.B2i32(gP == b5)|base.B2i32(b4 == b5) != 0 {
		goto b5
	}
	K = aD
b6:
	gS = m.G1
	if gS == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g3 = m.G1
	if g3 == 1 {
		g = u
		h = R
		i = S
		j = T
		k = v
		l = c
		n = e
		o = f
		p = s
		q = t
		r = 6
		goto a
	}
	ca = b9
	goto bW
bZ:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 8
	gD = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(b2)))
	gF = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	aC = gE
	b3 = gF
	goto b0
b8:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = 0
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aC
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = aD
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 8
	b9 = 0
	goto h
b1:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 4
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	b4 = gM
	goto b2
b3:
	gO = *(*int32)(unsafe.Add(a, _consts[23]))
	aD = gO
	goto b4
b5:
	a8 = 1
	m.StepsLeft = b - 1
	gQ = Fn4236(m, aD, a8, a8)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == a8 {
		goto b8
	}
	K = gQ
	goto b6
b7:
	b6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if b6&16384 != 0 {
		goto b9
	}
	gT = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = aC
	b7 = 1
ca:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = b7
	b9 = K
	goto h
b9:
	*(*int32)(unsafe.Add(a, uint32(K))) = b6&-16744449 | 32768
	b7 = aC
	goto ca
bX:
	m.StepsLeft = b - 1
	g5 = Fn6067(m, e, R, aE)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		g = u
		h = R
		i = aE
		j = T
		k = v
		l = c
		n = e
		o = f
		p = s
		q = t
		r = 7
		goto a
	}
	cb = g5
	goto bY
I:
	ce = u + 124
	g8 = *(*int32)(unsafe.Add(a, uint32(ce)))
	U = ce
	V = base.B2i32(g8 == 0)
	goto J
K:
	cf = g9
	goto L
M:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(d == 8) != 0 {
		goto cb
	}
	W = V
cc:
	hd = m.G1
	if hd == 0 {
		goto cd
	}
	X = U
	Y = aF
ce:
	ch = 1
	he = m.G1
	if he|Y == 0 {
		aI = X<<(uint(ch)%32) | ch
		goto cf
	}
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(d == 9) != 0 {
		goto cg
	}
	cr = X
ch:
	aI = cr
cf:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(d == 10) != 0 {
		goto ci
	}
	cs = aI
cj:
	ct = cs
	cu = W
	aJ = Y
	goto N
cb:
	m.StepsLeft = b - 1
	hb = Fn5920(m, v)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		g = u
		h = U
		i = V
		j = aF
		k = v
		l = c
		n = e
		o = f
		p = s
		q = t
		r = 8
		goto a
	}
	W = hb
	goto cc
cd:
	cg = *(*int32)(unsafe.Add(a, uint32(U)))
	X = cg
	Y = base.B2i32(1073741823 < uint32(cg))
	goto ce
cg:
	ci = 0
	hg = m.G1
	if hg == 2 {
		goto ck
	}
	aG = X
	ck = ci
cl:
	hn = m.G1
	if hn == 2 {
		goto cm
	}
	cl = ci
cn:
	hu = m.G1
	if hu == 0 {
		goto co
	}
	aH = ck
cp:
	hw = m.G1
	cm = 0
	if base.B2i32(hw == cm)|base.B2i32(cl == cm) != 0 {
		goto cq
	}
	L = aH
cr:
	hz = m.G1
	if hz == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hK = m.G1
	if hK == 1 {
		g = u
		h = X
		i = W
		j = Y
		k = v
		l = c
		n = e
		o = f
		p = s
		q = t
		r = 9
		goto a
	}
	cr = cq
	goto ch
ck:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 8
	hk = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(cj)))
	hm = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	aG = hl
	ck = hm
	goto cl
ct:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = 0
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aG
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = aH
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 8
	cq = 0
	goto i
cm:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	cl = ht
	goto cn
co:
	hv = *(*int32)(unsafe.Add(a, _consts[23]))
	aH = hv
	goto cp
cq:
	a9 = 1
	m.StepsLeft = b - 1
	hx = Fn4236(m, aH, a9, a9)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == a9 {
		goto ct
	}
	L = hx
	goto cr
cs:
	cn = *(*int32)(unsafe.Add(a, uint32(L)))
	if cn&16384 != 0 {
		goto cu
	}
	hA = *(*int32)(unsafe.Add(a, uint32(L+16)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = aG
	co = 1
cv:
	*(*int32)(unsafe.Add(a, uint32(L+12))) = co
	cq = L
	goto i
cu:
	*(*int32)(unsafe.Add(a, uint32(L))) = cn&-16744449 | 32768
	co = aG
	goto cv
ci:
	m.StepsLeft = b - 1
	hM = Fn6067(m, f, W, aI)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		g = u
		h = aI
		i = W
		j = Y
		k = v
		l = c
		n = e
		o = f
		p = s
		q = t
		r = 10
		goto a
	}
	cs = hM
	goto cj
O:
	cv = u + 248
	hP = *(*int32)(unsafe.Add(a, uint32(cv)))
	Z = cv
	aa = base.B2i32(hP == 0)
	goto P
Q:
	cw = hQ
	goto R
S:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(d == 11) != 0 {
		goto cw
	}
	ab = aa
cx:
	hU = m.G1
	if hU == 0 {
		goto cy
	}
	ac = Z
	ad = aJ
cz:
	cy = 1
	hV = m.G1
	if hV|ad == 0 {
		aM = ac<<(uint(cy)%32) | cy
		goto cA
	}
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(d == 12) != 0 {
		goto cB
	}
	cI = ac
cC:
	aM = cI
cA:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(d == 13) != 0 {
		goto cD
	}
	cJ = aM
cE:
	cK = cJ
	cL = ab
	aN = ad
	goto T
cw:
	m.StepsLeft = b - 1
	hS = Fn5920(m, v)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		g = u
		h = Z
		i = aa
		j = aJ
		k = v
		l = c
		n = e
		o = f
		p = s
		q = t
		r = 11
		goto a
	}
	ab = hS
	goto cx
cy:
	cx = *(*int32)(unsafe.Add(a, uint32(Z)))
	ac = cx
	ad = base.B2i32(1073741823 < uint32(cx))
	goto cz
cB:
	cz = 0
	hX = m.G1
	if hX == 2 {
		goto cF
	}
	aK = ac
	cB = cz
cG:
	h4 = m.G1
	if h4 == 2 {
		goto cH
	}
	cC = cz
cI:
	ib = m.G1
	if ib == 0 {
		goto cJ
	}
	aL = cB
cK:
	id = m.G1
	cD = 0
	if base.B2i32(id == cD)|base.B2i32(cC == cD) != 0 {
		goto cL
	}
	N = aL
cM:
	ih = m.G1
	if ih == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	is = m.G1
	if is == 1 {
		g = u
		h = ac
		i = ab
		j = ad
		k = v
		l = c
		n = e
		o = f
		p = s
		q = t
		r = 12
		goto a
	}
	cI = cH
	goto cC
cF:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 8
	h1 = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(h1)))
	h2 = *(*int32)(unsafe.Add(a, uint32(cA)))
	h3 = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	aK = h2
	cB = h3
	goto cG
cO:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = 0
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aK
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = aL
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 8
	cH = 0
	goto j
cH:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 4
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	cC = ia
	goto cI
cJ:
	ic = *(*int32)(unsafe.Add(a, _consts[23]))
	aL = ic
	goto cK
cL:
	ba = 1
	m.StepsLeft = b - 1
	ie = Fn4236(m, aL, ba, ba)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == ba {
		goto cO
	}
	N = ie
	goto cM
cN:
	cE = *(*int32)(unsafe.Add(a, uint32(N)))
	if cE&16384 != 0 {
		goto cP
	}
	ii = *(*int32)(unsafe.Add(a, uint32(N+16)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = aK
	cF = 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(N+12))) = cF
	cH = N
	goto j
cP:
	*(*int32)(unsafe.Add(a, uint32(N))) = cE&-16744449 | 32768
	cF = aK
	goto cQ
cD:
	m.StepsLeft = b - 1
	iu = Fn6067(m, s, ab, aM)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		g = u
		h = aM
		i = ab
		j = ad
		k = v
		l = c
		n = e
		o = f
		p = s
		q = t
		r = 13
		goto a
	}
	cJ = iu
	goto cE
U:
	cM = u + 372
	ix = *(*int32)(unsafe.Add(a, uint32(cM)))
	ae = cM
	af = base.B2i32(ix == 0)
	goto V
W:
	cN = iy
	goto X
Y:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(d == 14) != 0 {
		goto cR
	}
	ag = af
cS:
	iC = m.G1
	if iC == 0 {
		goto cT
	}
	ah = ae
	ai = aN
cU:
	cP = 1
	iD = m.G1
	if iD|ai == 0 {
		aQ = ah<<(uint(cP)%32) | cP
		goto cV
	}
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(d == 15) != 0 {
		goto cW
	}
	cZ = ah
cX:
	aQ = cZ
cV:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(d == 16) != 0 {
		goto cY
	}
cZ:
	c0 = aQ
	z = ag
	A = ai
	goto Z
cR:
	m.StepsLeft = b - 1
	iA = Fn5920(m, v)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		g = u
		h = ae
		i = af
		j = aN
		k = v
		l = c
		n = e
		o = f
		p = s
		q = t
		r = 14
		goto a
	}
	ag = iA
	goto cS
cT:
	cO = *(*int32)(unsafe.Add(a, uint32(ae)))
	ah = cO
	ai = base.B2i32(1073741823 < uint32(cO))
	goto cU
cW:
	cQ = 0
	iF = m.G1
	if iF == 2 {
		goto c0
	}
	aO = ah
	cS = cQ
c1:
	iM = m.G1
	if iM == 2 {
		goto c2
	}
	cT = cQ
c3:
	iT = m.G1
	if iT == 0 {
		goto c4
	}
	aP = cS
c5:
	iV = m.G1
	cU = 0
	if base.B2i32(iV == cU)|base.B2i32(cT == cU) != 0 {
		goto c6
	}
	O = aP
c7:
	iY = m.G1
	if iY == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	i9 = m.G1
	if i9 == 1 {
		g = u
		h = ah
		i = ag
		j = ai
		k = v
		l = c
		n = e
		o = f
		p = s
		q = t
		r = 15
		goto a
	}
	cZ = cY
	goto cX
c0:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 8
	iJ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(cR)))
	iL = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	aO = iK
	cS = iL
	goto c1
c9:
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = 0
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 4
	i5 = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = aO
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = aP
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 8
	cY = 0
	goto k
c2:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	cT = iS
	goto c3
c4:
	iU = *(*int32)(unsafe.Add(a, _consts[23]))
	aP = iU
	goto c5
c6:
	bb = 1
	m.StepsLeft = b - 1
	iW = Fn4236(m, aP, bb, bb)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == bb {
		goto c9
	}
	O = iW
	goto c7
c8:
	cV = *(*int32)(unsafe.Add(a, uint32(O)))
	if cV&16384 != 0 {
		goto da
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(O+16)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = aO
	cW = 1
db:
	*(*int32)(unsafe.Add(a, uint32(O+12))) = cW
	cY = O
	goto k
da:
	*(*int32)(unsafe.Add(a, uint32(O))) = cV&-16744449 | 32768
	cW = aO
	goto db
cY:
	m.StepsLeft = b - 1
	jb = Fn6067(m, t, ag, aQ)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		g = u
		h = aQ
		i = ag
		j = ai
		k = v
		l = c
		n = e
		o = f
		p = s
		q = t
		r = 16
		goto a
	}
	goto cZ
aa:
	c1 = u + 4
	aR = v + 1
	c2 = base.B2i32(aR != 31)
	if aR != 31 {
		u = c1
		bX = c2
		aA = z
		aB = A
		v = aR
		goto B
	}
	c3 = c1
	B = c2
	C = aR
	goto ab
ac:
	jf = *(*int32)(unsafe.Add(a, _consts[36]))
	aj = jf
	goto ad
ae:
	c4 = jg
	goto af
ag:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(d == 17) != 0 {
		goto dc
	}
	bc = aj
dd:
	jk = m.G1
	if jk == 0 {
		goto de
	}
df:
	ak = bc
	goto ah
dc:
	m.StepsLeft = b - 1
	ji = Fn10027(m, 25290630, 10)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		g = aj
		h = B
		i = z
		j = A
		k = C
		l = c
		n = e
		o = f
		p = s
		q = t
		r = 17
		goto a
	}
	bc = ji
	goto dd
de:
	*(*int32)(unsafe.Add(a, _consts[36])) = bc
	goto df
ai:
	if ak&1 != 0 {
		goto dg
	}
	m.StepsLeft = b - 1
	jm = Fn10035(m, ak)
	a = m.M
	b = m.StepsLeft
	c5 = jm
dh:
	aS = c5
	goto aj
dg:
	c5 = ak<<8 | 14
	goto dh
ak:
	m.StepsLeft = b - 1
	jo = Fn6067(m, c, aS, e)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		g = aS
		h = B
		i = z
		j = A
		k = C
		l = c
		n = e
		o = f
		p = s
		q = t
		r = 18
		goto a
	}
	c6 = jo
	goto al
am:
	jr = *(*int32)(unsafe.Add(a, _consts[37]))
	al = jr
	goto an
ao:
	c7 = js
	goto ap
aq:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(d == 19) != 0 {
		goto di
	}
	bd = al
dj:
	jw = m.G1
	if jw == 0 {
		goto dk
	}
dl:
	am = bd
	goto ar
di:
	m.StepsLeft = b - 1
	ju = Fn10027(m, 25287344, 5)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		g = al
		h = B
		i = z
		j = A
		k = C
		l = c
		n = e
		o = f
		p = s
		q = t
		r = 19
		goto a
	}
	bd = ju
	goto dj
dk:
	*(*int32)(unsafe.Add(a, _consts[37])) = bd
	goto dl
as:
	if am&1 != 0 {
		goto dm
	}
	m.StepsLeft = b - 1
	jy = Fn10035(m, am)
	a = m.M
	b = m.StepsLeft
	c8 = jy
dn:
	aT = c8
	goto at
dm:
	c8 = am<<8 | 14
	goto dn
au:
	m.StepsLeft = b - 1
	jA = Fn6067(m, c, aT, f)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		g = aT
		h = B
		i = z
		j = A
		k = C
		l = c
		n = e
		o = f
		p = s
		q = t
		r = 20
		goto a
	}
	c9 = jA
	goto av
aw:
	jD = *(*int32)(unsafe.Add(a, _consts[38]))
	an = jD
	goto ax
ay:
	da = jE
	goto az
aA:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(d == 21) != 0 {
		goto do
	}
	be = an
dp:
	jI = m.G1
	if jI == 0 {
		goto dq
	}
dr:
	ao = be
	goto aB
do:
	m.StepsLeft = b - 1
	jG = Fn10027(m, 25222281, 8)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		g = an
		h = B
		i = z
		j = A
		k = C
		l = c
		n = e
		o = f
		p = s
		q = t
		r = 21
		goto a
	}
	be = jG
	goto dp
dq:
	*(*int32)(unsafe.Add(a, _consts[38])) = be
	goto dr
aC:
	if ao&1 != 0 {
		goto ds
	}
	m.StepsLeft = b - 1
	jK = Fn10035(m, ao)
	a = m.M
	b = m.StepsLeft
	db = jK
dt:
	aU = db
	goto aD
ds:
	db = ao<<8 | 14
	goto dt
aE:
	m.StepsLeft = b - 1
	jM = Fn6067(m, c, aU, s)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		g = aU
		h = B
		i = z
		j = A
		k = C
		l = c
		n = e
		o = f
		p = s
		q = t
		r = 22
		goto a
	}
	dc = jM
	goto aF
aG:
	jP = *(*int32)(unsafe.Add(a, _consts[39]))
	ap = jP
	goto aH
aI:
	dd = jQ
	goto aJ
aK:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(d == 23) != 0 {
		goto du
	}
	bf = ap
dv:
	jU = m.G1
	if jU == 0 {
		goto dw
	}
dx:
	aq = bf
	goto aL
du:
	m.StepsLeft = b - 1
	jS = Fn10027(m, 25227374, 10)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		g = ap
		h = B
		i = z
		j = A
		k = C
		l = c
		n = e
		o = f
		p = s
		q = t
		r = 23
		goto a
	}
	bf = jS
	goto dv
dw:
	*(*int32)(unsafe.Add(a, _consts[39])) = bf
	goto dx
aM:
	if aq&1 != 0 {
		goto dy
	}
	m.StepsLeft = b - 1
	jW = Fn10035(m, aq)
	a = m.M
	b = m.StepsLeft
	de = jW
dz:
	bg = de
	goto aN
dy:
	de = aq<<8 | 14
	goto dz
aO:
	m.StepsLeft = b - 1
	jY = Fn6067(m, c, bg, t)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		g = bg
		h = B
		i = z
		j = A
		k = C
		l = c
		n = e
		o = f
		p = s
		q = t
		r = 24
		goto a
	}
	goto aP
aQ:
	m.G0 = a2 + 16
	m.StepsLeft = b
	return c
}
func Fn6405(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, aY, aZ, a0, a1, a2, o, a3, a4, a5, a6, a7, e, am, p, h int32
	var an, a8, a9, ba, bb, bc, bd, be, i, bf, bg, ao, j, B, bh, bi int32
	var ap, bj, q, C, bk, aq, bl, ar, bm, bn, r, bo, D, bp, E, as int32
	var bq, br, at, X, au, bs, bt, F, G, H, bu, s, bv, bw, bx, by int32
	var bz, k, bA, bB, bC, bD, bE, bF, I, J, K, av, Y, aw, bG, bH int32
	var bI, bJ, bK, bL, bM, Z, bN, bO, ax, L, N, bP, ay, bQ, bR, t int32
	var bS, bT, az, aA, bU, bV, aB, bW, O, bX, aC, bY, aD, bZ, b0, aE int32
	var b1, aF, aa, b2, aG, aH, b3, b4, b5, b6, b7, b8, l, b9, ca, cb int32
	var aI, aJ, cc, aK, cd, ab, P, u, ce, cf, b, cg, ch, ci, Q, cj int32
	var ac, R, ad, ck, cl, cm, d, cn, ae, co, aL, S, aM, aN, cp, T int32
	var U, V, cq, aO, cr, cs, ct, cu, cv, af, cw, cx, cy, v, ag, aP int32
	var cz, cA, cB, cC, cD, cE, cF, ah, cG, cH, W, aQ, cI, aR, aS, cJ int32
	var cK, cL, cM, ai, cN, aT, cO, cP, aU, aV, cQ, cR, cS, cT, cU, cV int32
	var aj, cW, cX, cY, cZ, c0, w, x, y, z, c1, c2, c3, c4, c5, c6 int32
	var A, c7, c8, c9 int32
	var aW, f, ak, da, aX, g, al, db int64
	n = 0
	aY = m.G1
	if aY == 2 {
		goto h
	}
	e = l0
	am = n
	p = n
	h = n
	an = n
i:
	a8 = m.G1
	if a8 == 2 {
		goto j
	}
	i = n
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	j = am
	B = an
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	q = j
	C = p
o:
	bk = m.G1
	if q != 0 {
		goto p
	}
	aq = 1
q:
	if aq != 0 {
		goto r
	}
	ac = q
	R = C
	ad = h
s:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(i == 3) != 0 {
		goto t
	}
	d = ac
u:
	cn = m.G1
	if cn == 0 {
		goto v
	}
	aL = ad
w:
	S = d
	aM = R
	aN = aL
x:
	cp = m.G1
	if cp == 0 {
		goto y
	}
	T = S
	U = aM
	V = aN
b:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 4) != 0 {
		goto z
	}
A:
	c0 = m.G1
	if c0 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 20
	a2 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = a3
	am = a7
	p = a4
	h = a5
	an = a6
	goto i
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = z
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = B
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 20
	m.StepsLeft = c
	return 0
j:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	i = be
	goto k
l:
	bg = m.G0
	ao = bg - 16
	m.G0 = ao
	j = base.B2i32(e == 0)
	B = ao
	goto m
n:
	if j != 0 {
		T = j
		U = p
		V = h
		goto b
	}
	if e&3 != 0 {
		T = j
		U = p
		V = h
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if bi&31 != 11 {
		T = j
		U = p
		V = h
		goto b
	}
	ap = e + 12
	bj = *(*int32)(unsafe.Add(a, uint32(ap)))
	q = base.B2i32(bj == 0)
	C = ap
	goto o
p:
	aq = bk
	goto q
r:
	bl = m.G1
	ar = 0
	if base.B2i32(bl == ar)|base.B2i32(i == ar) != 0 {
		goto C
	}
	r = q
D:
	bo = m.G1
	if bo != 0 {
		goto E
	}
	D = base.B2i32(r == 0)
F:
	bp = m.G1
	if bp == 0 {
		goto G
	}
	F = r
	G = D
	H = h
H:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 1) != 0 {
		goto I
	}
	aK = G
J:
	cd = m.G1
	if cd == 0 {
		goto K
	}
L:
	ab = F
	P = aK
	u = H
c:
	ce = m.G1
	if ce == 0 {
		goto M
	}
	b = ab
N:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(i == 2) != 0 {
		goto O
	}
P:
	ci = m.G1
	if ci == 0 {
		goto Q
	}
	ac = b
	R = P
	ad = u
	goto s
C:
	m.StepsLeft = c - 1
	bm = Fn6385(m, e)
	a = m.M
	c = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		w = q
		x = C
		y = h
		z = 0
		goto a
	}
	r = bm
	goto D
E:
	D = C
	goto F
G:
	if D != 0 {
		ab = r
		P = D
		u = h
		goto c
	}
	E = r + 16
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	bq = base.B2i32(as == 0)
	if as == 0 {
		ab = E
		P = bq
		u = h
		goto c
	}
	br = m.G0
	at = 16
	X = br - at
	m.G0 = X
	m.StepsLeft = c - 1
	au = Fn11174(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = au
	bs = *(*int32)(unsafe.Add(a, uint32(au+28)))
	*(*int32)(unsafe.Add(a, uint32(bs+144))) = 2
	m.G0 = X + at
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	F = E
	G = bt
	H = B + 12
	goto H
I:
	s = 0
	bv = m.G1
	if bv == 2 {
		goto R
	}
	I = G
	J = H
	K = s
	av = s
	Y = s
	aw = s
S:
	bG = m.G1
	if bG == 2 {
		goto T
	}
	Z = s
U:
	bN = m.G1
	if bN == 0 {
		goto V
	}
	L = av
	N = aw
W:
	bP = m.G1
	ay = 0
	if base.B2i32(bP == ay)|base.B2i32(Z == ay) != 0 {
		goto X
	}
	t = K
Y:
	bS = m.G1
	bT = m.G1
	if bT != 0 {
		goto Z
	}
	az = base.B2i32(t == 2)
aa:
	if az != 0 {
		goto ab
	}
	aA = 1
ac:
	if aA == 0 {
		aa = L
		goto d
	}
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(Z == 1) != 0 {
		goto ad
	}
	O = Y
ae:
	bX = m.G1
	if bX == 0 {
		goto af
	}
	aF = L
ag:
	aa = aF
d:
	b2 = m.G1
	if b2 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = 1
	cc = m.G1
	if cc == aJ {
		w = F
		x = G
		y = H
		z = aJ
		goto a
	}
	aK = aI
	goto J
R:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	I = bA
	J = bF
	K = bB
	av = bC
	Y = bE
	aw = bD
	goto S
f:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aH
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = Y
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 24
	aI = 0
	goto e
T:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	Z = bM
	goto U
V:
	bO = m.G0
	ax = bO - 16
	m.G0 = ax
	L = 0
	N = ax
	goto W
X:
	m.StepsLeft = c - 1
	bQ = Fn8268(m, I, K)
	a = m.M
	c = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		aG = K
		aH = 0
		goto f
	}
	t = bQ
	goto Y
Z:
	az = I
	goto aa
ab:
	aA = bS
	goto ac
ad:
	m.StepsLeft = c - 1
	bV = Fn5144(m, t, 27867836)
	a = m.M
	c = m.StepsLeft
	aB = 1
	bW = m.G1
	if bW == aB {
		aG = t
		aH = aB
		goto f
	}
	O = bV
	goto ae
af:
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if J != 0 {
		goto ai
	}
aj:
	aD = -1
	if aC == aD {
		goto ak
	}
	m.StepsLeft = c - 1
	aE = Fn11174(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aE
	b1 = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	*(*int32)(unsafe.Add(a, uint32(b1+144))) = t
	aF = aC
	goto ag
ai:
	bY = *(*int32)(unsafe.Add(a, uint32(O+4)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bY
	goto aj
ak:
	bZ = *(*int32)(unsafe.Add(a, uint32(O+8)))
	m.StepsLeft = c - 1
	b0 = Fn5365(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b0))) = bZ
	aa = aD
	goto d
ah:
	m.G0 = N + 16
	aI = aa
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	goto L
M:
	cf = *(*int32)(unsafe.Add(a, uint32(e+12)))
	b = cf
	goto N
O:
	m.StepsLeft = c - 1
	Fn6380(m, b)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		w = b
		x = P
		y = u
		z = 2
		goto a
	}
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = -1
	aW = 2
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b+28))) = f
	ak = 8589934592
	*(*int64)(unsafe.Add(a, uint32(b+20))) = ak
	*(*int64)(unsafe.Add(a, uint32(b+12))) = f
	*(*int64)(unsafe.Add(a, uint32(b+36))) = f
	*(*int64)(unsafe.Add(a, uint32(b+44))) = f
	*(*int64)(unsafe.Add(a, uint32(b+52))) = f
	*(*int32)(unsafe.Add(a, uint32(b+60))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+84))) = f
	*(*int64)(unsafe.Add(a, uint32(b+92))) = f
	*(*int64)(unsafe.Add(a, uint32(b+100))) = f
	*(*int64)(unsafe.Add(a, uint32(b+116))) = ak
	*(*int64)(unsafe.Add(a, uint32(b+108))) = aW
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = f
	*(*int64)(unsafe.Add(a, uint32(b+72))) = f
	*(*int64)(unsafe.Add(a, uint32(b+124))) = 8589934594
	Q = b + 132
	*(*int32)(unsafe.Add(a, uint32(b+136))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 2
	*(*int64)(unsafe.Add(a, uint32(b+140))) = ak
	*(*int32)(unsafe.Add(a, uint32(Q))) = Q
	cj = *(*int32)(unsafe.Add(a, _consts[34]))
	da = *(*int64)(unsafe.Add(a, uint32(cj+192)))
	*(*int64)(unsafe.Add(a, uint32(b+152))) = da
	S = b
	aM = Q
	aN = u
	goto x
t:
	m.StepsLeft = c - 1
	cl = Fn5838(m, 160)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		w = ac
		x = R
		y = ad
		z = 3
		goto a
	}
	d = cl
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	aX = 2
	*(*int64)(unsafe.Add(a, uint32(d))) = aX
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = g
	al = 8589934592
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = al
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = al
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = aX
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 2
	ae = d + 132
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = ae
	*(*int64)(unsafe.Add(a, uint32(d)+140)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = ae
	*(*int32)(unsafe.Add(a, uint32(R))) = d
	co = *(*int32)(unsafe.Add(a, _consts[34]))
	db = *(*int64)(unsafe.Add(a, uint32(co+192)))
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = db
	aL = ae
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(S))) = e
	m.G0 = B + 16
	m.StepsLeft = c
	return S
z:
	aO = 0
	cr = m.G1
	if cr == 2 {
		goto al
	}
	v = e
	ag = 11
	aP = aO
am:
	cz = m.G1
	if cz == 2 {
		goto an
	}
	ah = aO
ao:
	cG = m.G1
	cH = m.G1
	if cH != 0 {
		goto ap
	}
	W = base.B2i32(v != 10)
aq:
	if W != 0 {
		goto ar
	}
	aQ = 1
as:
	if aQ != 0 {
		goto at
	}
au:
	cL = m.G1
	if cL == 0 {
		goto av
	}
	ai = W
aw:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(ah == 1) != 0 {
		goto ax
	}
ay:
	cP = m.G1
	if cP == 0 {
		goto az
	}
aA:
	cZ = m.G1
	if cZ == 1 {
		w = T
		x = U
		y = V
		z = 4
		goto a
	}
	goto A
al:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 12
	cv = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(af)))
	cx = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(af)+8))
	v = cw
	ag = cx
	aP = cy
	goto am
g:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aV
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = v
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aU
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 12
	goto aA
an:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	ah = cF
	goto ao
ap:
	W = aP
	goto aq
ar:
	aQ = cG
	goto as
at:
	cI = m.G1
	aR = 0
	if base.B2i32(cI == aR)|base.B2i32(ah == aR) != 0 {
		goto aB
	}
aC:
	cK = m.G1
	if cK == 0 {
		goto aD
	}
	goto au
aB:
	aS = 0
	m.StepsLeft = c - 1
	Fn5129(m, 25281270, aS)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		aU = W
		aV = aS
		goto g
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = c - 1
	cM = Fn5143(m, v)
	a = m.M
	c = m.StepsLeft
	ai = cM
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn5142(m, v, ai, ag)
	a = m.M
	c = m.StepsLeft
	aT = 1
	cO = m.G1
	if cO == aT {
		aU = ai
		aV = aT
		goto g
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, dW, dX, dY, dZ, d0, w, d1, d2, d3, d4, d5, d6, d7, d8, e int32
	var B, aI, q, bQ, bR, bS, bT, d9, ea, eb, ec, ed, ee, ef, f, eg int32
	var eh, C, aa, g, x, v, r, ei, bU, bV, ej, ek, ab, el, em, en int32
	var bW, eo, bX, d, ep, T, eq, bY, er, es, et, y, eu, ac, ev, ad int32
	var bZ, U, ae, ew, b0, ex, ey, aJ, ez, b1, eA, b2, eB, V, b3, eC int32
	var b4, b5, D, aK, aL, eD, aM, E, eE, b6, b7, aN, b8, b9, ca, cb int32
	var af, F, W, G, eF, eG, ag, eH, eI, eJ, ah, eK, eL, eM, z, eN int32
	var aO, aP, eO, ai, aj, ak, eP, aQ, eQ, eR, eS, eT, eU, cc, eV, eW int32
	var al, cd, eX, eY, eZ, e0, e1, e2, e3, ce, e4, cf, H, cg, e5, e6 int32
	var e7, ch, e8, e9, aR, fa, ci, fb, fc, fd, fe, ff, fg, fh, cj, fi int32
	var fj, fk, ck, fl, cl, fm, fn, am, fo, cm, fp, fq, fr, fs, ft, cn int32
	var fu, fv, I, co, fw, fx, fy, fz, fA, fB, fC, cp, fD, fE, aS, fF int32
	var fG, aT, fH, cq, cr, fI, fJ, cs, ct, fK, fL, fM, fN, fO, fP, fQ int32
	var cu, fR, fS, fT, cv, fU, aU, fV, an, ao, u, ap, fW, fX, fY, c int32
	var fZ, aV, cw, f0, cx, f1, cy, cz, aq, ar, as, f2, cA, f3, J, f4 int32
	var f5, f6, f7, f8, K, f9, ga, gb, gc, gd, ge, s, cB, aW, cC, cD int32
	var cE, gf, gg, gh, gi, gj, gk, gl, cF, gm, gn, gp, cG, cH, cI, gq int32
	var aX, cJ, aY, gr, cK, cL, at, X, aZ, cM, gs, gt, gu, a0, gv, cN int32
	var gw, gx, gy, cO, cP, gz, a1, cQ, gA, gB, gC, cR, gD, gE, gF, gG int32
	var gH, gI, gJ, gK, L, gL, gM, gN, gO, gP, gQ, cS, cT, gR, cU, cV int32
	var cW, au, N, O, gS, cX, gT, P, gU, gV, gW, gX, gY, Q, gZ, g0 int32
	var g1, g2, g3, g4, t, cY, a2, cZ, c0, c1, g5, g6, g7, g8, g9, ha int32
	var hb, c2, hc, hd, he, c3, c4, c5, hf, a3, c6, a4, hg, c7, c8, av int32
	var Y, a5, c9, hh, hi, hj, a6, hk, da, hl, hm, hn, db, dc, ho, a7 int32
	var dd, hp, hq, hr, de, hs, ht, hu, hv, hw, hx, hy, hz, R, hA, hB int32
	var hC, hD, hE, hF, hG, aw, hH, a8, hI, hJ, hK, hL, hM, a9, hN, hO int32
	var hP, ax, df, dg, hQ, hR, hS, hT, hU, hV, hW, dh, hX, hY, ba, bb int32
	var Z, hZ, di, h0, h1, bc, h2, dj, h3, h4, bd, dk, h5, h6, h7, h8 int32
	var h9, ia, be, ib, ic, id, dl, ie, bf, ig, dm, ih, dn, do, dp, dq int32
	var dr, ds, dt, du, bg, dv, dw, ay, dx, az, bh, bi, ii, dy, ij, ik int32
	var il, dz, dA, im, bj, bk, bl, bm, bn, bo, in, io, aA, ip, iq, ir int32
	var dB, bp, bq, br, bs, bt, bu, is, it, aB, iu, dC, iv, iw, ix, iy int32
	var iz, dD, iA, iB, aC, bv, iC, iD, iE, iF, iG, iH, iI, bw, iJ, dE int32
	var iK, iL, bx, iM, dF, iN, iO, dG, dH, iP, iQ, iR, iS, iT, iU, dI int32
	var iV, iW, iX, iY, iZ, by, bz, aD, bA, bB, bC, bD, i0, i1, i2, i3 int32
	var i4, i5, i6, dJ, i7, i8, bE, aE, i9, ja, jb, jc, jd, je, jf, dK int32
	var jg, jh, dL, ji, dM, jj, jk, jl, jm, jn, jo, jp, jq, dN, jr, js int32
	var jt, ju, jv, dO, dP, bF, bG, bH, bI, bJ, jw, jx, aF, aG, jy, jz int32
	var jA, jB, jC, jD, bK, jE, jF, jG, aH, bL, bM, jH, jI, jJ, jK, jL int32
	var jM, jN, jO, dQ, dR, jP, jQ, dS, jR, jS, jT, jU, jV, jW, jX, bN int32
	var jY, jZ, j0, dT, j1, bO, j2, j3, j4, j5, j6, j7, j8, j9, bP, ka int32
	var kb, kc, kd, ke, kf, kg, kh, dU, ki, kj, kk, kl, km, kn, ko, dV int32
	var kp, kq, kr, ks, kt, ku, kv, h, i, j, k, l, n, o, p, kw int32
	var kx, ky, kz, kA, kB, A, kC, kD, kE int32
	var kF, kG, kH int64
	_ = eB
	S = 0
	dW = m.G1
	if dW == 2 {
		goto q
	}
	e = l0
	B = l1
	aI = l2
	q = l3
	bQ = S
	bR = S
	bS = S
	bT = S
r:
	d9 = m.G1
	if d9 == 2 {
		goto s
	}
	f = S
t:
	eg = m.G1
	if eg == 0 {
		goto u
	}
	aa = aI
	g = bQ
	x = bR
	v = bS
	r = bT
v:
	ei = m.G1
	bU = 0
	if base.B2i32(ei == bU)|base.B2i32(f == bU) != 0 {
		goto w
	}
x:
	ek = m.G1
	if ek != 0 {
		goto y
	}
	ab = base.B2i32(B&1 == 0)
z:
	el = m.G1
	if ab|el != 0 {
		goto A
	}
	d = B >> 1
B:
	ep = m.G1
	if ep == 0 {
		goto C
	}
	T = B
D:
	eq = m.G1
	if T != 0 {
		goto E
	}
	bY = 1
F:
	if bY != 0 {
		goto G
	}
	bj = T
	bk = d
	bl = q
	bm = x
	bn = v
	bo = r
H:
	in = m.G1
	if in == 0 {
		goto I
	}
	aA = e
J:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(f == 13) != 0 {
		goto K
	}
L:
	ir = m.G1
	if ir == 0 {
		goto M
	}
	dB = aA
	bp = bj
	bq = bk
	br = bl
	bs = bm
	bt = bn
	bu = bo
N:
	is = m.G1
	if is == 0 {
		goto O
	}
	aB = dB
P:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(f == 14) != 0 {
		goto Q
	}
R:
	iZ = m.G1
	if iZ == 0 {
		goto S
	}
	by = aB
	bz = bp
	aD = bq
	bA = br
	bB = bs
	bC = bt
	bD = bu
T:
	i0 = m.G1
	if i0 == 0 {
		goto U
	}
V:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(f == 15) != 0 {
		goto W
	}
X:
	jv = m.G1
	if jv == 0 {
		goto Y
	}
	dO = by
	dP = bz
	bF = aD
	bG = bA
	bH = bB
	bI = bC
	bJ = bD
Z:
	jw = m.G1
	if jw == 0 {
		goto aa
	}
	aF = dO
	aG = dP
ab:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(f == 16) != 0 {
		goto ac
	}
	bO = aF
ad:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(f == 17) != 0 {
		goto ae
	}
af:
	kv = m.G1
	if kv == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 32
	d0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(w)))
	d2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	d6 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	d7 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	d8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = d1
	B = d8
	aI = d2
	q = d3
	bQ = d4
	bR = d5
	bS = d6
	bT = d7
	goto r
a:
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = p
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 4
	kB = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = o
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 32
	m.StepsLeft = b
	return 0
s:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	f = ef
	goto t
u:
	eh = m.G0
	C = eh - 48
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = aI
	aa = C + 44
	g = C
	x = C + 40
	v = C + 36
	r = C + 20
	goto v
w:
	bV = 0
	m.StepsLeft = b - 1
	Fn6395(m, aa, bV, q, x, v, r)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		h = e
		i = B
		j = aa
		k = q
		l = x
		n = v
		o = r
		p = bV
		goto a
	}
	goto x
y:
	ab = aa
	goto z
A:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(f == 1) != 0 {
		goto ah
	}
	bX = ab
ai:
	d = bX
	goto B
ah:
	m.StepsLeft = b - 1
	en = Fn7484(m, B)
	a = m.M
	b = m.StepsLeft
	bW = 1
	eo = m.G1
	if eo == bW {
		h = e
		i = B
		j = ab
		k = q
		l = x
		n = v
		o = r
		p = bW
		goto a
	}
	bX = en
	goto ai
C:
	T = 0
	goto D
E:
	bY = eq
	goto F
G:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 2) != 0 {
		goto aj
	}
	y = T
ak:
	eu = m.G1
	if eu == 0 {
		goto al
	}
	ac = x
am:
	ev = m.G1
	if ev == 0 {
		goto an
	}
	U = ac
	ae = v
ao:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(f == 3) != 0 {
		goto ap
	}
	aJ = y
aq:
	ez = m.G1
	if ez == 0 {
		goto ar
	}
	b4 = aJ
	b5 = U
as:
	D = b4
	aK = b5
	aL = ae
d:
	eD = m.G1
	if eD == 0 {
		goto at
	}
	af = D
	F = aK
	W = aL
	G = r
au:
	eF = m.G1
	if eF == 0 {
		goto av
	}
	ag = af
aw:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(f == 4) != 0 {
		goto ax
	}
	ah = ag
ay:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 5) != 0 {
		goto az
	}
	z = q
aA:
	eN = m.G1
	if eN == 0 {
		goto aB
	}
	ai = ah
	aj = F
	ak = W
aC:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(f == 6) != 0 {
		goto aD
	}
	cl = ai
aE:
	fm = m.G1
	if fm == 0 {
		goto aF
	}
	am = cl
aG:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(f == 7) != 0 {
		goto aH
	}
	aU = am
aI:
	fV = m.G1
	if fV == 0 {
		goto aJ
	}
aK:
	an = aU
	ao = z
	u = aj
	ap = ak
e:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(f == 8) != 0 {
		goto aL
	}
	c = an
aM:
	fZ = m.G1
	if fZ == 0 {
		goto aN
	}
	aq = ao
	ar = ap
	as = G
aO:
	f2 = m.G1
	if as != 0 {
		goto aP
	}
	cA = 1
aQ:
	if cA != 0 {
		goto aR
	}
aS:
	gQ = m.G1
	if gQ == 0 {
		goto aT
	}
	au = aq
	N = ar
	O = as
aU:
	gS = m.G1
	if O != 0 {
		goto aV
	}
	cX = 1
aW:
	if cX != 0 {
		goto aX
	}
aY:
	hF = m.G1
	if hF == 0 {
		goto aZ
	}
	aw = au
a0:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(f == 11) != 0 {
		goto a1
	}
	bf = aw
a2:
	ig = m.G1
	if ig == 0 {
		goto a3
	}
	az = d
	bh = bf
	bi = N
a4:
	ii = m.G1
	if az != 0 {
		goto a5
	}
	dy = 1
a6:
	if dy != 0 {
		goto a7
	}
	dA = c
a8:
	im = m.G1
	if im == 0 {
		goto a9
	}
	bj = dA
	bk = az
	bl = bh
	bm = u
	bn = bi
	bo = O
	goto H
aj:
	m.StepsLeft = b - 1
	es = Fn12493(m, d, 3, 0)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		h = e
		i = T
		j = d
		k = q
		l = x
		n = v
		o = r
		p = 2
		goto a
	}
	y = es
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = y
	if y == -1 {
		dB = e
		bp = y
		bq = d
		br = q
		bs = x
		bt = v
		bu = r
		goto N
	}
	ac = base.B2i32(d < 0)
	goto am
an:
	if ac != 0 {
		D = y
		aK = ac
		aL = v
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, _consts[40]))
	bZ = base.B2i32(uint32(d) <= uint32(ad))
	if uint32(d) <= uint32(ad) {
		D = y
		aK = ad
		aL = bZ
		goto d
	}
	U = ad
	ae = bZ
	goto ao
ap:
	b0 = 3
	m.StepsLeft = b - 1
	ex = Fn12493(m, d, b0, 0)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		h = e
		i = y
		j = d
		k = q
		l = U
		n = ae
		o = r
		p = b0
		goto a
	}
	aJ = ex
	goto aq
ar:
	if aJ == -1 {
		goto ba
	}
bb:
	b2 = U
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = 28484312
	V = *(*int32)(unsafe.Add(a, _consts[40]))
	if b2 == V {
		goto bd
	}
	b3 = V
be:
	*(*int32)(unsafe.Add(a, _consts[40])) = b3
	if uint32(V) < uint32(d) {
		b2 = V
		goto bc
	}
	eC = *(*int32)(unsafe.Add(a, uint32(g)+40))
	b4 = eC
	b5 = V
	goto as
ba:
	b1 = *(*int32)(unsafe.Add(a, _consts[41]))
	eA = base.B2i32(b1 == 8)
	if b1 == 8 {
		by = e
		bz = eA
		aD = d
		bA = q
		bB = U
		bC = ae
		bD = r
		goto T
	}
	goto bb
bd:
	b3 = d
	goto be
at:
	aM = D & 503316480
	if aM != 335544320 {
		goto bf
	}
	E = 3
b:
	eE = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if eE == 2 {
		goto bg
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+36))
	b8 = aN & (E ^ 3)
	if b8 != 0 {
		dO = e
		dP = b8
		bF = d
		bG = q
		bH = aN
		bI = E
		bJ = r
		goto Z
	}
	b9 = aN
	ca = r
bh:
	cb = 2
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cb
	af = base.B2i32(q == cb)
	F = b9
	W = E
	G = ca
	goto au
bf:
	if aM == 268435456 {
		E = 2
		goto b
	}
	if aM != 67108864 {
		E = 0
		goto b
	}
	E = 1
	goto b
bg:
	b6 = int32(uint32(D) >> 4)
	b7 = b6&2048 | D<<6&64
	b9 = E | (b7 | int32(uint32(D)>>5)&128 | b6&1024)
	ca = b7
	goto bh
av:
	if af != 0 {
		an = af
		ao = q
		u = F
		ap = W
		goto e
	}
	eG = *(*int32)(unsafe.Add(a, _consts[42]))
	ag = eG
	goto aw
ax:
	m.StepsLeft = b - 1
	eI = Fn6051(m, q, ag)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		h = e
		i = ag
		j = d
		k = q
		l = F
		n = W
		o = G
		p = 4
		goto a
	}
	ah = eI
	goto ay
az:
	m.StepsLeft = b - 1
	eL = Fn6051(m, q, 971022)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		h = e
		i = ah
		j = d
		k = q
		l = F
		n = W
		o = G
		p = 5
		goto a
	}
	z = eL
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = z
	aO = F | 65536
	if ah != 0 {
		goto bi
	}
	aP = aO
bj:
	eO = base.B2i32(z == 2)
	if z == 2 {
		an = eO
		ao = z
		u = aP
		ap = aO
		goto e
	}
	ai = g + 16
	aj = aP
	ak = aO
	goto aC
bi:
	aP = F
	goto bj
aD:
	aQ = 0
	eQ = m.G1
	if eQ == 2 {
		goto bk
	}
	al = ai
	cd = aQ
bl:
	eX = m.G1
	if eX == 2 {
		goto bm
	}
	ce = aQ
bn:
	e4 = m.G1
	if e4 == 0 {
		goto bo
	}
	H = cd
	cg = aQ
bp:
	e5 = m.G1
	if e5 == 0 {
		goto bq
	}
br:
	e7 = m.G1
	ch = 0
	if base.B2i32(e7 == ch)|base.B2i32(ce == ch) != 0 {
		goto bs
	}
	aR = H
bt:
	fa = m.G1
	if fa == 0 {
		goto bu
	}
bv:
	ci = aR
bw:
	fb = m.G1
	if fb == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fl = m.G1
	if fl == 1 {
		h = e
		i = ai
		j = d
		k = z
		l = aj
		n = ak
		o = G
		p = 6
		goto a
	}
	cl = ck
	goto aE
bk:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 8
	eU = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(cc)))
	eW = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	al = eV
	cd = eW
	goto bl
by:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = 0
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = al
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = H
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 8
	ck = 0
	goto f
bm:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	ce = e3
	goto bn
bo:
	cf = *(*int32)(unsafe.Add(a, uint32(al)))
	H = cf
	cg = base.B2i32(cf == 0)
	goto bp
bq:
	if cg != 0 {
		goto g
	}
	if H&3 != 0 {
		goto g
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if e6&31 == 5 {
		ci = H
		goto bw
	}
g:
	goto br
bs:
	m.StepsLeft = b - 1
	e8 = Fn7699(m, H, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		goto by
	}
	aR = e8
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(al))) = aR
	goto bv
bx:
	ck = ci
	goto f
aF:
	fn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	am = fn
	goto aG
aH:
	cm = 0
	fp = m.G1
	if fp == 2 {
		goto bz
	}
	I = am
	co = cm
bA:
	fw = m.G1
	if fw == 2 {
		goto bB
	}
	cp = cm
bC:
	fD = m.G1
	if fD == 0 {
		goto bD
	}
	aS = co
bE:
	fF = m.G1
	if fF == 0 {
		goto bF
	}
	aT = aS
bG:
	fH = m.G1
	cq = 0
	if base.B2i32(fH == cq)|base.B2i32(cp == cq) != 0 {
		goto bH
	}
	cs = I
bI:
	ct = cs
bJ:
	fK = m.G1
	if fK == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fU = m.G1
	if fU == 1 {
		h = e
		i = am
		j = d
		k = z
		l = aj
		n = ak
		o = G
		p = 7
		goto a
	}
	aU = cv
	goto aI
bz:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 8
	ft = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(cn)))
	fv = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	I = fu
	co = fv
	goto bA
bL:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = 0
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = I
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = aT
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 8
	cv = 0
	goto h
bB:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	cp = fC
	goto bC
bD:
	fE = *(*int32)(unsafe.Add(a, uint32(I)))
	aS = base.B2i32(fE&18432 == 2048)
	goto bE
bF:
	if aS != 0 {
		ct = I
		goto bJ
	}
	m.StepsLeft = b - 1
	fG = Fn7656(m, I)
	a = m.M
	b = m.StepsLeft
	aT = fG
	goto bG
bH:
	cr = 1
	m.StepsLeft = b - 1
	fI = Fn9561(m, aT, I, cr)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == cr {
		goto bL
	}
	cs = fI
	goto bI
bK:
	cv = ct
	goto h
aJ:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aU
	goto aK
aL:
	m.StepsLeft = b - 1
	fX = Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		h = e
		i = an
		j = d
		k = ao
		l = u
		n = ap
		o = G
		p = 8
		goto a
	}
	c = fX
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	kF = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(c+68))) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(g)+28))
	*(*int64)(unsafe.Add(a, uint32(c+76))) = kG
	*(*int32)(unsafe.Add(a, uint32(c+12))) = u
	*(*int32)(unsafe.Add(a, uint32(c+8))) = d
	aV = c + 132
	*(*int32)(unsafe.Add(a, uint32(c+136))) = aV
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(c+140))) = cw
	f0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = f0
	cx = 2
	*(*int32)(unsafe.Add(a, uint32(c+144))) = cx
	*(*int32)(unsafe.Add(a, uint32(c+128))) = cx
	f1 = *(*int32)(unsafe.Add(a, _consts[34]))
	kH = *(*int64)(unsafe.Add(a, uint32(f1+192)))
	*(*int64)(unsafe.Add(a, uint32(c+152))) = kH
	*(*int32)(unsafe.Add(a, uint32(aV))) = aV
	cy = c + 84
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aq = cy
	ar = cz
	as = base.B2i32(cz == cw)
	goto aO
aP:
	cA = f2
	goto aQ
aR:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(f == 9) != 0 {
		goto bM
	}
bN:
	gP = m.G1
	if gP == 0 {
		goto bO
	}
bP:
	goto aS
bM:
	J = 0
	f4 = m.G1
	if f4 == 2 {
		goto bQ
	}
	s = ar
	cB = J
	aW = J
	cC = J
	cD = J
	cE = J
bR:
	gf = m.G1
	if gf == 2 {
		goto bS
	}
	cF = J
bT:
	gm = m.G1
	if gm == 0 {
		goto bU
	}
	aX = cB
	cJ = aW
	aY = cE
bV:
	gr = m.G1
	if gr == 0 {
		goto bW
	}
	cK = aX
	cL = cJ
	at = cD
bX:
	X = cK
	aZ = cL
	cM = cC
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = m.G1
	if gs == 0 {
		goto bZ
	}
	a0 = cM
b0:
	gv = m.G1
	cN = 0
	if base.B2i32(gv == cN)|base.B2i32(cF == cN) != 0 {
		goto b1
	}
b2:
	gx = m.G1
	if gx == 0 {
		goto b3
	}
i:
	gB = m.G1
	if gB == 0 {
		goto b4
	}
j:
	gO = m.G1
	if gO == 1 {
		h = e
		i = c
		j = d
		k = aq
		l = u
		n = ar
		o = as
		p = 9
		goto a
	}
	goto bN
bQ:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 24
	f8 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(K)))
	ga = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(K)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(K)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(K)+20))
	ge = *(*int32)(unsafe.Add(a, uint32(K)+4))
	s = f9
	cB = ge
	aW = ga
	cC = gb
	cD = gc
	cE = gd
	goto bR
b5:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = 0
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(L))) = s
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = aY
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 24
	goto j
bS:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	cF = gl
	goto bT
bU:
	gn = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if gn != 0 {
		goto b6
	}
	cH = aW
b7:
	cI = s + 60
	gq = *(*int32)(unsafe.Add(a, uint32(cI)))
	aX = base.B2i32(gq <= 0)
	cJ = cH
	aY = cI
	goto bV
b6:
	gp = *(*int32)(unsafe.Add(a, uint32(s+16)))
	cG = *(*int32)(unsafe.Add(a, uint32(s+24)))
	m.StepsLeft = b - 1
	Fn5863(m, gp, cG)
	a = m.M
	b = m.StepsLeft
	cH = cG
	goto b7
bW:
	if aX != 0 {
		goto i
	}
	cK = 16
	cL = 0
	at = s + 48
	goto bX
bZ:
	gt = *(*int32)(unsafe.Add(a, uint32(at)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt+X-16)))
	a0 = gu
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn10539(m, a0)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		goto b5
	}
	goto b2
b3:
	gy = *(*int32)(unsafe.Add(a, uint32(at)))
	cO = gy + X
	cP = *(*int32)(unsafe.Add(a, uint32(cO-12)))
	gz = *(*int32)(unsafe.Add(a, uint32(cO)))
	m.StepsLeft = b - 1
	Fn5863(m, cP, gz-cP)
	a = m.M
	b = m.StepsLeft
	a1 = aZ + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	gA = base.B2i32(a1 < cQ)
	if a1 < cQ {
		X = X + 24
		aZ = a1
		cM = gA
		goto bY
	}
	goto i
b4:
	gC = *(*int32)(unsafe.Add(a, uint32(s+44)))
	cR = *(*int32)(unsafe.Add(a, uint32(s+32)))
	m.StepsLeft = b - 1
	Fn5863(m, cR, gC-cR)
	a = m.M
	b = m.StepsLeft
	gD = *(*int32)(unsafe.Add(a, uint32(s+48)))
	gE = *(*int32)(unsafe.Add(a, uint32(s+56)))
	m.StepsLeft = b - 1
	Fn5863(m, gD, gE*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, s, 108)
	a = m.M
	b = m.StepsLeft
	goto j
bO:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	goto bP
aT:
	cS = c + 88
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if cT != 0 {
		goto b8
	}
b9:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(c+100))) = cU
	*(*int64)(unsafe.Add(a, uint32(c+92))) = 0
	cV = c + 104
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	au = cV
	N = cW
	O = base.B2i32(cW == cU)
	goto aU
b8:
	gR = *(*int32)(unsafe.Add(a, uint32(c+100)))
	m.StepsLeft = b - 1
	Fn5863(m, cT, gR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	goto b9
aV:
	cX = gS
	goto aW
aX:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(f == 10) != 0 {
		goto ca
	}
cb:
	hE = m.G1
	if hE == 0 {
		goto cc
	}
cd:
	goto aY
ca:
	P = 0
	gU = m.G1
	if gU == 2 {
		goto ce
	}
	t = N
	cY = P
	a2 = P
	cZ = P
	c0 = P
	c1 = P
cf:
	g5 = m.G1
	if g5 == 2 {
		goto cg
	}
	c2 = P
ch:
	hc = m.G1
	if hc == 0 {
		goto ci
	}
	a3 = cY
	c6 = a2
	a4 = c1
cj:
	hg = m.G1
	if hg == 0 {
		goto ck
	}
	c7 = a3
	c8 = c6
	av = c0
cl:
	Y = c7
	a5 = c8
	c9 = cZ
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = m.G1
	if hh == 0 {
		goto cn
	}
	a6 = c9
co:
	hk = m.G1
	da = 0
	if base.B2i32(hk == da)|base.B2i32(c2 == da) != 0 {
		goto cp
	}
cq:
	hm = m.G1
	if hm == 0 {
		goto cr
	}
k:
	hq = m.G1
	if hq == 0 {
		goto cs
	}
l:
	hD = m.G1
	if hD == 1 {
		h = e
		i = c
		j = d
		k = au
		l = u
		n = N
		o = O
		p = 10
		goto a
	}
	goto cb
ce:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 24
	gY = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	g0 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	g3 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	g4 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	t = gZ
	cY = g4
	a2 = g0
	cZ = g1
	c0 = g2
	c1 = g3
	goto cf
ct:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = 0
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(R))) = t
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = a4
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 24
	goto l
cg:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	c2 = hb
	goto ch
ci:
	hd = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if hd != 0 {
		goto cu
	}
	c4 = a2
cv:
	c5 = t + 60
	hf = *(*int32)(unsafe.Add(a, uint32(c5)))
	a3 = base.B2i32(hf <= 0)
	c6 = c4
	a4 = c5
	goto cj
cu:
	he = *(*int32)(unsafe.Add(a, uint32(t+16)))
	c3 = *(*int32)(unsafe.Add(a, uint32(t+24)))
	m.StepsLeft = b - 1
	Fn5863(m, he, c3)
	a = m.M
	b = m.StepsLeft
	c4 = c3
	goto cv
ck:
	if a3 != 0 {
		goto k
	}
	c7 = 16
	c8 = 0
	av = t + 48
	goto cl
cn:
	hi = *(*int32)(unsafe.Add(a, uint32(av)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi+Y-16)))
	a6 = hj
	goto co
cp:
	m.StepsLeft = b - 1
	Fn10539(m, a6)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		goto ct
	}
	goto cq
cr:
	hn = *(*int32)(unsafe.Add(a, uint32(av)))
	db = hn + Y
	dc = *(*int32)(unsafe.Add(a, uint32(db-12)))
	ho = *(*int32)(unsafe.Add(a, uint32(db)))
	m.StepsLeft = b - 1
	Fn5863(m, dc, ho-dc)
	a = m.M
	b = m.StepsLeft
	a7 = a5 + 1
	dd = *(*int32)(unsafe.Add(a, uint32(a4)))
	hp = base.B2i32(a7 < dd)
	if a7 < dd {
		Y = Y + 24
		a5 = a7
		c9 = hp
		goto cm
	}
	goto k
cs:
	hr = *(*int32)(unsafe.Add(a, uint32(t+44)))
	de = *(*int32)(unsafe.Add(a, uint32(t+32)))
	m.StepsLeft = b - 1
	Fn5863(m, de, hr-de)
	a = m.M
	b = m.StepsLeft
	hs = *(*int32)(unsafe.Add(a, uint32(t+48)))
	ht = *(*int32)(unsafe.Add(a, uint32(t+56)))
	m.StepsLeft = b - 1
	Fn5863(m, hs, ht*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, t, 108)
	a = m.M
	b = m.StepsLeft
	goto l
cc:
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	goto cd
aZ:
	*(*int32)(unsafe.Add(a, uint32(c+112))) = 0
	hG = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aw = hG
	goto a0
a1:
	a8 = 0
	hI = m.G1
	if hI == 2 {
		goto cw
	}
	ax = aw
	df = a8
	dg = a8
cx:
	hQ = m.G1
	if hQ == 2 {
		goto cy
	}
	dh = a8
cz:
	hX = m.G1
	if hX == 0 {
		goto cA
	}
	bb = df
	Z = dg
cB:
	hZ = m.G1
	di = 0
	if base.B2i32(hZ == di)|base.B2i32(dh == di) != 0 {
		goto cC
	}
	bc = ax
cD:
	h2 = m.G1
	if h2 == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ie = m.G1
	if ie == 1 {
		h = e
		i = c
		j = d
		k = aw
		l = u
		n = N
		o = O
		p = 11
		goto a
	}
	bf = dl
	goto a2
cw:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 12
	hM = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(hM)))
	hN = *(*int32)(unsafe.Add(a, uint32(a9)))
	hO = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	ax = hN
	df = hP
	dg = hO
	goto cx
cF:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = 0
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ax
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = bb
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 12
	dl = 0
	goto m
cy:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	dh = hW
	goto cz
cA:
	hY = m.G0
	ba = hY - 32
	m.G0 = ba
	bb = ba + 8
	Z = ba
	goto cB
cC:
	m.StepsLeft = b - 1
	h0 = Fn12530(m, ax, bb)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		goto cF
	}
	bc = h0
	goto cD
cE:
	if bc != 0 {
		bd = bc
		goto c
	}
	dj = 59
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if h3 != 2 {
		bd = dj
		goto c
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	if h4&36 != 0 {
		bd = dj
		goto c
	}
	dk = 1
cG:
	m.G0 = Z + 32
	dl = dk
	goto m
c:
	*(*int32)(unsafe.Add(a, _consts[41])) = bd
	dk = 0
	goto cG
a3:
	if bf != 0 {
		goto cH
	}
	do = N
cI:
	dp = *(*int32)(unsafe.Add(a, _consts[43]))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+56))
	if dq < 0 {
		goto cJ
	}
	dr = dq
cK:
	if dr == d {
		ay = dp
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, _consts[44]))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+56))
	if dt < 0 {
		goto cL
	}
	du = dt
cM:
	if du == d {
		ay = ds
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, _consts[45]))
	dv = *(*int32)(unsafe.Add(a, uint32(bg)+56))
	if dv < 0 {
		goto cN
	}
	dw = dv
cO:
	if dw != d {
		dx = bg
		goto cP
	}
	ay = bg
n:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ay
	dx = ay
cP:
	az = base.B2i32(u&1048576 == 0)
	bh = dx
	bi = do
	goto a4
cH:
	dm = c + 12
	ih = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = ih | 48
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	do = dn
	goto cI
cJ:
	*(*int32)(unsafe.Add(a, _consts[41])) = 8
	dr = -1
	goto cK
cL:
	*(*int32)(unsafe.Add(a, _consts[41])) = 8
	du = -1
	goto cM
cN:
	*(*int32)(unsafe.Add(a, _consts[41])) = 8
	dw = -1
	goto cO
a5:
	dy = ii
	goto a6
a7:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(f == 12) != 0 {
		goto cQ
	}
	dz = c
cR:
	dA = dz
	goto a8
cQ:
	m.StepsLeft = b - 1
	ik = Fn6618(m, c)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		h = e
		i = c
		j = az
		k = bh
		l = u
		n = bi
		o = O
		p = 12
		goto a
	}
	dz = ik
	goto cR
a9:
	m.G0 = g + 48
	m.StepsLeft = b
	return e
I:
	io = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = io
	goto J
K:
	m.StepsLeft = b - 1
	Fn5099(m, aA, 25183820, 0)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		h = aA
		i = bj
		j = bk
		k = bl
		l = bm
		n = bn
		o = bo
		p = 13
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	it = *(*int32)(unsafe.Add(a, _consts[41]))
	aB = it
	goto P
Q:
	dC = 0
	iv = m.G1
	if iv == 2 {
		goto cS
	}
	aC = aB
	bv = dC
cT:
	iC = m.G1
	if iC == 2 {
		goto cU
	}
	bw = dC
cV:
	iJ = m.G1
	dE = 0
	if base.B2i32(iJ == dE)|base.B2i32(bw == dE) != 0 {
		goto cW
	}
	bx = aC
cX:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(bw == 1) != 0 {
		goto cY
	}
cZ:
	iO = m.G1
	if iO == 0 {
		goto c0
	}
c1:
	iY = m.G1
	if iY == 1 {
		h = aB
		i = bp
		j = bq
		k = br
		l = bs
		n = bt
		o = bu
		p = 14
		goto a
	}
	goto R
cS:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 8
	iz = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(dD)))
	iB = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	aC = iA
	bv = iB
	goto cT
o:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = dH
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dG
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = bv
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 8
	goto c1
cU:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	bw = iI
	goto cV
cW:
	m.StepsLeft = b - 1
	iK = Fn5225(m, aC, bv)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		dG = aC
		dH = 0
		goto o
	}
	bx = iK
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn5273(m, bx)
	a = m.M
	b = m.StepsLeft
	dF = 1
	iN = m.G1
	if iN == dF {
		dG = bx
		dH = dF
		goto o
	}
	goto cZ
c0:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	goto V
W:
	i2 = m.G1
	if i2 == 2 {
		goto c2
	}
	bE = 25345920
	aE = g
c3:
	i9 = m.G1
	if i9 == 2 {
		goto c4
	}
	dK = 0
c5:
	jg = m.G1
	if jg == 0 {
		goto c6
	}
c7:
	ji = m.G1
	dM = 0
	if base.B2i32(ji == dM)|base.B2i32(dK == dM) != 0 {
		goto c8
	}
c9:
	jk = m.G1
	if jk == 0 {
		goto da
	}
db:
	ju = m.G1
	if ju == 1 {
		h = by
		i = bz
		j = aD
		k = bA
		l = bB
		n = bC
		o = bD
		p = 15
		goto a
	}
	goto X
c2:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 8
	i6 = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	i8 = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	bE = i7
	aE = i8
	goto c3
dc:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = 0
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = bE
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = aE
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 8
	goto db
c4:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 4
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	dK = jf
	goto c5
c6:
	jh = m.G0
	dL = jh - 16
	m.G0 = dL
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = aE
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn5127(m, bE, aE)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		goto dc
	}
	goto c9
da:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 57
	jx = *(*int32)(unsafe.Add(a, _consts[46]))
	aF = g + 16
	aG = jx
	goto ab
ac:
	jz = m.G1
	if jz == 2 {
		goto dd
	}
	aH = 1
	bL = aF
	bM = aG
de:
	jH = m.G1
	jI = m.G1
	if jI == 2 {
		goto df
	}
	dQ = 0
dg:
	if base.B2i32(jH == 0)|base.B2i32(dQ == 0) != 0 {
		goto dh
	}
	dS = aH
di:
	jR = m.G1
	if jR == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	j1 = m.G1
	if j1 == 1 {
		h = aF
		i = aG
		j = bF
		k = bG
		l = bH
		n = bI
		o = bJ
		p = 16
		goto a
	}
	bO = dT
	goto ad
dd:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 12
	jD = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(jD)))
	jE = *(*int32)(unsafe.Add(a, uint32(bK)))
	jF = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	aH = jE
	bL = jF
	bM = jG
	goto de
dk:
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = dR
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + 4
	jX = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aH
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = bM
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 12
	dT = 0
	goto p
df:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 4
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	dQ = jO
	goto dg
dh:
	dR = 0
	m.StepsLeft = b - 1
	jP = Fn7689(m, aH, bL, bM, dR)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		goto dk
	}
	dS = jP
	goto di
dj:
	dT = dS
	goto p
ae:
	j3 = m.G1
	if j3 == 2 {
		goto dl
	}
	bP = bO
dm:
	ka = m.G1
	kb = m.G1
	if kb == 2 {
		goto dn
	}
	dU = 0
do:
	if base.B2i32(ka == 0)|base.B2i32(dU == 0) != 0 {
		goto dp
	}
dq:
	kj = m.G1
	if kj == 0 {
		goto dr
	}
ds:
	ku = m.G1
	if ku == 1 {
		h = bO
		i = aG
		j = bF
		k = bG
		l = bH
		n = bI
		o = bJ
		p = 17
		goto a
	}
	goto af
dl:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	bP = j9
	goto dm
dt:
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = 0
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	dV = 4
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + dV
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = bP
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + dV
	goto ds
dn:
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke - 4
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	dU = kh
	goto do
dp:
	m.StepsLeft = b - 1
	Fn5297(m, bP, 6, 10)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		goto dt
	}
	goto dq
dr:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6691(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, cK, cL, cM, cN, cO, y, cP, cQ, cR, cS, cT, cU, cV, p, d int32
	var bQ, I, J, bR, K, cW, cX, cY, cZ, c0, c1, c2, f, c3, c4, bS int32
	var E, e, c5, c6, bT, bU, aN, am, s, c7, L, bV, aO, aP, aQ, c8 int32
	var bW, c9, da, bX, z, db, bY, dc, aR, dd, c, v, de, r, df, bZ int32
	var b0, an, aS, ao, t, dg, ap, aT, aU, dh, b1, di, dj, b2, dk, b3 int32
	var dl, b4, aq, N, w, dm, dn, do, ar, dp, dq, as, F, dr, b5, q int32
	var b6, b7, x, ds, at, A, dt, du, dv, au, dw, av, dx, dy, aV, u int32
	var dz, dA, b8, O, dB, dC, dD, B, dE, P, dF, b9, ca, dG, dH, cb int32
	var Q, aW, aw, ax, aX, cc, dI, cd, ay, R, S, dJ, dK, dL, az, T int32
	var aY, aZ, a0, U, ce, V, W, aA, cf, dM, cg, ch, dN, dO, aB, aC int32
	var aD, aE, ci, cj, ck, cl, cm, cn, X, Y, Z, aa, ab, dP, G, ac int32
	var ad, ae, af, ag, dQ, dR, dS, co, a1, a2, a3, a4, a5, dT, dU, aF int32
	var dV, dW, dX, H, ah, ai, aj, ak, al, dY, dZ, d0, cp, a6, a7, a8 int32
	var a9, ba, bb, bc, d1, d2, aG, d3, d4, d5, cq, bd, be, bf, bg, bh int32
	var bi, bj, d6, d7, aH, d8, d9, ea, cr, bk, bl, bm, bn, bo, bp, bq int32
	var eb, ec, aI, ed, ee, ef, cs, br, bs, bt, bu, bv, bw, bx, eg, eh int32
	var aJ, ei, ej, ek, ct, by, bz, bA, bB, bC, bD, bE, el, em, aK, en int32
	var eo, ep, cu, bF, bG, bH, bI, bJ, bK, bL, eq, er, aL, es, et, eu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, ev, ew, bM, ex, ey, ez, eA, eB int32
	var eC, cD, eD, eE, aM, bN, eF, eG, eH, eI, eJ, eK, eL, bO, eM, cE int32
	var eN, eO, bP, eP, cF, eQ, eR, cG, cH, eS, eT, eU, eV, eW, eX, cI int32
	var eY, eZ, e0, e1, e2, g, h, i, j, k, l, n, o, e3, e4, e5 int32
	var e6, e7, e8, C, e9, fa, fb int32
	var cJ, fc, fd int64
	D = 0
	cK = m.G1
	if cK == 2 {
		goto i
	}
	p = l0
	d = l1
	bQ = D
	I = D
	J = D
	bR = D
	K = D
j:
	cW = m.G1
	if cW == 2 {
		goto k
	}
	f = D
l:
	c3 = m.G1
	if c3 == 0 {
		goto m
	}
	E = bQ
	e = bR
n:
	c5 = m.G1
	if c5 == 0 {
		goto o
	}
	aN = E
	am = I
	s = J
p:
	c7 = m.G1
	if c7 == 0 {
		goto q
	}
	aP = aN
	aQ = K
r:
	c8 = m.G1
	bW = 0
	if base.B2i32(c8 == bW)|base.B2i32(f == bW) != 0 {
		goto s
	}
t:
	da = m.G1
	if da == 0 {
		goto u
	}
	bX = aP
	z = aQ
v:
	db = m.G1
	if db == 0 {
		goto w
	}
	c = bX
	v = am
x:
	de = m.G1
	if de == 0 {
		goto y
	}
	an = p
	aS = v
	ao = s
	t = z
z:
	dg = m.G1
	if dg == 0 {
		goto A
	}
	aU = aS
B:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
D:
	dj = m.G1
	if dj == 0 {
		goto E
	}
	b2 = aU
F:
	dk = m.G1
	if dk == 0 {
		goto G
	}
	aq = an
	N = b2
	w = ao
H:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
	ar = aq
J:
	dp = m.G1
	if dp == 0 {
		goto K
	}
	q = ar
	b6 = N
	b7 = w
	x = t
L:
	ds = m.G1
	if ds == 0 {
		goto M
	}
	at = b6
	A = b7
N:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
	au = at
P:
	dw = m.G1
	if dw == 0 {
		goto Q
	}
	aV = au
	u = A
R:
	dz = m.G1
	if dz == 0 {
		goto S
	}
	O = aV
T:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
V:
	dD = m.G1
	if dD == 0 {
		X = q
		Y = d
		Z = O
		aa = u
		ab = x
		goto b
	}
	B = O
W:
	dE = m.G1
	if dE == 0 {
		goto X
	}
	ay = B
	R = u
	S = x
Y:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
aa:
	dL = m.G1
	if dL == 0 {
		goto ab
	}
	cj = q
	ck = d
	cl = ay
	cm = R
	cn = S
ac:
	X = cj
	Y = ck
	Z = cl
	aa = cm
	ab = cn
b:
	dP = m.G1
	if dP == 0 {
		goto ad
	}
	G = X
	ac = Y
	ad = c
	ae = Z
	af = aa
	ag = ab
c:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
af:
	dS = m.G1
	if dS == 0 {
		goto ag
	}
	co = G
	a1 = ac
	a2 = ad
	a3 = ae
	a4 = af
	a5 = ag
ah:
	dT = m.G1
	if dT == 0 {
		goto ai
	}
	aF = co
aj:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
al:
	dX = m.G1
	if dX == 0 {
		goto am
	}
	H = aF
	ah = a1
	ai = a2
	aj = a3
	ak = a4
	al = a5
d:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(f == 8) != 0 {
		goto an
	}
ao:
	d0 = m.G1
	if d0 == 0 {
		goto ap
	}
	cp = H
	a6 = ah
	a7 = ai
	a8 = aj
	a9 = ak
	ba = e
	bb = f
	bc = al
aq:
	d1 = m.G1
	if d1 == 0 {
		goto ar
	}
	aG = cp
as:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(bb == 9) != 0 {
		goto at
	}
au:
	d5 = m.G1
	if d5 == 0 {
		goto av
	}
	cq = aG
	bd = a6
	be = a7
	bf = a8
	bg = a9
	bh = ba
	bi = bb
	bj = bc
aw:
	d6 = m.G1
	if d6 == 0 {
		goto ax
	}
	aH = cq
ay:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(bi == 10) != 0 {
		goto az
	}
aA:
	ea = m.G1
	if ea == 0 {
		goto aB
	}
	cr = aH
	bk = bd
	bl = be
	bm = bf
	bn = bg
	bo = bh
	bp = bi
	bq = bj
aC:
	eb = m.G1
	if eb == 0 {
		goto aD
	}
	aI = cr
aE:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(bp == 11) != 0 {
		goto aF
	}
aG:
	ef = m.G1
	if ef == 0 {
		goto aH
	}
	cs = aI
	br = bk
	bs = bl
	bt = bm
	bu = bn
	bv = bo
	bw = bp
	bx = bq
aI:
	eg = m.G1
	if eg == 0 {
		goto aJ
	}
	aJ = cs
aK:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(bw == 12) != 0 {
		goto aL
	}
aM:
	ek = m.G1
	if ek == 0 {
		goto aN
	}
	ct = aJ
	by = br
	bz = bs
	bA = bt
	bB = bu
	bC = bv
	bD = bw
	bE = bx
aO:
	el = m.G1
	if el == 0 {
		goto aP
	}
	aK = ct
aQ:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(bD == 13) != 0 {
		goto aR
	}
aS:
	ep = m.G1
	if ep == 0 {
		goto aT
	}
	cu = aK
	bF = by
	bG = bz
	bH = bA
	bI = bB
	bJ = bC
	bK = bD
	bL = bE
aU:
	eq = m.G1
	if eq == 0 {
		goto aV
	}
	aL = cu
aW:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(bK == 14) != 0 {
		goto aX
	}
aY:
	eu = m.G1
	if eu == 0 {
		goto aZ
	}
	cv = aL
	cw = bF
	cx = bG
	cy = bH
	cz = bI
	cA = bJ
	cB = bK
	cC = bL
a0:
	ev = m.G1
	if ev == 0 {
		goto a1
	}
	bM = cv
a2:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(cB == 15) != 0 {
		goto a3
	}
a4:
	e2 = m.G1
	if e2 == 0 {
		goto a5
	}
	m.StepsLeft = b
	return
i:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 28
	cO = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(y)))
	cQ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(y)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(y)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	p = cP
	d = cV
	bQ = cQ
	I = cR
	J = cS
	bR = cT
	K = cU
	goto j
a:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = o
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = n
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 28
	m.StepsLeft = b
	return
k:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	f = c2
	goto l
m:
	c4 = m.G0
	bS = c4 - 32
	m.G0 = bS
	E = base.B2i32(p == 0)
	e = bS
	goto n
o:
	if E != 0 {
		G = p
		ac = d
		ad = E
		ae = I
		af = J
		ag = K
		goto c
	}
	if p&3 != 0 {
		G = p
		ac = d
		ad = E
		ae = I
		af = J
		ag = K
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c6&31 != 12 {
		G = p
		ac = d
		ad = E
		ae = I
		af = J
		ag = K
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(p+16)))
	bU = bT & -2
	aN = bU
	am = bT
	s = bU
	goto p
q:
	L = aN
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = base.B2i32(L == 27762560)
	if L == 27762560 {
		bX = L
		z = bV
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if aO != 0 {
		L = aO
		goto a6
	}
	aP = aO
	aQ = bV
	goto r
s:
	m.StepsLeft = b - 1
	Fn5139(m, s, 27762560)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		g = p
		h = d
		i = aP
		j = am
		k = s
		l = e
		n = aQ
		o = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bY = p + 20
	if am&1 == 0 {
		goto a7
	}
	aR = bY
a8:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aR+9))))
	c = aR
	v = base.B2i32(dd&2 == 0)
	goto x
a7:
	dc = *(*int32)(unsafe.Add(a, uint32(bY)))
	aR = dc
	goto a8
y:
	if v != 0 {
		q = p
		b6 = v
		b7 = s
		x = z
		goto L
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if r == 2 {
		co = r
		a1 = d
		a2 = c
		a3 = v
		a4 = s
		a5 = z
		goto ah
	}
	if r == 0 {
		H = r
		ah = d
		ai = c
		aj = v
		ak = s
		al = z
		goto d
	}
	if r&3 != 0 {
		H = r
		ah = d
		ai = c
		aj = v
		ak = s
		al = z
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(r)))
	if df&31 != 12 {
		H = r
		ah = d
		ai = c
		aj = v
		ak = s
		al = z
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(r+16)))
	b0 = bZ & -2
	an = r
	aS = b0
	ao = bZ
	t = b0
	goto z
A:
	ap = aS
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == 27762560 {
		b2 = ap
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ap+52)))
	if aT != 0 {
		ap = aT
		goto a9
	}
	aU = aT
	goto B
C:
	m.StepsLeft = b - 1
	Fn5139(m, t, 27762560)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	di = m.G1
	if di == b1 {
		g = an
		h = d
		i = c
		j = aU
		k = ao
		l = e
		n = t
		o = b1
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	b3 = an + 20
	if ao&1 == 0 {
		goto ba
	}
	b4 = b3
bb:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	aq = b4
	N = e + 8
	w = e + 4
	goto H
ba:
	dl = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = dl
	goto bb
I:
	m.StepsLeft = b - 1
	dn = Fn6674(m, aq, N, w)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		g = aq
		h = d
		i = c
		j = N
		k = w
		l = e
		n = t
		o = 2
		goto a
	}
	ar = dn
	goto J
K:
	dq = base.B2i32(ar == 0)
	if ar == 0 {
		cp = dq
		a6 = d
		a7 = c
		a8 = N
		a9 = w
		ba = e
		bb = f
		bc = t
		goto aq
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(as) < uint32(F) {
		cq = as
		bd = d
		be = c
		bf = F
		bg = w
		bh = e
		bi = f
		bj = t
		goto aw
	}
	dr = base.B2i32(uint32(as-F) < uint32(d))
	if uint32(as-F) < uint32(d) {
		cr = dr
		bk = d
		bl = c
		bm = F
		bn = w
		bo = e
		bp = f
		bq = t
		goto aC
	}
	b5 = c + 4
	*(*int32)(unsafe.Add(a, uint32(b5))) = d
	X = b5
	Y = d
	Z = F
	aa = w
	ab = t
	goto b
M:
	at = e + 8
	A = e + 4
	goto N
O:
	m.StepsLeft = b - 1
	du = Fn6674(m, c, at, A)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		g = q
		h = d
		i = c
		j = at
		k = A
		l = e
		n = x
		o = 3
		goto a
	}
	au = du
	goto P
Q:
	if au == 0 {
		cs = q
		br = d
		bs = c
		bt = au
		bu = A
		bv = e
		bw = f
		bx = x
		goto aI
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if av&1 != 0 {
		ct = q
		by = d
		bz = c
		bA = av
		bB = A
		bC = e
		bD = f
		bE = x
		goto aO
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if dx != 0 {
		cu = q
		bF = d
		bG = c
		bH = av
		bI = A
		bJ = e
		bK = f
		bL = x
		goto aU
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = av
	u = dy
	goto R
S:
	if u != 0 {
		B = aV
		goto W
	}
	dA = *(*int32)(unsafe.Add(a, _consts[47]))
	if uint32(d) < uint32(dA) {
		goto bc
	}
	b8 = 4
bd:
	O = b8
	goto T
bc:
	b8 = 2
	goto bd
U:
	m.StepsLeft = b - 1
	Fn6666(m, q, c, 0, d, O, 2)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		g = q
		h = d
		i = c
		j = O
		k = u
		l = e
		n = x
		o = 4
		goto a
	}
	goto V
X:
	P = B & 2
	if d == 0 {
		goto be
	}
	if P != 0 {
		goto bf
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cc
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cJ
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cJ
	dI = *(*int32)(unsafe.Add(a, _consts[47]))
	if uint32(d) < uint32(dI) {
		goto bg
	}
	cd = 4
bh:
	ay = B&128 | cd
	R = cc
	S = e + 8
	goto Y
be:
	if P != 0 {
		goto bi
	}
	b9 = B
bj:
	if b9&4 != 0 {
		goto bk
	}
bl:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 0
	cb = c + 8
	*(*int64)(unsafe.Add(a, uint32(cb))) = 8589934592
	X = cb
	Y = d
	Z = B
	aa = u
	ab = P
	goto b
bi:
	m.StepsLeft = b - 1
	Fn12771(m, u)
	a = m.M
	b = m.StepsLeft
	dF = *(*int32)(unsafe.Add(a, uint32(c+8)))
	b9 = dF
	goto bj
bk:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	dG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dH = *(*int32)(unsafe.Add(a, uint32(ca-8)))
	if dG != dH {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn12770(m, ca-24)
	a = m.M
	b = m.StepsLeft
bn:
	goto bl
bm:
	*(*int32)(unsafe.Add(a, _consts[41])) = 28
	goto bn
bf:
	m.StepsLeft = b - 1
	Q = Fn12773(m, u, d)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		cv = Q
		cw = d
		cx = c
		cy = B
		cz = u
		cA = e
		cB = f
		cC = P
		goto a0
	}
	aW = c + 4
	aw = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(d) <= uint32(aw) {
		aX = P
		goto f
	}
	ax = d - aw
	if ax == 0 {
		aX = ax
		goto f
	}
	base.MemoryFill(m, Q+aw, int32(0), ax)
	aX = ax
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	*(*int32)(unsafe.Add(a, uint32(aW))) = d
	X = Q
	Y = d
	Z = aW
	aa = aw
	ab = aX
	goto b
bg:
	cd = 2
	goto bh
Z:
	m.StepsLeft = b - 1
	Fn6666(m, q, S, 0, d, ay, 2)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		g = q
		h = d
		i = c
		j = ay
		k = R
		l = e
		n = S
		o = 5
		goto a
	}
	goto aa
ab:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az == 0 {
		aB = d
		aC = az
		aD = R
		aE = S
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aY != 0 {
		goto bo
	}
	U = R
bp:
	ce = d - U
	if ce == 0 {
		V = U
		goto g
	}
	base.MemoryFill(m, U+T, int32(0), ce)
	V = U
g:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W == 0 {
		aB = W
		aC = az
		aD = V
		aE = T
		goto e
	}
	aA = c + 8
	cf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if cf&2 != 0 {
		goto bq
	}
	cg = cf
br:
	if cg&4 == 0 {
		aB = W
		aC = aA
		aD = V
		aE = T
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	dN = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dO = *(*int32)(unsafe.Add(a, uint32(ch-8)))
	if dN != dO {
		goto bs
	}
	m.StepsLeft = b - 1
	Fn12770(m, ch-24)
	a = m.M
	b = m.StepsLeft
bt:
	aB = W
	aC = aA
	aD = V
	aE = T
e:
	ci = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ci
	fc = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = fd
	cj = ci
	ck = aB
	cl = aC
	cm = aD
	cn = aE
	goto ac
bo:
	if uint32(aY) < uint32(d) {
		goto bu
	}
	aZ = d
bv:
	if aZ != 0 {
		goto bw
	}
bx:
	a0 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(d) <= uint32(a0) {
		V = a0
		goto g
	}
	U = a0
	goto bp
bu:
	aZ = aY
	goto bv
bw:
	base.MemoryCopy(m, T, az, aZ)
	goto bx
bq:
	m.StepsLeft = b - 1
	Fn12771(m, W)
	a = m.M
	b = m.StepsLeft
	dM = *(*int32)(unsafe.Add(a, uint32(aA)))
	cg = dM
	goto br
bs:
	*(*int32)(unsafe.Add(a, _consts[41])) = 28
	goto bt
ad:
	m.G0 = e + 32
	m.StepsLeft = b
	return
ae:
	m.StepsLeft = b - 1
	Fn5140(m, G, 25219230)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		g = G
		h = ac
		i = ad
		j = ae
		k = af
		l = e
		n = ag
		o = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dU = *(*int32)(unsafe.Add(a, _consts[48]))
	aF = dU
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5099(m, aF, 25377368, 0)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		g = aF
		h = a1
		i = a2
		j = a3
		k = a4
		l = e
		n = a5
		o = 7
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn5140(m, H, 25219230)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		g = H
		h = ah
		i = ai
		j = aj
		k = ak
		l = e
		n = al
		o = 8
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	d2 = *(*int32)(unsafe.Add(a, _consts[48]))
	aG = d2
	goto as
at:
	m.StepsLeft = b - 1
	Fn5099(m, aG, 25377462, 0)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		g = aG
		h = a6
		i = a7
		j = a8
		k = a9
		l = ba
		n = bc
		o = 9
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	d7 = *(*int32)(unsafe.Add(a, _consts[48]))
	aH = d7
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5099(m, aH, 25377462, 0)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		g = aH
		h = bd
		i = be
		j = bf
		k = bg
		l = bh
		n = bj
		o = 10
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	ec = *(*int32)(unsafe.Add(a, _consts[2]))
	aI = ec
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5099(m, aI, 25375868, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		g = aI
		h = bk
		i = bl
		j = bm
		k = bn
		l = bo
		n = bq
		o = 11
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	eh = *(*int32)(unsafe.Add(a, _consts[48]))
	aJ = eh
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5099(m, aJ, 25377557, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		g = aJ
		h = br
		i = bs
		j = bt
		k = bu
		l = bv
		n = bx
		o = 12
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	em = *(*int32)(unsafe.Add(a, _consts[49]))
	aK = em
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5099(m, aK, 25375777, 0)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		g = aK
		h = by
		i = bz
		j = bA
		k = bB
		l = bC
		n = bE
		o = 13
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	er = *(*int32)(unsafe.Add(a, _consts[50]))
	aL = er
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5099(m, aL, 25376047, 0)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		g = aL
		h = bF
		i = bG
		j = bH
		k = bI
		l = bJ
		n = bL
		o = 14
		goto a
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	ew = *(*int32)(unsafe.Add(a, _consts[41]))
	bM = ew
	goto a2
a3:
	ey = m.G1
	if ey == 2 {
		goto by
	}
	aM = bM
	bN = 25298465
bz:
	eF = m.G1
	if eF == 2 {
		goto bA
	}
	bO = 0
bB:
	eM = m.G1
	cE = 0
	if base.B2i32(eM == cE)|base.B2i32(bO == cE) != 0 {
		goto bC
	}
	bP = aM
bD:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(bO == 1) != 0 {
		goto bE
	}
bF:
	eR = m.G1
	if eR == 0 {
		goto bG
	}
bH:
	e1 = m.G1
	if e1 == 1 {
		g = bM
		h = cw
		i = cx
		j = cy
		k = cz
		l = cA
		n = cC
		o = 15
		goto a
	}
	goto a4
by:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 8
	eC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(cD)))
	eE = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	aM = eD
	bN = eE
	goto bz
h:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = cH
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cG
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = bN
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 8
	goto bH
bA:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	bO = eL
	goto bB
bC:
	m.StepsLeft = b - 1
	eN = Fn5225(m, aM, bN)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		cG = aM
		cH = 0
		goto h
	}
	bP = eN
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn5273(m, bP)
	a = m.M
	b = m.StepsLeft
	cF = 1
	eQ = m.G1
	if eQ == cF {
		cG = bP
		cH = cF
		goto h
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, do, dp, dq, dr, ds, c, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, h, d, R, t int32
	var S, i, O, bM, bN, bO, bP, bQ, bR, bS, bT, bU, a2, T, a3, a4 int32
	var a5, dO, dP, dQ, dR, dS, dT, dU, u, dV, dW, av, v, bV, j, U int32
	var V, r, bW, dX, a6, aw, dY, P, ax, W, X, a7, a8, bX, bY, a9 int32
	var dZ, bZ, Y, ay, ba, d0, bb, b0, d1, bc, bd, be, az, d2, b1, aA int32
	var bf, aB, aC, d3, aD, bg, b2, d4, b3, Z, aa, ab, ac, b4, bh, ad int32
	var bi, aE, aF, f, bj, ae, aG, af, d5, d6, b5, aH, d7, d8, aI, b6 int32
	var b7, d9, bk, b8, b9, aJ, ag, s, n, l, o, p, ea, ca, eb, ec int32
	var ah, ed, cb, cc, cd, ce, bl, cf, ee, q, aK, bm, k, bn, w, ef int32
	var cg, ch, ci, cj, aL, ai, aj, aM, bo, eg, eh, ei, aN, ej, ck, ek int32
	var el, cl, cm, cn, bp, bq, co, cp, cq, cr, cs, br, bs, ak, Q, em int32
	var aO, en, ct, eo, al, aP, am, ep, cu, aQ, eq, cv, er, es, an, et int32
	var cw, bt, cx, cy, cz, cA, cB, bu, bv, bw, bx, eu, ev, cC, ao, ap int32
	var aq, ar, ew, aR, ex, aS, ey, ez, cD, cE, by, eA, eB, eC, as, eD int32
	var cF, cG, bz, cH, cI, cJ, cK, cL, cM, cN, bA, eE, bB, aT, eF, cO int32
	var cP, cQ, aU, cR, aV, cS, at, au, aW, aX, eG, eH, eI, aY, eJ, eK int32
	var eL, cT, cU, cV, aZ, a0, cW, cX, cY, cZ, c0, c1, bC, bD, bE, bF int32
	var bG, bH, bI, eM, c2, c3, bJ, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, de, eN, df, dg, eO, dh, bK, eP, eQ, eR, eS, eT, eU, di, eV int32
	var eW, bL, a1, eX, eY, eZ, e0, e1, e2, e3, dj, e4, e5, dk, e6, dl int32
	var e7, e8, e9, fa, fb, fc, fd, fe, dm, ff, fg, fh, fi, fj, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, fk, fl int32
	var fm, fn, fo, fp, e, fq, fr, fs int32
	var dn int64
	_ = d3
	g = 0
	do = m.G1
	if do == 2 {
		goto f
	}
	h = l0
	d = l1
	R = l2
	t = l3
	S = l4
	i = l5
	O = l6
	bM = g
	bN = g
	bO = g
	bP = g
	bQ = g
	bR = g
	bS = g
	bT = g
	bU = g
	a2 = g
	T = g
	a3 = g
	a4 = g
	a5 = g
g:
	dO = m.G1
	if dO == 2 {
		goto h
	}
	u = g
i:
	dV = m.G1
	if dV == 0 {
		goto j
	}
	bh = bM
	ad = bN
	bi = bO
	aE = bP
	aF = bQ
	f = bR
	bj = bS
	ae = bT
	aG = bU
	af = T
k:
	d5 = m.G1
	if d5 == 0 {
		goto l
	}
	aJ = bh
	ag = bi
	s = bj
	n = a2
	l = a3
	o = a4
	p = a5
m:
	ea = m.G1
	ca = 0
	if base.B2i32(ea == ca)|base.B2i32(u == ca) != 0 {
		goto n
	}
	ah = aJ
o:
	ed = m.G1
	if ed == 0 {
		goto p
	}
	q = O
	aK = ah
	bm = ad
	k = aE
	bn = aF
	w = aG
q:
	ef = m.G1
	if ef == 0 {
		goto r
	}
	ch = aK
	ci = bm
	cj = ag
	aL = af
s:
	ai = ch
	aj = ci
	aM = cj
	bo = bn
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = m.G1
	if eg == 0 {
		goto u
	}
	aN = bo
v:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(u == 1) != 0 {
		goto w
	}
x:
	el = m.G1
	if el == 0 {
		goto y
	}
	co = ai
	cp = aj
	cq = aM
	cr = aN
z:
	cs = co
	br = cp
	bs = cq
	ak = cr
	Q = aL
A:
	em = m.G1
	if em != 0 {
		goto B
	}
	aO = base.B2i32(o == 0)
C:
	en = m.G1
	if en == 0 {
		goto D
	}
	al = aO
	aP = br
	am = bs
E:
	ep = m.G1
	if ep == 0 {
		goto F
	}
	aQ = aP
G:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(u == 2) != 0 {
		goto H
	}
	an = aQ
I:
	et = m.G1
	if et == 0 {
		goto J
	}
	cz = am
	cA = ak
	cB = s
K:
	bu = an
	bv = cz
	bw = cA
	bx = cB
L:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(u == 3) != 0 {
		goto M
	}
N:
	cC = al
	ao = bu
	ap = bv
	aq = bw
	ar = bx
O:
	ew = m.G1
	if ew != 0 {
		goto P
	}
	aR = base.B2i32(p == 0)
Q:
	ex = m.G1
	if ex == 0 {
		goto R
	}
	aS = aR
S:
	ey = m.G1
	if ey == 0 {
		goto T
	}
	by = aS
U:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(u == 4) != 0 {
		goto V
	}
	as = by
W:
	eD = m.G1
	if eD == 0 {
		goto X
	}
	cI = ao
	cJ = ap
	cK = aq
Y:
	cL = as
	cM = cI
	cN = cJ
	bA = cK
Z:
	eE = m.G1
	if eE == 0 {
		goto aa
	}
	cP = cL
	cQ = cM
	aU = cN
	cR = bA
	aV = ar
ab:
	cS = d
	at = q
	au = cP
	aW = cQ
	aX = cR
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = m.G1
	if eG == 0 {
		goto ad
	}
	aY = cS
ae:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(u == 5) != 0 {
		goto af
	}
ag:
	eL = m.G1
	if eL == 0 {
		goto ah
	}
	cX = aY
	cY = at
	cZ = au
	c0 = aW
	c1 = aX
ai:
	bC = cX
	bD = cY
	bE = cZ
	bF = c0
	bG = aU
	bH = c1
	bI = aV
d:
	eM = m.G1
	if eM == 0 {
		goto aj
	}
	c2 = bC
	c3 = bD
	bJ = bE
	c4 = bF
	c5 = bG
	c6 = k
	c7 = bH
	c8 = bI
	c9 = w
	da = n
	db = Q
	dc = l
	dd = o
	de = p
ak:
	eN = m.G1
	if eN == 0 {
		goto al
	}
	bK = h
am:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(u == 6) != 0 {
		goto an
	}
ao:
	fj = m.G1
	if fj == 0 {
		goto ap
	}
	m.StepsLeft = b
	return
f:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 84
	ds = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	du = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+72))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+76))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+80))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = dt
	d = dN
	R = du
	t = dv
	S = dw
	i = dx
	O = dy
	bM = dz
	bN = dA
	bO = dB
	bP = dC
	bQ = dD
	bR = dE
	bS = dF
	bT = dG
	bU = dH
	a2 = dI
	T = dJ
	a3 = dK
	a4 = dL
	a5 = dM
	goto g
a:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = N
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = L
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 84
	m.StepsLeft = b
	return
h:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	u = dU
	goto i
j:
	dW = m.G0
	av = dW - 80
	m.G0 = av
	v = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	bV = 8
	j = *(*int32)(unsafe.Add(a, uint32(d+bV)))
	U = *(*int32)(unsafe.Add(a, uint32(i+60)))
	V = *(*int32)(unsafe.Add(a, uint32(U+bV)))
	r = *(*int32)(unsafe.Add(a, uint32(i+112)))
	bW = V + r<<2
	dX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if uint32(dX) <= uint32(j) {
		goto aq
	}
	bZ = r - 8
	if uint32(r) < uint32(bZ) {
		goto ar
	}
	Y = bZ
as:
	ay = r
	ba = bW - 4
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = base.B2i32(uint32(ay) <= uint32(Y))
	if uint32(ay) <= uint32(Y) {
		bc = Y
		bd = d0
		be = T
		goto c
	}
	bb = ay - 1
	b0 = *(*int32)(unsafe.Add(a, uint32(ba)))
	d1 = base.B2i32(uint32(j) < uint32(b0))
	if uint32(j) < uint32(b0) {
		ay = bb
		ba = ba - 4
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(i+112))) = bb
	Z = Y
	aa = d1
	ab = bb + v
	ac = T
b:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	bh = b4
	ad = base.B2i32(2 <= uint32((b4-105)&65535))
	bi = Z
	aE = aa
	aF = j
	f = av
	bj = v
	ae = ab
	aG = U
	af = ac
	goto k
c:
	az = av - -64
	d2 = *(*int32)(unsafe.Add(a, uint32(U)))
	b1 = *(*int32)(unsafe.Add(a, uint32(U+8)))
	aA = 0
	bf = d2 - 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(uint32(bf-aA)>>1) + aA
	aC = *(*int32)(unsafe.Add(a, uint32(b1+aB<<2)))
	if j == aC {
		goto av
	}
	d3 = base.B2i32(uint32(aC) < uint32(j))
	if uint32(aC) < uint32(j) {
		goto aw
	}
	aD = aA
ax:
	if uint32(aC) < uint32(j) {
		goto ay
	}
	bg = aB - 1
az:
	if uint32(aD) <= uint32(bg) {
		aA = aD
		bf = bg
		goto au
	}
	b2 = aD - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = b2 + v
	d4 = *(*int32)(unsafe.Add(a, uint32(b1+b2<<2)))
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = j - d4
aA:
	b3 = *(*int32)(unsafe.Add(a, uint32(av)+64))
	*(*int32)(unsafe.Add(a, uint32(i+112))) = b3 - v
	Z = bc
	aa = bd
	ab = b3
	ac = be
	goto b
aq:
	a6 = r + 1
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(a6) < uint32(aw) {
		goto aB
	}
aC:
	Z = aw
	aa = V
	ab = r + v
	ac = T
	goto b
aD:
	P = r + 9
	if uint32(P) < uint32(aw) {
		goto aE
	}
	ax = aw
aF:
	if uint32(ax) <= uint32(a6) {
		bc = ax
		bd = V
		be = P
		goto c
	}
	W = ax - 1
	X = r
	a7 = V + r<<2 + 4
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if uint32(j) < uint32(a8) {
		goto aH
	}
	bX = base.B2i32(a8 != j)
	if bX == 0 {
		goto aI
	}
	a9 = X + 1
	dZ = base.B2i32(W != a9)
	if W != a9 {
		X = a9
		a7 = a7 + 4
		goto aG
	}
	bc = W
	bd = dZ
	be = P
	goto c
aB:
	dY = *(*int32)(unsafe.Add(a, uint32(a6<<2+V)))
	if uint32(dY) <= uint32(j) {
		goto aD
	}
	goto aC
aE:
	ax = P
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(i+112))) = X
	Z = W
	aa = a8
	ab = X + v
	ac = P
	goto b
aI:
	bY = X + 1
	*(*int32)(unsafe.Add(a, uint32(i+112))) = bY
	Z = W
	aa = bX
	ab = bY + v
	ac = P
	goto b
ar:
	Y = 0
	goto as
av:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(az))) = v + aB
	goto aA
aw:
	aD = aB + 1
	goto ax
ay:
	bg = bf
	goto az
l:
	if ad != 0 {
		c2 = d
		c3 = O
		bJ = bh
		c4 = ad
		c5 = bi
		c6 = aE
		c7 = aF
		c8 = bj
		c9 = aG
		da = a2
		db = af
		dc = a3
		dd = a4
		de = a5
		goto ak
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b5 = 0
	aH = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if aH == b5 {
		aI = b5
		goto e
	}
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if d7 != 140 {
		aI = 0
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aH+24)))
	aI = base.B2i32(d8 != 0)
e:
	b6 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	b7 = d + 16
	d9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = d9<<(uint(bk)%32) | bk
	b8 = aI | base.B2i32(b6 != 0)
	if b8 != 0 {
		goto aJ
	}
	b9 = bk
aK:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = b9
	aJ = f + 32
	ag = b8
	s = b7
	n = aH
	l = d6
	o = aI
	p = b6
	goto m
aJ:
	b9 = 3
	goto aK
n:
	m.StepsLeft = b - 1
	eb = Fn6813(m, h, ae, l, 49, 2, aJ)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		x = h
		y = d
		z = O
		A = aJ
		B = ad
		C = ag
		D = aE
		E = aF
		F = s
		G = aG
		H = n
		I = af
		J = l
		K = o
		L = p
		N = 0
		goto a
	}
	ah = eb
	goto o
p:
	cb = t + 12
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ah+8))) = cc
	*(*int32)(unsafe.Add(a, uint32(cb))) = ah
	cd = cc + 4
	*(*int32)(unsafe.Add(a, uint32(cd))) = ah
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = dn
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = dn
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if O != 0 {
		goto aL
	}
	bl = f - -64
aM:
	cf = bl + 4
	ee = *(*int32)(unsafe.Add(a, uint32(cf)))
	q = ee
	aK = base.B2i32(ce == 0)
	bm = cd
	k = bl
	bn = ce
	w = cf
	goto q
aL:
	bl = O
	goto aM
r:
	if aK != 0 {
		cs = aK
		br = bm
		bs = ag
		ak = bn
		Q = af
		goto A
	}
	cg = 0
	ch = q + ag
	ci = cg
	cj = cg
	aL = d + 20
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(w))) = ai + bo
	eh = *(*int32)(unsafe.Add(a, uint32(aL)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh+aj)))
	aN = ei
	goto v
w:
	m.StepsLeft = b - 1
	Fn7118(m, h, aN, R, t, S, i, k)
	a = m.M
	b = m.StepsLeft
	ck = 1
	ek = m.G1
	if ek == ck {
		x = h
		y = d
		z = q
		A = ai
		B = aj
		C = aM
		D = k
		E = aN
		F = s
		G = w
		H = n
		I = aL
		J = l
		K = o
		L = p
		N = ck
		goto a
	}
	goto x
y:
	cl = aj + 4
	cm = 1
	cn = ai - cm
	bp = aM + cm
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(bp) < uint32(bq) {
		ai = cn
		aj = cl
		aM = bp
		bo = bq
		goto t
	}
	co = cn
	cp = cl
	cq = bp
	cr = bq
	goto z
B:
	aO = cs
	goto C
D:
	if aO != 0 {
		cC = aO
		ao = br
		ap = bs
		aq = ak
		ar = s
		goto O
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*int32)(unsafe.Add(a, uint32(k+4))) = ct + q + 1
	eo = *(*int32)(unsafe.Add(a, uint32(n+24)))
	al = eo
	aP = ct
	am = base.B2i32(p == 0)
	goto E
F:
	if am != 0 {
		bu = aP
		bv = am
		bw = ak
		bx = s
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 7
	cu = 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aP<<(uint(cu)%32) | cu
	aQ = f + 16
	goto G
H:
	cv = 2
	m.StepsLeft = b - 1
	er = Fn6813(m, h, ae, l, 49, cv, aQ)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		x = h
		y = d
		z = q
		A = al
		B = aQ
		C = am
		D = k
		E = ak
		F = s
		G = w
		H = n
		I = Q
		J = l
		K = o
		L = p
		N = cv
		goto a
	}
	an = er
	goto I
J:
	cw = an + 8
	bt = t + 12
	cx = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	*(*int32)(unsafe.Add(a, uint32(bt))) = an
	cy = cx + 4
	*(*int32)(unsafe.Add(a, uint32(cy))) = an
	cz = cy
	cA = bt
	cB = cw
	goto K
M:
	m.StepsLeft = b - 1
	Fn7118(m, h, al, R, t, S, i, k)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		x = h
		y = d
		z = q
		A = al
		B = bu
		C = bv
		D = k
		E = bw
		F = bx
		G = w
		H = n
		I = Q
		J = l
		K = o
		L = p
		N = 3
		goto a
	}
	goto N
P:
	aR = cC
	goto Q
R:
	if aR != 0 {
		bC = d
		bD = q
		bE = aR
		bF = ao
		bG = ap
		bH = aq
		bI = ar
		goto d
	}
	aS = o | base.B2i32(n == 0)
	goto S
T:
	if aS != 0 {
		cL = aS
		cM = ao
		cN = ap
		bA = aq
		goto Z
	}
	ez = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5
	cD = 1
	cE = ez<<(uint(cD)%32) | cD
	*(*int32)(unsafe.Add(a, uint32(f))) = cE
	by = cE
	goto U
V:
	m.StepsLeft = b - 1
	eB = Fn6813(m, h, ae, l, 49, 2, f)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		x = h
		y = d
		z = q
		A = by
		B = ao
		C = ap
		D = k
		E = aq
		F = ar
		G = w
		H = n
		I = Q
		J = l
		K = o
		L = p
		N = 4
		goto a
	}
	as = eB
	goto W
X:
	cF = as + 8
	cG = t + 12
	bz = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = bz
	*(*int32)(unsafe.Add(a, uint32(cG))) = as
	cH = bz + 4
	*(*int32)(unsafe.Add(a, uint32(cH))) = as
	cI = cH
	cJ = cF
	cK = bz
	goto Y
aa:
	bB = d + 28
	aT = *(*int32)(unsafe.Add(a, uint32(bB)))
	eF = base.B2i32(aT == 0)
	if aT == 0 {
		bC = d
		bD = q
		bE = eF
		bF = aT
		bG = bB
		bH = bA
		bI = ar
		goto d
	}
	cO = 0
	cP = cO
	cQ = aT
	aU = bB
	cR = cO
	aV = d + 32
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = at + aW
	eH = *(*int32)(unsafe.Add(a, uint32(aV)))
	eI = *(*int32)(unsafe.Add(a, uint32(au+eH)))
	aY = eI
	goto ae
af:
	m.StepsLeft = b - 1
	Fn7118(m, h, aY, R, t, S, i, k)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		x = h
		y = aY
		z = at
		A = au
		B = aW
		C = aU
		D = k
		E = aX
		F = aV
		G = w
		H = n
		I = Q
		J = l
		K = o
		L = p
		N = 5
		goto a
	}
	goto ag
ah:
	cT = au + 4
	cU = 1
	cV = at - cU
	aZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	a0 = aX + cU
	cW = base.B2i32(uint32(a0) < uint32(aZ))
	if uint32(a0) < uint32(aZ) {
		cS = cW
		at = cV
		au = cT
		aW = aZ
		aX = a0
		goto ac
	}
	cX = cW
	cY = cV
	cZ = cT
	c0 = aZ
	c1 = a0
	goto ai
aj:
	m.G0 = f + 80
	m.StepsLeft = b
	return
al:
	df = 65535
	dg = (bJ&df - 1) & df
	if uint32(dg) <= 151 {
		goto aN
	}
	dh = 25404859
aO:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = dh
	bK = f + 48
	goto am
aN:
	eO = *(*int32)(unsafe.Add(a, uint32(dg<<2)+uint32(_consts[51])))
	dh = eO
	goto aO
an:
	eQ = m.G1
	if eQ == 2 {
		goto aP
	}
	bL = 25203920
	a1 = bK
aQ:
	eX = m.G1
	if eX == 2 {
		goto aR
	}
	dj = 0
aS:
	e4 = m.G1
	if e4 == 0 {
		goto aT
	}
aU:
	e6 = m.G1
	dl = 0
	if base.B2i32(e6 == dl)|base.B2i32(dj == dl) != 0 {
		goto aV
	}
aW:
	e8 = m.G1
	if e8 == 0 {
		goto aX
	}
aY:
	fi = m.G1
	if fi == 1 {
		x = bK
		y = c2
		z = c3
		A = bJ
		B = c4
		C = c5
		D = c6
		E = c7
		F = c8
		G = c9
		H = da
		I = db
		J = dc
		K = dd
		L = de
		N = 6
		goto a
	}
	goto ao
aP:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 8
	eU = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(di)))
	eW = *(*int32)(unsafe.Add(a, uint32(di)+4))
	bL = eV
	a1 = eW
	goto aQ
aZ:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bL
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = a1
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 8
	goto aY
aR:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	dj = e3
	goto aS
aT:
	e5 = m.G0
	dk = e5 - 16
	m.G0 = dk
	*(*int32)(unsafe.Add(a, uint32(dk)+12)) = a1
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5127(m, bL, a1)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		goto aZ
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ew, ex, ey, ez, eA, i, eB, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var eK, eL, c, cU, F, cV, cW, aj, cX, C, cY, j, k, eM, eN, eO int32
	var eP, eQ, eR, eS, e, eT, cZ, c0, c1, c2, D, Q, R, g, ak, eU int32
	var al, N, bl, bm, c3, c4, c5, am, bn, an, c6, c7, c8, c9, da, db int32
	var dc, bo, dd, de, eV, df, dg, dh, bp, bq, ao, br, bs, bt, bu, ap int32
	var X, aq, S, Y, ar, E, eW, bv, G, as, T, at, au, di, dj, dk int32
	var av, bw, aw, dl, dm, dn, do, eX, dp, dq, bx, dr, ds, dt, du, dv int32
	var dw, dx, by, bz, bA, bB, bC, bD, bE, ax, Z, aa, ab, ac, d, eY int32
	var dy, bF, eZ, e0, e1, e2, e3, ay, e4, e5, e6, e7, bG, bH, bI, bJ int32
	var e8, e9, fa, fb, fc, fd, fe, bK, ff, dz, dA, fg, fh, ad, fi, bL int32
	var fj, fk, dB, fl, fm, dC, dD, dE, fn, fo, fp, fq, fr, fs, az, ft int32
	var fu, fv, dF, fw, f, fx, fy, fz, fA, fB, fC, fD, fE, aA, fF, fG int32
	var fH, fI, fJ, fK, fL, fM, dG, fN, fO, fP, fQ, fR, fS, fT, dH, fU int32
	var fV, fW, fX, fY, dI, dJ, fZ, dK, f0, dL, dM, dN, l, n, dO, dP int32
	var dQ, ae, H, B, f1, af, aB, dR, O, aC, ag, bM, bN, dS, dT, dU int32
	var bO, bP, bQ, dV, dW, dX, dY, dZ, bR, d0, d1, f2, d2, d3, bS, U int32
	var ah, bT, V, d4, I, W, aD, aE, d5, d6, d7, bU, bV, aF, d8, d9 int32
	var ea, eb, ec, bW, ed, ee, f3, ef, eg, eh, bX, bY, bZ, b0, b1, b2 int32
	var aG, J, K, P, f4, f5, f6, L, f7, f8, f9, ei, ga, aH, gb, b3 int32
	var b4, gc, gd, ai, ge, aI, ej, b5, b6, gf, aJ, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, gg, gh, gi, gj, gk, gl, gm, gn, ek, gp, gq, gr int32
	var gs, gt, gu, gv, el, gw, gx, cg, gy, em, en, gz, gA, gB, gC, gD int32
	var gE, gF, eo, gG, gH, gI, gJ, gK, gL, ep, gM, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, cq, cr, gN, eq, gO, gP, gQ, gR, gS, gT, gU, cs int32
	var gV, gW, gX, gY, gZ, g0, g1, g2, er, es, g3, g4, ct, g5, g6, g7 int32
	var g8, g9, ha, et, hb, hc, hd, he, hf, eu, hg, ev, cu, cv, cw, cx int32
	var cy, cz, cA, aK, cB, cC, cD, hh, cE, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, hi, hj, aW, hk, hl, hm, cF, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, hn, ho, a8, hp, hq, hr, cG, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, hs, ht, bk, hu, hv, hw, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, hx, hy, cT, hz, hA, hB int32
	var o, p, q, r, s, t, u, v, w, x, y, z, hC, hD, hE, hF int32
	var hG, hH, A, hI, hJ, hK int32
	_ = fk
	h = 0
	ew = m.G1
	if ew == 2 {
		goto p
	}
	c = l0
	cU = l1
	F = l2
	cV = h
	cW = h
	aj = h
	cX = h
	C = h
	cY = h
	j = h
	k = h
q:
	eM = m.G1
	if eM == 2 {
		goto r
	}
	e = h
s:
	eT = m.G1
	if eT == 0 {
		goto t
	}
	D = cU
	Q = cV
	R = cW
	g = cY
	ak = h
u:
	eU = m.G1
	if eU == 0 {
		goto v
	}
	ap = D
	X = F
	aq = Q
	S = R
	Y = h
	ar = aj
	E = cX
w:
	eW = m.G1
	if eW == 0 {
		goto x
	}
	ax = ap
	Z = X
	aa = aq
	ab = S
	ac = ar
	d = E
y:
	eY = m.G1
	dy = 0
	if base.B2i32(eY == dy)|base.B2i32(e == dy) != 0 {
		goto z
	}
	f = C
A:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	dK = ax
C:
	f0 = m.G1
	if f0 == 0 {
		goto D
	}
	dM = dK
	dN = g
	l = j
	n = k
E:
	dO = dM
	dP = Z
	dQ = aa
	ae = ab
	H = ac
	B = dN
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = m.G1
	if f1 == 0 {
		goto G
	}
	b2 = dO
	aG = dP
	J = dQ
	K = ae
	P = H
H:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	L = b2
J:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	ei = aG
L:
	ga = m.G1
	if ga != 0 {
		goto M
	}
	aH = base.B2i32(L == 0)
N:
	gb = m.G1
	if gb == 0 {
		goto O
	}
	b4 = aH
P:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(e == 4) != 0 {
		goto Q
	}
R:
	ai = b4
b:
	ge = m.G1
	if ge == 0 {
		goto S
	}
	b5 = L
	b6 = B
T:
	gf = m.G1
	if gf == 0 {
		cu = c
		cv = b5
		cw = ai
		cx = J
		cy = K
		cz = P
		cA = d
		aK = f
		cB = b6
		cC = l
		cD = n
		goto c
	}
	aJ = b5
	b7 = ai
	b8 = J
	b9 = K
	ca = P
	cb = d
	cc = f
	cd = b6
	ce = l
	cf = n
U:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
	ep = c
W:
	gM = m.G1
	if gM == 0 {
		goto X
	}
	ch = ep
	ci = aJ
	cj = b7
	ck = b8
	cl = b9
	cm = ca
	cn = cb
	co = cc
	cp = cd
	cq = ce
	cr = cf
Y:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
	ev = co
aa:
	cu = ch
	cv = ci
	cw = cj
	cx = ck
	cy = cl
	cz = cm
	cA = cn
	aK = ev
	cB = cp
	cC = cq
	cD = cr
c:
	hh = m.G1
	if hh == 0 {
		goto ab
	}
	cE = cu
	aL = cv
	aM = cw
	aN = cx
	aO = cy
	aP = cz
	aQ = cA
	aR = e
	aS = aK
	aT = cB
	aU = cC
	aV = cD
d:
	hi = m.G1
	if hi == 0 {
		goto ac
	}
	aW = cE
ad:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(aR == 7) != 0 {
		goto ae
	}
af:
	hm = m.G1
	if hm == 0 {
		goto ag
	}
	cF = aW
	aX = aL
	aY = aM
	aZ = aN
	a0 = aO
	a1 = aP
	a2 = aQ
	a3 = aR
	a4 = aS
	a5 = aT
	a6 = aU
	a7 = aV
e:
	hn = m.G1
	if hn == 0 {
		goto ah
	}
	a8 = cF
ai:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(a3 == 8) != 0 {
		goto aj
	}
ak:
	hr = m.G1
	if hr == 0 {
		goto al
	}
	cG = a8
	a9 = aX
	ba = aY
	bb = aZ
	bc = a0
	bd = a1
	be = a2
	bf = a3
	bg = a4
	bh = a5
	bi = a6
	bj = a7
f:
	hs = m.G1
	if hs == 0 {
		goto am
	}
	bk = cG
an:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(bf == 9) != 0 {
		goto ao
	}
ap:
	hw = m.G1
	if hw == 0 {
		goto aq
	}
	cH = bk
	cI = a9
	cJ = ba
	cK = bb
	cL = bc
	cM = bd
	cN = be
	cO = bf
	cP = bg
	cQ = bh
	cR = bi
	cS = bj
g:
	hx = m.G1
	if hx == 0 {
		goto ar
	}
	cT = cH
as:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(cO == 10) != 0 {
		goto at
	}
au:
	hB = m.G1
	if hB == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 44
	eA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	eC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(i)+24))
	eH = *(*int32)(unsafe.Add(a, uint32(i)+28))
	eI = *(*int32)(unsafe.Add(a, uint32(i)+32))
	eJ = *(*int32)(unsafe.Add(a, uint32(i)+36))
	eK = *(*int32)(unsafe.Add(a, uint32(i)+40))
	eL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = eB
	cU = eL
	F = eC
	cV = eD
	cW = eE
	aj = eF
	cX = eG
	C = eI
	cY = eH
	j = eJ
	k = eK
	goto q
a:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = z
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = y
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 44
	m.StepsLeft = b
	return 0
r:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	e = eS
	goto s
t:
	cZ = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = c0 + F
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	D = c2
	Q = cZ
	R = c2 & 1
	g = c1
	ak = c0
	goto u
v:
	if R == 0 {
		goto aw
	}
	bm = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	c3 = F + 1
	if uint32(bm) < uint32(c3) {
		cH = c
		cI = D
		cJ = F
		cK = Q
		cL = R
		cM = aj
		cN = bm
		cO = e
		cP = C
		cQ = g
		cR = j
		cS = k
		goto g
	}
	bq = D
	ao = int32(uint32(D) >> 1)
	br = R
	bs = c3
	bt = aj
	bu = bm
h:
	ap = bq
	X = ao - 15
	aq = ao
	S = br
	Y = bs
	ar = bt
	E = bu
	goto w
ax:
	c4 = N - 1
	c5 = 3
	am = c4 & c5
	if uint32(N-2) < uint32(c5) {
		goto ay
	}
	bn = 0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = bn + 4
	if c4&-4 != an {
		bn = an
		goto az
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(an+g-3)))
	c7 = 16711935
	c8 = base.I32_rotr(c6&c7, int32(8)) | base.I32_rotr(c6, int32(24))&c7
	c9 = base.B2i32(am == 0)
	if am == 0 {
		bq = an
		ao = c8
		br = am
		bs = bl
		bt = c9
		bu = al
		goto h
	}
	da = c8
	db = c9
	dc = bn + 5
aA:
	bo = ak + (dc + F)
	dd = da
	de = am
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	df = eV | dd<<8
	dg = 1
	dh = bo + dg
	bp = de - dg
	if bp != 0 {
		bo = dh
		dd = df
		de = bp
		goto aB
	}
	bq = dh
	ao = df
	br = bp
	bs = bl
	bt = db
	bu = al
	goto h
aw:
	al = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if D != 0 {
		goto aC
	}
	N = 9
aD:
	bl = N + F
	if uint32(bl) <= uint32(al) {
		goto ax
	}
	cH = c
	cI = D
	cJ = F
	cK = Q
	cL = R
	cM = N
	cN = al
	cO = e
	cP = C
	cQ = g
	cR = j
	cS = k
	goto g
aC:
	N = base.I32_ctz(D) + 1
	goto aD
ay:
	da = int32(uint32(D) >> (uint(N) % 32))
	db = N
	dc = 1
	goto aA
x:
	switch X {
	case 0:
	case 1:
		ch = c
		ci = ap
		cj = X
		ck = aq
		cl = S
		cm = ar
		cn = E
		co = C
		cp = g
		cq = j
		cr = k
		goto Y
	default:
		aJ = ap
		b7 = X
		b8 = aq
		b9 = S
		ca = ar
		cb = E
		cc = C
		cd = g
		ce = j
		cf = k
		goto U
	}
	bv = Y + ak
	G = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	as = G & 1
	if as == 0 {
		goto aE
	}
	au = Y + 1
	di = base.B2i32(uint32(E) < uint32(au))
	if uint32(E) < uint32(au) {
		cG = c
		a9 = G
		ba = di
		bb = as
		bc = S
		bd = au
		be = E
		bf = e
		bg = C
		bh = g
		bi = j
		bj = k
		goto f
	}
	bz = G
	bA = di
	bB = as
	bC = S
	bD = au
	bE = int32(uint32(G) >> 1)
i:
	ax = bz
	Z = bA
	aa = bB
	ab = bC
	ac = bD
	d = bE
	goto y
aF:
	dj = T - 1
	dk = 3
	av = dj & dk
	if uint32(T-2) < uint32(dk) {
		goto aG
	}
	bw = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = bw + 4
	if dj&-4 != aw {
		bw = aw
		goto aH
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aw+bv-3)))
	dm = 16711935
	dn = base.I32_rotr(dl, int32(24)) & dm
	do = base.I32_rotr(dl&dm, int32(8)) | dn
	eX = base.B2i32(av == 0)
	if av == 0 {
		bz = aw
		bA = eX
		bB = av
		bC = dn
		bD = at
		bE = do
		goto i
	}
	dp = do
	dq = bw + 5
aI:
	bx = ak + (dq + Y)
	dr = av
	ds = dp
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = ds << 8
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	dv = dt | du
	dw = 1
	dx = bx + dw
	by = dr - dw
	if by != 0 {
		bx = dx
		dr = by
		ds = dv
		goto aJ
	}
	bz = dx
	bA = dt
	bB = by
	bC = du
	bD = at
	bE = dv
	goto i
aE:
	if G != 0 {
		goto aK
	}
	T = 9
aL:
	at = Y + T
	if uint32(at) <= uint32(E) {
		goto aF
	}
	cG = c
	a9 = G
	ba = bv
	bb = as
	bc = T
	bd = at
	be = E
	bf = e
	bg = C
	bh = g
	bi = j
	bj = k
	goto f
aK:
	T = base.I32_ctz(G) + 1
	goto aL
aG:
	dp = int32(uint32(G) >> (uint(T) % 32))
	dq = 1
	goto aI
z:
	bF = 0
	eZ = m.G1
	if eZ == 2 {
		goto aM
	}
	bG = d
	bH = 27762996
	bI = bF
	bJ = bF
aN:
	e8 = m.G1
	if e8 == 2 {
		goto aO
	}
	bK = bF
aP:
	ff = m.G1
	dz = 0
	if base.B2i32(ff == dz)|base.B2i32(bK == dz) != 0 {
		goto aQ
	}
	ad = bI
aR:
	fi = m.G1
	if fi == 0 {
		goto aS
	}
	bL = bJ
aT:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(bK == 1) != 0 {
		goto aU
	}
aV:
	fm = m.G1
	if fm == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fw = m.G1
	if fw == 1 {
		o = c
		p = ax
		q = Z
		r = aa
		s = ab
		t = ac
		u = d
		v = C
		w = g
		x = j
		y = k
		z = 0
		goto a
	}
	f = dF
	goto A
aM:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 16
	e3 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bG = e4
	bH = e7
	bI = e5
	bJ = e6
	goto aN
k:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = dE
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bG
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = dD
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 16
	dF = 0
	goto j
aO:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	bK = fe
	goto aP
aQ:
	dA = 0
	m.StepsLeft = b - 1
	fg = Fn5665(m, dA, 61466, 28)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		dC = bI
		dD = bJ
		dE = dA
		goto k
	}
	ad = fg
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(ad+16))) = 0
	bL = ad + 4
	goto aT
aU:
	m.StepsLeft = b - 1
	fk = Fn9448(m, bL, bH, bG)
	a = m.M
	b = m.StepsLeft
	dB = 1
	fl = m.G1
	if fl == dB {
		dC = ad
		dD = bL
		dE = dB
		goto k
	}
	goto aV
aW:
	dF = ad
	goto j
B:
	fy = m.G1
	if fy == 2 {
		goto aX
	}
	aA = f
aY:
	fF = m.G1
	fG = m.G1
	if fG == 2 {
		goto aZ
	}
	dG = 0
a0:
	if base.B2i32(fF == 0)|base.B2i32(dG == 0) != 0 {
		goto a1
	}
a2:
	fO = m.G1
	if fO == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dJ = 1
	fZ = m.G1
	if fZ == dJ {
		o = c
		p = ax
		q = Z
		r = aa
		s = ab
		t = ac
		u = d
		v = f
		w = g
		x = j
		y = k
		z = dJ
		goto a
	}
	dK = dI
	goto C
aX:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	aA = fE
	goto aY
a4:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = 0
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	dH = 4
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + dH
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = aA
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + dH
	dI = 0
	goto l
aZ:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	dG = fM
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn8395(m, aA)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		goto a4
	}
	goto a2
a3:
	dI = aA
	goto l
D:
	dL = base.B2i32(d <= 0)
	if d <= 0 {
		cu = c
		cv = dL
		cw = Z
		cx = aa
		cy = ab
		cz = ac
		cA = d
		aK = f
		cB = g
		cC = j
		cD = k
		goto c
	}
	dM = dL
	dN = 0
	l = f + 4
	n = c - -64
	goto E
G:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	aB = *(*int32)(unsafe.Add(a, uint32(af)))
	dR = aB + H
	O = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if O&1 == 0 {
		goto a5
	}
	bN = *(*int32)(unsafe.Add(a, uint32(af+4)))
	dS = H + 1
	if uint32(bN) < uint32(dS) {
		cF = c
		aX = O
		aY = bN
		aZ = af
		a0 = ae
		a1 = H
		a2 = d
		a3 = e
		a4 = f
		a5 = B
		a6 = l
		a7 = n
		goto e
	}
	U = bN
	ah = int32(uint32(O) >> 1)
	bT = ae
	V = dS
m:
	d4 = V + aB
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if I&1 == 0 {
		goto a6
	}
	aE = V + 1
	d5 = base.B2i32(uint32(U) < uint32(aE))
	if uint32(U) < uint32(aE) {
		cE = c
		aL = I
		aM = d5
		aN = ah
		aO = bT
		aP = aE
		aQ = d
		aR = e
		aS = f
		aT = B
		aU = l
		aV = n
		goto d
	}
	bY = I
	bZ = d5
	b0 = int32(uint32(I) >> 1)
	b1 = aE
n:
	b2 = bY
	aG = bZ
	J = ah
	K = b0
	P = b1
	goto H
a7:
	dT = ag - 1
	dU = 3
	bO = dT & dU
	if uint32(ag-2) < uint32(dU) {
		goto a8
	}
	bP = 0
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = bP + 4
	if dT&-4 != bQ {
		bP = bQ
		goto a9
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bQ+dR-3)))
	dW = 16711935
	dX = base.I32_rotr(dV&dW, int32(8)) | base.I32_rotr(dV, int32(24))&dW
	if bO == 0 {
		U = aC
		ah = dX
		bT = bO
		V = bM
		goto m
	}
	dY = dX
	dZ = bP + 5
ba:
	bR = aB + (dZ + H)
	d0 = dY
	d1 = bO
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	d2 = f2 | d0<<8
	d3 = 1
	bS = d1 - d3
	if bS != 0 {
		bR = bR + d3
		d0 = d2
		d1 = bS
		goto bb
	}
	U = aC
	ah = d2
	bT = bS
	V = bM
	goto m
a5:
	aC = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if O != 0 {
		goto bc
	}
	ag = 9
bd:
	bM = H + ag
	if uint32(bM) <= uint32(aC) {
		goto a7
	}
	cF = c
	aX = O
	aY = aC
	aZ = af
	a0 = ae
	a1 = H
	a2 = d
	a3 = e
	a4 = f
	a5 = B
	a6 = l
	a7 = n
	goto e
bc:
	ag = base.I32_ctz(O) + 1
	goto bd
a8:
	dY = int32(uint32(O) >> (uint(ag) % 32))
	dZ = 1
	goto ba
be:
	d6 = W - 1
	d7 = 3
	bU = d6 & d7
	if uint32(W-2) < uint32(d7) {
		goto bf
	}
	bV = 0
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = bV + 4
	if d6&-4 != aF {
		bV = aF
		goto bg
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aF+d4-3)))
	d9 = 16711935
	ea = base.I32_rotr(d8&d9, int32(8)) | base.I32_rotr(d8, int32(24))&d9
	if bU == 0 {
		bY = aF
		bZ = bU
		b0 = ea
		b1 = aD
		goto n
	}
	eb = ea
	ec = bV + 5
bh:
	bW = aB + (ec + V)
	ed = bU
	ee = eb
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	ef = f3 | ee<<8
	eg = 1
	eh = bW + eg
	bX = ed - eg
	if bX != 0 {
		bW = eh
		ed = bX
		ee = ef
		goto bi
	}
	bY = eh
	bZ = bX
	b0 = ef
	b1 = aD
	goto n
a6:
	if I != 0 {
		goto bj
	}
	W = 9
bk:
	aD = V + W
	if uint32(aD) <= uint32(U) {
		goto be
	}
	cE = c
	aL = I
	aM = U
	aN = ah
	aO = W
	aP = aD
	aQ = d
	aR = e
	aS = f
	aT = B
	aU = l
	aV = n
	goto d
bj:
	W = base.I32_ctz(I) + 1
	goto bk
bf:
	eb = int32(uint32(I) >> (uint(W) % 32))
	ec = 1
	goto bh
I:
	m.StepsLeft = b - 1
	f5 = Fn6840(m, c, J)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		o = c
		p = b2
		q = aG
		r = J
		s = K
		t = P
		u = d
		v = f
		w = B
		x = l
		y = n
		z = 2
		goto a
	}
	L = f5
	goto J
K:
	m.StepsLeft = b - 1
	f8 = Fn9467(m, l, L, K)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		o = c
		p = L
		q = aG
		r = J
		s = K
		t = P
		u = d
		v = f
		w = B
		x = l
		y = n
		z = 3
		goto a
	}
	ei = f8
	goto L
M:
	aH = ei
	goto N
O:
	if aH != 0 {
		ai = aH
		goto b
	}
	b3 = L & 3
	if b3 != 0 {
		ai = b3
		goto b
	}
	b4 = b3
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5669(m, f, L)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		o = c
		p = L
		q = b4
		r = J
		s = K
		t = P
		u = d
		v = f
		w = B
		x = l
		y = n
		z = 4
		goto a
	}
	goto R
S:
	aI = B + 1
	ej = base.B2i32(aI != d)
	if aI != d {
		dO = ej
		dP = ai
		dQ = J
		ae = K
		H = P
		B = aI
		goto F
	}
	b5 = ej
	b6 = aI
	goto T
V:
	gh = m.G1
	if gh == 2 {
		goto bl
	}
	ek = aJ
bm:
	gp = m.G1
	if gp == 2 {
		goto bn
	}
	el = 0
bo:
	gw = m.G1
	if gw == 0 {
		goto bp
	}
	cg = ek
bq:
	gy = m.G1
	em = 0
	if base.B2i32(gy == em)|base.B2i32(el == em) != 0 {
		goto br
	}
bs:
	gA = m.G1
	if gA == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	gL = m.G1
	if gL == 1 {
		o = c
		p = aJ
		q = b7
		r = b8
		s = b9
		t = ca
		u = cb
		v = cc
		w = cd
		x = ce
		y = cf
		z = 5
		goto a
	}
	ep = 0
	goto W
bl:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	ek = gn
	goto bm
bv:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = en
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	eo = 4
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + eo
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = cg
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + eo
	goto bu
bn:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	el = gv
	goto bo
bp:
	gx = *(*int32)(unsafe.Add(a, _consts[2]))
	cg = gx
	goto bq
br:
	en = 0
	m.StepsLeft = b - 1
	Fn5099(m, cg, 25287383, en)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		goto bv
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	eq = 0
	gO = m.G1
	if gO == 2 {
		goto bw
	}
	cs = eq
bx:
	gV = m.G1
	gW = m.G1
	if gW == 2 {
		goto by
	}
	er = eq
bz:
	if base.B2i32(gV == 0)|base.B2i32(er == 0) != 0 {
		goto bA
	}
	ct = cs
bB:
	g5 = m.G1
	if g5 == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hg = m.G1
	if hg == 1 {
		o = ch
		p = ci
		q = cj
		r = ck
		s = cl
		t = cm
		u = cn
		v = co
		w = cp
		x = cq
		y = cr
		z = 6
		goto a
	}
	ev = eu
	goto aa
bw:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	cs = gU
	goto bx
bD:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = es
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	et = 4
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + et
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = cs
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + et
	eu = 0
	goto o
by:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	er = g2
	goto bz
bA:
	es = 0
	m.StepsLeft = b - 1
	g3 = Fn5665(m, es, 65818, 12)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		goto bD
	}
	ct = g3
	goto bB
bC:
	*(*int64)(unsafe.Add(a, uint32(ct+4))) = 2
	eu = ct
	goto o
ab:
	m.StepsLeft = b
	return aK
ac:
	hj = *(*int32)(unsafe.Add(a, _consts[3]))
	aW = hj
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5099(m, aW, 25279759, 0)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		o = aW
		p = aL
		q = aM
		r = aN
		s = aO
		t = aP
		u = aQ
		v = aS
		w = aT
		x = aU
		y = aV
		z = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ho = *(*int32)(unsafe.Add(a, _consts[3]))
	a8 = ho
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5099(m, a8, 25279759, 0)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		o = a8
		p = aX
		q = aY
		r = aZ
		s = a0
		t = a1
		u = a2
		v = a4
		w = a5
		x = a6
		y = a7
		z = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ht = *(*int32)(unsafe.Add(a, _consts[3]))
	bk = ht
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5099(m, bk, 25279759, 0)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		o = bk
		p = a9
		q = ba
		r = bb
		s = bc
		t = bd
		u = be
		v = bg
		w = bh
		x = bi
		y = bj
		z = 9
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	hy = *(*int32)(unsafe.Add(a, _consts[3]))
	cT = hy
	goto as
at:
	m.StepsLeft = b - 1
	Fn5099(m, cT, 25279759, 0)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		o = cT
		p = cI
		q = cJ
		r = cK
		s = cL
		t = cM
		u = cN
		v = cP
		w = cQ
		x = cR
		y = cS
		z = 10
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bG, bH, bI, bJ, bK, j, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, f, t, G, ai, aj, ak, aO, aP, aQ, aR, aS, aT, bX int32
	var bY, bZ, b0, b1, b2, b3, h, b4, b5, aU, O, w, aV, s, P, al int32
	var u, aW, b6, Q, am, b7, aX, R, S, H, an, aY, aZ, a0, a1, T int32
	var ao, ap, aq, b8, ar, U, b9, a2, V, as, W, X, ca, Y, at, a3 int32
	var cb, a4, I, J, cc, cd, ce, au, Z, aa, av, g, i, e, aw, cf int32
	var a5, cg, ch, d, ci, cj, a6, a7, a8, ax, ck, a9, ay, az, aA, cl int32
	var ba, cm, bb, cn, x, co, bc, aB, bd, ab, aC, c, cp, be, cq, cr int32
	var K, cs, bf, bg, aD, ct, ac, aE, aF, cu, bh, cv, cw, y, cx, bi int32
	var bj, ad, aG, cy, bk, cz, cA, z, cB, bl, bm, ae, aH, cC, bn, cD int32
	var cE, A, cF, bo, bp, bq, aI, aJ, cG, br, bs, cH, cI, B, cJ, bt int32
	var bu, C, af, cK, bv, cL, cM, D, cN, bw, ag, cO, bx, cP, cQ, E int32
	var cR, aK, ah, cS, by, cT, cU, F, cV, aL, aM, cW, bz, cX, cY, L int32
	var cZ, aN, bA, c0, bB, c1, c2, N, c3, bC, bD, bE, k, l, n, o int32
	var p, q, c4, c5, c6, c7, c8, c9, r, da, db, dc int32
	var bF int64
	_ = ca
	v = 0
	bG = m.G1
	if bG == 2 {
		goto d
	}
	f = l0
	t = l1
	G = l2
	ai = l3
	aj = l4
	ak = l5
	aO = v
	aP = v
	aQ = v
	aR = v
	aS = v
	aT = v
e:
	bX = m.G1
	if bX == 2 {
		goto f
	}
	h = v
g:
	b4 = m.G1
	if b4 == 0 {
		goto h
	}
	Z = t
	aa = aO
	av = aP
	g = aQ
	i = aR
	e = aS
	aw = aT
i:
	cf = m.G1
	a5 = 0
	if base.B2i32(cf == a5)|base.B2i32(h == a5) != 0 {
		goto j
	}
	d = aw
k:
	ci = m.G1
	if ci == 0 {
		goto l
	}
	ay = Z
	az = G
	aA = av
m:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
	x = aa
o:
	co = m.G1
	if co == 0 {
		goto p
	}
	ab = ay
	aC = az
	c = aA
q:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
	K = x
s:
	cs = m.G1
	if cs == 0 {
		goto t
	}
	ac = ab
	aE = aC
	aF = K
u:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 3) != 0 {
		goto v
	}
	y = aF
w:
	cx = m.G1
	if cx == 0 {
		goto x
	}
	ad = ac
	aG = aE
y:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 4) != 0 {
		goto z
	}
	z = y
A:
	cB = m.G1
	if cB == 0 {
		goto B
	}
	ae = ad
	aH = aG
C:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(h == 5) != 0 {
		goto D
	}
	A = z
E:
	cF = m.G1
	if cF == 0 {
		goto F
	}
	aI = ae
	aJ = aH
G:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 6) != 0 {
		goto H
	}
	B = A
I:
	cJ = m.G1
	if cJ == 0 {
		goto J
	}
	C = aI
	af = aJ
K:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(h == 7) != 0 {
		goto L
	}
	D = B
M:
	cN = m.G1
	if cN == 0 {
		goto N
	}
	ag = af
O:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(h == 8) != 0 {
		goto P
	}
	E = D
Q:
	cR = m.G1
	if cR == 0 {
		goto R
	}
	ah = ag
S:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 9) != 0 {
		goto T
	}
	F = E
U:
	cV = m.G1
	if cV == 0 {
		goto V
	}
	aM = C
W:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(h == 10) != 0 {
		goto X
	}
	L = F
Y:
	cZ = m.G1
	if cZ == 0 {
		goto Z
	}
	bA = aM
aa:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(h == 11) != 0 {
		goto ab
	}
	N = g
ac:
	c3 = m.G1
	if c3 == 0 {
		goto ad
	}
ae:
	m.StepsLeft = b
	return
d:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 48
	bK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bS = *(*int32)(unsafe.Add(a, uint32(j)+32))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+36))
	bU = *(*int32)(unsafe.Add(a, uint32(j)+40))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+44))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = bL
	t = bW
	G = bM
	ai = bN
	aj = bO
	ak = bP
	aO = bQ
	aP = bR
	aQ = bS
	aR = bT
	aS = bU
	aT = bV
	goto e
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = q
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = p
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 48
	m.StepsLeft = b
	return
f:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	h = b3
	goto g
h:
	b5 = m.G0
	aU = 112
	O = b5 - aU
	m.G0 = O
	w = *(*int32)(unsafe.Add(a, uint32(t - -64)))
	aV = 8
	s = *(*int32)(unsafe.Add(a, uint32(G+aV)))
	P = *(*int32)(unsafe.Add(a, uint32(t+60)))
	al = *(*int32)(unsafe.Add(a, uint32(P+aV)))
	u = *(*int32)(unsafe.Add(a, uint32(t+aU)))
	aW = al + u<<2
	b6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(b6) <= uint32(s) {
		goto af
	}
	a1 = u - 8
	if uint32(u) < uint32(a1) {
		goto ag
	}
	T = a1
ah:
	ao = u
	ap = aW - 4
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ao) <= uint32(T) {
		ar = T
		goto c
	}
	aq = ao - 1
	b8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(s) < uint32(b8) {
		ao = aq
		ap = ap - 4
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(t+112))) = aq
	I = T
	J = w + aq
b:
	cc = *(*int32)(unsafe.Add(a, uint32(G+4)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if cd&16 != 0 {
		goto aj
	}
	au = 0
ak:
	Z = au + 44
	aa = I
	av = au
	g = J
	i = cc
	e = O
	aw = s
	goto i
c:
	U = O + 104
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	a2 = *(*int32)(unsafe.Add(a, uint32(P+8)))
	V = 0
	as = b9 - 1
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(uint32(as-V)>>1) + V
	X = *(*int32)(unsafe.Add(a, uint32(a2+W<<2)))
	if s == X {
		goto am
	}
	ca = base.B2i32(uint32(X) < uint32(s))
	if uint32(X) < uint32(s) {
		goto an
	}
	Y = V
ao:
	if uint32(X) < uint32(s) {
		goto ap
	}
	at = W - 1
aq:
	if uint32(Y) <= uint32(at) {
		V = Y
		as = at
		goto al
	}
	a3 = Y - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = a3 + w
	cb = *(*int32)(unsafe.Add(a, uint32(a2+a3<<2)))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = s - cb
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(O)+104))
	*(*int32)(unsafe.Add(a, uint32(t+112))) = a4 - w
	I = ar
	J = a4
	goto b
af:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	am = u + 1
	if uint32(am) < uint32(Q) {
		goto as
	}
at:
	I = Q
	J = w + u
	goto b
au:
	aX = u + 9
	if uint32(aX) < uint32(Q) {
		goto av
	}
	R = Q
aw:
	if uint32(R) <= uint32(am) {
		ar = R
		goto c
	}
	S = R - 1
	H = u
	an = al + u<<2 + 4
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(s) < uint32(aY) {
		goto ay
	}
	if aY == s {
		goto az
	}
	a0 = H + 1
	if S != a0 {
		H = a0
		an = an + 4
		goto ax
	}
	ar = S
	goto c
as:
	b7 = *(*int32)(unsafe.Add(a, uint32(am<<2+al)))
	if uint32(b7) <= uint32(s) {
		goto au
	}
	goto at
av:
	R = aX
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(t+112))) = H
	I = S
	J = w + H
	goto b
az:
	aZ = H + 1
	*(*int32)(unsafe.Add(a, uint32(t+112))) = aZ
	I = S
	J = w + aZ
	goto b
ag:
	T = 0
	goto ah
am:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = w + W
	goto ar
an:
	Y = W + 1
	goto ao
ap:
	at = as
	goto aq
aj:
	ce = *(*int32)(unsafe.Add(a, uint32(f+8)))
	au = ce
	goto ak
j:
	m.StepsLeft = b - 1
	cg = Fn6814(m, Z, 36)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		k = Z
		l = G
		n = aa
		o = av
		p = aw
		q = 0
		goto a
	}
	d = cg
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	cj = *(*int32)(unsafe.Add(a, uint32(f+8)))
	a6 = cj + 68
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8
	bF = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = bF
	*(*int64)(unsafe.Add(a, uint32(d+16))) = bF
	*(*int32)(unsafe.Add(a, uint32(d+12))) = a7
	ax = d + 32
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	a9 = ck & 192
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(a9)
	ay = a9
	az = a8
	aA = ax
	goto m
n:
	ba = 0
	m.StepsLeft = b - 1
	cm = Fn6810(m, f, g, i, 18, ba, ba)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cn = m.G1
	if cn == bb {
		k = ay
		l = az
		n = aa
		o = aA
		p = d
		q = bb
		goto a
	}
	x = cm
	goto o
p:
	bc = x + 8
	aB = ai + 12
	bd = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	*(*int32)(unsafe.Add(a, uint32(aB))) = x
	*(*int32)(unsafe.Add(a, uint32(bd+4))) = x
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = d
	ab = e + 96
	aC = bc
	c = aB
	goto q
r:
	be = 1
	m.StepsLeft = b - 1
	cq = Fn6813(m, f, g, i, 21, be, ab)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == be {
		k = ab
		l = aC
		n = x
		o = c
		p = d
		q = 2
		goto a
	}
	K = cq
	goto s
t:
	bf = K + 8
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(bg+4))) = K
	aD = d + 28
	ct = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = ct + 1
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 3
	ac = e + 80
	aE = bf
	aF = aD
	goto u
v:
	bh = 1
	m.StepsLeft = b - 1
	cv = Fn6813(m, f, g, i, 16, bh, ac)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == bh {
		k = ac
		l = aE
		n = aF
		o = c
		p = d
		q = 3
		goto a
	}
	y = cv
	goto w
x:
	bi = y + 8
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(bj+4))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = aj
	ad = e - -64
	aG = bi
	goto y
z:
	bk = 1
	m.StepsLeft = b - 1
	cz = Fn6813(m, f, g, i, 7, bk, ad)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == bk {
		k = ad
		l = aG
		n = y
		o = c
		p = d
		q = 4
		goto a
	}
	z = cz
	goto A
B:
	bl = z + 8
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(bm+4))) = z
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 7
	ae = e + 48
	aH = bl
	goto C
D:
	bn = 1
	m.StepsLeft = b - 1
	cD = Fn6813(m, f, g, i, 59, bn, ae)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == bn {
		k = ae
		l = aH
		n = z
		o = c
		p = d
		q = 5
		goto a
	}
	A = cD
	goto E
F:
	bo = A + 8
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	bq = bp + 4
	*(*int32)(unsafe.Add(a, uint32(bq))) = A
	aI = bq
	aJ = bo
	goto G
H:
	br = 0
	bs = 1
	m.StepsLeft = b - 1
	cH = Fn6877(m, f, g, i, 173, 5, br, bs, br)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == bs {
		k = aI
		l = aJ
		n = A
		o = c
		p = d
		q = 6
		goto a
	}
	B = cH
	goto I
J:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(B+8))) = bt
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	*(*int32)(unsafe.Add(a, uint32(bt+4))) = B
	bu = ak << 1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bu + 5
	C = bu
	af = e + 32
	goto K
L:
	bv = 1
	m.StepsLeft = b - 1
	cL = Fn6813(m, f, g, i, 60, bv, af)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == bv {
		k = C
		l = af
		n = B
		o = c
		p = d
		q = 7
		goto a
	}
	D = cL
	goto M
N:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = bw
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	*(*int32)(unsafe.Add(a, uint32(bw+4))) = D
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	ag = e + 16
	goto O
P:
	bx = 1
	m.StepsLeft = b - 1
	cP = Fn6813(m, f, g, i, 7, bx, ag)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == bx {
		k = C
		l = ag
		n = D
		o = c
		p = d
		q = 8
		goto a
	}
	E = cP
	goto Q
R:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = aK
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	*(*int32)(unsafe.Add(a, uint32(aK+4))) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 9
	ah = aK
	goto S
T:
	by = 1
	m.StepsLeft = b - 1
	cT = Fn6813(m, f, g, i, 60, by, e)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == by {
		k = C
		l = ah
		n = E
		o = c
		p = d
		q = 9
		goto a
	}
	F = cT
	goto U
V:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = aL
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	*(*int32)(unsafe.Add(a, uint32(aL+4))) = F
	aM = aL
	goto W
X:
	bz = 0
	m.StepsLeft = b - 1
	cX = Fn6810(m, f, g, i, 9, bz, bz)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		k = aM
		l = ah
		n = F
		o = c
		p = d
		q = 10
		goto a
	}
	L = cX
	goto Y
Z:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = aN
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(aN+4))) = L
	bA = aN
	goto aa
ab:
	bB = 0
	m.StepsLeft = b - 1
	c1 = Fn6810(m, f, g, i, 9, bB, bB)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		k = bA
		l = ah
		n = L
		o = c
		p = d
		q = 11
		goto a
	}
	N = c1
	goto ac
ad:
	bC = 8
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(N+bC))) = bD
	bE = 4
	*(*int32)(unsafe.Add(a, uint32(bD+bE))) = N
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d+bC))) = N
	*(*int32)(unsafe.Add(a, uint32(N+bE))) = d
	m.G0 = e + 112
	goto ae
}
func Fn7214(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ei, ej, ek, el, em, c, en, eo, ep, eq, er, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, t, aa, j, b9, av int32
	var ca, aw, a7, cb, ax, ay, cc, cd, az, ce, cf, a8, a9, ba, bb, eH int32
	var eI, eJ, eK, eL, eM, eN, u, eO, eP, cg, eQ, ch, bc, eR, ci, aA int32
	var ag, g, G, aB, aC, bd, eS, aD, eT, cj, ck, aE, cl, aF, ah, aG int32
	var ai, aH, cm, cn, eU, co, aI, aj, eV, cp, eW, cq, eX, eY, cr, eZ int32
	var cs, ct, be, ak, e0, cu, aJ, cv, cw, cx, cy, bf, bg, bh, bi, bj int32
	var bk, bl, bm, e1, cz, v, w, x, y, z, A, cA, bn, aK, bo, bp int32
	var al, k, f, e2, e3, e4, e5, e6, cB, aL, e7, cC, cD, e8, H, aM int32
	var l, ab, e9, fa, aN, am, fb, fc, cE, fd, aO, fe, cF, ff, cG, cH int32
	var cI, cJ, h, fg, an, I, ac, fh, cK, cL, fi, cM, cN, cO, cP, cQ int32
	var B, C, ad, bq, i, fj, fk, cR, ae, fl, fm, ao, fn, cS, fo, fp int32
	var fq, br, fr, D, fs, bs, bt, aP, cT, cU, cV, cW, cX, bu, cY, cZ int32
	var bv, c0, c1, bw, c2, c3, ft, bx, c4, c5, by, c6, aQ, fu, fv, fw int32
	var fx, fy, fz, bz, fA, fB, fC, bA, ap, bB, fD, fE, fF, fG, fH, fI int32
	var fJ, c7, fK, c8, bC, fL, c9, fM, fN, fO, fP, fQ, fR, fS, fT, bD int32
	var fU, fV, fW, da, fX, bE, fY, bF, db, fZ, dc, aR, f0, f1, aS, dd int32
	var de, df, aq, f2, bG, aT, f3, dg, dh, di, dj, ar, aU, bH, f4, J int32
	var aV, f5, af, f6, f7, f8, bI, aW, bJ, f9, ga, aX, aY, gb, dk, dl int32
	var bK, bL, bM, bN, gc, dm, dn, do, dp, dq, gd, dr, ds, dt, aZ, E int32
	var a0, as, n, ge, du, bO, dv, dw, dx, gf, gg, a1, gh, gi, a2, dy int32
	var dz, dA, dB, gj, gk, dC, bP, bQ, dD, dE, gl, dF, gm, bR, at, bS int32
	var bT, a3, dG, dH, dI, dJ, dK, bU, dL, dM, bV, dN, dO, bW, dP, dQ int32
	var gn, bX, dR, dS, dT, a4, dU, dV, a5, bY, bZ, b0, b1, gp, gq, gr int32
	var gs, gt, gu, b2, gv, gw, gx, b3, au, b4, gy, gz, gA, gB, gC, gD int32
	var gE, dW, gF, dX, b5, gG, dY, gH, gI, gJ, gK, gL, gM, gN, gO, b6 int32
	var gP, gQ, gR, gS, F, o, p, q, r, s, gT, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, gU, d7, d8, d9, ea, b7, eb, ec, gV, gW, gX, gY, gZ int32
	var g0, g1, ed, g2, g3, b8, a6, g4, g5, g6, g7, g8, g9, ha, ee, hb int32
	var hc, ef, hd, eg, he, hf, hg, hh, hi, hj, hk, hl, eh, hm, hn, ho int32
	var hp, hq, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, hr, hs, ht, hu, hv, hw, d, hx, hy, hz int32
	e = 0
	ei = m.G1
	if ei == 2 {
		goto l
	}
	t = l0
	aa = l1
	j = l2
	b9 = e
	av = e
	ca = e
	aw = e
	a7 = e
	cb = e
	ax = e
	ay = e
	cc = e
	cd = e
	az = e
	ce = e
	cf = e
	a8 = e
	a9 = e
	ba = e
	bb = e
m:
	eH = m.G1
	if eH == 2 {
		goto n
	}
	u = e
o:
	eO = m.G1
	if eO == 0 {
		goto p
	}
	aA = b9
	ag = ca
	g = cb
	G = cc
	aB = cd
	aC = ce
	bd = cf
q:
	eS = m.G1
	if eS == 0 {
		goto r
	}
	cj = aA
	ck = av
	aE = aw
	cl = a7
	aF = ax
s:
	ah = cj
	aG = ck
	ai = ag
	aH = cl
	cm = ay
	cn = az
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = m.G1
	if eU == 0 {
		goto u
	}
	aI = cm
	aj = cn
v:
	eV = m.G1
	if aj != 0 {
		goto w
	}
	cp = 1
x:
	if cp != 0 {
		goto y
	}
	be = ai
	ak = aH
z:
	e0 = m.G1
	if e0 == 0 {
		goto A
	}
	cw = ah
	cx = aG
	cy = aI
B:
	bf = cw
	bg = cx
	bh = be
	bi = aE
	bj = ak
	bk = aF
	bl = cy
	bm = aj
d:
	e1 = m.G1
	if e1 == 0 {
		goto C
	}
	cz = bl
	v = aB
	w = bm
	x = a8
	y = a9
	z = ba
	A = bb
D:
	cA = bf
	bn = bg
	aK = bh
	bo = bi
	bp = bj
	al = bk
	k = cz
	f = G
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = m.G1
	if e2 == 0 {
		goto F
	}
	aL = cA
G:
	e7 = m.G1
	if e7 == 0 {
		goto H
	}
	H = aL
	aM = bn
	l = bo
	ab = bp
I:
	e9 = m.G1
	if e9 == 0 {
		goto J
	}
	aN = aM
	am = aK
K:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(u == 1) != 0 {
		goto L
	}
	aO = aN
M:
	fe = m.G1
	if fe == 0 {
		goto N
	}
	cG = aO
	cH = ab
O:
	cI = cG
	cJ = am
	h = cH
P:
	fg = m.G1
	if fg == 0 {
		goto Q
	}
	an = cI
	I = cJ
	ac = al
R:
	fh = m.G1
	if fh == 0 {
		goto S
	}
	cO = H
	cP = an
	cQ = I
	B = l
	C = ac
T:
	ad = cO
	bq = cP
	i = cQ
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = m.G1
	if fj == 0 {
		goto U
	}
	ae = bq
V:
	fl = m.G1
	if fl == 0 {
		goto W
	}
	ao = ad
X:
	fn = m.G1
	if ao != 0 {
		goto Y
	}
	cS = 1
Z:
	if cS != 0 {
		goto aa
	}
	D = ao
ab:
	fs = m.G1
	if fs == 0 {
		goto ac
	}
	aQ = ae
ad:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(u == 3) != 0 {
		goto ae
	}
	bE = D
af:
	fY = m.G1
	if fY == 0 {
		F = bE
		o = aQ
		p = i
		q = B
		r = C
		s = f
		goto a
	}
	bF = bE
	db = aQ
ag:
	fZ = m.G1
	if fZ == 0 {
		goto ah
	}
	aS = bF
	dd = db
	de = i
	df = B
	aq = C
ai:
	f2 = m.G1
	if f2 == 0 {
		goto aj
	}
	dg = dd
	dh = de
	di = df
ak:
	dj = aS
	ar = dg
	aU = dh
	bH = di
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = m.G1
	if f4 == 0 {
		goto am
	}
	J = dj
	aV = bH
an:
	f5 = m.G1
	if f5 == 0 {
		goto ao
	}
	aW = aU
	bJ = aV
ap:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(u == 4) != 0 {
		goto aq
	}
ar:
	aX = aW
	aY = bJ
c:
	gb = m.G1
	if gb == 0 {
		goto as
	}
	bL = ar
	bM = aX
	bN = aY
at:
	gc = m.G1
	if gc == 0 {
		F = J
		o = bL
		p = bM
		q = bN
		r = aq
		s = f
		goto a
	}
	dm = J
	dn = bL
	do = bM
	dp = bN
	dq = aq
au:
	gd = m.G1
	if gd == 0 {
		goto av
	}
	ds = dn
	dt = dq
aw:
	aZ = dm
	E = ds
	a0 = do
	as = dp
	n = dt
f:
	ge = m.G1
	if ge == 0 {
		goto ax
	}
	a5 = aZ
	bY = E
	bZ = a0
	b0 = as
	b1 = f
ay:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(u == 5) != 0 {
		goto az
	}
aA:
	F = a5
	o = bY
	p = bZ
	q = b0
	r = n
	s = b1
a:
	gT = m.G1
	if gT == 0 {
		goto aB
	}
	d0 = F
	d1 = o
	d2 = p
	d3 = q
	d4 = h
	d5 = r
	d6 = s
aC:
	gU = m.G1
	if gU == 0 {
		goto aD
	}
	d7 = d0
	d8 = d1
	d9 = d2
	ea = d3
	b7 = d4
	eb = d5
	ec = d6
aE:
	gV = m.G1
	if gV == 0 {
		goto aF
	}
aG:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(u == 6) != 0 {
		goto aH
	}
aI:
	hq = m.G1
	if hq == 0 {
		goto aJ
	}
	m.StepsLeft = b
	return
l:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 80
	em = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	er = *(*int32)(unsafe.Add(a, uint32(c)+20))
	es = *(*int32)(unsafe.Add(a, uint32(c)+24))
	et = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+52))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+68))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+76))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = en
	aa = eG
	j = eo
	b9 = ep
	av = eq
	ca = er
	aw = es
	a7 = et
	cb = eu
	ax = ev
	ay = ew
	cc = ex
	cd = ey
	az = ez
	ce = eA
	cf = eB
	a8 = eC
	a9 = eD
	ba = eE
	bb = eF
	goto m
b:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = Z
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bd
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = Y
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 80
	m.StepsLeft = b
	return
n:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	u = eN
	goto o
p:
	eP = m.G0
	cg = eP - 16
	m.G0 = cg
	eQ = *(*int32)(unsafe.Add(a, uint32(t)))
	ch = t + 4
	bc = *(*int32)(unsafe.Add(a, uint32(ch)))
	eR = *(*int32)(unsafe.Add(a, uint32(bc)))
	ci = *(*int32)(unsafe.Add(a, uint32(bc+68)))
	aA = base.B2i32(ci == 0)
	ag = ci
	g = cg
	G = bc
	aB = eQ
	aC = eR
	bd = ch
	goto q
r:
	if aA != 0 {
		bf = aA
		bg = av
		bh = ag
		bi = aw
		bj = a7
		bk = ax
		bl = ay
		bm = az
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	eT = base.B2i32(aD == 0)
	if aD == 0 {
		bf = eT
		bg = av
		bh = ag
		bi = aw
		bj = aD
		bk = ax
		bl = ay
		bm = az
		goto d
	}
	cj = 8
	ck = 0
	aE = aa + 1
	cl = aD
	aF = G + 68
	goto s
u:
	co = *(*int32)(unsafe.Add(a, uint32(ah+ai)))
	aI = co
	aj = base.B2i32(co == 0)
	goto v
w:
	cp = eV
	goto x
y:
	eW = m.G1
	cq = 0
	if base.B2i32(eW == cq)|base.B2i32(u == cq) != 0 {
		goto aK
	}
aL:
	eY = m.G1
	if eY != 0 {
		goto aM
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aF)))
	eZ = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = cr
	ct = eZ
aN:
	be = cs
	ak = ct
	goto z
aK:
	m.StepsLeft = b - 1
	Fn7214(m, aI, aE, j)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		K = ah
		L = aG
		N = ai
		O = aE
		P = aH
		Q = aF
		R = aI
		S = G
		T = aB
		U = aj
		V = a8
		W = a9
		X = ba
		Y = bb
		Z = 0
		goto b
	}
	goto aL
aM:
	cs = ai
	ct = aH
	goto aN
A:
	cu = ah + 24
	aJ = aG + 1
	cv = base.B2i32(uint32(aJ) < uint32(ak))
	if uint32(aJ) < uint32(ak) {
		ah = cu
		aG = aJ
		ai = be
		aH = ak
		cm = cv
		cn = aj
		goto t
	}
	cw = cu
	cx = aJ
	cy = cv
	goto B
C:
	cz = 0
	v = G + 86
	w = aB & 2097152
	x = aC + 4
	y = aa + 1
	z = G + 88
	A = G + 80
	goto D
F:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if e3&128 == 0 {
		goto aO
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(A)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5+24)))
	cB = e6
aP:
	aL = base.B2i32(uint32(cB) <= uint32(k))
	goto G
aO:
	e4 = *(*int32)(unsafe.Add(a, uint32(z)))
	cB = e4 & 8191
	goto aP
H:
	if aL != 0 {
		d0 = aL
		d1 = bn
		d2 = aK
		d3 = bo
		d4 = bp
		d5 = al
		d6 = f
		goto aC
	}
	cC = k << 2
	cD = aC + cC
	e8 = *(*int32)(unsafe.Add(a, uint32(cD)))
	H = cC
	aM = base.B2i32(w == 0)
	l = cD
	ab = e8
	goto I
J:
	if aM != 0 {
		cI = aM
		cJ = aK
		h = ab
		goto P
	}
	fa = *(*int32)(unsafe.Add(a, _consts[52]))
	aN = fa
	am = g + 12
	goto K
L:
	m.StepsLeft = b - 1
	fc = Fn9464(m, aN, ab, am)
	a = m.M
	b = m.StepsLeft
	cE = 1
	fd = m.G1
	if fd == cE {
		K = H
		L = aN
		N = am
		O = l
		P = ab
		Q = al
		R = k
		S = f
		T = v
		U = w
		V = x
		W = y
		X = z
		Y = A
		Z = cE
		goto b
	}
	aO = fc
	goto M
N:
	if aO == 0 {
		d7 = H
		d8 = aO
		d9 = am
		ea = l
		b7 = ab
		eb = al
		ec = f
		goto aE
	}
	cF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = cF
	cH = ff
	goto O
Q:
	an = h
	I = h - 1
	ac = 0
	goto R
S:
	switch I {
	case 0:
		aZ = H
		E = an
		a0 = I
		as = l
		n = ac
		goto f
	default:
		aS = H
		dd = an
		de = I
		df = l
		aq = ac
		goto ai
	case 2:
		dm = H
		dn = an
		do = I
		dp = l
		dq = ac
		goto au
	case 27, 29, 31:
		cK = ac
		goto g
	case 28, 30:
		goto aQ
	case 79:
	}
	cM = *(*int32)(unsafe.Add(a, uint32(bd)))
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(cM+86))))
	cO = t
	cP = cN
	cQ = 0
	B = cN & 32
	C = cM + 108
	goto T
g:
	cL = l + 8
	fi = *(*int32)(unsafe.Add(a, uint32(cL)))
	aZ = cL
	E = fi
	a0 = I
	as = l
	n = cK
	goto f
aQ:
	cK = 1
	goto g
U:
	if B != 0 {
		goto aR
	}
	cR = t
aS:
	ae = base.B2i32(cR != ad)
	goto V
aR:
	fk = *(*int32)(unsafe.Add(a, uint32(C)))
	cR = fk
	goto aS
W:
	if ae != 0 {
		bF = ad
		db = ae
		goto ag
	}
	if uint32(i) <= uint32(aa) {
		F = ad
		o = ae
		p = i
		q = B
		r = C
		s = f
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, _consts[53]))
	ao = fm
	goto X
Y:
	cS = fn
	goto Z
aa:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(u == 2) != 0 {
		goto aT
	}
	br = ao
aU:
	fr = m.G1
	if fr == 0 {
		goto aV
	}
aW:
	D = br
	goto ab
aT:
	m.StepsLeft = b - 1
	fp = Fn10027(m, 25284198, 5)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		K = ao
		L = ae
		N = i
		O = B
		P = h
		Q = C
		R = k
		S = f
		T = v
		U = w
		V = x
		W = y
		X = z
		Y = A
		Z = 2
		goto b
	}
	br = fp
	goto aU
aV:
	*(*int32)(unsafe.Add(a, _consts[53])) = br
	goto aW
ac:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if bt <= bs {
		bx = bs
		goto h
	}
	if 174 < uint32(D) {
		goto aX
	}
	aP = D
aY:
	cT = *(*int32)(unsafe.Add(a, uint32(j+12)))
	cU = 2
	cV = cT + bt<<(uint(cU)%32)
	cW = 1
	cX = bt - cW
	bu = aP & cX
	cY = *(*int32)(unsafe.Add(a, uint32(cV+bu<<(uint(cU)%32))))
	if aP != int32(uint32(cY)>>(uint(cW)%32)) {
		goto aZ
	}
	c3 = bu
a0:
	ft = *(*int32)(unsafe.Add(a, uint32(cT+c3<<2)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = ft
	bx = 1
h:
	c4 = 0
	c5 = base.B2i32(bx == c4)
	if c5 == c4 {
		goto a1
	}
	c6 = c5
a2:
	aQ = c6
	goto ad
aX:
	aP = int32(uint32(D) >> 4)
	goto aY
aZ:
	cZ = bu
	bv = 1
	c0 = cY
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c0&1 == 0 {
		bx = bs
		goto h
	}
	c1 = 1
	bw = (cZ + bv) & cX
	c2 = *(*int32)(unsafe.Add(a, uint32(cV+bw<<2)))
	if aP != int32(uint32(c2)>>(uint(c1)%32)) {
		cZ = bw
		bv = bv + c1
		c0 = c2
		goto a3
	}
	c3 = bw
	goto a0
a1:
	by = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if by != 0 {
		F = D
		o = by
		p = i
		q = B
		r = C
		s = f
		goto a
	}
	c6 = by
	goto a2
ae:
	fv = m.G1
	if fv == 2 {
		goto a4
	}
	bA = j
	ap = D
	bB = 1
a5:
	fD = m.G1
	if fD == 2 {
		goto a6
	}
	c7 = 0
a7:
	fK = m.G1
	if fK == 0 {
		goto a8
	}
	bC = ap
a9:
	fL = m.G1
	c9 = 0
	if base.B2i32(fL == c9)|base.B2i32(c7 == c9) != 0 {
		goto ba
	}
bb:
	fN = m.G1
	if fN == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fX = m.G1
	if fX == 1 {
		K = D
		L = aQ
		N = i
		O = B
		P = h
		Q = C
		R = k
		S = f
		T = v
		U = w
		V = x
		W = y
		X = z
		Y = A
		Z = 3
		goto b
	}
	bE = da
	goto af
a4:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 12
	fz = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(bz)))
	fB = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	bA = fA
	ap = fB
	bB = fC
	goto a5
bd:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = 0
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bA
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = bB
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 12
	da = 0
	goto i
a6:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	c7 = fJ
	goto a7
a8:
	if 174 < uint32(ap) {
		goto be
	}
	c8 = ap
bf:
	bC = c8
	goto a9
be:
	c8 = int32(uint32(ap) >> 4)
	goto bf
ba:
	m.StepsLeft = b - 1
	Fn10071(m, bA, bC, bB)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		goto bd
	}
	goto bb
bc:
	da = 1
	goto i
ah:
	dc = 0
	aR = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(aR+86))))
	if f0&32 != dc {
		f1 = *(*int32)(unsafe.Add(a, uint32(aR+104)))
		ad = f1
		bq = aR
		i = i + 1
		goto e
	}
	ad = dc
	bq = aR
	i = i + 1
	goto e
aj:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[54]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[55]))))
	f3 = base.B2i32(aT == 0)
	if aT == 0 {
		F = aS
		o = f3
		p = aT
		q = bG + 27767536
		r = aq
		s = f
		goto a
	}
	dg = aS + x
	dh = aT
	di = bG + 27767537
	goto ak
am:
	J = bH
	aV = base.B2i32(aU&255 != 83)
	goto an
ao:
	if aV != 0 {
		aX = aU
		aY = aV
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(ar)))
	f6 = base.B2i32(af == 0)
	if af == 0 {
		aX = af
		aY = f6
		goto c
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(af+4)))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7+84))))
	bI = f8&31 - 1
	switch bI {
	case 0, 2:
		aX = af
		aY = bI
		goto c
	default:
	}
	aW = af
	bJ = bI
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn7214(m, aW, y, j)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		K = J
		L = ar
		N = aW
		O = bJ
		P = h
		Q = aq
		R = k
		S = f
		T = v
		U = w
		V = x
		W = y
		X = z
		Y = A
		Z = 4
		goto b
	}
	goto ar
as:
	dk = ar + 4
	dl = J + 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bK != 0 {
		dj = J
		ar = dk
		aU = bK
		bH = dl
		goto al
	}
	bL = dk
	bM = bK
	bN = dl
	goto at
av:
	dr = 1
	ds = dr
	dt = dr
	goto aw
ax:
	if uint32(E) <= uint32(aa) {
		F = aZ
		o = E
		p = a0
		q = as
		r = n
		s = f
		goto a
	}
	du = base.B2i32(E == 1)
	if du == 0 {
		goto bg
	}
	dz = t
	dA = du
	dB = f
bh:
	gj = *(*int32)(unsafe.Add(a, uint32(dz+4)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj+104)))
	dC = gk
	bP = dA
	bQ = dB
bi:
	dD = 4
	dE = *(*int32)(unsafe.Add(a, uint32(dC+dD)))
	gl = *(*int32)(unsafe.Add(a, uint32(dE+24)))
	dF = 8
	gm = *(*int32)(unsafe.Add(a, uint32(dE+dF)))
	bR = *(*int32)(unsafe.Add(a, uint32(as+dD)))
	at = *(*int32)(unsafe.Add(a, uint32(gl+(gm-bR)<<2+dF)))
	bS = 0
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if bT <= bS {
		bX = bS
		goto j
	}
	if 174 < uint32(at) {
		goto bj
	}
	a3 = at
bk:
	dG = *(*int32)(unsafe.Add(a, uint32(j+12)))
	dH = 2
	dI = dG + bT<<(uint(dH)%32)
	dJ = 1
	dK = bT - dJ
	bU = a3 & dK
	dL = *(*int32)(unsafe.Add(a, uint32(dI+bU<<(uint(dH)%32))))
	if a3 != int32(uint32(dL)>>(uint(dJ)%32)) {
		goto bl
	}
	dQ = bU
bm:
	gn = *(*int32)(unsafe.Add(a, uint32(dG+dQ<<2)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = gn
	bX = 1
j:
	dR = 0
	dS = base.B2i32(bX == dR)
	if dS == dR {
		goto bn
	}
	dV = dS
bo:
	a5 = at
	bY = dV
	bZ = bP
	b0 = bR
	b1 = bQ
	goto ay
bg:
	bO = E & 1
	dv = t
	dw = E & -2
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = 4
	gf = *(*int32)(unsafe.Add(a, uint32(dv+dx)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf+104)))
	a1 = *(*int32)(unsafe.Add(a, uint32(gg+dx)))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(a1+86))))
	if gh&32 != 0 {
		goto bq
	}
	a2 = 0
br:
	dy = dw - 2
	if dy != 0 {
		dv = a2
		dw = dy
		goto bp
	}
	if bO == 0 {
		dC = a2
		bP = a1
		bQ = bO
		goto bi
	}
	dz = a2
	dA = a1
	dB = bO
	goto bh
bq:
	gi = *(*int32)(unsafe.Add(a, uint32(a1+104)))
	a2 = gi
	goto br
bj:
	a3 = int32(uint32(at) >> 4)
	goto bk
bl:
	dM = bU
	bV = 1
	dN = dL
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dN&1 == 0 {
		bX = bS
		goto j
	}
	dO = 1
	bW = (dM + bV) & dK
	dP = *(*int32)(unsafe.Add(a, uint32(dI+bW<<2)))
	if a3 != int32(uint32(dP)>>(uint(dO)%32)) {
		dM = bW
		bV = bV + dO
		dN = dP
		goto bs
	}
	dQ = bW
	goto bm
bn:
	dT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a4 = 0
	dU = base.B2i32(n&base.B2i32(dT == a4) == a4)
	if n&base.B2i32(dT == a4) == a4 {
		F = at
		o = dU
		p = bP
		q = bR
		r = n
		s = bQ
		goto a
	}
	dV = dU
	goto bo
az:
	gq = m.G1
	if gq == 2 {
		goto bt
	}
	b3 = j
	au = a5
	b4 = n
bu:
	gy = m.G1
	if gy == 2 {
		goto bv
	}
	dW = 0
bw:
	gF = m.G1
	if gF == 0 {
		goto bx
	}
	b5 = au
by:
	gG = m.G1
	dY = 0
	if base.B2i32(gG == dY)|base.B2i32(dW == dY) != 0 {
		goto bz
	}
bA:
	gI = m.G1
	if gI == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gS = m.G1
	if gS == 1 {
		K = a5
		L = bY
		N = bZ
		O = b0
		P = h
		Q = n
		R = k
		S = b1
		T = v
		U = w
		V = x
		W = y
		X = z
		Y = A
		Z = 5
		goto b
	}
	goto aA
bt:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 12
	gu = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(b2)))
	gw = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	b3 = gv
	au = gw
	b4 = gx
	goto bu
bB:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = 0
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b3
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = b4
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 12
	goto k
bv:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	dW = gE
	goto bw
bx:
	if 174 < uint32(au) {
		goto bC
	}
	dX = au
bD:
	b5 = dX
	goto by
bC:
	dX = int32(uint32(au) >> 4)
	goto bD
bz:
	m.StepsLeft = b - 1
	Fn10071(m, b3, b5, b4)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		goto bB
	}
	goto bA
aB:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[56]))))
	cA = dZ
	bn = o
	aK = p
	bo = q
	bp = h
	al = r
	k = k + dZ
	f = s
	goto E
aD:
	m.G0 = g + 16
	m.StepsLeft = b
	return
aF:
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	goto aG
aH:
	gX = m.G1
	if gX == 2 {
		goto bE
	}
	b8 = 25224675
	a6 = g
bF:
	g4 = m.G1
	if g4 == 2 {
		goto bG
	}
	ee = 0
bH:
	hb = m.G1
	if hb == 0 {
		goto bI
	}
bJ:
	hd = m.G1
	eg = 0
	if base.B2i32(hd == eg)|base.B2i32(ee == eg) != 0 {
		goto bK
	}
bL:
	hf = m.G1
	if hf == 0 {
		goto bM
	}
bN:
	hp = m.G1
	if hp == 1 {
		K = d7
		L = d8
		N = d9
		O = ea
		P = b7
		Q = eb
		R = k
		S = ec
		T = v
		U = w
		V = x
		W = y
		X = z
		Y = A
		Z = 6
		goto b
	}
	goto aI
bE:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 8
	g1 = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(ed)))
	g3 = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	b8 = g2
	a6 = g3
	goto bF
bO:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = 0
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = b8
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = a6
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 8
	goto bN
bG:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	ee = ha
	goto bH
bI:
	hc = m.G0
	ef = hc - 16
	m.G0 = ef
	*(*int32)(unsafe.Add(a, uint32(ef)+12)) = a6
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn5127(m, b8, a6)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		goto bO
	}
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a3, ff, fg, fh, fi, fj, ae, fk, fl, fm, fn, fo, fp, ay, af, k int32
	var df, dg, E, fq, fr, fs, ft, fu, fv, fw, d, fx, fy, dh, a4, n int32
	var fz, fA, a5, t, fB, fC, O, a6, fD, di, dj, dk, a7, fE, dl, fF int32
	var fG, cs, fH, P, az, fI, fJ, dm, fK, Q, fL, fM, fN, a8, fO, ct int32
	var fP, fQ, fR, fS, fT, a9, fU, fV, fW, fX, ag, R, dn, do, fY, fZ int32
	var f0, f1, f2, f3, f4, aA, f5, f6, dp, x, ba, f7, dq, f8, dr, f9 int32
	var ga, cu, gb, F, gc, aB, gd, ge, gf, gg, ds, gh, cv, gi, aC, gj int32
	var bb, bc, gk, dt, gl, gm, gn, gp, bd, gq, du, gr, gs, dv, cw, gt int32
	var be, bf, bg, bh, gu, gv, gw, gx, gy, gz, bi, gA, gB, gC, dw, gD int32
	var bj, gE, gF, gG, cx, gH, dx, dy, gI, bk, aD, c, gJ, gK, gL, cy int32
	var gM, bl, gN, dz, gO, aE, aF, v, gP, dA, gQ, gR, gS, cz, gT, gU int32
	var gV, bm, aG, gW, dB, gX, cA, gY, gZ, g0, g1, g2, bn, g3, g4, g5 int32
	var g6, ah, S, dC, dD, g7, g8, g9, ha, hb, hc, hd, aH, he, hf, dE int32
	var y, bo, hg, dF, hh, dG, hi, hj, cB, hk, G, hl, aI, hm, hn, ho int32
	var hp, dH, hq, cC, hr, aJ, hs, bp, bq, ht, dI, hu, hv, hw, hx, br int32
	var hy, dJ, hz, hA, dK, cD, hB, bs, bt, bu, bv, hC, hD, hE, hF, hG int32
	var hH, bw, hI, hJ, hK, dL, hL, cE, hM, bx, hN, T, hO, hP, hQ, by int32
	var hR, cF, hS, hT, hU, hV, hW, bz, hX, hY, hZ, h0, ai, U, dM, dN int32
	var h1, h2, h3, h4, h5, h6, h7, aK, h8, h9, dO, z, bA, ia, dP, ib int32
	var dQ, ic, id, cG, ie, H, ig, aL, ih, ii, ij, ik, dR, il, cH, im int32
	var aM, in, bB, bC, io, dS, ip, iq, ir, is, bD, it, dT, iu, iv, dU int32
	var cI, iw, bE, bF, bG, bH, ix, iy, iz, iA, iB, iC, bI, iD, iE, iF int32
	var dV, iG, bJ, iH, iI, iJ, w, iK, dW, cJ, cK, dX, iL, cL, dY, dZ int32
	var iM, d0, d1, d2, cM, cN, d3, iN, d4, aN, aj, d5, iO, bK, cO, iP int32
	var iQ, iR, V, W, l, iS, iT, d6, iU, iV, ak, iW, iX, d7, d8, iY int32
	var iZ, i0, al, i1, d9, am, bL, i2, ea, i3, bM, bN, i4, cP, i5, i6 int32
	var i7, i8, i9, bO, ja, jb, jc, jd, an, X, eb, ec, je, jf, jg, jh int32
	var ji, jj, jk, aO, jl, jm, ed, A, bP, jn, ee, jo, ef, jp, jq, cQ int32
	var jr, I, js, aP, jt, ju, jv, jw, eg, jx, cR, jy, aQ, jz, bQ, bR int32
	var jA, eh, jB, jC, jD, jE, bS, jF, ei, jG, jH, ej, cS, jI, bT, bU int32
	var bV, bW, jJ, jK, jL, jM, jN, jO, bX, jP, jQ, jR, ek, jS, aR, jT int32
	var jU, bY, jV, el, jW, cT, jX, jY, jZ, j0, j1, bZ, j2, j3, j4, j5 int32
	var ao, Y, em, en, j6, j7, j8, j9, ka, kb, kc, aS, kd, ke, eo, B int32
	var b0, kf, ep, kg, eq, kh, ki, cU, kj, J, kk, aT, kl, km, kn, ko int32
	var er, kp, cV, kq, aU, kr, b1, b2, ks, es, kt, ku, kv, kw, b3, kx int32
	var et, ky, kz, eu, cW, kA, b4, b5, b6, b7, kB, kC, kD, kE, kF, kG int32
	var b8, kH, kI, kJ, ev, kK, ew, Z, kL, kM, aa, b9, kN, ex, ey, ez int32
	var ca, kO, kP, kQ, cX, kR, ab, N, kS, kT, kU, ac, kV, kW, kX, cb int32
	var kY, cY, kZ, k0, k1, k2, k3, cc, k4, k5, k6, k7, ap, ad, eA, eB int32
	var k8, k9, la, lb, lc, ld, le, aV, lf, lg, eC, C, cd, lh, eD, li int32
	var eE, lj, lk, cZ, ll, K, lm, aW, ln, lo, lp, lq, eF, lr, c0, ls int32
	var aX, lt, ce, cf, lu, eG, lv, lw, lx, ly, cg, lz, eH, lA, lB, eI int32
	var c1, lC, ch, ci, cj, ck, lD, lE, lF, lG, lH, lI, cl, lJ, lK, lL int32
	var eJ, lM, cm, lN, lO, lP, c2, lQ, aY, aq, ar, lR, eK, lS, c3, aZ int32
	var a0, lT, lU, cn, lV, lW, lX, c4, lY, eL, eM, eN, lZ, l3, eO, eP int32
	var c5, as, u, l4, a1, l5, D, l6, l7, l8, at, l9, eQ, ma, a2, eR int32
	var mb, mc, md, me, mf, mg, mh, mi, co, mj, mk, ml, mm, mn, mo, mp int32
	var mq, eS, mr, ms, eT, mt, mu, mv, mw, mx, my, eU, mz, mA, mB, mC int32
	var mD, eV, mE, au, mF, eW, eX, mG, eY, eZ, c6, cp, mH, e0, av, e1 int32
	var e2, e3, e4, aw, L, mI, cq, mJ, c7, mK, mL, mM, e5, o, p, q int32
	var r, s, mN, c8, e6, e7, e8, e9, mO, fa, mP, mQ, mR, mS, mT, c9 int32
	var mU, mV, mW, cr, da, db, mX, mY, mZ, m0, m1, m2, m3, dc, m4, fb int32
	var m5, m6, dd, m7, fc, m8, m9, fd, fe, na, nb, nc, nd, ne, nf, de int32
	var ng, nh, ni, nj, nk, e, f, g, h, i, j, nl, nm, nn, no, np int32
	var nq, ax, nr, ns, nt int32
	a3 = 0
	ff = m.G1
	if ff == 2 {
		goto L
	}
	ay = l0
	af = l1
	k = l2
	df = a3
	dg = a3
	E = a3
M:
	fq = m.G1
	if fq == 2 {
		goto N
	}
	d = a3
O:
	fx = m.G1
	if fx == 0 {
		goto P
	}
	a4 = df
	n = dg
Q:
	fz = m.G1
	if fz == 0 {
		goto R
	}
	a5 = ay
	t = a4
S:
	fB = m.G1
	if fB == 0 {
		goto T
	}
	O = a5
	a6 = af
U:
	fD = m.G1
	if fD == 0 {
		goto V
	}
	a7 = a6
W:
	fE = m.G1
	dl = 0
	if base.B2i32(fE == dl)|base.B2i32(d == dl) != 0 {
		goto X
	}
	cs = O
Y:
	fH = m.G1
	if fH == 0 {
		o = cs
		p = a7
		q = k
		r = t
		s = E
		goto b
	}
	P = cs
	az = a7
j:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(d == 1) != 0 {
		goto Z
	}
	Q = az
aa:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(d == 2) != 0 {
		goto ab
	}
	a8 = P
ac:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(d == 3) != 0 {
		goto ad
	}
	bj = a8
ae:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(d == 4) != 0 {
		goto af
	}
	cx = bj
ag:
	gH = m.G1
	if gH == 0 {
		o = cx
		p = Q
		q = k
		r = t
		s = E
		goto b
	}
	dx = cx
	dy = Q
ah:
	gI = m.G1
	if gI == 0 {
		goto ai
	}
	bk = dx
	aD = dy
	c = E
aj:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(d == 5) != 0 {
		goto ak
	}
	cy = bk
al:
	gM = m.G1
	if gM != 0 {
		goto am
	}
	bl = base.B2i32(cy == 0)
an:
	gN = m.G1
	if gN == 0 {
		goto ao
	}
	aE = bl
	aF = aD
	v = t
ap:
	gP = m.G1
	if v != 0 {
		goto aq
	}
	dA = 1
ar:
	if dA != 0 {
		goto as
	}
	V = aE
	W = aF
	l = k
at:
	iS = m.G1
	if iS == 0 {
		goto au
	}
av:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 12) != 0 {
		goto aw
	}
	ak = v
ax:
	iW = m.G1
	iX = m.G1
	if iX != 0 {
		goto ay
	}
	d7 = base.B2i32(ak == 2)
az:
	if d7 != 0 {
		goto aA
	}
	d8 = 1
aB:
	if d8 == 0 {
		c3 = V
		aZ = W
		a0 = ak
		goto s
	}
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(d == 13) != 0 {
		goto aC
	}
	al = V
aD:
	i1 = m.G1
	if i1 == 0 {
		goto aE
	}
	am = W
	bL = ak
aF:
	i2 = m.G1
	if i2 == 0 {
		goto aG
	}
	bM = al
	bN = bL
aH:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(d == 14) != 0 {
		goto aI
	}
	aR = bM
aJ:
	jT = m.G1
	if jT == 0 {
		goto aK
	}
	bY = am
aL:
	jV = m.G1
	if bY != 0 {
		goto aM
	}
	el = 1
aN:
	if el != 0 {
		goto aO
	}
	Z = aR
aP:
	kL = m.G1
	if kL == 0 {
		goto aQ
	}
	aa = bY
	b9 = bN
aR:
	kN = m.G1
	if kN == 0 {
		goto aS
	}
	ca = b9
aT:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(d == 16) != 0 {
		goto aU
	}
	cX = Z
aV:
	kR = m.G1
	if kR == 0 {
		o = cX
		p = aa
		q = l
		r = ca
		s = c
		goto b
	}
	ab = cX
	N = ca
k:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(d == 17) != 0 {
		goto aW
	}
	ac = aa
aX:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(d == 18) != 0 {
		goto aY
	}
	cb = ab
aZ:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(d == 19) != 0 {
		goto a0
	}
	cm = cb
a1:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(d == 20) != 0 {
		goto a2
	}
	c2 = cm
a3:
	lQ = m.G1
	if lQ == 0 {
		o = c2
		p = ac
		q = l
		r = N
		s = c
		goto b
	}
	aY = c2
	aq = ac
	ar = N
t:
	lR = m.G1
	if lR == 0 {
		goto a4
	}
	c3 = aY
	aZ = aq
	a0 = ar
s:
	lT = m.G1
	if lT == 0 {
		goto a5
	}
	cn = c3
a6:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(d == 21) != 0 {
		goto a7
	}
	c4 = cn
a8:
	lY = m.G1
	if lY == 0 {
		o = c4
		p = aZ
		q = l
		r = a0
		s = c
		goto b
	}
	eL = c4
	eM = aZ
	eN = a0
a9:
	lZ = m.G1
	if lZ == 0 {
		goto ba
	}
	eO = eN
bb:
	eP = eL
	c5 = eM
	as = l
	u = eO
bc:
	l4 = m.G1
	if l4 != 0 {
		goto bd
	}
	a1 = base.B2i32(as&1 == 0)
be:
	l5 = m.G1
	if l5 == 0 {
		goto bf
	}
	D = c5
bg:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(d == 22) != 0 {
		goto bh
	}
	at = as
bi:
	l9 = m.G1
	eQ = 1
	ma = m.G1
	if ma != 0 {
		goto bj
	}
	a2 = at & eQ
bk:
	if a2 != 0 {
		goto bl
	}
	eR = eQ
bm:
	if eR == 0 {
		c6 = a2
		cp = at
		goto u
	}
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(d == 23) != 0 {
		goto bn
	}
	au = at
bo:
	mF = m.G1
	if mF == 0 {
		goto bp
	}
	c6 = a2
	cp = au
u:
	mH = m.G1
	if mH == 0 {
		goto bq
	}
	e4 = c6
	aw = D
	L = cp
br:
	mI = m.G1
	if mI == 0 {
		goto bs
	}
	c7 = e4
bt:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(d == 24) != 0 {
		goto bu
	}
	e5 = c7
bv:
	o = e5
	p = aw
	q = L
	r = u
	s = c
b:
	mN = m.G1
	if mN == 0 {
		goto bw
	}
	c8 = o
	e6 = p
	e7 = q
	e8 = r
	e9 = s
bx:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(d == 25) != 0 {
		goto by
	}
bz:
	nk = m.G1
	if nk == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 24
	fj = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(ae)))
	fl = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	fo = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	fp = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ay = fk
	af = fp
	k = fl
	df = fm
	dg = fn
	E = fo
	goto M
a:
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = j
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 4
	nq = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = e
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = i
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt + 24
	m.StepsLeft = b
	return 0
N:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	d = fw
	goto O
P:
	fy = m.G0
	dh = fy - 16
	m.G0 = dh
	a4 = base.B2i32(uint32(ay-3) <= 4294967293)
	n = dh
	goto Q
R:
	if a4 != 0 {
		c8 = ay
		e6 = af
		e7 = k
		e8 = a4
		e9 = E
		goto bx
	}
	fA = *(*int32)(unsafe.Add(a, uint32(af)))
	a5 = base.B2i32(ay != 2)
	t = fA
	goto S
T:
	if a5 != 0 {
		dx = a5
		dy = af
		goto ah
	}
	fC = *(*int32)(unsafe.Add(a, uint32(af+4)))
	O = fC
	a6 = base.B2i32(k == 0)
	goto U
V:
	if a6 != 0 {
		P = O
		az = a6
		goto j
	}
	di = k & 3
	if di != 0 {
		P = O
		az = di
		goto j
	}
	dj = *(*int32)(unsafe.Add(a, uint32(k)))
	dk = base.B2i32(dj&31 != 10)
	if dj&31 != 10 {
		P = O
		az = dk
		goto j
	}
	a7 = dk
	goto W
X:
	m.StepsLeft = b - 1
	fF = Fn4340(m, k, t, O)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		e = O
		f = a7
		g = k
		h = t
		i = E
		j = 0
		goto a
	}
	cs = fF
	goto Y
Z:
	m.StepsLeft = b - 1
	fJ = Fn7548(m, k, t)
	a = m.M
	b = m.StepsLeft
	dm = 1
	fK = m.G1
	if fK == dm {
		e = P
		f = az
		g = k
		h = t
		i = E
		j = dm
		goto a
	}
	Q = fJ
	goto aa
ab:
	m.StepsLeft = b - 1
	fM = Fn7547(m, 3, P)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		e = P
		f = Q
		g = k
		h = t
		i = E
		j = 2
		goto a
	}
	a8 = fM
	goto ac
ad:
	ct = 0
	fP = m.G1
	if fP == 2 {
		goto bB
	}
	ag = a8
	R = 3
	dn = ct
	do = ct
bC:
	fY = m.G1
	if fY == 2 {
		goto bD
	}
	aA = ct
bE:
	f5 = m.G1
	if f5 == 0 {
		goto bF
	}
	x = dn
	ba = do
bG:
	f7 = m.G1
	if ba != 0 {
		goto bH
	}
	dq = 1
bI:
	if dq != 0 {
		goto bJ
	}
	F = ag
bK:
	gc = m.G1
	if gc != 0 {
		goto bL
	}
	aB = base.B2i32(F == 0)
bM:
	gd = m.G1
	if gd == 0 {
		goto bN
	}
bO:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(aA == 1) != 0 {
		goto bP
	}
	cv = F
bQ:
	gi = m.G1
	if gi == 0 {
		cw = cv
		goto v
	}
	aC = cv
l:
	gj = m.G1
	if gj == 0 {
		goto bR
	}
	bb = aC
	bc = R
bS:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(aA == 2) != 0 {
		goto bT
	}
bU:
	gm = m.G1
	if gm == 0 {
		goto bV
	}
	bd = bb
bW:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(aA == 3) != 0 {
		goto bX
	}
	dv = bd
bY:
	cw = dv
v:
	gt = m.G1
	if gt == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gD = m.G1
	if gD == 1 {
		e = a8
		f = Q
		g = k
		h = t
		i = E
		j = 3
		goto a
	}
	bj = dw
	goto ae
bB:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 16
	fT = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(a9)))
	fV = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	ag = fU
	R = fX
	dn = fV
	do = fW
	goto bC
d:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = bh
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = be
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = bg
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 16
	dw = 0
	goto w
bD:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	aA = f4
	goto bE
bF:
	f6 = m.G0
	dp = f6 - 16
	m.G0 = dp
	x = dp
	ba = base.B2i32(ag&1 == 0)
	goto bG
bH:
	dq = f7
	goto bI
bJ:
	f8 = m.G1
	dr = 0
	if base.B2i32(f8 == dr)|base.B2i32(aA == dr) != 0 {
		goto b0
	}
	cu = ag
b1:
	gb = m.G1
	if gb == 0 {
		cw = cu
		goto v
	}
	F = cu
	goto bK
b0:
	m.StepsLeft = b - 1
	f9 = Fn7503(m, ag, R)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		be = ag
		bf = R
		bg = ba
		bh = 0
		goto d
	}
	cu = f9
	goto b1
bL:
	aB = ba
	goto bM
bN:
	if aB != 0 {
		aC = F
		goto l
	}
	if F&2 != 0 {
		aC = F
		goto l
	}
	ge = *(*int32)(unsafe.Add(a, uint32(F)))
	if ge&31 != 10 {
		aC = F
		goto l
	}
	goto bO
bP:
	m.StepsLeft = b - 1
	gg = Fn4315(m, F, R)
	a = m.M
	b = m.StepsLeft
	ds = 1
	gh = m.G1
	if gh == ds {
		be = F
		bf = R
		bg = aB
		bh = ds
		goto d
	}
	cv = gg
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = R
	bb = x + 12
	bc = x + 8
	goto bS
bT:
	dt = 1
	m.StepsLeft = b - 1
	Fn7463(m, bb, bc, dt)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == dt {
		be = bb
		bf = bc
		bg = aB
		bh = 2
		goto d
	}
	goto bU
bV:
	gn = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bd = gp
	goto bW
bX:
	du = 1
	m.StepsLeft = b - 1
	gr = Fn10915(m, bd, 45, du, x)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == du {
		be = bd
		bf = bc
		bg = aB
		bh = 3
		goto d
	}
	dv = gr
	goto bY
bZ:
	m.G0 = x + 16
	dw = cw
	goto w
af:
	m.StepsLeft = b - 1
	gF = Fn7545(m, Q, bj)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		e = bj
		f = Q
		g = k
		h = t
		i = E
		j = 4
		goto a
	}
	cx = gF
	goto ag
ai:
	bk = n + 12
	aD = n + 8
	c = n + 4
	goto aj
ak:
	m.StepsLeft = b - 1
	gK = Fn8635(m, t, bk, aD, c)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		e = bk
		f = aD
		g = k
		h = t
		i = c
		j = 5
		goto a
	}
	cy = gK
	goto al
am:
	bl = cy
	goto an
ao:
	if bl != 0 {
		eP = bl
		c5 = aD
		as = k
		u = t
		goto bc
	}
	dz = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aE = gO
	aF = dz
	v = base.B2i32(dz != 2)
	goto ap
aq:
	dA = gP
	goto ar
as:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(d == 6) != 0 {
		goto b2
	}
	cz = aE
b3:
	gT = m.G1
	if gT == 0 {
		goto b4
	}
	bm = cz
	aG = aF
b5:
	gW = m.G1
	if bm != 0 {
		goto b6
	}
	dB = 1
b7:
	if dB != 0 {
		goto b8
	}
	bx = aG
b9:
	hN = m.G1
	if hN != 0 {
		goto ca
	}
	T = 1
cb:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(d == 8) != 0 {
		goto cc
	}
	by = bx
cd:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(d == 9) != 0 {
		goto ce
	}
	bJ = by
cf:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(d == 10) != 0 {
		goto cg
	}
	w = k
ch:
	iK = m.G1
	if iK == 0 {
		goto ci
	}
	bK = T
	cO = bJ
cj:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(d == 11) != 0 {
		goto ck
	}
cl:
	iR = m.G1
	if iR == 0 {
		goto cm
	}
	V = bK
	W = cO
	l = w
	goto at
b2:
	m.StepsLeft = b - 1
	gR = Fn7574(m, aE)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		e = aE
		f = aF
		g = k
		h = v
		i = c
		j = 6
		goto a
	}
	cz = gR
	goto b3
b4:
	if cz&5 == 0 {
		gU = *(*int32)(unsafe.Add(a, uint32(n)+8))
		gV = *(*int32)(unsafe.Add(a, uint32(n)+4))
		bm = gV
		aG = gU
		goto b5
	}
	o = 1
	p = aF
	q = k
	r = v
	s = c
	goto b
b6:
	dB = gW
	goto b7
b8:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(d == 7) != 0 {
		goto cn
	}
	cE = aG
co:
	hM = m.G1
	if hM == 0 {
		goto cp
	}
cq:
	bx = cE
	goto b9
cn:
	cA = 0
	gY = m.G1
	if gY == 2 {
		goto cr
	}
	ah = aG
	S = 3
	dC = cA
	dD = cA
cs:
	g7 = m.G1
	if g7 == 2 {
		goto ct
	}
	aH = cA
cu:
	he = m.G1
	if he == 0 {
		goto cv
	}
	y = dC
	bo = dD
cw:
	hg = m.G1
	if bo != 0 {
		goto cx
	}
	dF = 1
cy:
	if dF != 0 {
		goto cz
	}
	G = ah
cA:
	hl = m.G1
	if hl != 0 {
		goto cB
	}
	aI = base.B2i32(G == 0)
cC:
	hm = m.G1
	if hm == 0 {
		goto cD
	}
cE:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(aH == 1) != 0 {
		goto cF
	}
	cC = G
cG:
	hr = m.G1
	if hr == 0 {
		cD = cC
		goto x
	}
	aJ = cC
m:
	hs = m.G1
	if hs == 0 {
		goto cH
	}
	bp = aJ
	bq = S
cI:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(aH == 2) != 0 {
		goto cJ
	}
cK:
	hv = m.G1
	if hv == 0 {
		goto cL
	}
	br = bp
cM:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(aH == 3) != 0 {
		goto cN
	}
	dK = br
cO:
	cD = dK
x:
	hB = m.G1
	if hB == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	hL = m.G1
	if hL == 1 {
		e = bm
		f = aG
		g = k
		h = v
		i = c
		j = 7
		goto a
	}
	cE = dL
	goto co
cr:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 16
	g2 = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	g4 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ah = g3
	S = g6
	dC = g4
	dD = g5
	goto cs
e:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = bv
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bs
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = bu
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 16
	dL = 0
	goto y
ct:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	aH = hd
	goto cu
cv:
	hf = m.G0
	dE = hf - 16
	m.G0 = dE
	y = dE
	bo = base.B2i32(ah&1 == 0)
	goto cw
cx:
	dF = hg
	goto cy
cz:
	hh = m.G1
	dG = 0
	if base.B2i32(hh == dG)|base.B2i32(aH == dG) != 0 {
		goto cQ
	}
	cB = ah
cR:
	hk = m.G1
	if hk == 0 {
		cD = cB
		goto x
	}
	G = cB
	goto cA
cQ:
	m.StepsLeft = b - 1
	hi = Fn7502(m, ah, S)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		bs = ah
		bt = S
		bu = bo
		bv = 0
		goto e
	}
	cB = hi
	goto cR
cB:
	aI = bo
	goto cC
cD:
	if aI != 0 {
		aJ = G
		goto m
	}
	if G&2 != 0 {
		aJ = G
		goto m
	}
	hn = *(*int32)(unsafe.Add(a, uint32(G)))
	if hn&31 != 10 {
		aJ = G
		goto m
	}
	goto cE
cF:
	m.StepsLeft = b - 1
	hp = Fn4310(m, G, S)
	a = m.M
	b = m.StepsLeft
	dH = 1
	hq = m.G1
	if hq == dH {
		bs = G
		bt = S
		bu = aI
		bv = dH
		goto e
	}
	cC = hp
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = S
	bp = y + 12
	bq = y + 8
	goto cI
cJ:
	dI = 1
	m.StepsLeft = b - 1
	Fn7463(m, bp, bq, dI)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == dI {
		bs = bp
		bt = bq
		bu = aI
		bv = 2
		goto e
	}
	goto cK
cL:
	hw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(y)+12))
	br = hx
	goto cM
cN:
	dJ = 1
	m.StepsLeft = b - 1
	hz = Fn10915(m, br, 43, dJ, y)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == dJ {
		bs = br
		bt = bq
		bu = aI
		bv = 3
		goto e
	}
	dK = hz
	goto cO
cP:
	m.G0 = y + 16
	dL = cD
	goto y
cp:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cE
	goto cq
ca:
	T = bm
	goto cb
cc:
	m.StepsLeft = b - 1
	hP = Fn7547(m, 3, bx)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		e = T
		f = bx
		g = k
		h = v
		i = c
		j = 8
		goto a
	}
	by = hP
	goto cd
ce:
	cF = 0
	hS = m.G1
	if hS == 2 {
		goto cS
	}
	ai = by
	U = 3
	dM = cF
	dN = cF
cT:
	h1 = m.G1
	if h1 == 2 {
		goto cU
	}
	aK = cF
cV:
	h8 = m.G1
	if h8 == 0 {
		goto cW
	}
	z = dM
	bA = dN
cX:
	ia = m.G1
	if bA != 0 {
		goto cY
	}
	dP = 1
cZ:
	if dP != 0 {
		goto c0
	}
	H = ai
c1:
	ig = m.G1
	if ig != 0 {
		goto c2
	}
	aL = base.B2i32(H == 0)
c3:
	ih = m.G1
	if ih == 0 {
		goto c4
	}
c5:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(aK == 1) != 0 {
		goto c6
	}
	cH = H
c7:
	im = m.G1
	if im == 0 {
		cI = cH
		goto z
	}
	aM = cH
n:
	in = m.G1
	if in == 0 {
		goto c8
	}
	bB = aM
	bC = U
c9:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(aK == 2) != 0 {
		goto da
	}
db:
	iq = m.G1
	if iq == 0 {
		goto dc
	}
	bD = bB
dd:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(aK == 3) != 0 {
		goto de
	}
	dU = bD
df:
	cI = dU
z:
	iw = m.G1
	if iw == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	iG = m.G1
	if iG == 1 {
		e = T
		f = by
		g = k
		h = v
		i = c
		j = 9
		goto a
	}
	bJ = dV
	goto cf
cS:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 16
	hW = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(bz)))
	hY = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	ai = hX
	U = h0
	dM = hY
	dN = hZ
	goto cT
f:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = bH
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bE
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = bG
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 16
	dV = 0
	goto A
cU:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	aK = h7
	goto cV
cW:
	h9 = m.G0
	dO = h9 - 16
	m.G0 = dO
	z = dO
	bA = base.B2i32(ai&1 == 0)
	goto cX
cY:
	dP = ia
	goto cZ
c0:
	ib = m.G1
	dQ = 0
	if base.B2i32(ib == dQ)|base.B2i32(aK == dQ) != 0 {
		goto dh
	}
	cG = ai
di:
	ie = m.G1
	if ie == 0 {
		cI = cG
		goto z
	}
	H = cG
	goto c1
dh:
	m.StepsLeft = b - 1
	ic = Fn7503(m, ai, U)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		bE = ai
		bF = U
		bG = bA
		bH = 0
		goto f
	}
	cG = ic
	goto di
c2:
	aL = bA
	goto c3
c4:
	if aL != 0 {
		aM = H
		goto n
	}
	if H&2 != 0 {
		aM = H
		goto n
	}
	ii = *(*int32)(unsafe.Add(a, uint32(H)))
	if ii&31 != 10 {
		aM = H
		goto n
	}
	goto c5
c6:
	m.StepsLeft = b - 1
	ik = Fn4315(m, H, U)
	a = m.M
	b = m.StepsLeft
	dR = 1
	il = m.G1
	if il == dR {
		bE = H
		bF = U
		bG = aL
		bH = dR
		goto f
	}
	cH = ik
	goto c7
c8:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = U
	bB = z + 12
	bC = z + 8
	goto c9
da:
	dS = 1
	m.StepsLeft = b - 1
	Fn7463(m, bB, bC, dS)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == dS {
		bE = bB
		bF = bC
		bG = aL
		bH = 2
		goto f
	}
	goto db
dc:
	ir = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = ir
	is = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bD = is
	goto dd
de:
	dT = 1
	m.StepsLeft = b - 1
	iu = Fn10915(m, bD, 45, dT, z)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == dT {
		bE = bD
		bF = bC
		bG = aL
		bH = 3
		goto f
	}
	dU = iu
	goto df
dg:
	m.G0 = z + 16
	dV = cI
	goto A
cg:
	m.StepsLeft = b - 1
	iI = Fn7545(m, k, bJ)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		e = T
		f = bJ
		g = k
		h = v
		i = c
		j = 10
		goto a
	}
	w = iI
	goto ch
ci:
	if w&1 != 0 {
		goto dj
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if cJ&16384 == 0 {
		goto dk
	}
	cL = 1
	dY = cJ & 16744448
	if dY == 0 {
		aN = cL
		goto c
	}
	dZ = w + 12
	iM = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if iM == 0 {
		goto dl
	}
	aj = 0
o:
	if aj != 0 {
		o = T
		p = aj
		q = w
		r = v
		s = c
		goto b
	}
	d5 = aj
dm:
	iO = *(*int32)(unsafe.Add(a, _consts[2]))
	bK = iO
	cO = d5
	goto cj
dj:
	dW = base.B2i32(w != 1)
	if w != 1 {
		d5 = dW
		goto dm
	}
	o = T
	p = dW
	q = w
	r = v
	s = c
	goto b
c:
	aj = aN
	goto o
B:
	aN = 1
	goto c
C:
	cN = cM<<2 + d2 - 4
	d3 = cM
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iN = *(*int32)(unsafe.Add(a, uint32(cN)))
	if iN != 0 {
		goto do
	}
	d4 = d3 - 1
	if d4 != 0 {
		cN = cN - 4
		d3 = d4
		goto dn
	}
	goto B
dl:
	if dY == 32768 {
		aN = cL
		goto c
	}
	d1 = int32(uint32(cJ)>>15) & 511
	if d1 == 0 {
		aN = cL
		goto c
	}
	d2 = dZ
	cM = d1
	goto C
dp:
	d0 = 1
	if cK != d0 {
		d2 = dX
		cM = cK
		goto C
	}
	aN = d0
	goto c
dk:
	cK = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cK == 0 {
		goto B
	}
	dX = *(*int32)(unsafe.Add(a, uint32(w+16)))
	iL = *(*int32)(unsafe.Add(a, uint32(dX)))
	if iL == 0 {
		goto dp
	}
	aj = 0
	goto o
do:
	aj = 0
	goto o
ck:
	m.StepsLeft = b - 1
	Fn5099(m, bK, 25166511, 0)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		e = bK
		f = cO
		g = w
		h = v
		i = c
		j = 11
		goto a
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	goto av
aw:
	d6 = 1
	m.StepsLeft = b - 1
	iU = Fn10915(m, W, 135, d6, n)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == d6 {
		e = V
		f = W
		g = l
		h = v
		i = c
		j = 12
		goto a
	}
	ak = iU
	goto ax
ay:
	d7 = c
	goto az
aA:
	d8 = iW
	goto aB
aC:
	m.StepsLeft = b - 1
	iZ = Fn4251(m, ak, W, V)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		e = V
		f = W
		g = l
		h = ak
		i = c
		j = 13
		goto a
	}
	al = iZ
	goto aD
aE:
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	am = d9
	bL = base.B2i32(d9 == 2)
	goto aF
aG:
	if bL != 0 {
		aY = al
		aq = am
		ar = bL
		goto t
	}
	ea = base.B2i32(0 <= al)
	if 0 <= al {
		aY = al
		aq = am
		ar = ea
		goto t
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bM = i3
	bN = ea
	goto aH
aI:
	cP = 0
	i5 = m.G1
	if i5 == 2 {
		goto dq
	}
	an = am
	X = bM
	eb = cP
	ec = cP
dr:
	je = m.G1
	if je == 2 {
		goto ds
	}
	aO = cP
dt:
	jl = m.G1
	if jl == 0 {
		goto du
	}
	A = eb
	bP = ec
dv:
	jn = m.G1
	if bP != 0 {
		goto dw
	}
	ee = 1
dx:
	if ee != 0 {
		goto dy
	}
	I = an
dz:
	js = m.G1
	if js != 0 {
		goto dA
	}
	aP = base.B2i32(I == 0)
dB:
	jt = m.G1
	if jt == 0 {
		goto dC
	}
dD:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(aO == 1) != 0 {
		goto dE
	}
	cR = I
dF:
	jy = m.G1
	if jy == 0 {
		cS = cR
		goto D
	}
	aQ = cR
p:
	jz = m.G1
	if jz == 0 {
		goto dG
	}
	bQ = aQ
	bR = X
dH:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(aO == 2) != 0 {
		goto dI
	}
dJ:
	jC = m.G1
	if jC == 0 {
		goto dK
	}
	bS = bQ
dL:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(aO == 3) != 0 {
		goto dM
	}
	ej = bS
dN:
	cS = ej
D:
	jI = m.G1
	if jI == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	jS = m.G1
	if jS == 1 {
		e = bM
		f = am
		g = l
		h = bN
		i = c
		j = 14
		goto a
	}
	aR = ek
	goto aJ
dq:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 16
	i9 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = *(*int32)(unsafe.Add(a, uint32(bO)))
	jb = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	jd = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	an = ja
	X = jd
	eb = jb
	ec = jc
	goto dr
g:
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = bW
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 4
	jO = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bT
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = bV
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 16
	ek = 0
	goto E
ds:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 4
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	aO = jk
	goto dt
du:
	jm = m.G0
	ed = jm - 16
	m.G0 = ed
	A = ed
	bP = base.B2i32(an&1 == 0)
	goto dv
dw:
	ee = jn
	goto dx
dy:
	jo = m.G1
	ef = 0
	if base.B2i32(jo == ef)|base.B2i32(aO == ef) != 0 {
		goto dP
	}
	cQ = an
dQ:
	jr = m.G1
	if jr == 0 {
		cS = cQ
		goto D
	}
	I = cQ
	goto dz
dP:
	m.StepsLeft = b - 1
	jp = Fn7503(m, an, X)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		bT = an
		bU = X
		bV = bP
		bW = 0
		goto g
	}
	cQ = jp
	goto dQ
dA:
	aP = bP
	goto dB
dC:
	if aP != 0 {
		aQ = I
		goto p
	}
	if I&2 != 0 {
		aQ = I
		goto p
	}
	ju = *(*int32)(unsafe.Add(a, uint32(I)))
	if ju&31 != 10 {
		aQ = I
		goto p
	}
	goto dD
dE:
	m.StepsLeft = b - 1
	jw = Fn4315(m, I, X)
	a = m.M
	b = m.StepsLeft
	eg = 1
	jx = m.G1
	if jx == eg {
		bT = I
		bU = X
		bV = aP
		bW = eg
		goto g
	}
	cR = jw
	goto dF
dG:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = X
	bQ = A + 12
	bR = A + 8
	goto dH
dI:
	eh = 1
	m.StepsLeft = b - 1
	Fn7463(m, bQ, bR, eh)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == eh {
		bT = bQ
		bU = bR
		bV = aP
		bW = 2
		goto g
	}
	goto dJ
dK:
	jD = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bS = jE
	goto dL
dM:
	ei = 1
	m.StepsLeft = b - 1
	jG = Fn10915(m, bS, 45, ei, A)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == ei {
		bT = bS
		bU = bR
		bV = aP
		bW = 3
		goto g
	}
	ej = jG
	goto dN
dO:
	m.G0 = A + 16
	ek = cS
	goto E
aK:
	jU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bY = jU
	goto aL
aM:
	el = jV
	goto aN
aO:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(d == 15) != 0 {
		goto dR
	}
	ew = aR
dS:
	Z = ew
	goto aP
dR:
	cT = 0
	jX = m.G1
	if jX == 2 {
		goto dT
	}
	ao = aR
	Y = 3
	em = cT
	en = cT
dU:
	j6 = m.G1
	if j6 == 2 {
		goto dV
	}
	aS = cT
dW:
	kd = m.G1
	if kd == 0 {
		goto dX
	}
	B = em
	b0 = en
dY:
	kf = m.G1
	if b0 != 0 {
		goto dZ
	}
	ep = 1
d0:
	if ep != 0 {
		goto d1
	}
	J = ao
d2:
	kk = m.G1
	if kk != 0 {
		goto d3
	}
	aT = base.B2i32(J == 0)
d4:
	kl = m.G1
	if kl == 0 {
		goto d5
	}
d6:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(aS == 1) != 0 {
		goto d7
	}
	cV = J
d8:
	kq = m.G1
	if kq == 0 {
		cW = cV
		goto F
	}
	aU = cV
q:
	kr = m.G1
	if kr == 0 {
		goto d9
	}
	b1 = aU
	b2 = Y
ea:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(aS == 2) != 0 {
		goto eb
	}
ec:
	ku = m.G1
	if ku == 0 {
		goto ed
	}
	b3 = b1
ee:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(aS == 3) != 0 {
		goto ef
	}
	eu = b3
eg:
	cW = eu
F:
	kA = m.G1
	if kA == 0 {
		goto eh
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	kK = m.G1
	if kK == 1 {
		e = aR
		f = bY
		g = l
		h = bN
		i = c
		j = 15
		goto a
	}
	ew = ev
	goto dS
dT:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 16
	j1 = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(j1)))
	j2 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	j3 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	j4 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	j5 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	ao = j2
	Y = j5
	em = j3
	en = j4
	goto dU
h:
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = b7
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 4
	kG = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b4
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = b6
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ + 16
	ev = 0
	goto G
dV:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 4
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	aS = kc
	goto dW
dX:
	ke = m.G0
	eo = ke - 16
	m.G0 = eo
	B = eo
	b0 = base.B2i32(ao&1 == 0)
	goto dY
dZ:
	ep = kf
	goto d0
d1:
	kg = m.G1
	eq = 0
	if base.B2i32(kg == eq)|base.B2i32(aS == eq) != 0 {
		goto ei
	}
	cU = ao
ej:
	kj = m.G1
	if kj == 0 {
		cW = cU
		goto F
	}
	J = cU
	goto d2
ei:
	m.StepsLeft = b - 1
	kh = Fn7502(m, ao, Y)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		b4 = ao
		b5 = Y
		b6 = b0
		b7 = 0
		goto h
	}
	cU = kh
	goto ej
d3:
	aT = b0
	goto d4
d5:
	if aT != 0 {
		aU = J
		goto q
	}
	if J&2 != 0 {
		aU = J
		goto q
	}
	km = *(*int32)(unsafe.Add(a, uint32(J)))
	if km&31 != 10 {
		aU = J
		goto q
	}
	goto d6
d7:
	m.StepsLeft = b - 1
	ko = Fn4310(m, J, Y)
	a = m.M
	b = m.StepsLeft
	er = 1
	kp = m.G1
	if kp == er {
		b4 = J
		b5 = Y
		b6 = aT
		b7 = er
		goto h
	}
	cV = ko
	goto d8
d9:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = Y
	b1 = B + 12
	b2 = B + 8
	goto ea
eb:
	es = 1
	m.StepsLeft = b - 1
	Fn7463(m, b1, b2, es)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == es {
		b4 = b1
		b5 = b2
		b6 = aT
		b7 = 2
		goto h
	}
	goto ec
ed:
	kv = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b3 = kw
	goto ee
ef:
	et = 1
	m.StepsLeft = b - 1
	ky = Fn10915(m, b3, 43, et, B)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == et {
		b4 = b3
		b5 = b2
		b6 = aT
		b7 = 3
		goto h
	}
	eu = ky
	goto eg
eh:
	m.G0 = B + 16
	ev = cW
	goto G
aQ:
	kM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aa = kM
	b9 = base.B2i32(l == 0)
	goto aR
aS:
	if b9 != 0 {
		ab = Z
		N = b9
		goto k
	}
	ex = l & 3
	if ex != 0 {
		ab = Z
		N = ex
		goto k
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l)))
	ez = base.B2i32(ey&31 != 10)
	if ey&31 != 10 {
		ab = Z
		N = ez
		goto k
	}
	ca = ez
	goto aT
aU:
	m.StepsLeft = b - 1
	kP = Fn4340(m, l, aa, Z)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		e = Z
		f = aa
		g = l
		h = ca
		i = c
		j = 16
		goto a
	}
	cX = kP
	goto aV
aW:
	m.StepsLeft = b - 1
	kT = Fn7548(m, l, aa)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		e = ab
		f = aa
		g = l
		h = N
		i = c
		j = 17
		goto a
	}
	ac = kT
	goto aX
aY:
	m.StepsLeft = b - 1
	kW = Fn7547(m, 3, ab)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		e = ab
		f = ac
		g = l
		h = N
		i = c
		j = 18
		goto a
	}
	cb = kW
	goto aZ
a0:
	cY = 0
	kZ = m.G1
	if kZ == 2 {
		goto ek
	}
	ap = cb
	ad = 3
	eA = cY
	eB = cY
el:
	k8 = m.G1
	if k8 == 2 {
		goto em
	}
	aV = cY
en:
	lf = m.G1
	if lf == 0 {
		goto eo
	}
	C = eA
	cd = eB
ep:
	lh = m.G1
	if cd != 0 {
		goto eq
	}
	eD = 1
er:
	if eD != 0 {
		goto es
	}
	K = ap
et:
	lm = m.G1
	if lm != 0 {
		goto eu
	}
	aW = base.B2i32(K == 0)
ev:
	ln = m.G1
	if ln == 0 {
		goto ew
	}
ex:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(aV == 1) != 0 {
		goto ey
	}
	c0 = K
ez:
	ls = m.G1
	if ls == 0 {
		c1 = c0
		goto H
	}
	aX = c0
r:
	lt = m.G1
	if lt == 0 {
		goto eA
	}
	ce = aX
	cf = ad
eB:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(aV == 2) != 0 {
		goto eC
	}
eD:
	lw = m.G1
	if lw == 0 {
		goto eE
	}
	cg = ce
eF:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(aV == 3) != 0 {
		goto eG
	}
	eI = cg
eH:
	c1 = eI
H:
	lC = m.G1
	if lC == 0 {
		goto eI
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	lM = m.G1
	if lM == 1 {
		e = cb
		f = ac
		g = l
		h = N
		i = c
		j = 19
		goto a
	}
	cm = eJ
	goto a1
ek:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 16
	k3 = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(k3)))
	k4 = *(*int32)(unsafe.Add(a, uint32(cc)))
	k5 = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	k6 = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	k7 = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	ap = k4
	ad = k7
	eA = k5
	eB = k6
	goto el
i:
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = ck
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 4
	lI = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ch
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(cl)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = cj
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 16
	eJ = 0
	goto I
em:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 4
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	aV = le
	goto en
eo:
	lg = m.G0
	eC = lg - 16
	m.G0 = eC
	C = eC
	cd = base.B2i32(ap&1 == 0)
	goto ep
eq:
	eD = lh
	goto er
es:
	li = m.G1
	eE = 0
	if base.B2i32(li == eE)|base.B2i32(aV == eE) != 0 {
		goto eJ
	}
	cZ = ap
eK:
	ll = m.G1
	if ll == 0 {
		c1 = cZ
		goto H
	}
	K = cZ
	goto et
eJ:
	m.StepsLeft = b - 1
	lj = Fn7503(m, ap, ad)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		ch = ap
		ci = ad
		cj = cd
		ck = 0
		goto i
	}
	cZ = lj
	goto eK
eu:
	aW = cd
	goto ev
ew:
	if aW != 0 {
		aX = K
		goto r
	}
	if K&2 != 0 {
		aX = K
		goto r
	}
	lo = *(*int32)(unsafe.Add(a, uint32(K)))
	if lo&31 != 10 {
		aX = K
		goto r
	}
	goto ex
ey:
	m.StepsLeft = b - 1
	lq = Fn4315(m, K, ad)
	a = m.M
	b = m.StepsLeft
	eF = 1
	lr = m.G1
	if lr == eF {
		ch = K
		ci = ad
		cj = aW
		ck = eF
		goto i
	}
	c0 = lq
	goto ez
eA:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ad
	ce = C + 12
	cf = C + 8
	goto eB
eC:
	eG = 1
	m.StepsLeft = b - 1
	Fn7463(m, ce, cf, eG)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == eG {
		ch = ce
		ci = cf
		cj = aW
		ck = 2
		goto i
	}
	goto eD
eE:
	lx = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cg = ly
	goto eF
eG:
	eH = 1
	m.StepsLeft = b - 1
	lA = Fn10915(m, cg, 45, eH, C)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == eH {
		ch = cg
		ci = cf
		cj = aW
		ck = 3
		goto i
	}
	eI = lA
	goto eH
eI:
	m.G0 = C + 16
	eJ = c1
	goto I
a2:
	m.StepsLeft = b - 1
	lO = Fn7545(m, ac, cm)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		e = cm
		f = ac
		g = l
		h = N
		i = c
		j = 20
		goto a
	}
	c2 = lO
	goto a3
a4:
	if aY != 0 {
		c3 = aY
		aZ = aq
		a0 = ar
		goto s
	}
	eK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lS = base.B2i32(eK == 0)
	if eK == 0 {
		eL = lS
		eM = aq
		eN = ar
		goto a9
	}
	o = 1
	p = aq
	q = l
	r = ar
	s = c
	goto b
a5:
	lU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cn = lU
	goto a6
a7:
	m.StepsLeft = b - 1
	lW = Fn7548(m, l, cn)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		e = cn
		f = aZ
		g = l
		h = a0
		i = c
		j = 21
		goto a
	}
	c4 = lW
	goto a8
ba:
	l3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eO = l3
	goto bb
bd:
	a1 = eP
	goto be
bf:
	if a1 != 0 {
		e4 = a1
		aw = c5
		L = as
		goto br
	}
	D = as >> 1
	goto bg
bh:
	m.StepsLeft = b - 1
	l7 = Fn7704(m, u)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		e = a1
		f = D
		g = as
		h = u
		i = c
		j = 22
		goto a
	}
	at = l7
	goto bi
bj:
	a2 = a1
	goto bk
bl:
	eR = l9
	goto bm
bn:
	mc = m.G1
	if mc == 2 {
		goto eL
	}
	co = at
eM:
	mj = m.G1
	mk = m.G1
	if mk == 2 {
		goto eN
	}
	eS = 0
eO:
	if base.B2i32(mj == 0)|base.B2i32(eS == 0) != 0 {
		goto eP
	}
	eT = co
eQ:
	mt = m.G1
	if mt == 0 {
		goto eR
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	mE = m.G1
	if mE == 1 {
		e = a2
		f = D
		g = at
		h = u
		i = c
		j = 23
		goto a
	}
	au = eV
	goto bo
eL:
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf - 4
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	co = mi
	goto eM
eS:
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = 0
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	eU = 4
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + eU
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = co
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD + eU
	eV = 0
	goto J
eN:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 4
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	eS = mq
	goto eO
eP:
	m.StepsLeft = b - 1
	mr = Fn4255(m, co)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		goto eS
	}
	eT = mr
	goto eQ
eR:
	eV = eT
	goto J
bp:
	eW = au & 1
	if eW != 0 {
		c6 = eW
		cp = au
		goto u
	}
	eX = 1
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	if int32(uint32(mG&32)>>5) != 0 {
		goto eT
	}
	eY = eX
eU:
	if 0 <= D {
		goto eV
	}
	eZ = eY
eW:
	o = eZ
	p = D
	q = au
	r = u
	s = c
	goto b
eT:
	eY = 3
	goto eU
eV:
	eZ = eX
	goto eW
bq:
	e0 = 1
	av = cp >> (uint(e0) % 32)
	if av < 0 {
		o = e0
		p = D
		q = av
		r = u
		s = c
		goto b
	}
	if 31 <= uint32(av) {
		goto eX
	}
	e2 = 1
	if int32(uint32(D)>>(uint(av)%32))&e2 != 0 {
		goto eY
	}
	e3 = e2
eZ:
	o = e3
	p = D
	q = av
	r = u
	s = c
	goto b
eX:
	if D < 0 {
		goto e0
	}
	e1 = 1
e1:
	o = e1
	p = D
	q = av
	r = u
	s = c
	goto b
e0:
	e1 = 3
	goto e1
eY:
	e3 = 3
	goto eZ
bs:
	cq = 2
	if L == 0 {
		o = cq
		p = aw
		q = L
		r = u
		s = c
		goto b
	}
	if L&2 != 0 {
		o = cq
		p = aw
		q = L
		r = u
		s = c
		goto b
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if mJ&31 != 10 {
		o = cq
		p = aw
		q = L
		r = u
		s = c
		goto b
	}
	c7 = cq
	goto bt
bu:
	m.StepsLeft = b - 1
	mL = Fn4339(m, L, u)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		e = c7
		f = aw
		g = L
		h = u
		i = c
		j = 24
		goto a
	}
	e5 = mL
	goto bv
bw:
	m.G0 = n + 16
	m.StepsLeft = b
	return o
by:
	fa = 2
	mP = m.G1
	if mP == fa {
		goto e2
	}
	cr = c8
	da = 1
	db = fa
e3:
	mX = m.G1
	if mX == 2 {
		goto e4
	}
	dc = 0
e5:
	m4 = m.G1
	fb = 0
	if base.B2i32(m4 == fb)|base.B2i32(dc == fb) != 0 {
		goto e6
	}
	dd = cr
e7:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(dc == 1) != 0 {
		goto e8
	}
e9:
	m9 = m.G1
	if m9 == 0 {
		goto fa
	}
fb:
	nj = m.G1
	if nj == 1 {
		e = c8
		f = e6
		g = e7
		h = e8
		i = e9
		j = 25
		goto a
	}
	goto bz
e2:
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS - 12
	mT = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(mT)))
	mU = *(*int32)(unsafe.Add(a, uint32(c9)))
	mV = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	mW = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	cr = mU
	da = mV
	db = mW
	goto e3
K:
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = fe
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne + 4
	nf = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(de))) = fd
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = db
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni + 12
	goto fb
e4:
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 - 4
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	dc = m3
	goto e5
e6:
	m.StepsLeft = b - 1
	m5 = Fn10881(m, cr, da, db)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		fd = cr
		fe = 0
		goto K
	}
	dd = m5
	goto e7
e8:
	m.StepsLeft = b - 1
	Fn5273(m, dd)
	a = m.M
	b = m.StepsLeft
	fc = 1
	m8 = m.G1
	if m8 == fc {
		fd = dd
		fe = fc
		goto K
	}
	goto e9
fa:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, a1, a2, a3, a4, a5, C, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var i, R, d, e, n, o, j, S, af, bf, bg, bh, bi, bj, bk, bl int32
	var p, bm, aq, bn, T, F, bo, ar, as, bp, bq, A, br, U, bs, bt int32
	var I, bu, ag, bv, bw, bx, by, V, bz, bA, bB, f, bC, at, au, bD int32
	var bE, g, av, W, bF, bG, J, bH, aw, bI, G, K, bJ, bK, bL, bM int32
	var X, bN, bO, bP, c, bQ, ax, ay, az, bR, aA, aB, aC, aD, aE, aF int32
	var aG, bS, aH, bT, bU, D, Y, L, bV, aI, bW, Z, N, bX, aJ, bY int32
	var bZ, B, b0, ah, b1, b2, O, b3, ai, aK, b4, P, aa, b5, b6, b7 int32
	var h, b8, aj, ak, aL, b9, ca, cb, ab, Q, al, cc, cd, ce, k, cf int32
	var aM, aN, cg, ch, aO, aP, H, l, aQ, am, an, aR, ao, ci, cj, aS int32
	var ck, cl, ac, ap, cm, aT, cn, co, cp, cq, ad, cr, cs, ct, q, cu int32
	var aU, aV, cv, cw, r, s, t, u, v, w, x, y, z, cx, cy, cz int32
	var cA, cB, cC, E, cD, cE, cF int32
	var aW, cG, cH, cI, cJ, cK, cL, cM, cN, aX, cO, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, cX, aY, cY, cZ, aZ, c0, c1, c2, c3, a0, c4, c5 int64
	ae = 0
	a1 = m.G1
	if a1 == 2 {
		goto b
	}
	i = l0
	R = l1
	d = l2
	e = l3
	n = l4
	o = l5
	j = l6
	S = ae
	af = ae
c:
	bf = m.G1
	if bf == 2 {
		goto d
	}
	p = ae
e:
	bm = m.G1
	if bm == 0 {
		goto f
	}
	T = R
	F = af
g:
	bo = m.G1
	ar = 0
	if base.B2i32(bo == ar)|base.B2i32(p == ar) != 0 {
		goto h
	}
	A = S
i:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(p == 1) != 0 {
		goto j
	}
	I = T
k:
	bu = m.G1
	if bu == 0 {
		goto l
	}
m:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(p == 2) != 0 {
		goto n
	}
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	V = I
q:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(p == 3) != 0 {
		goto r
	}
	f = V
s:
	bC = m.G1
	if bC == 0 {
		goto t
	}
	g = f
	av = A
	W = F
u:
	bF = m.G1
	if bF == 0 {
		goto v
	}
	J = av
w:
	bH = m.G1
	if bH == 0 {
		goto x
	}
	G = J
	K = W
y:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(p == 4) != 0 {
		goto z
	}
A:
	bL = m.G1
	if bL == 0 {
		goto B
	}
	X = i
C:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(p == 5) != 0 {
		goto D
	}
	c = X
E:
	bQ = m.G1
	if bQ == 0 {
		goto F
	}
	D = c
	Y = G
	L = K
G:
	bV = m.G1
	if bV == 0 {
		goto H
	}
	Z = n
	N = o
I:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(p == 6) != 0 {
		goto J
	}
	B = j
K:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(p == 7) != 0 {
		goto L
	}
	O = Y
M:
	b3 = m.G1
	if b3 == 0 {
		goto N
	}
	P = Z
	aa = N
O:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(p == 8) != 0 {
		goto P
	}
	h = O
Q:
	b8 = m.G1
	if b8 == 0 {
		goto R
	}
	ab = g
	Q = aa
	al = L
S:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(p == 9) != 0 {
		goto T
	}
	k = ab
U:
	cf = m.G1
	if cf == 0 {
		goto V
	}
	aP = P
W:
	H = D
	l = k
	aQ = aP
	am = Q
	an = B
	aR = h
	ao = al
X:
	ci = m.G1
	if ci == 0 {
		goto Y
	}
	ac = aQ
	ap = aR
Z:
	cm = m.G1
	if ac != 0 {
		goto aa
	}
	aT = 1
ab:
	if aT != 0 {
		goto ac
	}
ad:
	cp = m.G1
	if cp == 0 {
		goto ae
	}
	ad = d
af:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(p == 11) != 0 {
		goto ag
	}
	q = ad
ah:
	cu = m.G1
	if cu == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 36
	a5 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(C)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(C)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(C)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(C)+32))
	be = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i = a6
	R = be
	d = a7
	e = a8
	n = a9
	o = ba
	j = bb
	S = bc
	af = bd
	goto c
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = z
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(E))) = r
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = y
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 36
	m.StepsLeft = b
	return 0
d:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	p = bl
	goto e
f:
	if R != 0 {
		g = R
		av = S
		W = af
		goto u
	}
	aq = i + 156
	bn = *(*int32)(unsafe.Add(a, uint32(aq)))
	T = aq
	F = bn
	goto g
h:
	as = 1
	m.StepsLeft = b - 1
	bp = Fn5677(m, as, 16)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == as {
		r = i
		s = T
		t = d
		u = n
		v = o
		w = j
		x = S
		y = F
		z = 0
		goto a
	}
	A = bp
	goto i
j:
	U = 1
	m.StepsLeft = b - 1
	bs = Fn5677(m, U, U)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == U {
		r = i
		s = T
		t = d
		u = n
		v = o
		w = j
		x = A
		y = F
		z = U
		goto a
	}
	I = bs
	goto k
l:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = I
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(A))) = ag
	goto m
n:
	m.StepsLeft = b - 1
	Fn8031(m, i, A, d)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		r = i
		s = I
		t = d
		u = n
		v = o
		w = j
		x = A
		y = F
		z = 2
		goto a
	}
	goto o
p:
	by = *(*int32)(unsafe.Add(a, uint32(i+204)))
	V = by
	goto q
r:
	m.StepsLeft = b - 1
	bA = Fn7443(m, V, 68, 80, 4)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		r = i
		s = V
		t = d
		u = n
		v = o
		w = j
		x = A
		y = F
		z = 3
		goto a
	}
	f = bA
	goto s
t:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = aW
	*(*int64)(unsafe.Add(a, uint32(f+12))) = aW
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 17408
	cG = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(f+12))) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(f+4))) = cH
	*(*int32)(unsafe.Add(a, uint32(f+28))) = d & 255
	*(*int32)(unsafe.Add(a, uint32(f+24))) = A
	at = i + 208
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = au
	*(*int32)(unsafe.Add(a, uint32(at))) = au + 1
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bD&32767 | bE<<15
	cI = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(f+40))) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(f+32))) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(f+56))) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(f+48))) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(f - -64))) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(f+72))) = cN
	m.StepsLeft = b
	return f
v:
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	J = int32(uint32(bG)>>8)&127 - 63
	goto w
x:
	switch J {
	case 0:
	case 1:
		H = i
		l = g
		aQ = n
		am = o
		an = j
		aR = J
		ao = W
		goto X
	default:
		D = i
		Y = J
		L = W
		goto G
	}
	aw = g + 24
	bI = *(*int32)(unsafe.Add(a, uint32(aw)))
	G = aw
	K = bI
	goto y
z:
	m.StepsLeft = b - 1
	Fn8031(m, i, K, d)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		r = i
		s = g
		t = d
		u = n
		v = o
		w = j
		x = G
		y = K
		z = 4
		goto a
	}
	goto A
B:
	bM = *(*int32)(unsafe.Add(a, uint32(i+204)))
	X = bM
	goto C
D:
	m.StepsLeft = b - 1
	bO = Fn7443(m, X, 68, 80, 4)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		r = X
		s = g
		t = d
		u = n
		v = o
		w = j
		x = G
		y = K
		z = 5
		goto a
	}
	c = bO
	goto E
F:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aX
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aX
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 17408
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if ay&128 != 0 {
		goto aj
	}
	aA = ay
	aB = ax
ak:
	aC = aB & 32767
	*(*int32)(unsafe.Add(a, uint32(c))) = aC | aA&-32768
	aD = 4
	aE = c + aD
	cO = *(*int64)(unsafe.Add(a, uint32(g+aD)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = cO
	aF = 12
	aG = c + aF
	cP = *(*int64)(unsafe.Add(a, uint32(g+aF)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = cP
	*(*int32)(unsafe.Add(a, uint32(c+28))) = d
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = bS
	aH = 20
	bT = *(*int32)(unsafe.Add(a, uint32(g+aH)))
	*(*int32)(unsafe.Add(a, uint32(c+aH))) = bT
	cQ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(aG))) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = cR
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aC | bU<<15
	cS = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(c+40))) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c+32))) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c+48))) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(c+56))) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c+72))) = cX
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	m.StepsLeft = b
	return c
aj:
	az = ax | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = bR
	aB = az
	goto ak
H:
	aI = D + 156
	bW = *(*int32)(unsafe.Add(a, uint32(aI)))
	Z = aI
	N = bW
	goto I
J:
	aJ = 1
	m.StepsLeft = b - 1
	bY = Fn5677(m, aJ, 16)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == aJ {
		r = D
		s = g
		t = d
		u = Z
		v = N
		w = j
		x = Y
		y = L
		z = 6
		goto a
	}
	B = bY
	goto K
L:
	ah = 1
	m.StepsLeft = b - 1
	b1 = Fn5677(m, ah, ah)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == ah {
		r = D
		s = g
		t = d
		u = Z
		v = N
		w = B
		x = Y
		y = L
		z = 7
		goto a
	}
	O = b1
	goto M
N:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = O
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(B))) = ai
	aK = D + 204
	b4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	P = aK
	aa = b4
	goto O
P:
	m.StepsLeft = b - 1
	b6 = Fn7443(m, aa, 43, 36, 4)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		r = D
		s = g
		t = d
		u = P
		v = aa
		w = B
		x = O
		y = L
		z = 8
		goto a
	}
	h = b6
	goto Q
R:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(h+4))) = aY
	*(*int64)(unsafe.Add(a, uint32(h+12))) = aY
	*(*int32)(unsafe.Add(a, uint32(h+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = 11008
	cY = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(h+12))) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(h+4))) = cZ
	aj = D + 208
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak + aL
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(h+28))) = aL
	*(*int32)(unsafe.Add(a, uint32(h+24))) = g
	*(*int32)(unsafe.Add(a, uint32(h+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+20))) = ak
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ca&32767 | b9<<15
	cb = *(*int32)(unsafe.Add(a, uint32(P)))
	ab = cb
	Q = aj
	al = ak
	goto S
T:
	m.StepsLeft = b - 1
	cd = Fn7443(m, ab, 64, 36, 4)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		r = D
		s = ab
		t = d
		u = P
		v = Q
		w = B
		x = h
		y = al
		z = 9
		goto a
	}
	k = cd
	goto U
V:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(k+4))) = aZ
	*(*int64)(unsafe.Add(a, uint32(k+12))) = aZ
	*(*int32)(unsafe.Add(a, uint32(k+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = 16384
	c0 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(k+12))) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(k+4))) = c1
	aM = *(*int32)(unsafe.Add(a, uint32(Q)))
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aM + aN
	*(*int32)(unsafe.Add(a, uint32(k+32))) = h
	*(*int32)(unsafe.Add(a, uint32(k+24))) = B
	*(*int32)(unsafe.Add(a, uint32(k+20))) = aM
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cg&32767 | ch<<15
	aO = k + 28
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN
	aP = aO
	goto W
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = cj&-32513 | 17664
	c2 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l+12))) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l+4))) = c3
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l+28))) = d & 255
	ck = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ck&32767 | aS<<15
	cl = *(*int32)(unsafe.Add(a, uint32(l+32)))
	ac = base.B2i32(cl == 0)
	ap = aS
	goto Z
aa:
	aT = cm
	goto ab
ac:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(p == 10) != 0 {
		goto al
	}
am:
	goto ad
al:
	m.StepsLeft = b - 1
	Fn8032(m, H, l, d)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		r = H
		s = l
		t = d
		u = ac
		v = am
		w = an
		x = ap
		y = ao
		z = 10
		goto a
	}
	goto am
ae:
	if d&65536 != 0 {
		cq = *(*int32)(unsafe.Add(a, uint32(H+204)))
		ad = cq
		goto af
	}
	m.StepsLeft = b
	return l
ag:
	m.StepsLeft = b - 1
	cs = Fn7443(m, ad, 70, 28, 4)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		r = H
		s = l
		t = ad
		u = ac
		v = am
		w = an
		x = ap
		y = ao
		z = 11
		goto a
	}
	q = cs
	goto ah
ai:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(q+4))) = a0
	*(*int64)(unsafe.Add(a, uint32(q+12))) = a0
	*(*int32)(unsafe.Add(a, uint32(q+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = 17920
	c4 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(q+12))) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(q+4))) = c5
	*(*int32)(unsafe.Add(a, uint32(q+24))) = l
	aU = H + 208
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(q+20))) = aV
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV + 1
	cv = *(*int32)(unsafe.Add(a, uint32(q)))
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(q))) = cv&32767 | cw<<15
	m.StepsLeft = b
	return q
}
func Fn8404(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cW, cX, cY, cZ, c0, h, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, dc, dd, de int32
	var df, dg, dh, di, n, dj, G, aI, bE, bF, bG, bH, dk, ab, bI, c int32
	var bJ, Q, R, ac, ad, ae, aJ, aK, aL, aM, bK, dl, i, S, dm, dn int32
	var aN, do, bL, bM, dp, bN, p, af, d, aO, k, dq, dr, ag, H, ds int32
	var bO, dt, du, bP, dv, dw, ah, dx, bQ, dy, bR, aP, dz, dA, dB, dC int32
	var dD, aQ, dE, dF, dG, w, bS, bT, dH, dI, dJ, dK, dL, dM, dN, aR int32
	var dO, dP, bU, aS, ai, dQ, dR, aj, dS, bV, dT, dU, aT, dV, dW, ak int32
	var dX, bW, dY, dZ, aU, d0, bX, bY, bZ, b0, d1, d2, d3, d4, d5, d6 int32
	var aV, d7, d8, d9, b1, ea, eb, b2, ec, T, aW, b3, b4, b5, b6, b7 int32
	var b8, U, ed, e, ee, b9, ca, ef, I, J, eg, cb, eh, ei, cc, cd int32
	var al, am, aX, aY, ej, ek, el, aZ, em, K, x, y, z, en, eo, ce int32
	var cf, L, o, ep, eq, an, ao, er, es, et, ap, eu, ev, V, ew, cg int32
	var ex, ch, a0, ey, ez, eA, eB, eC, a1, eD, eE, eF, A, ci, cj, eG int32
	var eH, eI, eJ, eK, eL, eM, a2, eN, eO, ck, a3, aq, eP, eQ, ar, eR int32
	var cl, eS, eT, a4, eU, eV, as, eW, cm, eX, eY, a5, eZ, cn, co, cp int32
	var cq, e0, e1, e2, e3, e4, e5, a6, e6, e7, e8, e9, fa, cr, cs, ct int32
	var fb, a7, fc, cu, a8, W, f, fd, cv, cw, fe, N, O, ff, cx, fg int32
	var fh, cy, cz, at, au, a9, ba, fi, fj, fk, bb, fl, B, C, D, E int32
	var fm, fn, cA, cB, cC, P, cD, fo, bc, av, cE, bd, X, aw, fp, Y int32
	var be, fq, fr, fs, cF, ft, cG, ax, ay, Z, az, fu, fv, fw, aA, aB int32
	var l, aa, fx, cH, F, aC, fy, aD, bf, bg, cI, fz, aE, bh, bi, fA int32
	var bj, aF, cJ, aG, aH, bk, fB, fC, fD, bl, bm, bn, fE, cK, cL, cM int32
	var fF, cN, cO, cP, cQ, cR, cS, cT, bo, bp, bq, br, fG, cU, fH, fI int32
	var q, r, s, t, u, v, fJ, fK, fL, fM, fN, fO, j, fP, fQ, fR int32
	var fS, bs, cV int64
	g = 0
	cW = m.G1
	if cW == 2 {
		goto r
	}
	bt = l0
	bu = g
	bv = g
	bw = g
	bx = g
	by = g
	bz = g
	bA = g
	bB = g
	bC = g
	bD = g
s:
	dc = m.G1
	if dc == 2 {
		goto t
	}
	n = g
u:
	dj = m.G1
	if dj == 0 {
		goto v
	}
	bI = bt
	c = bv
	bJ = bw
	Q = bz
	R = bA
	ac = bB
	ad = bC
	ae = bD
w:
	aJ = bI
	aK = bu
	aL = bJ
	aM = bx
	bK = by
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = m.G1
	if dl == 0 {
		goto x
	}
	p = aJ
	af = aK
	d = aL
	aO = aM
	k = bK
y:
	dq = m.G1
	if dq == 0 {
		goto z
	}
	ag = af
	H = aO
A:
	ds = m.G1
	bO = 0
	if base.B2i32(ds == bO)|base.B2i32(n == bO) != 0 {
		goto B
	}
	bP = ag
C:
	dv = m.G1
	if dv == 0 {
		goto D
	}
	ah = bP
E:
	dx = m.G1
	if ah != 0 {
		goto F
	}
	bQ = 1
G:
	if bQ != 0 {
		goto H
	}
I:
	ec = m.G1
	if ec == 0 {
		goto J
	}
	b4 = p
	b5 = ah
	b6 = H
K:
	b7 = b4
	b8 = b5
	U = b6
L:
	ed = m.G1
	if ed == 0 {
		goto M
	}
	al = b7
	am = b8
	aX = U
	aY = k
N:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(n == 2) != 0 {
		goto O
	}
	aZ = al
P:
	em = m.G1
	if em == 0 {
		goto Q
	}
R:
	K = aZ
	x = am
	y = aX
	z = aY
c:
	en = m.G1
	if en == 0 {
		goto S
	}
	ce = K
	cf = x
	L = y
	o = z
T:
	ep = m.G1
	if ep == 0 {
		goto U
	}
	an = ce
	ao = cf
V:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(n == 3) != 0 {
		goto W
	}
	ap = an
X:
	eu = m.G1
	if eu == 0 {
		goto Y
	}
	V = ao
Z:
	ew = m.G1
	if V != 0 {
		goto aa
	}
	cg = 1
ab:
	if cg == 0 {
		a7 = V
		goto e
	}
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(n == 4) != 0 {
		goto ac
	}
ad:
	fa = m.G1
	if fa == 0 {
		goto ae
	}
	a7 = V
e:
	fc = m.G1
	if fc == 0 {
		goto af
	}
	at = ap
	au = a7
	a9 = L
	ba = o
ag:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(n == 5) != 0 {
		goto ah
	}
	bb = at
ai:
	fl = m.G1
	if fl == 0 {
		goto aj
	}
ak:
	B = bb
	C = au
	D = a9
	E = ba
b:
	fm = m.G1
	if fm != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	fn = *(*int32)(unsafe.Add(a, uint32(ad)))
	cA = fn
am:
	cB = C
	cC = D
	P = E
	cD = cA
an:
	fo = m.G1
	if fo == 0 {
		goto ao
	}
	bd = cD
	X = cB
	aw = cC
ap:
	fp = m.G1
	if fp == 0 {
		goto aq
	}
	ax = bd
	ay = X
	Z = d
	az = aw
ar:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(n == 6) != 0 {
		goto as
	}
at:
	fw = m.G1
	if fw == 0 {
		bo = ay
		bp = Z
		bq = az
		br = P
		goto f
	}
	aA = ax
	aB = ay
	l = Z
	aa = az
g:
	fx = m.G1
	if fx == 0 {
		goto au
	}
	F = aA
	aC = aB
av:
	fy = m.G1
	if fy == 0 {
		goto aw
	}
	aE = aC
	bh = aa
	bi = P
ax:
	fA = m.G1
	if fA == 0 {
		goto ay
	}
	aG = aE
	aH = bh
	bk = bi
az:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(n == 7) != 0 {
		goto aA
	}
aB:
	fD = m.G1
	if fD == 0 {
		goto aC
	}
aD:
	bl = aG
	bm = aH
	bn = bk
h:
	fE = m.G1
	if fE == 0 {
		goto aE
	}
aF:
	cK = bl
	cL = bm
	cM = bn
aG:
	fF = m.G1
	if fF == 0 {
		goto aH
	}
	cT = cK
aI:
	bo = cT
	bp = l
	bq = cL
	br = cM
f:
	fG = m.G1
	if fG == 0 {
		goto aJ
	}
aK:
	fI = m.G1
	if fI == 0 {
		goto aL
	}
aM:
	m.StepsLeft = b
	return
r:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 44
	c0 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	da = *(*int32)(unsafe.Add(a, uint32(h)+40))
	db = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bt = c1
	bu = db
	bv = c2
	bw = c3
	bx = c4
	by = c5
	bz = c6
	bA = c7
	bB = c8
	bC = c9
	bD = da
	goto s
a:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = v
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = ae
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 44
	m.StepsLeft = b
	return
t:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	n = di
	goto u
v:
	G = m.G0
	aI = G + -64
	m.G0 = aI
	bE = *(*int32)(unsafe.Add(a, _consts[31]))
	if bE != 0 {
		ab = bE
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bF
	bG = 0
	bH = *(*int32)(unsafe.Add(a, uint32(bF+28)))
	if bH == bG {
		ab = bG
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	ab = dk
i:
	bI = G + -52
	c = aI
	bJ = ab
	Q = ab + 248
	R = G + -36
	ac = G + -44
	ad = G + -48
	ae = G + -32
	goto w
x:
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(i) < 2 {
		goto aK
	}
	S = *(*int32)(unsafe.Add(a, uint32(Q)))
	dm = base.B2i32(i == S)
	dn = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if i == S {
		goto aN
	}
	aN = S
aO:
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN
	do = base.B2i32(S != i)
	if S != i {
		aJ = do
		aK = aN
		aL = i
		aM = dm
		goto d
	}
	bL = i + 12
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bM
	dp = *(*int32)(unsafe.Add(a, uint32(i+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dp
	bN = *(*int32)(unsafe.Add(a, uint32(i+16)))
	p = bL
	af = bN
	d = i
	aO = bM
	k = base.B2i32(bN == 0)
	goto y
aN:
	aN = dn
	goto aO
z:
	if k != 0 {
		ce = p
		cf = af
		L = aO
		o = k
		goto T
	}
	fS = *(*int64)(unsafe.Add(a, uint32(d+20)))
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = bs
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fS
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	dr = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(dr)
	ag = c + 12
	H = c + 52
	goto A
B:
	m.StepsLeft = b - 1
	dt = Fn5315(m, 4033, ag, H)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		q = p
		r = ag
		s = d
		t = H
		u = k
		v = 0
		goto a
	}
	bP = dt
	goto C
D:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ah = base.B2i32(dw == 0)
	goto E
F:
	bQ = dx
	goto G
H:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(n == 1) != 0 {
		goto aP
	}
aQ:
	eb = m.G1
	if eb == 0 {
		goto aR
	}
	goto I
aP:
	bR = 2
	aP = 0
	dz = m.G1
	if dz == bR {
		goto aS
	}
	w = bR
	bS = aP
	bT = aP
aT:
	dH = m.G1
	if dH == 2 {
		goto aU
	}
	aR = aP
aV:
	dO = m.G1
	if dO == 0 {
		goto aW
	}
	aS = bS
	ai = bT
aX:
	dQ = m.G1
	if dQ == 0 {
		goto aY
	}
	aj = aS
aZ:
	dS = m.G1
	bV = 0
	if base.B2i32(dS == bV)|base.B2i32(aR == bV) != 0 {
		goto a0
	}
	aT = aj
a1:
	dV = m.G1
	if dV == 0 {
		goto a2
	}
	ak = w
a3:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(aR == 1) != 0 {
		goto a4
	}
a5:
	dZ = m.G1
	if dZ == 0 {
		goto a6
	}
	aU = ak
j:
	d0 = m.G1
	if d0 == 0 {
		goto a7
	}
k:
	b1 = 1
	ea = m.G1
	if ea == b1 {
		q = p
		r = ah
		s = d
		t = H
		u = k
		v = b1
		goto a
	}
	goto aQ
aS:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 12
	dD = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dF = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	w = dE
	bS = dG
	bT = dF
	goto aT
l:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = b0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bY
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = ai
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 12
	goto k
aU:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aR = dN
	goto aV
aW:
	dP = m.G0
	bU = dP - 16
	m.G0 = bU
	aS = base.B2i32(w == 2)
	ai = bU
	goto aX
aY:
	if aS != 0 {
		aU = w
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, _consts[57]))
	aj = dR
	goto aZ
a0:
	m.StepsLeft = b - 1
	dT = Fn7675(m, w, aj)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		bY = w
		bZ = aj
		b0 = 0
		goto l
	}
	aT = dT
	goto a1
a2:
	if aT != 0 {
		aU = w
		goto j
	}
	dW = *(*int32)(unsafe.Add(a, _consts[58]))
	ak = dW
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5099(m, ak, 25377921, 0)
	a = m.M
	b = m.StepsLeft
	bW = 1
	dY = m.G1
	if dY == bW {
		bY = ak
		bZ = aT
		b0 = bW
		goto l
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	m.StepsLeft = b - 1
	bX = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(bX+76))) = aU
	m.G0 = ai + 16
	goto k
aR:
	b2 = d + 28
	*(*int32)(unsafe.Add(a, uint32(b2))) = 2
	*(*int32)(unsafe.Add(a, uint32(p))) = 10
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 8589934602
	b7 = p
	b8 = b2
	U = H
	goto L
J:
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d+28))) = T
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	b3 = base.B2i32(T != 2)
	if T != 2 {
		K = b3
		x = T
		y = aW
		z = k
		goto c
	}
	b4 = b3
	b5 = T
	b6 = aW
	goto K
M:
	e = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ee = base.B2i32(e == 0)
	if e == 0 {
		K = e
		x = ee
		y = U
		z = k
		goto c
	}
	b9 = e & 3
	if b9 != 0 {
		K = e
		x = b9
		y = U
		z = k
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	ef = base.B2i32(ca&31 != 5)
	if ca&31 != 5 {
		K = e
		x = ef
		y = U
		z = k
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+12)))
	m.StepsLeft = b - 1
	J = Fn12767(m, I)
	a = m.M
	b = m.StepsLeft
	eg = base.B2i32(J == 0)
	if J == 0 {
		K = e
		x = I
		y = J
		z = eg
		goto c
	}
	cb = e + 16
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if eh&32 != 0 {
		goto a8
	}
	cc = cb
a9:
	if I == 0 {
		goto m
	}
	if I == 0 {
		goto m
	}
	base.MemoryCopy(m, J, cc, I)
m:
	cd = d + 52
	*(*int32)(unsafe.Add(a, uint32(cd))) = I
	*(*int32)(unsafe.Add(a, uint32(d+48))) = J
	al = e
	am = d + 56
	aX = J
	aY = cd
	goto N
a8:
	ei = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = ei
	goto a9
O:
	m.StepsLeft = b - 1
	ek = Fn4623(m, al)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		q = al
		r = am
		s = d
		t = aX
		u = aY
		v = 2
		goto a
	}
	aZ = ek
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(am))) = aZ
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	eo = *(*int32)(unsafe.Add(a, uint32(ae)))
	cB = x
	cC = y
	P = z
	cD = eo
	goto an
U:
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = cV
	*(*int64)(unsafe.Add(a, uint32(ac))) = cV
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(eq)
	an = c + 12
	ao = c + 52
	goto V
W:
	m.StepsLeft = b - 1
	es = Fn5315(m, 4034, an, ao)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		q = an
		r = ao
		s = d
		t = L
		u = o
		v = 3
		goto a
	}
	ap = es
	goto X
Y:
	ev = *(*int32)(unsafe.Add(a, uint32(c)+52))
	V = base.B2i32(ev == 0)
	goto Z
aa:
	cg = ew
	goto ab
ac:
	ch = 2
	a0 = 0
	ey = m.G1
	if ey == ch {
		goto ba
	}
	A = ch
	ci = a0
	cj = a0
bb:
	eG = m.G1
	if eG == 2 {
		goto bc
	}
	a2 = a0
bd:
	eN = m.G1
	if eN == 0 {
		goto be
	}
	a3 = ci
	aq = cj
bf:
	eP = m.G1
	if eP == 0 {
		goto bg
	}
	ar = a3
bh:
	eR = m.G1
	cl = 0
	if base.B2i32(eR == cl)|base.B2i32(a2 == cl) != 0 {
		goto bi
	}
	a4 = ar
bj:
	eU = m.G1
	if eU == 0 {
		goto bk
	}
	as = A
bl:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(a2 == 1) != 0 {
		goto bm
	}
bn:
	eY = m.G1
	if eY == 0 {
		goto bo
	}
	a5 = as
n:
	eZ = m.G1
	if eZ == 0 {
		goto bp
	}
o:
	e9 = m.G1
	if e9 == 1 {
		q = ap
		r = V
		s = d
		t = L
		u = o
		v = 4
		goto a
	}
	goto ad
ba:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 12
	eC = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(a1)))
	eE = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	A = eD
	ci = eF
	cj = eE
	goto bb
p:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = cq
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = co
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = aq
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 12
	goto o
bc:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	a2 = eM
	goto bd
be:
	eO = m.G0
	ck = eO - 16
	m.G0 = ck
	a3 = base.B2i32(A == 2)
	aq = ck
	goto bf
bg:
	if a3 != 0 {
		a5 = A
		goto n
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[57]))
	ar = eQ
	goto bh
bi:
	m.StepsLeft = b - 1
	eS = Fn7675(m, A, ar)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		co = A
		cp = ar
		cq = 0
		goto p
	}
	a4 = eS
	goto bj
bk:
	if a4 != 0 {
		a5 = A
		goto n
	}
	eV = *(*int32)(unsafe.Add(a, _consts[58]))
	as = eV
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn5099(m, as, 25377921, 0)
	a = m.M
	b = m.StepsLeft
	cm = 1
	eX = m.G1
	if eX == cm {
		co = as
		cp = a4
		cq = cm
		goto p
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	m.StepsLeft = b - 1
	cn = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(cn+76))) = a5
	m.G0 = aq + 16
	goto o
ae:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cs = base.B2i32(cr == 0)
	if cr == 0 {
		a7 = cs
		goto e
	}
	ct = d + 44
	fb = 0
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(fb)
	B = ct
	C = cs
	D = L
	E = o
	goto b
af:
	cu = d + 44
	a8 = ap & -3
	W = base.B2i32(a8 != 0)
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(W)
	if a8 != 0 {
		B = a8
		C = cu
		D = W
		E = o
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fd = base.B2i32(f == 0)
	if f == 0 {
		B = f
		C = fd
		D = W
		E = o
		goto b
	}
	cv = f & 3
	if cv != 0 {
		B = f
		C = cv
		D = W
		E = o
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	fe = base.B2i32(cw&31 != 5)
	if cw&31 != 5 {
		B = f
		C = fe
		D = W
		E = o
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f+12)))
	m.StepsLeft = b - 1
	O = Fn12767(m, N)
	a = m.M
	b = m.StepsLeft
	ff = base.B2i32(O == 0)
	if O == 0 {
		B = f
		C = N
		D = O
		E = ff
		goto b
	}
	cx = f + 16
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if fg&32 != 0 {
		goto bq
	}
	cy = cx
br:
	if N == 0 {
		goto q
	}
	if N == 0 {
		goto q
	}
	base.MemoryCopy(m, O, cy, N)
q:
	cz = d + 52
	*(*int32)(unsafe.Add(a, uint32(cz))) = N
	*(*int32)(unsafe.Add(a, uint32(d+48))) = O
	at = f
	au = d + 56
	a9 = O
	ba = cz
	goto ag
bq:
	fh = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = fh
	goto br
ah:
	m.StepsLeft = b - 1
	fj = Fn4623(m, at)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		q = at
		r = au
		s = d
		t = a9
		u = ba
		v = 5
		goto a
	}
	bb = fj
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(au))) = bb
	goto ak
al:
	cA = B
	goto am
ao:
	bc = d + 60
	av = *(*int32)(unsafe.Add(a, uint32(bc)))
	if av != 0 {
		goto bs
	}
	cE = 1
bt:
	*(*int32)(unsafe.Add(a, uint32(bc))) = cE
	bd = av
	X = bc
	aw = base.B2i32(av != 2)
	goto ap
bs:
	cE = av
	goto bt
aq:
	if aw != 0 {
		aA = bd
		aB = X
		l = d
		aa = aw
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == 2 {
		goto bu
	}
	be = Y
bv:
	*(*int32)(unsafe.Add(a, uint32(X))) = be
	fq = base.B2i32(Y != 2)
	if Y != 2 {
		aA = Y
		aB = fq
		l = d
		aa = be
		goto g
	}
	fr = *(*int32)(unsafe.Add(a, uint32(d+36)))
	fs = *(*int32)(unsafe.Add(a, uint32(d+40)))
	cF = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cF
	ft = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cG = *(*int32)(unsafe.Add(a, uint32(ft+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fr
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cG
	ax = c + 12
	ay = cG
	Z = fs
	az = cF
	goto ar
bu:
	be = 1
	goto bv
as:
	m.StepsLeft = b - 1
	Fn8403(m, ax, Z, 0)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		q = ax
		r = ay
		s = Z
		t = az
		u = P
		v = 6
		goto a
	}
	goto at
au:
	if aA != 3 {
		bo = aB
		bp = l
		bq = aa
		br = P
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l+40)))
	F = cH
	aC = base.B2i32(cH == 0)
	goto av
aw:
	if aC != 0 {
		cK = aC
		cL = aa
		cM = P
		goto aG
	}
	aD = F + 12
	bf = *(*int32)(unsafe.Add(a, uint32(aD)))
	bg = F + 16
	cI = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf+4))) = cI
	*(*int32)(unsafe.Add(a, uint32(cI))) = bf
	*(*int32)(unsafe.Add(a, uint32(bg))) = aD
	*(*int32)(unsafe.Add(a, uint32(aD))) = aD
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(F+21))))
	aE = base.B2i32(fz != 1)
	bh = bf
	bi = bg
	goto ax
ay:
	if aE != 0 {
		bl = aE
		bm = bh
		bn = bi
		goto h
	}
	bj = F + 8
	aF = *(*int32)(unsafe.Add(a, uint32(bj)))
	cJ = base.B2i32(aF == 0)
	if aF == 0 {
		bl = bj
		bm = aF
		bn = cJ
		goto h
	}
	aG = bj
	aH = aF
	bk = cJ
	goto az
aA:
	m.StepsLeft = b - 1
	Fn8392(m, aH)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		q = F
		r = aG
		s = l
		t = aH
		u = bk
		v = 7
		goto a
	}
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5863(m, F, 24)
	a = m.M
	b = m.StepsLeft
	goto aF
aH:
	cN = 4
	cO = *(*int32)(unsafe.Add(a, uint32(l+cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	*(*int32)(unsafe.Add(a, uint32(cP+cN))) = cO
	cQ = *(*int32)(unsafe.Add(a, uint32(l+48)))
	cR = 0
	cS = base.B2i32(cQ == cR)
	if cS == cR {
		goto bw
	}
bx:
	m.StepsLeft = b - 1
	Fn12770(m, l)
	a = m.M
	b = m.StepsLeft
	cT = cS
	goto aI
bw:
	m.StepsLeft = b - 1
	Fn12770(m, cQ)
	a = m.M
	b = m.StepsLeft
	goto bx
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 60
	cU = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cU
	fH = *(*int32)(unsafe.Add(a, uint32(cU)))
	aJ = fH
	aK = bo
	aL = bp
	aM = bq
	bK = br
	goto d
aL:
	m.G0 = c - -64
	goto aM
}
func Fn8656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, eQ, eR, eS, eT, eU, P, eV, eW, eX, eY, eZ, e0, e1, e2, t int32
	var i, s, c5, c6, c7, c8, c9, e3, e4, e5, e6, e7, e8, e9, h, fa int32
	var fb, bH, da, fc, db, bI, dc, C, bJ, aI, U, ac, fd, fe, aJ, ff int32
	var dd, fg, fh, bK, fi, fj, de, df, bL, V, fk, aK, fl, bM, fm, fn int32
	var dg, fo, fp, dh, bN, di, fq, fr, x, aL, fs, bO, aM, ft, bP, bQ int32
	var bR, dj, aN, aO, aP, fu, fv, fw, fx, fy, fz, dk, fA, fB, aQ, bS int32
	var fC, fD, fE, fF, fG, fH, fI, fJ, dl, dm, fK, fL, dn, fM, fN, fO int32
	var fP, fQ, fR, fS, do, fT, fU, fV, dp, dq, fW, bT, fX, f, W, bU int32
	var d, fY, aR, fZ, f0, ak, f1, dr, f2, f3, f4, bV, f5, D, f6, ds int32
	var ad, ae, f7, f8, f9, ga, dt, Q, gb, du, gc, gd, ge, gf, gg, dv int32
	var gh, gi, aS, dw, gj, gk, gl, gm, gn, gp, gq, dx, gr, gs, bW, gt int32
	var dy, gu, gv, dz, gw, gx, gy, gz, gA, gB, gC, dA, gD, gE, gF, dB int32
	var gG, af, gH, dC, dD, gI, gJ, gK, gL, gM, aT, gN, gO, gP, gQ, bX int32
	var bY, bZ, b0, gR, gS, gT, gU, gV, gW, gX, gY, dE, dF, gZ, g0, al int32
	var g1, g2, g3, g4, g5, g6, g7, aU, g8, g9, ha, dG, hb, aV, hc, aW int32
	var hd, he, hf, hg, hh, ag, hi, hj, hk, hl, hm, hn, b1, aX, b2, am int32
	var b3, dH, ho, hp, hq, hr, hs, ht, hu, b4, hv, hw, X, b5, aY, b6 int32
	var an, hx, dI, b7, hy, dJ, dK, hz, hA, b8, hB, dL, b9, ca, hC, hD int32
	var dM, hE, dN, hF, dO, dP, dQ, dR, hG, hH, hI, hJ, hK, hL, ah, hM int32
	var hN, hO, dS, hP, cb, hQ, dT, e, c, g, hR, cc, E, hS, cd, hT int32
	var hU, dU, aZ, hV, dV, hW, ao, hX, hY, hZ, h0, dW, dX, h1, z, dY int32
	var h2, h3, dZ, d0, h4, h5, h6, h7, d1, d2, h8, R, h9, ia, ce, cf int32
	var a0, ib, ic, id, cg, ie, d3, S, ig, ih, d4, d5, ii, ij, ch, ci int32
	var ik, cj, il, im, in, io, ip, a1, iq, ir, is, it, ap, a2, ck, cl int32
	var iu, iv, iw, ix, iy, iz, iA, a3, iB, d6, iC, iD, Y, iE, a4, iF int32
	var d7, d8, cm, iG, iH, d9, iI, cn, iJ, co, iK, iL, iM, cp, cq, cr int32
	var cs, iN, iO, iP, iQ, iR, iS, a5, iT, iU, iV, ct, iW, cu, iX, w int32
	var v, iY, a6, iZ, i0, i1, i2, i3, i4, a7, i5, i6, i7, i8, a8, cv int32
	var cw, cx, i9, ja, jb, jc, jd, je, jf, jg, ea, eb, jh, ji, ec, jj int32
	var jk, jl, jm, jn, jo, jp, a9, jq, jr, js, ed, jt, ba, ju, jv, bb int32
	var jw, jx, jy, ee, ai, aq, jz, ef, eg, eh, jA, ei, F, u, jB, jC int32
	var y, jD, G, jE, jF, ej, ek, jG, bc, cy, bd, jH, el, be, em, en int32
	var eo, ep, bf, bg, bh, jI, cz, jJ, jK, jL, jM, jN, cA, jO, jP, jQ int32
	var ar, eq, er, jR, jS, jT, jU, jV, jW, jX, es, jY, et, jZ, bi, bj int32
	var j0, eu, cB, j1, j2, Z, j3, cC, ev, j4, ew, ex, j5, j6, j7, j8 int32
	var j9, ka, cD, kb, kc, kd, ey, ke, cE, kf, cF, cG, bk, kg, cH, kh int32
	var ki, kj, kk, kl, bl, km, kn, ko, kp, aj, aa, ez, eA, kq, kr, ks int32
	var kt, ku, kv, kw, as, kx, ky, eB, A, bm, kz, eC, kA, eD, kB, kC int32
	var cI, kD, H, kE, at, kF, kG, kH, kI, eE, kJ, cJ, kK, au, kL, bn int32
	var bo, kM, eF, kN, kO, kP, kQ, bp, kR, eG, kS, kT, eH, cK, kU, bq int32
	var br, bs, bt, kV, kW, kX, kY, kZ, k0, bu, k1, k2, k3, eI, k4, eJ int32
	var I, J, K, B, L, N, O, k5, eK, cL, cM, cN, cO, cP, cQ, k6 int32
	var k7, bv, k8, k9, la, av, bw, bx, by, bz, bA, bB, lb, eL, lc, ld int32
	var le, lf, lg, cR, lh, li, lj, bC, cS, cT, lk, ll, lm, ln, lo, lp int32
	var lq, cU, lr, eM, ls, lt, cV, lu, eN, lv, lw, eO, eP, lx, ly, lz int32
	var lA, lB, lC, cW, lD, lE, lF, lG, lH, bD, aw, ax, ay, az, aA, aB int32
	var lI, lJ, bE, lK, lL, lM, bF, aC, aD, aE, aF, aG, aH, lN, lO, bG int32
	var lP, lQ, lR, cX, cY, cZ, c0, c1, c2, c3, lS, lT, c4, lU, lV, lW int32
	var j, k, l, n, o, p, q, r, lX, lY, lZ, l3, l4, l5, T, l6 int32
	var l7, l8 int32
	ab = 0
	eQ = m.G1
	if eQ == 2 {
		goto E
	}
	t = l0
	i = l1
	s = l2
	c5 = ab
	c6 = ab
	c7 = ab
	c8 = ab
	c9 = ab
F:
	e3 = m.G1
	if e3 == 2 {
		goto G
	}
	h = ab
H:
	fa = m.G1
	if fa == 0 {
		goto I
	}
	C = c5
	bJ = c6
	aI = c7
	U = c8
	ac = c9
J:
	fd = m.G1
	if fd == 0 {
		goto K
	}
	aJ = bJ
L:
	ff = m.G1
	dd = 0
	if base.B2i32(ff == dd)|base.B2i32(h == dd) != 0 {
		goto M
	}
	bK = aJ
N:
	fi = m.G1
	if fi == 0 {
		goto O
	}
	de = bK
	df = aI
P:
	bL = de
	V = df
Q:
	fk = m.G1
	if fk != 0 {
		goto R
	}
	aK = bL & 1040384
S:
	fl = m.G1
	if fl == 0 {
		goto T
	}
	x = aK
	aL = ac
U:
	fs = m.G1
	if fs == 0 {
		goto V
	}
	aN = s
	aO = V
	aP = aL
W:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(h == 1) != 0 {
		goto X
	}
	bT = C
Y:
	fX = m.G1
	if fX == 0 {
		I = t
		J = i
		K = aN
		B = bT
		L = x
		N = aO
		O = aP
		goto c
	}
	f = aN
	W = bT
	bU = aO
	d = aP
l:
	fY = m.G1
	if fY != 0 {
		goto Z
	}
	aR = base.B2i32(t == 0)
aa:
	fZ = m.G1
	if fZ == 0 {
		goto ab
	}
	ak = aR
ac:
	f1 = m.G1
	if ak != 0 {
		goto ad
	}
	dr = 1
ae:
	if dr != 0 {
		goto af
	}
	D = ak
ag:
	f6 = m.G1
	if f6 == 0 {
		goto ah
	}
	ad = t
	ae = W
ai:
	f7 = m.G1
	if f7|ad == 0 {
		Q = ae >> 1
		goto aj
	}
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(h == 3) != 0 {
		goto ak
	}
	dt = x
al:
	Q = dt
aj:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(h == 4) != 0 {
		goto am
	}
	af = ae
an:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(h == 5) != 0 {
		goto ao
	}
	aV = ad
ap:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(h == 6) != 0 {
		goto aq
	}
	cb = aV
ar:
	hQ = m.G1
	if hQ == 0 {
		I = cb
		J = i
		K = f
		B = af
		L = Q
		N = D
		O = d
		goto c
	}
	dT = cb
	e = af
	c = Q
	g = D
as:
	hR = m.G1
	if hR == 0 {
		goto at
	}
	cc = dT
	E = i
au:
	hS = m.G1
	if hS == 0 {
		goto av
	}
	cd = cc
aw:
	hT = m.G1
	if hT == 0 {
		goto ax
	}
	aZ = cd
ay:
	hV = m.G1
	if hV == 0 {
		goto az
	}
	ao = aZ
aA:
	hX = m.G1
	if hX == 0 {
		goto aB
	}
	cf = ao
	a0 = E
aC:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(h == 7) != 0 {
		goto aD
	}
	cg = cf
aE:
	ie = m.G1
	if ie == 0 {
		ai = cg
		aq = a0
		goto m
	}
	d3 = cg
	S = a0
aF:
	ig = m.G1
	if ig == 0 {
		goto aG
	}
	ci = d3
aH:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(h == 8) != 0 {
		goto aI
	}
	cu = ci
aJ:
	iX = m.G1
	if iX == 0 {
		ai = cu
		aq = S
		goto m
	}
	w = cu
	v = S
b:
	iY = m.G1
	if iY != 0 {
		goto aK
	}
	a6 = U + 12
aL:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(h == 9) != 0 {
		goto aM
	}
	ba = a6
aN:
	ju = m.G1
	if ju == 0 {
		goto aO
	}
	bb = v
aP:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(h == 10) != 0 {
		goto aQ
	}
	ee = ba
aR:
	ai = ee
	aq = bb
m:
	jz = m.G1
	if jz == 0 {
		goto aS
	}
	ef = ai
	eg = aq
aT:
	if c < e {
		goto aU
	}
	eh = 0
aV:
	jA = m.G1
	if jA != 0 {
		goto aW
	}
	ei = eh
aX:
	F = ei
	u = eg
n:
	jB = m.G1
	if jB == 0 {
		goto aY
	}
	bc = F
	cy = f
	bd = e
aZ:
	jH = m.G1
	if jH == 0 {
		goto a0
	}
	bf = bc
	bg = cy
	bh = bd
a1:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(h == 11) != 0 {
		goto a2
	}
	cE = bh
a3:
	kf = m.G1
	if kf == 0 {
		I = bf
		J = u
		K = bg
		B = cE
		L = c
		N = g
		O = d
		goto c
	}
	cF = bf
	cG = bg
	bk = cE
a4:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(h == 12) != 0 {
		goto a5
	}
	eJ = bk
a6:
	I = cF
	J = u
	K = cG
	B = eJ
	L = c
	N = g
	O = d
c:
	k5 = m.G1
	if k5 == 0 {
		goto a7
	}
	eK = I
	cL = J
	cM = K
	cN = B
	cO = L
	cP = N
	cQ = O
a8:
	k6 = m.G1
	if k6 == 0 {
		goto a9
	}
	bv = eK
ba:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(h == 13) != 0 {
		goto bb
	}
bc:
	la = m.G1
	if la == 0 {
		goto bd
	}
	av = bv
	bw = cL
	bx = cM
	by = cN
	bz = cO
	bA = cP
	bB = cQ
o:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(h == 14) != 0 {
		goto be
	}
bf:
	lH = m.G1
	if lH == 0 {
		goto bg
	}
	bD = av
	aw = bw
	ax = bx
	ay = by
	az = bz
	aA = bA
	aB = bB
e:
	lI = m.G1
	if lI == 0 {
		goto bh
	}
	bE = bD
bi:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(h == 15) != 0 {
		goto bj
	}
bk:
	lM = m.G1
	if lM == 0 {
		goto bl
	}
	bF = bE
	aC = aw
	aD = ax
	aE = ay
	aF = az
	aG = aA
	aH = aB
f:
	lN = m.G1
	if lN == 0 {
		goto bm
	}
	bG = bF
bn:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(h == 16) != 0 {
		goto bo
	}
bp:
	lR = m.G1
	if lR == 0 {
		goto bq
	}
	cX = bG
	cY = aC
	cZ = aD
	c0 = aE
	c1 = aF
	c2 = aG
	c3 = aH
p:
	lS = m.G1
	if lS == 0 {
		goto br
	}
	c4 = cX
bs:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(h == 17) != 0 {
		goto bt
	}
bu:
	lW = m.G1
	if lW == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 32
	eU = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(P)))
	eW = *(*int32)(unsafe.Add(a, uint32(P)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(P)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(P)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(P)+20))
	e0 = *(*int32)(unsafe.Add(a, uint32(P)+24))
	e1 = *(*int32)(unsafe.Add(a, uint32(P)+28))
	e2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	t = eV
	i = e2
	s = eW
	c5 = eX
	c6 = eY
	c7 = eZ
	c8 = e0
	c9 = e1
	goto F
a:
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = r
	lZ = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l4 + 4
	l5 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(T))) = j
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = q
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 32
	m.StepsLeft = b
	return 0
G:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	h = e9
	goto H
I:
	fb = m.G0
	bH = fb - 16
	m.G0 = bH
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if da&1040384 != 0 {
		goto bw
	}
	fc = *(*int32)(unsafe.Add(a, uint32(s+20)))
	db = fc
bx:
	bI = *(*int32)(unsafe.Add(a, uint32(db+4)))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = bI
	dc = 1
	C = bI
	bJ = da
	aI = dc
	U = bH
	ac = bI & dc
	goto J
bw:
	db = s + 16
	goto bx
K:
	if ac != 0 {
		bL = bJ
		V = aI
		goto Q
	}
	fe = *(*int32)(unsafe.Add(a, _consts[60]))
	aJ = fe
	goto L
M:
	m.StepsLeft = b - 1
	fg = Fn7675(m, C, aJ)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		j = t
		k = i
		l = s
		n = C
		o = aJ
		p = aI
		q = ac
		r = 0
		goto a
	}
	bK = fg
	goto N
O:
	fj = *(*int32)(unsafe.Add(a, uint32(s)))
	de = fj
	df = base.B2i32(bK != 0)
	goto P
R:
	aK = bL
	goto S
T:
	if aK == 0 {
		goto by
	}
	fn = *(*int32)(unsafe.Add(a, uint32(s+20)))
	if fn == 2 {
		cX = t
		cY = i
		cZ = s
		c0 = C
		c1 = aK
		c2 = V
		c3 = ac
		goto p
	}
	dg = s + 16
bz:
	fo = *(*int32)(unsafe.Add(a, uint32(dg)))
	fp = m.G0
	dh = 16
	bN = fp - dh
	m.G0 = bN
	m.StepsLeft = b - 1
	di = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = di
	fq = *(*int32)(unsafe.Add(a, uint32(di+8)))
	m.StepsLeft = b - 1
	fr = Fn10862(m, fq)
	a = m.M
	b = m.StepsLeft
	m.G0 = bN + dh
	x = fo
	aL = base.B2i32(fr != 0)
	goto U
by:
	bM = *(*int32)(unsafe.Add(a, uint32(s+20)))
	fm = *(*int32)(unsafe.Add(a, uint32(bM+4)))
	if fm != 2 {
		dg = bM
		goto bz
	}
	cX = t
	cY = i
	cZ = s
	c0 = C
	c1 = bM
	c2 = V
	c3 = ac
	goto p
V:
	if aL == 0 {
		goto bA
	}
	bQ = V
	bR = aL
bB:
	dj = base.B2i32(x == 2)
	if x == 2 {
		eK = t
		cL = i
		cM = dj
		cN = C
		cO = x
		cP = bQ
		cQ = bR
		goto a8
	}
	aN = dj
	aO = bQ
	aP = bR
	goto W
bA:
	bO = 0
	aM = base.B2i32(s&3 == bO) & base.B2i32(s != bO)
	if aM == bO {
		f = s
		W = C
		bU = V
		d = aM
		goto l
	}
	ft = *(*int32)(unsafe.Add(a, uint32(s)))
	bP = (base.B2i32(0 <= ft) | V) & 1
	if bP != 0 {
		f = s
		W = C
		bU = bP
		d = aM
		goto l
	}
	bQ = bP
	bR = aM
	goto bB
X:
	fv = m.G1
	if fv == 2 {
		goto bC
	}
	aQ = t
	bS = i
bD:
	fC = m.G1
	fD = m.G1
	if fD == 2 {
		goto bE
	}
	dl = 0
bF:
	if base.B2i32(fC == 0)|base.B2i32(dl == 0) != 0 {
		goto bG
	}
	dn = aQ
bH:
	fM = m.G1
	if fM == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dq = 1
	fW = m.G1
	if fW == dq {
		j = t
		k = i
		l = aN
		n = C
		o = x
		p = aO
		q = aP
		r = dq
		goto a
	}
	bT = dp
	goto Y
bC:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 8
	fz = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(dk)))
	fB = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	aQ = fA
	bS = fB
	goto bD
bJ:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = dm
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(do))) = aQ
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = bS
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 8
	dp = 0
	goto q
bE:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	dl = fJ
	goto bF
bG:
	dm = 0
	m.StepsLeft = b - 1
	fK = Fn11017(m, aQ, bS, dm)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		goto bJ
	}
	dn = fK
	goto bH
bI:
	dp = dn
	goto q
Z:
	aR = bU
	goto aa
ab:
	if aR != 0 {
		dT = t
		e = W
		c = x
		g = aR
		goto as
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[61]))
	ak = f0
	goto ac
ad:
	dr = f1
	goto ae
af:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(h == 2) != 0 {
		goto bK
	}
	bV = ak
bL:
	f5 = m.G1
	if f5 == 0 {
		goto bM
	}
bN:
	D = bV
	goto ag
bK:
	m.StepsLeft = b - 1
	f3 = Fn10027(m, 25248442, 12)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		j = t
		k = i
		l = f
		n = W
		o = x
		p = ak
		q = d
		r = 2
		goto a
	}
	bV = f3
	goto bL
bM:
	*(*int32)(unsafe.Add(a, _consts[61])) = bV
	goto bN
ah:
	if t <= 0 {
		av = t
		bw = i
		bx = f
		by = W
		bz = x
		bA = D
		bB = d
		goto o
	}
	if t != 1 {
		av = t
		bw = i
		bx = f
		by = W
		bz = x
		bA = D
		bB = d
		goto o
	}
	ds = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = base.B2i32(ds&1 == 0)
	ae = ds
	goto ai
ak:
	m.StepsLeft = b - 1
	f9 = Fn7484(m, ae)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		j = ad
		k = i
		l = f
		n = ae
		o = x
		p = D
		q = d
		r = 3
		goto a
	}
	dt = f9
	goto al
am:
	du = 0
	gc = m.G1
	if gc == 2 {
		goto bO
	}
	aS = Q
	dw = du
bP:
	gj = m.G1
	if gj == 2 {
		goto bQ
	}
	dx = du
bR:
	gr = m.G1
	if gr == 0 {
		goto bS
	}
	bW = dw
bT:
	gt = m.G1
	dy = 0
	if base.B2i32(gt == dy)|base.B2i32(dx == dy) != 0 {
		goto bU
	}
	dz = aS
bV:
	gw = m.G1
	if gw == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gG = m.G1
	if gG == 1 {
		j = ad
		k = i
		l = f
		n = ae
		o = Q
		p = D
		q = d
		r = 4
		goto a
	}
	af = dB
	goto an
bO:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 8
	gg = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(dv)))
	gi = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	aS = gh
	dw = gi
	goto bP
bX:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = 0
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = aS
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = bW
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 8
	dB = 0
	goto r
bQ:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	dx = gq
	goto bR
bS:
	gs = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = gs
	goto bT
bU:
	m.StepsLeft = b - 1
	gu = Fn4026(m, bW, aS)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		goto bX
	}
	dz = gu
	goto bV
bW:
	dB = dz
	goto r
ao:
	dC = 2
	dD = 0
	gI = m.G1
	if gI == dC {
		goto bY
	}
	bX = af
	bY = dC
	bZ = Q
	b0 = dD
bZ:
	gR = m.G1
	gS = m.G1
	if gS == 2 {
		goto b0
	}
	dE = dD
b1:
	if base.B2i32(gR == 0)|base.B2i32(dE == 0) != 0 {
		goto b2
	}
	al = b0
b3:
	g1 = m.G1
	if g1 == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hb = m.G1
	if hb == 1 {
		j = ad
		k = i
		l = f
		n = af
		o = Q
		p = D
		q = d
		r = 5
		goto a
	}
	aV = dG
	goto ap
bY:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 16
	gM = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(aT)))
	gO = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	bX = gN
	bY = gO
	bZ = gP
	b0 = gQ
	goto bZ
b5:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = dF
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bX
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = b0
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 16
	dG = 0
	goto s
b0:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	dE = gY
	goto b1
b2:
	dF = 0
	m.StepsLeft = b - 1
	gZ = Fn5665(m, dF, 20506, 16)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		goto b5
	}
	al = gZ
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(al+12))) = bZ
	*(*int32)(unsafe.Add(a, uint32(al+8))) = bY
	*(*int32)(unsafe.Add(a, uint32(al+4))) = bX
	dG = al
	goto s
aq:
	aW = 0
	hd = m.G1
	if hd == 2 {
		goto b6
	}
	b1 = f
	aX = D
	b2 = aW
	am = 4188
	b3 = aV
	dH = aW
b7:
	ho = m.G1
	if ho == 2 {
		goto b8
	}
	b4 = aW
b9:
	hv = m.G1
	if hv == 0 {
		goto ca
	}
	aY = b1
	b6 = b2
	an = dH
cb:
	hx = m.G1
	if aY != 0 {
		goto cc
	}
	dI = 1
cd:
	b7 = 0
	hy = m.G1
	if base.B2i32(hy == b7)|base.B2i32(b4 == b7) != 0 {
		goto ce
	}
	dJ = b7
cf:
	if dJ != 0 {
		goto cg
	}
	b8 = b6
ch:
	hB = m.G1
	if hB == 0 {
		goto ci
	}
	b9 = aY
	ca = aX
cj:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(b4 == 1) != 0 {
		goto ck
	}
	dN = am
cl:
	hF = m.G1
	if hF == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hP = m.G1
	if hP == 1 {
		j = aV
		k = i
		l = f
		n = af
		o = Q
		p = D
		q = d
		r = 6
		goto a
	}
	cb = dS
	goto ar
b6:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 24
	hh = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(ag)))
	hj = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	hm = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	hn = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	b1 = hi
	aX = hj
	b2 = hk
	am = hl
	b3 = hm
	dH = hn
	goto b7
u:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = dR
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = dO
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = b3
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = an
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 24
	dS = 0
	goto t
b8:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 4
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	b4 = hu
	goto b9
ca:
	hw = m.G0
	X = hw - 32
	m.G0 = X
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = b5
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = b2
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = b1
	aY = base.B2i32(am == b5)
	b6 = b5
	an = X
	goto cb
cc:
	dI = hx
	goto cd
ce:
	dJ = dI
	goto cf
cg:
	dK = 0
	m.StepsLeft = b - 1
	hz = Fn8127(m, am, b3, dK, -1)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		dO = aY
		dP = aX
		dQ = b6
		dR = dK
		goto u
	}
	b8 = hz
	goto ch
ci:
	dL = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(an)+28)) = dL
	b9 = an + 8
	ca = dL
	goto cj
ck:
	m.StepsLeft = b - 1
	hD = Fn11122(m, 5071, b9, b8, ca)
	a = m.M
	b = m.StepsLeft
	dM = 1
	hE = m.G1
	if hE == dM {
		dO = b9
		dP = ca
		dQ = b8
		dR = dM
		goto u
	}
	dN = hD
	goto cl
cm:
	m.G0 = an + 32
	dS = dN
	goto t
at:
	cc = -1
	E = base.B2i32(c == 2)
	goto au
av:
	if E != 0 {
		F = cc
		u = E
		goto n
	}
	cd = base.B2i32(e&c&1 == 0)
	goto aw
ax:
	if cd != 0 {
		goto v
	}
	hU = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if hU&1 != 0 {
		goto v
	}
	dU = base.B2i32(c <= e)
	if c <= e {
		ef = dU
		eg = E
		goto aT
	}
	I = dU
	J = E
	K = f
	B = 2
	L = c
	N = g
	O = d
	goto c
v:
	aZ = base.B2i32(c == 0)
	goto ay
az:
	if aZ != 0 {
		w = aZ
		v = E
		goto b
	}
	dV = c & 3
	if dV != 0 {
		w = dV
		v = E
		goto b
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = hW&31 - 4
	goto aA
aB:
	switch ao {
	case 0:
		d3 = ao
		S = E
		goto aF
	case 1:
	default:
		w = ao
		v = E
		goto b
	}
	if c == 0 {
		goto w
	}
	if c&3 != 0 {
		goto w
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c+4)))
	z = hY
g:
	dY = *(*int32)(unsafe.Add(a, _consts[1]))
	h2 = base.B2i32(z != dY)
	if z != dY {
		w = z
		v = h2
		goto b
	}
	h3 = base.B2i32(e == 0)
	if e == 0 {
		w = z
		v = h3
		goto b
	}
	dZ = e & 3
	if dZ != 0 {
		w = z
		v = dZ
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(e)))
	h4 = base.B2i32(d0&31 != 5)
	if d0&31 != 5 {
		w = z
		v = h4
		goto b
	}
	if e == 0 {
		goto x
	}
	if e&3 != 0 {
		goto x
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	R = h5
h:
	h9 = base.B2i32(R != z)
	if R != z {
		w = h9
		v = R
		goto b
	}
	ia = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	ce = ia & 4
	if ce != 0 {
		w = ce
		v = R
		goto b
	}
	cf = ce
	a0 = R
	goto aC
w:
	switch c {
	case 0:
		dX = 28518452
		goto cn
	default:
	case 2:
		goto co
	case 6:
		goto cp
	}
	if c&1 != 0 {
		goto cq
	}
	dW = 28520028
cr:
	dX = dW
cn:
	h1 = *(*int32)(unsafe.Add(a, uint32(dX)))
	z = h1
	goto g
cp:
	h0 = *(*int32)(unsafe.Add(a, _consts[63]))
	z = h0
	goto g
co:
	hZ = *(*int32)(unsafe.Add(a, _consts[64]))
	z = hZ
	goto g
cq:
	dW = 28518380
	goto cr
x:
	switch e {
	case 0:
		d2 = 28518452
		goto cs
	default:
	case 2:
		goto ct
	case 6:
		goto cu
	}
	if e&1 != 0 {
		goto cv
	}
	d1 = 28520028
cw:
	d2 = d1
cs:
	h8 = *(*int32)(unsafe.Add(a, uint32(d2)))
	R = h8
	goto h
cu:
	h7 = *(*int32)(unsafe.Add(a, _consts[63]))
	R = h7
	goto h
ct:
	h6 = *(*int32)(unsafe.Add(a, _consts[64]))
	R = h6
	goto h
cv:
	d1 = 28518380
	goto cw
aD:
	m.StepsLeft = b - 1
	ic = Fn9698(m, c, e)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		j = cf
		k = a0
		l = f
		n = e
		o = c
		p = g
		q = d
		r = 7
		goto a
	}
	cg = ic
	goto aE
aG:
	ih = base.B2i32(e == 0)
	if e == 0 {
		w = ih
		v = S
		goto b
	}
	d4 = e & 3
	if d4 != 0 {
		w = d4
		v = S
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(e)))
	ii = base.B2i32(d5&31 != 4)
	if d5&31 != 4 {
		w = ii
		v = S
		goto b
	}
	ij = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	ch = ij & 2
	if ch != 0 {
		w = ch
		v = S
		goto b
	}
	ci = ch
	goto aH
aI:
	cj = 0
	il = m.G1
	if il == 2 {
		goto cx
	}
	ap = c
	a2 = e
	ck = cj
	cl = cj
cy:
	iu = m.G1
	if iu == 2 {
		goto cz
	}
	a3 = cj
cA:
	iB = m.G1
	d6 = 0
	if base.B2i32(iB == d6)|base.B2i32(a3 == d6) != 0 {
		goto cB
	}
	Y = ck
cC:
	iE = m.G1
	if iE != 0 {
		goto cD
	}
	a4 = base.B2i32(Y == 2)
cE:
	iF = m.G1
	if iF == 0 {
		goto cF
	}
	cm = ap
cG:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(a3 == 1) != 0 {
		goto cH
	}
	cn = cm
cI:
	iJ = m.G1
	if iJ == 0 {
		goto cJ
	}
	co = cn
cK:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(a3 == 2) != 0 {
		goto cL
	}
cM:
	iM = m.G1
	if iM == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iW = m.G1
	if iW == 1 {
		j = ci
		k = S
		l = f
		n = e
		o = c
		p = g
		q = d
		r = 8
		goto a
	}
	cu = ct
	goto aJ
cx:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 16
	ip = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(ip)))
	iq = *(*int32)(unsafe.Add(a, uint32(a1)))
	ir = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	is = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	it = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	ap = iq
	a2 = it
	ck = ir
	cl = is
	goto cy
j:
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = cs
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 4
	iS = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cp
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = cr
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 16
	ct = 0
	goto i
cz:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	a3 = iA
	goto cA
cB:
	m.StepsLeft = b - 1
	iC = Fn7483(m, ap, a2)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		cp = ap
		cq = ck
		cr = cl
		cs = 0
		goto j
	}
	Y = iC
	goto cC
cD:
	a4 = cl
	goto cE
cF:
	if a4 != 0 {
		co = ap
		goto cK
	}
	d7 = 0
	d8 = base.B2i32(Y&1 == d7)
	if d8 != d7 {
		cm = d8
		goto cG
	}
	ct = Y >> 1
	goto i
cH:
	m.StepsLeft = b - 1
	iH = Fn7484(m, Y)
	a = m.M
	b = m.StepsLeft
	d9 = 1
	iI = m.G1
	if iI == d9 {
		cp = cm
		cq = Y
		cr = a4
		cs = d9
		goto j
	}
	cn = iH
	goto cI
cJ:
	ct = cn
	goto i
cL:
	m.StepsLeft = b - 1
	Fn4518(m, co, a2, 25240472)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		cp = co
		cq = Y
		cr = a4
		cs = 2
		goto j
	}
	goto cM
cN:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	a6 = w
	goto aL
aM:
	i0 = m.G1
	if i0 == 2 {
		goto cO
	}
	a8 = c
	cv = 135
	cw = 1
	cx = a6
cP:
	i9 = m.G1
	ja = m.G1
	if ja == 2 {
		goto cQ
	}
	ea = 0
cR:
	if base.B2i32(i9 == 0)|base.B2i32(ea == 0) != 0 {
		goto cS
	}
	ec = a8
cT:
	jj = m.G1
	if jj == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	jt = m.G1
	if jt == 1 {
		j = a6
		k = v
		l = f
		n = e
		o = c
		p = g
		q = d
		r = 9
		goto a
	}
	ba = ed
	goto aN
cO:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 16
	i4 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(a7)))
	i6 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	i8 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a8 = i5
	cv = i6
	cw = i7
	cx = i8
	goto cP
cV:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = 0
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	jp = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = cx
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 16
	ed = 0
	goto y
cQ:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 4
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	ea = jg
	goto cR
cS:
	eb = 1
	m.StepsLeft = b - 1
	jh = Fn10948(m, a8, cv, cw, cx, eb)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == eb {
		goto cV
	}
	ec = jh
	goto cT
cU:
	ed = ec
	goto y
aO:
	jv = *(*int32)(unsafe.Add(a, uint32(U)+12))
	bb = jv
	goto aP
aQ:
	m.StepsLeft = b - 1
	jx = Fn4251(m, ba, c, bb)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		j = ba
		k = bb
		l = f
		n = e
		o = c
		p = g
		q = d
		r = 10
		goto a
	}
	ee = jx
	goto aR
aS:
	if ai <= 0 {
		F = ai
		u = aq
		goto n
	}
	I = ai
	J = aq
	K = f
	B = 2
	L = c
	N = g
	O = d
	goto c
aU:
	eh = -1
	goto aV
aW:
	ei = ef
	goto aX
aY:
	if d == 0 {
		goto cW
	}
	y = *(*int32)(unsafe.Add(a, uint32(U)+12))
	jD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 <= jD {
		I = F
		J = u
		K = f
		B = y
		L = c
		N = g
		O = d
		goto c
	}
	G = y & 1
	if G == 0 {
		goto cX
	}
cY:
	if F == 0 {
		goto cZ
	}
	if c == 2 {
		goto z
	}
	if c&1 != 0 {
		goto z
	}
	jF = base.B2i32(c == 0)
	if c == 0 {
		bF = jF
		aC = u
		aD = G
		aE = y
		aF = c
		aG = g
		aH = d
		goto f
	}
	ej = c & 2
	if ej != 0 {
		bF = ej
		aC = u
		aD = G
		aE = y
		aF = c
		aG = g
		aH = d
		goto f
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)))
	jG = base.B2i32(ek&31 != 10)
	if ek&31 != 10 {
		bF = jG
		aC = u
		aD = G
		aE = y
		aF = c
		aG = g
		aH = d
		goto f
	}
z:
	bc = base.B2i32(G == 0)
	cy = G
	bd = y
	goto aZ
cW:
	jC = *(*int32)(unsafe.Add(a, uint32(U)+12))
	I = F
	J = u
	K = f
	B = jC
	L = c
	N = g
	O = d
	goto c
cX:
	if y == 0 {
		bD = F
		aw = u
		ax = G
		ay = y
		az = c
		aA = g
		aB = d
		goto e
	}
	if y&2 != 0 {
		bD = F
		aw = u
		ax = G
		ay = y
		az = c
		aA = g
		aB = d
		goto e
	}
	jE = *(*int32)(unsafe.Add(a, uint32(y)))
	if jE&31 != 10 {
		bD = F
		aw = u
		ax = G
		ay = y
		az = c
		aA = g
		aB = d
		goto e
	}
	goto cY
cZ:
	I = F
	J = u
	K = G
	B = 2
	L = c
	N = g
	O = d
	goto c
a0:
	if bc != 0 {
		cF = bc
		cG = cy
		bk = bd
		goto a4
	}
	el = 1
	be = bd >> (uint(el) % 32)
	em = be - el
	en = base.B2i32(be < -1073741823)
	if en != 0 {
		bf = en
		bg = be
		bh = em
		goto a1
	}
	eo = 1
	ep = em << (uint(eo) % 32)
	I = ep
	J = u
	K = be
	B = ep | eo
	L = c
	N = g
	O = d
	goto c
a2:
	cz = 0
	jJ = m.G1
	if jJ == 2 {
		goto c0
	}
	ar = bh
	eq = cz
	er = cz
c1:
	jR = m.G1
	if jR == 2 {
		goto c2
	}
	es = cz
c3:
	jY = m.G1
	if jY == 0 {
		goto c4
	}
	bi = eq
	bj = er
c5:
	j0 = m.G1
	eu = 0
	if base.B2i32(j0 == eu)|base.B2i32(es == eu) != 0 {
		goto c6
	}
	Z = bi
c7:
	j3 = m.G1
	if j3 == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ke = m.G1
	if ke == 1 {
		j = bf
		k = u
		l = bg
		n = bh
		o = c
		p = g
		q = d
		r = 11
		goto a
	}
	cE = ey
	goto a3
c0:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 12
	jN = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(jN)))
	jO = *(*int32)(unsafe.Add(a, uint32(cA)))
	jP = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	ar = jO
	eq = jP
	er = jQ
	goto c1
c9:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = 0
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 4
	ka = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = ar
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = bj
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 12
	ey = 0
	goto A
c2:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 4
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	es = jX
	goto c3
c4:
	et = ar >> 31
	jZ = *(*int32)(unsafe.Add(a, _consts[23]))
	bi = jZ
	bj = et ^ ar - et
	goto c5
c6:
	cB = 1
	m.StepsLeft = b - 1
	j1 = Fn4236(m, bi, cB, cB)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == cB {
		goto c9
	}
	Z = j1
	goto c7
c8:
	cC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cC&16384 != 0 {
		goto da
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = bj
	ew = cC
	ex = 1
db:
	*(*int32)(unsafe.Add(a, uint32(Z+12))) = ex
	if ar < 0 {
		goto dc
	}
dd:
	ey = Z
	goto A
da:
	ev = cC&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(Z))) = ev
	ew = ev
	ex = bj
	goto db
dc:
	*(*int32)(unsafe.Add(a, uint32(Z))) = ew & -8193
	goto dd
a5:
	cH = 0
	kh = m.G1
	if kh == 2 {
		goto de
	}
	aj = bk
	aa = 3
	ez = cH
	eA = cH
df:
	kq = m.G1
	if kq == 2 {
		goto dg
	}
	as = cH
dh:
	kx = m.G1
	if kx == 0 {
		goto di
	}
	A = ez
	bm = eA
dj:
	kz = m.G1
	if bm != 0 {
		goto dk
	}
	eC = 1
dl:
	if eC != 0 {
		goto dm
	}
	H = aj
dn:
	kE = m.G1
	if kE != 0 {
		goto do
	}
	at = base.B2i32(H == 0)
dp:
	kF = m.G1
	if kF == 0 {
		goto dq
	}
dr:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(as == 1) != 0 {
		goto ds
	}
	cJ = H
dt:
	kK = m.G1
	if kK == 0 {
		cK = cJ
		goto B
	}
	au = cJ
k:
	kL = m.G1
	if kL == 0 {
		goto du
	}
	bn = au
	bo = aa
dv:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(as == 2) != 0 {
		goto dw
	}
dx:
	kO = m.G1
	if kO == 0 {
		goto dy
	}
	bp = bn
dz:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(as == 3) != 0 {
		goto dA
	}
	eH = bp
dB:
	cK = eH
B:
	kU = m.G1
	if kU == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	k4 = m.G1
	if k4 == 1 {
		j = cF
		k = u
		l = cG
		n = bk
		o = c
		p = g
		q = d
		r = 12
		goto a
	}
	eJ = eI
	goto a6
de:
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk - 16
	kl = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(kl)))
	km = *(*int32)(unsafe.Add(a, uint32(bl)))
	kn = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	ko = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	kp = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	aj = km
	aa = kp
	ez = kn
	eA = ko
	goto df
d:
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = bt
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + 4
	k0 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bq
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = bs
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 16
	eI = 0
	goto C
dg:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 4
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	as = kw
	goto dh
di:
	ky = m.G0
	eB = ky - 16
	m.G0 = eB
	A = eB
	bm = base.B2i32(aj&1 == 0)
	goto dj
dk:
	eC = kz
	goto dl
dm:
	kA = m.G1
	eD = 0
	if base.B2i32(kA == eD)|base.B2i32(as == eD) != 0 {
		goto dD
	}
	cI = aj
dE:
	kD = m.G1
	if kD == 0 {
		cK = cI
		goto B
	}
	H = cI
	goto dn
dD:
	m.StepsLeft = b - 1
	kB = Fn7503(m, aj, aa)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		bq = aj
		br = aa
		bs = bm
		bt = 0
		goto d
	}
	cI = kB
	goto dE
do:
	at = bm
	goto dp
dq:
	if at != 0 {
		au = H
		goto k
	}
	if H&2 != 0 {
		au = H
		goto k
	}
	kG = *(*int32)(unsafe.Add(a, uint32(H)))
	if kG&31 != 10 {
		au = H
		goto k
	}
	goto dr
ds:
	m.StepsLeft = b - 1
	kI = Fn4315(m, H, aa)
	a = m.M
	b = m.StepsLeft
	eE = 1
	kJ = m.G1
	if kJ == eE {
		bq = H
		br = aa
		bs = at
		bt = eE
		goto d
	}
	cJ = kI
	goto dt
du:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aa
	bn = A + 12
	bo = A + 8
	goto dv
dw:
	eF = 1
	m.StepsLeft = b - 1
	Fn7463(m, bn, bo, eF)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == eF {
		bq = bn
		br = bo
		bs = at
		bt = 2
		goto d
	}
	goto dx
dy:
	kP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bp = kQ
	goto dz
dA:
	eG = 1
	m.StepsLeft = b - 1
	kS = Fn10915(m, bp, 45, eG, A)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == eG {
		bq = bp
		br = bo
		bs = at
		bt = 3
		goto d
	}
	eH = kS
	goto dB
dC:
	m.G0 = A + 16
	eI = cK
	goto C
a7:
	m.G0 = U + 16
	m.StepsLeft = b
	return B
a9:
	k7 = *(*int32)(unsafe.Add(a, _consts[59]))
	bv = k7
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn5099(m, bv, 25282443, 0)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		j = bv
		k = cL
		l = cM
		n = cN
		o = cO
		p = cP
		q = cQ
		r = 13
		goto a
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	eL = 1
	lc = m.G1
	if lc == 2 {
		goto dF
	}
	bC = av
	cS = eL
	cT = eL
dG:
	lk = m.G1
	if lk == 2 {
		goto dH
	}
	cU = 0
dI:
	lr = m.G1
	eM = 0
	if base.B2i32(lr == eM)|base.B2i32(cU == eM) != 0 {
		goto dJ
	}
	cV = bC
dK:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(cU == 1) != 0 {
		goto dL
	}
dM:
	lw = m.G1
	if lw == 0 {
		goto dN
	}
dO:
	lG = m.G1
	if lG == 1 {
		j = av
		k = bw
		l = bx
		n = by
		o = bz
		p = bA
		q = bB
		r = 14
		goto a
	}
	goto bf
dF:
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf - 12
	lg = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(lg)))
	lh = *(*int32)(unsafe.Add(a, uint32(cR)))
	li = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	bC = lh
	cS = li
	cT = lj
	goto dG
D:
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = eP
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 4
	lC = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = eO
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = cT
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 12
	goto dO
dH:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 4
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	cU = lq
	goto dI
dJ:
	m.StepsLeft = b - 1
	ls = Fn10881(m, bC, cS, cT)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		eO = bC
		eP = 0
		goto D
	}
	cV = ls
	goto dK
dL:
	m.StepsLeft = b - 1
	Fn5273(m, cV)
	a = m.M
	b = m.StepsLeft
	eN = 1
	lv = m.G1
	if lv == eN {
		eO = cV
		eP = eN
		goto D
	}
	goto dM
dN:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	lJ = *(*int32)(unsafe.Add(a, _consts[58]))
	bE = lJ
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn5099(m, bE, 25257954, 0)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		j = bE
		k = aw
		l = ax
		n = ay
		o = az
		p = aA
		q = aB
		r = 15
		goto a
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	lO = *(*int32)(unsafe.Add(a, _consts[58]))
	bG = lO
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn5099(m, bG, 25257798, 0)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		j = bG
		k = aC
		l = aD
		n = aE
		o = aF
		p = aG
		q = aH
		r = 16
		goto a
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	lT = *(*int32)(unsafe.Add(a, _consts[59]))
	c4 = lT
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn5099(m, c4, 25274254, 0)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		j = c4
		k = cY
		l = cZ
		n = c0
		o = c1
		p = c2
		q = c3
		r = 17
		goto a
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, eA, eB, eC, eD, eE, z, eF, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, i, as, h, cF, cG, aa, ab, ac, bl, at, eP, eQ, eR, eS, eT int32
	var eU, eV, f, eW, cH, au, c, ad, eX, cI, cJ, eY, eZ, e, e0, e1 int32
	var bm, e2, av, aw, e3, cK, cL, e4, ax, cM, e5, e6, bn, cN, e7, e8 int32
	var ay, az, ae, af, ag, g, e9, fa, cO, fb, F, fc, aA, fd, cP, cQ int32
	var fe, cR, cS, ff, cT, cU, fg, bo, G, bp, bq, ah, fh, fi, fj, d int32
	var fk, aB, aC, fl, cV, fm, fn, fo, X, cW, fp, cX, cY, aD, br, aE int32
	var j, fq, ai, aF, aj, fr, cZ, fs, ft, aG, fu, c0, c1, c2, O, bs int32
	var bt, B, fv, c3, ak, aH, fw, al, fx, fy, fz, c4, fA, bu, c5, bv int32
	var bw, fB, bx, aI, fC, by, bz, aJ, bA, bB, fD, c6, C, bC, bD, c7 int32
	var fE, aK, c8, bE, bF, aL, c9, aM, aN, aO, aP, fF, bG, fG, fH, fI int32
	var fJ, fK, da, fL, fM, H, db, fN, fO, fP, fQ, fR, fS, fT, bH, fU int32
	var fV, fW, fX, dc, aQ, dd, fY, de, fZ, df, f0, f1, f2, f3, dg, f4 int32
	var dh, f5, f6, f7, f8, f9, ga, di, gb, gc, gd, ge, gf, aR, aS, aT int32
	var D, gg, gh, dj, Y, aU, dk, dl, dm, dn, do, dp, dq, dr, gi, ds int32
	var bI, bJ, bK, bL, gj, bM, aV, aW, aX, gk, bN, gl, gm, gn, gp, gq int32
	var dt, gr, gs, I, du, gt, gu, gv, gw, gx, gy, gz, bO, gA, gB, gC int32
	var gD, dv, aY, dw, gE, dx, gF, dy, gG, gH, gI, gJ, dz, gK, dA, gL int32
	var gM, gN, gO, gP, gQ, dB, gR, gS, gT, gU, gV, gW, aZ, gX, bP, gY int32
	var gZ, g0, g1, g2, dC, g3, g4, am, dD, g5, g6, g7, g8, g9, ha, hb int32
	var bQ, hc, hd, dE, an, dF, he, hf, dG, hg, hh, hi, hj, bR, hk, dH int32
	var hl, hm, dI, dJ, hn, ho, hp, hq, hr, hs, dK, ht, hu, hv, hw, hx int32
	var dL, a0, bS, a1, hy, a2, hz, hA, hB, hC, hD, hE, dM, hF, hG, bT int32
	var a3, hH, hI, hJ, hK, hL, hM, hN, dN, hO, hP, dO, hQ, dP, hR, hS int32
	var hT, hU, hV, hW, hX, hY, dQ, hZ, h0, h1, h2, h3, a4, P, ao, x int32
	var Q, J, R, K, S, T, U, h4, bU, h5, h6, h7, h8, h9, dR, ia int32
	var ib, L, dS, ic, id, ie, ig, ih, ii, ij, bV, ik, il, im, in, dT int32
	var a5, dU, io, dV, ip, dW, iq, ir, is, it, dX, iu, dY, iv, iw, ix int32
	var iy, iz, iA, dZ, iB, iC, iD, iE, iF, iG, a6, iH, d0, iI, iJ, a7 int32
	var ap, iK, iL, iM, d1, iN, iO, a8, a9, iP, d2, iQ, iR, iS, iT, iU int32
	var bW, iV, iW, iX, ba, bb, d3, iY, iZ, i0, i1, i2, i3, i4, bX, i5 int32
	var i6, d4, aq, i7, d5, i8, i9, bY, ja, jb, bZ, jc, d6, jd, je, d7 int32
	var d8, d9, jf, jg, jh, ji, jj, jk, b0, jl, jm, jn, jo, jp, ea, b1 int32
	var b2, Z, b3, b4, b5, b6, b7, b8, b9, jq, jr, bc, js, jt, ju, ca int32
	var eb, cb, ar, cc, bd, cd, be, ce, cf, cg, jv, bf, ec, ed, ee, ef int32
	var eg, eh, ei, ej, ek, el, em, en, jw, ch, bg, ci, bh, cj, ck, cl int32
	var cm, cn, co, cp, jx, cq, cr, cs, ct, cu, bi, cv, bj, cw, cx, cy int32
	var jy, cz, jz, jA, jB, jC, jD, eo, jE, jF, N, ep, jG, jH, jI, jJ int32
	var jK, jL, jM, cA, jN, jO, jP, jQ, eq, bk, er, jR, es, jS, et, jT int32
	var jU, jV, jW, eu, jX, ev, jY, jZ, j0, j1, j2, j3, ew, j4, j5, j6 int32
	var j7, j8, j9, ka, kb, k, l, n, o, p, q, r, s, t, u, v int32
	var kc, kd, ke, kf, kg, kh, A, ki, kj, kk, ex int32
	var kl, V, km, y, ey, W, cB, cC, ez, cD, cE, w int64
	_, _, _, _, _ = fo, f3, gJ, it, jW
	E = 0
	eA = m.G1
	if eA == 2 {
		goto q
	}
	i = l0
	as = l1
	h = l2
	cF = E
	cG = E
	aa = E
	ab = E
	ac = E
	bl = E
	at = E
	V = 0
r:
	eP = m.G1
	if eP == 2 {
		goto s
	}
	f = E
t:
	eW = m.G1
	if eW == 0 {
		goto u
	}
	c = cF
	ad = cG
v:
	eX = m.G1
	cI = 0
	if base.B2i32(eX == cI)|base.B2i32(f == cI) != 0 {
		goto w
	}
	e = bl
x:
	e0 = m.G1
	if e0 == 0 {
		goto y
	}
	bm = as
z:
	e2 = m.G1
	if e2 == 0 {
		goto A
	}
	ay = bm
	az = ad
	ae = aa
	af = ab
	ag = ac
	g = at
B:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	F = ay
D:
	fc = m.G1
	if fc == 0 {
		goto E
	}
	aA = az
F:
	fd = m.G1
	if fd == 0 {
		goto G
	}
	bo = F
	G = aA
	bp = ae
	bq = af
	ah = ag
	y = V
H:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
	d = bp
J:
	fk = m.G1
	if fk == 0 {
		goto K
	}
	br = i
	aE = bo
	j = bq
L:
	fq = m.G1
	if fq == 0 {
		goto M
	}
	ai = br
	aF = aE
	aj = ah
N:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
	aG = aF
P:
	fu = m.G1
	if fu == 0 {
		goto Q
	}
	O = ai
	bs = aG
	bt = G
	B = aj
R:
	fv = m.G1
	if fv == 0 {
		goto S
	}
	ak = bs
	aH = bt
T:
	fw = m.G1
	if fw == 0 {
		goto U
	}
	al = aH
V:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 4) != 0 {
		goto W
	}
	c4 = ak
X:
	fA = m.G1
	if fA == 0 {
		goto Y
	}
	c5 = c4
Z:
	bv = c5
	bw = al
aa:
	fB = m.G1
	if fB == 0 {
		goto ab
	}
	bz = O
	aJ = bv
	bA = h
	bB = bw
ac:
	fD = m.G1
	if aJ != 0 {
		goto ad
	}
	c6 = 1
ae:
	if c6 != 0 {
		goto af
	}
	do = bz
	dp = aJ
	dq = bA
	dr = bB
ag:
	gi = m.G1
	if gi != 0 {
		goto ah
	}
	ds = j
ai:
	bI = do
	bJ = ds
	bK = dq
	bL = dr
aj:
	gj = m.G1
	if gj == 0 {
		goto ak
	}
	bM = bI
	aV = bJ
	aW = bK
	aX = bL
al:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(f == 6) != 0 {
		goto am
	}
an:
	gV = m.G1
	if gV == 0 {
		goto ao
	}
	aZ = bM
ap:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(f == 7) != 0 {
		goto aq
	}
ar:
	hx = m.G1
	if hx == 0 {
		goto as
	}
	dL = aZ
	a0 = aV
	bS = aW
	a1 = aX
at:
	hy = m.G1
	if hy == 0 {
		goto au
	}
	a2 = dL
av:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(f == 8) != 0 {
		goto aw
	}
ax:
	h3 = m.G1
	if h3 == 0 {
		goto ay
	}
	a4 = a2
	P = a0
	ao = bS
	x = c
	Q = a1
	J = d
	R = f
	K = j
	S = B
	T = e
	U = g
	W = y
i:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(R == 9) != 0 {
		goto az
	}
aA:
	iF = m.G1
	if iF == 0 {
		goto aB
	}
	a6 = a4
aC:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(R == 10) != 0 {
		goto aD
	}
aE:
	iJ = m.G1
	if iJ == 0 {
		goto aF
	}
	a7 = a6
	ap = ao
aG:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(R == 11) != 0 {
		goto aH
	}
	d1 = a7
aI:
	iN = m.G1
	if iN == 0 {
		goto aJ
	}
	a8 = d1
	a9 = P
aK:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(R == 12) != 0 {
		goto aL
	}
aM:
	jp = m.G1
	if jp == 0 {
		goto aN
	}
	ea = a8
	b1 = a9
	b2 = ap
	Z = x
	b3 = Q
	b4 = J
	b5 = R
	b6 = K
	b7 = S
	b8 = T
	b9 = U
	cB = W
aO:
	jq = m.G1
	if jq == 0 {
		goto aP
	}
	bc = ea
aQ:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(b5 == 13) != 0 {
		goto aR
	}
aS:
	ju = m.G1
	if ju == 0 {
		goto aT
	}
	ca = bc
	eb = b1
	cb = b2
	ar = Z
	cc = b3
	bd = b4
	cd = b5
	be = b6
	ce = b7
	cf = b8
	cg = b9
	cC = cB
aU:
	jv = m.G1
	if jv == 0 {
		goto aV
	}
	ec = eb
aW:
	ed = ca
	ee = ec
	ef = cb
	eg = ar
	eh = cc
	ei = bd
	ej = cd
	ek = be
	el = ce
	em = cf
	en = cg
	ez = cC
aX:
	jw = m.G1
	if jw != 0 {
	}
	ch = ed
	bg = ee
	ci = ef
	bh = eg
	cj = eh
	ck = ei
	cl = ej
	cm = ek
	cn = el
	co = em
	cp = en
	cD = ez
j:
	jx = m.G1
	if jx == 0 {
		goto aY
	}
	cq = ch
	cr = bg
	cs = ci
	ct = bh
	cu = cj
	bi = ck
	cv = cl
	bj = cm
	cw = cn
	cx = co
	cy = cp
	cE = cD
aZ:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(cv == 14) != 0 {
		goto a0
	}
a1:
	j8 = m.G1
	if j8 == 0 {
		goto a2
	}
a3:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(cv == 15) != 0 {
		goto a4
	}
a5:
	kb = m.G1
	if kb == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 48
	eE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(z)))
	eG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(z)+20))
	eK = *(*int32)(unsafe.Add(a, uint32(z)+24))
	eL = *(*int32)(unsafe.Add(a, uint32(z)+28))
	eM = *(*int32)(unsafe.Add(a, uint32(z)+32))
	eN = *(*int32)(unsafe.Add(a, uint32(z)+36))
	kl = *(*int64)(unsafe.Add(a, uint32(z)+40))
	eO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i = eF
	as = eO
	h = eG
	cF = eH
	cG = eI
	aa = eJ
	ab = eK
	ac = eL
	bl = eM
	at = eN
	V = kl
	goto r
a:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = v
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 4
	kh = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = u
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = w
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 48
	m.StepsLeft = b
	return 0
s:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	f = eV
	goto t
u:
	cH = m.G0
	au = cH - 176
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+172)) = i
	*(*int32)(unsafe.Add(a, uint32(au)+152)) = 0
	c = au
	ad = cH
	goto v
w:
	cJ = 1
	m.StepsLeft = b - 1
	eY = Fn8811(m, i, as, cJ)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == cJ {
		k = i
		l = as
		n = h
		o = c
		p = ad
		q = aa
		r = ab
		s = ac
		t = bl
		u = at
		w = V
		v = 0
		goto a
	}
	e = eY
	goto x
y:
	e1 = *(*int32)(unsafe.Add(a, uint32(i+80)))
	bm = base.B2i32(e != e1)
	goto z
A:
	if bm == 0 {
		goto a7
	}
	av = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if av == 0 {
		goto b
	}
	aw = av
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aw+68)))
	if e == e3 {
		goto a9
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cK != 0 {
		aw = cK
		goto a8
	}
b:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	ax = *(*int32)(unsafe.Add(a, uint32(e4+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = ax
	cM = ax + 16
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	if e5&32 != 0 {
		goto ba
	}
	bn = cM
bb:
	cN = c + 48
	base.MemoryFill(m, cN, int32(0), int32(90))
	e7 = *(*int32)(unsafe.Add(a, uint32(i+72)))
	e8 = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	ay = bn + e8
	az = bn
	ae = cN
	af = c + 152
	ag = e7
	g = av
	goto B
a7:
	ch = i
	bg = i + 20
	ci = h
	bh = c
	cj = ad
	ck = aa
	cl = f
	cm = ab
	cn = ac
	co = e
	cp = at
	cD = V
	goto j
a9:
	if h != 0 {
		goto b
	}
	cL = aw + 8
	if cL != 0 {
		ch = i
		bg = cL
		ci = h
		bh = c
		cj = ad
		ck = aa
		cl = f
		cm = ab
		cn = ac
		co = e
		cp = av
		cD = V
		goto j
	}
	goto b
ba:
	e6 = *(*int32)(unsafe.Add(a, uint32(cM)))
	bn = e6
	goto bb
C:
	m.StepsLeft = b - 1
	fa = Fn8812(m, az, ay, e, af, ae, ag)
	a = m.M
	b = m.StepsLeft
	cO = 1
	fb = m.G1
	if fb == cO {
		k = i
		l = ay
		n = h
		o = c
		p = az
		q = ae
		r = af
		s = ag
		t = e
		u = g
		w = V
		v = cO
		goto a
	}
	F = fa
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = F
	aA = base.B2i32(F == 2)
	goto F
G:
	if aA != 0 {
		ea = i
		b1 = F
		b2 = h
		Z = c
		b3 = aA
		b4 = ae
		b5 = f
		b6 = af
		b7 = ag
		b8 = e
		b9 = g
		cB = V
		goto aO
	}
	cP = F + 16
	cQ = i + 404
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	cR = 0
	cS = base.B2i32(fe&32 == cR)
	if cS == cR {
		goto bc
	}
	cT = cP
bd:
	km = *(*int64)(unsafe.Add(a, uint32(cQ)))
	cU = F + 12
	fg = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	bo = cU
	G = cT
	bp = cQ
	bq = cS
	ah = fg
	y = km
	goto H
bc:
	ff = *(*int32)(unsafe.Add(a, uint32(cP)))
	cT = ff
	goto bd
I:
	m.StepsLeft = b - 1
	fi = Fn5838(m, 408)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		k = i
		l = bo
		n = h
		o = c
		p = G
		q = bp
		r = bq
		s = ah
		t = e
		u = g
		w = y
		v = 2
		goto a
	}
	d = fi
	goto J
K:
	aB = d + 8
	aC = *(*int32)(unsafe.Add(a, uint32(i+72)))
	fl = *(*int32)(unsafe.Add(a, _consts[65]))
	cV = *(*int32)(unsafe.Add(a, _consts[66]))
	fm = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if fm == 0 {
		goto be
	}
bf:
	if aB == 0 {
		goto bg
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(aB))) = X
	*(*int32)(unsafe.Add(a, uint32(d+400))) = X
	*(*int32)(unsafe.Add(a, uint32(d+108))) = X
	*(*int32)(unsafe.Add(a, uint32(d+76))) = X
	*(*int32)(unsafe.Add(a, uint32(d+64))) = X
	if e == X {
		goto bh
	}
	cW = 384
	if aC&cW == cW {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d+68))) = e
	*(*int32)(unsafe.Add(a, uint32(d+84))) = 0
	*(*int32)(unsafe.Add(a, uint32(aB - -64))) = cV
	ey = 0
	*(*int64)(unsafe.Add(a, uint32(d+392))) = ey
	ex = 12
	*(*int32)(unsafe.Add(a, uint32(d+80))) = fl
	*(*int64)(unsafe.Add(a, uint32(d+ex))) = ey
	fp = *(*int32)(unsafe.Add(a, uint32(cV+ex)))
	cX = fp | aC
	if aC&64 != 0 {
		goto bj
	}
	cY = cX
bk:
	*(*int32)(unsafe.Add(a, uint32(d+60))) = cY
	aD = 0
c:
	br = aC
	aE = aD
	j = aB
	goto L
be:
	fn = 1
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(fn)
	m.StepsLeft = b - 1
	fo = Fn8986(m)
	a = m.M
	b = m.StepsLeft
	goto bf
bg:
	aD = -30
	goto c
bh:
	aD = -21
	goto c
bi:
	aD = -403
	goto c
bj:
	cY = cX & -9
	goto bk
M:
	if aE != 0 {
		a4 = br
		P = aE
		ao = h
		x = c
		Q = G
		J = d
		R = f
		K = j
		S = ah
		T = e
		U = g
		W = y
		goto i
	}
	ai = G + ah
	aF = c + 160
	aj = c + 44
	goto N
O:
	cZ = 0
	m.StepsLeft = b - 1
	fs = Fn8943(m, j, G, ai, aF, cZ, cZ, aj)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		k = ai
		l = aF
		n = h
		o = c
		p = G
		q = d
		r = j
		s = aj
		t = e
		u = g
		w = y
		v = 3
		goto a
	}
	aG = fs
	goto P
Q:
	if aG != 0 {
		a4 = ai
		P = aG
		ao = h
		x = c
		Q = G
		J = d
		R = f
		K = j
		S = aj
		T = e
		U = g
		W = y
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(d)+392)) = y
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+32)))
	O = c1
	bs = c0
	bt = c2
	B = base.B2i32(c0 != c2)
	goto R
S:
	if B != 0 {
		dL = O
		a0 = bs
		bS = h
		a1 = bt
		goto at
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ak = c3
	aH = base.B2i32(c3 == 0)
	goto T
U:
	if aH != 0 {
		bv = ak
		bw = aH
		goto aa
	}
	al = c + 40
	goto V
W:
	m.StepsLeft = b - 1
	fy = Fn5315(m, 4246, ak, al)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		k = O
		l = ak
		n = h
		o = c
		p = al
		q = d
		r = j
		s = B
		t = e
		u = g
		w = y
		v = 4
		goto a
	}
	c4 = fy
	goto X
Y:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bu != 0 {
		bM = O
		aV = bu
		aW = h
		aX = al
		goto al
	}
	c5 = bu
	goto Z
ab:
	if h != 0 {
		ca = O
		eb = bv
		cb = h
		ar = c
		cc = bw
		bd = d
		cd = f
		be = j
		ce = B
		cf = e
		cg = g
		cC = y
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	bx = O + 16
	aI = *(*int32)(unsafe.Add(a, uint32(bx)))
	fC = base.B2i32(g == aI)
	if g == aI {
		goto bl
	}
	by = aI
bm:
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	bz = aI
	aJ = fC
	bA = bx
	bB = by
	goto ac
bl:
	by = d
	goto bm
ad:
	c6 = fD
	goto ae
af:
	C = bz
	bC = aJ
	bD = bA
	c7 = bB
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = m.G1
	if fE == 0 {
		goto bo
	}
	aM = C
	aN = bC
	aO = bD
	aP = c7
bp:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(f == 5) != 0 {
		goto bq
	}
br:
	gf = m.G1
	if gf == 0 {
		goto bs
	}
	aR = aM
	aS = aN
	aT = aO
	D = aP
d:
	gg = m.G1
	if gg == 0 {
		goto bt
	}
	dl = aR
	dm = aS
	dn = aT
bu:
	do = dl
	dp = dm
	dq = dn
	dr = D
	goto ag
bo:
	if C == 0 {
		goto bv
	}
	aK = C
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aK+68)))
	bE = base.B2i32(e == c8)
	if e == c8 {
		goto bx
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bF != 0 {
		aK = bF
		goto bw
	}
	aR = C
	aS = bF
	aT = bE
	D = C
	goto d
bv:
	aR = C
	aS = bC
	aT = bD
	D = 0
	goto d
bx:
	aL = aK + 8
	c9 = base.B2i32(aL == 0)
	if aL == 0 {
		aR = c9
		aS = aL
		aT = bE
		D = C
		goto d
	}
	aM = c9
	aN = aL
	aO = bE
	aP = C
	goto bp
bq:
	bG = 0
	fG = m.G1
	if fG == 2 {
		goto by
	}
	H = j
	db = bG
bz:
	fN = m.G1
	if fN == 2 {
		goto bA
	}
	bH = bG
bB:
	fU = m.G1
	if fU == 0 {
		goto bC
	}
	aQ = db
	dd = bG
bD:
	fY = m.G1
	de = 0
	if dd&base.B2i32(fY == de) == de {
		goto bE
	}
bF:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(bH == 1) != 0 {
		goto bG
	}
e:
	ge = m.G1
	if ge == 1 {
		k = aM
		l = aN
		n = aO
		o = c
		p = aP
		q = d
		r = j
		s = B
		t = e
		u = g
		w = y
		v = 5
		goto a
	}
	goto br
by:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 8
	fK = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(da)))
	fM = *(*int32)(unsafe.Add(a, uint32(da)+4))
	H = fL
	db = fM
	goto bz
k:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = dh
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(di))) = H
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = aQ
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 8
	goto e
bA:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	bH = fT
	goto bB
bC:
	if H == 0 {
		goto e
	}
	fV = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn12770(m, fV)
	a = m.M
	b = m.StepsLeft
	fW = *(*int32)(unsafe.Add(a, uint32(H+100)))
	m.StepsLeft = b - 1
	Fn12770(m, fW)
	a = m.M
	b = m.StepsLeft
	fX = *(*int32)(unsafe.Add(a, uint32(H+56)))
	m.StepsLeft = b - 1
	Fn12770(m, fX)
	a = m.M
	b = m.StepsLeft
	dc = *(*int32)(unsafe.Add(a, uint32(H+392)))
	aQ = dc
	dd = base.B2i32(dc == 0)
	goto bD
bE:
	fZ = m.G1
	df = 0
	if base.B2i32(fZ == df)|base.B2i32(bH == df) != 0 {
		goto bH
	}
bI:
	f1 = m.G1
	if f1 == 0 {
		goto bJ
	}
bK:
	goto bF
bH:
	m.StepsLeft = b - 1
	Fn8938(m, aQ)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		dh = 0
		goto k
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn12770(m, aQ)
	a = m.M
	b = m.StepsLeft
	goto bK
bG:
	m.StepsLeft = b - 1
	f3 = Fn9054(m, H)
	a = m.M
	b = m.StepsLeft
	dg = 1
	f4 = m.G1
	if f4 == dg {
		dh = dg
		goto k
	}
	goto e
bs:
	m.StepsLeft = b - 1
	Fn5863(m, d, 408)
	a = m.M
	b = m.StepsLeft
	bI = aM
	bJ = aN
	bK = aO
	bL = aP
	goto aj
bt:
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	gh = *(*int32)(unsafe.Add(a, uint32(c)+172))
	dj = gh + 16
	Y = *(*int32)(unsafe.Add(a, uint32(dj)))
	if D == Y {
		goto bL
	}
	aU = Y
bM:
	*(*int32)(unsafe.Add(a, uint32(dj))) = aU
	dk = base.B2i32(Y != D)
	if Y != D {
		C = Y
		bC = dk
		bD = aU
		c7 = D
		goto bn
	}
	dl = Y
	dm = dk
	dn = aU
	goto bu
bL:
	aU = d
	goto bM
ah:
	ds = dp
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 156
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 148
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 172
	ed = bI
	ee = bJ
	ef = bK
	eg = c
	eh = bL
	ei = d
	ej = f
	ek = j
	el = B
	em = e
	en = g
	ez = y
	goto aX
am:
	bN = 0
	gl = m.G1
	if gl == 2 {
		goto bN
	}
	I = j
	du = bN
bO:
	gt = m.G1
	if gt == 2 {
		goto bP
	}
	bO = bN
bQ:
	gA = m.G1
	if gA == 0 {
		goto bR
	}
	aY = du
	dw = bN
bS:
	gE = m.G1
	dx = 0
	if dw&base.B2i32(gE == dx) == dx {
		goto bT
	}
bU:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(bO == 1) != 0 {
		goto bV
	}
f:
	gU = m.G1
	if gU == 1 {
		k = bM
		l = aV
		n = aW
		o = c
		p = aX
		q = d
		r = j
		s = B
		t = e
		u = g
		w = y
		v = 6
		goto a
	}
	goto an
bN:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 8
	gq = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(dt)))
	gs = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	I = gr
	du = gs
	goto bO
l:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = dA
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = I
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = aY
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 8
	goto f
bP:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	bO = gz
	goto bQ
bR:
	if I == 0 {
		goto f
	}
	gB = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn12770(m, gB)
	a = m.M
	b = m.StepsLeft
	gC = *(*int32)(unsafe.Add(a, uint32(I+100)))
	m.StepsLeft = b - 1
	Fn12770(m, gC)
	a = m.M
	b = m.StepsLeft
	gD = *(*int32)(unsafe.Add(a, uint32(I+56)))
	m.StepsLeft = b - 1
	Fn12770(m, gD)
	a = m.M
	b = m.StepsLeft
	dv = *(*int32)(unsafe.Add(a, uint32(I+392)))
	aY = dv
	dw = base.B2i32(dv == 0)
	goto bS
bT:
	gF = m.G1
	dy = 0
	if base.B2i32(gF == dy)|base.B2i32(bO == dy) != 0 {
		goto bW
	}
bX:
	gH = m.G1
	if gH == 0 {
		goto bY
	}
bZ:
	goto bU
bW:
	m.StepsLeft = b - 1
	Fn8938(m, aY)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		dA = 0
		goto l
	}
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn12770(m, aY)
	a = m.M
	b = m.StepsLeft
	goto bZ
bV:
	m.StepsLeft = b - 1
	gJ = Fn9054(m, I)
	a = m.M
	b = m.StepsLeft
	dz = 1
	gK = m.G1
	if gK == dz {
		dA = dz
		goto l
	}
	goto f
ao:
	m.StepsLeft = b - 1
	Fn5863(m, d, 408)
	a = m.M
	b = m.StepsLeft
	gW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aZ = gW
	goto ap
aq:
	bP = 0
	gY = m.G1
	if gY == 2 {
		goto b0
	}
	am = aZ
	dD = bP
b1:
	g5 = m.G1
	if g5 == 2 {
		goto b2
	}
	bQ = bP
b3:
	hc = m.G1
	if hc == 0 {
		goto b4
	}
	an = dD
	dF = bP
b5:
	he = m.G1
	if he == 0 {
		goto b6
	}
b7:
	hf = m.G1
	dG = 0
	if base.B2i32(hf == dG)|base.B2i32(bQ == dG) != 0 {
		goto b8
	}
b9:
	hh = m.G1
	if hh == 0 {
		goto ca
	}
cb:
	hi = m.G1
	if hi == 0 {
		goto cc
	}
	bR = an
cd:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(bQ == 1) != 0 {
		goto ce
	}
cf:
	hm = m.G1
	if hm == 0 {
		goto cg
	}
ch:
	hw = m.G1
	if hw == 1 {
		k = aZ
		l = aV
		n = aW
		o = c
		p = aX
		q = d
		r = j
		s = B
		t = e
		u = g
		w = y
		v = 7
		goto a
	}
	goto ar
b0:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 8
	g2 = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(dC)))
	g4 = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	am = g3
	dD = g4
	goto b1
m:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = dJ
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = am
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = dI
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 8
	goto ch
b2:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	bQ = hb
	goto b3
b4:
	hd = m.G0
	dE = hd - 16
	m.G0 = dE
	an = dE
	dF = base.B2i32(4294967287 < uint32(am-9))
	goto b5
b6:
	if dF != 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn5129(m, 25296024, an)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		dI = an
		dJ = 0
		goto m
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	m.StepsLeft = b - 1
	hj = Fn5283(m)
	a = m.M
	b = m.StepsLeft
	bR = hj
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn5308(m, bR, am)
	a = m.M
	b = m.StepsLeft
	dH = 1
	hl = m.G1
	if hl == dH {
		dI = bR
		dJ = dH
		goto m
	}
	goto cf
cg:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a0
	a2 = c + 16
	goto av
aw:
	hA = m.G1
	if hA == 2 {
		goto ci
	}
	bT = 25296833
	a3 = a2
cj:
	hH = m.G1
	if hH == 2 {
		goto ck
	}
	dN = 0
cl:
	hO = m.G1
	if hO == 0 {
		goto cm
	}
cn:
	hQ = m.G1
	dP = 0
	if base.B2i32(hQ == dP)|base.B2i32(dN == dP) != 0 {
		goto co
	}
cp:
	hS = m.G1
	if hS == 0 {
		goto cq
	}
cr:
	h2 = m.G1
	if h2 == 1 {
		k = a2
		l = a0
		n = bS
		o = c
		p = a1
		q = d
		r = j
		s = B
		t = e
		u = g
		w = y
		v = 8
		goto a
	}
	goto ax
ci:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 8
	hE = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(dM)))
	hG = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	bT = hF
	a3 = hG
	goto cj
cs:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = 0
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bT
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = a3
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 8
	goto cr
ck:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	dN = hN
	goto cl
cm:
	hP = m.G0
	dO = hP - 16
	m.G0 = dO
	*(*int32)(unsafe.Add(a, uint32(dO)+12)) = a3
	goto cn
co:
	m.StepsLeft = b - 1
	Fn5127(m, bT, a3)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		goto cs
	}
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	bU = 0
	h5 = m.G1
	if h5 == 2 {
		goto ct
	}
	L = K
	dS = bU
cu:
	ic = m.G1
	if ic == 2 {
		goto cv
	}
	bV = bU
cw:
	ik = m.G1
	if ik == 0 {
		goto cx
	}
	a5 = dS
	dU = bU
cy:
	io = m.G1
	dV = 0
	if dU&base.B2i32(io == dV) == dV {
		goto cz
	}
cA:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(bV == 1) != 0 {
		goto cB
	}
g:
	iE = m.G1
	if iE == 1 {
		k = a4
		l = P
		n = ao
		o = x
		p = Q
		q = J
		r = K
		s = S
		t = T
		u = U
		w = W
		v = 9
		goto a
	}
	goto aA
ct:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 8
	h9 = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(h9)))
	ia = *(*int32)(unsafe.Add(a, uint32(dR)))
	ib = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	L = ia
	dS = ib
	goto cu
n:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = dY
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = L
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = a5
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 8
	goto g
cv:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 4
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	bV = ij
	goto cw
cx:
	if L == 0 {
		goto g
	}
	il = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn12770(m, il)
	a = m.M
	b = m.StepsLeft
	im = *(*int32)(unsafe.Add(a, uint32(L+100)))
	m.StepsLeft = b - 1
	Fn12770(m, im)
	a = m.M
	b = m.StepsLeft
	in = *(*int32)(unsafe.Add(a, uint32(L+56)))
	m.StepsLeft = b - 1
	Fn12770(m, in)
	a = m.M
	b = m.StepsLeft
	dT = *(*int32)(unsafe.Add(a, uint32(L+392)))
	a5 = dT
	dU = base.B2i32(dT == 0)
	goto cy
cz:
	ip = m.G1
	dW = 0
	if base.B2i32(ip == dW)|base.B2i32(bV == dW) != 0 {
		goto cC
	}
cD:
	ir = m.G1
	if ir == 0 {
		goto cE
	}
cF:
	goto cA
cC:
	m.StepsLeft = b - 1
	Fn8938(m, a5)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		dY = 0
		goto n
	}
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn12770(m, a5)
	a = m.M
	b = m.StepsLeft
	goto cF
cB:
	m.StepsLeft = b - 1
	it = Fn9054(m, L)
	a = m.M
	b = m.StepsLeft
	dX = 1
	iu = m.G1
	if iu == dX {
		dY = dX
		goto n
	}
	goto g
aB:
	m.StepsLeft = b - 1
	Fn5863(m, J, 408)
	a = m.M
	b = m.StepsLeft
	iG = *(*int32)(unsafe.Add(a, uint32(x)+44))
	a6 = iG
	goto aC
aD:
	d0 = 0
	m.StepsLeft = b - 1
	Fn8814(m, a6, d0, d0)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		k = a6
		l = P
		n = ao
		o = x
		p = Q
		q = J
		r = K
		s = S
		t = T
		u = U
		w = W
		v = 10
		goto a
	}
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = x + 160
	a7 = x + 48
	ap = x + 32
	goto aG
aH:
	m.StepsLeft = b - 1
	iL = Fn9027(m, a7, P, ap)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		k = a7
		l = P
		n = ap
		o = x
		p = Q
		q = J
		r = K
		s = S
		t = T
		u = U
		w = W
		v = 11
		goto a
	}
	d1 = iL
	goto aI
aJ:
	iO = *(*int32)(unsafe.Add(a, uint32(x)+172))
	a8 = x + 48
	a9 = iO
	goto aK
aL:
	d2 = 0
	iQ = m.G1
	if iQ == 2 {
		goto cG
	}
	ba = a8
	bb = a9
	d3 = d2
cH:
	iY = m.G1
	if iY == 2 {
		goto cI
	}
	bX = d2
cJ:
	i5 = m.G1
	if i5 == 0 {
		goto cK
	}
	aq = d3
cL:
	i7 = m.G1
	d5 = 0
	if base.B2i32(i7 == d5)|base.B2i32(bX == d5) != 0 {
		goto cM
	}
	bY = bb
cN:
	ja = m.G1
	if ja == 0 {
		goto cO
	}
	bZ = ba
cP:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(bX == 1) != 0 {
		goto cQ
	}
cR:
	je = m.G1
	if je == 0 {
		goto cS
	}
cT:
	jo = m.G1
	if jo == 1 {
		k = a8
		l = a9
		n = ap
		o = x
		p = Q
		q = J
		r = K
		s = S
		t = T
		u = U
		w = W
		v = 12
		goto a
	}
	goto aM
cG:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 12
	iU = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = *(*int32)(unsafe.Add(a, uint32(bW)))
	iW = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	iX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	ba = iV
	bb = iX
	d3 = iW
	goto cH
o:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = d9
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 4
	jk = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = d7
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = aq
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 12
	goto cT
cI:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 4
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	bX = i4
	goto cJ
cK:
	i6 = m.G0
	d4 = i6 - 16
	m.G0 = d4
	aq = d4
	goto cL
cM:
	m.StepsLeft = b - 1
	i8 = Fn8819(m, bb)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		d7 = ba
		d8 = bb
		d9 = 0
		goto o
	}
	bY = i8
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ba
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bY
	jb = *(*int32)(unsafe.Add(a, _consts[68]))
	bZ = jb
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn5099(m, bZ, 25387576, aq)
	a = m.M
	b = m.StepsLeft
	d6 = 1
	jd = m.G1
	if jd == d6 {
		d7 = bZ
		d8 = bY
		d9 = d6
		goto o
	}
	goto cR
cS:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(Z))) = Z + 48
	jr = *(*int32)(unsafe.Add(a, _consts[2]))
	bc = jr
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5099(m, bc, 25207887, Z)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		k = bc
		l = b1
		n = b2
		o = Z
		p = b3
		q = b4
		r = b6
		s = b7
		t = b8
		u = b9
		w = cB
		v = 13
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.StepsLeft = b - 1
	bf = Fn12768(m, 400)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		cq = ca
		cr = bf
		cs = cb
		ct = ar
		cu = cc
		bi = bd
		cv = cd
		bj = be
		cw = ce
		cx = cf
		cy = cg
		cE = cC
		goto aZ
	}
	base.MemoryCopy(m, bf, be, int32(400))
	m.StepsLeft = b - 1
	Fn5863(m, bd, 408)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+40)) = ar + 156
	ec = bf
	goto aW
aY:
	m.G0 = bh + 176
	m.StepsLeft = b
	return bg
a0:
	cz = 0
	jz = m.G1
	if jz == 2 {
		goto cU
	}
	N = bj
	ep = cz
cV:
	jG = m.G1
	if jG == 2 {
		goto cW
	}
	cA = cz
cX:
	jN = m.G1
	if jN == 0 {
		goto cY
	}
	bk = ep
	er = cz
cZ:
	jR = m.G1
	es = 0
	if er&base.B2i32(jR == es) == es {
		goto c0
	}
c1:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(cA == 1) != 0 {
		goto c2
	}
h:
	j7 = m.G1
	if j7 == 1 {
		k = cq
		l = cr
		n = cs
		o = ct
		p = cu
		q = bi
		r = bj
		s = cw
		t = cx
		u = cy
		w = cE
		v = 14
		goto a
	}
	goto a1
cU:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 8
	jD = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(jD)))
	jE = *(*int32)(unsafe.Add(a, uint32(eo)))
	jF = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	N = jE
	ep = jF
	goto cV
p:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = ev
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	j3 = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = N
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = bk
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 8
	goto h
cW:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 4
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	cA = jM
	goto cX
cY:
	if N == 0 {
		goto h
	}
	jO = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn12770(m, jO)
	a = m.M
	b = m.StepsLeft
	jP = *(*int32)(unsafe.Add(a, uint32(N+100)))
	m.StepsLeft = b - 1
	Fn12770(m, jP)
	a = m.M
	b = m.StepsLeft
	jQ = *(*int32)(unsafe.Add(a, uint32(N+56)))
	m.StepsLeft = b - 1
	Fn12770(m, jQ)
	a = m.M
	b = m.StepsLeft
	eq = *(*int32)(unsafe.Add(a, uint32(N+392)))
	bk = eq
	er = base.B2i32(eq == 0)
	goto cZ
c0:
	jS = m.G1
	et = 0
	if base.B2i32(jS == et)|base.B2i32(cA == et) != 0 {
		goto c3
	}
c4:
	jU = m.G1
	if jU == 0 {
		goto c5
	}
c6:
	goto c1
c3:
	m.StepsLeft = b - 1
	Fn8938(m, bk)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		ev = 0
		goto p
	}
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn12770(m, bk)
	a = m.M
	b = m.StepsLeft
	goto c6
c2:
	m.StepsLeft = b - 1
	jW = Fn9054(m, N)
	a = m.M
	b = m.StepsLeft
	eu = 1
	jX = m.G1
	if jX == eu {
		ev = eu
		goto p
	}
	goto h
a2:
	m.StepsLeft = b - 1
	Fn5863(m, bi, 408)
	a = m.M
	b = m.StepsLeft
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5650(m)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		k = cq
		l = cr
		n = cs
		o = ct
		p = cu
		q = bi
		r = bj
		s = cw
		t = cx
		u = cy
		w = cE
		v = 15
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, cC, cD, cE, cF, cG, e, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, x, y, l, n, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, cU, cV, cW, cX, cY, cZ, c0, bf, c1, bg, c2, bh, c3, s, bi int32
	var g, j, c4, h, bj, bk, bl, am, an, c5, bm, bn, ao, ap, c6, aq int32
	var bo, bp, bq, c7, br, bs, bt, N, O, o, P, ar, as, bu, bv, bw int32
	var at, c8, Q, au, z, R, av, aw, bx, by, bz, ax, c9, S, ay, T int32
	var U, az, aA, V, aB, bA, aC, bB, A, p, W, c, B, aD, X, aE int32
	var Y, Z, da, bC, C, db, bD, bE, dc, dd, de, bF, bG, bH, bI, df int32
	var aF, dg, dh, di, bJ, bK, dj, bL, t, dk, dl, dm, dn, do, q, dp int32
	var dq, dr, ds, dt, du, dv, k, aa, D, bM, bN, bO, bP, dw, dx, dy int32
	var dz, dA, dB, dC, aG, dD, dE, aH, dF, dG, dH, aI, E, aJ, aK, dI int32
	var bQ, dJ, dK, dL, dM, dN, aL, aM, aN, dO, bR, dP, dQ, bS, bT, bU int32
	var bV, dR, dS, dT, dU, dV, dW, r, dX, dY, dZ, d0, d1, bW, ab, u int32
	var bX, ac, bY, aO, bZ, b0, aP, d2, b1, b2, d3, b3, d4, b4, b5, b6 int32
	var b7, aQ, ad, b8, ae, aR, d5, af, aS, F, aT, d6, b9, ca, cb, ag int32
	var d7, cc, aU, aV, aW, cd, d8, ce, G, H, I, d9, v, ah, w, ai int32
	var cf, cg, J, ch, K, ea, ci, aj, L, eb, cj, ck, cl, ak, ec, cm int32
	var aX, aY, cn, co, cp, ed, aZ, ee, cq, cr, cs, al, ef, ct, a0, a1 int32
	var cu, cv, eg, a2, eh, cw, cx, a3, a4, ei, a5, cy, cz, cA, ej, cB int32
	var d, ek, el, em, en, eo, ep, eq, f, er, es, et int32
	_, _ = c8, c9
	i = 0
	cC = m.G1
	if cC == 2 {
		goto i
	}
	x = l0
	y = l1
	l = l2
	n = l3
	a6 = i
	a7 = i
	a8 = i
	a9 = i
	ba = i
	bb = i
	bc = i
	bd = i
	be = i
j:
	cU = m.G1
	if cU == 2 {
		goto k
	}
	bf = i
l:
	c1 = m.G1
	if c1 == 0 {
		goto m
	}
	s = a6
	bi = a7
	g = bc
	j = be
n:
	c4 = m.G1
	if c4 == 0 {
		goto o
	}
	A = x
	p = l
	W = n
	c = s
	B = bi
	aD = a8
	X = a9
	aE = ba
	Y = bb
	Z = bd
p:
	da = m.G1
	if da == 0 {
		goto q
	}
	bC = l4
	C = X
r:
	db = m.G1
	if db == 0 {
		goto s
	}
t:
	dj = m.G1
	bL = 0
	if base.B2i32(dj == bL)|base.B2i32(bf == bL) != 0 {
		goto u
	}
b:
	d1 = m.G1
	if d1 == 0 {
		goto v
	}
	b3 = C
w:
	d4 = m.G1
	if d4 != 0 {
		goto x
	}
	b4 = 3
	b5 = 4
	b6 = p<<(uint(b4)%32) | b5
	b7 = A<<(uint(b4)%32) | b5
y:
	aQ = b3
	ad = g
	b8 = b6
	ae = j
	aR = b7
z:
	d5 = m.G1
	if d5 == 0 {
		goto A
	}
	ce = aQ
B:
	G = ce
	H = ad
	I = ae
c:
	d9 = m.G1
	if d9 == 0 {
		goto C
	}
	cB = G
D:
	d = cB
a:
	ek = m.G1
	if ek == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 52
	cG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+48))
	x = cH
	y = cI
	l = cJ
	n = cK
	a6 = cL
	a7 = cM
	a8 = cN
	a9 = cO
	ba = cT
	bb = cP
	bc = cQ
	bd = cR
	be = cS
	goto j
F:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = 0
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aE
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 52
	m.StepsLeft = b
	return 0
k:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	bf = c0
	goto l
m:
	if uint32(l) < uint32(n) {
		goto G
	}
	bg = n
H:
	c2 = base.B2i32(uint32(n) < uint32(l))
	if uint32(n) < uint32(l) {
		goto I
	}
	bh = n
J:
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	s = c3
	bi = c2
	g = bg
	j = bh
	goto n
G:
	bg = l
	goto H
I:
	bh = l
	goto J
o:
	if s == 0 {
		goto K
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	O = N + 4
	o = *(*int32)(unsafe.Add(a, uint32(N)))
	P = 0
	if g == P {
		z = P
		goto d
	}
	if o == 0 {
		z = P
		goto d
	}
	ar = o
	as = P
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = ar + as
	bv = 1
	bw = int32(uint32(bu) >> (uint(bv) % 32))
	at = *(*int32)(unsafe.Add(a, uint32(O+(bu<<2|4))))
	c8 = base.B2i32(uint32(at) < uint32(g-1))
	if uint32(at) < uint32(g-1) {
		goto M
	}
	Q = as
N:
	if uint32(at) < uint32(g-1) {
		goto O
	}
	au = bw
P:
	if uint32(Q) < uint32(au) {
		ar = au
		as = Q
		goto L
	}
	z = Q
d:
	if j == -1 {
		goto Q
	}
	R = z
R:
	if uint32(o) <= uint32(R) {
		T = R
		U = z
		az = s
		aA = O
		V = o
		aB = N
		goto e
	}
	av = o
	aw = R
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = av + aw
	by = 1
	bz = int32(uint32(bx) >> (uint(by) % 32))
	ax = *(*int32)(unsafe.Add(a, uint32(bx&1073741822<<2+O)))
	c9 = base.B2i32(uint32(j+1) < uint32(ax))
	if uint32(j+1) < uint32(ax) {
		goto T
	}
	S = bz + by
U:
	if uint32(j+1) < uint32(ax) {
		goto V
	}
	ay = av
W:
	if uint32(S) < uint32(ay) {
		av = ay
		aw = S
		goto S
	}
	T = S
	U = z
	az = s
	aA = O
	V = o
	aB = N
e:
	bA = U + 1
	aC = bA - T
	bB = V + aC
	if 10000 < bB {
		d = -205
		goto a
	}
	A = bA
	p = T
	W = U
	c = az
	B = aA
	aD = aC
	X = base.B2i32(aC == 1)
	aE = bB
	Y = V
	Z = aB
	goto p
K:
	m.StepsLeft = b - 1
	h = Fn12768(m, 12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	if h == 0 {
		d = -5
		goto a
	}
	bj = 20
	m.StepsLeft = b - 1
	bk = Fn12767(m, bj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto X
	}
	am = -5
Y:
	if am != 0 {
		d = am
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if 4 <= uint32(an) {
		goto Z
	}
	bm = 1
	if uint32(an) <= uint32(bm) {
		goto aa
	}
	bn = an
ab:
	ao = bn
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = ao << 1
	if uint32(ao) < 2 {
		ao = ap
		goto ac
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	aq = Fn12773(m, c6, ap)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		d = -5
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	*(*int32)(unsafe.Add(a, uint32(h+8))) = ap
	bo = aq
ad:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	bq = h + 4
	c7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(c7) <= 3 {
		goto ae
	}
af:
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = 0
	T = bt
	U = bp
	az = br
	aA = bs + 4
	V = bt
	aB = bs
	goto e
X:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(h+4))) = bl
	*(*int32)(unsafe.Add(a, uint32(h+8))) = bj
	am = bl
	goto Y
Z:
	c5 = *(*int32)(unsafe.Add(a, uint32(h)))
	bo = c5
	goto ad
aa:
	bn = bm
	goto ab
ae:
	*(*int32)(unsafe.Add(a, uint32(bq))) = 4
	goto af
M:
	Q = bw + bv
	goto N
O:
	au = ar
	goto P
Q:
	R = o
	goto R
T:
	S = aw
	goto U
V:
	ay = bz
	goto W
q:
	if X != 0 {
		b3 = X
		goto w
	}
	bC = base.B2i32(l4 == 0)
	C = W << 3
	goto r
s:
	if bC != 0 {
		goto b
	}
	bD = B + C
	bE = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	if uint32(bE) < uint32(g) {
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bD)))
	if base.B2i32(uint32(j) < uint32(bE))&base.B2i32(uint32(g) < uint32(dc)) != 0 {
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, _consts[69]))
	if dd == 4323 {
		goto b
	}
	de = m.G0
	bF = *(*int32)(unsafe.Add(a, _consts[31]))
	if bF != 0 {
		aF = bF
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(de-16)+12)) = bG
	bH = 0
	bI = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	if bI == bH {
		aF = bH
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	aF = df
f:
	dg = *(*int32)(unsafe.Add(a, uint32(aF+312)))
	if dg&-3 == 0 {
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(y+12)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh+11))))
	if di&4 == 0 {
		goto b
	}
	bJ = y + 116
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bK&67108864 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK | 67108864
	goto t
u:
	t = 0
	dk = m.G1
	if dk == 2 {
		goto ag
	}
	k = y
	aa = 25274961
	D = t
	bM = t
	bN = t
	bO = t
	bP = t
ah:
	dw = m.G1
	if dw == 2 {
		goto ai
	}
	aG = t
aj:
	dD = m.G1
	if dD == 0 {
		goto ak
	}
	aI = bM
	E = bN
	aJ = bO
	aK = bP
al:
	dI = m.G1
	bQ = 0
	if base.B2i32(dI == bQ)|base.B2i32(aG == bQ) != 0 {
		goto am
	}
an:
	dK = m.G1
	if dK == 0 {
		goto ao
	}
	aL = k
	aM = aa
	aN = D
ap:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(aG == 1) != 0 {
		goto aq
	}
ar:
	dQ = m.G1
	if dQ == 0 {
		goto as
	}
g:
	d0 = m.G1
	if d0 == 1 {
		goto F
	}
	goto b
ag:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 28
	do = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(q)))
	dq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(q)+16))
	du = *(*int32)(unsafe.Add(a, uint32(q)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(q)+24))
	k = dp
	aa = dq
	D = dr
	bM = dv
	bN = ds
	bO = dt
	bP = du
	goto ah
h:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bV
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bS
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aI
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 28
	goto g
ai:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	aG = dC
	goto aj
ak:
	dE = m.G0
	aH = dE - 272
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+268)) = D
	dF = *(*int32)(unsafe.Add(a, uint32(k+32)))
	dG = *(*int32)(unsafe.Add(a, uint32(k+8)))
	dH = *(*int32)(unsafe.Add(a, uint32(k+36)))
	aI = dH
	E = aH
	aJ = dG
	aK = dF
	goto al
am:
	m.StepsLeft = b - 1
	Fn9028(m, E, 256, aJ, aK, aI, aa, D)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		bS = k
		bT = aa
		bU = D
		bV = 0
		goto h
	}
	goto an
ao:
	dL = *(*int32)(unsafe.Add(a, uint32(k+128)))
	dM = *(*int32)(unsafe.Add(a, uint32(k+120)))
	dN = *(*int32)(unsafe.Add(a, uint32(k+124)))
	aL = dN
	aM = dL
	aN = dM
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn8793(m, aM, aN, aL, E)
	a = m.M
	b = m.StepsLeft
	bR = 1
	dP = m.G1
	if dP == bR {
		bS = aL
		bT = aM
		bU = aN
		bV = bR
		goto h
	}
	goto ar
as:
	m.G0 = E + 272
	goto g
v:
	bW = *(*int32)(unsafe.Add(a, uint32(B+C)))
	if uint32(g) < uint32(bW) {
		goto at
	}
	ab = bW
au:
	u = p << 3
	bX = *(*int32)(unsafe.Add(a, uint32(Z+u)))
	if uint32(bX) < uint32(j) {
		goto av
	}
	ac = bX
aw:
	if A == p {
		G = u
		H = ab
		I = ac
		goto c
	}
	bY = 4
	aO = u | bY
	bZ = A << 3
	b0 = bZ | bY
	if 0 < aD {
		aQ = u
		ad = ab
		b8 = aO
		ae = ac
		aR = b0
		goto z
	}
	aP = c + 4
	d2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	b1 = d2 - aO
	if b1 != 0 {
		goto ax
	}
ay:
	d3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = d3 + (bZ - u)
	G = u
	H = ab
	I = ac
	goto c
at:
	ab = g
	goto au
av:
	ac = j
	goto aw
ax:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, b2+b0, b2+aO, b1)
	goto ay
x:
	b6 = Z
	b7 = B
	goto y
A:
	if uint32(Y) <= uint32(p) {
		G = aQ
		H = ad
		I = ae
		goto c
	}
	af = -5
	aS = (Y - p) << 3
	F = aS + aR
	if F < 0 {
		d = af
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if uint32(F) <= uint32(aT) {
		goto az
	}
	b9 = 1
	if uint32(aT) <= uint32(b9) {
		goto aA
	}
	ca = aT
aB:
	cb = ca
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = cb << 1
	if uint32(ag) < uint32(F) {
		cb = ag
		goto aC
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	cc = 2147483647
	if uint32(cc) <= uint32(ag) {
		goto aD
	}
	aU = ag
aE:
	m.StepsLeft = b - 1
	aV = Fn12773(m, d7, aU)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		d = af
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aU
	aW = aV
aF:
	if aS != 0 {
		goto aG
	}
aH:
	cd = c + 4
	d8 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if uint32(F) <= uint32(d8) {
		G = af
		H = ad
		I = ae
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = F
	ce = af
	goto B
az:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = d6
	goto aF
aA:
	ca = b9
	goto aB
aD:
	aU = cc
	goto aE
aG:
	base.MemoryCopy(m, aW+aR, aW+b8, aS)
	goto aH
C:
	v = -5
	ah = W << 3
	w = ah + 12
	if w < 0 {
		d = v
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+8)))
	cf = 1
	if uint32(cf) < uint32(ai) {
		goto aI
	}
	cg = cf
aJ:
	J = cg
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(J) < uint32(w) {
		J = J << 1
		goto aK
	}
	ch = 2147483647
	if uint32(ch) <= uint32(J) {
		goto aL
	}
	K = J
aM:
	if K != ai {
		goto aN
	}
	aj = ai
aO:
	if ah < -8 {
		d = v
		goto a
	}
	L = ah + 8
	if uint32(L) <= uint32(aj) {
		goto aP
	}
	cj = 1
	if uint32(aj) <= uint32(cj) {
		goto aQ
	}
	ck = aj
aR:
	cl = ck
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = cl << 1
	if uint32(ak) < uint32(L) {
		cl = ak
		goto aS
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = 2147483647
	if uint32(cm) <= uint32(ak) {
		goto aT
	}
	aX = ak
aU:
	m.StepsLeft = b - 1
	aY = Fn12773(m, ec, aX)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		d = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aX
	cn = aY
aV:
	co = 4
	*(*int32)(unsafe.Add(a, uint32(cn+ah+co))) = H
	cp = c + co
	ed = *(*int32)(unsafe.Add(a, uint32(cp)))
	if uint32(ed) < uint32(L) {
		goto aW
	}
aX:
	aZ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if uint32(w) <= uint32(aZ) {
		goto aY
	}
	cq = 1
	if uint32(aZ) <= uint32(cq) {
		goto aZ
	}
	cr = aZ
a0:
	cs = cr
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = cs << 1
	if uint32(al) < uint32(w) {
		cs = al
		goto a1
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	ct = 2147483647
	if uint32(ct) <= uint32(al) {
		goto a2
	}
	a0 = al
a3:
	m.StepsLeft = b - 1
	a1 = Fn12773(m, ef, a0)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		d = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = a0
	cu = a1
a4:
	*(*int32)(unsafe.Add(a, uint32(L+cu))) = I
	cv = c + 4
	eg = *(*int32)(unsafe.Add(a, uint32(cv)))
	if uint32(eg) < uint32(w) {
		goto a5
	}
a6:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 4 <= uint32(a2) {
		goto a7
	}
	cw = 1
	if uint32(a2) <= uint32(cw) {
		goto a8
	}
	cx = a2
a9:
	a3 = cx
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = a3 << 1
	if uint32(a3) < 2 {
		a3 = a4
		goto ba
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	a5 = Fn12773(m, ei, a4)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		d = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	*(*int32)(unsafe.Add(a, uint32(c+8))) = a4
	cy = a5
bb:
	*(*int32)(unsafe.Add(a, uint32(cy))) = aE
	cz = 0
	cA = c + 4
	ej = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 3 < uint32(ej) {
		d = cz
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = 4
	cB = cz
	goto D
aI:
	cg = ai
	goto aJ
aL:
	K = ch
	goto aM
aN:
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ci = Fn12773(m, ea, K)
	a = m.M
	b = m.StepsLeft
	if ci == 0 {
		d = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	*(*int32)(unsafe.Add(a, uint32(c+8))) = K
	aj = K
	goto aO
aP:
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	cn = eb
	goto aV
aQ:
	ck = cj
	goto aR
aT:
	aX = cm
	goto aU
aW:
	*(*int32)(unsafe.Add(a, uint32(cp))) = L
	goto aX
aY:
	ee = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = ee
	goto a4
aZ:
	cr = cq
	goto a0
a2:
	a0 = ct
	goto a3
a5:
	*(*int32)(unsafe.Add(a, uint32(cv))) = w
	goto a6
a7:
	eh = *(*int32)(unsafe.Add(a, uint32(c)))
	cy = eh
	goto bb
a8:
	cx = cw
	goto a9
E:
	m.StepsLeft = b
	return d
}
func Fn9416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, e7, e8, e9, fa, fb, J, fc, fd, fe, ff, fg, fh, K, L, cD int32
	var a5, p, cE, fi, fj, fk, fl, fm, fn, fo, g, fp, fq, cF, ag, q int32
	var fr, a6, ah, ai, fs, T, cG, ft, aj, ak, a7, a8, fu, cH, fv, fw int32
	var a9, ba, cI, bb, fx, al, fy, cJ, bc, fz, fA, cK, am, an, cL, d int32
	var fB, ao, fC, bd, cM, fD, ap, aq, be, bf, fE, fF, fG, ar, as, v int32
	var fH, U, fI, at, fJ, cN, fK, fL, fM, fN, fO, fP, fQ, cO, fR, fS int32
	var fT, fU, fV, fW, fX, cP, fY, fZ, au, f0, cQ, cR, f1, f2, cS, f3 int32
	var f4, f5, f6, f7, f8, cT, f9, ga, gb, gc, gd, cU, ge, bg, gf, cV int32
	var bh, gg, cW, cX, e, bi, gh, cY, gi, gj, gk, gl, gm, gn, gp, x int32
	var gq, gr, gs, gt, gu, gv, gw, cZ, gx, c0, gy, gz, gA, c1, gB, gC int32
	var c2, c3, gD, gE, gF, gG, gH, gI, c4, gJ, gK, gL, gM, gN, c5, gO int32
	var av, gP, aw, gQ, bj, gR, c6, c7, c8, ax, V, gS, bk, gT, gU, c9 int32
	var ay, gV, bl, da, gW, gX, bm, db, gY, gZ, bn, dc, g0, g1, dd, az int32
	var g2, bo, A, bp, g3, aA, bq, br, bs, g4, g5, g6, bt, aB, aC, aD int32
	var g7, aE, g8, bu, g9, ha, hb, hc, hd, de, he, hf, aF, df, hg, hh int32
	var hi, hj, hk, hl, hm, dg, hn, dh, B, di, ho, hp, hq, dj, hr, hs int32
	var bv, ht, dk, hu, hv, hw, hx, hy, hz, hA, dl, hB, hC, hD, dm, hE int32
	var dn, hF, y, do, hG, hH, f, W, bw, X, hI, hJ, dp, hK, dq, hL int32
	var hM, hN, hO, hP, dr, ds, aG, dt, du, dv, dw, hQ, C, N, O, dx int32
	var dy, dz, dA, c, o, t, r, hR, hS, hT, bx, dB, dC, aH, hU, dD int32
	var hV, by, bz, dE, dF, dG, hW, dH, hX, hY, dI, hZ, bA, bB, h0, h1 int32
	var h2, h3, h4, h5, h6, h7, aI, h8, h9, ia, ib, ic, id, ie, ig, dJ int32
	var bC, ih, ii, dK, ij, ik, il, im, in, io, dL, ip, iq, ir, is, it int32
	var dM, iu, P, iv, dN, iw, bD, ix, iy, iz, iA, iB, bE, iC, iD, iE int32
	var Q, bF, bG, iF, iG, iH, iI, iJ, iK, iL, aJ, iM, dO, iN, iO, Y int32
	var iP, iQ, dP, iR, aK, iS, iT, dQ, dR, iU, iV, iW, bH, bI, bJ, iX int32
	var iY, iZ, i0, i1, i2, bK, i3, i4, i5, dS, i6, aL, i7, dT, aM, i8 int32
	var i9, ja, jb, jc, Z, jd, je, jf, jg, jh, aa, aN, dU, dV, dW, ji int32
	var jj, jk, jl, jm, jn, jo, aO, jp, jq, z, jr, ab, bL, bM, js, dX int32
	var jt, ju, bN, jv, jw, ac, aP, jx, jy, dY, jz, bO, jA, jB, jC, dZ int32
	var jD, bP, bQ, bR, jE, jF, jG, jH, jI, jJ, ad, jK, jL, jM, d0, jN int32
	var d1, s, w, jO, d2, d3, jP, ae, d4, d5, d6, jQ, u, D, E, F int32
	var jR, jS, d7, d8, jT, d9, jU, jV, jW, jX, jY, bS, jZ, j0, j1, aQ int32
	var bT, ea, j2, j3, j4, j5, j6, j7, j8, eb, j9, ka, bU, kb, ec, ed int32
	var kc, kd, ee, ke, kf, kg, kh, ki, kj, kk, bV, kl, km, kn, ef, ko int32
	var bW, kp, aR, kq, eg, kr, eh, ks, kt, ku, kv, kw, bX, kx, ky, kz int32
	var aS, bY, ei, kA, kB, kC, kD, kE, kF, kG, ej, kH, kI, bZ, kJ, ek int32
	var el, kK, kL, em, kM, kN, kO, kP, kQ, kR, kS, b0, kT, kU, kV, en int32
	var kW, b1, kX, eo, kY, ep, eq, aT, b2, kZ, er, k0, k1, k2, k3, k4 int32
	var b3, k5, k6, k7, aU, b4, es, k8, k9, la, lb, lc, ld, le, et, lf int32
	var lg, b5, lh, eu, ev, li, lj, ew, lk, ll, lm, ln, lo, lp, lq, b6 int32
	var lr, ls, lt, ex, lu, b7, lv, b8, b9, lw, ey, lx, ly, lz, lA, lB int32
	var ca, lC, lD, lE, aV, cb, ez, lF, lG, lH, lI, lJ, lK, lL, eA, lM int32
	var lN, cc, lO, eB, eC, lP, lQ, eD, lR, lS, lT, lU, lV, lW, lX, cd int32
	var lY, lZ, l3, eE, l4, eF, R, G, l5, aW, ce, cf, cg, ch, l6, eG int32
	var l7, l8, l9, ma, mb, ci, mc, md, me, aX, cj, ck, mf, mg, mh, mi int32
	var mj, mk, ml, cl, mm, eH, mn, mo, cm, mp, eI, mq, mr, eJ, eK, ms int32
	var mt, mu, mv, mw, mx, cn, my, mz, mA, mB, mC, aY, co, cp, cq, cr int32
	var mD, aZ, mE, mF, mG, eL, cs, ct, a0, cu, mH, mI, a1, mJ, cv, mK int32
	var mL, mM, mN, mO, eM, mP, mQ, H, eN, mR, mS, mT, mU, mV, mW, mX int32
	var cw, mY, mZ, eO, I, eP, m0, eQ, cx, m1, eR, m2, m3, cy, m4, a2 int32
	var m5, a3, m6, m7, eS, m8, eT, eU, m9, eV, eW, na, nb, nc, nd, ne int32
	var nf, eX, ng, nh, ni, eY, nj, cz, nk, nl, nm, nn, no, np, eZ, nq int32
	var nr, a4, cA, ns, nt, nu, nv, nw, nx, ny, cB, nz, e0, nA, nB, cC int32
	var nC, e1, nD, nE, e2, e3, nF, nG, nH, nI, nJ, nK, e4, nL, nM, nN int32
	var nO, nP, h, i, j, k, l, n, nQ, nR, nS, nT, nU, nV, S, nW int32
	var nX, nY int32
	var e5, e6, nZ, n0 int64
	af = 0
	e7 = m.G1
	if e7 == 2 {
		goto I
	}
	K = l0
	L = l1
	cD = l2
	a5 = af
	p = af
	cE = af
J:
	fi = m.G1
	if fi == 2 {
		goto K
	}
	g = af
L:
	fp = m.G1
	if fp == 0 {
		goto M
	}
	ag = cD
	q = cE
N:
	fr = m.G1
	if fr == 0 {
		goto O
	}
	ah = ag
	ai = a5
P:
	fs = m.G1
	if fs == 0 {
		goto Q
	}
	aj = K
	ak = L
	a7 = ah
	a8 = ai
R:
	fu = m.G1
	cH = 0
	if base.B2i32(fu == cH)|base.B2i32(g == cH) != 0 {
		goto S
	}
T:
	fw = m.G1
	if fw == 0 {
		goto U
	}
	a9 = aj
	ba = ak
	cI = a7
	bb = a8
V:
	fx = m.G1
	if fx != 0 {
		goto W
	}
	al = q + 44
X:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(g == 1) != 0 {
		goto Y
	}
	cK = bb
Z:
	am = a9
	an = ba
	cL = al
	d = cK
aa:
	fB = m.G1
	if fB != 0 {
		goto ab
	}
	ao = base.B2i32(26 < uint32(d))
ac:
	fC = m.G1
	if fC == 0 {
		goto ad
	}
	aq = am
	be = an
	bf = ao
ae:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 2) != 0 {
		goto af
	}
ag:
	fG = m.G1
	if fG == 0 {
		goto ah
	}
	ar = aq
	as = be
	v = bf
k:
	fH = m.G1
	if fH != 0 {
		goto ai
	}
	U = base.B2i32(ar != 1)
aj:
	fI = m.G1
	if fI == 0 {
		goto ak
	}
	at = as
al:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(g == 3) != 0 {
		goto am
	}
	bg = U
an:
	gf = m.G1
	if gf == 0 {
		c = bg
		o = at
		t = v
		r = p
		goto b
	}
	cV = bg
	bh = at
ao:
	gg = m.G1
	if gg == 0 {
		goto ap
	}
	e = cV
	bi = bh
aq:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(g == 4) != 0 {
		goto ar
	}
	av = bi
as:
	gP = m.G1
	if gP == 0 {
		goto at
	}
	aw = av
au:
	gQ = m.G1
	if gQ == 0 {
		goto av
	}
	aA = e
	bq = aw
	br = v
	bs = p
aw:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(g == 5) != 0 {
		goto ax
	}
ay:
	g6 = m.G1
	if g6 == 0 {
		goto az
	}
	bt = aA
	aB = bq
	aC = br
	aD = bs
l:
	g7 = m.G1
	if g7 != 0 {
		goto aA
	}
	aE = q + 44
aB:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(g == 6) != 0 {
		goto aC
	}
	dn = aE
aD:
	hF = m.G1
	if hF == 0 {
		goto aE
	}
	dx = dn
	dy = aB
	dz = aC
	dA = aD
aF:
	c = dx
	o = dy
	t = dz
	r = dA
b:
	hR = m.G1
	if hR == 0 {
		goto aG
	}
	aH = t
aH:
	hU = m.G1
	if hU == 0 {
		goto aI
	}
	bB = aH
aJ:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(g == 7) != 0 {
		goto aK
	}
	P = bB
aL:
	iv = m.G1
	if P != 0 {
		goto aM
	}
	dN = 1
aN:
	if dN == 0 {
		s = c
		w = P
		goto c
	}
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(g == 8) != 0 {
		goto aO
	}
	aL = c
aP:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(g == 9) != 0 {
		goto aQ
	}
	d1 = aL
aR:
	s = d1
	w = P
c:
	jO = m.G1
	if jO == 0 {
		goto aS
	}
	u = o
	D = w
	E = d
	F = r
aT:
	jR = m.G1
	jS = m.G1
	if jS != 0 {
		goto aU
	}
	switch E {
	case 0, 6:
		goto aV
	default:
		R = u
		G = E
	case 10:
		b8 = u
		b9 = E
		goto m
	}
e:
	l5 = m.G1
	if l5 == 0 {
		goto aW
	}
	aW = s
	ce = R
	cf = D
	cg = G
	ch = F
aX:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(g == 14) != 0 {
		goto aY
	}
aZ:
	mC = m.G1
	if mC == 0 {
		goto a0
	}
	aY = aW
	co = ce
	cp = cf
	cq = cg
	cr = ch
a1:
	mD = m.G1
	if mD == 0 {
		goto a2
	}
	aZ = co
a3:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(g == 15) != 0 {
		goto a4
	}
a5:
	mG = m.G1
	if mG == 0 {
		goto a6
	}
	eL = aY
	cs = aZ
	ct = cp
	a0 = cq
	cu = cr
a7:
	mH = m.G1
	if mH == 0 {
		goto a8
	}
	a1 = eL
a9:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(g == 16) != 0 {
		goto ba
	}
	cz = cs
bb:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(g == 17) != 0 {
		goto bc
	}
bd:
	nP = m.G1
	if nP == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 24
	fb = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(J)))
	fd = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(J)+20))
	fh = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = fc
	L = fh
	cD = fd
	a5 = fe
	p = ff
	cE = fg
	goto J
a:
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = n
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU + 4
	nV = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(S))) = h
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = q
	nW = m.G2
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nY + 24
	m.StepsLeft = b
	return 0
K:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	g = fo
	goto L
M:
	fq = m.G0
	cF = fq - 48
	m.G0 = cF
	ag = base.B2i32(uint32(K-3) <= 4294967293)
	q = cF
	goto N
O:
	if ag != 0 {
		aW = K
		ce = L
		cf = ag
		cg = a5
		ch = p
		goto aX
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = a6
	ah = base.B2i32(a6&1 == 0)
	ai = a6
	goto P
Q:
	if ah != 0 {
		a9 = K
		ba = L
		cI = ah
		bb = ai
		goto V
	}
	T = ai >> 1
	cG = base.B2i32(uint32(T) < 65)
	if uint32(T) < 65 {
		am = K
		an = L
		cL = cG
		d = T
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = T
	ft = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = ft
	ak = q + 32
	a7 = cG
	a8 = T
	goto R
S:
	m.StepsLeft = b - 1
	Fn5099(m, aj, 25360175, ak)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		h = aj
		i = ak
		j = a7
		k = a8
		l = p
		n = 0
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	al = cI
	goto X
Y:
	cJ = 0
	bc = 1
	m.StepsLeft = b - 1
	fz = Fn9405(m, al, cJ, bc, cJ)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == bc {
		h = a9
		i = ba
		j = al
		k = bb
		l = p
		n = bc
		goto a
	}
	cK = fz
	goto Z
ab:
	ao = cL
	goto ac
ad:
	if ao != 0 {
		ar = am
		as = an
		v = ao
		goto k
	}
	bd = base.B2i32(int32(1)<<(uint(d)%32)&67111312 == 0)
	if int32(1)<<(uint(d)%32)&67111312 == 0 {
		ar = am
		as = an
		v = bd
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(d) <= 31 {
		goto bf
	}
	ap = 0
bg:
	if ap != 0 {
		aY = cM
		co = ap
		cp = bd
		cq = d
		cr = p
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	aq = cM
	be = ap
	bf = bd
	goto ae
bf:
	fD = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[70])))
	ap = fD
	goto bg
af:
	m.StepsLeft = b - 1
	Fn5099(m, aq, 25297167, q)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		h = aq
		i = be
		j = bf
		k = d
		l = p
		n = 2
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	U = ar
	goto aj
ak:
	if U != 0 {
		cV = U
		bh = as
		goto ao
	}
	at = 4465
	goto al
am:
	cN = 0
	fK = m.G1
	if fK == 2 {
		goto bh
	}
	cO = cN
bi:
	fR = m.G1
	if fR == 2 {
		goto bj
	}
	cP = cN
bk:
	fY = m.G1
	if fY == 0 {
		goto bl
	}
	au = cO
bm:
	f0 = m.G1
	cQ = 0
	if base.B2i32(f0 == cQ)|base.B2i32(cP == cQ) != 0 {
		goto bn
	}
	cS = au
bo:
	f3 = m.G1
	if f3 == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ge = m.G1
	if ge == 1 {
		h = U
		i = at
		j = v
		k = d
		l = p
		n = 3
		goto a
	}
	bg = cU
	goto an
bh:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	cO = fQ
	goto bi
bq:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = cR
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	cT = 4
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + cT
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = au
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + cT
	cU = 0
	goto n
bj:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	cP = fX
	goto bk
bl:
	fZ = *(*int32)(unsafe.Add(a, _consts[71]))
	au = fZ
	goto bm
bn:
	cR = 0
	m.StepsLeft = b - 1
	f1 = Fn8130(m, au, cR)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		goto bq
	}
	cS = f1
	goto bo
bp:
	cU = cS
	goto n
ap:
	cW = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	cX = base.B2i32(cW != 2)
	if cX != 0 {
		e = cW
		bi = cX
		goto aq
	}
	c = 2
	o = 4466
	t = v
	r = p
	goto b
ar:
	cY = 0
	gi = m.G1
	if gi == 2 {
		goto br
	}
	x = e
bs:
	gq = m.G1
	if gq == 2 {
		goto bt
	}
	cZ = cY
bu:
	gx = m.G1
	if gx != 0 {
		goto bv
	}
	c0 = base.B2i32(x == 0)
bw:
	gy = m.G1
	if gy == 0 {
		goto bx
	}
by:
	gA = m.G1
	c1 = 0
	if base.B2i32(gA == c1)|base.B2i32(cZ == c1) != 0 {
		goto bz
	}
	c2 = x
bA:
	c3 = c2
bB:
	gD = m.G1
	if gD == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gO = m.G1
	if gO == 1 {
		h = e
		i = bi
		j = v
		k = d
		l = p
		n = 4
		goto a
	}
	av = c5
	goto as
br:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	x = gp
	goto bs
bD:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = 0
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	c4 = 4
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + c4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = x
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + c4
	c5 = 0
	goto o
bt:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	cZ = gw
	goto bu
bv:
	c0 = cY
	goto bw
bx:
	if c0 != 0 {
		goto p
	}
	if x&3 != 0 {
		goto p
	}
	gz = *(*int32)(unsafe.Add(a, uint32(x)))
	if gz&31 == 5 {
		c3 = x
		goto bB
	}
p:
	goto by
bz:
	m.StepsLeft = b - 1
	gB = Fn7702(m, x, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		goto bD
	}
	c2 = gB
	goto bA
bC:
	c5 = c3
	goto o
at:
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = av
	aw = base.B2i32(av != 2)
	goto au
av:
	if aw != 0 {
		bt = e
		aB = aw
		aC = v
		aD = p
		goto l
	}
	if e&255 != 14 {
		goto bE
	}
	ax = v
bF:
	V = 0
	gS = m.G0
	bk = gS - 16
	if e == V {
		goto f
	}
	if e&3 != 0 {
		goto f
	}
	gT = *(*int32)(unsafe.Add(a, uint32(e)))
	if gT&31 != 20 {
		goto f
	}
	gU = *(*int32)(unsafe.Add(a, uint32(e+16)))
	A = gU
q:
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = A
	bp = 4465
	switch A {
	case 0:
		goto bG
	default:
		bt = e
		aB = bp
		aC = ax
		aD = A
		goto l
	case 2:
		c = e
		o = bp
		t = ax
		r = A
		goto b
	}
bE:
	bj = 4465
	gR = base.B2i32(e == 0)
	if e == 0 {
		c = e
		o = bj
		t = gR
		r = p
		goto b
	}
	c6 = e & 3
	if c6 != 0 {
		c = e
		o = bj
		t = c6
		r = p
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	c8 = base.B2i32(c7&31 != 20)
	if c7&31 != 20 {
		c = e
		o = bj
		t = c8
		r = p
		goto b
	}
	ax = c8
	goto bF
f:
	if 44799 < uint32(e) {
		goto bH
	}
	c9 = 8
bI:
	ay = int32(uint32(e) >> (uint(c9) % 32))
	if ay == 0 {
		bo = V
		goto r
	}
	gV = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(gV) <= uint32(ay) {
		bo = V
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = bl
	da = bl + 20
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(bl+16))))
	if gW&1 == 0 {
		goto bJ
	}
	bm = da
bK:
	db = int32(uint32(ay) >> 9)
	gY = *(*int32)(unsafe.Add(a, uint32(bm)))
	if uint32(gY) <= uint32(db) {
		az = V
		goto s
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(gZ+db<<2)))
	if bn == 0 {
		az = V
		goto s
	}
	dc = bn + 20
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(bn+16))))
	if g0&1 == 0 {
		goto bL
	}
	dd = dc
bM:
	az = dd + ay&511<<3 + 8
s:
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bk + 12
	if az == 0 {
		goto bN
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(az+4)))
	bo = g2
r:
	A = bo
	goto q
bH:
	c9 = 12
	goto bI
bJ:
	gX = *(*int32)(unsafe.Add(a, uint32(da)))
	bm = gX
	goto bK
bL:
	g1 = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = g1
	goto bM
bN:
	A = 0
	goto q
bG:
	g3 = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = g3
	bq = bp
	br = ax
	bs = A
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5099(m, aA, 25218049, 0)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		h = aA
		i = bq
		j = br
		k = d
		l = bs
		n = 5
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	aE = bt
	goto aB
aC:
	bu = 0
	g9 = m.G1
	if g9 == 2 {
		goto bO
	}
	aF = aE
	df = bu
bP:
	hg = m.G1
	if hg == 2 {
		goto bQ
	}
	dg = bu
bR:
	hn = m.G1
	if hn == 0 {
		goto bS
	}
	B = df
	di = bu
bT:
	ho = m.G1
	if ho == 0 {
		goto bU
	}
bV:
	hq = m.G1
	dj = 0
	if base.B2i32(hq == dj)|base.B2i32(dg == dj) != 0 {
		goto bW
	}
	bv = B
bX:
	ht = m.G1
	if ht == 0 {
		goto bY
	}
bZ:
	dk = bv
b0:
	hu = m.G1
	if hu == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hE = m.G1
	if hE == 1 {
		h = aE
		i = aB
		j = aC
		k = d
		l = aD
		n = 6
		goto a
	}
	dn = dm
	goto aD
bO:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 8
	hd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = *(*int32)(unsafe.Add(a, uint32(de)))
	hf = *(*int32)(unsafe.Add(a, uint32(de)+4))
	aF = he
	df = hf
	goto bP
b2:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = 0
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = aF
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = B
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 8
	dm = 0
	goto t
bQ:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	dg = hm
	goto bR
bS:
	dh = *(*int32)(unsafe.Add(a, uint32(aF)))
	B = dh
	di = base.B2i32(dh == 0)
	goto bT
bU:
	if di != 0 {
		goto u
	}
	if B&3 != 0 {
		goto u
	}
	hp = *(*int32)(unsafe.Add(a, uint32(B)))
	if hp&31 == 5 {
		dk = B
		goto b0
	}
u:
	goto bV
bW:
	m.StepsLeft = b - 1
	hr = Fn7699(m, B, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		goto b2
	}
	bv = hr
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bv
	goto bZ
b1:
	dm = dk
	goto t
aE:
	y = *(*int32)(unsafe.Add(a, uint32(q)+44))
	do = y + 16
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if hG&32 != 0 {
		goto b3
	}
	f = do
b4:
	W = 4466
	bw = 6
	X = 4465
	hI = *(*int32)(unsafe.Add(a, uint32(y+12)))
	switch hI {
	case 0:
		C = W
		N = bw
		O = f
		goto d
	default:
		c = y
		o = X
		t = W
		r = f
		goto b
	case 4:
		goto b5
	case 6:
		goto b6
	case 7:
		goto b7
	case 14:
		goto b8
	}
b3:
	hH = *(*int32)(unsafe.Add(a, uint32(do)))
	f = hH
	goto b4
d:
	dx = N
	dy = C
	dz = C
	dA = O
	goto aF
b5:
	dw = 4465
	hQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if hQ != 1414092869 {
		goto b9
	}
	C = dw
	N = 10
	O = f
	goto d
b6:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(f+4))))
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	dv = base.B2i32(dt^17746|(du^1330530121) == 0)
	if dt^17746|(du^1330530121) == 0 {
		C = W
		N = bw
		O = dv
		goto d
	}
	c = y
	o = X
	t = W
	r = dv
	goto b
b7:
	hK = *(*int32)(unsafe.Add(a, uint32(f)))
	dq = f + 3
	hL = *(*int32)(unsafe.Add(a, uint32(dq)))
	if hK^1598507347|(hL^1313294687) == 0 {
		C = W
		N = bw
		O = f
		goto d
	}
	hM = *(*int32)(unsafe.Add(a, uint32(f)))
	hN = *(*int32)(unsafe.Add(a, uint32(dq)))
	if hM^1598507347|(hN^1279673439) != 0 {
		goto ca
	}
cb:
	switch d - 1 {
	case 0, 1, 2, 9, 11, 13, 14, 16:
		ds = 4465
		goto cc
	default:
	case 6:
		goto cd
	case 10:
		goto ce
	case 12, 30:
		goto cf
	}
	ds = 0
cc:
	aG = ds
g:
	C = aG
	N = 0
	O = f
	goto d
b8:
	e5 = *(*int64)(unsafe.Add(a, uint32(f)))
	e6 = *(*int64)(unsafe.Add(a, uint32(f+6)))
	hJ = base.B2i32(e5^4926741477529442643|(e6^6074323736256136287) != 0)
	if e5^4926741477529442643|(e6^6074323736256136287) != 0 {
		c = y
		o = X
		t = hJ
		r = f
		goto b
	}
	dp = 0
	C = dp
	N = dp
	O = f
	goto d
ca:
	hO = *(*int32)(unsafe.Add(a, uint32(f)))
	hP = *(*int32)(unsafe.Add(a, uint32(f+3)))
	dr = hO ^ 1095124292 | (hP ^ 1414288705)
	if dr != 0 {
		c = y
		o = X
		t = dr
		r = f
		goto b
	}
	goto cb
cf:
	aG = 4478
	goto g
ce:
	aG = 4476
	goto g
cd:
	aG = 4474
	goto g
b9:
	c = y
	o = X
	t = dw
	r = f
	goto b
aG:
	if c == 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	hS = *(*int32)(unsafe.Add(a, uint32(c)))
	if hS&31 != 12 {
		goto h
	}
	hT = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bx = hT & -2
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bx == 27867504 {
		dC = 6
		goto ch
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bx+52)))
	if dB != 0 {
		bx = dB
		goto cg
	}
h:
	dC = 0
ch:
	aH = base.B2i32(dC == 0)
	goto aH
aI:
	if aH != 0 {
		s = c
		w = aH
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, _consts[31]))
	if dD != 0 {
		s = c
		w = dD
		goto c
	}
	hV = m.G0
	by = 16
	bz = hV - by
	m.G0 = bz
	m.StepsLeft = b - 1
	dE = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(dE+28)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF+12)))
	hW = *(*int32)(unsafe.Add(a, uint32(dF+by)))
	dH = *(*int32)(unsafe.Add(a, uint32(hW+32)))
	m.G0 = bz + by
	hX = base.B2i32(dH == dG)
	if dH == dG {
		s = c
		w = hX
		goto c
	}
	hY = base.B2i32(c == 0)
	if c == 0 {
		s = c
		w = hY
		goto c
	}
	dI = c & 3
	if dI != 0 {
		s = c
		w = dI
		goto c
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bA = hZ & 1
	if bA != 0 {
		s = c
		w = bA
		goto c
	}
	bB = bA
	goto aJ
aK:
	h1 = m.G1
	if h1 == 2 {
		goto ci
	}
	aI = c
cj:
	h8 = m.G1
	h9 = m.G1
	if h9 == 2 {
		goto ck
	}
	dJ = 0
cl:
	if base.B2i32(h8 == 0)|base.B2i32(dJ == 0) != 0 {
		goto cm
	}
	dK = aI
cn:
	ij = m.G1
	if ij == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iu = m.G1
	if iu == 1 {
		h = c
		i = o
		j = bB
		k = d
		l = r
		n = 7
		goto a
	}
	P = dM
	goto aL
ci:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	aI = h7
	goto cj
cp:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = bC
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	dL = 4
	*(*int32)(unsafe.Add(a, uint32(im))) = io + dL
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = aI
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + dL
	dM = 0
	goto v
ck:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 4
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	dJ = ig
	goto cl
cm:
	bC = 0
	m.StepsLeft = b - 1
	ih = Fn8442(m, aI, 4040, bC, bC)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		goto cp
	}
	dK = ih
	goto cn
co:
	dM = base.B2i32(dK == 0)
	goto v
aM:
	dN = iv
	goto aN
aO:
	bD = 0
	ix = m.G1
	if ix == 2 {
		goto cq
	}
	Q = c
	bF = bD
	bG = bD
cr:
	iF = m.G1
	if iF == 2 {
		goto cs
	}
	aJ = bD
ct:
	iM = m.G1
	dO = 0
	if base.B2i32(iM == dO)|base.B2i32(aJ == dO) != 0 {
		goto cu
	}
	Y = bF
cv:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(aJ == 1) != 0 {
		goto cw
	}
	aK = Q
cx:
	iS = m.G1
	iT = m.G1
	if iT != 0 {
		goto cy
	}
	dQ = base.B2i32(aK == 2)
cz:
	if dQ != 0 {
		goto cA
	}
	dR = 1
cB:
	if dR != 0 {
		goto cC
	}
cD:
	iW = m.G1
	if iW == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	i6 = m.G1
	if i6 == 1 {
		h = c
		i = o
		j = P
		k = d
		l = r
		n = 8
		goto a
	}
	aL = dS
	goto aP
cq:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 12
	iB = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(bE)))
	iD = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	Q = iC
	bF = iE
	bG = iD
	goto cr
i:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = bJ
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	i2 = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bH
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = bG
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 12
	dS = 0
	goto w
cs:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 4
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	aJ = iL
	goto ct
cu:
	m.StepsLeft = b - 1
	iN = Fn11187(m, Q)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		bH = Q
		bI = bF
		bJ = 0
		goto i
	}
	Y = iN
	goto cv
cw:
	m.StepsLeft = b - 1
	iQ = Fn8111(m, Q)
	a = m.M
	b = m.StepsLeft
	dP = 1
	iR = m.G1
	if iR == dP {
		bH = Q
		bI = Y
		bJ = dP
		goto i
	}
	aK = iQ
	goto cx
cy:
	dQ = bG
	goto cz
cA:
	dR = iS
	goto cB
cC:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(aJ == 2) != 0 {
		goto cF
	}
cG:
	goto cD
cF:
	m.StepsLeft = b - 1
	Fn8112(m, Y, aK)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		bH = aK
		bI = Y
		bJ = 2
		goto i
	}
	goto cG
cE:
	dS = Y
	goto w
aQ:
	dT = 2
	aM = 0
	i8 = m.G1
	if i8 == dT {
		goto cH
	}
	aa = aL
	aN = dT
	dU = aM
	dV = aM
	dW = aM
cI:
	ji = m.G1
	if ji == 2 {
		goto cJ
	}
	aO = aM
cK:
	jp = m.G1
	if jp == 0 {
		goto cL
	}
	ab = dU
	bL = dV
	bM = dW
cM:
	js = m.G1
	dX = 0
	if base.B2i32(js == dX)|base.B2i32(aO == dX) != 0 {
		goto cN
	}
	bN = aN
cO:
	jv = m.G1
	if jv == 0 {
		goto cP
	}
	ac = aa
	aP = bN
cQ:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(aO == 1) != 0 {
		goto cR
	}
	bO = aP
cS:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(aO == 2) != 0 {
		goto cT
	}
cU:
	jC = m.G1
	if jC == 0 {
		goto cV
	}
	dZ = ac
cW:
	jD = m.G1
	if jD == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jN = m.G1
	if jN == 1 {
		h = aL
		i = o
		j = P
		k = d
		l = r
		n = 9
		goto a
	}
	d1 = d0
	goto aR
cH:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 20
	jc = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(jc)))
	jd = *(*int32)(unsafe.Add(a, uint32(Z)))
	je = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	jf = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	jh = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = jd
	aN = jh
	dU = je
	dV = jf
	dW = jg
	goto cI
j:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = bR
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 4
	jJ = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bP
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = bM
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 20
	d0 = 0
	goto x
cJ:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 4
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	aO = jo
	goto cK
cL:
	jq = m.G0
	z = jq - 32
	m.G0 = z
	jr = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = jr
	nZ = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = nZ
	n0 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = n0
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 0
	ab = z
	bL = z + 8
	bM = z + 4
	goto cM
cN:
	m.StepsLeft = b - 1
	jt = Fn11190(m, aa, aN, bL, bM)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		bP = aa
		bQ = aN
		bR = 0
		goto j
	}
	bN = jt
	goto cO
cP:
	if bN != 0 {
		dZ = aa
		goto cW
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = jw
	aP = ab + 8
	goto cQ
cR:
	m.StepsLeft = b - 1
	jy = Fn8443(m, aP)
	a = m.M
	b = m.StepsLeft
	dY = 1
	jz = m.G1
	if jz == dY {
		bP = ac
		bQ = aP
		bR = dY
		goto j
	}
	bO = jy
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn8444(m, ac, bO)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		bP = ac
		bQ = bO
		bR = 2
		goto j
	}
	goto cU
cV:
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	m.G0 = ab + 32
	d0 = dZ
	goto x
aS:
	d2 = *(*int32)(unsafe.Add(a, _consts[34]))
	if d == 0 {
		goto cY
	}
	if 65 <= uint32(d) {
		goto cZ
	}
	switch d - 9 {
	case 0, 10:
		goto c0
	default:
	}
	d3 = d << 2
	jP = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[77]))) = o
	ae = jP
y:
	if ae == 4473 {
		eL = s
		cs = ae
		ct = w
		a0 = d
		cu = d2
		goto a7
	}
	d4 = ae
c1:
	d5 = d2 + d<<2
	d6 = d5 + 260
	jQ = *(*int32)(unsafe.Add(a, uint32(d6)))
	u = d4
	D = d5
	E = jQ
	F = d6
	goto aT
cY:
	d4 = 4473
	goto c1
cZ:
	*(*int32)(unsafe.Add(a, _consts[41])) = 28
	ae = 4473
	goto y
c0:
	*(*int32)(unsafe.Add(a, _consts[41])) = 28
	ae = 4473
	goto y
m:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(g == 13) != 0 {
		goto c2
	}
	eF = b9
c3:
	R = b8
	G = eF
	goto e
aU:
	d7 = D
c4:
	if d7 != 0 {
		goto c5
	}
	d8 = 1
c6:
	if d8 != 0 {
		goto c7
	}
	aR = E
c8:
	kq = m.G1
	if u != 0 {
		goto c9
	}
	eg = 1
da:
	if eg != 0 {
		goto db
	}
	eo = aR
dc:
	kY = m.G1
	if kY == 0 {
		goto dd
	}
	aT = u
	b2 = eo
de:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(g == 12) != 0 {
		goto df
	}
	b7 = b2
dg:
	lv = m.G1
	if lv == 0 {
		R = aT
		G = b7
		goto e
	}
	b8 = aT
	b9 = b7
	goto m
aV:
	d7 = base.B2i32(u != 4466)
	goto c4
c5:
	d8 = jR
	goto c6
c7:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(g == 10) != 0 {
		goto dh
	}
	bW = E
di:
	kp = m.G1
	if kp == 0 {
		R = u
		G = bW
		goto e
	}
	aR = bW
	goto c8
dh:
	d9 = 0
	jU = m.G1
	if jU == 2 {
		goto dj
	}
	aQ = 25320701
	bT = 6
	ea = d9
dk:
	j2 = m.G1
	if j2 == 2 {
		goto dl
	}
	eb = d9
dm:
	j9 = m.G1
	if j9 == 0 {
		goto dn
	}
	bU = ea
do:
	kb = m.G1
	ec = 0
	if base.B2i32(kb == ec)|base.B2i32(eb == ec) != 0 {
		goto dp
	}
	ee = aQ
dq:
	ke = m.G1
	if ke == 0 {
		goto dr
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ko = m.G1
	if ko == 1 {
		h = s
		i = u
		j = D
		k = E
		l = F
		n = 10
		goto a
	}
	bW = ef
	goto di
dj:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 12
	jY = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(jY)))
	jZ = *(*int32)(unsafe.Add(a, uint32(bS)))
	j0 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	j1 = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	aQ = jZ
	bT = j0
	ea = j1
	goto dk
ds:
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ed
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 4
	kk = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = bU
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 12
	ef = 0
	goto z
dl:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 4
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	eb = j8
	goto dm
dn:
	ka = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = ka
	goto do
dp:
	ed = 0
	m.StepsLeft = b - 1
	kc = Fn9585(m, bU, aQ, bT, ed)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		goto ds
	}
	ee = kc
	goto dq
dr:
	ef = ee
	goto z
c9:
	eg = kq
	goto da
db:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(g == 11) != 0 {
		goto dt
	}
	b1 = aR
du:
	kX = m.G1
	if kX == 0 {
		R = u
		G = b1
		goto e
	}
	eo = b1
	goto dc
dt:
	eh = 0
	ks = m.G1
	if ks == 2 {
		goto dv
	}
	aS = 25307668
	bY = 14
	ei = eh
dw:
	kA = m.G1
	if kA == 2 {
		goto dx
	}
	ej = eh
dy:
	kH = m.G1
	if kH == 0 {
		goto dz
	}
	bZ = ei
dA:
	kJ = m.G1
	ek = 0
	if base.B2i32(kJ == ek)|base.B2i32(ej == ek) != 0 {
		goto dB
	}
	em = aS
dC:
	kM = m.G1
	if kM == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	kW = m.G1
	if kW == 1 {
		h = s
		i = u
		j = D
		k = aR
		l = F
		n = 11
		goto a
	}
	b1 = en
	goto du
dv:
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv - 12
	kw = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(kw)))
	kx = *(*int32)(unsafe.Add(a, uint32(bX)))
	ky = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	aS = kx
	bY = ky
	ei = kz
	goto dw
dE:
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = el
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 4
	kS = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aS
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = bZ
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 12
	en = 0
	goto A
dx:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 4
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	ej = kG
	goto dy
dz:
	kI = *(*int32)(unsafe.Add(a, _consts[1]))
	bZ = kI
	goto dA
dB:
	el = 0
	m.StepsLeft = b - 1
	kK = Fn9585(m, bZ, aS, bY, el)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		goto dE
	}
	em = kK
	goto dC
dD:
	en = em
	goto A
dd:
	ep = 2
	eq = base.B2i32(u != 4465)
	if u != 4465 {
		R = eq
		G = ep
		goto e
	}
	aT = eq
	b2 = ep
	goto de
df:
	er = 0
	k0 = m.G1
	if k0 == 2 {
		goto dF
	}
	aU = 25307687
	b4 = 7
	es = er
dG:
	k8 = m.G1
	if k8 == 2 {
		goto dH
	}
	et = er
dI:
	lf = m.G1
	if lf == 0 {
		goto dJ
	}
	b5 = es
dK:
	lh = m.G1
	eu = 0
	if base.B2i32(lh == eu)|base.B2i32(et == eu) != 0 {
		goto dL
	}
	ew = aU
dM:
	lk = m.G1
	if lk == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	lu = m.G1
	if lu == 1 {
		h = s
		i = aT
		j = D
		k = b2
		l = F
		n = 12
		goto a
	}
	b7 = ex
	goto dg
dF:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 12
	k4 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k5 = *(*int32)(unsafe.Add(a, uint32(b3)))
	k6 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	k7 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	aU = k5
	b4 = k6
	es = k7
	goto dG
dO:
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = ev
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 4
	lq = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aU
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = b5
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 12
	ex = 0
	goto B
dH:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 4
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	et = le
	goto dI
dJ:
	lg = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = lg
	goto dK
dL:
	ev = 0
	m.StepsLeft = b - 1
	li = Fn9585(m, b5, aU, b4, ev)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		goto dO
	}
	ew = li
	goto dM
dN:
	ex = ew
	goto B
c2:
	ey = 0
	lx = m.G1
	if lx == 2 {
		goto dP
	}
	aV = 25307730
	cb = 4
	ez = ey
dQ:
	lF = m.G1
	if lF == 2 {
		goto dR
	}
	eA = ey
dS:
	lM = m.G1
	if lM == 0 {
		goto dT
	}
	cc = ez
dU:
	lO = m.G1
	eB = 0
	if base.B2i32(lO == eB)|base.B2i32(eA == eB) != 0 {
		goto dV
	}
	eD = aV
dW:
	lR = m.G1
	if lR == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	l4 = m.G1
	if l4 == 1 {
		h = s
		i = b8
		j = D
		k = b9
		l = F
		n = 13
		goto a
	}
	eF = eE
	goto c3
dP:
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA - 12
	lB = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(lB)))
	lC = *(*int32)(unsafe.Add(a, uint32(ca)))
	lD = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	aV = lC
	cb = lD
	ez = lE
	goto dQ
dY:
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = eC
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + 4
	lX = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aV
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = cc
	lY = m.G2
	lZ = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l3 + 12
	eE = 0
	goto C
dR:
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI - 4
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	eA = lL
	goto dS
dT:
	lN = *(*int32)(unsafe.Add(a, _consts[1]))
	cc = lN
	goto dU
dV:
	eC = 0
	m.StepsLeft = b - 1
	lP = Fn9585(m, cc, aV, cb, eC)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		goto dY
	}
	eD = lP
	goto dW
dX:
	eE = eD
	goto C
aW:
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	m.G0 = q + 48
	m.StepsLeft = b
	return G
aY:
	eG = 2
	l7 = m.G1
	if l7 == eG {
		goto dZ
	}
	aX = aW
	cj = 1
	ck = eG
d0:
	mf = m.G1
	if mf == 2 {
		goto d1
	}
	cl = 0
d2:
	mm = m.G1
	eH = 0
	if base.B2i32(mm == eH)|base.B2i32(cl == eH) != 0 {
		goto d3
	}
	cm = aX
d4:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(cl == 1) != 0 {
		goto d5
	}
d6:
	mr = m.G1
	if mr == 0 {
		goto d7
	}
d8:
	mB = m.G1
	if mB == 1 {
		h = aW
		i = ce
		j = cf
		k = cg
		l = ch
		n = 14
		goto a
	}
	goto aZ
dZ:
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma - 12
	mb = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(mb)))
	mc = *(*int32)(unsafe.Add(a, uint32(ci)))
	md = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	me = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	aX = mc
	cj = md
	ck = me
	goto d0
D:
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = eK
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 4
	mx = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = eJ
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = ck
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 12
	goto d8
d1:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 4
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	cl = ml
	goto d2
d3:
	m.StepsLeft = b - 1
	mn = Fn10881(m, aX, cj, ck)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		eJ = aX
		eK = 0
		goto D
	}
	cm = mn
	goto d4
d5:
	m.StepsLeft = b - 1
	Fn5273(m, cm)
	a = m.M
	b = m.StepsLeft
	eI = 1
	mq = m.G1
	if mq == eI {
		eJ = cm
		eK = eI
		goto D
	}
	goto d6
d7:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = co
	aZ = q + 16
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5099(m, aY, 25201086, aZ)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == 1 {
		h = aY
		i = aZ
		j = cp
		k = cq
		l = cr
		n = 15
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	mI = *(*int32)(unsafe.Add(a, _consts[41]))
	a1 = mI
	goto a9
ba:
	cv = 0
	mK = m.G1
	if mK == 2 {
		goto d9
	}
	H = a0
	eN = cv
ea:
	mR = m.G1
	if mR == 2 {
		goto eb
	}
	cw = cv
ec:
	mY = m.G1
	if mY == 0 {
		goto ed
	}
	I = eN
	eP = cv
ee:
	m0 = m.G1
	if m0 == 0 {
		goto ef
	}
	cx = H
eg:
	m1 = m.G1
	eR = 0
	if base.B2i32(m1 == eR)|base.B2i32(cw == eR) != 0 {
		goto eh
	}
	cy = cx
ei:
	m4 = m.G1
	if m4 == 0 {
		eU = cy
		goto ej
	}
	a2 = cy
E:
	m5 = m.G1
	if m5 == 0 {
		goto ek
	}
	a3 = a2
el:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(cw == 1) != 0 {
		goto em
	}
	eT = a3
en:
	eU = eT
ej:
	m9 = m.G1
	if m9 == 0 {
		goto eo
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	nj = m.G1
	if nj == 1 {
		h = a1
		i = cs
		j = ct
		k = a0
		l = cu
		n = 16
		goto a
	}
	cz = eY
	goto bb
d9:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 8
	mO = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(mO)))
	mP = *(*int32)(unsafe.Add(a, uint32(eM)))
	mQ = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	H = mP
	eN = mQ
	goto ea
G:
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = eW
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne + 4
	nf = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eV
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = I
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni + 8
	eY = 0
	goto F
eb:
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU - 4
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	cw = mX
	goto ec
ed:
	mZ = m.G0
	eO = mZ - 32
	m.G0 = eO
	I = eO
	eP = base.B2i32(31 < uint32(H))
	goto ee
ef:
	if eP != 0 {
		a2 = H
		goto E
	}
	if int32(base.Ui32(int32(-65537))>>(uint(H)%32))&1 == 0 {
		a2 = H
		goto E
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(I))) = eQ
	cx = eQ
	goto eg
eh:
	m.StepsLeft = b - 1
	m2 = Fn9447(m, 25201114, I)
	a = m.M
	b = m.StepsLeft
	m3 = m.G1
	if m3 == 1 {
		eV = cx
		eW = 0
		goto G
	}
	cy = m2
	goto ei
ek:
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = a2
	a3 = I + 16
	goto el
em:
	m.StepsLeft = b - 1
	m7 = Fn9447(m, 25173250, a3)
	a = m.M
	b = m.StepsLeft
	eS = 1
	m8 = m.G1
	if m8 == eS {
		eV = a3
		eW = eS
		goto G
	}
	eT = m7
	goto en
eo:
	m.G0 = I + 32
	eY = eU
	goto F
bc:
	nl = m.G1
	if nl == 2 {
		goto ep
	}
	a4 = a1
	cA = cz
eq:
	ns = m.G1
	if ns == 2 {
		goto er
	}
	cB = 0
es:
	nz = m.G1
	e0 = 0
	if base.B2i32(nz == e0)|base.B2i32(cB == e0) != 0 {
		goto et
	}
	cC = a4
eu:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(cB == 1) != 0 {
		goto ev
	}
ew:
	nE = m.G1
	if nE == 0 {
		goto ex
	}
ey:
	nO = m.G1
	if nO == 1 {
		h = a1
		i = cz
		j = ct
		k = a0
		l = cu
		n = 17
		goto a
	}
	goto bd
ep:
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no - 8
	np = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(np)))
	nq = *(*int32)(unsafe.Add(a, uint32(eZ)))
	nr = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	a4 = nq
	cA = nr
	goto eq
H:
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = e3
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ + 4
	nK = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e2
	*(*int32)(unsafe.Add(a, uint32(e4)+4)) = cA
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN + 8
	goto ey
er:
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv - 4
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	cB = ny
	goto es
et:
	m.StepsLeft = b - 1
	nA = Fn5227(m, a4, cA)
	a = m.M
	b = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		e2 = a4
		e3 = 0
		goto H
	}
	cC = nA
	goto eu
ev:
	m.StepsLeft = b - 1
	Fn5273(m, cC)
	a = m.M
	b = m.StepsLeft
	e1 = 1
	nD = m.G1
	if nD == e1 {
		e2 = cC
		e3 = e1
		goto H
	}
	goto ew
ex:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10149(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, e8, e9, fa, fb, fc, B, fd, fe, ff, fg, fh, fi, fj, fk, fl int32
	var fm, fn, e, c9, ax, ay, da, U, V, ad, W, X, x, fo, fp, fq int32
	var fr, fs, ft, fu, g, fv, fw, bz, db, fx, fy, fz, Y, c, fA, fB int32
	var az, aj, bA, dc, aA, bB, bC, d, fC, dd, aB, z, bD, bE, bF, Z int32
	var aa, fD, fE, aC, de, bG, fF, df, ae, D, F, ak, fG, fH, dg, dh int32
	var bH, ab, ac, fI, al, di, bI, bJ, bK, fJ, dj, fK, fL, bL, am, fM int32
	var dk, fN, an, fO, ao, dl, dm, dn, do, bM, aD, aE, aF, aG, fP, aH int32
	var dp, dq, dr, ds, aI, bN, aJ, aK, aL, af, fQ, dt, aM, fR, du, fS int32
	var fT, fU, fV, fW, bO, fX, fY, fZ, aN, bP, dv, f0, f1, f2, f3, f4 int32
	var f5, f6, dw, f7, f8, bQ, f9, dx, dy, ga, gb, dz, gc, gd, ge, gf int32
	var gg, gh, gi, bR, gj, gk, gl, dA, dB, gm, f, gn, gp, dC, gq, gr int32
	var gs, gt, gu, bS, gv, gw, gx, aO, bT, dD, gy, gz, gA, gB, gC, gD int32
	var gE, dE, gF, gG, bU, gH, dF, dG, gI, gJ, dH, gK, gL, gM, gN, gO int32
	var gP, gQ, bV, gR, gS, gT, dI, gU, v, gV, dJ, dK, dL, gW, dM, dN int32
	var aP, aQ, aR, aS, w, gX, dO, gY, gZ, g0, g1, g2, aT, g3, g4, g5 int32
	var g6, bW, bX, ap, dP, g7, g8, g9, ha, hb, hc, hd, dQ, he, hf, bY int32
	var bZ, hg, dR, hh, hi, dS, hj, hk, hl, hm, hn, ho, hp, aU, hq, hr int32
	var hs, dT, ht, dU, hu, dV, aV, b0, hv, dW, dX, h, dY, dZ, ag, d0 int32
	var hw, d1, d2, hx, d3, d4, hy, d5, aW, b1, ah, y, hz, d6, hA, hB int32
	var hC, hD, hE, aX, hF, hG, hH, hI, b2, b3, aq, d7, hJ, hK, hL, hM int32
	var hN, hO, hP, d8, hQ, hR, b4, b5, hS, d9, hT, hU, ea, hV, hW, hX int32
	var hY, hZ, h0, h1, aY, h2, h3, h4, eb, h5, ec, h6, ed, ai, E, h7 int32
	var h8, ee, ef, b6, aZ, a0, h9, a1, b7, b8, ia, ib, ic, eg, id, eh int32
	var ie, b9, a2, ei, ej, ca, cb, ig, a3, cc, cd, ce, ih, ek, ii, ij int32
	var ik, il, im, a4, in, io, ip, iq, cf, cg, ar, el, ir, is, it, iu int32
	var iv, iw, ix, em, iy, iz, ch, ci, iA, en, iB, iC, eo, iD, iE, iF int32
	var iG, iH, iI, iJ, a5, iK, iL, iM, ep, iN, eq, er, es, G, H, iO int32
	var et, a6, cj, iP, eu, ev, as, iQ, ew, ck, iR, ex, iS, iT, iU, iV int32
	var iW, a7, iX, iY, iZ, i0, cl, cm, at, ey, i1, i2, i3, i4, i5, i6 int32
	var i7, ez, i8, i9, cn, co, ja, eA, jb, jc, eB, jd, je, jf, jg, jh int32
	var ji, jj, a8, jk, jl, jm, eC, jn, cp, jo, cq, eD, cr, I, jp, cs int32
	var jq, jr, js, jt, ju, a9, jv, jw, jx, jy, ct, cu, au, eE, jz, jA int32
	var jB, jC, jD, jE, jF, eF, jG, jH, cv, cw, jI, eG, jJ, jK, eH, jL int32
	var jM, jN, jO, jP, jQ, jR, ba, jS, jT, jU, eI, jV, eJ, jW, jX, bb int32
	var jY, eK, jZ, j0, j1, j2, j3, cx, j4, j5, j6, bc, cy, cz, j7, j8 int32
	var j9, ka, kb, kc, kd, cA, ke, eL, bd, kf, kg, be, kh, ki, eM, kj int32
	var eN, kk, eO, eP, kl, km, kn, ko, kp, kq, cB, kr, ks, kt, eQ, ku int32
	var bf, kv, kw, kx, bg, ky, kz, kA, cC, kB, cD, kC, kD, kE, kF, kG int32
	var bh, kH, kI, kJ, kK, cE, cF, av, eR, kL, kM, kN, kO, kP, kQ, kR int32
	var eS, kS, kT, cG, cH, kU, eT, kV, kW, eU, kX, kY, kZ, k0, k1, k2 int32
	var k3, bi, k4, k5, k6, eV, k7, eW, k8, bj, eX, eY, eZ, e0, e1, cI int32
	var cJ, cK, cL, k9, la, bk, bl, lb, lc, J, K, L, N, O, P, Q int32
	var R, S, T, ld, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, le, e2 int32
	var lf, lg, lh, li, lj, e3, lk, ll, cW, bm, lm, ln, lo, lp, lq, lr int32
	var ls, e4, lt, lu, e5, lv, e6, lw, lx, ly, lz, lA, lB, lC, lD, e7 int32
	var lE, lF, lG, lH, lI, bn, bo, bp, aw, bq, br, bs, bt, bu, bv, bw int32
	var bx, lJ, lK, lL, cX, cY, by, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var lM, lN, lO, i, j, k, l, n, o, p, q, r, s, t, u, lP int32
	var lQ, lR, lS, lT, lU, C, lV, lW, lX int32
	var c8, lY, lZ int64
	A = 0
	e8 = m.G1
	if e8 == 2 {
		goto p
	}
	e = l0
	c9 = A
	ax = A
	ay = A
	da = A
	U = A
	V = A
	ad = A
	W = A
	X = A
	x = A
q:
	fo = m.G1
	if fo == 2 {
		goto r
	}
	g = A
s:
	fv = m.G1
	if fv == 0 {
		goto t
	}
	Y = c9
	c = da
u:
	fA = m.G1
	if fA == 0 {
		goto v
	}
	aA = Y
	bB = ax
	bC = ay
	d = ad
w:
	fC = m.G1
	if aA != 0 {
		goto x
	}
	dd = 1
y:
	if dd != 0 {
		goto z
	}
	ds = aA
	aI = bB
	bN = bC
	aJ = U
	aK = V
	aL = W
	af = X
A:
	fQ = m.G1
	if fQ == 0 {
		goto B
	}
	aM = ds
C:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	f = bN
E:
	gn = m.G1
	if gn == 0 {
		goto F
	}
G:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(g == 2) != 0 {
		goto H
	}
	v = aK
I:
	gV = m.G1
	if gV == 0 {
		goto J
	}
	aP = aM
	aQ = aI
	aR = aJ
	aS = aL
	w = x
K:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
	dU = aP
M:
	hu = m.G1
	if hu == 0 {
		goto N
	}
	aV = e
	b0 = dU
O:
	hv = m.G1
	if aV != 0 {
		goto P
	}
	dW = 1
Q:
	if dW != 0 {
		goto R
	}
	e0 = aV
	e1 = b0
	cI = aQ
	cJ = aR
	cK = aS
	cL = af
S:
	k9 = m.G1
	if k9 == 0 {
		goto T
	}
	bk = e0
	bl = e1
U:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(g == 13) != 0 {
		goto V
	}
W:
	J = bk
	K = bl
	L = cI
	N = f
	O = cJ
	P = v
	Q = d
	R = cK
	S = cL
	T = w
b:
	ld = m.G1
	if ld == 0 {
		goto X
	}
	cM = J
	cN = K
	cO = L
	cP = N
	cQ = O
	cR = P
	cS = Q
	cT = R
	cU = S
	cV = T
Y:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(g == 14) != 0 {
		goto Z
	}
aa:
	lI = m.G1
	if lI == 0 {
		goto ab
	}
	bn = cM
	bo = cN
	bp = cO
	aw = cP
	bq = c
	br = g
	bs = cQ
	bt = cR
	bu = cS
	bv = cT
	bw = cU
	bx = cV
c:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(br == 15) != 0 {
		goto ac
	}
ad:
	lL = m.G1
	if lL == 0 {
		goto ae
	}
	cX = bn
	cY = bo
	by = bp
	cZ = aw
	c0 = bq
	c1 = br
	c2 = bs
	c3 = bt
	c4 = bu
	c5 = bv
	c6 = bw
	c7 = bx
d:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(c1 == 16) != 0 {
		goto af
	}
ag:
	lO = m.G1
	if lO == 0 {
		goto ah
	}
	m.StepsLeft = b
	return
p:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 44
	fc = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(B)))
	fe = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(B)+16))
	fh = *(*int32)(unsafe.Add(a, uint32(B)+20))
	fi = *(*int32)(unsafe.Add(a, uint32(B)+24))
	fj = *(*int32)(unsafe.Add(a, uint32(B)+28))
	fk = *(*int32)(unsafe.Add(a, uint32(B)+32))
	fl = *(*int32)(unsafe.Add(a, uint32(B)+36))
	fm = *(*int32)(unsafe.Add(a, uint32(B)+40))
	fn = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e = fd
	c9 = fn
	ax = fe
	ay = ff
	da = fg
	U = fh
	V = fj
	ad = fi
	W = fk
	X = fl
	x = fm
	goto q
a:
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = u
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 4
	lU = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = t
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 44
	m.StepsLeft = b
	return
r:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	g = fu
	goto s
t:
	fw = m.G0
	bz = fw - 80
	m.G0 = bz
	db = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(bz)+68)) = db
	fx = *(*int32)(unsafe.Add(a, uint32(db+28)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx+16)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(fy+200))))
	Y = fz & 8
	c = bz
	goto u
v:
	if Y != 0 {
		J = e
		K = Y
		L = ax
		N = ay
		O = U
		P = V
		Q = ad
		R = W
		S = X
		T = x
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(e+208)))
	if 0 < fB {
		J = e
		K = Y
		L = ax
		N = ay
		O = U
		P = V
		Q = ad
		R = W
		S = X
		T = x
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(e+176)))
	aj = *(*int32)(unsafe.Add(a, uint32(e+168)))
	if az < aj {
		J = e
		K = Y
		L = az
		N = aj
		O = U
		P = V
		Q = ad
		R = W
		S = X
		T = x
		goto b
	}
	if aj < az {
		cM = e
		cN = Y
		cO = az
		cP = aj
		cQ = U
		cR = V
		cS = ad
		cT = W
		cU = X
		cV = x
		goto Y
	}
	bA = e + 160
	dc = *(*int32)(unsafe.Add(a, uint32(bA)))
	aA = base.B2i32(dc == bA)
	bB = dc
	bC = aj
	d = bA
	goto w
x:
	dd = fC
	goto y
z:
	aB = aA
	z = bB
	bD = bC
	bE = U
	bF = V
	Z = W
	aa = X
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = m.G1
	if fD == 0 {
		goto aj
	}
	ae = aB
	D = bD
	F = bE
	ak = bF
ak:
	fG = m.G1
	if fG == 0 {
		goto al
	}
	bH = ae
	ab = ak
	ac = aa
am:
	fI = m.G1
	if fI == 0 {
		goto an
	}
	bJ = bH
	bK = Z
ao:
	fJ = m.G1
	dj = 0
	if base.B2i32(fJ == dj)|base.B2i32(g == dj) != 0 {
		goto ap
	}
aq:
	fL = m.G1
	if fL == 0 {
		goto ar
	}
	bL = bJ
	am = bK
as:
	fM = m.G1
	if fM == 0 {
		goto at
	}
	dn = bL
	do = D
au:
	bM = dn
	aD = do
	aE = ab
	aF = am
	aG = ac
e:
	fP = m.G1
	if fP == 0 {
		goto av
	}
	dq = bM
	dr = z
aw:
	ds = dq
	aI = dr
	bN = aD
	aJ = F
	aK = aE
	aL = aF
	af = aG
	goto A
aj:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(z+160))))
	if fE&3 != 2 {
		J = e
		K = aB
		L = z
		N = bD
		O = bE
		P = bF
		Q = d
		R = Z
		S = aa
		T = x
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z+24)))
	de = *(*int32)(unsafe.Add(a, uint32(aC+20)))
	bG = de ^ -1
	fF = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	if bG&fF&10 != 0 {
		J = e
		K = aB
		L = z
		N = de
		O = aC
		P = bG
		Q = d
		R = Z
		S = aa
		T = x
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(z+204)))
	ae = base.B2i32(df == 0)
	D = df
	F = aC
	ak = bG
	goto ak
al:
	if ae != 0 {
		bM = ae
		aD = D
		aE = ak
		aF = Z
		aG = aa
		goto e
	}
	if D&3 != 0 {
		bn = e
		bo = ae
		bp = z
		aw = D
		bq = c
		br = g
		bs = F
		bt = ak
		bu = d
		bv = Z
		bw = aa
		bx = x
		goto c
	}
	fH = *(*int32)(unsafe.Add(a, uint32(D)))
	if fH&31 != 12 {
		bn = e
		bo = ae
		bp = z
		aw = D
		bq = c
		br = g
		bs = F
		bt = ak
		bu = d
		bv = Z
		bw = aa
		bx = x
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(D+16)))
	dh = dg & -2
	bH = dh
	ab = dh
	ac = dg
	goto am
an:
	al = bH
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = base.B2i32(al == 27877520)
	if al == 27877520 {
		bL = al
		am = di
		goto as
	}
	bI = *(*int32)(unsafe.Add(a, uint32(al+52)))
	if bI != 0 {
		al = bI
		goto ax
	}
	bJ = bI
	bK = di
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5139(m, ab, 27877520)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		i = e
		j = bJ
		k = z
		l = D
		n = c
		o = F
		p = ab
		q = d
		r = bK
		s = ac
		t = x
		u = 0
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	dk = D + 20
	if ac&1 == 0 {
		goto ay
	}
	an = dk
az:
	c8 = *(*int64)(unsafe.Add(a, uint32(an)))
	lY = *(*int64)(unsafe.Add(a, uint32(F+32)))
	if c8 == lY {
		J = e
		K = bL
		L = z
		N = an
		O = F
		P = ab
		Q = d
		R = am
		S = ac
		T = x
		goto b
	}
	fO = base.B2i32(c8 != 0)
	if c8 != 0 {
		bM = fO
		aD = an
		aE = ab
		aF = am
		aG = ac
		goto e
	}
	ao = an + 16
	dl = *(*int32)(unsafe.Add(a, uint32(ao)))
	dm = base.B2i32(dl != ao)
	if dl != ao {
		J = e
		K = dm
		L = z
		N = ao
		O = F
		P = ab
		Q = d
		R = am
		S = ac
		T = x
		goto b
	}
	dn = dm
	do = ao
	goto au
ay:
	fN = *(*int32)(unsafe.Add(a, uint32(dk)))
	an = fN
	goto az
av:
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	dp = base.B2i32(d != aH)
	if d != aH {
		aB = dp
		z = aH
		bD = aD
		bE = F
		bF = aE
		Z = aF
		aa = aG
		goto ai
	}
	dq = dp
	dr = aH
	goto aw
B:
	dt = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dt
	aM = dt
	goto C
D:
	du = 0
	fS = m.G1
	if fS == 2 {
		goto aA
	}
	aN = 25330203
	bP = 31
	dv = du
aB:
	f0 = m.G1
	if f0 == 2 {
		goto aC
	}
	dw = du
aD:
	f7 = m.G1
	if f7 == 0 {
		goto aE
	}
	bQ = dv
aF:
	f9 = m.G1
	dx = 0
	if base.B2i32(f9 == dx)|base.B2i32(dw == dx) != 0 {
		goto aG
	}
	dz = aN
aH:
	gc = m.G1
	if gc == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dB = 1
	gm = m.G1
	if gm == dB {
		i = e
		j = aM
		k = aI
		l = bN
		n = c
		o = aJ
		p = aK
		q = d
		r = aL
		s = af
		t = x
		u = dB
		goto a
	}
	f = dA
	goto E
aA:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 12
	fW = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(bO)))
	fY = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	aN = fX
	bP = fY
	dv = fZ
	goto aB
aJ:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = dy
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = aN
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = bQ
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 12
	dA = 0
	goto f
aC:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	dw = f6
	goto aD
aE:
	f8 = *(*int32)(unsafe.Add(a, _consts[1]))
	bQ = f8
	goto aF
aG:
	dy = 0
	m.StepsLeft = b - 1
	ga = Fn9585(m, bQ, aN, bP, dy)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		goto aJ
	}
	dz = ga
	goto aH
aI:
	dA = dz
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	goto G
H:
	dC = 0
	gq = m.G1
	if gq == 2 {
		goto aK
	}
	aO = 25385160
	bT = 4
	dD = dC
aL:
	gy = m.G1
	if gy == 2 {
		goto aM
	}
	dE = dC
aN:
	gF = m.G1
	if gF == 0 {
		goto aO
	}
	bU = dD
aP:
	gH = m.G1
	dF = 0
	if base.B2i32(gH == dF)|base.B2i32(dE == dF) != 0 {
		goto aQ
	}
	dH = aO
aR:
	gK = m.G1
	if gK == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gU = m.G1
	if gU == 1 {
		i = e
		j = aM
		k = aI
		l = f
		n = c
		o = aJ
		p = aK
		q = d
		r = aL
		s = af
		t = x
		u = 2
		goto a
	}
	v = dI
	goto I
aK:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 12
	gu = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(bS)))
	gw = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	aO = gv
	bT = gw
	dD = gx
	goto aL
aT:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = dG
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aO
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = bU
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 12
	dI = 0
	goto g
aM:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	dE = gE
	goto aN
aO:
	gG = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = gG
	goto aP
aQ:
	dG = 0
	m.StepsLeft = b - 1
	gI = Fn9585(m, bU, aO, bT, dG)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		goto aT
	}
	dH = gI
	goto aR
aS:
	dI = dH
	goto g
J:
	dJ = *(*int32)(unsafe.Add(a, uint32(e+168)))
	dK = *(*int32)(unsafe.Add(a, uint32(e+176)))
	dL = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dL
	gW = *(*int32)(unsafe.Add(a, uint32(dL+28)))
	dM = e + 232
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dN
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gW
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dK
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dJ
	aP = c + 48
	aQ = dJ
	aR = dK
	aS = dN
	w = dM
	goto K
L:
	dO = 0
	gY = m.G1
	if gY == 2 {
		goto aU
	}
	bW = f
	bX = 25392460
	ap = aP
	dP = dO
aV:
	g7 = m.G1
	if g7 == 2 {
		goto aW
	}
	dQ = dO
aX:
	he = m.G1
	if he == 0 {
		goto aY
	}
	bZ = dP
aZ:
	hg = m.G1
	dR = 0
	if base.B2i32(hg == dR)|base.B2i32(dQ == dR) != 0 {
		goto a0
	}
	dS = ap
a1:
	hj = m.G1
	if hj == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ht = m.G1
	if ht == 1 {
		i = e
		j = aP
		k = aQ
		l = f
		n = c
		o = aR
		p = v
		q = d
		r = aS
		s = af
		t = w
		u = 3
		goto a
	}
	dU = dT
	goto M
aU:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 16
	g2 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	g4 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	bW = g3
	bX = g4
	ap = g5
	dP = g6
	goto aV
a3:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = 0
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bW
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bZ
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 16
	dT = 0
	goto h
aW:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	dQ = hd
	goto aX
aY:
	hf = m.G0
	bY = hf - 16
	m.G0 = bY
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = ap
	bZ = bY
	goto aZ
a0:
	m.StepsLeft = b - 1
	hh = Fn9438(m, bW, bX, ap)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		goto a3
	}
	dS = hh
	goto a1
a2:
	m.G0 = bZ + 16
	dT = dS
	goto h
N:
	dV = *(*int32)(unsafe.Add(a, uint32(e+160)))
	aV = base.B2i32(d == dV)
	b0 = dV
	goto O
P:
	dW = hv
	goto Q
R:
	dX = aV
	h = b0
	dY = aQ
	dZ = aR
	ag = aS
	d0 = af
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = m.G1
	if hw == 0 {
		goto a5
	}
	aW = dX
	b1 = dY
	ah = dZ
	y = d0
a6:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(g == 4) != 0 {
		goto a7
	}
	ec = aW
a8:
	h6 = m.G1
	if h6 == 0 {
		goto a9
	}
	ai = ec
	E = b1
ba:
	h7 = m.G1
	if h7 == 0 {
		goto bb
	}
	b6 = ai
	aZ = ah
	a0 = ag
bc:
	h9 = m.G1
	if h9 == 0 {
		goto bd
	}
	b8 = b6
be:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(g == 5) != 0 {
		goto bf
	}
bg:
	ic = m.G1
	if ic == 0 {
		goto bh
	}
	eg = b8
bi:
	id = m.G1
	if id == 0 {
		goto bj
	}
	a3 = eg
	cc = E
	cd = aZ
	ce = a0
bk:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(g == 6) != 0 {
		goto bl
	}
	eq = a3
bm:
	er = eq
	es = cc
	G = cd
	H = ce
bn:
	iO = m.G1
	if iO == 0 {
		goto bo
	}
	a6 = er
	cj = es
bp:
	iP = m.G1
	if a6 != 0 {
		goto bq
	}
	eu = 1
br:
	if eu != 0 {
		goto bs
	}
	cr = a6
	I = cj
bt:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(g == 8) != 0 {
		goto bu
	}
	eJ = cr
bv:
	jW = m.G1
	if jW == 0 {
		goto bw
	}
	bb = eJ
bx:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(g == 9) != 0 {
		goto by
	}
	bf = bb
bz:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(g == 10) != 0 {
		goto bA
	}
	bg = bf
bB:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(g == 11) != 0 {
		goto bC
	}
	cC = bg
bD:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(g == 12) != 0 {
		goto bE
	}
	eW = cC
bF:
	k8 = m.G1
	if k8 == 0 {
		goto bG
	}
	eY = eW
	eZ = h
bH:
	e0 = eY
	e1 = eZ
	cI = I
	cJ = G
	cK = H
	cL = y
	goto S
a5:
	d1 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	d2 = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if d2 != 0 {
		goto bI
	}
	d3 = 25328972
bJ:
	d4 = h + 24
	hy = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(hy+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d5
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d1
	aW = c + 32
	b1 = d1
	ah = d5
	y = d4
	goto a6
bI:
	hx = *(*int32)(unsafe.Add(a, uint32(d2+8)))
	d3 = hx
	goto bJ
a7:
	d6 = 0
	hA = m.G1
	if hA == 2 {
		goto bK
	}
	b2 = f
	b3 = 25173293
	aq = aW
	d7 = d6
bL:
	hJ = m.G1
	if hJ == 2 {
		goto bM
	}
	d8 = d6
bN:
	hQ = m.G1
	if hQ == 0 {
		goto bO
	}
	b5 = d7
bP:
	hS = m.G1
	d9 = 0
	if base.B2i32(hS == d9)|base.B2i32(d8 == d9) != 0 {
		goto bQ
	}
	ea = aq
bR:
	hV = m.G1
	if hV == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	h5 = m.G1
	if h5 == 1 {
		i = aW
		j = h
		k = b1
		l = f
		n = c
		o = ah
		p = v
		q = d
		r = ag
		s = y
		t = w
		u = 4
		goto a
	}
	ec = eb
	goto a8
bK:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 16
	hE = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(aX)))
	hG = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	b2 = hF
	b3 = hG
	aq = hH
	d7 = hI
	goto bL
bT:
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = 0
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 4
	h1 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = b2
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = b5
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 16
	eb = 0
	goto i
bM:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	d8 = hP
	goto bN
bO:
	hR = m.G0
	b4 = hR - 16
	m.G0 = b4
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = aq
	b5 = b4
	goto bP
bQ:
	m.StepsLeft = b - 1
	hT = Fn9438(m, b2, b3, aq)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		goto bT
	}
	ea = hT
	goto bR
bS:
	m.G0 = b5 + 16
	eb = ea
	goto i
a9:
	ed = *(*int32)(unsafe.Add(a, uint32(h+204)))
	ai = base.B2i32(ed == 0)
	E = ed
	goto ba
bb:
	if ai != 0 {
		er = ai
		es = E
		G = ah
		H = ag
		goto bn
	}
	if E&3 != 0 {
		cX = ai
		cY = h
		by = E
		cZ = f
		c0 = c
		c1 = g
		c2 = ah
		c3 = v
		c4 = d
		c5 = ag
		c6 = y
		c7 = w
		goto d
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if h8&31 != 12 {
		cX = ai
		cY = h
		by = E
		cZ = f
		c0 = c
		c1 = g
		c2 = ah
		c3 = v
		c4 = d
		c5 = ag
		c6 = y
		c7 = w
		goto d
	}
	ee = *(*int32)(unsafe.Add(a, uint32(E+16)))
	ef = ee & -2
	b6 = ef
	aZ = ee
	a0 = ef
	goto bc
bd:
	a1 = b6
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a1 == 27877520 {
		eg = a1
		goto bi
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(a1+52)))
	if b7 != 0 {
		a1 = b7
		goto bU
	}
	b8 = b7
	goto be
bf:
	m.StepsLeft = b - 1
	Fn5139(m, a0, 27877520)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		i = b8
		j = h
		k = E
		l = f
		n = c
		o = aZ
		p = v
		q = d
		r = a0
		s = y
		t = w
		u = 5
		goto a
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	eh = E + 20
	if aZ&1 == 0 {
		goto bV
	}
	b9 = eh
bW:
	lZ = *(*int64)(unsafe.Add(a, uint32(b9)))
	a2 = b9 + 16
	ei = a2
	ej = -1
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = ej + 1
	cb = *(*int32)(unsafe.Add(a, uint32(ei)))
	ig = base.B2i32(a2 != cb)
	if a2 != cb {
		ei = cb
		ej = ca
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ca
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = lZ
	a3 = c + 16
	cc = ca
	cd = a2
	ce = ig
	goto bk
bV:
	ie = *(*int32)(unsafe.Add(a, uint32(eh)))
	b9 = ie
	goto bW
bl:
	ek = 0
	ii = m.G1
	if ii == 2 {
		goto bY
	}
	cf = f
	cg = 25172802
	ar = a3
	el = ek
bZ:
	ir = m.G1
	if ir == 2 {
		goto b0
	}
	em = ek
b1:
	iy = m.G1
	if iy == 0 {
		goto b2
	}
	ci = el
b3:
	iA = m.G1
	en = 0
	if base.B2i32(iA == en)|base.B2i32(em == en) != 0 {
		goto b4
	}
	eo = ar
b5:
	iD = m.G1
	if iD == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	iN = m.G1
	if iN == 1 {
		i = a3
		j = h
		k = cc
		l = f
		n = c
		o = cd
		p = v
		q = d
		r = ce
		s = y
		t = w
		u = 6
		goto a
	}
	eq = ep
	goto bm
bY:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 16
	im = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(a4)))
	io = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	cf = in
	cg = io
	ar = ip
	el = iq
	goto bZ
b7:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = 0
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cf
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ci
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 16
	ep = 0
	goto j
b0:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 4
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	em = ix
	goto b1
b2:
	iz = m.G0
	ch = iz - 16
	m.G0 = ch
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = ar
	ci = ch
	goto b3
b4:
	m.StepsLeft = b - 1
	iB = Fn9438(m, cf, cg, ar)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		goto b7
	}
	eo = iB
	goto b5
b6:
	m.G0 = ci + 16
	ep = eo
	goto j
bo:
	et = *(*int32)(unsafe.Add(a, uint32(h+220)))
	a6 = base.B2i32(et == 0)
	cj = et
	goto bp
bq:
	eu = iP
	goto br
bs:
	ev = a6
	as = cj
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iQ = m.G1
	if iQ == 0 {
		goto b9
	}
	ck = ev
ca:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(g == 7) != 0 {
		goto cb
	}
	cp = ck
cc:
	jo = m.G1
	if jo == 0 {
		goto cd
	}
	eD = as
ce:
	cr = cp
	I = eD
	goto bt
b9:
	ew = *(*int32)(unsafe.Add(a, uint32(as+4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ew
	ck = ew
	goto ca
cb:
	ex = 0
	iS = m.G1
	if iS == 2 {
		goto cf
	}
	cl = f
	cm = 25224422
	at = c
	ey = ex
cg:
	i1 = m.G1
	if i1 == 2 {
		goto ch
	}
	ez = ex
ci:
	i8 = m.G1
	if i8 == 0 {
		goto cj
	}
	co = ey
ck:
	ja = m.G1
	eA = 0
	if base.B2i32(ja == eA)|base.B2i32(ez == eA) != 0 {
		goto cl
	}
	eB = at
cm:
	jd = m.G1
	if jd == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	jn = m.G1
	if jn == 1 {
		i = ck
		j = h
		k = as
		l = f
		n = c
		o = G
		p = v
		q = d
		r = H
		s = y
		t = w
		u = 7
		goto a
	}
	cp = eC
	goto cc
cf:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 16
	iW = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(iW)))
	iX = *(*int32)(unsafe.Add(a, uint32(a7)))
	iY = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	cl = iX
	cm = iY
	at = iZ
	ey = i0
	goto cg
co:
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = 0
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 4
	jj = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cl
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = co
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 16
	eC = 0
	goto k
ch:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	ez = i7
	goto ci
cj:
	i9 = m.G0
	cn = i9 - 16
	m.G0 = cn
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = at
	co = cn
	goto ck
cl:
	m.StepsLeft = b - 1
	jb = Fn9438(m, cl, cm, at)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		goto co
	}
	eB = jb
	goto cm
cn:
	m.G0 = co + 16
	eC = eB
	goto k
cd:
	cq = *(*int32)(unsafe.Add(a, uint32(as)))
	if cq != 0 {
		ev = cp
		as = cq
		goto b8
	}
	eD = cq
	goto ce
bu:
	cs = 0
	jq = m.G1
	if jq == 2 {
		goto cp
	}
	ct = f
	cu = 25385160
	au = cs
	eE = cs
cq:
	jz = m.G1
	if jz == 2 {
		goto cr
	}
	eF = cs
cs:
	jG = m.G1
	if jG == 0 {
		goto ct
	}
	cw = eE
cu:
	jI = m.G1
	eG = 0
	if base.B2i32(jI == eG)|base.B2i32(eF == eG) != 0 {
		goto cv
	}
	eH = au
cw:
	jL = m.G1
	if jL == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	jV = m.G1
	if jV == 1 {
		i = cr
		j = h
		k = I
		l = f
		n = c
		o = G
		p = v
		q = d
		r = H
		s = y
		t = w
		u = 8
		goto a
	}
	eJ = eI
	goto bv
cp:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 16
	ju = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(ju)))
	jv = *(*int32)(unsafe.Add(a, uint32(a9)))
	jw = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	jy = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ct = jv
	cu = jw
	au = jx
	eE = jy
	goto cq
cy:
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = 0
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 4
	jR = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ct
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = cw
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 16
	eI = 0
	goto l
cr:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	eF = jF
	goto cs
ct:
	jH = m.G0
	cv = jH - 16
	m.G0 = cv
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = au
	cw = cv
	goto cu
cv:
	m.StepsLeft = b - 1
	jJ = Fn9438(m, ct, cu, au)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		goto cy
	}
	eH = jJ
	goto cw
cx:
	m.G0 = cw + 16
	eI = eH
	goto l
bw:
	jX = *(*int32)(unsafe.Add(a, uint32(y)))
	bb = jX
	goto bx
by:
	eK = 0
	jZ = m.G1
	if jZ == 2 {
		goto cz
	}
	bc = bb
	cy = eK
	cz = -1
cA:
	j7 = m.G1
	if j7 == 2 {
		goto cB
	}
	cA = eK
cC:
	ke = m.G1
	eL = 0
	if base.B2i32(ke == eL)|base.B2i32(cA == eL) != 0 {
		goto cD
	}
	be = bc
cE:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(cA == 1) != 0 {
		goto cF
	}
	eN = be
cG:
	kk = m.G1
	if kk == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ku = m.G1
	if ku == 1 {
		i = bb
		j = h
		k = I
		l = f
		n = c
		o = G
		p = v
		q = d
		r = H
		s = y
		t = w
		u = 9
		goto a
	}
	bf = eQ
	goto bz
cz:
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 - 12
	j3 = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(j3)))
	j4 = *(*int32)(unsafe.Add(a, uint32(cx)))
	j5 = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	bc = j4
	cy = j5
	cz = j6
	goto cA
n:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = eP
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + 4
	kq = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = eO
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = cz
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 12
	eQ = 0
	goto m
cB:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 4
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	cA = kd
	goto cC
cD:
	bd = 0
	m.StepsLeft = b - 1
	kf = Fn11468(m, bc, cy, cz, bd, bd, bd)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		eO = bc
		eP = bd
		goto n
	}
	be = kf
	goto cE
cF:
	m.StepsLeft = b - 1
	ki = Fn11469(m, be)
	a = m.M
	b = m.StepsLeft
	eM = 1
	kj = m.G1
	if kj == eM {
		eO = be
		eP = eM
		goto n
	}
	eN = ki
	goto cG
cH:
	eQ = eN
	goto m
bA:
	m.StepsLeft = b - 1
	kw = Fn4076(m, bf, v)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		i = bf
		j = h
		k = I
		l = f
		n = c
		o = G
		p = v
		q = d
		r = H
		s = y
		t = w
		u = 10
		goto a
	}
	bg = kw
	goto bB
bC:
	m.StepsLeft = b - 1
	kz = Fn9693(m, f, bg)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		i = bg
		j = h
		k = I
		l = f
		n = c
		o = G
		p = v
		q = d
		r = H
		s = y
		t = w
		u = 11
		goto a
	}
	cC = kz
	goto bD
bE:
	cD = 0
	kC = m.G1
	if kC == 2 {
		goto cI
	}
	cE = f
	cF = 25404856
	av = cD
	eR = cD
cJ:
	kL = m.G1
	if kL == 2 {
		goto cK
	}
	eS = cD
cL:
	kS = m.G1
	if kS == 0 {
		goto cM
	}
	cH = eR
cN:
	kU = m.G1
	eT = 0
	if base.B2i32(kU == eT)|base.B2i32(eS == eT) != 0 {
		goto cO
	}
	eU = av
cP:
	kX = m.G1
	if kX == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	k7 = m.G1
	if k7 == 1 {
		i = cC
		j = h
		k = I
		l = f
		n = c
		o = G
		p = v
		q = d
		r = H
		s = y
		t = w
		u = 12
		goto a
	}
	eW = eV
	goto bF
cI:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 16
	kG = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(kG)))
	kH = *(*int32)(unsafe.Add(a, uint32(bh)))
	kI = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	kK = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	cE = kH
	cF = kI
	av = kJ
	eR = kK
	goto cJ
cR:
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = 0
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 4
	k3 = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = cE
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = cH
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 16
	eV = 0
	goto o
cK:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 4
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	eS = kR
	goto cL
cM:
	kT = m.G0
	cG = kT - 16
	m.G0 = cG
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = av
	cH = cG
	goto cN
cO:
	m.StepsLeft = b - 1
	kV = Fn9438(m, cE, cF, av)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		goto cR
	}
	eU = kV
	goto cP
cQ:
	m.G0 = cH + 16
	eV = eU
	goto o
bG:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	eX = base.B2i32(d != bj)
	if d != bj {
		dX = eX
		h = bj
		dY = I
		dZ = G
		ag = H
		d0 = y
		goto a4
	}
	eY = eX
	eZ = bj
	goto bH
T:
	la = *(*int32)(unsafe.Add(a, uint32(w)))
	bk = la
	bl = c + 68
	goto U
V:
	m.StepsLeft = b - 1
	Fn10253(m, bk, bl)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		i = bk
		j = bl
		k = cI
		l = f
		n = c
		o = cJ
		p = v
		q = d
		r = cK
		s = cL
		t = w
		u = 13
		goto a
	}
	goto W
X:
	m.G0 = c + 80
	m.StepsLeft = b
	return
Z:
	e2 = 0
	lf = m.G1
	if lf == 2 {
		goto cS
	}
	cW = 25356075
	bm = e2
cT:
	lm = m.G1
	if lm == 2 {
		goto cU
	}
	e4 = e2
cV:
	lt = m.G1
	if lt == 0 {
		goto cW
	}
cX:
	lv = m.G1
	e6 = 0
	if base.B2i32(lv == e6)|base.B2i32(e4 == e6) != 0 {
		goto cY
	}
cZ:
	lx = m.G1
	if lx == 0 {
		goto c0
	}
c1:
	lH = m.G1
	if lH == 1 {
		i = cM
		j = cN
		k = cO
		l = cP
		n = c
		o = cQ
		p = cR
		q = cS
		r = cT
		s = cU
		t = cV
		u = 14
		goto a
	}
	goto aa
cS:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 8
	lj = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(lj)))
	lk = *(*int32)(unsafe.Add(a, uint32(e3)))
	ll = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	cW = lk
	bm = ll
	goto cT
c2:
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = 0
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 4
	lD = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = cW
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = bm
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG + 8
	goto c1
cU:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 4
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	e4 = ls
	goto cV
cW:
	lu = m.G0
	e5 = lu - 16
	m.G0 = e5
	*(*int32)(unsafe.Add(a, uint32(e5)+12)) = bm
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn5127(m, cW, bm)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		goto c2
	}
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn5140(m, aw, 25171316)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		i = bn
		j = bo
		k = bp
		l = aw
		n = bq
		o = bs
		p = bt
		q = bu
		r = bv
		s = bw
		t = bx
		u = 15
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	Fn5140(m, by, 25171316)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		i = cX
		j = cY
		k = by
		l = cZ
		n = c0
		o = c2
		p = c3
		q = c4
		r = c5
		s = c6
		t = c7
		u = 16
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bo, dF, dG, dH, dI, dJ, U, dK, dL, dM, dN, dO, dP, s, V, aR int32
	var aS, cb, bp, dQ, dR, dS, dT, dU, dV, dW, d, dX, dY, cc, c, dZ int32
	var cd, d0, d1, q, d2, bq, aT, p, d3, ce, d4, d5, cf, d6, d7, k int32
	var cg, ch, d8, ci, cj, ck, l, br, d9, bs, ea, eb, ec, ed, ee, bt int32
	var ef, eg, eh, aU, ab, cl, ei, ej, ek, el, em, en, eo, cm, ep, eq int32
	var cn, ac, er, co, es, et, J, eu, cp, cq, ev, ew, bu, cr, aV, bv int32
	var al, bw, cs, ct, ex, bx, ey, cu, by, ez, eA, eB, eC, eD, eE, bz int32
	var eF, eG, eH, cv, cw, eI, aW, eJ, eK, aX, eL, cx, eM, eN, ad, eO int32
	var W, cy, eP, cz, t, z, A, eQ, am, an, ao, eR, aY, aZ, ae, eS int32
	var eT, eU, ap, aq, eV, eW, eX, eY, bA, eZ, e0, e1, e2, e3, ar, e4 int32
	var e5, e6, e7, e8, bB, bC, a0, cA, cB, e9, fa, fb, fc, fd, fe, ff int32
	var cC, fg, fh, bD, cD, fi, fj, fk, bE, bF, fl, cE, fm, fn, cF, fo int32
	var fp, fq, fr, fs, ft, fu, as, fv, fw, fx, cG, fy, u, fz, a1, af int32
	var fA, fB, a2, cH, fC, fD, fE, fF, bG, cI, fG, bH, X, bI, a3, at int32
	var a4, fH, fI, fJ, K, L, cJ, r, fK, fL, cK, fM, fN, n, cL, cM int32
	var fO, cN, cO, cP, o, bJ, fP, bK, fQ, fR, fS, fT, fU, bL, fV, fW int32
	var fX, a5, ag, cQ, fY, fZ, f0, f1, f2, f3, f4, cR, f5, f6, cS, ah int32
	var f7, cT, f8, f9, N, ga, cU, cV, gb, gc, bM, cW, a6, bN, au, bO int32
	var cX, cY, gd, bP, ge, cZ, bQ, gf, gg, gh, gi, gj, gk, bR, gl, gm int32
	var gn, c0, gp, a7, gq, gr, a8, gs, c1, c2, gt, gu, ai, gv, Y, c3 int32
	var gw, c4, v, B, C, gx, av, aw, ax, gy, a9, ba, bb, gz, gA, gB int32
	var ay, az, aA, gC, gD, gE, gF, bS, gG, gH, gI, gJ, gK, aB, gL, gM int32
	var gN, gO, gP, bT, bU, bc, c5, c6, gQ, gR, gS, gT, gU, gV, gW, c7 int32
	var gX, gY, bV, c8, gZ, g0, g1, bW, bX, g2, c9, g3, g4, da, g5, g6 int32
	var g7, g8, g9, ha, hb, aC, hc, hd, he, db, hf, D, hg, bd, aj, hh int32
	var hi, be, dc, hj, hk, hl, hm, bY, dd, hn, aD, Z, bZ, bf, b0, ho int32
	var hp, O, w, E, P, hq, aE, hr, hs, ht, hu, hv, aF, hw, hx, hy int32
	var hz, hA, F, aG, aH, de, df, hB, hC, hD, hE, hF, hG, hH, bg, hI int32
	var hJ, dg, ak, aI, hK, hL, dh, di, b1, aJ, aK, hM, bh, b2, b3, hN int32
	var dj, hO, hP, dk, hQ, dl, hR, bi, hS, aL, aM, aN, hT, dm, hU, hV int32
	var dn, do, dp, hW, hX, hY, b4, hZ, h0, h1, b5, b6, b7, b8, h2, h3 int32
	var h4, h5, h6, h7, aO, h8, h9, ia, dq, ib, bj, ic, dr, id, ds, ie int32
	var ig, dt, ih, du, ii, e, f, g, h, i, ij, ik, il, im, in, io int32
	var aa, ip, iq, ir int32
	var is, x, aP, bk, dv, bl, dw, G, dx, Q, dy, it, dz, b9, iu, y int64
	var R, aQ, bm, dA, bn, dB, H, dC, S, dD, iv, dE, ca, iw, I, T int64
	var j int64
	bo = 0
	dF = m.G1
	if dF == 2 {
		goto r
	}
	s = l0
	V = l1
	aR = l2
	aS = l3
	cb = bo
	x = 0
	bp = bo
s:
	dQ = m.G1
	if dQ == 2 {
		goto t
	}
	d = bo
u:
	dX = m.G1
	if dX == 0 {
		goto v
	}
	c = cb
w:
	dZ = m.G1
	cd = 0
	if base.B2i32(dZ == cd)|base.B2i32(d == cd) != 0 {
		goto x
	}
	q = aR
y:
	d2 = m.G1
	if d2 == 0 {
		goto z
	}
	aT = aS
	p = bp
A:
	d3 = m.G1
	if aT != 0 {
		goto B
	}
	ce = 1
C:
	if ce != 0 {
		goto D
	}
	K = s
	L = q
	cJ = aT
	R = x
	r = p
E:
	fK = m.G1
	if fK == 0 {
		goto F
	}
	o = L
	bJ = cJ
G:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(d == 7) != 0 {
		goto H
	}
	a7 = bJ
I:
	gq = m.G1
	if gq == 0 {
		goto J
	}
	a8 = a7
	aQ = R
K:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(d == 8) != 0 {
		goto L
	}
	ai = a8
M:
	gv = m.G1
	if gv == 0 {
		goto N
	}
	v = o
	B = ai
	H = aQ
	C = r
b:
	gx = m.G1
	if gx != 0 {
		goto O
	}
	dC = base.I64_extend_i32_u(v)
P:
	av = v
	aw = B
	S = dC
	ax = C
e:
	gy = m.G1
	if gy == 0 {
		goto Q
	}
	a9 = av
	ba = aw
	bb = ax
R:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(d == 9) != 0 {
		goto S
	}
T:
	gB = m.G1
	if gB == 0 {
		goto U
	}
	ay = a9
	az = ba
	ca = S
	aA = bb
V:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(d == 10) != 0 {
		goto W
	}
X:
	gE = m.G1
	if gE == 0 {
		goto Y
	}
	I = ca
Z:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(d == 11) != 0 {
		goto aa
	}
	D = ay
ab:
	hg = m.G1
	if hg == 0 {
		goto ac
	}
	bZ = K
	bf = az
	b0 = aA
ad:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(d == 12) != 0 {
		goto ae
	}
af:
	O = bZ
	w = D
	E = bf
	T = I
	P = b0
d:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(d == 13) != 0 {
		goto ag
	}
	bj = E
ah:
	ic = m.G1
	if ic == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 32
	dJ = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(U)))
	dL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(U)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(U)+16))
	is = *(*int64)(unsafe.Add(a, uint32(U)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(U)+28))
	dP = *(*int32)(unsafe.Add(a, uint32(U)+4))
	s = dK
	V = dP
	aR = dL
	aS = dM
	cb = dN
	x = is
	bp = dO
	goto s
a:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = i
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = e
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(aa)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(aa)+28)) = h
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 32
	m.StepsLeft = b
	return 0
t:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	d = dW
	goto u
v:
	dY = m.G0
	cc = dY - 112
	m.G0 = cc
	c = cc
	goto w
x:
	m.StepsLeft = b - 1
	d0 = Fn10414(m, aR)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		e = s
		f = aR
		g = aS
		j = x
		h = bp
		i = 0
		goto a
	}
	q = d0
	goto y
z:
	bq = 0
	aT = base.B2i32(bq <= aS)
	p = base.B2i32(q == bq) | base.B2i32(q&3 != bq)
	goto A
B:
	ce = d3
	goto C
D:
	d4 = m.G1
	if d4 == 0 {
		goto aj
	}
	l = q
	br = aT
ak:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(d == 1) != 0 {
		goto al
	}
	aW = br
am:
	eJ = m.G1
	if eJ == 0 {
		goto an
	}
	aX = aW
	aP = x
ao:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(d == 2) != 0 {
		goto ap
	}
	ad = aX
aq:
	eO = m.G1
	if eO == 0 {
		goto ar
	}
	t = l
	z = ad
	G = aP
	A = p
c:
	eQ = m.G1
	if eQ != 0 {
		goto as
	}
	dx = base.I64_extend_i32_u(t)
at:
	am = t
	an = z
	Q = dx
	ao = A
f:
	eR = m.G1
	if eR == 0 {
		goto au
	}
	aY = am
	aZ = an
	ae = ao
av:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(d == 3) != 0 {
		goto aw
	}
ax:
	eU = m.G1
	if eU == 0 {
		goto ay
	}
	ap = aY
	aq = aZ
	b9 = Q
az:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(d == 4) != 0 {
		goto aA
	}
aB:
	eX = m.G1
	if eX == 0 {
		goto aC
	}
	y = b9
aD:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(d == 5) != 0 {
		goto aE
	}
	u = ap
aF:
	fz = m.G1
	if fz == 0 {
		goto aG
	}
	a3 = s
	at = aq
	a4 = ae
aH:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(d == 6) != 0 {
		goto aI
	}
aJ:
	fJ = m.G1
	if fJ == 0 {
		O = a3
		w = u
		E = at
		T = y
		P = a4
		goto d
	}
	K = a3
	L = u
	cJ = at
	R = y
	r = a4
	goto E
aj:
	if p != 0 {
		k = q
		goto i
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if d5&31 != 15 {
		k = q
		goto i
	}
	cf = *(*int32)(unsafe.Add(a, uint32(q+16)))
	d6 = base.B2i32(cf != 3)
	if cf != 3 {
		t = q
		z = d6
		G = x
		A = p
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	k = d7
i:
	cg = 0
	ch = base.B2i32(k&1 == cg)
	if ch == cg {
		goto aK
	}
	d8 = base.B2i32(k == 0)
	if k == 0 {
		t = k
		z = d8
		G = x
		A = p
		goto c
	}
	ci = k & 2
	if ci != 0 {
		t = k
		z = ci
		G = x
		A = p
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	ck = base.B2i32(cj&31 != 10)
	if cj&31 != 10 {
		t = k
		z = ck
		G = x
		A = p
		goto c
	}
	l = k
	br = ck
	goto ak
aK:
	am = k
	an = ch
	Q = base.I64_extend_i32_s(k)
	ao = p
	goto f
al:
	bs = 0
	ea = m.G1
	if ea == 2 {
		goto aL
	}
	aU = l
	ab = bs
	cl = bs
aM:
	ei = m.G1
	if ei == 2 {
		goto aN
	}
	cm = bs
aO:
	ep = m.G1
	if ep == 0 {
		goto aP
	}
	ac = cl
aQ:
	er = m.G1
	co = 0
	if base.B2i32(er == co)|base.B2i32(cm == co) != 0 {
		goto aR
	}
	J = aU
aS:
	eu = m.G1
	if eu == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cw = 1
	eI = m.G1
	if eI == cw {
		e = s
		f = l
		g = br
		j = x
		h = p
		i = cw
		goto a
	}
	aW = cv
	goto am
aL:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 12
	ee = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(bt)))
	eg = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	aU = ef
	ab = eh
	cl = eg
	goto aM
aU:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = aU
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = ac
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 12
	cv = 0
	goto j
aN:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	cm = eo
	goto aO
aP:
	eq = m.G0
	cn = eq - 16
	m.G0 = cn
	ac = cn
	goto aQ
aR:
	m.StepsLeft = b - 1
	es = Fn7704(m, aU)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto aU
	}
	J = es
	goto aS
aT:
	if J&1 != 0 {
		goto aV
	}
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	if cq&16384 == 0 {
		goto aW
	}
	bu = J + 12
	cr = int32(uint32(cq)>>15) & 511
aX:
	aV = bu
	bv = cr<<2 + bu
aY:
	al = bv
	bw = aV - bv
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(al) <= uint32(aV) {
		goto a0
	}
	cs = 4
	ct = al - cs
	ex = *(*int32)(unsafe.Add(a, uint32(ct)))
	if ex == 0 {
		al = ct
		bw = bw + cs
		goto aZ
	}
a0:
	if al == aV {
		goto a1
	}
	ey = *(*int32)(unsafe.Add(a, uint32(al-4)))
	cu = base.I32_clz(ey)
	if ab != 0 {
		goto a2
	}
a3:
	by = 0 - (bw + int32(uint32(cu)>>3))
k:
	m.G0 = ac + 16
	cv = by
	goto j
aV:
	cp = J >> 31
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = J>>1 ^ cp - cp
	aV = ac + 12
	bv = ac + 16
	goto aY
aW:
	ev = *(*int32)(unsafe.Add(a, uint32(J+16)))
	ew = *(*int32)(unsafe.Add(a, uint32(J+12)))
	bu = ev
	cr = ew
	goto aX
a1:
	bx = 0
	if ab == bx {
		by = bx
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	by = bx
	goto k
a2:
	*(*int32)(unsafe.Add(a, uint32(ab))) = cu & 7
	goto a3
an:
	eK = base.B2i32(8 < uint32(aW))
	if 8 < uint32(aW) {
		t = l
		z = eK
		G = x
		A = p
		goto c
	}
	aX = c + 104
	aP = 1
	goto ao
ap:
	cx = 1
	m.StepsLeft = b - 1
	eM = Fn4261(m, l, aX, cx, 8, 0, 64)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == cx {
		e = s
		f = l
		g = aX
		j = aP
		h = p
		i = 2
		goto a
	}
	ad = eM
	goto aq
ar:
	W = ad + 1
	switch W {
	case 0:
		goto a4
	case 1:
		am = l
		an = ad
		Q = aP
		ao = W
		goto f
	default:
	}
	eP = base.B2i32(ad != 1)
	if ad != 1 {
		t = l
		z = eP
		G = aP
		A = W
		goto c
	}
	bl = *(*int64)(unsafe.Add(a, uint32(c)+104))
	cz = base.B2i32(4611686018427387903 < uint64(bl))
	if 4611686018427387903 < uint64(bl) {
		t = l
		z = cz
		G = bl
		A = W
		goto c
	}
	dw = 1
	am = l
	an = cz
	Q = bl<<(uint(dw)%64) | dw
	ao = W
	goto f
a4:
	bk = *(*int64)(unsafe.Add(a, uint32(c)+104))
	cy = base.B2i32(4611686018427387904 < uint64(bk))
	if 4611686018427387904 < uint64(bk) {
		t = l
		z = cy
		G = bk
		A = W
		goto c
	}
	dv = 1
	am = l
	an = cy
	Q = dv - bk<<(uint(dv)%64)
	ao = W
	goto f
as:
	dx = G
	goto at
au:
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q
	dy = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dy
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = dy
	aY = c + 80
	aZ = c + 24
	ae = c + 16
	goto av
aw:
	m.StepsLeft = b - 1
	Fn10399(m, aY, aZ, ae)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		e = s
		f = aY
		g = aZ
		j = Q
		h = ae
		i = 3
		goto a
	}
	goto ax
ay:
	it = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = it
	dz = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = dz
	ap = c + 88
	aq = c + 8
	b9 = dz
	goto az
aA:
	m.StepsLeft = b - 1
	Fn10424(m, ap, aq, c)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		e = s
		f = ap
		g = aq
		j = b9
		h = ae
		i = 4
		goto a
	}
	goto aB
aC:
	iu = *(*int64)(unsafe.Add(a, uint32(c)+88))
	y = iu
	goto aD
aE:
	bA = 0
	eZ = m.G1
	if eZ == 2 {
		goto a5
	}
	bB = s
	bC = 32
	a0 = 27878784
	cA = bA
	cB = bA
a6:
	e9 = m.G1
	if e9 == 2 {
		goto a7
	}
	cC = bA
a8:
	fg = m.G1
	if fg == 0 {
		goto a9
	}
	bE = cA
	bF = cB
ba:
	fl = m.G1
	cE = 0
	if base.B2i32(fl == cE)|base.B2i32(cC == cE) != 0 {
		goto bb
	}
	cF = a0
bc:
	fo = m.G1
	if fo == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fy = m.G1
	if fy == 1 {
		e = s
		f = ap
		g = aq
		j = y
		h = ae
		i = 5
		goto a
	}
	u = cG
	goto aF
a5:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 20
	e3 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	bB = e4
	bC = e5
	a0 = e6
	cA = e8
	cB = e7
	goto a6
be:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = 0
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bB
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = bE
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 20
	cG = 0
	goto l
a7:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	cC = ff
	goto a8
a9:
	fh = m.G0
	bD = fh - 16
	m.G0 = bD
	m.StepsLeft = b - 1
	cD = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = cD
	fi = *(*int32)(unsafe.Add(a, uint32(cD+28)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi+12)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj+328)))
	bE = fk
	bF = bD
	goto ba
bb:
	m.StepsLeft = b - 1
	fm = Fn5676(m, bE, bB, bC, a0)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		goto be
	}
	cF = fm
	goto bc
bd:
	m.G0 = bF + 16
	cG = cF
	goto l
aG:
	a1 = u + 20
	af = u + 16
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if fA&1 == 0 {
		goto bf
	}
	a2 = a1
bg:
	*(*int64)(unsafe.Add(a, uint32(a2))) = 1
	*(*int32)(unsafe.Add(a, uint32(a2+20))) = 2
	cH = a2 + 28
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(cH))))
	fD = fC&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(cH))) = uint16(fD)
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if fE&1 == 0 {
		goto bh
	}
	bG = a1
bi:
	*(*int64)(unsafe.Add(a, uint32(bG))) = y
	cI = bG + 28
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(cI))))
	bH = fG & 51199
	*(*uint16)(unsafe.Add(a, uint32(cI))) = uint16(bH)
	X = base.I32_wrap_i64(y)
	if X&1 != 0 {
		O = bH
		w = u
		E = X
		T = y
		P = af
		goto d
	}
	if X == 0 {
		O = bH
		w = u
		E = X
		T = y
		P = af
		goto d
	}
	bI = X & 2
	if bI != 0 {
		O = bI
		w = u
		E = X
		T = y
		P = af
		goto d
	}
	a3 = bI
	at = X
	a4 = af
	goto aH
bf:
	fB = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = fB
	goto bg
bh:
	fF = *(*int32)(unsafe.Add(a, uint32(a1)))
	bG = fF
	goto bi
aI:
	m.StepsLeft = b - 1
	Fn5669(m, u, at)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		e = a3
		f = u
		g = at
		j = y
		h = a4
		i = 6
		goto a
	}
	goto aJ
F:
	if r != 0 {
		n = L
		goto m
	}
	fL = *(*int32)(unsafe.Add(a, uint32(L)))
	if fL&31 != 15 {
		n = L
		goto m
	}
	cK = *(*int32)(unsafe.Add(a, uint32(L+16)))
	fM = base.B2i32(cK != 3)
	if cK != 3 {
		v = L
		B = fM
		H = R
		C = r
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, uint32(L+12)))
	n = fN
m:
	cL = 0
	cM = base.B2i32(n&1 == cL)
	if cM == cL {
		goto bj
	}
	fO = base.B2i32(n == 0)
	if n == 0 {
		v = n
		B = fO
		H = R
		C = r
		goto b
	}
	cN = n & 2
	if cN != 0 {
		v = n
		B = cN
		H = R
		C = r
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(n)))
	cP = base.B2i32(cO&31 != 10)
	if cO&31 != 10 {
		v = n
		B = cP
		H = R
		C = r
		goto b
	}
	o = n
	bJ = cP
	goto G
bj:
	av = n
	aw = cM
	S = base.I64_extend_i32_s(n)
	ax = r
	goto e
H:
	bK = 0
	fQ = m.G1
	if fQ == 2 {
		goto bk
	}
	a5 = o
	ag = bK
	cQ = bK
bl:
	fY = m.G1
	if fY == 2 {
		goto bm
	}
	cR = bK
bn:
	f5 = m.G1
	if f5 == 0 {
		goto bo
	}
	ah = cQ
bp:
	f7 = m.G1
	cT = 0
	if base.B2i32(f7 == cT)|base.B2i32(cR == cT) != 0 {
		goto bq
	}
	N = a5
br:
	ga = m.G1
	if ga == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gp = m.G1
	if gp == 1 {
		e = K
		f = o
		g = bJ
		j = R
		h = r
		i = 7
		goto a
	}
	a7 = c0
	goto I
bk:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 12
	fU = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(bL)))
	fW = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	a5 = fV
	ag = fX
	cQ = fW
	goto bl
bt:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = 0
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = a5
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = ah
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 12
	c0 = 0
	goto n
bm:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	cR = f4
	goto bn
bo:
	f6 = m.G0
	cS = f6 - 16
	m.G0 = cS
	ah = cS
	goto bp
bq:
	m.StepsLeft = b - 1
	f8 = Fn7704(m, a5)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		goto bt
	}
	N = f8
	goto br
bs:
	if N&1 != 0 {
		goto bu
	}
	cV = *(*int32)(unsafe.Add(a, uint32(N)))
	if cV&16384 == 0 {
		goto bv
	}
	bM = N + 12
	cW = int32(uint32(cV)>>15) & 511
bw:
	a6 = bM
	bN = cW<<2 + bM
bx:
	au = bN
	bO = a6 - bN
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(au) <= uint32(a6) {
		goto bz
	}
	cX = 4
	cY = au - cX
	gd = *(*int32)(unsafe.Add(a, uint32(cY)))
	if gd == 0 {
		au = cY
		bO = bO + cX
		goto by
	}
bz:
	if au == a6 {
		goto bA
	}
	ge = *(*int32)(unsafe.Add(a, uint32(au-4)))
	cZ = base.I32_clz(ge)
	if ag != 0 {
		goto bB
	}
bC:
	bQ = 0 - (bO + int32(uint32(cZ)>>3))
o:
	m.G0 = ah + 16
	c0 = bQ
	goto n
bu:
	cU = N >> 31
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = N>>1 ^ cU - cU
	a6 = ah + 12
	bN = ah + 16
	goto bx
bv:
	gb = *(*int32)(unsafe.Add(a, uint32(N+16)))
	gc = *(*int32)(unsafe.Add(a, uint32(N+12)))
	bM = gb
	cW = gc
	goto bw
bA:
	bP = 0
	if ag == bP {
		bQ = bP
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	bQ = bP
	goto o
bB:
	*(*int32)(unsafe.Add(a, uint32(ag))) = cZ & 7
	goto bC
J:
	gr = base.B2i32(8 < uint32(a7))
	if 8 < uint32(a7) {
		v = o
		B = gr
		H = R
		C = r
		goto b
	}
	a8 = c + 104
	aQ = 1
	goto K
L:
	c1 = 1
	c2 = 8
	m.StepsLeft = b - 1
	gt = Fn4261(m, o, a8, c1, c2, 0, 64)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == c1 {
		e = K
		f = o
		g = a8
		j = aQ
		h = r
		i = c2
		goto a
	}
	ai = gt
	goto M
N:
	Y = ai + 1
	switch Y {
	case 0:
		goto bD
	case 1:
		av = o
		aw = ai
		S = aQ
		ax = Y
		goto e
	default:
	}
	gw = base.B2i32(ai != 1)
	if ai != 1 {
		v = o
		B = gw
		H = aQ
		C = Y
		goto b
	}
	bn = *(*int64)(unsafe.Add(a, uint32(c)+104))
	c4 = base.B2i32(4611686018427387903 < uint64(bn))
	if 4611686018427387903 < uint64(bn) {
		v = o
		B = c4
		H = bn
		C = Y
		goto b
	}
	dB = 1
	av = o
	aw = c4
	S = bn<<(uint(dB)%64) | dB
	ax = Y
	goto e
bD:
	bm = *(*int64)(unsafe.Add(a, uint32(c)+104))
	c3 = base.B2i32(4611686018427387904 < uint64(bm))
	if 4611686018427387904 < uint64(bm) {
		v = o
		B = c3
		H = bm
		C = Y
		goto b
	}
	dA = 1
	av = o
	aw = c3
	S = dA - bm<<(uint(dA)%64)
	ax = Y
	goto e
O:
	dC = H
	goto P
Q:
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = S
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = S
	dD = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dD
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = dD
	a9 = c - -64
	ba = c + 56
	bb = c + 48
	goto R
S:
	m.StepsLeft = b - 1
	Fn10399(m, a9, ba, bb)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		e = K
		f = a9
		g = ba
		j = S
		h = bb
		i = 9
		goto a
	}
	goto T
U:
	iv = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = iv
	dE = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dE
	ay = c + 72
	az = c + 40
	ca = dE
	aA = c + 32
	goto V
W:
	m.StepsLeft = b - 1
	Fn10400(m, ay, az, aA)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		e = K
		f = ay
		g = az
		j = ca
		h = aA
		i = 10
		goto a
	}
	goto X
Y:
	iw = *(*int64)(unsafe.Add(a, uint32(c)+72))
	I = iw
	goto Z
aa:
	bS = 0
	gG = m.G1
	if gG == 2 {
		goto bE
	}
	bT = K
	bU = 32
	bc = 27878784
	c5 = bS
	c6 = bS
bF:
	gQ = m.G1
	if gQ == 2 {
		goto bG
	}
	c7 = bS
bH:
	gX = m.G1
	if gX == 0 {
		goto bI
	}
	bW = c5
	bX = c6
bJ:
	g2 = m.G1
	c9 = 0
	if base.B2i32(g2 == c9)|base.B2i32(c7 == c9) != 0 {
		goto bK
	}
	da = bc
bL:
	g5 = m.G1
	if g5 == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hf = m.G1
	if hf == 1 {
		e = K
		f = ay
		g = az
		j = I
		h = aA
		i = 11
		goto a
	}
	D = db
	goto ab
bE:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 20
	gK = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(aB)))
	gM = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	bT = gL
	bU = gM
	bc = gN
	c5 = gP
	c6 = gO
	goto bF
bN:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = 0
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bT
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = bW
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 20
	db = 0
	goto p
bG:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 4
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	c7 = gW
	goto bH
bI:
	gY = m.G0
	bV = gY - 16
	m.G0 = bV
	m.StepsLeft = b - 1
	c8 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = c8
	gZ = *(*int32)(unsafe.Add(a, uint32(c8+28)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ+12)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0+328)))
	bW = g1
	bX = bV
	goto bJ
bK:
	m.StepsLeft = b - 1
	g3 = Fn5676(m, bW, bT, bU, bc)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		goto bN
	}
	da = g3
	goto bL
bM:
	m.G0 = bX + 16
	db = da
	goto p
ac:
	bd = D + 20
	aj = D + 16
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if hh&1 == 0 {
		goto bO
	}
	be = bd
bP:
	*(*int64)(unsafe.Add(a, uint32(be))) = 1
	*(*int32)(unsafe.Add(a, uint32(be+20))) = 2
	dc = be + 28
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(dc))))
	hk = hj&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(dc))) = uint16(hk)
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if hl&1 == 0 {
		goto bQ
	}
	bY = bd
bR:
	*(*int64)(unsafe.Add(a, uint32(bY))) = I
	dd = bY + 28
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(dd))))
	aD = hn & 51199
	*(*uint16)(unsafe.Add(a, uint32(dd))) = uint16(aD)
	Z = base.I32_wrap_i64(I)
	if Z&1 != 0 {
		O = aD
		w = D
		E = Z
		T = I
		P = aj
		goto d
	}
	if Z == 0 {
		O = aD
		w = D
		E = Z
		T = I
		P = aj
		goto d
	}
	if Z&2 != 0 {
		O = aD
		w = D
		E = Z
		T = I
		P = aj
		goto d
	}
	bZ = aD
	bf = Z
	b0 = aj
	goto ad
bO:
	hi = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = hi
	goto bP
bQ:
	hm = *(*int32)(unsafe.Add(a, uint32(bd)))
	bY = hm
	goto bR
ae:
	m.StepsLeft = b - 1
	Fn5669(m, D, bf)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		e = bZ
		f = D
		g = bf
		j = I
		h = b0
		i = 12
		goto a
	}
	goto af
ag:
	aE = 0
	hr = m.G1
	if hr == 2 {
		goto bS
	}
	F = w
	aG = aE
	aH = aE
	de = aE
	df = aE
bT:
	hB = m.G1
	if hB == 2 {
		goto bU
	}
	bg = aE
bV:
	hI = m.G1
	if hI == 0 {
		goto bW
	}
	ak = de
	aI = df
bX:
	hK = m.G1
	if hK == 0 {
		goto bY
	}
	b1 = aG
	aJ = aH
	aK = ak
bZ:
	hM = m.G1
	if hM == 0 {
		goto b0
	}
	b3 = b1
b1:
	hN = m.G1
	dj = 0
	if base.B2i32(hN == dj)|base.B2i32(bg == dj) != 0 {
		goto b2
	}
b3:
	hP = m.G1
	if hP == 0 {
		goto b4
	}
	dk = b3
b5:
	hQ = m.G1
	if hQ == 0 {
		goto b6
	}
	aL = dk
	aM = aJ
	aN = aK
g:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(bg == 1) != 0 {
		goto b7
	}
b8:
	hV = m.G1
	if hV == 0 {
		goto b9
	}
	dn = aL
	do = aM
	dp = aN
ca:
	hW = m.G1
	if hW == 0 {
		goto cb
	}
	b4 = dn
cc:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(bg == 2) != 0 {
		goto cd
	}
ce:
	h1 = m.G1
	if h1 == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ib = m.G1
	if ib == 1 {
		e = O
		f = w
		g = E
		j = T
		h = P
		i = 13
		goto a
	}
	bj = dq
	goto ah
bS:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 20
	hv = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = *(*int32)(unsafe.Add(a, uint32(aF)))
	hx = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	F = hw
	aG = hx
	aH = hA
	de = hy
	df = hz
	goto bT
h:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = b8
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = F
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = b6
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 20
	dq = 0
	goto q
bU:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 4
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	bg = hH
	goto bV
bW:
	hJ = m.G0
	dg = hJ - 16
	m.G0 = dg
	ak = base.B2i32(F == 0)
	aI = dg
	goto bX
bY:
	if ak != 0 {
		aL = aG
		aM = aH
		aN = ak
		goto g
	}
	if F&3 != 0 {
		aL = aG
		aM = aH
		aN = ak
		goto g
	}
	hL = *(*int32)(unsafe.Add(a, uint32(F)))
	if hL&31 != 12 {
		aL = aG
		aM = aH
		aN = ak
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(F+16)))
	di = dh & -2
	b1 = di
	aJ = dh
	aK = di
	goto bZ
b0:
	bh = b1
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bh == 27878784 {
		dk = bh
		goto b5
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(bh+52)))
	if b2 != 0 {
		bh = b2
		goto cg
	}
	b3 = b2
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn5139(m, aK, 27878784)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		b5 = b3
		b6 = aJ
		b7 = aK
		b8 = 0
		goto h
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	dl = F + 20
	if aJ&1 == 0 {
		goto ch
	}
	bi = dl
ci:
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(bi+28))))
	if hS&14336 == 6144 {
		dn = bi
		do = aJ
		dp = aK
		goto ca
	}
	m.G0 = aI + 16
	dq = bi
	goto q
ch:
	hR = *(*int32)(unsafe.Add(a, uint32(dl)))
	bi = hR
	goto ci
b7:
	m.StepsLeft = b - 1
	Fn5140(m, F, 25267674)
	a = m.M
	b = m.StepsLeft
	dm = 1
	hU = m.G1
	if hU == dm {
		b5 = aL
		b6 = aM
		b7 = aN
		b8 = dm
		goto h
	}
	goto b8
b9:
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	hX = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	hY = Fn7656(m, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI))) = hY
	b4 = hX
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn5099(m, b4, 25387114, aI)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		b5 = b4
		b6 = do
		b7 = dp
		b8 = 2
		goto h
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dr = 28
	id = int32(*(*uint16)(unsafe.Add(a, uint32(V+dr))))
	ds = bj + dr
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(ds))))
	ig = id&14336 | ie&51199
	*(*uint16)(unsafe.Add(a, uint32(ds))) = uint16(ig)
	dt = 16
	ih = *(*int32)(unsafe.Add(a, uint32(V+dt)))
	*(*int32)(unsafe.Add(a, uint32(bj+dt))) = ih
	du = 20
	ii = *(*int32)(unsafe.Add(a, uint32(V+du)))
	*(*int32)(unsafe.Add(a, uint32(bj+du))) = ii
	m.G0 = c + 112
	m.StepsLeft = b
	return w
}
func Fn10901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, dI, dJ, dK, dL, dM, D, dN, dO, dP, dQ, dR, dS, dT, dU, c int32
	var y, L, d, cj, aF, i, g, dV, dW, dX, dY, dZ, d0, d1, e, d2 int32
	var ck, E, be, d3, cl, d4, d5, d6, N, f, d7, bf, cm, cn, d8, O int32
	var co, bg, d9, ea, eb, ec, ed, ee, as, ef, eg, bh, aG, eh, cp, bi int32
	var at, aH, aI, cq, ei, ej, Y, aJ, bj, cr, ek, el, em, cs, z, en int32
	var eo, aK, Z, ep, bk, eq, er, es, A, P, ct, cu, et, cv, eu, cw int32
	var ev, cx, cy, cz, cA, aL, cB, cC, aM, ew, aa, ab, ac, ad, bl, bm int32
	var bn, bo, ex, cD, cE, ey, ez, eA, eB, eC, bp, eD, eE, eF, aN, bq int32
	var br, eG, eH, eI, eJ, eK, eL, eM, bs, eN, cF, eO, eP, bt, eQ, cG int32
	var eR, eS, cH, cI, eT, eU, eV, eW, eX, eY, bu, eZ, e0, e1, e2, e3 int32
	var au, cJ, cK, F, e4, av, e5, e6, ae, aO, e7, cL, af, cM, bv, j int32
	var e8, bw, aw, bx, cN, by, aP, cO, bz, e9, bA, bB, cP, cQ, r, k int32
	var l, bC, aQ, n, bD, cR, fa, bE, fb, o, aR, cS, fc, fd, bF, fe int32
	var cT, cU, ax, ay, aS, cV, bG, ff, cW, aT, fg, fh, bH, aU, cX, cY int32
	var az, cZ, aV, fi, bI, bJ, G, H, B, fj, fk, c0, bK, c1, bL, bM int32
	var aW, aX, ag, aA, aY, aZ, a0, a1, fl, ah, fm, fn, fo, fp, fq, a2 int32
	var fr, fs, ft, fu, a3, c2, c3, c4, fv, fw, fx, fy, fz, fA, fB, c5 int32
	var fC, fD, c6, a4, aB, bN, c7, c8, fE, a5, c9, fF, fG, a6, a7, a8 int32
	var bO, fH, da, fI, fJ, db, dc, fK, fL, fM, fN, fO, fP, fQ, a9, fR int32
	var fS, fT, dd, de, fU, ba, fV, fW, fX, fY, fZ, f0, f1, f2, bP, f3 int32
	var f4, f5, f6, f7, f8, f9, ga, df, gb, gc, gd, ge, gf, gg, gh, dg int32
	var gi, gj, gk, gl, gm, gn, gp, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var gq, dh, gr, gs, gt, gu, gv, di, gw, gx, bZ, bb, gy, gz, gA, gB int32
	var gC, gD, gE, dj, gF, gG, dk, gH, dl, gI, gJ, gK, gL, gM, gN, gO int32
	var gP, dm, gQ, gR, gS, gT, gU, b0, b1, dn, b2, b3, b4, aC, b5, aD int32
	var gV, do, dp, s, p, t, q, h, u, v, w, x, gW, gX, dq, b6 int32
	var gY, dr, gZ, g0, g1, g2, g3, b7, g4, g5, g6, b8, b9, ca, g7, g8 int32
	var g9, ha, hb, hc, hd, ds, he, bc, hf, dt, hg, hh, du, hi, hj, hk int32
	var hl, hm, hn, ho, cb, hp, hq, hr, dv, hs, ai, ht, cc, dw, dx, C int32
	var dy, dz, dA, dB, dC, hu, dD, hv, hw, aE, hx, Q, R, S, I, T int32
	var U, V, W, X, hy, hz, hA, hB, hC, hD, cd, hE, hF, hG, bd, ce int32
	var cf, hH, hI, hJ, hK, hL, hM, hN, cg, hO, dE, hP, hQ, ch, hR, dF int32
	var hS, hT, dG, dH, hU, hV, hW, hX, hY, hZ, ci, h0, h1, h2, h3, h4 int32
	var aj, ak, al, am, an, ao, ap, aq, ar, h5, h6, h7, h8, h9, ia, J int32
	var ib, ic, id int32
	_ = fe
	K = 0
	dI = m.G1
	if dI == 2 {
		goto t
	}
	c = l0
	y = l1
	L = l2
	d = l3
	cj = K
	aF = K
	i = K
	g = K
u:
	dV = m.G1
	if dV == 2 {
		goto v
	}
	e = K
w:
	d2 = m.G1
	if d2 == 0 {
		goto x
	}
	E = cj
	be = K
y:
	d3 = m.G1
	if d3 == 0 {
		goto z
	}
	cl = be
A:
	d4 = m.G1
	if d4 == 0 {
		goto B
	}
	N = L
	f = aF
C:
	d7 = m.G1
	if d7 == 0 {
		goto D
	}
	bl = y
	bm = N
	bn = E
	bo = f
E:
	ex = m.G1
	cD = 0
	if base.B2i32(ex == cD)|base.B2i32(e == cD) != 0 {
		goto F
	}
G:
	e3 = m.G1
	if e3 == 0 {
		goto H
	}
	au = bl
	cJ = bm
	cK = bn
	F = bo
I:
	e4 = m.G1
	if e4 == 0 {
		goto J
	}
	af = au
	cM = cJ
	bv = cK
	j = F
K:
	e8 = m.G1
	if e8 == 0 {
		goto L
	}
	bM = c
	aW = af
	aX = cM
	ag = d
	aA = bv
	aY = j
	aZ = i
	a0 = e
	a1 = g
M:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(a0 == 1) != 0 {
		goto N
	}
	ba = bM
O:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(a0 == 2) != 0 {
		goto P
	}
Q:
	gp = m.G1
	if gp == 0 {
		goto R
	}
	bQ = ba
	bR = aW
	bS = aX
	bT = ag
	bU = aA
	bV = aY
	bW = aZ
	bX = a0
	bY = a1
S:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(bX == 3) != 0 {
		goto T
	}
U:
	gU = m.G1
	if gU == 0 {
		goto V
	}
	b0 = bQ
	b1 = bR
	dn = bS
	b2 = bT
	b3 = bU
	b4 = bV
	aC = bW
	b5 = bX
	aD = bY
W:
	gV = m.G1
	if gV == 0 {
		goto X
	}
	dp = dn
Y:
	s = b0
	p = b1
	t = dp
	q = b2
	h = b3
	u = b4
	v = aC
	w = b5
	x = aD
a:
	gW = m.G1
	if gW == 0 {
		goto Z
	}
	b6 = s
aa:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(w == 4) != 0 {
		goto ab
	}
	ai = t
ac:
	ht = m.G1
	if ht == 0 {
		goto ad
	}
	cc = b6
	dw = p
	dx = ai
	C = q
	dy = h
	dz = u
	dA = v
	dB = w
	dC = x
ae:
	hu = m.G1
	if hu == 0 {
		goto af
	}
	Q = cc
	R = dw
	S = dx
	I = C
	T = dy
	U = dz
	V = dA
	W = dB
	X = dC
c:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(W == 5) != 0 {
		goto ag
	}
ah:
	h4 = m.G1
	if h4 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 32
	dM = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(D)))
	dO = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(D)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(D)+24))
	dT = *(*int32)(unsafe.Add(a, uint32(D)+28))
	dU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = dN
	y = dU
	L = dO
	d = dP
	cj = dQ
	aF = dR
	i = dS
	g = dT
	goto u
d:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = ar
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aj
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = aq
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 32
	m.StepsLeft = b
	return 0
v:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	e = d1
	goto w
x:
	ck = L & 255
	E = ck
	be = base.B2i32(ck == 0)
	goto y
z:
	if be != 0 {
		cc = c
		dw = y
		dx = L
		C = d
		dy = E
		dz = aF
		dA = i
		dB = e
		dC = g
		goto ae
	}
	cl = base.B2i32(L&32768 == 0)
	goto A
B:
	if cl != 0 {
		d5 = *(*int32)(unsafe.Add(a, uint32(c)))
		d6 = *(*int32)(unsafe.Add(a, uint32(c+4)))
		N = L&255 - 1
		f = d5 + d6<<2
		goto C
	}
	s = c
	p = 0
	t = L
	q = d
	h = E
	u = aF
	v = i
	w = e
	x = g
	goto a
D:
	switch N {
	case 0:
		af = y
		cM = N
		bv = E
		j = f
		goto K
	case 1:
	case 2, 4:
		bM = c
		aW = y
		aX = N
		ag = d
		aA = E
		aY = f
		aZ = i
		a0 = e
		a1 = g
		goto M
	case 3:
		au = y
		cJ = N
		cK = E
		F = f
		goto I
	default:
		bQ = c
		bR = y
		bS = N
		bT = d
		bU = E
		bV = f
		bW = i
		bX = e
		bY = g
		goto S
	}
	bf = *(*int32)(unsafe.Add(a, uint32(y+16)))
	cm = *(*int32)(unsafe.Add(a, uint32(y+8)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+4)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(cn+84))))
	if d8&31 == 2 {
		goto aj
	}
	O = y
	co = bf
	bg = cn
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9+4)))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ea+84))))
	if eb&31 == 3 {
		goto al
	}
	ee = *(*int32)(unsafe.Add(a, uint32(co-4)))
	as = ee & -4
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bg+86))))
	if ef&32 != 0 {
		goto am
	}
	bh = 0
an:
	if as == 0 {
		goto ao
	}
	if uint32(f) <= uint32(O) {
		bi = as
		goto j
	}
	aG = O
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	if eh == as {
		at = aG
		aH = as
		aI = bh
		goto k
	}
	cp = aG + 28
	if uint32(cp) < uint32(f) {
		aG = cp
		goto ap
	}
	bi = as
j:
	at = 0
	aH = bi
	aI = bh
k:
	cq = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(cq+84))))
	if ei&31 != 2 {
		O = at
		co = aH
		bg = cq
		goto ak
	}
	ej = *(*int32)(unsafe.Add(a, uint32(at+16)))
	Y = at
	aJ = aH
	bj = aI
	cr = ej
aq:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+1)))
	if ek&1 != 0 {
		s = c
		p = Y
		t = aJ
		q = d
		h = 1
		u = f
		v = i
		w = e
		x = g
		goto a
	}
	el = base.B2i32(uint32(f) <= uint32(Y))
	if uint32(f) <= uint32(Y) {
		aa = Y
		ab = aJ
		ac = el
		ad = f
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(aJ-4)))
	cs = em & -4
	z = Y
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = *(*int32)(unsafe.Add(a, uint32(z+16)))
	if cs == en {
		goto as
	}
	aM = z + 28
	ew = base.B2i32(uint32(aM) < uint32(f))
	if uint32(aM) < uint32(f) {
		z = aM
		goto ar
	}
	aa = aM
	ab = cs
	ac = ew
	ad = f
e:
	bl = aa
	bm = ab
	bn = ac
	bo = ad
	goto E
aj:
	Y = y
	aJ = bf
	bj = cm
	cr = bf
	goto aq
al:
	ec = *(*int32)(unsafe.Add(a, uint32(O+36)))
	ed = *(*int32)(unsafe.Add(a, uint32(O+44)))
	at = O + 28
	aH = ed
	aI = ec
	goto k
am:
	eg = *(*int32)(unsafe.Add(a, uint32(bg+104)))
	bh = eg
	goto an
ao:
	bi = 0
	goto j
as:
	eo = *(*int32)(unsafe.Add(a, uint32(z+8)))
	aK = *(*int32)(unsafe.Add(a, uint32(eo+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(aK+68)))
	ep = base.B2i32(Z == 0)
	if Z == 0 {
		aa = z
		ab = Z
		ac = ep
		ad = aK
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(Z)))
	eq = base.B2i32(bk == 0)
	if bk == 0 {
		aa = z
		ab = Z
		ac = eq
		ad = aK
		goto e
	}
	er = *(*int32)(unsafe.Add(a, uint32(z)))
	es = *(*int32)(unsafe.Add(a, uint32(aK)))
	A = (er - es) >> 2
	P = Z + 20
	ct = bk
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(P-16)))
	et = base.B2i32(cu != 9)
	if cu != 9 {
		aL = et
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(P-12)))
	eu = base.B2i32(bj != cv)
	if bj != cv {
		aL = eu
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(P-8)))
	ev = base.B2i32(uint32(A) <= uint32(cw))
	if uint32(A) <= uint32(cw) {
		aL = ev
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(P-4)))
	cy = base.B2i32(uint32(cx) < uint32(A))
	if uint32(cx) < uint32(A) {
		aL = cy
		goto f
	}
	cz = *(*int32)(unsafe.Add(a, uint32(P)))
	cA = base.B2i32(A != cz)
	if A != cz {
		aa = z
		ab = cA
		ac = cy
		ad = A
		goto e
	}
	s = c
	p = z
	t = cA
	q = d
	h = 2
	u = A
	v = i
	w = e
	x = g
	goto a
au:
	aa = z
	ab = cB
	ac = aL
	ad = A
	goto e
f:
	cB = P + 24
	cC = ct - 1
	if cC != 0 {
		P = cB
		ct = cC
		goto at
	}
	goto au
F:
	cE = 2
	ey = m.G1
	if ey == cE {
		goto av
	}
	aN = 25264441
	bq = d
	br = cE
aw:
	eG = m.G1
	if eG == 2 {
		goto ax
	}
	bs = 0
ay:
	eN = m.G1
	cF = 0
	if base.B2i32(eN == cF)|base.B2i32(bs == cF) != 0 {
		goto az
	}
	bt = aN
aA:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(bs == 1) != 0 {
		goto aB
	}
aC:
	eS = m.G1
	if eS == 0 {
		goto aD
	}
aE:
	e2 = m.G1
	if e2 == 1 {
		aj = c
		ak = bl
		al = bm
		am = d
		an = bn
		ao = bo
		ap = i
		aq = g
		ar = 0
		goto d
	}
	goto G
av:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 12
	eC = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(bp)))
	eE = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	aN = eD
	bq = eE
	br = eF
	goto aw
l:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = cI
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = cH
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = br
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 12
	goto aE
ax:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bs = eM
	goto ay
az:
	m.StepsLeft = b - 1
	eO = Fn11213(m, aN, bq, br)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		cH = aN
		cI = 0
		goto l
	}
	bt = eO
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5273(m, bt)
	a = m.M
	b = m.StepsLeft
	cG = 1
	eR = m.G1
	if eR == cG {
		cH = bt
		cI = cG
		goto l
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	av = 4
	e5 = *(*int32)(unsafe.Add(a, uint32(au+16)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5-av)))
	ae = e6 & -4
	if ae == 0 {
		goto aF
	}
	if uint32(F) <= uint32(au) {
		goto aG
	}
	aO = au
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aO+16)))
	if e7 == ae {
		s = c
		p = aO
		t = ae
		q = d
		h = av
		u = F
		v = i
		w = e
		x = g
		goto a
	}
	cL = aO + 28
	if uint32(cL) < uint32(F) {
		aO = cL
		goto aH
	}
	s = c
	p = 0
	t = ae
	q = d
	h = av
	u = F
	v = i
	w = e
	x = g
	goto a
aF:
	s = c
	p = 0
	t = ae
	q = d
	h = av
	u = F
	v = i
	w = e
	x = g
	goto a
aG:
	s = c
	p = 0
	t = ae
	q = d
	h = av
	u = F
	v = i
	w = e
	x = g
	goto a
L:
	bw = 0
	aw = *(*int32)(unsafe.Add(a, uint32(af+16)))
	bx = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bx&2 == bw {
		goto aI
	}
	cP = bx
	cQ = aw
	r = bw
aJ:
	if uint32(j) <= uint32(af) {
		Q = c
		R = af
		S = cP
		I = d
		T = bv
		U = j
		V = r
		W = e
		X = g
		goto c
	}
	k = af
	l = 1
	bC = cQ
	aQ = K
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(k+16)))
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if bD&2 == 0 {
		goto aL
	}
	o = n
aM:
	if bC != 0 {
		goto aN
	}
	aR = o
aO:
	cS = bD & 128
	if cS != 0 {
		ax = aR
		ay = aQ
		goto m
	}
	if o != aR {
		ax = aR
		ay = aQ
		goto m
	}
	fc = *(*int32)(unsafe.Add(a, uint32(k+8)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc+4)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(fd+84))))
	fe = base.B2i32(bF&31 == 3)
	if bF&31 == 3 {
		goto aP
	}
	cT = aQ
aQ:
	if bF&31 == 3 {
		goto aR
	}
	cU = o
aS:
	ax = cU
	ay = cT
m:
	if o != ax {
		goto aT
	}
	if bD&256 != 0 {
		goto aU
	}
	if cS != 0 {
		goto aV
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k+8)))
	fg = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg+84))))
	switch fh & 31 {
	case 0, 7:
		goto aW
	default:
		G = aT
		H = l
		B = l
	case 3:
		goto aX
	case 6:
		goto aY
	}
b:
	if ax != n {
		c1 = G
		goto n
	}
	fj = *(*int32)(unsafe.Add(a, uint32(k+8)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj+4)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(fk+84))))
	bK = base.B2i32(c0&31 != 1)
	if c0&31 != 1 {
		c1 = bK
		goto n
	}
	if r != 0 {
		Q = c
		R = k
		S = bK
		I = d
		T = H
		U = j
		V = r
		W = e
		X = n
		goto c
	}
	s = c
	p = k
	t = bK
	q = d
	h = 1
	u = j
	v = r
	w = e
	x = n
	goto a
aI:
	cN = bx
	by = aw
	aP = bw
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP != 0 {
		goto a0
	}
	cO = by
a1:
	if int32(uint32(cN&256)>>8) != 0 {
		goto a2
	}
	bz = aP
a3:
	e9 = *(*int32)(unsafe.Add(a, uint32(by-4)))
	bA = e9 & -4
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bB&2 == 0 {
		cN = bB
		by = bA
		aP = bz
		goto aZ
	}
	cP = bB
	cQ = bA
	r = bz
	goto aJ
a0:
	cO = aP
	goto a1
a2:
	bz = cO
	goto a3
a4:
	Q = c
	R = bL
	S = c1
	I = d
	T = B
	U = j
	V = r
	W = e
	X = n
	goto c
aL:
	cR = n
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = *(*int32)(unsafe.Add(a, uint32(cR-4)))
	bE = fa & -4
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if fb&2 == 0 {
		cR = bE
		goto a5
	}
	o = bE
	goto aM
aN:
	aR = bC
	goto aO
aP:
	cT = 1
	goto aQ
aR:
	cU = 0
	goto aS
aT:
	G = o
	H = l
	B = l
	goto b
aU:
	aS = 1
	if ay != 0 {
		s = c
		p = k
		t = o
		q = d
		h = aS
		u = j
		v = r
		w = e
		x = n
		goto a
	}
	cV = 0
	if o == aw {
		G = o
		H = aS
		B = cV
		goto b
	}
	bG = aw
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bG == n {
		b0 = c
		b1 = k
		dn = o
		b2 = d
		b3 = aS
		b4 = j
		aC = r
		b5 = e
		aD = n
		goto W
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bG-4)))
	cW = ff & -4
	if cW != o {
		bG = cW
		goto a6
	}
	G = o
	H = aS
	B = cV
	goto b
aV:
	G = o
	H = l
	B = l
	goto b
aX:
	G = aT
	H = l
	B = 0
	goto b
aY:
	cX = aT
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = 4
	az = *(*int32)(unsafe.Add(a, uint32(cX+cY)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(az+84))))
	aV = cZ & 31
	if base.B2i32(cZ&30 != cY)&base.B2i32(aV != 6) != 0 {
		bJ = az
		goto o
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(az+86))))
	if fi&32 == 0 {
		bJ = az
		goto o
	}
	bI = *(*int32)(unsafe.Add(a, uint32(az+104)))
	if bI != 0 {
		cX = bI
		goto a7
	}
	bJ = bI
o:
	G = bJ
	H = aV
	B = base.B2i32(aV == 0) | base.B2i32(aV == 7)
	goto b
aW:
	bH = 0
	aU = base.B2i32(l == bH)
	if l == bH {
		G = aU
		H = l
		B = bH
		goto b
	}
	if ay != 0 {
		Q = c
		R = k
		S = aU
		I = d
		T = l
		U = j
		V = r
		W = e
		X = n
		goto c
	}
	if r != 0 {
		Q = c
		R = k
		S = aU
		I = d
		T = l
		U = j
		V = r
		W = e
		X = n
		goto c
	}
	s = c
	p = k
	t = aU
	q = d
	h = 1
	u = j
	v = r
	w = e
	x = n
	goto a
n:
	bL = k + 28
	if uint32(bL) < uint32(j) {
		k = bL
		l = B
		bC = ax
		aQ = ay
		goto aK
	}
	goto a4
N:
	ah = 0
	fm = m.G1
	if fm == 2 {
		goto a8
	}
	a3 = aA
	c2 = ah
	c3 = ah
	c4 = ah
a9:
	fv = m.G1
	if fv == 2 {
		goto ba
	}
	c5 = ah
bb:
	fC = m.G1
	if fC == 0 {
		goto bc
	}
	a4 = c2
	aB = c3
	bN = c4
	c7 = ah
	c8 = ah
bd:
	fE = m.G1
	if fE == 0 {
		goto be
	}
	a8 = aB
	bO = bN
bf:
	fH = m.G1
	da = 0
	if base.B2i32(fH == da)|base.B2i32(c5 == da) != 0 {
		goto bg
	}
	db = a8
bh:
	dc = db
bi:
	fK = m.G1
	if fK == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	de = 1
	fU = m.G1
	if fU == de {
		aj = bM
		ak = aW
		al = aX
		am = ag
		an = aA
		ao = aY
		ap = aZ
		aq = a1
		ar = de
		goto d
	}
	ba = dd
	goto O
a8:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 16
	fq = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(a2)))
	fs = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a3 = fr
	c2 = fu
	c3 = fs
	c4 = ft
	goto a9
bk:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = 0
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = a3
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = a4
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 16
	dd = 0
	goto p
ba:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	c5 = fB
	goto bb
bc:
	fD = m.G0
	c6 = fD - 16
	m.G0 = c6
	a4 = c6
	aB = 2
	bN = 25227249
	c7 = 25227654
	c8 = a3 - 1
	goto bd
be:
	switch c8 {
	case 0:
		a5 = c7
		goto h
	case 1:
		goto bl
	case 2:
		goto bm
	case 3:
		goto bn
	case 4:
		a6 = aB
		a7 = bN
	default:
		dc = aB
		goto bi
	}
i:
	a8 = a6
	bO = a7
	goto bf
h:
	if ag != 10 {
		goto bo
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = c9
	fF = *(*int32)(unsafe.Add(a, uint32(c9+12)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF+4)))
	a6 = fG
	a7 = a5
	goto i
bl:
	a5 = 25245840
	goto h
bn:
	a6 = aB
	a7 = 25262013
	goto i
bm:
	a5 = 25174396
	goto h
bo:
	a6 = ag
	a7 = a5
	goto i
bg:
	m.StepsLeft = b - 1
	fI = Fn11213(m, bO, a8, a3)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto bk
	}
	db = fI
	goto bh
bj:
	m.G0 = a4 + 16
	dd = dc
	goto p
P:
	fW = m.G1
	if fW == 2 {
		goto bp
	}
	bP = ba
bq:
	f3 = m.G1
	f4 = m.G1
	if f4 == 2 {
		goto br
	}
	df = 0
bs:
	if base.B2i32(f3 == 0)|base.B2i32(df == 0) != 0 {
		goto bt
	}
bu:
	gc = m.G1
	if gc == 0 {
		goto bv
	}
bw:
	gn = m.G1
	if gn == 1 {
		aj = ba
		ak = aW
		al = aX
		am = ag
		an = aA
		ao = aY
		ap = aZ
		aq = a1
		ar = 2
		goto d
	}
	goto Q
bp:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	bP = f2
	goto bq
bx:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = 0
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	dg = 4
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + dg
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = bP
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + dg
	goto bw
br:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	df = ga
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn5297(m, bP, 6, 10)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		goto bx
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dh = 0
	gr = m.G1
	if gr == 2 {
		goto by
	}
	bZ = 25265546
	bb = dh
bz:
	gy = m.G1
	if gy == 2 {
		goto bA
	}
	dj = dh
bB:
	gF = m.G1
	if gF == 0 {
		goto bC
	}
bD:
	gH = m.G1
	dl = 0
	if base.B2i32(gH == dl)|base.B2i32(dj == dl) != 0 {
		goto bE
	}
bF:
	gJ = m.G1
	if gJ == 0 {
		goto bG
	}
bH:
	gT = m.G1
	if gT == 1 {
		aj = bQ
		ak = bR
		al = bS
		am = bT
		an = bU
		ao = bV
		ap = bW
		aq = bY
		ar = 3
		goto d
	}
	goto U
by:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 8
	gv = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(di)))
	gx = *(*int32)(unsafe.Add(a, uint32(di)+4))
	bZ = gw
	bb = gx
	goto bz
bI:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = 0
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bZ
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = bb
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 8
	goto bH
bA:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	dj = gE
	goto bB
bC:
	gG = m.G0
	dk = gG - 16
	m.G0 = dk
	*(*int32)(unsafe.Add(a, uint32(dk)+12)) = bb
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn5127(m, bZ, bb)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		goto bI
	}
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	do = base.B2i32(aC != aD)
	if aC != aD {
		Q = b0
		R = b1
		S = do
		I = b2
		T = b3
		U = b4
		V = aC
		W = b5
		X = aD
		goto c
	}
	dp = do
	goto Y
Z:
	gX = *(*int32)(unsafe.Add(a, uint32(s+12)))
	dq = gX + 16
	*(*int32)(unsafe.Add(a, uint32(dq))) = h
	b6 = dq
	goto aa
ab:
	dr = 0
	gZ = m.G1
	if gZ == 2 {
		goto bJ
	}
	b8 = 3
	b9 = dr
	ca = 16
bK:
	g7 = m.G1
	if g7 == 2 {
		goto bL
	}
	ds = dr
bM:
	he = m.G1
	if he == 0 {
		goto bN
	}
	bc = b8
bO:
	hf = m.G1
	dt = 0
	if base.B2i32(hf == dt)|base.B2i32(ds == dt) != 0 {
		goto bP
	}
	du = bc
bQ:
	hi = m.G1
	if hi == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hs = m.G1
	if hs == 1 {
		aj = b6
		ak = p
		al = t
		am = q
		an = h
		ao = u
		ap = v
		aq = x
		ar = 4
		goto d
	}
	ai = dv
	goto ac
bJ:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 12
	g3 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(b7)))
	g5 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	b8 = g4
	b9 = g5
	ca = g6
	goto bK
bS:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = 0
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = bc
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = ca
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 12
	dv = 0
	goto q
bL:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	ds = hd
	goto bM
bN:
	bc = b8<<12 | 0 | 26
	goto bO
bP:
	m.StepsLeft = b - 1
	hg = Fn5665(m, b9, bc, ca)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		goto bS
	}
	du = hg
	goto bQ
bR:
	dv = du
	goto q
ad:
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = h
	*(*int32)(unsafe.Add(a, uint32(ai+8))) = p
	*(*int32)(unsafe.Add(a, uint32(ai+4))) = q
	m.StepsLeft = b
	return ai
af:
	if C&1 != 0 {
		aE = 8
		goto g
	}
	dD = 7
	if C&254 == 14 {
		aE = dD
		goto g
	}
	if C == 0 {
		goto r
	}
	if C&2 != 0 {
		goto r
	}
	hv = *(*int32)(unsafe.Add(a, uint32(C)))
	switch hv&31 - 20 {
	case 0:
		aE = dD
		goto g
	default:
	case 6:
		goto bT
	}
r:
	aE = 6
g:
	hx = *(*int32)(unsafe.Add(a, uint32(cc+12)))
	*(*int32)(unsafe.Add(a, uint32(hx+16))) = aE
	m.StepsLeft = b
	return C
bT:
	hw = *(*int32)(unsafe.Add(a, uint32(C+12)))
	aE = hw
	goto g
ag:
	hz = m.G1
	if hz == 2 {
		goto bU
	}
	bd = 25227654
	ce = I
	cf = 1
bV:
	hH = m.G1
	if hH == 2 {
		goto bW
	}
	cg = 0
bX:
	hO = m.G1
	dE = 0
	if base.B2i32(hO == dE)|base.B2i32(cg == dE) != 0 {
		goto bY
	}
	ch = bd
bZ:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(cg == 1) != 0 {
		goto b0
	}
b1:
	hT = m.G1
	if hT == 0 {
		goto b2
	}
b3:
	h3 = m.G1
	if h3 == 1 {
		aj = Q
		ak = R
		al = S
		am = I
		an = T
		ao = U
		ap = V
		aq = X
		ar = 5
		goto d
	}
	goto ah
bU:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 12
	hD = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(cd)))
	hF = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	bd = hE
	ce = hF
	cf = hG
	goto bV
s:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = dH
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = dG
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = cf
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 12
	goto b3
bW:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	cg = hN
	goto bX
bY:
	m.StepsLeft = b - 1
	hP = Fn11213(m, bd, ce, cf)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		dG = bd
		dH = 0
		goto s
	}
	ch = hP
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn5273(m, ch)
	a = m.M
	b = m.StepsLeft
	dF = 1
	hS = m.G1
	if hS == dF {
		dG = ch
		dH = dF
		goto s
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, cY, cZ, c0, c1, c2, g, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, de, df, b, z, A, e, bx, by, aU, aV, S, bz, T, bA int32
	var U, dg, dh, di, dj, dk, dl, dm, f, dn, do, bB, dp, bC, dq, aW int32
	var d, H, ab, dr, bD, ds, dt, bE, bF, aX, ac, x, du, dv, dw, bG int32
	var dx, ad, ae, af, ag, ah, dy, dz, bH, dA, aY, dB, bI, bJ, dC, bK int32
	var bL, bM, aZ, a0, bN, u, K, v, dD, bO, ai, aj, bP, bQ, L, B int32
	var N, dE, bR, dF, dG, dH, dI, bS, ak, dJ, dK, dL, dM, dN, al, am int32
	var E, F, dO, dP, dQ, bT, bU, bV, bW, an, O, ao, P, dR, bX, dS int32
	var dT, dU, dV, bY, ap, dW, dX, aq, bZ, dY, dZ, d0, b0, d1, d2, b1 int32
	var d3, ar, as, at, au, d4, d5, d6, b2, b3, b4, a1, a2, a3, d7, d8 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, d9, b5, ea, eb, ec, ed, ee int32
	var ef, eg, b6, eh, ei, ej, ek, el, em, en, b7, eo, ep, bd, eq, b8 int32
	var b9, er, es, et, eu, ev, ew, ex, ey, ca, ez, eA, eB, eC, eD, eE int32
	var eF, av, V, W, aw, ax, ay, az, X, Y, eG, aA, eH, eI, aB, aC int32
	var aD, aE, aF, eJ, eK, cb, be, bf, bg, bh, eL, aG, aH, aI, eM, eN int32
	var eO, bi, eP, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var eQ, cp, Q, cq, G, cr, I, bj, aJ, bk, Z, eR, cs, aK, aa, eS int32
	var eT, ct, eU, cu, cv, cw, eV, cx, bl, aL, eW, eX, eY, cy, cz, cA int32
	var cB, cC, aM, aN, aO, aP, bm, aQ, eZ, aR, e0, e1, e2, e3, e4, C int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, aS, bn, bo, bp, bq, br, bs int32
	var bt, cD, fe, ff, fg, fh, fi, fj, fk, cE, fl, cF, J, cG, fm, fn int32
	var bu, cH, cI, aT, fo, cJ, fp, fq, cK, y, fr, fs, ft, fu, fv, fw int32
	var fx, fy, D, fz, fA, fB, cL, fC, bv, fD, cM, cN, cO, cP, cQ, cR int32
	var fE, cS, fF, fG, fH, fI, fJ, fK, fL, cT, fM, fN, fO, fP, fQ, fR int32
	var fS, cU, fT, fU, R, bw, fV, cV, fW, fX, fY, fZ, f0, f1, f2, f3 int32
	var cW, f4, f5, f6, f7, f8, f9, ga, h, i, j, k, l, n, o, p int32
	var q, r, s, gb, gc, gd, ge, gf, gg, t, gh, gi, gj int32
	var gk, cX, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int64
	_, _ = er, fW
	w = 0
	cY = m.G1
	if cY == 2 {
		goto e
	}
	b = l0
	z = l1
	A = l2
	e = l3
	bx = w
	by = w
	aU = w
	aV = w
	S = w
	bz = w
	T = w
	bA = w
	U = w
f:
	dg = m.G1
	if dg == 2 {
		goto g
	}
	f = w
h:
	dn = m.G1
	if dn == 0 {
		goto i
	}
	aW = bx
	d = by
	H = bz
	ab = bA
j:
	dr = m.G1
	bD = 0
	if base.B2i32(dr == bD)|base.B2i32(f == bD) != 0 {
		goto k
	}
l:
	dt = m.G1
	if dt == 0 {
		goto m
	}
	aX = aW
	ac = aU
	x = aV
n:
	du = m.G1
	if du == 0 {
		goto o
	}
	ad = aX
	ae = ac
	af = S
	ag = T
	ah = U
p:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	aY = ae
r:
	dB = m.G1
	if dB == 0 {
		goto s
	}
	bK = ad
	bL = x
	bM = af
t:
	aZ = bK
	a0 = aY
	bN = bL
	u = bM
	K = ag
	v = ah
u:
	dD = m.G1
	if dD == 0 {
		goto v
	}
	L = aZ
	B = a0
	N = bN
w:
	dE = m.G1
	if B != 0 {
		goto x
	}
	bR = 1
y:
	if bR != 0 {
		goto z
	}
A:
	dI = m.G1
	if dI == 0 {
		goto B
	}
	ak = L
C:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
E:
	dL = m.G1
	if dL == 0 {
		goto F
	}
	al = z
	am = A
	E = N
	F = K
G:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	an = al
	O = am
	ao = ak
	P = B
K:
	dR = m.G1
	if an != 0 {
		goto L
	}
	bX = 1
M:
	if bX != 0 {
		goto N
	}
	ap = ao
O:
	dW = m.G1
	dX = m.G1
	if dX != 0 {
		goto P
	}
	aq = base.B2i32(ap != 17)
Q:
	if aq != 0 {
		goto R
	}
	bZ = 1
S:
	if bZ != 0 {
		goto T
	}
U:
	d2 = m.G1
	if d2 == 0 {
		goto V
	}
	ar = aq
	as = e
	at = ap
	au = P
W:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
Y:
	d6 = m.G1
	if d6 == 0 {
		goto Z
	}
	b3 = ar
aa:
	b4 = b3
	a1 = as
	a2 = at
	a3 = au
ab:
	d7 = m.G1
	if d7 == 0 {
		goto ac
	}
	a4 = b4
	a5 = O
	a6 = a1
	a7 = a2
	a8 = a3
	a9 = E
	ba = u
	bb = F
	bc = v
ad:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 8) != 0 {
		goto ae
	}
af:
	eF = m.G1
	if eF == 0 {
		goto ag
	}
	av = a4
	V = a5
	W = a6
	aw = a7
	ax = a8
	ay = a9
	az = ba
	X = bb
	Y = bc
b:
	eG = m.G1
	if eG != 0 {
		goto ah
	}
	aA = base.B2i32(av == 0)
ai:
	eH = m.G1
	if eH == 0 {
		goto aj
	}
	aB = aA
	aC = aw
	aD = ax
	aE = ay
	aF = az
ak:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(f == 9) != 0 {
		goto al
	}
am:
	cb = aB
	be = aC
	bf = aD
	bg = aE
	bh = aF
an:
	eL = m.G1
	if eL == 0 {
		goto ao
	}
	aG = cb
	aH = V
	aI = W
ap:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(f == 10) != 0 {
		goto aq
	}
ar:
	eO = m.G1
	if eO != 0 {
		goto as
	}
	bi = 0
	eP = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cc = bi
	cd = bi
	ce = bi
	cf = eP
at:
	cg = aG
	ch = aI
	ci = cc
	cj = bf
	ck = cd
	cl = bh
	cm = ce
	cn = Y
	co = cf
au:
	eQ = m.G1
	if eQ != 0 {
		goto av
	}
	cp = 0
aw:
	Q = co
	cq = ch
	G = ci
	cr = cj
	I = ck
	bj = cl
	aJ = cm
	bk = cn
	Z = cp
ax:
	eR = m.G1
	if eR == 0 {
		goto ay
	}
	aK = cq
	aa = cr
az:
	eS = m.G1
	if eS == 0 {
		goto aA
	}
	aM = b
	aN = Z
	aO = aK
	aP = G
	bm = aa
	aQ = bj
aB:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(f == 11) != 0 {
		goto aC
	}
	bv = aM
aD:
	fD = m.G1
	if fD == 0 {
		goto aE
	}
	cM = bv
	cN = aN
	cO = aO
	cP = aP
	cQ = bm
	cR = aQ
aF:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(f == 12) != 0 {
		goto aG
	}
aH:
	ga = m.G1
	if ga == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 52
	c2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	da = *(*int32)(unsafe.Add(a, uint32(g)+32))
	db = *(*int32)(unsafe.Add(a, uint32(g)+36))
	dc = *(*int32)(unsafe.Add(a, uint32(g)+40))
	dd = *(*int32)(unsafe.Add(a, uint32(g)+44))
	de = *(*int32)(unsafe.Add(a, uint32(g)+48))
	df = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = c3
	z = df
	A = c4
	e = c5
	bx = c6
	by = c7
	aU = c8
	aV = c9
	S = da
	bz = db
	T = dc
	bA = dd
	U = de
	goto f
a:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = s
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = ab
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = r
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 52
	m.StepsLeft = c
	return 0
g:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	f = dm
	goto h
i:
	do = m.G0
	bB = do - 80
	m.G0 = bB
	dp = *(*int32)(unsafe.Add(a, uint32(b+204)))
	bC = b + 200
	dq = *(*int32)(unsafe.Add(a, uint32(bC)))
	aW = bC
	d = bB
	H = dq
	ab = dp
	goto j
k:
	m.StepsLeft = c - 1
	Fn12017(m, b)
	a = m.M
	c = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		h = b
		i = z
		j = A
		k = e
		l = aW
		n = aU
		o = aV
		p = S
		q = T
		r = U
		s = 0
		goto a
	}
	goto l
m:
	bE = *(*int32)(unsafe.Add(a, uint32(b+320)))
	bF = *(*int32)(unsafe.Add(a, uint32(b+324)))
	aX = bE
	ac = base.B2i32(bE == bF-1)
	x = bF
	goto n
o:
	if ac == 0 {
		goto aJ
	}
	dw = base.B2i32(268435456 <= uint32(x))
	if 268435456 <= uint32(x) {
		a4 = z
		a5 = A
		a6 = e
		a7 = dw
		a8 = ac
		a9 = x
		ba = S
		bb = T
		bc = U
		goto ad
	}
	bG = b + 316
	dx = *(*int32)(unsafe.Add(a, uint32(bG)))
	ad = bG
	ae = b + 16
	af = dx
	ag = x << 4
	ah = x << 3
	goto p
aJ:
	dv = *(*int32)(unsafe.Add(a, uint32(b+316)))
	aZ = aX
	a0 = dv
	bN = x
	u = S
	K = T
	v = U
	goto u
q:
	m.StepsLeft = c - 1
	dz = Fn12026(m, ae, af, ag, ah, 4)
	a = m.M
	c = m.StepsLeft
	bH = 1
	dA = m.G1
	if dA == bH {
		h = b
		i = z
		j = A
		k = e
		l = ad
		n = ae
		o = x
		p = af
		q = ag
		r = ah
		s = bH
		goto a
	}
	aY = dz
	goto r
s:
	bI = b + 324
	bJ = x << 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	*(*int32)(unsafe.Add(a, uint32(ad))) = aY
	dC = *(*int32)(unsafe.Add(a, uint32(b+320)))
	bK = dC
	bL = bJ
	bM = bI
	goto t
v:
	bO = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(b+320))) = bO
	ai = b + 328
	gk = *(*int64)(unsafe.Add(a, uint32(ai)))
	aj = a0 + bO<<3
	bP = 0
	*(*uint16)(unsafe.Add(a, uint32(aj)+6)) = uint16(bP)
	*(*int32)(unsafe.Add(a, uint32(aj))) = 10
	*(*uint8)(unsafe.Add(a, uint32(aj)+5)) = uint8(bP)
	cX = 1024
	*(*uint8)(unsafe.Add(a, uint32(aj)+4)) = uint8(base.B2i32(gk&cX == 0))
	gl = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = gl | cX
	bQ = *(*int32)(unsafe.Add(a, uint32(b+196)))
	L = bQ
	B = base.B2i32(bQ != 15)
	N = ai
	goto w
x:
	bR = dE
	goto y
z:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(f == 2) != 0 {
		goto aK
	}
aL:
	dH = m.G1
	if dH == 0 {
		av = z
		V = A
		W = e
		aw = L
		ax = B
		ay = N
		az = u
		X = K
		Y = v
		goto b
	}
	goto A
aK:
	m.StepsLeft = c - 1
	Fn12017(m, b)
	a = m.M
	c = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		h = b
		i = z
		j = A
		k = e
		l = L
		n = B
		o = N
		p = u
		q = K
		r = v
		s = 2
		goto a
	}
	goto aL
B:
	bS = base.B2i32(1 < uint32(L-129))
	if 1 < uint32(L-129) {
		av = z
		V = A
		W = e
		aw = bS
		ax = B
		ay = N
		az = u
		X = K
		Y = v
		goto b
	}
	ak = bS
	goto C
D:
	m.StepsLeft = c - 1
	Fn12017(m, b)
	a = m.M
	c = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		h = b
		i = z
		j = A
		k = e
		l = ak
		n = B
		o = N
		p = u
		q = K
		r = v
		s = 3
		goto a
	}
	goto E
F:
	dM = *(*int32)(unsafe.Add(a, uint32(b+192)))
	dN = *(*int32)(unsafe.Add(a, uint32(b+188)))
	al = d + 72
	am = (e + 1) & 65535
	E = dN
	F = dM
	goto G
H:
	m.StepsLeft = c - 1
	Fn12057(m, al, b, 8, 5, 72, am)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		h = b
		i = al
		j = am
		k = e
		l = ak
		n = B
		o = E
		p = u
		q = F
		r = v
		s = 4
		goto a
	}
	goto I
J:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+72))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b+483))))
	if bU != 0 {
		cg = bU
		ch = e
		ci = 0
		cj = B
		ck = E
		cl = u
		cm = F
		cn = v
		co = bT
		goto au
	}
	bV = b + 196
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	an = base.B2i32(bW != 15)
	O = bT
	ao = bW
	P = bV
	goto K
L:
	bX = dR
	goto M
N:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 5) != 0 {
		goto aM
	}
aN:
	dU = m.G1
	if dU != 0 {
		goto aO
	}
	dV = *(*int32)(unsafe.Add(a, uint32(P)))
	bY = dV
aP:
	ap = bY
	goto O
aM:
	m.StepsLeft = c - 1
	Fn12017(m, b)
	a = m.M
	c = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		h = b
		i = an
		j = O
		k = e
		l = ao
		n = P
		o = E
		p = u
		q = F
		r = v
		s = 5
		goto a
	}
	goto aN
aO:
	bY = ao
	goto aP
P:
	aq = an
	goto Q
R:
	bZ = dW
	goto S
T:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(f == 6) != 0 {
		goto aQ
	}
aR:
	d0 = m.G1
	if d0 == 0 {
		goto aS
	}
	goto U
aQ:
	m.StepsLeft = c - 1
	Fn12017(m, b)
	a = m.M
	c = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		h = b
		i = aq
		j = O
		k = e
		l = ap
		n = P
		o = E
		p = u
		q = F
		r = v
		s = 6
		goto a
	}
	goto aR
aS:
	b0 = b + 188
	d1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b4 = b0
	a1 = e
	a2 = d1
	a3 = P
	goto ab
V:
	b1 = *(*int32)(unsafe.Add(a, uint32(b+192)))
	d3 = *(*int32)(unsafe.Add(a, uint32(b+172)))
	ar = b + 4
	as = b + 276
	at = b1
	au = b1 - d3
	goto W
X:
	m.StepsLeft = c - 1
	Fn11712(m, ar, as, au, 0, 110)
	a = m.M
	c = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		h = b
		i = ar
		j = O
		k = as
		l = at
		n = au
		o = E
		p = u
		q = F
		r = v
		s = 7
		goto a
	}
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 0
	b2 = b + 188
	*(*int32)(unsafe.Add(a, uint32(b2))) = at
	b3 = b2
	goto aa
ac:
	d8 = *(*int32)(unsafe.Add(a, uint32(b+192)))
	Q = O
	cq = a1
	G = a2
	cr = a3
	I = E
	bj = u
	aJ = F
	bk = v
	Z = d8
	goto ax
ae:
	b5 = 0
	ea = m.G1
	if ea == 2 {
		goto aT
	}
	b6 = b5
aU:
	eh = m.G1
	if eh == 2 {
		goto aV
	}
	b7 = b5
aW:
	eo = m.G1
	if eo == 0 {
		goto aX
	}
	bd = b6
aY:
	eq = m.G1
	b8 = 0
	if base.B2i32(eq == b8)|base.B2i32(b7 == b8) != 0 {
		goto aZ
	}
a0:
	et = m.G1
	if et == 0 {
		goto a1
	}
a2:
	eE = m.G1
	if eE == 1 {
		h = b
		i = a4
		j = a5
		k = a6
		l = a7
		n = a8
		o = a9
		p = ba
		q = bb
		r = bc
		s = 8
		goto a
	}
	goto af
aT:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	b6 = eg
	goto aU
a3:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = 0
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ca = 4
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + ca
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = bd
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + ca
	goto a2
aV:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	b7 = en
	goto aW
aX:
	ep = *(*int32)(unsafe.Add(a, _consts[45]))
	bd = ep
	goto aY
aZ:
	b9 = 1
	m.StepsLeft = c - 1
	er = Fn12712(m, 25394003, 33, b9, bd)
	a = m.M
	c = m.StepsLeft
	es = m.G1
	if es == b9 {
		goto a3
	}
	goto a0
a1:
	m.StepsLeft = c - 1
	Fn12559(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	aA = av
	goto ai
aj:
	if aA != 0 {
		cb = aA
		be = aw
		bf = ax
		bg = ay
		bh = az
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25331291
	eI = *(*int32)(unsafe.Add(a, uint32(b+172)))
	gm = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = gm
	aB = b + 4
	aC = H - eI
	aD = b + 276
	aE = ab - H
	aF = d + 32
	goto ak
al:
	m.StepsLeft = c - 1
	Fn11718(m, aB, aD, aC, aE, 289, aF)
	a = m.M
	c = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		h = b
		i = aB
		j = V
		k = W
		l = aC
		n = aD
		o = aE
		p = aF
		q = X
		r = Y
		s = 9
		goto a
	}
	goto am
ao:
	aG = d + 72
	aH = V & 4
	aI = (W + 1) & 65535
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn12057(m, aG, b, 14, aH, 72, aI)
	a = m.M
	c = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		h = b
		i = aG
		j = aH
		k = aI
		l = be
		n = bf
		o = bg
		p = bh
		q = X
		r = Y
		s = 10
		goto a
	}
	goto ar
as:
	cc = be
	cd = bg
	ce = X
	cf = aH
	goto at
av:
	cp = cg
	goto aw
ay:
	cs = *(*int32)(unsafe.Add(a, uint32(b+320)))
	aK = base.B2i32(cs == 0)
	aa = cs
	goto az
aA:
	if aK != 0 {
		cM = b
		cN = Z
		cO = aK
		cP = G
		cQ = aa
		cR = bj
		goto aF
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b+316)))
	ct = eT + aa<<3
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ct+4))))
	if eU == 1 {
		goto a4
	}
a5:
	cv = 1
	*(*int32)(unsafe.Add(a, uint32(b+320))) = aa - cv
	cw = b + 28
	eV = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = eV + cv
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	bl = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aL = H - bl
	eW = *(*int32)(unsafe.Add(a, uint32(b)))
	if G == 0 {
		goto a6
	}
	cy = Z - H
a7:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = cy
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ab - H
	if I != 0 {
		goto a8
	}
	cz = 0
a9:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = cz
	if I != 0 {
		goto ba
	}
	cA = 0
bb:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cA
	if G != 0 {
		goto bc
	}
	cB = 0
bd:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cB
	if G != 0 {
		goto be
	}
	cC = 0
bf:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cC
	gq = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(d))) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gt
	aM = eW
	aN = d + 24
	aO = d + 16
	aP = d + 8
	bm = aL
	aQ = cx
	goto aB
a4:
	cu = b + 328
	gn = *(*int64)(unsafe.Add(a, uint32(cu)))
	gp = int64(*(*uint32)(unsafe.Add(a, uint32(ct))))
	*(*int64)(unsafe.Add(a, uint32(cu))) = gn & base.I64_rotl(int64(-2), gp)
	goto a5
a6:
	eX = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	eY = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	cy = eX + (eY - aL)
	goto a7
a8:
	cz = aJ - I
	goto a9
ba:
	cA = I - bl
	goto bb
bc:
	cB = Z - G
	goto bd
be:
	cC = G - bl
	goto bf
aC:
	aR = 0
	e0 = m.G1
	if e0 == 2 {
		goto bg
	}
	aS = aM
	bn = aQ
	bo = aR
	bp = aN
	bq = aO
	br = Q
	bs = aP
	bt = d
	cD = aR
bh:
	fe = m.G1
	if fe == 2 {
		goto bi
	}
	cE = aR
bj:
	fl = m.G1
	if fl == 0 {
		goto bk
	}
	J = cD
	cG = aR
bl:
	fm = m.G1
	if fm == 0 {
		goto bm
	}
bn:
	fo = m.G1
	cJ = 0
	if base.B2i32(fo == cJ)|base.B2i32(cE == cJ) != 0 {
		goto bo
	}
	cK = J
bp:
	y = cK
bq:
	fr = m.G1
	if fr == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fC = m.G1
	if fC == 1 {
		h = aM
		i = aN
		j = Q
		k = aO
		l = aP
		n = bm
		o = I
		p = aQ
		q = aJ
		r = bk
		s = 11
		goto a
	}
	bv = cL
	goto aD
bg:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 36
	e4 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(C)))
	e6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	e9 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fa = *(*int32)(unsafe.Add(a, uint32(C)+24))
	fb = *(*int32)(unsafe.Add(a, uint32(C)+28))
	fc = *(*int32)(unsafe.Add(a, uint32(C)+32))
	fd = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aS = e5
	bn = fd
	bo = e6
	bp = e7
	bq = e8
	br = e9
	bs = fa
	bt = fb
	cD = fc
	goto bh
bs:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = 0
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = bs
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = bt
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = J
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 36
	cL = 0
	goto c
bi:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	cE = fk
	goto bj
bk:
	cF = *(*int32)(unsafe.Add(a, uint32(aS)))
	J = cF
	cG = base.B2i32(cF == 0)
	goto bl
bm:
	if cG != 0 {
		goto d
	}
	fn = *(*int32)(unsafe.Add(a, uint32(J+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(J+8)))
	cH = fn - bu
	cI = J + bu
	aT = (-12 - cI) & 3
	if uint32(cH) < uint32(aT) {
		goto d
	}
	if !(uint32(cH-aT) < 44) {
		*(*int32)(unsafe.Add(a, uint32(J+8))) = aT + bu + 44
		y = aT + (cI + 12)
		goto bq
	}
d:
	goto bn
bo:
	m.StepsLeft = c - 1
	fp = Fn11646(m, aS, 44, 4)
	a = m.M
	c = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		goto bs
	}
	cK = fp
	goto bp
br:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = br
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bn
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(bo)
	fs = 46
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(fs)
	gu = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(y)+36)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(bs)))
	*(*int64)(unsafe.Add(a, uint32(y)+28)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(bq)))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = gx
	cL = y
	goto c
aE:
	m.G0 = d + 80
	m.StepsLeft = c
	return bv
aG:
	cS = 0
	fF = m.G1
	if fF == 2 {
		goto bt
	}
	cT = cS
bu:
	fM = m.G1
	if fM == 2 {
		goto bv
	}
	cU = cS
bw:
	fT = m.G1
	if fT == 0 {
		goto bx
	}
	bw = cT
by:
	fV = m.G1
	cV = 0
	if base.B2i32(fV == cV)|base.B2i32(cU == cV) != 0 {
		goto bz
	}
bA:
	fY = m.G1
	if fY == 0 {
		goto bB
	}
bC:
	f9 = m.G1
	if f9 == 1 {
		h = cM
		i = cN
		j = Q
		k = cO
		l = cP
		n = cQ
		o = I
		p = cR
		q = aJ
		r = bk
		s = 12
		goto a
	}
	goto aH
bt:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	cT = fL
	goto bu
bD:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = 0
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	cW = 4
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + cW
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = bw
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + cW
	goto bC
bv:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	cU = fS
	goto bw
bx:
	fU = m.G0
	R = fU - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 8071
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 25222413
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 25299486
	*(*int32)(unsafe.Add(a, uint32(R))) = 25342735
	bw = R
	goto by
bz:
	m.StepsLeft = c - 1
	fW = Fn12706(m, 28487072, 25402882, bw)
	a = m.M
	c = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		goto bD
	}
	goto bA
bB:
	m.StepsLeft = c - 1
	Fn12559(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
