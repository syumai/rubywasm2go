package p67

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p57"
	"unsafe"
)

func Fn1054(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, gh, gi, gj, gk, gl, D, gm, gn, gp, gq, gr, gs, gt, gu, c int32
	var Z, aT, ea, J, t, e, eb, gv, gw, gx, gy, gz, gA, gB, f, gC int32
	var ec, ed, aU, aV, gD, ee, ef, cG, cH, u, gE, eg, aW, bz, gF, aa int32
	var gG, eh, ei, gH, gI, aX, gJ, cI, ej, ek, el, gK, bA, em, bB, gL int32
	var bC, bD, aY, aZ, gM, gN, en, gO, cJ, gP, bE, cK, eo, a0, cL, gQ int32
	var ab, bF, ep, eq, er, es, K, L, ac, ad, ae, gR, et, eu, ev, ew int32
	var bG, af, gS, ex, ey, cM, cN, v, gT, ez, a1, bH, gU, ag, gV, eA int32
	var gW, gX, a2, gY, cO, eB, eC, eD, gZ, bI, eE, bJ, g0, bK, bL, a3 int32
	var a4, g1, g2, g3, cP, g4, bM, cQ, eF, a5, cR, g5, ah, bN, eG, eH int32
	var eI, eJ, N, O, ai, aj, ak, g6, cS, g7, g8, eK, eL, eM, bO, al int32
	var g9, eN, eO, cT, cU, w, ha, eP, a6, bP, hb, am, hc, eQ, hd, he int32
	var a7, hf, cV, eR, eS, eT, hg, bQ, eU, bR, hh, bS, bT, a8, a9, hi int32
	var hj, hk, cW, hl, bU, cX, eV, ba, cY, hm, an, bV, eW, eX, eY, eZ int32
	var P, Q, ao, ap, aq, hn, e0, E, cZ, e1, bW, ar, ho, bX, hp, e2 int32
	var as, bY, hq, e3, bb, bZ, hr, x, hs, e4, ht, hu, R, hv, b0, hw int32
	var S, e5, c0, e6, hx, b1, c1, c2, c3, hy, hz, hA, at, bc, e7, e8 int32
	var b2, hB, b3, hC, b4, b5, hD, hE, hF, e9, b6, c4, c5, c6, c7, hG int32
	var fa, fb, F, au, b7, bd, be, hH, bf, hI, c8, hJ, hK, hL, hM, hN int32
	var av, hO, hP, hQ, hR, hS, hT, T, b8, c9, b9, fc, fd, hU, hV, hW int32
	var hX, hY, hZ, h0, fe, h1, h2, ff, ca, r, h3, fg, fh, h4, fi, da int32
	var db, dc, h5, fj, h6, h7, dd, h8, h9, ia, de, ib, ic, id, ie, ig int32
	var ih, ii, aw, ij, ik, il, fk, im, cb, in, io, d, p, bg, fl, bh int32
	var y, ip, df, iq, ir, fm, fn, is, fo, fp, dg, z, dh, it, fq, bi int32
	var cc, iu, ax, iv, fr, iw, ix, bj, iy, cd, iz, fs, ft, iA, ce, fu int32
	var cf, iB, cg, ch, bk, bl, iC, iD, iE, di, iF, ci, dj, fv, dk, bm int32
	var iG, ay, cj, fw, fx, fy, fz, az, bn, aA, A, B, iH, fA, bo, fB int32
	var bp, iI, dl, iJ, iK, fC, ck, iL, dm, fD, iM, iN, dn, fE, iO, iP int32
	var do, fF, iQ, iR, fG, cl, iS, dp, dq, cm, dr, s, ds, iT, iU, iV int32
	var fH, fI, dt, du, U, iW, fJ, cn, bq, iX, co, iY, fK, iZ, i0, V int32
	var i1, aB, dv, aC, cp, fL, i2, cq, dw, dx, dy, dz, dA, i3, i4, i5 int32
	var br, fM, fN, bs, fO, fP, i6, cr, fQ, cs, fR, dB, dC, dD, ct, i7 int32
	var i8, i9, fS, aD, W, X, aE, aF, aG, ja, fT, jb, q, cu, cv, cw int32
	var aH, C, Y, jc, fU, fV, dE, dF, G, jd, fW, bt, cx, je, aI, jf int32
	var fX, jg, jh, cy, ji, fY, fZ, f0, jj, dG, f1, dH, cz, cA, bu, bv int32
	var jk, jl, jm, jn, cB, dI, bw, dJ, jo, aJ, dK, f2, f3, aK, aL, bx int32
	var by, jp, f4, jq, f5, aM, aN, aO, aP, aQ, aR, aS, jr, f6, dL, dM int32
	var dN, dO, dP, dQ, js, jt, cC, ju, jv, jw, f7, dR, dS, dT, dU, dV int32
	var dW, jx, jy, cD, jz, jA, jB, f8, dX, dY, dZ, d0, d1, d2, jC, jD int32
	var cE, jE, jF, jG, f9, d3, d4, d5, d6, d7, d8, jH, jI, cF, jJ, jK int32
	var jL, ga, gb, gc, gd, ge, gf, gg, jM, jN, d9, jO, jP, jQ, g, h int32
	var i, j, k, l, n, o, jR, jS, jT, jU, jV, jW, H, jX, jY, jZ int32
	var j0, j1, j2 int64
	_ = jl
	I = 0
	gh = m.G1
	if gh == 2 {
		goto r
	}
	c = l0
	Z = l1
	aT = I
	ea = I
	J = I
	t = I
	e = I
	eb = I
s:
	gv = m.G1
	if gv == 2 {
		goto t
	}
	f = I
u:
	gC = m.G1
	if gC == 0 {
		goto v
	}
	aU = ea
	aV = eb
w:
	gD = m.G1
	if gD == 0 {
		goto x
	}
	cG = Z
	cH = aT
	u = aU
y:
	gE = m.G1
	if gE == 0 {
		goto z
	}
	aW = cG
	bz = cH
A:
	gF = m.G1
	if gF == 0 {
		goto B
	}
	aa = J
C:
	gG = m.G1
	eh = 0
	if base.B2i32(gG == eh)|base.B2i32(f == eh) != 0 {
		goto D
	}
	aX = aW
E:
	gJ = m.G1
	if gJ == 0 {
		goto F
	}
	ek = aX
	el = aa
G:
	gK = m.G1
	if gK == 0 {
		goto H
	}
	bC = ek
	bD = bz
	aY = el
	aZ = t
I:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(f == 1) != 0 {
		goto J
	}
	cJ = u
K:
	gP = m.G1
	if gP == 0 {
		K = bC
		L = bD
		ac = cJ
		ad = aY
		ae = aZ
		goto c
	}
	bE = bC
	cK = bD
	eo = cJ
	a0 = aY
	cL = aZ
L:
	gQ = m.G1
	if gQ == 0 {
		goto M
	}
	eq = bE
	er = cK
	es = eo
N:
	K = eq
	L = er
	ac = es
	ad = a0
	ae = cL
c:
	gR = m.G1
	if gR == 0 {
		goto O
	}
	eu = K
	ev = L
	ew = ac
	bG = ad
	af = ae
P:
	gS = m.G1
	if gS == 0 {
		goto Q
	}
	cM = eu
	cN = ev
	v = ew
R:
	gT = m.G1
	if gT == 0 {
		goto S
	}
	a1 = cM
	bH = cN
T:
	gU = m.G1
	if gU == 0 {
		goto U
	}
	ag = bG
V:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(f == 2) != 0 {
		goto W
	}
	a2 = a1
X:
	gY = m.G1
	if gY == 0 {
		goto Y
	}
	eC = a2
	eD = ag
Z:
	gZ = m.G1
	if gZ == 0 {
		goto aa
	}
	bK = eC
	bL = bH
	a3 = eD
	a4 = af
ab:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(f == 3) != 0 {
		goto ac
	}
	cP = v
ad:
	g4 = m.G1
	if g4 == 0 {
		N = bK
		O = bL
		ai = cP
		aj = a3
		ak = a4
		goto d
	}
	bM = bK
	cQ = bL
	eF = cP
	a5 = a3
	cR = a4
ae:
	g5 = m.G1
	if g5 == 0 {
		goto af
	}
	eH = bM
	eI = cQ
	eJ = eF
ag:
	N = eH
	O = eI
	ai = eJ
	aj = a5
	ak = cR
d:
	g6 = m.G1
	if g6 == 0 {
		goto ah
	}
	eK = N
	eL = O
	eM = ai
	bO = aj
	al = ak
ai:
	g9 = m.G1
	if g9 == 0 {
		goto aj
	}
	cT = eK
	cU = eL
	w = eM
ak:
	ha = m.G1
	if ha == 0 {
		goto al
	}
	a6 = cT
	bP = cU
am:
	hb = m.G1
	if hb == 0 {
		goto an
	}
	am = bO
ao:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(f == 4) != 0 {
		goto ap
	}
	a7 = a6
aq:
	hf = m.G1
	if hf == 0 {
		goto ar
	}
	eS = a7
	eT = am
as:
	hg = m.G1
	if hg == 0 {
		goto at
	}
	bS = eS
	bT = bP
	a8 = eT
	a9 = al
au:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(f == 5) != 0 {
		goto av
	}
	cW = w
aw:
	hl = m.G1
	if hl == 0 {
		P = bS
		Q = bT
		ao = cW
		ap = a8
		aq = a9
		goto e
	}
	bU = bS
	cX = bT
	eV = cW
	ba = a8
	cY = a9
ax:
	hm = m.G1
	if hm == 0 {
		goto ay
	}
	eX = bU
	eY = cX
	eZ = eV
az:
	P = eX
	Q = eY
	ao = eZ
	ap = ba
	aq = cY
e:
	hn = m.G1
	if hn == 0 {
		goto aA
	}
	E = P
	cZ = Q
	e1 = ao
	bW = ap
	ar = aq
aB:
	ho = m.G1
	if ho != 0 {
		goto aC
	}
	bX = base.B2i32(E&1 == 0)
aD:
	hp = m.G1
	if hp == 0 {
		goto aE
	}
	as = cZ
	bY = bX
aF:
	hq = m.G1
	if hq == 0 {
		goto aG
	}
	bb = bY
	bZ = bW
aH:
	hr = m.G1
	if hr == 0 {
		goto aI
	}
	x = bZ
aJ:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(f == 6) != 0 {
		goto aK
	}
	R = bb
aL:
	hv = m.G1
	if hv == 0 {
		goto aM
	}
	b1 = c
	c1 = as
	c2 = R
	c3 = ar
aN:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(f == 7) != 0 {
		goto aO
	}
aP:
	hA = m.G1
	if hA == 0 {
		goto aQ
	}
	at = b1
	bc = c1
	e7 = c2
	e8 = x
	b2 = c3
aR:
	hB = m.G1
	if hB == 0 {
		goto aS
	}
	b4 = e7
	b5 = e8
aT:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(f == 8) != 0 {
		goto aU
	}
	e9 = b4
aV:
	b6 = at
	c4 = bc
	c5 = e9
	c6 = b5
	c7 = b2
k:
	hG = m.G1
	if hG == 0 {
		goto aW
	}
	fb = c4
aX:
	F = b6
	au = fb
	b7 = c5
	bd = c6
	be = c7
l:
	hH = m.G1
	if hH == 0 {
		goto aY
	}
	bf = E
aZ:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(f == 9) != 0 {
		goto a0
	}
	cb = b7
a1:
	in = m.G1
	if in == 0 {
		goto a2
	}
	d = F
	p = bf
	bg = au
	fl = cb
	bh = bd
	y = be
a3:
	ip = m.G1
	if ip != 0 {
		goto a4
	}
	df = base.B2i32(p&254 == 14)
a5:
	iq = m.G1
	if iq == 0 {
		goto a6
	}
	dg = bg
	z = df
	dh = bh
a7:
	it = m.G1
	if it == 0 {
		goto a8
	}
	bi = dg
	cc = dh
a9:
	iu = m.G1
	if iu == 0 {
		goto ba
	}
	ax = e
bb:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(f == 10) != 0 {
		goto bc
	}
	bj = bi
bd:
	iy = m.G1
	if iy == 0 {
		goto be
	}
	fs = bj
	ft = ax
bf:
	iA = m.G1
	if iA == 0 {
		goto bg
	}
	cg = fs
	ch = cc
	bk = y
	bl = ft
bh:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(f == 11) != 0 {
		goto bi
	}
	di = z
bj:
	iF = m.G1
	if iF == 0 {
		az = cg
		bn = di
		aA = ch
		A = bk
		B = bl
		goto f
	}
	ci = cg
	dj = di
	fv = ch
	dk = bk
	bm = bl
bk:
	iG = m.G1
	if iG == 0 {
		goto bl
	}
	fx = ci
	fy = dj
	fz = fv
bm:
	az = fx
	bn = fy
	aA = fz
	A = dk
	B = bm
f:
	iH = m.G1
	if iH == 0 {
		goto bn
	}
	cm = p
	dr = az
	s = bn
	ds = aA
bo:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(f == 12) != 0 {
		goto bp
	}
bq:
	iV = m.G1
	if iV == 0 {
		goto br
	}
	dt = cm
	du = dr
	U = ds
bs:
	iW = m.G1
	if iW == 0 {
		goto bt
	}
	cn = dt
	bq = du
bu:
	iX = m.G1
	if iX == 0 {
		goto bv
	}
	co = cn
bw:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(f == 13) != 0 {
		goto bx
	}
	V = U
by:
	i1 = m.G1
	if i1 == 0 {
		goto bz
	}
	cq = d
	dw = co
	dx = bq
	dy = V
	dz = A
	dA = B
bA:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(f == 14) != 0 {
		goto bB
	}
bC:
	i5 = m.G1
	if i5 == 0 {
		goto bD
	}
	br = cq
	fM = dw
	fN = dx
	bs = dy
	fO = dz
	fP = dA
bE:
	i6 = m.G1
	if i6 == 0 {
		goto bF
	}
	dB = fM
	dC = fN
	dD = fO
	ct = fP
bG:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(f == 15) != 0 {
		goto bH
	}
	fS = bs
bI:
	aD = br
	W = dB
	X = dC
	aE = fS
	aF = dD
	aG = ct
g:
	ja = m.G1
	if ja == 0 {
		goto bJ
	}
	q = aD
	cu = W
	cv = X
	cw = s
	aH = aE
	C = aF
	Y = aG
i:
	jc = m.G1
	if jc == 0 {
		goto bK
	}
	dE = cu
	dF = cv
	G = cw
bL:
	jd = m.G1
	if jd == 0 {
		goto bM
	}
	bt = dE
	cx = dF
bN:
	je = m.G1
	if je == 0 {
		goto bO
	}
	aI = aH
bP:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(f == 16) != 0 {
		goto bQ
	}
	cy = bt
bR:
	ji = m.G1
	if ji == 0 {
		goto bS
	}
	fZ = cy
	f0 = aI
bT:
	jj = m.G1
	if jj == 0 {
		goto bU
	}
	cz = fZ
	cA = cx
	bu = f0
	bv = C
bV:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(f == 17) != 0 {
		goto bW
	}
bX:
	jn = m.G1
	if jn == 0 {
		aK = cz
		aL = cA
		bx = bu
		by = bv
		goto h
	}
	cB = cz
	dI = cA
	bw = bu
	dJ = bv
bY:
	jo = m.G1
	if jo == 0 {
		goto bZ
	}
	f2 = cB
	f3 = dI
b0:
	aK = f2
	aL = f3
	bx = bw
	by = dJ
h:
	jp = m.G1
	if jp == 0 {
		goto b1
	}
	f5 = q
b2:
	aM = f5
	aN = aK
	aO = aL
	aP = G
	aQ = bx
	aR = by
	aS = Y
b:
	jr = m.G1
	if jr == 0 {
		goto b3
	}
	f6 = aM
	dL = aN
	dM = aO
	dN = aP
	dO = aQ
	dP = aR
	dQ = aS
b4:
	js = m.G1
	if js == 0 {
		goto b5
	}
	cC = f6
b6:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(f == 18) != 0 {
		goto b7
	}
b8:
	jw = m.G1
	if jw == 0 {
		goto b9
	}
	f7 = cC
	dR = dL
	dS = dM
	dT = dN
	dU = dO
	dV = dP
	dW = dQ
ca:
	jx = m.G1
	if jx == 0 {
		goto cb
	}
	cD = f7
cc:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(f == 19) != 0 {
		goto cd
	}
ce:
	jB = m.G1
	if jB == 0 {
		goto cf
	}
	f8 = cD
	dX = dR
	dY = dS
	dZ = dT
	d0 = dU
	d1 = dV
	d2 = dW
cg:
	jC = m.G1
	if jC == 0 {
		goto ch
	}
	cE = f8
ci:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(f == 20) != 0 {
		goto cj
	}
ck:
	jG = m.G1
	if jG == 0 {
		goto cl
	}
	f9 = cE
	d3 = dX
	d4 = dY
	d5 = dZ
	d6 = d0
	d7 = d1
	d8 = d2
cm:
	jH = m.G1
	if jH == 0 {
		goto cn
	}
	cF = f9
co:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(f == 21) != 0 {
		goto cp
	}
cq:
	jL = m.G1
	if jL == 0 {
		goto cr
	}
	ga = cF
	gb = d3
	gc = d4
	gd = d5
	ge = d6
	gf = d7
	gg = d8
cs:
	jM = m.G1
	if jM == 0 {
		goto ct
	}
	d9 = ga
cu:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(f == 22) != 0 {
		goto cv
	}
cw:
	jQ = m.G1
	if jQ == 0 {
		goto cx
	}
	m.StepsLeft = b
	return
r:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 32
	gl = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(D)))
	gn = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(D)+16))
	gr = *(*int32)(unsafe.Add(a, uint32(D)+20))
	gs = *(*int32)(unsafe.Add(a, uint32(D)+24))
	gt = *(*int32)(unsafe.Add(a, uint32(D)+28))
	gu = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = gm
	Z = gu
	aT = gn
	ea = gq
	J = gp
	t = gr
	e = gs
	eb = gt
	goto s
a:
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = o
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 4
	jW = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = aV
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 32
	m.StepsLeft = b
	return
t:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	f = gB
	goto u
v:
	ec = m.G0
	ed = ec - 16
	m.G0 = ed
	aU = ec
	aV = ed
	goto w
x:
	switch Z {
	case 0:
		eu = Z
		ev = aT
		ew = aU
		bG = J
		af = t
		goto P
	default:
		E = Z
		cZ = aT
		e1 = aU
		bW = J
		ar = t
		goto aB
	case 2:
		eK = Z
		eL = aT
		eM = aU
		bO = J
		al = t
		goto ai
	case 6:
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ef = ee + 4
	cG = ef
	cH = base.B2i32(4096 <= uint32(ef))
	u = ee
	goto y
z:
	if cH != 0 {
		eg = *(*int32)(unsafe.Add(a, uint32(c)+12))
		aW = eg
		bz = base.B2i32(eg == 0)
		goto A
	}
	K = cG
	L = u
	ac = u
	ad = J
	ae = t
	goto c
B:
	if bz != 0 {
		ek = aW
		el = J
		goto G
	}
	aa = c + 56
	goto C
D:
	ei = 1
	m.StepsLeft = b - 1
	gH = Fn12649(m, aa, ei, u, aW)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == ei {
		g = c
		h = aW
		i = bz
		j = u
		k = aa
		l = t
		n = e
		o = 0
		goto a
	}
	aX = gH
	goto E
F:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ej = base.B2i32(uint32(aX) < uint32(cI))
	if uint32(aX) < uint32(cI) {
		bE = aX
		cK = cI
		eo = ej
		a0 = aa
		cL = t
		goto L
	}
	K = 4
	L = 0
	ac = ej
	ad = aa
	ae = t
	goto c
H:
	bA = 0
	em = 4
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gL = base.B2i32(bB == bA)
	if bB == bA {
		K = em
		L = bA
		ac = u
		ad = bB
		ae = gL
		goto c
	}
	bC = em
	bD = bA
	aY = bB
	aZ = c + 56
	goto I
J:
	m.StepsLeft = b - 1
	gN = Fn9530(m, aY, aZ, u)
	a = m.M
	b = m.StepsLeft
	en = 1
	gO = m.G1
	if gO == en {
		g = c
		h = bC
		i = bD
		j = u
		k = aY
		l = aZ
		n = e
		o = en
		goto a
	}
	cJ = gN
	goto K
M:
	ab = cK - bE
	if ab != 0 {
		goto cy
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ab
	bF = ab + 4
	ep = base.B2i32(4096 <= uint32(bF))
	if 4096 <= uint32(bF) {
		f6 = c
		dL = bF
		dM = ab
		dN = ep
		dO = a0
		dP = cL
		dQ = e
		goto b4
	}
	eq = bF
	er = ab
	es = ep
	goto N
cy:
	base.MemoryCopy(m, a0, bE+a0, ab)
	goto cz
O:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = K
	et = c + L
	*(*int32)(unsafe.Add(a, uint32(et)+56)) = 1702195828
	aM = et
	aN = K
	aO = L
	aP = ac
	aQ = ad
	aR = ae
	aS = e
	goto b
Q:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ey = ex + 5
	cM = ey
	cN = base.B2i32(4096 <= uint32(ey))
	v = ex
	goto R
S:
	if cN != 0 {
		ez = *(*int32)(unsafe.Add(a, uint32(c)+12))
		a1 = ez
		bH = base.B2i32(ez == 0)
		goto T
	}
	N = cM
	O = v
	ai = v
	aj = bG
	ak = af
	goto d
U:
	if bH != 0 {
		eC = a1
		eD = bG
		goto Z
	}
	ag = c + 56
	goto V
W:
	eA = 1
	m.StepsLeft = b - 1
	gW = Fn12649(m, ag, eA, v, a1)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == eA {
		g = c
		h = a1
		i = bH
		j = v
		k = ag
		l = af
		n = e
		o = 2
		goto a
	}
	a2 = gW
	goto X
Y:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	eB = base.B2i32(uint32(a2) < uint32(cO))
	if uint32(a2) < uint32(cO) {
		bM = a2
		cQ = cO
		eF = eB
		a5 = ag
		cR = af
		goto ae
	}
	N = 5
	O = 0
	ai = eB
	aj = ag
	ak = af
	goto d
aa:
	bI = 0
	eE = 5
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g0 = base.B2i32(bJ == bI)
	if bJ == bI {
		N = eE
		O = bI
		ai = v
		aj = bJ
		ak = g0
		goto d
	}
	bK = eE
	bL = bI
	a3 = bJ
	a4 = c + 56
	goto ab
ac:
	m.StepsLeft = b - 1
	g2 = Fn9530(m, a3, a4, v)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		g = c
		h = bK
		i = bL
		j = v
		k = a3
		l = a4
		n = e
		o = 3
		goto a
	}
	cP = g2
	goto ad
af:
	ah = cQ - bM
	if ah != 0 {
		goto cA
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ah
	bN = ah + 5
	eG = base.B2i32(4096 <= uint32(bN))
	if 4096 <= uint32(bN) {
		f7 = c
		dR = bN
		dS = ah
		dT = eG
		dU = a5
		dV = cR
		dW = e
		goto ca
	}
	eH = bN
	eI = ah
	eJ = eG
	goto ag
cA:
	base.MemoryCopy(m, a5, bM+a5, ah)
	goto cB
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = N
	cS = c + O
	g7 = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(cS)+60)) = uint8(g7)
	g8 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cS)+56)) = g8
	aM = cS
	aN = N
	aO = O
	aP = ai
	aQ = aj
	aR = ak
	aS = e
	goto b
aj:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	eO = eN + 4
	cT = eO
	cU = base.B2i32(4096 <= uint32(eO))
	w = eN
	goto ak
al:
	if cU != 0 {
		eP = *(*int32)(unsafe.Add(a, uint32(c)+12))
		a6 = eP
		bP = base.B2i32(eP == 0)
		goto am
	}
	P = cT
	Q = w
	ao = w
	ap = bO
	aq = al
	goto e
an:
	if bP != 0 {
		eS = a6
		eT = bO
		goto as
	}
	am = c + 56
	goto ao
ap:
	eQ = 1
	m.StepsLeft = b - 1
	hd = Fn12649(m, am, eQ, w, a6)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == eQ {
		g = c
		h = a6
		i = bP
		j = w
		k = am
		l = al
		n = e
		o = 4
		goto a
	}
	a7 = hd
	goto aq
ar:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	eR = base.B2i32(uint32(a7) < uint32(cV))
	if uint32(a7) < uint32(cV) {
		bU = a7
		cX = cV
		eV = eR
		ba = am
		cY = al
		goto ax
	}
	P = 4
	Q = 0
	ao = eR
	ap = am
	aq = al
	goto e
at:
	bQ = 0
	eU = 4
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hh = base.B2i32(bR == bQ)
	if bR == bQ {
		P = eU
		Q = bQ
		ao = w
		ap = bR
		aq = hh
		goto e
	}
	bS = eU
	bT = bQ
	a8 = bR
	a9 = c + 56
	goto au
av:
	m.StepsLeft = b - 1
	hj = Fn9530(m, a8, a9, w)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		g = c
		h = bS
		i = bT
		j = w
		k = a8
		l = a9
		n = e
		o = 5
		goto a
	}
	cW = hj
	goto aw
ay:
	an = cX - bU
	if an != 0 {
		goto cC
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = an
	bV = an + 4
	eW = base.B2i32(4096 <= uint32(bV))
	if 4096 <= uint32(bV) {
		f8 = c
		dX = bV
		dY = an
		dZ = eW
		d0 = ba
		d1 = cY
		d2 = e
		goto cg
	}
	eX = bV
	eY = an
	eZ = eW
	goto az
cC:
	base.MemoryCopy(m, ba, bU+ba, an)
	goto cD
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P
	e0 = c + Q
	*(*int32)(unsafe.Add(a, uint32(e0)+56)) = 1819047278
	aM = e0
	aN = P
	aO = Q
	aP = ao
	aQ = ap
	aR = aq
	aS = e
	goto b
aC:
	bX = e1
	goto aD
aE:
	if bX != 0 {
		d = c
		p = E
		bg = cZ
		fl = bX
		bh = bW
		y = ar
		goto a3
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	as = e2
	bY = base.B2i32(4294963199 < uint32(e2-4084))
	goto aF
aG:
	if bY != 0 {
		F = c
		au = as
		b7 = bY
		bd = bW
		be = ar
		goto l
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = e3
	bZ = base.B2i32(e3 == 0)
	goto aH
aI:
	if bZ != 0 {
		at = c
		bc = as
		e7 = bb
		e8 = bZ
		b2 = ar
		goto aR
	}
	x = c + 56
	goto aJ
aK:
	e4 = 1
	m.StepsLeft = b - 1
	ht = Fn12649(m, x, e4, as, bb)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == e4 {
		g = c
		h = E
		i = as
		j = bb
		k = x
		l = ar
		n = e
		o = 6
		goto a
	}
	R = ht
	goto aL
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hw = base.B2i32(uint32(b0) <= uint32(R))
	if uint32(b0) <= uint32(R) {
		b6 = c
		c4 = b0
		c5 = R
		c6 = x
		c7 = hw
		goto k
	}
	S = b0 - R
	e5 = 0
	c0 = base.B2i32(S == e5)
	if c0 == e5 {
		goto cE
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = S
	e6 = base.B2i32(4294963199 < uint32(S-4084))
	if 4294963199 < uint32(S-4084) {
		F = c
		au = S
		b7 = e6
		bd = x
		be = c0
		goto l
	}
	hx = *(*int32)(unsafe.Add(a, _consts[2]))
	b1 = hx
	c1 = S
	c2 = e6
	c3 = c0
	goto aN
cE:
	base.MemoryCopy(m, x, R+x, S)
	goto cF
aO:
	m.StepsLeft = b - 1
	Fn5048(m, b1, 25218800, 0)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		g = b1
		h = E
		i = c1
		j = c2
		k = x
		l = c3
		n = e
		o = 7
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	b3 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	hC = base.B2i32(b3 == 0)
	if b3 == 0 {
		b6 = at
		c4 = bc
		c5 = b3
		c6 = hC
		c7 = b2
		goto k
	}
	b4 = b3
	b5 = at + 56
	goto aT
aU:
	m.StepsLeft = b - 1
	hE = Fn9530(m, b4, b5, bc)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		g = at
		h = E
		i = bc
		j = b4
		k = b5
		l = b2
		n = e
		o = 8
		goto a
	}
	e9 = hE
	goto aV
aW:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b6)+52)) = fa
	fb = fa
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(aV))) = E >> 1
	bf = F + au + 56
	goto aZ
a0:
	c8 = 0
	hJ = m.G1
	if hJ == 2 {
		goto cG
	}
	T = bf
	b8 = 12
	c9 = 25284705
	b9 = aV
	fc = c8
	fd = c8
cH:
	hU = m.G1
	if hU == 2 {
		goto cI
	}
	fe = c8
cJ:
	h1 = m.G1
	if h1 == 0 {
		goto cK
	}
	ca = fc
	r = fd
cL:
	h3 = m.G1
	if h3 == 0 {
		goto cM
	}
	db = b8
	dc = ca
cN:
	h5 = m.G1
	fj = 0
	if base.B2i32(h5 == fj)|base.B2i32(fe == fj) != 0 {
		goto cO
	}
	dd = dc
cP:
	h8 = m.G1
	if h8 == 0 {
		goto cQ
	}
cR:
	de = dd
m:
	ib = m.G1
	if ib == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	im = m.G1
	if im == 1 {
		g = F
		h = bf
		i = au
		j = b7
		k = bd
		l = be
		n = e
		o = 9
		goto a
	}
	cb = fk
	goto a1
cG:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 24
	hN = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = *(*int32)(unsafe.Add(a, uint32(av)))
	hP = *(*int32)(unsafe.Add(a, uint32(av)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(av)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(av)+12))
	hS = *(*int32)(unsafe.Add(a, uint32(av)+16))
	hT = *(*int32)(unsafe.Add(a, uint32(av)+20))
	T = hO
	b8 = hP
	c9 = hQ
	b9 = hR
	fc = hT
	fd = hS
	goto cH
cT:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = 0
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = T
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = dc
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 24
	fk = 0
	goto n
cI:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	fe = h0
	goto cJ
cK:
	h2 = m.G0
	ff = h2 - 32
	m.G0 = ff
	ca = base.B2i32(T == 0)
	r = ff
	goto cL
cM:
	if ca == 0 {
		goto cU
	}
	fh = ca
cV:
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = T
	h4 = 520
	*(*uint16)(unsafe.Add(a, uint32(r)+12)) = uint16(h4)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 4438
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = fi
	if T != 0 {
		goto cW
	}
	da = fi
cX:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = da
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = da
	db = r + 4
	dc = fh
	goto cN
cU:
	fg = -1
	if b8 <= 0 {
		de = fg
		goto m
	}
	fh = fg
	goto cV
cW:
	da = b8 - 1
	goto cX
cO:
	m.StepsLeft = b - 1
	h6 = Fn9372(m, db, c9, b9)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		goto cT
	}
	dd = h6
	goto cP
cQ:
	if T == 0 {
		de = dd
		goto m
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ia = 0
	*(*uint8)(unsafe.Add(a, uint32(h9))) = uint8(ia)
	goto cR
cS:
	m.G0 = r + 32
	fk = de
	goto n
a2:
	io = *(*int32)(unsafe.Add(a, uint32(F)+52))
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = cb + io
	aM = F
	aN = bf
	aO = au
	aP = cb
	aQ = bd
	aR = be
	aS = e
	goto b
a4:
	df = fl
	goto a5
a6:
	if df == 0 {
		goto cY
	}
cZ:
	fo = *(*int32)(unsafe.Add(a, uint32(d)+52))
	fp = fo + 26
	dg = fp
	z = fo
	dh = base.B2i32(4096 <= uint32(fp))
	goto a7
cY:
	ir = base.B2i32(p == 0)
	if p == 0 {
		q = d
		cu = p
		cv = bg
		cw = ir
		aH = bh
		C = y
		Y = e
		goto i
	}
	fm = p & 2
	if fm != 0 {
		q = d
		cu = p
		cv = bg
		cw = fm
		aH = bh
		C = y
		Y = e
		goto i
	}
	fn = *(*int32)(unsafe.Add(a, uint32(p)))
	is = base.B2i32(fn&31 != 20)
	if fn&31 != 20 {
		q = d
		cu = p
		cv = bg
		cw = is
		aH = bh
		C = y
		Y = e
		goto i
	}
	goto cZ
a8:
	if dh != 0 {
		fq = *(*int32)(unsafe.Add(a, uint32(d)+12))
		bi = fq
		cc = base.B2i32(fq == 0)
		goto a9
	}
	az = dg
	bn = z
	aA = z
	A = y
	B = e
	goto f
ba:
	if cc != 0 {
		fs = bi
		ft = e
		goto bf
	}
	ax = d + 56
	goto bb
bc:
	fr = 1
	m.StepsLeft = b - 1
	iw = Fn12649(m, ax, fr, z, bi)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == fr {
		g = d
		h = p
		i = bi
		j = z
		k = cc
		l = y
		n = ax
		o = 10
		goto a
	}
	bj = iw
	goto bd
be:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+52))
	iz = base.B2i32(uint32(bj) < uint32(cd))
	if uint32(bj) < uint32(cd) {
		ci = bj
		dj = cd
		fv = iz
		dk = y
		bm = ax
		goto bk
	}
	az = 26
	bn = cd
	aA = 0
	A = y
	B = ax
	goto f
bg:
	ce = 0
	fu = 26
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iB = base.B2i32(cf == ce)
	if cf == ce {
		az = fu
		bn = z
		aA = ce
		A = iB
		B = cf
		goto f
	}
	cg = fu
	ch = ce
	bk = d + 56
	bl = cf
	goto bh
bi:
	m.StepsLeft = b - 1
	iD = Fn9530(m, bl, bk, z)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		g = d
		h = p
		i = cg
		j = z
		k = ch
		l = bk
		n = bl
		o = 11
		goto a
	}
	di = iD
	goto bj
bl:
	ay = dj - ci
	if ay != 0 {
		goto c0
	}
c1:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ay
	cj = ay + 26
	fw = base.B2i32(4096 <= uint32(cj))
	if 4096 <= uint32(cj) {
		f9 = d
		d3 = p
		d4 = cj
		d5 = fw
		d6 = ay
		d7 = dk
		d8 = bm
		goto cm
	}
	fx = cj
	fy = fw
	fz = ay
	goto bm
c0:
	base.MemoryCopy(m, bm, ci+bm, ay)
	goto c1
bn:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = az
	fA = d + 56
	bo = aA + fA
	fB = int32(*(*uint16)(unsafe.Add(a, _consts[3])))
	*(*uint16)(unsafe.Add(a, uint32(bo)+24)) = uint16(fB)
	j0 = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(bo)+16)) = j0
	j1 = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = j1
	j2 = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(bo))) = j2
	bp = 0
	iI = m.G0
	dl = iI - 16
	if p == bp {
		goto j
	}
	if p&3 != 0 {
		goto j
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if iJ&31 != 20 {
		goto j
	}
	iK = *(*int32)(unsafe.Add(a, uint32(p+16)))
	dq = iK
o:
	cm = dq
	dr = bo
	s = fA
	ds = fB
	goto bo
j:
	if 44799 < uint32(p) {
		goto c2
	}
	fC = 8
c3:
	ck = int32(uint32(p) >> (uint(fC) % 32))
	if ck == 0 {
		dp = bp
		goto p
	}
	iL = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(iL) <= uint32(ck) {
		dp = bp
		goto p
	}
	dm = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = dm
	fD = dm + 20
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(dm+16))))
	if iM&1 == 0 {
		goto c4
	}
	dn = fD
c5:
	fE = int32(uint32(ck) >> 9)
	iO = *(*int32)(unsafe.Add(a, uint32(dn)))
	if uint32(iO) <= uint32(fE) {
		cl = bp
		goto q
	}
	iP = *(*int32)(unsafe.Add(a, uint32(dn+4)))
	do = *(*int32)(unsafe.Add(a, uint32(iP+fE<<2)))
	if do == 0 {
		cl = bp
		goto q
	}
	fF = do + 20
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(do+16))))
	if iQ&1 == 0 {
		goto c6
	}
	fG = fF
c7:
	cl = fG + ck&511<<3 + 8
q:
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = dl + 12
	if cl == 0 {
		goto c8
	}
	iS = *(*int32)(unsafe.Add(a, uint32(cl+4)))
	dp = iS
p:
	dq = dp
	goto o
c2:
	fC = 12
	goto c3
c4:
	iN = *(*int32)(unsafe.Add(a, uint32(fD)))
	dn = iN
	goto c5
c6:
	iR = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = iR
	goto c7
c8:
	dq = 0
	goto o
bp:
	m.StepsLeft = b - 1
	Fn1061(m, d, cm)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		g = d
		h = cm
		i = dr
		j = s
		k = ds
		l = A
		n = B
		o = 12
		goto a
	}
	goto bq
br:
	fH = *(*int32)(unsafe.Add(a, uint32(d)+52))
	fI = fH + 1
	dt = fI
	du = base.B2i32(4096 <= uint32(fI))
	U = fH
	goto bs
bt:
	if du != 0 {
		fJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
		cn = base.B2i32(fJ == 0)
		bq = fJ
		goto bu
	}
	aD = d
	W = dt
	X = U
	aE = U
	aF = A
	aG = B
	goto g
bv:
	if cn != 0 {
		br = d
		fM = cn
		fN = bq
		bs = U
		fO = A
		fP = B
		goto bE
	}
	co = 1
	goto bw
bx:
	fK = 1
	m.StepsLeft = b - 1
	iZ = Fn12649(m, s, fK, U, bq)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == fK {
		g = d
		h = co
		i = bq
		j = s
		k = U
		l = A
		n = B
		o = 13
		goto a
	}
	V = iZ
	goto by
bz:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dv = base.B2i32(uint32(aB) <= uint32(V))
	if uint32(aB) <= uint32(V) {
		aD = d
		W = co
		X = 0
		aE = V
		aF = dv
		aG = aB
		goto g
	}
	aC = aB - V
	if aC != 0 {
		goto c9
	}
da:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aC
	cp = aC + 1
	fL = base.B2i32(uint32(cp) < 4096)
	if uint32(cp) < 4096 {
		aD = d
		W = cp
		X = aC
		aE = fL
		aF = dv
		aG = aB
		goto g
	}
	i2 = *(*int32)(unsafe.Add(a, _consts[2]))
	cq = i2
	dw = cp
	dx = aC
	dy = fL
	dz = dv
	dA = aB
	goto bA
c9:
	base.MemoryCopy(m, s, s+V, aC)
	goto da
bB:
	m.StepsLeft = b - 1
	Fn5048(m, cq, 25218800, 0)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		g = cq
		h = dw
		i = dx
		j = s
		k = dy
		l = dz
		n = dA
		o = 14
		goto a
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	cr = 0
	fQ = 1
	cs = *(*int32)(unsafe.Add(a, uint32(br)+8))
	fR = base.B2i32(cs == cr)
	if cs == cr {
		aD = br
		W = fQ
		X = cr
		aE = bs
		aF = fR
		aG = cs
		goto g
	}
	dB = fQ
	dC = cr
	dD = fR
	ct = cs
	goto bG
bH:
	m.StepsLeft = b - 1
	i8 = Fn9530(m, ct, s, bs)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		g = br
		h = dB
		i = dC
		j = s
		k = bs
		l = dD
		n = ct
		o = 15
		goto a
	}
	fS = i8
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(aD)+52)) = W
	fT = X + s
	jb = 125
	*(*uint8)(unsafe.Add(a, uint32(fT))) = uint8(jb)
	aM = fT
	aN = W
	aO = X
	aP = s
	aQ = aE
	aR = aF
	aS = aG
	goto b
bK:
	fU = *(*int32)(unsafe.Add(a, uint32(q)+52))
	fV = fU + 2
	dE = fV
	dF = base.B2i32(4096 <= uint32(fV))
	G = fU
	goto bL
bM:
	if dF != 0 {
		fW = *(*int32)(unsafe.Add(a, uint32(q)+12))
		bt = fW
		cx = base.B2i32(fW == 0)
		goto bN
	}
	aK = dE
	aL = G
	bx = aH
	by = C
	goto h
bO:
	if cx != 0 {
		fZ = bt
		f0 = aH
		goto bT
	}
	aI = q + 56
	goto bP
bQ:
	fX = 1
	m.StepsLeft = b - 1
	jg = Fn12649(m, aI, fX, G, bt)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == fX {
		g = q
		h = bt
		i = cx
		j = G
		k = aI
		l = C
		n = Y
		o = 16
		goto a
	}
	cy = jg
	goto bR
bS:
	fY = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if uint32(cy) < uint32(fY) {
		cB = cy
		dI = fY
		bw = aI
		dJ = C
		goto bY
	}
	aK = 2
	aL = 0
	bx = aI
	by = C
	goto h
bU:
	dG = 0
	f1 = 2
	dH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dH == dG {
		aK = f1
		aL = dG
		bx = dH
		by = C
		goto h
	}
	cz = f1
	cA = dG
	bu = dH
	bv = q + 56
	goto bV
bW:
	m.StepsLeft = b - 1
	jl = Fn9530(m, bu, bv, G)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		g = q
		h = cz
		i = cA
		j = G
		k = bu
		l = bv
		n = Y
		o = 17
		goto a
	}
	goto bX
bZ:
	aJ = dI - cB
	if aJ != 0 {
		goto db
	}
dc:
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = aJ
	dK = aJ + 2
	if 4096 <= uint32(dK) {
		ga = q
		gb = dK
		gc = aJ
		gd = G
		ge = bw
		gf = dJ
		gg = Y
		goto cs
	}
	f2 = dK
	f3 = aJ
	goto b0
db:
	base.MemoryCopy(m, bw, cB+bw, aJ)
	goto dc
b1:
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = aK
	f4 = q + aL
	jq = 32123
	*(*uint16)(unsafe.Add(a, uint32(f4)+56)) = uint16(jq)
	f5 = f4
	goto b2
b3:
	m.G0 = aV + 16
	m.StepsLeft = b
	return
b5:
	jt = *(*int32)(unsafe.Add(a, _consts[2]))
	cC = jt
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn5048(m, cC, 25218800, 0)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		g = cC
		h = dL
		i = dM
		j = dN
		k = dO
		l = dP
		n = dQ
		o = 18
		goto a
	}
	goto b8
b9:
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	jy = *(*int32)(unsafe.Add(a, _consts[2]))
	cD = jy
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn5048(m, cD, 25218800, 0)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		g = cD
		h = dR
		i = dS
		j = dT
		k = dU
		l = dV
		n = dW
		o = 19
		goto a
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	jD = *(*int32)(unsafe.Add(a, _consts[2]))
	cE = jD
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn5048(m, cE, 25218800, 0)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		g = cE
		h = dX
		i = dY
		j = dZ
		k = d0
		l = d1
		n = d2
		o = 20
		goto a
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	jI = *(*int32)(unsafe.Add(a, _consts[2]))
	cF = jI
	goto co
cp:
	m.StepsLeft = b - 1
	Fn5048(m, cF, 25218800, 0)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		g = cF
		h = d3
		i = d4
		j = d5
		k = d6
		l = d7
		n = d8
		o = 21
		goto a
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	jN = *(*int32)(unsafe.Add(a, _consts[2]))
	d9 = jN
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn5048(m, d9, 25218800, 0)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		g = d9
		h = gb
		i = gc
		j = gd
		k = ge
		l = gf
		n = gg
		o = 22
		goto a
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1131(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var v, dY, dZ, d0, d1, d2, q, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var b, r, b4, a3, as, Q, R, b5, a4, ec, ed, ee, ef, eg, eh, ei int32
	var at, ej, ek, b6, el, au, c, em, b7, b8, en, b9, ca, eo, ep, av int32
	var S, a5, f, eq, aw, er, es, et, cb, cc, cd, w, a6, ce, eu, x int32
	var T, ev, U, ew, ex, ey, ez, a7, a8, ax, a9, eA, eB, eC, ay, V int32
	var W, B, C, eD, cf, eE, eF, az, eG, eH, cg, aA, aB, ch, ci, cj int32
	var ck, cl, cm, cn, eI, aC, aD, X, n, o, eJ, l, D, eK, eL, co int32
	var ba, eM, cp, eN, bb, cq, eO, cr, eP, eQ, bc, eR, bd, cs, eS, ct int32
	var cu, cv, cw, cx, cy, eT, eU, aE, aF, aG, aH, aI, eV, Y, Z, aa int32
	var ab, H, eW, I, E, J, eX, eY, aJ, cz, cA, cB, be, bf, bg, eZ int32
	var aK, bh, bi, bj, e0, e1, e2, cC, cD, cE, bk, h, bl, i, ac, e3 int32
	var bm, e4, e5, cF, y, bn, e6, cG, e7, cH, cI, e8, e9, fa, aL, bo int32
	var bp, bq, fb, fc, fd, aM, ad, K, ae, L, fe, ff, cJ, fg, aN, fh int32
	var fi, aO, br, bs, cK, cL, cM, aP, aQ, aR, aS, aT, fj, fk, cN, cO int32
	var af, bt, ag, bu, fl, g, N, aU, cP, p, bv, s, bw, bx, ah, cQ int32
	var fm, fn, cR, t, by, bz, cS, cT, bA, cU, cV, bB, cW, ai, aj, cX int32
	var cY, cZ, c0, fo, F, aV, aW, fp, fq, fr, bC, fs, c1, ft, bD, c2 int32
	var fu, fv, fw, aX, fx, c3, c4, c5, c6, fy, c7, c8, fz, G, O, ak int32
	var e, aY, bE, fA, fB, fC, fD, fE, fF, fG, z, fH, c9, fI, bF, fJ int32
	var da, db, fK, fL, dc, dd, bG, de, fM, df, fN, al, am, dg, dh, di int32
	var fO, bH, bI, bJ, dj, bK, bL, dk, an, ao, ap, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, fP, dy, dz, dA, dB, dC, dD, fQ int32
	var fR, bM, dE, dF, dG, dH, fS, fT, dI, dJ, dK, dL, dM, fU, bN, dN int32
	var fV, fW, bO, dO, bP, dP, bQ, dQ, dR, bR, bS, fX, dS, fY, fZ, f0 int32
	var f1, f2, f3, f4, dT, f5, f6, f7, f8, f9, ga, gb, dU, gc, gd, P int32
	var bT, ge, dV, gf, gg, gh, gi, gj, gk, gl, gm, dW, gn, gp, gq, gr int32
	var gs, gt, gu, A, aZ, a0, a1, a2, gv, gw, j, k, gx, dX, aq, ar int32
	var gy, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, gz, gA, gB, gC, gD int32
	var gE, u, gF, gG, gH int32
	_, _ = fx, gf
	v = 0
	dY = m.G1
	if dY == 2 {
		goto v
	}
	b = l0
	r = l1
	b4 = v
	a3 = v
	as = v
	Q = v
	R = v
	b5 = v
	a4 = v
w:
	ec = m.G1
	if ec == 2 {
		goto x
	}
	at = v
y:
	ej = m.G1
	if ej == 0 {
		goto z
	}
	au = b4
	c = b5
A:
	em = m.G1
	if em == 0 {
		goto B
	}
	av = au
	S = a3
	a5 = as
	f = a4
C:
	eq = m.G1
	if eq == 0 {
		goto D
	}
	aw = av
E:
	er = m.G1
	if er == 0 {
		goto F
	}
	cb = a5
G:
	cc = aw
	cd = S
	w = cb
	a6 = Q
	ce = R
H:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	eu = m.G1
	if eu == 0 {
		goto I
	}
	ay = cc
	V = cd
	W = w
	B = a6
	C = ce
J:
	eD = m.G1
	cf = 0
	if base.B2i32(eD == cf)|base.B2i32(at == cf) != 0 {
		goto K
	}
	az = ay
L:
	eG = m.G1
	if eG == 0 {
		goto M
	}
	cl = az
	cm = V
	cn = W
N:
	eI = m.G1
	if eI == 0 {
		goto O
	}
P:
	aC = cl
	aD = cm
	X = cn
	n = B
	o = C
g:
	eJ = m.G1
	if eJ == 0 {
		goto Q
	}
	cu = aC
	cv = aD
	cw = X
	cx = n
	cy = o
R:
	eT = m.G1
	if eT == 0 {
		goto S
	}
	aE = cu
	aF = cv
	aG = cw
	aH = cx
	aI = cy
h:
	eV = m.G1
	if eV == 0 {
		goto T
	}
U:
	Y = aE
	Z = aF
	aa = aG
	ab = aH
	H = aI
d:
	eW = m.G1
	if eW == 0 {
		goto V
	}
	aK = Y
	bh = Z
	bi = aa
	bj = ab
W:
	e0 = m.G1
	if e0 == 0 {
		goto X
	}
	cC = aK
	cD = bh
	cE = bj
Y:
	bk = cC
	h = cD
	bl = bi
	i = cE
	ac = H
Z:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e3 = m.G1
	if e3 != 0 {
		goto aa
	}
	bm = bk & 1
ab:
	e4 = m.G1
	if e4 == 0 {
		goto ac
	}
	y = bm
	bn = bl
ad:
	e6 = m.G1
	if e6 == 0 {
		goto ae
	}
	aM = y
	ad = h
	K = bn
	ae = i
	L = ac
af:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(at == 1) != 0 {
		goto ag
	}
	aN = aM
ah:
	fh = m.G1
	if fh == 0 {
		goto ai
	}
	cK = aN
	cL = ad
	cM = ae
aj:
	aP = cK
	aQ = cL
	aR = K
	aS = cM
	aT = L
i:
	fj = m.G1
	if fj == 0 {
		goto ak
	}
	cN = aQ
al:
	cO = aP
	af = cN
	bt = aR
	ag = aS
	bu = aT
am:
	fl = m.G1
	if fl == 0 {
		goto an
	}
	do = cO
	dp = af
	dq = bt
	dr = ag
	ds = bu
ao:
	dt = do
	du = dp
	dv = dq
	dw = dr
	dx = ds
ap:
	fP = m.G1
	if fP == 0 {
		goto aq
	}
	dz = dt
	dA = du
	dB = dv
	dC = dw
	dD = dx
ar:
	fQ = m.G1
	if fQ == 0 {
		goto as
	}
	bM = dz
	dE = dA
	dF = dB
	dG = dC
	dH = dD
at:
	fS = m.G1
	if fS == 0 {
		goto au
	}
	dI = bM
	dJ = dE
	dK = dF
	dL = dG
	dM = dH
av:
	fU = m.G1
	if fU == 0 {
		goto aw
	}
	bO = b
	dO = r
	bP = dI
	dP = dJ
	bQ = dK
	dQ = dL
	dR = dM
	bR = c
	bS = f
ax:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(at == 2) != 0 {
		goto ay
	}
az:
	gu = m.G1
	if gu == 0 {
		goto aA
	}
	A = bO
	aZ = bP
	a0 = bQ
	a1 = bR
	a2 = bS
j:
	gv = m.G1
	if gv == 0 {
		goto aB
	}
aC:
	j = a1
	k = a2
a:
	gx = m.G1
	if gx != 0 {
		goto aD
	}
	dX = 0
aE:
	aq = j
	ar = dX
e:
	gy = m.G1
	if gy == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 36
	d2 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(q)))
	d4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	d9 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ea = *(*int32)(unsafe.Add(a, uint32(q)+32))
	eb = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b = d3
	r = eb
	b4 = d4
	a3 = d5
	as = d6
	Q = d7
	R = d8
	b5 = d9
	a4 = ea
	goto w
k:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = b3
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bY
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bZ
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = b0
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = b1
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = b2
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 36
	m.StepsLeft = d
	return 0
x:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	at = ei
	goto y
z:
	ek = m.G0
	b6 = ek - 16
	m.G0 = b6
	el = *(*int32)(unsafe.Add(a, uint32(b)+44))
	au = base.B2i32(el == 0)
	c = b6
	goto A
B:
	if au != 0 {
		bO = b
		dO = r
		bP = au
		dP = a3
		bQ = as
		dQ = Q
		dR = R
		bR = c
		bS = a4
		goto ax
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b7 == 0 {
		b9 = as
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	en = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b8 != en {
		b9 = b8
		goto o
	}
	aq = c
	ar = 1
	goto e
o:
	ca = 1
	eo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(r) <= uint32(eo) {
		aq = c
		ar = ca
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+104))
	av = b7
	S = ep
	a5 = b9
	f = ca
	goto C
D:
	if S != 0 {
		Y = av
		Z = S
		aa = a5
		ab = Q
		H = R
		goto d
	}
	aw = base.B2i32(av == 0)
	goto E
F:
	if aw != 0 {
		et = *(*int32)(unsafe.Add(a, uint32(b)+100))
		cb = et
		goto G
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aC = aw
	aD = S
	X = es
	n = Q
	o = R
	goto g
I:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	T = w - x
	ev = base.B2i32(2 < T)
	if 2 < T {
		aC = ev
		aD = x
		X = w
		n = a6
		o = T
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	if x != U {
		goto aG
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)+92))
aH:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(w == ew) != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
		goto aH
	}
aG:
	if uint32(w) <= uint32(x) {
		a7 = x
		a8 = w
		ax = U
		goto p
	}
	if uint32(x) <= uint32(U) {
		a7 = x
		a8 = w
		ax = U
		goto p
	}
	if T != 0 {
		goto aI
	}
aJ:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a7 = ex
	a8 = ey
	ax = ez
p:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	a9 = a8 + (ax - a7)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	eA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ay = a9
	V = eC
	W = eA - a9
	B = c + 8
	C = eB
	goto J
aI:
	base.MemoryCopy(m, U, x, T)
	goto aJ
K:
	m.StepsLeft = d - 1
	eE = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, V, ay, W, B)
	a = m.M
	d = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		bU = b
		bV = r
		bW = ay
		bX = V
		bY = W
		bZ = B
		b0 = C
		b1 = c
		b2 = f
		b3 = 0
		goto k
	}
	az = eE
	goto L
M:
	eH = base.B2i32(az == 0)
	if az == 0 {
		cu = eH
		cv = V
		cw = W
		cx = B
		cy = C
		goto R
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aB = cg + aA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	ch = 0
	ci = base.B2i32(cg == ch)
	if ci != ch {
		cl = ci
		cm = aA
		cn = aB
		goto N
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ck = base.B2i32(cj == 0)
	if cj == 0 {
		cc = ck
		cd = aA
		w = aB
		a6 = B
		ce = C
		goto H
	}
	aC = ck
	aD = aA
	X = aB
	n = B
	o = C
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	goto P
Q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	D = X - l
	eK = base.B2i32(D < 2)
	if D < 2 {
		aE = l
		aF = D
		aG = eK
		aH = n
		aI = o
		goto h
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	co = base.B2i32(eL != 65279)
	if co == 0 {
		goto aK
	}
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	bb = base.B2i32(eN != 65534)
	if bb == 0 {
		goto aL
	}
	eP = base.B2i32(D == 2)
	if D == 2 {
		aE = l
		aF = eP
		aG = bb
		aH = n
		aI = o
		goto h
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	bc = eQ ^ 191
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	bd = bc | (eR ^ 48111)
	if bd != 0 {
		aE = l
		aF = bd
		aG = bc
		aH = n
		aI = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	cs = 3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l + cs
	eS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ct = eS + cs
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ct
	Y = ct
	Z = bd
	aa = bc
	ab = n
	H = o
	goto d
aK:
	ba = 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l + ba
	eM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cp = eM + ba
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cp
	Y = cp
	Z = D
	aa = co
	ab = n
	H = o
	goto d
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	cq = 2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l + cq
	eO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cr = eO + cq
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cr
	Y = cr
	Z = D
	aa = bb
	ab = n
	H = o
	goto d
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25213096
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eU
	j = c
	k = f
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	goto U
V:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eX = base.B2i32(uint32(E) <= uint32(J))
	if uint32(E) <= uint32(J) {
		be = eX
		goto q
	}
	eY = base.B2i32(uint32(I) <= uint32(E))
	if uint32(I) <= uint32(E) {
		be = eY
		goto q
	}
	aJ = I - E
	cz = 0
	cA = base.B2i32(aJ == cz)
	if cA == cz {
		goto aM
	}
aN:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cB + aJ
	bf = aJ
	bg = cA
r:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aK = base.B2i32(uint32(r) <= uint32(eZ))
	bh = bf
	bi = J
	bj = bg
	goto W
q:
	if E != I {
		bf = I
		bg = be
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	bf = I
	bg = be
	goto r
aM:
	base.MemoryCopy(m, J, E, aJ)
	goto aN
X:
	if aK != 0 {
		dt = aK
		du = bh
		dv = bi
		dw = bj
		dx = H
		goto ap
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cC = 0
	cD = e2
	cE = e1
	goto Y
aa:
	bm = bk
	goto ab
ac:
	if bm == 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	y = cF
	bn = base.B2i32(h != cF)
	goto ad
aO:
	e5 = base.B2i32(h != i)
	if h != i {
		cO = e5
		af = h
		bt = bl
		ag = i
		bu = ac
		goto am
	}
	goto aP
ae:
	if bn == 0 {
		goto aQ
	}
aR:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cH != 0 {
		aP = y
		aQ = h
		aR = cH
		aS = i
		aT = ac
		goto i
	}
	if uint32(h) <= uint32(y) {
		aL = y
		bo = h
		bp = i
		goto s
	}
	if uint32(i) <= uint32(h) {
		aL = y
		bo = h
		bp = i
		goto s
	}
	cI = i - h
	if cI != 0 {
		goto aS
	}
aT:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aL = e9
	bo = fa
	bp = e8
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	bq = bp + (aL - bo)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	fb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aM = bq
	ad = fd
	K = fb - bq
	ae = c + 12
	L = fc
	goto af
aQ:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e7 = base.B2i32(i == cG)
	if i == cG {
		aP = y
		aQ = h
		aR = e7
		aS = i
		aT = ac
		goto i
	}
	goto aR
aS:
	base.MemoryCopy(m, y, h, cI)
	goto aT
ag:
	m.StepsLeft = d - 1
	ff = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, ad, aM, K, ae)
	a = m.M
	d = m.StepsLeft
	cJ = 1
	fg = m.G1
	if fg == cJ {
		bU = b
		bV = r
		bW = aM
		bX = ad
		bY = K
		bZ = ae
		b0 = L
		b1 = c
		b2 = f
		b3 = cJ
		goto k
	}
	aN = ff
	goto ah
ai:
	fi = base.B2i32(aN == 0)
	if aN == 0 {
		dz = fi
		dA = ad
		dB = K
		dC = ae
		dD = L
		goto ar
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bs = aO + br
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	if aO != 0 {
		aP = aO
		aQ = br
		aR = K
		aS = bs
		aT = L
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	cK = aO
	cL = br
	cM = bs
	goto aj
ak:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cN = fk
	goto al
an:
	if af != ag {
		goto aU
	}
	bJ = af
	dj = bt
	bK = ag
	bL = bu
aV:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dk != 0 {
		dI = dk
		dJ = bJ
		dK = dj
		dL = bK
		dM = bL
		goto av
	}
	an = bJ
	ao = bK
	ap = bL
l:
	dl = 1
	dm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dn = base.B2i32(uint32(dm) < uint32(r))
	if uint32(dm) < uint32(r) {
		bk = dl
		h = an
		bl = dn
		i = ao
		ac = ap
		goto Z
	}
	do = dl
	dp = an
	dq = dn
	dr = ao
	ds = ap
	goto ao
aU:
	g = af
	N = ag
aW:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aU = N - g
	cP = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch p - 1 {
	case 0:
		goto aX
	case 1, 2:
		goto aY
	default:
		e = cP
		aY = cP
		bE = p
	}
t:
	fA = base.B2i32(65535 < uint32(e))
	if 65535 < uint32(e) {
		z = bE
		goto b
	}
	fB = base.B2i32(uint32(e-57344) < 8190)
	if uint32(e-57344) < 8190 {
		z = fB
		goto b
	}
	fC = base.B2i32(uint32(e-160) < 55136)
	if uint32(e-160) < 55136 {
		z = fC
		goto b
	}
	fD = base.B2i32(e == 133)
	if e == 133 {
		z = fD
		goto b
	}
	fE = base.B2i32(uint32(e-32) < 95)
	if uint32(e-32) < 95 {
		z = fE
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25286444
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fF
	j = c
	k = f
	goto a
aZ:
	bJ = bH
	dj = di
	bK = bI
	bL = am
	goto aV
c:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dh = 1
	di = dg + dh
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(al)
	fO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fO + dh
	bH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bH != bI {
		g = bH
		N = bI
		goto aW
	}
	goto aZ
b:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g + aY
	fH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fH + aY
	if uint32(e) <= 127 {
		al = e
		am = z
		goto c
	}
	if uint32(e) <= 2047 {
		goto a0
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bF + 1
	if fA == 0 {
		goto a1
	}
	fL = int32(uint32(e)>>18) - 16
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(fL)
	dc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dd = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dc + dd
	bG = 63
	de = 128
	fM = int32(uint32(e)>>12)&bG | de
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(fM)
	df = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = df + dd
	fN = int32(uint32(e)>>6)&bG | de
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(fN)
	al = e&bG | -128
	am = z
	goto c
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g + O
	fG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fG + O
	al = G
	am = ak
	goto c
m:
	if 13 < uint32(G) {
		e = G
		aY = O
		bE = ak
		goto t
	}
	if int32(1)<<(uint(G)%32)&9728 != 0 {
		goto a2
	}
	e = G
	aY = O
	bE = ak
	goto t
aY:
	if uint32(aU) <= 1 {
		goto a3
	}
	bC = 2
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.B2i32(p == bC)))))
	c1 = fs << 8
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.B2i32(p != bC)))))
	bD = c1 | ft
	c2 = c1 & 64512
	if c2 != 55296 {
		goto a4
	}
	if uint32(aU) <= 3 {
		goto a5
	}
	aX = 2
	fx = base.B2i32(p != aX)
	if p != aX {
		goto a6
	}
	c3 = 3
a7:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+g))))
	c5 = c4 << 8
	if p != aX {
		goto a8
	}
	c6 = 2
a9:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(g+c6))))
	c7 = c5 | fy
	if c4&252 != 220 {
		goto ba
	}
	G = bD<<10&1047552 | c7&1023 + 65536
	O = 4
	ak = c5
	goto m
aX:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	s = bv & 255
	bw = base.B2i32(0 <= bv)
	if 0 <= bv {
		F = s
		aV = 1
		aW = bw
		goto f
	}
	if s&224 != 192 {
		goto bb
	}
	if 1 < uint32(aU) {
		goto bc
	}
	cQ = bw
bd:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fm == 0 {
		an = g
		ao = N
		ap = cQ
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25279130
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fn
	j = c
	k = f
	goto a
f:
	if base.B2i32(F&8386560 != 55296)&base.B2i32(uint32(F) <= 1114111) != 0 {
		G = F
		O = aV
		ak = aW
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25216917
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fp
	j = c
	k = f
	goto a
n:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bz&192 != 128 {
		goto be
	}
	cS = by << 6
	cT = cS | bz&63
	if t == 2 {
		ai = cS
		aj = cT
		goto u
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if bA&192 != 128 {
		goto bf
	}
	cU = cT << 6
	cV = cU | bA&63
	if t == 3 {
		ai = cU
		aj = cV
		goto u
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if bB&192 != 128 {
		goto bg
	}
	cW = cV << 6
	ai = cW
	aj = cW | bB&63
u:
	cX = 2
	if base.B2i32(t == cX)&base.B2i32(127 < uint32(ai)) != 0 {
		F = aj
		aV = cX
		aW = t
		goto f
	}
	cY = 3
	if base.B2i32(t == cY)&base.B2i32(2047 < uint32(ai)) != 0 {
		F = aj
		aV = cY
		aW = t
		goto f
	}
	cZ = 4
	c0 = base.B2i32(t != cZ)
	if base.B2i32(c0 == 0)&base.B2i32(65535 < uint32(ai)) != 0 {
		F = aj
		aV = cZ
		aW = c0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25279407
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fo
	j = c
	k = f
	goto a
bh:
	if s&248 == 240 {
		goto bi
	}
	cR = 0
bj:
	t = ah
	by = cR
	goto n
bc:
	t = 2
	by = s & 31
	goto n
bb:
	bx = s & 240
	if bx == 224 {
		goto bk
	}
	if s&248 != 240 {
		bM = s
		dE = g
		dF = bx
		dG = N
		dH = bw
		goto at
	}
	ah = 4
bl:
	if uint32(aU) < uint32(ah) {
		cQ = ah
		goto bd
	}
	if bx != 224 {
		goto bh
	}
	t = ah
	by = s & 15
	goto n
bk:
	ah = 3
	goto bl
bi:
	cR = s & 7
	goto bj
be:
	A = b
	aZ = 1
	a0 = bz
	a1 = c
	a2 = f
	goto j
bf:
	A = b
	aZ = 2
	a0 = bA
	a1 = c
	a2 = f
	goto j
bg:
	A = b
	aZ = 3
	a0 = bB
	a1 = c
	a2 = f
	goto j
a3:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fq == 0 {
		an = g
		ao = N
		ap = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25217041
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fr
	j = c
	k = f
	goto a
a4:
	if c2 != 56320 {
		G = bD
		O = bC
		ak = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25300749
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fu
	j = c
	k = f
	goto a
a5:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fv == 0 {
		an = g
		ao = N
		ap = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25214714
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fw
	j = c
	k = f
	goto a
a6:
	c3 = aX
	goto a7
a8:
	c6 = 3
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25300751
	c8 = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = c8
	fz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fz + c8
	j = c
	k = f
	goto a
a0:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c9 + 1
	fI = int32(uint32(e)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(fI)
	al = e&63 | -128
	am = z
	goto c
a1:
	fJ = int32(uint32(e)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(fJ)
	da = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = da + 1
	db = 63
	fK = int32(uint32(e)>>6)&db | 128
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(fK)
	al = e&db | -128
	am = z
	goto c
aq:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if uint32(dy) < 2147483647 {
		aq = c
		ar = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25248556
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	j = c
	k = f
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25213096
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fR
	j = c
	k = f
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25184160
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fT
	j = c
	k = f
	goto a
aw:
	bN = 1
	dN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dN + bN
	fV = 0
	*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(fV)
	fW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fW + bN
	aq = c
	ar = bN
	goto e
ay:
	dS = 0
	fY = m.G1
	if fY == 2 {
		goto bm
	}
	dT = dS
bn:
	f5 = m.G1
	if f5 == 2 {
		goto bo
	}
	dU = dS
bp:
	gc = m.G1
	if gc == 0 {
		goto bq
	}
	bT = dT
br:
	ge = m.G1
	dV = 0
	if base.B2i32(ge == dV)|base.B2i32(dU == dV) != 0 {
		goto bs
	}
bt:
	gh = m.G1
	if gh == 0 {
		goto bu
	}
bv:
	gt = m.G1
	if gt == 1 {
		bU = bO
		bV = dO
		bW = bP
		bX = dP
		bY = bQ
		bZ = dQ
		b0 = dR
		b1 = bR
		b2 = bS
		b3 = 2
		goto k
	}
	goto az
bm:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	dT = f4
	goto bn
bw:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = 0
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	dW = 4
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + dW
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = bT
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + dW
	goto bv
bo:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	dU = gb
	goto bp
bq:
	gd = m.G0
	P = gd - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 146
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 25218739
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 25298803
	*(*int32)(unsafe.Add(a, uint32(P))) = 25217621
	bT = P
	goto br
bs:
	m.StepsLeft = d - 1
	gf = Fn12643(m, 28475344, 25402235, bT)
	a = m.M
	d = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		goto bw
	}
	goto bt
bu:
	m.StepsLeft = d - 1
	Fn12496(m)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 25184092
	*(*int32)(unsafe.Add(a, uint32(A))) = 2
	gw = *(*int32)(unsafe.Add(a, uint32(A)+108))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aZ + gw
	goto aC
aD:
	dX = k
	goto aE
aF:
	m.G0 = aq + 16
	m.StepsLeft = d
	return ar
}
func Fn1547(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, hP, hQ, hR, hS, hT, n, hU, hV, hW, hX, hY, hZ, h0, h1, h2 int32
	var h3, h4, h5, h6, h7, h8, h9, W, e, c4, c5, eC, c6, eD, c7, eE int32
	var c8, eF, c9, eG, da, ab, I, ia, ib, ic, id, ie, ig, ih, j, ii int32
	var eH, eI, ij, ik, il, N, db, h, aY, X, im, bX, dc, in, dd, bY int32
	var de, io, eJ, eK, ip, iq, ir, is, it, eL, iu, iv, bZ, eM, iw, df int32
	var ix, iy, iz, iA, iB, iC, iD, iE, eN, iF, iG, dg, iH, eO, iI, iJ int32
	var dh, iK, iL, iM, iN, iO, iP, eP, iQ, iR, iS, eQ, iT, eR, eS, eT int32
	var eU, d, iU, di, aZ, dj, dk, eV, iV, iW, b0, dl, ax, J, k, g int32
	var i, f, iX, eW, iY, b1, b2, iZ, i0, i1, a0, a1, i2, eX, i3, eY int32
	var i4, i5, i6, i7, i8, eZ, i9, ja, b3, e0, jb, dm, jc, jd, je, jf int32
	var jg, jh, ji, jj, e1, jk, jl, dn, jm, e2, jn, jo, do, jp, jq, jr int32
	var js, jt, ju, e3, jv, jw, jx, e4, e5, jy, e6, b4, jz, jA, jB, a2 int32
	var jC, jD, e7, e8, e9, dp, K, jE, jF, fa, jG, fb, jH, jI, a3, fc int32
	var fd, jJ, fe, dq, dr, a4, b5, a5, b6, a6, jK, ff, jL, b7, jM, jN int32
	var jO, jP, jQ, b8, jR, jS, jT, jU, b9, ds, dt, fg, jV, jW, jX, jY int32
	var jZ, j0, j1, fh, j2, j3, j4, du, dv, j5, fi, j6, j7, fj, j8, j9 int32
	var ka, kb, kc, kd, ke, ca, kf, kg, kh, fk, ki, dw, kj, cb, kk, kl int32
	var km, dx, kn, ak, a7, dy, aE, l, ac, ko, kp, a8, kq, cc, fl, kr int32
	var fm, fn, fo, ks, kt, fp, O, cd, aF, P, ku, kv, kw, ce, a9, kx int32
	var fq, cf, fr, dz, cg, dA, ky, fs, kz, kA, kB, kC, kD, ft, kE, kF int32
	var ch, fu, kG, dB, kH, kI, kJ, kK, kL, kM, kN, kO, fv, kP, kQ, dC int32
	var kR, fw, kS, kT, dD, kU, kV, kW, kX, kY, kZ, fx, k0, k1, k2, fy int32
	var k3, fz, ba, ci, cj, k4, k5, k6, bb, k7, k8, fA, fB, fC, dE, ay int32
	var dF, dG, bc, k9, Y, ck, al, la, fD, bd, fE, fF, be, lb, fG, bf int32
	var fH, fI, bg, lc, dH, bh, fJ, fK, bi, ld, fL, fM, Q, R, am, le int32
	var cl, dI, lf, fN, fO, fP, fQ, dJ, dK, cm, aG, aH, cn, fR, lg, fS int32
	var fT, co, dL, lh, fU, li, cp, dM, cq, fV, lj, lk, dN, dO, ll, dP int32
	var lm, dQ, bj, bk, bl, an, bm, cr, ln, fW, lo, cs, lp, lq, lr, ls int32
	var lt, ct, lu, lv, lw, lx, cu, dR, dS, fX, ly, lz, lA, lB, lC, lD int32
	var lE, fY, lF, lG, lH, dT, dU, lI, fZ, lJ, lK, f0, lL, lM, lN, lO int32
	var lP, lQ, lR, cv, lS, lT, lU, f1, lV, dV, lW, cw, lX, cx, lY, lZ int32
	var l2, f2, f3, bn, l3, f4, f5, cy, l4, f6, f7, aI, f8, f9, bo, ad int32
	var ae, ga, bp, bq, l5, gb, az, H, gc, gd, l6, l7, l8, ge, af, ao int32
	var gf, l9, gg, br, gh, gi, bs, ma, gj, bt, gk, gl, bu, mb, dW, bv int32
	var gm, gn, bw, mc, gp, gq, S, T, ap, md, cz, dX, me, gr, gs, gt int32
	var gu, dY, dZ, cA, aJ, aK, cB, gv, mf, gw, gx, cC, G, d0, mg, mh int32
	var mi, aA, mj, mk, gy, d1, gz, ml, cD, mm, gA, d2, gB, mn, gC, mo int32
	var gD, mp, gE, gF, gG, gH, bx, by, Z, bz, aL, mq, gI, gJ, mr, gK int32
	var d3, d4, bA, cE, bB, cF, bC, ms, gL, mt, cG, mu, mv, mw, mx, my int32
	var cH, mz, mA, mB, mC, cI, d5, d6, gM, mD, mE, mF, mG, mH, mI, mJ int32
	var gN, mK, mL, mM, d7, d8, mN, gO, mO, mP, gP, mQ, mR, mS, mT, mU int32
	var mV, mW, cJ, mX, mY, mZ, gQ, m0, d9, m1, cK, m2, m3, m4, ea, m5 int32
	var ag, gR, c, U, o, gS, L, bD, aB, bE, m6, gT, m7, aq, cL, m8 int32
	var eb, m9, na, nb, gU, aC, aa, gV, gW, nc, gX, nd, ne, gY, ec, ed int32
	var gZ, nf, ng, g0, ee, g1, g2, bF, aM, nh, g3, ni, nj, nk, cM, nl int32
	var g4, nm, g5, ef, nn, cN, g6, eg, eh, no, g7, g8, g9, ha, np, hb int32
	var nq, nr, cO, ei, ar, hc, hd, cP, he, ej, ek, hf, ns, el, hg, hh int32
	var hi, em, en, aN, aO, nt, aP, hj, nu, nv, hk, nw, hl, hm, eo, hn int32
	var ho, hp, hq, hr, hs, as, ht, aQ, at, au, hu, cQ, V, cR, hv, nx int32
	var av, ny, aR, ep, cS, nz, nA, hw, eq, nB, nC, cT, nD, cU, er, es int32
	var bG, bH, bI, bJ, nE, nF, nG, aw, nH, hx, nI, hy, hz, hA, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, nJ, hB, bT, bU, bV, ah, aS, aT, aU int32
	var aD, aV, aW, aX, nK, nL, et, hC, nM, hD, cV, nN, eu, cW, cX, cY int32
	var ev, ew, hE, hF, nO, cZ, nP, nQ, nR, nS, nT, c0, nU, nV, nW, nX int32
	var c1, ex, ey, hG, nY, nZ, n0, n1, n2, n3, n4, hH, n5, n6, n7, ez int32
	var eA, n8, hI, n9, oa, hJ, ob, oc, od, oe, of, og, oh, c2, oi, oj int32
	var ok, hK, ol, eB, om, c3, on, oo, op, hL, ai, aj, oq, hM, hN, or int32
	var os, hO, ot, bW, ou, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, ov, ow, ox, oy, oz, oA, E, oB, oC, oD int32
	F = 0
	hP = m.G1
	if hP == 2 {
		goto H
	}
	W = l0
	e = l1
	c4 = F
	c5 = F
	eC = F
	c6 = F
	eD = F
	c7 = F
	eE = F
	c8 = F
	eF = F
	c9 = F
	eG = F
	da = F
	ab = F
	I = F
I:
	ia = m.G1
	if ia == 2 {
		goto J
	}
	j = F
K:
	ii = m.G1
	if ii == 0 {
		goto L
	}
	N = eC
	db = eD
	h = eE
	aY = eF
	X = eG
M:
	im = m.G1
	if im == 0 {
		goto N
	}
	dd = c4
	bY = c6
	de = db
O:
	io = m.G1
	eJ = 0
	if base.B2i32(io == eJ)|base.B2i32(j == eJ) != 0 {
		goto P
	}
	eR = aY
Q:
	eS = dd
	eT = bY
	eU = de
	d = eR
R:
	iU = m.G1
	if iU == 0 {
		goto S
	}
	dl = eS
	ax = c5
	J = eU
	k = c7
	g = c8
	i = c9
	f = da
T:
	iX = m.G1
	if iX == 0 {
		goto U
	}
	b1 = dl
	b2 = eT
V:
	iZ = m.G1
	if iZ == 0 {
		goto W
	}
	a0 = b1
	a1 = b2
X:
	i2 = m.G1
	if a1 != 0 {
		goto Y
	}
	eX = 1
Z:
	if eX != 0 {
		goto aa
	}
	b4 = a1
ab:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(j == 2) != 0 {
		goto ac
	}
	a2 = b4
ad:
	jC = m.G1
	if jC == 0 {
		goto ae
	}
	e8 = a0
	e9 = a2
af:
	dp = e8
	K = e9
l:
	jE = m.G1
	if jE == 0 {
		goto ag
	}
	a4 = W
	b5 = dp
	a5 = ax
	b6 = N
	a6 = J
ah:
	jK = m.G1
	if a6 != 0 {
		goto ai
	}
	ff = 1
aj:
	if ff != 0 {
		goto ak
	}
	cb = b5
al:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(j == 4) != 0 {
		goto am
	}
	dx = cb
an:
	kn = m.G1
	if kn == 0 {
		ai = dx
		aj = K
		goto b
	}
	ak = a4
	a7 = dx
	dy = a5
	aE = b6
	l = K
	ac = a6
m:
	ko = m.G1
	if ko == 0 {
		goto ao
	}
	a8 = dy
ap:
	kq = m.G1
	if kq == 0 {
		goto aq
	}
	O = a7
	cd = a8
	aF = aE
	P = ab
ar:
	ku = m.G1
	if ku == 0 {
		goto as
	}
	ce = cd
	a9 = k
at:
	kx = m.G1
	if kx == 0 {
		goto au
	}
	dz = ce
	cg = h
	dA = I
av:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(j == 5) != 0 {
		goto aw
	}
	fz = dz
ax:
	ba = fz
	ci = cg
	cj = dA
n:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(j == 6) != 0 {
		goto ay
	}
	bb = ba
az:
	k7 = m.G1
	if k7 == 0 {
		goto aA
	}
	fB = l
	fC = a9
aB:
	dE = bb
	ay = fB
	dF = fC
	dG = ci
	bc = cj
o:
	k9 = m.G1
	if k9 == 0 {
		goto aC
	}
	bj = ak
	bk = dE
	bl = aF
	an = ay
	bm = dF
	cr = dG
aD:
	ln = m.G1
	if bm != 0 {
		goto aE
	}
	fW = 1
aF:
	if fW != 0 {
		goto aG
	}
	cw = O
aH:
	lX = m.G1
	if lX != 0 {
		goto aI
	}
	cx = cw + (P - bj)
aJ:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(j == 8) != 0 {
		goto aK
	}
	f2 = cw
aL:
	f3 = cx
	bn = f2
aM:
	l3 = m.G1
	if l3 == 0 {
		goto aN
	}
	aI = f3
	f8 = bn
	f9 = bk
	bo = bl
	ad = an
	ae = bm
	ga = cr
	bp = P
	bq = bc
aO:
	l5 = m.G1
	if l5 == 0 {
		goto aP
	}
	gb = f8
	az = ga
aQ:
	H = gb
	gc = f9
	gd = ac
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l6 = m.G1
	if l6 == 0 {
		goto aS
	}
	G = gc
	d0 = gd
aT:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(j == 9) != 0 {
		goto aU
	}
	aA = H
aV:
	mj = m.G1
	if mj == 0 {
		goto aW
	}
	d1 = d0
aX:
	gz = 0
	ml = m.G1
	if ml == gz {
		bx = aI
		by = G
		Z = ad
		bz = d1
		aL = gz
		goto g
	}
	cD = d1
aY:
	mm = m.G1
	if mm != 0 {
		goto aZ
	}
	gA = 1
	d2 = G + gA
	gB = 0
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+8)))
	gC = mn & gA
	if gC == gB {
		bx = gC
		by = G
		Z = d2
		bz = cD
		aL = gB
		goto g
	}
	mo = base.B2i32(uint32(G) <= uint32(ae))
	if uint32(G) <= uint32(ae) {
		bx = mo
		by = G
		Z = d2
		bz = cD
		aL = -1
		goto g
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(G-1))))
	mp = base.B2i32(gD == 13)
	if gD == 13 {
		goto a0
	}
	gE = -1
a1:
	gF = mp
	gG = d2
	gH = gE
a2:
	bx = gF
	by = G
	Z = gG
	bz = cD
	aL = gH
g:
	mq = m.G1
	if mq == 0 {
		goto a3
	}
	bA = bx
	cE = aL
	bB = by
	cF = bo
	bC = bz
a4:
	ms = m.G1
	if bC != 0 {
		goto a5
	}
	gL = 1
a6:
	if gL != 0 {
		goto a7
	}
	cK = cE
a8:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(j == 11) != 0 {
		goto a9
	}
	ea = cK
ba:
	m5 = m.G1
	if m5 == 0 {
		ai = ea
		aj = Z
		goto b
	}
	ag = bA
	gR = ea
	c = bB
	U = cF
	o = Z
	gS = bC
	L = ae
	bD = az
	aB = bp
	bE = bq
bb:
	m6 = m.G1
	if m6 == 0 {
		goto bc
	}
	aq = gR
	cL = gS
bd:
	m8 = m.G1
	if m8 == 0 {
		goto be
	}
	eb = cL
bf:
	m9 = m.G1
	if m9 == 0 {
		goto bg
	}
	gU = aq
	aC = eb
bh:
	aa = gU
	gV = bD
	gW = bE
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nc = m.G1
	if nc == 0 {
		goto bj
	}
	bF = gV
	aM = gW
bk:
	nh = m.G1
	if bF != 0 {
		goto bl
	}
	g3 = 1
bm:
	if g3 == 0 {
		ef = bF
		goto p
	}
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(j == 12) != 0 {
		goto bn
	}
	cM = bF
bo:
	nl = m.G1
	if nl == 0 {
		goto bp
	}
	ef = cM
p:
	nn = m.G1
	if nn == 0 {
		goto bq
	}
	eg = aa
	eh = ef
br:
	no = m.G1
	if no == 0 {
		bK = eg
		bL = U
		bM = aC
		bN = eh
		bO = g
		bP = i
		bQ = f
		bR = aB
		bS = aM
		goto h
	}
	g7 = eg
	g8 = aC
	g9 = eh
	ha = aM
bs:
	np = m.G1
	if np == 0 {
		goto bt
	}
	hq = g7
	hr = U
	hs = g8
	as = g9
	ht = g
	aQ = i
	at = aB
	au = ha
bu:
	hu = hq
	cQ = hr
	V = hs
	cR = ht
	hv = f
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nx = m.G1
	if nx == 0 {
		goto bw
	}
	bG = hu
	bH = cQ
	bI = cR
	bJ = hv
bx:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(j == 13) != 0 {
		goto by
	}
	aw = V
bz:
	nH = m.G1
	if nH == 0 {
		goto bA
	}
	hA = bG
bB:
	bK = hA
	bL = bH
	bM = aw
	bN = as
	bO = bI
	bP = aQ
	bQ = bJ
	bR = at
	bS = au
h:
	nJ = m.G1
	if nJ != 0 {
		goto bC
	}
	hB = 0
bD:
	bT = ag
	bU = bK
	bV = bL
	ah = o
	aS = bM
	aT = bN
	aU = bO
	aD = hB
	aV = bQ
	aW = bR
	aX = bS
i:
	nK = m.G1
	nL = m.G1
	if nL != 0 {
		goto bE
	}
	et = ah - (L + aD)
	hC = *(*int32)(unsafe.Add(a, uint32(e)))
	nM = *(*int32)(unsafe.Add(a, uint32(hC)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cV = nM - hD
	nN = base.B2i32(et < cV)
	if et < cV {
		goto bF
	}
	eu = cV
bG:
	cW = hC
	cX = eu
	cY = hD
	ev = cV
	ew = nN
	hE = base.B2i32(0 < eu)
bH:
	if hE != 0 {
		goto bI
	}
	hF = 1
bJ:
	if hF != 0 {
		goto bK
	}
	c3 = cX
bL:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(j == 15) != 0 {
		goto bM
	}
	hL = c3
bN:
	ai = hL
	aj = ah
b:
	oq = m.G1
	if oq == 0 {
		goto bO
	}
bP:
	bW = ai
j:
	ou = m.G1
	if ou == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + -64
	hT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(n)))
	hV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(n)+16))
	hY = *(*int32)(unsafe.Add(a, uint32(n)+20))
	hZ = *(*int32)(unsafe.Add(a, uint32(n)+24))
	h0 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	h1 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	h2 = *(*int32)(unsafe.Add(a, uint32(n)+36))
	h3 = *(*int32)(unsafe.Add(a, uint32(n)+40))
	h4 = *(*int32)(unsafe.Add(a, uint32(n)+44))
	h5 = *(*int32)(unsafe.Add(a, uint32(n)+48))
	h6 = *(*int32)(unsafe.Add(a, uint32(n)+52))
	h7 = *(*int32)(unsafe.Add(a, uint32(n)+56))
	h8 = *(*int32)(unsafe.Add(a, uint32(n)+60))
	h9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	W = hU
	e = h9
	c4 = hV
	c5 = hW
	eC = hX
	c6 = hZ
	eD = hY
	c7 = h0
	eE = h1
	c8 = h2
	eF = h3
	c9 = h4
	eG = h5
	da = h6
	ab = h7
	I = h8
	goto I
a:
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = D
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz + 4
	oA = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(E)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+60)) = C
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD - -64
	m.StepsLeft = b
	return 0
J:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 4
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	j = ih
	goto K
L:
	eH = m.G0
	eI = eH - 1024
	m.G0 = eI
	ij = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(W)+4))
	il = *(*int32)(unsafe.Add(a, uint32(W)))
	N = il
	db = eH
	h = ik
	aY = ij
	X = eI
	goto M
N:
	if aY != 0 {
		eS = c4
		eT = c6
		eU = db
		d = aY
		goto R
	}
	bX = 2
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	in = base.B2i32(dc == bX)
	if dc == bX {
		bW = bX
		goto j
	}
	dd = bX
	bY = dc
	de = in
	goto O
P:
	eK = 0
	ip = m.G1
	if ip == 2 {
		goto bR
	}
	bZ = bY
	eM = eK
bS:
	iw = m.G1
	if iw != 0 {
		goto bT
	}
	df = 0
bU:
	ix = m.G1
	iy = m.G1
	if iy == 2 {
		goto bV
	}
	eN = eK
bW:
	if base.B2i32(ix == 0)|base.B2i32(eN == 0) != 0 {
		goto bX
	}
	dg = bZ
bY:
	iH = m.G1
	if iH == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	iT = m.G1
	if iT == 1 {
		p = W
		q = dd
		r = c5
		s = N
		t = bY
		u = de
		v = c7
		w = h
		x = c8
		y = aY
		z = c9
		A = da
		B = ab
		C = I
		D = 0
		goto a
	}
	eR = eQ
	goto Q
b0:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = 0
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = bZ
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = df
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 8
	eQ = 0
	goto q
bR:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 8
	it = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = *(*int32)(unsafe.Add(a, uint32(eL)))
	iv = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	bZ = iu
	eM = iv
	goto bS
bT:
	df = eM
	goto bU
bV:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 4
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	eN = iE
	goto bW
bX:
	m.StepsLeft = b - 1
	iF = Fn4573(m, bZ)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		goto b0
	}
	dg = iF
	goto bY
bZ:
	if dg < 0 {
		dh = df
		goto r
	}
	eO = dg & 16777215
	iI = *(*int32)(unsafe.Add(a, _consts[9]))
	if iI <= eO {
		dh = 0
		goto r
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(eO<<4)+uint32(_consts[10])))
	dh = iJ
r:
	eQ = dh
	goto q
S:
	di = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aZ == di {
		bW = di
		goto j
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dj <= dk {
		bW = di
		goto j
	}
	eV = aZ + 16
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+1)))
	if iV&32 != 0 {
		goto b1
	}
	b0 = eV
b2:
	dl = base.B2i32(N == 2)
	ax = aZ
	J = b0 + dj
	k = b0 + dk
	g = b0
	i = dj
	f = dk
	goto T
b1:
	iW = *(*int32)(unsafe.Add(a, uint32(eV)))
	b0 = iW
	goto b2
U:
	if dl == 0 {
		goto b3
	}
b4:
	b1 = base.B2i32(h <= 0)
	b2 = J
	goto V
b3:
	eW = *(*int32)(unsafe.Add(a, uint32(N)+12))
	iY = base.B2i32(eW == 0)
	if eW == 0 {
		ak = W
		a7 = iY
		dy = ax
		aE = N
		l = J
		ac = J
		goto m
	}
	goto b4
W:
	if b1 != 0 {
		dp = b1
		K = b2
		goto l
	}
	i0 = base.B2i32(uint32(i-f) <= uint32(h))
	if uint32(i-f) <= uint32(h) {
		dp = i0
		K = b2
		goto l
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = k + h
	a1 = i1
	goto X
Y:
	eX = i2
	goto Z
aa:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(j == 1) != 0 {
		goto b5
	}
	e6 = a1
b6:
	b4 = e6
	goto ab
b5:
	eY = 0
	i4 = m.G1
	if i4 == 2 {
		goto b7
	}
	b3 = ax
	e0 = eY
b8:
	jb = m.G1
	if jb != 0 {
		goto b9
	}
	dm = 0
ca:
	jc = m.G1
	jd = m.G1
	if jd == 2 {
		goto cb
	}
	e1 = eY
cc:
	if base.B2i32(jc == 0)|base.B2i32(e1 == 0) != 0 {
		goto cd
	}
	dn = b3
ce:
	jm = m.G1
	if jm == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	e5 = 1
	jy = m.G1
	if jy == e5 {
		p = W
		q = a0
		r = ax
		s = N
		t = a1
		u = J
		v = k
		w = h
		x = g
		y = d
		z = i
		A = f
		B = ab
		C = I
		D = e5
		goto a
	}
	e6 = e4
	goto b6
cg:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = 0
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = b3
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = dm
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 8
	e4 = 0
	goto s
b7:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 8
	i8 = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(i8)))
	i9 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	ja = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	b3 = i9
	e0 = ja
	goto b8
b9:
	dm = e0
	goto ca
cb:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	e1 = jj
	goto cc
cd:
	m.StepsLeft = b - 1
	jk = Fn4573(m, b3)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		goto cg
	}
	dn = jk
	goto ce
cf:
	if dn < 0 {
		do = dm
		goto t
	}
	e2 = dn & 16777215
	jn = *(*int32)(unsafe.Add(a, _consts[9]))
	if jn <= e2 {
		do = 0
		goto t
	}
	jo = *(*int32)(unsafe.Add(a, uint32(e2<<4)+uint32(_consts[10])))
	do = jo
t:
	e4 = do
	goto s
ac:
	m.StepsLeft = b - 1
	jA = Fn8921(m, b4, k, a0, J)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		p = W
		q = a0
		r = ax
		s = N
		t = b4
		u = J
		v = k
		w = h
		x = g
		y = d
		z = i
		A = f
		B = ab
		C = I
		D = 2
		goto a
	}
	a2 = jA
	goto ad
ae:
	jD = base.B2i32(uint32(J) < uint32(a2))
	if uint32(J) < uint32(a2) {
		goto ch
	}
	e7 = a2
ci:
	e8 = jD
	e9 = e7
	goto af
ch:
	e7 = J
	goto ci
ag:
	jF = base.B2i32(N != 2)
	if N != 2 {
		ak = W
		a7 = jF
		dy = ax
		aE = N
		l = K
		ac = J
		goto m
	}
	fa = 0
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if jG&1 == fa {
		a3 = fa
		goto k
	}
	if uint32(K) <= uint32(k) {
		a3 = 0
		goto k
	}
	fb = K - 1
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if jH != 10 {
		a3 = 0
		goto k
	}
	if uint32(k) < uint32(fb) {
		goto cj
	}
ck:
	a3 = -1
k:
	fc = a3 + (K - k)
	fd = *(*int32)(unsafe.Add(a, uint32(e)))
	jJ = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dq = jJ - fe
	if fc < dq {
		goto cl
	}
	dr = dq
cm:
	a4 = fd
	b5 = dr
	a5 = fe
	b6 = dq
	a6 = base.B2i32(0 < dr)
	goto ah
cj:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(K-2))))
	if jI == 13 {
		a3 = -2
		goto k
	}
	goto ck
cl:
	dr = fc
	goto cm
ai:
	ff = jK
	goto aj
ak:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(j == 3) != 0 {
		goto cn
	}
	dw = b5
co:
	kj = m.G1
	if kj == 0 {
		ai = dw
		aj = K
		goto b
	}
	cb = dw
	goto al
cn:
	b7 = 0
	jM = m.G1
	if jM == 2 {
		goto cp
	}
	b9 = b7
	ds = b7
	dt = d
	fg = b7
cq:
	jV = m.G1
	if jV == 2 {
		goto cr
	}
	fh = b7
cs:
	j2 = m.G1
	if j2 == 0 {
		goto ct
	}
	du = dt
	dv = fg
cu:
	j5 = m.G1
	fi = 0
	if base.B2i32(j5 == fi)|base.B2i32(fh == fi) != 0 {
		goto cv
	}
	fj = b9
cw:
	j8 = m.G1
	if j8 == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ki = m.G1
	if ki == 1 {
		p = a4
		q = b5
		r = a5
		s = b6
		t = K
		u = a6
		v = k
		w = h
		x = g
		y = d
		z = i
		A = f
		B = ab
		C = I
		D = 3
		goto a
	}
	dw = fk
	goto co
cp:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 16
	jQ = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jR = *(*int32)(unsafe.Add(a, uint32(b8)))
	jS = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	jU = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	b9 = jR
	ds = jS
	dt = jT
	fg = jU
	goto cq
cy:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = 0
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 4
	ke = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = b9
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = dv
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 16
	fk = 0
	goto u
cr:
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY - 4
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	fh = j1
	goto cs
ct:
	j3 = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	j4 = Fn4569(m, dt)
	a = m.M
	b = m.StepsLeft
	du = j4
	dv = j3
	goto cu
cv:
	m.StepsLeft = b - 1
	j6 = Fn9516(m, dv, b9, ds, du)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		goto cy
	}
	fj = j6
	goto cw
cx:
	fk = fj
	goto u
am:
	m.StepsLeft = b - 1
	kl = Fn1548(m, a4, a5, cb, d)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		p = a4
		q = cb
		r = a5
		s = b6
		t = K
		u = a6
		v = k
		w = h
		x = g
		y = d
		z = i
		A = f
		B = ab
		C = I
		D = 4
		goto a
	}
	dx = kl
	goto an
ao:
	kp = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	a8 = kp
	goto ap
aq:
	switch a8 {
	case 0:
	case 1:
		aI = ak
		f8 = a7
		f9 = a8
		bo = aE
		ad = l
		ae = k
		ga = h
		bp = ab
		bq = I
		goto aO
	default:
		ag = ak
		gR = a7
		c = a8
		U = aE
		o = l
		gS = ac
		L = k
		bD = h
		aB = ab
		bE = I
		goto bb
	}
	cc = 0
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = cc + k
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	if kr != 10 {
		goto cA
	}
	fm = cc + 1
	if l != k+fm {
		cc = fm
		goto cz
	}
	fn = *(*int32)(unsafe.Add(a, uint32(e)))
	fo = fn + 16
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+1)))
	if ks&32 != 0 {
		goto cB
	}
	fp = fo
cC:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l - fp
	bW = 2
	goto j
cA:
	O = cc
	cd = base.B2i32(h <= 0)
	aF = fl
	P = g + f
	goto ar
cB:
	kt = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = kt
	goto cC
as:
	if cd != 0 {
		dE = cd
		ay = l
		dF = k
		dG = h
		bc = I
		goto o
	}
	kv = base.B2i32(uint32(l-P-O) <= uint32(h))
	if uint32(l-P-O) <= uint32(h) {
		dE = kv
		ay = l
		dF = k
		dG = h
		bc = I
		goto o
	}
	kw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ce = kw
	a9 = g + (h + f) + O
	goto at
au:
	if ce != 0 {
		ba = ce
		ci = h
		cj = I
		goto n
	}
	fq = 0
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	fr = base.B2i32(cf == 2)
	if cf == 2 {
		ba = fq
		ci = cf
		cj = fr
		goto n
	}
	dz = fq
	cg = cf
	dA = fr
	goto av
aw:
	fs = 0
	kz = m.G1
	if kz == 2 {
		goto cD
	}
	ch = cg
	fu = fs
cE:
	kG = m.G1
	if kG != 0 {
		goto cF
	}
	dB = 0
cG:
	kH = m.G1
	kI = m.G1
	if kI == 2 {
		goto cH
	}
	fv = fs
cI:
	if base.B2i32(kH == 0)|base.B2i32(fv == 0) != 0 {
		goto cJ
	}
	dC = ch
cK:
	kR = m.G1
	if kR == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	k3 = m.G1
	if k3 == 1 {
		p = ak
		q = O
		r = dz
		s = aF
		t = l
		u = ac
		v = a9
		w = cg
		x = g
		y = d
		z = i
		A = f
		B = P
		C = dA
		D = 5
		goto a
	}
	fz = fy
	goto ax
cM:
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = 0
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 4
	kZ = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = ch
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = dB
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 8
	fy = 0
	goto v
cD:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 8
	kD = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(kD)))
	kE = *(*int32)(unsafe.Add(a, uint32(ft)))
	kF = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	ch = kE
	fu = kF
	goto cE
cF:
	dB = fu
	goto cG
cH:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	fv = kO
	goto cI
cJ:
	m.StepsLeft = b - 1
	kP = Fn4573(m, ch)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		goto cM
	}
	dC = kP
	goto cK
cL:
	if dC < 0 {
		dD = dB
		goto w
	}
	fw = dC & 16777215
	kS = *(*int32)(unsafe.Add(a, _consts[9]))
	if kS <= fw {
		dD = 0
		goto w
	}
	kT = *(*int32)(unsafe.Add(a, uint32(fw<<4)+uint32(_consts[10])))
	dD = kT
w:
	fy = dD
	goto v
ay:
	m.StepsLeft = b - 1
	k5 = Fn8921(m, ba, aF, a9, l)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		p = ak
		q = O
		r = ba
		s = aF
		t = l
		u = ac
		v = a9
		w = ci
		x = g
		y = d
		z = i
		A = f
		B = P
		C = cj
		D = 6
		goto a
	}
	bb = k5
	goto az
aA:
	k8 = base.B2i32(uint32(l) < uint32(bb))
	if uint32(l) < uint32(bb) {
		goto cN
	}
	fA = bb
cO:
	fB = fA
	fC = k8
	goto aB
cN:
	fA = l
	goto cO
aC:
	Y = aF
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = 0
	al = ay - Y
	if Y&3 == ck {
		goto x
	}
	if al == 0 {
		goto x
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if la == 10 {
		goto cQ
	}
	fD = 1
	bd = al - fD
	fE = 0
	fF = base.B2i32(bd != fE)
	be = Y + fD
	if be&3 == fE {
		Q = be
		R = bd
		am = fF
		goto c
	}
	if bd == 0 {
		Q = be
		R = bd
		am = fF
		goto c
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if lb == 10 {
		aG = be
		aH = bd
		goto e
	}
	fG = 2
	bf = al - fG
	fH = 0
	fI = base.B2i32(bf != fH)
	bg = Y + fG
	if bg&3 == fH {
		Q = bg
		R = bf
		am = fI
		goto c
	}
	if bf == 0 {
		Q = bg
		R = bf
		am = fI
		goto c
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if lc == 10 {
		aG = bg
		aH = bf
		goto e
	}
	dH = 3
	bh = al - dH
	fJ = 0
	fK = base.B2i32(bh != fJ)
	bi = Y + dH
	if bi&dH == fJ {
		Q = bi
		R = bh
		am = fK
		goto c
	}
	if bh == 0 {
		Q = bi
		R = bh
		am = fK
		goto c
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if ld == 10 {
		aG = bi
		aH = bh
		goto e
	}
	fL = 4
	fM = al - fL
	Q = Y + fL
	R = fM
	am = base.B2i32(fM != 0)
c:
	if am == 0 {
		goto y
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if le == 10 {
		dK = Q
		cm = R
		goto z
	}
	if uint32(R) < 4 {
		dK = Q
		cm = R
		goto z
	}
	cl = Q
	dI = R
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lf = *(*int32)(unsafe.Add(a, uint32(cl)))
	fN = lf ^ 168430090
	fO = -2139062144
	if (16843008-fN|fN)&fO != fO {
		aG = cl
		aH = dI
		goto e
	}
	fP = 4
	fQ = cl + fP
	dJ = dI - fP
	if 3 < uint32(dJ) {
		cl = fQ
		dI = dJ
		goto cR
	}
	dK = fQ
	cm = dJ
z:
	if cm == 0 {
		goto y
	}
	aG = dK
	aH = cm
e:
	cn = aG
	fR = aH
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if 10 == lg {
		goto cT
	}
	fS = 1
	fT = fR - fS
	if fT != 0 {
		cn = cn + fS
		fR = fT
		goto cS
	}
y:
	co = 0
cU:
	if co == 0 {
		cp = ay
		dM = ck
		goto A
	}
	dL = co + 1
	if uint32(ay) <= uint32(dL) {
		cp = ay
		dM = ck
		goto A
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if lh != 10 {
		Y = dL
		goto cP
	}
	fU = 2
	li = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	cp = co + fU
	dM = li << 1 & fU
A:
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	fV = cq + 16
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+1)))
	if lj&32 != 0 {
		goto cV
	}
	dN = fV
cW:
	dO = cp - dM - P - O
	ll = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	dP = ll + dN - P - O
	lm = base.B2i32(dO < dP)
	if dO < dP {
		goto cX
	}
	dQ = dP
cY:
	bj = dN
	bk = dQ
	bl = cq
	an = cp
	bm = base.B2i32(0 < dQ)
	cr = lm
	goto aD
x:
	Q = Y
	R = al
	am = base.B2i32(al != ck)
	goto c
cQ:
	aG = Y
	aH = al
	goto e
cT:
	co = cn
	goto cU
cV:
	lk = *(*int32)(unsafe.Add(a, uint32(fV)))
	dN = lk
	goto cW
cX:
	dQ = dO
	goto cY
aE:
	fW = ln
	goto aF
aG:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(j == 7) != 0 {
		goto cZ
	}
	dV = O
c0:
	lW = m.G1
	if lW == 0 {
		f3 = bj
		bn = dV
		goto aM
	}
	cw = dV
	goto aH
cZ:
	cs = 0
	lp = m.G1
	if lp == 2 {
		goto c1
	}
	cu = cs
	dR = cs
	dS = d
	fX = cs
c2:
	ly = m.G1
	if ly == 2 {
		goto c3
	}
	fY = cs
c4:
	lF = m.G1
	if lF == 0 {
		goto c5
	}
	dT = dS
	dU = fX
c6:
	lI = m.G1
	fZ = 0
	if base.B2i32(lI == fZ)|base.B2i32(fY == fZ) != 0 {
		goto c7
	}
	f0 = cu
c8:
	lL = m.G1
	if lL == 0 {
		goto c9
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	lV = m.G1
	if lV == 1 {
		p = bj
		q = O
		r = bk
		s = bl
		t = an
		u = ac
		v = bm
		w = cr
		x = g
		y = d
		z = i
		A = f
		B = P
		C = bc
		D = 7
		goto a
	}
	dV = f1
	goto c0
c1:
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls - 16
	lt = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(lt)))
	lu = *(*int32)(unsafe.Add(a, uint32(ct)))
	lv = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	lx = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	cu = lu
	dR = lv
	dS = lw
	fX = lx
	goto c2
da:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = 0
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cu
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = dT
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = dU
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 16
	f1 = 0
	goto B
c3:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	fY = lE
	goto c4
c5:
	lG = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	lH = Fn4569(m, dS)
	a = m.M
	b = m.StepsLeft
	dT = lH
	dU = lG
	goto c6
c7:
	m.StepsLeft = b - 1
	lJ = Fn9516(m, dU, cu, dR, dT)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		goto da
	}
	f0 = lJ
	goto c8
c9:
	f1 = f0
	goto B
aI:
	cx = bj
	goto aJ
aK:
	m.StepsLeft = b - 1
	lZ = Fn1548(m, bl, cx, bk, d)
	a = m.M
	b = m.StepsLeft
	l2 = m.G1
	if l2 == 1 {
		p = cx
		q = cw
		r = bk
		s = bl
		t = an
		u = ac
		v = bm
		w = cr
		x = g
		y = d
		z = i
		A = f
		B = P
		C = bc
		D = 8
		goto a
	}
	f2 = lZ
	goto aL
aN:
	if uint32(ac) <= uint32(an) {
		ai = bn
		aj = an
		goto b
	}
	f4 = g + i
	f5 = f4 - an
	cy = an
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if l4 != 10 {
		ai = bn
		aj = cy
		goto b
	}
	f6 = 1
	f7 = f5 - f6
	if f7 != 0 {
		f5 = f7
		cy = cy + f6
		goto db
	}
	ai = bn
	aj = f4
	goto b
aP:
	gb = ae
	az = bo + 16
	goto aQ
aS:
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	if l7&32 != 0 {
		goto dc
	}
	ge = az
dd:
	af = int32(*(*int8)(unsafe.Add(a, uint32(ge))))
	ao = ad - H
	gf = 0
	if H&3 == gf {
		goto C
	}
	if ao == 0 {
		goto C
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if l9 == af&255 {
		goto de
	}
	gg = 1
	br = ao - gg
	gh = 0
	gi = base.B2i32(br != gh)
	bs = H + gg
	if bs&3 == gh {
		S = bs
		T = br
		ap = gi
		goto d
	}
	if br == 0 {
		S = bs
		T = br
		ap = gi
		goto d
	}
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if ma == af&255 {
		aJ = bs
		aK = br
		goto f
	}
	gj = 2
	bt = ao - gj
	gk = 0
	gl = base.B2i32(bt != gk)
	bu = H + gj
	if bu&3 == gk {
		S = bu
		T = bt
		ap = gl
		goto d
	}
	if bt == 0 {
		S = bu
		T = bt
		ap = gl
		goto d
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if mb == af&255 {
		aJ = bu
		aK = bt
		goto f
	}
	dW = 3
	bv = ao - dW
	gm = 0
	gn = base.B2i32(bv != gm)
	bw = H + dW
	if bw&dW == gm {
		S = bw
		T = bv
		ap = gn
		goto d
	}
	if bv == 0 {
		S = bw
		T = bv
		ap = gn
		goto d
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if mc == af&255 {
		aJ = bw
		aK = bv
		goto f
	}
	gp = 4
	gq = ao - gp
	S = H + gp
	T = gq
	ap = base.B2i32(gq != 0)
d:
	if ap == 0 {
		goto D
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if md == af&255 {
		dZ = S
		cA = T
		goto E
	}
	if uint32(T) < 4 {
		dZ = S
		cA = T
		goto E
	}
	cz = S
	dX = T
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	me = *(*int32)(unsafe.Add(a, uint32(cz)))
	gr = me ^ af&255*16843009
	gs = -2139062144
	if (16843008-gr|gr)&gs != gs {
		aJ = cz
		aK = dX
		goto f
	}
	gt = 4
	gu = cz + gt
	dY = dX - gt
	if 3 < uint32(dY) {
		cz = gu
		dX = dY
		goto df
	}
	dZ = gu
	cA = dY
E:
	if cA == 0 {
		goto D
	}
	aJ = dZ
	aK = cA
f:
	cB = aJ
	gv = aK
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if af&255 == mf {
		goto dh
	}
	gw = 1
	gx = gv - gw
	if gx != 0 {
		cB = cB + gw
		gv = gx
		goto dg
	}
D:
	cC = 0
di:
	if cC == 0 {
		bx = aI
		by = cC
		Z = ad
		bz = af
		aL = 0
		goto g
	}
	G = cC
	d0 = af
	goto aT
dc:
	l8 = *(*int32)(unsafe.Add(a, uint32(az)))
	ge = l8
	goto dd
C:
	S = H
	T = ao
	ap = base.B2i32(ao != gf)
	goto d
de:
	aJ = H
	aK = ao
	goto f
dh:
	cC = cB
	goto di
aU:
	m.StepsLeft = b - 1
	mh = Fn8921(m, d, H, G, ad)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		p = aI
		q = H
		r = G
		s = bo
		t = ad
		u = d0
		v = ae
		w = az
		x = g
		y = d
		z = i
		A = f
		B = bp
		C = bq
		D = 9
		goto a
	}
	aA = mh
	goto aV
aW:
	mk = base.B2i32(aA == G)
	if aA == G {
		cD = mk
		goto aY
	}
	gy = base.B2i32(uint32(aA) < uint32(ad))
	if uint32(aA) < uint32(ad) {
		H = aA
		gc = G
		gd = gy
		goto aR
	}
	d1 = gy
	goto aX
aZ:
	gF = aI
	gG = ad
	gH = aA
	goto a2
a0:
	gE = -2
	goto a1
a3:
	gI = Z + (aL - ae)
	gJ = *(*int32)(unsafe.Add(a, uint32(e)))
	mr = *(*int32)(unsafe.Add(a, uint32(gJ)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d3 = mr - gK
	if gI < d3 {
		goto dj
	}
	d4 = d3
dk:
	bA = gJ
	cE = d4
	bB = gK
	cF = d3
	bC = base.B2i32(0 < d4)
	goto a4
dj:
	d4 = gI
	goto dk
a5:
	gL = ms
	goto a6
a7:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(j == 10) != 0 {
		goto dl
	}
	d9 = cE
dm:
	m1 = m.G1
	if m1 == 0 {
		ai = d9
		aj = Z
		goto b
	}
	cK = d9
	goto a8
dl:
	cG = 0
	mu = m.G1
	if mu == 2 {
		goto dn
	}
	cI = cG
	d5 = cG
	d6 = d
	gM = cG
do:
	mD = m.G1
	if mD == 2 {
		goto dp
	}
	gN = cG
dq:
	mK = m.G1
	if mK == 0 {
		goto dr
	}
	d7 = d6
	d8 = gM
ds:
	mN = m.G1
	gO = 0
	if base.B2i32(mN == gO)|base.B2i32(gN == gO) != 0 {
		goto dt
	}
	gP = cI
du:
	mQ = m.G1
	if mQ == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m0 = m.G1
	if m0 == 1 {
		p = bA
		q = cE
		r = bB
		s = cF
		t = Z
		u = bC
		v = ae
		w = az
		x = g
		y = d
		z = i
		A = f
		B = bp
		C = bq
		D = 10
		goto a
	}
	d9 = gQ
	goto dm
dn:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 16
	my = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(my)))
	mz = *(*int32)(unsafe.Add(a, uint32(cH)))
	mA = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	mB = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	mC = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	cI = mz
	d5 = mA
	d6 = mB
	gM = mC
	goto do
dw:
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = 0
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 4
	mW = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cI
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = d5
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = d7
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = d8
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 16
	gQ = 0
	goto F
dp:
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG - 4
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	gN = mJ
	goto dq
dr:
	mL = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	mM = Fn4569(m, d6)
	a = m.M
	b = m.StepsLeft
	d7 = mM
	d8 = mL
	goto ds
dt:
	m.StepsLeft = b - 1
	mO = Fn9516(m, d8, cI, d5, d7)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		goto dw
	}
	gP = mO
	goto du
dv:
	gQ = gP
	goto F
a9:
	m.StepsLeft = b - 1
	m3 = Fn1548(m, bA, bB, cK, d)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		p = bA
		q = cK
		r = bB
		s = cF
		t = Z
		u = bC
		v = ae
		w = az
		x = g
		y = d
		z = i
		A = f
		B = bp
		C = bq
		D = 11
		goto a
	}
	ea = m3
	goto ba
bc:
	gT = o - L
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+8)))
	aq = gT
	cL = base.B2i32(gT+m7&1 <= c)
	goto bd
be:
	if cL != 0 {
		bK = aq
		bL = U
		bM = cL
		bN = bD
		bO = g
		bP = i
		bQ = f
		bR = aB
		bS = bE
		goto h
	}
	eb = base.B2i32(aq < 1024)
	goto bf
bg:
	if eb == 0 {
		goto dx
	}
dy:
	nb = base.B2i32(uint32(o) < uint32(c+L))
	if uint32(o) < uint32(c+L) {
		bK = aq
		bL = U
		bM = nb
		bN = bD
		bO = g
		bP = i
		bQ = f
		bR = aB
		bS = bE
		goto h
	}
	gU = L
	aC = U + 16
	goto bh
dx:
	na = base.B2i32(aq != c)
	if aq != c {
		g7 = aq
		g8 = na
		g9 = bD
		ha = bE
		goto bs
	}
	goto dy
bj:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	nd = base.B2i32(gX&32 == 0)
	if gX&32 == 0 {
		goto dz
	}
	ne = *(*int32)(unsafe.Add(a, uint32(aC)))
	gY = ne
dA:
	if c != 0 {
		goto dB
	}
dC:
	g2 = 0
dD:
	bF = g2
	aM = nd
	goto bk
dz:
	gY = aC
	goto dA
dB:
	ec = aa
	ed = gY
	gZ = c
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	g0 = nf - ng
	if g0 != 0 {
		g2 = g0
		goto dD
	}
	ee = 1
	g1 = gZ - ee
	if g1 != 0 {
		ec = ec + ee
		ed = ed + ee
		gZ = g1
		goto dE
	}
	goto dC
bl:
	g3 = nh
	goto bm
bn:
	m.StepsLeft = b - 1
	nj = Fn8928(m, d, L, aa, o)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		p = ag
		q = aa
		r = c
		s = U
		t = o
		u = aC
		v = L
		w = bF
		x = g
		y = d
		z = i
		A = f
		B = aB
		C = aM
		D = 12
		goto a
	}
	cM = nj
	goto bo
bp:
	g4 = base.B2i32(aa != cM)
	if aa != cM {
		ef = g4
		goto p
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+8)))
	g5 = 0 - nm&1
	bT = g5
	bU = aa
	bV = U
	ah = aa + c
	aS = aC
	aT = g4
	aU = g
	aD = c & g5
	aV = f
	aW = aB
	aX = aM
	goto i
bq:
	cN = aa + 1
	g6 = base.B2i32(uint32(c+cN) <= uint32(o))
	if uint32(c+cN) <= uint32(o) {
		aa = cN
		gV = g6
		gW = aM
		goto bi
	}
	eg = cN
	eh = g6
	goto br
bt:
	hb = U + 16
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if nq&32 != 0 {
		goto dF
	}
	cO = hb
dG:
	ei = -1024
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = ei + X
	*(*int32)(unsafe.Add(a, uint32(ar+1052))) = c
	*(*int32)(unsafe.Add(a, uint32(ar+1048))) = c
	*(*int32)(unsafe.Add(a, uint32(ar+1044))) = c
	*(*int32)(unsafe.Add(a, uint32(ar+1040))) = c
	*(*int32)(unsafe.Add(a, uint32(ar+1036))) = c
	*(*int32)(unsafe.Add(a, uint32(ar+1032))) = c
	*(*int32)(unsafe.Add(a, uint32(ar+1028))) = c
	*(*int32)(unsafe.Add(a, uint32(ar+1024))) = c
	hc = ei + 32
	if hc != 0 {
		ei = hc
		goto dH
	}
	hd = c - 2
	cP = c - 1
	he = cP & 3
	if he != 0 {
		goto dI
	}
	em = cP
	en = cO
dJ:
	if 3 <= uint32(hd) {
		goto dK
	}
	hn = em
	ho = en
dL:
	hp = 0
	hq = hn
	hr = ho
	hs = L
	as = cO - 1
	ht = hd
	aQ = hp
	at = base.B2i32(c <= hp)
	au = cP
	goto bu
dF:
	nr = *(*int32)(unsafe.Add(a, uint32(hb)))
	cO = nr
	goto dG
dI:
	ej = cP
	ek = cO
	hf = he
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	*(*int32)(unsafe.Add(a, uint32(X+ns<<2))) = ej
	el = 1
	hg = ej - el
	hh = ek + el
	hi = hf - el
	if hi != 0 {
		ej = hg
		ek = hh
		hf = hi
		goto dM
	}
	em = hg
	en = hh
	goto dJ
dK:
	aN = em
	aO = en
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aP = 2
	*(*int32)(unsafe.Add(a, uint32(X+nt<<(uint(aP)%32)))) = aN
	hj = 1
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(aO+hj))))
	*(*int32)(unsafe.Add(a, uint32(X+nu<<(uint(aP)%32)))) = aN - hj
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(aO+aP))))
	*(*int32)(unsafe.Add(a, uint32(X+nv<<(uint(aP)%32)))) = aN - aP
	hk = 3
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(aO+hk))))
	*(*int32)(unsafe.Add(a, uint32(X+nw<<(uint(aP)%32)))) = aN - hk
	hl = 4
	hm = aO + hl
	eo = aN - hl
	if eo != 0 {
		aN = eo
		aO = hm
		goto dN
	}
	hn = eo
	ho = hm
	goto dL
bw:
	av = o - V
	ny = base.B2i32(av < c)
	if av < c {
		bT = ag
		bU = ny
		bV = cQ
		ah = o
		aS = V
		aT = as
		aU = cR
		aD = aQ
		aV = av
		aW = at
		aX = au
		goto i
	}
	if at != 0 {
		cU = c
		er = cQ
		es = cR
		goto dO
	}
	aR = au
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = V + aR
	cS = c
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(cS+as))))
	if nz != nA {
		goto dR
	}
	hw = 1
	eq = cS - hw
	if 0 < eq {
		ep = ep - hw
		cS = eq
		goto dQ
	}
	cU = aR - c + 1
	er = eq
	es = aR
dO:
	if cU < 0 {
		bK = cU
		bL = er
		bM = V
		bN = as
		bO = es
		bP = aQ
		bQ = av
		bR = at
		bS = au
		goto h
	}
	bG = cU + V
	bH = er
	bI = es
	bJ = av
	goto bx
dS:
	bT = ag
	bU = nD
	bV = cS
	ah = o
	aS = V
	aT = as
	aU = cT
	aD = aQ
	aV = av
	aW = at
	aX = au
	goto i
dR:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(V+aR))))
	nC = *(*int32)(unsafe.Add(a, uint32(X+nB<<2)))
	cT = aR + nC
	nD = base.B2i32(cT < av)
	if cT < av {
		aR = cT
		goto dP
	}
	goto dS
by:
	m.StepsLeft = b - 1
	nF = Fn8921(m, d, V, bG, o)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		p = ag
		q = bG
		r = c
		s = bH
		t = o
		u = V
		v = L
		w = as
		x = bI
		y = d
		z = aQ
		A = bJ
		B = at
		C = au
		D = 13
		goto a
	}
	aw = nF
	goto bz
bA:
	hx = base.B2i32(bG != aw)
	if hx == 0 {
		goto dT
	}
	hz = base.B2i32(uint32(aw) < uint32(o))
	if uint32(aw) < uint32(o) {
		hu = hz
		cQ = bH
		V = aw
		cR = bI
		hv = bJ
		goto bv
	}
	hA = hz
	goto bB
dT:
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+8)))
	hy = 0 - nI&1
	bT = hy
	bU = hx
	bV = bH
	ah = c + aw
	aS = aw
	aT = as
	aU = bI
	aD = c & hy
	aV = bJ
	aW = at
	aX = au
	goto i
bC:
	hB = bP
	goto bD
bE:
	cW = bT
	cX = bU
	cY = c
	ev = bV
	ew = aS
	hE = aS
	goto bH
bF:
	eu = et
	goto bG
bI:
	hF = nK
	goto bJ
bK:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(j == 14) != 0 {
		goto dU
	}
	eB = cX
dV:
	om = m.G1
	if om == 0 {
		ai = eB
		aj = ah
		goto b
	}
	c3 = eB
	goto bL
dU:
	cZ = 0
	nP = m.G1
	if nP == 2 {
		goto dW
	}
	c1 = cZ
	ex = cZ
	ey = d
	hG = cZ
dX:
	nY = m.G1
	if nY == 2 {
		goto dY
	}
	hH = cZ
dZ:
	n5 = m.G1
	if n5 == 0 {
		goto d0
	}
	ez = ey
	eA = hG
d1:
	n8 = m.G1
	hI = 0
	if base.B2i32(n8 == hI)|base.B2i32(hH == hI) != 0 {
		goto d2
	}
	hJ = c1
d3:
	ob = m.G1
	if ob == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ol = m.G1
	if ol == 1 {
		p = cW
		q = cX
		r = cY
		s = ev
		t = ah
		u = ew
		v = L
		w = aT
		x = aU
		y = d
		z = aD
		A = aV
		B = aW
		C = aX
		D = 14
		goto a
	}
	eB = hK
	goto dV
dW:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 16
	nT = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(nT)))
	nU = *(*int32)(unsafe.Add(a, uint32(c0)))
	nV = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	nW = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	nX = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	c1 = nU
	ex = nV
	ey = nW
	hG = nX
	goto dX
d5:
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(od))) = 0
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og + 4
	oh = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c1
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = ex
	*(*int32)(unsafe.Add(a, uint32(c2)+8)) = ez
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = eA
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok + 16
	hK = 0
	goto G
dY:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 4
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	hH = n4
	goto dZ
d0:
	n6 = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	n7 = Fn4569(m, ey)
	a = m.M
	b = m.StepsLeft
	ez = n7
	eA = n6
	goto d1
d2:
	m.StepsLeft = b - 1
	n9 = Fn9516(m, eA, c1, ex, ez)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		goto d5
	}
	hJ = n9
	goto d3
d4:
	hK = hJ
	goto G
bM:
	m.StepsLeft = b - 1
	oo = Fn1548(m, cW, cY, c3, d)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		p = cW
		q = c3
		r = cY
		s = ev
		t = ah
		u = ew
		v = L
		w = aT
		x = aU
		y = d
		z = aD
		A = aV
		B = aW
		C = aX
		D = 15
		goto a
	}
	hL = oo
	goto bN
bO:
	hM = *(*int32)(unsafe.Add(a, uint32(e)))
	hN = hM + 16
	or = int32(*(*uint8)(unsafe.Add(a, uint32(hM)+1)))
	if or&32 != 0 {
		goto d6
	}
	hO = hN
d7:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj - hO
	ot = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ot + 1
	goto bP
d6:
	os = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = os
	goto d7
bQ:
	m.G0 = X + 1024
	m.StepsLeft = b
	return bW
}
func Fn2527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, gy, gz, gA, gB, gC, I, gD, gE, gF, gG, gH, gI, gJ, gK, gL int32
	var gM, gN, gO, aN, c3, c, f, e, ei, ej, ek, bX, bg, bh, el, gP int32
	var gQ, gR, gS, gT, gU, gV, h, gW, gX, c4, bi, em, gY, gZ, c5, en int32
	var aO, aP, bY, bZ, d, g0, c6, c7, eo, ak, ep, bj, c8, g1, J, eq int32
	var er, es, aB, aQ, et, c9, da, db, dc, dd, de, df, g2, b0, bk, bl int32
	var aR, dg, bm, bn, g3, eu, g4, g5, aS, g6, ev, b1, b2, g7, g8, ew int32
	var g9, ex, ha, hb, b3, b4, hc, hd, he, aT, dh, b5, ey, ez, aU, di int32
	var aV, hf, at, aW, eA, b6, hg, eB, bo, eC, hh, eD, eE, eF, eG, eH int32
	var eI, eJ, ab, y, b7, i, z, b8, b9, B, hi, ah, aX, dj, ae, ca int32
	var hj, hk, hl, g, hm, hn, aY, ho, eK, eL, cb, hp, eM, hq, hr, hs int32
	var ht, hu, eN, hv, aZ, hw, hx, hy, hz, hA, hB, hC, eO, hD, hE, hF int32
	var eP, eQ, dk, hG, eR, hH, hI, hJ, hK, hL, hM, hN, hO, hP, eS, hQ int32
	var hR, hS, hT, hU, cc, hV, cd, hW, al, ce, hX, hY, dl, eT, bp, dm int32
	var hZ, dn, do, dp, dq, eU, h0, eV, eW, h1, h2, eX, h3, h4, eY, cf int32
	var h5, a0, bq, br, h6, eZ, h7, e0, h8, h9, ia, ib, ic, e1, id, a1 int32
	var ie, ig, ih, ii, ij, ik, il, e2, im, in, io, e3, e4, dr, ip, e5 int32
	var iq, ir, is, it, iu, iv, iw, ix, iy, e6, iz, iA, iB, iC, iD, iE int32
	var iF, aC, au, av, iG, e7, ds, iH, e8, iI, iJ, iK, iL, iM, cg, iN int32
	var iO, iP, iQ, dt, du, bs, e9, iR, iS, iT, iU, iV, iW, iX, fa, iY int32
	var iZ, dv, dw, i0, fb, i1, i2, fc, i3, i4, i5, i6, i7, i8, i9, ch int32
	var ja, jb, jc, fd, jd, am, je, fe, bt, jf, ff, jg, jh, fg, ji, jj int32
	var jk, jl, jm, fh, fi, fj, fk, fl, jn, jo, a2, aw, K, L, N, jp int32
	var ci, jq, jr, cj, fm, ck, C, js, fn, cl, jt, fo, ju, jv, fp, jw int32
	var fq, jx, fr, jy, fs, ft, dx, jz, cm, jA, fu, jB, ai, aj, jC, dy int32
	var fv, a3, cn, jD, fw, fx, fy, co, cp, dz, jE, jF, jG, dA, jH, a4 int32
	var bu, cq, an, dB, dC, ao, ap, jI, aq, ax, jJ, jK, jL, a5, jM, bv int32
	var fz, dD, D, jN, dE, jO, jP, jQ, jR, jS, dF, jT, jU, jV, ac, dG int32
	var fA, jW, jX, jY, jZ, j0, j1, j2, fB, j3, j4, j5, fC, fD, cr, bw int32
	var fE, fF, j6, fG, j7, j8, dH, j9, ka, kb, kc, kd, fH, dI, ke, fI int32
	var fJ, kf, kg, kh, ki, kj, kk, kl, km, dJ, kn, ko, kp, kq, kr, dK int32
	var ks, bx, cs, kt, ku, kv, by, dL, dM, aD, aE, bz, aF, aG, kw, kx int32
	var ky, af, kz, fK, kA, a6, bA, kB, fL, kC, kD, kE, kF, kG, aH, bB int32
	var dN, ct, aI, bC, cu, bD, kH, kI, kJ, ar, kK, a7, cv, kL, cw, kM int32
	var cx, kN, cy, kO, dO, a8, fM, fN, fO, fP, dP, fQ, fR, fS, dQ, fT int32
	var fU, kP, bE, fV, fW, fX, fY, fZ, cz, a9, aJ, ba, kQ, kR, kS, ay int32
	var kT, f0, f1, f2, dR, dS, f3, f4, dT, f5, f6, f7, dU, kU, f8, dV int32
	var dW, f9, ga, gb, kV, gc, gd, ge, gf, dX, cA, cB, cC, cD, kW, kX int32
	var kY, dY, kZ, bF, bb, bc, bd, bG, dZ, bH, bI, gg, bJ, bK, bL, bM int32
	var k0, bN, k1, k2, k3, aK, k4, k5, k6, k7, cE, k8, k9, O, P, Q int32
	var R, E, F, S, T, G, U, V, W, H, la, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, lb, gh, X, gi, d0, d1, d2, cS int32
	var d3, d4, cT, d5, d6, d7, cU, lc, ld, bO, le, lf, lg, lh, gj, li int32
	var d8, cV, lj, lk, ll, gk, d9, bP, lm, ea, gl, bQ, ln, lo, lp, gm int32
	var cW, cX, lq, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var lr, ls, lt, lu, lv, lw, Y, lx, ly, lz, gn int32
	var lA, be, cY, gp, ad, lB, gq, bR, lC, eb, bS, gr, gs, gt, gu, lD int64
	var aL, lE, ec, az, ed, Z, gv, ag, gw, A, aA, lF, bf, ee, ef, gx int64
	var eg, cZ, aM, c0, c1, bT, bU, aa, c2, eh, x int64
	var bV, bW, lG float64
	as = 0
	gy = m.G1
	if gy == 2 {
		goto B
	}
	aN = l0
	c3 = l1
	c = l2
	f = l3
	e = l4
	ei = as
	ej = as
	be = 0
	ek = as
	bX = as
	bg = as
	bh = as
	el = as
C:
	gP = m.G1
	if gP == 2 {
		goto D
	}
	h = as
E:
	gW = m.G1
	if gW == 0 {
		goto F
	}
	aO = c3
	aP = ei
	bY = ej
	bZ = ek
	d = el
G:
	g0 = m.G1
	if g0 == 0 {
		goto H
	}
	b0 = aO
	bk = aP
	bl = bY
	aR = bZ
	dg = bX
	bm = bg
	bn = bh
I:
	g3 = m.G1
	eu = 0
	if base.B2i32(g3 == eu)|base.B2i32(h == eu) != 0 {
		goto J
	}
	aS = dg
K:
	g6 = m.G1
	if g6 == 0 {
		goto L
	}
	b1 = aN
	b2 = b0
M:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(h == 1) != 0 {
		goto N
	}
	ex = b1
O:
	ha = m.G1
	if ha == 0 {
		goto P
	}
	b3 = ex
	b4 = b2
Q:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(h == 2) != 0 {
		goto R
	}
S:
	he = m.G1
	if he == 0 {
		cW = aS
		cX = d
		goto i
	}
	aT = b3
	dh = b4
	b5 = bk
	ey = bl
	ez = aR
	aU = aS
	di = bm
	aV = bn
T:
	hf = m.G1
	if hf == 0 {
		goto U
	}
	eF = dh
	eG = b5
	eH = ey
	gp = be
	eI = ez
	eJ = di
V:
	ab = aT
	y = eF
	b7 = eG
	i = eH
	ad = gp
	z = eI
	b8 = aU
	b9 = eJ
	B = aV
j:
	hi = m.G1
	if hi == 0 {
		goto W
	}
	dj = b7
	ae = b8
	ca = b9
X:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(h == 3) != 0 {
		goto Y
	}
	g = dj
Z:
	hm = m.G1
	if hm == 0 {
		goto aa
	}
	aY = ca
ab:
	ho = m.G1
	if ho == 0 {
		goto ac
	}
	cb = ab
	bR = ad
ad:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(h == 4) != 0 {
		goto ae
	}
af:
	hU = m.G1
	if hU == 0 {
		a2 = cb
		aw = y
		Z = bR
		K = z
		L = aY
		N = B
		goto d
	}
	cc = cb
	bS = bR
ag:
	hV = m.G1
	if hV != 0 {
		goto ah
	}
	cd = base.B2i32(i&255 != 156)
ai:
	hW = m.G1
	if hW == 0 {
		goto aj
	}
	a0 = cc
	aL = bS
	bq = cd
	br = B
ak:
	h6 = m.G1
	if a0 != 0 {
		goto al
	}
	eZ = 1
am:
	if eZ != 0 {
		goto an
	}
ao:
	iE = m.G1
	if iE == 0 {
		goto ap
	}
	aC = a0
	az = aL
	au = bq
	av = br
l:
	iG = m.G1
	if iG == 0 {
		goto aq
	}
	ds = y
ar:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(h == 6) != 0 {
		goto as
	}
	am = ds
at:
	je = m.G1
	if je == 0 {
		goto au
	}
	bt = z
av:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(h == 7) != 0 {
		goto aw
	}
	fg = aC
ax:
	ji = m.G1
	if ji == 0 {
		goto ay
	}
	fh = fg
	fi = am
	ed = az
	fj = bt
	fk = au
	fl = av
az:
	jn = m.G1
	if jn == 0 {
		goto aA
	}
aB:
	a2 = fh
	aw = fi
	Z = ed
	K = fj
	L = fk
	N = fl
d:
	jp = m.G1
	if jp != 0 {
		goto aC
	}
	ci = base.B2i32(f != 65)
aD:
	jq = m.G1
	if jq == 0 {
		goto aE
	}
	ck = ci
	C = aw
aF:
	js = m.G1
	if js == 0 {
		goto aG
	}
	cl = ck
aH:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(h == 8) != 0 {
		goto aI
	}
aJ:
	jv = m.G1
	if jv == 0 {
		ai = cl
		aj = C
		A = Z
		goto c
	}
	fp = cl
aK:
	jw = m.G1
	if jw == 0 {
		goto aL
	}
	ft = fp
	dx = C
aM:
	jz = m.G1
	if jz != 0 {
		goto aN
	}
	cm = base.I32_extend8_s(f)
aO:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(h == 9) != 0 {
		goto aP
	}
aQ:
	ai = cm
	aj = dx
	A = Z
c:
	jC = m.G1
	if jC == 0 {
		goto aR
	}
	co = ai
	cp = aj
	dz = ae
aS:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(h == 10) != 0 {
		goto aT
	}
	dA = dz
aU:
	jH = m.G1
	if jH == 0 {
		O = co
		P = cp
		Q = c
		R = f
		E = e
		F = g
		S = i
		aa = A
		T = K
		G = dA
		U = h
		V = L
		W = N
		H = d
		goto b
	}
	a4 = co
	bu = cp
	cq = g
	an = i
	aA = A
	dB = K
	dC = dA
	ao = L
	ap = N
m:
	jI = m.G1
	if jI == 0 {
		goto aV
	}
	aq = dB
	ax = dC
aW:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(h == 11) != 0 {
		goto aX
	}
	a5 = bu
aY:
	jM = m.G1
	if jM == 0 {
		goto aZ
	}
	dD = a4
	D = cq
a0:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(h == 12) != 0 {
		goto a1
	}
a2:
	kr = m.G1
	if kr == 0 {
		goto a3
	}
	bx = dD
	cs = a5
	cZ = aA
a4:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(h == 13) != 0 {
		goto a5
	}
a6:
	kv = m.G1
	if kv == 0 {
		O = bx
		P = cs
		Q = c
		R = f
		E = e
		F = D
		S = an
		aa = cZ
		T = aq
		G = ax
		U = h
		V = ao
		W = ap
		H = d
		goto b
	}
	by = bx
	dL = cs
	dM = D
	aD = an
	aM = cZ
	aE = aq
	bz = ax
	aF = ao
	aG = ap
a7:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(h == 14) != 0 {
		goto a8
	}
	af = dM
a9:
	kz = m.G1
	if kz == 0 {
		goto ba
	}
	a6 = by
	bA = dL
bb:
	kB = m.G1
	if a6 != 0 {
		goto bc
	}
	fL = 1
bd:
	if fL != 0 {
		goto be
	}
bf:
	kF = m.G1
	if kF == 0 {
		goto bg
	}
	aH = a6
	bB = bA
	dN = af
	ct = aD
	c0 = aM
	aI = aE
	bC = bz
	cu = aF
	bD = aG
bh:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(h == 16) != 0 {
		goto bi
	}
	ar = dN
bj:
	kK = m.G1
	if kK == 0 {
		goto bk
	}
	cz = bB
	a9 = f
	aJ = ct
	c1 = c0
	ba = cu
bl:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(h == 17) != 0 {
		goto bm
	}
	ay = bD
bn:
	kT = m.G1
	if kT == 0 {
		goto bo
	}
	dX = aH
	cA = cz
	cB = aJ
	bT = c1
	cC = aI
	cD = bC
bp:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(h == 18) != 0 {
		goto bq
	}
	dY = dX
br:
	kZ = m.G1
	if kZ == 0 {
		goto bs
	}
	bF = dY
	bb = cA
	bc = c
	bd = a9
	bG = e
	dZ = ar
	bH = cB
	bU = bT
	bI = cC
	gg = cD
	bJ = h
	bK = ba
	bL = ay
	bM = d
bt:
	k0 = m.G1
	if k0 != 0 {
		goto bu
	}
	bN = 0
bv:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(bJ == 19) != 0 {
		goto bw
	}
	aK = dZ
bx:
	k4 = m.G1
	if k4 == 0 {
		goto by
	}
	cE = bF
bz:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(bJ == 20) != 0 {
		goto bA
	}
bB:
	O = cE
	P = bb
	Q = bc
	R = bd
	E = bG
	F = aK
	S = bH
	aa = bU
	T = bI
	G = bN
	U = bJ
	V = bK
	W = bL
	H = bM
b:
	la = m.G1
	if la == 0 {
		goto bC
	}
	cF = O
	cG = P
	cH = Q
	cI = R
	cJ = E
	cK = F
	cL = S
	c2 = aa
	cM = T
	cN = G
	cO = U
	cP = V
	cQ = W
	cR = H
k:
	lb = m.G1
	if lb != 0 {
		goto bD
	}
	gh = 0
bE:
	X = cF
	gi = cG
	d0 = cH
	d1 = cI
	d2 = cJ
	cS = gh
	d3 = cL
	eh = c2
	d4 = cM
	cT = cN
	d5 = cO
	d6 = cP
	d7 = cQ
	cU = cR
bF:
	lc = m.G1
	if lc == 0 {
		goto bG
	}
	bO = gi
bH:
	le = m.G1
	if le == 0 {
		goto bI
	}
	cV = bO
bJ:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(d5 == 21) != 0 {
		goto bK
	}
bL:
	ll = m.G1
	if ll == 0 {
		goto bM
	}
	gl = cV
bN:
	bQ = gl
f:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(d5 == 22) != 0 {
		goto bO
	}
bP:
	lp = m.G1
	if lp != 0 {
		goto bQ
	}
	gm = 7
bR:
	cW = gm
	cX = cU
i:
	lq = m.G1
	if lq == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 56
	gC = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(I)))
	gE = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(I)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(I)+20))
	gI = *(*int32)(unsafe.Add(a, uint32(I)+24))
	lA = *(*int64)(unsafe.Add(a, uint32(I)+28))
	gJ = *(*int32)(unsafe.Add(a, uint32(I)+36))
	gK = *(*int32)(unsafe.Add(a, uint32(I)+40))
	gL = *(*int32)(unsafe.Add(a, uint32(I)+44))
	gM = *(*int32)(unsafe.Add(a, uint32(I)+48))
	gN = *(*int32)(unsafe.Add(a, uint32(I)+52))
	gO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aN = gD
	c3 = gO
	c = gE
	f = gF
	e = gG
	ei = gH
	ej = gI
	be = lA
	ek = gJ
	bX = gK
	bg = gL
	bh = gN
	el = gM
	goto C
a:
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = w
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 4
	lw = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = j
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(Y)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(Y)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(Y)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(Y)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(Y)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(Y)+52)) = u
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + 56
	m.StepsLeft = b
	return 0
D:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	h = gV
	goto E
F:
	gX = m.G0
	c4 = gX - 32
	m.G0 = c4
	*(*int32)(unsafe.Add(a, uint32(c4)+28)) = 0
	bi = c3
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	switch em - 173 {
	case 0, 8:
		goto bU
	default:
		c5 = em
	case 3:
		goto bV
	}
bW:
	en = c5 & 255
	aO = bi
	aP = en
	bY = c5
	bZ = base.B2i32(en == 174)
	d = c4
	goto G
bV:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+2)))
	c5 = gZ
	goto bW
bU:
	gY = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bi = gY
	goto bT
H:
	if bZ != 0 {
		aT = aN
		dh = aO
		b5 = aP
		ey = bY
		ez = bZ
		aU = bX
		di = bg
		aV = bh
		goto T
	}
	if aP != 36 {
		goto bX
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if c7 == 0 {
		goto bY
	}
	eo = 0
	ak = 67
	ep = c7
	bj = c6 + 1
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = 66
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(ep&255)+uint32(_consts[12]))))
	J = g1 | eo<<8
	if J <= 1668050785 {
		goto b0
	}
	if J == 1668050786 {
		aB = c8
		aQ = ak
		goto e
	}
	if J == 1952807028 {
		aB = c8
		aQ = ak
		goto e
	}
n:
	eq = base.B2i32(J != 1718382433)
	er = eq & base.B2i32(J != 1919246700)
	if er&base.B2i32(J != 1685026146) != 0 {
		goto o
	}
	if ak&255 != 67 {
		goto o
	}
	aB = 69
	aQ = ak
e:
	et = bj + 1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if c9 != 0 {
		eo = J
		ak = aB
		ep = c9
		bj = et
		goto bZ
	}
	da = bj
	db = J
	dc = aB
	dd = c9
	de = aQ
	df = et
p:
	g2 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	b0 = g2
	bk = da
	bl = db
	aR = dc
	dg = dd
	bm = de
	bn = df
	goto I
bX:
	ab = aN
	y = aO
	b7 = aP
	i = bY
	ad = 1
	z = 25404212
	b8 = bX
	b9 = bg
	B = bh
	goto j
bY:
	da = aP
	db = c6
	dc = 67
	dd = c7
	de = bg
	df = bh
	goto p
b1:
	switch ak&255 - 67 {
	case 0, 2:
		aB = 65
		aQ = ak
		goto e
	default:
		goto n
	}
b0:
	if J == 1651273570 {
		goto b1
	}
	if J != 1667785074 {
		goto n
	}
	aB = c8
	aQ = ak
	goto e
o:
	es = base.B2i32(J&16777215 != 6909556)
	if J&16777215 != 6909556 {
		aB = ak
		aQ = es
		goto e
	}
	da = bj
	db = J
	dc = 68
	dd = eq
	de = es
	df = er
	goto p
J:
	m.StepsLeft = b - 1
	g4 = Fn2527(m, aN, b0, c, 65, e)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		j = aN
		k = b0
		l = c
		n = f
		o = e
		p = bk
		q = bl
		x = be
		r = aR
		s = dg
		t = bm
		u = bn
		v = d
		w = 0
		goto a
	}
	aS = g4
	goto K
L:
	ev = *(*int32)(unsafe.Add(a, uint32(e)))
	if ev == 0 {
		cW = aS
		cX = d
		goto i
	}
	b1 = aR & 255
	b2 = ev
	goto M
N:
	m.StepsLeft = b - 1
	g8 = Fn2744(m, b2, b1, c)
	a = m.M
	b = m.StepsLeft
	ew = 1
	g9 = m.G1
	if g9 == ew {
		j = b1
		k = b2
		l = c
		n = f
		o = e
		p = bk
		q = bl
		x = be
		r = aR
		s = aS
		t = bm
		u = bn
		v = d
		w = ew
		goto a
	}
	ex = g8
	goto O
P:
	hb = *(*int32)(unsafe.Add(a, uint32(e)))
	b3 = hb
	b4 = base.I32_extend8_s(f)
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2742(m, b3, b4, c)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		j = b3
		k = b4
		l = c
		n = f
		o = e
		p = bk
		q = bl
		x = be
		r = aR
		s = aS
		t = bm
		u = bn
		v = d
		w = 2
		goto a
	}
	goto S
U:
	at = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	eA = aW - 154
	switch eA {
	case 0, 2:
	default:
		a4 = aT
		bu = at
		cq = b5
		an = aW
		aA = be
		dB = eA
		dC = aU
		ao = di
		ap = aV
		goto m
	}
	b6 = 25348952
	cY = -1
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(at)+5)))
	eB = hg & 8
	if eB != 0 {
		ab = aT
		y = at
		b7 = b5
		i = aW
		ad = cY
		z = b6
		b8 = aU
		b9 = eB
		B = aV
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(at)+8))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	hh = base.B2i32(eC != 48)
	if eC != 48 {
		ab = aT
		y = at
		b7 = bo
		i = aW
		ad = cY
		z = b6
		b8 = aU
		b9 = hh
		B = aV
		goto j
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	eE = base.B2i32(eD&223 == 88)
	if eD&223 == 88 {
		a4 = aT
		bu = at
		cq = bo
		an = aW
		aA = cY
		dB = b6
		dC = aU
		ao = eE
		ap = aV
		goto m
	}
	eF = at
	eG = bo
	eH = aW
	gp = cY
	eI = b6
	eJ = eE
	goto V
W:
	ah = 0
	aX = i&255 - 118
	switch aX {
	case 0, 36, 38:
	default:
		O = ab
		P = y
		Q = c
		R = f
		E = e
		F = ah
		S = i
		aa = ad
		T = z
		G = ah
		U = h
		V = aX
		W = B
		H = d
		goto b
	case 4:
		by = ab
		dL = y
		dM = ah
		aD = i
		aM = ad
		aE = z
		bz = ah
		aF = aX
		aG = B
		goto a7
	case 37:
		aH = ab
		bB = y
		dN = ah
		ct = i
		c0 = ad
		aI = z
		bC = ah
		cu = aX
		bD = B
		goto bh
	case 53:
		bF = ab
		bb = y
		bc = c
		bd = f
		bG = e
		dZ = ah
		bH = i
		bU = ad
		bI = z
		gg = ah
		bJ = h
		bK = aX
		bL = B
		bM = d
		goto bt
	}
	dj = ah
	ae = ah
	ca = aX
	goto X
Y:
	m.StepsLeft = b - 1
	hk = Fn2340(m, ab)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		j = ab
		k = y
		l = c
		n = f
		o = e
		p = dj
		q = i
		x = ad
		r = z
		s = ae
		t = ca
		u = B
		v = d
		w = 3
		goto a
	}
	g = hk
	goto Z
aa:
	if g == 0 {
		cF = ab
		cG = y
		cH = c
		cI = f
		cJ = e
		cK = g
		cL = i
		c2 = ad
		cM = z
		cN = ae
		cO = h
		cP = ca
		cQ = B
		cR = d
		goto k
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	aY = base.B2i32(hn&8 == 0)
	goto ab
ac:
	if aY != 0 {
		cc = ab
		bS = ad
		goto ag
	}
	lB = int64(*(*int32)(unsafe.Add(a, uint32(y)+8)))
	gq = lB * ad
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	eL = base.B2i32(eK&144 == 0)
	if eK&144 == 0 {
		fh = eL
		fi = y
		ed = gq
		fj = z
		fk = aY
		fl = B
		goto az
	}
	cb = eL
	bR = gq
	goto ad
ae:
	eM = 0
	hq = m.G1
	if hq == 2 {
		goto b2
	}
	aZ = g
	eb = bR
b3:
	hw = m.G1
	if hw == 2 {
		goto b4
	}
	eO = eM
b5:
	hD = m.G1
	hE = m.G1
	if hE != 0 {
		goto b6
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+17)))
	eP = base.B2i32(hF&144 == 0)
b7:
	if eP != 0 {
		goto b8
	}
	eQ = 1
b9:
	dk = 0
	hG = m.G1
	if base.B2i32(hG == dk)|base.B2i32(eO == dk) != 0 {
		goto ca
	}
	eR = dk
cb:
	if eR != 0 {
		goto cc
	}
cd:
	hI = m.G1
	if hI == 0 {
		goto ce
	}
q:
	hT = m.G1
	if hT == 1 {
		j = cb
		k = y
		l = c
		n = f
		o = e
		p = g
		q = i
		x = bR
		r = z
		s = ae
		t = aY
		u = B
		v = d
		w = 4
		goto a
	}
	goto af
b2:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 12
	hu = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(eN)))
	lC = *(*int64)(unsafe.Add(a, uint32(eN)+4))
	aZ = hv
	eb = lC
	goto b3
cf:
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = 0
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 4
	hP = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = aZ
	*(*int64)(unsafe.Add(a, uint32(eS)+4)) = eb
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 12
	goto q
b4:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	eO = hC
	goto b5
b6:
	eP = eM
	goto b7
b8:
	eQ = hD
	goto b9
ca:
	eR = eQ
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn2328(m, aZ)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		goto cf
	}
	goto cd
ce:
	hJ = 4
	*(*uint16)(unsafe.Add(a, uint32(aZ)+16)) = uint16(hJ)
	*(*int64)(unsafe.Add(a, uint32(aZ))) = eb
	goto q
ah:
	cd = aY
	goto ai
aj:
	if cd != 0 {
		aC = cc
		az = bS
		au = cd
		av = B
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ce = d + 16
	gr = 0
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if hX != 48 {
		goto r
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if hY|32 != 120 {
		goto r
	}
	dl = 1
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = 1
	bp = dl + eT
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(al+dl+eT))))
	if dm == 48 {
		dl = bp
		goto cg
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[13]))))
	if hZ&8 == 0 {
		goto ch
	}
	dn = dm
	do = bp
	gs = gr
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = 1
	gt = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(dn<<(uint(dp)%32)))>>7)&9+dn)&15) | gs<<4
	dq = do + dp
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(al+do+dp))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+uint32(_consts[13]))))
	if h0&8 != 0 {
		dn = eU
		do = dq
		gs = gt
		goto ci
	}
	eV = dq
	gu = gt
	eW = al + dq
cj:
	*(*int64)(unsafe.Add(a, uint32(ce))) = gu
	if 16 < eV-bp {
		eY = 2
		goto s
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	cf = base.B2i32(h1 != 0)
ck:
	if cf != 0 {
		aC = cc
		az = bS
		au = cf
		av = ce
		goto l
	}
	lD = *(*int64)(unsafe.Add(a, uint32(d)+16))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	a0 = base.B2i32(h5&144 == 0)
	aL = lD * bS
	bq = cf
	br = ce
	goto ak
s:
	cf = eY
	goto ck
r:
	m.StepsLeft = b - 1
	h2 = Fn12696(m, al, 25336475)
	a = m.M
	b = m.StepsLeft
	eX = h2 & 1073741823
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(al+eX))))
	m.StepsLeft = b - 1
	h4 = Fn2472(m, al, ce, eX+base.B2i32(h3 != 0), 1)
	a = m.M
	b = m.StepsLeft
	eY = h4
	goto s
ch:
	eV = bp
	gu = gr
	eW = al + bp
	goto cj
al:
	eZ = h6
	goto am
an:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(h == 5) != 0 {
		goto cl
	}
cm:
	iD = m.G1
	if iD == 0 {
		a2 = a0
		aw = y
		Z = aL
		K = z
		L = bq
		N = br
		goto d
	}
	goto ao
cl:
	e0 = 0
	h8 = m.G1
	if h8 == 2 {
		goto cn
	}
	a1 = g
	ec = aL
co:
	ie = m.G1
	if ie == 2 {
		goto cp
	}
	e2 = e0
cq:
	im = m.G1
	in = m.G1
	if in != 0 {
		goto cr
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+17)))
	e3 = base.B2i32(io&144 == 0)
cs:
	if e3 != 0 {
		goto ct
	}
	e4 = 1
cu:
	dr = 0
	ip = m.G1
	if base.B2i32(ip == dr)|base.B2i32(e2 == dr) != 0 {
		goto cv
	}
	e5 = dr
cw:
	if e5 != 0 {
		goto cx
	}
cy:
	ir = m.G1
	if ir == 0 {
		goto cz
	}
t:
	iC = m.G1
	if iC == 1 {
		j = a0
		k = y
		l = c
		n = f
		o = e
		p = g
		q = i
		x = aL
		r = z
		s = ae
		t = bq
		u = br
		v = d
		w = 5
		goto a
	}
	goto cm
cn:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 12
	ic = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(e1)))
	lE = *(*int64)(unsafe.Add(a, uint32(e1)+4))
	a1 = id
	ec = lE
	goto co
cA:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = 0
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = a1
	*(*int64)(unsafe.Add(a, uint32(e6)+4)) = ec
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 12
	goto t
cp:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	e2 = il
	goto cq
cr:
	e3 = e0
	goto cs
ct:
	e4 = im
	goto cu
cv:
	e5 = e4
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn2328(m, a1)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		goto cA
	}
	goto cy
cz:
	is = 4
	*(*uint16)(unsafe.Add(a, uint32(a1)+16)) = uint16(is)
	*(*int64)(unsafe.Add(a, uint32(a1))) = ec
	goto t
ap:
	iF = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(iF)
	*(*int64)(unsafe.Add(a, uint32(g))) = aL
	a2 = a0
	aw = y
	Z = aL
	K = z
	L = bq
	N = br
	goto d
aq:
	e7 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e7
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	ds = e7
	goto ar
as:
	e8 = 0
	iI = m.G1
	if iI == 2 {
		goto cB
	}
	dt = aC
	du = 25200674
	bs = d
	e9 = e8
cC:
	iR = m.G1
	if iR == 2 {
		goto cD
	}
	fa = e8
cE:
	iY = m.G1
	if iY == 0 {
		goto cF
	}
	dw = e9
cG:
	i0 = m.G1
	fb = 0
	if base.B2i32(i0 == fb)|base.B2i32(fa == fb) != 0 {
		goto cH
	}
	fc = bs
cI:
	i3 = m.G1
	if i3 == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jd = m.G1
	if jd == 1 {
		j = aC
		k = ds
		l = c
		n = f
		o = e
		p = g
		q = i
		x = az
		r = z
		s = ae
		t = au
		u = av
		v = d
		w = 6
		goto a
	}
	am = fd
	goto at
cB:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 16
	iM = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(cg)))
	iO = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	dt = iN
	du = iO
	bs = iP
	e9 = iQ
	goto cC
cK:
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = 0
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 4
	i9 = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = dt
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = dw
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 16
	fd = 0
	goto u
cD:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	fa = iX
	goto cE
cF:
	iZ = m.G0
	dv = iZ - 16
	m.G0 = dv
	*(*int32)(unsafe.Add(a, uint32(dv)+12)) = bs
	dw = dv
	goto cG
cH:
	m.StepsLeft = b - 1
	i1 = Fn2341(m, dt, du, bs)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		goto cK
	}
	fc = i1
	goto cI
cJ:
	m.G0 = dw + 16
	fd = fc
	goto u
au:
	fe = base.B2i32(am == 0)
	if am == 0 {
		X = aC
		gi = am
		d0 = c
		d1 = f
		d2 = e
		cS = g
		d3 = i
		eh = az
		d4 = fe
		cT = ae
		d5 = h
		d6 = au
		d7 = av
		cU = d
		goto bF
	}
	bt = fe
	goto av
aw:
	ff = 1
	m.StepsLeft = b - 1
	jg = Fn2327(m, g, am, -1, ff, 1431)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == ff {
		j = aC
		k = am
		l = c
		n = f
		o = e
		p = g
		q = i
		x = az
		r = bt
		s = ae
		t = au
		u = av
		v = d
		w = 7
		goto a
	}
	fg = jg
	goto ax
ay:
	jj = base.B2i32(i&255 != 154)
	if i&255 != 154 {
		a2 = jj
		aw = am
		Z = az
		K = bt
		L = au
		N = av
		goto d
	}
	jk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	jl = Fn2588(m, jk, g)
	a = m.M
	b = m.StepsLeft
	jm = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(jm)
	a2 = jl
	aw = am
	Z = az
	K = bt
	L = au
	N = av
	goto d
aA:
	jo = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(jo)
	*(*int64)(unsafe.Add(a, uint32(g))) = ed
	goto aB
aC:
	ci = a2
	goto aD
aE:
	if ci != 0 {
		ft = ci
		dx = aw
		goto aM
	}
	jr = base.B2i32(i&255 != 156)
	if i&255 != 156 {
		ai = jr
		aj = aw
		A = Z
		goto c
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	fm = cj & 4
	if fm != 0 {
		ai = fm
		aj = cj
		A = Z
		goto c
	}
	ck = cj & 40
	C = cj
	goto aF
aG:
	if ck != 0 {
		fp = ck
		goto aK
	}
	fn = base.B2i32(C&2 == 0)
	if C&2 == 0 {
		ai = fn
		aj = C
		A = Z
		goto c
	}
	cl = fn
	goto aH
aI:
	fo = 1
	m.StepsLeft = b - 1
	Fn2470(m, g, fo)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == fo {
		j = cl
		k = C
		l = c
		n = f
		o = e
		p = g
		q = i
		x = Z
		r = K
		s = ae
		t = L
		u = N
		v = d
		w = 8
		goto a
	}
	goto aJ
aL:
	if C&32 == 0 {
		goto cL
	}
	gw = Z
cM:
	fs = C&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(fs)
	ai = fs
	aj = C
	A = gw
	goto c
cL:
	gv = int64(-9223372036854775807 - 1)
	bV = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(bV, float64(-9.223372036854775e+18)) == 0 {
		goto cN
	}
	ag = gv
cO:
	jx = base.B2i32(ag == 9223372036854775807)
	if ag == 9223372036854775807 {
		ai = jx
		aj = C
		A = ag
		goto c
	}
	fr = base.F64_ne(base.F64_convert_i64_s(ag), bV)
	if fr != 0 {
		ai = fr
		aj = C
		A = ag
		goto c
	}
	if base.I64_reinterpret_f64(bV) < 0 {
		goto cP
	}
cQ:
	*(*int64)(unsafe.Add(a, uint32(g))) = ag
	gw = ag
	goto cM
cN:
	fq = base.F64_gt(bV, float64(9.223372036854775e+18))
	if fq != 0 {
		ai = fq
		aj = C
		A = gv
		goto c
	}
	ag = base.I64_trunc_sat_f64_s(bV)
	goto cO
cP:
	jy = base.B2i32(ag == 0)
	if ag == 0 {
		ai = jy
		aj = C
		A = ag
		goto c
	}
	goto cQ
aN:
	cm = ft
	goto aO
aP:
	fu = 1
	m.StepsLeft = b - 1
	Fn2742(m, g, cm, fu)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == fu {
		j = cm
		k = dx
		l = c
		n = f
		o = e
		p = g
		q = i
		x = Z
		r = K
		s = ae
		t = L
		u = N
		v = d
		w = 9
		goto a
	}
	goto aQ
aR:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if dy&44 != 0 {
		goto cR
	}
	a3 = dy
cS:
	cn = 0
	jD = base.B2i32(c == 1)
	if c == 1 {
		O = jD
		P = a3
		Q = c
		R = f
		E = e
		F = g
		S = i
		aa = A
		T = K
		G = cn
		U = h
		V = L
		W = N
		H = d
		goto b
	}
	fw = a3 & 2
	if fw == 0 {
		goto cT
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	fy = base.B2i32(c == fx)
	if c == fx {
		O = fy
		P = a3
		Q = c
		R = f
		E = e
		F = g
		S = i
		aa = A
		T = K
		G = cn
		U = h
		V = L
		W = N
		H = d
		goto b
	}
	co = fy
	cp = a3
	dz = cn
	goto aS
cR:
	fv = dy & 65533
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(fv)
	a3 = fv
	goto cS
cT:
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(c)
	O = fw
	P = a3
	Q = c
	R = f
	E = e
	F = g
	S = i
	aa = A
	T = K
	G = cn
	U = h
	V = L
	W = N
	H = d
	goto b
aT:
	m.StepsLeft = b - 1
	jF = Fn2415(m, g, c)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		j = co
		k = cp
		l = c
		n = f
		o = e
		p = g
		q = i
		x = A
		r = K
		s = dz
		t = L
		u = N
		v = d
		w = 10
		goto a
	}
	dA = jF
	goto aU
aV:
	aq = d + 28
	ax = 0
	goto aW
aX:
	m.StepsLeft = b - 1
	jK = Fn2527(m, a4, bu, c, f, aq)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		j = a4
		k = bu
		l = c
		n = f
		o = e
		p = cq
		q = an
		x = aA
		r = aq
		s = ax
		t = ao
		u = ap
		v = d
		w = 11
		goto a
	}
	a5 = jK
	goto aY
aZ:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if a5 != 0 {
		O = a4
		P = a5
		Q = c
		R = f
		E = e
		F = bv
		S = an
		aa = aA
		T = aq
		G = ax
		U = h
		V = ao
		W = ap
		H = d
		goto b
	}
	fz = base.B2i32(bv == 0)
	if bv == 0 {
		O = fz
		P = a5
		Q = c
		R = f
		E = e
		F = bv
		S = an
		aa = aA
		T = aq
		G = ax
		U = h
		V = ao
		W = ap
		H = d
		goto b
	}
	dD = fz
	D = bv
	goto a0
a1:
	dE = 0
	jO = m.G1
	if jO == 2 {
		goto cU
	}
	ac = D
	dG = dE
	fA = dE
cV:
	jW = m.G1
	if jW == 2 {
		goto cW
	}
	fB = dE
cX:
	j3 = m.G1
	j4 = m.G1
	if j4 != 0 {
		goto cY
	}
	j5 = m.G0
	fC = j5 - 16
	m.G0 = fC
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+16)))
	cr = fD
	bw = fC
	fE = fD & 45
cZ:
	if fE != 0 {
		goto c0
	}
	fF = 1
c1:
	if fF != 0 {
		goto c2
	}
	fJ = cr
c3:
	kf = m.G1
	if kf == 0 {
		goto c4
	}
v:
	kq = m.G1
	if kq == 1 {
		j = dD
		k = a5
		l = c
		n = f
		o = e
		p = D
		q = an
		x = aA
		r = aq
		s = ax
		t = ao
		u = ap
		v = d
		w = 12
		goto a
	}
	goto a2
cU:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 12
	jS = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = *(*int32)(unsafe.Add(a, uint32(dF)))
	jU = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	ac = jT
	dG = jU
	fA = jV
	goto cV
c5:
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = 0
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 4
	km = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ac
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(dJ)+8)) = bw
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + 12
	goto v
cW:
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ - 4
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	fB = j2
	goto cX
cY:
	cr = dG
	bw = fA
	fE = dG
	goto cZ
c0:
	fF = j3
	goto c1
c2:
	j6 = m.G1
	fG = 0
	if base.B2i32(j6 == fG)|base.B2i32(fB == fG) != 0 {
		goto c6
	}
	dH = cr
c7:
	j9 = m.G1
	if j9 != 0 {
		goto c8
	}
	if dH&2 != 0 {
		goto w
	}
	ka = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	kb = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+18)))
	m.StepsLeft = b - 1
	kd = Fn2472(m, ka, bw+8, kb, kc)
	a = m.M
	b = m.StepsLeft
	if 1 < kd {
		goto w
	}
	lF = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	ee = lF
x:
	*(*int64)(unsafe.Add(a, uint32(ac))) = ee
	dI = 4
y:
	ke = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+16)))
	fI = ke&-3520 | dI
c9:
	fJ = fI
	goto c3
c6:
	m.StepsLeft = b - 1
	j7 = Fn2471(m, ac, ac)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		goto c5
	}
	dH = j7
	goto c7
c8:
	fI = dH
	goto c9
w:
	bW = *(*float64)(unsafe.Add(a, uint32(ac)))
	if base.F64_lt(bW, float64(-9.223372036854775e+18)) != 0 {
		bf = int64(-9223372036854775807 - 1)
		goto z
	}
	if base.F64_gt(bW, float64(9.223372036854775e+18)) != 0 {
		bf = 9223372036854775807
		goto z
	}
	bf = base.I64_trunc_sat_f64_s(bW)
z:
	if base.F64_eq(bW, float64(0)) != 0 {
		ee = bf
		goto x
	}
	fH = 8
	if uint64(bf-2251799813685248) < 18442240474082181120 {
		dI = fH
		goto y
	}
	if base.I64_reinterpret_f64(bW) != base.I64_reinterpret_f64(base.F64_convert_i64_s(bf)) {
		dI = fH
		goto y
	}
	ee = bf
	goto x
c4:
	kg = fJ & 64493
	*(*uint16)(unsafe.Add(a, uint32(ac)+16)) = uint16(kg)
	m.G0 = bw + 16
	goto v
a3:
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	if dK&8 != 0 {
		goto da
	}
	ef = *(*int64)(unsafe.Add(a, uint32(D)))
	if ef == int64(-9223372036854775807-1) {
		goto db
	}
	gx = 0 - ef
	*(*int64)(unsafe.Add(a, uint32(D))) = gx
	eg = gx
A:
	bx = base.I32_extend8_s(f)
	cs = dK
	cZ = eg
	goto a4
da:
	lG = *(*float64)(unsafe.Add(a, uint32(D)))
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_neg(lG)
	eg = aA
	goto A
db:
	*(*int64)(unsafe.Add(a, uint32(D))) = 4890909195324358656
	ks = dK&62016 | 8
	*(*uint16)(unsafe.Add(a, uint32(D)+16)) = uint16(ks)
	eg = ef
	goto A
a5:
	m.StepsLeft = b - 1
	Fn2742(m, D, bx, c)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		j = bx
		k = cs
		l = c
		n = f
		o = e
		p = D
		q = an
		x = cZ
		r = aq
		s = ax
		t = ao
		u = ap
		v = d
		w = 13
		goto a
	}
	goto a6
a8:
	m.StepsLeft = b - 1
	kx = Fn2340(m, by)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		j = by
		k = dL
		l = c
		n = f
		o = e
		p = dM
		q = aD
		x = aM
		r = aE
		s = bz
		t = aF
		u = aG
		v = d
		w = 14
		goto a
	}
	af = kx
	goto a9
ba:
	fK = base.B2i32(af == 0)
	if af == 0 {
		cF = by
		cG = fK
		cH = c
		cI = f
		cJ = e
		cK = af
		cL = aD
		c2 = aM
		cM = aE
		cN = bz
		cO = h
		cP = aF
		cQ = aG
		cR = d
		goto k
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	a6 = base.B2i32(kA&144 == 0)
	bA = fK
	goto bb
bc:
	fL = kB
	goto bd
be:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(h == 15) != 0 {
		goto dc
	}
dd:
	kE = m.G1
	if kE == 0 {
		goto de
	}
	goto bf
dc:
	m.StepsLeft = b - 1
	Fn2328(m, af)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		j = a6
		k = bA
		l = c
		n = f
		o = e
		p = af
		q = aD
		x = aM
		r = aE
		s = bz
		t = aF
		u = aG
		v = d
		w = 15
		goto a
	}
	goto dd
de:
	O = a6
	P = bA
	Q = c
	R = f
	E = e
	F = af
	S = aD
	aa = aM
	T = aE
	G = 0
	U = h
	V = aF
	W = aG
	H = d
	goto b
bg:
	kG = 1
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(kG)
	O = a6
	P = bA
	Q = c
	R = f
	E = e
	F = af
	S = aD
	aa = aM
	T = aE
	G = 0
	U = h
	V = aF
	W = aG
	H = d
	goto b
bi:
	m.StepsLeft = b - 1
	kI = Fn2340(m, aH)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		j = aH
		k = bB
		l = c
		n = f
		o = e
		p = dN
		q = ct
		x = c0
		r = aI
		s = bC
		t = cu
		u = bD
		v = d
		w = 16
		goto a
	}
	ar = kI
	goto bj
bk:
	if ar == 0 {
		cF = aH
		cG = bB
		cH = c
		cI = f
		cJ = e
		cK = ar
		cL = ct
		c2 = c0
		cM = aI
		cN = bC
		cO = h
		cP = cu
		cQ = bD
		cR = d
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	cv = a7 + 2
	if cv&3 == 0 {
		a8 = cv
		goto g
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if kL == 0 {
		goto df
	}
	gn = 3
	cw = a7 + gn
	if cw&gn == 0 {
		a8 = cw
		goto g
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if kM == 0 {
		bE = cw
		goto h
	}
	cx = a7 + 4
	if cx&3 == 0 {
		a8 = cx
		goto g
	}
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if kN == 0 {
		bE = cx
		goto h
	}
	cy = a7 + 5
	if cy&3 == 0 {
		a8 = cy
		goto g
	}
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if kO == 0 {
		bE = cy
		goto h
	}
	dO = a7 + 6
	if dO&3 != 0 {
		bE = dO
		goto h
	}
	a8 = dO
g:
	fM = a8 - 5
	fN = a8 - 4
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = 4
	fP = fM + fO
	dP = fN + fO
	fQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	fR = -2139062144
	if (16843008-fQ|fQ)&fR == fR {
		fM = fP
		fN = dP
		goto dg
	}
	fS = fP
	dQ = dP
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = 1
	fU = fS + fT
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if kP != 0 {
		fS = fU
		dQ = dQ + fT
		goto dh
	}
	bE = fU
h:
	fV = bE - cv
di:
	fW = fV & 1073741823
	fX = 1
	fY = base.I32_div_s(fW-fX, int32(2))
	fZ = fY + fX
	cz = fZ
	a9 = fY
	aJ = fW
	c1 = base.I64_extend_i32_u(fZ)
	ba = a7
	goto bl
df:
	fV = 0
	goto di
bm:
	m.StepsLeft = b - 1
	kR = Fn2279(m, aH, c1)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		j = aH
		k = cz
		l = c
		n = a9
		o = e
		p = ar
		q = aJ
		x = c1
		r = aI
		s = bC
		t = ba
		u = bD
		v = d
		w = 17
		goto a
	}
	ay = kR
	goto bn
bo:
	f0 = 0
	f1 = base.B2i32(ay == f0)
	if f1 == f0 {
		goto dj
	}
	gc = f1
	gd = cz
	ge = aJ
	gf = aI
dk:
	dX = gc
	cA = gd
	cB = ge
	bT = base.I64_extend_i32_u(a9)
	cC = gf
	cD = 0
	goto bp
dj:
	f2 = 0
	if 3 <= uint32(aJ) {
		goto dl
	}
	dW = f2
	f9 = aJ
	ga = aI
dm:
	gb = dW + ay
	kV = 0
	*(*uint8)(unsafe.Add(a, uint32(gb))) = uint8(kV)
	gc = gb
	gd = dW
	ge = f9
	gf = ga
	goto dk
dl:
	dR = f2
	dS = 0
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = dS + ba
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(f3+3))))
	dT = 1
	f5 = 7
	f6 = 9
	f7 = 2
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(f3+f7))))
	kU = (int32(uint32(base.I32_extend8_s(f4<<(uint(dT)%32)))>>(uint(f5)%32))&f6+f4)&15 | (int32(uint32(base.I32_extend8_s(dU<<(uint(dT)%32)))>>(uint(f5)%32))&f6+dU)<<4
	*(*uint8)(unsafe.Add(a, uint32(dR+ay))) = uint8(kU)
	f8 = dR + dT
	dV = dS + f7
	if dV < aJ-2 {
		dR = f8
		dS = dV
		goto dn
	}
	dW = f8
	f9 = dV
	ga = dU
	goto dm
bq:
	m.StepsLeft = b - 1
	kX = Fn2327(m, ar, ay, bT, 0, 1431)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		j = dX
		k = cA
		l = c
		n = a9
		o = e
		p = ar
		q = cB
		x = bT
		r = cC
		s = cD
		t = ba
		u = ay
		v = d
		w = 18
		goto a
	}
	dY = kX
	goto br
bs:
	*(*uint8)(unsafe.Add(a, uint32(ar)+18)) = uint8(c)
	O = dY
	P = cA
	Q = c
	R = a9
	E = e
	F = ar
	S = cB
	aa = bT
	T = cC
	G = cD
	U = h
	V = ba
	W = ay
	H = d
	goto b
bu:
	bN = gg
	goto bv
bw:
	m.StepsLeft = b - 1
	k2 = Fn2340(m, bF)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		j = bF
		k = bb
		l = bc
		n = bd
		o = bG
		p = dZ
		q = bH
		x = bU
		r = bI
		s = bN
		t = bK
		u = bL
		v = bM
		w = 19
		goto a
	}
	aK = k2
	goto bx
by:
	if aK != 0 {
		k5 = 4
		*(*uint16)(unsafe.Add(a, uint32(aK)+16)) = uint16(k5)
		k6 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
		k7 = int32(*(*uint8)(unsafe.Add(a, uint32(k6)+4)))
		*(*int64)(unsafe.Add(a, uint32(aK))) = base.I64_extend_i32_u(base.B2i32(k7 == 0))
		cE = base.I32_extend8_s(bd)
		goto bz
	}
	O = bF
	P = bb
	Q = bc
	R = bd
	E = bG
	F = 0
	S = bH
	aa = bU
	T = bI
	G = bN
	U = bJ
	V = bK
	W = bL
	H = bM
	goto b
bA:
	m.StepsLeft = b - 1
	Fn2742(m, aK, cE, bc)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		j = cE
		k = bb
		l = bc
		n = bd
		o = bG
		p = aK
		q = bH
		x = bU
		r = bI
		s = bN
		t = bK
		u = bL
		v = bM
		w = 20
		goto a
	}
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	cW = G
	cX = H
	goto i
bD:
	gh = cK
	goto bE
bG:
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(X)+83)))
	bO = ld
	goto bH
bI:
	if bO != 0 {
		bQ = bO
		goto f
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(X)+84)))
	if lf != 0 {
		bQ = bO
		goto f
	}
	lg = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+83)) = uint8(lg)
	lh = *(*int32)(unsafe.Add(a, uint32(X)+220))
	if 0 < lh {
		goto do
	}
dp:
	gj = 0
	*(*uint16)(unsafe.Add(a, uint32(X)+332)) = uint16(gj)
	li = *(*int32)(unsafe.Add(a, uint32(X)+328))
	*(*int32)(unsafe.Add(a, uint32(X)+328)) = li + 1
	d8 = *(*int32)(unsafe.Add(a, uint32(X)+288))
	if d8 == gj {
		bQ = d8
		goto f
	}
	cV = d8
	goto bJ
do:
	*(*int32)(unsafe.Add(a, uint32(X)+320)) = 1
	goto dp
bK:
	m.StepsLeft = b - 1
	Fn2323(m, cV, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		j = X
		k = cV
		l = d0
		n = d1
		o = d2
		p = cS
		q = d3
		x = eh
		r = d4
		s = cT
		t = d6
		u = d7
		v = cU
		w = 21
		goto a
	}
	goto bL
bM:
	gk = *(*int32)(unsafe.Add(a, uint32(X)+288))
	*(*int32)(unsafe.Add(a, uint32(gk)+12)) = 7
	d9 = *(*int32)(unsafe.Add(a, uint32(gk)+164))
	if d9 == 0 {
		bQ = d9
		goto f
	}
	bP = d9
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = 7
	lm = *(*int32)(unsafe.Add(a, uint32(bP)+40))
	*(*int32)(unsafe.Add(a, uint32(bP)+40)) = lm + 1
	ea = *(*int32)(unsafe.Add(a, uint32(bP)+164))
	if ea != 0 {
		bP = ea
		goto dq
	}
	gl = ea
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn2391(m, cS)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		j = X
		k = bQ
		l = d0
		n = d1
		o = d2
		p = cS
		q = d3
		x = eh
		r = d4
		s = cT
		t = d6
		u = d7
		v = cU
		w = 22
		goto a
	}
	goto bP
bQ:
	gm = cT
	goto bR
bS:
	m.G0 = cX + 32
	m.StepsLeft = b
	return cW
}
func Fn2922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, fr, fs, ft, fu, fv, G, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var fF, fG, B, y, H, C, dh, di, dj, bV, bW, bX, bY, fH, fI, fJ int32
	var fK, fL, fM, fN, i, fO, fP, dk, fQ, dl, dm, f, c, L, fR, a0 int32
	var dn, ax, an, bZ, b0, fS, fT, b1, bj, b2, do, fU, dp, Y, a1, dq int32
	var dr, fV, ds, dt, b3, fW, fX, fY, du, dv, dw, ao, fZ, dx, f0, dy int32
	var f1, dz, f2, f3, f4, f5, b4, b5, a2, f6, b6, f7, b7, b8, dA, Z int32
	var bk, bl, bm, bn, bo, bp, bq, b9, ca, cb, cc, cd, ce, cf, f8, dB int32
	var dC, f9, ga, dD, gb, cg, D, E, h, d, g, e, gc, J, gd, ge int32
	var gf, br, gg, dE, gh, dF, gi, gj, gk, gl, ch, gm, gn, gp, bs, gq int32
	var dG, gr, dH, gs, gt, gu, gv, gw, dI, gx, ay, gy, gz, gA, gB, gC int32
	var gD, gE, dJ, gF, gG, gH, dK, dL, ci, gI, dM, gJ, gK, gL, gM, gN int32
	var gO, gP, gQ, gR, dN, gS, gT, gU, gV, gW, gX, gY, cj, gZ, g0, g1 int32
	var bt, g2, dO, g3, dP, g4, g5, g6, g7, g8, dQ, g9, az, ha, hb, hc int32
	var hd, he, hf, hg, dR, hh, hi, hj, dS, dT, ck, hk, dU, hl, hm, hn int32
	var ho, hp, hq, hr, hs, ht, dV, hu, hv, hw, hx, hy, hz, hA, dW, hB int32
	var a3, aA, dX, bu, a4, a5, dY, dZ, hC, hD, cl, cm, hE, d0, d1, cn int32
	var d2, hF, d3, d4, hG, bv, co, bw, N, a6, bx, hH, hI, by, hJ, d5 int32
	var hK, d6, hL, hM, hN, hO, hP, d7, hQ, aB, hR, hS, hT, hU, hV, hW int32
	var hX, d8, hY, hZ, h0, d9, ea, cp, h1, eb, h2, h3, h4, h5, h6, h7 int32
	var h8, h9, ia, ec, ib, ic, id, ie, ig, ih, ii, V, ij, ed, ee, ik int32
	var bz, ap, il, ef, eg, eh, bA, im, in, io, W, ip, ei, ej, iq, ir int32
	var cq, cr, is, it, iu, iv, ek, el, cs, aa, iw, ix, bB, iy, em, iz int32
	var iA, iB, iC, iD, iE, iF, ct, en, aC, cu, O, iG, a7, bC, eo, cv int32
	var aq, P, iH, iI, iJ, w, iK, ep, iL, ab, bD, iM, iN, iO, eq, iP int32
	var er, es, et, bE, iQ, iR, iS, cw, iT, iU, bF, iV, iW, bG, iX, iY int32
	var iZ, cx, i0, i1, i2, i3, i4, eu, ev, ew, cy, i5, i6, bH, i7, i8 int32
	var aD, bI, i9, cz, ja, bJ, ar, jb, ex, jc, jd, je, jf, jg, jh, ji int32
	var ey, ez, cA, cB, cC, jj, jk, bK, bL, jl, eA, jm, jn, eB, a8, bM int32
	var eC, aE, jo, eD, aF, R, jp, eE, jq, jr, js, cD, jt, cE, ju, jv int32
	var jw, eF, K, jx, eG, eH, F, aG, eI, aH, cF, cG, cH, z, eJ, eK int32
	var eL, jy, cI, eM, eN, eO, jz, jA, bN, cJ, cK, jB, jC, eP, jD, as int32
	var at, cL, eQ, eR, cM, cN, eS, cO, eT, eU, eV, eW, eX, jE, bO, cP int32
	var cQ, cR, cS, cT, jF, eY, jG, jH, cU, cV, aI, a9, ba, bb, au, av int32
	var jI, jJ, eZ, jK, jL, bP, jM, jN, jO, cW, jP, jQ, jR, bQ, bc, jS int32
	var jT, jU, e0, jV, bR, jW, e1, jX, jY, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, jZ, e2, j0, j1, j2, j3, j4, e3, j5, j6, aR, cX, j7, j8, j9 int32
	var ka, kb, kc, kd, cY, ke, kf, e4, kg, bd, e5, e6, kh, e7, ki, kj int32
	var kk, kl, km, cZ, kn, e8, ko, Q, c0, kp, kq, kr, ks, e9, kt, fa int32
	var c1, ku, fb, kv, kw, fc, fd, be, kx, fe, ff, fg, fh, ky, kz, kA int32
	var kB, kC, kD, fi, kE, kF, kG, kH, kI, ac, ad, ae, X, af, ag, ah int32
	var ai, kJ, kK, fj, kL, kM, kN, j, k, l, n, o, p, q, r, s int32
	var t, kO, kP, kQ, kR, kS, kT, I, kU, kV, kW int32
	var kX, aS, bf, fk, bS, c2, A, kY, c3, kZ, c4, fl, bT, c5, aT, c6 int64
	var aj, fm, fn, k0, bg, k1, c7, c8, aU, c9, bU, S, da, fo, ak, bh int64
	var aw, aV, al, u int64
	var k2, x, db, dc, dd, de, df, fp, fq, k3, aW, T, k4, aX, dg, aY float64
	var bi, aZ, am, v float64
	_, _, _, _ = hF, i1, i3, kL
	U = 0
	fr = m.G1
	if fr == 2 {
		goto A
	}
	B = l0
	y = l1
	H = l2
	C = l3
	dh = U
	di = U
	dj = U
	bV = U
	bW = U
	aS = 0
	bX = U
	bY = U
	x = float64(0)
B:
	fH = m.G1
	if fH == 2 {
		goto C
	}
	i = U
D:
	fO = m.G1
	if fO == 0 {
		goto E
	}
	dm = U
	f = dh
	c = di
	L = dj
F:
	fR = m.G1
	if fR == 0 {
		goto G
	}
	b9 = B
	ca = y
	cb = L
	cc = bV
	cd = bW
	c2 = aS
	ce = bX
	cf = bY
H:
	f8 = m.G1
	dB = 0
	if base.B2i32(f8 == dB)|base.B2i32(i == dB) != 0 {
		goto I
	}
	dD = b9
J:
	gb = m.G1
	if gb == 0 {
		goto b
	}
	cg = dD
	D = ca
	E = cb
	h = cc
	d = cd
	A = c2
	g = ce
	e = cf
n:
	gc = m.G1
	if gc != 0 {
		goto K
	}
	J = h & 15
L:
	gd = m.G1
	if gd == 0 {
		goto M
	}
	br = J
N:
	gg = m.G1
	if br != 0 {
		goto O
	}
	dE = 1
P:
	if dE != 0 {
		goto Q
	}
R:
	gk = m.G1
	if gk == 0 {
		goto S
	}
	ch = br
T:
	gm = m.G1
	if gm == 0 {
		goto U
	}
	bs = ch
V:
	gq = m.G1
	if bs != 0 {
		goto W
	}
	dG = 1
X:
	if dG != 0 {
		goto Y
	}
Z:
	gX = m.G1
	if gX == 0 {
		goto aa
	}
	cj = bs
ab:
	gZ = m.G1
	if gZ == 0 {
		goto ac
	}
	bt = cj
ad:
	g2 = m.G1
	if bt != 0 {
		goto ae
	}
	dO = 1
af:
	if dO != 0 {
		goto ag
	}
ah:
	hz = m.G1
	if hz == 0 {
		goto ai
	}
	dW = bt
aj:
	hB = m.G1
	if hB == 0 {
		goto ak
	}
	bw = dW
	N = D
	a6 = C
	bx = E
al:
	hH = m.G1
	if hH == 0 {
		goto am
	}
	by = bw
	bg = A
an:
	hJ = m.G1
	if by != 0 {
		goto ao
	}
	d5 = 1
ap:
	if d5 != 0 {
		goto aq
	}
ar:
	ih = m.G1
	if ih == 0 {
		goto as
	}
	V = by
	c8 = bg
at:
	ij = m.G1
	if ij == 0 {
		goto au
	}
	bz = a6
	ap = bx
av:
	il = m.G1
	if il == 0 {
		goto aw
	}
	bA = bz
	aU = c8
ax:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(i == 5) != 0 {
		goto ay
	}
	W = f
az:
	ip = m.G1
	if ip == 0 {
		goto aA
	}
	cq = V
	cr = bA
aB:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(i == 6) != 0 {
		goto aC
	}
aD:
	iu = m.G1
	if iu == 0 {
		goto aE
	}
	ek = W
aF:
	el = cq
	cs = cr
	aa = ek
	c9 = aU
aG:
	iw = m.G1
	if iw == 0 {
		goto aH
	}
	bB = el
	aW = x
aI:
	iy = m.G1
	if bB != 0 {
		goto aJ
	}
	em = 1
aK:
	if em != 0 {
		goto aL
	}
aM:
	iC = m.G1
	if iC == 0 {
		goto aN
	}
o:
	iE = m.G1
	if iE == 0 {
		goto aO
	}
	ct = bB
	en = N
	aC = cs
	cu = aa
	O = ap
	bU = c9
	T = aW
aP:
	iG = m.G1
	if iG == 0 {
		goto aQ
	}
	cv = ct
	aq = en
	P = cu
	S = bU
aR:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(i == 8) != 0 {
		goto aS
	}
	w = cv
aT:
	iK = m.G1
	if iK == 0 {
		goto aU
	}
	ab = aq
	bD = aC
aV:
	iM = m.G1
	if iM == 0 {
		goto aW
	}
	bE = bD
aX:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(i == 9) != 0 {
		goto aY
	}
aZ:
	iS = m.G1
	if iS == 0 {
		aD = bE
		bI = P
		goto j
	}
	cw = bE
p:
	iT = m.G1
	if iT == 0 {
		goto a0
	}
	bF = cw
a1:
	iV = m.G1
	if iV == 0 {
		goto a2
	}
	bG = bF
a3:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(i == 10) != 0 {
		goto a4
	}
	cx = P
a5:
	i0 = m.G1
	if i0 == 0 {
		goto a6
	}
	ev = bG
a7:
	ew = ev
	cy = cx
a8:
	i5 = m.G1
	if i5 == 0 {
		goto a9
	}
	bH = ew
ba:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(i == 11) != 0 {
		goto bb
	}
bc:
	aD = bH
	bI = cy
j:
	i9 = m.G1
	if i9 == 0 {
		goto bd
	}
	bJ = w
	ar = bI
	aX = T
be:
	jb = m.G1
	if bJ != 0 {
		goto bf
	}
	ex = 1
bg:
	if ex != 0 {
		goto bh
	}
bi:
	jf = m.G1
	if jf == 0 {
		goto bj
	}
q:
	jh = m.G1
	if jh == 0 {
		goto bk
	}
	ey = bJ
	ez = ab
	cA = aD
	cB = ar
	cC = O
	da = S
	dg = aX
bl:
	jj = m.G1
	if jj == 0 {
		goto bm
	}
	bK = ey
	bL = ez
bn:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(i == 13) != 0 {
		goto bo
	}
bp:
	jn = m.G1
	if jn == 0 {
		goto b
	}
	eB = bK
	a8 = bL
	bM = cA
	eC = cB
	aE = cC
	fo = da
	aY = dg
bq:
	jo = m.G1
	if jo == 0 {
		goto br
	}
	aF = eB
	R = eC
	ak = fo
bs:
	jp = m.G1
	if aF != 0 {
		goto bt
	}
	eE = 1
bu:
	if eE != 0 {
		goto bv
	}
	cE = bM
bw:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(i == 15) != 0 {
		goto bx
	}
	eF = cE
by:
	K = eF
bz:
	jx = m.G1
	if jx == 0 {
		goto bA
	}
	bO = aF
	cP = a8
	cQ = aE
	cR = h
	cS = g
	cT = e
bB:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(i == 16) != 0 {
		goto bC
	}
bD:
	jH = m.G1
	if jH == 0 {
		goto b
	}
	cU = bO
	cV = cP
	aI = K
	a9 = R
	ba = cQ
	bb = cR
	bh = ak
	au = cS
	av = cT
	bi = aY
bE:
	jI = m.G1
	if jI == 0 {
		goto bF
	}
	bP = cU
bG:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(i == 17) != 0 {
		goto bH
	}
bI:
	jO = m.G1
	if jO == 0 {
		goto b
	}
	cW = bP
r:
	jP = m.G1
	if jP == 0 {
		goto bJ
	}
	bQ = cW
	bc = cV
bK:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(i == 18) != 0 {
		goto bL
	}
	e0 = bQ
bM:
	jV = m.G1
	if jV != 0 {
		goto bN
	}
	bR = c + 16
bO:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(i == 19) != 0 {
		goto bP
	}
bQ:
	jY = m.G1
	if jY == 0 {
		goto b
	}
	aJ = bR
	aK = bc
	aL = aI
	aM = a9
	aN = ba
	aO = bb
	aV = bh
	aP = au
	aQ = av
	aZ = bi
g:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(i == 20) != 0 {
		goto bR
	}
bS:
	kI = m.G1
	if kI == 0 {
		goto b
	}
	ac = aJ
	ad = aK
	ae = aL
	X = aM
	af = aN
	ag = aO
	al = aV
	ah = aP
	ai = aQ
	am = aZ
c:
	kJ = m.G1
	if kJ == 0 {
		goto bT
	}
bU:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(i == 21) != 0 {
		goto bV
	}
b:
	kN = m.G1
	if kN == 0 {
		goto bW
	}
bX:
	m.StepsLeft = b
	return
A:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 60
	fv = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(G)))
	fx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(G)+16))
	fB = *(*int32)(unsafe.Add(a, uint32(G)+20))
	fC = *(*int32)(unsafe.Add(a, uint32(G)+24))
	fD = *(*int32)(unsafe.Add(a, uint32(G)+28))
	kX = *(*int64)(unsafe.Add(a, uint32(G)+32))
	fE = *(*int32)(unsafe.Add(a, uint32(G)+40))
	fF = *(*int32)(unsafe.Add(a, uint32(G)+44))
	k2 = *(*float64)(unsafe.Add(a, uint32(G)+48))
	fG = *(*int32)(unsafe.Add(a, uint32(G)+56))
	B = fw
	y = fx
	H = fy
	C = fz
	dh = fA
	di = fB
	dj = fC
	bV = fG
	bW = fD
	aS = kX
	bX = fE
	bY = fF
	x = k2
	goto B
a:
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = t
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 4
	kT = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = s
	*(*float64)(unsafe.Add(a, uint32(I)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = p
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW + 60
	m.StepsLeft = b
	return
C:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	i = fN
	goto D
E:
	fP = m.G0
	dk = fP - 208
	m.G0 = dk
	fQ = *(*int32)(unsafe.Add(a, uint32(H)))
	dl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dm = base.B2i32(uint32(dl) <= uint32(y))
	f = fQ
	c = dk
	L = dl
	goto F
G:
	if dm != 0 {
		bk = B
		bl = y
		bm = L
		bn = bV
		bo = bW
		bS = aS
		bp = bX
		bq = bY
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(B)))
	ax = dn + y
	an = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bZ = int32(uint32(an) >> 4)
	if 192 <= uint32(an) {
		goto bY
	}
	b1 = bZ
	bj = 1
bZ:
	bf = base.I64_extend_i32_u(bj) + (base.I64_extend_i32_u(y) + base.I64_extend_i32_u(b1)&255)
	b2 = base.B2i32(uint64(bf) <= uint64(base.I64_extend_i32_u(L)))
	if b2 == 0 {
		goto b0
	}
b1:
	dp = b1 & 255
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dp
	cg = dp
	D = b2
	E = L
	h = an
	d = a0
	A = bf
	g = bj
	e = ax
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = 1
	b9 = bk
	ca = bl
	cb = bm
	cc = bn
	cd = bo
	c2 = bS
	ce = bp
	cf = bq
	goto H
b2:
	Y = c + 12
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	switch bZ - 13 {
	case 0:
		goto b3
	case 1:
		goto b4
	default:
	}
	du = y + 8
	if uint32(a1) <= uint32(du) {
		goto b5
	}
	dw = *(*int32)(unsafe.Add(a, uint32(B)))
	ao = dw + y
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(ao+1))))
	if fZ != 0 {
		goto b6
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+2))))
	if f0 != 0 {
		goto b7
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+3))))
	if f1 != 0 {
		goto b8
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+4))))
	if f2 != 0 {
		b7 = 0
		b8 = 0
		goto s
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+6))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+5))))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+7))))
	b4 = f3<<16 | f4<<24 | f5<<8
	b5 = du + dw
	a2 = 9
t:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	b6 = b4 | f6
	fk = base.I64_extend_i32_u(a2) + (base.I64_extend_i32_u(b6) + base.I64_extend_i32_u(y))
	if uint64(fk) <= uint64(base.I64_extend_i32_u(a1)) {
		b7 = a2
		b8 = b6
		goto s
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if uint64(base.I64_extend_i32_u(a1-f7)) < uint64(fk) {
		goto k
	}
	b7 = a2
	b8 = b6
s:
	*(*int32)(unsafe.Add(a, uint32(Y))) = b8
	Z = b7
f:
	if Z != 0 {
		cg = B
		D = y
		E = Y
		h = an
		d = a0
		A = aS
		g = Z
		e = ax
		goto n
	}
	bk = B
	bl = y
	bm = Y
	bn = an
	bo = a0
	bS = aS
	bp = Z
	bq = ax
	goto h
bY:
	if bZ != 12 {
		goto b2
	}
	b0 = y + 1
	fS = base.B2i32(uint32(L) <= uint32(b0))
	if uint32(L) <= uint32(b0) {
		bk = B
		bl = y
		bm = L
		bn = an
		bo = a0
		bS = aS
		bp = fS
		bq = ax
		goto h
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(b0+dn))))
	b1 = fT
	bj = 2
	goto bZ
b0:
	do = *(*int32)(unsafe.Add(a, uint32(B)+40))
	fU = base.B2i32(uint64(base.I64_extend_i32_u(L-do)) < uint64(bf))
	if uint64(base.I64_extend_i32_u(L-do)) < uint64(bf) {
		bk = fU
		bl = b2
		bm = L
		bn = an
		bo = a0
		bS = bf
		bp = bj
		bq = ax
		goto h
	}
	goto b1
k:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = dA
	Z = dA
	goto f
b4:
	ds = y + 4
	if uint32(a1) <= uint32(ds) {
		goto k
	}
	dt = *(*int32)(unsafe.Add(a, uint32(B)))
	b3 = dt + y
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(b3+2))))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(b3+1))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(b3+3))))
	b4 = fW<<16 | fX<<24 | fY<<8
	b5 = ds + dt
	a2 = 5
	goto t
b3:
	dq = y + 2
	if uint32(a1) <= uint32(dq) {
		goto k
	}
	dr = *(*int32)(unsafe.Add(a, uint32(B)))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(y+dr+1))))
	b4 = fV << 8
	b5 = dr + dq
	a2 = 3
	goto t
b5:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = dv
	Z = dv
	goto f
b6:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = dx
	Z = dx
	goto f
b7:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = dy
	Z = dy
	goto f
b8:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = dz
	Z = dz
	goto f
I:
	dC = 1
	m.StepsLeft = b - 1
	f9 = Fn2327(m, f, 25314026, -1, dC, -1)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == dC {
		j = b9
		k = ca
		l = C
		n = f
		o = cb
		p = cc
		q = cd
		u = c2
		r = ce
		s = cf
		v = x
		t = 0
		goto a
	}
	dD = f9
	goto J
K:
	J = cg
	goto L
M:
	switch J {
	case 0:
	case 1:
		ch = J
		goto T
	case 2:
		cj = J
		goto ab
	case 3, 4:
		dW = J
		goto aj
	case 5, 6:
		ct = J
		en = D
		aC = C
		cu = f
		O = E
		bU = A
		T = x
		goto aP
	case 7, 10:
		ey = J
		ez = D
		cA = C
		cB = f
		cC = E
		da = A
		dg = x
		goto bl
	case 8, 9:
		eB = J
		a8 = D
		bM = C
		eC = f
		aE = E
		fo = A
		aY = x
		goto bq
	case 11, 12:
		cU = J
		cV = D
		aI = C
		a9 = f
		ba = E
		bb = h
		bh = A
		au = g
		av = e
		bi = x
		goto bE
	default:
		ac = J
		ad = D
		ae = C
		X = f
		af = E
		ag = h
		al = A
		ah = g
		ai = e
		am = x
		goto c
	}
	ge = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ge != 0 {
		ac = J
		ad = D
		ae = C
		X = f
		af = E
		ag = h
		al = A
		ah = g
		ai = e
		am = x
		goto c
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	br = base.B2i32(gf&144 == 0)
	goto N
O:
	dE = gg
	goto P
Q:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(i == 1) != 0 {
		goto b9
	}
ca:
	gj = m.G1
	if gj == 0 {
		goto b
	}
	goto R
b9:
	m.StepsLeft = b - 1
	Fn2328(m, f)
	a = m.M
	b = m.StepsLeft
	dF = 1
	gi = m.G1
	if gi == dF {
		j = br
		k = D
		l = C
		n = f
		o = E
		p = h
		q = d
		u = A
		r = g
		s = e
		v = x
		t = dF
		goto a
	}
	goto ca
S:
	gl = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(gl)
	goto b
U:
	gn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gn != 0 {
		ac = ch
		ad = D
		ae = C
		X = f
		af = E
		ag = h
		al = A
		ah = g
		ai = e
		am = x
		goto c
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	bs = base.B2i32(gp&144 == 0)
	goto V
W:
	dG = gq
	goto X
Y:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(i == 2) != 0 {
		goto cb
	}
cc:
	gW = m.G1
	if gW == 0 {
		goto b
	}
	goto Z
cb:
	dH = 0
	gs = m.G1
	if gs == 2 {
		goto cd
	}
	ay = f
	c3 = 1
ce:
	gy = m.G1
	if gy == 2 {
		goto cf
	}
	dJ = dH
cg:
	gF = m.G1
	gG = m.G1
	if gG != 0 {
		goto ch
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+17)))
	dK = base.B2i32(gH&144 == 0)
ci:
	if dK != 0 {
		goto cj
	}
	dL = 1
ck:
	ci = 0
	gI = m.G1
	if base.B2i32(gI == ci)|base.B2i32(dJ == ci) != 0 {
		goto cl
	}
	dM = ci
cm:
	if dM != 0 {
		goto cn
	}
co:
	gK = m.G1
	if gK == 0 {
		goto cp
	}
u:
	gV = m.G1
	if gV == 1 {
		j = bs
		k = D
		l = C
		n = f
		o = E
		p = h
		q = d
		u = A
		r = g
		s = e
		v = x
		t = 2
		goto a
	}
	goto cc
cd:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 12
	gw = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(dI)))
	kY = *(*int64)(unsafe.Add(a, uint32(dI)+4))
	ay = gx
	c3 = kY
	goto ce
cq:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = 0
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = ay
	*(*int64)(unsafe.Add(a, uint32(dN)+4)) = c3
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 12
	goto u
cf:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	dJ = gE
	goto cg
ch:
	dK = dH
	goto ci
cj:
	dL = gF
	goto ck
cl:
	dM = dL
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn2328(m, ay)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		goto cq
	}
	goto co
cp:
	gL = 4
	*(*uint16)(unsafe.Add(a, uint32(ay)+16)) = uint16(gL)
	*(*int64)(unsafe.Add(a, uint32(ay))) = c3
	goto u
aa:
	gY = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(gY)
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	goto b
ac:
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g0 != 0 {
		ac = cj
		ad = D
		ae = C
		X = f
		af = E
		ag = h
		al = A
		ah = g
		ai = e
		am = x
		goto c
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	bt = base.B2i32(g1&144 == 0)
	goto ad
ae:
	dO = g2
	goto af
ag:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(i == 3) != 0 {
		goto cr
	}
cs:
	hy = m.G1
	if hy == 0 {
		goto b
	}
	goto ah
cr:
	dP = 0
	g4 = m.G1
	if g4 == 2 {
		goto ct
	}
	az = f
	c4 = 0
cu:
	ha = m.G1
	if ha == 2 {
		goto cv
	}
	dR = dP
cw:
	hh = m.G1
	hi = m.G1
	if hi != 0 {
		goto cx
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(az)+17)))
	dS = base.B2i32(hj&144 == 0)
cy:
	if dS != 0 {
		goto cz
	}
	dT = 1
cA:
	ck = 0
	hk = m.G1
	if base.B2i32(hk == ck)|base.B2i32(dR == ck) != 0 {
		goto cB
	}
	dU = ck
cC:
	if dU != 0 {
		goto cD
	}
cE:
	hm = m.G1
	if hm == 0 {
		goto cF
	}
v:
	hx = m.G1
	if hx == 1 {
		j = bt
		k = D
		l = C
		n = f
		o = E
		p = h
		q = d
		u = A
		r = g
		s = e
		v = x
		t = 3
		goto a
	}
	goto cs
ct:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 12
	g8 = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(g8)))
	g9 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	kZ = *(*int64)(unsafe.Add(a, uint32(dQ)+4))
	az = g9
	c4 = kZ
	goto cu
cG:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = 0
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = az
	*(*int64)(unsafe.Add(a, uint32(dV)+4)) = c4
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 12
	goto v
cv:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	dR = hg
	goto cw
cx:
	dS = dP
	goto cy
cz:
	dT = hh
	goto cA
cB:
	dU = dT
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn2328(m, az)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		goto cG
	}
	goto cE
cF:
	hn = 4
	*(*uint16)(unsafe.Add(a, uint32(az)+16)) = uint16(hn)
	*(*int64)(unsafe.Add(a, uint32(az))) = c4
	goto v
ai:
	hA = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(hA)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto b
ak:
	a3 = g + e
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dX = c + 144
	fl = 0
	if aA == 0 {
		goto cH
	}
	bu = 2
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a5 = base.B2i32(a4 == 43) | base.B2i32(a4 == 45)
	dY = a5 | bu
	if uint32(aA) <= uint32(dY) {
		goto l
	}
	dZ = a3 + a5
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if hC != 48 {
		goto l
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+1)))
	if hD|32 != 120 {
		goto l
	}
	bT = fl
	cl = dY
	db = float64(1)
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a3+cl))))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[13]))))
	if hE&8 == 0 {
		bv = bu
		goto i
	}
	if 1152921504606846976 <= uint64(bT) {
		goto cJ
	}
	c5 = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(cm<<1))>>7)&9+cm)&15) | bT<<4
	dc = db
cK:
	d0 = cl + 1
	if uint32(d0) < uint32(aA) {
		bT = c5
		cl = d0
		db = dc
		goto cI
	}
	aj = c5
	df = dc
cL:
	if base.F64_gt(df, float64(1)) == 0 {
		goto cM
	}
cN:
	fp = base.F64_mul(df, base.F64_convert_i64_u(aj))
	if a4 != 45 {
		goto cO
	}
	fq = base.F64_neg(fp)
cP:
	*(*float64)(unsafe.Add(a, uint32(dX))) = fq
	co = 1
w:
	bw = aA
	N = a3
	a6 = co
	bx = dX
	goto al
cH:
	co = 2
	goto w
i:
	co = bv
	goto w
l:
	if uint32(aA) <= uint32(a5) {
		bv = bu
		goto i
	}
	d1 = aA - a5
	aT = fl
	cn = a3 + a5
	dd = float64(1)
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if uint32((d2-58)&255) < 246 {
		bv = bu
		goto i
	}
	hF = base.B2i32(uint64(aT) < 1152921504606846976)
	if uint64(aT) < 1152921504606846976 {
		goto cR
	}
	de = base.F64_mul(dd, float64(10))
cS:
	if uint64(aT) < 1152921504606846976 {
		goto cT
	}
	c6 = aT
cU:
	d3 = 1
	d4 = d1 - d3
	if d4 != 0 {
		d1 = d4
		aT = c6
		cn = cn + d3
		dd = de
		goto cQ
	}
	aj = c6
	df = de
	goto cL
cJ:
	c5 = bT
	dc = base.F64_mul(db, float64(16))
	goto cK
cR:
	de = dd
	goto cS
cT:
	c6 = aT*10 + base.I64_extend_i32_u(d2)&255 - 48
	goto cU
x:
	if aj == int64(-9223372036854775807-1) {
		goto cV
	}
	fm = 0 - aj
cW:
	if a4 != 45 {
		goto cX
	}
	fn = fm
cY:
	*(*int64)(unsafe.Add(a, uint32(c+16))) = fn
	bv = 0
	goto i
cM:
	hG = base.B2i32(a4 != 45)
	if 0 <= aj {
		goto x
	}
	if hG|base.B2i32(aj != int64(-9223372036854775807-1)) == 0 {
		goto x
	}
	goto cN
cO:
	fq = fp
	goto cP
cV:
	fm = aj
	goto cW
cX:
	fn = aj
	goto cY
am:
	switch a6 {
	case 0:
	case 1:
		V = bw
		c8 = A
		goto at
	default:
		ac = bw
		ad = N
		ae = a6
		X = f
		af = bx
		ag = h
		al = A
		ah = g
		ai = e
		am = x
		goto c
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	by = base.B2i32(hI&144 == 0)
	bg = k0
	goto an
ao:
	d5 = hJ
	goto ap
aq:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(i == 4) != 0 {
		goto cZ
	}
c0:
	ig = m.G1
	if ig == 0 {
		goto b
	}
	goto ar
cZ:
	d6 = 0
	hL = m.G1
	if hL == 2 {
		goto c1
	}
	aB = f
	c7 = bg
c2:
	hR = m.G1
	if hR == 2 {
		goto c3
	}
	d8 = d6
c4:
	hY = m.G1
	hZ = m.G1
	if hZ != 0 {
		goto c5
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+17)))
	d9 = base.B2i32(h0&144 == 0)
c6:
	if d9 != 0 {
		goto c7
	}
	ea = 1
c8:
	cp = 0
	h1 = m.G1
	if base.B2i32(h1 == cp)|base.B2i32(d8 == cp) != 0 {
		goto c9
	}
	eb = cp
da:
	if eb != 0 {
		goto db
	}
dc:
	h3 = m.G1
	if h3 == 0 {
		goto dd
	}
y:
	ie = m.G1
	if ie == 1 {
		j = by
		k = N
		l = a6
		n = f
		o = bx
		p = h
		q = d
		u = bg
		r = g
		s = e
		v = x
		t = 4
		goto a
	}
	goto c0
c1:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 12
	hP = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(d7)))
	k1 = *(*int64)(unsafe.Add(a, uint32(d7)+4))
	aB = hQ
	c7 = k1
	goto c2
de:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = 0
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = aB
	*(*int64)(unsafe.Add(a, uint32(ec)+4)) = c7
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 12
	goto y
c3:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	d8 = hX
	goto c4
c5:
	d9 = d6
	goto c6
c7:
	ea = hY
	goto c8
c9:
	eb = ea
	goto da
db:
	m.StepsLeft = b - 1
	Fn2328(m, aB)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		goto de
	}
	goto dc
dd:
	h4 = 4
	*(*uint16)(unsafe.Add(a, uint32(aB)+16)) = uint16(h4)
	*(*int64)(unsafe.Add(a, uint32(aB))) = c7
	goto y
as:
	ii = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(ii)
	*(*int64)(unsafe.Add(a, uint32(f))) = bg
	goto b
au:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	ee = base.B2i32(ed == 45) | base.B2i32(ed == 43) + N
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	bz = base.B2i32(ik != 48)
	ap = ee
	goto av
aw:
	if bz == 0 {
		goto df
	}
	eh = bz
dg:
	bA = eh
	aU = base.I64_extend_i32_s(V) + 1
	goto ax
df:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	eg = base.B2i32(ef|32 == 120)
	if ef|32 == 120 {
		el = V
		cs = eg
		aa = f
		c9 = c8
		goto aG
	}
	eh = eg
	goto dg
ay:
	m.StepsLeft = b - 1
	in = Fn2279(m, d, aU)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		j = V
		k = N
		l = bA
		n = f
		o = ap
		p = h
		q = d
		u = aU
		r = g
		s = e
		v = x
		t = 5
		goto a
	}
	W = in
	goto az
aA:
	if W == 0 {
		aJ = V
		aK = N
		aL = bA
		aM = W
		aN = ap
		aO = h
		aV = aU
		aP = g
		aQ = e
		aZ = x
		goto g
	}
	ei = 0
	ej = base.B2i32(V == ei)
	if ej == ei {
		goto dh
	}
di:
	iq = 0
	*(*uint8)(unsafe.Add(a, uint32(V+W))) = uint8(iq)
	m.StepsLeft = b - 1
	ir = Fn2588(m, W, c+144)
	a = m.M
	b = m.StepsLeft
	cq = ir
	cr = ej
	goto aB
dh:
	base.MemoryCopy(m, W, N, V)
	goto di
aC:
	m.StepsLeft = b - 1
	Fn2281(m, d, W)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		j = cq
		k = N
		l = cr
		n = W
		o = ap
		p = h
		q = d
		u = aU
		r = g
		s = e
		v = x
		t = 6
		goto a
	}
	goto aD
aE:
	iv = *(*int32)(unsafe.Add(a, uint32(H)))
	ek = iv
	goto aF
aH:
	k3 = *(*float64)(unsafe.Add(a, uint32(c)+144))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+17)))
	bB = base.B2i32(ix&144 == 0)
	aW = k3
	goto aI
aJ:
	em = iy
	goto aK
aL:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(i == 7) != 0 {
		goto dj
	}
dk:
	iB = m.G1
	if iB == 0 {
		goto o
	}
	goto aM
dj:
	m.StepsLeft = b - 1
	Fn2328(m, aa)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		j = bB
		k = N
		l = cs
		n = aa
		o = ap
		p = h
		q = d
		u = c9
		r = g
		s = e
		v = aW
		t = 7
		goto a
	}
	goto dk
aN:
	iD = 1
	*(*uint16)(unsafe.Add(a, uint32(aa)+16)) = uint16(iD)
	goto o
aO:
	if base.F64_ne(aW, aW) != 0 {
		goto b
	}
	iF = 8
	*(*uint16)(unsafe.Add(a, uint32(aa)+16)) = uint16(iF)
	*(*float64)(unsafe.Add(a, uint32(aa))) = aW
	goto b
aQ:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a7 == 0 {
		ac = ct
		ad = a7
		ae = aC
		X = cu
		af = O
		ag = h
		al = bU
		ah = g
		ai = e
		am = T
		goto c
	}
	bC = g + e
	eo = base.B2i32(bC == 0)
	if bC == 0 {
		aJ = eo
		aK = a7
		aL = aC
		aM = bC
		aN = O
		aO = h
		aV = bU
		aP = g
		aQ = e
		aZ = T
		goto g
	}
	cv = eo
	aq = a7
	P = bC
	S = base.I64_extend_i32_s(a7) + 1
	goto aR
aS:
	m.StepsLeft = b - 1
	iI = Fn2279(m, d, S)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		j = cv
		k = aq
		l = aC
		n = P
		o = O
		p = h
		q = d
		u = S
		r = g
		s = e
		v = T
		t = 8
		goto a
	}
	w = iI
	goto aT
aU:
	if w == 0 {
		aJ = w
		aK = aq
		aL = aC
		aM = P
		aN = O
		aO = h
		aV = S
		aP = g
		aQ = e
		aZ = T
		goto g
	}
	if aq != 0 {
		goto dl
	}
dm:
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(w+aq))) = uint8(ep)
	m.StepsLeft = b - 1
	iL = Fn2588(m, w, c+16)
	a = m.M
	b = m.StepsLeft
	ab = iL
	bD = base.B2i32(d == ep)
	goto aV
dl:
	base.MemoryCopy(m, w, P, aq)
	goto dm
aW:
	if bD != 0 {
		cw = bD
		goto p
	}
	iN = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(iN) <= uint32(w) {
		goto dn
	}
	iO = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(iO) <= uint32(w) {
		goto do
	}
	iP = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(w) < uint32(iP)) {
		er = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(w))) = er
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = w
		aD = er
		bI = P
		goto j
	}
dn:
	es = *(*int32)(unsafe.Add(a, uint32(d)+552))
	et = base.B2i32(es == 0)
	if es == 0 {
		cw = et
		goto p
	}
	bE = et
	goto aX
do:
	eq = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(w))) = eq
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = w
	aD = eq
	bI = P
	goto j
aY:
	m.StepsLeft = b - 1
	Fn2254(m, d, w)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		j = w
		k = ab
		l = bE
		n = P
		o = O
		p = h
		q = d
		u = S
		r = g
		s = e
		v = T
		t = 9
		goto a
	}
	goto aZ
a0:
	iU = *(*int32)(unsafe.Add(a, _consts[14]))
	bF = base.B2i32(iU == 0)
	goto a1
a2:
	if bF != 0 {
		ew = bF
		cy = P
		goto a8
	}
	iW = *(*int32)(unsafe.Add(a, _consts[15]))
	bG = iW
	goto a3
a4:
	m.StepsLeft = b - 1
	iY = m.T0[bG].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		j = w
		k = ab
		l = bG
		n = P
		o = O
		p = h
		q = d
		u = S
		r = g
		s = e
		v = T
		t = 10
		goto a
	}
	cx = iY
	goto a5
a6:
	i1 = 28480744
	i2 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = i2 - cx
	i3 = 28480780
	i4 = *(*int32)(unsafe.Add(a, _consts[17]))
	eu = i4 - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = eu
	ev = eu
	goto a7
a9:
	i6 = *(*int32)(unsafe.Add(a, _consts[18]))
	bH = i6
	goto ba
bb:
	m.StepsLeft = b - 1
	m.T0[bH].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		j = w
		k = ab
		l = bH
		n = cy
		o = O
		p = h
		q = d
		u = S
		r = g
		s = e
		v = T
		t = 11
		goto a
	}
	goto bc
bd:
	cz = *(*int32)(unsafe.Add(a, uint32(H)))
	if ab <= 0 {
		ac = w
		ad = ab
		ae = aD
		X = cz
		af = O
		ag = h
		al = S
		ah = g
		ai = e
		am = T
		goto c
	}
	k4 = *(*float64)(unsafe.Add(a, uint32(c)+16))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+17)))
	bJ = base.B2i32(ja&144 == 0)
	ar = cz
	aX = k4
	goto be
bf:
	ex = jb
	goto bg
bh:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(i == 12) != 0 {
		goto dp
	}
dq:
	je = m.G1
	if je == 0 {
		goto q
	}
	goto bi
dp:
	m.StepsLeft = b - 1
	Fn2328(m, ar)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		j = bJ
		k = ab
		l = aD
		n = ar
		o = O
		p = h
		q = d
		u = S
		r = g
		s = e
		v = aX
		t = 12
		goto a
	}
	goto dq
bj:
	jg = 1
	*(*uint16)(unsafe.Add(a, uint32(ar)+16)) = uint16(jg)
	goto q
bk:
	if base.F64_ne(aX, aX) != 0 {
		goto b
	}
	ji = 8
	*(*uint16)(unsafe.Add(a, uint32(ar)+16)) = uint16(ji)
	*(*float64)(unsafe.Add(a, uint32(ar))) = aX
	goto b
bm:
	jk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = g + e
	bL = jk
	goto bn
bo:
	eA = 1
	m.StepsLeft = b - 1
	Fn2412(m, H, bK, bL, eA, -1)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == eA {
		j = bK
		k = bL
		l = cA
		n = cB
		o = cC
		p = h
		q = d
		u = da
		r = g
		s = e
		v = dg
		t = 13
		goto a
	}
	goto bp
br:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = base.B2i32(d == 0)
	R = eD
	ak = base.I64_extend_i32_u(eD) + 1
	goto bs
bt:
	eE = jp
	goto bu
bv:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(i == 14) != 0 {
		goto dr
	}
	cD = bM
ds:
	jt = m.G1
	if jt == 0 {
		K = cD
		goto bz
	}
	cE = cD
	goto bw
dr:
	m.StepsLeft = b - 1
	jr = Fn2279(m, d, ak)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		j = aF
		k = a8
		l = bM
		n = R
		o = aE
		p = h
		q = d
		u = ak
		r = g
		s = e
		v = aY
		t = 14
		goto a
	}
	cD = jr
	goto ds
bx:
	m.StepsLeft = b - 1
	jv = Fn2263(m, ak)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		j = aF
		k = a8
		l = cE
		n = R
		o = aE
		p = h
		q = d
		u = ak
		r = g
		s = e
		v = aY
		t = 15
		goto a
	}
	eF = jv
	goto by
bA:
	if K == 0 {
		aJ = aF
		aK = a8
		aL = K
		aM = R
		aN = aE
		aO = h
		aV = ak
		aP = g
		aQ = e
		aZ = aY
		goto g
	}
	eG = 0
	if R != 0 {
		goto dt
	}
	cO = eG
	eT = aE
	eU = h
	eV = g
	eW = e
du:
	eX = cO + K
	jE = 0
	*(*uint8)(unsafe.Add(a, uint32(eX))) = uint8(jE)
	bO = cO
	cP = eX
	cQ = eT
	cR = eU
	cS = eV
	cT = eW
	goto bB
dt:
	eH = g + e
	F = eG
	aG = 0
	eI = h
	aH = e
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = aG + eH
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if cG == 92 {
		goto dw
	}
	*(*uint8)(unsafe.Add(a, uint32(F+K))) = uint8(cG)
	cL = F + 1
	eQ = aG
	eR = cG
	cM = eI
	cN = aH
dx:
	eS = eQ + 1
	if uint32(eS) < uint32(R) {
		F = cL
		aG = eS
		eI = cM
		aH = cN
		goto dv
	}
	cO = cL
	eT = eR
	eU = cM
	eV = eH
	eW = cN
	goto du
dw:
	m.StepsLeft = b - 1
	cH = Fn2936(m, cF, R-aG, c+16)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z == 0 {
		goto dy
	}
	if 127 < uint32(z) {
		goto dz
	}
m:
	*(*uint8)(unsafe.Add(a, uint32(F+K))) = uint8(z)
	as = F + 1
	at = aH
d:
	cL = as
	eQ = aG + cH - 1
	eR = z
	cM = cH
	cN = at
	goto dx
dz:
	if uint32(z) <= 2047 {
		goto dA
	}
	if uint32(z) <= 65535 {
		goto dB
	}
	if z == 629145 {
		as = F
		at = aH
		goto d
	}
	bN = F + K
	cJ = 63
	cK = 128
	jB = z&cJ | cK
	*(*uint8)(unsafe.Add(a, uint32(bN+3))) = uint8(jB)
	jC = int32(uint32(z)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(jC)
	eP = int32(uint32(z)>>6)&cJ | cK
	*(*uint8)(unsafe.Add(a, uint32(bN+2))) = uint8(eP)
	jD = int32(uint32(z)>>12)&cJ | cK
	*(*uint8)(unsafe.Add(a, uint32(bN+1))) = uint8(jD)
	as = F + 4
	at = eP
	goto d
dy:
	if aG+cH != R {
		goto m
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(cF+1))))
	switch eJ - 10 {
	case 0, 3:
		as = F
		at = aH
		goto d
	case 1, 2:
		goto m
	default:
	}
	if eJ != 226 {
		goto m
	}
	as = F
	at = aH
	goto d
dA:
	eK = F + K
	eL = z&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(eK+1))) = uint8(eL)
	jy = int32(uint32(z)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(eK))) = uint8(jy)
	as = F + 2
	at = eL
	goto d
dB:
	cI = F + K
	eM = 63
	eN = 128
	eO = z&eM | eN
	*(*uint8)(unsafe.Add(a, uint32(cI+2))) = uint8(eO)
	jz = int32(uint32(z)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(jz)
	jA = int32(uint32(z)>>6)&eM | eN
	*(*uint8)(unsafe.Add(a, uint32(cI+1))) = uint8(jA)
	as = F + 3
	at = eO
	goto d
bC:
	eY = 1
	m.StepsLeft = b - 1
	Fn2412(m, H, K, bO, eY, 1431)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == eY {
		j = bO
		k = cP
		l = K
		n = R
		o = cQ
		p = cR
		q = d
		u = ak
		r = cS
		s = cT
		v = aY
		t = 16
		goto a
	}
	goto bD
bF:
	switch aI {
	case 0:
		goto dC
	default:
		cW = cU
		goto r
	case 2:
	}
dD:
	jL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bP = au + jL
	goto bG
dC:
	jJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(jJ)+8)))
	jK = base.B2i32(eZ&16 == 0)
	if eZ&16 == 0 {
		cW = jK
		goto r
	}
	goto dD
bH:
	m.StepsLeft = b - 1
	Fn2412(m, H, av, bP, 0, -1)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		j = bP
		k = cV
		l = aI
		n = a9
		o = ba
		p = bb
		q = d
		u = bh
		r = au
		s = av
		v = bi
		t = 17
		goto a
	}
	goto bI
bJ:
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = jQ + au
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	jR = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(jR)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 42
	bQ = c + 144
	bc = c + 16
	goto bK
bL:
	m.StepsLeft = b - 1
	jT = Fn2948(m, bQ, 0, bc)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		j = bQ
		k = bc
		l = aI
		n = a9
		o = ba
		p = bb
		q = d
		u = bh
		r = au
		s = av
		v = bi
		t = 18
		goto a
	}
	e0 = jT
	goto bM
bN:
	bR = e0
	goto bO
bP:
	e1 = 0
	m.StepsLeft = b - 1
	Fn2949(m, bR, e1, e1)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		j = bR
		k = bc
		l = aI
		n = a9
		o = ba
		p = bb
		q = d
		u = bh
		r = au
		s = av
		v = bi
		t = 19
		goto a
	}
	goto bQ
bR:
	e2 = 0
	j0 = m.G1
	if j0 == 2 {
		goto dE
	}
	aR = H
	cX = e2
dF:
	j7 = m.G1
	if j7 == 2 {
		goto dG
	}
	cY = e2
dH:
	ke = m.G1
	kf = m.G1
	if kf != 0 {
		goto dI
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(e4)+17)))
	bd = e4
	e5 = base.B2i32(kg&144 == 0)
dJ:
	if e5 != 0 {
		goto dK
	}
	e6 = 1
dL:
	if e6 != 0 {
		goto dM
	}
dN:
	kl = m.G1
	if kl == 0 {
		goto dO
	}
dP:
	cZ = bd
dQ:
	kn = m.G1
	if kn == 0 {
		goto dR
	}
	Q = aR
	c0 = cZ
dS:
	kp = m.G1
	if kp == 0 {
		goto dT
	}
	c1 = c0
dU:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(cY == 1) != 0 {
		goto dV
	}
dW:
	kw = m.G1
	if kw == 0 {
		goto dX
	}
e:
	kH = m.G1
	if kH == 1 {
		j = aJ
		k = aK
		l = aL
		n = aM
		o = aN
		p = aO
		q = d
		u = aV
		r = aP
		s = aQ
		v = aZ
		t = 20
		goto a
	}
	goto bS
dE:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 8
	j4 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j5 = *(*int32)(unsafe.Add(a, uint32(e3)))
	j6 = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	aR = j5
	cX = j6
	goto dF
z:
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = fh
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 4
	kD = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = ff
	*(*int32)(unsafe.Add(a, uint32(fi)+4)) = fg
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 8
	goto e
dG:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 4
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	cY = kd
	goto dH
dI:
	bd = cX
	e5 = cX
	goto dJ
dK:
	e6 = ke
	goto dL
dM:
	kh = m.G1
	e7 = 0
	if base.B2i32(kh == e7)|base.B2i32(cY == e7) != 0 {
		goto dY
	}
dZ:
	kj = m.G1
	if kj == 0 {
		goto d0
	}
	goto dN
dY:
	m.StepsLeft = b - 1
	Fn2328(m, bd)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		ff = aR
		fg = bd
		fh = 0
		goto z
	}
	goto dZ
d0:
	kk = *(*int32)(unsafe.Add(a, uint32(aR)))
	cZ = kk
	goto dQ
dO:
	km = 1
	*(*uint16)(unsafe.Add(a, uint32(bd)+16)) = uint16(km)
	goto dP
dR:
	*(*int32)(unsafe.Add(a, uint32(aR)+20)) = 7
	e8 = *(*int32)(unsafe.Add(a, uint32(cZ)+20))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+83)))
	Q = e8
	c0 = ko
	goto dS
dT:
	if c0 != 0 {
		goto e
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+84)))
	if kq != 0 {
		goto e
	}
	kr = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+83)) = uint8(kr)
	ks = *(*int32)(unsafe.Add(a, uint32(Q)+220))
	if 0 < ks {
		goto d1
	}
d2:
	e9 = 0
	*(*uint16)(unsafe.Add(a, uint32(Q)+332)) = uint16(e9)
	kt = *(*int32)(unsafe.Add(a, uint32(Q)+328))
	*(*int32)(unsafe.Add(a, uint32(Q)+328)) = kt + 1
	fa = *(*int32)(unsafe.Add(a, uint32(Q)+288))
	if fa == e9 {
		goto e
	}
	c1 = fa
	goto dU
d1:
	*(*int32)(unsafe.Add(a, uint32(Q)+320)) = 1
	goto d2
dV:
	m.StepsLeft = b - 1
	Fn2323(m, c1, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	fb = 1
	kv = m.G1
	if kv == fb {
		ff = Q
		fg = c1
		fh = fb
		goto z
	}
	goto dW
dX:
	fc = *(*int32)(unsafe.Add(a, uint32(Q)+288))
	*(*int32)(unsafe.Add(a, uint32(fc)+12)) = 7
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+164))
	if fd == 0 {
		goto e
	}
	be = fd
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = 7
	kx = *(*int32)(unsafe.Add(a, uint32(be)+40))
	*(*int32)(unsafe.Add(a, uint32(be)+40)) = kx + 1
	fe = *(*int32)(unsafe.Add(a, uint32(be)+164))
	if fe != 0 {
		be = fe
		goto d3
	}
	goto e
bT:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = 1
	goto bU
bV:
	fj = 1
	m.StepsLeft = b - 1
	kL = Fn2327(m, X, 25314026, -1, fj, -1)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == fj {
		j = ac
		k = ad
		l = ae
		n = X
		o = af
		p = ag
		q = d
		u = al
		r = ah
		s = ai
		v = am
		t = 21
		goto a
	}
	goto b
bW:
	m.G0 = c + 208
	goto bX
}
func Fn3036(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, hY, hZ, h0, h1, h2, d, h3, h4, h5, h6, h7, h8, h9, ia, ib int32
	var ic, id, ie, ig, ih, ii, ij, ik, il, im, in, f, i, W, du, fh int32
	var ay, fi, aV, dv, l, dw, n, O, X, o, P, fj, p, Q, R, io int32
	var ip, iq, ir, is, it, iu, S, iv, iw, fk, fl, ix, b3, c, g, iy int32
	var iz, dx, iA, iB, iC, b4, aW, ad, ah, iD, fm, iE, fn, dy, iF, iG int32
	var b5, iH, fo, dz, iI, fp, aX, b6, iJ, fq, fr, fs, ft, fu, az, aA int32
	var fv, b7, iK, iL, iM, iN, b8, iO, aY, iP, iQ, fw, iR, b9, iS, fx int32
	var fy, dA, iT, fz, ca, fA, fB, fC, fD, dB, fE, dC, dD, iU, iV, fF int32
	var iW, iX, fG, fH, aZ, cb, a0, T, U, Y, iY, a1, dE, iZ, fI, fJ int32
	var fK, i0, cc, aB, a2, i1, i2, i3, V, i4, dF, fL, cd, fM, i5, an int32
	var ce, a3, fN, dG, fO, i6, fP, fQ, fR, i7, ao, fS, fT, a4, i8, i9 int32
	var ja, ai, cf, jb, jc, a5, jd, fU, je, jf, jg, jh, ji, jj, aC, jk int32
	var fV, dH, jl, jm, jn, fW, fX, jo, jp, fY, fZ, a6, f0, a7, jq, dI int32
	var jr, f1, aD, cg, dJ, js, jt, ju, Z, jv, ch, ci, jw, aE, cj, ck int32
	var f2, dK, f3, jx, f4, f5, f6, jy, dL, dM, dN, f7, dO, jz, dP, dQ int32
	var f8, f9, ga, gb, gc, gd, ge, gf, dR, dS, cl, aF, a8, dT, a9, ba int32
	var bb, bc, jA, aG, dU, bd, cm, gg, cn, gh, jB, gi, dV, dW, dX, dY int32
	var co, dZ, d0, d1, d2, d3, d4, jC, jD, d5, d6, cp, aa, d7, aH, d8 int32
	var aI, d9, be, ea, jE, gj, gk, eb, gl, gm, gn, gp, ec, ap, gq, gr int32
	var jF, jG, gs, gt, gu, gv, ed, jH, gw, gx, gy, gz, cq, gA, jI, jJ int32
	var ee, bf, cr, gB, ef, gC, gD, jK, gE, gF, eg, eh, gG, ei, bg, cs int32
	var bh, aJ, aK, ct, cu, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var cv, cw, cx, aj, bi, cy, aq, cz, cA, cB, cC, cD, ej, cE, jL, ek int32
	var gS, gT, jM, bj, gU, gV, cF, jN, el, em, en, gW, jO, jP, gX, cG int32
	var eo, gY, jQ, jR, gZ, g0, ep, g1, g2, g3, eq, g4, jS, jT, g5, g6 int32
	var g7, g8, g9, ha, hb, cH, jU, jV, er, es, et, hc, jW, jX, hd, he int32
	var eu, hf, hg, cI, ev, ew, hh, hi, hj, hk, hl, hm, hn, ho, ex, ey int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, jY, cV, hp, jZ int32
	var hq, hr, hs, ht, ae, ar, hu, cW, cX, aL, as, cY, cZ, at, aM, c0 int32
	var af, c1, ak, ag, au, aN, av, aO, ez, j0, c2, j1, j2, c3, hv, hw int32
	var aw, hx, hy, hz, c4, eA, c5, c6, aP, j3, hA, j4, c7, aQ, j5, c8 int32
	var j6, hB, hC, hD, hE, hF, bk, hG, c9, da, ab, aR, j7, eB, j8, j9 int32
	var ka, db, kb, kc, eC, kd, dc, dd, eD, de, ke, kf, hH, eE, kg, eF int32
	var hI, eG, hJ, df, al, bl, dg, kh, hK, eH, ki, kj, kk, hL, eI, kl int32
	var km, hM, eJ, kn, ko, bm, bn, bo, bp, kp, eK, hN, dh, di, dj, dk int32
	var dl, dm, kq, eL, hO, kr, ks, hP, bq, br, eM, ax, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, kt, hQ, dn, hR, eN int32
	var eO, eP, ku, do, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, kv, kw, fa, bH, bI, aS, bJ, j int32
	var k, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, ac, bU, bV, bW, kx int32
	var dp, ky, kz, kA, kB, kC, kD, hS, hT, fb, kE, kF, kG, fc, kH, kI int32
	var dq, kJ, kK, dr, kL, kM, kN, fd, kO, kP, kQ, kR, kS, hU, hV, hW int32
	var hX, kT, kU, fe, kV, kW, N, kX, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, kY, kZ, k0 int32
	var k1, k2, k3, e, k4, k5, k6 int32
	var k7, am, aT, bX, bY, bZ, ff, b0, ds, dt, aU, b1, fg, b2, L int64
	_, _ = kP, kR
	h = 0
	hY = m.G1
	if hY == 2 {
		goto v
	}
	f = l0
	i = l1
	W = l2
	du = h
	fh = h
	ay = h
	fi = h
	aV = h
	dv = h
	l = h
	dw = h
	n = h
	O = h
	X = h
	o = h
	P = h
	am = 0
	fj = h
	p = h
	Q = h
	R = h
w:
	io = m.G1
	if io == 2 {
		goto x
	}
	S = h
y:
	iv = m.G1
	if iv == 0 {
		goto z
	}
	b3 = fh
	c = fi
	g = fj
A:
	iy = m.G1
	if iy == 0 {
		goto B
	}
	b4 = du
	aW = b3
	ad = dv
	ah = dw
C:
	iD = m.G1
	if aW != 0 {
		goto D
	}
	fm = 1
E:
	if fm != 0 {
		goto F
	}
	dz = aV
G:
	iI = m.G1
	if iI == 0 {
		goto H
	}
	aX = b4
	b6 = aW
I:
	iJ = m.G1
	if iJ == 0 {
		goto J
	}
	fs = aX
	ft = b6
	fu = ay
K:
	az = fs
	aA = ft
	fv = fu
	b7 = dz
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = m.G1
	if iK == 0 {
		goto M
	}
	b8 = fv
N:
	iO = m.G1
	if iO == 0 {
		goto O
	}
	aY = b8
P:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(S == 1) != 0 {
		goto Q
	}
	b9 = b7
R:
	iS = m.G1
	if b9 != 0 {
		goto S
	}
	fx = 1
T:
	if fx == 0 {
		dV = W
		dW = az
		dX = aA
		dY = aY
		co = b9
		dZ = ad
		d0 = l
		d1 = ah
		d2 = n
		d3 = X
		ff = am
		d4 = p
		goto i
	}
	fy = aY
	dA = b9
U:
	iT = m.G1
	if iT == 0 {
		goto V
	}
	fB = az
	fC = aA
	fD = fy
W:
	dB = fB
	fE = fC
	dC = fD
	dD = dA
X:
	iU = m.G1
	if iU == 0 {
		goto Y
	}
	fH = fE
Z:
	aZ = dB
	cb = fH
	a0 = dC
	T = dD
	U = ad
	Y = ah
j:
	iY = m.G1
	if iY == 0 {
		goto aa
	}
	dE = cb
ab:
	iZ = m.G1
	if iZ == 0 {
		goto ac
	}
	cc = W
	aB = aZ
	a2 = dE
	aT = am
ad:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(S == 2) != 0 {
		goto ae
	}
	V = a0
af:
	i4 = m.G1
	if i4 == 0 {
		goto ag
	}
	ao = cc
	fS = aB
	fT = a2
	a4 = V
	bX = aT
ah:
	i8 = m.G1
	if i8 == 0 {
		goto ai
	}
	ai = fS
	cf = fT
aj:
	jb = m.G1
	if jb == 0 {
		goto ak
	}
	a5 = cf
al:
	jd = m.G1
	if a5 != 0 {
		goto am
	}
	fU = 1
an:
	if fU != 0 {
		goto ao
	}
ap:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(S == 4) != 0 {
		goto aq
	}
	aC = X
ar:
	jk = m.G1
	if jk == 0 {
		goto as
	}
	dH = a5
at:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(S == 5) != 0 {
		goto au
	}
av:
	jn = m.G1
	if jn == 0 {
		N = g
		goto b
	}
	fW = dH
	fX = aC
aw:
	jo = m.G1
	if jo == 0 {
		goto ax
	}
	fY = ao
	fZ = fX
ay:
	a6 = fY
	f0 = fW
	a7 = fZ
az:
	jq = m.G1
	if jq == 0 {
		goto aA
	}
	aD = ai
	cg = f0
	dJ = a4
	bY = bX
aB:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(S == 6) != 0 {
		goto aC
	}
	Z = dJ
aD:
	jv = m.G1
	if jv == 0 {
		goto aE
	}
	f8 = a6
	f9 = aD
	ga = cg
	gb = T
	gc = U
	gd = l
	ge = n
	gf = p
aF:
	dR = f8
	dS = f9
	cl = ga
	aF = Z
	a8 = gb
	dT = gc
	a9 = gd
	ba = ge
	bb = a7
	bZ = bY
	bc = gf
k:
	jA = m.G1
	if jA == 0 {
		goto aG
	}
	dV = dR
	dW = dS
	dX = cl
	dY = aF
	co = a8
	dZ = dT
	d0 = a9
	d1 = Y
	d2 = ba
	d3 = bb
	ff = bZ
	d4 = bc
i:
	jC = m.G1
	if jC == 0 {
		goto aH
	}
	d5 = dV
	d6 = dW
	cp = dX
	aa = dY
	d7 = co
	aH = dZ
	d8 = d0
	aI = d1
	d9 = d2
	be = d3
	b0 = ff
	ea = d4
l:
	jE = m.G1
	if jE == 0 {
		goto aI
	}
	gI = d5
	gJ = d6
	gK = cp
	gL = d7
	gM = d8
	gN = d9
	gO = O
	gP = o
	gQ = P
	gR = ea
aJ:
	cv = gI
	cw = gJ
	cx = gK
	aj = aa
	bi = gL
	cy = aH
	aq = gM
	cz = aI
	cA = gN
	cB = gO
	cC = be
	cD = gP
	ej = gQ
	ds = b0
	cE = gR
m:
	jL = m.G1
	if jL != 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	ek = Fn2486(m, c, aj, aq)
	a = m.M
	b = m.StepsLeft
	gS = 0
	gT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if gS < gT {
		goto aL
	}
aM:
	cI = 0
aN:
	if cI == 0 {
		goto aO
	}
	hh = cv
	hi = cx
	hj = cI
aP:
	hk = hh
	hl = hi
	hm = hj
	hn = ek
	ho = 0
aQ:
	ex = hk
	ey = cw
	cJ = hl
	cK = aj
	cL = bi
	cM = cy
	cN = hm
	cO = cz
	cP = cB
	cQ = cC
	cR = cD
	cS = hn
	dt = ds
	cT = cE
	cU = ho
n:
	jY = m.G1
	if jY == 0 {
		goto aR
	}
	hq = ex
	hr = ey
	hs = cR
	ht = Q
aS:
	ae = f
	ar = i
	hu = hq
	cW = hr
	cX = cJ
	aL = cK
	as = c
	cY = cL
	cZ = cM
	at = cN
	aM = S
	c0 = cO
	af = cU
	c1 = cP
	ak = cQ
	ag = hs
	au = cS
	aU = dt
	aN = g
	av = cT
	aO = ht
	ez = R
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = m.G1
	if j0 != 0 {
		goto aU
	}
	c2 = base.B2i32(ak < 0)
aV:
	j1 = m.G1
	if j1 == 0 {
		goto aW
	}
	hw = c2
	aw = c0
	hx = ez
aX:
	hy = hw
	hz = cW
	c4 = cX
	eA = cY
	c5 = cZ
	c6 = c1
	aP = hx
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = m.G1
	if j3 == 0 {
		goto aZ
	}
	c7 = hy
	aQ = hz
a0:
	j5 = m.G1
	if j5 == 0 {
		goto a1
	}
	hD = c7
	hE = c4
	hF = eA
	bk = c6
a2:
	hG = hD
	c9 = aQ
	da = hE
	ab = hF
	aR = c5
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j7 = m.G1
	if j7 != 0 {
		goto a4
	}
	eB = bk | base.B2i32(ab == at)
a5:
	j8 = m.G1
	if j8 == 0 {
		goto a6
	}
	df = eB
	al = c9
	bl = da
	dg = aR
a7:
	kh = m.G1
	if kh == 0 {
		goto a8
	}
	eH = df
a9:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(aM == 7) != 0 {
		goto ba
	}
	hL = eH
bb:
	eI = hL
o:
	kl = m.G1
	if kl == 0 {
		goto bc
	}
	eJ = eI
bd:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(aM == 8) != 0 {
		goto be
	}
bf:
	bm = eJ
	bn = al
	bo = bl
	bp = dg
c:
	kp = m.G1
	if kp == 0 {
		goto bg
	}
	hN = ab
bh:
	dh = bm
	di = bn
	dj = bo
	dk = hN
	dl = bp
	dm = bk
p:
	kq = m.G1
	if kq == 0 {
		goto bi
	}
	hO = aP
bj:
	kr = m.G1
	if kr == 0 {
		goto bk
	}
	hP = di
bl:
	bq = ae
	br = ar
	eM = dh
	ax = hP
	bs = dj
	bt = aL
	bu = as
	bv = dk
	bw = dl
	bx = at
	by = aM
	bz = aw
	bA = af
	bB = dm
	bC = ak
	bD = au
	b1 = aU
	bE = aN
	bF = av
	bG = hO
q:
	kt = m.G1
	if kt == 0 {
		goto bm
	}
	eN = eM
	eO = ag
	eP = aO
bn:
	ku = m.G1
	if ku == 0 {
		fa = bq
		bH = br
		bI = eN
		aS = ax
		bJ = bs
		j = bt
		k = bu
		bK = bv
		bL = bw
		bM = bx
		bN = by
		bO = bz
		bP = bA
		bQ = bB
		bR = bC
		bS = eO
		bT = bD
		b2 = b1
		ac = bE
		bU = bF
		bV = eP
		bW = bG
		goto r
	}
	do = bq
	eQ = br
	eR = eN
	eS = ax
	eT = bs
	eU = bt
	eV = bu
	eW = bv
	eX = bw
	eY = bx
	eZ = by
	e0 = bz
	e1 = bA
	e2 = bB
	e3 = bC
	e4 = eO
	e5 = bD
	fg = b1
	e6 = bE
	e7 = bF
	e8 = eP
	e9 = bG
bo:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(eZ == 9) != 0 {
		goto bp
	}
bq:
	fa = do
	bH = eQ
	bI = eR
	aS = eS
	bJ = eT
	j = eU
	k = eV
	bK = eW
	bL = eX
	bM = eY
	bN = eZ
	bO = e0
	bP = e1
	bQ = e2
	bR = e3
	bS = e4
	bT = e5
	b2 = fg
	ac = e6
	bU = e7
	bV = e8
	bW = e9
r:
	kx = m.G1
	if kx == 0 {
		goto br
	}
	dp = fa
bs:
	ky = m.G1
	if ky == 0 {
		goto bt
	}
	fb = dp
bu:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(bN == 10) != 0 {
		goto bv
	}
bw:
	kG = m.G1
	if kG == 0 {
		N = ac
		goto b
	}
	fc = fb
s:
	kH = m.G1
	if kH == 0 {
		goto bx
	}
	dq = fc
by:
	kJ = m.G1
	if kJ == 0 {
		goto bz
	}
	dr = dq
bA:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(bN == 11) != 0 {
		goto bB
	}
	fd = aS
bC:
	kO = m.G1
	if kO == 0 {
		goto bD
	}
	hV = dr
bE:
	hW = hV
	hX = fd
bF:
	kT = m.G1
	if kT == 0 {
		goto bG
	}
	fe = hW
bH:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(bN == 12) != 0 {
		goto bI
	}
bJ:
	N = ac
b:
	kX = m.G1
	if kX == 0 {
		goto bK
	}
bL:
	m.StepsLeft = b
	return
v:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 88
	h2 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(d)))
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ia = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ib = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ic = *(*int32)(unsafe.Add(a, uint32(d)+40))
	id = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ie = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ig = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ih = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ii = *(*int32)(unsafe.Add(a, uint32(d)+60))
	k7 = *(*int64)(unsafe.Add(a, uint32(d)+64))
	ij = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ik = *(*int32)(unsafe.Add(a, uint32(d)+76))
	il = *(*int32)(unsafe.Add(a, uint32(d)+80))
	im = *(*int32)(unsafe.Add(a, uint32(d)+84))
	in = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = h3
	i = in
	W = h4
	du = h5
	fh = h6
	ay = h7
	fi = h8
	aV = h9
	dv = ia
	l = ib
	dw = ic
	n = id
	O = ie
	X = ig
	o = ih
	P = ii
	am = k7
	fj = ij
	p = ik
	Q = il
	R = im
	goto w
a:
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = K
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 4
	k3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = F
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = J
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 88
	m.StepsLeft = b
	return
x:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	S = iu
	goto y
z:
	iw = m.G0
	fk = iw - 16
	m.G0 = fk
	fl = *(*int32)(unsafe.Add(a, uint32(f)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(fl)+201)))
	b3 = ix
	c = fl
	g = fk
	goto A
B:
	if b3 != 0 {
		aZ = du
		cb = b3
		a0 = ay
		T = aV
		U = dv
		Y = dw
		goto j
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(iz)+12))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+77)))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(iA)
	iB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+78)))
	b4 = dx
	aW = iC & 1
	ad = f + 4
	ah = iB
	goto C
D:
	fm = iD
	goto E
F:
	iE = m.G1
	fn = 0
	if base.B2i32(iE == fn)|base.B2i32(S == fn) != 0 {
		goto bM
	}
	b5 = aV
bN:
	iH = m.G1
	if b5 != 0 {
		goto bO
	}
	fo = 1
bP:
	if fo == 0 {
		dV = W
		dW = b4
		dX = aW
		dY = ay
		co = b5
		dZ = ad
		d0 = l
		d1 = ah
		d2 = n
		d3 = X
		ff = am
		d4 = p
		goto i
	}
	dz = b5
	goto G
bM:
	dy = 0
	m.StepsLeft = b - 1
	iF = Fn2485(m, c, dy, ad, dy)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		q = f
		r = i
		s = W
		t = b4
		u = aW
		v = ay
		w = c
		x = aV
		y = ad
		z = l
		A = ah
		B = n
		C = O
		D = X
		E = o
		F = P
		L = am
		G = g
		H = p
		I = Q
		J = R
		K = dy
		goto a
	}
	b5 = iF
	goto bN
bO:
	fo = iH
	goto bP
H:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aX = fp
	b6 = base.B2i32(fp < 2)
	goto I
J:
	if b6 != 0 {
		dB = aX
		fE = b6
		dC = ay
		dD = dz
		goto X
	}
	fq = 4
	fr = aX << (uint(fq) % 32)
	fs = fr - fq
	ft = aX + 1
	fu = fr
	goto K
M:
	iL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iM = *(*int32)(unsafe.Add(a, uint32(iL+az)))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(iM)+78)))
	b8 = iN & 1
	goto N
O:
	if b8 != 0 {
		fy = b8
		dA = b7
		goto U
	}
	aY = aA - 2
	goto P
Q:
	m.StepsLeft = b - 1
	iQ = Fn2485(m, c, aY, ad, 0)
	a = m.M
	b = m.StepsLeft
	fw = 1
	iR = m.G1
	if iR == fw {
		q = f
		r = i
		s = W
		t = az
		u = aA
		v = aY
		w = c
		x = b7
		y = ad
		z = l
		A = ah
		B = n
		C = O
		D = X
		E = o
		F = P
		L = am
		G = g
		H = p
		I = Q
		J = R
		K = fw
		goto a
	}
	b9 = iQ
	goto R
S:
	fx = iS
	goto T
V:
	fz = az - 16
	ca = aA - 1
	fA = base.B2i32(2 < uint32(ca))
	if 2 < uint32(ca) {
		az = fz
		aA = ca
		fv = fA
		b7 = dA
		goto L
	}
	fB = fz
	fC = ca
	fD = fA
	goto W
Y:
	if ah&1 == 0 {
		goto bQ
	}
bR:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+91)))
	iW = base.B2i32(fF == 0)
	if fF == 0 {
		aZ = dB
		cb = iW
		a0 = dC
		T = dD
		U = ad
		Y = ah
		goto j
	}
	iX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fG = iX | 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fG
	fH = fG
	goto Z
bQ:
	iV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = iV & -2
	goto bR
aa:
	if i != 0 {
		dE = base.B2i32(W == 0)
		goto ab
	}
	a1 = 0
	ex = W
	ey = aZ
	cJ = cb
	cK = a1
	cL = T
	cM = U
	cN = a1
	cO = Y
	cP = O
	cQ = -1
	cR = o
	cS = a1
	dt = am
	cT = a1
	cU = a1
	goto n
ac:
	if dE == 0 {
		goto bS
	}
bT:
	fJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if fJ == 0 {
		N = g
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(f)))
	cc = i0
	aB = fK
	a2 = fJ
	aT = base.I64_extend_i32_u(fK) + 1
	goto ad
bS:
	fI = *(*int32)(unsafe.Add(a, uint32(W)))
	if fI != 0 {
		ao = W
		fS = aZ
		fT = fI
		a4 = a0
		bX = am
		goto ah
	}
	goto bT
ae:
	m.StepsLeft = b - 1
	i2 = Fn2279(m, cc, aT)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		q = f
		r = i
		s = cc
		t = aB
		u = a2
		v = a0
		w = c
		x = T
		y = U
		z = l
		A = Y
		B = n
		C = O
		D = X
		E = o
		F = P
		L = aT
		G = g
		H = p
		I = Q
		J = R
		K = 2
		goto a
	}
	V = i2
	goto af
ag:
	if V == 0 {
		N = g
		goto b
	}
	if aB != 0 {
		goto bU
	}
bV:
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(aB+V))) = uint8(dF)
	fL = -1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	fM = int32(*(*int8)(unsafe.Add(a, uint32(cd)+uint32(_consts[13]))))
	i5 = base.B2i32(dF <= fM)
	if dF <= fM {
		dR = i5
		dS = cd
		cl = a2
		aF = V
		a8 = T
		dT = U
		a9 = l
		ba = n
		bb = fL
		bZ = aT
		bc = p
		goto k
	}
	if cd == 91 {
		goto bW
	}
	an = cd
bX:
	ce = 1
	a3 = V
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(ce+V))))
	if fN == an {
		goto bZ
	}
	fP = fN
	fQ = ce
b0:
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(fP)
	fR = 1
	ce = fQ + fR
	a3 = a3 + fR
	goto bY
bU:
	base.MemoryCopy(m, V, a2, aB)
	goto bV
bW:
	an = 93
	goto bX
b1:
	i7 = 0
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(i7)
	dR = an
	dS = dG
	cl = a3
	aF = V
	a8 = T
	dT = an
	a9 = l
	ba = i6
	bb = fL
	bZ = aT
	bc = p
	goto k
bZ:
	dG = ce + 1
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(V+dG))))
	i6 = base.B2i32(an != fO)
	if an != fO {
		goto b1
	}
	fP = an
	fQ = dG
	goto b0
ai:
	i9 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = ja
	cf = base.B2i32(i9 == 0)
	goto aj
ak:
	if cf != 0 {
		fW = cf
		fX = X
		goto aw
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+201)))
	a5 = base.B2i32(jc == 0)
	goto al
am:
	fU = jd
	goto an
ao:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(S == 3) != 0 {
		goto b2
	}
b3:
	jg = m.G1
	if jg == 0 {
		N = g
		goto b
	}
	goto ap
b2:
	m.StepsLeft = b - 1
	Fn2323(m, f, 25263365, 0)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		q = f
		r = i
		s = ao
		t = ai
		u = a5
		v = a4
		w = c
		x = T
		y = U
		z = l
		A = Y
		B = n
		C = O
		D = X
		E = o
		F = P
		L = bX
		G = g
		H = p
		I = Q
		J = R
		K = 3
		goto a
	}
	goto b3
aq:
	m.StepsLeft = b - 1
	ji = Fn3061(m, ai, i)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		q = f
		r = i
		s = ao
		t = ai
		u = a5
		v = a4
		w = c
		x = T
		y = U
		z = l
		A = Y
		B = n
		C = O
		D = X
		E = o
		F = P
		L = bX
		G = g
		H = p
		I = Q
		J = R
		K = 4
		goto a
	}
	aC = ji
	goto ar
as:
	fV = base.B2i32(0 <= aC)
	if 0 <= aC {
		a6 = ao
		f0 = fV
		a7 = aC
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	dH = fV
	goto at
au:
	m.StepsLeft = b - 1
	Fn2323(m, f, 25307884, g)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		q = f
		r = i
		s = ao
		t = ai
		u = dH
		v = a4
		w = c
		x = T
		y = U
		z = l
		A = Y
		B = n
		C = O
		D = aC
		E = o
		F = P
		L = bX
		G = g
		H = p
		I = Q
		J = R
		K = 5
		goto a
	}
	goto av
ax:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+200)))
	fY = i
	fZ = jp
	goto ay
aA:
	dI = *(*int32)(unsafe.Add(a, uint32(a6)))
	jr = base.B2i32(dI == 0)
	if dI == 0 {
		N = g
		goto b
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	aD = f1
	cg = dI
	dJ = jr
	bY = base.I64_extend_i32_u(f1) + 1
	goto aB
aC:
	m.StepsLeft = b - 1
	jt = Fn2279(m, c, bY)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		q = f
		r = i
		s = a6
		t = aD
		u = cg
		v = dJ
		w = c
		x = T
		y = U
		z = l
		A = Y
		B = n
		C = O
		D = a7
		E = o
		F = P
		L = bY
		G = g
		H = p
		I = Q
		J = R
		K = 6
		goto a
	}
	Z = jt
	goto aD
aE:
	if Z == 0 {
		N = g
		goto b
	}
	if aD != 0 {
		goto b4
	}
b5:
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(aD+Z))) = uint8(ch)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	jw = int32(*(*int8)(unsafe.Add(a, uint32(ci)+uint32(_consts[13]))))
	if jw < ch {
		goto b6
	}
	dL = ci
	dM = U
	dN = n
b7:
	f7 = 0
	dO = a7 << 4
	jz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dP = dO + jz
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if dQ != 0 {
		cv = dP
		cw = dL
		cx = dO
		aj = Z
		bi = ch
		cy = dM
		aq = dQ
		cz = Y
		cA = dN
		cB = O
		cC = a7
		cD = o
		ej = P
		ds = bY
		cE = f7
		goto m
	}
	f8 = dP
	f9 = dL
	ga = dO
	gb = ch
	gc = dM
	gd = dQ
	ge = dN
	gf = f7
	goto aF
b4:
	base.MemoryCopy(m, Z, cg, aD)
	goto b5
b6:
	if ci == 91 {
		goto b8
	}
	aE = ci
b9:
	cj = 1
	ck = Z
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(cj+Z))))
	if f2 == aE {
		goto cb
	}
	f4 = f2
	f5 = cj
cc:
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(f4)
	f6 = 1
	cj = f5 + f6
	ck = ck + f6
	goto ca
b8:
	aE = 93
	goto b9
cd:
	jy = 0
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(jy)
	dL = dK
	dM = aE
	dN = jx
	goto b7
cb:
	dK = cj + 1
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+dK))))
	jx = base.B2i32(aE != f3)
	if aE != f3 {
		goto cd
	}
	f4 = aE
	f5 = dK
	goto cc
aG:
	aG = 0
	dU = cl
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aG+aF))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[19]))))
	gg = base.B2i32(bd != cm)
	if gg == 0 {
		goto cf
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[12]))))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[12]))))
	jB = base.B2i32(cn != gh)
	if cn != gh {
		d5 = jB
		d6 = aG
		cp = cn
		aa = aF
		d7 = a8
		aH = bd
		d8 = a9
		aI = cm
		d9 = ba
		be = bb
		b0 = bZ
		ea = bc
		goto l
	}
	gi = cn
cg:
	aG = aG + 1
	dU = gi
	goto ce
cf:
	if bd != 0 {
		gi = dU
		goto cg
	}
	d5 = gg
	d6 = aG
	cp = dU
	aa = aF
	d7 = a8
	aH = bd
	d8 = a9
	aI = cm
	d9 = ba
	be = bb
	b0 = bZ
	ea = bc
	goto l
aH:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = co
	jD = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = jD + 1
	N = g
	goto b
aI:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if gj == 0 {
		goto ch
	}
	gk = gj
	eb = aa + 1
	gl = 0
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = (gl + gk&223) * -1640531535
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	gp = eb + 1
	if gn != 0 {
		gk = gn
		eb = gp
		gl = gm
		goto ci
	}
	ec = gp
	ap = gm
cj:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	gr = *(*int32)(unsafe.Add(a, uint32(c)+468))
	if gr != 0 {
		goto ck
	}
	gt = c + 460
	gu = c + 464
cl:
	gv = 28481140
	ed = *(*int32)(unsafe.Add(a, uint32(gt)))
	jH = base.B2i32(ed == 0)
	if ed == 0 {
		ei = jH
		bg = ec
		cs = gv
		bh = o
		goto d
	}
	gw = ed
	gx = ec
	gy = gu
	gz = o
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	jI = base.B2i32(ap != gA)
	if ap != gA {
		gF = jI
		eg = gx
		eh = gz
		goto t
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	ee = jJ
	bf = aa
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	ef = base.B2i32(cr != gB)
	if ef == 0 {
		goto co
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[12]))))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+uint32(_consts[12]))))
	jK = base.B2i32(gC != gD)
	if gC != gD {
		gF = jK
		eg = bf
		eh = ef
		goto t
	}
cp:
	gE = 1
	ee = ee + gE
	bf = bf + gE
	goto cn
ch:
	ec = cp
	ap = 0
	goto cj
ck:
	jF = *(*int32)(unsafe.Add(a, uint32(c)+456))
	jG = base.I32_rem_u_s(ap, jF)
	gs = gr + jG<<3
	gt = gs
	gu = gs + 4
	goto cl
d:
	aJ = base.B2i32(aH == aI)
	aK = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if aK == 0 {
		goto cq
	}
	ct = 0
	cu = 20
	gH = base.B2i32(aK+gq*cu != cu)
	if aK+gq*cu != cu {
		ex = gH
		ey = aK
		cJ = bg
		cK = aa
		cL = aJ
		cM = aH
		cN = ct
		cO = aI
		cP = ap
		cQ = be
		cR = bh
		cS = ct
		dt = b0
		cT = aJ
		cU = aa
		goto n
	}
	gI = gH
	gJ = aK
	gK = bg
	gL = aJ
	gM = ct
	gN = aa
	gO = ap
	gP = bh
	gQ = ct
	gR = aJ
	goto aJ
cr:
	ei = gF
	bg = eg
	cs = gv
	bh = eh
	goto d
t:
	gG = gw - 1
	if gG != 0 {
		gw = gG
		gx = eg
		gy = cq
		gz = eh
		goto cm
	}
	goto cr
co:
	if cr != 0 {
		goto cp
	}
	ei = cr
	bg = bf
	cs = cq
	bh = ef
	goto d
cq:
	cv = ei
	cw = aK
	cx = bg
	aj = aa
	bi = aJ
	cy = aH
	aq = 0
	cz = aI
	cA = cs
	cB = ap
	cC = be
	cD = bh
	ej = P
	ds = b0
	cE = aJ
	goto m
aK:
	hk = cv
	hl = cx
	hm = aq
	hn = ej
	ho = cA
	goto aQ
aL:
	jM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bj = gS
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = base.B2i32(uint32(bj) < 2)
	gV = jM + (bj^gU)<<4
	cF = *(*int32)(unsafe.Add(a, uint32(gV)+12))
	if aq == 0 {
		goto e
	}
	jN = *(*int32)(unsafe.Add(a, uint32(gV)))
	el = jN
	em = aq
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if en == gW {
		goto cu
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(en)+uint32(_consts[12]))))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+uint32(_consts[12]))))
	if jO != jP {
		goto cv
	}
cw:
	gX = 1
	el = el + gX
	em = em + gX
	goto ct
f:
	hg = bj + 1
	if hg != gT {
		bj = hg
		goto cs
	}
	goto aM
e:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if gZ == 0 {
		goto cx
	}
	g0 = gZ
	ep = aj + 1
	g1 = 0
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = (g1 + g0&223) * -1640531535
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	if g3 != 0 {
		g0 = g3
		ep = ep + 1
		g1 = g2
		goto cy
	}
	eq = g2
cz:
	g4 = *(*int32)(unsafe.Add(a, uint32(cF)+36))
	if g4 != 0 {
		goto cA
	}
	g6 = cF + 28
	g7 = cF + 32
cB:
	g8 = 28481140
	g9 = *(*int32)(unsafe.Add(a, uint32(g6)))
	if g9 == 0 {
		eu = g8
		goto g
	}
	ha = g7
	hb = g9
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ha)))
	jU = *(*int32)(unsafe.Add(a, uint32(cH)+16))
	if eq != jU {
		goto u
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	er = jV
	es = aj
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if et == hc {
		goto cE
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(et)+uint32(_consts[12]))))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(hc)+uint32(_consts[12]))))
	if jW != jX {
		goto u
	}
cF:
	hd = 1
	er = er + hd
	es = es + hd
	goto cD
cv:
	if gU != bj {
		goto f
	}
	cG = 0
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[20]))))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(cG+aq))))
	if eo == gY {
		goto cH
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+uint32(_consts[12]))))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(gY)+uint32(_consts[12]))))
	if jQ != jR {
		goto f
	}
cI:
	cG = cG + 1
	goto cG
cu:
	if en != 0 {
		goto cw
	}
	goto e
cH:
	if eo != 0 {
		goto cI
	}
	goto e
cx:
	eq = 0
	goto cz
cA:
	jS = *(*int32)(unsafe.Add(a, uint32(cF)+24))
	jT = base.I32_rem_u_s(eq, jS)
	g5 = g4 + jT<<3
	g6 = g5
	g7 = g5 + 4
	goto cB
g:
	hf = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	if hf != 0 {
		cI = hf
		goto aN
	}
	goto f
cJ:
	eu = g8
	goto g
u:
	he = hb - 1
	if he != 0 {
		ha = cH
		hb = he
		goto cC
	}
	goto cJ
cE:
	if et != 0 {
		goto cF
	}
	eu = cH
	goto g
aO:
	ev = bi ^ 1
	ew = ev & base.B2i32(ek == 0)
	if ew != 0 {
		do = f
		eQ = i
		eR = ew
		eS = cw
		eT = ev
		eU = aj
		eV = c
		eW = bi
		eX = cy
		eY = cI
		eZ = S
		e0 = cz
		e1 = cA
		e2 = cB
		e3 = cC
		e4 = cD
		e5 = ek
		fg = ds
		e6 = g
		e7 = cE
		e8 = Q
		e9 = R
		goto bo
	}
	hh = ew
	hi = ev
	hj = 0
	goto aP
aR:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hp = base.B2i32(cV <= 0)
	if cV <= 0 {
		fa = f
		bH = i
		bI = hp
		aS = cV
		bJ = cJ
		j = cK
		k = c
		bK = cL
		bL = cM
		bM = cN
		bN = S
		bO = cO
		bP = cU
		bQ = cP
		bR = cQ
		bS = cR
		bT = cS
		b2 = dt
		ac = g
		bU = cT
		bV = Q
		bW = R
		goto r
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hq = hp
	hr = cV
	hs = 0
	ht = jZ
	goto aS
aU:
	c2 = hu
	goto aV
aW:
	if base.B2i32(c2 == 0)&base.B2i32(ak != ag) != 0 {
		bq = ae
		br = ar
		eM = c2
		ax = cW
		bs = cX
		bt = aL
		bu = as
		bv = cY
		bw = cZ
		bx = at
		by = aM
		bz = c0
		bA = af
		bB = c1
		bC = ak
		bD = au
		b1 = aU
		bE = aN
		bF = av
		bG = ez
		goto q
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(j2)+16))
	hv = base.B2i32(c3 == 0)
	if c3 == 0 {
		bq = ae
		br = ar
		eM = hv
		ax = cW
		bs = cX
		bt = aL
		bu = as
		bv = cY
		bw = cZ
		bx = at
		by = aM
		bz = c0
		bA = af
		bB = c1
		bC = ak
		bD = au
		b1 = aU
		bE = aN
		bF = av
		bG = c3
		goto q
	}
	hw = hv
	aw = int32(1) << (uint(ag) % 32)
	hx = c3
	goto aX
aZ:
	hA = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(hA)+43)))
	c7 = base.B2i32(j4 == 1)
	aQ = hA
	goto a0
a1:
	if c7 != 0 {
		dh = c7
		di = aQ
		dj = c4
		dk = eA
		dl = c5
		dm = c6
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	j6 = base.B2i32(c8 == 0)
	if c8 == 0 {
		dh = j6
		di = aQ
		dj = c4
		dk = c8
		dl = c5
		dm = c6
		goto p
	}
	hB = base.B2i32(aQ == au)
	hC = base.B2i32(ar == 0)
	hD = hB
	hE = hC
	hF = c8
	bk = hB | hC
	goto a2
a4:
	eB = hG
	goto a5
a6:
	if eB != 0 {
		eF = aR
		goto h
	}
	if av != 0 {
		goto cK
	}
cL:
	ka = base.B2i32(af == 0)
	if af == 0 {
		bm = ka
		bn = c9
		bo = da
		bp = aR
		goto c
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+52)))
	kb = base.B2i32(db == 0)
	if db == 0 {
		bm = kb
		bn = c9
		bo = da
		bp = aR
		goto c
	}
	kc = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	eC = 0
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kd = *(*int32)(unsafe.Add(a, uint32(kc+eC<<2)))
	dc = kd
	dd = af
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if eD == de {
		goto cO
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+uint32(_consts[12]))))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(de)+uint32(_consts[12]))))
	if ke != kf {
		goto cP
	}
cQ:
	hH = 1
	dc = dc + hH
	dd = dd + hH
	goto cN
h:
	hI = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	if hI != 0 {
		goto cR
	}
	eG = ae
cS:
	hJ = *(*int32)(unsafe.Add(a, uint32(eG)+92))
	df = aw & hJ
	al = eG
	bl = hJ
	dg = eF
	goto a7
cK:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+56)))
	if j9&8 != 0 {
		eF = aR
		goto h
	}
	goto cL
cT:
	bm = kg
	bn = dc
	bo = dd
	bp = de
	goto c
cP:
	eE = eC + 1
	kg = base.B2i32(db != eE)
	if db != eE {
		eC = eE
		goto cM
	}
	goto cT
cO:
	if eD != 0 {
		goto cQ
	}
	eF = de
	goto h
cR:
	eG = hI
	goto cS
a8:
	if df != 0 {
		eI = df
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(al)+92)) = bl | aw
	hK = base.B2i32(ag != 1)
	if ag != 1 {
		eI = hK
		goto o
	}
	eH = hK
	goto a9
ba:
	m.StepsLeft = b - 1
	kj = Fn2343(m, al)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		q = ae
		r = ar
		s = eH
		t = al
		u = bl
		v = aL
		w = as
		x = ab
		y = dg
		z = at
		A = aw
		B = af
		C = bk
		D = ak
		E = ag
		F = au
		L = aU
		G = aN
		H = av
		I = aO
		J = aP
		K = 7
		goto a
	}
	hL = kj
	goto bb
bc:
	km = *(*int32)(unsafe.Add(a, uint32(al)+88))
	hM = aw | km
	*(*int32)(unsafe.Add(a, uint32(al)+88)) = hM
	eJ = hM
	goto bd
be:
	m.StepsLeft = b - 1
	Fn3098(m, ae, ab, -1)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		q = ae
		r = ar
		s = eJ
		t = al
		u = bl
		v = aL
		w = as
		x = ab
		y = dg
		z = at
		A = aw
		B = af
		C = bk
		D = ak
		E = ag
		F = au
		L = aU
		G = aN
		H = av
		I = aO
		J = aP
		K = 8
		goto a
	}
	goto bf
bg:
	eK = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if eK != 0 {
		hG = bm
		c9 = bn
		da = bo
		ab = eK
		aR = bp
		goto a3
	}
	hN = eK
	goto bh
bi:
	eL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if eL != 0 {
		hy = dh
		hz = di
		c4 = dj
		eA = dk
		c5 = dl
		c6 = dm
		aP = eL
		goto aY
	}
	hO = eL
	goto bj
bk:
	ks = *(*int32)(unsafe.Add(a, uint32(as)+20))
	hP = ks
	goto bl
bm:
	hQ = aO + 16
	dn = ag + 1
	hR = base.B2i32(dn < ax)
	if dn < ax {
		ae = bq
		ar = br
		hu = hR
		cW = ax
		cX = bs
		aL = bt
		as = bu
		cY = bv
		cZ = bw
		at = bx
		aM = by
		c0 = bz
		af = bA
		c1 = bB
		ak = bC
		ag = dn
		au = bD
		aU = b1
		aN = bE
		av = bF
		aO = hQ
		ez = bG
		goto aT
	}
	eN = hR
	eO = dn
	eP = hQ
	goto bn
bp:
	m.StepsLeft = b - 1
	Fn2323(m, do, 25286039, 0)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		q = do
		r = eQ
		s = eR
		t = eS
		u = eT
		v = eU
		w = eV
		x = eW
		y = eX
		z = eY
		A = e0
		B = e1
		C = e2
		D = e3
		E = e4
		F = e5
		L = fg
		G = e6
		H = e7
		I = e8
		J = e9
		K = 9
		goto a
	}
	goto bq
br:
	if j == 0 {
		N = ac
		goto b
	}
	dp = base.B2i32(k == 0)
	goto bs
bt:
	if dp != 0 {
		fc = dp
		goto s
	}
	kz = *(*int32)(unsafe.Add(a, uint32(k)+380))
	if uint32(kz) <= uint32(j) {
		goto cU
	}
	kA = *(*int32)(unsafe.Add(a, uint32(k)+372))
	if uint32(kA) <= uint32(j) {
		goto cV
	}
	kC = *(*int32)(unsafe.Add(a, uint32(k)+376))
	if !(uint32(j) < uint32(kC)) {
		kD = *(*int32)(unsafe.Add(a, uint32(k)+360))
		*(*int32)(unsafe.Add(a, uint32(j))) = kD
		*(*int32)(unsafe.Add(a, uint32(k)+360)) = j
		N = ac
		goto b
	}
cU:
	hS = *(*int32)(unsafe.Add(a, uint32(k)+552))
	hT = base.B2i32(hS == 0)
	if hS == 0 {
		fc = hT
		goto s
	}
	fb = hT
	goto bu
cV:
	kB = *(*int32)(unsafe.Add(a, uint32(k)+368))
	*(*int32)(unsafe.Add(a, uint32(j))) = kB
	*(*int32)(unsafe.Add(a, uint32(k)+368)) = j
	N = ac
	goto b
bv:
	m.StepsLeft = b - 1
	Fn2254(m, k, j)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		q = fb
		r = bH
		s = bI
		t = aS
		u = bJ
		v = j
		w = k
		x = bK
		y = bL
		z = bM
		A = bO
		B = bP
		C = bQ
		D = bR
		E = bS
		F = bT
		L = b2
		G = ac
		H = bU
		I = bV
		J = bW
		K = 10
		goto a
	}
	goto bw
bx:
	kI = *(*int32)(unsafe.Add(a, _consts[14]))
	dq = base.B2i32(kI == 0)
	goto by
bz:
	if dq != 0 {
		hW = dq
		hX = aS
		goto bF
	}
	kK = *(*int32)(unsafe.Add(a, _consts[15]))
	dr = kK
	goto bA
bB:
	m.StepsLeft = b - 1
	kM = m.T0[dr].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		q = dr
		r = bH
		s = bI
		t = aS
		u = bJ
		v = j
		w = k
		x = bK
		y = bL
		z = bM
		A = bO
		B = bP
		C = bQ
		D = bR
		E = bS
		F = bT
		L = b2
		G = ac
		H = bU
		I = bV
		J = bW
		K = 11
		goto a
	}
	fd = kM
	goto bC
bD:
	kP = 28480744
	kQ = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = kQ - fd
	kR = 28480780
	kS = *(*int32)(unsafe.Add(a, _consts[17]))
	hU = kS - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = hU
	hV = hU
	goto bE
bG:
	kU = *(*int32)(unsafe.Add(a, _consts[18]))
	fe = kU
	goto bH
bI:
	m.StepsLeft = b - 1
	m.T0[fe].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		q = fe
		r = bH
		s = bI
		t = hX
		u = bJ
		v = j
		w = k
		x = bK
		y = bL
		z = bM
		A = bO
		B = bP
		C = bQ
		D = bR
		E = bS
		F = bT
		L = b2
		G = ac
		H = bU
		I = bV
		J = bW
		K = 12
		goto a
	}
	goto bJ
bK:
	m.G0 = N + 16
	goto bL
}
func Fn3281(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ej, ek, el, em, en, y, eo, ep, eq, er, es, et, eu, ev, ew int32
	var ex, D, d, cd, ce, ac, cf, cg, ch, aL, O, ey, ez, eA, eB, eC int32
	var eD, eE, i, eF, eG, ci, eH, bx, by, g, eI, eJ, eK, cj, aM, aN int32
	var c, ad, eL, eM, aO, eN, ck, ae, eO, eP, eQ, eR, eS, E, eT, eU int32
	var eV, eW, eX, eY, eZ, F, bz, aP, af, cl, cm, bA, e0, e1, e2, e3 int32
	var e4, e5, e6, bB, e7, e8, cn, e9, bC, aQ, fa, fb, aR, fc, co, fd int32
	var fe, bD, ff, fg, cp, fh, aS, bE, bF, fi, fj, cq, fk, fl, fm, cr int32
	var cs, ct, cu, cv, fn, fo, fp, fq, fr, fs, G, ft, fu, fv, fw, fx int32
	var fy, cw, fz, fA, aT, aU, ag, ah, fB, cx, fC, fD, cy, fE, cz, fF int32
	var fG, aV, fH, fI, ai, cA, fJ, e, cB, bG, f, fK, fL, bH, cC, fM int32
	var aj, P, ak, fN, cD, fO, cE, fP, fQ, aW, fR, cF, fS, cG, cH, cI int32
	var al, cJ, cK, cL, cM, cN, cO, am, an, ao, fT, fU, aX, bI, fV, cP int32
	var fW, ap, aY, fX, cQ, fY, bJ, fZ, f0, bK, f1, aZ, f2, cR, cS, aq int32
	var f3, cT, cU, cV, bL, a0, j, a1, f4, f5, cW, a2, f6, a3, f7, f8 int32
	var f9, ga, gb, H, gc, gd, ge, gf, gg, gh, gi, I, bM, a4, ar, cX int32
	var cY, bN, gj, gk, gl, gm, gn, gp, gq, bO, gr, gs, cZ, gt, bP, a5 int32
	var gu, gv, a6, gw, c0, gx, gy, bQ, gz, gA, c1, gB, a7, bR, bS, gC int32
	var gD, c2, gE, gF, gG, c3, c4, c5, c6, c7, gH, gI, gJ, gK, gL, gM int32
	var J, gN, gO, gP, gQ, gR, gS, c8, gT, gU, bT, c9, da, db, a8, as int32
	var z, Q, gV, gW, gX, dc, gY, dd, de, df, gZ, at, R, K, g0, dg int32
	var g1, g2, g3, bU, g4, dh, g5, di, au, dj, dk, a9, g6, g7, dl, g8 int32
	var av, S, g9, dm, ha, dn, hb, hc, bV, hd, do, he, dp, dq, aw, dr int32
	var ds, dt, du, ba, bb, x, hf, dv, bc, T, hg, bd, hh, dw, hi, hj int32
	var L, C, hk, hl, hm, u, hn, dx, ho, hp, hq, dy, hr, hs, be, ht int32
	var hu, hv, dz, bW, ax, hw, hx, hy, dA, hz, dB, dC, bX, ay, hA, hB int32
	var az, hC, hD, hE, h, hF, hG, bf, hH, hI, hJ, w, hK, hL, hM, hN int32
	var dD, bY, hO, bZ, hP, hQ, hR, aA, U, hS, hT, hU, v, hV, dE, hW int32
	var hX, hY, bg, dF, dG, dH, b0, dI, b1, hZ, bh, dJ, aB, aC, h0, h1 int32
	var aD, dK, bi, bj, h2, h3, h4, dL, bk, b2, b3, h5, h6, bl, h7, h8 int32
	var dM, dN, dO, dP, h9, dQ, b4, b5, bm, b6, ia, b7, b8, aE, V, ib int32
	var dR, bn, bo, ic, id, ie, b9, ig, ih, ii, dS, ij, dT, ik, il, im int32
	var dU, dV, in, bp, N, bq, io, ip, br, iq, ir, bs, ca, is, bt, aF int32
	var it, iu, iv, dW, iw, dX, dY, dZ, d0, d1, ix, d2, iy, aG, W, iz int32
	var d3, iA, d4, iB, iC, cb, iD, d5, iE, d6, aH, d7, d8, X, aI, iF int32
	var iG, iH, iI, d9, iJ, bu, bv, bw, ea, eb, iK, ec, iL, iM, ed, iN int32
	var cc, iO, ee, iP, aJ, iQ, ef, aK, iR, k, l, n, o, p, q, r int32
	var s, t, iS, iT, iU, iV, iW, iX, A, iY, iZ, i0 int32
	var eg, eh, Y, Z, aa, ab, ei int64
	_, _ = fj, gD
	B = 0
	ej = m.G1
	if ej == 2 {
		goto p
	}
	D = l0
	d = l1
	cd = B
	ce = B
	ac = B
	cf = B
	cg = B
	ch = B
	aL = B
	O = B
q:
	ey = m.G1
	if ey == 2 {
		goto r
	}
	i = B
s:
	eF = m.G1
	if eF == 0 {
		goto t
	}
	bx = cd
	by = ce
	g = ch
u:
	eI = m.G1
	if eI == 0 {
		goto v
	}
	aM = bx
	aN = by
	c = cf
	ad = cg
w:
	eL = m.G1
	if eL == 0 {
		goto x
	}
	aO = aM
y:
	eN = m.G1
	ck = 0
	if base.B2i32(eN == ck)|base.B2i32(i == ck) != 0 {
		goto z
	}
A:
	fx = m.G1
	if fx == 0 {
		goto B
	}
	aT = D
	aU = aO
	ag = aN
	ah = ad
C:
	fB = m.G1
	if aU != 0 {
		goto D
	}
	cx = 1
E:
	if cx != 0 {
		goto F
	}
	aV = aT
G:
	fH = m.G1
	if fH == 0 {
		goto H
	}
	e = aV
	cB = aU
	bG = ag
	f = ah
I:
	fK = m.G1
	if fK == 0 {
		goto J
	}
	aj = cB
	P = bG
	ak = aL
K:
	fN = m.G1
	if aj != 0 {
		goto L
	}
	cD = 1
M:
	if cD != 0 {
		goto N
	}
	cF = aj
O:
	fS = m.G1
	if fS == 0 {
		goto P
	}
	cK = cF
	cL = P
	cM = ac
	cN = O
Q:
	cO = cK
	am = cL
	an = cM
	ao = cN
R:
	fT = m.G1
	if fT == 0 {
		goto S
	}
	aX = cO
	bI = ak
T:
	fV = m.G1
	if fV == 0 {
		goto U
	}
	ap = aX
	aY = bI
V:
	fX = m.G1
	if ap != 0 {
		goto W
	}
	cQ = 1
X:
	if cQ != 0 {
		goto Y
	}
	aZ = aY
Z:
	f2 = m.G1
	if f2 == 0 {
		goto aa
	}
	cT = ap
	cU = am
	cV = ao
ab:
	bL = cT
	a0 = cU
	j = aZ
	a1 = cV
h:
	f4 = m.G1
	if f4 == 0 {
		goto ac
	}
	a2 = bL
ad:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(i == 4) != 0 {
		goto ae
	}
af:
	gR = m.G1
	if gR == 0 {
		goto ag
	}
	a8 = a2
	as = a0
	z = an
	Q = a1
ah:
	gV = m.G1
	if gV == 0 {
		goto ai
	}
	at = a8
	R = as
	K = Q
aj:
	g0 = m.G1
	if at != 0 {
		goto ak
	}
	dg = 1
al:
	if dg != 0 {
		goto am
	}
	dh = at
an:
	g5 = m.G1
	if g5 == 0 {
		goto ao
	}
	dj = dh
	dk = R
	a9 = K
ap:
	g6 = m.G1
	if g6 == 0 {
		goto aq
	}
	av = dj
	S = dk
ar:
	g9 = m.G1
	if av != 0 {
		goto as
	}
	dm = 1
at:
	if dm != 0 {
		goto au
	}
	do = av
av:
	he = m.G1
	if he == 0 {
		goto aw
	}
	ds = do
	dt = S
	du = a9
ax:
	ba = ds
	bb = dt
	x = du
d:
	hf = m.G1
	if hf == 0 {
		goto ay
	}
	bc = ba
	T = bb
az:
	hg = m.G1
	if hg == 0 {
		goto aA
	}
	L = bc
	C = z
aB:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(i == 7) != 0 {
		goto aC
	}
	u = T
aD:
	hn = m.G1
	if hn == 0 {
		goto aE
	}
aF:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(i == 8) != 0 {
		goto aG
	}
	be = L
aH:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(i == 9) != 0 {
		goto aI
	}
	dz = u
aJ:
	bW = be
	ax = dz
aK:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(i == 10) != 0 {
		goto aL
	}
	dA = bW
aM:
	hz = m.G1
	if hz == 0 {
		goto aN
	}
	dC = dA
	bX = ax
	ay = C
aO:
	hA = m.G1
	if hA == 0 {
		goto aP
	}
	az = dC
aQ:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(i == 11) != 0 {
		goto aR
	}
	h = bX
aS:
	hF = m.G1
	if hF == 0 {
		goto aT
	}
	bf = az
aU:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(i == 12) != 0 {
		goto aV
	}
	w = ay
aW:
	hK = m.G1
	if hK == 0 {
		goto aX
	}
	dD = bf
	bY = w
aY:
	hO = m.G1
	if hO == 0 {
		goto aZ
	}
	aA = dD
	U = x
a0:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(i == 13) != 0 {
		goto a1
	}
	v = bY
a2:
	hV = m.G1
	if hV != 0 {
		goto a3
	}
	if v == 0 {
		dL = aA
		bk = h
		b2 = v
		b3 = U
		goto a4
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(v))) = ab
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ab
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = dE
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 1
	hW = 65535
	*(*uint16)(unsafe.Add(a, uint32(v)+34)) = uint16(hW)
	hX = 149
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(hX)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = h
	hY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = hY & 4194824
	bg = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if bg <= dE {
		bh = aA
		dJ = bg
		aB = v
		aC = U
		goto a5
	}
	dF = bg
	dG = bg + 1
a6:
	dH = dF
	b0 = v
	dI = U
	b1 = dG
a7:
	hZ = m.G1
	if hZ == 0 {
		goto a8
	}
a9:
	bh = b1
	dJ = dH
	aB = b0
	aC = dI
a5:
	h0 = m.G1
	if h0 == 0 {
		goto ba
	}
	bi = bh
	bj = dJ
bb:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(i == 14) != 0 {
		goto bc
	}
bd:
	h4 = m.G1
	if h4 == 0 {
		b4 = bi
		b5 = bj
		bm = aB
		b6 = aC
		goto i
	}
	dL = bi
	bk = bj
	b2 = aB
	b3 = aC
a4:
	h5 = m.G1
	if h5 == 0 {
		goto be
	}
	bl = dL
bf:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(i == 15) != 0 {
		goto bg
	}
bh:
	dM = bl
	dN = bk
	dO = b2
	dP = b3
bi:
	h9 = m.G1
	if h9 != 0 {
		goto bj
	}
	dQ = 0
bk:
	b4 = dM
	b5 = dN
	bm = dQ
	b6 = dP
i:
	ia = m.G1
	if ia == 0 {
		goto bl
	}
bm:
	b7 = b4
	b8 = b5
	aE = bm
	V = b6
j:
	ib = m.G1
	if ib == 0 {
		goto bn
	}
	bn = b7
	bo = b8
bo:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(i == 16) != 0 {
		goto bp
	}
	b9 = bn
bq:
	ig = m.G1
	if ig == 0 {
		goto br
	}
	bp = b9
	N = bo
	bq = aE
bs:
	io = m.G1
	if io == 0 {
		goto bt
	}
	br = bp
bu:
	iq = m.G1
	if iq == 0 {
		goto bv
	}
	bt = br
	aF = f
bw:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(i == 17) != 0 {
		goto bx
	}
	dW = bt
by:
	iw = m.G1
	if iw == 0 {
		goto bz
	}
	dZ = dW
bA:
	d0 = dZ
	d1 = aF
bB:
	ix = m.G1
	if ix == 0 {
		goto bC
	}
	aG = d0
	W = d1
bD:
	iz = m.G1
	if aG != 0 {
		goto bE
	}
	d3 = 1
bF:
	if d3 != 0 {
		goto bG
	}
	d5 = aG
bH:
	iE = m.G1
	if iE == 0 {
		goto bI
	}
	d7 = d5
	d8 = W
bJ:
	X = d7
	aI = d8
b:
	iF = m.G1
	iG = m.G1
	if iG != 0 {
		goto bK
	}
	iH = *(*int32)(unsafe.Add(a, uint32(d)+44))
	iI = *(*int32)(unsafe.Add(a, uint32(d)+48))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bu = d9
	bv = iH
	bw = iI
	ea = base.B2i32(d9 < iJ)
bL:
	if ea != 0 {
		goto bM
	}
	eb = 1
bN:
	if eb != 0 {
		goto bO
	}
	cc = bu
bP:
	iO = m.G1
	if iO == 0 {
		goto bQ
	}
k:
	iQ = m.G1
	if iQ == 0 {
		goto bR
	}
bS:
	aK = N
c:
	iR = m.G1
	if iR == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 40
	en = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(y)))
	ep = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	er = *(*int32)(unsafe.Add(a, uint32(y)+16))
	es = *(*int32)(unsafe.Add(a, uint32(y)+20))
	et = *(*int32)(unsafe.Add(a, uint32(y)+24))
	eu = *(*int32)(unsafe.Add(a, uint32(y)+28))
	ev = *(*int32)(unsafe.Add(a, uint32(y)+32))
	ew = *(*int32)(unsafe.Add(a, uint32(y)+36))
	ex = *(*int32)(unsafe.Add(a, uint32(y)+4))
	D = eo
	d = ex
	cd = ep
	ce = eq
	ac = er
	cf = es
	cg = et
	ch = eu
	aL = ev
	O = ew
	goto q
a:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = t
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = s
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 40
	m.StepsLeft = b
	return 0
r:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	i = eE
	goto s
t:
	eG = m.G0
	ci = eG - 96
	m.G0 = ci
	eH = *(*int32)(unsafe.Add(a, uint32(D)+40))
	bx = eH
	by = 0
	g = ci
	goto u
v:
	if bx != 0 {
		aK = by
		goto c
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = base.B2i32(cj&33554432 == 0)
	aN = cj
	c = eJ
	ad = eK
	goto w
x:
	if aM != 0 {
		e = D
		cB = aM
		bG = aN
		f = ad
		goto I
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = eM
	aO = g + 32
	goto y
z:
	ae = 0
	eO = m.G1
	if eO == 2 {
		goto bU
	}
	F = D
	bz = ae
	aP = 25296206
	af = aO
	cl = ae
	cm = ae
	bA = ae
bV:
	e0 = m.G1
	if e0 == 2 {
		goto bW
	}
	bB = ae
bX:
	e7 = m.G1
	if e7 == 0 {
		goto bY
	}
	bC = cl
	aQ = cm
bZ:
	fa = m.G1
	if fa == 0 {
		goto b0
	}
	aR = bC
b1:
	fc = m.G1
	co = 0
	if base.B2i32(fc == co)|base.B2i32(bB == co) != 0 {
		goto b2
	}
	bD = af
b3:
	ff = m.G1
	if ff == 0 {
		goto b4
	}
	aS = aP
	bE = aR
	bF = bA
b5:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(bB == 1) != 0 {
		goto b6
	}
b7:
	fl = m.G1
	if fl == 0 {
		goto b8
	}
e:
	fm = m.G1
	if fm == 0 {
		goto b9
	}
l:
	fw = m.G1
	if fw == 1 {
		k = D
		l = d
		n = aO
		o = aN
		p = ac
		q = ad
		r = aL
		s = O
		t = 0
		goto a
	}
	goto A
bU:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 28
	eS = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(E)))
	eU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(E)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(E)+20))
	eY = *(*int32)(unsafe.Add(a, uint32(E)+24))
	eZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = eT
	bz = eZ
	aP = eU
	af = eV
	cl = eW
	cm = eX
	bA = eY
	goto bV
m:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = cv
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ct
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = cu
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 28
	goto l
bW:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bB = e6
	goto bX
bY:
	e8 = m.G0
	cn = e8 - 16
	m.G0 = cn
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+241)))
	bC = base.B2i32(e9 != 2)
	aQ = cn
	goto bZ
b0:
	if bC != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = af
	fb = *(*int32)(unsafe.Add(a, uint32(F)))
	aR = fb
	goto b1
b2:
	m.StepsLeft = b - 1
	fd = Fn2341(m, aR, aP, af)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		cr = aP
		cs = af
		ct = aR
		cu = bA
		cv = 0
		goto m
	}
	bD = fd
	goto b3
b4:
	fg = *(*int32)(unsafe.Add(a, uint32(F)+252))
	cp = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(cp)+108))
	aS = fh
	bE = cp
	bF = fg
	goto b5
b6:
	m.StepsLeft = b - 1
	fj = Fn3057(m, bE, 192, aS, bF, 0, bD, -7)
	a = m.M
	b = m.StepsLeft
	cq = 1
	fk = m.G1
	if fk == cq {
		cr = aS
		cs = bD
		ct = bE
		cu = bF
		cv = cq
		goto m
	}
	goto b7
b8:
	if bz == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(F)+252)) = aS
	goto e
b9:
	m.G0 = aQ + 16
	goto l
B:
	fy = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fz = *(*int32)(unsafe.Add(a, uint32(c)+112))
	fA = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aT = cw
	aU = base.B2i32(cw < fz)
	ag = fA
	ah = fy
	goto C
D:
	cx = fB
	goto E
F:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(i == 1) != 0 {
		goto ca
	}
	cz = aT
cb:
	fF = m.G1
	if fF == 0 {
		goto cc
	}
	aV = cz
	goto G
ca:
	m.StepsLeft = b - 1
	fD = Fn2494(m, c, 10, ah, ag, 0)
	a = m.M
	b = m.StepsLeft
	cy = 1
	fE = m.G1
	if fE == cy {
		k = aT
		l = d
		n = aU
		o = ag
		p = ac
		q = ah
		r = aL
		s = O
		t = cy
		goto a
	}
	cz = fD
	goto cb
cc:
	fG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aK = fG
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aV + 1
	fI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ai = fI + aV*20
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = cA
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(ai))) = 10
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aK = fJ
	goto c
J:
	fL = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bH = fL + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bH
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bH
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bG | 33554432
	cC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aj = base.B2i32(cC < fM)
	P = cC
	ak = bH
	goto K
L:
	cD = fN
	goto M
N:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(i == 2) != 0 {
		goto cd
	}
	aW = aj
ce:
	fR = m.G1
	if fR == 0 {
		goto cf
	}
	cF = aW
	goto O
cd:
	cE = 0
	m.StepsLeft = b - 1
	fP = Fn2494(m, c, 75, cE, ak, cE)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		k = e
		l = d
		n = aj
		o = P
		p = ac
		q = f
		r = ak
		s = O
		t = 2
		goto a
	}
	aW = fP
	goto ce
cf:
	cO = aW
	am = P
	an = aW + 1
	ao = O
	goto R
P:
	cG = P + 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cI = P * 20
	al = cH + cI
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(al))) = 75
	cK = cH
	cL = al
	cM = cG
	cN = cI
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = an
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aX = fU & 64
	bI = 0
	goto T
U:
	if aX != 0 {
		bL = aX
		a0 = am
		j = bI
		a1 = ao
		goto h
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ap = base.B2i32(cP < fW)
	aY = cP
	goto V
W:
	cQ = fX
	goto X
Y:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(i == 3) != 0 {
		goto cg
	}
	bK = aY
ch:
	f1 = m.G1
	if f1 == 0 {
		bL = ap
		a0 = am
		j = bK
		a1 = ao
		goto h
	}
	aZ = bK
	goto Z
cg:
	bJ = 0
	m.StepsLeft = b - 1
	fZ = Fn2494(m, c, 15, bJ, bJ, bJ)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		k = e
		l = d
		n = ap
		o = am
		p = an
		q = f
		r = aY
		s = ao
		t = 3
		goto a
	}
	bK = fZ
	goto ch
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aZ + 1
	cR = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cS = aZ * 20
	aq = cR + cS
	eg = 0
	*(*int64)(unsafe.Add(a, uint32(aq)+1)) = eg
	f3 = 15
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(f3)
	*(*int64)(unsafe.Add(a, uint32(aq)+9)) = eg
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = 0
	cT = cR
	cU = aq
	cV = cS
	goto ab
ac:
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f5
	if j != 0 {
		goto ci
	}
	cW = 25378962
cj:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cW
	a2 = g + 16
	goto ad
ci:
	cW = 25404212
	goto cj
ae:
	a3 = 0
	f7 = m.G1
	if f7 == 2 {
		goto ck
	}
	I = e
	bM = 1
	a4 = 25296185
	ar = a2
	cX = a3
	cY = a3
	bN = a3
cl:
	gj = m.G1
	if gj == 2 {
		goto cm
	}
	bO = a3
cn:
	gr = m.G1
	if gr == 0 {
		goto co
	}
	bP = cX
	a5 = cY
cp:
	gu = m.G1
	if gu == 0 {
		goto cq
	}
	a6 = bP
cr:
	gw = m.G1
	c0 = 0
	if base.B2i32(gw == c0)|base.B2i32(bO == c0) != 0 {
		goto cs
	}
	bQ = ar
ct:
	gz = m.G1
	if gz == 0 {
		goto cu
	}
	a7 = a4
	bR = a6
	bS = bN
cv:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(bO == 1) != 0 {
		goto cw
	}
cx:
	gF = m.G1
	if gF == 0 {
		goto cy
	}
f:
	gG = m.G1
	if gG == 0 {
		goto cz
	}
n:
	gQ = m.G1
	if gQ == 1 {
		k = e
		l = d
		n = a2
		o = a0
		p = an
		q = f
		r = j
		s = a1
		t = 4
		goto a
	}
	goto af
ck:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 28
	gb = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(H)))
	gd = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(H)+16))
	gg = *(*int32)(unsafe.Add(a, uint32(H)+20))
	gh = *(*int32)(unsafe.Add(a, uint32(H)+24))
	gi = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = gc
	bM = gi
	a4 = gd
	ar = ge
	cX = gf
	cY = gg
	bN = gh
	goto cl
o:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = c7
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = c4
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = c5
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = c6
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 28
	goto n
cm:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	bO = gq
	goto cn
co:
	gs = m.G0
	cZ = gs - 16
	m.G0 = cZ
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(I)+241)))
	bP = base.B2i32(gt != 2)
	a5 = cZ
	goto cp
cq:
	if bP != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ar
	gv = *(*int32)(unsafe.Add(a, uint32(I)))
	a6 = gv
	goto cr
cs:
	m.StepsLeft = b - 1
	gx = Fn2341(m, a6, a4, ar)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		c3 = a4
		c4 = ar
		c5 = a6
		c6 = bN
		c7 = 0
		goto o
	}
	bQ = gx
	goto ct
cu:
	gA = *(*int32)(unsafe.Add(a, uint32(I)+252))
	c1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(c1)+108))
	a7 = gB
	bR = c1
	bS = gA
	goto cv
cw:
	m.StepsLeft = b - 1
	gD = Fn3057(m, bR, 192, a7, bS, 0, bQ, -7)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	gE = m.G1
	if gE == c2 {
		c3 = a7
		c4 = bQ
		c5 = bR
		c6 = bS
		c7 = c2
		goto o
	}
	goto cx
cy:
	if bM == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(I)+252)) = a7
	goto f
cz:
	m.G0 = a5 + 16
	goto n
ag:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	c8 = base.B2i32(gS != 139)
	if c8 == 0 {
		goto cA
	}
	bT = 1
cB:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	da = c9 + bT
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = da
	eh = 0
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = eh
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = eh
	db = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = db
	a8 = c8
	as = bT
	z = db
	Q = da
	goto ah
cA:
	gT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	bT = gU
	goto cB
ai:
	if a8 != 0 {
		dj = a8
		dk = as
		a9 = Q
		goto ap
	}
	gW = 8
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(gW)
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if gX&1 == 0 {
		goto g
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if dc == 0 {
		goto g
	}
	gY = *(*int32)(unsafe.Add(a, uint32(dc)+16))
	if gY == 0 {
		goto g
	}
	dd = as + Q
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dd
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Q + 1
	de = dd
cC:
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = as
	df = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	at = base.B2i32(df < gZ)
	R = df
	K = de
	goto aj
g:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = z
	de = Q
	goto cC
ak:
	dg = g0
	goto al
am:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(i == 5) != 0 {
		goto cD
	}
	bU = at
cE:
	g4 = m.G1
	if g4 == 0 {
		ba = bU
		bb = R
		x = K
		goto d
	}
	dh = bU
	goto an
cD:
	m.StepsLeft = b - 1
	g2 = Fn2494(m, c, 76, 0, z, K)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		k = e
		l = d
		n = at
		o = R
		p = z
		q = f
		r = j
		s = K
		t = 5
		goto a
	}
	bU = g2
	goto cE
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = R + 1
	di = *(*int32)(unsafe.Add(a, uint32(c)+104))
	au = di + R*20
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(au))) = 76
	ba = di
	bb = au
	x = K
	goto d
aq:
	g7 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(g7)
	dl = *(*int32)(unsafe.Add(a, uint32(c)+108))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	av = base.B2i32(dl < g8)
	S = dl
	goto ar
as:
	dm = g9
	goto at
au:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(i == 6) != 0 {
		goto cF
	}
	bV = av
cG:
	hd = m.G1
	if hd == 0 {
		ba = bV
		bb = S
		x = a9
		goto d
	}
	do = bV
	goto av
cF:
	dn = 0
	m.StepsLeft = b - 1
	hb = Fn2494(m, c, 72, dn, z, dn)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		k = e
		l = d
		n = av
		o = S
		p = z
		q = f
		r = j
		s = a9
		t = 6
		goto a
	}
	bV = hb
	goto cG
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = S + 1
	dp = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dq = S * 20
	aw = dp + dq
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = dr
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = dr
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(aw))) = 72
	ds = dp
	dt = aw
	du = dq
	goto ax
ay:
	dv = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bc = base.B2i32(dv == 0)
	T = dv
	goto az
aA:
	if bc != 0 {
		dC = bc
		bX = T
		ay = z
		goto aO
	}
	bd = *(*int32)(unsafe.Add(a, uint32(T)+12))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+5)))
	if hh&8 != 0 {
		goto cH
	}
cI:
	hj = *(*int32)(unsafe.Add(a, uint32(e)))
	L = hj
	C = bd
	goto aB
cH:
	dw = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	hi = base.B2i32(uint32(dw) < 2)
	if uint32(dw) < 2 {
		b7 = hi
		b8 = T
		aE = bd
		V = x
		goto j
	}
	goto cI
aC:
	m.StepsLeft = b - 1
	hl = Fn2279(m, L, 52)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		k = e
		l = d
		n = L
		o = T
		p = C
		q = f
		r = j
		s = x
		t = 7
		goto a
	}
	u = hl
	goto aD
aE:
	dx = 0
	if u == dx {
		bW = L
		ax = dx
		goto aK
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(u))) = Y
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = Y
	ho = 65535
	*(*uint16)(unsafe.Add(a, uint32(u)+34)) = uint16(ho)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 545261568
	hp = 17308
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(hp)
	goto aF
aG:
	dy = 0
	m.StepsLeft = b - 1
	hr = Fn3082(m, L, C, dy, dy)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		k = e
		l = d
		n = L
		o = u
		p = C
		q = f
		r = j
		s = x
		t = 8
		goto a
	}
	be = hr
	goto aH
aI:
	m.StepsLeft = b - 1
	hu = Fn2969(m, e, 53, be, u)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		k = e
		l = d
		n = be
		o = u
		p = C
		q = f
		r = j
		s = x
		t = 9
		goto a
	}
	dz = hu
	goto aJ
aL:
	m.StepsLeft = b - 1
	hx = Fn3111(m, e, 1493, C)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		k = e
		l = d
		n = bW
		o = ax
		p = C
		q = f
		r = j
		s = x
		t = 10
		goto a
	}
	dA = hx
	goto aM
aN:
	dB = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(dB)+12)) = ax
	b7 = dB
	b8 = ax
	aE = C
	V = x
	goto j
aP:
	hB = *(*int32)(unsafe.Add(a, uint32(e)))
	az = hB
	goto aQ
aR:
	m.StepsLeft = b - 1
	hD = Fn2279(m, az, 52)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		k = e
		l = d
		n = az
		o = bX
		p = ay
		q = f
		r = j
		s = x
		t = 11
		goto a
	}
	h = hD
	goto aS
aT:
	if h != 0 {
		dD = az
		bY = ay
		goto aY
	}
	hG = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = hG
	goto aU
aV:
	m.StepsLeft = b - 1
	hI = Fn2279(m, bf, 52)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		k = e
		l = d
		n = bf
		o = h
		p = ay
		q = f
		r = j
		s = x
		t = 12
		goto a
	}
	w = hI
	goto aW
aX:
	hL = base.B2i32(w == 0)
	if w == 0 {
		dM = hL
		dN = h
		dO = w
		dP = x
		goto bi
	}
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(w))) = Z
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = Z
	hM = 65535
	*(*uint16)(unsafe.Add(a, uint32(w)+34)) = uint16(hM)
	hN = 149
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(hN)
	dH = h
	b0 = w
	dI = x
	b1 = 1
	goto a7
aZ:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(h))) = aa
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aa
	bZ = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bZ
	hP = 65535
	*(*uint16)(unsafe.Add(a, uint32(h)+34)) = uint16(hP)
	hQ = 156
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(hQ)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 276826112
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = bZ
	hR = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = bZ
	U = hR
	goto a0
a1:
	m.StepsLeft = b - 1
	hT = Fn2279(m, U, 52)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		k = e
		l = d
		n = aA
		o = h
		p = bY
		q = f
		r = j
		s = U
		t = 13
		goto a
	}
	v = hT
	goto a2
a3:
	dF = h
	dG = aA
	goto a6
a8:
	*(*int32)(unsafe.Add(a, uint32(b0)+24)) = b1
	goto a9
ba:
	h1 = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(h1)+140))
	dK = base.B2i32(bh <= aD)
	if bh <= aD {
		b4 = dK
		b5 = aD
		bm = aB
		b6 = aC
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	bi = dK
	bj = aD
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn2323(m, e, 25360345, g)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		k = e
		l = d
		n = bi
		o = bj
		p = aB
		q = f
		r = j
		s = aC
		t = 14
		goto a
	}
	goto bd
be:
	h6 = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = h6
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn2255(m, bl, bk)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		k = e
		l = d
		n = bl
		o = bk
		p = b2
		q = f
		r = j
		s = b3
		t = 15
		goto a
	}
	goto bh
bj:
	dQ = dO
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bm
	goto bm
bn:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dR
	bn = g + 40
	bo = dR
	goto bo
bp:
	m.StepsLeft = b - 1
	id = Fn2981(m, e, f, bn)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		k = e
		l = d
		n = bn
		o = bo
		p = aE
		q = f
		r = j
		s = V
		t = 16
		goto a
	}
	b9 = id
	goto bq
br:
	if b9 != 0 {
		goto cJ
	}
	dS = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dS
	if j != 0 {
		goto cK
	}
	dV = aE
cL:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	bp = base.B2i32(in != 8)
	N = dS
	bq = dV
	goto bs
cJ:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ih)
	ii = 182
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ii)
	aK = bo
	goto c
cK:
	ij = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dT = 28481160
	ik = *(*int32)(unsafe.Add(a, uint32(c)))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ik)+83)))
	if il != 0 {
		goto cM
	}
	im = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dU = im + j*20
cN:
	*(*int32)(unsafe.Add(a, uint32(dU)+8)) = ij
	dV = dT
	goto cL
cM:
	dU = dT
	goto cN
bt:
	if bp != 0 {
		X = bp
		aI = f
		goto b
	}
	ip = *(*int32)(unsafe.Add(a, uint32(f)+44))
	br = ip
	goto bu
bv:
	if br != 0 {
		d0 = br
		d1 = f
		goto bB
	}
	ir = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(ir)+8))
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = ca
	ei = 0
	*(*int64)(unsafe.Add(a, uint32(g)+84)) = ei
	*(*int64)(unsafe.Add(a, uint32(g)+76)) = ei
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 1507
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = e
	is = base.B2i32(bs == ca)
	if bs == ca {
		X = is
		aI = bs
		goto b
	}
	bt = g + 68
	aF = bs
	goto bw
bx:
	m.StepsLeft = b - 1
	iu = Fn2478(m, bt, aF)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		k = e
		l = d
		n = bt
		o = N
		p = bq
		q = aF
		r = j
		s = V
		t = 17
		goto a
	}
	dW = iu
	goto by
bz:
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(g)+88)))
	dY = base.B2i32(dX == 0)
	if dX == 0 {
		X = dY
		aI = aF
		goto b
	}
	dZ = dY
	goto bA
bC:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	iy = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aG = base.B2i32(d2 < iy)
	W = d2
	goto bD
bE:
	d3 = iz
	goto bF
bG:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(i == 18) != 0 {
		goto cO
	}
	cb = aG
cP:
	iD = m.G1
	if iD == 0 {
		X = cb
		aI = W
		goto b
	}
	d5 = cb
	goto bH
cO:
	d4 = 0
	m.StepsLeft = b - 1
	iB = Fn2494(m, c, 184, N, d4, d4)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		k = e
		l = d
		n = aG
		o = N
		p = bq
		q = W
		r = j
		s = V
		t = 18
		goto a
	}
	cb = iB
	goto cP
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = W + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aH = d6 + W*20
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aH))) = 184
	d7 = d6
	d8 = aH
	goto bJ
bK:
	bu = d
	bv = aI
	bw = j
	ea = X
	goto bL
bM:
	eb = iF
	goto bN
bO:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(i == 19) != 0 {
		goto cQ
	}
	ed = bu
cR:
	iN = m.G1
	if iN == 0 {
		goto k
	}
	cc = ed
	goto bP
cQ:
	ec = 1
	m.StepsLeft = b - 1
	iL = Fn2494(m, c, 68, bw, bv, ec)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == ec {
		k = e
		l = bu
		n = X
		o = N
		p = bq
		q = bv
		r = bw
		s = V
		t = 19
		goto a
	}
	ed = iL
	goto cR
bQ:
	ee = 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cc + ee
	iP = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aJ = iP + cc*20
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = ee
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 68
	goto k
bR:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ef
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(ef)
	goto bS
bT:
	m.G0 = g + 96
	m.StepsLeft = b
	return aK
}
func Fn4386(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, fY, fZ, f0, f1, f2, w, f3, f4, f5, f6, f7, f8, f9, ga, t int32
	var c, dr, ds, u, dt, du, r, gb, gc, gd, ge, gf, gg, gh, g, gi int32
	var gj, dv, dw, dx, dy, dz, ag, s, e, gk, gl, dA, gm, dB, gn, dC int32
	var cm, gp, dD, gq, gr, dE, gs, a3, gt, dF, gu, cn, co, dG, dH, dI int32
	var gv, dJ, dK, cp, gw, gx, a4, gy, dL, gz, gA, dM, cq, gB, gC, a5 int32
	var gD, gE, gF, cr, cs, dN, gG, gH, ct, dO, dP, gI, gJ, dQ, dR, dS int32
	var d, aa, cu, gK, dT, cv, gL, gM, cw, cx, dU, dV, gN, gO, gP, gQ int32
	var cy, dW, dX, gR, gS, dY, dZ, ay, gT, gU, az, cz, gV, a6, gW, gX int32
	var gY, x, gZ, a7, g0, cA, cB, g1, g2, g3, g4, d0, y, cC, g5, d1 int32
	var g6, cD, cE, g7, g8, a8, a9, g9, d2, ah, ba, ha, d3, ai, d4, d5 int32
	var hb, d6, hc, d7, ab, hd, cF, bb, cG, cH, he, hf, aj, K, z, hg int32
	var hh, hi, hj, cI, hk, d8, cJ, hl, cK, hm, hn, ho, hp, hq, d9, hr int32
	var hs, ea, eb, ht, hu, hv, hw, hx, hy, hz, ec, hA, hB, ed, hC, bc int32
	var bd, hD, hE, ee, be, hF, ef, hG, hH, eg, cL, hI, hJ, hK, hL, hM int32
	var hN, hO, eh, hP, hQ, hR, ei, hS, A, hT, hU, hV, hW, ej, ak, bf int32
	var hX, bg, hY, hZ, bh, aA, aB, h0, h1, h2, bi, h3, ek, h4, el, em int32
	var al, bj, bk, bl, h5, en, eo, ep, eq, aC, L, B, bm, h6, h7, bn int32
	var h8, bo, h9, bp, ia, ib, ic, id, ie, cM, ig, ih, ii, ac, cN, cO int32
	var ij, ik, il, im, in, io, ip, cP, iq, er, ir, is, ad, it, cQ, iu int32
	var cR, es, et, eu, ev, ew, ex, ey, ez, bq, eA, iv, cS, iw, ix, eB int32
	var iy, iz, eC, eD, eE, eF, iA, iB, iC, iD, iE, iF, cT, iG, iH, iI int32
	var eG, iJ, aD, iK, iL, cU, iM, eH, cV, iN, cW, iO, iP, iQ, iR, iS int32
	var eI, iT, iU, eJ, eK, iV, iW, iX, iY, iZ, i0, i1, eL, i2, i3, eM int32
	var i4, br, bs, i5, i6, eN, bt, i7, eO, i8, i9, eP, cX, ja, jb, jc int32
	var jd, je, jf, jg, eQ, jh, ji, jj, eR, jk, C, jl, jm, jn, jo, eS int32
	var am, bu, jp, bv, jq, jr, bw, aE, aF, js, jt, ju, bx, jv, eT, jw int32
	var eU, eV, an, by, bz, bA, jx, eW, eX, eY, eZ, cY, bB, bC, bD, jy int32
	var jz, bE, bF, jA, jB, e0, bG, aG, ao, jC, jD, cZ, jE, e1, c0, jF int32
	var c1, jG, jH, jI, jJ, jK, e2, jL, jM, e3, e4, jN, jO, jP, jQ, jR int32
	var jS, jT, e5, jU, jV, e6, jW, bH, bI, jX, jY, e7, bJ, jZ, e8, j0 int32
	var j1, e9, c2, j2, j3, j4, j5, j6, j7, j8, fa, j9, ka, kb, fb, kc int32
	var D, kd, ke, kf, kg, fc, ap, bK, kh, bL, ki, kj, bM, aH, aI, kk int32
	var kl, km, bN, kn, fd, ko, fe, ff, aq, bO, bP, bQ, kp, fg, fh, fi int32
	var fj, ar, ae, E, bR, kq, kr, bS, ks, kt, bT, ku, c3, fk, c4, kv int32
	var c5, kw, kx, ky, kz, kA, fl, kB, kC, fm, fn, kD, kE, kF, kG, kH int32
	var kI, kJ, fo, kK, kL, fp, kM, bU, bV, kN, kO, fq, bW, kP, fr, kQ int32
	var kR, fs, c6, kS, kT, kU, kV, kW, kX, kY, ft, kZ, k0, k1, fu, k2 int32
	var F, k3, k4, fv, k5, fw, as, bX, k6, c7, k7, bY, aJ, aK, k8, k9 int32
	var la, bZ, lb, fx, lc, fy, fz, at, b0, b1, b2, fA, ld, fB, aL, aM int32
	var aN, aO, b3, le, lf, b4, lg, lh, li, c8, lj, b5, c9, da, db, dc int32
	var lk, ll, dd, de, G, H, v, lm, b6, fC, df, aP, ln, fD, dg, lo int32
	var dh, lp, lq, lr, ls, lt, fE, lu, lv, fF, fG, lw, lx, ly, lz, lA int32
	var lB, lC, fH, lD, lE, fI, lF, b7, b8, lG, lH, fJ, b9, lI, fK, lJ int32
	var lK, fL, di, lL, lM, lN, lO, lP, lQ, lR, fM, lS, lT, lU, fN, lV int32
	var N, lW, lX, lY, lZ, fO, au, ca, l2, dj, l3, cb, aQ, aR, l4, l5 int32
	var l6, cc, l7, l8, fP, av, cd, ce, cf, fQ, l9, fR, O, P, Q, R int32
	var cg, ma, aS, fS, mb, fT, mc, fU, md, me, aT, ch, mf, mg, I, S int32
	var T, U, V, W, X, mh, fV, ci, dk, dl, dm, dn, do, mi, mj, cj int32
	var mk, ml, mm, aU, aV, aW, aX, aY, aZ, a0, mn, mo, dp, mp, mq, mr int32
	var h, i, j, k, l, n, o, p, ms, mt, mu, mv, mw, mx, J, my int32
	var mz, mA int32
	var mB, aw, ax, a1, fW, ck, af, mC, cl, f, fX, Y, dq, a2, q int64
	Z = 0
	fY = m.G1
	if fY == 2 {
		goto N
	}
	t = l0
	c = l1
	dr = Z
	ds = Z
	u = Z
	dt = Z
	du = Z
	r = Z
	aw = 0
O:
	gb = m.G1
	if gb == 2 {
		goto P
	}
	g = Z
Q:
	gi = m.G1
	if gi == 0 {
		goto R
	}
	dz = dr
	ag = ds
	s = dt
	e = du
S:
	gk = m.G1
	if gk == 0 {
		goto T
	}
	cm = dz
U:
	gp = m.G1
	dD = 0
	if base.B2i32(gp == dD)|base.B2i32(g == dD) != 0 {
		goto V
	}
	dE = cm
W:
	gs = m.G1
	if gs == 0 {
		goto X
	}
	cp = dE
Y:
	gw = m.G1
	if gw == 0 {
		goto Z
	}
	a4 = t
aa:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(g == 1) != 0 {
		goto ab
	}
ac:
	gA = m.G1
	if gA == 0 {
		goto ad
	}
	dM = a4
	cq = cp
ae:
	gB = m.G1
	if gB == 0 {
		goto af
	}
	a5 = dM
ag:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(g == 2) != 0 {
		goto ah
	}
ai:
	gF = m.G1
	if gF == 0 {
		goto aj
	}
	cr = a5
	cs = cq
	dN = ag
	a1 = aw
ak:
	gG = m.G1
	if gG == 0 {
		goto al
	}
	dS = dN
am:
	d = cr
	aa = cs
	cu = dS
	ck = a1
m:
	gK = m.G1
	if gK == 0 {
		goto an
	}
	az = aa
	cz = cu
	f = ck
ao:
	gV = m.G1
	if gV == 0 {
		goto ap
	}
	a6 = cz
aq:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(g == 3) != 0 {
		goto ar
	}
	x = az
as:
	gZ = m.G1
	if gZ == 0 {
		goto at
	}
	a7 = a6
au:
	g0 = m.G1
	if g0 == 0 {
		goto av
	}
	cB = a7
aw:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(g == 4) != 0 {
		goto ax
	}
ay:
	g3 = m.G1
	if g3 == 0 {
		goto az
	}
	d0 = x
aA:
	y = d0
	cC = cB
n:
	g5 = m.G1
	if g5 == 0 {
		goto aB
	}
	cE = cC
aC:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(g == 5) != 0 {
		goto aD
	}
aE:
	a8 = y
	a9 = cE
f:
	g9 = m.G1
	if g9 == 0 {
		goto aF
	}
	ah = a8
	ba = a9
aG:
	ha = m.G1
	if ha == 0 {
		goto aH
	}
	bb = ah
	cG = ba
	cH = u
aI:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(g == 6) != 0 {
		goto aJ
	}
aK:
	aj = bb
	K = cG
	z = cH
c:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(g == 7) != 0 {
		goto aL
	}
aM:
	hi = m.G1
	if hi == 0 {
		goto aN
	}
	cI = aj
aO:
	hk = m.G1
	if hk == 0 {
		goto aP
	}
	cJ = cI
aQ:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(g == 8) != 0 {
		goto aR
	}
	A = K
aS:
	hT = m.G1
	if hT == 0 {
		goto aT
	}
	ak = cJ
	bf = z
aU:
	hX = m.G1
	if hX == 0 {
		goto aV
	}
	bh = A
	aA = bf
	aB = r
aW:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(g == 9) != 0 {
		goto aX
	}
	bi = bh
aY:
	h3 = m.G1
	if h3 == 0 {
		goto aZ
	}
	el = ak
	em = bi
a0:
	al = el
	bj = em
	bk = aA
	bl = aB
g:
	h5 = m.G1
	if h5 != 0 {
		goto a1
	}
	en = c + 16
	if al != 0 {
		goto a2
	}
	eo = en
a3:
	ep = en
	eq = eo
a4:
	aC = ep
	L = bk
	B = bl
	bm = eq
o:
	h6 = m.G1
	if h6 == 0 {
		goto a5
	}
	bn = bm
a6:
	h8 = m.G1
	if h8 == 0 {
		goto a7
	}
	bo = bn
a8:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(g == 10) != 0 {
		goto a9
	}
	aD = aC
ba:
	iK = m.G1
	if iK == 0 {
		goto bb
	}
	cU = bo
bc:
	iM = m.G1
	if iM == 0 {
		goto bd
	}
	cV = cU
be:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(g == 11) != 0 {
		goto bf
	}
	C = aD
bg:
	jl = m.G1
	if jl == 0 {
		goto bh
	}
	am = cV
	bu = L
bi:
	jp = m.G1
	if jp == 0 {
		goto bj
	}
	bw = C
	aE = bu
	aF = B
bk:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(g == 12) != 0 {
		goto bl
	}
	bx = bw
bm:
	jv = m.G1
	if jv == 0 {
		goto bn
	}
	eU = am
	eV = bx
bo:
	an = eU
	by = eV
	bz = aE
	bA = aF
h:
	jx = m.G1
	if jx != 0 {
		goto bp
	}
	eW = c + 16
	if an != 0 {
		goto bq
	}
	eX = eW
br:
	eY = eW
	eZ = eX
bs:
	cY = eY
	bB = bz
	bC = bA
	bD = eZ
p:
	jy = m.G1
	if jy == 0 {
		goto bt
	}
	bE = bD
	bF = cY
bu:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(g == 13) != 0 {
		goto bv
	}
bw:
	e0 = bE
	bG = bF
	aG = bB
	ao = bC
bx:
	jC = m.G1
	if jC == 0 {
		goto by
	}
	cZ = e0
bz:
	jE = m.G1
	if jE == 0 {
		goto bA
	}
	c0 = cZ
bB:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(g == 14) != 0 {
		goto bC
	}
	D = bG
bD:
	kd = m.G1
	if kd == 0 {
		goto bE
	}
	ap = c0
	bK = aG
bF:
	kh = m.G1
	if kh == 0 {
		goto bG
	}
	bM = D
	aH = bK
	aI = ao
bH:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(g == 15) != 0 {
		goto bI
	}
	bN = bM
bJ:
	kn = m.G1
	if kn == 0 {
		goto bK
	}
	fe = ap
	ff = bN
bL:
	aq = fe
	bO = ff
	bP = aH
	bQ = aI
i:
	kp = m.G1
	if kp != 0 {
		goto bM
	}
	fg = c + 16
	if aq != 0 {
		goto bN
	}
	fh = fg
bO:
	fi = fg
	fj = fh
bP:
	ar = fi
	ae = bP
	E = bQ
	bR = fj
q:
	kq = m.G1
	if kq == 0 {
		goto bQ
	}
	bS = bR
bR:
	ks = m.G1
	if ks == 0 {
		goto bS
	}
	bT = bS
bT:
	ku = m.G1
	if ku == 0 {
		goto bU
	}
	c4 = bT
bV:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(g == 16) != 0 {
		goto bW
	}
	F = ar
bX:
	k3 = m.G1
	if k3 == 0 {
		goto bY
	}
	as = c4
	bX = ae
bZ:
	k6 = m.G1
	if k6 == 0 {
		goto b0
	}
	bY = F
	aJ = bX
	aK = E
b1:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(g == 17) != 0 {
		goto b2
	}
	bZ = bY
b3:
	lb = m.G1
	if lb == 0 {
		goto b4
	}
	fy = as
	fz = bZ
b5:
	at = fy
	b0 = fz
	b1 = aJ
	b2 = aK
j:
	if at != 0 {
		goto b6
	}
	fA = c + 16
b7:
	ld = m.G1
	if ld != 0 {
		goto b8
	}
	fB = fA
b9:
	aL = at
	aM = b0
	aN = b1
	aO = b2
	b3 = fB
r:
	le = m.G1
	if le == 0 {
		goto ca
	}
	b4 = b3
cb:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(g == 18) != 0 {
		goto cc
	}
	c8 = b4
cd:
	lj = m.G1
	if lj == 0 {
		dd = c8
		de = aL
		G = aM
		H = aN
		v = aO
		goto ce
	}
	b5 = c8
	c9 = aL
	da = aM
	db = aN
	dc = aO
cf:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(g == 19) != 0 {
		goto cg
	}
ch:
	dd = b5
	de = c9
	G = da
	H = db
	v = dc
ce:
	lm = m.G1
	if lm == 0 {
		goto ci
	}
	df = dd
	aP = de
cj:
	ln = m.G1
	if ln == 0 {
		goto ck
	}
	dg = df
cl:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(g == 20) != 0 {
		goto cm
	}
	N = e
cn:
	lW = m.G1
	if lW == 0 {
		goto co
	}
	au = dg
	ca = aP
cp:
	l2 = m.G1
	if l2 == 0 {
		goto cq
	}
	cb = ca
	aQ = G
	aR = H
cr:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(g == 21) != 0 {
		goto cs
	}
	cc = cb
ct:
	l7 = m.G1
	if l7 == 0 {
		goto cu
	}
	fP = au
cv:
	av = fP
	cd = cc
	ce = aQ
	cf = aR
k:
	if av != 0 {
		goto cw
	}
	fQ = d + 16
cx:
	l9 = m.G1
	if l9 != 0 {
		goto cy
	}
	fR = fQ
cz:
	O = cd
	P = ce
	Q = cf
	R = N
	cg = fR
s:
	ma = m.G1
	if ma == 0 {
		goto cA
	}
	ch = cg
cB:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(g == 22) != 0 {
		goto cC
	}
cD:
	I = d
	S = ch
	T = O
	U = P
	V = Q
	W = R
	X = v
	Y = f
b:
	mh = m.G1
	if mh == 0 {
		goto cE
	}
	fV = I
	ci = S
	dk = T
	dl = U
	dm = V
	dn = W
	do = X
	dq = Y
cF:
	mi = m.G1
	if mi == 0 {
		goto cG
	}
	cj = fV
cH:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(g == 23) != 0 {
		goto cI
	}
cJ:
	mm = m.G1
	if mm == 0 {
		goto cK
	}
	aU = cj
	aV = ci
	aW = dk
	aX = dl
	aY = dm
	aZ = dn
	a0 = do
	a2 = dq
d:
	mn = m.G1
	if mn == 0 {
		goto cL
	}
	dp = aU
cM:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(g == 24) != 0 {
		goto cN
	}
cO:
	mr = m.G1
	if mr == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 40
	f2 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(w)))
	f4 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	f8 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	f9 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	mB = *(*int64)(unsafe.Add(a, uint32(w)+32))
	ga = *(*int32)(unsafe.Add(a, uint32(w)+4))
	t = f3
	c = ga
	dr = f4
	ds = f5
	u = f6
	dt = f7
	du = f8
	r = f9
	aw = mB
	goto O
a:
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = p
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 4
	mx = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = q
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 40
	m.StepsLeft = b
	return 0
P:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	g = gh
	goto Q
R:
	gj = m.G0
	dv = gj - 16
	m.G0 = dv
	dw = 0
	dx = base.B2i32(t == dw)
	dy = base.B2i32(t&3 != dw)
	dz = dx
	ag = dy
	s = dv
	e = dx | dy
	goto S
T:
	if e != 0 {
		goto t
	}
	gl = *(*int32)(unsafe.Add(a, uint32(t)))
	if gl&31 != 2 {
		goto t
	}
	dA = *(*int32)(unsafe.Add(a, _consts[23]))
	gm = base.B2i32(dA == c)
	if dA == c {
		cp = gm
		goto Y
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	gn = base.B2i32(dB&8223 == 8194)
	if dB&8223 == 8194 {
		dM = t
		cq = gn
		goto ae
	}
t:
	dC = base.B2i32(t == c)
	if t == c {
		I = t
		S = c
		T = dC
		U = ag
		V = u
		W = e
		X = r
		Y = aw
		goto b
	}
	cm = dC
	goto U
V:
	m.StepsLeft = b - 1
	gq = Fn7605(m, t, c)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		h = t
		i = c
		j = cm
		k = ag
		l = u
		n = e
		o = r
		q = aw
		p = 0
		goto a
	}
	dE = gq
	goto W
X:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ax = *(*int64)(unsafe.Add(a, uint32(c+80)))
	gt = base.B2i32(ax != 0)
	if ax != 0 {
		cr = t
		cs = a3
		dN = gt
		a1 = ax
		goto ak
	}
	dF = *(*int32)(unsafe.Add(a, _consts[24]))
	if dF != 0 {
		d = t
		aa = a3
		cu = dF
		ck = ax
		goto m
	}
	gu = m.G0
	cn = 16
	co = gu - cn
	m.G0 = co
	m.StepsLeft = b - 1
	dG = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(dG+28)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH+12)))
	gv = *(*int32)(unsafe.Add(a, uint32(dH+cn)))
	dJ = *(*int32)(unsafe.Add(a, uint32(gv+32)))
	m.G0 = co + cn
	dK = base.B2i32(base.B2i32(dJ == dI) == 0)
	if base.B2i32(dJ == dI) == 0 {
		aU = t
		aV = c
		aW = a3
		aX = dK
		aY = u
		aZ = e
		a0 = r
		a2 = ax
		goto d
	}
	d = t
	aa = a3
	cu = dK
	ck = ax
	goto m
Z:
	gx = *(*int32)(unsafe.Add(a, _consts[21]))
	a4 = gx
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5048(m, a4, 25192232, 0)
	a = m.M
	b = m.StepsLeft
	dL = 1
	gz = m.G1
	if gz == dL {
		h = a4
		i = c
		j = cp
		k = ag
		l = u
		n = e
		o = r
		q = aw
		p = dL
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	gC = *(*int32)(unsafe.Add(a, _consts[21]))
	a5 = gC
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5048(m, a5, 25192456, 0)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		h = a5
		i = c
		j = cq
		k = ag
		l = u
		n = e
		o = r
		q = aw
		p = 2
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	gH = m.G0
	ct = gH - 16
	m.G0 = ct
	dO = *(*int32)(unsafe.Add(a, _consts[24]))
	if dO == 0 {
		goto cQ
	}
	dQ = dO
cR:
	fW = *(*int64)(unsafe.Add(a, uint32(dQ+8)))
	m.G0 = ct + 16
	dR = base.B2i32(base.B2i32(a1 == fW) == 0)
	if base.B2i32(a1 == fW) == 0 {
		aU = cr
		aV = c
		aW = cs
		aX = dR
		aY = u
		aZ = e
		a0 = r
		a2 = a1
		goto d
	}
	dS = dR
	goto am
cQ:
	m.StepsLeft = b - 1
	dP = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = dP
	gI = *(*int32)(unsafe.Add(a, uint32(dP+28)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI+12)))
	dQ = gJ
	goto cR
an:
	dT = *(*int32)(unsafe.Add(a, uint32(aa)))
	cv = base.B2i32(dT&8223 != 8194)
	if dT&8223 != 8194 {
		cl = ck
		goto l
	}
	af = *(*int64)(unsafe.Add(a, uint32(aa+80)))
	if af == 0 {
		goto cS
	}
	gQ = m.G0
	cy = gQ - 16
	m.G0 = cy
	dW = *(*int32)(unsafe.Add(a, _consts[24]))
	if dW == 0 {
		goto cT
	}
	dY = dW
cU:
	mC = *(*int64)(unsafe.Add(a, uint32(dY+8)))
	m.G0 = cy + 16
	if base.B2i32(af == mC) == 0 {
		aU = d
		aV = c
		aW = aa
		aX = cv
		aY = u
		aZ = e
		a0 = r
		a2 = af
		goto d
	}
	cl = af
l:
	if e == 0 {
		goto cV
	}
	switch d {
	case 0:
		ay = 28506500
		goto e
	default:
	case 2:
		goto cW
	case 6:
		goto cX
	}
	if d&1 != 0 {
		goto cY
	}
	dZ = 28507996
cZ:
	ay = dZ
e:
	gT = *(*int32)(unsafe.Add(a, uint32(ay)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	az = base.B2i32(gU&8223 == 8194)
	cz = cv
	f = cl
	goto ao
cS:
	gL = *(*int32)(unsafe.Add(a, _consts[24]))
	if gL != 0 {
		cl = af
		goto l
	}
	gM = m.G0
	cw = 16
	cx = gM - cw
	m.G0 = cx
	m.StepsLeft = b - 1
	dU = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(dU+28)))
	gN = *(*int32)(unsafe.Add(a, uint32(dV+12)))
	gO = *(*int32)(unsafe.Add(a, uint32(dV+cw)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO+32)))
	m.G0 = cx + cw
	if gP == gN {
		cl = af
		goto l
	}
	aU = d
	aV = c
	aW = aa
	aX = cv
	aY = u
	aZ = e
	a0 = r
	a2 = af
	goto d
cT:
	m.StepsLeft = b - 1
	dX = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = dX
	gR = *(*int32)(unsafe.Add(a, uint32(dX+28)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR+12)))
	dY = gS
	goto cU
cV:
	ay = d + 4
	goto e
cX:
	ay = 28506496
	goto e
cW:
	ay = 28506492
	goto e
cY:
	dZ = 28506428
	goto cZ
ap:
	if az != 0 {
		a8 = az
		a9 = cz
		goto f
	}
	a6 = d + 4
	goto aq
ar:
	m.StepsLeft = b - 1
	gX = Fn4387(m, c, 10)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		h = d
		i = c
		j = az
		k = a6
		l = u
		n = e
		o = r
		q = f
		p = 3
		goto a
	}
	x = gX
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(a6))) = x
	a7 = base.B2i32(x == 0)
	goto au
av:
	if a7 != 0 {
		y = x
		cC = a7
		goto n
	}
	cA = x & 3
	if cA != 0 {
		y = x
		cC = cA
		goto n
	}
	cB = cA
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5618(m, d, x)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		h = d
		i = c
		j = x
		k = cB
		l = u
		n = e
		o = r
		q = f
		p = 4
		goto a
	}
	goto ay
az:
	g4 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	d0 = g4
	goto aA
aB:
	d1 = *(*int32)(unsafe.Add(a, uint32(y)))
	g6 = base.B2i32(d1&8223 != 8194)
	if d1&8223 != 8194 {
		a8 = y
		a9 = g6
		goto f
	}
	cD = y + 68
	*(*int32)(unsafe.Add(a, uint32(cD))) = d
	if e != 0 {
		a8 = y
		a9 = cD
		goto f
	}
	cE = cD
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5618(m, y, d)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		h = d
		i = c
		j = y
		k = cE
		l = u
		n = e
		o = r
		q = f
		p = 5
		goto a
	}
	goto aE
aF:
	d2 = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = d2
	ba = base.B2i32(d2&31 != 2)
	goto aG
aH:
	if ba != 0 {
		aj = ah
		K = ba
		z = u
		goto c
	}
	d3 = 68
	ai = *(*int32)(unsafe.Add(a, uint32(c+d3)))
	*(*int32)(unsafe.Add(a, uint32(d+d3))) = ai
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+94))))
	d5 = base.B2i32(d4&32 == 0)
	if d4&32 == 0 {
		aj = ah
		K = d5
		z = ai
		goto c
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(d+94))))
	if hb&32 == 0 {
		fV = d
		ci = c
		dk = ah
		dl = d5
		dm = ai
		dn = e
		do = r
		dq = f
		goto cF
	}
	if ah&65536 != 0 {
		goto c0
	}
	d6 = 96
c1:
	hc = *(*int32)(unsafe.Add(a, uint32(c)))
	if hc&65536 != 0 {
		goto c2
	}
	d7 = 96
c3:
	ab = *(*int32)(unsafe.Add(a, uint32(d7+c)))
	*(*int32)(unsafe.Add(a, uint32(d6+d))) = ab
	hd = base.B2i32(ab == 0)
	if ab == 0 {
		aj = ab
		K = hd
		z = ai
		goto c
	}
	cF = ab & 3
	if cF != 0 {
		aj = ab
		K = cF
		z = ai
		goto c
	}
	bb = ab
	cG = cF
	cH = ai
	goto aI
c0:
	d6 = 104
	goto c1
c2:
	d7 = 104
	goto c3
aJ:
	m.StepsLeft = b - 1
	Fn5618(m, d, bb)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		h = d
		i = c
		j = bb
		k = cG
		l = cH
		n = e
		o = r
		q = f
		p = 6
		goto a
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn4388(m, d, c)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		h = d
		i = c
		j = aj
		k = K
		l = z
		n = e
		o = r
		q = f
		p = 7
		goto a
	}
	goto aM
aN:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cI = base.B2i32(hj&1 == 0)
	goto aO
aP:
	if cI == 0 {
		goto c4
	}
c5:
	aC = K
	L = z
	B = r
	bm = c + 16
	goto o
c6:
	cJ = d8
	goto aQ
c4:
	d8 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if d8 != 0 {
		goto c6
	}
	goto c5
aR:
	cK = 0
	hm = m.G1
	if hm == 2 {
		goto c7
	}
	ea = cK
	eb = cK
c8:
	ht = m.G1
	if ht == 2 {
		goto c9
	}
	ec = cK
da:
	hA = m.G1
	if hA == 0 {
		goto db
	}
	bc = ea
	bd = eb
dc:
	hD = m.G1
	if hD == 0 {
		goto dd
	}
	be = bc
de:
	hF = m.G1
	ef = 0
	if base.B2i32(hF == ef)|base.B2i32(ec == ef) != 0 {
		goto df
	}
	eg = be
dg:
	cL = eg
u:
	hI = m.G1
	if hI == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hS = m.G1
	if hS == 1 {
		h = d
		i = c
		j = cJ
		k = K
		l = z
		n = e
		o = r
		q = f
		p = 8
		goto a
	}
	A = ei
	goto aS
c7:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 8
	hq = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(d9)))
	hs = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	ea = hr
	eb = hs
	goto c8
di:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = 0
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = be
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = bd
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 8
	ei = 0
	goto v
c9:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	ec = hz
	goto da
db:
	hB = m.G0
	ed = hB - 16
	m.G0 = ed
	hC = *(*int32)(unsafe.Add(a, _consts[25]))
	bc = hC
	bd = ed
	goto dc
dd:
	if bc == 0 {
		goto dj
	}
	hE = *(*int32)(unsafe.Add(a, _consts[26]))
	if hE == 0 {
		cL = bc
		goto u
	}
	m.StepsLeft = b - 1
	ee = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = ee
	be = ee
	goto de
dj:
	cL = 28490624
	goto u
df:
	m.StepsLeft = b - 1
	hG = Fn11159(m, be)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		goto di
	}
	eg = hG
	goto dg
dh:
	m.G0 = bd + 16
	ei = cL
	goto v
aT:
	if A == 0 {
		goto w
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(A+72))))
	if hU != 0 {
		goto w
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(A+73))))
	if hV == 0 {
		aC = A
		L = z
		B = r
		bm = c + 16
		goto o
	}
w:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ej = 0
	ak = ej
	bf = base.B2i32(hW&1 == ej)
	goto aU
aV:
	if bf != 0 {
		al = ak
		bj = A
		bk = bf
		bl = r
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+96)))
	hY = base.B2i32(bg == 0)
	if bg == 0 {
		al = ak
		bj = A
		bk = bg
		bl = hY
		goto g
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(A)))
	bh = hZ
	aA = bg
	aB = s + 12
	goto aW
aX:
	m.StepsLeft = b - 1
	h1 = Fn9395(m, aA, bh, aB)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		h = d
		i = c
		j = ak
		k = bh
		l = aA
		n = e
		o = aB
		q = f
		p = 9
		goto a
	}
	bi = h1
	goto aY
aZ:
	ek = base.B2i32(bi == 0)
	if bi == 0 {
		al = ak
		bj = ek
		bk = aA
		bl = aB
		goto g
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	el = h4
	em = ek
	goto a0
a1:
	ep = bj
	eq = al
	goto a4
a2:
	eo = al
	goto a3
a5:
	h7 = *(*int32)(unsafe.Add(a, uint32(bm+16)))
	bn = base.B2i32(h7 == 0)
	goto a6
a7:
	if bn != 0 {
		e0 = bn
		bG = aC
		aG = L
		ao = B
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	bo = d + 32
	goto a8
a9:
	bp = 0
	ia = m.G1
	if ia == 2 {
		goto dk
	}
	ac = bp
	cN = bp
	cO = bp
dl:
	ij = m.G1
	if ij == 2 {
		goto dm
	}
	cP = bp
dn:
	iq = m.G1
	er = 0
	if base.B2i32(iq == er)|base.B2i32(cP == er) != 0 {
		goto do
	}
	ad = cO
dp:
	it = m.G1
	if it == 0 {
		goto dq
	}
	cQ = cN
dr:
	iu = m.G1
	if iu == 0 {
		goto ds
	}
	bq = ac
	eA = cQ
dt:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(cP == 1) != 0 {
		goto du
	}
	eB = bq
dv:
	iy = m.G1
	if iy == 0 {
		goto dw
	}
x:
	iz = m.G1
	if iz == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	iJ = m.G1
	if iJ == 1 {
		h = d
		i = c
		j = bo
		k = aC
		l = L
		n = e
		o = B
		q = f
		p = 10
		goto a
	}
	aD = eG
	goto ba
dk:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 12
	ie = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(cM)))
	ih = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	ac = ig
	cN = ii
	cO = ih
	goto dl
z:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = eF
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = eC
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = eD
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = eE
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 12
	eG = 0
	goto y
dm:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	cP = ip
	goto dn
do:
	m.StepsLeft = b - 1
	ir = Fn5787(m, 16)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		eC = ac
		eD = cN
		eE = cO
		eF = 0
		goto z
	}
	ad = ir
	goto dp
dq:
	fX = 0
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = fX
	*(*int64)(unsafe.Add(a, uint32(ad))) = fX
	cQ = base.B2i32(ac <= 0)
	goto dr
ds:
	if cQ != 0 {
		goto x
	}
	cR = 2
	es = 3
	et = int32(uint32(ac) >> (uint(es) % 32))
	eu = et | int32(uint32(int32(uint32(ac)>>(uint(cR)%32))|ac|et)>>(uint(cR)%32))
	ev = 4
	ew = eu | int32(uint32(eu)>>(uint(ev)%32))
	ex = ew | int32(uint32(ew)>>8)
	ey = int32(uint32(ex) >> 16)
	ez = (ex|ey)<<(uint(cR)%32) + ev
	*(*int32)(unsafe.Add(a, uint32(ad))) = ez
	bq = ez << (uint(es) % 32)
	eA = ey
	goto dt
du:
	cS = 1
	m.StepsLeft = b - 1
	iw = Fn5626(m, cS, bq)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == cS {
		eC = bq
		eD = eA
		eE = ad
		eF = cS
		goto z
	}
	eB = iw
	goto dv
dw:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = eB
	goto x
dx:
	eG = ad
	goto y
bb:
	*(*int32)(unsafe.Add(a, uint32(bo))) = aD
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cU = base.B2i32(iL&1 == 0)
	goto bc
bd:
	if cU == 0 {
		goto dy
	}
dz:
	cY = aD
	bB = L
	bC = B
	bD = c + 16
	goto p
dA:
	cV = eH
	goto be
dy:
	eH = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if eH != 0 {
		goto dA
	}
	goto dz
bf:
	cW = 0
	iO = m.G1
	if iO == 2 {
		goto dB
	}
	eJ = cW
	eK = cW
dC:
	iV = m.G1
	if iV == 2 {
		goto dD
	}
	eL = cW
dE:
	i2 = m.G1
	if i2 == 0 {
		goto dF
	}
	br = eJ
	bs = eK
dG:
	i5 = m.G1
	if i5 == 0 {
		goto dH
	}
	bt = br
dI:
	i7 = m.G1
	eO = 0
	if base.B2i32(i7 == eO)|base.B2i32(eL == eO) != 0 {
		goto dJ
	}
	eP = bt
dK:
	cX = eP
A:
	ja = m.G1
	if ja == 0 {
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	jk = m.G1
	if jk == 1 {
		h = d
		i = c
		j = cV
		k = aD
		l = L
		n = e
		o = B
		q = f
		p = 11
		goto a
	}
	C = eR
	goto bg
dB:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 8
	iS = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(eI)))
	iU = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	eJ = iT
	eK = iU
	goto dC
dM:
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = 0
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 4
	jg = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bt
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = bs
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 8
	eR = 0
	goto B
dD:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 4
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	eL = i1
	goto dE
dF:
	i3 = m.G0
	eM = i3 - 16
	m.G0 = eM
	i4 = *(*int32)(unsafe.Add(a, _consts[25]))
	br = i4
	bs = eM
	goto dG
dH:
	if br == 0 {
		goto dN
	}
	i6 = *(*int32)(unsafe.Add(a, _consts[26]))
	if i6 == 0 {
		cX = br
		goto A
	}
	m.StepsLeft = b - 1
	eN = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = eN
	bt = eN
	goto dI
dN:
	cX = 28490624
	goto A
dJ:
	m.StepsLeft = b - 1
	i8 = Fn11159(m, bt)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		goto dM
	}
	eP = i8
	goto dK
dL:
	m.G0 = bs + 16
	eR = cX
	goto B
bh:
	if C == 0 {
		goto C
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(C+72))))
	if jm != 0 {
		goto C
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(C+73))))
	if jn == 0 {
		cY = C
		bB = L
		bC = B
		bD = c + 16
		goto p
	}
C:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	eS = 0
	am = eS
	bu = base.B2i32(jo&1 == eS)
	goto bi
bj:
	if bu != 0 {
		an = am
		by = C
		bz = bu
		bA = B
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+96)))
	jq = base.B2i32(bv == 0)
	if bv == 0 {
		an = am
		by = C
		bz = bv
		bA = jq
		goto h
	}
	jr = *(*int32)(unsafe.Add(a, uint32(C)))
	bw = jr
	aE = bv
	aF = s + 12
	goto bk
bl:
	m.StepsLeft = b - 1
	jt = Fn9395(m, aE, bw, aF)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		h = d
		i = c
		j = am
		k = bw
		l = aE
		n = e
		o = aF
		q = f
		p = 12
		goto a
	}
	bx = jt
	goto bm
bn:
	eT = base.B2i32(bx == 0)
	if bx == 0 {
		an = am
		by = eT
		bz = aE
		bA = aF
		goto h
	}
	jw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eU = jw
	eV = eT
	goto bo
bp:
	eY = by
	eZ = an
	goto bs
bq:
	eX = an
	goto br
bt:
	jz = *(*int32)(unsafe.Add(a, uint32(bD+16)))
	bE = jz
	bF = s + 8
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn10004(m, bE, 2101, bF)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		h = d
		i = c
		j = bE
		k = bF
		l = bB
		n = e
		o = bC
		q = f
		p = 13
		goto a
	}
	goto bw
by:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cZ = base.B2i32(jD&1 == 0)
	goto bz
bA:
	if cZ == 0 {
		goto dO
	}
dP:
	ar = bG
	ae = aG
	E = ao
	bR = c + 16
	goto q
dQ:
	c0 = e1
	goto bB
dO:
	e1 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if e1 != 0 {
		goto dQ
	}
	goto dP
bC:
	c1 = 0
	jG = m.G1
	if jG == 2 {
		goto dR
	}
	e3 = c1
	e4 = c1
dS:
	jN = m.G1
	if jN == 2 {
		goto dT
	}
	e5 = c1
dU:
	jU = m.G1
	if jU == 0 {
		goto dV
	}
	bH = e3
	bI = e4
dW:
	jX = m.G1
	if jX == 0 {
		goto dX
	}
	bJ = bH
dY:
	jZ = m.G1
	e8 = 0
	if base.B2i32(jZ == e8)|base.B2i32(e5 == e8) != 0 {
		goto dZ
	}
	e9 = bJ
d0:
	c2 = e9
D:
	j2 = m.G1
	if j2 == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	kc = m.G1
	if kc == 1 {
		h = d
		i = c
		j = c0
		k = bG
		l = aG
		n = e
		o = ao
		q = f
		p = 14
		goto a
	}
	D = fb
	goto bD
dR:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 8
	jK = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(jK)))
	jL = *(*int32)(unsafe.Add(a, uint32(e2)))
	jM = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	e3 = jL
	e4 = jM
	goto dS
d2:
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = 0
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 4
	j8 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = bJ
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = bI
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 8
	fb = 0
	goto E
dT:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	e5 = jT
	goto dU
dV:
	jV = m.G0
	e6 = jV - 16
	m.G0 = e6
	jW = *(*int32)(unsafe.Add(a, _consts[25]))
	bH = jW
	bI = e6
	goto dW
dX:
	if bH == 0 {
		goto d3
	}
	jY = *(*int32)(unsafe.Add(a, _consts[26]))
	if jY == 0 {
		c2 = bH
		goto D
	}
	m.StepsLeft = b - 1
	e7 = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = e7
	bJ = e7
	goto dY
d3:
	c2 = 28490624
	goto D
dZ:
	m.StepsLeft = b - 1
	j0 = Fn11159(m, bJ)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		goto d2
	}
	e9 = j0
	goto d0
d1:
	m.G0 = bI + 16
	fb = c2
	goto E
bE:
	if D == 0 {
		goto F
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(D+72))))
	if ke != 0 {
		goto F
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(D+73))))
	if kf == 0 {
		ar = D
		ae = aG
		E = ao
		bR = c + 16
		goto q
	}
F:
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	fc = 0
	ap = fc
	bK = base.B2i32(kg&1 == fc)
	goto bF
bG:
	if bK != 0 {
		aq = ap
		bO = D
		bP = bK
		bQ = ao
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c+96)))
	ki = base.B2i32(bL == 0)
	if bL == 0 {
		aq = ap
		bO = D
		bP = bL
		bQ = ki
		goto i
	}
	kj = *(*int32)(unsafe.Add(a, uint32(D)))
	bM = kj
	aH = bL
	aI = s + 12
	goto bH
bI:
	m.StepsLeft = b - 1
	kl = Fn9395(m, aH, bM, aI)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		h = d
		i = c
		j = ap
		k = bM
		l = aH
		n = e
		o = aI
		q = f
		p = 15
		goto a
	}
	bN = kl
	goto bJ
bK:
	fd = base.B2i32(bN == 0)
	if bN == 0 {
		aq = ap
		bO = fd
		bP = aH
		bQ = aI
		goto i
	}
	ko = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fe = ko
	ff = fd
	goto bL
bM:
	fi = bO
	fj = aq
	goto bP
bN:
	fh = aq
	goto bO
bQ:
	kr = *(*int32)(unsafe.Add(a, uint32(bR+44)))
	bS = base.B2i32(kr != c)
	goto bR
bS:
	if bS != 0 {
		b5 = c
		c9 = bS
		da = ar
		db = ae
		dc = E
		goto cf
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bT = base.B2i32(kt&1 == 0)
	goto bT
bU:
	if bT == 0 {
		goto d4
	}
	fk = bT
d5:
	aL = fk
	aM = ar
	aN = ae
	aO = E
	b3 = c + 16
	goto r
d6:
	c4 = c3
	goto bV
d4:
	c3 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if c3 != 0 {
		goto d6
	}
	fk = c3
	goto d5
bW:
	c5 = 0
	kw = m.G1
	if kw == 2 {
		goto d7
	}
	fm = c5
	fn = c5
d8:
	kD = m.G1
	if kD == 2 {
		goto d9
	}
	fo = c5
ea:
	kK = m.G1
	if kK == 0 {
		goto eb
	}
	bU = fm
	bV = fn
ec:
	kN = m.G1
	if kN == 0 {
		goto ed
	}
	bW = bU
ee:
	kP = m.G1
	fr = 0
	if base.B2i32(kP == fr)|base.B2i32(fo == fr) != 0 {
		goto ef
	}
	fs = bW
eg:
	c6 = fs
G:
	kS = m.G1
	if kS == 0 {
		goto eh
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	k2 = m.G1
	if k2 == 1 {
		h = d
		i = c
		j = c4
		k = ar
		l = ae
		n = e
		o = E
		q = f
		p = 16
		goto a
	}
	F = fu
	goto bX
d7:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 8
	kA = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(kA)))
	kB = *(*int32)(unsafe.Add(a, uint32(fl)))
	kC = *(*int32)(unsafe.Add(a, uint32(fl)+4))
	fm = kB
	fn = kC
	goto d8
ei:
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = 0
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 4
	kY = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = bW
	*(*int32)(unsafe.Add(a, uint32(ft)+4)) = bV
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 8
	fu = 0
	goto H
d9:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	fo = kJ
	goto ea
eb:
	kL = m.G0
	fp = kL - 16
	m.G0 = fp
	kM = *(*int32)(unsafe.Add(a, _consts[25]))
	bU = kM
	bV = fp
	goto ec
ed:
	if bU == 0 {
		goto ej
	}
	kO = *(*int32)(unsafe.Add(a, _consts[26]))
	if kO == 0 {
		c6 = bU
		goto G
	}
	m.StepsLeft = b - 1
	fq = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = fq
	bW = fq
	goto ee
ej:
	c6 = 28490624
	goto G
ef:
	m.StepsLeft = b - 1
	kQ = Fn11159(m, bW)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		goto ei
	}
	fs = kQ
	goto eg
eh:
	m.G0 = bV + 16
	fu = c6
	goto H
bY:
	if F == 0 {
		goto I
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(F+72))))
	if k4 != 0 {
		goto I
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(F+73))))
	if fv == 0 {
		aL = fv
		aM = F
		aN = ae
		aO = E
		b3 = c + 16
		goto r
	}
I:
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	fw = 0
	as = fw
	bX = base.B2i32(k5&1 == fw)
	goto bZ
b0:
	if bX != 0 {
		at = as
		b0 = F
		b1 = bX
		b2 = E
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if c7 == 0 {
		at = as
		b0 = F
		b1 = c7
		b2 = E
		goto j
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(F)))
	bY = k7
	aJ = c7
	aK = s + 12
	goto b1
b2:
	m.StepsLeft = b - 1
	k9 = Fn9395(m, aJ, bY, aK)
	a = m.M
	b = m.StepsLeft
	la = m.G1
	if la == 1 {
		h = d
		i = c
		j = as
		k = bY
		l = aJ
		n = e
		o = aK
		q = f
		p = 17
		goto a
	}
	bZ = k9
	goto b3
b4:
	fx = base.B2i32(bZ == 0)
	if bZ == 0 {
		at = as
		b0 = fx
		b1 = aJ
		b2 = aK
		goto j
	}
	lc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fy = lc
	fz = fx
	goto b5
b6:
	fA = at
	goto b7
b8:
	fB = c
	goto b9
ca:
	lf = *(*int32)(unsafe.Add(a, uint32(b3+4)))
	b4 = lf
	goto cb
cc:
	m.StepsLeft = b - 1
	lh = Fn4378(m, d, b4, 0)
	a = m.M
	b = m.StepsLeft
	li = m.G1
	if li == 1 {
		h = d
		i = b4
		j = aL
		k = aM
		l = aN
		n = e
		o = aO
		q = f
		p = 18
		goto a
	}
	c8 = lh
	goto cd
cg:
	m.StepsLeft = b - 1
	Fn4390(m, d, b5)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		h = d
		i = b5
		j = c9
		k = da
		l = db
		n = e
		o = dc
		q = f
		p = 19
		goto a
	}
	goto ch
ci:
	if e != 0 {
		I = d
		S = dd
		T = de
		U = G
		V = H
		W = e
		X = v
		Y = f
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	fC = base.B2i32(b6&31 != 2)
	if b6&31 != 2 {
		I = d
		S = b6
		T = fC
		U = G
		V = H
		W = e
		X = v
		Y = f
		goto b
	}
	df = base.B2i32(b6&65536 == 0)
	aP = fC
	goto cj
ck:
	if df == 0 {
		goto ek
	}
el:
	O = aP
	P = G
	Q = H
	R = e
	cg = d + 16
	goto s
em:
	dg = fD
	goto cl
ek:
	fD = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if fD != 0 {
		goto em
	}
	goto el
cm:
	dh = 0
	lp = m.G1
	if lp == 2 {
		goto en
	}
	fF = dh
	fG = dh
eo:
	lw = m.G1
	if lw == 2 {
		goto ep
	}
	fH = dh
eq:
	lD = m.G1
	if lD == 0 {
		goto er
	}
	b7 = fF
	b8 = fG
es:
	lG = m.G1
	if lG == 0 {
		goto et
	}
	b9 = b7
eu:
	lI = m.G1
	fK = 0
	if base.B2i32(lI == fK)|base.B2i32(fH == fK) != 0 {
		goto ev
	}
	fL = b9
ew:
	di = fL
J:
	lL = m.G1
	if lL == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	lV = m.G1
	if lV == 1 {
		h = d
		i = dg
		j = aP
		k = G
		l = H
		n = e
		o = v
		q = f
		p = 20
		goto a
	}
	N = fN
	goto cn
en:
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls - 8
	lt = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(lt)))
	lu = *(*int32)(unsafe.Add(a, uint32(fE)))
	lv = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	fF = lu
	fG = lv
	goto eo
ey:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = 0
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = b9
	*(*int32)(unsafe.Add(a, uint32(fM)+4)) = b8
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 8
	fN = 0
	goto K
ep:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 4
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	fH = lC
	goto eq
er:
	lE = m.G0
	fI = lE - 16
	m.G0 = fI
	lF = *(*int32)(unsafe.Add(a, _consts[25]))
	b7 = lF
	b8 = fI
	goto es
et:
	if b7 == 0 {
		goto ez
	}
	lH = *(*int32)(unsafe.Add(a, _consts[26]))
	if lH == 0 {
		di = b7
		goto J
	}
	m.StepsLeft = b - 1
	fJ = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = fJ
	b9 = fJ
	goto eu
ez:
	di = 28490624
	goto J
ev:
	m.StepsLeft = b - 1
	lJ = Fn11159(m, b9)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		goto ey
	}
	fL = lJ
	goto ew
ex:
	m.G0 = b8 + 16
	fN = di
	goto K
co:
	if N == 0 {
		goto L
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(N+72))))
	if lX != 0 {
		goto L
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(N+73))))
	if lY == 0 {
		O = aP
		P = G
		Q = H
		R = N
		cg = d + 16
		goto s
	}
L:
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	fO = 0
	au = fO
	ca = base.B2i32(lZ&1 == fO)
	goto cp
cq:
	if ca != 0 {
		av = au
		cd = ca
		ce = G
		cf = H
		goto k
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if dj == 0 {
		av = au
		cd = dj
		ce = G
		cf = H
		goto k
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(N)))
	cb = dj
	aQ = l3
	aR = s + 12
	goto cr
cs:
	m.StepsLeft = b - 1
	l5 = Fn9395(m, cb, aQ, aR)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		h = d
		i = au
		j = cb
		k = aQ
		l = aR
		n = N
		o = v
		q = f
		p = 21
		goto a
	}
	cc = l5
	goto ct
cu:
	if cc == 0 {
		av = au
		cd = cc
		ce = aQ
		cf = aR
		goto k
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fP = l8
	goto cv
cw:
	fQ = av
	goto cx
cy:
	fR = av
	goto cz
cA:
	aS = *(*int32)(unsafe.Add(a, uint32(cg+4)))
	if aS == 0 {
		I = d
		S = aS
		T = O
		U = P
		V = Q
		W = R
		X = v
		Y = f
		goto b
	}
	if aS&3 != 0 {
		I = d
		S = aS
		T = O
		U = P
		V = Q
		W = R
		X = v
		Y = f
		goto b
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aS)))
	mb = base.B2i32(fS&31 != 28)
	if fS&31 != 28 {
		I = d
		S = mb
		T = O
		U = P
		V = Q
		W = R
		X = v
		Y = f
		goto b
	}
	fT = 2
	mc = *(*int32)(unsafe.Add(a, _consts[23]))
	if d == mc {
		aT = fT
		goto M
	}
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(d+88))))
	if fU == 0 {
		aT = fT
		goto M
	}
	md = *(*int32)(unsafe.Add(a, uint32(d+52)))
	me = *(*int32)(unsafe.Add(a, uint32(md+fU<<2-4)))
	aT = me
M:
	switch aT {
	case 0, 10:
		I = d
		S = aT
		T = O
		U = P
		V = Q
		W = R
		X = v
		Y = f
		goto b
	default:
	}
	ch = aT
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn4371(m, ch, d)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		h = d
		i = ch
		j = O
		k = P
		l = Q
		n = R
		o = v
		q = f
		p = 22
		goto a
	}
	goto cD
cE:
	m.G0 = s + 16
	m.StepsLeft = b
	return I
cG:
	*(*int32)(unsafe.Add(a, uint32(s))) = ci
	mj = *(*int32)(unsafe.Add(a, _consts[21]))
	cj = mj
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn5048(m, cj, 25192768, s)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		h = cj
		i = ci
		j = dk
		k = dl
		l = dm
		n = dn
		o = do
		q = dq
		p = 23
		goto a
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	mo = *(*int32)(unsafe.Add(a, _consts[22]))
	dp = mo
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn5048(m, dp, 25210102, 0)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		h = dp
		i = aV
		j = aW
		k = aX
		l = aY
		n = aZ
		o = a0
		q = a2
		p = 24
		goto a
	}
	goto cO
cP:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, hd, he, hf, hg, hh, g, hi, hj, hk, hl, hm, hn, ho, hp, hq int32
	var hr, hs, ht, hu, hv, hw, hx, hy, c, X, d, em, en, eo, a3, Y int32
	var a4, Z, ep, a5, aa, ab, ac, ad, ae, hz, hA, hB, hC, hD, hE, hF int32
	var f, hG, hH, b9, eq, aw, ca, e, E, hI, er, cb, hJ, a6, a7, hK int32
	var es, aE, hL, hM, hN, hO, hP, af, hQ, hR, hS, hT, hU, hV, hW, cc int32
	var aF, cd, et, eu, a8, a9, hX, hY, hZ, h0, h1, h2, h3, ba, h4, h5 int32
	var ev, bb, bc, h6, h7, bd, h8, ew, ex, h9, ia, aG, ib, ey, be, ic int32
	var ez, id, eA, ie, ag, ig, eB, ih, eC, ce, cf, ii, ij, ik, cg, il int32
	var ch, ci, cj, ck, cl, im, in, io, ip, iq, ir, ah, is, it, iu, eD int32
	var iv, eE, bf, eF, bg, A, iw, eG, bh, ai, ix, eH, eI, iy, bi, bj int32
	var iz, aH, iA, iB, iC, iD, iE, aj, iF, iG, iH, iI, iJ, iK, iL, cm int32
	var aI, cn, eJ, eK, bk, bl, iM, iN, iO, iP, iQ, iR, iS, bm, iT, iU int32
	var eL, bn, bo, iV, iW, bp, iX, eM, eN, iY, iZ, aJ, i0, eO, bq, i1 int32
	var eP, i2, eQ, i3, ak, i4, eR, i5, eS, co, cp, i6, i7, i8, cq, i9 int32
	var cr, cs, ct, cu, cv, ja, jb, jc, jd, je, jf, al, jg, jh, ji, eT int32
	var eU, jj, eV, eW, cw, B, jk, br, jl, eX, eY, eZ, e0, am, U, e1 int32
	var Q, R, cx, S, aK, aL, an, aM, jm, jn, bs, jo, cy, jp, jq, jr int32
	var js, jt, cz, ju, jv, jw, T, e2, cA, jx, jy, jz, jA, jB, jC, jD int32
	var cB, jE, jF, e3, e4, jG, cC, cD, jH, e5, cE, jI, jJ, ao, jK, cF int32
	var jL, jM, jN, jO, e6, jP, e7, e8, jQ, e9, fa, fb, jR, jS, jT, jU int32
	var jV, jW, cG, jX, jY, jZ, cH, j0, bt, j1, bu, j2, j3, j4, F, j5 int32
	var j6, bv, j7, j8, fc, j9, cI, cJ, ka, kb, aN, kc, ax, bw, bx, by int32
	var kd, ke, kf, aO, kg, kh, bz, cK, cL, fd, fe, ff, bA, fg, cM, fh int32
	var fi, fj, fk, fl, fm, fn, fo, bB, aP, bC, bD, ap, ay, aq, ar, as int32
	var at, au, ki, cN, kj, kk, kl, km, kn, fp, ko, kp, fq, fr, kq, kr int32
	var ks, kt, ku, kv, kw, fs, kx, ky, cO, ft, cP, cQ, kz, fu, kA, kB int32
	var kC, kD, kE, kF, kG, kH, fv, kI, kJ, kK, kL, kM, cR, kN, fw, fx int32
	var fy, fz, az, fA, fB, kO, kP, kQ, kR, fC, fD, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, kS, fE, kT, kU, kV, kW, kX int32
	var fF, kY, kZ, c6, fG, k0, k1, k2, k3, k4, k5, k6, fH, k7, k8, bE int32
	var k9, c7, c8, la, fI, lb, lc, ld, le, lf, lg, lh, li, fJ, lj, lk int32
	var ll, lm, ln, c9, da, db, bF, dc, dd, de, df, dg, dh, di, dj, dk int32
	var lo, fK, lp, lq, lr, ls, lt, fL, lu, lv, dl, fM, lw, lx, ly, lz int32
	var lA, lB, lC, fN, lD, lE, bG, lF, dm, dn, lG, fO, lH, lI, lJ, lK int32
	var lL, lM, lN, lO, fP, lP, lQ, lR, lS, lT, fQ, do, aQ, dp, dq, dr int32
	var bH, ds, dt, du, dv, dw, dx, lU, fR, fS, fT, fU, dy, dz, fV, fW int32
	var fX, dA, fY, fZ, f0, f1, f2, dB, lV, dC, f3, f4, f5, f6, f7, dD int32
	var f8, f9, ga, gb, dE, aA, bI, C, G, H, I, D, J, K, L, N int32
	var O, lW, lX, bJ, lY, lZ, gc, bK, l3, gd, l4, l5, dF, l6, dG, dH int32
	var l7, ge, gf, aB, bL, P, l8, gg, l9, dI, ma, mb, mc, md, me, gh int32
	var mf, mg, gi, dJ, mh, mi, mj, mk, ml, mm, mn, gj, mo, mp, dK, mq int32
	var gk, mr, ms, bM, mt, gl, mu, mv, dL, dM, mw, mx, my, mz, mA, mB int32
	var gm, mC, mD, mE, gn, mF, aR, mG, mH, mI, mJ, mK, mL, mM, gp, mN int32
	var mO, aS, dN, mP, mQ, mR, mS, mT, mU, mV, mW, gq, mX, mY, mZ, m0 int32
	var gr, m1, m2, m3, m4, m5, m6, gs, m7, m8, m9, na, nb, nc, gt, aT int32
	var nd, ne, bN, nf, ng, nh, ni, nj, dO, nk, nl, nm, V, aU, gu, nn int32
	var no, np, nq, nr, ns, nt, dP, nu, aC, nv, nw, gv, gw, gx, bO, bP int32
	var nx, dQ, gy, ny, gz, nz, nA, nB, gA, nC, gB, gC, bQ, bR, nD, gD int32
	var nE, nF, gE, gF, gG, nG, nH, nI, nJ, nK, nL, dR, nM, nN, nO, gH int32
	var nP, dS, nQ, bS, nR, gI, nS, bT, av, nT, aV, nU, nV, nW, nX, nY int32
	var aW, nZ, n0, n1, n2, W, aX, gJ, gK, n3, n4, n5, n6, n7, n8, n9 int32
	var dT, oa, ob, dU, gL, dV, aD, dW, oc, od, gM, gN, gO, bU, bV, oe int32
	var dX, gP, of, gQ, og, oh, oi, gR, oj, gS, gT, bW, bX, ok, gU, ol int32
	var om, gV, gW, gX, on, oo, op, oq, or, os, aY, ot, ou, ov, gY, ow int32
	var bY, ox, oy, aZ, a0, oz, oA, oB, dY, oC, dZ, bZ, b0, b1, oD, b2 int32
	var oE, oF, oG, gZ, d0, d1, d2, b3, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, oH, oI, ed, oJ, ee, g0, oK, g1, oL, ef, oM, eg, eh, g2 int32
	var g3, a1, oN, g4, b4, b5, oO, oP, b6, oQ, oR, oS, oT, oU, oV, g5 int32
	var oW, oX, ei, ej, oY, oZ, o0, o1, o2, o3, o4, o5, g6, o6, o7, o8 int32
	var o9, pa, pb, pc, g7, pd, pe, pf, pg, g8, ph, g9, pi, pj, ek, pk int32
	var el, ha, pl, hb, pm, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, pn, po, pp, pq, pr, ps, y, pt, pu, pv int32
	var pw, px, a2, py, b7, pz, b8, hc int64
	_ = mX
	z = 0
	hd = m.G1
	if hd == 2 {
		goto C
	}
	c = l0
	X = l1
	d = l2
	em = z
	en = z
	eo = z
	a3 = z
	Y = z
	a4 = z
	Z = z
	ep = z
	a5 = z
	aa = z
	ab = z
	ac = z
	ad = z
	ae = z
D:
	hz = m.G1
	if hz == 2 {
		goto E
	}
	f = z
F:
	hG = m.G1
	if hG == 0 {
		goto G
	}
	aw = em
	ca = en
	e = eo
	E = ep
H:
	hI = m.G1
	if hI == 0 {
		goto I
	}
	a6 = ca
	a7 = a4
J:
	hK = m.G1
	es = 0
	if base.B2i32(hK == es)|base.B2i32(f == es) != 0 {
		goto K
	}
	eE = a5
L:
	bf = aw
	eF = a6
	bg = a7
	A = eE
M:
	iw = m.G1
	if iw == 0 {
		goto N
	}
	bh = eF
	ai = a3
O:
	ix = m.G1
	if ix == 0 {
		goto P
	}
	bi = bf
	bj = bh
Q:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(f == 1) != 0 {
		goto R
	}
	eV = bg
S:
	eW = bi
	cw = bj
	B = eV
T:
	jk = m.G1
	if jk != 0 {
		goto U
	}
	br = base.B2i32(c <= 0)
V:
	jl = m.G1
	if jl == 0 {
		goto W
	}
	eX = cw
	eY = ai
	eZ = Z
	e0 = ac
	am = ae
X:
	U = X
	e1 = br
	Q = eX
	R = eY
	cx = Y
	S = eZ
	aK = aa
	aL = ab
	an = e0
	aM = ad
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = m.G1
	if jm == 0 {
		goto Z
	}
	bs = e1
aa:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(f == 2) != 0 {
		goto ab
	}
	bt = bs
ac:
	j1 = m.G1
	if j1 == 0 {
		goto ad
	}
	bu = cx
ae:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(f == 3) != 0 {
		goto af
	}
	F = bt
ag:
	j5 = m.G1
	if j5 == 0 {
		goto ah
	}
	bv = bu
ai:
	j7 = m.G1
	if j7 == 0 {
		goto aj
	}
	cJ = bv
ak:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(f == 4) != 0 {
		goto al
	}
am:
	aN = cJ
b:
	kc = m.G1
	if kc == 0 {
		goto an
	}
	ax = aN
	bw = aK
	bx = aL
	by = aM
ao:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(f == 5) != 0 {
		goto ap
	}
	aO = bw
aq:
	kg = m.G1
	if kg == 0 {
		goto ar
	}
	fh = U
	fi = F
	fj = Q
	fk = R
	fl = S
	fm = bx
	fn = an
	fo = by
as:
	bB = fh
	aP = fi
	bC = fj
	bD = fk
	ap = ax
	ay = fl
	aq = aO
	ar = fm
	as = fn
	at = fo
	au = am
at:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(f == 6) != 0 {
		goto au
	}
av:
	kM = m.G1
	if kM == 0 {
		goto aw
	}
	cT = bB
	cU = aP
	cV = bC
	cW = bD
	cX = ap
	cY = B
	cZ = ay
	c0 = A
	c1 = aq
	c2 = ar
	c3 = as
	c4 = at
	c5 = au
ax:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(f == 7) != 0 {
		goto ay
	}
az:
	ln = m.G1
	if ln == 0 {
		goto aA
	}
	c9 = cT
	da = cU
	db = cV
	bF = cW
	dc = cX
	dd = cY
	de = cZ
	df = c0
	dg = c1
	dh = c2
	di = c3
	dj = c4
	dk = c5
aB:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(f == 8) != 0 {
		goto aC
	}
aD:
	lT = m.G1
	if lT == 0 {
		goto aE
	}
	fQ = c9
	do = da
	aQ = db
	dp = bF
	dq = dc
	dr = dd
	bH = de
	ds = df
	dt = dg
	du = dh
	dv = di
	dw = dj
	dx = dk
aF:
	lU = m.G1
	if lU != 0 {
		goto aG
	}
	fR = base.B2i32(aQ == 0)
	if aQ == 0 {
		dE = fR
		aA = do
		bI = aQ
		C = dp
		G = dq
		H = dr
		I = bH
		D = ds
		J = dt
		K = du
		L = dv
		N = dw
		O = dx
		goto i
	}
	fS = fR
	fT = bH + 1
aH:
	fU = fS
	dy = aQ
	dz = dp
	fV = dq
	fW = dr
	fX = bH
	dA = ds
	fY = dt
	fZ = du
	f0 = dv
	f1 = dw
	f2 = dx
	dB = fT
aI:
	lV = m.G1
	if lV == 0 {
		goto aJ
	}
	f8 = fU
	f9 = dB
	ga = dy
	gb = dz
aK:
	dE = f8
	aA = f9
	bI = ga
	C = gb
	G = fV
	H = fW
	I = fX
	D = dA
	J = fY
	K = fZ
	L = f0
	N = f1
	O = f2
i:
	lW = m.G1
	if lW == 0 {
		goto aL
	}
	bJ = dE
aM:
	lY = m.G1
	if lY == 0 {
		goto aN
	}
	bK = bJ
aO:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(f == 9) != 0 {
		goto aP
	}
	dF = aA
aQ:
	l6 = m.G1
	if l6 == 0 {
		goto aR
	}
aS:
	dG = bK
	dH = dF
j:
	l7 = m.G1
	if l7 == 0 {
		goto aT
	}
	aB = dG
	bL = dH
	P = bI
aU:
	l8 = m.G1
	if aB != 0 {
		goto aV
	}
	gg = 1
aW:
	if gg != 0 {
		goto aX
	}
	aT = bL
aY:
	nd = m.G1
	if nd == 0 {
		goto aZ
	}
a0:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(f == 12) != 0 {
		goto a1
	}
	dS = aB
a2:
	nQ = m.G1
	if nQ != 0 {
		goto a3
	}
	bS = base.B2i32(dS == 0)
a4:
	nR = m.G1
	if nR == 0 {
		goto a5
	}
	bT = bS
	av = aT
a6:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(f == 13) != 0 {
		goto a7
	}
	bY = bT
a8:
	ox = m.G1
	if ox == 0 {
		goto a9
	}
	aZ = bY
	a0 = d
ba:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(f == 14) != 0 {
		goto bb
	}
	dY = P
bc:
	oC = m.G1
	if oC == 0 {
		d0 = aZ
		d1 = a0
		d2 = av
		b3 = dY
		d3 = C
		d4 = G
		d5 = H
		d6 = I
		d7 = D
		d8 = J
		d9 = K
		ea = L
		eb = N
		ec = O
		goto k
	}
	dZ = aZ
	bZ = a0
	b0 = av
	b1 = dY
l:
	oD = m.G1
	if oD != 0 {
		goto bd
	}
	b2 = e + 288
be:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(f == 15) != 0 {
		goto bf
	}
	gZ = b1
bg:
	d0 = b2
	d1 = bZ
	d2 = b0
	b3 = gZ
	d3 = C
	d4 = G
	d5 = H
	d6 = I
	d7 = D
	d8 = J
	d9 = K
	ea = L
	eb = N
	ec = O
k:
	oH = m.G1
	if oH == 0 {
		goto bh
	}
	ef = d0
bi:
	oM = m.G1
	if oM == 0 {
		goto bj
	}
	eg = d3
bk:
	eh = c
	g2 = ef
	g3 = d2
	a1 = d5
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oN = m.G1
	if oN == 0 {
		goto bm
	}
	b4 = g2
	b5 = g3
bn:
	oO = m.G1
	if oO == 0 {
		goto bo
	}
	b6 = b4
bp:
	oQ = m.G1
	if base.B2i32(oQ == 0)|base.B2i32(f == 16) != 0 {
		goto bq
	}
br:
	g8 = b6
bs:
	ph = m.G1
	if ph == 0 {
		goto bt
	}
m:
	pi = m.G1
	if pi == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 68
	hh = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(g)))
	hj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	hm = *(*int32)(unsafe.Add(a, uint32(g)+20))
	hn = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ho = *(*int32)(unsafe.Add(a, uint32(g)+28))
	hp = *(*int32)(unsafe.Add(a, uint32(g)+32))
	hq = *(*int32)(unsafe.Add(a, uint32(g)+36))
	hr = *(*int32)(unsafe.Add(a, uint32(g)+40))
	hs = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ht = *(*int32)(unsafe.Add(a, uint32(g)+48))
	hu = *(*int32)(unsafe.Add(a, uint32(g)+52))
	hv = *(*int32)(unsafe.Add(a, uint32(g)+56))
	hw = *(*int32)(unsafe.Add(a, uint32(g)+60))
	hx = *(*int32)(unsafe.Add(a, uint32(g)+64))
	hy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = hi
	X = hy
	d = hj
	em = hk
	en = hl
	eo = hm
	a3 = hn
	Y = ho
	a4 = hp
	Z = hq
	ep = hr
	a5 = hs
	aa = ht
	ab = hu
	ac = hv
	ad = hw
	ae = hx
	goto D
a:
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(po))) = x
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr + 4
	ps = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = w
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv + 68
	m.StepsLeft = b
	return 0
E:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	f = hF
	goto F
G:
	hH = m.G0
	b9 = hH - 304
	m.G0 = b9
	eq = c + 1
	aw = b9
	ca = base.B2i32(127 < uint32(eq))
	e = b9
	E = eq
	goto H
I:
	if ca == 0 {
		goto bv
	}
	hJ = base.B2i32(536870912 <= uint32(E))
	if 536870912 <= uint32(E) {
		cT = X
		cU = aw
		cV = hJ
		cW = a3
		cX = Y
		cY = a4
		cZ = Z
		c0 = a5
		c1 = aa
		c2 = ab
		c3 = ac
		c4 = ad
		c5 = ae
		goto ax
	}
	a6 = e + 276
	a7 = E << 3
	goto J
bv:
	*(*int32)(unsafe.Add(a, uint32(aw)+276)) = 0
	er = (E<<3 + 15) & -16
	cb = aw - er
	m.G0 = cb
	bf = cb
	eF = er
	bg = a4
	A = cb
	goto M
K:
	aE = 0
	hL = m.G1
	if hL == 2 {
		goto bw
	}
	cc = a6
	aF = a7
	cd = 1
	et = aE
	eu = aE
	a8 = aE
	a9 = aE
bx:
	hX = m.G1
	if hX == 2 {
		goto by
	}
	ba = aE
bz:
	h4 = m.G1
	if h4 == 0 {
		goto bA
	}
	bb = et
	bc = eu
bB:
	h6 = m.G1
	if h6 == 0 {
		goto bC
	}
	bd = cc
bD:
	h8 = m.G1
	ew = 0
	if base.B2i32(h8 == ew)|base.B2i32(ba == ew) != 0 {
		goto bE
	}
bF:
	ia = m.G1
	if ia == 0 {
		goto bG
	}
	aG = bd
bH:
	ib = m.G1
	if ib == 0 {
		goto bI
	}
	be = bb
bJ:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(ba == 1) != 0 {
		goto bK
	}
	ag = be
bL:
	ig = m.G1
	if ig == 0 {
		goto bM
	}
	ce = a8
	cf = a9
bN:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(ba == 2) != 0 {
		goto bO
	}
	cg = aG
bP:
	il = m.G1
	if il == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	iv = m.G1
	if iv == 1 {
		h = c
		i = X
		j = d
		k = aw
		l = a6
		n = a3
		o = Y
		p = a7
		q = Z
		r = a5
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = 0
		goto a
	}
	eE = eD
	goto L
bw:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 28
	hP = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(af)))
	hR = *(*int32)(unsafe.Add(a, uint32(af)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(af)+12))
	hT = *(*int32)(unsafe.Add(a, uint32(af)+16))
	hU = *(*int32)(unsafe.Add(a, uint32(af)+20))
	hV = *(*int32)(unsafe.Add(a, uint32(af)+24))
	hW = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cc = hQ
	aF = hW
	cd = hR
	et = hS
	eu = hT
	a8 = hU
	a9 = hV
	goto bx
c:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = cl
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	ir = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ch
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = cj
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = ck
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 28
	eD = 0
	goto n
by:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 4
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	ba = h3
	goto bz
bA:
	h5 = m.G0
	ev = h5 - 16
	m.G0 = ev
	bb = base.B2i32(0 <= aF)
	bc = ev
	goto bB
bC:
	if bb != 0 {
		aG = cc
		goto bH
	}
	h7 = *(*int32)(unsafe.Add(a, _consts[27]))
	bd = h7
	goto bD
bE:
	ex = 0
	m.StepsLeft = b - 1
	Fn5048(m, bd, 25356811, ex)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		ch = bd
		ci = bb
		cj = a8
		ck = a9
		cl = ex
		goto c
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	m.StepsLeft = b - 1
	ey = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = ey
	be = ey
	goto bJ
bK:
	ez = 0
	m.StepsLeft = b - 1
	id = Fn5610(m, be, ez, 32794, 1610612736, ez, 16)
	a = m.M
	b = m.StepsLeft
	eA = 1
	ie = m.G1
	if ie == eA {
		ch = aG
		ci = be
		cj = a8
		ck = a9
		cl = eA
		goto c
	}
	ag = id
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn5620(m, ag)
	a = m.M
	b = m.StepsLeft
	eB = ag + 12
	ih = 0
	*(*uint8)(unsafe.Add(a, uint32(eB))) = uint8(ih)
	eC = ag + 4
	*(*int64)(unsafe.Add(a, uint32(eC))) = 0
	*(*int32)(unsafe.Add(a, uint32(aG))) = ag
	ce = eB
	cf = eC
	goto bN
bO:
	m.StepsLeft = b - 1
	ij = Fn5787(m, aF)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		ch = aG
		ci = ag
		cj = ce
		ck = cf
		cl = 2
		goto c
	}
	cg = ij
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = aF
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(cd)
	m.G0 = bc + 16
	eD = cg
	goto n
N:
	eG = c << 1
	bh = base.B2i32(255 < uint32(eG))
	ai = eG
	goto O
P:
	if bh == 0 {
		goto bR
	}
	iy = base.B2i32(1073741824 <= uint32(ai))
	if 1073741824 <= uint32(ai) {
		c9 = X
		da = iy
		db = bh
		bF = ai
		dc = Y
		dd = bg
		de = Z
		df = A
		dg = aa
		dh = ab
		di = ac
		dj = ad
		dk = ae
		goto aB
	}
	bi = e + 272
	bj = c << 3
	goto Q
bR:
	*(*int32)(unsafe.Add(a, uint32(e)+272)) = 0
	eH = (c<<3 + 15) & -16
	eI = bf - eH
	m.G0 = eI
	eW = bf
	cw = eH
	B = eI
	goto T
R:
	aH = 0
	iA = m.G1
	if iA == 2 {
		goto bS
	}
	cm = bi
	aI = bj
	cn = 1
	eJ = aH
	eK = aH
	bk = aH
	bl = aH
bT:
	iM = m.G1
	if iM == 2 {
		goto bU
	}
	bm = aH
bV:
	iT = m.G1
	if iT == 0 {
		goto bW
	}
	bn = eJ
	bo = eK
bX:
	iV = m.G1
	if iV == 0 {
		goto bY
	}
	bp = cm
bZ:
	iX = m.G1
	eM = 0
	if base.B2i32(iX == eM)|base.B2i32(bm == eM) != 0 {
		goto b0
	}
b1:
	iZ = m.G1
	if iZ == 0 {
		goto b2
	}
	aJ = bp
b3:
	i0 = m.G1
	if i0 == 0 {
		goto b4
	}
	bq = bn
b5:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(bm == 1) != 0 {
		goto b6
	}
	ak = bq
b7:
	i4 = m.G1
	if i4 == 0 {
		goto b8
	}
	co = bk
	cp = bl
b9:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(bm == 2) != 0 {
		goto ca
	}
	cq = aJ
cb:
	i9 = m.G1
	if i9 == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eU = 1
	jj = m.G1
	if jj == eU {
		h = c
		i = X
		j = d
		k = bi
		l = bj
		n = ai
		o = Y
		p = bg
		q = Z
		r = A
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = eU
		goto a
	}
	eV = eT
	goto S
bS:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 28
	iE = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(iE)))
	iF = *(*int32)(unsafe.Add(a, uint32(aj)))
	iG = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	iI = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	iJ = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	iK = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	iL = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cm = iF
	aI = iL
	cn = iG
	eJ = iH
	eK = iI
	bk = iJ
	bl = iK
	goto bT
d:
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = cv
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 4
	jf = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(al))) = cr
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = ct
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = cu
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 28
	eT = 0
	goto o
bU:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	bm = iS
	goto bV
bW:
	iU = m.G0
	eL = iU - 16
	m.G0 = eL
	bn = base.B2i32(0 <= aI)
	bo = eL
	goto bX
bY:
	if bn != 0 {
		aJ = cm
		goto b3
	}
	iW = *(*int32)(unsafe.Add(a, _consts[27]))
	bp = iW
	goto bZ
b0:
	eN = 0
	m.StepsLeft = b - 1
	Fn5048(m, bp, 25356811, eN)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		cr = bp
		cs = bn
		ct = bk
		cu = bl
		cv = eN
		goto d
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	m.StepsLeft = b - 1
	eO = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = eO
	bq = eO
	goto b5
b6:
	eP = 0
	m.StepsLeft = b - 1
	i2 = Fn5610(m, bq, eP, 32794, 1610612736, eP, 16)
	a = m.M
	b = m.StepsLeft
	eQ = 1
	i3 = m.G1
	if i3 == eQ {
		cr = aJ
		cs = bq
		ct = bk
		cu = bl
		cv = eQ
		goto d
	}
	ak = i2
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn5620(m, ak)
	a = m.M
	b = m.StepsLeft
	eR = ak + 12
	i5 = 0
	*(*uint8)(unsafe.Add(a, uint32(eR))) = uint8(i5)
	eS = ak + 4
	*(*int64)(unsafe.Add(a, uint32(eS))) = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ak
	co = eR
	cp = eS
	goto b9
ca:
	m.StepsLeft = b - 1
	i7 = Fn5787(m, aI)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		cr = aJ
		cs = ak
		ct = co
		cu = cp
		cv = 2
		goto d
	}
	cq = i7
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = aI
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(cn)
	m.G0 = bo + 16
	eT = cq
	goto o
U:
	br = eW
	goto V
W:
	if br != 0 {
		bB = X
		aP = br
		bC = cw
		bD = ai
		ap = Y
		ay = Z
		aq = aa
		ar = ab
		as = ac
		at = ad
		au = ae
		goto at
	}
	eX = B
	eY = A + 12
	eZ = 0
	e0 = c
	am = c << 2
	goto X
Z:
	jn = *(*int32)(unsafe.Add(a, uint32(U)))
	bs = jn
	goto aa
ab:
	cy = 0
	jp = m.G1
	if jp == 2 {
		goto cd
	}
	T = bs
	e2 = cy
	cA = cy
ce:
	jx = m.G1
	if jx == 2 {
		goto cf
	}
	cB = cy
cg:
	jE = m.G1
	if jE == 0 {
		goto ch
	}
	cD = e2
ci:
	jH = m.G1
	e5 = 0
	if base.B2i32(jH == e5)|base.B2i32(cB == e5) != 0 {
		goto cj
	}
	ao = cD
ck:
	jK = m.G1
	if jK != 0 {
		goto cl
	}
	cF = base.B2i32(ao == 0)
cm:
	jL = m.G1
	if jL == 0 {
		goto cn
	}
co:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(cB == 1) != 0 {
		goto cp
	}
	e7 = ao
cq:
	e8 = e7
cr:
	jQ = m.G1
	if jQ == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j0 = m.G1
	if j0 == 1 {
		h = c
		i = U
		j = d
		k = bs
		l = Q
		n = R
		o = cx
		p = B
		q = S
		r = A
		s = aK
		t = aL
		u = an
		v = aM
		w = am
		x = 2
		goto a
	}
	bt = cH
	goto ac
cd:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 12
	jt = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(jt)))
	ju = *(*int32)(unsafe.Add(a, uint32(cz)))
	jv = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	T = ju
	e2 = jw
	cA = jv
	goto ce
p:
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = fb
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 4
	jW = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = T
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = e9
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = fa
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 12
	cH = 0
	goto e
cf:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 4
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	cB = jD
	goto cg
ch:
	jF = base.B2i32(T == 0)
	if T == 0 {
		cC = jF
		goto f
	}
	e3 = T & 3
	if e3 != 0 {
		cC = e3
		goto f
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(T)))
	jG = base.B2i32(e4&31 != 5)
	if e4&31 != 5 {
		cC = jG
		goto f
	}
	cH = T
	goto e
f:
	cD = cC
	goto ci
cj:
	cE = 0
	m.StepsLeft = b - 1
	jI = Fn10846(m, T, 3473, cE, cE)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		e9 = cD
		fa = cA
		fb = cE
		goto p
	}
	ao = jI
	goto ck
cl:
	cF = cA
	goto cm
cn:
	if cF != 0 {
		goto q
	}
	if ao&3 != 0 {
		goto q
	}
	jM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if jM&31 == 5 {
		e8 = ao
		goto cr
	}
q:
	goto co
cp:
	m.StepsLeft = b - 1
	jO = Fn7607(m, T)
	a = m.M
	b = m.StepsLeft
	e6 = 1
	jP = m.G1
	if jP == e6 {
		e9 = ao
		fa = cF
		fb = e6
		goto p
	}
	e7 = jO
	goto cq
cs:
	cH = e8
	goto e
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+284)) = 0
	bu = e + 284
	goto ae
af:
	m.StepsLeft = b - 1
	j3 = Fn6573(m, bt, d, bu)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		h = c
		i = U
		j = d
		k = bt
		l = Q
		n = R
		o = bu
		p = B
		q = S
		r = A
		s = aK
		t = aL
		u = an
		v = aM
		w = am
		x = 3
		goto a
	}
	F = j3
	goto ag
ah:
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+284))
	bv = base.B2i32(j6 == 0)
	goto ai
aj:
	if bv != 0 {
		aN = bv
		goto b
	}
	j8 = base.B2i32(F == 0)
	if F == 0 {
		aN = j8
		goto b
	}
	fc = F & 3
	if fc != 0 {
		aN = fc
		goto b
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	cI = j9 & 8
	if cI != 0 {
		aN = cI
		goto b
	}
	cJ = cI
	goto ak
al:
	m.StepsLeft = b - 1
	Fn10572(m, F)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		h = c
		i = U
		j = d
		k = F
		l = Q
		n = R
		o = cJ
		p = B
		q = S
		r = A
		s = aK
		t = aL
		u = an
		v = aM
		w = am
		x = 4
		goto a
	}
	goto am
an:
	ax = e + S
	bw = 256 - S
	bx = e + 280
	by = e + 268
	goto ao
ap:
	m.StepsLeft = b - 1
	ke = Fn9546(m, F, ax, bw, bx, by)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		h = c
		i = U
		j = d
		k = F
		l = Q
		n = R
		o = ax
		p = B
		q = S
		r = A
		s = bw
		t = bx
		u = an
		v = by
		w = am
		x = 5
		goto a
	}
	aO = ke
	goto aq
ar:
	kh = *(*int32)(unsafe.Add(a, uint32(e)+268))
	*(*int32)(unsafe.Add(a, uint32(Q))) = kh
	bz = *(*int32)(unsafe.Add(a, uint32(e)+280))
	cK = 4
	*(*int32)(unsafe.Add(a, uint32(R-cK))) = aO
	cL = Q + am
	*(*int32)(unsafe.Add(a, uint32(cL))) = F
	*(*int32)(unsafe.Add(a, uint32(R))) = bz
	fd = U + cK
	fe = Q + cK
	ff = R + 8
	if ax == aO {
		goto ct
	}
	bA = 0
cu:
	fg = S + bA
	cM = an - 1
	if cM != 0 {
		U = fd
		e1 = bA
		Q = fe
		R = ff
		cx = ax
		S = fg
		aK = aO
		aL = bz
		an = cM
		aM = cL
		goto Y
	}
	fh = fd
	fi = bA
	fj = fe
	fk = ff
	fl = fg
	fm = bz
	fn = cM
	fo = cL
	goto as
ct:
	bA = bz
	goto cu
au:
	cN = 0
	kj = m.G1
	if kj == 2 {
		goto cv
	}
	fq = cN
	fr = cN
cw:
	kq = m.G1
	if kq == 2 {
		goto cx
	}
	fs = cN
cy:
	kx = m.G1
	if kx == 0 {
		goto cz
	}
	cP = fq
	cQ = fr
cA:
	kz = m.G1
	fu = 0
	if base.B2i32(kz == fu)|base.B2i32(fs == fu) != 0 {
		goto cB
	}
cC:
	kB = m.G1
	if kB == 0 {
		goto cD
	}
r:
	kL = m.G1
	if kL == 1 {
		h = c
		i = bB
		j = d
		k = aP
		l = bC
		n = bD
		o = ap
		p = B
		q = ay
		r = A
		s = aq
		t = ar
		u = as
		v = at
		w = au
		x = 6
		goto a
	}
	goto av
cv:
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km - 8
	kn = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(kn)))
	ko = *(*int32)(unsafe.Add(a, uint32(fp)))
	kp = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	fq = kp
	fr = ko
	goto cw
cE:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = 0
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 4
	kH = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = cQ
	*(*int32)(unsafe.Add(a, uint32(fv)+4)) = cP
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + 8
	goto r
cx:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 4
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	fs = kw
	goto cy
cz:
	ky = m.G0
	cO = ky - 16
	m.G0 = cO
	m.StepsLeft = b - 1
	ft = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = ft
	cP = ft
	cQ = cO
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn10157(m, cP)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		goto cE
	}
	goto cC
cD:
	m.G0 = cQ + 16
	goto r
aw:
	if E == 0 {
		goto cF
	}
	cR = 0
	kN = base.B2i32(E < 2)
	if E < 2 {
		dE = kN
		aA = aP
		bI = bC
		C = cR
		G = ap
		H = B
		I = ay
		D = A
		J = aq
		K = ar
		L = as
		N = at
		O = au
		goto i
	}
	fw = 3
	fx = c & fw
	fy = base.B2i32(uint32(fw) <= uint32(c-1))
	if fy == 0 {
		goto cG
	}
	fz = c & 2147483644
	az = A + 36
	fA = cR
	fB = 0
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kO = *(*int32)(unsafe.Add(a, uint32(az)))
	kP = *(*int32)(unsafe.Add(a, uint32(az-8)))
	kQ = *(*int32)(unsafe.Add(a, uint32(az-16)))
	kR = *(*int32)(unsafe.Add(a, uint32(az-24)))
	fC = kO + (kP + (kQ + (kR + fA)))
	fD = az + 32
	cS = fB + 4
	if cS != fz {
		az = fD
		fA = fC
		fB = cS
		goto cH
	}
	fQ = fz
	do = fD
	aQ = fx
	dp = fC
	dq = ap
	dr = B
	bH = cS
	ds = A
	dt = aq
	du = ar
	dv = as
	dw = at
	dx = au
	goto aF
cF:
	d0 = bB
	d1 = d
	d2 = aP
	b3 = 0
	d3 = bD
	d4 = ap
	d5 = B
	d6 = ay
	d7 = A
	d8 = aq
	d9 = ar
	ea = as
	eb = at
	ec = au
	goto k
cG:
	fU = fy
	dy = fx
	dz = cR
	fV = ap
	fW = B
	fX = ay
	dA = A
	fY = aq
	fZ = ar
	f0 = as
	f1 = at
	f2 = au
	dB = 1
	goto aI
ay:
	fE = 0
	kT = m.G1
	if kT == 2 {
		goto cI
	}
	c6 = E
	fG = fE
cJ:
	k0 = m.G1
	if k0 == 2 {
		goto cK
	}
	fH = fE
cL:
	k7 = m.G1
	if k7 == 0 {
		goto cM
	}
	c7 = c6
	c8 = fG
cN:
	la = m.G1
	fI = 0
	if base.B2i32(la == fI)|base.B2i32(fH == fI) != 0 {
		goto cO
	}
cP:
	lc = m.G1
	if lc == 0 {
		goto cQ
	}
cR:
	lm = m.G1
	if lm == 1 {
		h = c
		i = cT
		j = d
		k = cU
		l = cV
		n = cW
		o = cX
		p = cY
		q = cZ
		r = c0
		s = c1
		t = c2
		u = c3
		v = c4
		w = c5
		x = 7
		goto a
	}
	goto az
cI:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 8
	kX = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(kX)))
	kY = *(*int32)(unsafe.Add(a, uint32(fF)))
	kZ = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	c6 = kY
	fG = kZ
	goto cJ
cS:
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(le))) = 0
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 4
	li = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = c7
	*(*int32)(unsafe.Add(a, uint32(fJ)+4)) = c8
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 8
	goto cR
cK:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 4
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	fH = k6
	goto cL
cM:
	k8 = m.G0
	bE = k8 - 16
	m.G0 = bE
	*(*int32)(unsafe.Add(a, uint32(bE))) = c6
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = 8
	k9 = *(*int32)(unsafe.Add(a, _consts[27]))
	c7 = k9
	c8 = bE
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn5048(m, c7, 25349984, c8)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		goto cS
	}
	goto cP
cQ:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	fK = 0
	lp = m.G1
	if lp == 2 {
		goto cT
	}
	dl = bF
	fM = fK
cU:
	lw = m.G1
	if lw == 2 {
		goto cV
	}
	fN = fK
cW:
	lD = m.G1
	if lD == 0 {
		goto cX
	}
	dm = dl
	dn = fM
cY:
	lG = m.G1
	fO = 0
	if base.B2i32(lG == fO)|base.B2i32(fN == fO) != 0 {
		goto cZ
	}
c0:
	lI = m.G1
	if lI == 0 {
		goto c1
	}
c2:
	lS = m.G1
	if lS == 1 {
		h = c
		i = c9
		j = d
		k = da
		l = db
		n = bF
		o = dc
		p = dd
		q = de
		r = df
		s = dg
		t = dh
		u = di
		v = dj
		w = dk
		x = 8
		goto a
	}
	goto aD
cT:
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls - 8
	lt = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(lt)))
	lu = *(*int32)(unsafe.Add(a, uint32(fL)))
	lv = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	dl = lu
	fM = lv
	goto cU
c3:
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = 0
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + 4
	lO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = dm
	*(*int32)(unsafe.Add(a, uint32(fP)+4)) = dn
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 8
	goto c2
cV:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 4
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	fN = lC
	goto cW
cX:
	lE = m.G0
	bG = lE - 16
	m.G0 = bG
	*(*int32)(unsafe.Add(a, uint32(bG))) = dl
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = 4
	lF = *(*int32)(unsafe.Add(a, _consts[27]))
	dm = lF
	dn = bG
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn5048(m, dm, 25349984, dn)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		goto c3
	}
	goto c0
c1:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	fS = fQ
	fT = do
	goto aH
aJ:
	dC = dA + dB<<3 + 4
	f3 = dy
	f4 = dz
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(dC)))
	f6 = f4 + f5
	f7 = dC + 8
	dD = f3 - 1
	if dD != 0 {
		dC = f7
		f3 = dD
		f4 = f6
		goto c4
	}
	f8 = f5
	f9 = f7
	ga = dD
	gb = f6
	goto aK
aL:
	lX = *(*int32)(unsafe.Add(a, uint32(d+32)))
	bJ = lX
	goto aM
aN:
	if bJ != 0 {
		dG = bJ
		dH = aA
		goto j
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	gc = lZ & 8
	if gc != 0 {
		dG = gc
		dH = aA
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 8192
	*(*int64)(unsafe.Add(a, uint32(d+36))) = 0
	bK = d + 32
	goto aO
aP:
	gd = 1
	m.StepsLeft = b - 1
	l4 = Fn5711(m, 8192, gd)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == gd {
		h = c
		i = bK
		j = d
		k = aA
		l = bI
		n = C
		o = G
		p = H
		q = I
		r = D
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 9
		goto a
	}
	dF = l4
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(bK))) = dF
	goto aS
aT:
	ge = d + 124
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	aB = base.B2i32(gf != 2)
	bL = gf
	P = ge
	goto aU
aV:
	gg = l8
	goto aW
aX:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(f == 10) != 0 {
		goto c5
	}
	aR = bL
c6:
	mG = m.G1
	if mG == 0 {
		goto c7
	}
c8:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(f == 11) != 0 {
		goto c9
	}
da:
	nb = m.G1
	if nb != 0 {
		goto db
	}
	nc = *(*int32)(unsafe.Add(a, uint32(P)))
	gt = nc
dc:
	aT = gt
	goto aY
c5:
	dI = 0
	ma = m.G1
	if ma == 2 {
		goto dd
	}
	gi = dI
	dJ = dI
de:
	mh = m.G1
	if mh == 2 {
		goto df
	}
	gj = dI
dg:
	mo = m.G1
	if mo == 0 {
		goto dh
	}
	dK = gi
di:
	mq = m.G1
	gk = 0
	if base.B2i32(mq == gk)|base.B2i32(gj == gk) != 0 {
		goto dj
	}
	bM = dJ
dk:
	mt = m.G1
	if mt == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	mF = m.G1
	if mF == 1 {
		h = c
		i = aB
		j = d
		k = bL
		l = P
		n = C
		o = G
		p = H
		q = I
		r = D
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 10
		goto a
	}
	aR = gn
	goto c6
dd:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 8
	me = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(me)))
	mf = *(*int32)(unsafe.Add(a, uint32(gh)))
	mg = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	gi = mf
	dJ = mg
	goto de
dm:
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = 0
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 4
	mB = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = dK
	*(*int32)(unsafe.Add(a, uint32(gm)+4)) = dJ
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 8
	gn = 0
	goto s
df:
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk - 4
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	gj = mn
	goto dg
dh:
	mp = *(*int32)(unsafe.Add(a, _consts[28]))
	dK = mp
	goto di
dj:
	m.StepsLeft = b - 1
	mr = Fn5624(m, dK, 24, 27865792)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		goto dm
	}
	bM = mr
	goto dk
dl:
	gl = bM + 20
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(bM+16))))
	if mu&1 == 0 {
		goto dn
	}
	dL = gl
do:
	dM = dL + 16
	*(*int32)(unsafe.Add(a, uint32(dL+20))) = dM
	*(*int32)(unsafe.Add(a, uint32(dM))) = dM
	gn = bM
	goto s
dn:
	mv = *(*int32)(unsafe.Add(a, uint32(gl)))
	dL = mv
	goto do
c7:
	*(*int32)(unsafe.Add(a, uint32(P))) = aR
	goto c8
c9:
	mI = m.G1
	if mI == 2 {
		goto dp
	}
	aS = aR
	dN = 1
dq:
	mP = m.G1
	mQ = m.G1
	if mQ == 2 {
		goto dr
	}
	gq = 0
ds:
	if base.B2i32(mP == 0)|base.B2i32(gq == 0) != 0 {
		goto dt
	}
du:
	mZ = m.G1
	if mZ == 0 {
		goto dv
	}
t:
	na = m.G1
	if na == 1 {
		h = c
		i = aB
		j = d
		k = aR
		l = P
		n = C
		o = G
		p = H
		q = I
		r = D
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 11
		goto a
	}
	goto da
dp:
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL - 8
	mM = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(mM)))
	mN = *(*int32)(unsafe.Add(a, uint32(gp)))
	mO = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	aS = mN
	dN = mO
	goto dq
dw:
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = 0
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 4
	m6 = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = aS
	*(*int32)(unsafe.Add(a, uint32(gs)+4)) = dN
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 + 8
	goto t
dr:
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT - 4
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	gq = mW
	goto ds
dt:
	m.StepsLeft = b - 1
	mX = Fn5093(m, aS, 27865792)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		goto dw
	}
	goto du
dv:
	m0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if dN != 0 {
		goto dx
	}
	gr = 0
dy:
	*(*int32)(unsafe.Add(a, uint32(aS))) = m0&-8193 | gr
	goto t
dx:
	gr = 8192
	goto dy
db:
	gt = aR
	goto dc
aZ:
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+296)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+292)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+288)) = d
	goto a0
a1:
	bN = 0
	nf = m.G1
	if nf == 2 {
		goto dz
	}
	V = aT
	aU = bN
	gu = bN
dA:
	nn = m.G1
	if nn == 2 {
		goto dB
	}
	dP = bN
dC:
	nu = m.G1
	if nu != 0 {
		goto dD
	}
	aC = base.B2i32(V == 0)
dE:
	nv = m.G1
	if nv == 0 {
		goto dF
	}
	gx = bN
	bO = aU
	bP = aC
dG:
	nx = m.G1
	if nx == 0 {
		goto dH
	}
dI:
	ny = m.G1
	gz = 0
	if base.B2i32(ny == gz)|base.B2i32(dP == gz) != 0 {
		goto dJ
	}
dK:
	nA = m.G1
	if nA == 0 {
		goto dL
	}
dM:
	nB = m.G1
	if nB == 0 {
		goto dN
	}
	bQ = bO
	bR = bP
g:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(dP == 1) != 0 {
		goto dO
	}
dP:
	nF = m.G1
	if nF == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	nP = m.G1
	if nP == 1 {
		h = c
		i = aB
		j = d
		k = aT
		l = P
		n = C
		o = G
		p = H
		q = I
		r = D
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 12
		goto a
	}
	dS = gH
	goto a2
dz:
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni - 12
	nj = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(nj)))
	nk = *(*int32)(unsafe.Add(a, uint32(dO)))
	nl = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	V = nk
	aU = nm
	gu = nl
	goto dA
v:
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = gG
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK + 4
	nL = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = V
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = gF
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = gE
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO + 12
	gH = 0
	goto u
dB:
	no = m.G2
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(no))) = nq - 4
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	dP = nt
	goto dC
dD:
	aC = gu
	goto dE
dF:
	if aC != 0 {
		bQ = aU
		bR = aC
		goto g
	}
	if V&3 != 0 {
		bQ = aU
		bR = aC
		goto g
	}
	nw = *(*int32)(unsafe.Add(a, uint32(V)))
	if nw&31 != 12 {
		bQ = aU
		bR = aC
		goto g
	}
	gv = *(*int32)(unsafe.Add(a, uint32(V+16)))
	gw = gv & -2
	gx = gw
	bO = gv
	bP = gw
	goto dG
dH:
	dQ = gx
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dQ == 27865792 {
		goto dM
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dQ+52)))
	if gy != 0 {
		dQ = gy
		goto dR
	}
	goto dI
dJ:
	m.StepsLeft = b - 1
	Fn5088(m, bP, 27865792)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == 1 {
		gE = bO
		gF = bP
		gG = 0
		goto v
	}
	goto dK
dL:
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	gA = V + 20
	if bO&1 != 0 {
		goto dS
	}
	nC = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = nC
dT:
	pw = *(*int64)(unsafe.Add(a, uint32(gB)))
	if pw == 0 {
		goto dU
	}
	gC = 6
dV:
	gH = gC
	goto u
dS:
	gB = gA
	goto dT
dU:
	gC = 0
	goto dV
dO:
	m.StepsLeft = b - 1
	Fn5089(m, V, 25171224)
	a = m.M
	b = m.StepsLeft
	gD = 1
	nE = m.G1
	if nE == gD {
		gE = bQ
		gF = bR
		gG = gD
		goto v
	}
	goto dP
dQ:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	bS = dS
	goto a4
a5:
	if bS != 0 {
		dZ = bS
		bZ = d
		b0 = aT
		b1 = P
		goto l
	}
	gI = d + 124
	nS = *(*int32)(unsafe.Add(a, uint32(gI)))
	bT = nS
	av = gI
	goto a6
a7:
	aV = 0
	nU = m.G1
	if nU == 2 {
		goto dW
	}
	W = bT
	aX = aV
	gJ = aV
	gK = aV
	a2 = 0
dX:
	n3 = m.G1
	if n3 == 2 {
		goto dY
	}
	dT = aV
dZ:
	oa = m.G1
	if oa == 0 {
		goto d0
	}
	dV = aV
	aD = gJ
	dW = gK
d1:
	oc = m.G1
	if oc == 0 {
		goto d2
	}
	gO = dV
	bU = aX
	bV = aD
	b7 = a2
d3:
	oe = m.G1
	if oe == 0 {
		goto d4
	}
d5:
	of = m.G1
	gQ = 0
	if base.B2i32(of == gQ)|base.B2i32(dT == gQ) != 0 {
		goto d6
	}
d7:
	oh = m.G1
	if oh == 0 {
		goto d8
	}
d9:
	oi = m.G1
	if oi == 0 {
		goto ea
	}
	bW = bU
	bX = bV
	b8 = b7
h:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(dT == 1) != 0 {
		goto eb
	}
ec:
	om = m.G1
	if om == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ow = m.G1
	if ow == 1 {
		h = c
		i = bT
		j = d
		k = av
		l = P
		n = C
		o = G
		p = H
		q = I
		r = D
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 13
		goto a
	}
	bY = gY
	goto a8
dW:
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX - 24
	nY = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(nY)))
	nZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	n0 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	px = *(*int64)(unsafe.Add(a, uint32(aW)+12))
	n2 = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	W = nZ
	aX = n2
	gJ = n0
	gK = n1
	a2 = px
	goto dX
x:
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = gX
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or + 4
	os = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = W
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = gW
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = dW
	*(*int64)(unsafe.Add(a, uint32(aY)+12)) = hc
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = gV
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov + 24
	gY = 0
	goto w
dY:
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 - 4
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	dT = n9
	goto dZ
d0:
	ob = m.G0
	dU = ob - 16
	m.G0 = dU
	m.StepsLeft = b - 1
	gL = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dU)+12)) = gL
	dV = gL
	aD = base.B2i32(W == 0)
	dW = dU
	goto d1
d2:
	if aD != 0 {
		bW = aX
		bX = aD
		b8 = a2
		goto h
	}
	if W&3 != 0 {
		bW = aX
		bX = aD
		b8 = a2
		goto h
	}
	od = *(*int32)(unsafe.Add(a, uint32(W)))
	if od&31 != 12 {
		bW = aX
		bX = aD
		b8 = a2
		goto h
	}
	py = *(*int64)(unsafe.Add(a, uint32(dV+32)))
	gM = *(*int32)(unsafe.Add(a, uint32(W+16)))
	gN = gM & -2
	gO = gN
	bU = gM
	bV = gN
	b7 = py
	goto d3
d4:
	dX = gO
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dX == 27865792 {
		goto d9
	}
	gP = *(*int32)(unsafe.Add(a, uint32(dX+52)))
	if gP != 0 {
		dX = gP
		goto ee
	}
	goto d5
d6:
	m.StepsLeft = b - 1
	Fn5088(m, bV, 27865792)
	a = m.M
	b = m.StepsLeft
	og = m.G1
	if og == 1 {
		gV = bU
		gW = bV
		hc = b7
		gX = 0
		goto x
	}
	goto d7
d8:
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	gR = W + 20
	if bU&1 != 0 {
		goto ef
	}
	oj = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = oj
eg:
	pz = *(*int64)(unsafe.Add(a, uint32(gS)))
	m.G0 = dW + 16
	if b7 == pz {
		goto eh
	}
	gT = 0
ei:
	gY = gT
	goto w
ef:
	gS = gR
	goto eg
eh:
	gT = 6
	goto ei
eb:
	m.StepsLeft = b - 1
	Fn5089(m, W, 25171224)
	a = m.M
	b = m.StepsLeft
	gU = 1
	ol = m.G1
	if ol == gU {
		gV = bW
		gW = bX
		hc = b8
		gX = gU
		goto x
	}
	goto ec
ed:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	if bY != 0 {
		dZ = bY
		bZ = d
		b0 = av
		b1 = P
		goto l
	}
	oy = *(*int32)(unsafe.Add(a, uint32(av)))
	aZ = oy
	a0 = e + 288
	goto ba
bb:
	m.StepsLeft = b - 1
	oA = Fn10091(m, aZ, 3305, a0)
	a = m.M
	b = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		h = c
		i = aZ
		j = a0
		k = av
		l = P
		n = C
		o = G
		p = H
		q = I
		r = D
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 14
		goto a
	}
	dY = oA
	goto bc
bd:
	b2 = dZ
	goto be
bf:
	m.StepsLeft = b - 1
	oF = Fn6574(m, b2)
	a = m.M
	b = m.StepsLeft
	oG = m.G1
	if oG == 1 {
		h = c
		i = b2
		j = bZ
		k = b0
		l = b1
		n = C
		o = G
		p = H
		q = I
		r = D
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 15
		goto a
	}
	gZ = oF
	goto bg
bh:
	oI = *(*int32)(unsafe.Add(a, uint32(e)+276))
	if oI != 0 {
		goto ej
	}
ek:
	ef = base.B2i32(c <= 0)
	goto bi
ej:
	ed = e + 276
	oJ = *(*int32)(unsafe.Add(a, uint32(ed)))
	if oJ == 0 {
		goto y
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(ed))) = g0
	if ee == g0 {
		goto y
	}
	oK = *(*int32)(unsafe.Add(a, uint32(ee+8)))
	g1 = ee + 4
	oL = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int64)(unsafe.Add(a, uint32(g1))) = 0
	m.StepsLeft = b - 1
	Fn5812(m, oL, oK)
	a = m.M
	b = m.StepsLeft
y:
	goto ek
bj:
	if ef != 0 {
		goto m
	}
	eg = c << 2
	goto bk
bm:
	g4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	b4 = base.B2i32(g4 == 0)
	b5 = g4
	goto bn
bo:
	if b4 != 0 {
		g8 = b4
		goto bs
	}
	oP = *(*int32)(unsafe.Add(a, uint32(eg+a1)))
	b6 = oP
	goto bp
bq:
	oR = m.G1
	if oR == 2 {
		goto el
	}
	ei = b6
	ej = b5
em:
	oY = m.G1
	oZ = m.G1
	if oZ == 2 {
		goto en
	}
	g6 = 0
eo:
	if base.B2i32(oY == 0)|base.B2i32(g6 == 0) != 0 {
		goto ep
	}
z:
	pg = m.G1
	if pg == 1 {
		h = eh
		i = b6
		j = d1
		k = b5
		l = b3
		n = eg
		o = d4
		p = a1
		q = d6
		r = d7
		s = d8
		t = d9
		u = ea
		v = eb
		w = ec
		x = 16
		goto a
	}
	goto br
el:
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU - 8
	oV = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(oV)))
	oW = *(*int32)(unsafe.Add(a, uint32(g5)))
	oX = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	ei = oW
	ej = oX
	goto em
eq:
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = 0
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb + 4
	pc = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = ei
	*(*int32)(unsafe.Add(a, uint32(g7)+4)) = ej
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf + 8
	goto z
en:
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 - 4
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	g6 = o5
	goto eo
ep:
	m.StepsLeft = b - 1
	Fn9545(m, ei, ej)
	a = m.M
	b = m.StepsLeft
	o6 = m.G1
	if o6 == 1 {
		goto eq
	}
	goto z
bt:
	g9 = eh - 1
	if g9 != 0 {
		eh = g9
		g2 = g8
		g3 = b5
		a1 = a1 + 4
		goto bl
	}
	goto m
bu:
	pj = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if pj != 0 {
		goto er
	}
A:
	m.G0 = e + 304
	m.StepsLeft = b
	return b3
er:
	ek = e + 272
	pk = *(*int32)(unsafe.Add(a, uint32(ek)))
	if pk == 0 {
		goto B
	}
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(ek))) = ha
	if el == ha {
		goto B
	}
	pl = *(*int32)(unsafe.Add(a, uint32(el+8)))
	hb = el + 4
	pm = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int64)(unsafe.Add(a, uint32(hb))) = 0
	m.StepsLeft = b - 1
	Fn5812(m, pm, pl)
	a = m.M
	b = m.StepsLeft
B:
	goto A
	goto A
}
func Fn6850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, e9, fa, fb, fc, fd, y, fe, ff, fg, fh, fi, fj, fk, fl, fm int32
	var fn, fo, fp, c, e, u, aK, A, c3, c4, a9, V, W, c5, D, fq int32
	var fr, fs, ft, fu, fv, fw, d, fx, fy, c6, c7, fz, w, bX, F, fA int32
	var c8, fB, ba, fC, bY, c9, bZ, da, db, bb, fD, dc, fE, dd, fF, de int32
	var fG, bc, df, b0, b1, bd, b2, b3, fH, dg, fI, fJ, f, fK, dh, b4 int32
	var fL, di, dj, dk, fM, fN, dl, dm, dn, do, dp, fO, dq, dr, ds, fP int32
	var fQ, be, ae, bf, b5, fR, fS, dt, fT, G, fU, du, fV, dv, fW, fX int32
	var dw, b6, dx, af, aL, b7, fY, fZ, f0, f1, f2, dy, f3, f4, bg, bh int32
	var ag, as, f5, dz, f6, f7, aM, f8, dA, f9, ga, b8, gb, gc, gd, b9 int32
	var ge, gf, dB, ca, bi, cb, bj, gg, gh, gi, H, gj, dC, cc, gk, dD int32
	var gl, dE, gm, dF, cd, dG, gn, gp, bk, bl, ce, aN, cf, gq, dH, gr int32
	var gs, aO, gt, dI, at, bm, bn, cg, bo, ch, dJ, bp, bq, br, gu, aP int32
	var ci, cj, dK, dL, dM, dN, dO, dP, B, ck, I, cl, cm, cn, J, K int32
	var L, N, gv, dQ, X, dR, co, C, gw, dS, gx, aQ, gy, dT, dU, gz int32
	var aR, Y, gA, gB, bs, gC, ah, gD, gE, gF, gG, gH, O, gI, gJ, gK int32
	var gL, gM, gN, gO, gP, gQ, aS, bt, cp, aT, dV, dW, dX, dY, dZ, gR int32
	var gS, gT, gU, gV, gW, gX, bu, gY, gZ, cq, d0, g0, cr, g1, d1, cs int32
	var ct, bv, cu, cv, g2, d2, d3, g3, g4, Z, g5, g6, bw, g7, g8, d4 int32
	var g9, ha, hb, hc, hd, he, hf, cw, cx, cy, hg, hh, hi, hj, hk, hl int32
	var P, hm, hn, ho, hp, hq, bx, hr, d5, hs, cz, cA, d6, d7, ai, au int32
	var av, aw, ax, ay, az, aA, aB, aC, ht, hu, by, hv, aj, hw, hx, hy int32
	var hz, hA, Q, hB, hC, hD, hE, hF, hG, hH, hI, hJ, aU, bz, cB, aV int32
	var d8, d9, ea, eb, ec, hK, hL, hM, hN, hO, hP, hQ, bA, hR, hS, cC int32
	var ed, hT, cD, hU, ee, cE, cF, bB, cG, cH, hV, ef, eg, hW, hX, aa int32
	var hY, hZ, bC, h0, h1, eh, h2, h3, h4, h5, h6, h7, h8, cI, cJ, cK int32
	var h9, ia, ib, ic, id, ie, R, ig, ih, ii, ij, ik, S, E, ak, cL int32
	var cM, aW, cN, bD, bE, aD, il, ei, im, in, bF, bG, bH, io, ej, ip int32
	var iq, aX, ir, ek, el, em, is, it, al, en, aE, eo, iu, am, iv, iw int32
	var ep, eq, aF, ix, aG, er, iy, es, iz, et, cO, an, ao, ab, ap, bI int32
	var cP, cQ, bJ, aY, bK, iA, eu, iB, iC, aH, iD, ev, cR, ew, iE, iF int32
	var bL, bM, cS, aZ, iG, ex, iH, iI, a0, iJ, ey, g, v, x, aq, a1 int32
	var a2, a3, a4, a5, T, iK, bN, iL, iM, iN, h, iO, ez, eA, iP, eB int32
	var eC, eD, iQ, eE, eF, eG, eH, eI, bO, cT, a6, bP, iR, iS, iT, eJ int32
	var iU, eK, eL, eM, iV, iW, bQ, bR, ar, iX, iY, iZ, ac, i0, eN, i1 int32
	var eO, i2, i3, eP, cU, eQ, eR, i4, i5, eS, i6, eT, i7, bS, bT, aI int32
	var aJ, a7, i8, eU, i9, ja, a8, jb, eV, jc, jd, cV, je, jf, jg, eW int32
	var jh, ji, eX, cW, bU, cX, cY, jj, jk, jl, ad, jm, eY, cZ, jn, eZ int32
	var jo, e0, jp, e1, c0, e2, jq, jr, c1, c2, e3, bV, e4, js, e5, jt int32
	var ju, bW, jv, e6, jw, i, j, k, l, n, o, p, q, r, s, t int32
	var jx, jy, jz, jA, jB, jC, z, jD, jE, jF int32
	var e7, e8 int64
	U = 0
	e9 = m.G1
	if e9 == 2 {
		goto r
	}
	c = l0
	e = l1
	u = l2
	aK = l3
	A = l4
	c3 = U
	c4 = U
	a9 = U
	V = U
	W = U
	c5 = U
	D = U
s:
	fq = m.G1
	if fq == 2 {
		goto t
	}
	d = U
u:
	fx = m.G1
	if fx == 0 {
		goto v
	}
	w = c3
	bX = c4
	F = c5
w:
	fA = m.G1
	if fA == 0 {
		goto x
	}
	bd = w
	b2 = bX
	b3 = a9
y:
	fH = m.G1
	dg = 0
	if base.B2i32(fH == dg)|base.B2i32(d == dg) != 0 {
		goto z
	}
	f = b2
A:
	fK = m.G1
	if fK == 0 {
		goto B
	}
	be = bd
	ae = b3
	bf = V
	b5 = W
C:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(d == 1) != 0 {
		goto D
	}
	G = be
E:
	fU = m.G1
	if fU == 0 {
		goto F
	}
	af = ae
	aL = bf
	b7 = b5
G:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
I:
	f0 = m.G1
	if f0 == 0 {
		goto J
	}
	bg = A
	bh = G
	ag = b7
	as = D
K:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
	aM = bh
M:
	f8 = m.G1
	if f8 == 0 {
		goto N
	}
	bi = bg
	cb = aM
	bj = aL
O:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(d == 4) != 0 {
		goto P
	}
	H = cb
Q:
	gj = m.G1
	if gj == 0 {
		goto R
	}
	bk = e
	bl = u
	ce = bi
	aN = f
	cf = af
S:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(d == 5) != 0 {
		goto T
	}
	aO = c
U:
	gt = m.G1
	if gt == 0 {
		goto V
	}
	at = aO
	bm = bk
	bn = bl
	cg = ce
	bo = H
	ch = aN
	dJ = cf
	bp = bj
	bq = ag
	br = as
W:
	gu = m.G1
	if gu == 0 {
		goto X
	}
	dN = cg
	dO = ch
	dP = dJ
Y:
	B = at
	ck = bm
	I = bn
	cl = dN
	cm = bo
	cn = dO
	J = dP
	K = bp
	L = bq
	N = br
l:
	gv = m.G1
	if gv != 0 {
		goto Z
	}
	dQ = B
aa:
	X = ck
	dR = cl
	co = cm
	C = dQ
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = m.G1
	if gw == 0 {
		goto ac
	}
	aR = dR
	Y = co
ad:
	gA = m.G1
	if gA == 0 {
		goto ae
	}
	bs = X
af:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(d == 6) != 0 {
		goto ag
	}
ah:
	hq = m.G1
	if hq == 0 {
		goto b
	}
	bx = bs
ai:
	hr = m.G1
	if hr == 0 {
		goto aj
	}
	d6 = aR
	d7 = C
ak:
	ai = B
	au = bx
	av = I
	aw = d6
	ax = Y
	ay = d7
	az = J
	aA = K
	aB = L
	aC = N
d:
	ht = m.G1
	if ht == 0 {
		goto al
	}
	by = au
am:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(d == 7) != 0 {
		goto an
	}
ao:
	ik = m.G1
	if ik == 0 {
		goto b
	}
	S = ai
	E = by
	ak = av
	cL = aw
	cM = ax
	aW = ay
	cN = az
	bD = aA
	bE = aB
	aD = aC
m:
	il = m.G1
	if il == 0 {
		goto ap
	}
	bF = cL
	bG = cM
	bH = cN
aq:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(d == 8) != 0 {
		goto ar
	}
	aX = bG
as:
	ir = m.G1
	if ir == 0 {
		goto at
	}
	bI = bF
	cP = aX
	cQ = aW
	bJ = bH
	aY = bD
	bK = bE
au:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(d == 9) != 0 {
		goto av
	}
	aH = cP
aw:
	iD = m.G1
	if iD == 0 {
		goto ax
	}
	bL = E
	bM = ak
	cS = bI
	aZ = cQ
ay:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(d == 10) != 0 {
		goto az
	}
	a0 = S
aA:
	iJ = m.G1
	if iJ == 0 {
		goto aB
	}
	g = a0
	v = bL
	x = bM
	aq = cS
	a1 = aH
	a2 = aZ
	a3 = bJ
	a4 = aY
	a5 = bK
	T = aD
e:
	iK = m.G1
	if iK != 0 {
		goto aC
	}
	bN = a1 + 44
aD:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(d == 11) != 0 {
		goto aE
	}
	h = a2
aF:
	iO = m.G1
	if iO == 0 {
		goto aG
	}
	bO = bN
	cT = a3
	a6 = a4
	bP = a5
aH:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(d == 12) != 0 {
		goto aI
	}
aJ:
	iT = m.G1
	if iT == 0 {
		goto aK
	}
	bQ = aq
	bR = bO
	ar = cT
aL:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(d == 13) != 0 {
		goto aM
	}
	ac = bR
aN:
	i0 = m.G1
	if i0 == 0 {
		goto aO
	}
	bS = bQ
	bT = ac
	aI = ar
	aJ = a6
	a7 = bP
aP:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(d == 14) != 0 {
		goto aQ
	}
	a8 = bT
aR:
	jb = m.G1
	if jb == 0 {
		goto aS
	}
	bU = bS
	cX = a8
	cY = aI
aT:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(d == 15) != 0 {
		goto aU
	}
	ad = cX
aV:
	jm = m.G1
	if jm == 0 {
		goto aW
	}
	c1 = v
	c2 = x
	e3 = bU
	bV = h
	e4 = cY
aX:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(d == 16) != 0 {
		goto aY
	}
	bW = g
aZ:
	jv = m.G1
	if jv == 0 {
		goto a0
	}
b:
	jw = m.G1
	if jw == 0 {
		goto a1
	}
a2:
	m.StepsLeft = b
	return
r:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 48
	fd = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(y)))
	ff = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fj = *(*int32)(unsafe.Add(a, uint32(y)+24))
	fk = *(*int32)(unsafe.Add(a, uint32(y)+28))
	fl = *(*int32)(unsafe.Add(a, uint32(y)+32))
	fm = *(*int32)(unsafe.Add(a, uint32(y)+36))
	fn = *(*int32)(unsafe.Add(a, uint32(y)+40))
	fo = *(*int32)(unsafe.Add(a, uint32(y)+44))
	fp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = fe
	e = fp
	u = ff
	aK = fg
	A = fh
	c3 = fi
	c4 = fj
	a9 = fk
	V = fl
	W = fm
	c5 = fn
	D = fo
	goto s
a:
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = t
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 4
	jC = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = s
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 48
	m.StepsLeft = b
	return
t:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	d = fw
	goto u
v:
	fy = m.G0
	c6 = fy - 48
	m.G0 = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	fz = *(*int32)(unsafe.Add(a, uint32(c7+24)))
	w = c7
	bX = base.B2i32(fz == 0)
	F = c6
	goto w
x:
	if bX != 0 {
		bb = a9
		goto n
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(w+56))))
	fB = base.B2i32(c8 != 1)
	if c8 != 1 {
		b0 = fB
		b1 = a9
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w+36)))
	fC = base.B2i32(ba == 0)
	if ba == 0 {
		b0 = ba
		b1 = fC
		goto o
	}
	bY = ba
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if c9 != 0 {
		bb = c9
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+4)))
	da = 0
	db = base.B2i32(bZ == da)
	if db == da {
		bY = bZ
		goto a3
	}
	b0 = bZ
	b1 = db
o:
	bd = w + 44
	b2 = b0
	b3 = b1
	goto y
n:
	fD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(fD+84))))
	fE = base.B2i32(dc&31 == 6)
	if dc&31 == 6 {
		B = c
		ck = e
		I = u
		cl = A
		cm = w
		cn = fE
		J = bb
		K = V
		L = W
		N = D
		goto l
	}
	dd = *(*int32)(unsafe.Add(a, uint32(w+16)))
	fF = base.B2i32(dd == 0)
	if dd == 0 {
		B = c
		ck = e
		I = u
		cl = A
		cm = w
		cn = fF
		J = bb
		K = V
		L = W
		N = D
		goto l
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(w+56))))
	fG = base.B2i32(de != 1)
	if de != 1 {
		g = c
		v = e
		x = u
		aq = A
		a1 = w
		a2 = fG
		a3 = bb
		a4 = V
		a5 = W
		T = D
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(w+36)))
	df = base.B2i32(bc == 0)
	if bc == 0 {
		g = c
		v = e
		x = u
		aq = A
		a1 = w
		a2 = bc
		a3 = df
		a4 = V
		a5 = W
		T = D
		goto e
	}
	at = c
	bm = e
	bn = u
	cg = A
	bo = w
	ch = bc
	dJ = df
	bp = V
	bq = W
	br = D
	goto W
z:
	m.StepsLeft = b - 1
	fI = Fn6749(m, bd, 36)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		i = c
		j = e
		k = u
		l = A
		n = bd
		o = b2
		p = b3
		q = V
		r = W
		s = D
		t = 0
		goto a
	}
	f = fI
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	dh = 8
	b4 = c + dh
	fL = *(*int32)(unsafe.Add(a, uint32(b4)))
	di = fL + 68
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj + 1
	dk = f + 32
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	fN = fM & 192
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(fN)
	dl = 24
	e7 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f+dl))) = e7
	dm = 16
	*(*int64)(unsafe.Add(a, uint32(f+dm))) = e7
	dn = 12
	*(*int32)(unsafe.Add(a, uint32(f+dn))) = dj
	do = u + dn
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(do))) = f
	*(*int32)(unsafe.Add(a, uint32(f+dh))) = dp
	*(*int32)(unsafe.Add(a, uint32(dp+4))) = f
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if fO&dm != 0 {
		goto a4
	}
	dr = 0
	ds = dl
a5:
	fP = *(*int32)(unsafe.Add(a, uint32(ds)))
	fQ = *(*int32)(unsafe.Add(a, uint32(e)))
	be = dr + 44
	ae = fP
	bf = fQ
	b5 = b4
	goto C
a4:
	dq = *(*int32)(unsafe.Add(a, uint32(b4)))
	dr = dq
	ds = dq + 24
	goto a5
D:
	m.StepsLeft = b - 1
	fS = Fn6749(m, be, 20)
	a = m.M
	b = m.StepsLeft
	dt = 1
	fT = m.G1
	if fT == dt {
		i = c
		j = e
		k = u
		l = A
		n = be
		o = f
		p = ae
		q = bf
		r = b5
		s = D
		t = dt
		goto a
	}
	G = fS
	goto E
F:
	*(*int64)(unsafe.Add(a, uint32(G))) = 3
	*(*int32)(unsafe.Add(a, uint32(G+16))) = bf
	*(*int32)(unsafe.Add(a, uint32(G+12))) = ae
	if ae != 0 {
		goto a6
	}
a7:
	dw = G + 8
	b6 = u + 12
	dx = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx
	*(*int32)(unsafe.Add(a, uint32(b6))) = G
	*(*int32)(unsafe.Add(a, uint32(dx+4))) = G
	af = b6
	aL = 0
	b7 = dw
	goto G
a6:
	du = ae + 28
	fV = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(du))) = fV + 1
	dv = ae + 32
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	fX = fW | 8
	*(*uint8)(unsafe.Add(a, uint32(dv))) = uint8(fX)
	goto a7
H:
	m.StepsLeft = b - 1
	Fn7029(m, u, c, 0, A)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		i = c
		j = e
		k = u
		l = A
		n = G
		o = f
		p = af
		q = aL
		r = b7
		s = D
		t = 2
		goto a
	}
	goto I
J:
	f1 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	f2 = *(*int32)(unsafe.Add(a, uint32(e)))
	dy = c + 8
	f3 = *(*int32)(unsafe.Add(a, uint32(dy)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3+24)))
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = f4
	bg = f2
	bh = f1
	ag = dy
	as = F + 32
	goto K
L:
	dz = 1
	m.StepsLeft = b - 1
	f6 = Fn6748(m, c, bg, bh, 23, dz, as)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == dz {
		i = c
		j = e
		k = u
		l = bg
		n = bh
		o = f
		p = af
		q = aL
		r = ag
		s = as
		t = 3
		goto a
	}
	aM = f6
	goto M
N:
	dA = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(aM+8))) = dA
	*(*int32)(unsafe.Add(a, uint32(af))) = aM
	*(*int32)(unsafe.Add(a, uint32(dA+4))) = aM
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if f9&16 == 0 {
		goto a8
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ag)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc+24)))
	b9 = gd + 28
	ge = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ge + 1
	gf = *(*int32)(unsafe.Add(a, uint32(ag)))
	dB = b9
	ca = gf
a9:
	bi = ca + 44
	cb = dB
	bj = ca
	goto O
a8:
	ga = *(*int32)(unsafe.Add(a, 24))
	b8 = ga + 28
	gb = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = gb + 1
	dB = b8
	ca = aL
	goto a9
P:
	m.StepsLeft = b - 1
	gh = Fn6749(m, bi, 20)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		i = c
		j = e
		k = u
		l = bi
		n = cb
		o = f
		p = af
		q = bj
		r = ag
		s = as
		t = 4
		goto a
	}
	H = gh
	goto Q
R:
	*(*int64)(unsafe.Add(a, uint32(H))) = 3
	*(*int32)(unsafe.Add(a, uint32(H+16))) = -1
	dC = 12
	*(*int32)(unsafe.Add(a, uint32(H+dC))) = f
	cc = f + 32
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	dD = 8
	gl = gk | dD
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(gl)
	dE = f + 28
	gm = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = gm + 1
	dF = H + dD
	cd = u + dC
	dG = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dG
	*(*int32)(unsafe.Add(a, uint32(cd))) = H
	*(*int32)(unsafe.Add(a, uint32(dG+4))) = H
	if aK != 0 {
		goto b
	}
	gn = *(*int32)(unsafe.Add(a, uint32(e)))
	gp = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bk = gp
	bl = gn
	ce = dF
	aN = cd
	cf = cc
	goto S
T:
	dH = 0
	m.StepsLeft = b - 1
	gr = Fn6745(m, c, bl, bk, 14, dH, dH)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		i = c
		j = bk
		k = bl
		l = ce
		n = H
		o = aN
		p = cf
		q = bj
		r = ag
		s = as
		t = 5
		goto a
	}
	aO = gr
	goto U
V:
	dI = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO+8))) = dI
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	*(*int32)(unsafe.Add(a, uint32(dI+4))) = aO
	goto b
X:
	aP = ch
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aP)))
	if ci == 0 {
		goto bb
	}
	dM = base.B2i32(at == 0)
	if at == 0 {
		ai = at
		au = bm
		av = bn
		aw = dM
		ax = bo
		ay = aP
		az = ci
		aA = bp
		aB = bq
		aC = br
		goto d
	}
	dN = dM
	dO = aP
	dP = ci
	goto Y
bb:
	cj = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	dK = 0
	dL = base.B2i32(cj == dK)
	if dL == dK {
		aP = cj
		goto ba
	}
	g = at
	v = bm
	x = bn
	aq = cg
	a1 = bo
	a2 = cj
	a3 = dL
	a4 = bp
	a5 = bq
	T = br
	goto e
Z:
	dQ = cn
	goto aa
ac:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	gx = base.B2i32(dS&16 == 0)
	if dS&16 == 0 {
		ai = B
		au = X
		av = I
		aw = gx
		ax = co
		ay = C
		az = J
		aA = K
		aB = L
		aC = N
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C+8)))
	gy = base.B2i32(aQ == 0)
	if aQ == 0 {
		ai = B
		au = X
		av = I
		aw = gy
		ax = aQ
		ay = C
		az = J
		aA = K
		aB = L
		aC = N
		goto d
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aQ+24)))
	if dT != 0 {
		S = B
		E = X
		ak = I
		cL = dT
		cM = aQ
		aW = C
		cN = J
		bD = K
		bE = L
		aD = N
		goto m
	}
	dU = *(*int32)(unsafe.Add(a, uint32(C+4)))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(dU+84))))
	aR = gz&31 - 2
	Y = dU
	goto ad
ae:
	switch aR {
	case 0:
		S = B
		E = X
		ak = I
		cL = aR
		cM = Y
		aW = C
		cN = J
		bD = K
		bE = L
		aD = N
		goto m
	default:
		bx = X
		goto ai
	case 4:
	}
	gB = *(*int32)(unsafe.Add(a, uint32(X)))
	bs = gB
	goto af
ag:
	ah = 0
	gD = m.G1
	if gD == 2 {
		goto bc
	}
	aS = B
	bt = bs
	cp = 25226746
	aT = ah
	dV = ah
	dW = ah
	dX = ah
	dY = ah
	dZ = ah
bd:
	gR = m.G1
	if gR == 2 {
		goto be
	}
	bu = ah
bf:
	gY = m.G1
	if gY == 0 {
		goto bg
	}
	cs = dV
	ct = dW
	bv = dX
	cu = dY
	cv = dZ
bh:
	g2 = m.G1
	d2 = 0
	if base.B2i32(g2 == d2)|base.B2i32(bu == d2) != 0 {
		goto bi
	}
	Z = aT
bj:
	g5 = m.G1
	if g5 == 0 {
		goto bk
	}
	bw = bt
bl:
	g7 = m.G1
	if g7 == 0 {
		goto bm
	}
bn:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(bu == 1) != 0 {
		goto bo
	}
f:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(bu == 2) != 0 {
		goto bp
	}
bq:
	hc = m.G1
	if hc == 0 {
		goto g
	}
br:
	hd = m.G1
	if hd == 0 {
		goto bs
	}
g:
	hf = m.G1
	if hf == 0 {
		goto bt
	}
p:
	hp = m.G1
	if hp == 1 {
		i = B
		j = bs
		k = I
		l = aR
		n = Y
		o = C
		p = J
		q = K
		r = L
		s = N
		t = 6
		goto a
	}
	goto ah
bc:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 36
	gH = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(O)))
	gJ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(O)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(O)+20))
	gN = *(*int32)(unsafe.Add(a, uint32(O)+24))
	gO = *(*int32)(unsafe.Add(a, uint32(O)+28))
	gP = *(*int32)(unsafe.Add(a, uint32(O)+32))
	gQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aS = gI
	bt = gQ
	cp = gJ
	aT = gK
	dV = gL
	dW = gM
	dX = gN
	dY = gO
	dZ = gP
	goto bd
h:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = cy
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aS
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = ct
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = bv
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = cu
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = cv
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 36
	goto p
be:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	bu = gX
	goto bf
bg:
	gZ = m.G0
	cq = gZ - 16
	m.G0 = cq
	d0 = aS + 8
	g0 = *(*int32)(unsafe.Add(a, uint32(d0)))
	cr = *(*int32)(unsafe.Add(a, uint32(g0)))
	m.StepsLeft = b - 1
	g1 = Fn7121(m, aS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = aT
	if cr != 6 {
		goto bu
	}
	d1 = 0
bv:
	cs = cr
	ct = cq
	bv = d0
	cu = d1
	cv = g1
	goto bh
bu:
	d1 = cr
	goto bv
bi:
	d3 = 0
	m.StepsLeft = b - 1
	g3 = Fn5047(m, cu, cv, bt, -1, d3, cp, aT)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		cw = bt
		cx = aT
		cy = d3
		goto h
	}
	Z = g3
	goto bj
bk:
	switch cs {
	case 0:
		goto br
	default:
		goto g
	case 2:
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = Z
	bw = base.B2i32(Z == 0)
	goto bl
bm:
	if bw != 0 {
		goto f
	}
	if Z&3 != 0 {
		goto f
	}
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn5618(m, aS, Z)
	a = m.M
	b = m.StepsLeft
	d4 = 1
	g9 = m.G1
	if g9 == d4 {
		cw = bw
		cx = Z
		cy = d4
		goto h
	}
	goto f
bp:
	m.StepsLeft = b - 1
	Fn5280(m, Z)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		cw = bw
		cx = Z
		cy = 2
		goto h
	}
	goto bq
bs:
	he = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(he))) = 6
	goto g
bt:
	m.G0 = ct + 16
	goto p
aj:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y+86))))
	hs = base.B2i32(d5&32 == 0)
	if d5&32 == 0 {
		ai = B
		au = bx
		av = I
		aw = hs
		ax = Y
		ay = C
		az = J
		aA = K
		aB = L
		aC = N
		goto d
	}
	cz = Y + 104
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if cA != 0 {
		X = bx
		dR = cz
		co = Y
		C = cA
		goto ab
	}
	d6 = cz
	d7 = cA
	goto ak
al:
	hu = *(*int32)(unsafe.Add(a, uint32(au)))
	by = hu
	goto am
an:
	aj = 0
	hw = m.G1
	if hw == 2 {
		goto bw
	}
	aU = ai
	bz = by
	cB = 25226746
	aV = aj
	d8 = aj
	d9 = aj
	ea = aj
	eb = aj
	ec = aj
bx:
	hK = m.G1
	if hK == 2 {
		goto by
	}
	bA = aj
bz:
	hR = m.G1
	if hR == 0 {
		goto bA
	}
	cE = d8
	cF = d9
	bB = ea
	cG = eb
	cH = ec
bB:
	hV = m.G1
	ef = 0
	if base.B2i32(hV == ef)|base.B2i32(bA == ef) != 0 {
		goto bC
	}
	aa = aV
bD:
	hY = m.G1
	if hY == 0 {
		goto bE
	}
	bC = bz
bF:
	h0 = m.G1
	if h0 == 0 {
		goto bG
	}
bH:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(bA == 1) != 0 {
		goto bI
	}
i:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(bA == 2) != 0 {
		goto bJ
	}
bK:
	h5 = m.G1
	if h5 == 0 {
		goto j
	}
bL:
	h6 = m.G1
	if h6 == 0 {
		goto bM
	}
j:
	h8 = m.G1
	if h8 == 0 {
		goto bN
	}
q:
	ij = m.G1
	if ij == 1 {
		i = ai
		j = by
		k = av
		l = aw
		n = ax
		o = ay
		p = az
		q = aA
		r = aB
		s = aC
		t = 7
		goto a
	}
	goto ao
bw:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 36
	hA = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = *(*int32)(unsafe.Add(a, uint32(Q)))
	hC = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hE = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	hF = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	hG = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	hH = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	hI = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	hJ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aU = hB
	bz = hJ
	cB = hC
	aV = hD
	d8 = hE
	d9 = hF
	ea = hG
	eb = hH
	ec = hI
	goto bx
k:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = cK
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 4
	ie = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aU
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = cF
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = bB
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = cG
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = cH
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 36
	goto q
by:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	bA = hQ
	goto bz
bA:
	hS = m.G0
	cC = hS - 16
	m.G0 = cC
	ed = aU + 8
	hT = *(*int32)(unsafe.Add(a, uint32(ed)))
	cD = *(*int32)(unsafe.Add(a, uint32(hT)))
	m.StepsLeft = b - 1
	hU = Fn7121(m, aU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = aV
	if cD != 6 {
		goto bO
	}
	ee = 0
bP:
	cE = cD
	cF = cC
	bB = ed
	cG = ee
	cH = hU
	goto bB
bO:
	ee = cD
	goto bP
bC:
	eg = 0
	m.StepsLeft = b - 1
	hW = Fn5047(m, cG, cH, bz, -1, eg, cB, aV)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		cI = bz
		cJ = aV
		cK = eg
		goto k
	}
	aa = hW
	goto bD
bE:
	switch cE {
	case 0:
		goto bL
	default:
		goto j
	case 2:
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = aa
	bC = base.B2i32(aa == 0)
	goto bF
bG:
	if bC != 0 {
		goto i
	}
	if aa&3 != 0 {
		goto i
	}
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn5618(m, aU, aa)
	a = m.M
	b = m.StepsLeft
	eh = 1
	h2 = m.G1
	if h2 == eh {
		cI = bC
		cJ = aa
		cK = eh
		goto k
	}
	goto i
bJ:
	m.StepsLeft = b - 1
	Fn5280(m, aa)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		cI = bC
		cJ = aa
		cK = 2
		goto k
	}
	goto bK
bM:
	h7 = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = 6
	goto j
bN:
	m.G0 = cF + 16
	goto q
ap:
	ei = E + 4
	im = *(*int32)(unsafe.Add(a, uint32(ei)))
	in = *(*int32)(unsafe.Add(a, uint32(E)))
	bF = in
	bG = im
	bH = ei
	goto aq
ar:
	ej = 0
	m.StepsLeft = b - 1
	ip = Fn6745(m, S, bF, bG, 14, ej, ej)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		i = S
		j = E
		k = ak
		l = bF
		n = bG
		o = aW
		p = bH
		q = bD
		r = bE
		s = aD
		t = 8
		goto a
	}
	aX = ip
	goto as
at:
	ek = aX + 8
	el = ak + 12
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em
	*(*int32)(unsafe.Add(a, uint32(el))) = aX
	*(*int32)(unsafe.Add(a, uint32(em+4))) = aX
	is = *(*int32)(unsafe.Add(a, uint32(bH)))
	it = *(*int32)(unsafe.Add(a, uint32(E)))
	al = aW
	en = ek
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = 11
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(al)+2)))
	iu = base.B2i32(eo&16 == 0)
	if eo&16 == 0 {
		an = iu
		ao = al
		ab = aE
		ap = en
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(al+8)))
	iv = base.B2i32(am == 0)
	if am == 0 {
		an = am
		ao = al
		ab = aE
		ap = iv
		goto c
	}
	iw = *(*int32)(unsafe.Add(a, uint32(am+16)))
	ep = 0
	eq = base.B2i32(iw == ep)
	if eq == ep {
		goto bR
	}
	aF = *(*int32)(unsafe.Add(a, uint32(al+4)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(aF+84))))
	aG = ix&31 - 1
	switch aG {
	case 0, 5:
		an = am
		ao = aF
		ab = aE
		ap = aG
		goto c
	case 1:
		goto bS
	default:
	}
bT:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aF+86))))
	iz = base.B2i32(es&32 == 0)
	if es&32 == 0 {
		an = iz
		ao = aF
		ab = aE
		ap = aG
		goto c
	}
	et = aF + 104
	cO = *(*int32)(unsafe.Add(a, uint32(et)))
	if cO != 0 {
		al = cO
		en = aG
		goto bQ
	}
	an = et
	ao = cO
	ab = aE
	ap = aG
c:
	*(*int32)(unsafe.Add(a, uint32(F))) = ab
	bI = is
	cP = an
	cQ = ao
	bJ = ab
	aY = it
	bK = ap
	goto au
bR:
	an = am
	ao = al
	ab = 65547
	ap = eq
	goto c
bS:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(am+57))))
	iy = base.B2i32(er != 1)
	if er != 1 {
		an = iy
		ao = aF
		ab = aE
		ap = aG
		goto c
	}
	goto bT
av:
	eu = 1
	m.StepsLeft = b - 1
	iB = Fn6748(m, S, aY, bI, 81, eu, F)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == eu {
		i = S
		j = E
		k = ak
		l = bI
		n = cP
		o = cQ
		p = bJ
		q = aY
		r = bK
		s = aD
		t = 9
		goto a
	}
	aH = iB
	goto aw
ax:
	ev = aH + 8
	cR = ak + 12
	ew = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ew
	*(*int32)(unsafe.Add(a, uint32(cR))) = aH
	*(*int32)(unsafe.Add(a, uint32(ew+4))) = aH
	if aK == 0 {
		goto b
	}
	iE = *(*int32)(unsafe.Add(a, uint32(E)))
	iF = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bL = iF
	bM = iE
	cS = ev
	aZ = cR
	goto ay
az:
	ex = 0
	m.StepsLeft = b - 1
	iH = Fn6745(m, S, bM, bL, 9, ex, ex)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		i = S
		j = bL
		k = bM
		l = cS
		n = aH
		o = aZ
		p = bJ
		q = aY
		r = bK
		s = aD
		t = 10
		goto a
	}
	a0 = iH
	goto aA
aB:
	ey = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0+8))) = ey
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	*(*int32)(unsafe.Add(a, uint32(ey+4))) = a0
	goto b
aC:
	bN = a1
	goto aD
aE:
	m.StepsLeft = b - 1
	iM = Fn6749(m, bN, 36)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		i = g
		j = v
		k = x
		l = aq
		n = bN
		o = a2
		p = a3
		q = a4
		r = a5
		s = T
		t = 11
		goto a
	}
	h = iM
	goto aF
aG:
	*(*int64)(unsafe.Add(a, uint32(h))) = 1
	ez = 8
	eA = g + ez
	iP = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = iP + 68
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eC + 1
	eD = h + 32
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	eE = iQ & 192
	*(*uint8)(unsafe.Add(a, uint32(eD))) = uint8(eE)
	e8 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(h+24))) = e8
	*(*int64)(unsafe.Add(a, uint32(h+16))) = e8
	eF = 12
	*(*int32)(unsafe.Add(a, uint32(h+eF))) = eC
	eG = x + eF
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = h
	eI = h + ez
	*(*int32)(unsafe.Add(a, uint32(eI))) = eH
	*(*int32)(unsafe.Add(a, uint32(eH+4))) = h
	bO = 0
	cT = eI
	a6 = eA
	bP = eE
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn7029(m, x, g, 0, aq)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		i = g
		j = v
		k = x
		l = aq
		n = bO
		o = h
		p = cT
		q = a6
		r = bP
		s = T
		t = 12
		goto a
	}
	goto aJ
aK:
	eJ = 16
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if iU&eJ != 0 {
		goto bU
	}
	eL = bO
	eM = eJ
bV:
	iV = *(*int32)(unsafe.Add(a, uint32(eM)))
	iW = *(*int32)(unsafe.Add(a, uint32(v)))
	bQ = iW
	bR = eL + 44
	ar = iV
	goto aL
bU:
	eK = *(*int32)(unsafe.Add(a, uint32(a6)))
	eL = eK
	eM = eK + 16
	goto bV
aM:
	m.StepsLeft = b - 1
	iY = Fn6749(m, bR, 20)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		i = g
		j = v
		k = x
		l = bQ
		n = bR
		o = h
		p = ar
		q = a6
		r = bP
		s = T
		t = 13
		goto a
	}
	ac = iY
	goto aN
aO:
	*(*int64)(unsafe.Add(a, uint32(ac))) = 3
	*(*int32)(unsafe.Add(a, uint32(ac+16))) = bQ
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = ar
	if ar != 0 {
		goto bW
	}
bX:
	eP = 8
	cU = x + 12
	eQ = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(ac+eP))) = eQ
	*(*int32)(unsafe.Add(a, uint32(cU))) = ac
	eR = 4
	*(*int32)(unsafe.Add(a, uint32(eQ+eR))) = ac
	i4 = *(*int32)(unsafe.Add(a, uint32(v+eR)))
	i5 = *(*int32)(unsafe.Add(a, uint32(v)))
	eS = g + eP
	i6 = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = 16
	i7 = *(*int32)(unsafe.Add(a, uint32(i6+eT)))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = i7
	bS = i5
	bT = i4
	aI = cU
	aJ = eS
	a7 = F + eT
	goto aP
bW:
	eN = ar + 28
	i1 = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = i1 + 1
	eO = ar + 32
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	i3 = i2 | 8
	*(*uint8)(unsafe.Add(a, uint32(eO))) = uint8(i3)
	goto bX
aQ:
	eU = 1
	m.StepsLeft = b - 1
	i9 = Fn6748(m, g, bS, bT, 23, eU, a7)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == eU {
		i = g
		j = v
		k = x
		l = bS
		n = bT
		o = h
		p = aI
		q = aJ
		r = a7
		s = T
		t = 14
		goto a
	}
	a8 = i9
	goto aR
aS:
	eV = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(a8+8))) = eV
	*(*int32)(unsafe.Add(a, uint32(aI))) = a8
	*(*int32)(unsafe.Add(a, uint32(eV+4))) = a8
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if jc&16 == 0 {
		goto bY
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf+16)))
	eW = jg + 28
	jh = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = jh + 1
	ji = *(*int32)(unsafe.Add(a, uint32(aJ)))
	eX = aI
	cW = ji
bZ:
	bU = cW + 44
	cX = cW
	cY = eX
	goto aT
bY:
	jd = *(*int32)(unsafe.Add(a, 16))
	cV = jd + 28
	je = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = je + 1
	eX = cV
	cW = 0
	goto bZ
aU:
	m.StepsLeft = b - 1
	jk = Fn6749(m, bU, 20)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		i = g
		j = v
		k = x
		l = bU
		n = cX
		o = h
		p = cY
		q = aJ
		r = a7
		s = T
		t = 15
		goto a
	}
	ad = jk
	goto aV
aW:
	*(*int64)(unsafe.Add(a, uint32(ad))) = 3
	*(*int32)(unsafe.Add(a, uint32(ad+16))) = -1
	eY = 12
	*(*int32)(unsafe.Add(a, uint32(ad+eY))) = h
	cZ = h + 32
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	eZ = 8
	jo = jn | eZ
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(jo)
	e0 = h + 28
	jp = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = jp + 1
	*(*int32)(unsafe.Add(a, uint32(e0))) = e1
	c0 = x + eY
	e2 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(ad+eZ))) = e2
	*(*int32)(unsafe.Add(a, uint32(c0))) = ad
	*(*int32)(unsafe.Add(a, uint32(e2+4))) = ad
	if aK != 0 {
		goto b
	}
	jq = *(*int32)(unsafe.Add(a, uint32(v)))
	jr = *(*int32)(unsafe.Add(a, uint32(v+4)))
	c1 = jr
	c2 = jq
	e3 = e1
	bV = c0
	e4 = cZ
	goto aX
aY:
	e5 = 0
	m.StepsLeft = b - 1
	jt = Fn6745(m, g, c2, c1, 14, e5, e5)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		i = g
		j = c1
		k = c2
		l = e3
		n = ad
		o = bV
		p = e4
		q = aJ
		r = a7
		s = T
		t = 16
		goto a
	}
	bW = jt
	goto aZ
a0:
	e6 = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW+8))) = e6
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	*(*int32)(unsafe.Add(a, uint32(e6+4))) = bW
	goto b
a1:
	m.G0 = F + 48
	goto a2
}
func Fn6974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, dQ, dR, dS, dT, dU, y, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, x, d, c, B, Q, h, az int32
	var z, T, f, bx, ci, by, cj, bz, bA, bB, aA, ed, ee, ef, eg, eh int32
	var ei, ej, g, ek, el, ck, aB, e, em, en, cl, cm, eo, cn, co, cp int32
	var aC, aD, H, ab, aE, N, ep, cq, cr, eq, er, ac, es, bC, cs, et int32
	var eu, C, aF, aG, J, ev, bD, ew, ex, ad, ey, ct, cu, ez, eA, eB int32
	var aH, aI, aJ, eC, cv, eD, eE, ae, eF, cw, eG, eH, aK, aL, aM, eI int32
	var cx, eJ, eK, af, eL, cy, cz, cA, eM, eN, eO, aN, aO, bE, eP, cB int32
	var eQ, eR, ag, eS, cC, eT, eU, aP, U, V, eV, cD, eW, eX, ah, eY int32
	var bF, eZ, e0, aQ, aR, ai, aS, e1, cE, e2, e3, bG, e4, cF, cG, cH int32
	var bH, bI, bJ, bK, e5, e6, cI, e7, aT, aU, aV, e8, cJ, e9, fa, cK int32
	var fb, cL, W, cM, cN, D, cO, E, bL, fc, cP, bM, bN, cQ, cR, fd int32
	var cS, cT, fe, ff, aW, aX, aY, aj, F, G, fg, cU, fh, fi, ak, fj int32
	var cV, cW, fk, fl, fm, al, am, bO, aZ, fn, cX, fo, fp, fq, bP, fr int32
	var X, fs, ft, fu, cY, a0, bQ, a1, fv, cZ, fw, fx, an, fy, bR, c0 int32
	var c1, fz, fA, O, a2, ao, a3, fB, c2, c3, fC, fD, ap, fE, c4, c5 int32
	var a4, bS, fF, fG, fH, a5, a6, a7, fI, c6, fJ, fK, aq, fL, bT, c7 int32
	var c8, c9, da, a8, K, a9, fM, fN, ar, db, fO, dc, fP, fQ, fR, fS int32
	var fT, bU, fU, fV, fW, ba, R, dd, fX, fY, fZ, f0, f1, f2, f3, bb int32
	var f4, f5, bV, I, f6, de, bW, f7, df, f8, f9, bc, ga, gb, gc, bd int32
	var gd, ge, dg, gf, bX, gg, be, bY, gh, gi, gj, dh, gk, bZ, b0, b1 int32
	var gl, gm, gn, gp, gq, gr, b2, gs, gt, gu, di, gv, bf, gw, bg, gx int32
	var gy, dj, dk, gz, gA, dl, gB, bh, bi, bj, bk, gC, dm, dn, gD, gE int32
	var as, gF, b3, do, dp, dq, gG, gH, gI, gJ, Y, at, bl, au, P, gK int32
	var dr, gL, gM, gN, b4, gO, bm, gP, b5, ds, gQ, gR, Z, gS, dt, b6 int32
	var bn, b7, b8, gT, gU, du, dv, bo, bp, bq, b9, gV, dw, gW, gX, av int32
	var gY, ca, cb, dx, dy, dz, dA, dB, dC, dD, cc, cd, gZ, dE, g0, g1 int32
	var aa, br, bs, g2, dF, g3, g4, aw, g5, ce, dG, g6, dH, dI, S, bt int32
	var bu, cf, bv, g7, dJ, g8, g9, ax, ha, cg, hb, hc, bw, ch, dK, hd int32
	var dL, he, hf, ay, hg, dM, dN, dO, dP, hh, i, j, k, l, n, o int32
	var p, q, r, s, t, u, v, w, hi, hj, hk, hl, hm, hn, A, ho int32
	var hp, hq int32
	L = 0
	dQ = m.G1
	if dQ == 2 {
		goto e
	}
	x = l0
	d = l1
	c = l2
	B = l3
	Q = l4
	h = l5
	az = l6
	z = l7
	T = l8
	f = l9
	bx = L
	ci = L
	by = L
	cj = L
	bz = L
	bA = L
	bB = L
	aA = L
f:
	ed = m.G1
	if ed == 2 {
		goto g
	}
	g = L
h:
	ek = m.G1
	if ek == 0 {
		goto i
	}
	aB = ci
	e = cj
j:
	em = m.G1
	if em == 0 {
		goto k
	}
	aC = bx
	aD = aB
	H = by
	ab = bz
	aE = bA
	N = bB
l:
	ep = m.G1
	cq = 0
	if base.B2i32(ep == cq)|base.B2i32(g == cq) != 0 {
		goto m
	}
	ac = aD
n:
	es = m.G1
	if es == 0 {
		goto o
	}
	C = aC
	aF = ac
	aG = aE
	J = aA
p:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	ad = aF
r:
	ey = m.G1
	if ey == 0 {
		goto s
	}
	aH = ad
	aI = ab
	aJ = aG
t:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	ae = aH
v:
	eF = m.G1
	if eF == 0 {
		goto w
	}
	aK = ae
	aL = aI
	aM = aJ
x:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	af = aK
z:
	eL = m.G1
	if eL == 0 {
		goto A
	}
	aN = af
	aO = aL
	bE = aM
B:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(g == 4) != 0 {
		goto C
	}
	ag = aN
D:
	eS = m.G1
	if eS == 0 {
		goto E
	}
	aP = ag
	U = aO
	V = bE
F:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(g == 5) != 0 {
		goto G
	}
	ah = aP
H:
	eY = m.G1
	if eY == 0 {
		goto I
	}
	aQ = C
	aR = ah
	ai = H
	aS = N
J:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(g == 6) != 0 {
		goto K
	}
	bG = aQ
L:
	e4 = m.G1
	if e4 == 0 {
		W = bG
		cM = ai
		cN = U
		D = V
		cO = aS
		E = J
		bL = Q
		goto M
	}
	cF = bG
	cG = aR
	cH = ai
	bH = U
	bI = V
	bJ = aS
	bK = J
N:
	e5 = m.G1
	if e5 == 0 {
		goto O
	}
	aT = cF
	aU = cG
	aV = cH
P:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(g == 7) != 0 {
		goto Q
	}
	cK = aT
R:
	fb = m.G1
	if fb != 0 {
		goto S
	}
	cL = B
T:
	W = cK
	cM = aV
	cN = bH
	D = bI
	cO = bJ
	E = bK
	bL = cL
M:
	fc = m.G1
	if fc == 0 {
		goto U
	}
	aW = B
	aX = W
	aY = bL
	aj = cM
	F = cN
	G = cO
V:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(g == 8) != 0 {
		goto W
	}
	ak = aW
X:
	fj = m.G1
	if fj == 0 {
		goto Y
	}
	al = ak
	am = aX
	bO = aY
	aZ = aj
Z:
	fn = m.G1
	if al != 0 {
		goto aa
	}
	cX = 1
ab:
	if cX != 0 {
		goto ac
	}
	X = al
ad:
	fs = m.G1
	if fs == 0 {
		goto ae
	}
	a0 = X
	bQ = bO
	a1 = aZ
af:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(g == 10) != 0 {
		goto ag
	}
	an = am
ah:
	fy = m.G1
	if fy == 0 {
		goto ai
	}
	O = a0
	a2 = an
	ao = bQ
	a3 = a1
aj:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(g == 11) != 0 {
		goto ak
	}
	ap = a2
al:
	fE = m.G1
	if fE == 0 {
		goto am
	}
	a4 = ap
	bS = a3
an:
	fF = m.G1
	if fF == 0 {
		goto ao
	}
	a5 = a4
	a6 = ao
	a7 = bS
ap:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(g == 12) != 0 {
		goto aq
	}
	aq = a5
ar:
	fL = m.G1
	if fL == 0 {
		goto as
	}
	c8 = O
	c9 = a7
at:
	da = c8
	a8 = aq
	K = a6
	a9 = c9
au:
	fM = m.G1
	fN = m.G1
	if fN != 0 {
		goto av
	}
	ar = base.B2i32(z == 0)
aw:
	if ar != 0 {
		goto ax
	}
	db = 1
ay:
	if db != 0 {
		goto az
	}
	dj = ar
	dk = z
aA:
	gz = m.G1
	if gz == 0 {
		goto aB
	}
	bh = dj
	bi = dk
	bj = a8
	bk = a9
aC:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(g == 15) != 0 {
		goto aD
	}
	as = bj
aE:
	gF = m.G1
	if gF == 0 {
		goto aF
	}
	Y = bh
	at = h
	bl = bi
	au = as
	P = bk
aG:
	gK = m.G1
	if au != 0 {
		goto aH
	}
	dr = 1
aI:
	if dr != 0 {
		goto aJ
	}
	bm = au
aK:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(g == 17) != 0 {
		goto aL
	}
	Z = bm
aM:
	gS = m.G1
	if gS == 0 {
		goto aN
	}
	bn = Y
	b7 = at
	b8 = bl
aO:
	gT = m.G1
	if gT == 0 {
		goto aP
	}
	bo = bn
	bp = b7
	bq = b8
	b9 = Z
aQ:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(g == 18) != 0 {
		goto aR
	}
	av = bo
aS:
	gY = m.G1
	if gY == 0 {
		goto aT
	}
	dy = bp
	dz = f
	dA = b9
aU:
	dB = av
	dC = dy
	dD = bq
	cc = dz
	cd = dA
aV:
	gZ = m.G1
	if gZ == 0 {
		goto aW
	}
	aa = dB
	br = dC
	bs = dD
aX:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(g == 19) != 0 {
		goto aY
	}
	aw = cd
aZ:
	g5 = m.G1
	if g5 == 0 {
		goto a0
	}
	S = d
	bt = br
	bu = bs
	cf = cc
	bv = aw
a1:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(g == 20) != 0 {
		goto a2
	}
	ax = bv
a3:
	ha = m.G1
	if ha == 0 {
		goto a4
	}
	bw = c
	ch = aa
	dK = cf
a5:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(g == 21) != 0 {
		goto a6
	}
	ay = bw
a7:
	hg = m.G1
	if hg == 0 {
		goto a8
	}
a9:
	m.StepsLeft = b
	return
e:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 72
	dU = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(y)))
	dW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+20))
	d0 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(y)+28))
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+32))
	d3 = *(*int32)(unsafe.Add(a, uint32(y)+36))
	d4 = *(*int32)(unsafe.Add(a, uint32(y)+40))
	d5 = *(*int32)(unsafe.Add(a, uint32(y)+44))
	d6 = *(*int32)(unsafe.Add(a, uint32(y)+48))
	d7 = *(*int32)(unsafe.Add(a, uint32(y)+52))
	d8 = *(*int32)(unsafe.Add(a, uint32(y)+56))
	d9 = *(*int32)(unsafe.Add(a, uint32(y)+60))
	ea = *(*int32)(unsafe.Add(a, uint32(y)+64))
	eb = *(*int32)(unsafe.Add(a, uint32(y)+68))
	ec = *(*int32)(unsafe.Add(a, uint32(y)+4))
	x = dV
	d = ec
	c = dW
	B = dX
	Q = dY
	h = dZ
	az = d0
	z = d1
	T = d2
	f = d3
	bx = d4
	ci = d5
	by = d6
	cj = d7
	bz = d8
	bA = d9
	bB = ea
	aA = eb
	goto f
a:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = w
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(A))) = x
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+68)) = v
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 72
	m.StepsLeft = b
	return
g:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	g = ej
	goto h
i:
	el = m.G0
	ck = el - 208
	m.G0 = ck
	aB = base.B2i32(f == 0)
	e = ck
	goto j
k:
	if aB != 0 {
		cF = bx
		cG = aB
		cH = by
		bH = bz
		bI = bA
		bJ = bB
		bK = aA
		goto N
	}
	if c != 0 {
		goto ba
	}
	cl = -1
bb:
	cm = c + 20
	eo = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = 1
	co = T << (uint(cn) % 32)
	cp = co | cn
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = cp
	aC = cl
	aD = eo
	H = cm
	ab = cp
	aE = e + 176
	N = co
	goto l
ba:
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	cl = en >> 15
	goto bb
m:
	cr = 1
	m.StepsLeft = b - 1
	eq = Fn6748(m, x, aC, aD, 59, cr, aE)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == cr {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = aC
		q = aD
		r = H
		s = ab
		t = aE
		u = N
		v = aA
		w = 0
		goto a
	}
	ac = eq
	goto n
o:
	bC = d + 12
	cs = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = cs
	*(*int32)(unsafe.Add(a, uint32(bC))) = ac
	*(*int32)(unsafe.Add(a, uint32(cs+4))) = ac
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	eu = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = B
	C = bC
	aF = et >> 15
	aG = eu
	J = e + 160
	goto p
q:
	bD = 1
	m.StepsLeft = b - 1
	ew = Fn6748(m, x, aF, aG, 82, bD, J)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == bD {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = C
		q = aF
		r = H
		s = ab
		t = aG
		u = N
		v = J
		w = bD
		goto a
	}
	ad = ew
	goto r
s:
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = ct
	*(*int32)(unsafe.Add(a, uint32(C))) = ad
	*(*int32)(unsafe.Add(a, uint32(ct+4))) = ad
	cu = B + 28
	ez = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ez + 1
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	eB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = ab
	aH = eA
	aI = eB >> 15
	aJ = e + 144
	goto t
u:
	cv = 1
	m.StepsLeft = b - 1
	eD = Fn6748(m, x, aI, aH, 59, cv, aJ)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == cv {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = C
		q = aH
		r = H
		s = aI
		t = aJ
		u = N
		v = J
		w = 2
		goto a
	}
	ae = eD
	goto v
w:
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = cw
	*(*int32)(unsafe.Add(a, uint32(C))) = ae
	*(*int32)(unsafe.Add(a, uint32(cw+4))) = ae
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	eH = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = h
	aK = eG >> 15
	aL = eH
	aM = e + 128
	goto x
y:
	cx = 1
	m.StepsLeft = b - 1
	eJ = Fn6748(m, x, aK, aL, 15, cx, aM)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == cx {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = C
		q = aK
		r = H
		s = aL
		t = aM
		u = N
		v = J
		w = 3
		goto a
	}
	af = eJ
	goto z
A:
	cy = af + 8
	cz = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	*(*int32)(unsafe.Add(a, uint32(C))) = af
	*(*int32)(unsafe.Add(a, uint32(cz+4))) = af
	cA = h + 28
	eM = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = eM + 1
	eN = *(*int32)(unsafe.Add(a, uint32(H)))
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = eO >> 15
	aO = eN
	bE = cy
	goto B
C:
	cB = 0
	m.StepsLeft = b - 1
	eQ = Fn6745(m, x, aN, aO, 9, cB, cB)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = C
		q = aN
		r = H
		s = aO
		t = bE
		u = N
		v = J
		w = 4
		goto a
	}
	ag = eQ
	goto D
E:
	cC = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = cC
	*(*int32)(unsafe.Add(a, uint32(C))) = ag
	*(*int32)(unsafe.Add(a, uint32(cC+4))) = ag
	eT = *(*int32)(unsafe.Add(a, uint32(H)))
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = N - 1
	aP = eT
	U = eU >> 15
	V = e + 112
	goto F
G:
	cD = 1
	m.StepsLeft = b - 1
	eW = Fn6748(m, x, U, aP, 59, cD, V)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == cD {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = C
		q = aP
		r = H
		s = U
		t = V
		u = N
		v = J
		w = 5
		goto a
	}
	ah = eW
	goto H
I:
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(ah+8))) = bF
	*(*int32)(unsafe.Add(a, uint32(C))) = ah
	*(*int32)(unsafe.Add(a, uint32(bF+4))) = ah
	eZ = *(*int32)(unsafe.Add(a, uint32(H)))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = Q
	aQ = eZ
	aR = e0 >> 15
	ai = e + 96
	aS = bF
	goto J
K:
	cE = 1
	m.StepsLeft = b - 1
	e2 = Fn6748(m, x, aR, aQ, 23, cE, ai)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == cE {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = aQ
		q = aR
		r = ai
		s = U
		t = V
		u = aS
		v = J
		w = 6
		goto a
	}
	bG = e2
	goto L
O:
	if c != 0 {
		goto bc
	}
	cI = -1
bd:
	e7 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = B
	aT = cI
	aU = e + 192
	aV = e7
	goto P
bc:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	cI = e6 >> 15
	goto bd
Q:
	cJ = 1
	m.StepsLeft = b - 1
	e9 = Fn6748(m, x, aT, aV, 23, cJ, aU)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == cJ {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = aT
		q = aU
		r = aV
		s = bH
		t = bI
		u = bJ
		v = bK
		w = 7
		goto a
	}
	cK = e9
	goto R
S:
	cL = aU
	goto T
U:
	cP = 8
	bM = d + 12
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(W+cP))) = bN
	cQ = 4
	*(*int32)(unsafe.Add(a, uint32(bN+cQ))) = W
	*(*int32)(unsafe.Add(a, uint32(bM))) = B
	*(*int32)(unsafe.Add(a, uint32(B+cP))) = W
	cR = bL + 28
	fd = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = fd + 1
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	*(*int32)(unsafe.Add(a, uint32(W+cQ))) = B
	cT = c + 20
	fe = *(*int32)(unsafe.Add(a, uint32(cT)))
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = ff >> 15
	aX = cT
	aY = fe
	aj = bM
	F = cS
	G = bN
	goto V
W:
	cU = 0
	m.StepsLeft = b - 1
	fh = Fn6745(m, x, aW, aY, 18, cU, cU)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		i = d
		j = c
		k = aW
		l = h
		n = z
		o = f
		p = aX
		q = aY
		r = aj
		s = F
		t = D
		u = G
		v = E
		w = 8
		goto a
	}
	ak = fh
	goto X
Y:
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = cV
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	cW = cV + 4
	*(*int32)(unsafe.Add(a, uint32(cW))) = ak
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	fl = *(*int32)(unsafe.Add(a, uint32(aX)))
	fm = *(*int32)(unsafe.Add(a, _consts[29]))
	al = fm
	am = fl
	bO = cW
	aZ = fk
	goto Z
aa:
	cX = fn
	goto ab
ac:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(g == 9) != 0 {
		goto be
	}
	bP = al
bf:
	fr = m.G1
	if fr == 0 {
		goto bg
	}
bh:
	X = bP
	goto ad
be:
	m.StepsLeft = b - 1
	fp = Fn9958(m, 25185823, 11)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		i = d
		j = c
		k = al
		l = h
		n = z
		o = f
		p = am
		q = bO
		r = aZ
		s = F
		t = D
		u = G
		v = E
		w = 9
		goto a
	}
	bP = fp
	goto bf
bg:
	*(*int32)(unsafe.Add(a, _consts[29])) = bP
	goto bh
ae:
	ft = base.B2i32(X&1 == 0)
	if X&1 == 0 {
		goto bi
	}
	cY = X<<8 | 14
bj:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = cY
	a0 = e + 80
	bQ = ft
	a1 = aZ >> 15
	goto af
bi:
	m.StepsLeft = b - 1
	fu = Fn9966(m, X)
	a = m.M
	b = m.StepsLeft
	cY = fu
	goto bj
ag:
	cZ = 1
	m.StepsLeft = b - 1
	fw = Fn6748(m, x, a1, am, 7, cZ, a0)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == cZ {
		i = d
		j = c
		k = a0
		l = h
		n = z
		o = f
		p = am
		q = bQ
		r = a1
		s = F
		t = D
		u = G
		v = E
		w = 10
		goto a
	}
	an = fw
	goto ah
ai:
	bR = d + 12
	c0 = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(an+8))) = c0
	*(*int32)(unsafe.Add(a, uint32(bR))) = an
	*(*int32)(unsafe.Add(a, uint32(c0+4))) = an
	c1 = c + 20
	fz = *(*int32)(unsafe.Add(a, uint32(c1)))
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	O = bR
	a2 = fA >> 15
	ao = c1
	a3 = fz
	goto aj
ak:
	c2 = 0
	c3 = 1
	m.StepsLeft = b - 1
	fC = Fn6812(m, x, a2, a3, 157, 3, c2, c3, c2)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == c3 {
		i = d
		j = c
		k = O
		l = h
		n = z
		o = f
		p = a2
		q = ao
		r = a3
		s = F
		t = D
		u = G
		v = E
		w = 11
		goto a
	}
	ap = fC
	goto al
am:
	c4 = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = c4
	*(*int32)(unsafe.Add(a, uint32(O))) = ap
	c5 = c4 + 4
	*(*int32)(unsafe.Add(a, uint32(c5))) = ap
	a4 = base.B2i32(f == 0)
	bS = c5
	goto an
ao:
	if a4 != 0 {
		da = O
		a8 = a4
		K = ao
		a9 = bS
		goto au
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ao)))
	fH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = T<<1 + 3
	a5 = fG
	a6 = fH >> 15
	a7 = e - -64
	goto ap
aq:
	c6 = 1
	m.StepsLeft = b - 1
	fJ = Fn6748(m, x, a6, a5, 60, c6, a7)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == c6 {
		i = d
		j = c
		k = O
		l = h
		n = z
		o = f
		p = a5
		q = a6
		r = a7
		s = F
		t = D
		u = G
		v = E
		w = 12
		goto a
	}
	aq = fJ
	goto ar
as:
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = bT
	*(*int32)(unsafe.Add(a, uint32(O))) = aq
	c7 = bT + 4
	*(*int32)(unsafe.Add(a, uint32(c7))) = aq
	c8 = c7
	c9 = bT
	goto at
av:
	ar = da
	goto aw
ax:
	db = fM
	goto ay
az:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(g == 13) != 0 {
		goto bk
	}
	bf = ar
bl:
	gw = m.G1
	if gw != 0 {
		goto bm
	}
	bg = T + 1
bn:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(g == 14) != 0 {
		goto bo
	}
bp:
	dj = bf
	dk = bg
	goto aA
bk:
	dc = 0
	fP = m.G1
	if fP == 2 {
		goto bq
	}
	ba = 25185799
	R = 35
	dd = dc
br:
	fX = m.G1
	if fX == 2 {
		goto bs
	}
	bb = dc
bt:
	f4 = m.G1
	if f4 == 0 {
		goto bu
	}
	I = dd
bv:
	f6 = m.G1
	if f6 == 0 {
		goto bw
	}
	bW = ba
bx:
	f7 = m.G1
	df = 0
	if base.B2i32(f7 == df)|base.B2i32(bb == df) != 0 {
		goto by
	}
bz:
	f9 = m.G1
	if f9 == 0 {
		goto bA
	}
	bc = bW
c:
	ga = m.G1
	if ga == 0 {
		goto bB
	}
	bd = bc
bC:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(bb == 1) != 0 {
		goto bD
	}
	bX = bd
bE:
	gg = m.G1
	if gg == 0 {
		goto bF
	}
	be = bX
	bY = R
bG:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(bb == 2) != 0 {
		goto bH
	}
	dh = be
bI:
	gk = m.G1
	if gk == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	gv = m.G1
	if gv == 1 {
		i = d
		j = c
		k = ar
		l = h
		n = z
		o = f
		p = a8
		q = K
		r = a9
		s = F
		t = D
		u = G
		v = E
		w = 13
		goto a
	}
	bf = di
	goto bl
bq:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 12
	fT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(bU)))
	fV = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	ba = fU
	R = fW
	dd = fV
	goto br
b:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = b1
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = I
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 12
	di = 0
	goto d
bs:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	bb = f3
	goto bt
bu:
	f5 = m.G0
	bV = f5 - 32
	m.G0 = bV
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = 1610612736
	I = bV
	goto bv
bw:
	if ba != 0 {
		bc = ba
		goto c
	}
	de = 25404212
	if R == 0 {
		bc = de
		goto c
	}
	bW = de
	goto bx
by:
	m.StepsLeft = b - 1
	Fn5084(m, 25298958, 755, 25209286, 25342402)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		bZ = bW
		b0 = R
		b1 = 0
		goto b
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bc
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = R
	gb = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = gb
	gc = 0
	*(*uint16)(unsafe.Add(a, uint32(I)+30)) = uint16(gc)
	bd = I + 4
	goto bC
bD:
	m.StepsLeft = b - 1
	ge = Fn9489(m, bd)
	a = m.M
	b = m.StepsLeft
	dg = 1
	gf = m.G1
	if gf == dg {
		bZ = bd
		b0 = R
		b1 = dg
		goto b
	}
	bX = ge
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = bX
	be = I + 4
	bY = I + 30
	goto bG
bH:
	m.StepsLeft = b - 1
	gi = Fn9463(m, 28507952, be, bY)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		bZ = be
		b0 = bY
		b1 = 2
		goto b
	}
	dh = gi
	goto bI
bJ:
	m.G0 = I + 32
	di = dh
	goto d
bm:
	bg = z
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn6977(m, x, d, c, bf, bg)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		i = d
		j = c
		k = bf
		l = h
		n = bg
		o = f
		p = a8
		q = K
		r = a9
		s = F
		t = D
		u = G
		v = E
		w = 14
		goto a
	}
	goto bp
aB:
	gA = *(*int32)(unsafe.Add(a, uint32(c)))
	dl = c + 20
	gB = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = h
	bh = gA >> 15
	bi = e + 48
	bj = gB
	bk = dl
	goto aC
aD:
	dm = 15
	dn = 1
	m.StepsLeft = b - 1
	gD = Fn6748(m, x, bh, bj, dm, dn, bi)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == dn {
		i = d
		j = c
		k = bh
		l = h
		n = bi
		o = f
		p = bj
		q = K
		r = bk
		s = F
		t = D
		u = G
		v = E
		w = dm
		goto a
	}
	as = gD
	goto aE
aF:
	b3 = d + 12
	do = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(as+8))) = do
	*(*int32)(unsafe.Add(a, uint32(b3))) = as
	dp = do + 4
	*(*int32)(unsafe.Add(a, uint32(dp))) = as
	dq = h + 28
	gG = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = gG + 1
	gH = *(*int32)(unsafe.Add(a, uint32(bk)))
	gI = *(*int32)(unsafe.Add(a, _consts[30]))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = b3
	at = gJ >> 15
	bl = dp
	au = gI
	P = gH
	goto aG
aH:
	dr = gK
	goto aI
aJ:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(g == 16) != 0 {
		goto bK
	}
	b4 = au
bL:
	gO = m.G1
	if gO == 0 {
		goto bM
	}
bN:
	bm = b4
	goto aK
bK:
	m.StepsLeft = b - 1
	gM = Fn9958(m, 25185823, 11)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		i = d
		j = c
		k = Y
		l = at
		n = bl
		o = f
		p = au
		q = K
		r = P
		s = F
		t = D
		u = G
		v = E
		w = 16
		goto a
	}
	b4 = gM
	goto bL
bM:
	*(*int32)(unsafe.Add(a, _consts[30])) = b4
	goto bN
aL:
	b5 = 1
	ds = 0
	m.StepsLeft = b - 1
	gQ = Fn6812(m, x, at, P, bm, b5, ds, b5, ds)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == b5 {
		i = d
		j = c
		k = Y
		l = at
		n = bl
		o = f
		p = bm
		q = K
		r = P
		s = F
		t = D
		u = G
		v = E
		w = 17
		goto a
	}
	Z = gQ
	goto aM
aN:
	dt = Z + 8
	b6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = b6
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	*(*int32)(unsafe.Add(a, uint32(b6+4))) = Z
	bn = base.B2i32(f == 0)
	b7 = b6
	b8 = dt
	goto aO
aP:
	if bn != 0 {
		dB = bn
		dC = b7
		dD = b8
		cc = f
		cd = Z
		goto aV
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c+20)))
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	dv = 1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = T<<(uint(dv)%32) | dv
	bo = gU
	bp = du >> 15
	bq = e + 32
	b9 = du
	goto aQ
aR:
	dw = 1
	m.StepsLeft = b - 1
	gW = Fn6748(m, x, bp, bo, 60, dw, bq)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == dw {
		i = d
		j = c
		k = bo
		l = bp
		n = bq
		o = f
		p = b9
		q = K
		r = P
		s = F
		t = D
		u = G
		v = E
		w = 18
		goto a
	}
	av = gW
	goto aS
aT:
	ca = d + 12
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(av+8))) = cb
	*(*int32)(unsafe.Add(a, uint32(ca))) = av
	dx = cb + 4
	*(*int32)(unsafe.Add(a, uint32(dx))) = av
	dy = dx
	dz = cb
	dA = ca
	goto aU
aW:
	dE = c + 20
	g0 = *(*int32)(unsafe.Add(a, uint32(dE)))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = dE
	br = g1 >> 15
	bs = g0
	goto aX
aY:
	dF = 0
	m.StepsLeft = b - 1
	g3 = Fn6745(m, x, br, bs, 18, dF, dF)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		i = d
		j = c
		k = aa
		l = br
		n = bs
		o = cc
		p = cd
		q = K
		r = P
		s = F
		t = D
		u = G
		v = E
		w = 19
		goto a
	}
	aw = g3
	goto aZ
a0:
	ce = d + 12
	dG = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = dG
	*(*int32)(unsafe.Add(a, uint32(ce))) = aw
	*(*int32)(unsafe.Add(a, uint32(dG+4))) = aw
	g6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	dI = 15
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dI
	S = ce
	bt = dH >> (uint(dI) % 32)
	bu = e + 16
	cf = dH
	bv = g6
	goto a1
a2:
	dJ = 1
	m.StepsLeft = b - 1
	g8 = Fn6748(m, x, bt, bv, 66, dJ, bu)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == dJ {
		i = S
		j = c
		k = aa
		l = bt
		n = bu
		o = cf
		p = bv
		q = K
		r = P
		s = F
		t = D
		u = G
		v = E
		w = 20
		goto a
	}
	ax = g8
	goto a3
a4:
	cg = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(ax+8))) = cg
	*(*int32)(unsafe.Add(a, uint32(S))) = ax
	*(*int32)(unsafe.Add(a, uint32(cg+4))) = ax
	hb = *(*int32)(unsafe.Add(a, uint32(c)))
	hc = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	bw = hb >> 15
	ch = hc
	dK = cg
	goto a5
a6:
	dL = 1
	m.StepsLeft = b - 1
	he = Fn6748(m, x, bw, ch, 15, dL, e)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == dL {
		i = S
		j = bw
		k = ch
		l = bt
		n = bu
		o = dK
		p = ax
		q = K
		r = P
		s = F
		t = D
		u = G
		v = E
		w = 21
		goto a
	}
	ay = he
	goto a7
a8:
	dM = 8
	dN = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(ay+dM))) = dN
	dO = 4
	*(*int32)(unsafe.Add(a, uint32(dN+dO))) = ay
	*(*int32)(unsafe.Add(a, uint32(S))) = Q
	*(*int32)(unsafe.Add(a, uint32(Q+dM))) = ay
	dP = az + 28
	hh = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = hh + 1
	*(*int32)(unsafe.Add(a, uint32(ay+dO))) = Q
	m.G0 = e + 208
	goto a9
}
func Fn7048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, dw, dx, dy, dz, dA, r, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, o, d, X, A, s, R, I int32
	var av, t, Y, S, ca, cb, cc, cd, ce, cf, cg, dT, dU, dV, dW, dX int32
	var dY, dZ, e, d0, d1, aw, D, ch, w, ax, Z, B, ci, d2, a8, a9 int32
	var d3, cj, ay, aa, ba, bb, ck, cl, bc, d4, cm, bd, az, be, d5, bf int32
	var cn, d6, bg, aA, d7, co, aB, bh, aC, aD, d8, aE, bi, cp, d9, cq int32
	var cr, ab, ac, ad, ea, bj, aF, aG, p, q, c, bk, eb, cs, ct, cu int32
	var aH, E, T, ec, cv, cw, ed, ee, ae, ef, bl, cx, aI, u, eg, bm int32
	var eh, ei, af, ej, cy, cz, ek, aJ, el, cA, em, en, ag, eo, bn, aK int32
	var bo, ep, cB, eq, er, ah, es, cC, bp, et, cD, bq, br, eu, cE, ev int32
	var ew, U, ex, bs, aL, ai, ey, cF, ez, eA, J, eB, cG, aM, eC, cH int32
	var eD, eE, bt, eF, bu, bv, cI, bw, eG, aN, eH, cJ, eI, eJ, cK, eK int32
	var cL, cM, K, cN, bx, eL, cO, by, cP, cQ, bz, eM, cR, L, bA, x int32
	var eN, cS, eO, eP, aj, eQ, bB, cT, eR, bC, ak, aO, eS, cU, eT, eU int32
	var eV, bD, eW, al, eX, eY, bE, aP, bF, eZ, cV, e0, e1, V, e2, bG int32
	var bH, cW, bI, z, bJ, e3, cX, cY, e4, e5, N, e6, bK, aQ, aR, e7 int32
	var aS, e8, cZ, e9, fa, am, fb, bL, c0, c1, c2, c3, an, ao, fc, fd int32
	var ap, c4, fe, c5, ff, fg, fh, fi, fj, bM, fk, fl, fm, aT, O, c6 int32
	var fn, fo, fp, fq, fr, fs, ft, aU, fu, fv, bN, y, fw, c7, bO, fx int32
	var c8, fy, fz, aV, fA, fB, fC, aW, fD, fE, c9, fF, bP, fG, aX, bQ int32
	var fH, fI, fJ, da, fK, bR, bS, bT, fL, fM, fN, fO, fP, fQ, bU, fR int32
	var fS, fT, db, fU, aY, fV, aZ, fW, fX, F, G, fY, a0, fZ, dc, dd int32
	var f0, f1, aq, f2, bV, bW, de, f3, df, f4, a1, ar, H, a2, f5, dg int32
	var f6, f7, f8, bX, f9, a3, ga, bY, dh, gb, gc, P, gd, bZ, a4, a5 int32
	var ge, di, a6, gf, dj, gg, gh, as, gi, b0, b1, dk, dl, dm, dn, b2 int32
	var b3, b4, b5, gj, do, gk, gl, W, gm, b6, b7, a7, Q, b8, gn, dp int32
	var gp, gq, at, gr, b9, dq, gs, dr, gt, gu, au, gv, ds, dt, du, dv int32
	var gw, f, g, h, i, j, k, l, n, gx, gy, gz, gA, gB, gC, v int32
	var gD, gE, gF int32
	_ = d8
	C = 0
	dw = m.G1
	if dw == 2 {
		goto g
	}
	o = l0
	d = l1
	X = l2
	A = l3
	s = l4
	R = l5
	I = l6
	av = l7
	t = l8
	Y = l9
	S = l10
	ca = C
	cb = C
	cc = C
	cd = C
	ce = C
	cf = C
	cg = C
h:
	dT = m.G1
	if dT == 2 {
		goto i
	}
	e = C
j:
	d0 = m.G1
	if d0 == 0 {
		goto k
	}
	bj = ca
	aF = cb
	aG = cc
	p = cd
	q = ce
	c = cf
	bk = cg
l:
	eb = m.G1
	if eb == 0 {
		goto m
	}
	aH = bj
	E = aG
	T = bk
n:
	ec = m.G1
	cv = 0
	if base.B2i32(ec == cv)|base.B2i32(e == cv) != 0 {
		goto o
	}
	ae = aH
p:
	ef = m.G1
	if ef == 0 {
		goto q
	}
	aI = ae
	u = aF
r:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	af = aI
t:
	ej = m.G1
	if ej == 0 {
		goto u
	}
	aJ = af
v:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	ag = aJ
x:
	eo = m.G1
	if eo == 0 {
		goto y
	}
	aK = ag
	bo = T
z:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
	ah = aK
B:
	es = m.G1
	if es == 0 {
		goto C
	}
	bq = ah
	br = bo
D:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
	U = bq
F:
	ex = m.G1
	if ex == 0 {
		goto G
	}
	aL = E
	ai = br
H:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
	J = U
J:
	eB = m.G1
	if eB == 0 {
		goto K
	}
	aM = aL
L:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 6) != 0 {
		goto M
	}
	bt = u
N:
	eF = m.G1
	if eF == 0 {
		cM = J
		K = bt
		cN = ai
		bx = I
		goto O
	}
	bu = J
	bv = bt
	cI = aM
	bw = ai
P:
	eG = m.G1
	if eG == 0 {
		goto Q
	}
	aN = cI
R:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(e == 7) != 0 {
		goto S
	}
	cK = bv
T:
	eK = m.G1
	if eK != 0 {
		goto U
	}
	cL = s
V:
	cM = bu
	K = cK
	cN = bw
	bx = cL
O:
	eL = m.G1
	if eL == 0 {
		goto W
	}
	L = cM
	bA = bx
	x = cN
X:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 8) != 0 {
		goto Y
	}
	aj = K
Z:
	eQ = m.G1
	if eQ == 0 {
		goto aa
	}
	bC = s
	ak = aj
	aO = bA
ab:
	eS = m.G1
	if ak != 0 {
		goto ac
	}
	cU = 1
ad:
	if cU != 0 {
		goto ae
	}
	al = ak
af:
	eX = m.G1
	if eX == 0 {
		goto ag
	}
	aP = bC
	bF = al
ah:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(e == 10) != 0 {
		goto ai
	}
	V = L
aj:
	e2 = m.G1
	if e2 == 0 {
		goto ak
	}
	bI = aP
	z = bF
	bJ = aO
al:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(e == 11) != 0 {
		goto am
	}
	N = V
an:
	e6 = m.G1
	if e6 == 0 {
		goto ao
	}
	aQ = bI
	aR = bJ
ap:
	e7 = m.G1
	if e7 == 0 {
		goto aq
	}
	aS = aQ
ar:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 12) != 0 {
		goto as
	}
	am = N
at:
	fb = m.G1
	if fb == 0 {
		goto au
	}
	c1 = aS
	c2 = aR
av:
	c3 = c1
	an = am
	ao = c2
aw:
	fc = m.G1
	fd = m.G1
	if fd != 0 {
		goto ax
	}
	ap = base.B2i32(t == 0)
ay:
	if ap != 0 {
		goto az
	}
	c4 = 1
aA:
	if c4 != 0 {
		goto aB
	}
	F = ap
	G = t
aC:
	fY = m.G1
	if fY == 0 {
		goto aD
	}
	a0 = d
aE:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(e == 15) != 0 {
		goto aF
	}
	aq = an
aG:
	f2 = m.G1
	if f2 == 0 {
		goto aH
	}
	a1 = a0
	ar = aq
	H = z
	a2 = ao
aI:
	f5 = m.G1
	if ar != 0 {
		goto aJ
	}
	dg = 1
aK:
	if dg != 0 {
		goto aL
	}
	a3 = ar
aM:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(e == 17) != 0 {
		goto aN
	}
	P = a3
aO:
	gd = m.G1
	if gd == 0 {
		goto aP
	}
	a4 = a1
	a5 = a2
aQ:
	ge = m.G1
	if ge == 0 {
		goto aR
	}
	a6 = a4
aS:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(e == 18) != 0 {
		goto aT
	}
	as = H
aU:
	gi = m.G1
	if gi == 0 {
		goto aV
	}
	dl = a6
	dm = P
	dn = a5
aW:
	b2 = dl
	b3 = dm
	b4 = as
	b5 = dn
aX:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(e == 19) != 0 {
		goto aY
	}
	W = b3
aZ:
	gm = m.G1
	if gm == 0 {
		goto a0
	}
	a7 = b2
	Q = b4
	b8 = b5
a1:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(e == 20) != 0 {
		goto a2
	}
	at = W
a3:
	gr = m.G1
	if gr == 0 {
		goto a4
	}
	dq = b8
a5:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(e == 21) != 0 {
		goto a6
	}
	au = p
a7:
	gv = m.G1
	if gv == 0 {
		goto a8
	}
a9:
	m.StepsLeft = b
	return
g:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 72
	dA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	dC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(r)+20))
	dG = *(*int32)(unsafe.Add(a, uint32(r)+24))
	dH = *(*int32)(unsafe.Add(a, uint32(r)+28))
	dI = *(*int32)(unsafe.Add(a, uint32(r)+32))
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+36))
	dK = *(*int32)(unsafe.Add(a, uint32(r)+40))
	dL = *(*int32)(unsafe.Add(a, uint32(r)+44))
	dM = *(*int32)(unsafe.Add(a, uint32(r)+48))
	dN = *(*int32)(unsafe.Add(a, uint32(r)+52))
	dO = *(*int32)(unsafe.Add(a, uint32(r)+56))
	dP = *(*int32)(unsafe.Add(a, uint32(r)+60))
	dQ = *(*int32)(unsafe.Add(a, uint32(r)+64))
	dR = *(*int32)(unsafe.Add(a, uint32(r)+68))
	dS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	o = dB
	d = dS
	X = dC
	A = dD
	s = dE
	R = dF
	I = dG
	av = dH
	t = dI
	Y = dJ
	S = dK
	ca = dL
	cb = dM
	cc = dN
	cd = dO
	ce = dP
	cf = dQ
	cg = dR
	goto h
a:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = n
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = av
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+68)) = l
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 72
	m.StepsLeft = b
	return
i:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	e = dZ
	goto j
k:
	d1 = m.G0
	aw = d1 - 208
	m.G0 = aw
	D = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	ch = 8
	w = *(*int32)(unsafe.Add(a, uint32(X+ch)))
	ax = *(*int32)(unsafe.Add(a, uint32(d+60)))
	Z = *(*int32)(unsafe.Add(a, uint32(ax+ch)))
	B = *(*int32)(unsafe.Add(a, uint32(d+112)))
	ci = Z + B<<2
	d2 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if uint32(d2) <= uint32(w) {
		goto ba
	}
	cm = B - 8
	if uint32(B) < uint32(cm) {
		goto bb
	}
	bd = cm
bc:
	az = B
	be = ci - 4
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = base.B2i32(uint32(az) <= uint32(bd))
	if uint32(az) <= uint32(bd) {
		bg = d5
		goto c
	}
	bf = az - 1
	cn = *(*int32)(unsafe.Add(a, uint32(be)))
	d6 = base.B2i32(uint32(w) < uint32(cn))
	if uint32(w) < uint32(cn) {
		az = bf
		be = be - 4
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(d+112))) = bf
	ab = w
	ac = d6
	ad = bf + D
b:
	ea = *(*int32)(unsafe.Add(a, uint32(X+4)))
	bj = ab
	aF = ac
	aG = base.B2i32(Y == 0)
	p = ad
	q = ea
	c = aw
	bk = D
	goto l
c:
	aA = aw + 200
	d7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	co = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	aB = 0
	bh = d7 - 1
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(uint32(bh-aB)>>1) + aB
	aD = *(*int32)(unsafe.Add(a, uint32(co+aC<<2)))
	if w == aD {
		goto bf
	}
	d8 = base.B2i32(uint32(aD) < uint32(w))
	if uint32(aD) < uint32(w) {
		goto bg
	}
	aE = aB
bh:
	if uint32(aD) < uint32(w) {
		goto bi
	}
	bi = aC - 1
bj:
	if uint32(aE) <= uint32(bi) {
		aB = aE
		bh = bi
		goto be
	}
	cp = aE - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cp + D
	d9 = *(*int32)(unsafe.Add(a, uint32(co+cp<<2)))
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = w - d9
bk:
	cq = *(*int32)(unsafe.Add(a, uint32(aw)+200))
	cr = cq - D
	*(*int32)(unsafe.Add(a, uint32(d+112))) = cr
	ab = cr
	ac = bg
	ad = cq
	goto b
ba:
	a8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	a9 = B + 1
	if uint32(a9) < uint32(a8) {
		goto bl
	}
bm:
	ab = w
	ac = Z
	ad = B + D
	goto b
bn:
	cj = B + 9
	if uint32(cj) < uint32(a8) {
		goto bo
	}
	ay = a8
bp:
	if uint32(ay) <= uint32(a9) {
		bg = Z
		goto c
	}
	aa = B
	ba = B<<2 + Z + 4
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(w) < uint32(bb) {
		goto br
	}
	ck = base.B2i32(w != bb)
	if ck == 0 {
		goto bs
	}
	bc = aa + 1
	d4 = base.B2i32(bc != ay-1)
	if bc != ay-1 {
		aa = bc
		ba = ba + 4
		goto bq
	}
	bg = d4
	goto c
bl:
	d3 = *(*int32)(unsafe.Add(a, uint32(a9<<2+Z)))
	if uint32(d3) <= uint32(w) {
		goto bn
	}
	goto bm
bo:
	ay = cj
	goto bp
br:
	*(*int32)(unsafe.Add(a, uint32(d+112))) = aa
	ab = w
	ac = bb
	ad = aa + D
	goto b
bs:
	cl = aa + 1
	*(*int32)(unsafe.Add(a, uint32(d+112))) = cl
	ab = w
	ac = ck
	ad = cl + D
	goto b
bb:
	bd = 0
	goto bc
bf:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = D + aC
	goto bk
bg:
	aE = aC + 1
	goto bh
bi:
	bi = bh
	goto bj
m:
	if aG != 0 {
		bu = bj
		bv = aF
		cI = aG
		bw = bk
		goto P
	}
	cs = 1
	ct = S << (uint(cs) % 32)
	cu = ct | cs
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = cu
	aH = c + 176
	E = ct
	T = cu
	goto n
o:
	cw = 1
	m.StepsLeft = b - 1
	ed = Fn6748(m, o, p, q, 59, cw, aH)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == cw {
		f = d
		g = s
		h = t
		i = aH
		j = aF
		k = E
		l = T
		n = 0
		goto a
	}
	ae = ed
	goto p
q:
	bl = A + 12
	cx = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = cx
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae
	*(*int32)(unsafe.Add(a, uint32(cx+4))) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = s
	aI = c + 160
	u = bl
	goto r
s:
	bm = 1
	m.StepsLeft = b - 1
	eh = Fn6748(m, o, p, q, 82, bm, aI)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == bm {
		f = d
		g = s
		h = t
		i = aI
		j = u
		k = E
		l = T
		n = bm
		goto a
	}
	af = eh
	goto t
u:
	cy = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(af+8))) = cy
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	*(*int32)(unsafe.Add(a, uint32(cy+4))) = af
	cz = s + 28
	ek = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ek + 1
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = T
	aJ = c + 144
	goto v
w:
	cA = 1
	m.StepsLeft = b - 1
	em = Fn6748(m, o, p, q, 59, cA, aJ)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == cA {
		f = d
		g = s
		h = t
		i = aJ
		j = u
		k = E
		l = T
		n = 2
		goto a
	}
	ag = em
	goto x
y:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = bn
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	*(*int32)(unsafe.Add(a, uint32(bn+4))) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = R
	aK = c + 128
	bo = bn
	goto z
A:
	cB = 1
	m.StepsLeft = b - 1
	eq = Fn6748(m, o, p, q, 15, cB, aK)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == cB {
		f = d
		g = s
		h = t
		i = aK
		j = u
		k = E
		l = bo
		n = 3
		goto a
	}
	ah = eq
	goto B
C:
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(ah+8))) = cC
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	*(*int32)(unsafe.Add(a, uint32(cC+4))) = ah
	bp = R + 28
	et = *(*int32)(unsafe.Add(a, uint32(bp)))
	cD = et + 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = cD
	bq = bp
	br = cD
	goto D
E:
	cE = 0
	m.StepsLeft = b - 1
	ev = Fn6745(m, o, p, q, 9, cE, cE)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		f = d
		g = s
		h = t
		i = bq
		j = u
		k = E
		l = br
		n = 4
		goto a
	}
	U = ev
	goto F
G:
	bs = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(U+8))) = bs
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	*(*int32)(unsafe.Add(a, uint32(bs+4))) = U
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = E - 1
	aL = c + 112
	ai = bs
	goto H
I:
	cF = 1
	m.StepsLeft = b - 1
	ez = Fn6748(m, o, p, q, 59, cF, aL)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == cF {
		f = d
		g = s
		h = t
		i = U
		j = u
		k = aL
		l = ai
		n = 5
		goto a
	}
	J = ez
	goto J
K:
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = cG
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	*(*int32)(unsafe.Add(a, uint32(cG+4))) = J
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = I
	aM = c + 96
	goto L
M:
	cH = 1
	m.StepsLeft = b - 1
	eD = Fn6748(m, o, p, q, 23, cH, aM)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == cH {
		f = d
		g = s
		h = t
		i = J
		j = u
		k = aM
		l = ai
		n = 6
		goto a
	}
	bt = eD
	goto N
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = s
	aN = c + 192
	goto R
S:
	cJ = 1
	m.StepsLeft = b - 1
	eI = Fn6748(m, o, p, q, 23, cJ, aN)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == cJ {
		f = d
		g = s
		h = t
		i = bu
		j = bv
		k = aN
		l = bw
		n = 7
		goto a
	}
	cK = eI
	goto T
U:
	cL = aN
	goto V
W:
	cO = 8
	by = A + 12
	cP = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(K+cO))) = cP
	cQ = 4
	*(*int32)(unsafe.Add(a, uint32(cP+cQ))) = K
	*(*int32)(unsafe.Add(a, uint32(by))) = s
	*(*int32)(unsafe.Add(a, uint32(s+cO))) = K
	bz = bx + 28
	eM = *(*int32)(unsafe.Add(a, uint32(bz)))
	cR = eM + 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = cR
	*(*int32)(unsafe.Add(a, uint32(K+cQ))) = s
	L = by
	bA = bz
	x = cR
	goto X
Y:
	cS = 0
	m.StepsLeft = b - 1
	eO = Fn6745(m, o, p, q, 18, cS, cS)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		f = d
		g = s
		h = t
		i = L
		j = K
		k = bA
		l = x
		n = 8
		goto a
	}
	aj = eO
	goto Z
aa:
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = bB
	*(*int32)(unsafe.Add(a, uint32(L))) = aj
	cT = bB + 4
	*(*int32)(unsafe.Add(a, uint32(cT))) = aj
	eR = *(*int32)(unsafe.Add(a, _consts[31]))
	bC = cT
	ak = eR
	aO = bB
	goto ab
ac:
	cU = eS
	goto ad
ae:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 9) != 0 {
		goto bt
	}
	bD = ak
bu:
	eW = m.G1
	if eW == 0 {
		goto bv
	}
bw:
	al = bD
	goto af
bt:
	m.StepsLeft = b - 1
	eU = Fn9958(m, 25185823, 11)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		f = d
		g = bC
		h = t
		i = L
		j = ak
		k = aO
		l = x
		n = 9
		goto a
	}
	bD = eU
	goto bu
bv:
	*(*int32)(unsafe.Add(a, _consts[31])) = bD
	goto bw
ag:
	if al&1 != 0 {
		goto bx
	}
	m.StepsLeft = b - 1
	eY = Fn9966(m, al)
	a = m.M
	b = m.StepsLeft
	bE = eY
by:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bE
	aP = c + 80
	bF = bE
	goto ah
bx:
	bE = al<<8 | 14
	goto by
ai:
	cV = 1
	m.StepsLeft = b - 1
	e0 = Fn6748(m, o, p, q, 7, cV, aP)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == cV {
		f = d
		g = aP
		h = t
		i = L
		j = bF
		k = aO
		l = x
		n = 10
		goto a
	}
	V = e0
	goto aj
ak:
	bG = A + 12
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(V+8))) = bH
	*(*int32)(unsafe.Add(a, uint32(bG))) = V
	cW = bH + 4
	*(*int32)(unsafe.Add(a, uint32(cW))) = V
	bI = cW
	z = bG
	bJ = bH
	goto al
am:
	cX = 0
	cY = 1
	m.StepsLeft = b - 1
	e4 = Fn6812(m, o, p, q, 157, 3, cX, cY, cX)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == cY {
		f = d
		g = bI
		h = t
		i = V
		j = z
		k = bJ
		l = x
		n = 11
		goto a
	}
	N = e4
	goto an
ao:
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = bK
	*(*int32)(unsafe.Add(a, uint32(z))) = N
	*(*int32)(unsafe.Add(a, uint32(bK+4))) = N
	aQ = base.B2i32(Y == 0)
	aR = bK
	goto ap
aq:
	if aQ != 0 {
		c3 = aQ
		an = N
		ao = aR
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = S<<1 + 3
	aS = c - -64
	goto ar
as:
	cZ = 1
	m.StepsLeft = b - 1
	e9 = Fn6748(m, o, p, q, 60, cZ, aS)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == cZ {
		f = d
		g = aS
		h = t
		i = N
		j = z
		k = aR
		l = x
		n = 12
		goto a
	}
	am = e9
	goto at
au:
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(am+8))) = bL
	*(*int32)(unsafe.Add(a, uint32(z))) = am
	c0 = bL + 4
	*(*int32)(unsafe.Add(a, uint32(c0))) = am
	c1 = c0
	c2 = bL
	goto av
ax:
	ap = c3
	goto ay
az:
	c4 = fc
	goto aA
aB:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(e == 13) != 0 {
		goto bz
	}
	aY = ap
bA:
	fV = m.G1
	if fV != 0 {
		goto bB
	}
	aZ = S + 1
bC:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(e == 14) != 0 {
		goto bD
	}
bE:
	F = aY
	G = aZ
	goto aC
bz:
	c5 = 0
	ff = m.G1
	if ff == 2 {
		goto bF
	}
	aT = 25185799
	O = 35
	c6 = c5
bG:
	fn = m.G1
	if fn == 2 {
		goto bH
	}
	aU = c5
bI:
	fu = m.G1
	if fu == 0 {
		goto bJ
	}
	y = c6
bK:
	fw = m.G1
	if fw == 0 {
		goto bL
	}
	bO = aT
bM:
	fx = m.G1
	c8 = 0
	if base.B2i32(fx == c8)|base.B2i32(aU == c8) != 0 {
		goto bN
	}
bO:
	fz = m.G1
	if fz == 0 {
		goto bP
	}
	aV = bO
e:
	fA = m.G1
	if fA == 0 {
		goto bQ
	}
	aW = aV
bR:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(aU == 1) != 0 {
		goto bS
	}
	bP = aW
bT:
	fG = m.G1
	if fG == 0 {
		goto bU
	}
	aX = bP
	bQ = O
bV:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(aU == 2) != 0 {
		goto bW
	}
	da = aX
bX:
	fK = m.G1
	if fK == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fU = m.G1
	if fU == 1 {
		f = d
		g = ap
		h = t
		i = an
		j = z
		k = ao
		l = x
		n = 13
		goto a
	}
	aY = db
	goto bA
bF:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 12
	fj = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(bM)))
	fl = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	aT = fk
	O = fm
	c6 = fl
	goto bG
d:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = bT
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bR
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = y
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 12
	db = 0
	goto f
bH:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	aU = ft
	goto bI
bJ:
	fv = m.G0
	bN = fv - 32
	m.G0 = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = 1610612736
	y = bN
	goto bK
bL:
	if aT != 0 {
		aV = aT
		goto e
	}
	c7 = 25404212
	if O == 0 {
		aV = c7
		goto e
	}
	bO = c7
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn5084(m, 25298958, 755, 25209286, 25342402)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		bR = bO
		bS = O
		bT = 0
		goto d
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = O
	fB = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = fB
	fC = 0
	*(*uint16)(unsafe.Add(a, uint32(y)+30)) = uint16(fC)
	aW = y + 4
	goto bR
bS:
	m.StepsLeft = b - 1
	fE = Fn9489(m, aW)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	fF = m.G1
	if fF == c9 {
		bR = aW
		bS = O
		bT = c9
		goto d
	}
	bP = fE
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = bP
	aX = y + 4
	bQ = y + 30
	goto bV
bW:
	m.StepsLeft = b - 1
	fI = Fn9463(m, 28507952, aX, bQ)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		bR = aX
		bS = bQ
		bT = 2
		goto d
	}
	da = fI
	goto bX
bY:
	m.G0 = y + 32
	db = da
	goto f
bB:
	aZ = t
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn7052(m, o, d, X, A, aY, aZ)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		f = d
		g = aY
		h = aZ
		i = an
		j = z
		k = ao
		l = x
		n = 14
		goto a
	}
	goto bE
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = R
	a0 = c + 48
	goto aE
aF:
	dc = 15
	dd = 1
	m.StepsLeft = b - 1
	f0 = Fn6748(m, o, p, q, dc, dd, a0)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == dd {
		f = a0
		g = F
		h = G
		i = an
		j = z
		k = ao
		l = x
		n = dc
		goto a
	}
	aq = f0
	goto aG
aH:
	bV = A + 12
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = bW
	*(*int32)(unsafe.Add(a, uint32(bV))) = aq
	*(*int32)(unsafe.Add(a, uint32(bW+4))) = aq
	de = R + 28
	f3 = *(*int32)(unsafe.Add(a, uint32(de)))
	df = f3 + 1
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	f4 = *(*int32)(unsafe.Add(a, _consts[32]))
	a1 = df
	ar = f4
	H = bV
	a2 = bW
	goto aI
aJ:
	dg = f5
	goto aK
aL:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(e == 16) != 0 {
		goto bZ
	}
	bX = ar
b0:
	f9 = m.G1
	if f9 == 0 {
		goto b1
	}
b2:
	a3 = bX
	goto aM
bZ:
	m.StepsLeft = b - 1
	f7 = Fn9958(m, 25185823, 11)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		f = a1
		g = F
		h = G
		i = ar
		j = H
		k = a2
		l = x
		n = 16
		goto a
	}
	bX = f7
	goto b0
b1:
	*(*int32)(unsafe.Add(a, _consts[32])) = bX
	goto b2
aN:
	bY = 1
	dh = 0
	m.StepsLeft = b - 1
	gb = Fn6812(m, o, p, q, a3, bY, dh, bY, dh)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == bY {
		f = a1
		g = F
		h = G
		i = a3
		j = H
		k = a2
		l = x
		n = 17
		goto a
	}
	P = gb
	goto aO
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(P+8))) = bZ
	*(*int32)(unsafe.Add(a, uint32(H))) = P
	*(*int32)(unsafe.Add(a, uint32(bZ+4))) = P
	a4 = base.B2i32(Y == 0)
	a5 = bZ
	goto aQ
aR:
	if a4 != 0 {
		b2 = a4
		b3 = P
		b4 = H
		b5 = a5
		goto aX
	}
	di = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = S<<(uint(di)%32) | di
	a6 = c + 32
	goto aS
aT:
	dj = 1
	m.StepsLeft = b - 1
	gg = Fn6748(m, o, p, q, 60, dj, a6)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == dj {
		f = a6
		g = F
		h = G
		i = P
		j = H
		k = a5
		l = x
		n = 18
		goto a
	}
	as = gg
	goto aU
aV:
	b0 = A + 12
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(as+8))) = b1
	*(*int32)(unsafe.Add(a, uint32(b0))) = as
	dk = b1 + 4
	*(*int32)(unsafe.Add(a, uint32(dk))) = as
	dl = dk
	dm = b0
	dn = b1
	goto aW
aY:
	do = 0
	m.StepsLeft = b - 1
	gk = Fn6745(m, o, p, q, 18, do, do)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		f = b2
		g = F
		h = G
		i = b3
		j = b4
		k = b5
		l = x
		n = 19
		goto a
	}
	W = gk
	goto aZ
a0:
	b6 = A + 12
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(W+8))) = b7
	*(*int32)(unsafe.Add(a, uint32(b6))) = W
	*(*int32)(unsafe.Add(a, uint32(b7+4))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 15
	a7 = c + 16
	Q = b6
	b8 = b7
	goto a1
a2:
	dp = 1
	m.StepsLeft = b - 1
	gp = Fn6748(m, o, p, q, 66, dp, a7)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == dp {
		f = a7
		g = F
		h = G
		i = W
		j = Q
		k = b8
		l = x
		n = 20
		goto a
	}
	at = gp
	goto a3
a4:
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(at+8))) = b9
	*(*int32)(unsafe.Add(a, uint32(Q))) = at
	*(*int32)(unsafe.Add(a, uint32(b9+4))) = at
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	dq = b9
	goto a5
a6:
	dr = 1
	m.StepsLeft = b - 1
	gt = Fn6748(m, o, p, q, 15, dr, c)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == dr {
		f = a7
		g = F
		h = G
		i = at
		j = Q
		k = dq
		l = x
		n = 21
		goto a
	}
	au = gt
	goto a7
a8:
	ds = 8
	dt = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(au+ds))) = dt
	du = 4
	*(*int32)(unsafe.Add(a, uint32(dt+du))) = au
	*(*int32)(unsafe.Add(a, uint32(Q))) = I
	*(*int32)(unsafe.Add(a, uint32(I+ds))) = au
	dv = av + 28
	gw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = gw + 1
	*(*int32)(unsafe.Add(a, uint32(au+du))) = I
	m.G0 = c + 208
	goto a9
}
func Fn7793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, gm, gn, gp, gq, gr, E, gs, gt, gu, gv, gw, gx, gy, gz, h int32
	var f, e, v, i, dQ, cp, dR, gA, gB, gC, gD, gE, gF, gG, g, gH int32
	var dS, cq, a6, gI, dT, cr, ai, gJ, gK, dU, cs, dV, c, dW, aj, ak int32
	var gL, O, dX, gM, dY, dZ, ct, gN, gO, d0, a7, gP, gQ, a8, a9, gR int32
	var d1, ba, gS, gT, gU, gV, gW, al, gX, gY, gZ, g0, g1, bb, bc, bd int32
	var am, d2, g2, g3, g4, g5, g6, g7, g8, cu, g9, ha, d3, hb, hc, P int32
	var d4, hd, he, d5, d6, hf, hg, cv, hh, hi, hj, cw, cx, cy, hk, cz int32
	var hl, hm, hn, d7, d8, d9, ea, eb, ho, hp, hq, hr, hs, ht, an, hu int32
	var hv, hw, hx, hy, ec, ed, ee, d, ao, hz, t, hA, ef, hB, be, bf int32
	var hC, hD, eg, hE, cA, hF, ap, eh, aq, hG, ar, hH, hI, bg, bh, hJ int32
	var bi, hK, hL, hM, hN, hO, as, hP, hQ, hR, hS, hT, bj, bk, bl, at int32
	var ei, hU, hV, hW, hX, hY, hZ, h0, cB, h1, h2, ej, h3, h4, Q, ek int32
	var h5, h6, el, em, h7, h8, cC, h9, ia, ib, cD, cE, cF, ic, cG, id int32
	var ie, ig, en, eo, ep, eq, er, ih, ii, ij, ik, il, im, au, in, io int32
	var ip, iq, ir, cH, es, is, it, bm, bn, iu, bo, iv, iw, ix, iy, iz int32
	var av, iA, iB, iC, iD, iE, bp, bq, br, aw, et, iF, iG, iH, iI, iJ int32
	var iK, iL, cI, iM, iN, eu, iO, iP, R, ev, iQ, iR, ew, ex, iS, iT int32
	var cJ, iU, iV, iW, cK, cL, cM, iX, cN, iY, iZ, i0, ey, ez, eA, eB int32
	var eC, i1, i2, i3, i4, i5, i6, ax, i7, i8, i9, ja, jb, cO, eD, cP int32
	var jc, eE, jd, cQ, S, je, jf, eF, jg, eG, eH, eI, bs, bt, jh, bu int32
	var ji, jj, jk, jl, jm, ay, jn, jo, jp, jq, jr, bv, bw, bx, az, eJ int32
	var js, jt, ju, jv, jw, jx, jy, cR, jz, jA, eK, jB, jC, T, eL, jD int32
	var jE, eM, eN, jF, jG, cS, jH, jI, jJ, cT, cU, cV, jK, cW, jL, jM int32
	var jN, eO, eP, eQ, eR, eS, jO, jP, jQ, jR, jS, jT, aA, jU, jV, jW int32
	var jX, cX, cY, jY, jZ, F, U, by, cZ, j0, eT, j1, bz, G, j2, eU int32
	var j3, eV, eW, bA, eX, eY, eZ, bB, c0, bC, j4, bD, j5, j6, j7, j8 int32
	var j9, aB, ka, kb, kc, kd, ke, bE, bF, bG, aC, e0, kf, kg, kh, ki int32
	var kj, kk, kl, c1, km, kn, e1, ko, kp, V, e2, kq, kr, e3, e4, ks int32
	var kt, c2, ku, kv, kw, c3, c4, c5, kx, c6, ky, kz, kA, e5, e6, e7 int32
	var e8, e9, kB, kC, kD, kE, kF, kG, aD, kH, kI, kJ, kK, bH, aE, aF int32
	var kL, fa, kM, kN, kO, kP, kQ, bI, kR, kS, kT, kU, bJ, c7, aG, fb int32
	var kV, kW, kX, kY, kZ, k0, k1, fc, k2, k3, bK, k4, fd, k5, k6, x int32
	var k7, fe, ff, k8, k9, la, lb, lc, ld, le, lf, bL, lg, lh, li, fg int32
	var lj, bM, lk, fh, ll, lm, ln, lo, lp, aH, lq, lr, ls, lt, lu, bN int32
	var c8, c9, aI, fi, lv, lw, lx, ly, lz, lA, lB, fj, lC, lD, bO, lE int32
	var fk, lF, lG, u, lH, fl, fm, lI, lJ, lK, lL, lM, lN, lO, lP, aJ int32
	var lQ, lR, lS, fn, lT, da, lU, bP, fo, bQ, db, W, fp, lV, fq, fr int32
	var lW, fs, bR, bS, dc, bT, lX, lY, lZ, dd, l5, X, ft, fu, bU, J int32
	var bV, bW, l6, fv, l7, bX, bY, l8, de, l9, ma, df, mb, fw, mc, bZ int32
	var b0, md, dg, me, mf, dh, mg, K, fx, di, H, s, Y, Z, mh, mi int32
	var fy, mj, b1, b2, mk, ml, mm, dj, mn, fz, mo, aK, aL, mp, mq, mr int32
	var dk, ms, mt, fA, mu, mv, aM, fB, aa, aN, L, N, aO, mw, aP, mx int32
	var my, b3, b4, mz, b5, mA, mB, mC, mD, mE, aQ, mF, mG, mH, mI, mJ int32
	var b6, b7, b8, aR, fC, mK, mL, mM, mN, mO, mP, mQ, dl, mR, mS, fD int32
	var mT, mU, ab, fE, mV, mW, fF, fG, mX, mY, dm, mZ, m0, m1, dn, do int32
	var dp, m2, dq, m3, m4, m5, fH, fI, fJ, fK, fL, m6, m7, m8, m9, na int32
	var nb, aS, nc, nd, ne, nf, ng, dr, fM, nh, ni, b9, ca, nj, cb, nk int32
	var nl, nm, nn, no, aT, np, nq, nr, ns, nt, cc, cd, ce, aU, fN, nu int32
	var nv, nw, nx, ny, nz, nA, ds, nB, nC, fO, nD, nE, ac, fP, nF, nG int32
	var fQ, fR, nH, nI, dt, nJ, nK, nL, du, dv, dw, nM, dx, nN, nO, nP int32
	var fS, fT, fU, fV, fW, nQ, nR, nS, nT, nU, nV, aV, nW, nX, nY, nZ int32
	var n0, aW, fX, ad, aX, aY, ae, aZ, n1, dy, n2, cf, cg, n3, ch, n4 int32
	var n5, n6, n7, n8, a0, n9, oa, ob, oc, od, ci, cj, ck, a1, fY, oe int32
	var of, og, oh, oi, oj, ok, dz, ol, om, fZ, on, oo, af, f0, op, oq int32
	var f1, f2, or, os, dA, ot, ou, ov, dB, dC, dD, ow, dE, ox, oy, oz int32
	var f3, f4, f5, f6, f7, oA, oB, oC, oD, oE, oF, a2, oG, oH, oI, oJ int32
	var y, z, A, B, w, C, D, oK, dF, f8, f9, ga, dG, dH, gb, oL int32
	var oM, dI, dJ, oN, cl, oO, oP, oQ, oR, oS, a3, oT, oU, oV, oW, oX int32
	var cm, cn, co, a4, gc, oY, oZ, o0, o1, o2, o3, o4, dK, o5, o6, gd int32
	var o7, o8, ag, ge, o9, pa, gf, gg, pb, pc, dL, pd, pe, pf, dM, dN int32
	var dO, pg, dP, ph, pi, pj, gh, gi, gj, gk, gl, pk, pl, pm, pn, po int32
	var pp, a5, pq, pr, ps, pt, pu, j, k, l, n, o, p, q, r, pv int32
	var pw, px, py, pz, pA, I, pB, pC, pD int32
	var pE, pF, pG, pH int64
	_, _, _, _, _, _, _, _, _ = hl, id, iY, jL, ky, m3, nN, ox, ph
	ah = 0
	gm = m.G1
	if gm == 2 {
		goto N
	}
	h = l0
	f = l1
	e = l2
	v = l3
	i = l4
	dQ = ah
	cp = ah
	dR = ah
O:
	gA = m.G1
	if gA == 2 {
		goto P
	}
	g = ah
Q:
	gH = m.G1
	if gH == 0 {
		goto R
	}
	cq = dQ
	a6 = dR
S:
	gI = m.G1
	if gI == 0 {
		goto T
	}
	c = cq
	dW = ah
	aj = cp
	ak = a6
U:
	gL = m.G1
	if gL == 0 {
		goto V
	}
	a8 = aj
	a9 = ak
W:
	gR = m.G1
	d1 = 0
	if base.B2i32(gR == d1)|base.B2i32(g == d1) != 0 {
		goto X
	}
Y:
	hy = m.G1
	if hy == 0 {
		goto Z
	}
	ed = a8
	ee = a9
aa:
	d = ed
	ao = ee
c:
	hz = m.G1
	if hz != 0 {
		goto ab
	}
	t = ao&127 - 1
ac:
	hA = m.G1
	if hA == 0 {
		goto ad
	}
	be = f
	bf = t
ae:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(g == 1) != 0 {
		goto af
	}
	cA = h
ag:
	hF = m.G1
	if hF == 0 {
		goto ah
	}
	ap = cA
	eh = be
	aq = bf
ai:
	hG = m.G1
	if hG != 0 {
		goto aj
	}
	ar = e - 1
ak:
	hH = m.G1
	if hH == 0 {
		goto al
	}
	bg = ap
	bh = ar
am:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(g == 2) != 0 {
		goto an
	}
ao:
	ir = m.G1
	if ir == 0 {
		goto ap
	}
	cH = bg
	es = bh
aq:
	is = m.G1
	if is == 0 {
		goto ar
	}
	bm = cH
	bn = es
as:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(g == 3) != 0 {
		goto at
	}
au:
	jb = m.G1
	if jb == 0 {
		goto av
	}
	cO = bm
	eD = bn
	cP = aq
aw:
	jc = m.G1
	if jc == 0 {
		goto ax
	}
	cQ = cO
	S = eD
ay:
	je = m.G1
	if je == 0 {
		goto az
	}
	bs = cQ
	bt = e
aA:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(g == 4) != 0 {
		goto aB
	}
aC:
	cX = bs
	cY = bt
f:
	jY = m.G1
	if jY == 0 {
		goto aD
	}
	F = cX
	U = S
	by = cY
	cZ = cP
aE:
	j0 = m.G1
	if j0 == 0 {
		goto aF
	}
	bz = i
	G = c
aG:
	j2 = m.G1
	if j2 == 0 {
		goto aH
	}
	bB = by
	c0 = bz
	bC = cZ
aI:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(g == 5) != 0 {
		goto aJ
	}
aK:
	bH = bB
	aE = c0
	aF = bC
g:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(g == 6) != 0 {
		goto aL
	}
	bM = bH
aM:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(g == 7) != 0 {
		goto aN
	}
	da = F
aO:
	lU = m.G1
	if lU == 0 {
		goto aP
	}
	bP = da
	fo = U
	bQ = bM
	db = aE
	W = G
	fp = aF
aQ:
	lV = m.G1
	if lV == 0 {
		goto aR
	}
	bR = fo
	bS = db
	dc = d
	bT = fp
aS:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(g == 8) != 0 {
		goto aT
	}
	dd = bP
aU:
	l5 = m.G1
	if l5 == 0 {
		goto aV
	}
	X = dd
	ft = bR
	fu = bQ
	bU = bS
	J = W
	bV = dc
	bW = bT
aW:
	l6 = m.G1
	if l6 == 0 {
		goto aX
	}
	bX = ft
	bY = fu
aY:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(g == 9) != 0 {
		goto aZ
	}
	df = bY
a0:
	mb = m.G1
	if mb == 0 {
		goto a1
	}
	bZ = bX
	b0 = df
a2:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(g == 10) != 0 {
		goto a3
	}
	dh = X
a4:
	mg = m.G1
	if mg == 0 {
		goto a5
	}
	K = dh
	fx = bZ
	di = b0
	H = bU
	s = J
	Y = bV
	Z = bW
a6:
	mh = m.G1
	if mh == 0 {
		goto a7
	}
	b1 = fx
	b2 = di
a8:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(g == 11) != 0 {
		goto a9
	}
	dj = b2
ba:
	mn = m.G1
	if mn == 0 {
		goto bb
	}
	aK = b1
	aL = dj
bc:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(g == 12) != 0 {
		goto bd
	}
	dk = K
be:
	ms = m.G1
	if ms == 0 {
		goto bf
	}
	aM = dk
	fB = aK
	aa = aL
	aN = H
	L = s
	N = Y
	aO = Z
bg:
	mw = m.G1
	if mw != 0 {
		goto bh
	}
	aP = aa - 1
bi:
	mx = m.G1
	if mx == 0 {
		goto bj
	}
	b3 = aM
	b4 = aP
bk:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(g == 13) != 0 {
		goto bl
	}
bm:
	ng = m.G1
	if ng == 0 {
		goto bn
	}
	dr = b3
	fM = b4
bo:
	nh = m.G1
	if nh == 0 {
		goto bp
	}
	b9 = dr
	ca = fM
bq:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(g == 14) != 0 {
		goto br
	}
bs:
	n0 = m.G1
	if n0 == 0 {
		goto bt
	}
	aW = b9
	fX = ca
	ad = aa
	aX = aN
	aY = L
	ae = N
	aZ = aO
bu:
	n1 = m.G1
	if n1 == 0 {
		goto bv
	}
	cf = aW
	cg = fX
bw:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(g == 15) != 0 {
		goto bx
	}
by:
	y = cf
	z = cg
	A = ad
	B = aX
	w = aY
	C = ae
	D = aZ
b:
	oK = m.G1
	if oK == 0 {
		goto bz
	}
	dF = y
	f8 = z
	f9 = A
	ga = B
	dG = w
	dH = C
	gb = D
bA:
	oL = m.G1
	if oL == 0 {
		goto bB
	}
	dI = dF
	dJ = f8
bC:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(g == 16) != 0 {
		goto bD
	}
bE:
	pu = m.G1
	if pu == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 32
	gr = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = *(*int32)(unsafe.Add(a, uint32(E)))
	gt = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(E)+16))
	gx = *(*int32)(unsafe.Add(a, uint32(E)+20))
	gy = *(*int32)(unsafe.Add(a, uint32(E)+24))
	gz = *(*int32)(unsafe.Add(a, uint32(E)+28))
	h = gs
	f = gt
	e = gu
	v = gv
	i = gw
	dQ = gx
	cp = gz
	dR = gy
	goto O
a:
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = r
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz + 4
	pA = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = p
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD + 32
	m.StepsLeft = b
	return 0
P:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	g = gG
	goto Q
R:
	dS = 0
	cq = dS
	a6 = base.B2i32(f == dS)
	goto S
T:
	if a6 != 0 {
		y = h
		z = f
		A = e
		B = i
		w = cq
		C = cp
		D = a6
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(f)))
	if dT&32512 == 17920 {
		goto bG
	}
	dU = f
	cs = dT
bH:
	dV = int32(uint32(cs) >> 8)
	c = dU
	dW = base.B2i32(6 < uint32(dV&127-24))
	aj = cs
	ak = dV
	goto U
bG:
	cr = 0
	ai = *(*int32)(unsafe.Add(a, uint32(f+24)))
	gJ = base.B2i32(ai == cr)
	if ai == cr {
		y = h
		z = f
		A = e
		B = i
		w = cr
		C = gJ
		D = ai
		goto b
	}
	gK = *(*int32)(unsafe.Add(a, uint32(ai)))
	dU = ai
	cs = gK
	goto bH
V:
	if dW != 0 {
		d = aj
		ao = ak
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if O == 0 {
		d = aj
		ao = ak
		goto c
	}
	if O == 0 {
		a7 = 1
		goto d
	}
	dX = 0
	gM = *(*int32)(unsafe.Add(a, uint32(O)))
	switch int32(uint32(gM)>>8)&127 - 43 {
	case 0:
		dZ = O
		goto h
	case 1, 16, 17, 18, 19, 20, 25, 52, 53, 54, 58, 66, 67, 68:
		goto e
	case 2:
		goto bI
	default:
		a7 = dX
	}
d:
	if a7 == 0 {
		d = aj
		ao = ak
		goto c
	}
	gP = *(*int32)(unsafe.Add(a, uint32(h+148)))
	gQ = *(*int32)(unsafe.Add(a, uint32(O)))
	a8 = gQ >> 15
	a9 = gP
	goto W
e:
	a7 = 1
	goto d
h:
	ct = dZ
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ct+24)))
	m.StepsLeft = b - 1
	gO = Fn8041(m, gN)
	a = m.M
	b = m.StepsLeft
	if gO == 0 {
		a7 = dX
		goto d
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ct+32)))
	if d0 != 0 {
		ct = d0
		goto bJ
	}
	goto e
bI:
	dY = *(*int32)(unsafe.Add(a, uint32(O+24)))
	if dY == 0 {
		goto e
	}
	dZ = dY
	goto h
X:
	ba = 0
	gS = m.G1
	if gS == 2 {
		goto bK
	}
	bb = a9
	bc = a8
	bd = 25333011
	am = ba
	d2 = ba
bL:
	g2 = m.G1
	if g2 == 2 {
		goto bM
	}
	cu = ba
bN:
	g9 = m.G1
	if g9 == 0 {
		goto bO
	}
	P = d2
	d4 = ba
bP:
	hd = m.G1
	if hd == 0 {
		goto bQ
	}
bR:
	he = m.G1
	d5 = 0
	if base.B2i32(he == d5)|base.B2i32(cu == d5) != 0 {
		goto bS
	}
	cv = am
bT:
	hh = m.G1
	if hh == 0 {
		goto bU
	}
	cw = bb
	cx = bc
	cy = bd
bV:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(cu == 1) != 0 {
		goto bW
	}
i:
	hn = m.G1
	if hn == 0 {
		goto bX
	}
j:
	hx = m.G1
	if hx == 1 {
		j = h
		k = f
		l = e
		n = i
		o = c
		p = a8
		q = a9
		r = 0
		goto a
	}
	goto Y
bK:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 20
	gW = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(gW)))
	gX = *(*int32)(unsafe.Add(a, uint32(al)))
	gY = *(*int32)(unsafe.Add(a, uint32(al)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(al)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	bb = gX
	bc = gY
	bd = gZ
	am = g0
	d2 = g1
	goto bL
k:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = eb
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(an))) = d7
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ea
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = P
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 20
	goto j
bM:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	cu = g8
	goto bN
bO:
	ha = m.G0
	d3 = ha - 16
	m.G0 = d3
	m.StepsLeft = b - 1
	hb = Fn10988(m)
	a = m.M
	b = m.StepsLeft
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	P = d3
	d4 = base.B2i32(hc == 2)
	goto bP
bQ:
	if d4 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = am
	goto bR
bS:
	d6 = 0
	m.StepsLeft = b - 1
	hf = Fn5056(m, d6, bb, bc, bd, am)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		d7 = bb
		d8 = bc
		d9 = bd
		ea = am
		eb = d6
		goto k
	}
	cv = hf
	goto bT
bU:
	hi = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cv
	hj = *(*int32)(unsafe.Add(a, _consts[34]))
	cw = hj
	cx = P + 12
	cy = hi
	goto bV
bW:
	cz = 1
	m.StepsLeft = b - 1
	hl = Fn10965(m, cy, cw, cz, cx)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == cz {
		d7 = cw
		d8 = cx
		d9 = cy
		ea = cv
		eb = cz
		goto k
	}
	goto i
bX:
	m.G0 = P + 16
	goto j
Z:
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	ed = ec
	ee = int32(uint32(ec) >> 8)
	goto aa
ab:
	t = ao
	goto ac
ad:
	switch t {
	case 0:
		bP = h
		fo = f
		bQ = e
		db = i
		W = c
		fp = t
		goto aQ
	default:
		y = h
		z = f
		A = e
		B = i
		w = c
		C = d
		D = t
		goto b
	case 17:
	case 21, 22:
		X = h
		ft = f
		fu = e
		bU = i
		J = c
		bV = d
		bW = t
		goto aW
	case 58, 59, 60, 61, 108, 110:
		aW = h
		fX = f
		ad = e
		aX = i
		aY = c
		ae = d
		aZ = t
		goto bu
	case 62, 63, 66, 109:
		ap = h
		eh = f
		aq = t
		goto ai
	case 67:
		cO = h
		eD = f
		cP = t
		goto aw
	case 68:
		F = h
		U = f
		by = e
		cZ = t
		goto aE
	case 89, 90:
		K = h
		fx = f
		di = e
		H = i
		s = c
		Y = d
		Z = t
		goto a6
	case 100, 101:
		aM = h
		fB = f
		aa = e
		aN = i
		L = c
		N = d
		aO = t
		goto bg
	}
	ef = c + 24
	hB = *(*int32)(unsafe.Add(a, uint32(ef)))
	be = ef
	bf = hB
	goto ae
af:
	m.StepsLeft = b - 1
	hD = Fn7793(m, h, bf, e, v, i)
	a = m.M
	b = m.StepsLeft
	eg = 1
	hE = m.G1
	if hE == eg {
		j = h
		k = be
		l = e
		n = i
		o = c
		p = d
		q = bf
		r = eg
		goto a
	}
	cA = hD
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(be))) = cA
	m.StepsLeft = b
	return c
aj:
	ar = eh
	goto ak
al:
	switch ar {
	case 0:
	case 1:
		cH = ap
		es = ar
		goto aq
	default:
		y = ap
		z = ar
		A = e
		B = i
		w = c
		C = d
		D = aq
		goto b
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ap+148)))
	bg = hI
	bh = d >> 15
	goto am
an:
	bi = 0
	hK = m.G1
	if hK == 2 {
		goto bY
	}
	bj = bg
	bk = bh
	bl = 25229785
	at = bi
	ei = bi
bZ:
	hU = m.G1
	if hU == 2 {
		goto b0
	}
	cB = bi
b1:
	h1 = m.G1
	if h1 == 0 {
		goto b2
	}
	Q = ei
	ek = bi
b3:
	h5 = m.G1
	if h5 == 0 {
		goto b4
	}
b5:
	h6 = m.G1
	el = 0
	if base.B2i32(h6 == el)|base.B2i32(cB == el) != 0 {
		goto b6
	}
	cC = at
b7:
	h9 = m.G1
	if h9 == 0 {
		goto b8
	}
	cD = bj
	cE = bk
	cF = bl
b9:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(cB == 1) != 0 {
		goto ca
	}
l:
	ig = m.G1
	if ig == 0 {
		goto cb
	}
m:
	iq = m.G1
	if iq == 1 {
		j = bg
		k = bh
		l = e
		n = i
		o = c
		p = d
		q = aq
		r = 2
		goto a
	}
	goto ao
bY:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 20
	hO = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(as)))
	hQ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(as)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(as)+12))
	hT = *(*int32)(unsafe.Add(a, uint32(as)+16))
	bj = hP
	bk = hQ
	bl = hR
	at = hS
	ei = hT
	goto bZ
n:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = er
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(au))) = en
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = eo
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = eq
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = Q
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 20
	goto m
b0:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	cB = h0
	goto b1
b2:
	h2 = m.G0
	ej = h2 - 16
	m.G0 = ej
	m.StepsLeft = b - 1
	h3 = Fn10988(m)
	a = m.M
	b = m.StepsLeft
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	Q = ej
	ek = base.B2i32(h4 == 2)
	goto b3
b4:
	if ek != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = at
	goto b5
b6:
	em = 0
	m.StepsLeft = b - 1
	h7 = Fn5056(m, em, bj, bk, bl, at)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		en = bj
		eo = bk
		ep = bl
		eq = at
		er = em
		goto n
	}
	cC = h7
	goto b7
b8:
	ia = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = cC
	ib = *(*int32)(unsafe.Add(a, _consts[34]))
	cD = ib
	cE = Q + 12
	cF = ia
	goto b9
ca:
	cG = 1
	m.StepsLeft = b - 1
	id = Fn10965(m, cF, cD, cG, cE)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == cG {
		en = cD
		eo = cE
		ep = cF
		eq = cC
		er = cG
		goto n
	}
	goto l
cb:
	m.G0 = Q + 16
	goto m
ap:
	m.StepsLeft = b
	return c
ar:
	it = *(*int32)(unsafe.Add(a, uint32(cH+148)))
	bm = it
	bn = d >> 15
	goto as
at:
	bo = 0
	iv = m.G1
	if iv == 2 {
		goto cc
	}
	bp = bm
	bq = bn
	br = 25222243
	aw = bo
	et = bo
cd:
	iF = m.G1
	if iF == 2 {
		goto ce
	}
	cI = bo
cf:
	iM = m.G1
	if iM == 0 {
		goto cg
	}
	R = et
	ev = bo
ch:
	iQ = m.G1
	if iQ == 0 {
		goto ci
	}
cj:
	iR = m.G1
	ew = 0
	if base.B2i32(iR == ew)|base.B2i32(cI == ew) != 0 {
		goto ck
	}
	cJ = aw
cl:
	iU = m.G1
	if iU == 0 {
		goto cm
	}
	cK = bp
	cL = bq
	cM = br
cn:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(cI == 1) != 0 {
		goto co
	}
o:
	i0 = m.G1
	if i0 == 0 {
		goto cp
	}
p:
	ja = m.G1
	if ja == 1 {
		j = bm
		k = bn
		l = e
		n = i
		o = c
		p = d
		q = aq
		r = 3
		goto a
	}
	goto au
cc:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 20
	iz = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(av)))
	iB = *(*int32)(unsafe.Add(a, uint32(av)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(av)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(av)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(av)+16))
	bp = iA
	bq = iB
	br = iC
	aw = iD
	et = iE
	goto cd
q:
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = eC
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 4
	i6 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ey
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = eB
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = R
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 20
	goto p
ce:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 4
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	cI = iL
	goto cf
cg:
	iN = m.G0
	eu = iN - 16
	m.G0 = eu
	m.StepsLeft = b - 1
	iO = Fn10988(m)
	a = m.M
	b = m.StepsLeft
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	R = eu
	ev = base.B2i32(iP == 2)
	goto ch
ci:
	if ev != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aw
	goto cj
ck:
	ex = 0
	m.StepsLeft = b - 1
	iS = Fn5056(m, ex, bp, bq, br, aw)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		ey = bp
		ez = bq
		eA = br
		eB = aw
		eC = ex
		goto q
	}
	cJ = iS
	goto cl
cm:
	iV = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cJ
	iW = *(*int32)(unsafe.Add(a, _consts[34]))
	cK = iW
	cL = R + 12
	cM = iV
	goto cn
co:
	cN = 1
	m.StepsLeft = b - 1
	iY = Fn10965(m, cM, cK, cN, cL)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == cN {
		ey = cK
		ez = cL
		eA = cM
		eB = cJ
		eC = cN
		goto q
	}
	goto o
cp:
	m.G0 = R + 16
	goto p
av:
	m.StepsLeft = b
	return c
ax:
	eE = *(*int32)(unsafe.Add(a, uint32(cO+148)))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	cQ = base.B2i32(jd != 45)
	S = eE
	goto ay
az:
	if cQ != 0 {
		goto r
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if jf != 101 {
		goto r
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	jg = base.B2i32(eF == 0)
	if eF == 0 {
		cX = jg
		cY = e
		goto f
	}
r:
	eG = 25229730
	eH = e - 1
	switch eH {
	case 0:
		eI = eG
	case 1:
		goto cq
	default:
		cX = eG
		cY = eH
		goto f
	}
cr:
	bs = eI
	bt = d >> 15
	goto aA
cq:
	eI = 25222159
	goto cr
aB:
	bu = 0
	ji = m.G1
	if ji == 2 {
		goto cs
	}
	bv = S
	bw = bt
	bx = bs
	az = bu
	eJ = bu
ct:
	js = m.G1
	if js == 2 {
		goto cu
	}
	cR = bu
cv:
	jz = m.G1
	if jz == 0 {
		goto cw
	}
	T = eJ
	eL = bu
cx:
	jD = m.G1
	if jD == 0 {
		goto cy
	}
cz:
	jE = m.G1
	eM = 0
	if base.B2i32(jE == eM)|base.B2i32(cR == eM) != 0 {
		goto cA
	}
	cS = az
cB:
	jH = m.G1
	if jH == 0 {
		goto cC
	}
	cT = bv
	cU = bw
	cV = bx
cD:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(cR == 1) != 0 {
		goto cE
	}
s:
	jN = m.G1
	if jN == 0 {
		goto cF
	}
t:
	jX = m.G1
	if jX == 1 {
		j = bs
		k = S
		l = bt
		n = i
		o = c
		p = d
		q = cP
		r = 4
		goto a
	}
	goto aC
cs:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 20
	jm = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(jm)))
	jn = *(*int32)(unsafe.Add(a, uint32(ay)))
	jo = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	jq = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	jr = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	bv = jn
	bw = jo
	bx = jp
	az = jq
	eJ = jr
	goto ct
u:
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = eS
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 4
	jT = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = eO
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = eR
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = T
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + 20
	goto t
cu:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	cR = jy
	goto cv
cw:
	jA = m.G0
	eK = jA - 16
	m.G0 = eK
	m.StepsLeft = b - 1
	jB = Fn10988(m)
	a = m.M
	b = m.StepsLeft
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	T = eK
	eL = base.B2i32(jC == 2)
	goto cx
cy:
	if eL != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = az
	goto cz
cA:
	eN = 0
	m.StepsLeft = b - 1
	jF = Fn5056(m, eN, bv, bw, bx, az)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		eO = bv
		eP = bw
		eQ = bx
		eR = az
		eS = eN
		goto u
	}
	cS = jF
	goto cB
cC:
	jI = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = cS
	jJ = *(*int32)(unsafe.Add(a, _consts[34]))
	cT = jJ
	cU = T + 12
	cV = jI
	goto cD
cE:
	cW = 1
	m.StepsLeft = b - 1
	jL = Fn10965(m, cV, cT, cW, cU)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == cW {
		eO = cT
		eP = cU
		eQ = cV
		eR = cS
		eS = cW
		goto u
	}
	goto s
cF:
	m.G0 = T + 16
	goto t
aD:
	jZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = jZ&-32513 | 14336
	m.StepsLeft = b
	return c
aF:
	eT = *(*int32)(unsafe.Add(a, uint32(F+148)))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	bz = base.B2i32(j1 != 45)
	G = eT
	goto aG
aH:
	if bz != 0 {
		bA = bz
		goto v
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	j3 = base.B2i32(eU != 101)
	if eU != 101 {
		bA = j3
		goto v
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	eW = base.B2i32(eV == 0)
	if eV == 0 {
		bH = by
		aE = eW
		aF = cZ
		goto g
	}
	bA = eW
v:
	eX = 25229730
	eY = by - 1
	switch eY {
	case 0:
		eZ = eX
	case 1:
		goto cG
	default:
		bH = eY
		aE = bA
		aF = eX
		goto g
	}
cH:
	bB = d >> 15
	c0 = bA
	bC = eZ
	goto aI
cG:
	eZ = 25222159
	goto cH
aJ:
	bD = 0
	j5 = m.G1
	if j5 == 2 {
		goto cI
	}
	bE = G
	bF = bB
	bG = bC
	aC = bD
	e0 = bD
cJ:
	kf = m.G1
	if kf == 2 {
		goto cK
	}
	c1 = bD
cL:
	km = m.G1
	if km == 0 {
		goto cM
	}
	V = e0
	e2 = bD
cN:
	kq = m.G1
	if kq == 0 {
		goto cO
	}
cP:
	kr = m.G1
	e3 = 0
	if base.B2i32(kr == e3)|base.B2i32(c1 == e3) != 0 {
		goto cQ
	}
	c2 = aC
cR:
	ku = m.G1
	if ku == 0 {
		goto cS
	}
	c3 = bE
	c4 = bF
	c5 = bG
cT:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(c1 == 1) != 0 {
		goto cU
	}
w:
	kA = m.G1
	if kA == 0 {
		goto cV
	}
x:
	kK = m.G1
	if kK == 1 {
		j = F
		k = U
		l = bB
		n = c0
		o = G
		p = d
		q = bC
		r = 5
		goto a
	}
	goto aK
cI:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 20
	j9 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(j9)))
	ka = *(*int32)(unsafe.Add(a, uint32(aB)))
	kb = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	kd = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	ke = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	bE = ka
	bF = kb
	bG = kc
	aC = kd
	e0 = ke
	goto cJ
y:
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = e9
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 4
	kG = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = e5
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = e6
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = e8
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = V
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ + 20
	goto x
cK:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 4
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	c1 = kl
	goto cL
cM:
	kn = m.G0
	e1 = kn - 16
	m.G0 = e1
	m.StepsLeft = b - 1
	ko = Fn10988(m)
	a = m.M
	b = m.StepsLeft
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	V = e1
	e2 = base.B2i32(kp&-3 == 0)
	goto cN
cO:
	if e2 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aC
	goto cP
cQ:
	e4 = 0
	m.StepsLeft = b - 1
	ks = Fn5056(m, e4, bE, bF, bG, aC)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		e5 = bE
		e6 = bF
		e7 = bG
		e8 = aC
		e9 = e4
		goto y
	}
	c2 = ks
	goto cR
cS:
	kv = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = c2
	kw = *(*int32)(unsafe.Add(a, _consts[34]))
	c3 = kw
	c4 = V + 12
	c5 = kv
	goto cT
cU:
	c6 = 1
	m.StepsLeft = b - 1
	ky = Fn10965(m, c5, c3, c6, c4)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == c6 {
		e5 = c3
		e6 = c4
		e7 = c5
		e8 = c2
		e9 = c6
		goto y
	}
	goto w
cV:
	m.G0 = V + 16
	goto x
aL:
	fa = 0
	kM = m.G1
	if kM == 2 {
		goto cW
	}
	bJ = F
	c7 = 4087
	aG = v
	fb = fa
cX:
	kV = m.G1
	if kV == 2 {
		goto cY
	}
	fc = fa
cZ:
	k2 = m.G1
	if k2 == 0 {
		goto c0
	}
	bK = fb
c1:
	k4 = m.G1
	fd = 0
	if base.B2i32(k4 == fd)|base.B2i32(fc == fd) != 0 {
		goto c2
	}
	x = bK
c3:
	k7 = m.G1
	if k7 == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lj = m.G1
	if lj == 1 {
		j = F
		k = U
		l = bH
		n = aE
		o = G
		p = d
		q = aF
		r = 6
		goto a
	}
	bM = fg
	goto aM
cW:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 16
	kQ = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kR = *(*int32)(unsafe.Add(a, uint32(bI)))
	kS = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	kT = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	kU = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	bJ = kR
	c7 = kS
	aG = kT
	fb = kU
	goto cX
c5:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = 0
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 4
	lf = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bJ
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = bK
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 16
	fg = 0
	goto z
cY:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 4
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	fc = k1
	goto cZ
c0:
	k3 = *(*int32)(unsafe.Add(a, uint32(bJ+204)))
	bK = k3
	goto c1
c2:
	m.StepsLeft = b - 1
	k5 = Fn7378(m, bK, 50, 28, 4)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		goto c5
	}
	x = k5
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn7375(m, x, 50)
	a = m.M
	b = m.StepsLeft
	pE = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(x+12))) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(x+4))) = pF
	*(*int32)(unsafe.Add(a, uint32(x+24))) = c7
	fe = bJ + 208
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(x+20))) = ff
	*(*int32)(unsafe.Add(a, uint32(fe))) = ff + 1
	k8 = *(*int32)(unsafe.Add(a, uint32(x)))
	k9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k8&32767 | k9<<15
	fg = x
	goto z
aN:
	fh = 0
	ll = m.G1
	if ll == 2 {
		goto c6
	}
	bN = F
	c8 = U
	c9 = bM
	aI = v
	fi = fh
c7:
	lv = m.G1
	if lv == 2 {
		goto c8
	}
	fj = fh
c9:
	lC = m.G1
	if lC == 0 {
		goto da
	}
	bO = fi
db:
	lE = m.G1
	fk = 0
	if base.B2i32(lE == fk)|base.B2i32(fj == fk) != 0 {
		goto dc
	}
	u = bO
dd:
	lH = m.G1
	if lH == 0 {
		goto de
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lT = m.G1
	if lT == 1 {
		j = F
		k = U
		l = bM
		n = aE
		o = G
		p = d
		q = aF
		r = 7
		goto a
	}
	da = fn
	goto aO
c6:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 20
	lp = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(lp)))
	lq = *(*int32)(unsafe.Add(a, uint32(aH)))
	lr = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	ls = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	lu = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	bN = lq
	c8 = lr
	c9 = ls
	aI = lt
	fi = lu
	goto c7
df:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = 0
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bN
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = bO
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 20
	fn = 0
	goto A
c8:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 4
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	fj = lB
	goto c9
da:
	lD = *(*int32)(unsafe.Add(a, uint32(bN+204)))
	bO = lD
	goto db
dc:
	m.StepsLeft = b - 1
	lF = Fn7378(m, bO, 57, 36, 4)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		goto df
	}
	u = lF
	goto dd
de:
	m.StepsLeft = b - 1
	Fn7375(m, u, 57)
	a = m.M
	b = m.StepsLeft
	pG = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(u+12))) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(u+4))) = pH
	*(*int32)(unsafe.Add(a, uint32(u+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(u+28))) = c9
	*(*int32)(unsafe.Add(a, uint32(u+24))) = c8
	fl = bN + 208
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(u+20))) = fm
	*(*int32)(unsafe.Add(a, uint32(fl))) = fm + 1
	lI = *(*int32)(unsafe.Add(a, uint32(u)))
	lJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(u))) = lI&32767 | lJ<<15
	fn = u
	goto A
aP:
	m.StepsLeft = b
	return da
aR:
	fq = *(*int32)(unsafe.Add(a, uint32(W+28)))
	fr = fq + 24
	lW = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = base.B2i32(W == fq)
	bR = fr
	bS = fs & db
	dc = fs
	bT = lW
	goto aS
aT:
	m.StepsLeft = b - 1
	lY = Fn7793(m, bP, bT, bQ, v, bS)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		j = bP
		k = bR
		l = bQ
		n = bS
		o = W
		p = dc
		q = bT
		r = 8
		goto a
	}
	dd = lY
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(bR))) = dd
	m.StepsLeft = b
	return W
aX:
	fv = J + 24
	l7 = *(*int32)(unsafe.Add(a, uint32(fv)))
	bX = fv
	bY = l7
	goto aY
aZ:
	de = 1
	m.StepsLeft = b - 1
	l9 = Fn7793(m, X, bY, de, v, de)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == de {
		j = X
		k = bX
		l = bY
		n = bU
		o = J
		p = bV
		q = bW
		r = 9
		goto a
	}
	df = l9
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(bX))) = df
	fw = J + 28
	mc = *(*int32)(unsafe.Add(a, uint32(fw)))
	bZ = fw
	b0 = mc
	goto a2
a3:
	dg = 1
	m.StepsLeft = b - 1
	me = Fn7793(m, X, b0, dg, v, dg)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == dg {
		j = X
		k = bZ
		l = b0
		n = bU
		o = J
		p = bV
		q = bW
		r = 10
		goto a
	}
	dh = me
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dh
	m.StepsLeft = b
	return J
a7:
	mi = base.B2i32(H == 0)
	if H == 0 {
		y = K
		z = mi
		A = di
		B = H
		w = s
		C = Y
		D = Z
		goto b
	}
	fy = s + 24
	mj = *(*int32)(unsafe.Add(a, uint32(fy)))
	b1 = fy
	b2 = mj
	goto a8
a9:
	m.StepsLeft = b - 1
	ml = Fn8042(m, K, b2, v)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		j = K
		k = b1
		l = b2
		n = H
		o = s
		p = Y
		q = Z
		r = 11
		goto a
	}
	dj = ml
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(b1))) = dj
	fz = s + 28
	mo = *(*int32)(unsafe.Add(a, uint32(fz)))
	aK = fz
	aL = mo
	goto bc
bd:
	m.StepsLeft = b - 1
	mq = Fn8042(m, K, aL, v)
	a = m.M
	b = m.StepsLeft
	mr = m.G1
	if mr == 1 {
		j = K
		k = aK
		l = aL
		n = H
		o = s
		p = Y
		q = Z
		r = 12
		goto a
	}
	dk = mq
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(aK))) = dk
	mt = *(*int32)(unsafe.Add(a, uint32(s)))
	fA = int32(uint32(mt)>>8)&127 - 90
	switch fA {
	case 0:
		goto dg
	case 1:
	default:
		y = fA
		z = aK
		A = aL
		B = H
		w = s
		C = Y
		D = Z
		goto b
	}
	mv = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = mv&-32513 | 23808
	m.StepsLeft = b
	return s
dg:
	mu = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = mu&-32513 | 23552
	m.StepsLeft = b
	return s
bh:
	aP = fB
	goto bi
bj:
	switch aP {
	case 0:
	case 1:
		dr = aM
		fM = aP
		goto bo
	default:
		y = aM
		z = aP
		A = aa
		B = aN
		w = L
		C = N
		D = aO
		goto b
	}
	my = *(*int32)(unsafe.Add(a, uint32(aM+148)))
	b3 = my
	b4 = N >> 15
	goto bk
bl:
	b5 = 0
	mA = m.G1
	if mA == 2 {
		goto dh
	}
	b6 = b3
	b7 = b4
	b8 = 25229757
	aR = b5
	fC = b5
di:
	mK = m.G1
	if mK == 2 {
		goto dj
	}
	dl = b5
dk:
	mR = m.G1
	if mR == 0 {
		goto dl
	}
	ab = fC
	fE = b5
dm:
	mV = m.G1
	if mV == 0 {
		goto dn
	}
do:
	mW = m.G1
	fF = 0
	if base.B2i32(mW == fF)|base.B2i32(dl == fF) != 0 {
		goto dp
	}
	dm = aR
dq:
	mZ = m.G1
	if mZ == 0 {
		goto dr
	}
	dn = b6
	do = b7
	dp = b8
ds:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(dl == 1) != 0 {
		goto dt
	}
B:
	m5 = m.G1
	if m5 == 0 {
		goto du
	}
C:
	nf = m.G1
	if nf == 1 {
		j = b3
		k = b4
		l = aa
		n = aN
		o = L
		p = N
		q = aO
		r = 13
		goto a
	}
	goto bm
dh:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 20
	mE = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(mE)))
	mF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	mG = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	mI = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	mJ = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	b6 = mF
	b7 = mG
	b8 = mH
	aR = mI
	fC = mJ
	goto di
D:
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = fL
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na + 4
	nb = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = fH
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = fI
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = fJ
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = fK
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = ab
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne + 20
	goto C
dj:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 4
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	dl = mQ
	goto dk
dl:
	mS = m.G0
	fD = mS - 16
	m.G0 = fD
	m.StepsLeft = b - 1
	mT = Fn10988(m)
	a = m.M
	b = m.StepsLeft
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	ab = fD
	fE = base.B2i32(mU&-3 == 0)
	goto dm
dn:
	if fE != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aR
	goto do
dp:
	fG = 0
	m.StepsLeft = b - 1
	mX = Fn5056(m, fG, b6, b7, b8, aR)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		fH = b6
		fI = b7
		fJ = b8
		fK = aR
		fL = fG
		goto D
	}
	dm = mX
	goto dq
dr:
	m0 = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = dm
	m1 = *(*int32)(unsafe.Add(a, _consts[34]))
	dn = m1
	do = ab + 12
	dp = m0
	goto ds
dt:
	dq = 1
	m.StepsLeft = b - 1
	m3 = Fn10965(m, dp, dn, dq, do)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == dq {
		fH = dn
		fI = do
		fJ = dp
		fK = dm
		fL = dq
		goto D
	}
	goto B
du:
	m.G0 = ab + 16
	goto C
bn:
	m.StepsLeft = b
	return L
bp:
	ni = *(*int32)(unsafe.Add(a, uint32(dr+148)))
	b9 = ni
	ca = N >> 15
	goto bq
br:
	cb = 0
	nk = m.G1
	if nk == 2 {
		goto dv
	}
	cc = b9
	cd = ca
	ce = 25222215
	aU = cb
	fN = cb
dw:
	nu = m.G1
	if nu == 2 {
		goto dx
	}
	ds = cb
dy:
	nB = m.G1
	if nB == 0 {
		goto dz
	}
	ac = fN
	fP = cb
dA:
	nF = m.G1
	if nF == 0 {
		goto dB
	}
dC:
	nG = m.G1
	fQ = 0
	if base.B2i32(nG == fQ)|base.B2i32(ds == fQ) != 0 {
		goto dD
	}
	dt = aU
dE:
	nJ = m.G1
	if nJ == 0 {
		goto dF
	}
	du = cc
	dv = cd
	dw = ce
dG:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(ds == 1) != 0 {
		goto dH
	}
E:
	nP = m.G1
	if nP == 0 {
		goto dI
	}
F:
	nZ = m.G1
	if nZ == 1 {
		j = b9
		k = ca
		l = aa
		n = aN
		o = L
		p = N
		q = aO
		r = 14
		goto a
	}
	goto bs
dv:
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn - 20
	no = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(no)))
	np = *(*int32)(unsafe.Add(a, uint32(aT)))
	nq = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	nr = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	ns = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	nt = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	cc = np
	cd = nq
	ce = nr
	aU = ns
	fN = nt
	goto dw
G:
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = fW
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU + 4
	nV = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = fS
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = fT
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = fU
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = fV
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = ac
	nW = m.G2
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nY + 20
	goto F
dx:
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx - 4
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	ds = nA
	goto dy
dz:
	nC = m.G0
	fO = nC - 16
	m.G0 = fO
	m.StepsLeft = b - 1
	nD = Fn10988(m)
	a = m.M
	b = m.StepsLeft
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	ac = fO
	fP = base.B2i32(nE&-3 == 0)
	goto dA
dB:
	if fP != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aU
	goto dC
dD:
	fR = 0
	m.StepsLeft = b - 1
	nH = Fn5056(m, fR, cc, cd, ce, aU)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		fS = cc
		fT = cd
		fU = ce
		fV = aU
		fW = fR
		goto G
	}
	dt = nH
	goto dE
dF:
	nK = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = dt
	nL = *(*int32)(unsafe.Add(a, _consts[34]))
	du = nL
	dv = ac + 12
	dw = nK
	goto dG
dH:
	dx = 1
	m.StepsLeft = b - 1
	nN = Fn10965(m, dw, du, dx, dv)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == dx {
		fS = du
		fT = dv
		fU = dw
		fV = dt
		fW = dx
		goto G
	}
	goto E
dI:
	m.G0 = ac + 16
	goto F
bt:
	m.StepsLeft = b
	return L
bv:
	dy = ad - 1
	switch dy {
	case 0:
	case 1:
		dF = aW
		f8 = dy
		f9 = ad
		ga = aX
		dG = aY
		dH = ae
		gb = aZ
		goto bA
	default:
		y = aW
		z = dy
		A = ad
		B = aX
		w = aY
		C = ae
		D = aZ
		goto b
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(aW+148)))
	cf = n2
	cg = ae >> 15
	goto bw
bx:
	ch = 0
	n4 = m.G1
	if n4 == 2 {
		goto dJ
	}
	ci = cf
	cj = cg
	ck = 25229792
	a1 = ch
	fY = ch
dK:
	oe = m.G1
	if oe == 2 {
		goto dL
	}
	dz = ch
dM:
	ol = m.G1
	if ol == 0 {
		goto dN
	}
	af = fY
	f0 = ch
dO:
	op = m.G1
	if op == 0 {
		goto dP
	}
dQ:
	oq = m.G1
	f1 = 0
	if base.B2i32(oq == f1)|base.B2i32(dz == f1) != 0 {
		goto dR
	}
	dA = a1
dS:
	ot = m.G1
	if ot == 0 {
		goto dT
	}
	dB = ci
	dC = cj
	dD = ck
dU:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(dz == 1) != 0 {
		goto dV
	}
H:
	oz = m.G1
	if oz == 0 {
		goto dW
	}
I:
	oJ = m.G1
	if oJ == 1 {
		j = cf
		k = cg
		l = ad
		n = aX
		o = aY
		p = ae
		q = aZ
		r = 15
		goto a
	}
	goto by
dJ:
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 - 20
	n8 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(n8)))
	n9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	oa = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	oc = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	od = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	ci = n9
	cj = oa
	ck = ob
	a1 = oc
	fY = od
	goto dK
J:
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = f7
	oC = m.G2
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = oE + 4
	oF = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = f3
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = f4
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = f5
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = f6
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = af
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI + 20
	goto I
dL:
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh - 4
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	dz = ok
	goto dM
dN:
	om = m.G0
	fZ = om - 16
	m.G0 = fZ
	m.StepsLeft = b - 1
	on = Fn10988(m)
	a = m.M
	b = m.StepsLeft
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	af = fZ
	f0 = base.B2i32(oo&-3 == 0)
	goto dO
dP:
	if f0 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = a1
	goto dQ
dR:
	f2 = 0
	m.StepsLeft = b - 1
	or = Fn5056(m, f2, ci, cj, ck, a1)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		f3 = ci
		f4 = cj
		f5 = ck
		f6 = a1
		f7 = f2
		goto J
	}
	dA = or
	goto dS
dT:
	ou = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = dA
	ov = *(*int32)(unsafe.Add(a, _consts[34]))
	dB = ov
	dC = af + 12
	dD = ou
	goto dU
dV:
	dE = 1
	m.StepsLeft = b - 1
	ox = Fn10965(m, dD, dB, dE, dC)
	a = m.M
	b = m.StepsLeft
	oy = m.G1
	if oy == dE {
		f3 = dB
		f4 = dC
		f5 = dD
		f6 = dA
		f7 = dE
		goto J
	}
	goto H
dW:
	m.G0 = af + 16
	goto I
bz:
	m.StepsLeft = b
	return w
bB:
	oM = *(*int32)(unsafe.Add(a, uint32(dF+148)))
	dI = oM
	dJ = dH >> 15
	goto bC
bD:
	cl = 0
	oO = m.G1
	if oO == 2 {
		goto dX
	}
	cm = dI
	cn = dJ
	co = 25222250
	a4 = cl
	gc = cl
dY:
	oY = m.G1
	if oY == 2 {
		goto dZ
	}
	dK = cl
d0:
	o5 = m.G1
	if o5 == 0 {
		goto d1
	}
	ag = gc
	ge = cl
d2:
	o9 = m.G1
	if o9 == 0 {
		goto d3
	}
d4:
	pa = m.G1
	gf = 0
	if base.B2i32(pa == gf)|base.B2i32(dK == gf) != 0 {
		goto d5
	}
	dL = a4
d6:
	pd = m.G1
	if pd == 0 {
		goto d7
	}
	dM = cm
	dN = cn
	dO = co
d8:
	pg = m.G1
	if base.B2i32(pg == 0)|base.B2i32(dK == 1) != 0 {
		goto d9
	}
K:
	pj = m.G1
	if pj == 0 {
		goto ea
	}
L:
	pt = m.G1
	if pt == 1 {
		j = dI
		k = dJ
		l = f9
		n = ga
		o = dG
		p = dH
		q = gb
		r = 16
		goto a
	}
	goto bE
dX:
	oP = m.G2
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oR - 20
	oS = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(oS)))
	oT = *(*int32)(unsafe.Add(a, uint32(a3)))
	oU = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	oV = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	oW = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	oX = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	cm = oT
	cn = oU
	co = oV
	a4 = oW
	gc = oX
	goto dY
M:
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = gl
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po + 4
	pp = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = gh
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = gi
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = gj
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = gk
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = ag
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps + 20
	goto L
dZ:
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 - 4
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	dK = o4
	goto d0
d1:
	o6 = m.G0
	gd = o6 - 16
	m.G0 = gd
	m.StepsLeft = b - 1
	o7 = Fn10988(m)
	a = m.M
	b = m.StepsLeft
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	ag = gd
	ge = base.B2i32(o8&-3 == 0)
	goto d2
d3:
	if ge != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = a4
	goto d4
d5:
	gg = 0
	m.StepsLeft = b - 1
	pb = Fn5056(m, gg, cm, cn, co, a4)
	a = m.M
	b = m.StepsLeft
	pc = m.G1
	if pc == 1 {
		gh = cm
		gi = cn
		gj = co
		gk = a4
		gl = gg
		goto M
	}
	dL = pb
	goto d6
d7:
	pe = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = dL
	pf = *(*int32)(unsafe.Add(a, _consts[34]))
	dM = pf
	dN = ag + 12
	dO = pe
	goto d8
d9:
	dP = 1
	m.StepsLeft = b - 1
	ph = Fn10965(m, dO, dM, dP, dN)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == dP {
		gh = dM
		gi = dN
		gj = dO
		gk = dL
		gl = dP
		goto M
	}
	goto K
ea:
	m.G0 = ag + 16
	goto L
bF:
	m.StepsLeft = b
	return dG
}
func Fn8042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aI, aJ, aK, aL, aM, t, aN, aO, aP, aQ, aR, aS, f, i, g int32
	var ac, Q, R, aT, aU, aV, aW, aX, aY, aZ, h, a0, a1, w, a2, ad int32
	var a3, a4, x, a5, q, a6, D, a7, ae, a8, S, a9, E, ba, af, bb int32
	var r, T, bc, bd, ag, be, bf, F, bg, G, bh, bi, bj, bk, bl, y int32
	var bm, bn, bo, bp, bq, H, I, J, z, ah, br, bs, bt, bu, bv, bw int32
	var bx, U, by, bz, ai, bA, bB, u, aj, bC, bD, ak, al, bE, bF, V int32
	var bG, bH, bI, W, X, Y, bJ, Z, bK, bL, bM, am, an, ao, ap, aq int32
	var bN, bO, bP, bQ, bR, bS, A, bT, bU, bV, bW, ar, bX, bY, B, bZ int32
	var as, b0, b1, b2, aa, b3, K, b4, at, b5, L, s, b6, au, b7, b8 int32
	var e, b9, ab, av, ca, cb, cc, N, j, cd, ce, cf, c, cg, aw, ax int32
	var ch, ci, cj, O, ck, ay, cl, cm, d, cn, az, co, cp, P, aA, aB int32
	var aC, cq, aD, cr, cs, aE, ct, k, l, n, o, p, cu, cv, cw, cx int32
	var cy, cz, v, cA, cB, cC int32
	var aF, cD, cE, aG, cF, cG, aH, cH, cI int64
	_ = bK
	C = 0
	aI = m.G1
	if aI == 2 {
		goto f
	}
	f = l0
	i = l1
	g = l2
	ac = C
	Q = C
	R = C
g:
	aT = m.G1
	if aT == 2 {
		goto h
	}
	h = C
i:
	a0 = m.G1
	if a0 == 0 {
		goto j
	}
	w = ac
k:
	a2 = m.G1
	ad = 0
	if base.B2i32(a2 == ad)|base.B2i32(h == ad) != 0 {
		goto l
	}
	x = Q
m:
	a5 = m.G1
	if a5 != 0 {
		goto n
	}
	q = base.B2i32(x == 0)
o:
	a6 = m.G1
	if a6 == 0 {
		goto p
	}
	D = x
q:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
s:
	S = D
t:
	a9 = m.G1
	if a9 != 0 {
		goto u
	}
	E = base.B2i32(w&32512 != 15104)
v:
	ba = m.G1
	if ba == 0 {
		goto w
	}
	r = E
	T = S
x:
	bc = m.G1
	if bc == 0 {
		goto y
	}
	F = T
z:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
B:
	ar = F
C:
	bX = m.G1
	if bX == 0 {
		goto D
	}
	B = ar
E:
	bZ = m.G1
	if B != 0 {
		goto F
	}
	as = 1
G:
	if as != 0 {
		goto H
	}
	K = B
I:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
	L = r
	s = q
K:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(h == 4) != 0 {
		goto L
	}
	e = L
M:
	b9 = m.G1
	if b9 == 0 {
		goto N
	}
	N = f
	j = K
O:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(h == 5) != 0 {
		goto P
	}
	c = N
Q:
	cg = m.G1
	if cg == 0 {
		goto R
	}
	O = e
S:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(h == 6) != 0 {
		goto T
	}
	d = O
U:
	cn = m.G1
	if cn == 0 {
		goto V
	}
	P = c
	aA = d
	aB = j
	aC = s
W:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(h == 7) != 0 {
		goto X
	}
	aE = P
Y:
	ct = m.G1
	if ct == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 24
	aM = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	aO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = aN
	i = aS
	g = aO
	ac = aP
	Q = aQ
	R = aR
	goto g
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = p
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 24
	m.StepsLeft = b
	return 0
h:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	h = aZ
	goto i
j:
	if i != 0 {
		a1 = *(*int32)(unsafe.Add(a, uint32(i)))
		w = a1
		goto k
	}
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	a3 = Fn7946(m, f, i)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		k = f
		l = w
		n = Q
		o = R
		p = 0
		goto a
	}
	x = a3
	goto m
n:
	q = R
	goto o
p:
	if q != 0 {
		S = x
		goto t
	}
	D = x + 4
	goto q
r:
	m.StepsLeft = b - 1
	Fn7786(m, f, D, 25232984)
	a = m.M
	b = m.StepsLeft
	ae = 1
	a8 = m.G1
	if a8 == ae {
		k = f
		l = w
		n = D
		o = q
		p = ae
		goto a
	}
	goto s
u:
	E = w
	goto v
w:
	if E != 0 {
		P = f
		aA = E
		aB = S
		aC = q
		goto W
	}
	af = *(*int32)(unsafe.Add(a, uint32(f+148)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	r = af
	T = base.B2i32(bb != 45)
	goto x
y:
	if T != 0 {
		goto b
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if bd != 101 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	be = base.B2i32(ag == 0)
	if ag == 0 {
		ar = be
		goto C
	}
b:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	F = bf >> 15
	goto z
A:
	G = 0
	bh = m.G1
	if bh == 2 {
		goto aa
	}
	H = r
	I = F
	J = 25222186
	z = G
	ah = G
ab:
	br = m.G1
	if br == 2 {
		goto ac
	}
	U = G
ad:
	by = m.G1
	if by == 0 {
		goto ae
	}
	u = ah
	aj = G
af:
	bC = m.G1
	if bC == 0 {
		goto ag
	}
ah:
	bD = m.G1
	ak = 0
	if base.B2i32(bD == ak)|base.B2i32(U == ak) != 0 {
		goto ai
	}
	V = z
aj:
	bG = m.G1
	if bG == 0 {
		goto ak
	}
	W = H
	X = I
	Y = J
al:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(U == 1) != 0 {
		goto am
	}
c:
	bM = m.G1
	if bM == 0 {
		goto an
	}
d:
	bW = m.G1
	if bW == 1 {
		k = f
		l = r
		n = F
		o = q
		p = 2
		goto a
	}
	goto B
aa:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	bn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(y)+16))
	H = bm
	I = bn
	J = bo
	z = bp
	ah = bq
	goto ab
e:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = aq
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(A))) = am
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = u
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
	goto d
ac:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	U = bx
	goto ad
ae:
	bz = m.G0
	ai = bz - 16
	m.G0 = ai
	m.StepsLeft = b - 1
	bA = Fn10988(m)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	u = ai
	aj = base.B2i32(bB == 2)
	goto af
ag:
	if aj != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = z
	goto ah
ai:
	al = 0
	m.StepsLeft = b - 1
	bE = Fn5056(m, al, H, I, J, z)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		am = H
		an = I
		ao = J
		ap = z
		aq = al
		goto e
	}
	V = bE
	goto aj
ak:
	bH = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = V
	bI = *(*int32)(unsafe.Add(a, _consts[34]))
	W = bI
	X = u + 12
	Y = bH
	goto al
am:
	Z = 1
	m.StepsLeft = b - 1
	bK = Fn10965(m, Y, W, Z, X)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == Z {
		am = W
		an = X
		ao = Y
		ap = V
		aq = Z
		goto e
	}
	goto c
an:
	m.G0 = u + 16
	goto d
D:
	bY = *(*int32)(unsafe.Add(a, _consts[35]))
	B = bY
	goto E
F:
	as = bZ
	goto G
H:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(h == 3) != 0 {
		goto ao
	}
	aa = B
ap:
	b3 = m.G1
	if b3 == 0 {
		goto aq
	}
ar:
	K = aa
	goto I
ao:
	m.StepsLeft = b - 1
	b1 = Fn9958(m, 25348803, 2)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		k = f
		l = r
		n = B
		o = q
		p = 3
		goto a
	}
	aa = b1
	goto ap
aq:
	*(*int32)(unsafe.Add(a, _consts[35])) = aa
	goto ar
J:
	at = f + 204
	b5 = *(*int32)(unsafe.Add(a, uint32(at)))
	L = b5
	s = at
	goto K
L:
	au = 4
	m.StepsLeft = b - 1
	b7 = Fn7378(m, L, 50, 28, au)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		k = f
		l = L
		n = K
		o = s
		p = au
		goto a
	}
	e = b7
	goto M
N:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = aF
	*(*int64)(unsafe.Add(a, uint32(e+12))) = aF
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 12800
	cD = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e+12))) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e+4))) = cE
	*(*int32)(unsafe.Add(a, uint32(e+24))) = K
	ab = f + 208
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(e+20))) = av
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ca&32767 | cb<<15
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	N = cc
	j = ab
	goto O
P:
	m.StepsLeft = b - 1
	ce = Fn7378(m, N, 43, 36, 4)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		k = N
		l = e
		n = j
		o = s
		p = 5
		goto a
	}
	c = ce
	goto Q
R:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aG
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aG
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 11008
	cF = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = cG
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw + ax
	ch = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = ax
	*(*int32)(unsafe.Add(a, uint32(c+24))) = e
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aw
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ci&32767 | ch<<15
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	O = cj
	goto S
T:
	ay = 36
	m.StepsLeft = b - 1
	cl = Fn7378(m, O, ay, ay, 4)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		k = c
		l = O
		n = j
		o = s
		p = 6
		goto a
	}
	d = cl
	goto U
V:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = aH
	*(*int64)(unsafe.Add(a, uint32(d+12))) = aH
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 9216
	cH = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d+12))) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d+4))) = cI
	*(*int32)(unsafe.Add(a, uint32(d+32))) = c
	*(*int32)(unsafe.Add(a, uint32(d+28))) = 140
	*(*int32)(unsafe.Add(a, uint32(d+24))) = i
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = az
	*(*int32)(unsafe.Add(a, uint32(j))) = az + 1
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d))) = co&32767 | cp<<15
	m.StepsLeft = b
	return d
X:
	aD = 1
	m.StepsLeft = b - 1
	cr = Fn7793(m, P, i, 2, g, aD)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == aD {
		k = P
		l = aA
		n = aB
		o = aC
		p = 7
		goto a
	}
	aE = cr
	goto Y
Z:
	m.StepsLeft = b
	return aE
}
func Fn8377(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, gM, gN, gO, gP, gQ, ag, gR, gS, gT, gU, gV, gW, gX, gY, gZ int32
	var g0, c, d, eh, bN, bO, ei, ej, a4, ax, z, g1, g2, g3, g4, g5 int32
	var g6, g7, f, g8, g9, ek, el, c1, e, s, ha, hb, bP, hc, em, hd int32
	var he, c2, hf, a5, hg, en, hh, bQ, B, hi, bl, hj, c3, hk, hl, hm int32
	var hn, ho, eo, hp, hq, ep, c4, hr, hs, ht, hu, hv, hw, hx, c5, hy int32
	var hz, bR, hA, eq, hB, hC, ah, hD, hE, c6, hF, hG, er, hH, hI, hJ int32
	var es, et, eu, hK, hL, hM, hN, hO, hP, ev, hQ, hR, hS, ew, ex, hT int32
	var ay, hU, hV, c7, ey, hW, bS, c8, hX, ez, hY, hZ, h0, h1, h2, h3 int32
	var h4, bT, h5, h6, h7, h8, h9, ia, ib, ic, eA, eB, id, ie, eC, ig int32
	var ih, ii, ij, ik, il, eD, im, in, io, ip, iq, eE, ir, c9, is, eF int32
	var it, eG, eH, bU, a6, P, Q, iu, eI, iv, iw, da, ix, iy, bV, iz int32
	var iA, bW, iB, iC, eJ, iD, eK, db, az, iE, iF, eL, iG, bX, iH, dc int32
	var iI, iJ, iK, iL, iM, bY, iN, iO, iP, iQ, am, bm, bZ, eM, iR, iS int32
	var iT, iU, iV, iW, iX, dd, iY, iZ, eN, aF, eO, i0, i1, i2, i3, i4 int32
	var i5, eP, eQ, i6, i7, i8, de, i9, df, ja, jb, eR, eS, jc, jd, je int32
	var jf, jg, jh, b0, ji, jj, jk, jl, jm, dg, jn, eT, eU, dh, V, jo int32
	var W, jp, eV, aA, eW, eX, aB, aG, X, an, di, jq, jr, js, eY, eZ int32
	var e0, jt, bn, b1, ju, jv, jw, a7, jx, jy, jz, e1, jA, b2, bo, jB int32
	var jC, jD, b3, b4, b5, b6, b7, b8, b9, jE, dj, jF, jG, jH, jI, jJ int32
	var a8, jK, jL, jM, jN, jO, jP, ca, dk, dl, dm, e2, e3, jQ, jR, jS int32
	var jT, jU, jV, jW, dn, jX, jY, do, aC, dp, jZ, e4, j0, j1, dq, j2 int32
	var j3, dr, j4, j5, e5, j6, j7, e6, e7, j8, j9, ka, kb, kc, kd, a9 int32
	var ke, kf, kg, kh, ki, e8, kj, kk, kl, km, kn, e9, ko, kp, ds, cb int32
	var kq, kr, ks, kt, ku, kv, kw, fa, kx, ky, fb, kz, fc, kA, kB, kC int32
	var kD, kE, kF, kG, kH, fd, kI, kJ, kK, kL, kM, dt, bp, bq, br, bs int32
	var bt, bu, kN, fe, kO, kP, kQ, kR, kS, du, kT, kU, kV, cc, dv, ff int32
	var kW, kX, kY, kZ, k0, k1, k2, dw, k3, k4, bv, dx, k5, cd, ba, k6 int32
	var ce, k7, fg, k8, k9, fh, la, dy, lb, fi, lc, ld, le, fj, fk, lf int32
	var lg, lh, li, lj, lk, dz, ll, lm, ln, fl, lo, cf, lp, fm, fn, fo int32
	var dA, ad, fp, ae, af, lq, fq, dB, lr, bb, ls, cg, ch, lt, lu, ci int32
	var dC, bc, ai, lv, cj, fr, fs, ft, fu, fv, bw, bd, lw, lx, ck, ly int32
	var lz, lA, cl, lB, cm, fw, fx, dD, bx, by, lC, fy, lD, lE, lF, lG int32
	var lH, dE, lI, lJ, lK, cn, dF, fz, lL, lM, lN, lO, lP, lQ, lR, dG int32
	var lS, lT, bz, dH, lU, co, be, lV, cp, lW, fA, lX, lY, fB, lZ, dI int32
	var l2, fC, l3, l4, l5, fD, fE, l6, l7, l8, l9, ma, mb, dJ, mc, md int32
	var me, fF, mf, cq, mg, fG, fH, aH, aI, aJ, aK, aL, aM, mh, mi, cr int32
	var mj, mk, ml, cs, mm, mn, ct, mo, mp, mq, cu, mr, fI, fJ, aN, aO int32
	var aP, aQ, aR, aS, ms, mt, cv, mu, mv, mw, cw, mx, my, cx, mz, mA int32
	var mB, cy, mC, fK, fL, aT, aU, aV, aW, aX, aY, mD, mE, cz, mF, mG int32
	var mH, cA, mI, mJ, cB, mK, mL, mM, cC, mN, fM, fN, bA, fO, dK, fP int32
	var Y, Z, mO, mP, mQ, bB, dL, fQ, fR, fS, fT, fU, fV, aD, aZ, bf int32
	var aj, mR, mS, cD, mT, mU, mV, dM, mW, cE, mX, fW, fX, dN, mY, bC int32
	var mZ, m0, m1, m2, m3, bD, m4, m5, m6, m7, m8, bg, fY, dO, fZ, dP int32
	var m9, na, nb, nc, nd, ne, nf, dQ, ng, nh, f0, ni, cF, bh, nj, f1 int32
	var nk, nl, bE, nm, f2, nn, f3, f4, no, dR, dS, dT, np, nq, nr, cG int32
	var ns, f5, nt, nu, f6, nv, f7, f8, f9, ga, nw, nx, ny, nz, nA, nB int32
	var bF, nC, nD, nE, gb, nF, bG, nG, nH, nI, gc, nJ, gd, nK, cH, ao int32
	var bH, nL, nM, nN, a0, nO, nP, cI, nQ, ge, nR, nS, nT, nU, nV, dU int32
	var nW, nX, nY, a1, a2, gf, nZ, n0, n1, n2, n3, n4, n5, cJ, n6, gg int32
	var bi, n7, cK, dV, n8, gh, n9, oa, aa, ob, gi, oc, od, gj, oe, of int32
	var cL, og, oh, gk, oi, gl, dW, oj, ok, gm, ol, dX, om, gn, gp, on int32
	var oo, op, gq, cM, oq, dY, dZ, d0, d1, or, os, ot, ou, ov, ow, d2 int32
	var ox, oy, oz, gr, oA, bj, oB, oC, cN, oD, oE, oF, bI, oG, gs, bJ int32
	var oH, oI, oJ, cO, d3, d4, cP, cQ, oK, gt, d5, d6, d7, oL, ab, ac int32
	var gu, ap, aq, ar, U, cR, as, at, au, oM, oN, cS, oO, oP, oQ, d8 int32
	var oR, cT, oS, oT, oU, a3, aE, oV, gv, oW, oX, oY, oZ, o0, o1, gw int32
	var cU, o2, gx, cV, o3, o4, o5, d9, gy, w, t, T, R, C, S, u int32
	var A, D, E, F, o6, o7, cW, o8, gz, o9, pa, bK, bk, bL, pb, gA int32
	var pc, pd, pe, gB, pf, bM, gC, pg, ph, ea, eb, gD, pi, ec, pj, pk int32
	var pl, gE, ed, cX, cY, pm, pn, cZ, po, pp, pq, ee, pr, x, y, G int32
	var H, I, J, v, K, L, N, O, ps, ef, gF, gG, eg, c0, pt, pu int32
	var pv, gH, pw, gI, px, gJ, gK, av, aw, py, g, h, i, j, k, l int32
	var n, o, p, q, r, pz, pA, pB, pC, pD, pE, ak, pF, pG, pH int32
	var gL int64
	_, _ = hG, j5
	al = 0
	gM = m.G1
	if gM == 2 {
		goto F
	}
	c = l0
	d = l1
	eh = al
	bN = al
	bO = al
	ei = al
	ej = al
	a4 = al
	ax = al
	z = al
G:
	g1 = m.G1
	if g1 == 2 {
		goto H
	}
	f = al
I:
	g8 = m.G1
	if g8 == 0 {
		goto J
	}
	c1 = eh
	e = ei
	s = ej
K:
	ha = m.G1
	if ha == 0 {
		goto L
	}
	bP = c1
M:
	hc = m.G1
	em = 0
	if base.B2i32(hc == em)|base.B2i32(f == em) != 0 {
		goto N
	}
	c2 = bP
O:
	hf = m.G1
	if hf != 0 {
		goto P
	}
	a5 = c2 - 1
Q:
	hg = m.G1
	if hg == 0 {
		goto R
	}
	bQ = bN
	B = bO
S:
	hi = m.G1
	if hi == 0 {
		goto T
	}
	bl = bQ
U:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(f == 1) != 0 {
		goto V
	}
	ay = a4
W:
	hU = m.G1
	if hU == 0 {
		goto X
	}
	bS = a5
	c8 = bl
Y:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(f == 2) != 0 {
		goto Z
	}
	c9 = ax
aa:
	is = m.G1
	if is == 0 {
		goto ab
	}
	eG = bS
	eH = c8
ac:
	bU = eG
	a6 = eH
	P = ay
	Q = c9
i:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(f == 3) != 0 {
		goto ad
	}
	da = bU
ae:
	ix = m.G1
	if ix == 0 {
		goto af
	}
	bV = da
ag:
	iz = m.G1
	if iz == 0 {
		goto ah
	}
	bW = bV
ai:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(f == 4) != 0 {
		goto aj
	}
ak:
	eJ = bW
al:
	iD = m.G1
	if iD == 0 {
		goto am
	}
	db = eJ
	az = a6
an:
	iE = m.G1
	if iE == 0 {
		goto ao
	}
	bX = db
ap:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(f == 5) != 0 {
		goto aq
	}
ar:
	jm = m.G1
	if jm == 0 {
		goto as
	}
	eT = bX
	eU = az
at:
	dh = eT
	V = eU
j:
	jo = m.G1
	if jo != 0 {
		goto au
	}
	W = V&31 - 1
av:
	jp = m.G1
	if jp == 0 {
		goto aw
	}
	aA = W
	eW = B
	eX = P
	aB = z
ax:
	aG = V
	X = eW
	an = eX
	di = Q
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jq = m.G1
	if jq == 0 {
		goto az
	}
	bn = aG
	b1 = di
aA:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(f == 6) != 0 {
		goto aB
	}
	a7 = b1
aC:
	jx = m.G1
	if jx|a7 == 0 {
		goto aD
	}
	jz = m.G1
	if jz == 0 {
		goto aE
	}
	b2 = aA
	bo = s
aF:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(f == 7) != 0 {
		goto aG
	}
aH:
	jD = m.G1
	if jD == 0 {
		x = c
		y = d
		G = b2
		H = bn
		I = f
		J = X
		v = e
		K = bo
		L = an
		N = a7
		O = aB
		goto b
	}
	b3 = b2
	b4 = bn
	b5 = X
	b6 = bo
	b7 = an
	b8 = a7
	b9 = aB
aI:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(f == 8) != 0 {
		goto aJ
	}
aK:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(f == 9) != 0 {
		goto aL
	}
aM:
	kM = m.G1
	if kM == 0 {
		goto aN
	}
	dt = b3
	bp = b4
	bq = b5
	br = b6
	bs = b7
	bt = b8
	bu = b9
aO:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(f == 10) != 0 {
		goto aP
	}
	cf = dt
aQ:
	lp = m.G1
	if lp == 0 {
		goto aR
	}
	fn = cf
	fo = bp
	dA = bq
	ad = br
	fp = bs
	ae = bt
	af = bu
aS:
	lq = m.G1
	if lq == 0 {
		goto aT
	}
	ci = fn
	dC = fo
	bc = dA
	ai = fp
aU:
	lv = m.G1
	if lv == 0 {
		goto aV
	}
	fs = ci
	ft = dC
	fu = bc
aW:
	fv = fs
	bw = ft
	bd = fu
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lw = m.G1
	if lw == 0 {
		goto aY
	}
	ck = fv
aZ:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(f == 11) != 0 {
		goto a0
	}
	cl = ck
a1:
	lB = m.G1
	if lB == 0 {
		goto a2
	}
	dD = cl
	bx = bw
	by = bd
a3:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(f == 12) != 0 {
		goto a4
	}
	cq = dD
a5:
	mg = m.G1
	if mg == 0 {
		goto a6
	}
	fH = cq
	aH = bx
	aI = by
	aJ = ad
	aK = ai
	aL = ae
	aM = af
a7:
	mh = m.G1
	if mh == 0 {
		goto a8
	}
	cr = fH
a9:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(f == 13) != 0 {
		goto ba
	}
	cs = cr
bb:
	mm = m.G1
	if mm == 0 {
		goto bc
	}
	ct = cs
bd:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(f == 14) != 0 {
		goto be
	}
	cu = ct
bf:
	mr = m.G1
	if mr == 0 {
		goto bg
	}
	fJ = cu
	aN = aH
	aO = aI
	aP = aJ
	aQ = aK
	aR = aL
	aS = aM
bh:
	ms = m.G1
	if ms == 0 {
		goto bi
	}
	cv = fJ
bj:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(f == 15) != 0 {
		goto bk
	}
	cw = cv
bl:
	mx = m.G1
	if mx == 0 {
		goto bm
	}
	cx = cw
bn:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(f == 16) != 0 {
		goto bo
	}
	cy = cx
bp:
	mC = m.G1
	if mC == 0 {
		goto bq
	}
	fL = cy
	aT = aN
	aU = aO
	aV = aP
	aW = aQ
	aX = aR
	aY = aS
br:
	mD = m.G1
	if mD == 0 {
		goto bs
	}
	cz = fL
bt:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(f == 17) != 0 {
		goto bu
	}
	cA = cz
bv:
	mI = m.G1
	if mI == 0 {
		goto bw
	}
	cB = cA
bx:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(f == 18) != 0 {
		goto by
	}
	cC = cB
bz:
	mN = m.G1
	if mN == 0 {
		goto bA
	}
	fN = cC
	bA = aT
	fO = aU
	dK = aV
	fP = aW
	Y = aX
	Z = aY
bB:
	mO = m.G1
	if mO == 0 {
		goto bC
	}
	fR = fN
	fS = bA
	fT = fO
	fU = fP
bD:
	fV = fR
	aD = fS
	aZ = fT
	bf = dK
	aj = fU
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mR = m.G1
	if mR == 0 {
		goto bF
	}
	cD = fV
bG:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(f == 19) != 0 {
		goto bH
	}
	dM = cD
bI:
	mW = m.G1
	if mW != 0 {
		goto bJ
	}
	cE = base.B2i32(dM == 0)
bK:
	mX = m.G1
	if mX == 0 {
		goto bL
	}
	dN = cE
bM:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(f == 20) != 0 {
		goto bN
	}
	bG = bf
bO:
	nG = m.G1
	if nG == 0 {
		goto bP
	}
	cH = dN
	ao = aD
	bH = bG
bQ:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(f == 21) != 0 {
		goto bR
	}
	a0 = aZ
bS:
	nO = m.G1
	if nO == 0 {
		goto bT
	}
	cI = cH
bU:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(f == 22) != 0 {
		goto bV
	}
	bj = bH
bW:
	oB = m.G1
	if oB == 0 {
		goto bX
	}
	cN = cI
bY:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(f == 23) != 0 {
		goto bZ
	}
	bI = aj
b0:
	oG = m.G1
	if oG == 0 {
		goto b1
	}
	bJ = cN
b2:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(f == 24) != 0 {
		goto b3
	}
b4:
	oJ = m.G1
	if oJ == 0 {
		x = c
		y = d
		G = bJ
		H = ao
		I = f
		J = a0
		v = e
		K = bj
		L = bI
		N = Y
		O = Z
		goto b
	}
	cO = bJ
	d3 = ao
	d4 = a0
	cP = bj
	cQ = bI
b5:
	oK = m.G1
	if oK == 0 {
		goto b6
	}
	d6 = d3
	d7 = d4
b7:
	oL = m.G1
	if oL == 0 {
		w = c
		t = d
		T = cO
		R = d6
		C = f
		S = d7
		u = e
		A = cP
		D = cQ
		E = Y
		F = Z
		goto c
	}
	ab = c
	ac = d
	gu = cO
	ap = d6
	aq = f
	ar = d7
	U = e
	cR = cP
	as = cQ
	at = Y
	au = Z
b8:
	oM = m.G1
	if oM == 0 {
		goto b9
	}
	cS = gu
ca:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(aq == 25) != 0 {
		goto cb
	}
	d8 = cS
cc:
	oR = m.G1
	if oR != 0 {
		goto cd
	}
	cT = base.B2i32(d8 == 0)
ce:
	oS = m.G1
	if oS == 0 {
		goto cf
	}
	a3 = cT
	aE = cR
cg:
	oV = m.G1
	if a3 != 0 {
		goto ch
	}
	gv = 1
ci:
	if gv != 0 {
		goto cj
	}
ck:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(aq == 27) != 0 {
		goto cl
	}
cm:
	o1 = m.G1
	if o1 == 0 {
		x = ab
		y = ac
		G = a3
		H = ap
		I = aq
		J = ar
		v = U
		K = aE
		L = as
		N = at
		O = au
		goto b
	}
	gw = a3
	cU = aE
cn:
	o2 = m.G1
	if o2 == 0 {
		goto co
	}
	cV = gw
cp:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(aq == 28) != 0 {
		goto cq
	}
cr:
	o5 = m.G1
	if o5 == 0 {
		goto cs
	}
	gy = cV
ct:
	w = ab
	t = ac
	T = gy
	R = ap
	C = aq
	S = ar
	u = U
	A = cU
	D = as
	E = at
	F = au
c:
	o6 = m.G1
	if o6 == 0 {
		goto cu
	}
	cW = T
cv:
	o8 = m.G1
	if o8 == 0 {
		goto cw
	}
	bK = cW
	bk = R
	bL = S
cx:
	pb = m.G1
	if bK != 0 {
		goto cy
	}
	gA = 1
cz:
	if gA != 0 {
		goto cA
	}
	ec = bK
cB:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(C == 30) != 0 {
		goto cC
	}
	gE = ec
cD:
	ed = gE
	cX = bk
	cY = bL
k:
	pm = m.G1
	if pm == 0 {
		goto cE
	}
	cZ = ed
cF:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(C == 31) != 0 {
		goto cG
	}
	ee = cZ
cH:
	pr = m.G1
	if base.B2i32(pr == 0)&base.B2i32(ee != 2) != 0 {
		av = u
		aw = A
		goto d
	}
	x = w
	y = t
	G = ee
	H = cX
	I = C
	J = cY
	v = u
	K = A
	L = D
	N = E
	O = F
b:
	ps = m.G1
	if ps == 0 {
		goto cI
	}
	eg = H
	c0 = K
cJ:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(I == 32) != 0 {
		goto cK
	}
	gH = x
cL:
	pw = m.G1
	if pw == 0 {
		goto cM
	}
	gK = c0
cN:
	av = v
	aw = gK
d:
	py = m.G1
	if py == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 40
	gQ = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(ag)))
	gS = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	gV = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	gW = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	gX = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	gY = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	gZ = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	g0 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	c = gR
	d = g0
	eh = gS
	bN = gT
	bO = gU
	ei = gV
	ej = gW
	a4 = gX
	ax = gY
	z = gZ
	goto G
a:
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = r
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD + 4
	pE = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = g
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(ak)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(ak)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(ak)+36)) = q
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH + 40
	m.StepsLeft = b
	return 0
H:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	f = g7
	goto I
J:
	g9 = m.G0
	ek = g9 - 48
	m.G0 = ek
	el = 0
	c1 = base.B2i32(c == el)
	e = ek
	s = el
	goto K
L:
	if c1 != 0 {
		av = e
		aw = s
		goto d
	}
	if c&3 != 0 {
		av = e
		aw = s
		goto d
	}
	hb = *(*int32)(unsafe.Add(a, uint32(d)))
	bP = hb
	goto M
N:
	m.StepsLeft = b - 1
	hd = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		g = c
		h = d
		i = bP
		j = bN
		k = bO
		l = e
		n = s
		o = a4
		p = ax
		q = z
		r = 0
		goto a
	}
	c2 = hd
	goto O
P:
	a5 = c2
	goto Q
R:
	switch a5 {
	case 0:
		av = e
		aw = s
		goto d
	case 1:
		x = c
		y = d
		G = a5
		H = bN
		I = f
		J = bO
		v = e
		K = s
		L = a4
		N = ax
		O = z
		goto b
	default:
	}
	en = d + 8
	hh = *(*int32)(unsafe.Add(a, uint32(en)))
	bQ = hh
	B = en
	goto S
T:
	if bQ != 0 {
		bU = a5
		a6 = bQ
		P = a4
		Q = ax
		goto i
	}
	bl = d + 12
	goto U
V:
	c3 = 0
	hk = m.G1
	if hk == 2 {
		goto cP
	}
	ep = c3
	c4 = c3
cQ:
	hr = m.G1
	if hr == 2 {
		goto cR
	}
	c5 = c3
cS:
	hy = m.G1
	if hy == 0 {
		goto cT
	}
	bR = ep
cU:
	hA = m.G1
	eq = 0
	if base.B2i32(hA == eq)|base.B2i32(c5 == eq) != 0 {
		goto cV
	}
	ah = bR
cW:
	hD = m.G1
	if hD == 0 {
		goto cX
	}
	c6 = c4
cY:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(c5 == 1) != 0 {
		goto cZ
	}
c0:
	hI = m.G1
	if hI == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ex = 1
	hT = m.G1
	if hT == ex {
		g = c
		h = d
		i = a5
		j = bl
		k = B
		l = e
		n = s
		o = a4
		p = ax
		q = z
		r = ex
		goto a
	}
	ay = ew
	goto W
cP:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 8
	ho = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(eo)))
	hq = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	ep = hp
	c4 = hq
	goto cQ
m:
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = eu
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 4
	hP = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = es
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = et
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 8
	ew = 0
	goto l
cR:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	c5 = hx
	goto cS
cT:
	hz = *(*int32)(unsafe.Add(a, _consts[36]))
	bR = hz
	goto cU
cV:
	m.StepsLeft = b - 1
	hB = Fn5614(m, bR, 8, 40)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		es = bR
		et = c4
		eu = 0
		goto m
	}
	ah = hB
	goto cW
cX:
	*(*int64)(unsafe.Add(a, uint32(ah+12))) = 2
	hE = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = hE | 16777216
	c6 = ah + 16
	goto cY
cZ:
	m.StepsLeft = b - 1
	hG = Fn9379(m, c6, 27749872, 0)
	a = m.M
	b = m.StepsLeft
	er = 1
	hH = m.G1
	if hH == er {
		es = ah
		et = c6
		eu = er
		goto m
	}
	goto c0
c1:
	hJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = hJ | 32768
	m.StepsLeft = b - 1
	Fn5620(m, ah)
	a = m.M
	b = m.StepsLeft
	ew = ah
	goto l
X:
	*(*int32)(unsafe.Add(a, uint32(bl))) = ay
	if ay == 0 {
		goto n
	}
	if ay&3 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ay+4))) = 0
n:
	hV = *(*int32)(unsafe.Add(a, uint32(bl)))
	c7 = hV + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = c7
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(d+28))))
	hW = base.B2i32(ey != 1)
	if ey != 1 {
		bU = hW
		a6 = c7
		P = ay
		Q = ax
		goto i
	}
	bS = d + 24
	c8 = c7
	goto Y
Z:
	ez = 0
	hY = m.G1
	if hY == 2 {
		goto c2
	}
	bT = ez
c3:
	h5 = m.G1
	h6 = m.G1
	if h6 == 2 {
		goto c4
	}
	eA = ez
c5:
	if base.B2i32(h5 == 0)|base.B2i32(eA == 0) != 0 {
		goto c6
	}
	eC = bT
c7:
	ig = m.G1
	if ig == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ir = m.G1
	if ir == 1 {
		g = c
		h = d
		i = bS
		j = c8
		k = B
		l = e
		n = s
		o = ay
		p = ax
		q = z
		r = 2
		goto a
	}
	c9 = eE
	goto aa
c2:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	bT = h4
	goto c3
c9:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = eB
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	eD = 4
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + eD
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = bT
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + eD
	eE = 0
	goto o
c4:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	eA = ic
	goto c5
c6:
	eB = 0
	m.StepsLeft = b - 1
	id = Fn3976(m, eB, bT)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		goto c9
	}
	eC = id
	goto c7
c8:
	eE = eC
	goto o
ab:
	*(*int32)(unsafe.Add(a, uint32(bS))) = c9
	eF = d + 8
	it = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = eF
	eH = it
	goto ac
ad:
	eI = 1
	m.StepsLeft = b - 1
	iv = Fn9398(m, a6, c, eI)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == eI {
		g = c
		h = d
		i = bU
		j = a6
		k = B
		l = e
		n = s
		o = P
		p = Q
		q = z
		r = 3
		goto a
	}
	da = iv
	goto ae
af:
	if da != 0 {
		av = e
		aw = s
		goto d
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(d+29))))
	bV = iy
	goto ag
ah:
	if bV != 0 {
		eJ = bV
		goto al
	}
	iA = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bW = iA
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5618(m, bW, c)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		g = c
		h = d
		i = bW
		j = a6
		k = B
		l = e
		n = s
		o = P
		p = Q
		q = z
		r = 4
		goto a
	}
	goto ak
am:
	eK = *(*int32)(unsafe.Add(a, uint32(c)))
	db = base.B2i32(eK&31 != 26)
	az = eK
	goto an
ao:
	if db == 0 {
		goto da
	}
db:
	eL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	iG = base.B2i32(eL&67633150 == 0)
	if eL&67633150 == 0 {
		dh = iG
		V = az
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 0
	bX = e + 36
	goto ap
da:
	iF = base.B2i32(az&127002 != 53274)
	if az&127002 != 53274 {
		dh = iF
		V = az
		goto j
	}
	goto db
aq:
	dc = 0
	iI = m.G1
	if iI == 2 {
		goto dc
	}
	am = c
	bm = 4005
	bZ = bX
	eM = dc
dd:
	iR = m.G1
	if iR == 2 {
		goto de
	}
	dd = dc
df:
	iY = m.G1
	if iY == 0 {
		goto dg
	}
	aF = eM
	eO = dc
dh:
	i0 = m.G1
	if i0 == 0 {
		goto di
	}
dj:
	i5 = m.G1
	eP = 0
	if base.B2i32(i5 == eP)|base.B2i32(dd == eP) != 0 {
		goto dk
	}
dl:
	i7 = m.G1
	if i7 == 0 {
		goto p
	}
q:
	i8 = m.G1
	if i8 == 0 {
		goto dm
	}
	de = bm
dn:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(dd == 1) != 0 {
		goto do
	}
p:
	jb = m.G1
	if jb == 0 {
		goto dp
	}
r:
	jl = m.G1
	if jl == 1 {
		g = c
		h = d
		i = bX
		j = az
		k = B
		l = e
		n = s
		o = P
		p = Q
		q = z
		r = 5
		goto a
	}
	goto ar
dc:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 16
	iM = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(bY)))
	iO = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	am = iN
	bm = iO
	bZ = iP
	eM = iQ
	goto dd
s:
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = eS
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 4
	jh = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = am
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = eR
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = aF
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 16
	goto r
de:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	dd = iX
	goto df
dg:
	iZ = m.G0
	eN = iZ - 16
	m.G0 = eN
	aF = eN
	eO = base.B2i32(am == 0)
	goto dh
di:
	if eO != 0 {
		goto e
	}
	if am&3 != 0 {
		goto e
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if i1&30 != 2 {
		goto e
	}
	gL = *(*int64)(unsafe.Add(a, uint32(am+80)))
	if gL == 0 {
		goto dq
	}
	m.StepsLeft = b - 1
	i4 = Fn4373(m, gL)
	a = m.M
	b = m.StepsLeft
	if i4 == 0 {
		goto q
	}
e:
	goto dj
dq:
	i2 = *(*int32)(unsafe.Add(a, _consts[24]))
	if i2 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	i3 = Fn8341(m)
	a = m.M
	b = m.StepsLeft
	if i3 != 0 {
		goto e
	}
	goto q
dk:
	eQ = 1
	m.StepsLeft = b - 1
	Fn10665(m, am, bm, bZ, eQ)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == eQ {
		eR = bm
		eS = 0
		goto s
	}
	goto dl
dm:
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = am
	de = aF + 4
	goto dn
do:
	df = 1
	m.StepsLeft = b - 1
	Fn10665(m, am, 4959, de, df)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == df {
		eR = de
		eS = df
		goto s
	}
	goto p
dp:
	m.G0 = aF + 16
	goto r
as:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if dg != 0 {
		x = c
		y = d
		G = dg
		H = az
		I = f
		J = B
		v = e
		K = s
		L = P
		N = Q
		O = z
		goto b
	}
	jn = *(*int32)(unsafe.Add(a, uint32(c)))
	eT = dg
	eU = jn
	goto at
au:
	W = dh
	goto av
aw:
	switch W {
	case 0, 3, 4, 5, 9, 19:
		w = c
		t = d
		T = W
		R = V
		C = f
		S = B
		u = e
		A = s
		D = P
		E = Q
		F = z
		goto c
	default:
		b3 = W
		b4 = V
		b5 = B
		b6 = s
		b7 = P
		b8 = Q
		b9 = z
		goto aI
	case 6:
	case 7:
		ab = c
		ac = d
		gu = W
		ap = V
		aq = f
		ar = B
		U = e
		cR = s
		as = P
		at = Q
		au = z
		goto b8
	case 8:
		fN = W
		bA = V
		fO = B
		dK = s
		fP = P
		Y = Q
		Z = z
		goto bB
	case 11:
		fn = W
		fo = V
		dA = B
		ad = s
		fp = P
		ae = Q
		af = z
		goto aS
	case 12:
		fL = W
		aT = V
		aU = B
		aV = s
		aW = P
		aX = Q
		aY = z
		goto br
	case 13:
		fH = W
		aH = V
		aI = B
		aJ = s
		aK = P
		aL = Q
		aM = z
		goto a7
	case 14:
		fJ = W
		aN = V
		aO = B
		aP = s
		aQ = P
		aR = Q
		aS = z
		goto bh
	case 25:
		dt = W
		bp = V
		bq = B
		br = s
		bs = P
		bt = Q
		bu = z
		goto aO
	}
	eV = 0
	aA = c + 12
	eW = eV
	eX = eV
	aB = c + 20
	goto ax
az:
	if aG&8192 == 0 {
		goto dr
	}
	eY = base.B2i32(uint32(int32(uint32(aG)>>15)&127) <= uint32(X))
	if uint32(int32(uint32(aG)>>15)&127) <= uint32(X) {
		w = c
		t = d
		T = aA
		R = eY
		C = f
		S = X
		u = e
		A = s
		D = an
		E = aA
		F = aB
		goto c
	}
	eZ = eY
	e0 = aA
ds:
	jt = *(*int32)(unsafe.Add(a, uint32(an+e0)))
	bn = eZ
	b1 = jt
	goto aA
dr:
	jr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if jr <= X {
		w = c
		t = d
		T = aA
		R = aG
		C = f
		S = X
		u = e
		A = s
		D = an
		E = di
		F = aB
		goto c
	}
	js = *(*int32)(unsafe.Add(a, uint32(aB)))
	eZ = aG
	e0 = js
	goto ds
aB:
	m.StepsLeft = b - 1
	jv = Fn8377(m, b1, d)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		g = c
		h = d
		i = aA
		j = bn
		k = X
		l = e
		n = s
		o = an
		p = b1
		q = aB
		r = 6
		goto a
	}
	a7 = jv
	goto aC
aD:
	jy = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = jy
	X = X + 1
	an = an + 4
	di = a7
	goto ay
aE:
	e1 = d + 16
	jA = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	b2 = e1
	bo = jA
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn8370(m, bo, 25284071, e)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		g = c
		h = d
		i = b2
		j = bn
		k = X
		l = e
		n = bo
		o = an
		p = a7
		q = aB
		r = 7
		goto a
	}
	goto aH
aJ:
	dj = 0
	jF = m.G1
	if jF == 2 {
		goto dt
	}
	ca = c
	dk = 25298709
	dl = 2088
	dm = 25169368
	e2 = dj
	e3 = dj
du:
	jQ = m.G1
	if jQ == 2 {
		goto dv
	}
	dn = dj
dw:
	jX = m.G1
	if jX == 0 {
		goto dx
	}
	aC = e2
	dp = e3
dy:
	jZ = m.G1
	e4 = 0
	if base.B2i32(jZ == e4)|base.B2i32(dn == e4) != 0 {
		goto dz
	}
	dq = ca
dA:
	j2 = m.G1
	if j2 == 0 {
		goto dB
	}
	dr = dq
dC:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(dn == 1) != 0 {
		goto dD
	}
dE:
	j7 = m.G1
	if j7 == 0 {
		goto dF
	}
t:
	kh = m.G1
	if kh == 1 {
		g = c
		h = d
		i = b3
		j = b4
		k = b5
		l = e
		n = b6
		o = b7
		p = b8
		q = b9
		r = 8
		goto a
	}
	goto aK
dt:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 24
	jJ = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = *(*int32)(unsafe.Add(a, uint32(a8)))
	jL = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	jM = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	jN = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	jO = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	jP = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ca = jK
	dk = jP
	dl = jL
	dm = jM
	e2 = jN
	e3 = jO
	goto du
u:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = e7
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 4
	kd = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = e6
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = dm
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = dp
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 24
	goto t
dv:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 4
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	dn = jW
	goto dw
dx:
	jY = m.G0
	do = jY - 272
	m.G0 = do
	aC = do
	dp = do + 16
	goto dy
dz:
	m.StepsLeft = b - 1
	j0 = Fn5800(m, dp, 256, ca)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		e6 = ca
		e7 = 0
		goto u
	}
	dq = j0
	goto dA
dB:
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = dq
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(aC))) = dm
	j3 = *(*int32)(unsafe.Add(a, _consts[37]))
	dr = j3
	goto dC
dD:
	m.StepsLeft = b - 1
	j5 = Fn12643(m, dr, 25390584, aC)
	a = m.M
	b = m.StepsLeft
	e5 = 1
	j6 = m.G1
	if j6 == e5 {
		e6 = dr
		e7 = e5
		goto u
	}
	goto dE
dF:
	m.G0 = aC + 272
	goto t
aL:
	e8 = 0
	kj = m.G1
	if kj == 2 {
		goto dG
	}
	ds = 25272575
	cb = e8
dH:
	kq = m.G1
	if kq == 2 {
		goto dI
	}
	fa = e8
dJ:
	kx = m.G1
	if kx == 0 {
		goto dK
	}
dL:
	kz = m.G1
	fc = 0
	if base.B2i32(kz == fc)|base.B2i32(fa == fc) != 0 {
		goto dM
	}
dN:
	kB = m.G1
	if kB == 0 {
		goto dO
	}
dP:
	kL = m.G1
	if kL == 1 {
		g = c
		h = d
		i = b3
		j = b4
		k = b5
		l = e
		n = b6
		o = b7
		p = b8
		q = b9
		r = 9
		goto a
	}
	goto aM
dG:
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km - 8
	kn = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(kn)))
	ko = *(*int32)(unsafe.Add(a, uint32(e9)))
	kp = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	ds = ko
	cb = kp
	goto dH
dQ:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = 0
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 4
	kH = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ds
	*(*int32)(unsafe.Add(a, uint32(fd)+4)) = cb
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + 8
	goto dP
dI:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 4
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	fa = kw
	goto dJ
dK:
	ky = m.G0
	fb = ky - 16
	m.G0 = fb
	*(*int32)(unsafe.Add(a, uint32(fb)+12)) = cb
	goto dL
dM:
	m.StepsLeft = b - 1
	Fn5076(m, ds, cb)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		goto dQ
	}
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn5079(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	fe = 0
	kO = m.G1
	if kO == 2 {
		goto dR
	}
	cc = c
	dv = d
	ff = fe
dS:
	kW = m.G1
	if kW == 2 {
		goto dT
	}
	dw = fe
dU:
	k3 = m.G1
	if k3 == 0 {
		goto dV
	}
	cd = dv
	ba = ff
dW:
	k6 = m.G1
	if k6 == 0 {
		goto dX
	}
	ce = cd
dY:
	k7 = m.G1
	fg = 0
	if base.B2i32(k7 == fg)|base.B2i32(dw == fg) != 0 {
		goto dZ
	}
d0:
	k9 = m.G1
	if k9 == 0 {
		goto v
	}
	fh = ce
d1:
	la = m.G1
	if la != 0 {
		goto d2
	}
	dy = ba + 4
d3:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(dw == 1) != 0 {
		goto d4
	}
v:
	ld = m.G1
	if ld == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lo = m.G1
	if lo == 1 {
		g = c
		h = d
		i = dt
		j = bp
		k = bq
		l = e
		n = br
		o = bs
		p = bt
		q = bu
		r = 10
		goto a
	}
	cf = fl
	goto aQ
dR:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 12
	kS = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(kS)))
	kT = *(*int32)(unsafe.Add(a, uint32(du)))
	kU = *(*int32)(unsafe.Add(a, uint32(du)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(du)+8))
	cc = kT
	dv = kU
	ff = kV
	goto dS
x:
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = fk
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 4
	lk = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = cc
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = fj
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = ba
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + 12
	fl = 0
	goto w
dT:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 4
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	dw = k2
	goto dU
dV:
	k4 = m.G0
	bv = k4 - 16
	m.G0 = bv
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = dx
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = dv
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = dx
	m.StepsLeft = b - 1
	k5 = Fn11447(m)
	a = m.M
	b = m.StepsLeft
	cd = base.B2i32(k5 == dx)
	ba = bv
	goto dW
dX:
	if cd != 0 {
		fh = cd
		goto d1
	}
	ce = ba + 4
	goto dY
dZ:
	m.StepsLeft = b - 1
	Fn5793(m, cc, 4038, ce)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		fj = ce
		fk = 0
		goto x
	}
	goto d0
d2:
	dy = fh
	goto d3
d4:
	m.StepsLeft = b - 1
	Fn5791(m, cc, 4038, dy)
	a = m.M
	b = m.StepsLeft
	fi = 1
	lc = m.G1
	if lc == fi {
		fj = dy
		fk = fi
		goto x
	}
	goto v
d5:
	le = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+4)))
	m.G0 = ba + 16
	fl = le
	goto w
aR:
	fm = base.B2i32(cf == 0)
	if cf == 0 {
		w = c
		t = d
		T = fm
		R = bp
		C = f
		S = bq
		u = e
		A = br
		D = bs
		E = bt
		F = bu
		goto c
	}
	x = c
	y = d
	G = fm
	H = bp
	I = f
	J = bq
	v = e
	K = br
	L = bs
	N = bt
	O = bu
	goto b
aT:
	fq = c + 20
	dB = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if dB&1 == 0 {
		goto d6
	}
	bb = fq
d7:
	ls = base.B2i32(bb == 0)
	if bb == 0 {
		w = c
		t = d
		T = ls
		R = dB
		C = f
		S = dA
		u = e
		A = ad
		D = bb
		E = ae
		F = af
		goto c
	}
	cg = dB & -2
	ch = *(*int32)(unsafe.Add(a, uint32(cg+4)))
	lt = base.B2i32(ch == 0)
	if ch == 0 {
		w = c
		t = d
		T = lt
		R = cg
		C = f
		S = ch
		u = e
		A = ad
		D = bb
		E = ae
		F = af
		goto c
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(cg+61))))
	ci = base.B2i32(lu&64 == 0)
	dC = cg
	bc = ch
	ai = bb
	goto aU
d6:
	lr = *(*int32)(unsafe.Add(a, uint32(fq)))
	bb = lr
	goto d7
aV:
	if ci != 0 {
		dD = ci
		bx = dC
		by = bc
		goto a3
	}
	cj = *(*int32)(unsafe.Add(a, uint32(bc)))
	fr = base.B2i32(cj == -1)
	if cj == -1 {
		w = c
		t = d
		T = fr
		R = cj
		C = f
		S = bc
		u = e
		A = ad
		D = ai
		E = ae
		F = af
		goto c
	}
	fs = fr
	ft = cj
	fu = bc + 4
	goto aW
aY:
	lx = *(*int32)(unsafe.Add(a, uint32(bw+ai)))
	ck = lx
	goto aZ
a0:
	m.StepsLeft = b - 1
	lz = Fn8377(m, ck, d)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		g = c
		h = d
		i = ck
		j = bw
		k = bd
		l = e
		n = ad
		o = ai
		p = ae
		q = af
		r = 11
		goto a
	}
	cl = lz
	goto a1
a2:
	if cl != 0 {
		x = c
		y = d
		G = cl
		H = bw
		I = f
		J = bd
		v = e
		K = ad
		L = ai
		N = ae
		O = af
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(bd)))
	fw = bd + 4
	fx = base.B2i32(cm == -1)
	if cm == -1 {
		w = c
		t = d
		T = fx
		R = cm
		C = f
		S = fw
		u = e
		A = ad
		D = ai
		E = ae
		F = af
		goto c
	}
	fv = fx
	bw = cm
	bd = fw
	goto aX
a4:
	fy = 0
	lD = m.G1
	if lD == 2 {
		goto d8
	}
	cn = c
	dF = d
	fz = fy
d9:
	lL = m.G1
	if lL == 2 {
		goto ea
	}
	dG = fy
eb:
	lS = m.G1
	if lS == 0 {
		goto ec
	}
	co = dF
	be = fz
ed:
	lV = m.G1
	if lV == 0 {
		goto ee
	}
	cp = co
ef:
	lW = m.G1
	fA = 0
	if base.B2i32(lW == fA)|base.B2i32(dG == fA) != 0 {
		goto eg
	}
eh:
	lY = m.G1
	if lY == 0 {
		goto y
	}
	fB = cp
ei:
	lZ = m.G1
	if lZ != 0 {
		goto ej
	}
	dI = be + 4
ek:
	l2 = m.G1
	if base.B2i32(l2 == 0)|base.B2i32(dG == 1) != 0 {
		goto el
	}
y:
	l4 = m.G1
	if l4 == 0 {
		goto em
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	mf = m.G1
	if mf == 1 {
		g = c
		h = d
		i = dD
		j = bx
		k = by
		l = e
		n = ad
		o = ai
		p = ae
		q = af
		r = 12
		goto a
	}
	cq = fF
	goto a5
d8:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 12
	lH = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(lH)))
	lI = *(*int32)(unsafe.Add(a, uint32(dE)))
	lJ = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	cn = lI
	dF = lJ
	fz = lK
	goto d9
A:
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = fE
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 4
	mb = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = cn
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = fD
	*(*int32)(unsafe.Add(a, uint32(dJ)+8)) = be
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 12
	fF = 0
	goto z
ea:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 4
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	dG = lR
	goto eb
ec:
	lT = m.G0
	bz = lT - 16
	m.G0 = bz
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = dH
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = dH
	m.StepsLeft = b - 1
	lU = Fn11447(m)
	a = m.M
	b = m.StepsLeft
	co = base.B2i32(lU == dH)
	be = bz
	goto ed
ee:
	if co != 0 {
		fB = co
		goto ei
	}
	cp = be + 4
	goto ef
eg:
	m.StepsLeft = b - 1
	Fn5793(m, cn, 4038, cp)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		fD = cp
		fE = 0
		goto A
	}
	goto eh
ej:
	dI = fB
	goto ek
el:
	m.StepsLeft = b - 1
	Fn5791(m, cn, 4038, dI)
	a = m.M
	b = m.StepsLeft
	fC = 1
	l3 = m.G1
	if l3 == fC {
		fD = dI
		fE = fC
		goto A
	}
	goto y
em:
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(be)+4)))
	m.G0 = be + 16
	fF = l5
	goto z
a6:
	fG = base.B2i32(cq == 0)
	if cq == 0 {
		w = c
		t = d
		T = fG
		R = bx
		C = f
		S = by
		u = e
		A = ad
		D = ai
		E = ae
		F = af
		goto c
	}
	x = c
	y = d
	G = fG
	H = bx
	I = f
	J = by
	v = e
	K = ad
	L = ai
	N = ae
	O = af
	goto b
a8:
	mi = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cr = mi
	goto a9
ba:
	m.StepsLeft = b - 1
	mk = Fn8377(m, cr, d)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		g = c
		h = d
		i = cr
		j = aH
		k = aI
		l = e
		n = aJ
		o = aK
		p = aL
		q = aM
		r = 13
		goto a
	}
	cs = mk
	goto bb
bc:
	if cs != 0 {
		x = c
		y = d
		G = cs
		H = aH
		I = f
		J = aI
		v = e
		K = aJ
		L = aK
		N = aL
		O = aM
		goto b
	}
	mn = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ct = mn
	goto bd
be:
	m.StepsLeft = b - 1
	mp = Fn8377(m, ct, d)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		g = c
		h = d
		i = ct
		j = aH
		k = aI
		l = e
		n = aJ
		o = aK
		p = aL
		q = aM
		r = 14
		goto a
	}
	cu = mp
	goto bf
bg:
	fI = base.B2i32(cu == 0)
	if cu == 0 {
		w = c
		t = d
		T = fI
		R = aH
		C = f
		S = aI
		u = e
		A = aJ
		D = aK
		E = aL
		F = aM
		goto c
	}
	x = c
	y = d
	G = fI
	H = aH
	I = f
	J = aI
	v = e
	K = aJ
	L = aK
	N = aL
	O = aM
	goto b
bi:
	mt = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cv = mt
	goto bj
bk:
	m.StepsLeft = b - 1
	mv = Fn8377(m, cv, d)
	a = m.M
	b = m.StepsLeft
	mw = m.G1
	if mw == 1 {
		g = c
		h = d
		i = cv
		j = aN
		k = aO
		l = e
		n = aP
		o = aQ
		p = aR
		q = aS
		r = 15
		goto a
	}
	cw = mv
	goto bl
bm:
	if cw != 0 {
		x = c
		y = d
		G = cw
		H = aN
		I = f
		J = aO
		v = e
		K = aP
		L = aQ
		N = aR
		O = aS
		goto b
	}
	my = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cx = my
	goto bn
bo:
	m.StepsLeft = b - 1
	mA = Fn8377(m, cx, d)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		g = c
		h = d
		i = cx
		j = aN
		k = aO
		l = e
		n = aP
		o = aQ
		p = aR
		q = aS
		r = 16
		goto a
	}
	cy = mA
	goto bp
bq:
	fK = base.B2i32(cy == 0)
	if cy == 0 {
		w = c
		t = d
		T = fK
		R = aN
		C = f
		S = aO
		u = e
		A = aP
		D = aQ
		E = aR
		F = aS
		goto c
	}
	x = c
	y = d
	G = fK
	H = aN
	I = f
	J = aO
	v = e
	K = aP
	L = aQ
	N = aR
	O = aS
	goto b
bs:
	mE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cz = mE
	goto bt
bu:
	m.StepsLeft = b - 1
	mG = Fn8377(m, cz, d)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		g = c
		h = d
		i = cz
		j = aT
		k = aU
		l = e
		n = aV
		o = aW
		p = aX
		q = aY
		r = 17
		goto a
	}
	cA = mG
	goto bv
bw:
	if cA != 0 {
		x = c
		y = d
		G = cA
		H = aT
		I = f
		J = aU
		v = e
		K = aV
		L = aW
		N = aX
		O = aY
		goto b
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cB = mJ
	goto bx
by:
	m.StepsLeft = b - 1
	mL = Fn8377(m, cB, d)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		g = c
		h = d
		i = cB
		j = aT
		k = aU
		l = e
		n = aV
		o = aW
		p = aX
		q = aY
		r = 18
		goto a
	}
	cC = mL
	goto bz
bA:
	fM = base.B2i32(cC == 0)
	if cC == 0 {
		w = c
		t = d
		T = fM
		R = aT
		C = f
		S = aU
		u = e
		A = aV
		D = aW
		E = aX
		F = aY
		goto c
	}
	x = c
	y = d
	G = fM
	H = aT
	I = f
	J = aU
	v = e
	K = aV
	L = aW
	N = aX
	O = aY
	goto b
bC:
	if bA&1040384 != 0 {
		goto en
	}
	mP = *(*int32)(unsafe.Add(a, uint32(c+16)))
	mQ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bB = mP
	dL = mQ
eo:
	fQ = base.B2i32(bB <= 0)
	if bB <= 0 {
		w = c
		t = d
		T = fQ
		R = bA
		C = f
		S = bB
		u = e
		A = dK
		D = dL
		E = Y
		F = Z
		goto c
	}
	fR = fQ
	fS = 0
	fT = bB
	fU = dL
	goto bD
en:
	bB = int32(uint32(bA)>>13) & 127
	dL = c + 16
	goto eo
bF:
	mS = *(*int32)(unsafe.Add(a, uint32(aD+aj)))
	cD = mS
	goto bG
bH:
	m.StepsLeft = b - 1
	mU = Fn8377(m, cD, d)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		g = c
		h = d
		i = cD
		j = aD
		k = aZ
		l = e
		n = bf
		o = aj
		p = Y
		q = Z
		r = 19
		goto a
	}
	dM = mU
	goto bI
bJ:
	cE = dM
	goto bK
bL:
	if cE != 0 {
		cO = cE
		d3 = aD
		d4 = aZ
		cP = bf
		cQ = aj
		goto b5
	}
	fW = *(*int32)(unsafe.Add(a, uint32(d+16)))
	fX = base.B2i32(fW == 0)
	if fW == 0 {
		x = c
		y = d
		G = fX
		H = aD
		I = f
		J = aZ
		v = e
		K = bf
		L = aj
		N = Y
		O = Z
		goto b
	}
	dN = fX
	goto bM
bN:
	bC = 0
	mZ = m.G1
	if mZ == 2 {
		goto ep
	}
	bg = c
	fY = bC
	dO = bC
	fZ = bC
	dP = bC
eq:
	m9 = m.G1
	if m9 == 2 {
		goto er
	}
	dQ = bC
es:
	ng = m.G1
	if ng == 0 {
		goto et
	}
	cF = fY
	bh = fZ
eu:
	nj = m.G1
	f1 = 0
	if base.B2i32(nj == f1)|base.B2i32(dQ == f1) != 0 {
		goto ev
	}
	bE = dO
ew:
	nm = m.G1
	if nm == 0 {
		goto ex
	}
	dS = cF
	dT = dP
ey:
	np = m.G1
	if np == 0 {
		goto ez
	}
	cG = bE
eA:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(dQ == 1) != 0 {
		goto eB
	}
eC:
	nu = m.G1
	if nu == 0 {
		goto eD
	}
	f6 = cG
eE:
	nv = m.G1
	if nv == 0 {
		goto eF
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	nF = m.G1
	if nF == 1 {
		g = c
		h = d
		i = dN
		j = aD
		k = aZ
		l = e
		n = bf
		o = aj
		p = Y
		q = Z
		r = 20
		goto a
	}
	bG = gb
	goto bO
ep:
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 - 20
	m3 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(m3)))
	m4 = *(*int32)(unsafe.Add(a, uint32(bD)))
	m5 = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	m6 = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	m7 = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	m8 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	bg = m4
	fY = m8
	dO = m7
	fZ = m5
	dP = m6
	goto eq
C:
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = ga
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 4
	nB = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bg
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = f7
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = f8
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = f9
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 20
	gb = 0
	goto B
er:
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc - 4
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	dQ = nf
	goto es
et:
	nh = m.G0
	f0 = nh - 16
	m.G0 = f0
	m.StepsLeft = b - 1
	ni = Fn7591(m, bg)
	a = m.M
	b = m.StepsLeft
	cF = ni
	bh = f0
	goto eu
ev:
	m.StepsLeft = b - 1
	nk = Fn9874(m, cF)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		f7 = cF
		f8 = dO
		f9 = dP
		ga = 0
		goto C
	}
	bE = nk
	goto ew
ex:
	f2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if f2&1040384 != 0 {
		goto eG
	}
	nn = *(*int32)(unsafe.Add(a, uint32(bg+16)))
	f3 = nn
eH:
	f4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if f4&8192 != 0 {
		goto eI
	}
	no = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	dR = no
eJ:
	dS = dR
	dT = base.B2i32(f3 == dR)
	goto ey
eG:
	f3 = int32(uint32(f2)>>13) & 127
	goto eH
eI:
	dR = int32(uint32(f4)>>15) & 127
	goto eJ
ez:
	if dT != 0 {
		f6 = bE
		goto eE
	}
	nq = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	nr = Fn9877(m, bg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = nr
	*(*int32)(unsafe.Add(a, uint32(bh))) = dS
	cG = nq
	goto eA
eB:
	m.StepsLeft = b - 1
	Fn5048(m, cG, 25355339, bh)
	a = m.M
	b = m.StepsLeft
	f5 = 1
	nt = m.G1
	if nt == f5 {
		f7 = dS
		f8 = cG
		f9 = dT
		ga = f5
		goto C
	}
	goto eC
eD:
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	m.G0 = bh + 16
	gb = f6
	goto B
bP:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+1)))
	if nH&32 != 0 {
		goto eK
	}
	nI = *(*int32)(unsafe.Add(a, uint32(bG+20)))
	gc = nI
eL:
	nJ = *(*int32)(unsafe.Add(a, uint32(gc+aD)))
	gd = d + 16
	nK = *(*int32)(unsafe.Add(a, uint32(gd)))
	cH = nJ
	ao = nK
	bH = gd
	goto bQ
eK:
	gc = bG + 12
	goto eL
bR:
	m.StepsLeft = b - 1
	nM = Fn8366(m, cH, ao)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		g = c
		h = d
		i = cH
		j = ao
		k = aZ
		l = e
		n = bH
		o = aj
		p = Y
		q = Z
		r = 21
		goto a
	}
	a0 = nM
	goto bS
bT:
	nP = *(*int32)(unsafe.Add(a, uint32(bH)))
	cI = nP
	goto bU
bV:
	ge = 0
	nR = m.G1
	if nR == 2 {
		goto eM
	}
	a1 = c
	a2 = cI
	gf = ge
eN:
	nZ = m.G1
	if nZ == 2 {
		goto eO
	}
	cJ = ge
eP:
	n6 = m.G1
	if n6 == 0 {
		goto eQ
	}
	cK = a1
	dV = gf
eR:
	n8 = m.G1
	gh = 0
	if base.B2i32(n8 == gh)|base.B2i32(cJ == gh) != 0 {
		goto eS
	}
	aa = cK
eT:
	ob = m.G1
	if ob == 0 {
		goto eU
	}
	cL = dV
eV:
	og = m.G1
	if og == 0 {
		goto eW
	}
	dW = a2
eX:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(cJ == 1) != 0 {
		goto eY
	}
	dX = dW
eZ:
	om = m.G1
	if dX != 0 {
		goto e0
	}
	gn = 1
e1:
	if gn == 0 {
		cM = aa
		goto g
	}
	gp = dX
e2:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(cJ == 2) != 0 {
		goto e3
	}
	gq = aa
e4:
	cM = gq
g:
	oq = m.G1
	if oq == 0 {
		goto e5
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	oA = m.G1
	if oA == 1 {
		g = c
		h = d
		i = cI
		j = ao
		k = a0
		l = e
		n = bH
		o = aj
		p = Y
		q = Z
		r = 22
		goto a
	}
	bj = gr
	goto bW
eM:
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU - 12
	nV = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(nV)))
	nW = *(*int32)(unsafe.Add(a, uint32(dU)))
	nX = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	nY = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	a1 = nW
	a2 = nY
	gf = nX
	goto eN
h:
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(os))) = d1
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov + 4
	ow = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = dY
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(d2)+8)) = d0
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz + 12
	gr = 0
	goto D
eO:
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 - 4
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	cJ = n5
	goto eP
eQ:
	if a1 == 0 {
		goto E
	}
	if a1&3 != 0 {
		goto E
	}
	bi = a1 + 4
f:
	n7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	cK = n7
	dV = bi
	goto eR
E:
	switch a1 {
	case 0:
		bi = 28506500
		goto f
	default:
	case 2:
		goto e6
	case 6:
		goto e7
	}
	if a1&1 != 0 {
		goto e8
	}
	gg = 28507996
e9:
	bi = gg
	goto f
e7:
	bi = 28506496
	goto f
e6:
	bi = 28506492
	goto f
e8:
	gg = 28506428
	goto e9
eS:
	m.StepsLeft = b - 1
	n9 = Fn10582(m, cK)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		dY = cK
		dZ = a2
		d0 = dV
		d1 = 0
		goto h
	}
	aa = n9
	goto eT
eU:
	gi = aa + 16
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if oc&32 != 0 {
		goto fa
	}
	gj = gi
fb:
	oe = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	m.StepsLeft = b - 1
	of = Fn12670(m, gj, 0, oe)
	a = m.M
	b = m.StepsLeft
	cL = of
	goto eV
fa:
	od = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = od
	goto fb
eW:
	if cL != 0 {
		gp = a2
		goto e2
	}
	m.StepsLeft = b - 1
	oh = Fn11447(m)
	a = m.M
	b = m.StepsLeft
	if oh == 0 {
		goto fc
	}
	gl = a2
fd:
	dW = gl
	goto eX
fc:
	if a2 == 0 {
		cM = aa
		goto g
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(a2+17))))
	oi = base.B2i32(gk != 1)
	if gk != 1 {
		cM = aa
		goto g
	}
	gl = oi
	goto fd
eY:
	m.StepsLeft = b - 1
	ok = Fn9506(m, aa)
	a = m.M
	b = m.StepsLeft
	gm = 1
	ol = m.G1
	if ol == gm {
		dY = aa
		dZ = dW
		d0 = cL
		d1 = gm
		goto h
	}
	dX = ok
	goto eZ
e0:
	gn = om
	goto e1
e3:
	m.StepsLeft = b - 1
	oo = Fn9652(m, aa)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		dY = aa
		dZ = gp
		d0 = cL
		d1 = 2
		goto h
	}
	gq = oo
	goto e4
e5:
	gr = cM
	goto D
bX:
	oC = *(*int32)(unsafe.Add(a, _consts[38]))
	cN = oC
	goto bY
bZ:
	m.StepsLeft = b - 1
	oE = Fn7610(m, c, cN)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		g = c
		h = d
		i = cN
		j = ao
		k = a0
		l = e
		n = bj
		o = aj
		p = Y
		q = Z
		r = 23
		goto a
	}
	bI = oE
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a0
	if bI != 0 {
		goto fe
	}
	gs = 25404212
ff:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = gs
	bJ = e + 16
	goto b2
fe:
	gs = 25351212
	goto ff
b3:
	m.StepsLeft = b - 1
	Fn8370(m, ao, 25208566, bJ)
	a = m.M
	b = m.StepsLeft
	oI = m.G1
	if oI == 1 {
		g = c
		h = d
		i = bJ
		j = ao
		k = a0
		l = e
		n = bj
		o = bI
		p = Y
		q = Z
		r = 24
		goto a
	}
	goto b4
b6:
	gt = d3 + 4
	d5 = d4 - 1
	if d5 != 0 {
		fV = cO
		aD = gt
		aZ = d5
		bf = cP
		aj = cQ
		goto bE
	}
	d6 = gt
	d7 = d5
	goto b7
b9:
	oN = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	cS = oN
	goto ca
cb:
	m.StepsLeft = b - 1
	oP = Fn8377(m, cS, ac)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == 1 {
		g = ab
		h = ac
		i = cS
		j = ap
		k = ar
		l = U
		n = cR
		o = as
		p = at
		q = au
		r = 25
		goto a
	}
	d8 = oP
	goto cc
cd:
	cT = d8
	goto ce
cf:
	if cT != 0 {
		gw = cT
		cU = cR
		goto cn
	}
	oT = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	a3 = base.B2i32(oU&64 == 0)
	aE = oT
	goto cg
ch:
	gv = oV
	goto ci
cj:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(aq == 26) != 0 {
		goto fg
	}
fh:
	oY = m.G1
	if oY == 0 {
		x = ab
		y = ac
		G = a3
		H = ap
		I = aq
		J = ar
		v = U
		K = aE
		L = as
		N = at
		O = au
		goto b
	}
	goto ck
fg:
	m.StepsLeft = b - 1
	Fn8370(m, aE, 25297417, 0)
	a = m.M
	b = m.StepsLeft
	oX = m.G1
	if oX == 1 {
		g = ab
		h = ac
		i = a3
		j = ap
		k = ar
		l = U
		n = aE
		o = as
		p = at
		q = au
		r = 26
		goto a
	}
	goto fh
cl:
	m.StepsLeft = b - 1
	Fn8370(m, aE, 25257130, 0)
	a = m.M
	b = m.StepsLeft
	o0 = m.G1
	if o0 == 1 {
		g = ab
		h = ac
		i = a3
		j = ap
		k = ar
		l = U
		n = aE
		o = as
		p = at
		q = au
		r = 27
		goto a
	}
	goto cm
co:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(U)+44)) = gx
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = ac
	*(*int32)(unsafe.Add(a, uint32(U)+36)) = gx
	cV = U + 36
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn5956(m, ab, 4006, cV)
	a = m.M
	b = m.StepsLeft
	o4 = m.G1
	if o4 == 1 {
		g = ab
		h = ac
		i = cV
		j = ap
		k = ar
		l = U
		n = cU
		o = as
		p = at
		q = au
		r = 28
		goto a
	}
	goto cr
cs:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+36)))
	if d9 != 0 {
		x = ab
		y = ac
		G = d9
		H = ap
		I = aq
		J = ar
		v = U
		K = cU
		L = as
		N = at
		O = au
		goto b
	}
	gy = d9
	goto ct
cu:
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(t+28))))
	cW = base.B2i32(o7 != 1)
	goto cv
cw:
	if cW != 0 {
		ed = cW
		cX = R
		cY = S
		goto k
	}
	gz = t + 24
	o9 = *(*int32)(unsafe.Add(a, uint32(gz)))
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(t+29))))
	bK = base.B2i32(pa != 1)
	bk = o9
	bL = gz
	goto cx
cy:
	gA = pb
	goto cz
cA:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(C == 29) != 0 {
		goto fi
	}
	gB = bK
fj:
	pf = m.G1
	if pf == 0 {
		goto fk
	}
	ec = gB
	goto cB
fi:
	m.StepsLeft = b - 1
	pd = Fn3996(m, bk, 2)
	a = m.M
	b = m.StepsLeft
	pe = m.G1
	if pe == 1 {
		g = w
		h = t
		i = bK
		j = bk
		k = bL
		l = u
		n = A
		o = D
		p = E
		q = F
		r = 29
		goto a
	}
	gB = pd
	goto fj
fk:
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = bM
	gC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if gC&8192 != 0 {
		goto fl
	}
	pg = *(*int32)(unsafe.Add(a, uint32(bM+12)))
	ph = *(*int32)(unsafe.Add(a, uint32(bM+20)))
	ea = pg
	eb = ph
fm:
	*(*int32)(unsafe.Add(a, uint32(eb+ea<<2-4))) = w
	gD = u + 36
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = gD
	pi = *(*int32)(unsafe.Add(a, uint32(gD)))
	ed = pi
	cX = eb
	cY = ea
	goto k
fl:
	ea = int32(uint32(gC)>>15) & 127
	eb = bM + 12
	goto fm
cC:
	m.StepsLeft = b - 1
	pk = Fn3996(m, bk, w)
	a = m.M
	b = m.StepsLeft
	pl = m.G1
	if pl == 1 {
		g = w
		h = t
		i = ec
		j = bk
		k = bL
		l = u
		n = A
		o = D
		p = E
		q = F
		r = 30
		goto a
	}
	gE = pk
	goto cD
cE:
	pn = *(*int32)(unsafe.Add(a, uint32(t+4)))
	cZ = pn
	goto cF
cG:
	m.StepsLeft = b - 1
	pp = m.T0[cZ].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	pq = m.G1
	if pq == 1 {
		g = w
		h = t
		i = cZ
		j = cX
		k = cY
		l = u
		n = A
		o = D
		p = E
		q = F
		r = 31
		goto a
	}
	ee = pp
	goto cH
cI:
	ef = 1
	gF = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if gF == 0 {
		av = v
		aw = ef
		goto d
	}
	gG = *(*int32)(unsafe.Add(a, uint32(gF+12)))
	if gG == 0 {
		av = v
		aw = ef
		goto d
	}
	eg = gG
	c0 = ef
	goto cJ
cK:
	m.StepsLeft = b - 1
	pu = Fn9395(m, eg, x, 0)
	a = m.M
	b = m.StepsLeft
	pv = m.G1
	if pv == 1 {
		g = x
		h = y
		i = G
		j = eg
		k = J
		l = v
		n = c0
		o = L
		p = N
		q = O
		r = 32
		goto a
	}
	gH = pu
	goto cL
cM:
	if gH == 0 {
		av = v
		aw = c0
		goto d
	}
	gI = 16
	px = *(*int32)(unsafe.Add(a, uint32(y+gI)))
	gJ = 1
	*(*uint8)(unsafe.Add(a, uint32(px+gI))) = uint8(gJ)
	gK = gJ
	goto cN
cO:
	m.G0 = av + 48
	m.StepsLeft = b
	return aw
}
func Fn8850(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, gO, gP, gQ, gR, gS, G, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, g6, g7, d, B, cI, av, ao, d5, O, by, V, aY int32
	var W, X, P, Q, R, g8, g9, ha, hb, hc, hd, he, j, hf, hg, d6 int32
	var i, hh, d7, d8, aZ, hi, hj, hk, hl, hm, a0, hn, ho, hp, hq, hr int32
	var bz, d9, ea, eb, ec, hs, ht, hu, hv, hw, hx, hy, bA, hz, hA, ed int32
	var ee, ef, cJ, hB, hC, a1, a2, a3, bB, hD, eg, bC, hE, eh, hF, hG int32
	var a4, hH, ei, aw, ej, hI, ek, bD, hJ, hK, el, hL, ax, hM, cK, hN int32
	var bE, hO, hP, cL, hQ, hR, em, hS, cM, cN, cO, cP, hT, hU, hV, hW int32
	var hX, hY, a5, hZ, h0, h1, en, h2, a6, h3, h4, eo, h5, e, h6, h7 int32
	var h8, ep, h9, ia, ib, ic, id, eq, ie, ig, bF, er, ih, cQ, ii, ij int32
	var ik, il, im, in, io, ip, es, iq, ir, cR, is, et, it, iu, cS, iv int32
	var iw, ix, iy, iz, iA, eu, iB, iC, iD, ev, iE, c, iF, iG, a7, iH int32
	var ay, ew, iI, iJ, a8, ex, cT, cU, bG, iK, iL, iM, iN, iO, iP, ey int32
	var iQ, iR, cV, bH, iS, iT, iU, iV, iW, iX, iY, cW, iZ, ez, i0, i1 int32
	var cX, i2, i3, eA, i4, eB, eC, i5, i6, i7, i8, i9, ja, eD, jb, jc int32
	var jd, je, jf, jg, a9, eE, jh, ji, eF, eG, bI, cY, cZ, c0, c1, jj int32
	var eH, eI, az, aA, aB, K, ap, L, aC, aD, S, jk, eJ, jl, eK, jm int32
	var eL, jn, jo, eM, eN, c2, ba, aE, aq, bb, bJ, eO, bK, bc, eP, c3 int32
	var jp, jq, eQ, bL, c4, bM, eR, c5, eS, eT, c6, jr, bd, be, bf, aF int32
	var bg, eU, bN, ad, ar, aG, Y, ae, af, js, bO, jt, eV, ju, jv, eW int32
	var eX, eY, eZ, jw, c7, jx, e0, e1, e2, e3, ag, bP, aH, Z, ah, aI int32
	var jy, jz, jA, aJ, jB, jC, bQ, jD, jE, e4, e5, e6, e7, jF, c8, c9 int32
	var e8, jG, jH, da, jI, jJ, bR, bS, aK, aL, jK, jL, jM, aM, jN, jO int32
	var bT, jP, jQ, jR, jS, jT, jU, jV, jW, bh, jX, jY, jZ, j0, j1, j2 int32
	var j3, e9, j4, j5, fa, j6, j7, j8, j9, ka, kb, kc, fb, kd, ke, kf int32
	var kg, kh, ki, kj, kk, fc, fd, fe, ff, kl, db, dc, fg, fh, fi, bi int32
	var bj, bk, aN, bl, bm, aO, km, bU, fj, fk, kn, ko, fl, kp, kq, fm int32
	var kr, fn, aP, bV, dd, fo, fp, de, ks, fq, fr, fs, ft, fu, fv, fw int32
	var ai, aj, ak, al, f, g, h, C, am, k, kt, fx, ku, bW, fy, kv int32
	var bX, fz, kw, df, fA, kx, aQ, bn, as, bY, D, ky, bZ, kz, fB, kA int32
	var kB, kC, kD, kE, dg, kF, kG, kH, dh, bo, di, kI, kJ, kK, kL, kM int32
	var kN, kO, dj, kP, kQ, b0, kR, fC, fD, kS, kT, b1, kU, kV, dk, kW int32
	var kX, fE, kY, fF, kZ, fG, fH, fI, k0, k1, k2, k3, k4, k5, dl, k6 int32
	var k7, k8, fJ, k9, fK, fL, la, lb, b2, lc, b3, ld, fM, le, lf, fN int32
	var fO, fP, lg, F, lh, li, lj, lk, b4, ll, b5, lm, dm, ln, b6, dn int32
	var do, lo, fQ, lp, lq, lr, ls, lt, dp, lu, lv, lw, dq, bp, dr, lx int32
	var ly, lz, lA, lB, lC, lD, ds, lE, lF, b7, lG, fR, fS, lH, lI, b8 int32
	var lJ, lK, dt, lL, lM, fT, lN, fU, lO, fV, fW, fX, lP, lQ, lR, lS int32
	var lT, lU, du, lV, lW, lX, fY, lY, fZ, dv, aR, an, lZ, f0, l2, l3 int32
	var f1, l4, l5, b9, l6, l7, dw, ca, l8, l9, ma, N, mb, mc, md, cb int32
	var me, bq, br, mf, mg, mh, f2, mi, mj, f3, dx, cc, cd, mk, f4, ml int32
	var mm, dy, mn, H, ce, at, au, mo, f5, mp, mq, f6, mr, ms, cf, mt int32
	var mu, mv, mw, mx, my, f7, mz, mA, bs, bt, mB, mC, mD, mE, mF, mG int32
	var mH, dz, mI, f8, mJ, f9, ga, mK, mL, dA, mM, cg, mN, mO, dB, mP int32
	var mQ, gb, mR, gc, mS, gd, ge, gf, mT, mU, mV, mW, mX, mY, gg, mZ int32
	var m0, m1, dC, m2, dD, m3, gh, m4, m5, m6, m7, m8, gi, m9, na, ch int32
	var gj, nb, nc, nd, ne, nf, ng, nh, gk, ni, nj, gl, bu, nk, nl, dE int32
	var gm, nm, dF, gn, dG, nn, gp, no, np, dH, nq, nr, ns, nt, nu, nv int32
	var nw, gq, nx, ny, nz, gr, nA, ci, nB, cj, gs, nC, nD, nE, nF, nG int32
	var aS, nH, nI, nJ, nK, nL, nM, bv, dI, ck, dJ, gt, gu, nN, nO, nP int32
	var nQ, nR, nS, nT, dK, nU, nV, aT, cl, cm, dL, nW, gv, gw, nX, nY int32
	var dM, nZ, n0, dN, n1, n2, gx, n3, gy, n4, gz, gA, gB, n5, n6, n7 int32
	var n8, n9, oa, aU, ob, oc, od, gC, oe, E, of, gD, og, oh, dO, gE int32
	var oi, gF, cn, aa, co, T, oj, ok, ol, aV, om, aW, dP, on, gG, dQ int32
	var oo, cp, ab, aX, ac, op, oq, or, cq, os, ot, ou, U, ov, ow, ox int32
	var cr, oy, cs, bw, oz, oA, oB, oC, oD, ct, cu, oE, gH, oF, oG, dR int32
	var dS, dT, oH, oI, oJ, dU, dV, dW, dX, dY, bx, dZ, d0, oK, oL, oM int32
	var oN, oO, oP, gI, oQ, oR, d1, cv, oS, oT, oU, oV, oW, oX, oY, d2 int32
	var oZ, gJ, o0, o1, d3, o2, o3, gK, o4, gL, gM, o5, o6, o7, o8, o9 int32
	var pa, gN, pb, pc, pd, pe, pf, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, pg, ph, d4, pi, pj, pk, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, pl, pm, pn, po, pp, pq, I, pr int32
	var ps, pt int32
	_, _, _, _ = i3, oF, oI, o3
	J = 0
	gO = m.G1
	if gO == 2 {
		goto G
	}
	d = l0
	B = l1
	cI = J
	av = J
	ao = J
	d5 = J
	O = J
	by = J
	V = J
	aY = J
	W = J
	X = J
	P = J
	Q = J
	R = J
H:
	g8 = m.G1
	if g8 == 2 {
		goto I
	}
	j = J
J:
	hf = m.G1
	if hf == 0 {
		goto K
	}
	i = d5
L:
	hh = m.G1
	d7 = 0
	if base.B2i32(hh == d7)|base.B2i32(j == d7) != 0 {
		goto M
	}
	a6 = cI
N:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(j == 1) != 0 {
		goto O
	}
	e = by
P:
	h6 = m.G1
	if h6 == 0 {
		goto Q
	}
R:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(j == 2) != 0 {
		goto S
	}
	c = aY
T:
	iF = m.G1
	if iF == 0 {
		goto U
	}
	a7 = a6
V:
	iH = m.G1
	if iH == 0 {
		goto W
	}
	cT = a7
	cU = av
	bG = ao
X:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(j == 3) != 0 {
		goto Y
	}
Z:
	jf = m.G1
	if jf == 0 {
		goto aa
	}
	bI = cT
	cY = cU
	cZ = V
	c0 = W
	c1 = X
ab:
	jj = m.G1
	if jj == 0 {
		goto ac
	}
	eH = R
ad:
	eI = bI
	az = cY
	aA = bG
	aB = O
	K = cZ
	ap = c0
	L = c1
	aC = P
	aD = Q
	S = eH
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jk = m.G1
	if jk == 0 {
		goto af
	}
	bN = eI
	ad = az
	ar = aA
	aG = aB
	Y = ap
	ae = aC
	af = aD
ag:
	js = m.G1
	if js == 0 {
		goto ah
	}
	bO = bN
ai:
	jt = m.G1
	if jt == 0 {
		goto aj
	}
	ag = bO
	bP = ar
	aH = aG
	Z = K
	ah = L
	aI = S
ak:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(j == 4) != 0 {
		goto al
	}
	aJ = ad
am:
	jB = m.G1
	if jB == 0 {
		goto an
	}
	bR = aJ
	bS = bP
	aK = aH
	aL = aI
ao:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(j == 5) != 0 {
		goto ap
	}
	aM = bR
aq:
	jN = m.G1
	if jN == 0 {
		goto ar
	}
	bT = bS
as:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(j == 6) != 0 {
		goto at
	}
au:
	kj = m.G1
	if kj == 0 {
		goto av
	}
	fh = ag
	fi = bT
aw:
	bi = fh
	bj = aM
	bk = fi
	aN = aK
	bl = Z
	bm = ah
	aO = aL
c:
	km = m.G1
	if km == 0 {
		goto ax
	}
	fn = bi
	aP = bj
	bV = bk
	dd = aN
	fo = bl
	fp = bm
	de = aO
ay:
	ks = m.G1
	if ks == 0 {
		goto az
	}
	fu = fn
	fv = fo
	fw = fp
aA:
	ai = fu
	aj = aP
	ak = bV
	al = dd
	f = fv
	g = Y
	h = fw
	C = ae
	am = af
	k = de
b:
	kt = m.G1
	if kt == 0 {
		goto aB
	}
	aQ = ai
	bn = aj
	as = ak
	bY = al
	D = am
aC:
	ky = m.G1
	if ky == 0 {
		goto aD
	}
	bZ = bY
aE:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(j == 7) != 0 {
		goto aF
	}
	fK = bZ
aG:
	fL = fK
aH:
	la = m.G1
	if la == 0 {
		goto aI
	}
	b2 = fL
aJ:
	lc = m.G1
	if lc == 0 {
		goto aK
	}
	b3 = b2
aL:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(j == 8) != 0 {
		goto aM
	}
	fN = b3
aN:
	fO = fN
aO:
	fP = 7
	lg = m.G1
	if lg != 0 {
		goto aP
	}
	F = base.B2i32(g&fP == fP)
aQ:
	lh = m.G1
	if lh == 0 {
		goto aR
	}
	b6 = aQ
	dn = bn
	do = as
aS:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(j == 9) != 0 {
		goto aT
	}
	fZ = b6
aU:
	dv = fZ
	aR = dn
	an = do
aV:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(j == 10) != 0 {
		goto aW
	}
	f1 = dv
aX:
	l4 = m.G1
	if l4 == 0 {
		goto aY
	}
	b9 = f1
aZ:
	l6 = m.G1
	if l6 == 0 {
		goto a0
	}
	ca = b9
a1:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(j == 11) != 0 {
		goto a2
	}
	N = aR
a3:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(j == 12) != 0 {
		goto a4
	}
a5:
	md = m.G1
	if md != 0 {
		goto a6
	}
	cb = base.B2i32(h <= N)
a7:
	me = m.G1
	if me == 0 {
		goto a8
	}
	bq = cb
	br = an
a9:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(j == 13) != 0 {
		goto ba
	}
bb:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(j == 14) != 0 {
		goto bc
	}
	f3 = B
bd:
	dx = f3
	cc = bq
	cd = br
be:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(j == 15) != 0 {
		goto bf
	}
	dy = dx
bg:
	mn = m.G1
	if mn == 0 {
		dU = dy
		dV = cc
		dW = N
		dX = cd
		dY = F
		bx = e
		dZ = C
		d0 = D
		goto bh
	}
	H = dy
	ce = cc
	at = N
	au = cd
j:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(j == 16) != 0 {
		goto bi
	}
	f6 = ce
bj:
	mr = m.G1
	if mr == 0 {
		goto bk
	}
	cf = f6
bl:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(j == 17) != 0 {
		goto bm
	}
	dD = cf
bn:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(j == 18) != 0 {
		goto bo
	}
	ci = dD
bp:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(j == 19) != 0 {
		goto bq
	}
	E = e
br:
	of = m.G1
	if of == 0 {
		goto bs
	}
	cn = ci
	aa = at
	co = au
	T = C
bt:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(j == 20) != 0 {
		goto bu
	}
	aV = cn
bv:
	om = m.G1
	if om == 0 {
		goto bw
	}
	cp = aV
	ab = co
	aX = F
	ac = D
bx:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(j == 21) != 0 {
		goto by
	}
	cq = cp
bz:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(j == 22) != 0 {
		goto bA
	}
	U = aa
bB:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(j == 23) != 0 {
		goto bC
	}
bD:
	ox = m.G1
	if ox != 0 {
		goto bE
	}
	cr = base.B2i32(h <= U)
bF:
	oy = m.G1
	if oy == 0 {
		goto bG
	}
	cs = cr
	bw = aX
bH:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(j == 24) != 0 {
		goto bI
	}
bJ:
	oB = m.G1
	if oB == 0 {
		goto bK
	}
	ct = H
	cu = cs
bL:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(j == 25) != 0 {
		goto bM
	}
bN:
	dR = ct
	dS = cu
	dT = bw
bO:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(j == 26) != 0 {
		goto bP
	}
bQ:
	dU = dR
	dV = dS
	dW = U
	dX = ab
	dY = dT
	bx = E
	dZ = T
	d0 = ac
bh:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(j == 27) != 0 {
		goto bR
	}
bS:
	pf = m.G1
	if pf == 0 {
		goto bT
	}
	cw = dU
	cx = dV
	cy = dW
	cz = dX
	cA = dY
	cB = bx
	cC = f
	cD = g
	cE = h
	cF = dZ
	cG = d0
	cH = k
e:
	pg = m.G1
	if pg == 0 {
		goto bU
	}
	d4 = d
bV:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(j == 28) != 0 {
		goto bW
	}
bX:
	pk = m.G1
	if pk == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 60
	gS = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(G)))
	gU = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(G)+16))
	gX = *(*int32)(unsafe.Add(a, uint32(G)+20))
	gY = *(*int32)(unsafe.Add(a, uint32(G)+24))
	gZ = *(*int32)(unsafe.Add(a, uint32(G)+28))
	g0 = *(*int32)(unsafe.Add(a, uint32(G)+32))
	g1 = *(*int32)(unsafe.Add(a, uint32(G)+36))
	g2 = *(*int32)(unsafe.Add(a, uint32(G)+40))
	g3 = *(*int32)(unsafe.Add(a, uint32(G)+44))
	g4 = *(*int32)(unsafe.Add(a, uint32(G)+48))
	g5 = *(*int32)(unsafe.Add(a, uint32(G)+52))
	g6 = *(*int32)(unsafe.Add(a, uint32(G)+56))
	g7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d = gT
	B = g7
	cI = gU
	av = gV
	ao = gW
	d5 = gX
	O = gY
	by = gZ
	V = g0
	aY = g1
	W = g2
	X = g3
	P = g4
	Q = g5
	R = g6
	goto H
a:
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = A
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp + 4
	pq = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(I))) = l
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(I)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = z
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt + 60
	m.StepsLeft = b
	return 0
I:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	j = he
	goto J
K:
	hg = m.G0
	d6 = hg - 128
	m.G0 = d6
	i = d6
	goto L
M:
	d8 = 2
	aZ = 0
	hi = m.G1
	if hi == d8 {
		goto bZ
	}
	bz = d8
	d9 = aZ
	ea = aZ
	eb = aZ
	ec = aZ
b0:
	hs = m.G1
	if hs == 2 {
		goto b1
	}
	bA = aZ
b2:
	hz = m.G1
	if hz == 0 {
		goto b3
	}
	a1 = d9
	a2 = ea
	a3 = eb
	bB = ec
b4:
	hD = m.G1
	if hD == 0 {
		goto b5
	}
	bC = bz
b6:
	hE = m.G1
	eh = 0
	if base.B2i32(hE == eh)|base.B2i32(bA == eh) != 0 {
		goto b7
	}
	a4 = a1
b8:
	hH = m.G1
	if hH == 0 {
		goto b9
	}
	aw = bC
	ej = a4
ca:
	hI = m.G1
	if hI == 0 {
		goto cb
	}
	bD = ej
cc:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(bA == 1) != 0 {
		goto cd
	}
	ax = bD
ce:
	hM = m.G1
	if hM == 0 {
		goto cf
	}
	cK = a2
cg:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(bA == 2) != 0 {
		goto ch
	}
	cL = aw
ci:
	hQ = m.G1
	if hQ == 0 {
		goto cj
	}
ck:
	em = ax
cl:
	hS = m.G1
	if hS == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	h2 = m.G1
	if h2 == 1 {
		l = d
		n = B
		o = cI
		p = av
		q = ao
		r = O
		s = by
		t = V
		u = aY
		v = W
		w = X
		x = P
		y = Q
		z = R
		A = 0
		goto a
	}
	a6 = en
	goto N
bZ:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 20
	hm = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(a0)))
	ho = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	hr = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	bz = hn
	d9 = hr
	ea = ho
	eb = hp
	ec = hq
	goto b0
f:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = cP
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cM
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = bB
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 20
	en = 0
	goto k
b1:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	bA = hy
	goto b2
b3:
	hA = m.G0
	ed = hA - 16
	m.G0 = ed
	ee = bz + 17
	ef = 24
	if uint32(ef) < uint32(ee) {
		goto cn
	}
	cJ = ef
co:
	m.StepsLeft = b - 1
	hB = Fn5767(m, cJ)
	a = m.M
	b = m.StepsLeft
	hC = *(*int32)(unsafe.Add(a, _consts[11]))
	a1 = base.B2i32(hB == 0)
	a2 = cJ
	a3 = ed
	bB = hC
	goto b4
cn:
	cJ = ee
	goto co
b5:
	if a1 != 0 {
		aw = bz
		ej = a1
		goto ca
	}
	m.StepsLeft = b - 1
	eg = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = eg
	bC = eg
	goto b6
b7:
	m.StepsLeft = b - 1
	hF = Fn5613(m, bC, bB, 5, a2)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		cM = bC
		cN = a1
		cO = a2
		cP = 0
		goto f
	}
	a4 = hF
	goto b8
b9:
	ei = 0
	*(*uint8)(unsafe.Add(a, uint32(a4+16))) = uint8(ei)
	*(*int32)(unsafe.Add(a, uint32(a4+12))) = ei
	em = a4
	goto cl
cb:
	m.StepsLeft = b - 1
	ek = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = ek
	bD = ek
	goto cc
cd:
	m.StepsLeft = b - 1
	hK = Fn5613(m, bD, bB, 8197, 24)
	a = m.M
	b = m.StepsLeft
	el = 1
	hL = m.G1
	if hL == el {
		cM = aw
		cN = bD
		cO = a2
		cP = el
		goto f
	}
	ax = hK
	goto ce
cf:
	*(*int32)(unsafe.Add(a, uint32(ax+20))) = aw
	*(*int64)(unsafe.Add(a, uint32(ax+12))) = 0
	cK = ax + 16
	goto cg
ch:
	bE = 1
	m.StepsLeft = b - 1
	hO = Fn5815(m, bE, aw, bE, bE)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == bE {
		cM = aw
		cN = ax
		cO = cK
		cP = 2
		goto f
	}
	cL = hO
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	hR = 0
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(hR)
	goto ck
cm:
	m.G0 = a3 + 16
	en = em
	goto k
O:
	m.StepsLeft = b - 1
	h4 = Fn9530(m, a6, 25331048, 2)
	a = m.M
	b = m.StepsLeft
	eo = 1
	h5 = m.G1
	if h5 == eo {
		l = d
		n = B
		o = a6
		p = av
		q = ao
		r = O
		s = by
		t = V
		u = aY
		v = W
		w = X
		x = P
		y = Q
		z = R
		A = eo
		goto a
	}
	e = h4
	goto P
Q:
	h7 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+127)) = uint8(h7)
	goto R
S:
	ep = 0
	h9 = m.G1
	if h9 == 2 {
		goto cp
	}
	bF = d
	er = ep
cq:
	ih = m.G1
	if ih != 0 {
		goto cr
	}
	cQ = 0
cs:
	ii = m.G1
	ij = m.G1
	if ij == 2 {
		goto ct
	}
	es = ep
cu:
	if base.B2i32(ii == 0)|base.B2i32(es == 0) != 0 {
		goto cv
	}
	cR = bF
cw:
	is = m.G1
	if is == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	iE = m.G1
	if iE == 1 {
		l = d
		n = B
		o = a6
		p = av
		q = ao
		r = O
		s = e
		t = V
		u = aY
		v = W
		w = X
		x = P
		y = Q
		z = R
		A = 2
		goto a
	}
	c = ev
	goto T
cy:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = 0
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bF
	*(*int32)(unsafe.Add(a, uint32(eu)+4)) = cQ
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 8
	ev = 0
	goto l
cp:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 8
	id = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(eq)))
	ig = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	bF = ie
	er = ig
	goto cq
cr:
	cQ = er
	goto cs
ct:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	es = ip
	goto cu
cv:
	m.StepsLeft = b - 1
	iq = Fn4573(m, bF)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		goto cy
	}
	cR = iq
	goto cw
cx:
	if cR < 0 {
		cS = cQ
		goto m
	}
	et = cR & 16777215
	it = *(*int32)(unsafe.Add(a, _consts[9]))
	if it <= et {
		cS = 0
		goto m
	}
	iu = *(*int32)(unsafe.Add(a, uint32(et<<4)+uint32(_consts[10])))
	cS = iu
m:
	ev = cS
	goto l
U:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	a7 = base.B2i32(iG&2 == 0)
	goto V
W:
	if a7 != 0 {
		cw = B
		cx = a7
		cy = av
		cz = ao
		cA = O
		cB = e
		cC = V
		cD = W
		cE = X
		cF = P
		cG = Q
		cH = R
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ay == 0 {
		cw = B
		cx = a7
		cy = ay
		cz = ao
		cA = O
		cB = e
		cC = V
		cD = W
		cE = X
		cF = P
		cG = Q
		cH = R
		goto e
	}
	ew = ay + 16
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	if iI&32 != 0 {
		goto cz
	}
	a8 = ew
cA:
	ex = base.B2i32(a8 == 0)
	if a8 == 0 {
		cw = B
		cx = ex
		cy = ay
		cz = a8
		cA = O
		cB = e
		cC = V
		cD = W
		cE = X
		cF = P
		cG = Q
		cH = R
		goto e
	}
	cT = ex
	cU = ay
	bG = a8
	goto X
cz:
	iJ = *(*int32)(unsafe.Add(a, uint32(ew)))
	a8 = iJ
	goto cA
Y:
	iL = m.G1
	if iL == 2 {
		goto cB
	}
	cV = e
	bH = d
cC:
	iS = m.G1
	if iS == 2 {
		goto cD
	}
	cW = 0
cE:
	iZ = m.G1
	ez = 0
	if base.B2i32(iZ == ez)|base.B2i32(cW == ez) != 0 {
		goto cF
	}
	cX = bH
cG:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(cW == 1) != 0 {
		goto cH
	}
n:
	je = m.G1
	if je == 1 {
		l = d
		n = B
		o = cT
		p = cU
		q = bG
		r = O
		s = e
		t = V
		u = c
		v = W
		w = X
		x = P
		y = Q
		z = R
		A = 3
		goto a
	}
	goto Z
cB:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 8
	iP = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(ey)))
	iR = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	cV = iQ
	bH = iR
	goto cC
o:
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = eC
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 4
	ja = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = cV
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = eB
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 8
	goto n
cD:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	cW = iY
	goto cE
cF:
	m.StepsLeft = b - 1
	i0 = Fn4573(m, bH)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		eB = bH
		eC = 0
		goto o
	}
	cX = i0
	goto cG
cH:
	m.StepsLeft = b - 1
	i3 = Fn4605(m, cV, cX)
	a = m.M
	b = m.StepsLeft
	eA = 1
	i4 = m.G1
	if i4 == eA {
		eB = cX
		eC = eA
		goto o
	}
	goto n
aa:
	jg = *(*int32)(unsafe.Add(a, uint32(d+72)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = a9
	eE = a9 + 16
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+1)))
	if jh&32 != 0 {
		goto cI
	}
	eF = eE
cJ:
	eG = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	bI = base.B2i32(eG < 4)
	cY = a9
	cZ = eF
	c0 = jg
	c1 = eG
	goto ab
cI:
	ji = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = ji
	goto cJ
ac:
	if bI != 0 {
		ai = bI
		aj = cY
		ak = bG
		al = O
		f = cZ
		g = c0
		h = c1
		C = P
		am = Q
		k = R
		goto b
	}
	eH = c + 12
	goto ad
af:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	jl = base.B2i32(eJ != 40)
	if eJ != 40 {
		ai = jl
		aj = az
		ak = aA
		al = aB
		f = K
		g = ap
		h = L
		C = aC
		am = aD
		k = S
		goto b
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	jm = base.B2i32(eK != 63)
	if eK != 63 {
		ai = jm
		aj = az
		ak = aA
		al = aB
		f = K
		g = ap
		h = L
		C = aC
		am = aD
		k = S
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(S)))
	jn = base.B2i32(eL != 1)
	if eL != 1 {
		ai = jn
		aj = az
		ak = aA
		al = aB
		f = K
		g = ap
		h = L
		C = aC
		am = aD
		k = S
		goto b
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	eM = jo & 1
	if eM != 0 {
		ai = eM
		aj = az
		ak = aA
		al = aB
		f = K
		g = ap
		h = L
		C = aC
		am = aD
		k = S
		goto b
	}
	eN = 2
	c2 = K + 3
	ba = L - eN
	aE = K + eN
	aq = ap
	bb = L - 1
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	switch bJ - 97 {
	case 0, 3, 20:
		goto cL
	default:
	case 8:
		eO = 1
		goto p
	case 12:
		goto cM
	case 23:
		goto cN
	}
	if uint32(ba) < 2 {
		goto cO
	}
	if bJ != 45 {
		bd = ba
		be = aE
		bf = aq
		aF = bJ
		bg = bb
		goto d
	}
	eQ = K + L
	bL = c2
	c4 = aq
	bM = bb
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	switch eR - 105 {
	case 0:
		c5 = -2
		goto g
	default:
	case 4:
		goto cQ
	case 15:
		goto cR
	}
	bd = bM - 2
	be = bL
	bf = c4
	aF = eR
	bg = bM
d:
	eU = aF & 255
	bN = eU
	ad = bd
	ar = be
	aG = base.B2i32(eU == 41)
	Y = bf
	ae = aF
	af = bg
	goto ag
cS:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	bd = 0
	be = c3
	bf = bK
	aF = jp
	bg = eP
	goto d
h:
	bc = 1
	eP = bb - bc
	c3 = aE + bc
	if bc < ba {
		c2 = c2 + bc
		ba = ba - bc
		aE = c3
		aq = bK
		bb = eP
		goto cK
	}
	goto cS
cL:
	*(*uint8)(unsafe.Add(a, uint32(i)+127)) = uint8(bJ)
	bK = aq
	goto h
p:
	bK = eO | aq
	goto h
cM:
	eO = 4
	goto p
cN:
	bK = aq | 2
	goto h
cO:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bd = 1
	be = aE
	bf = aq
	aF = jq
	bg = bb
	goto d
cT:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	bd = 0
	be = eQ
	bf = eT
	aF = jr
	bg = c6
	goto d
g:
	eS = 1
	eT = c5 & c4
	c6 = bM - eS
	if 2 < uint32(c6) {
		bL = bL + eS
		c4 = eT
		bM = c6
		goto cP
	}
	goto cT
cQ:
	c5 = -5
	goto g
cR:
	c5 = -3
	goto g
ah:
	if aG != 0 {
		fn = bN
		aP = ad
		bV = ar
		dd = aG
		fo = K
		fp = L
		de = S
		goto ay
	}
	bO = base.B2i32(bN != 58)
	goto ai
aj:
	if bO != 0 {
		bi = bO
		bj = ad
		bk = ar
		aN = aG
		bl = K
		bm = L
		aO = S
		goto c
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(ad+ar-1))))
	ju = base.B2i32(eV != 41)
	if eV != 41 {
		bi = ju
		bj = ad
		bk = ar
		aN = aG
		bl = K
		bm = L
		aO = S
		goto c
	}
	jv = m.G0
	eW = *(*int32)(unsafe.Add(a, _consts[24]))
	if eW != 0 {
		c7 = eW
		goto q
	}
	eX = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(jv-16)+12)) = eX
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(eX+28)))
	if eZ == eY {
		c7 = eY
		goto q
	}
	jw = *(*int32)(unsafe.Add(a, uint32(eZ+12)))
	c7 = jw
q:
	jx = *(*int32)(unsafe.Add(a, uint32(c7+312)))
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+112)) = e0
	e1 = i + 16
	base.MemoryFill(m, e1, e0, int32(90))
	e2 = ar + 1
	e3 = ad - 2
	ag = jx
	bP = e1
	aH = i + 112
	Z = e2
	ah = e3
	aI = e2 + e3
	goto ak
al:
	m.StepsLeft = b - 1
	jz = Fn8743(m, Z, aI, c, aH, bP, Y)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		l = d
		n = B
		o = ag
		p = ad
		q = bP
		r = aH
		s = e
		t = Z
		u = c
		v = Y
		w = ah
		x = ae
		y = af
		z = aI
		A = 4
		goto a
	}
	aJ = jz
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aJ
	jC = base.B2i32(aJ == 2)
	if aJ == 2 {
		bi = ag
		bj = aJ
		bk = jC
		aN = aH
		bl = Z
		bm = ah
		aO = aI
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if bQ != 0 {
		goto cU
	}
cV:
	jE = m.G0
	e4 = *(*int32)(unsafe.Add(a, _consts[24]))
	if e4 != 0 {
		c8 = e4
		goto r
	}
	e5 = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(jE-16)+12)) = e5
	e6 = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(e5+28)))
	if e7 == e6 {
		c8 = e6
		goto r
	}
	jF = *(*int32)(unsafe.Add(a, uint32(e7+12)))
	c8 = jF
r:
	*(*int32)(unsafe.Add(a, uint32(c8+312))) = 2
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e8 = c9 + 16
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+1)))
	if jG&32 != 0 {
		goto cW
	}
	da = e8
cX:
	jI = *(*int32)(unsafe.Add(a, uint32(c9+12)))
	jJ = *(*int32)(unsafe.Add(a, _consts[40]))
	bR = da
	bS = jJ
	aK = jI + da
	aL = i + 116
	goto ao
cU:
	jD = base.B2i32(bQ != c)
	if bQ != c {
		bi = ag
		bj = bQ
		bk = jD
		aN = aH
		bl = Z
		bm = ah
		aO = aI
		goto c
	}
	goto cV
cW:
	jH = *(*int32)(unsafe.Add(a, uint32(e8)))
	da = jH
	goto cX
ap:
	m.StepsLeft = b - 1
	jL = Fn8910(m, aL, bR, aK, Y, c, bS, 0)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		l = d
		n = B
		o = ag
		p = bR
		q = bS
		r = aK
		s = e
		t = Z
		u = c
		v = Y
		w = ah
		x = ae
		y = af
		z = aL
		A = 5
		goto a
	}
	aM = jL
	goto aq
ar:
	jO = *(*int32)(unsafe.Add(a, uint32(i)+116))
	bT = jO
	goto as
at:
	jQ = m.G1
	if jQ == 2 {
		goto cY
	}
	bh = bT
cZ:
	jX = m.G1
	if jX == 2 {
		goto c0
	}
	e9 = 0
c1:
	j4 = m.G1
	if j4|bh != 0 {
		goto c2
	}
s:
	ki = m.G1
	if ki == 1 {
		l = d
		n = B
		o = ag
		p = aM
		q = bT
		r = aK
		s = e
		t = Z
		u = c
		v = Y
		w = ah
		x = ae
		y = af
		z = aL
		A = 6
		goto a
	}
	goto au
cY:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 4
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	bh = jW
	goto cZ
c3:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = 0
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	fb = 4
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + fb
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = bh
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + fb
	goto s
c0:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	e9 = j3
	goto c1
c2:
	j5 = m.G1
	fa = 0
	if base.B2i32(j5 == fa)|base.B2i32(e9 == fa) != 0 {
		goto c4
	}
c5:
	j7 = m.G1
	if j7 == 0 {
		goto c6
	}
c7:
	goto s
c4:
	m.StepsLeft = b - 1
	Fn8869(m, bh)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		goto c3
	}
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn12704(m, bh)
	a = m.M
	b = m.StepsLeft
	goto c7
av:
	kk = m.G0
	fc = *(*int32)(unsafe.Add(a, _consts[24]))
	if fc != 0 {
		db = fc
		goto t
	}
	fd = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(kk-16)+12)) = fd
	fe = 0
	ff = *(*int32)(unsafe.Add(a, uint32(fd+28)))
	if ff == fe {
		db = fe
		goto t
	}
	kl = *(*int32)(unsafe.Add(a, uint32(ff+12)))
	db = kl
t:
	dc = db + 312
	*(*int32)(unsafe.Add(a, uint32(dc))) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 12
	fg = base.B2i32(aM == 0)
	if aM == 0 {
		ai = fg
		aj = aM
		ak = dc
		al = aK
		f = Z
		g = Y
		h = ah
		C = ae
		am = af
		k = aL
		goto b
	}
	fh = fg
	fi = dc
	goto aw
ax:
	bU = *(*int32)(unsafe.Add(a, uint32(d+12)))
	fj = bU + 16
	fk = d + 72
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+1)))
	if kn&32 != 0 {
		goto c8
	}
	fl = fj
c9:
	kp = *(*int32)(unsafe.Add(a, uint32(fk)))
	kq = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+127)) = uint8(kq)
	fm = bU + 12
	kr = *(*int32)(unsafe.Add(a, uint32(fm)))
	ai = fm
	aj = bU
	ak = fk
	al = aN
	f = fl
	g = kp
	h = kr
	C = ae
	am = af
	k = aO
	goto b
c8:
	ko = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = ko
	goto c9
az:
	fq = 1
	fr = bV + fq
	fs = aP - fq
	ft = base.B2i32(4 < aP)
	if 4 < aP {
		eI = ft
		az = aP
		aA = bV
		aB = dd
		K = fr
		ap = Y
		L = fs
		aC = ae
		aD = af
		S = de
		goto ae
	}
	fu = ft
	fv = fr
	fw = fs
	goto aA
aB:
	fx = g & 4
	if fx != 0 {
		goto da
	}
	bW = i + 16
db:
	fy = g & 1
	if fy != 0 {
		goto dc
	}
	bX = bW
dd:
	fz = g & 2
	if fz != 0 {
		goto de
	}
	df = bX
df:
	fA = 0
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(fA)
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	aQ = fy
	bn = df
	as = fx
	bY = base.B2i32(kx == fA)
	D = fz
	goto aC
da:
	ku = 109
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(ku)
	bW = i + 17
	goto db
dc:
	kv = 105
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(kv)
	bX = bW + 1
	goto dd
de:
	kw = 120
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(kw)
	df = bX + 1
	goto df
aD:
	if bY != 0 {
		fL = bY
		goto aH
	}
	bZ = i + 16
	goto aE
aF:
	fB = 0
	kA = m.G1
	if kA == 2 {
		goto dg
	}
	dh = e
	bo = bZ
	di = fB
dh:
	kI = m.G1
	if kI == 2 {
		goto di
	}
	dj = fB
dj:
	kP = m.G1
	if kP == 0 {
		goto dk
	}
	b0 = dh
dl:
	kR = m.G1
	fC = 0
	if base.B2i32(kR == fC)|base.B2i32(dj == fC) != 0 {
		goto dm
	}
dn:
	kT = m.G1
	if kT == 0 {
		goto do
	}
	b1 = b0
dp:
	kU = m.G1
	if kU == 0 {
		goto dq
	}
	dk = di
dr:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(dj == 1) != 0 {
		goto ds
	}
	fF = b1
dt:
	kZ = m.G1
	if kZ == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k9 = m.G1
	if k9 == 1 {
		l = d
		n = B
		o = aQ
		p = bn
		q = as
		r = bZ
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 7
		goto a
	}
	fK = fJ
	goto aG
dg:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 12
	kE = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(kE)))
	kF = *(*int32)(unsafe.Add(a, uint32(dg)))
	kG = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	dh = kF
	bo = kG
	di = kH
	goto dh
v:
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = fI
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + 4
	k5 = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = fG
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = fH
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 12
	fJ = 0
	goto u
di:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	dj = kO
	goto dj
dk:
	if bo != 0 {
		b1 = dh
		goto dp
	}
	kQ = *(*int32)(unsafe.Add(a, _consts[27]))
	b0 = kQ
	goto dl
dm:
	fD = 0
	m.StepsLeft = b - 1
	Fn5048(m, b0, 25235114, fD)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		fG = b0
		fH = di
		fI = fD
		goto v
	}
	goto dn
do:
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	m.StepsLeft = b - 1
	kV = Fn12688(m, bo)
	a = m.M
	b = m.StepsLeft
	dk = kV
	goto dr
ds:
	m.StepsLeft = b - 1
	kX = Fn9530(m, b1, bo, dk)
	a = m.M
	b = m.StepsLeft
	fE = 1
	kY = m.G1
	if kY == fE {
		fG = b1
		fH = dk
		fI = fE
		goto v
	}
	fF = kX
	goto dt
du:
	fJ = fF
	goto u
aI:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+127)))
	b2 = base.B2i32(lb == 0)
	goto aJ
aK:
	if b2 != 0 {
		fO = b2
		goto aO
	}
	b3 = i + 127
	goto aL
aM:
	fM = 1
	m.StepsLeft = b - 1
	le = Fn9530(m, e, b3, fM)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == fM {
		l = d
		n = B
		o = aQ
		p = bn
		q = as
		r = b3
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 8
		goto a
	}
	fN = le
	goto aN
aP:
	F = fO
	goto aQ
aR:
	if F != 0 {
		dv = aQ
		aR = bn
		an = as
		goto aV
	}
	li = 45
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(li)
	lj = base.B2i32(as == 0)
	if as == 0 {
		goto dv
	}
	b4 = i + 17
dw:
	if aQ == 0 {
		goto dx
	}
	b5 = b4
dy:
	if D == 0 {
		goto dz
	}
	dm = b5
dA:
	ln = 0
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(ln)
	b6 = i + 16
	dn = dm
	do = lj
	goto aS
dv:
	lk = 109
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(lk)
	b4 = i + 18
	goto dw
dx:
	ll = 105
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(ll)
	b5 = b4 + 1
	goto dy
dz:
	lm = 120
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(lm)
	dm = b5 + 1
	goto dA
aT:
	fQ = 0
	lp = m.G1
	if lp == 2 {
		goto dB
	}
	dq = e
	bp = b6
	dr = fQ
dC:
	lx = m.G1
	if lx == 2 {
		goto dD
	}
	ds = fQ
dE:
	lE = m.G1
	if lE == 0 {
		goto dF
	}
	b7 = dq
dG:
	lG = m.G1
	fR = 0
	if base.B2i32(lG == fR)|base.B2i32(ds == fR) != 0 {
		goto dH
	}
dI:
	lI = m.G1
	if lI == 0 {
		goto dJ
	}
	b8 = b7
dK:
	lJ = m.G1
	if lJ == 0 {
		goto dL
	}
	dt = dr
dM:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(ds == 1) != 0 {
		goto dN
	}
	fU = b8
dO:
	lO = m.G1
	if lO == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lY = m.G1
	if lY == 1 {
		l = d
		n = B
		o = b6
		p = dn
		q = do
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 9
		goto a
	}
	fZ = fY
	goto aU
dB:
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls - 12
	lt = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(lt)))
	lu = *(*int32)(unsafe.Add(a, uint32(dp)))
	lv = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	dq = lu
	bp = lv
	dr = lw
	goto dC
x:
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = fX
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 4
	lU = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(du))) = fV
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(du)+8)) = fW
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 12
	fY = 0
	goto w
dD:
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA - 4
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	ds = lD
	goto dE
dF:
	if bp != 0 {
		b8 = dq
		goto dK
	}
	lF = *(*int32)(unsafe.Add(a, _consts[27]))
	b7 = lF
	goto dG
dH:
	fS = 0
	m.StepsLeft = b - 1
	Fn5048(m, b7, 25235114, fS)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		fV = b7
		fW = dr
		fX = fS
		goto x
	}
	goto dI
dJ:
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	m.StepsLeft = b - 1
	lK = Fn12688(m, bp)
	a = m.M
	b = m.StepsLeft
	dt = lK
	goto dM
dN:
	m.StepsLeft = b - 1
	lM = Fn9530(m, b8, bp, dt)
	a = m.M
	b = m.StepsLeft
	fT = 1
	lN = m.G1
	if lN == fT {
		fV = b8
		fW = dt
		fX = fT
		goto x
	}
	fU = lM
	goto dO
dP:
	fY = fU
	goto w
aW:
	f0 = 1
	m.StepsLeft = b - 1
	l2 = Fn9530(m, e, 25336043, f0)
	a = m.M
	b = m.StepsLeft
	l3 = m.G1
	if l3 == f0 {
		l = d
		n = B
		o = dv
		p = aR
		q = an
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 10
		goto a
	}
	f1 = l2
	goto aX
aY:
	l5 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b9 = base.B2i32(l5 != 1)
	goto aZ
a0:
	if b9 != 0 {
		H = B
		ce = b9
		at = aR
		au = an
		goto j
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	dw = l7 & 1
	if dw != 0 {
		H = B
		ce = dw
		at = aR
		au = an
		goto j
	}
	ca = dw
	goto a1
a2:
	m.StepsLeft = b - 1
	l9 = Fn8866(m, f, h, c, g)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		l = d
		n = B
		o = ca
		p = aR
		q = an
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 11
		goto a
	}
	N = l9
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn8860(m, e, f, N, c, 0, B)
	a = m.M
	b = m.StepsLeft
	mc = m.G1
	if mc == 1 {
		l = d
		n = B
		o = ca
		p = N
		q = an
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 12
		goto a
	}
	goto a5
a6:
	cb = ca
	goto a7
a8:
	if cb != 0 {
		dx = B
		cc = cb
		cd = an
		goto be
	}
	bq = h - N
	br = N + f
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn8860(m, e, br, bq, c, 0, B)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		l = d
		n = B
		o = bq
		p = N
		q = br
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 13
		goto a
	}
	goto bb
bc:
	f2 = 1
	m.StepsLeft = b - 1
	mi = Fn9530(m, e, 25404209, f2)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == f2 {
		l = d
		n = B
		o = bq
		p = N
		q = br
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 14
		goto a
	}
	f3 = mi
	goto bd
bf:
	f4 = 1
	m.StepsLeft = b - 1
	ml = Fn9530(m, e, 25367116, f4)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == f4 {
		l = d
		n = dx
		o = cc
		p = N
		q = cd
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 15
		goto a
	}
	dy = ml
	goto bg
bi:
	f5 = 1
	m.StepsLeft = b - 1
	mp = Fn9530(m, e, 25367116, f5)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == f5 {
		l = d
		n = H
		o = ce
		p = at
		q = au
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 16
		goto a
	}
	f6 = mp
	goto bj
bk:
	ms = *(*int32)(unsafe.Add(a, _consts[41]))
	cf = ms
	goto bl
bm:
	mu = m.G1
	if mu == 2 {
		goto dQ
	}
	bs = e
	bt = cf
dR:
	mB = m.G1
	if mB == 2 {
		goto dS
	}
	dz = 0
dT:
	mI = m.G1
	if bt != 0 {
		goto dU
	}
	f8 = 1
dV:
	if f8 != 0 {
		goto dW
	}
	cg = bs
dX:
	mN = m.G1
	if mN == 0 {
		goto dY
	}
	dB = bt
dZ:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(dz == 1) != 0 {
		goto d0
	}
	gc = cg
d1:
	mS = m.G1
	if mS == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m2 = m.G1
	if m2 == 1 {
		l = d
		n = H
		o = cf
		p = at
		q = au
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 17
		goto a
	}
	dD = dC
	goto bn
dQ:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 8
	my = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(my)))
	mz = *(*int32)(unsafe.Add(a, uint32(f7)))
	mA = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	bs = mz
	bt = mA
	goto dR
y:
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = gf
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + 4
	mY = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gd
	*(*int32)(unsafe.Add(a, uint32(gg)+4)) = ge
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 8
	dC = 0
	goto i
dS:
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE - 4
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	dz = mH
	goto dT
dU:
	f8 = mI
	goto dV
dW:
	mJ = m.G1
	f9 = 0
	if base.B2i32(mJ == f9)|base.B2i32(dz == f9) != 0 {
		goto d3
	}
	dA = bs
d4:
	mM = m.G1
	if mM == 0 {
		goto d5
	}
	cg = dA
	goto dX
d3:
	ga = 0
	m.StepsLeft = b - 1
	mK = Fn4605(m, bs, ga)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		gd = bs
		ge = bt
		gf = ga
		goto y
	}
	dA = mK
	goto d4
d5:
	dC = dA
	goto i
dY:
	mO = *(*int32)(unsafe.Add(a, uint32(bt+68)))
	dB = mO & 16777215
	goto dZ
d0:
	m.StepsLeft = b - 1
	mQ = Fn4605(m, cg, dB)
	a = m.M
	b = m.StepsLeft
	gb = 1
	mR = m.G1
	if mR == gb {
		gd = cg
		ge = dB
		gf = gb
		goto y
	}
	gc = mQ
	goto d1
d2:
	dC = gc
	goto i
bo:
	gh = 0
	m4 = m.G1
	if m4 == 2 {
		goto d6
	}
	ch = c
	gj = gh
d7:
	nb = m.G1
	if nb == 2 {
		goto d8
	}
	gk = gh
d9:
	ni = m.G1
	if ni == 0 {
		goto ea
	}
	bu = gj
eb:
	nk = m.G1
	if nk == 0 {
		goto ec
	}
	dG = ch
ed:
	nn = m.G1
	gp = 0
	if base.B2i32(nn == gp)|base.B2i32(gk == gp) != 0 {
		goto ee
	}
ef:
	np = m.G1
	if np == 0 {
		goto eg
	}
	dH = dG
z:
	nq = m.G1
	if nq == 0 {
		goto eh
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	nA = m.G1
	if nA == 1 {
		l = d
		n = H
		o = dD
		p = at
		q = au
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 18
		goto a
	}
	ci = gr
	goto bp
d6:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 8
	m8 = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(m8)))
	m9 = *(*int32)(unsafe.Add(a, uint32(gi)))
	na = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	ch = m9
	gj = na
	goto d7
ei:
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = 0
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 4
	nw = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = dG
	*(*int32)(unsafe.Add(a, uint32(gq)+4)) = bu
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + 8
	gr = 0
	goto A
d8:
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne - 4
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	gk = nh
	goto d9
ea:
	nj = m.G0
	gl = nj - 16
	m.G0 = gl
	bu = gl
	goto eb
ec:
	if ch == 0 {
		goto ej
	}
	nl = *(*int32)(unsafe.Add(a, uint32(ch+68)))
	dE = nl & 16777215
	gm = base.B2i32(255 < uint32(dE))
	if gm == 0 {
		goto ek
	}
	gn = gm
el:
	*(*int32)(unsafe.Add(a, uint32(bu))) = dE
	dG = gn
	goto ed
ej:
	dH = 2
	goto z
ek:
	nm = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	dF = Fn4006(m, nm, dE)
	a = m.M
	b = m.StepsLeft
	if dF != 2 {
		dH = dF
		goto z
	}
	gn = dF
	goto el
ee:
	m.StepsLeft = b - 1
	Fn5078(m, 25183973, bu)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == 1 {
		goto ei
	}
	goto ef
eg:
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	m.G0 = bu + 16
	gr = dH
	goto A
bq:
	cj = 0
	gs = 2
	nC = m.G1
	if nC == gs {
		goto em
	}
	bv = e
	dI = ci
	ck = cj
	dJ = gs
	gt = cj
	gu = cj
en:
	nN = m.G1
	if nN == 2 {
		goto eo
	}
	dK = cj
ep:
	nU = m.G1
	if nU == 0 {
		goto eq
	}
	cl = dI
	cm = gt
	dL = gu
er:
	nW = m.G1
	gv = 0
	if base.B2i32(nW == gv)|base.B2i32(dK == gv) != 0 {
		goto es
	}
	dM = cl
et:
	nZ = m.G1
	if nZ == 0 {
		goto eu
	}
	dN = ck
ev:
	n1 = m.G1
	if base.B2i32(n1 == 0)|base.B2i32(dK == 1) != 0 {
		goto ew
	}
	gy = bv
ex:
	n4 = m.G1
	if n4 == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	oe = m.G1
	if oe == 1 {
		l = d
		n = H
		o = ci
		p = at
		q = au
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 19
		goto a
	}
	E = gC
	goto br
em:
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF - 24
	nG = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(nG)))
	nH = *(*int32)(unsafe.Add(a, uint32(aS)))
	nI = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	nJ = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	nK = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	nL = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	nM = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	bv = nH
	dI = nM
	ck = nI
	dJ = nJ
	gt = nK
	gu = nL
	goto en
C:
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = gB
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + 4
	oa = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bv
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = gz
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = gA
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = dJ
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(aU)+20)) = dL
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od + 24
	gC = 0
	goto B
eo:
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ - 4
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	dK = nT
	goto ep
eq:
	nV = m.G0
	aT = nV - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = bv
	cl = aT + 12
	cm = aT
	dL = aT + 8
	goto er
es:
	gw = 1
	m.StepsLeft = b - 1
	nX = Fn10494(m, gw, cl, dL, ck, dJ)
	a = m.M
	b = m.StepsLeft
	nY = m.G1
	if nY == gw {
		gz = cl
		gA = ck
		gB = 0
		goto C
	}
	dM = nX
	goto et
eu:
	n0 = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	dN = n0
	goto ev
ew:
	m.StepsLeft = b - 1
	n2 = Fn10495(m, dN, bv, dM)
	a = m.M
	b = m.StepsLeft
	gx = 1
	n3 = m.G1
	if n3 == gx {
		gz = dM
		gA = dN
		gB = gx
		goto C
	}
	gy = n2
	goto ex
ey:
	m.G0 = cm + 16
	gC = gy
	goto B
bs:
	gD = E + 16
	og = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if og&32 != 0 {
		goto ez
	}
	dO = gD
eA:
	gE = E + 12
	oi = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = dO + oi
	cn = gF - 1
	aa = gF
	co = dO
	T = gE
	goto bt
ez:
	oh = *(*int32)(unsafe.Add(a, uint32(gD)))
	dO = oh
	goto eA
bu:
	m.StepsLeft = b - 1
	ok = Fn8928(m, c, co, cn, aa)
	a = m.M
	b = m.StepsLeft
	ol = m.G1
	if ol == 1 {
		l = d
		n = H
		o = cn
		p = aa
		q = co
		r = F
		s = E
		t = f
		u = c
		v = g
		w = h
		x = T
		y = D
		z = k
		A = 20
		goto a
	}
	aV = ok
	goto bv
bw:
	aW = aa - aV
	dP = i - (aW+15)&-16
	m.G0 = dP
	on = base.B2i32(aV == aa)
	if aV == aa {
		dQ = on
		goto D
	}
	gG = base.B2i32(aW == 0)
	if aW == 0 {
		dQ = gG
		goto D
	}
	base.MemoryCopy(m, dP, aV, aW)
	dQ = gG
D:
	oo = *(*int32)(unsafe.Add(a, uint32(T)))
	cp = oo - aW
	ab = aW
	aX = dQ
	ac = dP
	goto bx
by:
	m.StepsLeft = b - 1
	oq = Fn9488(m, E, cp)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == 1 {
		l = d
		n = H
		o = cp
		p = aa
		q = ab
		r = aX
		s = E
		t = f
		u = c
		v = g
		w = h
		x = T
		y = ac
		z = k
		A = 21
		goto a
	}
	cq = oq
	goto bz
bA:
	m.StepsLeft = b - 1
	ot = Fn8866(m, f, h, c, g)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == 1 {
		l = d
		n = H
		o = cq
		p = aa
		q = ab
		r = aX
		s = E
		t = f
		u = c
		v = g
		w = h
		x = T
		y = ac
		z = k
		A = 22
		goto a
	}
	U = ot
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn8860(m, E, f, U, c, 0, H)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		l = d
		n = H
		o = cq
		p = U
		q = ab
		r = aX
		s = E
		t = f
		u = c
		v = g
		w = h
		x = T
		y = ac
		z = k
		A = 23
		goto a
	}
	goto bD
bE:
	cr = cq
	goto bF
bG:
	if cr != 0 {
		dR = H
		dS = cr
		dT = aX
		goto bO
	}
	cs = h - U
	bw = U + f
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn8860(m, E, bw, cs, c, 0, H)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == 1 {
		l = d
		n = H
		o = cs
		p = U
		q = ab
		r = bw
		s = E
		t = f
		u = c
		v = g
		w = h
		x = T
		y = ac
		z = k
		A = 24
		goto a
	}
	goto bJ
bK:
	oC = *(*int32)(unsafe.Add(a, uint32(E+12)))
	oD = *(*int32)(unsafe.Add(a, _consts[41]))
	ct = oD
	cu = oC
	goto bL
bM:
	gH = 1
	m.StepsLeft = b - 1
	oF = Fn9527(m, E, cu, 25404209, gH, ct, 0, 2)
	a = m.M
	b = m.StepsLeft
	oG = m.G1
	if oG == gH {
		l = d
		n = ct
		o = cu
		p = U
		q = ab
		r = bw
		s = E
		t = f
		u = c
		v = g
		w = h
		x = T
		y = ac
		z = k
		A = 25
		goto a
	}
	goto bN
bP:
	m.StepsLeft = b - 1
	oI = Fn9530(m, E, ac, ab)
	a = m.M
	b = m.StepsLeft
	oJ = m.G1
	if oJ == 1 {
		l = d
		n = dR
		o = dS
		p = U
		q = ab
		r = dT
		s = E
		t = f
		u = c
		v = g
		w = h
		x = T
		y = ac
		z = k
		A = 26
		goto a
	}
	goto bQ
bR:
	oL = m.G1
	if oL == 2 {
		goto eB
	}
	d1 = bx
	cv = d
eC:
	oS = m.G1
	if oS == 2 {
		goto eD
	}
	d2 = 0
eE:
	oZ = m.G1
	gJ = 0
	if base.B2i32(oZ == gJ)|base.B2i32(d2 == gJ) != 0 {
		goto eF
	}
	d3 = cv
eG:
	o2 = m.G1
	if base.B2i32(o2 == 0)|base.B2i32(d2 == 1) != 0 {
		goto eH
	}
E:
	pe = m.G1
	if pe == 1 {
		l = d
		n = dU
		o = dV
		p = dW
		q = dX
		r = dY
		s = bx
		t = f
		u = c
		v = g
		w = h
		x = dZ
		y = d0
		z = k
		A = 27
		goto a
	}
	goto bS
eB:
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO - 8
	oP = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(oP)))
	oQ = *(*int32)(unsafe.Add(a, uint32(gI)))
	oR = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	d1 = oQ
	cv = oR
	goto eC
F:
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = gM
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 + 4
	pa = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = d1
	*(*int32)(unsafe.Add(a, uint32(gN)+4)) = gL
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd + 8
	goto E
eD:
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV - 4
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	d2 = oY
	goto eE
eF:
	m.StepsLeft = b - 1
	o0 = Fn4573(m, cv)
	a = m.M
	b = m.StepsLeft
	o1 = m.G1
	if o1 == 1 {
		gL = cv
		gM = 0
		goto F
	}
	d3 = o0
	goto eG
eH:
	m.StepsLeft = b - 1
	o3 = Fn4605(m, d1, d3)
	a = m.M
	b = m.StepsLeft
	gK = 1
	o4 = m.G1
	if o4 == gK {
		gL = d3
		gM = gK
		goto F
	}
	goto E
bT:
	*(*int32)(unsafe.Add(a, uint32(i)+116)) = i + 120
	m.G0 = i + 128
	m.StepsLeft = b
	return bx
bU:
	ph = *(*int32)(unsafe.Add(a, _consts[21]))
	d4 = ph
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn5048(m, d4, 25221490, 0)
	a = m.M
	b = m.StepsLeft
	pj = m.G1
	if pj == 1 {
		l = d4
		n = cw
		o = cx
		p = cy
		q = cz
		r = cA
		s = cB
		t = cC
		u = c
		v = cD
		w = cE
		x = cF
		y = cG
		z = cH
		A = 28
		goto a
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8898(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, fr, fs, ft, fu, fv, u, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var fF, fG, fH, q, e, cK, cL, X, E, z, h, V, F, A, B, fI int32
	var fJ, fK, fL, fM, fN, fO, C, fP, fQ, v, r, fR, cM, aM, bg, cN int32
	var bT, fS, fT, bh, fU, cO, fV, fW, aN, fX, cP, bU, bV, bW, bX, bY int32
	var bZ, b0, cQ, fY, cR, cS, cT, cU, fZ, cV, al, b1, aO, cW, bi, f0 int32
	var f1, bj, f2, f3, cX, f4, aP, f5, bk, b2, bl, aQ, cY, cZ, c0, c1 int32
	var c2, b3, c3, c4, b4, f6, c5, s, c6, c7, b5, c8, f7, c9, bm, aR int32
	var f8, b6, da, b7, f9, db, dc, b8, dd, ga, aS, aT, bn, aU, Y, gb int32
	var de, gc, gd, ge, df, gf, dg, gg, dh, di, dj, bo, am, gh, dk, bp int32
	var b9, ca, aV, gi, dl, dm, bq, br, dn, bs, Z, ad, ae, do, an, gj int32
	var dp, gk, bt, aW, gl, dq, gm, gn, gp, dr, G, gq, ds, dt, du, dv int32
	var bu, dw, cb, dx, ao, ap, dy, dz, dA, dB, bv, gr, cc, cd, ce, cf int32
	var bw, bx, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, D, aX, dM, dN int32
	var W, dO, dP, gs, aY, dQ, dR, dS, cg, aZ, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, gt, ch, ci, cj, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, ee, ef, eg, eh, ei, gu, aq, by, ej, ek, ck, ar, cl int32
	var as, cm, cn, co, cp, gv, el, gw, at, bz, gx, gy, gz, gA, af, gB int32
	var em, en, eo, aa, ep, eq, gC, bA, bB, er, es, t, o, ag, et, eu int32
	var cq, au, w, av, aw, ax, ay, gD, ev, a0, bC, gE, ew, gF, cr, a1 int32
	var gG, gH, gI, gJ, bD, gK, gL, ex, az, p, gM, gN, a2, aA, gO, gP int32
	var ey, cs, a3, ez, ct, eA, gQ, eB, bE, eC, gR, gS, bF, a4, bG, gT int32
	var gU, gV, ab, gW, bH, gX, a5, bI, gY, gZ, g0, aB, g1, g2, g3, eD int32
	var eE, eF, eG, g4, cu, cv, cw, cx, cy, g5, bJ, aC, cz, eH, eI, eJ int32
	var g6, cA, g7, eK, g8, a6, a7, cB, a8, g9, ha, hb, cC, hc, d, bK int32
	var eL, eM, eN, eO, eP, ah, eQ, eR, eS, eT, hd, he, hf, eU, hg, bL int32
	var aD, cD, a9, hh, hi, hj, f, hk, hl, hm, hn, ho, hp, eV, hq, ai int32
	var bM, hr, eW, eX, bN, hs, ht, eY, hu, aE, hv, hw, eZ, hx, e0, i int32
	var j, g, k, l, n, hy, aF, aG, aj, ba, bO, aH, hz, hA, e1, e2 int32
	var bb, aI, bc, bd, be, hB, e3, e4, e5, e6, e7, hC, bf, cE, e8, e9 int32
	var fa, hD, cF, hE, hF, fb, hG, fc, bP, fd, fe, ff, fg, hH, fh, hI int32
	var hJ, cG, bQ, bR, hK, hL, hM, hN, fi, aJ, hO, bS, cH, cI, cJ, hP int32
	var fj, fk, ac, ak, aK, aL, hQ, fl, fm, fn, fo, fp, c, hR, fq, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, hS, hT, hU, hV int32
	var hW, hX, x, hY, hZ, h0 int32
	y = 0
	fr = m.G1
	if fr == 2 {
		goto m
	}
	q = l0
	e = l1
	cK = y
	cL = y
	X = y
	E = y
	z = y
	h = y
	V = y
	F = y
	A = y
	B = y
n:
	fI = m.G1
	if fI == 2 {
		goto o
	}
	C = y
p:
	fP = m.G1
	if fP == 0 {
		goto q
	}
	v = cK
	r = cL
r:
	fR = m.G1
	if fR == 0 {
		goto s
	}
	cM = v
t:
	aM = q
	bg = cM
	cN = r
	bT = X
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = m.G1
	if fS == 0 {
		goto v
	}
	bh = cN
w:
	fU = m.G1
	cO = 0
	if base.B2i32(fU == cO)|base.B2i32(C == cO) != 0 {
		goto x
	}
	aN = bh
y:
	fX = m.G1
	if fX == 0 {
		goto z
	}
	bY = aM
	bZ = bg
	b0 = aN
	cQ = bT
A:
	fY = m.G1
	if fY == 0 {
		i = bY
		j = e
		g = bZ
		k = b0
		l = E
		n = h
		goto b
	}
	cR = bY
	cS = bZ
	cT = b0
	cU = cQ
B:
	fZ = m.G1
	if fZ != 0 {
		goto C
	}
	cV = 0
D:
	al = cR
	b1 = cS
	aO = cV
	cW = cU
	bi = E
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = m.G1
	if f0 == 0 {
		goto F
	}
	bj = cW
G:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(C == 1) != 0 {
		goto H
	}
	aP = b1
I:
	f5 = m.G1
	if f5 == 0 {
		goto J
	}
	c2 = al
	b3 = aP
	c3 = aO
	c4 = bj
	b4 = bi
K:
	f6 = m.G1
	if f6 == 0 {
		goto L
	}
	s = c2
	c6 = b3
	c7 = c3
	b5 = c4
	c8 = b4
M:
	f7 = m.G1
	if f7 == 0 {
		goto N
	}
	bm = c7
	aR = c8
O:
	f8 = m.G1
	if f8 == 0 {
		goto P
	}
	aS = e
	aT = c6
	bn = bm
	aU = b5
	Y = V
Q:
	gb = m.G1
	if aS != 0 {
		goto R
	}
	de = 1
S:
	if de != 0 {
		goto T
	}
	dj = aS
	bo = aT
	am = bn
U:
	gh = m.G1
	if gh == 0 {
		goto V
	}
	bp = dj
	b9 = aR
	ca = h
	aV = F
W:
	gi = m.G1
	if gi == 0 {
		goto X
	}
	dl = aU
	dm = ca
	bq = A
	br = B
Y:
	dn = bp
	bs = bo
	Z = am
	ad = dl
	ae = b9
	do = z
	an = dm
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = m.G1
	if gj == 0 {
		goto aa
	}
	bt = dn
	aW = do
ab:
	gl = m.G1
	if aW != 0 {
		goto ac
	}
	dq = 1
ad:
	if dq != 0 {
		goto ae
	}
	G = bt
af:
	gq = m.G1
	if gq == 0 {
		goto ag
	}
	dD = G
	dE = bs
	dF = Z
	dG = ad
	dH = ae
	dI = aW
	dJ = an
ah:
	dK = dD
	dL = dE
	D = dF
	aX = dG
	dM = dH
	dN = dI
	W = dJ
	dO = bq
	dP = br
ai:
	gs = m.G1
	if gs == 0 {
		goto aj
	}
	aZ = s
	dT = dK
	dU = dL
	dV = D
	dW = aX
	dX = dM
	dY = dN
	dZ = W
	d0 = Y
	d1 = aV
	d2 = dO
	d3 = dP
ak:
	gt = m.G1
	if gt == 0 {
		goto al
	}
	d7 = aZ
	d8 = dT
	d9 = dU
	ea = dV
	eb = dW
	ec = dX
	ed = dY
	ee = dZ
	ef = d0
	eg = d1
	eh = d2
	ei = d3
am:
	gu = m.G1
	if gu == 0 {
		goto an
	}
	aq = d7
	by = d8
	ej = d9
	ek = ea
	ck = eb
	ar = ec
	cl = ed
	as = ee
	cm = ef
	cn = eg
	co = eh
	cp = ei
ao:
	gv = m.G1
	if gv == 0 {
		goto ap
	}
	at = ej
	bz = ek
aq:
	gx = m.G1
	if gx|at == 0 {
		goto ar
	}
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(C == 4) != 0 {
		goto as
	}
	af = at
at:
	gB = m.G1
	if gB == 0 {
		goto au
	}
	en = by
	eo = bz
av:
	aa = en
	ep = af
	eq = eo
aw:
	gC = m.G1
	if gC == 0 {
		goto ax
	}
	t = aq
	o = aa
	ag = ep
	et = eq
	eu = ck
	cq = ar
	au = cl
	w = as
	av = cm
	aw = cn
	ax = co
	ay = cp
ay:
	gD = m.G1
	if gD == 0 {
		goto az
	}
	a0 = et
	bC = eu
aA:
	gE = m.G1
	if gE == 0 {
		goto aB
	}
	cr = bC
	a1 = cq
aC:
	gG = m.G1
	if gG|a1 == 0 {
		goto aD
	}
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(C == 5) != 0 {
		goto aE
	}
	bD = a1
aF:
	gK = m.G1
	if gK == 0 {
		goto aG
	}
	ex = a0
aH:
	az = ex
	p = bD
aI:
	gM = m.G1
	if gM == 0 {
		goto aJ
	}
	a2 = az
	aA = cr
aK:
	gO = m.G1
	if gO == 0 {
		goto aL
	}
	bF = t
	a4 = ag
	bG = a2
aM:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(C == 6) != 0 {
		goto aN
	}
	ab = bG
aO:
	gW = m.G1
	if gW == 0 {
		goto aP
	}
	a5 = bF
	bI = aA
aQ:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(C == 7) != 0 {
		goto aR
	}
	aB = a4
aS:
	g1 = m.G1
	if g1 == 0 {
		goto aT
	}
	eD = a5
	eE = aB
	eF = ab
	eG = bI
aU:
	g4 = m.G1
	if g4 == 0 {
		c = p + 7
		goto a
	}
	cu = eD
	cv = o
	cw = eE
	cx = eF
	cy = eG
i:
	g5 = m.G1
	if g5 == 0 {
		c = p + 17
		goto a
	}
	bJ = cu
	aC = cv
	cz = cw
	eH = cx
	eI = cy
	eJ = p
aV:
	g6 = m.G1
	if g6 == 0 {
		goto aW
	}
	a6 = bJ
	a7 = eH
	cB = eI
	a8 = eJ
aX:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(C == 8) != 0 {
		goto aY
	}
	cC = cz
aZ:
	hc = m.G1
	if hc == 0 {
		goto a0
	}
	d = a6
	bK = aC
	eL = cC
	eM = a7
	eN = cB
	eO = a8
	eP = au
	ah = w
	eQ = av
	eR = aw
	eS = ax
	eT = ay
a1:
	hd = m.G1
	if hd == 0 {
		goto a2
	}
	bL = eL
	aD = eM
	cD = eN
	a9 = eO
a3:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(C == 9) != 0 {
		goto a4
	}
	f = bL
a5:
	hk = m.G1
	if hk == 0 {
		goto a6
	}
	i = d
	j = bK
	g = f
	k = aD
	l = a9
	n = ah
b:
	hy = m.G1
	if hy == 0 {
		goto a7
	}
	aF = i
	aG = j
	aj = g
	ba = k
	bO = l
	aH = n
j:
	hz = m.G1
	if hz == 0 {
		goto a8
	}
	bb = aF
	aI = aG
	bc = aj
	bd = ba
	be = aH
f:
	hB = m.G1
	if hB == 0 {
		c = aI + 10
		goto a
	}
	e3 = bb
	e4 = aI
	e5 = bc
	e6 = bd
	e7 = be
a9:
	hC = m.G1
	if hC == 0 {
		goto ba
	}
	bf = e3
	cE = e4
	e8 = e5
	e9 = e6
	fa = e7
bb:
	hD = m.G1
	if hD == 0 {
		goto bc
	}
	bP = bf
	fd = cE
	fe = e8
	ff = e9
	fg = fa
bd:
	hH = m.G1
	if hH == 0 {
		goto be
	}
	bS = bP
	cH = fe
	cI = ff
	cJ = fg
k:
	hP = m.G1
	if hP == 0 {
		goto bf
	}
	fk = cH
bg:
	ac = bS
	ak = fk
	aK = cI
	aL = cJ
d:
	hQ = m.G1
	if hQ != 0 {
		goto bh
	}
	fl = ak + 4
	if uint32(ac-11) < 3 {
		goto bi
	}
	fm = ak
bj:
	fn = 7
	if ac&fn == fn {
		goto bk
	}
	fo = fm
bl:
	fp = aK + aL + fo
bm:
	c = fp
a:
	hR = m.G1
	if hR == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 48
	fv = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(u)))
	fx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(u)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(u)+20))
	fB = *(*int32)(unsafe.Add(a, uint32(u)+24))
	fC = *(*int32)(unsafe.Add(a, uint32(u)+28))
	fD = *(*int32)(unsafe.Add(a, uint32(u)+32))
	fE = *(*int32)(unsafe.Add(a, uint32(u)+36))
	fF = *(*int32)(unsafe.Add(a, uint32(u)+40))
	fG = *(*int32)(unsafe.Add(a, uint32(u)+44))
	fH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	q = fw
	e = fH
	cK = fx
	cL = fy
	X = fz
	E = fA
	z = fB
	h = fC
	V = fD
	F = fE
	A = fF
	B = fG
	goto n
c:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = U
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(x))) = H
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = T
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 48
	m.StepsLeft = b
	return 0
o:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	C = fO
	goto p
q:
	fQ = *(*int32)(unsafe.Add(a, uint32(q)))
	v = -6
	r = fQ
	goto r
s:
	switch r {
	case 0:
		s = q
		c6 = v
		c7 = r
		b5 = X
		c8 = E
		goto M
	case 1:
		bP = q
		fd = e
		fe = v
		ff = r
		fg = h
		goto bd
	case 2, 3:
		d7 = q
		d8 = e
		d9 = v
		ea = r
		eb = X
		ec = E
		ed = z
		ee = h
		ef = V
		eg = F
		eh = A
		ei = B
		goto am
	case 4:
		bf = q
		cE = e
		e8 = v
		e9 = r
		fa = h
		goto bb
	case 5:
		d = q
		bK = e
		eL = v
		eM = r
		eN = X
		eO = E
		eP = z
		ah = h
		eQ = V
		eR = F
		eS = A
		eT = B
		goto a1
	case 6:
		t = q
		o = e
		ag = v
		et = r
		eu = X
		cq = E
		au = z
		w = h
		av = V
		aw = F
		ax = A
		ay = B
		goto ay
	case 7:
		aq = q
		by = e
		ej = v
		ek = r
		ck = X
		ar = E
		cl = z
		as = h
		cm = V
		cn = F
		co = A
		cp = B
		goto ao
	case 8:
	case 9:
		cR = q
		cS = v
		cT = r
		cU = X
		goto B
	case 10:
		e3 = q
		e4 = e
		e5 = v
		e6 = r
		e7 = h
		goto a9
	default:
		i = q
		j = e
		g = v
		k = r
		l = E
		n = h
		goto b
	}
	cM = 0
	goto t
v:
	fT = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	bh = fT
	goto w
x:
	m.StepsLeft = b - 1
	fV = Fn8898(m, bh, e)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		H = aM
		I = e
		J = bg
		K = bh
		L = bT
		N = E
		O = z
		P = h
		Q = V
		R = F
		S = A
		T = B
		U = 0
		goto c
	}
	aN = fV
	goto y
z:
	cP = 0
	bU = base.B2i32(cP <= aN)
	if bU == cP {
		goto bo
	}
	bV = bg + aN
	bW = base.B2i32(bV <= 536870911)
	if bW == 0 {
		goto bp
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	if bX != 0 {
		aM = bX
		bg = bV
		cN = bW
		bT = bU
		goto u
	}
	bY = bX
	bZ = bV
	b0 = bW
	cQ = bU
	goto A
bo:
	m.StepsLeft = b
	return aN
bp:
	m.StepsLeft = b
	return -226
C:
	cV = cT
	goto D
F:
	f1 = *(*int32)(unsafe.Add(a, uint32(al+4)))
	bj = f1
	goto G
H:
	m.StepsLeft = b - 1
	f3 = Fn8898(m, bj, e)
	a = m.M
	b = m.StepsLeft
	cX = 1
	f4 = m.G1
	if f4 == cX {
		H = al
		I = e
		J = b1
		K = aO
		L = bj
		N = bi
		O = z
		P = h
		Q = V
		R = F
		S = A
		T = B
		U = cX
		goto c
	}
	aP = f3
	goto I
J:
	if aP < 0 {
		i = al
		j = e
		g = aP
		k = aO
		l = bi
		n = h
		goto b
	}
	bk = aP + aO
	b2 = bk + 10
	bl = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if bl != 0 {
		goto bq
	}
	aQ = bk
br:
	cY = 0
	cZ = base.B2i32(bl == cY)
	if cZ == cY {
		goto bs
	}
	c1 = cZ
bt:
	c2 = bl
	b3 = bk
	c3 = b2
	c4 = c1
	b4 = aQ
	goto K
bq:
	aQ = b2
	goto br
bs:
	c0 = base.B2i32(aQ <= 536870911)
	if aQ <= 536870911 {
		al = bl
		b1 = bk
		aO = b2
		cW = c0
		bi = aQ
		goto E
	}
	c1 = c0
	goto bt
L:
	if 536870911 < b4 {
		goto bu
	}
	c5 = b3
bv:
	m.StepsLeft = b
	return c5
bu:
	c5 = -226
	goto bv
N:
	c9 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	bm = base.B2i32(c9&1 == 0)
	aR = c9
	goto O
P:
	if bm == 0 {
		goto bw
	}
	db = *(*int32)(unsafe.Add(a, uint32(s+4)))
	dc = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if uint32(dc) <= uint32(db) {
		goto bx
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e+60)))
	dd = *(*int32)(unsafe.Add(a, uint32(b8+8)))
	ga = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	aS = base.B2i32(dd == ga)
	aT = dc
	bn = dd
	aU = db
	Y = b8
	goto Q
bw:
	b6 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	da = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if uint32(b6) <= uint32(da) {
		goto by
	}
	b7 = b6 - da
	f9 = base.B2i32(uint32(b7) <= 536870911)
	if uint32(b7) <= 536870911 {
		aZ = b7
		dT = f9
		dU = b6
		dV = bm
		dW = b5
		dX = aR
		dY = z
		dZ = h
		d0 = V
		d1 = F
		d2 = A
		d3 = B
		goto ak
	}
	m.StepsLeft = b
	return -226
by:
	m.StepsLeft = b
	return 0
bx:
	m.StepsLeft = b
	return 0
R:
	de = gb
	goto S
T:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(C == 2) != 0 {
		goto bz
	}
	df = bn
bA:
	gf = m.G1
	if gf != 0 {
		goto bB
	}
	dg = s + 8
	gg = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = dg
	di = gg
bC:
	dj = dh
	bo = di
	am = df
	goto U
bz:
	m.StepsLeft = b - 1
	gd = Fn8919(m, aU, aT, Y)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		H = s
		I = aS
		J = aT
		K = bn
		L = aU
		N = aR
		O = z
		P = h
		Q = Y
		R = F
		S = A
		T = B
		U = 2
		goto c
	}
	df = gd
	goto bA
bB:
	dh = aS
	di = aT
	goto bC
V:
	dk = am + aU
	bp = base.B2i32(uint32(dk) < uint32(bo))
	b9 = dk
	ca = 0
	aV = aR & 2
	goto W
X:
	if bp != 0 {
		dl = am
		dm = 0
		bq = Y + 12
		br = Y + 8
		goto Y
	}
	dK = bp
	dL = bo
	D = am
	aX = am
	dM = b9
	dN = z
	W = ca
	dO = A
	dP = B
	goto ai
aa:
	dp = *(*int32)(unsafe.Add(a, uint32(br)))
	gk = *(*int32)(unsafe.Add(a, uint32(bq)))
	bt = dp
	aW = base.B2i32(dp == gk)
	goto ab
ac:
	dq = gl
	goto ad
ae:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(C == 3) != 0 {
		goto bD
	}
	dr = bt
bE:
	G = dr
	goto af
bD:
	m.StepsLeft = b - 1
	gn = Fn8919(m, ae, bs, Y)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		H = s
		I = bt
		J = bs
		K = Z
		L = ad
		N = ae
		O = aW
		P = an
		Q = Y
		R = aV
		S = bq
		T = br
		U = 3
		goto c
	}
	dr = gn
	goto bE
ag:
	ds = 0
	if base.B2i32(aV == ds)&base.B2i32(G != ad) == ds {
		goto bF
	}
	du = -226
	if 536870911 < uint32(Z) {
		i = s
		j = G
		g = du
		k = Z
		l = ae
		n = an
		goto b
	}
	dv = ad - 1
	bu = base.I32_div_u_s(dv+Z, ad)
	switch dv {
	case 0:
		goto bG
	case 1:
		goto bH
	case 2:
		goto bI
	default:
		ao = 5
		ap = 13
	}
g:
	dy = ao + 4
	if uint32(ap-11) < 3 {
		goto bJ
	}
	dz = ao
bK:
	dA = 7
	if ap&dA == dA {
		goto bL
	}
	dB = dz
bM:
	bv = Z + an + dB
	gr = base.B2i32(536870911 < bv)
	if 536870911 < bv {
		i = s
		j = G
		g = du
		k = G
		l = ae
		n = bv
		goto b
	}
	cc = G
	cd = G
	ce = gr
	cf = bv
bN:
	bw = *(*int32)(unsafe.Add(a, uint32(s+8)))
	bx = G + ae
	dC = base.B2i32(uint32(bx) < uint32(bw))
	if uint32(bx) < uint32(bw) {
		dn = dC
		bs = bw
		Z = cc
		ad = cd
		ae = bx
		do = ce
		an = cf
		goto Z
	}
	dD = dC
	dE = bw
	dF = cc
	dG = cd
	dH = bx
	dI = ce
	dJ = cf
	goto ah
bF:
	dt = G + Z
	if dt <= 536870911 {
		cc = dt
		cd = ad
		ce = aW
		cf = an
		goto bN
	}
	m.StepsLeft = b
	return -226
l:
	if cb == 13 {
		goto bO
	}
	dx = 1
bP:
	ao = dx
	ap = cb
	goto g
bI:
	ao = 1
	ap = 12
	goto g
bH:
	if uint32(bu-1) < 3 {
		goto bQ
	}
	ao = 1
	ap = 11
	goto g
bG:
	dw = 1
	if !(uint32(bu-dw) < 5) {
		ao = dw
		ap = 7
		goto g
	}
	cb = bu + 1
	goto l
bQ:
	cb = bu + 7
	goto l
bO:
	dx = 5
	goto bP
bJ:
	dz = dy
	goto bK
bL:
	dB = dy
	goto bM
aj:
	if 536870911 < uint32(D) {
		goto bR
	}
	aY = base.I32_div_u_s(D+aX-1, aX)
	if aV != 0 {
		goto bS
	}
	dS = 5
	switch aX - 1 {
	case 0:
		goto bT
	case 1:
		goto bU
	case 2:
		goto bV
	default:
		ac = 13
		ak = dS
		aK = D
		aL = W
		goto d
	}
bR:
	m.StepsLeft = b
	return -226
bS:
	dQ = 1
	if aY == dQ {
		goto bW
	}
	dR = 15
bX:
	ac = dR
	ak = dQ
	aK = D
	aL = W
	goto d
bW:
	dR = 14
	goto bX
bV:
	ac = 12
	ak = 1
	aK = D
	aL = W
	goto d
bU:
	if uint32(aY-1) < 3 {
		goto bY
	}
	ac = 11
	ak = 1
	aK = D
	aL = W
	goto d
bT:
	cg = 1
	if !(uint32(aY-cg) < 5) {
		ac = 7
		ak = cg
		aK = D
		aL = W
		goto d
	}
	bS = aY + 1
	cH = cg
	cI = D
	cJ = W
	goto k
bY:
	bS = aY + 7
	cH = dS
	cI = D
	cJ = W
	goto k
al:
	ch = 5
	ci = 1
	if uint32(ch) <= uint32(aZ-ci) {
		goto bZ
	}
	cj = aZ + ci
b0:
	if uint32(cj-11) < 3 {
		goto b1
	}
	d4 = ci
b2:
	d5 = 7
	if cj&d5 == d5 {
		goto b3
	}
	d6 = d4
b4:
	c = d6 + aZ
	goto a
bZ:
	cj = 7
	goto b0
b1:
	d4 = ch
	goto b2
b3:
	d6 = ch
	goto b4
an:
	m.StepsLeft = b
	return 1
ap:
	el = aq + 8
	gw = *(*int32)(unsafe.Add(a, uint32(el)))
	at = gw
	bz = el
	goto aq
ar:
	aa = 0
	ep = at
	eq = bz
	goto aw
as:
	m.StepsLeft = b - 1
	gz = Fn8898(m, at, by)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		H = aq
		I = by
		J = at
		K = bz
		L = ck
		N = ar
		O = cl
		P = as
		Q = cm
		R = cn
		S = co
		T = cp
		U = 4
		goto c
	}
	af = gz
	goto at
au:
	em = base.B2i32(af < 0)
	if af < 0 {
		i = aq
		j = af
		g = af
		k = em
		l = ar
		n = as
		goto b
	}
	en = af
	eo = em
	goto av
ax:
	bA = 1
	bB = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	er = base.B2i32(base.I32_popcnt(bB) != bA)
	if base.I32_popcnt(bB) != bA {
		i = bB
		j = aa
		g = bA
		k = er
		l = ar
		n = as
		goto b
	}
	es = base.I32_ctz(bB) - 10
	switch es {
	case 0:
		goto b5
	case 1:
		goto b6
	case 2:
		goto b7
	case 3:
	default:
		i = es
		j = aa
		g = bA
		k = er
		l = ar
		n = as
		goto b
	}
	c = aa + 10
	goto a
b7:
	c = aa + 5
	goto a
b6:
	c = aa + 6
	goto a
b5:
	c = aa + 2
	goto a
az:
	ev = *(*int32)(unsafe.Add(a, uint32(t+8)))
	a0 = ev
	bC = base.B2i32(ev == 2)
	goto aA
aB:
	if bC != 0 {
		bJ = t
		aC = o
		cz = ag
		eH = a0
		eI = bC
		eJ = cq
		goto aV
	}
	ew = t + 24
	gF = *(*int32)(unsafe.Add(a, uint32(ew)))
	cr = ew
	a1 = gF
	goto aC
aD:
	az = a0
	p = 0
	goto aI
aE:
	m.StepsLeft = b - 1
	gI = Fn8898(m, a1, o)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		H = t
		I = o
		J = ag
		K = a0
		L = cr
		N = a1
		O = au
		P = w
		Q = av
		R = aw
		S = ax
		T = ay
		U = 5
		goto c
	}
	bD = gI
	goto aF
aG:
	if !(bD < 0) {
		gL = *(*int32)(unsafe.Add(a, uint32(t+8)))
		ex = gL
		goto aH
	}
	m.StepsLeft = b
	return bD
aJ:
	gN = base.B2i32(base.I32_popcnt(az) != 1)
	if base.I32_popcnt(az) != 1 {
		i = t
		j = o
		g = ag
		k = az
		l = p
		n = w
		goto b
	}
	a2 = base.I32_ctz(az)
	aA = gN
	goto aK
aL:
	switch a2 {
	case 0:
		goto b8
	default:
		i = t
		j = o
		g = ag
		k = a2
		l = p
		n = w
		goto b
	case 2:
		goto b9
	case 3:
	case 4:
		eD = t
		eE = ag
		eF = a2
		eG = aA
		goto aU
	}
	eB = -11
	bE = *(*int32)(unsafe.Add(a, uint32(t+24)))
	eC = *(*int32)(unsafe.Add(a, uint32(bE)))
	gR = base.B2i32(eC != 9)
	if eC != 9 {
		i = bE
		j = o
		g = eB
		k = gR
		l = p
		n = w
		goto b
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	bF = bE
	a4 = eB
	bG = gS
	goto aM
b9:
	c = p + 2
	goto a
b8:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	ey = 0
	cs = base.B2i32(gP&1 == ey)
	if cs != ey {
		c = p + 6
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o+40)))
	ez = *(*int32)(unsafe.Add(a, uint32(t+12)))
	ct = base.B2i32(31 < ez)
	if ct == 0 {
		goto ca
	}
	gQ = base.B2i32(a3&1 == 0)
	if a3&1 == 0 {
		cu = gQ
		cv = ct
		cw = a3
		cx = cs
		cy = aA
		goto i
	}
cb:
	c = p + 17
	goto a
ca:
	eA = int32(uint32(a3)>>(uint(ez)%32)) & 1
	if eA != 0 {
		goto cb
	}
	cu = eA
	cv = ct
	cw = a3
	cx = cs
	cy = aA
	goto i
aN:
	m.StepsLeft = b - 1
	gU = Fn8898(m, bG, o)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		H = bF
		I = o
		J = a4
		K = bG
		L = aA
		N = p
		O = au
		P = w
		Q = av
		R = aw
		S = ax
		T = ay
		U = 6
		goto c
	}
	ab = gU
	goto aO
aP:
	if ab < 0 {
		goto cc
	}
	bH = *(*int32)(unsafe.Add(a, uint32(bF+8)))
	if bH == 0 {
		i = bH
		j = o
		g = a4
		k = ab
		l = p
		n = w
		goto b
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	a5 = bH
	bI = gX
	goto aQ
cc:
	m.StepsLeft = b
	return ab
aR:
	m.StepsLeft = b - 1
	gZ = Fn8898(m, bI, o)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		H = a5
		I = o
		J = a4
		K = ab
		L = bI
		N = p
		O = au
		P = w
		Q = av
		R = aw
		S = ax
		T = ay
		U = 7
		goto c
	}
	aB = gZ
	goto aS
aT:
	g2 = base.B2i32(aB < 0)
	if aB < 0 {
		i = a5
		j = g2
		g = aB
		k = ab
		l = p
		n = w
		goto b
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	if g3 == 0 {
		c = aB + (ab + 12)
		goto a
	}
	m.StepsLeft = b
	return -124
aW:
	cA = aC + 52
	g7 = *(*int32)(unsafe.Add(a, uint32(cA)))
	eK = *(*int32)(unsafe.Add(a, uint32(bJ+16)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = eK
	g8 = *(*int32)(unsafe.Add(a, uint32(bJ+24)))
	a6 = g8
	a7 = cA
	cB = eK
	a8 = g7
	goto aX
aY:
	m.StepsLeft = b - 1
	ha = Fn8898(m, a6, aC)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		H = a6
		I = aC
		J = cz
		K = a7
		L = cB
		N = a8
		O = au
		P = w
		Q = av
		R = aw
		S = ax
		T = ay
		U = 8
		goto c
	}
	cC = ha
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	i = a6
	j = aC
	g = cC
	k = a7
	l = a8
	n = w
	goto b
a2:
	he = *(*int32)(unsafe.Add(a, uint32(d+16)))
	hf = *(*int32)(unsafe.Add(a, uint32(d+24)))
	eU = d + 8
	hg = *(*int32)(unsafe.Add(a, uint32(eU)))
	bL = hg
	aD = he
	cD = hf
	a9 = eU
	goto a3
a4:
	m.StepsLeft = b - 1
	hi = Fn8898(m, bL, bK)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		H = d
		I = bK
		J = bL
		K = aD
		L = cD
		N = a9
		O = eP
		P = ah
		Q = eQ
		R = eR
		S = eS
		T = eT
		U = 9
		goto c
	}
	f = hi
	goto a5
a6:
	hl = base.B2i32(f < 0)
	if f < 0 {
		i = d
		j = hl
		g = f
		k = aD
		l = a9
		n = ah
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(a9)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	if hn != 3 {
		goto h
	}
	ho = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if ho == 0 {
		goto h
	}
	if aD != -1 {
		goto h
	}
	hp = *(*int32)(unsafe.Add(a, uint32(d+12)))
	eV = f * hp
	hq = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if hq != 0 {
		c = eV + 2
		goto a
	}
	c = eV + 1
	goto a
h:
	if cD != 0 {
		goto cd
	}
	ai = f
ce:
	if aD == -1 {
		goto cf
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if aE != 0 {
		goto cg
	}
ch:
	hv = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if hv == 0 {
		goto ci
	}
	c = f + 5
	goto a
cd:
	ai = f + 6
	goto ce
cg:
	hw = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if hw == 0 {
		goto cj
	}
	eZ = f + 5
	if 2 <= aE {
		goto ck
	}
cl:
	e0 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c = eZ*(aE-e0) + e0*f
	goto a
cf:
	bM = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if 2 <= bM {
		goto cm
	}
cn:
	eW = f * bM
	if bM == 1 {
		goto co
	}
	eX = eW
cp:
	if 50 < uint32(f) {
		goto cq
	}
	bN = eW
cr:
	hs = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if hs != 0 {
		goto cs
	}
	c = ai + bN + 10
	goto a
ct:
	eY = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if eY == 0 {
		goto ch
	}
	hu = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aF = d
	aG = ai
	aj = f
	ba = eY
	bO = base.B2i32(hu == 0)
	aH = ah
	goto j
cm:
	hr = base.I32_div_u_s(int32(50), bM)
	if uint32(hr) < uint32(f) {
		goto ct
	}
	goto cn
co:
	eX = 5
	goto cp
cq:
	bN = eX
	goto cr
cs:
	ht = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if ht != 0 {
		c = ai + bN + 11
		goto a
	}
	c = ai + bN + 10
	goto a
ci:
	m.StepsLeft = b
	return 0
cj:
	aF = d
	aG = ai
	aj = f
	ba = aE
	bO = 1
	aH = ah
	goto j
ck:
	hx = base.I32_div_u_s(int32(50), aE)
	if uint32(hx) < uint32(eZ) {
		bb = d
		aI = ai
		bc = f
		bd = aE
		be = ah
		goto f
	}
	goto cl
a7:
	m.StepsLeft = b
	return g
a8:
	hA = base.B2i32(ba != 1)
	if ba != 1 {
		bb = aF
		aI = aG
		bc = aj
		bd = hA
		be = aH
		goto f
	}
	e1 = base.B2i32(bO == 0)
	if bO == 0 {
		bb = aF
		aI = aG
		bc = aj
		bd = e1
		be = aH
		goto f
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if e2 != 0 {
		bb = e2
		aI = aG
		bc = aj
		bd = e1
		be = aH
		goto f
	}
	c = aj + 10
	goto a
ba:
	m.StepsLeft = b
	return 5
bc:
	cF = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(bf+5))))
	if hE&32 != 0 {
		c = cF<<1 + 13
		goto a
	}
	if cF != 1 {
		c = cF<<1 + 5
		goto a
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(cE+52))))
	if hF&1 != 0 {
		goto cu
	}
	fb = 3
	hG = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	if hG < fb {
		goto cv
	}
	fc = fb
cw:
	m.StepsLeft = b
	return fc
cu:
	m.StepsLeft = b
	return 3
cv:
	fc = 1
	goto cw
be:
	fh = *(*int32)(unsafe.Add(a, uint32(bP+40)))
	if fh == 0 {
		goto cx
	}
	hI = *(*int32)(unsafe.Add(a, uint32(fd+60)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI+12)))
	if 1 < hJ {
		goto cy
	}
	cG = 0
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = 40
	bR = bP + cG
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(bR+8))))
	if hK != 0 {
		aJ = bQ
		goto e
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(bR+9))))
	if hL != 0 {
		aJ = bQ
		goto e
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(bR+10))))
	if hM != 0 {
		aJ = bQ
		goto e
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(bR+11))))
	if hN != 0 {
		aJ = bQ
		goto e
	}
	fi = cG + 4
	if fi != 32 {
		cG = fi
		goto cz
	}
	aJ = 8
e:
	hO = *(*int32)(unsafe.Add(a, uint32(fh+4)))
	c = aJ + hO
	goto a
cx:
	m.StepsLeft = b
	return 33
cy:
	aJ = 8
	goto e
bf:
	if bS == 13 {
		goto cA
	}
	fj = 1
cB:
	fk = fj
	goto bg
cA:
	fj = 5
	goto cB
bh:
	fp = ac
	goto bm
bi:
	fm = fl
	goto bj
bk:
	fo = fl
	goto bl
bn:
	if 536870911 < c {
		goto cC
	}
	fq = c
cD:
	m.StepsLeft = b
	return fq
cC:
	fq = -226
	goto cD
}
func Fn9623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, h0, h1, h2, h3, h4, f, h5, h6, h7, h8, h9, ia, ib, ic, id int32
	var ie, ig, ih, ii, ij, ik, il, z, ai, c, cD, eC, aj, ak, L, al int32
	var az, am, G, eD, an, A, B, im, in, io, ip, iq, ir, is, d, it int32
	var iu, cE, ao, W, iv, eE, aA, iw, ix, iy, iz, iA, aB, iB, iC, iD int32
	var iE, iF, H, eF, eG, cF, cG, iG, iH, iI, iJ, iK, iL, iM, bh, iN int32
	var eH, bi, bj, iO, eI, iP, eJ, iQ, iR, Q, iS, bk, cH, bl, bm, iT int32
	var eK, eL, bn, bo, iU, eM, iV, iW, eN, iX, eO, cI, iY, iZ, eP, i0 int32
	var eQ, eR, cJ, cK, i1, i2, i3, i4, eS, X, i5, eT, cL, cM, cN, cO int32
	var cP, i6, i7, i8, i9, ja, jb, aC, jc, jd, je, jf, jg, bp, jh, ji int32
	var aD, aE, jj, aF, jk, jl, jm, jn, jo, Y, jp, jq, jr, js, jt, ju int32
	var jv, cQ, aG, cR, eU, eV, bq, br, jw, jx, jy, jz, jA, jB, jC, bs int32
	var jD, jE, eW, bt, bu, jF, jG, bv, jH, eX, eY, jI, jJ, aH, jK, eZ int32
	var bw, jL, e0, jM, e1, jN, Z, jO, e2, jP, e3, cS, cT, jQ, jR, jS int32
	var cU, jT, cV, cW, cX, cY, cZ, jU, jV, jW, jX, jY, jZ, aa, j0, j1 int32
	var j2, e4, e5, j3, c0, j4, e6, aI, e7, j5, c1, c2, c3, c4, c5, c6 int32
	var j6, e8, j7, j8, j9, ka, kb, e9, kc, kd, c7, fa, ke, kf, kg, kh int32
	var ki, kj, kk, fb, kl, km, bx, kn, c8, c9, ko, fc, kp, kq, kr, ks int32
	var kt, ku, kv, kw, fd, kx, ky, kz, kA, kB, da, db, ap, by, kC, fe int32
	var ff, fg, fh, bz, aq, fi, ab, bA, fj, fk, aJ, kD, fl, C, dc, kE int32
	var kF, bB, fm, ar, bC, fn, fo, fp, fq, fr, kG, fs, aK, bD, kH, ft int32
	var dd, kI, fu, de, df, dg, bE, dh, di, kJ, kK, kL, fv, fw, fx, fy int32
	var fz, kM, fA, dj, dk, dl, dm, dn, do, dp, kN, fB, dq, fC, fD, kO int32
	var fE, D, E, dr, ds, aL, dt, aM, g, F, e, kP, aN, kQ, kR, kS int32
	var kT, kU, aO, kV, kW, kX, kY, kZ, I, fF, fG, du, dv, k0, k1, k2 int32
	var k3, k4, k5, k6, bF, k7, fH, bG, bH, k8, fI, k9, fJ, la, lb, R int32
	var lc, bI, dw, bJ, bK, ld, fK, fL, bL, bM, le, fM, lf, lg, fN, lh int32
	var fO, dx, li, lj, fP, lk, fQ, fR, dy, dz, ll, lm, ln, lo, fS, ac int32
	var lp, fT, dA, dB, dC, dD, dE, lq, lr, ls, lt, lu, lv, aP, lw, lx int32
	var ly, lz, lA, fU, bN, bO, bP, lB, fV, fW, bQ, bR, lC, fX, lD, lE int32
	var lF, fY, bS, lG, fZ, f0, lH, lI, dF, f1, lJ, f2, f3, f4, f5, J int32
	var lK, f6, bT, aQ, lL, f7, aR, f8, f9, lM, dG, ga, lN, lO, gb, lP int32
	var bU, ad, bV, bW, bX, lQ, bY, gc, dH, gd, ge, as, K, bZ, lR, dI int32
	var gf, dJ, dK, gg, lS, dL, gh, lT, lU, dM, gi, dN, b0, aS, aT, lV int32
	var b1, aU, lW, lX, lY, lZ, l3, b2, l4, l5, l6, l7, ae, gj, gk, b3 int32
	var l8, l9, ma, mb, mc, md, me, b4, mf, mg, gl, mh, dO, N, gm, mi int32
	var gn, dP, b5, mj, dQ, mk, gp, ml, mm, b6, mn, mo, gq, mp, dR, mq int32
	var gr, gs, mr, ms, mt, dS, dT, dU, mu, mv, mw, mx, my, mz, b7, mA int32
	var mB, mC, gt, mD, aV, mE, b8, mF, dV, gu, mG, dW, gv, gw, mH, mI int32
	var gx, aW, mJ, gy, dX, mK, gz, aX, gA, aY, gB, gC, mL, gD, mM, gE int32
	var mN, dY, aZ, a0, a1, a2, a3, mO, gF, gG, b9, ca, mP, gH, mQ, mR int32
	var mS, gI, cb, mT, gJ, gK, mU, mV, dZ, gL, mW, gM, gN, gO, d0, mX int32
	var cc, cd, mY, mZ, m0, d1, m1, ce, cf, cg, ch, a4, a5, ci, O, P int32
	var m2, gP, gQ, m3, gR, d2, d3, gS, m4, gT, gU, gV, gW, gX, at, af int32
	var S, gY, T, gZ, au, m5, m6, m7, av, aw, m8, m9, na, nb, ag, nc int32
	var a6, nd, ne, nf, ng, g0, d4, nh, a7, g1, ni, g2, nj, nk, a8, ax int32
	var g3, g4, a9, ay, nl, g5, g6, g7, g8, cj, g9, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, ed, nm, nn, ck, no, np, nq, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, en, nr, ha, ns, nt, nu, nv, nw, hb, nx, ny, eo, cl int32
	var nz, nA, nB, nC, nD, nE, nF, hc, nG, nH, hd, nI, he, nJ, nK, nL int32
	var nM, nN, nO, nP, nQ, hf, nR, nS, nT, nU, nV, hg, hh, hi, hj, hk int32
	var hl, hm, hn, ho, hp, nW, hq, nX, nY, hr, hs, ht, ep, ba, hu, cm int32
	var ah, cn, co, bb, cp, cq, nZ, cr, n0, n1, hv, hw, cs, ct, n2, hx int32
	var n3, n4, n5, hy, cu, n6, hz, hA, n7, n8, eq, U, n9, oa, hB, hC int32
	var hD, cv, cw, ob, hE, hF, er, bc, cx, oc, od, hG, cy, bd, hH, hI int32
	var be, oe, of, og, bf, V, oh, bg, oi, oj, ok, ol, hJ, cz, om, hK int32
	var es, et, on, hL, hM, eu, ev, oo, hN, op, oq, or, os, ot, hO, ou int32
	var ov, ew, cA, ow, ox, oy, oz, oA, oB, oC, hP, oD, oE, hQ, oF, hR int32
	var oG, oH, oI, oJ, oK, oL, oM, oN, hS, oO, oP, oQ, oR, oS, ex, cB int32
	var oT, hT, hU, ey, oU, oV, ez, oW, cC, oX, oY, eA, oZ, eB, hV, o0 int32
	var hW, o1, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, o2, o3, o4, o5, o6, o7, x, o8, o9, pa int32
	var hX, hY, hZ int64
	y = 0
	h0 = m.G1
	if h0 == 2 {
		goto H
	}
	z = l0
	ai = l1
	c = l2
	cD = y
	eC = y
	aj = y
	ak = y
	L = y
	al = y
	az = y
	am = y
	G = y
	eD = y
	an = y
	A = y
	B = y
I:
	im = m.G1
	if im == 2 {
		goto J
	}
	d = y
K:
	it = m.G1
	if it == 0 {
		goto L
	}
	ao = eC
	W = eD
M:
	iv = m.G1
	eE = 0
	if base.B2i32(iv == eE)|base.B2i32(d == eE) != 0 {
		goto N
	}
O:
	jg = m.G1
	if jg != 0 {
		goto P
	}
	bp = base.B2i32(uint32(z) < 256)
Q:
	jh = m.G1
	if jh == 0 {
		goto R
	}
	aD = bp
	aE = ao
S:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(d == 1) != 0 {
		goto T
	}
	c0 = am
U:
	j4 = m.G1
	if j4 == 0 {
		da = aD
		db = aE
		ap = c0
		by = an
		goto p
	}
	e6 = aD
	aI = aE
	e7 = c0
V:
	j5 = m.G1
	if j5 == 0 {
		goto W
	}
	c4 = e6
	c5 = aI
	c6 = e7
X:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(d == 2) != 0 {
		goto Y
	}
Z:
	kB = m.G1
	if kB == 0 {
		goto aa
	}
	da = c4
	db = c5
	ap = c6
	by = an
p:
	kC = m.G1
	if kC == 0 {
		goto ab
	}
	ff = db
	fg = aj
	fh = az
ac:
	bz = z
	aq = ai
	fi = da
	ab = ff
	bA = fg
	fj = ak
	fk = al
	aJ = fh
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kD = m.G1
	if kD == 0 {
		goto ae
	}
	C = fi
	dc = fk
af:
	kE = m.G1
	if kE == 0 {
		goto ag
	}
	df = bz
	dg = aq
	bE = ab
	dh = fj
	di = dc
ah:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(d == 3) != 0 {
		goto ai
	}
aj:
	kL = m.G1
	if kL == 0 {
		goto ak
	}
	fv = df
	fw = dg
	fx = bE
	fy = dh
	fz = di
al:
	kM = m.G1
	if kM != 0 {
		goto am
	}
	fA = aJ + 1
an:
	dj = fv
	dk = fw
	dl = C
	dm = fx
	dn = fy
	do = fz
	dp = fA
ao:
	kN = m.G1
	if kN == 0 {
		goto ap
	}
	fC = dm
	fD = bA
aq:
	kO = m.G1
	if kO != 0 {
		goto ar
	}
	fE = 1
as:
	D = dj
	E = dk
	dr = dl
	ds = fC
	aL = fD
	dt = dn
	aM = do
	g = dp
	F = ap
	e = fE
at:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(d == 4) != 0 {
		goto au
	}
av:
	lA = m.G1
	if lA == 0 {
		goto aw
	}
	bN = dr
	bO = ds
	bP = dt
ax:
	lB = m.G1
	if lB == 0 {
		goto ay
	}
	bQ = bN
	bR = bO
az:
	lC = m.G1
	if bQ != 0 {
		goto aA
	}
	fX = 1
aB:
	if fX != 0 {
		goto aC
	}
	bS = bR
aD:
	lG = m.G1
	if lG == 0 {
		goto aE
	}
	f2 = bS
	f3 = bP
aF:
	f4 = bQ
	f5 = f2
	J = f3
aG:
	lK = m.G1
	if lK == 0 {
		goto aH
	}
	bT = f4
	aQ = f5
aI:
	lL = m.G1
	if lL == 0 {
		goto aJ
	}
	ad = bT
	bV = aQ
	bW = aL
	bX = aM
aK:
	lQ = m.G1
	if lQ == 0 {
		goto aL
	}
	as = ad
	K = bV
	bZ = bW
aM:
	lR = m.G1
	if lR == 0 {
		goto aN
	}
	dN = as
	b0 = bZ
	aS = L
	aT = bX
aO:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(d == 6) != 0 {
		goto aP
	}
	aV = J
aQ:
	mE = m.G1
	if mE == 0 {
		goto aR
	}
	aX = dN
	gA = b0
	aY = aV
	gB = aS
	gC = aT
aS:
	mL = m.G1
	if mL == 0 {
		goto aT
	}
	dY = gA
	aZ = gB
	a0 = gC
	a1 = G
	a2 = A
	a3 = B
aU:
	mO = m.G1
	if mO == 0 {
		goto aV
	}
	b9 = aX
	ca = dY
aW:
	mP = m.G1
	if ca != 0 {
		goto aX
	}
	gH = 1
aY:
	if gH != 0 {
		goto aZ
	}
	cb = b9
a0:
	mT = m.G1
	if mT == 0 {
		goto a1
	}
	gM = cb
	gN = ca
a2:
	gO = gM
	d0 = gN
a3:
	mX = m.G1
	if mX == 0 {
		goto a4
	}
	cc = gO
	cd = d0
a5:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(d == 8) != 0 {
		goto a6
	}
	d1 = cc
a7:
	m1 = m.G1
	if m1 == 0 {
		goto a8
	}
a9:
	ce = d1
	cf = K
	cg = cd
	ch = aY
	a4 = aZ
	a5 = a0
	ci = a1
	O = a2
	P = a3
f:
	m2 = m.G1
	if m2 == 0 {
		goto ba
	}
	gT = ce
	gU = cf
	gV = cg
	gW = ch
	gX = a5
	at = ci
bb:
	af = gT
	S = gU
	gY = gV
	T = gW
	gZ = a4
	au = gX
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m5 = m.G1
	if m5 == 0 {
		goto bd
	}
	av = gY
	aw = gZ
be:
	m8 = m.G1
	if m8 == 0 {
		goto bf
	}
bg:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(d == 9) != 0 {
		goto bh
	}
	ag = av
bi:
	nc = m.G1
	if nc == 0 {
		goto bj
	}
	a6 = aw
bk:
	nd = m.G1
	if nd|a6 != 0 {
		goto bl
	}
	d4 = ag >> 1
bm:
	nh = m.G1
	if nh == 0 {
		goto bn
	}
	a7 = d4
	g1 = a6
bo:
	ni = m.G1
	if ni == 0 {
		goto bp
	}
	g3 = a7
	g4 = g1
bq:
	a9 = g3
	ay = g4
g:
	nl = m.G1
	if nl == 0 {
		goto br
	}
	d5 = af
	d6 = S
	d7 = a9
	d8 = T
	d9 = ay
	ea = au
	eb = at
	ec = O
	ed = P
bs:
	nm = m.G1
	if nm == 0 {
		goto bt
	}
	ck = D
bu:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(d == 11) != 0 {
		goto bv
	}
bw:
	nq = m.G1
	if nq == 0 {
		goto bx
	}
	ee = ck
	ef = d5
	eg = d6
	eh = d7
	ei = d8
	ej = d9
	ek = ea
	el = eb
	em = ec
	en = ed
by:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(d == 12) != 0 {
		goto bz
	}
bA:
	nV = m.G1
	if nV == 0 {
		goto bB
	}
	hg = ee
	hh = ef
	hi = eg
	hj = eh
	hk = ei
	hl = ej
	hm = ek
	hn = el
	ho = em
	hp = en
bC:
	nW = m.G1
	if nW == 0 {
		goto bD
	}
	hr = hh
	hs = hi
	ht = hj
bE:
	ep = hg
	ba = hr
	hu = hs
	cm = ht
	ah = hk
	cn = hl
	co = hm
	bb = hn
	cp = ho
	cq = hp
bF:
	nZ = m.G1
	if nZ == 0 {
		goto bG
	}
	cr = hu
bH:
	n0 = m.G1
	if n0 == 0 {
		goto bI
	}
	cs = ba
	ct = cr
bJ:
	n2 = m.G1
	if cs != 0 {
		goto bK
	}
	hx = 1
bL:
	if hx != 0 {
		goto bM
	}
	cu = ct
bN:
	n6 = m.G1
	if n6 == 0 {
		goto bO
	}
	hC = cs
	hD = cu
bP:
	cv = hC
	cw = hD
h:
	ob = m.G1
	if ob == 0 {
		goto bQ
	}
	er = cv
	bc = cw
	cx = cm
bR:
	oc = m.G1
	if oc == 0 {
		goto bS
	}
	hG = er
bT:
	cy = ep
	bd = E
	hH = hG
	hI = bc
	be = F
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oe = m.G1
	if oe == 0 {
		goto bV
	}
	bf = hH
	V = hI
bW:
	oh = m.G1
	if oh == 0 {
		goto bX
	}
	bg = bf
bY:
	oi = m.G1
	if oi|bg != 0 {
		goto bZ
	}
	cz = V >> 1
b0:
	om = m.G1
	if om == 0 {
		goto b1
	}
	es = bg
	et = cz
b2:
	on = m.G1
	if on == 0 {
		goto b3
	}
	eu = es
	ev = et
b4:
	oo = m.G1
	if base.B2i32(oo == 0)|base.B2i32(d == 15) != 0 {
		goto b5
	}
b6:
	oS = m.G1
	if oS == 0 {
		goto b7
	}
	ex = eu
	cB = ev
q:
	oT = m.G1
	if oT == 0 {
		goto b8
	}
b9:
	ey = cB
r:
	oU = m.G1
	if oU == 0 {
		goto ca
	}
	ez = ey
cb:
	oW = m.G1
	if oW|ez&532676608 == 0 {
		goto s
	}
	cC = ez
i:
	oX = m.G1
	if oX == 0 {
		goto cc
	}
s:
	oY = m.G1
	if oY == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + -64
	h4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(f)))
	h6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h9 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ia = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ib = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ic = *(*int32)(unsafe.Add(a, uint32(f)+32))
	id = *(*int32)(unsafe.Add(a, uint32(f)+36))
	ie = *(*int32)(unsafe.Add(a, uint32(f)+40))
	ig = *(*int32)(unsafe.Add(a, uint32(f)+44))
	ih = *(*int32)(unsafe.Add(a, uint32(f)+48))
	ii = *(*int32)(unsafe.Add(a, uint32(f)+52))
	ij = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ik = *(*int32)(unsafe.Add(a, uint32(f)+60))
	il = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = h5
	ai = il
	c = h6
	cD = h7
	eC = h8
	aj = h9
	ak = ia
	L = ib
	al = ic
	az = id
	am = ie
	G = ig
	eD = ih
	an = ii
	A = ij
	B = ik
	goto I
a:
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = w
	o4 = m.G2
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = o6 + 4
	o7 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = W
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+60)) = v
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa - -64
	m.StepsLeft = b
	return 0
J:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 4
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	d = is
	goto K
L:
	iu = m.G0
	cE = iu - 16
	m.G0 = cE
	ao = cE
	W = cE
	goto M
N:
	aA = 0
	iw = m.G1
	if iw == 2 {
		goto ce
	}
	H = c
	eF = aA
	eG = aA
	cF = aA
	cG = aA
cf:
	iG = m.G1
	if iG == 2 {
		goto cg
	}
	bh = aA
ch:
	iN = m.G1
	if iN == 0 {
		goto ci
	}
	bi = eF
	bj = eG
cj:
	iO = m.G1
	if bj != 0 {
		goto ck
	}
	eI = 1
cl:
	if eI == 0 {
		X = bi
		goto b
	}
	iP = m.G1
	eJ = 0
	if base.B2i32(iP == eJ)|base.B2i32(bh == eJ) != 0 {
		goto cm
	}
cn:
	iR = m.G1
	if iR == 0 {
		goto co
	}
	bk = bi
	cH = bj
	bl = cF
	bm = cG
cp:
	iT = m.G1
	if iT == 0 {
		goto cq
	}
	bn = bk
	bo = cH
cr:
	iU = m.G1
	if bo != 0 {
		goto cs
	}
	eM = 1
ct:
	if eM != 0 {
		goto cu
	}
	cI = bn
cv:
	iY = m.G1
	if iY == 0 {
		goto cw
	}
	eQ = cI
	eR = bo
cx:
	cJ = eQ
	cK = eR
cy:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(bh == 2) != 0 {
		goto cz
	}
cA:
	i3 = m.G1
	if i3 == 0 {
		goto cB
	}
	eS = cJ
cC:
	X = eS
b:
	i5 = m.G1
	eT = 3145728
	if base.B2i32(i5 == 0)&base.B2i32(X&eT == eT) != 0 {
		goto cD
	}
t:
	jf = m.G1
	if jf == 1 {
		h = z
		i = ai
		j = cD
		k = ao
		l = aj
		n = ak
		o = L
		p = al
		q = az
		r = am
		s = G
		t = an
		u = A
		v = B
		w = 0
		goto a
	}
	goto O
ce:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 20
	iA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iB = *(*int32)(unsafe.Add(a, uint32(aB)))
	iC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	iF = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	H = iB
	eF = iF
	eG = iC
	cF = iD
	cG = iE
	goto cf
j:
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = cP
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 4
	jb = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = H
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = cN
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = cO
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 20
	goto t
cg:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 4
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	bh = iM
	goto ch
ci:
	eH = *(*int32)(unsafe.Add(a, uint32(H)))
	bi = eH
	bj = base.B2i32(eH&1074288640 == 0)
	goto cj
ck:
	eI = iO
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn9491(m, H)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		cL = bi
		cM = bj
		cN = cF
		cO = cG
		cP = 0
		goto j
	}
	goto cn
co:
	Q = *(*int32)(unsafe.Add(a, uint32(H)))
	if Q&8192 == 0 {
		X = Q
		goto b
	}
	if H == 0 {
		X = Q
		goto b
	}
	if H&3 != 0 {
		X = Q
		goto b
	}
	if Q&1073745920 == 0 {
		X = Q
		goto b
	}
	iS = *(*int32)(unsafe.Add(a, uint32(H+12)))
	bk = Q
	cH = 1
	bl = iS
	bm = base.B2i32(uint32(Q&532676608) < 12582912)
	goto cp
cq:
	if bm != 0 {
		cJ = bk
		cK = cH
		goto cy
	}
	eK = 127
	eL = int32(uint32(bk)>>22) & eK
	bn = eL
	bo = base.B2i32(eL != eK)
	goto cr
cs:
	eM = iU
	goto ct
cu:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(bh == 1) != 0 {
		goto cE
	}
	eO = bn
cF:
	cI = eO
	goto cv
cE:
	m.StepsLeft = b - 1
	iW = Fn4573(m, H)
	a = m.M
	b = m.StepsLeft
	eN = 1
	iX = m.G1
	if iX == eN {
		cL = bn
		cM = bo
		cN = bl
		cO = bm
		cP = eN
		goto j
	}
	eO = iW
	goto cF
cw:
	m.StepsLeft = b - 1
	iZ = Fn4580(m, cI)
	a = m.M
	b = m.StepsLeft
	eP = iZ + 12
	i0 = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = eP
	eR = i0
	goto cx
cz:
	m.StepsLeft = b - 1
	Fn9475(m, H, bl, 0, cK)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		cL = cJ
		cM = cK
		cN = bl
		cO = bm
		cP = 2
		goto j
	}
	goto cA
cB:
	i4 = *(*int32)(unsafe.Add(a, uint32(H)))
	eS = i4
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(H))) = X & -3145729
	goto t
P:
	bp = cD
	goto Q
R:
	if bp != 0 {
		e6 = bp
		aI = ao
		e7 = am
		goto V
	}
	ji = base.B2i32(1073741824 <= uint32(z))
	if 1073741824 <= uint32(z) {
		c4 = ji
		c5 = ao
		c6 = am
		goto X
	}
	aD = z << 2
	aE = ao + 12
	goto S
T:
	aF = 0
	jk = m.G1
	if jk == 2 {
		goto cG
	}
	cQ = aE
	aG = aD
	cR = 1
	eU = aF
	eV = aF
	bq = aF
	br = aF
cH:
	jw = m.G1
	if jw == 2 {
		goto cI
	}
	bs = aF
cJ:
	jD = m.G1
	if jD == 0 {
		goto cK
	}
	bt = eU
	bu = eV
cL:
	jF = m.G1
	if jF == 0 {
		goto cM
	}
	bv = cQ
cN:
	jH = m.G1
	eX = 0
	if base.B2i32(jH == eX)|base.B2i32(bs == eX) != 0 {
		goto cO
	}
cP:
	jJ = m.G1
	if jJ == 0 {
		goto cQ
	}
	aH = bv
cR:
	jK = m.G1
	if jK == 0 {
		goto cS
	}
	bw = bt
cT:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(bs == 1) != 0 {
		goto cU
	}
	Z = bw
cV:
	jO = m.G1
	if jO == 0 {
		goto cW
	}
	cS = bq
	cT = br
cX:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(bs == 2) != 0 {
		goto cY
	}
	cU = aH
cZ:
	jT = m.G1
	if jT == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	e5 = 1
	j3 = m.G1
	if j3 == e5 {
		h = z
		i = ai
		j = aD
		k = aE
		l = aj
		n = ak
		o = L
		p = al
		q = az
		r = am
		s = G
		t = an
		u = A
		v = B
		w = e5
		goto a
	}
	c0 = e4
	goto U
cG:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 28
	jo = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(jo)))
	jp = *(*int32)(unsafe.Add(a, uint32(Y)))
	jq = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	js = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	jt = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	ju = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	jv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cQ = jp
	aG = jv
	cR = jq
	eU = jr
	eV = js
	bq = jt
	br = ju
	goto cH
k:
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = cZ
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 4
	jZ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = cV
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = cX
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = cY
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 28
	e4 = 0
	goto u
cI:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 4
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	bs = jC
	goto cJ
cK:
	jE = m.G0
	eW = jE - 16
	m.G0 = eW
	bt = base.B2i32(0 <= aG)
	bu = eW
	goto cL
cM:
	if bt != 0 {
		aH = cQ
		goto cR
	}
	jG = *(*int32)(unsafe.Add(a, _consts[27]))
	bv = jG
	goto cN
cO:
	eY = 0
	m.StepsLeft = b - 1
	Fn5048(m, bv, 25356811, eY)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		cV = bv
		cW = bt
		cX = bq
		cY = br
		cZ = eY
		goto k
	}
	goto cP
cQ:
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	m.StepsLeft = b - 1
	eZ = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = eZ
	bw = eZ
	goto cT
cU:
	e0 = 0
	m.StepsLeft = b - 1
	jM = Fn5610(m, bw, e0, 32794, 1610612736, e0, 16)
	a = m.M
	b = m.StepsLeft
	e1 = 1
	jN = m.G1
	if jN == e1 {
		cV = aH
		cW = bw
		cX = bq
		cY = br
		cZ = e1
		goto k
	}
	Z = jM
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn5620(m, Z)
	a = m.M
	b = m.StepsLeft
	e2 = Z + 12
	jP = 0
	*(*uint8)(unsafe.Add(a, uint32(e2))) = uint8(jP)
	e3 = Z + 4
	*(*int64)(unsafe.Add(a, uint32(e3))) = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = Z
	cS = e2
	cT = e3
	goto cX
cY:
	m.StepsLeft = b - 1
	jR = Fn5787(m, aG)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		cV = aH
		cW = Z
		cX = cS
		cY = cT
		cZ = 2
		goto k
	}
	cU = jR
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = aG
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(cR)
	m.G0 = bu + 16
	e4 = cU
	goto u
W:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = c1
	c2 = (z<<2 + 15) & -16
	c3 = aI - c2
	m.G0 = c3
	if z != 0 {
		da = c2
		db = aI
		ap = c3
		by = c1
		goto p
	}
	D = z
	E = ai
	dr = c2
	ds = aI
	aL = aj
	dt = ak
	aM = al
	g = 0
	F = c3
	e = c1
	goto at
Y:
	e8 = 0
	j7 = m.G1
	if j7 == 2 {
		goto c1
	}
	c7 = z
	fa = e8
c2:
	ke = m.G1
	if ke == 2 {
		goto c3
	}
	fb = e8
c4:
	kl = m.G1
	if kl == 0 {
		goto c5
	}
	c8 = c7
	c9 = fa
c6:
	ko = m.G1
	fc = 0
	if base.B2i32(ko == fc)|base.B2i32(fb == fc) != 0 {
		goto c7
	}
c8:
	kq = m.G1
	if kq == 0 {
		goto c9
	}
da:
	kA = m.G1
	if kA == 1 {
		h = z
		i = ai
		j = c4
		k = c5
		l = aj
		n = ak
		o = L
		p = al
		q = az
		r = c6
		s = G
		t = an
		u = A
		v = B
		w = 2
		goto a
	}
	goto Z
c1:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 8
	kb = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(kb)))
	kc = *(*int32)(unsafe.Add(a, uint32(e9)))
	kd = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	c7 = kc
	fa = kd
	goto c2
db:
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = 0
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv + 4
	kw = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = c8
	*(*int32)(unsafe.Add(a, uint32(fd)+4)) = c9
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 8
	goto da
c3:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 4
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	fb = kk
	goto c4
c5:
	km = m.G0
	bx = km - 16
	m.G0 = bx
	*(*int32)(unsafe.Add(a, uint32(bx))) = c7
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = 4
	kn = *(*int32)(unsafe.Add(a, _consts[27]))
	c8 = kn
	c9 = bx
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn5048(m, c8, 25349984, c9)
	a = m.M
	b = m.StepsLeft
	kp = m.G1
	if kp == 1 {
		goto db
	}
	goto c8
c9:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	fe = 0
	ff = fe
	fg = z
	fh = fe
	goto ac
ae:
	fl = *(*int32)(unsafe.Add(a, uint32(aq+ab)))
	C = fl
	dc = base.B2i32(fl == 0)
	goto af
ag:
	if dc != 0 {
		goto v
	}
	if C&3 != 0 {
		goto v
	}
	kF = *(*int32)(unsafe.Add(a, uint32(C)))
	ar = kF & 31
dc:
	*(*int32)(unsafe.Add(a, uint32(ab+ap))) = ar
	bC = ar - 5
	switch bC {
	case 0:
		goto dd
	default:
		fp = aq
		fq = ar
		fr = bC
	case 5, 16:
		fv = bz
		fw = aq
		fx = ab
		fy = ar
		fz = bC
		goto al
	}
de:
	kG = *(*int32)(unsafe.Add(a, _consts[21]))
	if C == 0 {
		goto w
	}
	if C&3 != 0 {
		goto w
	}
	aK = C + 4
d:
	bD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bD == 0 {
		goto df
	}
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	if kH&8220 != 0 {
		goto dg
	}
	fu = bD
dh:
	de = fu
di:
	*(*int32)(unsafe.Add(a, uint32(W))) = de
	df = de
	dg = fp
	bE = kG
	dh = fq
	di = fr
	goto ah
dj:
	fo = *(*int32)(unsafe.Add(a, uint32(bB<<2)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(ab+ap))) = fo
	fp = fo
	fq = bB
	fr = fm
	goto de
v:
	bB = base.I32_rotl(C, int32(31))
	if uint32(bB) <= 5 {
		goto dk
	}
dl:
	ar = C&1 | 20
	goto dc
dk:
	fm = int32(base.Ui32(int32(43))>>(uint(bB)%32)) & 1
	if fm != 0 {
		goto dj
	}
	goto dl
dd:
	fn = *(*int32)(unsafe.Add(a, uint32(C+12)))
	dj = bz
	dk = aq
	dl = fn
	dm = ab
	dn = ar
	do = bC
	dp = aJ + fn
	goto ao
w:
	switch C {
	case 0:
		aK = 28506500
		goto d
	default:
	case 2:
		goto dm
	case 6:
		goto dn
	}
	if C&1 != 0 {
		goto do
	}
	fs = 28507996
dp:
	aK = fs
	goto d
dn:
	aK = 28506496
	goto d
dm:
	aK = 28506492
	goto d
do:
	fs = 28506428
	goto dp
df:
	de = 0
	goto di
dg:
	ft = bD
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ft+20)))
	kI = int32(*(*uint16)(unsafe.Add(a, uint32(dd))))
	if kI&8220 != 0 {
		ft = dd
		goto dq
	}
	fu = dd
	goto dh
ai:
	m.StepsLeft = b - 1
	Fn5048(m, bE, 25354042, W)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		h = df
		i = dg
		j = C
		k = bE
		l = bA
		n = dh
		o = L
		p = di
		q = aJ
		r = ap
		s = G
		t = by
		u = A
		v = B
		w = 3
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	fA = aJ
	goto an
ap:
	fB = dm + 4
	dq = bA - 1
	if dq != 0 {
		bz = dj
		aq = dk
		fi = dl
		ab = fB
		bA = dq
		fj = dn
		fk = do
		aJ = dp
		goto ad
	}
	fC = fB
	fD = dq
	goto aq
ar:
	fE = by
	goto as
au:
	aN = 0
	kQ = m.G1
	if kQ == 2 {
		goto dr
	}
	I = c
	fF = aN
	fG = aN
	du = aN
	dv = aN
ds:
	k0 = m.G1
	if k0 == 2 {
		goto dt
	}
	bF = aN
du:
	k7 = m.G1
	if k7 == 0 {
		goto dv
	}
	bG = fF
	bH = fG
dw:
	k8 = m.G1
	if bH != 0 {
		goto dx
	}
	fI = 1
dy:
	if fI == 0 {
		ac = bG
		goto c
	}
	k9 = m.G1
	fJ = 0
	if base.B2i32(k9 == fJ)|base.B2i32(bF == fJ) != 0 {
		goto dz
	}
dA:
	lb = m.G1
	if lb == 0 {
		goto dB
	}
	bI = bG
	dw = bH
	bJ = du
	bK = dv
dC:
	ld = m.G1
	if ld == 0 {
		goto dD
	}
	bL = bI
	bM = dw
dE:
	le = m.G1
	if bM != 0 {
		goto dF
	}
	fM = 1
dG:
	if fM != 0 {
		goto dH
	}
	dx = bL
dI:
	li = m.G1
	if li == 0 {
		goto dJ
	}
	fQ = dx
	fR = bM
dK:
	dy = fQ
	dz = fR
dL:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(bF == 2) != 0 {
		goto dM
	}
dN:
	ln = m.G1
	if ln == 0 {
		goto dO
	}
	fS = dy
dP:
	ac = fS
c:
	lp = m.G1
	fT = 3145728
	if base.B2i32(lp == 0)&base.B2i32(ac&fT == fT) != 0 {
		goto dQ
	}
x:
	lz = m.G1
	if lz == 1 {
		h = D
		i = E
		j = dr
		k = ds
		l = aL
		n = dt
		o = L
		p = aM
		q = g
		r = F
		s = G
		t = e
		u = A
		v = B
		w = 4
		goto a
	}
	goto av
dr:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 20
	kU = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = *(*int32)(unsafe.Add(a, uint32(aO)))
	kW = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	kX = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	kY = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	kZ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	I = kV
	fF = kZ
	fG = kW
	du = kX
	dv = kY
	goto ds
l:
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = dE
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 4
	lv = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = I
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = dD
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 20
	goto x
dt:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 4
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	bF = k6
	goto du
dv:
	fH = *(*int32)(unsafe.Add(a, uint32(I)))
	bG = fH
	bH = base.B2i32(fH&1074288640 == 0)
	goto dw
dx:
	fI = k8
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn9491(m, I)
	a = m.M
	b = m.StepsLeft
	la = m.G1
	if la == 1 {
		dA = bG
		dB = bH
		dC = du
		dD = dv
		dE = 0
		goto l
	}
	goto dA
dB:
	R = *(*int32)(unsafe.Add(a, uint32(I)))
	if R&8192 == 0 {
		ac = R
		goto c
	}
	if I == 0 {
		ac = R
		goto c
	}
	if I&3 != 0 {
		ac = R
		goto c
	}
	if R&1073745920 == 0 {
		ac = R
		goto c
	}
	lc = *(*int32)(unsafe.Add(a, uint32(I+12)))
	bI = R
	dw = 1
	bJ = lc
	bK = base.B2i32(uint32(R&532676608) < 12582912)
	goto dC
dD:
	if bK != 0 {
		dy = bI
		dz = dw
		goto dL
	}
	fK = 127
	fL = int32(uint32(bI)>>22) & fK
	bL = fL
	bM = base.B2i32(fL != fK)
	goto dE
dF:
	fM = le
	goto dG
dH:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(bF == 1) != 0 {
		goto dR
	}
	fO = bL
dS:
	dx = fO
	goto dI
dR:
	m.StepsLeft = b - 1
	lg = Fn4573(m, I)
	a = m.M
	b = m.StepsLeft
	fN = 1
	lh = m.G1
	if lh == fN {
		dA = bL
		dB = bM
		dC = bJ
		dD = bK
		dE = fN
		goto l
	}
	fO = lg
	goto dS
dJ:
	m.StepsLeft = b - 1
	lj = Fn4580(m, dx)
	a = m.M
	b = m.StepsLeft
	fP = lj + 12
	lk = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = fP
	fR = lk
	goto dK
dM:
	m.StepsLeft = b - 1
	Fn9475(m, I, bJ, 0, dz)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		dA = dy
		dB = dz
		dC = bJ
		dD = bK
		dE = 2
		goto l
	}
	goto dN
dO:
	lo = *(*int32)(unsafe.Add(a, uint32(I)))
	fS = lo
	goto dP
dQ:
	*(*int32)(unsafe.Add(a, uint32(I))) = ac & -3145729
	goto x
aw:
	fU = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = base.B2i32(uint32(fU&532676608) < 12582912)
	bO = fU
	bP = 1
	goto ax
ay:
	if bN != 0 {
		f4 = bN
		f5 = bO
		J = bP
		goto aG
	}
	fV = 127
	fW = int32(uint32(bO)>>22) & fV
	bQ = base.B2i32(fW != fV)
	bR = fW
	goto az
aA:
	fX = lC
	goto aB
aC:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(d == 5) != 0 {
		goto dT
	}
	fY = bR
dU:
	bS = fY
	goto aD
dT:
	m.StepsLeft = b - 1
	lE = Fn4573(m, c)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		h = D
		i = E
		j = bQ
		k = bR
		l = aL
		n = bP
		o = L
		p = aM
		q = g
		r = F
		s = G
		t = e
		u = A
		v = B
		w = 5
		goto a
	}
	fY = lE
	goto dU
aE:
	fZ = 0
	if bS < fZ {
		dF = fZ
		goto y
	}
	f0 = bS & 16777215
	lH = *(*int32)(unsafe.Add(a, _consts[9]))
	if lH <= f0 {
		dF = 0
		goto y
	}
	lI = *(*int32)(unsafe.Add(a, uint32(f0<<4)+uint32(_consts[10])))
	dF = lI
y:
	f1 = dF + 12
	lJ = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = f1
	f3 = lJ
	goto aF
aH:
	f6 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bT = base.B2i32(g^2147483647 < f6)
	aQ = f6
	goto aI
aJ:
	if bT != 0 {
		d5 = bT
		d6 = aQ
		d7 = aL
		d8 = J
		d9 = L
		ea = aM
		eb = G
		ec = A
		ed = B
		goto bs
	}
	f7 = aQ + g
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	f8 = aR & 8192
	if f8 == 0 {
		goto dV
	}
	if aR&1073745920 != 0 {
		bU = aQ
		goto z
	}
	lP = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bU = lP
z:
	ad = f7
	bV = bU
	bW = base.B2i32(f7 <= bU)
	bX = f8
	goto aK
dV:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	if aR&31 != 26 {
		goto e
	}
	if aR&118810 == 53274 {
		goto e
	}
	if aR&131072 != 0 {
		goto dW
	}
	f9 = 1610612736
dX:
	dG = f9
dY:
	ga = 66584576
	if dG&ga != ga {
		goto dZ
	}
	lN = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	lO = int32(*(*uint16)(unsafe.Add(a, uint32(lN+16))))
	gb = lO
d0:
	bU = gb - J - 16
	goto z
e:
	lM = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dG = lM
	goto dY
dW:
	f9 = 1879048193
	goto dX
dZ:
	gb = int32(uint32(dG)>>17)&508 + 12
	goto d0
aL:
	if bW != 0 {
		ce = ad
		cf = bV
		cg = bW
		ch = J
		a4 = L
		a5 = bX
		ci = G
		O = A
		P = B
		goto f
	}
	if 1073741822 < ad {
		goto d1
	}
	bY = bV
d2:
	if bY < ad {
		goto d3
	}
	gd = bY
d4:
	ge = *(*int32)(unsafe.Add(a, uint32(c)))
	as = ge
	K = gd
	bZ = ge & 8192
	goto aM
d1:
	bY = ad
	goto d2
d3:
	gc = bY
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = J + gc<<1
	if dH < ad {
		gc = dH
		goto d5
	}
	gd = dH
	goto d4
aN:
	if bZ != 0 {
		aX = as
		gA = bZ
		aY = J
		gB = L
		gC = bX
		goto aS
	}
	dI = K + J
	gf = 0
	dJ = c & 3
	dK = base.B2i32(c == gf) | base.B2i32(dJ != gf)
	if dK != 0 {
		goto m
	}
	if as&31 != 26 {
		goto m
	}
	if as&118810 == 53274 {
		goto m
	}
	if as&131072 != 0 {
		goto d6
	}
	gg = 1610612736
d7:
	dL = gg
d8:
	gh = 66584576
	if dL&gh != gh {
		goto d9
	}
	lT = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	lU = int32(*(*uint16)(unsafe.Add(a, uint32(lT+16))))
	dM = lU
ea:
	gi = base.B2i32(dI <= dM-16)
	if dI <= dM-16 {
		ce = gi
		cf = K
		cg = dK
		ch = J
		a4 = dI
		a5 = dJ
		ci = G
		O = A
		P = B
		goto f
	}
	dN = gi
	b0 = dK
	aS = c + 16
	aT = dJ
	goto aO
m:
	lS = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dL = lS
	goto d8
d6:
	gg = 1879048193
	goto d7
d9:
	dM = int32(uint32(dL)>>17)&508 + 12
	goto ea
aP:
	b1 = 1
	aU = 0
	lW = m.G1
	if lW == 2 {
		goto eb
	}
	ae = K
	gj = aU
	gk = aU
	b3 = aU
ec:
	l8 = m.G1
	if l8 == 2 {
		goto ed
	}
	b4 = aU
ee:
	mf = m.G1
	if mf == 0 {
		goto ef
	}
	dO = gj
	N = gk
	gm = aU
	hY = 0
eg:
	mi = m.G1
	if mi == 0 {
		goto eh
	}
	dQ = b3
ei:
	mk = m.G1
	gp = 0
	if base.B2i32(mk == gp)|base.B2i32(b4 == gp) != 0 {
		goto ej
	}
ek:
	mm = m.G1
	if mm == 0 {
		goto el
	}
	b6 = dQ
em:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(b4 == 1) != 0 {
		goto en
	}
	dR = ae
eo:
	mq = m.G1
	if mq == 0 {
		goto ep
	}
	gr = dR
	gs = b6
eq:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(b4 == 2) != 0 {
		goto er
	}
es:
	mt = m.G1
	if mt == 0 {
		goto et
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	mD = m.G1
	if mD == 1 {
		h = D
		i = E
		j = dN
		k = K
		l = b0
		n = J
		o = aS
		p = aT
		q = g
		r = F
		s = G
		t = e
		u = A
		v = B
		w = 6
		goto a
	}
	aV = gt
	goto aQ
eb:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 16
	l3 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	l5 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	l6 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	l7 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	ae = l4
	gj = l7
	gk = l5
	b3 = l6
	goto ec
n:
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = dU
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 4
	mz = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = dS
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = dT
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = dO
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC + 16
	gt = 0
	goto A
ed:
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb - 4
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	b4 = me
	goto ee
ef:
	mg = m.G0
	gl = mg - 32
	m.G0 = gl
	hX = base.I64_extend_i32_u(ae) * base.I64_extend_i32_u(b1)
	mh = *(*int32)(unsafe.Add(a, _consts[27]))
	dO = mh
	N = gl
	gm = base.I32_wrap_i64(int64(uint64(hX) >> 32))
	hY = hX
	goto eg
eh:
	if gm != 0 {
		b5 = b3
		goto B
	}
	hZ = base.I64_extend_i32_u(b1) * base.I64_extend_i32_u(J)
	if base.I32_wrap_i64(int64(uint64(hZ)>>32)) != 0 {
		b5 = b3
		goto B
	}
	gn = base.I32_wrap_i64(hY)
	dP = gn + base.I32_wrap_i64(hZ)
	if uint32(gn) <= uint32(dP) {
		b6 = dP
		goto em
	}
	b5 = dP
B:
	m.StepsLeft = b - 1
	mj = Fn5597(m)
	a = m.M
	b = m.StepsLeft
	if mj != 0 {
		gr = ae
		gs = b5
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(N+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(N))) = b1
	dQ = b5
	goto ei
ej:
	m.StepsLeft = b - 1
	Fn5598(m, dO, 25281029, N)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		dS = ae
		dT = dQ
		dU = 0
		goto n
	}
	goto ek
el:
	base.Wasm_trap_unreachable()
	for {
	}
en:
	m.StepsLeft = b - 1
	mo = Fn5787(m, b6)
	a = m.M
	b = m.StepsLeft
	gq = 1
	mp = m.G1
	if mp == gq {
		dS = ae
		dT = b6
		dU = gq
		goto n
	}
	dR = mo
	goto eo
ep:
	m.G0 = N + 32
	gt = dR
	goto A
er:
	m.StepsLeft = b - 1
	Fn5599(m)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		dS = gr
		dT = gs
		dU = 2
		goto n
	}
	goto es
et:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b8&8192 != 0 {
		goto eu
	}
	dV = aS
ev:
	if b0 != 0 {
		goto o
	}
	if b8&31 != 26 {
		goto o
	}
	if b8&127002 == 53274 {
		goto o
	}
	if b8&131072 != 0 {
		goto ew
	}
	gu = 1610612736
ex:
	dW = gu
ey:
	gv = *(*int32)(unsafe.Add(a, uint32(c+12)))
	gw = 66584576
	if dW&gw != gw {
		goto ez
	}
	mH = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	mI = int32(*(*uint16)(unsafe.Add(a, uint32(mH+16))))
	gx = mI
eA:
	aW = gx - 16
	mJ = base.B2i32(aW == 0)
	if aW == 0 {
		dX = mJ
		goto C
	}
	gy = base.B2i32(aW == 0)
	if aW == 0 {
		dX = gy
		goto C
	}
	base.MemoryCopy(m, aV, dV, aW)
	dX = gy
C:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = gv
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aV
	if c == 0 {
		goto D
	}
	if aT != 0 {
		goto D
	}
	mK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = mK&-405505 | 8192
D:
	gz = c + 20
	*(*int32)(unsafe.Add(a, uint32(gz))) = K
	ce = gz
	cf = K
	cg = gv
	ch = aV
	a4 = dV
	a5 = aT
	ci = dX
	O = A
	P = B
	goto f
eu:
	mF = *(*int32)(unsafe.Add(a, uint32(aS)))
	dV = mF
	goto ev
o:
	mG = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dW = mG
	goto ey
ew:
	gu = 1879048193
	goto ex
ez:
	gx = int32(uint32(dW)>>17)&508 + 12
	goto eA
aT:
	gD = c + 20
	mM = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = c + 16
	mN = *(*int32)(unsafe.Add(a, uint32(gE)))
	dY = 1
	aZ = mM
	a0 = gD
	a1 = gE
	a2 = mN
	a3 = base.B2i32(uint32(aX&532676608) < 12582912)
	goto aU
aV:
	if a3 != 0 {
		gO = aX
		d0 = dY
		goto a3
	}
	gF = 127
	gG = int32(uint32(aX)>>22) & gF
	b9 = gG
	ca = base.B2i32(gG != gF)
	goto aW
aX:
	gH = mP
	goto aY
aZ:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(d == 7) != 0 {
		goto eB
	}
	gI = b9
eC:
	cb = gI
	goto a0
eB:
	m.StepsLeft = b - 1
	mR = Fn4573(m, c)
	a = m.M
	b = m.StepsLeft
	mS = m.G1
	if mS == 1 {
		h = D
		i = E
		j = b9
		k = K
		l = ca
		n = aY
		o = aZ
		p = a0
		q = g
		r = F
		s = a1
		t = e
		u = a2
		v = a3
		w = 7
		goto a
	}
	gI = mR
	goto eC
a1:
	gJ = 0
	if cb < gJ {
		dZ = gJ
		goto E
	}
	gK = cb & 16777215
	mU = *(*int32)(unsafe.Add(a, _consts[9]))
	if mU <= gK {
		dZ = 0
		goto E
	}
	mV = *(*int32)(unsafe.Add(a, uint32(gK<<4)+uint32(_consts[10])))
	dZ = mV
E:
	gL = dZ + 12
	mW = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = gL
	gN = mW
	goto a2
a4:
	cc = K + aY
	cd = d0 + aZ
	goto a5
a6:
	m.StepsLeft = b - 1
	mZ = Fn5807(m, a2, cc, cd)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == 1 {
		h = D
		i = E
		j = cc
		k = K
		l = cd
		n = aY
		o = aZ
		p = a0
		q = g
		r = F
		s = a1
		t = e
		u = a2
		v = a3
		w = 8
		goto a
	}
	d1 = mZ
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(a0))) = K
	*(*int32)(unsafe.Add(a, uint32(a1))) = d1
	goto a9
ba:
	gP = c + 16
	gQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if gQ&8192 != 0 {
		goto eD
	}
	gR = gP
eE:
	d2 = c + 12
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	gS = gR + d3
	m4 = base.B2i32(e == 0)
	if e == 0 {
		ep = D
		ba = gQ
		hu = m4
		cm = d3
		ah = gS
		cn = a4
		co = a5
		bb = d2
		cp = O
		cq = P
		goto bF
	}
	gT = F
	gU = E
	gV = d3
	gW = gS
	gX = D
	at = d2
	goto bb
eD:
	m3 = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m3
	goto eE
bd:
	m6 = *(*int32)(unsafe.Add(a, uint32(af)))
	m7 = *(*int32)(unsafe.Add(a, uint32(S)))
	av = m7
	aw = m6 - 5
	goto be
bf:
	switch aw {
	case 0:
		a7 = av
		g1 = aw
		goto bo
	default:
		ee = D
		ef = af
		eg = S
		eh = av
		ei = T
		ej = aw
		ek = au
		el = at
		em = O
		en = P
		goto by
	case 5, 16:
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	na = Fn7480(m, av, 511)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		h = D
		i = E
		j = af
		k = S
		l = av
		n = T
		o = aw
		p = au
		q = g
		r = F
		s = at
		t = e
		u = O
		v = P
		w = 9
		goto a
	}
	ag = na
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(S))) = ag
	a6 = base.B2i32(ag&1 == 0)
	goto bk
bl:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(d == 10) != 0 {
		goto eF
	}
	g0 = ag
eG:
	d4 = g0
	goto bm
eF:
	m.StepsLeft = b - 1
	nf = Fn7419(m, ag)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		h = D
		i = E
		j = af
		k = S
		l = ag
		n = T
		o = a6
		p = au
		q = g
		r = F
		s = at
		t = e
		u = O
		v = P
		w = 10
		goto a
	}
	g0 = nf
	goto eG
bn:
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(d4)
	a9 = 1
	ay = a6
	goto g
bp:
	g2 = a7 + 16
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+1)))
	if nj&32 != 0 {
		goto eH
	}
	a8 = g2
eI:
	ax = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	if ax == 0 {
		a9 = ax
		ay = a8
		goto g
	}
	if ax == 0 {
		a9 = ax
		ay = a8
		goto g
	}
	base.MemoryCopy(m, T, a8, ax)
	g3 = ax
	g4 = a8
	goto bq
eH:
	nk = *(*int32)(unsafe.Add(a, uint32(g2)))
	a8 = nk
	goto eI
br:
	g5 = 4
	g6 = S + g5
	g7 = af + g5
	g8 = a9 + T
	cj = au - 1
	g9 = base.B2i32(cj == 0)
	if cj == 0 {
		hg = D
		hh = g7
		hi = g6
		hj = g9
		hk = g8
		hl = ay
		hm = cj
		hn = at
		ho = O
		hp = P
		goto bC
	}
	af = g7
	S = g6
	gY = g9
	T = g8
	gZ = ay
	au = cj
	goto bc
bt:
	nn = *(*int32)(unsafe.Add(a, _consts[27]))
	ck = nn
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn5048(m, ck, 25252323, 0)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == 1 {
		h = ck
		i = E
		j = d5
		k = d6
		l = d7
		n = d8
		o = d9
		p = ea
		q = g
		r = F
		s = eb
		t = e
		u = ec
		v = ed
		w = 11
		goto a
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	ha = 0
	ns = m.G1
	if ns == 2 {
		goto eJ
	}
	eo = 25288320
	cl = ha
eK:
	nz = m.G1
	if nz == 2 {
		goto eL
	}
	hc = ha
eM:
	nG = m.G1
	if nG == 0 {
		goto eN
	}
eO:
	nI = m.G1
	he = 0
	if base.B2i32(nI == he)|base.B2i32(hc == he) != 0 {
		goto eP
	}
eQ:
	nK = m.G1
	if nK == 0 {
		goto eR
	}
eS:
	nU = m.G1
	if nU == 1 {
		h = ee
		i = E
		j = ef
		k = eg
		l = eh
		n = ei
		o = ej
		p = ek
		q = g
		r = F
		s = el
		t = e
		u = em
		v = en
		w = 12
		goto a
	}
	goto bA
eJ:
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv - 8
	nw = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(nw)))
	nx = *(*int32)(unsafe.Add(a, uint32(hb)))
	ny = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	eo = nx
	cl = ny
	goto eK
eT:
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = 0
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 4
	nQ = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = eo
	*(*int32)(unsafe.Add(a, uint32(hf)+4)) = cl
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT + 8
	goto eS
eL:
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC - 4
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	hc = nF
	goto eM
eN:
	nH = m.G0
	hd = nH - 16
	m.G0 = hd
	*(*int32)(unsafe.Add(a, uint32(hd)+12)) = cl
	goto eO
eP:
	m.StepsLeft = b - 1
	Fn5076(m, eo, cl)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		goto eT
	}
	goto eQ
eR:
	m.StepsLeft = b - 1
	Fn5079(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	hq = c + 12
	nX = *(*int32)(unsafe.Add(a, uint32(hq)))
	nY = *(*int32)(unsafe.Add(a, uint32(c)))
	hr = nY
	hs = hq
	ht = nX
	goto bE
bG:
	*(*int32)(unsafe.Add(a, uint32(bb))) = cm + g
	cr = base.B2i32(12582911 < uint32(ba&532676608))
	goto bH
bI:
	if cr != 0 {
		hv = 127
		hw = int32(uint32(ba)>>22) & hv
		cs = base.B2i32(hw != hv)
		ct = hw
		goto bJ
	}
	n1 = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(n1)
	cv = ba
	cw = cr
	goto h
bK:
	hx = n2
	goto bL
bM:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(d == 13) != 0 {
		goto eU
	}
	hy = ct
eV:
	cu = hy
	goto bN
eU:
	m.StepsLeft = b - 1
	n4 = Fn4573(m, c)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		h = ep
		i = E
		j = cs
		k = ct
		l = cm
		n = ah
		o = cn
		p = co
		q = g
		r = F
		s = bb
		t = e
		u = cp
		v = cq
		w = 13
		goto a
	}
	hy = n4
	goto eV
bO:
	hz = 0
	if cu < hz {
		eq = hz
		goto F
	}
	hA = cu & 16777215
	n7 = *(*int32)(unsafe.Add(a, _consts[9]))
	if n7 <= hA {
		eq = 0
		goto F
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(hA<<4)+uint32(_consts[10])))
	eq = n8
F:
	U = *(*int32)(unsafe.Add(a, uint32(eq+12)))
	n9 = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(n9)
	oa = base.B2i32(U < 2)
	if U < 2 {
		cv = oa
		cw = U
		goto h
	}
	hB = base.B2i32(U == 0)
	if U == 0 {
		cv = hB
		cw = U
		goto h
	}
	base.MemoryFill(m, ah, int32(0), U)
	hC = hB
	hD = U
	goto bP
bQ:
	hE = *(*int32)(unsafe.Add(a, uint32(c)))
	hF = hE & 3145728
	er = hF
	bc = hE
	cx = base.B2i32(hF == 2097152)
	goto bR
bS:
	if cx != 0 {
		ez = bc
		goto cb
	}
	if er != 1048576 {
		cC = bc
		goto i
	}
	od = base.B2i32(e == 0)
	if e == 0 {
		cC = bc
		goto i
	}
	hG = od
	goto bT
bV:
	of = *(*int32)(unsafe.Add(a, uint32(bd)))
	og = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = og - 5
	V = of
	goto bW
bX:
	switch bf {
	case 0:
		es = bf
		et = V
		goto b2
	default:
		eu = bf
		ev = V
		goto b4
	case 5, 16:
	}
	bg = base.B2i32(V&1 == 0)
	goto bY
bZ:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(d == 14) != 0 {
		goto eW
	}
	hJ = V
eX:
	cz = hJ
	goto b0
eW:
	m.StepsLeft = b - 1
	ok = Fn7419(m, V)
	a = m.M
	b = m.StepsLeft
	ol = m.G1
	if ol == 1 {
		h = cy
		i = bd
		j = bg
		k = V
		l = cx
		n = ah
		o = cn
		p = co
		q = g
		r = be
		s = bb
		t = e
		u = cp
		v = cq
		w = 14
		goto a
	}
	hJ = ok
	goto eX
b1:
	hK = base.B2i32(127 < uint32(cz))
	if 127 < uint32(cz) {
		ey = hK
		goto r
	}
	ex = bg
	cB = hK
	goto q
b3:
	hL = *(*int32)(unsafe.Add(a, uint32(et)))
	hM = base.B2i32(hL&3145728 == 1048576)
	if hL&3145728 == 1048576 {
		ex = es
		cB = hM
		goto q
	}
	ey = hM
	goto r
b5:
	hN = 0
	op = m.G1
	if op == 2 {
		goto eY
	}
	ew = 25288320
	cA = hN
eZ:
	ow = m.G1
	if ow == 2 {
		goto e0
	}
	hP = hN
e1:
	oD = m.G1
	if oD == 0 {
		goto e2
	}
e3:
	oF = m.G1
	hR = 0
	if base.B2i32(oF == hR)|base.B2i32(hP == hR) != 0 {
		goto e4
	}
e5:
	oH = m.G1
	if oH == 0 {
		goto e6
	}
e7:
	oR = m.G1
	if oR == 1 {
		h = cy
		i = bd
		j = eu
		k = ev
		l = cx
		n = ah
		o = cn
		p = co
		q = g
		r = be
		s = bb
		t = e
		u = cp
		v = cq
		w = 15
		goto a
	}
	goto b6
eY:
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os - 8
	ot = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(ot)))
	ou = *(*int32)(unsafe.Add(a, uint32(hO)))
	ov = *(*int32)(unsafe.Add(a, uint32(hO)+4))
	ew = ou
	cA = ov
	goto eZ
e8:
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = 0
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM + 4
	oN = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = ew
	*(*int32)(unsafe.Add(a, uint32(hS)+4)) = cA
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ + 8
	goto e7
e0:
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz - 4
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	hP = oC
	goto e1
e2:
	oE = m.G0
	hQ = oE - 16
	m.G0 = hQ
	*(*int32)(unsafe.Add(a, uint32(hQ)+12)) = cA
	goto e3
e4:
	m.StepsLeft = b - 1
	Fn5076(m, ew, cA)
	a = m.M
	b = m.StepsLeft
	oG = m.G1
	if oG == 1 {
		goto e8
	}
	goto e5
e6:
	m.StepsLeft = b - 1
	Fn5079(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	hT = 4
	hU = cy - 1
	if hU != 0 {
		cy = hU
		bd = bd + hT
		hH = ex
		hI = cB
		be = be + hT
		goto bU
	}
	goto b9
ca:
	oV = *(*int32)(unsafe.Add(a, uint32(c)))
	cC = oV
	goto i
cc:
	*(*int32)(unsafe.Add(a, uint32(c))) = cC & -3145729
	goto s
cd:
	eA = W + 12
	oZ = *(*int32)(unsafe.Add(a, uint32(eA)))
	if oZ == 0 {
		goto G
	}
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(eA))) = hV
	if eB == hV {
		goto G
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(eB+8)))
	hW = eB + 4
	o1 = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int64)(unsafe.Add(a, uint32(hW))) = 0
	m.StepsLeft = b - 1
	Fn5812(m, o1, o0)
	a = m.M
	b = m.StepsLeft
G:
	m.G0 = W + 16
	m.StepsLeft = b
	return c
}
func Fn9638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, fR, fS, fT, fU, fV, v, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int32
	var f5, f6, f7, q, aO, o, ae, af, P, ds, au, dt, du, K, E, f8 int32
	var f9, ga, gb, gc, gd, ge, d, gf, dv, cm, gg, cn, c, av, gh, dw int32
	var gi, dx, gj, gk, co, gl, A, gm, dy, Q, aP, gn, dz, dA, dB, cp int32
	var cq, gp, gq, dC, gr, cr, gs, aQ, cs, gt, gu, gv, B, gw, dD, aR int32
	var aS, gx, dE, dF, aT, aU, gy, dG, gz, gA, gB, dH, aV, gC, dI, dJ int32
	var dK, gD, gE, ct, gF, gG, gH, dL, aW, aX, aY, gI, gJ, gK, cu, gL int32
	var gM, dM, dN, dO, dP, aZ, gN, cv, aw, gO, dQ, dR, C, ax, a0, gP int32
	var dS, dT, a1, a2, gQ, dU, gR, gS, gT, dV, a3, gU, dW, dX, dY, gV int32
	var gW, cw, gX, gY, dZ, gZ, a4, a5, a6, g0, g1, g2, cx, g3, g4, d0 int32
	var d1, d2, cy, d3, g5, d4, ag, d5, cz, ay, g6, d6, a7, p, g7, a8 int32
	var d7, g8, d8, g9, ha, d9, az, ea, hb, hc, eb, aA, ec, ed, hd, ee int32
	var ef, eg, eh, R, S, cA, cB, he, hf, a9, ba, hg, ei, hh, hi, ah int32
	var hj, hk, ej, cC, hl, hm, hn, cD, ho, bb, ai, hp, ek, el, em, en int32
	var hq, aB, bc, cE, w, hr, hs, aj, L, ht, ak, hu, hv, eo, ep, hw int32
	var al, hx, eq, hy, er, es, hz, hA, et, bd, cF, eu, hB, ev, cG, cH int32
	var hC, cI, cJ, ew, ex, cK, be, ey, hD, ez, eA, bf, hE, eB, eC, eD int32
	var cL, am, bg, aC, u, hF, aD, hG, hH, hI, hJ, hK, an, hL, hM, hN int32
	var hO, hP, hQ, cM, ao, bh, eE, bi, bj, hR, hS, hT, hU, hV, hW, hX int32
	var aE, hY, hZ, bk, bl, T, h0, eF, h1, h2, eG, h3, h4, bm, h5, eH int32
	var h6, h7, cN, eI, h8, h9, eJ, eK, ia, bn, bo, bp, ib, ic, id, aF int32
	var ie, cO, ig, ih, bq, ii, ij, ik, br, il, eL, bs, bt, bu, bv, bw int32
	var im, in, io, ip, iq, ir, ap, is, it, iu, eM, iv, U, iw, aG, ix int32
	var iy, iz, iA, iB, aq, iC, iD, iE, iF, iG, iH, cP, ar, bx, eN, by int32
	var bz, iI, iJ, iK, iL, iM, iN, iO, aH, iP, iQ, bA, bB, V, iR, eO int32
	var iS, iT, eP, iU, iV, bC, iW, eQ, iX, iY, cQ, eR, iZ, i0, eS, eT int32
	var i1, bD, bE, bF, i2, i3, i4, aI, i5, cR, i6, i7, bG, i8, i9, ja int32
	var bH, jb, eU, bI, bJ, bK, bL, bM, jc, jd, je, jf, jg, jh, as, ji int32
	var jj, jk, eV, jl, W, jm, bN, jn, jo, jp, eW, cS, cT, jq, eX, eY int32
	var X, aJ, F, eZ, bO, jr, e0, e1, js, e2, cU, jt, e3, ju, jv, jw int32
	var jx, jy, bP, jz, jA, jB, jC, cV, cW, aK, e4, jD, jE, jF, jG, jH int32
	var jI, jJ, e5, jK, jL, cX, cY, jM, e6, jN, jO, e7, jP, jQ, jR, jS int32
	var jT, jU, jV, bQ, jW, jX, jY, e8, jZ, bR, j0, j1, j2, cZ, j3, bS int32
	var e9, fa, fb, fc, fd, j4, Y, bT, c0, x, z, j5, j6, j7, bU, j8 int32
	var j9, ka, c1, kb, bV, bW, kc, kd, ke, N, kf, fe, ff, G, bX, kg int32
	var fg, kh, ki, bY, kj, kk, fh, Z, fi, kl, bZ, km, fj, kn, ko, kp int32
	var kq, kr, c2, ks, kt, ku, b0, c3, c4, kv, kw, kx, ky, kz, kA, kB int32
	var kC, fk, fl, kD, kE, fm, kF, kG, kH, kI, kJ, kK, kL, c5, kM, kN int32
	var kO, fn, kP, b1, kQ, kR, kS, b2, kT, fo, kU, c6, kV, kW, kX, kY int32
	var kZ, b3, k0, k1, k2, k3, b4, c7, c8, c9, k4, k5, k6, k7, k8, k9 int32
	var la, lb, fp, fq, lc, ld, fr, le, lf, lg, lh, li, lj, lk, b5, ll int32
	var lm, ln, fs, lo, aL, lp, b6, lq, ft, lr, ls, b7, lt, fu, lu, aa int32
	var s, H, ab, r, t, O, lv, lw, lx, at, ly, fv, fw, lz, fx, da int32
	var b8, lA, db, lB, lC, lD, lE, lF, b9, lG, lH, lI, lJ, ca, dc, dd int32
	var de, lK, lL, lM, lN, lO, lP, lQ, lR, fy, fz, lS, lT, fA, lU, lV int32
	var lW, lX, lY, lZ, l5, cb, l6, l7, l8, fB, l9, I, ma, mb, cc, mc int32
	var md, me, fC, D, aM, df, mf, mg, mh, cd, mi, fD, mj, ce, mk, ml int32
	var mm, cf, mn, fE, dg, dh, mo, di, mp, mq, mr, ms, mt, cg, mu, mv int32
	var mw, mx, ch, dj, dk, dl, my, mz, mA, mB, mC, mD, mE, mF, fF, fG int32
	var mG, mH, fH, mI, mJ, mK, mL, mM, mN, mO, ci, mP, mQ, mR, fI, mS int32
	var fJ, cj, ac, mT, mU, mV, dm, mW, ad, ck, mX, fK, fL, fM, dn, do int32
	var mY, mZ, m0, dp, m1, aN, fN, m2, m3, cl, fO, m4, m5, m6, fP, m7 int32
	var fQ, m8, dq, dr, m9, na, e, f, g, h, i, j, k, l, n, nb int32
	var nc, nd, ne, nf, ng, y, nh, ni, nj int32
	J = 0
	fR = m.G1
	if fR == 2 {
		goto v
	}
	q = l0
	aO = l1
	o = l2
	ae = l3
	af = l4
	P = J
	ds = J
	au = J
	dt = J
	du = J
	K = J
	E = J
w:
	f8 = m.G1
	if f8 == 2 {
		goto x
	}
	d = J
y:
	gf = m.G1
	if gf == 0 {
		goto z
	}
	cn = ds
	c = dt
	av = du
A:
	gh = m.G1
	if av != 0 {
		goto B
	}
	dw = 1
C:
	if dw != 0 {
		goto D
	}
	A = av
E:
	gm = m.G1
	if gm == 0 {
		goto F
	}
	Q = aO
	aP = cn
G:
	gn = m.G1
	if gn == 0 {
		goto H
	}
	cq = aP
I:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(d == 1) != 0 {
		goto J
	}
	cr = Q
K:
	gs = m.G1
	if gs == 0 {
		goto L
	}
M:
	aQ = cr
	cs = cq
N:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(d == 2) != 0 {
		goto O
	}
	B = cs
P:
	gw = m.G1
	if gw == 0 {
		goto Q
	}
	aR = aQ
	aS = au
R:
	gx = m.G1
	if gx == 0 {
		goto S
	}
	aT = aR
	aU = aS
T:
	gy = m.G1
	if aT != 0 {
		goto U
	}
	dG = 1
V:
	if dG != 0 {
		goto W
	}
	aV = aU
X:
	gC = m.G1
	if gC == 0 {
		goto Y
	}
	aW = aT
	aX = P
	aY = aV
Z:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(d == 4) != 0 {
		goto aa
	}
	cu = aY
ab:
	gL = m.G1
	if gL == 0 {
		goto ac
	}
	dN = aW
ad:
	dO = dN
	dP = aX
	aZ = cu
ae:
	gN = m.G1
	if gN == 0 {
		goto af
	}
	cv = dO
	aw = dP
ag:
	gO = m.G1
	if gO == 0 {
		goto ah
	}
	C = cv
	ax = aZ
	a0 = K
ai:
	gP = m.G1
	if gP == 0 {
		goto aj
	}
	a1 = aw
	a2 = a0
ak:
	gQ = m.G1
	if a1 != 0 {
		goto al
	}
	dU = 1
am:
	if dU != 0 {
		goto an
	}
	a3 = a2
ao:
	gU = m.G1
	if gU == 0 {
		goto ap
	}
	a4 = a1
	a5 = ax
	a6 = a3
aq:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(d == 6) != 0 {
		goto ar
	}
	cx = a5
as:
	g3 = m.G1
	if g3 == 0 {
		goto at
	}
	d1 = a4
au:
	d2 = d1
	cy = cx
	d3 = a6
av:
	g5 = m.G1
	if g5 != 0 {
		goto aw
	}
	d4 = base.B2i32(cy == 1048576)
ax:
	ag = d4
	d5 = d2
	cz = cy
	ay = d3
ay:
	g6 = m.G1
	if g6 == 0 {
		goto az
	}
	a7 = d5
	p = E
aA:
	g7 = m.G1
	if g7 == 0 {
		goto aB
	}
	ef = ag
	eg = a7
	eh = cz
	R = A
aC:
	S = ef
	cA = eg
	cB = eh
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = m.G1
	if he == 0 {
		goto aD
	}
	a9 = cA
	ba = cB
aE:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(d == 7) != 0 {
		goto aF
	}
	ah = ba
aG:
	hj = m.G1
	if hj == 0 {
		goto aH
	}
	cC = a9
aI:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(d == 8) != 0 {
		goto aJ
	}
	cD = cC
aK:
	ho = m.G1
	if ho == 0 {
		goto aL
	}
	el = S
	em = cD
	en = ah
aM:
	hq = m.G1
	if hq == 0 {
		goto b
	}
	aB = el
	bc = em
	cE = en
	w = R
g:
	hr = m.G1
	if hr == 0 {
		goto aN
	}
	cL = aB
	am = bc
	bg = B
	aC = cE
	u = ay
aO:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(d == 9) != 0 {
		goto aP
	}
	U = cL
aQ:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(d == 10) != 0 {
		goto aR
	}
	W = aC
aS:
	jm = m.G1
	if jm != 0 {
		goto aT
	}
	bN = base.B2i32(U&1 == 0)
aU:
	jn = m.G1
	if jn == 0 {
		goto aV
	}
	eX = U
	eY = am
	X = bN
	aJ = w
aW:
	F = eX
	eZ = eY
	bO = W
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = m.G1
	if jr == 0 {
		goto aY
	}
	cU = eZ
aZ:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(d == 11) != 0 {
		goto a0
	}
	bR = cU
a1:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(d == 12) != 0 {
		goto a2
	}
	cZ = bR
a3:
	j3 = m.G1
	if j3 == 0 {
		goto a4
	}
	fb = F
	fc = cZ
	fd = bO
a5:
	j4 = m.G1
	if j4 == 0 {
		goto b
	}
	Y = fb
	bT = fc
	c0 = X
	x = fd
	z = aJ
h:
	j5 = m.G1
	if j5 == 0 {
		goto a6
	}
	bU = c0
a7:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(d == 13) != 0 {
		goto a8
	}
	c1 = bU
a9:
	kb = m.G1
	if kb == 0 {
		goto ba
	}
	bV = bT
	bW = c1
bb:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(d == 14) != 0 {
		goto bc
	}
	N = bW
bd:
	kf = m.G1
	if kf == 0 {
		goto be
	}
	G = o
	bX = bV
bf:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(d == 15) != 0 {
		goto bg
	}
	bY = bX
bh:
	kj = m.G1
	if kj == 0 {
		goto bi
	}
	fh = bY
bj:
	Z = Y
	fi = fh
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kl = m.G1
	if kl == 0 {
		goto bl
	}
	bZ = fi
bm:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(d == 16) != 0 {
		goto bn
	}
	b1 = bZ
bo:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(d == 17) != 0 {
		goto bp
	}
	b2 = b1
bq:
	kT = m.G1
	if b2 != 0 {
		goto br
	}
	fo = 1
bs:
	if fo == 0 {
		goto b
	}
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(d == 18) != 0 {
		goto bt
	}
	aL = Z
bu:
	lp = m.G1
	if lp == 0 {
		goto bv
	}
	b6 = b2
bw:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(d == 19) != 0 {
		goto bx
	}
	b7 = b6
by:
	lt = m.G1
	if b7 != 0 {
		goto bz
	}
	fu = 1
bA:
	if fu == 0 {
		Z = aL
		fi = b7
		goto bk
	}
	lu = m.G1
	if lu == 0 {
		goto b
	}
	aa = aL
	s = G
	H = b7
	ab = N
	r = x
	t = z
	O = u
c:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(d == 20) != 0 {
		goto bB
	}
	at = aa
bC:
	ly = m.G1
	if ly == 0 {
		goto bD
	}
	da = at
	b8 = ab
bE:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(d == 21) != 0 {
		goto bF
	}
	I = O
bG:
	ma = m.G1
	if ma == 0 {
		goto bH
	}
	cc = da
bI:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(d == 22) != 0 {
		goto bJ
	}
	fC = cc
bK:
	D = fC
	aM = H
	df = b8
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(d == 23) != 0 {
		goto bM
	}
	cd = df
bN:
	mi = m.G1
	if cd != 0 {
		goto bO
	}
	fD = 1
bP:
	if fD == 0 {
		goto b
	}
	mj = m.G1
	if mj == 0 {
		goto bQ
	}
	ce = cd
bR:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(d == 24) != 0 {
		goto bS
	}
	cf = aM
bT:
	mn = m.G1
	if cf != 0 {
		goto bU
	}
	fE = 1
bV:
	if fE == 0 {
		cj = cf
		ac = ce
		goto bW
	}
	dg = cf
	dh = ce
bX:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(d == 25) != 0 {
		goto bY
	}
	fJ = dh
bZ:
	cj = dg
	ac = fJ
bW:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(d == 26) != 0 {
		goto b0
	}
	dm = D
b1:
	mW = m.G1
	if mW == 0 {
		goto b2
	}
	ad = dm
	ck = ac
b3:
	mX = m.G1
	if mX == 0 {
		goto b4
	}
	do = ck
b5:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(d == 27) != 0 {
		goto b6
	}
	dp = ad
b7:
	m1 = m.G1
	if m1 == 0 {
		goto b8
	}
b9:
	aN = dp
	fN = do
ca:
	m2 = m.G1
	m3 = m.G1
	if m3 != 0 {
		goto cb
	}
	cl = base.B2i32(s == 0)
cc:
	if cl != 0 {
		goto cd
	}
	fO = 1
ce:
	if fO != 0 {
		goto cf
	}
cg:
	m8 = m.G1
	if m8 == 0 {
		goto ch
	}
b:
	na = m.G1
	if na == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 48
	fV = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(v)))
	fX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	f0 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	f1 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	f2 = *(*int32)(unsafe.Add(a, uint32(v)+28))
	f3 = *(*int32)(unsafe.Add(a, uint32(v)+32))
	f4 = *(*int32)(unsafe.Add(a, uint32(v)+36))
	f5 = *(*int32)(unsafe.Add(a, uint32(v)+40))
	f6 = *(*int32)(unsafe.Add(a, uint32(v)+44))
	f7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	q = fW
	aO = f7
	o = fX
	ae = fY
	af = fZ
	P = f0
	ds = f1
	au = f2
	dt = f3
	du = f4
	K = f5
	E = f6
	goto w
a:
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = n
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 4
	ng = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = l
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 48
	m.StepsLeft = b
	return 0
x:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	d = ge
	goto y
z:
	dv = m.G0
	cm = dv - 80
	m.G0 = cm
	*(*int32)(unsafe.Add(a, uint32(cm)+48)) = aO
	gg = *(*int32)(unsafe.Add(a, _consts[44]))
	cn = dv
	c = cm
	av = gg
	goto A
B:
	dw = gh
	goto C
D:
	gi = m.G1
	dx = 0
	if base.B2i32(gi == dx)|base.B2i32(d == dx) != 0 {
		goto cj
	}
	co = av
ck:
	gl = m.G1
	if gl == 0 {
		goto cl
	}
cm:
	A = co
	goto E
cj:
	m.StepsLeft = b - 1
	gj = Fn9958(m, 25298483, 4)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		e = aO
		f = o
		g = P
		h = cn
		i = au
		j = av
		k = K
		l = E
		n = 0
		goto a
	}
	co = gj
	goto ck
cl:
	*(*int32)(unsafe.Add(a, _consts[44])) = co
	goto cm
F:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Q = dy
	aP = base.B2i32(dy == 0)
	goto G
H:
	if aP != 0 {
		cp = aP
		goto i
	}
	dz = Q & 3
	if dz != 0 {
		cp = dz
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Q)))
	dB = base.B2i32(dA&31 == 5)
	if dA&31 == 5 {
		aQ = Q
		cs = dB
		goto N
	}
	cp = dB
i:
	cq = cp
	goto I
J:
	m.StepsLeft = b - 1
	gq = Fn7634(m, Q, 5, 25250488, 3377)
	a = m.M
	b = m.StepsLeft
	dC = 1
	gr = m.G1
	if gr == dC {
		e = Q
		f = o
		g = P
		h = cq
		i = au
		j = A
		k = K
		l = E
		n = dC
		goto a
	}
	cr = gq
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cr
	goto M
O:
	m.StepsLeft = b - 1
	gu = Fn4610(m, q, aQ)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		e = aQ
		f = o
		g = P
		h = cs
		i = au
		j = A
		k = K
		l = E
		n = 2
		goto a
	}
	B = gu
	goto P
Q:
	dD = *(*int32)(unsafe.Add(a, uint32(q)))
	aR = dD
	aS = dD & 3145728
	goto R
S:
	if aS != 0 {
		dO = aR
		dP = P
		aZ = aS
		goto ae
	}
	dE = 127
	dF = int32(uint32(aR)>>22) & dE
	aT = base.B2i32(dF != dE)
	aU = dF
	goto T
U:
	dG = gy
	goto V
W:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(d == 3) != 0 {
		goto cn
	}
	dH = aU
co:
	aV = dH
	goto X
cn:
	m.StepsLeft = b - 1
	gA = Fn4573(m, q)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		e = aT
		f = o
		g = P
		h = B
		i = aU
		j = A
		k = K
		l = E
		n = 3
		goto a
	}
	dH = gA
	goto co
Y:
	dI = q + 16
	dJ = 0
	if aV < dJ {
		ct = dJ
		goto j
	}
	dK = aV & 16777215
	gD = *(*int32)(unsafe.Add(a, _consts[9]))
	if gD <= dK {
		ct = 0
		goto j
	}
	gE = *(*int32)(unsafe.Add(a, uint32(dK<<4)+uint32(_consts[10])))
	ct = gE
j:
	gF = *(*int32)(unsafe.Add(a, uint32(q+12)))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if gG&32 != 0 {
		goto cp
	}
	dL = dI
cq:
	aW = dL
	aX = gF
	aY = ct
	goto Z
cp:
	gH = *(*int32)(unsafe.Add(a, uint32(dI)))
	dL = gH
	goto cq
aa:
	m.StepsLeft = b - 1
	gJ = Fn9504(m, aW, aX, aY)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		e = aW
		f = o
		g = aX
		h = B
		i = aY
		j = A
		k = K
		l = E
		n = 4
		goto a
	}
	cu = gJ
	goto ab
ac:
	gM = *(*int32)(unsafe.Add(a, uint32(q)))
	dM = cu | gM&-3145729
	*(*int32)(unsafe.Add(a, uint32(q))) = dM
	dN = dM
	goto ad
af:
	cv = 0
	aw = base.B2i32(aZ != 1048576)
	goto ag
ah:
	if aw != 0 {
		ag = cv
		d5 = aw
		cz = aZ
		ay = K
		goto ay
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	C = dQ
	ax = dR & 3145728
	a0 = dR
	goto ai
aj:
	if ax != 0 {
		d2 = aw
		cy = ax
		d3 = a0
		goto av
	}
	dS = 127
	dT = int32(uint32(a0)>>22) & dS
	a1 = base.B2i32(dT != dS)
	a2 = dT
	goto ak
al:
	dU = gQ
	goto am
an:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(d == 5) != 0 {
		goto cr
	}
	dV = a2
cs:
	a3 = dV
	goto ao
cr:
	m.StepsLeft = b - 1
	gS = Fn4573(m, C)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		e = C
		f = o
		g = a1
		h = B
		i = ax
		j = A
		k = a2
		l = E
		n = 5
		goto a
	}
	dV = gS
	goto cs
ap:
	dW = C + 16
	dX = 0
	if a3 < dX {
		cw = dX
		goto k
	}
	dY = a3 & 16777215
	gV = *(*int32)(unsafe.Add(a, _consts[9]))
	if gV <= dY {
		cw = 0
		goto k
	}
	gW = *(*int32)(unsafe.Add(a, uint32(dY<<4)+uint32(_consts[10])))
	cw = gW
k:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if gX&32 != 0 {
		goto ct
	}
	dZ = dW
cu:
	gZ = *(*int32)(unsafe.Add(a, uint32(C+12)))
	a4 = gZ
	a5 = dZ
	a6 = cw
	goto aq
ct:
	gY = *(*int32)(unsafe.Add(a, uint32(dW)))
	dZ = gY
	goto cu
ar:
	m.StepsLeft = b - 1
	g1 = Fn9504(m, a5, a4, a6)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		e = C
		f = o
		g = a4
		h = B
		i = a5
		j = A
		k = a6
		l = E
		n = 6
		goto a
	}
	cx = g1
	goto as
at:
	g4 = *(*int32)(unsafe.Add(a, uint32(C)))
	d0 = cx | g4&-3145729
	*(*int32)(unsafe.Add(a, uint32(C))) = d0
	d1 = d0
	goto au
aw:
	d4 = C
	goto ax
az:
	d6 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	a7 = base.B2i32(d6 != 1)
	p = d6
	goto aA
aB:
	if a7 != 0 {
		aB = ag
		bc = a7
		cE = cz
		w = A
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d7 = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	g8 = base.B2i32(base.B2i32(d7 == 1)&ag == 0)
	if base.B2i32(d7 == 1)&ag == 0 {
		aB = ag
		bc = g8
		cE = a8
		w = A
		goto g
	}
	d8 = q + 16
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if g9&32 != 0 {
		goto cv
	}
	d9 = d8
cw:
	az = int32(*(*int8)(unsafe.Add(a, uint32(d9))))
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(az)
	ea = a8 + 16
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+1)))
	if hb&32 != 0 {
		goto cx
	}
	eb = ea
cy:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(eb))))
	if aA < az {
		goto b
	}
	ec = 0
	ed = base.B2i32(o == ec)
	if ed == ec {
		goto cz
	}
	ee = ed
cA:
	ef = az
	eg = ee
	eh = aA
	R = aA & 255
	goto aC
cv:
	ha = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = ha
	goto cw
cx:
	hc = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = hc
	goto cy
cz:
	hd = base.B2i32(az == aA)
	if az == aA {
		goto b
	}
	ee = hd
	goto cA
aD:
	hf = *(*int32)(unsafe.Add(a, _consts[11]))
	a9 = hf
	ba = c + 52
	goto aE
aF:
	ei = 1
	m.StepsLeft = b - 1
	hh = Fn9485(m, a9, ba, ei, B)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == ei {
		e = S
		f = o
		g = a9
		h = B
		i = ba
		j = R
		k = ay
		l = p
		n = 7
		goto a
	}
	ah = hh
	goto aG
aH:
	hk = *(*int32)(unsafe.Add(a, uint32(ah)))
	ej = hk&-3145729 | 1048576
	*(*int32)(unsafe.Add(a, uint32(ah))) = ej
	cC = ej
	goto aI
aJ:
	m.StepsLeft = b - 1
	hm = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, ah, af)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		e = S
		f = o
		g = cC
		h = B
		i = ah
		j = R
		k = ay
		l = p
		n = 8
		goto a
	}
	cD = hm
	goto aK
aL:
	if cD != 0 {
		goto b
	}
	bb = base.B2i32(R == S&255)
	if bb&base.B2i32(o == 0) != 0 {
		goto b
	}
	ai = S + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(ai)
	hp = base.B2i32(o == 0)
	if o == 0 {
		S = ai
		cA = hp
		cB = bb
		goto f
	}
	ek = base.B2i32(R != ai&255)
	if R != ai&255 {
		S = ai
		cA = ek
		cB = bb
		goto f
	}
	el = ai
	em = ek
	en = bb
	goto aM
aN:
	if aB == 0 {
		goto cB
	}
	aj = q + 16
	L = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ht = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = ht & 8192
	hu = base.B2i32(ak == 0)
	if ak == 0 {
		goto cC
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aj)))
	eo = hv
cD:
	ep = int32(*(*int8)(unsafe.Add(a, uint32(eo))))
	hw = base.B2i32(uint32(ep-58) < 4294967286)
	if uint32(ep-58) < 4294967286 {
		aa = aj
		s = o
		H = hu
		ab = hw
		r = L
		t = w
		O = ak
		goto c
	}
	al = L + 16
	hx = *(*int32)(unsafe.Add(a, uint32(L)))
	eq = hx & 8192
	if eq != 0 {
		goto cE
	}
	er = al
cF:
	es = int32(*(*int8)(unsafe.Add(a, uint32(er))))
	hz = base.B2i32(uint32(es-58) < 4294967286)
	if uint32(es-58) < 4294967286 {
		aa = aj
		s = o
		H = hz
		ab = al
		r = L
		t = w
		O = ak
		goto c
	}
	if ak != 0 {
		goto cG
	}
	et = aj
cH:
	if 0 < p {
		goto cI
	}
	cH = ak
cJ:
	if eq != 0 {
		goto cK
	}
	cI = al
cL:
	cJ = *(*int32)(unsafe.Add(a, uint32(L+12)))
	ew = 0
	ex = base.B2i32(cJ <= ew)
	if ex == ew {
		goto cM
	}
	eB = cJ
	eC = ex
	eD = cI
cN:
	cL = eB
	am = eC
	bg = eD
	aC = L
	u = cH
	goto aO
cB:
	hs = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aa = aB
	s = o
	H = bc
	ab = B
	r = hs
	t = w
	O = ay
	goto c
cC:
	eo = aj
	goto cD
cE:
	hy = *(*int32)(unsafe.Add(a, uint32(al)))
	er = hy
	goto cF
cG:
	hA = *(*int32)(unsafe.Add(a, uint32(aj)))
	et = hA
	goto cH
cI:
	bd = et
	cF = p + 1
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = int32(*(*int8)(unsafe.Add(a, uint32(bd))))
	hB = base.B2i32(uint32(eu-58) < 4294967286)
	if uint32(eu-58) < 4294967286 {
		aa = bd
		s = o
		H = hB
		ab = al
		r = L
		t = w
		O = cF
		goto c
	}
	ev = 1
	cG = cF - ev
	if 2 <= cG {
		bd = bd + ev
		cF = cG
		goto cO
	}
	cH = cG
	goto cJ
cK:
	hC = *(*int32)(unsafe.Add(a, uint32(al)))
	cI = hC
	goto cL
cM:
	cK = cJ + 1
	be = cI
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = int32(*(*int8)(unsafe.Add(a, uint32(be))))
	hD = base.B2i32(uint32(ey-58) < 4294967286)
	if uint32(ey-58) < 4294967286 {
		aa = cK
		s = o
		H = hD
		ab = be
		r = L
		t = w
		O = cH
		goto c
	}
	ez = 1
	eA = be + ez
	bf = cK - ez
	hE = base.B2i32(2 <= bf)
	if 2 <= bf {
		cK = bf
		be = eA
		goto cP
	}
	eB = bf
	eC = hE
	eD = eA
	goto cN
aP:
	aD = 0
	hG = m.G1
	if hG == 2 {
		goto cQ
	}
	cM = q
	ao = 10
	bh = aD
	eE = aD
	bi = aD
	bj = aD
cR:
	hR = m.G1
	if hR == 2 {
		goto cS
	}
	aE = aD
cT:
	hY = m.G1
	if hY == 0 {
		goto cU
	}
	bl = cM
	T = eE
cV:
	h0 = m.G1
	eF = 0
	if base.B2i32(h0 == eF)|base.B2i32(aE == eF) != 0 {
		goto cW
	}
	eG = bl
cX:
	h3 = m.G1
	if h3 == 0 {
		goto cY
	}
	bm = eG
cZ:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(aE == 1) != 0 {
		goto c0
	}
c1:
	h7 = m.G1
	if h7 == 0 {
		goto c2
	}
	bn = bm
	bo = bi
	bp = bj
c3:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(aE == 2) != 0 {
		goto c4
	}
	aF = bn
c5:
	ie = m.G1
	if ie != 0 {
		goto c6
	}
	cO = base.B2i32(bh == 0)
c7:
	ig = m.G1
	if ig == 0 {
		goto c8
	}
	bq = aF
c9:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(aE == 3) != 0 {
		goto da
	}
db:
	ik = m.G1
	if ik == 0 {
		goto dc
	}
	br = bq
l:
	il = m.G1
	if il == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	iv = m.G1
	if iv == 1 {
		e = cL
		f = o
		g = am
		h = bg
		i = aC
		j = w
		k = u
		l = p
		n = 9
		goto a
	}
	U = eM
	goto aQ
cQ:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 24
	hK = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = *(*int32)(unsafe.Add(a, uint32(an)))
	hM = *(*int32)(unsafe.Add(a, uint32(an)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(an)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(an)+16))
	hP = *(*int32)(unsafe.Add(a, uint32(an)+20))
	hQ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cM = hL
	ao = hQ
	bh = hM
	eE = hN
	bi = hO
	bj = hP
	goto cR
d:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = bw
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	ir = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bs
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = bv
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 24
	eM = 0
	goto m
cS:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	aE = hX
	goto cT
cU:
	hZ = m.G0
	bk = hZ - 16
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = cM
	bl = bk + 12
	T = bk
	goto cV
cW:
	m.StepsLeft = b - 1
	h1 = Fn9580(m, bl)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		bs = bl
		bt = ao
		bu = bi
		bv = bj
		bw = 0
		goto d
	}
	eG = h1
	goto cX
cY:
	h4 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	bm = h4
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn9585(m, bm)
	a = m.M
	b = m.StepsLeft
	eH = 1
	h6 = m.G1
	if h6 == eH {
		bs = bm
		bt = ao
		bu = bi
		bv = bj
		bw = eH
		goto d
	}
	goto c1
c2:
	cN = *(*int32)(unsafe.Add(a, uint32(T)+12))
	eI = cN + 16
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+1)))
	if h8&32 != 0 {
		goto de
	}
	eJ = eI
df:
	if bh != 0 {
		goto dg
	}
	eK = T + 8
dh:
	ia = *(*int32)(unsafe.Add(a, uint32(cN+12)))
	bn = ia
	bo = eJ
	bp = eK
	goto c3
de:
	h9 = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = h9
	goto df
dg:
	eK = 0
	goto dh
c4:
	m.StepsLeft = b - 1
	ic = Fn4220(m, bo, bn, bp, 0, ao, 7)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		bs = bn
		bt = ao
		bu = bo
		bv = bp
		bw = 2
		goto d
	}
	aF = ic
	goto c5
c6:
	cO = ao
	goto c7
c8:
	if cO != 0 {
		br = aF
		goto l
	}
	if aF != 2 {
		br = aF
		goto l
	}
	ih = *(*int32)(unsafe.Add(a, uint32(T)+12))
	bq = ih
	goto c9
da:
	m.StepsLeft = b - 1
	Fn4227(m, bq)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		bs = bq
		bt = cO
		bu = bo
		bv = bp
		bw = 3
		goto d
	}
	goto db
dc:
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	m.G0 = T + 16
	if br == 2 {
		goto di
	}
	eL = br
dj:
	eM = eL
	goto m
di:
	eL = 1
	goto dj
aR:
	aG = 0
	ix = m.G1
	if ix == 2 {
		goto dk
	}
	cP = aC
	ar = 10
	bx = aG
	eN = aG
	by = aG
	bz = aG
dl:
	iI = m.G1
	if iI == 2 {
		goto dm
	}
	aH = aG
dn:
	iP = m.G1
	if iP == 0 {
		goto do
	}
	bB = cP
	V = eN
dp:
	iR = m.G1
	eO = 0
	if base.B2i32(iR == eO)|base.B2i32(aH == eO) != 0 {
		goto dq
	}
	eP = bB
dr:
	iU = m.G1
	if iU == 0 {
		goto ds
	}
	bC = eP
dt:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(aH == 1) != 0 {
		goto du
	}
dv:
	iY = m.G1
	if iY == 0 {
		goto dw
	}
	bD = bC
	bE = by
	bF = bz
dx:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(aH == 2) != 0 {
		goto dy
	}
	aI = bD
dz:
	i5 = m.G1
	if i5 != 0 {
		goto dA
	}
	cR = base.B2i32(bx == 0)
dB:
	i6 = m.G1
	if i6 == 0 {
		goto dC
	}
	bG = aI
dD:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(aH == 3) != 0 {
		goto dE
	}
dF:
	ja = m.G1
	if ja == 0 {
		goto dG
	}
	bH = bG
n:
	jb = m.G1
	if jb == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	jl = m.G1
	if jl == 1 {
		e = U
		f = o
		g = am
		h = bg
		i = aC
		j = w
		k = u
		l = p
		n = 10
		goto a
	}
	W = eV
	goto aS
dk:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 24
	iB = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(aq)))
	iD = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	iF = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	iG = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	iH = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cP = iC
	ar = iH
	bx = iD
	eN = iE
	by = iF
	bz = iG
	goto dl
e:
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = bM
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 4
	jh = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bI
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = bL
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 24
	eV = 0
	goto o
dm:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 4
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	aH = iO
	goto dn
do:
	iQ = m.G0
	bA = iQ - 16
	m.G0 = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = cP
	bB = bA + 12
	V = bA
	goto dp
dq:
	m.StepsLeft = b - 1
	iS = Fn9580(m, bB)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		bI = bB
		bJ = ar
		bK = by
		bL = bz
		bM = 0
		goto e
	}
	eP = iS
	goto dr
ds:
	iV = *(*int32)(unsafe.Add(a, uint32(V)+12))
	bC = iV
	goto dt
du:
	m.StepsLeft = b - 1
	Fn9585(m, bC)
	a = m.M
	b = m.StepsLeft
	eQ = 1
	iX = m.G1
	if iX == eQ {
		bI = bC
		bJ = ar
		bK = by
		bL = bz
		bM = eQ
		goto e
	}
	goto dv
dw:
	cQ = *(*int32)(unsafe.Add(a, uint32(V)+12))
	eR = cQ + 16
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+1)))
	if iZ&32 != 0 {
		goto dI
	}
	eS = eR
dJ:
	if bx != 0 {
		goto dK
	}
	eT = V + 8
dL:
	i1 = *(*int32)(unsafe.Add(a, uint32(cQ+12)))
	bD = i1
	bE = eS
	bF = eT
	goto dx
dI:
	i0 = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = i0
	goto dJ
dK:
	eT = 0
	goto dL
dy:
	m.StepsLeft = b - 1
	i3 = Fn4220(m, bE, bD, bF, 0, ar, 7)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		bI = bD
		bJ = ar
		bK = bE
		bL = bF
		bM = 2
		goto e
	}
	aI = i3
	goto dz
dA:
	cR = ar
	goto dB
dC:
	if cR != 0 {
		bH = aI
		goto n
	}
	if aI != 2 {
		bH = aI
		goto n
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	bG = i7
	goto dD
dE:
	m.StepsLeft = b - 1
	Fn4227(m, bG)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		bI = bG
		bJ = cR
		bK = bE
		bL = bF
		bM = 3
		goto e
	}
	goto dF
dG:
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	m.G0 = V + 16
	if bH == 2 {
		goto dM
	}
	eU = bH
dN:
	eV = eU
	goto o
dM:
	eU = 1
	goto dN
aT:
	bN = bg
	goto aU
aV:
	if bN != 0 {
		Y = U
		bT = am
		c0 = bN
		x = W
		z = w
		goto h
	}
	jo = base.B2i32(W&1 == 0)
	if W&1 == 0 {
		Y = U
		bT = am
		c0 = jo
		x = W
		z = w
		goto h
	}
	jp = *(*int32)(unsafe.Add(a, _consts[41]))
	eW = 1
	cS = U >> (uint(eW) % 32)
	cT = W >> (uint(eW) % 32)
	jq = base.B2i32(cT < cS)
	if cT < cS {
		goto b
	}
	eX = cS
	eY = jq
	X = cT
	aJ = jp
	goto aW
aY:
	e0 = 0
	e1 = base.B2i32(o == e0)
	if e1 == e0 {
		goto dO
	}
	e2 = e1
dP:
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	cU = e2
	goto aZ
dO:
	js = base.B2i32(F == X)
	if F == X {
		goto b
	}
	e2 = js
	goto dP
a0:
	e3 = 0
	ju = m.G1
	if ju == 2 {
		goto dQ
	}
	cV = aJ
	cW = 25283943
	aK = c
	e4 = e3
dR:
	jD = m.G1
	if jD == 2 {
		goto dS
	}
	e5 = e3
dT:
	jK = m.G1
	if jK == 0 {
		goto dU
	}
	cY = e4
dV:
	jM = m.G1
	e6 = 0
	if base.B2i32(jM == e6)|base.B2i32(e5 == e6) != 0 {
		goto dW
	}
	e7 = aK
dX:
	jP = m.G1
	if jP == 0 {
		goto dY
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jZ = m.G1
	if jZ == 1 {
		e = F
		f = o
		g = cU
		h = X
		i = bO
		j = aJ
		k = u
		l = p
		n = 11
		goto a
	}
	bR = e8
	goto a1
dQ:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 16
	jy = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(jy)))
	jz = *(*int32)(unsafe.Add(a, uint32(bP)))
	jA = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	jC = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	cV = jz
	cW = jA
	aK = jB
	e4 = jC
	goto dR
dZ:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = 0
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cV
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = cY
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 16
	e8 = 0
	goto p
dS:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 4
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	e5 = jJ
	goto dT
dU:
	jL = m.G0
	cX = jL - 16
	m.G0 = cX
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = aK
	cY = cX
	goto dV
dW:
	m.StepsLeft = b - 1
	jN = Fn9368(m, cV, cW, aK)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		goto dZ
	}
	e7 = jN
	goto dX
dY:
	m.G0 = cY + 16
	e8 = e7
	goto p
a2:
	m.StepsLeft = b - 1
	j1 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, bR, af)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		e = F
		f = o
		g = bR
		h = X
		i = bO
		j = aJ
		k = u
		l = p
		n = 12
		goto a
	}
	cZ = j1
	goto a3
a4:
	if cZ != 0 {
		goto b
	}
	bS = base.B2i32(F == X)
	e9 = F + 1
	fa = base.B2i32(bS == 0)
	if bS == 0 {
		F = e9
		eZ = fa
		bO = bS
		goto aX
	}
	fb = e9
	fc = fa
	fd = bS
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = -1065345019
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 18790481920
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 25294283
	j6 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j6
	j7 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(j7)
	bU = c + 52
	goto a7
a8:
	m.StepsLeft = b - 1
	j9 = Fn9489(m, bU)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		e = Y
		f = o
		g = bT
		h = bU
		i = x
		j = z
		k = u
		l = p
		n = 13
		goto a
	}
	c1 = j9
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c1
	bV = c + 78
	bW = c + 52
	goto bb
bc:
	m.StepsLeft = b - 1
	kd = Fn9463(m, 28507952, bW, bV)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		e = Y
		f = o
		g = bV
		h = bW
		i = x
		j = z
		k = u
		l = p
		n = 14
		goto a
	}
	N = kd
	goto bd
be:
	fe = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p<<(uint(fe)%32) | fe
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	if o != 0 {
		goto d0
	}
	ff = 138
d1:
	G = ff
	bX = c + 32
	goto bf
d0:
	ff = 60
	goto d1
bg:
	fg = 1
	m.StepsLeft = b - 1
	kh = Fn10846(m, Y, G, fg, bX)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == fg {
		e = Y
		f = G
		g = bX
		h = N
		i = x
		j = z
		k = u
		l = p
		n = 15
		goto a
	}
	bY = kh
	goto bh
bi:
	kk = base.B2i32(bY == 0)
	if bY == 0 {
		goto b
	}
	fh = kk
	goto bj
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Z
	bZ = c + 40
	goto bm
bn:
	fj = 2
	kn = m.G1
	if kn == fj {
		goto d2
	}
	b0 = fj
	c3 = bZ
	c4 = N
d3:
	kv = m.G1
	kw = m.G1
	if kw == 2 {
		goto d4
	}
	fk = 0
d5:
	if base.B2i32(kv == 0)|base.B2i32(fk == 0) != 0 {
		goto d6
	}
	fm = b0
d7:
	kF = m.G1
	if kF == 0 {
		goto d8
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	kP = m.G1
	if kP == 1 {
		e = Z
		f = G
		g = bZ
		h = N
		i = x
		j = z
		k = u
		l = p
		n = 16
		goto a
	}
	b1 = fn
	goto bo
d2:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 12
	kr = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = *(*int32)(unsafe.Add(a, uint32(c2)))
	kt = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	b0 = ks
	c3 = kt
	c4 = ku
	goto d3
d9:
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = fl
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + 4
	kL = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = b0
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = c4
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO + 12
	fn = 0
	goto q
d4:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	fk = kC
	goto d5
d6:
	fl = 0
	m.StepsLeft = b - 1
	kD = Fn9363(m, b0, c3, c4, fl)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		goto d9
	}
	fm = kD
	goto d7
d8:
	fn = fm
	goto q
bp:
	m.StepsLeft = b - 1
	kR = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, b1, af)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		e = Z
		f = G
		g = b1
		h = N
		i = x
		j = z
		k = u
		l = p
		n = 17
		goto a
	}
	b2 = kR
	goto bq
br:
	fo = kT
	goto bs
bt:
	c6 = 0
	kV = m.G1
	if kV == 2 {
		goto ea
	}
	b4 = Z
	c7 = z
	c8 = c6
	c9 = c6
eb:
	k4 = m.G1
	k5 = m.G1
	if k5 == 2 {
		goto ec
	}
	fp = c6
ed:
	if base.B2i32(k4 == 0)|base.B2i32(fp == 0) != 0 {
		goto ee
	}
	fr = b4
ef:
	le = m.G1
	if le == 0 {
		goto eg
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	lo = m.G1
	if lo == 1 {
		e = Z
		f = G
		g = b2
		h = N
		i = x
		j = z
		k = u
		l = p
		n = 18
		goto a
	}
	aL = fs
	goto bu
ea:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 16
	kZ = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	k1 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	k3 = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	b4 = k0
	c7 = k1
	c8 = k2
	c9 = k3
	goto eb
eh:
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = 0
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 4
	lk = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b4
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = c9
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + 16
	fs = 0
	goto r
ec:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 4
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	fp = lb
	goto ed
ee:
	fq = 1
	m.StepsLeft = b - 1
	lc = Fn10879(m, b4, c7, c8, c9, fq)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == fq {
		goto eh
	}
	fr = lc
	goto ef
eg:
	fs = fr
	goto r
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	b6 = c + 16
	goto bw
bx:
	ft = 1
	m.StepsLeft = b - 1
	lr = Fn10846(m, aL, G, ft, b6)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == ft {
		e = aL
		f = G
		g = b6
		h = N
		i = x
		j = z
		k = u
		l = p
		n = 19
		goto a
	}
	b7 = lr
	goto by
bz:
	fu = lt
	goto bA
bB:
	m.StepsLeft = b - 1
	lw = Fn9629(m, q, r)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		e = aa
		f = s
		g = H
		h = ab
		i = r
		j = t
		k = O
		l = p
		n = 20
		goto a
	}
	at = lw
	goto bC
bD:
	if 0 < at {
		goto b
	}
	fv = 0
	fw = base.B2i32(s == fv)
	if fw == fv {
		goto ei
	}
	fx = at
ej:
	da = fx
	b8 = fw
	goto bE
ei:
	lz = base.B2i32(at == 0)
	if at == 0 {
		goto b
	}
	fx = lz
	goto ej
bF:
	db = 0
	lB = m.G1
	if lB == 2 {
		goto ek
	}
	ca = r
	dc = t
	dd = db
	de = db
el:
	lK = m.G1
	lL = m.G1
	if lL == 2 {
		goto em
	}
	fy = db
en:
	if base.B2i32(lK == 0)|base.B2i32(fy == 0) != 0 {
		goto eo
	}
	fA = ca
ep:
	lU = m.G1
	if lU == 0 {
		goto eq
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	l9 = m.G1
	if l9 == 1 {
		e = da
		f = s
		g = H
		h = b8
		i = r
		j = t
		k = O
		l = p
		n = 21
		goto a
	}
	I = fB
	goto bG
ek:
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE - 16
	lF = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(lF)))
	lG = *(*int32)(unsafe.Add(a, uint32(b9)))
	lH = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	lJ = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	ca = lG
	dc = lH
	dd = lI
	de = lJ
	goto el
er:
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = 0
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + 4
	l5 = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = ca
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = de
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 16
	fB = 0
	goto s
em:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 4
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	fy = lR
	goto en
eo:
	fz = 1
	m.StepsLeft = b - 1
	lS = Fn10879(m, ca, dc, dd, de, fz)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == fz {
		goto er
	}
	fA = lS
	goto ep
eq:
	fB = fA
	goto s
bH:
	mb = *(*int32)(unsafe.Add(a, _consts[11]))
	cc = mb
	goto bI
bJ:
	m.StepsLeft = b - 1
	md = Fn9522(m, cc, q)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		e = cc
		f = s
		g = H
		h = b8
		i = r
		j = t
		k = I
		l = p
		n = 22
		goto a
	}
	fC = md
	goto bK
bM:
	m.StepsLeft = b - 1
	mg = Fn9630(m, D, I)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		e = D
		f = s
		g = aM
		h = df
		i = r
		j = t
		k = I
		l = p
		n = 23
		goto a
	}
	cd = mg
	goto bN
bO:
	fD = mi
	goto bP
bQ:
	if s != 0 {
		dg = aM
		dh = cd
		goto bX
	}
	ce = 2
	goto bR
bS:
	m.StepsLeft = b - 1
	ml = Fn9630(m, D, r)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		e = D
		f = s
		g = aM
		h = ce
		i = r
		j = t
		k = I
		l = p
		n = 24
		goto a
	}
	cf = ml
	goto bT
bU:
	fE = mn
	goto bV
bY:
	di = 0
	mp = m.G1
	if mp == 2 {
		goto es
	}
	ch = D
	dj = t
	dk = di
	dl = di
et:
	my = m.G1
	mz = m.G1
	if mz == 2 {
		goto eu
	}
	fF = di
ev:
	if base.B2i32(my == 0)|base.B2i32(fF == 0) != 0 {
		goto ew
	}
	fH = ch
ex:
	mI = m.G1
	if mI == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	mS = m.G1
	if mS == 1 {
		e = D
		f = s
		g = dg
		h = dh
		i = r
		j = t
		k = I
		l = p
		n = 25
		goto a
	}
	fJ = fI
	goto bZ
es:
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms - 16
	mt = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(mt)))
	mu = *(*int32)(unsafe.Add(a, uint32(cg)))
	mv = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	mx = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	ch = mu
	dj = mv
	dk = mw
	dl = mx
	goto et
ez:
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = 0
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN + 4
	mO = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = dl
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 16
	fI = 0
	goto t
eu:
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC - 4
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	fF = mF
	goto ev
ew:
	fG = 1
	m.StepsLeft = b - 1
	mG = Fn10879(m, ch, dj, dk, dl, fG)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == fG {
		goto ez
	}
	fH = mG
	goto ex
ey:
	fI = fH
	goto t
b0:
	m.StepsLeft = b - 1
	mU = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, D, af)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		e = D
		f = s
		g = cj
		h = ac
		i = r
		j = t
		k = I
		l = p
		n = 26
		goto a
	}
	dm = mU
	goto b1
b2:
	if dm != 0 {
		goto b
	}
	if ac == 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ac
	ad = ac
	ck = base.B2i32(ac == 0)
	goto b3
b4:
	if ck != 0 {
		dn = ck
		goto u
	}
	fK = ad & 3
	if fK != 0 {
		dn = fK
		goto u
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ad)))
	fM = base.B2i32(fL&31 == 5)
	if fL&31 == 5 {
		aN = ad
		fN = fM
		goto ca
	}
	dn = fM
u:
	do = dn
	goto b5
b6:
	m.StepsLeft = b - 1
	mZ = Fn7634(m, ad, 5, 25250488, 3377)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == 1 {
		e = ad
		f = s
		g = cj
		h = do
		i = r
		j = t
		k = I
		l = p
		n = 27
		goto a
	}
	dp = mZ
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dp
	goto b9
cb:
	cl = fN
	goto cc
cd:
	fO = m2
	goto ce
cf:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(d == 28) != 0 {
		goto eA
	}
	fP = cl
eB:
	m7 = m.G1
	if fP != 0 {
		goto eC
	}
	fQ = 1
eD:
	if fQ == 0 {
		goto b
	}
	goto cg
eA:
	m.StepsLeft = b - 1
	m5 = Fn9630(m, aN, r)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		e = aN
		f = s
		g = cj
		h = cl
		i = r
		j = t
		k = I
		l = p
		n = 28
		goto a
	}
	fP = m5
	goto eB
eC:
	fQ = m7
	goto eD
ch:
	dq = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	if dq == 0 {
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(r+12)))
	m9 = base.B2i32(dq <= dr)
	if dq <= dr {
		D = aN
		aM = dr
		df = m9
		goto bL
	}
	goto b
ci:
	m.G0 = c + 80
	m.StepsLeft = b
	return q
}
func Fn9825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, gM, gN, gO, gP, gQ, I, gR, gS, gT, gU, gV, gW, gX, gY, gZ int32
	var aa, V, B, c, eD, cU, eE, a2, cV, g0, g1, g2, g3, g4, g5, g6 int32
	var j, g7, g8, eF, bz, e, g9, ha, hb, eG, cW, eH, hc, hd, a3, a4 int32
	var bA, he, hf, eI, cX, hg, hh, hi, hj, hk, eJ, hl, hm, aN, eK, hn int32
	var ho, hp, hq, hr, hs, ht, cY, hu, eL, bB, eM, hv, bC, hw, eN, hx int32
	var hy, cZ, hz, a5, eO, hA, hB, c0, hC, hD, eP, hE, eQ, hF, eR, eS int32
	var eT, hG, hH, hI, hJ, hK, hL, eU, hM, hN, hO, c1, hP, bD, hQ, eV int32
	var C, as, hR, eW, hS, c2, c3, hT, hU, hV, K, a6, L, bE, hW, eX int32
	var hX, hY, eY, hZ, c4, h0, eZ, h1, bF, h2, e0, h3, h4, e1, h5, e2 int32
	var a7, a8, bG, h6, e3, h7, c5, h8, h9, ia, ib, ic, bH, id, ie, ig int32
	var ih, aO, bI, e4, e5, ii, ij, ik, il, im, in, io, c6, ip, iq, e6 int32
	var a9, at, ir, is, e7, it, iu, e8, bJ, iv, e9, iw, ix, c7, c8, iy int32
	var fa, iz, iA, fb, fc, fd, fe, iB, iC, iD, iE, iF, iG, bK, iH, iI int32
	var iJ, ff, iK, c9, iL, fg, fh, S, iM, iN, bL, iO, iP, iQ, T, iR int32
	var da, aP, au, iS, iT, iU, bM, fi, aQ, ba, bb, bc, bd, be, iV, fj int32
	var iW, iX, iY, iZ, i0, db, i1, i2, i3, bN, dc, dd, i4, i5, i6, i7 int32
	var i8, i9, ja, de, jb, fk, jc, jd, df, je, fl, jf, jg, fm, fn, jh int32
	var ji, jj, jk, jl, jm, dg, jn, jo, jp, jq, jr, dh, bf, aR, ab, ac int32
	var U, js, jt, bO, fo, ju, jv, jw, fp, di, jx, jy, jz, fq, jA, fr int32
	var fs, dj, jB, ft, bP, fu, jC, jD, fv, W, fw, aS, jE, jF, jG, jH int32
	var jI, jJ, aT, h, f, bg, dk, d, jK, bh, jL, jM, bQ, bR, bi, jN int32
	var jO, jP, fx, jQ, fy, bS, bT, jR, bU, jS, jT, jU, dl, jV, fz, bj int32
	var bk, jW, bV, jX, jY, jZ, fA, j0, j1, fB, fC, dm, dn, j2, fD, bl int32
	var do, j3, bm, j4, j5, j6, dp, j7, j8, j9, bW, Q, P, ka, dq, bX int32
	var kb, fE, kc, kd, ke, bY, kf, fF, fG, fH, dr, kg, bn, kh, ki, kj int32
	var kk, kl, bo, km, kn, ko, kp, kq, X, fI, fJ, fK, fL, kr, ks, kt int32
	var ku, kv, kw, kx, aU, ky, kz, bp, bZ, aV, ds, dt, kA, fM, kB, kC int32
	var fN, kD, kE, b0, kF, kG, fO, kH, du, kI, b1, kJ, kK, b2, kL, kM int32
	var kN, bq, kO, kP, b3, kQ, kR, kS, dv, dw, kT, kU, dx, kV, kW, kX int32
	var br, bs, bt, kY, kZ, k0, k1, k2, k3, bu, k4, k5, k6, k7, k8, fP int32
	var k9, la, fQ, fR, fS, lb, fT, dy, lc, ld, le, fU, b4, lf, lg, D int32
	var bv, z, aW, av, fV, fW, aw, lh, li, lj, lk, ll, lm, fX, b5, ln int32
	var lo, lp, dz, ax, fY, fZ, f0, f1, f2, dA, b6, f3, lq, b7, lr, f4 int32
	var ls, lt, f5, lu, lv, f6, f7, lw, dB, b8, f8, dC, b9, f9, lx, ly int32
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, ca int32
	var dD, gq, gr, dE, dF, dG, dH, lz, lA, cb, cc, lB, lC, lD, gs, dI int32
	var dJ, dK, dL, dM, lE, lF, cd, lG, lH, lI, gt, dN, dO, dP, dQ, dR int32
	var lJ, lK, ce, lL, lM, lN, gu, gv, dS, dT, dU, dV, lO, lP, cf, cg int32
	var lQ, lR, lS, bw, ch, ci, cj, ck, cl, lT, lU, bx, cm, cn, co, cp int32
	var cq, lV, lW, cr, cs, dW, dX, dY, dZ, d0, lX, lY, gw, ct, d1, d2 int32
	var d3, d4, d5, cu, lZ, ad, ae, af, ag, ah, ai, aj, l4, ay, az, aA int32
	var aB, aC, aD, aE, l5, l6, l7, l, n, o, p, q, r, s, t, l8 int32
	var l9, ma, mb, mc, md, J, me, mf, mg int32
	var by, mh, mi, mj, mk, ml, F, i, G, H, g, d6, cv, cw, aX, aY int64
	var aZ, cx, cy, a0, aF, Y, cz, mm, gx, ak, cA, gy, cB, gz, gA, gB int64
	var gC, d7, d8, cC, cD, mn, d9, ea, mo, gD, gE, N, al, A, am, gF int64
	var gG, k, cE, gH, cF, gI, gJ, eb, ec, a1, Z, gK, aG, E, O, gL int64
	var R, cG, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, cH, ep int64
	var eq, cI, er, cJ, es, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, et int64
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, an, ao, ap, aq, ar, aH, aI int64
	var aJ, aK, aL, u, v, w, x, y int64
	aM = 0
	by = 0
	gM = m.G1
	if gM == 2 {
		goto t
	}
	aa = l0
	V = l1
	B = l2
	c = l3
	eD = aM
	cU = aM
	eE = aM
	a2 = aM
	F = by
	cV = aM
	i = by
	G = by
	H = by
	g = by
u:
	g0 = m.G1
	if g0 == 2 {
		goto v
	}
	j = aM
w:
	g7 = m.G1
	if g7 == 0 {
		goto x
	}
	bz = eD
	e = eE
y:
	g9 = m.G1
	if g9 == 0 {
		goto z
	}
	a3 = bz
	a4 = cU
	bA = cV
A:
	he = m.G1
	if he|bA == 0 {
		goto B
	}
	hf = m.G1
	eI = 0
	if base.B2i32(hf == eI)|base.B2i32(j == eI) != 0 {
		goto C
	}
	bD = bA
D:
	hQ = m.G1
	if hQ == 0 {
		goto E
	}
	C = aa
	as = bD
g:
	hR = m.G1
	if hR == 0 {
		goto F
	}
	K = V
	a6 = a3
	L = a4
	bE = a2
G:
	hW = m.G1
	if a6 != 0 {
		goto H
	}
	eX = 1
I:
	if eX != 0 {
		goto J
	}
	eZ = a6
K:
	h1 = m.G1
	if h1 != 0 {
		goto L
	}
	bF = e + 48
M:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(j == 2) != 0 {
		goto N
	}
	e1 = bF
O:
	h5 = m.G1
	if h5 == 0 {
		goto P
	}
	a7 = e1
	a8 = bE
	bG = as
Q:
	h6 = m.G1
	if a8 != 0 {
		goto R
	}
	e3 = 1
S:
	if e3 != 0 {
		goto T
	}
	fh = a7
	S = bG
U:
	iM = m.G1
	if iM == 0 {
		goto V
	}
	bL = fh
W:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(j == 4) != 0 {
		goto X
	}
	T = bL
Y:
	iR = m.G1
	if iR == 0 {
		goto Z
	}
	aP = C
	au = a8
aa:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(j == 5) != 0 {
		goto ab
	}
ac:
	iU = m.G1
	if iU == 0 {
		goto ad
	}
	aQ = aP
	ba = K
	bb = T
	bc = L
	bd = au
	be = S
e:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(j == 6) != 0 {
		goto ae
	}
af:
	jr = m.G1
	if jr == 0 {
		goto ag
	}
	dh = aQ
	bf = ba
	aR = bb
	ab = bc
	ac = bd
	U = be
ah:
	js = m.G1
	jt = m.G1
	if jt != 0 {
		goto ai
	}
	bO = base.B2i32(dh&16415 != 16389)
aj:
	if bO != 0 {
		goto ak
	}
	fo = 1
al:
	if fo != 0 {
		goto am
	}
an:
	jw = m.G1
	if jw == 0 {
		goto ao
	}
	di = bO
	aX = F
	aY = G
	aZ = H
ap:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(j == 8) != 0 {
		goto aq
	}
ar:
	jz = m.G1
	if jz == 0 {
		goto as
	}
	aT = di
	h = bf
	f = aR
	bg = ab
	dk = ac
	a0 = aX
	d = U
	aF = aY
	Y = aZ
h:
	jK = m.G1
	if jK != 0 {
		goto at
	}
	bh = base.B2i32(f == 0)
au:
	jL = m.G1
	if jL == 0 {
		goto av
	}
	bQ = aT
	bR = bg
	bi = bh
aw:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(j == 9) != 0 {
		goto ax
	}
	fx = bQ
ay:
	jQ = m.G1
	if jQ == 0 {
		goto az
	}
	bS = fx
	bT = bR
	cz = a0
aA:
	jR = m.G1
	if jR == 0 {
		goto aB
	}
	bU = bT
aC:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(j == 10) != 0 {
		goto aD
	}
aE:
	jU = m.G1
	if jU == 0 {
		goto aF
	}
	gx = cz
aG:
	dl = bU
	ak = gx
aH:
	jV = m.G1
	if jV == 0 {
		goto aI
	}
	bj = bS
	bk = bi
	cA = aF
aJ:
	jW = m.G1
	if jW == 0 {
		goto aK
	}
	bV = dl
aL:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(j == 11) != 0 {
		goto aM
	}
aN:
	jZ = m.G1
	if jZ == 0 {
		goto aO
	}
	fB = bj
	fC = bV
	gA = i
	gB = cA
aP:
	dm = fB
	dn = fC
	gC = gA
	d7 = gB
aQ:
	j2 = m.G1
	if j2 == 0 {
		goto aR
	}
	fD = dm
	bl = dn
	do = bk
	d8 = ak
	cC = gC
	cD = d7
aS:
	j3 = m.G1
	if j3 != 0 {
		goto aT
	}
	bm = e + 48
aU:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(j == 12) != 0 {
		goto aV
	}
aW:
	j6 = m.G1
	if j6 == 0 {
		goto aX
	}
	dp = do
	d9 = d8
	ea = Y
aY:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(j == 13) != 0 {
		goto aZ
	}
	gD = cC
a0:
	j9 = m.G1
	if j9 != 0 {
		goto a1
	}
	gE = 0
a2:
	bW = bm
	Q = bl
	P = dp
	N = d9
	al = gD
	A = gE
	am = ea
a3:
	ka = m.G1
	if ka == 0 {
		goto a4
	}
	bX = bW
a5:
	kb = m.G1
	if bX != 0 {
		goto a6
	}
	fE = 1
a7:
	if fE != 0 {
		goto a8
	}
a9:
	ke = m.G1
	if ke == 0 {
		goto ba
	}
	bY = bX
	k = g
bb:
	kf = m.G1
	if kf == 0 {
		goto bc
	}
	dr = bY
	eb = al
	ec = am
bd:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(j == 15) != 0 {
		goto be
	}
bf:
	k8 = m.G1
	if k8 == 0 {
		goto bg
	}
	fP = dr
	a1 = eb
	Z = ec
bh:
	k9 = m.G1
	if k9 == 0 {
		goto bi
	}
	fR = fP
	gK = N
bj:
	fS = fR
	aG = gK
	E = a1
	O = Z
bk:
	lb = m.G1
	if lb == 0 {
		goto bl
	}
	dy = fS
bm:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(j == 16) != 0 {
		goto bn
	}
bo:
	le = m.G1
	if le == 0 {
		goto bp
	}
	gq = dy
	gr = h
	dE = f
	dF = Q
	dG = P
	cG = aG
	dH = d
	ed = E
	ee = A
	ef = O
	eg = k
bq:
	lz = m.G1
	if lz == 0 {
		goto br
	}
	cb = gq
	cc = gr
bs:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(j == 17) != 0 {
		goto bt
	}
bu:
	lD = m.G1
	if lD == 0 {
		goto bv
	}
	gs = cb
	dI = cc
	dJ = dE
	dK = dF
	dL = dG
	eh = cG
	dM = dH
	ei = ed
	ej = ee
	ek = ef
	el = eg
bw:
	lE = m.G1
	if lE == 0 {
		goto bx
	}
	cd = gs
by:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(j == 18) != 0 {
		goto bz
	}
bA:
	lI = m.G1
	if lI == 0 {
		goto bB
	}
	gt = cd
	dN = dI
	dO = dJ
	dP = dK
	dQ = dL
	em = eh
	dR = dM
	en = ei
	eo = ej
	cH = ek
	ep = el
bC:
	lJ = m.G1
	if lJ == 0 {
		goto bD
	}
	ce = gt
bE:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(j == 19) != 0 {
		goto bF
	}
bG:
	lN = m.G1
	if lN == 0 {
		goto bH
	}
	gu = ce
	gv = dN
	dS = dO
	dT = dP
	dU = dQ
	eq = em
	dV = dR
	cI = en
	er = eo
	cJ = cH
	es = ep
bI:
	lO = m.G1
	if lO == 0 {
		goto bJ
	}
	cf = gu
	cg = gv
bK:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(j == 20) != 0 {
		goto bL
	}
bM:
	lS = m.G1
	if lS == 0 {
		goto bN
	}
	bw = cf
	ch = cg
	ci = dS
	cj = dT
	ck = dU
	cK = eq
	cl = dV
	cL = cI
	cM = er
	cN = cJ
	cO = es
i:
	lT = m.G1
	if lT == 0 {
		goto bO
	}
	bx = bw
	cm = ch
	cn = ci
	co = cj
	cp = ck
	cP = cK
	cq = cl
	cQ = cL
	cR = cM
	cS = cN
	cT = cO
j:
	lV = m.G1
	if lV == 0 {
		goto bP
	}
	cr = bx
	cs = cm
	dW = c
	dX = cn
	dY = co
	dZ = cp
	et = cP
	d0 = cq
	eu = cQ
	ev = cR
	ew = cS
	ex = cT
k:
	lX = m.G1
	if lX != 0 {
		goto bQ
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	gw = lY ^ cs
bR:
	ct = cr
	d1 = dW
	d2 = dX
	d3 = dY
	d4 = dZ
	ey = et
	d5 = d0
	ez = eu
	eA = ev
	eB = ew
	eC = ex
	cu = gw
l:
	lZ = m.G1
	if lZ == 0 {
		goto bS
	}
bT:
	ad = ct
	ae = cu
	af = d1
	ag = d2
	ah = d3
	ai = d4
	an = ey
	aj = d5
	ao = ez
	ap = eA
	aq = eB
	ar = eC
b:
	l4 = m.G1
	if l4 == 0 {
		goto bU
	}
	ay = ad
	az = ae
	aA = af
	aB = ag
	aC = ah
	aD = ai
	aH = an
	aE = aj
	aI = ao
	aJ = ap
	aK = aq
	aL = ar
c:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(j == 21) != 0 {
		goto bV
	}
bW:
	l7 = m.G1
	if l7 == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 76
	gQ = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(I)))
	gS = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(I)+16))
	gV = *(*int32)(unsafe.Add(a, uint32(I)+20))
	gW = *(*int32)(unsafe.Add(a, uint32(I)+24))
	mh = *(*int64)(unsafe.Add(a, uint32(I)+28))
	gX = *(*int32)(unsafe.Add(a, uint32(I)+36))
	gY = *(*int32)(unsafe.Add(a, uint32(I)+40))
	mi = *(*int64)(unsafe.Add(a, uint32(I)+44))
	mj = *(*int64)(unsafe.Add(a, uint32(I)+52))
	mk = *(*int64)(unsafe.Add(a, uint32(I)+60))
	ml = *(*int64)(unsafe.Add(a, uint32(I)+68))
	gZ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aa = gR
	V = gZ
	B = gS
	c = gT
	eD = gU
	cU = gV
	eE = gW
	a2 = gX
	F = mh
	cV = gY
	i = mi
	G = mj
	H = mk
	g = ml
	goto u
a:
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = t
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc + 4
	md = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(J))) = l
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(J)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(J)+44)) = v
	*(*int64)(unsafe.Add(a, uint32(J)+52)) = w
	*(*int64)(unsafe.Add(a, uint32(J)+60)) = x
	*(*int64)(unsafe.Add(a, uint32(J)+68)) = y
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg + 76
	m.StepsLeft = b
	return 0
v:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 4
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	j = g6
	goto w
x:
	g8 = m.G0
	eF = g8 - 80
	m.G0 = eF
	bz = base.B2i32(aa <= 0)
	e = eF
	goto y
z:
	if bz != 0 {
		aQ = aa
		ba = V
		bb = bz
		bc = cU
		bd = a2
		be = cV
		goto e
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aa<<2+V-4)))
	hb = m.G0
	eG = 16
	cW = hb - eG
	m.G0 = cW
	m.StepsLeft = b - 1
	eH = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cW)+12)) = eH
	hc = *(*int32)(unsafe.Add(a, uint32(eH+8)))
	m.StepsLeft = b - 1
	hd = Fn10792(m, hc)
	a = m.M
	b = m.StepsLeft
	m.G0 = cW + eG
	a3 = ha
	a4 = 2
	bA = hd
	goto A
B:
	C = aa
	as = 2
	goto g
C:
	cX = 0
	hg = m.G1
	if hg == 2 {
		goto bY
	}
	aN = a3
	eK = cX
bZ:
	hn = m.G1
	if hn == 2 {
		goto b0
	}
	cY = cX
b1:
	hu = m.G1
	if hu == 0 {
		goto b2
	}
	bB = eK
	eM = cX
b3:
	hv = m.G1
	if hv == 0 {
		goto b4
	}
	bC = bB
b5:
	hw = m.G1
	eN = 0
	if base.B2i32(hw == eN)|base.B2i32(cY == eN) != 0 {
		goto b6
	}
	cZ = aN
b7:
	hz = m.G1
	if hz == 0 {
		goto b8
	}
	a5 = cZ
	eO = bC
b9:
	hA = m.G1
	if hA == 0 {
		goto ca
	}
	c0 = eO
cb:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(cY == 1) != 0 {
		goto cc
	}
	eQ = a5
cd:
	hF = m.G1
	if hF == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	hP = m.G1
	if hP == 1 {
		l = aa
		n = V
		o = c
		p = a3
		q = a4
		r = a2
		u = F
		s = bA
		v = i
		w = G
		x = H
		y = g
		t = 0
		goto a
	}
	bD = c1
	goto D
bY:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 8
	hk = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(eJ)))
	hm = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	aN = hl
	eK = hm
	goto bZ
m:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = eT
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eR
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = eS
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 8
	c1 = 0
	goto f
b0:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	cY = ht
	goto b1
b2:
	eL = *(*int32)(unsafe.Add(a, uint32(aN)))
	bB = eL
	eM = eL & 32768
	goto b3
b4:
	if eM != 0 {
		a5 = aN
		eO = bB
		goto b9
	}
	bC = int32(uint32(bB)>>16) & 15
	goto b5
b6:
	m.StepsLeft = b - 1
	hx = Fn5968(m, aN, bC)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		eR = aN
		eS = bC
		eT = 0
		goto m
	}
	cZ = hx
	goto b7
b8:
	c1 = cZ
	goto f
ca:
	hB = *(*int32)(unsafe.Add(a, uint32(a5+28)))
	c0 = hB
	goto cb
cc:
	m.StepsLeft = b - 1
	hD = Fn5968(m, a5, c0)
	a = m.M
	b = m.StepsLeft
	eP = 1
	hE = m.G1
	if hE == eP {
		eR = a5
		eS = c0
		eT = eP
		goto m
	}
	eQ = hD
	goto cd
ce:
	c1 = eQ
	goto f
E:
	eV = aa - 1
	if eV != 0 {
		C = eV
		as = bD
		goto g
	}
	aQ = 0
	ba = V
	bb = a3
	bc = a4
	bd = a2
	be = bD
	goto e
F:
	eW = base.B2i32(uint32(C) < 2)
	if uint32(C) < 2 {
		goto cf
	}
	hS = *(*int32)(unsafe.Add(a, uint32(V+4)))
	c2 = hS
	c3 = 2
cg:
	hT = base.B2i32(c3 != C)
	if c3 != C {
		aQ = C
		ba = V
		bb = hT
		bc = c2
		bd = eW
		be = as
		goto e
	}
	hU = *(*int32)(unsafe.Add(a, _consts[45]))
	hV = *(*int32)(unsafe.Add(a, uint32(V)))
	K = hV
	a6 = hU
	L = c2
	bE = eW
	goto G
cf:
	c2 = a4
	c3 = 1
	goto cg
H:
	eX = hW
	goto I
J:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(j == 1) != 0 {
		goto ch
	}
	c4 = a6
ci:
	h0 = m.G1
	if h0 == 0 {
		goto cj
	}
ck:
	eZ = c4
	goto K
ch:
	m.StepsLeft = b - 1
	hY = Fn9958(m, 25174782, 9)
	a = m.M
	b = m.StepsLeft
	eY = 1
	hZ = m.G1
	if hZ == eY {
		l = C
		n = K
		o = c
		p = a6
		q = L
		r = bE
		u = F
		s = as
		v = i
		w = G
		x = H
		y = g
		t = eY
		goto a
	}
	c4 = hY
	goto ci
cj:
	*(*int32)(unsafe.Add(a, _consts[45])) = c4
	goto ck
L:
	bF = eZ
	goto M
N:
	e0 = 1
	m.StepsLeft = b - 1
	h3 = Fn4464(m, as, 28508004, 0, e0, bF)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == e0 {
		l = C
		n = K
		o = c
		p = bF
		q = L
		r = bE
		u = F
		s = as
		v = i
		w = G
		x = H
		y = g
		t = 2
		goto a
	}
	e1 = h3
	goto O
P:
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	a7 = e2
	a8 = base.B2i32(e2 == 10)
	bG = 1
	goto Q
R:
	e3 = h6
	goto S
T:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(j == 3) != 0 {
		goto cl
	}
	c9 = a7
cm:
	iL = m.G1
	if iL != 0 {
		goto cn
	}
	fg = base.B2i32(c9 != 0)
co:
	fh = c9
	S = fg
	goto U
cl:
	c5 = 0
	h8 = m.G1
	if h8 == 2 {
		goto cp
	}
	aO = a7
	bI = 25174782
	e4 = c5
	e5 = c5
cq:
	ii = m.G1
	if ii == 2 {
		goto cr
	}
	c6 = c5
cs:
	ip = m.G1
	if ip == 0 {
		goto ct
	}
	a9 = e4
	at = e5
cu:
	ir = m.G1
	if ir == 0 {
		goto cv
	}
	is = m.G1
	e7 = 0
	if base.B2i32(is == e7)|base.B2i32(c6 == e7) != 0 {
		goto cw
	}
cx:
	iu = m.G1
	if iu != 0 {
		goto cy
	}
	e8 = base.B2i32(aO != 2)
cz:
	bJ = e8
n:
	iv = m.G1
	if iv == 0 {
		goto cA
	}
	e9 = bJ
cB:
	iw = m.G1
	if iw == 0 {
		goto cC
	}
	c7 = aO
	c8 = bI
cD:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(c6 == 1) != 0 {
		goto cE
	}
cF:
	iA = m.G1
	if iA == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iK = m.G1
	if iK == 1 {
		l = C
		n = K
		o = c
		p = a7
		q = L
		r = a8
		u = F
		s = bG
		v = i
		w = G
		x = H
		y = g
		t = 3
		goto a
	}
	c9 = ff
	goto cm
cp:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 16
	ic = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(bH)))
	ie = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aO = id
	bI = ie
	e4 = ih
	e5 = ig
	goto cq
p:
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = fe
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 4
	iG = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = fb
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = fc
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = fd
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 16
	ff = 0
	goto o
cr:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	c6 = io
	goto cs
ct:
	iq = m.G0
	e6 = iq - 32
	m.G0 = e6
	a9 = 1
	at = e6
	goto cu
cv:
	switch aO {
	case 0:
		goto cH
	default:
	case 6:
		bJ = a9
		goto n
	}
	e9 = a9
	goto cB
cH:
	bJ = 0
	goto n
cw:
	m.StepsLeft = b - 1
	Fn5066(m, 27758720, at)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		fb = aO
		fc = bI
		fd = a9
		fe = 0
		goto p
	}
	goto cx
cy:
	e8 = a9
	goto cz
cA:
	m.G0 = at + 32
	ff = bJ
	goto o
cC:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = bI
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = aO
	ix = *(*int32)(unsafe.Add(a, _consts[27]))
	c7 = ix
	c8 = at + 16
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn5048(m, c7, 27758720, c8)
	a = m.M
	b = m.StepsLeft
	fa = 1
	iz = m.G1
	if iz == fa {
		fb = c7
		fc = c8
		fd = e9
		fe = fa
		goto p
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	fg = bG
	goto co
V:
	iN = *(*int32)(unsafe.Add(a, _consts[46]))
	bL = iN
	goto W
X:
	m.StepsLeft = b - 1
	iP = Fn7610(m, K, bL)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		l = C
		n = K
		o = c
		p = bL
		q = L
		r = a8
		u = F
		s = S
		v = i
		w = G
		x = H
		y = g
		t = 4
		goto a
	}
	T = iP
	goto Y
Z:
	da = base.B2i32(C != 1)
	if C != 1 {
		aT = C
		h = K
		f = T
		bg = L
		dk = da
		a0 = F
		d = S
		aF = G
		Y = H
		goto h
	}
	if T != 0 {
		aT = C
		h = K
		f = T
		bg = L
		dk = da
		a0 = F
		d = S
		aF = G
		Y = H
		goto h
	}
	aP = e + 48
	au = da
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn9822(m, aP, K, 10)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		l = aP
		n = K
		o = c
		p = T
		q = L
		r = au
		u = F
		s = S
		v = i
		w = G
		x = H
		y = g
		t = 5
		goto a
	}
	goto ac
ad:
	if B == 0 {
		ay = aP
		az = K
		aA = c
		aB = T
		aC = L
		aD = au
		aH = F
		aE = S
		aI = i
		aJ = G
		aK = H
		aL = g
		goto c
	}
	if B&3 != 0 {
		ay = aP
		az = K
		aA = c
		aB = T
		aC = L
		aD = au
		aH = F
		aE = S
		aI = i
		aJ = G
		aK = H
		aL = g
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	fi = base.B2i32(bM&2048 == 0)
	if bM&2048 == 0 {
		dh = bM
		bf = fi
		aR = T
		ab = L
		ac = au
		U = S
		goto ah
	}
	ay = bM
	az = fi
	aA = c
	aB = T
	aC = L
	aD = au
	aH = F
	aE = S
	aI = i
	aJ = G
	aK = H
	aL = g
	goto c
ae:
	fj = 2
	iW = m.G1
	if iW == fj {
		goto cI
	}
	bN = aQ
	dc = 1
	dd = fj
cJ:
	i4 = m.G1
	if i4 == 2 {
		goto cK
	}
	de = 0
cL:
	jb = m.G1
	fk = 0
	if base.B2i32(jb == fk)|base.B2i32(de == fk) != 0 {
		goto cM
	}
	df = bN
cN:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(de == 1) != 0 {
		goto cO
	}
cP:
	jg = m.G1
	if jg == 0 {
		goto cQ
	}
cR:
	jq = m.G1
	if jq == 1 {
		l = aQ
		n = ba
		o = c
		p = bb
		q = bc
		r = bd
		u = F
		s = be
		v = i
		w = G
		x = H
		y = g
		t = 6
		goto a
	}
	goto af
cI:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 12
	i0 = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(i0)))
	i1 = *(*int32)(unsafe.Add(a, uint32(db)))
	i2 = *(*int32)(unsafe.Add(a, uint32(db)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(db)+8))
	bN = i1
	dc = i2
	dd = i3
	goto cJ
q:
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = fn
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 4
	jm = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = fm
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = dd
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 12
	goto cR
cK:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	de = ja
	goto cL
cM:
	m.StepsLeft = b - 1
	jc = Fn10812(m, bN, dc, dd)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		fm = bN
		fn = 0
		goto q
	}
	df = jc
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn5222(m, df)
	a = m.M
	b = m.StepsLeft
	fl = 1
	jf = m.G1
	if jf == fl {
		fm = df
		fn = fl
		goto q
	}
	goto cP
cQ:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bO = dh
	goto aj
ak:
	fo = js
	goto al
am:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(j == 7) != 0 {
		goto cS
	}
cT:
	goto an
cS:
	m.StepsLeft = b - 1
	Fn9529(m, B)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		l = bO
		n = bf
		o = c
		p = aR
		q = ab
		r = ac
		u = F
		s = U
		v = i
		w = G
		x = H
		y = g
		t = 7
		goto a
	}
	goto cT
ao:
	d6 = *(*int64)(unsafe.Add(a, uint32(e)+48))
	cv = int64(uint64(d6) >> 3)
	cw = int64(*(*int32)(unsafe.Add(a, uint32(B+12))))
	fp = base.B2i32(uint64(cw) <= uint64(cv))
	if uint64(cw) <= uint64(cv) {
		gq = fp
		gr = bf
		dE = aR
		dF = ab
		dG = ac
		cG = d6
		dH = U
		ed = i
		ee = cw
		ef = cv
		eg = g
		goto bq
	}
	di = fp
	aX = d6
	aY = cw
	aZ = cv
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn9529(m, B)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		l = di
		n = bf
		o = c
		p = aR
		q = ab
		r = ac
		u = aX
		s = U
		v = i
		w = aY
		x = aZ
		y = g
		t = 8
		goto a
	}
	goto ar
as:
	fq = B + 16
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+60)))
	if jA == 1 {
		goto cU
	}
	if U != 0 {
		goto cV
	}
	cx = aX ^ 7
cW:
	ft = base.I32_wrap_i64(cx)
	bP = aR
	cy = cx
	fu = base.I32_wrap_i64(int64(uint64(cx) >> 3))
cX:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if jC&32 != 0 {
		goto cY
	}
	fv = fq
cZ:
	W = fu + fv
	fw = 1
	aS = fw << (uint(ft&7) % 32)
	switch c - fw {
	case 0:
		goto c0
	case 1:
		goto c1
	default:
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	jF = int32(int64(jE) | int64(aS))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(jF)
	ad = W
	ae = aS
	af = c
	ag = bP
	ah = ab
	ai = ac
	an = cy
	aj = U
	ao = i
	ap = aY
	aq = aZ
	ar = g
	goto b
cU:
	fr = *(*int32)(unsafe.Add(a, uint32(e)+56))
	fs = fr ^ 7
	if U != 0 {
		goto c2
	}
	dj = fs
c3:
	jB = base.I32_div_s(dj, int32(8))
	ft = dj
	bP = fs
	cy = aX
	fu = jB
	goto cX
c2:
	dj = fr
	goto c3
cV:
	cx = aX
	goto cW
cY:
	jD = *(*int32)(unsafe.Add(a, uint32(fq)))
	fv = jD
	goto cZ
c1:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	jJ = int32(int64(jI) ^ int64(aS))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(jJ)
	ad = W
	ae = aS
	af = c
	ag = bP
	ah = ab
	ai = ac
	an = cy
	aj = U
	ao = i
	ap = aY
	aq = aZ
	ar = g
	goto b
c0:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	jH = jG & int32(int64(aS)^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(jH)
	ad = W
	ae = aS
	af = c
	ag = bP
	ah = ab
	ai = ac
	an = cy
	aj = U
	ao = i
	ap = aY
	aq = aZ
	ar = g
	goto b
at:
	bh = dk
	goto au
av:
	if bh != 0 {
		fD = aT
		bl = bg
		do = bh
		d8 = a0
		cC = i
		cD = aF
		goto aS
	}
	jM = base.B2i32(aT == 2)
	if aT == 2 {
		gs = jM
		dI = h
		dJ = f
		dK = bg
		dL = bh
		eh = a0
		dM = d
		ei = i
		ej = aF
		ek = Y
		el = g
		goto bw
	}
	bQ = e + 76
	bR = e + 72
	bi = e + 68
	goto aw
ax:
	m.StepsLeft = b - 1
	jO = Fn8566(m, h, bQ, bR, bi)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		l = bQ
		n = h
		o = c
		p = f
		q = bR
		r = bi
		u = a0
		s = d
		v = i
		w = aF
		x = Y
		y = g
		t = 9
		goto a
	}
	fx = jO
	goto ay
az:
	fy = *(*int32)(unsafe.Add(a, uint32(e)+76))
	bS = fy
	bT = base.B2i32(fy == 2)
	cz = 0
	goto aA
aB:
	if bT != 0 {
		dl = bT
		ak = cz
		goto aH
	}
	bU = e + 48
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn9822(m, bU, bS, h)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		l = bS
		n = h
		o = c
		p = f
		q = bU
		r = bi
		u = cz
		s = d
		v = i
		w = aF
		x = Y
		y = g
		t = 10
		goto a
	}
	goto aE
aF:
	mm = *(*int64)(unsafe.Add(a, uint32(e)+48))
	gx = mm
	goto aG
aI:
	fz = *(*int32)(unsafe.Add(a, uint32(e)+72))
	bj = fz
	bk = base.B2i32(fz == 2)
	cA = ak
	goto aJ
aK:
	if bk != 0 {
		dm = bj
		dn = dl
		gC = i
		d7 = cA
		goto aQ
	}
	bV = e + 48
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn9822(m, bV, bj, h)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		l = bj
		n = h
		o = c
		p = f
		q = bV
		r = bk
		u = ak
		s = d
		v = i
		w = cA
		x = Y
		y = g
		t = 11
		goto a
	}
	goto aN
aO:
	gy = *(*int64)(unsafe.Add(a, uint32(e)+48))
	fA = base.B2i32(gy != -1)
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	cB = gy + base.I64_extend_i32_u(fA&base.B2i32(j0 == 0))
	j1 = base.B2i32(uint64(ak) < uint64(cB))
	if uint64(ak) < uint64(cB) {
		goto c4
	}
	gz = ak
c5:
	fB = j1
	fC = fA
	gA = cB
	gB = gz
	goto aP
c4:
	gz = cB
	goto c5
aR:
	bW = dm
	Q = dn
	P = bk
	N = ak
	al = 0
	A = d7
	am = Y
	goto a3
aT:
	bm = fD
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn9822(m, bm, h, 10)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		l = bm
		n = h
		o = c
		p = f
		q = bl
		r = do
		u = d8
		s = d
		v = cC
		w = cD
		x = Y
		y = g
		t = 12
		goto a
	}
	goto aW
aX:
	mn = *(*int64)(unsafe.Add(a, uint32(e)+48))
	dp = 0
	d9 = 0
	ea = mn
	goto aY
aZ:
	m.StepsLeft = b - 1
	mo = Fn9823(m, bl)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		l = bm
		n = h
		o = c
		p = f
		q = bl
		r = dp
		u = d9
		s = d
		v = cC
		w = cD
		x = ea
		y = g
		t = 13
		goto a
	}
	gD = mo
	goto a0
a1:
	gE = cD
	goto a2
a4:
	if B == 0 {
		ay = bW
		az = h
		aA = c
		aB = f
		aC = Q
		aD = P
		aH = N
		aE = d
		aI = al
		aJ = A
		aK = am
		aL = g
		goto c
	}
	if B&3 != 0 {
		ay = bW
		az = h
		aA = c
		aB = f
		aC = Q
		aD = P
		aH = N
		aE = d
		aI = al
		aJ = A
		aK = am
		aL = g
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	if dq&2048 != 0 {
		ay = dq
		az = h
		aA = c
		aB = f
		aC = Q
		aD = P
		aH = N
		aE = d
		aI = al
		aJ = A
		aK = am
		aL = g
		goto c
	}
	bX = base.B2i32(dq&16415 != 16389)
	goto a5
a6:
	fE = kb
	goto a7
a8:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(j == 14) != 0 {
		goto c6
	}
c7:
	goto a9
c6:
	m.StepsLeft = b - 1
	Fn9529(m, B)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		l = bX
		n = h
		o = c
		p = f
		q = Q
		r = P
		u = N
		s = d
		v = al
		w = A
		x = am
		y = g
		t = 14
		goto a
	}
	goto c7
ba:
	gF = int64(*(*int32)(unsafe.Add(a, uint32(B+12))))
	if gF < 0 {
		goto c8
	}
	gG = gF << 3
c9:
	bY = base.B2i32(f == 0)
	k = gG
	goto bb
c8:
	gG = -1
	goto c9
bc:
	if bY != 0 {
		fP = bY
		a1 = al
		Z = am
		goto bh
	}
	fF = base.B2i32(uint64(k) < uint64(N))
	if fF == 0 {
		goto da
	}
	fH = fF
	gI = al
	gJ = am
db:
	dr = fH
	eb = gI
	ec = gJ
	goto bd
da:
	cE = k - N
	if P != 0 {
		goto dc
	}
	gH = A
dd:
	cF = gH - N
	fG = base.B2i32(uint64(cF) <= uint64(cE))
	if uint64(cF) <= uint64(cE) {
		fS = fG
		aG = N
		E = cF
		O = cE
		goto bk
	}
	fH = fG
	gI = cF
	gJ = cE
	goto db
dc:
	gH = k
	goto dd
be:
	bn = 0
	kh = m.G1
	if kh == 2 {
		goto de
	}
	X = h
	fI = bn
	fJ = bn
	fK = bn
	fL = bn
df:
	kr = m.G1
	if kr == 2 {
		goto dg
	}
	aU = bn
dh:
	ky = m.G1
	if ky == 0 {
		goto di
	}
	bZ = fI
	aV = fJ
	ds = fK
	dt = fL
dj:
	kA = m.G1
	fM = 0
	if base.B2i32(kA == fM)|base.B2i32(aU == fM) != 0 {
		goto dk
	}
	fN = bZ
dl:
	kD = m.G1
	if kD == 0 {
		goto dm
	}
	b0 = fN
dn:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(aU == 1) != 0 {
		goto do
	}
	du = b0
dp:
	kI = m.G1
	if kI != 0 {
		goto dq
	}
	b1 = base.B2i32(du == 0)
dr:
	kJ = m.G1
	if kJ == 0 {
		goto ds
	}
	b2 = b1
dt:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(aU == 2) != 0 {
		goto du
	}
	bq = b2
dv:
	kO = m.G1
	if kO == 0 {
		goto dw
	}
	b3 = X
dx:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(aU == 3) != 0 {
		goto dy
	}
dz:
	kS = m.G1
	if kS == 0 {
		goto dA
	}
	dv = b3
	dw = bq
r:
	kT = m.G1
	if kT == 0 {
		goto dB
	}
	dx = dv
dC:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(aU == 4) != 0 {
		goto dD
	}
dE:
	kX = m.G1
	if kX == 0 {
		goto dF
	}
dG:
	k7 = m.G1
	if k7 == 1 {
		l = dr
		n = h
		o = c
		p = f
		q = Q
		r = P
		u = N
		s = d
		v = eb
		w = A
		x = ec
		y = k
		t = 15
		goto a
	}
	goto bf
de:
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk - 20
	kl = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(kl)))
	km = *(*int32)(unsafe.Add(a, uint32(bo)))
	kn = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	ko = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	kp = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	kq = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	X = km
	fI = kq
	fJ = kn
	fK = ko
	fL = kp
	goto df
d:
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = bt
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 4
	k3 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = br
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = ds
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = dt
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 20
	goto dG
dg:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 4
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	aU = kx
	goto dh
di:
	kz = m.G0
	bp = kz - 16
	m.G0 = bp
	bZ = bp + 12
	aV = bp
	ds = bp + 8
	dt = bp + 4
	goto dj
dk:
	m.StepsLeft = b - 1
	kB = Fn8566(m, X, bZ, ds, dt)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		br = X
		bs = bZ
		bt = 0
		goto d
	}
	fN = kB
	goto dl
dm:
	kE = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	b0 = kE
	goto dn
do:
	m.StepsLeft = b - 1
	kG = Fn9862(m, b0)
	a = m.M
	b = m.StepsLeft
	fO = 1
	kH = m.G1
	if kH == fO {
		br = X
		bs = b0
		bt = fO
		goto d
	}
	du = kG
	goto dp
dq:
	b1 = du
	goto dr
ds:
	if b1 != 0 {
		dv = X
		dw = b1
		goto r
	}
	kK = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	b2 = kK
	goto dt
du:
	m.StepsLeft = b - 1
	kM = Fn9862(m, b2)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		br = X
		bs = b2
		bt = 2
		goto d
	}
	bq = kM
	goto dv
dw:
	if bq == 0 {
		dv = X
		dw = bq
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = X
	kP = *(*int32)(unsafe.Add(a, _consts[47]))
	b3 = kP
	goto dx
dy:
	m.StepsLeft = b - 1
	Fn5048(m, b3, 25249872, aV)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		br = b3
		bs = bq
		bt = 3
		goto d
	}
	goto dz
dA:
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	kU = *(*int32)(unsafe.Add(a, _consts[47]))
	dx = kU
	goto dC
dD:
	m.StepsLeft = b - 1
	Fn5048(m, dx, 25249795, 0)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		br = dx
		bs = dw
		bt = 4
		goto d
	}
	goto dE
dF:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	la = base.B2i32(uint64(k) < uint64(Z))
	if uint64(k) < uint64(Z) {
		gt = la
		dN = h
		dO = f
		dP = Q
		dQ = P
		em = N
		dR = d
		en = a1
		eo = A
		cH = Z
		ep = k
		goto bC
	}
	fQ = base.B2i32(uint64(k-Z) < uint64(a1))
	if uint64(k-Z) < uint64(a1) {
		gu = fQ
		gv = h
		dS = f
		dT = Q
		dU = P
		eq = N
		dV = d
		cI = a1
		er = A
		cJ = Z
		es = k
		goto bI
	}
	fR = fQ
	gK = Z
	goto bj
bl:
	fT = base.B2i32(E == 0)
	if E == 0 {
		ad = fT
		ae = h
		af = c
		ag = f
		ah = Q
		ai = P
		an = aG
		aj = d
		ao = E
		ap = A
		aq = O
		ar = k
		goto b
	}
	dy = fT
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn9529(m, B)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		l = dy
		n = h
		o = c
		p = f
		q = Q
		r = P
		u = aG
		s = d
		v = E
		w = A
		x = O
		y = k
		t = 16
		goto a
	}
	goto bo
bp:
	fU = B + 16
	b4 = base.I32_wrap_i64(aG) & 7
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if lf&32 != 0 {
		goto dH
	}
	D = fU
dI:
	gL = 3
	bv = base.I32_wrap_i64(int64(uint64(aG) >> (uint(gL) % 64)))
	z = bv + D
	R = aG + E - 1
	aW = base.I32_wrap_i64(R) & 7
	av = base.I32_wrap_i64(int64(uint64(R) >> (uint(gL) % 64)))
	if av == bv {
		goto dJ
	}
	fX = 255
	if d != 0 {
		goto dK
	}
	b5 = int32(uint32(fX) >> (uint(b4) % 32))
dL:
	switch c - 1 {
	case 0:
		goto dM
	case 1:
		goto dN
	default:
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	dz = ln | b5
s:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(dz)
	ax = av + (bv ^ -1)
	if 0 < ax {
		goto dO
	}
	gn = 255
	gp = aW ^ 7
	if d != 0 {
		goto dP
	}
	ca = gn << (uint(gp) % 32)
dQ:
	dD = D + av
	switch c - 1 {
	case 0:
		bw = dD
		ch = ca
		ci = f
		cj = z
		ck = D
		cK = R
		cl = d
		cL = E
		cM = A
		cN = O
		cO = k
		goto i
	case 1:
		cr = dD
		cs = ca
		dW = c
		dX = f
		dY = z
		dZ = D
		et = R
		d0 = d
		eu = E
		ev = A
		ew = O
		ex = k
		goto k
	default:
		bx = dD
		cm = ca
		cn = f
		co = z
		cp = D
		cP = R
		cq = d
		cQ = E
		cR = A
		cS = O
		cT = k
		goto j
	}
dH:
	lg = *(*int32)(unsafe.Add(a, uint32(fU)))
	D = lg
	goto dI
dJ:
	if d != 0 {
		goto dR
	}
	fW = 255
	aw = fW << (uint(aW^7) % 32) & int32(uint32(fW)>>(uint(b4)%32))
dS:
	switch c - 1 {
	case 0:
		goto dT
	case 1:
		goto dU
	default:
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	li = lh | aw
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(li)
	ad = aw
	ae = h
	af = c
	ag = f
	ah = z
	ai = D
	an = R
	aj = d
	ao = E
	ap = A
	aq = O
	ar = k
	goto b
dR:
	fV = 255
	aw = fV << (uint(b4) % 32) & int32(uint32(fV)>>(uint(aW^7)%32))
	goto dS
dU:
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	lm = ll ^ aw
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(lm)
	ad = aw
	ae = h
	af = c
	ag = f
	ah = z
	ai = D
	an = R
	aj = d
	ao = E
	ap = A
	aq = O
	ar = k
	goto b
dT:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	lk = lj & (aw ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(lk)
	ad = aw
	ae = h
	af = c
	ag = f
	ah = z
	ai = D
	an = R
	aj = d
	ao = E
	ap = A
	aq = O
	ar = k
	goto b
dK:
	b5 = fX << (uint(b4) % 32)
	goto dL
dN:
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	dz = lp ^ b5
	goto s
dM:
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	dz = lo & (b5 ^ -1)
	goto s
dO:
	fY = 1
	fZ = z + fY
	switch c - fY {
	case 0:
		goto dV
	case 1:
		goto dW
	default:
	}
	if ax != 0 {
		goto dX
	}
dY:
	gh = 255
	gi = aW ^ 7
	if d != 0 {
		goto dZ
	}
	gj = gh << (uint(gi) % 32)
d0:
	bx = D + av
	cm = gj
	cn = f
	co = z
	cp = D
	cP = R
	cq = d
	cQ = E
	cR = A
	cS = O
	cT = k
	goto j
dV:
	if ax != 0 {
		goto d1
	}
d2:
	gk = 255
	gl = aW ^ 7
	if d != 0 {
		goto d3
	}
	gm = gk << (uint(gl) % 32)
d4:
	bw = D + av
	ch = gm
	ci = f
	cj = z
	ck = D
	cK = R
	cl = d
	cL = E
	cM = A
	cN = O
	cO = k
	goto i
dW:
	f0 = 3
	f1 = ax & f0
	f2 = 0
	if uint32(f0) <= uint32(av-bv-2) {
		goto d5
	}
	f8 = c
	dC = f2
d6:
	b9 = D + (dC + bv) + 1
	f9 = f1
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	ly = lx ^ -1
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(ly)
	ga = 1
	gb = f9 - ga
	if gb != 0 {
		b9 = b9 + ga
		f9 = gb
		goto d7
	}
	gc = f8
	gd = dC
d8:
	ge = 255
	gf = aW ^ 7
	if d != 0 {
		goto d9
	}
	gg = ge << (uint(gf) % 32)
ea:
	cr = D + av
	cs = gg
	dW = gc
	dX = gd
	dY = z
	dZ = D
	et = R
	d0 = d
	eu = E
	ev = A
	ew = O
	ex = k
	goto k
d5:
	dA = f2
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = dA + z
	f3 = b6 + 1
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	b7 = -1
	lr = lq ^ b7
	*(*uint8)(unsafe.Add(a, uint32(f3))) = uint8(lr)
	f4 = b6 + 2
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(f4))))
	lt = ls ^ b7
	*(*uint8)(unsafe.Add(a, uint32(f4))) = uint8(lt)
	f5 = b6 + 3
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	lv = lu ^ b7
	*(*uint8)(unsafe.Add(a, uint32(f5))) = uint8(lv)
	f6 = 4
	f7 = b6 + f6
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(f7))))
	dB = lw ^ b7
	*(*uint8)(unsafe.Add(a, uint32(f7))) = uint8(dB)
	b8 = dA + f6
	if ax&2147483644 != b8 {
		dA = b8
		goto eb
	}
	if f1 == 0 {
		gc = dB
		gd = b8
		goto d8
	}
	f8 = dB
	dC = b8
	goto d6
d9:
	gg = int32(uint32(ge) >> (uint(gf) % 32))
	goto ea
dX:
	base.MemoryFill(m, fZ, int32(255), ax)
	goto dY
dZ:
	gj = int32(uint32(gh) >> (uint(gi) % 32))
	goto d0
d1:
	base.MemoryFill(m, fZ, int32(0), ax)
	goto d2
d3:
	gm = int32(uint32(gk) >> (uint(gl) % 32))
	goto d4
dP:
	ca = int32(uint32(gn) >> (uint(gp) % 32))
	goto dQ
br:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cG
	lA = *(*int32)(unsafe.Add(a, _consts[47]))
	cb = lA
	cc = e + 32
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn5048(m, cb, 25249697, cc)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		l = cb
		n = cc
		o = c
		p = dE
		q = dF
		r = dG
		u = cG
		s = dH
		v = ed
		w = ee
		x = ef
		y = eg
		t = 17
		goto a
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	lF = *(*int32)(unsafe.Add(a, _consts[27]))
	cd = lF
	goto by
bz:
	m.StepsLeft = b - 1
	Fn5048(m, cd, 25274458, 0)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		l = cd
		n = dI
		o = c
		p = dJ
		q = dK
		r = dL
		u = eh
		s = dM
		v = ei
		w = ej
		x = ek
		y = el
		t = 18
		goto a
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	*(*int64)(unsafe.Add(a, uint32(e))) = cH
	lK = *(*int32)(unsafe.Add(a, _consts[47]))
	ce = lK
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn5048(m, ce, 25249697, e)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		l = ce
		n = dN
		o = c
		p = dO
		q = dP
		r = dQ
		u = em
		s = dR
		v = en
		w = eo
		x = cH
		y = ep
		t = 19
		goto a
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cJ
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cI
	lP = *(*int32)(unsafe.Add(a, _consts[47]))
	cf = lP
	cg = e + 16
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn5048(m, cf, 25249727, cg)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == 1 {
		l = cf
		n = cg
		o = c
		p = dS
		q = dT
		r = dU
		u = eq
		s = dV
		v = cI
		w = er
		x = cJ
		y = es
		t = 20
		goto a
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	ct = bw
	d1 = c
	d2 = ci
	d3 = cj
	d4 = ck
	ey = cK
	d5 = cl
	ez = cL
	eA = cM
	eB = cN
	eC = cO
	cu = lU & (ch ^ -1)
	goto l
bP:
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	ct = bx
	d1 = c
	d2 = cn
	d3 = co
	d4 = cp
	ey = cP
	d5 = cq
	ez = cQ
	eA = cR
	eB = cS
	eC = cT
	cu = lW | cm
	goto l
bQ:
	gw = cs
	goto bR
bS:
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(cu)
	goto bT
bU:
	m.G0 = e + 80
	m.StepsLeft = b
	return B
bV:
	m.StepsLeft = b - 1
	Fn5192(m, B)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		l = ay
		n = az
		o = aA
		p = aB
		q = aC
		r = aD
		u = aH
		s = aE
		v = aI
		w = aJ
		x = aK
		y = aL
		t = 21
		goto a
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10409(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, iP, iQ, iR, iS, iT, E, iU, iV, iW, iX, iY, iZ, i0, i1, i2 int32
	var i3, i4, i5, d, y, w, fT, fU, d1, fV, d2, d3, br, fW, d4, i6 int32
	var i7, i8, i9, ja, jb, jc, f, jd, je, fX, d5, fY, fZ, jf, d6, jg int32
	var f0, f1, bs, d7, d8, L, d9, jh, ji, f2, jj, jk, jl, jm, jn, jo int32
	var f3, f4, jp, aN, ea, jq, eb, aO, jr, ec, aP, js, ed, aQ, jt, ee int32
	var aR, ju, ef, bt, eg, jv, f5, f6, f7, f8, f9, ga, gb, gc, eh, bu int32
	var V, B, u, c, e, x, aS, ab, jw, gd, ge, gf, ei, jx, gg, bv int32
	var jy, jz, jA, jB, jC, am, jD, jE, jF, jG, jH, jI, ej, an, bw, gh int32
	var bx, by, jJ, jK, jL, jM, jN, jO, jP, aT, jQ, jR, bz, bA, ac, jS int32
	var gi, jT, jU, gj, jV, jW, bB, jX, gk, jY, jZ, ek, gl, j0, j1, gm int32
	var gn, j2, bC, bD, bE, j3, j4, j5, aU, j6, el, j7, j8, bF, j9, ka int32
	var kb, bG, kc, gp, bH, bI, bJ, bK, bL, kd, ke, kf, kg, kh, ki, ao int32
	var kj, kk, kl, gq, km, em, kn, aV, ko, kp, gr, kq, gs, en, kr, aW int32
	var bM, ks, gt, kt, ku, kv, eo, kw, gu, gv, gw, gx, ep, kx, eq, ky int32
	var gy, ad, er, N, ap, kz, bN, kA, gz, gA, gB, es, kB, bO, kC, kD int32
	var kE, kF, kG, aq, kH, kI, kJ, kK, kL, kM, et, ar, bP, gC, bQ, bR int32
	var kN, kO, kP, kQ, kR, kS, kT, aX, kU, kV, bS, bT, ae, kW, gD, kX int32
	var kY, gE, kZ, k0, bU, k1, gF, k2, k3, eu, gG, k4, k5, gH, gI, k6 int32
	var bV, bW, bX, k7, k8, k9, aY, la, ev, lb, lc, bY, ld, le, lf, bZ int32
	var lg, gJ, b0, b1, b2, b3, b4, lh, li, lj, lk, ll, lm, as, ln, lo int32
	var lp, gK, lq, gL, b5, W, lr, aZ, ls, lt, lu, lv, gM, a0, lw, lx int32
	var gN, gO, ew, ex, v, ly, gP, ey, lz, lA, lB, gQ, b6, at, au, lC int32
	var b7, lD, gR, gS, gT, ez, lE, b8, lF, lG, lH, lI, lJ, av, lK, lL int32
	var lM, lN, lO, lP, eA, aw, b9, gU, ca, cb, lQ, lR, lS, lT, lU, lV int32
	var lW, a1, lX, lY, cc, cd, af, lZ, gV, l3, l4, gW, l5, l6, ce, l7 int32
	var gX, l8, l9, eB, gY, ma, mb, gZ, g0, mc, cf, cg, ch, md, me, mf int32
	var a2, mg, eC, mh, mi, ci, mj, mk, ml, cj, mm, g1, ck, cl, cm, cn int32
	var co, mn, mo, mp, mq, mr, ms, ax, mt, mu, mv, g2, mw, g3, cp, Q int32
	var mx, cq, my, mz, mA, mB, g4, ay, mC, g5, g6, g7, g8, eD, A, g9 int32
	var mD, eE, mE, ha, X, a3, z, mF, cr, mG, hb, hc, hd, eF, mH, cs int32
	var mI, mJ, mK, mL, mM, az, mN, mO, mP, mQ, mR, mS, eG, aA, ct, he int32
	var cu, cv, mT, mU, mV, mW, mX, mY, mZ, a4, m0, m1, cw, cx, ag, m2 int32
	var hf, m3, m4, hg, m5, m6, cy, m7, hh, m8, m9, eH, hi, na, nb, hj int32
	var hk, nc, cz, cA, cB, nd, ne, nf, a5, ng, eI, nh, ni, cC, nj, nk int32
	var nl, cD, nm, hl, cE, cF, cG, cH, cI, nn, no, np, nq, nr, ns, aB int32
	var nt, nu, nv, hm, nw, hn, cJ, R, nx, a6, ny, nz, nA, nB, ho, a7 int32
	var nC, nD, hp, hq, C, D, F, nE, cK, nF, nG, eJ, aC, nH, cL, nI int32
	var hr, hs, ht, eK, nJ, cM, nK, nL, nM, nN, nO, aD, nP, nQ, nR, nS int32
	var nT, nU, eL, aE, cN, hu, cO, cP, nV, nW, nX, nY, nZ, n0, n1, a8 int32
	var n2, n3, cQ, cR, ah, n4, hv, n5, n6, hw, n7, n8, cS, n9, hx, oa int32
	var ob, eM, hy, oc, od, hz, hA, oe, cT, cU, cV, of, og, oh, a9, oi int32
	var eN, oj, ok, cW, ol, om, on, cX, oo, hB, cY, cZ, c0, c1, c2, op int32
	var oq, or, os, ot, ou, aF, ov, ow, ox, hC, oy, hD, c3, S, oz, c4 int32
	var oA, oB, oC, oD, hE, ba, oE, hF, hG, eO, hH, T, oF, eP, oG, oH int32
	var c5, c6, oI, hI, hJ, hK, eQ, oJ, c7, oK, oL, oM, oN, oO, aG, oP int32
	var oQ, oR, oS, oT, oU, eR, aH, c8, hL, c9, da, oV, oW, oX, oY, oZ int32
	var o0, o1, bb, o2, o3, db, dc, ai, o4, hM, o5, o6, hN, o7, o8, dd int32
	var o9, hO, pa, pb, eS, hP, pc, pd, hQ, hR, pe, de, df, dg, pf, pg int32
	var ph, bc, pi, eT, pj, pk, dh, pl, pm, pn, di, po, hS, dj, dk, dl int32
	var dm, dn, pp, pq, pr, ps, pt, pu, aI, pv, pw, px, hT, py, hU, bd int32
	var I, pz, pA, pB, be, pC, aJ, pD, hV, hW, eU, pE, hX, pF, pG, pH int32
	var pI, pJ, eV, pK, hY, pL, pM, pN, pO, pP, pQ, pR, hZ, pS, h0, pT int32
	var do, pU, h1, h2, pV, pW, U, pX, h3, h4, h5, pY, h6, pZ, p0, p1 int32
	var p2, p3, p4, p5, eW, p6, p7, p8, eX, p9, eY, qa, O, qb, dp, qc int32
	var h7, h8, h9, dq, qd, qe, qf, eZ, qg, aK, bf, qh, qi, ia, qj, qk int32
	var ib, Y, dr, ql, ds, qm, e0, ic, dt, du, id, ie, ig, ih, ii, e1 int32
	var e2, e3, qn, e4, qo, qp, qq, qr, qs, dv, qt, qu, qv, qw, J, Z int32
	var ij, ik, qx, qy, qz, qA, qB, qC, qD, bg, qE, qF, e5, dw, dx, qG int32
	var il, im, in, e6, qH, io, qI, qJ, e7, qK, P, dy, qL, bh, qM, qN int32
	var dz, qO, e8, qP, qQ, e9, qR, aj, qS, qT, qU, fa, qV, qW, qX, ip int32
	var fb, qY, dA, dB, dC, dD, qZ, q0, q1, q2, q3, q4, dE, q5, q6, q7 int32
	var iq, q8, ir, fc, fd, fe, K, q9, ra, rb, rc, aL, ff, fg, bi, bj int32
	var bk, ak, rd, is, re, it, bl, dF, rf, rg, rh, fh, ri, rj, rk, rl int32
	var iu, bm, dG, dH, dI, dJ, dK, rm, rn, ro, rp, bn, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, rq, rr, rs, rt, ru, rv, fi, rw, rx, ry, dU int32
	var fj, fk, rz, rA, rB, rC, rD, rE, rF, fl, rG, iv, rH, rI, fm, rJ int32
	var iw, rK, rL, ix, iy, rM, rN, rO, rP, rQ, rR, fn, rS, rT, rU, rV int32
	var rW, iz, fo, fp, fq, fr, fs, ft, fu, fv, fw, rX, rY, dV, rZ, r0 int32
	var r1, iA, fx, fy, fz, fA, fB, fC, fD, fE, fF, r2, r3, dW, r4, r5 int32
	var r6, iB, fG, fH, fI, fJ, fK, fL, fM, fN, fO, r7, r8, dX, r9, sa int32
	var sb, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, sc, sd, fP, se, sf int32
	var sg, g, h, i, j, k, l, n, o, p, q, r, sh, si, sj, sk int32
	var sl, sm, G, sn, so, sp int32
	var sq, s, dY, bo, sr, ss, al, iM, iN, aa, bp, aM, bq, dZ, d0, fQ int64
	var fR, fS, iO, t int64
	H = 0
	iP = m.G1
	if iP == 2 {
		goto N
	}
	d = l0
	y = l1
	w = l2
	fT = H
	fU = H
	d1 = H
	fV = H
	d2 = H
	d3 = H
	br = H
	fW = H
	d4 = H
	s = 0
O:
	i6 = m.G1
	if i6 == 2 {
		goto P
	}
	f = H
Q:
	jd = m.G1
	if jd == 0 {
		goto R
	}
	bs = fT
	d7 = fU
	d8 = fV
	L = fW
	d9 = H
S:
	jh = m.G1
	if jh == 0 {
		goto T
	}
	bu = y
	V = bs
	B = d7
	u = d1
	c = d8
	e = d2
	x = d3
	aS = br
	ab = d4
U:
	jw = m.G1
	if jw == 0 {
		goto V
	}
	ei = bu
W:
	jx = m.G1
	gg = 0
	if base.B2i32(jx == gg)|base.B2i32(f == gg) != 0 {
		goto X
	}
	em = ei
Y:
	kn = m.G1
	if kn == 0 {
		en = em
		goto Z
	}
	aV = em
j:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(f == 1) != 0 {
		goto aa
	}
	gs = aV
ab:
	en = gs
Z:
	kr = m.G1
	if kr == 0 {
		goto ac
	}
	aW = en
	bM = V
ad:
	ks = m.G1
	if aW != 0 {
		goto ae
	}
	gt = 1
af:
	if gt != 0 {
		goto ag
	}
	gx = aW
	ep = bM
ah:
	kx = m.G1
	if kx == 0 {
		goto ai
	}
	ad = gx
	er = ep
	N = aS
	ap = ab
aj:
	kz = m.G1
	if kz == 0 {
		goto ak
	}
	bN = er
al:
	kA = m.G1
	if kA == 0 {
		goto am
	}
	es = bN
an:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(f == 3) != 0 {
		goto ao
	}
	gL = B
ap:
	b5 = es
	W = gL
k:
	lr = m.G1
	if lr != 0 {
		goto aq
	}
	aZ = base.B2i32(W&1 == 0)
ar:
	ls = m.G1
	if aZ|ls != 0 {
		goto as
	}
	a0 = W >> 1
at:
	lw = m.G1
	if lw == 0 {
		goto au
	}
	gN = aZ
	gO = ap
av:
	ew = gN
	ex = a0
	v = gO
aw:
	ly = m.G1
	if ly == 0 {
		goto ax
	}
	ey = ew
ay:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(f == 5) != 0 {
		goto az
	}
aA:
	lB = m.G1
	if lB == 0 {
		goto aB
	}
	b6 = ad
	at = ey
	au = ex
aC:
	lC = m.G1
	if lC == 0 {
		goto aD
	}
	b7 = b6
aE:
	lD = m.G1
	if lD == 0 {
		goto aF
	}
	ez = b7
aG:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(f == 6) != 0 {
		goto aH
	}
	g3 = x
aI:
	cp = ez
	Q = g3
l:
	mx = m.G1
	if mx != 0 {
		goto aJ
	}
	cq = base.B2i32(Q&1 == 0)
aK:
	my = m.G1
	if cq|my != 0 {
		goto aL
	}
	ay = Q >> 1
aM:
	mC = m.G1
	if mC == 0 {
		goto aN
	}
	g6 = au
	g7 = N
aO:
	g8 = ay
	eD = g6
	A = Q
	g9 = g7
aP:
	mD = m.G1
	if mD == 0 {
		goto aQ
	}
	X = g8
	a3 = eD
	z = g9
aR:
	mF = m.G1
	if mF == 0 {
		goto aS
	}
	cr = at
aT:
	mG = m.G1
	if mG == 0 {
		goto aU
	}
	eF = cr
aV:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(f == 8) != 0 {
		goto aW
	}
	hn = u
aX:
	cJ = eF
	R = hn
m:
	nx = m.G1
	if nx != 0 {
		goto aY
	}
	a6 = base.B2i32(R&1 == 0)
aZ:
	ny = m.G1
	if a6|ny != 0 {
		goto a0
	}
	a7 = R >> 1
a1:
	nC = m.G1
	if nC == 0 {
		goto a2
	}
	hp = a6
	hq = a7
a3:
	C = hp
	D = hq
	F = R
a4:
	nE = m.G1
	if nE == 0 {
		goto a5
	}
	cK = d
a6:
	nF = m.G1
	if nF == 0 {
		goto a7
	}
	eJ = cK
	aC = X
a8:
	nH = m.G1
	if nH == 0 {
		goto a9
	}
	cL = eJ
ba:
	nI = m.G1
	if nI == 0 {
		goto bb
	}
	eK = cL
bc:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(f == 10) != 0 {
		goto bd
	}
	hD = e
be:
	c3 = eK
	S = hD
n:
	oz = m.G1
	if oz != 0 {
		goto bf
	}
	c4 = base.B2i32(S&1 == 0)
bg:
	oA = m.G1
	if c4|oA != 0 {
		goto bh
	}
	ba = S >> 1
bi:
	oE = m.G1
	if oE == 0 {
		goto bj
	}
	hG = aC
bk:
	eO = ba
	hH = hG
	T = S
bl:
	oF = m.G1
	if oF == 0 {
		goto bm
	}
	c5 = eO
	c6 = hH
bn:
	oI = m.G1
	if oI == 0 {
		goto bo
	}
	eQ = c5
bp:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(f == 12) != 0 {
		goto bq
	}
	hU = c
br:
	bd = eQ
	I = hU
o:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(f == 13) != 0 {
		goto bs
	}
	be = bd
bt:
	pC = m.G1
	if pC != 0 {
		goto bu
	}
	aJ = base.B2i32(be&1 == 0)
bv:
	pD = m.G1
	if pD == 0 {
		goto bw
	}
	eU = be
	bo = s
bx:
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(f == 14) != 0 {
		goto by
	}
	eY = eU
bz:
	qa = m.G1
	if qa == 0 {
		Y = eY
		dr = aJ
		aM = bo
		goto p
	}
	O = eY
	bp = bo
bA:
	qb = m.G1
	if qb != 0 {
		goto bB
	}
	dp = base.B2i32(O == 0)
bC:
	qc = m.G1
	if qc == 0 {
		goto bD
	}
	dq = dp
bE:
	qd = m.G1
	if base.B2i32(qd == 0)|base.B2i32(f == 15) != 0 {
		goto bF
	}
	eZ = O
bG:
	qg = m.G1
	if qg == 0 {
		Y = eZ
		dr = dq
		aM = bp
		goto p
	}
	aK = eZ
	bf = dq
q:
	qh = m.G1
	if qh == 0 {
		goto bH
	}
bI:
	qi = m.G1
	if base.B2i32(qi == 0)|base.B2i32(f == 16) != 0 {
		goto bJ
	}
	ib = aK
bK:
	Y = ib
	dr = bf
	aM = bp
p:
	ql = m.G1
	if ql != 0 {
		goto bL
	}
	ds = base.B2i32(Y&1 == 0)
bM:
	qm = m.G1
	if qm == 0 {
		goto bN
	}
	e1 = ds
	e2 = C
	e3 = D
bO:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(f == 17) != 0 {
		goto bP
	}
	ir = Y
bQ:
	fc = e1
	fd = e2
	fe = e3
	K = ir
bR:
	q9 = m.G1
	if q9 == 0 {
		goto bS
	}
	ff = K
	fg = fc
	bi = fd
	bj = fe
	bk = I
	ak = T
	bq = aM
u:
	rd = m.G1
	if rd == 0 {
		goto bT
	}
	bl = ff
	dF = fg
bU:
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(f == 18) != 0 {
		goto bV
	}
	fh = dF
bW:
	ri = m.G1
	if ri == 0 {
		goto bX
	}
	iu = bl
bY:
	bm = iu
	dG = fh
	dH = bi
	dI = bj
	dJ = bk
	dK = ak
	dZ = bq
v:
	rm = m.G1
	if rm == 0 {
		goto bZ
	}
b0:
	rn = m.G1
	if base.B2i32(rn == 0)|base.B2i32(f == 19) != 0 {
		goto b1
	}
b2:
	rp = m.G1
	if rp == 0 {
		goto b3
	}
	bn = bm
	dL = dG
	dM = dH
	dN = dI
	dO = F
	dP = dJ
	dQ = dK
	dR = A
	dS = z
	dT = v
	d0 = dZ
w:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(f == 20) != 0 {
		goto b4
	}
b5:
	rW = m.G1
	if rW == 0 {
		goto b6
	}
	iz = bn
	fo = dL
	fp = dM
	fq = dN
	fr = dO
	fs = dP
	ft = dQ
	fu = dR
	fv = dS
	fw = dT
	fQ = d0
b7:
	rX = m.G1
	if rX == 0 {
		goto b8
	}
	dV = iz
b9:
	rZ = m.G1
	if base.B2i32(rZ == 0)|base.B2i32(f == 21) != 0 {
		goto ca
	}
cb:
	r1 = m.G1
	if r1 == 0 {
		goto cc
	}
	iA = dV
	fx = fo
	fy = fp
	fz = fq
	fA = fr
	fB = fs
	fC = ft
	fD = fu
	fE = fv
	fF = fw
	fR = fQ
cd:
	r2 = m.G1
	if r2 == 0 {
		goto ce
	}
	dW = iA
cf:
	r4 = m.G1
	if base.B2i32(r4 == 0)|base.B2i32(f == 22) != 0 {
		goto cg
	}
ch:
	r6 = m.G1
	if r6 == 0 {
		goto ci
	}
	iB = dW
	fG = fx
	fH = fy
	fI = fz
	fJ = fA
	fK = fB
	fL = fC
	fM = fD
	fN = fE
	fO = fF
	fS = fR
cj:
	r7 = m.G1
	if r7 == 0 {
		goto ck
	}
	dX = iB
cl:
	r9 = m.G1
	if base.B2i32(r9 == 0)|base.B2i32(f == 23) != 0 {
		goto cm
	}
cn:
	sb = m.G1
	if sb == 0 {
		goto co
	}
	iC = dX
	iD = fG
	iE = fH
	iF = fI
	iG = fJ
	iH = fK
	iI = fL
	iJ = fM
	iK = fN
	iL = fO
	iO = fS
cp:
	sc = m.G1
	if sc == 0 {
		goto cq
	}
	fP = iC
cr:
	se = m.G1
	if base.B2i32(se == 0)|base.B2i32(f == 24) != 0 {
		goto cs
	}
ct:
	sg = m.G1
	if sg == 0 {
		goto cu
	}
	m.StepsLeft = b
	return
N:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 56
	iT = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(iT)))
	iU = *(*int32)(unsafe.Add(a, uint32(E)))
	iV = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iW = *(*int32)(unsafe.Add(a, uint32(E)+12))
	iX = *(*int32)(unsafe.Add(a, uint32(E)+16))
	iY = *(*int32)(unsafe.Add(a, uint32(E)+20))
	iZ = *(*int32)(unsafe.Add(a, uint32(E)+24))
	i0 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	i1 = *(*int32)(unsafe.Add(a, uint32(E)+32))
	i2 = *(*int32)(unsafe.Add(a, uint32(E)+36))
	i3 = *(*int32)(unsafe.Add(a, uint32(E)+40))
	i4 = *(*int32)(unsafe.Add(a, uint32(E)+44))
	sq = *(*int64)(unsafe.Add(a, uint32(E)+48))
	i5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d = iU
	y = i5
	w = iV
	fT = iW
	fU = iX
	d1 = iY
	fV = iZ
	d2 = i0
	d3 = i1
	br = i2
	fW = i3
	d4 = i4
	s = sq
	goto O
a:
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(si))) = r
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl + 4
	sm = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = q
	*(*int64)(unsafe.Add(a, uint32(G)+48)) = t
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp + 56
	m.StepsLeft = b
	return
P:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 4
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	f = jc
	goto Q
R:
	je = m.G0
	fX = 16
	d5 = je - fX
	m.G0 = d5
	fY = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = fY
	fZ = w + fX
	jf = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = jf & -536870912
	d6 = w + 20
	jg = int32(*(*uint16)(unsafe.Add(a, uint32(d6))))
	f0 = jg & -2048
	*(*uint16)(unsafe.Add(a, uint32(d6))) = uint16(f0)
	*(*int64)(unsafe.Add(a, uint32(w+4))) = 8589934593
	f1 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(w+12))) = f1
	*(*int32)(unsafe.Add(a, uint32(d5)+12)) = fY
	bs = base.B2i32(d != 10)
	d7 = d6
	d8 = f1
	L = d5
	d9 = f0
	goto S
T:
	if bs == 0 {
		goto cv
	}
	if d <= 0 {
		bn = d
		dL = y
		dM = bs
		dN = d7
		dO = d1
		dP = d8
		dQ = d2
		dR = d3
		dS = br
		dT = d4
		d0 = s
		goto w
	}
	f3 = 1
	f4 = 2
	if d != f3 {
		goto cw
	}
	aN = f3
	ea = f4
cx:
	if uint32(d) <= uint32(aN) {
		eb = f4
		aO = aN
		goto cy
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aN<<2+y)))
	eb = jq
	aO = aN + 1
cy:
	if uint32(d) <= uint32(aO) {
		goto cz
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aO<<2+y)))
	ec = jr
	aP = aO + 1
cA:
	if uint32(d) <= uint32(aP) {
		goto cB
	}
	js = *(*int32)(unsafe.Add(a, uint32(aP<<2+y)))
	ed = js
	aQ = aP + 1
cC:
	if uint32(d) <= uint32(aQ) {
		goto cD
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aQ<<2+y)))
	ee = jt
	aR = aQ + 1
cE:
	if uint32(d) <= uint32(aR) {
		goto cF
	}
	ju = *(*int32)(unsafe.Add(a, uint32(aR<<2+y)))
	ef = ju
	bt = aR + 1
cG:
	eg = base.B2i32(uint32(bt) < uint32(d))
	if bt+eg != d {
		bn = d
		dL = y
		dM = bt
		dN = eb
		dO = ed
		dP = ef
		dQ = ee
		dR = ec
		dS = eg
		dT = ea
		d0 = s
		goto w
	}
	jv = *(*int32)(unsafe.Add(a, uint32(y)))
	f5 = eb
	f6 = ed
	f7 = ef
	f8 = ee
	f9 = ec
	ga = eg
	gb = ea
	gc = d9 | 1984
	eh = jv
cH:
	*(*uint16)(unsafe.Add(a, uint32(w+20))) = uint16(gc)
	bu = base.B2i32(eh == 0)
	V = eh
	B = f5
	u = f6
	c = f7
	e = f8
	x = f9
	aS = ga
	ab = gb
	goto U
cv:
	ji = *(*int32)(unsafe.Add(a, uint32(y+32)))
	if ji&-3 != 0 {
		goto cI
	}
	f2 = 0
cJ:
	jj = *(*int32)(unsafe.Add(a, uint32(y+4)))
	jk = *(*int32)(unsafe.Add(a, uint32(y+8)))
	jl = *(*int32)(unsafe.Add(a, uint32(y+12)))
	jm = *(*int32)(unsafe.Add(a, uint32(y+16)))
	jn = *(*int32)(unsafe.Add(a, uint32(y)))
	jo = *(*int32)(unsafe.Add(a, uint32(y+20)))
	f5 = jl
	f6 = jj
	f7 = 2
	f8 = jn
	f9 = jk
	ga = br
	gb = jm
	gc = d9 | f2
	eh = jo
	goto cH
cI:
	f2 = 512
	goto cJ
cw:
	jp = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aN = 2
	ea = jp
	goto cx
cz:
	ec = 2
	aP = aO
	goto cA
cB:
	ed = 2
	aQ = aP
	goto cC
cD:
	ee = 2
	aR = aQ
	goto cE
cF:
	ef = 2
	bt = aR
	goto cG
V:
	if bu != 0 {
		aV = bu
		goto j
	}
	gd = V & 3
	if gd != 0 {
		aV = gd
		goto j
	}
	ge = *(*int32)(unsafe.Add(a, uint32(V)))
	gf = base.B2i32(ge&31 != 5)
	if ge&31 != 5 {
		aV = gf
		goto j
	}
	ei = gf
	goto W
X:
	bv = 0
	jy = m.G1
	if jy == 2 {
		goto cK
	}
	ej = V
	an = 10
	bw = 1
	gh = bv
	bx = bv
	by = bv
cL:
	jJ = m.G1
	if jJ == 2 {
		goto cM
	}
	aT = bv
cN:
	jQ = m.G1
	if jQ == 0 {
		goto cO
	}
	bA = ej
	ac = gh
cP:
	jS = m.G1
	gi = 0
	if base.B2i32(jS == gi)|base.B2i32(aT == gi) != 0 {
		goto cQ
	}
	gj = bA
cR:
	jV = m.G1
	if jV == 0 {
		goto cS
	}
	bB = gj
cT:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(aT == 1) != 0 {
		goto cU
	}
cV:
	jZ = m.G1
	if jZ == 0 {
		goto cW
	}
	bC = bB
	bD = bx
	bE = by
cX:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(aT == 2) != 0 {
		goto cY
	}
	aU = bC
cZ:
	j6 = m.G1
	if j6 != 0 {
		goto c0
	}
	el = base.B2i32(bw == 0)
c1:
	j7 = m.G1
	if j7 == 0 {
		goto c2
	}
	bF = aU
c3:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(aT == 3) != 0 {
		goto c4
	}
c5:
	kb = m.G1
	if kb == 0 {
		goto c6
	}
	bG = bF
x:
	kc = m.G1
	if kc == 0 {
		goto c7
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	km = m.G1
	if km == 1 {
		g = d
		h = ei
		i = V
		j = B
		k = u
		l = c
		n = e
		o = x
		p = aS
		q = ab
		t = s
		r = 0
		goto a
	}
	em = gq
	goto Y
cK:
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - 24
	jC = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = *(*int32)(unsafe.Add(a, uint32(am)))
	jE = *(*int32)(unsafe.Add(a, uint32(am)+8))
	jF = *(*int32)(unsafe.Add(a, uint32(am)+12))
	jG = *(*int32)(unsafe.Add(a, uint32(am)+16))
	jH = *(*int32)(unsafe.Add(a, uint32(am)+20))
	jI = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ej = jD
	an = jI
	bw = jE
	gh = jF
	bx = jG
	by = jH
	goto cL
b:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = bL
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 4
	ki = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bH
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = bK
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 24
	gq = 0
	goto y
cM:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 4
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	aT = jP
	goto cN
cO:
	jR = m.G0
	bz = jR - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = ej
	bA = bz + 12
	ac = bz
	goto cP
cQ:
	m.StepsLeft = b - 1
	jT = Fn9580(m, bA)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		bH = bA
		bI = an
		bJ = bx
		bK = by
		bL = 0
		goto b
	}
	gj = jT
	goto cR
cS:
	jW = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	bB = jW
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn9585(m, bB)
	a = m.M
	b = m.StepsLeft
	gk = 1
	jY = m.G1
	if jY == gk {
		bH = bB
		bI = an
		bJ = bx
		bK = by
		bL = gk
		goto b
	}
	goto cV
cW:
	ek = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	gl = ek + 16
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+1)))
	if j0&32 != 0 {
		goto c8
	}
	gm = gl
c9:
	if bw != 0 {
		goto da
	}
	gn = ac + 8
db:
	j2 = *(*int32)(unsafe.Add(a, uint32(ek+12)))
	bC = j2
	bD = gm
	bE = gn
	goto cX
c8:
	j1 = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = j1
	goto c9
da:
	gn = 0
	goto db
cY:
	m.StepsLeft = b - 1
	j4 = Fn4220(m, bD, bC, bE, 0, an, 7)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		bH = bC
		bI = an
		bJ = bD
		bK = bE
		bL = 2
		goto b
	}
	aU = j4
	goto cZ
c0:
	el = an
	goto c1
c2:
	if el != 0 {
		bG = aU
		goto x
	}
	if aU != 2 {
		bG = aU
		goto x
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	bF = j8
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn4227(m, bF)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		bH = bF
		bI = el
		bJ = bD
		bK = bE
		bL = 3
		goto b
	}
	goto c5
c6:
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	m.G0 = ac + 16
	if bG == 2 {
		goto dc
	}
	gp = bG
dd:
	gq = gp
	goto y
dc:
	gp = 1
	goto dd
aa:
	m.StepsLeft = b - 1
	kp = Fn7639(m, V)
	a = m.M
	b = m.StepsLeft
	gr = 1
	kq = m.G1
	if kq == gr {
		g = d
		h = aV
		i = V
		j = B
		k = u
		l = c
		n = e
		o = x
		p = aS
		q = ab
		t = s
		r = gr
		goto a
	}
	gs = kp
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(w))) = en
	aW = base.B2i32(ab == 2)
	bM = 512
	goto ad
ae:
	gt = ks
	goto af
ag:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(f == 2) != 0 {
		goto de
	}
	eo = aW
df:
	kw = m.G1
	if kw != 0 {
		goto dg
	}
	gu = eo << 9
	gv = gu
	gw = gu & 7680
dh:
	gx = gv
	ep = gw
	goto ah
de:
	m.StepsLeft = b - 1
	ku = Fn10436(m, ab)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		g = d
		h = aW
		i = bM
		j = B
		k = u
		l = c
		n = e
		o = x
		p = aS
		q = ab
		t = s
		r = 2
		goto a
	}
	eo = ku
	goto df
dg:
	gv = eo
	gw = bM
	goto dh
ai:
	eq = w + 16
	ky = *(*int32)(unsafe.Add(a, uint32(eq)))
	gy = ky&-7681 | ep
	*(*int32)(unsafe.Add(a, uint32(eq))) = gy
	ad = eq
	er = gy
	N = base.B2i32(B == 2)
	ap = 8192
	goto aj
ak:
	if N != 0 {
		ew = er
		ex = B
		v = ap
		goto aw
	}
	bN = base.B2i32(B == 0)
	goto al
am:
	if bN != 0 {
		b5 = bN
		W = B
		goto k
	}
	gz = B & 3
	if gz != 0 {
		b5 = gz
		W = B
		goto k
	}
	gA = *(*int32)(unsafe.Add(a, uint32(B)))
	gB = base.B2i32(gA&31 != 5)
	if gA&31 != 5 {
		b5 = gB
		W = B
		goto k
	}
	es = gB
	goto an
ao:
	bO = 0
	kC = m.G1
	if kC == 2 {
		goto di
	}
	et = B
	ar = 10
	bP = 1
	gC = bO
	bQ = bO
	bR = bO
dj:
	kN = m.G1
	if kN == 2 {
		goto dk
	}
	aX = bO
dl:
	kU = m.G1
	if kU == 0 {
		goto dm
	}
	bT = et
	ae = gC
dn:
	kW = m.G1
	gD = 0
	if base.B2i32(kW == gD)|base.B2i32(aX == gD) != 0 {
		goto do
	}
	gE = bT
dp:
	kZ = m.G1
	if kZ == 0 {
		goto dq
	}
	bU = gE
dr:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(aX == 1) != 0 {
		goto ds
	}
dt:
	k3 = m.G1
	if k3 == 0 {
		goto du
	}
	bV = bU
	bW = bQ
	bX = bR
dv:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(aX == 2) != 0 {
		goto dw
	}
	aY = bV
dx:
	la = m.G1
	if la != 0 {
		goto dy
	}
	ev = base.B2i32(bP == 0)
dz:
	lb = m.G1
	if lb == 0 {
		goto dA
	}
	bY = aY
dB:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(aX == 3) != 0 {
		goto dC
	}
dD:
	lf = m.G1
	if lf == 0 {
		goto dE
	}
	bZ = bY
z:
	lg = m.G1
	if lg == 0 {
		goto dF
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lq = m.G1
	if lq == 1 {
		g = d
		h = ad
		i = es
		j = B
		k = u
		l = c
		n = e
		o = x
		p = N
		q = ap
		t = s
		r = 3
		goto a
	}
	gL = gK
	goto ap
di:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 24
	kG = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(kG)))
	kH = *(*int32)(unsafe.Add(a, uint32(aq)))
	kI = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	kJ = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	kK = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	kL = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	kM = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	et = kH
	ar = kM
	bP = kI
	gC = kJ
	bQ = kK
	bR = kL
	goto dj
c:
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(li))) = b4
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 4
	lm = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(as))) = b0
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = b3
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 24
	gK = 0
	goto A
dk:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 4
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	aX = kT
	goto dl
dm:
	kV = m.G0
	bS = kV - 16
	m.G0 = bS
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = et
	bT = bS + 12
	ae = bS
	goto dn
do:
	m.StepsLeft = b - 1
	kX = Fn9580(m, bT)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		b0 = bT
		b1 = ar
		b2 = bQ
		b3 = bR
		b4 = 0
		goto c
	}
	gE = kX
	goto dp
dq:
	k0 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bU = k0
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn9585(m, bU)
	a = m.M
	b = m.StepsLeft
	gF = 1
	k2 = m.G1
	if k2 == gF {
		b0 = bU
		b1 = ar
		b2 = bQ
		b3 = bR
		b4 = gF
		goto c
	}
	goto dt
du:
	eu = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	gG = eu + 16
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+1)))
	if k4&32 != 0 {
		goto dG
	}
	gH = gG
dH:
	if bP != 0 {
		goto dI
	}
	gI = ae + 8
dJ:
	k6 = *(*int32)(unsafe.Add(a, uint32(eu+12)))
	bV = k6
	bW = gH
	bX = gI
	goto dv
dG:
	k5 = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = k5
	goto dH
dI:
	gI = 0
	goto dJ
dw:
	m.StepsLeft = b - 1
	k8 = Fn4220(m, bW, bV, bX, 0, ar, 7)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		b0 = bV
		b1 = ar
		b2 = bW
		b3 = bX
		b4 = 2
		goto c
	}
	aY = k8
	goto dx
dy:
	ev = ar
	goto dz
dA:
	if ev != 0 {
		bZ = aY
		goto z
	}
	if aY != 2 {
		bZ = aY
		goto z
	}
	lc = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bY = lc
	goto dB
dC:
	m.StepsLeft = b - 1
	Fn4227(m, bY)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		b0 = bY
		b1 = ev
		b2 = bW
		b3 = bX
		b4 = 3
		goto c
	}
	goto dD
dE:
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	m.G0 = ae + 16
	if bZ == 2 {
		goto dK
	}
	gJ = bZ
dL:
	gK = gJ
	goto A
dK:
	gJ = 1
	goto dL
aq:
	aZ = b5
	goto ar
as:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(f == 4) != 0 {
		goto dM
	}
	gM = W
dN:
	a0 = gM
	goto at
dM:
	m.StepsLeft = b - 1
	lu = Fn7419(m, W)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		g = d
		h = ad
		i = aZ
		j = W
		k = u
		l = c
		n = e
		o = x
		p = N
		q = ap
		t = s
		r = 4
		goto a
	}
	gM = lu
	goto dN
au:
	if 32 <= uint32(a0) {
		iz = d
		fo = ad
		fp = aZ
		fq = a0
		fr = u
		fs = c
		ft = e
		fu = x
		fv = N
		fw = ap
		fQ = s
		goto b7
	}
	lx = *(*int32)(unsafe.Add(a, uint32(w+16)))
	gN = lx
	gO = a0 << 13
	goto av
ax:
	gP = v | ew&-253953
	*(*int32)(unsafe.Add(a, uint32(ad))) = gP
	ey = gP
	goto ay
az:
	m.StepsLeft = b - 1
	Fn10454(m, w)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		g = d
		h = ad
		i = ey
		j = ex
		k = u
		l = c
		n = e
		o = x
		p = N
		q = v
		t = s
		r = 5
		goto a
	}
	goto aA
aB:
	gQ = 0
	b6 = base.B2i32(x == 2)
	at = gQ
	au = gQ
	goto aC
aD:
	if b6 != 0 {
		g8 = b6
		eD = au
		A = x
		g9 = N
		goto aP
	}
	b7 = base.B2i32(x == 0)
	goto aE
aF:
	if b7 != 0 {
		cp = b7
		Q = x
		goto l
	}
	gR = x & 3
	if gR != 0 {
		cp = gR
		Q = x
		goto l
	}
	gS = *(*int32)(unsafe.Add(a, uint32(x)))
	gT = base.B2i32(gS&31 != 5)
	if gS&31 != 5 {
		cp = gT
		Q = x
		goto l
	}
	ez = gT
	goto aG
aH:
	b8 = 0
	lF = m.G1
	if lF == 2 {
		goto dO
	}
	eA = x
	aw = 10
	b9 = 1
	gU = b8
	ca = b8
	cb = b8
dP:
	lQ = m.G1
	if lQ == 2 {
		goto dQ
	}
	a1 = b8
dR:
	lX = m.G1
	if lX == 0 {
		goto dS
	}
	cd = eA
	af = gU
dT:
	lZ = m.G1
	gV = 0
	if base.B2i32(lZ == gV)|base.B2i32(a1 == gV) != 0 {
		goto dU
	}
	gW = cd
dV:
	l5 = m.G1
	if l5 == 0 {
		goto dW
	}
	ce = gW
dX:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(a1 == 1) != 0 {
		goto dY
	}
dZ:
	l9 = m.G1
	if l9 == 0 {
		goto d0
	}
	cf = ce
	cg = ca
	ch = cb
d1:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(a1 == 2) != 0 {
		goto d2
	}
	a2 = cf
d3:
	mg = m.G1
	if mg != 0 {
		goto d4
	}
	eC = base.B2i32(b9 == 0)
d5:
	mh = m.G1
	if mh == 0 {
		goto d6
	}
	ci = a2
d7:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(a1 == 3) != 0 {
		goto d8
	}
d9:
	ml = m.G1
	if ml == 0 {
		goto ea
	}
	cj = ci
B:
	mm = m.G1
	if mm == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	mw = m.G1
	if mw == 1 {
		g = d
		h = ez
		i = at
		j = au
		k = u
		l = c
		n = e
		o = x
		p = N
		q = v
		t = s
		r = 6
		goto a
	}
	g3 = g2
	goto aI
dO:
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI - 24
	lJ = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lK = *(*int32)(unsafe.Add(a, uint32(av)))
	lL = *(*int32)(unsafe.Add(a, uint32(av)+8))
	lM = *(*int32)(unsafe.Add(a, uint32(av)+12))
	lN = *(*int32)(unsafe.Add(a, uint32(av)+16))
	lO = *(*int32)(unsafe.Add(a, uint32(av)+20))
	lP = *(*int32)(unsafe.Add(a, uint32(av)+4))
	eA = lK
	aw = lP
	b9 = lL
	gU = lM
	ca = lN
	cb = lO
	goto dP
d:
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = co
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 4
	ms = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ck
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = cn
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv + 24
	g2 = 0
	goto C
dQ:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 4
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	a1 = lW
	goto dR
dS:
	lY = m.G0
	cc = lY - 16
	m.G0 = cc
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = eA
	cd = cc + 12
	af = cc
	goto dT
dU:
	m.StepsLeft = b - 1
	l3 = Fn9580(m, cd)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		ck = cd
		cl = aw
		cm = ca
		cn = cb
		co = 0
		goto d
	}
	gW = l3
	goto dV
dW:
	l6 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ce = l6
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn9585(m, ce)
	a = m.M
	b = m.StepsLeft
	gX = 1
	l8 = m.G1
	if l8 == gX {
		ck = ce
		cl = aw
		cm = ca
		cn = cb
		co = gX
		goto d
	}
	goto dZ
d0:
	eB = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gY = eB + 16
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+1)))
	if ma&32 != 0 {
		goto ec
	}
	gZ = gY
ed:
	if b9 != 0 {
		goto ee
	}
	g0 = af + 8
ef:
	mc = *(*int32)(unsafe.Add(a, uint32(eB+12)))
	cf = mc
	cg = gZ
	ch = g0
	goto d1
ec:
	mb = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = mb
	goto ed
ee:
	g0 = 0
	goto ef
d2:
	m.StepsLeft = b - 1
	me = Fn4220(m, cg, cf, ch, 0, aw, 7)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		ck = cf
		cl = aw
		cm = cg
		cn = ch
		co = 2
		goto d
	}
	a2 = me
	goto d3
d4:
	eC = aw
	goto d5
d6:
	if eC != 0 {
		cj = a2
		goto B
	}
	if a2 != 2 {
		cj = a2
		goto B
	}
	mi = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ci = mi
	goto d7
d8:
	m.StepsLeft = b - 1
	Fn4227(m, ci)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		ck = ci
		cl = eC
		cm = cg
		cn = ch
		co = 3
		goto d
	}
	goto d9
ea:
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	m.G0 = af + 16
	if cj == 2 {
		goto eg
	}
	g1 = cj
eh:
	g2 = g1
	goto C
eg:
	g1 = 1
	goto eh
aJ:
	cq = cp
	goto aK
aL:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(f == 7) != 0 {
		goto ei
	}
	g4 = cq
ej:
	ay = g4
	goto aM
ei:
	m.StepsLeft = b - 1
	mA = Fn7419(m, Q)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		g = d
		h = cq
		i = at
		j = au
		k = u
		l = c
		n = e
		o = Q
		p = N
		q = v
		t = s
		r = 7
		goto a
	}
	g4 = mA
	goto ej
aN:
	g5 = base.B2i32(32 <= uint32(ay))
	if 32 <= uint32(ay) {
		iA = d
		fx = ay
		fy = at
		fz = au
		fA = u
		fB = c
		fC = e
		fD = Q
		fE = g5
		fF = v
		fR = s
		goto cd
	}
	g6 = ay << 18
	g7 = g5
	goto aO
aQ:
	eE = w + 16
	mE = *(*int32)(unsafe.Add(a, uint32(eE)))
	ha = mE&-8126465 | eD
	*(*int32)(unsafe.Add(a, uint32(eE))) = ha
	X = eE
	a3 = ha
	z = base.B2i32(u == 2)
	goto aR
aS:
	if z != 0 {
		C = at
		D = a3
		F = u
		goto a4
	}
	cr = base.B2i32(u == 0)
	goto aT
aU:
	if cr != 0 {
		cJ = cr
		R = u
		goto m
	}
	hb = u & 3
	if hb != 0 {
		cJ = hb
		R = u
		goto m
	}
	hc = *(*int32)(unsafe.Add(a, uint32(u)))
	hd = base.B2i32(hc&31 != 5)
	if hc&31 != 5 {
		cJ = hd
		R = u
		goto m
	}
	eF = hd
	goto aV
aW:
	cs = 0
	mI = m.G1
	if mI == 2 {
		goto ek
	}
	eG = u
	aA = 10
	ct = 1
	he = cs
	cu = cs
	cv = cs
el:
	mT = m.G1
	if mT == 2 {
		goto em
	}
	a4 = cs
en:
	m0 = m.G1
	if m0 == 0 {
		goto eo
	}
	cx = eG
	ag = he
ep:
	m2 = m.G1
	hf = 0
	if base.B2i32(m2 == hf)|base.B2i32(a4 == hf) != 0 {
		goto eq
	}
	hg = cx
er:
	m5 = m.G1
	if m5 == 0 {
		goto es
	}
	cy = hg
et:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(a4 == 1) != 0 {
		goto eu
	}
ev:
	m9 = m.G1
	if m9 == 0 {
		goto ew
	}
	cz = cy
	cA = cu
	cB = cv
ex:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(a4 == 2) != 0 {
		goto ey
	}
	a5 = cz
ez:
	ng = m.G1
	if ng != 0 {
		goto eA
	}
	eI = base.B2i32(ct == 0)
eB:
	nh = m.G1
	if nh == 0 {
		goto eC
	}
	cC = a5
eD:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(a4 == 3) != 0 {
		goto eE
	}
eF:
	nl = m.G1
	if nl == 0 {
		goto eG
	}
	cD = cC
D:
	nm = m.G1
	if nm == 0 {
		goto eH
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	nw = m.G1
	if nw == 1 {
		g = d
		h = X
		i = eF
		j = a3
		k = u
		l = c
		n = e
		o = A
		p = z
		q = v
		t = s
		r = 8
		goto a
	}
	hn = hm
	goto aX
ek:
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL - 24
	mM = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(mM)))
	mN = *(*int32)(unsafe.Add(a, uint32(az)))
	mO = *(*int32)(unsafe.Add(a, uint32(az)+8))
	mP = *(*int32)(unsafe.Add(a, uint32(az)+12))
	mQ = *(*int32)(unsafe.Add(a, uint32(az)+16))
	mR = *(*int32)(unsafe.Add(a, uint32(az)+20))
	mS = *(*int32)(unsafe.Add(a, uint32(az)+4))
	eG = mN
	aA = mS
	ct = mO
	he = mP
	cu = mQ
	cv = mR
	goto el
e:
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(no))) = cI
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 4
	ns = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = cE
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = cH
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 24
	hm = 0
	goto E
em:
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - 4
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	a4 = mZ
	goto en
eo:
	m1 = m.G0
	cw = m1 - 16
	m.G0 = cw
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = eG
	cx = cw + 12
	ag = cw
	goto ep
eq:
	m.StepsLeft = b - 1
	m3 = Fn9580(m, cx)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		cE = cx
		cF = aA
		cG = cu
		cH = cv
		cI = 0
		goto e
	}
	hg = m3
	goto er
es:
	m6 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	cy = m6
	goto et
eu:
	m.StepsLeft = b - 1
	Fn9585(m, cy)
	a = m.M
	b = m.StepsLeft
	hh = 1
	m8 = m.G1
	if m8 == hh {
		cE = cy
		cF = aA
		cG = cu
		cH = cv
		cI = hh
		goto e
	}
	goto ev
ew:
	eH = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	hi = eH + 16
	na = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+1)))
	if na&32 != 0 {
		goto eI
	}
	hj = hi
eJ:
	if ct != 0 {
		goto eK
	}
	hk = ag + 8
eL:
	nc = *(*int32)(unsafe.Add(a, uint32(eH+12)))
	cz = nc
	cA = hj
	cB = hk
	goto ex
eI:
	nb = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = nb
	goto eJ
eK:
	hk = 0
	goto eL
ey:
	m.StepsLeft = b - 1
	ne = Fn4220(m, cA, cz, cB, 0, aA, 7)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		cE = cz
		cF = aA
		cG = cA
		cH = cB
		cI = 2
		goto e
	}
	a5 = ne
	goto ez
eA:
	eI = aA
	goto eB
eC:
	if eI != 0 {
		cD = a5
		goto D
	}
	if a5 != 2 {
		cD = a5
		goto D
	}
	ni = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	cC = ni
	goto eD
eE:
	m.StepsLeft = b - 1
	Fn4227(m, cC)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		cE = cC
		cF = eI
		cG = cA
		cH = cB
		cI = 3
		goto e
	}
	goto eF
eG:
	base.Wasm_trap_unreachable()
	for {
	}
eH:
	m.G0 = ag + 16
	if cD == 2 {
		goto eM
	}
	hl = cD
eN:
	hm = hl
	goto E
eM:
	hl = 1
	goto eN
aY:
	a6 = cJ
	goto aZ
a0:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(f == 9) != 0 {
		goto eO
	}
	ho = a3
eP:
	a7 = ho
	goto a1
eO:
	m.StepsLeft = b - 1
	nA = Fn7419(m, R)
	a = m.M
	b = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		g = d
		h = X
		i = a6
		j = a3
		k = R
		l = c
		n = e
		o = A
		p = z
		q = v
		t = s
		r = 9
		goto a
	}
	ho = nA
	goto eP
a2:
	if 64 <= uint32(a7) {
		iB = d
		fG = X
		fH = a6
		fI = a7
		fJ = R
		fK = c
		fL = e
		fM = A
		fN = z
		fO = v
		fS = s
		goto cj
	}
	nD = *(*int32)(unsafe.Add(a, uint32(w+16)))
	hp = a7 << 23
	hq = nD
	goto a3
a5:
	*(*int32)(unsafe.Add(a, uint32(X))) = D&-528482305 | C
	cK = base.B2i32(d != 7)
	goto a6
a7:
	if cK != 0 {
		ff = cK
		fg = X
		bi = C
		bj = D
		bk = c
		ak = e
		bq = s
		goto u
	}
	nG = base.B2i32(c == 2)
	if c == 2 {
		ff = nG
		fg = X
		bi = C
		bj = D
		bk = c
		ak = e
		bq = s
		goto u
	}
	eJ = 0
	aC = base.B2i32(e == 2)
	goto a8
a9:
	if aC != 0 {
		eO = eJ
		hH = aC
		T = e
		goto bl
	}
	cL = base.B2i32(e == 0)
	goto ba
bb:
	if cL != 0 {
		c3 = cL
		S = e
		goto n
	}
	hr = e & 3
	if hr != 0 {
		c3 = hr
		S = e
		goto n
	}
	hs = *(*int32)(unsafe.Add(a, uint32(e)))
	ht = base.B2i32(hs&31 != 5)
	if hs&31 != 5 {
		c3 = ht
		S = e
		goto n
	}
	eK = ht
	goto bc
bd:
	cM = 0
	nK = m.G1
	if nK == 2 {
		goto eQ
	}
	eL = e
	aE = 10
	cN = 1
	hu = cM
	cO = cM
	cP = cM
eR:
	nV = m.G1
	if nV == 2 {
		goto eS
	}
	a8 = cM
eT:
	n2 = m.G1
	if n2 == 0 {
		goto eU
	}
	cR = eL
	ah = hu
eV:
	n4 = m.G1
	hv = 0
	if base.B2i32(n4 == hv)|base.B2i32(a8 == hv) != 0 {
		goto eW
	}
	hw = cR
eX:
	n7 = m.G1
	if n7 == 0 {
		goto eY
	}
	cS = hw
eZ:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(a8 == 1) != 0 {
		goto e0
	}
e1:
	ob = m.G1
	if ob == 0 {
		goto e2
	}
	cT = cS
	cU = cO
	cV = cP
e3:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(a8 == 2) != 0 {
		goto e4
	}
	a9 = cT
e5:
	oi = m.G1
	if oi != 0 {
		goto e6
	}
	eN = base.B2i32(cN == 0)
e7:
	oj = m.G1
	if oj == 0 {
		goto e8
	}
	cW = a9
e9:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(a8 == 3) != 0 {
		goto fa
	}
fb:
	on = m.G1
	if on == 0 {
		goto fc
	}
	cX = cW
F:
	oo = m.G1
	if oo == 0 {
		goto fd
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	oy = m.G1
	if oy == 1 {
		g = eK
		h = aC
		i = C
		j = D
		k = F
		l = c
		n = e
		o = A
		p = z
		q = v
		t = s
		r = 10
		goto a
	}
	hD = hC
	goto be
eQ:
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN - 24
	nO = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(nO)))
	nP = *(*int32)(unsafe.Add(a, uint32(aD)))
	nQ = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	nR = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	nS = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	nT = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	nU = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	eL = nP
	aE = nU
	cN = nQ
	hu = nR
	cO = nS
	cP = nT
	goto eR
f:
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = c2
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot + 4
	ou = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = cY
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = c1
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox + 24
	hC = 0
	goto G
eS:
	nW = m.G2
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nY - 4
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	a8 = n1
	goto eT
eU:
	n3 = m.G0
	cQ = n3 - 16
	m.G0 = cQ
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = eL
	cR = cQ + 12
	ah = cQ
	goto eV
eW:
	m.StepsLeft = b - 1
	n5 = Fn9580(m, cR)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		cY = cR
		cZ = aE
		c0 = cO
		c1 = cP
		c2 = 0
		goto f
	}
	hw = n5
	goto eX
eY:
	n8 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	cS = n8
	goto eZ
e0:
	m.StepsLeft = b - 1
	Fn9585(m, cS)
	a = m.M
	b = m.StepsLeft
	hx = 1
	oa = m.G1
	if oa == hx {
		cY = cS
		cZ = aE
		c0 = cO
		c1 = cP
		c2 = hx
		goto f
	}
	goto e1
e2:
	eM = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	hy = eM + 16
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+1)))
	if oc&32 != 0 {
		goto fe
	}
	hz = hy
ff:
	if cN != 0 {
		goto fg
	}
	hA = ah + 8
fh:
	oe = *(*int32)(unsafe.Add(a, uint32(eM+12)))
	cT = oe
	cU = hz
	cV = hA
	goto e3
fe:
	od = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = od
	goto ff
fg:
	hA = 0
	goto fh
e4:
	m.StepsLeft = b - 1
	og = Fn4220(m, cU, cT, cV, 0, aE, 7)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == 1 {
		cY = cT
		cZ = aE
		c0 = cU
		c1 = cV
		c2 = 2
		goto f
	}
	a9 = og
	goto e5
e6:
	eN = aE
	goto e7
e8:
	if eN != 0 {
		cX = a9
		goto F
	}
	if a9 != 2 {
		cX = a9
		goto F
	}
	ok = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	cW = ok
	goto e9
fa:
	m.StepsLeft = b - 1
	Fn4227(m, cW)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == 1 {
		cY = cW
		cZ = eN
		c0 = cU
		c1 = cV
		c2 = 3
		goto f
	}
	goto fb
fc:
	base.Wasm_trap_unreachable()
	for {
	}
fd:
	m.G0 = ah + 16
	if cX == 2 {
		goto fi
	}
	hB = cX
fj:
	hC = hB
	goto G
fi:
	hB = 1
	goto fj
bf:
	c4 = c3
	goto bg
bh:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(f == 11) != 0 {
		goto fk
	}
	hE = c4
fl:
	ba = hE
	goto bi
fk:
	m.StepsLeft = b - 1
	oC = Fn7419(m, S)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		g = c4
		h = aC
		i = C
		j = D
		k = F
		l = c
		n = S
		o = A
		p = z
		q = v
		t = s
		r = 11
		goto a
	}
	hE = oC
	goto fl
bj:
	hF = base.B2i32(64 <= uint32(ba))
	if 64 <= uint32(ba) {
		iC = ba
		iD = hF
		iE = C
		iF = D
		iG = F
		iH = c
		iI = S
		iJ = A
		iK = z
		iL = v
		iO = s
		goto cp
	}
	hG = hF
	goto bk
bm:
	eP = w + 20
	oG = int32(*(*uint16)(unsafe.Add(a, uint32(eP))))
	oH = oG&65472 | eO
	*(*uint16)(unsafe.Add(a, uint32(eP))) = uint16(oH)
	c5 = base.B2i32(c == 0)
	c6 = eP
	goto bn
bo:
	if c5 != 0 {
		bd = c5
		I = c
		goto o
	}
	hI = c & 3
	if hI != 0 {
		bd = hI
		I = c
		goto o
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c)))
	hK = base.B2i32(hJ&31 != 5)
	if hJ&31 != 5 {
		bd = hK
		I = c
		goto o
	}
	eQ = hK
	goto bp
bq:
	c7 = 0
	oK = m.G1
	if oK == 2 {
		goto fm
	}
	eR = c
	aH = 10
	c8 = 1
	hL = c7
	c9 = c7
	da = c7
fn:
	oV = m.G1
	if oV == 2 {
		goto fo
	}
	bb = c7
fp:
	o2 = m.G1
	if o2 == 0 {
		goto fq
	}
	dc = eR
	ai = hL
fr:
	o4 = m.G1
	hM = 0
	if base.B2i32(o4 == hM)|base.B2i32(bb == hM) != 0 {
		goto fs
	}
	hN = dc
ft:
	o7 = m.G1
	if o7 == 0 {
		goto fu
	}
	dd = hN
fv:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(bb == 1) != 0 {
		goto fw
	}
fx:
	pb = m.G1
	if pb == 0 {
		goto fy
	}
	de = dd
	df = c9
	dg = da
fz:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(bb == 2) != 0 {
		goto fA
	}
	bc = de
fB:
	pi = m.G1
	if pi != 0 {
		goto fC
	}
	eT = base.B2i32(c8 == 0)
fD:
	pj = m.G1
	if pj == 0 {
		goto fE
	}
	dh = bc
fF:
	pl = m.G1
	if base.B2i32(pl == 0)|base.B2i32(bb == 3) != 0 {
		goto fG
	}
fH:
	pn = m.G1
	if pn == 0 {
		goto fI
	}
	di = dh
H:
	po = m.G1
	if po == 0 {
		goto fJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	py = m.G1
	if py == 1 {
		g = eQ
		h = c6
		i = C
		j = D
		k = F
		l = c
		n = T
		o = A
		p = z
		q = v
		t = s
		r = 12
		goto a
	}
	hU = hT
	goto br
fm:
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN - 24
	oO = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(oO)))
	oP = *(*int32)(unsafe.Add(a, uint32(aG)))
	oQ = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	oR = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	oS = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	oT = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	oU = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	eR = oP
	aH = oU
	c8 = oQ
	hL = oR
	c9 = oS
	da = oT
	goto fn
g:
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = dn
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt + 4
	pu = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = dj
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = dl
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = dm
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px + 24
	hT = 0
	goto I
fo:
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY - 4
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	bb = o1
	goto fp
fq:
	o3 = m.G0
	db = o3 - 16
	m.G0 = db
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = eR
	dc = db + 12
	ai = db
	goto fr
fs:
	m.StepsLeft = b - 1
	o5 = Fn9580(m, dc)
	a = m.M
	b = m.StepsLeft
	o6 = m.G1
	if o6 == 1 {
		dj = dc
		dk = aH
		dl = c9
		dm = da
		dn = 0
		goto g
	}
	hN = o5
	goto ft
fu:
	o8 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	dd = o8
	goto fv
fw:
	m.StepsLeft = b - 1
	Fn9585(m, dd)
	a = m.M
	b = m.StepsLeft
	hO = 1
	pa = m.G1
	if pa == hO {
		dj = dd
		dk = aH
		dl = c9
		dm = da
		dn = hO
		goto g
	}
	goto fx
fy:
	eS = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	hP = eS + 16
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+1)))
	if pc&32 != 0 {
		goto fK
	}
	hQ = hP
fL:
	if c8 != 0 {
		goto fM
	}
	hR = ai + 8
fN:
	pe = *(*int32)(unsafe.Add(a, uint32(eS+12)))
	de = pe
	df = hQ
	dg = hR
	goto fz
fK:
	pd = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = pd
	goto fL
fM:
	hR = 0
	goto fN
fA:
	m.StepsLeft = b - 1
	pg = Fn4220(m, df, de, dg, 0, aH, 7)
	a = m.M
	b = m.StepsLeft
	ph = m.G1
	if ph == 1 {
		dj = de
		dk = aH
		dl = df
		dm = dg
		dn = 2
		goto g
	}
	bc = pg
	goto fB
fC:
	eT = aH
	goto fD
fE:
	if eT != 0 {
		di = bc
		goto H
	}
	if bc != 2 {
		di = bc
		goto H
	}
	pk = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	dh = pk
	goto fF
fG:
	m.StepsLeft = b - 1
	Fn4227(m, dh)
	a = m.M
	b = m.StepsLeft
	pm = m.G1
	if pm == 1 {
		dj = dh
		dk = eT
		dl = df
		dm = dg
		dn = 3
		goto g
	}
	goto fH
fI:
	base.Wasm_trap_unreachable()
	for {
	}
fJ:
	m.G0 = ai + 16
	if di == 2 {
		goto fO
	}
	hS = di
fP:
	hT = hS
	goto I
fO:
	hS = 1
	goto fP
bs:
	m.StepsLeft = b - 1
	pA = Fn10345(m, I)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		g = bd
		h = c6
		i = C
		j = D
		k = F
		l = I
		n = T
		o = A
		p = z
		q = v
		t = s
		r = 13
		goto a
	}
	be = pA
	goto bt
bu:
	aJ = c6
	goto bv
bw:
	if aJ != 0 {
		O = be
		bp = s
		goto bA
	}
	dY = base.I64_extend_i32_s(be>>1) * 1000000000
	hV = base.B2i32(2147483647 < uint64(dY+1073741824))
	if hV != 0 {
		eU = hV
		bo = dY
		goto bx
	}
	hW = 1
	Y = base.I32_wrap_i64(dY)<<(uint(hW)%32) | hW
	dr = aJ
	aM = dY
	goto p
by:
	hX = 0
	pF = m.G1
	if pF == 2 {
		goto fQ
	}
	al = bo
	hY = hX
	iM = 0
fR:
	pL = m.G1
	if pL == 2 {
		goto fS
	}
	hZ = hX
fT:
	pS = m.G1
	if pS == 0 {
		goto fU
	}
	do = hY
	aa = iM
fV:
	pU = m.G1
	h1 = 0
	if base.B2i32(pU == h1)|base.B2i32(hZ == h1) != 0 {
		goto fW
	}
	U = do
fX:
	pX = m.G1
	if pX == 0 {
		goto fY
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	p9 = m.G1
	if p9 == 1 {
		g = eU
		h = aJ
		i = C
		j = D
		k = F
		l = I
		n = T
		o = A
		p = z
		q = v
		t = bo
		r = 14
		goto a
	}
	eY = eX
	goto bz
fQ:
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI - 20
	pJ = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(pJ)))
	sr = *(*int64)(unsafe.Add(a, uint32(eV)))
	ss = *(*int64)(unsafe.Add(a, uint32(eV)+12))
	pK = *(*int32)(unsafe.Add(a, uint32(eV)+8))
	al = sr
	hY = pK
	iM = ss
	goto fR
fZ:
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = 0
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 + 4
	p5 = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int64)(unsafe.Add(a, uint32(eW))) = al
	*(*int32)(unsafe.Add(a, uint32(eW)+8)) = do
	*(*int64)(unsafe.Add(a, uint32(eW)+12)) = aa
	p6 = m.G2
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = p8 + 20
	eX = 0
	goto r
fS:
	pM = m.G2
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = pO - 4
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	hZ = pR
	goto fT
fU:
	if !(uint64(al+1073741824) <= 2147483647) {
		iN = al >> 63
		pT = *(*int32)(unsafe.Add(a, _consts[49]))
		do = pT
		aa = iN ^ al - iN
		goto fV
	}
	h0 = 1
	eX = base.I32_wrap_i64(al)<<(uint(h0)%32) | h0
	goto r
fW:
	h2 = 1
	m.StepsLeft = b - 1
	pV = Fn4186(m, do, 2, h2)
	a = m.M
	b = m.StepsLeft
	pW = m.G1
	if pW == h2 {
		goto fZ
	}
	U = pV
	goto fX
fY:
	h3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if h3&16384 != 0 {
		goto f0
	}
	pY = *(*int32)(unsafe.Add(a, uint32(U+16)))
	*(*int64)(unsafe.Add(a, uint32(pY))) = aa
	if 4294967296 <= uint64(aa) {
		goto f1
	}
	h6 = base.B2i32(base.I32_wrap_i64(aa) != 0)
f2:
	*(*int32)(unsafe.Add(a, uint32(U+12))) = h6
f3:
	if al < 0 {
		goto f4
	}
f5:
	eX = U
	goto r
f0:
	*(*int64)(unsafe.Add(a, uint32(U+12))) = aa
	if base.I32_wrap_i64(aa) != 0 {
		goto f6
	}
	h4 = 0
f7:
	if 4294967296 <= uint64(aa) {
		goto f8
	}
	h5 = h4
f9:
	*(*int32)(unsafe.Add(a, uint32(U))) = h3&-16744449 | h5
	goto f3
f6:
	h4 = 32768
	goto f7
f8:
	h5 = 65536
	goto f9
f1:
	h6 = 2
	goto f2
f4:
	pZ = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = pZ & -8193
	goto f5
bB:
	dp = aJ
	goto bC
bD:
	if dp != 0 {
		aK = O
		bf = dp
		goto q
	}
	h7 = O & 2
	if h7 != 0 {
		aK = O
		bf = h7
		goto q
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(O)))
	h9 = base.B2i32(h8&31 != 10)
	if h8&31 != 10 {
		aK = O
		bf = h9
		goto q
	}
	dq = h9
	goto bE
bF:
	m.StepsLeft = b - 1
	qe = Fn4266(m, O, 2000000001)
	a = m.M
	b = m.StepsLeft
	qf = m.G1
	if qf == 1 {
		g = O
		h = dq
		i = C
		j = D
		k = F
		l = I
		n = T
		o = A
		p = z
		q = v
		t = bp
		r = 15
		goto a
	}
	eZ = qe
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(L))) = 2000000001
	goto bI
bJ:
	ia = 1
	m.StepsLeft = b - 1
	qj = Fn10846(m, aK, 42, ia, L)
	a = m.M
	b = m.StepsLeft
	qk = m.G1
	if qk == ia {
		g = aK
		h = bf
		i = C
		j = D
		k = F
		l = I
		n = T
		o = A
		p = z
		q = v
		t = bp
		r = 16
		goto a
	}
	ib = qj
	goto bK
bL:
	ds = dr
	goto bM
bN:
	if ds != 0 {
		ig = ds
		ih = C
		ii = D
		goto J
	}
	e0 = Y >> 1
	ic = 1000000
	dt = base.I32_div_s(e0, ic)
	du = dt * ic
	id = base.B2i32(e0 != du)
	if e0 != du {
		ig = id
		ih = du
		ii = dt
		goto J
	}
	ie = 1
	fc = id
	fd = du
	fe = dt
	K = dt<<(uint(ie)%32) | ie
	goto bR
J:
	e1 = ig
	e2 = ih
	e3 = ii
	goto bO
bP:
	e4 = 0
	qo = m.G1
	if qo == 2 {
		goto ga
	}
	J = Y
	Z = 2000001
	ij = e4
	ik = e4
gb:
	qx = m.G1
	if qx == 2 {
		goto gc
	}
	bg = e4
gd:
	qE = m.G1
	if qE == 0 {
		goto ge
	}
	dw = ij
	dx = ik
gf:
	qG = m.G1
	if qG == 0 {
		goto gg
	}
	e6 = dw
gh:
	qH = m.G1
	io = 0
	if base.B2i32(qH == io)|base.B2i32(bg == io) != 0 {
		goto gi
	}
	e7 = Z
gj:
	qK = m.G1
	if qK == 0 {
		fb = e7
		goto K
	}
	P = e7
	dy = e6
s:
	qL = m.G1
	if qL != 0 {
		goto gk
	}
	bh = base.B2i32(P == 0)
gl:
	qM = m.G1
	if qM == 0 {
		goto gm
	}
	dz = P
gn:
	qO = m.G1
	if base.B2i32(qO == 0)|base.B2i32(bg == 1) != 0 {
		goto gp
	}
	e9 = dz
gq:
	qR = m.G1
	if qR == 0 {
		fb = e9
		goto K
	}
	aj = e9
t:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(bg == 2) != 0 {
		goto gr
	}
	fa = J
gs:
	qV = m.G1
	if base.B2i32(qV == 0)|base.B2i32(bg == 3) != 0 {
		goto gt
	}
	ip = aj
gu:
	fb = ip
K:
	qY = m.G1
	if qY == 0 {
		goto gv
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	q8 = m.G1
	if q8 == 1 {
		g = Y
		h = e1
		i = e2
		j = e3
		k = F
		l = I
		n = T
		o = A
		p = z
		q = v
		t = aM
		r = 17
		goto a
	}
	ir = iq
	goto bQ
ga:
	qp = m.G2
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = qr - 16
	qs = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(qs)))
	qt = *(*int32)(unsafe.Add(a, uint32(dv)))
	qu = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	qv = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	qw = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	J = qt
	Z = qw
	ij = qu
	ik = qv
	goto gb
h:
	qZ = m.G2
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = dD
	q1 = m.G2
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q3 + 4
	q4 = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dA
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(dE)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(dE)+12)) = dx
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 + 16
	iq = 0
	goto L
gc:
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA - 4
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	bg = qD
	goto gd
ge:
	qF = m.G0
	e5 = qF - 16
	m.G0 = e5
	*(*int32)(unsafe.Add(a, uint32(e5)+12)) = Z
	dw = base.B2i32(J == 0)
	dx = e5
	goto gf
gg:
	if dw != 0 {
		P = Z
		dy = dw
		goto s
	}
	il = J & 3
	if il != 0 {
		P = Z
		dy = il
		goto s
	}
	im = *(*int32)(unsafe.Add(a, uint32(J)))
	in = base.B2i32(im&31 != 14)
	if im&31 != 14 {
		P = Z
		dy = in
		goto s
	}
	e6 = in
	goto gh
gi:
	m.StepsLeft = b - 1
	qI = Fn4496(m, J, Z)
	a = m.M
	b = m.StepsLeft
	qJ = m.G1
	if qJ == 1 {
		dA = J
		dB = Z
		dC = e6
		dD = 0
		goto h
	}
	e7 = qI
	goto gj
gk:
	bh = dy
	goto gl
gm:
	if bh != 0 {
		aj = P
		goto t
	}
	if P&3 != 0 {
		aj = P
		goto t
	}
	qN = *(*int32)(unsafe.Add(a, uint32(P)))
	if qN&31 != 4 {
		aj = P
		goto t
	}
	dz = dx + 12
	goto gn
gp:
	e8 = 1
	m.StepsLeft = b - 1
	qP = Fn10965(m, J, 3729, e8, dz)
	a = m.M
	b = m.StepsLeft
	qQ = m.G1
	if qQ == e8 {
		dA = J
		dB = dz
		dC = bh
		dD = e8
		goto h
	}
	e9 = qP
	goto gq
gr:
	m.StepsLeft = b - 1
	qT = Fn7632(m, J, 15, 25241590, 25221014)
	a = m.M
	b = m.StepsLeft
	qU = m.G1
	if qU == 1 {
		dA = J
		dB = aj
		dC = bh
		dD = 2
		goto h
	}
	fa = qT
	goto gs
gt:
	m.StepsLeft = b - 1
	qW = Fn8639(m, fa, aj)
	a = m.M
	b = m.StepsLeft
	qX = m.G1
	if qX == 1 {
		dA = fa
		dB = aj
		dC = bh
		dD = 3
		goto h
	}
	ip = qW
	goto gu
gv:
	m.G0 = dx + 16
	iq = fb
	goto L
bS:
	if K == 0 {
		aL = K
		goto i
	}
	if K&3 != 0 {
		aL = K
		goto i
	}
	ra = *(*int32)(unsafe.Add(a, uint32(K)))
	if ra&31 != 15 {
		aL = K
		goto i
	}
	rb = *(*int32)(unsafe.Add(a, uint32(K+16)))
	if rb != 3 {
		aL = K
		goto i
	}
	rc = *(*int32)(unsafe.Add(a, uint32(K+12)))
	aL = rc
i:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aL
	bm = aL
	dG = fc
	dH = fd
	dI = fe
	dJ = I
	dK = T
	dZ = aM
	goto v
bT:
	if ak != 2 {
		bl = w + 20
		dF = L + 12
		goto bU
	}
	is = w + 20
	re = int32(*(*uint16)(unsafe.Add(a, uint32(is))))
	it = re & 65472
	*(*uint16)(unsafe.Add(a, uint32(is))) = uint16(it)
	bm = 1
	dG = it
	dH = bi
	dI = bj
	dJ = bk
	dK = ak
	dZ = bq
	goto v
bV:
	m.StepsLeft = b - 1
	rg = Fn10437(m, ak, dF)
	a = m.M
	b = m.StepsLeft
	rh = m.G1
	if rh == 1 {
		g = bl
		h = dF
		i = bi
		j = bj
		k = F
		l = bk
		n = ak
		o = A
		p = z
		q = v
		t = bq
		r = 18
		goto a
	}
	fh = rg
	goto bW
bX:
	rj = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	rk = rj&65472 | fh
	*(*uint16)(unsafe.Add(a, uint32(bl))) = uint16(rk)
	rl = *(*int32)(unsafe.Add(a, uint32(L)+12))
	iu = rl
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(w+4))) = bm
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn10449(m, w)
	a = m.M
	b = m.StepsLeft
	ro = m.G1
	if ro == 1 {
		g = bm
		h = dG
		i = dH
		j = dI
		k = F
		l = dJ
		n = dK
		o = A
		p = z
		q = v
		t = dZ
		r = 19
		goto a
	}
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = L + 12
	m.G0 = L + 16
	m.StepsLeft = b
	return
b4:
	rr = m.G1
	if rr == 2 {
		goto gw
	}
	dU = bn
	fj = 1
	fk = 8
gx:
	rz = m.G1
	if rz == 2 {
		goto gy
	}
	fl = 0
gz:
	rG = m.G1
	iv = 0
	if base.B2i32(rG == iv)|base.B2i32(fl == iv) != 0 {
		goto gA
	}
	fm = dU
gB:
	rJ = m.G1
	if base.B2i32(rJ == 0)|base.B2i32(fl == 1) != 0 {
		goto gC
	}
gD:
	rL = m.G1
	if rL == 0 {
		goto gE
	}
gF:
	rV = m.G1
	if rV == 1 {
		g = bn
		h = dL
		i = dM
		j = dN
		k = dO
		l = dP
		n = dQ
		o = dR
		p = dS
		q = dT
		t = d0
		r = 20
		goto a
	}
	goto b5
gw:
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru - 12
	rv = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(rv)))
	rw = *(*int32)(unsafe.Add(a, uint32(fi)))
	rx = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	ry = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	dU = rw
	fj = rx
	fk = ry
	goto gx
M:
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = iy
	rO = m.G2
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = rQ + 4
	rR = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = ix
	*(*int32)(unsafe.Add(a, uint32(fn)+4)) = fj
	*(*int32)(unsafe.Add(a, uint32(fn)+8)) = fk
	rS = m.G2
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rS))) = rU + 12
	goto gF
gy:
	rA = m.G2
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = rC - 4
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	fl = rF
	goto gz
gA:
	m.StepsLeft = b - 1
	rH = Fn10812(m, dU, fj, fk)
	a = m.M
	b = m.StepsLeft
	rI = m.G1
	if rI == 1 {
		ix = dU
		iy = 0
		goto M
	}
	fm = rH
	goto gB
gC:
	m.StepsLeft = b - 1
	Fn5222(m, fm)
	a = m.M
	b = m.StepsLeft
	iw = 1
	rK = m.G1
	if rK == iw {
		ix = fm
		iy = iw
		goto M
	}
	goto gD
gE:
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	rY = *(*int32)(unsafe.Add(a, _consts[27]))
	dV = rY
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn5048(m, dV, 25273937, 0)
	a = m.M
	b = m.StepsLeft
	r0 = m.G1
	if r0 == 1 {
		g = dV
		h = fo
		i = fp
		j = fq
		k = fr
		l = fs
		n = ft
		o = fu
		p = fv
		q = fw
		t = fQ
		r = 21
		goto a
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	r3 = *(*int32)(unsafe.Add(a, _consts[27]))
	dW = r3
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn5048(m, dW, 25273937, 0)
	a = m.M
	b = m.StepsLeft
	r5 = m.G1
	if r5 == 1 {
		g = dW
		h = fx
		i = fy
		j = fz
		k = fA
		l = fB
		n = fC
		o = fD
		p = fE
		q = fF
		t = fR
		r = 22
		goto a
	}
	goto ch
ci:
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	r8 = *(*int32)(unsafe.Add(a, _consts[27]))
	dX = r8
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn5048(m, dX, 25273937, 0)
	a = m.M
	b = m.StepsLeft
	sa = m.G1
	if sa == 1 {
		g = dX
		h = fG
		i = fH
		j = fI
		k = fJ
		l = fK
		n = fL
		o = fM
		p = fN
		q = fO
		t = fS
		r = 23
		goto a
	}
	goto cn
co:
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	sd = *(*int32)(unsafe.Add(a, _consts[27]))
	fP = sd
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn5048(m, fP, 25273937, 0)
	a = m.M
	b = m.StepsLeft
	sf = m.G1
	if sf == 1 {
		g = fP
		h = iD
		i = iE
		j = iF
		k = iG
		l = iH
		n = iI
		o = iJ
		p = iK
		q = iL
		t = iO
		r = 24
		goto a
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, en, eo, ep, eq, er, G, es, et, eu, ev, ew, ex, ey, ez, o int32
	var d, c, bL, cU, cV, w, cW, eA, eB, eC, eD, eE, eF, eG, e, eH int32
	var eI, cX, bM, eJ, eK, H, aT, q, eL, eM, X, eN, cY, eO, cZ, eP int32
	var eQ, bN, eR, Y, eS, eT, bO, c0, eU, eV, eW, Z, bP, eX, c1, eY int32
	var eZ, c2, e0, bQ, e1, aa, e2, e3, S, e4, e5, aU, e6, bR, c3, c4 int32
	var bS, bT, aV, e7, e8, e9, T, fa, bU, c5, ab, fb, fc, aW, aX, aY int32
	var ac, fd, c6, fe, ff, fg, fh, fi, ad, fj, fk, fl, fm, fn, aZ, bV int32
	var bW, bX, bY, fo, fp, fq, fr, fs, ft, fu, fv, c7, c8, fw, fx, c9 int32
	var fy, fz, fA, fB, fC, fD, fE, ae, fF, fG, fH, da, fI, af, fJ, db int32
	var dc, x, u, n, y, fK, fL, fM, fN, fO, bZ, b0, ag, a0, fP, dd int32
	var fQ, fR, fS, ah, fT, fU, fV, fW, fX, ai, fY, fZ, f0, f1, f2, C int32
	var aj, ak, de, df, f3, f4, f5, f6, f7, f8, f9, a1, ga, gb, dg, U int32
	var al, gc, gd, dh, di, b1, am, an, ge, a2, b2, b3, gf, dj, gg, gh int32
	var dk, gi, dl, gj, a3, gk, ao, ap, aq, gl, dm, gm, gn, dn, do, dp int32
	var gp, gq, gr, b4, gs, gt, gu, b5, b6, b7, b8, gv, gw, gx, gy, gz int32
	var gA, ar, gB, gC, gD, dq, gE, r, gF, dr, a4, b9, gG, gH, gI, ds int32
	var K, a5, gJ, gK, ca, cb, gL, gM, a6, gN, dt, du, a7, a8, gO, a9 int32
	var gP, dv, gQ, dw, gR, dx, as, ba, gS, cc, cd, gT, gU, ce, gV, dy int32
	var at, bb, gW, cf, cg, gX, gY, ch, gZ, dz, au, bc, g0, ci, cj, g1 int32
	var g2, ck, g3, dA, av, bd, g4, g5, g6, g7, cl, g8, dB, cm, z, g9 int32
	var ha, hb, aw, hc, dC, hd, he, hf, I, hg, hh, hi, be, L, bf, hj int32
	var dD, hk, hl, hm, hn, ho, ax, hp, hq, hr, hs, ht, bg, cn, co, cp int32
	var cq, hu, hv, hw, hx, hy, hz, hA, hB, dE, dF, hC, hD, dG, hE, hF int32
	var hG, hH, hI, hJ, hK, ay, hL, hM, hN, dH, hO, N, hP, dI, bh, hQ int32
	var hR, hS, bi, hT, dJ, bj, bk, bl, bm, bn, hU, dK, hV, hW, hX, hY int32
	var hZ, dL, h0, h1, cr, dM, h2, h3, h4, h5, h6, h7, h8, dN, h9, ia int32
	var cs, ib, ct, cu, ic, dO, id, ie, ig, ih, ii, ij, ik, il, dP, im int32
	var in, io, ip, iq, bo, cv, az, cw, cx, ir, cy, bp, is, it, iu, dQ int32
	var v, dR, p, s, bq, t, iv, br, iw, bs, ix, iy, iz, dS, O, bt int32
	var iA, iB, cz, cA, iC, iD, bu, iE, iF, iG, dT, dU, bv, D, iH, dV int32
	var cB, iI, dW, iJ, dX, iK, dY, aA, bw, iL, cC, cD, iM, iN, cE, iO int32
	var dZ, aB, bx, iP, cF, cG, iQ, iR, cH, iS, d0, aC, by, iT, cI, cJ int32
	var iU, iV, cK, iW, d1, aD, bz, iX, cL, cM, iY, iZ, cN, i0, cO, i1 int32
	var d2, E, d3, d4, i2, d5, i3, i4, d6, A, aE, i5, d7, i6, i7, i8 int32
	var bA, i9, ja, jb, d8, P, V, jc, jd, je, jf, d9, jg, jh, ji, jj int32
	var jk, cP, jl, jm, jn, B, bB, cQ, jo, jp, jq, jr, js, jt, ju, W int32
	var jv, ea, jw, jx, F, jy, aF, jz, cR, aG, jA, eb, jB, ec, jC, jD int32
	var jE, jF, aH, jG, ed, jH, jI, bC, jJ, jK, jL, jM, bD, jN, jO, jP int32
	var aI, aJ, aK, jQ, jR, jS, jT, jU, jV, cS, jW, jX, jY, ee, jZ, cT int32
	var j0, bE, aL, j1, j2, j3, ef, Q, aM, j4, j5, j6, j7, j8, j9, aN int32
	var aO, aP, aQ, aR, aS, ka, bF, bG, bH, bI, bJ, bK, kb, kc, kd, f int32
	var g, h, i, j, k, l, ke, kf, kg, kh, ki, kj, J, kk, kl, km int32
	var eg, eh, kn, ko, kp, kq, ei, ej, kr, ks, ek, el, em int64
	_ = j8
	R = 0
	en = m.G1
	if en == 2 {
		goto D
	}
	o = l0
	d = l1
	c = l2
	bL = R
	cU = R
	cV = R
	w = R
	cW = R
E:
	eA = m.G1
	if eA == 2 {
		goto F
	}
	e = R
G:
	eH = m.G1
	if eH == 0 {
		goto H
	}
	H = cU
	aT = cV
	q = cW
I:
	eL = m.G1
	if eL == 0 {
		goto J
	}
	X = bL
K:
	eN = m.G1
	if X != 0 {
		goto L
	}
	cY = 1
M:
	if cY != 0 {
		goto N
	}
	Y = X
O:
	eS = m.G1
	if eS == 0 {
		goto P
	}
	Z = Y
	bP = aT
Q:
	eX = m.G1
	if Z != 0 {
		goto R
	}
	c1 = 1
S:
	if c1 != 0 {
		goto T
	}
	aa = Z
U:
	e2 = m.G1
	if e2 == 0 {
		goto V
	}
	bS = aa
	bT = H
	aV = bP
W:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(e == 2) != 0 {
		goto X
	}
	T = bT
Y:
	fa = m.G1
	if fa == 0 {
		goto Z
	}
	aW = bS
	aX = T
	aY = aV
	ac = w
aa:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(e == 3) != 0 {
		goto ab
	}
	af = aY
ac:
	fJ = m.G1
	if fJ == 0 {
		goto ad
	}
	dc = aW
ae:
	x = dc
	u = aX
	n = af
	y = ac
b:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(e == 4) != 0 {
		goto af
	}
ag:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(e == 5) != 0 {
		goto ah
	}
ai:
	fO = m.G1
	if fO == 0 {
		goto aj
	}
	ag = x
	a0 = y
ak:
	fP = m.G1
	if ag != 0 {
		goto al
	}
	dd = 1
am:
	if dd != 0 {
		goto an
	}
ao:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(e == 7) != 0 {
		goto ap
	}
	r = ag
aq:
	gF = m.G1
	if gF == 0 {
		goto ar
	}
	a4 = u
	b9 = a0
as:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(e == 8) != 0 {
		goto at
	}
au:
	gI = m.G1
	if gI == 0 {
		goto av
	}
	K = a4
	a5 = b9
aw:
	gJ = m.G1
	if gJ == 0 {
		goto ax
	}
	cb = a5
ay:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(e == 9) != 0 {
		goto az
	}
aA:
	a6 = cb
h:
	gN = m.G1
	if gN == 0 {
		goto aB
	}
	a7 = K
	a8 = a6
aC:
	gO = m.G1
	if gO == 0 {
		goto aD
	}
	a9 = a7
aE:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(e == 10) != 0 {
		goto aF
	}
aG:
	dw = a9
aH:
	gR = m.G1
	if gR == 0 {
		goto aI
	}
	as = dw
	ba = a8
aJ:
	gS = m.G1
	if gS == 0 {
		goto aK
	}
	cd = ba
aL:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(e == 11) != 0 {
		goto aM
	}
aN:
	ce = cd
p:
	gV = m.G1
	if gV == 0 {
		goto aO
	}
	at = as
	bb = ce
aP:
	gW = m.G1
	if gW == 0 {
		goto aQ
	}
	cg = bb
aR:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(e == 12) != 0 {
		goto aS
	}
aT:
	ch = cg
q:
	gZ = m.G1
	if gZ == 0 {
		goto aU
	}
	au = at
	bc = ch
aV:
	g0 = m.G1
	if g0 == 0 {
		goto aW
	}
	cj = bc
aX:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(e == 13) != 0 {
		goto aY
	}
aZ:
	ck = cj
r:
	g3 = m.G1
	if g3 == 0 {
		goto a0
	}
	av = au
	bd = ck
a1:
	g4 = m.G1
	if g4 == 0 {
		goto a2
	}
a3:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(e == 14) != 0 {
		goto a4
	}
i:
	g7 = m.G1
	if g7 == 0 {
		goto a5
	}
	cm = av
	z = bd
a6:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(e == 15) != 0 {
		goto a7
	}
	aw = cm
a8:
	hc = m.G1
	if aw != 0 {
		goto a9
	}
	dC = 1
ba:
	if dC == 0 {
		aN = d
		aO = c
		aP = r
		aQ = aw
		aR = n
		aS = z
		goto d
	}
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(e == 16) != 0 {
		goto bb
	}
	I = aw
bc:
	hg = m.G1
	if hg == 0 {
		goto bd
	}
	be = d
	L = r
	bf = n
be:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(e == 17) != 0 {
		goto bf
	}
	N = be
bg:
	hP = m.G1
	if hP == 0 {
		goto bh
	}
	bh = bf
bi:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(e == 18) != 0 {
		goto bj
	}
	bi = N
bk:
	hT = m.G1
	if bi != 0 {
		goto bl
	}
	dJ = 1
bm:
	if dJ == 0 {
		aN = bi
		aO = c
		aP = L
		aQ = I
		aR = bh
		aS = z
		goto d
	}
	bj = bi
	bk = L
	bl = I
	bm = bh
	bn = z
s:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(e == 19) != 0 {
		goto bn
	}
bo:
	iq = m.G1
	if iq == 0 {
		goto bp
	}
	bo = bj
	cv = bk
	az = bl
	cw = bm
	cx = bn
bq:
	ir = m.G1
	if ir == 0 {
		goto br
	}
	bp = c
bs:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(e == 20) != 0 {
		goto bt
	}
	dQ = bp
bu:
	v = bo
	dR = dQ
	p = cv
	s = az
	bq = cw
	t = cx
bv:
	iv = m.G1
	if iv != 0 {
		goto bw
	}
	br = base.B2i32(s != 10)
bx:
	iw = m.G1
	if iw == 0 {
		goto by
	}
	bs = br
bz:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(e == 21) != 0 {
		goto bA
	}
bB:
	iz = m.G1
	if iz == 0 {
		goto bC
	}
	O = bs
	bt = bq
bD:
	iA = m.G1
	if iA == 0 {
		goto bE
	}
	cA = bt
bF:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(e == 22) != 0 {
		goto bG
	}
bH:
	bu = cA
j:
	iE = m.G1
	if iE == 0 {
		goto bI
	}
	bv = O
	D = bu
bJ:
	iH = m.G1
	if iH == 0 {
		goto bK
	}
	cB = bv
bL:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(e == 23) != 0 {
		goto bM
	}
bN:
	dX = cB
bO:
	iK = m.G1
	if iK == 0 {
		goto bP
	}
	aA = v
	bw = dX
bQ:
	iL = m.G1
	if iL == 0 {
		goto bR
	}
	cD = bw
bS:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(e == 24) != 0 {
		goto bT
	}
bU:
	cE = cD
t:
	iO = m.G1
	if iO == 0 {
		goto bV
	}
	aB = aA
	bx = cE
bW:
	iP = m.G1
	if iP == 0 {
		goto bX
	}
	cG = bx
bY:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(e == 25) != 0 {
		goto bZ
	}
b0:
	cH = cG
u:
	iS = m.G1
	if iS == 0 {
		goto b1
	}
	aC = aB
	by = cH
b2:
	iT = m.G1
	if iT == 0 {
		goto b3
	}
	cJ = by
b4:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(e == 26) != 0 {
		goto b5
	}
b6:
	cK = cJ
v:
	iW = m.G1
	if iW == 0 {
		goto b7
	}
	aD = aC
	bz = cK
b8:
	iX = m.G1
	if iX == 0 {
		goto b9
	}
	cM = bz
ca:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(e == 27) != 0 {
		goto cb
	}
cc:
	cN = cM
w:
	i0 = m.G1
	if i0 == 0 {
		goto cd
	}
	E = aD
	d3 = cN
	d4 = D
ce:
	i2 = m.G1
	if i2 == 0 {
		goto cf
	}
	A = d3
	aE = d4
cg:
	i5 = m.G1
	if aE != 0 {
		goto ch
	}
	d7 = 1
ci:
	if d7 != 0 {
		goto cj
	}
	bE = E
	aL = aE
ck:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(e == 32) != 0 {
		goto cl
	}
cm:
	j3 = m.G1
	if j3 == 0 {
		goto cn
	}
	Q = bE
	aM = A
co:
	j4 = m.G1
	if j4 == 0 {
		goto cp
	}
cq:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(e == 33) != 0 {
		goto cr
	}
e:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(e == 34) != 0 {
		goto cs
	}
ct:
	aN = Q
	aO = aM
	aP = p
	aQ = s
	aR = aL
	aS = t
d:
	ka = m.G1
	if ka == 0 {
		goto cu
	}
	bF = aN
	bG = aO
	bH = aP
	bI = aQ
	bJ = aR
	bK = aS
k:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(e == 35) != 0 {
		goto cv
	}
cw:
	kd = m.G1
	if kd == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 32
	er = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(G)))
	et = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(G)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(G)+24))
	ey = *(*int32)(unsafe.Add(a, uint32(G)+28))
	ez = *(*int32)(unsafe.Add(a, uint32(G)+4))
	o = es
	d = ez
	c = et
	bL = eu
	cU = ew
	cV = ev
	w = ex
	cW = ey
	goto E
a:
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = l
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 4
	kj = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(J))) = o
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = q
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 32
	m.StepsLeft = b
	return 0
F:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	e = eG
	goto G
H:
	eI = m.G0
	cX = eI + -64
	m.G0 = cX
	bM = 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bM
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	eK = eJ | 1536
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(eK)
	H = bM
	aT = base.B2i32(c != bM)
	q = cX
	goto I
J:
	if aT != 0 {
		eM = *(*int32)(unsafe.Add(a, _consts[50]))
		X = eM
		goto K
	}
	x = bL
	u = H
	n = 2
	y = w
	goto b
L:
	cY = eN
	goto M
N:
	eO = m.G1
	cZ = 0
	if base.B2i32(eO == cZ)|base.B2i32(e == cZ) != 0 {
		goto cy
	}
	bN = X
cz:
	eR = m.G1
	if eR == 0 {
		goto cA
	}
cB:
	Y = bN
	goto O
cy:
	m.StepsLeft = b - 1
	eP = Fn9958(m, 25176084, 3)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		f = d
		g = c
		h = X
		i = H
		j = aT
		k = w
		l = 0
		goto a
	}
	bN = eP
	goto cz
cA:
	*(*int32)(unsafe.Add(a, _consts[50])) = bN
	goto cB
P:
	if Y&1 != 0 {
		goto cC
	}
	m.StepsLeft = b - 1
	eT = Fn9966(m, Y)
	a = m.M
	b = m.StepsLeft
	bO = eT
cD:
	c0 = base.B2i32(bO != c)
	if c0 == 0 {
		goto cE
	}
	eW = *(*int32)(unsafe.Add(a, _consts[51]))
	Z = eW
	bP = c0
	goto Q
cC:
	bO = Y<<8 | 14
	goto cD
cE:
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	eV = eU&63999 | 512
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(eV)
	x = bO
	u = H
	n = 2
	y = w
	goto b
R:
	c1 = eX
	goto S
T:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(e == 1) != 0 {
		goto cF
	}
	bQ = Z
cG:
	e1 = m.G1
	if e1 == 0 {
		goto cH
	}
cI:
	aa = bQ
	goto U
cF:
	m.StepsLeft = b - 1
	eZ = Fn9958(m, 25281270, 3)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	e0 = m.G1
	if e0 == c2 {
		f = d
		g = c
		h = Z
		i = H
		j = bP
		k = w
		l = c2
		goto a
	}
	bQ = eZ
	goto cG
cH:
	*(*int32)(unsafe.Add(a, _consts[51])) = bQ
	goto cI
V:
	if aa&1 != 0 {
		goto cJ
	}
	m.StepsLeft = b - 1
	e3 = Fn9966(m, aa)
	a = m.M
	b = m.StepsLeft
	S = e3
cK:
	if c == S {
		goto cL
	}
	if c&1 != 0 {
		c3 = S
		c4 = H
		goto x
	}
	aU = 2
	if c == 0 {
		goto cM
	}
	if c&2 != 0 {
		goto cN
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = e6&31 - 5
	switch bR {
	case 0, 5:
		c3 = bR
		c4 = aU
		goto x
	default:
		x = bR
		u = aU
		n = c
		y = w
		goto b
	}
cJ:
	S = aa<<8 | 14
	goto cK
cL:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	e5 = e4 & 63999
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(e5)
	x = S
	u = H
	n = 2
	y = w
	goto b
x:
	bS = c3
	bT = c4
	aV = 2
	goto W
cM:
	x = S
	u = aU
	n = c
	y = w
	goto b
cN:
	x = S
	u = aU
	n = c
	y = w
	goto b
X:
	m.StepsLeft = b - 1
	e8 = Fn10336(m, c)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		f = d
		g = c
		h = bS
		i = bT
		j = aV
		k = w
		l = 2
		goto a
	}
	T = e8
	goto Y
Z:
	if T != 2 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = c
	if o == 0 {
		goto y
	}
	if o&3 != 0 {
		goto y
	}
	ab = o + 4
f:
	fb = *(*int32)(unsafe.Add(a, uint32(ab)))
	fc = *(*int32)(unsafe.Add(a, _consts[52]))
	aW = fc
	aX = 2
	aY = fb
	ac = q + 60
	goto aa
cO:
	if T == 10 {
		goto cP
	}
	bU = T
cQ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bU
	x = bU
	u = T
	n = aV
	y = w
	goto b
cP:
	bU = 1
	goto cQ
y:
	switch o {
	case 0:
		ab = 28506500
		goto f
	default:
	case 2:
		goto cR
	case 6:
		goto cS
	}
	if o&1 != 0 {
		goto cT
	}
	c5 = 28507996
cU:
	ab = c5
	goto f
cS:
	ab = 28506496
	goto f
cR:
	ab = 28506492
	goto f
cT:
	c5 = 28506428
	goto cU
ab:
	c6 = 2
	fe = m.G1
	if fe == c6 {
		goto cV
	}
	aZ = aY
	bV = aW
	bW = 1
	bX = ac
	bY = c6
cW:
	fo = m.G1
	fp = m.G1
	if fp == 2 {
		goto cX
	}
	c7 = 0
cY:
	if base.B2i32(fo == 0)|base.B2i32(c7 == 0) != 0 {
		goto cZ
	}
	c9 = aZ
c0:
	fy = m.G1
	if fy == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	fI = m.G1
	if fI == 1 {
		f = d
		g = c
		h = aW
		i = aX
		j = aY
		k = ac
		l = 3
		goto a
	}
	af = da
	goto ac
cV:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 20
	fi = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(ad)))
	fk = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	aZ = fj
	bV = fk
	bW = fl
	bX = fm
	bY = fn
	goto cW
c2:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = c8
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aZ
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = bY
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 20
	da = 0
	goto z
cX:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	c7 = fv
	goto cY
cZ:
	c8 = 0
	m.StepsLeft = b - 1
	fw = Fn10861(m, aZ, bV, bW, bX, bY, c8)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		goto c2
	}
	c9 = fw
	goto c0
c1:
	da = c9
	goto z
ad:
	db = base.B2i32(af == 2)
	if af == 2 {
		bj = d
		bk = db
		bl = aX
		bm = af
		bn = ac
		goto s
	}
	dc = db
	goto ae
af:
	m.StepsLeft = b - 1
	Fn10449(m, d)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		f = d
		g = c
		h = x
		i = u
		j = n
		k = y
		l = 4
		goto a
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn10454(m, d)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		f = d
		g = c
		h = x
		i = u
		j = n
		k = y
		l = 5
		goto a
	}
	goto ai
aj:
	if o == 0 {
		bF = d
		bG = c
		bH = x
		bI = u
		bJ = n
		bK = y
		goto k
	}
	if o&3 != 0 {
		bF = d
		bG = c
		bH = x
		bI = u
		bJ = n
		bK = y
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	b0 = bZ & 2048
	if b0 != 0 {
		bF = d
		bG = c
		bH = bZ
		bI = u
		bJ = n
		bK = b0
		goto k
	}
	ag = base.B2i32(bZ&16415 != 16389)
	a0 = b0
	goto ak
al:
	dd = fP
	goto am
an:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(e == 6) != 0 {
		goto c3
	}
c4:
	goto ao
c3:
	m.StepsLeft = b - 1
	Fn9529(m, o)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		f = d
		g = c
		h = ag
		i = u
		j = n
		k = a0
		l = 6
		goto a
	}
	goto c4
ap:
	ah = 0
	fT = m.G1
	if fT == 2 {
		goto c5
	}
	C = o
	aj = ah
	ak = ah
	de = ah
	df = ah
c6:
	f3 = m.G1
	if f3 == 2 {
		goto c7
	}
	a1 = ah
c8:
	ga = m.G1
	if ga == 0 {
		goto c9
	}
	U = de
	al = df
da:
	gc = m.G1
	if gc == 0 {
		goto db
	}
	b1 = aj
	am = ak
	an = U
dc:
	ge = m.G1
	if ge == 0 {
		goto dd
	}
	b3 = b1
de:
	gf = m.G1
	dj = 0
	if base.B2i32(gf == dj)|base.B2i32(a1 == dj) != 0 {
		goto df
	}
dg:
	gh = m.G1
	if gh == 0 {
		goto dh
	}
	dk = b3
di:
	gi = m.G1
	if gi == 0 {
		goto dj
	}
	ao = dk
	ap = am
	aq = an
l:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(a1 == 1) != 0 {
		goto dk
	}
dl:
	gn = m.G1
	if gn == 0 {
		goto dm
	}
	dn = ao
	do = ap
	dp = aq
dn:
	gp = m.G1
	if gp == 0 {
		goto do
	}
	b4 = dn
dp:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(a1 == 2) != 0 {
		goto dq
	}
dr:
	gu = m.G1
	if gu == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	gE = m.G1
	if gE == 1 {
		f = d
		g = c
		h = ag
		i = u
		j = n
		k = a0
		l = 7
		goto a
	}
	r = dq
	goto aq
c5:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 20
	fX = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(ai)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	C = fY
	aj = fZ
	ak = f2
	de = f0
	df = f1
	goto c6
m:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = b8
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = C
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = b6
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 20
	dq = 0
	goto A
c7:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	a1 = f9
	goto c8
c9:
	gb = m.G0
	dg = gb - 16
	m.G0 = dg
	U = base.B2i32(C == 0)
	al = dg
	goto da
db:
	if U != 0 {
		ao = aj
		ap = ak
		aq = U
		goto l
	}
	if C&3 != 0 {
		ao = aj
		ap = ak
		aq = U
		goto l
	}
	gd = *(*int32)(unsafe.Add(a, uint32(C)))
	if gd&31 != 12 {
		ao = aj
		ap = ak
		aq = U
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(C+16)))
	di = dh & -2
	b1 = di
	am = dh
	an = di
	goto dc
dd:
	a2 = b1
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 == 27867056 {
		dk = a2
		goto di
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(a2+52)))
	if b2 != 0 {
		a2 = b2
		goto dt
	}
	b3 = b2
	goto de
df:
	m.StepsLeft = b - 1
	Fn5088(m, an, 27867056)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		b5 = b3
		b6 = am
		b7 = an
		b8 = 0
		goto m
	}
	goto dg
dh:
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	dl = C + 20
	if am&1 == 0 {
		goto du
	}
	a3 = dl
dv:
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(a3+28))))
	if gk&14336 != 6144 {
		dn = a3
		do = am
		dp = an
		goto dn
	}
	m.G0 = al + 16
	dq = a3
	goto A
du:
	gj = *(*int32)(unsafe.Add(a, uint32(dl)))
	a3 = gj
	goto dv
dk:
	m.StepsLeft = b - 1
	Fn5089(m, C, 25267125)
	a = m.M
	b = m.StepsLeft
	dm = 1
	gm = m.G1
	if gm == dm {
		b5 = ao
		b6 = ap
		b7 = aq
		b8 = dm
		goto m
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
do:
	gq = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	gr = Fn7591(m, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al))) = gr
	b4 = gq
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn5048(m, b4, 25386486, al)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		b5 = b4
		b6 = do
		b7 = dp
		b8 = 2
		goto m
	}
	goto dr
ds:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	dr = base.B2i32(n == 2)
	if n == 2 {
		v = d
		dR = c
		p = r
		s = u
		bq = n
		t = dr
		goto bv
	}
	a4 = q + 48
	b9 = dr
	goto as
at:
	m.StepsLeft = b - 1
	Fn10410(m, a4, d)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		f = d
		g = c
		h = r
		i = a4
		j = n
		k = b9
		l = 8
		goto a
	}
	goto au
av:
	eg = *(*int64)(unsafe.Add(a, uint32(q)+48))
	*(*int64)(unsafe.Add(a, uint32(r))) = eg
	ds = base.I32_wrap_i64(eg)
	K = ds
	a5 = ds & 1
	goto aw
ax:
	if a5 != 0 {
		a6 = a5
		goto h
	}
	gK = base.B2i32(K == 0)
	if K == 0 {
		a6 = gK
		goto h
	}
	ca = K & 2
	if ca != 0 {
		a6 = ca
		goto h
	}
	cb = ca
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5618(m, o, K)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		f = d
		g = c
		h = r
		i = K
		j = n
		k = cb
		l = 9
		goto a
	}
	goto aA
aB:
	eh = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = eh
	kn = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = ko
	dt = base.I32_wrap_i64(eh)
	du = 6291456
	a7 = dt
	a8 = base.B2i32(dt&du != du)
	goto aC
aD:
	if a8 != 0 {
		dw = a7
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = a7 & -8126465
	a9 = q + 24
	goto aE
aF:
	dv = 1
	m.StepsLeft = b - 1
	Fn10448(m, a9, dv)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == dv {
		f = d
		g = c
		h = r
		i = a9
		j = n
		k = a8
		l = 10
		goto a
	}
	goto aG
aI:
	kp = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(r+24))) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(r+16))) = kq
	ei = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(r+8))) = ei
	dx = base.I32_wrap_i64(ei)
	as = dx
	ba = base.B2i32(dx == 0)
	goto aJ
aK:
	if ba != 0 {
		ce = ba
		goto p
	}
	cc = as & 3
	if cc != 0 {
		ce = cc
		goto p
	}
	cd = cc
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5618(m, o, as)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		f = d
		g = c
		h = r
		i = as
		j = n
		k = cd
		l = 11
		goto a
	}
	goto aN
aO:
	dy = *(*int32)(unsafe.Add(a, uint32(r+12)))
	at = dy
	bb = base.B2i32(dy == 0)
	goto aP
aQ:
	if bb != 0 {
		ch = bb
		goto q
	}
	cf = at & 3
	if cf != 0 {
		ch = cf
		goto q
	}
	cg = cf
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5618(m, o, at)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		f = d
		g = c
		h = r
		i = at
		j = n
		k = cg
		l = 12
		goto a
	}
	goto aT
aU:
	dz = *(*int32)(unsafe.Add(a, uint32(r+16)))
	au = dz
	bc = base.B2i32(dz == 0)
	goto aV
aW:
	if bc != 0 {
		ck = bc
		goto r
	}
	ci = au & 3
	if ci != 0 {
		ck = ci
		goto r
	}
	cj = ci
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5618(m, o, au)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		f = d
		g = c
		h = r
		i = au
		j = n
		k = cj
		l = 13
		goto a
	}
	goto aZ
a0:
	dA = *(*int32)(unsafe.Add(a, uint32(r+20)))
	av = dA
	bd = base.B2i32(dA == 0)
	goto a1
a2:
	if bd != 0 {
		goto i
	}
	if av&3 != 0 {
		goto i
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5618(m, o, av)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		f = d
		g = c
		h = r
		i = av
		j = n
		k = bd
		l = 14
		goto a
	}
	goto i
a5:
	cl = r + 28
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(cl))))
	dB = g8&34815 | 16384
	*(*uint16)(unsafe.Add(a, uint32(cl))) = uint16(dB)
	cm = cl
	z = dB
	goto a6
a7:
	m.StepsLeft = b - 1
	ha = Fn10335(m, n, o)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		f = d
		g = c
		h = r
		i = cm
		j = n
		k = z
		l = 15
		goto a
	}
	aw = ha
	goto a8
a9:
	dC = hc
	goto ba
bb:
	m.StepsLeft = b - 1
	he = Fn10336(m, n)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		f = d
		g = c
		h = r
		i = aw
		j = n
		k = z
		l = 16
		goto a
	}
	I = he
	goto bc
bd:
	if I != 2 {
		bo = d
		cv = r
		az = I
		cw = n
		cx = z
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = n
	hh = *(*int32)(unsafe.Add(a, _consts[52]))
	hi = *(*int32)(unsafe.Add(a, uint32(o+4)))
	be = hi
	L = q + 60
	bf = hh
	goto be
bf:
	dD = 2
	hk = m.G1
	if hk == dD {
		goto dw
	}
	bg = be
	cn = bf
	co = 1
	cp = L
	cq = dD
dx:
	hu = m.G1
	hv = m.G1
	if hv == 2 {
		goto dy
	}
	dE = 0
dz:
	if base.B2i32(hu == 0)|base.B2i32(dE == 0) != 0 {
		goto dA
	}
	dG = bg
dB:
	hE = m.G1
	if hE == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	hO = m.G1
	if hO == 1 {
		f = be
		g = c
		h = L
		i = I
		j = bf
		k = z
		l = 17
		goto a
	}
	N = dH
	goto bg
dw:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 20
	ho = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(ax)))
	hq = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	bg = hp
	cn = hq
	co = hr
	cp = hs
	cq = ht
	goto dx
dD:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = dF
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bg
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = cq
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 20
	dH = 0
	goto B
dy:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	dE = hB
	goto dz
dA:
	dF = 0
	m.StepsLeft = b - 1
	hC = Fn10861(m, bg, cn, co, cp, cq, dF)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		goto dD
	}
	dG = hC
	goto dB
dC:
	dH = dG
	goto B
bh:
	dI = base.B2i32(N == 2)
	if N == 2 {
		bj = N
		bk = L
		bl = I
		bm = dI
		bn = z
		goto s
	}
	bh = dI
	goto bi
bj:
	m.StepsLeft = b - 1
	hR = Fn10335(m, N, o)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		f = N
		g = c
		h = L
		i = I
		j = bh
		k = z
		l = 18
		goto a
	}
	bi = hR
	goto bk
bl:
	dJ = hT
	goto bm
bn:
	dK = 0
	hV = m.G1
	if hV == 2 {
		goto dE
	}
	cr = c
	dM = dK
dF:
	h2 = m.G1
	if h2 == 2 {
		goto dG
	}
	dN = dK
dH:
	h9 = m.G1
	if h9 == 0 {
		goto dI
	}
	ct = cr
	cu = dM
dJ:
	ic = m.G1
	dO = 0
	if base.B2i32(ic == dO)|base.B2i32(dN == dO) != 0 {
		goto dK
	}
dL:
	ie = m.G1
	if ie == 0 {
		goto dM
	}
dN:
	ip = m.G1
	if ip == 1 {
		f = bj
		g = c
		h = bk
		i = bl
		j = bm
		k = bn
		l = 19
		goto a
	}
	goto bo
dE:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 8
	hZ = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h0 = *(*int32)(unsafe.Add(a, uint32(dL)))
	h1 = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	cr = h0
	dM = h1
	goto dF
dO:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = 0
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = ct
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = cu
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 8
	goto dN
dG:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	dN = h8
	goto dH
dI:
	ia = m.G0
	cs = ia - 16
	m.G0 = cs
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr
	ib = *(*int32)(unsafe.Add(a, _consts[27]))
	ct = ib
	cu = cs
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn5048(m, ct, 25386808, cu)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		goto dO
	}
	goto dL
dM:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	if az == 10 {
		goto dP
	}
	cy = az
dQ:
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = cy
	bp = cy
	goto bs
dP:
	cy = 1
	goto dQ
bt:
	m.StepsLeft = b - 1
	it = Fn10338(m, bp)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		f = bo
		g = bp
		h = cv
		i = az
		j = cw
		k = cx
		l = 20
		goto a
	}
	dQ = it
	goto bu
bw:
	br = dR
	goto bx
by:
	if br != 0 {
		E = v
		d3 = br
		d4 = bq
		goto ce
	}
	bs = q + 16
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn10410(m, bs, v)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		f = v
		g = bs
		h = p
		i = s
		j = bq
		k = t
		l = 21
		goto a
	}
	goto bB
bC:
	ej = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(p))) = ej
	dS = base.I32_wrap_i64(ej)
	O = dS
	bt = dS & 1
	goto bD
bE:
	if bt != 0 {
		bu = bt
		goto j
	}
	iB = base.B2i32(O == 0)
	if O == 0 {
		bu = iB
		goto j
	}
	cz = O & 2
	if cz != 0 {
		bu = cz
		goto j
	}
	cA = cz
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn5618(m, o, O)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		f = v
		g = O
		h = p
		i = s
		j = cA
		k = t
		l = 22
		goto a
	}
	goto bH
bI:
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(v)+20)))
	iG = iF & 63999
	*(*uint16)(unsafe.Add(a, uint32(v)+20)) = uint16(iG)
	dT = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dU = 6291456
	bv = dT
	D = base.B2i32(dT&dU != dU)
	goto bJ
bK:
	if D != 0 {
		dX = bv
		goto bO
	}
	dV = bv & -8126465
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = dV
	cB = dV
	goto bL
bM:
	dW = 1
	m.StepsLeft = b - 1
	Fn10448(m, v, dW)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == dW {
		f = v
		g = cB
		h = p
		i = s
		j = D
		k = t
		l = 23
		goto a
	}
	goto bN
bP:
	kr = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(p+24))) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(p+16))) = ks
	ek = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(p+8))) = ek
	dY = base.I32_wrap_i64(ek)
	aA = dY
	bw = base.B2i32(dY == 0)
	goto bQ
bR:
	if bw != 0 {
		cE = bw
		goto t
	}
	cC = aA & 3
	if cC != 0 {
		cE = cC
		goto t
	}
	cD = cC
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn5618(m, o, aA)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		f = aA
		g = cD
		h = p
		i = s
		j = D
		k = t
		l = 24
		goto a
	}
	goto bU
bV:
	dZ = *(*int32)(unsafe.Add(a, uint32(p+12)))
	aB = dZ
	bx = base.B2i32(dZ == 0)
	goto bW
bX:
	if bx != 0 {
		cH = bx
		goto u
	}
	cF = aB & 3
	if cF != 0 {
		cH = cF
		goto u
	}
	cG = cF
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn5618(m, o, aB)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		f = aB
		g = cG
		h = p
		i = s
		j = D
		k = t
		l = 25
		goto a
	}
	goto b0
b1:
	d0 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	aC = d0
	by = base.B2i32(d0 == 0)
	goto b2
b3:
	if by != 0 {
		cK = by
		goto v
	}
	cI = aC & 3
	if cI != 0 {
		cK = cI
		goto v
	}
	cJ = cI
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn5618(m, o, aC)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		f = aC
		g = cJ
		h = p
		i = s
		j = D
		k = t
		l = 26
		goto a
	}
	goto b6
b7:
	d1 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	aD = d1
	bz = base.B2i32(d1 == 0)
	goto b8
b9:
	if bz != 0 {
		cN = bz
		goto w
	}
	cL = aD & 3
	if cL != 0 {
		cN = cL
		goto w
	}
	cM = cL
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn5618(m, o, aD)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		f = aD
		g = cM
		h = p
		i = s
		j = D
		k = t
		l = 27
		goto a
	}
	goto cc
cd:
	cO = p + 28
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	d2 = i1&34815 | 18432
	*(*uint16)(unsafe.Add(a, uint32(cO))) = uint16(d2)
	aN = cO
	aO = d2
	aP = p
	aQ = s
	aR = D
	aS = t
	goto d
cf:
	d5 = p + 28
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32(d5))))
	i4 = i3 & 34815
	*(*uint16)(unsafe.Add(a, uint32(d5))) = uint16(i4)
	d6 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	A = d6
	aE = base.B2i32(d6 == 2)
	goto cg
ch:
	d7 = i5
	goto ci
cj:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(e == 28) != 0 {
		goto dR
	}
dS:
	i8 = m.G1
	if i8 == 0 {
		goto dT
	}
	bA = aE
dU:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(e == 29) != 0 {
		goto dV
	}
dW:
	jb = m.G1
	if jb == 0 {
		goto dX
	}
	P = E
	V = bA
dY:
	jc = m.G1
	if jc == 0 {
		goto dZ
	}
d0:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(e == 30) != 0 {
		goto d1
	}
g:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(e == 31) != 0 {
		goto d2
	}
	cT = P
d3:
	j0 = m.G1
	if j0 == 0 {
		aN = cT
		aO = A
		aP = p
		aQ = s
		aR = V
		aS = t
		goto d
	}
	bE = cT
	aL = V
	goto ck
dR:
	m.StepsLeft = b - 1
	Fn10446(m, E, A, -1)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		f = E
		g = A
		h = p
		i = s
		j = aE
		k = t
		l = 28
		goto a
	}
	goto dS
dT:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 2
	bA = q + 8
	goto dU
dV:
	m.StepsLeft = b - 1
	Fn10410(m, bA, E)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		f = E
		g = A
		h = p
		i = s
		j = bA
		k = t
		l = 29
		goto a
	}
	goto dW
dX:
	el = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = el
	d8 = base.I32_wrap_i64(el)
	P = d8
	V = d8 & 1
	goto dY
dZ:
	if V != 0 {
		goto g
	}
	if P == 0 {
		goto g
	}
	if P&2 != 0 {
		goto g
	}
	goto d0
d1:
	m.StepsLeft = b - 1
	Fn5618(m, o, P)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		f = P
		g = A
		h = p
		i = s
		j = V
		k = t
		l = 30
		goto a
	}
	goto g
d2:
	d9 = 0
	jg = m.G1
	if jg == 2 {
		goto d4
	}
	B = o
	bB = A
	cQ = d9
d5:
	jo = m.G1
	if jo == 2 {
		goto d6
	}
	W = d9
d7:
	jv = m.G1
	ea = 0
	if base.B2i32(jv == ea)|base.B2i32(W == ea) != 0 {
		goto d8
	}
	F = bB
d9:
	jy = m.G1
	if jy != 0 {
		goto ea
	}
	aF = base.B2i32(B == 0)
eb:
	jz = m.G1
	if jz == 0 {
		goto ec
	}
	aG = aF
ed:
	jA = m.G1
	if aG != 0 {
		goto ee
	}
	eb = 1
ef:
	if eb != 0 {
		goto eg
	}
eh:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(W == 2) != 0 {
		goto ei
	}
	aH = aG
ej:
	jG = m.G1
	if jG == 0 {
		goto ek
	}
	bC = aH
el:
	jJ = m.G1
	if jJ == 0 {
		goto em
	}
en:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(W == 3) != 0 {
		goto eo
	}
n:
	jM = m.G1
	if jM == 0 {
		goto ep
	}
	bD = bC
o:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(W == 4) != 0 {
		goto eq
	}
er:
	jP = m.G1
	if jP == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	jZ = m.G1
	if jZ == 1 {
		f = P
		g = A
		h = p
		i = s
		j = V
		k = t
		l = 31
		goto a
	}
	cT = ee
	goto d3
d4:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 12
	jk = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(jk)))
	jl = *(*int32)(unsafe.Add(a, uint32(cP)))
	jm = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	jn = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	B = jl
	bB = jn
	cQ = jm
	goto d5
c:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = aK
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = B
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = aJ
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 12
	ee = 0
	goto C
d6:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 4
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	W = ju
	goto d7
d8:
	m.StepsLeft = b - 1
	jw = Fn10345(m, bB)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		aI = bB
		aJ = cQ
		aK = 0
		goto c
	}
	F = jw
	goto d9
ea:
	aF = cQ
	goto eb
ec:
	if aF != 0 {
		bD = aF
		goto o
	}
	if B&3 != 0 {
		bD = aF
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if cR&2048 != 0 {
		bD = cR
		goto o
	}
	aG = base.B2i32(cR&16415 != 16389)
	goto ed
ee:
	eb = jA
	goto ef
eg:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(W == 1) != 0 {
		goto et
	}
eu:
	goto eh
et:
	m.StepsLeft = b - 1
	Fn9529(m, B)
	a = m.M
	b = m.StepsLeft
	ec = 1
	jC = m.G1
	if jC == ec {
		aI = F
		aJ = aG
		aK = ec
		goto c
	}
	goto eu
ei:
	m.StepsLeft = b - 1
	jE = Fn10333(m, B)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		aI = F
		aJ = aG
		aK = 2
		goto c
	}
	aH = jE
	goto ej
ek:
	*(*int32)(unsafe.Add(a, uint32(aH+20))) = 2
	*(*int32)(unsafe.Add(a, uint32(aH+16))) = F
	ed = aH + 28
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(ed))))
	jI = jH&34815 | 4096
	*(*uint16)(unsafe.Add(a, uint32(ed))) = uint16(jI)
	bC = base.B2i32(F == 0)
	goto el
em:
	if bC != 0 {
		goto n
	}
	if F&3 != 0 {
		goto n
	}
	goto en
eo:
	m.StepsLeft = b - 1
	Fn5618(m, B, F)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		aI = F
		aJ = bC
		aK = 3
		goto c
	}
	goto n
ep:
	ee = B
	goto C
eq:
	m.StepsLeft = b - 1
	Fn5192(m, B)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		aI = F
		aJ = bD
		aK = 4
		goto c
	}
	goto er
es:
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	m.StepsLeft = b - 1
	Fn10411(m, q, bE)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		f = bE
		g = A
		h = p
		i = s
		j = aL
		k = t
		l = 32
		goto a
	}
	goto cm
cn:
	em = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(p))) = em
	ef = base.I32_wrap_i64(em)
	Q = ef
	aM = ef & 1
	goto co
cp:
	if aM != 0 {
		goto e
	}
	if Q == 0 {
		goto e
	}
	if Q&2 != 0 {
		goto e
	}
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn5618(m, o, Q)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		f = Q
		g = aM
		h = p
		i = s
		j = aL
		k = t
		l = 33
		goto a
	}
	goto e
cs:
	m.StepsLeft = b - 1
	j8 = Fn10353(m, o)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		f = Q
		g = aM
		h = p
		i = s
		j = aL
		k = t
		l = 34
		goto a
	}
	goto ct
cu:
	m.G0 = q - -64
	m.StepsLeft = b
	return o
cv:
	m.StepsLeft = b - 1
	Fn5192(m, o)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		f = bF
		g = bG
		h = bH
		i = bI
		j = bJ
		k = bK
		l = 35
		goto a
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10905(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, i6, i7, i8, i9, ja, A, jb, jc, jd, je, jf, jg, jh, ji, jj int32
	var jk, d, r, eD, bl, aH, eE, z, E, f, g, jl, jm, jn, jo, jp int32
	var jq, jr, e, js, jt, eF, aI, ju, cO, eG, cP, eH, jv, bm, jw, cQ int32
	var jx, jy, bn, bo, jz, jA, jB, jC, jD, bp, jE, jF, eI, jG, al, cR int32
	var c, jH, jI, bq, jJ, br, jK, eJ, aJ, jL, jM, jN, jO, jP, bs, jQ int32
	var jR, jS, jT, bt, eK, eL, eM, jU, jV, jW, jX, jY, jZ, j0, eN, j1 int32
	var j2, cS, eO, eP, eQ, eR, eS, j3, bu, j4, eT, bv, eU, bw, j5, eV int32
	var j6, eW, eX, eY, eZ, e0, j7, cT, cU, j8, e1, cV, j9, ka, kb, kc int32
	var kd, ke, kf, kg, bx, kh, ki, kj, kk, e2, kl, km, cW, kn, e3, ko int32
	var by, kp, cX, e4, kq, e5, u, aK, bz, kr, e6, ks, cY, kt, ku, kv int32
	var kw, kx, e7, ky, kz, e8, e9, kA, kB, kC, kD, kE, kF, kG, fa, kH int32
	var kI, fb, kJ, bA, bB, kK, kL, fc, bC, kM, fd, kN, kO, fe, cZ, kP int32
	var kQ, kR, kS, kT, kU, kV, ff, kW, kX, kY, fg, fh, kZ, F, k0, k1 int32
	var fi, fj, fk, c0, c1, c2, c3, k2, k3, k4, fl, c4, bD, ab, k5, bE int32
	var c5, k6, am, k7, an, k8, k9, la, fm, lb, lc, fn, ld, bF, bG, fo int32
	var le, fp, lf, lg, fq, lh, c6, fr, fs, li, ft, lj, lk, fu, ll, bH int32
	var c7, lm, ao, ln, ap, lo, lp, lq, fv, lr, ls, fw, lt, bI, bJ, fx int32
	var lu, fy, lv, lw, fz, lx, c8, fA, fB, ly, fC, lz, lA, fD, lB, lC int32
	var bK, aL, lD, fE, lE, c9, lF, lG, lH, lI, lJ, fF, lK, lL, fG, fH int32
	var lM, lN, lO, lP, lQ, lR, lS, fI, lT, lU, fJ, lV, bL, bM, lW, lX int32
	var fK, bN, lY, fL, lZ, l2, fM, da, l3, l4, l5, l6, l7, l8, l9, fN int32
	var ma, mb, mc, fO, md, G, me, mf, fP, fQ, fR, db, dc, dd, de, mg int32
	var mh, mi, fS, bO, df, dg, mj, mk, ml, bP, Q, ac, mm, fT, mn, dh int32
	var mo, mp, mq, mr, ms, fU, mt, mu, fV, fW, mv, mw, mx, my, mz, mA int32
	var mB, fX, mC, mD, fY, mE, bQ, bR, mF, mG, fZ, bS, mH, f0, mI, mJ int32
	var f1, di, mK, mL, mM, mN, mO, mP, mQ, f2, mR, mS, mT, f3, mU, H int32
	var mV, mW, f4, f5, f6, dj, dk, dl, dm, mX, mY, mZ, f7, aM, aN, aO int32
	var m0, bT, m1, m2, m3, m4, m5, aP, m6, m7, m8, m9, na, dn, bU, aq int32
	var f8, f9, nb, nc, nd, ne, nf, ng, nh, do, ni, nj, ga, gb, dp, ar int32
	var bV, nk, nl, nm, gc, nn, gd, no, ge, np, nq, R, nr, ns, dq, nt int32
	var gf, nu, nv, gg, gh, nw, nx, ny, gi, gj, gk, nz, nA, nB, nC, nD int32
	var nE, aQ, nF, nG, nH, nI, nJ, gl, nK, dr, nL, bW, nM, nN, nO, nP int32
	var nQ, aR, nR, nS, nT, nU, nV, ds, bX, as, gm, gn, nW, nX, nY, nZ int32
	var n0, n1, n2, dt, n3, n4, gp, gq, du, at, bY, n5, n6, n7, gr, n8 int32
	var gs, n9, gt, oa, ob, S, oc, od, dv, oe, gu, of, og, gv, gw, oh int32
	var oi, oj, gx, gy, gz, ok, ol, om, on, oo, op, aS, oq, or, os, ot int32
	var ou, dw, T, y, w, x, ov, bZ, ow, ox, oy, au, oz, b0, oA, oB int32
	var b1, oC, gA, oD, ad, aT, oE, oF, dx, oG, oH, oI, oJ, oK, gB, oL int32
	var oM, gC, gD, oN, oO, oP, oQ, oR, oS, oT, gE, oU, oV, gF, oW, b2 int32
	var b3, oX, oY, gG, b4, oZ, gH, o0, o1, gI, dy, o2, o3, o4, o5, o6 int32
	var o7, o8, gJ, o9, pa, pb, gK, pc, I, pd, pe, gL, dz, dA, dB, pf int32
	var pg, ph, gM, dC, av, b5, pi, aU, pj, gN, dD, gO, pk, pl, dE, dF int32
	var b6, gP, gQ, gR, gS, gT, dG, gU, gV, gW, dH, gX, dI, gY, gZ, pm int32
	var b7, pn, b8, g0, g1, g2, s, g3, g4, po, aV, pp, pq, g5, g6, pr int32
	var ps, t, dJ, b9, pt, g7, pu, g8, pv, dK, ca, pw, g9, dL, px, dM int32
	var py, pz, pA, pB, pC, ha, pD, pE, hb, hc, pF, pG, pH, pI, pJ, pK int32
	var pL, hd, pM, pN, he, pO, cb, cc, pP, pQ, hf, cd, pR, hg, pS, pT int32
	var hh, dN, pU, pV, pW, pX, pY, pZ, p0, hi, p1, p2, p3, hj, p4, J int32
	var p5, p6, p7, p8, hk, aw, ce, p9, cf, qa, qb, cg, aW, aX, qc, qd int32
	var qe, ch, qf, hl, qg, hm, hn, ax, ci, cj, ck, qh, ho, hp, hq, hr int32
	var dO, dP, dQ, cl, qi, hs, qj, ht, hu, dR, ae, U, B, qk, hv, ql int32
	var qm, dS, qn, cm, qo, qp, qq, qr, aY, hw, qs, hx, qt, qu, dT, qv int32
	var cn, qw, qx, hy, qy, hz, co, aZ, qz, qA, qB, af, qC, hA, ag, ah int32
	var ay, V, ai, dU, hB, qD, a0, qE, qF, hC, hD, hE, hF, qG, hG, hH int32
	var qH, aj, dV, qI, hI, qJ, qK, dW, qL, a1, qM, qN, qO, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, qP, ba, hJ, dX, dY, cp, hK, hL, hM, hN, hO int32
	var dZ, hP, hQ, d0, hR, hS, d1, hT, hU, qQ, d2, d3, cq, hV, hW, d4 int32
	var hX, hY, d5, d6, d7, hZ, h0, h1, d8, d9, ea, h2, h3, h4, qR, h5 int32
	var qS, h6, qT, h7, qU, cr, eb, ec, ed, ee, ef, eg, eh, qV, qW, h8 int32
	var W, ei, h9, ej, bb, bc, bd, be, qX, cs, ek, bf, qY, qZ, ct, cu int32
	var q0, q1, cv, cw, cx, q2, q3, q4, ia, q5, az, q6, q7, ib, ic, id int32
	var aA, cy, aB, K, L, N, O, P, q8, q9, ie, ra, v, cz, rb, rc int32
	var el, rd, re, rf, rg, rh, ig, ri, rj, ih, ii, rk, rl, rm, rn, ro int32
	var rp, rq, ij, rr, rs, ik, rt, cA, cB, ru, rv, il, cC, rw, im, rx int32
	var ry, in, em, rz, rA, rB, rC, rD, rE, rF, io, rG, rH, rI, ip, rJ int32
	var X, rK, rL, iq, en, eo, ep, rM, rN, rO, ir, eq, cD, rP, rQ, rR int32
	var aC, cE, rS, rT, er, rU, rV, rW, rX, rY, is, rZ, r0, it, iu, r1 int32
	var r2, r3, r4, r5, r6, r7, iv, r8, r9, iw, sa, cF, cG, sb, sc, ix int32
	var cH, sd, iy, se, sf, iz, es, sg, sh, si, sj, sk, sl, sm, iA, sn int32
	var so, sp, iB, sq, ak, sr, ss, st, su, sv, sw, iC, bg, sx, cI, sy int32
	var sz, sA, sB, sC, bh, sD, sE, sF, sG, sH, et, cJ, aD, iD, iE, sI int32
	var sJ, sK, sL, sM, sN, sO, eu, sP, sQ, iF, iG, ev, aE, cK, sR, sS int32
	var sT, iH, sU, iI, sV, iJ, sW, sX, Y, sY, sZ, ew, s0, iK, s1, s2 int32
	var iL, iM, s3, s4, s5, iN, iO, iP, s6, s7, s8, s9, ta, tb, bi, tc int32
	var td, te, tf, tg, th, ex, ti, cL, tj, tk, tl, tm, tn, bj, to, tp int32
	var tq, tr, ts, ey, cM, aF, iQ, iR, tt, tu, tv, tw, tx, ty, tz, ez int32
	var tA, tB, iS, iT, eA, aG, cN, tC, tD, tE, iU, tF, iV, tG, iW, tH int32
	var tI, Z, tJ, tK, eB, tL, iX, tM, tN, iY, iZ, tO, tP, tQ, i0, i1 int32
	var i2, tR, tS, tT, tU, tV, tW, bk, tX, tY, tZ, t0, t1, i3, t2, t3 int32
	var aa, t4, i4, t5, t6, eC, t7, i5, t8, t9, h, i, j, k, l, n int32
	var o, p, q, ua, ub, uc, ud, ue, uf, C, ug, uh, ui int32
	var uj int64
	_, _, _, _, _, _, _, _ = lc, ll, ls, lB, nx, oi, s4, tP
	D = 0
	i6 = m.G1
	if i6 == 2 {
		goto ar
	}
	d = l0
	r = l1
	eD = D
	bl = D
	aH = D
	eE = D
	z = D
	E = D
	f = D
	g = D
as:
	jl = m.G1
	if jl == 2 {
		goto at
	}
	e = D
au:
	js = m.G1
	if js == 0 {
		goto av
	}
	cR = eD
	c = eE
aw:
	jH = m.G1
	if jH == 0 {
		goto ax
	}
	bq = cR
ay:
	jJ = m.G1
	if jJ == 0 {
		goto az
	}
	br = bq
aA:
	jK = m.G1
	eJ = 0
	if base.B2i32(jK == eJ)|base.B2i32(e == eJ) != 0 {
		goto aB
	}
aC:
	e2 = br
aD:
	kl = m.G1
	if kl == 0 {
		goto aE
	}
	by = e2
aF:
	kp = m.G1
	if kp == 0 {
		goto aG
	}
	u = by
	aK = bl
	bz = aH
aH:
	kr = m.G1
	if aK != 0 {
		goto aI
	}
	e6 = 1
aJ:
	if e6 == 0 {
		c4 = aK
		bD = bz
		ab = E
		goto q
	}
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(e == 1) != 0 {
		goto aK
	}
	F = aK
aL:
	k0 = m.G1
	if k0 == 0 {
		goto aM
	}
	c2 = bz
	c3 = E
aN:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(e == 2) != 0 {
		goto aO
	}
	fl = c2
aP:
	c4 = F
	bD = fl
	ab = c3
q:
	k5 = m.G1
	if k5 == 0 {
		goto aQ
	}
	bK = c4
	aL = bD
aR:
	lD = m.G1
	if aL != 0 {
		goto aS
	}
	fE = 1
aT:
	if fE == 0 {
		bO = bK
		df = aL
		dg = ab
		goto r
	}
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(e == 3) != 0 {
		goto aU
	}
	G = aL
aV:
	me = m.G1
	if me == 0 {
		goto aW
	}
	dd = bK
	de = ab
aX:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(e == 4) != 0 {
		goto aY
	}
	fS = dd
aZ:
	bO = fS
	df = G
	dg = de
r:
	mj = m.G1
	if mj == 0 {
		goto a0
	}
	bP = bO
	Q = df
	ac = dg
a1:
	mm = m.G1
	if ac != 0 {
		goto a2
	}
	fT = 1
a3:
	if fT == 0 {
		aM = bP
		aN = z
		aO = ac
		goto s
	}
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(e == 5) != 0 {
		goto a4
	}
	H = z
a5:
	mV = m.G1
	if mV == 0 {
		goto a6
	}
	dl = bP
	dm = ac
a7:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(e == 6) != 0 {
		goto a8
	}
	f7 = dl
a9:
	aM = f7
	aN = H
	aO = dm
s:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(e == 7) != 0 {
		goto ba
	}
bb:
	nJ = m.G1
	if nJ == 0 {
		goto bc
	}
	dr = aM
bd:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(e == 8) != 0 {
		goto be
	}
bf:
	ou = m.G1
	if ou == 0 {
		goto b
	}
	dw = u
	T = dr
	y = Q
	w = aN
	x = aO
t:
	ov = m.G1
	if ov != 0 {
		goto bg
	}
	bZ = c + 16
bh:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(e == 9) != 0 {
		goto bi
	}
	au = d
bj:
	oz = m.G1
	if oz != 0 {
		goto bk
	}
	b0 = base.B2i32(au == 0)
bl:
	oA = m.G1
	if oA == 0 {
		goto bm
	}
	b1 = b0
bn:
	oC = m.G1
	if oC == 0 {
		goto bo
	}
	ad = au
	aT = b1
bp:
	oE = m.G1
	if oE|aT == 0 {
		dC = aT
		av = T
		b5 = ad + 16
		goto u
	}
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(e == 10) != 0 {
		goto bq
	}
	I = aT
br:
	pd = m.G1
	if pd == 0 {
		goto bs
	}
	dB = T
bt:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(e == 11) != 0 {
		goto bu
	}
	gM = ad
bv:
	dC = I
	av = dB
	b5 = gM
u:
	pi = m.G1
	if pi == 0 {
		goto bw
	}
	g1 = b5
	g2 = dC
bx:
	s = g1
	g3 = g2
	g4 = av
by:
	po = m.G1
	if po == 0 {
		goto bz
	}
	t = g3
	dJ = g4
	b9 = y
bA:
	pt = m.G1
	if pt == 0 {
		goto bB
	}
	dK = dJ
	ca = b9
bC:
	pw = m.G1
	if pw == 0 {
		goto bD
	}
	dL = dK
bE:
	px = m.G1
	if base.B2i32(px == 0)|base.B2i32(e == 12) != 0 {
		goto bF
	}
	J = ca
bG:
	p5 = m.G1
	if p5 == 0 {
		goto bH
	}
	aw = dL
	ce = x
bI:
	p9 = m.G1
	if p9 == 0 {
		goto bJ
	}
	cg = J
	aW = w
	aX = ce
bK:
	qc = m.G1
	if base.B2i32(qc == 0)|base.B2i32(e == 13) != 0 {
		goto bL
	}
	ch = cg
bM:
	qf = m.G1
	if qf == 0 {
		goto bN
	}
	hm = aw
	hn = ch
bO:
	ax = hm
	ci = hn
	cj = aW
	ck = aX
i:
	qh = m.G1
	if qh != 0 {
		goto bP
	}
	ho = t + 16
	if ax != 0 {
		goto bQ
	}
	hp = ho
bR:
	hq = ho
	hr = hp
bS:
	dO = hq
	dP = cj
	dQ = ck
	cl = hr
v:
	qi = m.G1
	if qi != 0 {
		goto bT
	}
	hs = cl + 44
	qj = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = hs
	hu = qj
bU:
	dR = ht
	ae = dP
	U = dQ
	B = hu
bV:
	qk = m.G1
	if base.B2i32(qk == 0)|base.B2i32(e == 14) != 0 {
		goto bW
	}
	dS = dR
bX:
	qn = m.G1
	if qn == 0 {
		goto bY
	}
	cm = dS
bZ:
	qo = m.G1
	if base.B2i32(qo == 0)|base.B2i32(e == 15) != 0 {
		goto b0
	}
b1:
	qq = m.G1
	qr = m.G1
	if qr != 0 {
		goto b2
	}
	aY = base.B2i32(t == B)
b3:
	if aY != 0 {
		goto b4
	}
	hw = 1
b5:
	if hw != 0 {
		goto b6
	}
	hy = aY
b7:
	qy = m.G1
	if qy == 0 {
		goto b8
	}
	co = hy
	aZ = B
b9:
	qz = m.G1
	if base.B2i32(qz == 0)|base.B2i32(e == 18) != 0 {
		goto ca
	}
cb:
	qB = m.G1
	if qB == 0 {
		goto cc
	}
	hA = t
	ag = ae
	ah = U
	ay = g
cd:
	V = hA
	ai = co
	dU = aZ
	hB = f
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qD = m.G1
	if qD == 0 {
		goto cf
	}
	aj = dU
	dV = hB
cg:
	qI = m.G1
	if base.B2i32(qI == 0)|base.B2i32(e == 19) != 0 {
		goto ch
	}
	dW = dV
ci:
	qL = m.G1
	if qL == 0 {
		goto cj
	}
	a1 = dW
ck:
	qM = m.G1
	if base.B2i32(qM == 0)|base.B2i32(e == 20) != 0 {
		goto cl
	}
cm:
	qO = m.G1
	if qO == 0 {
		goto cn
	}
	a2 = s
	a3 = V
	a4 = ai
	a5 = aj
	a6 = ag
	a7 = ah
	a8 = a1
	a9 = ay
h:
	qP = m.G1
	if qP == 0 {
		goto co
	}
	cr = a2
	eb = a3
	ec = a4
	ed = a5
	ee = a6
	ef = a7
	eg = a8
	eh = a9
w:
	qV = m.G1
	if qV == 0 {
		goto cp
	}
	h8 = eb
cq:
	W = cr
	ei = h8
	h9 = ec
	ej = ed
	bb = ee
	bc = ef
	bd = eg
	be = eh
cr:
	qX = m.G1
	if qX == 0 {
		goto cs
	}
	cv = ei
	cw = h9
	cx = ej
ct:
	q2 = m.G1
	if base.B2i32(q2 == 0)|base.B2i32(e == 21) != 0 {
		goto cu
	}
	ia = cv
cv:
	q5 = m.G1
	if q5 == 0 {
		goto cw
	}
	ic = ia
	id = cw
cx:
	aA = W
	cy = ic
	aB = id
	K = cx
	L = bb
	N = bc
	O = bd
	P = be
j:
	q8 = m.G1
	if q8 == 0 {
		goto cy
	}
	v = aA
	cz = cy
cz:
	rb = m.G1
	if rb|cz == 0 {
		eq = aB
		cD = v + 16
		goto x
	}
	rc = m.G1
	if base.B2i32(rc == 0)|base.B2i32(e == 22) != 0 {
		goto cA
	}
	X = cz
cB:
	rK = m.G1
	if rK == 0 {
		goto cC
	}
	ep = aB
cD:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(e == 23) != 0 {
		goto cE
	}
	ir = X
cF:
	eq = ep
	cD = ir
x:
	rP = m.G1
	if rP == 0 {
		goto cG
	}
	aC = cD
	cE = eq
cH:
	rS = m.G1
	if rS|cE == 0 {
		bg = v + 16
		goto y
	}
	rT = m.G1
	if base.B2i32(rT == 0)|base.B2i32(e == 24) != 0 {
		goto cI
	}
	ak = cE
cJ:
	sr = m.G1
	if sr == 0 {
		goto cK
	}
cL:
	su = m.G1
	if base.B2i32(su == 0)|base.B2i32(e == 25) != 0 {
		goto cM
	}
	iC = ak
cN:
	bg = iC
y:
	sx = m.G1
	if base.B2i32(sx == 0)|base.B2i32(e == 26) != 0 {
		goto cO
	}
cP:
	tg = m.G1
	if tg == 0 {
		goto cQ
	}
	ex = aC
cR:
	ti = m.G1
	if base.B2i32(ti == 0)|base.B2i32(e == 27) != 0 {
		goto cS
	}
b:
	t1 = m.G1
	if t1 == 0 {
		goto cT
	}
k:
	t9 = m.G1
	if t9 == 0 {
		goto cU
	}
cV:
	m.StepsLeft = b
	return
ar:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 40
	ja = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = *(*int32)(unsafe.Add(a, uint32(A)))
	jc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(A)+12))
	je = *(*int32)(unsafe.Add(a, uint32(A)+16))
	jf = *(*int32)(unsafe.Add(a, uint32(A)+20))
	jg = *(*int32)(unsafe.Add(a, uint32(A)+24))
	jh = *(*int32)(unsafe.Add(a, uint32(A)+28))
	ji = *(*int32)(unsafe.Add(a, uint32(A)+32))
	jj = *(*int32)(unsafe.Add(a, uint32(A)+36))
	jk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = jb
	r = jk
	eD = jc
	bl = jd
	aH = je
	eE = jf
	z = jg
	E = jh
	f = ji
	g = jj
	goto as
a:
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	*(*int32)(unsafe.Add(a, uint32(ub))) = q
	uc = m.G2
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(uc))) = ue + 4
	uf = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(uf)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = p
	ug = m.G2
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = ui + 40
	m.StepsLeft = b
	return
at:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	e = jr
	goto au
av:
	jt = m.G0
	eF = jt - 48
	m.G0 = eF
	aI = 0
	ju = m.G0
	cO = ju - 16
	m.G0 = cO
	if d == aI {
		al = aI
		goto g
	}
	if d&3 != 0 {
		al = aI
		goto g
	}
	eG = *(*int32)(unsafe.Add(a, _consts[24]))
	if eG == 0 {
		goto cW
	}
	bm = eG
cX:
	if bm != 0 {
		goto cY
	}
cZ:
	cQ = bm
z:
	m.StepsLeft = b - 1
	jx = Fn5594(m, cQ)
	a = m.M
	b = m.StepsLeft
	bn = jx
c0:
	bo = 0
	jz = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if jz == bo {
		goto A
	}
	jA = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA+36)))
	if jB == bn {
		goto A
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(bn+16))))
	if jC&128 == 0 {
		al = bo
		goto g
	}
A:
	jD = *(*int32)(unsafe.Add(a, uint32(bn+1340)))
	if jD == 0 {
		al = bo
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(bp+28))))
	if jE&1 == 0 {
		al = bo
		goto g
	}
	uj = *(*int64)(unsafe.Add(a, uint32(bp+8)))
	jF = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	eI = base.I32_wrap_i64(int64(uint64(uj*base.I64_extend_i32_u(d-jF)) >> 48))
	jG = *(*int32)(unsafe.Add(a, uint32(bp+int32(uint32(eI)>>3)&8188+316)))
	al = int32(uint32(jG^-1)>>(uint(eI)%32)) & 1
g:
	m.G0 = cO + 16
	cR = al
	c = eF
	goto aw
c1:
	jy = *(*int32)(unsafe.Add(a, uint32(bm+328)))
	bn = jy
	goto c0
cW:
	m.StepsLeft = b - 1
	cP = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = cP
	if cP == 0 {
		cQ = aI
		goto z
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cP+28)))
	if eH == 0 {
		cQ = aI
		goto z
	}
	jv = *(*int32)(unsafe.Add(a, uint32(eH+12)))
	bm = jv
	goto cX
cY:
	jw = *(*int32)(unsafe.Add(a, _consts[54]))
	if jw == 0 {
		goto c1
	}
	goto cZ
ax:
	if cR != 0 {
		goto k
	}
	jI = *(*int32)(unsafe.Add(a, _consts[24]))
	bq = jI
	goto ay
az:
	if bq != 0 {
		e2 = bq
		goto aD
	}
	br = c + 28
	goto aA
aB:
	aJ = 0
	jL = m.G1
	if jL == 2 {
		goto c2
	}
	bt = br
	eK = aJ
	eL = aJ
	eM = aJ
c3:
	jU = m.G1
	if jU == 2 {
		goto c4
	}
	eN = aJ
c5:
	j1 = m.G1
	if j1 == 0 {
		goto c6
	}
	eT = aJ
	bv = eK
	eU = eL
	bw = eM
c7:
	j5 = m.G1
	if j5 == 0 {
		goto c8
	}
	cU = eU
c9:
	j8 = m.G1
	e1 = 0
	if base.B2i32(j8 == e1)|base.B2i32(eN == e1) != 0 {
		goto da
	}
B:
	ka = m.G1
	if ka == 0 {
		goto db
	}
C:
	kk = m.G1
	if kk == 1 {
		h = d
		i = br
		j = bl
		k = aH
		l = z
		n = E
		o = f
		p = g
		q = 0
		goto a
	}
	goto aC
c2:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 16
	jP = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(jP)))
	jQ = *(*int32)(unsafe.Add(a, uint32(bs)))
	jR = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	jT = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bt = jQ
	eK = jT
	eL = jR
	eM = jS
	goto c3
dc:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = cV
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 4
	kg = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bt
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = bv
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 16
	goto C
c4:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 4
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	eN = j0
	goto c5
c6:
	j2 = m.G0
	cS = j2 - 16
	m.G0 = cS
	eO = *(*int32)(unsafe.Add(a, _consts[55]))
	eP = *(*int32)(unsafe.Add(a, _consts[24]))
	if eP != 0 {
		bu = eP
		goto D
	}
	m.StepsLeft = b - 1
	eQ = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = eQ
	eR = 0
	eS = *(*int32)(unsafe.Add(a, uint32(eQ+28)))
	if eS == eR {
		bu = eR
		goto D
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(eS+12)))
	bu = j3
D:
	j4 = *(*int32)(unsafe.Add(a, uint32(eO+44)))
	eT = base.B2i32(bu != j4)
	bv = cS
	eU = bu
	bw = eO
	goto c7
c8:
	if eT == 0 {
		goto dd
	}
	eX = *(*int32)(unsafe.Add(a, _consts[24]))
	if eX != 0 {
		cT = eX
		goto E
	}
	m.StepsLeft = b - 1
	eY = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = eY
	eZ = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(eY+28)))
	if e0 == eZ {
		cT = eZ
		goto E
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(e0+12)))
	cT = j7
E:
	cU = cT
	goto c9
dd:
	eV = bw + 48
	j6 = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = j6 + 1
	*(*int32)(unsafe.Add(a, uint32(eV))) = eW
	*(*int32)(unsafe.Add(a, uint32(bt))) = eW
	goto B
da:
	cV = 0
	m.StepsLeft = b - 1
	Fn11449(m, cU, bw, cV, cV, bt)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		goto dc
	}
	goto B
db:
	m.G0 = bv + 16
	goto C
aE:
	km = *(*int32)(unsafe.Add(a, _consts[24]))
	if km != 0 {
		goto F
	}
	cW = *(*int32)(unsafe.Add(a, _consts[55]))
	kn = *(*int32)(unsafe.Add(a, uint32(cW+184)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cW+44)))
	if kn == e3 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn10062(m, cW, e3)
	a = m.M
	b = m.StepsLeft
F:
	ko = *(*int32)(unsafe.Add(a, uint32(d+56)))
	by = ko
	goto aF
aG:
	if by != 0 {
		dw = by
		T = bl
		y = aH
		w = z
		x = E
		goto t
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if d == 0 {
		goto l
	}
	if d&3 != 0 {
		goto l
	}
	if cX&31 != 28 {
		goto l
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	kq = base.B2i32(e4 == 2)
	if e4 == 2 {
		dw = kq
		T = cX
		y = aH
		w = z
		x = E
		goto t
	}
l:
	e5 = d + 16
	u = e5
	aK = cX & 16384
	bz = e5
	goto aH
aI:
	e6 = kr
	goto aJ
aK:
	cY = 0
	kt = m.G1
	if kt == 2 {
		goto de
	}
	e8 = cY
	e9 = cY
df:
	kA = m.G1
	if kA == 2 {
		goto dg
	}
	fa = cY
dh:
	kH = m.G1
	if kH == 0 {
		goto di
	}
	bA = e8
	bB = e9
dj:
	kK = m.G1
	if kK == 0 {
		goto dk
	}
	bC = bA
dl:
	kM = m.G1
	fd = 0
	if base.B2i32(kM == fd)|base.B2i32(fa == fd) != 0 {
		goto dm
	}
	fe = bC
dn:
	cZ = fe
G:
	kP = m.G1
	if kP == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	fh = 1
	kZ = m.G1
	if kZ == fh {
		h = d
		i = u
		j = aK
		k = bz
		l = z
		n = E
		o = f
		p = g
		q = fh
		goto a
	}
	F = fg
	goto aL
de:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 8
	kx = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(kx)))
	ky = *(*int32)(unsafe.Add(a, uint32(e7)))
	kz = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	e8 = ky
	e9 = kz
	goto df
dp:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = 0
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 4
	kV = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = bC
	*(*int32)(unsafe.Add(a, uint32(ff)+4)) = bB
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 8
	fg = 0
	goto H
dg:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 4
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	fa = kG
	goto dh
di:
	kI = m.G0
	fb = kI - 16
	m.G0 = fb
	kJ = *(*int32)(unsafe.Add(a, _consts[25]))
	bA = kJ
	bB = fb
	goto dj
dk:
	if bA == 0 {
		goto dq
	}
	kL = *(*int32)(unsafe.Add(a, _consts[26]))
	if kL == 0 {
		cZ = bA
		goto G
	}
	m.StepsLeft = b - 1
	fc = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = fc
	bC = fc
	goto dl
dq:
	cZ = 28490624
	goto G
dm:
	m.StepsLeft = b - 1
	kN = Fn11159(m, bC)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		goto dp
	}
	fe = kN
	goto dn
do:
	m.G0 = bB + 16
	fg = cZ
	goto H
aM:
	k1 = base.B2i32(F == 0)
	if F == 0 {
		c0 = k1
		c1 = E
		goto I
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(F+72))))
	if fi != 0 {
		c0 = fi
		c1 = E
		goto I
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(F+73))))
	fk = base.B2i32(fj != 1)
	if fj != 1 {
		c4 = F
		bD = u
		ab = fk
		goto q
	}
	c0 = u
	c1 = fk
I:
	c2 = c0
	c3 = c1
	goto aN
aO:
	m.StepsLeft = b - 1
	k3 = Fn10831(m, d, F)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		h = d
		i = u
		j = F
		k = c2
		l = z
		n = c3
		o = f
		p = g
		q = 2
		goto a
	}
	fl = k3
	goto aP
aQ:
	bE = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	c5 = 0
	k6 = m.G0
	am = k6 - 16
	m.G0 = am
	if bE == c5 {
		goto J
	}
	m.StepsLeft = b - 1
	k7 = Fn10014(m, bE, r, am+8)
	a = m.M
	b = m.StepsLeft
	if k7 == 0 {
		goto J
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	k8 = *(*int32)(unsafe.Add(a, uint32(an+8)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8+16)))
	if k9 != 2 {
		goto K
	}
	la = *(*int32)(unsafe.Add(a, _consts[55]))
	fm = la + 652
	m.StepsLeft = b - 1
	lb = Fn10000(m, fm, r, am+12)
	a = m.M
	b = m.StepsLeft
	if lb == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	lc = Fn10003(m, fm, r)
	a = m.M
	b = m.StepsLeft
	fn = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ld = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = ld | 8388608
K:
	bF = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if bF <= 0 {
		goto m
	}
	if bF != 1 {
		goto dr
	}
	fr = c5
ds:
	fs = 12
	li = *(*int32)(unsafe.Add(a, uint32(an+fs+fr*fs)))
	ft = li + 4
	lj = *(*int32)(unsafe.Add(a, uint32(ft)))
	if lj == 10 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = 10
m:
	lk = *(*int32)(unsafe.Add(a, uint32(an)))
	fu = 12
	m.StepsLeft = b - 1
	Fn5812(m, an, lk*fu+fu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ll = Fn10020(m, bE, r)
	a = m.M
	b = m.StepsLeft
J:
	m.G0 = am + 16
	bH = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if bE != bH {
		goto dt
	}
du:
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bK = u
	aL = lC & 64
	goto aR
dr:
	bG = an + 24
	fo = c5
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	le = *(*int32)(unsafe.Add(a, uint32(bG-12)))
	fp = le + 4
	lf = *(*int32)(unsafe.Add(a, uint32(fp)))
	if lf != 10 {
		goto dw
	}
dx:
	lg = *(*int32)(unsafe.Add(a, uint32(bG)))
	fq = lg + 4
	lh = *(*int32)(unsafe.Add(a, uint32(fq)))
	if lh != 10 {
		goto dy
	}
dz:
	c6 = fo + 2
	if bF&2147483646 != c6 {
		bG = bG + 24
		fo = c6
		goto dv
	}
	if bF&1 == 0 {
		goto m
	}
	fr = c6
	goto ds
dw:
	*(*int32)(unsafe.Add(a, uint32(fp))) = 10
	goto dx
dy:
	*(*int32)(unsafe.Add(a, uint32(fq))) = 10
	goto dz
dt:
	c7 = 0
	lm = m.G0
	ao = lm - 16
	m.G0 = ao
	if bH == c7 {
		goto L
	}
	m.StepsLeft = b - 1
	ln = Fn10014(m, bH, r, ao+8)
	a = m.M
	b = m.StepsLeft
	if ln == 0 {
		goto L
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	lo = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo+16)))
	if lp != 2 {
		goto M
	}
	lq = *(*int32)(unsafe.Add(a, _consts[55]))
	fv = lq + 652
	m.StepsLeft = b - 1
	lr = Fn10000(m, fv, r, ao+12)
	a = m.M
	b = m.StepsLeft
	if lr == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	ls = Fn10003(m, fv, r)
	a = m.M
	b = m.StepsLeft
	fw = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	lt = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = lt | 8388608
M:
	bI = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if bI <= 0 {
		goto n
	}
	if bI != 1 {
		goto dA
	}
	fA = c7
dB:
	fB = 12
	ly = *(*int32)(unsafe.Add(a, uint32(ap+fB+fA*fB)))
	fC = ly + 4
	lz = *(*int32)(unsafe.Add(a, uint32(fC)))
	if lz == 10 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = 10
n:
	lA = *(*int32)(unsafe.Add(a, uint32(ap)))
	fD = 12
	m.StepsLeft = b - 1
	Fn5812(m, ap, lA*fD+fD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lB = Fn10020(m, bH, r)
	a = m.M
	b = m.StepsLeft
L:
	m.G0 = ao + 16
	goto du
dA:
	bJ = ap + 24
	fx = c7
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lu = *(*int32)(unsafe.Add(a, uint32(bJ-12)))
	fy = lu + 4
	lv = *(*int32)(unsafe.Add(a, uint32(fy)))
	if lv != 10 {
		goto dD
	}
dE:
	lw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	fz = lw + 4
	lx = *(*int32)(unsafe.Add(a, uint32(fz)))
	if lx != 10 {
		goto dF
	}
dG:
	c8 = fx + 2
	if bI&2147483646 != c8 {
		bJ = bJ + 24
		fx = c8
		goto dC
	}
	if bI&1 == 0 {
		goto n
	}
	fA = c8
	goto dB
dD:
	*(*int32)(unsafe.Add(a, uint32(fy))) = 10
	goto dE
dF:
	*(*int32)(unsafe.Add(a, uint32(fz))) = 10
	goto dG
aS:
	fE = lD
	goto aT
aU:
	c9 = 0
	lF = m.G1
	if lF == 2 {
		goto dH
	}
	fG = c9
	fH = c9
dI:
	lM = m.G1
	if lM == 2 {
		goto dJ
	}
	fI = c9
dK:
	lT = m.G1
	if lT == 0 {
		goto dL
	}
	bL = fG
	bM = fH
dM:
	lW = m.G1
	if lW == 0 {
		goto dN
	}
	bN = bL
dO:
	lY = m.G1
	fL = 0
	if base.B2i32(lY == fL)|base.B2i32(fI == fL) != 0 {
		goto dP
	}
	fM = bN
dQ:
	da = fM
N:
	l3 = m.G1
	if l3 == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	md = m.G1
	if md == 1 {
		h = d
		i = u
		j = bK
		k = aL
		l = z
		n = ab
		o = f
		p = g
		q = 3
		goto a
	}
	G = fO
	goto aV
dH:
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI - 8
	lJ = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lK = *(*int32)(unsafe.Add(a, uint32(fF)))
	lL = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	fG = lK
	fH = lL
	goto dI
dS:
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 4
	l9 = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = bN
	*(*int32)(unsafe.Add(a, uint32(fN)+4)) = bM
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc + 8
	fO = 0
	goto O
dJ:
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP - 4
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	fI = lS
	goto dK
dL:
	lU = m.G0
	fJ = lU - 16
	m.G0 = fJ
	lV = *(*int32)(unsafe.Add(a, _consts[25]))
	bL = lV
	bM = fJ
	goto dM
dN:
	if bL == 0 {
		goto dT
	}
	lX = *(*int32)(unsafe.Add(a, _consts[26]))
	if lX == 0 {
		da = bL
		goto N
	}
	m.StepsLeft = b - 1
	fK = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = fK
	bN = fK
	goto dO
dT:
	da = 28490624
	goto N
dP:
	m.StepsLeft = b - 1
	lZ = Fn11159(m, bN)
	a = m.M
	b = m.StepsLeft
	l2 = m.G1
	if l2 == 1 {
		goto dS
	}
	fM = lZ
	goto dQ
dR:
	m.G0 = bM + 16
	fO = da
	goto O
aW:
	mf = base.B2i32(G == 0)
	if G == 0 {
		db = mf
		dc = ab
		goto P
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(G+72))))
	if fP != 0 {
		db = fP
		dc = ab
		goto P
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(G+73))))
	fR = base.B2i32(fQ != 1)
	if fQ != 1 {
		bO = u
		df = G
		dg = fR
		goto r
	}
	db = u
	dc = fR
P:
	dd = db
	de = dc
	goto aX
aY:
	m.StepsLeft = b - 1
	mh = Fn10831(m, d, G)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		h = d
		i = u
		j = dd
		k = G
		l = z
		n = de
		o = f
		p = g
		q = 4
		goto a
	}
	fS = mh
	goto aZ
a0:
	mk = *(*int32)(unsafe.Add(a, uint32(bO+24)))
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bP = u
	Q = mk
	ac = ml & 64
	goto a1
a2:
	fT = mm
	goto a3
a4:
	dh = 0
	mo = m.G1
	if mo == 2 {
		goto dU
	}
	fV = dh
	fW = dh
dV:
	mv = m.G1
	if mv == 2 {
		goto dW
	}
	fX = dh
dX:
	mC = m.G1
	if mC == 0 {
		goto dY
	}
	bQ = fV
	bR = fW
dZ:
	mF = m.G1
	if mF == 0 {
		goto d0
	}
	bS = bQ
d1:
	mH = m.G1
	f0 = 0
	if base.B2i32(mH == f0)|base.B2i32(fX == f0) != 0 {
		goto d2
	}
	f1 = bS
d3:
	di = f1
Q:
	mK = m.G1
	if mK == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	mU = m.G1
	if mU == 1 {
		h = d
		i = u
		j = bP
		k = Q
		l = z
		n = ac
		o = f
		p = g
		q = 5
		goto a
	}
	H = f3
	goto a5
dU:
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr - 8
	ms = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(ms)))
	mt = *(*int32)(unsafe.Add(a, uint32(fU)))
	mu = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	fV = mt
	fW = mu
	goto dV
d5:
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = 0
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP + 4
	mQ = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = bS
	*(*int32)(unsafe.Add(a, uint32(f2)+4)) = bR
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT + 8
	f3 = 0
	goto R
dW:
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my - 4
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	fX = mB
	goto dX
dY:
	mD = m.G0
	fY = mD - 16
	m.G0 = fY
	mE = *(*int32)(unsafe.Add(a, _consts[25]))
	bQ = mE
	bR = fY
	goto dZ
d0:
	if bQ == 0 {
		goto d6
	}
	mG = *(*int32)(unsafe.Add(a, _consts[26]))
	if mG == 0 {
		di = bQ
		goto Q
	}
	m.StepsLeft = b - 1
	fZ = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = fZ
	bS = fZ
	goto d1
d6:
	di = 28490624
	goto Q
d2:
	m.StepsLeft = b - 1
	mI = Fn11159(m, bS)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		goto d5
	}
	f1 = mI
	goto d3
d4:
	m.G0 = bR + 16
	f3 = di
	goto R
a6:
	mW = base.B2i32(H == 0)
	if H == 0 {
		dj = mW
		dk = ac
		goto S
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(H+72))))
	if f4 != 0 {
		dj = f4
		dk = ac
		goto S
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(H+73))))
	f6 = base.B2i32(f5 != 1)
	if f5 != 1 {
		aM = u
		aN = H
		aO = f6
		goto s
	}
	dj = u
	dk = f6
S:
	dl = dj
	dm = dk
	goto a7
a8:
	m.StepsLeft = b - 1
	mY = Fn10831(m, d, H)
	a = m.M
	b = m.StepsLeft
	mZ = m.G1
	if mZ == 1 {
		h = d
		i = u
		j = dl
		k = Q
		l = H
		n = dm
		o = f
		p = g
		q = 6
		goto a
	}
	f7 = mY
	goto a9
ba:
	bT = 0
	m1 = m.G1
	if m1 == 2 {
		goto d7
	}
	dn = d
	bU = aM
	aq = r
	f8 = bT
	f9 = bT
d8:
	nb = m.G1
	if nb == 2 {
		goto d9
	}
	do = bT
ea:
	ni = m.G1
	if ni == 0 {
		goto eb
	}
	dp = bT
	ar = f8
	bV = f9
ec:
	nk = m.G1
	if nk == 0 {
		goto ed
	}
	gc = dp
ee:
	nn = m.G1
	if gc != 0 {
		goto ef
	}
	gd = 1
eg:
	if gd != 0 {
		goto eh
	}
	gg = aq
	gh = ar
ei:
	nw = m.G1
	if nw == 0 {
		goto ej
	}
c:
	ny = m.G1
	if ny == 0 {
		goto ek
	}
T:
	nI = m.G1
	if nI == 1 {
		h = d
		i = u
		j = aM
		k = Q
		l = aN
		n = aO
		o = f
		p = g
		q = 7
		goto a
	}
	goto bb
d7:
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 - 20
	m5 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(m5)))
	m6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	m7 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	m8 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	m9 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	na = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	dn = m6
	bU = m7
	aq = m8
	f8 = m9
	f9 = na
	goto d8
U:
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = gk
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD + 4
	nE = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dn
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = gi
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = gj
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = bV
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH + 20
	goto T
d9:
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne - 4
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	do = nh
	goto ea
eb:
	nj = m.G0
	ga = nj - 16
	m.G0 = ga
	gb = *(*int32)(unsafe.Add(a, uint32(bU+24)))
	dp = base.B2i32(gb == 0)
	ar = gb
	bV = ga
	goto ec
ed:
	if dp != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	nl = Fn10014(m, ar, aq, bV+12)
	a = m.M
	b = m.StepsLeft
	if nl == 0 {
		goto c
	}
	nm = *(*int32)(unsafe.Add(a, _consts[24]))
	gc = nm
	goto ee
ef:
	gd = nn
	goto eg
eh:
	no = m.G1
	ge = 0
	if base.B2i32(no == ge)|base.B2i32(do == ge) != 0 {
		goto el
	}
	R = ar
em:
	nr = m.G1
	if nr == 0 {
		goto en
	}
	dq = aq
eo:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(do == 1) != 0 {
		goto ep
	}
eq:
	nv = m.G1
	if nv == 0 {
		goto c
	}
	gg = dq
	gh = R
	goto ei
el:
	m.StepsLeft = b - 1
	np = Fn10025(m, ar)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		gi = aq
		gj = ar
		gk = 0
		goto U
	}
	R = np
	goto em
en:
	m.StepsLeft = b - 1
	ns = Fn10020(m, R, aq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bU+24))) = R
	if R == 0 {
		goto c
	}
	if R&3 != 0 {
		goto c
	}
	dq = ns
	goto eo
ep:
	m.StepsLeft = b - 1
	Fn5618(m, dn, R)
	a = m.M
	b = m.StepsLeft
	gf = 1
	nu = m.G1
	if nu == gf {
		gi = dq
		gj = R
		gk = gf
		goto U
	}
	goto eq
ej:
	m.StepsLeft = b - 1
	nx = Fn10020(m, gh, gg)
	a = m.M
	b = m.StepsLeft
	goto c
ek:
	m.G0 = bV + 16
	goto T
bc:
	gl = *(*int32)(unsafe.Add(a, uint32(d+40)))
	nK = base.B2i32(Q == gl)
	if Q == gl {
		goto b
	}
	dr = nK
	goto bd
be:
	bW = 0
	nM = m.G1
	if nM == 2 {
		goto er
	}
	ds = d
	bX = u
	as = r
	gm = bW
	gn = bW
es:
	nW = m.G1
	if nW == 2 {
		goto et
	}
	dt = bW
eu:
	n3 = m.G1
	if n3 == 0 {
		goto ev
	}
	du = bW
	at = gm
	bY = gn
ew:
	n5 = m.G1
	if n5 == 0 {
		goto ex
	}
	gr = du
ey:
	n8 = m.G1
	if gr != 0 {
		goto ez
	}
	gs = 1
eA:
	if gs != 0 {
		goto eB
	}
	gv = as
	gw = at
eC:
	oh = m.G1
	if oh == 0 {
		goto eD
	}
d:
	oj = m.G1
	if oj == 0 {
		goto eE
	}
V:
	ot = m.G1
	if ot == 1 {
		h = d
		i = u
		j = dr
		k = Q
		l = aN
		n = aO
		o = f
		p = g
		q = 8
		goto a
	}
	goto bf
er:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 20
	nQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nR = *(*int32)(unsafe.Add(a, uint32(aR)))
	nS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	nT = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	nU = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	nV = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	ds = nR
	bX = nS
	as = nT
	gm = nU
	gn = nV
	goto es
W:
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = gz
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo + 4
	op = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = ds
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = gy
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = bY
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os + 20
	goto V
et:
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ - 4
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	dt = n2
	goto eu
ev:
	n4 = m.G0
	gp = n4 - 16
	m.G0 = gp
	gq = *(*int32)(unsafe.Add(a, uint32(bX+24)))
	du = base.B2i32(gq == 0)
	at = gq
	bY = gp
	goto ew
ex:
	if du != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	n6 = Fn10014(m, at, as, bY+12)
	a = m.M
	b = m.StepsLeft
	if n6 == 0 {
		goto d
	}
	n7 = *(*int32)(unsafe.Add(a, _consts[24]))
	gr = n7
	goto ey
ez:
	gs = n8
	goto eA
eB:
	n9 = m.G1
	gt = 0
	if base.B2i32(n9 == gt)|base.B2i32(dt == gt) != 0 {
		goto eF
	}
	S = at
eG:
	oc = m.G1
	if oc == 0 {
		goto eH
	}
	dv = as
eI:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(dt == 1) != 0 {
		goto eJ
	}
eK:
	og = m.G1
	if og == 0 {
		goto d
	}
	gv = dv
	gw = S
	goto eC
eF:
	m.StepsLeft = b - 1
	oa = Fn10025(m, at)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		gx = as
		gy = at
		gz = 0
		goto W
	}
	S = oa
	goto eG
eH:
	m.StepsLeft = b - 1
	od = Fn10020(m, S, as)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bX+24))) = S
	if S == 0 {
		goto d
	}
	if S&3 != 0 {
		goto d
	}
	dv = od
	goto eI
eJ:
	m.StepsLeft = b - 1
	Fn5618(m, ds, S)
	a = m.M
	b = m.StepsLeft
	gu = 1
	of = m.G1
	if of == gu {
		gx = dv
		gy = S
		gz = gu
		goto W
	}
	goto eK
eD:
	m.StepsLeft = b - 1
	oi = Fn10020(m, gw, gv)
	a = m.M
	b = m.StepsLeft
	goto d
eE:
	m.G0 = bY + 16
	goto V
bg:
	bZ = dw
	goto bh
bi:
	m.StepsLeft = b - 1
	ox = Fn10909(m, d, r, bZ, 0)
	a = m.M
	b = m.StepsLeft
	oy = m.G1
	if oy == 1 {
		h = d
		i = bZ
		j = T
		k = y
		l = w
		n = x
		o = f
		p = g
		q = 9
		goto a
	}
	au = ox
	goto bj
bk:
	b0 = bZ
	goto bl
bm:
	if b0 != 0 {
		a2 = au
		a3 = b0
		a4 = T
		a5 = y
		a6 = w
		a7 = x
		a8 = f
		a9 = g
		goto h
	}
	oB = *(*int32)(unsafe.Add(a, uint32(au+4)))
	b1 = oB
	goto bn
bo:
	if b1 != 0 {
		s = au
		g3 = b1
		g4 = T
		goto by
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(gA)+1)))
	ad = gA
	aT = base.B2i32(oD&64 == 0)
	goto bp
bq:
	dx = 0
	oG = m.G1
	if oG == 2 {
		goto eL
	}
	gC = dx
	gD = dx
eM:
	oN = m.G1
	if oN == 2 {
		goto eN
	}
	gE = dx
eO:
	oU = m.G1
	if oU == 0 {
		goto eP
	}
	b2 = gC
	b3 = gD
eQ:
	oX = m.G1
	if oX == 0 {
		goto eR
	}
	b4 = b2
eS:
	oZ = m.G1
	gH = 0
	if base.B2i32(oZ == gH)|base.B2i32(gE == gH) != 0 {
		goto eT
	}
	gI = b4
eU:
	dy = gI
X:
	o2 = m.G1
	if o2 == 0 {
		goto eV
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	pc = m.G1
	if pc == 1 {
		h = ad
		i = aT
		j = T
		k = y
		l = w
		n = x
		o = f
		p = g
		q = 10
		goto a
	}
	I = gK
	goto br
eL:
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ - 8
	oK = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(oK)))
	oL = *(*int32)(unsafe.Add(a, uint32(gB)))
	oM = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	gC = oL
	gD = oM
	goto eM
eW:
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = 0
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 4
	o8 = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = b4
	*(*int32)(unsafe.Add(a, uint32(gJ)+4)) = b3
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb + 8
	gK = 0
	goto Y
eN:
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ - 4
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	gE = oT
	goto eO
eP:
	oV = m.G0
	gF = oV - 16
	m.G0 = gF
	oW = *(*int32)(unsafe.Add(a, _consts[25]))
	b2 = oW
	b3 = gF
	goto eQ
eR:
	if b2 == 0 {
		goto eX
	}
	oY = *(*int32)(unsafe.Add(a, _consts[26]))
	if oY == 0 {
		dy = b2
		goto X
	}
	m.StepsLeft = b - 1
	gG = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = gG
	b4 = gG
	goto eS
eX:
	dy = 28490624
	goto X
eT:
	m.StepsLeft = b - 1
	o0 = Fn11159(m, b4)
	a = m.M
	b = m.StepsLeft
	o1 = m.G1
	if o1 == 1 {
		goto eW
	}
	gI = o0
	goto eU
eV:
	m.G0 = b3 + 16
	gK = dy
	goto Y
bs:
	pe = base.B2i32(I == 0)
	if I == 0 {
		dA = pe
		goto o
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(I+72))))
	if gL != 0 {
		dA = gL
		goto o
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(I+73))))
	if dz != 0 {
		dA = dz
		goto o
	}
	dC = I
	av = dz
	b5 = ad + 16
	goto u
o:
	dB = dA
	goto bt
bu:
	m.StepsLeft = b - 1
	pg = Fn10831(m, ad, I)
	a = m.M
	b = m.StepsLeft
	ph = m.G1
	if ph == 1 {
		h = ad
		i = I
		j = dB
		k = y
		l = w
		n = x
		o = f
		p = g
		q = 11
		goto a
	}
	gM = pg
	goto bv
bw:
	aU = *(*int32)(unsafe.Add(a, uint32(b5+24)))
	pj = base.B2i32(aU == 0)
	if aU == 0 {
		a2 = aU
		a3 = pj
		a4 = av
		a5 = y
		a6 = w
		a7 = x
		a8 = f
		a9 = g
		goto h
	}
	gN = c + 32
	dD = 0
	gO = aU + 20
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(aU+16))))
	if pk&1 == dD {
		goto eY
	}
	dE = gO
eZ:
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if dF <= 0 {
		b7 = dD
		goto Z
	}
	if 174 < uint32(r) {
		goto e0
	}
	b6 = r
e1:
	gP = *(*int32)(unsafe.Add(a, uint32(dE+12)))
	gQ = 2
	gR = gP + dF<<(uint(gQ)%32)
	gS = 1
	gT = dF - gS
	dG = b6 & gT
	gU = *(*int32)(unsafe.Add(a, uint32(gR+dG<<(uint(gQ)%32))))
	if b6 != int32(uint32(gU)>>(uint(gS)%32)) {
		goto e2
	}
	gZ = dG
e3:
	pm = *(*int32)(unsafe.Add(a, uint32(gP+gZ<<2)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = pm
	b7 = 1
Z:
	pn = base.B2i32(b7 == 0)
	if b7 == 0 {
		a2 = pn
		a3 = gN
		a4 = av
		a5 = y
		a6 = w
		a7 = x
		a8 = f
		a9 = g
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g0 = base.B2i32(b8 == 0)
	if b8 == 0 {
		a2 = b8
		a3 = g0
		a4 = av
		a5 = y
		a6 = w
		a7 = x
		a8 = f
		a9 = g
		goto h
	}
	g1 = b8
	g2 = g0
	goto bx
eY:
	pl = *(*int32)(unsafe.Add(a, uint32(gO)))
	dE = pl
	goto eZ
e0:
	b6 = int32(uint32(r) >> 4)
	goto e1
e2:
	gV = dG
	gW = gU
	dH = 1
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gW&1 == 0 {
		b7 = dD
		goto Z
	}
	gX = 1
	dI = (gV + dH) & gT
	gY = *(*int32)(unsafe.Add(a, uint32(gR+dI<<2)))
	if b6 != int32(uint32(gY)>>(uint(gX)%32)) {
		gV = dI
		gW = gY
		dH = dH + gX
		goto e4
	}
	gZ = dI
	goto e3
bz:
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	pp = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if pp == 0 {
		goto e5
	}
e6:
	g5 = aV & 2097152
	if g5 != 0 {
		W = s
		ei = aV
		h9 = g5
		ej = y
		bb = w
		bc = x
		bd = f
		be = g
		goto cr
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	ps = *(*int32)(unsafe.Add(a, uint32(s+16)))
	t = ps
	dJ = g6
	b9 = base.B2i32(pr&15 != 11)
	goto bA
e5:
	pq = base.B2i32(aV&4194304 == 0)
	if aV&4194304 == 0 {
		aA = s
		cy = aV
		aB = pq
		K = y
		L = w
		N = x
		O = f
		P = g
		goto j
	}
	goto e6
bB:
	if b9 == 0 {
		goto e7
	}
	g8 = b9
e8:
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	dK = base.B2i32(pv&1 == 0)
	ca = g8
	goto bC
e7:
	g7 = *(*int32)(unsafe.Add(a, uint32(dJ+8)))
	pu = base.B2i32(g7 == 0)
	if g7 == 0 {
		dR = pu
		ae = w
		U = x
		B = t
		goto bV
	}
	g8 = t
	goto e8
bD:
	if dK == 0 {
		goto e9
	}
fa:
	dO = ca
	dP = w
	dQ = x
	cl = t + 16
	goto v
fb:
	dL = g9
	goto bE
e9:
	g9 = *(*int32)(unsafe.Add(a, uint32(t+96)))
	if g9 != 0 {
		goto fb
	}
	goto fa
bF:
	dM = 0
	py = m.G1
	if py == 2 {
		goto fc
	}
	hb = dM
	hc = dM
fd:
	pF = m.G1
	if pF == 2 {
		goto fe
	}
	hd = dM
ff:
	pM = m.G1
	if pM == 0 {
		goto fg
	}
	cb = hb
	cc = hc
fh:
	pP = m.G1
	if pP == 0 {
		goto fi
	}
	cd = cb
fj:
	pR = m.G1
	hg = 0
	if base.B2i32(pR == hg)|base.B2i32(hd == hg) != 0 {
		goto fk
	}
	hh = cd
fl:
	dN = hh
aa:
	pU = m.G1
	if pU == 0 {
		goto fm
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	p4 = m.G1
	if p4 == 1 {
		h = s
		i = t
		j = dL
		k = ca
		l = w
		n = x
		o = f
		p = g
		q = 12
		goto a
	}
	J = hj
	goto bG
fc:
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB - 8
	pC = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(pC)))
	pD = *(*int32)(unsafe.Add(a, uint32(ha)))
	pE = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	hb = pD
	hc = pE
	goto fd
fn:
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = 0
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ + 4
	p0 = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = cd
	*(*int32)(unsafe.Add(a, uint32(hi)+4)) = cc
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + 8
	hj = 0
	goto ab
fe:
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI - 4
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	hd = pL
	goto ff
fg:
	pN = m.G0
	he = pN - 16
	m.G0 = he
	pO = *(*int32)(unsafe.Add(a, _consts[25]))
	cb = pO
	cc = he
	goto fh
fi:
	if cb == 0 {
		goto fo
	}
	pQ = *(*int32)(unsafe.Add(a, _consts[26]))
	if pQ == 0 {
		dN = cb
		goto aa
	}
	m.StepsLeft = b - 1
	hf = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = hf
	cd = hf
	goto fj
fo:
	dN = 28490624
	goto aa
fk:
	m.StepsLeft = b - 1
	pS = Fn11159(m, cd)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == 1 {
		goto fn
	}
	hh = pS
	goto fl
fm:
	m.G0 = cc + 16
	hj = dN
	goto ab
bH:
	if J == 0 {
		goto ac
	}
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(J+72))))
	if p6 != 0 {
		goto ac
	}
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(J+73))))
	if p7 == 0 {
		dO = J
		dP = w
		dQ = x
		cl = t + 16
		goto v
	}
ac:
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	hk = 0
	aw = hk
	ce = base.B2i32(p8&1 == hk)
	goto bI
bJ:
	if ce != 0 {
		ax = aw
		ci = J
		cj = w
		ck = ce
		goto i
	}
	cf = *(*int32)(unsafe.Add(a, uint32(t+96)))
	qa = base.B2i32(cf == 0)
	if cf == 0 {
		ax = aw
		ci = J
		cj = cf
		ck = qa
		goto i
	}
	qb = *(*int32)(unsafe.Add(a, uint32(J)))
	cg = qb
	aW = cf
	aX = c + 32
	goto bK
bL:
	m.StepsLeft = b - 1
	qd = Fn9395(m, aW, cg, aX)
	a = m.M
	b = m.StepsLeft
	qe = m.G1
	if qe == 1 {
		h = s
		i = t
		j = aw
		k = cg
		l = aW
		n = aX
		o = f
		p = g
		q = 13
		goto a
	}
	ch = qd
	goto bM
bN:
	hl = base.B2i32(ch == 0)
	if ch == 0 {
		ax = aw
		ci = hl
		cj = aW
		ck = aX
		goto i
	}
	qg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hm = qg
	hn = hl
	goto bO
bP:
	hq = ci
	hr = ax
	goto bS
bQ:
	hp = ax
	goto bR
bT:
	ht = cl
	hu = dO
	goto bU
bW:
	hv = 1
	m.StepsLeft = b - 1
	ql = Fn10910(m, s, hv)
	a = m.M
	b = m.StepsLeft
	qm = m.G1
	if qm == hv {
		h = s
		i = t
		j = dR
		k = B
		l = ae
		n = U
		o = f
		p = g
		q = 14
		goto a
	}
	dS = ql
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dS
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	cm = c + 32
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn4364(m, B, 5002, cm)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		h = s
		i = t
		j = cm
		k = B
		l = ae
		n = U
		o = f
		p = g
		q = 15
		goto a
	}
	goto b1
b2:
	aY = cm
	goto b3
b4:
	hw = qq
	goto b5
b6:
	qs = m.G1
	if base.B2i32(qs == 0)|base.B2i32(e == 16) != 0 {
		goto fp
	}
	dT = aY
fq:
	qv = m.G1
	if qv == 0 {
		goto fr
	}
	cn = dT
fs:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(e == 17) != 0 {
		goto ft
	}
fu:
	hy = cn
	goto b7
fp:
	hx = 1
	m.StepsLeft = b - 1
	qt = Fn10910(m, s, hx)
	a = m.M
	b = m.StepsLeft
	qu = m.G1
	if qu == hx {
		h = s
		i = t
		j = aY
		k = B
		l = ae
		n = U
		o = f
		p = g
		q = 16
		goto a
	}
	dT = qt
	goto fq
fr:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dT
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	cn = c + 32
	goto fs
ft:
	m.StepsLeft = b - 1
	Fn4364(m, t, 5002, cn)
	a = m.M
	b = m.StepsLeft
	qx = m.G1
	if qx == 1 {
		h = s
		i = t
		j = cn
		k = B
		l = ae
		n = U
		o = f
		p = g
		q = 17
		goto a
	}
	goto fu
b8:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hz
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	co = hz
	aZ = c + 16
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn4364(m, t, 5003, aZ)
	a = m.M
	b = m.StepsLeft
	qA = m.G1
	if qA == 1 {
		h = s
		i = t
		j = co
		k = aZ
		l = ae
		n = U
		o = f
		p = g
		q = 18
		goto a
	}
	goto cb
cc:
	af = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	qC = base.B2i32(af == 0)
	if af == 0 {
		cr = s
		eb = qC
		ec = co
		ed = aZ
		ee = af
		ef = U
		eg = f
		eh = g
		goto w
	}
	hA = 0
	ag = af
	ah = af + 12
	ay = af + 20
	goto cd
cf:
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a0&8192 == 0 {
		goto fv
	}
	hC = base.B2i32(uint32(V) < uint32(int32(uint32(a0)>>15)&127))
	if uint32(V) < uint32(int32(uint32(a0)>>15)&127) {
		hG = ah
		hH = hC
		goto ad
	}
	hD = ah
	hE = hC
fw:
	hF = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hF
	qG = *(*int32)(unsafe.Add(a, uint32(hF)))
	cr = s
	eb = qG
	ec = ai
	ed = hD
	ee = ag
	ef = ah
	eg = hE
	eh = ay
	goto w
ad:
	qH = *(*int32)(unsafe.Add(a, uint32(ai+hG)))
	aj = qH
	dV = hH
	goto cg
fv:
	qE = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	if qE <= V {
		hD = dU
		hE = a0
		goto fw
	}
	qF = *(*int32)(unsafe.Add(a, uint32(ay)))
	hG = qF
	hH = a0
	goto ad
ch:
	hI = 1
	m.StepsLeft = b - 1
	qJ = Fn10910(m, s, hI)
	a = m.M
	b = m.StepsLeft
	qK = m.G1
	if qK == hI {
		h = s
		i = V
		j = ai
		k = aj
		l = ag
		n = ah
		o = dV
		p = ay
		q = 19
		goto a
	}
	dW = qJ
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dW
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj
	a1 = c + 32
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn4364(m, aj, 5002, a1)
	a = m.M
	b = m.StepsLeft
	qN = m.G1
	if qN == 1 {
		h = s
		i = V
		j = ai
		k = aj
		l = ag
		n = ah
		o = a1
		p = ay
		q = 20
		goto a
	}
	goto cm
cn:
	V = V + 1
	ai = ai + 4
	dU = aj
	hB = a1
	goto ce
co:
	ba = *(*int32)(unsafe.Add(a, _consts[55]))
	hJ = ba + 652
	dX = 0
	dY = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if dY <= dX {
		d2 = dX
		goto ae
	}
	if 174 < uint32(r) {
		goto fx
	}
	cp = r
fy:
	hK = *(*int32)(unsafe.Add(a, uint32(ba+664)))
	hL = 2
	hM = hK + dY<<(uint(hL)%32)
	hN = 1
	hO = dY - hN
	dZ = cp & hO
	hP = *(*int32)(unsafe.Add(a, uint32(hM+dZ<<(uint(hL)%32))))
	if cp != int32(uint32(hP)>>(uint(hN)%32)) {
		goto fz
	}
	hU = dZ
fA:
	qQ = *(*int32)(unsafe.Add(a, uint32(hK+hU<<2)))
	*(*int32)(unsafe.Add(a, uint32(c+32))) = qQ
	d2 = 1
ae:
	if d2 == 0 {
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if d3 <= 0 {
		goto af
	}
	if 174 < uint32(r) {
		goto fB
	}
	cq = r
fC:
	hV = *(*int32)(unsafe.Add(a, uint32(ba+664)))
	hW = 2
	d4 = hV + d3<<(uint(hW)%32)
	hX = 1
	hY = d3 - hX
	d5 = cq & hY
	d6 = *(*int32)(unsafe.Add(a, uint32(d4+d5<<(uint(hW)%32))))
	if cq != int32(uint32(d6)>>(uint(hX)%32)) {
		goto fD
	}
	ea = d5
	h2 = d6
fE:
	h3 = d4 + ea<<2
	if h2&1 == 0 {
		goto fF
	}
fG:
	h5 = ba + 656
	qS = *(*int32)(unsafe.Add(a, uint32(h5)))
	h6 = 1
	*(*int32)(unsafe.Add(a, uint32(h5))) = qS - h6
	*(*int32)(unsafe.Add(a, uint32(hV+ea<<2))) = 0
	qT = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = qT & h6
af:
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	qU = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = qU | 8388608
	goto b
fx:
	cp = int32(uint32(r) >> 4)
	goto fy
fz:
	hQ = dZ
	d0 = 1
	hR = hP
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hR&1 == 0 {
		d2 = dX
		goto ae
	}
	hS = 1
	d1 = (hQ + d0) & hO
	hT = *(*int32)(unsafe.Add(a, uint32(hM+d1<<2)))
	if cp != int32(uint32(hT)>>(uint(hS)%32)) {
		hQ = d1
		d0 = d0 + hS
		hR = hT
		goto fH
	}
	hU = d1
	goto fA
fB:
	cq = int32(uint32(r) >> 4)
	goto fC
fD:
	d7 = 1
	hZ = d5
	h0 = d6
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h0&1 == 0 {
		goto af
	}
	h1 = 1
	d8 = (d7 + hZ) & hY
	d9 = *(*int32)(unsafe.Add(a, uint32(d4+d8<<2)))
	if cq != int32(uint32(d9)>>(uint(h1)%32)) {
		d7 = d7 + h1
		hZ = d8
		h0 = d9
		goto fI
	}
	ea = d8
	h2 = d9
	goto fE
fF:
	h4 = ba + 660
	qR = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = qR - 1
	goto fG
cp:
	qW = *(*int32)(unsafe.Add(a, uint32(cr)))
	h8 = qW
	goto cq
cs:
	*(*int32)(unsafe.Add(a, uint32(W))) = ei | 8388608
	cs = *(*int32)(unsafe.Add(a, uint32(W+8)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if ek&15 != 11 {
		ct = ek
		cu = ej
		goto ag
	}
	bf = *(*int32)(unsafe.Add(a, uint32(cs+8)))
	if bf == 0 {
		ct = ek
		cu = bf
		goto ag
	}
	qY = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = qY | 8388608
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	ct = qZ
	cu = bf
ag:
	q0 = base.B2i32(ct&16 == 0)
	if ct&16 == 0 {
		aA = W
		cy = q0
		aB = cs
		K = cu
		L = bb
		N = bc
		O = bd
		P = be
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	q1 = *(*int32)(unsafe.Add(a, _consts[55]))
	cv = q1 + 668
	cw = c + 32
	cx = cu
	goto ct
cu:
	m.StepsLeft = b - 1
	q3 = Fn9412(m, cv, W, 4983, cw)
	a = m.M
	b = m.StepsLeft
	q4 = m.G1
	if q4 == 1 {
		h = W
		i = cv
		j = cw
		k = cx
		l = bb
		n = bc
		o = bd
		p = be
		q = 21
		goto a
	}
	ia = q3
	goto cv
cw:
	az = *(*int32)(unsafe.Add(a, uint32(c)+32))
	q6 = base.B2i32(az == 0)
	if az == 0 {
		aA = W
		cy = az
		aB = q6
		K = cx
		L = bb
		N = bc
		O = bd
		P = be
		goto j
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(az)))
	ib = q7 | 8388608
	*(*int32)(unsafe.Add(a, uint32(az))) = ib
	ic = az
	id = ib
	goto cx
cy:
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+2)))
	if q9&32 == 0 {
		goto b
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(ie)+1)))
	v = ie
	cz = base.B2i32(ra&64 == 0)
	goto cz
cA:
	el = 0
	rd = m.G1
	if rd == 2 {
		goto fJ
	}
	ih = el
	ii = el
fK:
	rk = m.G1
	if rk == 2 {
		goto fL
	}
	ij = el
fM:
	rr = m.G1
	if rr == 0 {
		goto fN
	}
	cA = ih
	cB = ii
fO:
	ru = m.G1
	if ru == 0 {
		goto fP
	}
	cC = cA
fQ:
	rw = m.G1
	im = 0
	if base.B2i32(rw == im)|base.B2i32(ij == im) != 0 {
		goto fR
	}
	in = cC
fS:
	em = in
ah:
	rz = m.G1
	if rz == 0 {
		goto fT
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	rJ = m.G1
	if rJ == 1 {
		h = v
		i = cz
		j = aB
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 22
		goto a
	}
	X = ip
	goto cB
fJ:
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg - 8
	rh = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(rh)))
	ri = *(*int32)(unsafe.Add(a, uint32(ig)))
	rj = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	ih = ri
	ii = rj
	goto fK
fU:
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = 0
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE + 4
	rF = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(io))) = cC
	*(*int32)(unsafe.Add(a, uint32(io)+4)) = cB
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI + 8
	ip = 0
	goto ai
fL:
	rl = m.G2
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn - 4
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	ij = rq
	goto fM
fN:
	rs = m.G0
	ik = rs - 16
	m.G0 = ik
	rt = *(*int32)(unsafe.Add(a, _consts[25]))
	cA = rt
	cB = ik
	goto fO
fP:
	if cA == 0 {
		goto fV
	}
	rv = *(*int32)(unsafe.Add(a, _consts[26]))
	if rv == 0 {
		em = cA
		goto ah
	}
	m.StepsLeft = b - 1
	il = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = il
	cC = il
	goto fQ
fV:
	em = 28490624
	goto ah
fR:
	m.StepsLeft = b - 1
	rx = Fn11159(m, cC)
	a = m.M
	b = m.StepsLeft
	ry = m.G1
	if ry == 1 {
		goto fU
	}
	in = rx
	goto fS
fT:
	m.G0 = cB + 16
	ip = em
	goto ai
cC:
	rL = base.B2i32(X == 0)
	if X == 0 {
		eo = rL
		goto p
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(X+72))))
	if iq != 0 {
		eo = iq
		goto p
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(X+73))))
	if en != 0 {
		eo = en
		goto p
	}
	eq = en
	cD = v + 16
	goto x
p:
	ep = eo
	goto cD
cE:
	m.StepsLeft = b - 1
	rN = Fn10831(m, v, X)
	a = m.M
	b = m.StepsLeft
	rO = m.G1
	if rO == 1 {
		h = v
		i = X
		j = ep
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 23
		goto a
	}
	ir = rN
	goto cF
cG:
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	rR = *(*int32)(unsafe.Add(a, uint32(cD+24)))
	aC = rR
	cE = base.B2i32(rQ&64 == 0)
	goto cH
cI:
	er = 0
	rU = m.G1
	if rU == 2 {
		goto fW
	}
	it = er
	iu = er
fX:
	r1 = m.G1
	if r1 == 2 {
		goto fY
	}
	iv = er
fZ:
	r8 = m.G1
	if r8 == 0 {
		goto f0
	}
	cF = it
	cG = iu
f1:
	sb = m.G1
	if sb == 0 {
		goto f2
	}
	cH = cF
f3:
	sd = m.G1
	iy = 0
	if base.B2i32(sd == iy)|base.B2i32(iv == iy) != 0 {
		goto f4
	}
	iz = cH
f5:
	es = iz
aj:
	sg = m.G1
	if sg == 0 {
		goto f6
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	sq = m.G1
	if sq == 1 {
		h = v
		i = aC
		j = cE
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 24
		goto a
	}
	ak = iB
	goto cJ
fW:
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX - 8
	rY = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(rY)))
	rZ = *(*int32)(unsafe.Add(a, uint32(is)))
	r0 = *(*int32)(unsafe.Add(a, uint32(is)+4))
	it = rZ
	iu = r0
	goto fX
f7:
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(si))) = 0
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl + 4
	sm = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = cH
	*(*int32)(unsafe.Add(a, uint32(iA)+4)) = cG
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp + 8
	iB = 0
	goto ak
fY:
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 - 4
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	iv = r7
	goto fZ
f0:
	r9 = m.G0
	iw = r9 - 16
	m.G0 = iw
	sa = *(*int32)(unsafe.Add(a, _consts[25]))
	cF = sa
	cG = iw
	goto f1
f2:
	if cF == 0 {
		goto f8
	}
	sc = *(*int32)(unsafe.Add(a, _consts[26]))
	if sc == 0 {
		es = cF
		goto aj
	}
	m.StepsLeft = b - 1
	ix = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = ix
	cH = ix
	goto f3
f8:
	es = 28490624
	goto aj
f4:
	m.StepsLeft = b - 1
	se = Fn11159(m, cH)
	a = m.M
	b = m.StepsLeft
	sf = m.G1
	if sf == 1 {
		goto f7
	}
	iz = se
	goto f5
f6:
	m.G0 = cG + 16
	iB = es
	goto ak
cK:
	if ak == 0 {
		goto al
	}
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(ak+72))))
	if ss != 0 {
		goto al
	}
	st = int32(*(*uint8)(unsafe.Add(a, uint32(ak+73))))
	if st == 0 {
		bg = v + 16
		goto y
	}
al:
	goto cL
cM:
	m.StepsLeft = b - 1
	sv = Fn10831(m, v, ak)
	a = m.M
	b = m.StepsLeft
	sw = m.G1
	if sw == 1 {
		h = v
		i = aC
		j = ak
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 25
		goto a
	}
	iC = sv
	goto cN
cO:
	cI = 0
	sy = m.G1
	if sy == 2 {
		goto f9
	}
	et = v
	cJ = bg
	aD = r
	iD = cI
	iE = cI
ga:
	sI = m.G1
	if sI == 2 {
		goto gb
	}
	eu = cI
gc:
	sP = m.G1
	if sP == 0 {
		goto gd
	}
	ev = cI
	aE = iD
	cK = iE
ge:
	sR = m.G1
	if sR == 0 {
		goto gf
	}
	iH = ev
gg:
	sU = m.G1
	if iH != 0 {
		goto gh
	}
	iI = 1
gi:
	if iI != 0 {
		goto gj
	}
	iL = aD
	iM = aE
gk:
	s3 = m.G1
	if s3 == 0 {
		goto gl
	}
e:
	s5 = m.G1
	if s5 == 0 {
		goto gm
	}
am:
	tf = m.G1
	if tf == 1 {
		h = v
		i = aC
		j = bg
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 26
		goto a
	}
	goto cP
f9:
	sz = m.G2
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = sB - 20
	sC = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(sC)))
	sD = *(*int32)(unsafe.Add(a, uint32(bh)))
	sE = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	sF = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	sG = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	sH = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	et = sD
	cJ = sE
	aD = sF
	iD = sG
	iE = sH
	goto ga
an:
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = iP
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta + 4
	tb = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = et
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = iN
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = iO
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = cK
	tc = m.G2
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = te + 20
	goto am
gb:
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL - 4
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	eu = sO
	goto gc
gd:
	sQ = m.G0
	iF = sQ - 16
	m.G0 = iF
	iG = *(*int32)(unsafe.Add(a, uint32(cJ+24)))
	ev = base.B2i32(iG == 0)
	aE = iG
	cK = iF
	goto ge
gf:
	if ev != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	sS = Fn10014(m, aE, aD, cK+12)
	a = m.M
	b = m.StepsLeft
	if sS == 0 {
		goto e
	}
	sT = *(*int32)(unsafe.Add(a, _consts[24]))
	iH = sT
	goto gg
gh:
	iI = sU
	goto gi
gj:
	sV = m.G1
	iJ = 0
	if base.B2i32(sV == iJ)|base.B2i32(eu == iJ) != 0 {
		goto gn
	}
	Y = aE
gp:
	sY = m.G1
	if sY == 0 {
		goto gq
	}
	ew = aD
gr:
	s0 = m.G1
	if base.B2i32(s0 == 0)|base.B2i32(eu == 1) != 0 {
		goto gs
	}
gt:
	s2 = m.G1
	if s2 == 0 {
		goto e
	}
	iL = ew
	iM = Y
	goto gk
gn:
	m.StepsLeft = b - 1
	sW = Fn10025(m, aE)
	a = m.M
	b = m.StepsLeft
	sX = m.G1
	if sX == 1 {
		iN = aD
		iO = aE
		iP = 0
		goto an
	}
	Y = sW
	goto gp
gq:
	m.StepsLeft = b - 1
	sZ = Fn10020(m, Y, aD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cJ+24))) = Y
	if Y == 0 {
		goto e
	}
	if Y&3 != 0 {
		goto e
	}
	ew = sZ
	goto gr
gs:
	m.StepsLeft = b - 1
	Fn5618(m, et, Y)
	a = m.M
	b = m.StepsLeft
	iK = 1
	s1 = m.G1
	if s1 == iK {
		iN = ew
		iO = Y
		iP = iK
		goto an
	}
	goto gt
gl:
	m.StepsLeft = b - 1
	s4 = Fn10020(m, iM, iL)
	a = m.M
	b = m.StepsLeft
	goto e
gm:
	m.G0 = cK + 16
	goto am
cQ:
	th = *(*int32)(unsafe.Add(a, uint32(v+40)))
	if aC == th {
		goto b
	}
	ex = v + 16
	goto cR
cS:
	cL = 0
	tj = m.G1
	if tj == 2 {
		goto gu
	}
	ey = v
	cM = ex
	aF = r
	iQ = cL
	iR = cL
gv:
	tt = m.G1
	if tt == 2 {
		goto gw
	}
	ez = cL
gx:
	tA = m.G1
	if tA == 0 {
		goto gy
	}
	eA = cL
	aG = iQ
	cN = iR
gz:
	tC = m.G1
	if tC == 0 {
		goto gA
	}
	iU = eA
gB:
	tF = m.G1
	if iU != 0 {
		goto gC
	}
	iV = 1
gD:
	if iV != 0 {
		goto gE
	}
	iY = aF
	iZ = aG
gF:
	tO = m.G1
	if tO == 0 {
		goto gG
	}
f:
	tQ = m.G1
	if tQ == 0 {
		goto gH
	}
ao:
	t0 = m.G1
	if t0 == 1 {
		h = v
		i = ex
		j = bg
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 27
		goto a
	}
	goto b
gu:
	tk = m.G2
	tl = m.G2
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	*(*int32)(unsafe.Add(a, uint32(tk))) = tm - 20
	tn = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(tn)))
	to = *(*int32)(unsafe.Add(a, uint32(bj)))
	tp = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	tq = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	tr = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ts = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	ey = to
	cM = tp
	aF = tq
	iQ = tr
	iR = ts
	goto gv
ap:
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = i2
	tT = m.G2
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = tV + 4
	tW = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(tW)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ey
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = i0
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = i1
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = cN
	tX = m.G2
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = tZ + 20
	goto ao
gw:
	tu = m.G2
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = tw - 4
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	ez = tz
	goto gx
gy:
	tB = m.G0
	iS = tB - 16
	m.G0 = iS
	iT = *(*int32)(unsafe.Add(a, uint32(cM+24)))
	eA = base.B2i32(iT == 0)
	aG = iT
	cN = iS
	goto gz
gA:
	if eA != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	tD = Fn10014(m, aG, aF, cN+12)
	a = m.M
	b = m.StepsLeft
	if tD == 0 {
		goto f
	}
	tE = *(*int32)(unsafe.Add(a, _consts[24]))
	iU = tE
	goto gB
gC:
	iV = tF
	goto gD
gE:
	tG = m.G1
	iW = 0
	if base.B2i32(tG == iW)|base.B2i32(ez == iW) != 0 {
		goto gI
	}
	Z = aG
gJ:
	tJ = m.G1
	if tJ == 0 {
		goto gK
	}
	eB = aF
gL:
	tL = m.G1
	if base.B2i32(tL == 0)|base.B2i32(ez == 1) != 0 {
		goto gM
	}
gN:
	tN = m.G1
	if tN == 0 {
		goto f
	}
	iY = eB
	iZ = Z
	goto gF
gI:
	m.StepsLeft = b - 1
	tH = Fn10025(m, aG)
	a = m.M
	b = m.StepsLeft
	tI = m.G1
	if tI == 1 {
		i0 = aF
		i1 = aG
		i2 = 0
		goto ap
	}
	Z = tH
	goto gJ
gK:
	m.StepsLeft = b - 1
	tK = Fn10020(m, Z, aF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cM+24))) = Z
	if Z == 0 {
		goto f
	}
	if Z&3 != 0 {
		goto f
	}
	eB = tK
	goto gL
gM:
	m.StepsLeft = b - 1
	Fn5618(m, ey, Z)
	a = m.M
	b = m.StepsLeft
	iX = 1
	tM = m.G1
	if tM == iX {
		i0 = eB
		i1 = Z
		i2 = iX
		goto ap
	}
	goto gN
gG:
	m.StepsLeft = b - 1
	tP = Fn10020(m, iZ, iY)
	a = m.M
	b = m.StepsLeft
	goto f
gH:
	m.G0 = cN + 16
	goto ao
cT:
	i3 = *(*int32)(unsafe.Add(a, _consts[55]))
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+uint32(_consts[57]))))
	if t2 == 1 {
		goto gO
	}
gP:
	t3 = *(*int32)(unsafe.Add(a, _consts[24]))
	if t3 != 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, _consts[55]))
	t4 = *(*int32)(unsafe.Add(a, uint32(aa+184)))
	i4 = *(*int32)(unsafe.Add(a, uint32(aa+44)))
	if t4 != i4 {
		goto aq
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(aa+188)))
	t6 = *(*int32)(unsafe.Add(a, uint32(aa+48)))
	if t5 != t6 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn10064(m, aa, i4)
	a = m.M
	b = m.StepsLeft
aq:
	eC = aa + 48
	t7 = *(*int32)(unsafe.Add(a, uint32(eC)))
	i5 = t7 - 1
	*(*int32)(unsafe.Add(a, uint32(eC))) = i5
	*(*int32)(unsafe.Add(a, uint32(c+28))) = i5
	t8 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if t8 == 0 {
		goto gQ
	}
gR:
	goto k
gO:
	base.MemoryFill(m, i3+744, int32(0), int32(4093))
	goto gP
gQ:
	*(*int32)(unsafe.Add(a, uint32(aa+44))) = 0
	m.StepsLeft = b - 1
	Fn10046(m, aa+40)
	a = m.M
	b = m.StepsLeft
	goto gR
cU:
	m.G0 = c + 48
	goto cV
}
