package p107

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p97"
	"math"
	"unsafe"
)

func Fn506(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, dh, di, dj, dk, dl, K, dm, dn, do, dp, dq, c, b8, L, b9 int32
	var N, dr, ds, dt, du, dv, dw, dx, e, dy, dz, ca, w, l, dA, dB int32
	var cb, cc, ag, bc, d, dC, ah, bd, be, dD, cd, dE, dF, ce, dG, cf int32
	var cg, dH, ch, dI, O, x, dJ, dK, ci, bf, cj, dL, dM, dN, ai, aj int32
	var dO, ck, dP, dQ, dR, dS, dT, bg, dU, dV, dW, ak, al, cl, dX, dY int32
	var dZ, d0, d1, d2, d3, cm, d4, d5, cn, P, d6, co, d7, d8, bh, d9 int32
	var ea, eb, ec, cp, ed, ee, cq, bi, ef, eg, eh, ei, ej, ek, bj, el int32
	var em, en, cr, cs, eo, n, ep, ct, bk, eq, bl, er, es, et, eu, ev int32
	var bm, ew, ex, ey, am, cu, cv, ez, eA, eB, eC, eD, eE, eF, an, eG int32
	var eH, bn, q, ao, eI, cw, eJ, eK, y, eL, eM, ap, eN, eO, aq, ar int32
	var eP, cx, eQ, eR, Q, z, eS, eT, as, eU, eV, eW, bo, bp, eX, bq int32
	var br, bs, bt, eY, eZ, e0, e1, e2, e3, bu, e4, e5, e6, cy, e7, at int32
	var e8, cz, e9, au, bv, fa, fb, fc, A, cA, cB, fd, fe, cC, bw, cD int32
	var ff, fg, fh, av, aw, fi, cE, fj, fk, fl, fm, fn, bx, fo, fp, fq int32
	var ax, ay, cF, fr, fs, ft, fu, fv, fw, fx, cG, fy, fz, cH, R, fA int32
	var cI, fB, fC, by, fD, fE, fF, fG, cJ, fH, fI, cK, bz, fJ, fK, fL int32
	var fM, fN, fO, bA, fP, fQ, fR, cL, fS, o, fT, cM, bB, fU, bC, fV int32
	var fW, fX, fY, fZ, bD, f0, f1, f2, az, cN, cO, f3, f4, f5, f6, f7 int32
	var f8, f9, aA, ga, gb, bE, r, aB, gc, cP, gd, ge, B, gf, gg, aC int32
	var gh, gi, aD, aE, gj, cQ, gk, gl, S, C, gm, gn, aF, gp, gq, gr int32
	var bF, bG, gs, bH, bI, bJ, bK, gt, gu, gv, gw, gx, gy, bL, gz, gA int32
	var gB, cR, gC, aG, gD, gE, aH, aI, gF, gG, gH, u, bM, aJ, gI, gJ int32
	var cS, bN, cT, gK, gL, gM, aK, aL, gN, cU, gO, gP, gQ, gR, gS, bO int32
	var gT, gU, gV, aM, aN, cV, gW, gX, gY, gZ, g0, g1, g2, cW, g3, g4 int32
	var cX, T, g5, cY, g6, g7, bP, g8, g9, ha, hb, cZ, hc, hd, c0, bQ int32
	var he, hf, hg, hh, hi, hj, bR, hk, hl, hm, c1, hn, p, ho, c2, bS int32
	var hp, bT, hq, hr, hs, ht, hu, bU, hv, hw, hx, aO, c3, c4, hy, hz int32
	var hA, hB, hC, hD, hE, aP, hF, hG, bV, s, aQ, hH, c5, hI, hJ, D int32
	var hK, hL, aR, hM, hN, aS, aT, hO, c6, hP, hQ, U, E, hR, hS, aU int32
	var hT, hU, hV, bW, bX, hW, bY, bZ, b0, b1, hX, hY, hZ, h0, h1, h2 int32
	var b2, h3, h4, h5, c7, h6, aV, h7, h8, aW, aX, h9, ia, ib, V, aY int32
	var aZ, ic, id, c8, b3, c9, ie, ig, ih, a0, a1, ii, b4, ij, ik, il int32
	var im, in, W, io, ip, iq, ir, is, k, X, Y, da, F, it, iu, iv int32
	var iw, ix, iy, iz, Z, iA, aa, iB, iC, b5, b6, iD, db, iE, iF, G int32
	var iG, dc, iH, t, ab, iI, iJ, iK, dd, iL, iM, de, iN, b7, iO, iP int32
	var a2, iQ, iR, iS, df, dg, iT, ac, a3, a4, iU, iV, iW, a5, a6, a7 int32
	var a8, iX, iY, iZ, i0, i1, i2, ad, i3, i4, i5, i6, v, H, I, i7 int32
	var ae, a9, ba, bb, i8, i9, ja, f, g, h, i, j, jb, jc, jd, je int32
	var jf, jg, af, jh, ji, jj int32
	_ = iJ
	J = 0
	dh = m.G1
	if dh == 2 {
		goto w
	}
	c = l0
	b8 = J
	L = J
	b9 = J
	N = J
x:
	dr = m.G1
	if dr == 2 {
		goto y
	}
	e = J
z:
	dy = m.G1
	if dy == 0 {
		goto A
	}
	w = b8
	l = b9
B:
	dA = m.G1
	if dA == 0 {
		goto C
	}
	ag = w
	bc = L
	d = N
D:
	dC = m.G1
	if dC == 0 {
		goto E
	}
	be = bc
F:
	dD = m.G1
	cd = 0
	if base.B2i32(dD == cd)|base.B2i32(e == cd) != 0 {
		goto G
	}
H:
	dF = m.G1
	if dF == 0 {
		goto I
	}
	ce = be
J:
	dG = m.G1
	if dG == 0 {
		goto K
	}
	O = ag
	x = ce
L:
	dJ = m.G1
	if dJ == 0 {
		goto M
	}
	ai = O
	aj = x
N:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(e == 1) != 0 {
		goto O
	}
	n = aj
P:
	ep = m.G1
	if ep == 0 {
		goto Q
	}
	bk = ai
R:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 2) != 0 {
		goto S
	}
	at = bk
T:
	e8 = m.G1
	if e8 == 0 {
		goto U
	}
	au = c
	bv = at
V:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(e == 3) != 0 {
		goto W
	}
X:
	fc = m.G1
	if fc == 0 {
		goto Y
	}
	A = au
	cA = bv
	cB = n
Z:
	fd = m.G1
	if fd == 0 {
		goto aa
	}
	av = cA
	aw = cB
ab:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(e == 4) != 0 {
		goto ac
	}
	o = aw
ad:
	fT = m.G1
	if fT == 0 {
		goto ae
	}
	bB = av
af:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(e == 5) != 0 {
		goto ag
	}
	aG = bB
ah:
	gD = m.G1
	if gD == 0 {
		goto ai
	}
	aH = A
	aI = aG
aj:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(e == 6) != 0 {
		goto ak
	}
al:
	gH = m.G1
	if gH == 0 {
		goto am
	}
	u = aH
	bM = aI
	aJ = o
an:
	gI = m.G1
	if gI == 0 {
		goto ao
	}
	aK = bM
	aL = aJ
ap:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
	p = aL
ar:
	ho = m.G1
	if ho == 0 {
		goto as
	}
	bS = aK
at:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(e == 8) != 0 {
		goto au
	}
	aV = bS
av:
	h7 = m.G1
	if h7 == 0 {
		goto aw
	}
	aW = u
	aX = aV
ax:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(e == 9) != 0 {
		goto ay
	}
az:
	ib = m.G1
	if ib == 0 {
		goto aA
	}
	V = aW
	aY = aX
	aZ = p
e:
	ic = m.G1
	if ic == 0 {
		goto aB
	}
	a0 = aY
	a1 = aZ
aC:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(e == 10) != 0 {
		goto aD
	}
aE:
	v = V
	H = a0
	I = a1
b:
	i7 = m.G1
	if i7 == 0 {
		goto aF
	}
	ae = v
	a9 = H
	ba = I
	bb = d
f:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(e == 11) != 0 {
		goto aG
	}
aH:
	ja = m.G1
	if ja == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 20
	dl = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(K)))
	dn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	do = *(*int32)(unsafe.Add(a, uint32(K)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(K)+8))
	c = dm
	b8 = dp
	L = dq
	b9 = dn
	N = do
	goto x
a:
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = j
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 4
	jg = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(af))) = f
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = i
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 20
	m.StepsLeft = b
	return 0
y:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	e = dx
	goto z
A:
	dz = m.G0
	ca = dz - 48
	m.G0 = ca
	w = base.B2i32(c == 0)
	l = ca
	goto B
C:
	if w != 0 {
		ae = c
		a9 = w
		ba = L
		bb = N
		goto f
	}
	if c&3 != 0 {
		ae = c
		a9 = w
		ba = L
		bb = N
		goto f
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if dB&31 != 12 {
		ae = c
		a9 = w
		ba = L
		bb = N
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cc = cb & -2
	ag = cc
	bc = cc
	d = cb
	goto D
E:
	ah = bc
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 17210864 {
		ce = ah
		goto J
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	if bd != 0 {
		ah = bd
		goto aJ
	}
	be = bd
	goto F
G:
	m.StepsLeft = b - 1
	Fn3988(m, ag, 17210864)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		f = c
		g = ag
		h = be
		i = d
		j = 0
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cf = c + 20
	cg = d & 1
	if cg != 0 {
		goto aK
	}
	dH = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = dH
aL:
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(ch)+12)))
	O = cg
	x = dI
	goto L
aK:
	ch = cf
	goto aL
M:
	switch x {
	case 0:
	case 1, 2:
		v = c
		H = O
		I = x
		goto b
	case 3:
		A = c
		cA = O
		cB = x
		goto Z
	default:
		u = c
		bM = O
		aJ = x
		goto an
	}
	dK = m.G0
	ci = 16
	bf = dK - ci
	m.G0 = bf
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = cj
	dL = *(*int32)(unsafe.Add(a, uint32(cj+28)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+8)))
	m.G0 = bf + ci
	dN = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = dN
	aj = dM
	goto N
O:
	ck = 0
	dP = m.G1
	if dP == 2 {
		goto aM
	}
	ak = aj
	al = ai
	cl = ck
aN:
	dX = m.G1
	if dX == 2 {
		goto aO
	}
	cm = ck
aP:
	d4 = m.G1
	if d4 == 0 {
		goto aQ
	}
	P = cl
aR:
	d6 = m.G1
	co = 0
	if base.B2i32(d6 == co)|base.B2i32(cm == co) != 0 {
		goto aS
	}
	bh = ak
aT:
	d9 = m.G1
	if d9 == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cs = 1
	eo = m.G1
	if eo == cs {
		f = c
		g = ai
		h = aj
		i = d
		j = cs
		goto a
	}
	n = cr
	goto P
aM:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 12
	dT = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(bg)))
	dV = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	ak = dU
	al = dV
	cl = dW
	goto aN
aV:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ak
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = P
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 12
	cr = 0
	goto k
aO:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	cm = d3
	goto aP
aQ:
	d5 = m.G0
	cn = d5 - 16
	m.G0 = cn
	P = cn
	goto aR
aS:
	m.StepsLeft = b - 1
	d7 = Fn3990(m, ak, 18082768)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto aV
	}
	bh = d7
	goto aT
aU:
	if al == 3249 {
		goto aW
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bh+24)))
	cp = *(*int32)(unsafe.Add(a, uint32(ec+48)))
	if cp == 0 {
		bi = 2
		goto l
	}
	m.StepsLeft = b - 1
	ed = Fn7943(m, cp, al, P+12)
	a = m.M
	b = m.StepsLeft
	ee = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if ed != 0 {
		goto aX
	}
	cq = 2
aY:
	bi = cq
l:
	m.G0 = P + 16
	cr = bi
	goto k
aW:
	ea = *(*int32)(unsafe.Add(a, uint32(bh+24)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea+52)))
	bi = eb
	goto l
aX:
	cq = ee
	goto aY
Q:
	ct = base.B2i32(n == 2)
	if n == 2 {
		V = c
		aY = ct
		aZ = n
		goto e
	}
	bk = ct
	goto R
S:
	bl = 0
	er = m.G1
	if er == 2 {
		goto aZ
	}
	am = n
	cu = bl
	cv = bl
a0:
	ez = m.G1
	if ez == 2 {
		goto a1
	}
	an = bl
a2:
	eG = m.G1
	if eG == 0 {
		goto a3
	}
	q = cu
	ao = cv
a4:
	eI = m.G1
	cw = 0
	if base.B2i32(eI == cw)|base.B2i32(an == cw) != 0 {
		goto a5
	}
	y = am
a6:
	eL = m.G1
	if eL == 0 {
		goto a7
	}
	ap = ao
a8:
	eN = m.G1
	if eN == 0 {
		goto a9
	}
	aq = y
	ar = q
ba:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(an == 1) != 0 {
		goto bb
	}
bc:
	eR = m.G1
	if eR == 0 {
		goto bd
	}
	Q = aq
	z = ar
be:
	eS = m.G1
	if eS == 0 {
		goto bf
	}
	as = Q
bg:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(an == 2) != 0 {
		goto bh
	}
bi:
	eW = m.G1
	if eW == 0 {
		goto bj
	}
	bo = as
	bp = z
m:
	eX = m.G1
	if eX == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	e7 = m.G1
	if e7 == 1 {
		f = c
		g = bk
		h = n
		i = d
		j = 2
		goto a
	}
	at = cy
	goto T
aZ:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 12
	ev = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bm)))
	ex = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	am = ew
	cu = ey
	cv = ex
	goto a0
g:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bt
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bq
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = bs
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 12
	cy = 0
	goto n
a1:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	an = eF
	goto a2
a3:
	eH = m.G0
	bn = eH - 32
	m.G0 = bn
	q = bn
	ao = bn + 28
	goto a4
a5:
	m.StepsLeft = b - 1
	eJ = Fn5895(m, am, ao)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		bq = am
		br = q
		bs = ao
		bt = 0
		goto g
	}
	y = eJ
	goto a6
a7:
	eM = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ap = base.B2i32(eM == 0)
	goto a8
a9:
	if ap != 0 {
		Q = y
		z = q
		goto be
	}
	if 4294934527 < uint32(y) {
		bo = y
		bp = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = y
	eO = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = eO
	ar = q + 16
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn3962(m, aq, 16975469, ar)
	a = m.M
	b = m.StepsLeft
	cx = 1
	eQ = m.G1
	if eQ == cx {
		bq = aq
		br = ar
		bs = ap
		bt = cx
		goto g
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	if uint32(Q) < 65536 {
		bo = Q
		bp = z
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	eT = *(*int32)(unsafe.Add(a, _consts[2]))
	as = eT
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn3962(m, as, 16975522, z)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		bq = as
		br = z
		bs = ap
		bt = 2
		goto g
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	m.G0 = bp + 32
	cy = bo & 65535
	goto n
U:
	cz = base.B2i32(at&2 == 0)
	if at&2 == 0 {
		v = c
		H = cz
		I = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 16962156
	e9 = *(*int32)(unsafe.Add(a, _consts[3]))
	au = e9
	bv = cz
	goto V
W:
	m.StepsLeft = b - 1
	Fn3962(m, au, 16819443, l)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		f = au
		g = bv
		h = n
		i = d
		j = 3
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	fe = m.G0
	cC = 16
	bw = fe - cC
	m.G0 = bw
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = cD
	ff = *(*int32)(unsafe.Add(a, uint32(cD+28)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff+8)))
	m.G0 = bw + cC
	fh = *(*int32)(unsafe.Add(a, _consts[1]))
	av = fh
	aw = fg
	goto ab
ac:
	cE = 0
	fj = m.G1
	if fj == 2 {
		goto bl
	}
	ax = aw
	ay = av
	cF = cE
bm:
	fr = m.G1
	if fr == 2 {
		goto bn
	}
	cG = cE
bo:
	fy = m.G1
	if fy == 0 {
		goto bp
	}
	R = cF
bq:
	fA = m.G1
	cI = 0
	if base.B2i32(fA == cI)|base.B2i32(cG == cI) != 0 {
		goto br
	}
	by = ax
bs:
	fD = m.G1
	if fD == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fS = m.G1
	if fS == 1 {
		f = A
		g = av
		h = aw
		i = d
		j = 4
		goto a
	}
	o = cL
	goto ad
bl:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 12
	fn = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(bx)))
	fp = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	ax = fo
	ay = fp
	cF = fq
	goto bm
bu:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = ax
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = R
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 12
	cL = 0
	goto o
bn:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	cG = fx
	goto bo
bp:
	fz = m.G0
	cH = fz - 16
	m.G0 = cH
	R = cH
	goto bq
br:
	m.StepsLeft = b - 1
	fB = Fn3990(m, ax, 18082768)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		goto bu
	}
	by = fB
	goto bs
bt:
	if ay == 3249 {
		goto bv
	}
	fG = *(*int32)(unsafe.Add(a, uint32(by+24)))
	cJ = *(*int32)(unsafe.Add(a, uint32(fG+48)))
	if cJ == 0 {
		bz = 2
		goto p
	}
	m.StepsLeft = b - 1
	fH = Fn7943(m, cJ, ay, R+12)
	a = m.M
	b = m.StepsLeft
	fI = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if fH != 0 {
		goto bw
	}
	cK = 2
bx:
	bz = cK
p:
	m.G0 = R + 16
	cL = bz
	goto o
bv:
	fE = *(*int32)(unsafe.Add(a, uint32(by+24)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE+52)))
	bz = fF
	goto p
bw:
	cK = fI
	goto bx
ae:
	cM = base.B2i32(o == 2)
	if o == 2 {
		V = A
		aY = cM
		aZ = o
		goto e
	}
	bB = cM
	goto af
ag:
	bC = 0
	fV = m.G1
	if fV == 2 {
		goto by
	}
	az = o
	cN = bC
	cO = bC
bz:
	f3 = m.G1
	if f3 == 2 {
		goto bA
	}
	aA = bC
bB:
	ga = m.G1
	if ga == 0 {
		goto bC
	}
	r = cN
	aB = cO
bD:
	gc = m.G1
	cP = 0
	if base.B2i32(gc == cP)|base.B2i32(aA == cP) != 0 {
		goto bE
	}
	B = az
bF:
	gf = m.G1
	if gf == 0 {
		goto bG
	}
	aC = aB
bH:
	gh = m.G1
	if gh == 0 {
		goto bI
	}
	aD = B
	aE = r
bJ:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(aA == 1) != 0 {
		goto bK
	}
bL:
	gl = m.G1
	if gl == 0 {
		goto bM
	}
	S = aD
	C = aE
bN:
	gm = m.G1
	if gm == 0 {
		goto bO
	}
	aF = S
bP:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(aA == 2) != 0 {
		goto bQ
	}
bR:
	gr = m.G1
	if gr == 0 {
		goto bS
	}
	bF = aF
	bG = C
q:
	gs = m.G1
	if gs == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gC = m.G1
	if gC == 1 {
		f = A
		g = bB
		h = o
		i = d
		j = 5
		goto a
	}
	aG = cR
	goto ah
by:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 12
	fZ = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	f1 = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	az = f0
	cN = f2
	cO = f1
	goto bz
h:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = bK
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bH
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = bJ
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 12
	cR = 0
	goto r
bA:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	aA = f9
	goto bB
bC:
	gb = m.G0
	bE = gb - 32
	m.G0 = bE
	r = bE
	aB = bE + 28
	goto bD
bE:
	m.StepsLeft = b - 1
	gd = Fn5895(m, az, aB)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		bH = az
		bI = r
		bJ = aB
		bK = 0
		goto h
	}
	B = gd
	goto bF
bG:
	gg = *(*int32)(unsafe.Add(a, uint32(r)+28))
	aC = base.B2i32(gg == 0)
	goto bH
bI:
	if aC != 0 {
		S = B
		C = r
		goto bN
	}
	if 4294934527 < uint32(B) {
		bF = B
		bG = r
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = B
	gi = *(*int32)(unsafe.Add(a, _consts[2]))
	aD = gi
	aE = r + 16
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn3962(m, aD, 16975469, aE)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	gk = m.G1
	if gk == cQ {
		bH = aD
		bI = aE
		bJ = aC
		bK = cQ
		goto h
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	if uint32(S) < 65536 {
		bF = S
		bG = C
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S
	gn = *(*int32)(unsafe.Add(a, _consts[2]))
	aF = gn
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn3962(m, aF, 16975522, C)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		bH = aF
		bI = C
		bJ = aC
		bK = 2
		goto h
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	m.G0 = bG + 32
	cR = bF & 65535
	goto r
ai:
	if aG&1 == 0 {
		v = A
		H = aG
		I = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 16975294
	gE = *(*int32)(unsafe.Add(a, _consts[3]))
	aH = l + 16
	aI = gE
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3962(m, aI, 16819443, aH)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		f = aH
		g = aI
		h = o
		i = d
		j = 6
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if aJ != 65533 {
		v = u
		H = bM
		I = aJ
		goto b
	}
	gJ = m.G0
	cS = 16
	bN = gJ - cS
	m.G0 = bN
	cT = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = cT
	gK = *(*int32)(unsafe.Add(a, uint32(cT+28)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK+8)))
	m.G0 = bN + cS
	gM = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = gM
	aL = gL
	goto ap
aq:
	cU = 0
	gO = m.G1
	if gO == 2 {
		goto bU
	}
	aM = aL
	aN = aK
	cV = cU
bV:
	gW = m.G1
	if gW == 2 {
		goto bW
	}
	cW = cU
bX:
	g3 = m.G1
	if g3 == 0 {
		goto bY
	}
	T = cV
bZ:
	g5 = m.G1
	cY = 0
	if base.B2i32(g5 == cY)|base.B2i32(cW == cY) != 0 {
		goto b0
	}
	bP = aM
b1:
	g8 = m.G1
	if g8 == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hn = m.G1
	if hn == 1 {
		f = u
		g = aK
		h = aL
		i = d
		j = 7
		goto a
	}
	p = c1
	goto ar
bU:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 12
	gS = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(bO)))
	gU = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	aM = gT
	aN = gU
	cV = gV
	goto bV
b3:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = 0
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = aM
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = T
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 12
	c1 = 0
	goto s
bW:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	cW = g2
	goto bX
bY:
	g4 = m.G0
	cX = g4 - 16
	m.G0 = cX
	T = cX
	goto bZ
b0:
	m.StepsLeft = b - 1
	g6 = Fn3990(m, aM, 18082768)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		goto b3
	}
	bP = g6
	goto b1
b2:
	if aN == 3249 {
		goto b4
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bP+24)))
	cZ = *(*int32)(unsafe.Add(a, uint32(hb+48)))
	if cZ == 0 {
		bQ = 2
		goto t
	}
	m.StepsLeft = b - 1
	hc = Fn7943(m, cZ, aN, T+12)
	a = m.M
	b = m.StepsLeft
	hd = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if hc != 0 {
		goto b5
	}
	c0 = 2
b6:
	bQ = c0
t:
	m.G0 = T + 16
	c1 = bQ
	goto s
b4:
	g9 = *(*int32)(unsafe.Add(a, uint32(bP+24)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9+52)))
	bQ = ha
	goto t
b5:
	c0 = hd
	goto b6
as:
	c2 = base.B2i32(p == 2)
	if p == 2 {
		V = u
		aY = c2
		aZ = p
		goto e
	}
	bS = c2
	goto at
au:
	bT = 0
	hq = m.G1
	if hq == 2 {
		goto b7
	}
	aO = p
	c3 = bT
	c4 = bT
b8:
	hy = m.G1
	if hy == 2 {
		goto b9
	}
	aP = bT
ca:
	hF = m.G1
	if hF == 0 {
		goto cb
	}
	s = c3
	aQ = c4
cc:
	hH = m.G1
	c5 = 0
	if base.B2i32(hH == c5)|base.B2i32(aP == c5) != 0 {
		goto cd
	}
	D = aO
ce:
	hK = m.G1
	if hK == 0 {
		goto cf
	}
	aR = aQ
cg:
	hM = m.G1
	if hM == 0 {
		goto ch
	}
	aS = D
	aT = s
ci:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(aP == 1) != 0 {
		goto cj
	}
ck:
	hQ = m.G1
	if hQ == 0 {
		goto cl
	}
	U = aS
	E = aT
cm:
	hR = m.G1
	if hR == 0 {
		goto cn
	}
	aU = U
co:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(aP == 2) != 0 {
		goto cp
	}
cq:
	hV = m.G1
	if hV == 0 {
		goto cr
	}
	bW = aU
	bX = E
u:
	hW = m.G1
	if hW == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	h6 = m.G1
	if h6 == 1 {
		f = u
		g = bS
		h = p
		i = d
		j = 8
		goto a
	}
	aV = c7
	goto av
b7:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 12
	hu = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(bU)))
	hw = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	aO = hv
	c3 = hx
	c4 = hw
	goto b8
i:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = b1
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	h2 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bY
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = b0
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 12
	c7 = 0
	goto v
b9:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	aP = hE
	goto ca
cb:
	hG = m.G0
	bV = hG - 32
	m.G0 = bV
	s = bV
	aQ = bV + 28
	goto cc
cd:
	m.StepsLeft = b - 1
	hI = Fn5895(m, aO, aQ)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		bY = aO
		bZ = s
		b0 = aQ
		b1 = 0
		goto i
	}
	D = hI
	goto ce
cf:
	hL = *(*int32)(unsafe.Add(a, uint32(s)+28))
	aR = base.B2i32(hL == 0)
	goto cg
ch:
	if aR != 0 {
		U = D
		E = s
		goto cm
	}
	if 4294934527 < uint32(D) {
		bW = D
		bX = s
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = D
	hN = *(*int32)(unsafe.Add(a, _consts[2]))
	aS = hN
	aT = s + 16
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn3962(m, aS, 16975469, aT)
	a = m.M
	b = m.StepsLeft
	c6 = 1
	hP = m.G1
	if hP == c6 {
		bY = aS
		bZ = aT
		b0 = aR
		b1 = c6
		goto i
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	if uint32(U) < 65536 {
		bW = U
		bX = E
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U
	hS = *(*int32)(unsafe.Add(a, _consts[2]))
	aU = hS
	goto co
cp:
	m.StepsLeft = b - 1
	Fn3962(m, aU, 16975522, E)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		bY = aU
		bZ = E
		b0 = aR
		b1 = 2
		goto i
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	m.G0 = bX + 32
	c7 = bW & 65535
	goto v
aw:
	if aV&1 == 0 {
		v = u
		H = aV
		I = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 16975225
	h8 = *(*int32)(unsafe.Add(a, _consts[3]))
	aW = l + 32
	aX = h8
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn3962(m, aX, 16819443, aW)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		f = aW
		g = aX
		h = p
		i = d
		j = 9
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	id = m.G0
	c8 = 16
	b3 = id - c8
	m.G0 = b3
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = c9
	ie = *(*int32)(unsafe.Add(a, uint32(c9+28)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie+8)))
	m.G0 = b3 + c8
	ih = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = ih
	a1 = ig
	goto aC
aD:
	b4 = 0
	ij = m.G1
	if ij == 2 {
		goto ct
	}
	k = a1
	X = a0
	Y = 1
	da = b4
	F = b4
cu:
	it = m.G1
	if it == 2 {
		goto cv
	}
	Z = b4
cw:
	iA = m.G1
	if iA != 0 {
		goto cx
	}
	aa = base.B2i32(k == 0)
cy:
	iB = m.G1
	if iB == 0 {
		goto cz
	}
	b6 = aa
cA:
	iD = m.G1
	db = 0
	if base.B2i32(iD == db)|base.B2i32(Z == db) != 0 {
		goto cB
	}
	G = b6
cC:
	iG = m.G1
	if iG == 0 {
		goto cD
	}
	t = k
	ab = F
cE:
	iI = m.G1
	if iI|ab == 0 {
		goto cF
	}
	iK = m.G1
	if t != 0 {
		goto cG
	}
	dd = 1
cH:
	if dd != 0 {
		goto cI
	}
	a2 = t
cJ:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(Z == 2) != 0 {
		goto cK
	}
	df = a2
cL:
	dg = df
cM:
	iT = m.G1
	if iT == 0 {
		goto c
	}
	ac = dg
	a3 = G
	a4 = ab
j:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(Z == 3) != 0 {
		goto cN
	}
cO:
	iW = m.G1
	if iW == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i6 = m.G1
	if i6 == 1 {
		f = V
		g = a0
		h = a1
		i = d
		j = 10
		goto a
	}
	goto aE
ct:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 20
	in = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(in)))
	io = *(*int32)(unsafe.Add(a, uint32(W)))
	ip = *(*int32)(unsafe.Add(a, uint32(W)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(W)+12))
	ir = *(*int32)(unsafe.Add(a, uint32(W)+16))
	is = *(*int32)(unsafe.Add(a, uint32(W)+4))
	k = io
	X = is
	Y = ip
	da = iq
	F = ir
	goto cu
d:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = a8
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	i2 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = a5
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = a7
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 20
	goto c
cv:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 4
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	Z = iz
	goto cw
cx:
	aa = da
	goto cy
cz:
	if aa != 0 {
		ac = k
		a3 = aa
		a4 = F
		goto j
	}
	if k&3 != 0 {
		ac = k
		a3 = aa
		a4 = F
		goto j
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	b5 = iC & 8
	if b5 != 0 {
		ac = k
		a3 = b5
		a4 = F
		goto j
	}
	b6 = b5
	goto cA
cB:
	m.StepsLeft = b - 1
	iE = Fn3990(m, k, 18082768)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		a5 = k
		a6 = b6
		a7 = F
		a8 = 0
		goto d
	}
	G = iE
	goto cC
cD:
	dc = *(*int32)(unsafe.Add(a, uint32(G+24)))
	if X != 3249 {
		iH = *(*int32)(unsafe.Add(a, uint32(dc+48)))
		t = iH
		ab = base.B2i32(Y != 2)
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(dc+52))) = Y
	goto c
cF:
	if t == 0 {
		dg = t
		goto cM
	}
	m.StepsLeft = b - 1
	iJ = Fn7946(m, t, X)
	a = m.M
	b = m.StepsLeft
	goto c
cG:
	dd = iK
	goto cH
cI:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(Z == 1) != 0 {
		goto cQ
	}
	b7 = t
cR:
	iO = m.G1
	if iO == 0 {
		goto cS
	}
cT:
	a2 = b7
	goto cJ
cQ:
	m.StepsLeft = b - 1
	iM = Fn7938(m, 0)
	a = m.M
	b = m.StepsLeft
	de = 1
	iN = m.G1
	if iN == de {
		a5 = t
		a6 = G
		a7 = ab
		a8 = de
		goto d
	}
	b7 = iM
	goto cR
cS:
	iP = *(*int32)(unsafe.Add(a, uint32(G+24)))
	*(*int32)(unsafe.Add(a, uint32(iP+48))) = b7
	goto cT
cK:
	m.StepsLeft = b - 1
	iR = Fn7944(m, a2, X, Y)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		a5 = a2
		a6 = G
		a7 = ab
		a8 = 2
		goto d
	}
	df = iR
	goto cL
cN:
	m.StepsLeft = b - 1
	Fn4071(m, ac)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		a5 = ac
		a6 = a3
		a7 = a4
		a8 = 3
		goto d
	}
	goto cO
cP:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.G0 = l + 48
	m.StepsLeft = b
	return v
aG:
	m.StepsLeft = b - 1
	Fn3989(m, ae, 16851687)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		f = ae
		g = a9
		h = ba
		i = bb
		j = 11
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, bi, bj, bk, bl, bm, p, bn, bo, bp, bq, br, b, e, d, az int32
	var t, bs, bt, bu, bv, bw, bx, by, f, bz, u, bA, v, bB, aA, O int32
	var aB, bC, bD, P, bE, aC, bF, w, Q, R, aD, bG, S, aE, T, aF int32
	var U, bH, bI, q, bJ, bK, aG, bL, bM, V, bN, W, X, Y, bO, aH int32
	var aI, Z, bP, aJ, aa, bQ, aK, bR, bS, aL, aM, aN, aO, aP, ab, l int32
	var bT, ac, aQ, ad, x, bU, aR, aS, ae, n, bV, af, bW, aT, bX, y int32
	var bY, bZ, ag, b0, b1, b2, z, b3, b4, aU, A, ah, b5, B, b6, ai int32
	var b7, b8, aj, b9, ca, aV, cb, ak, aW, al, cc, C, cd, am, ce, cf int32
	var D, cg, ch, aX, E, aY, aZ, an, ci, cj, ao, ck, F, a0, a1, ap int32
	var G, cl, cm, cn, H, co, cp, a2, a3, a4, cq, a5, cr, aq, I, cs int32
	var J, ar, as, a6, ct, at, a7, au, a8, av, cu, cv, r, cw, cx, a9 int32
	var cy, cz, K, ba, cA, L, bb, bc, aw, cB, ax, bd, cC, cD, ay, cE int32
	var be, bf, cF, bg, cG, bh, o, cH, g, h, i, j, k, cI, cJ, cK int32
	var cL, cM, cN, s, cO, cP, cQ int32
	N = 0
	bi = m.G1
	if bi == 2 {
		goto f
	}
	b = l0
	e = l1
	d = l2
	az = N
	t = N
g:
	bs = m.G1
	if bs == 2 {
		goto h
	}
	f = N
i:
	bz = m.G1
	if bz != 0 {
		goto j
	}
	u = base.B2i32(d == 0)
k:
	bA = m.G1
	if bA == 0 {
		goto l
	}
	v = u
m:
	bB = m.G1
	aA = 0
	if base.B2i32(bB == aA)|base.B2i32(f == aA) != 0 {
		goto n
	}
	P = t
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
	aJ = v
	aa = P
q:
	bQ = m.G1
	if bQ == 0 {
		goto r
	}
	aM = e
	aN = aJ
	aO = aa
s:
	aP = aM
	ab = aN
	l = aO
t:
	bT = m.G1
	if bT == 0 {
		goto u
	}
	ad = aP
	x = ab
v:
	bU = m.G1
	if bU == 0 {
		goto w
	}
	ae = ad
	n = x
x:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	y = ae
z:
	bY = m.G1
	if bY == 0 {
		goto A
	}
	ag = y
B:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	z = ag
D:
	b3 = m.G1
	if b3 == 0 {
		goto E
	}
	aU = z
F:
	A = aU
	ah = n
c:
	b5 = m.G1
	if b5 != 0 {
		goto G
	}
	B = 0
H:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
	aj = A
J:
	b9 = m.G1
	if b9 == 0 {
		goto K
	}
	ak = aj
	aW = B
	al = l
L:
	cc = m.G1
	if cc != 0 {
		goto M
	}
	C = 0
N:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
	D = d
P:
	cg = m.G1
	if cg == 0 {
		goto Q
	}
	aX = D
R:
	E = ak
	aY = aX
	aZ = C
	an = al
S:
	ci = m.G1
	if ci == 0 {
		goto T
	}
	ao = aY
U:
	ck = m.G1
	if ck|ao == 0 {
		goto V
	}
	ap = ao
	G = aZ
W:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
	H = ap
Y:
	co = m.G1
	if co == 0 {
		goto Z
	}
	a2 = H
aa:
	a3 = a2
	a4 = G
ab:
	cq = m.G1
	if cq == 0 {
		goto ac
	}
	aq = a3
	I = a4
ad:
	cs = m.G1
	if cs == 0 {
		goto ae
	}
	bc = aq
	aw = I
af:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 6) != 0 {
		goto ag
	}
	ay = b
ah:
	cE = m.G1
	if cE == 0 {
		goto ai
	}
	be = ay
	bf = aw
aj:
	cF = m.G1
	if cF == 0 {
		goto ak
	}
al:
	bg = bf
am:
	cG = m.G1
	if cG != 0 {
		goto an
	}
	bh = 0
ao:
	o = bh
b:
	cH = m.G1
	if cH == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 20
	bm = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+16))
	br = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = bn
	e = br
	d = bo
	az = bp
	t = bq
	goto g
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = k
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = j
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 20
	m.StepsLeft = c
	return 0
h:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	f = by
	goto i
j:
	u = az
	goto k
l:
	if u != 0 {
		aJ = u
		aa = t
		goto q
	}
	v = 0
	goto m
n:
	O = 1
	aB = 0
	m.StepsLeft = c - 1
	bC = Fn586(m, b, 16912589, O, O, aB)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == O {
		g = e
		h = d
		i = v
		j = t
		k = aB
		goto a
	}
	P = bC
	goto o
p:
	if P == 0 {
		o = v
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aC == bF {
		goto aq
	}
	W = aC
ar:
	X = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	Y = W + 4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	bO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aH = 0
	if aH < X {
		goto as
	}
	aI = aH
at:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bO + aI
	Z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Z + 1
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if bP == 8 {
		aP = e
		ab = Y
		l = Z
		goto t
	}
	E = e
	aY = d
	aZ = Y
	an = Z
	goto S
au:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	m.StepsLeft = c
	return 0
aq:
	w = b + 116
	Q = b + 124
	R = b + 120
	aD = 0
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	aE = bG - S
	if 1073741822 < aE {
		V = aD
		goto d
	}
	T = 1
	aF = aE << (uint(T) % 32)
	if uint32(aF) <= uint32(T) {
		goto av
	}
	U = aF
aw:
	if S != 0 {
		goto ax
	}
	m.StepsLeft = c - 1
	bI = Fn9833(m, U)
	a = m.M
	c = m.StepsLeft
	q = bI
ay:
	if q == 0 {
		V = aD
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = q + (bJ - bK)
	aG = 1
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(R))) = q + (bL-bM)<<(uint(aG)%32)
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	V = aG
d:
	if V == 0 {
		goto au
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	W = bN
	goto ar
av:
	U = T
	goto aw
ax:
	m.StepsLeft = c - 1
	bH = Fn9836(m, S, U)
	a = m.M
	c = m.StepsLeft
	q = bH
	goto ay
as:
	aI = X
	goto at
r:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	bR = base.B2i32(aK != 8)
	if aK != 8 {
		ak = e
		aW = bR
		al = aa
		goto L
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aM = aL
	aN = bS
	aO = aL - 1
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	ac = ab - 4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	ad = aQ
	x = ac
	goto v
w:
	if d != 0 {
		A = ad
		ah = x
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aS = base.B2i32(aR == 0)
	if aR == 0 {
		A = aS
		ah = x
		goto c
	}
	ae = aS
	n = 0
	goto x
y:
	af = 0
	m.StepsLeft = c - 1
	bW = Fn586(m, b, 16956976, af, af, af)
	a = m.M
	c = m.StepsLeft
	aT = 1
	bX = m.G1
	if bX == aT {
		g = ae
		h = d
		i = n
		j = l
		k = aT
		goto a
	}
	y = bW
	goto z
A:
	bZ = base.B2i32(y == 0)
	if y == 0 {
		o = n
		goto b
	}
	ag = bZ
	goto B
C:
	m.StepsLeft = c - 1
	b1 = Fn585(m, b)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		g = ag
		h = d
		i = n
		j = l
		k = 2
		goto a
	}
	z = b1
	goto D
E:
	b4 = base.B2i32(z == 0)
	if z == 0 {
		o = n
		goto b
	}
	aU = b4
	goto F
G:
	B = ah
	goto H
I:
	ai = 0
	m.StepsLeft = c - 1
	b7 = Fn586(m, b, 16912549, ai, ai, ai)
	a = m.M
	c = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		g = A
		h = d
		i = B
		j = l
		k = 3
		goto a
	}
	aj = b7
	goto J
K:
	if aj == 0 {
		o = B
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aV = ca - 4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	cb = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	m.StepsLeft = c
	return 1
M:
	C = aW
	goto N
O:
	am = 0
	m.StepsLeft = c - 1
	ce = Fn586(m, b, 16956976, am, am, am)
	a = m.M
	c = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		g = ak
		h = d
		i = C
		j = al
		k = 4
		goto a
	}
	D = ce
	goto P
Q:
	ch = base.B2i32(D == 0)
	if D == 0 {
		o = C
		goto b
	}
	aX = ch
	goto R
T:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ao = cj
	goto U
V:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	a1 = base.B2i32(a0 <= F)
	if a0 <= F {
		a3 = a1
		a4 = F
		goto ab
	}
	ap = a1
	G = F
	goto W
X:
	m.StepsLeft = c - 1
	cm = Fn585(m, b)
	a = m.M
	c = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		g = E
		h = ap
		i = G
		j = an
		k = 5
		goto a
	}
	H = cm
	goto Y
Z:
	cp = base.B2i32(H == 0)
	if H == 0 {
		bg = G
		goto am
	}
	a2 = cp
	goto aa
ac:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aq = a5
	I = base.B2i32(a5 != cr)
	goto ad
ae:
	if I == 0 {
		goto az
	}
	L = aq
	bb = I
aA:
	*(*int32)(unsafe.Add(a, uint32(L))) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L + 4
	bc = L
	aw = bb
	goto af
az:
	J = b + 84
	ar = b + 92
	as = b + 88
	a6 = 0
	ct = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	a7 = ct - at
	if 1073741822 < a7 {
		K = a6
		goto e
	}
	au = 1
	a8 = a7 << (uint(au) % 32)
	if uint32(a8) <= uint32(au) {
		goto aB
	}
	av = a8
aC:
	if at != 0 {
		goto aD
	}
	m.StepsLeft = c - 1
	cv = Fn9833(m, av)
	a = m.M
	c = m.StepsLeft
	r = cv
aE:
	if r == 0 {
		K = a6
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ar)))
	cx = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = r + (cw - cx)
	a9 = 1
	cy = *(*int32)(unsafe.Add(a, uint32(as)))
	cz = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(as))) = r + (cy-cz)<<(uint(a9)%32)
	*(*int32)(unsafe.Add(a, uint32(J))) = r
	K = a9
e:
	ba = base.B2i32(K == 0)
	if K == 0 {
		be = b
		bf = ba
		goto aj
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ar)))
	L = cA
	bb = ba
	goto aA
aB:
	av = au
	goto aC
aD:
	m.StepsLeft = c - 1
	cu = Fn9836(m, at, av)
	a = m.M
	c = m.StepsLeft
	r = cu
	goto aE
ag:
	ax = 0
	bd = 1
	m.StepsLeft = c - 1
	cC = Fn584(m, b, E, ax, bd, ax, ax)
	a = m.M
	c = m.StepsLeft
	cD = m.G1
	if cD == bd {
		g = E
		h = bc
		i = aw
		j = an
		k = 6
		goto a
	}
	ay = cC
	goto ah
ai:
	m.StepsLeft = c
	return ay
ak:
	*(*int32)(unsafe.Add(a, uint32(be))) = 1
	goto al
an:
	bh = bg
	goto ao
ap:
	m.StepsLeft = c
	return o
}
func Fn590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var L, bm, bn, bo, bp, bq, k, br, bs, bt, bu, bv, b, l, N, O int32
	var P, bw, bx, by, bz, bA, bB, bC, n, bD, Q, bE, aC, bF, w, R int32
	var S, aD, bG, T, aE, U, aF, V, bH, bI, o, bJ, bK, aG, bL, bM int32
	var W, bN, X, p, Y, bO, bP, aH, aI, aJ, bQ, bR, aK, aL, bS, bT int32
	var aM, bU, x, Z, e, bV, aN, bW, bX, aa, bY, ab, bZ, aO, b0, f int32
	var j, b1, b2, aP, aQ, b3, b4, b5, aR, aS, aT, b6, aU, b7, b8, aV int32
	var aW, aX, b9, aY, ca, cb, y, q, cc, aZ, cd, ac, z, ce, A, B int32
	var r, a0, cf, ad, a1, ae, a2, af, cg, ch, s, ci, cj, a3, ck, cl int32
	var C, a4, cm, ag, a5, a6, a7, ah, ai, aj, cn, a8, D, co, cp, ak int32
	var cq, al, a9, ba, bb, cr, d, i, g, h, cs, t, ct, am, cu, cv int32
	var an, cw, bc, cx, ao, ap, cy, E, aq, ar, bd, cz, as, be, at, bf int32
	var au, cA, cB, u, cC, cD, bg, cE, cF, av, cG, F, bh, aw, bi, cH int32
	var ax, bj, cI, cJ, ay, cK, az, bk, cL, aA, aB, cM, bl, cN, G, H int32
	var I, J, K, cO, cP, cQ, cR, cS, cT, v, cU, cV, cW int32
	L = 0
	bm = m.G1
	if bm == 2 {
		goto h
	}
	b = l0
	l = l1
	N = l2
	O = L
	P = L
i:
	bw = m.G1
	if bw == 2 {
		goto j
	}
	n = L
k:
	bD = m.G1
	if bD != 0 {
		goto l
	}
	Q = base.B2i32(N == 0)
m:
	bE = m.G1
	if bE == 0 {
		goto n
	}
	x = Q
	Z = O
	e = P
o:
	bV = m.G1
	aN = 0
	if base.B2i32(bV == aN)|base.B2i32(n == aN) != 0 {
		goto p
	}
	aa = Z
q:
	bY = m.G1
	if bY != 0 {
		goto r
	}
	ab = base.B2i32(aa == 0)
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	f = x
	j = ab
u:
	b1 = m.G1
	if b1 == 0 {
		goto v
	}
	ac = f
	z = j
w:
	ce = m.G1
	if ce == 0 {
		goto x
	}
	ah = ac
	ai = z
	aj = e
y:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
	ak = b
A:
	cq = m.G1
	if cq == 0 {
		goto B
	}
	al = ak
	a9 = ah
	ba = ai
	bb = aj
C:
	cr = m.G1
	if cr == 0 {
		goto D
	}
	d = al
	i = a9
	g = ba
	h = bb
a:
	cs = m.G1
	if cs != 0 {
		goto E
	}
	t = 0
F:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(n == 2) != 0 {
		goto G
	}
	an = g
H:
	cw = m.G1
	if cw == 0 {
		goto I
	}
	ao = an
	ap = h
J:
	cy = m.G1
	if cy == 0 {
		goto K
	}
	aw = t
	bi = ao
L:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(n == 3) != 0 {
		goto M
	}
	ay = d
N:
	cK = m.G1
	if cK == 0 {
		goto O
	}
	az = ay
	bk = aw
P:
	cL = m.G1
	if cL == 0 {
		goto Q
	}
R:
	aA = az
	aB = bk
d:
	cM = m.G1
	if cM == 0 {
		goto S
	}
	bl = aA
T:
	cN = m.G1
	if cN == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 20
	bq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	bs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b = br
	l = bv
	N = bs
	O = bt
	P = bu
	goto i
b:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = K
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(v))) = G
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = J
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
	m.StepsLeft = c
	return 0
j:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	n = bC
	goto k
l:
	Q = N
	goto m
n:
	if Q == 0 {
		goto V
	}
	aI = O
	aJ = P
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if bQ == 10 {
		goto X
	}
	x = 0
	Z = aI
	e = aJ
	goto o
V:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aC == bF {
		goto Y
	}
	X = aC
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X + 4
	p = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(X))) = p
	Y = 0
	bO = base.B2i32(p < Y)
	if p < Y {
		goto aa
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aH = p + bP
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aH
	aI = p
	aJ = bO
	goto W
Y:
	w = b + 116
	R = b + 124
	S = b + 120
	aD = 0
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	aE = bG - T
	if 1073741822 < aE {
		W = aD
		goto e
	}
	U = 1
	aF = aE << (uint(U) % 32)
	if uint32(aF) <= uint32(U) {
		goto ac
	}
	V = aF
ad:
	if T != 0 {
		goto ae
	}
	m.StepsLeft = c - 1
	bI = Fn9833(m, V)
	a = m.M
	c = m.StepsLeft
	o = bI
af:
	if o == 0 {
		W = aD
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(R))) = o + (bJ - bK)
	aG = 1
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(S))) = o + (bL-bM)<<(uint(aG)%32)
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	W = aG
e:
	if W == 0 {
		bl = b
		goto T
	}
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	X = bN
	goto Z
ac:
	V = U
	goto ad
ae:
	m.StepsLeft = c - 1
	bH = Fn9836(m, T, V)
	a = m.M
	c = m.StepsLeft
	o = bH
	goto af
aa:
	aH = Y
	goto ab
X:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aK = 4
	aL = bR - aK
	bS = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	bT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aM = bT - aK
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	bU = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bU
	m.StepsLeft = c
	return 1
p:
	m.StepsLeft = c - 1
	bW = Fn585(m, b)
	a = m.M
	c = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		G = b
		H = x
		I = Z
		J = e
		K = 0
		goto b
	}
	aa = bW
	goto q
r:
	ab = aa
	goto s
t:
	if ab != 0 {
		aA = b
		aB = x
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	f = aO
	j = b0 - 5
	goto u
v:
	switch j {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	default:
		d = b
		i = f
		g = j
		h = e
		goto a
	case 4:
		goto aj
	}
c:
	cc = base.B2i32(128 < uint32(q))
	if 128 < uint32(q) {
		d = b
		i = cc
		g = y
		h = e
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ac = aZ
	z = base.B2i32(aZ != cd)
	goto w
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aW = base.B2i32(aV-f < 112)
	if aV-f < 112 {
		d = b
		i = f
		g = aW
		h = e
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+56))
	b9 = base.B2i32(aX != 10)
	if aX != 10 {
		d = b
		i = b9
		g = aW
		h = e
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+200))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+188))
	y = aY
	q = aY + (ca + cb)
	goto c
ai:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aS = base.B2i32(aR-f < 112)
	if aR-f < 112 {
		d = b
		i = f
		g = aS
		h = e
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+56))
	b6 = base.B2i32(aT != 8)
	if aT != 8 {
		d = b
		i = b6
		g = aS
		h = e
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+208))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	y = aU
	q = aU + (b7 + b8)
	goto c
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if aP != 0 {
		d = b
		i = aP
		g = j
		h = e
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+216))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	y = aQ
	q = aQ + (b3 + (b4 + b5))
	goto c
ag:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	y = j
	q = b2
	goto c
x:
	if z == 0 {
		goto ak
	}
	ag = ac
	a5 = z
	a6 = e
al:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 15
	a7 = ag + 4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	ah = a7
	ai = a5
	aj = a6
	goto y
ak:
	A = b + 84
	B = b + 92
	r = b + 88
	a0 = 0
	cf = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	a1 = cf - ad
	if 1073741822 < a1 {
		C = a0
		goto f
	}
	ae = 1
	a2 = a1 << (uint(ae) % 32)
	if uint32(a2) <= uint32(ae) {
		goto am
	}
	af = a2
an:
	if ad != 0 {
		goto ao
	}
	m.StepsLeft = c - 1
	ch = Fn9833(m, af)
	a = m.M
	c = m.StepsLeft
	s = ch
ap:
	if s == 0 {
		C = a0
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(B)))
	cj = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = s + (ci - cj)
	a3 = 1
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	cl = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(r))) = s + (ck-cl)<<(uint(a3)%32)
	*(*int32)(unsafe.Add(a, uint32(A))) = s
	C = a3
f:
	a4 = base.B2i32(C == 0)
	if C == 0 {
		al = b
		a9 = B
		ba = a4
		bb = r
		goto C
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)))
	ag = cm
	a5 = a4
	a6 = r
	goto al
am:
	af = ae
	goto an
ao:
	m.StepsLeft = c - 1
	cg = Fn9836(m, ad, af)
	a = m.M
	c = m.StepsLeft
	s = cg
	goto ap
z:
	a8 = 0
	D = 1
	m.StepsLeft = c - 1
	co = Fn584(m, b, l, a8, a8, D, D)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == D {
		G = b
		H = ah
		I = ai
		J = aj
		K = D
		goto b
	}
	ak = co
	goto A
B:
	m.StepsLeft = c
	return ak
D:
	*(*int32)(unsafe.Add(a, uint32(al))) = 1
	m.StepsLeft = c
	return 0
E:
	t = i
	goto F
G:
	am = 1
	m.StepsLeft = c - 1
	cu = Fn586(m, d, 16939142, am, 0, am)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == am {
		G = d
		H = t
		I = g
		J = h
		K = 2
		goto b
	}
	an = cu
	goto H
I:
	if an == 0 {
		aA = d
		aB = t
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+92))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ao = bc
	ap = base.B2i32(bc != cx)
	goto J
K:
	if ap == 0 {
		goto aq
	}
	F = ao
ar:
	*(*int32)(unsafe.Add(a, uint32(F))) = 16
	bh = F + 4
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bh
	aw = bh
	bi = F
	goto L
aq:
	E = d + 84
	aq = d + 92
	ar = d + 88
	bd = 0
	cz = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	be = cz - as
	if 1073741822 < be {
		av = bd
		goto g
	}
	at = 1
	bf = be << (uint(at) % 32)
	if uint32(bf) <= uint32(at) {
		goto as
	}
	au = bf
at:
	if as != 0 {
		goto au
	}
	m.StepsLeft = c - 1
	cB = Fn9833(m, au)
	a = m.M
	c = m.StepsLeft
	u = cB
av:
	if u == 0 {
		av = bd
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aq)))
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = u + (cC - cD)
	bg = 1
	cE = *(*int32)(unsafe.Add(a, uint32(ar)))
	cF = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = u + (cE-cF)<<(uint(bg)%32)
	*(*int32)(unsafe.Add(a, uint32(E))) = u
	av = bg
g:
	if av == 0 {
		az = d
		bk = t
		goto P
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aq)))
	F = cG
	goto ar
as:
	au = at
	goto at
au:
	m.StepsLeft = c - 1
	cA = Fn9836(m, as, au)
	a = m.M
	c = m.StepsLeft
	u = cA
	goto av
M:
	ax = 0
	bj = 1
	m.StepsLeft = c - 1
	cI = Fn584(m, d, l, ax, ax, bj, ax)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == bj {
		G = d
		H = aw
		I = bi
		J = ap
		K = 3
		goto b
	}
	ay = cI
	goto N
O:
	m.StepsLeft = c
	return ay
Q:
	*(*int32)(unsafe.Add(a, uint32(az))) = 1
	goto R
S:
	m.StepsLeft = c
	return aB
U:
	*(*int32)(unsafe.Add(a, uint32(bl))) = 1
	m.StepsLeft = c
	return 0
}
func Fn796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ao, ap, aq, ar, as, g, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, e, k, f, o, p, l, H, I, U, V, aD, aE, aF, aG, aH int32
	var aI, aJ, w, aK, aL, aM, h, r, aN, W, aO, aP, X, Y, Z, x int32
	var i, aQ, aa, aR, aS, J, aT, y, z, aU, A, B, aV, ab, ac, ad int32
	var t, C, u, D, aW, aX, ae, aY, d, aZ, af, a0, ag, a1, ah, a2 int32
	var a3, K, E, n, q, F, a4, a5, L, a6, a7, a8, c, a9, ai, ba int32
	var aj, bb, ak, bc, bd, al, be, bf, G, N, bg, v, O, P, Q, R int32
	var S, T, bh, bi, bj, bk, bl, bm, j, bn, bo, bp int32
	var am, bq, br, bs, bt, bu, an, bv, bw, bx, by int64
	s = 0
	ao = m.G1
	if ao == 2 {
		goto h
	}
	e = l0
	k = l1
	f = l2
	o = l3
	p = l4
	l = l5
	H = s
	I = s
	U = s
	V = s
i:
	aD = m.G1
	if aD == 2 {
		goto j
	}
	w = s
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	h = U
	r = V
m:
	aN = m.G1
	W = 0
	if base.B2i32(aN == W)|base.B2i32(w == W) != 0 {
		goto n
	}
o:
	aP = m.G1
	if aP == 0 {
		goto p
	}
	x = H
	i = I
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	t = k
	C = x
	u = h
	D = r
s:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(w == 1) != 0 {
		goto t
	}
	d = i
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	K = t
	E = C
	n = d
	q = u
	F = D
f:
	a4 = m.G1
	if a4 == 0 {
		goto w
	}
	L = K
x:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(w == 2) != 0 {
		goto y
	}
	c = E
z:
	a9 = m.G1
	if a9 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 40
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	av = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+24))
	az = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+36))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = at
	k = aC
	f = au
	o = av
	p = aw
	l = ax
	H = ay
	I = az
	U = aA
	V = aB
	goto i
b:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = T
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = S
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 40
	m.StepsLeft = b
	return 0
j:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	w = aJ
	goto k
l:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+84))
	h = aM
	r = aL
	goto m
n:
	m.StepsLeft = b - 1
	Fn797(m, e, f)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		O = k
		P = H
		Q = I
		R = h
		S = r
		T = 0
		goto b
	}
	goto o
p:
	X = 22
	if k == 148 {
		goto B
	}
	Y = 23
C:
	if k == 3665 {
		goto D
	}
	Z = Y
E:
	x = base.B2i32(f == 0)
	i = Z
	goto q
B:
	Y = X
	goto C
D:
	Z = X
	goto E
r:
	if x != 0 {
		K = k
		E = x
		n = i
		q = h
		F = r
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = base.B2i32(i != int32(uint32(aa)>>8)&127)
	if i != int32(uint32(aa)>>8)&127 {
		K = k
		E = aR
		n = i
		q = h
		F = r
		goto f
	}
	if f != r {
		goto c
	}
	if h == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != int32(uint32(aS)>>8)&127 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if J == 0 {
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	if int32(uint32(aT)>>8)&127 != i {
		A = J
		B = h
		goto d
	}
c:
	y = f
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if z == 0 {
		goto H
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if int32(uint32(aU)>>8)&127 == i {
		y = z
		goto G
	}
	A = z
	B = y
d:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+204))
	ab = 22
	if k == 148 {
		goto I
	}
	ac = 23
J:
	if k == 3665 {
		goto K
	}
	ad = ac
L:
	t = ad
	C = A
	u = B
	D = aV
	goto s
F:
	A = 0
	B = h
	goto d
H:
	A = 0
	B = y
	goto d
I:
	ac = ab
	goto J
K:
	ad = ab
	goto L
t:
	m.StepsLeft = b - 1
	aX = Fn5837(m, D, t, 48)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aY = m.G1
	if aY == ae {
		O = t
		P = C
		Q = i
		R = u
		S = D
		T = ae
		goto b
	}
	d = aX
	goto u
v:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = am
	*(*int64)(unsafe.Add(a, uint32(d+12))) = am
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t << 8 & 32512
	bq = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	af = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = af + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = a0 & 32767
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = 15
	*(*int32)(unsafe.Add(a, uint32(d))) = ag | a1<<(uint(ah)%32)
	bs = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bt
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = d
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ag | a2<<(uint(ah)%32)
	bu = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = f
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = a3
	m.StepsLeft = b
	return f
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+204))
	L = a5
	goto x
y:
	m.StepsLeft = b - 1
	a7 = Fn5837(m, L, n, 48)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		O = L
		P = E
		Q = n
		R = q
		S = F
		T = 2
		goto b
	}
	c = a7
	goto z
A:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = an
	*(*int64)(unsafe.Add(a, uint32(c+12))) = an
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n << 8 & 32512
	bv = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	ai = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = ai + 1
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = ba & 32767
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = 15
	*(*int32)(unsafe.Add(a, uint32(c))) = aj | bb<<(uint(ak)%32)
	bx = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = by
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = c
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj | bc<<(uint(ak)%32)
	if o != F {
		goto e
	}
	if q == 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if n != int32(uint32(bd)>>8)&127 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if al == 0 {
		v = q
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(al)))
	if n != int32(uint32(be)>>8)&127 {
		v = q
		goto a
	}
e:
	if o == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if n != int32(uint32(bf)>>8)&127 {
		goto g
	}
	G = o
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if N == 0 {
		v = G
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(N)))
	if n == int32(uint32(bg)>>8)&127 {
		G = N
		goto M
	}
	v = G
a:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = v
	m.StepsLeft = b
	return c
g:
	v = c
	goto a
}
func Fn890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var F, ag, ah, ai, aj, ak, r, al, am, an, ao, ap, j, c, b, h int32
	var I, aq, ar, as, at, au, av, aw, s, ax, ay, p, az, aA, J, v int32
	var K, L, aB, N, aC, aD, G, aE, q, aF, aG, w, aH, aI, O, aJ int32
	var f, aK, P, Q, aL, aM, n, R, aN, S, aO, aP, aQ, o, x, aR int32
	var aS, aT, d, aU, T, H, aV, aW, aX, U, aY, V, aZ, y, z, W int32
	var a0, X, a1, i, a2, Y, a3, Z, a4, a5, a6, aa, a7, ab, k, l int32
	var t, a8, a9, A, ba, bb, bc, g, bd, ac, be, bf, B, C, D, E int32
	var bg, bh, bi, bj, bk, bl, u, bm, bn, bo int32
	var ad, bp, bq, ae, br, bs, bt, bu, bv, bw, af, bx, by int64
	F = 0
	ag = m.G1
	if ag == 2 {
		goto e
	}
	j = l0
	c = l1
	b = l2
	h = l3
	I = F
f:
	aq = m.G1
	if aq == 2 {
		goto g
	}
	s = F
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	p = I
j:
	az = m.G1
	aA = m.G1
	if aA != 0 {
		goto k
	}
	switch p {
	case 0:
		y = j
		z = h
		W = p
		goto c
	case 1:
		n = j
		R = p
		goto d
	default:
		k = j
		l = h
		t = p
	case 3:
		goto l
	}
a:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	A = t
n:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(s == 3) != 0 {
		goto o
	}
	g = A
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	am = *(*int32)(unsafe.Add(a, uint32(r)+4))
	an = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+16))
	j = al
	c = am
	b = an
	h = ao
	I = ap
	goto f
b:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = E
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(u))) = B
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = D
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
	m.StepsLeft = e
	return 0
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	s = aw
	goto h
i:
	if b != 0 {
		ay = *(*int32)(unsafe.Add(a, uint32(c)))
		p = int32(uint32(ay)>>8)&127 - 76
		goto j
	}
	m.StepsLeft = e
	return c
c:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	k = y
	l = z
	t = W
	goto a
d:
	aN = m.G1
	if aN == 0 {
		goto s
	}
	o = h
	x = R
t:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(s == 2) != 0 {
		goto u
	}
	d = x
v:
	aU = m.G1
	if aU == 0 {
		goto w
	}
	y = n
	z = o
	W = d
	goto c
k:
	v = p
	K = F
x:
	if K != 0 {
		goto y
	}
	L = 1
z:
	if L != 0 {
		goto A
	}
	q = j
B:
	aF = m.G1
	if aF == 0 {
		goto C
	}
	w = v
D:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(s == 1) != 0 {
		goto E
	}
	f = w
F:
	aK = m.G1
	if aK == 0 {
		goto G
	}
	n = q
	R = f
	goto d
l:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	v = J
	K = base.B2i32(J == 0)
	goto x
y:
	L = az
	goto z
A:
	aB = m.G1
	N = 0
	if base.B2i32(aB == N)|base.B2i32(s == N) != 0 {
		goto H
	}
	G = j
I:
	aE = m.G1
	if aE == 0 {
		goto J
	}
	q = G
	goto B
H:
	m.StepsLeft = e - 1
	aC = Fn890(m, j, v, b, h)
	a = m.M
	e = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		B = j
		C = h
		D = v
		E = 0
		goto b
	}
	G = aC
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	m.StepsLeft = e
	return c
C:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+204))
	w = aG
	goto D
E:
	m.StepsLeft = e - 1
	aI = Fn5837(m, w, 43, 36)
	a = m.M
	e = m.StepsLeft
	O = 1
	aJ = m.G1
	if aJ == O {
		B = q
		C = h
		D = w
		E = O
		goto b
	}
	f = aI
	goto F
G:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = ad
	*(*int64)(unsafe.Add(a, uint32(f+12))) = ad
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 11008
	bp = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = bq
	P = *(*int32)(unsafe.Add(a, uint32(q)+208))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(q)+208)) = P + Q
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = P
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aL&32767 | aM<<15
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	m.StepsLeft = e
	return c
s:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	aO = base.B2i32(S&32512 != 11008)
	if S&32512 != 11008 {
		k = n
		l = h
		t = aO
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)+204))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o = aQ
	x = aP
	goto t
u:
	m.StepsLeft = e - 1
	aS = Fn5837(m, x, 43, 36)
	a = m.M
	e = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		B = n
		C = o
		D = x
		E = 2
		goto b
	}
	d = aS
	goto v
w:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = ae
	*(*int64)(unsafe.Add(a, uint32(d+12))) = ae
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11008
	br = *(*int64)(unsafe.Add(a, uint32(o)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(o)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = bs
	T = *(*int32)(unsafe.Add(a, uint32(n)+208))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(n)+208)) = T + H
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = T
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = aV&32767 | aW<<15
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = H
	aX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aX + H
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if U != 0 {
		goto K
	}
	V = b
L:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	bt = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	bu = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = bu
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ&-32513 | 19456
	m.StepsLeft = e
	return c
K:
	aY = *(*int32)(unsafe.Add(a, uint32(U)+28))
	V = aY
	goto L
r:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = base.B2i32(X&32512 != 11008)
	if X&32512 != 11008 {
		k = y
		l = z
		t = a1
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a2&32512 != 11008 {
		k = y
		l = z
		t = i
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if Y != 0 {
		goto M
	}
	Z = i
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = a4 + a5
	*(*int32)(unsafe.Add(a, uint32(Z)+32)) = b
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aa != 0 {
		goto O
	}
	ab = b
P:
	*(*int32)(unsafe.Add(a, uint32(a6)+28)) = ab
	bv = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	bw = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = bw
	m.StepsLeft = e
	return c
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	Z = a3
	goto N
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	ab = a7
	goto P
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+204))
	A = a9
	goto n
o:
	m.StepsLeft = e - 1
	bb = Fn5837(m, A, 76, 32)
	a = m.M
	e = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		B = k
		C = l
		D = A
		E = 3
		goto b
	}
	g = bb
	goto p
q:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = af
	*(*int64)(unsafe.Add(a, uint32(g+12))) = af
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 19456
	bx = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = c
	ac = *(*int32)(unsafe.Add(a, uint32(k)+208))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+208)) = ac + 1
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(g))) = be&32767 | bf<<15
	m.StepsLeft = e
	return g
}
func Fn895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bm, bn, bo, bp, bq, g, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, e, c, d, aR, aS, aT, aU, al, i, j, bB, bC, bD, bE, bF int32
	var bG, bH, k, bI, bJ, aV, am, f, l, bK, aW, J, X, bL, s, Y int32
	var bM, aX, bN, bO, P, K, L, bP, aY, bQ, aZ, bR, bS, an, bT, ao int32
	var bU, bV, a0, bW, t, bX, bY, bZ, n, b0, N, b1, a1, a2, a3, a4 int32
	var Z, H, I, b2, b3, a5, b4, a6, Q, ap, b5, aq, b6, b7, b8, b9 int32
	var ca, R, cb, cc, cd, ce, cf, S, aa, T, a7, ar, cg, ch, ci, cj int32
	var ck, cl, cm, ab, cn, co, as, U, cp, a8, cq, cr, ac, cs, ct, cu int32
	var V, ad, cv, a9, cw, cx, ba, cy, at, cz, au, cA, cB, bb, cC, cD int32
	var cE, cF, cG, av, aw, ax, ay, cH, cI, cJ, cK, cL, cM, W, cN, cO int32
	var cP, cQ, cR, bc, az, u, cS, bd, be, cT, cU, ae, af, cV, aA, cW int32
	var cX, aB, cY, aC, aD, cZ, bf, bg, bh, bi, ag, c0, bj, aE, O, c1 int32
	var bk, bl, aF, c2, ah, ai, aG, c3, aH, c4, c5, aI, c6, aJ, aK, aL int32
	var c7, aM, c8, o, p, v, w, q, x, c9, da, db, aj, dc, dd, de int32
	var df, aN, aO, aP, aQ, dg, dh, di, dj, ak, dk, y, z, A, B, C int32
	var D, E, F, G, dl, dm, dn, do, dp, dq, h, dr, ds, dt int32
	_ = cC
	r = 0
	bm = m.G1
	if bm == 2 {
		goto i
	}
	e = l0
	c = l1
	d = l2
	aR = r
	aS = r
	aT = r
	aU = r
	al = r
	i = r
	j = r
j:
	bB = m.G1
	if bB == 2 {
		goto k
	}
	k = r
l:
	bI = m.G1
	if bI == 0 {
		goto m
	}
	am = aR
	f = aT
	l = aU
n:
	bK = m.G1
	if bK == 0 {
		goto o
	}
	J = am
	X = aS
p:
	bL = m.G1
	if bL == 0 {
		goto q
	}
	P = J
	K = X
	L = al
r:
	bP = m.G1
	if P != 0 {
		goto s
	}
	aY = 1
t:
	if aY != 0 {
		goto u
	}
	ao = P
v:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	t = ao
x:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
	n = K
z:
	b0 = m.G1
	if b0 == 0 {
		goto A
	}
	a3 = t
	a4 = L
B:
	Z = a3
	H = n
	I = a4
c:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
	Q = Z
	ap = f
D:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
F:
	cR = m.G1
	if cR == 0 {
		goto G
	}
	az = e
	u = ap
H:
	cS = m.G1
	if cS == 0 {
		goto I
	}
	ae = az
	af = u
J:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
	aB = ae
L:
	cY = m.G1
	if cY == 0 {
		goto M
	}
N:
	aC = aB
	aD = af
f:
	cZ = m.G1
	if cZ == 0 {
		goto O
	}
	bh = aC
P:
	bi = bh
	ag = aD
Q:
	c0 = m.G1
	if c0 == 0 {
		goto R
	}
	aE = bi
	O = c
S:
	c1 = m.G1
	if c1 == 0 {
		goto T
	}
	ah = aE
	ai = O
	aG = ag
U:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(k == 5) != 0 {
		goto V
	}
	aI = ah
W:
	c6 = m.G1
	if c6 == 0 {
		goto X
	}
Y:
	aJ = aI
	aK = ai
	aL = aG
g:
	c7 = m.G1
	if c7 == 0 {
		goto Z
	}
	o = aJ
	p = aK
	v = Q
	w = H
	q = aL
	x = I
b:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(k == 6) != 0 {
		goto aa
	}
	aj = v
ab:
	dc = m.G1
	if dc == 0 {
		goto ac
	}
	aN = w
	aO = x
	aP = i
	aQ = j
ad:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(k == 7) != 0 {
		goto ae
	}
af:
	di = m.G1
	if di == 0 {
		goto ag
	}
ah:
	ak = q
d:
	dk = m.G1
	if dk == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 40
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
	bz = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = br
	c = bA
	d = bs
	aR = bt
	aS = bv
	aT = bu
	aU = bw
	al = bx
	i = by
	j = bz
	goto j
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = G
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = F
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 40
	m.StepsLeft = b
	return 0
k:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	k = bH
	goto l
m:
	bJ = m.G0
	aV = bJ - 16
	m.G0 = aV
	am = base.B2i32(d == 0)
	f = 1
	l = aV
	goto n
o:
	if am != 0 {
		ak = f
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = aW
	X = base.B2i32(aW == 0)
	goto p
q:
	if X != 0 {
		Z = J
		H = X
		I = al
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = base.B2i32(s == 0)
	if s == 0 {
		Z = J
		H = s
		I = Y
		goto c
	}
	bM = base.B2i32(J == s)
	if J == s {
		o = e
		p = c
		v = bM
		w = s
		q = f
		x = Y
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bN = base.B2i32(aX == 0)
	if aX == 0 {
		o = e
		p = c
		v = bN
		w = s
		q = f
		x = Y
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = bO
	K = s
	L = Y
	goto r
s:
	aY = bP
	goto t
u:
	bQ = m.G1
	aZ = 0
	if base.B2i32(bQ == aZ)|base.B2i32(k == aZ) != 0 {
		goto aj
	}
	an = P
ak:
	bT = m.G1
	if bT == 0 {
		o = e
		p = c
		v = an
		w = K
		q = f
		x = L
		goto b
	}
	ao = an
	goto v
aj:
	m.StepsLeft = b - 1
	bR = Fn902(m, d)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		y = e
		z = c
		A = P
		B = K
		C = f
		D = L
		E = i
		F = j
		G = 0
		goto a
	}
	an = bR
	goto ak
w:
	m.StepsLeft = b - 1
	bV = Fn902(m, c)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	bW = m.G1
	if bW == a0 {
		y = e
		z = c
		A = ao
		B = K
		C = f
		D = L
		E = i
		F = j
		G = a0
		goto a
	}
	t = bV
	goto x
y:
	m.StepsLeft = b - 1
	bY = Fn902(m, d)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		y = e
		z = c
		A = t
		B = K
		C = f
		D = L
		E = i
		F = j
		G = 2
		goto a
	}
	n = bY
	goto z
A:
	N = base.B2i32(t == n)
	if N == 0 {
		goto al
	}
	a2 = base.B2i32(t == 1)
	if t == 1 {
		o = e
		p = c
		v = a2
		w = n
		q = f
		x = N
		goto b
	}
	a3 = a2
	a4 = N
	goto B
al:
	b1 = base.B2i32(t == 1)
	if t == 1 {
		o = e
		p = c
		v = b1
		w = n
		q = f
		x = N
		goto b
	}
	a1 = base.B2i32(n != 1)
	if n != 1 {
		Z = a1
		H = n
		I = N
		goto c
	}
	o = e
	p = c
	v = a1
	w = n
	q = f
	x = N
	goto b
C:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	Q = a6
	ap = a5
	goto D
E:
	aq = 0
	b6 = m.G1
	if b6 == 2 {
		goto am
	}
	S = e
	aa = 16961595
	T = l
	a7 = aq
	ar = aq
an:
	cg = m.G1
	if cg == 2 {
		goto ao
	}
	ab = aq
ap:
	cn = m.G1
	if cn == 0 {
		goto aq
	}
	U = a7
ar:
	cp = m.G1
	a8 = 0
	if base.B2i32(cp == a8)|base.B2i32(ab == a8) != 0 {
		goto as
	}
	ac = aa
at:
	cs = m.G1
	if cs == 0 {
		goto au
	}
	V = T
	ad = ar
av:
	cv = m.G1
	if V != 0 {
		goto aw
	}
	a9 = 1
ax:
	if a9 != 0 {
		goto ay
	}
	au = V
az:
	cA = m.G1
	if cA == 0 {
		goto aA
	}
aB:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(ab == 2) != 0 {
		goto aC
	}
aD:
	cE = m.G1
	if cE == 0 {
		goto aE
	}
h:
	cQ = m.G1
	if cQ == 1 {
		y = e
		z = c
		A = Q
		B = H
		C = ap
		D = I
		E = i
		F = j
		G = 3
		goto a
	}
	goto F
am:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 20
	ca = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	cc = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(R)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = cb
	aa = cf
	T = cc
	a7 = cd
	ar = ce
	goto an
e:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = ay
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(W))) = S
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = ax
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 20
	goto h
ao:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	ab = cm
	goto ap
aq:
	co = m.G0
	as = co - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = T
	U = as
	goto ar
as:
	m.StepsLeft = b - 1
	cq = Fn7417(m, aa, T)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		av = aa
		aw = T
		ax = ar
		ay = 0
		goto e
	}
	ac = cq
	goto at
au:
	ct = *(*int32)(unsafe.Add(a, uint32(S)+256))
	cu = *(*int32)(unsafe.Add(a, _consts[4]))
	V = cu
	ad = ct
	goto av
aw:
	a9 = cv
	goto ax
ay:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(ab == 1) != 0 {
		goto aF
	}
	at = V
aG:
	cz = m.G1
	if cz == 0 {
		goto aH
	}
aI:
	au = at
	goto az
aF:
	m.StepsLeft = b - 1
	cx = Fn7908(m, 16823867, 13)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cy = m.G1
	if cy == ba {
		av = ac
		aw = V
		ax = ad
		ay = ba
		goto e
	}
	at = cx
	goto aG
aH:
	*(*int32)(unsafe.Add(a, _consts[4])) = at
	goto aI
aA:
	*(*int32)(unsafe.Add(a, uint32(U))) = ac
	goto aB
aC:
	bb = 1
	m.StepsLeft = b - 1
	cC = Fn8594(m, ad, au, bb, U)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == bb {
		av = ac
		aw = au
		ax = ad
		ay = 2
		goto e
	}
	goto aD
aE:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(S)+240)))
	cG = cF | 4096
	*(*uint16)(unsafe.Add(a, uint32(S)+240)) = uint16(cG)
	m.G0 = U + 16
	goto h
G:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = base.B2i32(bc <= 0)
	u = bc
	goto H
I:
	if az == 0 {
		goto aJ
	}
	cT = base.B2i32(0 <= u)
	if 0 <= u {
		bi = cT
		ag = u
		goto Q
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = cU
	af = u + 1
	goto J
aJ:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = base.B2i32(bd == 1)
	if bd == 1 {
		aC = be
		aD = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aC = be
	aD = u
	goto f
K:
	aA = 1
	m.StepsLeft = b - 1
	cW = Fn4582(m, ae, aA, aA, af)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == aA {
		y = ae
		z = c
		A = Q
		B = H
		C = af
		D = I
		E = i
		F = j
		G = 4
		goto a
	}
	aB = cW
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB
	goto N
O:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(bf)
	bh = bg
	goto P
R:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = base.B2i32(bj <= 0)
	O = bj
	goto S
T:
	if aE == 0 {
		goto aK
	}
	aF = 0
	if aF <= O {
		ak = aF
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = c2
	ai = O + 1
	aG = aF
	goto U
aK:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	bl = base.B2i32(bk == 1)
	if bk == 1 {
		aJ = bl
		aK = O
		aL = ag
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	aJ = bl
	aK = O
	aL = ag
	goto g
V:
	aH = 1
	m.StepsLeft = b - 1
	c4 = Fn4582(m, ah, aH, aH, ai)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == aH {
		y = ah
		z = ai
		A = Q
		B = H
		C = aG
		D = I
		E = i
		F = j
		G = 5
		goto a
	}
	aI = c4
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aI
	goto Y
Z:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aM
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(aM)
	ak = aM
	goto d
aa:
	m.StepsLeft = b - 1
	da = Fn902(m, d)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		y = o
		z = p
		A = v
		B = w
		C = q
		D = x
		E = i
		F = j
		G = 6
		goto a
	}
	aj = da
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aj
	dd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	de = *(*int32)(unsafe.Add(a, uint32(d)+4))
	df = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = df
	aO = dd
	aP = de
	aQ = l + 12
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn903(m, o, p, aN, aO, aP, aj, aQ)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		y = o
		z = p
		A = aj
		B = aN
		C = q
		D = aO
		E = aP
		F = aQ
		G = 7
		goto a
	}
	goto af
ag:
	dj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = dj
	goto ah
ai:
	m.G0 = l + 16
	m.StepsLeft = b
	return ak
}
func Fn934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, dl, dm, dn, do, dp, h, dq, dr, ds, dt, du, dv, dw, dx, C int32
	var c, aB, f, bB, bC, bD, bE, dy, dz, dA, dB, dC, dD, dE, i, dF int32
	var dG, bF, bG, bH, aC, g, X, aD, dH, bI, l, D, E, bJ, F, dI int32
	var dJ, n, dK, dL, w, dM, bK, bL, dN, dO, dP, dQ, dR, aE, dS, dT int32
	var dU, Y, aF, bM, dV, dW, dX, dY, dZ, d0, d1, bN, d2, d3, aG, d4 int32
	var bO, d5, d6, bP, d7, d8, d9, ea, eb, ec, ed, aH, ee, ef, eg, bQ int32
	var eh, G, ei, ej, Z, ek, aa, el, bR, ab, em, aI, x, bS, bT, bU int32
	var bV, aJ, bW, bX, bY, aK, bZ, b0, en, H, b1, eo, ac, I, ep, b2 int32
	var eq, er, es, et, eu, ad, ev, ew, ex, ey, ae, aL, aM, b3, ez, eA int32
	var eB, eC, eD, eE, eF, b4, eG, eH, aN, eI, b5, eJ, eK, b6, eL, eM int32
	var eN, eO, eP, eQ, eR, af, eS, eT, eU, b7, b8, eV, aO, eW, eX, ag int32
	var eY, b9, eZ, e0, ca, e1, aP, aQ, aR, J, e2, ah, cb, cc, cd, e int32
	var d, aS, ai, aj, e3, e4, e5, aT, aU, ce, K, L, cf, cg, ch, aV int32
	var aW, aX, ci, cj, ck, aY, e6, e7, e8, aZ, a0, cl, N, O, cm, cn int32
	var co, a1, a2, a3, cp, cq, cr, a4, e9, fa, cs, a5, a6, ct, P, Q int32
	var cu, cv, cw, a7, a8, a9, cx, cy, cz, ba, fb, fc, bb, bc, cA, R int32
	var S, cB, cC, cD, bd, be, bf, cE, cF, cG, bg, fd, fe, j, ff, bh int32
	var y, fg, cH, fh, fi, fj, fk, fl, bi, fm, fn, fo, ak, bj, cI, fp int32
	var fq, fr, fs, ft, fu, fv, cJ, fw, fx, bk, fy, cK, fz, fA, cL, fB int32
	var fC, fD, fE, fF, fG, fH, bl, fI, fJ, fK, cM, fL, T, fM, fN, al int32
	var fO, am, fP, cN, an, fQ, bm, z, cO, cP, cQ, cR, bn, cS, cT, cU int32
	var bo, cV, cW, fR, U, cX, fS, ao, V, fT, cY, fU, fV, fW, fX, fY int32
	var ap, fZ, f0, f1, f2, aq, bp, bq, cZ, f3, f4, f5, f6, f7, f8, f9 int32
	var c0, ga, gb, br, gc, c1, gd, ge, c2, gf, gg, gh, gi, gj, gk, gl int32
	var ar, gm, gn, gp, c3, gq, as, gr, gs, at, gt, au, gu, c4, av, gv int32
	var bs, A, c5, c6, c7, c8, bt, c9, da, db, bu, dc, dd, gw, W, de int32
	var gx, aw, ax, gy, df, gz, gA, gB, gC, gD, ay, gE, gF, gG, gH, az int32
	var bv, bw, dg, gI, gJ, gK, gL, gM, gN, gO, dh, gP, gQ, bx, gR, di int32
	var gS, gT, dj, gU, gV, gW, gX, gY, gZ, g0, aA, g1, g2, g3, dk, g4 int32
	var by, g5, g6, bz, bA, g7, g8, g9, ha, o, p, q, r, s, t, u int32
	var v, hb, hc, hd, he, hf, hg, k, hh, hi, hj int32
	_ = g8
	B = 0
	dl = m.G1
	if dl == 2 {
		goto p
	}
	C = l0
	c = l1
	aB = l2
	f = l3
	bB = B
	bC = B
	bD = B
	bE = B
q:
	dy = m.G1
	if dy == 2 {
		goto r
	}
	i = B
s:
	dF = m.G1
	if dF == 0 {
		goto t
	}
	aC = bB
	g = bC
	X = bD
	aD = bE
u:
	dH = m.G1
	if X != 0 {
		goto v
	}
	bI = 1
w:
	if bI == 0 {
		e = C
		d = aB
		aS = aC
		ai = X
		aj = aD
		goto j
	}
	l = C
	D = aB
	E = aC
	bJ = X
	F = aD
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = m.G1
	if dI == 0 {
		goto y
	}
	n = bJ
z:
	dK = m.G1
	if dK == 0 {
		goto A
	}
	w = E
B:
	dM = m.G1
	bK = 0
	if base.B2i32(dM == bK)|base.B2i32(i == bK) != 0 {
		goto C
	}
	G = F
D:
	ei = m.G1
	if ei == 0 {
		goto E
	}
	ac = l
	I = D
F:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(i == 1) != 0 {
		goto G
	}
	aO = ac
H:
	eW = m.G1
	if eW == 0 {
		goto I
	}
	ag = aO
J:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(i == 2) != 0 {
		goto K
	}
	ca = ag
L:
	e1 = m.G1
	if e1 == 0 {
		goto c
	}
	aP = ca
	aQ = I
	aR = w
	J = G
M:
	e2 = m.G1
	if e2 == 0 {
		goto N
	}
	cc = aR
	cd = n
O:
	e = aP
	d = aQ
	aS = cc
	ai = cd
	aj = J
j:
	e3 = m.G1
	if e3 == 0 {
		goto P
	}
	bh = f
	y = aS
Q:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(i == 3) != 0 {
		goto R
	}
	T = aj
S:
	fM = m.G1
	if fM == 0 {
		goto T
	}
	ao = bh
	V = ai
U:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(i == 4) != 0 {
		goto V
	}
	as = c
W:
	gr = m.G1
	if gr == 0 {
		goto X
	}
	aw = e
	ax = ao
Y:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(i == 5) != 0 {
		goto Z
	}
	by = aw
aa:
	g5 = m.G1
	if g5 == 0 {
		goto ab
	}
	bz = by
	bA = as
ac:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(i == 6) != 0 {
		goto ad
	}
c:
	ha = m.G1
	if ha == 0 {
		goto ae
	}
af:
	m.StepsLeft = b
	return
p:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 32
	dp = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(h)))
	dr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(h)+16))
	du = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	C = dq
	c = dx
	aB = dr
	f = ds
	bB = dt
	bC = du
	bD = dv
	bE = dw
	goto q
a:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = v
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = u
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 32
	m.StepsLeft = b
	return
r:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	i = dE
	goto s
t:
	dG = m.G0
	bF = dG - 32
	m.G0 = bF
	bG = *(*int32)(unsafe.Add(a, uint32(C)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(C)+40))
	aC = bG
	g = bF
	X = base.B2i32(uint32(bH) <= uint32(bG))
	aD = bH
	goto u
v:
	bI = dH
	goto w
y:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	n = dJ - 9
	goto z
A:
	switch n {
	case 0, 23:
		aP = l
		aQ = D
		aR = E
		J = F
		goto M
	default:
	case 26:
		e = l
		d = D
		aS = E
		ai = n
		aj = F
		goto j
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l)+256))
	w = dL
	goto B
C:
	bL = 0
	dN = m.G1
	if dN == 2 {
		goto ag
	}
	Y = 16876013
	aF = 43
	bM = bL
ah:
	dV = m.G1
	if dV == 2 {
		goto ai
	}
	bN = bL
aj:
	d2 = m.G1
	if d2 == 0 {
		goto ak
	}
	aG = bM
al:
	d4 = m.G1
	bO = 0
	if base.B2i32(d4 == bO)|base.B2i32(bN == bO) != 0 {
		goto am
	}
	bP = Y
an:
	d7 = m.G1
	if d7 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eh = m.G1
	if eh == 1 {
		o = l
		p = c
		q = D
		r = f
		s = w
		t = n
		u = F
		v = 0
		goto a
	}
	G = bQ
	goto D
ag:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(aE)))
	dT = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	Y = dS
	aF = dT
	bM = dU
	goto ah
ap:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = Y
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aG
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	bQ = 0
	goto k
ai:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bN = d1
	goto aj
ak:
	d3 = *(*int32)(unsafe.Add(a, _consts[5]))
	aG = d3
	goto al
am:
	m.StepsLeft = b - 1
	d5 = Fn7521(m, aG, Y, aF, 2)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto ap
	}
	bP = d5
	goto an
ao:
	bQ = bP
	goto k
E:
	if c&3 == 0 {
		x = c
		goto d
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ej == 0 {
		goto aq
	}
	Z = c + 1
	if Z&3 == 0 {
		x = Z
		goto d
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if ek == 0 {
		H = Z
		goto e
	}
	aa = c + 2
	if aa&3 == 0 {
		x = aa
		goto d
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if el == 0 {
		H = aa
		goto e
	}
	bR = 3
	ab = c + bR
	if ab&bR == 0 {
		x = ab
		goto d
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if em == 0 {
		H = ab
		goto e
	}
	aI = c + 4
	if aI&3 != 0 {
		H = aI
		goto e
	}
	x = aI
d:
	bS = x - 5
	bT = x - 4
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = 4
	bV = bS + bU
	aJ = bT + bU
	bW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bX = -2139062144
	if (16843008-bW|bW)&bX == bX {
		bS = bV
		bT = aJ
		goto ar
	}
	bY = bV
	aK = aJ
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = 1
	b0 = bY + bZ
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if en != 0 {
		bY = b0
		aK = aK + bZ
		goto as
	}
	H = b0
e:
	b1 = H - c
at:
	eo = *(*int32)(unsafe.Add(a, uint32(l)+156))
	ac = eo
	I = b1
	goto F
aq:
	b1 = 0
	goto at
G:
	b2 = 0
	eq = m.G1
	if eq == 2 {
		goto au
	}
	ae = c
	aL = I
	aM = ac
	b3 = b2
av:
	ez = m.G1
	if ez == 2 {
		goto aw
	}
	b4 = b2
ax:
	eG = m.G1
	if eG == 0 {
		goto ay
	}
	aN = b3
az:
	eI = m.G1
	b5 = 0
	if base.B2i32(eI == b5)|base.B2i32(b4 == b5) != 0 {
		goto aA
	}
	b6 = ae
aB:
	eL = m.G1
	if eL == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b8 = 1
	eV = m.G1
	if eV == b8 {
		o = ac
		p = c
		q = I
		r = f
		s = w
		t = n
		u = G
		v = b8
		goto a
	}
	aO = b7
	goto H
au:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 16
	eu = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(ad)))
	ew = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = ev
	aL = ew
	aM = ex
	b3 = ey
	goto av
aD:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aN
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 16
	b7 = 0
	goto l
aw:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	b4 = eF
	goto ax
ay:
	eH = *(*int32)(unsafe.Add(a, _consts[5]))
	aN = eH
	goto az
aA:
	m.StepsLeft = b - 1
	eJ = Fn7496(m, aN, ae, aL, aM)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		goto aD
	}
	b6 = eJ
	goto aB
aC:
	b7 = b6
	goto l
I:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	eX = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = eX
	goto J
K:
	b9 = 2
	m.StepsLeft = b - 1
	eZ = Fn8594(m, w, ag, b9, g)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		o = ag
		p = c
		q = I
		r = f
		s = w
		t = n
		u = G
		v = b9
		goto a
	}
	ca = eZ
	goto L
N:
	ah = aR + 1
	cb = base.B2i32(J != ah)
	if J != ah {
		l = aP
		D = aQ
		E = ah
		bJ = cb
		F = J
		goto x
	}
	cc = ah
	cd = cb
	goto O
P:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch e4 - 69 {
	case 0, 32:
		goto aE
	default:
		j = f
	case 7, 39:
		goto aF
	case 9, 41:
		goto aG
	}
b:
	ff = *(*int32)(unsafe.Add(a, uint32(e)+256))
	bh = j
	y = ff
	goto Q
aE:
	cs = f - 17
	switch cs {
	case 0:
		goto aH
	default:
		j = cs
		goto b
	case 6:
		goto aI
	}
aF:
	e8 = base.B2i32(f != 7)
	if f != 7 {
		j = e8
		goto b
	}
	aZ = d
	a0 = 16851071
	cl = 7
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if O != 0 {
		goto aK
	}
	cm = 0
aL:
	if cm == 0 {
		goto aM
	}
	if uint32((N-65)&255) < 26 {
		goto aN
	}
	a1 = N
aO:
	if uint32((O-65)&255) < 26 {
		goto aP
	}
	a2 = O
aQ:
	if a1 == a2&255 {
		goto aR
	}
	if base.I32_extend8_s(a2) < base.I32_extend8_s(a1) {
		goto aS
	}
	cq = -1
aT:
	cr = cq
aU:
	a4 = cr
aV:
	if a4 != 0 {
		j = a4
		goto b
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+240)))
	fa = e9&65507 | 4
	*(*uint16)(unsafe.Add(a, uint32(e)+240)) = uint16(fa)
	goto c
aG:
	e5 = base.B2i32(f != 4)
	if f != 4 {
		j = e5
		goto b
	}
	aT = d
	aU = 16875647
	ce = 4
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if L != 0 {
		goto aX
	}
	cf = 0
aY:
	if cf == 0 {
		goto aZ
	}
	if uint32((K-65)&255) < 26 {
		goto a0
	}
	aV = K
a1:
	if uint32((L-65)&255) < 26 {
		goto a2
	}
	aW = L
a3:
	if aV == aW&255 {
		goto a4
	}
	if base.I32_extend8_s(aW) < base.I32_extend8_s(aV) {
		goto a5
	}
	cj = -1
a6:
	ck = cj
a7:
	aY = ck
a8:
	if aY != 0 {
		j = aY
		goto b
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+240)))
	e7 = e6 & 65507
	*(*uint16)(unsafe.Add(a, uint32(e)+240)) = uint16(e7)
	goto c
aX:
	cf = K
	goto aY
aZ:
	if L&255 != 0 {
		goto a9
	}
	cg = 0
ba:
	if K != 0 {
		goto bb
	}
	ch = cg
bc:
	aY = ch
	goto a8
a9:
	cg = -1
	goto ba
bb:
	ch = 1
	goto bc
a0:
	aV = K | 32
	goto a1
a2:
	aW = L | 32
	goto a3
a4:
	aX = 1
	ci = ce - aX
	if ci == 0 {
		ck = 0
		goto a7
	}
	aT = aT + aX
	aU = aU + aX
	ce = ci
	goto aW
a5:
	cj = 1
	goto a6
aK:
	cm = N
	goto aL
aM:
	if O&255 != 0 {
		goto bd
	}
	cn = 0
be:
	if N != 0 {
		goto bf
	}
	co = cn
bg:
	a4 = co
	goto aV
bd:
	cn = -1
	goto be
bf:
	co = 1
	goto bg
aN:
	a1 = N | 32
	goto aO
aP:
	a2 = O | 32
	goto aQ
aR:
	a3 = 1
	cp = cl - a3
	if cp == 0 {
		cr = 0
		goto aU
	}
	aZ = aZ + a3
	a0 = a0 + a3
	cl = cp
	goto aJ
aS:
	cq = 1
	goto aT
aI:
	bb = d
	bc = 16860672
	cA = 23
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if S != 0 {
		goto bi
	}
	cB = 0
bj:
	if cB == 0 {
		goto bk
	}
	if uint32((R-65)&255) < 26 {
		goto bl
	}
	bd = R
bm:
	if uint32((S-65)&255) < 26 {
		goto bn
	}
	be = S
bo:
	if bd == be&255 {
		goto bp
	}
	if base.I32_extend8_s(be) < base.I32_extend8_s(bd) {
		goto bq
	}
	cF = -1
br:
	cG = cF
bs:
	bg = cG
bt:
	if bg != 0 {
		j = bg
		goto b
	}
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(e)+240)))
	fe = fd&65507 | 12
	*(*uint16)(unsafe.Add(a, uint32(e)+240)) = uint16(fe)
	goto c
aH:
	a5 = d
	a6 = 16779555
	ct = 17
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if Q != 0 {
		goto bv
	}
	cu = 0
bw:
	if cu == 0 {
		goto bx
	}
	if uint32((P-65)&255) < 26 {
		goto by
	}
	a7 = P
bz:
	if uint32((Q-65)&255) < 26 {
		goto bA
	}
	a8 = Q
bB:
	if a7 == a8&255 {
		goto bC
	}
	if base.I32_extend8_s(a8) < base.I32_extend8_s(a7) {
		goto bD
	}
	cy = -1
bE:
	cz = cy
bF:
	ba = cz
bG:
	if ba != 0 {
		j = ba
		goto b
	}
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(e)+240)))
	fc = fb&65507 | 8
	*(*uint16)(unsafe.Add(a, uint32(e)+240)) = uint16(fc)
	goto c
bv:
	cu = P
	goto bw
bx:
	if Q&255 != 0 {
		goto bH
	}
	cv = 0
bI:
	if P != 0 {
		goto bJ
	}
	cw = cv
bK:
	ba = cw
	goto bG
bH:
	cv = -1
	goto bI
bJ:
	cw = 1
	goto bK
by:
	a7 = P | 32
	goto bz
bA:
	a8 = Q | 32
	goto bB
bC:
	a9 = 1
	cx = ct - a9
	if cx == 0 {
		cz = 0
		goto bF
	}
	a5 = a5 + a9
	a6 = a6 + a9
	ct = cx
	goto bu
bD:
	cy = 1
	goto bE
bi:
	cB = R
	goto bj
bk:
	if S&255 != 0 {
		goto bL
	}
	cC = 0
bM:
	if R != 0 {
		goto bN
	}
	cD = cC
bO:
	bg = cD
	goto bt
bL:
	cC = -1
	goto bM
bN:
	cD = 1
	goto bO
bl:
	bd = R | 32
	goto bm
bn:
	be = S | 32
	goto bo
bp:
	bf = 1
	cE = cA - bf
	if cE == 0 {
		cG = 0
		goto bs
	}
	bb = bb + bf
	bc = bc + bf
	cA = cE
	goto bh
bq:
	cF = 1
	goto br
R:
	cH = 0
	fh = m.G1
	if fh == 2 {
		goto bP
	}
	ak = 16815730
	bj = 24
	cI = cH
bQ:
	fp = m.G1
	if fp == 2 {
		goto bR
	}
	cJ = cH
bS:
	fw = m.G1
	if fw == 0 {
		goto bT
	}
	bk = cI
bU:
	fy = m.G1
	cK = 0
	if base.B2i32(fy == cK)|base.B2i32(cJ == cK) != 0 {
		goto bV
	}
	cL = ak
bW:
	fB = m.G1
	if fB == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fL = m.G1
	if fL == 1 {
		o = e
		p = c
		q = d
		r = bh
		s = y
		t = ai
		u = aj
		v = 3
		goto a
	}
	T = cM
	goto S
bP:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 12
	fl = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(bi)))
	fn = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	ak = fm
	bj = fn
	cI = fo
	goto bQ
bY:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ak
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = bk
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 12
	cM = 0
	goto m
bR:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	cJ = fv
	goto bS
bT:
	fx = *(*int32)(unsafe.Add(a, _consts[5]))
	bk = fx
	goto bU
bV:
	m.StepsLeft = b - 1
	fz = Fn7521(m, bk, ak, bj, 2)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		goto bY
	}
	cL = fz
	goto bW
bX:
	cM = cL
	goto m
T:
	if c&3 == 0 {
		z = c
		goto f
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fN == 0 {
		goto bZ
	}
	al = c + 1
	if al&3 == 0 {
		z = al
		goto f
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if fO == 0 {
		U = al
		goto g
	}
	am = c + 2
	if am&3 == 0 {
		z = am
		goto f
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if fP == 0 {
		U = am
		goto g
	}
	cN = 3
	an = c + cN
	if an&cN == 0 {
		z = an
		goto f
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if fQ == 0 {
		U = an
		goto g
	}
	bm = c + 4
	if bm&3 != 0 {
		U = bm
		goto g
	}
	z = bm
f:
	cO = z - 5
	cP = z - 4
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = 4
	cR = cO + cQ
	bn = cP + cQ
	cS = *(*int32)(unsafe.Add(a, uint32(bn)))
	cT = -2139062144
	if (16843008-cS|cS)&cT == cT {
		cO = cR
		cP = bn
		goto b0
	}
	cU = cR
	bo = bn
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = 1
	cW = cU + cV
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if fR != 0 {
		cU = cW
		bo = bo + cV
		goto b1
	}
	U = cW
g:
	cX = U - c
b2:
	fS = *(*int32)(unsafe.Add(a, uint32(e)+156))
	ao = cX
	V = fS
	goto U
bZ:
	cX = 0
	goto b2
V:
	cY = 0
	fU = m.G1
	if fU == 2 {
		goto b3
	}
	aq = c
	bp = ao
	bq = V
	cZ = cY
b4:
	f3 = m.G1
	if f3 == 2 {
		goto b5
	}
	c0 = cY
b6:
	ga = m.G1
	if ga == 0 {
		goto b7
	}
	br = cZ
b8:
	gc = m.G1
	c1 = 0
	if base.B2i32(gc == c1)|base.B2i32(c0 == c1) != 0 {
		goto b9
	}
	c2 = aq
ca:
	gf = m.G1
	if gf == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gq = m.G1
	if gq == 1 {
		o = e
		p = c
		q = d
		r = ao
		s = y
		t = V
		u = T
		v = 4
		goto a
	}
	as = c3
	goto W
b3:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 16
	fY = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	f0 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = fZ
	bp = f0
	bq = f1
	cZ = f2
	goto b4
cc:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = 0
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = br
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 16
	c3 = 0
	goto n
b5:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	c0 = f9
	goto b6
b7:
	gb = *(*int32)(unsafe.Add(a, _consts[5]))
	br = gb
	goto b8
b9:
	m.StepsLeft = b - 1
	gd = Fn7496(m, br, aq, bp, bq)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		goto cc
	}
	c2 = gd
	goto ca
cb:
	c3 = c2
	goto n
X:
	if d&3 == 0 {
		A = d
		goto h
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if gs == 0 {
		goto cd
	}
	at = d + 1
	if at&3 == 0 {
		A = at
		goto h
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if gt == 0 {
		W = at
		goto i
	}
	au = d + 2
	if au&3 == 0 {
		A = au
		goto h
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if gu == 0 {
		W = au
		goto i
	}
	c4 = 3
	av = d + c4
	if av&c4 == 0 {
		A = av
		goto h
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if gv == 0 {
		W = av
		goto i
	}
	bs = d + 4
	if bs&3 != 0 {
		W = bs
		goto i
	}
	A = bs
h:
	c5 = A - 5
	c6 = A - 4
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = 4
	c8 = c5 + c7
	bt = c6 + c7
	c9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	da = -2139062144
	if (16843008-c9|c9)&da == da {
		c5 = c8
		c6 = bt
		goto ce
	}
	db = c8
	bu = bt
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = 1
	dd = db + dc
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if gw != 0 {
		db = dd
		bu = bu + dc
		goto cf
	}
	W = dd
i:
	de = W - d
cg:
	gx = *(*int32)(unsafe.Add(a, uint32(e)+156))
	aw = gx
	ax = de
	goto Y
cd:
	de = 0
	goto cg
Z:
	df = 0
	gz = m.G1
	if gz == 2 {
		goto ch
	}
	az = d
	bv = ax
	bw = aw
	dg = df
ci:
	gI = m.G1
	if gI == 2 {
		goto cj
	}
	dh = df
ck:
	gP = m.G1
	if gP == 0 {
		goto cl
	}
	bx = dg
cm:
	gR = m.G1
	di = 0
	if base.B2i32(gR == di)|base.B2i32(dh == di) != 0 {
		goto cn
	}
	dj = az
co:
	gU = m.G1
	if gU == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g4 = m.G1
	if g4 == 1 {
		o = aw
		p = as
		q = d
		r = ax
		s = y
		t = V
		u = T
		v = 5
		goto a
	}
	by = dk
	goto aa
ch:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 16
	gD = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(ay)))
	gF = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = gE
	bv = gF
	bw = gG
	dg = gH
	goto ci
cq:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = 0
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bx
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 16
	dk = 0
	goto o
cj:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	dh = gO
	goto ck
cl:
	gQ = *(*int32)(unsafe.Add(a, _consts[5]))
	bx = gQ
	goto cm
cn:
	m.StepsLeft = b - 1
	gS = Fn7496(m, bx, az, bv, bw)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		goto cq
	}
	dj = gS
	goto co
cp:
	dk = dj
	goto o
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = by
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = T
	g6 = *(*int32)(unsafe.Add(a, _consts[6]))
	bz = g6
	bA = g + 16
	goto ac
ad:
	m.StepsLeft = b - 1
	g8 = Fn8594(m, y, bz, 3, bA)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		o = bz
		p = bA
		q = d
		r = ax
		s = y
		t = V
		u = T
		v = 6
		goto a
	}
	goto c
ae:
	m.G0 = g + 32
	goto af
}
func Fn1222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, f, Q, bB, q, r, R, S, T, s, U, V, W, X, Y, t int32
	var d, bC, Z, bD, aa, bE, ab, bF, ac, bG, ad, bH, ae, bI, af, bJ int32
	var ag, bK, ah, bL, ai, bM, aj, bN, ak, bO, al, bP, am, bQ, an, bR int32
	var u, ao, ap, aq, l, n, ar, v, g, as, at, au, av, c, aw, ax int32
	var ay, bS, az, bT, aA, bU, aB, bV, aC, bW, aD, bX, aE, bY, aF, bZ int32
	var aG, b0, aH, b1, aI, b2, aJ, b3, aK, b4, aL, b5, aM, b6, aN, aO int32
	var b7, o, w, aP, aQ, p, x, j, y, z, aR, aS, aT, A, aU, aV int32
	var aW, B, aX, aY, b8, C, aZ, a0, a1, a2, D, E, a3, h, a4, a5 int32
	var b9, a6, ca, a7, cb, a8, cc, F, a9, ba, bb, k, G, bc, cd, bd int32
	var be, H, bf, bg, bh, I, bi, bj, ce, J, bk, bl, bm, bn, K, L int32
	var bo, i, bp, bq, cf, br, cg, bs, ch, bt, ci, N, bu, bv, bw, O int32
	var P, bx, cj, ck, by, bz, bA int32
	e = l0 & 65535
	f = int32(uint32(l0) >> 16)
	Q = 1
	if l2 == Q {
		goto e
	}
	if l1 != 0 {
		goto f
	}
	bA = Q
g:
	m.StepsLeft = b
	return bA
e:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	q = e + bB
	if 65520 < uint32(q) {
		goto h
	}
	r = q
i:
	R = r + f
	S = R << 16
	if 65520 < uint32(R) {
		goto j
	}
	T = S
k:
	m.StepsLeft = b
	return T | r
h:
	r = q - 65521
	goto i
j:
	T = S + 983040
	goto k
f:
	if 16 <= uint32(l2) {
		goto l
	}
	if l2 == 0 {
		k = e
		G = f
		goto b
	}
	aS = l2 & 3
	if aS == 0 {
		goto m
	}
	aT = l2
	A = l1
	aU = e
	aV = f
	aW = aS
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	aX = A + B
	aY = aT - B
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	C = aU + b8
	aZ = C + aV
	a0 = aW - B
	if a0 != 0 {
		aT = aY
		A = aX
		aU = C
		aV = aZ
		aW = a0
		goto n
	}
	a1 = aY
	a2 = aX
	D = C
	E = aZ
o:
	if uint32(l2) < 4 {
		k = D
		G = E
		goto b
	}
	a3 = a1
	h = a2
	a4 = D
	a5 = E
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	a6 = a4 + b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	a7 = a6 + ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	a8 = a7 + cb
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	F = a8 + cc
	a9 = F + (a8 + (a7 + (a5 + a6)))
	ba = 4
	bb = a3 - ba
	if bb != 0 {
		a3 = bb
		h = h + ba
		a4 = F
		a5 = a9
		goto p
	}
	k = F
	G = a9
b:
	bc = 65521
	cd = base.I32_rem_u_s(G, bc)
	if 65520 < uint32(k) {
		goto q
	}
	bd = k
r:
	m.StepsLeft = b
	return cd<<16 | bd
c:
	bA = bz<<16 | by
	goto g
a:
	bx = 65521
	cj = base.I32_rem_u_s(P, bx)
	ck = base.I32_rem_u_s(O, bx)
	by = ck
	bz = cj
	goto c
d:
	if uint32(j) < 4 {
		O = K
		P = L
		goto a
	}
	bo = bm
	i = bn
	bp = K
	bq = L
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	br = bp + cf
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	bs = br + cg
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	bt = bs + ch
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	N = bt + ci
	bu = N + (bt + (bs + (bq + br)))
	bv = 4
	bw = bo - bv
	if bw != 0 {
		bo = bw
		i = i + bv
		bp = N
		bq = bu
		goto s
	}
	O = N
	P = bu
	goto a
t:
	be = j
	H = x
	bf = y
	bg = z
	bh = aR
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	bi = H + I
	bj = be - I
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	J = bf + ce
	bk = J + bg
	bl = bh - I
	if bl != 0 {
		be = bj
		H = bi
		bf = J
		bg = bk
		bh = bl
		goto u
	}
	bm = bj
	bn = bi
	K = J
	L = bk
	goto d
l:
	if 5552 <= uint32(l2) {
		goto v
	}
	as = l1
	at = l2
	au = e
	av = f
w:
	c = as
	aw = at
	ax = au
	ay = av
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	az = ax + bS
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	aA = az + bT
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	aB = aA + bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	aC = aB + bV
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	aD = aC + bW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	aE = aD + bX
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	aF = aE + bY
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	aG = aF + bZ
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	aH = aG + b0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	aI = aH + b1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	aJ = aI + b2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	aK = aJ + b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	aL = aK + b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	aM = aL + b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	aN = aM + b6
	aO = 15
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aO))))
	o = aN + b7
	w = az + ay + aA + aB + aC + aD + aE + aF + aG + aH + aI + aJ + aK + aL + aM + aN + o
	aP = 16
	aQ = c + aP
	p = aw - aP
	if uint32(aO) < uint32(p) {
		c = aQ
		aw = p
		ax = o
		ay = w
		goto x
	}
	if p == 0 {
		O = o
		P = w
		goto a
	}
	x = aQ
	j = p
	y = o
	z = w
y:
	aR = j & 3
	if aR != 0 {
		goto t
	}
	bm = j
	bn = x
	K = y
	L = z
	goto d
v:
	s = l1
	U = l2
	V = e
	W = f
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = V
	Y = W
	t = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = s + t
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Z = X + bC
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	aa = Z + bD
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	ab = aa + bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	ac = ab + bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	ad = ac + bG
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	ae = ad + bH
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	af = ae + bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	ag = af + bJ
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	ah = ag + bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	ai = ah + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	aj = ai + bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	ak = aj + bN
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	al = ak + bO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	am = al + bP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	an = am + bQ
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d+15))))
	u = an + bR
	ao = Z + Y + aa + ab + ac + ad + ae + af + ag + ah + ai + aj + ak + al + am + an + u
	ap = t + 16
	if ap != 5552 {
		X = u
		Y = ao
		t = ap
		goto A
	}
	aq = 65521
	l = base.I32_rem_u_s(ao, aq)
	n = base.I32_rem_u_s(u, aq)
	ar = 5552
	v = s + ar
	g = U - ar
	if 5551 < uint32(g) {
		s = v
		U = g
		V = n
		W = l
		goto z
	}
	if g == 0 {
		by = n
		bz = l
		goto c
	}
	if uint32(g) < 16 {
		x = v
		j = g
		y = n
		z = l
		goto y
	}
	as = v
	at = g
	au = n
	av = l
	goto w
m:
	a1 = l2
	a2 = l1
	D = e
	E = f
	goto o
q:
	bd = k - bc
	goto r
}
func Fn1775(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bx, by, bz, bA, bB, d, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, c, i, aK, aL, j, O, ah, ai, k, z, bM, bN, bO, bP, bQ int32
	var bR, bS, h, bT, aM, P, Q, bU, aN, aj, bV, aO, bW, bX, bY, ak int32
	var R, A, aP, al, S, am, aQ, T, bZ, b0, b1, aR, an, U, aS, aT int32
	var aU, b2, b3, aV, ao, V, ap, aq, ar, aW, as, W, b4, b5, b6, aX int32
	var X, B, Y, Z, aY, aZ, a0, a1, a2, a3, a4, b7, b8, a5, aa, at int32
	var au, av, aw, g, ax, ay, b9, az, a6, a7, a8, ab, C, a9, ba, ac int32
	var aA, D, ca, cb, bb, l, E, cc, cd, F, ce, bc, cf, cg, ch, bd int32
	var ci, be, bf, bg, bh, G, ad, cj, bi, ae, bj, bk, bl, bm, ck, bn int32
	var aB, n, H, I, J, K, L, cl, cm, cn, bo, af, N, co, bp, cp int32
	var cq, cr, ag, cs, aC, bq, br, aD, ct, aE, bs, aF, aG, cu, cv, bt int32
	var bu, cw, bv, aH, aI, cx, cy, cz, aJ, cA, cB, o, p, q, r, s int32
	var t, u, v, w, x, y, cC, cD, cE, cF, cG, cH, e, cI, cJ, cK int32
	var bw, cL int64
	f = 0
	bx = m.G1
	if bx == 2 {
		goto d
	}
	c = l0
	i = l1
	aK = f
	aL = f
	j = f
	O = f
	ah = f
	ai = f
	k = f
	z = f
e:
	bM = m.G1
	if bM == 2 {
		goto f
	}
	h = f
g:
	bT = m.G1
	if bT == 0 {
		goto h
	}
	P = aK
	Q = aL
i:
	bU = m.G1
	if Q != 0 {
		goto j
	}
	aN = 1
k:
	aj = 0
	bV = m.G1
	if base.B2i32(bV == aj)|base.B2i32(h == aj) != 0 {
		goto l
	}
	aO = aj
m:
	if aO != 0 {
		goto n
	}
o:
	bX = m.G1
	if bX == 0 {
		goto p
	}
	aa = P
	at = Q
	au = j
	av = O
	aw = ah
	g = ai
	ax = k
	ay = z
q:
	b9 = m.G1
	if b9 == 0 {
		goto r
	}
	a6 = aa
	a7 = av
	a8 = ax
	ab = ay
s:
	C = a6
	a9 = at
	ba = au
	ac = a7
	aA = aw
	D = a8
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = m.G1
	if ca == 0 {
		goto u
	}
	l = a9
	E = ba
v:
	cc = m.G1
	if cc == 0 {
		goto w
	}
	F = aA
x:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
z:
	cg = m.G1
	if cg == 0 {
		goto A
	}
	be = l
	bf = F
	bg = D
B:
	bh = be
	G = bf
	ad = bg
C:
	cj = m.G1
	if cj == 0 {
		goto D
	}
	bk = C
	bl = bh
	bm = ac
E:
	ck = m.G1
	if ck != 0 {
		goto F
	}
	bn = base.B2i32(ad == 0)
G:
	aB = bk
	n = bn
	H = E
	I = bm
	J = G
	K = ad
	L = ab
H:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
J:
	cn = m.G1
	if cn == 0 {
		goto K
	}
	af = i
	N = aB
L:
	co = m.G1
	if af != 0 {
		goto M
	}
	bp = 1
N:
	if bp != 0 {
		goto O
	}
P:
	cr = m.G1
	if cr != 0 {
		goto Q
	}
	ag = base.B2i32(g == 0)
R:
	cs = m.G1
	if cs == 0 {
		goto S
	}
	aF = ag
	aG = N
T:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
V:
	bt = aF
	bu = aG
W:
	cw = m.G1
	if cw == 0 {
		goto X
	}
	aH = bt
	aI = bu
Y:
	cx = m.G1
	if cx == 0 {
		goto Z
	}
	aJ = c
aa:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(h == 5) != 0 {
		goto ab
	}
b:
	m.StepsLeft = b
	return
d:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 40
	bB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+36))
	c = bC
	i = bD
	aK = bE
	aL = bF
	j = bL
	O = bG
	ah = bH
	ai = bI
	k = bJ
	z = bK
	goto e
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = y
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = s
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 40
	m.StepsLeft = b
	return
f:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	h = bS
	goto g
h:
	aM = *(*int32)(unsafe.Add(a, _consts[7]))
	P = aM
	Q = base.B2i32(aM == 0)
	goto i
j:
	aN = bU
	goto k
l:
	aO = aN
	goto m
n:
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		o = c
		p = i
		q = P
		r = Q
		s = j
		t = O
		u = ah
		v = ai
		w = k
		x = z
		y = 0
		goto a
	}
	goto o
p:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+91)))
	if bY == 0 {
		goto ac
	}
	aY = j
	aZ = O
	a0 = k
	a1 = z
ad:
	a2 = 1
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if b7&a2 != 0 {
		goto ae
	}
	a5 = a3
af:
	aa = base.B2i32(a4 <= a3)
	at = a2
	au = aY
	av = aZ
	aw = a4
	g = a5
	ax = a0
	ay = a1
	goto q
ac:
	ak = 1
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if R <= 0 {
		X = j
		B = ak
		Y = k
		Z = z
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = 0
	if R != 1 {
		goto ag
	}
	aq = j
	ar = ak
	aW = aP
	as = k
ah:
	W = *(*int32)(unsafe.Add(a, uint32(A+aW<<4)+4))
	if W == 0 {
		X = aq
		B = ar
		Y = as
		Z = A
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+9)))
	if b6 != 0 {
		goto ai
	}
	aX = ar
aj:
	X = aq
	B = aX
	Y = as
	Z = A
c:
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(B)
	aY = X
	aZ = B
	a0 = Y
	a1 = Z
	goto ad
ag:
	al = R & 2147483646
	S = A + 20
	am = ak
	aQ = aP
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(S-16)))
	if T != 0 {
		goto al
	}
	an = am
am:
	U = *(*int32)(unsafe.Add(a, uint32(S)))
	aS = 0
	aT = base.B2i32(U == aS)
	if aT == aS {
		goto an
	}
	ao = aT
	V = an
ao:
	ap = aQ + 2
	if al != ap {
		S = S + 32
		am = V
		aQ = ap
		goto ak
	}
	if R&1 == 0 {
		X = ao
		B = V
		Y = al
		Z = A
		goto c
	}
	aq = ao
	ar = V
	aW = ap
	as = al
	goto ah
al:
	bZ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = b0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+9)))
	if b1 != 0 {
		goto ap
	}
	aR = am
aq:
	an = aR
	goto am
ap:
	aR = 0
	goto aq
an:
	aU = *(*int32)(unsafe.Add(a, uint32(U)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = b2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+9)))
	if b3 != 0 {
		goto ar
	}
	aV = an
as:
	ao = aU
	V = aV
	goto ao
ar:
	aV = 0
	goto as
ai:
	aX = 0
	goto aj
ae:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+201)))
	a5 = base.B2i32(b8 == 0)
	goto af
r:
	if aa != 0 {
		aB = aa
		n = at
		H = au
		I = av
		J = aw
		K = ax
		L = ay
		goto H
	}
	az = 0
	a6 = 4
	a7 = az
	a8 = az
	ab = base.B2i32(g == az)
	goto s
u:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(cb+C)))
	l = bb
	E = base.B2i32(bb == 0)
	goto v
w:
	if E != 0 {
		bh = l
		G = aA
		ad = D
		goto C
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	F = cd
	goto x
y:
	m.StepsLeft = b - 1
	Fn1772(m, l, i, ab)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cf = m.G1
	if cf == bc {
		o = c
		p = i
		q = C
		r = l
		s = E
		t = ac
		u = F
		v = g
		w = D
		x = ab
		y = bc
		goto a
	}
	goto z
A:
	ch = base.B2i32(F == 2)
	if F == 2 {
		goto at
	}
	bd = D
au:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = ch
	bf = ci
	bg = bd
	goto B
at:
	bd = 1
	goto au
D:
	bi = C + 16
	ae = ac + 1
	bj = base.B2i32(ae < G)
	if ae < G {
		C = bi
		a9 = bj
		ba = E
		ac = ae
		aA = G
		D = ad
		goto t
	}
	bk = bi
	bl = bj
	bm = ae
	goto E
F:
	bn = bl
	goto G
I:
	m.StepsLeft = b - 1
	Fn1883(m, c, 68)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		o = c
		p = i
		q = aB
		r = n
		s = H
		t = I
		u = J
		v = g
		w = K
		x = L
		y = 2
		goto a
	}
	goto J
K:
	bo = *(*int32)(unsafe.Add(a, _consts[8]))
	af = base.B2i32(bo == 0)
	N = bo
	goto L
M:
	bp = co
	goto N
O:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(h == 3) != 0 {
		goto av
	}
aw:
	goto P
av:
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		o = c
		p = af
		q = N
		r = n
		s = H
		t = I
		u = J
		v = g
		w = K
		x = L
		y = 3
		goto a
	}
	goto aw
Q:
	ag = af
	goto R
S:
	if ag != 0 {
		bt = ag
		bu = N
		goto W
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = 0
	br = base.B2i32(aC == bq)
	if br == bq {
		goto ax
	}
	bs = aC
ay:
	aF = br
	aG = bs
	goto T
ax:
	aD = aC
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(aD)+152)) = uint8(ct)
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if aE != 0 {
		aD = aE
		goto az
	}
	bs = aE
	goto ay
U:
	m.StepsLeft = b - 1
	Fn1744(m, c)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		o = c
		p = aF
		q = aG
		r = n
		s = H
		t = I
		u = J
		v = g
		w = K
		x = L
		y = 4
		goto a
	}
	goto V
X:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = bw
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = bw
	cL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cL & -8590458881
	bv = *(*int32)(unsafe.Add(a, uint32(c)+264))
	aH = base.B2i32(bv == 0)
	aI = bv
	goto Y
Z:
	if aH != 0 {
		goto b
	}
	if n != 0 {
		goto aA
	}
aB:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+260))
	aJ = cz
	goto aa
aA:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+81)))
	if cy != 0 {
		goto b
	}
	goto aB
ab:
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32))(m, aJ)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		o = aJ
		p = aH
		q = aI
		r = n
		s = H
		t = I
		u = J
		v = g
		w = K
		x = L
		y = 5
		goto a
	}
	goto b
	goto b
}
func Fn1935(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a8, a9, ba, bb, bc, q, bd, be, bf, bg, bh, bi, Z, g, aq int32
	var aa, ar, E, bj, bk, bl, bm, bn, bo, bp, h, bq, br, v, F, d int32
	var G, bs, as, ab, bt, bu, bv, bw, bx, w, by, bz, bA, bB, bC, H int32
	var x, ac, I, at, bD, bE, bF, bG, bH, bI, bJ, au, bK, bL, av, e int32
	var aw, bM, ax, ad, bN, ay, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, y, bZ, b0, b1, az, b2, c, b3, b4, J, b5, K, b6, aA, L int32
	var b7, ae, r, aB, aC, aD, aE, af, aF, aG, aH, ag, aI, aJ, b8, z int32
	var N, b9, A, ah, ca, ai, aK, cb, aL, aM, cc, aN, cd, ce, aO, aP int32
	var aQ, aR, aS, p, aj, O, cf, cg, P, ch, ci, aT, cj, f, ck, aU int32
	var aV, cl, cm, Q, cn, co, cp, B, cq, R, cr, cs, ct, cu, S, cv int32
	var cw, cx, T, cy, aW, aX, cz, aY, ak, aZ, cA, U, C, cB, cC, cD int32
	var a0, V, cE, a1, cF, a2, al, am, an, cG, cH, cI, s, W, a3, a4 int32
	var cJ, a5, cK, X, D, Y, cL, a6, cM, cN, ao, cO, ap, cP, cQ, cR int32
	var cS, a7, cT, i, j, k, l, n, o, cU, cV, cW, cX, cY, cZ, t int32
	var c0, c1, c2 int32
	_ = cQ
	u = 0
	a8 = m.G1
	if a8 == 2 {
		goto h
	}
	Z = l0
	g = l1
	aq = u
	aa = u
	ar = u
	E = u
i:
	bj = m.G1
	if bj == 2 {
		goto j
	}
	h = u
k:
	bq = m.G1
	if bq == 0 {
		goto l
	}
	F = Z
	d = aq
	G = ar
m:
	bs = m.G1
	as = 0
	if base.B2i32(bs == as)|base.B2i32(h == as) != 0 {
		goto n
	}
	c = G
o:
	b3 = m.G1
	if b3 == 0 {
		goto p
	}
	aR = F
	aS = aa
	p = E
q:
	aj = aR
	O = aS
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = m.G1
	if cf == 0 {
		goto r
	}
	P = aj
s:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	f = P
u:
	ck = m.G1
	if ck == 0 {
		goto v
	}
	Q = O
w:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	B = Q
y:
	cq = m.G1
	if cq == 0 {
		goto z
	}
	R = f
A:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
C:
	ct = m.G1
	if ct == 0 {
		goto D
	}
	S = R
E:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
	T = S
G:
	cy = m.G1
	if cy == 0 {
		goto H
	}
	aX = T
I:
	cz = m.G1
	if cz != 0 {
		goto J
	}
	aY = -1
K:
	ak = aY
	aZ = B
L:
	cA = m.G1
	if cA == 0 {
		goto M
	}
	U = ak
	C = aZ
N:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
P:
	cD = m.G1
	if cD == 0 {
		goto Q
	}
	al = U
	am = g
	an = p
R:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 6) != 0 {
		goto S
	}
T:
	cI = m.G1
	if cI == 0 {
		a7 = C
		goto U
	}
	s = al
	W = am
	a3 = C
	a4 = an
V:
	cJ = m.G1
	if cJ == 0 {
		goto W
	}
	X = a3
	D = c
	Y = a4
X:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(h == 7) != 0 {
		goto Y
	}
	ao = Y
Z:
	cO = m.G1
	if cO == 0 {
		goto aa
	}
	ap = ao
ab:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 8) != 0 {
		goto ac
	}
ad:
	cS = m.G1
	if cS == 0 {
		goto ae
	}
af:
	a7 = X
U:
	cT = m.G1
	if cT == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 24
	bc = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	be = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Z = bd
	g = bi
	aq = be
	aa = bf
	ar = bg
	E = bh
	goto i
a:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = o
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 24
	m.StepsLeft = b
	return 0
j:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	h = bp
	goto k
l:
	br = m.G0
	v = br - 640
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+96)) = Z
	F = v + 112
	d = v
	G = v + 96
	goto m
n:
	ab = 0
	bt = m.G1
	if bt == 2 {
		goto ah
	}
	H = 512
	x = F
	ac = 16819443
	I = G
	at = ab
ai:
	bD = m.G1
	if bD == 2 {
		goto aj
	}
	au = ab
ak:
	bK = m.G1
	if bK == 0 {
		goto al
	}
	e = at
	aw = ab
am:
	bM = m.G1
	if bM == 0 {
		goto an
	}
	ad = H
ao:
	bN = m.G1
	ay = 0
	if base.B2i32(bN == ay)|base.B2i32(au == ay) != 0 {
		goto ap
	}
aq:
	bP = m.G1
	if bP == 0 {
		goto ar
	}
e:
	bS = m.G1
	if bS == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b2 = m.G1
	if b2 == 1 {
		i = F
		j = g
		k = aa
		l = G
		n = E
		o = 0
		goto a
	}
	c = az
	goto o
ah:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 20
	bx = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(w)+16))
	H = by
	x = bz
	ac = bA
	I = bB
	at = bC
	goto ai
at:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = e
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 20
	az = 0
	goto f
aj:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	au = bJ
	goto ak
al:
	bL = m.G0
	av = bL - 32
	m.G0 = av
	e = av
	aw = base.B2i32(H <= 0)
	goto am
an:
	if aw != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ax
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	ad = e + 8
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn1666(m, ad, ac, I)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto at
	}
	goto aq
ar:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(x+bQ))) = uint8(bR)
	goto e
as:
	m.G0 = e + 32
	az = x
	goto f
p:
	if c&3 == 0 {
		r = c
		goto b
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b4 == 0 {
		goto au
	}
	J = c + 1
	if J&3 == 0 {
		r = J
		goto b
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if b5 == 0 {
		z = J
		goto c
	}
	K = c + 2
	if K&3 == 0 {
		r = K
		goto b
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if b6 == 0 {
		z = K
		goto c
	}
	aA = 3
	L = c + aA
	if L&aA == 0 {
		r = L
		goto b
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if b7 == 0 {
		z = L
		goto c
	}
	ae = c + 4
	if ae&3 != 0 {
		z = ae
		goto c
	}
	r = ae
b:
	aB = r - 5
	aC = r - 4
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = 4
	aE = aB + aD
	af = aC + aD
	aF = *(*int32)(unsafe.Add(a, uint32(af)))
	aG = -2139062144
	if (16843008-aF|aF)&aG == aG {
		aB = aE
		aC = af
		goto av
	}
	aH = aE
	ag = af
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = 1
	aJ = aH + aI
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if b8 != 0 {
		aH = aJ
		ag = ag + aI
		goto aw
	}
	z = aJ
c:
	N = z - c
ax:
	b9 = base.B2i32(N <= 0)
	if N <= 0 {
		aL = b9
		aM = E
		goto g
	}
	A = N
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = d + 112 + A
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ai = base.B2i32(ca == 47)
	if ai == 0 {
		goto az
	}
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(cb)
	aO = A
	aP = ah
	aQ = ai
aA:
	aR = aO
	aS = aP
	p = aQ
	goto q
g:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aN = base.B2i32(cc == 47)
	if aN == 0 {
		goto aB
	}
aC:
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ce)
	aO = aN
	aP = aL
	aQ = aM
	goto aA
au:
	N = 0
	goto ax
az:
	aK = base.B2i32(A < 2)
	if aK == 0 {
		A = A - 1
		goto ay
	}
	aL = aK
	aM = ai
	goto g
aB:
	cd = 46
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cd)
	goto aC
r:
	cg = *(*int32)(unsafe.Add(a, _consts[9]))
	P = cg
	goto s
t:
	m.StepsLeft = b - 1
	ci = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, 67108864, 420)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cj = m.G1
	if cj == aT {
		i = P
		j = g
		k = O
		l = c
		n = p
		o = aT
		goto a
	}
	f = ci
	goto u
v:
	if f < 0 {
		goto aD
	}
	cl = base.B2i32(2 < uint32(f))
	if 2 < uint32(f) {
		s = f
		W = g
		a3 = cl
		a4 = p
		goto V
	}
	cm = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = cm
	goto w
aD:
	aU = *(*int32)(unsafe.Add(a, _consts[11]))
	aV = base.B2i32(aU == 27)
	if aU == 27 {
		aj = f
		O = aV
		goto d
	}
	ak = f
	aZ = aV
	goto L
x:
	m.StepsLeft = b - 1
	co = m.T0[Q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		i = f
		j = g
		k = Q
		l = c
		n = p
		o = 2
		goto a
	}
	B = co
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = c
	R = d + 80
	goto A
B:
	m.StepsLeft = b - 1
	Fn1651(m, 28, 16904680, R)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		i = R
		j = g
		k = B
		l = c
		n = p
		o = 3
		goto a
	}
	goto C
D:
	cu = *(*int32)(unsafe.Add(a, _consts[9]))
	S = cu
	goto E
F:
	m.StepsLeft = b - 1
	cw = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, 16848831, 67108864, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		i = S
		j = g
		k = B
		l = c
		n = p
		o = 4
		goto a
	}
	T = cw
	goto G
H:
	aW = base.B2i32(0 <= T)
	if 0 <= T {
		aj = aW
		O = B
		goto d
	}
	aX = aW
	goto I
J:
	aY = aX
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 45811
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 16878897
	U = d + 32
	C = 14
	goto N
O:
	m.StepsLeft = b - 1
	Fn1651(m, 14, 16912267, U)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		i = U
		j = g
		k = C
		l = c
		n = p
		o = 5
		goto a
	}
	goto P
Q:
	a0 = d + 16
	V = *(*int32)(unsafe.Add(a, _consts[11]))
	cE = *(*int32)(unsafe.Add(a, _consts[12]))
	if cE != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 18896836
aE:
	if uint32(V) <= 76 {
		goto aF
	}
	a1 = 0
aG:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[13]))))
	a2 = cF + 18658320
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16778585
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(d))) = 45811
	al = V
	am = a0
	an = a2
	goto R
aF:
	a1 = V
	goto aG
S:
	m.StepsLeft = b - 1
	Fn1651(m, 14, 16819247, d)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		i = al
		j = am
		k = C
		l = c
		n = an
		o = 6
		goto a
	}
	goto T
W:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = a5
	cK = *(*int32)(unsafe.Add(a, _consts[14]))
	X = a5
	D = cK
	Y = d - -64
	goto X
Y:
	a6 = 1
	m.StepsLeft = b - 1
	cM = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, s, a6, Y)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == a6 {
		i = s
		j = W
		k = X
		l = D
		n = Y
		o = 7
		goto a
	}
	ao = cM
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ao | 1
	ap = d + 48
	goto ab
ac:
	m.StepsLeft = b - 1
	cQ = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, s, 2, ap)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		i = s
		j = W
		k = X
		l = D
		n = ap
		o = 8
		goto a
	}
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	goto af
ag:
	m.G0 = d + 640
	m.StepsLeft = b
	return a7
}
func Fn1995(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aX, aY, aZ, a0, a1, e, a2, a3, a4, a5, a6, a7, a8, b, ad int32
	var ae, af, ag, ah, ai, a9, ba, bb, bc, bd, be, bf, p, bg, aj, G int32
	var bh, j, ak, al, am, k, an, H, ao, ap, I, aq, q, bi, r, s int32
	var t, d, l, J, bj, ar, bk, K, L, bl, u, n, bm, as, bn, bo int32
	var v, bp, at, au, w, x, bq, N, O, br, av, P, bs, aw, bt, y int32
	var g, bu, z, bv, ax, bw, ay, bx, az, h, A, B, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, Q, aK, aL, by, aM, bz, aN, bA, bB, R int32
	var C, S, bC, bD, bE, o, bF, bG, bH, T, U, V, W, X, bI, bJ int32
	var bK, bL, bM, bN, f, bO, bP, bQ int32
	var aO, bR, bS, aP, Y, bT, bU, bV, bW, bX, bY, aQ, aR, aS, bZ, aT int64
	var aU, D, E, F, Z, aV, b0, aa, b1, aW, ab, ac int64
	i = 0
	aO = 0
	aX = m.G1
	if aX == 2 {
		goto e
	}
	b = l0
	ad = i
	ae = i
	af = i
	ag = i
	ah = i
	ai = i
	aP = aO
	Y = aO
f:
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	p = i
h:
	bg = m.G1
	if bg == 0 {
		goto i
	}
	r = ad
	s = ae
	t = af
	d = ag
	l = ah
	J = ai
	E = aP
	F = Y
j:
	bj = m.G1
	if bj == 0 {
		goto k
	}
	u = r
	n = s
l:
	bm = m.G1
	as = 0
	if base.B2i32(bm == as)|base.B2i32(p == as) != 0 {
		goto m
	}
	v = u
n:
	bp = m.G1
	if bp == 0 {
		goto o
	}
	au = v
p:
	w = au
	x = n
c:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	N = w
	O = x
d:
	br = m.G1
	if br == 0 {
		goto r
	}
s:
	av = N
	P = O
t:
	bs = m.G1
	if bs == 0 {
		goto u
	}
	y = av
	g = t
v:
	bu = m.G1
	if bu == 0 {
		goto w
	}
	z = y
x:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(p == 1) != 0 {
		goto y
	}
z:
	ay = z
A:
	bx = m.G1
	if bx == 0 {
		goto B
	}
	aI = ay
	aJ = P
	Z = E
C:
	Q = aI
	aK = aJ
	aL = l
	aV = F
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	by = m.G1
	if by == 0 {
		goto E
	}
	R = Q
	C = aK
	S = aL
	aa = aV
F:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(p == 2) != 0 {
		goto G
	}
	o = C
H:
	bF = m.G1
	if bF == 0 {
		goto I
	}
J:
	bH = m.G1
	if bH == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 44
	a1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bR = *(*int64)(unsafe.Add(a, uint32(e)+24))
	bS = *(*int64)(unsafe.Add(a, uint32(e)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = a2
	ad = a8
	ae = a3
	af = a4
	ag = a5
	ah = a6
	ai = a7
	aP = bR
	Y = bS
	goto f
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = X
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = W
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = J
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 44
	m.StepsLeft = c
	return 0
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	p = bf
	goto h
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	G = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+224))
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if j <= 0 {
		q = j
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+100))
	al = 0
	if j != 1 {
		goto L
	}
	ap = al
	I = j
M:
	aq = ak + ap*48
	bX = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	if bX != 0 {
		q = I
		goto b
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = bY
	q = I
b:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if aQ == 0 {
		goto N
	}
	aR = 1
	aS = base.I64_extend_i32_u(G)
	bZ = base.I64_div_s(aQ-aR, aS)
	aT = bZ + aR
	aU = aT
	D = aS * aT
O:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	r = bi
	s = q
	t = base.B2i32(uint32(G) < uint32(aj))
	d = bh
	l = G
	J = aj
	E = D
	F = aU
	goto j
L:
	am = al
	k = ak + 56
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	an = k - 48
	bT = *(*int64)(unsafe.Add(a, uint32(an)))
	if bT == 0 {
		goto Q
	}
R:
	bV = *(*int64)(unsafe.Add(a, uint32(k)))
	if bV == 0 {
		goto S
	}
T:
	H = am + 2
	if j&2147483646 != H {
		am = H
		k = k + 96
		goto P
	}
	ao = base.B2i32(j&1 == 0)
	if j&1 == 0 {
		q = ao
		goto b
	}
	ap = H
	I = ao
	goto M
Q:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(an))) = bU
	goto R
S:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(k))) = bW
	goto T
N:
	aU = Y
	D = 0
	goto O
k:
	if r != 0 {
		w = r
		x = s
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	bk = base.B2i32(ar == 4)
	if ar == 4 {
		w = bk
		x = s
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 0 {
		N = K
		O = L
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)+48))
	u = K
	n = bl
	goto l
m:
	m.StepsLeft = c - 1
	bn = m.T0[n].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	c = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		T = u
		U = n
		V = t
		W = l
		ab = E
		ac = F
		X = 0
		goto a
	}
	v = bn
	goto n
o:
	at = base.B2i32(v&512 == 0)
	if v&512 == 0 {
		N = at
		O = n
		goto d
	}
	au = at
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(d))) = -2926318169871755815
	av = w
	P = x
	goto t
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto s
u:
	if t != 0 {
		goto U
	}
	aw = J
V:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	y = base.B2i32(bt == 4)
	g = aw
	goto v
U:
	aw = l
	goto V
w:
	if y != 0 {
		ay = y
		goto A
	}
	z = b + 52
	goto x
y:
	m.StepsLeft = c - 1
	Fn1684(m, 4, z)
	a = m.M
	c = m.StepsLeft
	ax = 1
	bw = m.G1
	if bw == ax {
		T = z
		U = P
		V = g
		W = l
		ab = E
		ac = F
		X = ax
		goto a
	}
	goto z
B:
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h = 16711935
	A = 8
	B = 24
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_rotr(az&h, A) | base.I32_rotr(az, B)&h
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = base.I32_rotr(aA&h, A) | base.I32_rotr(aA, B)&h
	aB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = base.I32_rotr(aB&h, A) | base.I32_rotr(aB, B)&h
	aC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = base.I32_rotr(aC&h, A) | base.I32_rotr(aC, B)&h
	aD = g - 28
	aE = 0
	aF = base.B2i32(aD == aE)
	if aF == aE {
		goto W
	}
	aH = aF
X:
	aI = 0 - g
	aJ = aH
	Z = base.I64_extend_i32_u(g)
	goto C
W:
	aG = d + 28
	base.MemoryFill(m, aG, int32(0), aD)
	aH = aG
	goto X
E:
	aM = Q + g
	bz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if !(uint32(bz) <= uint32(aM)) {
		b0 = *(*int64)(unsafe.Add(a, uint32(b)+80))
		aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
		bA = *(*int32)(unsafe.Add(a, uint32(aN)))
		bB = *(*int32)(unsafe.Add(a, uint32(bA)+12))
		R = aM
		C = aN
		S = bB
		aa = b0
		goto F
	}
	m.StepsLeft = c
	return 0
G:
	m.StepsLeft = c - 1
	bD = m.T0[S].(func(*base.Module, int32, int32, int32, int64) int32)(m, C, d, g, aa)
	a = m.M
	c = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		T = R
		U = C
		V = g
		W = S
		ab = Z
		ac = aa
		X = 2
		goto a
	}
	o = bD
	goto H
I:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	aW = b1 + Z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	bG = base.B2i32(o == 0)
	if o == 0 {
		Q = R
		aK = o
		aL = bG
		aV = aW
		goto D
	}
	goto J
K:
	m.StepsLeft = c
	return o
}
func Fn2009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, a6, a7, a8, a9, ba, e, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var L, f, N, n, d, ay, az, O, P, bk, bl, bm, bn, bo, bp, bq int32
	var o, br, bs, aA, bt, af, c, bu, Q, bv, R, bw, aB, bx, by, S int32
	var bz, aC, aD, bA, bB, aE, bC, bD, bE, aF, aG, ag, aH, aI, aJ, ah int32
	var p, aK, aL, bF, aM, bG, T, U, q, bH, bI, aN, bJ, V, bK, aO int32
	var bL, bM, ai, j, bN, D, bO, bP, bQ, k, bR, aP, E, r, bS, bT int32
	var bU, bV, bW, bX, W, bY, X, aQ, aj, aR, aS, g, Y, Z, bZ, ak int32
	var b0, b1, b2, b3, b4, al, b5, b6, b7, h, aT, aU, b8, b9, ca, cb int32
	var cc, cd, ce, aa, cf, cg, ch, ab, s, ci, aV, aW, aX, aY, am, an int32
	var cj, aZ, ck, cl, ao, cm, t, ap, l, cn, co, ac, cp, cq, a0, cr int32
	var ad, a1, a2, cs, ct, a3, cu, aq, cv, ar, cw, cx, cy, a4, a5, cz int32
	var as, at, au, av, cA, cB, cC, cD, cE, cF, aw, cG, cH, cI, F, cJ int32
	var G, cK, cL, cM, cN, H, I, J, K, cO, u, cP, ae, cQ, cR, ax int32
	var cS, cT, cU, v, w, x, y, z, A, B, cV, cW, cX, cY, cZ, c0 int32
	var i, c1, c2, c3 int32
	C = 0
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	L = l0
	f = l1
	N = l2
	n = l3
	d = l4
	ay = C
	az = C
	O = C
	P = C
h:
	bk = m.G1
	if bk == 2 {
		goto i
	}
	o = C
j:
	br = m.G1
	if br == 0 {
		goto k
	}
	af = ay
	c = az
l:
	bu = m.G1
	if bu == 0 {
		goto m
	}
	Q = af
n:
	bv = m.G1
	if bv == 0 {
		goto o
	}
	R = L
p:
	bw = m.G1
	aB = 0
	if base.B2i32(bw == aB)|base.B2i32(o == aB) != 0 {
		goto q
	}
r:
	by = m.G1
	if by == 0 {
		goto s
	}
	S = R
t:
	bz = m.G1
	if bz == 0 {
		goto u
	}
	aH = Q
	aI = O
	aJ = P
v:
	ah = S
	p = aH
	aK = aI
	aL = aJ
w:
	bF = m.G1
	if bF == 0 {
		goto x
	}
	T = ah
	U = aK
	q = aL
y:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(o == 1) != 0 {
		goto z
	}
	V = T
A:
	bK = m.G1
	if bK == 0 {
		goto B
	}
	ai = V
	j = U
C:
	bN = m.G1
	if bN == 0 {
		goto D
	}
	D = ai
E:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(o == 2) != 0 {
		goto F
	}
G:
	bQ = m.G1
	if bQ == 0 {
		goto H
	}
	k = D
I:
	bR = m.G1
	if bR == 0 {
		goto J
	}
	E = f
	r = p
K:
	bS = m.G1
	if bS == 0 {
		goto L
	}
M:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(o == 3) != 0 {
		goto N
	}
O:
	bV = m.G1
	if bV == 0 {
		goto P
	}
Q:
	bW = m.G1
	if bW == 0 {
		goto R
	}
	g = E
	Y = r
	Z = j
S:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(o == 4) != 0 {
		goto T
	}
	G = k
U:
	cK = m.G1
	if cK == 0 {
		goto V
	}
W:
	H = G
	I = g
	J = Y
	K = Z
d:
	cO = m.G1
	if cO == 0 {
		goto X
	}
	ax = d
Y:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(o == 5) != 0 {
		goto Z
	}
a:
	cU = m.G1
	if cU == 0 {
		goto aa
	}
ab:
	m.StepsLeft = b
	return
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 36
	ba = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	be = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = bb
	f = bj
	N = bc
	n = bd
	d = be
	ay = bf
	az = bg
	O = bh
	P = bi
	goto h
b:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = B
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = A
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 36
	m.StepsLeft = b
	return
i:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	o = bq
	goto j
k:
	bs = m.G0
	aA = bs - 48
	m.G0 = aA
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	af = bt
	c = aA
	goto l
m:
	if af != 0 {
		goto a
	}
	Q = 0
	goto n
o:
	switch f {
	case 0:
	case 1:
		ah = L
		p = Q
		aK = O
		aL = P
		goto w
	default:
		S = L
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 75232
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16837834
	R = c + 32
	goto p
q:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912267, R)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		v = R
		w = f
		x = d
		y = Q
		z = O
		A = P
		B = 0
		goto b
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = 11
	goto a
u:
	aC = 2
	aD = f - aC
	bA = *(*int32)(unsafe.Add(a, uint32(S)+40))
	bB = base.I32_div_u_s(bA, int32(5))
	aE = 1
	bC = base.I32_rem_u_s(aD, bB+aE)
	bD = *(*int32)(unsafe.Add(a, _consts[15]))
	bE = *(*int32)(unsafe.Add(a, uint32(S)+36))
	aF = base.I32_div_u_s(bD, bE)
	aG = aD - bC
	if aF == aG+aE {
		goto ac
	}
	ag = aC
ad:
	aH = aG + ag
	aI = ag
	aJ = aF
	goto v
ac:
	ag = 3
	goto ad
x:
	aM = *(*int32)(unsafe.Add(a, uint32(ah)))
	bG = *(*int32)(unsafe.Add(a, uint32(aM)+220))
	T = aM
	U = c + 44
	q = bG
	goto y
z:
	m.StepsLeft = b - 1
	bI = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, T, p, U, 0)
	a = m.M
	b = m.StepsLeft
	aN = 1
	bJ = m.G1
	if bJ == aN {
		v = T
		w = f
		x = d
		y = p
		z = U
		A = q
		B = aN
		goto b
	}
	V = bI
	goto A
B:
	if V == 0 {
		aO = *(*int32)(unsafe.Add(a, uint32(c)+44))
		bL = *(*int32)(unsafe.Add(a, uint32(aO)+8))
		bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
		ai = aO
		j = base.B2i32(bM == 0)
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	goto a
D:
	if j != 0 {
		k = ai
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 75245
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16837834
	D = c + 16
	goto E
F:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912267, D)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		v = D
		w = f
		x = d
		y = p
		z = j
		A = q
		B = 2
		goto b
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = 11
	H = D
	I = f
	J = p
	K = j
	goto d
J:
	aP = (p ^ -1 + f) * 5
	E = aP
	r = base.B2i32(0 <= aP)
	goto K
L:
	if r != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 75250
	*(*int32)(unsafe.Add(a, uint32(c))) = 16837834
	goto M
N:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912267, c)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		v = k
		w = E
		x = d
		y = r
		z = j
		A = q
		B = 3
		goto b
	}
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = 11
	H = k
	I = E
	J = r
	K = j
	goto d
R:
	bX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	W = bX + E
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if N == bY {
		goto ae
	}
	aR = r
	aS = j
af:
	g = W
	Y = aR
	Z = aS
	goto S
ae:
	X = *(*int32)(unsafe.Add(a, uint32(W)+1))
	aQ = 16711935
	aj = base.I32_rotr(X&aQ, int32(8))
	if aj|base.I32_rotr(X, int32(24))&aQ == n {
		H = k
		I = W
		J = X
		K = aj
		goto d
	}
	aR = X
	aS = aj
	goto af
T:
	ak = 0
	b0 = m.G1
	if b0 == 2 {
		goto ag
	}
	h = k
	aT = ak
	aU = ak
ah:
	b8 = m.G1
	if b8 == 2 {
		goto ai
	}
	aa = ak
aj:
	cf = m.G1
	if cf == 0 {
		goto ak
	}
	ab = aT
	s = aU
al:
	ci = m.G1
	if ci == 0 {
		goto am
	}
	am = ab
	an = s
an:
	cj = m.G1
	aZ = 0
	if base.B2i32(cj == aZ)|base.B2i32(aa == aZ) != 0 {
		goto ao
	}
	ao = h
ap:
	cm = m.G1
	if cm == 0 {
		goto aq
	}
	t = ao
	ap = am
	l = an
f:
	cn = m.G1
	if cn == 0 {
		goto ar
	}
	ac = ap
as:
	cp = m.G1
	cq = m.G1
	if cq != 0 {
		goto at
	}
	if ac != 0 {
		a5 = ac
		goto au
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+156))
	cr = *(*int32)(unsafe.Add(a, uint32(l)+168))
	ad = a0
	a1 = base.B2i32(uint32(a0) <= uint32(cr))
av:
	if a1 != 0 {
		goto aw
	}
	a2 = 1
ax:
	if a2 != 0 {
		goto ay
	}
	ar = t
az:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(aa == 2) != 0 {
		goto aA
	}
	a4 = ad
aB:
	a5 = a4
au:
	cz = m.G1
	if cz == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cJ = m.G1
	if cJ == 1 {
		v = k
		w = g
		x = d
		y = Y
		z = Z
		A = q
		B = 4
		goto b
	}
	G = F
	goto U
ag:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 12
	b4 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(al)))
	b6 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	h = b5
	aT = b7
	aU = b6
	goto ah
e:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = av
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = as
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = au
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	F = 0
	goto c
ai:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aa = ce
	goto aj
ak:
	cg = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	ab = base.B2i32(ch&4 == 0)
	s = cg
	goto al
am:
	if ab != 0 {
		t = h
		ap = ab
		l = s
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aX = base.B2i32(uint32(aV) < uint32(aW))
	if uint32(aV) < uint32(aW) {
		t = h
		ap = aX
		l = s
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)+104))
	if aY != 0 {
		am = aX
		an = aY
		goto an
	}
	F = 0
	goto c
ao:
	m.StepsLeft = b - 1
	ck = Fn1746(m, h)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		as = h
		at = am
		au = an
		av = 0
		goto e
	}
	ao = ck
	goto ap
aq:
	F = ao
	goto c
ar:
	co = *(*int32)(unsafe.Add(a, uint32(l)+44))
	ac = co
	goto as
at:
	ad = ac
	a1 = l
	goto av
aw:
	a2 = cp
	goto ax
ay:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(aa == 1) != 0 {
		goto aD
	}
	aq = t
aE:
	cv = m.G1
	if cv == 0 {
		goto aF
	}
	ar = aq
	goto az
aD:
	m.StepsLeft = b - 1
	ct = Fn1747(m, t)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cu = m.G1
	if cu == a3 {
		as = t
		at = ad
		au = l
		av = a3
		goto e
	}
	aq = ct
	goto aE
aF:
	F = aq
	goto c
aA:
	m.StepsLeft = b - 1
	cx = Fn1748(m, ar)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		as = ar
		at = ad
		au = l
		av = 2
		goto e
	}
	a4 = cx
	goto aB
aC:
	F = a5
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		H = G
		I = g
		J = Y
		K = Z
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(N)
	cL = int32(uint32(n) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(cL)
	cM = int32(uint32(n) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(cM)
	cN = int32(uint32(n) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cN)
	goto W
X:
	u = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if u == 0 {
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+28)))
	if cP&32 == 0 {
		ax = u
		goto Y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+144))
	*(*int32)(unsafe.Add(a, uint32(ae)+144)) = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	*(*int32)(unsafe.Add(a, uint32(ae)+128)) = cR - 1
	goto a
Z:
	m.StepsLeft = b - 1
	Fn1712(m, ax)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		v = H
		w = I
		x = ax
		y = J
		z = K
		A = q
		B = 5
		goto b
	}
	goto a
aa:
	m.G0 = c + 48
	goto ab
}
func Fn2293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aM, aN, aO, aP, aQ, e, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var c, h, t, ah, ai, S, aj, H, T, a0, a1, a2, a3, a4, a5, a6 int32
	var n, a7, a8, ak, al, u, U, I, a9, am, k, ba, an, bb, bc, d int32
	var bd, V, ao, W, J, X, be, ap, aq, ar, as, o, p, bf, bg, bh int32
	var Y, q, bi, Z, K, aa, at, bj, bk, au, L, ab, av, aw, ax, bl int32
	var ay, N, v, bm, ac, O, bn, bo, az, bp, aA, bq, br, aB, i, r int32
	var l, bs, P, aC, aD, aE, g, s, w, x, y, bt, bu, bv, bw, bx int32
	var by, bz, bA, aF, aG, bB, bC, bD, bE, bF, Q, bG, bH, R, bI, bJ int32
	var bK, ad, bL, bM, bN, bO, bP, aH, aI, aJ, aK, bQ, bR, ae, bS, bT int32
	var af, bU, z, A, B, C, D, E, F, G, bV, bW, bX, bY, bZ, b0 int32
	var f, b1, b2, b3 int32
	var b4, aL, ag int64
	_, _ = bM, bO
	j = 0
	aM = m.G1
	if aM == 2 {
		goto h
	}
	c = l0
	h = l1
	t = l2
	ah = j
	ai = j
	S = j
	aj = j
	H = j
	T = j
	aL = 0
i:
	a0 = m.G1
	if a0 == 2 {
		goto j
	}
	n = j
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	u = ah
	U = ai
	I = aj
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	k = U
	ag = aL
o:
	ba = m.G1
	an = 0
	if base.B2i32(ba == an)|base.B2i32(n == an) != 0 {
		goto p
	}
	d = S
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	W = u
	J = I
	X = T
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	ap = H
u:
	aq = W
	ar = k
	as = J
	o = ap
	p = X
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = m.G1
	if bf == 0 {
		goto w
	}
	Y = aq
	q = as
x:
	bi = m.G1
	if bi == 0 {
		goto y
	}
	ac = Y
	O = ar
z:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(n == 1) != 0 {
		goto A
	}
	aA = ac
B:
	bq = m.G1
	if bq == 0 {
		goto C
	}
	aB = p
D:
	i = aA
	r = O
	l = aB
b:
	bs = m.G1
	if bs == 0 {
		goto E
	}
	aD = q
	aE = o
F:
	g = i
	s = r
	w = aD
	x = aE
	y = l
e:
	bt = m.G1
	bu = m.G1
	if bu != 0 {
		goto G
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bv) <= uint32(d) {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bw) <= uint32(d) {
		goto H
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if uint32(d) < uint32(by) {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
	m.StepsLeft = b
	return g
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 44
	aQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b4 = *(*int64)(unsafe.Add(a, uint32(e)+36))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aR
	h = aZ
	t = aS
	ah = aT
	ai = aU
	S = aV
	aj = aW
	H = aX
	T = aY
	aL = b4
	goto i
a:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = G
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = ag
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 44
	m.StepsLeft = b
	return 0
j:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	n = a6
	goto k
l:
	m.StepsLeft = b - 1
	a8 = Fn9825(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ak = Fn9816(m, h, 95, a8+1)
	a = m.M
	b = m.StepsLeft
	al = 0
	u = al
	U = ak
	I = base.B2i32(ak == al)
	goto m
c:
	bU = m.G1
	if bU == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if I != 0 {
		af = u
		goto c
	}
	am = U - h
	k = am
	ag = base.I64_extend_i32_s(am) + 1
	goto o
p:
	m.StepsLeft = b - 1
	bb = Fn1677(m, c, ag)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		z = c
		A = u
		B = k
		C = S
		D = I
		E = H
		F = T
		G = 0
		goto a
	}
	d = bb
	goto q
r:
	if d == 0 {
		af = u
		goto c
	}
	if k != 0 {
		goto J
	}
K:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(k+d))) = uint8(V)
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = V
	J = base.B2i32(ao <= V)
	X = ao
	goto s
J:
	base.MemoryCopy(m, d, h, k)
	goto K
t:
	if J != 0 {
		g = W
		s = k
		w = J
		x = H
		y = X
		goto e
	}
	ap = 0
	goto u
w:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+o<<4)))
	Y = base.B2i32(t == 0)
	q = bh
	goto x
y:
	if Y != 0 {
		goto d
	}
	Z = t
	K = q
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aa == at {
		goto M
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[16]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[16]))))
	if bj != bk {
		goto N
	}
O:
	au = 1
	Z = Z + au
	K = K + au
	goto L
d:
	N = 0
	m.StepsLeft = b - 1
	v = Fn1845(m, c, d, q)
	a = m.M
	b = m.StepsLeft
	if v == N {
		i = N
		r = v
		l = p
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(v)+43)))
	if bm != 1 {
		i = N
		r = v
		l = p
		goto b
	}
	ac = N
	O = v
	goto z
N:
	if o != 0 {
		ay = K
		goto g
	}
	L = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[17]))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t+L))))
	if ab == av {
		goto Q
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[16]))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[16]))))
	bl = base.B2i32(aw != ax)
	if aw != ax {
		ay = bl
		goto g
	}
R:
	L = L + 1
	goto P
M:
	if aa != 0 {
		goto O
	}
	goto d
g:
	i = 0
	r = ay
	l = p
	goto b
Q:
	if ab == 0 {
		goto d
	}
	goto R
A:
	m.StepsLeft = b - 1
	bo = Fn2439(m, c, O, h)
	a = m.M
	b = m.StepsLeft
	az = 1
	bp = m.G1
	if bp == az {
		z = c
		A = ac
		B = O
		C = d
		D = q
		E = o
		F = p
		G = az
		goto a
	}
	aA = bo
	goto B
C:
	br = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aB = br
	goto D
E:
	P = o + 1
	if l <= P {
		g = i
		s = r
		w = q
		x = P
		y = l
		goto e
	}
	aC = base.B2i32(i == 0)
	if i == 0 {
		aq = i
		ar = r
		as = aC
		o = P
		p = l
		goto v
	}
	aD = aC
	aE = P
	goto F
G:
	aF = h
S:
	if aF != 0 {
		goto T
	}
	aG = 1
U:
	if aG != 0 {
		goto V
	}
W:
	bE = m.G1
	if bE == 0 {
		goto X
	}
	Q = c
Y:
	bG = m.G1
	if bG == 0 {
		goto Z
	}
	R = Q
aa:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(n == 3) != 0 {
		goto ab
	}
	ad = s
ac:
	bL = m.G1
	if bL == 0 {
		goto ad
	}
	aI = R
ae:
	aJ = aI
	aK = ad
af:
	bQ = m.G1
	if bQ == 0 {
		goto ag
	}
	ae = aJ
ah:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(n == 4) != 0 {
		goto ai
	}
aj:
	af = g
	goto c
f:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+552))
	aF = base.B2i32(bA == 0)
	goto S
H:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	m.StepsLeft = b
	return g
T:
	aG = bt
	goto U
V:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(n == 2) != 0 {
		goto ak
	}
al:
	bD = m.G1
	if bD == 0 {
		goto am
	}
	goto W
ak:
	m.StepsLeft = b - 1
	Fn1656(m, c, d)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		z = c
		A = g
		B = s
		C = d
		D = w
		E = x
		F = y
		G = 2
		goto a
	}
	goto al
am:
	m.StepsLeft = b
	return g
X:
	bF = *(*int32)(unsafe.Add(a, _consts[18]))
	Q = base.B2i32(bF == 0)
	goto Y
Z:
	if Q != 0 {
		aJ = Q
		aK = s
		goto af
	}
	bH = *(*int32)(unsafe.Add(a, _consts[19]))
	R = bH
	goto aa
ab:
	m.StepsLeft = b - 1
	bJ = m.T0[R].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		z = R
		A = g
		B = s
		C = d
		D = w
		E = x
		F = y
		G = 3
		goto a
	}
	ad = bJ
	goto ac
ad:
	bM = 18705640
	bN = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = bN - ad
	bO = 18705676
	bP = *(*int32)(unsafe.Add(a, _consts[21]))
	aH = bP - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = aH
	aI = aH
	goto ae
ag:
	bR = *(*int32)(unsafe.Add(a, _consts[22]))
	ae = bR
	goto ah
ai:
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		z = ae
		A = g
		B = aK
		C = d
		D = w
		E = x
		F = y
		G = 4
		goto a
	}
	goto aj
I:
	m.StepsLeft = b
	return af
}
func Fn2387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bG, bH, bI, bJ, bK, c, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, s, f, t, aA, F, aB, aC, G, aD, aE int32
	var R, aF, aG, aH, aI, b0, b1, b2, b3, b4, b5, b6, aJ, b7, b8, aK int32
	var aL, S, b9, aM, aN, i, aO, ca, cb, T, aP, j, U, w, cc, V int32
	var cd, W, aQ, X, Y, Z, aR, ce, cf, aS, k, aT, x, cg, ch, ci int32
	var cj, ck, cl, cm, aa, ab, ac, aU, cn, co, aV, y, ad, o, H, cp int32
	var aW, cq, aX, n, cr, ae, cs, af, aY, aZ, ct, I, ag, J, K, cu int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, ah, a9, ai, z, aj, ba, L int32
	var g, h, ak, bb, A, bc, bd, be, cv, cw, bf, al, u, cx, cy, B int32
	var cz, am, bg, bh, bi, an, cA, ao, cB, N, C, ap, bj, cC, cD, bk int32
	var bl, aq, bm, ar, O, as, cE, at, bn, cF, bo, D, E, cG, cH, bp int32
	var cI, cJ, bq, v, cK, br, p, cL, bs, bt, cM, bu, bv, P, Q, cN int32
	var bw, bx, by, q, r, l, cO, bz, cP, au, av, aw, ax, cQ, bA, bB int32
	var bC, ay, az, bD, bE, cR, bF, cS, cT, cU, cV, cW, cX, d, cY, cZ int32
	var c0 int32
	e = 0
	bG = m.G1
	if bG == 2 {
		goto k
	}
	s = l0
	f = l1
	t = l2
	aA = l3
	F = l4
	aB = e
	aC = e
	G = e
	aD = e
	aE = e
	R = e
	aF = e
	aG = e
	aH = e
	aI = e
l:
	b0 = m.G1
	if b0 == 2 {
		goto m
	}
	aJ = e
n:
	b7 = m.G1
	if b7 == 0 {
		goto o
	}
	ad = aB
	o = aE
	H = aF
p:
	cp = m.G1
	if cp == 0 {
		goto q
	}
	a1 = ad
	a2 = aC
	a3 = G
	a4 = aD
	a5 = R
	a6 = aG
	a7 = aH
	a8 = aI
r:
	ah = s
	a9 = f
	ai = t
	z = aA
	aj = F
	ba = a1
	L = a2
	g = a3
	h = a4
	ak = o
	bb = a5
	A = H
	bc = a6
	bd = a7
	be = a8
	cv = aJ
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = m.G1
	if cw == 0 {
		goto t
	}
	al = ba
	u = bb
u:
	cx = m.G1
	if cx == 0 {
		goto v
	}
	O = al
	as = L
w:
	cE = m.G1
	if cE == 0 {
		goto x
	}
	D = O
	E = as
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
A:
	cH = m.G1
	bp = 0
	if base.B2i32(cH == bp)|base.B2i32(cv == bp) != 0 {
		goto B
	}
C:
	cJ = m.G1
	if cJ != 0 {
		goto D
	}
	bq = 1
E:
	v = bq
f:
	cK = m.G1
	if cK == 0 {
		goto F
	}
	br = v
	p = E
G:
	cL = m.G1
	if cL == 0 {
		goto H
	}
	P = br
	Q = p
c:
	cN = m.G1
	if cN == 0 {
		goto I
	}
	bx = P
	by = g
J:
	q = bx
	r = Q
	l = by
b:
	cO = m.G1
	if cO == 0 {
		goto K
	}
L:
	cP = m.G1
	if cP == 0 {
		ay = aj
		az = l
		bD = ak
		bE = A
		goto M
	}
	au = aj
	av = l
	aw = ak
	ax = A
g:
	cQ = m.G1
	if cQ == 0 {
		goto N
	}
	bB = av
	bC = aw
O:
	ay = au
	az = bB
	bD = bC
	bE = ax
M:
	cR = m.G1
	if cR == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 60
	bK = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = bL
	f = bZ
	t = bM
	aA = bN
	F = bO
	aB = bP
	aC = bQ
	G = bR
	aD = bS
	aE = bT
	R = bU
	aF = bV
	aG = bW
	aH = bX
	aI = bY
	goto l
Q:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bc
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bd
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = be
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 60
	m.StepsLeft = b
	return 0
m:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aJ = b6
	goto n
o:
	b8 = m.G0
	aK = b8 - 16
	m.G0 = aK
	aL = *(*int32)(unsafe.Add(a, uint32(s)+112))
	if aL != 0 {
		goto R
	}
	S = s
S:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+27)))
	if b9&8 != 0 {
		goto T
	}
	i = 0
U:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	T = *(*int32)(unsafe.Add(a, uint32(cb)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(T)+48))
	if aP != 0 {
		goto V
	}
	x = aO
W:
	if i == 0 {
		goto X
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if cg == 151 {
		goto Y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if cj == ck {
		goto h
	}
	y = x
d:
	ad = base.B2i32(y == 0)
	o = y
	H = aK
	goto p
R:
	S = aL
	goto S
T:
	aM = *(*int32)(unsafe.Add(a, uint32(S)+176))
	if aM != 0 {
		goto Z
	}
	aN = 0
aa:
	i = aN
	goto U
Z:
	aN = aM + 8
	goto aa
V:
	j = aO
	U = aP
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(w)+10)))
	if cc != 0 {
		k = j
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if V != cd {
		k = j
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aQ != 0 {
		goto ac
	}
	if W != 0 {
		k = j
		goto a
	}
	if T == V {
		k = j
		goto a
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = j
	k = w
a:
	aT = *(*int32)(unsafe.Add(a, uint32(U)))
	if aT != 0 {
		j = k
		U = aT
		goto ab
	}
	x = k
	goto W
ac:
	if W == 0 {
		k = j
		goto a
	}
	X = W
	Y = aQ
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if Z == aR {
		goto af
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[16]))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[16]))))
	if ce != cf {
		k = j
		goto a
	}
ag:
	aS = 1
	X = X + aS
	Y = Y + aS
	goto ae
af:
	if Z != 0 {
		goto ag
	}
	if T != V {
		goto ad
	}
	k = j
	goto a
X:
	y = x
	goto d
h:
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aa = cl
	ab = cm
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if ac == aU {
		goto ai
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[16]))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[16]))))
	if cn == co {
		goto i
	}
	y = x
	goto d
Y:
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ci
	goto h
i:
	aV = 1
	aa = aa + aV
	ab = ab + aV
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = x
	y = i
	goto d
ai:
	if ac == 0 {
		goto aj
	}
	goto i
q:
	if ad != 0 {
		au = F
		av = G
		aw = o
		ax = H
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+34)))
	aX = cq & 4
	if aX != 0 {
		J = aX
		K = R
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+56))
	cr = base.B2i32(n == 0)
	if n == 0 {
		J = cr
		K = n
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if ae != 0 {
		goto ak
	}
al:
	if o == n {
		au = F
		av = G
		aw = o
		ax = H
		goto g
	}
	I = o
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(I)+36))
	if ag == 0 {
		goto an
	}
	if ag != n {
		I = ag
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = 0
	J = I
	K = n
e:
	cu = base.B2i32(t == 129)
	if t == 129 {
		goto ao
	}
	a0 = 16927909
ap:
	a1 = cu
	a2 = J
	a3 = 0
	a4 = o
	a5 = K
	a6 = a0
	a7 = base.B2i32(t == 128)
	a8 = base.B2i32(t != 130)
	goto r
ak:
	cs = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	af = 0
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = af + 16
	aZ = *(*int32)(unsafe.Add(a, uint32(af+(cs+12))))
	ct = base.B2i32(ae != aZ)
	if ae != aZ {
		af = aY
		goto aq
	}
	if aY == 32 {
		J = ct
		K = n
		goto e
	}
	goto al
ao:
	a0 = 16927861
	goto ap
t:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	al = base.B2i32(bf != ai)
	u = bf
	goto u
v:
	if al != 0 {
		ar = L
		goto j
	}
	cy = base.B2i32(z == 0)
	if z == 0 {
		P = cy
		Q = L
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cz = base.B2i32(B == 0)
	if B == 0 {
		P = B
		Q = cz
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	bg = base.B2i32(am <= 0)
	if am <= 0 {
		ar = bg
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	bi = bg
	an = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < bh {
		goto as
	}
	aq = bi
at:
	bm = an + 1
	if am != bm {
		bi = aq
		an = bm
		goto ar
	}
	ar = aq
j:
	O = base.B2i32(u != 151)
	as = ar
	goto w
as:
	cA = *(*int32)(unsafe.Add(a, uint32(an<<4+z)+12))
	ao = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(B+4+ao<<2)))
	N = cB
	C = cA
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ap == bj {
		goto aw
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[16]))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[16]))))
	if cC != cD {
		goto ax
	}
ay:
	bk = 1
	N = N + bk
	C = C + bk
	goto av
az:
	aq = C
	goto at
ax:
	bl = ao + 1
	if bh != bl {
		ao = bl
		goto au
	}
	goto az
aw:
	if ap != 0 {
		goto ay
	}
	P = N
	Q = C
	goto c
x:
	if O != 0 {
		br = O
		p = as
		goto G
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(ai)
	at = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+43)))
	cF = base.B2i32(bn != at)
	if bn != at {
		goto aA
	}
	bo = at
aB:
	D = bo
	E = cF
	goto y
aA:
	bo = 2
	goto aB
z:
	if E != 0 {
		v = D
		goto f
	}
	if bd != 0 {
		v = D
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	goto A
B:
	m.StepsLeft = b - 1
	Fn1718(m, ah, 16809177, A)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto Q
	}
	goto C
D:
	bq = D
	goto E
F:
	*(*uint8)(unsafe.Add(a, uint32(h)+9)) = uint8(v)
	q = v
	r = E
	l = v | g
	goto b
H:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	bt = base.B2i32(bs == 0)
	if bs == 0 {
		q = bt
		r = p
		l = g
		goto b
	}
	if be != 0 {
		q = bt
		r = p
		l = g
		goto b
	}
	cM = base.B2i32(u != 128)
	if u != 128 {
		q = cM
		r = p
		l = g
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ah)+112))
	if bu != 0 {
		q = bu
		r = p
		l = g
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	q = bv
	r = p
	l = g | bv
	goto b
I:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	bx = bw
	by = g | bw
	goto J
K:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if bz != 0 {
		ba = q
		L = r
		g = l
		h = bz
		bb = u
		goto s
	}
	goto L
N:
	bA = 0
	bB = bA
	bC = bA
	goto O
P:
	if ay != 0 {
		goto aC
	}
aD:
	m.G0 = bE + 16
	if az != 0 {
		goto aE
	}
	bF = 0
aF:
	m.StepsLeft = b
	return bF
aC:
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	goto aD
aE:
	bF = bD
	goto aF
}
func Fn2713(m *base.Module, l0 int32, l1 int32, l2 int32) {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	a := m.M
	var aS, dc, dd, de, df, dg, G, dh, di, dj, dk, D, aT, E, aU, dl int32
	var dm, dn, do, dp, dq, dr, F, ds, dt, ar, b, H, du, aV, aW, dv int32
	var dw, as, dx, I, J, dy, at, dz, dA, au, dB, j, dC, dD, dE, aX int32
	var dF, aY, aZ, dG, a0, av, a1, a2, a3, a4, a5, dH, dI, dJ, dK, dL int32
	var aw, dM, a6, a7, dN, k, dO, dP, dQ, a8, dR, a9, ba, dS, bb, ax int32
	var bc, bd, be, bf, bg, dT, dU, dV, dW, dX, ay, dY, bh, bi, dZ, az int32
	var bj, d0, c, d1, d2, K, aA, d3, d4, bk, d5, d6, n, L, N, bl int32
	var d7, d8, d9, bm, bn, ea, bo, bp, eb, bq, ec, ed, ee, ef, eg, br int32
	var bs, eh, bt, ei, O, P, ej, d, ek, el, Q, aB, em, en, bu, eo int32
	var ep, o, R, S, bv, eq, er, es, bw, bx, et, by, bz, eu, bA, ev int32
	var ew, ex, ey, ez, bB, bC, eA, bD, T, bE, bF, bG, eB, eC, aC, bH int32
	var eD, e, eE, eF, U, aD, eG, eH, bI, eI, eJ, p, V, W, bJ, eK int32
	var eL, eM, bK, bL, eN, bM, bN, eO, bO, eP, eQ, eR, eS, eT, bP, bQ int32
	var eU, bR, bS, aE, bT, eV, f, eW, eX, X, aF, eY, eZ, bU, e0, e1 int32
	var q, Y, Z, bV, e2, e3, e4, bW, bX, e5, bY, bZ, e6, b0, e7, e8 int32
	var e9, fa, fb, b1, b2, fc, fd, b3, aa, ab, fe, g, ff, fg, ac, aG int32
	var fh, fi, b4, fj, fk, r, ad, ae, b5, fl, fm, fn, b6, b7, fo, b8 int32
	var b9, fp, ca, fq, fr, fs, ft, fu, cb, cc, fv, cd, af, ce, cf, cg int32
	var fw, fx, aH, ch, fy, h, fz, fA, ag, aI, fB, fC, ci, fD, fE, s int32
	var ah, ai, cj, fF, fG, fH, ck, cl, fI, cm, cn, fJ, co, fK, fL, fM int32
	var fN, fO, cp, cq, fP, cr, cs, ct, cu, aJ, cv, l, fQ, fR, fS, cw int32
	var fT, cx, cy, fU, cz, aK, cA, cB, cC, cD, cE, fV, fW, fX, fY, fZ int32
	var aL, f0, cF, cG, f1, cH, f2, aj, aM, f3, cI, f4, f5, f6, f7, f8 int32
	var ak, f9, ga, gb, gc, aN, aO, al, cJ, gd, ge, gf, gg, gh, gi, gj int32
	var cK, gk, gl, aP, aQ, gm, cL, gn, gp, gq, gr, gs, gt, gu, gv, am int32
	var gw, gx, gy, gz, gA, aR, gB, cM, gC, gD, an, ao, ap, gE, gF, gG int32
	var gH, gI, gJ, aq, gK, gL, gM int32
	var cN, u, cO, gN, gO, cP, v, cQ, gP, gQ, t, gR, w, cR, cS, x int64
	var cT, cU, cV, y, cW, cX, cY, cZ, z, c0, c1, A, c2, c3, c4, B int64
	var c5, c6, c7, c8, c9, da, C, db, gS, gT, gU int64
	var gV, gW, gX, gY, gZ, g0, g1 float64
	aS = 0
	dc = m.G1
	if dc == 2 {
		goto s
	}
	D = l0
	aT = l1
	E = l2
	aU = aS
t:
	dl = m.G1
	if dl == 2 {
		goto u
	}
	F = aS
v:
	ds = m.G1
	if ds == 0 {
		goto w
	}
	b = aT
	H = aU
x:
	du = m.G1
	aV = 0
	if base.B2i32(du == aV)|base.B2i32(F == aV) != 0 {
		goto y
	}
	as = H
z:
	dx = m.G1
	if dx == 0 {
		goto A
	}
	I = E
	J = as
B:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(F == 1) != 0 {
		goto C
	}
	au = I
D:
	dB = m.G1
	if dB == 0 {
		goto E
	}
	aj = au
	aM = J
F:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(F == 2) != 0 {
		goto G
	}
H:
	gA = m.G1
	if gA != 0 {
		goto I
	}
	aR = b + 40
J:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(F == 3) != 0 {
		goto K
	}
h:
	gD = m.G1
	if gD == 0 {
		goto L
	}
M:
	m.StepsLeft = i
	return
s:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 16
	dg = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(G)))
	di = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(G)+4))
	D = dh
	aT = dk
	E = di
	aU = dj
	goto t
a:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = ap
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = D
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ao
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 16
	m.StepsLeft = i
	return
u:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	F = dr
	goto v
w:
	dt = m.G0
	ar = dt - 160
	m.G0 = ar
	b = ar
	H = ar + 112
	goto x
y:
	aW = 1
	m.StepsLeft = i - 1
	dv = Fn2705(m, D, aW, E, H)
	a = m.M
	i = m.StepsLeft
	dw = m.G1
	if dw == aW {
		an = E
		ao = H
		ap = 0
		goto a
	}
	as = dv
	goto z
A:
	if as != 0 {
		goto h
	}
	I = E + 4
	J = b - -64
	goto B
C:
	at = 1
	m.StepsLeft = i - 1
	dz = Fn2705(m, D, at, I, J)
	a = m.M
	i = m.StepsLeft
	dA = m.G1
	if dA == at {
		an = I
		ao = J
		ap = at
		goto a
	}
	au = dz
	goto D
E:
	if au != 0 {
		goto h
	}
	j = b + 112
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+41)))
	if dC != 0 {
		goto o
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+40)))
	if dD == 0 {
		goto N
	}
	cN = *(*int64)(unsafe.Add(a, uint32(j)))
	if 464269060800000 <= uint64(cN) {
		goto O
	}
	cO = base.I64_div_u_s(cN+43200000, int64(86400000))
	aX = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(cO), float64(32044.75)), float64(36524.25)))
	dF = base.I32_div_s(aX+48, int32(-4))
	aY = base.I32_wrap_i64(cO) + aX + dF + 1498
	aZ = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(aY), float64(-122.1)), float64(365.25)))
	dG = base.I32_div_u_s(aZ&32767*36525, int32(100))
	a0 = aY - dG
	av = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(a0), float64(30.6001)))
	if av < 14 {
		goto P
	}
	a1 = -13
Q:
	a2 = a1 + av
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = a0 - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(av), float64(30.6001)))
	if 2 < a2 {
		goto R
	}
	a3 = -4715
S:
	a4 = a3 + aZ
	a5 = 8
T:
	dH = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+41)) = uint8(dH)
	*(*int32)(unsafe.Add(a, uint32(j+a5))) = a4
o:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+42)))
	if dI == 0 {
		goto U
	}
V:
	k = b - -64
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+41)))
	if dO != 0 {
		goto p
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(k)+40)))
	if dP == 0 {
		goto W
	}
	cP = *(*int64)(unsafe.Add(a, uint32(k)))
	if 464269060800000 <= uint64(cP) {
		goto X
	}
	cQ = base.I64_div_u_s(cP+43200000, int64(86400000))
	a8 = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(cQ), float64(32044.75)), float64(36524.25)))
	dR = base.I32_div_s(a8+48, int32(-4))
	a9 = base.I32_wrap_i64(cQ) + a8 + dR + 1498
	ba = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(a9), float64(-122.1)), float64(365.25)))
	dS = base.I32_div_u_s(ba&32767*36525, int32(100))
	bb = a9 - dS
	ax = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(bb), float64(30.6001)))
	if ax < 14 {
		goto Y
	}
	bc = -13
Z:
	bd = bc + ax
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bb - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(ax), float64(30.6001)))
	if 2 < bd {
		goto aa
	}
	be = -4715
ab:
	bf = be + ba
	bg = 8
ac:
	dT = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+41)) = uint8(dT)
	*(*int32)(unsafe.Add(a, uint32(k+bg))) = bf
p:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+42)))
	if dU == 0 {
		goto ad
	}
ae:
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	gR = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if gR <= t {
		goto af
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aE != bT {
		goto ag
	}
ah:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aa = fd - b3
	if aa < 0 {
		goto ai
	}
	ab = aa
aj:
	if ab != 0 {
		goto ak
	}
al:
	cd = bT - aE + aa>>31
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if c4 < t {
		goto am
	}
	cr = ab
	cs = cd
	c8 = c4
an:
	ct = cr
	cu = cs
	c9 = c8 - t
	aJ = 45
ao:
	cv = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+153)) = uint16(cv)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c9 + 148699540800000
	l = b + 112
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+41)))
	if fQ != 0 {
		goto q
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(l)+40)))
	if fR == 0 {
		goto ap
	}
	da = *(*int64)(unsafe.Add(a, uint32(l)))
	if 464269060800000 <= uint64(da) {
		goto aq
	}
	db = base.I64_div_u_s(da+43200000, int64(86400000))
	cw = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(db), float64(32044.75)), float64(36524.25)))
	fT = base.I32_div_s(cw+48, int32(-4))
	cx = base.I32_wrap_i64(db) + cw + fT + 1498
	cy = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(cx), float64(-122.1)), float64(365.25)))
	fU = base.I32_div_u_s(cy&32767*36525, int32(100))
	cz = cx - fU
	aK = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(cz), float64(30.6001)))
	if aK < 14 {
		goto ar
	}
	cA = -13
as:
	cB = cA + aK
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cB
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cz - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(aK), float64(30.6001)))
	if 2 < cB {
		goto at
	}
	cC = -4715
au:
	cD = cC + cy
	cE = 8
av:
	fV = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+41)) = uint8(fV)
	*(*int32)(unsafe.Add(a, uint32(l+cE))) = cD
q:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+42)))
	if fW == 0 {
		goto aw
	}
ax:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b+16))) = gU
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(b+24))) = g1
	cH = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(cH)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 429496729600
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f2 - 1
	aj = b + 40
	aM = aJ
	goto F
N:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4294969296
	a4 = 1
	a5 = 16
	goto T
O:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(j))) = u
	dE = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+44)) = uint8(dE)
	goto o
P:
	a1 = -1
	goto Q
R:
	a3 = -4716
	goto S
U:
	m.StepsLeft = i - 1
	Fn2706(m, j)
	a = m.M
	i = m.StepsLeft
	dJ = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+42)) = uint8(dJ)
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	dL = dK & 254
	*(*uint8)(unsafe.Add(a, uint32(j)+44)) = uint8(dL)
	gN = *(*int64)(unsafe.Add(a, uint32(j)))
	gO = base.I64_rem_s(gN+43200000, int64(86400000))
	aw = base.I32_wrap_i64(gO)
	dM = base.I32_div_s(aw, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = dM
	a6 = 60000
	a7 = base.I32_div_s(aw, a6)
	dN = base.I32_rem_s(base.I32_extend16_s(a7), int32(60))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = dN
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_div(base.F64_convert_i32_s(aw-a7*a6), float64(1000))
	goto V
W:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4294969296
	bf = 1
	bg = 16
	goto ac
X:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(k))) = v
	dQ = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+44)) = uint8(dQ)
	goto p
Y:
	bc = -1
	goto Z
aa:
	be = -4716
	goto ab
ad:
	m.StepsLeft = i - 1
	Fn2706(m, k)
	a = m.M
	i = m.StepsLeft
	dV = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+42)) = uint8(dV)
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+44)))
	dX = dW & 254
	*(*uint8)(unsafe.Add(a, uint32(k)+44)) = uint8(dX)
	gP = *(*int64)(unsafe.Add(a, uint32(k)))
	gQ = base.I64_rem_s(gP+43200000, int64(86400000))
	ay = base.I32_wrap_i64(gQ)
	dY = base.I32_div_s(ay, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = dY
	bh = 60000
	bi = base.I32_div_s(ay, bh)
	dZ = base.I32_rem_s(base.I32_extend16_s(bi), int32(60))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = dZ
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = base.F64_div(base.F64_convert_i32_s(ay-bi*bh), float64(1000))
	goto ae
af:
	az = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if az != bj {
		goto ay
	}
az:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = bt - ei
	if O < 0 {
		goto aA
	}
	P = O
aB:
	if P != 0 {
		goto aC
	}
aD:
	bD = az - bj + O>>31
	cV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if t < cV {
		goto aE
	}
	bR = P
	bS = bD
	cZ = cV
aF:
	ct = bR
	cu = bS
	c9 = t - cZ
	aJ = 43
	goto ao
ay:
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(d0)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	c = b - -64
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if d1 != 0 {
		goto b
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if d2 == 0 {
		goto aG
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bk-10000) < 4294952583 {
		goto aH
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = d5
	L = bk
	N = d6
i:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if bl&1 == 0 {
		goto aI
	}
aH:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	d7 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(d7)
aJ:
	goto az
b:
	goto aJ
aI:
	d8 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(d8)
	d9 = base.B2i32(n < 3)
	if n < 3 {
		goto aK
	}
	bm = n
aL:
	bn = 306001
	ea = base.I32_div_s(bm*bn+bn, int32(10000))
	bo = L - d9
	bp = 100
	eb = base.I32_div_u_s(bo*36525+172251900, bp)
	bq = (bo + 4800) & 65535
	ec = base.I32_div_u_s(bq, bp)
	ed = base.I32_div_u_s(bq, int32(400))
	cR = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(N+ea+eb-ec+ed+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cR
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if ee == 0 {
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gV = *(*float64)(unsafe.Add(a, uint32(c)+32))
	cS = base.I64_extend_i32_s(ef*60000+eg*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(gV, float64(1000)), float64(0.5))) + cR)
	*(*int64)(unsafe.Add(a, uint32(c))) = cS
	br = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if br == 0 {
		goto b
	}
	bs = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+41)) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bs
	eh = bl&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(eh)
	*(*int64)(unsafe.Add(a, uint32(c))) = cS - base.I64_extend_i32_s(br*60000)
	goto b
aG:
	K = 1
	aA = 2000
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if d3 == 0 {
		n = K
		L = aA
		N = K
		goto i
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d4 != 24 {
		n = K
		L = aA
		N = 1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	n = K
	L = aA
	N = 2
	goto i
aK:
	bm = n + 12
	goto aL
aA:
	P = O + 12
	goto aB
aC:
	ej = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(ej)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	d = b - -64
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if ek != 0 {
		goto c
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	if el == 0 {
		goto aM
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bu-10000) < 4294952583 {
		goto aN
	}
	eo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = eo
	R = bu
	S = ep
j:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if bv&1 == 0 {
		goto aO
	}
aN:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	eq = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(eq)
aP:
	goto aD
c:
	goto aP
aO:
	er = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(er)
	es = base.B2i32(o < 3)
	if o < 3 {
		goto aQ
	}
	bw = o
aR:
	bx = 306001
	et = base.I32_div_s(bw*bx+bx, int32(10000))
	by = R - es
	bz = 100
	eu = base.I32_div_u_s(by*36525+172251900, bz)
	bA = (by + 4800) & 65535
	ev = base.I32_div_u_s(bA, bz)
	ew = base.I32_div_u_s(bA, int32(400))
	cT = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(S+et+eu-ev+ew+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cT
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(d)+42)))
	if ex == 0 {
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ez = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gW = *(*float64)(unsafe.Add(a, uint32(d)+32))
	cU = base.I64_extend_i32_s(ey*60000+ez*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(gW, float64(1000)), float64(0.5))) + cT)
	*(*int64)(unsafe.Add(a, uint32(d))) = cU
	bB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bB == 0 {
		goto c
	}
	bC = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+41)) = uint16(bC)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bC
	eA = bv&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(eA)
	*(*int64)(unsafe.Add(a, uint32(d))) = cU - base.I64_extend_i32_s(bB*60000)
	goto c
aM:
	Q = 1
	aB = 2000
	em = int32(*(*uint8)(unsafe.Add(a, uint32(d)+42)))
	if em == 0 {
		o = Q
		R = aB
		S = Q
		goto j
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if en != 24 {
		o = Q
		R = aB
		S = 1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	o = Q
	R = aB
	S = 2
	goto j
aQ:
	bw = o + 12
	goto aR
aE:
	T = P
	bE = bD
aS:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bF - bG
	if bF <= bG {
		goto aT
	}
aU:
	eC = base.B2i32(T <= 0)
	if T <= 0 {
		goto aV
	}
	aC = T - 1
aW:
	bH = bE - eC
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(eD)
	e = b - -64
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if eE != 0 {
		goto d
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	if eF == 0 {
		goto aX
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(bI-10000) < 4294952583 {
		goto aY
	}
	eI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = eI
	V = bI
	W = eJ
k:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if bJ&1 == 0 {
		goto aZ
	}
aY:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(e))) = y
	eK = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(eK)
a0:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if t < cY {
		T = aC
		bE = bH
		goto aS
	}
	bR = aC
	bS = bH
	cZ = cY
	goto aF
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 12
	eB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eB - 1
	goto aU
aV:
	aC = 11
	goto aW
d:
	goto a0
aZ:
	eL = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(eL)
	eM = base.B2i32(p < 3)
	if p < 3 {
		goto a1
	}
	bK = p
a2:
	bL = 306001
	eN = base.I32_div_s(bK*bL+bL, int32(10000))
	bM = V - eM
	bN = 100
	eO = base.I32_div_u_s(bM*36525+172251900, bN)
	bO = (bM + 4800) & 65535
	eP = base.I32_div_u_s(bO, bN)
	eQ = base.I32_div_u_s(bO, int32(400))
	cW = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(W+eN+eO-eP+eQ+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cW
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+42)))
	if eR == 0 {
		goto d
	}
	eS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	eT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	gX = *(*float64)(unsafe.Add(a, uint32(e)+32))
	cX = base.I64_extend_i32_s(eS*60000+eT*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(gX, float64(1000)), float64(0.5))) + cW)
	*(*int64)(unsafe.Add(a, uint32(e))) = cX
	bP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bP == 0 {
		goto d
	}
	bQ = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+41)) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bQ
	eU = bJ&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(eU)
	*(*int64)(unsafe.Add(a, uint32(e))) = cX - base.I64_extend_i32_s(bP*60000)
	goto d
aX:
	U = 1
	aD = 2000
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+42)))
	if eG == 0 {
		p = U
		V = aD
		W = U
		goto k
	}
	eH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if eH != 24 {
		p = U
		V = aD
		W = 1
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	p = U
	V = aD
	W = 2
	goto k
a1:
	bK = p + 12
	goto a2
ag:
	eV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(eV)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	f = b - -64
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if eW != 0 {
		goto e
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	if eX == 0 {
		goto a3
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(bU-10000) < 4294952583 {
		goto a4
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q = e0
	Y = bU
	Z = e1
l:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if bV&1 == 0 {
		goto a5
	}
a4:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(f))) = z
	e2 = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(e2)
a6:
	goto ah
e:
	goto a6
a5:
	e3 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(e3)
	e4 = base.B2i32(q < 3)
	if q < 3 {
		goto a7
	}
	bW = q
a8:
	bX = 306001
	e5 = base.I32_div_s(bW*bX+bX, int32(10000))
	bY = Y - e4
	bZ = 100
	e6 = base.I32_div_u_s(bY*36525+172251900, bZ)
	b0 = (bY + 4800) & 65535
	e7 = base.I32_div_u_s(b0, bZ)
	e8 = base.I32_div_u_s(b0, int32(400))
	c0 = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(Z+e5+e6-e7+e8+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(f))) = c0
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+42)))
	if e9 == 0 {
		goto e
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fb = *(*int32)(unsafe.Add(a, uint32(f)+20))
	gY = *(*float64)(unsafe.Add(a, uint32(f)+32))
	c1 = base.I64_extend_i32_s(fa*60000+fb*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(gY, float64(1000)), float64(0.5))) + c0)
	*(*int64)(unsafe.Add(a, uint32(f))) = c1
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if b1 == 0 {
		goto e
	}
	b2 = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+41)) = uint16(b2)
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = b2
	fc = bV&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(fc)
	*(*int64)(unsafe.Add(a, uint32(f))) = c1 - base.I64_extend_i32_s(b1*60000)
	goto e
a3:
	X = 1
	aF = 2000
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+42)))
	if eY == 0 {
		q = X
		Y = aF
		Z = X
		goto l
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if eZ != 24 {
		q = X
		Y = aF
		Z = 1
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	q = X
	Y = aF
	Z = 2
	goto l
a7:
	bW = q + 12
	goto a8
ai:
	ab = aa + 12
	goto aj
ak:
	fe = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(fe)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b3
	g = b - -64
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	if ff != 0 {
		goto f
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+41)))
	if fg == 0 {
		goto a9
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(b4-10000) < 4294952583 {
		goto ba
	}
	fj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = fj
	ad = b4
	ae = fk
m:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if b5&1 == 0 {
		goto bb
	}
ba:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(g))) = A
	fl = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(fl)
bc:
	goto al
f:
	goto bc
bb:
	fm = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(fm)
	fn = base.B2i32(r < 3)
	if r < 3 {
		goto bd
	}
	b6 = r
be:
	b7 = 306001
	fo = base.I32_div_s(b6*b7+b7, int32(10000))
	b8 = ad - fn
	b9 = 100
	fp = base.I32_div_u_s(b8*36525+172251900, b9)
	ca = (b8 + 4800) & 65535
	fq = base.I32_div_u_s(ca, b9)
	fr = base.I32_div_u_s(ca, int32(400))
	c2 = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(ae+fo+fp-fq+fr+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(g))) = c2
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+42)))
	if fs == 0 {
		goto f
	}
	ft = *(*int32)(unsafe.Add(a, uint32(g)+24))
	fu = *(*int32)(unsafe.Add(a, uint32(g)+20))
	gZ = *(*float64)(unsafe.Add(a, uint32(g)+32))
	c3 = base.I64_extend_i32_s(ft*60000+fu*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(gZ, float64(1000)), float64(0.5))) + c2)
	*(*int64)(unsafe.Add(a, uint32(g))) = c3
	cb = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if cb == 0 {
		goto f
	}
	cc = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+41)) = uint16(cc)
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = cc
	fv = b5&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(fv)
	*(*int64)(unsafe.Add(a, uint32(g))) = c3 - base.I64_extend_i32_s(cb*60000)
	goto f
a9:
	ac = 1
	aG = 2000
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+42)))
	if fh == 0 {
		r = ac
		ad = aG
		ae = ac
		goto m
	}
	fi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if fi != 24 {
		r = ac
		ad = aG
		ae = 1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	r = ac
	ad = aG
	ae = 2
	goto m
bd:
	b6 = r + 12
	goto be
am:
	af = ab
	ce = cd
bf:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cf + 1
	if 12 <= cf {
		goto bg
	}
bh:
	fx = base.B2i32(af <= 0)
	if af <= 0 {
		goto bi
	}
	aH = af - 1
bj:
	ch = ce - fx
	fy = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(fy)
	h = b - -64
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	if fz != 0 {
		goto g
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+41)))
	if fA == 0 {
		goto bk
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(ci-10000) < 4294952583 {
		goto bl
	}
	fD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = fD
	ah = ci
	ai = fE
n:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+44)))
	if cj&1 == 0 {
		goto bm
	}
bl:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(h))) = B
	fF = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+44)) = uint8(fF)
bn:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if c7 < t {
		af = aH
		ce = ch
		goto bf
	}
	cr = aH
	cs = ch
	c8 = c7
	goto an
bg:
	cg = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cg
	fw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fw + cg
	goto bh
bi:
	aH = 11
	goto bj
g:
	goto bn
bm:
	fG = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+40)) = uint8(fG)
	fH = base.B2i32(s < 3)
	if s < 3 {
		goto bo
	}
	ck = s
bp:
	cl = 306001
	fI = base.I32_div_s(ck*cl+cl, int32(10000))
	cm = ah - fH
	cn = 100
	fJ = base.I32_div_u_s(cm*36525+172251900, cn)
	co = (cm + 4800) & 65535
	fK = base.I32_div_u_s(co, cn)
	fL = base.I32_div_u_s(co, int32(400))
	c5 = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(ai+fI+fJ-fK+fL+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(h))) = c5
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+42)))
	if fM == 0 {
		goto g
	}
	fN = *(*int32)(unsafe.Add(a, uint32(h)+24))
	fO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	g0 = *(*float64)(unsafe.Add(a, uint32(h)+32))
	c6 = base.I64_extend_i32_s(fN*60000+fO*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(g0, float64(1000)), float64(0.5))) + c5)
	*(*int64)(unsafe.Add(a, uint32(h))) = c6
	cp = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if cp == 0 {
		goto g
	}
	cq = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+41)) = uint16(cq)
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = cq
	fP = cj&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(h)+44)) = uint8(fP)
	*(*int64)(unsafe.Add(a, uint32(h))) = c6 - base.I64_extend_i32_s(cp*60000)
	goto g
bk:
	ag = 1
	aI = 2000
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+42)))
	if fB == 0 {
		s = ag
		ah = aI
		ai = ag
		goto n
	}
	fC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if fC != 24 {
		s = ag
		ah = aI
		ai = 1
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 0
	s = ag
	ah = aI
	ai = 2
	goto n
bo:
	ck = s + 12
	goto bp
ap:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4294969296
	cD = 1
	cE = 16
	goto av
aq:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l))) = C
	fS = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+44)) = uint8(fS)
	goto q
ar:
	cA = -1
	goto as
at:
	cC = -4716
	goto au
aw:
	m.StepsLeft = i - 1
	Fn2706(m, l)
	a = m.M
	i = m.StepsLeft
	fX = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+42)) = uint8(fX)
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(l)+44)))
	fZ = fY & 254
	*(*uint8)(unsafe.Add(a, uint32(l)+44)) = uint8(fZ)
	gS = *(*int64)(unsafe.Add(a, uint32(l)))
	gT = base.I64_rem_s(gS+43200000, int64(86400000))
	aL = base.I32_wrap_i64(gT)
	f0 = base.I32_div_s(aL, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = f0
	cF = 60000
	cG = base.I32_div_s(aL, cF)
	f1 = base.I32_rem_s(base.I32_extend16_s(cG), int32(60))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = f1
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = base.F64_div(base.F64_convert_i32_s(aL-cG*cF), float64(1000))
	goto ax
G:
	cI = 0
	f4 = m.G1
	if f4 == 2 {
		goto bq
	}
	aN = aj
	aO = 16863365
	al = b
	cJ = cI
br:
	gd = m.G1
	if gd == 2 {
		goto bs
	}
	cK = cI
bt:
	gk = m.G1
	if gk == 0 {
		goto bu
	}
	aQ = cJ
bv:
	gm = m.G1
	cL = 0
	if base.B2i32(gm == cL)|base.B2i32(cK == cL) != 0 {
		goto bw
	}
bx:
	gp = m.G1
	if gp == 0 {
		goto by
	}
r:
	gz = m.G1
	if gz == 1 {
		an = aj
		ao = aM
		ap = 2
		goto a
	}
	goto H
bq:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 16
	f8 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	ga = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	aN = f9
	aO = ga
	al = gb
	cJ = gc
	goto br
bz:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = 0
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aN
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aQ
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 16
	goto r
bs:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	cK = gj
	goto bt
bu:
	gl = m.G0
	aP = gl - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = al
	aQ = aP
	goto bv
bw:
	m.StepsLeft = i - 1
	Fn1666(m, aN, aO, al)
	a = m.M
	i = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		goto bz
	}
	goto bx
by:
	m.G0 = aQ + 16
	goto r
I:
	aR = aj
	goto J
K:
	cM = 1
	m.StepsLeft = i - 1
	Fn1803(m, D, aR, cM)
	a = m.M
	i = m.StepsLeft
	gC = m.G1
	if gC == cM {
		an = aR
		ao = aM
		ap = 3
		goto a
	}
	goto h
L:
	m.G0 = b + 160
	goto M
}
func Fn2843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aM, aN, aO, aP, aQ, r, aR, aS, aT, aU, aV, aW, aX, w, B int32
	var d, o, al, aa, am, aY, aZ, a0, a1, a2, a3, a4, e, a5, a6, J int32
	var K, s, a7, an, a8, a9, t, ba, bb, c, bc, L, bd, be, ao, bf int32
	var bg, C, ap, bh, aq, bi, bj, ab, bk, ac, bl, bm, bn, bo, ar, ad int32
	var bp, bq, br, as, bs, at, N, O, bt, bu, p, D, bv, au, bw, bx int32
	var by, E, bz, bA, bB, x, bC, ae, bD, bE, bF, bG, af, bH, bI, bJ int32
	var bK, bL, av, bM, bN, f, P, bO, bP, bQ, bR, bS, bT, bU, aw, bV int32
	var bW, Q, ax, bX, bY, ay, R, bZ, az, b0, ag, ah, ai, b1, aA, b2 int32
	var b3, aB, b4, b5, b6, b7, b8, b9, ca, cb, aC, cc, cd, ce, aj, cf int32
	var aD, S, T, v, cg, ch, ci, aE, cj, aF, aG, ck, cl, ak, aH, aI int32
	var cm, cn, co, U, F, G, V, W, cp, aJ, cq, cr, y, cs, ct, X int32
	var H, cu, cv, cw, cx, cy, cz, Y, cA, cB, aK, z, cC, g, h, i int32
	var j, k, l, cD, cE, cF, cG, cH, cI, u, cJ, cK, cL int32
	var cM, A, Z, q, cN, aL, n int64
	_ = cv
	I = 0
	aM = m.G1
	if aM == 2 {
		goto f
	}
	w = l0
	B = l1
	d = l2
	o = l3
	al = I
	aa = I
	am = I
	A = 0
g:
	aY = m.G1
	if aY == 2 {
		goto h
	}
	e = I
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	K = al
	s = am
k:
	a7 = m.G1
	an = 0
	if base.B2i32(a7 == an)|base.B2i32(e == an) != 0 {
		goto l
	}
	t = aa
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	c = K
o:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 1) != 0 {
		goto p
	}
	ao = B
q:
	bf = m.G1
	bg = m.G1
	if bg != 0 {
		goto r
	}
	C = base.B2i32(d == 0)
s:
	if C != 0 {
		goto t
	}
	ap = 1
u:
	if ap != 0 {
		goto v
	}
	ac = C
w:
	bl = m.G1
	if bl != 0 {
		goto x
	}
	Z = base.I64_extend_i32_u(o)
y:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	ar = ac
A:
	ad = ar
	q = Z
B:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(e == 4) != 0 {
		goto C
	}
	as = ad
D:
	bs = m.G1
	if bs == 0 {
		goto E
	}
	N = as
	O = t
F:
	bt = m.G1
	if bt == 0 {
		goto G
	}
	p = N
	D = o
H:
	bv = m.G1
	if D != 0 {
		goto I
	}
	au = 1
J:
	if au != 0 {
		goto K
	}
L:
	by = m.G1
	if by != 0 {
		goto M
	}
	E = 0
N:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 6) != 0 {
		goto O
	}
	x = D
P:
	bC = m.G1
	if bC == 0 {
		goto Q
	}
R:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 7) != 0 {
		goto S
	}
	aD = E
T:
	S = p
	T = x
	v = aD
d:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 8) != 0 {
		goto U
	}
	aE = S
V:
	cj = m.G1
	if cj == 0 {
		goto W
	}
	U = aE
	F = d
	G = T
	V = c
	W = v
X:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 9) != 0 {
		goto Y
	}
	y = W
Z:
	cs = m.G1
	if cs == 0 {
		goto aa
	}
	X = U
	H = V
ab:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 10) != 0 {
		goto ac
	}
ad:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 11) != 0 {
		goto ae
	}
	Y = y
af:
	cA = m.G1
	if cA == 0 {
		goto ag
	}
	aK = Y
ah:
	z = aK
b:
	cC = m.G1
	if cC == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 36
	aQ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	aS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cM = *(*int64)(unsafe.Add(a, uint32(r)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	w = aR
	B = aX
	d = aS
	o = aT
	al = aU
	aa = aV
	am = aW
	A = cM
	goto g
a:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = l
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = n
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 36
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
	e = a4
	goto i
j:
	a6 = m.G0
	J = a6 - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 0
	K = J + 4
	s = J
	goto k
l:
	m.StepsLeft = b - 1
	a8 = Fn2807(m, w, 10, K)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		g = B
		h = d
		i = o
		j = K
		k = aa
		n = A
		l = 0
		goto a
	}
	t = a8
	goto m
n:
	if t != 0 {
		z = t
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = bb
	goto o
p:
	L = 1
	m.StepsLeft = b - 1
	bd = Fn1819(m, c, L, B, -1, 0, L)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == L {
		g = B
		h = d
		i = o
		j = c
		k = t
		n = A
		l = L
		goto a
	}
	ao = bd
	goto q
r:
	C = ao
	goto s
t:
	ap = bf
	goto u
v:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 2) != 0 {
		goto aj
	}
	ab = C
ak:
	bk = m.G1
	if bk == 0 {
		ad = ab
		q = A
		goto B
	}
	ac = ab
	goto w
aj:
	aq = 2
	m.StepsLeft = b - 1
	bi = Fn1821(m, c, aq, d)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		g = C
		h = d
		i = o
		j = c
		k = t
		n = A
		l = aq
		goto a
	}
	ab = bi
	goto ak
x:
	Z = A
	goto y
z:
	m.StepsLeft = b - 1
	bn = Fn1820(m, c, 2, Z)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		g = ac
		h = d
		i = o
		j = c
		k = t
		n = Z
		l = 3
		goto a
	}
	ar = bn
	goto A
C:
	m.StepsLeft = b - 1
	bq = Fn1707(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		g = ad
		h = d
		i = o
		j = c
		k = t
		n = q
		l = 4
		goto a
	}
	as = bq
	goto D
E:
	at = 0
	N = base.B2i32(c == at)
	O = at
	goto F
G:
	if N != 0 {
		S = N
		T = o
		v = O
		goto d
	}
	cN = *(*int64)(unsafe.Add(a, uint32(c)+136))
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	p = bu
	D = base.B2i32(cN <= 0)
	goto H
I:
	au = bv
	goto J
K:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 5) != 0 {
		goto al
	}
am:
	goto L
al:
	m.StepsLeft = b - 1
	Fn1715(m, p, c)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		g = p
		h = d
		i = D
		j = c
		k = O
		n = q
		l = 5
		goto a
	}
	goto am
M:
	E = O
	goto N
O:
	m.StepsLeft = b - 1
	bA = Fn1716(m, c)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		g = p
		h = d
		i = D
		j = c
		k = E
		n = q
		l = 6
		goto a
	}
	x = bA
	goto P
Q:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ae
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(bD)
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aL
	bE = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(bE)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ae
	if x == ae {
		goto an
	}
ao:
	goto R
an:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+83)))
	if bF == 0 {
		S = p
		T = x
		v = E
		goto d
	}
	goto ao
S:
	af = 0
	bH = m.G1
	if bH == 2 {
		goto ap
	}
	f = p
	P = x
aq:
	bO = m.G1
	if bO == 2 {
		goto ar
	}
	aw = af
as:
	bV = m.G1
	if bV == 0 {
		goto at
	}
	Q = af
	ax = af
au:
	bX = m.G1
	if bX == 0 {
		goto av
	}
	ai = P
aw:
	b1 = m.G1
	aA = 0
	if base.B2i32(b1 == aA)|base.B2i32(aw == aA) != 0 {
		goto ax
	}
ay:
	b3 = m.G1
	if b3 == 0 {
		goto az
	}
	aB = ai
aA:
	b4 = m.G1
	if b4 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cf = m.G1
	if cf == 1 {
		g = p
		h = d
		i = x
		j = c
		k = E
		n = q
		l = 7
		goto a
	}
	aD = aj
	goto T
ap:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 8
	bL = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(av)))
	bN = *(*int32)(unsafe.Add(a, uint32(av)+4))
	f = bM
	P = bN
	goto aq
aC:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = f
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ai
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 8
	aj = 0
	goto c
ar:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aw = bU
	goto as
at:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	Q = bW
	ax = base.B2i32(P == 3082)
	goto au
av:
	if ax|Q&255 == 0 {
		aB = P
		goto aA
	}
	bY = base.B2i32(Q&255 == 0)
	if Q&255 == 0 {
		ah = bY
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if ay != 0 {
		ah = ay
		goto e
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = R
	*(*uint8)(unsafe.Add(a, uint32(f)+83)) = uint8(R)
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+328))
	az = bZ - 1
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = az
	if az == R {
		goto aD
	}
	ag = R
aE:
	*(*uint16)(unsafe.Add(a, uint32(f)+332)) = uint16(ag)
	ah = ag
e:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 7
	ai = ah
	goto aw
aD:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+334)))
	ag = b0
	goto aE
ax:
	m.StepsLeft = b - 1
	Fn1725(m, f, 7)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto aC
	}
	goto ay
az:
	aj = 7
	goto c
aB:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+72))
	aj = aB & b5
	goto c
U:
	m.StepsLeft = b - 1
	ch = Fn1818(m, c, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		g = S
		h = d
		i = T
		j = c
		k = v
		n = q
		l = 8
		goto a
	}
	aE = ch
	goto V
W:
	if d == 0 {
		z = v
		goto b
	}
	if v != 0 {
		z = v
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+120))
	ak = cl + 1
	aH = 16711935
	aI = 8
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = base.I32_rotr(ak&aH, aI) | base.I32_rotr(ak, int32(24))&aH
	cm = *(*int32)(unsafe.Add(a, uint32(aG)))
	cn = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	co = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	U = cm
	F = ak
	G = cn
	V = co
	W = s + aI
	goto X
Y:
	aJ = 1
	m.StepsLeft = b - 1
	cq = Fn1832(m, U, G, V, 10, aJ, W)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == aJ {
		g = U
		h = F
		i = G
		j = V
		k = W
		n = q
		l = 9
		goto a
	}
	y = cq
	goto Z
aa:
	if y != 0 {
		z = y
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(s)+8))
	X = s + 12
	H = ct
	goto ab
ac:
	m.StepsLeft = b - 1
	cv = Fn1860(m, H, X, 4, 0, 1272)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		g = X
		h = F
		i = G
		j = H
		k = y
		n = q
		l = 10
		goto a
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	cy = Fn1858(m, H)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		g = X
		h = F
		i = G
		j = H
		k = y
		n = q
		l = 11
		goto a
	}
	Y = cy
	goto af
ag:
	if Y != 0 {
		z = Y
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(cB)+120)) = F
	aK = 0
	goto ah
ai:
	m.G0 = s + 16
	m.StepsLeft = b
	return z
}
func Fn2867(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aO, aP, aQ, aR, aS, q, aT, aU, aV, aW, aX, aY, f, aj, ak int32
	var E, v, al, aZ, a0, a1, a2, a3, a4, a5, g, a6, a7, am, a8, W int32
	var x, a9, ba, F, e, bb, bc, an, X, bd, ao, be, bf, h, bg, bh int32
	var y, bi, bj, bk, G, bl, ap, bm, aq, bn, z, bo, bp, Y, ar, as int32
	var at, H, bq, br, I, bs, bt, J, bu, bv, bw, Z, bx, by, au, bz int32
	var bA, av, aw, ax, ay, aa, bB, bC, K, bD, bE, bF, bG, bH, az, L int32
	var N, w, bI, bJ, bK, bL, ab, bM, O, bN, bO, P, bP, bQ, aA, bR int32
	var Q, bS, R, c, r, bT, aB, bU, bV, bW, A, bX, bY, bZ, S, b0 int32
	var ac, b1, b2, b3, b4, ad, b5, b6, b7, b8, b9, aC, ca, cb, d, T int32
	var cc, cd, ce, cf, cg, ch, ci, aD, cj, ck, U, aE, cl, cm, aF, V int32
	var cn, aG, co, ae, af, ag, cp, aH, cq, cr, aI, cs, ct, cu, cv, cw int32
	var cx, cy, cz, aJ, cA, cB, cC, ah, cD, aK, B, cE, cF, i, j, k int32
	var l, n, cG, cH, cI, cJ, cK, cL, s, cM, cN, cO int32
	var cP, aL, p, C, cQ, aM, t, cR, aN, D, ai, o int64
	_, _ = by, bz
	u = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	f = l0
	aj = u
	ak = u
	E = u
	v = u
	al = u
	aL = 0
g:
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	g = u
i:
	a6 = m.G1
	if a6 == 0 {
		goto j
	}
	W = ak
	x = al
	p = aL
k:
	a9 = m.G1
	if a9 == 0 {
		goto l
	}
	F = aj
	e = W
m:
	bb = m.G1
	if bb == 0 {
		goto n
	}
	X = F
o:
	bd = m.G1
	ao = 0
	if base.B2i32(bd == ao)|base.B2i32(g == ao) != 0 {
		goto p
	}
	h = E
q:
	bg = m.G1
	if bg == 0 {
		goto r
	}
	y = X
s:
	bi = m.G1
	if bi == 0 {
		goto t
	}
	G = y
u:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	z = G
w:
	bo = m.G1
	if bo == 0 {
		goto x
	}
	ar = z
	as = v
y:
	at = ar
	H = as
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	I = at
B:
	bs = m.G1
	if bs == 0 {
		goto C
	}
	J = I
D:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	Z = J
F:
	bx = m.G1
	if bx == 0 {
		goto G
	}
	aw = Z
	ax = H
H:
	ay = aw
	aa = ax
I:
	bB = m.G1
	if bB == 0 {
		goto J
	}
	K = ay
K:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
M:
	bF = m.G1
	if bF == 0 {
		goto N
	}
	az = K
O:
	L = az
	N = h
	w = aa
P:
	bI = m.G1
	if bI != 0 {
		goto Q
	}
	C = 0
R:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	ab = L
T:
	bM = m.G1
	if bM != 0 {
		goto U
	}
	O = base.B2i32(ab != 100)
V:
	bN = m.G1
	if bN == 0 {
		goto W
	}
	P = O
X:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 5) != 0 {
		goto Y
	}
	aM = C
Z:
	aA = P
	t = aM
aa:
	bR = m.G1
	if bR == 0 {
		goto ab
	}
	R = aA
	c = e
	r = N
ac:
	bT = m.G1
	if R != 0 {
		goto ad
	}
	aB = 1
ae:
	if aB != 0 {
		goto af
	}
ag:
	bW = m.G1
	if bW != 0 {
		goto ah
	}
	A = 0
ai:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 7) != 0 {
		goto aj
	}
	S = w
ak:
	b0 = m.G1
	if b0 == 0 {
		goto al
	}
am:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 8) != 0 {
		goto an
	}
	aK = A
ao:
	B = aK
	D = t
b:
	cE = m.G1
	if cE == 0 {
		goto ap
	}
aq:
	ai = D
d:
	cF = m.G1
	if cF == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 32
	aS = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cP = *(*int64)(unsafe.Add(a, uint32(q)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = aT
	aj = aY
	ak = aU
	E = aV
	v = aW
	al = aX
	aL = cP
	goto g
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = n
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = x
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 32
	m.StepsLeft = b
	return 0
h:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	g = a5
	goto i
j:
	a7 = m.G0
	am = a7 - 16
	m.G0 = am
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	W = a8
	x = am
	p = 0
	goto k
l:
	if W != 0 {
		ai = p
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+100))
	F = ba
	e = f + 100
	goto m
n:
	if F != 0 {
		L = F
		N = E
		w = v
		goto P
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = an
	X = an
	goto o
p:
	m.StepsLeft = b - 1
	be = Fn1682(m, 16843377, x)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		i = X
		j = e
		k = E
		l = v
		o = p
		n = 0
		goto a
	}
	h = be
	goto q
r:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+44))
	y = bh
	goto s
t:
	if y == 0 {
		goto as
	}
	if h != 0 {
		at = y
		H = v
		goto z
	}
	B = y
	D = 0
	goto b
at:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	G = bk
	goto u
as:
	if h != 0 {
		goto at
	}
	B = 7
	D = 0
	goto b
v:
	ap = 0
	m.StepsLeft = b - 1
	bm = Fn1706(m, G, h, -1, 165, ap, e, ap)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bn = m.G1
	if bn == aq {
		i = G
		j = e
		k = h
		l = v
		o = p
		n = aq
		goto a
	}
	z = bm
	goto w
x:
	bp = base.B2i32(z == 1)
	if z == 1 {
		goto au
	}
	Y = z
av:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = Y
	ar = Y
	as = bp
	goto y
au:
	Y = 11
	goto av
A:
	br = *(*int32)(unsafe.Add(a, _consts[18]))
	I = base.B2i32(br == 0)
	goto B
C:
	if I != 0 {
		ay = I
		aa = H
		goto I
	}
	bt = *(*int32)(unsafe.Add(a, _consts[19]))
	J = bt
	goto D
E:
	m.StepsLeft = b - 1
	bv = m.T0[J].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		i = J
		j = e
		k = h
		l = H
		o = p
		n = 2
		goto a
	}
	Z = bv
	goto F
G:
	by = 18705640
	au = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = au - Z
	bz = 18705676
	bA = *(*int32)(unsafe.Add(a, _consts[21]))
	av = bA - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = av
	aw = av
	ax = au
	goto H
J:
	bC = *(*int32)(unsafe.Add(a, _consts[22]))
	K = bC
	goto K
L:
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		i = K
		j = e
		k = h
		l = aa
		o = p
		n = 3
		goto a
	}
	goto M
N:
	bG = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if bG != 0 {
		ai = p
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	az = bH
	goto O
Q:
	C = p
	goto R
S:
	m.StepsLeft = b - 1
	bK = Fn1707(m, L)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		i = L
		j = e
		k = N
		l = w
		o = C
		n = 4
		goto a
	}
	ab = bK
	goto T
U:
	O = ab
	goto V
W:
	if O != 0 {
		aA = O
		t = C
		goto aa
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	P = bO
	goto X
Y:
	m.StepsLeft = b - 1
	cQ = Fn1708(m, P, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		i = P
		j = e
		k = N
		l = w
		o = C
		n = 5
		goto a
	}
	aM = cQ
	goto Z
ab:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q != 0 {
		bS = *(*int32)(unsafe.Add(a, uint32(Q)))
		cR = *(*int64)(unsafe.Add(a, uint32(Q)+136))
		R = base.B2i32(cR <= 0)
		c = Q
		r = bS
		goto ac
	}
	B = 0
	D = t
	goto b
ad:
	aB = bT
	goto ae
af:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 6) != 0 {
		goto aw
	}
ax:
	goto ag
aw:
	m.StepsLeft = b - 1
	Fn1715(m, r, c)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		i = R
		j = c
		k = r
		l = w
		o = t
		n = 6
		goto a
	}
	goto ax
ah:
	A = R
	goto ai
aj:
	m.StepsLeft = b - 1
	bY = Fn1716(m, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		i = A
		j = c
		k = r
		l = w
		o = t
		n = 7
		goto a
	}
	S = bY
	goto ak
al:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ac
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(b1)
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aN
	b2 = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(b2)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ac
	if S == ac {
		goto ay
	}
az:
	goto am
ay:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	if b3 == 0 {
		B = A
		D = t
		goto b
	}
	goto az
an:
	ad = 0
	b5 = m.G1
	if b5 == 2 {
		goto aA
	}
	d = r
	T = S
aB:
	cc = m.G1
	if cc == 2 {
		goto aC
	}
	aD = ad
aD:
	cj = m.G1
	if cj == 0 {
		goto aE
	}
	U = ad
	aE = ad
aF:
	cl = m.G1
	if cl == 0 {
		goto aG
	}
	ag = T
aH:
	cp = m.G1
	aH = 0
	if base.B2i32(cp == aH)|base.B2i32(aD == aH) != 0 {
		goto aI
	}
aJ:
	cr = m.G1
	if cr == 0 {
		goto aK
	}
	aI = ag
aL:
	cs = m.G1
	if cs == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cD = m.G1
	if cD == 1 {
		i = A
		j = c
		k = r
		l = S
		o = t
		n = 8
		goto a
	}
	aK = ah
	goto ao
aA:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 8
	b9 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(aC)))
	cb = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	d = ca
	T = cb
	goto aB
aN:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ag
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	ah = 0
	goto c
aC:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aD = ci
	goto aD
aE:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	U = ck
	aE = base.B2i32(T == 3082)
	goto aF
aG:
	if aE|U&255 == 0 {
		aI = T
		goto aL
	}
	cm = base.B2i32(U&255 == 0)
	if U&255 == 0 {
		af = cm
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if aF != 0 {
		af = aF
		goto e
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = V
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(V)
	cn = *(*int32)(unsafe.Add(a, uint32(d)+328))
	aG = cn - 1
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = aG
	if aG == V {
		goto aO
	}
	ae = V
aP:
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(ae)
	af = ae
e:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 7
	ag = af
	goto aH
aO:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(d)+334)))
	ae = co
	goto aP
aI:
	m.StepsLeft = b - 1
	Fn1725(m, d, 7)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto aN
	}
	goto aJ
aK:
	ah = 7
	goto c
aM:
	ct = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ah = aI & ct
	goto c
ap:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = B
	goto aq
ar:
	m.G0 = x + 16
	m.StepsLeft = b
	return ai
}
func Fn2943(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bU, bV, bW, bX, bY, f, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, c, e, a9, ba, aI, aJ, aK, aL, bb, J, b9, ca, cb, cc, cd int32
	var ce, cf, k, cg, ch, ci, cj, ck, bc, bd, aM, af, ag, cl, be, ah int32
	var bf, bg, bh, K, bi, cm, cn, aN, aO, ai, co, L, T, U, V, cp int32
	var cq, aj, cr, bj, cs, ct, cu, bk, ak, cv, bl, bm, bn, bo, bp, aP int32
	var al, aQ, aR, aS, N, cw, cx, aT, cy, cz, bq, cA, br, q, i, D int32
	var l, cB, aU, cC, cD, am, cE, bs, W, E, F, cF, bt, cG, cH, n int32
	var cI, an, cJ, X, cK, cL, cM, cN, ao, cO, aV, cP, cQ, cR, cS, cT int32
	var bu, cU, cV, g, ap, cW, cX, cY, cZ, c0, c1, c2, bv, c3, c4, aq int32
	var bw, c5, c6, bx, ar, c7, by, c8, aW, aX, aY, c9, bz, da, db, bA int32
	var dc, dd, de, df, dg, dh, di, dj, bB, dk, dl, dm, aZ, dn, bC, as int32
	var G, O, P, Q, do, dp, at, dq, dr, ds, bD, dt, du, au, dv, av int32
	var dw, dx, dy, dz, dA, Y, dB, dC, dD, dE, dF, aw, d, bE, a0, Z int32
	var dG, dH, dI, dJ, dK, dL, dM, aa, dN, bF, a1, dO, bG, dP, dQ, bH int32
	var dR, dS, ax, H, dT, bI, dU, bJ, dV, dW, ab, dX, dY, dZ, ay, d0 int32
	var a2, d1, d2, d3, d4, d5, d6, bK, a3, d7, az, aA, aB, aC, d8, d9 int32
	var ea, eb, ec, ed, ac, ee, ef, eg, eh, ei, ej, a4, ek, bL, el, em int32
	var en, r, s, t, u, v, w, x, y, z, eo, ep, eq, er, es, et int32
	var h, eu, ev, ew int32
	var a5, ex, ey, ez, a6, a7, a8, bM, bN, ad, R, aD, eA, eB, aE, bO int64
	var bP, aF, aG, bQ, bR, bS, S, o, p, I, aH, eC, ae, eD, bT, A int64
	var B, C int64
	_ = el
	j = 0
	a5 = 0
	bU = m.G1
	if bU == 2 {
		goto k
	}
	c = l0
	e = l1
	a9 = j
	ba = j
	aI = j
	aJ = j
	aK = j
	aL = j
	bb = j
	J = j
	a6 = a5
	a7 = a5
	a8 = a5
l:
	b9 = m.G1
	if b9 == 2 {
		goto m
	}
	k = j
n:
	cg = m.G1
	if cg == 0 {
		goto o
	}
	aM = a9
	af = ba
	ag = bb
p:
	cl = m.G1
	if cl == 0 {
		goto q
	}
	be = aK
	bM = a6
	bN = a7
r:
	ah = aM
	bf = af
	bg = aI
	bh = aJ
	K = be
	bi = aL
	ad = bM
	R = bN
	aD = a8
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = m.G1
	if cm == 0 {
		goto t
	}
	L = bf
	T = bg
	U = bh
	V = bi
u:
	cp = m.G1
	if cp == 0 {
		goto v
	}
	aj = ah
	aE = aD
w:
	cr = m.G1
	bj = 0
	if base.B2i32(cr == bj)|base.B2i32(k == bj) != 0 {
		goto x
	}
y:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	bk = aj
A:
	ak = bk
	bO = aE
B:
	cv = m.G1
	if cv == 0 {
		goto C
	}
	bo = L
	bp = K
	bQ = ad
	bR = R
	bS = bO
D:
	aP = ak
	al = bo
	aQ = T
	aR = U
	aS = bp
	N = V
	S = bQ
	o = bR
	p = bS
f:
	cw = m.G1
	if cw == 0 {
		goto E
	}
	aT = aP
F:
	cy = m.G1
	if cy == 0 {
		goto G
	}
	q = aT
	i = aQ
	D = aR
	l = aS
H:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(k == 1) != 0 {
		goto I
	}
	am = al
J:
	cE = m.G1
	if cE == 0 {
		goto K
	}
	W = am
	E = N
	F = J
	I = S
L:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 2) != 0 {
		goto M
	}
	n = q
N:
	cI = m.G1
	if cI == 0 {
		goto O
	}
	X = D
P:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(k == 3) != 0 {
		goto Q
	}
R:
	cM = m.G1
	if cM == 0 {
		goto S
	}
	ao = W
T:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(k == 4) != 0 {
		goto U
	}
	bC = ao
V:
	as = n
	G = bC
	O = X
	P = E
	Q = F
	aH = I
c:
	do = m.G1
	if do == 0 {
		goto W
	}
	at = as
	ae = aH
X:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(k == 5) != 0 {
		goto Y
	}
	bD = at
Z:
	dt = m.G1
	if dt == 0 {
		goto aa
	}
	au = bD
ab:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(k == 6) != 0 {
		goto ac
	}
ad:
	ei = m.G1
	if ei == 0 {
		goto ae
	}
	a4 = c
af:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(k == 7) != 0 {
		goto ag
	}
g:
	en = m.G1
	if en == 0 {
		goto ah
	}
h:
	m.StepsLeft = b
	return
k:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + -64
	bY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ex = *(*int64)(unsafe.Add(a, uint32(f)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	ey = *(*int64)(unsafe.Add(a, uint32(f)+40))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	ez = *(*int64)(unsafe.Add(a, uint32(f)+52))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+60))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bZ
	e = b8
	a9 = b0
	ba = b1
	aI = b2
	aJ = b3
	aK = b4
	aL = b5
	bb = b6
	J = b7
	a6 = ex
	a7 = ey
	a8 = ez
	goto l
a:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = z
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = x
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = ag
	*(*int64)(unsafe.Add(a, uint32(h)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = y
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - -64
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
	k = cf
	goto n
o:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if ch == 0 {
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)+72))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+20))
	if cj <= 0 {
		goto ai
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)+64))
	bc = base.B2i32(3 < ck)
aj:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+68))
	aM = bd
	af = base.B2i32(bd <= 0)
	ag = bc
	goto p
ai:
	bc = 0
	goto aj
q:
	if af != 0 {
		aP = aM
		al = af
		aQ = aI
		aR = aJ
		aS = aK
		N = aL
		S = a6
		o = a7
		p = a8
		goto f
	}
	be = 0
	bM = 0
	bN = 68719476736
	goto r
t:
	cn = *(*int32)(unsafe.Add(a, uint32(e)+72))
	aN = K + cn
	aO = aN + 20
	ai = *(*int32)(unsafe.Add(a, uint32(aO)))
	co = base.B2i32(ai == 0)
	if ai == 0 {
		aP = ah
		al = aN
		aQ = aO
		aR = ai
		aS = K
		N = co
		S = ad
		o = R
		p = aD
		goto f
	}
	L = aN
	T = aO
	U = ai
	V = base.B2i32(ag == 0)
	goto u
v:
	if V != 0 {
		ak = ah
		bO = aD
		goto B
	}
	eA = int64(*(*int32)(unsafe.Add(a, uint32(L))))
	eB = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	cq = *(*int32)(unsafe.Add(a, uint32(L+16)))
	aj = cq
	aE = R + (eA + eB<<37)
	goto w
x:
	m.StepsLeft = b - 1
	Fn2865(m, c, aE, aj, U)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		r = c
		s = aj
		t = L
		u = T
		v = U
		w = K
		x = V
		y = J
		A = ad
		B = R
		C = aE
		z = 0
		goto a
	}
	goto y
z:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+68))
	bk = cu
	goto A
C:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = bl
	*(*int32)(unsafe.Add(a, uint32(L+4))) = bl
	bm = K + 32
	bP = R + 2147483648
	aF = ad + 1
	aG = base.I64_extend_i32_s(ak)
	bn = base.B2i32(aF < aG)
	if aF < aG {
		ah = ak
		bf = bn
		bg = T
		bh = U
		K = bm
		bi = V
		ad = aF
		R = bP
		aD = aG
		goto s
	}
	bo = bn
	bp = bm
	bQ = aF
	bR = bP
	bS = aG
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aT = cx
	goto F
G:
	if aT != 0 {
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if bq <= 0 {
		goto ak
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)+76))
	br = cA
al:
	q = br
	i = cz
	D = bq
	l = c + 44
	goto H
ak:
	br = 17012021
	goto al
I:
	aU = 1
	m.StepsLeft = b - 1
	cC = Fn1818(m, i, aU)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == aU {
		r = c
		s = q
		t = al
		u = i
		v = D
		w = l
		x = N
		y = J
		A = S
		B = o
		C = p
		z = aU
		goto a
	}
	am = cC
	goto J
K:
	if am != 0 {
		as = q
		G = am
		O = D
		P = N
		Q = J
		aH = S
		goto c
	}
	if q != 0 {
		bs = *(*int32)(unsafe.Add(a, uint32(i)+100))
		W = 0
		E = bs
		F = bs + 40
		I = base.I64_extend_i32_s(D)
		goto L
	}
	as = q
	G = 0
	O = D
	P = N
	Q = J
	aH = S
	goto c
M:
	bt = 0
	m.StepsLeft = b - 1
	cG = Fn1722(m, F, q, I, bt, bt)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		r = c
		s = q
		t = W
		u = i
		v = D
		w = l
		x = E
		y = F
		A = I
		B = o
		C = p
		z = 2
		goto a
	}
	n = cG
	goto N
O:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(an)+80)))
	*(*uint8)(unsafe.Add(a, uint32(E)+58)) = uint8(cJ)
	if n == 0 {
		as = n
		G = W
		O = an
		P = E
		Q = F
		aH = I
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(an)+64)) = n
	X = an
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1725(m, X, n)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		r = c
		s = n
		t = W
		u = i
		v = X
		w = l
		x = E
		y = F
		A = I
		B = o
		C = p
		z = 3
		goto a
	}
	goto R
S:
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = cN
	goto T
U:
	aV = 0
	cP = m.G1
	if cP == 2 {
		goto am
	}
	g = ao
	ap = n
an:
	cW = m.G1
	if cW == 2 {
		goto ao
	}
	bv = aV
ap:
	c3 = m.G1
	if c3 == 0 {
		goto aq
	}
	aq = aV
	bw = aV
ar:
	c5 = m.G1
	if c5 == 0 {
		goto as
	}
	aY = ap
at:
	c9 = m.G1
	bz = 0
	if base.B2i32(c9 == bz)|base.B2i32(bv == bz) != 0 {
		goto au
	}
av:
	db = m.G1
	if db == 0 {
		goto aw
	}
	bA = aY
ax:
	dc = m.G1
	if dc == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dn = m.G1
	if dn == 1 {
		r = c
		s = n
		t = ao
		u = i
		v = X
		w = l
		x = E
		y = F
		A = I
		B = o
		C = p
		z = 4
		goto a
	}
	bC = aZ
	goto V
am:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 8
	cT = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(bu)))
	cV = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	g = cU
	ap = cV
	goto an
az:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = g
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aY
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 8
	aZ = 0
	goto d
ao:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	bv = c2
	goto ap
aq:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	aq = c4
	bw = base.B2i32(ap == 3082)
	goto ar
as:
	if bw|aq&255 == 0 {
		bA = ap
		goto ax
	}
	c6 = base.B2i32(aq&255 == 0)
	if aq&255 == 0 {
		aX = c6
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if bx != 0 {
		aX = bx
		goto i
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = ar
	*(*uint8)(unsafe.Add(a, uint32(g)+83)) = uint8(ar)
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+328))
	by = c7 - 1
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = by
	if by == ar {
		goto aA
	}
	aW = ar
aB:
	*(*uint16)(unsafe.Add(a, uint32(g)+332)) = uint16(aW)
	aX = aW
i:
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 7
	aY = aX
	goto at
aA:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+334)))
	aW = c8
	goto aB
au:
	m.StepsLeft = b - 1
	Fn1725(m, g, 7)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto az
	}
	goto av
aw:
	aZ = 7
	goto d
ay:
	dd = *(*int32)(unsafe.Add(a, uint32(g)+72))
	aZ = bA & dd
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G
	eC = int64(*(*int32)(unsafe.Add(a, uint32(e)+88)))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+68))
	at = dp
	ae = base.I64_extend_i32_u(ag) | eC<<1
	goto X
Y:
	m.StepsLeft = b - 1
	dr = Fn1820(m, at, 3, ae)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		r = c
		s = at
		t = G
		u = i
		v = O
		w = l
		x = P
		y = Q
		A = ae
		B = o
		C = p
		z = 5
		goto a
	}
	bD = dr
	goto Z
aa:
	du = *(*int32)(unsafe.Add(a, uint32(c)+68))
	au = du
	goto ab
ac:
	av = 0
	dw = m.G1
	if dw == 2 {
		goto aC
	}
	aw = l
	d = au
	bE = av
	a0 = av
	Z = av
aD:
	dG = m.G1
	if dG == 2 {
		goto aE
	}
	aa = av
aF:
	dN = m.G1
	if dN == 0 {
		goto aG
	}
	a1 = bE
aH:
	dO = m.G1
	bG = 0
	if base.B2i32(dO == bG)|base.B2i32(aa == bG) != 0 {
		goto aI
	}
	bH = a1
aJ:
	dR = m.G1
	if dR == 0 {
		goto aK
	}
	ax = bH
	H = a0
aL:
	dT = m.G1
	if ax != 0 {
		goto aM
	}
	bI = 1
aN:
	if bI != 0 {
		goto aO
	}
aP:
	dW = m.G1
	if dW != 0 {
		goto aQ
	}
	ab = 0
aR:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(aa == 2) != 0 {
		goto aS
	}
	ay = Z
aT:
	d0 = m.G1
	if d0 == 0 {
		goto aU
	}
aV:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(aa == 3) != 0 {
		goto aW
	}
	bK = ab
aX:
	a3 = bK
j:
	d7 = m.G1
	if d7 == 0 {
		goto aY
	}
e:
	eh = m.G1
	if eh == 1 {
		r = c
		s = au
		t = G
		u = i
		v = O
		w = l
		x = P
		y = Q
		A = ae
		B = o
		C = p
		z = 6
		goto a
	}
	goto ad
aC:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 20
	dA = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(Y)))
	dC = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aw = dB
	d = dF
	bE = dC
	a0 = dD
	Z = dE
	goto aD
b:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = aC
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = aB
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 20
	goto e
aE:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	aa = dM
	goto aF
aG:
	bF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bF != 0 {
		goto e
	}
	a1 = bF
	goto aH
aI:
	m.StepsLeft = b - 1
	dP = Fn1707(m, d)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		az = a1
		aA = a0
		aB = Z
		aC = 0
		goto b
	}
	bH = dP
	goto aJ
aK:
	if d != 0 {
		dS = *(*int32)(unsafe.Add(a, uint32(d)))
		eD = *(*int64)(unsafe.Add(a, uint32(d)+136))
		ax = base.B2i32(eD <= 0)
		H = dS
		goto aL
	}
	a3 = 0
	goto j
aM:
	bI = dT
	goto aN
aO:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(aa == 1) != 0 {
		goto aZ
	}
a0:
	goto aP
aZ:
	m.StepsLeft = b - 1
	Fn1715(m, H, d)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	dV = m.G1
	if dV == bJ {
		az = ax
		aA = H
		aB = Z
		aC = bJ
		goto b
	}
	goto a0
aQ:
	ab = ax
	goto aR
aS:
	m.StepsLeft = b - 1
	dY = Fn1716(m, d)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		az = ab
		aA = H
		aB = Z
		aC = 2
		goto b
	}
	ay = dY
	goto aT
aU:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a2
	d1 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+151)) = uint8(d1)
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bT
	d2 = 65282
	*(*uint16)(unsafe.Add(a, uint32(d)+148)) = uint16(d2)
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bT
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a2
	if ay == a2 {
		goto a1
	}
a2:
	goto aV
a1:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+83)))
	if d3 == 0 {
		a3 = ab
		goto j
	}
	goto a2
aW:
	m.StepsLeft = b - 1
	d5 = Fn1717(m, H, ay)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		az = ab
		aA = H
		aB = ay
		aC = 3
		goto b
	}
	bK = d5
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(aw))) = a3
	goto e
ae:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+68))
	a4 = ej
	goto af
ag:
	bL = 1
	m.StepsLeft = b - 1
	el = Fn1818(m, a4, bL)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == bL {
		r = a4
		s = au
		t = G
		u = i
		v = O
		w = l
		x = P
		y = Q
		A = ae
		B = o
		C = p
		z = 7
		goto a
	}
	goto g
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = 0
	goto h
}
func Fn2946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bG, bH, bI, bJ, bK, d, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, l, c, ao, ap, aQ, aq, ar, as, aR, at, bV, bW, bX, bY, bZ int32
	var b0, b1, q, b2, b3, aS, b4, T, U, b5, aT, f, g, aU, aV, aW int32
	var aX, V, b6, b7, W, au, b8, X, b9, aY, aZ, Y, Z, v, aa, ca int32
	var av, h, i, aw, a0, a1, a2, ax, a3, w, a4, ab, a5, ay, a6, a7 int32
	var az, ac, a8, a9, ba, bb, bc, bd, cb, be, j, ad, bf, bg, n, ae int32
	var x, r, cc, cd, bh, ce, cf, s, y, cg, bi, ch, bj, ci, cj, af int32
	var ck, bk, aA, cl, cm, bl, cn, t, co, cp, cq, bm, aB, ag, cr, bn int32
	var bo, cs, bp, aC, aD, ct, u, z, A, B, C, cu, cv, cw, bq, br int32
	var bs, bt, bu, bv, bw, D, k, aE, aF, aG, aH, ah, cx, aI, cy, bx int32
	var by, bz, ai, aJ, aj, ak, cz, cA, bA, cB, cC, E, F, cD, bB, cE int32
	var cF, cG, aK, cH, bC, aL, cI, cJ, cK, al, cL, cM, bD, bE, bF, cN int32
	var cO, cP, cQ, G, H, I, J, K, L, N, O, cR, cS, cT, cU, cV int32
	var cW, e, cX, cY, cZ int32
	var c0, aM, P, am, o, aN, aO, Q, aP, an, R, S int64
	p = 0
	bG = m.G1
	if bG == 2 {
		goto h
	}
	l = l0
	c = l1
	ao = l2
	ap = l3
	aQ = p
	aq = p
	ar = p
	as = p
	aR = p
	at = p
	aM = 0
i:
	bV = m.G1
	if bV == 2 {
		goto j
	}
	q = p
k:
	b2 = m.G1
	if b2 == 0 {
		goto l
	}
	T = aQ
	U = aR
m:
	b5 = m.G1
	if T != 0 {
		goto n
	}
	aT = 1
o:
	if aT == 0 {
		D = ao
		k = ap
		aE = T
		aF = aq
		aG = ar
		aH = as
		ah = at
		aP = aM
		goto d
	}
	f = ao
	g = ap
	aU = T
	aV = aq
	aW = ar
	aX = as
	V = at
	P = aM
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = m.G1
	if b6 == 0 {
		goto q
	}
	Y = aU
	Z = aV
	v = aW
	aa = aX
r:
	ca = m.G1
	if ca == 0 {
		goto s
	}
	n = Y
	ae = Z
	x = aa
	r = V
t:
	cc = m.G1
	if cc == 0 {
		goto u
	}
	s = ae
	y = v
	o = P
v:
	cg = m.G1
	if y != 0 {
		goto w
	}
	bi = 1
x:
	if bi != 0 {
		goto y
	}
	aA = y
z:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(q == 1) != 0 {
		goto A
	}
	t = s
B:
	co = m.G1
	if co == 0 {
		goto C
	}
	bm = aA
D:
	aB = t
	ag = bm
	aN = o
E:
	cr = m.G1
	if cr == 0 {
		goto F
	}
	aC = aB
	aD = ag
	aO = aN
e:
	ct = m.G1
	if ct == 0 {
		goto G
	}
H:
	u = n
	z = aC
	A = aD
	B = x
	C = r
	Q = aO
f:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(q == 2) != 0 {
		goto I
	}
J:
	cw = m.G1
	if cw == 0 {
		goto K
	}
	bu = f
	bv = g
	bw = u
L:
	D = bu
	k = bv
	aE = bw
	aF = z
	aG = A
	aH = B
	ah = C
	aP = Q
d:
	cx = m.G1
	if cx != 0 {
		goto M
	}
	aI = base.B2i32(k <= 0)
N:
	cy = m.G1
	if cy == 0 {
		goto O
	}
	ai = aI
	aJ = aF
	aj = aG
	ak = aH
P:
	cz = m.G1
	if cz == 0 {
		goto Q
	}
	E = ai
	F = aJ
	R = aP
R:
	cD = m.G1
	if F != 0 {
		goto S
	}
	bB = 1
T:
	if bB != 0 {
		goto U
	}
	aL = F
V:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(q == 4) != 0 {
		goto W
	}
	al = E
X:
	cL = m.G1
	if cL == 0 {
		goto Y
	}
	bD = aL
Z:
	bE = al
	bF = bD
aa:
	cN = m.G1
	if cN == 0 {
		goto ab
	}
g:
	cP = m.G1
	if cP == 0 {
		goto ac
	}
c:
	cQ = m.G1
	if cQ == 0 {
		goto ad
	}
ae:
	m.StepsLeft = b
	return
h:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 48
	bK = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c0 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = bL
	c = bU
	ao = bM
	ap = bN
	aQ = bO
	aq = bP
	ar = bQ
	as = bR
	aR = bS
	at = bT
	aM = c0
	goto i
b:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = O
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = N
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 48
	m.StepsLeft = b
	return
j:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	q = b1
	goto k
l:
	b3 = m.G0
	aS = b3 - 16
	m.G0 = aS
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+44))
	T = b4
	U = aS
	goto m
n:
	aT = b5
	goto o
q:
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	W = *(*int32)(unsafe.Add(a, uint32(b7)+124))
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	X = au + b8
	b9 = base.B2i32(X+g < W)
	if X+g < W {
		D = f
		k = g
		aE = b9
		aF = X
		aG = au
		aH = W
		ah = V
		aP = P
		goto d
	}
	aY = W - X
	aZ = 0
	Y = aZ
	Z = aY
	v = au
	aa = base.B2i32(aY <= aZ)
	goto r
s:
	if aa != 0 {
		u = Y
		z = Z
		A = v
		B = aa
		C = V
		Q = P
		goto f
	}
	av = Y
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = f + av
	i = U + 8
	aw = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if 0 <= aw {
		goto ag
	}
	a0 = 255
	a1 = aw & a0
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	ax = a2 & a0
	if 0 <= a2 {
		goto ah
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	w = (a3&127 | a1<<14) & 2080895
	if 0 <= a3 {
		goto ai
	}
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	ab = (ax<<14 | a4&127) & 2080895
	if 0 <= a4 {
		goto aj
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	ay = a5 | w<<14
	a6 = base.I32_extend8_s(a5)
	if 0 <= a6 {
		goto ak
	}
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(h)+5)))
	az = a7&255 | ab<<14
	ac = ab | w<<7
	if 0 <= a7 {
		goto al
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(h)+6)))
	a9 = a8&255 | ay<<14
	if 0 <= a8 {
		goto am
	}
	bb = int32(*(*int8)(unsafe.Add(a, uint32(h)+7)))
	bc = bb&255 | az<<14
	bd = a9 & 2080895
	if 0 <= bb {
		goto an
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	be = 15
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(bc<<8&532709120|(cb|bd<<(uint(be)%32))) | base.I64_extend_i32_u(int32(uint32(a6)>>3)&be|ac<<4)<<32
	j = 9
a:
	ad = j + av
	if ad < Z {
		av = ad
		goto af
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bg = ad + v
	n = ad
	ae = bf
	x = bg
	r = base.B2i32(uint32(bf) < uint32(bg))
	goto t
ag:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aw) & 255
	j = 1
	goto a
ah:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(a1<<7&16256 | ax)
	j = 2
	goto a
ai:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(w | ax<<7&16256)
	j = 3
	goto a
aj:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(ab | w<<7)
	j = 4
	goto a
ak:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(ay|ab<<7) | base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
	j = 5
	goto a
al:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(az|ay<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ac)>>18))<<32
	j = 6
	goto a
am:
	ba = 7
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(a9&-266354561|az<<(uint(ba)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ac)>>11))<<32
	j = ba
	goto a
an:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(bc&-266354561|bd<<7) | base.I64_extend_i32_u(int32(uint32(ac)>>4))<<32
	j = 8
	goto a
u:
	if r == 0 {
		goto ao
	}
	if ae != 0 {
		goto ap
	}
	bh = 64
aq:
	am = base.I64_extend_i32_s(bh)
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(am) < uint64(base.I64_extend_i32_u(x)) {
		am = am << 1
		goto ar
	}
	ce = *(*int32)(unsafe.Add(a, _consts[23]))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = cf
	y = ce
	o = am
	goto v
ao:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = cd
	ag = v
	aN = P
	goto E
ap:
	bh = ae
	goto aq
w:
	bi = cg
	goto x
y:
	ch = m.G1
	bj = 0
	if base.B2i32(ch == bj)|base.B2i32(q == bj) != 0 {
		goto as
	}
	af = y
at:
	ck = m.G1
	if af != 0 {
		goto au
	}
	bk = 1
av:
	if bk == 0 {
		aC = s
		aD = af
		aO = o
		goto e
	}
	aA = af
	goto z
as:
	m.StepsLeft = b - 1
	ci = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		G = f
		H = g
		I = n
		J = s
		K = y
		L = x
		N = r
		S = o
		O = 0
		goto b
	}
	af = ci
	goto at
au:
	bk = ck
	goto av
A:
	m.StepsLeft = b - 1
	cm = Fn1665(m, s, o)
	a = m.M
	b = m.StepsLeft
	bl = 1
	cn = m.G1
	if cn == bl {
		G = f
		H = g
		I = n
		J = s
		K = aA
		L = x
		N = r
		S = o
		O = bl
		goto b
	}
	t = cm
	goto B
C:
	cp = base.B2i32(t == 0)
	if t == 0 {
		aC = t
		aD = cp
		aO = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(o)
	cq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = cq
	goto D
F:
	bn = 0
	bo = base.B2i32(n == bn)
	if bo == bn {
		goto aw
	}
ax:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bp = cs + n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bp
	u = n
	z = bp
	A = ag
	B = bo
	C = r
	Q = aN
	goto f
aw:
	base.MemoryCopy(m, aB+ag, f, n)
	goto ax
G:
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = 7
	goto H
I:
	m.StepsLeft = b - 1
	Fn2932(m, l, c)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		G = f
		H = g
		I = u
		J = z
		K = A
		L = B
		N = C
		S = Q
		O = 2
		goto b
	}
	goto J
K:
	bq = g - u
	br = f + u
	bs = *(*int32)(unsafe.Add(a, uint32(l)+44))
	bt = base.B2i32(bs == 0)
	if bs == 0 {
		f = br
		g = bq
		aU = bt
		aV = z
		aW = A
		aX = B
		V = C
		P = Q
		goto p
	}
	bu = br
	bv = bq
	bw = bt
	goto L
M:
	aI = aE
	goto N
O:
	if aI != 0 {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	by = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bz = by + k
	ai = bx
	aJ = by
	aj = bz
	ak = base.B2i32(uint32(bx) < uint32(bz))
	goto P
Q:
	if ak == 0 {
		goto ay
	}
	if ai != 0 {
		goto az
	}
	bA = 64
aA:
	an = base.I64_extend_i32_s(bA)
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(an) < uint64(base.I64_extend_i32_u(aj)) {
		an = an << 1
		goto aB
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cC = *(*int32)(unsafe.Add(a, _consts[23]))
	E = cB
	F = cC
	R = an
	goto R
ay:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bE = cA
	bF = aJ
	goto aa
az:
	bA = ai
	goto aA
S:
	bB = cD
	goto T
U:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(q == 3) != 0 {
		goto aC
	}
	aK = F
aD:
	cH = m.G1
	if aK != 0 {
		goto aE
	}
	bC = 1
aF:
	if bC == 0 {
		goto g
	}
	aL = aK
	goto V
aC:
	m.StepsLeft = b - 1
	cF = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		G = D
		H = k
		I = E
		J = F
		K = aj
		L = ak
		N = ah
		S = R
		O = 3
		goto b
	}
	aK = cF
	goto aD
aE:
	bC = cH
	goto aF
W:
	m.StepsLeft = b - 1
	cJ = Fn1665(m, E, R)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		G = D
		H = k
		I = E
		J = aL
		K = aj
		L = ak
		N = ah
		S = R
		O = 4
		goto b
	}
	al = cJ
	goto X
Y:
	if al == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(R)
	cM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bD = cM
	goto Z
ab:
	if k != 0 {
		goto aG
	}
aH:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k + cO
	goto c
aG:
	base.MemoryCopy(m, bE+bF, D, k)
	goto aH
ac:
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = 7
	goto c
ad:
	m.G0 = U + 16
	goto ae
}
func Fn3058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, aY, aZ, a0, a1, a2, f, a3, a4, a5, a6, a7, a8, a9, ba, i int32
	var r, p, j, af, L, N, ag, bb, bc, bd, be, bf, bg, bh, q, bi int32
	var bj, O, ah, s, P, bk, ai, Q, bl, bm, bn, bo, bp, k, bq, br int32
	var bs, bt, bu, bv, R, t, u, v, aj, ak, bw, bx, by, bz, bA, bB int32
	var bC, S, bD, bE, T, al, bF, bG, bH, w, x, U, bI, am, an, bJ int32
	var bK, g, bL, bM, ao, y, z, V, bN, ap, aq, ar, bO, as, at, au int32
	var av, bP, aw, bQ, bR, ax, ay, az, aA, bS, bT, bU, bV, bW, bX, l int32
	var bY, bZ, b0, aB, b1, b, b2, aC, aD, W, aE, b3, X, aF, aG, b4 int32
	var b5, aH, A, B, n, b6, b7, aI, b8, b9, aJ, aK, C, Y, Z, ca int32
	var aL, cb, cc, cd, d, D, aa, ce, cf, cg, e, ch, aM, ab, ci, cj int32
	var ck, aN, ac, aO, aP, aQ, cl, aR, cm, aS, aT, cn, aU, co, cp, ad int32
	var ae, aV, cq, cr, cs, ct, aW, cu, aX, cv, E, F, G, H, I, J int32
	var K, cw, cx, cy, cz, cA, cB, h, cC, cD, cE int32
	o = 0
	aY = m.G1
	if aY == 2 {
		goto j
	}
	i = l0
	r = l1
	p = l2
	j = l3
	af = o
	L = o
	N = o
	ag = o
k:
	bb = m.G1
	if bb == 2 {
		goto l
	}
	q = o
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	s = af
	P = ag
o:
	bk = m.G1
	ai = 0
	if base.B2i32(bk == ai)|base.B2i32(q == ai) != 0 {
		goto p
	}
	b = r
q:
	b2 = m.G1
	if b2 == 0 {
		goto r
	}
	A = s
	B = L
	n = N
s:
	b6 = m.G1
	if b6 == 0 {
		goto t
	}
	C = i
	Y = p
	Z = A
u:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(q == 1) != 0 {
		goto v
	}
w:
	cc = m.G1
	if cc == 0 {
		goto x
	}
	d = C
	D = Y
	aa = Z
y:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
	e = aa
A:
	ch = m.G1
	if ch == 0 {
		goto B
	}
	ad = d
	ae = B
	aV = n
C:
	cq = m.G1
	if cq == 0 {
		goto D
	}
E:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(q == 3) != 0 {
		goto F
	}
c:
	ct = m.G1
	if ct == 0 {
		goto G
	}
d:
	cv = m.G1
	if cv == 0 {
		goto H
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
	f = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = a3
	r = ba
	p = a4
	j = a5
	af = a6
	L = a7
	N = a8
	ag = a9
	goto k
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = K
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = P
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 32
	m.StepsLeft = c
	return 0
l:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	q = bh
	goto m
n:
	bj = m.G0
	O = bj - 16
	m.G0 = O
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ah
	s = ah
	P = O
	goto o
p:
	Q = 0
	bl = m.G1
	if bl == 2 {
		goto I
	}
	R = s
	t = r
	u = 7
	v = 24
	aj = Q
	ak = Q
J:
	bw = m.G1
	if bw == 2 {
		goto K
	}
	S = Q
L:
	bD = m.G1
	if bD == 0 {
		goto M
	}
	w = R
	x = aj
	U = ak
N:
	bI = m.G1
	am = 0
	if base.B2i32(bI == am)|base.B2i32(S == am) != 0 {
		goto O
	}
	g = w
P:
	bL = m.G1
	bM = m.G1
	if bM != 0 {
		goto Q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if g&3 != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y&31 != 26 {
		goto e
	}
	if y&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = y & -131078
	aq = y
	ar = ao
R:
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	as = aq
	at = ar
	au = base.B2i32(bO&64 == 0)
S:
	if au != 0 {
		goto T
	}
	av = 1
U:
	if av != 0 {
		goto V
	}
W:
	bR = m.G1
	if bR == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b1 = m.G1
	if b1 == 1 {
		E = i
		F = r
		G = p
		H = s
		I = L
		J = N
		K = 0
		goto a
	}
	b = aB
	goto q
I:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 24
	bp = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	br = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	R = bq
	t = bv
	u = br
	v = bs
	aj = bt
	ak = bu
	goto J
h:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aA
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = U
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 24
	aB = 0
	goto g
K:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	S = bC
	goto L
M:
	bE = m.G0
	T = bE - 16
	m.G0 = T
	al = 12
	bF = *(*int32)(unsafe.Add(a, uint32(R+28)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+al)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+328)))
	w = bH
	x = T
	U = T + al
	goto N
O:
	an = 1
	m.StepsLeft = c - 1
	bJ = Fn4429(m, w, t, u, an, v, U)
	a = m.M
	c = m.StepsLeft
	bK = m.G1
	if bK == an {
		ax = w
		ay = u
		az = v
		aA = 0
		goto h
	}
	g = bJ
	goto P
Q:
	as = u
	at = v
	au = t
	goto S
e:
	z = int32(uint32(ao-12) >> 2)
	V = 127
	bN = base.B2i32(uint32(z) < uint32(V))
	if uint32(z) < uint32(V) {
		goto Y
	}
	ap = V
Z:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = ap<<19 | 1610612736
	aq = bN
	ar = z
	goto R
Y:
	ap = z
	goto Z
T:
	av = bL
	goto U
V:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(S == 1) != 0 {
		goto aa
	}
ab:
	goto W
aa:
	m.StepsLeft = c - 1
	Fn4430(m, g)
	a = m.M
	c = m.StepsLeft
	aw = 1
	bQ = m.G1
	if bQ == aw {
		ax = g
		ay = as
		az = at
		aA = aw
		goto h
	}
	goto ab
X:
	m.G0 = x + 16
	aB = g
	goto g
r:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aC
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 0
	aD = b & 3
	if b == aC {
		goto b
	}
	if aD != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if W&31 != 26 {
		goto b
	}
	if W&127002 == 53274 {
		goto b
	}
	if W&131072 != 0 {
		goto ac
	}
	aE = 1610612736
ad:
	X = aE
ae:
	aF = 66584576
	aG = base.B2i32(X&aF == aF)
	if aG == 0 {
		goto af
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b4+16))))
	aH = b5 - 12
ag:
	A = base.B2i32(uint32(int32(uint32(aH)>>2)) < uint32(j))
	B = aG
	n = aD
	goto s
b:
	b3 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	X = b3
	goto ae
ac:
	aE = 1879048193
	goto ad
af:
	aH = int32(uint32(X)>>17) & 508
	goto ag
t:
	if A != 0 {
		d = i
		D = p
		aa = A
		goto y
	}
	if b == 0 {
		goto i
	}
	if n != 0 {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b7 | 8192
i:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	b8 = base.B2i32(aI&32 == 0)
	if aI&32 == 0 {
		goto ah
	}
	aJ = i + 12
ai:
	aK = p << 2
	C = aJ + aK
	Y = aK
	Z = b8
	goto u
ah:
	b9 = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aJ = b9
	goto ai
v:
	m.StepsLeft = c - 1
	Fn3036(m, b, 0, j, C, b)
	a = m.M
	c = m.StepsLeft
	aL = 1
	cb = m.G1
	if cb == aL {
		E = C
		F = b
		G = Y
		H = Z
		I = B
		J = n
		K = aL
		goto a
	}
	goto w
x:
	cd = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cd&-4161537 | j<<15
	goto d
z:
	m.StepsLeft = c - 1
	cf = Fn3052(m, d)
	a = m.M
	c = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		E = d
		F = b
		G = D
		H = aa
		I = B
		J = n
		K = 2
		goto a
	}
	e = cf
	goto A
B:
	aM = 0
	ab = base.B2i32(n == aM) & base.B2i32(b != aM)
	if ab != 0 {
		goto aj
	}
ak:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cj&32 != 0 {
		goto al
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aN = ck
am:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aN
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = 8192
	aP = ac & aO
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if aQ&aO != 0 {
		goto an
	}
	if aP != 0 {
		goto ao
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aS = cm
ap:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aS
aq:
	aT = e & 3
	if e == 0 {
		goto f
	}
	if aT != 0 {
		goto f
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cn&8 != 0 {
		goto f
	}
	aU = e + 16
	co = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = co + 1
f:
	if ab != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = e
	ad = aT
	ae = base.B2i32(e == 0)
	aV = ab
	goto C
aj:
	ci = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ci & -4169729
	goto ak
al:
	aN = d + 12
	goto am
an:
	if aP != 0 {
		goto at
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aR = cl
au:
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ&-4161537 | aR<<15
	goto aq
at:
	aR = int32(uint32(ac)>>15) & 127
	goto au
ao:
	aS = int32(uint32(ac)>>15) & 127
	goto ap
ar:
	cp = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cp | 4096
	goto as
D:
	if ae != 0 {
		goto c
	}
	if ad != 0 {
		goto c
	}
	goto E
F:
	m.StepsLeft = c - 1
	Fn4436(m, b, e)
	a = m.M
	c = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		E = ad
		F = b
		G = D
		H = e
		I = ae
		J = aV
		K = 3
		goto a
	}
	goto c
G:
	aW = b + 20
	cu = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = cu + D<<2
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	if aX&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b+12))) = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aX&-4161537 | j<<15
	goto d
H:
	m.G0 = P + 16
	m.StepsLeft = c
	return b
}
func Fn3119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aN, aO, aP, aQ, aR, r, aS, aT, aU, aV, aW, aX, aY, n, c int32
	var d, au, z, av, e, aZ, a0, a1, a2, a3, a4, a5, f, a6, a7, aw int32
	var u, s, a8, aj, ak, O, al, a9, ax, am, ba, ay, bb, bc, az, P int32
	var v, A, bd, Q, be, bf, bg, aA, bh, aB, w, bi, aC, B, x, bj int32
	var bk, bl, bm, aD, C, bn, bo, R, bp, bq, br, an, bs, aE, S, o int32
	var D, bt, T, bu, bv, E, F, bw, bx, by, aF, G, bz, aG, bA, aH int32
	var U, p, q, bB, aI, bC, bD, ao, bE, V, bF, bG, bH, bI, H, W int32
	var I, bJ, bK, bL, ap, bM, aJ, J, K, bN, aK, L, aL, bO, bP, bQ int32
	var bR, aM, X, bS, bT, Y, bU, bV, Z, N, aa, ab, ac, bW, ad, aq int32
	var ar, as, at, bX, bY, bZ, ae, af, ag, ah, ai, b0, b1, b2, g, h int32
	var i, j, k, l, b3, b4, b5, b6, b7, b8, t, b9, ca, cb int32
	y = 0
	aN = m.G1
	if aN == 2 {
		goto d
	}
	n = l0
	c = l1
	d = l2
	au = y
	z = y
	av = y
	e = y
e:
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	f = y
g:
	a6 = m.G1
	if a6 == 0 {
		goto h
	}
	u = au
	s = av
i:
	a8 = m.G1
	if a8 == 0 {
		goto j
	}
	O = u
	al = z
k:
	a9 = m.G1
	if O != 0 {
		goto l
	}
	ax = 1
m:
	am = 0
	ba = m.G1
	if base.B2i32(ba == am)|base.B2i32(f == am) != 0 {
		goto n
	}
	ay = am
o:
	if ay != 0 {
		goto p
	}
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	P = n
	v = O
	A = al
s:
	bd = m.G1
	if bd == 0 {
		goto t
	}
	Q = P
u:
	be = m.G1
	if be|Q != 0 {
		goto v
	}
	w = v >> 1
w:
	bi = m.G1
	if bi == 0 {
		goto x
	}
	B = v
	x = A
y:
	bj = m.G1
	if bj|x == 0 {
		C = B >> 1
		goto z
	}
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	aD = B
B:
	C = aD
z:
	bn = m.G1
	if bn == 0 {
		goto C
	}
	R = c
D:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	an = R
F:
	bs = m.G1
	if bs == 0 {
		Z = w
		N = an
		aa = C
		ab = x
		ac = e
		goto b
	}
	aE = w
	S = an
	o = C
	D = x
G:
	bt = m.G1
	if bt != 0 {
		goto H
	}
	T = base.B2i32(D == 0)
I:
	bu = m.G1
	if bu == 0 {
		goto J
	}
	E = T
	F = S
K:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	by = m.G1
	if by == 0 {
		Z = E
		N = F
		aa = o
		ab = D
		ac = e
		goto b
	}
	aF = E
	G = F
N:
	bz = m.G1
	if bz == 0 {
		goto O
	}
	U = aF
	p = D
	q = e
P:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
	ao = U
R:
	bE = m.G1
	if bE != 0 {
		goto S
	}
	V = base.B2i32(ao == 0)
T:
	bF = m.G1
	if bF == 0 {
		goto U
	}
	H = V
	W = G
	I = o
V:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
	ap = W
X:
	bM = m.G1
	if bM == 0 {
		Z = H
		N = ap
		aa = I
		ab = p
		ac = q
		goto b
	}
	aJ = H
	J = ap
	K = I
Y:
	bN = m.G1
	if bN != 0 {
		goto Z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(J)))
	L = aK
	aL = base.B2i32(aK&1 == 0)
aa:
	bO = m.G1
	if aL|bO == 0 {
		goto ab
	}
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(f == 7) != 0 {
		goto ac
	}
	aM = L
ad:
	X = aM
ae:
	bS = m.G1
	if bS == 0 {
		goto af
	}
	Y = J
ag:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(f == 8) != 0 {
		goto ah
	}
ai:
	Z = X
	N = Y
	aa = K
	ab = p
	ac = q
b:
	bW = m.G1
	if bW == 0 {
		goto aj
	}
	ad = Z
	aq = N
	ar = aa
	as = ab
	at = ac
ak:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 9) != 0 {
		goto al
	}
am:
	bZ = m.G1
	if bZ == 0 {
		goto an
	}
	ae = ad
	af = aq
	ag = ar
	ah = as
	ai = at
c:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 10) != 0 {
		goto ao
	}
ap:
	b2 = m.G1
	if b2 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 28
	aR = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	aT = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	n = aS
	c = aY
	d = aT
	au = aU
	z = aV
	av = aW
	e = aX
	goto e
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = l
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = k
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 28
	m.StepsLeft = b
	return 0
f:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	f = a5
	goto g
h:
	a7 = m.G0
	aw = a7 - 16
	m.G0 = aw
	u = base.B2i32(uint32(n-4) <= 4294967293)
	s = aw
	goto i
j:
	if u != 0 {
		ad = n
		aq = c
		ar = u
		as = z
		at = e
		goto ak
	}
	if d == 0 {
		ae = n
		af = c
		ag = u
		ah = z
		ai = e
		goto c
	}
	if d&3 != 0 {
		ae = n
		af = c
		ag = u
		ah = z
		ai = e
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = aj & 2048
	if ak != 0 {
		ae = n
		af = c
		ag = aj
		ah = ak
		ai = e
		goto c
	}
	O = base.B2i32(aj&16415 != 16389)
	al = ak
	goto k
l:
	ax = a9
	goto m
n:
	ay = ax
	goto o
p:
	m.StepsLeft = b - 1
	Fn7533(m, d)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		g = n
		h = c
		i = O
		j = al
		k = e
		l = 0
		goto a
	}
	goto q
r:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	P = base.B2i32(n != 3)
	v = az
	A = az & 1
	goto s
t:
	if P != 0 {
		aE = P
		S = c
		o = v
		D = A
		goto G
	}
	Q = base.B2i32(A == 0)
	goto u
v:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(f == 1) != 0 {
		goto ar
	}
	aB = Q
as:
	w = aB
	goto w
ar:
	m.StepsLeft = b - 1
	bg = Fn5870(m, v)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bh = m.G1
	if bh == aA {
		g = Q
		h = c
		i = v
		j = A
		k = e
		l = aA
		goto a
	}
	aB = bg
	goto as
x:
	aC = *(*int32)(unsafe.Add(a, uint32(c+4)))
	B = aC
	x = base.B2i32(aC&1 == 0)
	goto y
A:
	m.StepsLeft = b - 1
	bl = Fn5870(m, B)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		g = w
		h = c
		i = B
		j = x
		k = e
		l = 2
		goto a
	}
	aD = bl
	goto B
C:
	bo = *(*int32)(unsafe.Add(a, uint32(c+8)))
	R = bo
	goto D
E:
	m.StepsLeft = b - 1
	bq = Fn3189(m, d, w, C, R)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		g = w
		h = R
		i = C
		j = x
		k = e
		l = 3
		goto a
	}
	an = bq
	goto F
H:
	T = aE
	goto I
J:
	if T != 0 {
		aF = T
		G = S
		goto N
	}
	bv = *(*int32)(unsafe.Add(a, uint32(S+4)))
	E = o >> 1
	F = bv
	goto K
L:
	m.StepsLeft = b - 1
	Fn3044(m, d, E, F)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		g = E
		h = F
		i = o
		j = D
		k = e
		l = 4
		goto a
	}
	goto M
O:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if aG&8192 != 0 {
		goto at
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aH = bA
au:
	U = aH
	p = s + 12
	q = s + 8
	goto P
at:
	aH = int32(uint32(aG)>>15) & 127
	goto au
Q:
	aI = 1
	m.StepsLeft = b - 1
	bC = Fn6788(m, o, p, q, U, aI)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == aI {
		g = U
		h = G
		i = o
		j = p
		k = q
		l = 5
		goto a
	}
	ao = bC
	goto R
S:
	V = ao
	goto T
U:
	if V != 0 {
		aJ = V
		J = G
		K = o
		goto Y
	}
	bG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(G+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	H = bI
	W = bH
	I = bG
	goto V
W:
	m.StepsLeft = b - 1
	bK = Fn3189(m, d, H, I, W)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		g = H
		h = W
		i = I
		j = p
		k = q
		l = 6
		goto a
	}
	ap = bK
	goto X
Z:
	L = aJ
	aL = K
	goto aa
ab:
	X = L >> 1
	goto ae
ac:
	m.StepsLeft = b - 1
	bQ = Fn5870(m, L)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		g = L
		h = J
		i = K
		j = p
		k = q
		l = 7
		goto a
	}
	aM = bQ
	goto ad
af:
	bT = *(*int32)(unsafe.Add(a, uint32(J+4)))
	Y = bT
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3044(m, d, X, Y)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = X
		h = Y
		i = K
		j = p
		k = q
		l = 8
		goto a
	}
	goto ai
aj:
	m.G0 = s + 16
	m.StepsLeft = b
	return N
al:
	m.StepsLeft = b - 1
	Fn8570(m, ad, 2, 3)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = ad
		h = aq
		i = ar
		j = as
		k = at
		l = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	Fn4072(m, d)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		g = ae
		h = af
		i = ag
		j = ah
		k = ai
		l = 10
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, cm, cn, co, cp, cq, v, cr, cs, ct, cu, cv, cw, f, C, aA int32
	var bp, bq, aB, cx, cy, cz, cA, cB, cC, cD, d, cE, cF, br, ab, K int32
	var cG, bs, bt, cH, ac, L, w, cI, bu, aC, cJ, cK, q, cL, aD, bv int32
	var cM, bw, ad, cN, bx, c, x, g, cO, e, cP, cQ, y, cR, by, cS int32
	var bz, cT, cU, cV, N, bA, cW, O, cX, cY, cZ, c0, c1, P, c2, c3 int32
	var c4, c5, c6, Q, D, bB, bC, aE, c7, c8, c9, da, db, dc, dd, ae int32
	var de, df, bD, dg, dh, aF, r, di, af, dj, bE, dk, dl, ag, dm, dn int32
	var ah, do, dp, bF, dq, aG, dr, ds, dt, aH, aI, aJ, du, bG, dv, dw int32
	var dx, aK, aL, aM, aN, aO, dy, dz, dA, dB, dC, dD, R, dE, dF, dG int32
	var dH, dI, bH, bI, aP, dJ, ai, dK, dL, dM, dN, dO, aj, dP, dQ, dR int32
	var bJ, bK, bL, dS, dT, dU, dV, dW, dX, dY, aQ, dZ, d0, aR, bM, d1 int32
	var ak, al, aS, d2, bN, d3, d4, s, d5, aT, d6, d7, d8, bO, d9, ea int32
	var bP, bQ, bR, eb, ec, ed, ee, ef, eg, am, eh, ei, ej, bS, ek, an int32
	var el, bT, em, en, eo, ep, eq, ao, er, es, et, aU, aV, bU, eu, ev int32
	var ew, ex, ey, ez, eA, aW, eB, eC, aX, bV, bW, eD, ap, aq, aY, eE int32
	var bX, eF, eG, t, eH, aZ, eI, eJ, eK, bY, eL, eM, bZ, b0, b1, eN int32
	var eO, eP, eQ, eR, eS, ar, eT, eU, eV, b2, eW, a0, eX, S, u, eY int32
	var a1, T, eZ, e0, e1, a2, e2, b3, a3, e3, e4, e5, as, e6, e7, e8 int32
	var a4, e9, E, F, G, fa, b4, fb, fc, fd, fe, ff, at, fg, fh, fi int32
	var fj, a5, a6, a7, b5, fk, fl, fm, fn, fo, fp, fq, a8, fr, fs, H int32
	var au, av, z, ft, b6, fu, fv, fw, fx, a9, fy, ba, fz, fA, b7, fB int32
	var b8, b9, fC, fD, fE, fF, fG, fH, aw, fI, fJ, fK, ca, fL, bb, fM int32
	var bc, bd, be, fN, cb, fO, fP, fQ, fR, fS, fT, fU, cc, fV, fW, fX int32
	var fY, fZ, f0, f1, cd, f2, f3, bf, f4, ce, cf, f5, f6, f7, f8, f9 int32
	var ga, gb, cg, gc, gd, ge, gf, gg, gh, gi, I, A, ax, U, V, gj int32
	var ay, gk, gl, gm, gn, bg, gp, gq, gr, ch, az, gs, h, i, j, k int32
	var l, n, gt, gu, gv, gw, gx, gy, B, gz, gA, gB int32
	var gC, p, gD, J, ci, cj, W, gE, bh, gF, ck, bi, bj, bk, bl, cl float64
	var bm, bn, gG, X, Y, bo, Z, o float64
	_ = dv
	aa = 0
	cm = m.G1
	if cm == 2 {
		goto q
	}
	f = l0
	C = l1
	aA = l2
	bp = aa
	bq = aa
	aB = aa
	p = float64(0)
r:
	cx = m.G1
	if cx == 2 {
		goto s
	}
	d = aa
t:
	cE = m.G1
	if cE == 0 {
		goto u
	}
	ab = bp
	K = bq
v:
	cG = m.G1
	if cG == 0 {
		goto w
	}
	ac = C
	L = aA
	w = aB
x:
	cI = m.G1
	bu = 0
	if base.B2i32(cI == bu)|base.B2i32(d == bu) != 0 {
		goto y
	}
	q = ac
z:
	cL = m.G1
	if cL == 0 {
		goto A
	}
	c = q
	x = L
	g = w
B:
	cO = m.G1
	if cO != 0 {
		goto C
	}
	e = base.B2i32(c == 0)
D:
	cP = m.G1
	if cP == 0 {
		goto E
	}
	y = x
F:
	cR = m.G1
	if y != 0 {
		goto G
	}
	by = 1
H:
	if by != 0 {
		goto I
	}
	S = f
	u = c
	cl = p
J:
	eY = m.G1
	if eY == 0 {
		goto K
	}
	T = y
	bn = cl
L:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
	a2 = S
N:
	e2 = m.G1
	if e2 == 0 {
		goto O
	}
	a3 = a2
	X = bn
P:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(d == 6) != 0 {
		goto Q
	}
	as = a3
R:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(d == 7) != 0 {
		goto S
	}
	a4 = u
T:
	e9 = m.G1
	if e9 == 0 {
		az = a4
		goto d
	}
	E = as
	F = a4
	G = T
	Y = X
e:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(d == 8) != 0 {
		goto U
	}
	bb = F
V:
	fM = m.G1
	if fM == 0 {
		az = bb
		goto d
	}
	bc = E
	bd = bb
	be = G
	bo = Y
W:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(d == 9) != 0 {
		goto X
	}
Y:
	gi = m.G1
	if gi == 0 {
		goto Z
	}
	I = bc
	A = bd
	ax = be
	U = e
	V = g
	Z = bo
f:
	gj = m.G1
	if gj != 0 {
		goto aa
	}
	ay = K + 12
ab:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(d == 10) != 0 {
		goto ac
	}
ad:
	gm = m.G1
	if gm == 0 {
		goto ae
	}
	bg = I
af:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(d == 11) != 0 {
		goto ag
	}
	ch = A
ah:
	az = ch
d:
	gs = m.G1
	if gs == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 32
	cq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	cs = *(*int32)(unsafe.Add(a, uint32(v)+8))
	gC = *(*float64)(unsafe.Add(a, uint32(v)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(v)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = cr
	C = cw
	aA = cs
	bp = ct
	bq = cu
	aB = cv
	p = gC
	goto r
a:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = n
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(B)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = l
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 32
	m.StepsLeft = b
	return 0
s:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	d = cD
	goto t
u:
	cF = m.G0
	br = cF - 16
	m.G0 = br
	ab = base.B2i32(C&1 == 0)
	K = br
	goto v
w:
	if ab != 0 {
		c = C
		x = aA
		g = aB
		goto B
	}
	bs = C >> 1
	bt = C >> 31
	cH = *(*int32)(unsafe.Add(a, _consts[26]))
	ac = cH
	L = bs ^ bt - bt
	w = bs
	goto x
y:
	aC = 1
	m.StepsLeft = b - 1
	cJ = Fn3221(m, ac, aC, aC)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == aC {
		h = f
		i = ac
		j = L
		k = ab
		l = w
		o = p
		n = 0
		goto a
	}
	q = cJ
	goto z
A:
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if aD&16384 != 0 {
		goto aj
	}
	cM = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = L
	bw = 1
	ad = aD
ak:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = bw
	cN = base.B2i32(0 <= w)
	if 0 <= w {
		I = f
		A = q
		ax = cN
		U = ad
		V = w
		Z = p
		goto f
	}
	bx = ad & -8193
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	I = f
	A = q
	ax = bx
	U = ad
	V = w
	Z = p
	goto f
aj:
	bv = aD&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	bw = L
	ad = bv
	goto ak
C:
	e = ab
	goto D
E:
	if e != 0 {
		E = f
		F = c
		G = x
		Y = p
		goto e
	}
	if c&2 != 0 {
		E = f
		F = c
		G = x
		Y = p
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	switch cQ&31 - 4 {
	case 0:
	default:
		E = f
		F = c
		G = x
		Y = p
		goto e
	case 6:
		I = f
		A = c
		ax = x
		U = e
		V = g
		Z = p
		goto f
	}
	y = base.B2i32(x != 47)
	goto F
G:
	by = cR
	goto H
I:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(d == 1) != 0 {
		goto al
	}
	J = p
am:
	cU = m.G1
	cV = m.G1
	if cV != 0 {
		goto an
	}
	N = base.F64_ne(base.F64_abs(J), math.Float64frombits(uint64(0x7ff0000000000000)))
ao:
	if N != 0 {
		goto ap
	}
	bA = 1
aq:
	if bA != 0 {
		goto ar
	}
	aP = N
	W = J
as:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(d == 3) != 0 {
		goto at
	}
	an = aP
au:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(d == 4) != 0 {
		goto av
	}
	a0 = c
aw:
	eX = m.G1
	if eX == 0 {
		az = a0
		goto d
	}
	S = an
	u = a0
	cl = W
	goto J
al:
	m.StepsLeft = b - 1
	gD = Fn3270(m, f)
	a = m.M
	b = m.StepsLeft
	bz = 1
	cT = m.G1
	if cT == bz {
		h = f
		i = c
		j = y
		k = e
		l = g
		o = p
		n = bz
		goto a
	}
	J = gD
	goto am
an:
	N = f
	goto ao
ap:
	bA = cU
	goto aq
ar:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(d == 2) != 0 {
		goto ax
	}
ay:
	dI = m.G1
	if dI != 0 {
		goto az
	}
	bH = base.F64_lt(J, float64(0))
	if bH != 0 {
		goto aA
	}
	ci = math.Float64frombits(uint64(0x7ff0000000000000))
aB:
	bI = bH
	cj = ci
aC:
	aP = bI
	W = cj
	goto as
ax:
	O = 0
	cX = m.G1
	if cX == 2 {
		goto aD
	}
	Q = 16882962
	D = O
	bB = O
	bC = O
	aE = O
aE:
	c7 = m.G1
	if c7 == 2 {
		goto aF
	}
	ae = O
aG:
	de = m.G1
	if de == 0 {
		goto aH
	}
	aF = bB
	r = bC
aI:
	di = m.G1
	if di == 0 {
		goto aJ
	}
	af = aF
aK:
	dj = m.G1
	bE = 0
	if base.B2i32(dj == bE)|base.B2i32(ae == bE) != 0 {
		goto aL
	}
	ag = af
aM:
	dm = m.G1
	if dm == 0 {
		goto aN
	}
	ah = aE
aO:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(ae == 1) != 0 {
		goto aP
	}
	aG = D
aQ:
	dr = m.G1
	if dr == 0 {
		goto aR
	}
	aH = Q
	aI = aG
	aJ = ag
aS:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(ae == 2) != 0 {
		goto aT
	}
h:
	dx = m.G1
	if dx == 0 {
		goto aU
	}
i:
	dH = m.G1
	if dH == 1 {
		h = N
		i = c
		j = y
		k = e
		l = g
		o = J
		n = 2
		goto a
	}
	goto ay
aD:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 20
	c1 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(P)))
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = c2
	D = c6
	bB = c3
	bC = c4
	aE = c5
	goto aE
g:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = aO
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aK
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aN
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 20
	goto i
aF:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	ae = dd
	goto aG
aH:
	df = m.G0
	bD = df - 16
	m.G0 = bD
	m.StepsLeft = b - 1
	dg = Fn8697(m)
	a = m.M
	b = m.StepsLeft
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	aF = base.B2i32(dh&-3 == 0)
	r = bD
	goto aI
aJ:
	if aF != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = D
	af = r + 8
	goto aK
aL:
	m.StepsLeft = b - 1
	dk = Fn8798(m, af)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		aK = Q
		aL = D
		aM = af
		aN = aE
		aO = 0
		goto g
	}
	ag = dk
	goto aM
aN:
	dn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ah = dn
	goto aO
aP:
	m.StepsLeft = b - 1
	dp = Fn3969(m, 0, ag, ah, Q, D)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dq = m.G1
	if dq == bF {
		aK = Q
		aL = D
		aM = ag
		aN = ah
		aO = bF
		goto g
	}
	aG = dp
	goto aQ
aR:
	ds = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aG
	dt = *(*int32)(unsafe.Add(a, _consts[28]))
	aH = ds
	aI = dt
	aJ = r + 12
	goto aS
aT:
	bG = 1
	m.StepsLeft = b - 1
	dv = Fn8681(m, aH, aI, bG, aJ)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == bG {
		aK = aH
		aL = aI
		aM = aJ
		aN = ah
		aO = 2
		goto g
	}
	goto h
aU:
	m.G0 = r + 16
	goto i
az:
	bI = N
	cj = J
	goto aC
aA:
	ci = math.Float64frombits(uint64(0xfff0000000000000))
	goto aB
at:
	ai = 0
	dK = m.G1
	if dK == 2 {
		goto aV
	}
	bh = W
	bJ = ai
	bK = ai
	bL = ai
aW:
	dS = m.G1
	if dS == 2 {
		goto aX
	}
	aQ = ai
aY:
	dZ = m.G1
	if dZ == 0 {
		goto aZ
	}
	ak = bJ
	al = bK
	aS = bL
a0:
	d2 = m.G1
	bN = 0
	if base.B2i32(d2 == bN)|base.B2i32(aQ == bN) != 0 {
		goto a1
	}
	s = ak
a2:
	d5 = m.G1
	if d5 == 0 {
		goto a3
	}
	aT = al
a4:
	d6 = m.G1
	if d6 == 0 {
		goto a5
	}
a6:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(aQ == 1) != 0 {
		goto a7
	}
b:
	ea = m.G1
	if ea == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ek = m.G1
	if ek == 1 {
		h = aP
		i = c
		j = y
		k = e
		l = g
		o = W
		n = 3
		goto a
	}
	an = bS
	goto au
aV:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 20
	dO = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dO)))
	gE = *(*float64)(unsafe.Add(a, uint32(aj)))
	dP = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	bh = gE
	bJ = dR
	bK = dP
	bL = dQ
	goto aW
k:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = bR
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*float64)(unsafe.Add(a, uint32(am))) = bh
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = aS
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 20
	bS = 0
	goto j
aX:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aQ = dY
	goto aY
aZ:
	d0 = m.G0
	aR = d0 - 16
	m.G0 = aR
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bM
	d1 = *(*int32)(unsafe.Add(a, _consts[29]))
	ak = bM
	al = d1
	aS = aR
	goto a0
a1:
	m.StepsLeft = b - 1
	d3 = Fn4431(m, ak, al, 4, 20)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		bP = ak
		bQ = al
		bR = 0
		goto k
	}
	s = d3
	goto a2
a3:
	*(*float64)(unsafe.Add(a, uint32(s+12))) = bh
	aT = base.B2i32(s == 0)
	goto a4
a5:
	if aT != 0 {
		goto b
	}
	if s&3 != 0 {
		goto b
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if d7&8 != 0 {
		goto b
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn8400(m, s)
	a = m.M
	b = m.StepsLeft
	bO = 1
	d9 = m.G1
	if d9 == bO {
		bP = s
		bQ = aT
		bR = bO
		goto k
	}
	goto b
a8:
	m.G0 = aS + 16
	bS = s
	goto j
av:
	bT = 0
	em = m.G1
	if em == 2 {
		goto a9
	}
	aU = an
	aV = c
	bU = bT
	ck = float64(0)
ba:
	eu = m.G1
	if eu == 2 {
		goto bb
	}
	aW = bT
bc:
	eB = m.G1
	if eB == 0 {
		goto bd
	}
	ap = aU
	aq = aV
	aY = bU
	bl = ck
be:
	eE = m.G1
	bX = 0
	if base.B2i32(eE == bX)|base.B2i32(aW == bX) != 0 {
		goto bf
	}
	t = aq
bg:
	eH = m.G1
	if eH == 0 {
		goto bh
	}
	aZ = ap
bi:
	eI = m.G1
	if eI == 0 {
		goto bj
	}
bk:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(aW == 1) != 0 {
		goto bl
	}
c:
	eM = m.G1
	if eM == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eW = m.G1
	if eW == 1 {
		h = an
		i = c
		j = y
		k = e
		l = g
		o = W
		n = 4
		goto a
	}
	a0 = b2
	goto aw
a9:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 20
	eq = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(ao)))
	gF = *(*float64)(unsafe.Add(a, uint32(ao)+8))
	es = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	et = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aU = er
	aV = et
	bU = es
	ck = gF
	goto ba
m:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = b1
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bZ
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = b0
	*(*float64)(unsafe.Add(a, uint32(ar)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = aY
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 20
	b2 = 0
	goto l
bb:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	aW = eA
	goto bc
bd:
	eC = m.G0
	aX = eC - 16
	m.G0 = aX
	bV = 12
	bi = *(*float64)(unsafe.Add(a, uint32(aU+bV)))
	bj = *(*float64)(unsafe.Add(a, uint32(aV+bV)))
	if base.F64_ne(bj, float64(0)) != 0 {
		goto bn
	}
	if base.F64_eq(bi, float64(0)) != 0 {
		bk = math.Float64frombits(uint64(0x7ff8000000000000))
		goto n
	}
	bk = base.F64_mul(base.F64_mul(bi, base.F64_copysign(float64(1), bj)), math.Float64frombits(uint64(0x7ff0000000000000)))
n:
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = bW
	eD = *(*int32)(unsafe.Add(a, _consts[29]))
	ap = bW
	aq = eD
	aY = aX
	bl = bk
	goto be
bn:
	bk = base.F64_div(bi, bj)
	goto n
bf:
	m.StepsLeft = b - 1
	eF = Fn4431(m, ap, aq, 4, 20)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		bZ = ap
		b0 = aq
		b1 = 0
		goto m
	}
	t = eF
	goto bg
bh:
	*(*float64)(unsafe.Add(a, uint32(t+12))) = bl
	aZ = base.B2i32(t == 0)
	goto bi
bj:
	if aZ != 0 {
		goto c
	}
	if t&3 != 0 {
		goto c
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if eJ&8 != 0 {
		goto c
	}
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn8400(m, t)
	a = m.M
	b = m.StepsLeft
	bY = 1
	eL = m.G1
	if eL == bY {
		bZ = aZ
		b0 = t
		b1 = bY
		goto m
	}
	goto c
bm:
	m.G0 = aY + 16
	b2 = t
	goto l
K:
	bm = *(*float64)(unsafe.Add(a, uint32(u+12)))
	a1 = base.F64_eq(bm, float64(0))
	if a1 != 0 {
		bc = S
		bd = u
		be = a1
		bo = bm
		goto W
	}
	T = a1
	bn = bm
	goto L
M:
	m.StepsLeft = b - 1
	e0 = Fn3288(m, S, u, 47)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		h = S
		i = u
		j = T
		k = e
		l = g
		o = bn
		n = 5
		goto a
	}
	a2 = e0
	goto N
O:
	b3 = a2 + 12
	gG = *(*float64)(unsafe.Add(a, uint32(b3)))
	a3 = b3
	X = gG
	goto P
Q:
	m.StepsLeft = b - 1
	e4 = Fn3268(m, X)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		h = a3
		i = u
		j = T
		k = e
		l = g
		o = X
		n = 6
		goto a
	}
	as = e4
	goto R
S:
	m.StepsLeft = b - 1
	e7 = Fn3236(m, as)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		h = as
		i = u
		j = T
		k = e
		l = g
		o = X
		n = 7
		goto a
	}
	a4 = e7
	goto T
U:
	b4 = 0
	fb = m.G1
	if fb == 2 {
		goto bo
	}
	a5 = E
	a6 = F
	a7 = G
	b5 = b4
bp:
	fk = m.G1
	if fk == 2 {
		goto bq
	}
	a8 = b4
br:
	fr = m.G1
	if fr == 0 {
		goto bs
	}
	au = a5
	av = a6
	z = b5
bt:
	ft = m.G1
	b6 = 0
	if base.B2i32(ft == b6)|base.B2i32(a8 == b6) != 0 {
		goto bu
	}
bv:
	fv = m.G1
	if fv == 0 {
		goto bw
	}
	a9 = au
bx:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(a8 == 1) != 0 {
		goto by
	}
	b7 = av
bz:
	fB = m.G1
	if fB == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fL = m.G1
	if fL == 1 {
		h = E
		i = F
		j = G
		k = e
		l = g
		o = Y
		n = 8
		goto a
	}
	bb = ca
	goto V
bo:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 16
	ff = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(at)))
	fh = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(at)+12))
	a5 = fg
	a6 = fh
	a7 = fi
	b5 = fj
	goto bp
p:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = b9
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = b8
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = z
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 16
	ca = 0
	goto o
bq:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	a8 = fq
	goto br
bs:
	fs = m.G0
	H = fs - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = a5
	au = H + 12
	av = H + 8
	z = H
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn5852(m, au, av)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		b8 = au
		b9 = 0
		goto p
	}
	goto bv
bw:
	fw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(z)+12))
	a9 = fx
	goto bx
by:
	ba = 1
	m.StepsLeft = b - 1
	fz = Fn8594(m, a9, a7, ba, z)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == ba {
		b8 = a9
		b9 = ba
		goto p
	}
	b7 = fz
	goto bz
bA:
	m.G0 = z + 16
	ca = b7
	goto o
X:
	cb = 0
	fO = m.G1
	if fO == 2 {
		goto bB
	}
	cc = cb
bC:
	fV = m.G1
	if fV == 2 {
		goto bD
	}
	cd = cb
bE:
	f2 = m.G1
	if f2 == 0 {
		goto bF
	}
	bf = cc
bG:
	f4 = m.G1
	ce = 0
	if base.B2i32(f4 == ce)|base.B2i32(cd == ce) != 0 {
		goto bH
	}
bI:
	f6 = m.G1
	if f6 == 0 {
		goto bJ
	}
bK:
	gh = m.G1
	if gh == 1 {
		h = bc
		i = bd
		j = be
		k = e
		l = g
		o = bo
		n = 9
		goto a
	}
	goto Y
bB:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	cc = fU
	goto bC
bL:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = cf
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	cg = 4
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + cg
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = bf
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + cg
	goto bK
bD:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	cd = f1
	goto bE
bF:
	f3 = *(*int32)(unsafe.Add(a, _consts[25]))
	bf = f3
	goto bG
bH:
	cf = 0
	m.StepsLeft = b - 1
	Fn3962(m, bf, 16949946, cf)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		goto bL
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ay = ax
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3289(m, I, A, ay, 0)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		h = I
		i = A
		j = ay
		k = U
		l = V
		o = Z
		n = 10
		goto a
	}
	goto ad
ae:
	gn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bg = gn
	goto af
ag:
	m.StepsLeft = b - 1
	gq = Fn3236(m, bg)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		h = bg
		i = A
		j = ay
		k = U
		l = V
		o = Z
		n = 11
		goto a
	}
	ch = gq
	goto ah
ai:
	m.G0 = K + 16
	m.StepsLeft = b
	return az
}
func Fn3517(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, ce, cf, cg, ch, ci, U, cj, ck, cl, cm, e, a5, a6, a7, cn int32
	var co, cp, cq, cr, cs, ct, s, cu, cv, a8, a9, ba, b, aw, z, cw int32
	var cx, ax, V, cy, n, bb, cz, cA, bc, bd, cB, W, cC, X, cD, be int32
	var bf, ay, A, cE, bg, Y, cF, cG, cH, cI, cJ, B, cK, cL, cM, cN int32
	var cO, t, Z, bh, bi, bj, cP, cQ, cR, cS, cT, cU, cV, az, cW, cX int32
	var p, bk, C, aa, ab, cY, bl, cZ, c0, D, c1, aA, c2, aB, ac, c3 int32
	var c4, bm, ad, bn, c5, aC, c6, c7, aD, c8, bo, bp, bq, c9, br, bs int32
	var bt, da, db, dc, dd, de, df, E, dg, dh, di, bu, dj, ae, dk, dl int32
	var F, bv, dm, aE, u, aF, dn, bw, bx, f, q, do, af, dp, by, bz int32
	var bA, aG, aH, dq, aI, dr, ds, dt, du, dv, v, dw, dx, dy, dz, dA int32
	var dB, ag, ah, aJ, ai, aK, bB, dC, G, dD, dE, dF, dG, dH, dI, dJ int32
	var aL, dK, bC, aM, dL, dM, i, dN, dO, bD, H, dP, aN, aO, bE, dQ int32
	var aP, bF, dR, bG, dS, dT, bH, bI, bJ, bK, dU, dV, dW, dX, dY, dZ int32
	var w, d0, d1, d2, bL, bM, d3, bN, d, bO, d4, I, d5, d6, aj, d7 int32
	var o, d8, aQ, bP, bQ, bR, d9, bS, J, ea, eb, aR, K, ec, ak, ed int32
	var ee, ef, eg, eh, L, ei, ej, ek, el, em, x, al, bT, bU, bV, en int32
	var eo, ep, eq, er, es, et, aS, eu, ev, r, bW, N, am, an, ew, bX int32
	var ex, ey, O, ez, aT, eA, aU, ao, eB, eC, bY, ap, bZ, eD, aV, eE int32
	var eF, aW, eG, b0, b1, b2, eH, b3, b4, b5, eI, eJ, eK, eL, eM, eN int32
	var P, eO, eP, eQ, b6, eR, aq, eS, b7, aX, aY, eT, aZ, b8, k, l int32
	var eU, eV, ar, eW, eX, eY, g, h, j, eZ, e0, a0, e1, a1, e2, e3 int32
	var e4, e5, e6, as, e7, e8, e9, fa, at, a2, a3, a4, fb, fc, fd, fe int32
	var ff, fg, fh, fi, b9, ca, fj, fk, cb, fl, fm, fn, fo, fp, fq, fr int32
	var au, fs, ft, fu, cc, fv, cd, fw, Q, R, S, T, fx, fy, fz, fA int32
	var fB, fC, av, fD, fE, fF int32
	var fG, fH, fI float64
	y = 0
	ce = m.G1
	if ce == 2 {
		goto y
	}
	e = l0
	a5 = y
	a6 = y
	a7 = y
z:
	cn = m.G1
	if cn == 2 {
		goto A
	}
	s = y
B:
	cu = m.G1
	if cu == 0 {
		goto C
	}
	b = a5
	aw = a6
	z = a7
D:
	cw = m.G1
	if cw == 0 {
		goto E
	}
	V = aw
F:
	cy = m.G1
	if cy == 0 {
		goto G
	}
	n = V
	bb = y
H:
	cz = m.G1
	if cz == 0 {
		goto I
	}
	A = n
J:
	cE = m.G1
	bg = 0
	if base.B2i32(cE == bg)|base.B2i32(s == bg) != 0 {
		goto K
	}
	ae = b
L:
	dk = m.G1
	if dk == 0 {
		goto M
	}
	F = ae
	bv = A
N:
	dm = m.G1
	if dm == 0 {
		goto O
	}
	u = F
	aF = bv
h:
	dn = m.G1
	if dn == 0 {
		goto P
	}
	bx = aF
Q:
	f = u
	q = bx
c:
	do = m.G1
	if do != 0 {
		goto R
	}
	af = base.B2i32(f == 0)
S:
	dp = m.G1
	if dp == 0 {
		goto T
	}
	aH = af
U:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(s == 1) != 0 {
		goto V
	}
	bN = f
W:
	d = bN
	bO = aH
X:
	d4 = m.G1
	if d4 != 0 {
		goto Y
	}
	I = base.B2i32(d == 2)
Z:
	d5 = m.G1
	if d5 == 0 {
		goto aa
	}
	aj = I
ab:
	d7 = m.G1
	if d7 == 0 {
		goto ac
	}
	K = aj
ad:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(s == 2) != 0 {
		goto ae
	}
	aq = d
af:
	eS = m.G1
	if eS == 0 {
		goto ag
	}
	aX = aq
	aY = K
ah:
	eT = m.G1
	if eT == 0 {
		goto ai
	}
	b8 = aX
aj:
	k = b8
	l = aY
b:
	eU = m.G1
	if eU == 0 {
		goto ak
	}
	ar = e
al:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(s == 3) != 0 {
		goto am
	}
an:
	eY = m.G1
	if eY == 0 {
		goto ao
	}
	g = ar
	h = k
	j = l
a:
	eZ = m.G1
	if eZ == 0 {
		goto ap
	}
	a0 = g
aq:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(s == 4) != 0 {
		goto ar
	}
	cd = h
as:
	fw = m.G1
	if fw == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(U)))
	ck = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	e = cj
	a5 = ck
	a6 = cl
	a7 = cm
	goto z
d:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = T
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(av))) = Q
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = z
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 16
	m.StepsLeft = c
	return 0
A:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	s = ct
	goto B
C:
	cv = m.G0
	a8 = 16
	a9 = cv - a8
	m.G0 = a9
	ba = *(*int32)(unsafe.Add(a, uint32(e+a8)))
	b = ba
	aw = base.B2i32(ba == 0)
	z = a9
	goto D
E:
	if aw != 0 {
		goto g
	}
	if b&3 != 0 {
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)))
	if cx&31 != 4 {
		goto g
	}
	fG = *(*float64)(unsafe.Add(a, uint32(b+12)))
	ax = base.F64_ne(fG, float64(0))
	if ax != 0 {
		f = b
		q = ax
		goto c
	}
	g = e
	h = b
	j = ax
	goto a
g:
	V = b & 1
	goto F
G:
	if V != 0 {
		u = b
		aF = V
		goto h
	}
	n = b & 2
	bb = base.B2i32(b == 0)
	goto H
I:
	if bb != 0 {
		goto i
	}
	if n != 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)))
	switch cA&31 - 4 {
	case 0:
		F = b
		bv = n
		goto N
	default:
	case 6:
		u = b
		aF = n
		goto h
	case 11:
		goto au
	}
i:
	cB = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if cB&32 != 0 {
		ay = n
		goto j
	}
	W = 0
	cC = base.B2i32(base.B2i32(n == W) == base.B2i32(b == W))
	if base.B2i32(n == W) == base.B2i32(b == W) {
		f = b
		q = cC
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cD = *(*int32)(unsafe.Add(a, _consts[5]))
	if X == cD {
		ay = X
		goto j
	}
	be = *(*int32)(unsafe.Add(a, _consts[31]))
	bf = base.B2i32(be == X)
	if be == X {
		f = b
		q = bf
		goto c
	}
	ay = bf
j:
	A = ay
	goto J
au:
	bc = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bd = base.B2i32(bc != 1)
	if bc != 1 {
		f = b
		q = bd
		goto c
	}
	g = e
	h = b
	j = bd
	goto a
K:
	Y = 0
	cF = m.G1
	if cF == 2 {
		goto av
	}
	t = b
	Z = 1
	bh = Y
	bi = Y
	bj = Y
aw:
	cP = m.G1
	if cP == 2 {
		goto ax
	}
	az = Y
ay:
	cW = m.G1
	if cW == 0 {
		goto az
	}
	C = bh
	aa = bi
	ab = bj
aA:
	cY = m.G1
	bl = 0
	if base.B2i32(cY == bl)|base.B2i32(az == bl) != 0 {
		goto aB
	}
	D = aa
aC:
	c1 = m.G1
	if c1 != 0 {
		goto aD
	}
	aA = base.B2i32(D == 0)
aE:
	c2 = m.G1
	if c2 == 0 {
		goto aF
	}
	bn = D
aG:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(az == 1) != 0 {
		goto aH
	}
	aD = t
aI:
	c8 = m.G1
	if c8 != 0 {
		goto aJ
	}
	if aD&-3 != 0 {
		goto aK
	}
	bo = 0
aL:
	bp = bo
aM:
	bq = bp
aN:
	c9 = m.G1
	if c9 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dj = m.G1
	if dj == 1 {
		Q = e
		R = b
		S = A
		T = 0
		goto d
	}
	ae = bu
	goto L
av:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 20
	cJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	cL = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(B)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	t = cK
	Z = cO
	bh = cL
	bi = cM
	bj = cN
	goto aw
l:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bt
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(E))) = t
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = bs
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 20
	bu = 0
	goto k
ax:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	az = cV
	goto ay
az:
	cX = m.G0
	p = cX - 32
	m.G0 = p
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = bk
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 303130
	C = p
	aa = bk
	ab = p + 8
	goto aA
aB:
	m.StepsLeft = c - 1
	cZ = Fn8593(m, aa, t, 140, ab)
	a = m.M
	c = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		br = aa
		bs = ab
		bt = 0
		goto l
	}
	D = cZ
	goto aC
aD:
	aA = ab
	goto aE
aF:
	if aA != 0 {
		ad = D
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if aB == 0 {
		ad = aB
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if c3&15 != 1 {
		ad = ac
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if c4 != 3383 {
		ad = ac
		goto e
	}
	if t == Z {
		goto aP
	}
	bm = 0
aQ:
	bq = bm
	goto aN
e:
	*(*int32)(unsafe.Add(a, uint32(C))) = Z
	bn = ad
	goto aG
aP:
	bm = 6
	goto aQ
aH:
	aC = 1
	m.StepsLeft = c - 1
	c6 = Fn8594(m, t, 140, aC, C)
	a = m.M
	c = m.StepsLeft
	c7 = m.G1
	if c7 == aC {
		br = bn
		bs = aA
		bt = aC
		goto l
	}
	aD = c6
	goto aI
aJ:
	bp = aD
	goto aM
aK:
	bo = 6
	goto aL
aO:
	m.G0 = C + 32
	bu = bq
	goto k
M:
	if ae != 0 {
		g = e
		h = ae
		j = A
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e+16)))
	f = dl
	q = A
	goto c
O:
	fH = *(*float64)(unsafe.Add(a, uint32(F+12)))
	aE = base.F64_eq(fH, float64(0))
	if aE != 0 {
		g = e
		h = F
		j = aE
		goto a
	}
	f = F
	q = aE
	goto c
P:
	bw = base.B2i32(u == 1)
	if u == 1 {
		g = e
		h = u
		j = bw
		goto a
	}
	bx = bw
	goto Q
R:
	af = q
	goto S
T:
	if af != 0 {
		aG = af
		goto m
	}
	by = f & 3
	if by != 0 {
		aG = by
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	bA = base.B2i32(bz&31 == 15)
	if bz&31 == 15 {
		d = f
		bO = bA
		goto X
	}
	aG = bA
m:
	aH = aG
	goto U
V:
	aI = 0
	dr = m.G1
	if dr == 2 {
		goto aR
	}
	ag = f
	ah = 15
	aJ = 16851414
	ai = 3521
	aK = aI
	bB = aI
aS:
	dC = m.G1
	if dC != 0 {
		goto aT
	}
	G = 2
aU:
	dD = m.G1
	if dD == 2 {
		goto aV
	}
	aL = aI
aW:
	dK = m.G1
	bC = 0
	if base.B2i32(dK == bC)|base.B2i32(aL == bC) != 0 {
		goto aX
	}
	i = aK
aY:
	dN = m.G1
	if dN == 0 {
		goto aZ
	}
	aP = ah
	bF = G
a0:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(aL == 1) != 0 {
		goto a1
	}
a2:
	dT = m.G1
	if dT == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bM = 1
	d3 = m.G1
	if d3 == bM {
		Q = e
		R = f
		S = aH
		T = bM
		goto d
	}
	bN = bL
	goto W
o:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = bK
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ag
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = bI
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 24
	bL = 0
	goto n
aR:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 24
	dv = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(v)))
	dx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(v)+20))
	ag = dw
	ah = dx
	aJ = dy
	ai = dz
	aK = dA
	bB = dB
	goto aS
aT:
	G = bB
	goto aU
aV:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	aL = dJ
	goto aW
aX:
	aM = 0
	m.StepsLeft = c - 1
	dL = Fn8731(m, ag, ai, aM, aM)
	a = m.M
	c = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		bH = ah
		bI = G
		bJ = aK
		bK = aM
		goto o
	}
	i = dL
	goto aY
aZ:
	switch i - 2 {
	case 0, 8:
		bE = G
		goto a4
	default:
	}
	if i == 0 {
		goto p
	}
	if i&3 != 0 {
		goto p
	}
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	aN = G
	aO = dO & 31
q:
	if aO != ah {
		goto a5
	}
	bE = i
a4:
	bL = bE
	goto n
a5:
	m.StepsLeft = c - 1
	dQ = Fn7916(m, ai)
	a = m.M
	c = m.StepsLeft
	aP = dQ
	bF = aN
	goto a0
p:
	bD = 1
	H = base.I32_rotl(i, int32(31))
	if base.B2i32(uint32(H) <= 5)&(int32(base.Ui32(int32(43))>>(uint(H)%32))&bD) == 0 {
		aN = H
		aO = i&bD | 20
		goto q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[32])))
	aN = H
	aO = dP
	goto q
a1:
	m.StepsLeft = c - 1
	Fn4009(m, ag, aJ, aP, i)
	a = m.M
	c = m.StepsLeft
	bG = 1
	dS = m.G1
	if dS == bG {
		bH = aP
		bI = bF
		bJ = i
		bK = bG
		goto o
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	I = bO
	goto Z
aa:
	if I != 0 {
		k = d
		l = I
		goto b
	}
	if d == 0 {
		goto r
	}
	if d&3 != 0 {
		goto r
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d6&31 == 4 {
		k = d
		l = I
		goto b
	}
r:
	aj = d & 1
	goto ab
ac:
	if aj != 0 {
		aQ = aj
		goto s
	}
	o = d & 2
	if d == 0 {
		goto t
	}
	if o != 0 {
		goto t
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d)))
	switch d8&31 - 4 {
	case 0:
		aX = d
		aY = o
		goto ah
	default:
	case 6:
		aQ = o
		goto s
	case 11:
		goto a6
	}
t:
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if d9&32 != 0 {
		aR = o
		goto u
	}
	bS = 0
	if base.B2i32(o == bS) == base.B2i32(d == bS) {
		k = d
		l = o
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ea = *(*int32)(unsafe.Add(a, _consts[5]))
	if J == ea {
		aR = J
		goto u
	}
	eb = *(*int32)(unsafe.Add(a, _consts[31]))
	if eb == J {
		k = d
		l = J
		goto b
	}
	aR = J
u:
	K = aR
	goto ad
a6:
	bQ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bR = base.B2i32(bQ != 1)
	if bQ != 1 {
		k = bR
		l = o
		goto b
	}
	g = e
	h = bR
	j = o
	goto a
s:
	bP = base.B2i32(d != 1)
	if d != 1 {
		k = bP
		l = aQ
		goto b
	}
	g = e
	h = bP
	j = aQ
	goto a
ae:
	ak = 0
	ed = m.G1
	if ed == 2 {
		goto a7
	}
	x = d
	al = 1
	bT = ak
	bU = ak
	bV = ak
a8:
	en = m.G1
	if en == 2 {
		goto a9
	}
	aS = ak
ba:
	eu = m.G1
	if eu == 0 {
		goto bb
	}
	N = bT
	am = bU
	an = bV
bc:
	ew = m.G1
	bX = 0
	if base.B2i32(ew == bX)|base.B2i32(aS == bX) != 0 {
		goto bd
	}
	O = am
be:
	ez = m.G1
	if ez != 0 {
		goto bf
	}
	aT = base.B2i32(O == 0)
bg:
	eA = m.G1
	if eA == 0 {
		goto bh
	}
	bZ = O
bi:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(aS == 1) != 0 {
		goto bj
	}
	aW = x
bk:
	eG = m.G1
	if eG != 0 {
		goto bl
	}
	if aW&-3 != 0 {
		goto bm
	}
	b0 = 0
bn:
	b1 = b0
bo:
	b2 = b1
bp:
	eH = m.G1
	if eH == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	eR = m.G1
	if eR == 1 {
		Q = e
		R = d
		S = K
		T = 2
		goto d
	}
	aq = b6
	goto af
a7:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 20
	eh = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(L)))
	ej = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(L)+12))
	el = *(*int32)(unsafe.Add(a, uint32(L)+16))
	em = *(*int32)(unsafe.Add(a, uint32(L)+4))
	x = ei
	al = em
	bT = ej
	bU = ek
	bV = el
	goto a8
w:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = b5
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(P))) = x
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = b4
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 20
	b6 = 0
	goto v
a9:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	aS = et
	goto ba
bb:
	ev = m.G0
	r = ev - 32
	m.G0 = r
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = bW
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 303130
	N = r
	am = bW
	an = r + 8
	goto bc
bd:
	m.StepsLeft = c - 1
	ex = Fn8593(m, am, x, 140, an)
	a = m.M
	c = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		b3 = am
		b4 = an
		b5 = 0
		goto w
	}
	O = ex
	goto be
bf:
	aT = an
	goto bg
bh:
	if aT != 0 {
		ap = O
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if aU == 0 {
		ap = aU
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if eB&15 != 1 {
		ap = ao
		goto f
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	if eC != 3383 {
		ap = ao
		goto f
	}
	if x == al {
		goto br
	}
	bY = 0
bs:
	b2 = bY
	goto bp
f:
	*(*int32)(unsafe.Add(a, uint32(N))) = al
	bZ = ap
	goto bi
br:
	bY = 6
	goto bs
bj:
	aV = 1
	m.StepsLeft = c - 1
	eE = Fn8594(m, x, 140, aV, N)
	a = m.M
	c = m.StepsLeft
	eF = m.G1
	if eF == aV {
		b3 = bZ
		b4 = aT
		b5 = aV
		goto w
	}
	aW = eE
	goto bk
bl:
	b1 = aW
	goto bo
bm:
	b0 = 6
	goto bn
bq:
	m.G0 = N + 32
	b6 = b2
	goto v
ag:
	b7 = base.B2i32(aq == 0)
	if aq == 0 {
		k = b7
		l = K
		goto b
	}
	g = e
	h = b7
	j = K
	goto a
ai:
	fI = *(*float64)(unsafe.Add(a, uint32(aX+12)))
	aZ = base.F64_eq(fI, float64(0))
	if aZ != 0 {
		g = e
		h = aZ
		j = aY
		goto a
	}
	b8 = aZ
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	eV = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = eV
	goto al
am:
	m.StepsLeft = c - 1
	Fn3962(m, ar, 16851390, z)
	a = m.M
	c = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		Q = ar
		R = k
		S = l
		T = 3
		goto d
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	e0 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	a0 = e0
	goto aq
ar:
	a1 = 0
	e2 = m.G1
	if e2 == 2 {
		goto bt
	}
	at = a0
	a2 = 3521
	a3 = a1
	a4 = a1
bu:
	fb = m.G1
	fc = m.G1
	if fc == 2 {
		goto bv
	}
	b9 = a1
bw:
	if base.B2i32(fb == 0)|base.B2i32(b9 == 0) != 0 {
		goto bx
	}
	cb = at
by:
	fl = m.G1
	if fl == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fv = m.G1
	if fv == 1 {
		Q = a0
		R = h
		S = j
		T = 4
		goto d
	}
	cd = cc
	goto as
bt:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 16
	e6 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(as)))
	e8 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = e7
	a2 = e8
	a3 = e9
	a4 = fa
	goto bu
bA:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = 0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a4
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 16
	cc = 0
	goto x
bv:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	b9 = fi
	goto bw
bx:
	ca = 1
	m.StepsLeft = c - 1
	fj = Fn8618(m, at, a2, a3, a4, ca)
	a = m.M
	c = m.StepsLeft
	fk = m.G1
	if fk == ca {
		goto bA
	}
	cb = fj
	goto by
bz:
	cc = cb
	goto x
at:
	m.G0 = z + 16
	m.StepsLeft = c
	return cd
}
func Fn3569(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aP, aQ, aR, aS, aT, q, aU, aV, aW, aX, aY, aZ, d, c, ae int32
	var af, v, ag, a0, a1, a2, a3, a4, a5, a6, e, a7, a8, ah, a9, ai int32
	var aj, D, S, r, ba, bb, w, x, bc, ak, bd, al, be, bf, T, bg int32
	var E, bh, bi, bj, bk, bl, bm, am, bn, bo, F, U, bp, bq, br, bs int32
	var bt, bu, bv, bw, an, bx, by, ao, bz, bA, bB, bC, bD, bE, bF, ap int32
	var bG, bH, bI, aq, ar, bJ, f, bK, V, as, at, W, X, bL, bM, bN int32
	var au, G, n, H, bO, bP, av, aw, Y, I, bQ, bR, y, z, bS, ax int32
	var bT, bU, bV, Z, bW, J, bX, bY, bZ, b0, b1, b2, ay, b3, b4, K int32
	var aa, b5, b6, b7, b8, b9, ca, cb, cc, az, cd, ce, aA, cf, cg, ch int32
	var ci, cj, ck, cl, aB, cm, cn, co, aC, cp, o, cq, aD, aE, ab, cr int32
	var cs, ct, aF, p, A, cu, cv, cw, L, cx, cy, N, B, cz, cA, cB int32
	var O, cC, aG, cD, cE, C, cF, cG, aH, P, Q, ac, cH, cI, cJ, R int32
	var cK, aI, cL, cM, s, aJ, aK, cN, cO, aL, aM, aN, ad, cP, cQ, cR int32
	var aO, cS, g, h, i, j, k, l, cT, cU, cV, cW, cX, cY, t, cZ int32
	var c0, c1 int32
	u = 0
	aP = m.G1
	if aP == 2 {
		goto h
	}
	d = l0
	c = l1
	ae = u
	af = u
	v = u
	ag = u
i:
	a0 = m.G1
	if a0 == 2 {
		goto j
	}
	e = u
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	D = ae
	S = af
	r = ag
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	w = D
	x = S
o:
	bc = m.G1
	if w != 0 {
		goto p
	}
	ak = 1
q:
	if ak != 0 {
		goto r
	}
	E = w
s:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	f = E
u:
	bK = m.G1
	if bK == 0 {
		goto v
	}
	W = x
	X = v
w:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	au = W
y:
	G = f
	n = au
	H = X
b:
	bO = m.G1
	if bO == 0 {
		goto z
	}
	Y = G
	I = H
A:
	bQ = m.G1
	if bQ == 0 {
		goto B
	}
	y = Y
	z = I
C:
	bS = m.G1
	if z != 0 {
		goto D
	}
	ax = 1
E:
	if ax != 0 {
		goto F
	}
	J = z
G:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	o = J
I:
	cq = m.G1
	if cq == 0 {
		goto J
	}
	ab = y
K:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	aF = ab
M:
	p = aF
	A = o
c:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 6) != 0 {
		goto N
	}
	L = n
O:
	cx = m.G1
	if cx == 0 {
		goto P
	}
	N = L
	B = A
Q:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 7) != 0 {
		goto R
	}
	O = d
S:
	cC = m.G1
	if cC == 0 {
		goto T
	}
	P = O
	Q = p
	ac = N
U:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 8) != 0 {
		goto V
	}
	R = c
W:
	cK = m.G1
	if cK == 0 {
		goto X
	}
	aM = P
	aN = R
	ad = ac
Y:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(e == 9) != 0 {
		goto Z
	}
aa:
	cR = m.G1
	if cR == 0 {
		goto ab
	}
	aO = ad
ac:
	cS = m.G1
	if cS == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 24
	aT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = aU
	c = aZ
	ae = aV
	af = aW
	v = aX
	ag = aY
	goto i
a:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = l
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = r
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 24
	m.StepsLeft = b
	return 0
j:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	e = a6
	goto k
l:
	a8 = m.G0
	ah = a8 - 16
	m.G0 = ah
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = 127
	aj = int32(uint32(a9)>>22) & ai
	D = base.B2i32(aj != ai)
	S = aj
	r = ah
	goto m
n:
	if D != 0 {
		G = D
		n = S
		H = v
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, _consts[34]))
	w = bb
	x = 0
	goto o
p:
	ak = bc
	goto q
r:
	bd = m.G1
	al = 0
	if base.B2i32(bd == al)|base.B2i32(e == al) != 0 {
		goto ae
	}
	T = w
af:
	bg = m.G1
	if bg == 0 {
		goto ag
	}
ah:
	E = T
	goto s
ae:
	m.StepsLeft = b - 1
	be = Fn7908(m, 16861671, 8)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		g = d
		h = c
		i = w
		j = x
		k = v
		l = 0
		goto a
	}
	T = be
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[34])) = T
	goto ah
t:
	bi = m.G1
	if bi == 2 {
		goto ai
	}
	F = d
	U = E
aj:
	bp = m.G1
	bq = m.G1
	if bq == 2 {
		goto ak
	}
	an = 0
al:
	if base.B2i32(bp == 0)|base.B2i32(an == 0) != 0 {
		goto am
	}
	ao = F
an:
	bz = m.G1
	if bz == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = 1
	bJ = m.G1
	if bJ == ar {
		g = d
		h = c
		i = E
		j = x
		k = v
		l = ar
		goto a
	}
	f = aq
	goto u
ai:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 8
	bm = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(am)))
	bo = *(*int32)(unsafe.Add(a, uint32(am)+4))
	F = bn
	U = bo
	goto aj
ap:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = F
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = U
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	aq = 0
	goto d
ak:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	an = bw
	goto al
am:
	m.StepsLeft = b - 1
	bx = Fn8454(m, F, U, 2)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto ap
	}
	ao = bx
	goto an
ao:
	aq = ao
	goto d
v:
	V = base.B2i32(f == 2)
	if f == 2 {
		G = f
		n = x
		H = V
		goto b
	}
	as = 0
	at = base.B2i32(f&1 == as)
	if at != as {
		W = at
		X = V
		goto w
	}
	G = f
	n = f >> 1
	H = V
	goto b
x:
	m.StepsLeft = b - 1
	bM = Fn5870(m, f)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		g = d
		h = c
		i = f
		j = W
		k = X
		l = 2
		goto a
	}
	au = bM
	goto y
z:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	av = 127
	aw = int32(uint32(bP)>>22) & av
	Y = aw
	I = base.B2i32(aw != av)
	goto A
B:
	if I != 0 {
		p = Y
		A = I
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, _consts[34]))
	y = 0
	z = bR
	goto C
D:
	ax = bS
	goto E
F:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 3) != 0 {
		goto aq
	}
	Z = z
ar:
	bW = m.G1
	if bW == 0 {
		goto as
	}
at:
	J = Z
	goto G
aq:
	m.StepsLeft = b - 1
	bU = Fn7908(m, 16861671, 8)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = d
		h = c
		i = y
		j = n
		k = z
		l = 3
		goto a
	}
	Z = bU
	goto ar
as:
	*(*int32)(unsafe.Add(a, _consts[34])) = Z
	goto at
H:
	bY = m.G1
	if bY == 2 {
		goto au
	}
	K = c
	aa = J
av:
	b5 = m.G1
	b6 = m.G1
	if b6 == 2 {
		goto aw
	}
	az = 0
ax:
	if base.B2i32(b5 == 0)|base.B2i32(az == 0) != 0 {
		goto ay
	}
	aA = K
az:
	cf = m.G1
	if cf == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cp = m.G1
	if cp == 1 {
		g = d
		h = c
		i = y
		j = n
		k = J
		l = 4
		goto a
	}
	o = aC
	goto I
au:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 8
	b2 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	b4 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	K = b3
	aa = b4
	goto av
aB:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = K
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = aa
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 8
	aC = 0
	goto e
aw:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	az = cc
	goto ax
ay:
	m.StepsLeft = b - 1
	cd = Fn8454(m, K, aa, 2)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto aB
	}
	aA = cd
	goto az
aA:
	aC = aA
	goto e
J:
	if o == 2 {
		p = y
		A = o
		goto c
	}
	aD = 0
	aE = base.B2i32(o&1 == aD)
	if aE != aD {
		ab = aE
		goto K
	}
	p = o >> 1
	A = o
	goto c
L:
	m.StepsLeft = b - 1
	cs = Fn5870(m, o)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		g = d
		h = c
		i = ab
		j = n
		k = o
		l = 5
		goto a
	}
	aF = cs
	goto M
N:
	m.StepsLeft = b - 1
	cv = Fn3570(m, d, c, n, p)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		g = d
		h = c
		i = p
		j = n
		k = A
		l = 6
		goto a
	}
	L = cv
	goto O
P:
	if L != 0 {
		aO = L
		goto ac
	}
	cy = *(*int32)(unsafe.Add(a, _consts[33]))
	N = 0
	B = cy
	goto Q
R:
	m.StepsLeft = b - 1
	cA = Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		g = d
		h = c
		i = p
		j = N
		k = B
		l = 7
		goto a
	}
	O = cA
	goto S
T:
	if O < 0 {
		C = N
		goto f
	}
	aG = O & 16777215
	cD = *(*int32)(unsafe.Add(a, _consts[35]))
	if cD <= aG {
		C = 0
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aG<<4)+uint32(_consts[36])))
	C = cE
f:
	cF = *(*int32)(unsafe.Add(a, _consts[37]))
	if cF != C {
		goto aC
	}
	aH = 16968782
aD:
	P = 0
	Q = aH
	ac = C
	goto U
aC:
	cG = *(*int32)(unsafe.Add(a, uint32(C+4)))
	aH = cG
	goto aD
V:
	m.StepsLeft = b - 1
	cI = Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		g = P
		h = c
		i = Q
		j = ac
		k = B
		l = 8
		goto a
	}
	R = cI
	goto W
X:
	if R < 0 {
		s = P
		goto g
	}
	aI = R & 16777215
	cL = *(*int32)(unsafe.Add(a, _consts[35]))
	if cL <= aI {
		s = 0
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aI<<4)+uint32(_consts[36])))
	s = cM
g:
	aJ = 16968782
	aK = *(*int32)(unsafe.Add(a, _consts[37]))
	cN = base.B2i32(aK == s)
	if aK == s {
		goto aE
	}
	cO = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aL = cO
aF:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	aM = s
	aN = aJ
	ad = cN
	goto Y
aE:
	aL = aJ
	goto aF
Z:
	m.StepsLeft = b - 1
	Fn3962(m, B, 16814461, r)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		g = aM
		h = aN
		i = Q
		j = ad
		k = B
		l = 9
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.G0 = r + 16
	m.StepsLeft = b
	return aO
}
func Fn4084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bk, bl, bm, bn, bo, p, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, O, v, d, x, e, y, z, aD, aE, A, r, bA, bB, bC int32
	var bD, bE, bF, bG, f, bH, bI, aF, bJ, P, w, bK, aG, bL, bM, bN int32
	var bO, bP, aH, bQ, bR, Q, ah, bS, bT, bU, bV, bW, bX, bY, bZ, aI int32
	var b0, b1, aJ, b2, b3, b4, b5, b6, b7, b8, aK, b9, ca, cb, aL, cc int32
	var c, cd, ai, ce, cf, R, cg, ch, aM, ci, aj, cj, ck, I, cl, aN int32
	var cm, ak, cn, co, cp, cq, cr, aO, cs, ct, aP, al, cu, cv, cw, cx int32
	var cy, cz, cA, am, cB, cC, S, cD, aQ, cE, cF, s, cG, cH, an, cI int32
	var cJ, aR, cK, cL, cM, aS, aT, aU, cN, cO, cP, cQ, cR, cS, aV, cT int32
	var cU, cV, aW, cW, B, cX, C, cY, cZ, c0, c1, c2, c3, aX, c4, c5 int32
	var T, ao, c6, c7, c8, c9, da, db, dc, dd, aY, aZ, de, df, a0, dg int32
	var a1, dh, di, dj, dk, dl, dm, a2, dn, do, dp, a3, dq, D, dr, a4 int32
	var ds, dt, du, a5, dv, a6, U, a7, ap, dw, dx, dy, o, dz, aq, dA int32
	var dB, dC, dD, dE, V, dF, dG, dH, dI, E, W, a8, a9, dJ, dK, dL int32
	var dM, dN, dO, dP, X, dQ, dR, ar, dS, J, F, Y, dT, ba, dU, bb int32
	var as, dV, dW, at, dX, bc, dY, Z, dZ, aa, d0, d1, bd, t, d2, au int32
	var av, d3, d4, be, bf, d5, aw, ax, d6, d7, d8, bg, ay, d9, az, aA int32
	var aB, aC, ea, eb, ec, ed, ee, ef, ab, eg, eh, ei, bh, ej, u, ek int32
	var el, G, bi, em, en, eo, ep, ac, eq, bj, er, es, et, ad, ae, eu int32
	var ev, ew, K, L, ex, ey, af, N, ez, eA, eB, eC, ag, eD, eE, eF int32
	var eG, eH, g, h, i, j, k, l, n, eI, eJ, eK, eL, eM, eN, q int32
	var eO, eP, eQ int32
	_ = cJ
	H = 0
	bk = m.G1
	if bk == 2 {
		goto n
	}
	O = l0
	v = l1
	d = l2
	x = l3
	e = l4
	y = l5
	z = l6
	aD = H
	aE = H
	A = H
	r = H
o:
	bA = m.G1
	if bA == 2 {
		goto p
	}
	f = H
q:
	bH = m.G1
	if bH == 0 {
		goto r
	}
	P = aD
	w = aE
s:
	bK = m.G1
	aG = 0
	if base.B2i32(bK == aG)|base.B2i32(f == aG) != 0 {
		goto t
	}
	c = O
u:
	cd = m.G1
	if cd != 0 {
		goto v
	}
	ai = base.B2i32(c == 2)
w:
	ce = m.G1
	if ce == 0 {
		goto x
	}
	R = ai
y:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	aj = R
A:
	cj = m.G1
	if cj == 0 {
		goto B
	}
	I = aj
C:
	cl = m.G1
	if I != 0 {
		goto D
	}
	aN = 1
E:
	if aN != 0 {
		goto F
	}
	C = I
G:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	D = A
I:
	dr = m.G1
	if D != 0 {
		goto J
	}
	a4 = 1
K:
	if a4 == 0 {
		goto b
	}
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	a5 = C
M:
	dv = m.G1
	if dv == 0 {
		goto N
	}
	ap = a5
O:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
	o = ap
Q:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 6) != 0 {
		goto R
	}
	u = D
S:
	ek = m.G1
	el = m.G1
	if el != 0 {
		goto T
	}
	G = base.B2i32(e == 0)
U:
	if G != 0 {
		goto V
	}
	bi = 1
W:
	if bi != 0 {
		goto X
	}
	K = c
	L = d
Y:
	ex = m.G1
	if ex == 0 {
		goto Z
	}
	af = e
	N = G
aa:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(f == 10) != 0 {
		goto ab
	}
ac:
	eB = m.G1
	if eB == 0 {
		goto ad
	}
	ag = af
ae:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(f == 11) != 0 {
		goto af
	}
ag:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 12) != 0 {
		goto ah
	}
b:
	eH = m.G1
	if eH == 0 {
		goto ai
	}
aj:
	m.StepsLeft = b
	return
n:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 44
	bo = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	br = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(p)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+32))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+36))
	by = *(*int32)(unsafe.Add(a, uint32(p)+40))
	bz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	O = bp
	v = bz
	d = bq
	x = br
	e = bs
	y = bt
	z = bu
	aD = bv
	aE = bw
	A = bx
	r = by
	goto o
a:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = n
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = l
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 44
	m.StepsLeft = b
	return
p:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	f = bG
	goto q
r:
	bI = m.G0
	aF = bI - 16
	m.G0 = aF
	bJ = *(*int32)(unsafe.Add(a, _consts[38]))
	P = bJ
	w = aF
	goto s
t:
	bL = m.G1
	if bL == 2 {
		goto ak
	}
	Q = O
	ah = P
al:
	bS = m.G1
	bT = m.G1
	if bT == 2 {
		goto am
	}
	aI = 0
an:
	if base.B2i32(bS == 0)|base.B2i32(aI == 0) != 0 {
		goto ao
	}
	aJ = Q
ap:
	b2 = m.G1
	if b2 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cc = m.G1
	if cc == 1 {
		g = O
		h = d
		i = e
		j = P
		k = A
		l = r
		n = 0
		goto a
	}
	c = aL
	goto u
ak:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	bR = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	Q = bQ
	ah = bR
	goto al
ar:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = Q
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ah
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 8
	aL = 0
	goto f
am:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aI = bZ
	goto an
ao:
	m.StepsLeft = b - 1
	b0 = Fn8454(m, Q, ah, 2)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto ar
	}
	aJ = b0
	goto ap
aq:
	aL = aJ
	goto f
v:
	ai = P
	goto w
x:
	if ai != 0 {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, _consts[39]))
	R = cf
	goto y
z:
	m.StepsLeft = b - 1
	ch = Fn6044(m, c, R)
	a = m.M
	b = m.StepsLeft
	aM = 1
	ci = m.G1
	if ci == aM {
		g = c
		h = d
		i = e
		j = R
		k = A
		l = r
		n = aM
		goto a
	}
	aj = ch
	goto A
B:
	if aj == 0 {
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(z)))
	I = ck
	goto C
D:
	aN = cl
	goto E
F:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 2) != 0 {
		goto as
	}
	B = I
at:
	cX = m.G1
	if cX == 0 {
		goto au
	}
av:
	C = B
	goto G
as:
	ak = 0
	cn = m.G1
	if cn == 2 {
		goto aw
	}
	aP = ak
	al = ak
ax:
	cu = m.G1
	if cu == 2 {
		goto ay
	}
	am = ak
az:
	cB = m.G1
	if cB == 0 {
		goto aA
	}
	S = aP
aB:
	cD = m.G1
	aQ = 0
	if base.B2i32(cD == aQ)|base.B2i32(am == aQ) != 0 {
		goto aC
	}
	s = S
aD:
	cG = m.G1
	if cG == 0 {
		goto aE
	}
	an = al
aF:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(am == 1) != 0 {
		goto aG
	}
aH:
	cL = m.G1
	if cL == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cW = m.G1
	if cW == 1 {
		g = c
		h = d
		i = e
		j = I
		k = A
		l = r
		n = 2
		goto a
	}
	B = aW
	goto at
aw:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 8
	cr = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(aO)))
	ct = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = cs
	al = ct
	goto ax
h:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aU
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aS
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aT
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 8
	aW = 0
	goto g
ay:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	am = cA
	goto az
aA:
	cC = *(*int32)(unsafe.Add(a, _consts[40]))
	S = cC
	goto aB
aC:
	m.StepsLeft = b - 1
	cE = Fn4432(m, S, 8, 40)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		aS = S
		aT = al
		aU = 0
		goto h
	}
	s = cE
	goto aD
aE:
	*(*int64)(unsafe.Add(a, uint32(s+12))) = 2
	cH = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = cH | 16777216
	an = s + 16
	goto aF
aG:
	m.StepsLeft = b - 1
	cJ = Fn7419(m, an, 17962032, 0)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cK = m.G1
	if cK == aR {
		aS = s
		aT = an
		aU = aR
		goto h
	}
	goto aH
aI:
	cM = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = cM | 32768
	m.StepsLeft = b - 1
	Fn4438(m)
	a = m.M
	b = m.StepsLeft
	aW = s
	goto g
au:
	if B == 0 {
		goto i
	}
	if B&3 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(z))) = B
	goto av
H:
	cZ = m.G1
	if cZ == 2 {
		goto aJ
	}
	T = C
	ao = c
aK:
	c6 = m.G1
	c7 = m.G1
	if c7 == 2 {
		goto aL
	}
	aY = 0
aM:
	if base.B2i32(c6 == 0)|base.B2i32(aY == 0) != 0 {
		goto aN
	}
	a0 = T
aO:
	dg = m.G1
	if dg == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dq = m.G1
	if dq == 1 {
		g = c
		h = d
		i = e
		j = C
		k = A
		l = r
		n = 3
		goto a
	}
	D = a3
	goto I
aJ:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 8
	c3 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	T = c4
	ao = c5
	goto aK
aQ:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = aZ
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = T
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ao
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 8
	a3 = 0
	goto j
aL:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aY = dd
	goto aM
aN:
	aZ = 0
	m.StepsLeft = b - 1
	de = Fn4728(m, T, ao, aZ)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto aQ
	}
	a0 = de
	goto aO
aP:
	if a0 != 0 {
		goto aR
	}
	a1 = 0
aS:
	a3 = a1
	goto j
aR:
	a1 = 6
	goto aS
J:
	a4 = dr
	goto K
L:
	m.StepsLeft = b - 1
	dt = Fn4744(m, C, c, 6)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		g = c
		h = d
		i = e
		j = C
		k = D
		l = r
		n = 4
		goto a
	}
	a5 = dt
	goto M
N:
	if c == 0 {
		goto k
	}
	if c&3 != 0 {
		goto k
	}
	U = c + 4
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = a7
	ap = a7
	goto O
k:
	switch c {
	case 0:
		U = 18731348
		goto c
	default:
	case 6:
		goto aT
	}
	if c&1 != 0 {
		goto aU
	}
	a6 = 18732892
aV:
	U = a6
	goto c
aT:
	U = 18731344
	goto c
aU:
	a6 = 18731276
	goto aV
P:
	m.StepsLeft = b - 1
	dx = Fn3995(m, c)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		g = c
		h = d
		i = e
		j = ap
		k = D
		l = r
		n = 5
		goto a
	}
	o = dx
	goto Q
R:
	aq = 0
	dA = m.G1
	if dA == 2 {
		goto aW
	}
	E = c
	W = d
	a8 = aq
	a9 = aq
aX:
	dJ = m.G1
	if dJ == 2 {
		goto aY
	}
	X = aq
aZ:
	dQ = m.G1
	if dQ == 0 {
		goto a0
	}
	J = W
	F = a8
	Y = a9
a1:
	dT = m.G1
	if J != 0 {
		goto a2
	}
	ba = 1
a3:
	if ba != 0 {
		goto a4
	}
	bc = J
a5:
	dY = m.G1
	if dY != 0 {
		goto a6
	}
	Z = Y + 12
a7:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(X == 1) != 0 {
		goto a8
	}
	bd = Z
a9:
	t = bd
ba:
	d2 = m.G1
	if d2 == 0 {
		goto bb
	}
	au = E
	av = F
bc:
	d3 = m.G1
	if d3 == 0 {
		goto bd
	}
	ax = au
be:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(X == 2) != 0 {
		goto bf
	}
	bg = ax
bg:
	ay = bg
l:
	d9 = m.G1
	if d9 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ej = m.G1
	if ej == 1 {
		g = c
		h = d
		i = e
		j = o
		k = D
		l = r
		n = 6
		goto a
	}
	u = bh
	goto S
aW:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 16
	dE = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(V)))
	dG = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(V)+4))
	E = dF
	W = dI
	a8 = dG
	a9 = dH
	goto aX
d:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = aC
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = az
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = Y
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 16
	bh = 0
	goto m
aY:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	X = dP
	goto aZ
a0:
	dR = m.G0
	ar = dR - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = W
	dS = *(*int32)(unsafe.Add(a, _consts[41]))
	J = base.B2i32(W != 2)
	F = dS
	Y = ar
	goto a1
a2:
	ba = dT
	goto a3
a4:
	dU = m.G1
	bb = 0
	if base.B2i32(dU == bb)|base.B2i32(X == bb) != 0 {
		goto bi
	}
	at = J
bj:
	dX = m.G1
	if dX == 0 {
		t = at
		goto ba
	}
	bc = at
	goto a5
bi:
	as = 0
	m.StepsLeft = b - 1
	dV = Fn8731(m, E, F, as, as)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		az = E
		aA = J
		aB = F
		aC = as
		goto d
	}
	at = dV
	goto bj
a6:
	Z = bc
	goto a7
a8:
	aa = 1
	m.StepsLeft = b - 1
	d0 = Fn8728(m, E, F, aa, Z, aa)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == aa {
		az = E
		aA = Z
		aB = F
		aC = aa
		goto d
	}
	bd = d0
	goto a9
bb:
	au = 2
	av = base.B2i32(t == 10)
	goto bc
bd:
	if av != 0 {
		ay = au
		goto l
	}
	d4 = base.B2i32(t == 0)
	if t == 0 {
		aw = d4
		goto e
	}
	be = t & 3
	if be != 0 {
		aw = be
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	d5 = base.B2i32(bf&31 != 5)
	if bf&31 != 5 {
		aw = d5
		goto e
	}
	ay = t
	goto l
e:
	ax = aw
	goto be
bf:
	m.StepsLeft = b - 1
	d7 = Fn7587(m, t)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		az = ax
		aA = t
		aB = av
		aC = 2
		goto d
	}
	bg = d7
	goto bg
bh:
	m.G0 = Y + 16
	bh = ay
	goto m
T:
	G = r
	goto U
V:
	bi = ek
	goto W
X:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(f == 7) != 0 {
		goto bk
	}
bl:
	eo = m.G1
	if eo == 0 {
		goto bm
	}
	ac = c
bn:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 8) != 0 {
		goto bo
	}
bp:
	es = m.G1
	if es == 0 {
		goto bq
	}
	ad = ac
	ae = d
br:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(f == 9) != 0 {
		goto bs
	}
bt:
	ew = m.G1
	if ew == 0 {
		goto b
	}
	K = ad
	L = ae
	goto Y
bk:
	m.StepsLeft = b - 1
	Fn4084(m, c, v, d, x, e, y, z)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		g = c
		h = d
		i = e
		j = o
		k = u
		l = G
		n = 7
		goto a
	}
	goto bl
bm:
	ep = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ac = ep
	goto bn
bo:
	bj = 1
	m.StepsLeft = b - 1
	Fn4085(m, ac, o, v, bj, y)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == bj {
		g = ac
		h = d
		i = e
		j = o
		k = u
		l = G
		n = 8
		goto a
	}
	goto bp
bq:
	et = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ad = et
	ae = base.B2i32(x&-3 != 0)
	goto br
bs:
	m.StepsLeft = b - 1
	Fn4086(m, ad, o, u, v, ae)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		g = ad
		h = ae
		i = e
		j = o
		k = u
		l = G
		n = 9
		goto a
	}
	goto bt
Z:
	ey = *(*int32)(unsafe.Add(a, uint32(w)+12))
	af = ey
	N = base.B2i32(x&-3 != 0)
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4086(m, af, o, u, v, N)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		g = K
		h = L
		i = af
		j = o
		k = u
		l = N
		n = 10
		goto a
	}
	goto ac
ad:
	eC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ag = eC
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4085(m, ag, o, v, 0, y)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		g = K
		h = L
		i = ag
		j = o
		k = u
		l = N
		n = 11
		goto a
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4084(m, K, v, L, x, 0, y, z)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		g = K
		h = L
		i = ag
		j = o
		k = u
		l = N
		n = 12
		goto a
	}
	goto b
ai:
	m.G0 = w + 16
	goto aj
}
func Fn4328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bO, da, db, dc, dd, de, a5, df, dg, dh, bP, l, ak, di, dj, dk int32
	var dl, dm, dn, do, d, dp, dq, al, c, bQ, dr, ds, dt, E, du, bR int32
	var dv, bS, dw, dx, a6, dy, F, dz, a7, dA, dB, dC, dD, dE, G, dF int32
	var dG, dH, dI, dJ, am, a8, a9, ba, bb, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, bT, bU, dS, dT, bV, dU, dV, dW, dX, dY, dZ, d0, H, d1, d2 int32
	var d3, bW, bX, d4, bc, d5, an, d6, bd, d7, d8, d9, ea, eb, bY, ec int32
	var ed, ao, bZ, ee, ef, eg, eh, ei, ej, ek, b0, el, b1, p, b2, em int32
	var en, eo, b3, ep, eq, be, er, b4, es, et, eu, ev, ew, ex, ey, b5 int32
	var ez, eA, eB, b6, eC, b7, eD, eE, eF, b8, b9, ap, g, eG, aq, eH int32
	var eI, eJ, eK, eL, ar, eM, eN, eO, eP, e, ca, cb, I, eQ, eR, eS int32
	var eT, eU, eV, eW, v, eX, eY, cc, cd, as, bf, eZ, ce, bg, e0, cf int32
	var e1, e2, n, e3, at, e4, au, cg, ch, J, bh, e5, e6, ci, e7, K int32
	var e8, e9, fa, av, aw, fb, fc, fd, cj, q, w, x, y, fe, ff, fg int32
	var ax, fh, fi, fj, ck, fk, L, N, O, P, Q, fl, fm, fn, fo, fp int32
	var fq, ay, fr, fs, ft, cl, fu, bi, fv, cm, bj, fw, cn, fx, fy, R int32
	var fz, co, fA, fB, fC, bk, fD, az, fE, bl, fF, fG, fH, fI, fJ, S int32
	var fK, fL, fM, fN, fO, aA, bm, bn, bo, bp, fP, fQ, fR, fS, fT, fU int32
	var fV, fW, cp, cq, fX, fY, cr, fZ, f0, f1, f2, f3, f4, f5, T, f6 int32
	var f7, f8, cs, f9, bq, ga, aB, gb, br, gc, gd, ge, gf, gg, ct, gh int32
	var gi, aC, cu, gj, gk, gl, gm, gn, gp, gq, cv, gr, cw, r, cx, gs int32
	var gt, gu, cy, gv, gw, bs, gx, cz, gy, gz, gA, gB, gC, gD, gE, cA int32
	var gF, gG, gH, cB, gI, cC, gJ, gK, cD, bt, aD, gL, aE, gM, gN, gO int32
	var gP, gQ, aF, gR, gS, gT, gU, f, cE, cF, U, gV, gW, gX, gY, gZ int32
	var g0, g1, z, g2, g3, cG, cH, aG, bu, g4, cI, bv, g5, cJ, g6, g7 int32
	var o, g8, aH, g9, aI, cK, cL, V, bw, ha, hb, cM, hc, W, hd, he int32
	var hf, aJ, aK, hg, hh, hi, cN, s, A, B, C, hj, hk, hl, aL, hm int32
	var hn, ho, cO, hp, X, Y, Z, aa, ab, hq, hr, hs, ht, hu, hv, aM int32
	var hw, hx, hy, cP, hz, D, hA, cQ, hB, hC, aN, hD, aO, hE, hF, hG int32
	var hH, hI, bx, hJ, hK, hL, ac, cR, cS, hM, hN, hO, hP, hQ, hR, hS int32
	var ad, hT, hU, cT, cU, t, cV, ae, hV, hW, hX, cW, hY, hZ, by, h0 int32
	var aP, h1, af, h2, h3, cX, h4, aQ, h5, cY, h6, aR, h7, h8, h9, bz int32
	var ia, bA, ib, ic, id, aS, aT, aU, ie, ig, ih, ii, ij, ik, bB, il int32
	var im, in, cZ, io, bC, ip, aV, iq, aW, ir, is, it, iu, iv, bD, iw int32
	var ix, iy, ag, c0, c1, iz, iA, iB, iC, iD, iE, iF, ah, iG, iH, c2 int32
	var c3, u, c4, ai, iI, iJ, iK, c5, iL, iM, bE, iN, aX, iO, aj, iP int32
	var iQ, c6, iR, aY, iS, c7, iT, aZ, iU, iV, iW, bF, iX, bG, iY, iZ int32
	var i0, a0, a1, a2, i1, i2, i3, i4, i5, i6, bH, i7, i8, i9, c8, ja int32
	var bI, jb, a3, jc, jd, je, bJ, jf, bK, jg, jh, ji, jj, a4, bL, bM int32
	var jk, jl, jm, c9, jn, h, i, j, k, jo, jp, jq, jr, js, jt, bN int32
	var ju, jv, jw int32
	bO = 0
	da = m.G1
	if da == 2 {
		goto v
	}
	bP = l0
	l = l1
	ak = l2
w:
	di = m.G1
	if di == 2 {
		goto x
	}
	d = bO
y:
	dp = m.G1
	if dp == 0 {
		goto z
	}
	c = bP
	bQ = bO
A:
	dr = m.G1
	if dr == 0 {
		goto B
	}
	E = ak
C:
	du = m.G1
	if E != 0 {
		goto D
	}
	bR = 1
E:
	if bR != 0 {
		goto F
	}
	F = E
G:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(d == 1) != 0 {
		goto H
	}
	bc = l
I:
	d5 = m.G1
	if d5 == 0 {
		goto J
	}
	an = bc
K:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 2) != 0 {
		goto L
	}
	b7 = an
M:
	eD = m.G1
	if eD == 0 {
		goto N
	}
	b8 = b7
	b9 = F
O:
	ap = b8
	g = b9
P:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(d == 3) != 0 {
		goto Q
	}
	bi = ap
R:
	fv = m.G1
	if fv == 0 {
		goto S
	}
	bj = bi
T:
	fw = m.G1
	if fw == 0 {
		goto U
	}
	R = bj
V:
	fz = m.G1
	if R != 0 {
		goto W
	}
	co = 1
X:
	if co != 0 {
		goto Y
	}
	az = R
Z:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(d == 5) != 0 {
		goto aa
	}
	bq = az
ab:
	ga = m.G1
	if ga == 0 {
		goto ac
	}
	aB = bq
ad:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
	cC = aB
af:
	gJ = m.G1
	if gJ == 0 {
		goto ag
	}
	cD = g
ah:
	bt = cC
	aD = cD
ai:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(d == 7) != 0 {
		goto aj
	}
	D = aD
ak:
	hA = m.G1
	if hA == 0 {
		goto al
	}
	aN = bt
am:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(d == 8) != 0 {
		goto an
	}
	bC = aN
ao:
	ip = m.G1
	if ip == 0 {
		goto ap
	}
	aV = bC
aq:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(d == 9) != 0 {
		goto ar
	}
	bI = aV
as:
	jb = m.G1
	if jb == 0 {
		goto at
	}
	a3 = bI
au:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(d == 10) != 0 {
		goto av
	}
	bJ = a3
aw:
	jf = m.G1
	if jf != 0 {
		goto ax
	}
	bK = base.B2i32(0 <= bJ)
ay:
	jg = m.G1
	if jg == 0 {
		goto az
	}
	a4 = c
	bL = bK
	bM = D
aA:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(d == 11) != 0 {
		goto aB
	}
aC:
	jm = m.G1
	if jm == 0 {
		goto aD
	}
	c9 = a4
aE:
	jn = m.G1
	if jn == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(a5)))
	dg = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	bP = df
	l = dg
	ak = dh
	goto w
a:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = k
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = h
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = j
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 12
	m.StepsLeft = b
	return 0
x:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	d = do
	goto y
z:
	dq = m.G0
	al = dq - 32
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = l
	c = al
	bQ = base.B2i32(l == 0)
	goto A
B:
	if bQ != 0 {
		goto h
	}
	if l&3 != 0 {
		goto h
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l)))
	if ds&31 == 5 {
		ap = l
		g = ak
		goto P
	}
h:
	dt = *(*int32)(unsafe.Add(a, _consts[42]))
	E = dt
	goto C
D:
	bR = du
	goto E
F:
	dv = m.G1
	bS = 0
	if base.B2i32(dv == bS)|base.B2i32(d == bS) != 0 {
		goto aG
	}
	a6 = E
aH:
	dy = m.G1
	if dy == 0 {
		goto aI
	}
aJ:
	F = a6
	goto G
aG:
	m.StepsLeft = b - 1
	dw = Fn7908(m, 16856143, 7)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		h = c
		i = l
		j = E
		k = 0
		goto a
	}
	a6 = dw
	goto aH
aI:
	*(*int32)(unsafe.Add(a, _consts[42])) = a6
	goto aJ
H:
	a7 = 0
	dA = m.G1
	if dA == 2 {
		goto aK
	}
	am = l
	a8 = F
	a9 = a7
	ba = a7
	bb = l
aL:
	dK = m.G1
	dL = m.G1
	if dL == 2 {
		goto aM
	}
	bT = a7
aN:
	if base.B2i32(dK == 0)|base.B2i32(bT == 0) != 0 {
		goto aO
	}
	bV = am
aP:
	dU = m.G1
	if dU == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bX = 1
	d4 = m.G1
	if d4 == bX {
		h = c
		i = l
		j = F
		k = bX
		goto a
	}
	bc = bW
	goto I
aK:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 20
	dE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	dG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	am = dF
	a8 = dG
	a9 = dH
	ba = dI
	bb = dJ
	goto aL
aR:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bU
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(H))) = am
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = bb
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 20
	bW = 0
	goto i
aM:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bT = dR
	goto aN
aO:
	bU = 0
	m.StepsLeft = b - 1
	dS = Fn8606(m, am, a8, a9, ba, bb, bU)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aR
	}
	bV = dS
	goto aP
aQ:
	bW = bV
	goto i
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bc
	an = c + 16
	goto K
L:
	bd = 0
	d7 = m.G1
	if d7 == 2 {
		goto aS
	}
	ao = an
	bZ = bd
aT:
	ee = m.G1
	if ee == 2 {
		goto aU
	}
	b0 = bd
aV:
	el = m.G1
	if el == 0 {
		goto aW
	}
	p = bZ
	b2 = bd
aX:
	em = m.G1
	if em == 0 {
		goto aY
	}
aZ:
	eo = m.G1
	b3 = 0
	if base.B2i32(eo == b3)|base.B2i32(b0 == b3) != 0 {
		goto a0
	}
	be = p
a1:
	er = m.G1
	if er == 0 {
		goto a2
	}
a3:
	b4 = be
a4:
	es = m.G1
	if es == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eC = m.G1
	if eC == 1 {
		h = c
		i = an
		j = F
		k = 2
		goto a
	}
	b7 = b6
	goto M
aS:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 8
	eb = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(bY)))
	ed = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	ao = ec
	bZ = ed
	goto aT
a6:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ao
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = p
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 8
	b6 = 0
	goto j
aU:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	b0 = ek
	goto aV
aW:
	b1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	p = b1
	b2 = base.B2i32(b1 == 0)
	goto aX
aY:
	if b2 != 0 {
		goto k
	}
	if p&3 != 0 {
		goto k
	}
	en = *(*int32)(unsafe.Add(a, uint32(p)))
	if en&31 == 5 {
		b4 = p
		goto a4
	}
k:
	goto aZ
a0:
	m.StepsLeft = b - 1
	ep = Fn6063(m, p, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		goto a6
	}
	be = ep
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(ao))) = be
	goto a3
a5:
	b6 = b4
	goto j
N:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b8 = eF
	b9 = eE
	goto O
Q:
	aq = 0
	eH = m.G1
	if eH == 2 {
		goto a7
	}
	e = ap
	ca = aq
	cb = aq
	I = aq
a8:
	eQ = m.G1
	if eQ == 2 {
		goto a9
	}
	v = aq
ba:
	eX = m.G1
	if eX == 0 {
		goto bb
	}
	as = ca
	bf = cb
bc:
	eZ = m.G1
	if as != 0 {
		goto bd
	}
	ce = 1
be:
	bg = 0
	e0 = m.G1
	if base.B2i32(e0 == bg)|base.B2i32(v == bg) != 0 {
		goto bf
	}
	cf = bg
bg:
	if cf != 0 {
		goto bh
	}
	n = bf
bi:
	e3 = m.G1
	if e3 != 0 {
		goto bj
	}
	at = base.B2i32(n&-3 == 0)
bk:
	e4 = m.G1
	if e4 == 0 {
		goto bl
	}
	J = at
	bh = I
bm:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(v == 1) != 0 {
		goto bn
	}
	K = bh
bo:
	e8 = m.G1
	if e8 == 0 {
		goto bp
	}
	av = J
	aw = n
bq:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(v == 2) != 0 {
		goto br
	}
	cj = e
bs:
	q = cj
	w = av
	x = aw
	y = K
d:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(v == 3) != 0 {
		goto bt
	}
	ax = q
bu:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(v == 4) != 0 {
		goto bv
	}
	ck = ax
bw:
	fk = m.G1
	if fk == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fu = m.G1
	if fu == 1 {
		h = c
		i = ap
		j = g
		k = 3
		goto a
	}
	bi = cl
	goto R
a7:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 16
	eL = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(ar)))
	eN = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	e = eM
	ca = eN
	cb = eP
	I = eO
	goto a8
b:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = Q
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = L
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = P
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	cl = 0
	goto l
a9:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	v = eW
	goto ba
bb:
	eY = *(*int32)(unsafe.Add(a, uint32(e)))
	cc = 127
	cd = int32(uint32(eY)>>22) & cc
	as = base.B2i32(cd != cc)
	bf = cd
	goto bc
bd:
	ce = eZ
	goto be
bf:
	cf = ce
	goto bg
bh:
	m.StepsLeft = b - 1
	e1 = Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		L = e
		N = as
		O = bf
		P = I
		Q = 0
		goto b
	}
	n = e1
	goto bi
bj:
	at = as
	goto bk
bl:
	if at != 0 {
		q = e
		w = at
		x = n
		y = I
		goto d
	}
	au = *(*int32)(unsafe.Add(a, _consts[43]))
	if au == n {
		q = e
		w = au
		x = n
		y = I
		goto d
	}
	m.StepsLeft = b - 1
	cg = Fn3590(m)
	a = m.M
	b = m.StepsLeft
	ch = base.B2i32(cg == 0)
	if cg == 0 {
		q = e
		w = au
		x = n
		y = ch
		goto d
	}
	J = au
	bh = ch
	goto bm
bn:
	m.StepsLeft = b - 1
	e6 = Fn7511(m, e)
	a = m.M
	b = m.StepsLeft
	ci = 1
	e7 = m.G1
	if e7 == ci {
		L = e
		N = J
		O = n
		P = bh
		Q = ci
		goto b
	}
	K = e6
	goto bo
bp:
	if K != 0 {
		q = e
		w = J
		x = n
		y = K
		goto d
	}
	m.StepsLeft = b - 1
	e9 = Fn3544(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fa = Fn3544(m, J)
	a = m.M
	b = m.StepsLeft
	av = fa
	aw = e9
	goto bq
br:
	m.StepsLeft = b - 1
	fc = Fn7535(m, e, aw, av)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		L = e
		N = av
		O = aw
		P = K
		Q = 2
		goto b
	}
	cj = fc
	goto bs
bt:
	m.StepsLeft = b - 1
	ff = Fn4253(m, q)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		L = q
		N = w
		O = x
		P = y
		Q = 3
		goto b
	}
	ax = ff
	goto bu
bv:
	m.StepsLeft = b - 1
	fi = Fn7541(m, ax)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		L = ax
		N = w
		O = x
		P = y
		Q = 4
		goto b
	}
	ck = fi
	goto bw
bx:
	cl = ck
	goto l
S:
	cm = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(cm))) = bi
	bj = base.B2i32(g == 0)
	goto T
U:
	if bj != 0 {
		goto m
	}
	if g&3 != 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	fx = base.B2i32(cn&31 == 5)
	if cn&31 == 5 {
		bt = fx
		aD = g
		goto ai
	}
m:
	fy = *(*int32)(unsafe.Add(a, _consts[42]))
	R = fy
	goto V
W:
	co = fz
	goto X
Y:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(d == 4) != 0 {
		goto by
	}
	bk = R
bz:
	fD = m.G1
	if fD == 0 {
		goto bA
	}
bB:
	az = bk
	goto Z
by:
	m.StepsLeft = b - 1
	fB = Fn7908(m, 16856143, 7)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		h = c
		i = R
		j = g
		k = 4
		goto a
	}
	bk = fB
	goto bz
bA:
	*(*int32)(unsafe.Add(a, _consts[42])) = bk
	goto bB
aa:
	bl = 0
	fF = m.G1
	if fF == 2 {
		goto bC
	}
	aA = g
	bm = az
	bn = bl
	bo = bl
	bp = g
bD:
	fP = m.G1
	fQ = m.G1
	if fQ == 2 {
		goto bE
	}
	cp = bl
bF:
	if base.B2i32(fP == 0)|base.B2i32(cp == 0) != 0 {
		goto bG
	}
	cr = aA
bH:
	fZ = m.G1
	if fZ == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f9 = m.G1
	if f9 == 1 {
		h = c
		i = az
		j = g
		k = 5
		goto a
	}
	bq = cs
	goto ab
bC:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 20
	fJ = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(S)))
	fL = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aA = fK
	bm = fL
	bn = fM
	bo = fN
	bp = fO
	goto bD
bJ:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = cq
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aA
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bp
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 20
	cs = 0
	goto n
bE:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	cp = fW
	goto bF
bG:
	cq = 0
	m.StepsLeft = b - 1
	fX = Fn8606(m, aA, bm, bn, bo, bp, cq)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		goto bJ
	}
	cr = fX
	goto bH
bI:
	cs = cr
	goto n
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bq
	aB = c + 16
	goto ad
ae:
	br = 0
	gc = m.G1
	if gc == 2 {
		goto bK
	}
	aC = aB
	cu = br
bL:
	gj = m.G1
	if gj == 2 {
		goto bM
	}
	cv = br
bN:
	gr = m.G1
	if gr == 0 {
		goto bO
	}
	r = cu
	cx = br
bP:
	gs = m.G1
	if gs == 0 {
		goto bQ
	}
bR:
	gu = m.G1
	cy = 0
	if base.B2i32(gu == cy)|base.B2i32(cv == cy) != 0 {
		goto bS
	}
	bs = r
bT:
	gx = m.G1
	if gx == 0 {
		goto bU
	}
bV:
	cz = bs
bW:
	gy = m.G1
	if gy == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gI = m.G1
	if gI == 1 {
		h = c
		i = aB
		j = g
		k = 6
		goto a
	}
	cC = cB
	goto af
bK:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 8
	gg = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(ct)))
	gi = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	aC = gh
	cu = gi
	goto bL
bY:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = 0
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aC
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = r
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 8
	cB = 0
	goto o
bM:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	cv = gq
	goto bN
bO:
	cw = *(*int32)(unsafe.Add(a, uint32(aC)))
	r = cw
	cx = base.B2i32(cw == 0)
	goto bP
bQ:
	if cx != 0 {
		goto p
	}
	if r&3 != 0 {
		goto p
	}
	gt = *(*int32)(unsafe.Add(a, uint32(r)))
	if gt&31 == 5 {
		cz = r
		goto bW
	}
p:
	goto bR
bS:
	m.StepsLeft = b - 1
	gv = Fn6063(m, r, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		goto bY
	}
	bs = gv
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(aC))) = bs
	goto bV
bX:
	cB = cz
	goto o
ag:
	gK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cD = gK
	goto ah
aj:
	aE = 0
	gM = m.G1
	if gM == 2 {
		goto bZ
	}
	f = aD
	cE = aE
	cF = aE
	U = aE
b0:
	gV = m.G1
	if gV == 2 {
		goto b1
	}
	z = aE
b2:
	g2 = m.G1
	if g2 == 0 {
		goto b3
	}
	aG = cE
	bu = cF
b4:
	g4 = m.G1
	if aG != 0 {
		goto b5
	}
	cI = 1
b6:
	bv = 0
	g5 = m.G1
	if base.B2i32(g5 == bv)|base.B2i32(z == bv) != 0 {
		goto b7
	}
	cJ = bv
b8:
	if cJ != 0 {
		goto b9
	}
	o = bu
ca:
	g8 = m.G1
	if g8 != 0 {
		goto cb
	}
	aH = base.B2i32(o&-3 == 0)
cc:
	g9 = m.G1
	if g9 == 0 {
		goto cd
	}
	V = aH
	bw = U
ce:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(z == 1) != 0 {
		goto cf
	}
	W = bw
cg:
	hd = m.G1
	if hd == 0 {
		goto ch
	}
	aJ = V
	aK = o
ci:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(z == 2) != 0 {
		goto cj
	}
	cN = f
ck:
	s = cN
	A = aJ
	B = aK
	C = W
e:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(z == 3) != 0 {
		goto cl
	}
	aL = s
cm:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(z == 4) != 0 {
		goto cn
	}
	cO = aL
co:
	hp = m.G1
	if hp == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hz = m.G1
	if hz == 1 {
		h = c
		i = bt
		j = aD
		k = 7
		goto a
	}
	D = cP
	goto ak
bZ:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 16
	gQ = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(aF)))
	gS = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	f = gR
	cE = gS
	cF = gU
	U = gT
	goto b0
c:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ab
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = X
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = aa
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 16
	cP = 0
	goto q
b1:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	z = g1
	goto b2
b3:
	g3 = *(*int32)(unsafe.Add(a, uint32(f)))
	cG = 127
	cH = int32(uint32(g3)>>22) & cG
	aG = base.B2i32(cH != cG)
	bu = cH
	goto b4
b5:
	cI = g4
	goto b6
b7:
	cJ = cI
	goto b8
b9:
	m.StepsLeft = b - 1
	g6 = Fn3537(m, f)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		X = f
		Y = aG
		Z = bu
		aa = U
		ab = 0
		goto c
	}
	o = g6
	goto ca
cb:
	aH = aG
	goto cc
cd:
	if aH != 0 {
		s = f
		A = aH
		B = o
		C = U
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, _consts[43]))
	if aI == o {
		s = f
		A = aI
		B = o
		C = U
		goto e
	}
	m.StepsLeft = b - 1
	cK = Fn3590(m)
	a = m.M
	b = m.StepsLeft
	cL = base.B2i32(cK == 0)
	if cK == 0 {
		s = f
		A = aI
		B = o
		C = cL
		goto e
	}
	V = aI
	bw = cL
	goto ce
cf:
	m.StepsLeft = b - 1
	hb = Fn7511(m, f)
	a = m.M
	b = m.StepsLeft
	cM = 1
	hc = m.G1
	if hc == cM {
		X = f
		Y = V
		Z = o
		aa = bw
		ab = cM
		goto c
	}
	W = hb
	goto cg
ch:
	if W != 0 {
		s = f
		A = V
		B = o
		C = W
		goto e
	}
	m.StepsLeft = b - 1
	he = Fn3544(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hf = Fn3544(m, V)
	a = m.M
	b = m.StepsLeft
	aJ = hf
	aK = he
	goto ci
cj:
	m.StepsLeft = b - 1
	hh = Fn7535(m, f, aK, aJ)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		X = f
		Y = aJ
		Z = aK
		aa = W
		ab = 2
		goto c
	}
	cN = hh
	goto ck
cl:
	m.StepsLeft = b - 1
	hk = Fn4253(m, s)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		X = s
		Y = A
		Z = B
		aa = C
		ab = 3
		goto c
	}
	aL = hk
	goto cm
cn:
	m.StepsLeft = b - 1
	hn = Fn7541(m, aL)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		X = aL
		Y = A
		Z = B
		aa = C
		ab = 4
		goto c
	}
	cO = hn
	goto co
cp:
	cP = cO
	goto q
al:
	cQ = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cQ
	*(*int32)(unsafe.Add(a, uint32(cQ))) = D
	hB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hC
	aN = c + 12
	goto am
an:
	aO = 0
	hE = m.G1
	if hE == 2 {
		goto cq
	}
	ac = aN
	cR = aO
	cS = aO
cr:
	hM = m.G1
	if hM == 2 {
		goto cs
	}
	ad = aO
ct:
	hT = m.G1
	if hT == 0 {
		goto cu
	}
	t = cR
	cV = aO
	ae = cS
cv:
	hV = m.G1
	if hV == 0 {
		goto cw
	}
cx:
	hX = m.G1
	cW = 0
	if base.B2i32(hX == cW)|base.B2i32(ad == cW) != 0 {
		goto cy
	}
	by = t
cz:
	h0 = m.G1
	if h0 == 0 {
		goto cA
	}
cB:
	aP = by
cC:
	h1 = m.G1
	if h1 != 0 {
		goto cD
	}
	af = ae + 12
cE:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(ad == 1) != 0 {
		goto cF
	}
	aQ = aP
cG:
	h5 = m.G1
	if h5 == 0 {
		goto cH
	}
	aR = aQ
cI:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(ad == 2) != 0 {
		goto cJ
	}
cK:
	h9 = m.G1
	if h9 == 0 {
		goto cL
	}
	bz = aR
cM:
	ia = m.G1
	if ia == 0 {
		goto cN
	}
	bA = bz
cO:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(ad == 3) != 0 {
		goto cP
	}
cQ:
	id = m.G1
	if id == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	io = m.G1
	if io == 1 {
		h = c
		i = aN
		j = D
		k = 8
		goto a
	}
	bC = cZ
	goto ao
cq:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 12
	hI = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	hK = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	ac = hJ
	cR = hK
	cS = hL
	goto cr
f:
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = aU
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 4
	ik = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aS
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = ae
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 12
	cZ = 0
	goto r
cs:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	ad = hS
	goto ct
cu:
	hU = m.G0
	cT = hU - 16
	m.G0 = cT
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	t = cU
	cV = base.B2i32(cU == 0)
	ae = cT
	goto cv
cw:
	if cV != 0 {
		goto s
	}
	if t&3 != 0 {
		goto s
	}
	hW = *(*int32)(unsafe.Add(a, uint32(t)))
	if hW&31 == 5 {
		aP = t
		goto cC
	}
s:
	goto cx
cy:
	m.StepsLeft = b - 1
	hY = Fn6063(m, t, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		aS = ac
		aT = t
		aU = 0
		goto f
	}
	by = hY
	goto cz
cA:
	*(*int32)(unsafe.Add(a, uint32(ac))) = by
	goto cB
cD:
	af = ac
	goto cE
cF:
	m.StepsLeft = b - 1
	h3 = Fn7583(m, aP, af)
	a = m.M
	b = m.StepsLeft
	cX = 1
	h4 = m.G1
	if h4 == cX {
		aS = af
		aT = aP
		aU = cX
		goto f
	}
	aQ = h3
	goto cG
cH:
	if aQ != 0 {
		bz = aQ
		goto cM
	}
	cY = *(*int32)(unsafe.Add(a, _consts[44]))
	h6 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if h6 != 0 {
		bA = cY
		goto cO
	}
	aR = cY
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn3962(m, aR, 16867534, 0)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		aS = af
		aT = aR
		aU = 2
		goto f
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.G0 = ae + 16
	cZ = bz
	goto r
cP:
	m.StepsLeft = b - 1
	Fn3962(m, bA, 16831703, 0)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		aS = af
		aT = bA
		aU = 3
		goto f
	}
	goto cQ
cR:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bC
	aV = c + 8
	goto aq
ar:
	aW = 0
	ir = m.G1
	if ir == 2 {
		goto cS
	}
	ag = aV
	c0 = aW
	c1 = aW
cT:
	iz = m.G1
	if iz == 2 {
		goto cU
	}
	ah = aW
cV:
	iG = m.G1
	if iG == 0 {
		goto cW
	}
	u = c0
	c4 = aW
	ai = c1
cX:
	iI = m.G1
	if iI == 0 {
		goto cY
	}
cZ:
	iK = m.G1
	c5 = 0
	if base.B2i32(iK == c5)|base.B2i32(ah == c5) != 0 {
		goto c0
	}
	bE = u
c1:
	iN = m.G1
	if iN == 0 {
		goto c2
	}
c3:
	aX = bE
c4:
	iO = m.G1
	if iO != 0 {
		goto c5
	}
	aj = ai + 12
c6:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(ah == 1) != 0 {
		goto c7
	}
	aY = aX
c8:
	iS = m.G1
	if iS == 0 {
		goto c9
	}
	aZ = aY
da:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(ah == 2) != 0 {
		goto db
	}
dc:
	iW = m.G1
	if iW == 0 {
		goto dd
	}
	bF = aZ
de:
	iX = m.G1
	if iX == 0 {
		goto df
	}
	bG = bF
dg:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(ah == 3) != 0 {
		goto dh
	}
di:
	i0 = m.G1
	if i0 == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ja = m.G1
	if ja == 1 {
		h = c
		i = aV
		j = D
		k = 9
		goto a
	}
	bI = c8
	goto as
cS:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 12
	iv = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = *(*int32)(unsafe.Add(a, uint32(bD)))
	ix = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	ag = iw
	c0 = ix
	c1 = iy
	goto cT
g:
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = a2
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 4
	i6 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = a0
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = ai
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 12
	c8 = 0
	goto t
cU:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 4
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	ah = iF
	goto cV
cW:
	iH = m.G0
	c2 = iH - 16
	m.G0 = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	u = c3
	c4 = base.B2i32(c3 == 0)
	ai = c2
	goto cX
cY:
	if c4 != 0 {
		goto u
	}
	if u&3 != 0 {
		goto u
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if iJ&31 == 5 {
		aX = u
		goto c4
	}
u:
	goto cZ
c0:
	m.StepsLeft = b - 1
	iL = Fn6063(m, u, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		a0 = ag
		a1 = u
		a2 = 0
		goto g
	}
	bE = iL
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(ag))) = bE
	goto c3
c5:
	aj = ag
	goto c6
c7:
	m.StepsLeft = b - 1
	iQ = Fn7583(m, aX, aj)
	a = m.M
	b = m.StepsLeft
	c6 = 1
	iR = m.G1
	if iR == c6 {
		a0 = aj
		a1 = aX
		a2 = c6
		goto g
	}
	aY = iQ
	goto c8
c9:
	if aY != 0 {
		bF = aY
		goto de
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[44]))
	iT = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if iT != 0 {
		bG = c7
		goto dg
	}
	aZ = c7
	goto da
db:
	m.StepsLeft = b - 1
	Fn3962(m, aZ, 16867534, 0)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		a0 = aj
		a1 = aZ
		a2 = 2
		goto g
	}
	goto dc
dd:
	base.Wasm_trap_unreachable()
	for {
	}
df:
	m.G0 = ai + 16
	c8 = bF
	goto t
dh:
	m.StepsLeft = b - 1
	Fn3962(m, bG, 16831703, 0)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		a0 = aj
		a1 = bG
		a2 = 3
		goto g
	}
	goto di
dj:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bI
	a3 = c + 16
	goto au
av:
	m.StepsLeft = b - 1
	jd = Fn8061(m, 2487, a3, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		h = c
		i = a3
		j = D
		k = 10
		goto a
	}
	bJ = jd
	goto aw
ax:
	bK = bJ
	goto ay
az:
	if bK != 0 {
		c9 = c
		goto aE
	}
	jh = *(*int32)(unsafe.Add(a, _consts[11]))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a4 = jj
	bL = jh
	bM = ji
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4398(m, 16876806, bL, bM, a4)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		h = a4
		i = bL
		j = bM
		k = 11
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.G0 = c9 + 32
	m.StepsLeft = b
	return 1
}
func Fn4545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, aT, aU, aV, aW, aX, n, aY, aZ, a0, a1, A, j, B, X, a2 int32
	var a3, a4, a5, a6, a7, a8, C, a9, ba, D, Y, c, Z, aa, bb, ab int32
	var ac, f, bc, bd, ad, o, be, bf, bg, bh, bi, p, bj, bk, bl, bm int32
	var e, ae, af, E, bn, bo, bp, bq, br, bs, bt, F, bu, bv, ag, ah int32
	var q, G, bw, ai, H, bx, aj, by, bz, I, bA, ak, bB, bC, bD, bE int32
	var al, r, J, K, bF, bG, am, bH, an, bI, bJ, ao, ap, aq, ar, bK int32
	var bL, bM, bN, bO, bP, s, bQ, bR, bS, bT, bU, bV, t, bW, bX, bY int32
	var bZ, b0, L, b1, b2, b3, d, as, at, b4, b5, b6, b7, b8, b9, ca int32
	var N, cb, au, av, g, O, u, cc, aw, ax, k, ay, l, cd, ce, az int32
	var cf, cg, P, v, aA, ch, Q, aB, R, aC, ci, aD, cj, aE, aF, aG int32
	var ck, cl, cm, cn, co, cp, S, cq, cr, cs, aH, ct, cu, cv, w, cw int32
	var x, T, cx, aI, aJ, aK, cy, aL, cz, aM, aN, aO, cA, h, U, cB int32
	var y, aP, aQ, cC, aR, i, cD, V, cE, cF, aS, cG, cH, cI, cJ, cK int32
	var cL, z, cM, cN, cO int32
	var cP int64
	W = 0
	aT = m.G1
	if aT == 2 {
		goto i
	}
	A = l0
	j = l1
	B = l2
	X = W
j:
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	C = W
l:
	a9 = m.G1
	ba = m.G1
	if ba != 0 {
		goto m
	}
	D = base.B2i32(A == j)
n:
	if D != 0 {
		goto o
	}
	Y = 1
p:
	if Y != 0 {
		goto q
	}
r:
	cF = m.G1
	if cF == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 16
	aX = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	A = aY
	j = aZ
	B = a0
	X = a1
	goto j
e:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aS
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = f
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 16
	m.StepsLeft = b
	return 0
k:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	C = a8
	goto l
m:
	D = l3
	goto n
o:
	Y = a9
	goto p
q:
	c = A
	Z = D
	aa = X
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = m.G1
	if bb == 0 {
		goto u
	}
	ac = Z
	f = aa
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
x:
	bd = m.G1
	ad = 0
	if base.B2i32(bd == ad)|base.B2i32(C == ad) != 0 {
		goto y
	}
z:
	bU = m.G1
	if bU == 0 {
		goto c
	}
A:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(C == 1) != 0 {
		goto B
	}
c:
	cu = m.G1
	if cu == 0 {
		goto C
	}
	aR = f
D:
	i = aR
b:
	cD = m.G1
	if cD == 0 {
		goto E
	}
F:
	goto r
u:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = ab
	f = ab & 31
	goto v
w:
	switch f {
	case 0, 29:
		i = f
		goto b
	default:
		goto c
	case 5:
	case 26:
		goto A
	}
	if ac&3145728 != 0 {
		goto c
	}
	goto x
y:
	o = 0
	be = m.G1
	if be == 2 {
		goto G
	}
	e = c
	ae = o
	af = o
	E = o
H:
	bn = m.G1
	if bn == 2 {
		goto I
	}
	F = o
J:
	bu = m.G1
	if bu == 0 {
		goto K
	}
	q = ae
	G = af
L:
	bw = m.G1
	if q != 0 {
		goto M
	}
	ai = 1
N:
	H = 0
	bx = m.G1
	if base.B2i32(bx == H)|base.B2i32(F == H) != 0 {
		goto O
	}
	aj = H
P:
	if aj != 0 {
		goto Q
	}
	I = G
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	r = q
	J = I
	K = E
T:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(F == 1) != 0 {
		goto U
	}
	an = r
V:
	bI = m.G1
	if bI == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bT = m.G1
	if bT == 1 {
		aS = 0
		goto e
	}
	goto z
G:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = bj
	ae = bm
	af = bk
	E = bl
	goto H
g:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ar
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aq
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	goto f
I:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	F = bt
	goto J
K:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = 127
	ah = int32(uint32(bv)>>22) & ag
	q = base.B2i32(ah != ag)
	G = ah
	goto L
M:
	ai = bw
	goto N
O:
	aj = ai
	goto P
Q:
	m.StepsLeft = b - 1
	by = Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		ao = q
		ap = G
		aq = E
		ar = 0
		goto g
	}
	I = by
	goto R
S:
	ak = e + 16
	m.StepsLeft = b - 1
	bB = Fn3544(m, I)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bD&32 != 0 {
		goto X
	}
	al = ak
Y:
	r = al
	J = bB
	K = bC
	goto T
X:
	bE = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bE
	goto Y
U:
	m.StepsLeft = b - 1
	bG = Fn7509(m, r, K, J)
	a = m.M
	b = m.StepsLeft
	am = 1
	bH = m.G1
	if bH == am {
		ao = r
		ap = J
		aq = K
		ar = am
		goto g
	}
	an = bG
	goto V
W:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ&-3145729 | an
	goto f
B:
	t = 0
	bW = m.G1
	if bW == 2 {
		goto Z
	}
	d = c
	as = t
	at = t
aa:
	b4 = m.G1
	if b4 == 2 {
		goto ab
	}
	N = t
ac:
	cb = m.G1
	if cb == 0 {
		goto ad
	}
	g = as
	O = t
	u = at
ae:
	cc = m.G1
	if cc == 0 {
		goto af
	}
	k = g
	ay = O
	l = u
ag:
	cd = m.G1
	if cd == 0 {
		goto ah
	}
ai:
	ce = m.G1
	az = 0
	if base.B2i32(ce == az)|base.B2i32(N == az) != 0 {
		goto aj
	}
d:
	cg = m.G1
	if cg == 0 {
		goto ak
	}
	v = k
	aA = l
al:
	ch = m.G1
	if ch == 0 {
		goto am
	}
	aB = v
an:
	R = aB
	aC = aA
ao:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(N == 1) != 0 {
		goto ap
	}
a:
	aH = 1
	ct = m.G1
	if ct == aH {
		aS = aH
		goto e
	}
	goto c
Z:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 12
	b0 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	b2 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	d = b1
	as = b2
	at = b3
	goto aa
h:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aG
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(S))) = d
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aF
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 12
	goto a
ab:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	N = ca
	goto ac
ad:
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = au & 127007
	g = au
	O = base.B2i32(av == 26)
	u = av
	goto ae
af:
	if O != 0 {
		v = g
		aA = u
		goto al
	}
	if u != 28698 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g & -33652742
	if g&512 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g & -33653254
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+108)))
	k = ax
	ay = base.B2i32(ax == 0)
	l = aw
	goto ag
ah:
	if ay != 0 {
		goto d
	}
	if k&3 != 0 {
		goto d
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4436(m, d, k)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aE = k
		aF = l
		aG = 0
		goto h
	}
	goto d
ak:
	P = *(*int32)(unsafe.Add(a, uint32(l+104)))
	if P == 0 {
		goto a
	}
	if P&3 == 0 {
		R = P
		aC = l
		goto ao
	}
	goto a
am:
	if v&512 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v & -127494
	Q = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if Q == 0 {
		goto a
	}
	if Q&3 != 0 {
		goto a
	}
	aB = Q
	goto an
ap:
	m.StepsLeft = b - 1
	Fn4436(m, d, R)
	a = m.M
	b = m.StepsLeft
	aD = 1
	cj = m.G1
	if cj == aD {
		aE = R
		aF = aC
		aG = aD
		goto h
	}
	goto a
C:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cv&32 != 0 {
		i = f
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	cP = *(*int64)(unsafe.Add(a, uint32(w+8)))
	cw = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = base.I32_wrap_i64(int64(uint64(cP*base.I64_extend_i32_u(c-cw)) >> 48))
	T = int32(1) << (uint(x) % 32)
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>3)&8188+w+60)))
	if T&cx != 0 {
		i = x
		goto b
	}
	aI = w + 2108
	aJ = int32(uint32(x) >> 2)
	aK = aI + aJ&16376
	cy = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = cy & int32(int64(T)^int64(int32(-1)))
	aL = (aJ|4)&16380 + aI
	cz = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = int32(int64(T) | int64(cz))
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = 0
	aO = base.B2i32(aM&256 == aN)
	if aO != aN {
		*(*int32)(unsafe.Add(a, uint32(c))) = aM & -289
		aR = aO
		goto D
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	h = cA
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = h & -33
	cB = base.B2i32(U == h)
	if U == h {
		i = cB
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = base.B2i32(y == h)
	if y == h {
		goto ar
	}
	aQ = y
as:
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	cC = base.B2i32(aP == 0)
	if aP == 0 {
		h = y
		goto aq
	}
	i = cC
	goto b
ar:
	aQ = U
	goto as
E:
	V = c + B
	cE = base.B2i32(j != V)
	if j != V {
		c = V
		Z = cE
		aa = i
		goto t
	}
	goto F
s:
	m.StepsLeft = b
	return 0
}
func Fn4624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cv, cw, cx, cy, cz, d, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, E, Q, be, bf, R, k, l, n, o, p, q, r, cM int32
	var cN, cO, cP, cQ, cR, cS, j, cT, cU, bg, e, S, cV, bh, bi, aw int32
	var bj, J, cW, T, bk, cX, K, ax, bl, cY, ay, U, az, cZ, c0, bm int32
	var c1, c2, c3, c4, bn, c5, bo, c6, bp, bq, br, c7, c8, aA, bs, bt int32
	var bu, c9, bv, da, bw, bx, by, h, bz, c, db, dc, aB, dd, bA, de int32
	var V, i, df, W, dg, dh, di, dj, dk, L, dl, dm, dn, do, dp, aC int32
	var X, bB, aD, bC, dq, dr, ds, dt, du, dv, dw, aE, dx, bD, aF, aG int32
	var aH, dy, bE, dz, dA, F, dB, bF, dC, dD, bG, aI, dE, bH, dF, dG int32
	var bI, bJ, bK, dH, dI, dJ, dK, dL, dM, N, dN, dO, dP, bL, bM, dQ int32
	var Y, dR, aJ, dS, dT, dU, dV, dW, Z, dX, dY, dZ, d0, aK, aL, bN int32
	var bO, d1, d2, d3, d4, d5, d6, d7, bP, d8, d9, aa, ea, ab, aM, aN int32
	var eb, bQ, bR, ec, ed, bS, ee, ef, eg, eh, ei, ej, ek, ac, el, em int32
	var en, bT, eo, aO, ep, bU, eq, er, es, et, eu, aP, ev, ew, ex, ad int32
	var aQ, bV, ey, ez, eA, eB, eC, eD, eE, bW, eF, eG, aR, eH, bX, bY int32
	var eI, eJ, bZ, eK, eL, eM, eN, eO, eP, eQ, aS, eR, eS, eT, b0, eU int32
	var ae, eV, aT, eW, eX, eY, eZ, e0, af, e1, e2, e3, e4, aU, aV, b1 int32
	var b2, e5, e6, e7, e8, e9, fa, fb, b3, fc, fd, ag, fe, ah, aW, aX int32
	var ff, b4, b5, fg, fh, b6, fi, fj, fk, fl, fm, fn, fo, ai, fp, fq int32
	var fr, b7, fs, b8, ft, b9, aj, ak, al, am, an, ao, ap, G, ca, fu int32
	var fv, fw, cb, fx, fy, fz, aY, aq, cc, fA, cd, ce, H, aZ, fB, ar int32
	var fC, fD, fE, fF, fG, O, fH, fI, fJ, fK, fL, a0, as, cf, a1, cg int32
	var fM, fN, fO, fP, fQ, fR, fS, a2, fT, ch, a3, a4, a5, fU, ci, fV int32
	var fW, I, fX, cj, fY, fZ, ck, a6, f0, cl, f1, f2, cm, cn, co, f3 int32
	var f4, f5, f6, f7, f8, P, f9, ga, gb, cp, gc, a7, gd, a8, ge, gf int32
	var gg, gh, gi, at, gj, gk, gl, gm, a9, ba, cq, cr, gn, gp, gq, gr int32
	var gs, gt, gu, cs, gv, gw, au, gx, bb, bc, bd, gy, ct, cu, gz, gA int32
	var gB, gC, gD, gE, gF, gG, gH, av, gI, gJ, gK, gL, gM, gN, gO, s int32
	var t, u, v, w, x, y, z, A, B, C, D, gP, gQ, gR, gS, gT int32
	var gU, f, gV, gW, gX int32
	var gY, gZ float64
	var g0 int64
	_ = gz
	g = 0
	cv = m.G1
	if cv == 2 {
		goto m
	}
	E = l0
	Q = l1
	be = l2
	bf = g
	R = g
	k = g
	l = g
	n = g
	o = g
	p = g
	q = g
	r = g
n:
	cM = m.G1
	if cM == 2 {
		goto o
	}
	j = g
p:
	cT = m.G1
	if cT == 0 {
		goto q
	}
	e = be
	S = bf
r:
	cV = m.G1
	if cV|S == 0 {
		goto s
	}
	c6 = m.G1
	bp = 0
	if base.B2i32(c6 == bp)|base.B2i32(j == bp) != 0 {
		goto t
	}
u:
	c8 = m.G1
	if c8 == 0 {
		goto v
	}
	aA = E
	bs = Q
	bt = S
	bu = R
w:
	c9 = m.G1
	if c9 != 0 {
		goto x
	}
	bv = aA + 328
	da = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = bv
	bx = da
y:
	by = bw
	h = bt
	bz = bu
	c = bx
z:
	db = m.G1
	if db == 0 {
		goto A
	}
	aB = by
B:
	dd = m.G1
	if dd == 0 {
		goto C
	}
	V = aB
	i = bz
D:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(j == 1) != 0 {
		goto E
	}
	Y = V
F:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
	aO = Y
H:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(j == 3) != 0 {
		goto I
	}
	ae = aO
J:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(j == 4) != 0 {
		goto K
	}
	b8 = ae
L:
	ft = m.G1
	if ft == 0 {
		goto M
	}
	b9 = b8
	aj = k
	ak = l
	al = n
	am = o
	an = p
	ao = q
	ap = r
N:
	G = b9
	ca = c
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = m.G1
	if fu == 0 {
		goto P
	}
	H = G
	aZ = ca
Q:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(j == 5) != 0 {
		goto R
	}
	a7 = aZ
S:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(j == 6) != 0 {
		goto T
	}
U:
	gM = m.G1
	if gM == 0 {
		goto V
	}
b:
	gO = m.G1
	if gO == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 48
	cz = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = cA
	Q = cL
	be = cB
	bf = cC
	R = cD
	k = cE
	l = cF
	n = cG
	o = cH
	p = cI
	q = cJ
	r = cK
	goto n
a:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = D
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = C
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 48
	m.StepsLeft = b
	return 0
o:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	j = cS
	goto p
q:
	cU = m.G0
	bg = cU + -64
	m.G0 = bg
	e = bg
	S = base.B2i32(2 <= uint32(E))
	goto r
s:
	if E != 0 {
		goto X
	}
	bh = 18727888
Y:
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	aw = 0
	bj = *(*int32)(unsafe.Add(a, _consts[45]))
	if bj == aw {
		goto Z
	}
	K = bj
	ax = R
aa:
	if K != 0 {
		goto ab
	}
ac:
	ay = K
	U = K
	az = ax
c:
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if cZ == 1 {
		goto ad
	}
ae:
	if U == 0 {
		goto af
	}
	bn = U + 328
ag:
	c5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = c5
ah:
	by = ay
	h = bi
	bz = az
	c = bo
	goto z
X:
	bh = Q
	goto Y
Z:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = J
	cW = base.B2i32(J == 0)
	if J == 0 {
		ay = J
		U = aw
		az = cW
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(J+28)))
	bk = base.B2i32(T == 0)
	if T == 0 {
		ay = T
		U = aw
		az = bk
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(T+12)))
	K = cX
	ax = bk
	goto aa
ab:
	bl = *(*int32)(unsafe.Add(a, _consts[47]))
	cY = base.B2i32(bl == 0)
	if bl == 0 {
		aA = K
		bs = cY
		bt = bi
		bu = ax
		goto w
	}
	goto ac
ad:
	c0 = *(*int32)(unsafe.Add(a, _consts[48]))
	bm = c0 + 616
	c1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if c1 != 0 {
		bn = bm
		goto ag
	}
	goto ae
af:
	c2 = *(*int32)(unsafe.Add(a, _consts[48]))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+32)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+328)))
	bo = c4
	goto ah
t:
	bq = 0
	br = 1
	m.StepsLeft = b - 1
	Fn8570(m, E, bq, br)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == br {
		s = E
		t = Q
		u = S
		v = R
		w = k
		x = l
		y = n
		z = o
		A = p
		B = q
		C = r
		D = bq
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bw = aA
	bx = bs
	goto y
A:
	dc = *(*int32)(unsafe.Add(a, uint32(c+560)))
	aB = base.B2i32(dc == 0)
	goto B
C:
	if aB != 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+584)))
	if bA == 0 {
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(c+712)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = de
	V = e + 48
	i = bA
	goto D
E:
	W = 0
	dg = m.G1
	if dg == 2 {
		goto ai
	}
	aC = 17007303
	X = V
	bB = W
	aD = W
	bC = W
aj:
	dq = m.G1
	if dq == 2 {
		goto ak
	}
	aE = W
al:
	dx = m.G1
	if dx == 0 {
		goto am
	}
	aG = bB
	aH = bC
an:
	dy = m.G1
	bE = 0
	if base.B2i32(dy == bE)|base.B2i32(aE == bE) != 0 {
		goto ao
	}
	F = aG
ap:
	dB = m.G1
	if dB == 0 {
		goto aq
	}
	aI = aD
ar:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(aE == 1) != 0 {
		goto as
	}
at:
	dG = m.G1
	if dG == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bM = 1
	dQ = m.G1
	if dQ == bM {
		s = V
		t = c
		u = h
		v = i
		w = k
		x = l
		y = n
		z = o
		A = p
		B = q
		C = r
		D = bM
		goto a
	}
	Y = bL
	goto F
ai:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 20
	dk = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(L)))
	dm = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(L)+12))
	do = *(*int32)(unsafe.Add(a, uint32(L)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aC = dl
	X = dp
	bB = dm
	aD = dn
	bC = do
	goto aj
e:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = bK
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aC
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aH
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 20
	bL = 0
	goto d
ak:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	aE = dw
	goto al
am:
	bD = m.G0
	aF = bD - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = X
	aG = bD
	aH = aF
	goto an
ao:
	m.StepsLeft = b - 1
	dz = Fn7527(m, 120)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		bI = aG
		bJ = aD
		bK = 0
		goto e
	}
	F = dz
	goto ap
aq:
	bF = F + 16
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if dC&32 != 0 {
		goto av
	}
	bG = bF
aw:
	aI = bG
	goto ar
av:
	dD = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = dD
	goto aw
as:
	m.StepsLeft = b - 1
	Fn7414(m, F, aI, aC, X)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dF = m.G1
	if dF == bH {
		bI = F
		bJ = aI
		bK = bH
		goto e
	}
	goto at
au:
	m.G0 = aH + 16
	bL = F
	goto d
G:
	aJ = 0
	dS = m.G1
	if dS == 2 {
		goto ax
	}
	aK = h
	aL = Y
	bN = aJ
	bO = aJ
ay:
	d1 = m.G1
	if d1 == 2 {
		goto az
	}
	bP = aJ
aA:
	d8 = m.G1
	if d8 == 0 {
		goto aB
	}
	ab = aL
	aM = bN
	aN = bO
aC:
	eb = m.G1
	bQ = 0
	if base.B2i32(eb == bQ)|base.B2i32(bP == bQ) != 0 {
		goto aD
	}
	bS = ab
aE:
	ee = m.G1
	if ee == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eo = m.G1
	if eo == 1 {
		s = Y
		t = c
		u = h
		v = i
		w = k
		x = l
		y = n
		z = o
		A = p
		B = q
		C = r
		D = 2
		goto a
	}
	aO = bT
	goto H
ax:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 16
	dW = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(Z)))
	dY = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aK = dX
	aL = dY
	bN = d0
	bO = dZ
	goto ay
aG:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aK
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aM
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 16
	bT = 0
	goto f
az:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bP = d7
	goto aA
aB:
	d9 = m.G0
	aa = d9 - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aL
	ea = *(*int32)(unsafe.Add(a, _consts[49]))
	ab = ea
	aM = aa + 12
	aN = aa
	goto aC
aD:
	bR = 1
	m.StepsLeft = b - 1
	ec = Fn8681(m, aK, ab, bR, aM)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == bR {
		goto aG
	}
	bS = ec
	goto aE
aF:
	m.G0 = aN + 16
	bT = bS
	goto f
I:
	bU = 0
	eq = m.G1
	if eq == 2 {
		goto aH
	}
	ad = 17008821
	aQ = 120
	bV = bU
aI:
	ey = m.G1
	if ey == 2 {
		goto aJ
	}
	bW = bU
aK:
	eF = m.G1
	if eF == 0 {
		goto aL
	}
	aR = bV
aM:
	eH = m.G1
	bX = 0
	if base.B2i32(eH == bX)|base.B2i32(bW == bX) != 0 {
		goto aN
	}
	bZ = ad
aO:
	eK = m.G1
	if eK == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eU = m.G1
	if eU == 1 {
		s = aO
		t = c
		u = h
		v = i
		w = k
		x = l
		y = n
		z = o
		A = p
		B = q
		C = r
		D = 3
		goto a
	}
	ae = b0
	goto J
aH:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 12
	eu = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(aP)))
	ew = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ad = ev
	aQ = ew
	bV = ex
	goto aI
aQ:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = bY
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = ad
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aR
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 12
	b0 = 0
	goto g
aJ:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bW = eE
	goto aK
aL:
	eG = *(*int32)(unsafe.Add(a, _consts[5]))
	aR = eG
	goto aM
aN:
	bY = 0
	m.StepsLeft = b - 1
	eI = Fn7521(m, aR, ad, aQ, bY)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto aQ
	}
	bZ = eI
	goto aO
aP:
	b0 = bZ
	goto g
K:
	aT = 0
	eW = m.G1
	if eW == 2 {
		goto aR
	}
	aU = h
	aV = ae
	b1 = aT
	b2 = aT
aS:
	e5 = m.G1
	if e5 == 2 {
		goto aT
	}
	b3 = aT
aU:
	fc = m.G1
	if fc == 0 {
		goto aV
	}
	ah = aV
	aW = b1
	aX = b2
aW:
	ff = m.G1
	b4 = 0
	if base.B2i32(ff == b4)|base.B2i32(b3 == b4) != 0 {
		goto aX
	}
	b6 = ah
aY:
	fi = m.G1
	if fi == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fs = m.G1
	if fs == 1 {
		s = ae
		t = c
		u = h
		v = i
		w = k
		x = l
		y = n
		z = o
		A = p
		B = q
		C = r
		D = 4
		goto a
	}
	b8 = b7
	goto L
aR:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 16
	e0 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(af)))
	e2 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aU = e1
	aV = e2
	b1 = e4
	b2 = e3
	goto aS
a0:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = 0
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aU
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aW
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 16
	b7 = 0
	goto h
aT:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	b3 = fb
	goto aU
aV:
	fd = m.G0
	ag = fd - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aV
	fe = *(*int32)(unsafe.Add(a, _consts[49]))
	ah = fe
	aW = ag + 12
	aX = ag
	goto aW
aX:
	b5 = 1
	m.StepsLeft = b - 1
	fg = Fn8681(m, aU, ah, b5, aW)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == b5 {
		goto a0
	}
	b6 = fg
	goto aY
aZ:
	m.G0 = aX + 16
	b7 = b6
	goto h
M:
	b9 = 0
	aj = c + 568
	ak = c + 588
	al = e + 24
	am = e + 32
	an = c + 580
	ao = c + 584
	ap = c + 576
	goto N
P:
	fv = *(*int32)(unsafe.Add(a, uint32(aj)))
	fw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if fw == 0 {
		aY = G
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ao)))
	fx = *(*int32)(unsafe.Add(a, uint32(an)))
	if cb != fx {
		aY = G
		goto i
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ap)))
	fz = base.I32_rem_u_s(fy+G, cb)
	aY = fz
i:
	aq = fv + aY*104
	cc = 16
	gY = *(*float64)(unsafe.Add(a, uint32(aq+cc)))
	gZ = *(*float64)(unsafe.Add(a, uint32(aq+8)))
	g0 = *(*int64)(unsafe.Add(a, uint32(aq+92)))
	fA = *(*int32)(unsafe.Add(a, uint32(aq+88)))
	*(*int32)(unsafe.Add(a, uint32(al))) = fA
	cd = e + cc
	*(*int64)(unsafe.Add(a, uint32(cd))) = g0
	*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_mul(gZ, float64(1000))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = gY
	ce = G + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	H = ce
	aZ = cd
	goto Q
R:
	ar = 0
	fC = m.G1
	if fC == 2 {
		goto a1
	}
	a0 = 17001305
	as = e
	cf = ar
	a1 = ar
	cg = ar
a2:
	fM = m.G1
	if fM == 2 {
		goto a3
	}
	a2 = ar
a4:
	fT = m.G1
	if fT == 0 {
		goto a5
	}
	a4 = cf
	a5 = cg
a6:
	fU = m.G1
	ci = 0
	if base.B2i32(fU == ci)|base.B2i32(a2 == ci) != 0 {
		goto a7
	}
	I = a4
a8:
	fX = m.G1
	if fX == 0 {
		goto a9
	}
	a6 = a1
ba:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(a2 == 1) != 0 {
		goto bb
	}
bc:
	f2 = m.G1
	if f2 == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gc = m.G1
	if gc == 1 {
		s = H
		t = aZ
		u = h
		v = i
		w = aj
		x = ak
		y = al
		z = am
		A = an
		B = ao
		C = ap
		D = 5
		goto a
	}
	a7 = cp
	goto S
a1:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 20
	fG = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(O)))
	fI = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(O)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(O)+4))
	a0 = fH
	as = fL
	cf = fI
	a1 = fJ
	cg = fK
	goto a2
k:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = co
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(P))) = a0
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = a5
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 20
	cp = 0
	goto j
a3:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	a2 = fS
	goto a4
a5:
	ch = m.G0
	a3 = ch - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = as
	a4 = ch
	a5 = a3
	goto a6
a7:
	m.StepsLeft = b - 1
	fV = Fn7527(m, 120)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		cm = a4
		cn = a1
		co = 0
		goto k
	}
	I = fV
	goto a8
a9:
	cj = I + 16
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if fY&32 != 0 {
		goto be
	}
	ck = cj
bf:
	a6 = ck
	goto ba
be:
	fZ = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = fZ
	goto bf
bb:
	m.StepsLeft = b - 1
	Fn7414(m, I, a6, a0, as)
	a = m.M
	b = m.StepsLeft
	cl = 1
	f1 = m.G1
	if f1 == cl {
		cm = I
		cn = a6
		co = cl
		goto k
	}
	goto bc
bd:
	m.G0 = a5 + 16
	cp = I
	goto j
T:
	a8 = 0
	ge = m.G1
	if ge == 2 {
		goto bg
	}
	a9 = h
	ba = a7
	cq = a8
	cr = a8
bh:
	gn = m.G1
	if gn == 2 {
		goto bi
	}
	cs = a8
bj:
	gv = m.G1
	if gv == 0 {
		goto bk
	}
	bb = ba
	bc = cq
	bd = cr
bl:
	gy = m.G1
	ct = 0
	if base.B2i32(gy == ct)|base.B2i32(cs == ct) != 0 {
		goto bm
	}
bn:
	gB = m.G1
	if gB == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gL = m.G1
	if gL == 1 {
		s = H
		t = a7
		u = h
		v = i
		w = aj
		x = ak
		y = al
		z = am
		A = an
		B = ao
		C = ap
		D = 6
		goto a
	}
	goto U
bg:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 16
	gi = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(at)))
	gk = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(at)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(at)+12))
	a9 = gj
	ba = gk
	cq = gm
	cr = gl
	goto bh
bp:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = 0
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a9
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bc
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 16
	goto l
bi:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cs = gu
	goto bj
bk:
	gw = m.G0
	au = gw - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = ba
	gx = *(*int32)(unsafe.Add(a, _consts[49]))
	bb = gx
	bc = au + 12
	bd = au
	goto bl
bm:
	cu = 1
	m.StepsLeft = b - 1
	gz = Fn8681(m, a9, bb, cu, bc)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == cu {
		goto bp
	}
	goto bn
bo:
	m.G0 = bd + 16
	goto l
V:
	gN = base.B2i32(H != i)
	if H != i {
		G = H
		ca = gN
		goto O
	}
	goto b
W:
	m.G0 = e - -64
	m.StepsLeft = b
	return 2
}
func Fn4652(m *base.Module, l0 int32, l1 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, bD, bE, bF, bG, bH, g, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, c, b, ad, ae, af, ag, ah, ai, aj, ak, al, bT, bU, bV int32
	var bW, bX, bY, bZ, am, b0, an, F, ao, w, ap, aq, b1, ar, b2, as int32
	var G, at, j, k, H, r, I, J, x, K, b3, au, y, av, aw, b4 int32
	var ax, ay, L, d, az, b5, b6, z, aA, aB, A, aC, aD, aE, aF, aG int32
	var l, aH, s, N, b7, O, b8, b9, aI, aJ, ca, aK, P, aL, aM, aN int32
	var aO, aP, cb, aQ, cc, aR, cd, ce, aS, Q, t, R, cf, aT, cg, B int32
	var S, T, U, V, ch, aU, ci, cj, ck, cl, aV, n, cm, aW, aX, cn int32
	var aY, aZ, W, e, a0, co, cp, C, a1, a2, D, a3, a4, a5, a6, a7 int32
	var o, a8, u, X, cq, Y, cr, cs, a9, ba, ct, bb, Z, bc, bd, be int32
	var bf, bg, cu, bh, cv, bi, cw, cx, bj, aa, q, cy, cz, cA, bk, E int32
	var p, cB, bl, cC, cD, v, bm, cE, bn, bo, ab, bp, bq, cF, cG, br int32
	var cH, bs, bt, cI, cJ, cK, cL, cM, cN, cO, h, cP, cQ, cR int32
	var cS, bu, bv, bw, bx, by, cT, bz, bA, bB, ac, bC float64
	var cU, cV int64
	_ = ci
	i = 0
	bD = m.G1
	if bD == 2 {
		goto f
	}
	c = l0
	b = l1
	ad = i
	ae = i
	af = i
	ag = i
	ah = i
	ai = i
	aj = i
	ak = i
	al = i
g:
	bT = m.G1
	if bT == 2 {
		goto h
	}
	am = i
i:
	b0 = m.G1
	if b0 == 0 {
		goto j
	}
	j = ad
	k = af
	H = ag
	r = ah
	I = ai
	J = aj
	x = ak
	K = al
k:
	b3 = m.G1
	if b3 == 0 {
		goto l
	}
	B = j
	S = ae
	T = H
	U = I
	V = J
m:
	ch = m.G1
	aU = 0
	if base.B2i32(ch == aU)|base.B2i32(am == aU) != 0 {
		goto n
	}
o:
	ck = m.G1
	if ck == 0 {
		goto p
	}
	aV = B
q:
	n = aV
b:
	cm = m.G1
	if cm == 0 {
		goto r
	}
a:
	m.StepsLeft = f
	return
f:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 44
	bH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+40))
	c = bI
	b = bJ
	ad = bK
	ae = bS
	af = bM
	ag = bL
	ah = bN
	ai = bO
	aj = bP
	ak = bQ
	al = bR
	goto g
s:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = S
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 44
	m.StepsLeft = f
	return
h:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	am = bZ
	goto i
j:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+16))))
	if an&8192 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ao = 0
	w = *(*int32)(unsafe.Add(a, uint32(b+84)))
	ap = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aq = *(*int32)(unsafe.Add(a, _consts[50]))
	b1 = base.B2i32(aq == c)
	if aq == c {
		goto t
	}
	ar = 18697468
u:
	b2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	G = base.I32_div_u_s(b2, as)
	cS = *(*float64)(unsafe.Add(a, _consts[51]))
	if uint32(G) < uint32(w) {
		goto v
	}
	at = G
w:
	j = F + ap
	k = base.I32_trunc_sat_f64_u(base.F64_mul(cS, base.F64_convert_i32_u(at)))
	H = an & 128
	r = w
	I = as
	J = b1
	x = base.B2i32(F == ao)&base.B2i32(w != ao) | base.B2i32(uint32(F) < uint32(ap))
	K = G
	goto k
t:
	ar = 18697464
	goto u
v:
	at = w
	goto w
l:
	if H != 0 {
		n = j
		goto b
	}
	if J != 0 {
		n = j
		goto b
	}
	if x == 0 {
		n = j
		goto b
	}
	if uint32(j) < uint32(r) {
		goto x
	}
	bu = float64(0)
y:
	bv = *(*float64)(unsafe.Add(a, _consts[52]))
	bw = base.F64_mul(bu, bv)
	bx = base.F64_sub(float64(1), bv)
	au = base.I32_div_s(int32(524288), I)
	if base.F64_lt(bw, base.F64_mul(bx, base.F64_convert_i32_u(au))) != 0 {
		goto z
	}
	y = au
A:
	if uint32(y) <= uint32(j) {
		t = j
		goto c
	}
	av = c + 468
	aw = c + 464
	b4 = base.I32_div_s(b-c-24, int32(11))
	ax = b + 80
	ay = b + 84
	L = j
B:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	d = *(*int32)(unsafe.Add(a, uint32(av)))
	if d == 0 {
		t = L
		goto c
	}
	az = d + 40
	b5 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(av))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = b6 - 1
	z = d + 28
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aB = aA & 231
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(d+32))) = b
	cU = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(d+8))) = cU
	A = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	*(*uint16)(unsafe.Add(a, uint32(d+16))) = uint16(A)
	aC = 4
	aD = *(*int32)(unsafe.Add(a, uint32(d+44)))
	aE = aD + aC
	aF = base.I32_rem_u_s(aE, A)
	if aF != 0 {
		goto C
	}
	aG = 0
D:
	l = aG + aE
	*(*int32)(unsafe.Add(a, uint32(d+aC))) = l
	aH = d + 18
	s = base.I32_div_u_s(aD-l+65536, A)
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(s)
	N = 0
	base.MemoryFill(m, d+60, N, int32(256))
	base.MemoryFill(m, d+2108, N, int32(512))
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	O = s * b7
	if aA&32 == N {
		goto E
	}
	aI = s
	aJ = aB
F:
	ca = aJ & 223
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ca)
	aK = 52
	P = d + aK
	*(*int32)(unsafe.Add(a, uint32(P))) = b + 56
	aL = b + 60
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(d+56))) = aM
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*uint16)(unsafe.Add(a, uint32(d+20))) = uint16(s)
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(l+8))) = aN
	aO = 4
	*(*int32)(unsafe.Add(a, uint32(l+aO))) = l + O
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	*(*int32)(unsafe.Add(a, uint32(aM))) = P
	aP = b + aK
	cb = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = d
	*(*int32)(unsafe.Add(a, uint32(az))) = cb
	aQ = b + aO
	cc = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cc + aR
	*(*int32)(unsafe.Add(a, uint32(aL))) = P
	cd = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = cd + aR
	ce = *(*int32)(unsafe.Add(a, uint32(ay)))
	aS = 65535
	*(*int32)(unsafe.Add(a, uint32(ay))) = ce + aI&aS
	Q = s&aS + L
	if uint32(Q) < uint32(y) {
		L = Q
		goto B
	}
	t = Q
c:
	if uint32(y) <= uint32(t) {
		n = t
		goto b
	}
	R = c + 548
	cf = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 65536
	aT = b + 84
	cg = *(*int32)(unsafe.Add(a, uint32(aT)))
	B = t
	S = cg
	T = R
	U = aT
	V = cf
	goto m
x:
	bu = base.F64_convert_i32_u(r - j)
	goto y
z:
	y = base.I32_trunc_sat_f64_u(base.F64_div(bw, bx))
	goto A
C:
	aG = A - aF
	goto D
E:
	if O != 0 {
		goto G
	}
H:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	aI = b9
	aJ = b8
	goto F
G:
	base.MemoryFill(m, l, int32(0), O)
	goto H
n:
	m.StepsLeft = f - 1
	ci = Fn4634(m, c, b)
	a = m.M
	f = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto s
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(T))) = V
	cl = *(*int32)(unsafe.Add(a, uint32(U)))
	aV = cl + (B - S)
	goto q
r:
	if x&base.B2i32(uint32(n) < uint32(k)) == 0 {
		goto a
	}
	if uint32(k) <= uint32(n) {
		q = n
		goto d
	}
	aW = c + 468
	aX = c + 464
	cn = base.I32_div_s(b-c-24, int32(11))
	aY = b + 80
	aZ = b + 84
	W = n
I:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	e = *(*int32)(unsafe.Add(a, uint32(aW)))
	if e == 0 {
		q = W
		goto d
	}
	a0 = e + 40
	co = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cp - 1
	C = e + 28
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	a2 = a1 & 231
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(e+32))) = b
	cV = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = cV
	D = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	*(*uint16)(unsafe.Add(a, uint32(e+16))) = uint16(D)
	a3 = 4
	a4 = *(*int32)(unsafe.Add(a, uint32(e+44)))
	a5 = a4 + a3
	a6 = base.I32_rem_u_s(a5, D)
	if a6 != 0 {
		goto J
	}
	a7 = 0
K:
	o = a7 + a5
	*(*int32)(unsafe.Add(a, uint32(e+a3))) = o
	a8 = e + 18
	u = base.I32_div_u_s(a4-o+65536, D)
	*(*uint16)(unsafe.Add(a, uint32(a8))) = uint16(u)
	X = 0
	base.MemoryFill(m, e+60, X, int32(256))
	base.MemoryFill(m, e+2108, X, int32(512))
	cq = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	Y = u * cq
	if a1&32 == X {
		goto L
	}
	a9 = u
	ba = a2
M:
	ct = ba & 223
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ct)
	bb = 52
	Z = e + bb
	*(*int32)(unsafe.Add(a, uint32(Z))) = b + 56
	bc = b + 60
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(e+56))) = bd
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*uint16)(unsafe.Add(a, uint32(e+20))) = uint16(u)
	be = 0
	*(*int32)(unsafe.Add(a, uint32(o+8))) = be
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(o+bf))) = o + Y
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	*(*int32)(unsafe.Add(a, uint32(bd))) = Z
	bg = b + bb
	cu = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = e
	*(*int32)(unsafe.Add(a, uint32(a0))) = cu
	bh = b + bf
	cv = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = cv + bi
	*(*int32)(unsafe.Add(a, uint32(bc))) = Z
	cw = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cw + bi
	cx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	bj = 65535
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cx + a9&bj
	aa = u&bj + W
	if uint32(aa) < uint32(k) {
		W = aa
		goto I
	}
	q = aa
d:
	if uint32(k) <= uint32(q) {
		goto a
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	if cy&8 != 0 {
		goto N
	}
O:
	bk = *(*int32)(unsafe.Add(a, uint32(c+548)))
	E = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	if uint32(E*k) <= uint32(bk) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+84)))
	by = *(*float64)(unsafe.Add(a, _consts[52]))
	if base.F64_eq(by, float64(0)) != 0 {
		goto P
	}
	if p == 0 {
		goto Q
	}
	bz = *(*float64)(unsafe.Add(a, _consts[54]))
	bA = base.F64_convert_i32_u(p)
	bB = base.F64_div(base.F64_convert_i32_u(p-q), base.F64_mul(base.F64_sub(float64(1), by), bA))
	if base.F64_lt(bz, bB) != 0 {
		goto R
	}
	ac = bB
S:
	if base.F64_lt(ac, float64(1)) != 0 {
		goto T
	}
	bC = ac
U:
	v = base.I32_trunc_sat_f64_u(base.F64_mul(bC, bA))
e:
	bm = *(*int32)(unsafe.Add(a, _consts[55]))
	if bm != 0 {
		goto V
	}
	ab = v
W:
	if p == ab {
		goto X
	}
	bp = ab - p
Y:
	*(*int32)(unsafe.Add(a, uint32(c+548))) = bk + E*bp
	m.StepsLeft = f
	return
J:
	a7 = D - a6
	goto K
L:
	if Y != 0 {
		goto Z
	}
aa:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	a9 = cs
	ba = cr
	goto M
Z:
	base.MemoryFill(m, o, int32(0), Y)
	goto aa
ab:
	if uint32(r) < uint32(K) {
		goto a
	}
	bq = int32(uint32(k*7) >> 3)
	if uint32(bq) <= uint32(q) {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c+548)))
	cG = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	if uint32(cG*(bq-q)) <= uint32(cF) {
		goto a
	}
	br = c + 784
	cH = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(br))) = cH | bs
	bt = b + 8
	cI = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = cI + bs
	goto a
N:
	cz = *(*int32)(unsafe.Add(a, uint32(c+712)))
	cA = *(*int32)(unsafe.Add(a, uint32(c+788)))
	if 2 < uint32(cz-cA) {
		goto ab
	}
	goto O
P:
	cT = *(*float64)(unsafe.Add(a, _consts[54]))
	v = base.I32_trunc_sat_f64_u(base.F64_mul(cT, base.F64_convert_i32_u(p)))
	goto e
Q:
	cB = *(*int32)(unsafe.Add(a, _consts[50]))
	if cB == c {
		goto ac
	}
	bl = 18697468
ad:
	cC = *(*int32)(unsafe.Add(a, uint32(bl)))
	cD = base.I32_div_u_s(cC, E)
	v = cD
	goto e
ac:
	bl = 18697464
	goto ad
R:
	ac = bz
	goto S
T:
	bC = float64(1.1)
	goto U
V:
	cE = base.I32_div_u_s(bm, E)
	bn = cE + p
	if uint32(v) < uint32(bn) {
		goto ae
	}
	bo = bn
af:
	ab = bo
	goto W
ae:
	bo = v
	goto af
X:
	bp = 1
	goto Y
}
func Fn5019(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, a6, a7, a8, a9, ba, w, bb, bc, bd, be, j, c, ap, aq, bf int32
	var bg, bh, bi, bj, bk, bl, e, bm, bn, Q, r, k, bo, R, s, bp int32
	var ar, S, bq, as, br, bs, t, at, au, d, x, bt, av, bu, bv, bw int32
	var T, bx, by, U, aw, y, V, bz, bA, bB, n, ax, bC, o, bD, bE int32
	var bF, bG, ay, W, bH, z, bI, X, bJ, bK, bL, bM, bN, A, bO, bP int32
	var bQ, bR, B, Y, az, aA, bS, bT, bU, bV, bW, bX, bY, aB, bZ, b0 int32
	var b1, Z, aa, b2, aC, b3, b4, aD, b5, b6, b7, b8, b9, ca, cb, C int32
	var cc, cd, ce, aE, cf, D, cg, ab, E, ch, F, ci, ac, cj, ck, cl int32
	var cm, cn, aF, co, cp, G, aG, cq, cr, cs, ct, cu, cv, cw, aH, cx int32
	var aI, l, aJ, cy, cz, cA, aK, cB, cC, ad, cD, aL, cE, cF, cG, cH int32
	var cI, cJ, cK, aM, cL, cM, cN, aN, cO, aO, cP, cQ, aP, p, aQ, cR int32
	var aR, cS, cT, aS, cU, H, I, cV, cW, cX, aT, cY, aU, ae, af, ag int32
	var cZ, q, u, v, c0, c1, c2, aV, ah, ai, c3, c4, J, c5, c6, c7 int32
	var aj, K, L, c8, ak, c9, da, db, dc, dd, aW, de, df, aX, aY, dg int32
	var dh, di, dj, dk, dl, dm, aZ, dn, do, al, a0, am, an, dp, a1, dq int32
	var dr, ds, dt, du, dv, dw, dx, a2, dy, dz, dA, dB, dC, dD, N, dE int32
	var dF, dG, a3, a4, a5, dH, dI, ao, dJ, dK, dL, f, g, h, i, dM int32
	var dN, dO, dP, dQ, dR, O, dS, dT, dU int32
	P = 0
	a6 = m.G1
	if a6 == 2 {
		goto j
	}
	j = l0
	c = l1
	ap = P
	aq = P
k:
	bf = m.G1
	if bf == 2 {
		goto l
	}
	e = P
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	r = ap
	k = aq
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	s = r
q:
	bp = m.G1
	if s != 0 {
		goto r
	}
	ar = 1
s:
	S = 0
	bq = m.G1
	if base.B2i32(bq == S)|base.B2i32(e == S) != 0 {
		goto t
	}
	as = S
u:
	if as != 0 {
		goto v
	}
w:
	bs = m.G1
	if bs == 0 {
		goto x
	}
	d = j
	x = s
y:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
A:
	bv = m.G1
	if bv == 0 {
		goto B
	}
	T = x
C:
	bx = m.G1
	if bx == 0 {
		goto D
	}
	V = T
E:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	n = c
G:
	ax = 1
	bC = m.G1
	if bC != 0 {
		goto H
	}
	o = base.B2i32(n&ax == 0)
I:
	bD = m.G1
	if o|bD == 0 {
		W = n >> (uint(ax) % 32)
		goto J
	}
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	ay = n
L:
	W = ay
J:
	bH = m.G1
	if bH == 0 {
		goto M
	}
	z = W
N:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
	D = z
P:
	cg = m.G1
	if cg == 0 {
		goto Q
	}
	ab = D
	E = o
c:
	ch = m.G1
	if ch != 0 {
		goto R
	}
	F = k + 4
S:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(e == 5) != 0 {
		goto T
	}
	aO = F
U:
	cP = m.G1
	if cP == 0 {
		goto V
	}
	aP = aO
W:
	p = aP
	aQ = E
X:
	cR = m.G1
	if cR == 0 {
		goto Y
	}
	H = p
	I = aQ
Z:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
ab:
	cX = m.G1
	if cX == 0 {
		goto ac
	}
	aU = d
ad:
	ae = aU
	af = H
	ag = I
d:
	cZ = m.G1
	if cZ == 0 {
		goto ae
	}
	q = ae
	u = af
	v = ag
b:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(e == 7) != 0 {
		goto af
	}
ag:
	c2 = m.G1
	if c2 == 0 {
		goto ah
	}
	aV = q
	ah = u
	ai = v
ai:
	c3 = m.G1
	if c3 == 0 {
		goto aj
	}
	J = aV
ak:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(e == 8) != 0 {
		goto al
	}
am:
	c7 = m.G1
	if c7 == 0 {
		goto an
	}
	aj = J
	K = ah
	L = ai
ao:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 9) != 0 {
		goto ap
	}
aq:
	dC = m.G1
	if dC == 0 {
		goto ar
	}
	N = aj
as:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(e == 10) != 0 {
		goto at
	}
au:
	dG = m.G1
	if dG == 0 {
		goto av
	}
	a3 = N
	a4 = K
	a5 = L
aw:
	dH = m.G1
	if dH == 0 {
		goto ax
	}
	ao = a3
ay:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(e == 11) != 0 {
		goto az
	}
aA:
	dL = m.G1
	if dL == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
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
	j = bb
	c = be
	ap = bc
	aq = bd
	goto k
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = i
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(O))) = f
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = k
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 16
	m.StepsLeft = b
	return 0
l:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	e = bl
	goto m
n:
	bn = m.G0
	Q = bn - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c
	r = base.B2i32(j == 0)
	k = Q
	goto o
p:
	if r != 0 {
		q = j
		u = c
		v = r
		goto b
	}
	if j&3 != 0 {
		q = j
		u = c
		v = r
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if R&2048 != 0 {
		q = j
		u = c
		v = R
		goto b
	}
	s = base.B2i32(R&16415 != 16389)
	goto q
r:
	ar = bp
	goto s
t:
	as = ar
	goto u
v:
	m.StepsLeft = b - 1
	Fn7533(m, j)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		f = j
		g = c
		h = s
		i = 0
		goto a
	}
	goto w
x:
	t = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if t == 0 {
		aV = t
		ah = c
		ai = s
		goto ai
	}
	at = *(*int32)(unsafe.Add(a, uint32(t+8)))
	au = base.B2i32(at < 0)
	if at < 0 {
		aj = t
		K = c
		L = au
		goto ao
	}
	d = t
	x = au
	goto y
z:
	m.StepsLeft = b - 1
	Fn4985(m, d)
	a = m.M
	b = m.StepsLeft
	av = 1
	bu = m.G1
	if bu == av {
		f = d
		g = c
		h = x
		i = av
		goto a
	}
	goto A
B:
	bw = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if bw != 0 {
		a3 = d
		a4 = c
		a5 = x
		goto aw
	}
	T = base.B2i32(c == 0)
	goto C
D:
	if T != 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = by & 31
aC:
	y = aw - 10
	switch y {
	case 0, 11:
	default:
		ab = c
		E = y
		goto c
	case 7:
		ae = d
		af = c
		ag = y
		goto d
	}
	V = y
	goto E
e:
	U = base.I32_rotl(c, int32(31))
	switch U {
	case 0, 3, 5:
		ab = c
		E = U
		goto c
	case 1:
		ae = d
		af = c
		ag = U
		goto d
	default:
	}
	aw = c&1 | 20
	goto aC
F:
	m.StepsLeft = b - 1
	bA = Fn5885(m, c, 513)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		f = d
		g = c
		h = V
		i = 2
		goto a
	}
	n = bA
	goto G
H:
	o = V
	goto I
K:
	m.StepsLeft = b - 1
	bF = Fn5870(m, n)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		f = d
		g = n
		h = o
		i = 3
		goto a
	}
	ay = bF
	goto L
M:
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(W)
	z = k + 3
	goto N
O:
	X = 0
	bJ = m.G1
	if bJ == 2 {
		goto aD
	}
	B = z
	Y = 1
	az = X
	aA = X
aE:
	bS = m.G1
	if bS == 2 {
		goto aF
	}
	aB = X
aG:
	bZ = m.G1
	if bZ == 0 {
		goto aH
	}
	Z = az
	aa = aA
aI:
	b2 = m.G1
	aC = 0
	if base.B2i32(b2 == aC)|base.B2i32(aB == aC) != 0 {
		goto aJ
	}
	aD = B
aK:
	b5 = m.G1
	if b5 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cf = m.G1
	if cf == 1 {
		f = d
		g = z
		h = o
		i = 4
		goto a
	}
	D = aE
	goto P
aD:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 16
	bN = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	bP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bO
	Y = bP
	az = bR
	aA = bQ
	goto aE
aM:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Z
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	aE = 0
	goto f
aF:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aB = bY
	goto aG
aH:
	b0 = *(*int32)(unsafe.Add(a, _consts[37]))
	b1 = *(*int32)(unsafe.Add(a, _consts[5]))
	Z = b1
	aa = b0
	goto aI
aJ:
	m.StepsLeft = b - 1
	b3 = Fn7496(m, Z, B, Y, aa)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto aM
	}
	aD = b3
	goto aK
aL:
	aE = aD
	goto f
Q:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = D
	p = D
	aQ = o
	goto X
R:
	F = ab
	goto S
T:
	ac = 0
	cj = m.G1
	if cj == 2 {
		goto aN
	}
	G = F
	aG = ac
aO:
	cq = m.G1
	if cq == 2 {
		goto aP
	}
	aH = ac
aQ:
	cx = m.G1
	if cx == 0 {
		goto aR
	}
	l = aG
	aJ = ac
aS:
	cy = m.G1
	if cy == 0 {
		goto aT
	}
aU:
	cA = m.G1
	aK = 0
	if base.B2i32(cA == aK)|base.B2i32(aH == aK) != 0 {
		goto aV
	}
	ad = l
aW:
	cD = m.G1
	if cD == 0 {
		goto aX
	}
aY:
	aL = ad
aZ:
	cE = m.G1
	if cE == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cO = m.G1
	if cO == 1 {
		f = d
		g = F
		h = E
		i = 5
		goto a
	}
	aO = aN
	goto U
aN:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 8
	cn = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aF)))
	cp = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	G = co
	aG = cp
	goto aO
a1:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = G
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = l
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	aN = 0
	goto g
aP:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aH = cw
	goto aQ
aR:
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	l = aI
	aJ = base.B2i32(aI == 0)
	goto aS
aT:
	if aJ != 0 {
		goto h
	}
	if l&3 != 0 {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if cz&31 == 5 {
		aL = l
		goto aZ
	}
h:
	goto aU
aV:
	m.StepsLeft = b - 1
	cB = Fn6063(m, l, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto a1
	}
	ad = cB
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(G))) = ad
	goto aY
a0:
	aN = aL
	goto g
V:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aP = cQ
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	aR = p + 16
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if cS&32 != 0 {
		goto a2
	}
	aS = aR
a3:
	cU = *(*int32)(unsafe.Add(a, uint32(p+12)))
	H = cU
	I = aS
	goto Z
a2:
	cT = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cT
	goto a3
aa:
	m.StepsLeft = b - 1
	Fn5020(m, I, H, d)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		f = d
		g = H
		h = I
		i = 6
		goto a
	}
	goto ab
ac:
	aT = k + 12
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aT
	cY = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cY
	goto ad
ae:
	m.G0 = k + 16
	m.StepsLeft = b
	return 2
af:
	m.StepsLeft = b - 1
	Fn4072(m, q)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		f = q
		g = u
		h = v
		i = 7
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	c4 = *(*int32)(unsafe.Add(a, _consts[56]))
	J = c4
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3962(m, J, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		f = J
		g = ah
		h = ai
		i = 8
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	ak = 0
	c9 = m.G1
	if c9 == 2 {
		goto a4
	}
	aX = ak
	aY = ak
a5:
	dg = m.G1
	if dg == 2 {
		goto a6
	}
	aZ = ak
a7:
	dn = m.G1
	if dn == 0 {
		goto a8
	}
	am = aX
	an = aY
a9:
	dp = m.G1
	a1 = 0
	if base.B2i32(dp == a1)|base.B2i32(aZ == a1) != 0 {
		goto ba
	}
bb:
	dr = m.G1
	if dr == 0 {
		goto bc
	}
i:
	dB = m.G1
	if dB == 1 {
		f = aj
		g = K
		h = L
		i = 9
		goto a
	}
	goto aq
a4:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 8
	dd = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(aW)))
	df = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aX = df
	aY = de
	goto a5
bd:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = an
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = am
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 8
	goto i
a6:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aZ = dm
	goto a7
a8:
	do = m.G0
	al = do - 16
	m.G0 = al
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a0
	am = a0
	an = al
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn8056(m, am)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto bd
	}
	goto bb
bc:
	m.G0 = an + 16
	goto i
ar:
	dD = *(*int32)(unsafe.Add(a, _consts[56]))
	N = dD
	goto as
at:
	m.StepsLeft = b - 1
	Fn3962(m, N, 17962768, 0)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		f = N
		g = K
		h = L
		i = 10
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	dI = *(*int32)(unsafe.Add(a, _consts[56]))
	ao = dI
	goto ay
az:
	m.StepsLeft = b - 1
	Fn3962(m, ao, 16922212, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		f = ao
		g = a4
		h = a5
		i = 11
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bM, bN, bO, bP, bQ, e, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var f, c, w, ag, aN, aO, aP, aQ, O, b0, b1, b2, b3, b4, b5, b6 int32
	var g, b7, b8, aR, ah, ai, h, b9, aj, aS, ca, aT, ak, aU, cb, cc int32
	var F, aV, aW, al, am, an, P, cd, aX, ao, ce, cf, cg, ch, ci, aY int32
	var cj, ck, B, aZ, cl, cm, cn, co, cp, cq, cr, ap, cs, a0, Q, a1 int32
	var ct, R, cu, a2, cv, cw, aq, cx, G, a3, cy, cz, ar, cA, cB, a4 int32
	var cC, a5, cD, a6, a7, a8, cE, cF, cG, cH, cI, cJ, a9, cK, cL, cM int32
	var as, cN, ba, i, l, S, T, cO, cP, bb, U, at, au, av, aw, cQ int32
	var bc, cR, cS, bd, H, be, j, x, cT, ax, V, y, cU, ay, az, aA int32
	var W, cV, bf, cW, cX, cY, cZ, c0, c1, c2, n, c3, c4, c5, c6, c7 int32
	var c8, c9, bg, da, bh, db, dc, dd, bi, de, df, bj, bk, dg, dh, di int32
	var dj, dk, dl, bl, dm, dn, do, dp, dq, bm, dr, I, ds, bn, dt, bo int32
	var bp, du, X, aB, bq, aC, Y, aD, aE, dv, aF, dw, dx, dy, dz, dA int32
	var br, dB, dC, Z, bs, dD, dE, dF, dG, dH, dI, dJ, bt, dK, bu, C int32
	var bv, dL, dM, dN, bw, dO, dP, bx, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var by, dY, dZ, d0, d1, d2, d3, bz, d, z, aG, o, d4, bA, aH, d5 int32
	var d6, d7, aI, d8, J, aa, ab, ac, d9, bB, ad, D, K, E, ea, ae int32
	var L, eb, ec, N, ed, bC, ee, bD, ef, eg, aJ, eh, bE, ei, af, ej int32
	var ek, el, bF, em, bG, bH, bI, bJ, bK, aK, en, aL, eo, ep, aM, bL int32
	var eq, er, es, p, q, r, s, t, u, v, et, eu, ev, ew, ex, ey int32
	var k, ez, eA, eB int32
	A = 0
	bM = m.G1
	if bM == 2 {
		goto m
	}
	f = l0
	c = l1
	w = l2
	ag = l3
	aN = A
	aO = A
	aP = A
	aQ = A
	O = A
n:
	b0 = m.G1
	if b0 == 2 {
		goto o
	}
	g = A
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	ah = aN
	ai = aO
	h = aP
r:
	b9 = m.G1
	if b9 == 0 {
		goto s
	}
	al = ah
	am = ai
	an = aQ
	P = O
t:
	cd = m.G1
	aX = 0
	if base.B2i32(cd == aX)|base.B2i32(g == aX) != 0 {
		goto u
	}
	ba = an
v:
	i = al
	l = am
	S = ba
	T = P
e:
	cO = m.G1
	if cO == 0 {
		goto w
	}
	bb = f
x:
	U = bb
	at = i
	au = l
	av = S
	aw = T
y:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
A:
	cS = m.G1
	if cS == 0 {
		goto B
	}
	bd = U
	H = at
	be = au
	j = av
	x = aw
C:
	cT = m.G1
	if cT == 0 {
		goto D
	}
	V = bd
	y = be
E:
	cU = m.G1
	if cU == 0 {
		goto F
	}
	aA = V
	W = H
G:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(g == 2) != 0 {
		goto H
	}
	I = aA
I:
	ds = m.G1
	if ds == 0 {
		goto J
	}
	bo = I
	bp = W
K:
	du = m.G1
	if du == 0 {
		goto L
	}
	aC = bo
	Y = c
	aD = bp
	aE = y
M:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
O:
	d2 = m.G1
	if d2 == 0 {
		goto P
	}
	bz = aE
Q:
	d = aC
	z = Y
	aG = aD
	o = bz
f:
	d4 = m.G1
	if d4 == 0 {
		goto R
	}
	aH = aG
S:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 4) != 0 {
		goto T
	}
	aI = aH
U:
	d8 = m.G1
	if d8 == 0 {
		ad = d
		D = z
		K = aI
		E = o
		goto b
	}
	J = d
	aa = z
	ab = aI
	ac = o
c:
	d9 = m.G1
	if d9 == 0 {
		goto V
	}
	bB = ab
W:
	ad = J
	D = aa
	K = bB
	E = ac
b:
	ea = m.G1
	if ea == 0 {
		goto X
	}
	ae = ad
	L = K
Y:
	eb = m.G1
	if eb == 0 {
		goto Z
	}
	N = ae
aa:
	ed = m.G1
	if N != 0 {
		goto ab
	}
	bC = 1
ac:
	if bC != 0 {
		goto ad
	}
	bE = N
ae:
	ei = m.G1
	if ei != 0 {
		goto af
	}
	af = h + 12
ag:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 6) != 0 {
		goto ah
	}
	bF = af
ai:
	em = m.G1
	if em == 0 {
		goto aj
	}
	bI = bF
	bJ = L
ak:
	bK = bI
	aK = bJ
al:
	en = m.G1
	if en == 0 {
		goto am
	}
	aM = bK
	bL = E
an:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(g == 7) != 0 {
		goto ao
	}
ap:
	es = m.G1
	if es == 0 {
		goto aq
	}
ar:
	m.StepsLeft = b
	return
m:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 36
	bQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = bR
	c = bZ
	w = bS
	ag = bT
	aN = bU
	aO = bV
	aP = bW
	aQ = bX
	O = bY
	goto n
a:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = v
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = u
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 36
	m.StepsLeft = b
	return
o:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	g = b6
	goto p
q:
	b8 = m.G0
	aR = b8 - 16
	m.G0 = aR
	ah = base.B2i32(f <= 0)
	ai = 1
	h = aR
	goto r
s:
	if ah == 0 {
		goto as
	}
	F = 0
	aV = 2
	if F <= f {
		i = F
		l = F
		S = aV
		T = O
		goto e
	}
	U = f
	at = F
	au = F
	av = aV
	aw = O
	goto y
at:
	aW = f - 1
	al = aW
	am = base.B2i32(aW != 0)
	an = aj
	P = aS
	goto t
as:
	aj = 2
	aS = *(*int32)(unsafe.Add(a, uint32(f<<(uint(aj)%32)+c-4)))
	ca = m.G0
	aT = 16
	ak = ca - aT
	m.G0 = ak
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aU
	cb = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	m.StepsLeft = b - 1
	cc = Fn8556(m, cb)
	a = m.M
	b = m.StepsLeft
	m.G0 = ak + aT
	if cc != 0 {
		goto at
	}
	i = f
	l = ai
	S = aj
	T = aS
	goto e
u:
	ao = 0
	ce = m.G1
	if ce == 2 {
		goto au
	}
	B = P
	aZ = ao
av:
	cl = m.G1
	if cl == 2 {
		goto aw
	}
	ap = ao
ax:
	cs = m.G1
	if cs == 0 {
		goto ay
	}
	Q = aZ
	a1 = ao
az:
	ct = m.G1
	if ct == 0 {
		goto aA
	}
	R = Q
aB:
	cu = m.G1
	a2 = 0
	if base.B2i32(cu == a2)|base.B2i32(ap == a2) != 0 {
		goto aC
	}
	aq = B
aD:
	cx = m.G1
	if cx == 0 {
		goto aE
	}
	G = aq
	a3 = R
aF:
	cy = m.G1
	if cy == 0 {
		goto aG
	}
	ar = a3
aH:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(ap == 1) != 0 {
		goto aI
	}
	a5 = G
aJ:
	cD = m.G1
	if cD == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cN = m.G1
	if cN == 1 {
		p = f
		q = c
		r = al
		s = am
		t = an
		u = P
		v = 0
		goto a
	}
	ba = as
	goto v
au:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 8
	ci = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(aY)))
	ck = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	B = cj
	aZ = ck
	goto av
g:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = a8
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = a6
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a7
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	as = 0
	goto d
aw:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	ap = cr
	goto ax
ay:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	Q = a0
	a1 = a0 & 32768
	goto az
aA:
	if a1 != 0 {
		G = B
		a3 = Q
		goto aF
	}
	R = int32(uint32(Q)>>16) & 15
	goto aB
aC:
	m.StepsLeft = b - 1
	cv = Fn4714(m, B, R)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		a6 = B
		a7 = R
		a8 = 0
		goto g
	}
	aq = cv
	goto aD
aE:
	as = aq
	goto d
aG:
	cz = *(*int32)(unsafe.Add(a, uint32(G+28)))
	ar = cz
	goto aH
aI:
	m.StepsLeft = b - 1
	cB = Fn4714(m, G, ar)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cC = m.G1
	if cC == a4 {
		a6 = G
		a7 = ar
		a8 = a4
		goto g
	}
	a5 = cB
	goto aJ
aK:
	as = a5
	goto d
w:
	cP = base.B2i32(i == l+base.B2i32(uint32(l) < uint32(i)))
	if i == l+base.B2i32(uint32(l) < uint32(i)) {
		bd = cP
		H = i
		be = l
		j = S
		x = T
		goto C
	}
	bb = i
	goto x
z:
	m.StepsLeft = b - 1
	Fn8570(m, U, 0, 2)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cR = m.G1
	if cR == bc {
		p = U
		q = c
		r = at
		s = au
		t = av
		u = aw
		v = bc
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ax = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ax
	V = ax
	y = ax
	goto E
F:
	switch H {
	case 0:
		J = V
		aa = c
		ab = H
		ac = y
		goto c
	case 1:
	default:
		bo = V
		bp = H
		goto K
	}
	ay = 2
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az == ay {
		J = ay
		aa = c
		ab = az
		ac = y
		goto c
	}
	aA = ay
	W = az
	goto G
H:
	bf = 0
	cW = m.G1
	if cW == 2 {
		goto aL
	}
	n = W
aM:
	c3 = m.G1
	if c3 == 2 {
		goto aN
	}
	bg = bf
aO:
	da = m.G1
	if da != 0 {
		goto aP
	}
	bh = base.B2i32(n == 0)
aQ:
	db = m.G1
	if db == 0 {
		goto aR
	}
aS:
	dd = m.G1
	bi = 0
	if base.B2i32(dd == bi)|base.B2i32(bg == bi) != 0 {
		goto aT
	}
	bj = n
aU:
	bk = bj
aV:
	dg = m.G1
	if dg == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dr = m.G1
	if dr == 1 {
		p = aA
		q = c
		r = W
		s = y
		t = j
		u = x
		v = 2
		goto a
	}
	I = bm
	goto I
aL:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	n = c2
	goto aM
aX:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bl = 4
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + bl
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = n
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + bl
	bm = 0
	goto h
aN:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bg = c9
	goto aO
aP:
	bh = bf
	goto aQ
aR:
	if bh != 0 {
		goto i
	}
	if n&3 != 0 {
		goto i
	}
	dc = *(*int32)(unsafe.Add(a, uint32(n)))
	if dc&31 == 5 {
		bk = n
		goto aV
	}
i:
	goto aS
aT:
	m.StepsLeft = b - 1
	de = Fn6065(m, n, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto aX
	}
	bj = de
	goto aU
aW:
	bm = bk
	goto h
J:
	bn = base.B2i32(I != 2)
	if I != 2 {
		J = I
		aa = c
		ab = bn
		ac = y
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	d = dt
	z = c
	aG = bn
	o = y
	goto f
L:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	aB = 2
	bq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if X == aB {
		d = bq
		z = c
		aG = X
		o = aB
		goto f
	}
	aC = bq
	Y = h + 8
	aD = X
	aE = aB
	goto M
N:
	aF = 0
	dw = m.G1
	if dw == 2 {
		goto aY
	}
	Z = Y
	bs = aF
aZ:
	dD = m.G1
	if dD == 2 {
		goto a0
	}
	bt = aF
a1:
	dK = m.G1
	if dK == 0 {
		goto a2
	}
	C = bs
	bv = aF
a3:
	dL = m.G1
	if dL == 0 {
		goto a4
	}
a5:
	dN = m.G1
	bw = 0
	if base.B2i32(dN == bw)|base.B2i32(bt == bw) != 0 {
		goto a6
	}
	bx = C
a7:
	dQ = m.G1
	if dQ == 0 {
		goto a8
	}
j:
	dR = m.G1
	if dR == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d1 = m.G1
	if d1 == 1 {
		p = aC
		q = Y
		r = aD
		s = aE
		t = j
		u = x
		v = 3
		goto a
	}
	goto O
aY:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 8
	dA = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(br)))
	dC = *(*int32)(unsafe.Add(a, uint32(br)+4))
	Z = dB
	bs = dC
	goto aZ
a9:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(by))) = Z
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = C
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 8
	goto k
a0:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bt = dJ
	goto a1
a2:
	bu = *(*int32)(unsafe.Add(a, uint32(Z)))
	C = bu
	bv = base.B2i32(bu == 0)
	goto a3
a4:
	if bv != 0 {
		goto l
	}
	if C&3 != 0 {
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, uint32(C)))
	if dM&31 == 5 {
		goto j
	}
l:
	goto a5
a6:
	m.StepsLeft = b - 1
	dO = Fn6063(m, C, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto a9
	}
	bx = dO
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(Z))) = bx
	goto j
P:
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bz = d3
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(w+4))) = o
	bA = -1
	if d == 2 {
		ad = d
		D = z
		K = bA
		E = o
		goto b
	}
	if d&1 == 0 {
		aH = bA
		goto S
	}
	ad = d
	D = z
	K = d >> 1
	E = o
	goto b
T:
	m.StepsLeft = b - 1
	d6 = Fn5870(m, d)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		p = d
		q = z
		r = aH
		s = o
		t = j
		u = x
		v = 4
		goto a
	}
	aI = d6
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(w+4))) = J
	bB = -1
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = K
	ae = base.B2i32(j == 2)
	L = 0
	goto Y
Z:
	if ae != 0 {
		bK = ae
		aK = L
		goto al
	}
	ec = *(*int32)(unsafe.Add(a, _consts[58]))
	N = ec
	goto aa
ab:
	bC = ed
	goto ac
ad:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(g == 5) != 0 {
		goto ba
	}
	aJ = N
bb:
	eh = m.G1
	if eh == 0 {
		goto bc
	}
bd:
	bE = aJ
	goto ae
ba:
	bD = 5
	m.StepsLeft = b - 1
	ef = Fn7908(m, 16833372, bD)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		p = N
		q = D
		r = L
		s = E
		t = j
		u = x
		v = bD
		goto a
	}
	aJ = ef
	goto bb
bc:
	*(*int32)(unsafe.Add(a, _consts[58])) = aJ
	goto bd
af:
	af = bE
	goto ag
ah:
	m.StepsLeft = b - 1
	ek = Fn3446(m, j, 18728032, -2, af)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		p = af
		q = D
		r = L
		s = E
		t = j
		u = x
		v = 6
		goto a
	}
	bF = ek
	goto ai
aj:
	bG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bH = base.B2i32(bG != 10)
	bI = bH
	bJ = bH & base.B2i32(bG&-3 != 0)
	goto ak
am:
	aL = w + 12
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	ep = aK | eo&254
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(ep)
	aM = w + 4
	bL = aL
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5212(m, aM, ag)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		p = aM
		q = D
		r = aK
		s = bL
		t = j
		u = x
		v = 7
		goto a
	}
	goto ap
aq:
	m.G0 = h + 16
	goto ar
}
func Fn5235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, cA, cB, cC, cD, cE, w, cF, cG, cH, cI, cJ, cK, x, D, at int32
	var bn, bo, bp, cL, cM, cN, cO, cP, cQ, cR, e, cS, cT, bq, br, W int32
	var r, E, cU, cV, F, cW, bs, au, cX, cY, cZ, c0, c1, av, c2, c3 int32
	var c4, p, bt, aw, c5, c6, c7, c8, c9, da, db, ax, dc, dd, bu, bv int32
	var de, ay, az, df, bw, aA, dg, dh, s, di, aB, dj, dk, dl, dm, bx int32
	var dn, by, bz, do, bA, bB, bC, dp, dq, dr, ds, dt, du, aC, dv, dw int32
	var dx, aD, dy, G, dz, aE, l, X, dA, bD, bE, bF, aF, aG, aH, aI int32
	var dB, aJ, dC, dD, dE, dF, dG, y, dH, dI, dJ, dK, dL, dM, Y, Z int32
	var aK, aa, aL, bG, dN, H, dO, dP, dQ, dR, dS, dT, dU, aM, dV, bH int32
	var aN, dW, dX, n, dY, dZ, bI, I, d0, aO, aP, bJ, d1, aQ, bK, d2 int32
	var bL, d3, d4, bM, bN, bO, bP, d5, d6, d7, d8, d9, ea, z, eb, ec int32
	var ed, bQ, bR, ee, bS, bT, c, ef, f, eg, eh, J, ei, bU, ej, ek int32
	var aR, el, bV, d, em, en, eo, bW, aS, ab, ep, bX, eq, er, es, K int32
	var bY, bZ, t, ac, et, b0, eu, ev, ew, ex, ey, ez, eA, o, eB, eC int32
	var eD, eE, eF, eG, eH, A, eI, aT, eJ, eK, eL, eM, eN, b1, b2, aU int32
	var eO, b3, b4, eP, eQ, eR, eS, ad, eT, b5, eU, eV, aV, eW, eX, eY int32
	var eZ, ae, e0, e1, e2, b6, e3, e4, aW, e5, e6, e7, L, N, e8, e9 int32
	var fa, fb, fc, b7, fd, fe, ff, fg, fh, fi, fj, fk, fl, q, fm, b8 int32
	var b9, aX, fn, aY, fo, fp, fq, fr, fs, aZ, ft, fu, fv, O, ca, cb int32
	var fw, fx, fy, fz, fA, fB, fC, cc, fD, cd, fE, af, ag, fF, ce, a0 int32
	var fG, fH, u, fI, a1, cf, fJ, cg, ch, fK, fL, fM, fN, fO, fP, a2 int32
	var fQ, fR, fS, ci, fT, cj, P, ah, ai, fU, ck, a3, a4, a5, fV, fW int32
	var aj, fX, fY, fZ, Q, R, B, S, f0, f1, f2, cl, a6, a7, a8, f3 int32
	var f4, ak, f5, f6, f7, a9, al, am, an, f8, ba, f9, ga, gb, gc, gd int32
	var cm, ge, gf, cn, co, gg, gh, gi, gj, gk, gl, gm, cp, gn, gp, bb int32
	var cq, bc, bd, gq, cr, gr, gs, gt, gu, gv, gw, gx, gy, cs, gz, gA int32
	var gB, gC, gD, gE, ao, gF, gG, gH, be, ct, cu, cv, gI, bf, gJ, gK int32
	var gL, gM, gN, bg, gO, gP, gQ, v, cw, cx, gR, gS, gT, gU, gV, gW int32
	var gX, ap, gY, gZ, g0, aq, T, g1, cy, g2, g3, U, g4, ar, g5, g6 int32
	var g7, as, g8, g9, cz, ha, bh, hb, hc, hd, bi, bj, bk, bl, he, hf int32
	var hg, hh, hi, hj, bm, hk, hl, hm, hn, ho, g, h, i, j, k, hp int32
	var hq, hr, hs, ht, hu, C, hv, hw, hx int32
	_ = g9
	V = 0
	cA = m.G1
	if cA == 2 {
		goto s
	}
	x = l0
	D = l1
	at = l2
	bn = V
	bo = V
	bp = V
t:
	cL = m.G1
	if cL == 2 {
		goto u
	}
	e = V
v:
	cS = m.G1
	if cS == 0 {
		goto w
	}
	W = bn
	r = bo
	E = bp
x:
	cU = m.G1
	if cU == 0 {
		goto y
	}
	F = W
z:
	cW = m.G1
	bs = 0
	if base.B2i32(cW == bs)|base.B2i32(e == bs) != 0 {
		goto A
	}
	G = D
B:
	dz = m.G1
	if dz == 0 {
		goto C
	}
	l = x
	X = F
D:
	dA = m.G1
	if dA == 0 {
		goto E
	}
	aH = X
	aI = r
F:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
	bS = aH
H:
	bT = aI
	c = bS
I:
	ef = m.G1
	if ef != 0 {
		goto J
	}
	f = base.B2i32(c != 2)
K:
	eg = m.G1
	if eg == 0 {
		goto L
	}
	J = G
M:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
	aR = l
O:
	el = m.G1
	if el == 0 {
		P = aR
		ah = J
		ai = c
		goto c
	}
	bV = aR
	d = J
P:
	em = m.G1
	if em == 0 {
		goto Q
	}
	ab = bV
R:
	ep = m.G1
	if ab != 0 {
		goto S
	}
	bX = 1
T:
	if bX != 0 {
		goto U
	}
V:
	es = m.G1
	if es == 0 {
		goto W
	}
	t = ab
	ac = c
X:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 4) != 0 {
		goto Y
	}
Z:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
	q = ac
ab:
	fm = m.G1
	if fm == 0 {
		goto ac
	}
	aX = t
ad:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(e == 6) != 0 {
		goto ae
	}
	cj = aX
af:
	P = cj
	ah = d
	ai = q
c:
	fU = m.G1
	if fU == 0 {
		goto ag
	}
	ck = P
	a3 = ah
	a4 = ai
	a5 = f
ah:
	fV = m.G1
	if fV == 0 {
		goto ai
	}
	aj = ck
aj:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(e == 7) != 0 {
		goto ak
	}
al:
	fZ = m.G1
	if fZ == 0 {
		goto am
	}
	Q = aj
	R = a3
	B = a4
	S = a5
d:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
ao:
	f2 = m.G1
	if f2 == 0 {
		goto ap
	}
	cl = Q
	a6 = R
	a7 = B
	a8 = S
aq:
	f3 = m.G1
	if f3 == 0 {
		goto ar
	}
	ak = cl
as:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(e == 9) != 0 {
		goto at
	}
au:
	f7 = m.G1
	if f7 == 0 {
		goto av
	}
	a9 = ak
	al = a6
	am = a7
	an = a8
aw:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(e == 10) != 0 {
		goto ax
	}
ay:
	gD = m.G1
	if gD == 0 {
		goto az
	}
	ao = a9
aA:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(e == 11) != 0 {
		goto aB
	}
aC:
	gH = m.G1
	if gH == 0 {
		goto aD
	}
	be = ao
	ct = al
	cu = am
	cv = an
aE:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(e == 12) != 0 {
		goto aF
	}
aG:
	ho = m.G1
	if ho == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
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
	x = cF
	D = cK
	at = cG
	bn = cH
	bo = cI
	bp = cJ
	goto t
a:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = k
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = E
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 24
	m.StepsLeft = b
	return 0
u:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	e = cR
	goto v
w:
	cT = m.G0
	bq = cT - 16
	m.G0 = bq
	br = *(*int32)(unsafe.Add(a, uint32(x+12)))
	W = br
	r = base.B2i32(br == 0)
	E = bq
	goto x
y:
	if r != 0 {
		ck = x
		a3 = D
		a4 = W
		a5 = r
		goto ah
	}
	cV = *(*int32)(unsafe.Add(a, uint32(W - -64)))
	F = cV
	goto z
A:
	au = 0
	cX = m.G1
	if cX == 2 {
		goto aI
	}
	p = D
	bt = au
	aw = au
aJ:
	c5 = m.G1
	if c5 == 2 {
		goto aK
	}
	ax = au
aL:
	dc = m.G1
	if dc == 0 {
		goto aM
	}
	az = bt
aN:
	df = m.G1
	bw = 0
	if base.B2i32(df == bw)|base.B2i32(ax == bw) != 0 {
		goto aO
	}
	s = az
aP:
	di = m.G1
	if di != 0 {
		goto aQ
	}
	aB = base.B2i32(s == 0)
aR:
	dj = m.G1
	if dj == 0 {
		goto aS
	}
aT:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(ax == 1) != 0 {
		goto aU
	}
	by = s
aV:
	bz = by
aW:
	do = m.G1
	if do == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dy = m.G1
	if dy == 1 {
		g = x
		h = D
		i = F
		j = r
		k = 0
		goto a
	}
	G = aD
	goto B
aI:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 12
	c1 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(av)))
	c3 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	p = c2
	bt = c4
	aw = c3
	goto aJ
h:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bC
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = p
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = bB
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 12
	aD = 0
	goto e
aK:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	ax = db
	goto aL
aM:
	dd = base.B2i32(p == 0)
	if p == 0 {
		ay = dd
		goto f
	}
	bu = p & 3
	if bu != 0 {
		ay = bu
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	de = base.B2i32(bv&31 != 5)
	if bv&31 != 5 {
		ay = de
		goto f
	}
	aD = p
	goto e
f:
	az = ay
	goto aN
aO:
	aA = 0
	m.StepsLeft = b - 1
	dg = Fn8594(m, p, 3473, aA, aA)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		bA = az
		bB = aw
		bC = aA
		goto h
	}
	s = dg
	goto aP
aQ:
	aB = aw
	goto aR
aS:
	if aB != 0 {
		goto i
	}
	if s&3 != 0 {
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(s)))
	if dk&31 == 5 {
		bz = s
		goto aW
	}
i:
	goto aT
aU:
	m.StepsLeft = b - 1
	dm = Fn6041(m, p)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dn = m.G1
	if dn == bx {
		bA = s
		bB = aB
		bC = bx
		goto h
	}
	by = dm
	goto aV
aX:
	aD = bz
	goto e
C:
	if F != 0 {
		goto aY
	}
	aE = x
aZ:
	l = aE
	X = base.B2i32(aE == 0)
	goto D
aY:
	aE = F
	goto aZ
E:
	if X != 0 {
		aF = X
		aG = r
		goto j
	}
	bD = l & 3
	if bD != 0 {
		aF = bD
		aG = r
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	bF = base.B2i32(bE&31 == 11)
	if bE&31 == 11 {
		bT = bF
		c = l
		goto I
	}
	aF = l
	aG = bF
j:
	aH = aF
	aI = aG
	goto F
G:
	aJ = 0
	dC = m.G1
	if dC == 2 {
		goto a0
	}
	Y = l
	Z = 11
	aK = 16922254
	aa = 3441
	aL = aJ
	bG = aJ
a1:
	dN = m.G1
	if dN != 0 {
		goto a2
	}
	H = 2
a3:
	dO = m.G1
	if dO == 2 {
		goto a4
	}
	aM = aJ
a5:
	dV = m.G1
	bH = 0
	if base.B2i32(dV == bH)|base.B2i32(aM == bH) != 0 {
		goto a6
	}
	n = aL
a7:
	dY = m.G1
	if dY == 0 {
		goto a8
	}
	aQ = Z
	bK = H
a9:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(aM == 1) != 0 {
		goto ba
	}
bb:
	d4 = m.G1
	if d4 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bR = 1
	ee = m.G1
	if ee == bR {
		g = l
		h = G
		i = aH
		j = aI
		k = bR
		goto a
	}
	bS = bQ
	goto H
l:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bP
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = bO
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = bN
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 24
	bQ = 0
	goto k
a0:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 24
	dG = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(y)))
	dI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(y)+20))
	Y = dH
	Z = dI
	aK = dJ
	aa = dK
	aL = dL
	bG = dM
	goto a1
a2:
	H = bG
	goto a3
a4:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	aM = dU
	goto a5
a6:
	aN = 0
	m.StepsLeft = b - 1
	dW = Fn8731(m, Y, aa, aN, aN)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bM = Z
		bN = H
		bO = aL
		bP = aN
		goto l
	}
	n = dW
	goto a7
a8:
	switch n - 2 {
	case 0, 8:
		bJ = H
		goto bd
	default:
	}
	if n == 0 {
		goto m
	}
	if n&3 != 0 {
		goto m
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(n)))
	aO = H
	aP = dZ & 31
n:
	if aP != Z {
		goto be
	}
	bJ = n
bd:
	bQ = bJ
	goto k
be:
	m.StepsLeft = b - 1
	d1 = Fn7916(m, aa)
	a = m.M
	b = m.StepsLeft
	aQ = d1
	bK = aO
	goto a9
m:
	bI = 1
	I = base.I32_rotl(n, int32(31))
	if base.B2i32(uint32(I) <= 5)&(int32(base.Ui32(int32(43))>>(uint(I)%32))&bI) == 0 {
		aO = I
		aP = n&bI | 20
		goto n
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[32])))
	aO = I
	aP = d0
	goto n
ba:
	m.StepsLeft = b - 1
	Fn4009(m, Y, aK, aQ, n)
	a = m.M
	b = m.StepsLeft
	bL = 1
	d3 = m.G1
	if d3 == bL {
		bM = aQ
		bN = bK
		bO = n
		bP = bL
		goto l
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	f = bT
	goto K
L:
	if f != 0 {
		bV = l
		d = G
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = G
	eh = *(*int32)(unsafe.Add(a, _consts[49]))
	J = eh
	goto M
N:
	bU = 1
	m.StepsLeft = b - 1
	ej = Fn8594(m, l, J, bU, E)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == bU {
		g = l
		h = J
		i = c
		j = f
		k = 2
		goto a
	}
	aR = ej
	goto O
Q:
	en = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if en == 0 {
		goto bf
	}
	eo = base.B2i32(c == 0)
	if c == 0 {
		Q = eo
		R = d
		B = c
		S = f
		goto d
	}
	bW = c & 3
	if bW != 0 {
		Q = bW
		R = d
		B = c
		S = f
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if aS&2048 != 0 {
		Q = aS
		R = d
		B = c
		S = f
		goto d
	}
	ab = base.B2i32(aS&16415 != 16389)
	goto R
bf:
	P = 1
	ah = d
	ai = c
	goto c
S:
	bX = ep
	goto T
U:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 3) != 0 {
		goto bg
	}
bh:
	goto V
bg:
	m.StepsLeft = b - 1
	Fn7533(m, c)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		g = ab
		h = d
		i = c
		j = f
		k = 3
		goto a
	}
	goto bh
W:
	K = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if K == 0 {
		cl = K
		a6 = d
		a7 = c
		a8 = f
		goto aq
	}
	bY = *(*int32)(unsafe.Add(a, uint32(K+8)))
	bZ = base.B2i32(bY < 0)
	if bY < 0 {
		a9 = K
		al = d
		am = bZ
		an = f
		goto aw
	}
	t = K
	ac = bZ
	goto X
Y:
	b0 = 0
	eu = m.G1
	if eu == 2 {
		goto bi
	}
	o = t
bj:
	eB = m.G1
	if eB == 2 {
		goto bk
	}
	A = b0
bl:
	eI = m.G1
	if eI != 0 {
		goto bm
	}
	aT = base.B2i32(o == 0)
bn:
	eJ = m.G1
	eK = m.G1
	if eK != 0 {
		goto bo
	}
	if aT != 0 {
		goto bp
	}
	eL = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if eL < 0 {
		aV = o
		goto bq
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(o+12))))
	if eM&2 == 0 {
		b6 = o
		goto br
	}
	eN = *(*int32)(unsafe.Add(a, uint32(o+56)))
	b1 = base.B2i32(eN == 0)
bs:
	if b1 != 0 {
		goto bt
	}
	b2 = 1
bu:
	aU = 0
	eO = m.G1
	if base.B2i32(eO == aU)|base.B2i32(A == aU) != 0 {
		goto bv
	}
	b3 = aU
bw:
	if b3 != 0 {
		goto bx
	}
by:
	eQ = m.G1
	if eQ == 0 {
		goto o
	}
bp:
	eR = m.G1
	if eR == 0 {
		goto bz
	}
	ad = o
bA:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(A == 1) != 0 {
		goto bB
	}
bC:
	eV = m.G1
	if eV == 0 {
		goto bD
	}
	aV = ad
bq:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(A == 2) != 0 {
		goto bE
	}
bF:
	eY = m.G1
	if eY == 0 {
		goto bG
	}
	ae = aV
bH:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(A == 3) != 0 {
		goto bI
	}
bJ:
	e2 = m.G1
	if e2 == 0 {
		goto bK
	}
	b6 = ae
br:
	e3 = m.G1
	if e3 == 0 {
		goto bL
	}
	aW = b6
bM:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(A == 4) != 0 {
		goto bN
	}
bO:
	e7 = m.G1
	if e7 == 0 {
		goto bP
	}
o:
	fi = m.G1
	if fi == 1 {
		g = t
		h = d
		i = ac
		j = f
		k = 4
		goto a
	}
	goto Z
bi:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	o = eA
	goto bj
b:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = N
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	b7 = 4
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + b7
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = L
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + b7
	goto o
bk:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	A = eH
	goto bl
bm:
	aT = b0
	goto bn
bo:
	b1 = aT
	goto bs
bt:
	b2 = eJ
	goto bu
bv:
	b3 = b2
	goto bw
bx:
	b4 = 1
	m.StepsLeft = b - 1
	Fn4991(m, o, b4)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == b4 {
		L = o
		N = 0
		goto b
	}
	goto by
bz:
	eS = *(*int32)(unsafe.Add(a, _consts[56]))
	ad = eS
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn3962(m, ad, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	eU = m.G1
	if eU == b5 {
		L = ad
		N = b5
		goto b
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	m.StepsLeft = b - 1
	Fn8057(m)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		L = aV
		N = 2
		goto b
	}
	goto bF
bG:
	eZ = *(*int32)(unsafe.Add(a, _consts[56]))
	ae = eZ
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn3962(m, ae, 17962768, 0)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		L = ae
		N = 3
		goto b
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	e4 = *(*int32)(unsafe.Add(a, _consts[56]))
	aW = e4
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn3962(m, aW, 16858716, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		L = aW
		N = 4
		goto b
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = b - 1
	fk = Fn5259(m, d, t, at)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		g = t
		h = d
		i = ac
		j = f
		k = 5
		goto a
	}
	q = fk
	goto ab
ac:
	if q < 0 {
		be = t
		ct = d
		cu = q
		cv = f
		goto aE
	}
	b8 = base.B2i32(1073741823 < uint32(q))
	if b8 != 0 {
		aX = b8
		goto ad
	}
	b9 = 1
	P = q<<(uint(b9)%32) | b9
	ah = d
	ai = q
	goto c
ae:
	aY = 0
	fo = m.G1
	if fo == 2 {
		goto bQ
	}
	O = q
	ca = aY
	cb = aY
bR:
	fw = m.G1
	if fw == 2 {
		goto bS
	}
	cc = aY
bT:
	fD = m.G1
	if fD == 0 {
		goto bU
	}
	af = ca
	ag = cb
bV:
	fF = m.G1
	ce = 0
	if base.B2i32(fF == ce)|base.B2i32(cc == ce) != 0 {
		goto bW
	}
	u = af
bX:
	fI = m.G1
	if fI == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fT = m.G1
	if fT == 1 {
		g = aX
		h = d
		i = q
		j = f
		k = 6
		goto a
	}
	cj = ci
	goto af
bQ:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 12
	fs = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(aZ)))
	fu = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	O = ft
	ca = fu
	cb = fv
	goto bR
bZ:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = O
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = ag
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 12
	ci = 0
	goto p
bS:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	cc = fC
	goto bT
bU:
	cd = O >> 31
	fE = *(*int32)(unsafe.Add(a, _consts[26]))
	af = fE
	ag = cd ^ O - cd
	goto bV
bW:
	a0 = 1
	m.StepsLeft = b - 1
	fG = Fn3221(m, af, a0, a0)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == a0 {
		goto bZ
	}
	u = fG
	goto bX
bY:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a1&16384 != 0 {
		goto b0
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(u+16)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = ag
	cg = a1
	ch = 1
b1:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = ch
	if O < 0 {
		goto b2
	}
b3:
	ci = u
	goto p
b0:
	cf = a1&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	cg = cf
	ch = ag
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(u))) = cg & -8193
	goto b3
ag:
	m.G0 = E + 16
	m.StepsLeft = b
	return P
ai:
	fW = *(*int32)(unsafe.Add(a, _consts[56]))
	aj = fW
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3962(m, aj, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		g = aj
		h = a3
		i = a4
		j = a5
		k = 7
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn4072(m, B)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		g = Q
		h = R
		i = B
		j = S
		k = 8
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	f4 = *(*int32)(unsafe.Add(a, _consts[56]))
	ak = f4
	goto as
at:
	m.StepsLeft = b - 1
	Fn3962(m, ak, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		g = ak
		h = a6
		i = a7
		j = a8
		k = 9
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	ba = 0
	f9 = m.G1
	if f9 == 2 {
		goto b4
	}
	cn = ba
	co = ba
b5:
	gg = m.G1
	if gg == 2 {
		goto b6
	}
	cp = ba
b7:
	gn = m.G1
	if gn == 0 {
		goto b8
	}
	bc = cn
	bd = co
b9:
	gq = m.G1
	cr = 0
	if base.B2i32(gq == cr)|base.B2i32(cp == cr) != 0 {
		goto ca
	}
cb:
	gs = m.G1
	if gs == 0 {
		goto cc
	}
q:
	gC = m.G1
	if gC == 1 {
		g = a9
		h = al
		i = am
		j = an
		k = 10
		goto a
	}
	goto ay
b4:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 8
	gd = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(cm)))
	gf = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	cn = gf
	co = ge
	goto b5
cd:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = bd
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = bc
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 8
	goto q
b6:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	cp = gm
	goto b7
b8:
	gp = m.G0
	bb = gp - 16
	m.G0 = bb
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = cq
	bc = cq
	bd = bb
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn8056(m, bc)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		goto cd
	}
	goto cb
cc:
	m.G0 = bd + 16
	goto q
az:
	gE = *(*int32)(unsafe.Add(a, _consts[56]))
	ao = gE
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3962(m, ao, 17962768, 0)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		g = ao
		h = al
		i = am
		j = an
		k = 11
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	bf = 0
	gJ = m.G1
	if gJ == 2 {
		goto ce
	}
	v = be
	cw = bf
	cx = bf
cf:
	gR = m.G1
	if gR == 2 {
		goto cg
	}
	ap = bf
ch:
	gY = m.G1
	if gY == 0 {
		goto ci
	}
	aq = cw
	T = cx
cj:
	g1 = m.G1
	cy = 0
	if base.B2i32(g1 == cy)|base.B2i32(ap == cy) != 0 {
		goto ck
	}
	U = aq
cl:
	g4 = m.G1
	if g4 != 0 {
		goto cm
	}
	ar = base.B2i32(T != 64)
cn:
	g5 = m.G1
	if g5 == 0 {
		goto co
	}
	as = v
cp:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(ap == 1) != 0 {
		goto cq
	}
cr:
	bh = as
r:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(ap == 2) != 0 {
		goto cs
	}
ct:
	hd = m.G1
	if hd == 0 {
		goto cu
	}
cv:
	hn = m.G1
	if hn == 1 {
		g = be
		h = ct
		i = cu
		j = cv
		k = 12
		goto a
	}
	goto aG
ce:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 12
	gN = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(bg)))
	gP = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	v = gO
	cw = gQ
	cx = gP
	goto cf
g:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = bl
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bi
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = bj
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 12
	goto cv
cg:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	ap = gX
	goto ch
ci:
	gZ = *(*int32)(unsafe.Add(a, _consts[11]))
	g0 = *(*int32)(unsafe.Add(a, uint32(v+24)))
	aq = g0
	T = gZ
	goto cj
ck:
	m.StepsLeft = b - 1
	g2 = Fn4068(m, 16867785, T, aq)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		bi = v
		bj = aq
		bk = T
		bl = 0
		goto g
	}
	U = g2
	goto cl
cm:
	ar = T
	goto cn
co:
	if ar != 0 {
		bh = v
		goto r
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if g6&131072 == 0 {
		bh = v
		goto r
	}
	g7 = *(*int32)(unsafe.Add(a, _consts[59]))
	as = g7
	goto cp
cq:
	m.StepsLeft = b - 1
	g9 = Fn8469(m, U, as, 27)
	a = m.M
	b = m.StepsLeft
	cz = 1
	ha = m.G1
	if ha == cz {
		bi = as
		bj = U
		bk = ar
		bl = cz
		goto g
	}
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn4091(m, U)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		bi = bh
		bj = U
		bk = ar
		bl = 2
		goto g
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5253(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cs, ct, cu, cv, cw, e, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, cH, cI, c, bC, bD, Z, bE, aa, ab, bF, ac, ad, bG, p, cJ int32
	var cK, cL, cM, cN, cO, cP, q, cQ, cR, cS, cT, bH, bI, cU, ae, aO int32
	var g, r, af, cV, ag, aP, cW, bJ, s, t, bK, i, j, bL, bM, cX int32
	var k, bN, ah, cY, bO, bP, aQ, cZ, bQ, c0, c1, l, c2, c3, bR, N int32
	var c4, aR, c5, c6, c7, c8, c9, aS, da, db, dc, u, bS, bT, dd, de int32
	var df, dg, dh, di, dj, J, dk, dl, dm, ai, aj, dn, bU, do, dp, h int32
	var dq, K, dr, ds, ak, dt, bV, du, dv, aT, dw, dx, dy, bW, aU, al int32
	var dz, bX, bY, bZ, dA, aV, O, dB, b0, dC, aW, dD, dE, dF, dG, aX int32
	var dH, dI, dJ, aY, dK, P, Q, R, S, dL, dM, dN, dO, dP, dQ, aZ int32
	var dR, dS, dT, b1, b2, dU, am, dV, b3, dW, an, a0, dX, a1, ao, b4 int32
	var b5, b6, b7, a2, T, ap, aq, ar, as, at, dY, a3, b8, b9, a4, a5 int32
	var a6, a7, dZ, a8, au, d0, n, o, ca, v, w, x, U, L, V, d1 int32
	var y, d2, d3, a9, d4, d5, av, d6, ba, bb, cb, cc, bc, W, X, d7 int32
	var d8, d9, aw, ea, eb, ec, ax, Y, ay, az, aA, aB, aC, aD, ed, cd int32
	var bd, be, bf, bg, bh, bi, bj, aE, ee, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, ef, bk, eg, eh, ei, ej, ek, ce, el, em, cf, cg, en, eo, ep int32
	var eq, er, es, et, ch, eu, ev, bl, ci, bm, bn, ew, cj, ex, ey, ez int32
	var eA, eB, eC, eD, eE, ck, eF, eG, eH, eI, eJ, eK, aN, eL, eM, eN int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, eO, bx, eP, eQ, eR, eS, eT int32
	var cl, eU, eV, cm, cn, eW, eX, eY, eZ, e0, e1, e2, co, e3, e4, by int32
	var cp, bz, bA, e5, cq, e6, e7, e8, e9, fa, fb, fc, fd, cr, fe, ff int32
	var fg, fh, fi, fj, bB, fk, fl, fm, z, A, B, C, D, E, F, G int32
	var H, I, fn, fo, fp, fq, fr, fs, f, ft, fu, fv int32
	d = 0
	cs = m.G1
	if cs == 2 {
		goto j
	}
	c = l0
	bC = d
	bD = d
	Z = d
	bE = d
	aa = d
	ab = d
	bF = d
	ac = d
	ad = d
	bG = d
	p = d
k:
	cJ = m.G1
	if cJ == 2 {
		goto l
	}
	q = d
m:
	cQ = m.G1
	if cQ == 0 {
		goto n
	}
	ae = bC
	aO = bD
	g = bE
	r = bF
	af = bG
o:
	cV = m.G1
	if cV == 0 {
		goto p
	}
	ag = ae
	aP = aO
q:
	cW = m.G1
	if cW == 0 {
		goto r
	}
	bJ = Z
	s = ab
	t = ac
s:
	bK = ag
	i = aP
	j = bJ
	bL = aa
	bM = ad
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = m.G1
	if cX != 0 {
		goto u
	}
	k = j + af
v:
	bN = bK
	ah = bM
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = m.G1
	if cY == 0 {
		goto x
	}
	aQ = bN
y:
	cZ = m.G1
	bQ = 0
	if base.B2i32(cZ == bQ)|base.B2i32(q == bQ) != 0 {
		goto z
	}
	l = aQ
A:
	c2 = m.G1
	if c2 == 0 {
		goto B
	}
	N = ah
C:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(q == 1) != 0 {
		goto D
	}
	am = l
E:
	dV = m.G1
	if am != 0 {
		goto F
	}
	b3 = 1
G:
	if b3 == 0 {
		bN = am
		ah = N
		goto w
	}
	dW = m.G1
	if dW == 0 {
		bd = i
		be = j
		bf = k
		bg = s
		bh = t
		bi = N
		bj = p
		aE = -1
		goto d
	}
	an = am
	a0 = N
H:
	dX = m.G1
	if dX == 0 {
		goto I
	}
	b5 = an
	b6 = i
	b7 = j
J:
	a2 = b5
	T = b6
	ap = b7
	aq = k
	ar = s
	as = t
	at = a0
e:
	dY = m.G1
	if dY == 0 {
		bd = T
		be = ap
		bf = aq
		bg = ar
		bh = as
		bi = at
		bj = p
		aE = r - T
		goto d
	}
	a3 = a2
	b8 = T
	b9 = ap
	a4 = aq
	a5 = ar
	a6 = as
	a7 = at
K:
	dZ = m.G1
	if dZ == 0 {
		goto L
	}
	a8 = b8
	au = b9
M:
	d0 = m.G1
	if d0 == 0 {
		goto N
	}
	n = au
	o = a4
	ca = a5
	v = a6
	w = a7
	x = p
O:
	U = a3
	L = a8
	V = ca
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = m.G1
	if d1 == 0 {
		goto Q
	}
	bc = U
	W = L
	X = V
R:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(q == 2) != 0 {
		goto S
	}
	aw = bc
T:
	ea = m.G1
	if ea == 0 {
		goto U
	}
	ax = aw
	Y = W
	ay = n
	az = o
	aA = X
	aB = v
	aC = w
	aD = x
c:
	ed = m.G1
	if ed != 0 {
		goto V
	}
	cd = r - Y
W:
	bd = Y
	be = ay
	bf = az
	bg = aA
	bh = aB
	bi = aC
	bj = aD
	aE = cd
d:
	ee = m.G1
	if ee == 0 {
		goto X
	}
	aF = aE
	aG = bd
	aH = be
	aI = bf
	aJ = bg
	aK = bh
	aL = bi
	aM = bj
Y:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(q == 3) != 0 {
		goto Z
	}
aa:
	eJ = m.G1
	if eJ == 0 {
		goto ab
	}
	aN = c
ac:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(q == 4) != 0 {
		goto ad
	}
ae:
	eN = m.G1
	if eN == 0 {
		goto af
	}
	bo = aN
	bp = aF
	bq = aG
	br = aH
	bs = aI
	bt = aJ
	bu = aK
	bv = aL
	bw = aM
ag:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(q == 5) != 0 {
		goto ah
	}
ai:
	fi = m.G1
	if fi == 0 {
		goto aj
	}
	bB = bo
ak:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(q == 6) != 0 {
		goto al
	}
am:
	fm = m.G1
	if fm == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 48
	cw = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = cx
	bC = cI
	bD = cz
	Z = cy
	bE = cA
	aa = cB
	ab = cD
	bF = cC
	ac = cE
	ad = cF
	bG = cG
	p = cH
	goto k
a:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = I
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = H
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 48
	m.StepsLeft = b
	return 0
l:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	q = cP
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	cS = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cT = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bI = bH + 56
	cU = *(*int32)(unsafe.Add(a, uint32(bI)))
	ae = cU
	aO = bI
	g = bH
	r = cT
	af = cR + cS
	goto o
p:
	if ae != 0 {
		a3 = ae
		b8 = aO
		b9 = Z
		a4 = aa
		a5 = ab
		a6 = ac
		a7 = ad
		goto K
	}
	ag = base.B2i32(r <= 0)
	aP = r
	goto q
r:
	if ag != 0 {
		a2 = ag
		T = aP
		ap = Z
		aq = aa
		ar = ab
		as = ac
		at = ad
		goto e
	}
	bJ = 0
	s = g + 8
	t = c + 12
	goto s
u:
	k = bL
	goto v
x:
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	bP = base.B2i32(bO < 0)
	if bO < 0 {
		aF = bP
		aG = i
		aH = j
		aI = k
		aJ = s
		aK = t
		aL = ah
		aM = p
		goto Y
	}
	aQ = bP
	goto y
z:
	m.StepsLeft = b - 1
	c0 = Fn5005(m, g, k, i)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		z = c
		A = aQ
		B = i
		C = j
		D = k
		E = s
		F = t
		G = ah
		H = p
		I = 0
		goto a
	}
	l = c0
	goto A
B:
	c3 = base.B2i32(l == 0)
	if l == 0 {
		a2 = l
		T = i
		ap = j
		aq = k
		ar = s
		as = t
		at = c3
		goto e
	}
	bR = base.B2i32(0 <= l)
	if 0 <= l {
		an = l
		a0 = bR
		goto H
	}
	N = bR
	goto C
D:
	aR = 0
	c5 = m.G1
	if c5 == 2 {
		goto ao
	}
	u = g
	bS = aR
	bT = aR
ap:
	dd = m.G1
	if dd == 2 {
		goto aq
	}
	J = aR
ar:
	dk = m.G1
	if dk == 0 {
		goto as
	}
	ai = bS
	aj = bT
at:
	dn = m.G1
	bU = 0
	if base.B2i32(dn == bU)|base.B2i32(J == bU) != 0 {
		goto au
	}
	h = ai
av:
	dq = m.G1
	if dq != 0 {
		goto aw
	}
	K = base.B2i32(h&-3 == 0)
ax:
	dr = m.G1
	if dr == 0 {
		goto ay
	}
	ak = u
az:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(J == 1) != 0 {
		goto aA
	}
aB:
	dv = m.G1
	if dv == 0 {
		goto aC
	}
	aT = ak
aD:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(J == 2) != 0 {
		goto aE
	}
	bW = h
aF:
	aU = aT
	al = bW
aG:
	dz = m.G1
	if al != 0 {
		goto aH
	}
	bX = 1
aI:
	if bX == 0 {
		aV = aU
		O = al
		goto aJ
	}
	bY = aU
	bZ = al
aK:
	dA = m.G1
	if dA == 0 {
		goto aL
	}
	aV = bY
	O = bZ
aJ:
	dB = m.G1
	if dB == 0 {
		goto aM
	}
	aW = aV
aN:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(J == 3) != 0 {
		goto aO
	}
aP:
	dF = m.G1
	if dF == 0 {
		goto aQ
	}
	aX = aW
aR:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(J == 4) != 0 {
		goto aS
	}
aT:
	dJ = m.G1
	if dJ == 0 {
		goto aU
	}
	aY = O
f:
	dK = m.G1
	if dK == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b2 = 1
	dU = m.G1
	if dU == b2 {
		z = c
		A = l
		B = i
		C = j
		D = k
		E = s
		F = t
		G = N
		H = p
		I = b2
		goto a
	}
	am = b1
	goto E
ao:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 12
	c9 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(aS)))
	db = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	u = da
	bS = dc
	bT = db
	goto ap
b:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = S
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = P
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = R
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 12
	b1 = 0
	goto g
aq:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	J = dj
	goto ar
as:
	dl = *(*int32)(unsafe.Add(a, uint32(u)))
	dm = *(*int32)(unsafe.Add(a, _consts[11]))
	ai = dm
	aj = dl
	goto at
au:
	m.StepsLeft = b - 1
	do = Fn4989(m, ai, aj, 3)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		P = u
		Q = ai
		R = aj
		S = 0
		goto b
	}
	h = do
	goto av
aw:
	K = aj
	goto ax
ay:
	if K == 0 {
		goto aW
	}
	if h != 0 {
		bY = u
		bZ = h
		goto aK
	}
	ds = *(*int32)(unsafe.Add(a, _consts[60]))
	ak = ds
	goto az
aW:
	if h&1 == 0 {
		aT = u
		goto aD
	}
	aU = u
	al = h >> 1
	goto aG
aA:
	m.StepsLeft = b - 1
	Fn3962(m, ak, 16984469, 0)
	a = m.M
	b = m.StepsLeft
	bV = 1
	du = m.G1
	if du == bV {
		P = ak
		Q = h
		R = K
		S = bV
		goto b
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	m.StepsLeft = b - 1
	dx = Fn5870(m, h)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		P = aT
		Q = h
		R = K
		S = 2
		goto b
	}
	bW = dx
	goto aF
aH:
	bX = dz
	goto aI
aL:
	aY = 0
	goto f
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	dC = base.B2i32(0 <= b0)
	if 0 <= b0 {
		aY = O
		goto f
	}
	aW = dC
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn8057(m)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		P = aW
		Q = O
		R = K
		S = 3
		goto b
	}
	goto aP
aQ:
	dG = *(*int32)(unsafe.Add(a, _consts[56]))
	aX = dG
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn3962(m, aX, 17962768, 0)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		P = aX
		Q = O
		R = K
		S = 4
		goto b
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	b1 = aY
	goto g
F:
	b3 = dV
	goto G
I:
	a1 = an + j
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	ao = i - an
	b4 = base.B2i32(0 < ao)
	if 0 < ao {
		bK = b4
		i = ao
		j = a1
		bL = k
		bM = a0
		goto t
	}
	b5 = b4
	b6 = ao
	b7 = a1
	goto J
L:
	a8 = r
	au = base.B2i32(r <= 0)
	goto M
N:
	if au != 0 {
		ax = a3
		Y = a8
		ay = au
		az = a4
		aA = a5
		aB = a6
		aC = a7
		aD = p
		goto c
	}
	n = g + 52
	o = g + 56
	ca = 0
	v = g + 8
	w = g + 48
	x = c + 12
	goto O
Q:
	if 0 < U {
		goto aX
	}
	ba = L
	bb = V
aY:
	cb = *(*int32)(unsafe.Add(a, uint32(v)))
	cc = base.B2i32(cb < 0)
	if cb < 0 {
		bo = c
		bp = cc
		bq = ba
		br = n
		bs = o
		bt = bb
		bu = v
		bv = w
		bw = x
		goto ag
	}
	bc = cc
	W = ba
	X = bb
	goto R
aX:
	if U < L {
		goto aZ
	}
	y = L
a0:
	if y != 0 {
		goto a1
	}
a2:
	a9 = y + V
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	d4 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d4 + y
	d5 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d5 - y
	av = L - y
	d6 = base.B2i32(av <= 0)
	if av <= 0 {
		ax = d6
		Y = av
		ay = n
		az = o
		aA = a9
		aB = v
		aC = w
		aD = x
		goto c
	}
	ba = av
	bb = a9
	goto aY
aZ:
	y = U
	goto a0
a1:
	d2 = *(*int32)(unsafe.Add(a, uint32(w)))
	d3 = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, V+af, d2+d3, y)
	goto a2
S:
	m.StepsLeft = b - 1
	d8 = Fn5003(m, g)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		z = c
		A = bc
		B = W
		C = n
		D = o
		E = X
		F = v
		G = w
		H = x
		I = 2
		goto a
	}
	aw = d8
	goto T
U:
	eb = base.B2i32(aw < 0)
	if aw < 0 {
		ax = eb
		Y = W
		ay = n
		az = o
		aA = X
		aB = v
		aC = w
		aD = x
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(o)))
	U = ec
	L = W
	V = X
	goto P
V:
	cd = ax
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aE
	m.StepsLeft = b
	return 10
Z:
	bk = 0
	eg = m.G1
	if eg == 2 {
		goto a3
	}
	cf = bk
	cg = bk
a4:
	en = m.G1
	if en == 2 {
		goto a5
	}
	ch = bk
a6:
	eu = m.G1
	if eu == 0 {
		goto a7
	}
	bm = cf
	bn = cg
a8:
	ew = m.G1
	cj = 0
	if base.B2i32(ew == cj)|base.B2i32(ch == cj) != 0 {
		goto a9
	}
ba:
	ey = m.G1
	if ey == 0 {
		goto bb
	}
h:
	eI = m.G1
	if eI == 1 {
		z = c
		A = aF
		B = aG
		C = aH
		D = aI
		E = aJ
		F = aK
		G = aL
		H = aM
		I = 3
		goto a
	}
	goto aa
a3:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 8
	ek = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(ce)))
	em = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	cf = em
	cg = el
	goto a4
bc:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = bn
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = bm
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 8
	goto h
a5:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	ch = et
	goto a6
a7:
	ev = m.G0
	bl = ev - 16
	m.G0 = bl
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = ci
	bm = ci
	bn = bl
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn8056(m, bm)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		goto bc
	}
	goto ba
bb:
	m.G0 = bn + 16
	goto h
ab:
	eK = *(*int32)(unsafe.Add(a, _consts[56]))
	aN = eK
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3962(m, aN, 17962768, 0)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		z = aN
		A = aF
		B = aG
		C = aH
		D = aI
		E = aJ
		F = aK
		G = aL
		H = aM
		I = 4
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bx = 0
	eP = m.G1
	if eP == 2 {
		goto bd
	}
	cm = bx
	cn = bx
be:
	eW = m.G1
	if eW == 2 {
		goto bf
	}
	co = bx
bg:
	e3 = m.G1
	if e3 == 0 {
		goto bh
	}
	bz = cm
	bA = cn
bi:
	e5 = m.G1
	cq = 0
	if base.B2i32(e5 == cq)|base.B2i32(co == cq) != 0 {
		goto bj
	}
bk:
	e7 = m.G1
	if e7 == 0 {
		goto bl
	}
i:
	fh = m.G1
	if fh == 1 {
		z = bo
		A = bp
		B = bq
		C = br
		D = bs
		E = bt
		F = bu
		G = bv
		H = bw
		I = 5
		goto a
	}
	goto ai
bd:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 8
	eT = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(cl)))
	eV = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	cm = eV
	cn = eU
	goto be
bm:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = bA
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = bz
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 8
	goto i
bf:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	co = e2
	goto bg
bh:
	e4 = m.G0
	by = e4 - 16
	m.G0 = by
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = cp
	bz = cp
	bA = by
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn8056(m, bz)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto bm
	}
	goto bk
bl:
	m.G0 = bA + 16
	goto i
aj:
	fj = *(*int32)(unsafe.Add(a, _consts[56]))
	bB = fj
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3962(m, bB, 17962768, 0)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		z = bB
		A = bp
		B = bq
		C = br
		D = bs
		E = bt
		F = bu
		G = bv
		H = bw
		I = 6
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5303(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bp, bq, br, bs, bt, u, bu, bv, bw, bx, by, p, aB, aC, aD int32
	var aE, bz, bA, bB, bC, bD, bE, bF, aa, bG, bH, H, bI, I, J, K int32
	var L, bJ, aF, bK, bL, bM, bN, bO, h, bP, bQ, bR, bS, bT, bU, bV int32
	var c, aG, aH, v, w, ab, ac, bW, bX, bY, bZ, b0, b1, b2, g, b3 int32
	var b4, aI, q, x, b5, b6, aJ, aK, ad, r, f, b7, N, ae, af, b8 int32
	var aL, b9, ca, aM, cb, aN, aO, cc, aP, e, ag, cd, O, ce, cf, cg int32
	var ch, ci, P, cj, ck, cl, cm, ah, aQ, aR, aS, cn, co, cp, cq, cr int32
	var cs, ct, ai, cu, cv, aj, ak, cw, aT, al, aU, aV, aW, cx, aX, y int32
	var am, z, Q, an, R, cy, cz, aY, cA, cB, cC, aZ, a0, ao, S, ap int32
	var cD, T, aq, ar, cE, a1, cF, cG, a2, cH, a3, as, cI, at, a4, cJ int32
	var a5, U, cK, a6, a7, a8, a9, cL, cM, cN, cO, cP, cQ, V, cR, cS int32
	var cT, A, ba, cU, W, cV, X, s, cW, cX, cY, B, cZ, c0, c1, c2 int32
	var bb, c3, t, C, D, E, c4, c5, c6, bc, au, av, aw, c7, c8, Y int32
	var c9, da, db, bd, be, bf, bg, dc, dd, ax, de, df, dg, i, j, k int32
	var l, n, dh, di, dj, dk, dl, dm, o, dn, do, dp, dq, F, dr, ds int32
	var dt, du, dv, Z, ay, az, aA, dw, dx, bh, dy, bi, dz, bj, bk, bl int32
	var bm, bn, bo, dA, dB, dC, dD, dE, dF, G, dG, dH, dI int32
	d = 0
	bp = m.G1
	if bp == 2 {
		goto h
	}
	p = l0
	aB = d
	aC = d
	aD = d
	aE = d
i:
	bz = m.G1
	if bz == 2 {
		goto j
	}
	aa = d
k:
	bG = m.G1
	if bG == 0 {
		goto l
	}
	I = aB
	J = aC
	K = aD
	L = aE
m:
	bJ = m.G1
	aF = 0
	if base.B2i32(bJ == aF)|base.B2i32(aa == aF) != 0 {
		goto n
	}
	F = J
o:
	dr = m.G1
	if dr == 0 {
		goto p
	}
	Z = p
	ay = I
	az = K
	aA = L
q:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(aa == 1) != 0 {
		goto r
	}
	bi = Z
s:
	dz = m.G1
	if dz == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 20
	bt = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	by = *(*int32)(unsafe.Add(a, uint32(u)+16))
	p = bu
	aB = by
	aC = bv
	aD = bx
	aE = bw
	goto i
e:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = bo
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bk
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 20
	m.StepsLeft = b
	return 0
j:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	aa = bF
	goto k
l:
	bH = m.G0
	H = bH - 16
	m.G0 = H
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	I = H + 12
	J = H
	K = bI
	L = H + 8
	goto m
n:
	bK = m.G1
	if bK == 2 {
		goto u
	}
	c = K
	aG = d
	aH = d
	v = d
	w = d
	ab = I
	ac = L
v:
	bW = m.G1
	if bW == 2 {
		goto w
	}
	g = d
x:
	b3 = m.G1
	if b3 == 0 {
		goto y
	}
	q = aG
	x = aH
z:
	b5 = m.G1
	if b5 == 0 {
		goto A
	}
	ad = q
	r = v
	f = w
B:
	b7 = m.G1
	if b7 == 0 {
		goto C
	}
	af = ad
D:
	b8 = m.G1
	aL = 0
	if base.B2i32(b8 == aL)|base.B2i32(g == aL) != 0 {
		goto E
	}
F:
	ca = m.G1
	if ca == 0 {
		goto G
	}
	aM = af
H:
	cb = m.G1
	if cb == 0 {
		goto I
	}
	e = c
	ag = aM
J:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 1) != 0 {
		goto K
	}
	W = ag
L:
	cV = m.G1
	if cV == 0 {
		goto M
	}
	X = W
	s = r
N:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(g == 2) != 0 {
		goto O
	}
	B = X
P:
	cZ = m.G1
	if cZ|B == 0 {
		bd = e
		be = B
		bf = s
		bg = f
		goto Q
	}
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
	bb = e
S:
	c3 = m.G1
	if c3 == 0 {
		goto T
	}
	t = bb
	C = B
	D = s
	E = f
c:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(g == 4) != 0 {
		goto U
	}
V:
	c6 = m.G1
	if c6 == 0 {
		goto W
	}
	bc = t
	au = C
	av = D
	aw = E
X:
	c7 = m.G1
	if c7 == 0 {
		goto Y
	}
	Y = bc
Z:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
ab:
	db = m.G1
	if db == 0 {
		goto ac
	}
	bd = Y
	be = au
	bf = av
	bg = aw
Q:
	dc = m.G1
	if dc == 0 {
		goto ad
	}
	ax = bd
ae:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
ag:
	dg = m.G1
	if dg == 0 {
		goto ah
	}
f:
	dq = m.G1
	if dq == 1 {
		bj = p
		bk = I
		bl = J
		bm = K
		bn = L
		bo = 0
		goto e
	}
	F = J
	goto o
u:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 28
	bO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = bP
	aG = bV
	aH = bR
	v = bS
	w = bT
	ab = bU
	ac = bQ
	goto v
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = n
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = l
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 28
	goto f
w:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	g = b2
	goto x
y:
	b4 = m.G0
	aI = b4 - 16
	m.G0 = aI
	q = base.B2i32(c == 0)
	x = aI
	goto z
A:
	if q != 0 {
		t = c
		C = q
		D = v
		E = w
		goto c
	}
	if c&3 != 0 {
		t = c
		C = q
		D = v
		E = w
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b6&31 != 12 {
		t = c
		C = q
		D = v
		E = w
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aK = aJ & -2
	ad = aK
	r = aK
	f = aJ
	goto B
C:
	N = ad
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 17962992 {
		aM = N
		goto H
	}
	ae = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if ae != 0 {
		N = ae
		goto ai
	}
	af = ae
	goto D
E:
	m.StepsLeft = b - 1
	Fn3988(m, r, 17962992)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		i = c
		j = af
		k = r
		l = f
		n = 0
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aN = c + 20
	aO = f & 1
	if aO != 0 {
		goto aj
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = cc
ak:
	e = aP
	ag = aO
	goto J
aj:
	aP = aN
	goto ak
K:
	O = 0
	ce = m.G1
	if ce == 2 {
		goto al
	}
	ah = e
	aQ = O
	aR = O
	aS = O
am:
	cn = m.G1
	if cn == 2 {
		goto an
	}
	ai = O
ao:
	cu = m.G1
	if cu == 0 {
		goto ap
	}
	aj = aQ
	ak = aS
aq:
	cw = m.G1
	if ak != 0 {
		goto ar
	}
	aT = 1
as:
	if aT == 0 {
		U = aj
		goto d
	}
	al = ah
	aU = aj
	aV = aR
	aW = ak
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = m.G1
	if cx == 0 {
		goto au
	}
	z = al
	Q = aU
	an = aV
	R = aW
av:
	cy = m.G1
	if cy == 0 {
		goto aw
	}
ax:
	cz = m.G1
	aY = 0
	if base.B2i32(cz == aY)|base.B2i32(ai == aY) != 0 {
		goto ay
	}
az:
	cB = m.G1
	if cB == 0 {
		goto aA
	}
aB:
	cC = m.G1
	if cC == 0 {
		goto aC
	}
	ao = Q
	S = an
	ap = R
aD:
	cD = m.G1
	if cD == 0 {
		goto aE
	}
	ar = ao
aF:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(ai == 1) != 0 {
		goto aG
	}
aH:
	cG = m.G1
	if cG == 0 {
		goto aI
	}
	a2 = ar
aJ:
	cH = m.G1
	if cH == 0 {
		goto aK
	}
	a5 = a2
aL:
	U = a5
d:
	cK = m.G1
	if cK == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ba = 1
	cU = m.G1
	if cU == ba {
		i = e
		j = ag
		k = r
		l = f
		n = ba
		goto a
	}
	W = A
	goto L
al:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(P)))
	ck = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ah = cj
	aQ = ck
	aR = cm
	aS = cl
	goto am
g:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = a9
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(V))) = z
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = a7
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 16
	A = 0
	goto b
an:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	ai = ct
	goto ao
ap:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ah+8))))
	aj = 1
	ak = cv & 128
	goto aq
ar:
	aT = cw
	goto as
au:
	aX = 0
	y = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if y == 2 {
		U = aX
		goto d
	}
	if y == 0 {
		goto aN
	}
	if y&3 != 0 {
		goto aO
	}
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if am&2048 != 0 {
		goto aP
	}
	z = y
	Q = aX
	an = am
	R = am&31 - 5
	goto av
aN:
	A = 1
	goto b
aO:
	A = 1
	goto b
aP:
	A = 1
	goto b
aw:
	switch R {
	case 0:
		U = Q
		goto d
	default:
	case 7:
		goto aB
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn3989(m, z, 16829635)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		a6 = Q
		a7 = an
		a8 = R
		a9 = 0
		goto g
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	aZ = *(*int32)(unsafe.Add(a, uint32(z+16)))
	a0 = aZ & -2
	ao = a0
	S = aZ
	ap = a0
	goto aD
aE:
	T = ao
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 17962992 {
		a2 = T
		goto aJ
	}
	aq = *(*int32)(unsafe.Add(a, uint32(T+52)))
	if aq != 0 {
		T = aq
		goto aQ
	}
	ar = aq
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn3988(m, ap, 17962992)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cF = m.G1
	if cF == a1 {
		a6 = ar
		a7 = S
		a8 = ap
		a9 = a1
		goto g
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	a3 = z + 20
	as = 1
	if S&as == 0 {
		goto aR
	}
	at = a3
aS:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(at+8))))
	cJ = base.B2i32(a4&128 == 0)
	if a4&128 == 0 {
		al = at
		aU = as
		aV = S
		aW = cJ
		goto at
	}
	a5 = as
	goto aL
aR:
	cI = *(*int32)(unsafe.Add(a, uint32(a3)))
	at = cI
	goto aS
aM:
	A = U
	goto b
M:
	if W != 0 {
		bc = e
		au = W
		av = r
		aw = f
		goto X
	}
	X = x + 12
	s = x + 8
	goto N
O:
	m.StepsLeft = b - 1
	cX = Fn5293(m, e, X, s)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		i = e
		j = X
		k = s
		l = f
		n = 2
		goto a
	}
	B = cX
	goto P
R:
	m.StepsLeft = b - 1
	c1 = Fn5293(m, e, ab, ac)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		i = e
		j = B
		k = s
		l = f
		n = 3
		goto a
	}
	bb = c1
	goto S
T:
	m.G0 = x + 16
	goto f
U:
	m.StepsLeft = b - 1
	Fn3989(m, t, 16829635)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		i = t
		j = C
		k = D
		l = E
		n = 4
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	c8 = *(*int32)(unsafe.Add(a, _consts[61]))
	Y = c8
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3962(m, Y, 16984373, 0)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		i = Y
		j = au
		k = av
		l = aw
		n = 5
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	dd = *(*int32)(unsafe.Add(a, _consts[62]))
	ax = dd
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3962(m, ax, 16984669, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		i = ax
		j = be
		k = bf
		l = bg
		n = 6
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ds = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(F)+8))
	du = *(*int32)(unsafe.Add(a, uint32(p+8)))
	dv = *(*int32)(unsafe.Add(a, uint32(p+4)))
	Z = dv
	ay = dt
	az = ds
	aA = du
	goto q
r:
	m.StepsLeft = b - 1
	dx = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, az, ay, aA)
	a = m.M
	b = m.StepsLeft
	bh = 1
	dy = m.G1
	if dy == bh {
		bj = Z
		bk = ay
		bl = F
		bm = az
		bn = aA
		bo = bh
		goto e
	}
	bi = dx
	goto s
t:
	m.G0 = F + 16
	m.StepsLeft = b
	return bi
}
func Fn5380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, cA, cB, cC, cD, cE, h, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var c, e, d, bv, G, H, bw, I, i, cO, cP, cQ, cR, cS, cT, cU int32
	var k, cV, cW, bx, y, l, cX, cY, by, bz, ab, aP, ac, cZ, J, bA int32
	var aQ, aR, aS, c0, bB, c1, c2, bC, bD, c3, bE, c4, bF, aT, ad, f int32
	var z, p, c5, c6, bG, c7, aU, c8, ae, c9, aV, bH, A, K, n, da int32
	var bI, db, af, dc, dd, de, df, dg, ag, dh, di, dj, dk, aW, bJ, bK int32
	var bL, dl, dm, dn, do, dp, dq, dr, aX, ds, dt, aY, aZ, du, bM, a0 int32
	var bN, bO, bP, dv, bQ, L, a1, N, ah, a2, ai, dw, dx, bR, dy, dz int32
	var dA, bS, bT, a3, aj, a4, dB, ak, a5, a6, dC, bU, dD, dE, bV, dF int32
	var bW, a7, dG, a8, bX, dH, bY, al, dI, bZ, b0, b1, b2, dJ, dK, dL int32
	var dM, dN, dO, am, dP, dQ, dR, O, dS, an, dT, b3, P, dU, b4, b5 int32
	var ao, Q, dV, b6, b7, b8, ap, R, aq, dW, dX, dY, B, dZ, d0, a9 int32
	var b9, ca, ba, ar, as, d1, at, d2, d3, d4, d5, d6, au, d7, d8, d9 int32
	var ea, av, bb, cb, bc, eb, ec, ed, ee, ef, eg, eh, aw, ei, ej, ax int32
	var ek, cc, bd, C, D, E, el, g, em, cd, ce, ay, S, az, be, en int32
	var aA, bf, bg, eo, cf, ep, eq, bh, er, cg, es, aB, et, bi, ch, ci int32
	var bj, cj, ck, cl, eu, cm, bk, bl, bm, ev, ew, aC, ex, cn, ey, ez int32
	var T, aD, aE, aF, eA, eB, eC, bn, bo, bp, bq, br, eD, eE, eF, eG int32
	var eH, eI, aG, eJ, eK, eL, co, eM, bs, eN, aH, aI, cp, cq, cr, cs int32
	var aJ, aK, aL, aM, aN, U, aO, eO, F, V, W, X, Y, Z, aa, eP int32
	var eQ, eR, ct, cu, cv, cw, cx, cy, cz, eS, eT, bt, eU, eV, eW, q int32
	var r, s, t, u, v, w, x, eX, eY, eZ, e0, e1, e2, j, e3, e4 int32
	var e5 int32
	var bu int64
	o = 0
	cA = m.G1
	if cA == 2 {
		goto j
	}
	c = l0
	e = l1
	d = l2
	bv = o
	G = o
	H = o
	bw = o
	I = o
	i = o
k:
	cO = m.G1
	if cO == 2 {
		goto l
	}
	k = o
m:
	cV = m.G1
	if cV == 0 {
		goto n
	}
	y = bv
	l = bw
o:
	cX = m.G1
	if cX == 0 {
		goto p
	}
	ab = y
	aP = G
	ac = I
q:
	cZ = m.G1
	if cZ == 0 {
		goto r
	}
	aR = aP
	aS = H
s:
	c0 = m.G1
	bB = 0
	if base.B2i32(c0 == bB)|base.B2i32(k == bB) != 0 {
		goto t
	}
u:
	c2 = m.G1
	if c2 == 0 {
		goto v
	}
	bC = aR
	bD = aS
w:
	c3 = m.G1
	if c3 == 0 {
		goto x
	}
	ad = ab
	f = bC
	z = bD
	p = ac
y:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
	aU = ad
A:
	c8 = m.G1
	if c8 != 0 {
		goto B
	}
	ae = base.B2i32(aU == 0)
C:
	c9 = m.G1
	if c9 == 0 {
		goto D
	}
	A = ae
	K = z
	n = i
E:
	da = m.G1
	if K != 0 {
		goto F
	}
	bI = 1
G:
	if bI != 0 {
		goto H
	}
	P = K
I:
	dU = m.G1
	if dU == 0 {
		goto J
	}
	ao = c
	Q = p
K:
	dV = m.G1
	if dV == 0 {
		goto L
	}
	ap = ao
	R = d
	aq = A
M:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(k == 3) != 0 {
		goto N
	}
	B = ap
O:
	dZ = m.G1
	if dZ == 0 {
		goto P
	}
	ca = R
Q:
	ba = B
	ar = ca
	as = aq
R:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(k == 4) != 0 {
		goto S
	}
	bs = ba
T:
	eN = m.G1
	if eN == 0 {
		goto U
	}
	cq = bs
	cr = f
	cs = Q
V:
	aJ = cq
	aK = ar
	aL = as
	aM = cr
	aN = P
	U = cs
	aO = n
c:
	eO = m.G1
	if eO == 0 {
		goto W
	}
	F = aJ
	V = aK
	W = aL
	X = aM
	Y = aN
	Z = U
	aa = aO
d:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(k == 5) != 0 {
		goto X
	}
Y:
	eR = m.G1
	if eR == 0 {
		goto Z
	}
	ct = F
	cu = V
	cv = W
	cw = X
	cx = Y
	cy = Z
	cz = aa
aa:
	eS = m.G1
	if eS == 0 {
		goto ab
	}
	bt = ct
ac:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(k == 6) != 0 {
		goto ad
	}
ae:
	eW = m.G1
	if eW == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 36
	cE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	cG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cM = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = cF
	e = cN
	d = cG
	bv = cH
	G = cI
	H = cL
	bw = cJ
	I = cK
	i = cM
	goto k
a:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = x
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = w
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 36
	m.StepsLeft = b
	return 0
l:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	k = cU
	goto m
n:
	cW = m.G0
	bx = cW - 16
	m.G0 = bx
	y = base.B2i32(c == 0)
	l = bx
	goto o
p:
	if y != 0 {
		F = c
		V = d
		W = y
		X = G
		Y = H
		Z = I
		aa = i
		goto d
	}
	if c&3 != 0 {
		F = c
		V = d
		W = y
		X = G
		Y = H
		Z = I
		aa = i
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if cY&31 != 12 {
		F = c
		V = d
		W = y
		X = G
		Y = H
		Z = I
		aa = i
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bz = by & -2
	ab = bz
	aP = bz
	ac = by
	goto q
r:
	J = aP
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = base.B2i32(J == 17962992)
	if J == 17962992 {
		bC = J
		bD = bA
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if aQ != 0 {
		J = aQ
		goto ag
	}
	aR = aQ
	aS = bA
	goto s
t:
	m.StepsLeft = b - 1
	Fn3988(m, ab, 17962992)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		q = c
		r = d
		s = ab
		t = aR
		u = aS
		v = ac
		w = i
		x = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bE = c + 20
	if ac&1 == 0 {
		goto ah
	}
	bF = bE
ai:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aT
	ad = l + 8
	f = bF
	z = l + 12
	p = aT
	goto y
ah:
	c4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = c4
	goto ai
z:
	m.StepsLeft = b - 1
	c6 = Fn5293(m, f, z, ad)
	a = m.M
	b = m.StepsLeft
	bG = 1
	c7 = m.G1
	if c7 == bG {
		q = c
		r = d
		s = ad
		t = f
		u = z
		v = p
		w = i
		x = bG
		goto a
	}
	aU = c6
	goto A
B:
	ae = aU
	goto C
D:
	if ae != 0 {
		aJ = c
		aK = d
		aL = ae
		aM = f
		aN = z
		U = p
		aO = i
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aV == 0 {
		aJ = c
		aK = d
		aL = aV
		aM = f
		aN = z
		U = p
		aO = i
		goto c
	}
	bH = d & 1
	A = aV
	K = base.B2i32(bH == 0)
	n = bH
	goto E
F:
	bI = da
	goto G
H:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(k == 2) != 0 {
		goto aj
	}
	an = K
ak:
	dT = m.G1
	if an != 0 {
		goto al
	}
	b3 = 1
am:
	if b3 == 0 {
		aJ = c
		aK = d
		aL = A
		aM = f
		aN = an
		U = p
		aO = n
		goto c
	}
	P = an
	goto I
aj:
	af = 0
	dc = m.G1
	if dc == 2 {
		goto an
	}
	aW = f
	bJ = af
	bK = af
	bL = af
ao:
	dl = m.G1
	if dl == 2 {
		goto ap
	}
	aX = af
aq:
	ds = m.G1
	if ds == 0 {
		goto ar
	}
	aY = bJ
	aZ = bL
as:
	du = m.G1
	if aZ != 0 {
		goto at
	}
	bM = 1
au:
	if bM == 0 {
		al = aY
		goto e
	}
	a0 = aW
	bN = aY
	bO = bK
	bP = aZ
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = m.G1
	if dv == 0 {
		goto aw
	}
	N = a0
	ah = bN
	a2 = bO
	ai = bP
ax:
	dw = m.G1
	if dw == 0 {
		goto ay
	}
az:
	dx = m.G1
	bR = 0
	if base.B2i32(dx == bR)|base.B2i32(aX == bR) != 0 {
		goto aA
	}
aB:
	dz = m.G1
	if dz == 0 {
		goto aC
	}
aD:
	dA = m.G1
	if dA == 0 {
		goto aE
	}
	a3 = ah
	aj = a2
	a4 = ai
aF:
	dB = m.G1
	if dB == 0 {
		goto aG
	}
	a6 = a3
aH:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(aX == 1) != 0 {
		goto aI
	}
aJ:
	dE = m.G1
	if dE == 0 {
		goto aK
	}
	bV = a6
aL:
	dF = m.G1
	if dF == 0 {
		goto aM
	}
	bY = bV
aN:
	al = bY
e:
	dI = m.G1
	if dI == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dS = m.G1
	if dS == 1 {
		q = c
		r = d
		s = A
		t = f
		u = K
		v = p
		w = n
		x = 2
		goto a
	}
	an = O
	goto ak
an:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 16
	dg = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(ag)))
	di = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aW = dh
	bJ = di
	bK = dk
	bL = dj
	goto ao
h:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = b2
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(am))) = N
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = b0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 16
	O = 0
	goto b
ap:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aX = dr
	goto aq
ar:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aW+8))))
	aY = 1
	aZ = dt & 128
	goto as
at:
	bM = du
	goto au
aw:
	bQ = 0
	L = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	if L == 2 {
		al = bQ
		goto e
	}
	if L == 0 {
		goto aP
	}
	if L&3 != 0 {
		goto aQ
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a1&2048 != 0 {
		goto aR
	}
	N = L
	ah = bQ
	a2 = a1
	ai = a1&31 - 5
	goto ax
aP:
	O = 1
	goto b
aQ:
	O = 1
	goto b
aR:
	O = 1
	goto b
ay:
	switch ai {
	case 0:
		al = ah
		goto e
	default:
	case 7:
		goto aD
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn3989(m, N, 16829635)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		bZ = ah
		b0 = a2
		b1 = ai
		b2 = 0
		goto h
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	bS = *(*int32)(unsafe.Add(a, uint32(N+16)))
	bT = bS & -2
	a3 = bT
	aj = bS
	a4 = bT
	goto aF
aG:
	ak = a3
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 17962992 {
		bV = ak
		goto aL
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	if a5 != 0 {
		ak = a5
		goto aS
	}
	a6 = a5
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn3988(m, a4, 17962992)
	a = m.M
	b = m.StepsLeft
	bU = 1
	dD = m.G1
	if dD == bU {
		bZ = a6
		b0 = aj
		b1 = a4
		b2 = bU
		goto h
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	bW = N + 20
	a7 = 1
	if aj&a7 == 0 {
		goto aT
	}
	a8 = bW
aU:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(a8+8))))
	dH = base.B2i32(bX&128 == 0)
	if bX&128 == 0 {
		a0 = a8
		bN = a7
		bO = aj
		bP = dH
		goto av
	}
	bY = a7
	goto aN
aT:
	dG = *(*int32)(unsafe.Add(a, uint32(bW)))
	a8 = dG
	goto aU
aO:
	O = al
	goto b
al:
	b3 = dT
	goto am
J:
	b4 = 4
	b5 = *(*int32)(unsafe.Add(a, uint32(f+b4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(e+36))) = bu
	*(*int32)(unsafe.Add(a, uint32(e+32))) = 1
	*(*int64)(unsafe.Add(a, uint32(e+24))) = bu
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(e+12))) = uint8(base.B2i32(n == 0))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = b5
	*(*int32)(unsafe.Add(a, uint32(e+b4))) = A
	*(*int64)(unsafe.Add(a, uint32(e+44))) = bu
	if d&2 != 0 {
		goto aV
	}
aW:
	ao = base.B2i32(d&4 == 0)
	Q = b5
	goto K
aV:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 16936084
	goto aW
L:
	if ao != 0 {
		ba = ao
		ar = d
		as = A
		goto R
	}
	b6 = 12
	b7 = d & b6
	if b7 == b6 {
		goto aX
	}
	b8 = 1
aY:
	ap = b8
	R = b7
	aq = e + 36
	goto M
aX:
	b8 = 2
	goto aY
N:
	m.StepsLeft = b - 1
	dX = Fn4506(m, ap, 4)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		q = ap
		r = R
		s = aq
		t = f
		u = P
		v = Q
		w = n
		x = 3
		goto a
	}
	B = dX
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(aq))) = B
	d0 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*int32)(unsafe.Add(a, uint32(B))) = d0
	if R == 12 {
		goto aZ
	}
	b9 = R
a0:
	*(*int32)(unsafe.Add(a, uint32(e+48))) = B
	ca = b9
	goto Q
aZ:
	a9 = B + 4
	*(*int32)(unsafe.Add(a, uint32(e+40))) = a9
	*(*int32)(unsafe.Add(a, uint32(a9))) = 1
	b9 = a9
	goto a0
S:
	at = 0
	d2 = m.G1
	if d2 == 2 {
		goto a1
	}
	av = f
	bb = at
	cb = at
	bc = at
a2:
	eb = m.G1
	if eb == 2 {
		goto a3
	}
	aw = at
a4:
	ei = m.G1
	if ei == 0 {
		goto a5
	}
	ax = cb
a6:
	ek = m.G1
	if ax != 0 {
		goto a7
	}
	cc = 1
a8:
	if cc != 0 {
		goto a9
	}
	bj = av
	cj = bb
	ck = ax
	cl = bc
ba:
	eu = m.G1
	if eu == 0 {
		goto bb
	}
	cm = bj
	bk = cj
	bl = ck
	bm = cl
bc:
	ev = m.G1
	if ev == 0 {
		goto bd
	}
	aC = cm
be:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(aw == 1) != 0 {
		goto bf
	}
bg:
	ez = m.G1
	if ez == 0 {
		goto bh
	}
	T = aC
	aD = bk
	aE = bl
	aF = bm
f:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(aw == 2) != 0 {
		goto bi
	}
bj:
	eC = m.G1
	if eC == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eM = m.G1
	if eM == 1 {
		q = ba
		r = ar
		s = as
		t = f
		u = P
		v = Q
		w = n
		x = 4
		goto a
	}
	bs = co
	goto T
a1:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 16
	d6 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(au)))
	d8 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = d7
	bb = ea
	cb = d8
	bc = d9
	goto a2
g:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = br
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bn
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bo
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 16
	co = 0
	goto i
a3:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	aw = eh
	goto a4
a5:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(av+9))))
	ax = base.B2i32(ej&2 == 0)
	goto a6
a7:
	cc = ek
	goto a8
a9:
	bd = av
	C = bb
	D = ax
	E = bc
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = m.G1
	if el == 0 {
		goto bm
	}
	ay = bd
	S = C
	az = D
	be = E
bn:
	en = m.G1
	if en == 0 {
		goto bo
	}
	bg = be
bp:
	eo = m.G1
	cf = 0
	if base.B2i32(eo == cf)|base.B2i32(aw == cf) != 0 {
		goto bq
	}
br:
	eq = m.G1
	if eq == 0 {
		goto bs
	}
	bh = bg
bt:
	er = m.G1
	if er == 0 {
		goto bu
	}
	ch = ay
	ci = az
bv:
	bj = ch
	cj = S
	ck = ci
	cl = bh
	goto ba
bm:
	g = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	if g == 2 {
		cm = g
		bk = C
		bl = D
		bm = E
		goto bc
	}
	if g == 0 {
		T = g
		aD = C
		aE = D
		aF = E
		goto f
	}
	if g&3 != 0 {
		T = g
		aD = C
		aE = D
		aF = E
		goto f
	}
	em = *(*int32)(unsafe.Add(a, uint32(g)))
	if em&31 != 12 {
		T = g
		aD = C
		aE = D
		aF = E
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ce = cd & -2
	ay = g
	S = cd
	az = ce
	be = ce
	goto bn
bo:
	aA = be
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == 17962992 {
		bh = aA
		goto bt
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aA+52)))
	if bf != 0 {
		aA = bf
		goto bw
	}
	bg = bf
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn3988(m, az, 17962992)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		bn = ay
		bo = S
		bp = az
		bq = bg
		br = 0
		goto g
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	cg = ay + 20
	if S&1 == 0 {
		goto bx
	}
	aB = cg
by:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aB+9))))
	bi = et & 2
	if bi != 0 {
		bd = aB
		C = S
		D = bi
		E = bh
		goto bl
	}
	ch = aB
	ci = bi
	goto bv
bx:
	es = *(*int32)(unsafe.Add(a, uint32(cg)))
	aB = es
	goto by
bb:
	co = bj
	goto i
bd:
	ew = *(*int32)(unsafe.Add(a, _consts[62]))
	aC = ew
	goto be
bf:
	m.StepsLeft = b - 1
	Fn3962(m, aC, 16984575, 0)
	a = m.M
	b = m.StepsLeft
	cn = 1
	ey = m.G1
	if ey == cn {
		bn = aC
		bo = bk
		bp = bl
		bq = bm
		br = cn
		goto g
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	m.StepsLeft = b - 1
	Fn3989(m, T, 16829635)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		bn = T
		bo = aD
		bp = aE
		bq = aF
		br = 2
		goto g
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aH = bs + 16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI == -1 {
		ct = aH
		cu = ar
		cv = as
		cw = aI
		cx = P
		cy = Q
		cz = n
		goto aa
	}
	cp = 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI + cp
	cq = aH
	cr = aI
	cs = cp
	goto V
W:
	m.G0 = l + 16
	m.StepsLeft = b
	return U
X:
	m.StepsLeft = b - 1
	Fn3989(m, F, 16829635)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		q = F
		r = V
		s = W
		t = X
		u = Y
		v = Z
		w = aa
		x = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	eT = *(*int32)(unsafe.Add(a, _consts[63]))
	bt = eT
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3962(m, bt, 16983483, 0)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		q = bt
		r = cu
		s = cv
		t = cw
		u = cx
		v = cy
		w = cz
		x = 6
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5974(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, ax, ay, az, aA, aB, P, aC, aD, y, Q, aE, aF, aG, aH, aI int32
	var aJ, aK, R, aL, aM, S, g, aN, h, T, i, aO, aP, U, f, z int32
	var aQ, aR, d, e, b, V, aS, W, A, X, Y, Z, aT, aa, aU, ab int32
	var ac, ad, aV, ae, aW, j, af, B, C, aX, n, aY, ag, D, aZ, k int32
	var ah, E, a0, F, ai, aj, a1, a2, ak, al, G, o, H, a3, a4, p int32
	var q, r, s, a5, am, I, a6, a7, a8, a9, ba, t, bb, bc, bd, be int32
	var u, J, an, ao, bf, bg, bh, bi, bj, bk, bl, ap, bm, bn, bo, K int32
	var L, bp, aq, bq, br, ar, bs, bt, bu, bv, bw, bx, by, v, bz, bA int32
	var bB, as, bC, at, bD, bE, bF, bG, bH, bI, bJ, au, bK, bL, bM int32
	var l float64
	var av, w, aw, N, x int64
	O = 0
	ax = m.G1
	if ax == 2 {
		goto h
	}
	y = l0
	Q = O
i:
	aE = m.G1
	if aE == 2 {
		goto j
	}
	R = O
k:
	aL = m.G1
	if aL == 0 {
		goto l
	}
	r = y
	s = Q
m:
	a5 = m.G1
	am = 0
	if base.B2i32(a5 == am)|base.B2i32(R == am) != 0 {
		goto n
	}
	at = r
o:
	bD = m.G1
	if bD == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 8
	aB = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	aD = *(*int32)(unsafe.Add(a, uint32(P)+4))
	y = aC
	Q = aD
	goto i
q:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(au))) = r
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = s
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 8
	m.StepsLeft = c
	return 0
j:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	R = aK
	goto k
l:
	aM = m.G0
	S = 32
	g = aM - S
	m.G0 = g
	l = *(*float64)(unsafe.Add(a, uint32(y+12)))
	aN = m.G0
	h = aN - S
	m.G0 = h
	if base.F64_eq(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto r
	}
	if base.F64_ne(l, l) != 0 {
		goto s
	}
	U = 0
	m.StepsLeft = c - 1
	f = Fn8390(m, l, U, U, h+20, h+24, h+28)
	a = m.M
	c = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if aQ != 0 {
		goto t
	}
	d = g
u:
	e = z - f
	b = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if b <= 0 {
		goto c
	}
	if e <= b {
		goto c
	}
	if b != 0 {
		goto v
	}
w:
	V = b + d
	aS = 46
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(aS)
	W = V + 1
	A = e - b
	if A != 0 {
		goto x
	}
y:
	p = W + A
a:
	m.StepsLeft = c - 1
	Fn9834(m, f)
	a = m.M
	c = m.StepsLeft
	q = p - g
b:
	m.G0 = h + 32
	r = q
	s = g
	goto m
r:
	T = base.F64_gt(l, float64(0))
	if T != 0 {
		goto z
	}
	i = 9
A:
	if i == 0 {
		q = i
		goto b
	}
	base.MemoryCopy(m, g, T+16777934, i)
	q = i
	goto b
z:
	i = 8
	goto A
s:
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(aO)
	aP = int32(*(*uint16)(unsafe.Add(a, _consts[65])))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aP)
	q = 3
	goto b
t:
	aR = 45
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aR)
	d = g + 1
	goto u
c:
	X = b - 1
	if uint32(X) <= 14 {
		goto B
	}
	aa = 3
	if uint32(b+aa) <= uint32(aa) {
		goto C
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ae = 1
	aW = 46
	*(*uint8)(unsafe.Add(a, uint32(d+ae))) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aV)
	if 0 < b {
		goto D
	}
	j = ae - b
E:
	af = 2
	B = d + af
	if af <= e {
		goto F
	}
	aX = 48
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aX)
	n = d + 3
G:
	aY = 101
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aY)
	if 0 < b {
		goto H
	}
	ag = 45
I:
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(ag)
	D = n + 2
	if 100 <= uint32(j) {
		goto J
	}
	H = D
K:
	a3 = base.I32_rem_u_s(j, int32(100))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(a4)
	p = H + 2
	goto a
v:
	base.MemoryCopy(m, d, f, b)
	goto w
x:
	base.MemoryCopy(m, W, b+f, A)
	goto y
B:
	if f == z {
		goto d
	}
	if e == 0 {
		goto d
	}
	base.MemoryCopy(m, d, f, e)
d:
	Y = b - e
	if Y != 0 {
		goto L
	}
M:
	Z = b + d
	aT = 12334
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(aT)
	p = Z + 2
	goto a
L:
	base.MemoryFill(m, d+e, int32(48), Y)
	goto M
C:
	aU = 11824
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aU)
	ab = d + 2
	ac = 0 - b
	if ac != 0 {
		goto N
	}
O:
	ad = ab - b
	if f == z {
		goto e
	}
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, ad, f, e)
e:
	p = ad + e
	goto a
N:
	base.MemoryFill(m, ab, int32(48), ac)
	goto O
D:
	j = X
	goto E
F:
	C = e - 1
	if C != 0 {
		goto P
	}
Q:
	n = C + B
	goto G
P:
	base.MemoryCopy(m, B, f+1, C)
	goto Q
H:
	ag = 43
	goto I
J:
	aZ = base.I32_div_u_s(j, int32(100))
	av = base.I64_extend_i32_u(aZ)
	k = h + 20
	if uint32(j) < 10000 {
		goto R
	}
	ah = k
	w = av
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = ah - 2
	aw = 100
	N = base.I64_div_u_s(w, aw)
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(w-N*aw)<<1)+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(a0)
	if 9999 < uint64(w) {
		ah = E
		w = N
		goto S
	}
	F = E
	x = N
T:
	if 10 <= uint64(x) {
		goto U
	}
	ak = base.I32_wrap_i64(x) | 48
	al = -1
V:
	G = F + al
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ak)
	o = k - G
	if k == G {
		goto f
	}
	if o == 0 {
		goto f
	}
	base.MemoryCopy(m, D, k-o, o)
f:
	H = o + D
	goto K
R:
	F = k
	x = av
	goto T
U:
	ai = 1
	aj = base.I32_wrap_i64(x) << (uint(ai) % 32)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(F-ai))) = uint8(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[66]))))
	ak = a2
	al = -2
	goto V
n:
	I = 0
	a6 = m.G1
	if a6 == 2 {
		goto W
	}
	u = s
	J = r
	an = I
	ao = I
X:
	bf = m.G1
	if bf == 2 {
		goto Y
	}
	ap = I
Z:
	bm = m.G1
	if bm == 0 {
		goto aa
	}
	K = an
	L = ao
ab:
	bp = m.G1
	aq = 0
	if base.B2i32(bp == aq)|base.B2i32(ap == aq) != 0 {
		goto ac
	}
	ar = u
ad:
	bs = m.G1
	if bs == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bC = m.G1
	if bC == 1 {
		goto q
	}
	at = as
	goto o
W:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	be = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bb
	J = bc
	an = be
	ao = bd
	goto X
af:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = K
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 16
	as = 0
	goto g
Y:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ap = bl
	goto Z
aa:
	bn = *(*int32)(unsafe.Add(a, _consts[68]))
	bo = *(*int32)(unsafe.Add(a, _consts[5]))
	K = bo
	L = bn
	goto ab
ac:
	m.StepsLeft = c - 1
	bq = Fn7496(m, K, u, J, L)
	a = m.M
	c = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto af
	}
	ar = bq
	goto ad
ae:
	as = ar
	goto g
p:
	m.G0 = s + 32
	m.StepsLeft = c
	return at
}
func Fn6176(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, aW, aX, aY, aZ, a0, g, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var b, K, h, aj, L, ak, N, O, P, ba, bb, bc, bd, be, bf, bg int32
	var n, bh, bi, al, bj, B, d, bk, am, an, ao, bl, ap, bm, Q, aq int32
	var C, R, S, T, U, bn, ar, bo, as, at, D, au, E, bp, bq, br int32
	var bs, f, V, e, bt, bu, F, bv, av, G, aw, W, ax, bw, H, y int32
	var I, bx, X, ay, by, Y, i, o, bz, Z, bA, bB, j, bC, J, bD int32
	var az, bE, bF, p, bG, aA, aB, aa, bH, bI, bJ, bK, aC, ab, aD, aE int32
	var aF, bL, aG, aH, aI, aJ, aK, aL, aM, bM, z, A, aN, ac, ad, bN int32
	var aO, aP, bO, aQ, ae, af, ag, bP, bQ, bR, aR, aS, aT, ah, aU, aV int32
	var bS, ai, bT, bU, bV, q, r, s, t, u, v, w, x, bW, bX, bY int32
	var bZ, b0, b1, k, b2, b3, b4 int32
	l = 0
	aW = m.G1
	if aW == 2 {
		goto c
	}
	b = l0
	K = l1
	h = l2
	aj = l
	L = l
	ak = l
	N = l
	O = l
	P = l
d:
	ba = m.G1
	if ba == 2 {
		goto e
	}
	n = l
f:
	bh = m.G1
	if bh == 0 {
		goto g
	}
	B = aj
	d = ak
h:
	bk = m.G1
	if bk == 0 {
		goto i
	}
	C = B
	R = L
	S = N
	T = O
	U = P
j:
	bn = m.G1
	ar = 0
	if base.B2i32(bn == ar)|base.B2i32(n == ar) != 0 {
		goto k
	}
l:
	as = C
	at = R
	D = S
	au = T
	E = U
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	f = as
	V = at
	e = au
o:
	bt = m.G1
	if bt == 0 {
		goto p
	}
	F = V
q:
	bv = m.G1
	if bv == 0 {
		goto r
	}
	H = F
	y = D
	I = E
s:
	bx = m.G1
	if bx == 0 {
		goto t
	}
	Y = f
	i = H
	o = I
u:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	j = Y
w:
	bC = m.G1
	if bC != 0 {
		goto x
	}
	J = i + 1
y:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
	p = J
A:
	bG = m.G1
	if bG == 0 {
		goto B
	}
	aa = i
C:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(n == 3) != 0 {
		goto D
	}
E:
	bJ = m.G1
	if bJ == 0 {
		goto F
	}
	aC = j
G:
	ab = aC
	aD = aa
	aE = p
	aF = o
H:
	bL = m.G1
	if bL == 0 {
		goto I
	}
	aH = b
J:
	aI = aH
	aJ = ab
	aK = aD
	aL = aE
	aM = aF
K:
	bM = m.G1
	if bM == 0 {
		goto L
	}
	z = aI
	A = aJ
	aN = aK
	ac = aL
	ad = aM
M:
	bN = m.G1
	if bN == 0 {
		goto N
	}
	ae = z
	af = h
	ag = aN
O:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(n == 4) != 0 {
		goto P
	}
Q:
	bR = m.G1
	if bR == 0 {
		goto R
	}
	aR = ae
	aS = af
	aT = A
	ah = ag
	aU = ac
	aV = ad
S:
	bS = m.G1
	if bS == 0 {
		goto T
	}
	ai = aR
U:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(n == 5) != 0 {
		goto V
	}
W:
	bV = m.G1
	if bV == 0 {
		goto X
	}
	m.StepsLeft = c
	return
c:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 36
	a0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = a1
	K = a9
	h = a2
	aj = a3
	L = a4
	ak = a5
	N = a6
	O = a7
	P = a8
	goto d
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = x
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = w
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 36
	m.StepsLeft = c
	return
e:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	n = bg
	goto f
g:
	bi = m.G0
	al = bi + -64
	m.G0 = al
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b+241))))
	B = base.B2i32(bj&1 == 0)
	d = al
	goto h
i:
	if B != 0 {
		as = B
		at = L
		D = N
		au = O
		E = P
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+36)))
	an = 48
	ao = *(*int32)(unsafe.Add(a, uint32(b+an)))
	bl = *(*int32)(unsafe.Add(a, uint32(b+144)))
	ap = d + an
	bm = *(*int32)(unsafe.Add(a, uint32(b+44)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+40)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bm - Q
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bl
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
	aq = Q - ao
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ao - am
	C = d + 32
	R = aq
	S = Q
	T = am
	U = ap
	goto j
k:
	m.StepsLeft = c - 1
	Fn6173(m, b, 17009806, C)
	a = m.M
	c = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		q = b
		r = h
		s = C
		t = R
		u = S
		v = T
		w = U
		x = 0
		goto a
	}
	goto l
n:
	bq = *(*int32)(unsafe.Add(a, uint32(b+48)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b+256))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+40)))
	f = bs
	V = base.B2i32(br&32 == 0)
	e = bq
	goto o
p:
	if V == 0 {
		goto Y
	}
Z:
	F = base.B2i32(uint32(f) <= uint32(e))
	goto q
Y:
	bu = base.B2i32(uint32(f) < uint32(e))
	if uint32(f) < uint32(e) {
		z = b
		A = f
		aN = bu
		ac = D
		ad = E
		goto M
	}
	goto Z
r:
	if F != 0 {
		aI = b
		aJ = f
		aK = F
		aL = D
		aM = E
		goto K
	}
	av = 4
	G = *(*int32)(unsafe.Add(a, uint32(b+av)))
	aw = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aw
	W = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(G+12))) = f - W
	*(*int32)(unsafe.Add(a, uint32(G+8))) = aw
	ax = e - W
	*(*int32)(unsafe.Add(a, uint32(G+av))) = ax
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b+256))))
	H = base.B2i32(bw&32 == 0)
	y = ax
	I = W
	goto s
t:
	if H != 0 {
		ab = f
		aD = H
		aE = y
		aF = I
		goto H
	}
	X = f - e
	if X < 0 {
		aR = b
		aS = h
		aT = f
		ah = X
		aU = y
		aV = I
		goto S
	}
	ay = b + 156
	by = *(*int32)(unsafe.Add(a, uint32(ay)))
	Y = ay
	i = X
	o = by
	goto u
v:
	Z = 1
	m.StepsLeft = c - 1
	bA = Fn4444(m, Z, 16)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == Z {
		q = b
		r = h
		s = Y
		t = i
		u = y
		v = e
		w = o
		x = Z
		goto a
	}
	j = bA
	goto w
x:
	J = y
	goto y
z:
	az = 1
	m.StepsLeft = c - 1
	bE = Fn4444(m, J, az)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == az {
		q = b
		r = h
		s = j
		t = i
		u = J
		v = e
		w = o
		x = 2
		goto a
	}
	p = bE
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	if e == 0 {
		goto b
	}
	if i == 0 {
		goto b
	}
	base.MemoryCopy(m, p, e, i)
b:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	aB = i + p
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(aA)
	aa = aB
	goto C
D:
	m.StepsLeft = c - 1
	Fn6338(m, b, j, K, h)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		q = b
		r = h
		s = j
		t = aa
		u = p
		v = e
		w = o
		x = 3
		goto a
	}
	goto E
F:
	bK = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aC = bK
	goto G
I:
	aG = b + 48
	*(*int32)(unsafe.Add(a, uint32(aG))) = ab
	aH = aG
	goto J
L:
	m.G0 = d - -64
	m.StepsLeft = c
	return
N:
	aO = *(*int32)(unsafe.Add(a, uint32(z+36)))
	aP = *(*int32)(unsafe.Add(a, uint32(z+44)))
	bO = *(*int32)(unsafe.Add(a, uint32(z+144)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A - e
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aP - A
	aQ = e - aO
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aQ
	ae = aQ
	af = aP
	ag = aO
	goto O
P:
	m.StepsLeft = c - 1
	Fn3982(m, 16890753, d)
	a = m.M
	c = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		q = ae
		r = af
		s = A
		t = ag
		u = ac
		v = e
		w = ad
		x = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ah
	ai = d + 16
	goto U
V:
	m.StepsLeft = c - 1
	Fn3982(m, 16894010, ai)
	a = m.M
	c = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		q = ai
		r = aS
		s = aT
		t = ah
		u = aU
		v = e
		w = aV
		x = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6292(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aW, aX, aY, aZ, a0, d, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, w, c, ah, ai, aj, ak, al, am, an, ao, ap, aq, bd int32
	var be, bf, bg, bh, bi, bj, L, bk, bl, ar, as, N, n, x, bm, bn int32
	var at, au, av, aw, ax, ay, az, y, j, aA, q, o, k, z, bo, bp int32
	var bq, A, e, br, O, B, bs, aB, P, aC, l, Q, aD, aE, bt, aF int32
	var R, C, bu, D, h, E, aG, bv, aH, bw, F, r, bx, S, G, by int32
	var aI, bz, bA, T, bB, bC, aJ, H, bD, bE, s, t, U, bF, bG, aK int32
	var bH, bI, V, W, X, Y, Z, bJ, I, u, p, aa, ab, v, ac, ad int32
	var aL, ae, aM, af, aN, aO, J, bK, K, aP, bL, aQ, ag, aR, i, bM int32
	var aS, aT, aU, aV, bN, bO, bP, bQ, bR, bS, f, bT, bU, bV int32
	g = 0
	aW = m.G1
	if aW == 2 {
		goto k
	}
	w = l0
	c = l1
	ah = g
	ai = g
	aj = g
	ak = g
	al = g
	am = g
	an = g
	ao = g
	ap = g
	aq = g
l:
	bd = m.G1
	if bd == 2 {
		goto m
	}
	L = g
n:
	bk = m.G1
	if bk == 0 {
		goto o
	}
	N = aj
	n = ao
	x = ap
p:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	av = N
	aw = al
	ax = am
	ay = an
r:
	az = ah
	y = ai
	j = av
	aA = ak
	q = aw
	o = ax
	k = ay
	z = aq
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = m.G1
	if bo == 0 {
		goto t
	}
	A = az
	e = aA
u:
	br = m.G1
	if br == 0 {
		goto v
	}
	S = A
	G = y
w:
	by = m.G1
	aI = 0
	if base.B2i32(by == aI)|base.B2i32(L == aI) != 0 {
		goto x
	}
	T = e
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	s = S
	t = G
	U = T
d:
	bF = m.G1
	if bF == 0 {
		goto A
	}
B:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(L == 1) != 0 {
		goto C
	}
D:
	bI = m.G1
	if bI == 0 {
		goto E
	}
	V = s
	W = t
	X = j
	Y = o
	Z = z
e:
	bJ = m.G1
	if bJ == 0 {
		goto F
	}
	i = c
a:
	bM = m.G1
	if bM == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 48
	a0 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = a1
	c = bc
	ah = a2
	ai = a3
	aj = a4
	ak = a5
	al = a6
	am = a9
	an = a7
	ao = a8
	ap = ba
	aq = bb
	goto l
f:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = aV
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = z
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 48
	m.StepsLeft = b
	return 0
m:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	L = bj
	goto n
o:
	bl = m.G0
	ar = bl - 16
	m.G0 = ar
	as = *(*int32)(unsafe.Add(a, uint32(w+116)))
	N = base.B2i32(as <= 0)
	n = ar
	x = as
	goto p
q:
	if N != 0 {
		i = c
		goto a
	}
	if c == 0 {
		goto H
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if bn&32512 == 11008 {
		goto I
	}
	au = c
J:
	av = c
	aw = au
	ax = 0
	ay = c
	goto r
H:
	i = 0
	goto a
I:
	at = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if at == 0 {
		i = c
		goto a
	}
	au = at
	goto J
t:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bq = *(*int32)(unsafe.Add(a, uint32(q+24)))
	A = base.B2i32(bp&128 == 0)
	e = bq
	goto u
v:
	if A != 0 {
		F = A
		r = y
		goto b
	}
	O = e + 8
	B = *(*int32)(unsafe.Add(a, uint32(O)))
	bs = base.B2i32(B <= 0)
	if B <= 0 {
		F = bs
		r = y
		goto b
	}
	aB = e + 12
	P = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = 0
	l = aC
	Q = aC
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l+P))))
	if aD != 9 {
		goto L
	}
	aE = 8
	bt = base.I32_div_s(Q, aE)
	aF = bt<<3 + aE
	if x < aF {
		goto g
	}
	R = aF
M:
	C = l + 1
	if B <= C {
		D = C
		goto h
	}
	if R < x {
		l = C
		Q = R
		goto K
	}
	D = C
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	h = B - D
	if h != 0 {
		goto N
	}
O:
	E = *(*int32)(unsafe.Add(a, uint32(O)))
	if h < 0 {
		s = E
		t = h
		U = e
		goto d
	}
	if E < h {
		s = E
		t = h
		U = e
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if aG == 0 {
		goto c
	}
	if E <= h {
		goto c
	}
	if aG == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
c:
	*(*int32)(unsafe.Add(a, uint32(O))) = h
	bv = *(*int32)(unsafe.Add(a, uint32(aB)))
	aH = h + bv
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(bw)
	F = aH
	r = h
b:
	if o == 0 {
		goto P
	}
	S = F
	G = r
	goto w
g:
	bu = base.B2i32(l == 0)
	if l == 0 {
		F = l
		r = bu
		goto b
	}
	D = l
	goto h
L:
	if aD != 32 {
		goto g
	}
	R = Q + 1
	goto M
N:
	base.MemoryCopy(m, P, D+P, h)
	goto O
P:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	V = 0
	W = r
	X = j
	Y = e
	Z = bx
	goto e
x:
	m.StepsLeft = b - 1
	bz = Fn6319(m, w, o, e)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		aS = S
		aT = G
		aU = e
		aV = 0
		goto f
	}
	T = bz
	goto y
z:
	if T == 0 {
		goto Q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j+28)))
	aJ = 32
	H = *(*int32)(unsafe.Add(a, uint32(j+aJ)))
	*(*int32)(unsafe.Add(a, uint32(k+aJ))) = H
	if H == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H+28))) = bC
	V = 1
	W = G
	X = H
	Y = o
	Z = z
	goto e
Q:
	i = 0
	goto a
R:
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if bD&32512 != 16384 {
		i = c
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bE&-32513 | 16128
	i = c
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	goto B
C:
	m.StepsLeft = b - 1
	Fn3982(m, 16893667, n)
	a = m.M
	b = m.StepsLeft
	aK = 1
	bH = m.G1
	if bH == aK {
		aS = s
		aT = t
		aU = U
		aV = aK
		goto f
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	u = V
	aa = X
	v = q
	ad = Y
	ae = k
	af = Z
	I = u
	p = aa
	ab = v
	ac = ad
	aL = ae
	aM = af
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto S
	}
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	bK = base.B2i32(J&32512 != 11008)
	if J&32512 != 11008 {
		aQ = bK
		ag = ab
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(p+24)))
	if K == 0 {
		aR = ac
		goto T
	}
	aP = *(*int32)(unsafe.Add(a, uint32(K)))
	bL = base.B2i32(uint32(int32(uint32(aP)>>8)&127-63) <= 1)
	if uint32(int32(uint32(aP)>>8)&127-63) <= 1 {
		aQ = bL
		ag = K
		goto j
	}
	aR = 0
T:
	u = 0
	v = K
	ad = aR
	af = J
	I = u
	ab = v
	ac = ad
	aM = af
	goto i
U:
	u = 1
	aa = aO
	v = 0
	ae = p
	I = u
	p = aa
	ab = v
	aL = ae
	goto i
S:
	aN = int32(uint32(aM)>>8) & 127
	if base.B2i32(aN != 64)&base.B2i32(aN != 43) != 0 {
		i = c
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p+32)))
	if aO != 0 {
		goto U
	}
	i = c
	goto a
j:
	if ag != 0 {
		az = I
		y = W
		j = p
		aA = aQ
		q = ag
		o = ac
		k = aL
		z = J
		goto s
	}
	i = c
	goto a
G:
	m.G0 = n + 16
	m.StepsLeft = b
	return i
}
func Fn6529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, dK, dL, dM, dN, dO, s, dP, dQ, dR, dS, dT, dU, dV, dW, o int32
	var d, c, e, bT, bU, bc, C, dX, dY, dZ, d0, d1, d2, d3, f, d4 int32
	var bV, D, aj, d5, bW, d6, bX, d7, d8, d9, ea, eb, ec, ed, ak, ee int32
	var ef, eg, eh, ei, ej, ek, el, bY, bZ, em, en, eo, ep, eq, bd, er int32
	var es, et, al, am, b0, eu, ev, ew, ex, ey, ez, eA, be, eB, an, b1 int32
	var bf, eC, b2, eD, eE, bg, eF, eG, b3, eH, eI, b4, b5, eJ, eK, eL int32
	var eM, eN, eO, bh, eP, eQ, eR, bi, eS, b6, eT, eU, eV, eW, eX, eY int32
	var b7, eZ, e0, e1, e2, e3, b8, e4, t, e5, b9, e6, ca, K, L, cb int32
	var bj, ao, cc, cd, bk, ap, ce, cf, cg, x, u, y, aq, e7, ar, as int32
	var bl, bm, ch, bn, ci, cj, bo, N, O, P, Q, R, S, at, au, ck int32
	var cl, bp, cm, cn, co, av, aw, e8, cp, e9, bq, fa, ax, fb, fc, fd int32
	var fe, ff, ay, fg, fh, fi, fj, p, cq, br, cr, fk, fl, fm, fn, fo int32
	var fp, fq, bs, fr, fs, cs, az, T, ft, aA, ct, bt, U, fu, cu, cv int32
	var fv, fw, aB, fx, fy, cw, fz, E, cx, cy, cz, bu, bv, fA, cA, cB int32
	var fB, fC, cC, fD, fE, cD, cE, cF, fF, fG, fH, fI, fJ, fK, aC, fL int32
	var fM, fN, cG, fO, fP, cH, fQ, V, aD, fR, cI, fS, F, fT, fU, fV int32
	var fW, fX, W, fY, fZ, f0, f1, f2, cJ, cK, cL, bw, aE, f3, f4, f5 int32
	var f6, f7, f8, f9, aF, ga, gb, cM, gc, gd, X, aG, aH, ge, cN, gf int32
	var cO, gg, gh, bx, gi, aI, gj, cP, aJ, gk, gl, cQ, gm, Y, gn, cR int32
	var cS, by, bz, gp, gq, gr, cT, gs, cU, gt, bA, bB, bC, bD, gu, gv int32
	var gw, gx, gy, gz, Z, gA, gB, gC, cV, gD, aK, gE, cW, cX, z, bE int32
	var gF, G, gG, cY, gH, gI, q, gJ, A, H, gK, aL, aM, bF, bG, cZ int32
	var bH, c0, c1, bI, aa, ab, ac, c2, c3, c4, aN, aO, c5, c6, bJ, c7 int32
	var c8, c9, aP, aQ, gL, da, gM, aR, aS, aT, r, v, gN, db, gO, gP int32
	var gQ, gR, gS, dc, gT, gU, aU, dd, gV, gW, gX, gY, gZ, g0, g1, de int32
	var g2, g3, aV, aW, g4, df, g5, g6, dg, g7, g8, g9, ha, hb, hc, hd int32
	var dh, he, hf, hg, di, hh, B, hi, hj, dj, hk, hl, hm, hn, ho, hp int32
	var aX, hq, dk, hr, ad, aY, hs, dl, ht, I, hu, hv, hw, hx, hy, ae int32
	var hz, hA, hB, hC, hD, dm, dn, do, bK, aZ, hE, hF, hG, hH, hI, hJ int32
	var hK, a0, hL, hM, dp, hN, hO, af, a1, a2, hP, dq, hQ, dr, hR, hS int32
	var bL, hT, a3, hU, ds, a4, hV, hW, dt, hX, ag, hY, du, dv, bM, bN int32
	var hZ, h0, h1, dw, h2, dx, h3, bO, bP, bQ, bR, h4, h5, h6, h7, h8 int32
	var h9, ah, ia, ib, ic, dy, id, a5, ie, dz, dA, bS, a6, ig, a7, ih int32
	var dB, dC, ii, ij, ik, il, im, dD, in, io, a8, dE, ip, iq, ir, is int32
	var it, iu, iv, dF, iw, ix, a9, ba, iy, dG, iz, iA, dH, iB, iC, iD int32
	var iE, iF, iG, iH, dI, iI, iJ, iK, dJ, iL, bb, iM, iN, iO, iP, ai int32
	var iQ, g, h, i, j, k, l, n, iR, iS, iT, iU, iV, iW, w, iX int32
	var iY, iZ int32
	_, _, _, _, _, _ = eG, e9, fz, gM, hl, iO
	J = 0
	dK = m.G1
	if dK == 2 {
		goto v
	}
	o = l0
	d = l1
	c = l2
	e = l3
	bT = J
	bU = J
	bc = J
	C = J
w:
	dX = m.G1
	if dX == 2 {
		goto x
	}
	f = J
y:
	d4 = m.G1
	if d4 == 0 {
		goto z
	}
	D = bT
	aj = bU
A:
	d5 = m.G1
	if aj != 0 {
		goto B
	}
	bW = 1
C:
	if bW == 0 {
		ai = D
		goto b
	}
	d6 = m.G1
	bX = 0
	if base.B2i32(d6 == bX)|base.B2i32(f == bX) != 0 {
		goto D
	}
	t = aj
E:
	e5 = m.G1
	if e5 == 0 {
		goto F
	}
	bq = bc
G:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(f == 1) != 0 {
		goto H
	}
I:
	fP = m.G1
	if fP == 0 {
		goto J
	}
	V = D
	aD = bq
K:
	fR = m.G1
	if V != 0 {
		goto L
	}
	cI = 1
M:
	if cI != 0 {
		goto N
	}
	z = V
	bE = C
O:
	gF = m.G1
	if gF != 0 {
		goto P
	}
	G = 0
Q:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(f == 3) != 0 {
		goto R
	}
	q = bE
S:
	gJ = m.G1
	if gJ == 0 {
		goto T
	}
	aT = o
	r = t
	v = G
U:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(f == 4) != 0 {
		goto V
	}
	B = aT
W:
	hi = m.G1
	if hi == 0 {
		goto X
	}
Y:
	hj = m.G1
	if v != 0 {
		goto Z
	}
	dj = 1
aa:
	if dj != 0 {
		goto ab
	}
ac:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(f == 6) != 0 {
		goto ad
	}
	aX = B
ae:
	hq = m.G1
	if hq == 0 {
		goto af
	}
	ad = d
	aY = z
ag:
	hs = m.G1
	if ad != 0 {
		goto ah
	}
	dl = 1
ai:
	if dl != 0 {
		goto aj
	}
	bS = aX
	a6 = ad
ak:
	ig = m.G1
	if ig != 0 {
		goto al
	}
	a7 = 0
am:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(f == 8) != 0 {
		goto an
	}
	bb = bS
ao:
	iM = m.G1
	if iM == 0 {
		goto ap
	}
aq:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(f == 9) != 0 {
		goto ar
	}
as:
	ai = a7
b:
	iQ = m.G1
	if iQ == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 32
	dO = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(s)))
	dQ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(s)+20))
	dU = *(*int32)(unsafe.Add(a, uint32(s)+24))
	dV = *(*int32)(unsafe.Add(a, uint32(s)+28))
	dW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o = dP
	d = dW
	c = dQ
	e = dR
	bT = dS
	bU = dT
	bc = dU
	C = dV
	goto w
a:
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = n
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 4
	iW = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = l
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 32
	m.StepsLeft = b
	return 0
x:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	f = d3
	goto y
z:
	bV = 0
	D = bV
	aj = base.B2i32(d == bV)
	goto A
B:
	bW = d5
	goto C
D:
	d7 = m.G1
	if d7 == 2 {
		goto au
	}
	ak = o
av:
	ee = m.G1
	ef = m.G1
	if ef == 2 {
		goto aw
	}
	bY = 0
ax:
	if base.B2i32(ee == 0)|base.B2i32(bY == 0) != 0 {
		goto ay
	}
	b6 = ak
az:
	eT = m.G1
	if eT == 0 {
		b8 = b6
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	e4 = m.G1
	if e4 == 1 {
		g = o
		h = d
		i = D
		j = aj
		k = bc
		l = C
		n = 0
		goto a
	}
	t = b8
	goto E
au:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ak = ed
	goto av
aA:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	b7 = 4
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + b7
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = ak
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + b7
	b8 = 0
	goto m
aw:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bY = el
	goto ax
ay:
	bZ = 0
	em = m.G1
	if em == 2 {
		goto aB
	}
	al = ak
	am = 3
	b0 = bZ
aC:
	eu = m.G1
	if eu == 2 {
		goto aD
	}
	be = bZ
aE:
	eB = m.G1
	if eB == 0 {
		goto aF
	}
	bf = b0
aG:
	eC = m.G1
	b2 = 0
	if base.B2i32(eC == b2)|base.B2i32(be == b2) != 0 {
		goto aH
	}
	bg = al
aI:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(be == 1) != 0 {
		goto aJ
	}
aK:
	eI = m.G1
	if eI == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eS = m.G1
	if eS == 1 {
		goto aA
	}
	b6 = bi
	goto az
aB:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 12
	eq = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(bd)))
	es = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	et = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	al = er
	am = et
	b0 = es
	goto aC
n:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = b5
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = b4
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = bf
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 12
	bi = 0
	goto d
aD:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	be = eA
	goto aE
aF:
	m.StepsLeft = b - 1
	an = Fn9626(m)
	a = m.M
	b = m.StepsLeft
	b1 = 0
	if base.B2i32(b1 <= an)&base.B2i32(an < am) != b1 {
		bf = an
		goto aG
	}
	bi = an
	goto d
aH:
	m.StepsLeft = b - 1
	eD = Fn4975(m, al, am)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		b4 = al
		b5 = 0
		goto n
	}
	bg = eD
	goto aI
aJ:
	m.StepsLeft = b - 1
	eG = Fn9677(m, bf)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	eH = m.G1
	if eH == b3 {
		b4 = bg
		b5 = b3
		goto n
	}
	goto aK
aL:
	bi = bg
	goto d
F:
	b9 = base.B2i32(t != -1)
	if b9 != 0 {
		bq = b9
		goto G
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[11]))
	if e6 == 8 {
		ai = D
		goto b
	}
	ca = -1
	if c == 0 {
		ai = ca
		goto b
	}
	if e == 0 {
		ai = ca
		goto b
	}
	K = 16832601
	if e == 0 {
		goto aM
	}
	L = e - 1
	if (c^K)&3 != 0 {
		goto aN
	}
	if L == 0 {
		goto aO
	}
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cb)
	if cb == 0 {
		goto aP
	}
	bj = c + 1
	ao = e - 2
	cc = 16832602
	if ao == 0 {
		x = bj
		u = cc
		y = ao
		aq = base.B2i32(ao != 0)
		goto e
	}
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(cd)
	if cd == 0 {
		Q = bj
		R = cc
		S = ao
		goto c
	}
	bk = c + 2
	ap = e - 3
	ce = 16832603
	if ap == 0 {
		x = bk
		u = ce
		y = ap
		aq = base.B2i32(ap != 0)
		goto e
	}
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(cf)
	if cf == 0 {
		Q = bk
		R = ce
		S = ap
		goto c
	}
	cg = e - 4
	x = c + 3
	u = 16832604
	y = cg
	aq = base.B2i32(cg != 0)
e:
	if aq == 0 {
		av = x
		aw = u
		goto f
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if e7 == 0 {
		N = x
		O = u
		P = y
		goto g
	}
	if uint32(y) < 4 {
		N = x
		O = u
		P = y
		goto g
	}
	ar = x
	as = u
	bl = y
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(as)))
	ch = -2139062144
	if (16843008-bm|bm)&ch != ch {
		Q = ar
		R = as
		S = bl
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bm
	bn = 4
	ci = ar + bn
	cj = as + bn
	bo = bl - bn
	if 3 < uint32(bo) {
		ar = ci
		as = cj
		bl = bo
		goto aQ
	}
	N = ci
	O = cj
	P = bo
g:
	if P == 0 {
		av = N
		aw = O
		goto f
	}
	Q = N
	R = O
	S = P
c:
	at = Q
	au = R
	ck = S
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(cl)
	if cl == 0 {
		av = at
		aw = au
		goto f
	}
	bp = 1
	cm = at + bp
	cn = au + bp
	co = ck - bp
	if co != 0 {
		at = cm
		au = cn
		ck = co
		goto aR
	}
	av = cm
	aw = cn
f:
	e8 = 0
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(e8)
	cp = aw
aS:
	m.StepsLeft = b - 1
	e9 = Fn9825(m, cp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return -1
aM:
	cp = K
	goto aS
aN:
	N = c
	O = K
	P = L
	goto g
aO:
	x = c
	u = K
	y = L
	aq = base.B2i32(L != 0)
	goto e
aP:
	Q = c
	R = K
	S = L
	goto c
H:
	ax = 0
	fb = m.G1
	if fb == 2 {
		goto aT
	}
	p = t
	cq = ax
	br = ax
	cr = ax
aU:
	fk = m.G1
	if fk == 2 {
		goto aV
	}
	bs = ax
aW:
	fr = m.G1
	if fr == 0 {
		goto aX
	}
	az = cq
	T = cr
aY:
	ft = m.G1
	if ft == 0 {
		goto aZ
	}
	bt = az
	U = br
a0:
	fu = m.G1
	cu = 0
	if base.B2i32(fu == cu)|base.B2i32(bs == cu) != 0 {
		goto a1
	}
	aB = bt
a2:
	fx = m.G1
	if fx == 0 {
		goto a3
	}
	cy = aB
	cz = U
a4:
	bu = cy
	bv = cz
o:
	fA = m.G1
	if fA == 0 {
		goto a5
	}
	cA = bu
	cB = bv
a6:
	fB = m.G1
	if fB == 0 {
		goto a7
	}
a8:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(bs == 1) != 0 {
		goto a9
	}
ba:
	fE = m.G1
	if fE == 0 {
		goto bb
	}
p:
	cG = 1
	fO = m.G1
	if fO == cG {
		g = o
		h = d
		i = D
		j = t
		k = bq
		l = C
		n = cG
		goto a
	}
	goto I
aT:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 16
	ff = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(ay)))
	fh = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	p = fg
	cq = fj
	br = fh
	cr = fi
	goto aU
q:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = cF
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = p
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = T
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 16
	goto p
aV:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	bs = fq
	goto aW
aX:
	fs = m.G0
	cs = fs - 16
	m.G0 = cs
	az = base.B2i32(p < 0)
	T = cs
	goto aY
aZ:
	if az != 0 {
		bu = az
		bv = br
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, _consts[72]))
	ct = base.B2i32(uint32(p) <= uint32(aA))
	if uint32(p) <= uint32(aA) {
		bu = ct
		bv = aA
		goto o
	}
	bt = ct
	U = aA
	goto a0
a1:
	cv = 0
	m.StepsLeft = b - 1
	fv = Fn9655(m, p, 3, cv)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		cD = bt
		cE = U
		cF = cv
		goto q
	}
	aB = fv
	goto a2
a3:
	if aB == -1 {
		goto bc
	}
bd:
	cw = U
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = 18697576
	E = *(*int32)(unsafe.Add(a, _consts[72]))
	if cw == E {
		goto bf
	}
	cx = E
bg:
	*(*int32)(unsafe.Add(a, _consts[72])) = cx
	if uint32(E) < uint32(p) {
		cw = E
		goto be
	}
	cy = E
	cz = E
	goto a4
bc:
	fy = *(*int32)(unsafe.Add(a, _consts[11]))
	if fy == 8 {
		cA = aB
		cB = U
		goto a6
	}
	goto bd
bf:
	cx = p
	goto bg
a5:
	m.G0 = T + 16
	goto p
a7:
	*(*int32)(unsafe.Add(a, uint32(T))) = p
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn3982(m, 16953263, T)
	a = m.M
	b = m.StepsLeft
	cC = 1
	fD = m.G1
	if fD == cC {
		cD = cA
		cE = cB
		cF = cC
		goto q
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cH = d + 68
	fQ = *(*int32)(unsafe.Add(a, uint32(cH)))
	V = fQ
	aD = cH
	goto K
L:
	cI = fR
	goto M
N:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(f == 2) != 0 {
		goto bh
	}
	aK = V
bi:
	gE = m.G1
	if gE == 0 {
		goto bj
	}
	cX = C
bk:
	z = aK
	bE = cX
	goto O
bh:
	F = 0
	fT = m.G1
	if fT == 2 {
		goto bl
	}
	cJ = F
	cK = F
	cL = F
	bw = F
	aE = F
bm:
	f3 = m.G1
	if f3 == 2 {
		goto bn
	}
	aF = F
bo:
	ga = m.G1
	if ga == 0 {
		goto bp
	}
	X = cJ
	aG = cK
	aH = cL
bq:
	ge = m.G1
	if aG != 0 {
		goto br
	}
	cN = 1
bs:
	if cN != 0 {
		goto bt
	}
	aI = X
bu:
	gj = m.G1
	if gj == 0 {
		goto bv
	}
	aJ = aG
bw:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(aF == 1) != 0 {
		goto bx
	}
	Y = aI
by:
	gn = m.G1
	if gn == 0 {
		goto bz
	}
	by = aJ
	bz = aE
bA:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(aF == 2) != 0 {
		goto bB
	}
	cT = bw
bC:
	gs = m.G1
	if gs == 0 {
		goto bD
	}
bE:
	cU = Y
bF:
	gt = m.G1
	if gt == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gD = m.G1
	if gD == 1 {
		g = o
		h = d
		i = V
		j = t
		k = aD
		l = C
		n = 2
		goto a
	}
	aK = cV
	goto bi
bl:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 20
	fX = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(W)))
	fZ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	cJ = fY
	cK = fZ
	cL = f0
	bw = f2
	aE = f1
	goto bm
h:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = bD
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bA
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bw
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 20
	cV = 0
	goto r
bn:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	aF = f9
	goto bo
bp:
	gb = m.G0
	cM = gb - 16
	m.G0 = cM
	gc = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	gd = Fn4548(m, 24)
	a = m.M
	b = m.StepsLeft
	X = gc
	aG = base.B2i32(gd == 0)
	aH = cM
	goto bq
br:
	cN = ge
	goto bs
bt:
	gf = m.G1
	cO = 0
	if base.B2i32(gf == cO)|base.B2i32(aF == cO) != 0 {
		goto bH
	}
	bx = X
bI:
	gi = m.G1
	if gi == 0 {
		cU = bx
		goto bF
	}
	aI = bx
	goto bu
bH:
	m.StepsLeft = b - 1
	gg = Fn4432(m, X, 8199, 24)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		bA = X
		bB = aG
		bC = aE
		bD = 0
		goto h
	}
	bx = gg
	goto bI
bv:
	cP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = cP
	aJ = cP
	goto bw
bx:
	m.StepsLeft = b - 1
	gl = Fn4431(m, aJ, aI, 7, 24)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	gm = m.G1
	if gm == cQ {
		bA = aI
		bB = aJ
		bC = aE
		bD = cQ
		goto h
	}
	Y = gl
	goto by
bz:
	cR = Y + 20
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = Y + 12
	*(*int64)(unsafe.Add(a, uint32(cS))) = 0
	by = cR
	bz = cS
	goto bA
bB:
	m.StepsLeft = b - 1
	gq = Fn4506(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		bA = Y
		bB = by
		bC = bz
		bD = 2
		goto h
	}
	cT = gq
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	*(*int32)(unsafe.Add(a, uint32(by))) = cT
	goto bE
bG:
	m.G0 = aH + 16
	cV = cU
	goto r
bj:
	cW = aK + 4
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = aK
	cX = cW
	goto bk
P:
	G = aD
	goto Q
R:
	cY = 1
	m.StepsLeft = b - 1
	gH = Fn9655(m, o, cY, 0)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == cY {
		g = o
		h = d
		i = z
		j = t
		k = G
		l = bE
		n = 3
		goto a
	}
	q = gH
	goto S
T:
	if q == -1 {
		goto bJ
	}
	aR = base.B2i32(q&1 == 0)
i:
	aS = 1
	aT = o<<(uint(aS)%32) | aS
	r = t<<(uint(aS)%32) | aS
	v = aR
	goto U
bJ:
	if c == 0 {
		aR = G
		goto i
	}
	if e == 0 {
		aR = G
		goto i
	}
	A = 16969572
	if e == 0 {
		goto bK
	}
	H = e - 1
	if (c^A)&3 != 0 {
		goto bL
	}
	if base.B2i32(H != 0) == 0 {
		aP = c
		aQ = A
		goto j
	}
	gK = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if gK == 0 {
		aa = c
		ab = A
		ac = H
		goto k
	}
	if uint32(H) < 4 {
		aa = c
		ab = A
		ac = H
		goto k
	}
	aL = c
	aM = A
	bF = H
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aM)))
	cZ = -2139062144
	if (16843008-bG|bG)&cZ != cZ {
		c2 = aL
		c3 = aM
		c4 = bF
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bG
	bH = 4
	c0 = aL + bH
	c1 = aM + bH
	bI = bF - bH
	if 3 < uint32(bI) {
		aL = c0
		aM = c1
		bF = bI
		goto bM
	}
	aa = c0
	ab = c1
	ac = bI
k:
	if ac == 0 {
		aP = aa
		aQ = ab
		goto j
	}
	c2 = aa
	c3 = ab
	c4 = ac
bN:
	aN = c2
	aO = c3
	c5 = c4
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(c6)
	if c6 == 0 {
		aP = aN
		aQ = aO
		goto j
	}
	bJ = 1
	c7 = aN + bJ
	c8 = aO + bJ
	c9 = c5 - bJ
	if c9 != 0 {
		aN = c7
		aO = c8
		c5 = c9
		goto bO
	}
	aP = c7
	aQ = c8
j:
	gL = 0
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(gL)
	da = aQ
bP:
	m.StepsLeft = b - 1
	gM = Fn9825(m, da)
	a = m.M
	b = m.StepsLeft
	aR = G
	goto i
bK:
	da = A
	goto bP
bL:
	aa = c
	ab = A
	ac = H
	goto k
V:
	db = 0
	gO = m.G1
	if gO == 2 {
		goto bQ
	}
	aU = r
	dd = db
bR:
	gV = m.G1
	if gV == 2 {
		goto bS
	}
	de = db
bT:
	g2 = m.G1
	if g2 == 0 {
		goto bU
	}
	aW = dd
bV:
	g4 = m.G1
	df = 0
	if base.B2i32(g4 == df)|base.B2i32(de == df) != 0 {
		goto bW
	}
	dg = aU
bX:
	g7 = m.G1
	if g7 == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hh = m.G1
	if hh == 1 {
		g = aT
		h = d
		i = z
		j = r
		k = v
		l = q
		n = 4
		goto a
	}
	B = di
	goto W
bQ:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 8
	gS = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(dc)))
	gU = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	aU = gT
	dd = gU
	goto bR
bZ:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = 0
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = aU
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = aW
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 8
	di = 0
	goto s
bS:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	de = g1
	goto bT
bU:
	g3 = m.G0
	aV = g3 - 16
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aV))) = aT
	aW = aV
	goto bV
bW:
	m.StepsLeft = b - 1
	g5 = Fn3034(m, 2, aW)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		goto bZ
	}
	dg = g5
	goto bX
bY:
	m.G0 = aW + 16
	di = dg
	goto s
X:
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 0
	goto Y
Z:
	dj = hj
	goto aa
ab:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(f == 5) != 0 {
		goto b0
	}
b1:
	goto ac
b0:
	m.StepsLeft = b - 1
	hl = Fn3046(m, B, 6)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		g = B
		h = d
		i = z
		j = r
		k = v
		l = q
		n = 5
		goto a
	}
	goto b1
ad:
	m.StepsLeft = b - 1
	ho = Fn3046(m, z, B)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		g = B
		h = d
		i = z
		j = r
		k = v
		l = q
		n = 6
		goto a
	}
	aX = ho
	goto ae
af:
	dk = d + 72
	hr = *(*int32)(unsafe.Add(a, uint32(dk)))
	ad = hr
	aY = dk
	goto ag
ah:
	dl = hs
	goto ai
aj:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(f == 7) != 0 {
		goto b2
	}
	a5 = ad
b3:
	ie = m.G1
	if ie == 0 {
		goto b4
	}
	dA = aX
b5:
	bS = dA
	a6 = a5
	goto ak
b2:
	I = 0
	hu = m.G1
	if hu == 2 {
		goto b6
	}
	dm = I
	dn = I
	do = I
	bK = I
	aZ = I
b7:
	hE = m.G1
	if hE == 2 {
		goto b8
	}
	a0 = I
b9:
	hL = m.G1
	if hL == 0 {
		goto ca
	}
	af = dm
	a1 = dn
	a2 = do
cb:
	hP = m.G1
	if a1 != 0 {
		goto cc
	}
	dq = 1
cd:
	if dq != 0 {
		goto ce
	}
	a3 = af
cf:
	hU = m.G1
	if hU == 0 {
		goto cg
	}
	a4 = a1
ch:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(a0 == 1) != 0 {
		goto ci
	}
	ag = a3
cj:
	hY = m.G1
	if hY == 0 {
		goto ck
	}
	bM = a4
	bN = aZ
cl:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(a0 == 2) != 0 {
		goto cm
	}
	dw = bK
cn:
	h2 = m.G1
	if h2 == 0 {
		goto co
	}
cp:
	dx = ag
cq:
	h3 = m.G1
	if h3 == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	id = m.G1
	if id == 1 {
		g = aX
		h = ad
		i = aY
		j = r
		k = v
		l = q
		n = 7
		goto a
	}
	a5 = dy
	goto b3
b6:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 20
	hy = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(ae)))
	hA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	dm = hz
	dn = hA
	do = hB
	bK = hD
	aZ = hC
	goto b7
l:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = bR
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bO
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = bK
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 20
	dy = 0
	goto t
b8:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 4
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	a0 = hK
	goto b9
ca:
	hM = m.G0
	dp = hM - 16
	m.G0 = dp
	hN = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	hO = Fn4548(m, 24)
	a = m.M
	b = m.StepsLeft
	af = hN
	a1 = base.B2i32(hO == 0)
	a2 = dp
	goto cb
cc:
	dq = hP
	goto cd
ce:
	hQ = m.G1
	dr = 0
	if base.B2i32(hQ == dr)|base.B2i32(a0 == dr) != 0 {
		goto cs
	}
	bL = af
ct:
	hT = m.G1
	if hT == 0 {
		dx = bL
		goto cq
	}
	a3 = bL
	goto cf
cs:
	m.StepsLeft = b - 1
	hR = Fn4432(m, af, 8199, 24)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		bO = af
		bP = a1
		bQ = aZ
		bR = 0
		goto l
	}
	bL = hR
	goto ct
cg:
	ds = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = ds
	a4 = ds
	goto ch
ci:
	m.StepsLeft = b - 1
	hW = Fn4431(m, a4, a3, 7, 24)
	a = m.M
	b = m.StepsLeft
	dt = 1
	hX = m.G1
	if hX == dt {
		bO = a3
		bP = a4
		bQ = aZ
		bR = dt
		goto l
	}
	ag = hW
	goto cj
ck:
	du = ag + 20
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = ag + 12
	*(*int64)(unsafe.Add(a, uint32(dv))) = 0
	bM = du
	bN = dv
	goto cl
cm:
	m.StepsLeft = b - 1
	h0 = Fn4506(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		bO = ag
		bP = bM
		bQ = bN
		bR = 2
		goto l
	}
	dw = h0
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	*(*int32)(unsafe.Add(a, uint32(bM))) = dw
	goto cp
cr:
	m.G0 = a2 + 16
	dy = dx
	goto t
b4:
	dz = a5 + 4
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	*(*int32)(unsafe.Add(a, uint32(aY))) = a5
	dA = dz
	goto b5
al:
	a7 = aY
	goto am
an:
	dB = 2
	dC = 0
	ii = m.G1
	if ii == dB {
		goto cu
	}
	a8 = dB
	dE = dC
cv:
	ip = m.G1
	if ip == 2 {
		goto cw
	}
	dF = dC
cx:
	iw = m.G1
	if iw == 0 {
		goto cy
	}
	ba = dE
cz:
	iy = m.G1
	dG = 0
	if base.B2i32(iy == dG)|base.B2i32(dF == dG) != 0 {
		goto cA
	}
	dH = a8
cB:
	iB = m.G1
	if iB == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	iL = m.G1
	if iL == 1 {
		g = bS
		h = a6
		i = a7
		j = r
		k = v
		l = q
		n = 8
		goto a
	}
	bb = dJ
	goto ao
cu:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 8
	im = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(dD)))
	io = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	a8 = in
	dE = io
	goto cv
cD:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = 0
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = a8
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = ba
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 8
	dJ = 0
	goto u
cw:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	dF = iv
	goto cx
cy:
	ix = m.G0
	a9 = ix - 16
	m.G0 = a9
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(a9))) = r
	ba = a9
	goto cz
cA:
	m.StepsLeft = b - 1
	iz = Fn3034(m, 2, ba)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		goto cD
	}
	dH = iz
	goto cB
cC:
	m.G0 = ba + 16
	dJ = dH
	goto u
ap:
	*(*int32)(unsafe.Add(a, uint32(bb+4))) = 0
	goto aq
ar:
	m.StepsLeft = b - 1
	iO = Fn3046(m, a6, bb)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		g = bb
		h = a6
		i = a7
		j = r
		k = v
		l = q
		n = 9
		goto a
	}
	goto as
at:
	m.StepsLeft = b
	return ai
}
func Fn6772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bJ, bK, bL, bM, bN, r, bO, bP, bQ, bR, bS, bT, bU, v, H int32
	var d, I, aK, aL, aM, bV, bW, bX, bY, bZ, b0, b1, h, b2, b3, aN int32
	var b4, ah, y, q, b5, J, b6, aO, b7, b8, ai, b9, aP, w, ca, aQ int32
	var aR, cb, aS, cc, z, aj, aT, K, aU, aV, L, ak, al, cd, am, ce int32
	var cf, cg, ch, ci, N, cj, ck, cl, cm, x, O, aW, aX, cn, co, cp int32
	var cq, cr, cs, ct, D, cu, cv, aY, cw, P, s, cx, aZ, cy, a0, cz int32
	var cA, a1, cB, cC, a2, Q, cD, cE, a3, cF, R, cG, cH, cI, cJ, A int32
	var cK, cL, cM, cN, S, T, cO, cP, cQ, cR, cS, cT, U, cU, cV, cW int32
	var a4, a5, cX, a6, c, e, f, cY, cZ, c0, B, c1, c2, V, c3, c4 int32
	var c5, an, c6, c7, c8, a7, c9, a8, E, F, da, a9, db, ba, dc, dd int32
	var de, bb, df, W, G, dg, dh, di, ao, dj, dk, X, dl, dm, dn, bc int32
	var bd, ap, aq, do, be, bf, ar, as, at, dp, Y, dq, dr, ds, dt, du int32
	var Z, dv, dw, dx, bg, bh, bi, dy, dz, dA, dB, dC, dD, dE, au, dF int32
	var dG, av, bj, dH, aa, ab, aw, dI, bk, dJ, dK, t, dL, ax, dM, dN int32
	var dO, bl, dP, dQ, bm, bn, bo, dR, dS, dT, dU, dV, dW, ac, dX, dY int32
	var dZ, bp, d0, bq, ay, br, bs, d1, bt, az, aA, aB, ad, d2, d3, d4 int32
	var ae, d5, d6, d7, bu, bv, bw, bx, by, d8, d9, aC, ea, bz, eb, ec int32
	var ed, ee, ef, bA, eg, eh, aD, bB, ei, ej, ek, el, em, en, eo, bC int32
	var ep, eq, aE, er, aF, aG, es, bD, et, eu, ev, ew, ex, ey, ez, eA int32
	var bE, eB, eC, eD, eE, eF, i, j, k, l, n, o, eG, eH, eI, eJ int32
	var eK, eL, u, eM, eN, eO int32
	var eP, g, eQ, aH, af, bF, bG, ag, eR, aI, bH, aJ, bI, p float64
	C = 0
	bJ = m.G1
	if bJ == 2 {
		goto i
	}
	v = l0
	H = l1
	d = l2
	I = C
	aK = C
	aL = C
	aM = C
	g = float64(0)
j:
	bV = m.G1
	if bV == 2 {
		goto k
	}
	h = C
l:
	b2 = m.G1
	if b2 == 0 {
		goto m
	}
	ah = aK
	y = aL
	q = aM
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	J = ah
p:
	b6 = m.G1
	aO = 0
	if base.B2i32(b6 == aO)|base.B2i32(h == aO) != 0 {
		goto q
	}
	ai = I
r:
	b9 = m.G1
	if b9 == 0 {
		c = ai
		e = J
		f = y
		goto b
	}
	aP = ai
	w = J
s:
	ca = m.G1
	if ca == 0 {
		goto t
	}
	L = aP
	ak = w
	al = y
u:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	a6 = L
w:
	c = a6
	e = ak
	f = al
b:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	B = v
y:
	c1 = m.G1
	if c1 == 0 {
		goto z
	}
A:
	c2 = m.G1
	if c2 == 0 {
		goto B
	}
	V = B
C:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
	an = V
E:
	c6 = m.G1
	if c6 == 0 {
		goto F
	}
	a7 = an
G:
	c9 = m.G1
	if c9 == 0 {
		goto H
	}
	E = a7
	F = d
I:
	da = m.G1
	if E != 0 {
		goto J
	}
	a9 = 1
K:
	if a9 != 0 {
		goto L
	}
	af = g
M:
	de = m.G1
	if de == 0 {
		goto N
	}
	W = E
	G = F
O:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(h == 5) != 0 {
		goto P
	}
	ao = e
Q:
	dj = m.G1
	if dj == 0 {
		goto R
	}
	X = W
S:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(h == 6) != 0 {
		goto T
	}
	bc = G
U:
	bd = X
	ap = ao
	bF = af
	aq = bc
V:
	do = m.G1
	if do == 0 {
		goto W
	}
	bf = bd
	bG = bF
X:
	ar = bf
	as = aq
	at = ap
	ag = bG
Y:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(h == 7) != 0 {
		goto Z
	}
	bq = ar
aa:
	ay = bq
	br = as
	bs = at
	bH = ag
ab:
	d1 = m.G1
	if d1 == 0 {
		goto ac
	}
	bt = ay
	az = br
	aA = c
	aB = bs
	ad = f
	aJ = bH
ad:
	d2 = m.G1
	if d2 == 0 {
		goto ae
	}
	ae = bt
af:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(h == 8) != 0 {
		goto ag
	}
ah:
	d7 = m.G1
	if d7 == 0 {
		goto ai
	}
	bu = ae
	bv = az
	bw = aA
	bx = aB
	by = ad
	bI = aJ
aj:
	d8 = m.G1
	if d8 == 0 {
		goto ak
	}
	aC = bu
al:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(h == 9) != 0 {
		goto am
	}
an:
	eF = m.G1
	if eF == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 36
	bN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(r)))
	bP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(r)+24))
	eP = *(*float64)(unsafe.Add(a, uint32(r)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	v = bO
	H = bU
	d = bP
	I = bQ
	aK = bR
	aL = bS
	aM = bT
	g = eP
	goto j
a:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = o
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = q
	*(*float64)(unsafe.Add(a, uint32(u)+28)) = p
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 36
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
	aN = b3 - 16
	m.G0 = aN
	b4 = *(*int32)(unsafe.Add(a, _consts[75]))
	ah = 0
	y = base.B2i32(b4 != d)
	q = aN
	goto n
o:
	if y != 0 {
		aP = I
		w = ah
		goto s
	}
	J = 18069540
	goto p
q:
	m.StepsLeft = b - 1
	b7 = Fn6742(m)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		i = v
		j = d
		k = I
		l = J
		n = y
		p = g
		o = 0
		goto a
	}
	ai = b7
	goto r
t:
	if d == 0 {
		goto ap
	}
	aQ = 0
	aR = base.B2i32(d&3 == aQ)
	if aR == aQ {
		goto aq
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = base.B2i32(cb&31 == 12)
	if aS == 0 {
		goto ar
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d+16)))
	z = cc & -2
	aj = z
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == 18069476 {
		goto at
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aj+52)))
	if aT != 0 {
		aj = aT
		goto as
	}
	c = 0
	e = w
	f = z
	goto b
ap:
	c = 0
	e = w
	f = y
	goto b
aq:
	c = 0
	e = w
	f = aR
	goto b
ar:
	c = 0
	e = w
	f = aS
	goto b
at:
	K = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if K == 0 {
		bt = v
		az = d
		aA = K
		aB = w
		ad = z
		aJ = g
		goto ad
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z+56)))
	aV = base.B2i32(z != 18069576)
	if z != 18069576 {
		c = K
		e = aU
		f = aV
		goto b
	}
	L = K
	ak = aU
	al = aV
	goto u
v:
	am = 0
	ce = m.G1
	if ce == 2 {
		goto au
	}
	x = L
	O = d
	aW = am
	aX = am
av:
	cn = m.G1
	if cn == 2 {
		goto aw
	}
	D = am
ax:
	cu = m.G1
	if cu == 0 {
		goto ay
	}
	P = aW
	s = aX
az:
	cx = m.G1
	if P != 0 {
		goto aA
	}
	aZ = 1
aB:
	if aZ == 0 {
		goto c
	}
	cy = m.G1
	a0 = 0
	if base.B2i32(cy == a0)|base.B2i32(D == a0) != 0 {
		goto aC
	}
	a1 = P
aD:
	cB = m.G1
	if cB == 0 {
		goto aE
	}
	Q = a1
aF:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(D == 1) != 0 {
		goto aG
	}
	R = Q
aH:
	cG = m.G1
	if cG == 0 {
		goto aI
	}
aJ:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(D == 2) != 0 {
		goto aK
	}
	A = R
aL:
	cK = m.G1
	if cK == 0 {
		goto aM
	}
aN:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(D == 3) != 0 {
		goto aO
	}
c:
	cN = m.G1
	if cN == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a5 = 1
	cX = m.G1
	if cX == a5 {
		i = v
		j = d
		k = L
		l = ak
		n = al
		p = g
		o = a5
		goto a
	}
	a6 = a4
	goto w
au:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(N)))
	ck = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(N)+4))
	x = cj
	O = cm
	aW = ck
	aX = cl
	goto av
d:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = T
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(U))) = x
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = s
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	a4 = 0
	goto f
aw:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	D = ct
	goto ax
ay:
	cv = m.G0
	aY = cv - 32
	m.G0 = aY
	cw = *(*int32)(unsafe.Add(a, uint32(x+2500)))
	P = cw
	s = aY
	goto az
aA:
	aZ = cx
	goto aB
aC:
	m.StepsLeft = b - 1
	cz = Fn6744(m, s, 16, x)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		S = P
		T = 0
		goto d
	}
	a1 = cz
	goto aD
aE:
	cC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(cC) <= 1 {
		goto aQ
	}
	a2 = 4
aR:
	Q = a2
	goto aF
aQ:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 1
	a2 = 5
	goto aR
aG:
	m.StepsLeft = b - 1
	cE = Fn3243(m, s, Q, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cF = m.G1
	if cF == a3 {
		S = Q
		T = a3
		goto d
	}
	R = cE
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn9814(m, s, 16)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	m.StepsLeft = b - 1
	cI = Fn6745(m, 18069540, x, R)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		S = R
		T = 2
		goto d
	}
	A = cI
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(x))) = A
	if O == 0 {
		goto c
	}
	if A == 0 {
		goto c
	}
	if A&3 != 0 {
		goto c
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4436(m, O, A)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		S = A
		T = 3
		goto d
	}
	goto c
aP:
	m.G0 = s + 32
	a4 = x
	goto f
x:
	m.StepsLeft = b - 1
	cZ = Fn6775(m, v, H, d, e, c)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		i = v
		j = d
		k = c
		l = e
		n = f
		p = g
		o = 2
		goto a
	}
	B = cZ
	goto y
z:
	switch B {
	case 0:
		bu = B
		bv = d
		bw = c
		bx = e
		by = f
		bI = g
		goto aj
	default:
		ay = B
		br = d
		bs = e
		bH = g
		goto ab
	case 2:
	}
	goto A
B:
	if c != 0 {
		a7 = B
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	V = q + 8
	goto C
D:
	m.StepsLeft = b - 1
	c4 = Fn6746(m, d, V, 8)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		i = V
		j = d
		k = c
		l = e
		n = f
		p = g
		o = 3
		goto a
	}
	an = c4
	goto E
F:
	c7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bd = an
	ap = c7
	bF = g
	aq = c8
	goto V
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	E = base.B2i32(a8 == 0)
	F = a8
	goto I
J:
	a9 = da
	goto K
L:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 4) != 0 {
		goto aS
	}
	aH = g
aT:
	dd = m.G1
	if dd == 0 {
		ar = E
		as = F
		at = e
		ag = aH
		goto Y
	}
	af = aH
	goto M
aS:
	ba = 1
	m.StepsLeft = b - 1
	eQ = m.T0[F].(func(*base.Module, int32, int32) float64)(m, c, ba)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == ba {
		i = E
		j = F
		k = c
		l = e
		n = f
		p = g
		o = 4
		goto a
	}
	aH = eQ
	goto aT
N:
	bb = e + 16
	df = *(*int32)(unsafe.Add(a, uint32(bb)))
	W = df
	G = bb
	goto O
P:
	m.StepsLeft = b - 1
	dh = m.T0[W].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		i = W
		j = G
		k = c
		l = e
		n = f
		p = af
		o = 5
		goto a
	}
	ao = dh
	goto Q
R:
	dk = *(*int32)(unsafe.Add(a, uint32(G)))
	X = dk
	goto S
T:
	m.StepsLeft = b - 1
	dm = m.T0[X].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		i = X
		j = G
		k = c
		l = ao
		n = f
		p = af
		o = 6
		goto a
	}
	bc = dm
	goto U
W:
	be = int32(uint32(aq) >> 6)
	bf = be
	bG = base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i32_u(int32(uint32(ap)>>5)), float64(6.7108864e+07)), base.F64_convert_i32_u(be)), float64(1.1102230246251565e-16))
	goto X
Z:
	Y = 0
	dq = m.G1
	if dq == 2 {
		goto aU
	}
	aI = ag
	bg = Y
	bh = Y
	bi = Y
aV:
	dy = m.G1
	if dy == 2 {
		goto aW
	}
	au = Y
aX:
	dF = m.G1
	if dF == 0 {
		goto aY
	}
	aa = bg
	ab = bh
	aw = bi
aZ:
	dI = m.G1
	bk = 0
	if base.B2i32(dI == bk)|base.B2i32(au == bk) != 0 {
		goto a0
	}
	t = aa
a1:
	dL = m.G1
	if dL == 0 {
		goto a2
	}
	ax = ab
a3:
	dM = m.G1
	if dM == 0 {
		goto a4
	}
a5:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(au == 1) != 0 {
		goto a6
	}
e:
	dQ = m.G1
	if dQ == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d0 = m.G1
	if d0 == 1 {
		i = ar
		j = as
		k = c
		l = at
		n = f
		p = ag
		o = 7
		goto a
	}
	bq = bp
	goto aa
aU:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 20
	du = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(du)))
	eR = *(*float64)(unsafe.Add(a, uint32(Z)))
	dv = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aI = eR
	bg = dx
	bh = dv
	bi = dw
	goto aV
h:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bo
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*float64)(unsafe.Add(a, uint32(ac))) = aI
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = aw
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 20
	bp = 0
	goto g
aW:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	au = dE
	goto aX
aY:
	dG = m.G0
	av = dG - 16
	m.G0 = av
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bj
	dH = *(*int32)(unsafe.Add(a, _consts[29]))
	aa = bj
	ab = dH
	aw = av
	goto aZ
a0:
	m.StepsLeft = b - 1
	dJ = Fn4431(m, aa, ab, 4, 20)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bm = aa
		bn = ab
		bo = 0
		goto h
	}
	t = dJ
	goto a1
a2:
	*(*float64)(unsafe.Add(a, uint32(t+12))) = aI
	ax = base.B2i32(t == 0)
	goto a3
a4:
	if ax != 0 {
		goto e
	}
	if t&3 != 0 {
		goto e
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if dN&8 != 0 {
		goto e
	}
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn8400(m, t)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dP = m.G1
	if dP == bl {
		bm = t
		bn = ax
		bo = bl
		goto h
	}
	goto e
a7:
	m.G0 = aw + 16
	bp = t
	goto g
ac:
	m.G0 = q + 16
	m.StepsLeft = b
	return ay
ae:
	d3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d3
	d4 = *(*int32)(unsafe.Add(a, _consts[44]))
	ae = d4
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3962(m, ae, 16816340, q)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		i = ae
		j = az
		k = aA
		l = aB
		n = ad
		p = aJ
		o = 8
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	d9 = *(*int32)(unsafe.Add(a, uint32(H)))
	aC = d9
	goto al
am:
	bz = 0
	eb = m.G1
	if eb == 2 {
		goto a8
	}
	aD = aC
	bB = bz
a9:
	ei = m.G1
	if ei == 2 {
		goto ba
	}
	bC = bz
bb:
	ep = m.G1
	if ep == 0 {
		goto bc
	}
	aF = aD
	aG = bB
bd:
	es = m.G1
	bD = 0
	if base.B2i32(es == bD)|base.B2i32(bC == bD) != 0 {
		goto be
	}
bf:
	eu = m.G1
	if eu == 0 {
		goto bg
	}
bh:
	eE = m.G1
	if eE == 1 {
		i = aC
		j = bv
		k = bw
		l = bx
		n = by
		p = bI
		o = 9
		goto a
	}
	goto an
a8:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 8
	ef = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(bA)))
	eh = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	aD = eg
	bB = eh
	goto a9
bi:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aF
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = aG
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 8
	goto bh
ba:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bC = eo
	goto bb
bc:
	eq = m.G0
	aE = eq - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	er = *(*int32)(unsafe.Add(a, _consts[44]))
	aF = er
	aG = aE
	goto bd
be:
	m.StepsLeft = b - 1
	Fn3962(m, aF, 16995679, aG)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto bi
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6924(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cr, cs, ct, cu, cv, t, cw, cx, cy, cz, cA, cB, cC, c, a7 int32
	var a8, q, x, y, ar, cD, cE, cF, cG, cH, cI, cJ, f, cK, a9, ba int32
	var P, g, cL, bb, bc, cM, cN, cO, cP, cQ, bd, cR, cS, Q, be, cT int32
	var as, cU, cV, cW, cX, cY, cZ, c0, c1, bf, c2, c3, at, c4, bg, c5 int32
	var c6, au, c7, c8, c9, da, db, dc, bh, dd, de, df, bi, dg, e, dh int32
	var z, di, dj, dk, dl, dm, A, dn, do, dp, dq, dr, R, bj, bk, bl int32
	var bm, ds, dt, du, dv, dw, dx, dy, S, dz, dA, bn, bo, bp, av, dB int32
	var dC, B, C, D, T, dD, bq, U, dE, br, dF, dG, E, dH, bs, v int32
	var bt, dI, bu, V, dJ, dK, bv, dL, w, dM, aw, dN, bw, dO, dP, ax int32
	var dQ, dR, bx, dS, ay, az, aA, aB, dT, dU, dV, dW, dX, dY, F, dZ int32
	var d0, d1, by, bz, d2, G, d3, bA, d4, d5, d, d6, aC, bB, bC, d7 int32
	var d8, aD, aE, H, d9, bD, ea, aF, eb, ec, ed, ee, ef, bE, eg, eh int32
	var bF, bG, ei, ej, ek, el, em, en, eo, bH, ep, eq, W, er, aG, bI int32
	var es, et, aH, aI, X, eu, bJ, ev, ew, aJ, ex, bK, ey, ez, bL, Y int32
	var eA, eB, eC, eD, eE, eF, eG, bM, eH, eI, eJ, aK, eK, bN, p, eL int32
	var Z, eM, bO, eN, eO, aL, aa, eP, eQ, eR, eS, eT, eU, bP, eV, eW int32
	var aM, ab, eX, eY, eZ, e0, e1, e2, e3, aN, e4, bQ, e5, e6, aO, e7 int32
	var e8, bR, e9, bS, bT, fa, fb, fc, fd, fe, ff, bU, fg, fh, fi, fj int32
	var fk, ac, fl, fm, ad, fn, fo, fp, fq, fr, fs, bV, ft, fu, I, J int32
	var fv, fw, fx, fy, fz, fA, fB, aP, fC, bW, fD, bX, bY, fE, fF, aQ int32
	var fG, ae, fH, fI, aR, fJ, fK, bZ, fL, b0, fM, b1, b2, b3, fN, fO int32
	var fP, fQ, fR, fS, b4, fT, fU, fV, aS, fW, b5, b6, fX, af, b7, fY int32
	var fZ, b8, f0, ag, r, f1, f2, f3, b9, f4, aT, f5, ca, f6, f7, cb int32
	var f8, K, f9, ga, L, aU, gb, gc, cc, cd, ah, gd, ai, ge, aj, gf int32
	var ce, cf, gg, ak, N, gh, al, gi, cg, gj, gk, gl, gm, gn, aV, gp int32
	var gq, gr, aW, O, aX, gs, gt, gu, gv, gw, gx, gy, aY, gz, gA, am int32
	var gB, ch, ci, gC, gD, aZ, gE, gF, a0, gG, gH, cj, gI, gJ, ck, cl int32
	var cm, gK, gL, gM, gN, gO, gP, a1, gQ, gR, gS, gT, an, gU, cn, co int32
	var a2, gV, cp, gW, gX, cq, a3, a4, a5, gY, ao, ap, aq, gZ, g0, a6 int32
	var g1, g2, g3, h, i, j, k, l, n, o, g4, g5, g6, g7, g8, g9 int32
	var u, ha, hb, hc int32
	_, _ = e8, gH
	s = 0
	cr = m.G1
	if cr == 2 {
		goto r
	}
	c = l0
	a7 = s
	a8 = s
	q = s
	x = s
	y = s
	ar = s
s:
	cD = m.G1
	if cD == 2 {
		goto t
	}
	f = s
u:
	cK = m.G1
	if cK == 0 {
		goto v
	}
	P = a7
	g = a8
w:
	cL = m.G1
	bb = 0
	if base.B2i32(cL == bb)|base.B2i32(f == bb) != 0 {
		goto x
	}
	e = ar
y:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	G = P
A:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	d = x
C:
	d6 = m.G1
	if d6 == 0 {
		goto D
	}
	H = y
E:
	d9 = m.G1
	if H != 0 {
		goto F
	}
	bD = 1
G:
	if bD != 0 {
		goto H
	}
	p = H
I:
	eL = m.G1
	if eL != 0 {
		goto J
	}
	Z = base.B2i32(c == 0)
K:
	eM = m.G1
	if eM == 0 {
		goto L
	}
	aa = Z
M:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
O:
	fk = m.G1
	if fk == 0 {
		b6 = aa
		goto P
	}
	ac = aa
b:
	fl = m.G1
	if fl == 0 {
		goto Q
	}
	ad = ac
R:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
	b5 = ad
T:
	b6 = b5
P:
	fX = m.G1
	if fX == 0 {
		goto U
	}
	ag = b6
	r = q
V:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
X:
	f3 = m.G1
	if f3 == 0 {
		goto Y
	}
	aT = ag
Z:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(f == 7) != 0 {
		goto aa
	}
	cb = aT
ab:
	f8 = m.G1
	if f8 != 0 {
		goto ac
	}
	K = base.B2i32(c == 0)
ad:
	f9 = m.G1
	if f9 == 0 {
		goto ae
	}
	ak = K
	N = r
af:
	gh = m.G1
	if gh == 0 {
		goto ag
	}
	al = ak
ah:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(f == 8) != 0 {
		goto ai
	}
aj:
	an = al
ak:
	gU = m.G1
	if gU == 0 {
		goto al
	}
	a2 = c
am:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(f == 9) != 0 {
		goto an
	}
	cq = a2
ao:
	a3 = cq
	a4 = an
	a5 = N
h:
	gY = m.G1
	if gY == 0 {
		goto ap
	}
	ao = a3
	ap = a4
	aq = a5
c:
	gZ = m.G1
	if gZ == 0 {
		goto aq
	}
	a6 = ao
ar:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(f == 10) != 0 {
		goto as
	}
at:
	g3 = m.G1
	if g3 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 28
	cv = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = cw
	a7 = cC
	a8 = cx
	q = cy
	x = cz
	y = cA
	ar = cB
	goto s
a:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = o
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = n
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 28
	m.StepsLeft = b
	return 0
t:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	f = cJ
	goto u
v:
	a9 = m.G0
	ba = a9 - 16
	m.G0 = ba
	P = a9
	g = ba
	goto w
x:
	bc = 0
	cM = m.G1
	if cM == 2 {
		goto av
	}
	Q = c
	be = bc
aw:
	cT = m.G1
	if cT != 0 {
		goto ax
	}
	as = 0
ay:
	cU = m.G1
	cV = m.G1
	if cV == 2 {
		goto az
	}
	bf = bc
aA:
	if base.B2i32(cU == 0)|base.B2i32(bf == 0) != 0 {
		goto aB
	}
	at = Q
aC:
	c4 = m.G1
	if c4 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dg = m.G1
	if dg == 1 {
		h = c
		i = P
		j = q
		k = x
		l = y
		n = ar
		o = 0
		goto a
	}
	e = bi
	goto y
aE:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = Q
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = as
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	bi = 0
	goto i
av:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 8
	cQ = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(bd)))
	cS = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	Q = cR
	be = cS
	goto aw
ax:
	as = be
	goto ay
az:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	bf = c1
	goto aA
aB:
	m.StepsLeft = b - 1
	c2 = Fn3537(m, Q)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto aE
	}
	at = c2
	goto aC
aD:
	if at < 0 {
		au = as
		goto j
	}
	bg = at & 16777215
	c5 = *(*int32)(unsafe.Add(a, _consts[35]))
	if c5 <= bg {
		au = 0
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bg<<4)+uint32(_consts[36])))
	au = c6
j:
	bi = au
	goto i
z:
	z = 0
	di = m.G1
	if di == 2 {
		goto aF
	}
	R = 1
	bj = z
	bk = z
	bl = z
	bm = z
aG:
	ds = m.G1
	if ds == 2 {
		goto aH
	}
	S = z
aI:
	dz = m.G1
	if dz == 0 {
		goto aJ
	}
	B = bj
	C = bk
	D = bl
	T = bm
aK:
	dD = m.G1
	if dD == 0 {
		goto aL
	}
	U = R
aM:
	dE = m.G1
	br = 0
	if base.B2i32(dE == br)|base.B2i32(S == br) != 0 {
		goto aN
	}
	E = B
aO:
	dH = m.G1
	if dH == 0 {
		goto aP
	}
	v = U
	bt = E
aQ:
	dI = m.G1
	if dI == 0 {
		goto aR
	}
	V = bt
aS:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(S == 1) != 0 {
		goto aT
	}
	w = V
aU:
	dM = m.G1
	if dM == 0 {
		goto aV
	}
	aw = C
aW:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(S == 2) != 0 {
		goto aX
	}
	ax = v
aY:
	dQ = m.G1
	if dQ == 0 {
		goto aZ
	}
a0:
	bx = w
a1:
	dS = m.G1
	if dS == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bz = 1
	d2 = m.G1
	if d2 == bz {
		h = c
		i = P
		j = q
		k = x
		l = y
		n = e
		o = bz
		goto a
	}
	G = by
	goto A
aF:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 20
	dm = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(A)))
	do = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(A)+4))
	R = dn
	bj = dr
	bk = do
	bl = dp
	bm = dq
	goto aG
d:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = aB
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ay
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = T
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 20
	by = 0
	goto k
aH:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	S = dy
	goto aI
aJ:
	dA = m.G0
	bn = dA - 16
	m.G0 = bn
	bo = R + 17
	bp = 24
	if uint32(bp) < uint32(bo) {
		goto a3
	}
	av = bp
a4:
	m.StepsLeft = b - 1
	dB = Fn4548(m, av)
	a = m.M
	b = m.StepsLeft
	dC = *(*int32)(unsafe.Add(a, _consts[5]))
	B = base.B2i32(dB == 0)
	C = av
	D = bn
	T = dC
	goto aK
a3:
	av = bo
	goto a4
aL:
	if B != 0 {
		v = R
		bt = B
		goto aQ
	}
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bq
	U = bq
	goto aM
aN:
	m.StepsLeft = b - 1
	dF = Fn4431(m, U, T, 5, C)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		ay = U
		az = B
		aA = C
		aB = 0
		goto d
	}
	E = dF
	goto aO
aP:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(E+16))) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(E+12))) = bs
	bx = E
	goto a1
aR:
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bu
	V = bu
	goto aS
aT:
	m.StepsLeft = b - 1
	dK = Fn4431(m, V, T, 8197, 24)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dL = m.G1
	if dL == bv {
		ay = v
		az = V
		aA = C
		aB = bv
		goto d
	}
	w = dK
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(w+20))) = v
	*(*int64)(unsafe.Add(a, uint32(w+12))) = 0
	aw = w + 16
	goto aW
aX:
	bw = 1
	m.StepsLeft = b - 1
	dO = Fn4586(m, v, bw)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == bw {
		ay = v
		az = w
		aA = aw
		aB = 2
		goto d
	}
	ax = dO
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	dR = 0
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(dR)
	goto a0
a2:
	m.G0 = D + 16
	by = bx
	goto k
B:
	bA = 1
	m.StepsLeft = b - 1
	d4 = Fn7534(m, G, 16951262, bA)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == bA {
		h = c
		i = G
		j = q
		k = x
		l = y
		n = e
		o = 2
		goto a
	}
	d = d4
	goto C
D:
	aC = *(*int32)(unsafe.Add(a, _consts[76]))
	if aC != 0 {
		aE = aC
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, _consts[77]))
	if bB < 0 {
		aE = aC
		goto l
	}
	bC = bB & 16777215
	d7 = *(*int32)(unsafe.Add(a, _consts[35]))
	if bC < d7 {
		goto a5
	}
	aD = 0
a6:
	*(*int32)(unsafe.Add(a, _consts[76])) = aD
	aE = aD
l:
	H = aE
	goto E
a5:
	d8 = *(*int32)(unsafe.Add(a, uint32(bC<<4)+uint32(_consts[36])))
	aD = d8
	goto a6
F:
	bD = d9
	goto G
H:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(f == 3) != 0 {
		goto a7
	}
	bN = H
a8:
	p = bN
	goto I
a7:
	aF = 0
	eb = m.G1
	if eb == 2 {
		goto a9
	}
	bF = aF
	bG = aF
ba:
	ei = m.G1
	if ei == 2 {
		goto bb
	}
	bH = aF
bc:
	ep = m.G1
	if ep == 0 {
		goto bd
	}
	W = bG
be:
	er = m.G1
	if er == 0 {
		goto bf
	}
	aI = bF
	X = W
bg:
	eu = m.G1
	bJ = 0
	if base.B2i32(eu == bJ)|base.B2i32(bH == bJ) != 0 {
		goto bh
	}
	aJ = aI
bi:
	ex = m.G1
	if ex == 0 {
		goto bj
	}
	bL = X
bk:
	Y = bL
e:
	eA = m.G1
	if eA == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eK = m.G1
	if eK == 1 {
		h = c
		i = G
		j = q
		k = d
		l = H
		n = e
		o = 3
		goto a
	}
	bN = aK
	goto a8
a9:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 8
	ef = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(bE)))
	eh = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	bF = eh
	bG = eg
	goto ba
bm:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = X
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aI
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 8
	aK = 0
	goto f
bb:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bH = eo
	goto bc
bd:
	eq = *(*int32)(unsafe.Add(a, _consts[78]))
	W = eq
	goto be
bf:
	if W != 0 {
		Y = W
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, _consts[79]))
	if !(0 <= aG) {
		aI = aG
		X = 0
		goto bg
	}
	bI = aG & 16777215
	es = *(*int32)(unsafe.Add(a, _consts[35]))
	if bI < es {
		goto bn
	}
	aH = 0
bo:
	*(*int32)(unsafe.Add(a, _consts[78])) = aH
	aK = aH
	goto f
bn:
	et = *(*int32)(unsafe.Add(a, uint32(bI<<4)+uint32(_consts[36])))
	aH = et
	goto bo
bh:
	m.StepsLeft = b - 1
	ev = Fn3583(m)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto bm
	}
	aJ = ev
	goto bi
bj:
	if aJ < 0 {
		Y = X
		goto e
	}
	bK = aJ & 16777215
	ey = *(*int32)(unsafe.Add(a, _consts[35]))
	if ey <= bK {
		Y = 0
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bK<<4)+uint32(_consts[36])))
	bL = ez
	goto bk
bl:
	aK = Y
	goto f
J:
	Z = G
	goto K
L:
	if Z != 0 {
		ac = Z
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e+12)))
	eN = base.B2i32(bO != 1)
	if bO != 1 {
		ac = eN
		goto b
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(e+71))))
	aL = eO & 1
	if aL != 0 {
		ac = aL
		goto b
	}
	aa = aL
	goto M
N:
	eQ = m.G1
	if eQ == 2 {
		goto bp
	}
	aM = d
	ab = c
bq:
	eX = m.G1
	if eX == 2 {
		goto br
	}
	aN = 0
bs:
	e4 = m.G1
	bQ = 0
	if base.B2i32(e4 == bQ)|base.B2i32(aN == bQ) != 0 {
		goto bt
	}
	aO = ab
bu:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(aN == 1) != 0 {
		goto bv
	}
m:
	fj = m.G1
	if fj == 1 {
		h = c
		i = aa
		j = q
		k = d
		l = p
		n = e
		o = 4
		goto a
	}
	goto O
bp:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 8
	eU = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(bP)))
	eW = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	aM = eV
	ab = eW
	goto bq
n:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = bT
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aM
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bS
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 8
	goto m
br:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	aN = e3
	goto bs
bt:
	m.StepsLeft = b - 1
	e5 = Fn3537(m, ab)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		bS = ab
		bT = 0
		goto n
	}
	aO = e5
	goto bu
bv:
	m.StepsLeft = b - 1
	e8 = Fn3566(m, aM, aO)
	a = m.M
	b = m.StepsLeft
	bR = 1
	e9 = m.G1
	if e9 == bR {
		bS = aO
		bT = bR
		goto n
	}
	goto m
Q:
	fm = *(*int32)(unsafe.Add(a, _consts[68]))
	ad = fm
	goto R
S:
	fo = m.G1
	if fo == 2 {
		goto bw
	}
	I = d
	J = ad
bx:
	fv = m.G1
	if fv == 2 {
		goto by
	}
	aP = 0
bz:
	fC = m.G1
	if J != 0 {
		goto bA
	}
	bW = 1
bB:
	if bW != 0 {
		goto bC
	}
	ae = I
bD:
	fH = m.G1
	if fH == 0 {
		goto bE
	}
	aR = J
bF:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(aP == 1) != 0 {
		goto bG
	}
	b0 = ae
bH:
	fM = m.G1
	if fM == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fW = m.G1
	if fW == 1 {
		h = c
		i = ad
		j = q
		k = d
		l = p
		n = e
		o = 5
		goto a
	}
	b5 = aS
	goto T
bw:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 8
	fs = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(bV)))
	fu = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	I = ft
	J = fu
	goto bx
o:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = b3
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b1
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = b2
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 8
	aS = 0
	goto g
by:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	aP = fB
	goto bz
bA:
	bW = fC
	goto bB
bC:
	fD = m.G1
	bX = 0
	if base.B2i32(fD == bX)|base.B2i32(aP == bX) != 0 {
		goto bJ
	}
	aQ = I
bK:
	fG = m.G1
	if fG == 0 {
		goto bL
	}
	ae = aQ
	goto bD
bJ:
	bY = 0
	m.StepsLeft = b - 1
	fE = Fn3566(m, I, bY)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		b1 = I
		b2 = J
		b3 = bY
		goto o
	}
	aQ = fE
	goto bK
bL:
	aS = aQ
	goto g
bE:
	fI = *(*int32)(unsafe.Add(a, uint32(J+68)))
	aR = fI & 16777215
	goto bF
bG:
	m.StepsLeft = b - 1
	fK = Fn3566(m, ae, aR)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	fL = m.G1
	if fL == bZ {
		b1 = ae
		b2 = aR
		b3 = bZ
		goto o
	}
	b0 = fK
	goto bH
bI:
	aS = b0
	goto g
U:
	af = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = af
	b7 = af + 16
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if fY&32 != 0 {
		goto bM
	}
	b8 = b7
bN:
	f0 = *(*int32)(unsafe.Add(a, uint32(af+12)))
	ag = f0
	r = b8
	goto V
bM:
	fZ = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = fZ
	goto bN
W:
	m.StepsLeft = b - 1
	Fn7023(m, d, r, ag, e, p, 47)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		h = c
		i = ag
		j = r
		k = d
		l = p
		n = e
		o = 6
		goto a
	}
	goto X
Y:
	b9 = g + 12
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b9
	f4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	aT = f4
	goto Z
aa:
	ca = 1
	m.StepsLeft = b - 1
	f6 = Fn7534(m, d, 16951262, ca)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == ca {
		h = c
		i = aT
		j = r
		k = d
		l = p
		n = e
		o = 7
		goto a
	}
	cb = f6
	goto ab
ac:
	K = cb
	goto ad
ae:
	if K != 0 {
		a3 = c
		a4 = K
		a5 = r
		goto h
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ga&2 == 0 {
		ao = c
		ap = K
		aq = r
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if L == 0 {
		ao = c
		ap = L
		aq = r
		goto c
	}
	aU = L + 16
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if gb&32 != 0 {
		goto bO
	}
	cc = aU
bP:
	if cc == 0 {
		ao = c
		ap = L
		aq = aU
		goto c
	}
	cd = 4
	ah = *(*int32)(unsafe.Add(a, uint32(c+72)))
	if ah&cd != 0 {
		goto bQ
	}
	ai = g + cd
bR:
	if ah&1 != 0 {
		goto bS
	}
	aj = ai
bT:
	if ah&2 != 0 {
		goto bU
	}
	ce = aj
bV:
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(cf)
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	ak = base.B2i32(gg == cf)
	N = ah
	goto af
bO:
	gc = *(*int32)(unsafe.Add(a, uint32(aU)))
	cc = gc
	goto bP
bQ:
	gd = 109
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(gd)
	ai = g + 5
	goto bR
bS:
	ge = 105
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(ge)
	aj = ai + 1
	goto bT
bU:
	gf = 120
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(gf)
	ce = aj + 1
	goto bV
ag:
	if ak != 0 {
		an = ak
		goto ak
	}
	al = g + 4
	goto ah
ai:
	cg = 0
	gj = m.G1
	if gj == 2 {
		goto bW
	}
	aW = d
	O = al
	aX = cg
bX:
	gs = m.G1
	if gs == 2 {
		goto bY
	}
	aY = cg
bZ:
	gz = m.G1
	if gz == 0 {
		goto b0
	}
	am = aW
b1:
	gB = m.G1
	ch = 0
	if base.B2i32(gB == ch)|base.B2i32(aY == ch) != 0 {
		goto b2
	}
b3:
	gD = m.G1
	if gD == 0 {
		goto b4
	}
	aZ = am
b5:
	gE = m.G1
	if gE == 0 {
		goto b6
	}
	a0 = aX
b7:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(aY == 1) != 0 {
		goto b8
	}
b9:
	gJ = m.G1
	if gJ == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gT = m.G1
	if gT == 1 {
		h = c
		i = al
		j = N
		k = d
		l = p
		n = e
		o = 8
		goto a
	}
	goto aj
bW:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 12
	gn = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(aV)))
	gq = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	aW = gp
	O = gq
	aX = gr
	goto bX
q:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = cm
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = ck
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = cl
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 12
	goto p
bY:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	aY = gy
	goto bZ
b0:
	if O != 0 {
		aZ = aW
		goto b5
	}
	gA = *(*int32)(unsafe.Add(a, _consts[44]))
	am = gA
	goto b1
b2:
	ci = 0
	m.StepsLeft = b - 1
	Fn3962(m, am, 16845058, ci)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		ck = am
		cl = aX
		cm = ci
		goto q
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	m.StepsLeft = b - 1
	gF = Fn9825(m, O)
	a = m.M
	b = m.StepsLeft
	a0 = gF
	goto b7
b8:
	m.StepsLeft = b - 1
	gH = Fn7534(m, aZ, O, a0)
	a = m.M
	b = m.StepsLeft
	cj = 1
	gI = m.G1
	if gI == cj {
		ck = aZ
		cl = a0
		cm = cj
		goto q
	}
	goto b9
al:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	co = base.B2i32(cn&4 == 0)
	if cn&4 == 0 {
		a3 = co
		a4 = an
		a5 = N
		goto h
	}
	a2 = co
	goto am
an:
	cp = 1
	m.StepsLeft = b - 1
	gW = Fn7534(m, d, 16846647, cp)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == cp {
		h = a2
		i = an
		j = N
		k = d
		l = p
		n = e
		o = 9
		goto a
	}
	cq = gW
	goto ao
ap:
	m.G0 = g + 16
	m.StepsLeft = b
	return d
aq:
	g0 = *(*int32)(unsafe.Add(a, _consts[80]))
	a6 = g0
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3962(m, a6, 16832283, 0)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		h = a6
		i = ap
		j = aq
		k = d
		l = p
		n = e
		o = 10
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7292(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bC, bD, bE, bF, bG, y, bH, bI, bJ, bK, bL, bM, ab, d, az int32
	var q, r, p, bN, bO, bP, bQ, bR, bS, bT, f, bU, aR, bV, bW, c int32
	var bX, bY, ac, bZ, b0, aS, b1, aA, b2, b3, G, aT, b4, b5, b6, b7 int32
	var aU, H, ad, b8, aV, aB, b9, aW, aX, ae, ca, aC, cb, cc, cd, ce int32
	var cf, I, cg, ch, ci, cj, ck, aD, aE, af, aY, aZ, cl, cm, cn, co int32
	var cp, cq, cr, a0, cs, ct, aF, a1, cu, cv, cw, aG, aH, cx, a2, cy int32
	var cz, a3, cA, cB, cC, cD, cE, cF, cG, J, cH, cI, cJ, a4, cK, e int32
	var cL, a5, cM, a6, cN, a7, ag, z, cO, cP, cQ, K, cR, cS, a8, a9 int32
	var aI, s, t, cT, ah, aJ, aK, cU, cV, cW, ba, cX, bb, cY, bc, cZ int32
	var L, c0, bd, c1, N, c2, c3, c4, c5, c6, ai, c7, c8, c9, da, g int32
	var be, O, aj, db, dc, dd, de, df, dg, dh, P, di, A, dj, aL, bf int32
	var bg, bh, ak, B, C, dk, aM, bi, dl, bj, dm, dn, do, bk, dp, bl int32
	var dq, Q, dr, ds, dt, bm, du, dv, R, S, T, dw, dx, dy, bn, bo int32
	var bp, dz, dA, aN, dB, dC, dD, al, am, an, ao, ap, dE, dF, dG, dH int32
	var dI, dJ, aq, dK, dL, dM, bq, dN, br, ar, dO, dP, dQ, dR, bs, D int32
	var u, v, dS, bt, w, x, dT, bu, bv, aO, U, V, dU, as, aP, aQ int32
	var dV, dW, dX, bw, dY, bx, dZ, by, at, d0, d1, bz, bA, bB, d2, W int32
	var X, Y, Z, aa, d3, d4, d5, au, av, aw, ax, ay, d6, d7, d8, h int32
	var i, j, k, l, n, o, d9, ea, eb, ec, ed, ee, E, ef, eg, eh int32
	_ = dt
	F = 0
	bC = m.G1
	if bC == 2 {
		goto k
	}
	ab = l0
	d = l1
	az = F
	q = F
	r = F
	p = F
l:
	bN = m.G1
	if bN == 2 {
		goto m
	}
	f = F
n:
	bU = m.G1
	aR = 0
	if base.B2i32(bU == aR)|base.B2i32(f == aR) != 0 {
		goto o
	}
	c = ab
p:
	bX = m.G1
	if bX == 0 {
		goto q
	}
	ac = az
r:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	aA = ac
t:
	b2 = m.G1
	b3 = m.G1
	if b3 != 0 {
		goto u
	}
	G = base.B2i32(aA == 0)
v:
	if G != 0 {
		goto w
	}
	aT = 1
x:
	if aT != 0 {
		goto y
	}
z:
	b7 = m.G1
	if b7 == 0 {
		goto A
	}
	ae = G
B:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
	e = q
D:
	cL = m.G1
	if cL == 0 {
		goto E
	}
	ag = ae
	z = r
F:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
	K = ag
H:
	cR = m.G1
	if cR == 0 {
		goto I
	}
	aI = K
	s = z
	t = p
J:
	cT = m.G1
	if cT == 0 {
		goto K
	}
	aK = aI
L:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	cW = m.G1
	if cW == 0 {
		goto O
	}
	ba = aK
P:
	cX = m.G1
	if cX == 0 {
		goto Q
	}
	L = ba
R:
	c0 = m.G1
	if L != 0 {
		goto S
	}
	bd = 1
T:
	if bd != 0 {
		goto U
	}
	ar = L
V:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 7) != 0 {
		goto W
	}
X:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 8) != 0 {
		goto Y
	}
Z:
	bs = ar
	D = e
	u = s
	v = t
aa:
	dS = m.G1
	if dS == 0 {
		goto ab
	}
	w = d
	x = bs
ac:
	dT = m.G1
	if dT == 0 {
		goto ad
	}
	aO = w
	U = x
	V = D
ae:
	dU = m.G1
	if dU == 0 {
		goto af
	}
	aQ = aO
ag:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 9) != 0 {
		goto ah
	}
ai:
	dX = m.G1
	if dX == 0 {
		goto aj
	}
	bw = aQ
ak:
	dY = m.G1
	if dY == 0 {
		goto al
	}
	at = bw
am:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 10) != 0 {
		goto an
	}
ao:
	bz = at
	bA = U
	bB = V
ap:
	d2 = m.G1
	if d2 == 0 {
		goto aq
	}
	W = bz
	X = bA
	Y = bB
	Z = u
	aa = v
d:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 11) != 0 {
		goto ar
	}
as:
	d5 = m.G1
	if d5 == 0 {
		goto at
	}
	au = W
	av = X
	aw = Y
	ax = Z
	ay = aa
e:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 12) != 0 {
		goto au
	}
av:
	d8 = m.G1
	if d8 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 24
	bG = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(y)))
	bI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ab = bH
	d = bM
	az = bI
	q = bJ
	r = bK
	p = bL
	goto l
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = o
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = n
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 24
	m.StepsLeft = b
	return 0
m:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	f = bT
	goto n
o:
	m.StepsLeft = b - 1
	bV = Fn6036(m, ab)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		h = ab
		i = d
		j = az
		k = q
		l = r
		n = p
		o = 0
		goto a
	}
	c = bV
	goto p
q:
	bY = *(*int32)(unsafe.Add(a, _consts[81]))
	ac = bY
	goto r
s:
	m.StepsLeft = b - 1
	b0 = Fn6044(m, d, ac)
	a = m.M
	b = m.StepsLeft
	aS = 1
	b1 = m.G1
	if b1 == aS {
		h = c
		i = d
		j = ac
		k = q
		l = r
		n = p
		o = aS
		goto a
	}
	aA = b0
	goto t
u:
	G = aA
	goto v
w:
	aT = b2
	goto x
y:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(f == 2) != 0 {
		goto ax
	}
ay:
	b6 = m.G1
	if b6 == 0 {
		bs = G
		D = q
		u = r
		v = p
		goto aa
	}
	goto z
ax:
	m.StepsLeft = b - 1
	Fn7273(m, d, 4085, c)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		h = c
		i = d
		j = G
		k = q
		l = r
		n = p
		o = 2
		goto a
	}
	goto ay
A:
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	H = c + 4
b:
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if ad == 0 {
		goto az
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if b8&8220 != 0 {
		goto aA
	}
	aW = ad
aB:
	aX = aW
aC:
	ae = aX
	goto B
g:
	switch c {
	case 0:
		H = 18731348
		goto b
	default:
	case 2:
		goto aD
	case 6:
		goto aE
	}
	if c&1 != 0 {
		goto aF
	}
	aU = 18732892
aG:
	H = aU
	goto b
aE:
	H = 18731344
	goto b
aD:
	H = 18731340
	goto b
aF:
	aU = 18731276
	goto aG
az:
	aX = 0
	goto aC
aA:
	aV = ad
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aV+20)))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if b9&8220 != 0 {
		aV = aB
		goto aH
	}
	aW = aB
	goto aB
C:
	aC = 0
	cb = m.G1
	if cb == 2 {
		goto aI
	}
	aD = ae
	aE = 24
	af = 18074620
	aY = aC
	aZ = aC
aJ:
	cl = m.G1
	if cl == 2 {
		goto aK
	}
	a0 = aC
aL:
	cs = m.G1
	if cs == 0 {
		goto aM
	}
	aG = aY
	aH = aZ
aN:
	cx = m.G1
	a2 = 0
	if base.B2i32(cx == a2)|base.B2i32(a0 == a2) != 0 {
		goto aO
	}
	a3 = af
aP:
	cA = m.G1
	if cA == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cK = m.G1
	if cK == 1 {
		h = c
		i = d
		j = ae
		k = q
		l = r
		n = p
		o = 3
		goto a
	}
	e = a4
	goto D
aI:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 20
	cf = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	ch = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(I)+16))
	aD = cg
	aE = ch
	af = ci
	aY = ck
	aZ = cj
	goto aJ
aR:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aD
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aG
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 20
	a4 = 0
	goto h
aK:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	a0 = cr
	goto aL
aM:
	ct = m.G0
	aF = ct - 16
	m.G0 = aF
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = a1
	cu = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+12)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+328)))
	aG = cw
	aH = aF
	goto aN
aO:
	m.StepsLeft = b - 1
	cy = Fn4443(m, aG, aD, aE, af)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto aR
	}
	a3 = cy
	goto aP
aQ:
	m.G0 = aH + 16
	a4 = a3
	goto h
E:
	a5 = e + 20
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	a6 = cM & 1
	if a6 != 0 {
		goto aS
	}
	cN = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = cN
aT:
	ag = a7
	z = a6
	goto F
aS:
	a7 = a5
	goto aT
G:
	m.StepsLeft = b - 1
	cP = Fn7461(m, ag, 18074692, 0)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		h = c
		i = d
		j = ag
		k = e
		l = z
		n = p
		o = 4
		goto a
	}
	K = cP
	goto H
I:
	if c == 0 {
		W = d
		X = K
		Y = e
		Z = z
		aa = p
		goto d
	}
	if c&3 != 0 {
		W = d
		X = K
		Y = e
		Z = z
		aa = p
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if cS&31 != 12 {
		W = d
		X = K
		Y = e
		Z = z
		aa = p
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a9 = a8 & -2
	aI = a9
	s = a9
	t = a8
	goto J
K:
	ah = aI
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 18074620 {
		ba = ah
		goto P
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ah+52)))
	if aJ != 0 {
		ah = aJ
		goto aU
	}
	aK = aJ
	goto L
M:
	m.StepsLeft = b - 1
	Fn3988(m, s, 18074620)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		h = c
		i = d
		j = aK
		k = e
		l = s
		n = t
		o = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bb = c + 20
	if t&1 != 0 {
		goto aV
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = cY
aW:
	cZ = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	L = base.B2i32(cZ != 18074684)
	goto R
aV:
	bc = bb
	goto aW
S:
	bd = c0
	goto T
U:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(f == 6) != 0 {
		goto aX
	}
	br = L
aY:
	ar = br
	goto V
aX:
	N = 0
	c2 = m.G1
	if c2 == 2 {
		goto aZ
	}
	g = e
	be = N
	O = N
	aj = N
a0:
	db = m.G1
	if db == 2 {
		goto a1
	}
	P = N
a2:
	di = m.G1
	if di != 0 {
		goto a3
	}
	A = base.B2i32(g == 0)
a4:
	dj = m.G1
	if dj == 0 {
		goto a5
	}
	bh = N
	ak = A
	B = O
	C = aj
a6:
	dk = m.G1
	if dk == 0 {
		goto a7
	}
a8:
	dl = m.G1
	bj = 0
	if base.B2i32(dl == bj)|base.B2i32(P == bj) != 0 {
		goto a9
	}
ba:
	dn = m.G1
	if dn == 0 {
		goto bb
	}
bc:
	do = m.G1
	if do == 0 {
		goto bd
	}
	Q = ak
be:
	dr = m.G1
	if dr == 0 {
		goto bf
	}
bg:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(P == 1) != 0 {
		goto bh
	}
i:
	dv = m.G1
	if dv == 0 {
		goto bi
	}
	R = Q
	S = B
	T = C
f:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(P == 2) != 0 {
		goto bj
	}
bk:
	dy = m.G1
	if dy == 0 {
		goto bl
	}
	bn = R
	bo = S
	bp = T
bm:
	dz = m.G1
	if dz == 0 {
		goto bn
	}
	aN = g
bo:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(P == 3) != 0 {
		goto bp
	}
bq:
	dD = m.G1
	if dD == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dN = m.G1
	if dN == 1 {
		h = c
		i = d
		j = L
		k = e
		l = s
		n = t
		o = 6
		goto a
	}
	br = bq
	goto aY
aZ:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 16
	c6 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	g = c7
	be = c8
	O = da
	aj = c9
	goto a0
c:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = ap
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = al
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = an
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	bq = 0
	goto j
a1:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	P = dh
	goto a2
a3:
	A = be
	goto a4
a5:
	if A != 0 {
		R = A
		S = O
		T = aj
		goto f
	}
	if g&3 != 0 {
		R = A
		S = O
		T = aj
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if aL&31 != 12 {
		R = A
		S = O
		T = aL
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bg = bf & -2
	bh = bg
	ak = bg
	B = bf
	C = aL
	goto a6
a7:
	aM = bh
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM == 18074620 {
		goto bc
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aM+52)))
	if bi != 0 {
		aM = bi
		goto bs
	}
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn3988(m, ak, 18074620)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		al = g
		am = ak
		an = B
		ao = C
		ap = 0
		goto c
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	bk = g + 20
	if B&1 != 0 {
		goto bt
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = dp
bu:
	dq = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	Q = base.B2i32(dq == 18074684)
	goto be
bt:
	bl = bk
	goto bu
bf:
	if Q != 0 {
		goto i
	}
	if 33554432 <= uint32(C) {
		bn = Q
		bo = B
		bp = C
		goto bm
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	dt = Fn7342(m, g, 18074684)
	a = m.M
	b = m.StepsLeft
	bm = 1
	du = m.G1
	if du == bm {
		al = g
		am = Q
		an = B
		ao = C
		ap = bm
		goto c
	}
	goto i
bi:
	bq = g
	goto j
bj:
	m.StepsLeft = b - 1
	Fn3989(m, g, 16796333)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		al = g
		am = R
		an = S
		ao = T
		ap = 2
		goto c
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	dA = *(*int32)(unsafe.Add(a, _consts[82]))
	aN = dA
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn3962(m, aN, 16841134, 0)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		al = aN
		am = bn
		an = bo
		ao = bp
		ap = 3
		goto c
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn7336(m, e, d)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		h = c
		i = d
		j = ar
		k = e
		l = s
		n = t
		o = 7
		goto a
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn7273(m, e, 4085, c)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		h = c
		i = d
		j = ar
		k = e
		l = s
		n = t
		o = 8
		goto a
	}
	goto Z
ab:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	w = bt
	x = base.B2i32(33554431 < uint32(bt))
	goto ac
ad:
	if x != 0 {
		bz = w
		bA = x
		bB = D
		goto ap
	}
	if c == 0 {
		au = w
		av = x
		aw = D
		ax = u
		ay = v
		goto e
	}
	if c&3 != 0 {
		au = w
		av = x
		aw = D
		ax = u
		ay = v
		goto e
	}
	if w&31 != 12 {
		au = w
		av = x
		aw = D
		ax = u
		ay = v
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bv = bu & -2
	aO = bv
	U = bv
	V = bu
	goto ae
af:
	as = aO
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as == 18074620 {
		bw = as
		goto ak
	}
	aP = *(*int32)(unsafe.Add(a, uint32(as+52)))
	if aP != 0 {
		as = aP
		goto bv
	}
	aQ = aP
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3988(m, U, 18074620)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		h = c
		i = aQ
		j = U
		k = V
		l = u
		n = v
		o = 9
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bx = c + 20
	if V&1 != 0 {
		goto bw
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = dZ
bx:
	at = by
	goto am
bw:
	by = bx
	goto bx
an:
	m.StepsLeft = b - 1
	Fn7476(m, at)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		h = c
		i = at
		j = U
		k = V
		l = u
		n = v
		o = 10
		goto a
	}
	goto ao
aq:
	m.StepsLeft = b
	return c
ar:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16796333)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		h = c
		i = W
		j = X
		k = Y
		l = Z
		n = aa
		o = 11
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16796333)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		h = c
		i = au
		j = av
		k = aw
		l = ax
		n = ay
		o = 12
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, cb, cc, cd, ce, cf, o, cg, ch, ci, cj, ck, cl, cm, cn, c int32
	var T, d, p, ay, aX, s, t, co, cp, cq, cr, cs, ct, cu, e, cv int32
	var cw, U, aY, cx, aZ, az, cy, a0, a1, cz, cA, cB, cC, cD, a2, cE int32
	var cF, V, a3, cG, aA, cH, cI, cJ, cK, cL, cM, cN, cO, a4, cP, cQ int32
	var aB, cR, a5, cS, cT, aC, cU, cV, cW, cX, cY, cZ, a6, c0, c1, c2 int32
	var a7, c3, f, c4, c5, W, c6, c7, a8, c8, a9, X, c9, da, ba, db int32
	var u, dc, dd, Y, v, de, bb, bc, bd, Z, aa, df, be, dg, dh, di int32
	var bf, ab, dj, bg, bh, bi, dk, dl, aD, dm, dn, do, bj, ac, ad, z int32
	var dp, dq, dr, ae, ds, dt, bk, bl, aE, aF, du, bm, dv, bn, dw, af int32
	var ag, dx, dy, dz, bo, A, ah, ai, dA, bp, bq, aG, aj, ak, dB, br int32
	var bs, bt, B, C, D, dC, dD, bu, bv, al, w, dE, bw, dF, dG, dH int32
	var bx, am, dI, by, bz, dJ, dK, aH, bA, E, an, dL, bB, aI, dM, bC int32
	var bD, F, dN, dO, dP, G, dQ, dR, dS, dT, dU, dV, bE, dW, dX, H int32
	var I, dY, dZ, d0, d1, d2, d3, d4, aJ, d5, bF, d6, bG, bH, d7, d8 int32
	var aK, d9, ao, ea, eb, aL, ec, ed, bI, ee, bJ, ef, bK, bL, bM, eg int32
	var eh, ei, ej, ek, el, bN, em, en, eo, aM, ep, bO, eq, q, ap, aq int32
	var bP, bQ, aN, er, bR, es, et, bS, eu, J, ar, ev, K, ew, ex, ey int32
	var ez, eA, L, eB, eC, eD, eE, eF, as, bT, bU, bV, bW, eG, eH, eI int32
	var eJ, eK, eL, eM, at, eN, eO, bX, bY, bZ, aO, eP, eQ, N, O, P int32
	var au, eR, b0, av, eS, b1, eT, eU, Q, eV, b2, x, b3, eW, b4, aw int32
	var eX, eY, b5, eZ, y, e0, aP, e1, b6, e2, e3, aQ, e4, e5, b7, e6 int32
	var aR, aS, aT, aU, e7, e8, e9, fa, fb, fc, R, fd, fe, ff, b8, fg int32
	var aV, fh, fi, fj, aW, b9, fk, ca, ax, fl, g, h, i, j, k, l int32
	var n, fm, fn, fo, fp, fq, fr, r, fs, ft, fu int32
	S = 0
	cb = m.G1
	if cb == 2 {
		goto o
	}
	c = l0
	T = l1
	d = l2
	p = l3
	ay = l4
	aX = S
	s = S
	t = S
p:
	co = m.G1
	if co == 2 {
		goto q
	}
	e = S
r:
	cv = m.G1
	cw = m.G1
	if cw != 0 {
		goto s
	}
	U = base.B2i32(d == 0)
t:
	if U != 0 {
		goto u
	}
	aY = 1
v:
	if aY == 0 {
		ax = c
		goto c
	}
	cx = m.G1
	if T != 0 {
		goto w
	}
	aZ = 1
x:
	az = 0
	cy = m.G1
	if base.B2i32(cy == az)|base.B2i32(e == az) != 0 {
		goto y
	}
	a0 = az
z:
	if a0 != 0 {
		goto A
	}
	f = T
B:
	c4 = m.G1
	if c4 == 0 {
		goto C
	}
	W = U
D:
	c6 = m.G1
	if c6 == 0 {
		goto E
	}
	X = W
F:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
	u = t
H:
	dc = m.G1
	if dc == 0 {
		goto I
	}
	Y = X
	v = s
J:
	de = m.G1
	if de == 0 {
		goto K
	}
	Z = Y
	aa = v
L:
	df = m.G1
	if aa != 0 {
		goto M
	}
	be = 1
N:
	if be != 0 {
		goto O
	}
	ab = Z
P:
	dj = m.G1
	if dj == 0 {
		goto Q
	}
	ac = ab
	ad = aa
	z = u
R:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
	ae = ac
T:
	ds = m.G1
	if ds == 0 {
		goto U
	}
	bl = ae
	aE = ad
	aF = z
V:
	du = m.G1
	if du == 0 {
		goto W
	}
	af = bl
	ag = aE
X:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(e == 4) != 0 {
		goto Y
	}
	bo = af
Z:
	A = bo
	ah = ag
	ai = aF
f:
	dA = m.G1
	if dA == 0 {
		goto aa
	}
	bq = A
ab:
	aG = bq
	aj = ah
	ak = ai
g:
	dB = m.G1
	if dB == 0 {
		goto ac
	}
	bt = aG
ad:
	B = bt
	C = aj
	D = ak
ae:
	dC = m.G1
	if dC == 0 {
		goto af
	}
	al = f
	w = p
ag:
	dE = m.G1
	if w != 0 {
		goto ah
	}
	bw = 1
ai:
	if bw != 0 {
		goto aj
	}
	am = al
ak:
	dI = m.G1
	if dI == 0 {
		goto al
	}
	F = am
am:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 6) != 0 {
		goto an
	}
	G = c
ao:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 7) != 0 {
		goto ap
	}
	bO = F
aq:
	eq = m.G1
	if eq == 0 {
		goto ar
	}
	q = G
	ap = bO
	aq = w
	bP = B
	bQ = C
	aN = D
as:
	er = m.G1
	if er == 0 {
		goto at
	}
	J = bP
	ar = bQ
au:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 8) != 0 {
		goto av
	}
	aV = aN
aw:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(e == 9) != 0 {
		goto ax
	}
	aW = d
ay:
	if aW == 2 {
		goto az
	}
	b9 = aW
aA:
	fk = m.G1
	if fk != 0 {
		goto aB
	}
	ca = b9
aC:
	ax = ca
c:
	fl = m.G1
	if fl == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 32
	cf = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	ch = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(o)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(o)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = cg
	T = cn
	d = ch
	p = ci
	ay = cj
	aX = ck
	s = cl
	t = cm
	goto p
a:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = n
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = l
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 32
	m.StepsLeft = b
	return 0
q:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	e = cu
	goto r
s:
	U = aX
	goto t
u:
	aY = cv
	goto v
w:
	aZ = cx
	goto x
y:
	a0 = aZ
	goto z
A:
	a1 = 0
	cz = m.G1
	if cz == 2 {
		goto aE
	}
	V = c
	a3 = a1
aF:
	cG = m.G1
	if cG != 0 {
		goto aG
	}
	aA = 0
aH:
	cH = m.G1
	cI = m.G1
	if cI == 2 {
		goto aI
	}
	a4 = a1
aJ:
	if base.B2i32(cH == 0)|base.B2i32(a4 == 0) != 0 {
		goto aK
	}
	aB = V
aL:
	cR = m.G1
	if cR == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c3 = m.G1
	if c3 == 1 {
		g = c
		h = T
		i = p
		j = U
		k = s
		l = t
		n = 0
		goto a
	}
	f = a7
	goto B
aN:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = V
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = aA
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 8
	a7 = 0
	goto h
aE:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(a2)))
	cF = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	V = cE
	a3 = cF
	goto aF
aG:
	aA = a3
	goto aH
aI:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	a4 = cO
	goto aJ
aK:
	m.StepsLeft = b - 1
	cP = Fn3537(m, V)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aN
	}
	aB = cP
	goto aL
aM:
	if aB < 0 {
		aC = aA
		goto i
	}
	a5 = aB & 16777215
	cS = *(*int32)(unsafe.Add(a, _consts[35]))
	if cS <= a5 {
		aC = 0
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(a5<<4)+uint32(_consts[36])))
	aC = cT
i:
	a7 = aC
	goto h
C:
	if f == d {
		ax = c
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	W = base.B2i32(c5 != 1)
	goto D
E:
	if W != 0 {
		aG = W
		aj = s
		ak = t
		goto g
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	a8 = c7 & 1
	if a8 != 0 {
		aG = a8
		aj = s
		ak = t
		goto g
	}
	if f == 0 {
		goto aO
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f+68)))
	a9 = c8 & 16777215
aP:
	X = a9
	goto F
aO:
	a9 = 0
	goto aP
G:
	m.StepsLeft = b - 1
	da = Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	ba = 1
	db = m.G1
	if db == ba {
		g = c
		h = f
		i = p
		j = X
		k = s
		l = t
		n = ba
		goto a
	}
	u = da
	goto H
I:
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = base.B2i32(X != u)
	v = dd
	goto J
K:
	if Y != 0 {
		bl = Y
		aE = v
		aF = u
		goto V
	}
	bb = v & 3145728
	if bb != 0 {
		A = bb
		ah = v
		ai = u
		goto f
	}
	bc = 127
	bd = int32(uint32(v)>>22) & bc
	Z = bd
	aa = base.B2i32(bd != bc)
	goto L
M:
	be = df
	goto N
O:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 2) != 0 {
		goto aQ
	}
	bf = Z
aR:
	ab = bf
	goto P
aQ:
	m.StepsLeft = b - 1
	dh = Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		g = c
		h = f
		i = p
		j = Z
		k = aa
		l = u
		n = 2
		goto a
	}
	bf = dh
	goto aR
Q:
	bg = c + 16
	bh = 0
	if ab < bh {
		aD = bh
		goto j
	}
	bi = ab & 16777215
	dk = *(*int32)(unsafe.Add(a, _consts[35]))
	if dk <= bi {
		aD = 0
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bi<<4)+uint32(_consts[36])))
	aD = dl
j:
	dm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dn&32 != 0 {
		goto aS
	}
	bj = bg
aT:
	ac = aD
	ad = bj
	z = dm
	goto R
aS:
	do = *(*int32)(unsafe.Add(a, uint32(bg)))
	bj = do
	goto aT
S:
	m.StepsLeft = b - 1
	dq = Fn7509(m, ad, z, ac)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		g = c
		h = f
		i = p
		j = ac
		k = ad
		l = z
		n = 3
		goto a
	}
	ae = dq
	goto T
U:
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = dt&-3145729 | ae
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	A = ae
	ah = bk
	ai = z
	goto f
W:
	bm = c + 16
	if aE&8192 != 0 {
		goto aU
	}
	bn = bm
aV:
	dw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	af = bn
	ag = dw
	goto X
aU:
	dv = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = dv
	goto aV
Y:
	m.StepsLeft = b - 1
	dy = Fn7509(m, af, ag, f)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		g = c
		h = f
		i = p
		j = af
		k = ag
		l = aF
		n = 4
		goto a
	}
	bo = dy
	goto Z
aa:
	bp = base.B2i32(A == 1048576)
	if A == 1048576 {
		B = bp
		C = ah
		D = ai
		goto ae
	}
	bq = bp
	goto ab
ac:
	br = *(*int32)(unsafe.Add(a, _consts[37]))
	bs = base.B2i32(d != br)
	if d != br {
		q = c
		ap = f
		aq = p
		bP = bs
		bQ = aj
		aN = ak
		goto as
	}
	bt = bs
	goto ad
af:
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	bu = 127
	bv = int32(uint32(dD)>>22) & bu
	al = bv
	w = base.B2i32(bv != bu)
	goto ag
ah:
	bw = dE
	goto ai
aj:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 5) != 0 {
		goto aW
	}
	bx = al
aX:
	am = bx
	goto ak
aW:
	m.StepsLeft = b - 1
	dG = Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		g = c
		h = al
		i = w
		j = B
		k = C
		l = D
		n = 5
		goto a
	}
	bx = dG
	goto aX
al:
	by = 0
	if am < by {
		aH = by
		goto k
	}
	bz = am & 16777215
	dJ = *(*int32)(unsafe.Add(a, _consts[35]))
	if dJ <= bz {
		aH = 0
		goto k
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bz<<4)+uint32(_consts[36])))
	aH = dK
k:
	if aH == d {
		ax = c
		goto c
	}
	if c == 0 {
		goto l
	}
	if c&3 != 0 {
		goto l
	}
	E = c + 4
b:
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if an == 0 {
		goto aY
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if dL&8220 != 0 {
		goto aZ
	}
	bC = an
a0:
	bD = bC
a1:
	F = bD
	goto am
l:
	switch c {
	case 0:
		E = 18731348
		goto b
	default:
	case 2:
		goto a2
	case 6:
		goto a3
	}
	if c&1 != 0 {
		goto a4
	}
	bA = 18732892
a5:
	E = bA
	goto b
a3:
	E = 18731344
	goto b
a2:
	E = 18731340
	goto b
a4:
	bA = 18731276
	goto a5
aY:
	bD = 0
	goto a1
aZ:
	bB = an
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(bB+20)))
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if dM&8220 != 0 {
		bB = aI
		goto a6
	}
	bC = aI
	goto a0
an:
	m.StepsLeft = b - 1
	dO = Fn7526(m, F, c)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		g = c
		h = F
		i = w
		j = B
		k = C
		l = D
		n = 6
		goto a
	}
	G = dO
	goto ao
ap:
	dR = m.G1
	if dR == 2 {
		goto a7
	}
	H = G
	I = d
a8:
	dY = m.G1
	if dY == 2 {
		goto a9
	}
	aJ = 0
ba:
	d5 = m.G1
	if I != 0 {
		goto bb
	}
	bF = 1
bc:
	if bF != 0 {
		goto bd
	}
	ao = H
be:
	ea = m.G1
	if ea == 0 {
		goto bf
	}
	aL = I
bg:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(aJ == 1) != 0 {
		goto bh
	}
	bJ = ao
bi:
	ef = m.G1
	if ef == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ep = m.G1
	if ep == 1 {
		g = G
		h = F
		i = w
		j = B
		k = C
		l = D
		n = 7
		goto a
	}
	bO = aM
	goto aq
a7:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 8
	dV = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(bE)))
	dX = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	H = dW
	I = dX
	goto a8
m:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bM
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bK
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 8
	aM = 0
	goto d
a9:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aJ = d4
	goto ba
bb:
	bF = d5
	goto bc
bd:
	d6 = m.G1
	bG = 0
	if base.B2i32(d6 == bG)|base.B2i32(aJ == bG) != 0 {
		goto bk
	}
	aK = H
bl:
	d9 = m.G1
	if d9 == 0 {
		goto bm
	}
	ao = aK
	goto be
bk:
	bH = 0
	m.StepsLeft = b - 1
	d7 = Fn3566(m, H, bH)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		bK = H
		bL = I
		bM = bH
		goto m
	}
	aK = d7
	goto bl
bm:
	aM = aK
	goto d
bf:
	eb = *(*int32)(unsafe.Add(a, uint32(I+68)))
	aL = eb & 16777215
	goto bg
bh:
	m.StepsLeft = b - 1
	ed = Fn3566(m, ao, aL)
	a = m.M
	b = m.StepsLeft
	bI = 1
	ee = m.G1
	if ee == bI {
		bK = ao
		bL = aL
		bM = bI
		goto m
	}
	bJ = ed
	goto bi
bj:
	aM = bJ
	goto d
ar:
	m.StepsLeft = b
	return G
at:
	bR = q + 16
	es = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if es&32 != 0 {
		goto bn
	}
	bS = bR
bo:
	eu = *(*int32)(unsafe.Add(a, uint32(q+12)))
	J = eu
	ar = bS
	goto au
bn:
	et = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = et
	goto bo
av:
	K = 0
	ew = m.G1
	if ew == 2 {
		goto bp
	}
	as = J
	bT = K
	bU = K
	bV = K
	bW = K
bq:
	eG = m.G1
	if eG == 2 {
		goto br
	}
	at = K
bs:
	eN = m.G1
	if eN == 0 {
		goto bt
	}
	N = bT
	O = bU
	P = bV
	au = bW
bu:
	eR = m.G1
	if eR == 0 {
		goto bv
	}
	av = as
bw:
	eS = m.G1
	b1 = 0
	if base.B2i32(eS == b1)|base.B2i32(at == b1) != 0 {
		goto bx
	}
	Q = N
by:
	eV = m.G1
	if eV == 0 {
		goto bz
	}
	x = av
	b3 = Q
bA:
	eW = m.G1
	if eW == 0 {
		goto bB
	}
	aw = b3
bC:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(at == 1) != 0 {
		goto bD
	}
	y = aw
bE:
	e0 = m.G1
	if e0 == 0 {
		goto bF
	}
	aP = O
bG:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(at == 2) != 0 {
		goto bH
	}
	aQ = x
bI:
	e4 = m.G1
	if e4 == 0 {
		goto bJ
	}
bK:
	b7 = y
bL:
	e6 = m.G1
	if e6 == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fg = m.G1
	if fg == 1 {
		g = q
		h = ap
		i = aq
		j = J
		k = ar
		l = aN
		n = 8
		goto a
	}
	aV = b8
	goto aw
bp:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 20
	eA = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(L)))
	eC = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(L)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	as = eB
	bT = eF
	bU = eC
	bV = eD
	bW = eE
	goto bq
e:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = aU
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aR
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = au
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 20
	b8 = 0
	goto n
br:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	at = eM
	goto bs
bt:
	eO = m.G0
	bX = eO - 16
	m.G0 = bX
	bY = as + 17
	bZ = 24
	if uint32(bZ) < uint32(bY) {
		goto bN
	}
	aO = bZ
bO:
	m.StepsLeft = b - 1
	eP = Fn4548(m, aO)
	a = m.M
	b = m.StepsLeft
	eQ = *(*int32)(unsafe.Add(a, _consts[5]))
	N = base.B2i32(eP == 0)
	O = aO
	P = bX
	au = eQ
	goto bu
bN:
	aO = bY
	goto bO
bv:
	if N != 0 {
		x = as
		b3 = N
		goto bA
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = b0
	av = b0
	goto bw
bx:
	m.StepsLeft = b - 1
	eT = Fn4431(m, av, au, 5, O)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		aR = av
		aS = N
		aT = O
		aU = 0
		goto e
	}
	Q = eT
	goto by
bz:
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+16))) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = b2
	b7 = Q
	goto bL
bB:
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = b4
	aw = b4
	goto bC
bD:
	m.StepsLeft = b - 1
	eY = Fn4431(m, aw, au, 8197, 24)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	eZ = m.G1
	if eZ == b5 {
		aR = x
		aS = aw
		aT = O
		aU = b5
		goto e
	}
	y = eY
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(y+20))) = x
	*(*int64)(unsafe.Add(a, uint32(y+12))) = 0
	aP = y + 16
	goto bG
bH:
	b6 = 1
	m.StepsLeft = b - 1
	e2 = Fn4586(m, x, b6)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == b6 {
		aR = x
		aS = y
		aT = aP
		aU = 2
		goto e
	}
	aQ = e2
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(e5)
	goto bK
bM:
	m.G0 = P + 16
	b8 = b7
	goto n
ax:
	m.StepsLeft = b - 1
	fi = Fn7528(m, aV, 0, ar, J, ap, d, aq, ay)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		g = q
		h = ap
		i = aq
		j = J
		k = ar
		l = aV
		n = 9
		goto a
	}
	aW = fi
	goto ay
az:
	b9 = q
	goto aA
aB:
	ca = q
	goto aC
aD:
	m.StepsLeft = b
	return ax
}
func Fn7686(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bv, bw, bx, by, bz, i, bA, bB, bC, bD, bE, bF, d, e, aC int32
	var aa, aD, j, bG, bH, bI, bJ, bK, bL, bM, k, bN, bO, ab, K, f int32
	var bP, aE, aF, aG, ac, ad, bQ, aH, bR, bS, ae, bT, af, aI, bU, bV int32
	var aJ, aK, aL, L, c, aM, aN, bW, q, bX, bY, bZ, b0, b1, r, b2 int32
	var b3, b4, b5, b6, N, aO, aP, aQ, aR, b7, b8, b9, ca, cb, cc, cd int32
	var O, ce, cf, aS, aT, aU, ag, cg, ch, s, t, u, P, ci, aV, Q int32
	var cj, aW, ck, cl, v, cm, aX, l, aY, cn, aZ, R, co, cp, a0, cq int32
	var n, cr, ah, cs, a1, ct, cu, ai, cv, cw, a2, cx, aj, ak, al, am int32
	var cy, cz, cA, cB, cC, cD, w, cE, cF, cG, a3, a4, cH, S, cI, cJ int32
	var cK, g, cL, cM, T, cN, cO, cP, cQ, cR, cS, a5, cT, cU, x, y int32
	var cV, cW, cX, cY, cZ, c0, c1, an, c2, a6, c3, a7, a8, c4, c5, ao int32
	var c6, U, c7, c8, ap, c9, da, a9, db, ba, dc, bb, bc, bd, dd, de int32
	var df, dg, dh, di, be, dj, dk, dl, aq, dm, bf, dn, bg, bh, do, z int32
	var bi, dp, dq, A, bj, bk, dr, ds, B, bl, C, V, ar, W, as, at int32
	var X, au, Y, bm, D, av, h, bn, bo, dt, du, dv, E, aw, bp, ax int32
	var ay, bq, br, dw, bs, dx, dy, az, dz, dA, dB, Z, bt, aA, bu, dC int32
	var dD, aB, dE, dF, dG, F, G, H, I, J, dH, dI, dJ, dK, dL, dM int32
	var o, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	p = 0
	bv = m.G1
	if bv == 2 {
		goto h
	}
	d = l0
	e = l1
	aC = p
	aa = p
	aD = p
	j = p
i:
	bG = m.G1
	if bG == 2 {
		goto j
	}
	k = p
k:
	bN = m.G1
	if bN == 0 {
		goto l
	}
	K = aC
	f = aD
m:
	bP = m.G1
	if bP == 0 {
		goto n
	}
	ad = K
o:
	bQ = m.G1
	aH = 0
	if base.B2i32(bQ == aH)|base.B2i32(k == aH) != 0 {
		goto p
	}
	ae = e
q:
	bT = m.G1
	if bT == 0 {
		goto r
	}
s:
	af = ae
	aI = ad
t:
	bU = m.G1
	bV = m.G1
	if bV != 0 {
		goto u
	}
	aJ = 12
	aK = *(*int32)(unsafe.Add(a, uint32(af+aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(d+aJ)))
	L = aK
	c = aL
	aM = base.B2i32(aK != aL)
v:
	if aM != 0 {
		goto w
	}
	aN = 1
x:
	if aN != 0 {
		goto y
	}
	aA = L
	bu = j
z:
	dC = m.G1
	if dC == 0 {
		goto A
	}
	aB = d
B:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(k == 4) != 0 {
		goto C
	}
D:
	dG = m.G1
	if dG == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = bA
	e = bF
	aC = bB
	aa = bC
	aD = bD
	j = bE
	goto i
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = J
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = I
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 24
	m.StepsLeft = b
	return 0
j:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	k = bM
	goto k
l:
	bO = m.G0
	ab = bO - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = e
	K = base.B2i32(e == 0)
	f = ab
	goto m
n:
	if K != 0 {
		ac = K
		goto d
	}
	aE = e & 3
	if aE != 0 {
		ac = aE
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = base.B2i32(aF&31 == 5)
	if aF&31 == 5 {
		af = e
		aI = aG
		goto t
	}
	ac = aG
d:
	ad = ac
	goto o
p:
	m.StepsLeft = b - 1
	bR = Fn6063(m, e, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		F = d
		G = e
		H = ad
		I = j
		J = 0
		goto a
	}
	ae = bR
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ae
	goto s
u:
	L = af
	c = aI
	aM = aa
	goto v
w:
	aN = bU
	goto x
y:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(k == 1) != 0 {
		goto F
	}
	S = L
G:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(k == 2) != 0 {
		goto H
	}
	g = j
I:
	cL = m.G1
	if cL == 0 {
		goto J
	}
	T = S
K:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(k == 3) != 0 {
		goto L
	}
	bf = T
M:
	dn = m.G1
	if dn == 0 {
		goto N
	}
	aA = bf
	bu = g
	goto z
F:
	q = 0
	bX = m.G1
	if bX == 2 {
		goto O
	}
	N = c
	aO = q
	aP = q
	aQ = q
	aR = q
P:
	b7 = m.G1
	if b7 == 2 {
		goto Q
	}
	O = q
R:
	ce = m.G1
	if ce == 0 {
		goto S
	}
	s = aO
	t = aP
	u = aQ
	P = aR
T:
	ci = m.G1
	if ci == 0 {
		goto U
	}
	Q = N
V:
	cj = m.G1
	aW = 0
	if base.B2i32(cj == aW)|base.B2i32(O == aW) != 0 {
		goto W
	}
	v = s
X:
	cm = m.G1
	if cm == 0 {
		goto Y
	}
	l = Q
	aY = v
Z:
	cn = m.G1
	if cn == 0 {
		goto aa
	}
	R = aY
ab:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(O == 1) != 0 {
		goto ac
	}
	n = R
ad:
	cr = m.G1
	if cr == 0 {
		goto ae
	}
	ah = t
af:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(O == 2) != 0 {
		goto ag
	}
	ai = l
ah:
	cv = m.G1
	if cv == 0 {
		goto ai
	}
aj:
	a2 = n
ak:
	cx = m.G1
	if cx == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a4 = 1
	cH = m.G1
	if cH == a4 {
		F = d
		G = L
		H = c
		I = j
		J = a4
		goto a
	}
	S = a3
	goto G
O:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 20
	b1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	N = b2
	aO = b6
	aP = b3
	aQ = b4
	aR = b5
	goto P
b:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = am
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aj
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = P
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	a3 = 0
	goto e
Q:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	O = cd
	goto R
S:
	cf = m.G0
	aS = cf - 16
	m.G0 = aS
	aT = N + 17
	aU = 24
	if uint32(aU) < uint32(aT) {
		goto am
	}
	ag = aU
an:
	m.StepsLeft = b - 1
	cg = Fn4548(m, ag)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, _consts[5]))
	s = base.B2i32(cg == 0)
	t = ag
	u = aS
	P = ch
	goto T
am:
	ag = aT
	goto an
U:
	if s != 0 {
		l = N
		aY = s
		goto Z
	}
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aV
	Q = aV
	goto V
W:
	m.StepsLeft = b - 1
	ck = Fn4431(m, Q, P, 5, t)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		aj = Q
		ak = s
		al = t
		am = 0
		goto b
	}
	v = ck
	goto X
Y:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(v+16))) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(v+12))) = aX
	a2 = v
	goto ak
aa:
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aZ
	R = aZ
	goto ab
ac:
	m.StepsLeft = b - 1
	cp = Fn4431(m, R, P, 8197, 24)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cq = m.G1
	if cq == a0 {
		aj = l
		ak = R
		al = t
		am = a0
		goto b
	}
	n = cp
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(n+20))) = l
	*(*int64)(unsafe.Add(a, uint32(n+12))) = 0
	ah = n + 16
	goto af
ag:
	a1 = 1
	m.StepsLeft = b - 1
	ct = Fn4586(m, l, a1)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == a1 {
		aj = l
		ak = n
		al = ah
		am = 2
		goto b
	}
	ai = ct
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(cw)
	goto aj
al:
	m.G0 = u + 16
	a3 = a2
	goto e
H:
	m.StepsLeft = b - 1
	cJ = Fn7497(m, S, c)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		F = d
		G = S
		H = c
		I = j
		J = 2
		goto a
	}
	g = cJ
	goto I
J:
	cM = *(*int32)(unsafe.Add(a, _consts[37]))
	T = cM
	goto K
L:
	cO = m.G1
	if cO == 2 {
		goto ao
	}
	x = g
	y = T
ap:
	cV = m.G1
	if cV == 2 {
		goto aq
	}
	an = 0
ar:
	c2 = m.G1
	if y != 0 {
		goto as
	}
	a6 = 1
at:
	if a6 != 0 {
		goto au
	}
	U = x
av:
	c7 = m.G1
	if c7 == 0 {
		goto aw
	}
	ap = y
ax:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(an == 1) != 0 {
		goto ay
	}
	ba = U
az:
	dc = m.G1
	if dc == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dm = m.G1
	if dm == 1 {
		F = d
		G = T
		H = c
		I = g
		J = 3
		goto a
	}
	bf = aq
	goto M
ao:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 8
	cS = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(a5)))
	cU = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	x = cT
	y = cU
	goto ap
f:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bd
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bb
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bc
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	aq = 0
	goto c
aq:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	an = c1
	goto ar
as:
	a6 = c2
	goto at
au:
	c3 = m.G1
	a7 = 0
	if base.B2i32(c3 == a7)|base.B2i32(an == a7) != 0 {
		goto aB
	}
	ao = x
aC:
	c6 = m.G1
	if c6 == 0 {
		goto aD
	}
	U = ao
	goto av
aB:
	a8 = 0
	m.StepsLeft = b - 1
	c4 = Fn3566(m, x, a8)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		bb = x
		bc = y
		bd = a8
		goto f
	}
	ao = c4
	goto aC
aD:
	aq = ao
	goto c
aw:
	c8 = *(*int32)(unsafe.Add(a, uint32(y+68)))
	ap = c8 & 16777215
	goto ax
ay:
	m.StepsLeft = b - 1
	da = Fn3566(m, U, ap)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	db = m.G1
	if db == a9 {
		bb = U
		bc = ap
		bd = a9
		goto f
	}
	ba = da
	goto az
aA:
	aq = ba
	goto c
N:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bg & -3145729
	bh = g + 16
	if bg&8192 != 0 {
		goto aE
	}
	z = bh
aF:
	bi = d + 16
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dp&32 != 0 {
		goto aG
	}
	A = bi
aH:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = bj + 16
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+1)))
	if dr&32 != 0 {
		goto aI
	}
	B = bk
aJ:
	bl = 0
	if 32 <= c {
		goto aK
	}
	Y = bl
aL:
	bm = c & -8
	if Y < bm {
		goto aM
	}
	h = Y
aN:
	if c <= h {
		goto g
	}
	bn = 1
	bo = h + bn
	if (c-h)&bn != 0 {
		goto aO
	}
	E = h
aP:
	if bo == c {
		goto g
	}
	aw = A
	bp = c
	ax = B
	ay = z
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = E + ay
	br = E + ax
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	bs = E + aw
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	dy = dw & dx
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(dy)
	az = 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(br+az))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bs+az))))
	dB = dz & dA
	*(*uint8)(unsafe.Add(a, uint32(bq+az))) = uint8(dB)
	Z = 2
	bt = bp - Z
	if bt != E {
		aw = aw + Z
		bp = bt
		ax = ax + Z
		ay = ay + Z
		goto aQ
	}
g:
	m.G0 = f + 16
	m.StepsLeft = b
	return g
aE:
	do = *(*int32)(unsafe.Add(a, uint32(bh)))
	z = do
	goto aF
aG:
	dq = *(*int32)(unsafe.Add(a, uint32(bi)))
	A = dq
	goto aH
aI:
	ds = *(*int32)(unsafe.Add(a, uint32(bk)))
	B = ds
	goto aJ
aK:
	C = bl
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = C + B
	ar = 8
	dQ = *(*int64)(unsafe.Add(a, uint32(V+ar)))
	W = C + A
	dR = *(*int64)(unsafe.Add(a, uint32(W+ar)))
	as = 16
	dS = *(*int64)(unsafe.Add(a, uint32(V+as)))
	dT = *(*int64)(unsafe.Add(a, uint32(W+as)))
	at = 24
	dU = *(*int64)(unsafe.Add(a, uint32(V+at)))
	dV = *(*int64)(unsafe.Add(a, uint32(W+at)))
	X = C + z
	dW = *(*int64)(unsafe.Add(a, uint32(V)))
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(X))) = dW & dX
	*(*int64)(unsafe.Add(a, uint32(X+at))) = dU & dV
	*(*int64)(unsafe.Add(a, uint32(X+as))) = dS & dT
	*(*int64)(unsafe.Add(a, uint32(X+ar))) = dQ & dR
	au = C + 32
	if au < c&-32 {
		C = au
		goto aR
	}
	Y = au
	goto aL
aM:
	D = Y
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = *(*int64)(unsafe.Add(a, uint32(D+B)))
	dZ = *(*int64)(unsafe.Add(a, uint32(D+A)))
	*(*int64)(unsafe.Add(a, uint32(D+z))) = dY & dZ
	av = D + 8
	if av < bm {
		D = av
		goto aS
	}
	h = av
	goto aN
aO:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(h+A))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(h+B))))
	dv = dt & du
	*(*uint8)(unsafe.Add(a, uint32(h+z))) = uint8(dv)
	E = bo
	goto aP
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aA
	dD = *(*int32)(unsafe.Add(a, _consts[44]))
	aB = dD
	goto B
C:
	m.StepsLeft = b - 1
	Fn3962(m, aB, 16966875, f)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		F = aB
		G = aA
		H = c
		I = bu
		J = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7688(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bv, bw, bx, by, bz, i, bA, bB, bC, bD, bE, bF, d, e, aC int32
	var aa, aD, j, bG, bH, bI, bJ, bK, bL, bM, k, bN, bO, ab, K, f int32
	var bP, aE, aF, aG, ac, ad, bQ, aH, bR, bS, ae, bT, af, aI, bU, bV int32
	var aJ, aK, aL, L, c, aM, aN, bW, q, bX, bY, bZ, b0, b1, r, b2 int32
	var b3, b4, b5, b6, N, aO, aP, aQ, aR, b7, b8, b9, ca, cb, cc, cd int32
	var O, ce, cf, aS, aT, aU, ag, cg, ch, s, t, u, P, ci, aV, Q int32
	var cj, aW, ck, cl, v, cm, aX, l, aY, cn, aZ, R, co, cp, a0, cq int32
	var n, cr, ah, cs, a1, ct, cu, ai, cv, cw, a2, cx, aj, ak, al, am int32
	var cy, cz, cA, cB, cC, cD, w, cE, cF, cG, a3, a4, cH, S, cI, cJ int32
	var cK, g, cL, cM, T, cN, cO, cP, cQ, cR, cS, a5, cT, cU, x, y int32
	var cV, cW, cX, cY, cZ, c0, c1, an, c2, a6, c3, a7, a8, c4, c5, ao int32
	var c6, U, c7, c8, ap, c9, da, a9, db, ba, dc, bb, bc, bd, dd, de int32
	var df, dg, dh, di, be, dj, dk, dl, aq, dm, bf, dn, bg, bh, do, z int32
	var bi, dp, dq, A, bj, bk, dr, ds, B, bl, C, V, ar, W, as, at int32
	var X, au, Y, bm, D, av, h, bn, bo, dt, du, dv, E, aw, bp, ax int32
	var ay, bq, br, dw, bs, dx, dy, az, dz, dA, dB, Z, bt, aA, bu, dC int32
	var dD, aB, dE, dF, dG, F, G, H, I, J, dH, dI, dJ, dK, dL, dM int32
	var o, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	p = 0
	bv = m.G1
	if bv == 2 {
		goto h
	}
	d = l0
	e = l1
	aC = p
	aa = p
	aD = p
	j = p
i:
	bG = m.G1
	if bG == 2 {
		goto j
	}
	k = p
k:
	bN = m.G1
	if bN == 0 {
		goto l
	}
	K = aC
	f = aD
m:
	bP = m.G1
	if bP == 0 {
		goto n
	}
	ad = K
o:
	bQ = m.G1
	aH = 0
	if base.B2i32(bQ == aH)|base.B2i32(k == aH) != 0 {
		goto p
	}
	ae = e
q:
	bT = m.G1
	if bT == 0 {
		goto r
	}
s:
	af = ae
	aI = ad
t:
	bU = m.G1
	bV = m.G1
	if bV != 0 {
		goto u
	}
	aJ = 12
	aK = *(*int32)(unsafe.Add(a, uint32(af+aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(d+aJ)))
	L = aK
	c = aL
	aM = base.B2i32(aK != aL)
v:
	if aM != 0 {
		goto w
	}
	aN = 1
x:
	if aN != 0 {
		goto y
	}
	aA = L
	bu = j
z:
	dC = m.G1
	if dC == 0 {
		goto A
	}
	aB = d
B:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(k == 4) != 0 {
		goto C
	}
D:
	dG = m.G1
	if dG == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = bA
	e = bF
	aC = bB
	aa = bC
	aD = bD
	j = bE
	goto i
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = J
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = I
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 24
	m.StepsLeft = b
	return 0
j:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	k = bM
	goto k
l:
	bO = m.G0
	ab = bO - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = e
	K = base.B2i32(e == 0)
	f = ab
	goto m
n:
	if K != 0 {
		ac = K
		goto d
	}
	aE = e & 3
	if aE != 0 {
		ac = aE
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = base.B2i32(aF&31 == 5)
	if aF&31 == 5 {
		af = e
		aI = aG
		goto t
	}
	ac = aG
d:
	ad = ac
	goto o
p:
	m.StepsLeft = b - 1
	bR = Fn6063(m, e, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		F = d
		G = e
		H = ad
		I = j
		J = 0
		goto a
	}
	ae = bR
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ae
	goto s
u:
	L = af
	c = aI
	aM = aa
	goto v
w:
	aN = bU
	goto x
y:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(k == 1) != 0 {
		goto F
	}
	S = L
G:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(k == 2) != 0 {
		goto H
	}
	g = j
I:
	cL = m.G1
	if cL == 0 {
		goto J
	}
	T = S
K:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(k == 3) != 0 {
		goto L
	}
	bf = T
M:
	dn = m.G1
	if dn == 0 {
		goto N
	}
	aA = bf
	bu = g
	goto z
F:
	q = 0
	bX = m.G1
	if bX == 2 {
		goto O
	}
	N = c
	aO = q
	aP = q
	aQ = q
	aR = q
P:
	b7 = m.G1
	if b7 == 2 {
		goto Q
	}
	O = q
R:
	ce = m.G1
	if ce == 0 {
		goto S
	}
	s = aO
	t = aP
	u = aQ
	P = aR
T:
	ci = m.G1
	if ci == 0 {
		goto U
	}
	Q = N
V:
	cj = m.G1
	aW = 0
	if base.B2i32(cj == aW)|base.B2i32(O == aW) != 0 {
		goto W
	}
	v = s
X:
	cm = m.G1
	if cm == 0 {
		goto Y
	}
	l = Q
	aY = v
Z:
	cn = m.G1
	if cn == 0 {
		goto aa
	}
	R = aY
ab:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(O == 1) != 0 {
		goto ac
	}
	n = R
ad:
	cr = m.G1
	if cr == 0 {
		goto ae
	}
	ah = t
af:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(O == 2) != 0 {
		goto ag
	}
	ai = l
ah:
	cv = m.G1
	if cv == 0 {
		goto ai
	}
aj:
	a2 = n
ak:
	cx = m.G1
	if cx == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a4 = 1
	cH = m.G1
	if cH == a4 {
		F = d
		G = L
		H = c
		I = j
		J = a4
		goto a
	}
	S = a3
	goto G
O:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 20
	b1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	N = b2
	aO = b6
	aP = b3
	aQ = b4
	aR = b5
	goto P
b:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = am
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aj
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = P
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	a3 = 0
	goto e
Q:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	O = cd
	goto R
S:
	cf = m.G0
	aS = cf - 16
	m.G0 = aS
	aT = N + 17
	aU = 24
	if uint32(aU) < uint32(aT) {
		goto am
	}
	ag = aU
an:
	m.StepsLeft = b - 1
	cg = Fn4548(m, ag)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, _consts[5]))
	s = base.B2i32(cg == 0)
	t = ag
	u = aS
	P = ch
	goto T
am:
	ag = aT
	goto an
U:
	if s != 0 {
		l = N
		aY = s
		goto Z
	}
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aV
	Q = aV
	goto V
W:
	m.StepsLeft = b - 1
	ck = Fn4431(m, Q, P, 5, t)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		aj = Q
		ak = s
		al = t
		am = 0
		goto b
	}
	v = ck
	goto X
Y:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(v+16))) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(v+12))) = aX
	a2 = v
	goto ak
aa:
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aZ
	R = aZ
	goto ab
ac:
	m.StepsLeft = b - 1
	cp = Fn4431(m, R, P, 8197, 24)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cq = m.G1
	if cq == a0 {
		aj = l
		ak = R
		al = t
		am = a0
		goto b
	}
	n = cp
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(n+20))) = l
	*(*int64)(unsafe.Add(a, uint32(n+12))) = 0
	ah = n + 16
	goto af
ag:
	a1 = 1
	m.StepsLeft = b - 1
	ct = Fn4586(m, l, a1)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == a1 {
		aj = l
		ak = n
		al = ah
		am = 2
		goto b
	}
	ai = ct
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(cw)
	goto aj
al:
	m.G0 = u + 16
	a3 = a2
	goto e
H:
	m.StepsLeft = b - 1
	cJ = Fn7497(m, S, c)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		F = d
		G = S
		H = c
		I = j
		J = 2
		goto a
	}
	g = cJ
	goto I
J:
	cM = *(*int32)(unsafe.Add(a, _consts[37]))
	T = cM
	goto K
L:
	cO = m.G1
	if cO == 2 {
		goto ao
	}
	x = g
	y = T
ap:
	cV = m.G1
	if cV == 2 {
		goto aq
	}
	an = 0
ar:
	c2 = m.G1
	if y != 0 {
		goto as
	}
	a6 = 1
at:
	if a6 != 0 {
		goto au
	}
	U = x
av:
	c7 = m.G1
	if c7 == 0 {
		goto aw
	}
	ap = y
ax:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(an == 1) != 0 {
		goto ay
	}
	ba = U
az:
	dc = m.G1
	if dc == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dm = m.G1
	if dm == 1 {
		F = d
		G = T
		H = c
		I = g
		J = 3
		goto a
	}
	bf = aq
	goto M
ao:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 8
	cS = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(a5)))
	cU = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	x = cT
	y = cU
	goto ap
f:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bd
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bb
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bc
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	aq = 0
	goto c
aq:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	an = c1
	goto ar
as:
	a6 = c2
	goto at
au:
	c3 = m.G1
	a7 = 0
	if base.B2i32(c3 == a7)|base.B2i32(an == a7) != 0 {
		goto aB
	}
	ao = x
aC:
	c6 = m.G1
	if c6 == 0 {
		goto aD
	}
	U = ao
	goto av
aB:
	a8 = 0
	m.StepsLeft = b - 1
	c4 = Fn3566(m, x, a8)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		bb = x
		bc = y
		bd = a8
		goto f
	}
	ao = c4
	goto aC
aD:
	aq = ao
	goto c
aw:
	c8 = *(*int32)(unsafe.Add(a, uint32(y+68)))
	ap = c8 & 16777215
	goto ax
ay:
	m.StepsLeft = b - 1
	da = Fn3566(m, U, ap)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	db = m.G1
	if db == a9 {
		bb = U
		bc = ap
		bd = a9
		goto f
	}
	ba = da
	goto az
aA:
	aq = ba
	goto c
N:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bg & -3145729
	bh = g + 16
	if bg&8192 != 0 {
		goto aE
	}
	z = bh
aF:
	bi = d + 16
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dp&32 != 0 {
		goto aG
	}
	A = bi
aH:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = bj + 16
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+1)))
	if dr&32 != 0 {
		goto aI
	}
	B = bk
aJ:
	bl = 0
	if 32 <= c {
		goto aK
	}
	Y = bl
aL:
	bm = c & -8
	if Y < bm {
		goto aM
	}
	h = Y
aN:
	if c <= h {
		goto g
	}
	bn = 1
	bo = h + bn
	if (c-h)&bn != 0 {
		goto aO
	}
	E = h
aP:
	if bo == c {
		goto g
	}
	aw = A
	bp = c
	ax = B
	ay = z
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = E + ay
	br = E + ax
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	bs = E + aw
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	dy = dw | dx
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(dy)
	az = 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(br+az))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bs+az))))
	dB = dz | dA
	*(*uint8)(unsafe.Add(a, uint32(bq+az))) = uint8(dB)
	Z = 2
	bt = bp - Z
	if bt != E {
		aw = aw + Z
		bp = bt
		ax = ax + Z
		ay = ay + Z
		goto aQ
	}
g:
	m.G0 = f + 16
	m.StepsLeft = b
	return g
aE:
	do = *(*int32)(unsafe.Add(a, uint32(bh)))
	z = do
	goto aF
aG:
	dq = *(*int32)(unsafe.Add(a, uint32(bi)))
	A = dq
	goto aH
aI:
	ds = *(*int32)(unsafe.Add(a, uint32(bk)))
	B = ds
	goto aJ
aK:
	C = bl
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = C + B
	ar = 8
	dQ = *(*int64)(unsafe.Add(a, uint32(V+ar)))
	W = C + A
	dR = *(*int64)(unsafe.Add(a, uint32(W+ar)))
	as = 16
	dS = *(*int64)(unsafe.Add(a, uint32(V+as)))
	dT = *(*int64)(unsafe.Add(a, uint32(W+as)))
	at = 24
	dU = *(*int64)(unsafe.Add(a, uint32(V+at)))
	dV = *(*int64)(unsafe.Add(a, uint32(W+at)))
	X = C + z
	dW = *(*int64)(unsafe.Add(a, uint32(V)))
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(X))) = dW | dX
	*(*int64)(unsafe.Add(a, uint32(X+at))) = dU | dV
	*(*int64)(unsafe.Add(a, uint32(X+as))) = dS | dT
	*(*int64)(unsafe.Add(a, uint32(X+ar))) = dQ | dR
	au = C + 32
	if au < c&-32 {
		C = au
		goto aR
	}
	Y = au
	goto aL
aM:
	D = Y
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = *(*int64)(unsafe.Add(a, uint32(D+B)))
	dZ = *(*int64)(unsafe.Add(a, uint32(D+A)))
	*(*int64)(unsafe.Add(a, uint32(D+z))) = dY | dZ
	av = D + 8
	if av < bm {
		D = av
		goto aS
	}
	h = av
	goto aN
aO:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(h+A))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(h+B))))
	dv = dt | du
	*(*uint8)(unsafe.Add(a, uint32(h+z))) = uint8(dv)
	E = bo
	goto aP
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aA
	dD = *(*int32)(unsafe.Add(a, _consts[44]))
	aB = dD
	goto B
C:
	m.StepsLeft = b - 1
	Fn3962(m, aB, 16966875, f)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		F = aB
		G = aA
		H = c
		I = bu
		J = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7690(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bv, bw, bx, by, bz, i, bA, bB, bC, bD, bE, bF, d, e, aC int32
	var aa, aD, j, bG, bH, bI, bJ, bK, bL, bM, k, bN, bO, ab, K, f int32
	var bP, aE, aF, aG, ac, ad, bQ, aH, bR, bS, ae, bT, af, aI, bU, bV int32
	var aJ, aK, aL, L, c, aM, aN, bW, q, bX, bY, bZ, b0, b1, r, b2 int32
	var b3, b4, b5, b6, N, aO, aP, aQ, aR, b7, b8, b9, ca, cb, cc, cd int32
	var O, ce, cf, aS, aT, aU, ag, cg, ch, s, t, u, P, ci, aV, Q int32
	var cj, aW, ck, cl, v, cm, aX, l, aY, cn, aZ, R, co, cp, a0, cq int32
	var n, cr, ah, cs, a1, ct, cu, ai, cv, cw, a2, cx, aj, ak, al, am int32
	var cy, cz, cA, cB, cC, cD, w, cE, cF, cG, a3, a4, cH, S, cI, cJ int32
	var cK, g, cL, cM, T, cN, cO, cP, cQ, cR, cS, a5, cT, cU, x, y int32
	var cV, cW, cX, cY, cZ, c0, c1, an, c2, a6, c3, a7, a8, c4, c5, ao int32
	var c6, U, c7, c8, ap, c9, da, a9, db, ba, dc, bb, bc, bd, dd, de int32
	var df, dg, dh, di, be, dj, dk, dl, aq, dm, bf, dn, bg, bh, do, z int32
	var bi, dp, dq, A, bj, bk, dr, ds, B, bl, C, V, ar, W, as, at int32
	var X, au, Y, bm, D, av, h, bn, bo, dt, du, dv, E, aw, bp, ax int32
	var ay, bq, br, dw, bs, dx, dy, az, dz, dA, dB, Z, bt, aA, bu, dC int32
	var dD, aB, dE, dF, dG, F, G, H, I, J, dH, dI, dJ, dK, dL, dM int32
	var o, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	p = 0
	bv = m.G1
	if bv == 2 {
		goto h
	}
	d = l0
	e = l1
	aC = p
	aa = p
	aD = p
	j = p
i:
	bG = m.G1
	if bG == 2 {
		goto j
	}
	k = p
k:
	bN = m.G1
	if bN == 0 {
		goto l
	}
	K = aC
	f = aD
m:
	bP = m.G1
	if bP == 0 {
		goto n
	}
	ad = K
o:
	bQ = m.G1
	aH = 0
	if base.B2i32(bQ == aH)|base.B2i32(k == aH) != 0 {
		goto p
	}
	ae = e
q:
	bT = m.G1
	if bT == 0 {
		goto r
	}
s:
	af = ae
	aI = ad
t:
	bU = m.G1
	bV = m.G1
	if bV != 0 {
		goto u
	}
	aJ = 12
	aK = *(*int32)(unsafe.Add(a, uint32(af+aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(d+aJ)))
	L = aK
	c = aL
	aM = base.B2i32(aK != aL)
v:
	if aM != 0 {
		goto w
	}
	aN = 1
x:
	if aN != 0 {
		goto y
	}
	aA = L
	bu = j
z:
	dC = m.G1
	if dC == 0 {
		goto A
	}
	aB = d
B:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(k == 4) != 0 {
		goto C
	}
D:
	dG = m.G1
	if dG == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = bA
	e = bF
	aC = bB
	aa = bC
	aD = bD
	j = bE
	goto i
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = J
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = I
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 24
	m.StepsLeft = b
	return 0
j:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	k = bM
	goto k
l:
	bO = m.G0
	ab = bO - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = e
	K = base.B2i32(e == 0)
	f = ab
	goto m
n:
	if K != 0 {
		ac = K
		goto d
	}
	aE = e & 3
	if aE != 0 {
		ac = aE
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = base.B2i32(aF&31 == 5)
	if aF&31 == 5 {
		af = e
		aI = aG
		goto t
	}
	ac = aG
d:
	ad = ac
	goto o
p:
	m.StepsLeft = b - 1
	bR = Fn6063(m, e, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		F = d
		G = e
		H = ad
		I = j
		J = 0
		goto a
	}
	ae = bR
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ae
	goto s
u:
	L = af
	c = aI
	aM = aa
	goto v
w:
	aN = bU
	goto x
y:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(k == 1) != 0 {
		goto F
	}
	S = L
G:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(k == 2) != 0 {
		goto H
	}
	g = j
I:
	cL = m.G1
	if cL == 0 {
		goto J
	}
	T = S
K:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(k == 3) != 0 {
		goto L
	}
	bf = T
M:
	dn = m.G1
	if dn == 0 {
		goto N
	}
	aA = bf
	bu = g
	goto z
F:
	q = 0
	bX = m.G1
	if bX == 2 {
		goto O
	}
	N = c
	aO = q
	aP = q
	aQ = q
	aR = q
P:
	b7 = m.G1
	if b7 == 2 {
		goto Q
	}
	O = q
R:
	ce = m.G1
	if ce == 0 {
		goto S
	}
	s = aO
	t = aP
	u = aQ
	P = aR
T:
	ci = m.G1
	if ci == 0 {
		goto U
	}
	Q = N
V:
	cj = m.G1
	aW = 0
	if base.B2i32(cj == aW)|base.B2i32(O == aW) != 0 {
		goto W
	}
	v = s
X:
	cm = m.G1
	if cm == 0 {
		goto Y
	}
	l = Q
	aY = v
Z:
	cn = m.G1
	if cn == 0 {
		goto aa
	}
	R = aY
ab:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(O == 1) != 0 {
		goto ac
	}
	n = R
ad:
	cr = m.G1
	if cr == 0 {
		goto ae
	}
	ah = t
af:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(O == 2) != 0 {
		goto ag
	}
	ai = l
ah:
	cv = m.G1
	if cv == 0 {
		goto ai
	}
aj:
	a2 = n
ak:
	cx = m.G1
	if cx == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a4 = 1
	cH = m.G1
	if cH == a4 {
		F = d
		G = L
		H = c
		I = j
		J = a4
		goto a
	}
	S = a3
	goto G
O:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 20
	b1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	N = b2
	aO = b6
	aP = b3
	aQ = b4
	aR = b5
	goto P
b:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = am
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aj
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = P
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	a3 = 0
	goto e
Q:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	O = cd
	goto R
S:
	cf = m.G0
	aS = cf - 16
	m.G0 = aS
	aT = N + 17
	aU = 24
	if uint32(aU) < uint32(aT) {
		goto am
	}
	ag = aU
an:
	m.StepsLeft = b - 1
	cg = Fn4548(m, ag)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, _consts[5]))
	s = base.B2i32(cg == 0)
	t = ag
	u = aS
	P = ch
	goto T
am:
	ag = aT
	goto an
U:
	if s != 0 {
		l = N
		aY = s
		goto Z
	}
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aV
	Q = aV
	goto V
W:
	m.StepsLeft = b - 1
	ck = Fn4431(m, Q, P, 5, t)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		aj = Q
		ak = s
		al = t
		am = 0
		goto b
	}
	v = ck
	goto X
Y:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(v+16))) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(v+12))) = aX
	a2 = v
	goto ak
aa:
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aZ
	R = aZ
	goto ab
ac:
	m.StepsLeft = b - 1
	cp = Fn4431(m, R, P, 8197, 24)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cq = m.G1
	if cq == a0 {
		aj = l
		ak = R
		al = t
		am = a0
		goto b
	}
	n = cp
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(n+20))) = l
	*(*int64)(unsafe.Add(a, uint32(n+12))) = 0
	ah = n + 16
	goto af
ag:
	a1 = 1
	m.StepsLeft = b - 1
	ct = Fn4586(m, l, a1)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == a1 {
		aj = l
		ak = n
		al = ah
		am = 2
		goto b
	}
	ai = ct
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(cw)
	goto aj
al:
	m.G0 = u + 16
	a3 = a2
	goto e
H:
	m.StepsLeft = b - 1
	cJ = Fn7497(m, S, c)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		F = d
		G = S
		H = c
		I = j
		J = 2
		goto a
	}
	g = cJ
	goto I
J:
	cM = *(*int32)(unsafe.Add(a, _consts[37]))
	T = cM
	goto K
L:
	cO = m.G1
	if cO == 2 {
		goto ao
	}
	x = g
	y = T
ap:
	cV = m.G1
	if cV == 2 {
		goto aq
	}
	an = 0
ar:
	c2 = m.G1
	if y != 0 {
		goto as
	}
	a6 = 1
at:
	if a6 != 0 {
		goto au
	}
	U = x
av:
	c7 = m.G1
	if c7 == 0 {
		goto aw
	}
	ap = y
ax:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(an == 1) != 0 {
		goto ay
	}
	ba = U
az:
	dc = m.G1
	if dc == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dm = m.G1
	if dm == 1 {
		F = d
		G = T
		H = c
		I = g
		J = 3
		goto a
	}
	bf = aq
	goto M
ao:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 8
	cS = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(a5)))
	cU = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	x = cT
	y = cU
	goto ap
f:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bd
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bb
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bc
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	aq = 0
	goto c
aq:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	an = c1
	goto ar
as:
	a6 = c2
	goto at
au:
	c3 = m.G1
	a7 = 0
	if base.B2i32(c3 == a7)|base.B2i32(an == a7) != 0 {
		goto aB
	}
	ao = x
aC:
	c6 = m.G1
	if c6 == 0 {
		goto aD
	}
	U = ao
	goto av
aB:
	a8 = 0
	m.StepsLeft = b - 1
	c4 = Fn3566(m, x, a8)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		bb = x
		bc = y
		bd = a8
		goto f
	}
	ao = c4
	goto aC
aD:
	aq = ao
	goto c
aw:
	c8 = *(*int32)(unsafe.Add(a, uint32(y+68)))
	ap = c8 & 16777215
	goto ax
ay:
	m.StepsLeft = b - 1
	da = Fn3566(m, U, ap)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	db = m.G1
	if db == a9 {
		bb = U
		bc = ap
		bd = a9
		goto f
	}
	ba = da
	goto az
aA:
	aq = ba
	goto c
N:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bg & -3145729
	bh = g + 16
	if bg&8192 != 0 {
		goto aE
	}
	z = bh
aF:
	bi = d + 16
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dp&32 != 0 {
		goto aG
	}
	A = bi
aH:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = bj + 16
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+1)))
	if dr&32 != 0 {
		goto aI
	}
	B = bk
aJ:
	bl = 0
	if 32 <= c {
		goto aK
	}
	Y = bl
aL:
	bm = c & -8
	if Y < bm {
		goto aM
	}
	h = Y
aN:
	if c <= h {
		goto g
	}
	bn = 1
	bo = h + bn
	if (c-h)&bn != 0 {
		goto aO
	}
	E = h
aP:
	if bo == c {
		goto g
	}
	aw = A
	bp = c
	ax = B
	ay = z
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = E + ay
	br = E + ax
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	bs = E + aw
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	dy = dw ^ dx
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(dy)
	az = 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(br+az))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bs+az))))
	dB = dz ^ dA
	*(*uint8)(unsafe.Add(a, uint32(bq+az))) = uint8(dB)
	Z = 2
	bt = bp - Z
	if bt != E {
		aw = aw + Z
		bp = bt
		ax = ax + Z
		ay = ay + Z
		goto aQ
	}
g:
	m.G0 = f + 16
	m.StepsLeft = b
	return g
aE:
	do = *(*int32)(unsafe.Add(a, uint32(bh)))
	z = do
	goto aF
aG:
	dq = *(*int32)(unsafe.Add(a, uint32(bi)))
	A = dq
	goto aH
aI:
	ds = *(*int32)(unsafe.Add(a, uint32(bk)))
	B = ds
	goto aJ
aK:
	C = bl
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = C + B
	ar = 8
	dQ = *(*int64)(unsafe.Add(a, uint32(V+ar)))
	W = C + A
	dR = *(*int64)(unsafe.Add(a, uint32(W+ar)))
	as = 16
	dS = *(*int64)(unsafe.Add(a, uint32(V+as)))
	dT = *(*int64)(unsafe.Add(a, uint32(W+as)))
	at = 24
	dU = *(*int64)(unsafe.Add(a, uint32(V+at)))
	dV = *(*int64)(unsafe.Add(a, uint32(W+at)))
	X = C + z
	dW = *(*int64)(unsafe.Add(a, uint32(V)))
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(X))) = dW ^ dX
	*(*int64)(unsafe.Add(a, uint32(X+at))) = dU ^ dV
	*(*int64)(unsafe.Add(a, uint32(X+as))) = dS ^ dT
	*(*int64)(unsafe.Add(a, uint32(X+ar))) = dQ ^ dR
	au = C + 32
	if au < c&-32 {
		C = au
		goto aR
	}
	Y = au
	goto aL
aM:
	D = Y
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = *(*int64)(unsafe.Add(a, uint32(D+B)))
	dZ = *(*int64)(unsafe.Add(a, uint32(D+A)))
	*(*int64)(unsafe.Add(a, uint32(D+z))) = dY ^ dZ
	av = D + 8
	if av < bm {
		D = av
		goto aS
	}
	h = av
	goto aN
aO:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(h+A))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(h+B))))
	dv = dt ^ du
	*(*uint8)(unsafe.Add(a, uint32(h+z))) = uint8(dv)
	E = bo
	goto aP
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aA
	dD = *(*int32)(unsafe.Add(a, _consts[44]))
	aB = dD
	goto B
C:
	m.StepsLeft = b - 1
	Fn3962(m, aB, 16966875, f)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		F = aB
		G = aA
		H = c
		I = bu
		J = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, bV, bW, bX, bY, bZ, v, b0, b1, b2, b3, b4, b5, q, aU, aV int32
	var aW, p, e, b6, b7, b8, b9, ca, cb, cc, f, cd, ce, aX, cf, aY int32
	var aZ, R, c, am, cg, a0, an, ch, a1, ci, cj, S, ck, a2, a3, cl int32
	var cm, T, cn, D, d, co, a4, cp, cq, a5, cr, w, cs, a6, a7, a8 int32
	var ao, ct, ap, cu, cv, cw, cx, cy, aq, cz, cA, cB, E, a9, ba, cC int32
	var cD, cE, cF, cG, cH, cI, bb, cJ, bc, cK, U, V, cL, bd, ar, cM int32
	var cN, r, cO, as, be, cP, bf, bg, cQ, cR, cS, cT, cU, cV, at, cW int32
	var cX, cY, bh, cZ, au, c0, g, bi, c1, c2, W, c3, bj, F, X, c4 int32
	var bk, av, c5, bl, bm, Y, c6, bn, c7, c8, bo, Z, aw, c9, da, bp int32
	var x, db, dc, G, dd, bq, de, df, dg, s, dh, di, aa, ab, ax, ay int32
	var dj, dk, dl, dm, dn, do, dp, dq, H, dr, ds, dt, du, dv, dw, dx int32
	var br, dy, dz, bs, dA, dB, dC, dD, dE, dF, dG, bt, dH, dI, dJ, dK int32
	var dL, dM, az, h, I, dN, aA, dO, aB, bu, dP, dQ, J, dR, aC, bv int32
	var t, bw, u, K, aD, dS, dT, dU, L, dV, bx, ac, by, bz, bA, bB int32
	var aE, ad, aF, dW, ae, af, y, N, O, dX, dY, dZ, P, d0, ag, d1 int32
	var aG, d2, d3, d4, d5, d6, z, d7, d8, d9, ea, eb, ec, aH, aI, aJ int32
	var ah, bC, bD, ed, ee, ef, eg, eh, ei, ej, bE, ek, el, aK, bF, aL int32
	var aM, em, bG, en, eo, bH, ep, eq, er, es, et, eu, ev, A, ew, ex int32
	var ey, bI, ez, bJ, aN, aO, aP, aQ, aR, eA, aS, bK, ai, eB, bL, eC int32
	var eD, eE, eF, eG, bM, eH, eI, aj, bN, eJ, eK, eL, eM, eN, eO, eP int32
	var bO, eQ, eR, ak, eS, bP, aT, eT, eU, B, eV, bQ, eW, bR, eX, eY int32
	var eZ, e0, e1, e2, bS, e3, e4, e5, bT, e6, bU, al, e7, i, j, k int32
	var l, n, o, e8, e9, fa, fb, fc, fd, C, fe, ff, fg int32
	_ = di
	Q = 0
	bV = m.G1
	if bV == 2 {
		goto m
	}
	q = l0
	aU = l1
	aV = l2
	aW = Q
	p = Q
	e = Q
n:
	b6 = m.G1
	if b6 == 2 {
		goto o
	}
	f = Q
p:
	cd = m.G1
	if cd == 0 {
		goto q
	}
	R = aU
	c = aV
	am = aW
r:
	cg = m.G1
	if R != 0 {
		goto s
	}
	a0 = 1
t:
	an = 0
	ch = m.G1
	if base.B2i32(ch == an)|base.B2i32(f == an) != 0 {
		goto u
	}
	a1 = an
v:
	if a1 != 0 {
		goto w
	}
	S = am
x:
	ck = m.G1
	if ck == 0 {
		goto y
	}
	D = R
	d = S
z:
	co = m.G1
	if D != 0 {
		goto A
	}
	a4 = 1
B:
	if a4 != 0 {
		goto C
	}
	g = q
	bi = D
D:
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
	W = bi
F:
	c3 = m.G1
	if c3 == 0 {
		goto G
	}
	Y = W
H:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
	bo = g
J:
	Z = bo
	aw = Y
K:
	c9 = m.G1
	if c9 == 0 {
		goto L
	}
	x = Z
M:
	db = m.G1
	if db == 0 {
		goto N
	}
	G = aw
O:
	dd = m.G1
	if G != 0 {
		goto P
	}
	bq = 1
Q:
	if bq == 0 {
		az = x
		h = G
		I = p
		goto d
	}
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
	s = x
S:
	dh = m.G1
	if dh == 0 {
		goto T
	}
	ax = G
	ay = p
U:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
W:
	az = s
	h = ax
	I = ay
d:
	dN = m.G1
	if dN == 0 {
		goto X
	}
	bv = az
	t = d
	bw = I
Y:
	u = bv
	K = bw
	aD = e
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
	L = aD
ab:
	dV = m.G1
	if dV == 0 {
		goto ac
	}
	bz = u
	bA = K
	bB = L
ad:
	aE = bz
	ad = bA
	aF = bB
ae:
	dW = m.G1
	if dW == 0 {
		goto af
	}
	ae = aE
	af = h
	y = t
	N = ad
	O = aF
e:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 7) != 0 {
		goto ag
	}
	P = ae
ah:
	d0 = m.G1
	if d0 == 0 {
		goto ai
	}
	ag = af
aj:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
	bJ = P
al:
	aN = bJ
	aO = ag
	aP = y
	aQ = N
	aR = O
f:
	eA = m.G1
	if eA == 0 {
		goto am
	}
	ai = aN
an:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(f == 9) != 0 {
		goto ao
	}
	bU = ai
ap:
	al = bU
c:
	e7 = m.G1
	if e7 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 24
	bZ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)))
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	q = b0
	aU = b5
	aV = b1
	aW = b2
	p = b3
	e = b4
	goto n
a:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = o
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 24
	m.StepsLeft = b
	return 0
o:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	f = cc
	goto p
q:
	ce = m.G0
	aX = ce - 32
	m.G0 = aX
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	aY = 127
	aZ = int32(uint32(cf)>>22) & aY
	R = base.B2i32(aZ != aY)
	c = aX
	am = aZ
	goto r
s:
	a0 = cg
	goto t
u:
	a1 = a0
	goto v
w:
	m.StepsLeft = b - 1
	ci = Fn3537(m, q)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		i = q
		j = R
		k = am
		l = p
		n = e
		o = 0
		goto a
	}
	S = ci
	goto x
y:
	a2 = 0
	if S < a2 {
		T = a2
		goto g
	}
	a3 = S & 16777215
	cl = *(*int32)(unsafe.Add(a, _consts[35]))
	if cl <= a3 {
		T = 0
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(a3<<4)+uint32(_consts[36])))
	T = cm
g:
	cn = *(*int32)(unsafe.Add(a, uint32(T+72)))
	D = cn & 1
	d = T
	goto z
A:
	a4 = co
	goto B
C:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 1) != 0 {
		goto ar
	}
	w = q
as:
	cs = m.G1
	if cs == 0 {
		goto at
	}
	ao = D
au:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 2) != 0 {
		goto av
	}
	au = w
aw:
	c0 = m.G1
	if c0 == 0 {
		al = au
		goto c
	}
	g = au
	bi = ao
	goto D
ar:
	m.StepsLeft = b - 1
	cq = Fn7570(m, q, 0)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cr = m.G1
	if cr == a5 {
		i = q
		j = D
		k = d
		l = p
		n = e
		o = a5
		goto a
	}
	w = cq
	goto as
at:
	a6 = 0
	a7 = base.B2i32(w+1073741824 < a6)
	if a7 != a6 {
		ao = a7
		goto au
	}
	a8 = 1
	al = w<<(uint(a8)%32) | a8
	goto c
av:
	ap = 0
	cu = m.G1
	if cu == 2 {
		goto ax
	}
	E = w
	a9 = ap
	ba = ap
ay:
	cC = m.G1
	if cC == 2 {
		goto az
	}
	bb = ap
aA:
	cJ = m.G1
	if cJ == 0 {
		goto aB
	}
	U = a9
	V = ba
aC:
	cL = m.G1
	bd = 0
	if base.B2i32(cL == bd)|base.B2i32(bb == bd) != 0 {
		goto aD
	}
	r = U
aE:
	cO = m.G1
	if cO == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cZ = m.G1
	if cZ == 1 {
		i = w
		j = ao
		k = d
		l = p
		n = e
		o = 2
		goto a
	}
	au = bh
	goto aw
ax:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 12
	cy = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(aq)))
	cA = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	E = cz
	a9 = cA
	ba = cB
	goto ay
aG:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(at))) = E
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = V
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 12
	bh = 0
	goto h
az:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	bb = cI
	goto aA
aB:
	bc = E >> 31
	cK = *(*int32)(unsafe.Add(a, _consts[26]))
	U = cK
	V = bc ^ E - bc
	goto aC
aD:
	ar = 1
	m.StepsLeft = b - 1
	cM = Fn3221(m, U, ar, ar)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == ar {
		goto aG
	}
	r = cM
	goto aE
aF:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if as&16384 != 0 {
		goto aH
	}
	cP = *(*int32)(unsafe.Add(a, uint32(r+16)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = V
	bf = as
	bg = 1
aI:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = bg
	if E < 0 {
		goto aJ
	}
aK:
	bh = r
	goto h
aH:
	be = as&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(r))) = be
	bf = be
	bg = V
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(r))) = bf & -8193
	goto aK
E:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	W = base.B2i32(c2&18432 == 2048)
	goto F
G:
	if W != 0 {
		Z = g
		aw = W
		goto K
	}
	if g == 0 {
		goto i
	}
	if g&3 != 0 {
		goto i
	}
	F = g + 4
b:
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if X == 0 {
		goto aL
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if c4&8220 != 0 {
		goto aM
	}
	bl = X
aN:
	bm = bl
aO:
	Y = bm
	goto H
i:
	switch g {
	case 0:
		F = 18731348
		goto b
	default:
	case 2:
		goto aP
	case 6:
		goto aQ
	}
	if g&1 != 0 {
		goto aR
	}
	bj = 18732892
aS:
	F = bj
	goto b
aQ:
	F = 18731344
	goto b
aP:
	F = 18731340
	goto b
aR:
	bj = 18731276
	goto aS
aL:
	bm = 0
	goto aO
aM:
	bk = X
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(bk+20)))
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if c5&8220 != 0 {
		bk = av
		goto aT
	}
	bl = av
	goto aN
I:
	bn = 1
	m.StepsLeft = b - 1
	c7 = Fn7501(m, Y, g, bn)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == bn {
		i = g
		j = Y
		k = d
		l = p
		n = e
		o = 3
		goto a
	}
	bo = c7
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Z
	if d == 0 {
		goto aU
	}
	da = *(*int32)(unsafe.Add(a, uint32(d+68)))
	bp = da & 16777215
aV:
	x = base.B2i32(bp == 1)
	goto M
aU:
	bp = 0
	goto aV
N:
	if x != 0 {
		dc = *(*int32)(unsafe.Add(a, _consts[83]))
		G = dc
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	ae = x
	af = aw
	y = d
	N = p
	O = e
	goto e
P:
	bq = dd
	goto Q
R:
	m.StepsLeft = b - 1
	df = Fn7833(m, d)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		i = x
		j = G
		k = d
		l = p
		n = e
		o = 4
		goto a
	}
	s = df
	goto S
T:
	di = 18732912
	aa = *(*int32)(unsafe.Add(a, _consts[83]))
	if aa != 0 {
		goto aW
	}
	ab = s
aX:
	*(*int32)(unsafe.Add(a, _consts[83])) = ab
	if aa == 0 {
		goto aY
	}
	ax = aa
	ay = ab
	goto U
aW:
	ab = aa
	goto aX
aY:
	az = s
	h = s
	I = ab
	goto d
V:
	dk = m.G1
	if dk == 2 {
		goto aZ
	}
	H = s
a0:
	dr = m.G1
	if dr == 2 {
		goto a1
	}
	br = 0
a2:
	dy = m.G1
	if dy|H != 0 {
		goto a3
	}
j:
	dM = m.G1
	if dM == 1 {
		i = s
		j = ax
		k = d
		l = ay
		n = e
		o = 5
		goto a
	}
	goto W
aZ:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	H = dq
	goto a0
a4:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + bt
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = H
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + bt
	goto j
a1:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	br = dx
	goto a2
a3:
	dz = m.G1
	bs = 0
	if base.B2i32(dz == bs)|base.B2i32(br == bs) != 0 {
		goto a5
	}
a6:
	dB = m.G1
	if dB == 0 {
		goto a7
	}
a8:
	goto j
a5:
	m.StepsLeft = b - 1
	Fn7028(m, H)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		goto a4
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn9834(m, H)
	a = m.M
	b = m.StepsLeft
	goto a8
X:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	dO = base.B2i32(h == aA)
	if h == aA {
		ae = dO
		af = h
		y = d
		N = I
		O = e
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bu = aB + 16
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1)))
	if dP&32 != 0 {
		goto a9
	}
	J = bu
ba:
	dR = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	aC = dR + J
	if uint32(aC) <= uint32(J) {
		aN = J
		aO = h
		aP = aC
		aQ = I
		aR = e
		goto f
	}
	bv = J
	t = aC
	bw = 0
	goto Y
a9:
	dQ = *(*int32)(unsafe.Add(a, uint32(bu)))
	J = dQ
	goto ba
aa:
	m.StepsLeft = b - 1
	dT = Fn7104(m, h, u, t, u, 0)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		i = u
		j = h
		k = t
		l = K
		n = aD
		o = 6
		goto a
	}
	L = dT
	goto ab
ac:
	if L <= 0 {
		aE = u
		ad = K
		aF = L
		goto ae
	}
	bx = K + 1
	ac = u + L
	by = base.B2i32(uint32(ac) < uint32(t))
	if uint32(ac) < uint32(t) {
		u = ac
		K = bx
		aD = by
		goto Z
	}
	bz = ac
	bA = bx
	bB = by
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	aN = aE
	aO = h
	aP = t
	aQ = ad
	aR = aF
	goto f
ag:
	m.StepsLeft = b - 1
	dY = Fn7833(m, y)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		i = ae
		j = af
		k = y
		l = N
		n = O
		o = 7
		goto a
	}
	P = dY
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	ag = c + 16
	goto aj
ak:
	aG = 0
	d2 = m.G1
	if d2 == 2 {
		goto bb
	}
	aH = 4311
	aI = ag
	aJ = 4309
	ah = P
	bC = aG
	bD = aG
bc:
	ed = m.G1
	if ed == 2 {
		goto bd
	}
	bE = aG
be:
	ek = m.G1
	if ek == 0 {
		goto bf
	}
	aL = bC
	aM = bD
bg:
	em = m.G1
	bG = 0
	if base.B2i32(em == bG)|base.B2i32(bE == bG) != 0 {
		goto bh
	}
	bH = ah
bi:
	ep = m.G1
	if ep == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ez = m.G1
	if ez == 1 {
		i = P
		j = ag
		k = y
		l = N
		n = O
		o = 8
		goto a
	}
	bJ = bI
	goto al
bb:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 24
	d6 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(z)))
	d8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(z)+20))
	aH = d7
	aI = d8
	aJ = d9
	ah = ea
	bC = ec
	bD = eb
	goto bc
bk:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aH
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aL
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 24
	bI = 0
	goto k
bd:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	bE = ej
	goto be
bf:
	el = m.G0
	aK = el - 16
	m.G0 = aK
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bF
	aL = bF
	aM = aK
	goto bg
bh:
	m.StepsLeft = b - 1
	en = Fn4118(m, aL, aH, aI, aJ, ah)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		goto bk
	}
	bH = en
	goto bi
bj:
	m.G0 = aM + 16
	bI = bH
	goto k
am:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 28
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if !(uint32(aS) <= 1073741823) {
		ai = aS
		goto an
	}
	bK = 1
	al = aS<<(uint(bK)%32) | bK
	goto c
ao:
	bL = 0
	eC = m.G1
	if eC == 2 {
		goto bl
	}
	aj = ai
	bN = bL
bm:
	eJ = m.G1
	if eJ == 2 {
		goto bn
	}
	bO = bL
bo:
	eQ = m.G1
	if eQ == 0 {
		goto bp
	}
	ak = bN
bq:
	eS = m.G1
	bP = 0
	if base.B2i32(eS == bP)|base.B2i32(bO == bP) != 0 {
		goto br
	}
	B = ak
bs:
	eV = m.G1
	if eV == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e6 = m.G1
	if e6 == 1 {
		i = ai
		j = aO
		k = aP
		l = aQ
		n = aR
		o = 9
		goto a
	}
	bU = bT
	goto ap
bl:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 8
	eG = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(bM)))
	eI = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	aj = eH
	bN = eI
	goto bm
bu:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aj
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = ak
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 8
	bT = 0
	goto l
bn:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	bO = eP
	goto bo
bp:
	eR = *(*int32)(unsafe.Add(a, _consts[26]))
	ak = eR
	goto bq
br:
	aT = 1
	m.StepsLeft = b - 1
	eT = Fn3221(m, ak, aT, aT)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == aT {
		goto bu
	}
	B = eT
	goto bs
bt:
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if bQ&16384 != 0 {
		goto bv
	}
	eW = *(*int32)(unsafe.Add(a, uint32(B+16)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = aj
	bR = 1
bw:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = bR
	bT = B
	goto l
bv:
	*(*int32)(unsafe.Add(a, uint32(B))) = bQ&-16744449 | 32768
	bR = aj
	goto bw
aq:
	m.G0 = c + 32
	m.StepsLeft = b
	return al
}
func Fn7875(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, cn, co, cp, cq, cr, j, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var E, as, aU, O, o, aV, P, F, p, cB, cC, cD, cE, cF, cG, cH int32
	var n, cI, cJ, aW, cK, aX, at, aY, cL, cM, Q, k, cN, cO, au, aZ int32
	var cP, a0, cQ, cR, R, a1, a2, a3, cS, a4, a5, S, av, cT, a6, T int32
	var cU, cV, cW, cX, cY, z, cZ, c0, c1, c2, c3, c4, U, aw, ax, ay int32
	var az, a7, c5, c6, c7, c8, c9, da, db, a8, dc, dd, aA, de, a9, df int32
	var dg, ba, dh, di, dj, dk, dl, dm, dn, A, do, dp, dq, bb, dr, aB int32
	var ds, c, aC, bc, dt, bd, G, V, du, be, aD, dv, bf, bg, W, dw int32
	var bh, dx, dy, dz, dA, dB, dC, dD, g, dE, dF, dG, dH, dI, dJ, dK int32
	var aE, dL, bi, dM, bj, dN, X, dO, Y, dP, dQ, bk, bl, bm, Z, dR int32
	var bn, dS, dT, aa, aF, dU, bo, dV, dW, H, dX, dY, aG, dZ, bp, d0 int32
	var d1, bq, br, d2, d3, d4, d5, d6, bs, d7, d8, d9, ea, eb, bt, bu int32
	var ec, d, ed, bv, ee, aH, bw, ef, aI, I, J, K, eg, h, eh, ei int32
	var ej, aJ, ek, ab, el, bx, by, bz, ac, f, bA, L, bB, em, bC, en int32
	var bD, eo, ep, bE, ad, aK, bF, bG, eq, ae, er, bH, es, et, bI, af int32
	var aL, bJ, bK, eu, ag, aM, bL, bM, aN, ah, ev, ew, ex, aO, ey, bN int32
	var bO, bP, bQ, bR, ez, bS, bT, bU, N, e, bV, B, bW, eA, bX, eB int32
	var bY, eC, eD, bZ, ai, aP, b0, b1, eE, aj, eF, b2, eG, eH, b3, ak int32
	var aQ, b4, b5, eI, al, b6, b7, eJ, am, C, eK, b8, eL, eM, eN, eO int32
	var eP, b9, eQ, eR, an, ca, eS, eT, eU, eV, eW, eX, eY, cb, eZ, e0 int32
	var ao, ap, e1, cc, e2, e3, cd, e4, e5, e6, e7, e8, e9, fa, ce, fb int32
	var fc, fd, cf, fe, aq, ff, fg, fh, aR, fi, aS, cg, ch, ci, cj, ck int32
	var fj, fk, cl, fl, cm, ar, aT, fm, fn, fo, D, fp, q, r, s, t int32
	var u, v, w, x, y, fq, fr, fs, ft, fu, fv, l, fw, fx, fy int32
	i = 0
	cn = m.G1
	if cn == 2 {
		goto o
	}
	E = l0
	as = i
	aU = i
	O = i
	o = i
	aV = i
	P = i
	F = i
	p = i
p:
	cB = m.G1
	if cB == 2 {
		goto q
	}
	n = i
r:
	cI = m.G1
	if cI == 0 {
		goto s
	}
	Q = aU
	k = aV
t:
	cN = m.G1
	if cN == 0 {
		goto u
	}
	S = as
	av = Q
v:
	cT = m.G1
	a6 = 0
	if base.B2i32(cT == a6)|base.B2i32(n == a6) != 0 {
		goto w
	}
	aB = E
x:
	ds = m.G1
	if ds == 0 {
		D = aB
		goto b
	}
	c = aB
	aC = S
	bc = av
y:
	dt = m.G1
	if dt == 0 {
		goto z
	}
	W = bc
A:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(n == 1) != 0 {
		goto B
	}
	d = P
C:
	ed = m.G1
	if ed == 0 {
		goto D
	}
	I = aC
	J = W
	K = O
E:
	eg = m.G1
	if eg == 0 {
		goto F
	}
	h = F
G:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(n == 2) != 0 {
		goto H
	}
	aJ = J
I:
	ek = m.G1
	if ek != 0 {
		goto J
	}
	ab = base.B2i32(aJ == 0)
K:
	el = m.G1
	if el == 0 {
		goto L
	}
	by = I
	bz = K
	ac = p
M:
	f = by
	bA = ab
	L = bz
	bB = o
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = m.G1
	if em == 0 {
		goto O
	}
	aN = bA
	ah = bB
P:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(n == 3) != 0 {
		goto Q
	}
	aO = aN
R:
	ey = m.G1
	if ey == 0 {
		goto S
	}
	bN = f
	bO = aO
	bP = L
	bQ = ah
	bR = ac
T:
	ez = m.G1
	if ez == 0 {
		goto U
	}
	bT = bN
	bU = bP
	N = bR
V:
	e = bT
	bV = bO
	B = bU
	bW = bQ
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = m.G1
	if eA == 0 {
		goto X
	}
	am = bV
	C = bW
Y:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(n == 4) != 0 {
		goto Z
	}
	aq = am
aa:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(n == 5) != 0 {
		goto ab
	}
	aR = aq
ac:
	fi = m.G1
	if fi == 0 {
		goto ad
	}
	aS = e
	cg = aR
	ch = B
	ci = C
	cj = h
	ck = N
ae:
	fj = m.G1
	if fj == 0 {
		goto af
	}
	ar = c
	aT = ch
ag:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(n == 6) != 0 {
		goto ah
	}
ai:
	fo = m.G1
	if fo == 0 {
		goto aj
	}
	D = ar
b:
	fp = m.G1
	if fp == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 36
	cr = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(j)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	E = cs
	as = ct
	aU = cA
	O = cu
	o = cv
	aV = cw
	P = cx
	F = cy
	p = cz
	goto p
a:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = y
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = x
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 36
	m.StepsLeft = b
	return 0
q:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	n = cH
	goto r
s:
	cJ = m.G0
	aW = cJ - 32
	m.G0 = aW
	cK = m.G0
	aX = 16
	at = cK - aX
	m.G0 = at
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = aY
	cL = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	m.StepsLeft = b - 1
	cM = Fn8557(m, cL)
	a = m.M
	b = m.StepsLeft
	m.G0 = at + aX
	Q = base.B2i32(cM != 0)
	k = aW
	goto t
u:
	if Q != 0 {
		c = E
		aC = as
		bc = Q
		goto y
	}
	cO = m.G0
	au = cO - 16
	m.G0 = au
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = aZ
	cP = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	m.StepsLeft = b - 1
	a0 = Fn8574(m, cP)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto al
	}
	R = 0
am:
	m.G0 = au + 16
	a1 = 0
	a2 = base.B2i32(R&1 == a1)
	if a2 == a1 {
		goto an
	}
	m.StepsLeft = b - 1
	cS = Fn7914(m, R)
	a = m.M
	b = m.StepsLeft
	a4 = a2
	a5 = cS
ao:
	S = a5
	av = a4
	goto v
al:
	cQ = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+32)))
	R = cR
	goto am
an:
	a3 = R << 8
	a4 = a3
	a5 = a3 | 14
	goto ao
w:
	T = 0
	cU = m.G1
	if cU == 2 {
		goto ap
	}
	U = E
	aw = S
	ax = T
	ay = T
	az = 4353
	a7 = T
aq:
	c5 = m.G1
	if c5 == 2 {
		goto ar
	}
	a8 = T
as:
	dc = m.G1
	if dc == 0 {
		goto at
	}
	aA = a7
au:
	de = m.G1
	a9 = 0
	if base.B2i32(de == a9)|base.B2i32(a8 == a9) != 0 {
		goto av
	}
	ba = U
aw:
	dh = m.G1
	if dh == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dr = m.G1
	if dr == 1 {
		q = E
		r = S
		s = av
		t = O
		u = o
		v = P
		w = F
		x = p
		y = 0
		goto a
	}
	aB = bb
	goto x
ap:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 24
	cY = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)))
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	U = cZ
	aw = c0
	ax = c1
	ay = c2
	az = c3
	a7 = c4
	goto aq
ay:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(A))) = U
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aA
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 24
	bb = 0
	goto j
ar:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	a8 = db
	goto as
at:
	m.StepsLeft = b - 1
	dd = Fn4113(m)
	a = m.M
	b = m.StepsLeft
	aA = dd
	goto au
av:
	m.StepsLeft = b - 1
	df = Fn3812(m, U, aw, ax, ay, az, aA)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto ay
	}
	ba = df
	goto aw
ax:
	bb = ba
	goto j
z:
	if c == 0 {
		goto k
	}
	if c&3 != 0 {
		goto k
	}
	G = c + 4
c:
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if V == 0 {
		goto az
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if du&8220 != 0 {
		goto aA
	}
	bf = V
aB:
	bg = bf
aC:
	W = bg
	goto A
k:
	switch c {
	case 0:
		G = 18731348
		goto c
	default:
	case 2:
		goto aD
	case 6:
		goto aE
	}
	if c&1 != 0 {
		goto aF
	}
	bd = 18732892
aG:
	G = bd
	goto c
aE:
	G = 18731344
	goto c
aD:
	G = 18731340
	goto c
aF:
	bd = 18731276
	goto aG
az:
	bg = 0
	goto aC
aA:
	be = V
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(be+20)))
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if dv&8220 != 0 {
		be = aD
		goto aH
	}
	bf = aD
	goto aB
B:
	bh = 0
	dx = m.G1
	if dx == 2 {
		goto aI
	}
	g = W
aJ:
	dE = m.G1
	if dE == 2 {
		goto aK
	}
	aE = bh
aL:
	dL = m.G1
	if dL != 0 {
		goto aM
	}
	bi = base.B2i32(g == 0)
aN:
	dM = m.G1
	if dM == 0 {
		goto aO
	}
aP:
	dU = m.G1
	bo = 0
	if base.B2i32(dU == bo)|base.B2i32(aE == bo) != 0 {
		goto aQ
	}
aR:
	dW = m.G1
	if dW == 0 {
		goto aS
	}
	H = g
d:
	dX = m.G1
	if dX == 0 {
		goto aT
	}
	aG = H
aU:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aE == 1) != 0 {
		goto aV
	}
aW:
	d1 = m.G1
	if d1 == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bu = 1
	ec = m.G1
	if ec == bu {
		q = c
		r = aC
		s = W
		t = O
		u = o
		v = P
		w = F
		x = p
		y = bu
		goto a
	}
	d = bt
	goto C
aI:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	g = dD
	goto aJ
m:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = br
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bs = 4
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + bs
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = bq
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + bs
	bt = 0
	goto l
aK:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aE = dK
	goto aL
aM:
	bi = bh
	goto aN
aO:
	if bi != 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if bj&31 != 2 {
		goto e
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(g+94))))
	if dN&32 == 0 {
		goto aY
	}
	bk = g
	bl = bj
aZ:
	if bl&65536 != 0 {
		goto a0
	}
	bm = 96
a1:
	Z = *(*int32)(unsafe.Add(a, uint32(bm+bk)))
	dR = base.B2i32(Z == 2)
	if Z == 2 {
		H = dR
		goto d
	}
	bn = Z + 20
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if dS&1 == 0 {
		goto a2
	}
	aa = bn
a3:
	if aa == 0 {
		H = aa
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aF == 2 {
		H = aF
		goto d
	}
	bt = aF
	goto l
e:
	goto aP
aY:
	X = g
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = *(*int32)(unsafe.Add(a, uint32(X)))
	if dO&8223 != 8194 {
		H = X
		goto d
	}
	m.StepsLeft = b - 1
	Y = Fn6025(m, X)
	a = m.M
	b = m.StepsLeft
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(Y+94))))
	if dP&32 == 0 {
		X = Y
		goto a4
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	bk = Y
	bl = dQ
	goto aZ
a0:
	bm = 104
	goto a1
a2:
	dT = *(*int32)(unsafe.Add(a, uint32(bn)))
	aa = dT
	goto a3
aQ:
	m.StepsLeft = b - 1
	Fn3965(m, g, 2)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		bq = g
		br = 0
		goto m
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	dY = *(*int32)(unsafe.Add(a, _consts[80]))
	aG = dY
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn3962(m, aG, 16797000, 0)
	a = m.M
	b = m.StepsLeft
	bp = 1
	d0 = m.G1
	if d0 == bp {
		bq = aG
		br = bp
		goto m
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if bv&1040384 != 0 {
		goto a5
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aH = ee
a6:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if bw&8192 != 0 {
		goto a7
	}
	ef = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aI = ef
a8:
	I = aI
	J = base.B2i32(aH != aI)
	K = aH
	goto E
a5:
	aH = int32(uint32(bv)>>13) & 127
	goto a6
a7:
	aI = int32(uint32(bw)>>15) & 127
	goto a8
F:
	if J != 0 {
		aS = I
		cg = J
		ch = K
		ci = o
		cj = F
		ck = p
		goto ae
	}
	h = c + 16
	goto G
H:
	m.StepsLeft = b - 1
	ei = Fn6396(m)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		q = c
		r = I
		s = J
		t = K
		u = o
		v = d
		w = h
		x = p
		y = 2
		goto a
	}
	aJ = ei
	goto I
J:
	ab = aJ
	goto K
L:
	if ab != 0 {
		bN = I
		bO = ab
		bP = K
		bQ = o
		bR = p
		goto T
	}
	bx = 0
	by = bx
	bz = bx
	ac = c + 20
	goto M
O:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if bC&1040384 == 0 {
		goto a9
	}
	if uint32(int32(uint32(bC)>>13)&127) <= uint32(f) {
		D = c
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if bH&8192 != 0 {
		goto ba
	}
	es = *(*int32)(unsafe.Add(a, uint32(d+20)))
	et = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bI = es
	af = et
bb:
	aL = 2
	if af == 0 {
		ag = aL
		goto f
	}
	if f < 0 {
		goto bc
	}
	if af <= f {
		ag = aL
		goto f
	}
	bK = f
bd:
	eu = *(*int32)(unsafe.Add(a, uint32(bI+bK<<2)))
	ag = eu
f:
	aM = ag
	bL = h
be:
	bM = *(*int32)(unsafe.Add(a, uint32(bL+L)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	aN = bM
	ah = aM
	goto P
a9:
	en = *(*int32)(unsafe.Add(a, uint32(h)))
	if en <= f {
		D = c
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD&8192 != 0 {
		goto bf
	}
	eo = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ep = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bE = eo
	ad = ep
bg:
	aK = 2
	if ad == 0 {
		ae = aK
		goto g
	}
	if f < 0 {
		goto bh
	}
	if ad <= f {
		ae = aK
		goto g
	}
	bG = f
bi:
	eq = *(*int32)(unsafe.Add(a, uint32(bE+bG<<2)))
	ae = eq
g:
	er = *(*int32)(unsafe.Add(a, uint32(ac)))
	aM = ae
	bL = er
	goto be
bf:
	bE = d + 12
	ad = int32(uint32(bD)>>15) & 127
	goto bg
bh:
	bF = ad + f
	if 0 <= bF {
		bG = bF
		goto bi
	}
	ae = aK
	goto g
ba:
	bI = d + 12
	af = int32(uint32(bH)>>15) & 127
	goto bb
bc:
	bJ = af + f
	if 0 <= bJ {
		bK = bJ
		goto bd
	}
	ag = aL
	goto f
Q:
	m.StepsLeft = b - 1
	ew = Fn8748(m, 2, k)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		q = c
		r = f
		s = aN
		t = L
		u = ah
		v = d
		w = h
		x = ac
		y = 3
		goto a
	}
	aO = ew
	goto R
S:
	f = f + 1
	bA = aO
	L = L + 4
	bB = ah
	goto N
U:
	bS = 0
	bT = bS
	bU = bS
	N = c + 20
	goto V
X:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if bX&1040384 == 0 {
		goto bj
	}
	if uint32(int32(uint32(bX)>>13)&127) <= uint32(e) {
		D = c
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b2&8192 != 0 {
		goto bk
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d+20)))
	eH = *(*int32)(unsafe.Add(a, uint32(d+12)))
	b3 = eG
	ak = eH
bl:
	aQ = 2
	if ak == 0 {
		al = aQ
		goto h
	}
	if e < 0 {
		goto bm
	}
	if ak <= e {
		al = aQ
		goto h
	}
	b5 = e
bn:
	eI = *(*int32)(unsafe.Add(a, uint32(b3+b5<<2)))
	al = eI
h:
	b6 = al
	b7 = h
bo:
	eJ = *(*int32)(unsafe.Add(a, uint32(b7+B)))
	am = eJ
	C = b6
	goto Y
bj:
	eB = *(*int32)(unsafe.Add(a, uint32(h)))
	if eB <= e {
		D = c
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if bY&8192 != 0 {
		goto bp
	}
	eC = *(*int32)(unsafe.Add(a, uint32(d+20)))
	eD = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bZ = eC
	ai = eD
bq:
	aP = 2
	if ai == 0 {
		aj = aP
		goto i
	}
	if e < 0 {
		goto br
	}
	if ai <= e {
		aj = aP
		goto i
	}
	b1 = e
bs:
	eE = *(*int32)(unsafe.Add(a, uint32(bZ+b1<<2)))
	aj = eE
i:
	eF = *(*int32)(unsafe.Add(a, uint32(N)))
	b6 = aj
	b7 = eF
	goto bo
bp:
	bZ = d + 12
	ai = int32(uint32(bY)>>15) & 127
	goto bq
br:
	b0 = ai + e
	if 0 <= b0 {
		b1 = b0
		goto bs
	}
	aj = aP
	goto i
bk:
	b3 = d + 12
	ak = int32(uint32(b2)>>15) & 127
	goto bl
bm:
	b4 = ak + e
	if 0 <= b4 {
		b5 = b4
		goto bn
	}
	al = aQ
	goto h
Z:
	b8 = 0
	eL = m.G1
	if eL == 2 {
		goto bt
	}
	an = am
	ca = b8
bu:
	eS = m.G1
	if eS == 2 {
		goto bv
	}
	cb = b8
bw:
	eZ = m.G1
	if eZ == 0 {
		goto bx
	}
	ap = ca
by:
	e1 = m.G1
	cc = 0
	if base.B2i32(e1 == cc)|base.B2i32(cb == cc) != 0 {
		goto bz
	}
	cd = an
bA:
	e4 = m.G1
	if e4 == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fe = m.G1
	if fe == 1 {
		q = c
		r = e
		s = am
		t = B
		u = C
		v = d
		w = h
		x = N
		y = 4
		goto a
	}
	aq = cf
	goto aa
bt:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 8
	eP = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(b9)))
	eR = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	an = eQ
	ca = eR
	goto bu
bC:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = 0
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = an
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = ap
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 8
	cf = 0
	goto n
bv:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	cb = eY
	goto bw
bx:
	e0 = m.G0
	ao = e0 - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ao))) = C
	ap = ao
	goto by
bz:
	m.StepsLeft = b - 1
	e2 = Fn3034(m, 2, ap)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		goto bC
	}
	cd = e2
	goto bA
bB:
	m.G0 = ap + 16
	cf = cd
	goto n
ab:
	m.StepsLeft = b - 1
	fg = Fn8746(m, aq)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		q = c
		r = e
		s = aq
		t = B
		u = C
		v = d
		w = h
		x = N
		y = 5
		goto a
	}
	aR = fg
	goto ac
ad:
	e = e + 1
	bV = aR
	B = B + 4
	bW = C
	goto W
af:
	fk = *(*int32)(unsafe.Add(a, _consts[80]))
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if cl&1040384 != 0 {
		goto bD
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cm = fl
bE:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cm
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aS
	ar = k + 16
	aT = fk
	goto ag
bD:
	cm = int32(uint32(cl)>>13) & 127
	goto bE
ah:
	m.StepsLeft = b - 1
	Fn3962(m, aT, 16963308, ar)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		q = ar
		r = aS
		s = cg
		t = aT
		u = ci
		v = d
		w = cj
		x = ck
		y = 6
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.G0 = k + 32
	m.StepsLeft = b
	return D
}
func Fn8182(m *base.Module, l0 int64, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, bg, bh, bi, bj, bk, i, bl, bm, bn, bo, bp, bq, d, ay, az int32
	var J, A, B, br, bs, bt, bu, bv, bw, bx, g, by, bz, aA, V, b int32
	var bA, W, aB, bB, X, Y, bC, j, k, C, bD, bE, aC, aD, bF, bG int32
	var bH, bI, bJ, Z, bK, aE, bL, bM, bN, bO, bP, bQ, bR, aF, bS, aG int32
	var bT, K, bU, aH, aI, bV, bW, e, bX, aJ, aK, aL, bY, aM, bZ, b0 int32
	var b1, b2, b3, b4, b5, aa, b6, b7, b8, ab, b9, ac, ca, aN, cb, D int32
	var E, x, cc, aO, cd, ce, L, N, O, cf, cg, ch, ad, ae, af, ci int32
	var ag, cj, ck, cl, cm, cn, F, co, cp, cq, cr, cs, ah, ai, P, aP int32
	var aQ, ct, cu, cv, cw, cx, cy, cz, aR, cA, cB, aj, aS, cC, cD, cE int32
	var ak, al, cF, aT, cG, cH, aU, cI, cJ, cK, cL, cM, cN, cO, G, cP int32
	var cQ, cR, aV, cS, l, cT, Q, am, cU, cV, R, aW, cW, aX, cX, cY int32
	var an, aY, cZ, c0, aZ, y, S, ao, ap, c1, c2, c3, c4, a0, aq, ar int32
	var as, at, c5, c6, T, c7, c8, c9, a1, a2, a3, a4, a5, da, db, au int32
	var dc, dd, de, n, o, p, q, r, s, df, dg, dh, di, dj, dk, t int32
	var dl, dm, dn int32
	var do, f, a6, a7, U, H, dp, dq, u, a8, a9, h, ba, bb, I, bc int64
	var dr, ds, bd, av, aw, dt, be, z, ax, bf, v int64
	w = 0
	bg = m.G1
	if bg == 2 {
		goto f
	}
	f = l0
	d = l1
	ay = w
	az = w
	J = w
	A = w
	B = w
g:
	br = m.G1
	if br == 2 {
		goto h
	}
	g = w
i:
	by = m.G1
	if by == 0 {
		goto j
	}
	V = ay
	b = az
k:
	bA = m.G1
	if bA == 0 {
		goto l
	}
	H = f
	j = d
	k = V
	C = J
m:
	bD = m.G1
	if bD|C != 0 {
		goto n
	}
	bb = 1
	aN = C
	I = H<<(uint(bb)%64) | bb
o:
	cb = m.G1
	if cb == 0 {
		goto p
	}
	D = aN
	E = A
	x = B
q:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
s:
	ce = m.G1
	if ce == 0 {
		goto t
	}
	aw = I
	L = j
	N = D
	O = E
u:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
w:
	ch = m.G1
	if ch != 0 {
		goto x
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+56))
	be = dt
y:
	ad = L
	ae = N
	af = O
	z = be
z:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
	l = ae
B:
	cT = m.G1
	if cT == 0 {
		goto C
	}
	y = ad
	S = k
	ao = af
	ap = x
D:
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
F:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
b:
	c4 = m.G1
	if c4 == 0 {
		goto H
	}
	ax = z
	a0 = y
	aq = S
	ar = l
	as = ao
	at = ap
I:
	c5 = m.G1
	if c5 == 0 {
		goto J
	}
	T = a0
K:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
M:
	c9 = m.G1
	if c9 == 0 {
		goto N
	}
	bf = ax
	a1 = T
	a2 = aq
	a3 = ar
	a4 = as
	a5 = at
O:
	da = m.G1
	if da == 0 {
		goto P
	}
	au = a1
Q:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(g == 6) != 0 {
		goto R
	}
S:
	de = m.G1
	if de == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 32
	bk = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bk)))
	do = *(*int64)(unsafe.Add(a, uint32(i)))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	f = do
	d = bq
	ay = bl
	az = bm
	J = bn
	A = bo
	B = bp
	goto g
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = s
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int64)(unsafe.Add(a, uint32(t))) = v
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = r
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 32
	m.StepsLeft = c
	return 0
h:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	g = bx
	goto i
j:
	bz = m.G0
	aA = bz + -64
	m.G0 = aA
	V = base.B2i32(d < 1000000000)
	b = aA
	goto k
l:
	if V == 0 {
		goto U
	}
	if 0 <= d {
		U = f
		Y = d
		goto d
	}
	aB = -1
	bB = base.I32_div_u_s(d^aB, int32(1000000000))
	X = bB ^ aB
	a7 = base.I64_extend_i32_s(X)
	if f < int64(-9223372036854775807-1)-a7 {
		bf = f
		a1 = d
		a2 = X
		a3 = J
		a4 = A
		a5 = B
		goto O
	}
	U = f + a7
	Y = X*-1000000000 + d
d:
	bC = *(*int32)(unsafe.Add(a, _consts[84]))
	H = U
	j = Y
	k = bC
	C = base.B2i32(U - -4611686018427387904 < 0)
	goto m
U:
	W = base.I32_div_u_s(d, int32(1000000000))
	a6 = base.I64_extend_i32_u(W)
	if a6^9223372036854775807 < f {
		ax = f
		a0 = d
		aq = W
		ar = J
		as = A
		at = B
		goto I
	}
	U = f + a6
	Y = W*-1000000000 + d
	goto d
n:
	bE = m.G1
	aC = 0
	if base.B2i32(bE == aC)|base.B2i32(g == aC) != 0 {
		goto V
	}
	ac = C
W:
	ca = m.G1
	if ca != 0 {
		goto X
	}
	ba = base.I64_extend_i32_u(ac)
Y:
	aN = ac
	I = ba
	goto o
V:
	aD = 0
	bF = m.G1
	if bF == 2 {
		goto Z
	}
	u = H
	aE = aD
	a8 = 0
aa:
	bL = m.G1
	if bL == 2 {
		goto ab
	}
	aF = aD
ac:
	bS = m.G1
	if bS == 0 {
		goto ad
	}
	K = aE
	h = a8
ae:
	bU = m.G1
	aH = 0
	if base.B2i32(bU == aH)|base.B2i32(aF == aH) != 0 {
		goto af
	}
	e = K
ag:
	bX = m.G1
	if bX == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b9 = m.G1
	if b9 == 1 {
		v = H
		n = j
		o = k
		p = C
		q = A
		r = B
		s = 0
		goto a
	}
	ac = ab
	goto W
Z:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dp = *(*int64)(unsafe.Add(a, uint32(Z)))
	dq = *(*int64)(unsafe.Add(a, uint32(Z)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	u = dp
	aE = bK
	a8 = dq
	goto aa
ai:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = u
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(aa)+12)) = h
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 20
	ab = 0
	goto c
ab:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aF = bR
	goto ac
ad:
	if !(uint64(u+1073741824) <= 2147483647) {
		a9 = u >> 63
		bT = *(*int32)(unsafe.Add(a, _consts[26]))
		K = bT
		h = a9 ^ u - a9
		goto ae
	}
	aG = 1
	ab = base.I32_wrap_i64(u)<<(uint(aG)%32) | aG
	goto c
af:
	aI = 1
	m.StepsLeft = c - 1
	bV = Fn3221(m, K, 2, aI)
	a = m.M
	c = m.StepsLeft
	bW = m.G1
	if bW == aI {
		goto ai
	}
	e = bV
	goto ag
ah:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ&16384 != 0 {
		goto aj
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int64)(unsafe.Add(a, uint32(bY))) = h
	if 4294967296 <= uint64(h) {
		goto ak
	}
	aM = base.B2i32(base.I32_wrap_i64(h) != 0)
al:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aM
am:
	if u < 0 {
		goto an
	}
ao:
	ab = e
	goto c
aj:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = h
	if base.I32_wrap_i64(h) != 0 {
		goto ap
	}
	aK = 0
aq:
	if 4294967296 <= uint64(h) {
		goto ar
	}
	aL = aK
as:
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ&-16744449 | aL
	goto am
ap:
	aK = 32768
	goto aq
ar:
	aL = 65536
	goto as
ak:
	aM = 2
	goto al
an:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ & -8193
	goto ao
X:
	ba = H
	goto Y
p:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	bc = 2000000001
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	D = b + 40
	E = b + 32
	x = b + 24
	goto q
r:
	m.StepsLeft = c - 1
	Fn8180(m, D, E, x)
	a = m.M
	c = m.StepsLeft
	aO = 1
	cd = m.G1
	if cd == aO {
		v = I
		n = j
		o = k
		p = D
		q = E
		r = x
		s = aO
		goto a
	}
	goto s
t:
	if j != 0 {
		ds = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = ds
		bd = 1
		av = base.I64_extend_i32_s(j)<<(uint(bd)%64) | bd
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
		aw = av
		L = b + 56
		N = b + 16
		O = b + 8
		goto u
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+40))
	ad = j
	ae = D
	af = E
	z = dr
	goto z
v:
	m.StepsLeft = c - 1
	Fn8181(m, L, N, O)
	a = m.M
	c = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		v = aw
		n = L
		o = k
		p = N
		q = O
		r = x
		s = 2
		goto a
	}
	goto w
x:
	be = aw
	goto y
A:
	ag = 0
	cj = m.G1
	if cj == 2 {
		goto at
	}
	ah = k
	ai = 32
	P = 18079216
	aP = ag
	aQ = ag
au:
	ct = m.G1
	if ct == 2 {
		goto av
	}
	aR = ag
aw:
	cA = m.G1
	if cA == 0 {
		goto ax
	}
	ak = aP
	al = aQ
ay:
	cF = m.G1
	aT = 0
	if base.B2i32(cF == aT)|base.B2i32(aR == aT) != 0 {
		goto az
	}
	aU = P
aA:
	cI = m.G1
	if cI == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cS = m.G1
	if cS == 1 {
		v = z
		n = ad
		o = k
		p = ae
		q = af
		r = x
		s = 3
		goto a
	}
	l = aV
	goto B
at:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 20
	cn = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(F)))
	cp = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ah = co
	ai = cp
	P = cq
	aP = cs
	aQ = cr
	goto au
aC:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ah
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ak
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 20
	aV = 0
	goto e
av:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aR = cz
	goto aw
ax:
	cB = m.G0
	aj = cB - 16
	m.G0 = aj
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aS
	cC = *(*int32)(unsafe.Add(a, uint32(aS+28)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+12)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+328)))
	ak = cE
	al = aj
	goto ay
az:
	m.StepsLeft = c - 1
	cG = Fn4443(m, ak, ah, ai, P)
	a = m.M
	c = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto aC
	}
	aU = cG
	goto aA
aB:
	m.G0 = al + 16
	aV = aU
	goto e
C:
	Q = l + 20
	am = l + 16
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if cU&1 == 0 {
		goto aD
	}
	R = Q
aE:
	*(*int64)(unsafe.Add(a, uint32(R))) = 1
	*(*int32)(unsafe.Add(a, uint32(R+20))) = 2
	aW = R + 28
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	aX = cW&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(aX)
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if cX&1 == 0 {
		goto aF
	}
	an = Q
aG:
	*(*int64)(unsafe.Add(a, uint32(an))) = z
	aY = an + 28
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	c0 = cZ & 51199
	*(*uint16)(unsafe.Add(a, uint32(aY))) = uint16(c0)
	aZ = base.I32_wrap_i64(z)
	y = aZ
	S = aZ & 1
	ao = am
	ap = aX
	goto D
aD:
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = cV
	goto aE
aF:
	cY = *(*int32)(unsafe.Add(a, uint32(Q)))
	an = cY
	goto aG
E:
	if S != 0 {
		goto b
	}
	if y == 0 {
		goto b
	}
	if y&2 != 0 {
		goto b
	}
	goto F
G:
	m.StepsLeft = c - 1
	Fn4436(m, l, y)
	a = m.M
	c = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		v = z
		n = y
		o = S
		p = l
		q = ao
		r = ap
		s = 4
		goto a
	}
	goto b
H:
	m.G0 = b - -64
	m.StepsLeft = c
	return l
J:
	c6 = *(*int32)(unsafe.Add(a, _consts[2]))
	T = c6
	goto K
L:
	m.StepsLeft = c - 1
	Fn3962(m, T, 16883795, 0)
	a = m.M
	c = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		v = ax
		n = T
		o = aq
		p = ar
		q = as
		r = at
		s = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	db = *(*int32)(unsafe.Add(a, _consts[2]))
	au = db
	goto Q
R:
	m.StepsLeft = c - 1
	Fn3962(m, au, 16883795, 0)
	a = m.M
	c = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		v = bf
		n = au
		o = a2
		p = a3
		q = a4
		r = a5
		s = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8259(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, es, et, eu, ev, ew, Z, ex, ey, ez, eA, eB, bD, aj, O, al int32
	var P, eC, eD, eE, eF, eG, eH, eI, h, eJ, aA, eK, am, eL, eM, cz int32
	var aB, eN, eO, eP, eQ, eR, aC, eS, eT, eU, cA, cB, cC, eV, eW, eX int32
	var eY, eZ, e0, e1, bE, e2, e3, bF, cD, e4, aD, aE, bG, e5, cE, e6 int32
	var e7, Q, e8, bH, e9, fa, fb, cF, fc, fd, cG, cH, cI, fe, ff, fg int32
	var fh, fi, fj, aF, fk, fl, fm, cJ, fn, bI, fo, aG, fp, fq, aH, fr int32
	var fs, ft, fu, fv, aI, fw, fx, fy, cK, cL, cM, fz, fA, fB, fC, fD int32
	var fE, fF, bJ, fG, fH, bK, cN, fI, aJ, aK, bL, fJ, cO, fK, fL, R int32
	var fM, bM, fN, fO, fP, cP, fQ, fR, cQ, cR, cS, fS, fT, fU, fV, fW int32
	var fX, aL, fY, fZ, f0, cT, cU, f1, c, f2, aM, f3, f4, f5, f6, f7 int32
	var aN, f8, f9, ga, cV, cW, cX, gb, gc, gd, ge, gf, gg, gh, bN, gi int32
	var gj, bO, cY, gk, aO, aP, bP, gl, cZ, gm, gn, S, gp, bQ, gq, gr int32
	var gs, c0, gt, gu, c1, c2, c3, gv, gw, gx, gy, gz, gA, aQ, gB, gC int32
	var gD, c4, gE, E, gF, aR, gG, bR, c5, T, an, F, gH, gI, bS, gJ int32
	var gK, gL, gM, gN, bT, gO, gP, gQ, ao, c6, c7, gR, gS, gT, gU, gV int32
	var gW, gX, c8, gY, c9, gZ, aS, aT, g0, da, bU, g1, g2, aa, g3, bV int32
	var db, g4, dc, dd, g5, g6, g7, g8, g9, ha, bW, hb, hc, hd, de, he int32
	var bX, hf, aU, hg, ap, df, dg, aq, aV, aW, aX, hh, bY, hi, hj, hk int32
	var hl, hm, aY, hn, ho, hp, hq, i, U, dh, di, hr, hs, ht, hu, hv int32
	var hw, hx, ar, hy, hz, bZ, aZ, a0, hA, dj, dk, dl, b0, hB, dm, hC int32
	var hD, b1, hE, o, a1, hF, as, hG, hH, a2, hI, b2, hJ, hK, b3, hL int32
	var ab, hM, hN, hO, b4, hP, hQ, hR, dn, b5, hS, a3, a4, a5, a6, hT int32
	var hU, hV, hW, hX, hY, a7, hZ, h0, h1, do, h2, dp, e, ac, ad, ae int32
	var h3, h4, h5, h6, dq, dr, p, q, r, h7, ds, G, a8, h8, dt, du int32
	var dv, b6, h9, b7, ia, ib, ic, id, ie, a9, ig, ih, ii, ij, j, V int32
	var dw, dx, ik, il, im, in, io, ip, iq, at, ir, is, b8, ba, bb, it int32
	var dy, dz, dA, b9, iu, dB, iv, iw, ca, ix, s, bc, iy, au, iz, iA int32
	var bd, iB, cb, iC, iD, cc, iE, af, iF, iG, iH, cd, iI, iJ, iK, dC int32
	var ce, iL, be, bf, bg, bh, iM, iN, iO, iP, iQ, iR, bi, iS, iT, iU int32
	var dD, iV, f, iW, iX, dE, dF, iY, dG, dH, iZ, av, aw, bj, cf, i0 int32
	var i1, i2, i3, i4, i5, i6, i7, bk, i8, i9, ja, jb, jc, jd, je, jf int32
	var dI, dJ, jg, jh, dK, ji, jj, jk, jl, jm, jn, dL, jo, jp, jq, jr int32
	var js, dM, jt, cg, ju, ag, ax, jv, bl, jw, jx, jy, jz, jA, bm, jB int32
	var jC, jD, dN, dO, dP, jE, jF, jG, jH, jI, jJ, jK, ch, jL, jM, ci int32
	var dQ, jN, bn, bo, cj, jO, dR, jP, jQ, W, jR, ck, jS, jT, jU, dS int32
	var jV, jW, dT, dU, dV, jX, jY, jZ, j0, j1, j2, bp, j3, j4, j5, dW int32
	var j6, X, j7, cl, j8, j9, ka, kb, kc, bq, kd, ke, kf, kg, k, Y int32
	var dX, dY, kh, ki, kj, kk, kl, km, kn, ay, ko, kp, cm, br, bs, kq int32
	var dZ, d0, d1, cn, kr, d2, ks, kt, co, ku, t, bt, kv, az, kw, kx int32
	var bu, ky, cp, kz, kA, cq, kB, ah, kC, kD, kE, cr, kF, kG, kH, d3 int32
	var cs, kI, bv, bw, bx, by, kJ, kK, kL, kM, kN, kO, bz, kP, kQ, kR int32
	var d4, kS, l, kT, kU, kV, kW, d5, u, H, I, J, K, kX, d6, d7 int32
	var d8, d9, ea, kY, eb, kZ, k0, k1, k2, k3, k4, k5, ec, k6, k7, k8 int32
	var k9, la, lb, lc, ed, ld, le, ct, lf, ee, ef, lg, lh, li, lj, lk int32
	var ll, lm, eg, ln, lo, lp, lq, lr, ls, lt, v, w, x, y, z, A int32
	var lu, lv, lw, lx, ly, lz, ai, lA, lB, lC int32
	var eh, lD, ei, ej, ek, bA, el, cu, em, en, d, eo, n, L, ep, B int64
	var lE, bB, bC, lF, cv, eq, g, lG, cw, lH, cx, C, lI, cy, N, er float64
	var D float64
	ak = 0
	eh = 0
	es = m.G1
	if es == 2 {
		goto K
	}
	bD = l0
	aj = ak
	O = ak
	al = ak
	P = ak
	ei = eh
	bB = float64(0)
L:
	eC = m.G1
	if eC == 2 {
		goto M
	}
	h = ak
N:
	eJ = m.G1
	if eJ == 0 {
		goto O
	}
	aA = bD
	bA = ei
	el = eh
P:
	eK = m.G1
	if eK == 0 {
		goto Q
	}
	am = aA
	d = bA
	eo = el
R:
	eL = m.G1
	if eL == 0 {
		goto S
	}
	bC = bB
T:
	eM = m.G1
	cz = 0
	if base.B2i32(eM == cz)|base.B2i32(h == cz) != 0 {
		goto U
	}
	bI = am
V:
	fo = m.G1
	if fo == 0 {
		goto W
	}
	aG = bI
	eq = bC
X:
	fp = m.G1
	if fp != 0 {
		goto Y
	}
	g = base.F64_convert_i64_s(d)
Z:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(h == 1) != 0 {
		goto aa
	}
	c = al
ab:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(h == 2) != 0 {
		goto ac
	}
	E = aG
ad:
	gF = m.G1
	if gF != 0 {
		goto ae
	}
	aR = base.B2i32(E&c&1 == 0)
af:
	gG = m.G1
	if gG == 0 {
		goto ag
	}
	T = aR
	an = O
	F = P
ah:
	gH = m.G1
	if gH == 0 {
		goto ai
	}
aj:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(h == 3) != 0 {
		goto ak
	}
	bX = E
al:
	hf = m.G1
	if hf == 0 {
		e = bX
		ac = T
		ad = an
		ae = F
		goto r
	}
	aU = bX
s:
	hg = m.G1
	if hg == 0 {
		goto am
	}
	aq = aU
	aV = T
	aW = an
	aX = F
t:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(h == 4) != 0 {
		goto an
	}
	dp = aq
ao:
	e = dp
	ac = aV
	ad = aW
	ae = aX
r:
	h3 = m.G1
	if h3 == 0 {
		goto ap
	}
	dq = e
	dr = ac
	p = ad
	q = c
	r = ae
	n = d
	C = g
aq:
	h7 = m.G1
	if h7 == 0 {
		goto ar
	}
	G = dq
	a8 = dr
as:
	h8 = m.G1
	if h8 == 0 {
		goto at
	}
	b6 = a8
au:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(h == 5) != 0 {
		goto av
	}
	f = G
aw:
	iW = m.G1
	if iW == 0 {
		goto ax
	}
	bj = f
	cf = b6
ay:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(h == 6) != 0 {
		goto az
	}
	cg = bj
aA:
	ju = m.G1
	if ju == 0 {
		goto aB
	}
	ag = cg
	ax = cf
k:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(h == 7) != 0 {
		goto aC
	}
	X = ax
aD:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(h == 8) != 0 {
		goto aE
	}
	l = ag
aF:
	kT = m.G1
	if kT == 0 {
		goto aG
	}
	d5 = l
aH:
	u = d5
	H = X
	I = p
	J = q
	K = r
	L = n
	N = C
b:
	kX = m.G1
	if kX == 0 {
		goto aI
	}
	d6 = u
	d7 = H
	d8 = I
	d9 = J
	ea = K
	ep = L
	er = N
aJ:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(h == 9) != 0 {
		goto aK
	}
aL:
	lt = m.G1
	if lt == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 36
	ew = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(Z)))
	lD = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	lE = *(*float64)(unsafe.Add(a, uint32(Z)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	ez = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	eA = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	eB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bD = ex
	aj = eB
	O = ey
	al = ez
	P = eA
	ei = lD
	bB = lE
	goto L
a:
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = A
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 4
	lz = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = v
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = w
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(ai)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(ai)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(ai)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(ai)+32)) = z
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 36
	m.StepsLeft = b
	return 0
M:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	h = eI
	goto N
O:
	ej = *(*int64)(unsafe.Add(a, uint32(bD)))
	ek = ej & 1
	aA = base.B2i32(ek == 0)
	bA = ej
	el = ek
	goto P
Q:
	if aA != 0 {
		dq = aA
		dr = aj
		p = O
		q = al
		r = P
		n = bA
		C = bB
		goto aq
	}
	cu = bA >> 1
	em = 1000000000
	en = base.I64_div_s(cu, em)
	am = base.B2i32(en*em != cu)
	d = cu
	eo = en
	goto R
S:
	if am != 0 {
		aG = am
		eq = bB
		goto X
	}
	bC = base.F64_convert_i64_s(eo)
	goto T
U:
	aB = 0
	eN = m.G1
	if eN == 2 {
		goto aN
	}
	cv = bC
	cA = aB
	cB = aB
	cC = aB
aO:
	eV = m.G1
	if eV == 2 {
		goto aP
	}
	bE = aB
aQ:
	e2 = m.G1
	if e2 == 0 {
		goto aR
	}
	aD = cA
	aE = cB
	bG = cC
aS:
	e5 = m.G1
	cE = 0
	if base.B2i32(e5 == cE)|base.B2i32(bE == cE) != 0 {
		goto aT
	}
	Q = aD
aU:
	e8 = m.G1
	if e8 == 0 {
		goto aV
	}
	bH = aE
aW:
	e9 = m.G1
	if e9 == 0 {
		goto aX
	}
aY:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(bE == 1) != 0 {
		goto aZ
	}
c:
	fd = m.G1
	if fd == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fn = m.G1
	if fn == 1 {
		v = am
		w = aj
		x = O
		y = al
		z = P
		B = d
		D = bC
		A = 0
		goto a
	}
	bI = cJ
	goto V
aN:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 20
	eR = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eR)))
	lF = *(*float64)(unsafe.Add(a, uint32(aC)))
	eS = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	cv = lF
	cA = eU
	cB = eS
	cC = eT
	goto aO
v:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = cI
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*float64)(unsafe.Add(a, uint32(aF))) = cv
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = bG
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 20
	cJ = 0
	goto u
aP:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	bE = e1
	goto aQ
aR:
	e3 = m.G0
	bF = e3 - 16
	m.G0 = bF
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = cD
	e4 = *(*int32)(unsafe.Add(a, _consts[29]))
	aD = cD
	aE = e4
	bG = bF
	goto aS
aT:
	m.StepsLeft = b - 1
	e6 = Fn4431(m, aD, aE, 4, 20)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		cG = aD
		cH = aE
		cI = 0
		goto v
	}
	Q = e6
	goto aU
aV:
	*(*float64)(unsafe.Add(a, uint32(Q+12))) = cv
	bH = base.B2i32(Q == 0)
	goto aW
aX:
	if bH != 0 {
		goto c
	}
	if Q&3 != 0 {
		goto c
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if fa&8 != 0 {
		goto c
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn8400(m, Q)
	a = m.M
	b = m.StepsLeft
	cF = 1
	fc = m.G1
	if fc == cF {
		cG = Q
		cH = bH
		cI = cF
		goto v
	}
	goto c
a0:
	m.G0 = bG + 16
	cJ = Q
	goto u
W:
	m.StepsLeft = b
	return bI
Y:
	g = eq
	goto Z
aa:
	aH = 0
	fr = m.G1
	if fr == 2 {
		goto a1
	}
	cw = g
	cK = aH
	cL = aH
	cM = aH
a2:
	fz = m.G1
	if fz == 2 {
		goto a3
	}
	bJ = aH
a4:
	fG = m.G1
	if fG == 0 {
		goto a5
	}
	aJ = cK
	aK = cL
	bL = cM
a6:
	fJ = m.G1
	cO = 0
	if base.B2i32(fJ == cO)|base.B2i32(bJ == cO) != 0 {
		goto a7
	}
	R = aJ
a8:
	fM = m.G1
	if fM == 0 {
		goto a9
	}
	bM = aK
ba:
	fN = m.G1
	if fN == 0 {
		goto bb
	}
bc:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(bJ == 1) != 0 {
		goto bd
	}
d:
	fR = m.G1
	if fR == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cU = 1
	f1 = m.G1
	if f1 == cU {
		v = aG
		w = aj
		x = O
		y = al
		z = P
		B = d
		D = g
		A = cU
		goto a
	}
	c = cT
	goto ab
a1:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 20
	fv = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fv)))
	lG = *(*float64)(unsafe.Add(a, uint32(aI)))
	fw = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	cw = lG
	cK = fy
	cL = fw
	cM = fx
	goto a2
x:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = cS
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*float64)(unsafe.Add(a, uint32(aL))) = cw
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cR
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = bL
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 20
	cT = 0
	goto w
a3:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	bJ = fF
	goto a4
a5:
	fH = m.G0
	bK = fH - 16
	m.G0 = bK
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = cN
	fI = *(*int32)(unsafe.Add(a, _consts[29]))
	aJ = cN
	aK = fI
	bL = bK
	goto a6
a7:
	m.StepsLeft = b - 1
	fK = Fn4431(m, aJ, aK, 4, 20)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		cQ = aJ
		cR = aK
		cS = 0
		goto x
	}
	R = fK
	goto a8
a9:
	*(*float64)(unsafe.Add(a, uint32(R+12))) = cw
	bM = base.B2i32(R == 0)
	goto ba
bb:
	if bM != 0 {
		goto d
	}
	if R&3 != 0 {
		goto d
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if fO&8 != 0 {
		goto d
	}
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn8400(m, R)
	a = m.M
	b = m.StepsLeft
	cP = 1
	fQ = m.G1
	if fQ == cP {
		cQ = R
		cR = bM
		cS = cP
		goto x
	}
	goto d
be:
	m.G0 = bL + 16
	cT = R
	goto w
ac:
	aM = 0
	f3 = m.G1
	if f3 == 2 {
		goto bf
	}
	cx = float64(1e+09)
	cV = aM
	cW = aM
	cX = aM
bg:
	gb = m.G1
	if gb == 2 {
		goto bh
	}
	bN = aM
bi:
	gi = m.G1
	if gi == 0 {
		goto bj
	}
	aO = cV
	aP = cW
	bP = cX
bk:
	gl = m.G1
	cZ = 0
	if base.B2i32(gl == cZ)|base.B2i32(bN == cZ) != 0 {
		goto bl
	}
	S = aO
bm:
	gp = m.G1
	if gp == 0 {
		goto bn
	}
	bQ = aP
bo:
	gq = m.G1
	if gq == 0 {
		goto bp
	}
bq:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(bN == 1) != 0 {
		goto br
	}
e:
	gu = m.G1
	if gu == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	gE = m.G1
	if gE == 1 {
		v = aG
		w = aj
		x = O
		y = c
		z = P
		B = d
		D = g
		A = 2
		goto a
	}
	E = c4
	goto ad
bf:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 20
	f7 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(f7)))
	lH = *(*float64)(unsafe.Add(a, uint32(aN)))
	f8 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	cx = lH
	cV = ga
	cW = f8
	cX = f9
	goto bg
z:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = c3
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*float64)(unsafe.Add(a, uint32(aQ))) = cx
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = c2
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = bP
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 20
	c4 = 0
	goto y
bh:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	bN = gh
	goto bi
bj:
	gj = m.G0
	bO = gj - 16
	m.G0 = bO
	cY = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = cY
	gk = *(*int32)(unsafe.Add(a, _consts[29]))
	aO = cY
	aP = gk
	bP = bO
	goto bk
bl:
	m.StepsLeft = b - 1
	gm = Fn4431(m, aO, aP, 4, 20)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		c1 = aO
		c2 = aP
		c3 = 0
		goto z
	}
	S = gm
	goto bm
bn:
	*(*float64)(unsafe.Add(a, uint32(S+12))) = cx
	bQ = base.B2i32(S == 0)
	goto bo
bp:
	if bQ != 0 {
		goto e
	}
	if S&3 != 0 {
		goto e
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if gr&8 != 0 {
		goto e
	}
	goto bq
br:
	m.StepsLeft = b - 1
	Fn8400(m, S)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	gt = m.G1
	if gt == c0 {
		c1 = S
		c2 = bQ
		c3 = c0
		goto z
	}
	goto e
bs:
	m.G0 = bP + 16
	c4 = S
	goto y
ae:
	aR = aj
	goto af
ag:
	if aR != 0 {
		aq = E
		aV = aR
		aW = O
		aX = P
		goto t
	}
	bR = E >> 1
	if bR == 0 {
		d6 = E
		d7 = bR
		d8 = O
		d9 = c
		ea = P
		ep = d
		er = g
		goto aJ
	}
	c5 = c >> 1
	T = bR
	an = base.B2i32(c5 != -1073741824)
	F = c5
	goto ah
ai:
	if an != 0 {
		aU = E
		goto s
	}
	if T != -1 {
		aU = E
		goto s
	}
	goto aj
ak:
	bS = 0
	gJ = m.G1
	if gJ == 2 {
		goto bt
	}
	ao = 1073741824
	c6 = bS
	c7 = bS
bu:
	gR = m.G1
	if gR == 2 {
		goto bv
	}
	c8 = bS
bw:
	gY = m.G1
	if gY == 0 {
		goto bx
	}
	aS = c6
	aT = c7
by:
	g0 = m.G1
	da = 0
	if base.B2i32(g0 == da)|base.B2i32(c8 == da) != 0 {
		goto bz
	}
	aa = aS
bA:
	g3 = m.G1
	if g3 == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	he = m.G1
	if he == 1 {
		v = E
		w = T
		x = an
		y = c
		z = F
		B = d
		D = g
		A = 3
		goto a
	}
	bX = de
	goto al
bt:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 12
	gN = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(bT)))
	gP = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	ao = gO
	c6 = gP
	c7 = gQ
	goto bu
bC:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ao
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = aT
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 12
	de = 0
	goto A
bv:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	c8 = gX
	goto bw
bx:
	c9 = ao >> 31
	gZ = *(*int32)(unsafe.Add(a, _consts[26]))
	aS = gZ
	aT = c9 ^ ao - c9
	goto by
bz:
	bU = 1
	m.StepsLeft = b - 1
	g1 = Fn3221(m, aS, bU, bU)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == bU {
		goto bC
	}
	aa = g1
	goto bA
bB:
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bV&16384 != 0 {
		goto bD
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = aT
	dc = bV
	dd = 1
bE:
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = dd
	if ao < 0 {
		goto bF
	}
bG:
	de = aa
	goto A
bD:
	db = bV&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aa))) = db
	dc = db
	dd = aT
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(aa))) = dc & -8193
	goto bG
am:
	ap = base.I32_div_s(F, T)
	df = base.B2i32(F != ap*T)
	if F != ap*T {
		aq = aU
		aV = df
		aW = ap
		aX = F
		goto t
	}
	dg = 1
	e = ap<<(uint(dg)%32) | dg
	ac = df
	ad = ap
	ae = F
	goto r
an:
	bY = 0
	hi = m.G1
	if hi == 2 {
		goto bH
	}
	i = c
	U = aq
	dh = bY
	di = bY
bI:
	hr = m.G1
	if hr == 2 {
		goto bJ
	}
	ar = bY
bK:
	hy = m.G1
	if hy == 0 {
		goto bL
	}
	aZ = dh
	a0 = di
bM:
	hA = m.G1
	if hA == 0 {
		goto bN
	}
	b0 = aZ
bO:
	hB = m.G1
	dm = 0
	if base.B2i32(hB == dm)|base.B2i32(ar == dm) != 0 {
		goto bP
	}
	b1 = U
bQ:
	hE = m.G1
	if hE == 0 {
		b5 = b1
		goto B
	}
	o = b1
	a1 = b0
l:
	hF = m.G1
	if hF != 0 {
		goto bR
	}
	as = base.B2i32(o == 0)
bS:
	hG = m.G1
	if hG == 0 {
		goto bT
	}
	a2 = o
bU:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(ar == 1) != 0 {
		goto bV
	}
	b3 = a2
bW:
	hL = m.G1
	if hL == 0 {
		b5 = b3
		goto B
	}
	ab = b3
m:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(ar == 2) != 0 {
		goto bX
	}
	b4 = i
bY:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(ar == 3) != 0 {
		goto bZ
	}
	dn = ab
b0:
	b5 = dn
B:
	hS = m.G1
	if hS == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	h2 = m.G1
	if h2 == 1 {
		v = aq
		w = aV
		x = aW
		y = c
		z = aX
		B = d
		D = g
		A = 4
		goto a
	}
	dp = do
	goto ao
bH:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 16
	hm = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(aY)))
	ho = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	i = hn
	U = hq
	dh = ho
	di = hp
	goto bI
f:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = a6
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a3
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = a0
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 16
	do = 0
	goto C
bJ:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	ar = hx
	goto bK
bL:
	hz = m.G0
	bZ = hz - 16
	m.G0 = bZ
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = U
	aZ = base.B2i32(i == 0)
	a0 = bZ
	goto bM
bN:
	if aZ != 0 {
		o = U
		a1 = aZ
		goto l
	}
	dj = i & 3
	if dj != 0 {
		o = U
		a1 = dj
		goto l
	}
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	dl = base.B2i32(dk&31 != 14)
	if dk&31 != 14 {
		o = U
		a1 = dl
		goto l
	}
	b0 = dl
	goto bO
bP:
	m.StepsLeft = b - 1
	hC = Fn3474(m, i, U)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		a3 = i
		a4 = U
		a5 = b0
		a6 = 0
		goto f
	}
	b1 = hC
	goto bQ
bR:
	as = a1
	goto bS
bT:
	if as != 0 {
		ab = o
		goto m
	}
	if o&3 != 0 {
		ab = o
		goto m
	}
	hH = *(*int32)(unsafe.Add(a, uint32(o)))
	if hH&31 != 4 {
		ab = o
		goto m
	}
	a2 = a0 + 12
	goto bU
bV:
	b2 = 1
	m.StepsLeft = b - 1
	hJ = Fn8681(m, i, 3729, b2, a2)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == b2 {
		a3 = i
		a4 = a2
		a5 = as
		a6 = b2
		goto f
	}
	b3 = hJ
	goto bW
bX:
	m.StepsLeft = b - 1
	hN = Fn6061(m, i, 15, 16851414, 16831807)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		a3 = i
		a4 = ab
		a5 = as
		a6 = 2
		goto f
	}
	b4 = hN
	goto bY
bZ:
	m.StepsLeft = b - 1
	hQ = Fn6848(m, b4, ab)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		a3 = b4
		a4 = ab
		a5 = as
		a6 = 3
		goto f
	}
	dn = hQ
	goto b0
b1:
	m.G0 = a0 + 16
	do = b5
	goto C
ap:
	if e == 0 {
		u = e
		H = ac
		I = ad
		J = c
		K = ae
		L = d
		N = g
		goto b
	}
	if e&3 != 0 {
		u = e
		H = ac
		I = ad
		J = c
		K = ae
		L = d
		N = g
		goto b
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if h4&31 != 15 {
		u = e
		H = ac
		I = ad
		J = c
		K = ae
		L = d
		N = g
		goto b
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if h5 != 3 {
		u = e
		H = ac
		I = ad
		J = c
		K = ae
		L = d
		N = g
		goto b
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	m.StepsLeft = b
	return h6
ar:
	ds = base.I32_wrap_i64(n)
	G = ds
	a8 = base.B2i32(ds == 0)
	goto as
at:
	if a8 != 0 {
		ag = G
		ax = a8
		goto k
	}
	dt = G & 2
	if dt != 0 {
		ag = G
		ax = dt
		goto k
	}
	du = *(*int32)(unsafe.Add(a, uint32(G)))
	dv = base.B2i32(du&31 != 15)
	if du&31 != 15 {
		ag = G
		ax = dv
		goto k
	}
	b6 = dv
	goto au
av:
	b7 = 0
	ia = m.G1
	if ia == 2 {
		goto b2
	}
	j = G
	V = 2000000001
	dw = b7
	dx = b7
b3:
	ik = m.G1
	if ik == 2 {
		goto b4
	}
	at = b7
b5:
	ir = m.G1
	if ir == 0 {
		goto b6
	}
	ba = dw
	bb = dx
b7:
	it = m.G1
	if it == 0 {
		goto b8
	}
	b9 = ba
b9:
	iu = m.G1
	dB = 0
	if base.B2i32(iu == dB)|base.B2i32(at == dB) != 0 {
		goto ca
	}
	ca = V
cb:
	ix = m.G1
	if ix == 0 {
		ce = ca
		goto D
	}
	s = ca
	bc = b9
n:
	iy = m.G1
	if iy != 0 {
		goto cc
	}
	au = base.B2i32(s == 0)
cd:
	iz = m.G1
	if iz == 0 {
		goto ce
	}
	bd = s
cf:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(at == 1) != 0 {
		goto cg
	}
	cc = bd
ch:
	iE = m.G1
	if iE == 0 {
		ce = cc
		goto D
	}
	af = cc
o:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(at == 2) != 0 {
		goto ci
	}
	cd = j
cj:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(at == 3) != 0 {
		goto ck
	}
	dC = af
cl:
	ce = dC
D:
	iL = m.G1
	if iL == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	iV = m.G1
	if iV == 1 {
		v = G
		w = b6
		x = p
		y = q
		z = r
		B = n
		D = C
		A = 5
		goto a
	}
	f = dD
	goto aw
b2:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 16
	ie = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(a9)))
	ih = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	j = ig
	V = ij
	dw = ih
	dx = ii
	goto b3
g:
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = bh
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 4
	iR = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = be
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = bb
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 16
	dD = 0
	goto E
b4:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	at = iq
	goto b5
b6:
	is = m.G0
	b8 = is - 16
	m.G0 = b8
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = V
	ba = base.B2i32(j == 0)
	bb = b8
	goto b7
b8:
	if ba != 0 {
		s = V
		bc = ba
		goto n
	}
	dy = j & 3
	if dy != 0 {
		s = V
		bc = dy
		goto n
	}
	dz = *(*int32)(unsafe.Add(a, uint32(j)))
	dA = base.B2i32(dz&31 != 14)
	if dz&31 != 14 {
		s = V
		bc = dA
		goto n
	}
	b9 = dA
	goto b9
ca:
	m.StepsLeft = b - 1
	iv = Fn3474(m, j, V)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		be = j
		bf = V
		bg = b9
		bh = 0
		goto g
	}
	ca = iv
	goto cb
cc:
	au = bc
	goto cd
ce:
	if au != 0 {
		af = s
		goto o
	}
	if s&3 != 0 {
		af = s
		goto o
	}
	iA = *(*int32)(unsafe.Add(a, uint32(s)))
	if iA&31 != 4 {
		af = s
		goto o
	}
	bd = bb + 12
	goto cf
cg:
	cb = 1
	m.StepsLeft = b - 1
	iC = Fn8681(m, j, 3729, cb, bd)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == cb {
		be = j
		bf = bd
		bg = au
		bh = cb
		goto g
	}
	cc = iC
	goto ch
ci:
	m.StepsLeft = b - 1
	iG = Fn6061(m, j, 15, 16851414, 16831807)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		be = j
		bf = af
		bg = au
		bh = 2
		goto g
	}
	cd = iG
	goto cj
ck:
	m.StepsLeft = b - 1
	iJ = Fn6848(m, cd, af)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		be = cd
		bf = af
		bg = au
		bh = 3
		goto g
	}
	dC = iJ
	goto cl
cm:
	m.G0 = bb + 16
	dD = ce
	goto E
ax:
	iX = base.B2i32(f == 0)
	if f == 0 {
		av = f
		aw = iX
		goto h
	}
	dE = f & 3
	if dE != 0 {
		av = f
		aw = dE
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)))
	iY = base.B2i32(dF&31 != 15)
	if dF&31 != 15 {
		av = f
		aw = iY
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dH = base.B2i32(dG != 3)
	if dG != 3 {
		av = f
		aw = dH
		goto h
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	av = iZ
	aw = dH
h:
	bj = av
	cf = aw
	goto ay
az:
	i1 = m.G1
	if i1 == 2 {
		goto cn
	}
	bk = bj
co:
	i8 = m.G1
	i9 = m.G1
	if i9 == 2 {
		goto cp
	}
	dI = 0
cq:
	if base.B2i32(i8 == 0)|base.B2i32(dI == 0) != 0 {
		goto cr
	}
	dK = bk
cs:
	ji = m.G1
	if ji == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	jt = m.G1
	if jt == 1 {
		v = bj
		w = cf
		x = p
		y = q
		z = r
		B = n
		D = C
		A = 6
		goto a
	}
	cg = dM
	goto aA
cn:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	bk = i7
	goto co
cu:
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = 0
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	dL = 4
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + dL
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = bk
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + dL
	dM = 0
	goto F
cp:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 4
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	dI = jf
	goto cq
cr:
	dJ = 1
	m.StepsLeft = b - 1
	jg = Fn6080(m, bk, dJ)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == dJ {
		goto cu
	}
	dK = jg
	goto cs
ct:
	dM = dK
	goto F
aB:
	m.StepsLeft = b
	return cg
aC:
	bl = 0
	jw = m.G1
	if jw == 2 {
		goto cv
	}
	cy = float64(1e+09)
	dN = bl
	dO = bl
	dP = bl
cw:
	jE = m.G1
	if jE == 2 {
		goto cx
	}
	ch = bl
cy:
	jL = m.G1
	if jL == 0 {
		goto cz
	}
	bn = dN
	bo = dO
	cj = dP
cA:
	jO = m.G1
	dR = 0
	if base.B2i32(jO == dR)|base.B2i32(ch == dR) != 0 {
		goto cB
	}
	W = bn
cC:
	jR = m.G1
	if jR == 0 {
		goto cD
	}
	ck = bo
cE:
	jS = m.G1
	if jS == 0 {
		goto cF
	}
cG:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(ch == 1) != 0 {
		goto cH
	}
i:
	jW = m.G1
	if jW == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	j6 = m.G1
	if j6 == 1 {
		v = ag
		w = ax
		x = p
		y = q
		z = r
		B = n
		D = C
		A = 7
		goto a
	}
	X = dW
	goto aD
cv:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 20
	jA = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(jA)))
	lI = *(*float64)(unsafe.Add(a, uint32(bm)))
	jB = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	jC = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	jD = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	cy = lI
	dN = jD
	dO = jB
	dP = jC
	goto cw
H:
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = dV
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 4
	j2 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*float64)(unsafe.Add(a, uint32(bp))) = cy
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = dT
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = dU
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = cj
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 20
	dW = 0
	goto G
cx:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	ch = jK
	goto cy
cz:
	jM = m.G0
	ci = jM - 16
	m.G0 = ci
	dQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = dQ
	jN = *(*int32)(unsafe.Add(a, _consts[29]))
	bn = dQ
	bo = jN
	cj = ci
	goto cA
cB:
	m.StepsLeft = b - 1
	jP = Fn4431(m, bn, bo, 4, 20)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		dT = bn
		dU = bo
		dV = 0
		goto H
	}
	W = jP
	goto cC
cD:
	*(*float64)(unsafe.Add(a, uint32(W+12))) = cy
	ck = base.B2i32(W == 0)
	goto cE
cF:
	if ck != 0 {
		goto i
	}
	if W&3 != 0 {
		goto i
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if jT&8 != 0 {
		goto i
	}
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn8400(m, W)
	a = m.M
	b = m.StepsLeft
	dS = 1
	jV = m.G1
	if jV == dS {
		dT = W
		dU = ck
		dV = dS
		goto H
	}
	goto i
cI:
	m.G0 = cj + 16
	dW = W
	goto G
aE:
	cl = 0
	j8 = m.G1
	if j8 == 2 {
		goto cJ
	}
	k = ag
	Y = X
	dX = cl
	dY = cl
cK:
	kh = m.G1
	if kh == 2 {
		goto cL
	}
	ay = cl
cM:
	ko = m.G1
	if ko == 0 {
		goto cN
	}
	br = dX
	bs = dY
cO:
	kq = m.G1
	if kq == 0 {
		goto cP
	}
	cn = br
cQ:
	kr = m.G1
	d2 = 0
	if base.B2i32(kr == d2)|base.B2i32(ay == d2) != 0 {
		goto cR
	}
	co = Y
cS:
	ku = m.G1
	if ku == 0 {
		cs = co
		goto I
	}
	t = co
	bt = cn
p:
	kv = m.G1
	if kv != 0 {
		goto cT
	}
	az = base.B2i32(t == 0)
cU:
	kw = m.G1
	if kw == 0 {
		goto cV
	}
	bu = t
cW:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(ay == 1) != 0 {
		goto cX
	}
	cq = bu
cY:
	kB = m.G1
	if kB == 0 {
		cs = cq
		goto I
	}
	ah = cq
q:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(ay == 2) != 0 {
		goto cZ
	}
	cr = k
c0:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(ay == 3) != 0 {
		goto c1
	}
	d3 = ah
c2:
	cs = d3
I:
	kI = m.G1
	if kI == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	kS = m.G1
	if kS == 1 {
		v = ag
		w = X
		x = p
		y = q
		z = r
		B = n
		D = C
		A = 8
		goto a
	}
	l = d4
	goto aF
cJ:
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb - 16
	kc = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(kc)))
	kd = *(*int32)(unsafe.Add(a, uint32(bq)))
	ke = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	kf = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	kg = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	k = kd
	Y = kg
	dX = ke
	dY = kf
	goto cK
j:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = by
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	kO = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bv
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = bs
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 16
	d4 = 0
	goto J
cL:
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk - 4
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ay = kn
	goto cM
cN:
	kp = m.G0
	cm = kp - 16
	m.G0 = cm
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = Y
	br = base.B2i32(k == 0)
	bs = cm
	goto cO
cP:
	if br != 0 {
		t = Y
		bt = br
		goto p
	}
	dZ = k & 3
	if dZ != 0 {
		t = Y
		bt = dZ
		goto p
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(k)))
	d1 = base.B2i32(d0&31 != 14)
	if d0&31 != 14 {
		t = Y
		bt = d1
		goto p
	}
	cn = d1
	goto cQ
cR:
	m.StepsLeft = b - 1
	ks = Fn3474(m, k, Y)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		bv = k
		bw = Y
		bx = cn
		by = 0
		goto j
	}
	co = ks
	goto cS
cT:
	az = bt
	goto cU
cV:
	if az != 0 {
		ah = t
		goto q
	}
	if t&3 != 0 {
		ah = t
		goto q
	}
	kx = *(*int32)(unsafe.Add(a, uint32(t)))
	if kx&31 != 4 {
		ah = t
		goto q
	}
	bu = bs + 12
	goto cW
cX:
	cp = 1
	m.StepsLeft = b - 1
	kz = Fn8681(m, k, 3729, cp, bu)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == cp {
		bv = k
		bw = bu
		bx = az
		by = cp
		goto j
	}
	cq = kz
	goto cY
cZ:
	m.StepsLeft = b - 1
	kD = Fn6061(m, k, 15, 16851414, 16831807)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		bv = k
		bw = ah
		bx = az
		by = 2
		goto j
	}
	cr = kD
	goto c0
c1:
	m.StepsLeft = b - 1
	kG = Fn6848(m, cr, ah)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		bv = cr
		bw = ah
		bx = az
		by = 3
		goto j
	}
	d3 = kG
	goto c2
c3:
	m.G0 = bs + 16
	d4 = cs
	goto J
aG:
	if l == 0 {
		u = l
		H = X
		I = p
		J = q
		K = r
		L = n
		N = C
		goto b
	}
	if l&3 != 0 {
		u = l
		H = X
		I = p
		J = q
		K = r
		L = n
		N = C
		goto b
	}
	kU = *(*int32)(unsafe.Add(a, uint32(l)))
	if kU&31 != 15 {
		u = l
		H = X
		I = p
		J = q
		K = r
		L = n
		N = C
		goto b
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if kV != 3 {
		u = l
		H = X
		I = p
		J = q
		K = r
		L = n
		N = C
		goto b
	}
	kW = *(*int32)(unsafe.Add(a, uint32(l+12)))
	d5 = kW
	goto aH
aI:
	m.StepsLeft = b
	return u
aK:
	eb = 0
	kZ = m.G1
	if kZ == 2 {
		goto c4
	}
	ec = eb
c5:
	k6 = m.G1
	if k6 == 2 {
		goto c6
	}
	ed = eb
c7:
	ld = m.G1
	if ld == 0 {
		goto c8
	}
	ct = ec
c9:
	lf = m.G1
	ee = 0
	if base.B2i32(lf == ee)|base.B2i32(ed == ee) != 0 {
		goto da
	}
db:
	lh = m.G1
	if lh == 0 {
		goto dc
	}
dd:
	ls = m.G1
	if ls == 1 {
		v = d6
		w = d7
		x = d8
		y = d9
		z = ea
		B = ep
		D = er
		A = 9
		goto a
	}
	goto aL
c4:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 4
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	ec = k5
	goto c5
de:
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ef
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	eg = 4
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + eg
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = ct
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr + eg
	goto dd
c6:
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 - 4
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ed = lc
	goto c7
c8:
	le = *(*int32)(unsafe.Add(a, _consts[25]))
	ct = le
	goto c9
da:
	ef = 0
	m.StepsLeft = b - 1
	Fn3962(m, ct, 16949946, ef)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		goto de
	}
	goto db
dc:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8589(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aZ, a0, a1, a2, a3, h, a4, a5, a6, a7, a8, a9, ba, bb, e int32
	var ap, aq, C, D, w, ar, x, bc, bd, be, bf, bg, bh, bi, f, bj int32
	var bk, E, bl, F, G, H, bm, as, bn, bo, at, bp, au, I, T, bq int32
	var br, av, bs, bt, J, u, bu, U, bv, bw, c, bx, by, aw, bz, ax int32
	var ay, V, W, bA, X, bB, bC, bD, bE, bF, az, bG, bH, aA, aB, bI int32
	var bJ, bK, bL, bM, bN, bO, aC, bP, bQ, aD, bR, K, L, bS, bT, aE int32
	var N, bU, aF, bV, bW, aG, Y, bX, bY, bZ, b0, b1, b2, b3, aH, b4 int32
	var b5, b6, aI, b7, Z, b8, aJ, b9, ca, cb, aK, aL, cc, aM, aN, aa int32
	var O, P, r, cd, ce, cf, cg, ch, ci, ab, cj, ck, cl, ac, ad, ae int32
	var cm, cn, co, cp, cq, cr, cs, aO, ct, Q, cu, aP, cv, cw, aQ, cx int32
	var cy, cz, cA, cB, cC, cD, af, cE, cF, cG, aR, cH, d, cI, cJ, ag int32
	var cK, cL, aS, aT, ah, s, y, R, cM, ai, aj, cN, cO, cP, aU, cQ int32
	var aV, aW, ak, t, al, cR, cS, cT, cU, am, v, z, cV, cW, cX, cY int32
	var cZ, aX, A, c0, c1, an, B, S, c2, c3, c4, c5, c6, ao, c7, c8 int32
	var c9, da, db, dc, aY, dd, i, j, k, l, n, o, p, de, df, dg int32
	var dh, di, dj, q, dk, dl, dm int32
	_, _ = by, c8
	g = 0
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	e = l0
	ap = g
	aq = g
	C = g
	D = g
	w = g
	ar = g
	x = g
i:
	bc = m.G1
	if bc == 2 {
		goto j
	}
	f = g
k:
	bj = m.G1
	if bj == 0 {
		goto l
	}
	F = ap
	G = aq
	H = ar
m:
	bm = m.G1
	as = 0
	if base.B2i32(bm == as)|base.B2i32(f == as) != 0 {
		goto n
	}
	at = F
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	I = at
	T = G
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	J = I
	u = T
s:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	c = C
u:
	bx = m.G1
	if bx == 0 {
		goto v
	}
	V = J
	W = D
w:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	Z = V
y:
	b8 = m.G1
	if b8 == 0 {
		goto z
	}
	aa = Z
	O = W
	P = w
	r = x
A:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
	d = aa
C:
	cI = m.G1
	if cI == 0 {
		goto D
	}
	s = u
	y = O
	R = P
E:
	cM = m.G1
	if cM == 0 {
		goto F
	}
	aj = R
G:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	cP = m.G1
	if cP == 0 {
		goto J
	}
	aV = s
	aW = y
K:
	ak = aV
	t = aW
	al = aj
c:
	cR = m.G1
	if cR == 0 {
		goto L
	}
	v = ak
	z = al
M:
	cV = m.G1
	if cV == 0 {
		goto N
	}
O:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	cY = m.G1
	if cY == 0 {
		goto R
	}
	aX = t
S:
	A = aX
d:
	c0 = m.G1
	if c0 == 0 {
		goto T
	}
	B = v
	S = c
U:
	c2 = m.G1
	if c2 == 0 {
		goto V
	}
W:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
b:
	c5 = m.G1
	if c5 == 0 {
		goto Y
	}
	ao = B
Z:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 7) != 0 {
		goto aa
	}
ab:
	da = m.G1
	if da == 0 {
		goto ac
	}
ad:
	aY = d
ae:
	dd = m.G1
	if dd == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 32
	a3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = a4
	ap = bb
	aq = a5
	C = a6
	D = a7
	w = a8
	ar = a9
	x = ba
	goto i
a:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = p
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = o
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 32
	m.StepsLeft = b
	return 0
j:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	f = bi
	goto k
l:
	bk = m.G0
	E = bk - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	bl = *(*int32)(unsafe.Add(a, _consts[48]))
	F = bl + 668
	G = E + 12
	H = E
	goto m
n:
	m.StepsLeft = b - 1
	bn = Fn7446(m, F, e, 4673, G)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		i = F
		j = G
		k = C
		l = D
		n = w
		o = x
		p = 0
		goto a
	}
	at = bn
	goto o
p:
	au = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = au
	T = base.B2i32(au == 0)
	goto q
r:
	if T == 0 {
		goto ag
	}
ah:
	av = e + 8
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+32)))
	J = bt
	u = av
	goto s
ag:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	if br&128 == 0 {
		aY = I
		goto ae
	}
	goto ah
t:
	U = 1
	m.StepsLeft = b - 1
	bv = Fn4444(m, U, 48)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == U {
		i = J
		j = u
		k = C
		l = D
		n = w
		o = x
		p = U
		goto a
	}
	c = bv
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J
	by = 18697996
	aw = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aw
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ax = bz & 240
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ax)
	ay = aw + 1
	*(*int32)(unsafe.Add(a, _consts[85])) = ay
	V = ay
	W = ax
	goto w
x:
	X = 0
	bB = m.G1
	if bB == 2 {
		goto ai
	}
	aA = X
	aB = X
aj:
	bI = m.G1
	if bI == 2 {
		goto ak
	}
	aC = X
al:
	bP = m.G1
	if bP == 0 {
		goto am
	}
	K = aA
	L = aB
an:
	bS = m.G1
	if bS == 0 {
		goto ao
	}
	N = K
ap:
	bU = m.G1
	aF = 0
	if base.B2i32(bU == aF)|base.B2i32(aC == aF) != 0 {
		goto aq
	}
	aG = N
ar:
	Y = aG
e:
	bX = m.G1
	if bX == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b7 = m.G1
	if b7 == 1 {
		i = V
		j = u
		k = c
		l = W
		n = w
		o = x
		p = 2
		goto a
	}
	Z = aI
	goto y
ai:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 8
	bF = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(az)))
	bH = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = bG
	aB = bH
	goto aj
at:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = N
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = L
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	aI = 0
	goto f
ak:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aC = bO
	goto al
am:
	bQ = m.G0
	aD = bQ - 16
	m.G0 = aD
	bR = *(*int32)(unsafe.Add(a, _consts[86]))
	K = bR
	L = aD
	goto an
ao:
	if K == 0 {
		goto au
	}
	bT = *(*int32)(unsafe.Add(a, _consts[87]))
	if bT == 0 {
		Y = K
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aE
	N = aE
	goto ap
au:
	Y = 18715472
	goto e
aq:
	m.StepsLeft = b - 1
	bV = Fn8833(m, N)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto at
	}
	aG = bV
	goto ar
as:
	m.G0 = L + 16
	aI = Y
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Z
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aJ + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cb = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aK = 0
	aL = base.B2i32(aJ == aK)
	if aL == aK {
		goto av
	}
	aN = aL
aw:
	aa = aN
	O = b9
	P = ca
	r = cb
	goto A
av:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aM = cc | 64
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aM)
	aN = aM
	goto aw
B:
	ce = m.G1
	if ce == 2 {
		goto ax
	}
	ac = 6
	ad = O
	ae = 20
ay:
	cm = m.G1
	if cm == 2 {
		goto az
	}
	aO = 0
aA:
	ct = m.G1
	if ct == 0 {
		goto aB
	}
	Q = ac
aC:
	cu = m.G1
	aP = 0
	if base.B2i32(cu == aP)|base.B2i32(aO == aP) != 0 {
		goto aD
	}
	aQ = Q
aE:
	cx = m.G1
	if cx == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cH = m.G1
	if cH == 1 {
		i = aa
		j = u
		k = c
		l = O
		n = P
		o = r
		p = 3
		goto a
	}
	d = aR
	goto C
ax:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(ab)))
	ck = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = cj
	ad = ck
	ae = cl
	goto ay
aG:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(af))) = Q
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ae
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 12
	aR = 0
	goto g
az:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aO = cs
	goto aA
aB:
	Q = ac<<12 | 256 | 26
	goto aC
aD:
	m.StepsLeft = b - 1
	cv = Fn4432(m, ad, Q, ae)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto aG
	}
	aQ = cv
	goto aE
aF:
	aR = aQ
	goto g
D:
	cJ = m.G0
	ag = cJ - 16
	m.G0 = ag
	cK = *(*int32)(unsafe.Add(a, _consts[45]))
	if cK == 0 {
		goto aH
	}
aI:
	m.G0 = ag + 16
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	*(*int32)(unsafe.Add(a, uint32(d+16))) = P
	aS = 12
	*(*int32)(unsafe.Add(a, uint32(d+aS))) = r
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(aT+aS)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	s = ah
	y = aT
	R = base.B2i32(ah == 0)
	goto E
aH:
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = cL
	goto aI
F:
	if R != 0 {
		ak = s
		t = y
		al = R
		goto c
	}
	ai = s & 3
	if ai != 0 {
		ak = s
		t = y
		al = ai
		goto c
	}
	aj = ai
	goto G
H:
	m.StepsLeft = b - 1
	Fn4436(m, d, s)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		i = d
		j = s
		k = c
		l = y
		n = aj
		o = r
		p = 4
		goto a
	}
	goto I
J:
	aU = e + 8
	cQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = aU
	aW = cQ
	goto K
L:
	cS = *(*int32)(unsafe.Add(a, uint32(t+8)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+4)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+80)))
	am = *(*int32)(unsafe.Add(a, uint32(cU+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	v = am
	z = base.B2i32(am == 0)
	goto M
N:
	if z != 0 {
		A = t
		goto d
	}
	if v&3 != 0 {
		A = t
		goto d
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn4436(m, d, v)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		i = d
		j = v
		k = c
		l = t
		n = z
		o = r
		p = 5
		goto a
	}
	goto Q
R:
	cZ = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aX = cZ
	goto S
T:
	c1 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c1
	an = *(*int32)(unsafe.Add(a, uint32(A+36)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an
	B = an
	S = base.B2i32(an == 0)
	goto U
V:
	if S != 0 {
		goto b
	}
	if B&3 != 0 {
		goto b
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn4436(m, d, B)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		i = d
		j = B
		k = S
		l = A
		n = z
		o = r
		p = 6
		goto a
	}
	goto b
Y:
	c6 = *(*int32)(unsafe.Add(a, _consts[48]))
	ao = c6 + 668
	goto Z
aa:
	m.StepsLeft = b - 1
	c8 = Fn7436(m, ao, e, d)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		i = d
		j = ao
		k = S
		l = A
		n = z
		o = r
		p = 7
		goto a
	}
	goto ab
ac:
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = db&786432 | dc&-786433
	goto ad
af:
	m.G0 = H + 16
	m.StepsLeft = b
	return aY
}
func Fn8639(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bn, bo, bp, bq, br, g, bs, bt, bu, bv, bw, bx, by, bz, d int32
	var r, aA, aB, aC, aD, aE, aF, bA, bB, bC, bD, bE, bF, bG, p, bH int32
	var aG, s, bI, W, bJ, bK, bL, aH, E, aI, bM, aJ, X, Y, Z, F int32
	var G, aa, k, H, bN, aK, bO, bP, bQ, bR, bS, ab, bT, bU, bV, ac int32
	var ad, ae, bW, bX, bY, bZ, b0, b1, b2, aL, b3, I, b4, aM, b5, b6 int32
	var aN, b7, b8, b9, ca, cb, cc, cd, af, ce, cf, cg, aO, ch, c, ci int32
	var cj, ag, ck, cl, cm, cn, aP, l, ah, q, aQ, co, aR, aS, aT, ai int32
	var aU, aV, cp, cq, n, t, cr, aj, cs, ct, cu, aW, aX, cv, cw, u int32
	var J, K, ak, L, N, cx, cy, cz, cA, cB, cC, al, cD, cE, cF, am int32
	var an, ao, cG, cH, cI, cJ, cK, cL, cM, aY, cN, O, cO, aZ, cP, cQ int32
	var a0, cR, cS, cT, cU, cV, cW, cX, ap, cY, cZ, c0, a1, a2, c1, e int32
	var c2, c3, aq, c4, c5, c6, c7, a3, a4, h, ar, o, a5, a6, c8, a7 int32
	var a8, a9, ba, c9, as, P, at, Q, R, S, da, bb, db, dc, f, dd int32
	var de, au, df, bc, av, aw, dg, ax, dh, di, dj, dk, dl, bd, dm, dn int32
	var be, bf, do, dp, dq, dr, ds, dt, du, bg, dv, dw, bh, dx, T, U int32
	var dy, dz, bi, V, dA, bj, dB, dC, bk, ay, dD, dE, dF, dG, dH, dI int32
	var dJ, bl, dK, dL, dM, bm, dN, az, dO, dP, dQ, dR, v, w, x, y int32
	var z, A, B, C, D, dS, dT, dU, dV, dW, dX, i, dY, dZ, d0 int32
	_ = de
	j = 0
	bn = m.G1
	if bn == 2 {
		goto i
	}
	d = l0
	r = l1
	aA = j
	aB = j
	aC = j
	aD = j
	aE = j
	aF = j
j:
	bA = m.G1
	if bA == 2 {
		goto k
	}
	p = j
l:
	bH = m.G1
	if bH == 0 {
		goto m
	}
	Z = aA
	F = aB
	G = aC
	aa = aD
	k = aE
	H = aF
n:
	bN = m.G1
	aK = 0
	if base.B2i32(bN == aK)|base.B2i32(p == aK) != 0 {
		goto o
	}
	c = aa
p:
	ci = m.G1
	if ci == 0 {
		goto q
	}
	aT = Z
	ai = F
	aU = G
	aV = H
r:
	cp = m.G1
	if cp == 0 {
		goto s
	}
	u = r
	J = aT
	K = ai
	ak = aU
	L = k
	N = aV
t:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(p == 1) != 0 {
		goto u
	}
	e = ak
v:
	c2 = m.G1
	if c2 == 0 {
		goto w
	}
	as = d
	P = u
	at = J
	Q = K
	R = L
	S = N
x:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(p == 2) != 0 {
		goto y
	}
	f = at
z:
	dd = m.G1
	if dd == 0 {
		goto A
	}
	av = as
	aw = Q
B:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(p == 3) != 0 {
		goto C
	}
	az = av
D:
	dO = m.G1
	if dO == 0 {
		goto E
	}
F:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(p == 4) != 0 {
		goto G
	}
b:
	dR = m.G1
	if dR == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 32
	br = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+24))
	by = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bs
	r = bz
	aA = bt
	aB = bu
	aC = bv
	aD = bw
	aE = bx
	aF = by
	goto j
a:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = D
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = C
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 32
	m.StepsLeft = b
	return 0
k:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	p = bG
	goto l
m:
	aG = d + 16
	s = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if r == 0 {
		goto I
	}
	W = 1
J:
	bJ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(aG)))
	bL = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if s == 0 {
		X = W
		Y = aG
		goto c
	}
	aH = s + 4
	E = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = E + 1
	aI = base.B2i32(E == 0) | W
	if aI != 0 {
		X = aI
		Y = E
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aJ = bM | 64
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aJ)
	X = aJ
	Y = E
c:
	Z = X
	F = bJ
	G = bL
	aa = Y
	k = s
	H = bK
	goto n
I:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	W = int32(uint32(bI&32) >> 5)
	goto J
o:
	bO = m.G1
	if bO == 2 {
		goto K
	}
	ac = 6
	ad = F
	ae = 20
L:
	bW = m.G1
	if bW == 2 {
		goto M
	}
	aL = 0
N:
	b3 = m.G1
	if b3 == 0 {
		goto O
	}
	I = ac
P:
	b4 = m.G1
	aM = 0
	if base.B2i32(b4 == aM)|base.B2i32(aL == aM) != 0 {
		goto Q
	}
	aN = I
R:
	b7 = m.G1
	if b7 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ch = m.G1
	if ch == 1 {
		v = d
		w = r
		x = Z
		y = F
		z = G
		A = aa
		B = k
		C = H
		D = 0
		goto a
	}
	c = aO
	goto p
K:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 12
	bS = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(ab)))
	bU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = bT
	ad = bU
	ae = bV
	goto L
T:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(af))) = I
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ae
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 12
	aO = 0
	goto d
M:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aL = b2
	goto N
O:
	I = ac<<12 | 256 | 26
	goto P
Q:
	m.StepsLeft = b - 1
	b5 = Fn4432(m, ad, I, ae)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto T
	}
	aN = b5
	goto R
S:
	aO = aN
	goto d
q:
	cj = m.G0
	ag = cj - 16
	m.G0 = ag
	ck = *(*int32)(unsafe.Add(a, _consts[45]))
	if ck == 0 {
		goto U
	}
V:
	m.G0 = ag + 16
	*(*int32)(unsafe.Add(a, uint32(c+16))) = H
	*(*int32)(unsafe.Add(a, uint32(c+12))) = G
	*(*int32)(unsafe.Add(a, uint32(c+8))) = k
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = cn & 3932160
	l = cm
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = aP | l&-3932161
	if l != ah {
		goto X
	}
	aR = l
	aS = ah
Y:
	aT = aR
	ai = base.B2i32(k == 0)
	aU = aS
	aV = aP
	goto r
U:
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = cl
	goto V
X:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == q {
		goto Z
	}
	aQ = q
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	co = base.B2i32(l != q)
	if l != q {
		l = q
		goto W
	}
	aR = q
	aS = co
	goto Y
Z:
	aQ = ah
	goto aa
s:
	if ai != 0 {
		goto b
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cq&15 != 11 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if n == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if r == 0 {
		goto ab
	}
	aj = 1
ac:
	cs = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ct = *(*int32)(unsafe.Add(a, uint32(n+16)))
	cu = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if t == 0 {
		goto e
	}
	aW = t + 4
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX + 1
	if aj|base.B2i32(aX == 0) != 0 {
		goto e
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	cw = cv | 64
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(cw)
e:
	u = cu
	J = t
	K = n
	ak = aj
	L = ct
	N = cs
	goto t
ab:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	aj = int32(uint32(cr&32) >> 5)
	goto ac
u:
	cy = m.G1
	if cy == 2 {
		goto ad
	}
	am = 6
	an = N
	ao = 20
ae:
	cG = m.G1
	if cG == 2 {
		goto af
	}
	aY = 0
ag:
	cN = m.G1
	if cN == 0 {
		goto ah
	}
	O = am
ai:
	cO = m.G1
	aZ = 0
	if base.B2i32(cO == aZ)|base.B2i32(aY == aZ) != 0 {
		goto aj
	}
	a0 = O
ak:
	cR = m.G1
	if cR == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a2 = 1
	c1 = m.G1
	if c1 == a2 {
		v = d
		w = u
		x = J
		y = K
		z = ak
		A = c
		B = L
		C = N
		D = a2
		goto a
	}
	e = a1
	goto v
ad:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 12
	cC = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(al)))
	cE = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(al)+8))
	am = cD
	an = cE
	ao = cF
	goto ae
am:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = O
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	a1 = 0
	goto f
af:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aY = cM
	goto ag
ah:
	O = am<<12 | 256 | 26
	goto ai
aj:
	m.StepsLeft = b - 1
	cP = Fn4432(m, an, O, ao)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto am
	}
	a0 = cP
	goto ak
al:
	a1 = a0
	goto f
w:
	c3 = m.G0
	aq = c3 - 16
	m.G0 = aq
	c4 = *(*int32)(unsafe.Add(a, _consts[45]))
	if c4 == 0 {
		goto an
	}
ao:
	m.G0 = aq + 16
	*(*int32)(unsafe.Add(a, uint32(e+16))) = L
	*(*int32)(unsafe.Add(a, uint32(e+12))) = u
	*(*int32)(unsafe.Add(a, uint32(e+8))) = J
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	c7 = *(*int32)(unsafe.Add(a, uint32(K)))
	a3 = c7 & 3932160
	a4 = u
	h = c6
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = a3 | h&-3932161
	if h != ar {
		goto aq
	}
	a7 = a4
	a8 = h
	a9 = ar
ar:
	ba = d + 12
	c9 = *(*int32)(unsafe.Add(a, uint32(ba)))
	as = ba
	P = a7
	at = a8
	Q = c9
	R = a3
	S = a9
	goto x
an:
	c5 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = c5
	goto ao
aq:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = base.B2i32(h == o)
	if h == o {
		goto as
	}
	a6 = o
at:
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	c8 = base.B2i32(h != o)
	if h != o {
		a4 = a5
		h = o
		goto ap
	}
	a7 = a5
	a8 = o
	a9 = c8
	goto ar
as:
	a6 = ar
	goto at
y:
	bb = 1
	m.StepsLeft = b - 1
	db = Fn4444(m, bb, 48)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == bb {
		v = as
		w = P
		x = at
		y = Q
		z = e
		A = c
		B = R
		C = S
		D = 2
		goto a
	}
	f = db
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = Q
	de = 18697996
	au = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = au
	*(*int32)(unsafe.Add(a, _consts[85])) = au + 1
	df = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bc = df&240 | 11
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bc)
	av = bc
	aw = au
	goto B
C:
	ax = 0
	dh = m.G1
	if dh == 2 {
		goto au
	}
	be = ax
	bf = ax
av:
	do = m.G1
	if do == 2 {
		goto aw
	}
	bg = ax
ax:
	dv = m.G1
	if dv == 0 {
		goto ay
	}
	T = be
	U = bf
az:
	dy = m.G1
	if dy == 0 {
		goto aA
	}
	V = T
aB:
	dA = m.G1
	bj = 0
	if base.B2i32(dA == bj)|base.B2i32(bg == bj) != 0 {
		goto aC
	}
	bk = V
aD:
	ay = bk
g:
	dD = m.G1
	if dD == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dN = m.G1
	if dN == 1 {
		v = av
		w = P
		x = f
		y = aw
		z = e
		A = c
		B = R
		C = S
		D = 3
		goto a
	}
	az = bm
	goto D
au:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 8
	dl = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(bd)))
	dn = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	be = dm
	bf = dn
	goto av
aF:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = V
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = U
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 8
	bm = 0
	goto h
aw:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bg = du
	goto ax
ay:
	dw = m.G0
	bh = dw - 16
	m.G0 = bh
	dx = *(*int32)(unsafe.Add(a, _consts[86]))
	T = dx
	U = bh
	goto az
aA:
	if T == 0 {
		goto aG
	}
	dz = *(*int32)(unsafe.Add(a, _consts[87]))
	if dz == 0 {
		ay = T
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bi
	V = bi
	goto aB
aG:
	ay = 18715472
	goto g
aC:
	m.StepsLeft = b - 1
	dB = Fn8833(m, V)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto aF
	}
	bk = dB
	goto aD
aE:
	m.G0 = U + 16
	bm = ay
	goto h
E:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = az
	goto F
G:
	m.StepsLeft = b - 1
	Fn8599(m, c, f, e)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		v = az
		w = P
		x = f
		y = aw
		z = e
		A = c
		B = R
		C = S
		D = 4
		goto a
	}
	goto b
H:
	m.StepsLeft = b
	return c
}
func Fn8772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bn, bo, bp, bq, br, f, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, g, k, l, ae, e, aw, ax, ay, az, aA, bC, bD, bE, bF, bG int32
	var bH, bI, n, bJ, bK, h, bL, af, aB, aC, aD, ag, aE, bM, aF, bN int32
	var ah, ai, c, L, t, u, G, bO, aG, bP, bQ, o, bR, bS, bT, bU int32
	var bV, bW, bX, aH, bY, bZ, d, aI, b0, b1, aj, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, aJ, ca, aK, cb, ak, cc, aL, cd, ce, cf, cg, ch, ci int32
	var cj, aM, ck, cl, cm, aN, aO, cn, N, co, O, P, cp, aP, aQ, cq int32
	var cr, al, cs, ct, cu, p, am, aR, cv, cw, j, H, cx, I, cy, cz int32
	var cA, cB, cC, Q, cD, cE, cF, cG, R, aS, aT, aU, cH, cI, cJ, cK int32
	var cL, cM, cN, aV, cO, cP, aW, aX, aY, aZ, cQ, a0, a1, a2, cR, cS int32
	var cT, an, a3, ao, ap, aq, a4, a5, ar, cU, a6, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, S, c3, c4, c5, a7, c6, T, c7, c8, c9, da, a8, a9 int32
	var ba, bb, bc, as, J, q, v, db, U, w, bd, dc, dd, de, V, df int32
	var dg, dh, W, di, dj, X, dk, dl, dm, be, dn, bf, bg, do, dp, dq int32
	var dr, bh, Y, ds, dt, du, bi, dv, dw, bj, bk, r, Z, aa, ab, ac int32
	var dx, dy, at, dz, bl, au, av, bm, dA, K, dB, dC, ad, dD, dE, dF int32
	var x, y, z, A, B, C, D, E, F, dG, dH, dI, dJ, dK, dL, i int32
	var dM, dN, dO int32
	_ = dl
	s = 0
	bn = m.G1
	if bn == 2 {
		goto i
	}
	g = l0
	k = l1
	l = l2
	ae = l3
	e = l4
	aw = s
	ax = s
	ay = s
	az = s
	aA = s
j:
	bC = m.G1
	if bC == 2 {
		goto k
	}
	n = s
l:
	bJ = m.G1
	if bJ == 0 {
		goto m
	}
	ai = ae
	c = aw
	L = ax
	t = ay
	u = az
	G = aA
n:
	bO = m.G1
	aG = 0
	if base.B2i32(bO == aG)|base.B2i32(n == aG) != 0 {
		goto o
	}
	o = ai
p:
	bR = m.G1
	if bR == 0 {
		goto q
	}
r:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	N = L
t:
	co = m.G1
	if co == 0 {
		goto u
	}
	O = o
	P = N
v:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
	al = t
x:
	cs = m.G1
	if cs == 0 {
		goto y
	}
	p = O
	am = P
	aR = al
z:
	cv = m.G1
	if cv == 0 {
		goto A
	}
	j = e
	H = aR
B:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(n == 3) != 0 {
		goto C
	}
	T = am
D:
	c7 = m.G1
	if c7 == 0 {
		goto E
	}
	bc = g
	as = k
	J = l
	q = T
	v = H
F:
	db = m.G1
	if db == 0 {
		goto G
	}
	U = u
H:
	w = bc
	bd = as
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = m.G1
	if dc == 0 {
		goto J
	}
	V = bd
K:
	df = m.G1
	if df == 0 {
		goto L
	}
	W = V
M:
	di = m.G1
	if di == 0 {
		goto N
	}
	X = W
O:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(n == 4) != 0 {
		goto P
	}
Q:
	be = X
R:
	dn = m.G1
	if dn == 0 {
		goto S
	}
	bg = be
T:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(n == 5) != 0 {
		goto U
	}
V:
	dq = m.G1
	if dq == 0 {
		goto W
	}
	bh = w
X:
	Y = bh
Y:
	ds = m.G1
	if ds == 0 {
		goto Z
	}
f:
	du = m.G1
	if du == 0 {
		goto aa
	}
	bj = q
	bk = v
ab:
	r = p
	Z = j
	aa = bj
	ab = bk
	ac = G
c:
	dx = m.G1
	if dx == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 40
	br = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+24))
	by = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = bs
	k = bB
	l = bt
	ae = bu
	e = bv
	aw = bw
	ax = bx
	ay = by
	az = bz
	aA = bA
	goto j
a:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = F
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = G
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 40
	m.StepsLeft = b
	return 0
k:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	n = bI
	goto l
m:
	bK = m.G0
	h = bK - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = g
	bL = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = bL
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = e
	af = 0
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = af
	aB = 12
	aC = *(*int32)(unsafe.Add(a, uint32(e+aB)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e+28)))
	ag = *(*int32)(unsafe.Add(a, uint32(aD+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(ag+44)))
	bM = *(*int32)(unsafe.Add(a, uint32(aD+aB)))
	aF = base.B2i32(aE != bM)
	if aF == af {
		goto ad
	}
	ah = af
ae:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ah
	ai = ah
	c = h
	L = ag
	t = aF
	u = aE
	G = aC
	goto n
ad:
	bN = *(*int32)(unsafe.Add(a, uint32(ag+48)))
	ah = bN
	goto ae
o:
	m.StepsLeft = b - 1
	bP = Fn4561(m, 24600)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		x = g
		y = k
		z = l
		A = ai
		B = e
		C = L
		D = t
		E = u
		F = 0
		goto a
	}
	o = bP
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[88]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	goto r
s:
	bT = m.G1
	if bT == 2 {
		goto af
	}
	d = o
	aI = 0
ag:
	b0 = m.G0
	b1 = m.G1
	if b1 != 0 {
		goto ah
	}
	aj = b0
ai:
	b2 = m.G1
	b3 = m.G1
	if b3 == 2 {
		goto aj
	}
	aJ = 0
ak:
	if base.B2i32(b2 == 0)|base.B2i32(aJ == 0) != 0 {
		goto al
	}
	aL = d
am:
	cd = m.G1
	if cd == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aO = 1
	cn = m.G1
	if cn == aO {
		x = g
		y = k
		z = l
		A = o
		B = e
		C = L
		D = t
		E = u
		F = aO
		goto a
	}
	N = aN
	goto t
ao:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = d
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aj
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 8
	aN = 0
	goto g
af:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 8
	bX = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(aH)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	d = bY
	aI = bZ
	goto ag
ah:
	aj = aI
	goto ai
aj:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aJ = b9
	goto ak
al:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	switch ca {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
	case 3:
		goto ar
	}
	m.StepsLeft = b - 1
	Fn9721(m, 16981085, 16908010, 108, 16851228)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cc = m.G1
	if cc == 1 {
		goto ao
	}
	aL = ak
	goto am
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89]))) = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[91]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[92])) = d
	m.StepsLeft = b - 1
	Fn9847(m, d)
	a = m.M
	b = m.StepsLeft
	ak = -1
	goto d
ar:
	m.StepsLeft = b - 1
	Fn9848(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88]))) = 2
	*(*int32)(unsafe.Add(a, _consts[90])) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	ak = cb
	goto d
aq:
	m.StepsLeft = b - 1
	Fn9848(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88]))) = 2
	aK = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = aK
	ak = aK
	goto d
an:
	m.G0 = aj
	aN = aL
	goto g
u:
	if N != 0 {
		p = o
		am = N
		aR = t
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c + 4
	O = c + 44
	P = 0
	goto v
w:
	aP = 1
	aQ = 2
	m.StepsLeft = b - 1
	cq = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, l, aP, O, aQ)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == aP {
		x = g
		y = k
		z = l
		A = O
		B = e
		C = P
		D = t
		E = u
		F = aQ
		goto a
	}
	al = cq
	goto x
y:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = ct
	Z = e
	aa = P
	ab = al
	ac = cu
	goto c
A:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = cw
	H = 2
	goto B
C:
	I = 0
	cy = m.G1
	if cy == 2 {
		goto as
	}
	R = j
	aS = I
	aT = I
	aU = I
at:
	cH = m.G1
	if cH == 2 {
		goto au
	}
	aV = I
av:
	cO = m.G1
	cP = m.G1
	if cP != 0 {
		goto aw
	}
	aW = 12
	aX = *(*int32)(unsafe.Add(a, uint32(R+aW)))
	aY = 16
	aZ = aX + aY
	cQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(R+28)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+aY)))
	cR = *(*int32)(unsafe.Add(a, uint32(a2+44)))
	cS = *(*int32)(unsafe.Add(a, uint32(a1+aW)))
	if cR == cS {
		goto ax
	}
	an = a0
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(aX+20)))
	ao = cQ
	ap = a3
	aq = an
	a4 = base.B2i32(an == a3)
az:
	if a4 != 0 {
		goto aA
	}
	a5 = 1
aB:
	ar = 0
	cU = m.G1
	if base.B2i32(cU == ar)|base.B2i32(aV == ar) != 0 {
		goto aC
	}
	a6 = ar
aD:
	if a6 != 0 {
		goto aE
	}
aF:
	cW = m.G1
	if cW == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c6 = m.G1
	if c6 == 1 {
		x = g
		y = k
		z = l
		A = p
		B = j
		C = am
		D = H
		E = u
		F = 3
		goto a
	}
	T = a7
	goto D
as:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 16
	cC = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(Q)))
	cE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = cD
	aS = cG
	aT = cE
	aU = cF
	goto at
aH:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = 0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ao
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	a7 = 0
	goto h
au:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aV = cN
	goto av
aw:
	ao = aS
	ap = aT
	aq = aU
	a4 = I
	goto az
ax:
	cT = *(*int32)(unsafe.Add(a, uint32(a2+48)))
	an = cT
	goto ay
aA:
	a5 = cO
	goto aB
aC:
	a6 = a5
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn9060(m, ap, aq)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto aH
	}
	goto aF
aG:
	a7 = ao
	goto h
E:
	if T != 7 {
		r = p
		Z = j
		aa = T
		ab = H
		ac = G
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+76)))
	da = *(*int32)(unsafe.Add(a, uint32(c9+4)))
	if g == da {
		a8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
		a9 = a8 + 8
		ba = *(*int32)(unsafe.Add(a, uint32(a9)))
		bb = *(*int32)(unsafe.Add(a, uint32(c)+36))
		bc = ba
		as = base.B2i32(ba == bb)
		J = a9
		q = a8
		v = bb
		goto F
	}
	r = p
	Z = j
	aa = 7
	ab = H
	ac = G
	goto c
G:
	if as != 0 {
		goto f
	}
	U = q + 20
	goto H
J:
	dd = *(*int32)(unsafe.Add(a, uint32(w+16)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	V = base.B2i32(de&2147418113 == 1431633921)
	goto K
L:
	if V != 0 {
		bg = V
		goto T
	}
	dg = *(*int32)(unsafe.Add(a, uint32(q+16)))
	dh = *(*int32)(unsafe.Add(a, uint32(U)))
	W = base.B2i32(dg&(dh^-1) == 0)
	goto M
N:
	if W != 0 {
		be = W
		goto R
	}
	dj = *(*int32)(unsafe.Add(a, uint32(q+28)))
	X = dj
	goto O
P:
	m.StepsLeft = b - 1
	dl = Fn7982(m, X, 0)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		x = w
		y = X
		z = J
		A = p
		B = j
		C = q
		D = v
		E = U
		F = 4
		goto a
	}
	goto Q
S:
	bf = w + 28
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	Y = bf
	goto Y
U:
	m.StepsLeft = b - 1
	Fn8756(m)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		x = w
		y = bg
		z = J
		A = p
		B = j
		C = q
		D = v
		E = U
		F = 5
		goto a
	}
	goto V
W:
	dr = *(*int32)(unsafe.Add(a, uint32(J)))
	bh = dr
	goto X
Z:
	dt = base.B2i32(Y != v)
	if Y != v {
		w = Y
		bd = dt
		goto I
	}
	goto f
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(bi+76))) = 2
	dv = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+4)))
	bj = 0
	bk = dw
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(Z+12))) = ac
	dy = m.G0
	at = dy - 16
	m.G0 = at
	if r == 0 {
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, _consts[48]))
	if dz != 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn9834(m, r)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = at + 16
	dE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if dE != 0 {
		goto aJ
	}
aK:
	m.G0 = c + 48
	m.StepsLeft = b
	return ab
aI:
	bl = *(*int32)(unsafe.Add(a, _consts[45]))
	if bl == 0 {
		goto aL
	}
	K = bl
aM:
	if K == 0 {
		ad = K
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, _consts[47]))
	if dB != 0 {
		ad = K
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(K+328)))
	m.StepsLeft = b - 1
	Fn4507(m, dC, r)
	a = m.M
	b = m.StepsLeft
	goto e
b:
	m.StepsLeft = b - 1
	dD = Fn4417(m, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4507(m, dD, r)
	a = m.M
	b = m.StepsLeft
	goto e
aL:
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = au
	av = 0
	if au == av {
		ad = av
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(au+28)))
	if bm == 0 {
		ad = av
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	K = dA
	goto aM
aJ:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(dF))) = aa
	goto aK
}
func Fn8829(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, a5, a6, a7, a8, a9, f, ba, bb, bc, bd, be, bf, bg, bh, d int32
	var H, I, al, z, am, an, J, bi, bj, bk, bl, bm, bn, bo, j, bp int32
	var bq, K, ao, br, bs, A, k, L, bt, bu, ap, bv, bw, g, N, h int32
	var bx, aq, ar, by, bz, bA, bB, bC, O, bD, bE, bF, P, Q, R, bG int32
	var bH, bI, bJ, bK, bL, bM, as, bN, B, bO, at, bP, bQ, au, bR, bS int32
	var bT, bU, bV, bW, bX, S, bY, bZ, b0, av, b1, c, b2, C, b3, T int32
	var D, b4, aw, b5, b6, ax, b7, ay, az, v, b8, b9, ca, aA, cb, aB int32
	var E, aC, aD, cc, aE, U, cd, ce, aF, w, cf, aG, l, aH, V, W int32
	var x, X, n, aI, y, cg, ch, aJ, o, aK, aL, Y, aM, Z, aN, aO int32
	var aa, ab, aP, aQ, ac, ad, ae, ci, cj, ck, af, cl, aR, ag, ah, ai int32
	var aj, cm, cn, F, co, cp, cq, aS, aT, aU, aV, aW, cr, aX, cs, ct int32
	var cu, cv, cw, cx, cy, aY, cz, cA, cB, cC, cD, cE, cF, aZ, cG, cH int32
	var a0, a1, ak, cI, a2, a3, cJ, cK, cL, cM, cN, cO, cP, a4, cQ, cR int32
	var cS, cT, cU, cV, cW, p, q, r, s, t, u, cX, cY, cZ, c0, c1 int32
	var c2, i, c3, c4, c5 int32
	var G int64
	e = 0
	a5 = m.G1
	if a5 == 2 {
		goto e
	}
	d = l0
	H = l1
	I = e
	al = e
	z = e
	am = e
	an = e
	J = e
f:
	bi = m.G1
	if bi == 2 {
		goto g
	}
	j = e
h:
	bp = m.G1
	if bp == 0 {
		goto i
	}
	A = al
	k = am
	L = an
j:
	bt = m.G1
	if bt == 0 {
		goto k
	}
	g = I
	N = A
	h = J
l:
	bx = m.G1
	aq = 0
	if base.B2i32(bx == aq)|base.B2i32(j == aq) != 0 {
		goto m
	}
	c = z
n:
	b2 = m.G1
	if b2 != 0 {
		goto o
	}
	C = base.B2i32(g == 0)
p:
	b3 = m.G1
	if b3 == 0 {
		goto q
	}
	D = C
r:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
t:
	b6 = m.G1
	if b6 == 0 {
		v = D
		goto b
	}
	ax = D
u:
	b7 = m.G1
	if b7 == 0 {
		goto v
	}
	az = ax
w:
	v = az
b:
	b8 = m.G1
	b9 = m.G1
	if b9 != 0 {
		goto x
	}
	ca = 2
	*(*uint8)(unsafe.Add(a, uint32(c+16))) = uint8(ca)
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aA
	cb = *(*int32)(unsafe.Add(a, uint32(k+28)))
	aB = *(*int32)(unsafe.Add(a, uint32(cb+156)))
	E = aB
	aC = base.B2i32(aB == aA)
y:
	if aC != 0 {
		goto z
	}
	aD = 1
A:
	if aD != 0 {
		goto B
	}
	w = c
C:
	cf = m.G1
	if cf == 0 {
		goto D
	}
	ac = d
	ad = E
	ae = v
E:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
	af = ad
G:
	cl = m.G1
	if cl == 0 {
		goto H
	}
	aR = ac
	ag = af
	ah = ae
	ai = w
	aj = h
I:
	cm = m.G1
	if cm == 0 {
		goto J
	}
	F = aR
K:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(j == 4) != 0 {
		goto L
	}
M:
	cq = m.G1
	if cq == 0 {
		goto N
	}
	aS = F
	aT = ag
	aU = ah
	aV = ai
	aW = aj
O:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(j == 5) != 0 {
		goto P
	}
Q:
	cW = m.G1
	if cW == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 32
	a9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	be = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = ba
	H = bh
	I = bb
	al = bc
	z = bd
	am = be
	an = bf
	J = bg
	goto f
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = u
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 32
	m.StepsLeft = b
	return 0
g:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	j = bo
	goto h
i:
	bq = m.G0
	K = bq - 16
	m.G0 = K
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ao
	br = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br+84))))
	A = bs & 31
	k = ao
	L = K
	goto j
k:
	if A != 0 {
		aR = d
		ag = I
		ah = A
		ai = z
		aj = J
		goto I
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k+28)))
	ap = bu + 152
	bv = *(*int32)(unsafe.Add(a, uint32(ap)))
	bw = *(*int32)(unsafe.Add(a, _consts[93]))
	g = bw
	N = ap
	h = bv
	goto l
m:
	ar = 2
	by = m.G1
	if by == ar {
		goto S
	}
	P = 1
	Q = ar
	R = 20
T:
	bG = m.G1
	if bG == 2 {
		goto U
	}
	as = 0
V:
	bN = m.G1
	if bN == 0 {
		goto W
	}
	B = P
X:
	bO = m.G1
	at = 0
	if base.B2i32(bO == at)|base.B2i32(as == at) != 0 {
		goto Y
	}
	au = B
Z:
	bR = m.G1
	if bR == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b1 = m.G1
	if b1 == 1 {
		p = d
		q = g
		r = N
		s = z
		t = h
		u = 0
		goto a
	}
	c = av
	goto n
S:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	bE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = bD
	Q = bE
	R = bF
	goto T
ab:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(S))) = B
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 12
	av = 0
	goto c
U:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	as = bM
	goto V
W:
	B = P<<12 | 0 | 26
	goto X
Y:
	m.StepsLeft = b - 1
	bP = Fn4432(m, Q, B, R)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto ab
	}
	au = bP
	goto Z
aa:
	av = au
	goto c
o:
	C = N
	goto p
q:
	if C != 0 {
		ax = C
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = g
	T = g & 3
	if T != 0 {
		v = T
		goto b
	}
	D = T
	goto r
s:
	m.StepsLeft = b - 1
	Fn4436(m, c, g)
	a = m.M
	b = m.StepsLeft
	aw = 1
	b5 = m.G1
	if b5 == aw {
		p = d
		q = g
		r = D
		s = c
		t = h
		u = aw
		goto a
	}
	goto t
v:
	ay = c + 8
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = ay
	goto w
x:
	E = g
	aC = v
	goto y
z:
	aD = b8
	goto A
B:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(j == 2) != 0 {
		goto ac
	}
	aF = c
ad:
	w = aF
	goto C
ac:
	aE = 2
	U = 0
	m.StepsLeft = b - 1
	cd = Fn8559(m, E, aE, U, c, U, U)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		p = d
		q = E
		r = v
		s = c
		t = h
		u = aE
		goto a
	}
	aF = cd
	goto ad
D:
	aG = 8
	l = *(*int32)(unsafe.Add(a, uint32(k+aG)))
	aH = 28
	V = l - aH
	W = 4
	x = *(*int32)(unsafe.Add(a, uint32(l+W)))
	X = *(*int32)(unsafe.Add(a, uint32(d+W)))
	n = *(*int32)(unsafe.Add(a, uint32(X+aG)))
	aI = 2
	y = x + n<<(uint(aI)%32)
	cg = *(*int32)(unsafe.Add(a, uint32(X+W)))
	if uint32(V) <= uint32(y+cg<<(uint(aI)%32)+aH) {
		aS = d
		aT = n
		aU = x
		aV = w
		aW = h
		goto O
	}
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if n <= 0 {
		goto d
	}
	aJ = n & 7
	if 8 <= uint32(n) {
		goto ae
	}
	aM = e
af:
	Z = aM<<2 + x
	aN = aJ
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 2
	aO = aN - 1
	if aO != 0 {
		Z = Z + 4
		aN = aO
		goto ag
	}
d:
	*(*int32)(unsafe.Add(a, uint32(y))) = w
	aa = 8
	ab = y + aa
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1145307171
	*(*int32)(unsafe.Add(a, uint32(y+4))) = H | 1
	*(*int64)(unsafe.Add(a, uint32(l-aa))) = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = ch
	aP = 12
	*(*int32)(unsafe.Add(a, uint32(l-aP))) = ab
	*(*int32)(unsafe.Add(a, uint32(l-20))) = d
	*(*int32)(unsafe.Add(a, uint32(l-24))) = y + aP
	*(*int32)(unsafe.Add(a, uint32(l-16))) = h
	aQ = k + aa
	*(*int32)(unsafe.Add(a, uint32(aQ))) = V
	ac = aQ
	ad = ab
	ae = x
	goto E
ae:
	o = x
	aK = e
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 8589934594
	*(*int64)(unsafe.Add(a, uint32(o))) = G
	*(*int64)(unsafe.Add(a, uint32(o+24))) = G
	*(*int64)(unsafe.Add(a, uint32(o+16))) = G
	aL = 8
	*(*int64)(unsafe.Add(a, uint32(o+aL))) = G
	Y = aK + aL
	if n&2147483640 != Y {
		o = o + 32
		aK = Y
		goto ah
	}
	if aJ == 0 {
		goto d
	}
	aM = Y
	goto af
F:
	m.StepsLeft = b - 1
	cj = Fn8610(m, k)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		p = ac
		q = ad
		r = ae
		s = w
		t = h
		u = 3
		goto a
	}
	af = cj
	goto G
H:
	m.G0 = L + 16
	m.StepsLeft = b
	return af
J:
	cn = *(*int32)(unsafe.Add(a, _consts[80]))
	F = cn
	goto K
L:
	m.StepsLeft = b - 1
	Fn3962(m, F, 16888984, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		p = F
		q = ag
		r = ah
		s = ai
		t = aj
		u = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aX = 0
	cs = m.G1
	if cs == 2 {
		goto ai
	}
	aY = aX
aj:
	cz = m.G1
	if cz == 2 {
		goto ak
	}
	aZ = aX
al:
	cG = m.G1
	if cG == 0 {
		goto am
	}
	ak = aY
an:
	cI = m.G1
	a2 = 0
	if base.B2i32(cI == a2)|base.B2i32(aZ == a2) != 0 {
		goto ao
	}
ap:
	cK = m.G1
	if cK == 0 {
		goto aq
	}
ar:
	cV = m.G1
	if cV == 1 {
		p = aS
		q = aT
		r = aU
		s = aV
		t = aW
		u = 5
		goto a
	}
	goto Q
ai:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aY = cy
	goto aj
as:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	a4 = 4
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + a4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = ak
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + a4
	goto ar
ak:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aZ = cF
	goto al
am:
	cH = m.G0
	a0 = cH - 16
	m.G0 = a0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = a1
	ak = a1
	goto an
ao:
	a3 = 1
	m.StepsLeft = b - 1
	Fn8566(m, ak, a3)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == a3 {
		goto as
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9394(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var b, a4, a5, a6, a7, a8, d, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, c, j, ap, aq, J, K, L, N, t, O, u, bk, bl, bm int32
	var bn, bo, bp, bq, v, br, bs, ar, bt, w, g, bu, as, bv, at, au int32
	var x, av, bw, aw, bx, by, k, l, y, z, q, r, s, bz, bA, ax int32
	var bB, A, B, C, bC, ay, bD, bE, bF, bG, bH, D, bI, bJ, bK, bL int32
	var E, P, Q, R, bM, bN, bO, bP, bQ, bR, bS, bT, az, aA, bU, bV int32
	var aB, bW, bX, bY, bZ, b0, b1, b2, F, b3, b4, b5, aC, b6, S, b7 int32
	var aD, aE, T, G, U, V, W, b8, b9, ca, cb, cc, cd, ce, n, cf int32
	var cg, ch, ci, cj, ck, X, aF, H, Y, Z, aa, cl, cm, cn, co, cp int32
	var cq, cr, aG, cs, aH, h, aI, ct, cu, ab, aJ, aK, I, cv, aL, cw int32
	var cx, aM, i, cy, cz, cA, cB, cC, cD, cE, cF, o, cG, cH, cI, aN int32
	var aO, cJ, ac, cK, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, cL, aZ int32
	var cM, cN, cO, cP, cQ, cR, cS, a0, cT, cU, cV, cW, cX, cY, cZ, a1 int32
	var c0, c1, p, ad, c2, a2, c3, c4, c5, c6, c7, c8, c9, da, a3, db int32
	var dc, dd, de, df, dg, dh, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, di, dj, dk, dl, dm, dn, e, do, dp, dq int32
	var dr, ds int64
	_ = c3
	b = 0
	a4 = m.G1
	if a4 == 2 {
		goto e
	}
	c = l0
	j = l1
	ap = b
	aq = b
	J = b
	K = b
	L = b
	N = b
	t = b
	O = b
	u = b
f:
	bk = m.G1
	if bk == 2 {
		goto g
	}
	v = b
h:
	br = m.G1
	if br == 0 {
		goto i
	}
	w = ap
	g = aq
j:
	bu = m.G1
	if bu == 0 {
		goto k
	}
	k = j
	l = w
	y = J
	z = K
	q = L
	r = N
	s = O
l:
	bz = m.G1
	if bz == 0 {
		goto m
	}
	A = z
	B = t
	C = u
n:
	bC = m.G1
	ay = 0
	if base.B2i32(bC == ay)|base.B2i32(v == ay) != 0 {
		goto o
	}
	S = y
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	aE = c
r:
	T = aE
	G = S
	U = A
	V = B
	W = C
s:
	b8 = m.G1
	if b8 == 0 {
		goto t
	}
u:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(v == 1) != 0 {
		goto v
	}
	ac = T
w:
	cK = m.G1
	if cK == 0 {
		goto x
	}
	aP = ac
	aQ = k
	aR = l
	aS = G
	aT = U
	aU = q
	aV = r
	aW = V
	aX = s
	aY = W
y:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(v == 2) != 0 {
		goto z
	}
A:
	dh = m.G1
	if dh == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 44
	a8 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	be = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = a9
	j = bj
	ap = ba
	aq = bb
	J = bc
	K = bd
	L = be
	N = bf
	t = bi
	O = bg
	u = bh
	goto f
a:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = ao
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = al
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 44
	m.StepsLeft = f
	return 0
g:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	v = bq
	goto h
i:
	bs = m.G0
	ar = bs - 16
	m.G0 = ar
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	w = base.B2i32(bt != 41)
	g = ar
	goto j
k:
	if w != 0 {
		aP = c
		aQ = j
		aR = w
		aS = J
		aT = K
		aU = L
		aV = N
		aW = t
		aX = O
		aY = u
		goto y
	}
	as = c + 28
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bv + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	au = *(*int32)(unsafe.Add(a, uint32(j+8)))
	x = *(*int32)(unsafe.Add(a, uint32(j+4)))
	av = au - x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = av
	bw = *(*int32)(unsafe.Add(a, uint32(c+172)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x - bw
	aw = c + 32
	bx = *(*int32)(unsafe.Add(a, uint32(aw)))
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	k = x
	l = au
	y = av
	z = base.B2i32(bx != x)
	q = at
	r = by
	s = aw
	goto l
m:
	if z != 0 {
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if bA == l {
		ax = c + 40
		bB = *(*int32)(unsafe.Add(a, uint32(ax)))
		T = ax
		G = bB
		U = z
		V = t
		W = u
		goto s
	}
C:
	A = c + 40
	B = c + 364
	C = c + 4
	goto n
o:
	bD = m.G1
	if bD == 2 {
		goto D
	}
	E = C
	P = B
	Q = k
	R = y
E:
	bM = m.G1
	bN = m.G1
	if bN == 2 {
		goto F
	}
	az = 0
G:
	if base.B2i32(bM == 0)|base.B2i32(az == 0) != 0 {
		goto H
	}
	aB = E
I:
	bW = m.G1
	if bW == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b6 = m.G1
	if b6 == 1 {
		ae = c
		af = k
		ag = l
		ah = y
		ai = A
		aj = q
		ak = r
		al = B
		am = s
		an = C
		ao = 0
		goto a
	}
	S = aC
	goto p
D:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 16
	bH = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bI
	P = bJ
	Q = bK
	R = bL
	goto E
K:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aA
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = R
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	aC = 0
	goto b
F:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	az = bT
	goto G
H:
	aA = 0
	m.StepsLeft = f - 1
	bU = Fn9189(m, E, P, Q, R, aA)
	a = m.M
	f = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto K
	}
	aB = bU
	goto I
J:
	aC = aB
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(A))) = S
	aD = c + 36
	*(*int32)(unsafe.Add(a, uint32(aD))) = l
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	aE = aD
	goto r
t:
	dr = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = dr
	goto u
v:
	ca = m.G1
	if ca == 2 {
		goto L
	}
	X = G
	aF = b
	H = r
	Y = q
	Z = g
	aa = b
M:
	cl = m.G1
	if cl == 2 {
		goto N
	}
	aG = b
O:
	cs = m.G1
	if cs == 0 {
		goto P
	}
	h = aF
	aI = b
Q:
	ct = m.G1
	if ct == 0 {
		goto R
	}
S:
	cv = m.G1
	aL = 0
	if base.B2i32(cv == aL)|base.B2i32(aG == aL) != 0 {
		goto T
	}
	aM = h
U:
	i = aM
V:
	cy = m.G1
	if cy == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aO = 1
	cJ = m.G1
	if cJ == aO {
		ae = T
		af = k
		ag = l
		ah = G
		ai = U
		aj = q
		ak = r
		al = V
		am = s
		an = W
		ao = aO
		goto a
	}
	ac = aN
	goto w
L:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 24
	ce = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	cg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(n)+16))
	X = ck
	aF = ci
	H = cf
	Y = cj
	Z = ch
	aa = cg
	goto M
X:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = h
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 24
	aN = 0
	goto c
N:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aG = cr
	goto O
P:
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	h = aH
	aI = base.B2i32(aH == 0)
	goto Q
R:
	if aI != 0 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aJ = cu - ab
	aK = h + ab
	I = (-12 - aK) & 3
	if uint32(aJ) < uint32(I) {
		goto d
	}
	if !(uint32(aJ-I) < 20) {
		*(*int32)(unsafe.Add(a, uint32(h+8))) = I + ab + 20
		i = I + (aK + 12)
		goto V
	}
d:
	goto S
T:
	m.StepsLeft = f - 1
	cw = Fn9150(m, H, 20, 4)
	a = m.M
	f = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto X
	}
	aM = cw
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(aa)
	cz = 30
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cz)
	ds = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ds
	aN = i
	goto c
x:
	m.G0 = g + 16
	m.StepsLeft = f
	return ac
z:
	aZ = 0
	cM = m.G1
	if cM == 2 {
		goto Y
	}
	a0 = aZ
Z:
	cT = m.G1
	if cT == 2 {
		goto aa
	}
	a1 = aZ
ab:
	c0 = m.G1
	if c0 == 0 {
		goto ac
	}
	ad = a0
ad:
	c2 = m.G1
	a2 = 0
	if base.B2i32(c2 == a2)|base.B2i32(a1 == a2) != 0 {
		goto ae
	}
af:
	c5 = m.G1
	if c5 == 0 {
		goto ag
	}
ah:
	dg = m.G1
	if dg == 1 {
		ae = aP
		af = aQ
		ag = aR
		ah = aS
		ai = aT
		aj = aU
		ak = aV
		al = aW
		am = aX
		an = aY
		ao = 2
		goto a
	}
	goto A
Y:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	a0 = cS
	goto Z
ai:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + a3
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = ad
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + a3
	goto ah
aa:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	a1 = cZ
	goto ab
ac:
	c1 = m.G0
	p = c1 - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 3717
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16870310
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16908044
	*(*int32)(unsafe.Add(a, uint32(p))) = 16929075
	ad = p
	goto ad
ae:
	m.StepsLeft = f - 1
	c3 = Fn9792(m, 18700336, 17010044, ad)
	a = m.M
	f = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto ai
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9398(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var b, a4, a5, a6, a7, a8, d, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, c, j, ap, aq, J, K, L, N, t, O, u, bk, bl, bm int32
	var bn, bo, bp, bq, v, br, bs, ar, bt, w, g, bu, as, bv, at, au int32
	var x, av, bw, aw, bx, by, k, l, y, z, q, r, s, bz, bA, ax int32
	var bB, A, B, C, bC, ay, bD, bE, bF, bG, bH, D, bI, bJ, bK, bL int32
	var E, P, Q, R, bM, bN, bO, bP, bQ, bR, bS, bT, az, aA, bU, bV int32
	var aB, bW, bX, bY, bZ, b0, b1, b2, F, b3, b4, b5, aC, b6, S, b7 int32
	var aD, aE, T, G, U, V, W, b8, b9, ca, cb, cc, cd, ce, n, cf int32
	var cg, ch, ci, cj, ck, X, aF, H, Y, Z, aa, cl, cm, cn, co, cp int32
	var cq, cr, aG, cs, aH, h, aI, ct, cu, ab, aJ, aK, I, cv, aL, cw int32
	var cx, aM, i, cy, cz, cA, cB, cC, cD, cE, cF, o, cG, cH, cI, aN int32
	var aO, cJ, ac, cK, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, cL, aZ int32
	var cM, cN, cO, cP, cQ, cR, cS, a0, cT, cU, cV, cW, cX, cY, cZ, a1 int32
	var c0, c1, p, ad, c2, a2, c3, c4, c5, c6, c7, c8, c9, da, a3, db int32
	var dc, dd, de, df, dg, dh, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, di, dj, dk, dl, dm, dn, e, do, dp, dq int32
	var dr, ds int64
	_ = c3
	b = 0
	a4 = m.G1
	if a4 == 2 {
		goto e
	}
	c = l0
	j = l1
	ap = b
	aq = b
	J = b
	K = b
	L = b
	N = b
	t = b
	O = b
	u = b
f:
	bk = m.G1
	if bk == 2 {
		goto g
	}
	v = b
h:
	br = m.G1
	if br == 0 {
		goto i
	}
	w = ap
	g = aq
j:
	bu = m.G1
	if bu == 0 {
		goto k
	}
	k = j
	l = w
	y = J
	z = K
	q = L
	r = N
	s = O
l:
	bz = m.G1
	if bz == 0 {
		goto m
	}
	A = z
	B = t
	C = u
n:
	bC = m.G1
	ay = 0
	if base.B2i32(bC == ay)|base.B2i32(v == ay) != 0 {
		goto o
	}
	S = y
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	aE = c
r:
	T = aE
	G = S
	U = A
	V = B
	W = C
s:
	b8 = m.G1
	if b8 == 0 {
		goto t
	}
u:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(v == 1) != 0 {
		goto v
	}
	ac = T
w:
	cK = m.G1
	if cK == 0 {
		goto x
	}
	aP = ac
	aQ = k
	aR = l
	aS = G
	aT = U
	aU = q
	aV = r
	aW = V
	aX = s
	aY = W
y:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(v == 2) != 0 {
		goto z
	}
A:
	dh = m.G1
	if dh == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 44
	a8 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	be = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = a9
	j = bj
	ap = ba
	aq = bb
	J = bc
	K = bd
	L = be
	N = bf
	t = bi
	O = bg
	u = bh
	goto f
a:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = ao
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = al
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 44
	m.StepsLeft = f
	return 0
g:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	v = bq
	goto h
i:
	bs = m.G0
	ar = bs - 16
	m.G0 = ar
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	w = base.B2i32(bt != 26)
	g = ar
	goto j
k:
	if w != 0 {
		aP = c
		aQ = j
		aR = w
		aS = J
		aT = K
		aU = L
		aV = N
		aW = t
		aX = O
		aY = u
		goto y
	}
	as = c + 28
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bv + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	au = *(*int32)(unsafe.Add(a, uint32(j+8)))
	x = *(*int32)(unsafe.Add(a, uint32(j+4)))
	av = au - x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = av
	bw = *(*int32)(unsafe.Add(a, uint32(c+172)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x - bw
	aw = c + 32
	bx = *(*int32)(unsafe.Add(a, uint32(aw)))
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	k = x
	l = au
	y = av
	z = base.B2i32(bx != x)
	q = at
	r = by
	s = aw
	goto l
m:
	if z != 0 {
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if bA == l {
		ax = c + 40
		bB = *(*int32)(unsafe.Add(a, uint32(ax)))
		T = ax
		G = bB
		U = z
		V = t
		W = u
		goto s
	}
C:
	A = c + 40
	B = c + 364
	C = c + 4
	goto n
o:
	bD = m.G1
	if bD == 2 {
		goto D
	}
	E = C
	P = B
	Q = k
	R = y
E:
	bM = m.G1
	bN = m.G1
	if bN == 2 {
		goto F
	}
	az = 0
G:
	if base.B2i32(bM == 0)|base.B2i32(az == 0) != 0 {
		goto H
	}
	aB = E
I:
	bW = m.G1
	if bW == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b6 = m.G1
	if b6 == 1 {
		ae = c
		af = k
		ag = l
		ah = y
		ai = A
		aj = q
		ak = r
		al = B
		am = s
		an = C
		ao = 0
		goto a
	}
	S = aC
	goto p
D:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 16
	bH = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bI
	P = bJ
	Q = bK
	R = bL
	goto E
K:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aA
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = R
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	aC = 0
	goto b
F:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	az = bT
	goto G
H:
	aA = 0
	m.StepsLeft = f - 1
	bU = Fn9189(m, E, P, Q, R, aA)
	a = m.M
	f = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto K
	}
	aB = bU
	goto I
J:
	aC = aB
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(A))) = S
	aD = c + 36
	*(*int32)(unsafe.Add(a, uint32(aD))) = l
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	aE = aD
	goto r
t:
	dr = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = dr
	goto u
v:
	ca = m.G1
	if ca == 2 {
		goto L
	}
	X = G
	aF = b
	H = r
	Y = q
	Z = g
	aa = b
M:
	cl = m.G1
	if cl == 2 {
		goto N
	}
	aG = b
O:
	cs = m.G1
	if cs == 0 {
		goto P
	}
	h = aF
	aI = b
Q:
	ct = m.G1
	if ct == 0 {
		goto R
	}
S:
	cv = m.G1
	aL = 0
	if base.B2i32(cv == aL)|base.B2i32(aG == aL) != 0 {
		goto T
	}
	aM = h
U:
	i = aM
V:
	cy = m.G1
	if cy == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aO = 1
	cJ = m.G1
	if cJ == aO {
		ae = T
		af = k
		ag = l
		ah = G
		ai = U
		aj = q
		ak = r
		al = V
		am = s
		an = W
		ao = aO
		goto a
	}
	ac = aN
	goto w
L:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 24
	ce = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	cg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(n)+16))
	X = ck
	aF = ci
	H = cf
	Y = cj
	Z = ch
	aa = cg
	goto M
X:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = h
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 24
	aN = 0
	goto c
N:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aG = cr
	goto O
P:
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	h = aH
	aI = base.B2i32(aH == 0)
	goto Q
R:
	if aI != 0 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aJ = cu - ab
	aK = h + ab
	I = (-12 - aK) & 3
	if uint32(aJ) < uint32(I) {
		goto d
	}
	if !(uint32(aJ-I) < 20) {
		*(*int32)(unsafe.Add(a, uint32(h+8))) = I + ab + 20
		i = I + (aK + 12)
		goto V
	}
d:
	goto S
T:
	m.StepsLeft = f - 1
	cw = Fn9150(m, H, 20, 4)
	a = m.M
	f = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto X
	}
	aM = cw
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(aa)
	cz = 10
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cz)
	ds = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ds
	aN = i
	goto c
x:
	m.G0 = g + 16
	m.StepsLeft = f
	return ac
z:
	aZ = 0
	cM = m.G1
	if cM == 2 {
		goto Y
	}
	a0 = aZ
Z:
	cT = m.G1
	if cT == 2 {
		goto aa
	}
	a1 = aZ
ab:
	c0 = m.G1
	if c0 == 0 {
		goto ac
	}
	ad = a0
ad:
	c2 = m.G1
	a2 = 0
	if base.B2i32(c2 == a2)|base.B2i32(a1 == a2) != 0 {
		goto ae
	}
af:
	c5 = m.G1
	if c5 == 0 {
		goto ag
	}
ah:
	dg = m.G1
	if dg == 1 {
		ae = aP
		af = aQ
		ag = aR
		ah = aS
		ai = aT
		aj = aU
		ak = aV
		al = aW
		am = aX
		an = aY
		ao = 2
		goto a
	}
	goto A
Y:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	a0 = cS
	goto Z
ai:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + a3
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = ad
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + a3
	goto ah
aa:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	a1 = cZ
	goto ab
ac:
	c1 = m.G0
	p = c1 - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 2769
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16870383
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16908044
	*(*int32)(unsafe.Add(a, uint32(p))) = 16933519
	ad = p
	goto ad
ae:
	m.StepsLeft = f - 1
	c3 = Fn9792(m, 18700336, 17010044, ad)
	a = m.M
	f = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto ai
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9399(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var b, a4, a5, a6, a7, a8, d, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, c, j, ap, aq, J, K, L, N, t, O, u, bk, bl, bm int32
	var bn, bo, bp, bq, v, br, bs, ar, bt, w, g, bu, as, bv, at, au int32
	var x, av, bw, aw, bx, by, k, l, y, z, q, r, s, bz, bA, ax int32
	var bB, A, B, C, bC, ay, bD, bE, bF, bG, bH, D, bI, bJ, bK, bL int32
	var E, P, Q, R, bM, bN, bO, bP, bQ, bR, bS, bT, az, aA, bU, bV int32
	var aB, bW, bX, bY, bZ, b0, b1, b2, F, b3, b4, b5, aC, b6, S, b7 int32
	var aD, aE, T, G, U, V, W, b8, b9, ca, cb, cc, cd, ce, n, cf int32
	var cg, ch, ci, cj, ck, X, aF, H, Y, Z, aa, cl, cm, cn, co, cp int32
	var cq, cr, aG, cs, aH, h, aI, ct, cu, ab, aJ, aK, I, cv, aL, cw int32
	var cx, aM, i, cy, cz, cA, cB, cC, cD, cE, cF, o, cG, cH, cI, aN int32
	var aO, cJ, ac, cK, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, cL, aZ int32
	var cM, cN, cO, cP, cQ, cR, cS, a0, cT, cU, cV, cW, cX, cY, cZ, a1 int32
	var c0, c1, p, ad, c2, a2, c3, c4, c5, c6, c7, c8, c9, da, a3, db int32
	var dc, dd, de, df, dg, dh, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, di, dj, dk, dl, dm, dn, e, do, dp, dq int32
	var dr, ds int64
	_ = c3
	b = 0
	a4 = m.G1
	if a4 == 2 {
		goto e
	}
	c = l0
	j = l1
	ap = b
	aq = b
	J = b
	K = b
	L = b
	N = b
	t = b
	O = b
	u = b
f:
	bk = m.G1
	if bk == 2 {
		goto g
	}
	v = b
h:
	br = m.G1
	if br == 0 {
		goto i
	}
	w = ap
	g = aq
j:
	bu = m.G1
	if bu == 0 {
		goto k
	}
	k = j
	l = w
	y = J
	z = K
	q = L
	r = N
	s = O
l:
	bz = m.G1
	if bz == 0 {
		goto m
	}
	A = z
	B = t
	C = u
n:
	bC = m.G1
	ay = 0
	if base.B2i32(bC == ay)|base.B2i32(v == ay) != 0 {
		goto o
	}
	S = y
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	aE = c
r:
	T = aE
	G = S
	U = A
	V = B
	W = C
s:
	b8 = m.G1
	if b8 == 0 {
		goto t
	}
u:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(v == 1) != 0 {
		goto v
	}
	ac = T
w:
	cK = m.G1
	if cK == 0 {
		goto x
	}
	aP = ac
	aQ = k
	aR = l
	aS = G
	aT = U
	aU = q
	aV = r
	aW = V
	aX = s
	aY = W
y:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(v == 2) != 0 {
		goto z
	}
A:
	dh = m.G1
	if dh == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 44
	a8 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	be = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = a9
	j = bj
	ap = ba
	aq = bb
	J = bc
	K = bd
	L = be
	N = bf
	t = bi
	O = bg
	u = bh
	goto f
a:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = ao
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = al
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 44
	m.StepsLeft = f
	return 0
g:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	v = bq
	goto h
i:
	bs = m.G0
	ar = bs - 16
	m.G0 = ar
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	w = base.B2i32(bt != 71)
	g = ar
	goto j
k:
	if w != 0 {
		aP = c
		aQ = j
		aR = w
		aS = J
		aT = K
		aU = L
		aV = N
		aW = t
		aX = O
		aY = u
		goto y
	}
	as = c + 28
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bv + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	au = *(*int32)(unsafe.Add(a, uint32(j+8)))
	x = *(*int32)(unsafe.Add(a, uint32(j+4)))
	av = au - x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = av
	bw = *(*int32)(unsafe.Add(a, uint32(c+172)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x - bw
	aw = c + 32
	bx = *(*int32)(unsafe.Add(a, uint32(aw)))
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	k = x
	l = au
	y = av
	z = base.B2i32(bx != x)
	q = at
	r = by
	s = aw
	goto l
m:
	if z != 0 {
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if bA == l {
		ax = c + 40
		bB = *(*int32)(unsafe.Add(a, uint32(ax)))
		T = ax
		G = bB
		U = z
		V = t
		W = u
		goto s
	}
C:
	A = c + 40
	B = c + 364
	C = c + 4
	goto n
o:
	bD = m.G1
	if bD == 2 {
		goto D
	}
	E = C
	P = B
	Q = k
	R = y
E:
	bM = m.G1
	bN = m.G1
	if bN == 2 {
		goto F
	}
	az = 0
G:
	if base.B2i32(bM == 0)|base.B2i32(az == 0) != 0 {
		goto H
	}
	aB = E
I:
	bW = m.G1
	if bW == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b6 = m.G1
	if b6 == 1 {
		ae = c
		af = k
		ag = l
		ah = y
		ai = A
		aj = q
		ak = r
		al = B
		am = s
		an = C
		ao = 0
		goto a
	}
	S = aC
	goto p
D:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 16
	bH = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bI
	P = bJ
	Q = bK
	R = bL
	goto E
K:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aA
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = R
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	aC = 0
	goto b
F:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	az = bT
	goto G
H:
	aA = 0
	m.StepsLeft = f - 1
	bU = Fn9189(m, E, P, Q, R, aA)
	a = m.M
	f = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto K
	}
	aB = bU
	goto I
J:
	aC = aB
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(A))) = S
	aD = c + 36
	*(*int32)(unsafe.Add(a, uint32(aD))) = l
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	aE = aD
	goto r
t:
	dr = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = dr
	goto u
v:
	ca = m.G1
	if ca == 2 {
		goto L
	}
	X = G
	aF = b
	H = r
	Y = q
	Z = g
	aa = b
M:
	cl = m.G1
	if cl == 2 {
		goto N
	}
	aG = b
O:
	cs = m.G1
	if cs == 0 {
		goto P
	}
	h = aF
	aI = b
Q:
	ct = m.G1
	if ct == 0 {
		goto R
	}
S:
	cv = m.G1
	aL = 0
	if base.B2i32(cv == aL)|base.B2i32(aG == aL) != 0 {
		goto T
	}
	aM = h
U:
	i = aM
V:
	cy = m.G1
	if cy == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aO = 1
	cJ = m.G1
	if cJ == aO {
		ae = T
		af = k
		ag = l
		ah = G
		ai = U
		aj = q
		ak = r
		al = V
		am = s
		an = W
		ao = aO
		goto a
	}
	ac = aN
	goto w
L:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 24
	ce = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	cg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(n)+16))
	X = ck
	aF = ci
	H = cf
	Y = cj
	Z = ch
	aa = cg
	goto M
X:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = h
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 24
	aN = 0
	goto c
N:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aG = cr
	goto O
P:
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	h = aH
	aI = base.B2i32(aH == 0)
	goto Q
R:
	if aI != 0 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aJ = cu - ab
	aK = h + ab
	I = (-12 - aK) & 3
	if uint32(aJ) < uint32(I) {
		goto d
	}
	if !(uint32(aJ-I) < 20) {
		*(*int32)(unsafe.Add(a, uint32(h+8))) = I + ab + 20
		i = I + (aK + 12)
		goto V
	}
d:
	goto S
T:
	m.StepsLeft = f - 1
	cw = Fn9150(m, H, 20, 4)
	a = m.M
	f = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto X
	}
	aM = cw
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(aa)
	cz = 80
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cz)
	ds = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ds
	aN = i
	goto c
x:
	m.G0 = g + 16
	m.StepsLeft = f
	return ac
z:
	aZ = 0
	cM = m.G1
	if cM == 2 {
		goto Y
	}
	a0 = aZ
Z:
	cT = m.G1
	if cT == 2 {
		goto aa
	}
	a1 = aZ
ab:
	c0 = m.G1
	if c0 == 0 {
		goto ac
	}
	ad = a0
ad:
	c2 = m.G1
	a2 = 0
	if base.B2i32(c2 == a2)|base.B2i32(a1 == a2) != 0 {
		goto ae
	}
af:
	c5 = m.G1
	if c5 == 0 {
		goto ag
	}
ah:
	dg = m.G1
	if dg == 1 {
		ae = aP
		af = aQ
		ag = aR
		ah = aS
		ai = aT
		aj = aU
		ak = aV
		al = aW
		am = aX
		an = aY
		ao = 2
		goto a
	}
	goto A
Y:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	a0 = cS
	goto Z
ai:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + a3
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = ad
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + a3
	goto ah
aa:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	a1 = cZ
	goto ab
ac:
	c1 = m.G0
	p = c1 - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 4964
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16870345
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16908044
	*(*int32)(unsafe.Add(a, uint32(p))) = 16929130
	ad = p
	goto ad
ae:
	m.StepsLeft = f - 1
	c3 = Fn9792(m, 18700336, 17010044, ad)
	a = m.M
	f = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto ai
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, av, aw, ax, ay, az, f, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var e, o, l, p, W, X, C, q, r, aJ, aK, aL, aM, aN, aO, aP int32
	var s, aQ, Y, Z, b, D, aR, aa, ab, aS, aT, n, aU, t, aV, aW int32
	var aX, u, v, w, x, aY, ac, aZ, ad, ae, af, ag, a0, E, a1, ah int32
	var y, a2, ai, a3, aj, a4, a5, a6, z, F, G, ak, a7, a8, a9, ba int32
	var bb, bc, i, bd, be, bf, bg, bh, bi, bj, bk, H, al, I, A, J int32
	var K, L, N, bl, bm, bn, bo, bp, bq, br, am, bs, an, k, ao, bt int32
	var bu, O, ap, aq, B, bv, ar, bw, bx, as, g, by, bz, bA, bB, bC int32
	var bD, bE, bF, j, bG, bH, bI, at, bJ, au, bK, P, Q, R, S, T int32
	var U, V, bL, bM, bN, bO, bP, bQ, h, bR, bS, bT int32
	var bU, bV, bW, bX int64
	d = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	e = l0
	o = l1
	l = l2
	p = l3
	W = d
	X = d
	C = d
	q = d
	r = d
e:
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	s = d
g:
	aQ = m.G1
	if aQ == 0 {
		goto h
	}
	b = W
	D = X
i:
	aR = m.G1
	aa = 0
	if base.B2i32(aR == aa)|base.B2i32(s == aa) != 0 {
		goto j
	}
	n = D
k:
	aU = m.G1
	if aU != 0 {
		goto l
	}
	t = base.B2i32(n == 0)
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	u = n
	v = t
	w = q
	x = r
o:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
q:
	ad = u
	ae = v
	af = w
	ag = x
r:
	a0 = m.G1
	if a0 == 0 {
		goto s
	}
	z = e
	F = l
	G = ad
	ak = ae
t:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(s == 2) != 0 {
		goto u
	}
	au = z
v:
	bK = m.G1
	if bK == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 36
	az = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = aA
	o = aI
	l = aB
	p = aC
	W = aD
	X = aE
	C = aF
	q = aG
	r = aH
	goto e
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = V
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = U
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 36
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
	s = aP
	goto g
h:
	Y = m.G0
	Z = Y - 32
	m.G0 = Z
	b = Z
	D = Y
	goto i
j:
	ab = 1
	m.StepsLeft = c - 1
	aS = Fn9430(m, e, o, ab)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == ab {
		P = e
		Q = l
		R = D
		S = C
		T = q
		U = r
		V = 0
		goto a
	}
	n = aS
	goto k
l:
	t = C
	goto m
n:
	if t != 0 {
		ad = n
		ae = t
		af = q
		ag = r
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(n+12)))
	u = aX
	v = e + 4
	w = e + 276
	x = aW
	goto o
p:
	m.StepsLeft = c - 1
	Fn9195(m, v, w, x, u, 295)
	a = m.M
	c = m.StepsLeft
	ac = 1
	aZ = m.G1
	if aZ == ac {
		P = e
		Q = l
		R = u
		S = v
		T = w
		U = x
		V = ac
		goto a
	}
	goto q
s:
	E = e + 28
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	ah = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = ah
	y = 8
	a2 = *(*int32)(unsafe.Add(a, uint32(l+y)))
	ai = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2 - ai
	a3 = *(*int32)(unsafe.Add(a, uint32(e+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai - a3
	aj = *(*int32)(unsafe.Add(a, uint32(o+y)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	a4 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	a5 = *(*int32)(unsafe.Add(a, uint32(p+y)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a4 + (a5 - aj)
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	z = a6
	F = b + y
	G = ah
	ak = E
	goto t
u:
	a8 = m.G1
	if a8 == 2 {
		goto x
	}
	H = b
	al = d
	I = p
	A = z
	J = G
	K = F
	L = o
	N = d
y:
	bl = m.G1
	if bl == 2 {
		goto z
	}
	am = d
A:
	bs = m.G1
	if bs == 0 {
		goto B
	}
	k = al
	ao = d
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
E:
	bv = m.G1
	ar = 0
	if base.B2i32(bv == ar)|base.B2i32(am == ar) != 0 {
		goto F
	}
	as = k
G:
	g = as
H:
	by = m.G1
	if by == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bJ = m.G1
	if bJ == 1 {
		P = z
		Q = F
		R = G
		S = ak
		T = af
		U = ag
		V = 2
		goto a
	}
	au = at
	goto v
x:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 32
	bc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	be = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+24))
	H = bk
	al = bi
	I = bh
	A = bd
	J = bj
	K = bf
	L = bg
	N = be
	goto y
J:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = k
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 32
	at = 0
	goto b
z:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	am = br
	goto A
B:
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	k = an
	ao = base.B2i32(an == 0)
	goto C
D:
	if ao != 0 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k+4)))
	O = *(*int32)(unsafe.Add(a, uint32(k+8)))
	ap = bu - O
	aq = k + O
	B = (-12 - aq) & 3
	if uint32(ap) < uint32(B) {
		goto c
	}
	if !(uint32(ap-B) < 32) {
		*(*int32)(unsafe.Add(a, uint32(k+8))) = B + O + 32
		g = B + (aq + 12)
		goto H
	}
c:
	goto E
F:
	m.StepsLeft = c - 1
	bw = Fn9150(m, A, 32, 4)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto J
	}
	as = bw
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(N)
	bz = 4
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bz)
	bW = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bX
	at = g
	goto b
w:
	m.G0 = b + 32
	m.StepsLeft = c
	return au
}
func Fn9437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, av, aw, ax, ay, az, f, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var e, o, l, p, W, X, C, q, r, aJ, aK, aL, aM, aN, aO, aP int32
	var s, aQ, Y, Z, b, D, aR, aa, ab, aS, aT, n, aU, t, aV, aW int32
	var aX, u, v, w, x, aY, ac, aZ, ad, ae, af, ag, a0, E, a1, ah int32
	var y, a2, ai, a3, aj, a4, a5, a6, z, F, G, ak, a7, a8, a9, ba int32
	var bb, bc, i, bd, be, bf, bg, bh, bi, bj, bk, H, al, I, A, J int32
	var K, L, N, bl, bm, bn, bo, bp, bq, br, am, bs, an, k, ao, bt int32
	var bu, O, ap, aq, B, bv, ar, bw, bx, as, g, by, bz, bA, bB, bC int32
	var bD, bE, bF, j, bG, bH, bI, at, bJ, au, bK, P, Q, R, S, T int32
	var U, V, bL, bM, bN, bO, bP, bQ, h, bR, bS, bT int32
	var bU, bV, bW, bX int64
	d = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	e = l0
	o = l1
	l = l2
	p = l3
	W = d
	X = d
	C = d
	q = d
	r = d
e:
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	s = d
g:
	aQ = m.G1
	if aQ == 0 {
		goto h
	}
	b = W
	D = X
i:
	aR = m.G1
	aa = 0
	if base.B2i32(aR == aa)|base.B2i32(s == aa) != 0 {
		goto j
	}
	n = D
k:
	aU = m.G1
	if aU != 0 {
		goto l
	}
	t = base.B2i32(n == 0)
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	u = n
	v = t
	w = q
	x = r
o:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
q:
	ad = u
	ae = v
	af = w
	ag = x
r:
	a0 = m.G1
	if a0 == 0 {
		goto s
	}
	z = e
	F = l
	G = ad
	ak = ae
t:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(s == 2) != 0 {
		goto u
	}
	au = z
v:
	bK = m.G1
	if bK == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 36
	az = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = aA
	o = aI
	l = aB
	p = aC
	W = aD
	X = aE
	C = aF
	q = aG
	r = aH
	goto e
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = V
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = U
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 36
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
	s = aP
	goto g
h:
	Y = m.G0
	Z = Y - 32
	m.G0 = Z
	b = Z
	D = Y
	goto i
j:
	ab = 1
	m.StepsLeft = c - 1
	aS = Fn9430(m, e, o, ab)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == ab {
		P = e
		Q = l
		R = D
		S = C
		T = q
		U = r
		V = 0
		goto a
	}
	n = aS
	goto k
l:
	t = C
	goto m
n:
	if t != 0 {
		ad = n
		ae = t
		af = q
		ag = r
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(n+12)))
	u = aX
	v = e + 4
	w = e + 276
	x = aW
	goto o
p:
	m.StepsLeft = c - 1
	Fn9195(m, v, w, x, u, 295)
	a = m.M
	c = m.StepsLeft
	ac = 1
	aZ = m.G1
	if aZ == ac {
		P = e
		Q = l
		R = u
		S = v
		T = w
		U = x
		V = ac
		goto a
	}
	goto q
s:
	E = e + 28
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	ah = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = ah
	y = 8
	a2 = *(*int32)(unsafe.Add(a, uint32(l+y)))
	ai = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2 - ai
	a3 = *(*int32)(unsafe.Add(a, uint32(e+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai - a3
	aj = *(*int32)(unsafe.Add(a, uint32(o+y)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	a4 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	a5 = *(*int32)(unsafe.Add(a, uint32(p+y)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a4 + (a5 - aj)
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	z = a6
	F = b + y
	G = ah
	ak = E
	goto t
u:
	a8 = m.G1
	if a8 == 2 {
		goto x
	}
	H = b
	al = d
	I = p
	A = z
	J = G
	K = F
	L = o
	N = d
y:
	bl = m.G1
	if bl == 2 {
		goto z
	}
	am = d
A:
	bs = m.G1
	if bs == 0 {
		goto B
	}
	k = al
	ao = d
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
E:
	bv = m.G1
	ar = 0
	if base.B2i32(bv == ar)|base.B2i32(am == ar) != 0 {
		goto F
	}
	as = k
G:
	g = as
H:
	by = m.G1
	if by == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bJ = m.G1
	if bJ == 1 {
		P = z
		Q = F
		R = G
		S = ak
		T = af
		U = ag
		V = 2
		goto a
	}
	au = at
	goto v
x:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 32
	bc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	be = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+24))
	H = bk
	al = bi
	I = bh
	A = bd
	J = bj
	K = bf
	L = bg
	N = be
	goto y
J:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = k
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 32
	at = 0
	goto b
z:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	am = br
	goto A
B:
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	k = an
	ao = base.B2i32(an == 0)
	goto C
D:
	if ao != 0 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k+4)))
	O = *(*int32)(unsafe.Add(a, uint32(k+8)))
	ap = bu - O
	aq = k + O
	B = (-12 - aq) & 3
	if uint32(ap) < uint32(B) {
		goto c
	}
	if !(uint32(ap-B) < 32) {
		*(*int32)(unsafe.Add(a, uint32(k+8))) = B + O + 32
		g = B + (aq + 12)
		goto H
	}
c:
	goto E
F:
	m.StepsLeft = c - 1
	bw = Fn9150(m, A, 32, 4)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto J
	}
	as = bw
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(N)
	bz = 115
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bz)
	bW = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bX
	at = g
	goto b
w:
	m.G0 = b + 32
	m.StepsLeft = c
	return au
}
func Fn9459(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var b, a6, a7, a8, a9, ba, d, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, c, j, ap, aq, ar, K, L, N, t, O, u, bm, bn, bo int32
	var bp, bq, br, bs, v, bt, bu, as, at, w, g, x, bv, au, bw, av int32
	var aw, y, ax, bx, ay, by, bz, k, z, l, A, q, r, s, bA, bB int32
	var az, bC, B, C, D, bD, aA, bE, bF, bG, bH, bI, E, bJ, bK, bL int32
	var bM, F, P, Q, R, bN, bO, bP, bQ, bR, bS, bT, bU, aB, aC, bV int32
	var bW, aD, bX, bY, bZ, b0, b1, b2, b3, G, b4, b5, b6, aE, b7, S int32
	var b8, aF, aG, T, H, U, V, W, b9, ca, cb, cc, cd, ce, cf, n int32
	var cg, ch, ci, cj, ck, cl, X, aH, I, Y, Z, aa, cm, cn, co, cp int32
	var cq, cr, cs, aI, ct, aJ, h, aK, cu, cv, ab, aL, aM, J, cw, aN int32
	var cx, cy, aO, i, cz, cA, cB, cC, cD, cE, cF, cG, o, cH, cI, cJ int32
	var aP, aQ, cK, ac, cL, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, cM int32
	var a1, cN, cO, cP, cQ, cR, cS, cT, a2, cU, cV, cW, cX, cY, cZ, c0 int32
	var a3, c1, c2, p, ad, c3, a4, c4, c5, c6, c7, c8, c9, da, db, a5 int32
	var dc, dd, de, df, dg, dh, di, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, dj, dk, dl, dm, dn, do, e, dp, dq, dr int32
	var ds, dt int64
	_ = c4
	b = 0
	a6 = m.G1
	if a6 == 2 {
		goto e
	}
	c = l0
	j = l1
	ap = b
	aq = b
	ar = b
	K = b
	L = b
	N = b
	t = b
	O = b
	u = b
f:
	bm = m.G1
	if bm == 2 {
		goto g
	}
	v = b
h:
	bt = m.G1
	if bt == 0 {
		goto i
	}
	w = ap
	g = aq
	x = ar
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	k = j
	z = w
	l = x
	A = K
	q = L
	r = N
	s = O
l:
	bA = m.G1
	if bA == 0 {
		goto m
	}
	B = A
	C = t
	D = u
n:
	bD = m.G1
	aA = 0
	if base.B2i32(bD == aA)|base.B2i32(v == aA) != 0 {
		goto o
	}
	S = z
p:
	b8 = m.G1
	if b8 == 0 {
		goto q
	}
	aG = c
r:
	T = aG
	H = S
	U = B
	V = C
	W = D
s:
	b9 = m.G1
	if b9 == 0 {
		goto t
	}
u:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(v == 1) != 0 {
		goto v
	}
	ac = T
w:
	cL = m.G1
	if cL == 0 {
		goto x
	}
	aR = ac
	aS = k
	aT = H
	aU = l
	aV = U
	aW = q
	aX = r
	aY = V
	aZ = s
	a0 = W
y:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(v == 2) != 0 {
		goto z
	}
A:
	di = m.G1
	if di == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 44
	ba = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = bb
	j = bl
	ap = bc
	aq = bd
	ar = be
	K = bf
	L = bg
	N = bh
	t = bk
	O = bi
	u = bj
	goto f
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = ao
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = al
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 44
	m.StepsLeft = f
	return 0
g:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	v = bs
	goto h
i:
	bu = m.G0
	as = bu - 16
	m.G0 = as
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	w = base.B2i32(at == 0)
	g = as
	x = at
	goto j
k:
	if base.B2i32(w == 0)&base.B2i32(x != 45) != 0 {
		aR = c
		aS = j
		aT = w
		aU = x
		aV = K
		aW = L
		aX = N
		aY = t
		aZ = O
		a0 = u
		goto y
	}
	au = c + 28
	bw = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bw + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(j+8)))
	y = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ax = aw - y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ax
	bx = *(*int32)(unsafe.Add(a, uint32(c+172)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y - bx
	ay = c + 32
	by = *(*int32)(unsafe.Add(a, uint32(ay)))
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	k = y
	z = ax
	l = aw
	A = base.B2i32(by != y)
	q = av
	r = bz
	s = ay
	goto l
m:
	if A != 0 {
		goto C
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if bB == l {
		az = c + 40
		bC = *(*int32)(unsafe.Add(a, uint32(az)))
		T = az
		H = bC
		U = A
		V = t
		W = u
		goto s
	}
C:
	B = c + 40
	C = c + 364
	D = c + 4
	goto n
o:
	bE = m.G1
	if bE == 2 {
		goto D
	}
	F = D
	P = C
	Q = k
	R = z
E:
	bN = m.G1
	bO = m.G1
	if bO == 2 {
		goto F
	}
	aB = 0
G:
	if base.B2i32(bN == 0)|base.B2i32(aB == 0) != 0 {
		goto H
	}
	aD = F
I:
	bX = m.G1
	if bX == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b7 = m.G1
	if b7 == 1 {
		ae = c
		af = k
		ag = z
		ah = l
		ai = B
		aj = q
		ak = r
		al = C
		am = s
		an = D
		ao = 0
		goto a
	}
	S = aE
	goto p
D:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 16
	bI = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	bK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = bJ
	P = bK
	Q = bL
	R = bM
	goto E
K:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aC
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = R
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 16
	aE = 0
	goto b
F:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aB = bU
	goto G
H:
	aC = 0
	m.StepsLeft = f - 1
	bV = Fn9189(m, F, P, Q, R, aC)
	a = m.M
	f = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto K
	}
	aD = bV
	goto I
J:
	aE = aD
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(B))) = S
	aF = c + 36
	*(*int32)(unsafe.Add(a, uint32(aF))) = l
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	aG = aF
	goto r
t:
	ds = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = ds
	goto u
v:
	cb = m.G1
	if cb == 2 {
		goto L
	}
	X = H
	aH = b
	I = r
	Y = q
	Z = g
	aa = b
M:
	cm = m.G1
	if cm == 2 {
		goto N
	}
	aI = b
O:
	ct = m.G1
	if ct == 0 {
		goto P
	}
	h = aH
	aK = b
Q:
	cu = m.G1
	if cu == 0 {
		goto R
	}
S:
	cw = m.G1
	aN = 0
	if base.B2i32(cw == aN)|base.B2i32(aI == aN) != 0 {
		goto T
	}
	aO = h
U:
	i = aO
V:
	cz = m.G1
	if cz == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aQ = 1
	cK = m.G1
	if cK == aQ {
		ae = T
		af = k
		ag = H
		ah = l
		ai = U
		aj = q
		ak = r
		al = V
		am = s
		an = W
		ao = aQ
		goto a
	}
	ac = aP
	goto w
L:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 24
	cf = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(n)+16))
	X = cl
	aH = cj
	I = cg
	Y = ck
	Z = ci
	aa = ch
	goto M
X:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(o))) = I
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = h
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 24
	aP = 0
	goto c
N:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aI = cs
	goto O
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(I)))
	h = aJ
	aK = base.B2i32(aJ == 0)
	goto Q
R:
	if aK != 0 {
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aL = cv - ab
	aM = h + ab
	J = (-12 - aM) & 3
	if uint32(aL) < uint32(J) {
		goto d
	}
	if !(uint32(aL-J) < 20) {
		*(*int32)(unsafe.Add(a, uint32(h+8))) = J + ab + 20
		i = J + (aM + 12)
		goto V
	}
d:
	goto S
T:
	m.StepsLeft = f - 1
	cx = Fn9150(m, I, 20, 4)
	a = m.M
	f = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto X
	}
	aO = cx
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(aa)
	cA = 42
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cA)
	dt = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dt
	aP = i
	goto c
x:
	m.G0 = g + 16
	m.StepsLeft = f
	return ac
z:
	a1 = 0
	cN = m.G1
	if cN == 2 {
		goto Y
	}
	a2 = a1
Z:
	cU = m.G1
	if cU == 2 {
		goto aa
	}
	a3 = a1
ab:
	c1 = m.G1
	if c1 == 0 {
		goto ac
	}
	ad = a2
ad:
	c3 = m.G1
	a4 = 0
	if base.B2i32(c3 == a4)|base.B2i32(a3 == a4) != 0 {
		goto ae
	}
af:
	c6 = m.G1
	if c6 == 0 {
		goto ag
	}
ah:
	dh = m.G1
	if dh == 1 {
		ae = aR
		af = aS
		ag = aT
		ah = aU
		ai = aV
		aj = aW
		ak = aX
		al = aY
		am = aZ
		an = a0
		ao = 2
		goto a
	}
	goto A
Y:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	a2 = cT
	goto Z
ai:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + a5
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = ad
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + a5
	goto ah
aa:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a3 = c0
	goto ab
ac:
	c2 = m.G0
	p = c2 - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 3913
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16870281
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16908044
	*(*int32)(unsafe.Add(a, uint32(p))) = 16950628
	ad = p
	goto ad
ae:
	m.StepsLeft = f - 1
	c4 = Fn9792(m, 18700336, 17010044, ad)
	a = m.M
	f = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto ai
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, az, aA, aB, aC, aD, l, aE, aF, aG, aH, aI, aJ, f, g, h int32
	var Q, R, r, aK, aL, aM, aN, aO, aP, aQ, s, aR, aS, S, aT, b int32
	var n, aU, aV, T, U, aW, aX, aY, aZ, a0, a1, a2, V, a3, a4, a5 int32
	var a6, a7, a8, a9, W, ba, bb, o, x, bc, X, bd, be, bf, bg, bh int32
	var bi, bj, bk, Y, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, Z, aa int32
	var bv, ab, bw, bx, by, bz, bA, bB, bC, ac, bD, bE, bF, bG, bH, bI int32
	var bJ, ad, bK, bL, p, y, bM, ae, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var af, bV, bW, bX, bY, bZ, ag, b0, b1, b2, ah, b3, ai, z, aj, ak int32
	var t, al, am, b4, an, b5, A, u, B, ao, C, b6, b7, b8, b9, ca int32
	var cb, i, cc, cd, ce, cf, cg, ch, ci, v, ap, D, E, F, G, H int32
	var cj, ck, cl, cm, cn, co, cp, aq, cq, ar, j, as, cr, cs, I, at int32
	var au, w, ct, av, cu, cv, aw, e, cw, cx, cy, cz, cA, cB, cC, cD int32
	var k, cE, cF, cG, ax, cH, ay, cI, J, K, L, N, O, P, cJ, cK int32
	var cL, cM, cN, cO, q, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX int64
	_, _ = bd, bN
	d = 0
	az = m.G1
	if az == 2 {
		goto d
	}
	f = l0
	g = l1
	h = l2
	Q = d
	R = d
	r = d
e:
	aK = m.G1
	if aK == 2 {
		goto f
	}
	s = d
g:
	aR = m.G1
	if aR == 0 {
		goto h
	}
	b = Q
	n = R
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
k:
	aV = m.G1
	T = 0
	if base.B2i32(aV == T)|base.B2i32(s == T) != 0 {
		goto l
	}
m:
	br = m.G1
	if br == 0 {
		goto n
	}
o:
	bs = m.G1
	bt = m.G1
	if bt != 0 {
		goto p
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = base.B2i32(bu == 95)
q:
	if Z != 0 {
		goto r
	}
	aa = 1
s:
	if aa != 0 {
		goto t
	}
u:
	b2 = m.G1
	if b2 == 0 {
		goto v
	}
	A = f
	u = g
	B = h
	ao = n
	C = r
w:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(s == 2) != 0 {
		goto x
	}
	ay = u
y:
	cI = m.G1
	if cI == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 24
	aD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = aE
	g = aJ
	h = aF
	Q = aG
	R = aH
	r = aI
	goto e
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = P
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(q))) = J
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = O
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 24
	m.StepsLeft = c
	return 0
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	s = aQ
	goto g
h:
	aS = m.G0
	S = aS - 48
	m.G0 = S
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	b = S
	n = aT - 151
	goto i
j:
	switch n {
	case 0, 15:
		goto o
	default:
	}
	goto k
l:
	U = 0
	aW = m.G1
	if aW == 2 {
		goto A
	}
	V = U
B:
	a3 = m.G1
	if a3 == 2 {
		goto C
	}
	W = U
D:
	ba = m.G1
	if ba == 0 {
		goto E
	}
	x = V
F:
	bc = m.G1
	X = 0
	if base.B2i32(bc == X)|base.B2i32(W == X) != 0 {
		goto G
	}
H:
	bf = m.G1
	if bf == 0 {
		goto I
	}
J:
	bq = m.G1
	if bq == 1 {
		J = f
		K = g
		L = h
		N = n
		O = r
		P = 0
		goto a
	}
	goto m
A:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	V = a2
	goto B
K:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + Y
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = x
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + Y
	goto J
C:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	W = a9
	goto D
E:
	bb = m.G0
	o = bb - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 5816
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 16869054
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 16908044
	*(*int32)(unsafe.Add(a, uint32(o))) = 16920690
	x = o
	goto F
G:
	m.StepsLeft = c - 1
	bd = Fn9792(m, 18700336, 17010044, x)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto K
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Z = n
	goto q
r:
	aa = bs
	goto s
t:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(s == 1) != 0 {
		goto L
	}
M:
	b1 = m.G1
	if b1 == 0 {
		goto N
	}
	goto u
L:
	ab = 0
	bw = m.G1
	if bw == 2 {
		goto O
	}
	ac = ab
P:
	bD = m.G1
	if bD == 2 {
		goto Q
	}
	ad = ab
R:
	bK = m.G1
	if bK == 0 {
		goto S
	}
	y = ac
T:
	bM = m.G1
	ae = 0
	if base.B2i32(bM == ae)|base.B2i32(ad == ae) != 0 {
		goto U
	}
V:
	bP = m.G1
	if bP == 0 {
		goto W
	}
X:
	ag = 1
	b0 = m.G1
	if b0 == ag {
		J = f
		K = g
		L = h
		N = n
		O = r
		P = ag
		goto a
	}
	goto M
O:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	ac = bC
	goto P
Y:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + af
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = y
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + af
	goto X
Q:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ad = bJ
	goto R
S:
	bL = m.G0
	p = bL - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 5817
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16869054
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16908044
	*(*int32)(unsafe.Add(a, uint32(p))) = 16924545
	y = p
	goto T
U:
	m.StepsLeft = c - 1
	bN = Fn9792(m, 18700336, 17010044, y)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto Y
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ah = f + 28
	b3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	z = 8
	aj = *(*int32)(unsafe.Add(a, uint32(h+z)))
	ak = 4
	t = *(*int32)(unsafe.Add(a, uint32(g+ak)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj - t
	al = *(*int32)(unsafe.Add(a, uint32(f+172)))
	am = t - al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	b4 = *(*int32)(unsafe.Add(a, uint32(g+z)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b4 - t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int32)(unsafe.Add(a, uint32(h+ak)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj - an
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an - al
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	cS = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b))) = cU
	A = b + 16
	u = b5
	B = b + z
	ao = t
	C = ai
	goto w
x:
	b7 = m.G1
	if b7 == 2 {
		goto Z
	}
	v = u
	ap = d
	D = C
	E = A
	F = B
	G = b
	H = d
aa:
	cj = m.G1
	if cj == 2 {
		goto ab
	}
	aq = d
ac:
	cq = m.G1
	if cq == 0 {
		goto ad
	}
	j = ap
	as = d
ae:
	cr = m.G1
	if cr == 0 {
		goto af
	}
ag:
	ct = m.G1
	av = 0
	if base.B2i32(ct == av)|base.B2i32(aq == av) != 0 {
		goto ah
	}
	aw = j
ai:
	e = aw
aj:
	cw = m.G1
	if cw == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cH = m.G1
	if cH == 1 {
		J = A
		K = u
		L = B
		N = ao
		O = C
		P = 2
		goto a
	}
	ay = ax
	goto y
Z:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 28
	cb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v = cc
	ap = ch
	D = ci
	E = ce
	F = cf
	G = cg
	H = cd
	goto aa
al:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = j
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 28
	ax = 0
	goto b
ab:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aq = cp
	goto ac
ad:
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	j = ar
	as = base.B2i32(ar == 0)
	goto ae
af:
	if as != 0 {
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(j+4)))
	I = *(*int32)(unsafe.Add(a, uint32(j+8)))
	at = cs - I
	au = j + I
	w = (-12 - au) & 3
	if uint32(at) < uint32(w) {
		goto c
	}
	if !(uint32(at-w) < 32) {
		*(*int32)(unsafe.Add(a, uint32(j+8))) = w + I + 32
		e = w + (au + 12)
		goto aj
	}
c:
	goto ag
ah:
	m.StepsLeft = c - 1
	cu = Fn9150(m, v, 32, 4)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto al
	}
	aw = cu
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(H)
	cx = 110
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(cx)
	cV = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cX
	ax = e
	goto b
z:
	m.G0 = b + 48
	m.StepsLeft = c
	return ay
}
func Fn9666(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, q, r, s, t, u, g, v, w, x, c, j, k, y, z, A int32
	var B, C, D, E, l, F, G, d, h, e, H, n, o, I, J, K int32
	var L, N, O, P, Q, R, i, S, T, U int32
	var V, p int64
	_ = I
	f = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
	j = f
	k = f
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = f
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	h = j
	e = k
f:
	H = m.G1
	n = 0
	if base.B2i32(H == n)|base.B2i32(l == n) != 0 {
		goto g
	}
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = v
	j = x
	k = w
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = o
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
	m.StepsLeft = b
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = E
	goto d
e:
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	h = d + 8
	e = d
	goto f
g:
	o = 0
	m.StepsLeft = b - 1
	I = Fn9678(m, o, 1000000000, h)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	goto h
i:
	V = *(*int64)(unsafe.Add(a, uint32(e)+8))
	p = base.I64_div_u_s(V, int64(1000000000))
	if c != 0 {
		goto k
	}
l:
	m.G0 = e + 16
	m.StepsLeft = b
	return p
k:
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	goto l
}
func Fn9705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, a7, a8, a9, ba, bb, e, bc, bd, be, bf, bg, bh, l, N, O int32
	var ao, ap, s, bi, bj, bk, bl, bm, bn, bo, t, bp, bq, aq, u, n int32
	var br, o, bs, ar, as, bt, bu, P, bv, v, at, bw, bx, w, x, by int32
	var au, bz, bA, bB, bC, bD, p, bE, bF, bG, bH, bI, y, z, A, Q int32
	var av, bJ, bK, bL, bM, bN, bO, bP, R, bQ, bR, S, B, C, bS, D int32
	var bT, aw, ax, bU, bV, T, bW, U, bX, bY, ay, bZ, az, aA, b0, aB int32
	var aC, b1, b2, b3, b4, b5, b6, q, b7, b8, b9, aD, aE, ca, aF, E int32
	var aG, aH, cb, aI, V, W, cc, cd, F, ce, cf, cg, ch, ci, cj, f int32
	var ck, cl, cm, cn, co, cp, G, aJ, X, aK, Y, Z, cq, cr, cs, ct int32
	var cu, cv, cw, aL, cx, cy, aa, ab, H, cz, aM, cA, cB, cC, cD, cE int32
	var g, cF, cG, cH, cI, cJ, cK, I, aN, c, ac, ad, ae, cL, cM, cN int32
	var cO, cP, cQ, cR, aO, cS, cT, J, cU, K, cV, aP, L, cW, af, h int32
	var aQ, aR, aS, aT, ag, aU, aV, aW, ah, aX, aY, cX, r, aZ, ai, cY int32
	var a0, cZ, c0, a1, c1, c2, c3, c4, c5, c6, c7, i, c8, c9, da, a2 int32
	var db, aj, dc, dd, a3, de, df, dg, dh, di, dj, j, dk, dl, dm, a4 int32
	var dn, a5, a6, do, ak, al, am, an, dp, dq, dr, ds, dt, du, k, dv int32
	var dw, dx int32
	d = 0
	a7 = m.G1
	if a7 == 2 {
		goto h
	}
	l = l0
	N = l1
	O = l2
	ao = d
	ap = d
	s = d
i:
	bi = m.G1
	if bi == 2 {
		goto j
	}
	t = d
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	u = ao
	n = ap
m:
	br = m.G1
	if br == 0 {
		goto n
	}
	o = u
o:
	bs = m.G1
	ar = 0
	if base.B2i32(bs == ar)|base.B2i32(t == ar) != 0 {
		goto p
	}
	P = l
q:
	bv = m.G1
	if bv == 0 {
		E = P
		aG = o
		aH = s
		goto r
	}
	v = P
	at = o
s:
	bw = m.G1
	if bw == 0 {
		goto t
	}
	w = at
	x = s
u:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(t == 1) != 0 {
		goto v
	}
	aF = v
w:
	E = aF
	aG = w
	aH = x
r:
	cb = m.G1
	if cb == 0 {
		goto x
	}
	V = aG
	W = aH
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	F = V
A:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(t == 2) != 0 {
		goto B
	}
	a5 = F
C:
	a6 = a5
D:
	do = m.G1
	if do == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 24
	bb = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = bc
	N = bh
	O = bd
	ao = be
	ap = bf
	s = bg
	goto i
c:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = an
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = am
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 24
	m.StepsLeft = b
	return 0
j:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	t = bo
	goto k
l:
	bq = m.G0
	aq = bq - 16
	m.G0 = aq
	u = 0
	n = aq
	goto m
n:
	if u != 0 {
		v = l
		at = u
		goto s
	}
	o = n + 12
	goto o
p:
	as = 1
	m.StepsLeft = b - 1
	bt = Fn9697(m, l, o, 18896788, 18896792, as)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == as {
		ak = l
		al = o
		am = s
		an = 0
		goto c
	}
	P = bt
	goto q
t:
	bx = *(*int32)(unsafe.Add(a, _consts[94]))
	w = n + 12
	x = bx
	goto u
v:
	au = 0
	bz = m.G1
	if bz == 2 {
		goto F
	}
	y = v
	z = w
	A = 18896788
	Q = x
	av = au
G:
	bJ = m.G1
	if bJ == 2 {
		goto H
	}
	R = au
I:
	bQ = m.G1
	if bQ == 0 {
		goto J
	}
	B = Q
	C = av
K:
	bS = m.G1
	if bS == 0 {
		goto L
	}
	D = B
M:
	bT = m.G1
	aw = 0
	if base.B2i32(bT == aw)|base.B2i32(R == aw) != 0 {
		goto N
	}
	T = D
O:
	bW = m.G1
	if bW == 0 {
		aA = T
		goto P
	}
	U = T
Q:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(R == 1) != 0 {
		goto R
	}
	az = U
S:
	aA = az
P:
	b0 = m.G1
	if b0 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = 1
	ca = m.G1
	if ca == aE {
		ak = v
		al = w
		am = x
		an = aE
		goto c
	}
	aF = aD
	goto w
F:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 20
	bD = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	y = bE
	z = bI
	A = bF
	Q = bG
	av = bH
	goto G
e:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aC
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(q))) = y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = C
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 20
	aD = 0
	goto d
H:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	R = bP
	goto I
J:
	bR = m.G0
	S = bR - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	B = 0
	C = S
	goto K
L:
	if B != 0 {
		U = B
		goto Q
	}
	D = C + 12
	goto M
N:
	ax = 0
	m.StepsLeft = b - 1
	bU = Fn9697(m, y, z, A, D, ax)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		aB = D
		aC = ax
		goto e
	}
	T = bU
	goto O
R:
	m.StepsLeft = b - 1
	bY = Fn9717(m, y, z, A)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bZ = m.G1
	if bZ == ay {
		aB = U
		aC = ay
		goto e
	}
	az = bY
	goto S
T:
	m.G0 = C + 16
	aD = aA
	goto d
x:
	aI = -1
	V = aI
	W = base.B2i32(E != aI)
	goto y
z:
	if W != 0 {
		cd = *(*int32)(unsafe.Add(a, _consts[95]))
		F = cd
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 44
	a6 = V
	goto D
B:
	cf = m.G1
	if cf == 2 {
		goto U
	}
	G = O
	aJ = d
	X = N
	aK = d
	Y = E
	Z = F
V:
	cq = m.G1
	if cq == 2 {
		goto W
	}
	aL = d
X:
	cx = m.G1
	if cx == 0 {
		goto Y
	}
	ab = aJ
	H = aK
Z:
	cz = m.G1
	aM = 0
	if base.B2i32(cz == aM)|base.B2i32(aL == aM) != 0 {
		goto aa
	}
	aj = G
ab:
	dc = m.G1
	if dc == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dn = m.G1
	if dn == 1 {
		ak = E
		al = F
		am = W
		an = 2
		goto c
	}
	a5 = a4
	goto C
U:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 24
	cj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	co = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+20))
	G = cn
	aJ = cp
	X = cm
	aK = co
	Y = ck
	Z = cl
	goto V
ad:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ab
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 24
	a4 = 0
	goto f
W:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aL = cw
	goto X
Y:
	cy = m.G0
	aa = cy - 16
	m.G0 = aa
	ab = aa + 12
	H = aa
	goto Z
aa:
	cA = m.G1
	if cA == 2 {
		goto ae
	}
	I = Y
	aN = d
	c = Z
	ac = X
	ad = G
	ae = ab
af:
	cL = m.G1
	if cL == 2 {
		goto ag
	}
	aO = d
ah:
	cS = m.G1
	if cS == 0 {
		goto ai
	}
	ai = aN
aj:
	cY = m.G1
	a0 = 0
	if base.B2i32(cY == a0)|base.B2i32(aO == a0) != 0 {
		goto ak
	}
	a1 = I
al:
	c1 = m.G1
	if c1 == 0 {
		a2 = a1 & 65535
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	db = m.G1
	if db == 1 {
		goto ad
	}
	aj = a2
	goto ab
ae:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 24
	cE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(g)+20))
	I = cF
	aN = cK
	c = cG
	ac = cH
	ad = cI
	ae = cJ
	goto af
am:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ai
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 24
	a2 = 0
	goto g
ag:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aO = cR
	goto ah
ai:
	if c&3 == 0 {
		h = c
		goto a
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cT == 0 {
		goto an
	}
	J = c + 1
	if J&3 == 0 {
		h = J
		goto a
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cU == 0 {
		r = J
		goto b
	}
	K = c + 2
	if K&3 == 0 {
		h = K
		goto a
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cV == 0 {
		r = K
		goto b
	}
	aP = 3
	L = c + aP
	if L&aP == 0 {
		h = L
		goto a
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cW == 0 {
		r = L
		goto b
	}
	af = c + 4
	if af&3 != 0 {
		r = af
		goto b
	}
	h = af
a:
	aQ = h - 5
	aR = h - 4
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 4
	aT = aQ + aS
	ag = aR + aS
	aU = *(*int32)(unsafe.Add(a, uint32(ag)))
	aV = -2139062144
	if (16843008-aU|aU)&aV == aV {
		aQ = aT
		aR = ag
		goto ao
	}
	aW = aT
	ah = ag
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 1
	aY = aW + aX
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cX != 0 {
		aW = aY
		ah = ah + aX
		goto ap
	}
	r = aY
b:
	aZ = r - c
aq:
	ai = aZ
	goto aj
an:
	aZ = 0
	goto aq
ak:
	m.StepsLeft = b - 1
	cZ = m.Wasi_snapshot_preview1.Path_readlink(m, I, c, ai, ac, ad, ae)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto am
	}
	a1 = cZ
	goto al
ac:
	if aj != 0 {
		goto ar
	}
	dd = *(*int32)(unsafe.Add(a, uint32(H)+12))
	a3 = dd
as:
	m.G0 = H + 16
	a4 = a3
	goto f
ar:
	*(*int32)(unsafe.Add(a, _consts[11])) = aj
	a3 = -1
	goto as
E:
	m.G0 = n + 16
	m.StepsLeft = b
	return a6
}
func Fn9836(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cA, i, x, y, z, cB, u, j, R, au, N, cC, g, a2, ao, s int32
	var e, cD, A, av, cE, cF, S, a3, a4, a5, a6, a7, B, T, aw, U int32
	var a8, a9, ba, bb, n, bc, bd, cG, cH, cI, cJ, ax, ay, c, k, V int32
	var cK, cL, cM, be, cN, bf, bg, cO, cP, ap, W, C, az, cQ, cR, X int32
	var bh, bi, bj, bk, bl, D, Y, aA, Z, bm, bn, o, bo, bp, cS, cT int32
	var cU, cV, aB, aC, v, aD, bq, br, bs, cW, aE, bt, bu, O, aF, bv int32
	var bw, bx, cX, aG, E, cY, by, bz, bA, cZ, c0, bB, bC, bD, bE, c1 int32
	var c2, aa, aq, bF, bG, aH, c3, bH, bI, c4, bJ, bK, bL, ar, ab, ac int32
	var F, aI, c5, c6, ad, bM, bN, bO, bP, bQ, G, ae, aJ, af, bR, bS int32
	var p, bT, bU, c7, c8, c9, da, aK, aL, bV, bW, db, aM, P, bX, dc int32
	var h, bY, as, t, f, dd, H, aN, de, df, ag, bZ, b0, b1, b2, b3 int32
	var I, ah, aO, ai, b4, b5, b6, b7, q, b8, b9, dg, dh, di, dj, aP int32
	var aQ, d, l, aj, dk, dl, dm, ca, dn, cb, cc, do, dp, at, ak, J int32
	var aR, dq, dr, al, cd, ce, cf, cg, ch, K, am, aS, an, ci, cj, r int32
	var ck, cl, ds, dt, du, dv, aT, aU, w, aV, cm, cn, co, dw, aW, cp int32
	var cq, Q, aX, cr, cs, ct, dx, aY, L, dy, cu, cv, cw, aZ, cx, cy int32
	var cz, a0, a1 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = cE, cH, cL, cO, cQ, cT, c5, c8, de, dh, dl, do, dq, dt
	if l0 == 0 {
		goto v
	}
	if 4294967232 <= uint32(l1) {
		goto w
	}
	if uint32(l1) < 11 {
		goto x
	}
	i = (l1 + 19) & -16
y:
	x = l0 - 4
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = y & -8
	if y&3 == 0 {
		goto z
	}
	u = l0 - 8
	j = u + z
	if uint32(i) <= uint32(z) {
		goto A
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[96]))
	if cZ == j {
		goto B
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[97]))
	if c1 == j {
		goto C
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ar&2 != 0 {
		goto c
	}
	ab = ar&-8 + z
	if uint32(ab) < uint32(i) {
		goto c
	}
	ac = ab - i
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(ar) <= 255 {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if F != j {
		goto E
	}
	bN = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bN != 0 {
		goto F
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bO == 0 {
		goto G
	}
	bP = bO
	bQ = j + 16
H:
	ae = bP
	af = bQ
	G = ae
	aJ = af
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if bR != 0 {
		ae = bR
		af = G + 20
		G = ae
		aJ = af
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if bS != 0 {
		ae = bS
		af = G + 16
		G = ae
		aJ = af
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	p = G
q:
	if ad == 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bU = bT << 2
	c7 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[98])))
	if c7 == j {
		goto I
	}
	da = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if j == da {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = p
K:
	if p == 0 {
		goto h
	}
L:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ad
	aK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aK != 0 {
		goto M
	}
N:
	aL = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aL == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+24)) = p
h:
	if uint32(ac) <= 15 {
		goto O
	}
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = i | y&aM | 2
	P = i + u
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ac | 3
	bX = u + ab
	dc = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = dc | aM
	h = P + ac
	bY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if bY&aM != 0 {
		d = P
		l = ac
		goto a
	}
	if bY&2 == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	t = as + ac
	f = P - as
	dd = *(*int32)(unsafe.Add(a, _consts[97]))
	if f != dd {
		goto P
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b7 = 3
	if b6&b7 != b7 {
		d = f
		l = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b6 & -2
	*(*int32)(unsafe.Add(a, _consts[99])) = t
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t | 1
d:
	m.StepsLeft = b
	return l0
v:
	m.StepsLeft = b - 1
	cA = Fn9833(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return cA
w:
	*(*int32)(unsafe.Add(a, _consts[11])) = 48
	m.StepsLeft = b
	return 0
x:
	i = 16
	goto y
j:
	m.StepsLeft = b
	return a1
c:
	m.StepsLeft = b - 1
	aZ = Fn9833(m, l1)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		goto Q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	if cx&3 != 0 {
		goto R
	}
	cy = -8
S:
	cz = cy + cx&-8
	if uint32(cz) < uint32(l1) {
		goto T
	}
	a0 = l1
U:
	if a0 != 0 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn9834(m, l0)
	a = m.M
	b = m.StepsLeft
	a1 = aZ
	goto j
z:
	if uint32(i) < 256 {
		goto c
	}
	if uint32(z) <= uint32(i) {
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, _consts[100]))
	if uint32(z-i) <= uint32(cB<<1) {
		a1 = l0
		goto j
	}
	goto c
A:
	R = z - i
	if uint32(R) < 16 {
		a1 = l0
		goto j
	}
	au = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = i | y&au | 2
	N = i + u
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = R | 3
	cC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cC | au
	g = N + R
	a2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if a2&au != 0 {
		c = N
		k = R
		goto b
	}
	if a2&2 == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	s = ao + R
	e = N - ao
	cD = *(*int32)(unsafe.Add(a, _consts[97]))
	if e != cD {
		goto X
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bb = 3
	if ba&bb != bb {
		c = e
		k = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ba & -2
	*(*int32)(unsafe.Add(a, _consts[99])) = s
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s | 1
e:
	m.StepsLeft = b
	return l0
k:
	goto e
b:
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if V&2 == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = V & -2
	*(*int32)(unsafe.Add(a, uint32(c+k))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k | 1
	v = k
Z:
	if uint32(v) <= 255 {
		goto aa
	}
	if uint32(v) <= 16777215 {
		goto ab
	}
	O = 31
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aF = O << 2
	bv = *(*int32)(unsafe.Add(a, _consts[101]))
	bw = int32(1) << (uint(O) % 32)
	if bv&bw == 0 {
		goto ad
	}
	if O != 31 {
		goto ae
	}
	bx = 0
af:
	cX = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[98])))
	aG = v << (uint(bx) % 32)
	E = cX
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if cY&-8 == v {
		goto ah
	}
	by = E + int32(uint32(aG)>>29)&4
	bz = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if bz != 0 {
		aG = aG << 1
		E = bz
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(by+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	goto e
l:
	if S == 0 {
		c = e
		k = s
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bd = bc << 2
	cG = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[98])))
	if cG == e {
		goto ai
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if e == cJ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = n
ak:
	if n == 0 {
		c = e
		k = s
		goto b
	}
al:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = S
	ax = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ax != 0 {
		goto am
	}
an:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ay == 0 {
		c = e
		k = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = n
	c = e
	k = s
	goto b
ao:
	n = 0
	goto l
ap:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = A
	c = e
	k = s
	goto b
X:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(ao) <= 255 {
		goto aq
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if e != A {
		goto ar
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if a4 != 0 {
		goto as
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a5 == 0 {
		goto ao
	}
	a6 = a5
	a7 = e + 16
at:
	T = a6
	U = a7
	B = T
	aw = U
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if a8 != 0 {
		T = a8
		U = B + 20
		B = T
		aw = U
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if a9 != 0 {
		T = a9
		U = B + 16
		B = T
		aw = U
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	n = B
	goto l
aq:
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if A != av {
		goto ap
	}
	cE = 18899112
	cF = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = cF & base.I32_rotl(int32(-2), int32(uint32(ao)>>3))
	c = e
	k = s
	goto b
ar:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = a3
	n = A
	goto l
as:
	a6 = a4
	a7 = e + 20
	goto at
ai:
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[98]))) = n
	if n != 0 {
		goto al
	}
	cH = 18899116
	cI = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = cI & base.I32_rotl(int32(-2), bc)
	c = e
	k = s
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = n
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = n
	goto an
f:
	*(*int32)(unsafe.Add(a, uint32(c+W))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W | 1
	if c != bg {
		v = W
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = W
	goto e
m:
	if X == 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bp = bo << 2
	cS = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[98])))
	if cS == g {
		goto au
	}
	cV = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if g == cV {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = o
aw:
	if o == 0 {
		goto f
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = X
	aB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aB != 0 {
		goto ay
	}
az:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aC == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = o
	goto f
aA:
	o = 0
	goto m
Y:
	cK = *(*int32)(unsafe.Add(a, _consts[96]))
	if cK == g {
		goto aB
	}
	bg = *(*int32)(unsafe.Add(a, _consts[97]))
	if bg == g {
		goto aC
	}
	W = V&-8 + k
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(V) <= 255 {
		goto aD
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if C != g {
		goto aE
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bi != 0 {
		goto aF
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bj == 0 {
		goto aA
	}
	bk = bj
	bl = g + 16
aG:
	Y = bk
	Z = bl
	D = Y
	aA = Z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if bm != 0 {
		Y = bm
		Z = D + 20
		D = Y
		aA = Z
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bn != 0 {
		Y = bn
		Z = D + 16
		D = Y
		aA = Z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	o = D
	goto m
aB:
	*(*int32)(unsafe.Add(a, _consts[96])) = c
	cL = 18899124
	cM = *(*int32)(unsafe.Add(a, _consts[103]))
	be = cM + k
	*(*int32)(unsafe.Add(a, _consts[103])) = be
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = be | 1
	cN = *(*int32)(unsafe.Add(a, _consts[97]))
	if c != cN {
		goto k
	}
	bf = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = bf
	*(*int32)(unsafe.Add(a, _consts[97])) = bf
	goto e
aC:
	*(*int32)(unsafe.Add(a, _consts[97])) = c
	cO = 18899120
	cP = *(*int32)(unsafe.Add(a, _consts[99]))
	ap = cP + k
	*(*int32)(unsafe.Add(a, _consts[99])) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap | 1
	*(*int32)(unsafe.Add(a, uint32(c+ap))) = ap
	goto e
aD:
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if az != C {
		*(*int32)(unsafe.Add(a, uint32(C)+8)) = az
		*(*int32)(unsafe.Add(a, uint32(az)+12)) = C
		goto f
	}
	cQ = 18899112
	cR = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = cR & base.I32_rotl(int32(-2), int32(uint32(V)>>3))
	goto f
aE:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bh
	o = C
	goto m
aF:
	bk = bi
	bl = g + 20
	goto aG
au:
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[98]))) = o
	if o != 0 {
		goto ax
	}
	cT = 18899116
	cU = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = cU & base.I32_rotl(int32(-2), bo)
	goto f
av:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = o
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = o
	goto az
aa:
	aD = v & 248
	bq = aD + 18899152
	br = *(*int32)(unsafe.Add(a, _consts[102]))
	bs = int32(1) << (uint(int32(uint32(v)>>3)) % 32)
	if br&bs == 0 {
		goto aH
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[104])))
	aE = cW
aI:
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[104]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aE
	goto e
aH:
	*(*int32)(unsafe.Add(a, _consts[102])) = int32(int64(bs) | int64(br))
	aE = bq
	goto aI
ab:
	bt = base.I32_clz(int32(uint32(v) >> 8))
	bu = 1
	O = int32(uint32(v)>>(uint(38-bt)%32))&bu | bt<<(uint(bu)%32) ^ 62
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[98]))) = c
	*(*int32)(unsafe.Add(a, _consts[101])) = int32(int64(bw) | int64(bv))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aF + 18899416
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto e
ae:
	bx = 25 - int32(uint32(O)>>1)
	goto af
ah:
	bA = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bA
	goto k
B:
	c0 = *(*int32)(unsafe.Add(a, _consts[103]))
	bB = c0 + z
	if uint32(bB) <= uint32(i) {
		goto c
	}
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = i | y&bC | 2
	bD = i + u
	*(*int32)(unsafe.Add(a, _consts[96])) = bD
	bE = bB - i
	*(*int32)(unsafe.Add(a, _consts[103])) = bE
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bE | bC
	m.StepsLeft = b
	return l0
C:
	c2 = *(*int32)(unsafe.Add(a, _consts[99]))
	aa = c2 + z
	if uint32(aa) < uint32(i) {
		goto c
	}
	aq = aa - i
	if 16 <= uint32(aq) {
		goto aJ
	}
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y&bH | aa | 2
	bI = aa + u
	c4 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = c4 | bH
	bJ = 0
	bK = bJ
	bL = bJ
aK:
	*(*int32)(unsafe.Add(a, _consts[97])) = bL
	*(*int32)(unsafe.Add(a, _consts[99])) = bK
	m.StepsLeft = b
	return l0
aJ:
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = i | y&bF | 2
	bG = i + u
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = aq | bF
	aH = aa + u
	*(*int32)(unsafe.Add(a, uint32(aH))) = aq
	c3 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = c3 & -2
	bK = aq
	bL = bG
	goto aK
D:
	aI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aI != F {
		*(*int32)(unsafe.Add(a, uint32(F)+8)) = aI
		*(*int32)(unsafe.Add(a, uint32(aI)+12)) = F
		goto h
	}
	c5 = 18899112
	c6 = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = c6 & base.I32_rotl(int32(-2), int32(uint32(ar)>>3))
	goto h
E:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bM
	p = F
	goto q
G:
	p = 0
	goto q
F:
	bP = bN
	bQ = j + 20
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[98]))) = p
	if p != 0 {
		goto L
	}
	c8 = 18899116
	c9 = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = c9 & base.I32_rotl(int32(-2), bT)
	goto h
J:
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = p
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+24)) = p
	goto N
O:
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y&bV | ab | 2
	bW = u + ab
	db = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = db | bV
	m.StepsLeft = b
	return l0
i:
	goto d
a:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aj&2 == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aj & -2
	*(*int32)(unsafe.Add(a, uint32(d+l))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l | 1
	w = l
aM:
	if uint32(w) <= 255 {
		goto aN
	}
	if uint32(w) <= 16777215 {
		goto aO
	}
	Q = 31
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	aX = Q << 2
	cr = *(*int32)(unsafe.Add(a, _consts[101]))
	cs = int32(1) << (uint(Q) % 32)
	if cr&cs == 0 {
		goto aQ
	}
	if Q != 31 {
		goto aR
	}
	ct = 0
aS:
	dx = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[98])))
	aY = w << (uint(ct) % 32)
	L = dx
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if dy&-8 == w {
		goto aU
	}
	cu = L + int32(uint32(aY)>>29)&4
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	if cv != 0 {
		aY = aY << 1
		L = cv
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cu+16))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	goto d
n:
	if ag == 0 {
		d = f
		l = t
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	b9 = b8 << 2
	dg = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[98])))
	if dg == f {
		goto aV
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if f == dj {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = q
aX:
	if q == 0 {
		d = f
		l = t
		goto a
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = ag
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aP != 0 {
		goto aZ
	}
a0:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aQ == 0 {
		d = f
		l = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+24)) = q
	d = f
	l = t
	goto a
a1:
	q = 0
	goto n
a2:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = H
	d = f
	l = t
	goto a
P:
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(as) <= 255 {
		goto a3
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if f != H {
		goto a4
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if b0 != 0 {
		goto a5
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if b1 == 0 {
		goto a1
	}
	b2 = b1
	b3 = f + 16
a6:
	ah = b2
	ai = b3
	I = ah
	aO = ai
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if b4 != 0 {
		ah = b4
		ai = I + 20
		I = ah
		aO = ai
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if b5 != 0 {
		ah = b5
		ai = I + 16
		I = ah
		aO = ai
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	q = I
	goto n
a3:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if H != aN {
		goto a2
	}
	de = 18899112
	df = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = df & base.I32_rotl(int32(-2), int32(uint32(as)>>3))
	d = f
	l = t
	goto a
a4:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bZ
	q = H
	goto n
a5:
	b2 = b0
	b3 = f + 20
	goto a6
aV:
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[98]))) = q
	if q != 0 {
		goto aY
	}
	dh = 18899116
	di = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = di & base.I32_rotl(int32(-2), b8)
	d = f
	l = t
	goto a
aW:
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = q
	goto aX
aZ:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+24)) = q
	goto a0
g:
	*(*int32)(unsafe.Add(a, uint32(d+ak))) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak | 1
	if d != cc {
		w = ak
		goto aM
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = ak
	goto d
o:
	if al == 0 {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cl = ck << 2
	ds = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[98])))
	if ds == h {
		goto a7
	}
	dv = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if h == dv {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = r
a9:
	if r == 0 {
		goto g
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = al
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aT != 0 {
		goto bb
	}
bc:
	aU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aU == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+24)) = r
	goto g
bd:
	r = 0
	goto o
aL:
	dk = *(*int32)(unsafe.Add(a, _consts[96]))
	if dk == h {
		goto be
	}
	cc = *(*int32)(unsafe.Add(a, _consts[97]))
	if cc == h {
		goto bf
	}
	ak = aj&-8 + l
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(aj) <= 255 {
		goto bg
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if J != h {
		goto bh
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ce != 0 {
		goto bi
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cf == 0 {
		goto bd
	}
	cg = cf
	ch = h + 16
bj:
	am = cg
	an = ch
	K = am
	aS = an
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if ci != 0 {
		am = ci
		an = K + 20
		K = am
		aS = an
		goto u
	}
	cj = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if cj != 0 {
		am = cj
		an = K + 16
		K = am
		aS = an
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	r = K
	goto o
be:
	*(*int32)(unsafe.Add(a, _consts[96])) = d
	dl = 18899124
	dm = *(*int32)(unsafe.Add(a, _consts[103]))
	ca = dm + l
	*(*int32)(unsafe.Add(a, _consts[103])) = ca
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ca | 1
	dn = *(*int32)(unsafe.Add(a, _consts[97]))
	if d != dn {
		goto i
	}
	cb = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = cb
	*(*int32)(unsafe.Add(a, _consts[97])) = cb
	goto d
bf:
	*(*int32)(unsafe.Add(a, _consts[97])) = d
	do = 18899120
	dp = *(*int32)(unsafe.Add(a, _consts[99]))
	at = dp + l
	*(*int32)(unsafe.Add(a, _consts[99])) = at
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at | 1
	*(*int32)(unsafe.Add(a, uint32(d+at))) = at
	goto d
bg:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aR != J {
		*(*int32)(unsafe.Add(a, uint32(J)+8)) = aR
		*(*int32)(unsafe.Add(a, uint32(aR)+12)) = J
		goto g
	}
	dq = 18899112
	dr = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = dr & base.I32_rotl(int32(-2), int32(uint32(aj)>>3))
	goto g
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cd
	r = J
	goto o
bi:
	cg = ce
	ch = h + 20
	goto bj
a7:
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[98]))) = r
	if r != 0 {
		goto ba
	}
	dt = 18899116
	du = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = du & base.I32_rotl(int32(-2), ck)
	goto g
a8:
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = r
	goto a9
bb:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+24)) = r
	goto bc
aN:
	aV = w & 248
	cm = aV + 18899152
	cn = *(*int32)(unsafe.Add(a, _consts[102]))
	co = int32(1) << (uint(int32(uint32(w)>>3)) % 32)
	if cn&co == 0 {
		goto bk
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[104])))
	aW = dw
bl:
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[104]))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aW
	goto d
bk:
	*(*int32)(unsafe.Add(a, _consts[102])) = int32(int64(co) | int64(cn))
	aW = cm
	goto bl
aO:
	cp = base.I32_clz(int32(uint32(w) >> 8))
	cq = 1
	Q = int32(uint32(w)>>(uint(38-cp)%32))&cq | cp<<(uint(cq)%32) ^ 62
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[98]))) = d
	*(*int32)(unsafe.Add(a, _consts[101])) = int32(int64(cs) | int64(cr))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aX + 18899416
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	goto d
aR:
	ct = 25 - int32(uint32(Q)>>1)
	goto aS
aU:
	cw = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cw
	goto i
Q:
	m.StepsLeft = b
	return 0
R:
	cy = -4
	goto S
T:
	a0 = cz
	goto U
V:
	base.MemoryCopy(m, aZ, l0, a0)
	goto W
}
