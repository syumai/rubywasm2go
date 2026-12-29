package p81

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p71"
	"math"
	"unsafe"
)

func Fn92(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, fa, fb, fc, fd, fe, y, ff, fg, fh, fi, fj, fk, fl, q, cF int32
	var cG, cH, O, P, Q, fm, fn, fo, fp, fq, fr, fs, d, ft, fu, bk int32
	var aq, w, c, fv, cI, cJ, fw, cK, cL, bl, R, S, fx, T, cM, bm int32
	var bn, bo, fy, cN, fz, fA, cO, z, fB, cP, cQ, fC, cR, fD, r, bp int32
	var fE, fF, fG, cS, fH, cT, cU, bq, G, A, H, fI, U, ar, fJ, V int32
	var fK, fL, fM, fN, fO, B, fP, fQ, fR, fS, fT, fU, fV, br, W, bs int32
	var cV, cW, as, at, fW, fX, fY, fZ, f0, f1, f2, au, f3, f4, cX, av int32
	var aw, f5, f6, ax, f7, cY, cZ, f8, f9, X, ga, c0, ay, gb, c1, gc int32
	var c2, gd, I, ge, c3, gf, c4, bt, bu, gg, gh, gi, bv, gj, bw, bx int32
	var by, bz, bA, gk, gl, gm, gn, gp, gq, C, gr, gs, gt, c5, c6, gu int32
	var bB, gv, bC, bD, gw, bE, c7, c8, c9, da, Y, gx, db, dc, dd, de int32
	var df, az, bF, e, gy, bG, dg, gz, Z, aA, aB, gA, dh, gB, gC, gD int32
	var bH, gE, gF, di, aa, bI, gG, dj, dk, gH, dl, dm, dn, do, dp, dq int32
	var gI, gJ, dr, o, J, ds, dt, du, gK, gL, gM, dv, gN, gO, aC, D int32
	var ab, gP, dw, gQ, gR, dx, dy, dz, aD, ac, bJ, bK, gS, bL, gT, gU int32
	var gV, gW, gX, aE, gY, gZ, g0, g1, E, aF, dA, bM, g2, g3, g4, g5 int32
	var g6, g7, g8, bN, g9, ha, aG, hb, dB, hc, hd, t, he, bO, hf, hg int32
	var dC, hh, hi, dD, hj, dE, dF, dG, hk, hl, hm, hn, ho, hp, aH, hq int32
	var hr, hs, bP, ht, s, hu, dH, dI, dJ, hv, aI, bQ, aJ, hw, hx, dK int32
	var hy, bR, bS, hz, hA, ad, hB, dL, aK, aL, hC, aM, hD, dM, hE, hF int32
	var hG, hH, hI, aN, hJ, hK, hL, hM, aO, bT, bU, bV, hN, hO, hP, hQ int32
	var hR, hS, hT, hU, dN, dO, hV, hW, dP, hX, hY, hZ, h0, h1, h2, h3 int32
	var aP, h4, h5, h6, dQ, h7, bW, h8, aQ, h9, bX, dR, ia, ae, bY, aR int32
	var ib, ic, aS, id, ie, ig, bZ, ih, ii, dS, af, b0, ij, dT, dU, ik int32
	var dV, b1, il, dW, dX, b2, b3, b4, im, dY, in, dZ, b5, K, u, io int32
	var aT, ip, iq, ir, is, it, aU, iu, iv, iw, ix, p, d0, b6, ag, iy int32
	var iz, iA, iB, iC, iD, iE, aV, iF, aW, iG, iH, d1, aX, aY, iI, d2 int32
	var iJ, iK, v, iL, aZ, iM, iN, d3, a0, a1, iO, iP, d4, iQ, d5, iR int32
	var iS, d6, d7, d8, d9, ea, iT, eb, ec, ed, ee, iU, iV, b7, iW, iX int32
	var iY, b8, b9, ca, cb, cc, iZ, i0, i1, i2, i3, i4, a2, i5, i6, i7 int32
	var ef, i8, n, i9, eg, ja, jb, L, jc, jd, je, eh, jf, ei, a3, jg int32
	var a4, jh, ji, ej, jj, cd, ek, jk, ce, a5, a6, jl, jm, el, jn, cf int32
	var cg, jo, jp, ah, jq, em, a7, a8, jr, a9, js, en, jt, ju, jv, jw int32
	var jx, ba, jy, jz, jA, jB, bb, ch, ci, cj, jC, jD, jE, jF, jG, jH int32
	var jI, jJ, eo, ep, jK, jL, eq, jM, jN, jO, jP, jQ, jR, jS, bc, jT int32
	var jU, jV, er, jW, ck, jX, bd, jY, cl, es, jZ, cm, ai, be, j0, j1 int32
	var bf, j2, j3, j4, cn, j5, j6, et, co, aj, j7, eu, ev, j8, ew, cp int32
	var j9, ex, ey, ez, eA, eB, eC, eD, eE, eF, ka, eG, cq, eH, cr, ak int32
	var kb, eI, eJ, kc, bg, kd, eK, eL, eM, ke, eN, eO, eP, cs, eQ, eR int32
	var eS, kf, N, al, am, an, ao, ap, kg, kh, ki, ct, bh, cu, cv, cw int32
	var cx, kj, eT, kk, kl, km, kn, ko, eU, kp, kq, cy, eV, kr, ks, kt int32
	var ku, kv, kw, kx, eW, ky, kz, bi, kA, cz, cA, kB, eX, kC, kD, kE int32
	var kF, kG, kH, kI, kJ, eY, kK, kL, kM, kN, kO, cB, eZ, e0, e1, e2 int32
	var e3, kP, e4, kQ, kR, kS, kT, kU, e5, kV, kW, cC, e6, kX, kY, kZ int32
	var k0, k1, k2, k3, e7, k4, k5, bj, k6, cD, cE, k7, e8, k8, k9, la int32
	var lb, lc, ld, le, lf, e9, lg, lh, li, lj, lk, f, g, h, i, j int32
	var k, l, ll, lm, ln, lo, lp, lq, F, lr, ls, lt int32
	x = 0
	fa = m.G1
	if fa == 2 {
		goto p
	}
	q = l0
	cF = x
	cG = x
	cH = x
	O = x
	P = x
	Q = x
q:
	fm = m.G1
	if fm == 2 {
		goto r
	}
	d = x
s:
	ft = m.G1
	if ft == 0 {
		goto t
	}
	aq = cF
	w = cG
	c = cH
u:
	fv = m.G1
	if fv == 0 {
		goto v
	}
	bl = aq
	R = O
	S = P
w:
	fx = m.G1
	if fx == 0 {
		goto x
	}
	bn = bl
	bo = Q
y:
	fy = m.G1
	cN = 0
	if base.B2i32(fy == cN)|base.B2i32(d == cN) != 0 {
		goto z
	}
A:
	fA = m.G1
	if fA == 0 {
		goto B
	}
	cO = bn
	z = bo
C:
	fB = m.G1
	if fB == 0 {
		goto D
	}
	r = q
	bp = cO
E:
	fE = m.G1
	if fE == 0 {
		goto F
	}
	G = bp
	A = R
	H = S
G:
	fI = m.G1
	if fI == 0 {
		goto H
	}
	U = G
	ar = w
I:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(d == 1) != 0 {
		goto J
	}
	bB = ar
K:
	gv = m.G1
	if gv == 0 {
		da = U
		Y = bB
		goto L
	}
	bC = U
	bD = bB
M:
	gw = m.G1
	if gw == 0 {
		goto N
	}
	c8 = bC
	c9 = bD
O:
	da = c8
	Y = c9
L:
	gx = m.G1
	if gx == 0 {
		goto P
	}
	az = r
	bF = da
	e = H
Q:
	gy = m.G1
	if gy == 0 {
		goto R
	}
	Z = az
	aA = bF
	aB = Y
S:
	gA = m.G1
	if aA != 0 {
		goto T
	}
	dh = 1
U:
	if dh != 0 {
		goto V
	}
	aa = Z
	bI = aB
W:
	gG = m.G1
	if gG == 0 {
		goto X
	}
	dm = aA
	dn = bI
Y:
	do = aa
	dp = dm
	dq = dn
Z:
	gI = m.G1
	if gI == 0 {
		goto aa
	}
	dr = do
	o = z
ab:
	J = dr
	ds = dp
	dt = dq
	du = A
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = m.G1
	if gK == 0 {
		goto ad
	}
	aC = ds
	D = dt
	ab = du
ae:
	gP = m.G1
	if gP == 0 {
		goto af
	}
	aD = J
	ac = aC
	bJ = D
	bK = ab
ag:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(d == 3) != 0 {
		goto ah
	}
	s = bJ
ai:
	hu = m.G1
	if hu == 0 {
		goto aj
	}
	aI = aD
	bQ = ac
	aJ = bK
ak:
	hw = m.G1
	if hw == 0 {
		goto al
	}
	bS = aI
am:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(d == 4) != 0 {
		goto an
	}
ao:
	ad = bS
b:
	hB = m.G1
	if hB == 0 {
		goto ap
	}
	aK = ad
	aL = bQ
aq:
	hC = m.G1
	if hC == 0 {
		goto ar
	}
	aM = s
as:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(d == 5) != 0 {
		goto at
	}
	bW = aM
au:
	h8 = m.G1
	if h8 == 0 {
		goto av
	}
aw:
	aQ = bW
ax:
	h9 = m.G1
	if h9 == 0 {
		goto ay
	}
	ae = aK
	bY = aL
	aR = aJ
az:
	ib = m.G1
	if ib == 0 {
		goto aA
	}
	aS = bY
aB:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(d == 6) != 0 {
		goto aC
	}
	bZ = ae
aD:
	ih = m.G1
	if ih == 0 {
		goto aE
	}
	dS = aS
aF:
	af = bZ
	b0 = dS
aG:
	ij = m.G1
	if ij == 0 {
		goto aH
	}
	dX = af
	b2 = b0
	b3 = aQ
	b4 = aR
aI:
	im = m.G1
	if im == 0 {
		goto aJ
	}
	b5 = dX
	K = b2
	u = b3
aK:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(d == 7) != 0 {
		goto aL
	}
	n = b5
aM:
	i9 = m.G1
	if i9 == 0 {
		goto aN
	}
	L = b4
aO:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(d == 8) != 0 {
		goto aP
	}
aQ:
	je = m.G1
	if je == 0 {
		goto aR
	}
	a3 = K
aS:
	jg = m.G1
	if jg == 0 {
		goto aT
	}
	a4 = a3
aU:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(d == 9) != 0 {
		goto aV
	}
aW:
	ej = a4
aX:
	jj = m.G1
	if jj == 0 {
		goto aY
	}
	ce = ej
	a5 = u
	a6 = L
aZ:
	jl = m.G1
	if jl == 0 {
		goto a0
	}
	cg = a5
a1:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(d == 10) != 0 {
		goto a2
	}
a3:
	ah = cg
c:
	jq = m.G1
	if jq == 0 {
		goto a4
	}
	a7 = ce
	a8 = ah
a5:
	jr = m.G1
	if jr == 0 {
		goto a6
	}
	a9 = n
a7:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(d == 11) != 0 {
		goto a8
	}
	ck = a9
a9:
	jX = m.G1
	if jX == 0 {
		goto ba
	}
bb:
	bd = ck
bc:
	jY = m.G1
	if jY == 0 {
		goto bd
	}
	cm = a7
	ai = a8
	be = a6
be:
	j0 = m.G1
	if j0 == 0 {
		goto bf
	}
	bf = cm
bg:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(d == 12) != 0 {
		goto bh
	}
	cn = ai
bi:
	j5 = m.G1
	if j5 == 0 {
		goto bj
	}
	et = bf
bk:
	co = et
	aj = cn
bl:
	j7 = m.G1
	if j7 == 0 {
		goto bm
	}
	ey = bd
	ez = co
	eA = aj
	eB = be
bn:
	eC = ey
	eD = ez
	eE = eA
	eF = eB
bo:
	ka = m.G1
	if ka != 0 {
		goto bp
	}
	eG = 10
bq:
	cq = eC
	eH = eD
	cr = eF
	ak = eG
br:
	kb = m.G1
	if kb == 0 {
		goto bs
	}
	eJ = eH
bt:
	kc = m.G1
	if kc == 0 {
		goto bu
	}
	eN = cq
bv:
	eO = eN
	eP = eJ
	cs = ak
	eQ = cr
	eR = e
	eS = o
bw:
	kf = m.G1
	if kf == 0 {
		goto bx
	}
	N = eO
	al = eP
	am = cs
	an = eQ
	ao = eR
	ap = eS
d:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(d == 13) != 0 {
		goto by
	}
bz:
	ki = m.G1
	if ki == 0 {
		goto bA
	}
	ct = N
	bh = al
	cu = am
	cv = an
	cw = ao
	cx = ap
bB:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(d == 14) != 0 {
		goto bC
	}
bD:
	kO = m.G1
	if kO == 0 {
		goto bE
	}
	cB = ct
	eZ = bh
	e0 = cu
	e1 = cv
	e2 = cw
	e3 = cx
bF:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(d == 15) != 0 {
		goto bG
	}
bH:
	lk = m.G1
	if lk == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 28
	fe = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(y)))
	fg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(y)+24))
	fl = *(*int32)(unsafe.Add(a, uint32(y)+8))
	q = ff
	cF = fg
	cG = fl
	cH = fh
	O = fi
	P = fj
	Q = fk
	goto q
a:
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = l
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 4
	lq = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = k
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 28
	m.StepsLeft = b
	return 0
r:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	d = fs
	goto s
t:
	fu = m.G0
	bk = fu - 400
	m.G0 = bk
	aq = base.B2i32(q == 0)
	w = bk
	c = bk
	goto u
v:
	if aq != 0 {
		N = q
		al = aq
		am = w
		an = O
		ao = P
		ap = Q
		goto d
	}
	cI = q & 3
	if cI != 0 {
		N = q
		al = cI
		am = w
		an = O
		ao = P
		ap = Q
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	fw = base.B2i32(cJ&31 != 12)
	if cJ&31 != 12 {
		N = q
		al = fw
		am = w
		an = O
		ao = P
		ap = Q
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cL = cK & -2
	bl = cL
	R = cK
	S = cL
	goto w
x:
	T = bl
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = base.B2i32(T == 17197264)
	if T == 17197264 {
		cO = T
		z = cM
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(T)+52))
	if bm != 0 {
		T = bm
		goto bJ
	}
	bn = bm
	bo = cM
	goto y
z:
	m.StepsLeft = b - 1
	Fn4013(m, S, 17197264)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		f = q
		g = bn
		h = w
		i = R
		j = S
		k = bo
		l = 0
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cP = q + 20
	cQ = c + 12
	if R&1 != 0 {
		goto bK
	}
	fC = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = fC
bL:
	base.MemoryCopy(m, cQ, cR, int32(384))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 340
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c + 356
	fD = *(*int32)(unsafe.Add(a, uint32(c)+348))
	r = fD
	bp = cQ
	goto E
bK:
	cR = cP
	goto bL
F:
	if r == 0 {
		goto bM
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c)+368))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+364))
	cS = fF + fG<<4
	fH = *(*int32)(unsafe.Add(a, uint32(cS-16)))
	if fH == 2 {
		goto bN
	}
	cU = 0
bO:
	bq = r + 1
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = bq
	G = bq
	A = cU
	H = base.B2i32(uint32(bq) < 256)
	goto G
bM:
	eO = r
	eP = bp
	cs = 2
	eQ = R
	eR = S
	eS = z
	goto bw
bN:
	cT = *(*int32)(unsafe.Add(a, uint32(cS-12)))
	cU = base.B2i32(cT == 3) | base.B2i32(cT == 5)
	goto bO
H:
	if H != 0 {
		bC = G
		bD = w
		goto M
	}
	if 1073741824 <= uint32(G) {
		ct = r
		bh = G
		cu = w
		cv = A
		cw = H
		cx = z
		goto bB
	}
	U = G << 2
	ar = c + 8
	goto I
J:
	V = 0
	fK = m.G1
	if fK == 2 {
		goto bP
	}
	br = ar
	W = U
	bs = 1
	cV = V
	cW = V
	as = V
	at = V
bQ:
	fW = m.G1
	if fW == 2 {
		goto bR
	}
	au = V
bS:
	f3 = m.G1
	if f3 == 0 {
		goto bT
	}
	av = cV
	aw = cW
bU:
	f5 = m.G1
	if f5 == 0 {
		goto bV
	}
	ax = br
bW:
	f7 = m.G1
	cY = 0
	if base.B2i32(f7 == cY)|base.B2i32(au == cY) != 0 {
		goto bX
	}
bY:
	f9 = m.G1
	if f9 == 0 {
		goto bZ
	}
	X = ax
b0:
	ga = m.G1
	if ga == 0 {
		goto b1
	}
	ay = av
b2:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(au == 1) != 0 {
		goto b3
	}
	I = ay
b4:
	ge = m.G1
	if ge == 0 {
		goto b5
	}
	bt = as
	bu = at
b6:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(au == 2) != 0 {
		goto b7
	}
	bv = X
b8:
	gj = m.G1
	if gj == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c6 = 1
	gu = m.G1
	if gu == c6 {
		f = r
		g = U
		h = ar
		i = A
		j = H
		k = z
		l = c6
		goto a
	}
	bB = c5
	goto K
bP:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 28
	fO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(B)))
	fQ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(B)+16))
	fT = *(*int32)(unsafe.Add(a, uint32(B)+20))
	fU = *(*int32)(unsafe.Add(a, uint32(B)+24))
	fV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	br = fP
	W = fV
	bs = fQ
	cV = fR
	cW = fS
	as = fT
	at = fU
	goto bQ
e:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = bA
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bw
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = by
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = bz
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 28
	c5 = 0
	goto i
bR:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	au = f2
	goto bS
bT:
	f4 = m.G0
	cX = f4 - 16
	m.G0 = cX
	av = base.B2i32(0 <= W)
	aw = cX
	goto bU
bV:
	if av != 0 {
		X = br
		goto b0
	}
	f6 = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = f6
	goto bW
bX:
	cZ = 0
	m.StepsLeft = b - 1
	Fn3987(m, ax, 16965377, cZ)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		bw = ax
		bx = av
		by = as
		bz = at
		bA = cZ
		goto e
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	c0 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = c0
	ay = c0
	goto b2
b3:
	c1 = 0
	m.StepsLeft = b - 1
	gc = Fn4453(m, ay, c1, 32794, 1610612736, c1, 16)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	gd = m.G1
	if gd == c2 {
		bw = X
		bx = ay
		by = as
		bz = at
		bA = c2
		goto e
	}
	I = gc
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn4463(m)
	a = m.M
	b = m.StepsLeft
	c3 = I + 12
	gf = 0
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(gf)
	c4 = I + 4
	*(*int64)(unsafe.Add(a, uint32(c4))) = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = I
	bt = c3
	bu = c4
	goto b6
b7:
	m.StepsLeft = b - 1
	gh = Fn4586(m, W)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		bw = X
		bx = I
		by = bt
		bz = bu
		bA = 2
		goto e
	}
	bv = gh
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(I+8))) = W
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(bs)
	m.G0 = aw + 16
	c5 = bv
	goto i
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	bE = bD - (bC<<2+15)&-16
	m.G0 = bE
	c7 = base.B2i32(1073741824 <= uint32(r))
	if 1073741824 <= uint32(r) {
		cB = r
		eZ = c7
		e0 = bE
		e1 = A
		e2 = H
		e3 = z
		goto bF
	}
	c8 = c7
	c9 = bE
	goto O
P:
	db = r << 2
	dc = 0
	dd = base.B2i32(db == dc)
	if dd == dc {
		goto ca
	}
	df = dd
cb:
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = Y
	az = base.B2i32(A == 0)
	bF = df
	e = c + 56
	goto Q
ca:
	de = *(*int32)(unsafe.Add(a, uint32(c)+352))
	base.MemoryCopy(m, Y, de, db)
	df = de
	goto cb
R:
	if az != 0 {
		do = az
		dp = bF
		dq = Y
		goto Z
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dg = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	Z = bG
	aA = base.B2i32(uint32(dg) < uint32(gz))
	aB = dg
	goto S
T:
	dh = gA
	goto U
V:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(d == 2) != 0 {
		goto cc
	}
	bH = Z
cd:
	gE = m.G1
	if gE != 0 {
		goto ce
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	di = gF
cf:
	aa = bH
	bI = di
	goto W
cc:
	m.StepsLeft = b - 1
	gC = Fn105(m, Z, 0, e)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		f = Z
		g = aA
		h = aB
		i = A
		j = e
		k = z
		l = 2
		goto a
	}
	bH = gC
	goto cd
ce:
	di = aB
	goto cf
X:
	dj = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	dk = 2
	*(*int32)(unsafe.Add(a, uint32(dj+bI<<(uint(dk)%32)))) = dk
	gH = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dl = gH + 1
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = dl
	dm = dj
	dn = dl
	goto Y
aa:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dr = gJ
	o = c + 36
	goto ab
ad:
	gL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gM = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dv = gL + gM<<4
	gN = *(*int32)(unsafe.Add(a, uint32(dv-16)))
	gO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aC = dv
	D = gO
	ab = gN
	goto ae
af:
	switch ab - 1 {
	case 0:
		goto cg
	case 1:
		dX = J
		b2 = aC
		b3 = D
		b4 = ab
		goto aI
	default:
	}
	dw = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(dw+gQ<<2-4)))
	cq = J
	eH = dw
	cr = ab
	ak = gR
	goto br
cg:
	dx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(aC-8)))
	dz = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aD = dz + dy<<2
	ac = dx - dy
	bJ = dz
	bK = dx
	goto ag
ah:
	bL = 0
	gT = m.G1
	if gT == 2 {
		goto ch
	}
	E = ac
	aF = aD
	dA = bL
	bM = bL
ci:
	g2 = m.G1
	if g2 == 2 {
		goto cj
	}
	bN = bL
ck:
	g9 = m.G1
	if g9 == 0 {
		goto cl
	}
	aG = dA
cm:
	hb = m.G1
	dB = 0
	if base.B2i32(hb == dB)|base.B2i32(bN == dB) != 0 {
		goto cn
	}
	t = aG
co:
	he = m.G1
	if he != 0 {
		goto cp
	}
	bO = base.B2i32(E <= 0)
cq:
	hf = m.G1
	if hf == 0 {
		goto cr
	}
cs:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(bN == 1) != 0 {
		goto ct
	}
cu:
	hi = m.G1
	if hi == 0 {
		goto cv
	}
f:
	hj = m.G1
	if hj == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ht = m.G1
	if ht == 1 {
		f = aD
		g = ac
		h = bJ
		i = bK
		j = e
		k = o
		l = 3
		goto a
	}
	s = bP
	goto ai
ch:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 16
	gX = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(aE)))
	gZ = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	E = gY
	aF = g1
	dA = gZ
	bM = g0
	goto ci
j:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = dG
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = E
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = dF
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 16
	bP = 0
	goto g
cj:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	bN = g8
	goto ck
cl:
	ha = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = ha
	goto cm
cn:
	m.StepsLeft = b - 1
	hc = Fn3057(m, aG, E)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		dE = aG
		dF = bM
		dG = 0
		goto j
	}
	t = hc
	goto co
cp:
	bO = bM
	goto cq
cr:
	if bO != 0 {
		goto f
	}
	if aF == 0 {
		goto f
	}
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn3061(m, t, 0, E, aF, t)
	a = m.M
	b = m.StepsLeft
	dC = 1
	hh = m.G1
	if hh == dC {
		dE = t
		dF = bO
		dG = dC
		goto j
	}
	goto cu
cv:
	dD = *(*int32)(unsafe.Add(a, uint32(t)))
	if dD&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(t+12))) = E
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dD&-4161537 | E<<15
	bP = t
	goto g
cw:
	bP = t
	goto g
aj:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	dJ = dI - ac
	*(*int32)(unsafe.Add(a, uint32(dH)+8)) = dJ
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	aI = base.B2i32(hv != 1)
	bQ = dJ
	aJ = dI
	goto ak
al:
	if aI != 0 {
		ad = aI
		goto b
	}
	hx = base.B2i32(s == 0)
	if s == 0 {
		ad = hx
		goto b
	}
	dK = s & 3
	if dK != 0 {
		ad = dK
		goto b
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	bR = hy & 8
	if bR != 0 {
		ad = bR
		goto b
	}
	bS = bR
	goto am
an:
	m.StepsLeft = b - 1
	Fn8425(m, s)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		f = bS
		g = bQ
		h = s
		i = aJ
		j = e
		k = o
		l = 4
		goto a
	}
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = s
	dL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = dL
	aL = base.B2i32(dL == 0)
	goto aq
ar:
	if aL != 0 {
		aQ = s
		goto ax
	}
	aM = c + 396
	goto as
at:
	dM = 2
	hE = m.G1
	if hE == dM {
		goto cx
	}
	aO = aK
	bT = 1
	bU = aM
	bV = dM
cy:
	hN = m.G1
	hO = m.G1
	if hO == 2 {
		goto cz
	}
	dN = 0
cA:
	if base.B2i32(hN == 0)|base.B2i32(dN == 0) != 0 {
		goto cB
	}
	dP = aO
cC:
	hX = m.G1
	if hX == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	h7 = m.G1
	if h7 == 1 {
		f = aK
		g = aL
		h = aM
		i = aJ
		j = e
		k = o
		l = 5
		goto a
	}
	bW = dQ
	goto au
cx:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 16
	hI = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	hK = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aO = hJ
	bT = hK
	bU = hL
	bV = hM
	goto cy
cE:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = dO
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bV
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 16
	dQ = 0
	goto k
cz:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	dN = hU
	goto cA
cB:
	dO = 0
	m.StepsLeft = b - 1
	hV = Fn6415(m, aO, bT, bU, bV, dO)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		goto cE
	}
	dP = hV
	goto cC
cD:
	dQ = dP
	goto k
av:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = bW
	goto aw
ay:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dR = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	ae = bX
	bY = dR
	aR = base.B2i32(uint32(dR) < uint32(ia))
	goto az
aA:
	if aR != 0 {
		af = ae
		b0 = bY
		goto aG
	}
	ic = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aS = ic
	goto aB
aC:
	m.StepsLeft = b - 1
	ie = Fn105(m, ae, aS, e)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		f = ae
		g = aS
		h = aQ
		i = aR
		j = e
		k = o
		l = 6
		goto a
	}
	bZ = ie
	goto aD
aE:
	ii = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	dS = ii
	goto aF
aH:
	dT = *(*int32)(unsafe.Add(a, uint32(af)+12))
	dU = dT + b0<<2
	*(*int32)(unsafe.Add(a, uint32(dU))) = aQ
	ik = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dV = 1
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ik + dV
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	il = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	dW = il - dV
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = dW
	eC = b1
	eD = dU
	eE = dW
	eF = dT
	goto bo
aJ:
	dY = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	in = *(*int32)(unsafe.Add(a, uint32(b2-8)))
	dZ = dY - in
	b5 = dY
	K = int32(uint32(dZ) >> 1)
	u = dZ
	goto aK
aL:
	aT = 0
	ip = m.G1
	if ip == 2 {
		goto cF
	}
	p = K
	d0 = aT
	b6 = aT
	ag = aT
cG:
	iy = m.G1
	if iy == 2 {
		goto cH
	}
	aV = aT
cI:
	iF = m.G1
	if iF != 0 {
		goto cJ
	}
	aW = base.B2i32(p < 0)
cK:
	iG = m.G1
	if iG == 0 {
		goto cL
	}
	aX = aW
	aY = b6
cM:
	iI = m.G1
	d2 = 0
	if base.B2i32(iI == d2)|base.B2i32(aV == d2) != 0 {
		goto cN
	}
	v = aX
cO:
	iL = m.G1
	if iL == 0 {
		goto cP
	}
	aZ = aY
cQ:
	iM = m.G1
	if iM == 0 {
		goto cR
	}
	a0 = aZ
	a1 = ag
cS:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(aV == 1) != 0 {
		goto cT
	}
	d5 = p
cU:
	iR = m.G1
	if iR == 0 {
		goto cV
	}
	d7 = d5
cW:
	d8 = d7
	d9 = a0
	ea = a1
cX:
	iT = m.G1
	if iT == 0 {
		goto cY
	}
	eb = d8
	ec = v
	ed = d9
	ee = ea
cZ:
	iU = m.G1
	if iU == 0 {
		goto c0
	}
	b7 = eb
c1:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(aV == 2) != 0 {
		goto c2
	}
c3:
	iY = m.G1
	if iY == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i8 = m.G1
	if i8 == 1 {
		f = b5
		g = K
		h = u
		i = b4
		j = e
		k = o
		l = 7
		goto a
	}
	n = ef
	goto aM
cF:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 16
	it = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = *(*int32)(unsafe.Add(a, uint32(aU)))
	iv = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	ix = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	p = iu
	d0 = ix
	b6 = iv
	ag = iw
	goto cG
h:
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = cc
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 4
	i4 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = b8
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = cb
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 16
	ef = 0
	goto l
cH:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 4
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	aV = iE
	goto cI
cJ:
	aW = d0
	goto cK
cL:
	if aW != 0 {
		eb = p
		ec = aW
		ed = b6
		ee = ag
		goto cZ
	}
	iH = *(*int32)(unsafe.Add(a, _consts[3]))
	if 4 < uint32(p) {
		goto m
	}
	if uint32(p) <= 2 {
		goto m
	}
	d1 = p<<3 + 20
c5:
	aX = iH
	aY = d1
	goto cM
m:
	d1 = 40
	goto c5
cN:
	m.StepsLeft = b - 1
	iJ = Fn4457(m, aX, 8, aY)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		b8 = p
		b9 = aX
		ca = aY
		cb = ag
		cc = 0
		goto h
	}
	v = iJ
	goto cO
cP:
	*(*int64)(unsafe.Add(a, uint32(v+12))) = 2
	aZ = base.B2i32(uint32(p) < 5)
	goto cQ
cR:
	if aZ != 0 {
		d8 = p
		d9 = aZ
		ea = ag
		goto cX
	}
	iN = *(*int32)(unsafe.Add(a, uint32(v)))
	if iN&16777216 != 0 {
		goto c6
	}
	d3 = 17967488
c7:
	a0 = v + 16
	a1 = d3
	goto cS
c6:
	d3 = 17967376
	goto c7
cT:
	m.StepsLeft = b - 1
	iP = Fn7444(m, a0, a1, p)
	a = m.M
	b = m.StepsLeft
	d4 = 1
	iQ = m.G1
	if iQ == d4 {
		b8 = p
		b9 = v
		ca = a0
		cb = a1
		cc = d4
		goto h
	}
	d5 = iP
	goto cU
cV:
	iS = *(*int32)(unsafe.Add(a, uint32(v)))
	d6 = iS | 32768
	*(*int32)(unsafe.Add(a, uint32(v))) = d6
	d7 = d6
	goto cW
cY:
	ef = v
	goto l
c0:
	iV = *(*int32)(unsafe.Add(a, _consts[0]))
	b7 = iV
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn3987(m, b7, 16965416, 0)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		b8 = b7
		b9 = ec
		ca = ed
		cb = ee
		cc = 2
		goto h
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ja = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	jb = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	L = (ja-u)<<2 + jb
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn4794(m, u, L, n)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		f = n
		g = K
		h = u
		i = L
		j = e
		k = o
		l = 8
		goto a
	}
	goto aQ
aR:
	eh = *(*int32)(unsafe.Add(a, uint32(n)))
	if eh&32768 == 0 {
		goto c8
	}
	jf = *(*int32)(unsafe.Add(a, uint32(n+28)))
	ei = jf
c9:
	a3 = base.B2i32(uint32(K) <= uint32(ei))
	goto aS
c8:
	ei = int32(uint32(eh)>>16) & 15
	goto c9
aT:
	if a3 != 0 {
		ej = a3
		goto aX
	}
	a4 = c + 12
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn113(m, o, a4, u, L)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		f = n
		g = a4
		h = u
		i = L
		j = e
		k = o
		l = 9
		goto a
	}
	goto aW
aY:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ek = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = ek - u
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	ce = cd
	a5 = base.B2i32(jk != 1)
	a6 = ek
	goto aZ
a0:
	if a5 != 0 {
		ah = a5
		goto c
	}
	jm = base.B2i32(n == 0)
	if n == 0 {
		ah = jm
		goto c
	}
	el = n & 3
	if el != 0 {
		ah = el
		goto c
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	cf = jn & 8
	if cf != 0 {
		ah = cf
		goto c
	}
	cg = cf
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn8425(m, n)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		f = n
		g = ce
		h = cg
		i = a6
		j = e
		k = o
		l = 10
		goto a
	}
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = n
	em = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = base.B2i32(em == 0)
	a8 = em
	goto a5
a6:
	if a7 != 0 {
		bd = n
		goto bc
	}
	a9 = c + 396
	goto a7
a8:
	en = 2
	jt = m.G1
	if jt == en {
		goto da
	}
	bb = a8
	ch = 1
	ci = a9
	cj = en
db:
	jC = m.G1
	jD = m.G1
	if jD == 2 {
		goto dc
	}
	eo = 0
dd:
	if base.B2i32(jC == 0)|base.B2i32(eo == 0) != 0 {
		goto de
	}
	eq = bb
df:
	jM = m.G1
	if jM == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	jW = m.G1
	if jW == 1 {
		f = a9
		g = a7
		h = a8
		i = a6
		j = e
		k = o
		l = 11
		goto a
	}
	ck = er
	goto a9
da:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 16
	jx = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(jx)))
	jy = *(*int32)(unsafe.Add(a, uint32(ba)))
	jz = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	jB = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = jy
	ch = jz
	ci = jA
	cj = jB
	goto db
dh:
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = ep
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 4
	jS = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = cj
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 16
	er = 0
	goto n
dc:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 4
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	eo = jJ
	goto dd
de:
	ep = 0
	m.StepsLeft = b - 1
	jK = Fn6415(m, bb, ch, ci, cj, ep)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		goto dh
	}
	eq = jK
	goto df
dg:
	er = eq
	goto n
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = ck
	goto bb
bd:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	es = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	jZ = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	cm = es
	ai = cl
	be = base.B2i32(uint32(es) < uint32(jZ))
	goto be
bf:
	if be != 0 {
		co = cm
		aj = ai
		goto bl
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bf = j1
	goto bg
bh:
	m.StepsLeft = b - 1
	j3 = Fn105(m, ai, bf, e)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		f = bd
		g = bf
		h = ai
		i = be
		j = e
		k = o
		l = 12
		goto a
	}
	cn = j3
	goto bi
bj:
	j6 = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	et = j6
	goto bk
bm:
	eu = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ev = eu + co<<2
	*(*int32)(unsafe.Add(a, uint32(ev))) = bd
	j8 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ew = 1
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = j8 + ew
	cp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	j9 = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	ex = j9 - ew
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = ex
	ey = cp
	ez = ev
	eA = ex
	eB = eu
	goto bn
bp:
	eG = eE
	goto bq
bs:
	eI = base.B2i32(ak == 10)
	if ak == 10 {
		J = cq
		ds = eI
		dt = ak
		du = cr
		goto ac
	}
	eJ = eI
	goto bt
bu:
	bg = c + 8
	kd = *(*int32)(unsafe.Add(a, uint32(bg)))
	if kd == 0 {
		goto o
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bg)))
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(bg))) = eL
	if eK == eL {
		goto o
	}
	eM = eK + 4
	ke = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int64)(unsafe.Add(a, uint32(eM))) = 0
	m.StepsLeft = b - 1
	Fn4609(m, ke)
	a = m.M
	b = m.StepsLeft
o:
	eN = bg
	goto bv
bx:
	m.G0 = c + 400
	m.StepsLeft = b
	return cs
by:
	m.StepsLeft = b - 1
	Fn4014(m, N, 16828108)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		f = N
		g = al
		h = am
		i = an
		j = ao
		k = ap
		l = 13
		goto a
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	eT = 0
	kk = m.G1
	if kk == 2 {
		goto di
	}
	cy = bh
	eV = eT
dj:
	kr = m.G1
	if kr == 2 {
		goto dk
	}
	eW = eT
dl:
	ky = m.G1
	if ky == 0 {
		goto dm
	}
	cz = cy
	cA = eV
dn:
	kB = m.G1
	eX = 0
	if base.B2i32(kB == eX)|base.B2i32(eW == eX) != 0 {
		goto do
	}
dp:
	kD = m.G1
	if kD == 0 {
		goto dq
	}
dr:
	kN = m.G1
	if kN == 1 {
		f = ct
		g = bh
		h = cu
		i = cv
		j = cw
		k = cx
		l = 14
		goto a
	}
	goto bD
di:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 8
	ko = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(ko)))
	kp = *(*int32)(unsafe.Add(a, uint32(eU)))
	kq = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	cy = kp
	eV = kq
	goto dj
ds:
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = 0
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 4
	kJ = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = cz
	*(*int32)(unsafe.Add(a, uint32(eY)+4)) = cA
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 8
	goto dr
dk:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 4
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	eW = kx
	goto dl
dm:
	kz = m.G0
	bi = kz - 16
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi))) = cy
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = 4
	kA = *(*int32)(unsafe.Add(a, _consts[0]))
	cz = kA
	cA = bi
	goto dn
do:
	m.StepsLeft = b - 1
	Fn3987(m, cz, 16958565, cA)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		goto ds
	}
	goto dp
dq:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	e4 = 0
	kQ = m.G1
	if kQ == 2 {
		goto dt
	}
	cC = 4
	e6 = e4
du:
	kX = m.G1
	if kX == 2 {
		goto dv
	}
	e7 = e4
dw:
	k4 = m.G1
	if k4 == 0 {
		goto dx
	}
	cD = cC
	cE = e6
dy:
	k7 = m.G1
	e8 = 0
	if base.B2i32(k7 == e8)|base.B2i32(e7 == e8) != 0 {
		goto dz
	}
dA:
	k9 = m.G1
	if k9 == 0 {
		goto dB
	}
dC:
	lj = m.G1
	if lj == 1 {
		f = cB
		g = eZ
		h = e0
		i = e1
		j = e2
		k = e3
		l = 15
		goto a
	}
	goto bH
dt:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 8
	kU = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = *(*int32)(unsafe.Add(a, uint32(e5)))
	kW = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	cC = kV
	e6 = kW
	goto du
dD:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = 0
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 4
	lf = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = cD
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = cE
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 8
	goto dC
dv:
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 - 4
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	e7 = k3
	goto dw
dx:
	k5 = m.G0
	bj = k5 - 16
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj))) = cC
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = cB
	k6 = *(*int32)(unsafe.Add(a, _consts[0]))
	cD = k6
	cE = bj
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn3987(m, cD, 16958565, cE)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		goto dD
	}
	goto dA
dB:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, cZ, c0, c1, c2, c3, z, c4, c5, c6, c7, c8, c9, da, e, c int32
	var D, bY, r, bZ, q, db, dc, dd, de, df, dg, dh, g, di, b0, b1 int32
	var aU, E, dj, b2, b3, dk, dl, dm, dn, do, aV, dp, dq, s, b4, dr int32
	var ds, dt, du, dv, dw, dx, N, dy, aW, dz, dA, b5, b6, aX, dB, b7 int32
	var dC, dD, b8, dE, dF, O, dG, dH, b9, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, ca, dR, dS, cb, dT, Z, aa, dU, dV, dW, dX, dY, dZ, aY int32
	var d0, d1, d2, d3, d4, av, d5, cc, cd, ce, aZ, a0, d6, ab, d7, d8 int32
	var d9, ea, eb, ac, ec, ed, ee, ef, eg, ad, P, cf, cg, a1, eh, ei int32
	var ej, ek, el, em, en, aw, eo, ep, ch, eq, er, a2, A, es, ax, et int32
	var ci, eu, ev, ay, ew, ex, az, ey, ez, cj, eA, a3, eB, eC, eD, a4 int32
	var a5, a6, eE, ck, eF, eG, eH, a7, a8, a9, ba, bb, eI, eJ, eK, eL int32
	var eM, eN, ae, eO, eP, eQ, cl, eR, eS, cm, f, bc, eT, aA, eU, eV int32
	var af, eW, cn, eX, co, eY, eZ, bd, e0, be, e1, e2, aB, e3, e4, e5 int32
	var bf, e6, aC, e7, e8, ag, e9, cp, fa, cq, fb, fc, bg, fd, bh, fe int32
	var ff, aD, fg, fh, fi, aE, fj, fk, fl, ah, fm, cr, fn, fo, fp, bi int32
	var fq, bj, fr, fs, aF, ft, fu, fv, aG, fw, fx, fy, ai, fz, cs, fA int32
	var fB, fC, bk, fD, bl, fE, fF, aH, fG, fH, fI, aI, fJ, fK, fL, aj int32
	var fM, ct, fN, fO, fP, bm, fQ, bn, fR, fS, aJ, fT, fU, fV, aK, fW int32
	var fX, fY, ak, fZ, cu, f0, f1, f2, bo, f3, bp, f4, f5, aL, f6, f7 int32
	var f8, v, f9, ga, al, gb, cv, gc, gd, ge, bq, gf, br, gg, gh, aM int32
	var gi, gj, gk, F, gl, gm, am, gn, cw, gp, gq, gr, bs, gs, bt, gt int32
	var gu, Q, gv, gw, gx, aN, gy, gz, gA, bu, gB, B, w, x, y, gC int32
	var gD, gE, aO, gF, gG, gH, aP, gI, gJ, gK, cx, R, bv, bw, G, gL int32
	var aQ, S, gM, gN, gO, gP, gQ, u, T, gR, cy, gS, gT, gU, gV, gW int32
	var bx, gX, gY, t, cz, gZ, g0, g1, g2, g3, g4, g5, U, g6, by, g7 int32
	var g8, cA, cB, bz, g9, cC, ha, hb, cD, hc, hd, V, he, hf, cE, hg int32
	var hh, hi, hj, hk, hl, hm, hn, ho, cF, hp, hq, cG, hr, an, ao, hs int32
	var ht, hu, hv, hw, hx, bA, hy, hz, hA, hB, hC, bB, hD, hE, hF, hG int32
	var hH, ap, hI, hJ, hK, hL, hM, bC, bD, aR, cH, cI, hN, hO, hP, hQ int32
	var hR, hS, hT, cJ, hU, hV, bE, cK, hW, hX, hY, bF, bG, hZ, cL, h0 int32
	var h1, cM, h2, h3, h4, h5, h6, h7, h8, aq, h9, ia, ib, cN, ic, H int32
	var id, cO, ie, ig, bH, ih, ii, ij, I, ar, J, aS, ik, il, im, in int32
	var cP, bI, bJ, bK, bL, bM, io, ip, aT, iq, ir, is, cQ, cR, cS, cT int32
	var cU, cV, it, iu, bN, iv, iw, ix, h, i, j, k, l, n, o, iy int32
	var iz, iA, iB, iC, iD, C, iE, iF, iG int32
	var iH, bO, iI, K, iJ, iK, bP, bQ, iL, bR, bS, cW, iM, as, W, d float64
	var iN, L, iO, iP, bT, bU, iQ, bV, bW, cX, iR, at, X, au, bX, cY float64
	var p float64
	_ = eF
	Y = 0
	cZ = m.G1
	if cZ == 2 {
		goto o
	}
	e = l0
	c = l1
	D = l2
	bY = Y
	r = Y
	bZ = Y
	q = Y
	bO = float64(0)
p:
	db = m.G1
	if db == 2 {
		goto q
	}
	g = Y
r:
	di = m.G1
	if di == 0 {
		goto s
	}
	aU = bY
	E = bZ
t:
	dj = m.G1
	b2 = 0
	if base.B2i32(dj == b2)|base.B2i32(g == b2) != 0 {
		goto u
	}
	d = bO
v:
	d4 = m.G1
	if d4 != 0 {
		goto w
	}
	av = base.F64_ne(d, d)
x:
	d5 = m.G1
	if d5 == 0 {
		goto y
	}
	a0 = av
z:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
B:
	eS = m.G1
	if eS != 0 {
		goto C
	}
	cm = 4598323
D:
	f = cm
	bc = a0
j:
	eT = m.G1
	if eT != 0 {
		goto E
	}
	aA = base.B2i32(c == 2)
F:
	eU = m.G1
	if eU == 0 {
		goto G
	}
	af = aA
H:
	eW = m.G1
	if af != 0 {
		goto I
	}
	cn = 1
J:
	if cn != 0 {
		goto K
	}
	be = af
L:
	e1 = m.G1
	if e1 == 0 {
		goto M
	}
	aB = be
N:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	bf = aB
P:
	e6 = m.G1
	if e6 != 0 {
		goto Q
	}
	aC = base.B2i32(bf != 2)
R:
	e7 = m.G1
	if e7 == 0 {
		goto S
	}
	ag = aC
T:
	e9 = m.G1
	if ag != 0 {
		goto U
	}
	cp = 1
V:
	if cp != 0 {
		goto W
	}
	bh = ag
X:
	fe = m.G1
	if fe == 0 {
		goto Y
	}
	aD = bh
Z:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
	aE = aD
ab:
	fj = m.G1
	if fj == 0 {
		goto ac
	}
	ah = aE
ad:
	fm = m.G1
	if ah != 0 {
		goto ae
	}
	cr = 1
af:
	if cr != 0 {
		goto ag
	}
	bj = ah
ah:
	fr = m.G1
	if fr == 0 {
		goto ai
	}
	aF = bj
aj:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(g == 7) != 0 {
		goto ak
	}
	aG = aF
al:
	fw = m.G1
	if fw == 0 {
		goto am
	}
	ai = aG
an:
	fz = m.G1
	if ai != 0 {
		goto ao
	}
	cs = 1
ap:
	if cs != 0 {
		goto aq
	}
	bl = ai
ar:
	fE = m.G1
	if fE == 0 {
		goto as
	}
	aH = bl
at:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(g == 9) != 0 {
		goto au
	}
	aI = aH
av:
	fJ = m.G1
	if fJ == 0 {
		goto aw
	}
	aj = aI
ax:
	fM = m.G1
	if aj != 0 {
		goto ay
	}
	ct = 1
az:
	if ct != 0 {
		goto aA
	}
	bn = aj
aB:
	fR = m.G1
	if fR == 0 {
		goto aC
	}
	aJ = bn
aD:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(g == 11) != 0 {
		goto aE
	}
	aK = aJ
aF:
	fW = m.G1
	if fW == 0 {
		goto aG
	}
	ak = aK
aH:
	fZ = m.G1
	if ak != 0 {
		goto aI
	}
	cu = 1
aJ:
	if cu != 0 {
		goto aK
	}
	bp = ak
aL:
	f4 = m.G1
	if f4 == 0 {
		goto aM
	}
	aL = bp
aN:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(g == 13) != 0 {
		goto aO
	}
	v = r
aP:
	f9 = m.G1
	if f9 == 0 {
		goto aQ
	}
	al = aL
aR:
	gb = m.G1
	if al != 0 {
		goto aS
	}
	cv = 1
aT:
	if cv != 0 {
		goto aU
	}
	br = al
aV:
	gg = m.G1
	if gg == 0 {
		goto aW
	}
	aM = br
aX:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(g == 15) != 0 {
		goto aY
	}
	F = q
aZ:
	gl = m.G1
	if gl == 0 {
		goto a0
	}
	am = aM
a1:
	gn = m.G1
	if am != 0 {
		goto a2
	}
	cw = 1
a3:
	if cw != 0 {
		goto a4
	}
	bt = am
a5:
	gt = m.G1
	if gt == 0 {
		goto a6
	}
	Q = bt
a7:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(g == 17) != 0 {
		goto a8
	}
	aN = c
a9:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(g == 18) != 0 {
		goto ba
	}
	bu = aN
bb:
	gB = m.G1
	if gB == 0 {
		R = bu
		bv = Q
		bw = v
		G = F
		goto bc
	}
	B = bu
	w = Q
	x = v
	y = F
d:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(g == 19) != 0 {
		goto bd
	}
	aO = B
be:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(g == 20) != 0 {
		goto bf
	}
	aP = aO
bg:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(g == 21) != 0 {
		goto bh
	}
	cx = aP
bi:
	R = cx
	bv = w
	bw = x
	G = y
bc:
	gL = m.G1
	if gL == 0 {
		goto bj
	}
	aQ = bv
	S = bw
bk:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(g == 22) != 0 {
		goto bl
	}
bm:
	gO = m.G1
	if gO == 0 {
		goto bn
	}
	u = R
	T = aQ
bo:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(g == 23) != 0 {
		goto bp
	}
	au = d
bq:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(g == 24) != 0 {
		goto br
	}
	H = e
bs:
	id = m.G1
	if id == 0 {
		goto bt
	}
	ar = u
	J = f
	aS = S
bu:
	ik = m.G1
	if ik == 0 {
		goto bv
	}
bw:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(g == 25) != 0 {
		goto bx
	}
h:
	in = m.G1
	if in == 0 {
		goto by
	}
	cP = H
	bI = ar
	bJ = J
	bK = T
	bL = aS
	bM = G
	bX = au
bz:
	io = m.G1
	if io == 0 {
		goto bA
	}
	aT = cP
bB:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(g == 26) != 0 {
		goto bC
	}
bD:
	is = m.G1
	if is == 0 {
		goto bE
	}
	cQ = aT
	cR = bI
	cS = bJ
	cT = bK
	cU = bL
	cV = bM
	cY = bX
bF:
	it = m.G1
	if it == 0 {
		goto bG
	}
	bN = cQ
bH:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(g == 27) != 0 {
		goto bI
	}
bJ:
	ix = m.G1
	if ix == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 36
	c3 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(z)))
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	iH = *(*float64)(unsafe.Add(a, uint32(z)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	c8 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	c9 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	da = *(*int32)(unsafe.Add(a, uint32(z)+4))
	e = c4
	c = da
	D = c5
	bY = c6
	r = c7
	bZ = c8
	q = c9
	bO = iH
	goto p
a:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = o
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*float64)(unsafe.Add(a, uint32(C)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = n
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 36
	m.StepsLeft = b
	return 0
q:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	g = dh
	goto r
s:
	b0 = m.G0
	b1 = b0 - 16
	m.G0 = b1
	aU = b0
	E = b1
	goto t
u:
	b3 = 0
	dk = m.G1
	if dk == 2 {
		goto bL
	}
	s = D
	b4 = b3
	K = float64(0)
bM:
	dr = m.G1
	if dr == 2 {
		goto bN
	}
	N = b3
bO:
	dy = m.G1
	if dy != 0 {
		goto bP
	}
	aW = base.B2i32(s == 0)
bQ:
	dz = m.G1
	if dz == 0 {
		goto bR
	}
	aX = aW
bS:
	dB = m.G1
	b7 = 0
	if base.B2i32(dB == b7)|base.B2i32(N == b7) != 0 {
		goto bT
	}
bU:
	dD = m.G1
	if dD == 0 {
		goto bV
	}
	b8 = aX
bW:
	dE = m.G1
	if dE == 0 {
		goto bX
	}
	O = b8
bY:
	dG = m.G1
	if dG == 0 {
		goto bZ
	}
b0:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(N == 1) != 0 {
		goto b1
	}
	bP = K
b2:
	dJ = m.G1
	if dJ == 0 {
		goto b3
	}
	bQ = bP
b4:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(N == 2) != 0 {
		goto b5
	}
	bR = bQ
b6:
	dM = m.G1
	if dM == 0 {
		goto b7
	}
	bS = bR
b8:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(N == 3) != 0 {
		goto b9
	}
ca:
	dP = m.G1
	if dP == 0 {
		goto cb
	}
	cW = bS
cc:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(N == 4) != 0 {
		goto cd
	}
	cb = s
ce:
	dT = m.G1
	if dT == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d3 = m.G1
	if d3 == 1 {
		h = e
		i = c
		j = D
		k = aU
		l = r
		n = q
		p = bO
		o = 0
		goto a
	}
	d = W
	goto v
bL:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(aV)))
	dq = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	iI = *(*float64)(unsafe.Add(a, uint32(aV)+8))
	s = dp
	b4 = dq
	K = iI
	goto bM
e:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = aa
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = s
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = Z
	*(*float64)(unsafe.Add(a, uint32(aY)+8)) = as
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 16
	W = float64(0)
	goto b
bN:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	N = dx
	goto bO
bP:
	aW = b4
	goto bQ
bR:
	if aW == 0 {
		goto cg
	}
ch:
	b5 = 0
	b6 = base.B2i32(s&1 == b5)
	if b6 == b5 {
		goto ci
	}
	aX = b6
	goto bS
cg:
	dA = base.B2i32(s&3 == 0)
	if s&3 == 0 {
		b8 = dA
		goto bW
	}
	goto ch
ci:
	W = base.F64_convert_i32_s(s >> 1)
	goto b
bT:
	m.StepsLeft = b - 1
	Fn4030(m, s, 16798879)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		Z = aX
		as = K
		aa = 0
		goto e
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	dF = *(*int32)(unsafe.Add(a, uint32(s)))
	O = dF&31 - 4
	goto bY
bZ:
	switch O {
	case 0:
		goto cj
	case 1:
		bS = K
		goto b8
	default:
		cW = K
		goto cc
	case 6:
	case 11:
		bQ = K
		goto b4
	}
	goto b0
cj:
	iJ = *(*float64)(unsafe.Add(a, uint32(s+12)))
	W = iJ
	goto b
b1:
	m.StepsLeft = b - 1
	iK = Fn3294(m, s)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	dI = m.G1
	if dI == b9 {
		Z = O
		as = K
		aa = b9
		goto e
	}
	bP = iK
	goto b2
b3:
	W = bP
	goto b
b5:
	m.StepsLeft = b - 1
	iL = Fn6109(m, s)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		Z = O
		as = bQ
		aa = 2
		goto e
	}
	bR = iL
	goto b6
b7:
	W = bR
	goto b
b9:
	m.StepsLeft = b - 1
	Fn4030(m, s, 16798879)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		Z = O
		as = bS
		aa = 3
		goto e
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	ca = 4
	m.StepsLeft = b - 1
	dR = Fn6088(m, s, ca, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		Z = O
		as = cW
		aa = ca
		goto e
	}
	cb = dR
	goto ce
cf:
	iM = *(*float64)(unsafe.Add(a, uint32(cb+12)))
	W = iM
	goto b
w:
	av = aU
	goto x
y:
	if av != 0 {
		aZ = av
		goto k
	}
	cc = base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000)))
	if cc != 0 {
		f = D
		bc = cc
		goto j
	}
	cd = base.F64_lt(d, float64(2.298874e+06))
	if cd != 0 {
		aZ = cd
		goto k
	}
	ce = base.B2i32(base.F64_gt(d, float64(2.426355e+06)) == 0)
	if base.F64_gt(d, float64(2.426355e+06)) == 0 {
		f = D
		bc = ce
		goto j
	}
	aZ = ce
k:
	a0 = aZ
	goto z
A:
	ab = 0
	d7 = m.G1
	if d7 == 2 {
		goto ck
	}
	ad = 16898828
	P = ab
	cf = ab
	cg = ab
	a1 = ab
cl:
	eh = m.G1
	if eh == 2 {
		goto cm
	}
	aw = ab
cn:
	eo = m.G1
	if eo == 0 {
		goto co
	}
	a2 = cf
	A = cg
cp:
	es = m.G1
	if es == 0 {
		goto cq
	}
	ax = a2
cr:
	et = m.G1
	ci = 0
	if base.B2i32(et == ci)|base.B2i32(aw == ci) != 0 {
		goto cs
	}
	ay = ax
ct:
	ew = m.G1
	if ew == 0 {
		goto cu
	}
	az = a1
cv:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(aw == 1) != 0 {
		goto cw
	}
	a3 = P
cx:
	eB = m.G1
	if eB == 0 {
		goto cy
	}
	a4 = ad
	a5 = a3
	a6 = ay
cz:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(aw == 2) != 0 {
		goto cA
	}
l:
	eH = m.G1
	if eH == 0 {
		goto cB
	}
m:
	cl = 1
	eR = m.G1
	if eR == cl {
		h = e
		i = c
		j = D
		k = a0
		l = r
		n = q
		p = d
		o = cl
		goto a
	}
	goto B
ck:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 20
	eb = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(ac)))
	ed = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = ec
	P = eg
	cf = ed
	cg = ee
	a1 = ef
	goto cl
i:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bb
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a7
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = ba
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 20
	goto m
cm:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	aw = en
	goto cn
co:
	ep = m.G0
	ch = ep - 16
	m.G0 = ch
	m.StepsLeft = b - 1
	eq = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	a2 = base.B2i32(er&-3 == 0)
	A = ch
	goto cp
cq:
	if a2 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = P
	ax = A + 8
	goto cr
cs:
	m.StepsLeft = b - 1
	eu = Fn8824(m, ax)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		a7 = ad
		a8 = P
		a9 = ax
		ba = a1
		bb = 0
		goto i
	}
	ay = eu
	goto ct
cu:
	ex = *(*int32)(unsafe.Add(a, uint32(A)+8))
	az = ex
	goto cv
cw:
	m.StepsLeft = b - 1
	ez = Fn3994(m, 0, ay, az, ad, P)
	a = m.M
	b = m.StepsLeft
	cj = 1
	eA = m.G1
	if eA == cj {
		a7 = ad
		a8 = P
		a9 = ay
		ba = az
		bb = cj
		goto i
	}
	a3 = ez
	goto cx
cy:
	eC = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a3
	eD = *(*int32)(unsafe.Add(a, _consts[5]))
	a4 = eC
	a5 = eD
	a6 = A + 12
	goto cz
cA:
	ck = 1
	m.StepsLeft = b - 1
	eF = Fn8706(m, a4, a5, ck, a6)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == ck {
		a7 = a4
		a8 = a5
		a9 = a6
		ba = az
		bb = 2
		goto i
	}
	goto l
cB:
	m.G0 = A + 16
	goto m
C:
	cm = D
	goto D
E:
	aA = bc
	goto F
G:
	if aA != 0 {
		cP = e
		bI = c
		bJ = f
		bK = aA
		bL = r
		bM = q
		bX = d
		goto bz
	}
	eV = *(*int32)(unsafe.Add(a, _consts[6]))
	af = eV
	goto H
I:
	cn = eW
	goto J
K:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(g == 2) != 0 {
		goto cC
	}
	bd = af
cD:
	e0 = m.G1
	if e0 == 0 {
		goto cE
	}
cF:
	be = bd
	goto L
cC:
	co = 2
	m.StepsLeft = b - 1
	eY = Fn7933(m, 16894497, co)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		h = e
		i = c
		j = f
		k = af
		l = r
		n = q
		p = d
		o = co
		goto a
	}
	bd = eY
	goto cD
cE:
	*(*int32)(unsafe.Add(a, _consts[6])) = bd
	goto cF
M:
	m.StepsLeft = b - 1
	e2 = Fn7939(m, be)
	a = m.M
	b = m.StepsLeft
	aB = e2
	goto N
O:
	m.StepsLeft = b - 1
	e4 = Fn4754(m, c, aB)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		h = e
		i = c
		j = f
		k = aB
		l = r
		n = q
		p = d
		o = 3
		goto a
	}
	bf = e4
	goto P
Q:
	aC = bf
	goto R
S:
	if aC != 0 {
		B = c
		w = aC
		x = r
		y = q
		goto d
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[7]))
	ag = e8
	goto T
U:
	cp = e9
	goto V
W:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(g == 4) != 0 {
		goto cG
	}
	bg = ag
cH:
	fd = m.G1
	if fd == 0 {
		goto cI
	}
cJ:
	bh = bg
	goto X
cG:
	cq = 4
	m.StepsLeft = b - 1
	fb = Fn7933(m, 16781414, cq)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		h = e
		i = c
		j = f
		k = ag
		l = r
		n = q
		p = d
		o = cq
		goto a
	}
	bg = fb
	goto cH
cI:
	*(*int32)(unsafe.Add(a, _consts[7])) = bg
	goto cJ
Y:
	m.StepsLeft = b - 1
	ff = Fn7939(m, bh)
	a = m.M
	b = m.StepsLeft
	aD = ff
	goto Z
aa:
	m.StepsLeft = b - 1
	fh = Fn4754(m, c, aD)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		h = e
		i = c
		j = f
		k = aD
		l = r
		n = q
		p = d
		o = 5
		goto a
	}
	aE = fh
	goto ab
ac:
	fk = base.B2i32(aE != 2)
	if aE != 2 {
		B = c
		w = fk
		x = r
		y = q
		goto d
	}
	fl = *(*int32)(unsafe.Add(a, _consts[8]))
	ah = fl
	goto ad
ae:
	cr = fm
	goto af
ag:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(g == 6) != 0 {
		goto cK
	}
	bi = ah
cL:
	fq = m.G1
	if fq == 0 {
		goto cM
	}
cN:
	bj = bi
	goto ah
cK:
	m.StepsLeft = b - 1
	fo = Fn7933(m, 16831847, 4)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		h = e
		i = c
		j = f
		k = ah
		l = r
		n = q
		p = d
		o = 6
		goto a
	}
	bi = fo
	goto cL
cM:
	*(*int32)(unsafe.Add(a, _consts[8])) = bi
	goto cN
ai:
	m.StepsLeft = b - 1
	fs = Fn7939(m, bj)
	a = m.M
	b = m.StepsLeft
	aF = fs
	goto aj
ak:
	m.StepsLeft = b - 1
	fu = Fn4754(m, c, aF)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		h = e
		i = c
		j = f
		k = aF
		l = r
		n = q
		p = d
		o = 7
		goto a
	}
	aG = fu
	goto al
am:
	fx = base.B2i32(aG == 2)
	if aG == 2 {
		B = c
		w = fx
		x = r
		y = q
		goto d
	}
	fy = *(*int32)(unsafe.Add(a, _consts[9]))
	ai = fy
	goto an
ao:
	cs = fz
	goto ap
aq:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(g == 8) != 0 {
		goto cO
	}
	bk = ai
cP:
	fD = m.G1
	if fD == 0 {
		goto cQ
	}
cR:
	bl = bk
	goto ar
cO:
	m.StepsLeft = b - 1
	fB = Fn7933(m, 16837858, 3)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		h = e
		i = c
		j = f
		k = ai
		l = r
		n = q
		p = d
		o = 8
		goto a
	}
	bk = fB
	goto cP
cQ:
	*(*int32)(unsafe.Add(a, _consts[9])) = bk
	goto cR
as:
	m.StepsLeft = b - 1
	fF = Fn7939(m, bl)
	a = m.M
	b = m.StepsLeft
	aH = fF
	goto at
au:
	m.StepsLeft = b - 1
	fH = Fn4754(m, c, aH)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		h = e
		i = c
		j = f
		k = aH
		l = r
		n = q
		p = d
		o = 9
		goto a
	}
	aI = fH
	goto av
aw:
	fK = base.B2i32(aI == 2)
	if aI == 2 {
		B = c
		w = fK
		x = r
		y = q
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, _consts[10]))
	aj = fL
	goto ax
ay:
	ct = fM
	goto az
aA:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(g == 10) != 0 {
		goto cS
	}
	bm = aj
cT:
	fQ = m.G1
	if fQ == 0 {
		goto cU
	}
cV:
	bn = bm
	goto aB
cS:
	m.StepsLeft = b - 1
	fO = Fn7933(m, 16781491, 4)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		h = e
		i = c
		j = f
		k = aj
		l = r
		n = q
		p = d
		o = 10
		goto a
	}
	bm = fO
	goto cT
cU:
	*(*int32)(unsafe.Add(a, _consts[10])) = bm
	goto cV
aC:
	m.StepsLeft = b - 1
	fS = Fn7939(m, bn)
	a = m.M
	b = m.StepsLeft
	aJ = fS
	goto aD
aE:
	m.StepsLeft = b - 1
	fU = Fn4754(m, c, aJ)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		h = e
		i = c
		j = f
		k = aJ
		l = r
		n = q
		p = d
		o = 11
		goto a
	}
	aK = fU
	goto aF
aG:
	fX = base.B2i32(aK == 2)
	if aK == 2 {
		B = c
		w = fX
		x = r
		y = q
		goto d
	}
	fY = *(*int32)(unsafe.Add(a, _consts[11]))
	ak = fY
	goto aH
aI:
	cu = fZ
	goto aJ
aK:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(g == 12) != 0 {
		goto cW
	}
	bo = ak
cX:
	f3 = m.G1
	if f3 == 0 {
		goto cY
	}
cZ:
	bp = bo
	goto aL
cW:
	m.StepsLeft = b - 1
	f1 = Fn7933(m, 16831847, 4)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		h = e
		i = c
		j = f
		k = ak
		l = r
		n = q
		p = d
		o = 12
		goto a
	}
	bo = f1
	goto cX
cY:
	*(*int32)(unsafe.Add(a, _consts[11])) = bo
	goto cZ
aM:
	m.StepsLeft = b - 1
	f5 = Fn7939(m, bp)
	a = m.M
	b = m.StepsLeft
	aL = f5
	goto aN
aO:
	m.StepsLeft = b - 1
	f7 = Fn4754(m, c, aL)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		h = e
		i = c
		j = f
		k = aL
		l = r
		n = q
		p = d
		o = 13
		goto a
	}
	v = f7
	goto aP
aQ:
	ga = *(*int32)(unsafe.Add(a, _consts[12]))
	al = ga
	goto aR
aS:
	cv = gb
	goto aT
aU:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(g == 14) != 0 {
		goto c0
	}
	bq = al
c1:
	gf = m.G1
	if gf == 0 {
		goto c2
	}
c3:
	br = bq
	goto aV
c0:
	m.StepsLeft = b - 1
	gd = Fn7933(m, 16837858, 3)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		h = e
		i = c
		j = f
		k = al
		l = v
		n = q
		p = d
		o = 14
		goto a
	}
	bq = gd
	goto c1
c2:
	*(*int32)(unsafe.Add(a, _consts[12])) = bq
	goto c3
aW:
	m.StepsLeft = b - 1
	gh = Fn7939(m, br)
	a = m.M
	b = m.StepsLeft
	aM = gh
	goto aX
aY:
	m.StepsLeft = b - 1
	gj = Fn4754(m, c, aM)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		h = e
		i = c
		j = f
		k = aM
		l = v
		n = q
		p = d
		o = 15
		goto a
	}
	F = gj
	goto aZ
a0:
	gm = *(*int32)(unsafe.Add(a, _consts[13]))
	am = gm
	goto a1
a2:
	cw = gn
	goto a3
a4:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(g == 16) != 0 {
		goto c4
	}
	bs = am
c5:
	gs = m.G1
	if gs == 0 {
		goto c6
	}
c7:
	bt = bs
	goto a5
c4:
	m.StepsLeft = b - 1
	gq = Fn7933(m, 16781491, 4)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		h = e
		i = c
		j = f
		k = am
		l = v
		n = F
		p = d
		o = 16
		goto a
	}
	bs = gq
	goto c5
c6:
	*(*int32)(unsafe.Add(a, _consts[13])) = bs
	goto c7
a6:
	m.StepsLeft = b - 1
	gu = Fn7939(m, bt)
	a = m.M
	b = m.StepsLeft
	Q = gu
	goto a7
a8:
	m.StepsLeft = b - 1
	gw = Fn4754(m, c, Q)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		h = e
		i = c
		j = f
		k = Q
		l = v
		n = F
		p = d
		o = 17
		goto a
	}
	aN = gw
	goto a9
ba:
	m.StepsLeft = b - 1
	gz = Fn386(m, v, F, aN, f)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		h = e
		i = aN
		j = f
		k = Q
		l = v
		n = F
		p = d
		o = 18
		goto a
	}
	bu = gz
	goto bb
bd:
	m.StepsLeft = b - 1
	gD = Fn387(m, B)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		h = e
		i = B
		j = f
		k = w
		l = x
		n = y
		p = d
		o = 19
		goto a
	}
	aO = gD
	goto be
bf:
	m.StepsLeft = b - 1
	gG = Fn388(m, e, aO)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		h = e
		i = aO
		j = f
		k = w
		l = x
		n = y
		p = d
		o = 20
		goto a
	}
	aP = gG
	goto bg
bh:
	m.StepsLeft = b - 1
	gJ = Fn389(m, aP, f)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		h = e
		i = aP
		j = f
		k = w
		l = x
		n = y
		p = d
		o = 21
		goto a
	}
	cx = gJ
	goto bi
bj:
	if R == 2 {
		cQ = e
		cR = R
		cS = f
		cT = bv
		cU = bw
		cV = G
		cY = d
		goto bF
	}
	aQ = E + 12
	S = E + 8
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn349(m, R, aQ, S)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		h = e
		i = R
		j = f
		k = aQ
		l = S
		n = G
		p = d
		o = 22
		goto a
	}
	goto bm
bn:
	gP = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	u = gQ
	T = gP
	goto bo
bp:
	cy = 0
	gS = m.G1
	if gS == 2 {
		goto c8
	}
	t = f
	cz = cy
	L = float64(0)
c9:
	gZ = m.G1
	if gZ == 2 {
		goto da
	}
	U = cy
db:
	g6 = m.G1
	if g6 != 0 {
		goto dc
	}
	by = base.B2i32(t == 0)
dd:
	g7 = m.G1
	if g7 == 0 {
		goto de
	}
	bz = by
df:
	g9 = m.G1
	cC = 0
	if base.B2i32(g9 == cC)|base.B2i32(U == cC) != 0 {
		goto dg
	}
dh:
	hb = m.G1
	if hb == 0 {
		goto di
	}
	cD = bz
dj:
	hc = m.G1
	if hc == 0 {
		goto dk
	}
	V = cD
dl:
	he = m.G1
	if he == 0 {
		goto dm
	}
dn:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(U == 1) != 0 {
		goto do
	}
	bT = L
dp:
	hh = m.G1
	if hh == 0 {
		goto dq
	}
	bU = bT
dr:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(U == 2) != 0 {
		goto ds
	}
	bV = bU
dt:
	hk = m.G1
	if hk == 0 {
		goto du
	}
	bW = bV
dv:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(U == 3) != 0 {
		goto dw
	}
dx:
	hn = m.G1
	if hn == 0 {
		goto dy
	}
	cX = bW
dz:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(U == 4) != 0 {
		goto dA
	}
	cG = t
dB:
	hr = m.G1
	if hr == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	hB = m.G1
	if hB == 1 {
		h = e
		i = u
		j = f
		k = T
		l = S
		n = G
		p = d
		o = 23
		goto a
	}
	au = X
	goto bq
c8:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 16
	gW = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(gW)))
	gX = *(*int32)(unsafe.Add(a, uint32(bx)))
	gY = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	iN = *(*float64)(unsafe.Add(a, uint32(bx)+8))
	t = gX
	cz = gY
	L = iN
	goto c9
f:
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = ao
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 4
	hx = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = t
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = an
	*(*float64)(unsafe.Add(a, uint32(bA)+8)) = at
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 16
	X = float64(0)
	goto c
da:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	U = g5
	goto db
dc:
	by = cz
	goto dd
de:
	if by == 0 {
		goto dD
	}
dE:
	cA = 0
	cB = base.B2i32(t&1 == cA)
	if cB == cA {
		goto dF
	}
	bz = cB
	goto df
dD:
	g8 = base.B2i32(t&3 == 0)
	if t&3 == 0 {
		cD = g8
		goto dj
	}
	goto dE
dF:
	X = base.F64_convert_i32_s(t >> 1)
	goto c
dg:
	m.StepsLeft = b - 1
	Fn4030(m, t, 16798879)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		an = bz
		at = L
		ao = 0
		goto f
	}
	goto dh
di:
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	hd = *(*int32)(unsafe.Add(a, uint32(t)))
	V = hd&31 - 4
	goto dl
dm:
	switch V {
	case 0:
		goto dG
	case 1:
		bW = L
		goto dv
	default:
		cX = L
		goto dz
	case 6:
	case 11:
		bU = L
		goto dr
	}
	goto dn
dG:
	iO = *(*float64)(unsafe.Add(a, uint32(t+12)))
	X = iO
	goto c
do:
	m.StepsLeft = b - 1
	iP = Fn3294(m, t)
	a = m.M
	b = m.StepsLeft
	cE = 1
	hg = m.G1
	if hg == cE {
		an = V
		at = L
		ao = cE
		goto f
	}
	bT = iP
	goto dp
dq:
	X = bT
	goto c
ds:
	m.StepsLeft = b - 1
	iQ = Fn6109(m, t)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		an = V
		at = bU
		ao = 2
		goto f
	}
	bV = iQ
	goto dt
du:
	X = bV
	goto c
dw:
	m.StepsLeft = b - 1
	Fn4030(m, t, 16798879)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		an = V
		at = bW
		ao = 3
		goto f
	}
	goto dx
dy:
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	cF = 4
	m.StepsLeft = b - 1
	hp = Fn6088(m, t, cF, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		an = V
		at = cX
		ao = cF
		goto f
	}
	cG = hp
	goto dB
dC:
	iR = *(*float64)(unsafe.Add(a, uint32(cG+12)))
	X = iR
	goto c
br:
	bB = 0
	hD = m.G1
	if hD == 2 {
		goto dH
	}
	bC = e
	bD = 36
	aR = 17199860
	cH = bB
	cI = bB
dI:
	hN = m.G1
	if hN == 2 {
		goto dJ
	}
	cJ = bB
dK:
	hU = m.G1
	if hU == 0 {
		goto dL
	}
	bF = cH
	bG = cI
dM:
	hZ = m.G1
	cL = 0
	if base.B2i32(hZ == cL)|base.B2i32(cJ == cL) != 0 {
		goto dN
	}
	cM = aR
dO:
	h2 = m.G1
	if h2 == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ic = m.G1
	if ic == 1 {
		h = e
		i = u
		j = f
		k = T
		l = S
		n = G
		p = au
		o = 24
		goto a
	}
	H = cN
	goto bs
dH:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 20
	hH = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(ap)))
	hJ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	bC = hI
	bD = hJ
	aR = hK
	cH = hM
	cI = hL
	goto dI
dQ:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = 0
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 4
	h8 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bC
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = bF
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 20
	cN = 0
	goto n
dJ:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 4
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	cJ = hT
	goto dK
dL:
	hV = m.G0
	bE = hV - 16
	m.G0 = bE
	cK = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = cK
	hW = *(*int32)(unsafe.Add(a, uint32(cK+28)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW+12)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX+328)))
	bF = hY
	bG = bE
	goto dM
dN:
	m.StepsLeft = b - 1
	h0 = Fn4468(m, bF, bC, bD, aR)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		goto dQ
	}
	cM = h0
	goto dO
dP:
	m.G0 = bG + 16
	cN = cM
	goto n
bt:
	cO = H + 20
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if ie&1 == 0 {
		goto dR
	}
	bH = cO
dS:
	if u == 0 {
		I = u
		goto g
	}
	if u&3 != 0 {
		I = u
		goto g
	}
	ih = *(*int32)(unsafe.Add(a, uint32(u)))
	if ih&31 != 15 {
		I = u
		goto g
	}
	ii = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if ii != 3 {
		I = u
		goto g
	}
	ij = *(*int32)(unsafe.Add(a, uint32(u+12)))
	I = ij
g:
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = I
	ar = I
	J = bH
	aS = base.B2i32(I == 0)
	goto bu
dR:
	ig = *(*int32)(unsafe.Add(a, uint32(cO)))
	bH = ig
	goto dS
bv:
	if aS != 0 {
		goto h
	}
	if ar&3 != 0 {
		goto h
	}
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn4461(m, H, ar)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		h = H
		i = ar
		j = J
		k = T
		l = aS
		n = G
		p = au
		o = 25
		goto a
	}
	goto h
by:
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	*(*float32)(unsafe.Add(a, uint32(J)+12)) = base.F32_demote_f64(au)
	m.G0 = E + 16
	m.StepsLeft = b
	return H
bA:
	ip = *(*int32)(unsafe.Add(a, _consts[14]))
	aT = ip
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn3987(m, aT, 16870980, 0)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		h = aT
		i = bI
		j = bJ
		k = bK
		l = bL
		n = bM
		p = bX
		o = 26
		goto a
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	iu = *(*int32)(unsafe.Add(a, _consts[14]))
	bN = iu
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn3987(m, bN, 16870980, 0)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		h = bN
		i = cR
		j = cS
		k = cT
		l = cU
		n = cV
		p = cY
		o = 27
		goto a
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn704(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, dP, dQ, dR, dS, dT, w, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d, g, b, cj, ck, aF, I, A, cl, d3, d4, d5, d6, d7, d8, d9 int32
	var f, ea, eb, cm, cn, J, aG, e, ec, ed, co, cp, bl, x, bm, ee int32
	var cq, ag, aH, ef, K, eg, cr, cs, eh, ei, ah, ej, bn, ct, cu, cv int32
	var ek, aI, cw, aJ, el, aK, aL, ai, aj, em, en, cx, eo, bo, ep, aM int32
	var cy, bp, ak, bq, eq, L, aN, cz, cA, cB, cC, N, al, O, am, an int32
	var er, cD, es, cE, et, cF, cG, D, br, bs, P, B, eu, ev, bt, t int32
	var ew, ex, cH, bu, bv, ey, cI, ao, aO, ez, Q, eA, cJ, eB, eC, ap int32
	var eD, aP, eE, cK, cL, eF, aQ, cM, aR, eG, aS, aT, aq, ar, eH, eI int32
	var eJ, bw, eK, aU, cN, bx, as, by, eL, R, aV, cO, cP, cQ, cR, S int32
	var T, at, U, u, eM, cS, aW, eN, aX, eO, aY, eP, cT, aZ, eQ, bz int32
	var V, cU, cV, cW, cX, bA, cY, cZ, c0, bB, c1, c2, eR, au, c3, bC int32
	var a0, s, eS, eT, eU, c4, c5, bD, bE, y, eV, c6, av, a1, eW, c7 int32
	var eX, c8, eY, eZ, aw, e0, bF, c9, da, e1, bG, db, bH, a2, a3, ax int32
	var e2, e3, e4, bI, e5, a4, bJ, dc, bK, e6, W, a5, dd, de, df, dg int32
	var X, Y, E, F, e7, bL, e8, e9, dh, bM, di, bN, fa, dj, a6, fb int32
	var bO, fc, ay, a7, az, fd, fe, ff, G, dk, dl, v, a8, H, fg, dm int32
	var bP, bQ, fh, dn, aA, a9, fi, Z, fj, do, fk, fl, aB, fm, ba, fn int32
	var dp, dq, fo, bR, dr, bS, bb, bc, aC, aD, fp, fq, fr, bT, fs, bd int32
	var ds, be, aE, bU, ft, aa, bV, dt, du, ab, ac, ad, ae, af, fu, fv int32
	var fw, dv, bW, dw, bX, fx, dx, bf, fy, bY, fz, bg, bZ, bh, fA, fB int32
	var dy, dz, dA, dB, dC, dD, fC, fD, fE, b0, b1, b2, b3, b4, b5, fF int32
	var fG, bi, fH, fI, fJ, dE, b6, b7, b8, b9, ca, cb, fK, fL, bj, fM int32
	var fN, fO, dF, cc, cd, ce, cf, cg, ch, fP, fQ, bk, fR, fS, fT, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, fU, fV, ci, fW, fX, fY, h, i int32
	var j, k, l, n, o, p, q, r, fZ, f0, f1, f2, f3, f4, z, f5 int32
	var f6, f7 int32
	var f8, f9, ga, gb, gc int64
	C = 0
	dP = m.G1
	if dP == 2 {
		goto i
	}
	d = l0
	g = l1
	b = l2
	cj = C
	ck = C
	aF = C
	I = C
	A = C
	cl = C
j:
	d3 = m.G1
	if d3 == 2 {
		goto k
	}
	f = C
l:
	ea = m.G1
	if ea == 0 {
		goto m
	}
	J = cj
	aG = ck
	e = cl
n:
	ec = m.G1
	if ec == 0 {
		goto o
	}
	bl = J
	x = aG
	bm = aF
p:
	ee = m.G1
	if ee == 0 {
		goto q
	}
	ag = bl
	aH = bm
r:
	ef = m.G1
	if ef == 0 {
		goto s
	}
	K = I
t:
	eg = m.G1
	cr = 0
	if base.B2i32(eg == cr)|base.B2i32(f == cr) != 0 {
		goto u
	}
	ah = ag
v:
	ej = m.G1
	if ej == 0 {
		goto w
	}
	cu = ah
	cv = K
x:
	ek = m.G1
	if ek == 0 {
		goto y
	}
	aK = cu
	aL = aH
	ai = cv
	aj = A
z:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
	bo = x
B:
	ep = m.G1
	if ep == 0 {
		N = aK
		al = bo
		O = aL
		am = ai
		an = aj
		goto b
	}
	aM = aK
	cy = bo
	bp = aL
	ak = ai
	bq = aj
C:
	eq = m.G1
	if eq == 0 {
		goto D
	}
	cA = aM
	cB = cy
	cC = bp
E:
	N = cA
	al = cB
	O = cC
	am = ak
	an = bq
b:
	er = m.G1
	if er == 0 {
		goto F
	}
	cF = N
	cG = al
G:
	D = cF
	br = cG
	bs = O
	P = am
	B = an
h:
	eu = m.G1
	if eu == 0 {
		goto H
	}
	bt = br
	t = bs
I:
	ew = m.G1
	if ew == 0 {
		goto J
	}
	bu = D
	bv = bt
K:
	ey = m.G1
	if ey == 0 {
		goto L
	}
	ao = bu
	aO = bv
M:
	ez = m.G1
	if ez == 0 {
		goto N
	}
	Q = P
O:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(f == 2) != 0 {
		goto P
	}
	ap = ao
Q:
	eD = m.G1
	if eD == 0 {
		goto R
	}
	cK = ap
	cL = Q
S:
	eF = m.G1
	if eF == 0 {
		goto T
	}
	aS = cK
	aT = aO
	aq = cL
	ar = B
U:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(f == 3) != 0 {
		goto V
	}
	bw = t
W:
	eK = m.G1
	if eK == 0 {
		S = aS
		T = aT
		at = bw
		U = aq
		u = ar
		goto c
	}
	aU = aS
	cN = aT
	bx = bw
	as = aq
	by = ar
X:
	eL = m.G1
	if eL == 0 {
		goto Y
	}
	cP = aU
	cQ = cN
	cR = bx
Z:
	S = cP
	T = cQ
	at = cR
	U = as
	u = by
c:
	eM = m.G1
	if eM == 0 {
		goto aa
	}
	bC = S
	a0 = T
	s = at
ab:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 4) != 0 {
		goto ac
	}
ad:
	eU = m.G1
	if eU == 0 {
		goto ae
	}
	bD = bC
	bE = a0
	y = U
af:
	eV = m.G1
	if eV == 0 {
		goto ag
	}
	av = bD
	a1 = bE
ah:
	eW = m.G1
	if a1 != 0 {
		goto ai
	}
	c7 = 1
aj:
	if c7 != 0 {
		goto ak
	}
	da = av
al:
	e1 = m.G1
	if e1 == 0 {
		goto am
	}
	a2 = da
	a3 = a1
	ax = u
an:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(f == 6) != 0 {
		goto ao
	}
	bI = y
ap:
	e5 = m.G1
	if e5 == 0 {
		X = a2
		Y = a3
		E = bI
		F = ax
		goto d
	}
	a4 = a2
	bJ = a3
	dc = bI
	bK = ax
aq:
	e6 = m.G1
	if e6 == 0 {
		goto ar
	}
	de = a4
	df = bJ
	dg = dc
as:
	X = de
	Y = df
	E = dg
	F = bK
d:
	e7 = m.G1
	if e7 == 0 {
		goto at
	}
	ay = g
	a7 = X
	az = Y
au:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(f == 7) != 0 {
		goto av
	}
aw:
	ff = m.G1
	if ff == 0 {
		dy = ay
		dz = a7
		dA = az
		dB = s
		dC = E
		dD = F
		goto ax
	}
	G = ay
	dk = a7
	dl = az
	v = s
	a8 = E
	H = F
ay:
	fg = m.G1
	if fg == 0 {
		goto az
	}
	bP = dk
	bQ = dl
aA:
	fh = m.G1
	if fh == 0 {
		goto aB
	}
	aA = bP
	a9 = bQ
aC:
	fi = m.G1
	if fi == 0 {
		goto aD
	}
	Z = a8
aE:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(f == 8) != 0 {
		goto aF
	}
	aB = aA
aG:
	fm = m.G1
	if fm == 0 {
		goto aH
	}
	dp = aB
	dq = Z
aI:
	fo = m.G1
	if fo == 0 {
		goto aJ
	}
	bb = dp
	bc = a9
	aC = dq
	aD = H
aK:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(f == 9) != 0 {
		goto aL
	}
	bT = v
aM:
	fs = m.G1
	if fs == 0 {
		ab = bb
		ac = bc
		ad = bT
		ae = aC
		af = aD
		goto e
	}
	bd = bb
	ds = bc
	be = bT
	aE = aC
	bU = aD
aN:
	ft = m.G1
	if ft == 0 {
		goto aO
	}
	dt = bd
	du = ds
aP:
	ab = dt
	ac = du
	ad = be
	ae = aE
	af = bU
e:
	fu = m.G1
	if fu == 0 {
		goto aQ
	}
	bg = G
	bZ = ab
	bh = ac
aR:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(f == 10) != 0 {
		goto aS
	}
aT:
	dy = bg
	dz = bZ
	dA = bh
	dB = ad
	dC = ae
	dD = af
ax:
	fC = m.G1
	if fC == 0 {
		goto aU
	}
	b0 = dy
	b1 = dz
	b2 = dA
	b3 = dB
	b4 = dC
	b5 = dD
aV:
	fF = m.G1
	if fF == 0 {
		goto aW
	}
	bi = d
aX:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(f == 11) != 0 {
		goto aY
	}
aZ:
	fJ = m.G1
	if fJ == 0 {
		goto a0
	}
	dE = bi
	b6 = b0
	b7 = b1
	b8 = b2
	b9 = b3
	ca = b4
	cb = b5
a1:
	fK = m.G1
	if fK == 0 {
		goto a2
	}
	bj = dE
a3:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(f == 12) != 0 {
		goto a4
	}
a5:
	fO = m.G1
	if fO == 0 {
		goto a6
	}
	dF = bj
	cc = b6
	cd = b7
	ce = b8
	cf = b9
	cg = ca
	ch = cb
a7:
	fP = m.G1
	if fP == 0 {
		goto a8
	}
	bk = dF
a9:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(f == 13) != 0 {
		goto ba
	}
bb:
	fT = m.G1
	if fT == 0 {
		goto bc
	}
	dG = bk
	dH = cc
	dI = b
	dJ = cd
	dK = ce
	dL = cf
	dM = cg
	dN = ch
	dO = e
bd:
	fU = m.G1
	if fU == 0 {
		goto be
	}
	ci = dG
bf:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(f == 14) != 0 {
		goto bg
	}
bh:
	fY = m.G1
	if fY == 0 {
		goto bi
	}
	m.StepsLeft = c
	return
i:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 36
	dT = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(w)))
	dV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dZ = *(*int32)(unsafe.Add(a, uint32(w)+24))
	d0 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	d1 = *(*int32)(unsafe.Add(a, uint32(w)+32))
	d2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = dU
	g = d2
	b = dV
	cj = dX
	ck = dW
	aF = dY
	I = dZ
	A = d0
	cl = d1
	goto j
a:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = r
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = q
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 36
	m.StepsLeft = c
	return
k:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	f = d9
	goto l
m:
	eb = m.G0
	cm = eb - 16
	m.G0 = cm
	cn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = cn
	aG = base.B2i32(cn == 0)
	e = cm
	goto n
o:
	if aG != 0 {
		D = J
		br = aG
		bs = aF
		P = I
		B = A
		goto h
	}
	ed = base.B2i32(d == J)
	if d == J {
		D = J
		br = ed
		bs = aF
		P = I
		B = A
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cp = co + 3
	bl = cp
	x = co
	bm = base.B2i32(4096 <= uint32(cp))
	goto p
q:
	if bm != 0 {
		cq = *(*int32)(unsafe.Add(a, uint32(b)+12))
		ag = cq
		aH = base.B2i32(cq == 0)
		goto r
	}
	N = bl
	al = x
	O = x
	am = I
	an = A
	goto b
s:
	if aH != 0 {
		cu = ag
		cv = I
		goto x
	}
	K = b + 56
	goto t
u:
	cs = 1
	m.StepsLeft = c - 1
	eh = Fn9808(m, K, cs, x, ag)
	a = m.M
	c = m.StepsLeft
	ei = m.G1
	if ei == cs {
		h = d
		i = g
		j = b
		k = ag
		l = x
		n = aH
		o = K
		p = A
		q = e
		r = 0
		goto a
	}
	ah = eh
	goto v
w:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ct = base.B2i32(uint32(ah) < uint32(bn))
	if uint32(ah) < uint32(bn) {
		aM = ah
		cy = ct
		bp = bn
		ak = K
		bq = A
		goto C
	}
	N = 3
	al = ct
	O = 0
	am = K
	an = A
	goto b
y:
	aI = 0
	cw = 3
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	el = base.B2i32(aJ == aI)
	if aJ == aI {
		N = cw
		al = x
		O = aI
		am = aJ
		an = el
		goto b
	}
	aK = cw
	aL = aI
	ai = aJ
	aj = b + 56
	goto z
A:
	m.StepsLeft = c - 1
	en = Fn7559(m, ai, aj, x)
	a = m.M
	c = m.StepsLeft
	cx = 1
	eo = m.G1
	if eo == cx {
		h = d
		i = g
		j = b
		k = aK
		l = x
		n = aL
		o = ai
		p = aj
		q = e
		r = cx
		goto a
	}
	bo = en
	goto B
D:
	L = bp - aM
	if L != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	aN = L + 3
	cz = base.B2i32(4096 <= uint32(aN))
	if 4096 <= uint32(aN) {
		b0 = g
		b1 = aN
		b2 = cz
		b3 = L
		b4 = ak
		b5 = bq
		goto aV
	}
	cA = aN
	cB = cz
	cC = L
	goto E
bj:
	base.MemoryCopy(m, ak, aM+ak, L)
	goto bk
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	cD = b + O
	es = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	*(*uint8)(unsafe.Add(a, uint32(cD)+58)) = uint8(es)
	cE = int32(*(*uint16)(unsafe.Add(a, _consts[18])))
	*(*uint16)(unsafe.Add(a, uint32(cD)+56)) = uint16(cE)
	et = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cF = et
	cG = cE
	goto G
H:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bt = base.B2i32(D == 0)
	t = ev
	goto I
J:
	if bt == 0 {
		goto bl
	}
bm:
	cH = t + 24
	bu = cH
	bv = base.B2i32(4096 <= uint32(cH))
	goto K
bl:
	ex = base.B2i32(d == D)
	if d == D {
		G = g
		dk = D
		dl = ex
		v = t
		a8 = P
		H = B
		goto ay
	}
	goto bm
L:
	if bv != 0 {
		cI = *(*int32)(unsafe.Add(a, uint32(b)+12))
		ao = cI
		aO = base.B2i32(cI == 0)
		goto M
	}
	S = bu
	T = t
	at = t
	U = P
	u = B
	goto c
N:
	if aO != 0 {
		cK = ao
		cL = P
		goto S
	}
	Q = b + 56
	goto O
P:
	cJ = 1
	m.StepsLeft = c - 1
	eB = Fn9808(m, Q, cJ, t, ao)
	a = m.M
	c = m.StepsLeft
	eC = m.G1
	if eC == cJ {
		h = d
		i = g
		j = b
		k = ao
		l = aO
		n = t
		o = Q
		p = B
		q = e
		r = 2
		goto a
	}
	ap = eB
	goto Q
R:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eE = base.B2i32(uint32(ap) < uint32(aP))
	if uint32(ap) < uint32(aP) {
		aU = ap
		cN = eE
		bx = aP
		as = Q
		by = B
		goto X
	}
	S = 24
	T = 0
	at = aP
	U = Q
	u = B
	goto c
T:
	aQ = 0
	cM = 24
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eG = base.B2i32(aR == aQ)
	if aR == aQ {
		S = cM
		T = aQ
		at = t
		U = aR
		u = eG
		goto c
	}
	aS = cM
	aT = aQ
	aq = aR
	ar = b + 56
	goto U
V:
	m.StepsLeft = c - 1
	eI = Fn7559(m, aq, ar, t)
	a = m.M
	c = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		h = d
		i = g
		j = b
		k = aS
		l = aT
		n = t
		o = aq
		p = ar
		q = e
		r = 3
		goto a
	}
	bw = eI
	goto W
Y:
	R = bx - aU
	if R != 0 {
		goto bn
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	aV = R + 24
	cO = base.B2i32(4096 <= uint32(aV))
	if 4096 <= uint32(aV) {
		dE = d
		b6 = g
		b7 = aV
		b8 = R
		b9 = cO
		ca = as
		cb = by
		goto a1
	}
	cP = aV
	cQ = R
	cR = cO
	goto Z
bn:
	base.MemoryCopy(m, as, aU+as, R)
	goto bo
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	cS = b + 56
	aW = cS + T
	f8 = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = f8
	f9 = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = f9
	ga = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(aW))) = ga
	if d&3 == 0 {
		V = d
		goto f
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eN == 0 {
		goto bp
	}
	aX = d + 1
	if aX&3 == 0 {
		V = aX
		goto f
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if eO == 0 {
		au = aX
		goto g
	}
	aY = d + 2
	if aY&3 == 0 {
		V = aY
		goto f
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if eP == 0 {
		au = aY
		goto g
	}
	cT = 3
	aZ = d + cT
	if aZ&cT == 0 {
		V = aZ
		goto f
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if eQ == 0 {
		au = aZ
		goto g
	}
	bz = d + 4
	if bz&3 != 0 {
		au = bz
		goto g
	}
	V = bz
f:
	cU = V - 5
	cV = V - 4
bq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cW = 4
	cX = cU + cW
	bA = cV + cW
	cY = *(*int32)(unsafe.Add(a, uint32(bA)))
	cZ = -2139062144
	if (16843008-cY|cY)&cZ == cZ {
		cU = cX
		cV = bA
		goto bq
	}
	c0 = cX
	bB = bA
br:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c1 = 1
	c2 = c0 + c1
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if eR != 0 {
		c0 = c2
		bB = bB + c1
		goto br
	}
	au = c2
g:
	c3 = au - d
bs:
	bC = aW
	a0 = c3
	s = cS
	goto ab
bp:
	c3 = 0
	goto bs
ac:
	m.StepsLeft = c - 1
	Fn695(m, b, d, a0)
	a = m.M
	c = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		h = d
		i = g
		j = b
		k = bC
		l = a0
		n = s
		o = U
		p = u
		q = e
		r = 4
		goto a
	}
	goto ad
ae:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c5 = c4 + 17
	bD = c5
	bE = base.B2i32(4096 <= uint32(c5))
	y = c4
	goto af
ag:
	if bE != 0 {
		c6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
		av = c6
		a1 = base.B2i32(c6 == 0)
		goto ah
	}
	X = bD
	Y = y
	E = y
	F = u
	goto d
ai:
	c7 = eW
	goto aj
ak:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(f == 5) != 0 {
		goto bt
	}
	aw = av
bu:
	e0 = m.G1
	if e0 == 0 {
		goto bv
	}
	da = aw
	goto al
bt:
	c8 = 1
	m.StepsLeft = c - 1
	eY = Fn9808(m, s, c8, y, av)
	a = m.M
	c = m.StepsLeft
	eZ = m.G1
	if eZ == c8 {
		h = d
		i = g
		j = b
		k = av
		l = a1
		n = s
		o = y
		p = u
		q = e
		r = 5
		goto a
	}
	aw = eY
	goto bu
bv:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c9 = base.B2i32(uint32(aw) < uint32(bF))
	if uint32(aw) < uint32(bF) {
		a4 = aw
		bJ = bF
		dc = c9
		bK = u
		goto aq
	}
	X = 17
	Y = 0
	E = c9
	F = u
	goto d
am:
	bG = 0
	db = 17
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bH == bG {
		X = db
		Y = bG
		E = y
		F = bH
		goto d
	}
	a2 = db
	a3 = bG
	ax = bH
	goto an
ao:
	m.StepsLeft = c - 1
	e3 = Fn7559(m, ax, s, y)
	a = m.M
	c = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		h = d
		i = g
		j = b
		k = a2
		l = a3
		n = s
		o = y
		p = ax
		q = e
		r = 6
		goto a
	}
	bI = e3
	goto ap
ar:
	W = bJ - a4
	if W != 0 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	a5 = W + 17
	dd = base.B2i32(4096 <= uint32(a5))
	if 4096 <= uint32(a5) {
		dF = d
		cc = g
		cd = a5
		ce = W
		cf = s
		cg = dd
		ch = bK
		goto a7
	}
	de = a5
	df = W
	dg = dd
	goto as
bw:
	base.MemoryCopy(m, s, a4+s, W)
	goto bx
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	bL = Y + s
	e8 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(bL)+16)) = uint8(e8)
	gb = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = gb
	gc = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(bL))) = gc
	e9 = 34
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(e9)
	dh = e + 15
	if g != 0 {
		goto by
	}
	a6 = dh
bz:
	fb = 120
	*(*uint8)(unsafe.Add(a, uint32(a6-1))) = uint8(fb)
	bO = a6 - 3
	fc = 12322
	*(*uint16)(unsafe.Add(a, uint32(bO))) = uint16(fc)
	ay = bO
	a7 = a6
	az = e - bO + 16
	goto au
by:
	bM = g
	di = dh
bA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bN = di - 1
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bM&15)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(fa)
	dj = int32(uint32(bM) >> 4)
	if dj != 0 {
		bM = dj
		di = bN
		goto bA
	}
	a6 = bN
	goto bz
av:
	m.StepsLeft = c - 1
	Fn695(m, b, ay, az)
	a = m.M
	c = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		h = d
		i = ay
		j = b
		k = a7
		l = az
		n = s
		o = E
		p = F
		q = e
		r = 7
		goto a
	}
	goto aw
az:
	dm = v + 2
	bP = dm
	bQ = base.B2i32(4096 <= uint32(dm))
	goto aA
aB:
	if bQ != 0 {
		dn = *(*int32)(unsafe.Add(a, uint32(b)+12))
		aA = dn
		a9 = base.B2i32(dn == 0)
		goto aC
	}
	ab = bP
	ac = v
	ad = v
	ae = a8
	af = H
	goto e
aD:
	if a9 != 0 {
		dp = aA
		dq = a8
		goto aI
	}
	Z = b + 56
	goto aE
aF:
	do = 1
	m.StepsLeft = c - 1
	fk = Fn9808(m, Z, do, v, aA)
	a = m.M
	c = m.StepsLeft
	fl = m.G1
	if fl == do {
		h = d
		i = G
		j = b
		k = aA
		l = a9
		n = v
		o = Z
		p = H
		q = e
		r = 8
		goto a
	}
	aB = fk
	goto aG
aH:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fn = base.B2i32(uint32(aB) < uint32(ba))
	if uint32(aB) < uint32(ba) {
		bd = aB
		ds = fn
		be = ba
		aE = Z
		bU = H
		goto aN
	}
	ab = 2
	ac = 0
	ad = ba
	ae = Z
	af = H
	goto e
aJ:
	bR = 0
	dr = 2
	bS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bS == bR {
		ab = dr
		ac = bR
		ad = v
		ae = bS
		af = H
		goto e
	}
	bb = dr
	bc = bR
	aC = bS
	aD = b + 56
	goto aK
aL:
	m.StepsLeft = c - 1
	fq = Fn7559(m, aC, aD, v)
	a = m.M
	c = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		h = d
		i = G
		j = b
		k = bb
		l = bc
		n = v
		o = aC
		p = aD
		q = e
		r = 9
		goto a
	}
	bT = fq
	goto aM
aO:
	aa = be - bd
	if aa != 0 {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	bV = aa + 2
	if 4096 <= uint32(bV) {
		dG = d
		dH = G
		dI = b
		dJ = bV
		dK = aa
		dL = be
		dM = aE
		dN = bU
		dO = e
		goto bd
	}
	dt = bV
	du = aa
	goto aP
bB:
	base.MemoryCopy(m, aE, bd+aE, aa)
	goto bC
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	fv = 8236
	*(*uint16)(unsafe.Add(a, uint32(b+ac)+56)) = uint16(fv)
	fw = 34
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(fw)
	dv = e + 15
	if G != 0 {
		goto bD
	}
	bf = dv
bE:
	fy = 120
	*(*uint8)(unsafe.Add(a, uint32(bf-1))) = uint8(fy)
	bY = bf - 3
	fz = 12322
	*(*uint16)(unsafe.Add(a, uint32(bY))) = uint16(fz)
	bg = bY
	bZ = bf
	bh = e - bY + 16
	goto aR
bD:
	bW = G
	dw = dv
bF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bX = dw - 1
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bW&15)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(fx)
	dx = int32(uint32(bW) >> 4)
	if dx != 0 {
		bW = dx
		dw = bX
		goto bF
	}
	bf = bX
	goto bE
aS:
	m.StepsLeft = c - 1
	Fn695(m, b, bg, bh)
	a = m.M
	c = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		h = d
		i = bg
		j = b
		k = bZ
		l = bh
		n = ad
		o = ae
		p = af
		q = e
		r = 10
		goto a
	}
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	fE = fD | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(fE)
	m.G0 = e + 16
	m.StepsLeft = c
	return
aW:
	fG = *(*int32)(unsafe.Add(a, _consts[16]))
	bi = fG
	goto aX
aY:
	m.StepsLeft = c - 1
	Fn3987(m, bi, 16829708, 0)
	a = m.M
	c = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		h = bi
		i = b0
		j = b
		k = b1
		l = b2
		n = b3
		o = b4
		p = b5
		q = e
		r = 11
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	fL = *(*int32)(unsafe.Add(a, _consts[16]))
	bj = fL
	goto a3
a4:
	m.StepsLeft = c - 1
	Fn3987(m, bj, 16829708, 0)
	a = m.M
	c = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		h = bj
		i = b6
		j = b
		k = b7
		l = b8
		n = b9
		o = ca
		p = cb
		q = e
		r = 12
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	fQ = *(*int32)(unsafe.Add(a, _consts[16]))
	bk = fQ
	goto a9
ba:
	m.StepsLeft = c - 1
	Fn3987(m, bk, 16829708, 0)
	a = m.M
	c = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		h = bk
		i = cc
		j = b
		k = cd
		l = ce
		n = cf
		o = cg
		p = ch
		q = e
		r = 13
		goto a
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	fV = *(*int32)(unsafe.Add(a, _consts[16]))
	ci = fV
	goto bf
bg:
	m.StepsLeft = c - 1
	Fn3987(m, ci, 16829708, 0)
	a = m.M
	c = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		h = ci
		i = dH
		j = dI
		k = dJ
		l = dK
		n = dL
		o = dM
		p = dN
		q = dO
		r = 14
		goto a
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1234(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, ca, cb, cc, S, ak, T, al, cd, ce, cf, C, am, an, cg, U int32
	var ao, ch, ap, ci, aq, cj, ck, ar, J, as, at, V, cl, au, cm, k int32
	var c, av, aw, ax, cn, co, ay, cp, cq, az, aA, cr, cs, ct, cu, aB int32
	var aC, aD, g, cv, cw, cx, cy, cz, cA, aE, cB, cC, cD, aF, cE, aG int32
	var W, cF, aH, cG, l, d, aI, aJ, aK, cH, cI, aL, cJ, cK, aM, aN int32
	var cL, cM, cN, cO, aO, aP, aQ, h, cP, cQ, cR, cS, cT, cU, aR, cV int32
	var cW, cX, K, aS, D, cY, L, cZ, aT, c0, c1, c2, c3, c4, c5, aU int32
	var aV, N, c6, c7, aW, X, c8, aX, Y, c9, aY, aZ, a0, O, a1, a2 int32
	var p, a3, da, db, dc, dd, P, q, a4, v, w, Q, a5, de, df, dg int32
	var dh, di, dj, E, r, a6, a7, dk, s, dl, a8, a9, dm, dn, ba, bb int32
	var do, dp, bc, bd, dq, dr, be, bf, ds, dt, bg, bh, du, dv, bi, bj int32
	var dw, dx, bk, bl, dy, dz, t, bm, F, dA, dB, u, y, z, bn, bo int32
	var R, A, dC, dD, dE, bp, B, dF, Z, G, bq, H, dG, dH, br, dI int32
	var aa, bs, dJ, dK, bt, dL, bu, dM, bv, dN, dO, ab, bw, dP, bx, by int32
	var dQ, ac, dR, ad, dS, bz, dT, dU, dV, ae, x, dW, dX, bA, dY, dZ int32
	var d0, d1, d2, d3, bB, bC, d4, bD, af, bE, bF, ag, d5, bG, d6, n int32
	var e, bH, bI, bJ, d7, d8, bK, d9, ea, bL, bM, eb, ec, ed, ee, bN int32
	var bO, bP, i, ef, eg, eh, ei, ej, ek, bQ, el, em, en, eo, ep, eq int32
	var I, bR, bS, er, bT, bU, es, bV, et, bW, eu, ev, ew, ex, bX, ah int32
	var ey, bY, ez, eA, o, f, bZ, b0, b1, eB, eC, b2, eD, eE, b3, b4 int32
	var eF, eG, eH, eI, b5, b6, b7, j, eJ, eK, eL, eM, eN, eO, b8, eP int32
	var eQ, b9, eR, eS, eT, ai, eU, eV int32
	aj = l0 + 148
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 262 <= uint32(ca) {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1228(m, l0)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l1 != 0 {
		goto g
	}
	if 262 <= uint32(S) {
		goto g
	}
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b
	return 0
e:
	if uint32(G) < 3 {
		goto h
	}
	if uint32(G) < uint32(Z) {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25]))) = bq + H
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aa = br + (dI ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(bq+dH))) = uint8(aa)
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25]))) = bs + H
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	dK = int32(uint32(aa) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bs+dJ))) = uint8(dK)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25]))) = bt + H
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	bu = G - 3
	*(*uint8)(unsafe.Add(a, uint32(bt+dL))) = uint8(bu)
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bu&255)+uint32(_consts[27]))))
	bv = l0 + 1176 + dM<<2
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	dO = dN + H
	*(*uint16)(unsafe.Add(a, uint32(bv))) = uint16(dO)
	ab = (aa - H) & 65535
	if uint32(ab) < 256 {
		goto q
	}
	bw = int32(uint32(ab)>>7) + 17920768
r:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	bx = 2
	by = l0 + 2440 + dP<<(uint(bx)%32)
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	ac = 1
	dR = dQ + ac
	*(*uint16)(unsafe.Add(a, uint32(by))) = uint16(dR)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ad - bx
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = dS - ad + ac
	bz = 3
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[28])))
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	ae = ad - bz
	x = dT + ac
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = x
	if uint32(x) <= uint32(dG+br-bz) {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ae
	bD = 1
	af = x + bD
	bE = ae - bD
	if bE != -1 {
		ae = bE
		x = af
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	if dU != dV {
		goto d
	}
	bF = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bF <= ag {
		goto v
	}
	bG = bF
w:
	m.StepsLeft = b - 1
	Fn1247(m, l0, bG, af-ag, 0)
	a = m.M
	b = m.StepsLeft
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d6
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	if bH == 16 {
		goto x
	}
	if bH < 8 {
		goto y
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bM + 1
	eb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(bM+eb))) = uint8(ec)
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))) = uint16(ed)
	ee = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	bN = ee - 8
z:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))) = bN
y:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if uint32(bO) < uint32(bP) {
		goto A
	}
	i = bP
B:
	if i == 0 {
		goto i
	}
	if i != 0 {
		goto C
	}
D:
	eh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = eh + i
	ei = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ei + i
	ej = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ej + i
	ek = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ek - i
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bQ - i
	if i != bQ {
		goto i
	}
	el = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = el
i:
	em = *(*int32)(unsafe.Add(a, uint32(l0)))
	en = *(*int32)(unsafe.Add(a, uint32(em)+16))
	if en != 0 {
		goto d
	}
	m.StepsLeft = b
	return 0
j:
	D = 2
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aT = 1
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2+L+D))))
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aU = c1 & int32(int64(c3)^int64(c4<<(uint(c5)%32)))
	aV = c0 + aU<<(uint(aT)%32)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	*(*uint16)(unsafe.Add(a, uint32(cY+L&cZ<<(uint(aT)%32)))) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aU
	*(*uint16)(unsafe.Add(a, uint32(aV))) = uint16(L)
	if N == 0 {
		Z = D
		G = K
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(c6) <= uint32(K) {
		B = D
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(c7-262) < uint32(L-N) {
		B = D
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(X) < uint32(c8) {
		goto E
	}
	aX = int32(uint32(aW) >> 2)
F:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aY = Y - c9 + 262
	if uint32(aY) <= uint32(Y) {
		goto G
	}
	aZ = 0
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(a0) < uint32(O) {
		goto I
	}
	a1 = O
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = a2 + Y
	a3 = X + p
	da = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(a3-1))))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	P = N
	q = X
	a4 = aX
	v = da
	w = db
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = P + a2
	a5 = Q + q
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if de != v {
		u = q
		y = v
		z = w
		goto c
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(a5-1))))
	if df != w {
		u = q
		y = v
		z = w
		goto c
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if dg != dh {
		u = q
		y = v
		z = w
		goto c
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if di != dj {
		u = q
		y = v
		z = w
		goto c
	}
	E = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = p + E
	a6 = 3
	a7 = r + a6
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	s = E + Q
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(s+a6))))
	if dk != dl {
		t = a7
		goto a
	}
	a8 = 4
	a9 = r + a8
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(s+a8))))
	if dm != dn {
		t = a9
		goto a
	}
	ba = 5
	bb = r + ba
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(s+ba))))
	if do != dp {
		t = bb
		goto a
	}
	bc = 6
	bd = r + bc
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(s+bc))))
	if dq != dr {
		t = bd
		goto a
	}
	be = 7
	bf = r + be
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(s+be))))
	if ds != dt {
		t = bf
		goto a
	}
	bg = 8
	bh = r + bg
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(s+bg))))
	if du != dv {
		t = bh
		goto a
	}
	bi = 9
	bj = r + bi
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(s+bi))))
	if dw != dx {
		t = bj
		goto a
	}
	bk = E + 8
	bl = 10
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(r+bl))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(s+bl))))
	if dy == dz {
		goto M
	}
N:
	t = bk + p + 2
a:
	bm = t - (p + 258)
	F = bm + 258
	if F <= q {
		u = q
		y = v
		z = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = P
	if a1 <= F {
		goto O
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(F+p))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bm+p+257))))
	u = F
	y = dA
	z = dB
c:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(dd+P&dc<<1))))
	if uint32(bn) <= uint32(aZ) {
		R = u
		goto k
	}
	bo = a4 - 1
	if bo != 0 {
		P = bn
		q = u
		a4 = bo
		v = y
		w = z
		goto K
	}
	R = u
k:
	if uint32(R) < uint32(O) {
		goto P
	}
	A = O
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = A
	if 5 < uint32(A) {
		B = A
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if dC != 1 {
		goto R
	}
S:
	bp = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bp
	B = bp
b:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	Z = B
	G = dF
	goto e
o:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	K = cc
	aS = cb
	goto j
g:
	if S != 0 {
		goto T
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if cd != 0 {
		goto U
	}
V:
	ar = 2
	J = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(ar) <= uint32(J) {
		goto W
	}
	as = J
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32]))) = as
	if l1 == 4 {
		goto Y
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	if cE == 0 {
		goto l
	}
	aG = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aG <= W {
		goto Z
	}
	aH = aG
aa:
	m.StepsLeft = b - 1
	Fn1247(m, l0, aH, J-W, 0)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cG
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	if aI == 16 {
		goto ab
	}
	if aI < 8 {
		goto ac
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aN + 1
	cL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(aN+cL))) = uint8(cM)
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))) = uint16(cN)
	cO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	aO = cO - 8
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29]))) = aO
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if uint32(aP) < uint32(aQ) {
		goto ae
	}
	h = aQ
af:
	if h == 0 {
		goto m
	}
	if h != 0 {
		goto ag
	}
ah:
	cR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cR + h
	cS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cS + h
	cT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cT + h
	cU = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cU - h
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aR - h
	if h != aR {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cV
m:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+16))
	if cX != 0 {
		goto l
	}
	m.StepsLeft = b
	return 0
T:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if 2 < uint32(S) {
		K = T
		aS = ak
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = T
	al = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = al
	Z = al
	G = T
	goto e
U:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	C = 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ce+cf-C))))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25]))) = an + C
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(an+cg))) = uint8(U)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25]))) = ao + C
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(ao+ch))) = uint8(U)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25]))) = ap + C
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(ap+ci))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = U
	aq = aj + am<<2
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	ck = cj + C
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(ck)
	goto V
W:
	as = ar
	goto X
Y:
	at = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if at <= V {
		goto ai
	}
	au = at
aj:
	m.StepsLeft = b - 1
	Fn1247(m, l0, au, J-V, 1)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cm
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(k)+28))
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	if av == 16 {
		goto ak
	}
	if av < 8 {
		goto al
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aA + 1
	cr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(aA+cr))) = uint8(cs)
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = uint16(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	aB = cu - 8
am:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = aB
al:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(aC) < uint32(aD) {
		goto an
	}
	g = aD
ao:
	if g == 0 {
		goto n
	}
	if g != 0 {
		goto ap
	}
aq:
	cx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cx + g
	cy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cy + g
	cz = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cz + g
	cA = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cA - g
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aE - g
	if g != aE {
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cB
n:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+16))
	if cD != 0 {
		goto ar
	}
	aF = 2
as:
	m.StepsLeft = b
	return aF
ai:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = cl + V
	goto aj
ak:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw + ax
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(aw+cn))) = uint8(co)
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay + ax
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(ay+cp))) = uint8(cq)
	az = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = uint16(az)
	aB = az
	goto am
an:
	g = aC
	goto ao
ap:
	cv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, cv, cw, g)
	goto aq
ar:
	aF = 3
	goto as
l:
	m.StepsLeft = b
	return 1
Z:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aH = cF + W
	goto aa
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aJ + aK
	cH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+cH))) = uint8(cI)
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aL + aK
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(aL+cJ))) = uint8(cK)
	aM = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))) = uint16(aM)
	aO = aM
	goto ad
ae:
	h = aP
	goto af
ag:
	cP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, cP, cQ, h)
	goto ah
E:
	aX = aW
	goto F
G:
	aZ = aY
	goto H
I:
	a1 = a0
	goto J
M:
	if uint32(E+2) < 250 {
		E = bk
		goto L
	}
	goto N
O:
	R = F
	goto k
P:
	A = R
	goto Q
R:
	if A != 3 {
		B = A
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if uint32(dD-dE) < 4097 {
		B = 3
		goto b
	}
	goto S
h:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if eo != 0 {
		goto at
	}
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ai
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = eU + ai
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = eV - ai
	goto d
q:
	bw = ab + 17920512
	goto r
t:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bA = 1
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0+x+2))))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bB = dZ & int32(int64(d1)^int64(d2<<(uint(d3)%32)))
	bC = dY + bB<<(uint(bA)%32)
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	*(*uint16)(unsafe.Add(a, uint32(dW+dX&x<<(uint(bA)%32)))) = uint16(d4)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bB
	*(*uint16)(unsafe.Add(a, uint32(bC))) = uint16(x)
	goto u
v:
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bG = d5 + ag
	goto w
x:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bJ = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bI + bJ
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(bI+d7))) = uint8(d8)
	bK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bK + bJ
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(bK+d9))) = uint8(ea)
	bL = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))) = uint16(bL)
	bN = bL
	goto z
A:
	i = bO
	goto B
C:
	ef = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	base.MemoryCopy(m, ef, eg, i)
	goto D
at:
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	I = 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ep+eq-I))))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25]))) = bS + I
	er = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(bS+er))) = uint8(bT)
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25]))) = bU + I
	es = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(bU+es))) = uint8(bT)
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25]))) = bV + I
	et = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(bV+et))) = uint8(bR)
	bW = aj + bR<<2
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	ev = eu + I
	*(*uint16)(unsafe.Add(a, uint32(bW))) = uint16(ev)
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[28])))
	if ew != ex {
		goto f
	}
	bX = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bX <= ah {
		goto au
	}
	bY = bX
av:
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = b - 1
	Fn1247(m, l0, bY, ez-ah, 0)
	a = m.M
	b = m.StepsLeft
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = eA
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(o)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	if bZ == 16 {
		goto aw
	}
	if bZ < 8 {
		goto ax
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b4 + 1
	eF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(b4+eF))) = uint8(eG)
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))) = uint16(eH)
	eI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	b5 = eI - 8
ay:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = b5
ax:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if uint32(b6) < uint32(b7) {
		goto az
	}
	j = b7
aA:
	if j == 0 {
		goto f
	}
	if j != 0 {
		goto aB
	}
aC:
	eL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = eL + j
	eM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eM + j
	eN = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = eN + j
	eO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = eO - j
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b8 - j
	if j != b8 {
		goto f
	}
	eP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eP
f:
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	b9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = eQ + b9
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = eR - b9
	eS = *(*int32)(unsafe.Add(a, uint32(l0)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+16))
	if eT != 0 {
		goto d
	}
	goto p
au:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bY = ey + ah
	goto av
aw:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b1 = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b0 + b1
	eB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(b0+eB))) = uint8(eC)
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b2 + b1
	eD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(b2+eD))) = uint8(eE)
	b3 = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))) = uint16(b3)
	b5 = b3
	goto ay
az:
	j = b6
	goto aA
aB:
	eJ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	base.MemoryCopy(m, eJ, eK, j)
	goto aC
}
func Fn1243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var R, q, b, ay, r, az, A, cb, n, aA, cc, cd, ce, aB, cf, cg int32
	var aC, ch, aD, ci, cj, ck, aE, cl, cm, S, aF, T, aG, cn, U, aH int32
	var co, cp, aI, aJ, aK, cq, h, i, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, V, W, aL, aM, aN, X, g, e, j, Y int32
	var Z, aa, cF, aO, B, aP, u, ab, aQ, aR, k, f, C, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, D, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, cG, E, F, bx, ac, by, bz, cH, bA int32
	var G, bB, bC, cI, cJ, ad, ae, bD, af, bE, bF, cK, v, bG, bH, bI int32
	var bJ, bK, s, H, I, J, K, bL, bM, cL, ag, bN, bO, bP, w, bQ int32
	var L, ah, bR, ai, x, o, N, bS, O, bT, cM, cN, aj, ak, al, am int32
	var an, y, bU, bV, bW, t, ao, bX, cO, bY, p, P, bZ, cP, cQ, l int32
	var ap, z, b0, b1, aq, b2, ar, cR, b3, b4, b5, as, b6, at, b7, au int32
	var b8, av, aw, b9, cS, ax, cT, cU, cV, ca, d int32
	var Q int64
	R = 0
	q = m.G0
	b = q + -64
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	if l2 != 0 {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l4)))
	h = cq
i:
	i = 0
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	if cr != 0 {
		goto j
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+58)))
	if cs != 0 {
		goto k
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	if ct != 0 {
		goto l
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+54)))
	if cu != 0 {
		goto m
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	if cv != 0 {
		goto n
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	if cw != 0 {
		goto o
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if cx != 0 {
		goto p
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+46)))
	if cy != 0 {
		goto q
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	if cz != 0 {
		goto r
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	if cA != 0 {
		goto s
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	if cB != 0 {
		goto t
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+38)))
	if cC != 0 {
		goto u
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	if cD != 0 {
		goto v
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+34)))
	if cE != 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = W + aL
	aM = 320
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(aM)
	aN = 0
	*(*uint16)(unsafe.Add(a, uint32(W)+2)) = uint16(aN)
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = X + aL
	*(*uint16)(unsafe.Add(a, uint32(X)+2)) = uint16(aN)
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(aM)
	ca = 1
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ca
	d = 0
a:
	m.StepsLeft = c
	return d
e:
	f = -1
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+34)))
	if 2 < uint32(C) {
		d = f
		goto a
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	aT = (4-C<<1)&65534 - aS
	if aT < 0 {
		d = f
		goto a
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+38)))
	aV = aT<<1 - aU
	if aV < 0 {
		d = f
		goto a
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	aX = aV<<1 - aW
	if aX < 0 {
		d = f
		goto a
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	aZ = aX<<1 - aY
	if aZ < 0 {
		d = f
		goto a
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	a1 = aZ<<1 - a0
	if a1 < 0 {
		d = f
		goto a
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+46)))
	a3 = a1<<1 - a2
	if a3 < 0 {
		d = f
		goto a
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	a5 = a3<<1 - a4
	if a5 < 0 {
		d = f
		goto a
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	a7 = a5<<1 - a6
	if a7 < 0 {
		d = f
		goto a
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	a9 = a7<<1 - a8
	if a9 < 0 {
		d = f
		goto a
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(b)+54)))
	bb = a9<<1 - ba
	if bb < 0 {
		d = f
		goto a
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	bd = bb<<1 - bc
	if bd < 0 {
		d = f
		goto a
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(b)+58)))
	bf = bd<<1 - be
	if bf < 0 {
		d = f
		goto a
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	bh = bf<<1 - bg
	if bh < 0 {
		d = f
		goto a
	}
	bi = bh << 1
	if uint32(bi) < uint32(ab) {
		d = f
		goto a
	}
	bj = 0
	if base.B2i32(l0 == bj)|aR != 0 {
		goto y
	}
	bk = bj
z:
	if bk != 0 {
		d = f
		goto a
	}
	D = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(D)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(C)
	bl = C + aS
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bl)
	bm = bl + aU
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(bm)
	bn = bm + aW
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(bn)
	bo = bn + aY
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bo)
	bp = bo + a0
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(bp)
	bq = bp + a2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bq)
	br = bq + a4
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(br)
	bs = br + a6
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(bs)
	bt = bs + a8
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(bt)
	bu = bt + ba
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(bu)
	bv = bu + bc
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(bv)
	bw = bv + be
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(bw)
	cG = bw + bg
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(cG)
	if l2 == D {
		goto c
	}
	if l2 != 1 {
		goto A
	}
	ae = D
B:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(l1+ae<<1))))
	if bD == 0 {
		goto c
	}
	af = 1
	bE = b + bD<<(uint(af)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	cK = bF + af
	*(*uint16)(unsafe.Add(a, uint32(bE))) = uint16(cK)
	*(*uint16)(unsafe.Add(a, uint32(l5+bF<<(uint(af)%32)))) = uint16(ae)
c:
	v = 0
	switch l0 {
	case 0:
		s = 20
		H = v
		I = l5
		J = l5
		K = v
		goto d
	case 1:
		goto C
	default:
	}
	bG = 2
	bH = base.B2i32(l0 == bG)
	bI = 0
	bJ = 17920448
	bK = 17920384
	if l0 != bG {
		goto D
	}
	if 9 < uint32(k) {
		d = 1
		goto a
	}
	s = bI
	H = v
	I = bK
	J = bJ
	K = bH
d:
	bL = 1
	bM = bL << (uint(k) % 32)
	cL = *(*int32)(unsafe.Add(a, uint32(l3)))
	ag = 0
	bN = ag
	bO = aQ
	bP = k
	w = ag
	bQ = ag
	L = cL
	ah = bM
	bR = -1
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ai = int32(1) << (uint(bP) % 32)
	x = bN
	o = bO
	N = bQ
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bS = 1
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l5+N<<(uint(bS)%32)))))
	if uint32(O+bS) < uint32(s) {
		aj = O
		ak = 0
		goto g
	}
	if uint32(O) < uint32(s) {
		goto F
	}
	bT = (O - s) << 1
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(I+bT))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bT+J))))
	aj = cM
	ak = cN
g:
	al = 2
	am = o - w
	an = int32(-1) << (uint(am) % 32)
	y = L + (int32(uint32(x)>>(uint(w)%32))<<(uint(al)%32) + int32(int64(ai)+int64(an))<<(uint(al)%32))
	bU = ai
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ak)
	*(*uint16)(unsafe.Add(a, uint32(y+2))) = uint16(aj)
	*(*uint8)(unsafe.Add(a, uint32(y+1))) = uint8(am)
	bV = int32(int64(an) + int64(bU))
	if bV != 0 {
		y = y + an<<(uint(al)%32)
		bU = bV
		goto G
	}
	bW = 1
	t = bW << (uint(o-bW) % 32)
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if t&x != 0 {
		t = int32(uint32(t) >> 1)
		goto H
	}
	ao = 1
	bX = q + -32 + o<<(uint(ao)%32)
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	bY = cO - ao
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(bY)
	if t != 0 {
		goto I
	}
	p = 0
J:
	P = N + 1
	if bY&65535 == 0 {
		goto K
	}
	l = o
L:
	if uint32(l) <= uint32(k) {
		x = p
		o = l
		N = P
		goto f
	}
	ap = p & (bM - bL)
	if ap == bR {
		x = p
		o = l
		N = P
		goto f
	}
	if w != 0 {
		goto M
	}
	z = k
N:
	b0 = l - z
	b1 = int32(1) << (uint(b0) % 32)
	if uint32(l) < uint32(u) {
		goto O
	}
	b6 = b1
	at = b0
P:
	b7 = 1
	au = b6 + ah
	if H&base.B2i32(852 < uint32(au)) != 0 {
		d = b7
		goto a
	}
	if K&base.B2i32(592 < uint32(au)) != 0 {
		d = b7
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	av = 2
	aw = b8 + ap<<(uint(av)%32)
	*(*uint8)(unsafe.Add(a, uint32(aw)+1)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(at)
	b9 = L + ai<<(uint(av)%32)
	cS = int32(uint32(b9-b8) >> (uint(av) % 32))
	*(*uint16)(unsafe.Add(a, uint32(aw)+2)) = uint16(cS)
	bN = p
	bO = l
	bP = at
	w = z
	bQ = P
	L = b9
	ah = au
	bR = ap
	goto E
b:
	if uint32(g) < uint32(e) {
		goto Q
	}
	Y = e
R:
	Z = q + -32 | 2
	aa = 1
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if cF != 0 {
		B = aa
		goto T
	}
	aO = aa + 1
	if e != aO {
		Z = Z + 2
		aa = aO
		goto S
	}
	B = e
T:
	if uint32(B) < uint32(Y) {
		goto U
	}
	aP = B
V:
	u = e
	ab = j
	aQ = B
	aR = 1
	k = aP
	goto e
h:
	ay = l2 & 3
	if 4 <= uint32(l2) {
		goto W
	}
	aF = R
X:
	T = l1 + aF<<1
	aG = ay
Y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	U = 1
	aH = q + -32 + cn<<(uint(U)%32)
	co = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	cp = co + U
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(cp)
	aI = aG - U
	if aI != 0 {
		T = T + 2
		aG = aI
		goto Y
	}
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+62)))
	if aK == 0 {
		h = aJ
		goto i
	}
	g = aJ
	e = 15
	j = aK
	goto b
W:
	r = l1
	az = R
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = q + -32
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	n = 1
	aA = A + cb<<(uint(n)%32)
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	cd = cc + n
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(cd)
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(r+2))))
	aB = A + ce<<(uint(n)%32)
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	cg = cf + n
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(cg)
	aC = 4
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(r+aC))))
	aD = A + ch<<(uint(n)%32)
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	cj = ci + n
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(cj)
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(r+6))))
	aE = A + ck<<(uint(n)%32)
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	cm = cl + n
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(cm)
	S = az + aC
	if l2&-4 != S {
		r = r + 8
		az = S
		goto aa
	}
	if ay == 0 {
		goto Z
	}
	aF = S
	goto X
j:
	g = h
	e = 14
	j = i
	goto b
k:
	g = h
	e = 13
	j = i
	goto b
l:
	g = h
	e = 12
	j = i
	goto b
m:
	g = h
	e = 11
	j = i
	goto b
n:
	g = h
	e = 10
	j = i
	goto b
o:
	g = h
	e = 9
	j = i
	goto b
p:
	g = h
	e = 8
	j = i
	goto b
q:
	g = h
	e = 7
	j = i
	goto b
r:
	g = h
	e = 6
	j = i
	goto b
s:
	g = h
	e = 5
	j = i
	goto b
t:
	g = h
	e = 4
	j = i
	goto b
u:
	g = h
	e = 3
	j = i
	goto b
v:
	g = h
	e = 2
	j = i
	goto b
w:
	V = 1
	u = V
	ab = i
	aQ = V
	aR = R
	k = V
	goto e
Q:
	Y = g
	goto R
U:
	aP = Y
	goto V
y:
	bk = base.B2i32(bi != ab)
	goto z
A:
	E = l1
	F = D
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if bx != 0 {
		goto ac
	}
ad:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(E+2))))
	if bA != 0 {
		goto ae
	}
af:
	ad = F + 2
	if l2&-2 != ad {
		E = E + 4
		F = ad
		goto ab
	}
	if l2&1 == 0 {
		goto c
	}
	ae = ad
	goto B
ac:
	ac = 1
	by = b + bx<<(uint(ac)%32)
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	cH = bz + ac
	*(*uint16)(unsafe.Add(a, uint32(by))) = uint16(cH)
	*(*uint16)(unsafe.Add(a, uint32(l5+bz<<(uint(ac)%32)))) = uint16(F)
	goto ad
ae:
	G = 1
	bB = b + bA<<(uint(G)%32)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	cI = bC + G
	*(*uint16)(unsafe.Add(a, uint32(bB))) = uint16(cI)
	cJ = F + G
	*(*uint16)(unsafe.Add(a, uint32(l5+bC<<(uint(G)%32)))) = uint16(cJ)
	goto af
C:
	if 9 < uint32(k) {
		d = 1
		goto a
	}
	s = 257
	H = 1
	I = 17920256
	J = 17920320
	K = v
	goto d
D:
	s = bI
	H = v
	I = bK
	J = bJ
	K = bH
	goto d
ag:
	if p != 0 {
		goto ah
	}
ai:
	cV = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cV + ah<<2
	ca = k
	goto x
F:
	aj = 0
	ak = 96
	goto g
I:
	p = (t-ao)&x + t
	goto J
K:
	if u == o {
		goto ag
	}
	bZ = 1
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(l5+P<<(uint(bZ)%32)))))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(l1+cP<<(uint(bZ)%32)))))
	l = cQ
	goto L
M:
	z = w
	goto N
O:
	aq = l
	b2 = b1
	ar = q + -32 + l<<1
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	b3 = b2 - cR
	if 0 < b3 {
		goto ak
	}
	as = aq - z
al:
	b6 = int32(1) << (uint(as) % 32)
	at = as
	goto P
ak:
	b4 = 1
	b5 = aq + b4
	if uint32(b5) < uint32(u) {
		aq = b5
		b2 = b3 << (uint(b4) % 32)
		ar = ar + 2
		goto aj
	}
	as = u - z
	goto al
ah:
	ax = L + p<<2
	cT = 0
	*(*uint16)(unsafe.Add(a, uint32(ax)+2)) = uint16(cT)
	*(*uint8)(unsafe.Add(a, uint32(ax)+1)) = uint8(am)
	cU = 64
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(cU)
	goto ai
}
func Fn1454(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, f1, f2, f3, f4, f5, A, f6, f7, f8, f9, ga, gb, gc, gd, ge int32
	var c, e, c6, ay, c7, c8, G, c9, H, gf, gg, gh, gi, gj, gk, gl int32
	var f, gm, gn, bL, da, U, d, az, v, gp, db, V, gq, r, gr, dc int32
	var bM, gs, gt, gu, gv, gw, aA, gx, gy, gz, gA, bN, aB, dd, de, gB int32
	var gC, gD, gE, gF, gG, gH, df, gI, gJ, bO, bP, aC, gK, dg, gL, gM int32
	var dh, gN, gO, di, gP, gQ, gR, gS, gT, gU, aD, gV, gW, gX, dj, gY int32
	var aE, gZ, aF, g0, aG, dk, aH, bQ, g1, bR, g2, g3, g4, g5, g6, aI int32
	var g7, g8, g9, ha, bS, aJ, dl, dm, hb, hc, hd, he, hf, hg, hh, dn int32
	var hi, hj, bT, bU, aK, hk, do, hl, hm, dp, hn, ho, dq, hp, hq, hr int32
	var hs, ht, hu, aL, hv, hw, hx, dr, ds, hy, W, hz, dt, du, X, dv int32
	var hA, dw, bV, dx, aM, dy, dz, dA, dB, dC, bW, bX, Y, E, hB, dD int32
	var Z, aN, hC, dE, bY, hD, dF, bZ, B, aO, hE, hF, aP, hG, b0, hH int32
	var hI, hJ, hK, hL, aQ, hM, hN, hO, hP, b1, aR, dG, dH, hQ, hR, hS int32
	var hT, hU, hV, hW, dI, hX, hY, b2, b3, aS, hZ, dJ, h0, h1, dK, h2 int32
	var h3, dL, h4, h5, h6, h7, h8, h9, aT, ia, ib, ic, dM, id, aU, ie int32
	var aV, ig, aW, dN, aa, b4, ih, b5, ii, ij, ik, il, im, aX, in, io int32
	var ip, iq, b6, aY, dO, dP, ir, is, it, iu, iv, iw, ix, dQ, iy, iz int32
	var b7, b8, aZ, iA, dR, iB, iC, dS, iD, iE, dT, iF, iG, iH, iI, iJ int32
	var iK, a0, iL, iM, iN, dU, iO, ab, iP, dV, dW, dX, dY, L, iQ, dZ int32
	var d0, d1, b9, d2, d3, d4, a1, a2, C, F, iR, iS, a3, ac, iT, iU int32
	var iV, ca, iW, a4, a5, iX, cb, iY, iZ, i0, i1, i2, a6, i3, i4, i5 int32
	var i6, cc, a7, d5, d6, i7, i8, i9, ja, jb, jc, jd, d7, je, jf, cd int32
	var ce, a8, jg, d8, jh, ji, d9, jj, jk, ea, jl, jm, jn, jo, jp, jq int32
	var a9, jr, js, jt, eb, ju, I, jv, jw, ba, jx, jy, jz, ec, jA, cf int32
	var ed, cg, ee, bb, ef, eg, eh, ei, ej, ek, N, bc, ch, u, ci, s int32
	var jB, el, ad, t, x, jC, em, jD, jE, jF, jG, jH, jI, bd, jJ, jK int32
	var jL, jM, O, en, cj, eo, jN, jO, jP, jQ, jR, jS, jT, ck, jU, cl int32
	var be, ep, cm, jV, eq, bf, jW, er, es, et, jX, eu, ev, bg, cn, bh int32
	var jY, ew, jZ, j0, P, j1, co, bi, cp, ex, cq, cr, bj, ey, cs, ez int32
	var j2, bk, eA, j3, bl, j4, j5, j6, j7, j8, ae, j9, ka, kb, kc, kd int32
	var ct, cu, af, eB, eC, ke, kf, kg, kh, ki, kj, kk, cv, kl, km, cw int32
	var eD, kn, cx, eE, bm, ko, kp, bn, kq, eF, eG, kr, ks, cy, kt, ku int32
	var kv, kw, cz, kx, ky, eH, kz, eI, kA, eJ, eK, eL, kB, kC, kD, kE int32
	var kF, kG, ag, kH, kI, kJ, eM, eN, kK, eO, kL, eP, eQ, eR, eS, kM int32
	var kN, kO, kP, kQ, kR, bo, kS, kT, kU, cA, kV, y, kW, kX, bp, z int32
	var kY, kZ, k0, eT, k1, cB, cC, k2, k3, k4, cD, k5, bq, k6, cE, k7 int32
	var k8, k9, la, lb, eU, lc, ld, br, eV, le, lf, lg, lh, li, lj, lk int32
	var eW, ll, eX, J, eY, lm, ln, lo, eZ, lp, lq, cF, lr, e0, ls, lt int32
	var lu, lv, lw, lx, ly, e1, lz, lA, lB, e2, lC, cG, lD, bs, lE, lF int32
	var lG, lH, lI, bt, lJ, lK, lL, lM, ah, e3, e4, e5, lN, lO, lP, lQ int32
	var lR, lS, lT, cH, lU, e6, e7, cI, bu, bv, lV, e8, bw, e9, lW, lX int32
	var Q, ai, lY, fa, lZ, l2, fb, fc, cJ, fd, l3, fe, l4, l5, ff, cK int32
	var fg, fh, fi, fj, l6, l7, l8, l9, ma, mb, bx, mc, md, me, mf, mg int32
	var mh, aj, mi, mj, mk, fk, ml, fl, R, ak, mm, by, mn, fm, mo, mp int32
	var mq, mr, ms, bz, mt, mu, mv, mw, bA, cL, cM, cN, mx, my, mz, mA int32
	var mB, mC, mD, mE, fn, fo, mF, mG, fp, mH, mI, mJ, mK, mL, mM, mN int32
	var bB, mO, mP, mQ, fq, mR, cO, mS, bC, mT, cP, mU, mV, mW, mX, mY int32
	var fr, mZ, m0, bD, fs, m1, m2, m3, m4, m5, m6, m7, ft, m8, fu, K int32
	var fv, m9, na, nb, fw, nc, nd, cQ, ne, fx, nf, ng, nh, ni, nj, nk int32
	var nl, fy, nm, nn, no, fz, np, fA, nq, nr, bE, ns, nt, al, am, an int32
	var ao, ap, aq, S, ar, nu, as, cR, cS, cT, at, cU, cV, cW, cX, nv int32
	var bF, nw, nx, ny, nz, nA, bG, nB, nC, nD, nE, au, fB, fC, fD, nF int32
	var nG, nH, nI, nJ, nK, nL, cY, nM, fE, fF, cZ, bH, bI, nN, fG, bJ int32
	var fH, nO, nP, T, av, nQ, fI, nR, nS, fJ, fK, c0, fL, nT, fM, nU int32
	var nV, fN, c1, fO, fP, fQ, fR, nW, nX, nY, nZ, n0, n1, bK, n2, n3 int32
	var n4, n5, n6, n7, c2, n8, c3, n9, oa, ob, oc, od, fS, oe, of, aw int32
	var fT, og, oh, oi, oj, ok, ol, om, c4, on, oo, fU, ax, fV, op, oq int32
	var fW, or, os, ot, ou, c5, ov, fX, ow, ox, fY, fZ, oy, oz, oA, oB int32
	var oC, oD, f0, oE, oF, oG, oH, oI, g, h, i, j, k, l, n, o int32
	var p, q, oJ, oK, oL, oM, oN, oO, D, oP, oQ, oR int32
	w = 0
	f1 = m.G1
	if f1 == 2 {
		goto C
	}
	c = l0
	e = l1
	c6 = w
	ay = w
	c7 = w
	c8 = w
	G = w
	c9 = w
	H = w
D:
	gf = m.G1
	if gf == 2 {
		goto E
	}
	f = w
F:
	gm = m.G1
	if gm == 0 {
		goto G
	}
	U = c6
	d = c7
	az = c8
	v = c9
H:
	gp = m.G1
	if gp == 0 {
		goto I
	}
	r = az
J:
	gr = m.G1
	dc = 0
	if base.B2i32(gr == dc)|base.B2i32(f == dc) != 0 {
		goto K
	}
	aE = U
L:
	gZ = m.G1
	if gZ != 0 {
		goto M
	}
	aF = base.B2i32(aE != 2)
N:
	g0 = m.G1
	if g0 == 0 {
		goto O
	}
	aH = aE
	bQ = aF
P:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(f == 1) != 0 {
		goto Q
	}
	W = aH
R:
	hz = m.G1
	if hz == 0 {
		goto S
	}
	du = bQ
T:
	X = W
	dv = du
U:
	hA = m.G1
	if hA == 0 {
		goto V
	}
	dz = X
	dA = dv
	dB = G
	dC = H
W:
	bW = dz
	bX = dA
	Y = dB
	E = dC
g:
	hB = m.G1
	if hB == 0 {
		goto X
	}
	B = bW
	aO = bX
Y:
	hE = m.G1
	if hE == 0 {
		goto Z
	}
	aP = aO
aa:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(f == 2) != 0 {
		goto ab
	}
	aU = Y
ac:
	ie = m.G1
	if ie != 0 {
		goto ad
	}
	aV = base.B2i32(aU != 2)
ae:
	ig = m.G1
	if ig == 0 {
		goto af
	}
	aa = aV
	b4 = aU
ag:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(f == 3) != 0 {
		goto ah
	}
	ab = b4
ai:
	iP = m.G1
	if iP == 0 {
		goto aj
	}
	dW = B
ak:
	dX = dW
	dY = aa
	L = ab
al:
	iQ = m.G1
	if iQ == 0 {
		goto am
	}
	d2 = dX
	d3 = dY
	d4 = E
an:
	a1 = d2
	a2 = d3
	C = L
	F = d4
e:
	iR = m.G1
	if iR == 0 {
		goto ao
	}
	a3 = a1
	ac = a2
ap:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(f == 4) != 0 {
		goto aq
	}
ar:
	iV = m.G1
	if iV == 0 {
		goto as
	}
	a4 = a3
	a5 = ac
at:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(f == 5) != 0 {
		goto au
	}
	I = a4
av:
	jv = m.G1
	if jv == 0 {
		goto aw
	}
	ba = a5
ax:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(f == 6) != 0 {
		goto ay
	}
	ec = r
az:
	jA = m.G1
	if jA == 0 {
		goto aA
	}
	eg = I
	eh = ba
	ei = ec
	ej = v
	ek = F
aB:
	N = eg
	bc = eh
	ch = ei
	u = C
	ci = ej
	s = ek
h:
	jB = m.G1
	if jB == 0 {
		goto aC
	}
	ad = bc
	t = ch
	x = ci
aD:
	jC = m.G1
	if ad != 0 {
		goto aE
	}
	em = 1
aF:
	if em != 0 {
		goto aG
	}
	fl = e
	R = N
	ak = ad
aH:
	mm = m.G1
	if mm != 0 {
		goto aI
	}
	by = d + 108
aJ:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(f == 13) != 0 {
		goto aK
	}
	cO = by
aL:
	mS = m.G1
	if mS == 0 {
		goto aM
	}
	bC = cO
aN:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(f == 14) != 0 {
		goto aO
	}
	fA = bC
aP:
	nq = m.G1
	if nq == 0 {
		goto aQ
	}
	bE = fA
aR:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(f == 15) != 0 {
		goto aS
	}
aT:
	al = c
	am = bE
	an = R
	ao = ak
	ap = t
	aq = u
	S = x
	ar = s
b:
	nu = m.G1
	if nu == 0 {
		goto aU
	}
	as = al
	cR = am
	cS = an
	cT = ao
	at = d
	cU = ap
	cV = aq
	cW = S
	cX = ar
aV:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(f == 16) != 0 {
		goto aW
	}
aX:
	n6 = m.G1
	if n6 == 0 {
		goto aY
	}
	c2 = as
aZ:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(f == 17) != 0 {
		goto a0
	}
a1:
	oI = m.G1
	if oI == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 36
	f5 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(A)))
	f7 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(A)+20))
	gb = *(*int32)(unsafe.Add(a, uint32(A)+24))
	gc = *(*int32)(unsafe.Add(a, uint32(A)+28))
	gd = *(*int32)(unsafe.Add(a, uint32(A)+32))
	ge = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = f6
	e = ge
	c6 = f7
	ay = f8
	c7 = f9
	c8 = ga
	G = gb
	c9 = gc
	H = gd
	goto D
a:
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = q
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN + 4
	oO = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = p
	oP = m.G2
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oR + 36
	m.StepsLeft = b
	return 0
E:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	f = gl
	goto F
G:
	gn = m.G0
	bL = gn - 112
	m.G0 = bL
	*(*int32)(unsafe.Add(a, uint32(bL)+108)) = e
	da = *(*int32)(unsafe.Add(a, uint32(c)+96))
	U = da
	d = bL
	az = base.B2i32(da == 2)
	v = 0
	goto H
I:
	if az != 0 {
		al = c
		am = e
		an = U
		ao = ay
		ap = az
		aq = G
		S = v
		ar = H
		goto b
	}
	if e == 0 {
		goto i
	}
	if e&3 != 0 {
		goto i
	}
	V = e + 4
c:
	gq = *(*int32)(unsafe.Add(a, uint32(V)))
	r = gq
	goto J
i:
	switch e {
	case 0:
		V = 18723844
		goto c
	default:
	case 2:
		goto a3
	case 6:
		goto a4
	}
	if e&1 != 0 {
		goto a5
	}
	db = 18725340
a6:
	V = db
	goto c
a4:
	V = 18723840
	goto c
a3:
	V = 18723836
	goto c
a5:
	db = 18723772
	goto a6
K:
	bM = 0
	gs = m.G1
	if gs == 2 {
		goto a7
	}
	bN = U
	aB = r
	dd = bM
	de = bM
a8:
	gB = m.G1
	if gB == 2 {
		goto a9
	}
	df = bM
ba:
	gI = m.G1
	if gI == 0 {
		goto bb
	}
	bP = dd
	aC = de
bc:
	gK = m.G1
	dg = 0
	if base.B2i32(gK == dg)|base.B2i32(df == dg) != 0 {
		goto bd
	}
	dh = aB
be:
	gN = m.G1
	if gN == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gY = m.G1
	if gY == 1 {
		g = c
		h = e
		i = U
		j = ay
		k = d
		l = r
		n = G
		o = v
		p = H
		q = 0
		goto a
	}
	aE = dj
	goto L
a7:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 16
	gw = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(aA)))
	gy = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	bN = gx
	aB = gy
	dd = gA
	de = gz
	goto a8
bg:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = 0
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bN
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bP
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 16
	dj = 0
	goto j
a9:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	df = gH
	goto ba
bb:
	gJ = m.G0
	bO = gJ - 16
	m.G0 = bO
	bP = bO + 12
	aC = bO
	goto bc
bd:
	m.StepsLeft = b - 1
	gL = Fn4753(m, bN, aB, bP)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		goto bg
	}
	dh = gL
	goto be
bf:
	gO = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	m.G0 = aC + 16
	if dh != 0 {
		goto bh
	}
	di = 2
bi:
	dj = di
	goto j
bh:
	di = gO
	goto bi
M:
	aF = ay
	goto N
O:
	if aF != 0 {
		X = aE
		dv = aF
		goto U
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+100))
	dk = base.B2i32(aG&-3 == 0)
	if aG&-3 == 0 {
		bW = aG
		bX = dk
		Y = G
		E = H
		goto g
	}
	aH = aG
	bQ = dk
	goto P
Q:
	bR = 0
	g2 = m.G1
	if g2 == 2 {
		goto bj
	}
	bS = aH
	aJ = r
	dl = bR
	dm = bR
bk:
	hb = m.G1
	if hb == 2 {
		goto bl
	}
	dn = bR
bm:
	hi = m.G1
	if hi == 0 {
		goto bn
	}
	bU = dl
	aK = dm
bo:
	hk = m.G1
	do = 0
	if base.B2i32(hk == do)|base.B2i32(dn == do) != 0 {
		goto bp
	}
	dp = aJ
bq:
	hn = m.G1
	if hn == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ds = 1
	hy = m.G1
	if hy == ds {
		g = c
		h = e
		i = aH
		j = bQ
		k = d
		l = r
		n = G
		o = v
		p = H
		q = ds
		goto a
	}
	W = dr
	goto R
bj:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 16
	g6 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	g8 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	bS = g7
	aJ = g8
	dl = ha
	dm = g9
	goto bk
bs:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = 0
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bS
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bU
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 16
	dr = 0
	goto k
bl:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	dn = hh
	goto bm
bn:
	hj = m.G0
	bT = hj - 16
	m.G0 = bT
	bU = bT + 12
	aK = bT
	goto bo
bp:
	m.StepsLeft = b - 1
	hl = Fn4753(m, bS, aJ, bU)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		goto bs
	}
	dp = hl
	goto bq
br:
	ho = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	m.G0 = aK + 16
	if dp != 0 {
		goto bt
	}
	dq = 2
bu:
	dr = dq
	goto k
bt:
	dq = ho
	goto bu
S:
	dt = base.B2i32(W == 2)
	if W == 2 {
		bW = W
		bX = dt
		Y = G
		E = H
		goto g
	}
	du = dt
	goto T
V:
	m.StepsLeft = b - 1
	dw = Fn3081(m, X, 0)
	a = m.M
	b = m.StepsLeft
	bV = 2
	m.StepsLeft = b - 1
	dx = Fn3081(m, X, bV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aM = Fn3081(m, X, 1)
	a = m.M
	b = m.StepsLeft
	dy = base.B2i32(aM != bV)
	if aM != bV {
		N = aM
		bc = dw
		ch = r
		u = dy
		ci = v
		s = dx
		goto h
	}
	dz = aM
	dA = dw
	dB = dy
	dC = dx
	goto W
X:
	if e == 0 {
		goto l
	}
	if e&3 != 0 {
		goto l
	}
	Z = e + 4
d:
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aN == 0 {
		goto bv
	}
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if hC&8220 != 0 {
		goto bw
	}
	dF = aN
bx:
	bZ = dF
by:
	B = bZ
	aO = base.B2i32(r == bZ)
	goto Y
l:
	switch e {
	case 0:
		Z = 18723844
		goto d
	default:
	case 2:
		goto bz
	case 6:
		goto bA
	}
	if e&1 != 0 {
		goto bB
	}
	dD = 18725340
bC:
	Z = dD
	goto d
bA:
	Z = 18723840
	goto d
bz:
	Z = 18723836
	goto d
bB:
	dD = 18723772
	goto bC
bv:
	bZ = 0
	goto by
bw:
	dE = aN
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(dE+20)))
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	if hD&8220 != 0 {
		dE = bY
		goto bD
	}
	dF = bY
	goto bx
Z:
	if aO != 0 {
		a1 = B
		a2 = aO
		C = Y
		F = E
		goto e
	}
	hF = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aP = hF
	goto aa
ab:
	b0 = 0
	hH = m.G1
	if hH == 2 {
		goto bE
	}
	b1 = aP
	aR = B
	dG = b0
	dH = b0
bF:
	hQ = m.G1
	if hQ == 2 {
		goto bG
	}
	dI = b0
bH:
	hX = m.G1
	if hX == 0 {
		goto bI
	}
	b3 = dG
	aS = dH
bJ:
	hZ = m.G1
	dJ = 0
	if base.B2i32(hZ == dJ)|base.B2i32(dI == dJ) != 0 {
		goto bK
	}
	dK = aR
bL:
	h2 = m.G1
	if h2 == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	id = m.G1
	if id == 1 {
		g = c
		h = e
		i = B
		j = aP
		k = d
		l = r
		n = Y
		o = v
		p = E
		q = 2
		goto a
	}
	aU = dM
	goto ac
bE:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 16
	hL = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	hN = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	b1 = hM
	aR = hN
	dG = hP
	dH = hO
	goto bF
bN:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = 0
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = b1
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = b3
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 16
	dM = 0
	goto m
bG:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	dI = hW
	goto bH
bI:
	hY = m.G0
	b2 = hY - 16
	m.G0 = b2
	b3 = b2 + 12
	aS = b2
	goto bJ
bK:
	m.StepsLeft = b - 1
	h0 = Fn4753(m, b1, aR, b3)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		goto bN
	}
	dK = h0
	goto bL
bM:
	h3 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	m.G0 = aS + 16
	if dK != 0 {
		goto bO
	}
	dL = 2
bP:
	dM = dL
	goto m
bO:
	dL = h3
	goto bP
ad:
	aV = aP
	goto ae
af:
	if aV != 0 {
		dX = B
		dY = aV
		L = aU
		goto al
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+100))
	dN = base.B2i32(aW&-3 == 0)
	if aW&-3 == 0 {
		a1 = B
		a2 = aW
		C = dN
		F = E
		goto e
	}
	aa = aW
	b4 = dN
	goto ag
ah:
	b5 = 0
	ii = m.G1
	if ii == 2 {
		goto bQ
	}
	b6 = aa
	aY = B
	dO = b5
	dP = b5
bR:
	ir = m.G1
	if ir == 2 {
		goto bS
	}
	dQ = b5
bT:
	iy = m.G1
	if iy == 0 {
		goto bU
	}
	b8 = dO
	aZ = dP
bV:
	iA = m.G1
	dR = 0
	if base.B2i32(iA == dR)|base.B2i32(dQ == dR) != 0 {
		goto bW
	}
	dS = aY
bX:
	iD = m.G1
	if iD == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	iO = m.G1
	if iO == 1 {
		g = c
		h = e
		i = B
		j = aa
		k = d
		l = r
		n = b4
		o = v
		p = E
		q = 3
		goto a
	}
	ab = dU
	goto ai
bQ:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 16
	im = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(aX)))
	io = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	b6 = in
	aY = io
	dO = iq
	dP = ip
	goto bR
bZ:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = 0
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = b6
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = b8
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 16
	dU = 0
	goto n
bS:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 4
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	dQ = ix
	goto bT
bU:
	iz = m.G0
	b7 = iz - 16
	m.G0 = b7
	b8 = b7 + 12
	aZ = b7
	goto bV
bW:
	m.StepsLeft = b - 1
	iB = Fn4753(m, b6, aY, b8)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		goto bZ
	}
	dS = iB
	goto bX
bY:
	iE = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	m.G0 = aZ + 16
	if dS != 0 {
		goto b0
	}
	dT = 2
b1:
	dU = dT
	goto n
b0:
	dT = iE
	goto b1
aj:
	dV = base.B2i32(ab == 2)
	if ab == 2 {
		a1 = dV
		a2 = aa
		C = ab
		F = E
		goto e
	}
	dW = dV
	goto ak
am:
	m.StepsLeft = b - 1
	dZ = Fn3081(m, L, 0)
	a = m.M
	b = m.StepsLeft
	d0 = 2
	m.StepsLeft = b - 1
	d1 = Fn3081(m, L, d0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b9 = Fn3081(m, L, 1)
	a = m.M
	b = m.StepsLeft
	if b9 != d0 {
		N = b9
		bc = dZ
		ch = r
		u = L
		ci = v
		s = d1
		goto h
	}
	d2 = b9
	d3 = dZ
	d4 = d1
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 2
	iS = *(*int32)(unsafe.Add(a, uint32(c)+96))
	a3 = iS
	ac = d + 24
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4728(m, a3, 978, ac)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		g = c
		h = e
		i = a3
		j = ac
		k = d
		l = r
		n = C
		o = v
		p = F
		q = 4
		goto a
	}
	goto ar
as:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ca == 2 {
		al = c
		am = e
		an = ca
		ao = ac
		ap = r
		aq = C
		S = v
		ar = F
		goto b
	}
	iW = *(*int32)(unsafe.Add(a, uint32(c)+96))
	a4 = ca
	a5 = iW
	goto at
au:
	cb = 0
	iY = m.G1
	if iY == 2 {
		goto b2
	}
	cc = a5
	a7 = a4
	d5 = cb
	d6 = cb
b3:
	i7 = m.G1
	if i7 == 2 {
		goto b4
	}
	d7 = cb
b5:
	je = m.G1
	if je == 0 {
		goto b6
	}
	ce = d5
	a8 = d6
b7:
	jg = m.G1
	d8 = 0
	if base.B2i32(jg == d8)|base.B2i32(d7 == d8) != 0 {
		goto b8
	}
	d9 = a7
b9:
	jj = m.G1
	if jj == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ju = m.G1
	if ju == 1 {
		g = c
		h = e
		i = a4
		j = a5
		k = d
		l = r
		n = C
		o = v
		p = F
		q = 5
		goto a
	}
	I = eb
	goto av
b2:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 16
	i2 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	i4 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	i6 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	cc = i3
	a7 = i4
	d5 = i6
	d6 = i5
	goto b3
cb:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = 0
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = cc
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = ce
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 16
	eb = 0
	goto o
b4:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 4
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	d7 = jd
	goto b5
b6:
	jf = m.G0
	cd = jf - 16
	m.G0 = cd
	ce = cd + 12
	a8 = cd
	goto b7
b8:
	m.StepsLeft = b - 1
	jh = Fn4753(m, cc, a7, ce)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		goto cb
	}
	d9 = jh
	goto b9
ca:
	jk = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	m.G0 = a8 + 16
	if d9 != 0 {
		goto cc
	}
	ea = 2
cd:
	eb = ea
	goto o
cc:
	ea = jk
	goto cd
aw:
	jw = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ba = jw
	goto ax
ay:
	m.StepsLeft = b - 1
	jy = Fn4769(m, ba, r, I)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		g = c
		h = e
		i = I
		j = ba
		k = d
		l = r
		n = C
		o = v
		p = F
		q = 6
		goto a
	}
	ec = jy
	goto az
aA:
	cf = 0
	m.StepsLeft = b - 1
	ed = Fn3081(m, I, cf)
	a = m.M
	b = m.StepsLeft
	cg = 2
	m.StepsLeft = b - 1
	ee = Fn3081(m, I, cg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bb = Fn3081(m, I, 1)
	a = m.M
	b = m.StepsLeft
	ef = base.B2i32(bb == cg)
	if bb == cg {
		al = c
		am = e
		an = bb
		ao = ed
		ap = ef
		aq = C
		S = cf
		ar = ee
		goto b
	}
	eg = bb
	eh = ed
	ei = ef
	ej = cf
	ek = ee
	goto aB
aC:
	el = 1
	ad = base.B2i32(s&2 == 0)
	t = bc >> (uint(el) % 32)
	x = el
	goto aD
aE:
	em = jC
	goto aF
aG:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(f == 7) != 0 {
		goto ce
	}
	y = ad
cf:
	kW = m.G1
	if kW == 0 {
		goto cg
	}
	bp = e
	z = N
ch:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(f == 8) != 0 {
		goto ci
	}
	eT = bp
cj:
	k1 = m.G1
	if k1 == 0 {
		goto ck
	}
	cC = eT
cl:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(f == 9) != 0 {
		goto cm
	}
	cD = cC
cn:
	k5 = m.G1
	if k5 == 0 {
		goto co
	}
	bq = cD
cp:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(f == 10) != 0 {
		goto cq
	}
	cG = bq
cr:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(f == 11) != 0 {
		goto cs
	}
ct:
	mg = m.G1
	if mg == 0 {
		goto cu
	}
	aj = cG
cv:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(f == 12) != 0 {
		goto cw
	}
cx:
	mk = m.G1
	if mk == 0 {
		goto cy
	}
	fl = aj
	R = z
	ak = y
	goto aH
ce:
	jE = m.G1
	if jE == 2 {
		goto cz
	}
	O = c
	en = w
	cj = w
	eo = w
cA:
	jN = m.G1
	if jN == 2 {
		goto cB
	}
	ck = w
cC:
	jU = m.G1
	if jU == 0 {
		goto cD
	}
	bg = en
	cn = cj
	bh = eo
cE:
	jY = m.G1
	ew = 0
	if base.B2i32(jY == ew)|base.B2i32(ck == ew) != 0 {
		goto cF
	}
	P = cn
cG:
	j1 = m.G1
	if j1 == 0 {
		goto cH
	}
	bk = O
	eA = bg
cI:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(ck == 1) != 0 {
		goto cJ
	}
	eO = bk
cK:
	kL = m.G1
	if kL == 0 {
		cA = eO
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	kV = m.G1
	if kV == 1 {
		g = c
		h = e
		i = N
		j = ad
		k = d
		l = t
		n = u
		o = x
		p = s
		q = 7
		goto a
	}
	y = cA
	goto cf
cz:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 16
	jI = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(jI)))
	jJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	jK = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	jM = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	O = jJ
	en = jK
	cj = jM
	eo = jL
	goto cA
p:
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = eS
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + 4
	kR = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = eP
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = eQ
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = eR
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = bh
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 16
	cA = 0
	goto f
cB:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	ck = jT
	goto cC
cD:
	cl = *(*int32)(unsafe.Add(a, uint32(O)+32))
	be = O + 8
	if cl == be {
		goto cL
	}
	ep = 0
	cm = cl
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	eq = base.B2i32(jV != 0) + ep
	bf = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	jW = base.B2i32(be != bf)
	if be != bf {
		ep = eq
		cm = bf
		goto cM
	}
	er = eq
	es = bf
	et = jW
cN:
	jX = *(*int32)(unsafe.Add(a, uint32(es)+16))
	eu = 0
	ev = er + base.B2i32(jX != eu)
	if ev == eu {
		cA = 2
		goto f
	}
	bg = ev<<2 + 4
	cn = et
	bh = be
	goto cE
cL:
	er = 0
	es = cl
	et = cj
	goto cN
cF:
	m.StepsLeft = b - 1
	jZ = Fn4586(m, bg)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		eP = O
		eQ = bg
		eR = cn
		eS = 0
		goto p
	}
	P = jZ
	goto cG
cH:
	co = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if co == bh {
		goto cO
	}
	bi = 0
	cp = co
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	if ex != 0 {
		goto cQ
	}
	cq = bi
cR:
	cr = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if bh != cr {
		bi = cq
		cp = cr
		goto cP
	}
	bj = cq
	ey = cr
cS:
	cs = *(*int32)(unsafe.Add(a, uint32(ey)+16))
	if cs != 0 {
		goto cT
	}
	ez = bj
cU:
	*(*int32)(unsafe.Add(a, uint32(P))) = ez
	j2 = *(*int32)(unsafe.Add(a, _consts[33]))
	bk = j2
	eA = cs
	goto cI
cO:
	bj = 0
	ey = co
	goto cS
cQ:
	*(*int32)(unsafe.Add(a, uint32(P+4+bi<<2))) = ex
	cq = bi + 1
	goto cR
cT:
	*(*int32)(unsafe.Add(a, uint32(P+bj<<2)+4)) = cs
	ez = bj + 1
	goto cU
cJ:
	bl = 0
	j4 = m.G1
	if j4 == 2 {
		goto cV
	}
	ct = bk
	cu = P
	af = 17923444
	eB = bl
	eC = bl
cW:
	ke = m.G1
	if ke == 2 {
		goto cX
	}
	cv = bl
cY:
	kl = m.G1
	if kl == 0 {
		goto cZ
	}
	cx = eB
	eE = bl
	bm = eC
c0:
	ko = m.G1
	if ko == 0 {
		goto c1
	}
	bn = ct
c2:
	kq = m.G1
	eF = 0
	if base.B2i32(kq == eF)|base.B2i32(cv == eF) != 0 {
		goto c3
	}
c4:
	ks = m.G1
	if ks == 0 {
		goto c5
	}
	cy = bn
c6:
	kt = m.G1
	if kt == 0 {
		goto c7
	}
	cz = bm
c8:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(cv == 1) != 0 {
		goto c9
	}
	eI = af
da:
	kA = m.G1
	if kA == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eN = 1
	kK = m.G1
	if kK == eN {
		eP = bk
		eQ = eA
		eR = P
		eS = eN
		goto p
	}
	eO = eM
	goto cK
cV:
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 - 20
	j8 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(j8)))
	j9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	ka = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	kc = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	kd = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ct = j9
	cu = ka
	af = kb
	eB = kd
	eC = kc
	goto cW
r:
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = eL
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 4
	kG = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = eJ
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = eK
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = cx
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ + 20
	eM = 0
	goto q
cX:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 4
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	cv = kk
	goto cY
cZ:
	km = m.G0
	cw = km - 16
	m.G0 = cw
	eD = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = eD
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(af+60))))
	cx = cw
	eE = base.B2i32(kn&2 == 0)
	bm = eD
	goto c0
c1:
	if eE != 0 {
		cy = ct
		goto c6
	}
	kp = *(*int32)(unsafe.Add(a, _consts[34]))
	bn = kp
	goto c2
c3:
	eG = 0
	m.StepsLeft = b - 1
	Fn3987(m, bn, 16909822, eG)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		eJ = bn
		eK = bm
		eL = eG
		goto r
	}
	goto c4
c5:
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	ku = *(*int32)(unsafe.Add(a, uint32(bm+28)))
	kv = *(*int32)(unsafe.Add(a, uint32(ku+12)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv+328)))
	cz = kw
	goto c8
c9:
	m.StepsLeft = b - 1
	ky = Fn4465(m, cz, cy, 0, cu, af, 24)
	a = m.M
	b = m.StepsLeft
	eH = 1
	kz = m.G1
	if kz == eH {
		eJ = cy
		eK = cz
		eL = eH
		goto r
	}
	eI = ky
	goto da
db:
	m.G0 = cx + 16
	eM = eI
	goto q
cg:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = y
	base.MemoryCopy(m, d+24, c, int32(80))
	base.MemoryFill(m, c, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 32768
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 1099512152064
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 8
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	kX = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = kX
	bp = d + 8
	z = d + 20
	goto ch
ci:
	m.StepsLeft = b - 1
	kZ = Fn4142(m, 979, bp, z)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		g = c
		h = bp
		i = z
		j = y
		k = d
		l = t
		n = u
		o = x
		p = s
		q = 8
		goto a
	}
	eT = kZ
	goto cj
ck:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cB != 0 {
		as = c
		cR = cB
		cS = z
		cT = y
		at = d
		cU = t
		cV = u
		cW = x
		cX = s
		goto aV
	}
	cC = cB
	goto cl
cm:
	m.StepsLeft = b - 1
	k3 = Fn1423(m, c)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		g = c
		h = cC
		i = z
		j = y
		k = d
		l = t
		n = u
		o = x
		p = s
		q = 9
		goto a
	}
	cD = k3
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cD
	bq = d + 4
	goto cp
cq:
	cE = 0
	k7 = m.G1
	if k7 == 2 {
		goto dc
	}
	br = bq
	eV = cE
dd:
	le = m.G1
	if le == 2 {
		goto de
	}
	eW = cE
df:
	ll = m.G1
	if ll == 0 {
		goto dg
	}
	J = eV
	eY = cE
dh:
	lm = m.G1
	if lm == 0 {
		goto di
	}
dj:
	lo = m.G1
	eZ = 0
	if base.B2i32(lo == eZ)|base.B2i32(eW == eZ) != 0 {
		goto dk
	}
	cF = J
dl:
	lr = m.G1
	if lr == 0 {
		goto dm
	}
dn:
	e0 = cF
do:
	ls = m.G1
	if ls == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	lC = m.G1
	if lC == 1 {
		g = c
		h = bq
		i = z
		j = y
		k = d
		l = t
		n = u
		o = x
		p = s
		q = 10
		goto a
	}
	cG = e2
	goto cr
dc:
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la - 8
	lb = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(lb)))
	lc = *(*int32)(unsafe.Add(a, uint32(eU)))
	ld = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	br = lc
	eV = ld
	goto dd
dq:
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = 0
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 4
	ly = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = br
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = J
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 8
	e2 = 0
	goto s
de:
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh - 4
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	eW = lk
	goto df
dg:
	eX = *(*int32)(unsafe.Add(a, uint32(br)))
	J = eX
	eY = base.B2i32(eX == 0)
	goto dh
di:
	if eY != 0 {
		goto t
	}
	if J&3 != 0 {
		goto t
	}
	ln = *(*int32)(unsafe.Add(a, uint32(J)))
	if ln&31 == 5 {
		e0 = J
		goto do
	}
t:
	goto dj
dk:
	m.StepsLeft = b - 1
	lp = Fn6088(m, J, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		goto dq
	}
	cF = lp
	goto dl
dm:
	*(*int32)(unsafe.Add(a, uint32(br))) = cF
	goto dn
dp:
	e2 = e0
	goto s
cs:
	bs = 0
	lE = m.G1
	if lE == 2 {
		goto dr
	}
	ah = c
	e3 = bs
	e4 = bs
	e5 = bs
ds:
	lN = m.G1
	if lN == 2 {
		goto dt
	}
	cH = bs
du:
	lU = m.G1
	if lU == 0 {
		goto dv
	}
	cI = e3
	bu = e4
	bv = e5
dw:
	lV = m.G1
	if bu != 0 {
		goto dx
	}
	e8 = 1
dy:
	if e8 != 0 {
		goto dz
	}
	cJ = cI
	fd = bu
dA:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(cH == 1) != 0 {
		goto dB
	}
dC:
	l5 = m.G1
	if l5 == 0 {
		goto dD
	}
u:
	mf = m.G1
	if mf == 1 {
		g = c
		h = cG
		i = z
		j = y
		k = d
		l = t
		n = u
		o = x
		p = s
		q = 11
		goto a
	}
	goto ct
dr:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 16
	lI = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(lI)))
	lJ = *(*int32)(unsafe.Add(a, uint32(bt)))
	lK = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	lL = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	lM = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ah = lJ
	e3 = lK
	e4 = lL
	e5 = lM
	goto ds
v:
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = fj
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 4
	mb = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ah
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = fh
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = fi
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = bv
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 16
	goto u
dt:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 4
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	cH = lT
	goto du
dv:
	e6 = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	e7 = ah + 8
	cI = e6
	bu = base.B2i32(e6 == e7)
	bv = e7
	goto dw
dx:
	e8 = lV
	goto dy
dz:
	bw = cI
	e9 = bu
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lW = m.G1
	if lW == 0 {
		goto dF
	}
	Q = bw
	ai = e9
dG:
	lY = m.G1
	fa = 0
	if base.B2i32(lY == fa)|base.B2i32(cH == fa) != 0 {
		goto dH
	}
dI:
	l2 = m.G1
	if l2 == 0 {
		goto dJ
	}
	fc = ai
dK:
	cJ = Q
	fd = fc
	goto dA
dF:
	lX = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	Q = lX
	ai = bw
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn1410(m, ai)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		fh = Q
		fi = ai
		fj = 0
		goto v
	}
	goto dI
dJ:
	m.StepsLeft = b - 1
	Fn4535(m, ai)
	a = m.M
	b = m.StepsLeft
	fb = base.B2i32(Q != bv)
	if Q != bv {
		bw = Q
		e9 = fb
		goto dE
	}
	fc = fb
	goto dK
dB:
	m.StepsLeft = b - 1
	Fn1410(m, cJ)
	a = m.M
	b = m.StepsLeft
	fe = 1
	l4 = m.G1
	if l4 == fe {
		fh = cJ
		fi = fd
		fj = fe
		goto v
	}
	goto dC
dD:
	ff = *(*int32)(unsafe.Add(a, uint32(ah)+36))
	if ff != 0 {
		goto dL
	}
dM:
	goto u
dL:
	cK = ff
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	m.StepsLeft = b - 1
	Fn4535(m, cK)
	a = m.M
	b = m.StepsLeft
	if fg != 0 {
		cK = fg
		goto dN
	}
	goto dM
cu:
	base.MemoryCopy(m, c, d+24, int32(80))
	mh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = mh
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn1460(m, c, t, aj)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == 1 {
		g = c
		h = aj
		i = z
		j = y
		k = d
		l = t
		n = u
		o = x
		p = s
		q = 12
		goto a
	}
	goto cx
cy:
	fk = d + 104
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = fk
	ml = *(*int32)(unsafe.Add(a, uint32(fk)))
	al = ml
	am = aj
	an = z
	ao = y
	ap = t
	aq = u
	S = 1
	ar = s
	goto b
aI:
	by = fl
	goto aJ
aK:
	fm = 2
	mo = m.G1
	if mo == fm {
		goto dO
	}
	bA = R
	cL = 1
	cM = by
	cN = fm
dP:
	mx = m.G1
	my = m.G1
	if my == 2 {
		goto dQ
	}
	fn = 0
dR:
	if base.B2i32(mx == 0)|base.B2i32(fn == 0) != 0 {
		goto dS
	}
	fp = bA
dT:
	mH = m.G1
	if mH == 0 {
		goto dU
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	mR = m.G1
	if mR == 1 {
		g = c
		h = by
		i = R
		j = ak
		k = d
		l = t
		n = u
		o = x
		p = s
		q = 13
		goto a
	}
	cO = fq
	goto aL
dO:
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr - 16
	ms = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(ms)))
	mt = *(*int32)(unsafe.Add(a, uint32(bz)))
	mu = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	mv = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	mw = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bA = mt
	cL = mu
	cM = mv
	cN = mw
	goto dP
dV:
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = fo
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 4
	mN = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = cN
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ + 16
	fq = 0
	goto w
dQ:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 4
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	fn = mE
	goto dR
dS:
	fo = 0
	m.StepsLeft = b - 1
	mF = Fn6415(m, bA, cL, cM, cN, fo)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		goto dV
	}
	fp = mF
	goto dT
dU:
	fq = fp
	goto w
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cO
	bC = d + 24
	goto aN
aO:
	cP = 0
	mU = m.G1
	if mU == 2 {
		goto dW
	}
	bD = bC
	fs = cP
dX:
	m1 = m.G1
	if m1 == 2 {
		goto dY
	}
	ft = cP
dZ:
	m8 = m.G1
	if m8 == 0 {
		goto d0
	}
	K = fs
	fv = cP
d1:
	m9 = m.G1
	if m9 == 0 {
		goto d2
	}
d3:
	nb = m.G1
	fw = 0
	if base.B2i32(nb == fw)|base.B2i32(ft == fw) != 0 {
		goto d4
	}
	cQ = K
d5:
	ne = m.G1
	if ne == 0 {
		goto d6
	}
d7:
	fx = cQ
d8:
	nf = m.G1
	if nf == 0 {
		goto d9
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	np = m.G1
	if np == 1 {
		g = c
		h = bC
		i = R
		j = ak
		k = d
		l = t
		n = u
		o = x
		p = s
		q = 14
		goto a
	}
	fA = fz
	goto aP
dW:
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX - 8
	mY = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(mY)))
	mZ = *(*int32)(unsafe.Add(a, uint32(fr)))
	m0 = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	bD = mZ
	fs = m0
	goto dX
ea:
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = 0
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 4
	nl = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = bD
	*(*int32)(unsafe.Add(a, uint32(fy)+4)) = K
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no + 8
	fz = 0
	goto x
dY:
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 - 4
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	ft = m7
	goto dZ
d0:
	fu = *(*int32)(unsafe.Add(a, uint32(bD)))
	K = fu
	fv = base.B2i32(fu == 0)
	goto d1
d2:
	if fv != 0 {
		goto y
	}
	if K&3 != 0 {
		goto y
	}
	na = *(*int32)(unsafe.Add(a, uint32(K)))
	if na&31 == 5 {
		fx = K
		goto d8
	}
y:
	goto d3
d4:
	m.StepsLeft = b - 1
	nc = Fn6088(m, K, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		goto ea
	}
	cQ = nc
	goto d5
d6:
	*(*int32)(unsafe.Add(a, uint32(bD))) = cQ
	goto d7
d9:
	fz = fx
	goto x
aQ:
	nr = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bE = nr
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn1460(m, c, t, bE)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == 1 {
		g = c
		h = bE
		i = R
		j = ak
		k = d
		l = t
		n = u
		o = x
		p = s
		q = 15
		goto a
	}
	goto aT
aU:
	m.G0 = d + 112
	m.StepsLeft = b
	return S
aW:
	bF = 0
	nw = m.G1
	if nw == 2 {
		goto eb
	}
	au = as
	fB = bF
	fC = bF
	fD = bF
ec:
	nF = m.G1
	if nF == 2 {
		goto ed
	}
	cY = bF
ee:
	nM = m.G1
	if nM == 0 {
		goto ef
	}
	cZ = fB
	bH = fC
	bI = fD
eg:
	nN = m.G1
	if bH != 0 {
		goto eh
	}
	fG = 1
ei:
	if fG != 0 {
		goto ej
	}
	c0 = cZ
	fL = bH
ek:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(cY == 1) != 0 {
		goto el
	}
em:
	nV = m.G1
	if nV == 0 {
		goto en
	}
z:
	n5 = m.G1
	if n5 == 1 {
		g = as
		h = cR
		i = cS
		j = cT
		k = at
		l = cU
		n = cV
		o = cW
		p = cX
		q = 16
		goto a
	}
	goto aX
eb:
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz - 16
	nA = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(nA)))
	nB = *(*int32)(unsafe.Add(a, uint32(bG)))
	nC = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	nD = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	nE = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	au = nB
	fB = nC
	fC = nD
	fD = nE
	goto ec
A:
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = fR
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 + 4
	n1 = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = au
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = fP
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = fQ
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = bI
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 + 16
	goto z
ed:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 4
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	cY = nL
	goto ee
ef:
	fE = *(*int32)(unsafe.Add(a, uint32(au)+32))
	fF = au + 8
	cZ = fE
	bH = base.B2i32(fE == fF)
	bI = fF
	goto eg
eh:
	fG = nN
	goto ei
ej:
	bJ = cZ
	fH = bH
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nO = m.G1
	if nO == 0 {
		goto ep
	}
	T = bJ
	av = fH
eq:
	nQ = m.G1
	fI = 0
	if base.B2i32(nQ == fI)|base.B2i32(cY == fI) != 0 {
		goto er
	}
es:
	nS = m.G1
	if nS == 0 {
		goto et
	}
	fK = av
eu:
	c0 = T
	fL = fK
	goto ek
ep:
	nP = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	T = nP
	av = bJ
	goto eq
er:
	m.StepsLeft = b - 1
	Fn1410(m, av)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		fP = T
		fQ = av
		fR = 0
		goto A
	}
	goto es
et:
	m.StepsLeft = b - 1
	Fn4535(m, av)
	a = m.M
	b = m.StepsLeft
	fJ = base.B2i32(T != bI)
	if T != bI {
		bJ = T
		fH = fJ
		goto eo
	}
	fK = fJ
	goto eu
el:
	m.StepsLeft = b - 1
	Fn1410(m, c0)
	a = m.M
	b = m.StepsLeft
	fM = 1
	nU = m.G1
	if nU == fM {
		fP = c0
		fQ = fL
		fR = fM
		goto A
	}
	goto em
en:
	fN = *(*int32)(unsafe.Add(a, uint32(au)+36))
	if fN != 0 {
		goto ev
	}
ew:
	goto z
ev:
	c1 = fN
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	m.StepsLeft = b - 1
	Fn4535(m, c1)
	a = m.M
	b = m.StepsLeft
	if fO != 0 {
		c1 = fO
		goto ex
	}
	goto ew
aY:
	base.MemoryCopy(m, as, at+24, int32(80))
	n7 = *(*int32)(unsafe.Add(a, uint32(at)+20))
	c2 = n7
	goto aZ
a0:
	c3 = 0
	n9 = m.G1
	if n9 == 2 {
		goto ey
	}
	aw = c2
	fT = c3
ez:
	og = m.G1
	if og == 2 {
		goto eA
	}
	c4 = c3
eB:
	on = m.G1
	if on == 0 {
		goto eC
	}
	ax = fT
	fV = c3
eD:
	op = m.G1
	if op == 0 {
		goto eE
	}
eF:
	oq = m.G1
	fW = 0
	if base.B2i32(oq == fW)|base.B2i32(c4 == fW) != 0 {
		goto eG
	}
eH:
	os = m.G1
	if os == 0 {
		goto eI
	}
eJ:
	ot = m.G1
	if ot == 0 {
		goto eK
	}
	c5 = ax
eL:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(c4 == 1) != 0 {
		goto eM
	}
eN:
	ox = m.G1
	if ox == 0 {
		goto eO
	}
eP:
	oH = m.G1
	if oH == 1 {
		g = c2
		h = cR
		i = cS
		j = cT
		k = at
		l = cU
		n = cV
		o = cW
		p = cX
		q = 17
		goto a
	}
	goto a1
ey:
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc - 8
	od = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(od)))
	oe = *(*int32)(unsafe.Add(a, uint32(fS)))
	of = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	aw = oe
	fT = of
	goto ez
B:
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = fZ
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC + 4
	oD = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = aw
	*(*int32)(unsafe.Add(a, uint32(f0)+4)) = fY
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG + 8
	goto eP
eA:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 4
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	c4 = om
	goto eB
eC:
	oo = m.G0
	fU = oo - 16
	m.G0 = fU
	ax = fU
	fV = base.B2i32(4294967287 < uint32(aw-9))
	goto eD
eE:
	if fV != 0 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	goto eF
eG:
	m.StepsLeft = b - 1
	Fn4007(m, 16905097, ax)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == 1 {
		fY = ax
		fZ = 0
		goto B
	}
	goto eH
eI:
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	m.StepsLeft = b - 1
	ou = Fn4121(m)
	a = m.M
	b = m.StepsLeft
	c5 = ou
	goto eL
eM:
	m.StepsLeft = b - 1
	Fn4136(m, c5, aw)
	a = m.M
	b = m.StepsLeft
	fX = 1
	ow = m.G1
	if ow == fX {
		fY = c5
		fZ = fX
		goto B
	}
	goto eN
eO:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bT, bU, bV, bW, bX, s, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, c, L, d, a5, B, C, x, t, a6, a7, b8, b9, ca, cb, cc int32
	var cd, ce, e, cf, cg, a8, ch, ci, aH, r, D, cj, a9, ck, cl, cm int32
	var ba, cn, co, ab, cp, aI, ac, cq, cr, ad, ae, af, cs, bb, ct, cu int32
	var ag, cv, bc, aJ, ah, aK, cw, bd, cx, w, ai, cy, E, cz, cA, cB int32
	var be, aL, cC, cD, cE, F, bf, bg, bh, bi, aM, aN, cF, cG, bj, cH int32
	var G, cI, cJ, aj, cK, cL, cM, aO, cN, cO, aP, cP, cQ, H, bk, bl int32
	var bm, bn, bo, ak, al, f, I, cR, cS, bp, bq, br, aQ, bs, cT, am int32
	var aR, cU, cV, cW, bt, cX, g, an, cY, cZ, c0, c1, ao, N, O, c2 int32
	var c3, c4, A, c5, c6, aS, c7, c8, bu, ap, aq, c9, da, db, bv, ar int32
	var as, dc, dd, at, de, df, bw, dg, bx, P, Q, dh, by, h, R, di int32
	var dj, dk, dl, dm, dn, do, bz, dp, dq, bA, dr, bB, ds, au, dt, du int32
	var dv, aT, dw, dx, dy, dz, av, dA, dB, aw, dC, dD, dE, aU, dF, dG int32
	var dH, dI, dJ, bC, bD, bE, dK, dL, ax, dM, dN, aV, aW, dO, dP, dQ int32
	var bF, bG, S, T, U, V, W, dR, dS, bH, aX, ay, u, az, aA, dT int32
	var dU, dV, dW, dX, dY, dZ, bI, d0, d1, aY, d2, d3, aB, d4, d5, d6 int32
	var X, d7, d8, d9, ea, aC, eb, ec, aD, ed, ee, ef, aZ, eg, eh, ei int32
	var ej, ek, bJ, bK, bL, a0, el, em, a1, en, eo, a2, ep, bM, bN, eq int32
	var bO, er, i, j, k, l, n, o, p, es, et, eu, ev, ew, ex, v int32
	var ey, ez, eA int32
	var eB, a3, J, Y, K, y, a4, bP, bQ, bR, aE, Z, aF, eC, eD, bS int64
	var aa, eE, aG, eF, q int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cB, cD, cP, dl, dn, dp, dx, dG, dI, dW, dY, d0, d8, eh, ej
	z = 0
	bT = m.G1
	if bT == 2 {
		goto h
	}
	c = l0
	L = l1
	d = l2
	a5 = z
	B = z
	C = z
	x = z
	t = z
	a6 = z
	a7 = z
	a3 = 0
i:
	b8 = m.G1
	if b8 == 2 {
		goto j
	}
	e = z
k:
	cf = m.G1
	if cf == 0 {
		goto l
	}
	aH = a5
	r = a6
	D = a7
m:
	cj = m.G1
	if cj == 0 {
		goto n
	}
	ab = aH
	Y = a3
o:
	cp = m.G1
	if cp == 0 {
		goto p
	}
	ad = ab
	ae = B
	af = C
q:
	cs = m.G1
	bb = 0
	if base.B2i32(cs == bb)|base.B2i32(e == bb) != 0 {
		goto r
	}
	ag = ad
s:
	cv = m.G1
	if ag != 0 {
		goto t
	}
	bc = 1
u:
	if bc == 0 {
		bN = ag
		goto v
	}
	aJ = ag
	ah = ae
	aK = af
d:
	cw = m.G1
	if cw == 0 {
		goto w
	}
	w = aJ
	ai = aK
x:
	cy = m.G1
	if cy == 0 {
		goto y
	}
	aM = ah
	aN = ai
	K = Y
z:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	G = aN
B:
	cI = m.G1
	if cI == 0 {
		goto C
	}
	aj = aM
D:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	aO = aj
F:
	cN = m.G1
	if cN == 0 {
		goto G
	}
	bm = w
	bn = aO
	bo = x
H:
	ak = bm
	al = bn
	f = G
	I = bo
	y = K
c:
	cR = m.G1
	if cR == 0 {
		goto I
	}
	am = ak
	aR = al
J:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	cW = m.G1
	if cW == 0 {
		goto M
	}
	g = am
	an = aR
N:
	cY = m.G1
	if cY == 0 {
		goto O
	}
	ao = an
	N = I
	O = t
P:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 4) != 0 {
		goto Q
	}
	A = ao
R:
	c5 = m.G1
	if c5 == 0 {
		goto S
	}
	ap = N
	aq = O
	aE = y
T:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
V:
	db = m.G1
	if db == 0 {
		goto W
	}
	ar = ap
	as = aq
X:
	dc = m.G1
	if dc == 0 {
		goto Y
	}
	at = as
Z:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
ab:
	bw = at
ac:
	dg = m.G1
	if dg == 0 {
		goto ad
	}
ae:
	bx = A
	P = ar
	Q = bw
	Z = aE
af:
	dh = m.G1
	if dh == 0 {
		goto ag
	}
	h = g
	R = bx
ah:
	di = m.G1
	if di == 0 {
		goto ai
	}
	au = R
aj:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 7) != 0 {
		goto ak
	}
	aT = au
al:
	dw = m.G1
	if dw == 0 {
		goto am
	}
	av = aT
an:
	dA = m.G1
	if dA == 0 {
		goto ao
	}
	aw = av
ap:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(e == 8) != 0 {
		goto aq
	}
	aU = aw
ar:
	dF = m.G1
	if dF == 0 {
		goto as
	}
	bD = aU
at:
	bE = bD
au:
	dK = m.G1
	if dK == 0 {
		goto av
	}
	ax = bE
aw:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 9) != 0 {
		goto ax
	}
ay:
	aV = h
	aW = ax
e:
	dO = m.G1
	if dO == 0 {
		goto az
	}
	bG = aV
	bS = Z
aA:
	S = bG
	T = aW
	U = f
	V = P
	W = Q
	aa = bS
b:
	dR = m.G1
	if dR == 0 {
		goto aB
	}
	aX = S
	ay = T
	u = U
	az = V
	aA = W
	aG = aa
aC:
	dT = m.G1
	if dT == 0 {
		goto aD
	}
	aB = d
aE:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(e == 10) != 0 {
		goto aF
	}
	X = aX
aG:
	d7 = m.G1
	if d7 == 0 {
		goto aH
	}
	aC = aB
aI:
	eb = m.G1
	if eb == 0 {
		goto aJ
	}
	aD = aC
aK:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(e == 11) != 0 {
		goto aL
	}
	aZ = X
aM:
	eg = m.G1
	if eg == 0 {
		goto aN
	}
	bK = aD
aO:
	bL = bK
	a0 = aZ
aP:
	el = m.G1
	if el == 0 {
		goto aQ
	}
	a1 = bL
aR:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 12) != 0 {
		goto aS
	}
aT:
	a2 = a0
f:
	ep = m.G1
	if ep != 0 {
		goto aU
	}
	bM = 7
aV:
	bN = bM
v:
	eq = m.G1
	if eq == 0 {
		goto aW
	}
aX:
	bO = bN
aY:
	er = m.G1
	if er == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 48
	bX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+32))
	eB = *(*int64)(unsafe.Add(a, uint32(s)+36))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+44))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = bY
	L = b7
	d = bZ
	a5 = b0
	B = b1
	C = b2
	x = b3
	t = b4
	a6 = b5
	a7 = b6
	a3 = eB
	goto i
a:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = p
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(v)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = D
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 48
	m.StepsLeft = b
	return 0
j:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	e = ce
	goto k
l:
	cg = m.G0
	a8 = cg - 16
	m.G0 = a8
	ch = *(*int32)(unsafe.Add(a, uint32(L)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	aH = base.B2i32(ci == 0)
	r = ch
	D = a8
	goto m
n:
	if aH == 0 {
		goto a0
	}
a1:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+228))
	J = *(*int64)(unsafe.Add(a, uint32(ck)+16))
	cl = base.B2i32(J != 0)
	if J != 0 {
		S = cl
		T = B
		U = C
		V = x
		W = t
		aa = J
		goto b
	}
	cm = base.B2i32(r == 0)
	if r == 0 {
		S = cm
		T = B
		U = C
		V = x
		W = t
		aa = J
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+168))
	cn = base.B2i32(r == ba)
	if r == ba {
		S = cn
		T = B
		U = C
		V = x
		W = t
		aa = J
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 0
	co = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	ab = base.B2i32(co == 0)
	Y = J
	goto o
a0:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if a9 != 0 {
		S = a9
		T = B
		U = C
		V = x
		W = t
		aa = a3
		goto b
	}
	goto a1
p:
	if ab != 0 {
		aJ = ab
		ah = B
		aK = C
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ac = *(*int32)(unsafe.Add(a, uint32(aI)))
	cq = base.B2i32(ac == 0)
	if ac == 0 {
		aJ = aI
		ah = cq
		aK = ac
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	ad = aI
	ae = D + 8
	af = cr
	goto q
r:
	m.StepsLeft = b - 1
	ct = m.T0[af].(func(*base.Module, int32, int32) int32)(m, ad, ae)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		i = d
		j = ad
		k = ae
		l = af
		n = x
		o = t
		q = Y
		p = 0
		goto a
	}
	ag = ct
	goto s
t:
	bc = cv
	goto u
w:
	bd = r + 8
	cx = *(*int32)(unsafe.Add(a, _consts[40]))
	w = bd
	ai = base.B2i32(cx < bd)
	goto x
y:
	if ai != 0 {
		bh = ah
		bi = ai
		goto g
	}
	E = *(*int32)(unsafe.Add(a, _consts[41]))
	cz = base.B2i32(E == 0)
	if E == 0 {
		bh = cz
		bi = E
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, _consts[41])) = cA
	cB = 18698460
	be = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = be - 1
	aL = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[44])) = base.B2i32(be <= aL)
	cC = *(*int32)(unsafe.Add(a, _consts[45]))
	if uint32(cC) < uint32(w) {
		goto a2
	}
a3:
	cD = 18698092
	cE = *(*int32)(unsafe.Add(a, _consts[46]))
	F = cE + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = F
	bf = *(*int32)(unsafe.Add(a, _consts[47]))
	bg = base.B2i32(uint32(F) <= uint32(bf))
	if uint32(F) <= uint32(bf) {
		ak = F
		al = bg
		f = E
		I = aL
		y = Y
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = F
	ak = F
	al = bg
	f = E
	I = aL
	y = Y
	goto c
g:
	aM = bh
	aN = bi
	K = base.I64_extend_i32_s(w)
	goto z
a2:
	*(*int32)(unsafe.Add(a, _consts[45])) = w
	goto a3
A:
	m.StepsLeft = b - 1
	cG = Fn1663(m, K)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cH = m.G1
	if cH == bj {
		i = d
		j = w
		k = aM
		l = aN
		n = x
		o = t
		q = K
		p = bj
		goto a
	}
	G = cG
	goto B
C:
	if G == 0 {
		a2 = w
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[36]))
	aj = cJ
	goto D
E:
	m.StepsLeft = b - 1
	cL = m.T0[aj].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		i = d
		j = w
		k = aj
		l = G
		n = x
		o = t
		q = K
		p = 2
		goto a
	}
	aO = cL
	goto F
G:
	cO = *(*int32)(unsafe.Add(a, _consts[45]))
	aP = base.B2i32(uint32(w) <= uint32(cO))
	if aP == 0 {
		goto a4
	}
a5:
	cP = 18698096
	cQ = *(*int32)(unsafe.Add(a, _consts[37]))
	H = aO + cQ
	*(*int32)(unsafe.Add(a, _consts[37])) = H
	bk = *(*int32)(unsafe.Add(a, _consts[48]))
	bl = base.B2i32(uint32(H) <= uint32(bk))
	if uint32(H) <= uint32(bk) {
		ak = H
		al = bl
		f = G
		I = aP
		y = K
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = H
	bm = H
	bn = bl
	bo = aP
	goto H
a4:
	*(*int32)(unsafe.Add(a, _consts[45])) = w
	goto a5
I:
	*(*int64)(unsafe.Add(a, uint32(f+r))) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cS + 1
	bp = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bq = 0
	br = base.B2i32(bp == bq)
	if br == bq {
		goto a6
	}
a7:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+228))
	am = cT
	aR = br
	goto J
a6:
	aQ = bp
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = 1
	bs = *(*int32)(unsafe.Add(a, uint32(aQ)+48))
	if bs != 0 {
		aQ = bs
		goto a8
	}
	goto a7
K:
	m.StepsLeft = b - 1
	Fn1910(m, am, 0)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		i = d
		j = am
		k = aR
		l = f
		n = I
		o = t
		q = y
		p = 3
		goto a
	}
	goto L
M:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+228))
	cX = *(*int32)(unsafe.Add(a, uint32(bt)+32))
	g = bt
	an = base.B2i32(cX == 0)
	goto N
O:
	if an != 0 {
		bx = an
		P = I
		Q = t
		Z = y
		goto af
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	c0 = *(*int32)(unsafe.Add(a, _consts[49]))
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	ao = c1 + 48
	N = cZ
	O = c0
	goto P
Q:
	m.StepsLeft = b - 1
	c3 = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, r, ao, N)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		i = d
		j = g
		k = ao
		l = f
		n = N
		o = O
		q = y
		p = 4
		goto a
	}
	A = c3
	goto R
S:
	if A == 0 {
		aX = g
		ay = A
		u = f
		az = N
		aA = O
		aG = y
		goto aC
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[50]))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aS < 0 {
		goto a9
	}
	bR = y
	bu = aS
ba:
	ap = bu
	aq = c6
	aE = bR
	goto T
a9:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	a4 = base.I64_div_s(0-base.I64_extend_i32_s(aS)<<10, base.I64_extend_i32_s(c7+c8))
	bP = 1000000000
	if a4 < bP {
		goto bb
	}
	bQ = bP
bc:
	bR = a4
	bu = base.I32_wrap_i64(bQ)
	goto ba
bb:
	bQ = a4
	goto bc
U:
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32, int32))(m, A, ap)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		i = d
		j = g
		k = A
		l = f
		n = ap
		o = aq
		q = aE
		p = 5
		goto a
	}
	goto V
W:
	bv = *(*int32)(unsafe.Add(a, uint32(g)+52))
	ar = bv
	as = base.B2i32(bv == 0)
	goto X
Y:
	if as != 0 {
		bw = as
		goto ac
	}
	dd = *(*int32)(unsafe.Add(a, _consts[51]))
	at = dd
	goto Z
aa:
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, ar)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		i = d
		j = g
		k = A
		l = f
		n = ar
		o = at
		q = aE
		p = 6
		goto a
	}
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = A
	goto ae
ag:
	by = *(*int32)(unsafe.Add(a, uint32(c)+224))
	h = by
	R = base.B2i32(by == 0)
	goto ah
ai:
	if R != 0 {
		aV = h
		aW = R
		goto e
	}
	dj = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(h) < uint32(dj) {
		goto bd
	}
	dk = *(*int32)(unsafe.Add(a, _consts[52]))
	if !(uint32(dk) <= uint32(h)) {
		dl = 18698456
		dm = *(*int32)(unsafe.Add(a, _consts[41]))
		*(*int32)(unsafe.Add(a, uint32(h))) = dm
		*(*int32)(unsafe.Add(a, _consts[41])) = h
		dn = 18698092
		do = *(*int32)(unsafe.Add(a, _consts[46]))
		bz = 1
		*(*int32)(unsafe.Add(a, _consts[46])) = do - bz
		dp = 18698460
		dq = *(*int32)(unsafe.Add(a, _consts[42]))
		bA = dq + bz
		*(*int32)(unsafe.Add(a, _consts[42])) = bA
		dr = *(*int32)(unsafe.Add(a, _consts[43]))
		bB = base.B2i32(bA < dr)
		*(*int32)(unsafe.Add(a, _consts[44])) = bB
		aV = bB
		aW = R
		goto e
	}
bd:
	ds = *(*int32)(unsafe.Add(a, _consts[36]))
	au = ds
	goto aj
ak:
	m.StepsLeft = b - 1
	du = m.T0[au].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		i = d
		j = h
		k = au
		l = f
		n = P
		o = Q
		q = Z
		p = 7
		goto a
	}
	aT = du
	goto al
am:
	dx = 18698096
	dy = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = dy - aT
	dz = *(*int32)(unsafe.Add(a, _consts[38]))
	av = base.B2i32(dz == 0)
	goto an
ao:
	if av != 0 {
		bE = av
		goto au
	}
	dB = *(*int32)(unsafe.Add(a, _consts[36]))
	aw = dB
	goto ap
aq:
	m.StepsLeft = b - 1
	dD = m.T0[aw].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		i = d
		j = h
		k = aw
		l = f
		n = P
		o = Q
		q = Z
		p = 8
		goto a
	}
	aU = dD
	goto ar
as:
	dG = 18698088
	dH = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = dH - aU
	dI = 18698124
	dJ = *(*int32)(unsafe.Add(a, _consts[54]))
	bC = dJ - 1
	*(*int32)(unsafe.Add(a, _consts[54])) = bC
	bD = bC
	goto at
av:
	dL = *(*int32)(unsafe.Add(a, _consts[39]))
	ax = dL
	goto aw
ax:
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		i = d
		j = h
		k = ax
		l = f
		n = P
		o = Q
		q = Z
		p = 9
		goto a
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = f
	aF = base.I64_extend_i32_u(r)
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = aF
	dP = *(*int32)(unsafe.Add(a, _consts[55]))
	dQ = base.I32_div_u_s(dP, r)
	bF = dQ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = bF
	eC = *(*int64)(unsafe.Add(a, uint32(D)+8))
	eD = base.I64_div_s(eC+aF-1, aF)
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(eD)
	bG = bF
	bS = aF
	goto aA
aB:
	eE = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*uint32)(unsafe.Add(a, uint32(L))) = uint32(eE)
	if d < 0 {
		goto be
	}
	bH = d
bf:
	*(*uint16)(unsafe.Add(a, uint32(c)+150)) = uint16(bH)
	bO = 0
	goto aY
be:
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+150)))
	bH = dS
	goto bf
aD:
	dU = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(u) < uint32(dU) {
		goto bg
	}
	dV = *(*int32)(unsafe.Add(a, _consts[52]))
	if !(uint32(dV) <= uint32(u)) {
		dW = 18698456
		dX = *(*int32)(unsafe.Add(a, _consts[41]))
		*(*int32)(unsafe.Add(a, uint32(u))) = dX
		*(*int32)(unsafe.Add(a, _consts[41])) = u
		dY = 18698092
		dZ = *(*int32)(unsafe.Add(a, _consts[46]))
		bI = 1
		*(*int32)(unsafe.Add(a, _consts[46])) = dZ - bI
		d0 = 18698460
		d1 = *(*int32)(unsafe.Add(a, _consts[42]))
		aY = d1 + bI
		*(*int32)(unsafe.Add(a, _consts[42])) = aY
		d2 = *(*int32)(unsafe.Add(a, _consts[43]))
		*(*int32)(unsafe.Add(a, _consts[44])) = base.B2i32(aY < d2)
		a2 = aY
		goto f
	}
bg:
	d3 = *(*int32)(unsafe.Add(a, _consts[36]))
	aB = d3
	goto aE
aF:
	m.StepsLeft = b - 1
	d5 = m.T0[aB].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		i = aB
		j = aX
		k = ay
		l = u
		n = az
		o = aA
		q = aG
		p = 10
		goto a
	}
	X = d5
	goto aG
aH:
	d8 = 18698096
	d9 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = d9 - X
	ea = *(*int32)(unsafe.Add(a, _consts[38]))
	aC = base.B2i32(ea == 0)
	goto aI
aJ:
	if aC != 0 {
		bL = aC
		a0 = X
		goto aP
	}
	ec = *(*int32)(unsafe.Add(a, _consts[36]))
	aD = ec
	goto aK
aL:
	m.StepsLeft = b - 1
	ee = m.T0[aD].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		i = aD
		j = X
		k = ay
		l = u
		n = az
		o = aA
		q = aG
		p = 11
		goto a
	}
	aZ = ee
	goto aM
aN:
	eh = 18698088
	ei = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = ei - aZ
	ej = 18698124
	ek = *(*int32)(unsafe.Add(a, _consts[54]))
	bJ = ek - 1
	*(*int32)(unsafe.Add(a, _consts[54])) = bJ
	bK = bJ
	goto aO
aQ:
	em = *(*int32)(unsafe.Add(a, _consts[39]))
	a1 = em
	goto aR
aS:
	m.StepsLeft = b - 1
	m.T0[a1].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		i = a1
		j = a0
		k = ay
		l = u
		n = az
		o = aA
		q = aG
		p = 12
		goto a
	}
	goto aT
aU:
	bM = a2
	goto aV
aW:
	eF = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*uint32)(unsafe.Add(a, uint32(L))) = uint32(eF)
	goto aX
aZ:
	m.G0 = D + 16
	m.StepsLeft = b
	return bO
}
func Fn2023(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, cd, ce, cf, cg, ch, w, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var c, d, a5, U, V, W, X, Y, Z, cr, cs, ct, cu, cv, cw, cx int32
	var f, cy, cz, aa, cA, a6, cB, cC, a7, cD, ab, cE, a8, s, a9, ba int32
	var x, bb, F, q, cF, bc, bd, ac, r, e, cG, ad, cH, cI, cJ, be int32
	var cK, bf, bg, bh, ae, cL, bi, cM, cN, aL, cO, cP, af, cQ, cR, ag int32
	var cS, cT, cU, aM, cV, cW, bj, cX, cY, bk, bl, bm, bn, aN, cZ, c0 int32
	var ah, c1, c2, N, G, c3, bo, ai, aO, c4, bp, bq, D, br, aj, c5 int32
	var c6, c7, B, ak, c8, c9, al, da, db, dc, aP, dd, de, df, dg, dh int32
	var bs, bt, bu, am, di, dj, O, dk, dl, dm, bv, bw, bx, aQ, y, dn int32
	var by, an, v, do, bz, ao, H, dp, dq, ap, dr, ds, dt, bA, du, bB int32
	var dv, dw, aq, dx, dy, ar, dz, dA, dB, aR, dC, dD, bC, dE, dF, bD int32
	var bE, bF, bG, aS, dG, dH, as, dI, dJ, bH, aT, dK, bI, at, u, dL int32
	var bJ, au, I, dM, dN, av, dO, dP, dQ, bK, dR, bL, dS, dT, aw, dU int32
	var dV, ax, dW, dX, dY, aU, dZ, d0, bM, d1, d2, bN, bO, bP, bQ, aV int32
	var d3, d4, ay, d5, d6, bR, aW, d7, az, bS, bT, bU, bV, bW, aX, aA int32
	var J, aB, K, L, d8, d9, aC, ea, aD, bX, bY, bZ, b0, E, b1, aE int32
	var eb, ec, ed, C, aF, ee, ef, aG, eg, eh, ei, aY, ej, ek, el, em int32
	var en, b2, b3, b4, aH, eo, ep, P, eq, er, es, b5, aZ, a0, Q, R int32
	var et, S, b6, a1, t, eu, aI, ev, ew, ex, ey, ez, eA, b7, b8, a2 int32
	var eB, eC, eD, T, eE, eF, aJ, eG, eH, aK, eI, eJ, eK, a3, eL, eM int32
	var eN, eO, eP, b9, ca, cb, cc, eQ, eR, a4, eS, eT, eU, g, h, i int32
	var j, k, l, n, o, p, eV, eW, eX, eY, eZ, e0, z, e1, e2, e3 int32
	_, _, _, _, _, _, _, _, _, _, _, _ = cW, cX, de, dg, dD, dE, d0, d1, ek, em, eM, eO
	A = 0
	cd = m.G1
	if cd == 2 {
		goto g
	}
	c = l0
	d = l1
	a5 = A
	U = A
	V = A
	W = A
	X = A
	Y = A
	Z = A
h:
	cr = m.G1
	if cr == 2 {
		goto i
	}
	f = A
j:
	cy = m.G1
	if cy == 0 {
		goto k
	}
	aa = a5
l:
	cA = m.G1
	a6 = 0
	if base.B2i32(cA == a6)|base.B2i32(f == a6) != 0 {
		goto m
	}
n:
	cC = m.G1
	if cC == 0 {
		goto o
	}
	ab = aa
p:
	cE = m.G1
	if cE == 0 {
		goto q
	}
	a8 = Y
	s = Z
r:
	a9 = ab
	ba = U
	x = V
	bb = W
	F = X
	q = a8
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = m.G1
	if cF == 0 {
		goto t
	}
	ac = a9
	r = ba
	e = bb
u:
	cG = m.G1
	if cG == 0 {
		goto v
	}
	ad = ac
w:
	cH = m.G1
	if cH == 0 {
		goto x
	}
	ae = ad
y:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
A:
	cN = m.G1
	if cN == 0 {
		N = ae
		G = x
		goto b
	}
	aL = ae
c:
	cO = m.G1
	if cO == 0 {
		goto B
	}
	af = aL
C:
	cQ = m.G1
	if cQ == 0 {
		goto D
	}
	ag = af
E:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	aM = ag
G:
	cV = m.G1
	if cV == 0 {
		goto H
	}
	bl = aM
	bm = x
I:
	bn = bl
	aN = bm
J:
	cZ = m.G1
	if cZ == 0 {
		goto K
	}
	ah = bn
L:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	N = ah
	G = aN
b:
	c3 = m.G1
	if c3 == 0 {
		goto O
	}
	ai = N
	aO = r
P:
	c4 = m.G1
	if ai != 0 {
		goto Q
	}
	bp = 1
R:
	if bp != 0 {
		goto S
	}
	bw = ai
	bx = aO
	aQ = G
	y = F
T:
	dn = m.G1
	if dn == 0 {
		goto U
	}
	an = bw
	v = bx
V:
	do = m.G1
	if do == 0 {
		goto W
	}
	ao = an
	H = aQ
X:
	dp = m.G1
	if dp == 0 {
		goto Y
	}
	ap = ao
Z:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
	bA = ap
ab:
	du = m.G1
	if du == 0 {
		goto ac
	}
ad:
	bB = bA
ae:
	dv = m.G1
	if dv == 0 {
		goto af
	}
	aq = bB
ag:
	dx = m.G1
	if dx == 0 {
		goto ah
	}
	ar = aq
ai:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 7) != 0 {
		goto aj
	}
	aR = ar
ak:
	dC = m.G1
	if dC == 0 {
		goto al
	}
	bE = aR
	bF = H
am:
	bG = bE
	aS = bF
an:
	dG = m.G1
	if dG == 0 {
		goto ao
	}
	as = bG
ap:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 8) != 0 {
		goto aq
	}
ar:
	bH = as
	aT = aS
as:
	dK = m.G1
	if dK == 0 {
		goto at
	}
	at = bH
	u = v
au:
	dL = m.G1
	if dL == 0 {
		goto av
	}
	au = at
	I = aT
aw:
	dM = m.G1
	if dM == 0 {
		goto ax
	}
	av = au
ay:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 9) != 0 {
		goto az
	}
	bK = av
aA:
	dR = m.G1
	if dR == 0 {
		goto aB
	}
aC:
	bL = bK
aD:
	dS = m.G1
	if dS == 0 {
		goto aE
	}
	aw = bL
aF:
	dU = m.G1
	if dU == 0 {
		goto aG
	}
	ax = aw
aH:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(f == 10) != 0 {
		goto aI
	}
	aU = ax
aJ:
	dZ = m.G1
	if dZ == 0 {
		goto aK
	}
	bO = aU
	bP = I
aL:
	bQ = bO
	aV = bP
aM:
	d3 = m.G1
	if d3 == 0 {
		goto aN
	}
	ay = bQ
aO:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(f == 11) != 0 {
		goto aP
	}
aQ:
	bR = ay
	aW = aV
aR:
	d7 = m.G1
	if d7 == 0 {
		goto aS
	}
	bU = bR
	bV = q
aT:
	bW = bU
	aX = u
	aA = aW
	J = e
	aB = y
	K = bV
	L = s
aU:
	d8 = m.G1
	if d8 == 0 {
		goto aV
	}
	aC = bW
aW:
	ea = m.G1
	if ea == 0 {
		goto aX
	}
	bY = aC
	bZ = aX
aY:
	b0 = bY
	E = bZ
	b1 = aA
	aE = aB
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = m.G1
	if eb == 0 {
		goto a0
	}
	C = b0
	aF = b1
a1:
	ee = m.G1
	if ee == 0 {
		goto a2
	}
	aG = aF
a3:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(f == 12) != 0 {
		goto a4
	}
	aY = aE
a5:
	ej = m.G1
	if ej == 0 {
		goto a6
	}
	b3 = aG
a7:
	b4 = b3
	aH = aY
a8:
	eo = m.G1
	if eo == 0 {
		goto a9
	}
	P = b4
ba:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 13) != 0 {
		goto bb
	}
bc:
	es = m.G1
	if es == 0 {
		goto bd
	}
	b5 = E
be:
	aZ = C
	a0 = b5
	Q = P
	R = aH
d:
	et = m.G1
	if et == 0 {
		goto bf
	}
	a1 = aZ
	t = a0
bg:
	eu = m.G1
	if eu == 0 {
		goto bh
	}
	aI = a1
bi:
	ev = m.G1
	if ev == 0 {
		goto bj
	}
	a2 = aI
bk:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(f == 14) != 0 {
		goto bl
	}
bm:
	eD = m.G1
	if eD == 0 {
		goto bn
	}
	T = a2
e:
	eE = m.G1
	if eE == 0 {
		goto bo
	}
	aJ = c
bp:
	eG = m.G1
	if eG == 0 {
		goto bq
	}
	aK = aJ
br:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(f == 15) != 0 {
		goto bs
	}
	a3 = T
bt:
	eL = m.G1
	if eL == 0 {
		goto bu
	}
	ca = aK
bv:
	cb = ca
	cc = a3
bw:
	eQ = m.G1
	if eQ == 0 {
		goto bx
	}
	a4 = cb
by:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 16) != 0 {
		goto bz
	}
f:
	eU = m.G1
	if eU == 0 {
		goto bA
	}
bB:
	m.StepsLeft = b
	return
g:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 36
	ch = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	cj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(w)+24))
	co = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(w)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = ci
	d = cq
	a5 = cj
	U = ck
	V = cl
	W = cm
	X = co
	Y = cn
	Z = cp
	goto h
a:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = p
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = o
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 36
	m.StepsLeft = b
	return
i:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	f = cx
	goto j
k:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = cz
	goto l
m:
	m.StepsLeft = b - 1
	Fn2024(m, aa)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		g = c
		h = aa
		i = U
		j = V
		k = W
		l = X
		n = Y
		o = Z
		p = 0
		goto a
	}
	goto n
o:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a7
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+67)))
	ab = base.B2i32(cD == a7)
	goto p
q:
	if ab != 0 {
		bW = ab
		aX = U
		aA = V
		J = W
		aB = X
		K = Y
		L = Z
		goto aU
	}
	a8 = 0
	s = d + 72
	goto r
t:
	bc = s + q*88
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	ac = base.B2i32(bd == 0)
	r = bd
	e = bc
	goto u
v:
	if ac != 0 {
		N = ac
		G = x
		goto b
	}
	ad = base.B2i32(c == 0)
	goto w
x:
	if ad != 0 {
		aL = ad
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(cI) <= uint32(r) {
		goto bC
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(cJ) <= uint32(r) {
		goto bD
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(r) < uint32(cK)) {
		bf = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(r))) = bf
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = r
		N = bf
		G = x
		goto b
	}
bC:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+552))
	bh = base.B2i32(bg == 0)
	if bg == 0 {
		aL = bh
		goto c
	}
	ae = bh
	goto y
bD:
	be = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(r))) = be
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = r
	N = be
	G = x
	goto b
z:
	m.StepsLeft = b - 1
	Fn1657(m, c, r)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cM = m.G1
	if cM == bi {
		g = c
		h = ae
		i = r
		j = x
		k = e
		l = F
		n = q
		o = s
		p = bi
		goto a
	}
	goto A
B:
	cP = *(*int32)(unsafe.Add(a, _consts[38]))
	af = base.B2i32(cP == 0)
	goto C
D:
	if af != 0 {
		bn = af
		aN = x
		goto J
	}
	cR = *(*int32)(unsafe.Add(a, _consts[36]))
	ag = cR
	goto E
F:
	m.StepsLeft = b - 1
	cT = m.T0[ag].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		g = c
		h = ag
		i = r
		j = x
		k = e
		l = F
		n = q
		o = s
		p = 2
		goto a
	}
	aM = cT
	goto G
H:
	cW = 18698088
	bj = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = bj - aM
	cX = 18698124
	cY = *(*int32)(unsafe.Add(a, _consts[54]))
	bk = cY - 1
	*(*int32)(unsafe.Add(a, _consts[54])) = bk
	bl = bk
	bm = bj
	goto I
K:
	c0 = *(*int32)(unsafe.Add(a, _consts[39]))
	ah = c0
	goto L
M:
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		g = c
		h = ah
		i = r
		j = aN
		k = e
		l = F
		n = q
		o = s
		p = 3
		goto a
	}
	goto N
O:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ai = base.B2i32(bo == 0)
	aO = bo
	goto P
Q:
	bp = c4
	goto R
S:
	bq = ai
	D = aO
	br = G
	aj = F
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = m.G1
	if c5 == 0 {
		goto bF
	}
	B = bq
	ak = br
bG:
	c8 = m.G1
	if c8 == 0 {
		goto bH
	}
	al = ak
bI:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(f == 4) != 0 {
		goto bJ
	}
	aP = aj
bK:
	dd = m.G1
	if dd == 0 {
		goto bL
	}
	bt = al
bM:
	bu = bt
	am = aP
bN:
	di = m.G1
	if di == 0 {
		goto bO
	}
	O = bu
bP:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 5) != 0 {
		goto bQ
	}
bR:
	dm = m.G1
	if dm == 0 {
		goto bS
	}
	bv = D
bT:
	bw = B
	bx = bv
	aQ = O
	y = am
	goto T
bF:
	c6 = *(*int32)(unsafe.Add(a, _consts[38]))
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	B = c7
	ak = base.B2i32(c6 == 0)
	goto bG
bH:
	if ak != 0 {
		bu = ak
		am = aj
		goto bN
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[36]))
	al = c9
	goto bI
bJ:
	m.StepsLeft = b - 1
	db = m.T0[al].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		g = c
		h = B
		i = D
		j = al
		k = e
		l = aj
		n = q
		o = s
		p = 4
		goto a
	}
	aP = db
	goto bK
bL:
	de = 18698088
	df = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = df - aP
	dg = 18698124
	dh = *(*int32)(unsafe.Add(a, _consts[54]))
	bs = dh - 1
	*(*int32)(unsafe.Add(a, _consts[54])) = bs
	bt = bs
	goto bM
bO:
	dj = *(*int32)(unsafe.Add(a, _consts[39]))
	O = dj
	goto bP
bQ:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		g = c
		h = B
		i = D
		j = O
		k = e
		l = am
		n = q
		o = s
		p = 5
		goto a
	}
	goto bR
bS:
	if B != 0 {
		bq = B
		D = B
		br = O
		aj = am
		goto bE
	}
	bv = B
	goto bT
U:
	by = *(*int32)(unsafe.Add(a, uint32(e)+48))
	an = base.B2i32(by == 0)
	v = by
	goto V
W:
	if an != 0 {
		bH = an
		aT = aQ
		goto as
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = bz
	H = base.B2i32(bz == 0)
	goto X
Y:
	if H != 0 {
		bB = ao
		goto ae
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = dq
	goto Z
aa:
	m.StepsLeft = b - 1
	ds = m.T0[ap].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		g = c
		h = ap
		i = v
		j = H
		k = e
		l = y
		n = q
		o = s
		p = 6
		goto a
	}
	bA = ds
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	goto ad
af:
	dw = *(*int32)(unsafe.Add(a, _consts[38]))
	aq = base.B2i32(dw == 0)
	goto ag
ah:
	if aq != 0 {
		bG = aq
		aS = H
		goto an
	}
	dy = *(*int32)(unsafe.Add(a, _consts[36]))
	ar = dy
	goto ai
aj:
	m.StepsLeft = b - 1
	dA = m.T0[ar].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		g = c
		h = ar
		i = v
		j = H
		k = e
		l = y
		n = q
		o = s
		p = 7
		goto a
	}
	aR = dA
	goto ak
al:
	dD = 18698088
	bC = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = bC - aR
	dE = 18698124
	dF = *(*int32)(unsafe.Add(a, _consts[54]))
	bD = dF - 1
	*(*int32)(unsafe.Add(a, _consts[54])) = bD
	bE = bD
	bF = bC
	goto am
ao:
	dH = *(*int32)(unsafe.Add(a, _consts[39]))
	as = dH
	goto ap
aq:
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		g = c
		h = as
		i = v
		j = aS
		k = e
		l = y
		n = q
		o = s
		p = 8
		goto a
	}
	goto ar
at:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+64))
	at = base.B2i32(bI == 0)
	u = bI
	goto au
av:
	if at != 0 {
		bR = at
		aW = aT
		goto aR
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	au = bJ
	I = base.B2i32(bJ == 0)
	goto aw
ax:
	if I != 0 {
		bL = au
		goto aD
	}
	dN = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = dN
	goto ay
az:
	m.StepsLeft = b - 1
	dP = m.T0[av].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		g = c
		h = av
		i = u
		j = I
		k = e
		l = y
		n = q
		o = s
		p = 9
		goto a
	}
	bK = dP
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	goto aC
aE:
	dT = *(*int32)(unsafe.Add(a, _consts[38]))
	aw = base.B2i32(dT == 0)
	goto aF
aG:
	if aw != 0 {
		bQ = aw
		aV = I
		goto aM
	}
	dV = *(*int32)(unsafe.Add(a, _consts[36]))
	ax = dV
	goto aH
aI:
	m.StepsLeft = b - 1
	dX = m.T0[ax].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		g = c
		h = ax
		i = u
		j = I
		k = e
		l = y
		n = q
		o = s
		p = 10
		goto a
	}
	aU = dX
	goto aJ
aK:
	d0 = 18698088
	bM = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = bM - aU
	d1 = 18698124
	d2 = *(*int32)(unsafe.Add(a, _consts[54]))
	bN = d2 - 1
	*(*int32)(unsafe.Add(a, _consts[54])) = bN
	bO = bN
	bP = bM
	goto aL
aN:
	d4 = *(*int32)(unsafe.Add(a, _consts[39]))
	ay = d4
	goto aO
aP:
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		g = c
		h = ay
		i = u
		j = aV
		k = e
		l = y
		n = q
		o = s
		p = 11
		goto a
	}
	goto aQ
aS:
	base.MemoryFill(m, e, int32(0), int32(88))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	az = q + 1
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+67)))
	bT = base.B2i32(uint32(az) < uint32(bS))
	if uint32(az) < uint32(bS) {
		a9 = bT
		ba = u
		x = aW
		bb = e
		F = y
		q = az
		goto s
	}
	bU = bT
	bV = az
	goto aT
aV:
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aC = d9
	goto aW
aX:
	if aC != 0 {
		aZ = aC
		a0 = aX
		Q = aA
		R = aB
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bX = base.B2i32(aD == 0)
	if aD == 0 {
		aZ = bX
		a0 = aD
		Q = aA
		R = aB
		goto d
	}
	bY = bX
	bZ = aD
	goto aY
a0:
	ec = *(*int32)(unsafe.Add(a, _consts[38]))
	ed = *(*int32)(unsafe.Add(a, uint32(E)+4))
	C = ed
	aF = base.B2i32(ec == 0)
	goto a1
a2:
	if aF != 0 {
		b4 = aF
		aH = aE
		goto a8
	}
	ef = *(*int32)(unsafe.Add(a, _consts[36]))
	aG = ef
	goto a3
a4:
	m.StepsLeft = b - 1
	eh = m.T0[aG].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		g = c
		h = C
		i = E
		j = aG
		k = J
		l = aE
		n = K
		o = L
		p = 12
		goto a
	}
	aY = eh
	goto a5
a6:
	ek = 18698088
	el = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = el - aY
	em = 18698124
	en = *(*int32)(unsafe.Add(a, _consts[54]))
	b2 = en - 1
	*(*int32)(unsafe.Add(a, _consts[54])) = b2
	b3 = b2
	goto a7
a9:
	ep = *(*int32)(unsafe.Add(a, _consts[39]))
	P = ep
	goto ba
bb:
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		g = c
		h = C
		i = E
		j = P
		k = J
		l = aH
		n = K
		o = L
		p = 13
		goto a
	}
	goto bc
bd:
	if C != 0 {
		b0 = C
		E = C
		b1 = P
		aE = aH
		goto aZ
	}
	b5 = C
	goto be
bf:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a1 = base.B2i32(b6 == S)
	t = b6
	goto bg
bh:
	if a1 != 0 {
		goto f
	}
	aI = base.B2i32(c == 0)
	goto bi
bj:
	if aI != 0 {
		T = aI
		goto e
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(ew) <= uint32(t) {
		goto bU
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(ex) <= uint32(t) {
		goto bV
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(t) < uint32(ez)) {
		eA = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(t))) = eA
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = t
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
		m.StepsLeft = b
		return
	}
bU:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	b8 = base.B2i32(b7 == 0)
	if b7 == 0 {
		T = b8
		goto e
	}
	a2 = b8
	goto bk
bV:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(t))) = ey
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	m.StepsLeft = b
	return
bl:
	m.StepsLeft = b - 1
	Fn1657(m, c, t)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		g = c
		h = a2
		i = t
		j = Q
		k = J
		l = R
		n = K
		o = L
		p = 14
		goto a
	}
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	m.StepsLeft = b
	return
bo:
	eF = *(*int32)(unsafe.Add(a, _consts[38]))
	aJ = base.B2i32(eF == 0)
	goto bp
bq:
	if aJ != 0 {
		cb = aJ
		cc = T
		goto bw
	}
	eH = *(*int32)(unsafe.Add(a, _consts[36]))
	aK = eH
	goto br
bs:
	m.StepsLeft = b - 1
	eJ = m.T0[aK].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		g = aK
		h = T
		i = t
		j = Q
		k = J
		l = R
		n = K
		o = L
		p = 15
		goto a
	}
	a3 = eJ
	goto bt
bu:
	eM = 18698088
	eN = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = eN - a3
	eO = 18698124
	eP = *(*int32)(unsafe.Add(a, _consts[54]))
	b9 = eP - 1
	*(*int32)(unsafe.Add(a, _consts[54])) = b9
	ca = b9
	goto bv
bx:
	eR = *(*int32)(unsafe.Add(a, _consts[39]))
	a4 = eR
	goto by
bz:
	m.StepsLeft = b - 1
	m.T0[a4].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		g = a4
		h = cc
		i = t
		j = Q
		k = J
		l = R
		n = K
		o = L
		p = 16
		goto a
	}
	goto f
bA:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	goto bB
}
func Fn2159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, dB, dC, dD, dE, dF, v, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, d, y, b6, bd, be, q, b7, bf, aj, H, I, dR, dS, dT int32
	var dU, dV, dW, dX, e, dY, dZ, w, bg, d0, ak, c, d1, d2, b8, d3 int32
	var J, al, K, d4, b9, ca, d5, d6, d7, d8, d9, am, ea, eb, ec, ed int32
	var bh, bi, an, cb, ee, ef, eg, eh, ei, ej, ek, cc, el, em, bj, bk int32
	var en, cd, eo, ep, eq, er, es, et, eu, ev, ao, ew, ex, ey, ez, eA int32
	var ce, cf, cg, ch, ci, cj, L, ck, cl, ap, eB, eC, aq, G, eD, cm int32
	var eE, eF, eG, eH, eI, ar, eJ, eK, eL, eM, bl, bm, as, cn, eN, eO int32
	var eP, eQ, eR, eS, eT, co, eU, eV, bn, bo, eW, cp, eX, eY, eZ, e0 int32
	var e1, e2, e3, e4, at, e5, e6, e7, cq, e8, e9, cr, au, cs, ct, bp int32
	var bq, br, fa, cu, cv, bs, bt, fb, fc, av, aw, fd, cw, fe, ff, fg int32
	var fh, fi, ax, fj, fk, fl, fm, bu, bv, ay, cx, fn, fo, fp, fq, fr int32
	var fs, ft, cy, fu, fv, bw, bx, fw, cz, fx, fy, fz, fA, fB, fC, fD int32
	var fE, az, fF, fG, fH, fI, fJ, cA, by, bz, bA, f, fK, cB, fL, cC int32
	var fM, N, aA, aB, bB, r, fN, cD, O, aC, fO, P, fP, fQ, fR, fS int32
	var fT, fU, aD, fV, fW, fX, B, bC, aE, fY, fZ, f0, f1, f2, f3, f4 int32
	var f5, f6, cE, f7, f8, Q, f9, cF, ga, gb, gc, gd, ge, gf, gg, gh int32
	var gi, aF, gj, gk, gl, gm, gn, bD, gp, gq, bE, cG, cH, cI, cJ, cK int32
	var gr, gs, gt, gu, cL, cM, cN, cO, R, aG, bF, S, gv, aH, gw, cP int32
	var T, aI, gx, U, gy, gz, gA, gB, gC, gD, aJ, gE, gF, gG, C, bG int32
	var aK, gH, gI, gJ, gK, gL, gM, gN, gO, gP, cQ, gQ, gR, V, gS, cR int32
	var gT, gU, gV, gW, gX, gY, gZ, g0, g1, aL, g2, g3, g4, g5, g6, bH int32
	var g7, cS, bI, cT, cU, cV, cW, g8, g9, ha, cX, cY, cZ, aM, bJ, c0 int32
	var t, hb, c1, W, u, hc, X, hd, he, hf, hg, hh, hi, aN, hj, hk int32
	var hl, D, bK, aO, hm, hn, ho, hp, hq, hr, hs, ht, hu, c2, hv, hw int32
	var Y, hx, c3, hy, hz, hA, hB, hC, hD, hE, hF, hG, aP, hH, hI, hJ int32
	var hK, hL, bL, hM, c4, c5, hN, c6, c7, c8, c9, hO, da, aQ, aR, hP int32
	var aS, bM, db, hQ, hR, dc, aT, bN, hS, bO, hT, hU, hV, hW, hX, aU int32
	var hY, hZ, h0, s, dd, de, h1, h2, h3, h4, h5, h6, h7, aV, h8, df int32
	var Z, aW, h9, dg, ia, dh, ib, ic, bP, id, bQ, ie, ig, di, ih, dj int32
	var A, ii, ij, ik, dk, il, im, in, io, ip, dl, dm, iq, ir, is, bR int32
	var bS, it, iu, iv, iw, ix, iy, aX, iz, iA, iB, bT, iC, dn, aY, aa int32
	var iD, ab, iE, iF, iG, aZ, iH, iI, a0, ac, iJ, do, iK, iL, iM, a1 int32
	var iN, iO, ad, iP, iQ, a2, iR, iS, a3, iT, iU, iV, ae, iW, iX, iY int32
	var a4, af, iZ, i0, i1, E, i2, i3, a5, i4, i5, i6, bU, i7, i8, i9 int32
	var bV, ja, jb, jc, bW, jd, dp, a6, bX, je, jf, a7, jg, jh, ji, ag int32
	var jj, a8, a9, ba, jk, jl, jm, bb, jn, jo, jp, jq, bY, jr, dq, dr int32
	var bZ, js, b0, z, b1, jt, ds, ah, ai, ju, g, h, i, j, k, l int32
	var n, o, p, jv, jw, jx, jy, jz, jA, x, jB, jC, jD int32
	var jE, jF, jG, dt, b2, jH, jI, du, b3, jJ, jK, jL, dv, b4, jM, dw int64
	var jN, bc, dx, dy, dz, dA, b5 int64
	_, _ = i8, jb
	F = 0
	dB = m.G1
	if dB == 2 {
		goto p
	}
	d = l0
	y = l1
	b6 = l2
	bd = l3
	be = l4
	q = l5
	b7 = F
	bf = F
	aj = F
	H = F
	I = F
q:
	dR = m.G1
	if dR == 2 {
		goto r
	}
	e = F
s:
	dY = m.G1
	if dY == 0 {
		goto t
	}
	ak = b6
	c = b7
u:
	d1 = m.G1
	if d1 == 0 {
		goto v
	}
	J = ak
	al = bd
	K = bf
w:
	d4 = m.G1
	b9 = 0
	if base.B2i32(d4 == b9)|base.B2i32(e == b9) != 0 {
		goto x
	}
y:
	eA = m.G1
	if eA == 0 {
		goto z
	}
	ch = J
	ci = al
	cj = aj
A:
	L = ch
	ck = ci
	cl = K
	ap = cj
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = m.G1
	if eB == 0 {
		goto C
	}
	aq = ck
	G = cl
D:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 1) != 0 {
		goto E
	}
F:
	e9 = m.G1
	if e9 == 0 {
		goto G
	}
	bp = L
	bq = aq
	br = ap
H:
	fa = m.G1
	if fa == 0 {
		by = bp
		bz = bq
		bA = G
		f = br
		goto g
	}
	cu = bp
	cv = bq
	bs = G
	bt = br
I:
	fb = m.G1
	if fb == 0 {
		goto J
	}
	av = cu
	aw = cv
K:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(e == 2) != 0 {
		goto L
	}
M:
	fJ = m.G1
	if fJ != 0 {
		goto N
	}
	cA = 1
O:
	by = av
	bz = aw
	bA = bs
	f = cA
g:
	fK = m.G1
	if fK == 0 {
		goto P
	}
	N = by
	aA = bz
	aB = bA
	bB = H
	r = I
Q:
	fN = m.G1
	if fN == 0 {
		goto R
	}
	O = aA
	aC = bB
S:
	fO = m.G1
	if fO == 0 {
		goto T
	}
	P = N
U:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(e == 3) != 0 {
		goto V
	}
W:
	gn = m.G1
	if gn == 0 {
		cJ = P
		cK = O
		goto X
	}
	bD = P
Y:
	gp = m.G1
	if gp == 0 {
		goto Z
	}
	cH = bD
	cI = O
aa:
	cJ = cH
	cK = cI
X:
	gr = m.G1
	if gr == 0 {
		goto ab
	}
	cL = cJ
	cM = cK
	cN = aB
	cO = aC
ac:
	R = cL
	aG = cM
	bF = cN
	S = cO
ad:
	gv = m.G1
	if gv != 0 {
		goto ae
	}
	aH = base.B2i32(uint32(bF&255) < 64)
af:
	gw = m.G1
	if gw == 0 {
		goto ag
	}
	T = aG
	aI = aH
ah:
	gx = m.G1
	if gx == 0 {
		goto ai
	}
	U = R
aj:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(e == 4) != 0 {
		goto ak
	}
al:
	g6 = m.G1
	if g6 == 0 {
		cV = U
		cW = T
		goto am
	}
	bH = U
an:
	g7 = m.G1
	if g7 == 0 {
		goto ao
	}
	cT = bH
	cU = T
ap:
	cV = cT
	cW = cU
am:
	g8 = m.G1
	if g8 == 0 {
		goto aq
	}
	cX = cV
	cY = cW
	cZ = S
ar:
	aM = cX
	bJ = cY
	c0 = aI
	t = cZ
as:
	hb = m.G1
	if hb == 0 {
		goto at
	}
	W = bJ
	u = c0
au:
	hc = m.G1
	if hc == 0 {
		goto av
	}
	X = aM
aw:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(e == 5) != 0 {
		goto ax
	}
ay:
	hL = m.G1
	if hL == 0 {
		c8 = X
		c9 = W
		goto az
	}
	bL = X
aA:
	hM = m.G1
	if hM == 0 {
		goto aB
	}
	c6 = bL
	c7 = W
aC:
	c8 = c6
	c9 = c7
az:
	hO = m.G1
	if hO == 0 {
		goto aD
	}
	aQ = c8
	aR = c9
aE:
	hP = m.G1
	if hP == 0 {
		goto aF
	}
	aT = aQ
	bN = aR
aG:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(e == 6) != 0 {
		goto aH
	}
	dn = aT
aI:
	aY = dn
	aa = bN
c:
	iD = m.G1
	if iD != 0 {
		goto aJ
	}
	ab = c - -64
aK:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(e == 7) != 0 {
		goto aL
	}
	aZ = aa
aM:
	iH = m.G1
	if iH == 0 {
		goto aN
	}
	a0 = ab
	ac = aZ
aO:
	iJ = m.G1
	if ac != 0 {
		goto aP
	}
	do = 1
aQ:
	if do == 0 {
		ad = ac
		goto h
	}
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(e == 8) != 0 {
		goto aR
	}
	a1 = ac
aS:
	iN = m.G1
	if iN == 0 {
		goto aT
	}
	ad = a1
h:
	iP = m.G1
	if iP == 0 {
		goto aU
	}
	a2 = a0
aV:
	iR = m.G1
	if iR == 0 {
		goto aW
	}
	a3 = a2
aX:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(e == 9) != 0 {
		goto aY
	}
	ae = ad
aZ:
	iW = m.G1
	if iW == 0 {
		goto a0
	}
	a4 = a3
	af = q
a1:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(e == 10) != 0 {
		goto a2
	}
	E = ae
a3:
	i2 = m.G1
	if i2 == 0 {
		goto a4
	}
	a5 = a4
a5:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(e == 11) != 0 {
		goto a6
	}
	bU = a5
a7:
	i7 = m.G1
	if i7 == 0 {
		goto a8
	}
	dp = bU
	a6 = E
	bX = af
a9:
	je = m.G1
	if je == 0 {
		goto ba
	}
	a7 = dp
bb:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(e == 12) != 0 {
		goto bc
	}
	ag = a7
bd:
	jj = m.G1
	if jj == 0 {
		goto be
	}
	a8 = ag
	a9 = a6
	ba = bX
bf:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(e == 13) != 0 {
		goto bg
	}
	bb = d
bh:
	jn = m.G1
	if jn == 0 {
		goto bi
	}
bj:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(e == 14) != 0 {
		goto bk
	}
	bY = bb
bl:
	jr = m.G1
	if jr == 0 {
		goto bm
	}
bn:
	dq = bY
	dr = a8
	bZ = a9
bo:
	js = m.G1
	if js == 0 {
		goto bp
	}
	b0 = dq
	z = dr
	b1 = bZ
i:
	jt = m.G1
	if jt == 0 {
		goto bq
	}
	ds = b1
br:
	ah = z
	ai = ds
b:
	ju = m.G1
	if ju == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 44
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
	dO = *(*int32)(unsafe.Add(a, uint32(v)+36))
	dP = *(*int32)(unsafe.Add(a, uint32(v)+40))
	dQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = dG
	y = dQ
	b6 = dH
	bd = dI
	be = dJ
	q = dK
	b7 = dL
	bf = dM
	aj = dN
	H = dO
	I = dP
	goto q
a:
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = p
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 4
	jA = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = o
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 44
	m.StepsLeft = b
	return 0
r:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	e = dX
	goto s
t:
	dZ = m.G0
	w = dZ - 288
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+276)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+272)) = 200
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(w)+264)) = bg
	*(*uint16)(unsafe.Add(a, uint32(w)+284)) = uint16(bg)
	*(*int32)(unsafe.Add(a, uint32(w)+280)) = 14
	jE = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(w)+64)) = jE
	jF = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(w)+70)) = jF
	*(*int32)(unsafe.Add(a, uint32(w)+268)) = w - -64
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+7)))
	ak = base.B2i32(d0 == bg)
	c = w
	goto u
v:
	if ak != 0 {
		cu = ak
		cv = bd
		bs = bf
		bt = aj
		goto I
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+6)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 40
	b8 = d2 << 2
	d3 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d3
	J = b8
	al = c + 264
	K = c + 48
	goto w
x:
	ca = 0
	d5 = m.G1
	if d5 == 2 {
		goto bt
	}
	bh = al
	bi = 16980477
	an = K
	cb = ca
bu:
	ee = m.G1
	if ee == 2 {
		goto bv
	}
	cc = ca
bw:
	el = m.G1
	if el == 0 {
		goto bx
	}
	bk = cb
by:
	en = m.G1
	cd = 0
	if base.B2i32(en == cd)|base.B2i32(cc == cd) != 0 {
		goto bz
	}
bA:
	ep = m.G1
	if ep == 0 {
		goto bB
	}
j:
	ez = m.G1
	if ez == 1 {
		g = d
		h = J
		i = al
		j = q
		k = K
		l = aj
		n = H
		o = I
		p = 0
		goto a
	}
	goto y
bt:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 16
	d9 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(am)))
	eb = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(am)+12))
	bh = ea
	bi = eb
	an = ec
	cb = ed
	goto bu
bC:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bh
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bk
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 16
	goto j
bv:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	cc = ek
	goto bw
bx:
	em = m.G0
	bj = em - 16
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = an
	bk = bj
	goto by
bz:
	m.StepsLeft = b - 1
	Fn1667(m, bh, bi, an)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		goto bC
	}
	goto bA
bB:
	m.G0 = bk + 16
	goto j
z:
	ce = 1
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(y)+7)))
	cg = base.B2i32(uint32(cf) < 2)
	if uint32(cf) < 2 {
		by = J
		bz = cg
		bA = K
		f = ce
		goto g
	}
	ch = J + 17930580
	ci = cg
	cj = ce
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 44
	eC = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eC
	aq = c + 264
	G = c + 32
	goto D
E:
	cm = 0
	eE = m.G1
	if eE == 2 {
		goto bD
	}
	bl = aq
	bm = 16980477
	as = G
	cn = cm
bE:
	eN = m.G1
	if eN == 2 {
		goto bF
	}
	co = cm
bG:
	eU = m.G1
	if eU == 0 {
		goto bH
	}
	bo = cn
bI:
	eW = m.G1
	cp = 0
	if base.B2i32(eW == cp)|base.B2i32(co == cp) != 0 {
		goto bJ
	}
bK:
	eY = m.G1
	if eY == 0 {
		goto bL
	}
k:
	cq = 1
	e8 = m.G1
	if e8 == cq {
		g = d
		h = L
		i = aq
		j = q
		k = G
		l = ap
		n = H
		o = I
		p = cq
		goto a
	}
	goto F
bD:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 16
	eI = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	eK = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	bl = eJ
	bm = eK
	as = eL
	cn = eM
	goto bE
bM:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bl
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bo
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 16
	goto k
bF:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	co = eT
	goto bG
bH:
	eV = m.G0
	bn = eV - 16
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = as
	bo = bn
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn1667(m, bl, bm, as)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		goto bM
	}
	goto bK
bL:
	m.G0 = bo + 16
	goto k
G:
	cr = L + 4
	au = ap + 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(y)+7)))
	ct = base.B2i32(uint32(au) < uint32(cs))
	if uint32(au) < uint32(cs) {
		L = cr
		ck = ct
		cl = G
		ap = au
		goto B
	}
	bp = cr
	bq = ct
	br = au
	goto H
J:
	fc = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fc
	av = c + 264
	aw = c + 16
	goto K
L:
	cw = 0
	fe = m.G1
	if fe == 2 {
		goto bN
	}
	bu = av
	bv = 16980484
	ay = aw
	cx = cw
bO:
	fn = m.G1
	if fn == 2 {
		goto bP
	}
	cy = cw
bQ:
	fu = m.G1
	if fu == 0 {
		goto bR
	}
	bx = cx
bS:
	fw = m.G1
	cz = 0
	if base.B2i32(fw == cz)|base.B2i32(cy == cz) != 0 {
		goto bT
	}
bU:
	fy = m.G1
	if fy == 0 {
		goto bV
	}
l:
	fI = m.G1
	if fI == 1 {
		g = d
		h = av
		i = aw
		j = q
		k = bs
		l = bt
		n = H
		o = I
		p = 2
		goto a
	}
	goto M
bN:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 16
	fi = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(ax)))
	fk = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	bu = fj
	bv = fk
	ay = fl
	cx = fm
	goto bO
bW:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bu
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bx
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 16
	goto l
bP:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	cy = ft
	goto bQ
bR:
	fv = m.G0
	bw = fv - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = ay
	bx = bw
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn1667(m, bu, bv, ay)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		goto bW
	}
	goto bU
bV:
	m.G0 = bx + 16
	goto l
N:
	cA = bt
	goto O
P:
	cB = 0
	fL = *(*int32)(unsafe.Add(a, uint32(c)+272))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+280))
	N = fM
	aA = fL
	aB = cC
	bB = cB
	r = base.B2i32(cC&32 == cB)
	goto Q
R:
	if r != 0 {
		R = N
		aG = aA
		bF = aB
		S = bB
		goto ad
	}
	cD = N + 11
	O = base.B2i32(uint32(cD) < uint32(aA))
	aC = cD
	goto S
T:
	if O != 0 {
		bD = N
		goto Y
	}
	P = c + 264
	goto U
V:
	fQ = m.G1
	if fQ == 2 {
		goto bX
	}
	B = P
	bC = 16924219
	aE = 11
	dt = 0
bY:
	fY = m.G1
	if fY != 0 {
		goto bZ
	}
	b2 = base.I64_extend_i32_s(aE)
b0:
	fZ = m.G1
	f0 = m.G1
	if f0 == 2 {
		goto b1
	}
	cE = 0
b2:
	if base.B2i32(fZ == 0)|base.B2i32(cE == 0) != 0 {
		goto b3
	}
	Q = aE
b4:
	f9 = m.G1
	cF = 0
	if base.B2i32(f9 == cF)&base.B2i32(cF < Q) != 0 {
		goto b5
	}
m:
	gm = m.G1
	if gm == 1 {
		g = d
		h = P
		i = O
		j = q
		k = aB
		l = f
		n = aC
		o = r
		p = 3
		goto a
	}
	goto W
bX:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 20
	fU = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(aD)))
	fW = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	jG = *(*int64)(unsafe.Add(a, uint32(aD)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	B = fV
	bC = fX
	aE = fW
	dt = jG
	goto bY
b6:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = 0
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = B
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(aF)+12)) = b2
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 20
	goto m
bZ:
	b2 = dt
	goto b0
b1:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cE = f6
	goto b2
b3:
	m.StepsLeft = b - 1
	f7 = Fn1672(m, B, b2)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		goto b6
	}
	Q = f7
	goto b4
b5:
	if Q != 0 {
		goto b7
	}
b8:
	gc = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = Q + gc
	goto m
b7:
	ga = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(B)+16))
	base.MemoryCopy(m, ga+gb, bC, Q)
	goto b8
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = aC
	gq = *(*int32)(unsafe.Add(a, uint32(c)+268))
	bE = gq + bD
	cG = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(bE)+7)) = cG
	jH = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(bE))) = jH
	cH = bE
	cI = cG
	goto aa
ab:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+272))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+280))
	cL = gu
	cM = gt
	cN = gs
	cO = 1
	goto ac
ae:
	aH = bF
	goto af
ag:
	if aH != 0 {
		aM = R
		bJ = aG
		c0 = aH
		t = S
		goto as
	}
	cP = R + 14
	T = base.B2i32(uint32(cP) < uint32(aG))
	aI = cP
	goto ah
ai:
	if T != 0 {
		bH = R
		goto an
	}
	U = c + 264
	goto aj
ak:
	gz = m.G1
	if gz == 2 {
		goto b9
	}
	C = U
	bG = 16924231
	aK = 14
	du = 0
ca:
	gH = m.G1
	if gH != 0 {
		goto cb
	}
	b3 = base.I64_extend_i32_s(aK)
cc:
	gI = m.G1
	gJ = m.G1
	if gJ == 2 {
		goto cd
	}
	cQ = 0
ce:
	if base.B2i32(gI == 0)|base.B2i32(cQ == 0) != 0 {
		goto cf
	}
	V = aK
cg:
	gS = m.G1
	cR = 0
	if base.B2i32(gS == cR)&base.B2i32(cR < V) != 0 {
		goto ch
	}
n:
	g5 = m.G1
	if g5 == 1 {
		g = d
		h = U
		i = T
		j = q
		k = aI
		l = f
		n = S
		o = r
		p = 4
		goto a
	}
	goto al
b9:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 20
	gD = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	gF = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	jI = *(*int64)(unsafe.Add(a, uint32(aJ)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	C = gE
	bG = gG
	aK = gF
	du = jI
	goto ca
ci:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = 0
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = C
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(aL)+12)) = b3
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 20
	goto n
cb:
	b3 = du
	goto cc
cd:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	cQ = gP
	goto ce
cf:
	m.StepsLeft = b - 1
	gQ = Fn1672(m, C, b3)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		goto ci
	}
	V = gQ
	goto cg
ch:
	if V != 0 {
		goto cj
	}
ck:
	gV = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = V + gV
	goto n
cj:
	gT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(C)+16))
	base.MemoryCopy(m, gT+gU, bG, V)
	goto ck
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = aI
	cS = *(*int32)(unsafe.Add(a, uint32(c)+268))
	bI = cS + bH
	jJ = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(bI)+6)) = jJ
	jK = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(bI))) = jK
	cT = bI
	cU = cS
	goto ap
aq:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+272))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+280))
	cX = ha
	cY = g9
	cZ = S + 1
	goto ar
at:
	c1 = aM + 1
	W = base.B2i32(uint32(c1) < uint32(bJ))
	u = c1
	goto au
av:
	if W != 0 {
		bL = aM
		goto aA
	}
	X = c + 264
	goto aw
ax:
	he = m.G1
	if he == 2 {
		goto cl
	}
	D = X
	bK = 16975682
	aO = 1
	dv = 0
cm:
	hm = m.G1
	if hm != 0 {
		goto cn
	}
	b4 = base.I64_extend_i32_s(aO)
co:
	hn = m.G1
	ho = m.G1
	if ho == 2 {
		goto cp
	}
	c2 = 0
cq:
	if base.B2i32(hn == 0)|base.B2i32(c2 == 0) != 0 {
		goto cr
	}
	Y = aO
cs:
	hx = m.G1
	c3 = 0
	if base.B2i32(hx == c3)&base.B2i32(c3 < Y) != 0 {
		goto ct
	}
o:
	hK = m.G1
	if hK == 1 {
		g = d
		h = X
		i = W
		j = q
		k = u
		l = f
		n = t
		o = r
		p = 5
		goto a
	}
	goto ay
cl:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 20
	hi = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(aN)))
	hk = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	jL = *(*int64)(unsafe.Add(a, uint32(aN)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	D = hj
	bK = hl
	aO = hk
	dv = jL
	goto cm
cu:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = 0
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = D
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(aP)+12)) = b4
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 20
	goto o
cn:
	b4 = dv
	goto co
cp:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 4
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	c2 = hu
	goto cq
cr:
	m.StepsLeft = b - 1
	hv = Fn1672(m, D, b4)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		goto cu
	}
	Y = hv
	goto cs
ct:
	if Y != 0 {
		goto cv
	}
cw:
	hA = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = Y + hA
	goto o
cv:
	hy = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(D)+16))
	base.MemoryCopy(m, hy+hz, bK, Y)
	goto cw
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = u
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	c5 = c4 + bL
	hN = 41
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(hN)
	c6 = c5
	c7 = c4
	goto aC
aD:
	da = *(*int32)(unsafe.Add(a, uint32(c)+268))
	aQ = da
	aR = base.B2i32(da == 0)
	goto aE
aF:
	if aR != 0 {
		aY = aQ
		aa = aR
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+280))
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+aQ))) = uint8(bM)
	db = *(*int32)(unsafe.Add(a, uint32(c)+276))
	hQ = base.B2i32(db == bM)
	if db == bM {
		aY = hQ
		aa = aS
		goto c
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+285)))
	dc = hR & 4
	if dc != 0 {
		aY = dc
		aa = aS
		goto c
	}
	aT = c + 264
	bN = aS
	goto aG
aH:
	bO = 0
	hT = m.G1
	if hT == 2 {
		goto cx
	}
	s = aT
	dd = bO
	de = bO
	dw = 0
cy:
	h1 = m.G1
	if h1 == 2 {
		goto cz
	}
	aV = bO
cA:
	h8 = m.G1
	if h8 == 0 {
		goto cB
	}
	Z = dd
	aW = de
	bc = dw
cC:
	h9 = m.G1
	if aW != 0 {
		goto cD
	}
	dg = 1
cE:
	if dg != 0 {
		goto cF
	}
	bQ = Z
cG:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(aV == 1) != 0 {
		goto cH
	}
	dj = bQ
cI:
	A = dj
cJ:
	ii = m.G1
	ij = m.G1
	if ij != 0 {
		goto cK
	}
	if A != 0 {
		goto cL
	}
	io = 7
	*(*uint8)(unsafe.Add(a, uint32(s)+20)) = uint8(io)
	ip = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dl = base.B2i32(ip == 0)
cM:
	if dl != 0 {
		goto cN
	}
	dm = 1
cO:
	if dm != 0 {
		goto cP
	}
cQ:
	is = m.G1
	if is == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	iC = m.G1
	if iC == 1 {
		g = d
		h = aT
		i = bN
		j = q
		k = u
		l = f
		n = t
		o = r
		p = 6
		goto a
	}
	dn = bT
	goto aI
cx:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 20
	hX = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(aU)))
	hZ = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	jM = *(*int64)(unsafe.Add(a, uint32(aU)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	s = hY
	dd = h0
	de = hZ
	dw = jM
	goto cy
e:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = bS
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = s
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(aX)+12)) = bc
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 20
	bT = 0
	goto d
cz:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	aV = h7
	goto cA
cB:
	df = *(*int32)(unsafe.Add(a, uint32(s)))
	jN = int64(*(*uint32)(unsafe.Add(a, uint32(s)+16)))
	Z = df
	aW = base.B2i32(df == 0)
	bc = jN + 1
	goto cC
cD:
	dg = h9
	goto cE
cF:
	ia = m.G1
	dh = 0
	if base.B2i32(ia == dh)|base.B2i32(aV == dh) != 0 {
		goto cS
	}
	bP = Z
cT:
	id = m.G1
	if id == 0 {
		A = bP
		goto cJ
	}
	bQ = bP
	goto cG
cS:
	m.StepsLeft = b - 1
	ib = Fn1678(m, Z, bc)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		bR = Z
		bS = 0
		goto e
	}
	bP = ib
	goto cT
cH:
	m.StepsLeft = b - 1
	ig = Fn1663(m, bc)
	a = m.M
	b = m.StepsLeft
	di = 1
	ih = m.G1
	if ih == di {
		bR = bQ
		bS = di
		goto e
	}
	dj = ig
	goto cI
cK:
	dl = aW
	goto cM
cL:
	ik = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dk = ik + 1
	if dk != 0 {
		goto cU
	}
cV:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(s)+21)))
	in = im | 4
	*(*uint8)(unsafe.Add(a, uint32(s)+21)) = uint8(in)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
	bT = A
	goto d
cU:
	il = *(*int32)(unsafe.Add(a, uint32(s)+4))
	base.MemoryCopy(m, A, il, dk)
	goto cV
cN:
	dm = ii
	goto cO
cP:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(aV == 2) != 0 {
		goto cW
	}
cX:
	goto cQ
cW:
	m.StepsLeft = b - 1
	Fn1674(m, s)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		bR = A
		bS = 2
		goto e
	}
	goto cX
cR:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
	bT = A
	goto d
aJ:
	ab = aY
	goto aK
aL:
	m.StepsLeft = b - 1
	iF = Fn1869(m, d, ab)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		g = d
		h = ab
		i = aa
		j = q
		k = u
		l = f
		n = t
		o = r
		p = 7
		goto a
	}
	aZ = iF
	goto aM
aN:
	if aZ != 0 {
		a8 = ab
		a9 = aZ
		ba = q
		goto bf
	}
	iI = *(*int32)(unsafe.Add(a, _consts[63]))
	a0 = 0
	ac = iI
	goto aO
aP:
	do = iJ
	goto aQ
aR:
	m.StepsLeft = b - 1
	iL = Fn1662(m)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		g = d
		h = a0
		i = ac
		j = q
		k = u
		l = f
		n = t
		o = r
		p = 8
		goto a
	}
	a1 = iL
	goto aS
aT:
	iO = base.B2i32(a1 == 0)
	if a1 == 0 {
		ad = iO
		goto h
	}
	ah = a0
	ai = 7
	goto b
aU:
	iQ = *(*int32)(unsafe.Add(a, _consts[38]))
	a2 = base.B2i32(iQ == 0)
	goto aV
aW:
	if a2 != 0 {
		dp = a2
		a6 = ad
		bX = q
		goto a9
	}
	iS = *(*int32)(unsafe.Add(a, _consts[64]))
	a3 = iS
	goto aX
aY:
	m.StepsLeft = b - 1
	iU = m.T0[a3].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		g = d
		h = a3
		i = ad
		j = q
		k = u
		l = f
		n = t
		o = r
		p = 9
		goto a
	}
	ae = iU
	goto aZ
a0:
	iX = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(iX) <= 23 {
		goto cY
	}
cZ:
	dx = *(*int64)(unsafe.Add(a, _consts[66]))
	if dx <= 0 {
		goto f
	}
	dy = base.I64_extend_i32_s(ae)
	dz = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	if dx-dy <= dz {
		goto c0
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = 0
f:
	iY = *(*int32)(unsafe.Add(a, _consts[68]))
	a4 = 0
	af = iY
	goto a1
cY:
	*(*int32)(unsafe.Add(a, _consts[65])) = 24
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, _consts[67])) = 1
	dA = *(*int64)(unsafe.Add(a, _consts[69]))
	if dA == 0 {
		goto f
	}
	if dz < dA-dy {
		goto f
	}
	ah = 0
	ai = 7
	goto b
a2:
	m.StepsLeft = b - 1
	i0 = m.T0[af].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		g = d
		h = a4
		i = ae
		j = af
		k = u
		l = f
		n = t
		o = r
		p = 10
		goto a
	}
	E = i0
	goto a3
a4:
	if E != 0 {
		i3 = *(*int32)(unsafe.Add(a, _consts[36]))
		a5 = i3
		goto a5
	}
	ah = a4
	ai = 7
	goto b
a6:
	m.StepsLeft = b - 1
	i5 = m.T0[a5].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		g = d
		h = a5
		i = E
		j = af
		k = u
		l = f
		n = t
		o = r
		p = 11
		goto a
	}
	bU = i5
	goto a7
a8:
	i8 = 18698088
	i9 = *(*int32)(unsafe.Add(a, _consts[53]))
	bV = i9 + bU
	*(*int32)(unsafe.Add(a, _consts[53])) = bV
	ja = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(ja) < uint32(bV) {
		goto c1
	}
c2:
	jb = 18698124
	jc = *(*int32)(unsafe.Add(a, _consts[54]))
	bW = jc + 1
	*(*int32)(unsafe.Add(a, _consts[54])) = bW
	jd = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(jd) < uint32(bW) {
		goto c3
	}
c4:
	b0 = d
	z = E
	b1 = E
	goto i
c1:
	*(*int32)(unsafe.Add(a, _consts[70])) = bV
	goto c2
c3:
	*(*int32)(unsafe.Add(a, _consts[71])) = bW
	goto c4
ba:
	jf = *(*int32)(unsafe.Add(a, _consts[68]))
	a7 = jf
	goto bb
bc:
	m.StepsLeft = b - 1
	jh = m.T0[a7].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		g = d
		h = a7
		i = a6
		j = bX
		k = u
		l = f
		n = t
		o = r
		p = 12
		goto a
	}
	ag = jh
	goto bd
be:
	if ag != 0 {
		b0 = d
		z = ag
		b1 = a6
		goto i
	}
	dq = d
	dr = ag
	bZ = 7
	goto bo
bg:
	m.StepsLeft = b - 1
	jl = Fn1729(m, d)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		g = d
		h = a8
		i = a9
		j = ba
		k = u
		l = f
		n = t
		o = r
		p = 13
		goto a
	}
	bb = jl
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	goto bj
bk:
	m.StepsLeft = b - 1
	jp = Fn1683(m, 16819530, c)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		g = bb
		h = a8
		i = a9
		j = ba
		k = u
		l = f
		n = t
		o = r
		p = 14
		goto a
	}
	bY = jp
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(ba))) = bY
	goto bn
bp:
	ah = 0
	ai = bZ
	goto b
bq:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = b5
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = b5
	*(*int64)(unsafe.Add(a, uint32(z))) = b5
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = y
	*(*uint8)(unsafe.Add(a, uint32(z)+21)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = b0
	*(*uint8)(unsafe.Add(a, uint32(z)+20)) = uint8(t)
	ds = 0
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(be))) = ah
	m.G0 = c + 288
	m.StepsLeft = b
	return ai
}
func Fn2214(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bN, bO, bP, bQ, bR, L, bS, bT, bU, bV, bW, e, g, aZ, a0 int32
	var ay, bX, bY, bZ, b0, b1, b2, b3, h, b4, b5, a1, az, X, b6, Y int32
	var a2, aA, a3, a4, aB, b7, a5, N, F, i, b8, a6, b9, a7, ca, cb int32
	var aC, cc, a8, cd, ce, Z, cf, cg, aa, ch, ci, a9, cj, O, ck, cl int32
	var cm, ab, cn, co, cp, q, cq, cr, ac, cs, ct, cu, aD, cv, cw, cx int32
	var aE, cy, cz, cA, P, cB, ba, aF, cC, cD, ad, cE, cF, cG, bb, ae int32
	var aG, cH, j, G, cI, cJ, cK, cL, cM, cN, cO, r, cP, cQ, cR, cS int32
	var cT, cU, cV, bc, bd, c, d, be, Q, af, cW, cX, cY, cZ, c0, c1 int32
	var c2, n, c3, bf, bg, aH, aI, R, c4, bh, H, c5, c6, c7, bi, bj int32
	var S, o, c8, bk, c9, bl, da, db, aJ, dc, bm, dd, de, ag, df, dg int32
	var ah, dh, di, bn, dj, I, dk, dl, dm, T, dn, do, dp, p, dq, dr int32
	var ai, ds, dt, du, aK, dv, dw, dx, aL, dy, dz, dA, U, dB, bo, aM int32
	var dC, dD, aj, dE, dF, dG, bp, ak, aN, dH, f, aO, dI, aP, aQ, dJ int32
	var s, V, dK, aR, dL, al, am, dM, dN, J, an, ao, ap, dO, aq, ar int32
	var as, at, dP, dQ, dR, t, u, v, w, x, dS, dT, dU, dV, dW, dX int32
	var y, dY, dZ, d0, d1, bq, br, bs, d2, au, d3, bt, av, d4, bu, aS int32
	var d5, bv, bw, bx, by, K, k, bz, aT, bA, d6, bB, aU, aV, d7, d8 int32
	var aw, d9, ea, eb, ec, bC, aW, ed, aX, ee, bD, ax, ef, z, A, B int32
	var C, D, E, eg, eh, ei, ej, ek, el, W, em, en, eo int32
	var bE, bF, bG, bH, aY, bI, bJ, bK, bL, bM, ep int64
	_, _, _, _ = cw, cz, dw, dz
	l = 0
	bN = m.G1
	if bN == 2 {
		goto m
	}
	e = l0
	g = l1
	aZ = l
	a0 = l
	ay = l
n:
	bX = m.G1
	if bX == 2 {
		goto o
	}
	h = l
p:
	b4 = m.G1
	if b4 == 0 {
		goto q
	}
	az = aZ
	X = a0
r:
	b6 = m.G1
	if b6 == 0 {
		goto s
	}
	N = az
	F = X
	i = ay
t:
	b8 = m.G1
	if N != 0 {
		goto u
	}
	a6 = 1
v:
	if a6 != 0 {
		goto w
	}
	a8 = N
x:
	cd = m.G1
	if cd == 0 {
		goto y
	}
	Z = a8
z:
	cf = m.G1
	if cf == 0 {
		goto A
	}
	aa = Z
B:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
	O = aa
D:
	ck = m.G1
	if ck == 0 {
		goto E
	}
	ab = F
F:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	q = O
H:
	cq = m.G1
	if cq == 0 {
		goto I
	}
	ac = ab
J:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
	aD = ac
L:
	cv = m.G1
	if cv == 0 {
		goto M
	}
	ba = q
	aF = aD
N:
	cC = m.G1
	if cC == 0 {
		goto O
	}
	ad = ba
P:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	bb = ad
R:
	ae = bb
	aG = aF
S:
	cH = m.G1
	if cH == 0 {
		goto T
	}
	j = ae
	G = aG
d:
	cI = m.G1
	if cI == 0 {
		goto U
	}
V:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(h == 5) != 0 {
		goto W
	}
	bq = g
	br = G
	bs = h
X:
	d2 = m.G1
	if d2 == 0 {
		goto Y
	}
	bv = e
	bw = j
	bx = i
Z:
	by = bv
	K = bq
	k = bw
	bz = br
	aT = bx
	bA = bs
aa:
	d6 = m.G1
	if d6 == 0 {
		goto ab
	}
	aU = by
	aV = bz
ac:
	d7 = m.G1
	if d7 == 0 {
		goto ad
	}
	aw = aU
ae:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(bA == 6) != 0 {
		goto af
	}
ag:
	eb = m.G1
	if eb == 0 {
		goto ah
	}
	bC = aw
ai:
	aW = bC
aj:
	ed = m.G1
	if ed == 0 {
		goto ak
	}
	bD = aT
al:
	ax = bD
e:
	ef = m.G1
	if ef == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	bT = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(L)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(L)+4))
	e = bS
	g = bW
	aZ = bT
	a0 = bU
	ay = bV
	goto n
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = E
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(W))) = z
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = D
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 20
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
	h = b3
	goto p
q:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(b5)+232))
	az = a1
	X = base.B2i32(a1 == 0)
	goto r
s:
	if X != 0 {
		aB = X
		goto j
	}
	Y = az
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aA = base.B2i32(a2 == -429938)
	if a2 == -429938 {
		goto ao
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if a3 != 0 {
		Y = a3
		goto an
	}
	aB = aA
j:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b7)+20))
	N = base.B2i32(a5 == 0)
	F = aB
	i = a5
	goto t
ao:
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if a4 != 0 {
		by = e
		K = g
		k = a4
		bz = aA
		aT = ay
		bA = h
		goto aa
	}
	aB = aA
	goto j
u:
	a6 = b8
	goto v
w:
	b9 = m.G1
	a7 = 0
	if base.B2i32(b9 == a7)|base.B2i32(h == a7) != 0 {
		goto ap
	}
	aC = N
aq:
	cc = m.G1
	if cc == 0 {
		ae = aC
		aG = F
		goto S
	}
	a8 = aC
	goto x
ap:
	m.StepsLeft = b - 1
	ca = Fn1678(m, i, 24)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		z = e
		A = g
		B = N
		C = F
		D = i
		E = 0
		goto a
	}
	aC = ca
	goto aq
y:
	ce = *(*int32)(unsafe.Add(a, _consts[38]))
	Z = base.B2i32(ce == 0)
	goto z
A:
	if Z != 0 {
		ba = Z
		aF = F
		goto N
	}
	cg = *(*int32)(unsafe.Add(a, _consts[64]))
	aa = cg
	goto B
C:
	m.StepsLeft = b - 1
	ci = m.T0[aa].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cj = m.G1
	if cj == a9 {
		z = e
		A = g
		B = aa
		C = F
		D = i
		E = a9
		goto a
	}
	O = ci
	goto D
E:
	cl = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(cl) <= 23 {
		goto ar
	}
as:
	bE = *(*int64)(unsafe.Add(a, _consts[66]))
	if bE <= 0 {
		goto f
	}
	bF = base.I64_extend_i32_s(O)
	bG = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	if bE-bF <= bG {
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = 0
f:
	cm = *(*int32)(unsafe.Add(a, _consts[68]))
	ab = cm
	goto F
ar:
	*(*int32)(unsafe.Add(a, _consts[65])) = 24
	goto as
at:
	*(*int32)(unsafe.Add(a, _consts[67])) = 1
	bH = *(*int64)(unsafe.Add(a, _consts[69]))
	if bH == 0 {
		goto f
	}
	if bG < bH-bF {
		goto f
	}
	m.StepsLeft = b
	return 7
G:
	m.StepsLeft = b - 1
	co = m.T0[ab].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		z = e
		A = g
		B = O
		C = ab
		D = i
		E = 2
		goto a
	}
	q = co
	goto H
I:
	if q != 0 {
		cr = *(*int32)(unsafe.Add(a, _consts[36]))
		ac = cr
		goto J
	}
	m.StepsLeft = b
	return 7
K:
	m.StepsLeft = b - 1
	ct = m.T0[ac].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		z = e
		A = g
		B = q
		C = ac
		D = i
		E = 3
		goto a
	}
	aD = ct
	goto L
M:
	cw = 18698088
	cx = *(*int32)(unsafe.Add(a, _consts[53]))
	aE = cx + aD
	*(*int32)(unsafe.Add(a, _consts[53])) = aE
	cy = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(cy) < uint32(aE) {
		goto au
	}
av:
	cz = 18698124
	cA = *(*int32)(unsafe.Add(a, _consts[54]))
	P = cA + 1
	*(*int32)(unsafe.Add(a, _consts[54])) = P
	cB = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(P) <= uint32(cB) {
		j = q
		G = P
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = P
	j = q
	G = P
	goto d
au:
	*(*int32)(unsafe.Add(a, _consts[70])) = aE
	goto av
O:
	cD = *(*int32)(unsafe.Add(a, _consts[68]))
	ad = cD
	goto P
Q:
	m.StepsLeft = b - 1
	cF = m.T0[ad].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		z = e
		A = g
		B = ad
		C = aF
		D = i
		E = 4
		goto a
	}
	bb = cF
	goto R
T:
	if ae != 0 {
		j = ae
		G = aG
		goto d
	}
	m.StepsLeft = b
	return 7
U:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = aY
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aY
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	goto V
W:
	cK = m.G1
	if cK == 2 {
		goto aw
	}
	bc = l
	bd = l
	c = e
	d = -429938
	be = l
	Q = 1180
	af = j
ax:
	cW = m.G1
	if cW == 2 {
		goto ay
	}
	n = l
az:
	c3 = m.G1
	if c3 == 0 {
		goto aA
	}
	aH = bc
	aI = bd
	R = be
aB:
	c4 = m.G1
	if c4 == 0 {
		goto aC
	}
	S = aH
	o = aI
aD:
	c8 = m.G1
	if o != 0 {
		goto aE
	}
	bk = 1
aF:
	if bk != 0 {
		goto aG
	}
	bm = S
aH:
	dd = m.G1
	if dd == 0 {
		goto aI
	}
	ag = bm
aJ:
	df = m.G1
	if df == 0 {
		goto aK
	}
	ah = ag
aL:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(n == 1) != 0 {
		goto aM
	}
	I = ah
aN:
	dk = m.G1
	if dk == 0 {
		goto aO
	}
	T = o
aP:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(n == 2) != 0 {
		goto aQ
	}
	p = I
aR:
	dq = m.G1
	if dq == 0 {
		goto aS
	}
	ai = T
aT:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(n == 3) != 0 {
		goto aU
	}
	aK = ai
aV:
	dv = m.G1
	if dv == 0 {
		goto aW
	}
	bo = p
	aM = aK
aX:
	dC = m.G1
	if dC == 0 {
		goto aY
	}
	aj = bo
aZ:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(n == 4) != 0 {
		goto a0
	}
	bp = aj
a1:
	ak = bp
	aN = aM
a2:
	dH = m.G1
	if dH|ak == 0 {
		aq = ak
		ar = aN
		as = c
		at = d
		goto g
	}
	f = ak
	aO = aN
k:
	dI = m.G1
	if dI == 0 {
		goto a3
	}
	s = f
	V = aO
l:
	dK = m.G1
	if dK == 0 {
		goto a4
	}
	al = c
	am = d
a5:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(n == 5) != 0 {
		goto a6
	}
a7:
	J = s
	an = V
	ao = al
	ap = am
h:
	dO = m.G1
	if dO == 0 {
		goto a8
	}
	aq = J
	ar = an
	as = ao
	at = ap
g:
	dP = m.G1
	if dP|Q == 0 {
		goto c
	}
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(n == 6) != 0 {
		goto a9
	}
c:
	d1 = m.G1
	if d1 == 1 {
		z = e
		A = g
		B = j
		C = G
		D = i
		E = 5
		goto a
	}
	bq = g
	br = G
	bs = h
	goto X
aw:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 28
	cO = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bc = cV
	bd = cR
	c = cP
	d = cT
	be = cS
	Q = cQ
	af = cU
	goto ax
b:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = x
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(y))) = v
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = R
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 28
	goto c
ay:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	n = c2
	goto az
aA:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+232))
	aH = bg
	aI = base.B2i32(bg == 0)
	R = bf
	goto aB
aC:
	if aI == 0 {
		goto ba
	}
bb:
	bj = *(*int32)(unsafe.Add(a, uint32(R)))
	S = bj
	o = base.B2i32(bj == 0)
	goto aD
ba:
	bh = base.B2i32(d < 0)
	H = aH
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if d == c5 {
		goto bd
	}
be:
	bi = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if bi != 0 {
		H = bi
		goto bc
	}
	goto bb
bd:
	if d < 0 {
		s = H
		V = bh
		goto l
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(H)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if c6 == c7 {
		s = H
		V = bh
		goto l
	}
	goto be
aE:
	bk = c8
	goto aF
aG:
	c9 = m.G1
	bl = 0
	if base.B2i32(c9 == bl)|base.B2i32(n == bl) != 0 {
		goto bf
	}
	aJ = S
bg:
	dc = m.G1
	if dc == 0 {
		ak = aJ
		aN = o
		goto a2
	}
	bm = aJ
	goto aH
bf:
	m.StepsLeft = b - 1
	da = Fn1678(m, S, 20)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		t = S
		u = o
		v = c
		w = d
		x = 0
		goto b
	}
	aJ = da
	goto bg
aI:
	de = *(*int32)(unsafe.Add(a, _consts[38]))
	ag = base.B2i32(de == 0)
	goto aJ
aK:
	if ag != 0 {
		bo = ag
		aM = o
		goto aX
	}
	dg = *(*int32)(unsafe.Add(a, _consts[64]))
	ah = dg
	goto aL
aM:
	m.StepsLeft = b - 1
	di = m.T0[ah].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dj = m.G1
	if dj == bn {
		t = ah
		u = o
		v = c
		w = d
		x = bn
		goto b
	}
	I = di
	goto aN
aO:
	dl = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(dl) <= 19 {
		goto bh
	}
bi:
	bI = *(*int64)(unsafe.Add(a, _consts[66]))
	if bI <= 0 {
		goto i
	}
	bJ = base.I64_extend_i32_s(I)
	bK = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	if bI-bJ <= bK {
		goto bj
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = 0
i:
	dm = *(*int32)(unsafe.Add(a, _consts[68]))
	T = dm
	goto aP
bh:
	*(*int32)(unsafe.Add(a, _consts[65])) = 20
	goto bi
bj:
	*(*int32)(unsafe.Add(a, _consts[67])) = 1
	bL = *(*int64)(unsafe.Add(a, _consts[69]))
	if bL == 0 {
		goto i
	}
	if bK < bL-bJ {
		goto i
	}
	aq = I
	ar = o
	as = c
	at = d
	goto g
aQ:
	m.StepsLeft = b - 1
	do = m.T0[T].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		t = I
		u = T
		v = c
		w = d
		x = 2
		goto b
	}
	p = do
	goto aR
aS:
	if p == 0 {
		aq = p
		ar = T
		as = c
		at = d
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, _consts[36]))
	ai = dr
	goto aT
aU:
	m.StepsLeft = b - 1
	dt = m.T0[ai].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		t = p
		u = ai
		v = c
		w = d
		x = 3
		goto b
	}
	aK = dt
	goto aV
aW:
	dw = 18698088
	dx = *(*int32)(unsafe.Add(a, _consts[53]))
	aL = dx + aK
	*(*int32)(unsafe.Add(a, _consts[53])) = aL
	dy = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(dy) < uint32(aL) {
		goto bk
	}
bl:
	dz = 18698124
	dA = *(*int32)(unsafe.Add(a, _consts[54]))
	U = dA + 1
	*(*int32)(unsafe.Add(a, _consts[54])) = U
	dB = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(U) <= uint32(dB) {
		f = p
		aO = U
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = U
	f = p
	aO = U
	goto k
bk:
	*(*int32)(unsafe.Add(a, _consts[70])) = aL
	goto bl
aY:
	dD = *(*int32)(unsafe.Add(a, _consts[68]))
	aj = dD
	goto aZ
a0:
	m.StepsLeft = b - 1
	dF = m.T0[aj].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		t = aj
		u = aM
		v = c
		w = d
		x = 4
		goto b
	}
	bp = dF
	goto a1
a3:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(f))) = bM
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(R)+232))
	*(*int32)(unsafe.Add(a, uint32(R)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aQ
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dJ != 0 {
		J = f
		an = aP
		ao = c
		ap = aQ
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1
	J = f
	an = aP
	ao = c
	ap = aQ
	goto h
a4:
	aR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aR == 0 {
		J = s
		an = V
		ao = c
		ap = aR
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, uint32(s)+8))
	al = dL
	am = aR
	goto a5
a6:
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, al)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		t = s
		u = V
		v = al
		w = am
		x = 5
		goto b
	}
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = af
	goto c
a9:
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, af)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		t = aq
		u = ar
		v = as
		w = at
		x = 6
		goto b
	}
	goto c
Y:
	au = 7
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(d3)+232))
	if bt == 0 {
		ax = au
		goto e
	}
	av = bt
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if d4 == -429938 {
		goto bn
	}
	bu = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if bu != 0 {
		av = bu
		goto bm
	}
	ax = au
	goto e
bn:
	aS = *(*int32)(unsafe.Add(a, uint32(av)+8))
	d5 = base.B2i32(aS == 0)
	if aS == 0 {
		ax = au
		goto e
	}
	bv = d5
	bw = aS
	bx = au
	goto Z
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aU = bB
	aV = base.B2i32(bB < 4)
	goto ac
ad:
	if aV != 0 {
		aW = aU
		goto aj
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aw = d8
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2216(m, aw)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		z = aw
		A = K
		B = k
		C = aV
		D = aT
		E = 6
		goto a
	}
	goto ag
ah:
	ep = *(*int64)(unsafe.Add(a, uint32(k)+12))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ep
	ec = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ec
	bC = 3
	goto ai
ak:
	aX = 1
	*(*uint16)(unsafe.Add(a, uint32(K)+38)) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aW + aX
	ee = *(*int32)(unsafe.Add(a, uint32(K)+24))
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = ee + aX
	*(*int32)(unsafe.Add(a, uint32(k+aW<<2+8))) = K
	bD = 0
	goto al
am:
	m.StepsLeft = b
	return ax
}
func Fn2642(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, eY, eZ, e0, e1, e2, d, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ff, k, cs, I, aw, ct, bm, ax, bn, cu, ag, ah, J int32
	var cv, fg, fh, fi, fj, fk, fl, fm, j, fn, bo, fo, fp, cw, cx, bp int32
	var a3, ay, bq, fq, cy, fr, fs, cz, br, ft, cA, cB, fu, fv, cC, cD int32
	var g, fw, cE, cF, bs, ai, al, fx, cG, fy, fz, cH, fA, cI, cJ, bt int32
	var bu, bv, fB, fC, fD, fE, fF, fG, cK, fH, fI, a4, a5, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, cL, fR, fS, cM, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, cN, f1, f2, f3, bw, cO, f4, cP, aJ, c, f5, bx, cQ, cR, by int32
	var az, aK, f6, cS, f7, f8, cT, bz, f9, cU, ga, gb, cV, cW, h, gc int32
	var gd, a6, ge, cX, gf, cY, gg, gh, gi, cZ, c0, V, am, bA, gj, c1 int32
	var gk, gl, c2, aL, c3, c4, c5, c6, bB, bC, bD, bE, gm, gn, gp, gq int32
	var gr, gs, c7, gt, gu, a7, a8, gv, gw, gx, gy, gz, gA, gB, gC, c8 int32
	var gD, gE, c9, gF, gG, gH, gI, gJ, gK, gL, gM, da, gN, gO, gP, bF int32
	var gQ, db, aM, aN, aO, f, gR, bG, dc, dd, aA, a9, ba, gS, de, df int32
	var gT, dg, dh, bH, bI, gU, di, gV, gW, dj, dk, aB, R, gX, dl, dm int32
	var W, an, bJ, gY, dn, gZ, g0, do, aP, dp, dq, dr, ds, bK, bL, bM int32
	var bN, g1, g2, g3, g4, g5, g6, dt, g7, g8, bb, bc, g9, ha, hb, hc int32
	var hd, he, hf, hg, du, hh, hi, dv, hj, hk, hl, hm, hn, ho, hp, hq int32
	var dw, hr, hs, ht, bO, hu, dx, aQ, aR, ao, i, hv, dy, hw, hx, bd int32
	var aC, hy, hz, dz, hA, hB, dA, hC, aD, hD, dB, be, hE, hF, hG, aS int32
	var hH, dC, hI, dD, hJ, hK, hL, hM, hN, dE, hO, hP, aE, bP, hQ, hR int32
	var hS, hT, hU, hV, hW, bQ, hX, hY, dF, hZ, aT, dG, dH, h0, dI, h1 int32
	var h2, h3, h4, h5, bR, h6, dJ, h7, X, bS, h8, h9, ia, ib, dK, ic int32
	var dL, bT, id, dM, ie, ig, dN, dO, aU, ih, dP, dQ, dR, dS, ii, ij int32
	var ik, il, im, in, dT, io, ip, iq, ir, is, it, dU, dV, bf, bg, bU int32
	var iu, dW, dX, ap, dY, dZ, Y, aa, d0, iv, d1, d2, iw, bh, aq, aj int32
	var ix, bV, bW, d3, iy, iz, d4, bX, d5, d6, bY, iA, aV, iB, iC, bi int32
	var iD, d7, iE, iF, bZ, iG, ar, iH, b0, b1, aW, b2, iI, iJ, iK, aX int32
	var iL, d8, iM, d9, iN, iO, iP, iQ, iR, ea, iS, iT, aF, b3, iU, iV int32
	var iW, iX, iY, iZ, i0, b4, i1, i2, eb, i3, aY, ec, ed, i4, ee, i5 int32
	var i6, i7, i8, i9, b5, ja, ef, jb, Z, b6, jc, jd, je, jf, eg, jg int32
	var eh, b7, jh, ei, ji, jj, ej, ek, aZ, jk, el, em, en, eo, jl, jm int32
	var jn, jo, jp, jq, ep, jr, js, jt, ju, b8, b9, ca, jv, jw, jx, cb int32
	var cc, cd, jy, eq, er, ce, bj, jz, es, et, cf, eu, cg, ch, ci, jA int32
	var ev, ew, cj, ex, ey, a0, ez, eA, jB, eB, eC, jC, ck, jD, eD, jE int32
	var l, n, o, p, q, r, s, t, u, v, w, x, y, jF, jG, jH int32
	var jI, jJ, jK, e, jL, jM, jN int32
	var ae, jO, jP, jQ, jR, jS, jT, jU, jV, jW, S, K, T, ab, L, N int64
	var O, P, Q, aG, eE, eF, eG, eH, ak, as, at, au, av, ac, cl, af int64
	var a1, eI, eJ, jX, a2, ad, aH, cm, cn, co, eK, eL, eM, eN, cp, aI int64
	var cq, eO, eP, bk, eQ, bl, eR, eS, eT, eU, eV, eW, cr, eX, z, A int64
	var B, C, D, E, F, G, H int64
	U = 0
	ae = 0
	eY = m.G1
	if eY == 2 {
		goto o
	}
	k = l0
	cs = l1
	I = l2
	aw = U
	ct = U
	bm = U
	ax = U
	bn = U
	cu = U
	ag = U
	ah = U
	J = U
	cv = U
	S = ae
	K = ae
	T = ae
	ab = ae
	L = ae
	N = ae
	O = ae
	P = ae
	Q = ae
p:
	fg = m.G1
	if fg == 2 {
		goto q
	}
	j = U
r:
	fn = m.G1
	if fn == 0 {
		goto s
	}
	bp = cs
	a3 = ct
	ay = cu
	bq = cv
t:
	fq = m.G1
	if fq == 0 {
		goto u
	}
	br = bp
v:
	ft = m.G1
	cA = 0
	if base.B2i32(ft == cA)|base.B2i32(j == cA) != 0 {
		goto w
	}
	cC = ay
x:
	cD = br
	g = cC
y:
	fw = m.G1
	if fw == 0 {
		goto z
	}
	bs = cD
	ai = a3
	al = bm
A:
	fx = m.G1
	if fx == 0 {
		goto B
	}
	bu = bs
	bv = bn
C:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(j == 1) != 0 {
		goto D
	}
	cP = bv
E:
	aJ = bu
	c = cP
e:
	f5 = m.G1
	if f5 == 0 {
		goto F
	}
	by = aJ
	az = ai
	aK = al
G:
	f6 = m.G1
	if f6 == 0 {
		goto H
	}
	bz = by
I:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(j == 2) != 0 {
		goto J
	}
	cV = az
K:
	cW = bz
	h = cV
L:
	gc = m.G1
	if gc == 0 {
		goto M
	}
	a6 = cW
N:
	ge = m.G1
	if a6 != 0 {
		goto O
	}
	cX = 1
P:
	if cX != 0 {
		goto Q
	}
R:
	gi = m.G1
	if gi == 0 {
		goto S
	}
	V = a6
	am = aw
	bA = ax
T:
	gj = m.G1
	if gj == 0 {
		goto U
	}
	bC = am
	bD = aK
	bE = bA
V:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(j == 4) != 0 {
		goto W
	}
	db = bD
X:
	aM = V
	aN = bC
	aO = bE
	f = db
f:
	gR = m.G1
	if gR == 0 {
		goto Y
	}
	aA = aM
	a9 = aN
	ba = aO
Z:
	gS = m.G1
	if gS == 0 {
		goto aa
	}
	bH = a9
	bI = ba
ab:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(j == 5) != 0 {
		goto ac
	}
	dj = ah
ad:
	dk = bH
	aB = bI
	R = dj
ae:
	gX = m.G1
	if gX == 0 {
		goto af
	}
	W = aA
	an = I
	bJ = dk
ag:
	gY = m.G1
	if gY == 0 {
		goto ah
	}
	bL = an
	bM = bJ
	bN = ag
ai:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(j == 6) != 0 {
		goto aj
	}
	dx = bN
ak:
	aQ = W
	aR = bL
	ao = bM
	i = dx
g:
	hv = m.G1
	if hv == 0 {
		goto al
	}
	bd = aQ
	aC = aR
am:
	hy = m.G1
	if hy == 0 {
		goto an
	}
ao:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(j == 7) != 0 {
		goto ap
	}
	dA = k
aq:
	hC = m.G1
	if hC == 0 {
		goto ar
	}
	aD = dA
as:
	hD = m.G1
	if hD == 0 {
		goto at
	}
	be = bd
	aG = ab
au:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(j == 8) != 0 {
		goto av
	}
	aS = ao
aw:
	hH = m.G1
	if aS != 0 {
		goto ax
	}
	dC = 1
ay:
	if dC != 0 {
		goto az
	}
aA:
	it = m.G1
	if it == 0 {
		goto aB
	}
	bf = be
	bg = aC
	bU = aB
aC:
	iu = m.G1
	if iu == 0 {
		goto aD
	}
	dX = bf
	eG = S
	eH = T
	ak = L
	as = N
	at = O
	au = P
	av = Q
aE:
	ap = aD
	dY = dX
	dZ = bg
	Y = aS
	aa = bU
	d0 = J
	ac = eG
	cl = K
	af = eH
	a1 = aG
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iv = m.G1
	if iv == 0 {
		goto aG
	}
	bh = dY
	aq = dZ
	aj = d0
aH:
	ix = m.G1
	if ix == 0 {
		goto aI
	}
	bY = bh
aJ:
	iA = m.G1
	if iA == 0 {
		goto aK
	}
	aV = bY
	a2 = cl
	ad = a1
aL:
	iB = m.G1
	if iB == 0 {
		goto aM
	}
	bi = ap
aN:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(j == 10) != 0 {
		goto aO
	}
	bZ = bi
aP:
	iG = m.G1
	if iG == 0 {
		b8 = bZ
		b9 = aV
		ca = aq
		cm = a2
		goto aQ
	}
	ar = bZ
aR:
	iH = m.G1
	if iH == 0 {
		goto aS
	}
	aW = aV
	b2 = aq
	aH = a2
aT:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(j == 11) != 0 {
		goto aU
	}
	aX = b2
aV:
	iL = m.G1
	if aX != 0 {
		goto aW
	}
	d8 = 1
aX:
	if d8 == 0 {
		er = ar
		ce = aW
		bj = aX
		eK = aH
		eL = ad
		goto aY
	}
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(j == 12) != 0 {
		goto aZ
	}
a0:
	b8 = ar
	b9 = aW
	ca = aX
	cm = aH
aQ:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(j == 13) != 0 {
		goto a1
	}
a2:
	jx = m.G1
	if jx == 0 {
		goto b
	}
	cb = b8
	cc = b9
	cd = ca
	cn = cm
	co = ad
k:
	jy = m.G1
	if jy != 0 {
		goto a3
	}
	eq = Y
a4:
	er = cb
	ce = cc
	bj = eq
	eK = cn
	eL = co
aY:
	jz = m.G1
	if jz == 0 {
		goto a5
	}
	es = Y
	et = aa
	eM = ac
	eN = eK
a6:
	cf = er
	eu = ce
	cg = bj
	ch = es
	ci = et
	cp = eM
	aI = eN
	cq = eL
a7:
	jA = m.G1
	if jA == 0 {
		goto a8
	}
	ew = eu
	eP = af
a9:
	cj = cf
	ex = ew
	ey = cg
	a0 = ch
	ez = ci
	eA = aj
	bk = cp
	eQ = aI
	bl = eP
	eR = cq
	eS = ak
	eT = as
	eU = at
	eV = au
	eW = av
ba:
	jB = m.G1
	if jB == 0 {
		goto bb
	}
	ck = ey
	eX = eQ
bc:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(j == 14) != 0 {
		goto bd
	}
b:
	m.StepsLeft = b
	return
o:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 124
	e2 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)))
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fa = *(*int32)(unsafe.Add(a, uint32(d)+32))
	fb = *(*int32)(unsafe.Add(a, uint32(d)+36))
	jO = *(*int64)(unsafe.Add(a, uint32(d)+40))
	jP = *(*int64)(unsafe.Add(a, uint32(d)+48))
	jQ = *(*int64)(unsafe.Add(a, uint32(d)+56))
	jR = *(*int64)(unsafe.Add(a, uint32(d)+64))
	fc = *(*int32)(unsafe.Add(a, uint32(d)+72))
	fd = *(*int32)(unsafe.Add(a, uint32(d)+76))
	fe = *(*int32)(unsafe.Add(a, uint32(d)+80))
	jS = *(*int64)(unsafe.Add(a, uint32(d)+84))
	jT = *(*int64)(unsafe.Add(a, uint32(d)+92))
	jU = *(*int64)(unsafe.Add(a, uint32(d)+100))
	jV = *(*int64)(unsafe.Add(a, uint32(d)+108))
	jW = *(*int64)(unsafe.Add(a, uint32(d)+116))
	ff = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = e3
	cs = ff
	I = e4
	aw = e5
	ct = e6
	bm = e7
	ax = e8
	bn = e9
	cu = fa
	ag = fb
	ah = fc
	J = fd
	cv = fe
	S = jO
	K = jP
	T = jQ
	ab = jR
	L = jS
	N = jT
	O = jU
	P = jV
	Q = jW
	goto p
a:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = y
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 4
	jK = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = bq
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = D
	*(*int64)(unsafe.Add(a, uint32(e)+92)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+100)) = F
	*(*int64)(unsafe.Add(a, uint32(e)+108)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+116)) = H
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 124
	m.StepsLeft = b
	return
q:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	j = fm
	goto r
s:
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if bo == 0 {
		goto b
	}
	fo = *(*int32)(unsafe.Add(a, uint32(k)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+20))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(bo)+16)))
	cx = 514
	bp = base.B2i32(cw&cx != cx)
	a3 = cw
	ay = bo
	bq = fp
	goto t
u:
	if bp != 0 {
		goto be
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+18)))
	fr = base.B2i32(cy != 1)
	if cy == 1 {
		fs = *(*int32)(unsafe.Add(a, uint32(ay)+8))
		cD = fr
		g = fs
		goto y
	}
be:
	cz = a3 & 1
	if cz != 0 {
		goto b
	}
	br = cz
	goto v
w:
	cB = 1
	m.StepsLeft = b - 1
	fu = Fn1671(m, ay, cB)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == cB {
		l = k
		n = br
		o = I
		p = aw
		q = a3
		r = bm
		s = ax
		t = bn
		u = ay
		v = ag
		w = ah
		x = J
		z = S
		A = K
		B = T
		C = ab
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 0
		goto a
	}
	cC = fu
	goto x
z:
	if g == 0 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(I)))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(cE)+16)))
	bs = base.B2i32(cF&2 == 0)
	ai = cE
	al = cF
	goto A
B:
	if bs != 0 {
		goto bf
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+18)))
	fy = base.B2i32(cG != 1)
	if cG == 1 {
		fz = *(*int32)(unsafe.Add(a, uint32(ai)+12))
		aJ = fy
		c = fz
		goto e
	}
bf:
	if al&16 != 0 {
		goto bg
	}
	cJ = 0
	bt = al & 1
	if bt != 0 {
		aJ = bt
		c = cJ
		goto e
	}
	bu = bt
	bv = cJ
	goto C
bg:
	cH = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fA = base.B2i32(al&1024 == 0)
	if al&1024 == 0 {
		aJ = fA
		c = cH
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	aJ = cI
	c = cH + cI
	goto e
D:
	fC = m.G1
	if fC == 2 {
		goto bh
	}
	a4 = ai
	a5 = 1
bi:
	fJ = m.G1
	fK = m.G1
	if fK == 2 {
		goto bj
	}
	cL = 0
bk:
	if base.B2i32(fJ == 0)|base.B2i32(cL == 0) != 0 {
		goto bl
	}
	cM = a5
bm:
	fT = m.G1
	if fT == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cO = 1
	f4 = m.G1
	if f4 == cO {
		l = k
		n = bu
		o = I
		p = aw
		q = ai
		r = al
		s = ax
		t = bv
		u = g
		v = ag
		w = ah
		x = J
		z = S
		A = K
		B = T
		C = ab
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = cO
		goto a
	}
	cP = bw
	goto E
bh:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 8
	fG = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(cK)))
	fI = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	a4 = fH
	a5 = fI
	goto bi
bo:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = a4
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = a5
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 8
	bw = 0
	goto h
bj:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	cL = fQ
	goto bk
bl:
	m.StepsLeft = b - 1
	fR = Fn1671(m, a4, a5)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		goto bo
	}
	cM = fR
	goto bm
bn:
	if cM != 0 {
		fU = *(*int32)(unsafe.Add(a, uint32(a4)+12))
		bw = fU
		goto h
	}
	bw = 0
	goto h
F:
	bx = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if bx == 0 {
		goto b
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+16)))
	cR = 514
	by = base.B2i32(cQ&cR != cR)
	az = bx
	aK = cQ
	goto G
H:
	if by != 0 {
		goto bp
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(az)+18)))
	f7 = base.B2i32(cS != 1)
	if cS == 1 {
		f8 = *(*int32)(unsafe.Add(a, uint32(az)+8))
		cW = f7
		h = f8
		goto L
	}
bp:
	cT = aK & 1
	if cT != 0 {
		goto b
	}
	bz = cT
	goto I
J:
	cU = 1
	m.StepsLeft = b - 1
	ga = Fn1671(m, az, cU)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == cU {
		l = k
		n = bz
		o = I
		p = aw
		q = az
		r = aK
		s = ax
		t = c
		u = g
		v = ag
		w = ah
		x = J
		z = S
		A = K
		B = T
		C = ab
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 2
		goto a
	}
	cV = ga
	goto K
M:
	if h == 0 {
		goto b
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	a6 = gd
	goto N
O:
	cX = ge
	goto P
Q:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(j == 3) != 0 {
		goto bq
	}
br:
	gh = m.G1
	if gh == 0 {
		goto bs
	}
	goto R
bq:
	cY = 1
	m.StepsLeft = b - 1
	Fn1794(m, k, g, c, cY, -1)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == cY {
		l = k
		n = a6
		o = I
		p = aw
		q = h
		r = aK
		s = ax
		t = c
		u = g
		v = ag
		w = ah
		x = J
		z = S
		A = K
		B = T
		C = ab
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 3
		goto a
	}
	goto br
bs:
	m.StepsLeft = b
	return
S:
	cZ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ)+16)))
	V = cZ
	am = c0
	bA = base.B2i32(c0&2 == 0)
	goto T
U:
	if bA != 0 {
		goto bt
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+18)))
	gk = base.B2i32(c1 != 1)
	if c1 == 1 {
		gl = *(*int32)(unsafe.Add(a, uint32(V)+12))
		aM = V
		aN = am
		aO = gk
		f = gl
		goto f
	}
bt:
	c2 = 0
	aL = base.B2i32(am&16 == c2)
	if aL == c2 {
		goto bu
	}
	c6 = 0
	bB = am & 1
	if bB != 0 {
		aM = V
		aN = bB
		aO = aL
		f = c6
		goto f
	}
	bC = bB
	bD = c6
	bE = aL
	goto V
bu:
	c3 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	c4 = base.B2i32(am&1024 == 0)
	if am&1024 == 0 {
		aM = V
		aN = c4
		aO = aL
		f = c3
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(V)))
	aM = c5
	aN = c4
	aO = aL
	f = c3 + c5
	goto f
W:
	gn = m.G1
	if gn == 2 {
		goto bv
	}
	a7 = V
	a8 = 1
bw:
	gv = m.G1
	gw = m.G1
	if gw == 2 {
		goto bx
	}
	c8 = 0
by:
	if base.B2i32(gv == 0)|base.B2i32(c8 == 0) != 0 {
		goto bz
	}
	c9 = a8
bA:
	gF = m.G1
	if gF == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gQ = m.G1
	if gQ == 1 {
		l = k
		n = V
		o = I
		p = bC
		q = h
		r = bD
		s = bE
		t = c
		u = g
		v = ag
		w = ah
		x = J
		z = S
		A = K
		B = T
		C = ab
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 4
		goto a
	}
	db = bF
	goto X
bv:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 8
	gs = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(c7)))
	gu = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	a7 = gt
	a8 = gu
	goto bw
bC:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = 0
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(da))) = a7
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = a8
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 8
	bF = 0
	goto i
bx:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	c8 = gC
	goto by
bz:
	m.StepsLeft = b - 1
	gD = Fn1671(m, a7, a8)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		goto bC
	}
	c9 = gD
	goto bA
bB:
	if c9 != 0 {
		gG = *(*int32)(unsafe.Add(a, uint32(a7)+12))
		bF = gG
		goto i
	}
	bF = 0
	goto i
Y:
	bG = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if bG == 0 {
		goto b
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(bG)+16)))
	dd = 514
	aA = bG
	a9 = dc
	ba = base.B2i32(dc&dd != dd)
	goto Z
aa:
	if ba != 0 {
		dg = ba
		goto l
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+18)))
	df = base.B2i32(de != 1)
	if de != 1 {
		dg = df
		goto l
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	dk = a9
	aB = df
	R = gT
	goto ae
l:
	dh = a9 & 1
	if dh != 0 {
		goto b
	}
	bH = dh
	bI = dg
	goto ab
ac:
	di = 1
	m.StepsLeft = b - 1
	gV = Fn1671(m, aA, di)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == di {
		l = k
		n = aA
		o = I
		p = bH
		q = h
		r = f
		s = bI
		t = c
		u = g
		v = ag
		w = ah
		x = J
		z = S
		A = K
		B = T
		C = ab
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 5
		goto a
	}
	dj = gV
	goto ad
af:
	if R == 0 {
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(dl)+16)))
	W = dl
	an = dm
	bJ = base.B2i32(dm&2 == 0)
	goto ag
ah:
	if bJ != 0 {
		goto bD
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(W)+18)))
	gZ = base.B2i32(dn != 1)
	if dn == 1 {
		g0 = *(*int32)(unsafe.Add(a, uint32(W)+12))
		aQ = W
		aR = an
		ao = gZ
		i = g0
		goto g
	}
bD:
	do = 0
	aP = base.B2i32(an&16 == do)
	if aP == do {
		goto bE
	}
	ds = 0
	bK = an & 1
	if bK != 0 {
		aQ = W
		aR = bK
		ao = aP
		i = ds
		goto g
	}
	bL = bK
	bM = aP
	bN = ds
	goto ai
bE:
	dp = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dq = base.B2i32(an&1024 == 0)
	if an&1024 == 0 {
		aQ = W
		aR = dq
		ao = aP
		i = dp
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(W)))
	aQ = dr
	aR = dq
	ao = aP
	i = dp + dr
	goto g
aj:
	g2 = m.G1
	if g2 == 2 {
		goto bF
	}
	bb = W
	bc = 1
bG:
	g9 = m.G1
	ha = m.G1
	if ha == 2 {
		goto bH
	}
	du = 0
bI:
	if base.B2i32(g9 == 0)|base.B2i32(du == 0) != 0 {
		goto bJ
	}
	dv = bc
bK:
	hj = m.G1
	if hj == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hu = m.G1
	if hu == 1 {
		l = k
		n = W
		o = bL
		p = bM
		q = h
		r = f
		s = aB
		t = c
		u = g
		v = bN
		w = R
		x = J
		z = S
		A = K
		B = T
		C = ab
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 6
		goto a
	}
	dx = bO
	goto ak
bF:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 8
	g6 = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(dt)))
	g8 = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	bb = g7
	bc = g8
	goto bG
bM:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = 0
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bb
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = bc
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 8
	bO = 0
	goto j
bH:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	du = hg
	goto bI
bJ:
	m.StepsLeft = b - 1
	hh = Fn1671(m, bb, bc)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		goto bM
	}
	dv = hh
	goto bK
bL:
	if dv != 0 {
		hk = *(*int32)(unsafe.Add(a, uint32(bb)+12))
		bO = hk
		goto j
	}
	bO = 0
	goto j
al:
	dy = *(*int32)(unsafe.Add(a, uint32(k)))
	hw = *(*int32)(unsafe.Add(a, uint32(dy)+20))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+128))
	bd = base.B2i32(c < hx)
	aC = dy
	goto am
an:
	if bd != 0 {
		aD = k
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 18
	goto ao
ap:
	dz = 1
	m.StepsLeft = b - 1
	hA = Fn1723(m, aC, 16862548, -1, dz, 0)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == dz {
		l = k
		n = bd
		o = aC
		p = ao
		q = h
		r = f
		s = aB
		t = c
		u = g
		v = i
		w = R
		x = J
		z = S
		A = K
		B = T
		C = ab
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 7
		goto a
	}
	dA = hA
	goto aq
ar:
	m.StepsLeft = b
	return
at:
	dB = c + 1
	be = dB
	aG = base.I64_extend_i32_s(dB)
	goto au
av:
	m.StepsLeft = b - 1
	hF = Fn1663(m, aG)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		l = aD
		n = be
		o = aC
		p = ao
		q = h
		r = f
		s = aB
		t = c
		u = g
		v = i
		w = R
		x = J
		z = S
		A = K
		B = T
		C = aG
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 8
		goto a
	}
	aS = hF
	goto aw
ax:
	dC = hH
	goto ay
az:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(j == 9) != 0 {
		goto bN
	}
bO:
	is = m.G1
	if is == 0 {
		goto bP
	}
	goto aA
bN:
	dD = 0
	hJ = m.G1
	if hJ == 2 {
		goto bQ
	}
	aE = aD
	bP = dD
bR:
	hQ = m.G1
	if hQ == 2 {
		goto bS
	}
	bQ = dD
bT:
	hX = m.G1
	hY = m.G1
	if hY != 0 {
		goto bU
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aE)))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+17)))
	aT = dF
	dG = base.B2i32(hZ&144 == 0)
bV:
	if dG != 0 {
		goto bW
	}
	dH = 1
bX:
	if dH != 0 {
		goto bY
	}
bZ:
	h4 = m.G1
	if h4 == 0 {
		goto b0
	}
b1:
	bR = aT
b2:
	h6 = m.G1
	if h6 == 0 {
		goto b3
	}
	X = aE
	bS = bR
b4:
	h8 = m.G1
	if h8 == 0 {
		goto b5
	}
	bT = bS
b6:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(bQ == 1) != 0 {
		goto b7
	}
b8:
	ig = m.G1
	if ig == 0 {
		goto b9
	}
c:
	ir = m.G1
	if ir == 1 {
		l = aD
		n = be
		o = aC
		p = aS
		q = h
		r = f
		s = aB
		t = c
		u = g
		v = i
		w = R
		x = J
		z = S
		A = K
		B = T
		C = aG
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 9
		goto a
	}
	goto bO
bQ:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 8
	hN = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = *(*int32)(unsafe.Add(a, uint32(dE)))
	hP = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	aE = hO
	bP = hP
	goto bR
m:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = dS
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dQ
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = dR
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 8
	goto c
bS:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	bQ = hW
	goto bT
bU:
	aT = bP
	dG = bP
	goto bV
bW:
	dH = hX
	goto bX
bY:
	h0 = m.G1
	dI = 0
	if base.B2i32(h0 == dI)|base.B2i32(bQ == dI) != 0 {
		goto ca
	}
cb:
	h2 = m.G1
	if h2 == 0 {
		goto cc
	}
	goto bZ
ca:
	m.StepsLeft = b - 1
	Fn1724(m, aT)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		dQ = aE
		dR = aT
		dS = 0
		goto m
	}
	goto cb
cc:
	h3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	bR = h3
	goto b2
b0:
	h5 = 1
	*(*uint16)(unsafe.Add(a, uint32(aT)+16)) = uint16(h5)
	goto b1
b3:
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = 7
	dJ = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+83)))
	X = dJ
	bS = h7
	goto b4
b5:
	if bS != 0 {
		goto c
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+84)))
	if h9 != 0 {
		goto c
	}
	ia = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+83)) = uint8(ia)
	ib = *(*int32)(unsafe.Add(a, uint32(X)+220))
	if 0 < ib {
		goto cd
	}
ce:
	dK = 0
	*(*uint16)(unsafe.Add(a, uint32(X)+332)) = uint16(dK)
	ic = *(*int32)(unsafe.Add(a, uint32(X)+328))
	*(*int32)(unsafe.Add(a, uint32(X)+328)) = ic + 1
	dL = *(*int32)(unsafe.Add(a, uint32(X)+288))
	if dL == dK {
		goto c
	}
	bT = dL
	goto b6
cd:
	*(*int32)(unsafe.Add(a, uint32(X)+320)) = 1
	goto ce
b7:
	m.StepsLeft = b - 1
	Fn1719(m, bT, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	dM = 1
	ie = m.G1
	if ie == dM {
		dQ = X
		dR = bT
		dS = dM
		goto m
	}
	goto b8
b9:
	dN = *(*int32)(unsafe.Add(a, uint32(X)+288))
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = 7
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+164))
	if dO == 0 {
		goto c
	}
	aU = dO
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = 7
	ih = *(*int32)(unsafe.Add(a, uint32(aU)+40))
	*(*int32)(unsafe.Add(a, uint32(aU)+40)) = ih + 1
	dP = *(*int32)(unsafe.Add(a, uint32(aU)+164))
	if dP != 0 {
		aU = dP
		goto cf
	}
	goto c
bP:
	m.StepsLeft = b
	return
aB:
	dU = 0
	dV = c - f
	bf = base.B2i32(dU <= dV)
	bg = dV
	bU = dU
	goto aC
aD:
	if bf != 0 {
		dW = i - f
		eF = 0
		dX = dW
		eG = eF
		eH = eF
		ak = base.I64_extend_i32_s(bg)
		as = base.I64_extend_i32_s(f - 1)
		at = base.I64_extend_i32_s(c ^ -1)
		au = base.I64_extend_i32_u(dW)
		av = base.I64_extend_i32_u(i)
		goto aE
	}
	eE = 0
	cj = aD
	ex = bf
	ey = bg
	a0 = aS
	ez = bU
	eA = J
	bk = eE
	eQ = K
	bl = eE
	eR = aG
	eS = L
	eT = N
	eU = O
	eV = P
	eW = Q
	goto ba
aG:
	d1 = g + base.I32_wrap_i64(af)
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bh = d1
	aq = d2
	aj = base.B2i32(d2 != iw)
	goto aH
aI:
	if aj == 0 {
		goto cg
	}
ch:
	*(*uint8)(unsafe.Add(a, uint32(Y+base.I32_wrap_i64(ac)))) = uint8(aq)
	cf = ap
	eu = bh
	cg = aq
	ch = Y
	ci = aa
	cp = ac + 1
	aI = af
	cq = a1
	goto a7
ci:
	bY = base.B2i32(f < i)
	goto aJ
cg:
	if f != 0 {
		goto cj
	}
ck:
	d6 = 0
cl:
	if d6 == 0 {
		goto ci
	}
	goto ch
cj:
	bV = bh
	bW = h
	d3 = f
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	d4 = iy - iz
	if d4 != 0 {
		d6 = d4
		goto cl
	}
	bX = 1
	d5 = d3 - bX
	if d5 != 0 {
		bV = bV + bX
		bW = bW + bX
		d3 = d5
		goto cm
	}
	goto ck
aK:
	if bY != 0 {
		eI = a1 + au
		eJ = eI - 1
		jX = int64(*(*int32)(unsafe.Add(a, uint32(bq)+128)))
		aV = base.B2i32(eJ <= jX)
		a2 = eJ
		ad = eI
		goto aL
	}
	cb = ap
	cc = aa
	cd = aq
	cn = cl
	co = a1
	goto k
aM:
	if aV != 0 {
		ar = ap
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = 18
	iC = *(*int32)(unsafe.Add(a, uint32(ap)))
	bi = iC
	goto aN
aO:
	d7 = 1
	m.StepsLeft = b - 1
	iE = Fn1723(m, bi, 16862548, -1, d7, 0)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == d7 {
		l = bi
		n = aV
		o = aq
		p = Y
		q = h
		r = f
		s = aa
		t = c
		u = g
		v = i
		w = R
		x = aj
		z = ac
		A = a2
		B = af
		C = ad
		D = ak
		E = as
		F = at
		G = au
		H = av
		y = 10
		goto a
	}
	bZ = iE
	goto aP
aS:
	b0 = aa + 1
	b1 = aa & b0
	if b1 != 0 {
		cb = ar
		cc = b0
		cd = b1
		cn = a2
		co = ad
		goto k
	}
	aW = b0
	b2 = b1
	aH = base.I64_extend32_s(ad) + (ad + at)
	goto aT
aU:
	m.StepsLeft = b - 1
	iJ = Fn1666(m, Y, aH)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		l = ar
		n = aW
		o = b2
		p = Y
		q = h
		r = f
		s = aa
		t = c
		u = g
		v = i
		w = R
		x = aj
		z = ac
		A = aH
		B = af
		C = ad
		D = ak
		E = as
		F = at
		G = au
		H = av
		y = 11
		goto a
	}
	aX = iJ
	goto aV
aW:
	d8 = iL
	goto aX
aZ:
	d9 = 0
	iN = m.G1
	if iN == 2 {
		goto cn
	}
	aF = ar
	b3 = d9
co:
	iU = m.G1
	if iU == 2 {
		goto cp
	}
	b4 = d9
cq:
	i1 = m.G1
	i2 = m.G1
	if i2 != 0 {
		goto cr
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aF)))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+17)))
	aY = eb
	ec = base.B2i32(i3&144 == 0)
cs:
	if ec != 0 {
		goto ct
	}
	ed = 1
cu:
	if ed != 0 {
		goto cv
	}
cw:
	i8 = m.G1
	if i8 == 0 {
		goto cx
	}
cy:
	b5 = aY
cz:
	ja = m.G1
	if ja == 0 {
		goto cA
	}
	Z = aF
	b6 = b5
cB:
	jc = m.G1
	if jc == 0 {
		goto cC
	}
	b7 = b6
cD:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(b4 == 1) != 0 {
		goto cE
	}
cF:
	jj = m.G1
	if jj == 0 {
		goto cG
	}
d:
	ju = m.G1
	if ju == 1 {
		l = ar
		n = aW
		o = aX
		p = Y
		q = h
		r = f
		s = aa
		t = c
		u = g
		v = i
		w = R
		x = aj
		z = ac
		A = aH
		B = af
		C = ad
		D = ak
		E = as
		F = at
		G = au
		H = av
		y = 12
		goto a
	}
	goto a0
cn:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 8
	iR = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = *(*int32)(unsafe.Add(a, uint32(ea)))
	iT = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	aF = iS
	b3 = iT
	goto co
n:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = eo
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = em
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = en
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 8
	goto d
cp:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 4
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	b4 = i0
	goto cq
cr:
	aY = b3
	ec = b3
	goto cs
ct:
	ed = i1
	goto cu
cv:
	i4 = m.G1
	ee = 0
	if base.B2i32(i4 == ee)|base.B2i32(b4 == ee) != 0 {
		goto cH
	}
cI:
	i6 = m.G1
	if i6 == 0 {
		goto cJ
	}
	goto cw
cH:
	m.StepsLeft = b - 1
	Fn1724(m, aY)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		em = aF
		en = aY
		eo = 0
		goto n
	}
	goto cI
cJ:
	i7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	b5 = i7
	goto cz
cx:
	i9 = 1
	*(*uint16)(unsafe.Add(a, uint32(aY)+16)) = uint16(i9)
	goto cy
cA:
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = 7
	ef = *(*int32)(unsafe.Add(a, uint32(b5)+20))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+83)))
	Z = ef
	b6 = jb
	goto cB
cC:
	if b6 != 0 {
		goto d
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+84)))
	if jd != 0 {
		goto d
	}
	je = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+83)) = uint8(je)
	jf = *(*int32)(unsafe.Add(a, uint32(Z)+220))
	if 0 < jf {
		goto cK
	}
cL:
	eg = 0
	*(*uint16)(unsafe.Add(a, uint32(Z)+332)) = uint16(eg)
	jg = *(*int32)(unsafe.Add(a, uint32(Z)+328))
	*(*int32)(unsafe.Add(a, uint32(Z)+328)) = jg + 1
	eh = *(*int32)(unsafe.Add(a, uint32(Z)+288))
	if eh == eg {
		goto d
	}
	b7 = eh
	goto cD
cK:
	*(*int32)(unsafe.Add(a, uint32(Z)+320)) = 1
	goto cL
cE:
	m.StepsLeft = b - 1
	Fn1719(m, b7, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	ei = 1
	ji = m.G1
	if ji == ei {
		em = Z
		en = b7
		eo = ei
		goto n
	}
	goto cF
cG:
	ej = *(*int32)(unsafe.Add(a, uint32(Z)+288))
	*(*int32)(unsafe.Add(a, uint32(ej)+12)) = 7
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+164))
	if ek == 0 {
		goto d
	}
	aZ = ek
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = 7
	jk = *(*int32)(unsafe.Add(a, uint32(aZ)+40))
	*(*int32)(unsafe.Add(a, uint32(aZ)+40)) = jk + 1
	el = *(*int32)(unsafe.Add(a, uint32(aZ)+164))
	if el != 0 {
		aZ = el
		goto cM
	}
	goto d
a1:
	m.StepsLeft = b - 1
	Fn1665(m, Y)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		l = b8
		n = b9
		o = ca
		p = Y
		q = h
		r = f
		s = aa
		t = c
		u = g
		v = i
		w = R
		x = aj
		z = ac
		A = cm
		B = af
		C = ad
		D = ak
		E = as
		F = at
		G = au
		H = av
		y = 13
		goto a
	}
	goto a2
a3:
	eq = cd
	goto a4
a5:
	if i != 0 {
		goto cN
	}
cO:
	es = bj
	et = ce
	eM = ac + av
	eN = af + as
	goto a6
cN:
	base.MemoryCopy(m, base.I32_wrap_i64(ac)+bj, R, i)
	goto cO
a8:
	eO = aI + 1
	ev = base.B2i32(aI < ak)
	if aI < ak {
		ap = cf
		dY = ev
		dZ = cg
		Y = ch
		aa = ci
		d0 = aj
		ac = cp
		cl = aI
		af = eO
		a1 = cq
		goto aF
	}
	ew = ev
	eP = eO
	goto a9
bb:
	cr = base.I64_extend_i32_u(c) - bl
	eB = base.I32_wrap_i64(cr)
	if eB != 0 {
		goto cP
	}
cQ:
	eC = base.I32_wrap_i64(bk + cr)
	jC = 0
	*(*uint8)(unsafe.Add(a, uint32(a0+eC))) = uint8(jC)
	ck = eC
	eX = cr
	goto bc
cP:
	base.MemoryCopy(m, a0+base.I32_wrap_i64(bk), g+base.I32_wrap_i64(bl), eB)
	goto cQ
bd:
	eD = 1
	m.StepsLeft = b - 1
	Fn1794(m, cj, a0, ck, eD, 1141)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == eD {
		l = cj
		n = ex
		o = ck
		p = a0
		q = h
		r = f
		s = ez
		t = c
		u = g
		v = i
		w = R
		x = eA
		z = bk
		A = eX
		B = bl
		C = eR
		D = eS
		E = eT
		F = eU
		G = eV
		H = eW
		y = 14
		goto a
	}
	goto b
	goto b
}
func Fn2904(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, cg, ch, ci, cj, ck, y, cl, cm, cn, co, cp, cq, cr, e, bf int32
	var bg, aJ, Q, bh, bi, cs, ct, cu, cv, cw, cx, cy, n, cz, cA, bj int32
	var cB, aK, ac, R, cC, cD, q, o, cE, cF, bk, cG, cH, cI, cJ, cK int32
	var F, cL, cM, cN, cO, cP, cQ, aL, bl, aM, z, bm, S, cR, cS, cT int32
	var cU, cV, cW, cX, A, cY, bn, bo, aN, k, cZ, am, c0, bp, c1, c2 int32
	var aO, c3, c4, c5, ad, d, c6, bq, an, ao, c7, c8, br, c9, g, da int32
	var ap, db, aP, bs, ae, c, j, dc, dd, de, T, df, dg, dh, di, dj int32
	var dk, bt, bu, aq, dl, dm, dn, aQ, do, dp, ar, dq, dr, as, ds, dt int32
	var du, aR, dv, dw, dx, dy, dz, bv, bw, bx, dA, dB, af, dC, dD, dE int32
	var by, aS, bz, dF, bA, dG, bB, G, B, C, H, dH, aT, dI, dJ, dK int32
	var dL, dM, bC, dN, dO, h, at, dP, dQ, dR, dS, dT, dU, dV, bD, dW int32
	var dX, au, bE, dY, dZ, bF, av, d0, bG, d1, aU, aV, aW, d2, bH, d3 int32
	var d4, bI, d5, d6, d7, d8, d9, ea, eb, ec, bJ, ed, ee, ef, aX, eg int32
	var bK, aY, eh, I, J, K, L, N, O, ei, ej, ek, el, em, en, P int32
	var eo, ep, eq, bL, er, U, es, ag, et, eu, ev, bM, ew, aw, ex, aZ int32
	var bN, a0, a1, ey, bO, bP, bQ, bR, bS, a2, V, W, ez, eA, bT, eB int32
	var eC, eD, ax, ay, az, eE, eF, eG, bU, a3, aA, X, Y, eH, ah, eI int32
	var bV, bW, bX, a4, aB, aC, eJ, eK, eL, bY, bZ, D, eM, eN, b0, aD int32
	var b1, eO, eP, a5, l, ai, Z, eQ, b2, eR, eS, eT, a6, eU, b3, a7 int32
	var eV, eW, eX, eY, i, eZ, b4, e0, aE, aF, e1, e2, e3, aa, e4, aj int32
	var e5, e6, aG, e7, e8, aH, e9, fa, fb, a8, fc, fd, b5, fe, ff, b6 int32
	var b7, b8, b9, ca, fg, fh, aI, a9, fi, fj, fk, ba, fl, fm, bb, cb int32
	var bc, bd, fn, cc, cd, ak, al, fo, fp, ce, fq, r, s, t, u, v int32
	var w, fr, fs, ft, fu, fv, fw, E, fx, fy, fz int32
	var fA, p, fB, be, ab, cf, x int64
	_, _, _, _ = dw, dy, fd, fe
	f = 0
	cg = m.G1
	if cg == 2 {
		goto n
	}
	e = l0
	p = l1
	bf = f
	bg = f
	aJ = f
	Q = f
	bh = f
	bi = f
o:
	cs = m.G1
	if cs == 2 {
		goto p
	}
	n = f
q:
	cz = m.G1
	if cz == 0 {
		goto r
	}
	aK = bf
	ac = bg
	R = bi
s:
	cC = m.G1
	if cC == 0 {
		goto t
	}
	q = aK
	o = bh
u:
	cE = m.G1
	if cE == 0 {
		goto v
	}
w:
	cF = m.G1
	bk = 0
	if base.B2i32(cF == bk)|base.B2i32(n == bk) != 0 {
		goto x
	}
	U = aJ
y:
	es = m.G1
	if es == 0 {
		goto z
	}
	ag = ac
A:
	et = m.G1
	if et == 0 {
		goto B
	}
C:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(n == 1) != 0 {
		goto D
	}
	aw = q
E:
	ex = m.G1
	if ex == 0 {
		goto F
	}
	bN = ag
G:
	a0 = aw
	a1 = bN
f:
	ey = m.G1
	if ey != 0 {
		goto H
	}
	if U != 4 {
		goto I
	}
	bO = 0
J:
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	bQ = bP
	bR = bO
	bS = base.B2i32(bP == 0)
K:
	a2 = bQ
	V = bR
	W = bS
L:
	ez = m.G1
	if ez == 0 {
		goto M
	}
	ax = W
	ay = a2
	az = Q
N:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(n == 2) != 0 {
		goto O
	}
	bU = V
P:
	a3 = ax
	aA = ay
	X = bU
	Y = az
g:
	eH = m.G1
	if eH != 0 {
		goto Q
	}
	ah = 0
R:
	eI = m.G1
	if eI == 0 {
		goto S
	}
	a4 = aA
	aB = X
	aC = o
T:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(n == 3) != 0 {
		goto U
	}
V:
	eL = m.G1
	if eL == 0 {
		ak = ah
		al = aB
		goto d
	}
	bY = a4
	bZ = aB
	D = aC
W:
	eM = m.G1
	if eM == 0 {
		goto X
	}
	l = ah
	ai = bY
	Z = bZ
Y:
	eQ = m.G1
	if ai != 0 {
		goto Z
	}
	b2 = 1
aa:
	if b2 != 0 {
		goto ab
	}
	a7 = ai
ac:
	eV = m.G1
	if eV != 0 {
		goto ad
	}
	ab = base.I64_extend_i32_s(l) + 36
ae:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(n == 5) != 0 {
		goto af
	}
	i = a7
ag:
	eZ = m.G1
	if eZ == 0 {
		goto ah
	}
	aE = Z
	aF = Y
ai:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(n == 6) != 0 {
		goto aj
	}
	aa = aE
ak:
	e4 = m.G1
	if e4 != 0 {
		goto al
	}
	aj = base.B2i32(aa == 0)
am:
	e5 = m.G1
	if e5 == 0 {
		goto an
	}
	aG = l
ao:
	e7 = m.G1
	if e7 == 0 {
		goto ap
	}
	aH = aG
aq:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(n == 7) != 0 {
		goto ar
	}
	a8 = aH
as:
	fc = m.G1
	if fc == 0 {
		goto at
	}
	b7 = a8
	b8 = aj
au:
	b9 = b7
	ca = b8
av:
	fg = m.G1
	if fg == 0 {
		goto aw
	}
	aI = b9
	a9 = ca
ax:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(n == 8) != 0 {
		goto ay
	}
az:
	fk = m.G1
	if fk == 0 {
		ak = aI
		al = aa
		goto d
	}
	ba = aI
aA:
	fl = m.G1
	if fl == 0 {
		goto aB
	}
	bc = ba
	bd = aa
h:
	fn = m.G1
	if fn == 0 {
		goto aC
	}
	cc = bc
	cd = bd
aD:
	ak = cc
	al = cd
d:
	fo = m.G1
	if fo == 0 {
		goto aE
	}
aF:
	ce = ak
aG:
	fq = m.G1
	if fq == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 36
	ck = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	cm = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(y)+16))
	co = *(*int32)(unsafe.Add(a, uint32(y)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(y)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(y)+28))
	cr = *(*int32)(unsafe.Add(a, uint32(y)+32))
	fA = *(*int64)(unsafe.Add(a, uint32(y)+4))
	e = cl
	p = fA
	bf = cm
	bg = cn
	aJ = co
	Q = cp
	bh = cq
	bi = cr
	goto o
a:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = w
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = R
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 36
	m.StepsLeft = b
	return 0
p:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	n = cy
	goto q
r:
	cA = m.G0
	bj = cA - 16
	m.G0 = bj
	cB = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aK = 0
	ac = cB
	R = bj
	goto s
t:
	if ac != 0 {
		ce = aK
		goto aG
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)+56))
	q = cD
	o = e + 56
	goto u
v:
	if q != 0 {
		*(*int32)(unsafe.Add(a, uint32(o))) = 0
		goto w
	}
	a2 = ac
	V = 0
	W = 1
	goto L
x:
	cG = m.G1
	if cG == 2 {
		goto aI
	}
	aL = f
	bl = f
	aM = f
	z = q
	bm = f
	S = f
	be = p
aJ:
	cR = m.G1
	if cR == 2 {
		goto aK
	}
	A = f
aL:
	cY = m.G1
	if cY == 0 {
		goto aM
	}
	aN = bl
	k = bm
aN:
	cZ = m.G1
	if cZ == 0 {
		goto aO
	}
	am = aN
aP:
	c0 = m.G1
	bp = 0
	if base.B2i32(c0 == bp)|base.B2i32(A == bp) != 0 {
		goto aQ
	}
aR:
	c2 = m.G1
	if c2 == 0 {
		aY = am
		goto i
	}
	aO = am
aS:
	c3 = m.G1
	if c3 == 0 {
		goto aT
	}
	ad = aL
	d = aM
aU:
	c6 = m.G1
	if c6 == 0 {
		goto aV
	}
	an = ad
	ao = aO
aW:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(A == 1) != 0 {
		goto aX
	}
	g = z
aY:
	da = m.G1
	if da != 0 {
		goto aZ
	}
	ap = base.B2i32(g == 0)
a0:
	db = m.G1
	if db == 0 {
		goto a1
	}
	ae = ap
	c = ao
	j = S
a2:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(A == 2) != 0 {
		goto a3
	}
a4:
	de = m.G1
	if de == 0 {
		goto a5
	}
	T = ae
a6:
	df = m.G1
	if df == 0 {
		goto a7
	}
	aq = T
a8:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(A == 3) != 0 {
		goto a9
	}
ba:
	dn = m.G1
	if dn == 0 {
		G = aq
		B = c
		C = g
		H = j
		goto c
	}
	aQ = aq
j:
	do = m.G1
	if do == 0 {
		goto bb
	}
	ar = aQ
bc:
	dq = m.G1
	if dq == 0 {
		goto bd
	}
	as = ar
be:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(A == 4) != 0 {
		goto bf
	}
	aR = as
bg:
	dv = m.G1
	if dv == 0 {
		goto bh
	}
	bw = aR
bi:
	bx = bw
bj:
	dA = m.G1
	if dA == 0 {
		goto bk
	}
	af = bx
bl:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(A == 5) != 0 {
		goto bm
	}
bn:
	dE = m.G1
	if dE == 0 {
		G = af
		B = c
		C = g
		H = j
		goto c
	}
	by = af
	aS = c
	bz = j
bo:
	dF = m.G1
	if dF == 0 {
		goto bp
	}
	bB = g
bq:
	G = by
	B = aS
	C = bB
	H = bz
c:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(A == 6) != 0 {
		goto br
	}
	bK = B
bs:
	aY = bK
i:
	eh = m.G1
	if eh == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	er = m.G1
	if er == 1 {
		x = p
		r = q
		s = ac
		t = aJ
		u = Q
		v = o
		w = 0
		goto a
	}
	U = bL
	goto y
aI:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 32
	cK = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(F)))
	cM = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(F)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(F)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(F)+28))
	fB = *(*int64)(unsafe.Add(a, uint32(F)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	aL = cQ
	bl = cM
	aM = cN
	z = cL
	bm = cO
	S = cP
	be = fB
	goto aJ
b:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = O
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(P))) = L
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = N
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 32
	bL = 0
	goto k
aK:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	A = cX
	goto aL
aM:
	bn = m.G0
	bo = bn - 32
	m.G0 = bo
	aN = bn
	k = bo
	goto aN
aO:
	if z != 0 {
		aO = aN
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16946163
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 108295
	*(*int32)(unsafe.Add(a, uint32(k))) = 16871316
	am = 21
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn1652(m, 21, 16912782, k)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		I = aL
		J = am
		K = aM
		L = z
		N = S
		O = 0
		goto b
	}
	goto aR
aT:
	c4 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ad = c5
	d = c4
	goto aU
aV:
	if ad != 0 {
		bq = 0
		*(*int32)(unsafe.Add(a, uint32(ad)+36)) = bq
		an = k + 28
		ao = bq
		goto aW
	}
	G = ad
	B = aO
	C = 4
	H = S
	goto c
aX:
	m.StepsLeft = b - 1
	c8 = Fn1844(m, z, be, an)
	a = m.M
	b = m.StepsLeft
	br = 1
	c9 = m.G1
	if c9 == br {
		I = an
		J = ao
		K = d
		L = z
		N = S
		O = br
		goto b
	}
	g = c8
	goto aY
aZ:
	ap = an
	goto a0
a1:
	if ap != 0 {
		by = ap
		aS = ao
		bz = S
		goto bo
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aP
	if aP != 0 {
		goto bu
	}
	bs = 0
bv:
	ae = bs
	c = aP
	j = k + 16
	goto a2
bu:
	bs = 16819530
	goto bv
a3:
	m.StepsLeft = b - 1
	Fn1731(m, d, g, ae, j)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		I = ae
		J = c
		K = d
		L = g
		N = j
		O = 2
		goto b
	}
	goto a4
a5:
	if c == 0 {
		G = ae
		B = c
		C = g
		H = j
		goto c
	}
	T = base.B2i32(d == 0)
	goto a6
a7:
	if T != 0 {
		aQ = T
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(dg) <= uint32(c) {
		goto bw
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(dh) <= uint32(c) {
		goto bx
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(dj)) {
		dk = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = dk
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		G = T
		B = c
		C = g
		H = j
		goto c
	}
bw:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+552))
	bu = base.B2i32(bt == 0)
	if bt == 0 {
		aQ = bu
		goto j
	}
	aq = bu
	goto a8
bx:
	di = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	G = T
	B = c
	C = g
	H = j
	goto c
a9:
	m.StepsLeft = b - 1
	Fn1657(m, d, c)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		I = aq
		J = c
		K = d
		L = g
		N = j
		O = 3
		goto b
	}
	goto ba
bb:
	dp = *(*int32)(unsafe.Add(a, _consts[38]))
	ar = base.B2i32(dp == 0)
	goto bc
bd:
	if ar != 0 {
		bx = ar
		goto bj
	}
	dr = *(*int32)(unsafe.Add(a, _consts[36]))
	as = dr
	goto be
bf:
	m.StepsLeft = b - 1
	dt = m.T0[as].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		I = as
		J = c
		K = d
		L = g
		N = j
		O = 4
		goto b
	}
	aR = dt
	goto bg
bh:
	dw = 18698088
	dx = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = dx - aR
	dy = 18698124
	dz = *(*int32)(unsafe.Add(a, _consts[54]))
	bv = dz - 1
	*(*int32)(unsafe.Add(a, _consts[54])) = bv
	bw = bv
	goto bi
bk:
	dB = *(*int32)(unsafe.Add(a, _consts[39]))
	af = dB
	goto bl
bm:
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		I = af
		J = c
		K = d
		L = g
		N = j
		O = 5
		goto b
	}
	goto bn
bp:
	bA = 0
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	if dG == bA {
		aY = aS
		goto i
	}
	bB = bA
	goto bq
br:
	aT = 0
	dI = m.G1
	if dI == 2 {
		goto by
	}
	h = d
	at = C
bz:
	dP = m.G1
	if dP == 2 {
		goto bA
	}
	bD = aT
bB:
	dW = m.G1
	if dW == 0 {
		goto bC
	}
	au = aT
	bE = aT
bD:
	dY = m.G1
	if dY == 0 {
		goto bE
	}
	aW = at
bF:
	d2 = m.G1
	bH = 0
	if base.B2i32(d2 == bH)|base.B2i32(bD == bH) != 0 {
		goto bG
	}
bH:
	d4 = m.G1
	if d4 == 0 {
		goto bI
	}
	bI = aW
bJ:
	d5 = m.G1
	if d5 == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eg = m.G1
	if eg == 1 {
		I = G
		J = B
		K = d
		L = C
		N = H
		O = 6
		goto b
	}
	bK = aX
	goto bs
by:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 8
	dM = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(bC)))
	dO = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	h = dN
	at = dO
	goto bz
bL:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = 0
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = h
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aW
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 8
	aX = 0
	goto e
bA:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bD = dV
	goto bB
bC:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+83)))
	au = dX
	bE = base.B2i32(at == 3082)
	goto bD
bE:
	if bE|au&255 == 0 {
		bI = at
		goto bJ
	}
	dZ = base.B2i32(au&255 == 0)
	if au&255 == 0 {
		aV = dZ
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)+220))
	if bF != 0 {
		aV = bF
		goto l
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(h)+320)) = av
	*(*uint8)(unsafe.Add(a, uint32(h)+83)) = uint8(av)
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+328))
	bG = d0 - 1
	*(*int32)(unsafe.Add(a, uint32(h)+328)) = bG
	if bG == av {
		goto bM
	}
	aU = av
bN:
	*(*uint16)(unsafe.Add(a, uint32(h)+332)) = uint16(aU)
	aV = aU
l:
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = 7
	aW = aV
	goto bF
bM:
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+334)))
	aU = d1
	goto bN
bG:
	m.StepsLeft = b - 1
	Fn1726(m, h, 7)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto bL
	}
	goto bH
bI:
	aX = 7
	goto e
bK:
	d6 = *(*int32)(unsafe.Add(a, uint32(h)+72))
	aX = bI & d6
	goto e
bt:
	m.G0 = k + 32
	bL = aY
	goto k
z:
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	ag = base.B2i32(U == 0)
	goto A
B:
	if ag != 0 {
		a0 = q
		a1 = ag
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	goto C
D:
	m.StepsLeft = b - 1
	ev = Fn1859(m, q)
	a = m.M
	b = m.StepsLeft
	bM = 1
	ew = m.G1
	if ew == bM {
		x = p
		r = q
		s = ag
		t = U
		u = Q
		v = o
		w = bM
		goto a
	}
	aw = ev
	goto E
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if aZ != 0 {
		a0 = aw
		a1 = aZ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aw
	bN = aZ
	goto G
H:
	bQ = a1
	bR = U
	bS = a0
	goto K
I:
	bO = U
	goto J
M:
	if V != 0 {
		a3 = W
		aA = a2
		X = V
		Y = Q
		goto g
	}
	eA = base.B2i32(W == 0)
	if W == 0 {
		a3 = W
		aA = eA
		X = V
		Y = Q
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	eB = *(*int32)(unsafe.Add(a, uint32(bT)))
	eC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	ax = eD
	ay = eC
	az = eB
	goto N
O:
	m.StepsLeft = b - 1
	eF = Fn1833(m, az, ax, ay, p, 0, o)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		x = p
		r = ax
		s = ay
		t = V
		u = az
		v = o
		w = 2
		goto a
	}
	bU = eF
	goto P
Q:
	ah = a3
	goto R
S:
	switch X {
	case 0:
		bY = aA
		bZ = X
		D = o
		goto W
	case 1:
	default:
		ak = ah
		al = X
		goto d
	}
	bV = 267
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(R))) = p
	a4 = bX
	aB = bV
	aC = bW
	goto T
U:
	m.StepsLeft = b - 1
	Fn2842(m, aC, 16980921, R)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		x = p
		r = ah
		s = a4
		t = aB
		u = Y
		v = aC
		w = 3
		goto a
	}
	goto V
X:
	eN = *(*int32)(unsafe.Add(a, _consts[63]))
	b0 = 0
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if aD == b0 {
		a5 = b0
		goto m
	}
	b1 = 0
	eO = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	if eO == b1 {
		a5 = b1
		goto m
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aD)))
	a5 = eP
m:
	l = a5
	ai = eN
	Z = aD
	goto Y
Z:
	b2 = eQ
	goto aa
ab:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(n == 4) != 0 {
		goto bO
	}
	a6 = ai
bP:
	eU = m.G1
	if a6 != 0 {
		goto bQ
	}
	b3 = 1
bR:
	if b3 == 0 {
		bc = l
		bd = Z
		goto h
	}
	a7 = a6
	goto ac
bO:
	m.StepsLeft = b - 1
	eS = Fn1662(m)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		x = p
		r = l
		s = ai
		t = Z
		u = Y
		v = D
		w = 4
		goto a
	}
	a6 = eS
	goto bP
bQ:
	b3 = eU
	goto bR
ad:
	ab = p
	goto ae
af:
	m.StepsLeft = b - 1
	eX = Fn1663(m, ab)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		x = ab
		r = l
		s = a7
		t = Z
		u = Y
		v = D
		w = 5
		goto a
	}
	i = eX
	goto ag
ah:
	if i == 0 {
		bc = l
		bd = Z
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l
	b4 = i + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	e0 = *(*int32)(unsafe.Add(a, uint32(D)))
	aE = b4
	aF = e0
	goto ai
aj:
	m.StepsLeft = b - 1
	e2 = Fn1861(m, aF, aE, l, 0, 1273)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		x = ab
		r = l
		s = i
		t = aE
		u = aF
		v = D
		w = 6
		goto a
	}
	aa = e2
	goto ak
al:
	aj = aF
	goto am
an:
	if aj != 0 {
		ba = l
		goto aA
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[38]))
	aG = base.B2i32(e6 == 0)
	goto ao
ap:
	if aG != 0 {
		b9 = aG
		ca = aj
		goto av
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[36]))
	aH = e8
	goto aq
ar:
	m.StepsLeft = b - 1
	fa = m.T0[aH].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		x = ab
		r = aH
		s = i
		t = aa
		u = aj
		v = D
		w = 7
		goto a
	}
	a8 = fa
	goto as
at:
	fd = 18698088
	b5 = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = b5 - a8
	fe = 18698124
	ff = *(*int32)(unsafe.Add(a, _consts[54]))
	b6 = ff - 1
	*(*int32)(unsafe.Add(a, _consts[54])) = b6
	b7 = b6
	b8 = b5
	goto au
aw:
	fh = *(*int32)(unsafe.Add(a, _consts[39]))
	aI = 0
	a9 = fh
	goto ax
ay:
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		x = ab
		r = aI
		s = i
		t = aa
		u = a9
		v = D
		w = 8
		goto a
	}
	goto az
aB:
	fm = *(*int32)(unsafe.Add(a, uint32(i)))
	bb = fm + ba
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = cb
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = cf
	*(*int64)(unsafe.Add(a, uint32(bb))) = cf
	ak = i
	al = cb
	goto d
aC:
	cc = 0
	cd = 7
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = al
	fp = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = fp + 1
	goto aF
aH:
	m.G0 = R + 16
	m.StepsLeft = b
	return ce
}
func Fn2930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, df, dg, dh, di, dj, l, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, d, c, f, L, ce, cf, cg, ch, ci, ag, j, dv, dw, dx int32
	var dy, dz, dA, dB, k, dC, dD, cj, dE, ck, dF, R, E, ax, ay, e int32
	var dG, az, dH, cl, dI, cm, dJ, dK, dL, dM, cn, bb, dN, aA, ah, co int32
	var cp, dO, dP, S, ai, aj, dQ, cq, dR, dS, cr, dT, aB, dU, cs, bc int32
	var dV, dW, dX, N, dY, ct, bd, be, dZ, aC, aD, aE, d0, d1, d2, d3 int32
	var i, d4, d5, T, cu, cv, cw, d6, d7, ak, al, bf, aF, d8, bg, bh int32
	var d9, ea, cx, cy, U, bi, aG, cz, eb, cA, cB, ec, ed, ee, cC, aH int32
	var cD, cE, bj, bk, cF, ef, bl, cG, bm, F, eg, eh, ei, ej, ek, el int32
	var em, en, cH, bn, aI, cI, eo, ep, eq, y, aJ, aK, V, W, er, es int32
	var cJ, et, eu, ev, am, bo, cK, ew, bp, ex, bq, cL, br, bs, bt, bu int32
	var bv, g, G, C, ey, ez, eA, eB, bw, cM, cN, bx, aL, eC, eD, cO int32
	var eE, eF, an, X, eG, cP, eH, eI, eJ, aM, eK, cQ, by, eL, eM, eN int32
	var Y, eO, eP, eQ, cR, bz, aN, eR, cS, cT, eS, eT, eU, Z, cU, bA int32
	var bB, bC, eV, bD, ao, aO, cV, eW, bE, eX, aP, bF, bG, bH, aQ, bI int32
	var bJ, bK, bL, eY, eZ, ap, h, aa, ab, ac, e0, z, e1, e2, e3, e4 int32
	var cW, cX, cY, cZ, A, aR, O, H, I, e5, e6, c0, e7, e8, ad, aq int32
	var e9, c1, fa, fb, fc, aS, fd, c2, aT, fe, ff, fg, ar, fh, fi, c3 int32
	var aU, aV, bM, fj, fk, c4, aW, bN, bO, bP, bQ, bR, bS, bT, fl, fm int32
	var aX, bU, bV, bW, bX, bY, bZ, b0, fn, as, b1, b2, aY, aZ, a0, a1 int32
	var a2, fo, c5, b3, fp, c6, b4, a3, fq, fr, c7, fs, ft, at, au, fu int32
	var c8, fv, fw, fx, b5, fy, c9, b6, fz, fA, fB, a4, fC, fD, da, db int32
	var dc, fE, fF, fG, fH, fI, fJ, fK, fL, n, o, p, q, r, s, t int32
	var u, v, fM, fN, fO, fP, fQ, fR, w, fS, fT, fU int32
	var fV, av, a5, P, ae, B, b7, dd, b8, Q, a6, J, b9, de, a7, a8 int64
	var af, a9, K, ca, cb, cc, cd, ba, aw, x int64
	D = 0
	df = m.G1
	if df == 2 {
		goto n
	}
	d = l0
	c = l1
	f = l2
	L = l3
	ce = D
	cf = D
	cg = D
	ch = D
	ci = D
	ag = D
	j = D
	av = 0
o:
	dv = m.G1
	if dv == 2 {
		goto p
	}
	k = D
q:
	dC = m.G1
	if dC == 0 {
		goto r
	}
	R = ce
	E = cf
	ax = cg
	ay = ch
	e = ci
s:
	dG = m.G1
	if dG == 0 {
		goto t
	}
	az = ax
u:
	dH = m.G1
	if az != 0 {
		goto v
	}
	cl = 1
w:
	if cl != 0 {
		goto x
	}
	bb = R
y:
	dN = m.G1
	if dN == 0 {
		goto z
	}
	S = bb
	ai = az
	aj = ay
	P = av
A:
	dQ = m.G1
	if ai != 0 {
		goto B
	}
	cq = 1
C:
	if cq != 0 {
		goto D
	}
	bc = ai
E:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
	N = S
G:
	dY = m.G1
	if dY == 0 {
		goto H
	}
	bd = N
	be = bc
f:
	dZ = m.G1
	if dZ == 0 {
		goto I
	}
J:
	aC = bd
	aD = be
	aE = aj
	ae = P
c:
	d0 = m.G1
	if d0 == 0 {
		goto K
	}
	y = aC
	aJ = E
	aK = aD
	V = aE
	W = ag
	Q = ae
L:
	er = m.G1
	if er == 0 {
		goto M
	}
	bv = aJ
	g = aK
	G = V
	C = W
N:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(k == 3) != 0 {
		goto O
	}
P:
	eA = m.G1
	if eA == 0 {
		goto Q
	}
	bx = y
	aL = bv
R:
	eC = m.G1
	if eC == 0 {
		goto S
	}
	an = bx
	X = aL
	J = Q
T:
	eG = m.G1
	if an != 0 {
		goto U
	}
	cP = 1
V:
	if cP != 0 {
		goto W
	}
	by = an
X:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(k == 5) != 0 {
		goto Y
	}
	Y = X
Z:
	eO = m.G1
	if eO != 0 {
		goto aa
	}
	eP = base.B2i32(Y == 0)
	if Y == 0 {
		aW = d
		bN = eP
		bO = Y
		bP = g
		bQ = G
		bR = e
		bS = C
		bT = j
		cb = J
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Y
	*(*uint32)(unsafe.Add(a, uint32(c)+84)) = uint32(J)
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cR = eQ
ab:
	bz = Y
	b9 = J
	aN = cR
ac:
	eR = m.G1
	if eR == 0 {
		goto ad
	}
	Z = aN
	cU = bz
	bA = g
	bB = G
	bC = C
	de = b9
ae:
	eV = m.G1
	if eV == 0 {
		goto af
	}
	aQ = Z
	bI = cU
	bJ = bA
	bK = bB
	bL = bC
	a7 = de
ag:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(k == 6) != 0 {
		goto ah
	}
ai:
	ap = aQ
	h = bI
	aa = bJ
	ab = bK
	ac = bL
	a8 = a7
d:
	e0 = m.G1
	if e0 == 0 {
		goto aj
	}
	z = d
	af = a8
ak:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(k == 7) != 0 {
		goto al
	}
am:
	e3 = m.G1
	if e3 == 0 {
		goto an
	}
	A = ap
	aR = aa
	O = ab
	H = ac
	I = j
ao:
	e5 = m.G1
	if e5 == 0 {
		goto ap
	}
	ad = aR
	aq = e
	K = af
aq:
	e9 = m.G1
	if aq != 0 {
		goto ar
	}
	c1 = 1
as:
	if c1 != 0 {
		goto at
	}
	aT = aq
au:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(k == 9) != 0 {
		goto av
	}
	ar = ad
aw:
	fh = m.G1
	if fh == 0 {
		goto ax
	}
	c3 = O
ay:
	aU = ar
	aV = c3
	bM = aT
	ca = K
az:
	fj = m.G1
	if fj == 0 {
		goto aA
	}
	aW = z
	bN = A
	bO = h
	bP = aU
	bQ = aV
	bR = bM
	bS = H
	bT = I
	cb = ca
g:
	fl = m.G1
	if fl == 0 {
		goto aB
	}
	aX = aW
	bU = bN
	bV = bO
	bW = bP
	bX = bQ
	bY = bR
	bZ = bS
	b0 = bT
	cc = cb
h:
	fn = m.G1
	if fn == 0 {
		goto aC
	}
aD:
	as = aX
	b1 = bU
	b2 = bV
	aY = bW
	aZ = bX
	a0 = bY
	a1 = bZ
	a2 = b0
	cd = cc
i:
	fo = m.G1
	if fo == 0 {
		goto aE
	}
	b3 = b2
aF:
	fp = m.G1
	if fp == 0 {
		goto aG
	}
	b4 = b1
	a3 = b3
aH:
	fq = m.G1
	if fq == 0 {
		goto aI
	}
	at = b4
	au = a3
	aw = cd
aJ:
	fu = m.G1
	if at != 0 {
		goto aK
	}
	c8 = 1
aL:
	if c8 != 0 {
		goto aM
	}
	b6 = at
aN:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(k == 11) != 0 {
		goto aO
	}
	a4 = au
aP:
	fC = m.G1
	if fC != 0 {
		goto aQ
	}
	if a4 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a4
	*(*uint32)(unsafe.Add(a, uint32(c)+44)) = uint32(aw)
	fD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	da = fD
aR:
	db = a4
	dc = da
aS:
	fE = m.G1
	if fE == 0 {
		goto aT
	}
j:
	fG = m.G1
	if fG == 0 {
		goto aU
	}
e:
	fH = m.G1
	if fH == 0 {
		goto aV
	}
b:
	m.StepsLeft = b
	return
n:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 52
	dj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(l)))
	dl = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(l)+16))
	do = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(l)+24))
	fV = *(*int64)(unsafe.Add(a, uint32(l)+28))
	dq = *(*int32)(unsafe.Add(a, uint32(l)+36))
	dr = *(*int32)(unsafe.Add(a, uint32(l)+40))
	ds = *(*int32)(unsafe.Add(a, uint32(l)+44))
	dt = *(*int32)(unsafe.Add(a, uint32(l)+48))
	du = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = dk
	c = du
	f = dl
	L = dm
	ce = dn
	cf = do
	cg = dp
	ch = dq
	ci = dr
	ag = ds
	j = dt
	av = fV
	goto o
a:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = v
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(w)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = u
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 52
	m.StepsLeft = b
	return
p:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	k = dB
	goto q
r:
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	cj = *(*int32)(unsafe.Add(a, uint32(dD)+124))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	R = ck
	E = dF
	ax = base.B2i32(dE+(ck+f)+2 < cj)
	ay = cj
	e = c + 12
	goto s
t:
	if ax != 0 {
		aC = R
		aD = ax
		aE = ay
		ae = av
		goto c
	}
	az = base.B2i32(R < 5)
	goto u
v:
	cl = dH
	goto w
x:
	dI = m.G1
	cm = 0
	if base.B2i32(dI == cm)|base.B2i32(k == cm) != 0 {
		goto aW
	}
aX:
	dK = m.G1
	if dK != 0 {
		goto aY
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if dL != 0 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cn = dM
aZ:
	bb = cn
	goto y
aW:
	m.StepsLeft = b - 1
	Fn2933(m, d, c)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		n = d
		o = R
		p = E
		q = az
		r = ay
		s = e
		t = ag
		u = j
		x = av
		v = 0
		goto a
	}
	goto aX
aY:
	cn = R
	goto aZ
z:
	aA = f + bb + 20
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	co = base.B2i32(uint32(aA) <= uint32(ah))
	if uint32(aA) <= uint32(ah) {
		aC = ah
		aD = aA
		aE = co
		ae = av
		goto c
	}
	if ah != 0 {
		goto a0
	}
	cp = 64
a1:
	a5 = base.I64_extend_i32_s(cp)
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(a5) < uint64(base.I64_extend_i32_u(aA)) {
		a5 = a5 << 1
		goto a2
	}
	dO = *(*int32)(unsafe.Add(a, _consts[63]))
	dP = *(*int32)(unsafe.Add(a, uint32(e)))
	S = dP
	ai = dO
	aj = co
	P = a5
	goto A
a0:
	cp = ah
	goto a1
B:
	cq = dQ
	goto C
D:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(k == 1) != 0 {
		goto a3
	}
	aB = ai
a4:
	dU = m.G1
	if aB != 0 {
		goto a5
	}
	cs = 1
a6:
	if cs == 0 {
		bd = S
		be = aB
		goto f
	}
	bc = aB
	goto E
a3:
	m.StepsLeft = b - 1
	dS = Fn1662(m)
	a = m.M
	b = m.StepsLeft
	cr = 1
	dT = m.G1
	if dT == cr {
		n = d
		o = S
		p = E
		q = ai
		r = aj
		s = e
		t = ag
		u = j
		x = P
		v = cr
		goto a
	}
	aB = dS
	goto a4
a5:
	cs = dU
	goto a6
F:
	m.StepsLeft = b - 1
	dW = Fn1666(m, S, P)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		n = d
		o = S
		p = E
		q = bc
		r = aj
		s = e
		t = ag
		u = j
		x = P
		v = 2
		goto a
	}
	N = dW
	goto G
H:
	ct = base.B2i32(N == 0)
	if N == 0 {
		bd = N
		be = ct
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(P)
	aC = N
	aD = ct
	aE = aj
	ae = P
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 7
	goto J
K:
	d1 = base.B2i32(E < f)
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = d2 + d3
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = d4 - d5
	cu = base.B2i32(127 < uint32(T))
	if cu == 0 {
		goto a7
	}
	cv = base.B2i32(16383 < uint32(T))
	if cv == 0 {
		goto a8
	}
	B = base.I64_extend_i32_s(T)
	if uint64(B) <= 72057594037927935 {
		goto a9
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(B)
	bm = base.I32_wrap_i64(B)
	F = 128
	eg = int32(uint32(bm)>>8) | F
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(eg)
	eh = int32(uint32(bm)>>15) | F
	*(*uint8)(unsafe.Add(a, uint32(i)+6)) = uint8(eh)
	ei = int32(uint32(bm)>>22) | F
	*(*uint8)(unsafe.Add(a, uint32(i)+5)) = uint8(ei)
	ej = base.I32_wrap_i64(int64(uint64(B)>>29)) | F
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(ej)
	ek = base.I32_wrap_i64(int64(uint64(B)>>36)) | F
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(ek)
	el = base.I32_wrap_i64(int64(uint64(B)>>43)) | F
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(el)
	em = base.I32_wrap_i64(int64(uint64(B)>>50)) | F
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(em)
	en = base.I32_wrap_i64(int64(uint64(B)>>57)) | F
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(en)
	cH = 9
ba:
	bn = cv
	b8 = B
	aI = cH
k:
	if E < f {
		goto bb
	}
	cI = f
bc:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aI + ep
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	y = cI
	aJ = base.B2i32(eq == 0)
	aK = aI
	V = d1
	W = bn
	Q = b8
	goto L
a7:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(T)
	bn = cu
	b8 = ae
	aI = 1
	goto k
a8:
	cw = T & 127
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(cw)
	d6 = int32(uint32(T)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(d6)
	bn = cw
	b8 = ae
	aI = 2
	goto k
a9:
	d7 = m.G0
	ak = d7 - 16
	b7 = B
	al = 1
	bf = ak + 3
	aF = 0
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = base.I32_wrap_i64(b7) | 128
	*(*uint8)(unsafe.Add(a, uint32(aF+(ak+6)))) = uint8(d8)
	bg = 1
	bh = aF + bg
	dd = int64(uint64(b7) >> 7)
	if dd != 0 {
		b7 = dd
		al = al + bg
		bf = bf + bg
		aF = bh
		goto bd
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+6)))
	ea = d9 & 127
	*(*uint8)(unsafe.Add(a, uint32(ak)+6)) = uint8(ea)
	cx = al & 3
	cy = 0
	if 4 <= uint32(al) {
		goto be
	}
	cD = aF
	cE = cy
bf:
	bj = i + cE
	bk = ak + 6 + cD
	cF = cx
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(ef)
	bl = 1
	cG = cF - bl
	if cG != 0 {
		bj = bj + bl
		bk = bk - bl
		cF = cG
		goto bg
	}
bh:
	cH = bh
	goto ba
be:
	U = bf
	bi = cy
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = i + bi
	cz = 3
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(U+cz))))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(eb)
	cA = 1
	cB = 2
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(U+cB))))
	*(*uint8)(unsafe.Add(a, uint32(aG+cA))) = uint8(ec)
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(U+cA))))
	*(*uint8)(unsafe.Add(a, uint32(aG+cB))) = uint8(ed)
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(aG+cz))) = uint8(ee)
	cC = 4
	aH = bi + cC
	if al&-4 != aH {
		U = U - cC
		bi = aH
		goto bi
	}
	if cx == 0 {
		goto bh
	}
	cD = aH ^ -1 + bh
	cE = aH
	goto bf
bb:
	cI = E
	goto bc
M:
	if aJ != 0 {
		Z = y
		cU = aJ
		bA = aK
		bB = V
		bC = W
		de = Q
		goto ae
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if es == 1 {
		goto bj
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	et = base.B2i32(cJ == 0)
	if cJ == 0 {
		br = et
		bs = V
		bt = W
		bu = f
		goto l
	}
	eu = base.B2i32(y <= 0)
	if y <= 0 {
		br = eu
		bs = V
		bt = W
		bu = 1
		goto l
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+36))
	am = 0
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(L+am))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(am+ev))))
	ew = base.B2i32(bo != cK)
	if bo != cK {
		bq = am
		cL = ew
		goto bl
	}
	bp = am + 1
	ex = base.B2i32(y != bp)
	if y != bp {
		am = bp
		goto bk
	}
	bq = y
	cL = ex
bl:
	br = bq
	bs = cL
	bt = bo
	bu = bq + 1
l:
	bv = br
	g = bu
	G = bs
	C = bt
	goto N
bj:
	ap = y
	h = 0
	aa = aK
	ab = V
	ac = W
	a8 = Q
	goto d
O:
	m.StepsLeft = b - 1
	Fn2944(m, d, c)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		n = d
		o = y
		p = bv
		q = g
		r = G
		s = e
		t = C
		u = j
		x = Q
		v = 3
		goto a
	}
	goto P
Q:
	eB = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if eB != 0 {
		goto b
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bw
	if g != bw {
		cN = *(*int32)(unsafe.Add(a, uint32(c)+84))
		bx = base.B2i32(uint32(cN) < uint32(g))
		aL = cN
		goto R
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cM
	ap = cM
	h = bw
	aa = g
	ab = G
	ac = C
	a8 = Q
	goto d
S:
	if bx == 0 {
		goto bm
	}
	if aL != 0 {
		goto bn
	}
	cO = 64
bo:
	a6 = base.I64_extend_i32_s(cO)
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(a6) < uint64(base.I64_extend_i32_u(g)) {
		a6 = a6 << 1
		goto bp
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	eF = *(*int32)(unsafe.Add(a, _consts[63]))
	an = eF
	X = eE
	J = a6
	goto T
bm:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bz = eD
	b9 = Q
	aN = 0
	goto ac
bn:
	cO = aL
	goto bo
U:
	cP = eG
	goto V
W:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(k == 4) != 0 {
		goto bq
	}
	aM = an
br:
	eK = m.G1
	if aM != 0 {
		goto bs
	}
	cQ = 1
bt:
	if cQ == 0 {
		aW = d
		bN = aM
		bO = X
		bP = g
		bQ = G
		bR = e
		bS = C
		bT = j
		cb = J
		goto g
	}
	by = aM
	goto X
bq:
	m.StepsLeft = b - 1
	eI = Fn1662(m)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		n = d
		o = an
		p = X
		q = g
		r = G
		s = e
		t = C
		u = j
		x = J
		v = 4
		goto a
	}
	aM = eI
	goto br
bs:
	cQ = eK
	goto bt
Y:
	m.StepsLeft = b - 1
	eM = Fn1666(m, X, J)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		n = d
		o = by
		p = X
		q = g
		r = G
		s = e
		t = C
		u = j
		x = J
		v = 5
		goto a
	}
	Y = eM
	goto Z
aa:
	cR = by
	goto ab
ad:
	cS = 0
	cT = base.B2i32(g == cS)
	if cT == cS {
		goto bu
	}
bv:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g + eT
	eU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if eU != 0 {
		goto b
	}
	ap = aN
	h = 0
	aa = g
	ab = cT
	ac = C
	a8 = b9
	goto d
bu:
	base.MemoryCopy(m, aN+bz, L, g)
	goto bv
af:
	if Z <= 0 {
		goto bw
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ao = 0
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(L+ao))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ao+bD))))
	eW = base.B2i32(aO != cV)
	if aO != cV {
		aP = ao
		bF = bD
		bG = eW
		bH = aO
		goto m
	}
	bE = ao + 1
	eX = base.B2i32(Z != bE)
	if Z != bE {
		ao = bE
		goto bx
	}
	aP = Z
	bF = bD
	bG = eX
	bH = aO
m:
	aQ = d + 44
	bI = aP
	bJ = bF
	bK = bG
	bL = bH
	a7 = base.I64_extend_i32_u(aP)
	goto ag
bw:
	aP = 0
	bF = bA
	bG = bB
	bH = bC
	goto m
ah:
	m.StepsLeft = b - 1
	Fn2816(m, aQ, e, a7)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		n = d
		o = aQ
		p = bI
		q = bJ
		r = bK
		s = e
		t = bL
		u = j
		x = a7
		v = 6
		goto a
	}
	goto ai
aj:
	z = d + 44
	af = base.I64_extend_i32_s(f) - base.I64_extend_i32_s(h)
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2816(m, z, e, af)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		n = z
		o = ap
		p = h
		q = aa
		r = ab
		s = e
		t = ac
		u = j
		x = af
		v = 7
		goto a
	}
	goto am
an:
	e4 = base.B2i32(f == h)
	if f == h {
		as = z
		b1 = e4
		b2 = h
		aY = aa
		aZ = ab
		a0 = e
		a1 = ac
		a2 = j
		cd = af
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cX = f - h
	cY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cZ = cX + cY
	A = cX
	aR = cW
	O = cY
	H = cZ
	I = base.B2i32(uint32(cW) < uint32(cZ))
	goto ao
ap:
	if I == 0 {
		goto by
	}
	if aR != 0 {
		goto bz
	}
	c0 = 64
bA:
	a9 = base.I64_extend_i32_s(c0)
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(a9) < uint64(base.I64_extend_i32_u(H)) {
		a9 = a9 << 1
		goto bB
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	e8 = *(*int32)(unsafe.Add(a, _consts[63]))
	ad = e7
	aq = e8
	K = a9
	goto aq
by:
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = e6
	aV = O
	bM = e
	ca = af
	goto az
bz:
	c0 = aR
	goto bA
ar:
	c1 = e9
	goto as
at:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(k == 8) != 0 {
		goto bC
	}
	aS = aq
bD:
	fd = m.G1
	if aS != 0 {
		goto bE
	}
	c2 = 1
bF:
	if c2 == 0 {
		aX = z
		bU = A
		bV = h
		bW = ad
		bX = O
		bY = aS
		bZ = H
		b0 = I
		cc = K
		goto h
	}
	aT = aS
	goto au
bC:
	m.StepsLeft = b - 1
	fb = Fn1662(m)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		n = z
		o = A
		p = h
		q = ad
		r = O
		s = aq
		t = H
		u = I
		x = K
		v = 8
		goto a
	}
	aS = fb
	goto bD
bE:
	c2 = fd
	goto bF
av:
	m.StepsLeft = b - 1
	ff = Fn1666(m, ad, K)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		n = z
		o = A
		p = h
		q = ad
		r = O
		s = aT
		t = H
		u = I
		x = K
		v = 9
		goto a
	}
	ar = ff
	goto aw
ax:
	if ar == 0 {
		aX = z
		bU = A
		bV = h
		bW = ar
		bX = O
		bY = aT
		bZ = H
		b0 = I
		cc = K
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(K)
	fi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c3 = fi
	goto ay
aA:
	if A != 0 {
		goto bG
	}
bH:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c4 = A + fk
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c4
	as = z
	b1 = A
	b2 = c4
	aY = aU
	aZ = aV
	a0 = bM
	a1 = H
	a2 = I
	cd = ca
	goto i
bG:
	base.MemoryCopy(m, aU+aV, L+h, A)
	goto bH
aB:
	*(*int32)(unsafe.Add(a, uint32(aW)+44)) = 7
	fm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fm
	m.StepsLeft = b
	return
aC:
	*(*int32)(unsafe.Add(a, uint32(aX))) = 7
	goto aD
aE:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c5
	b3 = base.B2i32(f == c5)
	goto aF
aG:
	if b3 != 0 {
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b4 = base.B2i32(uint32(c6) < uint32(f))
	a3 = c6
	goto aH
aI:
	if b4 == 0 {
		goto bI
	}
	if a3 != 0 {
		goto bJ
	}
	c7 = 64
bK:
	ba = base.I64_extend_i32_s(c7)
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(ba) < uint64(base.I64_extend_i32_u(f)) {
		ba = ba << 1
		goto bL
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ft = *(*int32)(unsafe.Add(a, _consts[63]))
	at = ft
	au = fs
	aw = ba
	goto aJ
bI:
	fr = *(*int32)(unsafe.Add(a, uint32(c)+36))
	db = fr
	dc = 0
	goto aS
bJ:
	c7 = a3
	goto bK
aK:
	c8 = fu
	goto aL
aM:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(k == 10) != 0 {
		goto bM
	}
	b5 = at
bN:
	fy = m.G1
	if b5 != 0 {
		goto bO
	}
	c9 = 1
bP:
	if c9 == 0 {
		goto j
	}
	b6 = b5
	goto aN
bM:
	m.StepsLeft = b - 1
	fw = Fn1662(m)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		n = as
		o = at
		p = au
		q = aY
		r = aZ
		s = a0
		t = a1
		u = a2
		x = aw
		v = 10
		goto a
	}
	b5 = fw
	goto bN
bO:
	c9 = fy
	goto bP
aO:
	m.StepsLeft = b - 1
	fA = Fn1666(m, au, aw)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		n = as
		o = b6
		p = au
		q = aY
		r = aZ
		s = a0
		t = a1
		u = a2
		x = aw
		v = 11
		goto a
	}
	a4 = fA
	goto aP
aQ:
	da = b6
	goto aR
aT:
	if f != 0 {
		goto bQ
	}
bR:
	fF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f + fF
	goto e
bQ:
	base.MemoryCopy(m, dc+db, L, f)
	goto bR
aU:
	*(*int32)(unsafe.Add(a, uint32(as))) = 7
	goto e
aV:
	fI = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+58)) = uint8(fI)
	fJ = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(fJ)
	fK = *(*int32)(unsafe.Add(a, uint32(c)+72))
	fL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fL
	goto b
}
func Fn3326(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, dW, dX, dY, dZ, d0, e, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, ed, ee, ad, f, cz, cA, av, aw, ax, am, k, ay, az int32
	var aA, ae, s, ef, eg, eh, ei, ej, ek, el, l, em, en, aT, aU, c int32
	var eo, ep, cB, cC, cD, bH, bI, eq, cE, aV, er, es, et, eu, ev, an int32
	var ew, ex, ey, ez, eA, eB, aW, aX, bJ, cF, cG, bK, eC, eD, eE, eF int32
	var eG, eH, eI, aY, eJ, eK, af, aZ, ao, a0, eL, cH, eM, eN, eO, eP int32
	var a1, aB, a2, eQ, eR, cI, eS, a3, eT, eU, cJ, cK, eV, eW, eX, eY int32
	var bL, bM, bN, bO, eZ, e0, e1, e2, e3, e4, ap, e5, e6, e7, cL, e8 int32
	var bP, e9, cM, cN, fa, a4, S, fb, fc, cO, fd, n, fe, cP, aq, cQ int32
	var cR, cS, bQ, ff, fg, cT, cU, fh, a5, a6, ag, j, i, o, d, fi int32
	var fj, fk, p, fl, ah, fm, q, fn, fo, cV, cW, cX, cY, cZ, c0, a7 int32
	var c1, a8, bR, a9, bS, ar, fp, c2, fq, c3, fr, bT, fs, ba, ft, c4 int32
	var c5, c6, c7, bU, bV, c8, fu, c9, da, bW, db, dc, dd, de, df, T int32
	var aC, aD, aE, fv, bb, dg, dh, di, bc, bX, bd, as, aF, aG, be, bf int32
	var fw, bg, bh, fx, fy, fz, U, fA, bi, bj, fB, fC, fD, bk, fE, dj int32
	var bY, bZ, dk, bl, b0, b1, b2, dl, fF, fG, dm, b3, fH, fI, dn, do int32
	var fJ, bm, J, aH, K, L, at, t, ai, fK, fL, fM, u, fN, dp, fO int32
	var aj, dq, b4, bn, bo, bp, dr, fP, fQ, b5, fR, fS, b6, b7, b8, bq int32
	var ds, dt, b9, du, ca, fT, fU, cb, br, N, cc, cd, bs, dv, ce, dw int32
	var cf, fV, dx, dy, dz, cg, dA, dB, bt, dC, ch, dD, ci, cj, bu, aI int32
	var fW, ck, fX, dE, fY, dF, dG, fZ, dH, dI, dJ, cl, cm, cn, co, cp int32
	var cq, cr, cs, dK, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, f0, dL int32
	var f1, f2, f3, dM, f4, ct, f5, f6, f7, cu, f8, cv, O, aJ, aK, aL int32
	var aM, aN, aO, aP, V, aQ, aR, au, f9, ga, bF, dN, dO, dP, ak, al int32
	var W, X, Y, Z, r, aa, P, ab, Q, R, ac, gb, cw, dQ, dR, dS int32
	var cx, bG, gc, dT, gd, ge, gf, dU, gg, cy, gh, gi, gj, dV, aS, gk int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, gl, gm int32
	var gn, gp, gq, gr, g, gs, gt, gu int32
	h = 0
	dW = m.G1
	if dW == 2 {
		goto j
	}
	ad = l0
	f = l1
	cz = h
	cA = h
	av = h
	aw = h
	ax = h
	am = h
	k = h
	ay = h
	az = h
	aA = h
	ae = h
	s = h
k:
	ef = m.G1
	if ef == 2 {
		goto l
	}
	l = h
m:
	em = m.G1
	if em == 0 {
		goto n
	}
	aU = cz
	c = cA
o:
	eo = m.G1
	if eo == 0 {
		goto p
	}
	bI = aU
q:
	eq = m.G1
	cE = 0
	if base.B2i32(eq == cE)|base.B2i32(l == cE) != 0 {
		goto r
	}
	bP = ad
s:
	e9 = m.G1
	if e9 == 0 {
		aS = bP
		goto c
	}
	cM = bP
	cN = bI
t:
	fa = m.G1
	if fa == 0 {
		goto u
	}
	a4 = cM
	S = cN
v:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
	n = aA
x:
	fe = m.G1
	if fe == 0 {
		goto y
	}
	a5 = a4
	a6 = f
	ag = av
	j = aw
	i = ax
	o = ay
	d = az
z:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	p = am
B:
	fl = m.G1
	if fl == 0 {
		goto C
	}
	dh = a5
	di = a6
	bc = S
	bX = ag
	bd = j
	as = i
	aF = p
	aG = o
	be = d
	bf = n
D:
	fw = m.G1
	if fw == 0 {
		goto E
	}
	bg = dh
	bh = di
F:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
	U = bX
H:
	fA = m.G1
	if fA == 0 {
		goto I
	}
	bi = bg
	bj = bh
J:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(l == 4) != 0 {
		goto K
	}
	bk = bj
L:
	fE = m.G1
	if fE == 0 {
		goto M
	}
	bm = bi
	J = bk
	aH = bc
	K = bd
	L = k
	at = be
	t = bf
	ai = ae
N:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(l == 5) != 0 {
		goto O
	}
	u = aF
P:
	fN = m.G1
	if fN == 0 {
		goto Q
	}
	bv = bm
	bw = J
	bx = aH
	by = U
	bz = K
	bA = as
	bB = L
	bC = aG
	bD = ai
	bE = s
R:
	f0 = m.G1
	if bv != 0 {
		goto S
	}
	dL = 1
T:
	if dL != 0 {
		goto U
	}
V:
	f3 = m.G1
	if f3 == 0 {
		goto W
	}
	ct = bv
X:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(l == 7) != 0 {
		goto Y
	}
	cu = ct
Z:
	f8 = m.G1
	if f8 == 0 {
		aS = cu
		goto c
	}
	cv = cu
	O = bw
	aJ = bx
	aK = by
	aL = bz
	aM = bA
	aN = u
	aO = bB
	aP = bC
	V = at
	aQ = t
	aR = bD
	au = bE
e:
	f9 = m.G1
	if f9 == 0 {
		goto aa
	}
	dO = cv
	dP = O
ab:
	ak = dO
	al = dP
	W = aJ
	X = aK
	Y = aL
	Z = aM
	r = aN
	aa = aO
	P = aP
	ab = V
	Q = aQ
	R = aR
	ac = au
b:
	gb = m.G1
	if gb == 0 {
		goto ac
	}
	cx = ak
	bG = al
ad:
	gc = m.G1
	if bG != 0 {
		goto ae
	}
	dT = 1
af:
	if dT != 0 {
		goto ag
	}
ah:
	gf = m.G1
	if gf == 0 {
		goto ai
	}
	cy = cx
aj:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(l == 9) != 0 {
		goto ak
	}
	dV = cy
al:
	aS = dV
c:
	gk = m.G1
	if gk == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 56
	d0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ea = *(*int32)(unsafe.Add(a, uint32(e)+40))
	eb = *(*int32)(unsafe.Add(a, uint32(e)+44))
	ec = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ed = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ee = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = d1
	f = ee
	cz = d2
	cA = d3
	av = d4
	aw = d5
	ax = d6
	am = d7
	k = d8
	ay = d9
	az = ea
	aA = eb
	ae = ec
	s = ed
	goto k
a:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = I
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = H
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 56
	m.StepsLeft = b
	return 0
l:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	l = el
	goto m
n:
	en = m.G0
	aT = en - 32
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = ad
	aU = f & 1
	c = aT
	goto o
p:
	if aU != 0 {
		cM = ad
		cN = aU
		goto t
	}
	ep = base.B2i32(f == 0)
	if f == 0 {
		bH = ep
		goto f
	}
	cB = f & 2
	if cB != 0 {
		bH = cB
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	cD = base.B2i32(cC&31 == 10)
	if cC&31 == 10 {
		dh = ad
		di = f
		bc = cD
		bX = av
		bd = aw
		as = ax
		aF = am
		aG = ay
		be = az
		bf = aA
		goto D
	}
	bH = cD
f:
	bI = bH
	goto q
r:
	aV = 0
	er = m.G1
	if er == 2 {
		goto an
	}
	aW = ad
	aX = f
	bJ = 124
	cF = aV
	cG = aV
	bK = aV
ao:
	eC = m.G1
	if eC == 2 {
		goto ap
	}
	aY = aV
aq:
	eJ = m.G1
	if eJ == 0 {
		goto ar
	}
	aZ = bJ
	ao = cF
	a0 = cG
as:
	eL = m.G1
	cH = 0
	if base.B2i32(eL == cH)|base.B2i32(aY == cH) != 0 {
		goto at
	}
au:
	eN = m.G1
	if eN == 0 {
		goto av
	}
	a1 = aZ
	aB = a0
	a2 = bK
aw:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(aY == 1) != 0 {
		goto ax
	}
	a3 = a1
ay:
	eT = m.G1
	eU = m.G1
	if eU != 0 {
		goto az
	}
	cJ = base.B2i32(a3 != 10)
aA:
	if cJ != 0 {
		goto aB
	}
	cK = 1
aC:
	if cK != 0 {
		goto aD
	}
aE:
	eY = m.G1
	if eY == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e8 = m.G1
	if e8 == 1 {
		v = ad
		w = f
		x = bI
		y = av
		z = aw
		A = ax
		B = am
		C = k
		D = ay
		E = az
		F = aA
		G = ae
		H = s
		I = 0
		goto a
	}
	bP = cL
	goto s
an:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 24
	ev = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(an)))
	ex = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(an)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(an)+20))
	eB = *(*int32)(unsafe.Add(a, uint32(an)+4))
	aW = ew
	aX = eB
	bJ = ex
	cF = ey
	cG = ez
	bK = eA
	goto ao
d:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = bO
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aW
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = bN
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 24
	cL = 0
	goto g
ap:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	aY = eI
	goto aq
ar:
	eK = m.G0
	af = eK - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bJ
	aZ = af + 8
	ao = af
	a0 = af + 12
	goto as
at:
	m.StepsLeft = b - 1
	Fn5877(m, aZ, a0)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		bL = aZ
		bM = a0
		bN = bK
		bO = 0
		goto d
	}
	goto au
av:
	eO = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	a1 = eP
	aB = eO
	a2 = ao + 4
	goto aw
ax:
	m.StepsLeft = b - 1
	eR = Fn8124(m, 3279, a1, aB, a2)
	a = m.M
	b = m.StepsLeft
	cI = 1
	eS = m.G1
	if eS == cI {
		bL = a1
		bM = aB
		bN = a2
		bO = cI
		goto d
	}
	a3 = eR
	goto ay
az:
	cJ = aB
	goto aA
aB:
	cK = eT
	goto aC
aD:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(aY == 2) != 0 {
		goto aG
	}
aH:
	eX = m.G1
	if eX == 0 {
		goto aI
	}
	goto aE
aG:
	m.StepsLeft = b - 1
	Fn5878(m, aW, aX)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		bL = a3
		bM = aB
		bN = a2
		bO = 2
		goto d
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.G0 = ao + 16
	cL = a3
	goto g
u:
	a4 = c + 20
	S = c + 12
	goto v
w:
	m.StepsLeft = b - 1
	fc = Fn3325(m, a4, S)
	a = m.M
	b = m.StepsLeft
	cO = 1
	fd = m.G1
	if fd == cO {
		v = a4
		w = f
		x = S
		y = av
		z = aw
		A = ax
		B = am
		C = k
		D = ay
		E = az
		F = aA
		G = ae
		H = s
		I = cO
		goto a
	}
	n = fc
	goto x
y:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aq
	cQ = -1
	cR = f >> 1
	if cR == cQ {
		aS = cQ
		goto c
	}
	if cP == 0 {
		goto aJ
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bQ&16384 == 0 {
		goto aK
	}
	cT = int32(uint32(bQ)>>15) & 511
	cU = aq + 12
aL:
	fh = *(*int32)(unsafe.Add(a, _consts[72]))
	a5 = fh
	a6 = bQ
	ag = aq
	j = cU
	i = cP
	o = cR
	d = cT
	goto z
aJ:
	if n != 0 {
		goto aM
	}
	cS = f
aN:
	aS = cS
	goto c
aM:
	cS = -1
	goto aN
aK:
	ff = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	fg = *(*int32)(unsafe.Add(a, uint32(aq+16)))
	cT = ff
	cU = fg
	goto aL
A:
	m.StepsLeft = b - 1
	fj = Fn3246(m, a5, d, 0)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		v = a5
		w = a6
		x = S
		y = ag
		z = j
		A = i
		B = am
		C = k
		D = o
		E = d
		F = n
		G = ae
		H = s
		I = 2
		goto a
	}
	p = fj
	goto B
C:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if ah&16384 != 0 {
		goto aO
	}
	fm = *(*int32)(unsafe.Add(a, uint32(p+16)))
	q = fm
aP:
	fn = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(q))) = o | fn
	fo = base.B2i32(d < 2)
	if d < 2 {
		ak = fo
		al = a6
		W = S
		X = ag
		Y = j
		Z = i
		r = p
		aa = k
		P = o
		ab = d
		Q = n
		R = ah
		ac = q
		goto b
	}
	cV = 0
	cW = base.B2i32(cV <= o)
	if cW == cV {
		goto aQ
	}
	cX = 1
	cY = base.B2i32(i < 2)
	if cY == 0 {
		goto aR
	}
	df = cY
	T = cX
	aC = S
	aD = ag
	aE = k
aS:
	if n != 0 {
		cv = df
		O = T
		aJ = aC
		aK = aD
		aL = j
		aM = i
		aN = p
		aO = aE
		aP = o
		V = d
		aQ = n
		aR = ah
		au = q
		goto e
	}
	fv = base.B2i32(uint32(d) <= uint32(T))
	if uint32(d) <= uint32(T) {
		ak = fv
		al = T
		W = aC
		X = aD
		Y = j
		Z = i
		r = p
		aa = aE
		P = o
		ab = d
		Q = n
		R = ah
		ac = q
		goto b
	}
	bb = (d - T) << 2
	if bb == 0 {
		ak = bb
		al = T
		W = aC
		X = aD
		Y = j
		Z = i
		r = p
		aa = aE
		P = o
		ab = d
		Q = n
		R = ah
		ac = q
		goto b
	}
	dg = q + T<<2
	base.MemoryFill(m, dg, int32(0), bb)
	ak = bb
	al = dg
	W = aC
	X = aD
	Y = j
	Z = i
	r = p
	aa = aE
	P = o
	ab = d
	Q = n
	R = ah
	ac = q
	goto b
aO:
	q = p + 12
	goto aP
aQ:
	cv = cW
	O = 1
	aJ = S
	aK = ag
	aL = j
	aM = i
	aN = p
	aO = k
	aP = o
	V = d
	aQ = n
	aR = ah
	au = q
	goto e
aR:
	cZ = i - 1
	c0 = 3
	a7 = cZ & c0
	if uint32(c0) <= uint32(i-2) {
		goto aT
	}
	c4 = ag
	c5 = k
	c6 = cX
aU:
	c7 = c6 << 2
	bU = c7 + q
	bV = j + c7
	c8 = a7
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = fu
	c9 = 4
	da = bU + c9
	bW = c8 - 1
	if bW != 0 {
		bU = da
		bV = bV + c9
		c8 = bW
		goto aV
	}
	db = da
	dc = bW
	dd = c4
	de = c5
aW:
	df = db
	T = i
	aC = dc
	aD = dd
	aE = de
	goto aS
aT:
	c1 = 0
	a8 = c1
	bR = c1
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = a8 + q
	bS = 4
	ar = a8 + j
	fp = *(*int32)(unsafe.Add(a, uint32(ar+bS)))
	*(*int32)(unsafe.Add(a, uint32(a9+bS))) = fp
	c2 = 8
	fq = *(*int32)(unsafe.Add(a, uint32(ar+c2)))
	*(*int32)(unsafe.Add(a, uint32(a9+c2))) = fq
	c3 = 12
	fr = *(*int32)(unsafe.Add(a, uint32(ar+c3)))
	*(*int32)(unsafe.Add(a, uint32(a9+c3))) = fr
	bT = 16
	fs = *(*int32)(unsafe.Add(a, uint32(ar+bT)))
	*(*int32)(unsafe.Add(a, uint32(a9+bT))) = fs
	ba = bR + bS
	if cZ&-4 != ba {
		a8 = a8 + bT
		bR = ba
		goto aX
	}
	ft = base.B2i32(a7 == 0)
	if a7 == 0 {
		db = ft
		dc = a7
		dd = ar
		de = ba
		goto aW
	}
	c4 = ar
	c5 = ba
	c6 = bR + 5
	goto aU
E:
	bg = c + 20
	bh = c + 12
	goto F
G:
	m.StepsLeft = b - 1
	fy = Fn3325(m, bg, bh)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		v = bg
		w = bh
		x = bc
		y = bX
		z = bd
		A = as
		B = aF
		C = k
		D = aG
		E = be
		F = bf
		G = ae
		H = s
		I = 3
		goto a
	}
	U = fy
	goto H
I:
	bi = c + 16
	bj = c + 28
	goto J
K:
	m.StepsLeft = b - 1
	fC = Fn3325(m, bi, bj)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		v = bi
		w = bj
		x = bc
		y = U
		z = bd
		A = as
		B = aF
		C = k
		D = aG
		E = be
		F = bf
		G = ae
		H = s
		I = 4
		goto a
	}
	bk = fC
	goto L
M:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bZ <= bY {
		goto aY
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dk
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dj
	bl = dk
	b0 = bk
	b1 = bZ
	b2 = bY
	dl = U
aZ:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+1)))
	if fF&64 != 0 {
		goto a0
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bl+16)))
	dm = fG
a1:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+1)))
	if fH&64 != 0 {
		goto a2
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b3+16)))
	dn = fI
a3:
	if b0 != 0 {
		goto a4
	}
	do = b1
a5:
	fJ = *(*int32)(unsafe.Add(a, _consts[72]))
	bm = fJ
	J = b0
	aH = b1
	K = b2
	L = dn
	at = dl
	t = do
	ai = dm
	goto N
aY:
	bl = dj
	b0 = U
	b1 = bY
	b2 = bZ
	dl = bk
	goto aZ
a0:
	dm = bl + 12
	goto a1
a2:
	dn = b3 + 12
	goto a3
a4:
	do = b2
	goto a5
O:
	m.StepsLeft = b - 1
	fL = Fn3246(m, bm, t, 0)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		v = bm
		w = J
		x = aH
		y = U
		z = K
		A = as
		B = aF
		C = L
		D = aG
		E = at
		F = t
		G = ai
		H = s
		I = 5
		goto a
	}
	u = fL
	goto P
Q:
	dp = *(*int32)(unsafe.Add(a, uint32(u)))
	if dp&16384 != 0 {
		goto a6
	}
	fO = *(*int32)(unsafe.Add(a, uint32(u+16)))
	aj = fO
a7:
	if K <= 0 {
		goto a8
	}
	dq = 0
	if K != 1 {
		goto a9
	}
	ds = aH
	dt = U
	b9 = dq
	du = s
ba:
	ca = b9 << 2
	fT = *(*int32)(unsafe.Add(a, uint32(ca+ai)))
	fU = *(*int32)(unsafe.Add(a, uint32(ca+L)))
	*(*int32)(unsafe.Add(a, uint32(aj+ca))) = fT | fU
	cb = ds
	br = dt
	N = K
	cc = b9
	cd = du
h:
	if t <= N {
		cm = cb
		cn = br
		co = cc
		cp = L
		cq = aj
		cr = ai
		goto i
	}
	bs = (t - N) & 3
	if bs != 0 {
		goto bb
	}
	dA = bs
	dB = br
	bt = N
	dC = ai
bc:
	if 4294967292 < uint32(N-t) {
		cm = dA
		cn = dB
		co = bt
		cp = L
		cq = aj
		cr = dC
		goto i
	}
	ch = bt << 2
	dD = t - bt
	ci = L
	cj = aj
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = ch + cj
	aI = ch + ci
	fW = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = fW | J
	ck = 4
	fX = *(*int32)(unsafe.Add(a, uint32(aI+ck)))
	*(*int32)(unsafe.Add(a, uint32(bu+ck))) = fX | J
	dE = 8
	fY = *(*int32)(unsafe.Add(a, uint32(aI+dE)))
	dF = fY | J
	*(*int32)(unsafe.Add(a, uint32(bu+dE))) = dF
	dG = 12
	fZ = *(*int32)(unsafe.Add(a, uint32(aI+dG)))
	*(*int32)(unsafe.Add(a, uint32(bu+dG))) = fZ | J
	dH = 16
	dI = ci + dH
	dJ = cj + dH
	cl = dD - ck
	if cl != 0 {
		dD = cl
		ci = dI
		cj = dJ
		goto bd
	}
	cm = ch
	cn = aI
	co = cl
	cp = dI
	cq = dJ
	cr = dF
i:
	cs = J | at
	if cs != 0 {
		goto be
	}
	dK = 8192
bf:
	*(*int32)(unsafe.Add(a, uint32(u))) = dp&-8193 | dK
	bv = base.B2i32(cs == 0)
	bw = cs
	bx = cm
	by = cn
	bz = N
	bA = co
	bB = cp
	bC = cq
	bD = cr
	bE = cd
	goto R
a6:
	aj = u + 12
	goto a7
a8:
	cb = aH
	br = U
	N = 0
	cc = as
	cd = s
	goto h
a9:
	b4 = K & 2147483646
	bn = aj
	bo = ai
	bp = L
	dr = dq
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bp)))
	fQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = fP | fQ
	b5 = 4
	fR = *(*int32)(unsafe.Add(a, uint32(bp+b5)))
	fS = *(*int32)(unsafe.Add(a, uint32(bo+b5)))
	*(*int32)(unsafe.Add(a, uint32(bn+b5))) = fR | fS
	b6 = 8
	b7 = bp + b6
	b8 = bo + b6
	bq = dr + 2
	if b4 != bq {
		bn = bn + b6
		bo = b8
		bp = b7
		dr = bq
		goto bg
	}
	if K&1 == 0 {
		cb = b8
		br = b7
		N = K
		cc = bq
		cd = b4
		goto h
	}
	ds = b8
	dt = b7
	b9 = bq
	du = b4
	goto ba
bb:
	dv = N << 2
	ce = L + dv
	dw = bs
	cf = dv + aj
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ce)))
	dx = fV | J
	*(*int32)(unsafe.Add(a, uint32(cf))) = dx
	dy = 4
	dz = cf + dy
	cg = dw - 1
	if cg != 0 {
		ce = ce + dy
		dw = cg
		cf = dz
		goto bh
	}
	dA = cg
	dB = dz
	bt = bs + N
	dC = dx
	goto bc
be:
	dK = 0
	goto bf
S:
	dL = f0
	goto T
U:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(l == 6) != 0 {
		goto bi
	}
bj:
	goto V
bi:
	m.StepsLeft = b - 1
	Fn3259(m, u)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		v = bv
		w = bw
		x = bx
		y = by
		z = bz
		A = bA
		B = u
		C = bB
		D = bC
		E = at
		F = t
		G = bD
		H = bE
		I = 6
		goto a
	}
	goto bj
W:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 20
	dM = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dM
	f4 = *(*int32)(unsafe.Add(a, uint32(dM)))
	ct = f4
	goto X
Y:
	m.StepsLeft = b - 1
	f6 = Fn3261(m, u)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		v = ct
		w = bw
		x = bx
		y = by
		z = bz
		A = bA
		B = u
		C = bB
		D = bC
		E = at
		F = t
		G = bD
		H = bE
		I = 7
		goto a
	}
	cu = f6
	goto Z
aa:
	ga = base.B2i32(uint32(V) <= uint32(O))
	if uint32(V) <= uint32(O) {
		ak = ga
		al = O
		W = aJ
		X = aK
		Y = aL
		Z = aM
		r = aN
		aa = aO
		P = aP
		ab = V
		Q = aQ
		R = aR
		ac = au
		goto b
	}
	bF = (V - O) << 2
	if bF == 0 {
		ak = bF
		al = O
		W = aJ
		X = aK
		Y = aL
		Z = aM
		r = aN
		aa = aO
		P = aP
		ab = V
		Q = aQ
		R = aR
		ac = au
		goto b
	}
	dN = au + O<<2
	base.MemoryFill(m, dN, int32(255), bF)
	dO = bF
	dP = dN
	goto ab
ac:
	cw = 0
	dQ = base.B2i32(Q == cw) & base.B2i32(cw <= P)
	if dQ != 0 {
		goto bk
	}
	dR = cw
bl:
	dS = R&-8193 | dR
	*(*int32)(unsafe.Add(a, uint32(r))) = dS
	cx = dS
	bG = dQ
	goto ad
bk:
	dR = 8192
	goto bl
ae:
	dT = gc
	goto af
ag:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(l == 8) != 0 {
		goto bm
	}
bn:
	goto ah
bm:
	m.StepsLeft = b - 1
	Fn3259(m, r)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		v = cx
		w = bG
		x = W
		y = X
		z = Y
		A = Z
		B = r
		C = aa
		D = P
		E = ab
		F = Q
		G = R
		H = ac
		I = 8
		goto a
	}
	goto bn
ai:
	dU = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dU
	gg = *(*int32)(unsafe.Add(a, uint32(dU)))
	cy = gg
	goto aj
ak:
	m.StepsLeft = b - 1
	gi = Fn3261(m, r)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		v = cy
		w = bG
		x = W
		y = X
		z = Y
		A = Z
		B = r
		C = aa
		D = P
		E = ab
		F = Q
		G = R
		H = ac
		I = 9
		goto a
	}
	dV = gi
	goto al
am:
	m.G0 = c + 32
	m.StepsLeft = b
	return aS
}
func Fn3327(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, da, db, dc, dd, de, d, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, R, e, bO, bP, Z, N, S, aa, ab, ac, ad, H, dr int32
	var ds, dt, du, dv, dw, dx, h, dy, dz, ao, ap, c, dA, dB, bQ, bR int32
	var bS, a2, a3, dC, bT, aq, dD, dE, dF, dG, dH, T, dI, dJ, dK, dL int32
	var dM, dN, ar, as, a4, bU, bV, a5, dO, dP, dQ, dR, dS, dT, dU, at int32
	var dV, dW, O, au, U, av, dX, bW, dY, dZ, d0, d1, aw, ae, ax, d2 int32
	var d3, bX, d4, ay, d5, d6, bY, bZ, d7, d8, d9, ea, a6, a7, a8, a9 int32
	var eb, ec, ed, ee, ef, eg, V, eh, ei, ej, b0, ek, ba, el, W, b1 int32
	var em, az, aA, en, eo, b2, ep, I, eq, er, af, b3, b4, es, et, b5 int32
	var b6, eu, aB, aC, bb, i, y, J, ev, ew, ex, j, ey, z, b7, ez int32
	var X, eA, b8, b9, ca, cb, cc, cd, aD, bc, aE, bd, aF, eB, ce, eC int32
	var cf, be, eD, bf, eE, cg, ch, ci, cj, bg, bh, ck, eF, cl, cm, cn int32
	var co, cp, A, cq, cr, B, bi, bj, cs, ct, bk, k, cu, cv, cw, cx int32
	var bl, eG, cy, cz, bm, ag, aG, aH, aI, aJ, eH, cA, eI, eJ, eK, cB int32
	var eL, bn, eM, eN, eO, bo, eP, cC, cD, aK, aL, aM, ah, aN, bp, aO int32
	var P, aP, eQ, aQ, aR, eR, eS, eT, K, eU, aS, aT, eV, eW, eX, Q int32
	var eY, cE, aU, bq, cF, aV, cG, cH, cI, eZ, e0, cJ, br, e1, e2, cK int32
	var e3, ai, L, aj, C, D, E, Y, e4, e5, e6, F, e7, cL, e8, ak int32
	var cM, bs, aW, aX, aY, cN, e9, fa, bt, fb, fc, bu, cO, bv, bw, cP int32
	var cQ, cR, aZ, fd, fe, a0, a1, G, bx, by, cS, bz, bA, cT, ff, cU int32
	var cV, cW, cX, cY, cZ, bB, c0, bC, bD, c1, al, am, fg, bE, fh, c2 int32
	var fi, c3, fj, c4, c5, c6, bF, bG, bH, fk, c7, bI, an, bJ, bK, bL int32
	var bM, fl, c8, fm, fn, fo, fp, fq, fr, c9, bN, fs, l, n, o, p int32
	var q, r, s, t, u, v, w, x, ft, fu, fv, fw, fx, fy, f, fz int32
	var fA, fB int32
	g = 0
	da = m.G1
	if da == 2 {
		goto i
	}
	R = l0
	e = l1
	bO = g
	bP = g
	Z = g
	N = g
	S = g
	aa = g
	ab = g
	ac = g
	ad = g
	H = g
j:
	dr = m.G1
	if dr == 2 {
		goto k
	}
	h = g
l:
	dy = m.G1
	if dy == 0 {
		goto m
	}
	ap = bO
	c = bP
n:
	dA = m.G1
	if dA == 0 {
		goto o
	}
	a3 = ap
p:
	dC = m.G1
	bT = 0
	if base.B2i32(dC == bT)|base.B2i32(h == bT) != 0 {
		goto q
	}
	ba = e
r:
	el = m.G1
	if el == 0 {
		bN = ba
		goto c
	}
	W = ba
	b1 = a3
s:
	em = m.G1
	if em == 0 {
		goto t
	}
	az = R
	aA = b1
u:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	I = ac
w:
	eq = m.G1
	if eq == 0 {
		goto x
	}
	aB = az
	aC = aA
	bb = Z
	i = aa
	y = ab
	J = ad
y:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
	j = S
A:
	ey = m.G1
	if ey == 0 {
		goto B
	}
	bm = aB
	ag = W
	aG = aC
	aH = bb
	aI = N
	aJ = H
C:
	eH = m.G1
	if ag != 0 {
		goto D
	}
	cA = 1
E:
	if cA != 0 {
		goto F
	}
G:
	eK = m.G1
	if eK == 0 {
		goto H
	}
	bn = bm
I:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
	bo = ag
K:
	eP = m.G1
	if eP == 0 {
		bN = bo
		goto c
	}
	cC = bn
	cD = bo
	aK = aG
	aL = aH
	aM = aI
	ah = j
	aN = i
	bp = y
	aO = I
	P = J
	aP = aJ
L:
	eQ = m.G1
	if eQ == 0 {
		goto M
	}
	aQ = cC
	aR = cD
N:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
	K = bp
P:
	eU = m.G1
	if eU == 0 {
		goto Q
	}
	aS = aQ
	aT = aR
R:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(h == 6) != 0 {
		goto S
	}
	Q = aO
T:
	eY = m.G1
	if eY == 0 {
		goto U
	}
	ai = aS
	L = aT
	aj = aK
	C = aL
	D = aM
	E = aN
	Y = aP
V:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(h == 7) != 0 {
		goto W
	}
	F = ah
X:
	e7 = m.G1
	if e7 == 0 {
		goto Y
	}
	bI = ai
	an = L
	bJ = aj
	bK = C
	bL = D
	bM = P
Z:
	fl = m.G1
	if an != 0 {
		goto aa
	}
	c8 = 1
ab:
	if c8 != 0 {
		goto ac
	}
ad:
	fo = m.G1
	if fo == 0 {
		goto ae
	}
af:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(h == 9) != 0 {
		goto ag
	}
	c9 = an
ah:
	bN = c9
c:
	fs = m.G1
	if fs == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 48
	de = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	dg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	di = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+36))
	do = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = df
	e = dq
	bO = dg
	bP = dh
	Z = di
	N = dj
	S = dk
	aa = dl
	ab = dm
	ac = do
	ad = dn
	H = dp
	goto j
a:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = x
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = w
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 48
	m.StepsLeft = b
	return 0
k:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	h = dx
	goto l
m:
	dz = m.G0
	ao = dz - 32
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = R
	ap = e & 1
	c = ao
	goto n
o:
	if ap != 0 {
		W = e
		b1 = ap
		goto s
	}
	dB = base.B2i32(e == 0)
	if e == 0 {
		a2 = dB
		goto d
	}
	bQ = e & 2
	if bQ != 0 {
		a2 = bQ
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	bS = base.B2i32(bR&31 == 10)
	if bR&31 == 10 {
		cC = R
		cD = e
		aK = bS
		aL = Z
		aM = N
		ah = S
		aN = aa
		bp = ab
		aO = ac
		P = ad
		aP = H
		goto L
	}
	a2 = bS
d:
	a3 = a2
	goto p
q:
	aq = 0
	dD = m.G1
	if dD == 2 {
		goto aj
	}
	ar = R
	as = e
	a4 = 94
	bU = aq
	bV = aq
	a5 = aq
ak:
	dO = m.G1
	if dO == 2 {
		goto al
	}
	at = aq
am:
	dV = m.G1
	if dV == 0 {
		goto an
	}
	au = a4
	U = bU
	av = bV
ao:
	dX = m.G1
	bW = 0
	if base.B2i32(dX == bW)|base.B2i32(at == bW) != 0 {
		goto ap
	}
aq:
	dZ = m.G1
	if dZ == 0 {
		goto ar
	}
	aw = au
	ae = av
	ax = a5
as:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(at == 1) != 0 {
		goto at
	}
	ay = aw
au:
	d5 = m.G1
	d6 = m.G1
	if d6 != 0 {
		goto av
	}
	bY = base.B2i32(ay != 10)
aw:
	if bY != 0 {
		goto ax
	}
	bZ = 1
ay:
	if bZ != 0 {
		goto az
	}
aA:
	ea = m.G1
	if ea == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ek = m.G1
	if ek == 1 {
		l = R
		n = e
		o = a3
		p = Z
		q = N
		r = S
		s = aa
		t = ab
		u = ac
		v = ad
		w = H
		x = 0
		goto a
	}
	ba = b0
	goto r
aj:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 24
	dH = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(T)))
	dJ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(T)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(T)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ar = dI
	as = dN
	a4 = dJ
	bU = dK
	bV = dL
	a5 = dM
	goto ak
b:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = a9
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(V))) = ar
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = a8
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 24
	b0 = 0
	goto e
al:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	at = dU
	goto am
an:
	dW = m.G0
	O = dW - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a4
	au = O + 8
	U = O
	av = O + 12
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5877(m, au, av)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		a6 = au
		a7 = av
		a8 = a5
		a9 = 0
		goto b
	}
	goto aq
ar:
	d0 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aw = d1
	ae = d0
	ax = U + 4
	goto as
at:
	m.StepsLeft = b - 1
	d3 = Fn8124(m, 3279, aw, ae, ax)
	a = m.M
	b = m.StepsLeft
	bX = 1
	d4 = m.G1
	if d4 == bX {
		a6 = aw
		a7 = ae
		a8 = ax
		a9 = bX
		goto b
	}
	ay = d3
	goto au
av:
	bY = ae
	goto aw
ax:
	bZ = d5
	goto ay
az:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(at == 2) != 0 {
		goto aC
	}
aD:
	d9 = m.G1
	if d9 == 0 {
		goto aE
	}
	goto aA
aC:
	m.StepsLeft = b - 1
	Fn5878(m, ar, as)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		a6 = ay
		a7 = ae
		a8 = ax
		a9 = 2
		goto b
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.G0 = U + 16
	b0 = ay
	goto e
t:
	az = c + 20
	aA = c + 12
	goto u
v:
	m.StepsLeft = b - 1
	eo = Fn3325(m, az, aA)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	ep = m.G1
	if ep == b2 {
		l = az
		n = W
		o = aA
		p = Z
		q = N
		r = S
		s = aa
		t = ab
		u = ac
		v = ad
		w = H
		x = b2
		goto a
	}
	I = eo
	goto w
x:
	er = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = af
	b3 = *(*int32)(unsafe.Add(a, uint32(af)))
	b4 = b3 & 16384
	if b4 == 0 {
		goto aF
	}
	b5 = af + 12
	b6 = int32(uint32(b3)>>15) & 511
aG:
	eu = *(*int32)(unsafe.Add(a, _consts[72]))
	aB = W >> 1
	aC = eu
	bb = b4
	i = b6
	y = er
	J = b5
	goto y
aF:
	es = *(*int32)(unsafe.Add(a, uint32(af+16)))
	et = *(*int32)(unsafe.Add(a, uint32(af+12)))
	b5 = es
	b6 = et
	goto aG
z:
	m.StepsLeft = b - 1
	ew = Fn3246(m, aC, i, 0)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		l = aB
		n = W
		o = aC
		p = bb
		q = N
		r = S
		s = i
		t = y
		u = I
		v = J
		w = H
		x = 2
		goto a
	}
	j = ew
	goto A
B:
	z = W >> 31
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b7&16384 != 0 {
		goto aH
	}
	ez = *(*int32)(unsafe.Add(a, uint32(j+16)))
	X = ez
aI:
	eA = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(X))) = eA ^ aB
	if 2 <= y {
		goto aJ
	}
	A = 1
	cq = N
	cr = H
aK:
	if i <= A {
		bl = A
		goto f
	}
	B = z ^ I
	bi = (i - A) & 7
	if bi != 0 {
		goto aL
	}
	bk = A
aM:
	if 4294967288 < uint32(A-i) {
		bl = A
		goto f
	}
	k = X + bk<<2
	cu = i - bk
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	*(*int32)(unsafe.Add(a, uint32(k+28))) = B
	*(*int32)(unsafe.Add(a, uint32(k+24))) = B
	*(*int32)(unsafe.Add(a, uint32(k+20))) = B
	*(*int32)(unsafe.Add(a, uint32(k+16))) = B
	*(*int32)(unsafe.Add(a, uint32(k+12))) = B
	cv = 8
	*(*int32)(unsafe.Add(a, uint32(k+cv))) = B
	cw = k + 4
	*(*int32)(unsafe.Add(a, uint32(cw))) = B
	cx = cu - cv
	if cx != 0 {
		k = k + 32
		cu = cx
		goto aN
	}
	bl = cw
f:
	eG = base.B2i32(z == I)
	if z == I {
		goto aO
	}
	cy = 0
aP:
	cz = b7&-8193 | cy
	*(*int32)(unsafe.Add(a, uint32(j))) = cz
	bm = cz
	ag = eG
	aG = z
	aH = bl
	aI = cq
	aJ = cr
	goto C
aH:
	X = j + 12
	goto aI
aJ:
	b8 = 1
	b9 = y - b8
	ca = 3
	cb = b9 & ca
	if uint32(ca) <= uint32(y-2) {
		goto aQ
	}
	ch = H
	ci = b8
aR:
	cj = ci << 2
	bg = cj + X
	bh = J + cj
	ck = cb
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bh)))
	cl = eF ^ z
	*(*int32)(unsafe.Add(a, uint32(bg))) = cl
	cm = 4
	cn = ck - 1
	if cn != 0 {
		bg = bg + cm
		bh = bh + cm
		ck = cn
		goto aS
	}
	co = cl
	cp = ch
aT:
	A = y
	cq = co
	cr = cp
	goto aK
aQ:
	cc = b9 & -4
	cd = 0
	aD = cd
	bc = cd
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = aD + X
	bd = 4
	aF = aD + J
	eB = *(*int32)(unsafe.Add(a, uint32(aF+bd)))
	*(*int32)(unsafe.Add(a, uint32(aE+bd))) = eB ^ z
	ce = 8
	eC = *(*int32)(unsafe.Add(a, uint32(aF+ce)))
	*(*int32)(unsafe.Add(a, uint32(aE+ce))) = eC ^ z
	cf = 12
	be = aE + cf
	eD = *(*int32)(unsafe.Add(a, uint32(aF+cf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = eD ^ z
	bf = 16
	eE = *(*int32)(unsafe.Add(a, uint32(aF+bf)))
	*(*int32)(unsafe.Add(a, uint32(aE+bf))) = eE ^ z
	cg = bc + bd
	if cg != cc {
		aD = aD + bf
		bc = cg
		goto aU
	}
	if cb == 0 {
		co = cc
		cp = be
		goto aT
	}
	ch = be
	ci = bc + 5
	goto aR
aL:
	bj = X + A<<2
	cs = bi
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = B
	ct = cs - 1
	if ct != 0 {
		bj = bj + 4
		cs = ct
		goto aV
	}
	bk = A + bi
	goto aM
aO:
	cy = 8192
	goto aP
D:
	cA = eH
	goto E
F:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(h == 3) != 0 {
		goto aW
	}
aX:
	goto G
aW:
	m.StepsLeft = b - 1
	Fn3259(m, j)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		l = bm
		n = ag
		o = aG
		p = aH
		q = aI
		r = j
		s = i
		t = y
		u = I
		v = J
		w = aJ
		x = 3
		goto a
	}
	goto aX
H:
	cB = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cB
	eL = *(*int32)(unsafe.Add(a, uint32(cB)))
	bn = eL
	goto I
J:
	m.StepsLeft = b - 1
	eN = Fn3261(m, j)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		l = bn
		n = ag
		o = aG
		p = aH
		q = aI
		r = j
		s = i
		t = y
		u = I
		v = J
		w = aJ
		x = 4
		goto a
	}
	bo = eN
	goto K
M:
	aQ = c + 20
	aR = c + 12
	goto N
O:
	m.StepsLeft = b - 1
	eS = Fn3325(m, aQ, aR)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		l = aQ
		n = aR
		o = aK
		p = aL
		q = aM
		r = ah
		s = aN
		t = bp
		u = aO
		v = P
		w = aP
		x = 5
		goto a
	}
	K = eS
	goto P
Q:
	aS = c + 16
	aT = c + 28
	goto R
S:
	m.StepsLeft = b - 1
	eW = Fn3325(m, aS, aT)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		l = aS
		n = aT
		o = aK
		p = aL
		q = aM
		r = ah
		s = aN
		t = K
		u = aO
		v = P
		w = aP
		x = 6
		goto a
	}
	Q = eW
	goto T
U:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aU <= bq {
		goto aY
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cE
	aV = cF
	cG = bq
	cH = aU
	cI = Q
aZ:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	if eZ&64 != 0 {
		goto a0
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aV+16)))
	cJ = e0
a1:
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+1)))
	if e1&64 != 0 {
		goto a2
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(br+16)))
	cK = e2
a3:
	e3 = *(*int32)(unsafe.Add(a, _consts[72]))
	ai = e3
	L = cI
	aj = aU
	C = cK
	D = cG
	E = cH
	Y = cJ
	goto V
aY:
	aV = cE
	cG = aU
	cH = bq
	cI = K
	goto aZ
a0:
	cJ = aV + 12
	goto a1
a2:
	cK = br + 12
	goto a3
W:
	m.StepsLeft = b - 1
	e5 = Fn3246(m, ai, E, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		l = ai
		n = L
		o = aj
		p = C
		q = D
		r = ah
		s = E
		t = K
		u = Q
		v = P
		w = Y
		x = 7
		goto a
	}
	F = e5
	goto X
Y:
	cL = *(*int32)(unsafe.Add(a, uint32(F)))
	if cL&16384 != 0 {
		goto a4
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(F+16)))
	ak = e8
a5:
	if D <= 0 {
		goto a6
	}
	cM = 0
	if D != 1 {
		goto a7
	}
	cP = aj
	cQ = cM
	cR = P
a8:
	aZ = cQ << 2
	fd = *(*int32)(unsafe.Add(a, uint32(aZ+Y)))
	fe = *(*int32)(unsafe.Add(a, uint32(aZ+C)))
	*(*int32)(unsafe.Add(a, uint32(ak+aZ))) = fd ^ fe
	a0 = aZ
	a1 = cP
	G = D
	bx = cR
g:
	if E <= G {
		bF = a0
		bG = a1
		bH = C
		goto h
	}
	by = (E - G) & 3
	if by != 0 {
		goto a9
	}
	cY = a0
	cZ = a1
	bB = G
ba:
	if 4294967292 < uint32(G-E) {
		bF = cY
		bG = cZ
		bH = C
		goto h
	}
	c0 = bB << 2
	bC = ak
	bD = C
	c1 = E - bB
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = bC + c0
	am = c0 + bD
	fg = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = fg ^ L
	bE = 4
	fh = *(*int32)(unsafe.Add(a, uint32(am+bE)))
	*(*int32)(unsafe.Add(a, uint32(al+bE))) = fh ^ L
	c2 = 8
	fi = *(*int32)(unsafe.Add(a, uint32(am+c2)))
	*(*int32)(unsafe.Add(a, uint32(al+c2))) = fi ^ L
	c3 = 12
	fj = *(*int32)(unsafe.Add(a, uint32(am+c3)))
	*(*int32)(unsafe.Add(a, uint32(al+c3))) = fj ^ L
	c4 = 16
	c5 = bD + c4
	c6 = c1 - bE
	if c6 != 0 {
		bC = bC + c4
		bD = c5
		c1 = c6
		goto bb
	}
	bF = al
	bG = am
	bH = c5
h:
	fk = base.B2i32(K == Q)
	if K == Q {
		goto bc
	}
	c7 = 0
bd:
	*(*int32)(unsafe.Add(a, uint32(F))) = cL&-8193 | c7
	bI = bF
	an = fk
	bJ = bG
	bK = bH
	bL = G
	bM = bx
	goto Z
a4:
	ak = F + 12
	goto a5
a6:
	a0 = ai
	a1 = aj
	G = 0
	bx = P
	goto g
a7:
	bs = D & 2147483646
	aW = ak
	aX = C
	aY = Y
	cN = cM
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	fa = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = e9 ^ fa
	bt = 4
	fb = *(*int32)(unsafe.Add(a, uint32(aX+bt)))
	fc = *(*int32)(unsafe.Add(a, uint32(aY+bt)))
	*(*int32)(unsafe.Add(a, uint32(aW+bt))) = fb ^ fc
	bu = 8
	cO = aW + bu
	bv = aX + bu
	bw = cN + 2
	if bs != bw {
		aW = cO
		aX = bv
		aY = aY + bu
		cN = bw
		goto be
	}
	if D&1 == 0 {
		a0 = cO
		a1 = bv
		G = D
		bx = bs
		goto g
	}
	cP = bv
	cQ = bw
	cR = bs
	goto a8
a9:
	cS = G << 2
	bz = C + cS
	bA = ak + cS
	cT = by
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = ff ^ L
	cU = 4
	cV = bz + cU
	cW = bA + cU
	cX = cT - 1
	if cX != 0 {
		bz = cV
		bA = cW
		cT = cX
		goto bf
	}
	cY = cV
	cZ = cW
	bB = by + G
	goto ba
bc:
	c7 = 8192
	goto bd
aa:
	c8 = fl
	goto ab
ac:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(h == 8) != 0 {
		goto bg
	}
bh:
	goto ad
bg:
	m.StepsLeft = b - 1
	Fn3259(m, F)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		l = bI
		n = an
		o = bJ
		p = bK
		q = bL
		r = F
		s = E
		t = K
		u = Q
		v = bM
		w = Y
		x = 8
		goto a
	}
	goto bh
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 16
	goto af
ag:
	m.StepsLeft = b - 1
	fq = Fn3261(m, F)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		l = bI
		n = an
		o = bJ
		p = bK
		q = bL
		r = F
		s = E
		t = K
		u = Q
		v = bM
		w = Y
		x = 9
		goto a
	}
	c9 = fq
	goto ah
ai:
	m.G0 = c + 32
	m.StepsLeft = b
	return bN
}
func Fn3495(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, cT, cU, cV, cW, cX, D, cY, cZ, c0, c1, c2, c3, d, p, bF int32
	var K, L, bG, c4, c5, c6, c7, c8, c9, da, c, db, dc, bH, al, v int32
	var dd, bI, bJ, de, bK, bL, df, r, am, N, dg, bM, O, dh, an, di int32
	var bN, bO, dj, dk, dl, dm, dn, a2, do, dp, dq, P, a3, bP, dr, ds int32
	var dt, du, dv, dw, dx, bQ, dy, Q, dz, bR, bS, dA, dB, ao, dC, bT int32
	var dD, dE, ap, dF, dG, dH, dI, dJ, dK, a4, dL, dM, dN, a5, dO, aq int32
	var dP, bU, a6, dQ, ar, dR, a7, dS, dT, bV, n, bW, bX, dU, bY, dV int32
	var bZ, R, as, s, dW, b0, S, dX, at, dY, b1, dZ, d0, d1, d2, d3 int32
	var a8, d4, d5, d6, T, a9, b2, d7, d8, d9, ea, eb, ec, ed, b3, ee int32
	var U, ef, b4, b5, eg, eh, au, ei, b6, ej, ek, av, el, em, en, eo int32
	var ep, eq, ba, er, es, et, bb, eu, aw, ev, b7, bc, ew, ax, ex, b8 int32
	var ey, ez, b9, ca, B, t, eA, cb, cc, V, W, eB, bd, X, eC, cd int32
	var eD, eE, eF, be, eG, Y, eH, eI, ay, ce, eJ, eK, eL, bf, eM, Z int32
	var eN, eO, az, eP, cf, eQ, eR, eS, bg, eT, aa, eU, eV, eW, ab, aA int32
	var eX, eY, eZ, aB, e0, e1, e2, bh, e3, l, e, aC, y, z, e4, e5 int32
	var aD, e6, e7, e8, bi, e9, aE, fa, cg, aF, fb, ch, fc, aG, bj, fd int32
	var bk, fe, ff, fg, fh, fi, ci, fj, fk, bl, cj, fl, fm, fn, fo, fp int32
	var fq, fr, ck, fs, A, cl, ft, fu, fv, E, aH, cm, fw, F, cn, fx int32
	var fy, bm, bn, fz, co, cp, fA, fB, cq, fC, cr, bo, fD, fE, fF, fG int32
	var fH, fI, fJ, cs, fK, fL, fM, ac, fN, aI, fO, ct, aJ, fP, fQ, aK int32
	var fR, cu, fS, fT, aL, fU, cv, aM, fV, cw, fW, fX, fY, fZ, f0, aN int32
	var f1, f2, f3, f4, bp, bq, br, cx, f5, f6, f7, f8, f9, ga, gb, bs int32
	var gc, gd, G, aO, aP, C, ge, cy, gf, gg, gh, gi, bt, gj, bu, gk int32
	var gl, cz, gm, cA, cB, gn, gp, gq, gr, gs, gt, aQ, gu, gv, gw, cC int32
	var gx, bv, gy, w, ad, gz, cD, ae, gA, gB, u, aR, q, gC, cE, af int32
	var gD, aS, gE, cF, gF, gG, gH, gI, gJ, bw, gK, gL, gM, ag, bx, cG int32
	var gN, gO, gP, gQ, gR, gS, gT, cH, gU, ah, gV, cI, cJ, gW, gX, aT int32
	var gY, cK, gZ, g0, aU, g1, g2, g3, g4, g5, g6, by, g7, g8, g9, bz int32
	var ha, aV, hb, cL, bA, hc, hd, cM, he, hf, cN, o, H, hg, cO, hh int32
	var bB, ai, hi, cP, hj, hk, hl, bC, hm, aj, hn, ho, aW, cQ, hp, hq int32
	var hr, bD, hs, ak, ht, hu, aX, hv, cR, hw, hx, hy, bE, hz, aY, hA int32
	var hB, hC, aZ, a0, hD, hE, hF, a1, hG, hH, hI, cS, x, hJ, f, g int32
	var h, i, j, k, hK, hL, hM, hN, hO, hP, I, hQ, hR, hS int32
	var hT float64
	J = 0
	cT = m.G1
	if cT == 2 {
		goto D
	}
	d = l0
	p = l1
	bF = J
	K = J
	L = J
	bG = J
E:
	c4 = m.G1
	if c4 == 2 {
		goto F
	}
	c = J
G:
	db = m.G1
	if db == 0 {
		goto H
	}
	al = bF
	v = bG
I:
	dd = m.G1
	if dd == 0 {
		goto J
	}
	r = al
	am = K
	N = L
K:
	dg = m.G1
	if dg == 0 {
		goto L
	}
	an = am
M:
	di = m.G1
	bN = 0
	if base.B2i32(di == bN)|base.B2i32(c == bN) != 0 {
		goto N
	}
	aq = an
O:
	dP = m.G1
	if aq != 0 {
		goto P
	}
	bU = 1
Q:
	if bU == 0 {
		n = r
		bW = aq
		bX = N
		goto R
	}
	a6 = aq
S:
	dQ = m.G1
	if dQ == 0 {
		goto T
	}
	ar = N
U:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(c == 1) != 0 {
		goto V
	}
	bV = r
W:
	n = bV
	bW = a6
	bX = ar
R:
	dU = m.G1
	if dU == 0 {
		goto X
	}
	R = p
	as = bW
	s = bX
Y:
	dW = m.G1
	if dW == 0 {
		goto Z
	}
	at = as
aa:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(c == 2) != 0 {
		goto ab
	}
	aw = at
ac:
	ev = m.G1
	if aw != 0 {
		goto ad
	}
	b7 = 1
ae:
	if b7 == 0 {
		ca = R
		B = aw
		t = s
		goto af
	}
	bc = aw
ag:
	ew = m.G1
	if ew == 0 {
		goto ah
	}
	ax = R
ai:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(c == 3) != 0 {
		goto aj
	}
	b9 = s
ak:
	ca = ax
	B = bc
	t = b9
af:
	eA = m.G1
	if eA == 0 {
		goto al
	}
	bd = d
	X = ca
am:
	eC = m.G1
	if n != 0 {
		goto an
	}
	cd = 1
ao:
	if cd != 0 {
		goto ap
	}
	Y = X
aq:
	eH = m.G1
	eI = m.G1
	if eI != 0 {
		goto ar
	}
	ay = base.B2i32(n&3 == 0)
as:
	if ay != 0 {
		goto at
	}
	ce = 1
au:
	if ce != 0 {
		goto av
	}
	Z = Y
aw:
	eN = m.G1
	if eN == 0 {
		goto ax
	}
	az = ay
ay:
	eP = m.G1
	if az != 0 {
		goto az
	}
	cf = 1
aA:
	if cf != 0 {
		goto aB
	}
	aa = Z
aC:
	eU = m.G1
	if eU == 0 {
		goto aD
	}
	ab = az
	aA = n
aE:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(c == 7) != 0 {
		goto aF
	}
	aB = aA
aG:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(c == 8) != 0 {
		goto aH
	}
	bh = aa
aI:
	e3 = m.G1
	if e3 == 0 {
		x = bh
		goto b
	}
	l = ab
	e = bh
	aC = aB
	y = B
	z = t
j:
	e4 = m.G1
	if e4 == 0 {
		goto aJ
	}
	aD = aC
aK:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(c == 9) != 0 {
		goto aL
	}
	bi = aD
aM:
	e9 = m.G1
	if e9 != 0 {
		goto aN
	}
	aE = base.B2i32(bi == 0)
aO:
	fa = m.G1
	if fa == 0 {
		goto aP
	}
	aF = aE
aQ:
	fb = m.G1
	if fb == 0 {
		goto aR
	}
	bj = aF
aS:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(c == 10) != 0 {
		goto aT
	}
	aI = bj
aU:
	fO = m.G1
	if fO == 0 {
		goto aV
	}
	aJ = aI
k:
	fP = m.G1
	if fP == 0 {
		goto aW
	}
	aK = aJ
aX:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(c == 11) != 0 {
		goto aY
	}
	aL = aK
aZ:
	fU = m.G1
	if aL != 0 {
		goto a0
	}
	cv = 1
a1:
	if cv == 0 {
		w = e
		ad = aL
		goto d
	}
	aM = aL
r:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(c == 12) != 0 {
		goto a2
	}
	bv = e
a3:
	gy = m.G1
	if gy == 0 {
		x = bv
		goto b
	}
	w = bv
	ad = aM
d:
	gz = m.G1
	if gz == 0 {
		goto a4
	}
	u = ad
	aR = y
	q = z
a5:
	gC = m.G1
	if gC == 0 {
		goto a6
	}
	aS = aR
a7:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(c == 13) != 0 {
		goto a8
	}
	aV = aS
a9:
	hb = m.G1
	if aV != 0 {
		goto ba
	}
	cL = 1
bb:
	if cL == 0 {
		o = u
		H = aV
		goto bc
	}
	bA = aV
bd:
	hc = m.G1
	if hc == 0 {
		goto be
	}
bf:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(c == 14) != 0 {
		goto bg
	}
	cN = u
bh:
	o = cN
	H = bA
bc:
	hg = m.G1
	if hg == 0 {
		goto bi
	}
	bB = l
	ai = w
bj:
	hi = m.G1
	if o != 0 {
		goto bk
	}
	cP = 1
bl:
	if cP != 0 {
		goto bm
	}
	aj = ai
bn:
	hn = m.G1
	ho = m.G1
	if ho != 0 {
		goto bo
	}
	aW = base.B2i32(o&3 == 0)
bp:
	if aW != 0 {
		goto bq
	}
	cQ = 1
br:
	if cQ != 0 {
		goto bs
	}
	ak = aj
bt:
	ht = m.G1
	if ht == 0 {
		goto bu
	}
	aX = aW
bv:
	hv = m.G1
	if aX != 0 {
		goto bw
	}
	cR = 1
bx:
	if cR != 0 {
		goto by
	}
	aY = ak
bz:
	hA = m.G1
	if hA == 0 {
		goto bA
	}
	aZ = aX
	a0 = o
bB:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(c == 18) != 0 {
		goto bC
	}
	a1 = aY
bD:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(c == 19) != 0 {
		goto bE
	}
	cS = a1
bF:
	x = cS
b:
	hJ = m.G1
	if hJ == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 24
	cX = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(D)))
	cZ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = cY
	p = c3
	bF = cZ
	K = c0
	L = c1
	bG = c2
	goto E
a:
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = k
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 4
	hP = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = v
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 24
	m.StepsLeft = b
	return 0
F:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	c = da
	goto G
H:
	dc = m.G0
	bH = dc - 48
	m.G0 = bH
	al = base.B2i32(p == 0)
	v = bH
	goto I
J:
	if al != 0 {
		l = d
		e = p
		aC = al
		y = K
		z = L
		goto j
	}
	bI = p & 3
	if bI != 0 {
		l = d
		e = p
		aC = bI
		y = K
		z = L
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	de = base.B2i32(bJ&31 != 14)
	if bJ&31 != 14 {
		l = d
		e = p
		aC = de
		y = K
		z = L
		goto j
	}
	bK = 12
	bL = *(*int32)(unsafe.Add(a, uint32(p+bK)))
	df = *(*int32)(unsafe.Add(a, uint32(d+bK)))
	r = df
	am = base.B2i32(bL != 1)
	N = bL
	goto K
L:
	if am != 0 {
		a6 = am
		goto S
	}
	if r == 0 {
		goto s
	}
	if r&3 != 0 {
		goto s
	}
	O = r + 4
e:
	dh = *(*int32)(unsafe.Add(a, uint32(O)))
	an = dh
	goto M
s:
	switch r {
	case 0:
		O = 18723844
		goto e
	default:
	case 2:
		goto bH
	case 6:
		goto bI
	}
	if r&1 != 0 {
		goto bJ
	}
	bM = 18725340
bK:
	O = bM
	goto e
bI:
	O = 18723840
	goto e
bH:
	O = 18723836
	goto e
bJ:
	bM = 18723772
	goto bK
N:
	bO = 0
	dj = m.G1
	if dj == 2 {
		goto bL
	}
	P = an
	a3 = 45
	bP = bO
bM:
	dr = m.G1
	if dr == 2 {
		goto bN
	}
	bQ = bO
bO:
	dy = m.G1
	if dy == 0 {
		goto bP
	}
	Q = bP
bQ:
	dz = m.G1
	bR = 0
	if base.B2i32(dz == bR)|base.B2i32(bQ == bR) != 0 {
		goto bR
	}
	ao = P
bS:
	dC = m.G1
	if dC == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dO = m.G1
	if dO == 1 {
		f = d
		g = p
		h = r
		i = an
		j = N
		k = 0
		goto a
	}
	aq = a5
	goto O
bL:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 12
	dn = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(a2)))
	dp = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	P = do
	a3 = dp
	bP = dq
	goto bM
bU:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = bS
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = P
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = Q
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 12
	a5 = 0
	goto l
bN:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bQ = dx
	goto bO
bP:
	if P != 0 {
		Q = 0
		goto bQ
	}
	a5 = 1
	goto l
bR:
	bS = 0
	m.StepsLeft = b - 1
	dA = Fn8612(m, P, a3, bS)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto bU
	}
	ao = dA
	goto bS
bT:
	if ao == 0 {
		ap = Q
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	if bT == 0 {
		ap = Q
		goto m
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if dD&15 == 7 {
		ap = Q
		goto m
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = int32(uint32(dE)>>20) & 1
m:
	a5 = ap
	goto l
P:
	bU = dP
	goto Q
T:
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = N
	ar = v + 32
	goto U
V:
	a7 = 1
	m.StepsLeft = b - 1
	dS = Fn8619(m, r, 45, a7, ar)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == a7 {
		f = d
		g = p
		h = r
		i = a6
		j = ar
		k = a7
		goto a
	}
	bV = dS
	goto W
X:
	bY = 16
	dV = *(*int32)(unsafe.Add(a, uint32(d+bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(p+bY)))
	R = bZ
	as = base.B2i32(bZ != 1)
	s = dV
	goto Y
Z:
	if as != 0 {
		bc = as
		goto ag
	}
	if s == 0 {
		goto t
	}
	if s&3 != 0 {
		goto t
	}
	S = s + 4
f:
	dX = *(*int32)(unsafe.Add(a, uint32(S)))
	at = dX
	goto aa
t:
	switch s {
	case 0:
		S = 18723844
		goto f
	default:
	case 2:
		goto bV
	case 6:
		goto bW
	}
	if s&1 != 0 {
		goto bX
	}
	b0 = 18725340
bY:
	S = b0
	goto f
bW:
	S = 18723840
	goto f
bV:
	S = 18723836
	goto f
bX:
	b0 = 18723772
	goto bY
ab:
	b1 = 0
	dZ = m.G1
	if dZ == 2 {
		goto bZ
	}
	T = at
	a9 = 45
	b2 = b1
b0:
	d7 = m.G1
	if d7 == 2 {
		goto b1
	}
	b3 = b1
b2:
	ee = m.G1
	if ee == 0 {
		goto b3
	}
	U = b2
b4:
	ef = m.G1
	b4 = 0
	if base.B2i32(ef == b4)|base.B2i32(b3 == b4) != 0 {
		goto b5
	}
	au = T
b6:
	ei = m.G1
	if ei == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eu = m.G1
	if eu == 1 {
		f = d
		g = R
		h = n
		i = at
		j = s
		k = 2
		goto a
	}
	aw = bb
	goto ac
bZ:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 12
	d3 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	d5 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	T = d4
	a9 = d5
	b2 = d6
	goto b0
b8:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = b5
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = T
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = U
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 12
	bb = 0
	goto n
b1:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	b3 = ed
	goto b2
b3:
	if T != 0 {
		U = 0
		goto b4
	}
	bb = 1
	goto n
b5:
	b5 = 0
	m.StepsLeft = b - 1
	eg = Fn8612(m, T, a9, b5)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		goto b8
	}
	au = eg
	goto b6
b7:
	if au == 0 {
		av = U
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(au+8)))
	if b6 == 0 {
		av = U
		goto o
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if ej&15 == 7 {
		av = U
		goto o
	}
	ek = *(*int32)(unsafe.Add(a, uint32(au)))
	av = int32(uint32(ek)>>20) & 1
o:
	bb = av
	goto n
ad:
	b7 = ev
	goto ae
ah:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = R
	ax = v + 16
	goto ai
aj:
	b8 = 1
	m.StepsLeft = b - 1
	ey = Fn8619(m, s, 45, b8, ax)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == b8 {
		f = d
		g = ax
		h = n
		i = bc
		j = s
		k = 3
		goto a
	}
	b9 = ey
	goto ak
al:
	if d == 0 {
		goto u
	}
	if d&3 != 0 {
		goto u
	}
	V = d
	W = d + 4
g:
	eB = *(*int32)(unsafe.Add(a, uint32(W)))
	bd = V
	X = eB
	goto am
u:
	switch d {
	case 0:
		V = d
		W = 18723844
		goto g
	default:
	case 2:
		goto b9
	case 6:
		goto ca
	}
	cb = d & 1
	if cb != 0 {
		goto cb
	}
	cc = 18725340
cc:
	V = cb
	W = cc
	goto g
ca:
	V = d
	W = 18723840
	goto g
b9:
	V = d
	W = 18723836
	goto g
cb:
	cc = 18723772
	goto cc
an:
	cd = eC
	goto ao
ap:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(c == 4) != 0 {
		goto cd
	}
	be = X
ce:
	eG = m.G1
	if eG == 0 {
		x = be
		goto b
	}
	Y = be
	goto aq
cd:
	m.StepsLeft = b - 1
	eE = Fn3485(m, X, n, t)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		f = bd
		g = X
		h = n
		i = B
		j = t
		k = 4
		goto a
	}
	be = eE
	goto ce
ar:
	ay = bd
	goto as
at:
	ce = eH
	goto au
av:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(c == 5) != 0 {
		goto cf
	}
	bf = Y
cg:
	eM = m.G1
	if eM == 0 {
		x = bf
		goto b
	}
	Z = bf
	goto aw
cf:
	m.StepsLeft = b - 1
	eK = Fn3485(m, Y, n, t)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		f = ay
		g = Y
		h = n
		i = B
		j = t
		k = 5
		goto a
	}
	bf = eK
	goto cg
ax:
	eO = *(*int32)(unsafe.Add(a, uint32(n)))
	az = base.B2i32(eO&31 == 14)
	goto ay
az:
	cf = eP
	goto aA
aB:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(c == 6) != 0 {
		goto ch
	}
	bg = Z
ci:
	eT = m.G1
	if eT == 0 {
		x = bg
		goto b
	}
	aa = bg
	goto aC
ch:
	m.StepsLeft = b - 1
	eR = Fn3485(m, Z, n, t)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		f = az
		g = Z
		h = n
		i = B
		j = t
		k = 6
		goto a
	}
	bg = eR
	goto ci
aD:
	eV = *(*int32)(unsafe.Add(a, uint32(n+12)))
	eW = *(*int32)(unsafe.Add(a, uint32(n+16)))
	ab = eV
	aA = eW
	goto aE
aF:
	m.StepsLeft = b - 1
	eY = Fn3491(m, aA, t)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		f = ab
		g = aa
		h = aA
		i = B
		j = t
		k = 7
		goto a
	}
	aB = eY
	goto aG
aH:
	m.StepsLeft = b - 1
	e1 = Fn3485(m, aa, ab, aB)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		f = ab
		g = aa
		h = aB
		i = B
		j = t
		k = 8
		goto a
	}
	bh = e1
	goto aI
aJ:
	e5 = *(*int32)(unsafe.Add(a, _consts[73]))
	aD = e5
	goto aK
aL:
	m.StepsLeft = b - 1
	e7 = Fn6069(m, e, aD)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		f = l
		g = e
		h = aD
		i = y
		j = z
		k = 9
		goto a
	}
	bi = e7
	goto aM
aN:
	aE = bi
	goto aO
aP:
	if aE != 0 {
		aM = aE
		goto r
	}
	cg = e & 1
	if cg != 0 {
		w = e
		ad = cg
		goto d
	}
	aF = base.B2i32(e == 0)
	goto aQ
aR:
	if aF != 0 {
		aJ = aF
		goto k
	}
	ch = e & 2
	if ch != 0 {
		aJ = ch
		goto k
	}
	fc = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = fc&31 - 4
	switch aG {
	case 0, 6, 11:
		w = e
		ad = aG
		goto d
	default:
		aJ = aG
		goto k
	case 10:
	}
	bj = aG
	goto aS
aT:
	bk = 0
	fe = m.G1
	if fe == 2 {
		goto cj
	}
	bl = e
	cj = bk
ck:
	fl = m.G1
	if fl == 2 {
		goto cl
	}
	ck = bk
cm:
	fs = m.G1
	if fs == 0 {
		goto cn
	}
	E = bl
	aH = cj
	cm = bk
co:
	fw = m.G1
	if fw == 0 {
		goto cp
	}
	bn = aH
cq:
	fz = m.G1
	co = 0
	if base.B2i32(fz == co)|base.B2i32(ck == co) != 0 {
		goto cr
	}
	cq = E
cs:
	fC = m.G1
	if fC != 0 {
		goto ct
	}
	cr = base.B2i32(cq != 0)
cu:
	bo = cr
v:
	fD = m.G1
	if fD == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fN = m.G1
	if fN == 1 {
		f = l
		g = e
		h = bj
		i = y
		j = z
		k = 10
		goto a
	}
	aI = ac
	goto aU
cj:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 8
	fi = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(ci)))
	fk = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	bl = fj
	cj = fk
	goto ck
cw:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = 0
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = E
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = bn
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 8
	ac = 0
	goto c
cl:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	ck = fr
	goto cm
cn:
	A = *(*int32)(unsafe.Add(a, uint32(bl+16)))
	if A&1 != 0 {
		goto w
	}
	cl = A & 2
	if A == 0 {
		goto x
	}
	if cl != 0 {
		goto x
	}
	ft = *(*int32)(unsafe.Add(a, uint32(A)))
	switch ft&31 - 4 {
	case 0:
		goto cx
	default:
	case 6:
		goto w
	case 11:
		goto cy
	}
x:
	fv = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	E = A
	aH = fv & 32
	cm = cl
	goto co
cy:
	fu = *(*int32)(unsafe.Add(a, uint32(A+12)))
	ac = base.B2i32(fu == 1)
	goto c
cx:
	hT = *(*float64)(unsafe.Add(a, uint32(A+12)))
	ac = base.F64_eq(hT, float64(0))
	goto c
w:
	ac = base.B2i32(A == 1)
	goto c
cp:
	if aH != 0 {
		bm = aH
		goto y
	}
	F = 0
	if base.B2i32(cm == F) == base.B2i32(E == F) {
		bo = F
		goto v
	}
	cn = *(*int32)(unsafe.Add(a, uint32(E+4)))
	fx = *(*int32)(unsafe.Add(a, _consts[75]))
	if cn == fx {
		bm = F
		goto y
	}
	fy = *(*int32)(unsafe.Add(a, _consts[76]))
	if fy == cn {
		bo = F
		goto v
	}
	bm = F
y:
	bn = bm
	goto cq
cr:
	cp = 1
	m.StepsLeft = b - 1
	fA = Fn8617(m, E, cp)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == cp {
		goto cw
	}
	cq = fA
	goto cs
ct:
	cr = bn
	goto cu
cv:
	ac = bo
	goto c
aV:
	ct = base.B2i32(aI == 0)
	if aI == 0 {
		aM = ct
		goto r
	}
	w = e
	ad = ct
	goto d
aW:
	fQ = *(*int32)(unsafe.Add(a, _consts[77]))
	aK = fQ
	goto aX
aY:
	cu = 0
	m.StepsLeft = b - 1
	fS = Fn8619(m, e, aK, cu, cu)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		f = l
		g = e
		h = aK
		i = y
		j = z
		k = 11
		goto a
	}
	aL = fS
	goto aZ
a0:
	cv = fU
	goto a1
a2:
	cw = 0
	fW = m.G1
	if fW == 2 {
		goto cz
	}
	bp = l
	bq = e
	br = 45
	cx = cw
cA:
	f5 = m.G1
	if f5 == 2 {
		goto cB
	}
	bs = cw
cC:
	gc = m.G1
	if gc == 0 {
		goto cD
	}
	aO = bp
	aP = bq
	C = cx
cE:
	ge = m.G1
	cy = 0
	if base.B2i32(ge == cy)|base.B2i32(bs == cy) != 0 {
		goto cF
	}
cG:
	gg = m.G1
	if gg == 0 {
		goto cH
	}
	bt = aO
cI:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(bs == 1) != 0 {
		goto cJ
	}
	cz = aP
cK:
	gm = m.G1
	if gm == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	gx = m.G1
	if gx == 1 {
		f = l
		g = e
		h = aM
		i = y
		j = z
		k = 12
		goto a
	}
	bv = cC
	goto a3
cz:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 16
	f0 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	f2 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	bp = f1
	bq = f2
	br = f3
	cx = f4
	goto cA
A:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = cB
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cA
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = C
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 16
	cC = 0
	goto z
cB:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	bs = gb
	goto cC
cD:
	gd = m.G0
	G = gd - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bp
	aO = G + 12
	aP = G + 8
	C = G
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn5877(m, aO, aP)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		cA = aO
		cB = 0
		goto A
	}
	goto cG
cH:
	gh = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bt = gi
	goto cI
cJ:
	bu = 1
	m.StepsLeft = b - 1
	gk = Fn8619(m, bt, br, bu, C)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == bu {
		cA = bt
		cB = bu
		goto A
	}
	cz = gk
	goto cK
cL:
	m.G0 = C + 16
	cC = cz
	goto z
a4:
	if l == 0 {
		goto B
	}
	if l&3 != 0 {
		goto B
	}
	ae = l + 4
h:
	gA = *(*int32)(unsafe.Add(a, uint32(ae)))
	gB = *(*int32)(unsafe.Add(a, uint32(l+12)))
	u = gB
	aR = base.B2i32(w != 1)
	q = gA
	goto a5
B:
	switch l {
	case 0:
		ae = 18723844
		goto h
	default:
	case 2:
		goto cM
	case 6:
		goto cN
	}
	if l&1 != 0 {
		goto cO
	}
	cD = 18725340
cP:
	ae = cD
	goto h
cN:
	ae = 18723840
	goto h
cM:
	ae = 18723836
	goto h
cO:
	cD = 18723772
	goto cP
a6:
	if aR != 0 {
		bA = aR
		goto bd
	}
	if u == 0 {
		goto C
	}
	if u&3 != 0 {
		goto C
	}
	af = u + 4
i:
	gD = *(*int32)(unsafe.Add(a, uint32(af)))
	aS = gD
	goto a7
C:
	switch u {
	case 0:
		af = 18723844
		goto i
	default:
	case 2:
		goto cQ
	case 6:
		goto cR
	}
	if u&1 != 0 {
		goto cS
	}
	cE = 18725340
cT:
	af = cE
	goto i
cR:
	af = 18723840
	goto i
cQ:
	af = 18723836
	goto i
cS:
	cE = 18723772
	goto cT
a8:
	cF = 0
	gF = m.G1
	if gF == 2 {
		goto cU
	}
	ag = aS
	bx = 45
	cG = cF
cV:
	gN = m.G1
	if gN == 2 {
		goto cW
	}
	cH = cF
cX:
	gU = m.G1
	if gU == 0 {
		goto cY
	}
	ah = cG
cZ:
	gV = m.G1
	cI = 0
	if base.B2i32(gV == cI)|base.B2i32(cH == cI) != 0 {
		goto c0
	}
	aT = ag
c1:
	gY = m.G1
	if gY == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ha = m.G1
	if ha == 1 {
		f = l
		g = w
		h = u
		i = aS
		j = q
		k = 13
		goto a
	}
	aV = bz
	goto a9
cU:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 12
	gJ = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(bw)))
	gL = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	ag = gK
	bx = gL
	cG = gM
	goto cV
c3:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = cJ
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(by))) = ag
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = ah
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 12
	bz = 0
	goto p
cW:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	cH = gT
	goto cX
cY:
	if ag != 0 {
		ah = 0
		goto cZ
	}
	bz = 1
	goto p
c0:
	cJ = 0
	m.StepsLeft = b - 1
	gW = Fn8612(m, ag, bx, cJ)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		goto c3
	}
	aT = gW
	goto c1
c2:
	if aT == 0 {
		aU = ah
		goto q
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	if cK == 0 {
		aU = ah
		goto q
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if gZ&15 == 7 {
		aU = ah
		goto q
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = int32(uint32(g0)>>20) & 1
q:
	bz = aU
	goto p
ba:
	cL = hb
	goto bb
be:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	goto bf
bg:
	cM = 1
	m.StepsLeft = b - 1
	he = Fn8619(m, u, 45, cM, v)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == cM {
		f = l
		g = w
		h = u
		i = bA
		j = q
		k = 14
		goto a
	}
	cN = he
	goto bh
bi:
	cO = l + 16
	hh = *(*int32)(unsafe.Add(a, uint32(cO)))
	bB = cO
	ai = hh
	goto bj
bk:
	cP = hi
	goto bl
bm:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(c == 15) != 0 {
		goto c4
	}
	bC = ai
c5:
	hm = m.G1
	if hm == 0 {
		x = bC
		goto b
	}
	aj = bC
	goto bn
c4:
	m.StepsLeft = b - 1
	hk = Fn3485(m, q, o, ai)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		f = bB
		g = ai
		h = o
		i = H
		j = q
		k = 15
		goto a
	}
	bC = hk
	goto c5
bo:
	aW = bB
	goto bp
bq:
	cQ = hn
	goto br
bs:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(c == 16) != 0 {
		goto c6
	}
	bD = aj
c7:
	hs = m.G1
	if hs == 0 {
		x = bD
		goto b
	}
	ak = bD
	goto bt
c6:
	m.StepsLeft = b - 1
	hq = Fn3485(m, q, o, aj)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		f = aW
		g = aj
		h = o
		i = H
		j = q
		k = 16
		goto a
	}
	bD = hq
	goto c7
bu:
	hu = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = base.B2i32(hu&31 == 14)
	goto bv
bw:
	cR = hv
	goto bx
by:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(c == 17) != 0 {
		goto c8
	}
	bE = ak
c9:
	hz = m.G1
	if hz == 0 {
		x = bE
		goto b
	}
	aY = bE
	goto bz
c8:
	m.StepsLeft = b - 1
	hx = Fn3485(m, q, o, ak)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		f = aX
		g = ak
		h = o
		i = H
		j = q
		k = 17
		goto a
	}
	bE = hx
	goto c9
bA:
	hB = *(*int32)(unsafe.Add(a, uint32(o+12)))
	hC = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aZ = hB
	a0 = hC
	goto bB
bC:
	m.StepsLeft = b - 1
	hE = Fn3491(m, a0, aY)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		f = aZ
		g = aY
		h = a0
		i = H
		j = q
		k = 18
		goto a
	}
	a1 = hE
	goto bD
bE:
	m.StepsLeft = b - 1
	hH = Fn3485(m, q, aZ, a1)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		f = aZ
		g = a1
		h = a0
		i = H
		j = q
		k = 19
		goto a
	}
	cS = hH
	goto bF
bG:
	m.G0 = v + 48
	m.StepsLeft = b
	return x
}
func Fn3661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, fQ, fR, fS, fT, fU, D, fV, fW, fX, fY, fZ, f0, f1, f2, f3 int32
	var f4, f5, g, ar, h, di, bY, dj, i, aB, f, c, d, f6, f7, f8 int32
	var f9, ga, gb, gc, j, gd, ge, bZ, dk, gf, b0, dl, gg, gh, a0, e int32
	var gi, a1, dm, gj, aC, dn, do, dp, b1, aD, dq, dr, ds, dt, b2, b3 int32
	var b4, gk, du, dv, gl, gm, aE, dw, dx, gn, dy, gp, gq, b5, gr, a2 int32
	var aF, dz, dA, dB, dC, dD, Z, as, x, w, gs, gt, dE, b6, dF, gu int32
	var gv, gw, a3, gx, gy, dG, gz, aa, gA, dH, dI, dJ, b7, dK, gB, gC int32
	var b8, b9, ca, dL, gD, gE, dM, cb, dN, gF, gG, a4, gH, dO, gI, aG int32
	var gJ, gK, gL, gM, gN, aH, gO, gP, gQ, gR, gS, aI, at, dP, dQ, cc int32
	var gT, gU, gV, gW, gX, gY, gZ, a5, g0, g1, dR, g2, g3, cd, ab, g4 int32
	var a6, g5, dS, g6, g7, a7, g8, g9, a8, ha, hb, dT, hc, ce, hd, he int32
	var hf, cf, cg, ch, hg, dU, hh, hi, hj, ci, cj, ck, cl, cm, hk, hl int32
	var hm, hn, ho, hp, aJ, hq, hr, hs, ht, hu, a9, hv, hw, hx, ai, hy int32
	var hz, dV, cn, dW, hA, dX, dY, co, cp, ba, hB, dZ, d0, y, hC, cq int32
	var hD, d1, d2, hE, bb, hF, d3, d4, hG, hH, bc, bd, hI, d5, hJ, hK int32
	var hL, hM, hN, cr, hO, hP, hQ, aK, cs, d6, hR, hS, hT, hU, hV, hW int32
	var hX, d7, hY, aL, hZ, d8, d9, h0, h1, be, h2, ea, h3, h4, bf, h5 int32
	var h6, h7, h8, h9, ia, ct, ib, ic, id, cu, ie, aM, ig, eb, ih, ec int32
	var cv, ii, aN, bg, ed, ee, ef, ij, eg, eh, ik, ei, ej, ek, k, cw int32
	var z, A, E, F, il, im, in, G, io, bh, ip, iq, el, em, ir, is int32
	var bi, it, en, iu, iv, iw, ix, iy, cx, iz, iA, iB, aO, cy, eo, iC int32
	var iD, iE, iF, iG, iH, iI, ep, iJ, aP, iK, eq, er, iL, iM, bj, iN int32
	var es, iO, iP, bk, iQ, iR, iS, iT, iU, iV, cz, iW, iX, iY, cA, iZ int32
	var bl, i0, et, cB, i1, bm, i2, i3, i4, i5, i6, aQ, i7, i8, i9, ja int32
	var jb, cC, cD, bn, eu, ev, jc, jd, je, jf, jg, jh, ji, ew, jj, jk int32
	var cE, ex, cF, cG, jl, ey, jm, jn, ez, jo, jp, jq, jr, js, jt, ju int32
	var aR, jv, jw, jx, eA, jy, bo, jz, jA, eB, eC, J, ac, aj, bp, eD int32
	var B, eE, ak, jB, eF, cH, au, jC, eG, jD, jE, eH, eI, eJ, eK, bq int32
	var cI, cJ, jF, jG, jH, jI, jJ, jK, eL, jL, jM, br, cK, jN, jO, jP int32
	var jQ, jR, jS, jT, jU, eM, jV, jW, eN, jX, jY, jZ, j0, j1, j2, j3 int32
	var eO, j4, j5, j6, eP, j7, cL, j8, K, al, bs, cM, j9, eQ, bt, av int32
	var ka, bu, bv, bw, kb, cN, kc, kd, ke, kf, kg, cO, kh, ki, kj, aS int32
	var eR, eS, kk, kl, km, kn, ko, kp, kq, eT, kr, eU, ks, bx, by, kt int32
	var eV, cP, ku, kv, am, kw, cQ, eW, kx, eX, eY, ky, kz, kA, kB, kC int32
	var kD, cR, kE, kF, kG, eZ, kH, cS, kI, T, aT, kJ, kK, e0, e1, e2 int32
	var e3, bz, cT, cU, kL, kM, kN, e4, cV, cW, cX, cY, kO, an, aw, ax int32
	var U, kP, kQ, e5, bA, kR, kS, kT, kU, kV, kW, e6, kX, kY, bB, cZ int32
	var kZ, k0, k1, k2, k3, k4, k5, k6, e7, k7, k8, e8, k9, la, lb, lc int32
	var ld, le, lf, e9, lg, lh, li, fa, lj, fb, ad, ae, af, V, ag, ah int32
	var W, X, lk, fc, aU, bC, ay, fd, bD, aV, ll, fe, lm, ln, ff, lo int32
	var aW, bE, bF, lp, lq, lr, ls, lt, lu, bG, lv, lw, lx, ly, bH, c0 int32
	var c1, c2, lz, lA, lB, lC, lD, lE, lF, lG, fg, fh, lH, lI, fi, lJ int32
	var lK, lL, lM, lN, lO, lP, bI, lQ, lR, lS, fj, lT, c3, lU, aX, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, lV, fk, lW, lX, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, lY, fu, C, Y, H, L, N, O, P, Q, R, lZ int32
	var l3, bR, l4, fv, fw, l5, l6, l7, l8, l9, bS, ma, mb, mc, md, c4 int32
	var c5, c6, c7, me, mf, mg, mh, mi, mj, mk, ml, fx, fy, mm, mn, ao int32
	var mo, mp, mq, mr, ms, mt, mu, mv, bT, mw, mx, my, fz, mz, bU, mA int32
	var bV, mB, mC, mD, mE, mF, az, mG, mH, mI, mJ, mK, mL, c8, bW, c9 int32
	var aY, da, fA, mM, mN, mO, mP, mQ, mR, mS, db, mT, mU, ap, dc, bX int32
	var dd, aZ, mV, fB, de, mW, fC, fD, mX, mY, df, mZ, fE, dg, dh, m0 int32
	var m1, fF, m2, fG, m3, fH, fI, fJ, fK, m4, m5, m6, m7, m8, m9, aA int32
	var na, nb, nc, fL, nd, fM, ne, fN, fO, fP, aq, nf, l, n, o, p int32
	var q, r, s, t, u, v, ng, nh, ni, nj, nk, nl, I, nm, nn, no int32
	_ = hh
	S = 0
	fQ = m.G1
	if fQ == 2 {
		goto y
	}
	g = l0
	ar = l1
	h = l2
	di = S
	bY = S
	dj = S
	i = S
	aB = S
	f = S
	c = S
	d = S
z:
	f6 = m.G1
	if f6 == 2 {
		goto A
	}
	j = S
B:
	gd = m.G1
	if gd == 0 {
		goto C
	}
	a0 = di
	e = dj
D:
	gi = m.G1
	if gi == 0 {
		goto E
	}
	b2 = ar
	b3 = a0
	b4 = bY
F:
	gk = m.G1
	du = 0
	if base.B2i32(gk == du)|base.B2i32(j == du) != 0 {
		goto G
	}
H:
	gm = m.G1
	if gm == 0 {
		goto I
	}
	aE = b2
	dw = b3
	dx = b4
J:
	gn = m.G1
	if gn == 0 {
		goto K
	}
	dA = aE
	dB = dw
	dC = dx
	dD = aB
L:
	Z = dA
	as = dB
	x = dC
	w = dD
M:
	gs = m.G1
	if gs == 0 {
		goto N
	}
	a3 = g
O:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(j == 1) != 0 {
		goto P
	}
	aa = a3
Q:
	gA = m.G1
	if gA == 0 {
		goto R
	}
	dL = aa
S:
	gD = m.G1
	if gD == 0 {
		goto T
	}
	a4 = dL
U:
	gH = m.G1
	if a4 != 0 {
		goto V
	}
	dO = 1
W:
	if dO != 0 {
		goto X
	}
Y:
	hu = m.G1
	if hu != 0 {
		goto Z
	}
	a9 = e + 4
aa:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(j == 3) != 0 {
		goto ab
	}
	ai = a9
ac:
	hy = m.G1
	if hy == 0 {
		goto ad
	}
	dX = Z
	dY = as
ae:
	co = ai
	cp = dX
	ba = dY
k:
	hB = m.G1
	if hB == 0 {
		goto af
	}
ag:
	dZ = co
	d0 = cp
	y = ba
ah:
	hC = m.G1
	if hC == 0 {
		goto ai
	}
	bc = dZ
	bd = d0
aj:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(j == 4) != 0 {
		goto ak
	}
	aM = x
al:
	ig = m.G1
	if ig == 0 {
		goto am
	}
	k = bc
	cw = bd
	z = y
	A = aM
	E = i
	F = w
an:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(j == 5) != 0 {
		goto ao
	}
	G = f
ap:
	io = m.G1
	if io != 0 {
		goto aq
	}
	bh = base.B2i32(G != 43)
ar:
	ip = m.G1
	if ip == 0 {
		goto as
	}
	bi = bh
at:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(j == 6) != 0 {
		goto au
	}
	bl = bi
av:
	i0 = m.G1
	if i0 == 0 {
		goto aw
	}
	cB = bl
ax:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(j == 7) != 0 {
		goto ay
	}
	bo = cB
az:
	jz = m.G1
	if jz == 0 {
		goto aA
	}
	eB = bo
	eC = F
	J = c
	ac = d
aB:
	aj = k
	bp = eB
	eD = z
	B = A
	eE = E
	ak = eC
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jB = m.G1
	if jB == 0 {
		goto aD
	}
	cH = eD
	au = eE
aE:
	jC = m.G1
	if jC == 0 {
		goto aF
	}
	bq = bp
	cI = cH
	cJ = au
aG:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(j == 8) != 0 {
		goto aH
	}
	cL = aj
aI:
	j8 = m.G1
	if j8 == 0 {
		aq = cL
		goto d
	}
	K = cL
	al = bq
	bs = cI
	cM = cJ
l:
	j9 = m.G1
	if j9 == 0 {
		goto aJ
	}
	bt = bs
	av = cM
aK:
	ka = m.G1
	if ka == 0 {
		goto aL
	}
	bv = bt
	bw = ak
aM:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(j == 9) != 0 {
		goto aN
	}
	cS = bv
aO:
	kI = m.G1
	if kI == 0 {
		bz = cS
		cT = av
		cU = bw
		goto aP
	}
	T = cS
	aT = bw
aQ:
	kJ = m.G1
	if kJ == 0 {
		goto aR
	}
	e3 = av
aS:
	bz = T
	cT = e3
	cU = aT
aP:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(j == 10) != 0 {
		goto aT
	}
	e4 = K
aU:
	cV = e4
	cW = bz
	cX = cT
	cY = cU
aV:
	kO = m.G1
	if kO == 0 {
		goto aW
	}
	an = cV
	aw = cW
	ax = cX
	U = cY
e:
	kP = m.G1
	if kP == 0 {
		goto aX
	}
	bA = al
aY:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(j == 11) != 0 {
		goto aZ
	}
	fb = an
a0:
	ad = fb
	ae = bA
	af = aw
	V = B
	ag = ax
	ah = U
	W = J
	X = ac
c:
	lk = m.G1
	if lk == 0 {
		goto a1
	}
	fc = af
	aU = ag
	bC = ah
a2:
	ay = ad
	fd = ae
	bD = fc
	aV = V
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ll = m.G1
	if ll == 0 {
		goto a4
	}
	aW = fd
	bE = bD
	bF = aV
a5:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(j == 12) != 0 {
		goto a6
	}
	c3 = ay
a7:
	lU = m.G1
	if lU == 0 {
		ay = c3
		fd = aW
		bD = bE
		aV = bF
		goto a3
	}
	aX = c3
	bJ = aW
	bK = bE
	bL = bF
	bM = aU
	bN = bC
	bO = G
	bP = W
	bQ = X
m:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(j == 13) != 0 {
		goto a8
	}
a9:
	lX = m.G1
	if lX == 0 {
		goto ba
	}
	fl = aX
	fm = bJ
	fn = bK
	fo = bL
	fp = bM
	fq = bN
	fr = bO
	fs = bP
	ft = bQ
bb:
	lY = m.G1
	if lY == 0 {
		goto bc
	}
	fu = fl
bd:
	C = fu
	Y = fm
	H = fn
	L = fo
	N = fp
	O = fq
	P = fr
	Q = fs
	R = ft
b:
	lZ = m.G1
	if lZ == 0 {
		goto be
	}
	bR = Y
bf:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(j == 14) != 0 {
		goto bg
	}
	bU = H
bh:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(j == 15) != 0 {
		goto bi
	}
	fM = C
bj:
	ne = m.G1
	if ne == 0 {
		goto bk
	}
	fP = fM
bl:
	aq = fP
d:
	nf = m.G1
	if nf == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 44
	fU = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(D)))
	fW = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(D)+16))
	fZ = *(*int32)(unsafe.Add(a, uint32(D)+20))
	f0 = *(*int32)(unsafe.Add(a, uint32(D)+24))
	f1 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	f2 = *(*int32)(unsafe.Add(a, uint32(D)+32))
	f3 = *(*int32)(unsafe.Add(a, uint32(D)+36))
	f4 = *(*int32)(unsafe.Add(a, uint32(D)+40))
	f5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g = fV
	ar = f5
	h = fW
	di = fX
	bY = fY
	dj = fZ
	i = f0
	aB = f1
	f = f2
	c = f3
	d = f4
	goto z
a:
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = v
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 4
	nl = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(I))) = l
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = u
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no + 44
	m.StepsLeft = b
	return 0
A:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	j = gc
	goto B
C:
	ge = m.G0
	bZ = 16
	dk = ge - bZ
	m.G0 = dk
	gf = m.G0
	b0 = gf - bZ
	m.G0 = b0
	dl = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = dl
	gg = *(*int32)(unsafe.Add(a, uint32(dl+8)))
	m.StepsLeft = b - 1
	gh = Fn8582(m, gg)
	a = m.M
	b = m.StepsLeft
	m.G0 = b0 + bZ
	a0 = base.B2i32(base.B2i32(gh != 0) == 0)
	e = dk
	goto D
E:
	if a0 != 0 {
		aE = ar
		dw = a0
		dx = bY
		goto J
	}
	a1 = 0
	dm = base.B2i32(g < a1)
	if dm == a1 {
		goto bn
	}
	dr = ar
	ds = dm
	dt = a1
bo:
	b2 = dr
	b3 = ds
	b4 = dt
	goto F
bn:
	if g != 0 {
		goto bp
	}
	aC = a1
	dn = 2
bq:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dn
	if uint32(g) <= uint32(aC) {
		goto br
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aC<<2+ar)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dp
	b1 = dp
	aD = aC + 1
bs:
	dq = base.B2i32(g == aD)
	if g == aD {
		Z = dq
		as = b1
		x = aD
		w = aB
		goto M
	}
	dr = dq
	ds = b1
	dt = aD
	goto bo
bp:
	gj = *(*int32)(unsafe.Add(a, uint32(ar)))
	aC = 1
	dn = gj
	goto bq
br:
	do = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = do
	b1 = do
	aD = aC
	goto bs
G:
	dv = 0
	m.StepsLeft = b - 1
	Fn8595(m, g, dv, 2)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		l = g
		n = b2
		o = b3
		p = b4
		q = i
		r = aB
		s = f
		t = c
		u = d
		v = dv
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	dy = 1
	gp = base.B2i32(g <= 0)
	if g <= 0 {
		aX = g
		bJ = aE
		bK = gp
		bL = dy
		bM = i
		bN = aB
		bO = f
		bP = c
		bQ = d
		goto m
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = gq
	b5 = base.B2i32(g == 1)
	if b5 == 0 {
		goto bt
	}
	a2 = 2
	aF = dy
bu:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a2
	dz = base.B2i32(aF == 0)
	if aF == 0 {
		aX = g
		bJ = dz
		bK = a2
		bL = aF
		bM = i
		bN = b5
		bO = f
		bP = c
		bQ = d
		goto m
	}
	dA = dz
	dB = a2
	dC = aF
	dD = b5
	goto L
bt:
	gr = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	a2 = gr
	aF = base.B2i32(g == 2)
	goto bu
N:
	switch g - 1 {
	case 0:
	case 1:
		dL = g
		goto S
	default:
		fl = g
		fm = Z
		fn = as
		fo = x
		fp = i
		fq = w
		fr = f
		fs = c
		ft = d
		goto bb
	}
	gt = m.G0
	dE = 16
	b6 = gt - dE
	m.G0 = b6
	dF = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = dF
	gu = *(*int32)(unsafe.Add(a, uint32(dF+8)))
	m.StepsLeft = b - 1
	gv = Fn8582(m, gu)
	a = m.M
	b = m.StepsLeft
	m.G0 = b6 + dE
	if gv == 0 {
		a3 = e + 8
		goto O
	}
	gw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = 1986
	Y = Z
	H = gw
	L = x
	N = i
	O = w
	P = f
	Q = c
	R = d
	goto b
P:
	m.StepsLeft = b - 1
	gy = Fn7951(m, a3)
	a = m.M
	b = m.StepsLeft
	dG = 1
	gz = m.G1
	if gz == dG {
		l = a3
		n = Z
		o = as
		p = x
		q = i
		r = w
		s = f
		t = c
		u = d
		v = dG
		goto a
	}
	aa = gy
	goto Q
R:
	dH = 0
	dI = base.B2i32(aa == dH)
	if dI == dH {
		goto bv
	}
	gC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b8 = aa
	b9 = dI
	ca = gC
n:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 10
	co = b8
	cp = b9
	ba = ca
	goto k
bv:
	dJ = 0
	b7 = base.B2i32(aa&1 == dJ)
	if b7 != dJ {
		m.StepsLeft = b - 1
		gB = Fn7939(m, aa)
		a = m.M
		b = m.StepsLeft
		b8 = aa
		b9 = b7
		ca = gB
		goto n
	}
	dK = aa << 8
	b8 = dK
	b9 = b7
	ca = dK | 14
	goto n
T:
	gE = m.G0
	dM = 16
	cb = gE - dM
	m.G0 = cb
	dN = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = dN
	gF = *(*int32)(unsafe.Add(a, uint32(dN+8)))
	m.StepsLeft = b - 1
	gG = Fn8582(m, gF)
	a = m.M
	b = m.StepsLeft
	m.G0 = cb + dM
	a4 = base.B2i32(base.B2i32(gG != 0) == 0)
	goto U
V:
	dO = gH
	goto W
X:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(j == 2) != 0 {
		goto bw
	}
bx:
	goto Y
bw:
	aG = 0
	gJ = m.G1
	if gJ == 2 {
		goto by
	}
	aI = 16898489
	at = aG
	dP = aG
	dQ = aG
	cc = aG
bz:
	gT = m.G1
	if gT == 2 {
		goto bA
	}
	a5 = aG
bB:
	g0 = m.G1
	if g0 == 0 {
		goto bC
	}
	cd = dP
	ab = dQ
bD:
	g4 = m.G1
	if g4 == 0 {
		goto bE
	}
	a6 = cd
bF:
	g5 = m.G1
	dS = 0
	if base.B2i32(g5 == dS)|base.B2i32(a5 == dS) != 0 {
		goto bG
	}
	a7 = a6
bH:
	g8 = m.G1
	if g8 == 0 {
		goto bI
	}
	a8 = cc
bJ:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(a5 == 1) != 0 {
		goto bK
	}
	ce = at
bL:
	hd = m.G1
	if hd == 0 {
		goto bM
	}
	cf = aI
	cg = ce
	ch = a7
bN:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(a5 == 2) != 0 {
		goto bO
	}
o:
	hj = m.G1
	if hj == 0 {
		goto bP
	}
p:
	ht = m.G1
	if ht == 1 {
		l = a4
		n = Z
		o = as
		p = x
		q = i
		r = w
		s = f
		t = c
		u = d
		v = 2
		goto a
	}
	goto bx
by:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 20
	gN = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(aH)))
	gP = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	gS = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = gO
	at = gS
	dP = gP
	dQ = gQ
	cc = gR
	goto bz
f:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = cm
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ci
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = cl
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 20
	goto p
bA:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	a5 = gZ
	goto bB
bC:
	g1 = m.G0
	dR = g1 - 16
	m.G0 = dR
	m.StepsLeft = b - 1
	g2 = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	cd = base.B2i32(g3&-3 == 0)
	ab = dR
	goto bD
bE:
	if cd != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = at
	a6 = ab + 8
	goto bF
bG:
	m.StepsLeft = b - 1
	g6 = Fn8824(m, a6)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		ci = aI
		cj = at
		ck = a6
		cl = cc
		cm = 0
		goto f
	}
	a7 = g6
	goto bH
bI:
	g9 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	a8 = g9
	goto bJ
bK:
	m.StepsLeft = b - 1
	hb = Fn3994(m, 0, a7, a8, aI, at)
	a = m.M
	b = m.StepsLeft
	dT = 1
	hc = m.G1
	if hc == dT {
		ci = aI
		cj = at
		ck = a7
		cl = a8
		cm = dT
		goto f
	}
	ce = hb
	goto bL
bM:
	he = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ce
	hf = *(*int32)(unsafe.Add(a, _consts[5]))
	cf = he
	cg = hf
	ch = ab + 12
	goto bN
bO:
	dU = 1
	m.StepsLeft = b - 1
	hh = Fn8706(m, cf, cg, dU, ch)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == dU {
		ci = cf
		cj = cg
		ck = ch
		cl = a8
		cm = 2
		goto f
	}
	goto o
bP:
	m.G0 = ab + 16
	goto p
Z:
	a9 = a4
	goto aa
ab:
	m.StepsLeft = b - 1
	hw = Fn7951(m, a9)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		l = a9
		n = Z
		o = as
		p = x
		q = i
		r = w
		s = f
		t = c
		u = d
		v = 3
		goto a
	}
	ai = hw
	goto ac
ad:
	if ai == 0 {
		goto bQ
	}
	dV = 0
	cn = base.B2i32(ai&1 == dV)
	if cn == dV {
		goto bR
	}
	m.StepsLeft = b - 1
	hA = Fn7939(m, ai)
	a = m.M
	b = m.StepsLeft
	dX = cn
	dY = hA
	goto ae
bQ:
	hz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dZ = ai
	d0 = Z
	y = hz
	goto ah
bR:
	dW = ai << 8
	co = dW
	cp = cn
	ba = dW | 14
	goto k
af:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ba
	goto ag
ai:
	if y&255 != 14 {
		goto bS
	}
bT:
	bb = 1987
	hF = base.B2i32(h == 0)
	if h == 0 {
		C = bb
		Y = hF
		H = y
		L = x
		N = i
		O = w
		P = f
		Q = c
		R = d
		goto b
	}
	d3 = h & 3
	if d3 != 0 {
		C = bb
		Y = d3
		H = y
		L = x
		N = i
		O = w
		P = f
		Q = c
		R = d
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(h)))
	hG = base.B2i32(d4&31 != 7)
	if d4&31 != 7 {
		C = bb
		Y = hG
		H = y
		L = x
		N = i
		O = w
		P = f
		Q = c
		R = d
		goto b
	}
	hH = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bc = bb
	bd = hH
	goto aj
bS:
	cq = 1987
	hD = base.B2i32(y == 0)
	if y == 0 {
		C = cq
		Y = hD
		H = y
		L = x
		N = i
		O = w
		P = f
		Q = c
		R = d
		goto b
	}
	d1 = y & 3
	if d1 != 0 {
		C = cq
		Y = d1
		H = y
		L = x
		N = i
		O = w
		P = f
		Q = c
		R = d
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(y)))
	hE = base.B2i32(d2&31 != 20)
	if d2&31 != 20 {
		C = cq
		Y = hE
		H = y
		L = x
		N = i
		O = w
		P = f
		Q = c
		R = d
		goto b
	}
	goto bT
ak:
	d5 = 0
	hJ = m.G1
	if hJ == 2 {
		goto bU
	}
	aK = bd
	cs = 3169
	d6 = d5
bV:
	hR = m.G1
	if hR == 2 {
		goto bW
	}
	d7 = d5
bX:
	hY = m.G1
	if hY == 0 {
		goto bY
	}
	aL = d6
bZ:
	hZ = m.G1
	d8 = 0
	if base.B2i32(hZ == d8)|base.B2i32(d7 == d8) != 0 {
		goto b0
	}
	be = aK
b1:
	h2 = m.G1
	if h2 == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ie = m.G1
	if ie == 1 {
		l = bc
		n = bd
		o = y
		p = x
		q = i
		r = w
		s = f
		t = c
		u = d
		v = 4
		goto a
	}
	aM = cu
	goto al
bU:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 12
	hN = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = *(*int32)(unsafe.Add(a, uint32(cr)))
	hP = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	aK = hO
	cs = hP
	d6 = hQ
	goto bV
b3:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = d9
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aK
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = aL
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 12
	cu = 0
	goto g
bW:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	d7 = hX
	goto bX
bY:
	if aK != 0 {
		aL = 0
		goto bZ
	}
	cu = 1
	goto g
b0:
	d9 = 0
	m.StepsLeft = b - 1
	h0 = Fn8612(m, aK, cs, d9)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		goto b3
	}
	be = h0
	goto b1
b2:
	if be == 0 {
		bf = aL
		goto h
	}
	ea = *(*int32)(unsafe.Add(a, uint32(be+8)))
	if ea == 0 {
		bf = aL
		goto h
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if h3&15 == 7 {
		bf = aL
		goto h
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = int32(uint32(h4)>>20) & 1
h:
	cu = bf
	goto g
am:
	eb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ih = base.B2i32(aM == 0)
	if aM == 0 {
		C = bc
		Y = ih
		H = eb
		L = aM
		N = i
		O = w
		P = f
		Q = c
		R = d
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	cv = ec & 8192
	if cv != 0 {
		goto b4
	}
	ii = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aN = ii
b5:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aN == 0 {
		goto b6
	}
	ee = 0
	ef = base.B2i32(bg != 10)
	if ef == ee {
		goto b7
	}
	ei = bg
	ej = aN
	ek = ee
b8:
	k = ei
	cw = ej
	z = eb
	A = ek
	E = cv
	F = ef
	goto an
b4:
	aN = int32(uint32(ec)>>15) & 127
	goto b5
b6:
	if bg == 10 {
		goto b9
	}
	ed = bg
ca:
	aq = ed
	goto d
b9:
	ed = 2
	goto ca
b7:
	if cv != 0 {
		goto cb
	}
	ij = *(*int32)(unsafe.Add(a, uint32(h+20)))
	eg = ij
cc:
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ik = base.B2i32(aN == 1)
	if aN == 1 {
		aq = eh
		goto d
	}
	ei = eh
	ej = ik
	ek = 1
	goto b8
cb:
	eg = h + 12
	goto cc
ao:
	m.StepsLeft = b - 1
	im = Fn7926(m, z)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		l = k
		n = cw
		o = z
		p = A
		q = E
		r = F
		s = f
		t = c
		u = d
		v = 5
		goto a
	}
	G = im
	goto ap
aq:
	bh = cw
	goto ar
as:
	if bh != 0 {
		ad = k
		ae = bh
		af = z
		V = A
		ag = E
		ah = F
		W = c
		X = d
		goto c
	}
	if k&1 == 0 {
		goto cd
	}
ce:
	is = *(*int32)(unsafe.Add(a, _consts[72]))
	bi = is
	goto at
cd:
	iq = base.B2i32(k == 0)
	if k == 0 {
		ad = k
		ae = iq
		af = z
		V = A
		ag = E
		ah = F
		W = c
		X = d
		goto c
	}
	el = k & 2
	if el != 0 {
		ad = k
		ae = el
		af = z
		V = A
		ag = E
		ah = F
		W = c
		X = d
		goto c
	}
	em = *(*int32)(unsafe.Add(a, uint32(k)))
	ir = base.B2i32(em&31 != 10)
	if em&31 != 10 {
		ad = k
		ae = ir
		af = z
		V = A
		ag = E
		ah = F
		W = c
		X = d
		goto c
	}
	goto ce
au:
	en = 0
	iu = m.G1
	if iu == 2 {
		goto cf
	}
	aO = bi
	cy = 43
	eo = en
cg:
	iC = m.G1
	if iC == 2 {
		goto ch
	}
	ep = en
ci:
	iJ = m.G1
	if iJ == 0 {
		goto cj
	}
	aP = eo
ck:
	iK = m.G1
	eq = 0
	if base.B2i32(iK == eq)|base.B2i32(ep == eq) != 0 {
		goto cl
	}
	bj = aO
cm:
	iN = m.G1
	if iN == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iZ = m.G1
	if iZ == 1 {
		l = k
		n = bi
		o = z
		p = A
		q = E
		r = F
		s = G
		t = c
		u = d
		v = 6
		goto a
	}
	bl = cA
	goto av
cf:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 12
	iy = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(iy)))
	iz = *(*int32)(unsafe.Add(a, uint32(cx)))
	iA = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	aO = iz
	cy = iA
	eo = iB
	goto cg
co:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = er
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aO
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = aP
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 12
	cA = 0
	goto i
ch:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	ep = iI
	goto ci
cj:
	if aO != 0 {
		aP = 0
		goto ck
	}
	cA = 1
	goto i
cl:
	er = 0
	m.StepsLeft = b - 1
	iL = Fn8612(m, aO, cy, er)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		goto co
	}
	bj = iL
	goto cm
cn:
	if bj == 0 {
		bk = aP
		goto j
	}
	es = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	if es == 0 {
		bk = aP
		goto j
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if iO&15 == 7 {
		bk = aP
		goto j
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = int32(uint32(iP)>>20) & 1
j:
	cA = bk
	goto i
aw:
	et = base.B2i32(bl == 0)
	if bl == 0 {
		ad = k
		ae = et
		af = z
		V = A
		ag = E
		ah = F
		W = c
		X = d
		goto c
	}
	cB = et
	goto ax
ay:
	bm = 0
	i2 = m.G1
	if i2 == 2 {
		goto cp
	}
	cC = k
	cD = 43
	bn = bm
	eu = bm
	ev = bm
cq:
	jc = m.G1
	if jc == 2 {
		goto cr
	}
	ew = bm
cs:
	jj = m.G1
	if jj == 0 {
		goto ct
	}
	cF = eu
	cG = ev
cu:
	jl = m.G1
	ey = 0
	if base.B2i32(jl == ey)|base.B2i32(ew == ey) != 0 {
		goto cv
	}
	ez = bn
cw:
	jo = m.G1
	if jo == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jy = m.G1
	if jy == 1 {
		l = k
		n = cB
		o = z
		p = A
		q = E
		r = F
		s = G
		t = c
		u = d
		v = 7
		goto a
	}
	bo = eA
	goto az
cp:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 20
	i6 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	i8 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	ja = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	jb = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	cC = i7
	cD = i8
	bn = i9
	eu = jb
	ev = ja
	goto cq
cy:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = 0
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cC
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = cF
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 20
	eA = 0
	goto q
cr:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	ew = ji
	goto cs
ct:
	jk = m.G0
	cE = jk - 16
	m.G0 = cE
	ex = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = ex
	cF = ex
	cG = cE
	goto cu
cv:
	m.StepsLeft = b - 1
	jm = Fn8629(m, cF, cC, cD, bn)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		goto cy
	}
	ez = jm
	goto cw
cx:
	m.G0 = cG + 16
	eA = ez
	goto q
aA:
	jA = base.B2i32(bo == 0)
	if bo == 0 {
		ad = k
		ae = jA
		af = z
		V = A
		ag = E
		ah = F
		W = c
		X = d
		goto c
	}
	eB = A << 2
	eC = 0
	J = h + 12
	ac = h + 20
	goto aB
aD:
	eF = *(*int32)(unsafe.Add(a, uint32(h)))
	cH = eF & 8192
	au = eF
	goto aE
aF:
	if cH == 0 {
		goto cz
	}
	eH = base.B2i32(B < int32(uint32(au)>>15)&127)
	if B < int32(uint32(au)>>15)&127 {
		K = aj
		al = bp
		bs = J
		cM = eH
		goto l
	}
	eI = J
	eJ = eH
cA:
	if ak == 0 {
		aq = aj
		goto d
	}
	eK = 1
	bq = ak<<(uint(eK)%32) | eK
	cI = eI
	cJ = eJ
	goto aG
cz:
	eG = *(*int32)(unsafe.Add(a, uint32(J)))
	jD = base.B2i32(eG <= B)
	if eG <= B {
		eI = jD
		eJ = au
		goto cA
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ac)))
	K = aj
	al = bp
	bs = jE
	cM = au
	goto l
aH:
	jG = m.G1
	if jG == 2 {
		goto cB
	}
	br = bq
	cK = aj
cC:
	jN = m.G1
	jO = m.G1
	if jO == 2 {
		goto cD
	}
	eM = 0
cE:
	if base.B2i32(jN == 0)|base.B2i32(eM == 0) != 0 {
		goto cF
	}
	eN = br
cG:
	jX = m.G1
	if jX == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	j7 = m.G1
	if j7 == 1 {
		l = aj
		n = bq
		o = cI
		p = B
		q = cJ
		r = ak
		s = G
		t = J
		u = ac
		v = 8
		goto a
	}
	cL = eP
	goto aI
cB:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 8
	jK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jL = *(*int32)(unsafe.Add(a, uint32(eL)))
	jM = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	br = jL
	cK = jM
	goto cC
cI:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = 0
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	j3 = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = br
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = cK
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 8
	eP = 0
	goto r
cD:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 4
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	eM = jU
	goto cE
cF:
	m.StepsLeft = b - 1
	jV = Fn5912(m, br, cK)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		goto cI
	}
	eN = jV
	goto cG
cH:
	eP = eN
	goto r
aJ:
	eQ = *(*int32)(unsafe.Add(a, uint32(al+bs)))
	bt = eQ
	av = base.B2i32(eQ&1 == 0)
	goto aK
aL:
	if av != 0 {
		T = bt
		aT = ak
		goto aQ
	}
	bu = ak + bt>>1
	if !(0 <= bu+1073741824) {
		bv = bu
		bw = 0
		goto aM
	}
	cV = K
	cW = bu
	cX = av
	cY = bu
	goto aV
aN:
	cN = 0
	kc = m.G1
	if kc == 2 {
		goto cJ
	}
	aS = bv
	eR = cN
	eS = cN
cK:
	kk = m.G1
	if kk == 2 {
		goto cL
	}
	eT = cN
cM:
	kr = m.G1
	if kr == 0 {
		goto cN
	}
	bx = eR
	by = eS
cO:
	kt = m.G1
	eV = 0
	if base.B2i32(kt == eV)|base.B2i32(eT == eV) != 0 {
		goto cP
	}
	am = bx
cQ:
	kw = m.G1
	if kw == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	kH = m.G1
	if kH == 1 {
		l = K
		n = al
		o = bv
		p = B
		q = av
		r = bw
		s = G
		t = J
		u = ac
		v = 9
		goto a
	}
	cS = eZ
	goto aO
cJ:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 12
	kg = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(cO)))
	ki = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	aS = kh
	eR = ki
	eS = kj
	goto cK
cS:
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = 0
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 4
	kD = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aS
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = by
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 12
	eZ = 0
	goto s
cL:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 4
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	eT = kq
	goto cM
cN:
	eU = aS >> 31
	ks = *(*int32)(unsafe.Add(a, _consts[72]))
	bx = ks
	by = eU ^ aS - eU
	goto cO
cP:
	cP = 1
	m.StepsLeft = b - 1
	ku = Fn3246(m, bx, cP, cP)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == cP {
		goto cS
	}
	am = ku
	goto cQ
cR:
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if cQ&16384 != 0 {
		goto cT
	}
	kx = *(*int32)(unsafe.Add(a, uint32(am+16)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = by
	eX = cQ
	eY = 1
cU:
	*(*int32)(unsafe.Add(a, uint32(am+12))) = eY
	if aS < 0 {
		goto cV
	}
cW:
	eZ = am
	goto s
cT:
	eW = cQ&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(am))) = eW
	eX = eW
	eY = by
	goto cU
cV:
	*(*int32)(unsafe.Add(a, uint32(am))) = eX & -8193
	goto cW
aR:
	kK = base.B2i32(T == 0)
	if T == 0 {
		an = K
		aw = T
		ax = kK
		U = aT
		goto e
	}
	e0 = T & 2
	if e0 != 0 {
		an = K
		aw = T
		ax = e0
		U = aT
		goto e
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(T)))
	e2 = base.B2i32(e1&31 != 10)
	if e1&31 != 10 {
		an = K
		aw = T
		ax = e2
		U = aT
		goto e
	}
	e3 = e2
	goto aS
aT:
	m.StepsLeft = b - 1
	kM = Fn3303(m, bz, K)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		l = K
		n = al
		o = bz
		p = B
		q = cT
		r = cU
		s = G
		t = J
		u = ac
		v = 10
		goto a
	}
	e4 = kM
	goto aU
aW:
	aj = cV
	bp = al + 4
	eD = cW
	B = B + 1
	eE = cX
	ak = cY
	goto aC
aX:
	kQ = base.B2i32(U == 0)
	if U == 0 {
		ad = an
		ae = kQ
		af = aw
		V = B
		ag = ax
		ah = U
		W = J
		X = ac
		goto c
	}
	e5 = 1
	bA = U<<(uint(e5)%32) | e5
	goto aY
aZ:
	kS = m.G1
	if kS == 2 {
		goto cX
	}
	bB = bA
	cZ = an
cY:
	kZ = m.G1
	k0 = m.G1
	if k0 == 2 {
		goto cZ
	}
	e7 = 0
c0:
	if base.B2i32(kZ == 0)|base.B2i32(e7 == 0) != 0 {
		goto c1
	}
	e8 = bB
c2:
	k9 = m.G1
	if k9 == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	lj = m.G1
	if lj == 1 {
		l = an
		n = bA
		o = aw
		p = B
		q = ax
		r = U
		s = G
		t = J
		u = ac
		v = 11
		goto a
	}
	fb = fa
	goto a0
cX:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 8
	kW = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(kW)))
	kX = *(*int32)(unsafe.Add(a, uint32(e6)))
	kY = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	bB = kX
	cZ = kY
	goto cY
c4:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = 0
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 4
	lf = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = bB
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = cZ
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 8
	fa = 0
	goto t
cZ:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 4
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	e7 = k6
	goto c0
c1:
	m.StepsLeft = b - 1
	k7 = Fn5912(m, bB, cZ)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		goto c4
	}
	e8 = k7
	goto c2
c3:
	fa = e8
	goto t
a1:
	fc = V << 2
	aU = h + 12
	bC = h + 20
	goto a2
a4:
	fe = *(*int32)(unsafe.Add(a, uint32(h)))
	if fe&8192 == 0 {
		goto c5
	}
	if int32(uint32(fe)>>15)&127 <= aV {
		aq = ay
		goto d
	}
	ff = aU
c6:
	lo = *(*int32)(unsafe.Add(a, uint32(ff+bD)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = lo
	aW = e + 12
	bE = bD + 4
	bF = aV + 1
	goto a5
c5:
	lm = *(*int32)(unsafe.Add(a, uint32(aU)))
	if lm <= aV {
		aq = ay
		goto d
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bC)))
	ff = ln
	goto c6
a6:
	lq = m.G1
	if lq == 2 {
		goto c7
	}
	bH = ay
	c0 = G
	c1 = 1
	c2 = aW
c8:
	lz = m.G1
	lA = m.G1
	if lA == 2 {
		goto c9
	}
	fg = 0
da:
	if base.B2i32(lz == 0)|base.B2i32(fg == 0) != 0 {
		goto db
	}
	fi = bH
dc:
	lJ = m.G1
	if lJ == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	lT = m.G1
	if lT == 1 {
		l = ay
		n = aW
		o = bE
		p = bF
		q = aU
		r = bC
		s = G
		t = W
		u = X
		v = 12
		goto a
	}
	c3 = fj
	goto a7
c7:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 16
	lu = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(lu)))
	lv = *(*int32)(unsafe.Add(a, uint32(bG)))
	lw = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	ly = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	bH = lv
	c0 = lw
	c1 = lx
	c2 = ly
	goto c8
de:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = fh
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bH
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = c2
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 16
	fj = 0
	goto u
c9:
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD - 4
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	fg = lG
	goto da
db:
	fh = 0
	m.StepsLeft = b - 1
	lH = Fn8643(m, bH, c0, c1, c2, fh)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		goto de
	}
	fi = lH
	goto dc
dd:
	fj = fi
	goto u
a8:
	fk = 1
	m.StepsLeft = b - 1
	Fn8595(m, aX, fk, 2)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == fk {
		l = aX
		n = bJ
		o = bK
		p = bL
		q = bM
		r = bN
		s = bO
		t = bP
		u = bQ
		v = 13
		goto a
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 10
	fu = 1986
	goto bd
be:
	l3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bR = l3
	goto bf
bg:
	fv = 2
	fw = 0
	l5 = m.G1
	if l5 == fv {
		goto df
	}
	c4 = bR
	c5 = fv
	c6 = H
	c7 = fw
dg:
	me = m.G1
	mf = m.G1
	if mf == 2 {
		goto dh
	}
	fx = fw
di:
	if base.B2i32(me == 0)|base.B2i32(fx == 0) != 0 {
		goto dj
	}
	ao = c7
dk:
	mo = m.G1
	if mo == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	mz = m.G1
	if mz == 1 {
		l = C
		n = bR
		o = H
		p = L
		q = N
		r = O
		s = P
		t = Q
		u = R
		v = 14
		goto a
	}
	bU = fz
	goto bh
df:
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 - 16
	l9 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(l9)))
	ma = *(*int32)(unsafe.Add(a, uint32(bS)))
	mb = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	mc = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	md = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	c4 = ma
	c5 = mb
	c6 = mc
	c7 = md
	goto dg
dm:
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = fy
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 4
	mv = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = c4
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = c7
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 16
	fz = 0
	goto v
dh:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 4
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	fx = ml
	goto di
dj:
	fy = 0
	m.StepsLeft = b - 1
	mm = Fn4457(m, fy, 20506, 16)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		goto dm
	}
	ao = mm
	goto dk
dl:
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = c6
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = c5
	*(*int32)(unsafe.Add(a, uint32(ao+4))) = c4
	mp = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = mp | 262144
	fz = ao
	goto v
bi:
	bV = 0
	mB = m.G1
	if mB == 2 {
		goto dn
	}
	c8 = h
	bW = 3169
	c9 = bV
	aY = C
	da = bU
	fA = bV
do:
	mM = m.G1
	if mM == 2 {
		goto dp
	}
	db = bV
dq:
	mT = m.G1
	if mT == 0 {
		goto dr
	}
	bX = c8
	dd = c9
	aZ = fA
ds:
	mV = m.G1
	if bX != 0 {
		goto dt
	}
	fB = 1
du:
	de = 0
	mW = m.G1
	if base.B2i32(mW == de)|base.B2i32(db == de) != 0 {
		goto dv
	}
	fC = de
dw:
	if fC != 0 {
		goto dx
	}
	df = dd
dy:
	mZ = m.G1
	if mZ == 0 {
		goto dz
	}
	dg = bX
	dh = bW
dA:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(db == 1) != 0 {
		goto dB
	}
	fG = aY
dC:
	m3 = m.G1
	if m3 == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	nd = m.G1
	if nd == 1 {
		l = C
		n = bR
		o = bU
		p = L
		q = N
		r = O
		s = P
		t = Q
		u = R
		v = 15
		goto a
	}
	fM = fL
	goto bj
dn:
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE - 24
	mF = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(mF)))
	mG = *(*int32)(unsafe.Add(a, uint32(az)))
	mH = *(*int32)(unsafe.Add(a, uint32(az)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(az)+8))
	mJ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	mK = *(*int32)(unsafe.Add(a, uint32(az)+16))
	mL = *(*int32)(unsafe.Add(a, uint32(az)+20))
	c8 = mG
	bW = mH
	c9 = mI
	aY = mJ
	da = mK
	fA = mL
	goto do
x:
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = fK
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + 4
	m9 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = fH
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = fI
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = fJ
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = da
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = aZ
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc + 24
	fL = 0
	goto w
dp:
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP - 4
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	db = mS
	goto dq
dr:
	mU = m.G0
	ap = mU - 32
	m.G0 = ap
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = dc
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = c9
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = bV
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = c8
	bX = base.B2i32(aY == dc)
	dd = dc
	aZ = ap
	goto ds
dt:
	fB = mV
	goto du
dv:
	fC = fB
	goto dw
dx:
	fD = 0
	m.StepsLeft = b - 1
	mX = Fn6407(m, aY, da, fD, -1)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		fH = bX
		fI = bW
		fJ = dd
		fK = fD
		goto x
	}
	df = mX
	goto dy
dz:
	fE = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+28)) = fE
	dg = aZ + 8
	dh = fE
	goto dA
dB:
	m.StepsLeft = b - 1
	m1 = Fn8778(m, 4737, dg, df, dh)
	a = m.M
	b = m.StepsLeft
	fF = 1
	m2 = m.G1
	if m2 == fF {
		fH = dg
		fI = dh
		fJ = df
		fK = fF
		goto x
	}
	fG = m1
	goto dC
dD:
	m.G0 = aZ + 32
	fL = fG
	goto w
bk:
	fN = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	if fN == 10 {
		goto dE
	}
	fO = fN
dF:
	fP = fO
	goto bl
dE:
	fO = 2
	goto dF
bm:
	m.G0 = e + 16
	m.StepsLeft = b
	return aq
}
func Fn4010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ei, ej, ek, el, em, d, en, eo, ep, eq, er, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, eB, aG, x, aH, bj, bk, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, eC, eD, eE, eF, eG, eH, eI, aI, eJ, cx, cy int32
	var cz, cA, bl, aJ, cB, e, B, F, eK, cC, bm, eL, cD, cE, cF, cG int32
	var aK, aL, aM, c, S, ah, cH, cI, ai, eM, bn, bo, t, aN, eN, bp int32
	var y, eO, j, aj, ak, cJ, eP, bq, cK, eQ, eR, br, eS, cL, aO, bs int32
	var cM, eT, cN, bt, bu, cO, al, am, cP, eU, eV, an, eW, eX, u, eY int32
	var z, k, T, eZ, e0, e1, bv, I, cQ, e2, ao, cR, cS, ap, bw, bx int32
	var by, aP, aq, ar, bz, C, J, U, e3, e4, cT, bA, V, as, e5, bB int32
	var bC, bD, cU, bE, aQ, e6, bF, aR, aS, aT, cV, aU, at, au, e7, cW int32
	var e8, cX, aV, e9, fa, fb, fc, fd, bG, fe, ff, fg, aW, cY, cZ, fh int32
	var fi, fj, fk, fl, fm, fn, c0, fo, fp, aX, bH, aY, fq, c1, c2, fr int32
	var fs, ft, fu, fv, fw, fx, fy, fz, bI, fA, fB, fC, fD, fE, fF, aZ int32
	var av, fG, bJ, fH, fI, fJ, fK, fL, W, fM, fN, fO, fP, fQ, fR, K int32
	var a0, bK, a1, c3, c4, fS, fT, fU, fV, fW, fX, fY, c5, fZ, f0, c6 int32
	var a2, h, f1, c7, c8, f2, c9, bL, bM, bN, f3, da, f4, f5, bO, f6 int32
	var f7, f8, bP, f9, ga, gb, gc, gd, ge, gf, X, gg, gh, gi, db, dc int32
	var gj, dd, gk, gl, a3, gm, a4, gn, de, a5, gp, bQ, Y, df, dg, dh int32
	var di, bR, dj, dk, dl, bS, dm, dn, gq, aw, do, dp, dq, a6, a7, gr int32
	var bT, dr, ds, dt, bU, bV, gs, bW, gt, gu, gv, gw, gx, Z, gy, gz int32
	var gA, gB, gC, gD, L, a8, bX, a9, du, dv, gE, gF, gG, gH, gI, gJ int32
	var gK, dw, gL, gM, dx, ba, i, gN, dy, gO, dz, bY, bZ, dA, gP, dB int32
	var gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, aa, g2, g3, g4 int32
	var g5, g6, g7, bb, g8, bc, g9, dC, bd, ha, b0, ab, dD, dE, dF, dG int32
	var b1, dH, dI, dJ, b2, dK, dL, hb, ax, dM, dN, dO, ac, hc, hd, ay int32
	var dP, he, hf, az, hg, hh, v, hi, A, l, ad, hj, hk, hl, b3, N int32
	var dQ, hm, aA, dR, dS, aB, b4, b5, b6, be, aC, aD, b7, D, O, ae int32
	var hn, ho, dT, dU, dV, dW, n, w, o, p, q, hp, af, dX, dY, dZ int32
	var d0, hq, d1, hr, hs, b8, d2, ht, hu, b9, hv, d3, bf, ca, d4, hw int32
	var d5, cb, cc, d6, aE, d7, d8, d9, ea, G, H, P, Q, E, hx, eb int32
	var bg, cd, ce, hy, hz, ec, cf, hA, cg, ch, ci, cj, ck, hB, hC, hD int32
	var hE, hF, hG, f, hH, hI, hJ int32
	var hK, ed, g, ee, bh, hL, ef, eg, cl, aF, bi, ag, r, eh, R, cm int64
	_, _ = fr, gQ
	s = 0
	ei = m.G1
	if ei == 2 {
		goto D
	}
	aG = l0
	x = l1
	aH = l2
	bj = l3
	bk = l4
	cn = s
	co = s
	cp = s
	cq = s
	cr = s
	cs = s
	ct = s
	cu = s
	cv = s
	cw = s
	ed = 0
E:
	eC = m.G1
	if eC == 2 {
		goto F
	}
	aI = s
G:
	eJ = m.G1
	if eJ == 0 {
		goto H
	}
	bl = bj
	aJ = cn
	cB = co
	e = cr
	B = cs
	F = ct
I:
	eK = m.G1
	if eK == 0 {
		goto J
	}
	cD = bl
	cE = aJ
	cF = cB
	cG = cq
	aK = cu
	aL = cv
	aM = cw
K:
	c = aH
	S = cD
	ah = cE
	cH = cF
	cI = cp
	ai = cG
	g = ed
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = m.G1
	if eM == 0 {
		goto M
	}
	bo = ah
	t = cH
	aN = cI
N:
	eN = m.G1
	if eN == 0 {
		goto O
	}
	bp = bo
	y = aN
P:
	eO = m.G1
	if eO == 0 {
		goto Q
	}
	aU = S
	at = bp
	au = ai
	bh = g
R:
	e7 = m.G1
	if aU != 0 {
		goto S
	}
	cW = 1
T:
	if cW != 0 {
		goto U
	}
	aF = bh
V:
	fF = m.G1
	if fF == 0 {
		goto W
	}
	aZ = aU
	av = t
X:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(aI == 1) != 0 {
		goto Y
	}
	dd = aZ
Z:
	gk = m.G1
	if gk == 0 {
		goto aa
	}
	dp = dd
	dq = at
	a6 = av
	a7 = au
	bi = aF
ab:
	gr = m.G1
	if gr == 0 {
		goto ac
	}
	bU = dp
	bV = dq
ad:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(aI == 2) != 0 {
		goto ae
	}
af:
	g6 = m.G1
	if g6 == 0 {
		goto ag
	}
	dN = bV
	dO = a6
	ac = a7
	ag = bi
ah:
	hc = m.G1
	if hc == 0 {
		goto ai
	}
	dT = c
	dU = dN
	dV = dO
	dW = y
aj:
	n = dT
	w = dU
	o = dV
	p = dW
	q = ac
	r = ag
a:
	hp = m.G1
	if hp == 0 {
		goto ak
	}
	af = n
	dX = w
	dY = o
	dZ = p
	d0 = q
	eh = r
al:
	hq = m.G1
	if hq == 0 {
		goto am
	}
	d7 = af
	d8 = dX
	d9 = dY
	ea = dZ
an:
	G = d7
	H = d8
	P = d9
	Q = ea
	E = d0
	R = eh
b:
	hx = m.G1
	if hx == 0 {
		goto ao
	}
ap:
	bg = G
	cd = H
	ce = E
k:
	hy = m.G1
	if hy == 0 {
		goto aq
	}
	ec = cd
ar:
	cf = ec
l:
	hA = m.G1
	if hA == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 68
	em = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(d)))
	eo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	er = *(*int32)(unsafe.Add(a, uint32(d)+20))
	es = *(*int32)(unsafe.Add(a, uint32(d)+24))
	et = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ev = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ew = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+44))
	hK = *(*int64)(unsafe.Add(a, uint32(d)+48))
	ey = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ez = *(*int32)(unsafe.Add(a, uint32(d)+60))
	eA = *(*int32)(unsafe.Add(a, uint32(d)+64))
	eB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = en
	x = eB
	aH = eo
	bj = ep
	bk = eq
	cn = er
	co = es
	cp = et
	cq = eu
	cr = ev
	cs = ew
	ct = ex
	cu = ey
	cv = ez
	cw = eA
	ed = hK
	goto E
i:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = ck
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bk
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ch
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ci
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = cj
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = cm
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aK
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = aL
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = aM
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 68
	m.StepsLeft = b
	return 0
F:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	aI = eI
	goto G
H:
	cx = m.G0
	cy = cx - 32
	m.G0 = cy
	cz = aH + bj
	cA = cz - 1
	bl = base.B2i32(uint32(cA) <= uint32(aH))
	aJ = 0
	cB = cx
	e = cA
	B = cy
	F = cz
	goto I
J:
	if bl != 0 {
		cf = aJ
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aG)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	eL = base.B2i32(bm == 0)
	if bm == 0 {
		cf = aJ
		goto l
	}
	cD = bm
	cE = 1
	cF = eL
	cG = cC
	aK = x + 4
	aL = x + 8
	aM = x + 24
	goto K
M:
	bn = ai + 1
	if bk == 0 {
		goto at
	}
	if S&255 == 32 {
		goto au
	}
	if !(uint32(base.I32_extend8_s(S)-14) <= 4294967290) {
		bg = c
		cd = ah
		ce = bn
		goto k
	}
at:
	bo = 0
	t = bn
	aN = ah & 1
	goto N
au:
	bg = c
	cd = ah
	ce = bn
	goto k
O:
	if aN != 0 {
		bp = 1
		y = base.B2i32(S&255 == 37)
		goto P
	}
	G = c
	H = bo
	P = t
	Q = aN
	E = t
	R = g
	goto b
Q:
	if y == 0 {
		goto av
	}
	j = ai + 2
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+1))))
	ak = aj - 69
	switch ak {
	case 0:
		goto aw
	case 1:
		dN = ak
		dO = t
		ac = j
		ag = g
		goto ah
	default:
	case 32:
		goto ax
	case 33:
		af = c
		dX = ak
		dY = t
		dZ = y
		d0 = j
		eh = g
		goto al
	case 43:
		dp = aj
		dq = ak
		a6 = t
		a7 = j
		bi = g
		goto ab
	case 47:
		goto ay
	}
	cT = base.B2i32(aj&248 != 48)
	if aj&248 != 48 {
		bF = aj
		aR = 1
		aS = cT
		aT = j
		goto m
	}
	bA = 3
	V = t
	as = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bB = int32(*(*int8)(unsafe.Add(a, uint32(e5)+uint32(_consts[78]))))
	if bB == -1 {
		bE = V
		aQ = as
		goto o
	}
	if 7 < bB {
		bE = V
		aQ = as
		goto o
	}
	bC = V + 1
	bD = as<<3 + bB
	if bA < 0 {
		V = bC
		as = bD
		goto n
	}
	cU = bA - 1
	if cU != 0 {
		bA = cU
		V = bC
		as = bD
		goto n
	}
	bE = bC
	aQ = bD
o:
	*(*int32)(unsafe.Add(a, uint32(B+28))) = bE - t
	e6 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	bF = aQ
	aR = base.B2i32(aQ&255 != 0)
	aS = cT
	aT = j + e6 - 1
m:
	cV = base.B2i32(uint32(e) <= uint32(c))
	if uint32(e) <= uint32(c) {
		G = c
		H = aR
		P = cV
		Q = aS
		E = aT
		R = g
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bF)
	G = c + 1
	H = aR
	P = cV
	Q = aS
	E = aT
	R = g
	goto b
ay:
	ee = *(*int64)(unsafe.Add(a, uint32(aM)))
	aU = base.B2i32(ee != 0)
	at = ak
	au = j
	bh = ee
	goto R
av:
	bF = S
	aR = bp
	aS = y
	aT = t
	goto m
aw:
	am = *(*int32)(unsafe.Add(a, _consts[79]))
	cP = am + 16
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if eU&32 != 0 {
		goto az
	}
	an = cP
aA:
	eW = base.B2i32(uint32(e) <= uint32(c))
	if uint32(e) <= uint32(c) {
		n = c
		w = am
		o = eW
		p = y
		q = j
		r = g
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(am+12)))
	u = eX + an
	eY = base.B2i32(uint32(u) <= uint32(an))
	if uint32(u) <= uint32(an) {
		n = c
		w = am
		o = eY
		p = u
		q = j
		r = g
		goto a
	}
	z = c
	k = an
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch T - 46 {
	case 0:
		goto aC
	case 1:
		goto aD
	default:
	}
	eZ = base.B2i32(T == 0)
	if T == 0 {
		n = z
		w = T
		o = eZ
		p = u
		q = j
		r = g
		goto a
	}
aE:
	if uint32(e) <= uint32(z) {
		C = z
		J = k
		U = T
		goto c
	}
	if uint32(u) <= uint32(k) {
		C = z
		J = k
		U = T
		goto c
	}
	ao = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = k + ao
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if cS == 0 {
		goto p
	}
	if cS == 47 {
		goto p
	}
	ap = ao + 1
	bw = ap + k
	bx = z + ap
	if uint32(e) <= uint32(bx) {
		by = ap
		aP = bx
		aq = bw
		goto q
	}
	if uint32(bw) < uint32(u) {
		ao = ap
		goto aF
	}
	by = ap
	aP = bx
	aq = bw
q:
	if uint32(aq) <= uint32(k) {
		bz = by
		goto r
	}
	ar = aq - k
	if ar == 0 {
		bz = ar
		goto r
	}
	base.MemoryCopy(m, aP-ar, k, ar)
	bz = ar
r:
	C = aP
	J = aq
	U = bz
c:
	e3 = base.B2i32(uint32(e) <= uint32(C))
	if uint32(e) <= uint32(C) {
		n = C
		w = U
		o = e3
		p = u
		q = j
		r = g
		goto a
	}
	e4 = base.B2i32(uint32(J) < uint32(u))
	if uint32(J) < uint32(u) {
		z = C
		k = J
		goto aB
	}
	n = C
	w = U
	o = e4
	p = u
	q = j
	r = g
	goto a
ax:
	cJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if cJ != 0 {
		goto aG
	}
	bq = *(*int32)(unsafe.Add(a, _consts[79]))
	cK = bq + 16
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+1)))
	if eQ&32 != 0 {
		goto aH
	}
	br = cK
aI:
	eS = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	cL = br + eS
	aO = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = cL + aO
	if uint32(bs) <= uint32(br) {
		goto aK
	}
	cM = aO - 1
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(cM+cL))))
	if eT != 47 {
		aO = cM
		goto aJ
	}
aK:
	cN = 0 - aO
	*(*int32)(unsafe.Add(a, uint32(aK))) = cN
	*(*int32)(unsafe.Add(a, uint32(x))) = bs
	bt = cN
	bu = bs
aL:
	cO = F - c
	if uint32(F) < uint32(c+bt) {
		goto aM
	}
	al = bt
aN:
	if al == 0 {
		goto s
	}
	if al == 0 {
		goto s
	}
	base.MemoryCopy(m, c, bu, al)
s:
	G = c + al
	H = 1
	P = bu
	Q = cO
	E = j
	R = g
	goto b
aG:
	eP = *(*int32)(unsafe.Add(a, uint32(aK)))
	bt = eP
	bu = cJ
	goto aL
aH:
	eR = *(*int32)(unsafe.Add(a, uint32(cK)))
	br = eR
	goto aI
aM:
	al = cO
	goto aN
az:
	eV = *(*int32)(unsafe.Add(a, uint32(cP)))
	an = eV
	goto aA
t:
	I = k + 1
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(u) <= uint32(I) {
		C = bv
		J = I
		U = I
		goto c
	}
	cQ = I + 1
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if e2 == 47 {
		I = cQ
		goto aO
	}
	C = bv
	J = I
	U = cQ
	goto c
aD:
	e1 = 33
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(e1)
	bv = z + 1
	goto t
aC:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if e0 != 47 {
		goto aE
	}
	bv = z
	goto t
p:
	by = ao
	aP = z + ao
	aq = cR
	goto q
S:
	cW = e7
	goto T
U:
	e8 = m.G1
	cX = 0
	if base.B2i32(e8 == cX)|base.B2i32(aI == cX) != 0 {
		goto aP
	}
	cl = bh
aQ:
	fE = m.G1
	if fE == 0 {
		goto aR
	}
aS:
	aF = cl
	goto V
aP:
	aV = 0
	e9 = m.G1
	if e9 == 2 {
		goto aT
	}
	aW = aV
	cY = aV
	cZ = aV
aU:
	fh = m.G1
	if fh == 2 {
		goto aV
	}
	c0 = aV
aW:
	fo = m.G1
	if fo == 0 {
		goto aX
	}
	bH = cY
	aY = cZ
aY:
	fq = m.G1
	c1 = 0
	if base.B2i32(fq == c1)|base.B2i32(c0 == c1) != 0 {
		goto aZ
	}
a0:
	ft = m.G1
	if ft == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fD = m.G1
	if fD == 1 {
		cg = aU
		ch = at
		ci = t
		cj = au
		cm = bh
		ck = 0
		goto i
	}
	cl = eg
	goto aQ
aT:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 12
	fd = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(bG)))
	ff = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	aW = fe
	cY = fg
	cZ = ff
	goto aU
a2:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = c2
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = aW
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bH
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 12
	eg = 0
	goto u
aV:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	c0 = fn
	goto aW
aX:
	fp = m.G0
	aX = fp - 16
	m.G0 = aX
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 0
	bH = aX + 8
	aY = aX
	goto aY
aZ:
	c2 = 0
	m.StepsLeft = b - 1
	fr = Fn9704(m, c2, 1000000000, bH)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto a2
	}
	goto a0
a1:
	hL = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	ef = base.I64_div_u_s(hL, int64(1000000000))
	if aW != 0 {
		goto a3
	}
a4:
	m.G0 = aY + 16
	eg = ef
	goto u
a3:
	*(*int64)(unsafe.Add(a, uint32(aW))) = ef
	goto a4
aR:
	*(*int64)(unsafe.Add(a, uint32(aM))) = cl
	goto aS
W:
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = aF
	aZ = B + 16
	av = F - c
	goto X
Y:
	bJ = 0
	fH = m.G1
	if fH == 2 {
		goto a5
	}
	K = c
	a0 = av
	bK = 16893329
	a1 = aZ
	c3 = bJ
	c4 = bJ
a6:
	fS = m.G1
	if fS == 2 {
		goto a7
	}
	c5 = bJ
a8:
	fZ = m.G1
	if fZ == 0 {
		goto a9
	}
	a2 = c3
	h = c4
ba:
	f1 = m.G1
	if f1 == 0 {
		goto bb
	}
	bM = a0
	bN = a2
bc:
	f3 = m.G1
	da = 0
	if base.B2i32(f3 == da)|base.B2i32(c5 == da) != 0 {
		goto bd
	}
	bO = bN
be:
	f6 = m.G1
	if f6 == 0 {
		goto bf
	}
bg:
	bP = bO
v:
	f9 = m.G1
	if f9 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dc = 1
	gj = m.G1
	if gj == dc {
		cg = aZ
		ch = at
		ci = av
		cj = au
		cm = aF
		ck = dc
		goto i
	}
	dd = db
	goto Z
a5:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 24
	fL = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(W)))
	fN = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(W)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(W)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(W)+20))
	K = fM
	a0 = fN
	bK = fO
	a1 = fP
	c3 = fR
	c4 = fQ
	goto a6
bi:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = 0
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(X))) = K
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bN
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 24
	db = 0
	goto w
a7:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	c5 = fY
	goto a8
a9:
	f0 = m.G0
	c6 = f0 - 32
	m.G0 = c6
	a2 = base.B2i32(K == 0)
	h = c6
	goto ba
bb:
	if a2 == 0 {
		goto bj
	}
	c8 = a2
bk:
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = K
	f2 = 520
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(f2)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 4149
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = c9
	if K != 0 {
		goto bl
	}
	bL = c9
bm:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bL
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bL
	bM = h + 4
	bN = c8
	goto bc
bj:
	c7 = -1
	if a0 <= 0 {
		bP = c7
		goto v
	}
	c8 = c7
	goto bk
bl:
	bL = a0 - 1
	goto bm
bd:
	m.StepsLeft = b - 1
	f4 = Fn7437(m, bM, bK, a1)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		goto bi
	}
	bO = f4
	goto be
bf:
	if K == 0 {
		bP = bO
		goto v
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f8 = 0
	*(*uint8)(unsafe.Add(a, uint32(f7))) = uint8(f8)
	goto bg
bh:
	m.G0 = h + 32
	db = bP
	goto w
aa:
	if c&3 == 0 {
		Y = c
		goto d
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gl == 0 {
		goto bn
	}
	a3 = c + 1
	if a3&3 == 0 {
		Y = a3
		goto d
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if gm == 0 {
		aw = a3
		goto e
	}
	a4 = c + 2
	if a4&3 == 0 {
		Y = a4
		goto d
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if gn == 0 {
		aw = a4
		goto e
	}
	de = 3
	a5 = c + de
	if a5&de == 0 {
		Y = a5
		goto d
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if gp == 0 {
		aw = a5
		goto e
	}
	bQ = c + 4
	if bQ&3 != 0 {
		aw = bQ
		goto e
	}
	Y = bQ
d:
	df = Y - 5
	dg = Y - 4
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = 4
	di = df + dh
	bR = dg + dh
	dj = *(*int32)(unsafe.Add(a, uint32(bR)))
	dk = -2139062144
	if (16843008-dj|dj)&dk == dk {
		df = di
		dg = bR
		goto bo
	}
	dl = di
	bS = bR
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = 1
	dn = dl + dm
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if gq != 0 {
		dl = dn
		bS = bS + dm
		goto bp
	}
	aw = dn
e:
	do = aw - c
bq:
	n = do + c
	w = at
	o = av
	p = y
	q = au
	r = aF
	goto a
bn:
	do = 0
	goto bq
ac:
	bT = x + 16
	dr = *(*int32)(unsafe.Add(a, uint32(bT)))
	if dr == 0 {
		goto br
	}
	dt = dr
bs:
	*(*int32)(unsafe.Add(a, uint32(B))) = dt
	bU = F - c
	bV = bT
	goto ad
br:
	ds = 42
	*(*int32)(unsafe.Add(a, uint32(bT))) = ds
	dt = ds
	goto bs
ae:
	bW = 0
	gt = m.G1
	if gt == 2 {
		goto bt
	}
	L = c
	a8 = bU
	bX = 16906877
	a9 = B
	du = bW
	dv = bW
bu:
	gE = m.G1
	if gE == 2 {
		goto bv
	}
	dw = bW
bw:
	gL = m.G1
	if gL == 0 {
		goto bx
	}
	ba = du
	i = dv
by:
	gN = m.G1
	if gN == 0 {
		goto bz
	}
	bZ = a8
	dA = ba
bA:
	gP = m.G1
	dB = 0
	if base.B2i32(gP == dB)|base.B2i32(dw == dB) != 0 {
		goto bB
	}
bC:
	gS = m.G1
	if gS == 0 {
		goto bD
	}
j:
	gV = m.G1
	if gV == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	g5 = m.G1
	if g5 == 1 {
		cg = bU
		ch = bV
		ci = a6
		cj = a7
		cm = bi
		ck = 2
		goto i
	}
	goto af
bt:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 24
	gx = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(Z)))
	gz = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	gD = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	L = gy
	a8 = gz
	bX = gA
	a9 = gB
	du = gD
	dv = gC
	goto bu
bF:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = 0
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = L
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = dA
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 24
	goto x
bv:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	dw = gK
	goto bw
bx:
	gM = m.G0
	dx = gM - 32
	m.G0 = dx
	ba = base.B2i32(L == 0)
	i = dx
	goto by
bz:
	if ba == 0 {
		goto bG
	}
	dy = ba
bH:
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = L
	gO = 520
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(gO)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 4149
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = dz
	if L != 0 {
		goto bI
	}
	bY = dz
bJ:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bY
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bY
	bZ = i + 4
	dA = dy
	goto bA
bG:
	if a8 <= 0 {
		goto j
	}
	dy = -1
	goto bH
bI:
	bY = a8 - 1
	goto bJ
bB:
	m.StepsLeft = b - 1
	gQ = Fn7437(m, bZ, bX, a9)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		goto bF
	}
	goto bC
bD:
	if L == 0 {
		goto j
	}
	gT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gU = 0
	*(*uint8)(unsafe.Add(a, uint32(gT))) = uint8(gU)
	goto j
bE:
	m.G0 = i + 32
	goto x
ag:
	if c&3 == 0 {
		ab = c
		goto f
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g7 == 0 {
		goto bK
	}
	bb = c + 1
	if bb&3 == 0 {
		ab = bb
		goto f
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if g8 == 0 {
		ax = bb
		goto g
	}
	bc = c + 2
	if bc&3 == 0 {
		ab = bc
		goto f
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if g9 == 0 {
		ax = bc
		goto g
	}
	dC = 3
	bd = c + dC
	if bd&dC == 0 {
		ab = bd
		goto f
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if ha == 0 {
		ax = bd
		goto g
	}
	b0 = c + 4
	if b0&3 != 0 {
		ax = b0
		goto g
	}
	ab = b0
f:
	dD = ab - 5
	dE = ab - 4
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = 4
	dG = dD + dF
	b1 = dE + dF
	dH = *(*int32)(unsafe.Add(a, uint32(b1)))
	dI = -2139062144
	if (16843008-dH|dH)&dI == dI {
		dD = dG
		dE = b1
		goto bL
	}
	dJ = dG
	b2 = b1
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = 1
	dL = dJ + dK
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if hb != 0 {
		dJ = dL
		b2 = b2 + dK
		goto bM
	}
	ax = dL
g:
	dM = ax - c
bN:
	G = dM + c
	H = 1
	P = a6
	Q = y
	E = a7
	R = bi
	goto b
bK:
	dM = 0
	goto bN
ai:
	hd = *(*int32)(unsafe.Add(a, _consts[80]))
	ay = *(*int32)(unsafe.Add(a, uint32(hd+552)))
	dP = ay + 16
	he = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	if he&32 != 0 {
		goto bO
	}
	az = dP
bP:
	hg = base.B2i32(uint32(e) <= uint32(c))
	if uint32(e) <= uint32(c) {
		n = c
		w = ay
		o = hg
		p = y
		q = ac
		r = ag
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	v = hh + az
	hi = base.B2i32(uint32(v) <= uint32(az))
	if uint32(v) <= uint32(az) {
		n = c
		w = ay
		o = hi
		p = v
		q = ac
		r = ag
		goto a
	}
	A = c
	l = az
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch ad - 46 {
	case 0:
		goto bR
	case 1:
		goto bS
	default:
	}
	hj = base.B2i32(ad == 0)
	if ad == 0 {
		n = A
		w = ad
		o = hj
		p = v
		q = ac
		r = ag
		goto a
	}
bT:
	if uint32(e) <= uint32(A) {
		D = A
		O = l
		ae = ad
		goto h
	}
	if uint32(v) <= uint32(l) {
		D = A
		O = l
		ae = ad
		goto h
	}
	aA = 0
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = l + aA
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if dS == 0 {
		goto y
	}
	if dS == 47 {
		goto y
	}
	aB = aA + 1
	b4 = aB + l
	b5 = A + aB
	if uint32(e) <= uint32(b5) {
		b6 = aB
		be = b5
		aC = b4
		goto z
	}
	if uint32(b4) < uint32(v) {
		aA = aB
		goto bU
	}
	b6 = aB
	be = b5
	aC = b4
z:
	if uint32(aC) <= uint32(l) {
		b7 = b6
		goto A
	}
	aD = aC - l
	if aD == 0 {
		b7 = aD
		goto A
	}
	base.MemoryCopy(m, be-aD, l, aD)
	b7 = aD
A:
	D = be
	O = aC
	ae = b7
h:
	hn = base.B2i32(uint32(e) <= uint32(D))
	if uint32(e) <= uint32(D) {
		n = D
		w = ae
		o = hn
		p = v
		q = ac
		r = ag
		goto a
	}
	ho = base.B2i32(uint32(O) < uint32(v))
	if uint32(O) < uint32(v) {
		A = D
		l = O
		goto bQ
	}
	dT = D
	dU = ae
	dV = ho
	dW = v
	goto aj
bO:
	hf = *(*int32)(unsafe.Add(a, uint32(dP)))
	az = hf
	goto bP
B:
	N = l + 1
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(v) <= uint32(N) {
		D = b3
		O = N
		ae = N
		goto h
	}
	dQ = N + 1
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if hm == 47 {
		N = dQ
		goto bV
	}
	D = b3
	O = N
	ae = dQ
	goto h
bS:
	hl = 33
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(hl)
	b3 = A + 1
	goto B
bR:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if hk != 47 {
		goto bT
	}
	b3 = A
	goto B
y:
	b6 = aA
	be = A + aA
	aC = dR
	goto z
ak:
	G = n
	H = 1
	P = o
	Q = p
	E = q
	R = r
	goto b
am:
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if d1 != 0 {
		goto bW
	}
	hs = *(*int32)(unsafe.Add(a, _consts[80]))
	b8 = *(*int32)(unsafe.Add(a, uint32(hs+552)))
	d2 = b8 + 16
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+1)))
	if ht&32 != 0 {
		goto bX
	}
	b9 = d2
bY:
	hv = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	d3 = b9 + hv
	bf = 0
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = d3 + bf
	if uint32(ca) <= uint32(b9) {
		goto b0
	}
	d4 = bf - 1
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(d4+d3))))
	if hw != 47 {
		bf = d4
		goto bZ
	}
b0:
	d5 = 0 - bf
	*(*int32)(unsafe.Add(a, uint32(x+12))) = d5
	*(*int32)(unsafe.Add(a, uint32(aL))) = ca
	cb = d5
	cc = ca
b1:
	d6 = F - af
	if uint32(F) < uint32(af+cb) {
		goto b2
	}
	aE = cb
b3:
	if aE == 0 {
		goto C
	}
	if aE == 0 {
		goto C
	}
	base.MemoryCopy(m, af, cc, aE)
C:
	d7 = af + aE
	d8 = 1
	d9 = cc
	ea = d6
	goto an
bW:
	hr = *(*int32)(unsafe.Add(a, uint32(x+12)))
	cb = hr
	cc = d1
	goto b1
bX:
	hu = *(*int32)(unsafe.Add(a, uint32(d2)))
	b9 = hu
	goto bY
b2:
	aE = d6
	goto b3
ao:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if eb != 0 {
		c = G
		S = eb
		ah = H
		cH = P
		cI = Q
		ai = E
		g = R
		goto L
	}
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(aG))) = ce
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(hz)
	ec = bg + 1
	goto ar
as:
	m.G0 = B + 32
	m.StepsLeft = b
	return cf
}
func Fn4626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, cv, cw, cx, cy, cz, s, cA, cB, cC, cD, cE, cF, bb, t, n int32
	var V, bc, p, cG, cH, cI, cJ, cK, cL, cM, e, cN, cO, bd, W, u int32
	var cP, be, aH, cQ, bf, bg, cR, cS, cT, cU, cV, cW, cX, bh, cY, cZ int32
	var c0, c1, c2, c3, c4, bi, c5, c6, X, c7, bj, c8, c9, aI, da, db int32
	var dc, dd, de, df, bk, dg, dh, di, dj, dk, bl, dl, c, dm, Y, dn int32
	var bm, do, dp, Z, dq, bn, dr, ds, bo, dt, aa, du, dv, bp, dw, bq int32
	var dx, dy, ab, dz, dA, dB, br, dC, dD, ac, dE, dF, dG, D, dH, aJ int32
	var bs, ad, dI, aK, bt, dJ, ae, aL, dK, af, aM, dL, dM, bu, dN, dO int32
	var dP, dQ, bv, dR, bw, dS, bx, by, d, v, l, dT, dU, q, dV, bz int32
	var dW, dX, E, dY, dZ, bA, bB, d0, bC, d1, d2, d3, d4, d5, d6, d7 int32
	var bD, d8, d9, ea, eb, ec, ed, ee, bE, ef, eg, ag, eh, bF, ei, ej int32
	var aN, ek, el, em, en, eo, ep, bG, eq, er, es, et, eu, bH, ev, ah int32
	var ew, bI, ex, ey, F, ez, eA, eB, aO, eC, eD, eE, G, eF, eG, w int32
	var bJ, eH, bK, eI, eJ, eK, eL, eM, eN, eO, bL, eP, eQ, eR, eS, eT int32
	var eU, eV, bM, eW, eX, ai, eY, bN, eZ, e0, aP, e1, e2, e3, e4, e5 int32
	var e6, bO, e7, e8, e9, fa, fb, bP, fc, aj, fd, fe, ff, bQ, H, bR int32
	var fg, ak, fh, fi, fj, aQ, fk, fl, fm, I, fn, fo, x, bS, fp, bT int32
	var fq, fr, fs, ft, fu, fv, fw, bU, fx, fy, fz, fA, fB, fC, fD, bV int32
	var fE, fF, al, fG, bW, fH, fI, aR, fJ, fK, fL, fM, fN, fO, bX, fP int32
	var fQ, fR, fS, fT, bY, fU, am, fV, fW, fX, bZ, J, b0, fY, an, fZ int32
	var f0, f1, aS, f2, f3, f4, K, f5, f6, y, b1, f7, b2, f8, f9, ga int32
	var gb, gc, gd, ge, b3, gf, gg, gh, gi, gj, gk, gl, b4, gm, gn, ao int32
	var gp, b5, gq, gr, aT, gs, gt, gu, gv, gw, gx, b6, gy, gz, gA, gB int32
	var gC, b7, gD, ap, gE, gF, gG, b8, L, b9, gH, aq, gI, gJ, gK, aU int32
	var gL, gM, gN, N, gO, gP, z, ca, gQ, cb, gR, gS, gT, gU, gV, gW int32
	var gX, cc, gY, gZ, g0, g1, g2, g3, g4, cd, g5, g6, ar, g7, ce, g8 int32
	var g9, aV, ha, hb, hc, hd, he, hf, cf, hg, hh, hi, hj, hk, cg, hl int32
	var as, hm, hn, ho, ch, O, ci, hp, P, hq, hr, hs, cj, ht, o, ck int32
	var Q, hu, R, hv, at, hw, au, r, hx, hy, aW, S, hz, hA, hB, aX int32
	var hC, av, aw, hD, hE, hF, aY, aZ, a0, hG, hH, hI, A, a1, T, hJ int32
	var ax, hK, hL, hM, cl, B, ay, az, hN, aA, aB, aC, hO, hP, hQ, cm int32
	var a2, a3, hR, hS, aD, hT, hU, hV, cn, co, cp, hW, hX, U, hY, a4 int32
	var hZ, h0, cq, aE, h1, a5, cr, h2, h3, a6, cs, h4, h5, a7, ct, h6 int32
	var h7, cu, aF, h8, a8, a9, ba, h9, ia, ib, f, g, h, i, j, k int32
	var ic, id, ie, ig, ih, ii, C, ij, ik, il int32
	_ = ex
	aG = 0
	cv = m.G1
	if cv == 2 {
		goto t
	}
	bb = l0
	t = l1
	n = l2
	V = l3
	bc = aG
	p = aG
u:
	cG = m.G1
	if cG == 2 {
		goto v
	}
	e = aG
w:
	cN = m.G1
	if cN == 0 {
		goto x
	}
	W = bb
	u = bc
y:
	cP = m.G1
	if W != 0 {
		goto z
	}
	be = 1
A:
	aH = 0
	cQ = m.G1
	if base.B2i32(cQ == aH)|base.B2i32(e == aH) != 0 {
		goto B
	}
	bf = aH
C:
	if bf != 0 {
		goto D
	}
	c = V
E:
	dm = m.G1
	if dm != 0 {
		goto F
	}
	Y = base.B2i32(n != 2)
G:
	dn = m.G1
	if dn == 0 {
		goto H
	}
	Z = Y
I:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(e == 1) != 0 {
		goto J
	}
K:
	ds = m.G1
	if ds == 0 {
		goto L
	}
	bo = Z
M:
	dt = m.G1
	if dt != 0 {
		goto N
	}
	aa = base.B2i32(n&1 == 0)
O:
	du = m.G1
	if du == 0 {
		goto P
	}
	ab = aa
Q:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 2) != 0 {
		goto R
	}
S:
	dB = m.G1
	if dB == 0 {
		goto T
	}
	br = ab
U:
	dC = m.G1
	if dC == 0 {
		goto V
	}
	ac = br
W:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(e == 3) != 0 {
		goto X
	}
Y:
	dG = m.G1
	if dG == 0 {
		goto Z
	}
	D = ac
b:
	dH = m.G1
	if dH == 0 {
		goto aa
	}
	d = D
	v = t
	l = p
ab:
	dT = m.G1
	if dT == 0 {
		goto ac
	}
	q = v
ad:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(e == 4) != 0 {
		goto ae
	}
	E = n
af:
	dY = m.G1
	dZ = m.G1
	if dZ != 0 {
		goto ag
	}
	bA = base.B2i32(E != 2)
ah:
	if bA != 0 {
		goto ai
	}
	bB = 1
aj:
	if bB != 0 {
		goto ak
	}
	F = E
al:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 7) != 0 {
		goto am
	}
	aO = q
an:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 8) != 0 {
		goto ao
	}
	G = F
ap:
	eF = m.G1
	eG = m.G1
	if eG != 0 {
		goto aq
	}
	w = base.B2i32(G != 2)
ar:
	if w != 0 {
		goto as
	}
	bJ = 1
at:
	if bJ != 0 {
		goto au
	}
	H = G
	bR = w
av:
	fg = m.G1
	if fg != 0 {
		goto aw
	}
	ak = d + 112
ax:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(e == 11) != 0 {
		goto ay
	}
	aQ = ak
az:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(e == 12) != 0 {
		goto aA
	}
	I = H
aB:
	fn = m.G1
	fo = m.G1
	if fo != 0 {
		goto aC
	}
	x = base.B2i32(I != 2)
aD:
	if x != 0 {
		goto aE
	}
	bS = 1
aF:
	if bS != 0 {
		goto aG
	}
	J = I
	b0 = x
aH:
	fY = m.G1
	if fY != 0 {
		goto aI
	}
	an = d + 200
aJ:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(e == 15) != 0 {
		goto aK
	}
	aS = an
aL:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(e == 16) != 0 {
		goto aM
	}
	K = J
aN:
	f5 = m.G1
	f6 = m.G1
	if f6 != 0 {
		goto aO
	}
	y = base.B2i32(K != 2)
aP:
	if y != 0 {
		goto aQ
	}
	b1 = 1
aR:
	if b1 != 0 {
		goto aS
	}
	L = K
	b9 = y
aT:
	gH = m.G1
	if gH != 0 {
		goto aU
	}
	aq = d + 288
aV:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(e == 19) != 0 {
		goto aW
	}
	aU = aq
aX:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(e == 20) != 0 {
		goto aY
	}
	N = L
aZ:
	gO = m.G1
	gP = m.G1
	if gP != 0 {
		goto a0
	}
	z = base.B2i32(N != 2)
a1:
	if z != 0 {
		goto a2
	}
	ca = 1
a3:
	if ca != 0 {
		goto a4
	}
	O = N
	ci = z
a5:
	hp = m.G1
	if hp != 0 {
		goto a6
	}
	P = d + 376
a7:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(e == 23) != 0 {
		goto a8
	}
	cj = d
a9:
	ht = m.G1
	if ht == 0 {
		goto ba
	}
	o = cj
	ck = P
	Q = O
bb:
	hu = m.G1
	if hu != 0 {
		goto bc
	}
	R = base.B2i32(Q&1 == 0)
bd:
	hv = m.G1
	if hv == 0 {
		goto be
	}
	au = R
	r = Q
bf:
	hx = m.G1
	if hx == 0 {
		goto bg
	}
	S = au
bh:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(e == 24) != 0 {
		goto bi
	}
	aX = o
bj:
	hC = m.G1
	if hC == 0 {
		B = aX
		ay = S
		az = r
		goto d
	}
	av = aX
	aw = S
e:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(e == 25) != 0 {
		goto bk
	}
bl:
	hF = m.G1
	if hF == 0 {
		goto bm
	}
	aY = av
	aZ = aw
	a0 = r
bn:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(e == 26) != 0 {
		goto bo
	}
bp:
	hI = m.G1
	if hI == 0 {
		goto bq
	}
	A = aY
	a1 = aZ
	T = a0
f:
	hJ = m.G1
	if hJ == 0 {
		goto br
	}
	ax = a1
bs:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(e == 27) != 0 {
		goto bt
	}
	cl = A
bu:
	B = cl
	ay = ax
	az = T
d:
	hN = m.G1
	if hN == 0 {
		goto bv
	}
	aA = B
	aB = ay
	aC = az
g:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(e == 28) != 0 {
		goto bw
	}
bx:
	hQ = m.G1
	if hQ == 0 {
		goto by
	}
	cm = aA
	a2 = aB
	a3 = aC
bz:
	hR = m.G1
	if hR == 0 {
		goto bA
	}
	aD = cm
bB:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(e == 29) != 0 {
		goto bC
	}
bD:
	hV = m.G1
	if hV == 0 {
		goto bE
	}
	cn = aD
	co = a2
	cp = a3
bF:
	hW = m.G1
	if hW == 0 {
		goto bG
	}
	ba = cn
bH:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(e == 30) != 0 {
		goto bI
	}
bJ:
	ib = m.G1
	if ib == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 24
	cz = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(s)))
	cB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bb = cA
	t = cF
	n = cB
	V = cC
	bc = cD
	p = cE
	goto u
a:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = k
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = j
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 24
	m.StepsLeft = b
	return 0
v:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	e = cM
	goto w
x:
	cO = m.G0
	bd = cO - 16
	m.G0 = bd
	W = base.B2i32(V != 2)
	u = bd
	goto y
z:
	be = cP
	goto A
B:
	bf = be
	goto C
D:
	bg = 0
	cR = m.G1
	if cR == 2 {
		goto bL
	}
	bh = bg
bM:
	cY = m.G1
	if cY == 2 {
		goto bN
	}
	bi = bg
bO:
	c5 = m.G1
	if c5 == 0 {
		goto bP
	}
	X = bh
bQ:
	c7 = m.G1
	bj = 0
	if base.B2i32(c7 == bj)|base.B2i32(bi == bj) != 0 {
		goto bR
	}
	aI = X
bS:
	da = m.G1
	if da == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dl = m.G1
	if dl == 1 {
		f = W
		g = t
		h = n
		i = V
		j = p
		k = 0
		goto a
	}
	c = bl
	goto E
bL:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	bh = cX
	goto bM
bU:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bk = 4
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + bk
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = X
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + bk
	bl = 0
	goto h
bN:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bi = c4
	goto bO
bP:
	c6 = *(*int32)(unsafe.Add(a, _consts[3]))
	X = c6
	goto bQ
bR:
	m.StepsLeft = b - 1
	c8 = Fn4457(m, X, 8, 40)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto bU
	}
	aI = c8
	goto bS
bT:
	*(*int64)(unsafe.Add(a, uint32(aI+12))) = 2
	bl = aI
	goto h
F:
	Y = W
	goto G
H:
	if Y != 0 {
		bo = Y
		goto M
	}
	if c == 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	do = base.B2i32(bm&31 == 8)
	if bm&31 == 8 {
		D = do
		goto b
	}
i:
	dp = *(*int32)(unsafe.Add(a, _consts[34]))
	Z = dp
	goto I
J:
	m.StepsLeft = b - 1
	Fn3987(m, Z, 16845369, 0)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dr = m.G1
	if dr == bn {
		f = Z
		g = t
		h = n
		i = c
		j = p
		k = bn
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aa = bo
	goto O
P:
	if aa != 0 {
		br = aa
		goto U
	}
	dv = base.B2i32(c&255 == 14)
	if c&255 == 14 {
		D = dv
		goto b
	}
	if c == 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	dw = base.B2i32(bp&31 == 20)
	if bp&31 == 20 {
		D = dw
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	dx = base.B2i32(bq&31 == 8)
	if bq&31 == 8 {
		D = dx
		goto b
	}
j:
	dy = *(*int32)(unsafe.Add(a, _consts[34]))
	ab = dy
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3987(m, ab, 16845271, 0)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		f = ab
		g = t
		h = n
		i = c
		j = p
		k = 2
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	dD = *(*int32)(unsafe.Add(a, _consts[34]))
	ac = dD
	goto W
X:
	m.StepsLeft = b - 1
	Fn3987(m, ac, 16829553, 0)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		f = ac
		g = t
		h = n
		i = c
		j = p
		k = 3
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aJ = 0
	bs = *(*int32)(unsafe.Add(a, _consts[81]))
	if bs == aJ {
		goto bV
	}
	ae = bs
	aL = p
bW:
	if ae != 0 {
		goto bX
	}
bY:
	af = ae
	aM = aL
k:
	dL = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if dL == 1 {
		goto bZ
	}
b0:
	if af == 0 {
		goto b1
	}
	bv = af + 328
b2:
	dR = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = dR
b3:
	bx = aM
	by = bw
b4:
	d = by
	v = base.B2i32(n != 2)
	l = bx
	goto ab
b5:
	dS = *(*int32)(unsafe.Add(a, uint32(ae+328)))
	bx = aL
	by = dS
	goto b4
bV:
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ad
	dI = base.B2i32(ad == 0)
	if ad == 0 {
		af = aJ
		aM = dI
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	bt = base.B2i32(aK == 0)
	if aK == 0 {
		af = aJ
		aM = bt
		goto k
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	ae = dJ
	aL = bt
	goto bW
bX:
	dK = *(*int32)(unsafe.Add(a, _consts[83]))
	if dK == 0 {
		goto b5
	}
	goto bY
bZ:
	dM = *(*int32)(unsafe.Add(a, _consts[80]))
	bu = dM + 616
	dN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if dN != 0 {
		bv = bu
		goto b2
	}
	goto b0
b1:
	dO = *(*int32)(unsafe.Add(a, _consts[80]))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+32)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+328)))
	bw = dQ
	goto b3
ac:
	if v != 0 {
		o = d
		ck = v
		Q = n
		goto bb
	}
	if c&3 != 0 {
		aA = d
		aB = v
		aC = n
		goto g
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if dU&31 != 8 {
		aA = d
		aB = v
		aC = n
		goto g
	}
	q = d + 24
	goto ad
ae:
	bz = 1
	m.StepsLeft = b - 1
	dW = Fn4754(m, c, bz)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == bz {
		f = d
		g = q
		h = n
		i = c
		j = l
		k = 4
		goto a
	}
	E = dW
	goto af
ag:
	bA = l
	goto ah
ai:
	bB = dY
	goto aj
ak:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(e == 5) != 0 {
		goto b6
	}
	ah = E
b7:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(e == 6) != 0 {
		goto b8
	}
b9:
	F = ah
	goto al
b6:
	bC = 0
	d1 = m.G1
	if d1 == 2 {
		goto ca
	}
	bD = bC
cb:
	d8 = m.G1
	if d8 == 2 {
		goto cc
	}
	bE = bC
cd:
	ef = m.G1
	if ef == 0 {
		goto ce
	}
	ag = bD
cf:
	eh = m.G1
	bF = 0
	if base.B2i32(eh == bF)|base.B2i32(bE == bF) != 0 {
		goto cg
	}
	aN = ag
ch:
	ek = m.G1
	if ek == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ev = m.G1
	if ev == 1 {
		f = d
		g = q
		h = E
		i = c
		j = l
		k = 5
		goto a
	}
	ah = bH
	goto b7
ca:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bD = d7
	goto cb
cj:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = 0
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bG = 4
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + bG
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = ag
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + bG
	bH = 0
	goto l
cc:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	bE = ee
	goto cd
ce:
	eg = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = eg
	goto cf
cg:
	m.StepsLeft = b - 1
	ei = Fn4457(m, ag, 8, 40)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		goto cj
	}
	aN = ei
	goto ch
ci:
	*(*int64)(unsafe.Add(a, uint32(aN+12))) = 2
	bH = aN
	goto l
b8:
	bI = 1
	m.StepsLeft = b - 1
	ex = Fn4769(m, c, bI, ah)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == bI {
		f = d
		g = q
		h = ah
		i = c
		j = l
		k = 6
		goto a
	}
	goto b9
am:
	m.StepsLeft = b - 1
	eA = Fn4627(m, d, q, F, 2)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		f = d
		g = q
		h = F
		i = c
		j = l
		k = 7
		goto a
	}
	aO = eA
	goto an
ao:
	m.StepsLeft = b - 1
	eD = Fn4754(m, c, 3)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		f = d
		g = aO
		h = F
		i = c
		j = l
		k = 8
		goto a
	}
	G = eD
	goto ap
aq:
	w = aO
	goto ar
as:
	bJ = eF
	goto at
au:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(e == 9) != 0 {
		goto ck
	}
	aj = G
cl:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(e == 10) != 0 {
		goto cm
	}
	bQ = w
cn:
	H = aj
	bR = bQ
	goto av
ck:
	bK = 0
	eI = m.G1
	if eI == 2 {
		goto co
	}
	bL = bK
cp:
	eP = m.G1
	if eP == 2 {
		goto cq
	}
	bM = bK
cr:
	eW = m.G1
	if eW == 0 {
		goto cs
	}
	ai = bL
ct:
	eY = m.G1
	bN = 0
	if base.B2i32(eY == bN)|base.B2i32(bM == bN) != 0 {
		goto cu
	}
	aP = ai
cv:
	e1 = m.G1
	if e1 == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fc = m.G1
	if fc == 1 {
		f = d
		g = w
		h = G
		i = c
		j = l
		k = 9
		goto a
	}
	aj = bP
	goto cl
co:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	bL = eO
	goto cp
cx:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bO = 4
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + bO
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = ai
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + bO
	bP = 0
	goto m
cq:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bM = eV
	goto cr
cs:
	eX = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = eX
	goto ct
cu:
	m.StepsLeft = b - 1
	eZ = Fn4457(m, ai, 8, 40)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto cx
	}
	aP = eZ
	goto cv
cw:
	*(*int64)(unsafe.Add(a, uint32(aP+12))) = 2
	bP = aP
	goto m
cm:
	m.StepsLeft = b - 1
	fe = Fn4769(m, c, 3, aj)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		f = d
		g = w
		h = aj
		i = c
		j = l
		k = 10
		goto a
	}
	bQ = fe
	goto cn
aw:
	ak = bR
	goto ax
ay:
	m.StepsLeft = b - 1
	fi = Fn4627(m, d, ak, H, 2)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		f = d
		g = ak
		h = H
		i = c
		j = l
		k = 11
		goto a
	}
	aQ = fi
	goto az
aA:
	m.StepsLeft = b - 1
	fl = Fn4754(m, c, 5)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		f = d
		g = aQ
		h = H
		i = c
		j = l
		k = 12
		goto a
	}
	I = fl
	goto aB
aC:
	x = aQ
	goto aD
aE:
	bS = fn
	goto aF
aG:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(e == 13) != 0 {
		goto cy
	}
	am = I
cz:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(e == 14) != 0 {
		goto cA
	}
	bZ = x
cB:
	J = am
	b0 = bZ
	goto aH
cy:
	bT = 0
	fq = m.G1
	if fq == 2 {
		goto cC
	}
	bU = bT
cD:
	fx = m.G1
	if fx == 2 {
		goto cE
	}
	bV = bT
cF:
	fE = m.G1
	if fE == 0 {
		goto cG
	}
	al = bU
cH:
	fG = m.G1
	bW = 0
	if base.B2i32(fG == bW)|base.B2i32(bV == bW) != 0 {
		goto cI
	}
	aR = al
cJ:
	fJ = m.G1
	if fJ == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fU = m.G1
	if fU == 1 {
		f = d
		g = x
		h = I
		i = c
		j = l
		k = 13
		goto a
	}
	am = bY
	goto cz
cC:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	bU = fw
	goto cD
cL:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	bX = 4
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + bX
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = al
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + bX
	bY = 0
	goto n
cE:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	bV = fD
	goto cF
cG:
	fF = *(*int32)(unsafe.Add(a, _consts[3]))
	al = fF
	goto cH
cI:
	m.StepsLeft = b - 1
	fH = Fn4457(m, al, 8, 40)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		goto cL
	}
	aR = fH
	goto cJ
cK:
	*(*int64)(unsafe.Add(a, uint32(aR+12))) = 2
	bY = aR
	goto n
cA:
	m.StepsLeft = b - 1
	fW = Fn4769(m, c, 5, am)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		f = d
		g = x
		h = am
		i = c
		j = l
		k = 14
		goto a
	}
	bZ = fW
	goto cB
aI:
	an = b0
	goto aJ
aK:
	m.StepsLeft = b - 1
	f0 = Fn4627(m, d, an, J, 2)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		f = d
		g = an
		h = J
		i = c
		j = l
		k = 15
		goto a
	}
	aS = f0
	goto aL
aM:
	m.StepsLeft = b - 1
	f3 = Fn4754(m, c, 7)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		f = d
		g = aS
		h = J
		i = c
		j = l
		k = 16
		goto a
	}
	K = f3
	goto aN
aO:
	y = aS
	goto aP
aQ:
	b1 = f5
	goto aR
aS:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(e == 17) != 0 {
		goto cM
	}
	ap = K
cN:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 18) != 0 {
		goto cO
	}
	b8 = y
cP:
	L = ap
	b9 = b8
	goto aT
cM:
	b2 = 0
	f8 = m.G1
	if f8 == 2 {
		goto cQ
	}
	b3 = b2
cR:
	gf = m.G1
	if gf == 2 {
		goto cS
	}
	b4 = b2
cT:
	gm = m.G1
	if gm == 0 {
		goto cU
	}
	ao = b3
cV:
	gp = m.G1
	b5 = 0
	if base.B2i32(gp == b5)|base.B2i32(b4 == b5) != 0 {
		goto cW
	}
	aT = ao
cX:
	gs = m.G1
	if gs == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gD = m.G1
	if gD == 1 {
		f = d
		g = y
		h = K
		i = c
		j = l
		k = 17
		goto a
	}
	ap = b7
	goto cN
cQ:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	b3 = ge
	goto cR
cZ:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	b6 = 4
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + b6
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = ao
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + b6
	b7 = 0
	goto o
cS:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	b4 = gl
	goto cT
cU:
	gn = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = gn
	goto cV
cW:
	m.StepsLeft = b - 1
	gq = Fn4457(m, ao, 8, 40)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		goto cZ
	}
	aT = gq
	goto cX
cY:
	*(*int64)(unsafe.Add(a, uint32(aT+12))) = 2
	b7 = aT
	goto o
cO:
	m.StepsLeft = b - 1
	gF = Fn4769(m, c, 7, ap)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		f = d
		g = y
		h = ap
		i = c
		j = l
		k = 18
		goto a
	}
	b8 = gF
	goto cP
aU:
	aq = b9
	goto aV
aW:
	m.StepsLeft = b - 1
	gJ = Fn4627(m, d, aq, L, 2)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		f = d
		g = aq
		h = L
		i = c
		j = l
		k = 19
		goto a
	}
	aU = gJ
	goto aX
aY:
	m.StepsLeft = b - 1
	gM = Fn4754(m, c, 9)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		f = d
		g = aU
		h = L
		i = c
		j = l
		k = 20
		goto a
	}
	N = gM
	goto aZ
a0:
	z = aU
	goto a1
a2:
	ca = gO
	goto a3
a4:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(e == 21) != 0 {
		goto c0
	}
	as = N
c1:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(e == 22) != 0 {
		goto c2
	}
	ch = z
c3:
	O = as
	ci = ch
	goto a5
c0:
	cb = 0
	gR = m.G1
	if gR == 2 {
		goto c4
	}
	cc = cb
c5:
	gY = m.G1
	if gY == 2 {
		goto c6
	}
	cd = cb
c7:
	g5 = m.G1
	if g5 == 0 {
		goto c8
	}
	ar = cc
c9:
	g7 = m.G1
	ce = 0
	if base.B2i32(g7 == ce)|base.B2i32(cd == ce) != 0 {
		goto da
	}
	aV = ar
db:
	ha = m.G1
	if ha == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hl = m.G1
	if hl == 1 {
		f = d
		g = z
		h = N
		i = c
		j = l
		k = 21
		goto a
	}
	as = cg
	goto c1
c4:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	cc = gX
	goto c5
dd:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = 0
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	cf = 4
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + cf
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = ar
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + cf
	cg = 0
	goto p
c6:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	cd = g4
	goto c7
c8:
	g6 = *(*int32)(unsafe.Add(a, _consts[3]))
	ar = g6
	goto c9
da:
	m.StepsLeft = b - 1
	g8 = Fn4457(m, ar, 8, 40)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		goto dd
	}
	aV = g8
	goto db
dc:
	*(*int64)(unsafe.Add(a, uint32(aV+12))) = 2
	cg = aV
	goto p
c2:
	m.StepsLeft = b - 1
	hn = Fn4769(m, c, 9, as)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		f = d
		g = z
		h = as
		i = c
		j = l
		k = 22
		goto a
	}
	ch = hn
	goto c3
a6:
	P = ci
	goto a7
a8:
	m.StepsLeft = b - 1
	hr = Fn4627(m, d, P, O, 2)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		f = d
		g = P
		h = O
		i = c
		j = l
		k = 23
		goto a
	}
	cj = hr
	goto a9
ba:
	B = c
	ay = P
	az = O
	goto d
bc:
	R = ck
	goto bd
be:
	if R != 0 {
		aY = o
		aZ = R
		a0 = Q
		goto bn
	}
	at = Q >> 1
	if 5 <= uint32(at) {
		cm = o
		a2 = R
		a3 = at
		goto bz
	}
	hw = base.B2i32(c&255 == 14)
	if c&255 == 14 {
		A = o
		a1 = hw
		T = at
		goto f
	}
	au = c & 3
	r = at
	goto bf
bg:
	if au != 0 {
		av = o
		aw = au
		goto e
	}
	hy = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = hy&31 - 8
	switch aW {
	case 0:
	default:
		av = o
		aw = aW
		goto e
	case 12:
		A = o
		a1 = aW
		T = r
		goto f
	}
	S = r*88 + o + 24
	goto bh
bi:
	m.StepsLeft = b - 1
	hA = Fn4627(m, o, S, c, 2)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		f = o
		g = S
		h = r
		i = c
		j = l
		k = 24
		goto a
	}
	aX = hA
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn4007(m, 16845271, 0)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		f = av
		g = aw
		h = r
		i = c
		j = l
		k = 25
		goto a
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	m.StepsLeft = b - 1
	Fn4007(m, 16829553, 0)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		f = aY
		g = aZ
		h = a0
		i = c
		j = l
		k = 26
		goto a
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	ax = T*88 + A + 24
	goto bs
bt:
	m.StepsLeft = b - 1
	hL = Fn4627(m, A, ax, 2, c)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		f = A
		g = ax
		h = T
		i = c
		j = l
		k = 27
		goto a
	}
	cl = hL
	goto bu
bv:
	if B == 10 {
		cn = B
		co = ay
		cp = az
		goto bF
	}
	m.G0 = u + 16
	m.StepsLeft = b
	return B
bw:
	m.StepsLeft = b - 1
	Fn4007(m, 16845369, 0)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		f = aA
		g = aB
		h = aC
		i = c
		j = l
		k = 28
		goto a
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	hS = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = hS
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn3987(m, aD, 16883755, 0)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		f = aD
		g = a2
		h = a3
		i = c
		j = l
		k = 29
		goto a
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	hX = *(*int32)(unsafe.Add(a, _consts[0]))
	U = 0
	hY = m.G0
	a4 = hY - 16
	if c == U {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if hZ&31 != 20 {
		goto c
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a9 = h0
q:
	*(*int32)(unsafe.Add(a, uint32(u))) = a9
	ba = hX
	goto bH
c:
	if 44799 < uint32(c) {
		goto de
	}
	cq = 8
df:
	aE = int32(uint32(c) >> (uint(cq) % 32))
	if aE == 0 {
		a8 = U
		goto r
	}
	h1 = *(*int32)(unsafe.Add(a, _consts[84]))
	if uint32(h1) <= uint32(aE) {
		a8 = U
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = a5
	cr = a5 + 20
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+16))))
	if h2&1 == 0 {
		goto dg
	}
	a6 = cr
dh:
	cs = int32(uint32(aE) >> 9)
	h4 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if uint32(h4) <= uint32(cs) {
		aF = U
		goto s
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h5+cs<<2)))
	if a7 == 0 {
		aF = U
		goto s
	}
	ct = a7 + 20
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+16))))
	if h6&1 != 0 {
		goto di
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = h7
dj:
	aF = cu + aE&511<<3 + 8
s:
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a4 + 12
	if aF == 0 {
		goto dk
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	a8 = h8
r:
	a9 = a8
	goto q
de:
	cq = 12
	goto df
dg:
	h3 = *(*int32)(unsafe.Add(a, uint32(cr)))
	a6 = h3
	goto dh
di:
	cu = ct
	goto dj
dk:
	a9 = 0
	goto q
bI:
	m.StepsLeft = b - 1
	Fn3987(m, ba, 16995255, u)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		f = ba
		g = co
		h = cp
		i = c
		j = l
		k = 30
		goto a
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4666(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, c5, c6, c7, c8, c9, b, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, d, i int32
	var bM, bN, bO, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var bP, bQ, aF, aG, aH, dx, dy, dz, dA, dB, dC, dD, p, dE, dF, bR int32
	var a2, dG, dH, dI, bS, aj, g, a3, aI, dJ, bT, dK, aJ, dL, a4, bU int32
	var a5, dM, bV, dN, dO, dP, dQ, dR, bW, dS, j, dT, dU, dV, dW, dX int32
	var dY, dZ, bX, d0, bY, d1, d2, bZ, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, b0, ee, ef, eg, aK, eh, a6, ei, ej, aL, ek, b1, el int32
	var em, aM, en, eo, a7, ep, eq, er, es, et, a8, a9, b2, eu, ev, b3 int32
	var ba, bb, aN, b4, l, b5, b6, z, q, r, s, t, u, v, w, b7 int32
	var A, B, C, D, b8, ak, n, aO, E, ew, ex, h, ey, ez, eA, b9 int32
	var aP, aQ, bc, bd, ca, cb, al, eB, cc, eC, cd, be, ce, eD, eE, eF int32
	var cf, eG, cg, eH, ch, bf, eI, eJ, eK, eL, ci, cj, aR, ck, am, an int32
	var ao, cl, cm, cn, co, cp, bg, cq, ap, af, aq, eM, aS, eN, eO, eP int32
	var eQ, bh, cr, eR, cs, ct, cu, cv, cw, eS, eT, bi, eU, eV, cx, bj int32
	var eW, cy, eX, eY, cz, cA, cB, cC, eZ, bk, e0, bl, aT, e1, bm, e2 int32
	var cD, ag, bn, e3, e4, e5, bo, bp, e6, e7, aU, bq, e8, e9, br, fa int32
	var aV, ah, bs, fb, cE, bt, fc, fd, fe, ff, fg, fh, cF, fi, k, fj int32
	var fk, fl, fm, fn, fo, fp, cG, fq, cH, fr, fs, cI, ft, fu, fv, fw int32
	var fx, fy, fz, fA, fB, fC, fD, cJ, fE, fF, fG, aW, fH, bu, fI, bv int32
	var fJ, cK, aX, cL, fK, fL, fM, bw, fN, fO, bx, fP, cM, aY, fQ, fR int32
	var cN, cO, fS, F, G, H, I, J, K, L, N, O, P, Q, R, S int32
	var T, U, V, W, X, Y, fT, fU, fV, fW, fX, fY, c, fZ, f0, f1 int32
	var by, f2, f3, f4, Z, x, y, f5, bz, f6, bA, cP, cQ, cR, aZ, cS int64
	var cT, bB, f7, bC, o, bD, f8, bE, f9, bF, cU, cV, cW, a0, cX, cY int64
	var ga, gb, bG, bH, a1, gc, bI, cZ, c0, c1, c2, aa, ab, ac int64
	var gd, ai, c3, bJ, bK, ad, ge, gf, ar, gg, bL, c4, ae float64
	_ = eU
	f = 0
	by = 0
	c5 = m.G1
	if c5 == 2 {
		goto n
	}
	d = l0
	i = l1
	bM = f
	bN = f
	bO = f
	as = f
	at = f
	au = f
	av = f
	aw = f
	ax = f
	ay = f
	az = f
	aA = f
	aB = f
	aC = f
	aD = f
	aE = f
	bP = f
	bQ = f
	aF = f
	aG = f
	aH = f
	Z = by
	x = by
	y = by
	ai = float64(0)
o:
	dx = m.G1
	if dx == 2 {
		goto p
	}
	p = f
q:
	dE = m.G1
	if dE == 0 {
		goto r
	}
	bS = bM
	aj = bN
	g = bO
	a3 = bP
	aI = bQ
s:
	dJ = m.G1
	if dJ == 0 {
		goto t
	}
	aJ = bS
u:
	dL = m.G1
	if dL == 0 {
		goto v
	}
	a5 = aJ
w:
	dM = m.G1
	bV = 0
	if base.B2i32(dM == bV)|base.B2i32(p == bV) != 0 {
		goto x
	}
	a6 = a5
y:
	ei = m.G1
	if ei == 0 {
		goto z
	}
	aL = a6
	bB = Z
	bK = ai
A:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(p == 1) != 0 {
		goto B
	}
	bC = bB
C:
	em = m.G1
	if em == 0 {
		goto D
	}
E:
	aM = aL
	o = bC
	ad = bK
e:
	en = m.G1
	if en == 0 {
		goto F
	}
	b4 = aM
	l = as
	b5 = at
	b6 = au
	z = av
	q = aw
	r = ax
	s = ay
	t = az
	u = aA
	v = aB
	w = aC
	b7 = aD
	A = aE
	B = aF
	C = aG
	D = aH
G:
	b8 = b4
	ak = aj
	n = b5
	aO = b6
	E = b7
H:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ew = m.G1
	if ew == 0 {
		goto I
	}
	h = b8
J:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(p == 2) != 0 {
		goto K
	}
L:
	eA = m.G1
	if eA == 0 {
		goto M
	}
	cl = h
	cm = ak
	cn = n
	co = aO
	cp = E
N:
	bg = cl
	cq = cm
	ap = cn
	af = co
	aq = cp
O:
	eM = m.G1
	if eM == 0 {
		goto P
	}
	bl = bg
	aT = cq
Q:
	e1 = m.G1
	if e1 == 0 {
		goto R
	}
	ag = bl
	bn = aT
S:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(p == 3) != 0 {
		goto T
	}
U:
	e5 = m.G1
	if e5 == 0 {
		goto V
	}
	bp = bn
W:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(p == 4) != 0 {
		goto X
	}
Y:
	aU = ag
	bq = bp
i:
	e8 = m.G1
	if e8 == 0 {
		goto Z
	}
	br = bq
aa:
	fa = m.G1
	if fa == 0 {
		goto ab
	}
	ah = aU
	bs = br
ac:
	fb = m.G1
	if fb == 0 {
		goto ad
	}
	bt = bs
	ar = ad
ae:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(p == 5) != 0 {
		goto af
	}
	bu = bt
ag:
	fI = m.G1
	if fI == 0 {
		goto ah
	}
	aX = ah
	cL = l
	bG = o
	bH = x
	a1 = y
ai:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(p == 6) != 0 {
		goto aj
	}
	bI = bG
ak:
	fM = m.G1
	if fM == 0 {
		goto al
	}
am:
	bw = aX
an:
	fN = m.G1
	if fN == 0 {
		goto ao
	}
	cM = bw
ap:
	aY = cM
f:
	fQ = m.G1
	if fQ != 0 {
		goto aq
	}
	fR = *(*int32)(unsafe.Add(a, uint32(i+52)))
	cN = base.B2i32(fR != 0)
ar:
	cO = cN
as:
	fS = m.G1
	if fS == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 124
	c9 = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(b)))
	db = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	de = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	gd = *(*float64)(unsafe.Add(a, uint32(b)+40))
	df = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	di = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	do = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	du = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = da
	i = dw
	bM = db
	bN = dc
	bO = dd
	as = de
	at = df
	au = dg
	av = dh
	aw = di
	ax = dj
	ay = dk
	az = dl
	aA = dm
	aB = dn
	aC = do
	aD = dp
	aE = dq
	bP = dr
	bQ = ds
	aF = dt
	aG = du
	aH = dv
	Z = f2
	x = f3
	y = f4
	ai = gd
	goto o
a:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = Y
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ab
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = X
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 124
	m.StepsLeft = e
	return 0
p:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	p = dD
	goto q
r:
	dF = m.G0
	bR = dF - 32
	m.G0 = bR
	a2 = int32(*(*int16)(unsafe.Add(a, uint32(i))))
	dG = base.I32_div_u_s(int32(24576), a2)
	dH = base.I32_div_u_s(int32(49152), a2)
	dI = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	bS = a2
	aj = dI
	g = bR
	a3 = dG
	aI = dH
	goto s
t:
	bT = 0
	if aj == bT {
		cO = bT
		goto as
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d+560)))
	aJ = base.B2i32(dK == 0)
	goto u
v:
	if aJ != 0 {
		aM = aJ
		o = Z
		ad = ai
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+572)))
	if a4 == 0 {
		aM = a4
		o = Z
		ad = ai
		goto e
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(a4+8)))
	bU = base.B2i32(base.F64_gt(c3, float64(0)) == 0)
	if base.F64_gt(c3, float64(0)) == 0 {
		aM = bU
		o = Z
		ad = ai
		goto e
	}
	a5 = bU
	goto w
x:
	dN = m.G1
	if dN == 2 {
		goto au
	}
	j = g
	bz = 0
av:
	dT = m.G1
	if dT == 2 {
		goto aw
	}
	bX = 0
ax:
	d0 = m.G1
	if d0 != 0 {
		goto ay
	}
	bY = 0
az:
	d1 = m.G1
	if d1 == 0 {
		goto aA
	}
aB:
	d2 = m.G1
	bZ = 0
	if base.B2i32(d2 == bZ)|base.B2i32(bX == bZ) != 0 {
		goto aC
	}
	bA = bz
aD:
	d4 = m.G1
	if d4 == 0 {
		goto aE
	}
aF:
	d6 = m.G1
	if d6 == 0 {
		goto aG
	}
aH:
	d7 = m.G1
	if d7 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eh = m.G1
	if eh == 1 {
		F = a5
		G = aj
		H = as
		I = at
		J = au
		K = av
		L = aw
		N = ax
		O = ay
		P = az
		Q = aA
		R = aB
		S = aC
		T = aD
		U = aE
		V = aF
		W = aG
		X = aH
		aa = Z
		ab = x
		ac = y
		ae = ai
		Y = 0
		goto a
	}
	a6 = aK
	goto y
au:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(bW)))
	f5 = *(*int64)(unsafe.Add(a, uint32(bW)+4))
	j = dS
	bz = f5
	goto av
aJ:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = j
	*(*int64)(unsafe.Add(a, uint32(b0)+4)) = bz
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	aK = 0
	goto b
aw:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bX = dZ
	goto ax
ay:
	bY = 1
	goto az
aA:
	switch bY {
	case 0:
	case 1:
		goto aF
	default:
		goto aH
	}
	goto aB
aC:
	m.StepsLeft = e - 1
	f6 = Fn9668(m)
	a = m.M
	e = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto aJ
	}
	bA = f6
	goto aD
aE:
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cP
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cP
	cQ = 1000000000
	cR = base.I64_div_u_s(bA, cQ)
	*(*int64)(unsafe.Add(a, uint32(j))) = cR
	d5 = base.I32_div_u_s(base.I32_wrap_i64(bA-cR*cQ), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(d5)
	aK = 0
	goto b
aG:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aZ
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(j))) = aZ
	aK = 0
	goto b
aI:
	*(*int32)(unsafe.Add(a, _consts[86])) = 28
	aK = -1
	goto b
z:
	if a6 != 0 {
		goto aK
	}
	ej = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cS = *(*int64)(unsafe.Add(a, uint32(g)))
	cT = cS
	bJ = base.F64_add(base.F64_mul(base.F64_convert_i32_s(ej*1000), float64(1e-09)), base.F64_convert_i64_s(cS))
aL:
	*(*float64)(unsafe.Add(a, uint32(d+640))) = bJ
	aL = d + 656
	bB = cT
	bK = bJ
	goto A
aK:
	cT = Z
	bJ = float64(0)
	goto aL
B:
	m.StepsLeft = e - 1
	f7 = Fn8047(m)
	a = m.M
	e = m.StepsLeft
	b1 = 1
	el = m.G1
	if el == b1 {
		F = aL
		G = aj
		H = as
		I = at
		J = au
		K = av
		L = aw
		N = ax
		O = ay
		P = az
		Q = aA
		R = aB
		S = aC
		T = aD
		U = aE
		V = aF
		W = aG
		X = aH
		aa = bB
		ab = x
		ac = y
		ae = bK
		Y = b1
		goto a
	}
	bC = f7
	goto C
D:
	*(*int64)(unsafe.Add(a, uint32(aL))) = bC
	goto E
F:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d+520))))
	a7 = *(*int32)(unsafe.Add(a, _consts[80]))
	ep = *(*int32)(unsafe.Add(a, _consts[81]))
	if ep == 0 {
		goto aM
	}
aN:
	er = *(*int32)(unsafe.Add(a, uint32(a7+584)))
	if er != 0 {
		goto c
	}
	es = *(*int32)(unsafe.Add(a, _consts[87]))
	if es != 0 {
		goto c
	}
	et = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if et&1 != 0 {
		goto c
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(a7+32)))
	if a9 == a8 {
		ba = a9
		bb = a8
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(a9+332)))
	eu = base.B2i32(b2 == 0)
	if b2 == 0 {
		ba = eu
		bb = a8
		goto j
	}
c:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	b3 = ev & 128
	ba = b3
	bb = base.B2i32(b3 == 0)
j:
	aN = 0
	b4 = ba
	l = g + 4
	b5 = aN
	b6 = aN
	z = bb
	q = i + 80
	r = d + 468
	s = i + 84
	t = d + 464
	u = i + 28
	v = i + 76
	w = d + 1320
	b7 = aN
	A = d + 17
	B = base.B2i32(eo != aN)
	C = i + 56
	D = i - -64
	goto G
aM:
	eq = *(*int32)(unsafe.Add(a, uint32(a7+24)))
	if eq != 1 {
		goto c
	}
	goto aN
I:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bD
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(l))) = bD
	ex = aO & 1
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(ex)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	h = ak
	goto J
K:
	m.StepsLeft = e - 1
	Fn4678(m, d, i, g)
	a = m.M
	e = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		F = h
		G = ak
		H = l
		I = n
		J = aO
		K = z
		L = q
		N = r
		O = s
		P = t
		Q = u
		R = v
		S = w
		T = E
		U = A
		V = B
		W = C
		X = D
		aa = o
		ab = x
		ac = y
		ae = ad
		Y = 2
		goto a
	}
	goto L
M:
	b9 = 52
	aP = *(*int32)(unsafe.Add(a, uint32(h+b9)))
	aQ = aP - b9
	if aP != C {
		goto aO
	}
	bc = 0
aP:
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = ca + cb
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(h+18))))
	if al != eB {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(cc) <= 1 {
		goto aQ
	}
aR:
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	cd = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = cc - cd
	be = 0
	*(*int32)(unsafe.Add(a, uint32(h+32))) = be
	*(*int32)(unsafe.Add(a, uint32(h+16))) = be
	*(*uint16)(unsafe.Add(a, uint32(h+20))) = uint16(be)
	ce = *(*int32)(unsafe.Add(a, uint32(h+56)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aP
	*(*int32)(unsafe.Add(a, uint32(aP+4))) = ce
	eD = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(h+40))) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = eE - al
	eF = *(*int32)(unsafe.Add(a, uint32(t)))
	cf = eF + cd
	*(*int32)(unsafe.Add(a, uint32(t))) = cf
	am = cf
	an = n
	ao = E
g:
	if bc != 0 {
		b8 = am
		ak = aQ
		n = an
		aO = bd
		E = ao
		goto H
	}
	cl = am
	cm = aQ
	cn = an
	co = bd
	cp = ao
	goto N
aO:
	bc = aQ
	goto aP
k:
	if 0 < al {
		goto aS
	}
	cj = h + 40
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	am = cj
	an = n
	ao = E
	goto g
aQ:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if eC&32 == 0 {
		goto k
	}
	goto aR
h:
	*(*int32)(unsafe.Add(a, uint32(ch))) = h
	*(*int32)(unsafe.Add(a, uint32(h+40))) = bf
	aR = E + al
	ck = base.B2i32(aI < aR)
	if aI < aR {
		bg = ck
		cq = aQ
		ap = n
		af = bd
		aq = aR
		goto O
	}
	am = ck
	an = n
	ao = aR
	goto g
aS:
	eG = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = cb + eG
	cg = i + 32
	eH = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ca + eH
	ch = i + 52
	bf = *(*int32)(unsafe.Add(a, uint32(ch)))
	if a3 <= n {
		goto h
	}
	if bf == 0 {
		goto h
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bf+40)))
	if eI == 0 {
		goto h
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(h+40))) = eJ
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(h+20))))
	eL = *(*int32)(unsafe.Add(a, uint32(w)))
	ci = eK + eL
	*(*int32)(unsafe.Add(a, uint32(w))) = ci
	am = ci
	an = n + al
	ao = E
	goto g
P:
	if af&1 == 0 {
		bk = bg
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, _consts[89]))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	if eN&16 != 0 {
		goto aT
	}
	eT = m.G0
	bi = eT - 16
	m.G0 = bi
	eU = 18732228
	eV = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = int32(int64(eV) | int64(int32(1)<<(uint(aS)%32)))
	cx = *(*int32)(unsafe.Add(a, _consts[80]))
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = bj
	if bj != 0 {
		goto aU
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cx+32)))
	cy = *(*int32)(unsafe.Add(a, uint32(eW+228)))
	if cy != 0 {
		goto aV
	}
	eX = *(*int32)(unsafe.Add(a, uint32(cx+36)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX+24)))
	cz = eY
aW:
	cA = cz
aX:
	cB = 16
	cC = cA + cB
	eZ = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = eZ | 4
	m.G0 = bi + cB
	bk = aS
l:
	e0 = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	bl = bk
	aT = e0
	goto Q
aT:
	eO = *(*int32)(unsafe.Add(a, _consts[80]))
	eP = *(*int32)(unsafe.Add(a, uint32(eO+32)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	bh = *(*int32)(unsafe.Add(a, uint32(eQ+20)))
	cr = bh + 244
	eR = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = int32(int64(eR) | int64(int32(1)<<(uint(aS)%32)))
	cs = *(*int32)(unsafe.Add(a, uint32(bh+228)))
	if cs == 0 {
		goto aY
	}
	cv = cs
aZ:
	cw = cv + 16
	eS = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = eS | 4
m:
	bk = aS
	goto l
aY:
	ct = *(*int32)(unsafe.Add(a, uint32(bh+232)))
	if ct == 0 {
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ct+24)))
	if cu == 0 {
		goto m
	}
	cv = cu
	goto aZ
aU:
	cA = bj
	goto aX
aV:
	cz = cy
	goto aW
R:
	if aT != 0 {
		aU = bl
		bq = aT
		goto i
	}
	bm = d + 1340
	e2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	cD = e2 - 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = cD
	ag = bm
	bn = cD
	goto S
T:
	m.StepsLeft = e - 1
	Fn4677(m, d, i)
	a = m.M
	e = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		F = ag
		G = bn
		H = l
		I = ap
		J = af
		K = z
		L = q
		N = r
		O = s
		P = t
		Q = u
		R = v
		S = w
		T = aq
		U = A
		V = B
		W = C
		X = D
		aa = o
		ab = x
		ac = y
		ae = ad
		Y = 3
		goto a
	}
	goto U
V:
	bo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bo != 0 {
		aU = ag
		bq = bo
		goto i
	}
	bp = bo
	goto W
X:
	m.StepsLeft = e - 1
	Fn4667(m, d)
	a = m.M
	e = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		F = ag
		G = bp
		H = l
		I = ap
		J = af
		K = z
		L = q
		N = r
		O = s
		P = t
		Q = u
		R = v
		S = w
		T = aq
		U = A
		V = B
		W = C
		X = D
		aa = o
		ab = x
		ac = y
		ae = ad
		Y = 4
		goto a
	}
	goto Y
Z:
	e9 = *(*int32)(unsafe.Add(a, uint32(d+560)))
	br = base.B2i32(e9 == 0)
	goto aa
ab:
	if br != 0 {
		aY = aU
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d+572)))
	if aV == 0 {
		aY = aV
		goto f
	}
	ge = *(*float64)(unsafe.Add(a, uint32(aV+8)))
	ah = aV
	bs = base.B2i32(base.F64_gt(ge, float64(0)) == 0)
	goto ac
ad:
	if bs != 0 {
		bw = ah
		goto an
	}
	cE = d + 640
	gf = *(*float64)(unsafe.Add(a, uint32(cE)))
	bt = cE
	ar = gf
	goto ae
af:
	fd = m.G1
	if fd == 2 {
		goto a0
	}
	k = g
	bE = 0
a1:
	fj = m.G1
	if fj == 2 {
		goto a2
	}
	cG = 0
a3:
	fq = m.G1
	if fq != 0 {
		goto a4
	}
	cH = 0
a5:
	fr = m.G1
	if fr == 0 {
		goto a6
	}
a7:
	fs = m.G1
	cI = 0
	if base.B2i32(fs == cI)|base.B2i32(cG == cI) != 0 {
		goto a8
	}
	bF = bE
a9:
	fu = m.G1
	if fu == 0 {
		goto ba
	}
bb:
	fw = m.G1
	if fw == 0 {
		goto bc
	}
bd:
	fx = m.G1
	if fx == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fH = m.G1
	if fH == 1 {
		F = ah
		G = bt
		H = l
		I = ap
		J = af
		K = z
		L = q
		N = r
		O = s
		P = t
		Q = u
		R = v
		S = w
		T = aq
		U = A
		V = B
		W = C
		X = D
		aa = o
		ab = x
		ac = y
		ae = ar
		Y = 5
		goto a
	}
	bu = aW
	goto ag
a0:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 12
	fh = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(cF)))
	f8 = *(*int64)(unsafe.Add(a, uint32(cF)+4))
	k = fi
	bE = f8
	goto a1
bf:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = k
	*(*int64)(unsafe.Add(a, uint32(cJ)+4)) = bE
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 12
	aW = 0
	goto d
a2:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	cG = fp
	goto a3
a4:
	cH = 1
	goto a5
a6:
	switch cH {
	case 0:
	case 1:
		goto bb
	default:
		goto bd
	}
	goto a7
a8:
	m.StepsLeft = e - 1
	f9 = Fn9668(m)
	a = m.M
	e = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		goto bf
	}
	bF = f9
	goto a9
ba:
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cU
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cU
	cV = 1000000000
	cW = base.I64_div_u_s(bF, cV)
	*(*int64)(unsafe.Add(a, uint32(k))) = cW
	fv = base.I32_div_u_s(base.I32_wrap_i64(bF-cW*cV), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(fv)
	aW = 0
	goto d
bc:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = a0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = a0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(k))) = a0
	aW = 0
	goto d
be:
	*(*int32)(unsafe.Add(a, _consts[86])) = 28
	aW = -1
	goto d
ah:
	bv = ah + 8
	gg = *(*float64)(unsafe.Add(a, uint32(bv)))
	if bu != 0 {
		goto bg
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cX = *(*int64)(unsafe.Add(a, uint32(g)))
	cY = cX
	bL = base.F64_add(base.F64_mul(base.F64_convert_i32_s(fJ*1000), float64(1e-09)), base.F64_convert_i64_s(cX))
bh:
	if base.F64_lt(ar, bL) != 0 {
		goto bi
	}
	c4 = float64(0)
bj:
	*(*float64)(unsafe.Add(a, uint32(bv))) = base.F64_add(gg, c4)
	cK = ah + 24
	ga = *(*int64)(unsafe.Add(a, uint32(cK)))
	gb = *(*int64)(unsafe.Add(a, uint32(d+656)))
	aX = cK
	cL = bv
	bG = cY
	bH = gb
	a1 = ga
	goto ai
bg:
	cY = o
	bL = float64(0)
	goto bh
bi:
	c4 = base.F64_sub(bL, ar)
	goto bj
aj:
	m.StepsLeft = e - 1
	gc = Fn8047(m)
	a = m.M
	e = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		F = aX
		G = bu
		H = cL
		I = ap
		J = af
		K = z
		L = q
		N = r
		O = s
		P = t
		Q = u
		R = v
		S = w
		T = aq
		U = A
		V = B
		W = C
		X = D
		aa = bG
		ab = bH
		ac = a1
		ae = ar
		Y = 6
		goto a
	}
	bI = gc
	goto ak
al:
	cZ = bI - bH
	if uint64(bI) < uint64(cZ) {
		goto bk
	}
	c0 = cZ
bl:
	c1 = a1 + c0
	if uint64(c1) < uint64(a1) {
		goto bm
	}
	c2 = c1
bn:
	*(*int64)(unsafe.Add(a, uint32(aX))) = c2
	goto am
bk:
	c0 = 0
	goto bl
bm:
	c2 = -1
	goto bn
ao:
	fO = *(*int32)(unsafe.Add(a, uint32(d+552)))
	if fO == 0 {
		aY = bw
		goto f
	}
	bx = d + 564
	fP = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = fP | 16384
	cM = bx
	goto ap
aq:
	cN = aY
	goto ar
at:
	m.G0 = g + 32
	m.StepsLeft = e
	return cO
}
func Fn4966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, eR, eS, eT, eU, eV, E, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, cP, a0, w, c, d, e, cQ, y, F, z, e6, e7, e8, e9, fa int32
	var fb, fc, f, fd, fe, cR, ff, fg, bZ, cS, cT, a1, g, fh, fi, fj int32
	var b0, cU, cV, a2, fk, cW, T, a3, fl, fm, a4, Q, cX, cY, fn, cZ int32
	var fo, fp, al, fq, c0, c1, c2, a5, c3, fr, c4, c5, fs, a6, b1, R int32
	var ft, a7, fu, fv, fw, fx, fy, b2, fz, fA, fB, K, am, c6, fC, fD int32
	var fE, fF, fG, fH, fI, b3, fJ, U, fK, fL, c7, c8, c9, a8, a9, fM int32
	var b4, da, fN, db, fO, fP, fQ, dc, fR, dd, fS, fT, ba, bb, fU, de int32
	var fV, fW, df, dg, dh, fX, fY, fZ, f0, f1, f2, b5, f3, f4, f5, di int32
	var dj, f6, S, f7, f8, f9, b6, ga, gb, gc, dk, an, V, b7, h, gd int32
	var ge, dl, gf, b8, gg, W, dm, gh, dn, gi, ao, gj, do, gk, gl, dp int32
	var gm, dq, ap, L, i, j, gn, dr, gp, X, ds, gq, dt, gr, b9, ca int32
	var gs, bc, cb, gt, gu, gv, bd, cc, gw, du, gx, gy, gz, gA, gB, gC int32
	var gD, N, gE, gF, gG, gH, gI, gJ, gK, dv, gL, dw, gM, gN, gO, dx int32
	var gP, gQ, dy, dz, gR, gS, gT, gU, gV, gW, dA, gX, gY, gZ, g0, g1 int32
	var dB, g2, B, g3, g4, g5, be, g6, Y, g7, g8, g9, ha, hb, aq, hc int32
	var hd, he, hf, hg, H, cd, ce, ar, dC, hh, hi, hj, hk, hl, hm, hn int32
	var cf, ho, Z, hp, hq, dD, dE, dF, bf, bg, hr, cg, dG, hs, dH, ht int32
	var hu, hv, dI, hw, dJ, dK, dL, bh, bi, hx, dM, hy, hz, dN, dO, dP int32
	var hA, hB, hC, hD, hE, hF, as, hG, hH, hI, dQ, hJ, C, hK, hL, bj int32
	var dR, hM, bk, hN, hO, hP, hQ, hR, ch, hS, hT, hU, D, at, dS, hV int32
	var hW, hX, hY, hZ, h0, h1, bl, h2, aa, h3, h4, dT, dU, au, av, dV int32
	var h5, ci, dW, h6, dX, h7, h8, h9, dY, ia, dZ, ib, bm, ic, d0, id int32
	var ie, aw, bn, bo, ig, ih, ii, cj, ck, cl, cm, ij, ik, il, im, in int32
	var io, cn, ip, iq, ir, is, it, iu, bp, d1, iv, bq, iw, ix, iy, iz int32
	var iA, co, iB, iC, iD, O, ax, d2, iE, iF, iG, iH, iI, iJ, iK, cp int32
	var iL, ab, iM, iN, d3, d4, d5, br, bs, iO, cq, d6, iP, d7, iQ, iR int32
	var iS, d8, iT, d9, iU, ea, iV, iW, bt, bu, iX, eb, iY, iZ, ec, ed int32
	var ee, i0, i1, i2, i3, i4, i5, cr, i6, i7, i8, i9, ja, jb, ay, ef int32
	var jc, jd, je, eg, jf, jg, jh, ji, jj, I, jk, jl, jm, jn, jo, jp int32
	var jq, jr, js, x, eh, ei, cs, bv, ac, ad, ct, cu, jt, ju, jv, jw int32
	var jx, jy, jz, az, jA, ej, cv, cw, aA, jB, ek, ae, jC, jD, jE, jF int32
	var jG, aB, jH, jI, jJ, jK, jL, cx, cy, aC, el, em, jM, jN, jO, jP int32
	var jQ, jR, jS, cz, jT, jU, cA, en, jV, cB, eo, bw, jW, jX, bx, jY int32
	var ep, eq, jZ, j0, cC, j1, j2, j3, j4, cD, j5, j6, er, j7, es, j8 int32
	var et, eu, ev, j9, ka, kb, kc, kd, ke, aD, kf, kg, kh, ew, ki, af int32
	var kj, ag, kk, kl, ex, ey, cE, aE, aF, km, by, cF, cG, kn, ez, ko int32
	var kp, eA, kq, eB, kr, bz, ks, bA, bB, kt, ku, kv, cH, kw, aG, bC int32
	var bD, bE, kx, ky, kz, bF, bG, bH, bI, bJ, bK, kA, kB, kC, kD, kE int32
	var kF, J, kG, kH, kI, eC, kJ, aH, kK, kL, kM, cI, kN, cJ, aI, bL int32
	var kO, bM, kP, kQ, aJ, kR, kS, kT, cK, kU, cL, cM, kV, kW, kX, eD int32
	var cN, aK, ah, aL, aM, aN, aO, P, aP, ai, aQ, kY, bN, kZ, k0, k1 int32
	var eE, k2, k3, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, k4, eF int32
	var aj, aR, aS, aT, aU, aV, aW, ak, aX, aY, aZ, k5, eG, eH, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, k6, k7, cO, k8, k9, la, k, l, n int32
	var o, p, q, r, s, t, u, v, lb, lc, ld, le, lf, lg, G, lh int32
	var li, lj int32
	A = 0
	eR = m.G1
	if eR == 2 {
		goto C
	}
	cP = l0
	a0 = l1
	w = l2
	c = l3
	d = l4
	e = l5
	cQ = A
	y = A
	F = A
	z = A
D:
	e6 = m.G1
	if e6 == 2 {
		goto E
	}
	f = A
F:
	fd = m.G1
	if fd == 0 {
		goto G
	}
	a1 = cP
	g = cQ
H:
	fh = m.G1
	if fh == 0 {
		goto I
	}
	a2 = a1
J:
	fk = m.G1
	if fk|a2 == 0 {
		goto K
	}
	fn = m.G1
	cZ = 0
	if base.B2i32(fn == cZ)|base.B2i32(f == cZ) != 0 {
		goto L
	}
	al = a0
M:
	fq = m.G1
	if fq == 0 {
		goto N
	}
	c1 = a2
O:
	c2 = c1
	a5 = al
	c3 = w
P:
	fr = m.G1
	if fr == 0 {
		goto Q
	}
	a6 = c2
	b1 = a5
	R = c3
R:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(f == 1) != 0 {
		goto S
	}
	S = b1
T:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(f == 2) != 0 {
		goto U
	}
	b6 = F
V:
	ga = m.G1
	if ga == 0 {
		goto W
	}
	dk = a6
X:
	an = dk
	V = S
	b7 = R
	h = b6
Y:
	gd = m.G1
	if gd == 0 {
		goto Z
	}
	ap = an
	L = b7
	i = y
	j = z
aa:
	gn = m.G1
	if gn == 0 {
		goto ab
	}
	bc = ap
	cb = V
ac:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(f == 3) != 0 {
		goto ad
	}
ae:
	gv = m.G1
	if gv == 0 {
		goto af
	}
	bd = bc
	cc = cb
ag:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(f == 4) != 0 {
		goto ah
	}
	B = cc
ai:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(f == 5) != 0 {
		goto aj
	}
	be = bd
ak:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(f == 6) != 0 {
		goto al
	}
	C = L
am:
	hK = m.G1
	hL = m.G1
	if hL != 0 {
		goto an
	}
	bj = base.B2i32(c&-3 == 0)
ao:
	if bj != 0 {
		goto ap
	}
	dR = 1
aq:
	if dR != 0 {
		goto ar
	}
as:
	it = m.G1
	iu = m.G1
	if iu != 0 {
		goto at
	}
	bp = base.B2i32(d&-3 == 0)
au:
	if bp != 0 {
		goto av
	}
	d1 = 1
aw:
	if d1 != 0 {
		goto ax
	}
ay:
	ja = m.G1
	jb = m.G1
	if jb != 0 {
		goto az
	}
	ay = base.B2i32(e&-3 == 0)
aA:
	if ay != 0 {
		goto aB
	}
	ef = 1
aC:
	if ef != 0 {
		goto aD
	}
aE:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(f == 10) != 0 {
		goto aF
	}
	aH = ay
aG:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(f == 11) != 0 {
		goto aH
	}
	cI = C
aI:
	kN = m.G1
	if kN == 0 {
		cN = aH
		aK = B
		ah = cI
		aL = c
		aM = d
		aN = e
		aO = f
		P = g
		aP = i
		ai = h
		aQ = j
		goto m
	}
	cJ = aH
	aI = B
	bL = cI
aJ:
	kO = m.G1
	if kO != 0 {
		goto aK
	}
	bM = base.B2i32(cJ == 0)
aL:
	kP = m.G1
	if kP == 0 {
		goto aM
	}
	aJ = bM
aN:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(f == 12) != 0 {
		goto aO
	}
	cK = bL
aP:
	kU = m.G1
	if kU == 0 {
		cN = aJ
		aK = aI
		ah = cK
		aL = c
		aM = d
		aN = e
		aO = f
		P = g
		aP = i
		ai = h
		aQ = j
		goto m
	}
	cL = aJ
	cM = cK
aQ:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(f == 13) != 0 {
		goto aR
	}
	eD = cM
aS:
	cN = cL
	aK = aI
	ah = eD
	aL = c
	aM = d
	aN = e
	aO = f
	P = g
	aP = i
	ai = h
	aQ = j
m:
	kY = m.G1
	if kY == 0 {
		goto aT
	}
	bN = cN
aU:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(aO == 14) != 0 {
		goto aV
	}
	eE = bN
aW:
	k2 = m.G1
	if k2 == 0 {
		goto aX
	}
	bO = eE
	bP = aK
	bQ = ah
	bR = aL
	bS = aM
	bT = aN
	bU = aO
	bV = P
	bW = aP
	bX = ai
	bY = aQ
d:
	k4 = m.G1
	if k4 != 0 {
		goto aY
	}
	eF = 2
aZ:
	aj = eF
	aR = bP
	aS = bQ
	aT = bR
	aU = bS
	aV = bT
	aW = bU
	ak = bV
	aX = bW
	aY = bX
	aZ = bY
b:
	k5 = m.G1
	if k5 == 0 {
		goto a0
	}
	eG = aj
	eH = aR
	eI = aS
	eJ = aT
	eK = aU
	eL = aV
	eM = aW
	eN = ak
	eO = aX
	eP = aY
	eQ = aZ
a1:
	k6 = m.G1
	if k6 == 0 {
		goto a2
	}
	cO = eG
a3:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(eM == 15) != 0 {
		goto a4
	}
a5:
	la = m.G1
	if la == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 40
	eV = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(E)))
	eX = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(E)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	e1 = *(*int32)(unsafe.Add(a, uint32(E)+24))
	e2 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	e3 = *(*int32)(unsafe.Add(a, uint32(E)+32))
	e4 = *(*int32)(unsafe.Add(a, uint32(E)+36))
	e5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cP = eW
	a0 = e5
	w = eX
	c = eY
	d = eZ
	e = e0
	cQ = e1
	y = e2
	F = e3
	z = e4
	goto D
a:
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = v
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 4
	lg = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = u
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 40
	m.StepsLeft = b
	return 0
E:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	f = fc
	goto F
G:
	fe = m.G0
	cR = fe - 16
	m.G0 = cR
	if w == 0 {
		goto e
	}
	if w&3 != 0 {
		goto e
	}
	ff = *(*int32)(unsafe.Add(a, uint32(w)))
	if ff&31 != 12 {
		goto e
	}
	fg = *(*int32)(unsafe.Add(a, uint32(w+16)))
	bZ = fg & -2
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bZ == 18089752 {
		cT = 1
		goto a8
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bZ+52)))
	if cS != 0 {
		bZ = cS
		goto a7
	}
e:
	cT = 0
a8:
	a1 = cT
	g = cR
	goto H
I:
	if a1 != 0 {
		a6 = a1
		b1 = a0
		R = w
		goto R
	}
	if w == 0 {
		goto f
	}
	if w&3 != 0 {
		goto f
	}
	fi = *(*int32)(unsafe.Add(a, uint32(w)))
	if fi&31 != 12 {
		goto f
	}
	fj = *(*int32)(unsafe.Add(a, uint32(w+16)))
	b0 = fj & -2
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b0 == 18073280 {
		cV = 6
		goto ba
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b0+52)))
	if cU != 0 {
		b0 = cU
		goto a9
	}
f:
	cV = 0
ba:
	a2 = base.B2i32(cV == 0)
	goto J
K:
	cW = w
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(cW+20)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	fl = base.B2i32(a3 == 3)
	if a3 == 3 {
		goto bc
	}
	switch a3 - 1 {
	case 0, 1:
		bO = fl
		bP = a3
		bQ = T
		bR = c
		bS = d
		bT = e
		bU = f
		bV = g
		bW = y
		bX = F
		bY = z
		goto d
	default:
	}
	a4 = 2
	Q = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if Q == 0 {
		aj = a4
		aR = Q
		aS = T
		aT = c
		aU = d
		aV = e
		aW = f
		ak = g
		aX = y
		aY = F
		aZ = z
		goto b
	}
	if Q&3 != 0 {
		aj = a4
		aR = Q
		aS = T
		aT = c
		aU = d
		aV = e
		aW = f
		ak = g
		aX = y
		aY = F
		aZ = z
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	cY = base.B2i32(cX&127007 == 28698)
	if cX&127007 == 28698 {
		c2 = a4
		a5 = Q
		c3 = cY
		goto P
	}
	aj = a4
	aR = Q
	aS = cY
	aT = c
	aU = d
	aV = e
	aW = f
	ak = g
	aX = y
	aY = F
	aZ = z
	goto b
bc:
	fm = *(*int32)(unsafe.Add(a, uint32(T+4)))
	cW = fm
	goto bb
L:
	m.StepsLeft = b - 1
	fo = Fn6425(m, w)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		k = a2
		l = a0
		n = w
		o = c
		p = d
		q = e
		r = g
		s = y
		t = F
		u = z
		v = 0
		goto a
	}
	al = fo
	goto M
N:
	c0 = base.B2i32(al == 0)
	if al == 0 {
		bO = c0
		bP = al
		bQ = w
		bR = c
		bS = d
		bT = e
		bU = f
		bV = g
		bW = y
		bX = F
		bY = z
		goto d
	}
	c1 = c0
	goto O
Q:
	c4 = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	c5 = c4 + 40
	fs = *(*int32)(unsafe.Add(a, uint32(c5)))
	an = c4
	V = a5
	b7 = c5
	h = fs
	goto Y
S:
	a7 = 0
	fu = m.G1
	if fu == 2 {
		goto bd
	}
	K = R
	am = a7
	c6 = a7
be:
	fC = m.G1
	if fC == 2 {
		goto bf
	}
	b3 = a7
bg:
	fJ = m.G1
	if fJ != 0 {
		goto bh
	}
	U = base.B2i32(K == 0)
bi:
	fK = m.G1
	if fK == 0 {
		goto bj
	}
	c9 = a7
	a8 = am
	a9 = U
bk:
	fM = m.G1
	if fM == 0 {
		goto bl
	}
bm:
	fN = m.G1
	db = 0
	if base.B2i32(fN == db)|base.B2i32(b3 == db) != 0 {
		goto bn
	}
bo:
	fP = m.G1
	if fP == 0 {
		goto bp
	}
bq:
	fQ = m.G1
	if fQ == 0 {
		goto br
	}
	ba = a8
	bb = a9
g:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(b3 == 1) != 0 {
		goto bs
	}
bt:
	fW = m.G1
	if fW == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dj = 1
	f6 = m.G1
	if f6 == dj {
		k = a6
		l = b1
		n = R
		o = c
		p = d
		q = e
		r = g
		s = y
		t = F
		u = z
		v = dj
		goto a
	}
	S = di
	goto T
bd:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 12
	fy = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(b2)))
	fA = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	K = fz
	am = fB
	c6 = fA
	goto be
o:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = dh
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = K
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = df
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 12
	di = 0
	goto n
bf:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	b3 = fI
	goto bg
bh:
	U = c6
	goto bi
bj:
	if U != 0 {
		ba = am
		bb = U
		goto g
	}
	if K&3 != 0 {
		ba = am
		bb = U
		goto g
	}
	fL = *(*int32)(unsafe.Add(a, uint32(K)))
	if fL&31 != 12 {
		ba = am
		bb = U
		goto g
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(K+16)))
	c8 = c7 & -2
	c9 = c8
	a8 = c7
	a9 = c8
	goto bk
bl:
	b4 = c9
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b4 == 18089752 {
		goto bq
	}
	da = *(*int32)(unsafe.Add(a, uint32(b4+52)))
	if da != 0 {
		b4 = da
		goto bv
	}
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn4013(m, a9, 18089752)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		df = a8
		dg = a9
		dh = 0
		goto o
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	dc = K + 20
	if a8&1 != 0 {
		goto bw
	}
	fR = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = fR
bx:
	fS = *(*int32)(unsafe.Add(a, uint32(dd)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS+4)))
	di = fT
	goto n
bw:
	dd = dc
	goto bx
bs:
	m.StepsLeft = b - 1
	Fn4014(m, K, 16836759)
	a = m.M
	b = m.StepsLeft
	de = 1
	fV = m.G1
	if fV == de {
		df = ba
		dg = bb
		dh = de
		goto o
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	f8 = Fn9042(m, R)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		k = a6
		l = S
		n = R
		o = c
		p = d
		q = e
		r = g
		s = y
		t = F
		u = z
		v = 2
		goto a
	}
	b6 = f8
	goto V
W:
	gb = base.B2i32(S == 0)
	if S == 0 {
		bO = gb
		bP = S
		bQ = R
		bR = c
		bS = d
		bT = e
		bU = f
		bV = g
		bW = y
		bX = b6
		bY = z
		goto d
	}
	gc = *(*int32)(unsafe.Add(a, uint32(S+4)))
	dk = gc
	goto X
Z:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(an+84))))
	if ge&32 != 0 {
		eG = an
		eH = V
		eI = b7
		eJ = c
		eK = d
		eL = e
		eM = f
		eN = g
		eO = y
		eP = h
		eQ = z
		goto a1
	}
	dl = *(*int32)(unsafe.Add(a, uint32(an+80)))
	if dl != 0 {
		goto by
	}
	b8 = 2
bz:
	gg = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = *(*int32)(unsafe.Add(a, uint32(gg+28)))
	dm = *(*int32)(unsafe.Add(a, uint32(W)))
	if W == 0 {
		goto p
	}
	if W&3 != 0 {
		goto p
	}
	if dm&31 == 5 {
		ao = W
		goto bA
	}
p:
	if dm&8192 != 0 {
		goto bB
	}
	gh = *(*int32)(unsafe.Add(a, uint32(W+20)))
	dn = gh
bC:
	gi = *(*int32)(unsafe.Add(a, uint32(dn)))
	ao = gi
bA:
	gj = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	if gj == 2 {
		goto bD
	}
	dq = 0
bE:
	ap = dq
	L = b8
	i = ao
	j = base.B2i32(b8 != 2)
	goto aa
by:
	gf = *(*int32)(unsafe.Add(a, uint32(dl+4)))
	b8 = gf
	goto bz
bB:
	dn = W + 12
	goto bC
bD:
	do = ao + 16
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	if gk&32 != 0 {
		goto bF
	}
	dp = do
bG:
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(dp))))
	dq = base.B2i32(gm == 25901)
	goto bE
bF:
	gl = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = gl
	goto bG
ab:
	if j != 0 {
		bd = ap
		cc = V
		goto ag
	}
	dr = *(*int32)(unsafe.Add(a, uint32(V+4)))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(dr+84))))
	if gp&64 != 0 {
		b9 = 2
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(dr+28)))
	ds = *(*int32)(unsafe.Add(a, uint32(X)))
	if X == 0 {
		goto r
	}
	if X&3 != 0 {
		goto r
	}
	if ds&31 == 5 {
		b9 = X
		goto q
	}
r:
	if ds&8192 != 0 {
		goto bH
	}
	gq = *(*int32)(unsafe.Add(a, uint32(X+20)))
	dt = gq
bI:
	gr = *(*int32)(unsafe.Add(a, uint32(dt+4)))
	b9 = gr
q:
	ca = (base.B2i32(b9 != 2) | ap) & 1
	if ca != 0 {
		cJ = ap
		aI = ca
		bL = L
		goto aJ
	}
	gs = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = gs
	cb = ca
	goto ac
bH:
	dt = X + 12
	goto bI
ad:
	m.StepsLeft = b - 1
	Fn3987(m, bc, 16850664, 0)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		k = bc
		l = cb
		n = L
		o = c
		p = d
		q = e
		r = g
		s = i
		t = h
		u = j
		v = 3
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	du = 0
	gx = m.G1
	if gx == 2 {
		goto bJ
	}
	N = L
bK:
	gE = m.G1
	if gE == 2 {
		goto bL
	}
	dv = du
bM:
	gL = m.G1
	if gL != 0 {
		goto bN
	}
	dw = base.B2i32(N == 0)
bO:
	gM = m.G1
	if gM == 0 {
		goto bP
	}
bQ:
	gO = m.G1
	dx = 0
	if base.B2i32(gO == dx)|base.B2i32(dv == dx) != 0 {
		goto bR
	}
	dy = N
bS:
	dz = dy
bT:
	gR = m.G1
	if gR == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	g2 = m.G1
	if g2 == 1 {
		k = bd
		l = cc
		n = L
		o = c
		p = d
		q = e
		r = g
		s = i
		t = h
		u = j
		v = 4
		goto a
	}
	B = dB
	goto ai
bJ:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	N = gD
	goto bK
bV:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = 0
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	dA = 4
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + dA
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = N
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + dA
	dB = 0
	goto s
bL:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	dv = gK
	goto bM
bN:
	dw = du
	goto bO
bP:
	if dw != 0 {
		goto t
	}
	if N&3 != 0 {
		goto t
	}
	gN = *(*int32)(unsafe.Add(a, uint32(N)))
	if gN&31 == 7 {
		dz = N
		goto bT
	}
t:
	goto bQ
bR:
	m.StepsLeft = b - 1
	gP = Fn6090(m, N, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		goto bV
	}
	dy = gP
	goto bS
bU:
	dB = dz
	goto s
aj:
	m.StepsLeft = b - 1
	g4 = Fn7228(m)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		k = bd
		l = B
		n = L
		o = c
		p = d
		q = e
		r = g
		s = i
		t = h
		u = j
		v = 5
		goto a
	}
	be = g4
	goto ak
al:
	Y = 0
	g7 = m.G1
	if g7 == 2 {
		goto bW
	}
	H = be
	cd = Y
	ce = Y
	ar = Y
	dC = Y
bX:
	hh = m.G1
	if hh == 2 {
		goto bY
	}
	cf = Y
bZ:
	ho = m.G1
	if ho != 0 {
		goto b0
	}
	Z = base.B2i32(H == 0)
b1:
	hp = m.G1
	if hp == 0 {
		goto b2
	}
	dF = Y
	bf = ar
	bg = Z
b3:
	hr = m.G1
	if hr == 0 {
		goto b4
	}
b5:
	hs = m.G1
	dH = 0
	if base.B2i32(hs == dH)|base.B2i32(cf == dH) != 0 {
		goto b6
	}
b7:
	hu = m.G1
	if hu == 0 {
		goto b8
	}
b9:
	hv = m.G1
	if hv == 0 {
		goto ca
	}
	bh = bf
	bi = bg
h:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(cf == 1) != 0 {
		goto cb
	}
cc:
	hz = m.G1
	if hz == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hJ = m.G1
	if hJ == 1 {
		k = be
		l = B
		n = L
		o = c
		p = d
		q = e
		r = g
		s = i
		t = h
		u = j
		v = 6
		goto a
	}
	C = dQ
	goto am
bW:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 20
	hb = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(aq)))
	hd = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	he = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	H = hc
	cd = hd
	ce = he
	ar = hg
	dC = hf
	goto bX
v:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = dP
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(as))) = H
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = dO
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = dN
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 20
	dQ = 0
	goto u
bY:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 4
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	cf = hn
	goto bZ
b0:
	Z = dC
	goto b1
b2:
	if Z != 0 {
		bh = ar
		bi = Z
		goto h
	}
	if H&3 != 0 {
		bh = ar
		bi = Z
		goto h
	}
	hq = *(*int32)(unsafe.Add(a, uint32(H)))
	if hq&31 != 12 {
		bh = ar
		bi = Z
		goto h
	}
	dD = *(*int32)(unsafe.Add(a, uint32(H+16)))
	dE = dD & -2
	dF = dE
	bf = dD
	bg = dE
	goto b3
b4:
	cg = dF
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cg == 18079708 {
		goto b9
	}
	dG = *(*int32)(unsafe.Add(a, uint32(cg+52)))
	if dG != 0 {
		cg = dG
		goto ce
	}
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn4013(m, bg, 18079708)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		dN = bf
		dO = bg
		dP = 0
		goto v
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	dI = H + 20
	if bf&1 != 0 {
		goto cf
	}
	hw = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = hw
cg:
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK+236))) = cd
	if ce != 0 {
		goto ch
	}
	dL = 2
ci:
	*(*int32)(unsafe.Add(a, uint32(dK+260))) = dL
	dQ = H
	goto u
cf:
	dJ = dI
	goto cg
ch:
	dL = 0
	goto ci
cb:
	m.StepsLeft = b - 1
	Fn4014(m, H, 16828101)
	a = m.M
	b = m.StepsLeft
	dM = 1
	hy = m.G1
	if hy == dM {
		dN = bh
		dO = bi
		dP = dM
		goto v
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bj = be
	goto ao
ap:
	dR = hK
	goto aq
ar:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(f == 7) != 0 {
		goto cj
	}
ck:
	goto as
cj:
	bk = 0
	hN = m.G1
	if hN == 2 {
		goto cl
	}
	D = C
	at = bk
	dS = bk
cm:
	hV = m.G1
	if hV == 2 {
		goto cn
	}
	bl = bk
co:
	h2 = m.G1
	if h2 != 0 {
		goto cp
	}
	aa = base.B2i32(D == 0)
cq:
	h3 = m.G1
	if h3 == 0 {
		goto cr
	}
	au = at
	av = aa
	dV = bk
cs:
	h5 = m.G1
	if h5 == 0 {
		goto ct
	}
cu:
	h6 = m.G1
	dX = 0
	if base.B2i32(h6 == dX)|base.B2i32(bl == dX) != 0 {
		goto cv
	}
cw:
	h8 = m.G1
	if h8 == 0 {
		goto cx
	}
cy:
	h9 = m.G1
	if h9 == 0 {
		goto cz
	}
	bm = D
cA:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(bl == 1) != 0 {
		goto cB
	}
cC:
	ie = m.G1
	if ie == 0 {
		goto w
	}
	aw = bm
	bn = au
	bo = av
i:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(bl == 2) != 0 {
		goto cD
	}
cE:
	ii = m.G1
	if ii == 0 {
		goto cF
	}
w:
	is = m.G1
	if is == 1 {
		k = bj
		l = B
		n = C
		o = c
		p = d
		q = e
		r = g
		s = i
		t = h
		u = j
		v = 7
		goto a
	}
	goto ck
cl:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 12
	hR = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(ch)))
	hT = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	D = hS
	at = hU
	dS = hT
	goto cm
j:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = cm
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cj
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = ck
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 12
	goto w
cn:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	bl = h1
	goto co
cp:
	aa = dS
	goto cq
cr:
	if aa != 0 {
		aw = D
		bn = at
		bo = aa
		goto i
	}
	if D&3 != 0 {
		aw = D
		bn = at
		bo = aa
		goto i
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if h4&31 != 12 {
		aw = D
		bn = at
		bo = aa
		goto i
	}
	dT = *(*int32)(unsafe.Add(a, uint32(D+16)))
	dU = dT & -2
	au = dT
	av = dU
	dV = dU
	goto cs
ct:
	ci = dV
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ci == 18079708 {
		goto cy
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ci+52)))
	if dW != 0 {
		ci = dW
		goto cG
	}
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn4013(m, av, 18079708)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		cj = D
		ck = au
		cl = av
		cm = 0
		goto j
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	dY = D + 20
	if au&1 != 0 {
		goto cH
	}
	ia = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = ia
cI:
	ib = *(*int32)(unsafe.Add(a, uint32(dZ)))
	bm = ib
	goto cA
cH:
	dZ = dY
	goto cI
cB:
	m.StepsLeft = b - 1
	Fn6355(m, bm)
	a = m.M
	b = m.StepsLeft
	d0 = 1
	id = m.G1
	if id == d0 {
		cj = bm
		ck = au
		cl = av
		cm = d0
		goto j
	}
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn4014(m, aw, 16828101)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		cj = aw
		ck = bn
		cl = bo
		cm = 2
		goto j
	}
	goto cE
cF:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	bp = bj
	goto au
av:
	d1 = it
	goto aw
ax:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(f == 8) != 0 {
		goto cJ
	}
cK:
	goto ay
cJ:
	bq = 0
	iw = m.G1
	if iw == 2 {
		goto cL
	}
	O = C
	ax = bq
	d2 = bq
cM:
	iE = m.G1
	if iE == 2 {
		goto cN
	}
	cp = bq
cO:
	iL = m.G1
	if iL != 0 {
		goto cP
	}
	ab = base.B2i32(O == 0)
cQ:
	iM = m.G1
	if iM == 0 {
		goto cR
	}
	d5 = bq
	br = ax
	bs = ab
cS:
	iO = m.G1
	if iO == 0 {
		goto cT
	}
cU:
	iP = m.G1
	d7 = 0
	if base.B2i32(iP == d7)|base.B2i32(cp == d7) != 0 {
		goto cV
	}
cW:
	iR = m.G1
	if iR == 0 {
		goto cX
	}
cY:
	iS = m.G1
	if iS == 0 {
		goto cZ
	}
	bt = br
	bu = bs
k:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(cp == 1) != 0 {
		goto c0
	}
c1:
	iZ = m.G1
	if iZ == 0 {
		goto c2
	}
x:
	i9 = m.G1
	if i9 == 1 {
		k = bp
		l = B
		n = C
		o = c
		p = d
		q = e
		r = g
		s = i
		t = h
		u = j
		v = 8
		goto a
	}
	goto cK
cL:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 12
	iA = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(iA)))
	iB = *(*int32)(unsafe.Add(a, uint32(co)))
	iC = *(*int32)(unsafe.Add(a, uint32(co)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(co)+8))
	O = iB
	ax = iD
	d2 = iC
	goto cM
y:
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = ee
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 4
	i5 = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = O
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = ec
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 12
	goto x
cN:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 4
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	cp = iK
	goto cO
cP:
	ab = d2
	goto cQ
cR:
	if ab != 0 {
		bt = ax
		bu = ab
		goto k
	}
	if O&3 != 0 {
		bt = ax
		bu = ab
		goto k
	}
	iN = *(*int32)(unsafe.Add(a, uint32(O)))
	if iN&31 != 12 {
		bt = ax
		bu = ab
		goto k
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(O+16)))
	d4 = d3 & -2
	d5 = d4
	br = d3
	bs = d4
	goto cS
cT:
	cq = d5
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cq == 18079708 {
		goto cY
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(cq+52)))
	if d6 != 0 {
		cq = d6
		goto c3
	}
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn4013(m, bs, 18079708)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		ec = br
		ed = bs
		ee = 0
		goto y
	}
	goto cW
cX:
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	d8 = O + 20
	if br&1 != 0 {
		goto c4
	}
	iT = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = iT
c5:
	iU = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = iU + 256
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	iW = iV | 16
	*(*uint8)(unsafe.Add(a, uint32(ea))) = uint8(iW)
	goto x
c4:
	d9 = d8
	goto c5
c0:
	m.StepsLeft = b - 1
	Fn4014(m, O, 16828101)
	a = m.M
	b = m.StepsLeft
	eb = 1
	iY = m.G1
	if iY == eb {
		ec = bt
		ed = bu
		ee = eb
		goto y
	}
	goto c1
c2:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	ay = bp
	goto aA
aB:
	ef = ja
	goto aC
aD:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(f == 9) != 0 {
		goto c6
	}
c7:
	goto aE
c6:
	m.StepsLeft = b - 1
	Fn7233(m, C)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		k = ay
		l = B
		n = C
		o = c
		p = d
		q = e
		r = g
		s = i
		t = h
		u = j
		v = 9
		goto a
	}
	goto c7
aF:
	eg = 2
	jf = m.G1
	if jf == eg {
		goto c8
	}
	x = C
	eh = A
	ei = A
	cs = A
	bv = B
	ac = A
	ad = A
	ct = 1
	cu = eg
c9:
	jt = m.G1
	if jt == 2 {
		goto da
	}
	az = A
db:
	jA = m.G1
	if jA == 0 {
		goto dc
	}
	cw = eh
	aA = ei
dd:
	jB = m.G1
	ek = 0
	if base.B2i32(jB == ek)|base.B2i32(az == ek) != 0 {
		goto de
	}
	af = cs
df:
	kj = m.G1
	if kj != 0 {
		goto dg
	}
	ag = base.B2i32(x == 0)
dh:
	kk = m.G1
	if kk == 0 {
		goto di
	}
	cE = ag
	aE = ac
	aF = ad
dj:
	km = m.G1
	if km == 0 {
		goto dk
	}
	cG = cE
dl:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(az == 1) != 0 {
		goto dm
	}
dn:
	kp = m.G1
	if kp == 0 {
		goto do
	}
	eA = cG
dp:
	kq = m.G1
	if kq == 0 {
		goto dq
	}
	bA = x
	bB = eA
dr:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(az == 2) != 0 {
		goto ds
	}
	cH = bA
dt:
	kw = m.G1
	if kw == 0 {
		goto du
	}
	aG = cH
	bC = bB
	bD = aE
	bE = aF
l:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(az == 3) != 0 {
		goto dv
	}
dw:
	kz = m.G1
	if kz == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	kJ = m.G1
	if kJ == 1 {
		k = ay
		l = B
		n = C
		o = c
		p = d
		q = e
		r = g
		s = i
		t = h
		u = j
		v = 10
		goto a
	}
	aH = eC
	goto aG
c8:
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji - 36
	jj = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(jj)))
	jk = *(*int32)(unsafe.Add(a, uint32(I)))
	jl = *(*int32)(unsafe.Add(a, uint32(I)+12))
	jm = *(*int32)(unsafe.Add(a, uint32(I)+16))
	jn = *(*int32)(unsafe.Add(a, uint32(I)+20))
	jo = *(*int32)(unsafe.Add(a, uint32(I)+28))
	jp = *(*int32)(unsafe.Add(a, uint32(I)+32))
	jq = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jr = *(*int32)(unsafe.Add(a, uint32(I)+8))
	js = *(*int32)(unsafe.Add(a, uint32(I)+24))
	x = jk
	eh = jm
	ei = jn
	cs = js
	bv = jr
	ac = jo
	ad = jp
	ct = jl
	cu = jq
	goto c9
c:
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = bK
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 4
	kF = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bF
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = bH
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = bI
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = bJ
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 36
	eC = 0
	goto z
da:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	az = jz
	goto db
dc:
	ej = m.G0
	cv = ej - 16
	m.G0 = cv
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = x
	cw = ej
	aA = cv
	goto dd
de:
	ae = 0
	jC = m.G1
	if jC == 2 {
		goto dy
	}
	cx = ae
	cy = ae
	aC = 18079772
	el = ae
	em = ae
dz:
	jM = m.G1
	if jM == 2 {
		goto dA
	}
	cz = ae
dB:
	jT = m.G1
	if jT == 0 {
		goto dC
	}
	cB = el
	eo = ae
	bw = em
dD:
	jW = m.G1
	if jW == 0 {
		goto dE
	}
	bx = cx
dF:
	jY = m.G1
	ep = 0
	if base.B2i32(jY == ep)|base.B2i32(cz == ep) != 0 {
		goto dG
	}
dH:
	j0 = m.G1
	if j0 == 0 {
		goto dI
	}
	cC = bx
dJ:
	j1 = m.G1
	if j1 == 0 {
		goto dK
	}
	cD = bw
dL:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(cz == 1) != 0 {
		goto dM
	}
	es = aC
dN:
	j8 = m.G1
	if j8 == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ki = m.G1
	if ki == 1 {
		bF = x
		bG = cw
		bH = cs
		bI = ac
		bJ = ad
		bK = 0
		goto c
	}
	af = ew
	goto df
dy:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 20
	jG = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(jG)))
	jH = *(*int32)(unsafe.Add(a, uint32(aB)))
	jI = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	jL = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	cx = jH
	cy = jI
	aC = jJ
	el = jL
	em = jK
	goto dz
B:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = ev
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 4
	ke = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = et
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = eu
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = cB
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 20
	ew = 0
	goto A
dA:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 4
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	cz = jS
	goto dB
dC:
	jU = m.G0
	cA = jU - 16
	m.G0 = cA
	en = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = en
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(aC+60))))
	cB = cA
	eo = base.B2i32(jV&2 == 0)
	bw = en
	goto dD
dE:
	if eo != 0 {
		cC = cx
		goto dJ
	}
	jX = *(*int32)(unsafe.Add(a, _consts[34]))
	bx = jX
	goto dF
dG:
	eq = 0
	m.StepsLeft = b - 1
	Fn3987(m, bx, 16909822, eq)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		et = bx
		eu = bw
		ev = eq
		goto B
	}
	goto dH
dI:
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	j2 = *(*int32)(unsafe.Add(a, uint32(bw+28)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2+12)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3+328)))
	cD = j4
	goto dL
dM:
	m.StepsLeft = b - 1
	j6 = Fn4465(m, cD, cC, 0, cy, aC, 24)
	a = m.M
	b = m.StepsLeft
	er = 1
	j7 = m.G1
	if j7 == er {
		et = cC
		eu = cD
		ev = er
		goto B
	}
	es = j6
	goto dN
dO:
	m.G0 = cB + 16
	ew = es
	goto A
dg:
	ag = cw
	goto dh
di:
	if ag != 0 {
		aG = x
		bC = ag
		bD = ac
		bE = ad
		goto l
	}
	if x&3 != 0 {
		aG = x
		bC = ag
		bD = ac
		bE = ad
		goto l
	}
	kl = *(*int32)(unsafe.Add(a, uint32(x)))
	if kl&31 != 12 {
		aG = x
		bC = ag
		bD = ac
		bE = ad
		goto l
	}
	ex = *(*int32)(unsafe.Add(a, uint32(x+16)))
	ey = ex & -2
	cE = ey
	aE = ex
	aF = ey
	goto dj
dk:
	by = cE
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if by == 18079708 {
		eA = by
		goto dp
	}
	cF = *(*int32)(unsafe.Add(a, uint32(by+52)))
	if cF != 0 {
		by = cF
		goto dP
	}
	cG = cF
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn4013(m, aF, 18079708)
	a = m.M
	b = m.StepsLeft
	ez = 1
	ko = m.G1
	if ko == ez {
		bF = x
		bG = cG
		bH = af
		bI = aE
		bJ = aF
		bK = ez
		goto c
	}
	goto dn
do:
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	eB = x + 20
	if aE&1 == 0 {
		goto dQ
	}
	bz = eB
dR:
	*(*int32)(unsafe.Add(a, uint32(bz+8))) = bv
	*(*int32)(unsafe.Add(a, uint32(bz+4))) = 2
	ks = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = ks
	bB = af + 20
	goto dr
dQ:
	kr = *(*int32)(unsafe.Add(a, uint32(eB)))
	bz = kr
	goto dR
ds:
	m.StepsLeft = b - 1
	ku = Fn7236(m, bA, 4019, cu, bv, ct)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		bF = bA
		bG = bB
		bH = af
		bI = aE
		bJ = aF
		bK = 2
		goto c
	}
	cH = ku
	goto dt
du:
	*(*int32)(unsafe.Add(a, uint32(bB))) = cH
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = aA + 12
	m.G0 = aA + 16
	eC = af
	goto z
dv:
	m.StepsLeft = b - 1
	Fn4014(m, aG, 16828101)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		bF = aG
		bG = bC
		bH = af
		bI = bD
		bJ = bE
		bK = 3
		goto c
	}
	goto dw
dx:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	kL = Fn4959(m, aH)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		k = aH
		l = B
		n = C
		o = c
		p = d
		q = e
		r = g
		s = i
		t = h
		u = j
		v = 11
		goto a
	}
	cI = kL
	goto aI
aK:
	bM = cJ
	goto aL
aM:
	if bM != 0 {
		cL = bM
		cM = bL
		goto aQ
	}
	kQ = *(*int32)(unsafe.Add(a, _consts[91]))
	aJ = kQ
	goto aN
aO:
	m.StepsLeft = b - 1
	kS = Fn4963(m, aJ, c, d, e)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		k = aJ
		l = aI
		n = bL
		o = c
		p = d
		q = e
		r = g
		s = i
		t = h
		u = j
		v = 12
		goto a
	}
	cK = kS
	goto aP
aR:
	m.StepsLeft = b - 1
	kW = Fn4965(m, i, c, d, e)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		k = cL
		l = aI
		n = cM
		o = c
		p = d
		q = e
		r = g
		s = i
		t = h
		u = j
		v = 13
		goto a
	}
	eD = kW
	goto aS
aT:
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 8589934594
	bN = P + 8
	goto aU
aV:
	m.StepsLeft = b - 1
	k0 = Fn4960(m, ah, 2, ai, bN)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		k = bN
		l = aK
		n = ah
		o = aL
		p = aM
		q = aN
		r = P
		s = aP
		t = ai
		u = aQ
		v = 14
		goto a
	}
	eE = k0
	goto aW
aX:
	k3 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aj = k3
	aR = aK
	aS = ah
	aT = aL
	aU = aM
	aV = aN
	aW = aO
	ak = P
	aX = aP
	aY = ai
	aZ = aQ
	goto b
aY:
	eF = bO
	goto aZ
a0:
	m.G0 = ak + 16
	m.StepsLeft = b
	return aj
a2:
	k7 = *(*int32)(unsafe.Add(a, _consts[92]))
	cO = k7
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn3987(m, cO, 16847109, 0)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		k = cO
		l = eH
		n = eI
		o = eJ
		p = eK
		q = eL
		r = eN
		s = eO
		t = eP
		u = eQ
		v = 15
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, dI, dJ, dK, dL, dM, x, dN, dO, dP, dQ, dR, dS, dT, U, ao int32
	var f, g, b5, ap, t, dU, dV, dW, dX, dY, dZ, d0, e, d1, d2, aq int32
	var c, d3, b6, b7, d4, d5, d6, d7, d8, d9, ea, w, eb, ec, ed, ee int32
	var ef, eg, eh, b8, ei, b9, ej, ek, el, ca, em, en, cb, cc, eo, ep int32
	var eq, er, es, et, cd, eu, ev, ew, ex, ey, ce, ez, u, eA, ar, eB int32
	var a7, eC, eD, cf, cg, as, at, au, eE, V, eF, eG, eH, eI, eJ, H int32
	var eK, eL, eM, eN, eO, eP, W, a8, a9, ba, bb, bc, eQ, eR, eS, eT int32
	var eU, eV, eW, av, eX, ch, ci, eY, eZ, y, e0, cj, e1, e2, ck, aw int32
	var e3, cl, e4, e5, e6, e7, bd, e8, e9, fa, fb, be, bf, bg, bh, fc int32
	var fd, fe, ff, fg, fh, I, fi, fj, fk, cm, cn, fl, bi, fm, co, fn int32
	var cp, bj, X, fo, ax, fp, bk, fq, fr, fs, ft, fu, cq, fv, fw, ay int32
	var cr, fx, fy, fz, fA, fB, fC, fD, cs, fE, ct, z, cu, fF, fG, fH int32
	var cv, fI, fJ, bl, fK, cw, fL, fM, fN, fO, fP, fQ, fR, cx, fS, fT int32
	var fU, cy, fV, cz, fW, bm, fX, cA, cB, fY, fZ, az, cC, f0, cD, aA int32
	var bn, f1, cE, aB, f2, f3, f4, f5, f6, J, f7, f8, f9, ga, gb, gc int32
	var Y, bo, bp, bq, br, bs, gd, ge, gf, gg, gh, gi, gj, aC, gk, cF int32
	var cG, gl, gm, A, gn, cH, gp, gq, cI, aD, gr, cJ, gs, gt, gu, gv int32
	var bt, gw, gx, gy, gz, bu, bv, bw, bx, gA, gB, gC, gD, gE, gF, K int32
	var gG, gH, gI, cK, gJ, cL, d, cM, cN, gK, cO, aE, aF, gL, L, gM int32
	var cP, gN, gO, gP, gQ, gR, gS, by, gT, gU, gV, bz, N, cQ, gW, gX int32
	var gY, gZ, g0, g1, g2, cR, g3, g4, cS, cT, g5, cU, cV, B, g6, bA int32
	var g7, cW, g8, g9, ha, hb, cX, cY, hc, hd, he, hf, hg, hh, hi, bB int32
	var hj, hk, hl, cZ, hm, c0, aG, hn, c1, bC, ho, c2, hp, hq, hr, hs int32
	var ht, O, hu, hv, hw, hx, hy, hz, aH, c3, h, Z, c4, aa, hA, hB int32
	var hC, hD, hE, hF, hG, ab, hH, hI, bD, P, s, hJ, hK, c5, c6, bE int32
	var Q, aI, hL, aJ, bF, bG, hM, c7, hN, hO, c8, hP, c9, hQ, da, aK int32
	var R, ac, hR, db, hS, S, hT, hU, hV, hW, hX, ad, hY, hZ, h0, h1 int32
	var h2, dc, dd, de, bH, aL, h3, h4, h5, h6, h7, h8, h9, aM, ia, ib int32
	var df, ic, id, ae, aN, aO, ie, dg, ig, dh, ih, ii, bI, ij, aP, ik int32
	var di, aQ, il, im, dj, in, af, io, dk, dl, bJ, bK, ip, iq, ir, dm int32
	var is, dn, it, bL, bM, bN, bO, iu, iv, iw, ix, iy, iz, ag, iA, iB int32
	var iC, do, dp, iD, aR, iE, dq, aS, iF, iG, iH, iI, iJ, iK, dr, bP int32
	var iL, aT, ah, aU, aV, iM, iN, iO, aW, aX, aY, aZ, a0, iP, iQ, iR int32
	var iS, iT, iU, T, iV, iW, iX, iY, ai, bQ, bR, iZ, aj, ak, C, D int32
	var i0, i1, i2, al, v, am, bS, i3, bT, a1, ds, i4, a2, bU, i5, i6 int32
	var i7, a3, bV, i8, dt, du, i9, dv, dw, dx, dy, E, an, F, ja, jb int32
	var a4, a5, jc, jd, je, bW, jf, dz, bX, bY, bZ, b0, b1, b2, b3, jg int32
	var jh, a6, ji, jj, jk, dA, dB, dC, dD, dE, dF, dG, dH, jl, jm, b4 int32
	var jn, jo, jp, i, j, k, l, n, o, p, q, jq, jr, js, jt, ju int32
	var jv, G, jw, jx, jy int32
	_, _ = g8, iG
	r = 0
	dI = m.G1
	if dI == 2 {
		goto v
	}
	U = l0
	ao = l1
	f = l2
	g = l3
	b5 = r
	ap = r
	t = r
w:
	dU = m.G1
	if dU == 2 {
		goto x
	}
	e = r
y:
	d1 = m.G1
	if d1 == 0 {
		goto z
	}
	c = b5
A:
	d3 = m.G1
	b6 = 0
	if base.B2i32(d3 == b6)|base.B2i32(e == b6) != 0 {
		goto B
	}
	u = U
C:
	eA = m.G1
	if eA == 0 {
		goto D
	}
	ar = ao
E:
	eB = m.G1
	if eB == 0 {
		goto F
	}
	as = u
	at = ar
	au = ap
G:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(e == 1) != 0 {
		goto H
	}
	bi = as
I:
	fm = m.G1
	if fm == 0 {
		goto J
	}
	cp = bi
	bj = at
	X = au
K:
	fo = m.G1
	if fo != 0 {
		goto L
	}
	ax = c + 44
M:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
	cz = ax
O:
	fW = m.G1
	if fW == 0 {
		goto P
	}
	aA = cz
	bn = bj
Q:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 3) != 0 {
		goto R
	}
	cL = aA
S:
	d = cL
	cM = bn
	cN = X
T:
	gK = m.G1
	if gK == 0 {
		goto U
	}
	aE = cM
	aF = cN
V:
	gL = m.G1
	if gL == 0 {
		goto W
	}
	L = aF
X:
	gM = m.G1
	if L != 0 {
		goto Y
	}
	cP = 1
Z:
	if cP != 0 {
		goto aa
	}
	aG = aE
ab:
	hn = m.G1
	if hn == 0 {
		goto ac
	}
	bC = g
ad:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(e == 5) != 0 {
		goto ae
	}
af:
	ai = aG
	bQ = bC
	bR = L
h:
	iZ = m.G1
	if iZ == 0 {
		goto ag
	}
	aj = f
	ak = bQ
	C = bR
	D = t
ah:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(e == 6) != 0 {
		goto ai
	}
aj:
	i2 = m.G1
	if i2 == 0 {
		goto ak
	}
	v = ai
	am = aj
	bS = ak
al:
	i3 = m.G1
	if i3 == 0 {
		goto am
	}
	a2 = d
	bU = bS
an:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(e == 7) != 0 {
		goto ao
	}
ap:
	i7 = m.G1
	if i7 == 0 {
		goto aq
	}
	a3 = a2
	bV = bU
i:
	i8 = m.G1
	if i8 == 0 {
		goto ar
	}
	dt = a3
	du = bV
as:
	i9 = m.G1
	if i9 == 0 {
		goto at
	}
	dx = v
	dy = du
au:
	E = dt
	an = dx
	F = dy
b:
	ja = m.G1
	if ja == 0 {
		goto av
	}
	a4 = an
	a5 = am
aw:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(e == 8) != 0 {
		goto ax
	}
	bW = E
ay:
	jf = m.G1
	if jf == 0 {
		goto az
	}
	dz = bW
	bX = a4
	bY = a5
	bZ = F
	b0 = c
	b1 = e
	b2 = C
	b3 = D
aA:
	jg = m.G1
	if jg == 0 {
		goto aB
	}
	a6 = dz
aC:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(b1 == 9) != 0 {
		goto aD
	}
aE:
	jk = m.G1
	if jk == 0 {
		goto aF
	}
	dA = a6
	dB = bX
	dC = bY
	dD = bZ
	dE = b0
	dF = b1
	dG = b2
	dH = b3
aG:
	jl = m.G1
	if jl == 0 {
		goto aH
	}
	b4 = dA
aI:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(dF == 10) != 0 {
		goto aJ
	}
aK:
	jp = m.G1
	if jp == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 28
	dM = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(x)))
	dO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	U = dN
	ao = dT
	f = dO
	g = dP
	b5 = dQ
	ap = dR
	t = dS
	goto w
a:
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = q
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 4
	jv = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = p
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 28
	m.StepsLeft = b
	return 0
x:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	e = d0
	goto y
z:
	d2 = m.G0
	aq = d2 - 48
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+44)) = U
	c = aq
	goto A
B:
	b7 = 0
	d4 = m.G1
	if d4 == 2 {
		goto aM
	}
	w = U
aN:
	eb = m.G1
	if eb == 2 {
		goto aO
	}
	b8 = b7
aP:
	ei = m.G1
	if ei != 0 {
		goto aQ
	}
	b9 = base.B2i32(w == 0)
aR:
	ej = m.G1
	if ej == 0 {
		goto aS
	}
aT:
	el = m.G1
	ca = 0
	if base.B2i32(el == ca)|base.B2i32(b8 == ca) != 0 {
		goto aU
	}
	cb = w
aV:
	cc = cb
aW:
	eo = m.G1
	if eo == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ez = m.G1
	if ez == 1 {
		i = U
		j = ao
		k = f
		l = g
		n = c
		o = ap
		p = t
		q = 0
		goto a
	}
	u = ce
	goto C
aM:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	w = ea
	goto aN
aY:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	cd = 4
	*(*int32)(unsafe.Add(a, uint32(er))) = et + cd
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = w
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + cd
	ce = 0
	goto j
aO:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	b8 = eh
	goto aP
aQ:
	b9 = b7
	goto aR
aS:
	if b9 != 0 {
		goto k
	}
	if w&3 != 0 {
		goto k
	}
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	if ek&31 == 7 {
		cc = w
		goto aW
	}
k:
	goto aT
aU:
	m.StepsLeft = b - 1
	em = Fn6090(m, w, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto aY
	}
	cb = em
	goto aV
aX:
	ce = cc
	goto j
D:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u
	ar = base.B2i32(u == 2)
	goto E
F:
	if ar != 0 {
		cp = u
		bj = ar
		X = ap
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a7&8192 != 0 {
		goto aZ
	}
	eC = *(*int32)(unsafe.Add(a, uint32(u+20)))
	eD = *(*int32)(unsafe.Add(a, uint32(u+12)))
	cf = eC
	cg = eD
a0:
	as = cg
	at = cf
	au = a7
	goto G
aZ:
	cf = u + 12
	cg = int32(uint32(a7)>>15) & 127
	goto a0
H:
	V = 0
	eF = m.G1
	if eF == 2 {
		goto a1
	}
	W = as
	a8 = at
	a9 = V
	ba = V
	bb = V
	bc = V
a2:
	eQ = m.G1
	if eQ == 2 {
		goto a3
	}
	av = V
a4:
	eX = m.G1
	ch = 0
	if base.B2i32(eX == ch)|base.B2i32(av == ch) != 0 {
		goto a5
	}
	y = bb
a6:
	e0 = m.G1
	if e0 == 0 {
		goto a7
	}
	aw = ba
a8:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(av == 1) != 0 {
		goto a9
	}
ba:
	e5 = m.G1
	if e5 == 0 {
		goto bb
	}
	bd = W
bc:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(av == 2) != 0 {
		goto bd
	}
be:
	fa = m.G1
	if fa == 0 {
		goto bf
	}
l:
	fb = m.G1
	if fb == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cn = 1
	fl = m.G1
	if fl == cn {
		i = as
		j = at
		k = f
		l = g
		n = c
		o = au
		p = t
		q = cn
		goto a
	}
	bi = cm
	goto I
a1:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 24
	eJ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(H)))
	eL = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(H)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(H)+20))
	eP = *(*int32)(unsafe.Add(a, uint32(H)+4))
	W = eK
	a8 = eP
	a9 = eL
	ba = eN
	bb = eO
	bc = eM
	goto a2
d:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = bh
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bg
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 24
	cm = 0
	goto m
a3:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	av = eW
	goto a4
a5:
	ci = 0
	m.StepsLeft = b - 1
	eY = Fn4467(m, ci, 96, 18073676)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		be = W
		bf = ba
		bg = bb
		bh = ci
		goto d
	}
	y = eY
	goto a6
a7:
	cj = y + 20
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if e1&1 != 0 {
		goto bh
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = e2
bi:
	aw = ck
	goto a8
bh:
	ck = cj
	goto bi
a9:
	m.StepsLeft = b - 1
	Fn6539(m, W, a8, a9, y)
	a = m.M
	b = m.StepsLeft
	cl = 1
	e4 = m.G1
	if e4 == cl {
		be = W
		bf = aw
		bg = y
		bh = cl
		goto d
	}
	goto ba
bb:
	if bc != 0 {
		goto l
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+33))))
	if e6&32 == 0 {
		goto l
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = e7
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn3987(m, bd, 16896074, 0)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		be = bd
		bf = aw
		bg = y
		bh = 2
		goto d
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	cm = y
	goto m
J:
	co = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = co
	fn = *(*int32)(unsafe.Add(a, uint32(co)))
	d = bi
	cM = fn
	cN = au
	goto T
L:
	ax = cp
	goto M
N:
	bk = 0
	fq = m.G1
	if fq == 2 {
		goto bj
	}
	ay = ax
	cr = bk
bk:
	fx = m.G1
	if fx == 2 {
		goto bl
	}
	cs = bk
bm:
	fE = m.G1
	if fE == 0 {
		goto bn
	}
	z = cr
	cu = bk
bo:
	fF = m.G1
	if fF == 0 {
		goto bp
	}
bq:
	fH = m.G1
	cv = 0
	if base.B2i32(fH == cv)|base.B2i32(cs == cv) != 0 {
		goto br
	}
	bl = z
bs:
	fK = m.G1
	if fK == 0 {
		goto bt
	}
bu:
	cw = bl
bv:
	fL = m.G1
	if fL == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fV = m.G1
	if fV == 1 {
		i = ax
		j = bj
		k = f
		l = g
		n = c
		o = X
		p = t
		q = 2
		goto a
	}
	cz = cy
	goto O
bj:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 8
	fu = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(cq)))
	fw = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	ay = fv
	cr = fw
	goto bk
bx:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = 0
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = ay
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = z
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 8
	cy = 0
	goto n
bl:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	cs = fD
	goto bm
bn:
	ct = *(*int32)(unsafe.Add(a, uint32(ay)))
	z = ct
	cu = base.B2i32(ct == 0)
	goto bo
bp:
	if cu != 0 {
		goto o
	}
	if z&3 != 0 {
		goto o
	}
	fG = *(*int32)(unsafe.Add(a, uint32(z)))
	if fG&31 == 5 {
		cw = z
		goto bv
	}
o:
	goto bq
br:
	m.StepsLeft = b - 1
	fI = Fn6088(m, z, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto bx
	}
	bl = fI
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bl
	goto bu
bw:
	cy = cw
	goto n
P:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fX = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	cA = base.B2i32(fX != 1)
	if cA == 0 {
		goto by
	}
	cD = cA
bz:
	aA = c + 44
	bn = cD
	goto Q
by:
	cB = bm + 16
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+1)))
	if fY&32 != 0 {
		goto bA
	}
	az = cB
bB:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	f0 = base.B2i32(cC == 45)
	if cC == 45 {
		dz = f0
		bX = az
		bY = f
		bZ = g
		b0 = c
		b1 = e
		b2 = X
		b3 = t
		goto aA
	}
	cD = az
	goto bz
bA:
	fZ = *(*int32)(unsafe.Add(a, uint32(cB)))
	az = fZ
	goto bB
R:
	cE = 1
	aB = 0
	f2 = m.G1
	if f2 == 2 {
		goto bC
	}
	Y = cE
	bo = aA
	bp = cE
	bq = aB
	br = aB
	bs = aB
bD:
	gd = m.G1
	if gd == 2 {
		goto bE
	}
	aC = aB
bF:
	gk = m.G1
	cF = 0
	if base.B2i32(gk == cF)|base.B2i32(aC == cF) != 0 {
		goto bG
	}
	A = br
bH:
	gn = m.G1
	if gn == 0 {
		goto bI
	}
	aD = bq
bJ:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(aC == 1) != 0 {
		goto bK
	}
bL:
	gt = m.G1
	if gt == 0 {
		goto bM
	}
	bt = Y
bN:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(aC == 2) != 0 {
		goto bO
	}
bP:
	gy = m.G1
	if gy == 0 {
		goto bQ
	}
p:
	gz = m.G1
	if gz == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gJ = m.G1
	if gJ == 1 {
		i = aA
		j = bn
		k = f
		l = g
		n = c
		o = X
		p = t
		q = 3
		goto a
	}
	cL = cK
	goto S
bC:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 24
	f6 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(J)))
	f8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(J)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(J)+20))
	gc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Y = f7
	bo = gc
	bp = f8
	bq = ga
	br = gb
	bs = f9
	goto bD
e:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = bx
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = bw
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 24
	cK = 0
	goto q
bE:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	aC = gj
	goto bF
bG:
	cG = 0
	m.StepsLeft = b - 1
	gl = Fn4467(m, cG, 96, 18073676)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		bu = Y
		bv = bq
		bw = br
		bx = cG
		goto e
	}
	A = gl
	goto bH
bI:
	cH = A + 20
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(A+16))))
	if gp&1 != 0 {
		goto bS
	}
	gq = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = gq
bT:
	aD = cI
	goto bJ
bS:
	cI = cH
	goto bT
bK:
	m.StepsLeft = b - 1
	Fn6539(m, Y, bo, bp, A)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	gs = m.G1
	if gs == cJ {
		bu = Y
		bv = aD
		bw = A
		bx = cJ
		goto e
	}
	goto bL
bM:
	if bs != 0 {
		goto p
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(aD+33))))
	if gu&32 == 0 {
		goto p
	}
	gv = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = gv
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn3987(m, bt, 16896074, 0)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		bu = bt
		bv = aD
		bw = A
		bx = 2
		goto e
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	cK = A
	goto q
U:
	cO = 2
	aE = cO
	aF = base.B2i32(d != cO)
	goto V
W:
	if aF != 0 {
		L = base.B2i32(g == 2)
		goto X
	}
	ai = g
	bQ = g
	bR = aF
	goto h
Y:
	cP = gM
	goto Z
aa:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(e == 4) != 0 {
		goto bU
	}
	c0 = aE
bV:
	aG = c0
	goto ab
bU:
	gO = m.G1
	if gO == 2 {
		goto bW
	}
	bz = d
	N = g
	cQ = r
bX:
	gW = m.G1
	if gW == 2 {
		goto bY
	}
	cR = r
bZ:
	g3 = m.G1
	if g3 == 0 {
		goto b0
	}
	cV = r
	B = cQ
b1:
	g6 = m.G1
	if g6 == 0 {
		goto b2
	}
	bA = bz
b3:
	g7 = m.G1
	cW = 0
	if base.B2i32(g7 == cW)|base.B2i32(cR == cW) != 0 {
		goto b4
	}
b5:
	ha = m.G1
	if ha != 0 {
		goto b6
	}
	hb = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cX = hb
b7:
	cY = cX
b8:
	hc = m.G1
	if hc == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hm = m.G1
	if hm == 1 {
		i = d
		j = aE
		k = f
		l = g
		n = c
		o = L
		p = t
		q = 4
		goto a
	}
	c0 = cZ
	goto bV
bW:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 12
	gS = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(by)))
	gU = *(*int32)(unsafe.Add(a, uint32(by)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(by)+8))
	bz = gT
	N = gU
	cQ = gV
	goto bX
ca:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = 0
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = B
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 12
	cZ = 0
	goto r
bY:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	cR = g2
	goto bZ
b0:
	g4 = m.G0
	cS = g4 - 16
	m.G0 = cS
	cT = *(*int32)(unsafe.Add(a, uint32(N)))
	if cT&32768 == 0 {
		goto cb
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(N+28)))
	cU = g5
cc:
	cV = cU
	B = cS
	goto b1
cb:
	cU = int32(uint32(cT)>>16) & 15
	goto cc
b2:
	if cV == 0 {
		cY = 2
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bz
	bA = B + 8
	goto b3
b4:
	m.StepsLeft = b - 1
	g8 = Fn4727(m, N, 3626, bA)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		goto ca
	}
	goto b5
b6:
	cX = N
	goto b7
b9:
	m.G0 = B + 16
	cZ = cY
	goto r
ac:
	c1 = base.B2i32(f == 2)
	if f == 2 {
		ai = aG
		bQ = c1
		bR = L
		goto h
	}
	bC = c1
	goto ad
ae:
	c2 = 0
	hp = m.G1
	if hp == 2 {
		goto cd
	}
	aH = f
	c3 = c2
	h = d
	Z = c2
	c4 = r
	aa = r
ce:
	hA = m.G1
	if hA == 2 {
		goto cf
	}
	ab = r
cg:
	hH = m.G1
	if hH == 0 {
		goto ch
	}
	P = c3
	s = c4
ci:
	hJ = m.G1
	if hJ == 0 {
		goto cj
	}
	bE = P
	Q = Z
	aI = aa
ck:
	hL = m.G1
	if hL == 0 {
		goto cl
	}
	bG = bE
cm:
	hM = m.G1
	c7 = 0
	if base.B2i32(hM == c7)|base.B2i32(ab == c7) != 0 {
		goto cn
	}
co:
	hO = m.G1
	if hO == 0 {
		goto cp
	}
	c8 = bG
cq:
	hP = m.G1
	if hP == 0 {
		goto cr
	}
	aK = c8
	R = h
	ac = aI
cs:
	hR = m.G1
	if ac != 0 {
		goto ct
	}
	db = 1
cu:
	if db != 0 {
		goto cv
	}
	bP = aK
cw:
	iL = m.G1
	if iL == 0 {
		goto cx
	}
	aT = bP
	ah = R
	aU = Q
	aV = ac
f:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(ab == 3) != 0 {
		goto cy
	}
cz:
	iO = m.G1
	if iO == 0 {
		goto cA
	}
s:
	iY = m.G1
	if iY == 1 {
		i = d
		j = aG
		k = f
		l = bC
		n = c
		o = L
		p = t
		q = 5
		goto a
	}
	goto af
cd:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 24
	ht = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(O)))
	hv = *(*int32)(unsafe.Add(a, uint32(O)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(O)+16))
	hy = *(*int32)(unsafe.Add(a, uint32(O)+20))
	hz = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aH = hz
	c3 = hv
	h = hu
	Z = hy
	c4 = hw
	aa = hx
	goto ce
c:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = a0
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aX
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = aY
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 24
	goto s
cf:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 4
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	ab = hG
	goto cg
ch:
	hI = m.G0
	bD = hI - 16
	m.G0 = bD
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = h
	P = base.B2i32(h == 0)
	s = bD
	goto ci
cj:
	if P != 0 {
		aT = P
		ah = h
		aU = Z
		aV = aa
		goto f
	}
	if h&3 != 0 {
		aT = P
		ah = h
		aU = Z
		aV = aa
		goto f
	}
	hK = *(*int32)(unsafe.Add(a, uint32(h)))
	if hK&31 != 12 {
		aT = P
		ah = h
		aU = Z
		aV = aa
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	c6 = c5 & -2
	bE = c6
	Q = c5
	aI = c6
	goto ck
cl:
	aJ = bE
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ == 18073676 {
		c8 = aJ
		goto cq
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aJ+52)))
	if bF != 0 {
		aJ = bF
		goto cB
	}
	bG = bF
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn4013(m, aI, 18073676)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		aW = bG
		aX = h
		aY = Q
		aZ = aI
		a0 = 0
		goto c
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	c9 = h + 20
	if Q&1 != 0 {
		goto cC
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = hQ
cD:
	aK = 0
	R = da
	ac = base.B2i32(aH == 2)
	goto cs
cC:
	da = c9
	goto cD
ct:
	db = hR
	goto cu
cv:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(ab == 1) != 0 {
		goto cE
	}
	aR = aK
cF:
	iE = m.G1
	if iE == 0 {
		goto cG
	}
	aS = aR
cH:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(ab == 2) != 0 {
		goto cI
	}
cJ:
	iI = m.G1
	if iI != 0 {
		goto cK
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(R+88))) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dr = iK
cL:
	bP = dr
	goto cw
cE:
	S = 0
	hT = m.G1
	if hT == 2 {
		goto cM
	}
	dc = S
	dd = S
	de = S
	bH = S
	aL = S
cN:
	h3 = m.G1
	if h3 == 2 {
		goto cO
	}
	aM = S
cP:
	ia = m.G1
	if ia == 0 {
		goto cQ
	}
	ae = dc
	aN = dd
	aO = de
cR:
	ie = m.G1
	if aN != 0 {
		goto cS
	}
	dg = 1
cT:
	if dg != 0 {
		goto cU
	}
	aP = ae
cV:
	ik = m.G1
	if ik == 0 {
		goto cW
	}
	aQ = aN
cX:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(aM == 1) != 0 {
		goto cY
	}
	af = aP
cZ:
	io = m.G1
	if io == 0 {
		goto c0
	}
	bJ = aQ
	bK = aL
c1:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(aM == 2) != 0 {
		goto c2
	}
	dm = bH
c3:
	is = m.G1
	if is == 0 {
		goto c4
	}
c5:
	dn = af
c6:
	it = m.G1
	if it == 0 {
		goto c7
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dp = 1
	iD = m.G1
	if iD == dp {
		aW = aK
		aX = R
		aY = Q
		aZ = ac
		a0 = dp
		goto c
	}
	aR = do
	goto cF
cM:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 20
	hX = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(ad)))
	hZ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	dc = hY
	dd = hZ
	de = h0
	bH = h2
	aL = h1
	goto cN
g:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = bO
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bL
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = bH
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 20
	do = 0
	goto t
cO:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	aM = h9
	goto cP
cQ:
	ib = m.G0
	df = ib - 16
	m.G0 = df
	ic = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	id = Fn4573(m, 24)
	a = m.M
	b = m.StepsLeft
	ae = ic
	aN = base.B2i32(id == 0)
	aO = df
	goto cR
cS:
	dg = ie
	goto cT
cU:
	ig = m.G1
	dh = 0
	if base.B2i32(ig == dh)|base.B2i32(aM == dh) != 0 {
		goto c8
	}
	bI = ae
c9:
	ij = m.G1
	if ij == 0 {
		dn = bI
		goto c6
	}
	aP = bI
	goto cV
c8:
	m.StepsLeft = b - 1
	ih = Fn4457(m, ae, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		bL = ae
		bM = aN
		bN = aL
		bO = 0
		goto g
	}
	bI = ih
	goto c9
cW:
	di = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = di
	aQ = di
	goto cX
cY:
	m.StepsLeft = b - 1
	im = Fn4456(m, aQ, aP, 7, 24)
	a = m.M
	b = m.StepsLeft
	dj = 1
	in = m.G1
	if in == dj {
		bL = aP
		bM = aQ
		bN = aL
		bO = dj
		goto g
	}
	af = im
	goto cZ
c0:
	dk = af + 20
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = af + 12
	*(*int64)(unsafe.Add(a, uint32(dl))) = 0
	bJ = dk
	bK = dl
	goto c1
c2:
	m.StepsLeft = b - 1
	iq = Fn4531(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		bL = af
		bM = bJ
		bN = bK
		bO = 2
		goto g
	}
	dm = iq
	goto c3
c4:
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dm
	goto c5
c7:
	m.G0 = aO + 16
	do = dn
	goto t
cG:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(aR+4))) = dq
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = dq
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aR
	aS = s + 8
	goto cH
cI:
	m.StepsLeft = b - 1
	iG = Fn4727(m, aH, 3628, aS)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		aW = aS
		aX = R
		aY = Q
		aZ = ac
		a0 = 2
		goto c
	}
	goto cJ
cK:
	dr = aS
	goto cL
cx:
	*(*int32)(unsafe.Add(a, uint32(R+84))) = bP
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = s + 4
	m.G0 = s + 16
	goto s
cy:
	m.StepsLeft = b - 1
	Fn4014(m, ah, 16858510)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		aW = aT
		aX = ah
		aY = aU
		aZ = aV
		a0 = 3
		goto c
	}
	goto cz
cA:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	aj = c + 40
	ak = c + 32
	C = c + 28
	D = c + 12
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5060(m, aj, 0, ai, ak, C, D)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		i = d
		j = ai
		k = aj
		l = ak
		n = c
		o = C
		p = D
		q = 6
		goto a
	}
	goto aj
ak:
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if al&16384 != 0 {
		dA = d
		dB = al
		dC = aj
		dD = ak
		dE = c
		dF = e
		dG = C
		dH = D
		goto aG
	}
	v = al
	am = int32(uint32(al)>>26) & 5
	bS = base.B2i32(al&1 == 0)
	goto al
am:
	if bS == 0 {
		goto da
	}
	a1 = 16783898
	switch am - 1 {
	case 0:
		a3 = d
		bV = a1
		goto i
	case 1, 2:
		goto u
	case 3:
		E = d
		an = v
		F = a1
		goto b
	case 4:
		dt = d
		du = a1
		goto as
	default:
		ds = a1
	}
db:
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	i4 = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = i4
	bU = ds
	goto an
u:
	base.Wasm_trap_unreachable()
	for {
	}
da:
	bT = 16910566
	switch am - 1 {
	case 0:
		a3 = d
		bV = bT
		goto i
	case 1, 2:
		goto u
	case 3:
		E = d
		an = v
		F = bT
		goto b
	case 4:
	default:
		ds = bT
		goto db
	}
	E = d
	an = v
	F = 16957605
	goto b
ao:
	m.StepsLeft = b - 1
	Fn3987(m, a2, 16783103, c)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		i = a2
		j = v
		k = am
		l = bU
		n = c
		o = C
		p = D
		q = 7
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	E = a3
	an = v
	F = 16831924
	goto b
at:
	dv = v & 32768
	if dv != 0 {
		goto dc
	}
	dw = 16957590
dd:
	dx = dv
	dy = dw
	goto au
dc:
	dw = 16957575
	goto dd
av:
	jb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a4 = jb
	a5 = c + 12
	goto aw
ax:
	m.StepsLeft = b - 1
	jd = Fn5067(m, E, F, a4, a5)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		i = E
		j = a4
		k = a5
		l = F
		n = c
		o = C
		p = D
		q = 8
		goto a
	}
	bW = jd
	goto ay
az:
	m.G0 = c + 48
	m.StepsLeft = b
	return bW
aB:
	jh = *(*int32)(unsafe.Add(a, _consts[93]))
	a6 = jh
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn3987(m, a6, 16876583, 0)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		i = a6
		j = bX
		k = bY
		l = bZ
		n = b0
		o = b2
		p = b3
		q = 9
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	jm = *(*int32)(unsafe.Add(a, _consts[0]))
	b4 = jm
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn3987(m, b4, 16896632, 0)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		i = b4
		j = dB
		k = dC
		l = dD
		n = dE
		o = dG
		p = dH
		q = 10
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6389(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, dm, dn, do, dp, dq, ak, dr, ds, dt, d, a7, a8, du, dv, dw int32
	var dx, dy, dz, dA, al, dB, dC, a9, dD, ba, o, bb, p, dE, f, dF int32
	var A, dG, B, dH, bc, C, dI, am, j, bd, be, bf, bg, an, bh, bi int32
	var bj, ao, bk, bl, dJ, q, r, bm, bn, ap, D, E, dK, dL, dM, dN int32
	var aq, ar, bo, bp, bq, as, br, dO, bs, bt, bu, e, at, i, dP, F int32
	var dQ, G, dR, bv, H, dS, au, k, bw, bx, by, bz, av, bA, bB, bC int32
	var aw, bD, bE, dT, s, t, bF, bG, ax, I, J, dU, dV, dW, dX, ay int32
	var az, bH, bI, bJ, aA, bK, dY, bL, bM, bN, g, dZ, K, d0, L, d1 int32
	var bO, N, d2, aB, l, bP, bQ, bR, bS, aC, bT, bU, bV, aD, bW, bX int32
	var d3, u, v, bY, bZ, aE, O, P, d4, d5, d6, d7, aF, aG, b0, b1 int32
	var b2, aH, b3, d8, b4, b5, b6, h, d9, Q, ea, R, eb, b7, S, ec int32
	var aI, n, b8, b9, ca, cb, aJ, cc, cd, ce, aK, cf, cg, ed, w, x int32
	var ch, ci, aL, T, U, ee, ef, eg, eh, aM, aN, cj, ck, cl, aO, cm int32
	var ei, cn, co, cp, cq, V, cr, cs, ct, aP, W, X, ej, ek, el, em int32
	var aQ, aR, cu, cv, cw, aS, cx, en, cy, cz, cA, cB, Y, cC, cD, cE int32
	var aT, Z, aa, eo, ep, eq, er, aU, aV, cF, cG, cH, aW, cI, es, cJ int32
	var cK, cL, cM, ab, cN, cO, cP, aX, ac, ad, et, eu, ev, ew, aY, aZ int32
	var cQ, cR, cS, a0, cT, ex, cU, cV, cW, ey, cX, ae, cY, cZ, c0, a1 int32
	var af, ag, ez, eA, eB, eC, a2, a3, c1, c2, c3, a4, c4, eD, c5, c6 int32
	var c7, eE, eF, c8, a5, eG, eH, eI, eJ, eK, c9, eL, eM, da, db, eN int32
	var eO, eP, eQ, eR, eS, eT, dc, eU, eV, dd, eW, de, ah, y, eX, eY int32
	var df, eZ, e0, e1, e2, e3, e4, e5, e6, e7, dg, e8, e9, fa, dh, fb int32
	var ai, fc, fd, di, fe, ff, aj, fg, dj, c, fh, dk, dl, fi, fj, fk int32
	var fl, fm, fn, a6, fo, fp, fq int32
	z = 0
	dm = m.G1
	if dm == 2 {
		goto m
	}
	d = l0
	a7 = z
	a8 = z
n:
	du = m.G1
	if du == 2 {
		goto o
	}
	al = z
p:
	dB = m.G1
	if dB == 0 {
		goto q
	}
	o = a7
	bb = z
	p = a8
r:
	dE = m.G1
	if dE == 0 {
		goto s
	}
t:
	eF = m.G1
	c8 = 0
	if base.B2i32(eF == c8)|base.B2i32(al == c8) != 0 {
		goto u
	}
	ai = d
v:
	fc = m.G1
	if fc == 0 {
		goto w
	}
x:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(al == 1) != 0 {
		goto y
	}
z:
	ff = m.G1
	if ff == 0 {
		goto A
	}
	aj = ai
j:
	fg = m.G1
	if fg != 0 {
		goto B
	}
	dj = 177621
C:
	c = dj
a:
	fh = m.G1
	if fh == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 12
	dq = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(ak)))
	ds = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	d = dr
	a7 = dt
	a8 = ds
	goto n
k:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = dl
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = dk
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = p
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 12
	m.StepsLeft = b
	return 0
o:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	al = dA
	goto p
q:
	dC = m.G0
	a9 = dC - 16
	m.G0 = a9
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = int32(uint32(dD)>>8) & 127
	o = ba
	bb = ba - 59
	p = a9
	goto r
s:
	switch bb {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	default:
	case 9:
		goto J
	case 42:
		goto K
	case 50:
		goto L
	case 51:
		goto M
	case 52:
		goto N
	}
	goto t
N:
	eE = *(*int32)(unsafe.Add(a, uint32(d+24)))
	c = eE
	goto a
M:
	cX = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ae = *(*int32)(unsafe.Add(a, uint32(cX+8)))
	if ae == 0 {
		goto O
	}
	cY = *(*int32)(unsafe.Add(a, uint32(cX+12)))
	cZ = ae & 3
	if uint32(ae) < 4 {
		goto P
	}
	c0 = 5381
	a1 = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 33
	ag = a1 + cY
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ag+3))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ag+2))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ag+1))))
	a2 = eA + (eB+((c0*af+ez)*af+eC)*af)*af
	a3 = a1 + 4
	if ae&-4 != a3 {
		c0 = a2
		a1 = a3
		goto Q
	}
	if cZ == 0 {
		c = a2
		goto a
	}
	c1 = a2
	c2 = a3
R:
	c3 = c1
	a4 = c2 + cY
	c4 = cZ
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	c5 = eD + c3*33
	c6 = 1
	c7 = c4 - c6
	if c7 != 0 {
		c3 = c5
		a4 = a4 + c6
		c4 = c7
		goto S
	}
	c = c5
	goto a
L:
	ey = *(*int32)(unsafe.Add(a, uint32(d+4)))
	c = ey
	goto a
J:
	cM = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ab = *(*int32)(unsafe.Add(a, uint32(cM+8)))
	if ab == 0 {
		goto T
	}
	cN = *(*int32)(unsafe.Add(a, uint32(cM+12)))
	cO = ab & 3
	if uint32(ab) < 4 {
		goto U
	}
	cP = 5381
	aX = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 33
	ad = aX + cN
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ad+3))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(ad+2))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ad+1))))
	aY = eu + (ev+((cP*ac+et)*ac+ew)*ac)*ac
	aZ = aX + 4
	if ab&-4 != aZ {
		cP = aY
		aX = aZ
		goto V
	}
	if cO == 0 {
		c = aY
		goto a
	}
	cQ = aY
	cR = aZ
W:
	cS = cQ
	a0 = cR + cN
	cT = cO
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	cU = ex + cS*33
	cV = 1
	cW = cT - cV
	if cW != 0 {
		cS = cU
		a0 = a0 + cV
		cT = cW
		goto X
	}
	c = cU
	goto a
K:
	cB = *(*int32)(unsafe.Add(a, uint32(d+24)))
	Y = *(*int32)(unsafe.Add(a, uint32(cB+8)))
	if Y == 0 {
		goto Y
	}
	cC = *(*int32)(unsafe.Add(a, uint32(cB+12)))
	cD = Y & 3
	if uint32(Y) < 4 {
		goto Z
	}
	cE = 5381
	aT = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 33
	aa = aT + cC
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aa+3))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aa+2))))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aa+1))))
	aU = ep + (eq+((cE*Z+eo)*Z+er)*Z)*Z
	aV = aT + 4
	if Y&-4 != aV {
		cE = aU
		aT = aV
		goto aa
	}
	if cD == 0 {
		c = aU
		goto a
	}
	cF = aU
	cG = aV
ab:
	cH = cF
	aW = cG + cC
	cI = cD
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	cJ = es + cH*33
	cK = 1
	cL = cI - cK
	if cL != 0 {
		cH = cJ
		aW = aW + cK
		cI = cL
		goto ac
	}
	c = cJ
	goto a
I:
	cq = *(*int32)(unsafe.Add(a, uint32(d+24)))
	V = *(*int32)(unsafe.Add(a, uint32(cq+8)))
	if V == 0 {
		goto ad
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq+12)))
	cs = V & 3
	if uint32(V) < 4 {
		goto ae
	}
	ct = 5381
	aP = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 33
	X = aP + cr
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(X+3))))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(X+2))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(X+1))))
	aQ = ek + (el+((ct*W+ej)*W+em)*W)*W
	aR = aP + 4
	if V&-4 != aR {
		ct = aQ
		aP = aR
		goto af
	}
	if cs == 0 {
		c = aQ
		goto a
	}
	cu = aQ
	cv = aR
ag:
	cw = cu
	aS = cv + cr
	cx = cs
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	cy = en + cw*33
	cz = 1
	cA = cx - cz
	if cA != 0 {
		cw = cy
		aS = aS + cz
		cx = cA
		goto ah
	}
	c = cy
	goto a
H:
	h = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if h&3 == 0 {
		n = h
		goto b
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if d9 == 0 {
		goto ai
	}
	Q = h + 1
	if Q&3 == 0 {
		n = Q
		goto b
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ea == 0 {
		w = Q
		goto c
	}
	R = h + 2
	if R&3 == 0 {
		n = R
		goto b
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if eb == 0 {
		w = R
		goto c
	}
	b7 = 3
	S = h + b7
	if S&b7 == 0 {
		n = S
		goto b
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ec == 0 {
		w = S
		goto c
	}
	aI = h + 4
	if aI&3 != 0 {
		w = aI
		goto c
	}
	n = aI
b:
	b8 = n - 5
	b9 = n - 4
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = 4
	cb = b8 + ca
	aJ = b9 + ca
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cd = -2139062144
	if (16843008-cc|cc)&cd == cd {
		b8 = cb
		b9 = aJ
		goto aj
	}
	ce = cb
	aK = aJ
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = 1
	cg = ce + cf
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if ed != 0 {
		ce = cg
		aK = aK + cf
		goto ak
	}
	w = cg
c:
	x = w - h
al:
	if x == 0 {
		goto am
	}
	ch = x & 3
	if uint32(x) < 4 {
		goto an
	}
	ci = 5381
	aL = 0
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 33
	U = aL + h
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(U+3))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(U+2))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(U+1))))
	aM = ef + (eg+((ci*T+ee)*T+eh)*T)*T
	aN = aL + 4
	if x&-4 != aN {
		ci = aM
		aL = aN
		goto ao
	}
	if ch == 0 {
		c = aM
		goto a
	}
	cj = aM
	ck = aN
ap:
	cl = cj
	aO = ck + h
	cm = ch
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	cn = ei + cl*33
	co = 1
	cp = cm - co
	if cp != 0 {
		cl = cn
		aO = aO + co
		cm = cp
		goto aq
	}
	c = cn
	goto a
G:
	g = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if g&3 == 0 {
		l = g
		goto d
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if dZ == 0 {
		goto ar
	}
	K = g + 1
	if K&3 == 0 {
		l = K
		goto d
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if d0 == 0 {
		u = K
		goto e
	}
	L = g + 2
	if L&3 == 0 {
		l = L
		goto d
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if d1 == 0 {
		u = L
		goto e
	}
	bO = 3
	N = g + bO
	if N&bO == 0 {
		l = N
		goto d
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if d2 == 0 {
		u = N
		goto e
	}
	aB = g + 4
	if aB&3 != 0 {
		u = aB
		goto e
	}
	l = aB
d:
	bP = l - 5
	bQ = l - 4
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = 4
	bS = bP + bR
	aC = bQ + bR
	bT = *(*int32)(unsafe.Add(a, uint32(aC)))
	bU = -2139062144
	if (16843008-bT|bT)&bU == bU {
		bP = bS
		bQ = aC
		goto as
	}
	bV = bS
	aD = aC
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = 1
	bX = bV + bW
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if d3 != 0 {
		bV = bX
		aD = aD + bW
		goto at
	}
	u = bX
e:
	v = u - g
au:
	if v == 0 {
		goto av
	}
	bY = v & 3
	if uint32(v) < 4 {
		goto aw
	}
	bZ = 5381
	aE = 0
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 33
	P = aE + g
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(P+3))))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(P+2))))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(P+1))))
	aF = d5 + (d6+((bZ*O+d4)*O+d7)*O)*O
	aG = aE + 4
	if v&-4 != aG {
		bZ = aF
		aE = aG
		goto ax
	}
	if bY == 0 {
		c = aF
		goto a
	}
	b0 = aF
	b1 = aG
ay:
	b2 = b0
	aH = b1 + g
	b3 = bY
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	b4 = d8 + b2*33
	b5 = 1
	b6 = b3 - b5
	if b6 != 0 {
		b2 = b4
		aH = aH + b5
		b3 = b6
		goto az
	}
	c = b4
	goto a
F:
	e = *(*int32)(unsafe.Add(a, uint32(d+24)))
	at = e
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if i == 0 {
		aj = i
		goto j
	}
	if i == 69 {
		aj = i
		goto j
	}
	if i == 101 {
		aj = i
		goto j
	}
	if 8 < uint32((i-49)&255) {
		at = at + 1
		goto aA
	}
	if e&3 == 0 {
		k = e
		goto f
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dP == 0 {
		goto aB
	}
	F = e + 1
	if F&3 == 0 {
		k = F
		goto f
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if dQ == 0 {
		s = F
		goto g
	}
	G = e + 2
	if G&3 == 0 {
		k = G
		goto f
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if dR == 0 {
		s = G
		goto g
	}
	bv = 3
	H = e + bv
	if H&bv == 0 {
		k = H
		goto f
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if dS == 0 {
		s = H
		goto g
	}
	au = e + 4
	if au&3 != 0 {
		s = au
		goto g
	}
	k = au
f:
	bw = k - 5
	bx = k - 4
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = 4
	bz = bw + by
	av = bx + by
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	bB = -2139062144
	if (16843008-bA|bA)&bB == bB {
		bw = bz
		bx = av
		goto aC
	}
	bC = bz
	aw = av
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = 1
	bE = bC + bD
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if dT != 0 {
		bC = bE
		aw = aw + bD
		goto aD
	}
	s = bE
g:
	t = s - e
aE:
	if t == 0 {
		goto aF
	}
	bF = t & 3
	if uint32(t) < 4 {
		goto aG
	}
	bG = 5381
	ax = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 33
	J = ax + e
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(J+3))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(J+2))))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(J+1))))
	ay = dV + (dW+((bG*I+dU)*I+dX)*I)*I
	az = ax + 4
	if t&-4 != az {
		bG = ay
		ax = az
		goto aH
	}
	if bF == 0 {
		c = ay
		goto a
	}
	bH = ay
	bI = az
aI:
	bJ = bH
	aA = bI + e
	bK = bF
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bL = dY + bJ*33
	bM = 1
	bN = bK - bM
	if bN != 0 {
		bJ = bL
		aA = aA + bM
		bK = bN
		goto aJ
	}
	c = bL
	goto a
E:
	f = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if f&3 == 0 {
		j = f
		goto h
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dF == 0 {
		goto aK
	}
	A = f + 1
	if A&3 == 0 {
		j = A
		goto h
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if dG == 0 {
		q = A
		goto i
	}
	B = f + 2
	if B&3 == 0 {
		j = B
		goto h
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if dH == 0 {
		q = B
		goto i
	}
	bc = 3
	C = f + bc
	if C&bc == 0 {
		j = C
		goto h
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if dI == 0 {
		q = C
		goto i
	}
	am = f + 4
	if am&3 != 0 {
		q = am
		goto i
	}
	j = am
h:
	bd = j - 5
	be = j - 4
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = 4
	bg = bd + bf
	an = be + bf
	bh = *(*int32)(unsafe.Add(a, uint32(an)))
	bi = -2139062144
	if (16843008-bh|bh)&bi == bi {
		bd = bg
		be = an
		goto aL
	}
	bj = bg
	ao = an
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 1
	bl = bj + bk
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if dJ != 0 {
		bj = bl
		ao = ao + bk
		goto aM
	}
	q = bl
i:
	r = q - f
aN:
	if r == 0 {
		goto aO
	}
	bm = r & 3
	if uint32(r) < 4 {
		goto aP
	}
	bn = 5381
	ap = 0
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 33
	E = ap + f
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	aq = dL + (dM+((bn*D+dK)*D+dN)*D)*D
	ar = ap + 4
	if r&-4 != ar {
		bn = aq
		ap = ar
		goto aQ
	}
	if bm == 0 {
		c = aq
		goto a
	}
	bo = aq
	bp = ar
aR:
	bq = bo
	as = bp + f
	br = bm
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bs = dO + bq*33
	bt = 1
	bu = br - bt
	if bu != 0 {
		bq = bs
		as = as + bt
		br = bu
		goto aS
	}
	c = bs
	goto a
aK:
	r = 0
	goto aN
aO:
	c = 5381
	goto a
aP:
	bo = 5381
	bp = 0
	goto aR
aB:
	t = 0
	goto aE
aF:
	c = 5381
	goto a
aG:
	bH = 5381
	bI = 0
	goto aI
ar:
	v = 0
	goto au
av:
	c = 5381
	goto a
aw:
	b0 = 5381
	b1 = 0
	goto ay
ai:
	x = 0
	goto al
am:
	c = 5381
	goto a
an:
	cj = 5381
	ck = 0
	goto ap
ad:
	c = 5381
	goto a
ae:
	cu = 5381
	cv = 0
	goto ag
Y:
	c = 5381
	goto a
Z:
	cF = 5381
	cG = 0
	goto ab
T:
	c = 5381
	goto a
U:
	cQ = 5381
	cR = 0
	goto W
O:
	c = 5381
	goto a
P:
	c1 = 5381
	c2 = 0
	goto R
u:
	a5 = 0
	eG = m.G1
	if eG == 2 {
		goto aT
	}
	da = a5
	db = a5
aU:
	eN = m.G1
	if eN == 2 {
		goto aV
	}
	dc = a5
aW:
	eU = m.G1
	if eU == 0 {
		goto aX
	}
	ah = da
	y = db
aY:
	eX = m.G1
	if eX == 0 {
		goto aZ
	}
a0:
	eY = m.G1
	df = 0
	if base.B2i32(eY == df)|base.B2i32(dc == df) != 0 {
		goto a1
	}
a2:
	e0 = m.G1
	if e0 == 0 {
		goto a3
	}
a4:
	e1 = m.G1
	if e1 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fb = m.G1
	if fb == 1 {
		dk = d
		dl = 0
		goto k
	}
	ai = dh
	goto v
aT:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 8
	eK = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(c9)))
	eM = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	da = eM
	db = eL
	goto aU
a6:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = y
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = ah
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 8
	dh = 0
	goto l
aV:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	dc = eT
	goto aW
aX:
	eV = m.G0
	dd = eV - 16
	m.G0 = dd
	if uint32(o) <= 111 {
		goto a7
	}
	de = 0
a8:
	ah = de
	y = dd
	goto aY
a7:
	eW = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[94])))
	de = eW
	goto a8
aZ:
	if ah != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = o
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn4007(m, 16906799, y)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto a6
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	m.G0 = y + 16
	dh = ah
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	goto x
y:
	m.StepsLeft = b - 1
	Fn4007(m, 16818105, p)
	a = m.M
	b = m.StepsLeft
	di = 1
	fe = m.G1
	if fe == di {
		dk = ai
		dl = di
		goto k
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dj = aj
	goto C
D:
	m.G0 = p + 16
	m.StepsLeft = b
	return c
}
func Fn7165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, dr, ds, dt, du, dv, d, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, as, c, at, f int32
	var bN, aH, bO, bP, bj, bk, bQ, bl, bm, F, bn, bR, bo, Q, af, G int32
	var H, dR, dS, dT, dU, dV, dW, dX, i, dY, dZ, bS, d0, bT, bU, bV int32
	var bW, bX, aI, aJ, bp, h, aK, d1, d2, aL, au, d3, bY, d4, d5, aM int32
	var d6, bZ, d7, b0, b1, C, b2, b3, d8, T, ag, b4, I, J, bq, K int32
	var b5, br, U, d9, ea, bs, eb, ec, ed, aN, ee, ef, b6, eg, b7, eh int32
	var ei, b8, V, av, ej, ek, aO, el, b9, em, en, eo, ca, aw, ep, eq int32
	var aP, er, es, et, bt, eu, cb, cc, ev, bu, cd, aQ, ce, cf, cg, ch int32
	var ci, D, cj, ck, aR, ew, cl, cm, cn, co, ex, ey, cp, cq, ez, cr int32
	var ax, aS, R, aT, Y, j, E, eA, eB, eC, aU, eD, eE, eF, cs, eG int32
	var eH, ct, ay, cu, az, eI, eJ, aV, eK, cv, eL, eM, eN, cw, aA, eO int32
	var aW, eP, cx, bv, aX, bw, Z, bx, L, eQ, cy, cz, aB, cA, cB, W int32
	var aa, ah, ai, aj, cC, by, S, X, bz, eR, eS, bA, eT, eU, eV, aY int32
	var eW, eX, eY, cD, eZ, e0, cE, ab, aC, e1, e2, aZ, e3, cF, e4, e5 int32
	var e6, cG, a0, e7, e8, a1, e9, fa, fb, bB, fc, cH, cI, cJ, bC, cK int32
	var a2, cL, cM, cN, cO, a3, cP, fd, fe, cQ, a4, cR, ac, aD, a5, a6 int32
	var a7, a8, a9, ba, ff, cS, bD, bb, cT, bc, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, fg, fh, c3, c4, c5, bE, bF, N, O, ad, bG, ak, al int32
	var am, an, ae, ao, ap, fi, c6, fj, c7, bH, bd, aE, fk, fl, fm, be int32
	var fn, fo, fp, c8, fq, fr, c9, aq, aF, fs, ft, fu, da, db, fv, fw int32
	var fx, dc, bI, fy, dd, fz, bJ, bK, P, fA, fB, de, df, fC, bf, bg int32
	var bh, fD, fE, fF, bi, fG, fH, fI, dg, fJ, fK, dh, bL, bM, aG, fL int32
	var fM, fN, di, dj, fO, fP, fQ, dk, dl, fR, dm, dn, do, fS, dp, ar int32
	var fT, fU, dq, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, fV, fW, fX, fY, fZ, f0, e, f1, f2, f3 int32
	g = 0
	dr = m.G1
	if dr == 2 {
		goto e
	}
	as = l0
	c = l1
	at = l2
	f = l3
	bN = g
	aH = g
	bO = g
	bP = g
	bj = g
	bk = g
	bQ = g
	bl = g
	bm = g
	F = g
	bn = g
	bR = g
	bo = g
	Q = g
	af = g
	G = g
	H = g
f:
	dR = m.G1
	if dR == 2 {
		goto g
	}
	i = g
h:
	dY = m.G1
	if dY == 0 {
		goto i
	}
	aI = bN
	aJ = bO
	bp = bP
	h = bQ
	aK = bR
j:
	d1 = m.G1
	if d1 == 0 {
		goto k
	}
	aL = aI
	au = bp
l:
	d3 = m.G1
	bY = 0
	if base.B2i32(d3 == bY)|base.B2i32(i == bY) != 0 {
		goto m
	}
	aM = aH
n:
	d6 = m.G1
	if d6 == 0 {
		goto o
	}
	b0 = aL
	b1 = au
p:
	C = b0
	b2 = aM
	b3 = b1
q:
	d8 = m.G1
	if d8 == 0 {
		goto r
	}
	T = bk
	ag = bl
	b4 = bm
	I = bn
	J = bo
s:
	bq = b2
	K = aJ
	b5 = b3
	br = bj
	U = b4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = m.G1
	if d9 == 0 {
		goto u
	}
	bs = b5
v:
	eb = m.G1
	if eb == 0 {
		goto w
	}
	aN = bs
x:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	b7 = aN
z:
	eh = m.G1
	if eh != 0 {
		goto A
	}
	ei = *(*int32)(unsafe.Add(a, uint32(T)))
	b8 = ei
B:
	V = b7
	av = b8
C:
	ej = m.G1
	if ej == 0 {
		goto D
	}
	aO = br
E:
	el = m.G1
	if aO != 0 {
		goto F
	}
	b9 = 1
G:
	if b9 != 0 {
		goto H
	}
	aw = av
I:
	ep = m.G1
	if ep == 0 {
		goto J
	}
	aP = aO
K:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(i == 3) != 0 {
		goto L
	}
	bt = aP
M:
	eu = m.G1
	if eu == 0 {
		goto N
	}
	D = K
	cj = V
	ck = bt
	aR = U
O:
	ew = m.G1
	if ew == 0 {
		goto P
	}
	ax = C
	aS = aw
	R = cj
	aT = ck
	Y = ag
	j = aR
	E = af
Q:
	eA = m.G1
	if eA == 0 {
		goto R
	}
	aU = aT
S:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(i == 4) != 0 {
		goto T
	}
	cs = T
U:
	eG = m.G1
	if eG == 0 {
		goto V
	}
	ct = aS
W:
	ay = ct
	cu = aU
	az = cs
X:
	eI = m.G1
	if eI == 0 {
		goto Y
	}
	aV = cu
Z:
	eK = m.G1
	if aV != 0 {
		goto aa
	}
	cv = 1
ab:
	if cv != 0 {
		goto ac
	}
	aA = ay
ad:
	eO = m.G1
	if eO != 0 {
		goto ae
	}
	aW = base.B2i32(az != 44)
af:
	eP = m.G1
	if eP == 0 {
		goto ag
	}
	aX = ax
	bw = D
	Z = aW
	bx = az
	L = Q
ah:
	eQ = m.G1
	if eQ == 0 {
		goto ai
	}
	cA = aX
	cB = bx
	W = Y
	aa = I
	ah = J
	ai = G
	aj = H
aj:
	cC = cA
	by = aA
	S = bw
	X = cB
	bz = F
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = m.G1
	if eR == 0 {
		goto al
	}
	bA = cC
am:
	eT = m.G1
	if eT == 0 {
		goto an
	}
	aY = bA
ao:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(i == 6) != 0 {
		goto ap
	}
	cD = by
aq:
	eZ = m.G1
	if eZ != 0 {
		goto ar
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	cE = e0
as:
	ab = cD
	aC = cE
at:
	e1 = m.G1
	if e1 == 0 {
		goto au
	}
	aZ = bz
av:
	e3 = m.G1
	if aZ != 0 {
		goto aw
	}
	cF = 1
ax:
	if cF != 0 {
		goto ay
	}
	a0 = aC
az:
	e7 = m.G1
	if e7 == 0 {
		goto aA
	}
	a1 = aZ
aB:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(i == 8) != 0 {
		goto aC
	}
	bB = a1
aD:
	fc = m.G1
	if bB != 0 {
		goto aE
	}
	cH = 1
aF:
	if cH == 0 {
		goto aG
	}
	cM = a0
	cN = ab
	cO = S
	a3 = X
	cP = bB
aH:
	fd = m.G1
	if fd == 0 {
		goto aI
	}
	cQ = cM
aJ:
	a4 = cQ
	cR = cN
	ac = cO
	aD = a3
	a5 = W
	a6 = cP
	a7 = aa
	a8 = ah
	a9 = ai
	ba = aj
aK:
	ff = m.G1
	if ff == 0 {
		goto aL
	}
	bb = a4
	cT = cR
	bc = ac
	cU = Z
	cV = aD
	cW = a5
	cX = a6
	cY = a7
	cZ = a8
	c0 = L
	c1 = a9
	c2 = ba
aM:
	fg = m.G1
	if fg == 0 {
		goto aN
	}
	c3 = bb
	c4 = R
	c5 = cU
aO:
	bE = c3
	bF = cT
	N = bc
	O = c4
	ad = c5
	bG = cV
	ak = cW
	al = cX
	am = cY
	an = cZ
	ae = c0
	ao = c1
	ap = c2
d:
	fi = m.G1
	if fi == 0 {
		goto aP
	}
	bH = bE
	bd = bF
	aE = bG
aQ:
	fk = m.G1
	if fk == 0 {
		goto aR
	}
	be = bH
aS:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(i == 9) != 0 {
		goto aT
	}
	c8 = be
aU:
	fq = m.G1
	if fq == 0 {
		goto aV
	}
	c9 = bd
aW:
	aq = c8
	aF = c9
aX:
	fs = m.G1
	ft = m.G1
	if ft != 0 {
		goto aY
	}
	fu = *(*int32)(unsafe.Add(a, uint32(h+12)))
	da = base.B2i32(fu == aF)
aZ:
	if da != 0 {
		goto a0
	}
	db = 1
a1:
	if db != 0 {
		goto a2
	}
	bI = aF
a3:
	fy = m.G1
	if fy == 0 {
		goto a4
	}
	bJ = f
	bK = bI
	P = N
a5:
	fA = m.G1
	if fA == 0 {
		goto a6
	}
	bf = bJ
	bg = bK
	bh = aE
a7:
	fD = m.G1
	if fD == 0 {
		goto a8
	}
	bi = bf
a9:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(i == 11) != 0 {
		goto ba
	}
	dg = aq
bb:
	fJ = m.G1
	if fJ == 0 {
		goto bc
	}
	dh = bg
bd:
	bL = bi
	bM = dg
	aG = dh
be:
	fL = m.G1
	fM = m.G1
	if fM != 0 {
		goto bf
	}
	fN = *(*int32)(unsafe.Add(a, uint32(h+12)))
	di = base.B2i32(aG == fN)
bg:
	if di != 0 {
		goto bh
	}
	dj = 1
bi:
	if dj != 0 {
		goto bj
	}
	dl = aG
bk:
	fR = m.G1
	if fR != 0 {
		goto bl
	}
	dm = dl + P
bm:
	dn = bM
	do = dm
bn:
	fS = m.G1
	if fS == 0 {
		goto bo
	}
	dp = O
bp:
	ar = dp
c:
	fT = m.G1
	if fT == 0 {
		goto bq
	}
b:
	fU = m.G1
	if fU == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 84
	dv = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dH = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dI = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+60))
	dL = *(*int32)(unsafe.Add(a, uint32(d)+64))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+68))
	dN = *(*int32)(unsafe.Add(a, uint32(d)+72))
	dO = *(*int32)(unsafe.Add(a, uint32(d)+76))
	dP = *(*int32)(unsafe.Add(a, uint32(d)+80))
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = dw
	c = dQ
	at = dx
	f = dy
	bN = dz
	aH = dA
	bO = dB
	bP = dC
	bj = dD
	bk = dE
	bQ = dF
	bl = dG
	bm = dH
	F = dI
	bn = dJ
	bR = dK
	bo = dL
	Q = dM
	af = dN
	G = dO
	H = dP
	goto f
a:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = B
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aK
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = A
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 84
	m.StepsLeft = b
	return 0
g:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	i = dX
	goto h
i:
	dZ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bS = 8
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ+bS)))
	bT = d0 & bS
	bU = *(*int32)(unsafe.Add(a, uint32(as)))
	if !(uint32(c) <= uint32(bU)) {
		bW = f + 8
		bX = *(*int32)(unsafe.Add(a, uint32(bW)))
		aI = bX
		aJ = bU
		bp = bW
		h = bX
		aK = bT
		goto j
	}
	if bT != 0 {
		goto bs
	}
	bV = -100
bt:
	m.StepsLeft = b
	return bV
bs:
	bV = 1
	goto bt
k:
	if aK != 0 {
		C = aI
		b2 = aH
		b3 = bp
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aI+20)))
	aL = d2
	au = -100
	goto l
m:
	m.StepsLeft = b - 1
	d4 = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, aJ, c, h)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		k = f
		l = aL
		n = aH
		o = aJ
		p = au
		q = bj
		r = bk
		s = bl
		t = bm
		u = F
		v = bn
		w = bo
		x = Q
		y = af
		z = G
		A = H
		B = 0
		goto a
	}
	aM = d4
	goto n
o:
	if uint32(aM-40) < 2 {
		ar = au
		goto c
	}
	if aM == 124 {
		ar = au
		goto c
	}
	bZ = f + 8
	d7 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = d7
	b1 = bZ
	goto p
r:
	T = C + 8
	ag = C + 12
	b4 = 0
	I = C + 48
	J = C + 20
	goto s
u:
	ea = *(*int32)(unsafe.Add(a, uint32(T)))
	bs = base.B2i32(ea != 1)
	goto v
w:
	if bs != 0 {
		ed = *(*int32)(unsafe.Add(a, uint32(J)))
		aN = ed
		goto x
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	V = ec
	av = 1
	goto C
y:
	m.StepsLeft = b - 1
	ef = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, K, c, C)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	eg = m.G1
	if eg == b6 {
		k = f
		l = C
		n = bq
		o = K
		p = aN
		q = br
		r = T
		s = ag
		t = U
		u = F
		v = I
		w = J
		x = Q
		y = af
		z = G
		A = H
		B = b6
		goto a
	}
	b7 = ef
	goto z
A:
	b8 = bq
	goto B
D:
	ek = *(*int32)(unsafe.Add(a, uint32(ag)))
	aO = base.B2i32(av == ek)
	goto E
F:
	b9 = el
	goto G
H:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(i == 2) != 0 {
		goto bu
	}
	ca = av
bv:
	aw = ca
	goto I
bu:
	m.StepsLeft = b - 1
	en = Fn7096(m, K, c, C)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		k = f
		l = C
		n = av
		o = K
		p = V
		q = aO
		r = T
		s = ag
		t = U
		u = F
		v = I
		w = J
		x = Q
		y = af
		z = G
		A = H
		B = 2
		goto a
	}
	ca = en
	goto bv
J:
	eq = *(*int32)(unsafe.Add(a, uint32(I)))
	aP = eq
	goto K
L:
	m.StepsLeft = b - 1
	es = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, V, 4, C)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		k = f
		l = C
		n = aw
		o = K
		p = V
		q = aP
		r = T
		s = ag
		t = U
		u = F
		v = I
		w = J
		x = Q
		y = af
		z = G
		A = H
		B = 3
		goto a
	}
	bt = es
	goto M
N:
	cb = 0
	cc = base.B2i32(bt == cb)
	if cc == cb {
		goto bw
	}
	cf = K
	cg = V
	ch = cc
	ci = U
bx:
	D = cf
	cj = cg
	ck = ch
	aR = ci
	goto O
bw:
	ev = base.I32_div_u_s(-2147483601-V, int32(10))
	bu = base.B2i32(uint32(U) <= uint32(ev))
	if bu == 0 {
		goto by
	}
	cd = U*10 + V - 48
	aQ = aw + K
	ce = base.B2i32(uint32(aQ) < uint32(c))
	if uint32(aQ) < uint32(c) {
		bq = aw
		K = aQ
		b5 = ce
		br = bu
		U = cd
		goto t
	}
	cf = aQ
	cg = ce
	ch = bu
	ci = cd
	goto bx
by:
	m.StepsLeft = b
	return -201
P:
	cl = -201
	if 100000 < uint32(aR) {
		ar = cl
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(as)))
	cn = base.B2i32(D != cm)
	if cn == 0 {
		goto bz
	}
	cp = aR
bA:
	if uint32(c) <= uint32(D) {
		goto b
	}
	cq = h + 8
	ez = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = 1
	ax = cm
	aS = cr
	R = cl
	aT = base.B2i32(ez != cr)
	Y = cq
	j = cp
	E = cn
	goto Q
bz:
	co = 0
	ex = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex+8))))
	if ey&16 == co {
		goto b
	}
	cp = co
	goto bA
R:
	if aT != 0 {
		eC = *(*int32)(unsafe.Add(a, uint32(h+20)))
		aU = eC
		goto S
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ay = aS
	cu = aT
	az = eB
	goto X
T:
	m.StepsLeft = b - 1
	eE = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, D, c, h)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		k = f
		l = ax
		n = aS
		o = D
		p = R
		q = aU
		r = T
		s = Y
		t = j
		u = F
		v = I
		w = J
		x = Q
		y = E
		z = G
		A = H
		B = 4
		goto a
	}
	cs = eE
	goto U
V:
	eH = *(*int32)(unsafe.Add(a, uint32(Y)))
	ct = eH
	goto W
Y:
	eJ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aV = base.B2i32(ay == eJ)
	goto Z
aa:
	cv = eK
	goto ab
ac:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(i == 5) != 0 {
		goto bB
	}
	cw = ay
bC:
	aA = cw
	goto ad
bB:
	m.StepsLeft = b - 1
	eM = Fn7096(m, D, c, h)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		k = f
		l = ax
		n = ay
		o = D
		p = R
		q = aV
		r = az
		s = Y
		t = j
		u = F
		v = I
		w = J
		x = Q
		y = E
		z = G
		A = H
		B = 5
		goto a
	}
	cw = eM
	goto bC
ae:
	aW = aV
	goto af
ag:
	if aW != 0 {
		bb = ax
		cT = aA
		bc = D
		cU = aW
		cV = az
		cW = Y
		cX = F
		cY = I
		cZ = J
		c0 = Q
		c1 = G
		c2 = H
		goto aM
	}
	cx = 0
	bv = aA + D
	aX = base.B2i32(uint32(c) <= uint32(bv))
	bw = bv
	Z = cx
	bx = cx
	L = bv
	goto ah
ai:
	if aX != 0 {
		a4 = aX
		cR = aA
		ac = bw
		aD = bx
		a5 = Y
		a6 = F
		a7 = I
		a8 = J
		a9 = G
		ba = H
		goto aK
	}
	cy = 8
	cz = f + cy
	aB = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = cz
	cB = 0
	W = aB
	aa = aB + cy
	ah = aB + 12
	ai = aB + 48
	aj = aB + 20
	goto aj
al:
	eS = *(*int32)(unsafe.Add(a, uint32(aa)))
	bA = base.B2i32(eS != 1)
	goto am
an:
	if bA != 0 {
		eV = *(*int32)(unsafe.Add(a, uint32(aj)))
		aY = eV
		goto ao
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	ab = eU
	aC = 1
	goto at
ap:
	m.StepsLeft = b - 1
	eX = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, S, c, W)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		k = f
		l = aY
		n = by
		o = S
		p = R
		q = Z
		r = X
		s = W
		t = j
		u = bz
		v = aa
		w = ah
		x = L
		y = E
		z = ai
		A = aj
		B = 6
		goto a
	}
	cD = eX
	goto aq
ar:
	cE = aY
	goto as
au:
	e2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	aZ = base.B2i32(e2 == aC)
	goto av
aw:
	cF = e3
	goto ax
ay:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(i == 7) != 0 {
		goto bD
	}
	cG = aC
bE:
	a0 = cG
	goto az
bD:
	m.StepsLeft = b - 1
	e5 = Fn7096(m, S, c, W)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		k = f
		l = aC
		n = ab
		o = S
		p = R
		q = Z
		r = X
		s = W
		t = j
		u = aZ
		v = aa
		w = ah
		x = L
		y = E
		z = ai
		A = aj
		B = 7
		goto a
	}
	cG = e5
	goto bE
aA:
	e8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a1 = e8
	goto aB
aC:
	m.StepsLeft = b - 1
	fa = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, ab, 4, W)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		k = f
		l = a0
		n = ab
		o = S
		p = R
		q = Z
		r = X
		s = W
		t = j
		u = a1
		v = aa
		w = ah
		x = L
		y = E
		z = ai
		A = aj
		B = 8
		goto a
	}
	bB = fa
	goto aD
aE:
	cH = fc
	goto aF
aG:
	cI = base.I32_div_u_s(-2147483601-ab, int32(10))
	cJ = base.B2i32(uint32(cI) < uint32(X))
	if uint32(cI) < uint32(X) {
		ar = R
		goto c
	}
	bC = X*10 + ab
	cK = bC - 48
	a2 = a0 + S
	cL = base.B2i32(uint32(a2) < uint32(c))
	if uint32(a2) < uint32(c) {
		cC = cL
		by = bC
		S = a2
		X = cK
		bz = cJ
		goto ak
	}
	cM = cL
	cN = bC
	cO = a2
	a3 = cK
	cP = cJ
	goto aH
aI:
	fe = base.B2i32(100000 < uint32(a3))
	if 100000 < uint32(a3) {
		ar = R
		goto c
	}
	cQ = fe
	goto aJ
aL:
	cS = base.B2i32(ac != L)
	if ac != L {
		goto bF
	}
	bD = -1
bG:
	if E != 0 {
		bE = a4
		bF = cS
		N = ac
		O = bD
		ad = Z
		bG = aD
		ak = a5
		al = a6
		am = a7
		an = a8
		ae = L
		ao = a9
		ap = ba
		goto d
	}
	if ac != L {
		bE = a4
		bF = cS
		N = ac
		O = bD
		ad = Z
		bG = aD
		ak = a5
		al = a6
		am = a7
		an = a8
		ae = L
		ao = a9
		ap = ba
		goto d
	}
	goto b
bF:
	bD = aD
	goto bG
aN:
	fh = base.B2i32(bb == bc)
	if bb == bc {
		goto b
	}
	c3 = fh
	c4 = j
	c5 = 2
	goto aO
aP:
	if uint32(c) <= uint32(N) {
		goto b
	}
	c6 = h + 8
	fj = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = 1
	bH = base.B2i32(fj != c7)
	bd = c7
	aE = c6
	goto aQ
aR:
	if bH != 0 {
		fm = *(*int32)(unsafe.Add(a, uint32(h+20)))
		be = fm
		goto aS
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aq = fl
	aF = bd
	goto aX
aT:
	m.StepsLeft = b - 1
	fo = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, N, c, h)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		k = f
		l = be
		n = bd
		o = N
		p = O
		q = ad
		r = aE
		s = ak
		t = j
		u = al
		v = am
		w = an
		x = ae
		y = E
		z = ao
		A = ap
		B = 9
		goto a
	}
	c8 = fo
	goto aU
aV:
	fr = *(*int32)(unsafe.Add(a, uint32(aE)))
	c9 = fr
	goto aW
aY:
	da = ae
	goto aZ
a0:
	db = fs
	goto a1
a2:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(i == 10) != 0 {
		goto bH
	}
	dc = aF
bI:
	bI = dc
	goto a3
bH:
	m.StepsLeft = b - 1
	fw = Fn7096(m, N, c, h)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		k = f
		l = aq
		n = aF
		o = N
		p = O
		q = ad
		r = aE
		s = ak
		t = j
		u = al
		v = am
		w = an
		x = ae
		y = E
		z = ao
		A = ap
		B = 10
		goto a
	}
	dc = fw
	goto bI
a4:
	dd = *(*int32)(unsafe.Add(a, uint32(f+12)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+1)))
	bJ = base.B2i32(fz&2 == 0)
	bK = dd
	P = bI + N
	goto a5
a6:
	if bJ != 0 {
		dn = aq
		do = P
		goto bn
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bK+16)))
	if aq != fB {
		goto b
	}
	if uint32(c) <= uint32(P) {
		goto b
	}
	de = 1
	df = h + 8
	fC = *(*int32)(unsafe.Add(a, uint32(df)))
	bf = base.B2i32(fC != de)
	bg = de
	bh = df
	goto a7
a8:
	if bf != 0 {
		fF = *(*int32)(unsafe.Add(a, uint32(h+20)))
		bi = fF
		goto a9
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	bL = bf
	bM = fE
	aG = bg
	goto be
ba:
	m.StepsLeft = b - 1
	fH = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, P, c, h)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		k = bi
		l = aq
		n = bg
		o = P
		p = O
		q = ad
		r = bh
		s = ak
		t = j
		u = al
		v = am
		w = an
		x = ae
		y = E
		z = ao
		A = ap
		B = 11
		goto a
	}
	dg = fH
	goto bb
bc:
	fK = *(*int32)(unsafe.Add(a, uint32(bh)))
	dh = fK
	goto bd
bf:
	di = bL
	goto bg
bh:
	dj = fL
	goto bi
bj:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(i == 12) != 0 {
		goto bJ
	}
	dk = aG
bK:
	dl = dk
	goto bk
bJ:
	m.StepsLeft = b - 1
	fP = Fn7096(m, P, c, h)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		k = bL
		l = bM
		n = aG
		o = P
		p = O
		q = ad
		r = bh
		s = ak
		t = j
		u = al
		v = am
		w = an
		x = ae
		y = E
		z = ao
		A = ap
		B = 12
		goto a
	}
	dk = fP
	goto bK
bl:
	dm = P
	goto bm
bo:
	if dn != 125 {
		goto b
	}
	if O == -1 {
		goto bL
	}
	if !(j <= O) {
		m.StepsLeft = b
		return -202
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(at+20))) = O
	*(*int32)(unsafe.Add(a, uint32(at+16))) = j
	*(*int32)(unsafe.Add(a, uint32(at))) = 11
	*(*int32)(unsafe.Add(a, uint32(as))) = do
	dp = ad
	goto bp
bq:
	m.StepsLeft = b
	return ar
br:
	if aK != 0 {
		goto bM
	}
	dq = -123
bN:
	m.StepsLeft = b
	return dq
bM:
	dq = 1
	goto bN
}
func Fn7655(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d0, d1, d2, d3, d4, r, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, eg, eh, G, cq, bs, bt, aN, aO, bu, bv, bw, aP, cr, bx int32
	var aQ, ei, ej, ek, el, em, en, eo, z, ep, cs, ct, by, Z, eq, cu int32
	var er, es, i, et, cv, cw, eu, ev, ao, ew, ex, ab, ey, aR, ez, aS int32
	var eA, cx, aT, eB, bz, ap, cy, cz, cA, cB, bA, cC, cD, cE, bB, cF int32
	var cG, eC, aA, cH, cI, bC, eD, eE, aU, eF, cJ, bD, aV, ac, H, e int32
	var bE, eG, ag, n, cK, cL, cM, ah, cN, eH, cO, l, aB, aq, aa, eI int32
	var cP, ad, eJ, bF, cQ, ar, eK, bG, bH, cR, bI, aC, bJ, eL, eM, cS int32
	var eN, ai, eO, cT, eP, aW, bK, eQ, eR, eS, aX, eT, cU, cV, cW, cX int32
	var I, j, o, k, p, eU, cY, cZ, c0, bL, eV, eW, aY, eX, eY, eZ int32
	var as, bM, bN, aZ, a0, aj, aD, aE, e0, e1, e2, a1, aF, e3, e4, e5 int32
	var s, e6, c1, e7, e8, a2, e9, c2, fa, fb, bO, fc, c3, a3, bP, bQ int32
	var Y, t, fd, ak, c4, c, c5, d, c6, A, fe, c7, J, f, g, ff int32
	var fg, c8, fh, ae, fi, fj, c9, bR, fk, bS, a4, bT, fl, fm, fn, fo int32
	var fp, fq, fr, fs, ft, bU, da, fu, h, aG, fv, db, fw, fx, fy, af int32
	var fz, fA, a5, fB, fC, fD, a6, fE, dc, a7, aH, aI, fF, bV, fG, fH int32
	var fI, fJ, fK, at, fL, fM, fN, fO, fP, fQ, al, a8, bW, a9, dd, de int32
	var fR, fS, fT, fU, fV, fW, fX, df, fY, fZ, dg, ba, u, f0, dh, di int32
	var f1, dj, bX, bY, bZ, f2, dk, f3, f4, b0, f5, f6, f7, b1, f8, f9 int32
	var ga, gb, gc, gd, ge, au, gf, gg, gh, dl, gi, dm, gj, gk, bb, gl int32
	var bc, gm, dn, bd, gn, b2, av, do, dp, dq, dr, b3, ds, dt, du, b4 int32
	var dv, dw, gp, aJ, dx, aK, be, bf, bg, gq, bh, bi, gr, b5, gs, gt int32
	var gu, gv, gw, aw, gx, gy, gz, gA, gB, gC, am, bj, b6, bk, dy, dz int32
	var gD, gE, gF, gG, gH, gI, gJ, dA, gK, gL, dB, bl, v, gM, dC, dD int32
	var gN, dE, b7, b8, b9, gO, dF, gP, gQ, ca, gR, gS, gT, cb, gU, gV int32
	var gW, gX, gY, gZ, g0, ax, g1, g2, g3, dG, g4, dH, g5, dI, B, C int32
	var D, w, E, F, g6, dJ, dK, cc, cd, ce, cf, aL, g7, dL, dM, dN int32
	var aM, cg, ch, ci, cj, ck, g8, g9, ha, bm, hb, hc, hd, dO, bn, bo int32
	var he, cl, hf, hg, hh, hi, hj, ay, hk, hl, hm, hn, ho, hp, an, bp int32
	var cm, bq, dP, dQ, hq, hr, hs, ht, hu, hv, hw, dR, hx, hy, dS, br int32
	var x, hz, dT, hA, dU, cn, co, dV, hB, dW, hC, hD, hE, hF, hG, hH int32
	var hI, hJ, hK, hL, hM, hN, az, hO, hP, hQ, hR, hS, dX, dY, dZ, cp int32
	var hT, hU, hV, hW, hX, K, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, hY, hZ, h0, h1, h2, h3, y, h4, h5, h6 int32
	_, _ = hC, hU
	q = 0
	d0 = m.G1
	if d0 == 2 {
		goto t
	}
	G = l0
	cq = q
	bs = q
	bt = q
	aN = q
	aO = q
	bu = q
	bv = q
	bw = q
	aP = q
	cr = q
	bx = q
	aQ = q
u:
	ei = m.G1
	if ei == 2 {
		goto v
	}
	z = q
w:
	ep = m.G1
	if ep == 0 {
		goto x
	}
	by = cq
	Z = cr
y:
	eq = m.G1
	cu = 0
	if base.B2i32(eq == cu)|base.B2i32(z == cu) != 0 {
		goto z
	}
	i = bx
A:
	et = m.G1
	if et == 0 {
		goto B
	}
	bD = by
	aV = bs
	ac = bt
	H = bu
	e = bv
	bE = bw
C:
	eG = m.G1
	if eG == 0 {
		goto D
	}
	ag = aQ
E:
	n = bD
	cK = aV
	cL = aN
	cM = aO
	ah = bE
	cN = aP
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = m.G1
	if eH == 0 {
		goto G
	}
	l = cK
	aB = cL
	aq = cM
	aa = cN
H:
	eI = m.G1
	if eI == 0 {
		goto I
	}
	bI = aB
	aC = aq
	bJ = aa
J:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(z == 1) != 0 {
		goto K
	}
	ai = bI
L:
	eO = m.G1
	if eO == 0 {
		goto M
	}
	aW = l
	bK = bJ
N:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(z == 2) != 0 {
		goto O
	}
	aX = aW
P:
	eT = m.G1
	if eT == 0 {
		goto Q
	}
	cW = aX
	cX = aC
R:
	I = n
	j = cW
	o = ai
	k = cX
	p = bK
c:
	eU = m.G1
	if eU == 0 {
		goto S
	}
	bL = I
T:
	eV = m.G1
	if eV == 0 {
		goto U
	}
	aY = G
V:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(z == 3) != 0 {
		goto W
	}
X:
	eZ = m.G1
	if eZ == 0 {
		goto Y
	}
	as = aY
	bM = bL
	bN = j
	aZ = o
	a0 = k
	aj = ah
	aD = p
	aE = ag
i:
	e0 = m.G1
	if e0 == 0 {
		goto Z
	}
	a1 = bM
	aF = bN
aa:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(z == 4) != 0 {
		goto ab
	}
	s = H
ac:
	e6 = m.G1
	if e6 == 0 {
		goto ad
	}
	a3 = as
	bP = a1
	bQ = ac
	Y = aZ
	t = a0
ae:
	fd = m.G1
	if fd == 0 {
		goto af
	}
	ak = aE
ag:
	c4 = a3
	c = bP
	c5 = aF
	d = bQ
	c6 = aj
	A = aD
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = m.G1
	if fe == 0 {
		goto ai
	}
	J = c4
	f = c5
	g = c6
aj:
	ff = m.G1
	if ff == 0 {
		goto ak
	}
	h = J
	aG = A
al:
	fv = m.G1
	if aG != 0 {
		goto am
	}
	db = 1
an:
	if db == 0 {
		aK = c
		be = f
		bf = g
		bg = aG
		goto j
	}
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(z == 5) != 0 {
		goto ao
	}
	af = aG
ap:
	fz = m.G1
	if fz == 0 {
		goto aq
	}
	a5 = c
ar:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(z == 6) != 0 {
		goto as
	}
	a6 = a5
at:
	fE = m.G1
	if fE == 0 {
		goto au
	}
	a7 = a6
	aH = f
	aI = g
av:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(z == 7) != 0 {
		goto aw
	}
	dm = a7
ax:
	gj = m.G1
	if gj == 0 {
		goto ay
	}
	aK = dm
	be = aH
	bf = aI
	bg = af
j:
	gq = m.G1
	if gq == 0 {
		goto az
	}
	bh = be
	bi = d
aA:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(z == 8) != 0 {
		goto aB
	}
	dH = h
aC:
	g5 = m.G1
	if g5 != 0 {
		goto aD
	}
	dI = aK + 4
aE:
	B = dH
	C = bh
	D = bi
	w = bf
	E = bg
	F = dI
a:
	g6 = m.G1
	if g6 != 0 {
		goto aF
	}
	dJ = w
aG:
	dK = B
	cc = F
	cd = C
	ce = w
	cf = E
	aL = dJ
aH:
	g7 = m.G1
	if g7 == 0 {
		goto aI
	}
	dM = dK
aJ:
	dN = dM
	aM = cc
	cg = cd
	ch = aL
	ci = ce
	cj = cf
	ck = ak
aK:
	g8 = m.G1
	if g8 == 0 {
		goto aL
	}
	bm = dN
aM:
	hb = m.G1
	if hb == 0 {
		goto aN
	}
	bn = bm
	bo = ch
aO:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(z == 9) != 0 {
		goto aP
	}
aQ:
	hS = m.G1
	if hS != 0 {
		goto aR
	}
	dX = 0
aS:
	dY = bn
	dZ = bo
	cp = dX
aT:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(z == 10) != 0 {
		goto aU
	}
aV:
	hW = m.G1
	if hW == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 52
	d4 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(r)))
	d6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(r)+24))
	eb = *(*int32)(unsafe.Add(a, uint32(r)+28))
	ec = *(*int32)(unsafe.Add(a, uint32(r)+32))
	ed = *(*int32)(unsafe.Add(a, uint32(r)+36))
	ee = *(*int32)(unsafe.Add(a, uint32(r)+40))
	ef = *(*int32)(unsafe.Add(a, uint32(r)+44))
	eg = *(*int32)(unsafe.Add(a, uint32(r)+48))
	eh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	G = d5
	cq = eh
	bs = d6
	bt = d7
	aN = d9
	aO = d8
	bu = ec
	bv = ea
	bw = eb
	aP = ed
	cr = ee
	bx = ef
	aQ = eg
	goto u
b:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = X
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(y))) = K
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = W
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 52
	m.StepsLeft = b
	return 0
v:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	z = eo
	goto w
x:
	cs = m.G0
	ct = cs - 48
	m.G0 = ct
	by = cs
	Z = ct
	goto y
z:
	m.StepsLeft = b - 1
	er = Fn3562(m, G)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		K = G
		L = by
		N = bs
		O = bt
		P = aN
		Q = aO
		R = bu
		S = bv
		T = bw
		U = aP
		V = bx
		W = aQ
		X = 0
		goto b
	}
	i = er
	goto A
B:
	cv = 0
	if i < cv {
		ao = cv
		goto k
	}
	cw = i & 16777215
	eu = *(*int32)(unsafe.Add(a, _consts[95]))
	if eu <= cw {
		ao = 0
		goto k
	}
	ev = *(*int32)(unsafe.Add(a, uint32(cw<<4)+uint32(_consts[96])))
	ao = ev
k:
	ew = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	if ew != 1 {
		goto l
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ao+71))))
	if ex&1 != 0 {
		goto l
	}
	cI = 2
aX:
	bC = G + 16
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if eD&32 != 0 {
		goto aY
	}
	aU = bC
aZ:
	eF = *(*int32)(unsafe.Add(a, uint32(G+12)))
	cJ = eF + aU
	bD = aU
	aV = base.B2i32(uint32(cJ) <= uint32(aU))
	ac = bC
	H = cJ
	e = ao
	bE = cI
	goto C
l:
	ab = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	if ab&3 == 0 {
		ap = ab
		goto d
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ey == 0 {
		goto a0
	}
	aR = ab + 1
	if aR&3 == 0 {
		ap = aR
		goto d
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if ez == 0 {
		aA = aR
		goto e
	}
	aS = ab + 2
	if aS&3 == 0 {
		ap = aS
		goto d
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if eA == 0 {
		aA = aS
		goto e
	}
	cx = 3
	aT = ab + cx
	if aT&cx == 0 {
		ap = aT
		goto d
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if eB == 0 {
		aA = aT
		goto e
	}
	bz = ab + 4
	if bz&3 != 0 {
		aA = bz
		goto e
	}
	ap = bz
d:
	cy = ap - 5
	cz = ap - 4
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = 4
	cB = cy + cA
	bA = cz + cA
	cC = *(*int32)(unsafe.Add(a, uint32(bA)))
	cD = -2139062144
	if (16843008-cC|cC)&cD == cD {
		cy = cB
		cz = bA
		goto a1
	}
	cE = cB
	bB = bA
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = 1
	cG = cE + cF
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if eC != 0 {
		cE = cG
		bB = bB + cF
		goto a2
	}
	aA = cG
e:
	cH = aA - ab
a3:
	cI = cH + 25
	goto aX
a0:
	cH = 0
	goto a3
aY:
	eE = *(*int32)(unsafe.Add(a, uint32(bC)))
	aU = eE
	goto aZ
D:
	if aV != 0 {
		as = G
		bM = bD
		bN = aV
		aZ = aN
		a0 = aO
		aj = bE
		aD = aP
		aE = aQ
		goto i
	}
	ag = e + 20
	goto E
G:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	l = n + 1
	aB = cO
	aq = 2
	aa = cO - 7
	goto H
I:
	switch aa {
	case 0, 1, 2, 3, 4, 5, 6, 20, 27, 85:
		I = n
		j = l
		o = aB
		k = aq
		p = aa
		goto c
	default:
	case 28:
		goto a4
	}
	ar = base.I32_extend8_s(aB)
	eK = base.B2i32(160 < uint32((ar-127)&255))
	if 160 < uint32((ar-127)&255) {
		I = n
		j = l
		o = ar
		k = 1
		p = eK
		goto c
	}
	bG = 4
	bH = base.B2i32(i != 1)
	if i != 1 {
		I = n
		j = l
		o = ar
		k = bG
		p = bH
		goto c
	}
	cR = base.B2i32(0 <= ar)
	if 0 <= ar {
		I = n
		j = l
		o = cR
		k = bG
		p = bH
		goto c
	}
	bI = cR
	aC = bG
	bJ = bH
	goto J
a4:
	cP = base.B2i32(uint32(l) < uint32(H))
	if cP == 0 {
		goto a5
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	eJ = base.B2i32(ad == 36)
	if ad == 36 {
		I = ad
		j = l
		o = eJ
		k = aq
		p = aa
		goto c
	}
	bF = base.B2i32(ad == 64)
	if ad == 64 {
		I = ad
		j = l
		o = bF
		k = aq
		p = aa
		goto c
	}
	cQ = base.B2i32(ad == 123)
	if ad == 123 {
		I = cQ
		j = l
		o = bF
		k = aq
		p = aa
		goto c
	}
	I = cQ
	j = l
	o = bF
	k = 1
	p = aa
	goto c
a5:
	I = cP
	j = l
	o = aB
	k = 1
	p = aa
	goto c
K:
	m.StepsLeft = b - 1
	eM = Fn3603(m, n, H, e)
	a = m.M
	b = m.StepsLeft
	cS = 1
	eN = m.G1
	if eN == cS {
		K = G
		L = n
		N = l
		O = ac
		P = bI
		Q = aC
		R = H
		S = e
		T = ah
		U = bJ
		V = i
		W = ag
		X = cS
		goto b
	}
	ai = eM
	goto L
M:
	cT = base.B2i32(ai <= 0)
	if ai <= 0 {
		I = n
		j = l
		o = ai
		k = aC
		p = cT
		goto c
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ag)))
	aW = eP
	bK = cT
	goto N
O:
	m.StepsLeft = b - 1
	eR = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, n, H, e)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		K = G
		L = n
		N = aW
		O = ac
		P = ai
		Q = aC
		R = H
		S = e
		T = ah
		U = bK
		V = i
		W = ag
		X = 2
		goto b
	}
	aX = eR
	goto P
Q:
	if uint32(aX) < 1048576 {
		goto a6
	}
	cU = 10
a7:
	if uint32(aX) < 65536 {
		goto a8
	}
	cV = cU
a9:
	cW = n + ai
	cX = cV
	goto R
a6:
	cU = 9
	goto a7
a8:
	cV = 6
	goto a9
S:
	cY = base.B2i32(ah^2147483647 < k)
	if cY != 0 {
		bL = cY
		goto T
	}
	cZ = k + ah
	c0 = base.B2i32(uint32(H) <= uint32(j))
	if uint32(H) <= uint32(j) {
		as = G
		bM = j
		bN = c0
		aZ = o
		a0 = k
		aj = cZ
		aD = p
		aE = ag
		goto i
	}
	n = j
	cK = c0
	cL = o
	cM = k
	ah = cZ
	cN = p
	goto F
U:
	eW = *(*int32)(unsafe.Add(a, _consts[92]))
	aY = eW
	goto V
W:
	m.StepsLeft = b - 1
	Fn3987(m, aY, 16862454, 0)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		K = aY
		L = bL
		N = j
		O = ac
		P = o
		Q = k
		R = H
		S = e
		T = ah
		U = p
		V = i
		W = ag
		X = 3
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	e1 = *(*int32)(unsafe.Add(a, _consts[97]))
	e2 = *(*int32)(unsafe.Add(a, _consts[75]))
	a1 = e2
	aF = e1
	goto aa
ab:
	m.StepsLeft = b - 1
	e4 = Fn7521(m, a1, 0, aj, aF)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		K = as
		L = a1
		N = aF
		O = ac
		P = aZ
		Q = a0
		R = H
		S = e
		T = aj
		U = aD
		V = i
		W = aE
		X = 4
		goto b
	}
	s = e4
	goto ac
ad:
	c1 = s + 16
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if e7&32 != 0 {
		goto ba
	}
	a2 = ac
bb:
	e9 = *(*int32)(unsafe.Add(a, uint32(as+12)))
	c2 = a2 + e9
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if fa&32 != 0 {
		goto bc
	}
	bO = c1
bd:
	fc = 34
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(fc)
	c3 = bO + 1
	a3 = base.B2i32(uint32(c2) <= uint32(a2))
	bP = c3
	bQ = a2
	Y = aj + c3
	t = c2
	goto ae
ba:
	e8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a2 = e8
	goto bb
bc:
	fb = *(*int32)(unsafe.Add(a, uint32(c1)))
	bO = fb
	goto bd
af:
	if a3 != 0 {
		dN = a3
		aM = bP
		cg = aF
		ch = bQ
		ci = aj
		cj = aD
		ck = aE
		goto aK
	}
	ak = e + 20
	goto ag
ai:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	J = c7 - 7
	f = c7
	g = d + 1
	goto aj
ak:
	switch J {
	case 0:
		goto be
	case 1:
		goto bf
	case 2:
		goto bg
	case 3:
		goto bh
	case 4:
		goto bi
	case 5:
		goto bj
	case 6:
		goto bk
	default:
	case 20:
		goto bl
	case 27, 85:
		goto bm
	case 28:
		goto bn
	}
	bU = c + 1
	da = base.B2i32(uint32((f-127)&255) < 161)
	if da == 0 {
		goto bo
	}
	fu = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(fu)
	h = bU
	aG = base.B2i32(i != 1)
	goto al
bl:
	ft = 25948
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ft)
	B = J
	C = f
	D = d
	w = g
	E = A
	F = c + 2
	goto a
be:
	fs = 24924
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(fs)
	B = J
	C = f
	D = d
	w = g
	E = A
	F = c + 2
	goto a
bf:
	fr = 25180
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(fr)
	B = J
	C = f
	D = d
	w = g
	E = A
	F = c + 2
	goto a
bi:
	fq = 30300
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(fq)
	B = J
	C = f
	D = d
	w = g
	E = A
	F = c + 2
	goto a
bj:
	fp = 26204
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(fp)
	B = J
	C = f
	D = d
	w = g
	E = A
	F = c + 2
	goto a
bg:
	fo = 29788
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(fo)
	B = J
	C = f
	D = d
	w = g
	E = A
	F = c + 2
	goto a
bk:
	fn = 29276
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(fn)
	B = J
	C = f
	D = d
	w = g
	E = A
	F = c + 2
	goto a
bh:
	fm = 28252
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(fm)
	B = J
	C = f
	D = d
	w = g
	E = A
	F = c + 2
	goto a
bn:
	fh = base.B2i32(uint32(t) <= uint32(g))
	if uint32(t) <= uint32(g) {
		bS = fh
		a4 = c
		bT = d
		goto m
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	fi = base.B2i32(ae == 36)
	if ae == 36 {
		bR = fi
		goto n
	}
	fj = base.B2i32(ae == 123)
	if ae == 123 {
		bR = fj
		goto n
	}
	c9 = base.B2i32(ae != 64)
	if ae != 64 {
		bS = c9
		a4 = c
		bT = ae
		goto m
	}
	bR = c9
n:
	fk = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(fk)
	bS = bR
	a4 = c + 1
	bT = ae
m:
	fl = 35
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(fl)
	B = bS
	C = f
	D = bT
	w = g
	E = A
	F = a4 + 1
	goto a
bm:
	fg = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(fg)
	c8 = c + 1
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(f)
	B = c8
	C = f
	D = d
	w = g
	E = A
	F = c + 2
	goto a
bo:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f)
	B = bU
	C = f
	D = d
	w = g
	E = da
	F = bU
	goto a
am:
	db = fv
	goto an
ao:
	m.StepsLeft = b - 1
	fx = Fn3603(m, d, t, e)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		K = h
		L = c
		N = f
		O = d
		P = Y
		Q = t
		R = s
		S = e
		T = g
		U = aG
		V = i
		W = ak
		X = 5
		goto b
	}
	af = fx
	goto ap
aq:
	if af-1 <= 0 {
		aK = c
		be = f
		bf = g
		bg = af
		goto j
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ak)))
	a5 = fA
	goto ar
as:
	m.StepsLeft = b - 1
	fC = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, d, t, e)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		K = h
		L = a5
		N = f
		O = d
		P = Y
		Q = t
		R = s
		S = e
		T = g
		U = af
		V = i
		W = ak
		X = 6
		goto b
	}
	a6 = fC
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(Z)+32)) = a6
	if a6 < 65536 {
		goto bp
	}
	dc = 16777324
bq:
	a7 = dc
	aH = Y - h
	aI = Z + 32
	goto av
bp:
	dc = 16915033
	goto bq
aw:
	bV = 0
	fG = m.G1
	if fG == 2 {
		goto br
	}
	al = h
	a8 = aH
	bW = a7
	a9 = aI
	dd = bV
	de = bV
bs:
	fR = m.G1
	if fR == 2 {
		goto bt
	}
	df = bV
bu:
	fY = m.G1
	if fY == 0 {
		goto bv
	}
	ba = dd
	u = de
bw:
	f0 = m.G1
	if f0 == 0 {
		goto bx
	}
	bY = a8
	bZ = ba
by:
	f2 = m.G1
	dk = 0
	if base.B2i32(f2 == dk)|base.B2i32(df == dk) != 0 {
		goto bz
	}
	b0 = bZ
bA:
	f5 = m.G1
	if f5 == 0 {
		goto bB
	}
bC:
	b1 = b0
o:
	f8 = m.G1
	if f8 == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gi = m.G1
	if gi == 1 {
		K = h
		L = a7
		N = aH
		O = d
		P = Y
		Q = t
		R = s
		S = e
		T = aI
		U = af
		V = i
		W = ak
		X = 7
		goto b
	}
	dm = dl
	goto ax
br:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 24
	fK = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(at)))
	fM = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(at)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(at)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(at)+20))
	al = fL
	a8 = fM
	bW = fN
	a9 = fO
	dd = fQ
	de = fP
	goto bs
bE:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(au))) = al
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = bZ
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 24
	dl = 0
	goto p
bt:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	df = fX
	goto bu
bv:
	fZ = m.G0
	dg = fZ - 32
	m.G0 = dg
	ba = base.B2i32(al == 0)
	u = dg
	goto bw
bx:
	if ba == 0 {
		goto bF
	}
	di = ba
bG:
	*(*int32)(unsafe.Add(a, uint32(u))) = a9
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = al
	f1 = 520
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(f1)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 4149
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = dj
	if al != 0 {
		goto bH
	}
	bX = dj
bI:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bX
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bX
	bY = u + 4
	bZ = di
	goto by
bF:
	dh = -1
	if a8 <= 0 {
		b1 = dh
		goto o
	}
	di = dh
	goto bG
bH:
	bX = a8 - 1
	goto bI
bz:
	m.StepsLeft = b - 1
	f3 = Fn7437(m, bY, bW, a9)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		goto bE
	}
	b0 = f3
	goto bA
bB:
	if al == 0 {
		b1 = b0
		goto o
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f7 = 0
	*(*uint8)(unsafe.Add(a, uint32(f6))) = uint8(f7)
	goto bC
bD:
	m.G0 = u + 32
	dl = b1
	goto p
ay:
	if h&3 == 0 {
		av = h
		goto f
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if gk == 0 {
		goto bJ
	}
	bb = h + 1
	if bb&3 == 0 {
		av = bb
		goto f
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if gl == 0 {
		aJ = bb
		goto g
	}
	bc = h + 2
	if bc&3 == 0 {
		av = bc
		goto f
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if gm == 0 {
		aJ = bc
		goto g
	}
	dn = 3
	bd = h + dn
	if bd&dn == 0 {
		av = bd
		goto f
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if gn == 0 {
		aJ = bd
		goto g
	}
	b2 = h + 4
	if b2&3 != 0 {
		aJ = b2
		goto g
	}
	av = b2
f:
	do = av - 5
	dp = av - 4
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = 4
	dr = do + dq
	b3 = dp + dq
	ds = *(*int32)(unsafe.Add(a, uint32(b3)))
	dt = -2139062144
	if (16843008-ds|ds)&dt == dt {
		do = dr
		dp = b3
		goto bK
	}
	du = dr
	b4 = b3
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = 1
	dw = du + dv
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if gp != 0 {
		du = dw
		b4 = b4 + dv
		goto bL
	}
	aJ = dw
g:
	dx = aJ - h
bM:
	dK = h
	cc = dx + h
	cd = aH
	ce = aI
	cf = af
	aL = d + af
	goto aH
bJ:
	dx = 0
	goto bM
az:
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = be
	bh = Z + 16
	bi = Y - h
	goto aA
aB:
	b5 = 0
	gs = m.G1
	if gs == 2 {
		goto bN
	}
	am = h
	bj = bi
	b6 = 16915047
	bk = bh
	dy = b5
	dz = b5
bO:
	gD = m.G1
	if gD == 2 {
		goto bP
	}
	dA = b5
bQ:
	gK = m.G1
	if gK == 0 {
		goto bR
	}
	bl = dy
	v = dz
bS:
	gM = m.G1
	if gM == 0 {
		goto bT
	}
	b8 = bj
	b9 = bl
bU:
	gO = m.G1
	dF = 0
	if base.B2i32(gO == dF)|base.B2i32(dA == dF) != 0 {
		goto bV
	}
	ca = b9
bW:
	gR = m.G1
	if gR == 0 {
		goto bX
	}
bY:
	cb = ca
q:
	gU = m.G1
	if gU == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	g4 = m.G1
	if g4 == 1 {
		K = h
		L = aK
		N = bh
		O = bi
		P = Y
		Q = t
		R = s
		S = e
		T = bf
		U = bg
		V = i
		W = ak
		X = 8
		goto b
	}
	dH = dG
	goto aC
bN:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 24
	gw = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(aw)))
	gy = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	gC = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	am = gx
	bj = gy
	b6 = gz
	bk = gA
	dy = gC
	dz = gB
	goto bO
b0:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = 0
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = am
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = b9
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 24
	dG = 0
	goto r
bP:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	dA = gJ
	goto bQ
bR:
	gL = m.G0
	dB = gL - 32
	m.G0 = dB
	bl = base.B2i32(am == 0)
	v = dB
	goto bS
bT:
	if bl == 0 {
		goto b1
	}
	dD = bl
b2:
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = am
	gN = 520
	*(*uint16)(unsafe.Add(a, uint32(v)+12)) = uint16(gN)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 4149
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = dE
	if am != 0 {
		goto b3
	}
	b7 = dE
b4:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = b7
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b7
	b8 = v + 4
	b9 = dD
	goto bU
b1:
	dC = -1
	if bj <= 0 {
		cb = dC
		goto q
	}
	dD = dC
	goto b2
b3:
	b7 = bj - 1
	goto b4
bV:
	m.StepsLeft = b - 1
	gP = Fn7437(m, b8, b6, bk)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		goto b0
	}
	ca = gP
	goto bW
bX:
	if am == 0 {
		cb = ca
		goto q
	}
	gS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gT = 0
	*(*uint8)(unsafe.Add(a, uint32(gS))) = uint8(gT)
	goto bY
bZ:
	m.G0 = v + 32
	dG = cb
	goto r
aD:
	dI = aK
	goto aE
aF:
	dJ = D
	goto aG
aI:
	dL = base.B2i32(uint32(aL) < uint32(t))
	if uint32(aL) < uint32(t) {
		c4 = dL
		c = cc
		c5 = cd
		d = aL
		c6 = ce
		A = cf
		goto ah
	}
	dM = dL
	goto aJ
aL:
	g9 = 34
	*(*uint16)(unsafe.Add(a, uint32(aM))) = uint16(g9)
	ha = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bm = base.B2i32(ha != 1)
	goto aM
aN:
	if bm == 0 {
		goto b5
	}
b6:
	hd = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = hd
	dO = aM + 1
	bn = Y - dO
	bo = dO
	goto aO
b5:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(e+71))))
	if hc&1 == 0 {
		dY = bm
		dZ = ch
		cp = i
		goto aT
	}
	goto b6
aP:
	cl = 0
	hf = m.G1
	if hf == 2 {
		goto b7
	}
	an = bo
	bp = bn
	cm = 18081856
	bq = Z
	dP = cl
	dQ = cl
b8:
	hq = m.G1
	if hq == 2 {
		goto b9
	}
	dR = cl
ca:
	hx = m.G1
	if hx == 0 {
		goto cb
	}
	br = dP
	x = dQ
cc:
	hz = m.G1
	if hz == 0 {
		goto cd
	}
	co = bp
	dV = br
ce:
	hB = m.G1
	dW = 0
	if base.B2i32(hB == dW)|base.B2i32(dR == dW) != 0 {
		goto cf
	}
cg:
	hE = m.G1
	if hE == 0 {
		goto ch
	}
h:
	hH = m.G1
	if hH == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hR = m.G1
	if hR == 1 {
		K = bn
		L = aM
		N = cg
		O = bo
		P = Y
		Q = t
		R = s
		S = e
		T = ci
		U = cj
		V = i
		W = ck
		X = 9
		goto b
	}
	goto aQ
b7:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 24
	hj = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = *(*int32)(unsafe.Add(a, uint32(ay)))
	hl = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	hp = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	an = hk
	bp = hl
	cm = hm
	bq = hn
	dP = hp
	dQ = ho
	goto b8
cj:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = 0
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 4
	hN = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(az))) = an
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = dV
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 24
	goto s
b9:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	dR = hw
	goto ca
cb:
	hy = m.G0
	dS = hy - 32
	m.G0 = dS
	br = base.B2i32(an == 0)
	x = dS
	goto cc
cd:
	if br == 0 {
		goto ck
	}
	dT = br
cl:
	*(*int32)(unsafe.Add(a, uint32(x))) = bq
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = an
	hA = 520
	*(*uint16)(unsafe.Add(a, uint32(x)+12)) = uint16(hA)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 4149
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = dU
	if an != 0 {
		goto cm
	}
	cn = dU
cn:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cn
	co = x + 4
	dV = dT
	goto ce
ck:
	if bp <= 0 {
		goto h
	}
	dT = -1
	goto cl
cm:
	cn = bp - 1
	goto cn
cf:
	m.StepsLeft = b - 1
	hC = Fn7437(m, co, cm, bq)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		goto cj
	}
	goto cg
ch:
	if an == 0 {
		goto h
	}
	hF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hG = 0
	*(*uint8)(unsafe.Add(a, uint32(hF))) = uint8(hG)
	goto h
ci:
	m.G0 = x + 32
	goto s
aR:
	dX = i
	goto aS
aU:
	m.StepsLeft = b - 1
	hU = Fn3591(m, s, cp)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		K = dY
		L = aM
		N = cg
		O = dZ
		P = Y
		Q = t
		R = s
		S = e
		T = ci
		U = cj
		V = cp
		W = ck
		X = 10
		goto b
	}
	goto aV
aW:
	hX = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = hX&-3145729 | 1048576
	m.G0 = Z + 48
	m.StepsLeft = b
	return s
}
func Fn8249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, g1, g2, g3, g4, g5, U, g6, g7, g8, g9, ha, hb, hc, aF, aG int32
	var y, z, ee, ef, A, hd, he, hf, hg, hh, hi, hj, c, hk, hl, eg int32
	var bh, B, hm, bi, I, hn, aH, ho, aI, bj, hp, hq, eh, hr, hs, ei int32
	var C, ht, hu, ej, bk, hv, hw, hx, hy, hz, hA, ek, hB, hC, bl, cq int32
	var hD, hE, hF, hG, hH, hI, hJ, hK, el, hL, hM, em, hN, hO, hP, hQ int32
	var hR, hS, hT, en, hU, hV, hW, eo, ep, hX, bm, hY, eq, hZ, h0, h1 int32
	var h2, h3, cr, h4, h5, h6, bn, cs, er, h7, h8, h9, ia, ib, ic, id int32
	var es, ie, ig, ct, ih, et, ii, ij, eu, ik, il, im, in, io, ip, iq int32
	var cu, ir, is, it, ev, iu, ew, aJ, aK, d, iv, aL, iw, ix, iy, iz int32
	var iA, aM, iB, iC, iD, iE, iF, J, aN, aO, ex, ey, iG, iH, iI, iJ int32
	var iK, iL, iM, bo, iN, iO, ez, at, aP, iP, iQ, eA, eB, cv, aQ, aR int32
	var iR, bp, cw, cx, iS, eC, iT, iU, eD, iV, eE, iW, bq, iX, aS, aT int32
	var aU, iY, eF, iZ, i0, eG, eH, eI, i1, i2, i3, cy, i4, i5, i6, cz int32
	var cA, cB, cC, i7, i8, i9, ja, jb, jc, aV, jd, je, jf, eJ, jg, o int32
	var jh, br, ji, eK, eL, cD, jj, eM, jk, jl, jm, jn, jo, cE, jp, eN int32
	var jq, jr, js, jt, ju, jv, jw, eO, jx, eP, jy, bs, jz, eQ, eR, jA int32
	var jB, K, jC, eS, eT, eU, jD, eV, jE, jF, jG, jH, jI, jJ, jK, cF int32
	var jL, jM, jN, cG, jO, cH, jP, eW, jQ, eX, af, jR, bt, jS, cI, eY int32
	var bu, bv, eZ, e0, e1, e2, e3, cJ, cK, cL, jT, cM, jU, jV, jW, jX int32
	var jY, bw, jZ, j0, j1, j2, t, V, e4, e5, j3, j4, j5, j6, j7, j8 int32
	var j9, aW, ka, kb, cN, bx, by, kc, e6, e7, e8, cO, kd, e9, ke, kf int32
	var cP, kg, D, bz, kh, aX, ki, kj, bA, kk, cQ, kl, km, cR, kn, ag int32
	var ko, kp, kq, cS, kr, ks, kt, fa, cT, ku, bB, bC, bD, bE, kv, kw int32
	var kx, ky, kz, kA, bF, kB, kC, kD, fb, kE, fc, fd, ah, E, u, kF int32
	var cU, kG, kH, fe, kI, kJ, p, ff, fg, kK, fh, fi, fj, q, cV, kL int32
	var cW, kM, kN, kO, kP, kQ, cX, kR, kS, kT, bG, au, fk, kU, kV, kW int32
	var kX, kY, kZ, k0, fl, k1, k2, fm, av, k3, fn, k4, k5, W, k6, fo int32
	var fp, k7, k8, cY, fq, bH, cZ, aY, c0, fr, fs, k9, c1, la, ft, c2 int32
	var lb, lc, ld, le, lf, lg, c3, lh, li, lj, fu, lk, bI, ll, lm, bJ int32
	var ln, aZ, lo, lp, lq, lr, ls, L, lt, lu, lv, lw, lx, ly, lz, lA int32
	var lB, a0, c4, c5, c6, c7, c8, fv, c9, da, lC, lD, lE, lF, lG, lH int32
	var lI, db, lJ, lK, dc, X, lL, fw, lM, lN, dd, lO, fx, fy, ai, fz int32
	var de, df, dg, lP, lQ, dh, di, dj, bK, dk, dl, lR, lS, fA, lT, fB int32
	var lU, fC, fD, fE, fF, lV, lW, lX, lY, lZ, l3, N, l4, l5, l6, fG int32
	var l7, aw, l8, aj, fH, l9, fI, F, O, P, ma, a1, ak, al, mb, bL int32
	var mc, fJ, fK, dm, md, fL, me, mf, mg, mh, mi, dn, mj, fM, mk, ml int32
	var mm, mn, mo, mp, mq, fN, mr, fO, ms, bM, mt, fP, fQ, mu, mv, Q int32
	var mw, fR, fS, fT, mx, fU, my, mz, mA, mB, mC, mD, mE, do, mF, mG int32
	var mH, dp, mI, dq, mJ, fV, mK, fW, a2, mL, bN, mM, mN, mO, mP, mQ int32
	var bO, mR, mS, mT, mU, r, ax, fX, bP, mV, mW, mX, mY, mZ, m0, m1 int32
	var bQ, m2, m3, fY, dr, a3, m4, a4, ds, dt, a5, bR, fZ, f0, f1, ay int32
	var m5, m6, m7, f2, m8, m9, du, na, a6, nb, nc, dv, nd, ne, f3, bS int32
	var a7, nf, f4, f5, ng, nh, ni, dw, dx, dy, nj, nk, nl, nm, nn, no int32
	var bT, np, nq, nr, f6, ns, n, nt, f7, bU, R, nu, dz, a8, f8, f9 int32
	var ga, gb, dA, dB, nv, dC, nw, nx, ny, nz, nA, bV, nB, nC, nD, nE int32
	var v, Y, gc, gd, nF, nG, nH, nI, nJ, nK, nL, a9, nM, nN, dD, bW int32
	var bX, nO, ge, gf, gg, dE, nP, gh, nQ, nR, dF, nS, G, bY, nT, ba int32
	var nU, nV, bZ, nW, dG, nX, nY, dH, nZ, am, n0, n1, n2, dI, n3, n4 int32
	var n5, gi, dJ, n6, b0, b1, b2, b3, n7, n8, n9, oa, ob, oc, b4, od int32
	var oe, of, gj, og, gk, gl, w, oh, oi, oj, ok, az, S, bb, ol, gm int32
	var b5, om, gn, gp, gq, b6, on, oo, op, dK, oq, Z, b7, or, b8, os int32
	var gr, ot, ou, b9, ov, ow, ox, gs, dL, ca, oy, gt, gu, gv, dM, oz int32
	var oA, cb, oB, oC, oD, dN, oE, cc, dO, dP, dQ, dR, dS, oF, gw, oG int32
	var oH, gx, dT, dU, dV, dW, dX, oI, oJ, cd, oK, oL, oM, dY, an, aA int32
	var aB, s, ao, oN, ce, oO, gy, dZ, gz, d0, gA, cf, cg, oP, d1, oQ int32
	var oR, oS, oT, oU, d2, oV, oW, oX, bc, gB, gC, oY, oZ, o0, o1, o2 int32
	var o3, o4, gD, o5, gE, o6, ch, ci, o7, gF, d3, o8, o9, ap, pa, d4 int32
	var gG, pb, gH, gI, pc, pd, pe, pf, pg, ph, d5, pi, pj, pk, gJ, pl int32
	var d6, pm, gK, aq, pn, cj, po, gL, gM, gN, d7, pp, pq, pr, d8, ps int32
	var bd, pt, pu, gO, pv, pw, gP, aC, ck, px, py, d9, pz, gQ, pA, pB int32
	var gR, gS, pC, e, f, g, h, i, j, k, pD, pE, pF, pG, pH, pI int32
	var aa, pJ, pK, pL int32
	var pM, ab, gT, cl, cm, be, pN, pO, ar, gU, gV, ac, ea, H, bf, cn int64
	var gW, co, gX, T, gY, ad, cp, bg, pP, pQ, as, gZ, g0, ae, eb, x int64
	var ec, ed, aD, l int64
	aE = 0
	g1 = m.G1
	if g1 == 2 {
		goto R
	}
	aF = l0
	aG = l1
	y = l2
	z = aE
	ee = aE
	ef = aE
	A = aE
	ab = 0
S:
	hd = m.G1
	if hd == 2 {
		goto T
	}
	c = aE
U:
	hk = m.G1
	if hk == 0 {
		goto V
	}
	bh = ee
	B = ef
W:
	hm = m.G1
	if hm == 0 {
		goto X
	}
	bi = aF
	I = bh
Y:
	hn = m.G1
	if hn == 0 {
		goto Z
	}
	aI = bi
	bj = aG
aa:
	hp = m.G1
	if hp|bj == 0 {
		C = aI >> 1
		goto ab
	}
	hq = m.G1
	eh = 0
	if base.B2i32(hq == eh)|base.B2i32(c == eh) != 0 {
		goto ac
	}
	ei = aI
ad:
	C = ei
ab:
	ht = m.G1
	if ht == 0 {
		goto ae
	}
	bk = bj
af:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(c == 1) != 0 {
		goto ag
	}
	bm = C
ah:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(c == 2) != 0 {
		goto ai
	}
	ew = I
aj:
	aJ = bm
	aK = bk
	d = ew
g:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(c == 3) != 0 {
		goto ak
	}
	o = aK
al:
	jh = m.G1
	if jh == 0 {
		goto am
	}
	br = aJ
	cl = ab
an:
	ji = m.G1
	if ji == 0 {
		goto ao
	}
	cD = br
	be = cl
ap:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(c == 4) != 0 {
		goto aq
	}
	cH = cD
ar:
	jP = m.G1
	if jP == 0 {
		af = cH
		H = be
		goto w
	}
	eW = cH
	ea = be
as:
	jQ = m.G1
	if jQ != 0 {
		goto at
	}
	eX = base.I32_wrap_i64(ea)
au:
	af = eX
	H = ea
w:
	jR = m.G1
	if jR != 0 {
		goto av
	}
	bt = base.B2i32(af&1 == 0)
aw:
	jS = m.G1
	if jS == 0 {
		goto ax
	}
	cJ = bt
	cK = z
	cL = A
ay:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(c == 5) != 0 {
		goto az
	}
	fc = af
aA:
	fd = cJ
	ah = cK
	E = cL
	u = fc
aB:
	kF = m.G1
	if kF != 0 {
		goto aC
	}
	cU = base.B2i32(u == 0)
aD:
	kG = m.G1
	if kG == 0 {
		goto aE
	}
	q = u
	cV = cU
aF:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(c == 6) != 0 {
		goto aG
	}
	bI = cV
aH:
	ll = m.G1
	if ll == 0 {
		goto aI
	}
	bJ = bI
	bf = H
aJ:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(c == 7) != 0 {
		goto aK
	}
	aw = bJ
aL:
	l8 = m.G1
	if l8 == 0 {
		goto aM
	}
	F = q
	O = aw
	P = E
	T = bf
b:
	ma = m.G1
	if ma != 0 {
		goto aN
	}
	gY = base.I64_extend_i32_u(F)
aO:
	a1 = F
	ak = O
	al = P
	ad = gY
c:
	mb = m.G1
	if mb != 0 {
		goto aP
	}
	bL = base.B2i32(ad&1 == 0)
aQ:
	mc = m.G1
	if mc == 0 {
		goto aR
	}
	dm = bL
	bg = ad
aS:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(c == 8) != 0 {
		goto aT
	}
	dq = dm
aU:
	mJ = m.G1
	if mJ == 0 {
		a2 = dq
		x = bg
		goto x
	}
	fV = dq
	eb = bg
aV:
	mK = m.G1
	if mK != 0 {
		goto aW
	}
	fW = base.I32_wrap_i64(eb)
aX:
	a2 = fW
	x = eb
x:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(c == 9) != 0 {
		goto aY
	}
	n = ak
aZ:
	nt = m.G1
	if nt == 0 {
		goto a0
	}
	bU = a2
	R = al
a1:
	nu = m.G1
	if nu == 0 {
		goto a2
	}
	dA = bU
	dB = ah
a3:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(c == 10) != 0 {
		goto a4
	}
	gk = dA
a5:
	gl = dB
	w = gk
a6:
	oh = m.G1
	if oh == 0 {
		goto a7
	}
	S = w
	bb = gl
a8:
	ol = m.G1
	if ol == 0 {
		goto a9
	}
	b5 = bb
ba:
	om = m.G1
	if om == 0 {
		goto bb
	}
	b6 = b5
bc:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(c == 11) != 0 {
		goto bd
	}
	dK = S
be:
	oq = m.G1
	if oq == 0 {
		dL = b6
		ca = dK >> 1
		goto bf
	}
	Z = dK
	b7 = b6
h:
	or = m.G1
	if or == 0 {
		goto bg
	}
	b8 = b7
bh:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(c == 12) != 0 {
		goto bi
	}
	b9 = b8
bj:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(c == 13) != 0 {
		goto bk
	}
	gs = Z
bl:
	dL = b9
	ca = gs
bf:
	oy = m.G1
	if oy == 0 {
		goto bm
	}
	gu = ca
bn:
	gv = gu
	dM = dL
bo:
	oz = m.G1
	if oz == 0 {
		goto bp
	}
	cb = gv
bq:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(c == 14) != 0 {
		goto br
	}
	dN = cb
bs:
	oE = m.G1
	if oE == 0 {
		gS = dN
		goto bt
	}
	cc = dN
	dO = o
	dP = n
	dQ = dM
	dR = d
	dS = R
	ec = x
bu:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(c == 15) != 0 {
		goto bv
	}
bw:
	oH = m.G1
	if oH == 0 {
		goto bx
	}
	gx = cc
	dT = dO
	dU = dP
	dV = dQ
	dW = dR
	dX = dS
	ed = ec
by:
	oI = m.G1
	if oI == 0 {
		goto bz
	}
	cd = gx
bA:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(c == 16) != 0 {
		goto bB
	}
bC:
	oM = m.G1
	if oM == 0 {
		goto bD
	}
	dY = cd
	an = dT
	aA = dU
	aB = dV
	s = dW
	ao = dX
	aD = ed
y:
	oN = m.G1
	if oN != 0 {
		goto bE
	}
	ce = base.B2i32(aA&ao == 0)
bF:
	oO = m.G1
	if oO == 0 {
		goto bG
	}
	cf = ce
	cg = aA
bH:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(c == 17) != 0 {
		goto bI
	}
	d6 = cf
bJ:
	pm = m.G1
	if pm == 0 {
		aC = d6
		ck = cg
		goto i
	}
	gK = d6
	aq = cg
bK:
	pn = m.G1
	if pn != 0 {
		goto bL
	}
	cj = base.B2i32(s == 0)
bM:
	po = m.G1
	if po == 0 {
		goto bN
	}
	d7 = cj
bO:
	pp = m.G1
	if base.B2i32(pp == 0)|base.B2i32(c == 18) != 0 {
		goto bP
	}
	d8 = d7
bQ:
	ps = m.G1
	if ps == 0 {
		aC = d8
		ck = aq
		goto i
	}
	bd = d8
j:
	pt = m.G1
	if pt == 0 {
		goto bR
	}
bS:
	pu = m.G1
	if base.B2i32(pu == 0)|base.B2i32(c == 19) != 0 {
		goto bT
	}
	gP = bd
bU:
	aC = gP
	ck = aq
i:
	px = m.G1
	if px == 0 {
		goto bV
	}
	d9 = ck
bW:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(c == 20) != 0 {
		goto bX
	}
	gR = aC
bY:
	gS = gR
bt:
	pC = m.G1
	if pC == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 36
	g5 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = *(*int32)(unsafe.Add(a, uint32(U)))
	g7 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	pM = *(*int64)(unsafe.Add(a, uint32(U)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(U)+20))
	g9 = *(*int32)(unsafe.Add(a, uint32(U)+24))
	ha = *(*int32)(unsafe.Add(a, uint32(U)+28))
	hb = *(*int32)(unsafe.Add(a, uint32(U)+32))
	hc = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aF = g6
	aG = hc
	y = g7
	z = g8
	ee = g9
	ef = ha
	A = hb
	ab = pM
	goto S
a:
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = k
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH + 4
	pI = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = e
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(aa)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(aa)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = j
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL + 36
	m.StepsLeft = b
	return 0
T:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	c = hj
	goto U
V:
	hl = m.G0
	eg = hl - 32
	m.G0 = eg
	bh = base.B2i32(2 <= uint32(aF))
	B = eg
	goto W
X:
	if bh != 0 {
		cc = aF
		dO = aG
		dP = y
		dQ = z
		dR = bh
		dS = A
		ec = ab
		goto bu
	}
	bi = base.B2i32(aF == 0)
	I = 3
	goto Y
Z:
	if bi != 0 {
		aJ = bi
		aK = aG
		d = I
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	ho = base.B2i32(aH == 2)
	if aH == 2 {
		aJ = aH
		aK = ho
		d = I
		goto g
	}
	aI = aH
	bj = base.B2i32(aH&1 == 0)
	goto aa
ac:
	m.StepsLeft = b - 1
	hr = Fn5895(m, aI)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		e = aI
		f = bj
		g = y
		h = z
		i = I
		j = A
		l = ab
		k = 0
		goto a
	}
	ei = hr
	goto ad
ae:
	hu = base.B2i32(C < 0)
	if C < 0 {
		gx = C
		dT = hu
		dU = y
		dV = z
		dW = I
		dX = A
		ed = ab
		goto by
	}
	ej = base.B2i32(C == 0)
	if C == 0 {
		aJ = C
		aK = ej
		d = I
		goto g
	}
	bk = ej
	goto af
ag:
	hw = m.G1
	if hw == 2 {
		goto b0
	}
	bl = 10
	cq = C
b1:
	hD = m.G1
	hE = m.G1
	if hE == 2 {
		goto b2
	}
	el = 0
b3:
	if base.B2i32(hD == 0)|base.B2i32(el == 0) != 0 {
		goto b4
	}
	em = bl
b5:
	hN = m.G1
	if hN == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ep = 1
	hX = m.G1
	if hX == ep {
		e = C
		f = bk
		g = y
		h = z
		i = I
		j = A
		l = ab
		k = ep
		goto a
	}
	bm = eo
	goto ah
b0:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 8
	hA = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = *(*int32)(unsafe.Add(a, uint32(ek)))
	hC = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	bl = hB
	cq = hC
	goto b1
b7:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = 0
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(en))) = bl
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = cq
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 8
	eo = 0
	goto z
b2:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 4
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	el = hK
	goto b3
b4:
	m.StepsLeft = b - 1
	hL = Fn5903(m, bl, cq)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		goto b7
	}
	em = hL
	goto b5
b6:
	eo = em
	goto z
ai:
	eq = 0
	hZ = m.G1
	if hZ == 2 {
		goto b8
	}
	bn = 3
	cs = bm
	er = eq
b9:
	h7 = m.G1
	if h7 == 2 {
		goto ca
	}
	es = eq
cb:
	ie = m.G1
	if ie == 0 {
		goto cc
	}
	ct = er
cd:
	ih = m.G1
	et = 0
	if base.B2i32(ih == et)|base.B2i32(es == et) != 0 {
		goto ce
	}
	eu = bn
cf:
	ik = m.G1
	if ik == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	iu = m.G1
	if iu == 1 {
		e = bm
		f = bk
		g = y
		h = z
		i = I
		j = A
		l = ab
		k = 2
		goto a
	}
	ew = ev
	goto aj
b8:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 12
	h3 = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(cr)))
	h5 = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	bn = h4
	cs = h5
	er = h6
	goto b9
ch:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = 0
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 4
	iq = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = bn
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = ct
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 12
	ev = 0
	goto A
ca:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	es = id
	goto cb
cc:
	ig = *(*int32)(unsafe.Add(a, _consts[98]))
	ct = ig
	goto cd
ce:
	m.StepsLeft = b - 1
	ii = Fn6864(m, ct, bn, cs)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		goto ch
	}
	eu = ii
	goto cf
cg:
	ev = eu
	goto A
ak:
	aL = 0
	iw = m.G1
	if iw == 2 {
		goto ci
	}
	J = y
	aN = aL
	aO = aL
	ex = aL
	ey = aL
cj:
	iG = m.G1
	if iG == 2 {
		goto ck
	}
	bo = aL
cl:
	iN = m.G1
	if iN == 0 {
		goto cm
	}
	at = ex
	aP = ey
cn:
	iP = m.G1
	if iP == 0 {
		goto co
	}
	cv = aN
	aQ = aO
	aR = at
cp:
	iR = m.G1
	if iR == 0 {
		goto cq
	}
	cx = cv
cr:
	iS = m.G1
	eC = 0
	if base.B2i32(iS == eC)|base.B2i32(bo == eC) != 0 {
		goto cs
	}
ct:
	iU = m.G1
	if iU == 0 {
		goto cu
	}
	eD = cx
cv:
	iV = m.G1
	if iV == 0 {
		goto cw
	}
	aS = eD
	aT = aQ
	aU = aR
k:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(bo == 1) != 0 {
		goto cx
	}
cy:
	i0 = m.G1
	if i0 == 0 {
		goto cz
	}
	eG = aS
	eH = aT
	eI = aU
cA:
	i1 = m.G1
	if i1 == 0 {
		goto cB
	}
	cy = eG
cC:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(bo == 2) != 0 {
		goto cD
	}
cE:
	i6 = m.G1
	if i6 == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	jg = m.G1
	if jg == 1 {
		e = aJ
		f = aK
		g = y
		h = z
		i = d
		j = A
		l = ab
		k = 3
		goto a
	}
	o = eJ
	goto al
ci:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 20
	iA = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(iA)))
	iB = *(*int32)(unsafe.Add(a, uint32(aM)))
	iC = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	iF = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	J = iB
	aN = iC
	aO = iF
	ex = iD
	ey = iE
	goto cj
l:
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = cC
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 4
	jc = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = J
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = cA
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 20
	eJ = 0
	goto B
ck:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 4
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	bo = iM
	goto cl
cm:
	iO = m.G0
	ez = iO - 16
	m.G0 = ez
	at = base.B2i32(J == 0)
	aP = ez
	goto cn
co:
	if at != 0 {
		aS = aN
		aT = aO
		aU = at
		goto k
	}
	if J&3 != 0 {
		aS = aN
		aT = aO
		aU = at
		goto k
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if iQ&31 != 12 {
		aS = aN
		aT = aO
		aU = at
		goto k
	}
	eA = *(*int32)(unsafe.Add(a, uint32(J+16)))
	eB = eA & -2
	cv = eB
	aQ = eA
	aR = eB
	goto cp
cq:
	bp = cv
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bp == 18084560 {
		eD = bp
		goto cv
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bp+52)))
	if cw != 0 {
		bp = cw
		goto cG
	}
	cx = cw
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn4013(m, aR, 18084560)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		cz = cx
		cA = aQ
		cB = aR
		cC = 0
		goto l
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	eE = J + 20
	if aQ&1 == 0 {
		goto cH
	}
	bq = eE
cI:
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(bq+28))))
	if iX&14336 == 6144 {
		eG = bq
		eH = aQ
		eI = aR
		goto cA
	}
	m.G0 = aP + 16
	eJ = bq
	goto B
cH:
	iW = *(*int32)(unsafe.Add(a, uint32(eE)))
	bq = iW
	goto cI
cx:
	m.StepsLeft = b - 1
	Fn4014(m, J, 16877069)
	a = m.M
	b = m.StepsLeft
	eF = 1
	iZ = m.G1
	if iZ == eF {
		cz = aS
		cA = aT
		cB = aU
		cC = eF
		goto l
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	i2 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	i3 = Fn6051(m, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP))) = i3
	cy = i2
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn3987(m, cy, 16995033, aP)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		cz = cy
		cA = eH
		cB = eI
		cC = 2
		goto l
	}
	goto cE
cF:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	gT = *(*int64)(unsafe.Add(a, uint32(o)))
	br = base.B2i32(gT&1 == 0)
	cl = gT
	goto an
ao:
	if br != 0 {
		eW = br
		ea = cl
		goto as
	}
	cm = cl >> 1
	eK = base.B2i32(2147483647 < uint64(cm+1073741824))
	if eK != 0 {
		cD = eK
		be = cm
		goto ap
	}
	eL = 1
	af = base.I32_wrap_i64(cm)<<(uint(eL)%32) | eL
	H = cm
	goto w
aq:
	eM = 0
	jk = m.G1
	if jk == 2 {
		goto cJ
	}
	ar = be
	eN = eM
	gU = 0
cK:
	jq = m.G1
	if jq == 2 {
		goto cL
	}
	eO = eM
cM:
	jx = m.G1
	if jx == 0 {
		goto cN
	}
	bs = eN
	ac = gU
cO:
	jz = m.G1
	eQ = 0
	if base.B2i32(jz == eQ)|base.B2i32(eO == eQ) != 0 {
		goto cP
	}
	K = bs
cQ:
	jC = m.G1
	if jC == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	jO = m.G1
	if jO == 1 {
		e = cD
		f = o
		g = y
		h = z
		i = d
		j = A
		l = be
		k = 4
		goto a
	}
	cH = cG
	goto ar
cJ:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 20
	jo = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(jo)))
	pN = *(*int64)(unsafe.Add(a, uint32(cE)))
	pO = *(*int64)(unsafe.Add(a, uint32(cE)+12))
	jp = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	ar = pN
	eN = jp
	gU = pO
	goto cK
cS:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = 0
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 4
	jK = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int64)(unsafe.Add(a, uint32(cF))) = ar
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(cF)+12)) = ac
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 20
	cG = 0
	goto m
cL:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 4
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	eO = jw
	goto cM
cN:
	if !(uint64(ar+1073741824) <= 2147483647) {
		gV = ar >> 63
		jy = *(*int32)(unsafe.Add(a, _consts[72]))
		bs = jy
		ac = gV ^ ar - gV
		goto cO
	}
	eP = 1
	cG = base.I32_wrap_i64(ar)<<(uint(eP)%32) | eP
	goto m
cP:
	eR = 1
	m.StepsLeft = b - 1
	jA = Fn3246(m, bs, 2, eR)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == eR {
		goto cS
	}
	K = jA
	goto cQ
cR:
	eS = *(*int32)(unsafe.Add(a, uint32(K)))
	if eS&16384 != 0 {
		goto cT
	}
	jD = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*int64)(unsafe.Add(a, uint32(jD))) = ac
	if 4294967296 <= uint64(ac) {
		goto cU
	}
	eV = base.B2i32(base.I32_wrap_i64(ac) != 0)
cV:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = eV
cW:
	if ar < 0 {
		goto cX
	}
cY:
	cG = K
	goto m
cT:
	*(*int64)(unsafe.Add(a, uint32(K+12))) = ac
	if base.I32_wrap_i64(ac) != 0 {
		goto cZ
	}
	eT = 0
c0:
	if 4294967296 <= uint64(ac) {
		goto c1
	}
	eU = eT
c2:
	*(*int32)(unsafe.Add(a, uint32(K))) = eS&-16744449 | eU
	goto cW
cZ:
	eT = 32768
	goto c0
c1:
	eU = 65536
	goto c2
cU:
	eV = 2
	goto cV
cX:
	jE = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = jE & -8193
	goto cY
at:
	eX = eW
	goto au
av:
	bt = y
	goto aw
ax:
	if bt != 0 {
		e1 = bt
		e2 = z
		e3 = A
		goto C
	}
	cI = af >> 1
	eY = 1000000000
	bu = base.I32_div_s(cI, eY)
	bv = bu * eY
	eZ = base.B2i32(cI != bv)
	if cI != bv {
		e1 = eZ
		e2 = bv
		e3 = bu
		goto C
	}
	e0 = 1
	fd = eZ
	ah = bv
	E = bu
	u = bu<<(uint(e0)%32) | e0
	goto aB
C:
	cJ = e1
	cK = e2
	cL = e3
	goto ay
az:
	cM = 0
	jU = m.G1
	if jU == 2 {
		goto c3
	}
	t = af
	V = 2000000001
	e4 = cM
	e5 = cM
c4:
	j3 = m.G1
	if j3 == 2 {
		goto c5
	}
	aW = cM
c6:
	ka = m.G1
	if ka == 0 {
		goto c7
	}
	bx = e4
	by = e5
c8:
	kc = m.G1
	if kc == 0 {
		goto c9
	}
	cO = bx
da:
	kd = m.G1
	e9 = 0
	if base.B2i32(kd == e9)|base.B2i32(aW == e9) != 0 {
		goto db
	}
	cP = V
dc:
	kg = m.G1
	if kg == 0 {
		cT = cP
		goto D
	}
	D = cP
	bz = cO
n:
	kh = m.G1
	if kh != 0 {
		goto dd
	}
	aX = base.B2i32(D == 0)
de:
	ki = m.G1
	if ki == 0 {
		goto df
	}
	bA = D
dg:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(aW == 1) != 0 {
		goto dh
	}
	cR = bA
di:
	kn = m.G1
	if kn == 0 {
		cT = cR
		goto D
	}
	ag = cR
o:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(aW == 2) != 0 {
		goto dj
	}
	cS = t
dk:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(aW == 3) != 0 {
		goto dl
	}
	fa = ag
dm:
	cT = fa
D:
	ku = m.G1
	if ku == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	kE = m.G1
	if kE == 1 {
		e = af
		f = o
		g = cJ
		h = cK
		i = d
		j = cL
		l = H
		k = 5
		goto a
	}
	fc = fb
	goto aA
c3:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 16
	jY = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(jY)))
	jZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	j0 = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	j1 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	j2 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	t = jZ
	V = j2
	e4 = j0
	e5 = j1
	goto c4
d:
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = bE
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 4
	kA = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bB
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = by
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 16
	fb = 0
	goto E
c5:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	aW = j9
	goto c6
c7:
	kb = m.G0
	cN = kb - 16
	m.G0 = cN
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = V
	bx = base.B2i32(t == 0)
	by = cN
	goto c8
c9:
	if bx != 0 {
		D = V
		bz = bx
		goto n
	}
	e6 = t & 3
	if e6 != 0 {
		D = V
		bz = e6
		goto n
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(t)))
	e8 = base.B2i32(e7&31 != 14)
	if e7&31 != 14 {
		D = V
		bz = e8
		goto n
	}
	cO = e8
	goto da
db:
	m.StepsLeft = b - 1
	ke = Fn3499(m, t, V)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		bB = t
		bC = V
		bD = cO
		bE = 0
		goto d
	}
	cP = ke
	goto dc
dd:
	aX = bz
	goto de
df:
	if aX != 0 {
		ag = D
		goto o
	}
	if D&3 != 0 {
		ag = D
		goto o
	}
	kj = *(*int32)(unsafe.Add(a, uint32(D)))
	if kj&31 != 4 {
		ag = D
		goto o
	}
	bA = by + 12
	goto dg
dh:
	cQ = 1
	m.StepsLeft = b - 1
	kl = Fn8706(m, t, 3729, cQ, bA)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == cQ {
		bB = t
		bC = bA
		bD = aX
		bE = cQ
		goto d
	}
	cR = kl
	goto di
dj:
	m.StepsLeft = b - 1
	kp = Fn6086(m, t, 15, 16851685, 16831903)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		bB = t
		bC = ag
		bD = aX
		bE = 2
		goto d
	}
	cS = kp
	goto dk
dl:
	m.StepsLeft = b - 1
	ks = Fn6873(m, cS, ag)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		bB = cS
		bC = ag
		bD = aX
		bE = 3
		goto d
	}
	fa = ks
	goto dm
dn:
	m.G0 = by + 16
	fb = cT
	goto E
aC:
	cU = fd
	goto aD
aE:
	if cU != 0 {
		p = u
		goto p
	}
	if u&3 != 0 {
		p = u
		goto p
	}
	kH = *(*int32)(unsafe.Add(a, uint32(u)))
	if kH&31 != 15 {
		p = u
		goto p
	}
	fe = *(*int32)(unsafe.Add(a, uint32(u+16)))
	kI = base.B2i32(fe != 3)
	if fe != 3 {
		F = u
		O = kI
		P = E
		T = H
		goto b
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(u+12)))
	p = kJ
p:
	ff = 0
	fg = base.B2i32(p&1 == ff)
	if fg == ff {
		goto do
	}
	kK = base.B2i32(p == 0)
	if p == 0 {
		F = p
		O = kK
		P = E
		T = H
		goto b
	}
	fh = p & 2
	if fh != 0 {
		F = p
		O = fh
		P = E
		T = H
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(p)))
	fj = base.B2i32(fi&31 != 10)
	if fi&31 != 10 {
		F = p
		O = fj
		P = E
		T = H
		goto b
	}
	q = p
	cV = fj
	goto aF
do:
	a1 = p
	ak = fg
	al = E
	ad = base.I64_extend_i32_s(p)
	goto c
aG:
	cW = 0
	kM = m.G1
	if kM == 2 {
		goto dp
	}
	bG = q
	au = cW
	fk = cW
dq:
	kU = m.G1
	if kU == 2 {
		goto dr
	}
	fl = cW
ds:
	k1 = m.G1
	if k1 == 0 {
		goto dt
	}
	av = fk
du:
	k3 = m.G1
	fn = 0
	if base.B2i32(k3 == fn)|base.B2i32(fl == fn) != 0 {
		goto dv
	}
	W = bG
dw:
	k6 = m.G1
	if k6 == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	lk = m.G1
	if lk == 1 {
		e = q
		f = o
		g = cV
		h = ah
		i = d
		j = E
		l = H
		k = 6
		goto a
	}
	bI = fu
	goto aH
dp:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 12
	kQ = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kR = *(*int32)(unsafe.Add(a, uint32(cX)))
	kS = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	kT = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	bG = kR
	au = kT
	fk = kS
	goto dq
dy:
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = 0
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 4
	lg = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = bG
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = av
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 12
	fu = 0
	goto F
dr:
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX - 4
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	fl = k0
	goto ds
dt:
	k2 = m.G0
	fm = k2 - 16
	m.G0 = fm
	av = fm
	goto du
dv:
	m.StepsLeft = b - 1
	k4 = Fn6092(m, bG)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		goto dy
	}
	W = k4
	goto dw
dx:
	if W&1 != 0 {
		goto dz
	}
	fp = *(*int32)(unsafe.Add(a, uint32(W)))
	if fp&16384 == 0 {
		goto dA
	}
	cY = W + 12
	fq = int32(uint32(fp)>>15) & 511
dB:
	bH = cY
	cZ = fq<<2 + cY
dC:
	aY = cZ
	c0 = bH - cZ
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aY) <= uint32(bH) {
		goto dE
	}
	fr = 4
	fs = aY - fr
	k9 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if k9 == 0 {
		aY = fs
		c0 = c0 + fr
		goto dD
	}
dE:
	if aY == bH {
		goto dF
	}
	la = *(*int32)(unsafe.Add(a, uint32(aY-4)))
	ft = base.I32_clz(la)
	if au != 0 {
		goto dG
	}
dH:
	c2 = 0 - (c0 + int32(uint32(ft)>>3))
G:
	m.G0 = av + 16
	fu = c2
	goto F
dz:
	fo = W >> 31
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = W>>1 ^ fo - fo
	bH = av + 12
	cZ = av + 16
	goto dC
dA:
	k7 = *(*int32)(unsafe.Add(a, uint32(W+16)))
	k8 = *(*int32)(unsafe.Add(a, uint32(W+12)))
	cY = k7
	fq = k8
	goto dB
dF:
	c1 = 0
	if au == c1 {
		c2 = c1
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	c2 = c1
	goto G
dG:
	*(*int32)(unsafe.Add(a, uint32(au))) = ft & 7
	goto dH
aI:
	lm = base.B2i32(8 < uint32(bI))
	if 8 < uint32(bI) {
		F = q
		O = lm
		P = E
		T = H
		goto b
	}
	bJ = B + 24
	bf = 1
	goto aJ
aK:
	aZ = 0
	lo = m.G1
	if lo == 2 {
		goto dI
	}
	a0 = q
	c4 = bJ
	c5 = 1
	c6 = 8
	c7 = aZ
	c8 = 64
	fv = aZ
	c9 = aZ
	da = aZ
dJ:
	lC = m.G1
	if lC == 2 {
		goto dK
	}
	db = aZ
dL:
	lJ = m.G1
	if lJ == 0 {
		goto dM
	}
	X = fv
dN:
	lL = m.G1
	fw = 0
	if base.B2i32(lL == fw)|base.B2i32(db == fw) != 0 {
		goto dO
	}
	dd = a0
dP:
	lO = m.G1
	if lO == 0 {
		goto dQ
	}
	bK = dd
	dk = c9
	dl = da
dR:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(db == 1) != 0 {
		goto dS
	}
	fB = bK
dT:
	lU = m.G1
	if lU == 0 {
		goto dU
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	l7 = m.G1
	if l7 == 1 {
		e = q
		f = o
		g = bJ
		h = ah
		i = d
		j = E
		l = bf
		k = 7
		goto a
	}
	aw = fG
	goto aL
dI:
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr - 36
	ls = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ls)))
	lt = *(*int32)(unsafe.Add(a, uint32(L)))
	lu = *(*int32)(unsafe.Add(a, uint32(L)+8))
	lv = *(*int32)(unsafe.Add(a, uint32(L)+12))
	lw = *(*int32)(unsafe.Add(a, uint32(L)+16))
	lx = *(*int32)(unsafe.Add(a, uint32(L)+20))
	ly = *(*int32)(unsafe.Add(a, uint32(L)+24))
	lz = *(*int32)(unsafe.Add(a, uint32(L)+28))
	lA = *(*int32)(unsafe.Add(a, uint32(L)+32))
	lB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a0 = lt
	c4 = lB
	c5 = lu
	c6 = lv
	c7 = lw
	c8 = lx
	fv = ly
	c9 = lz
	da = lA
	goto dJ
I:
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = fF
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + 4
	l3 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(N))) = fC
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = c6
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = c7
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = c8
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = fD
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = fE
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 + 36
	fG = 0
	goto H
dK:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	db = lI
	goto dL
dM:
	lK = m.G0
	dc = lK - 16
	m.G0 = dc
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = a0
	X = dc
	goto dN
dO:
	m.StepsLeft = b - 1
	lM = Fn6092(m, a0)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		fC = a0
		fD = c9
		fE = da
		fF = 0
		goto I
	}
	dd = lM
	goto dP
dQ:
	fx = X + 12
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = fx
	*(*int32)(unsafe.Add(a, uint32(fx))) = dd
	fy = 1
	ai = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if ai&fy != 0 {
		goto dV
	}
	df = *(*int32)(unsafe.Add(a, uint32(ai)))
	if df&8192 != 0 {
		goto dW
	}
	dg = -1
dX:
	if df&16384 == 0 {
		goto dY
	}
	dh = int32(uint32(df)>>15) & 511
	di = dg
	dj = ai + 12
J:
	bK = dj
	dk = dh
	dl = di
	goto dR
dV:
	fz = 1
	de = ai >> 31
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = ai>>(uint(fz)%32) ^ de - de
	dh = fy
	di = de | fz
	dj = X + 8
	goto J
dW:
	dg = 1
	goto dX
dY:
	lP = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	lQ = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	dh = lP
	di = dg
	dj = lQ
	goto J
dS:
	m.StepsLeft = b - 1
	lS = Fn3266(m, dl, bK, dk, c4, c5, c6, c7, c8)
	a = m.M
	b = m.StepsLeft
	fA = 1
	lT = m.G1
	if lT == fA {
		fC = bK
		fD = dk
		fE = dl
		fF = fA
		goto I
	}
	fB = lS
	goto dT
dU:
	m.G0 = X + 16
	fG = fB
	goto H
aM:
	aj = aw + 1
	switch aj {
	case 0:
		goto dZ
	case 1:
		a1 = q
		ak = aw
		al = aj
		ad = bf
		goto c
	default:
	}
	l9 = base.B2i32(aw != 1)
	if aw != 1 {
		F = q
		O = l9
		P = aj
		T = bf
		goto b
	}
	co = *(*int64)(unsafe.Add(a, uint32(B)+24))
	fI = base.B2i32(4611686018427387903 < uint64(co))
	if 4611686018427387903 < uint64(co) {
		F = q
		O = fI
		P = aj
		T = co
		goto b
	}
	gX = 1
	a1 = q
	ak = fI
	al = aj
	ad = co<<(uint(gX)%64) | gX
	goto c
dZ:
	cn = *(*int64)(unsafe.Add(a, uint32(B)+24))
	fH = base.B2i32(4611686018427387904 < uint64(cn))
	if 4611686018427387904 < uint64(cn) {
		F = q
		O = fH
		P = aj
		T = cn
		goto b
	}
	gW = 1
	a1 = q
	ak = fH
	al = aj
	ad = gW - cn<<(uint(gW)%64)
	goto c
aN:
	gY = T
	goto aO
aP:
	bL = a1
	goto aQ
aR:
	if bL != 0 {
		fV = bL
		eb = ad
		goto aV
	}
	cp = ad >> 1
	fJ = base.B2i32(2147483647 < uint64(cp+1073741824))
	if fJ != 0 {
		dm = fJ
		bg = cp
		goto aS
	}
	fK = 1
	a2 = base.I32_wrap_i64(cp)<<(uint(fK)%32) | fK
	x = cp
	goto x
aT:
	fL = 0
	me = m.G1
	if me == 2 {
		goto d0
	}
	as = bg
	fM = fL
	gZ = 0
d1:
	mk = m.G1
	if mk == 2 {
		goto d2
	}
	fN = fL
d3:
	mr = m.G1
	if mr == 0 {
		goto d4
	}
	bM = fM
	ae = gZ
d5:
	mt = m.G1
	fP = 0
	if base.B2i32(mt == fP)|base.B2i32(fN == fP) != 0 {
		goto d6
	}
	Q = bM
d7:
	mw = m.G1
	if mw == 0 {
		goto d8
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	mI = m.G1
	if mI == 1 {
		e = dm
		f = o
		g = ak
		h = ah
		i = d
		j = al
		l = bg
		k = 8
		goto a
	}
	dq = dp
	goto aU
d0:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 20
	mi = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(mi)))
	pP = *(*int64)(unsafe.Add(a, uint32(dn)))
	pQ = *(*int64)(unsafe.Add(a, uint32(dn)+12))
	mj = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	as = pP
	fM = mj
	gZ = pQ
	goto d1
d9:
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = 0
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD + 4
	mE = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int64)(unsafe.Add(a, uint32(do))) = as
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(do)+12)) = ae
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH + 20
	dp = 0
	goto q
d2:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 4
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	fN = mq
	goto d3
d4:
	if !(uint64(as+1073741824) <= 2147483647) {
		g0 = as >> 63
		ms = *(*int32)(unsafe.Add(a, _consts[72]))
		bM = ms
		ae = g0 ^ as - g0
		goto d5
	}
	fO = 1
	dp = base.I32_wrap_i64(as)<<(uint(fO)%32) | fO
	goto q
d6:
	fQ = 1
	m.StepsLeft = b - 1
	mu = Fn3246(m, bM, 2, fQ)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == fQ {
		goto d9
	}
	Q = mu
	goto d7
d8:
	fR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if fR&16384 != 0 {
		goto ea
	}
	mx = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	*(*int64)(unsafe.Add(a, uint32(mx))) = ae
	if 4294967296 <= uint64(ae) {
		goto eb
	}
	fU = base.B2i32(base.I32_wrap_i64(ae) != 0)
ec:
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = fU
ed:
	if as < 0 {
		goto ee
	}
ef:
	dp = Q
	goto q
ea:
	*(*int64)(unsafe.Add(a, uint32(Q+12))) = ae
	if base.I32_wrap_i64(ae) != 0 {
		goto eg
	}
	fS = 0
eh:
	if 4294967296 <= uint64(ae) {
		goto ei
	}
	fT = fS
ej:
	*(*int32)(unsafe.Add(a, uint32(Q))) = fR&-16744449 | fT
	goto ed
eg:
	fS = 32768
	goto eh
ei:
	fT = 65536
	goto ej
eb:
	fU = 2
	goto ec
ee:
	my = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = my & -8193
	goto ef
aW:
	fW = fV
	goto aX
aY:
	bN = 0
	mM = m.G1
	if mM == 2 {
		goto ek
	}
	r = a2
	ax = d
	fX = bN
	bP = bN
el:
	mV = m.G1
	if mV == 2 {
		goto em
	}
	bQ = bN
en:
	m2 = m.G1
	if m2 == 0 {
		goto eo
	}
	dr = bN
	a3 = fX
ep:
	m4 = m.G1
	if m4 == 0 {
		goto eq
	}
	f1 = dr
	ay = bP
er:
	m5 = m.G1
	if m5 == 0 {
		goto es
	}
et:
	m7 = m.G1
	f2 = 0
	if base.B2i32(m7 == f2)|base.B2i32(bQ == f2) != 0 {
		goto eu
	}
	du = ay
ev:
	na = m.G1
	if na == 0 {
		bS = r
		a7 = du
		goto r
	}
	a6 = du
s:
	nb = m.G1
	if nb == 0 {
		goto ew
	}
ex:
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(bQ == 1) != 0 {
		goto ey
	}
	f3 = a6
ez:
	bS = r
	a7 = f3
r:
	nf = m.G1
	if nf == 0 {
		goto eA
	}
	f4 = bS
	f5 = a7
eB:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(bQ == 2) != 0 {
		goto eC
	}
eD:
	ni = m.G1
	if ni == 0 {
		goto eE
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ns = m.G1
	if ns == 1 {
		e = a2
		f = o
		g = ak
		h = ah
		i = d
		j = al
		l = x
		k = 9
		goto a
	}
	n = f6
	goto aZ
ek:
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP - 16
	mQ = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mR = *(*int32)(unsafe.Add(a, uint32(bO)))
	mS = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	mT = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	mU = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	r = mR
	ax = mS
	fX = mU
	bP = mT
	goto el
t:
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = dy
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 4
	no = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = dw
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = a3
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 16
	f6 = 0
	goto K
em:
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY - 4
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	bQ = m1
	goto en
eo:
	m3 = m.G0
	fY = m3 - 16
	m.G0 = fY
	dr = base.B2i32(ax&1 == 0)
	a3 = fY
	goto ep
eq:
	if dr != 0 {
		f0 = bP
		goto L
	}
	a4 = ax >> 1
	if a4 == 0 {
		f4 = r
		f5 = bP
		goto eB
	}
	ds = 1
	if r&ds == 0 {
		f0 = ds
		goto L
	}
	dt = r >> 1
	if base.B2i32(dt == -1073741824)&base.B2i32(a4 == -1) != 0 {
		bS = dt
		a7 = ds
		goto r
	}
	a5 = base.I32_rem_s(dt, a4)
	if 0 < a4 {
		goto eF
	}
	if a5 <= 0 {
		bR = a5
		goto M
	}
eG:
	bR = a5 + a4
M:
	fZ = 1
	bS = bR
	a7 = bR<<(uint(fZ)%32) | fZ
	goto r
L:
	f1 = base.B2i32(r == 0)
	ay = f0
	goto er
eF:
	if a5 < 0 {
		goto eG
	}
	bR = a5
	goto M
es:
	if f1 != 0 {
		a6 = ay
		goto s
	}
	if r&3 != 0 {
		a6 = ay
		goto s
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if m6&31 != 10 {
		a6 = ay
		goto s
	}
	goto et
eu:
	m.StepsLeft = b - 1
	m8 = Fn3316(m, r, ax)
	a = m.M
	b = m.StepsLeft
	m9 = m.G1
	if m9 == 1 {
		dw = r
		dx = ay
		dy = 0
		goto t
	}
	du = m8
	goto ev
ew:
	*(*int32)(unsafe.Add(a, uint32(a3))) = ax
	goto ex
ey:
	dv = 1
	m.StepsLeft = b - 1
	nd = Fn8619(m, r, 37, dv, a3)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == dv {
		dw = r
		dx = a6
		dy = dv
		goto t
	}
	f3 = nd
	goto ez
eA:
	m.G0 = a3 + 16
	f6 = a7
	goto K
eC:
	m.StepsLeft = b - 1
	Fn5870(m)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		dw = f4
		dx = f5
		dy = 2
		goto t
	}
	goto eD
eE:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	f7 = d & 1
	bU = base.B2i32(f7 == 0)
	R = f7
	goto a1
a2:
	if bU != 0 {
		ga = bU
		gb = ah
		goto N
	}
	dz = 1
	a8 = d >> (uint(dz) % 32)
	f8 = base.I32_div_s(a8, int32(2))
	f9 = base.B2i32(a8 != f8<<(uint(dz)%32))
	if a8 != f8<<(uint(dz)%32) {
		ga = a8
		gb = f9
		goto N
	}
	gl = f9
	w = a8 | 1
	goto a6
N:
	dA = ga
	dB = gb
	goto a3
a4:
	dC = 0
	nw = m.G1
	if nw == 2 {
		goto eH
	}
	v = d
	Y = 5
	gc = dC
	gd = dC
eI:
	nF = m.G1
	if nF == 2 {
		goto eJ
	}
	a9 = dC
eK:
	nM = m.G1
	if nM == 0 {
		goto eL
	}
	bW = gc
	bX = gd
eM:
	nO = m.G1
	if nO == 0 {
		goto eN
	}
	dE = bW
eO:
	nP = m.G1
	gh = 0
	if base.B2i32(nP == gh)|base.B2i32(a9 == gh) != 0 {
		goto eP
	}
	dF = Y
eQ:
	nS = m.G1
	if nS == 0 {
		dJ = dF
		goto O
	}
	G = dF
	bY = dE
u:
	nT = m.G1
	if nT != 0 {
		goto eR
	}
	ba = base.B2i32(G == 0)
eS:
	nU = m.G1
	if nU == 0 {
		goto eT
	}
	bZ = G
eU:
	nW = m.G1
	if base.B2i32(nW == 0)|base.B2i32(a9 == 1) != 0 {
		goto eV
	}
	dH = bZ
eW:
	nZ = m.G1
	if nZ == 0 {
		dJ = dH
		goto O
	}
	am = dH
v:
	n0 = m.G1
	if base.B2i32(n0 == 0)|base.B2i32(a9 == 2) != 0 {
		goto eX
	}
	dI = v
eY:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(a9 == 3) != 0 {
		goto eZ
	}
	gi = am
e0:
	dJ = gi
O:
	n6 = m.G1
	if n6 == 0 {
		goto e1
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	og = m.G1
	if og == 1 {
		e = dA
		f = o
		g = n
		h = dB
		i = d
		j = R
		l = x
		k = 10
		goto a
	}
	gk = gj
	goto a5
eH:
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz - 16
	nA = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(nA)))
	nB = *(*int32)(unsafe.Add(a, uint32(bV)))
	nC = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	nD = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	nE = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	v = nB
	Y = nE
	gc = nC
	gd = nD
	goto eI
e:
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = b3
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob + 4
	oc = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b0
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = bX
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of + 16
	gj = 0
	goto P
eJ:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 4
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	a9 = nL
	goto eK
eL:
	nN = m.G0
	dD = nN - 16
	m.G0 = dD
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = Y
	bW = base.B2i32(v == 0)
	bX = dD
	goto eM
eN:
	if bW != 0 {
		G = Y
		bY = bW
		goto u
	}
	ge = v & 3
	if ge != 0 {
		G = Y
		bY = ge
		goto u
	}
	gf = *(*int32)(unsafe.Add(a, uint32(v)))
	gg = base.B2i32(gf&31 != 14)
	if gf&31 != 14 {
		G = Y
		bY = gg
		goto u
	}
	dE = gg
	goto eO
eP:
	m.StepsLeft = b - 1
	nQ = Fn3499(m, v, Y)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		b0 = v
		b1 = Y
		b2 = dE
		b3 = 0
		goto e
	}
	dF = nQ
	goto eQ
eR:
	ba = bY
	goto eS
eT:
	if ba != 0 {
		am = G
		goto v
	}
	if G&3 != 0 {
		am = G
		goto v
	}
	nV = *(*int32)(unsafe.Add(a, uint32(G)))
	if nV&31 != 4 {
		am = G
		goto v
	}
	bZ = bX + 12
	goto eU
eV:
	dG = 1
	m.StepsLeft = b - 1
	nX = Fn8706(m, v, 3729, dG, bZ)
	a = m.M
	b = m.StepsLeft
	nY = m.G1
	if nY == dG {
		b0 = v
		b1 = bZ
		b2 = ba
		b3 = dG
		goto e
	}
	dH = nX
	goto eW
eX:
	m.StepsLeft = b - 1
	n1 = Fn6086(m, v, 15, 16851685, 16831903)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		b0 = v
		b1 = am
		b2 = ba
		b3 = 2
		goto e
	}
	dI = n1
	goto eY
eZ:
	m.StepsLeft = b - 1
	n4 = Fn6873(m, dI, am)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		b0 = dI
		b1 = am
		b2 = ba
		b3 = 3
		goto e
	}
	gi = n4
	goto e0
e1:
	m.G0 = bX + 16
	gj = dJ
	goto P
a7:
	if w == 0 {
		az = w
		goto f
	}
	if w&3 != 0 {
		az = w
		goto f
	}
	oi = *(*int32)(unsafe.Add(a, uint32(w)))
	if oi&31 != 15 {
		az = w
		goto f
	}
	oj = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if oj != 3 {
		az = w
		goto f
	}
	ok = *(*int32)(unsafe.Add(a, uint32(w+12)))
	az = ok
f:
	S = az
	bb = base.B2i32(az&n&1 == 0)
	goto a8
a9:
	if bb != 0 {
		b5 = base.B2i32(n == 0)
		goto ba
	}
	gm = base.B2i32(n < S)
	if n < S {
		gv = gm
		dM = bb
		goto bo
	}
	dY = gm
	an = o
	aA = n
	aB = bb
	s = d
	ao = R
	aD = x
	goto y
bb:
	if b5 != 0 {
		Z = S
		b7 = b5
		goto h
	}
	gn = n & 3
	if gn != 0 {
		Z = S
		b7 = gn
		goto h
	}
	gp = *(*int32)(unsafe.Add(a, uint32(n)))
	gq = base.B2i32(gp&31 != 10)
	if gp&31 != 10 {
		Z = S
		b7 = gq
		goto h
	}
	b6 = gq
	goto bc
bd:
	m.StepsLeft = b - 1
	oo = Fn3297(m, n, S)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		e = S
		f = o
		g = n
		h = b6
		i = d
		j = R
		l = x
		k = 11
		goto a
	}
	dK = oo
	goto be
bg:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = Z
	b8 = B + 16
	goto bh
bi:
	gr = 1
	m.StepsLeft = b - 1
	ot = Fn8619(m, n, 135, gr, b8)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == gr {
		e = Z
		f = o
		g = n
		h = b8
		i = d
		j = R
		l = x
		k = 12
		goto a
	}
	b9 = ot
	goto bj
bk:
	m.StepsLeft = b - 1
	ow = Fn3257(m, b9, n, Z)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		e = Z
		f = o
		g = n
		h = b9
		i = d
		j = R
		l = x
		k = 13
		goto a
	}
	gs = ow
	goto bl
bm:
	gt = base.B2i32(0 <= ca)
	if 0 <= ca {
		dY = gt
		an = o
		aA = n
		aB = dL
		s = d
		ao = R
		aD = x
		goto y
	}
	gu = gt
	goto bn
bp:
	oA = *(*int32)(unsafe.Add(a, _consts[99]))
	cb = oA
	goto bq
br:
	m.StepsLeft = b - 1
	oC = Fn8291(m, cb, o, n, -1)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		e = cb
		f = o
		g = n
		h = dM
		i = d
		j = R
		l = x
		k = 14
		goto a
	}
	dN = oC
	goto bs
bv:
	gw = 1
	m.StepsLeft = b - 1
	Fn8595(m, cc, 0, gw)
	a = m.M
	b = m.StepsLeft
	oG = m.G1
	if oG == gw {
		e = cc
		f = dO
		g = dP
		h = dQ
		i = dR
		j = dS
		l = ec
		k = 15
		goto a
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	oJ = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = oJ
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn3987(m, cd, 16845131, 0)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		e = cd
		f = dT
		g = dU
		h = dV
		i = dW
		j = dX
		l = ed
		k = 16
		goto a
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	ce = dY
	goto bF
bG:
	if ce != 0 {
		gK = ce
		aq = aA
		goto bK
	}
	gy = 1
	dZ = s>>(uint(gy)%32) - aA>>(uint(gy)%32)
	gz = 0
	d0 = base.B2i32(dZ+1073741824 < gz)
	if d0 != gz {
		cf = dZ
		cg = d0
		goto bH
	}
	gA = 1
	aC = dZ<<(uint(gA)%32) | gA
	ck = d0
	goto i
bI:
	d1 = 0
	oQ = m.G1
	if oQ == 2 {
		goto e2
	}
	bc = cf
	gB = d1
	gC = d1
e3:
	oY = m.G1
	if oY == 2 {
		goto e4
	}
	gD = d1
e5:
	o5 = m.G1
	if o5 == 0 {
		goto e6
	}
	ch = gB
	ci = gC
e7:
	o7 = m.G1
	gF = 0
	if base.B2i32(o7 == gF)|base.B2i32(gD == gF) != 0 {
		goto e8
	}
	ap = ch
e9:
	pa = m.G1
	if pa == 0 {
		goto fa
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	pl = m.G1
	if pl == 1 {
		e = cf
		f = an
		g = cg
		h = aB
		i = s
		j = ao
		l = aD
		k = 17
		goto a
	}
	d6 = gJ
	goto bJ
e2:
	oR = m.G2
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = oT - 12
	oU = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(oU)))
	oV = *(*int32)(unsafe.Add(a, uint32(d2)))
	oW = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	oX = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	bc = oV
	gB = oW
	gC = oX
	goto e3
fb:
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = 0
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg + 4
	ph = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = bc
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(d5)+8)) = ci
	pi = m.G2
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = pk + 12
	gJ = 0
	goto Q
e4:
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 - 4
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	gD = o4
	goto e5
e6:
	gE = bc >> 31
	o6 = *(*int32)(unsafe.Add(a, _consts[72]))
	ch = o6
	ci = gE ^ bc - gE
	goto e7
e8:
	d3 = 1
	m.StepsLeft = b - 1
	o8 = Fn3246(m, ch, d3, d3)
	a = m.M
	b = m.StepsLeft
	o9 = m.G1
	if o9 == d3 {
		goto fb
	}
	ap = o8
	goto e9
fa:
	d4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if d4&16384 != 0 {
		goto fc
	}
	pb = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = ci
	gH = d4
	gI = 1
fd:
	*(*int32)(unsafe.Add(a, uint32(ap+12))) = gI
	if bc < 0 {
		goto fe
	}
ff:
	gJ = ap
	goto Q
fc:
	gG = d4&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(ap))) = gG
	gH = gG
	gI = ci
	goto fd
fe:
	*(*int32)(unsafe.Add(a, uint32(ap))) = gH & -8193
	goto ff
bL:
	cj = gK
	goto bM
bN:
	if cj != 0 {
		bd = cj
		goto j
	}
	gL = s & 3
	if gL != 0 {
		bd = gL
		goto j
	}
	gM = *(*int32)(unsafe.Add(a, uint32(s)))
	gN = base.B2i32(gM&31 != 10)
	if gM&31 != 10 {
		bd = gN
		goto j
	}
	d7 = gN
	goto bO
bP:
	m.StepsLeft = b - 1
	pq = Fn3308(m, s, aq)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		e = d7
		f = an
		g = aq
		h = aB
		i = s
		j = ao
		l = aD
		k = 18
		goto a
	}
	d8 = pq
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(B))) = aq
	goto bS
bT:
	gO = 1
	m.StepsLeft = b - 1
	pv = Fn8619(m, s, 45, gO, B)
	a = m.M
	b = m.StepsLeft
	pw = m.G1
	if pw == gO {
		e = bd
		f = an
		g = aq
		h = aB
		i = s
		j = ao
		l = aD
		k = 19
		goto a
	}
	gP = pv
	goto bU
bV:
	py = *(*int32)(unsafe.Add(a, _consts[99]))
	d9 = py
	goto bW
bX:
	gQ = 1
	m.StepsLeft = b - 1
	pA = Fn8291(m, d9, an, aC, gQ)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == gQ {
		e = aC
		f = an
		g = d9
		h = aB
		i = s
		j = ao
		l = aD
		k = 20
		goto a
	}
	gR = pA
	goto bY
bZ:
	m.G0 = B + 32
	m.StepsLeft = b
	return gS
}
func Fn8328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, eG, eH, eI, eJ, eK, d, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, S, J, A, aH, cQ, ac, aI int32
	var ad, ae, cR, af, ag, ah, T, cS, G, aJ, aK, e3, e4, e5, e6, e7 int32
	var e8, e9, f, fa, fb, U, bM, am, cT, a6, a7, a8, a9, ba, bb, an int32
	var bN, ai, g, fc, fd, bc, fe, cU, bO, ff, cV, fg, fh, cW, fi, fj int32
	var aL, fk, cX, fl, fm, cY, fn, cZ, c0, fo, fp, bP, fq, fr, c1, bQ int32
	var c2, aM, bd, fs, ft, fu, P, fv, ao, c3, fw, c4, c5, c6, c7, c8 int32
	var c9, da, X, ap, aq, db, aj, Q, dc, be, dd, bR, bS, bT, fx, de int32
	var df, fy, bf, aN, Y, fz, K, fA, fB, bg, fC, bh, fD, dg, bi, fE int32
	var bU, ar, dh, di, dj, dk, bV, dl, dm, dn, bW, do, dp, fF, aO, bX int32
	var bY, ak, Z, L, fG, bj, fH, fI, fJ, fK, fL, bk, fM, fN, fO, fP int32
	var bl, bZ, dq, dr, fQ, fR, fS, fT, fU, fV, fW, ds, fX, fY, fZ, b0 int32
	var b1, f0, dt, f1, f2, du, f3, f4, f5, f6, f7, f8, f9, bm, ga, gb int32
	var gc, dv, gd, B, ge, dw, gf, gg, as, gh, gi, dx, dy, b2, b3, b4 int32
	var aP, gj, gk, gl, bn, gm, dz, gn, b5, b6, gp, gq, aQ, gr, gs, gt int32
	var dA, gu, dB, gv, dC, b7, b8, b9, ca, cb, cc, gw, dD, cd, dE, dF int32
	var gx, dG, bo, bp, C, at, D, au, av, aw, ax, ay, H, I, az, gy int32
	var E, gz, gA, gB, c, gC, dH, dI, dJ, ce, bq, gD, gE, gF, br, gG int32
	var bs, gH, dK, dL, V, dM, aa, aR, dN, bt, cf, dO, bu, gI, dP, dQ int32
	var gJ, bv, aA, W, gK, dR, N, gL, bw, gM, bx, gN, dS, by, gO, cg int32
	var aB, dT, dU, dV, dW, ch, dX, dY, dZ, ci, d0, d1, gP, aS, cj, ck int32
	var O, al, ab, gQ, bz, gR, gS, gT, gU, gV, bA, gW, gX, gY, gZ, bB int32
	var cl, d2, d3, g0, g1, g2, g3, g4, g5, g6, d4, g7, g8, g9, cm, cn int32
	var ha, d5, hb, hc, d6, hd, he, hf, hg, hh, hi, hj, bC, hk, hl, hm int32
	var d7, hn, F, ho, d8, hp, hq, aT, hr, hs, ht, d9, co, cp, aU, hu int32
	var hv, hw, bD, hx, ea, hy, cq, cr, hz, hA, aV, hB, hC, hD, eb, hE int32
	var hF, ec, aC, cs, aW, aX, aY, aZ, hG, hH, a0, hI, hJ, hK, ed, ct int32
	var ee, ef, eg, eh, ei, cu, ej, cv, cw, cx, cy, hL, cz, hM, ek, a1 int32
	var el, em, en, cA, cB, bE, hN, bF, cC, eo, hO, bG, hP, hQ, hR, cD int32
	var cE, cF, hS, bH, aD, bI, bJ, bK, hT, hU, hV, cG, hW, cH, hX, hY int32
	var aE, hZ, h0, h1, h2, h3, aF, h4, h5, h6, h7, h8, h9, R, ep, cI int32
	var eq, er, es, ia, ib, ic, id, ie, ig, ih, et, ii, ij, ik, il, eu int32
	var ev, im, cJ, ew, cK, in, ex, ey, bL, a2, cL, ez, io, ip, iq, cM int32
	var ir, eA, is, it, iu, iv, cN, eB, iw, ix, iy, iz, iA, iB, iC, iD int32
	var iE, iF, aG, iG, iH, iI, iJ, iK, iL, iM, eC, eD, eE, iN, cO, cP int32
	var iO, eF, a3, iP, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, iQ, iR, iS, iT, iU, iV, e, iW, iX, iY int32
	var iZ, a4, a5, i0 int64
	h = 0
	eG = m.G1
	if eG == 2 {
		goto u
	}
	S = l0
	J = l1
	A = l2
	aH = h
	cQ = h
	ac = h
	aI = h
	ad = h
	ae = h
	cR = h
	af = h
	ag = h
	ah = h
	T = h
	cS = h
	G = h
	aJ = h
	aK = h
v:
	e3 = m.G1
	if e3 == 2 {
		goto w
	}
	f = h
x:
	fa = m.G1
	if fa == 0 {
		goto y
	}
	bN = cQ
	ai = cR
	g = cS
z:
	fc = m.G1
	if fc == 0 {
		goto A
	}
	bc = bN
B:
	fe = m.G1
	if bc != 0 {
		goto C
	}
	cU = 1
D:
	bO = 0
	ff = m.G1
	if base.B2i32(ff == bO)|base.B2i32(f == bO) != 0 {
		goto E
	}
	cV = bO
F:
	if cV != 0 {
		goto G
	}
	cW = bc
H:
	fi = m.G1
	if fi == 0 {
		goto I
	}
	aL = cW
J:
	fk = m.G1
	if aL != 0 {
		goto K
	}
	cX = 1
L:
	if cX != 0 {
		goto M
	}
	c0 = aL
N:
	fo = m.G1
	if fo == 0 {
		goto O
	}
	bP = c0
P:
	fq = m.G1
	if fq == 0 {
		goto Q
	}
	aM = aH
	bd = bP
R:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(f == 2) != 0 {
		goto S
	}
	P = aI
T:
	fv = m.G1
	if fv == 0 {
		goto U
	}
	c8 = S
	c9 = J
	da = aM
	X = bd
	ap = aJ
	aq = aK
V:
	db = c8
	aj = c9
	Q = da
	dc = ac
	be = ad
	dd = ae
	bR = af
	bS = ag
	bT = ah
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = m.G1
	if fx == 0 {
		goto X
	}
	bf = db
	aN = dc
	Y = dd
Y:
	fz = m.G1
	if fz == 0 {
		goto Z
	}
	bY = bf
	ak = bR
	Z = bS
	L = bT
aa:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(f == 3) != 0 {
		goto ab
	}
	B = bY
ac:
	ge = m.G1
	if ge == 0 {
		goto ad
	}
	b4 = aN
	aP = be
ae:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(f == 4) != 0 {
		goto af
	}
ag:
	gl = m.G1
	if gl != 0 {
		goto ah
	}
	bn = base.B2i32(B == 0)
ai:
	gm = m.G1
	if gm == 0 {
		goto aj
	}
	b6 = bn
ak:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(f == 5) != 0 {
		goto al
	}
am:
	aQ = b6
i:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(f == 6) != 0 {
		goto an
	}
	dA = B
ao:
	gu = m.G1
	if gu == 0 {
		goto ap
	}
	dC = dA
aq:
	b7 = dC
	b8 = aQ
	b9 = aP
	ca = ak
	cb = Z
	cc = L
ar:
	gw = m.G1
	if gw == 0 {
		goto as
	}
	dE = aj
	dF = Q
at:
	gx = m.G1
	if gx != 0 {
		goto au
	}
	dG = 1
av:
	bo = dE
	bp = dF
	C = X
	at = b8
	D = P
	au = b9
	av = Y
	aw = ca
	ax = cb
	ay = cc
	H = ap
	I = aq
	az = dG
k:
	gy = m.G1
	if gy != 0 {
		goto aw
	}
	E = A & 255
ax:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(f == 7) != 0 {
		goto ay
	}
	c = bp
az:
	gC = m.G1
	if gC == 0 {
		goto aA
	}
	bq = bo
aB:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(f == 8) != 0 {
		goto aC
	}
	br = bq
aD:
	gG = m.G1
	if gG == 0 {
		goto aE
	}
	bs = az
aF:
	gH = m.G1
	if gH == 0 {
		goto aG
	}
	dK = bs
	dL = at
aH:
	V = dK
	dM = br
	aa = dL
	aR = au
	dN = av
	bt = aw
	cf = ax
	dO = ay
	bu = G
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = m.G1
	if gI == 0 {
		goto aJ
	}
	bv = dM
	aA = dN
	W = dO
aK:
	gK = m.G1
	if gK == 0 {
		goto aL
	}
	ck = bv
	O = bt
	al = cf
	ab = bu
aM:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(f == 9) != 0 {
		goto aN
	}
	F = ck
aO:
	ho = m.G1
	if ho == 0 {
		goto aP
	}
	cp = aR
	aU = aA
aQ:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(f == 10) != 0 {
		goto aR
	}
aS:
	hw = m.G1
	if hw != 0 {
		goto aT
	}
	bD = base.B2i32(F == 0)
aU:
	hx = m.G1
	if hx == 0 {
		goto aV
	}
	cr = bD
aW:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(f == 11) != 0 {
		goto aX
	}
aY:
	aV = cr
j:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(f == 12) != 0 {
		goto aZ
	}
	eb = F
a0:
	hE = m.G1
	if hE == 0 {
		goto a1
	}
	ec = eb
a2:
	aC = ec
	cs = aV
	aW = aU
	aX = O
	aY = al
	aZ = ab
l:
	hG = m.G1
	if hG == 0 {
		goto a3
	}
	a0 = cs
a4:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(f == 13) != 0 {
		goto a5
	}
a6:
	hK = m.G1
	if hK == 0 {
		goto a7
	}
	ee = V
	ef = aa
a8:
	eg = ee
	eh = aC
	ei = ef
	cu = a0
	ej = aW
	cv = aX
	cw = aY
	cx = W
	cy = aZ
a9:
	hL = m.G1
	if hL == 0 {
		goto ba
	}
	cz = eg
bb:
	hM = m.G1
	if hM == 0 {
		goto bc
	}
	ek = cz
bd:
	a1 = ek
	el = eh
	em = C
	en = ei
	cA = D
	cB = ej
	bE = g
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = m.G1
	if hN == 0 {
		goto bf
	}
	bH = el
	aD = em
	bI = en
	bJ = cA
	bK = cB
bg:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(f == 14) != 0 {
		goto bh
	}
	cG = bH
bi:
	hW = m.G1
	if base.B2i32(hW == 0)&base.B2i32(cG != -1) != 0 {
		goto bj
	}
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(f == 15) != 0 {
		goto bk
	}
bl:
	iK = m.G1
	if iK == 0 {
		goto bm
	}
bn:
	iL = m.G1
	if iL == 0 {
		goto bo
	}
	eC = E
bp:
	eD = aD
	eE = eC
bq:
	iN = m.G1
	if iN == 0 {
		goto br
	}
	cO = c
	cP = eD
m:
	iO = m.G1
	if iO == 0 {
		goto bs
	}
	eF = cO
bt:
	a3 = eF
b:
	iP = m.G1
	if iP == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 72
	eK = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	eM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	eT = *(*int32)(unsafe.Add(a, uint32(d)+36))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+40))
	eV = *(*int32)(unsafe.Add(a, uint32(d)+44))
	eW = *(*int32)(unsafe.Add(a, uint32(d)+48))
	eX = *(*int32)(unsafe.Add(a, uint32(d)+52))
	eY = *(*int32)(unsafe.Add(a, uint32(d)+56))
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+60))
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = eL
	J = e2
	A = eM
	aH = eN
	cQ = eO
	ac = eP
	aI = eQ
	ad = eR
	ae = eS
	cR = eT
	af = eU
	ag = eV
	ah = eW
	T = eX
	cS = eY
	G = eZ
	aJ = e0
	aK = e1
	goto v
a:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = z
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = y
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 72
	m.StepsLeft = b
	return 0
w:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	f = e9
	goto x
y:
	fb = m.G0
	U = fb - 144
	m.G0 = U
	bM = -1
	am = A & 32512
	if uint32(am) <= 4095 {
		goto bv
	}
	if am == 4096 {
		goto c
	}
	if am == 16384 {
		goto c
	}
	if am != 8192 {
		an = bM
		goto d
	}
c:
	cT = 98304
	if A&cT == cT {
		an = bM
		goto d
	}
	if A&32768 != 0 {
		goto bw
	}
	a6 = 0
bx:
	if A&65536 != 0 {
		goto by
	}
	a7 = a6
bz:
	if A&1048576 != 0 {
		goto bA
	}
	a8 = a7
bB:
	if A&4096 != 0 {
		goto bC
	}
	a9 = a8
bD:
	if A&8192 != 0 {
		goto bE
	}
	ba = a9
bF:
	if A&16384 != 0 {
		goto bG
	}
	bb = ba
bH:
	if A&256 == 0 {
		an = bb
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(U+bb<<2))) = 16876101
	an = bb + 1
d:
	bN = base.B2i32(an != -1)
	ai = U
	g = an
	goto z
bv:
	if am == 0 {
		goto c
	}
	if am == 256 {
		goto c
	}
	an = bM
	goto d
bw:
	*(*int32)(unsafe.Add(a, uint32(U))) = 16875286
	a6 = 1
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(U+a6<<2))) = 16875302
	a7 = a6 + 1
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(U+a7<<2))) = 16867972
	a8 = a7 + 1
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(U+a8<<2))) = 16876119
	a9 = a8 + 1
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(U+a9<<2))) = 16876090
	ba = a9 + 1
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(U+ba<<2))) = 16876121
	bb = ba + 1
	goto bH
A:
	if bN != 0 {
		fd = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
		bc = base.B2i32(fd == 0)
		goto B
	}
	a3 = 0
	goto b
C:
	cU = fe
	goto D
E:
	cV = cU
	goto F
G:
	m.StepsLeft = b - 1
	fg = Fn3563(m, S)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		i = S
		j = J
		k = aH
		l = bc
		n = ac
		o = aI
		p = ad
		q = ae
		r = af
		s = ag
		t = ah
		u = T
		v = g
		w = G
		x = aJ
		y = aK
		z = 0
		goto a
	}
	cW = fg
	goto H
I:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aL = base.B2i32(fj == 0)
	goto J
K:
	cX = fk
	goto L
M:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(f == 1) != 0 {
		goto bI
	}
	cZ = aL
bJ:
	c0 = cZ
	goto N
bI:
	m.StepsLeft = b - 1
	fm = Fn3563(m, J)
	a = m.M
	b = m.StepsLeft
	cY = 1
	fn = m.G1
	if fn == cY {
		i = S
		j = J
		k = aH
		l = aL
		n = ac
		o = aI
		p = ad
		q = ae
		r = af
		s = ag
		t = ah
		u = T
		v = g
		w = G
		x = aJ
		y = aK
		z = cY
		goto a
	}
	cZ = fm
	goto bJ
O:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bP = fp
	goto P
Q:
	if bP != 0 {
		goto bK
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if fr == 0 {
		c1 = 17012733
		bQ = 0
		bo = J
		bp = aH
		C = bQ
		at = ac
		D = bQ
		au = ad
		av = ae
		aw = af
		ax = ag
		ay = ah
		H = c1
		I = c1
		az = bQ
		goto k
	}
bK:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+140)) = c2
	aM = c2
	bd = ai + 140
	goto R
S:
	m.StepsLeft = b - 1
	ft = Fn8331(m, S, J, 4598, bd)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		i = S
		j = J
		k = aM
		l = bd
		n = ac
		o = aI
		p = ad
		q = ae
		r = af
		s = ag
		t = ah
		u = T
		v = g
		w = G
		x = aJ
		y = aK
		z = 2
		goto a
	}
	P = ft
	goto T
U:
	ao = *(*int32)(unsafe.Add(a, uint32(ai)+140))
	if P < 0 {
		goto bL
	}
	c3 = 4
	fw = *(*int32)(unsafe.Add(a, uint32(ao+P<<2-c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(fw+c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if P == 0 {
		goto bM
	}
	c8 = c5
	c9 = P
	da = ao
	X = ao
	ap = c6
	aq = c4
	goto V
bL:
	m.StepsLeft = b - 1
	Fn4609(m, ao)
	a = m.M
	b = m.StepsLeft
	a3 = aM
	goto b
bM:
	c7 = 0
	bo = J
	bp = aM
	C = ao
	at = ac
	D = c7
	au = ad
	av = ae
	aw = af
	ax = ag
	ay = ah
	H = c6
	I = c4
	az = c7
	goto k
X:
	de = *(*int32)(unsafe.Add(a, uint32(Q)))
	df = de + 12
	fy = *(*int32)(unsafe.Add(a, uint32(df)))
	bf = de
	aN = fy
	Y = df
	goto Y
Z:
	if aN != 0 {
		b7 = bf
		b8 = aN
		b9 = be
		ca = bR
		cb = bS
		cc = bT
		goto ar
	}
	K = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	fA = base.B2i32(K == 0)
	if K == 0 {
		cO = Q
		cP = X
		goto m
	}
	if K&3 == 0 {
		ar = K
		goto e
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if fB == 0 {
		goto bN
	}
	bg = K + 1
	if bg&3 == 0 {
		ar = bg
		goto e
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if fC == 0 {
		aO = bg
		goto f
	}
	bh = K + 2
	if bh&3 == 0 {
		ar = bh
		goto e
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if fD == 0 {
		aO = bh
		goto f
	}
	dg = 3
	bi = K + dg
	if bi&dg == 0 {
		ar = bi
		goto e
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if fE == 0 {
		aO = bi
		goto f
	}
	bU = K + 4
	if bU&3 != 0 {
		aO = bU
		goto f
	}
	ar = bU
e:
	dh = ar - 5
	di = ar - 4
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = 4
	dk = dh + dj
	bV = di + dj
	dl = *(*int32)(unsafe.Add(a, uint32(bV)))
	dm = -2139062144
	if (16843008-dl|dl)&dm == dm {
		dh = dk
		di = bV
		goto bO
	}
	dn = dk
	bW = bV
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = 1
	dp = dn + do
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if fF != 0 {
		dn = dp
		bW = bW + do
		goto bP
	}
	aO = dp
f:
	bX = aO - K
bQ:
	bY = fA
	ak = K
	Z = bX + 10
	L = bX
	goto aa
bN:
	bX = 0
	goto bQ
ab:
	bj = 0
	fH = m.G1
	if fH == 2 {
		goto bR
	}
	bl = bj
	bZ = Z
	dq = bj
	dr = bj
bS:
	fQ = m.G1
	if fQ == 2 {
		goto bT
	}
	ds = bj
bU:
	fX = m.G1
	if fX == 0 {
		goto bV
	}
	b0 = dq
	b1 = dr
bW:
	f0 = m.G1
	dt = 0
	if base.B2i32(f0 == dt)|base.B2i32(ds == dt) != 0 {
		goto bX
	}
	du = bl
bY:
	f3 = m.G1
	if f3 == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gd = m.G1
	if gd == 1 {
		i = bY
		j = aj
		k = Q
		l = X
		n = aN
		o = P
		p = be
		q = Y
		r = ak
		s = Z
		t = L
		u = T
		v = g
		w = G
		x = ap
		y = aq
		z = 3
		goto a
	}
	B = dv
	goto ac
bR:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 16
	fL = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(bk)))
	fN = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	bl = fM
	bZ = fN
	dq = fP
	dr = fO
	goto bS
b0:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = b0
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 16
	dv = 0
	goto n
bT:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	ds = fW
	goto bU
bV:
	fY = *(*int32)(unsafe.Add(a, _consts[97]))
	fZ = *(*int32)(unsafe.Add(a, _consts[75]))
	b0 = fZ
	b1 = fY
	goto bW
bX:
	m.StepsLeft = b - 1
	f1 = Fn7521(m, b0, bl, bZ, b1)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		goto b0
	}
	du = f1
	goto bY
bZ:
	dv = du
	goto n
ad:
	dw = B + 16
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if gf&32 != 0 {
		goto b1
	}
	as = dw
b2:
	gh = int32(*(*uint16)(unsafe.Add(a, _consts[100])))
	*(*uint16)(unsafe.Add(a, uint32(as)+8)) = uint16(gh)
	iZ = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(as))) = iZ
	gi = base.B2i32(L == 0)
	if L == 0 {
		b2 = as
		b3 = gi
		goto o
	}
	dx = base.B2i32(L == 0)
	if L == 0 {
		b2 = as
		b3 = dx
		goto o
	}
	dy = as + 10
	base.MemoryCopy(m, dy, ak, L)
	b2 = dy
	b3 = dx
o:
	b4 = b2
	aP = b3
	goto ae
b1:
	gg = *(*int32)(unsafe.Add(a, uint32(dw)))
	as = gg
	goto b2
af:
	m.StepsLeft = b - 1
	Fn7555(m, B, Z)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		i = B
		j = aj
		k = Q
		l = X
		n = b4
		o = P
		p = aP
		q = Y
		r = ak
		s = Z
		t = L
		u = T
		v = g
		w = G
		x = ap
		y = aq
		z = 4
		goto a
	}
	goto ag
ah:
	bn = b4
	goto ai
aj:
	if bn != 0 {
		aQ = bn
		goto i
	}
	dz = B & 3
	if dz != 0 {
		aQ = dz
		goto i
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	b5 = gn & 8
	if b5 != 0 {
		aQ = b5
		goto i
	}
	b6 = b5
	goto ak
al:
	m.StepsLeft = b - 1
	Fn8425(m, B)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		i = B
		j = aj
		k = Q
		l = X
		n = b6
		o = P
		p = aP
		q = Y
		r = ak
		s = Z
		t = L
		u = T
		v = g
		w = G
		x = ap
		y = aq
		z = 5
		goto a
	}
	goto am
an:
	m.StepsLeft = b - 1
	gs = Fn5739(m, B)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		i = B
		j = aj
		k = Q
		l = X
		n = aQ
		o = P
		p = aP
		q = Y
		r = ak
		s = Z
		t = L
		u = T
		v = g
		w = G
		x = ap
		y = aq
		z = 6
		goto a
	}
	dA = gs
	goto ao
ap:
	dB = *(*int32)(unsafe.Add(a, uint32(Y)))
	gv = base.B2i32(dB == 0)
	if dB == 0 {
		cO = Q
		cP = X
		goto m
	}
	dC = gv
	goto aq
as:
	dD = Q + 4
	cd = aj - 1
	if cd != 0 {
		db = b7
		aj = cd
		Q = dD
		dc = b8
		be = b9
		dd = Y
		bR = ca
		bS = cb
		bT = cc
		goto W
	}
	dE = cd
	dF = dD
	goto at
au:
	dG = b7
	goto av
aw:
	E = T
	goto ax
ay:
	m.StepsLeft = b - 1
	gA = Fn4586(m, 108)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		i = az
		j = bo
		k = bp
		l = C
		n = at
		o = D
		p = au
		q = av
		r = aw
		s = ax
		t = ay
		u = E
		v = g
		w = G
		x = H
		y = I
		z = 7
		goto a
	}
	c = gA
	goto az
aA:
	dH = 17012733
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dH
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dH
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = a4
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dI
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a4
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a4
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a4
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dI
	dJ = 1
	if D <= dJ {
		goto b3
	}
	ce = D
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ce
	bq = ce
	goto aB
b3:
	ce = dJ
	goto b4
aC:
	m.StepsLeft = b - 1
	gE = Fn4531(m, bq, 24)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		i = az
		j = bq
		k = c
		l = C
		n = at
		o = D
		p = au
		q = av
		r = aw
		s = ax
		t = ay
		u = E
		v = g
		w = G
		x = H
		y = I
		z = 8
		goto a
	}
	br = gE
	goto aD
aE:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 3
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = br
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = a5
	bs = base.B2i32(az == 0)
	goto aF
aG:
	if bs != 0 {
		eg = bs
		eh = br
		ei = at
		cu = au
		ej = av
		cv = aw
		cw = ax
		cx = ay
		cy = G
		goto a9
	}
	dK = C
	dL = D
	goto aH
aJ:
	dP = *(*int32)(unsafe.Add(a, uint32(V)))
	dQ = dP + 12
	gJ = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bv = gJ
	aA = dP
	W = dQ
	goto aK
aL:
	if bv != 0 {
		aC = bv
		cs = aR
		aW = aA
		aX = bt
		aY = cf
		aZ = bu
		goto l
	}
	dR = aA + 8
	N = *(*int32)(unsafe.Add(a, uint32(dR)))
	if N == 0 {
		goto b5
	}
	if N&3 == 0 {
		aB = N
		goto g
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if gL == 0 {
		goto b6
	}
	bw = N + 1
	if bw&3 == 0 {
		aB = bw
		goto g
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if gM == 0 {
		aS = bw
		goto h
	}
	bx = N + 2
	if bx&3 == 0 {
		aB = bx
		goto g
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if gN == 0 {
		aS = bx
		goto h
	}
	dS = 3
	by = N + dS
	if by&dS == 0 {
		aB = by
		goto g
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if gO == 0 {
		aS = by
		goto h
	}
	cg = N + 4
	if cg&3 != 0 {
		aS = cg
		goto h
	}
	aB = cg
g:
	dT = aB - 5
	dU = aB - 4
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = 4
	dW = dT + dV
	ch = dU + dV
	dX = *(*int32)(unsafe.Add(a, uint32(ch)))
	dY = -2139062144
	if (16843008-dX|dX)&dY == dY {
		dT = dW
		dU = ch
		goto b7
	}
	dZ = dW
	ci = ch
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = 1
	d1 = dZ + d0
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if gP != 0 {
		dZ = d1
		ci = ci + d0
		goto b8
	}
	aS = d1
h:
	cj = aS - N
b9:
	ck = dR
	O = cj
	al = N
	ab = cj + 10
	goto aM
b5:
	aC = 0
	cs = aR
	aW = aA
	aX = bt
	aY = N
	aZ = bu
	goto l
b6:
	cj = 0
	goto b9
aN:
	bz = 0
	gR = m.G1
	if gR == 2 {
		goto ca
	}
	bB = bz
	cl = ab
	d2 = bz
	d3 = bz
cb:
	g0 = m.G1
	if g0 == 2 {
		goto cc
	}
	d4 = bz
cd:
	g7 = m.G1
	if g7 == 0 {
		goto ce
	}
	cm = d2
	cn = d3
cf:
	ha = m.G1
	d5 = 0
	if base.B2i32(ha == d5)|base.B2i32(d4 == d5) != 0 {
		goto cg
	}
	d6 = bB
ch:
	hd = m.G1
	if hd == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hn = m.G1
	if hn == 1 {
		i = V
		j = ck
		k = c
		l = C
		n = aa
		o = D
		p = aR
		q = aA
		r = O
		s = al
		t = W
		u = E
		v = g
		w = ab
		x = H
		y = I
		z = 9
		goto a
	}
	F = d7
	goto aO
ca:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 16
	gV = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(bA)))
	gX = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bB = gW
	cl = gX
	d2 = gZ
	d3 = gY
	goto cb
cj:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = 0
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = cm
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 16
	d7 = 0
	goto p
cc:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 4
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	d4 = g6
	goto cd
ce:
	g8 = *(*int32)(unsafe.Add(a, _consts[97]))
	g9 = *(*int32)(unsafe.Add(a, _consts[75]))
	cm = g9
	cn = g8
	goto cf
cg:
	m.StepsLeft = b - 1
	hb = Fn7521(m, cm, bB, cl, cn)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		goto cj
	}
	d6 = hb
	goto ch
ci:
	d7 = d6
	goto p
aP:
	d8 = F + 16
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if hp&32 != 0 {
		goto ck
	}
	aT = d8
cl:
	hr = int32(*(*uint16)(unsafe.Add(a, _consts[100])))
	*(*uint16)(unsafe.Add(a, uint32(aT)+8)) = uint16(hr)
	i0 = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(aT))) = i0
	hs = base.B2i32(O == 0)
	if O == 0 {
		co = hs
		goto q
	}
	ht = base.B2i32(O == 0)
	if O == 0 {
		co = ht
		goto q
	}
	d9 = aT + 10
	base.MemoryCopy(m, d9, al, O)
	co = d9
q:
	cp = co
	aU = aT
	goto aQ
ck:
	hq = *(*int32)(unsafe.Add(a, uint32(d8)))
	aT = hq
	goto cl
aR:
	m.StepsLeft = b - 1
	Fn7555(m, F, ab)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		i = V
		j = F
		k = c
		l = C
		n = aa
		o = D
		p = cp
		q = aU
		r = O
		s = al
		t = W
		u = E
		v = g
		w = ab
		x = H
		y = I
		z = 10
		goto a
	}
	goto aS
aT:
	bD = cp
	goto aU
aV:
	if bD != 0 {
		aV = bD
		goto j
	}
	ea = F & 3
	if ea != 0 {
		aV = ea
		goto j
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	cq = hy & 8
	if cq != 0 {
		aV = cq
		goto j
	}
	cr = cq
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn8425(m, F)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		i = V
		j = F
		k = c
		l = C
		n = aa
		o = D
		p = cr
		q = aU
		r = O
		s = al
		t = W
		u = E
		v = g
		w = ab
		x = H
		y = I
		z = 11
		goto a
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	hC = Fn5739(m, F)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		i = V
		j = F
		k = c
		l = C
		n = aa
		o = D
		p = aV
		q = aU
		r = O
		s = al
		t = W
		u = E
		v = g
		w = ab
		x = H
		y = I
		z = 12
		goto a
	}
	eb = hC
	goto a0
a1:
	hF = *(*int32)(unsafe.Add(a, uint32(W)))
	ec = hF
	goto a2
a3:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a0 = hH
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn8332(m, c, aC, a0)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		i = V
		j = aC
		k = c
		l = C
		n = aa
		o = D
		p = a0
		q = aW
		r = aX
		s = aY
		t = W
		u = E
		v = g
		w = aZ
		x = H
		y = I
		z = 13
		goto a
	}
	goto a6
a7:
	ed = V + 4
	ct = aa - 1
	if ct != 0 {
		V = ed
		dM = aC
		aa = ct
		aR = a0
		dN = aW
		bt = aX
		cf = aY
		dO = W
		bu = aZ
		goto aI
	}
	ee = ed
	ef = ct
	goto a8
ba:
	m.StepsLeft = b - 1
	Fn4609(m, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	cz = base.B2i32(g <= 0)
	goto bb
bc:
	if cz != 0 {
		eD = C
		eE = E
		goto bq
	}
	ek = ai
	goto bd
bf:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bF == 0 {
		goto cm
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eo = bF - 1
	hO = *(*int32)(unsafe.Add(a, uint32(cC+eo*24)))
	bG = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(bG)))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(hP))))
	if hQ != 0 {
		goto cn
	}
co:
	cD = bF
	cE = cC
	cF = bG
r:
	hS = *(*int32)(unsafe.Add(a, uint32(a1)))
	bH = cD
	aD = hS
	bI = bF
	bJ = cE
	bK = cF
	goto bg
cm:
	cD = 0
	cE = cA
	cF = cB
	goto r
cn:
	hR = *(*int32)(unsafe.Add(a, uint32(bG+44)))
	if hR == 2 {
		cD = eo
		cE = cC
		cF = bG
		goto r
	}
	goto co
bh:
	m.StepsLeft = b - 1
	hU = Fn8333(m, c, 17012733, aD, bH)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		i = a1
		j = bH
		k = c
		l = aD
		n = bI
		o = bJ
		p = cu
		q = bK
		r = cv
		s = cw
		t = cx
		u = E
		v = bE
		w = cy
		x = H
		y = I
		z = 14
		goto a
	}
	cG = hU
	goto bi
bj:
	cH = bE - 1
	hX = base.B2i32(cH == 0)
	if cH == 0 {
		goto bn
	}
	a1 = a1 + 4
	el = hX
	em = aD
	en = bI
	cA = bJ
	cB = bK
	bE = cH
	goto be
bk:
	aE = 0
	hZ = m.G1
	if hZ == 2 {
		goto cp
	}
	R = c
	ep = aE
	cI = aE
	eq = aE
	er = aE
	es = aE
cq:
	ia = m.G1
	if ia == 2 {
		goto cr
	}
	et = aE
cs:
	ii = m.G1
	if ii == 0 {
		goto ct
	}
	cJ = ep
	ew = cI
	cK = es
cu:
	in = m.G1
	if in == 0 {
		goto cv
	}
	ex = cJ
	ey = ew
	bL = er
cw:
	a2 = ex
	cL = ey
	ez = eq
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = m.G1
	if io == 0 {
		goto cy
	}
	cM = ez
cz:
	ir = m.G1
	eA = 0
	if base.B2i32(ir == eA)|base.B2i32(et == eA) != 0 {
		goto cA
	}
cB:
	it = m.G1
	if it == 0 {
		goto cC
	}
s:
	ix = m.G1
	if ix == 0 {
		goto cD
	}
t:
	iJ = m.G1
	if iJ == 1 {
		i = a1
		j = cG
		k = c
		l = aD
		n = bI
		o = bJ
		p = cu
		q = bK
		r = cv
		s = cw
		t = cx
		u = E
		v = bE
		w = cy
		x = H
		y = I
		z = 15
		goto a
	}
	goto bl
cp:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 24
	h3 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	h5 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	h8 = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	h9 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	R = h4
	ep = h9
	cI = h5
	eq = h6
	er = h7
	es = h8
	goto cq
cE:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = 0
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = R
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = cK
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 24
	goto t
cr:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 4
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	et = ih
	goto cs
ct:
	ij = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if ij != 0 {
		goto cF
	}
	eu = cI
cG:
	ev = R + 60
	im = *(*int32)(unsafe.Add(a, uint32(ev)))
	cJ = base.B2i32(im <= 0)
	ew = eu
	cK = ev
	goto cu
cF:
	ik = *(*int32)(unsafe.Add(a, uint32(R+16)))
	il = *(*int32)(unsafe.Add(a, uint32(R+24)))
	m.StepsLeft = b - 1
	Fn4609(m, ik)
	a = m.M
	b = m.StepsLeft
	eu = il
	goto cG
cv:
	if cJ != 0 {
		goto s
	}
	ex = 16
	ey = 0
	bL = R + 48
	goto cw
cy:
	ip = *(*int32)(unsafe.Add(a, uint32(bL)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip+a2-16)))
	cM = iq
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn8335(m, cM)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		goto cE
	}
	goto cB
cC:
	iu = *(*int32)(unsafe.Add(a, uint32(bL)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu+a2-12)))
	m.StepsLeft = b - 1
	Fn4609(m, iv)
	a = m.M
	b = m.StepsLeft
	cN = cL + 1
	eB = *(*int32)(unsafe.Add(a, uint32(cK)))
	iw = base.B2i32(cN < eB)
	if cN < eB {
		a2 = a2 + 24
		cL = cN
		ez = iw
		goto cx
	}
	goto s
cD:
	iy = *(*int32)(unsafe.Add(a, uint32(R+32)))
	m.StepsLeft = b - 1
	Fn4609(m, iy)
	a = m.M
	b = m.StepsLeft
	iz = *(*int32)(unsafe.Add(a, uint32(R+48)))
	m.StepsLeft = b - 1
	Fn4609(m, iz)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4609(m, R)
	a = m.M
	b = m.StepsLeft
	goto t
bm:
	a3 = 0
	goto b
bo:
	iM = *(*int32)(unsafe.Add(a, uint32(c)))
	eC = iM
	goto bp
br:
	*(*int32)(unsafe.Add(a, uint32(c))) = eE | A&-256
	a3 = c
	goto b
bs:
	m.StepsLeft = b - 1
	Fn4609(m, cP)
	a = m.M
	b = m.StepsLeft
	eF = 0
	goto bt
bu:
	m.G0 = ai + 144
	m.StepsLeft = b
	return a3
}
func Fn8518(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, gF, gG, gH, gI, gJ, F, gK, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var gT, gU, u, R, at, dK, dL, dM, a5, dN, dO, aI, au, gV, gW, gX int32
	var gY, gZ, g0, g1, d, g2, g3, dP, cv, g4, dQ, g5, g6, s, cw, p int32
	var q, S, g7, dR, cx, g8, dS, cy, g9, ha, hb, hc, hd, dT, he, hf int32
	var dU, dV, hg, hh, hi, hj, hk, hl, hm, dW, hn, ho, dX, hp, a6, a7 int32
	var hq, hr, dY, a8, hs, dZ, ht, hu, d0, cz, hv, hw, hx, hy, hz, hA int32
	var hB, d1, hC, hD, hE, d2, hF, T, hG, hH, hI, hJ, d3, av, a9, hK int32
	var ba, hL, hM, bb, aJ, aK, hN, hO, d4, hP, bc, hQ, d5, hR, d6, d7 int32
	var aw, bd, be, bf, hS, d8, d9, ea, eb, cA, cB, bg, bh, hT, hU, ec int32
	var ed, cC, cD, bi, ee, ef, eg, eh, ei, cE, ej, ek, cF, el, em, cG int32
	var en, eo, hV, cH, bj, r, cI, hW, ep, eq, hX, c, cJ, v, hY, hZ int32
	var h0, bk, aL, t, h1, er, h2, h3, h4, h5, h6, bl, h7, h8, h9, ia int32
	var bm, bn, aM, bo, ib, ic, id, ie, ig, ih, ii, aN, ij, es, ik, il int32
	var an, im, cK, in, io, bp, ip, cL, U, iq, ir, et, is, ao, it, iu int32
	var bq, iv, iw, ix, ap, iy, iz, eu, ev, br, iA, iB, iC, ew, iD, ex int32
	var aq, iE, ey, ez, iF, bs, bt, bu, bv, iG, iH, iI, iJ, iK, iL, bw int32
	var iM, iN, iO, eA, iP, x, iQ, iR, eB, bx, aO, iS, cM, cN, iT, iU int32
	var cO, iV, aP, ai, iW, ax, iX, iY, iZ, i0, i1, by, i2, i3, i4, i5 int32
	var ay, eC, eD, eE, i6, i7, i8, i9, ja, jb, jc, eF, jd, je, cP, bz int32
	var jf, jg, eG, eH, eI, eJ, bA, cQ, cR, eK, jh, bB, ji, jj, eL, aQ int32
	var bC, jk, eM, jl, eN, jm, jn, cS, jo, eO, jp, jq, jr, eP, cT, js int32
	var jt, ju, jv, jw, jx, jy, bD, jz, jA, jB, eQ, jC, N, jD, cU, bE int32
	var jE, jF, jG, bF, y, z, jH, jI, bG, jJ, bH, jK, jL, jM, jN, jO int32
	var bI, jP, jQ, jR, jS, aj, az, aR, eR, jT, jU, jV, jW, jX, jY, jZ int32
	var cV, j0, aA, j1, j2, eS, eT, eU, bJ, bK, j3, cW, eV, j4, eW, j5 int32
	var j6, j7, eX, j8, eY, bL, bM, j9, ka, cX, kb, eZ, kc, kd, e0, e1 int32
	var e2, e3, ke, kf, kg, kh, ki, kj, bN, kk, kl, km, e4, kn, V, ko int32
	var kp, bO, kq, bP, kr, ks, kt, ku, kv, bQ, kw, kx, ky, kz, ak, aB int32
	var aS, e5, kA, kB, kC, kD, kE, kF, kG, cY, kH, aC, kI, kJ, e6, e7 int32
	var e8, bR, bS, kK, cZ, e9, kL, fa, kM, kN, kO, fb, kP, fc, bT, bU int32
	var kQ, kR, c0, kS, fd, kT, kU, fe, ff, fg, fh, kV, kW, kX, kY, kZ int32
	var k0, bV, k1, k2, k3, fi, k4, G, k5, k6, fj, fk, c1, fl, fm, fn int32
	var bW, c2, aT, k7, k8, k9, bX, bY, la, c3, lb, lc, ld, le, lf, bZ int32
	var lg, lh, li, lj, c4, c5, fo, fp, lk, ll, lm, ln, lo, lp, lq, fq int32
	var lr, ls, aU, b0, b1, c6, lt, fr, lu, lv, fs, lw, lx, c7, ft, ly int32
	var lz, lA, lB, lC, lD, b2, lE, lF, lG, fu, lH, fv, fw, b3, lI, b4 int32
	var lJ, c8, c9, lK, lL, da, lM, b5, lN, db, dc, lO, lP, dd, lQ, fx int32
	var fy, A, B, W, X, al, lR, fz, fA, fB, lS, fC, lT, aV, b6, Y int32
	var lU, de, df, lV, lW, aW, lX, aD, lY, lZ, l3, l4, l5, b7, l6, l7 int32
	var l8, l9, aE, fD, fE, fF, ma, mb, mc, md, me, mf, mg, fG, mh, mi int32
	var dg, b8, mj, mk, fH, fI, fJ, fK, b9, dh, di, fL, ml, ca, mm, mn int32
	var fM, aX, cb, mo, fN, mp, fO, mq, mr, dj, ms, fP, mt, mu, mv, fQ int32
	var dk, mw, mx, my, mz, mA, mB, mC, cc, mD, mE, mF, fR, mG, O, mH int32
	var dl, cd, mI, mJ, mK, fS, ce, H, C, I, D, E, J, K, mL, mM int32
	var cf, mN, mO, dm, mP, mQ, mR, mS, mT, fT, mU, mV, fU, fV, mW, mX int32
	var mY, mZ, m0, m1, m2, fW, m3, m4, fX, m5, cg, ch, m6, m7, fY, ci int32
	var m8, fZ, m9, na, f0, dn, nb, nc, nd, ne, nf, ng, nh, f1, ni, nj int32
	var nk, f2, nl, am, nm, nn, f3, do, dp, dq, no, np, nq, f4, dr, cj int32
	var nr, f5, ns, ds, aY, nt, f6, f7, nu, nv, w, nw, nx, ny, nz, nA int32
	var nB, dt, nC, nD, nE, du, aZ, dv, nF, nG, nH, nI, nJ, nK, nL, f8 int32
	var nM, f9, dw, nN, ga, nO, nP, nQ, nR, nS, nT, nU, nV, dx, nW, nX int32
	var nY, gb, nZ, gc, n0, ck, n1, dy, dz, n2, n3, dA, n4, ar, n5, aF int32
	var n6, n7, n8, n9, oa, cl, ob, oc, od, oe, aG, gd, ge, gf, of, og int32
	var oh, oi, oj, ok, ol, gg, om, on, dB, cm, oo, op, gh, gi, gj, gk int32
	var cn, dC, dD, gl, oq, co, or, os, gm, a0, cp, ot, gn, ou, gp, ov int32
	var ow, dE, ox, gq, oy, oz, oA, gr, dF, oB, oC, oD, oE, oF, oG, oH int32
	var cq, oI, oJ, oK, gs, oL, Z, oM, oN, oO, aa, ab, ac, ad, ae, af int32
	var P, ag, ah, oP, cr, oQ, oR, oS, oT, oU, a1, oV, oW, oX, oY, oZ int32
	var aH, gt, gu, gv, dG, o0, o1, o2, o3, o4, o5, o6, dH, o7, o8, gw int32
	var o9, pa, cs, a2, as, pb, ct, pc, gx, pd, gy, pe, gz, pf, gA, pg int32
	var dI, cu, ph, dJ, pi, pj, a3, pk, gB, pl, pm, pn, po, pp, pq, pr int32
	var gC, gD, gE, ps, pt, pu, pv, pw, px, a4, py, pz, pA, pB, pC, e int32
	var f, g, h, i, j, k, l, n, o, pD, pE, pF, pG, pH, pI, L int32
	var pJ, pK, pL int32
	var pM, pN, pO, pP, pQ, pR, pS int64
	_, _, _, _ = pi, pj, pn, pp
	Q = 0
	gF = m.G1
	if gF == 2 {
		goto O
	}
	u = l0
	R = l1
	at = l2
	dK = Q
	dL = Q
	dM = Q
	a5 = Q
	dN = Q
	dO = Q
	aI = Q
	au = Q
P:
	gV = m.G1
	if gV == 2 {
		goto Q
	}
	d = Q
R:
	g2 = m.G1
	if g2 == 0 {
		goto S
	}
	s = dK
	cw = dL
	p = dM
	q = dN
	S = dO
T:
	g7 = m.G1
	if g7 == 0 {
		goto U
	}
	cx = cw
V:
	g8 = m.G1
	dS = 0
	if base.B2i32(g8 == dS)|base.B2i32(d == dS) != 0 {
		goto W
	}
	T = a5
X:
	hG = m.G1
	if hG == 0 {
		goto Y
	}
	av = cx
	a9 = aI
Z:
	hK = m.G1
	if hK == 0 {
		goto aa
	}
	bb = T
	aJ = a9
	aK = au
ab:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(d == 1) != 0 {
		goto ac
	}
	bc = bb
ad:
	hQ = m.G1
	if hQ == 0 {
		goto ae
	}
	d6 = av
	d7 = bc
af:
	aw = d6
	bd = d7
	be = aJ
	bf = aK
f:
	hS = m.G1
	if hS != 0 {
		goto ag
	}
	d8 = p + 16
	if aw != 0 {
		goto ah
	}
	d9 = d8
ai:
	ea = d8
	eb = d9
aj:
	cA = ea
	cB = be
	bg = bf
	bh = eb
j:
	hT = m.G1
	if hT == 0 {
		goto ak
	}
	bj = bh
	r = cA
	cI = cB
al:
	hW = m.G1
	if hW == 0 {
		goto am
	}
	c = bj
	cJ = cI
	v = bg
an:
	hY = m.G1
	if hY == 0 {
		goto ao
	}
	bk = u
	aL = at
	t = cJ
ap:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(d == 2) != 0 {
		goto aq
	}
	x = bk
ar:
	iQ = m.G1
	if iQ == 0 {
		goto as
	}
	bx = R
	aO = aL
at:
	iS = m.G1
	if iS == 0 {
		goto au
	}
	cN = bx
av:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 3) != 0 {
		goto aw
	}
ax:
	cO = cN
k:
	iV = m.G1
	if iV == 0 {
		goto ay
	}
	aP = cO
	ai = aO
az:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(d == 4) != 0 {
		goto aA
	}
	N = s
aB:
	jD = m.G1
	if jD == 0 {
		goto aC
	}
	bE = aP
aD:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(d == 5) != 0 {
		goto aE
	}
aF:
	jG = m.G1
	if jG == 0 {
		aa = x
		ab = bE
		ac = ai
		ad = N
		ae = c
		af = r
		P = q
		ag = t
		ah = v
		goto b
	}
	bF = bE
	y = ai
	z = N
l:
	jH = m.G1
	if jH == 0 {
		goto aG
	}
	bG = x
aH:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(d == 6) != 0 {
		goto aI
	}
	V = bG
aJ:
	ko = m.G1
	if ko == 0 {
		goto aK
	}
	bO = bF
aL:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(d == 7) != 0 {
		goto aM
	}
	G = q
aN:
	k5 = m.G1
	if k5 == 0 {
		goto aO
	}
	bW = V
	c2 = bO
	aT = v
aP:
	k7 = m.G1
	if k7 == 0 {
		goto aQ
	}
	bX = bW
	bY = c2
aR:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(d == 8) != 0 {
		goto aS
	}
	fv = bX
aT:
	fw = fv
	b3 = bY
aU:
	lI = m.G1
	if lI == 0 {
		goto aV
	}
	b4 = fw
aW:
	lJ = m.G1
	if lJ == 0 {
		goto aX
	}
	c9 = b4
aY:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(d == 9) != 0 {
		goto aZ
	}
a0:
	da = c9
m:
	lM = m.G1
	if lM == 0 {
		goto a1
	}
	b5 = da
a2:
	lN = m.G1
	if lN == 0 {
		goto a3
	}
	dc = b5
a4:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(d == 10) != 0 {
		goto a5
	}
a6:
	dd = dc
n:
	lQ = m.G1
	if lQ == 0 {
		goto a7
	}
	fx = dd
	fy = b3
	A = y
	B = z
	W = G
	X = t
	al = aT
a8:
	lR = m.G1
	if lR == 0 {
		goto a9
	}
	aV = fx
	b6 = fy
	Y = r
ba:
	lU = m.G1
	if lU == 0 {
		goto bb
	}
	df = b6
bc:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(d == 11) != 0 {
		goto bd
	}
be:
	aW = df
o:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(d == 12) != 0 {
		goto bf
	}
	O = aV
bg:
	mH = m.G1
	if mH == 0 {
		goto bh
	}
	cd = aW
bi:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(d == 13) != 0 {
		goto bj
	}
bk:
	mK = m.G1
	if mK == 0 {
		aa = O
		ab = cd
		ac = A
		ad = B
		ae = c
		af = Y
		P = W
		ag = X
		ah = al
		goto b
	}
	fS = O
	ce = cd
	H = A
	C = B
	I = c
	D = Y
	E = W
	J = X
	K = al
bl:
	mL = m.G1
	if mL == 0 {
		goto bm
	}
	cf = fS
bn:
	mN = m.G1
	if mN|cf == 0 {
		dr = ce
		cj = p + 16
		goto p
	}
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(d == 14) != 0 {
		goto bo
	}
	am = cf
bp:
	nm = m.G1
	if nm == 0 {
		goto bq
	}
	dq = ce
br:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(d == 15) != 0 {
		goto bs
	}
	f4 = am
bt:
	dr = dq
	cj = f4
p:
	nr = m.G1
	if nr == 0 {
		goto bu
	}
	ds = cj
	aY = dr
bv:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(d == 16) != 0 {
		goto bw
	}
	w = ds
bx:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(d == 17) != 0 {
		goto by
	}
	gc = aY
bz:
	n0 = m.G1
	if n0 == 0 {
		goto bA
	}
	ck = gc
bB:
	n1 = m.G1
	if n1 == 0 {
		goto bC
	}
	dz = ck
bD:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(d == 18) != 0 {
		goto bE
	}
bF:
	dA = dz
q:
	n4 = m.G1
	if n4 != 0 {
		goto bG
	}
	ar = w + 4
bH:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(d == 19) != 0 {
		goto bI
	}
	Z = C
bJ:
	oM = m.G1
	if oM == 0 {
		goto bK
	}
bL:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(d == 20) != 0 {
		goto bM
	}
bN:
	aa = w
	ab = ar
	ac = H
	ad = Z
	ae = I
	af = D
	P = E
	ag = J
	ah = K
b:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(d == 21) != 0 {
		goto bO
	}
r:
	pC = m.G1
	if pC == 0 {
		goto bP
	}
bQ:
	m.StepsLeft = b
	return
O:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 44
	gJ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(F)))
	gL = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(F)+16))
	gO = *(*int32)(unsafe.Add(a, uint32(F)+20))
	gP = *(*int32)(unsafe.Add(a, uint32(F)+24))
	gQ = *(*int32)(unsafe.Add(a, uint32(F)+28))
	gR = *(*int32)(unsafe.Add(a, uint32(F)+32))
	gS = *(*int32)(unsafe.Add(a, uint32(F)+36))
	gT = *(*int32)(unsafe.Add(a, uint32(F)+40))
	gU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	u = gK
	R = gU
	at = gL
	dK = gM
	dL = gN
	dM = gO
	a5 = gP
	dN = gQ
	dO = gR
	aI = gS
	au = gT
	goto P
a:
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = o
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH + 4
	pI = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(L))) = e
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = n
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL + 44
	m.StepsLeft = b
	return
Q:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	d = g1
	goto R
S:
	g3 = m.G0
	dP = 16
	cv = g3 - dP
	m.G0 = cv
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = u
	g4 = *(*int32)(unsafe.Add(a, uint32(u+24)))
	dQ = *(*int32)(unsafe.Add(a, uint32(u+dP)))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+2)))
	g6 = *(*int32)(unsafe.Add(a, uint32(u+28)))
	s = g6
	cw = base.B2i32(g5&1 == 0)
	p = dQ
	q = g4
	S = cv
	goto T
U:
	if cw == 0 {
		goto bR
	}
bS:
	cA = a5
	cB = aI
	bg = au
	bh = p + 16
	goto j
bT:
	cx = dR
	goto V
bR:
	dR = *(*int32)(unsafe.Add(a, uint32(p+96)))
	if dR != 0 {
		goto bT
	}
	goto bS
W:
	cy = 0
	g9 = m.G1
	if g9 == 2 {
		goto bU
	}
	dU = cy
	dV = cy
bV:
	hg = m.G1
	if hg == 2 {
		goto bW
	}
	dW = cy
bX:
	hn = m.G1
	if hn == 0 {
		goto bY
	}
	a6 = dU
	a7 = dV
bZ:
	hq = m.G1
	if hq == 0 {
		goto b0
	}
	a8 = a6
b1:
	hs = m.G1
	dZ = 0
	if base.B2i32(hs == dZ)|base.B2i32(dW == dZ) != 0 {
		goto b2
	}
	d0 = a8
b3:
	cz = d0
s:
	hv = m.G1
	if hv == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hF = m.G1
	if hF == 1 {
		e = u
		f = R
		g = at
		h = s
		i = cx
		j = a5
		k = q
		l = aI
		n = au
		o = 0
		goto a
	}
	T = d2
	goto X
bU:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 8
	hd = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = *(*int32)(unsafe.Add(a, uint32(dT)))
	hf = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	dU = he
	dV = hf
	goto bV
b5:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = 0
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = a8
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = a7
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 8
	d2 = 0
	goto t
bW:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	dW = hm
	goto bX
bY:
	ho = m.G0
	dX = ho - 16
	m.G0 = dX
	hp = *(*int32)(unsafe.Add(a, _consts[102]))
	a6 = hp
	a7 = dX
	goto bZ
b0:
	if a6 == 0 {
		goto b6
	}
	hr = *(*int32)(unsafe.Add(a, _consts[103]))
	if hr == 0 {
		cz = a6
		goto s
	}
	dY = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = dY
	a8 = dY
	goto b1
b6:
	cz = 18707968
	goto s
b2:
	m.StepsLeft = b - 1
	ht = Fn8859(m, a8)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		goto b5
	}
	d0 = ht
	goto b3
b4:
	m.G0 = a7 + 16
	d2 = cz
	goto t
Y:
	if T == 0 {
		goto u
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(T+72))))
	if hH != 0 {
		goto u
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(T+73))))
	if hI == 0 {
		cA = T
		cB = aI
		bg = au
		bh = p + 16
		goto j
	}
u:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	d3 = 0
	av = d3
	a9 = base.B2i32(hJ&1 == d3)
	goto Z
aa:
	if a9 != 0 {
		aw = av
		bd = T
		be = a9
		bf = au
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p+96)))
	hL = base.B2i32(ba == 0)
	if ba == 0 {
		aw = av
		bd = T
		be = ba
		bf = hL
		goto f
	}
	hM = *(*int32)(unsafe.Add(a, uint32(T)))
	bb = hM
	aJ = ba
	aK = S + 12
	goto ab
ac:
	m.StepsLeft = b - 1
	hO = Fn7458(m, aJ, bb, aK)
	a = m.M
	b = m.StepsLeft
	d4 = 1
	hP = m.G1
	if hP == d4 {
		e = u
		f = R
		g = at
		h = s
		i = av
		j = bb
		k = q
		l = aJ
		n = aK
		o = d4
		goto a
	}
	bc = hO
	goto ad
ae:
	d5 = base.B2i32(bc == 0)
	if bc == 0 {
		aw = av
		bd = d5
		be = aJ
		bf = aK
		goto f
	}
	hR = *(*int32)(unsafe.Add(a, uint32(S)+12))
	d6 = hR
	d7 = d5
	goto af
ag:
	ea = bd
	eb = aw
	goto aj
ah:
	d9 = aw
	goto ai
ak:
	hU = *(*int32)(unsafe.Add(a, uint32(u+32)))
	ec = *(*int32)(unsafe.Add(a, uint32(bh+20)))
	ed = S + 4
	cC = 0
	cD = *(*int32)(unsafe.Add(a, uint32(ec)))
	if cD <= cC {
		cH = cC
		goto v
	}
	if 174 < uint32(q) {
		goto b7
	}
	bi = q
b8:
	ee = *(*int32)(unsafe.Add(a, uint32(ec+12)))
	ef = 2
	eg = ee + cD<<(uint(ef)%32)
	eh = 1
	ei = cD - eh
	cE = bi & ei
	ej = *(*int32)(unsafe.Add(a, uint32(eg+cE<<(uint(ef)%32))))
	if bi != int32(uint32(ej)>>(uint(eh)%32)) {
		goto b9
	}
	eo = cE
ca:
	hV = *(*int32)(unsafe.Add(a, uint32(ee+eo<<2)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = hV
	cH = 1
v:
	bj = base.B2i32(cH == 0)
	r = hU
	cI = ed
	goto al
b7:
	bi = int32(uint32(q) >> 4)
	goto b8
b9:
	ek = cE
	cF = 1
	el = ej
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if el&1 == 0 {
		cH = cC
		goto v
	}
	em = 1
	cG = (ek + cF) & ei
	en = *(*int32)(unsafe.Add(a, uint32(eg+cG<<2)))
	if bi != int32(uint32(en)>>(uint(em)%32)) {
		ek = cG
		cF = cF + em
		el = en
		goto cb
	}
	eo = cG
	goto ca
am:
	if bj != 0 {
		fS = u
		ce = R
		H = at
		C = s
		I = bj
		D = r
		E = q
		J = cI
		K = bg
		goto bl
	}
	ep = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eq = ep + 8
	hX = *(*int32)(unsafe.Add(a, uint32(eq)))
	c = ep
	cJ = eq
	v = base.B2i32(hX != 10)
	goto an
ao:
	if v != 0 {
		fx = u
		fy = R
		A = at
		B = s
		W = q
		X = cJ
		al = v
		goto a8
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(u+40)))
	h0 = *(*int32)(unsafe.Add(a, uint32(u+36)))
	bk = S + 8
	aL = h0
	t = hZ
	goto ap
aq:
	er = 0
	h2 = m.G1
	if h2 == 2 {
		goto cc
	}
	bm = p
	bn = q
	aM = bk
	bo = er
cd:
	ib = m.G1
	if ib == 2 {
		goto ce
	}
	aN = er
cf:
	ij = m.G1
	es = 0
	if base.B2i32(ij == es)|base.B2i32(aN == es) != 0 {
		goto cg
	}
	an = bn
ch:
	im = m.G1
	if im != 0 {
		goto ci
	}
	cK = base.B2i32(an == 0)
cj:
	in = m.G1
	if in == 0 {
		goto ck
	}
	cL = cK
	U = an
cl:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(aN == 1) != 0 {
		goto cm
	}
	ao = bo
cn:
	it = m.G1
	if it == 0 {
		goto co
	}
	bq = cL
cp:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(aN == 2) != 0 {
		goto cq
	}
	ap = bq
cr:
	iy = m.G1
	if iy == 0 {
		goto cs
	}
	br = ap
ct:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(aN == 3) != 0 {
		goto cu
	}
	ew = br
cv:
	iD = m.G1
	if ew != 0 {
		goto cw
	}
	ex = 1
cx:
	if ex == 0 {
		ez = U
		goto cy
	}
	aq = U
c:
	iE = m.G1
	if iE != 0 {
		goto cz
	}
	ey = 0
cA:
	ez = ey
cy:
	iF = m.G1
	if iF == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iP = m.G1
	if iP == 1 {
		e = bk
		f = R
		g = aL
		h = s
		i = c
		j = r
		k = q
		l = t
		n = v
		o = 2
		goto a
	}
	x = eA
	goto ar
cc:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 16
	h6 = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	h8 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	bm = h7
	bn = ia
	aM = h8
	bo = h9
	goto cd
d:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = bv
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bs
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = bu
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 16
	eA = 0
	goto w
ce:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	aN = ii
	goto cf
cg:
	m.StepsLeft = b - 1
	ik = Fn8516(m, bm, bn)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		bs = bm
		bt = bn
		bu = bo
		bv = 0
		goto d
	}
	an = ik
	goto ch
ci:
	cK = bm
	goto cj
ck:
	if cK != 0 {
		aq = an
		goto c
	}
	io = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if io != 10 {
		aq = an
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(an+12)))
	ip = base.B2i32(bp == 0)
	if bp == 0 {
		aq = bp
		goto c
	}
	cL = ip
	U = bp
	goto cl
cm:
	m.StepsLeft = b - 1
	ir = Fn4015(m, U, 18087432)
	a = m.M
	b = m.StepsLeft
	et = 1
	is = m.G1
	if is == et {
		bs = cL
		bt = U
		bu = bo
		bv = et
		goto d
	}
	ao = ir
	goto cn
co:
	iu = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	bq = iu
	goto cp
cq:
	m.StepsLeft = b - 1
	iw = Fn4015(m, bq, 18087496)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		bs = bq
		bt = U
		bu = ao
		bv = 2
		goto d
	}
	ap = iw
	goto cr
cs:
	if ap != 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ao
	aq = U
	goto c
cD:
	*(*int32)(unsafe.Add(a, uint32(aM))) = ao
	ev = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if ev == 2 {
		aq = U
		goto c
	}
	br = ev
	goto ct
cC:
	pM = *(*int64)(unsafe.Add(a, uint32(ap+8)))
	iz = *(*int32)(unsafe.Add(a, _consts[80]))
	pN = *(*int64)(unsafe.Add(a, uint32(iz+192)))
	if pM == pN {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ao
	eu = ap + 8
	*(*int64)(unsafe.Add(a, uint32(eu))) = 0
	*(*int32)(unsafe.Add(a, uint32(ap+4))) = 2
	aq = eu
	goto c
cu:
	m.StepsLeft = b - 1
	iB = Fn8019(m, br)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		bs = br
		bt = U
		bu = ao
		bv = 3
		goto d
	}
	ew = iB
	goto cv
cw:
	ex = iD
	goto cx
cz:
	ey = aq
	goto cA
cB:
	eA = ez
	goto w
as:
	if R != 0 {
		bF = R
		y = aL
		z = s
		goto l
	}
	iR = base.B2i32(x == 0)
	if x == 0 {
		bF = iR
		y = aL
		z = s
		goto l
	}
	eB = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(eB+28))) = s
	bx = base.B2i32(s == 0)
	aO = eB
	goto at
au:
	if bx != 0 {
		cO = bx
		goto k
	}
	cM = s & 3
	if cM != 0 {
		cO = cM
		goto k
	}
	cN = cM
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4461(m, x, s)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		e = x
		f = cN
		g = aO
		h = s
		i = c
		j = r
		k = q
		l = t
		n = v
		o = 3
		goto a
	}
	goto ax
ay:
	aP = aO + 36
	ai = aO + 40
	goto az
aA:
	ax = 0
	iX = m.G1
	if iX == 2 {
		goto cE
	}
	ay = ai
	eC = ax
	eD = ax
	eE = ax
cF:
	i6 = m.G1
	if i6 == 2 {
		goto cG
	}
	eF = ax
cH:
	jd = m.G1
	if jd == 0 {
		goto cI
	}
	eJ = ax
	bA = eC
	cQ = eD
	cR = eE
	eK = ax
cJ:
	jh = m.G1
	if jh == 0 {
		goto cK
	}
	aQ = bA
	bC = cR
cL:
	jk = m.G1
	if aQ != 0 {
		goto cM
	}
	eM = 1
cN:
	if eM != 0 {
		goto cO
	}
	eO = aQ
cP:
	jp = m.G1
	if jp == 0 {
		goto cQ
	}
	eP = eO
cR:
	cT = eP
x:
	js = m.G1
	if js == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	jC = m.G1
	if jC == 1 {
		e = x
		f = aP
		g = ai
		h = s
		i = c
		j = r
		k = q
		l = t
		n = v
		o = 4
		goto a
	}
	N = eQ
	goto aB
cE:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 16
	i1 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(i1)))
	i2 = *(*int32)(unsafe.Add(a, uint32(by)))
	i3 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(by)+8))
	i5 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ay = i2
	eC = i4
	eD = i5
	eE = i3
	goto cF
cT:
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = 0
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 4
	jy = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ay
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = cQ
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 16
	eQ = 0
	goto y
cG:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 4
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	eF = jc
	goto cH
cI:
	je = m.G0
	cP = je - 16
	m.G0 = cP
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = bz
	jf = *(*int32)(unsafe.Add(a, uint32(bz)))
	jg = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	eG = 2
	eH = jf + jg<<(uint(eG)%32)
	eI = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	eJ = eH
	bA = eG
	cQ = cP
	cR = eI
	eK = base.B2i32(uint32(eH) <= uint32(eI))
	goto cJ
cK:
	if eK == 0 {
		goto cU
	}
cV:
	if ay == 0 {
		cT = bA
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	cT = bA
	goto x
cW:
	aQ = base.B2i32(ay == 0)
	bC = bB
	goto cL
cU:
	bB = cR
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bB+16)))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ji))))
	if jj&128 == 0 {
		goto cW
	}
	eL = bB + 28
	if uint32(eL) < uint32(eJ) {
		bB = eL
		goto cX
	}
	goto cV
cM:
	eM = jk
	goto cN
cO:
	jl = m.G1
	eN = 0
	if base.B2i32(jl == eN)|base.B2i32(eF == eN) != 0 {
		goto cY
	}
	cS = aQ
cZ:
	jo = m.G1
	if jo == 0 {
		goto c0
	}
c1:
	eO = cS
	goto cP
cY:
	m.StepsLeft = b - 1
	jm = Fn9039(m, bC)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		goto cT
	}
	cS = jm
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, uint32(ay))) = cS
	goto c1
cQ:
	jq = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	m.StepsLeft = b - 1
	jr = Fn5661(m, jq)
	a = m.M
	b = m.StepsLeft
	eP = jr
	goto cR
cS:
	m.G0 = cQ + 16
	eQ = cT
	goto y
aC:
	*(*int32)(unsafe.Add(a, uint32(aP))) = N
	if N == 0 {
		aa = x
		ab = aP
		ac = ai
		ad = N
		ae = c
		af = r
		P = q
		ag = t
		ah = v
		goto b
	}
	cU = N & 3
	if cU != 0 {
		aa = x
		ab = cU
		ac = ai
		ad = N
		ae = c
		af = r
		P = q
		ag = t
		ah = v
		goto b
	}
	bE = cU
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4461(m, x, N)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		e = x
		f = bE
		g = ai
		h = N
		i = c
		j = r
		k = q
		l = t
		n = v
		o = 5
		goto a
	}
	goto aF
aG:
	jI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bG = jI
	goto aH
aI:
	bH = 0
	jK = m.G1
	if jK == 2 {
		goto c2
	}
	aj = bG
	az = 18087432
	aR = bH
	eR = bH
c3:
	jT = m.G1
	if jT == 2 {
		goto c4
	}
	cV = bH
c5:
	j0 = m.G1
	if j0 != 0 {
		goto c6
	}
	aA = base.B2i32(aj == 0)
c7:
	j1 = m.G1
	if j1 == 0 {
		goto c8
	}
	eU = bH
	bJ = aR
	bK = aA
c9:
	j3 = m.G1
	if j3 == 0 {
		goto da
	}
db:
	j4 = m.G1
	eW = 0
	if base.B2i32(j4 == eW)|base.B2i32(cV == eW) != 0 {
		goto dc
	}
dd:
	j6 = m.G1
	if j6 == 0 {
		goto de
	}
df:
	j7 = m.G1
	if j7 == 0 {
		goto dg
	}
	bL = bJ
	bM = bK
g:
	j9 = m.G1
	if j9 == 0 {
		goto dh
	}
	cX = az
di:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(cV == 1) != 0 {
		goto dj
	}
dk:
	kd = m.G1
	if kd == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	kn = m.G1
	if kn == 1 {
		e = bG
		f = bF
		g = y
		h = z
		i = c
		j = r
		k = q
		l = t
		n = v
		o = 6
		goto a
	}
	V = e4
	goto aJ
c2:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 16
	jO = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(bI)))
	jQ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	jS = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aj = jP
	az = jQ
	aR = jS
	eR = jR
	goto c3
A:
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = e3
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 4
	kj = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aj
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = e0
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = e2
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = e1
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 16
	e4 = 0
	goto z
c4:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 4
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	cV = jZ
	goto c5
c6:
	aA = eR
	goto c7
c8:
	if aA != 0 {
		bL = aR
		bM = aA
		goto g
	}
	if aj&3 != 0 {
		bL = aR
		bM = aA
		goto g
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if j2&31 != 12 {
		bL = aR
		bM = aA
		goto g
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	eT = eS & -2
	eU = eT
	bJ = eS
	bK = eT
	goto c9
da:
	cW = eU
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az == cW {
		goto df
	}
	eV = *(*int32)(unsafe.Add(a, uint32(cW+52)))
	if eV != 0 {
		cW = eV
		goto dm
	}
	goto db
dc:
	m.StepsLeft = b - 1
	Fn4013(m, bK, az)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		e0 = az
		e1 = bJ
		e2 = bK
		e3 = 0
		goto A
	}
	goto dd
de:
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	eX = aj + 20
	if bJ&1 != 0 {
		goto dn
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = j8
do:
	e4 = eY
	goto z
dn:
	eY = eX
	goto do
dh:
	ka = *(*int32)(unsafe.Add(a, uint32(az)))
	cX = ka
	goto di
dj:
	m.StepsLeft = b - 1
	Fn4014(m, aj, cX)
	a = m.M
	b = m.StepsLeft
	eZ = 1
	kc = m.G1
	if kc == eZ {
		e0 = cX
		e1 = bL
		e2 = bM
		e3 = eZ
		goto A
	}
	goto dk
dl:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	kp = *(*int32)(unsafe.Add(a, uint32(V+8)))
	bO = kp
	goto aL
aM:
	bP = 0
	kr = m.G1
	if kr == 2 {
		goto dp
	}
	ak = bO
	aB = 18087496
	aS = bP
	e5 = bP
dq:
	kA = m.G1
	if kA == 2 {
		goto dr
	}
	cY = bP
ds:
	kH = m.G1
	if kH != 0 {
		goto dt
	}
	aC = base.B2i32(ak == 0)
du:
	kI = m.G1
	if kI == 0 {
		goto dv
	}
	e8 = bP
	bR = aS
	bS = aC
dw:
	kK = m.G1
	if kK == 0 {
		goto dx
	}
dy:
	kL = m.G1
	fa = 0
	if base.B2i32(kL == fa)|base.B2i32(cY == fa) != 0 {
		goto dz
	}
dA:
	kN = m.G1
	if kN == 0 {
		goto dB
	}
dC:
	kO = m.G1
	if kO == 0 {
		goto dD
	}
	bT = bR
	bU = bS
h:
	kQ = m.G1
	if kQ == 0 {
		goto dE
	}
	c0 = aB
dF:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(cY == 1) != 0 {
		goto dG
	}
dH:
	kU = m.G1
	if kU == 0 {
		goto dI
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	k4 = m.G1
	if k4 == 1 {
		e = V
		f = bO
		g = y
		h = z
		i = c
		j = r
		k = q
		l = t
		n = v
		o = 7
		goto a
	}
	G = fi
	goto aN
dp:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 16
	kv = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	kx = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ak = kw
	aB = kx
	aS = kz
	e5 = ky
	goto dq
C:
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = fh
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + 4
	k0 = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = ak
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = fe
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = fg
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = ff
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 16
	fi = 0
	goto B
dr:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 4
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	cY = kG
	goto ds
dt:
	aC = e5
	goto du
dv:
	if aC != 0 {
		bT = aS
		bU = aC
		goto h
	}
	if ak&3 != 0 {
		bT = aS
		bU = aC
		goto h
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if kJ&31 != 12 {
		bT = aS
		bU = aC
		goto h
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	e7 = e6 & -2
	e8 = e7
	bR = e6
	bS = e7
	goto dw
dx:
	cZ = e8
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB == cZ {
		goto dC
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(cZ+52)))
	if e9 != 0 {
		cZ = e9
		goto dJ
	}
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn4013(m, bS, aB)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		fe = aB
		ff = bR
		fg = bS
		fh = 0
		goto C
	}
	goto dA
dB:
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	fb = ak + 20
	if bR&1 != 0 {
		goto dK
	}
	kP = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = kP
dL:
	fi = fc
	goto B
dK:
	fc = fb
	goto dL
dE:
	kR = *(*int32)(unsafe.Add(a, uint32(aB)))
	c0 = kR
	goto dF
dG:
	m.StepsLeft = b - 1
	Fn4014(m, ak, c0)
	a = m.M
	b = m.StepsLeft
	fd = 1
	kT = m.G1
	if kT == fd {
		fe = c0
		ff = bT
		fg = bU
		fh = fd
		goto C
	}
	goto dH
dI:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	if G == 0 {
		goto D
	}
	pO = *(*int64)(unsafe.Add(a, uint32(G+8)))
	k6 = *(*int32)(unsafe.Add(a, _consts[80]))
	pP = *(*int64)(unsafe.Add(a, uint32(k6+192)))
	if pO == pP {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(G+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 2
D:
	fj = *(*int32)(unsafe.Add(a, uint32(V)))
	fk = 4
	c1 = V + fk
	fl = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(fj+fk))) = fl
	*(*int32)(unsafe.Add(a, uint32(fl))) = fj
	*(*int32)(unsafe.Add(a, uint32(c1))) = V
	*(*int32)(unsafe.Add(a, uint32(V))) = V
	fm = G + 16
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bW = base.B2i32(fm != fn)
	c2 = fn
	aT = c1
	goto aP
aQ:
	if bW != 0 {
		fw = bW
		b3 = c2
		goto aU
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(G)))
	k9 = *(*int32)(unsafe.Add(a, _consts[104]))
	bX = k9
	bY = k8
	goto aR
aS:
	c3 = 0
	lb = m.G1
	if lb == 2 {
		goto dM
	}
	c4 = bX
	c5 = bY
	fo = c3
	fp = c3
dN:
	lk = m.G1
	if lk == 2 {
		goto dO
	}
	fq = c3
dP:
	lr = m.G1
	if lr == 0 {
		goto dQ
	}
	b0 = c5
	b1 = fo
	c6 = fp
dR:
	lt = m.G1
	fr = 0
	if base.B2i32(lt == fr)|base.B2i32(fq == fr) != 0 {
		goto dS
	}
	fs = b0
dT:
	lw = m.G1
	if lw == 0 {
		goto dU
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	lH = m.G1
	if lH == 1 {
		e = bX
		f = bY
		g = y
		h = z
		i = c
		j = r
		k = G
		l = t
		n = aT
		o = 8
		goto a
	}
	fv = fu
	goto aT
dM:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 16
	lf = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(lf)))
	lg = *(*int32)(unsafe.Add(a, uint32(bZ)))
	lh = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	li = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	lj = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	c4 = lg
	c5 = lh
	fo = li
	fp = lj
	goto dN
dV:
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = 0
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 4
	lD = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = c4
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = c6
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG + 16
	fu = 0
	goto E
dO:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 4
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	fq = lq
	goto dP
dQ:
	ls = m.G0
	aU = ls - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = c5
	b0 = aU + 12
	b1 = aU
	c6 = aU + 8
	goto dR
dS:
	m.StepsLeft = b - 1
	lu = Fn4761(m, c4, b0, c6)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		goto dV
	}
	fs = lu
	goto dT
dU:
	lx = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	m.G0 = b1 + 16
	if fs != 0 {
		goto dW
	}
	c7 = 10
dX:
	if c7 == 10 {
		goto dY
	}
	ft = c7
dZ:
	fu = ft
	goto E
dW:
	c7 = lx
	goto dX
dY:
	ft = 2
	goto dZ
aV:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(c+8))) = z
	b4 = base.B2i32(z == 0)
	goto aW
aX:
	if b4 != 0 {
		da = b4
		goto m
	}
	c8 = z & 3
	if c8 != 0 {
		da = c8
		goto m
	}
	c9 = c8
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4461(m, p, z)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		e = c9
		f = b3
		g = y
		h = z
		i = c
		j = r
		k = G
		l = t
		n = aT
		o = 9
		goto a
	}
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = y
	b5 = base.B2i32(y == 0)
	goto a2
a3:
	if b5 != 0 {
		dd = b5
		goto n
	}
	db = y & 3
	if db != 0 {
		dd = db
		goto n
	}
	dc = db
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn4461(m, p, y)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		e = dc
		f = b3
		g = y
		h = z
		i = c
		j = r
		k = G
		l = t
		n = aT
		o = 10
		goto a
	}
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = t
	goto r
a9:
	*(*int32)(unsafe.Add(a, uint32(A))) = W
	fz = 4
	*(*int32)(unsafe.Add(a, uint32(A+fz))) = p
	fA = 12
	fB = c + fA
	lS = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(A+8))) = lS
	fC = c + fz
	lT = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(A+fA))) = lT
	*(*int32)(unsafe.Add(a, uint32(X))) = B
	aV = fC
	b6 = base.B2i32(B == 0)
	Y = fB
	goto ba
bb:
	if b6 != 0 {
		aW = b6
		goto o
	}
	de = B & 3
	if de != 0 {
		aW = de
		goto o
	}
	df = de
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn4461(m, p, B)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		e = aV
		f = df
		g = A
		h = B
		i = c
		j = Y
		k = W
		l = X
		n = al
		o = 11
		goto a
	}
	goto be
bf:
	aD = 0
	lY = m.G1
	if lY == 2 {
		goto d0
	}
	aE = aV
	fD = aD
	fE = aD
	fF = aD
d1:
	ma = m.G1
	if ma == 2 {
		goto d2
	}
	fG = aD
d3:
	mh = m.G1
	if mh == 0 {
		goto d4
	}
	fK = aD
	b9 = fD
	dh = fE
	di = fF
	fL = aD
d5:
	ml = m.G1
	if ml == 0 {
		goto d6
	}
	aX = b9
	cb = di
d7:
	mo = m.G1
	if aX != 0 {
		goto d8
	}
	fN = 1
d9:
	if fN != 0 {
		goto ea
	}
	fP = aX
eb:
	mt = m.G1
	if mt == 0 {
		goto ec
	}
	fQ = fP
ed:
	dk = fQ
F:
	mw = m.G1
	if mw == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	mG = m.G1
	if mG == 1 {
		e = aV
		f = aW
		g = A
		h = B
		i = c
		j = Y
		k = W
		l = X
		n = al
		o = 12
		goto a
	}
	O = fR
	goto bg
d0:
	lZ = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l4 - 16
	l5 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l6 = *(*int32)(unsafe.Add(a, uint32(b7)))
	l7 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	l9 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aE = l6
	fD = l8
	fE = l9
	fF = l7
	goto d1
ef:
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(my))) = 0
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 4
	mC = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aE
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = dh
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 16
	fR = 0
	goto G
d2:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 4
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	fG = mg
	goto d3
d4:
	mi = m.G0
	dg = mi - 16
	m.G0 = dg
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = b8
	mj = *(*int32)(unsafe.Add(a, uint32(b8)))
	mk = *(*int32)(unsafe.Add(a, uint32(b8+4)))
	fH = 2
	fI = mj + mk<<(uint(fH)%32)
	fJ = *(*int32)(unsafe.Add(a, uint32(b8+8)))
	fK = fI
	b9 = fH
	dh = dg
	di = fJ
	fL = base.B2i32(uint32(fI) <= uint32(fJ))
	goto d5
d6:
	if fL == 0 {
		goto eg
	}
eh:
	if aE == 0 {
		dk = b9
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	dk = b9
	goto F
ei:
	aX = base.B2i32(aE == 0)
	cb = ca
	goto d7
eg:
	ca = di
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mm = *(*int32)(unsafe.Add(a, uint32(ca+16)))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(mm))))
	if mn&128 == 0 {
		goto ei
	}
	fM = ca + 28
	if uint32(fM) < uint32(fK) {
		ca = fM
		goto ej
	}
	goto eh
d8:
	fN = mo
	goto d9
ea:
	mp = m.G1
	fO = 0
	if base.B2i32(mp == fO)|base.B2i32(fG == fO) != 0 {
		goto ek
	}
	dj = aX
el:
	ms = m.G1
	if ms == 0 {
		goto em
	}
en:
	fP = dj
	goto eb
ek:
	m.StepsLeft = b - 1
	mq = Fn9039(m, cb)
	a = m.M
	b = m.StepsLeft
	mr = m.G1
	if mr == 1 {
		goto ef
	}
	dj = mq
	goto el
em:
	*(*int32)(unsafe.Add(a, uint32(aE))) = dj
	goto en
ec:
	mu = *(*int32)(unsafe.Add(a, uint32(cb+8)))
	m.StepsLeft = b - 1
	mv = Fn5661(m, mu)
	a = m.M
	b = m.StepsLeft
	fQ = mv
	goto ed
ee:
	m.G0 = dh + 16
	fR = dk
	goto G
bh:
	*(*int32)(unsafe.Add(a, uint32(Y))) = O
	if O == 0 {
		aa = O
		ab = aW
		ac = A
		ad = B
		ae = c
		af = Y
		P = W
		ag = X
		ah = al
		goto b
	}
	dl = O & 3
	if dl != 0 {
		aa = O
		ab = dl
		ac = A
		ad = B
		ae = c
		af = Y
		P = W
		ag = X
		ah = al
		goto b
	}
	cd = dl
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn4461(m, p, O)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		e = O
		f = cd
		g = A
		h = B
		i = c
		j = Y
		k = W
		l = X
		n = al
		o = 13
		goto a
	}
	goto bk
bm:
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	cf = base.B2i32(mM&64 == 0)
	goto bn
bo:
	dm = 0
	mP = m.G1
	if mP == 2 {
		goto eo
	}
	fU = dm
	fV = dm
ep:
	mW = m.G1
	if mW == 2 {
		goto eq
	}
	fW = dm
er:
	m3 = m.G1
	if m3 == 0 {
		goto es
	}
	cg = fU
	ch = fV
et:
	m6 = m.G1
	if m6 == 0 {
		goto eu
	}
	ci = cg
ev:
	m8 = m.G1
	fZ = 0
	if base.B2i32(m8 == fZ)|base.B2i32(fW == fZ) != 0 {
		goto ew
	}
	f0 = ci
ex:
	dn = f0
H:
	nb = m.G1
	if nb == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	nl = m.G1
	if nl == 1 {
		e = cf
		f = ce
		g = H
		h = C
		i = I
		j = D
		k = E
		l = J
		n = K
		o = 14
		goto a
	}
	am = f2
	goto bp
eo:
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS - 8
	mT = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(mT)))
	mU = *(*int32)(unsafe.Add(a, uint32(fT)))
	mV = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	fU = mU
	fV = mV
	goto ep
ez:
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = 0
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng + 4
	nh = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = ci
	*(*int32)(unsafe.Add(a, uint32(f1)+4)) = ch
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 8
	f2 = 0
	goto I
eq:
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ - 4
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	fW = m2
	goto er
es:
	m4 = m.G0
	fX = m4 - 16
	m.G0 = fX
	m5 = *(*int32)(unsafe.Add(a, _consts[102]))
	cg = m5
	ch = fX
	goto et
eu:
	if cg == 0 {
		goto eA
	}
	m7 = *(*int32)(unsafe.Add(a, _consts[103]))
	if m7 == 0 {
		dn = cg
		goto H
	}
	fY = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = fY
	ci = fY
	goto ev
eA:
	dn = 18707968
	goto H
ew:
	m.StepsLeft = b - 1
	m9 = Fn8859(m, ci)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == 1 {
		goto ez
	}
	f0 = m9
	goto ex
ey:
	m.G0 = ch + 16
	f2 = dn
	goto I
bq:
	nn = base.B2i32(am == 0)
	if am == 0 {
		dp = nn
		goto i
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(am+72))))
	if f3 != 0 {
		dp = f3
		goto i
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(am+73))))
	if do != 0 {
		dp = do
		goto i
	}
	dr = do
	cj = p + 16
	goto p
i:
	dq = dp
	goto br
bs:
	m.StepsLeft = b - 1
	np = Fn3386(m, p, am)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		e = am
		f = dq
		g = H
		h = C
		i = I
		j = D
		k = E
		l = J
		n = K
		o = 15
		goto a
	}
	f4 = np
	goto bt
bu:
	f5 = cj + 20
	ns = *(*int32)(unsafe.Add(a, uint32(f5)))
	ds = f5
	aY = ns
	goto bv
bw:
	f6 = 1
	f7 = 16
	m.StepsLeft = b - 1
	nu = Fn4469(m, f6, f7)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == f6 {
		e = ds
		f = aY
		g = H
		h = C
		i = I
		j = D
		k = E
		l = J
		n = K
		o = f7
		goto a
	}
	w = nu
	goto bx
by:
	nx = m.G1
	if nx == 2 {
		goto eB
	}
	du = aY
	aZ = E
	dv = w
eC:
	nF = m.G1
	if nF == 2 {
		goto eD
	}
	f8 = 0
eE:
	nM = m.G1
	if nM == 0 {
		goto eF
	}
	dw = aZ
eG:
	nN = m.G1
	ga = 0
	if base.B2i32(nN == ga)|base.B2i32(f8 == ga) != 0 {
		goto eH
	}
eI:
	nP = m.G1
	if nP == 0 {
		goto eJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	nZ = m.G1
	if nZ == 1 {
		e = w
		f = aY
		g = H
		h = C
		i = I
		j = D
		k = E
		l = J
		n = K
		o = 17
		goto a
	}
	gc = gb
	goto bz
eB:
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA - 12
	nB = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(nB)))
	nC = *(*int32)(unsafe.Add(a, uint32(dt)))
	nD = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	du = nC
	aZ = nD
	dv = nE
	goto eC
eK:
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = 0
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU + 4
	nV = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = du
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(dx)+8)) = dv
	nW = m.G2
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nY + 12
	gb = 0
	goto J
eD:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 4
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	f8 = nL
	goto eE
eF:
	if 174 < uint32(aZ) {
		goto eL
	}
	f9 = aZ
eM:
	dw = f9
	goto eG
eL:
	f9 = int32(uint32(aZ) >> 4)
	goto eM
eH:
	m.StepsLeft = b - 1
	Fn7970(m, du, dw, dv)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		goto eK
	}
	goto eI
eJ:
	gb = 1
	goto J
bA:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(w))) = D
	ck = base.B2i32(C == 0)
	goto bB
bC:
	if ck != 0 {
		dA = ck
		goto q
	}
	dy = C & 3
	if dy != 0 {
		dA = dy
		goto q
	}
	dz = dy
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn4461(m, p, C)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		e = w
		f = dz
		g = H
		h = C
		i = I
		j = D
		k = E
		l = J
		n = K
		o = 18
		goto a
	}
	goto bF
bG:
	ar = dA
	goto bH
bI:
	aF = 0
	n6 = m.G1
	if n6 == 2 {
		goto eN
	}
	aG = ar
	gd = aF
	ge = aF
	gf = aF
eO:
	of = m.G1
	if of == 2 {
		goto eP
	}
	gg = aF
eQ:
	om = m.G1
	if om == 0 {
		goto eR
	}
	gk = aF
	cn = gd
	dC = ge
	dD = gf
	gl = aF
eS:
	oq = m.G1
	if oq == 0 {
		goto eT
	}
	a0 = cn
	cp = dD
eU:
	ot = m.G1
	if a0 != 0 {
		goto eV
	}
	gn = 1
eW:
	if gn != 0 {
		goto eX
	}
	gq = a0
eY:
	oy = m.G1
	if oy == 0 {
		goto eZ
	}
	gr = gq
e0:
	dF = gr
K:
	oB = m.G1
	if oB == 0 {
		goto e1
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	oL = m.G1
	if oL == 1 {
		e = w
		f = ar
		g = H
		h = C
		i = I
		j = D
		k = E
		l = J
		n = K
		o = 19
		goto a
	}
	Z = gs
	goto bJ
eN:
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 - 16
	oa = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(oa)))
	ob = *(*int32)(unsafe.Add(a, uint32(cl)))
	oc = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	od = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	oe = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aG = ob
	gd = od
	ge = oe
	gf = oc
	goto eO
e2:
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = 0
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG + 4
	oH = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aG
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = dC
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK + 16
	gs = 0
	goto L
eP:
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi - 4
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	gg = ol
	goto eQ
eR:
	on = m.G0
	dB = on - 16
	m.G0 = dB
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dB)+12)) = cm
	oo = *(*int32)(unsafe.Add(a, uint32(cm)))
	op = *(*int32)(unsafe.Add(a, uint32(cm+4)))
	gh = 2
	gi = oo + op<<(uint(gh)%32)
	gj = *(*int32)(unsafe.Add(a, uint32(cm+8)))
	gk = gi
	cn = gh
	dC = dB
	dD = gj
	gl = base.B2i32(uint32(gi) <= uint32(gj))
	goto eS
eT:
	if gl == 0 {
		goto e3
	}
e4:
	if aG == 0 {
		dF = cn
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	dF = cn
	goto K
e5:
	a0 = base.B2i32(aG == 0)
	cp = co
	goto eU
e3:
	co = dD
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	or = *(*int32)(unsafe.Add(a, uint32(co+16)))
	os = int32(*(*uint8)(unsafe.Add(a, uint32(or))))
	if os&128 == 0 {
		goto e5
	}
	gm = co + 28
	if uint32(gm) < uint32(gk) {
		co = gm
		goto e6
	}
	goto e4
eV:
	gn = ot
	goto eW
eX:
	ou = m.G1
	gp = 0
	if base.B2i32(ou == gp)|base.B2i32(gg == gp) != 0 {
		goto e7
	}
	dE = a0
e8:
	ox = m.G1
	if ox == 0 {
		goto e9
	}
fa:
	gq = dE
	goto eY
e7:
	m.StepsLeft = b - 1
	ov = Fn9039(m, cp)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		goto e2
	}
	dE = ov
	goto e8
e9:
	*(*int32)(unsafe.Add(a, uint32(aG))) = dE
	goto fa
eZ:
	oz = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	m.StepsLeft = b - 1
	oA = Fn5661(m, oz)
	a = m.M
	b = m.StepsLeft
	gr = oA
	goto e0
e1:
	m.G0 = dC + 16
	gs = dF
	goto L
bK:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = Z
	if Z == 0 {
		aa = w
		ab = ar
		ac = H
		ad = Z
		ae = I
		af = D
		P = E
		ag = J
		ah = K
		goto b
	}
	if Z&3 != 0 {
		aa = w
		ab = ar
		ac = H
		ad = Z
		ae = I
		af = D
		P = E
		ag = J
		ah = K
		goto b
	}
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn4461(m, p, Z)
	a = m.M
	b = m.StepsLeft
	oO = m.G1
	if oO == 1 {
		e = w
		f = ar
		g = H
		h = Z
		i = I
		j = D
		k = E
		l = J
		n = K
		o = 20
		goto a
	}
	goto bN
bO:
	cr = 0
	oQ = m.G1
	if oQ == 2 {
		goto fb
	}
	aH = P
	gt = p
	gu = cr
	gv = cr
	dG = cr
fc:
	o0 = m.G1
	if o0 == 2 {
		goto fd
	}
	dH = cr
fe:
	o7 = m.G1
	if o7 == 0 {
		goto ff
	}
	cs = gt
	a2 = gu
	as = gv
fg:
	pb = m.G1
	if pb == 0 {
		goto fh
	}
	ct = cs
fi:
	pc = m.G1
	gx = 0
	if base.B2i32(pc == gx)|base.B2i32(dH == gx) != 0 {
		goto fj
	}
fk:
	gy = ct
fl:
	pe = m.G1
	if pe == 0 {
		goto fm
	}
	dI = gy
	cu = dG
fn:
	ph = m.G1
	if ph == 0 {
		goto fo
	}
	a3 = dI
fp:
	pk = m.G1
	if base.B2i32(pk == 0)|base.B2i32(dH == 1) != 0 {
		goto fq
	}
fr:
	pm = m.G1
	if pm == 0 {
		goto fs
	}
e:
	pq = m.G1
	if pq == 0 {
		goto ft
	}
M:
	pB = m.G1
	if pB == 1 {
		e = aa
		f = ab
		g = ac
		h = ad
		i = ae
		j = af
		k = P
		l = ag
		n = ah
		o = 21
		goto a
	}
	goto r
fb:
	oR = m.G2
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = oT - 20
	oU = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(oU)))
	oV = *(*int32)(unsafe.Add(a, uint32(a1)))
	oW = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	oX = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	oY = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	oZ = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	aH = oV
	gt = oW
	gu = oZ
	gv = oX
	dG = oY
	goto fc
N:
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = gE
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw + 4
	px = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = aH
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = gC
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = gD
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = a2
	py = m.G2
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(py))) = pA + 20
	goto M
fd:
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 - 4
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	dH = o6
	goto fe
ff:
	o8 = m.G0
	gw = o8 - 16
	m.G0 = gw
	o9 = *(*int32)(unsafe.Add(a, _consts[80]))
	pa = *(*int32)(unsafe.Add(a, _consts[81]))
	cs = pa
	a2 = o9
	as = gw
	goto fg
fh:
	if cs != 0 {
		gy = cs
		goto fl
	}
	ct = as + 8
	goto fi
fj:
	m.StepsLeft = b - 1
	Fn9079(m, ct)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		gC = ct
		gD = dG
		gE = 0
		goto N
	}
	goto fk
fm:
	gz = a2 + 740
	pf = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = pf + 1
	gA = a2 + 720
	m.StepsLeft = b - 1
	pg = Fn7968(m, gA, aH, as+12)
	a = m.M
	b = m.StepsLeft
	dI = base.B2i32(pg == 0)
	cu = gA
	goto fn
fo:
	if dI != 0 {
		goto e
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if dJ&1 == 0 {
		a3 = dJ
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(dJ&-2))) = 0
	pi = 18726864
	pQ = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, _consts[105])) = pQ + 1
	m.StepsLeft = b - 1
	pj = Fn7971(m, cu, aH)
	a = m.M
	b = m.StepsLeft
	goto e
fq:
	m.StepsLeft = b - 1
	Fn7499(m, a3, 4706)
	a = m.M
	b = m.StepsLeft
	gB = 1
	pl = m.G1
	if pl == gB {
		gC = a3
		gD = cu
		gE = gB
		goto N
	}
	goto fr
fs:
	pn = 18726864
	pR = *(*int64)(unsafe.Add(a, _consts[105]))
	pS = int64(*(*uint32)(unsafe.Add(a, uint32(a3+12))))
	*(*int64)(unsafe.Add(a, _consts[105])) = pR + pS
	po = *(*int32)(unsafe.Add(a, uint32(a2+736)))
	if po == aH {
		goto e
	}
	m.StepsLeft = b - 1
	pp = Fn7971(m, cu, aH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7490(m, a3)
	a = m.M
	b = m.StepsLeft
	goto e
ft:
	pr = *(*int32)(unsafe.Add(a, _consts[81]))
	if pr == 0 {
		goto fu
	}
fv:
	m.G0 = as + 16
	goto M
fu:
	m.StepsLeft = b - 1
	Fn9082(m, as+8)
	a = m.M
	b = m.StepsLeft
	goto fv
bP:
	m.G0 = S + 16
	goto bQ
}
func Fn8594(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, V, W, X, Y, Z, d, aa, ab, ac, ad, ae, af, h, i, l int32
	var n, o, p, ag, ah, ai, aj, ak, al, am, q, an, v, ao, ap, j int32
	var aq, ar, w, r, x, y, z, c, g, k, s, A, B, as, C, at int32
	var au, av, aw, ax, ay, az, D, aA, aB, aC, aD, aE, aF, aG, E, aH int32
	var aI, F, G, t, aJ, H, I, aK, aL, aM, aN, aO, aP, aQ, J, aR int32
	var aS, aT, aU, aV, K, aW, aX, aY, L, u, aZ, N, O, P, Q, R int32
	var S, T, a0, a1, a2, a3, a4, a5, e, a6, a7, a8 int32
	var U int64
	f = 0
	V = m.G1
	if V == 2 {
		goto b
	}
	h = l0
	i = l1
	l = f
	n = f
	o = f
	p = f
c:
	ag = m.G1
	if ag == 2 {
		goto d
	}
	q = f
e:
	an = m.G1
	v = 0
	if base.B2i32(an == v)|base.B2i32(q == v) != 0 {
		goto f
	}
	j = n
g:
	aq = m.G1
	ar = m.G1
	if ar != 0 {
		goto h
	}
	w = h + 8
	r = *(*int32)(unsafe.Add(a, uint32(w)))
	x = 28
	y = r - x
	z = *(*int32)(unsafe.Add(a, uint32(r+4)))
	c = r
	g = z
	k = y
	s = w
	A = base.B2i32(uint32(z+x) < uint32(y))
i:
	if A != 0 {
		goto j
	}
	B = 1
k:
	if B != 0 {
		goto l
	}
m:
	aY = m.G1
	if aY == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 24
	Z = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = aa
	i = af
	l = ab
	n = ac
	o = ad
	p = ae
	goto c
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = T
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = S
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 24
	m.StepsLeft = b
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
	m.StepsLeft = b - 1
	ao = Fn5644(m, i)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		O = h
		P = i
		Q = l
		R = n
		S = p
		T = 0
		goto a
	}
	j = ao
	goto g
h:
	c = h
	g = i
	k = l
	s = p
	A = o
	goto i
j:
	B = aq
	goto k
l:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(q == 1) != 0 {
		goto o
	}
p:
	aX = m.G1
	if aX == 0 {
		goto q
	}
	goto m
o:
	C = 0
	at = m.G1
	if at == 2 {
		goto r
	}
	D = C
s:
	aA = m.G1
	if aA == 2 {
		goto t
	}
	E = C
u:
	aH = m.G1
	if aH == 0 {
		goto v
	}
	t = D
w:
	aJ = m.G1
	H = 0
	if base.B2i32(aJ == H)|base.B2i32(E == H) != 0 {
		goto x
	}
y:
	aL = m.G1
	if aL == 0 {
		goto z
	}
A:
	K = 1
	aW = m.G1
	if aW == K {
		O = c
		P = g
		Q = k
		R = j
		S = s
		T = K
		goto a
	}
	goto p
r:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	D = az
	goto s
B:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + J
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = t
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + J
	goto A
t:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	E = aG
	goto u
v:
	aI = m.G0
	F = aI - 16
	m.G0 = F
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = G
	t = G
	goto w
x:
	I = 1
	m.StepsLeft = b - 1
	Fn8591(m, t, I)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == I {
		goto B
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	L = 8
	U = 0
	*(*int64)(unsafe.Add(a, uint32(c-L))) = U
	u = 12
	aZ = *(*int32)(unsafe.Add(a, uint32(c+u)))
	N = g + L
	*(*int32)(unsafe.Add(a, uint32(N))) = 2040070179
	*(*int64)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c-u))) = N
	*(*int32)(unsafe.Add(a, uint32(c-20))) = j
	*(*int32)(unsafe.Add(a, uint32(c-24))) = g + u
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(c-16))) = aZ
	m.StepsLeft = b
	return j
}
func Fn8877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, dg, dh, di, dj, dk, y, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var V, W, bY, N, F, z, D, C, bZ, du, dv, dw, dx, dy, dz, dA int32
	var e, dB, dC, b0, X, Y, dD, ak, dE, b1, u, dF, b2, dG, b3, b4 int32
	var b5, aN, aO, dH, al, aP, aQ, dI, b6, b7, dJ, dK, aR, b8, aS, dL int32
	var aT, dM, b9, dN, dO, dP, dQ, dR, dS, dT, ca, dU, dV, dW, dX, dY int32
	var dZ, d0, cb, d1, d2, am, d3, cc, d4, d5, aU, d6, d7, d8, d9, ea int32
	var eb, cd, ec, ed, ee, ef, eg, ce, cf, eh, cg, s, c, Z, ei, ej int32
	var ek, O, el, em, en, ch, v, aV, eo, ep, eq, P, er, ci, es, cj int32
	var ck, aW, t, et, eu, ev, Q, ew, cl, ex, cm, cn, aX, d, ey, ez int32
	var eA, R, eB, co, eC, cp, cq, aY, f, eD, eE, eF, aa, eG, eH, cr int32
	var g, an, eI, eJ, cs, ao, eK, ap, ct, eL, eM, eN, eO, cu, G, eP int32
	var eQ, eR, aZ, eS, eT, cv, a0, H, eU, eV, eW, cw, a1, a2, eX, eY int32
	var eZ, cx, aq, ar, e0, e1, e2, cy, e3, cz, cA, a3, a4, e4, cB, cC int32
	var a5, e5, e6, e7, a6, e8, S, cD, ab, e9, as, cE, fa, fb, fc, fd int32
	var cF, at, fe, ff, fg, cG, fh, cH, cI, cJ, a7, a8, fi, au, cK, cL int32
	var a9, ba, fj, fk, fl, bb, fm, T, I, cM, ac, fn, cN, ad, U, fo int32
	var cO, fp, fq, fr, cP, av, fs, ft, fu, cQ, fv, cR, cS, cT, cU, bc int32
	var bd, be, fw, fx, fy, ae, cV, cW, bf, bg, fz, fA, fB, bh, fC, af int32
	var aw, cX, cY, ax, fD, fE, fF, bi, ag, ah, fG, cZ, fH, fI, fJ, c0 int32
	var ay, fK, fL, fM, bj, A, bk, bl, bm, fN, fO, ai, fP, bn, fQ, fR int32
	var c1, az, fS, bo, c2, fT, fU, bp, c3, fV, fW, bq, c4, fX, fY, c5 int32
	var aA, fZ, br, bs, aB, f0, f1, f2, bt, bu, bv, bw, bx, f3, f4, f5 int32
	var by, f6, aC, bz, bA, bB, bC, bD, bE, bF, f7, c6, f8, f9, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, ga, c7, c8, bO, gb, gc, gd, c9, w, ge int32
	var h, i, j, k, l, n, o, p, q, gf, gg, gh, gi, gj, gk, B int32
	var gl, gm, gn int32
	var gp, x, aD, da, J, aj, K, aE, aF, db, bP, aG, dc, dd, L, de int64
	var aH, bQ, aI, aJ, df, aK, bR, aL, bS, bT, aM, bU, bV, bW, bX, r int64
	_ = fL
	E = 0
	dg = m.G1
	if dg == 2 {
		goto k
	}
	V = l0
	W = l1
	bY = l2
	N = E
	F = E
	z = E
	D = E
	C = E
	bZ = E
	x = 0
l:
	du = m.G1
	if du == 2 {
		goto m
	}
	e = E
n:
	dB = m.G1
	if dB == 0 {
		goto o
	}
	X = bY
	Y = bZ
p:
	dD = m.G1
	if dD == 0 {
		goto q
	}
	ak = V
r:
	dE = m.G1
	if dE == 0 {
		goto s
	}
	al = ak
	aP = W
	aQ = X
t:
	dI = m.G1
	b6 = 0
	if base.B2i32(dI == b6)|base.B2i32(e == b6) != 0 {
		goto u
	}
v:
	dK = m.G1
	if dK == 0 {
		goto w
	}
	aR = al
	b8 = aP
	aS = aQ
x:
	dL = m.G1
	if dL != 0 {
		goto y
	}
	aT = 2
z:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	cg = aR
B:
	s = cg
	c = aT
	Z = aS
c:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	O = Z
D:
	el = m.G1
	if el == 0 {
		goto E
	}
	v = O
	aV = N
F:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	P = aV
H:
	er = m.G1
	if er == 0 {
		goto I
	}
	aW = P
	t = F
J:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	Q = aW
L:
	ew = m.G1
	if ew == 0 {
		goto M
	}
	aX = Q
	d = D
N:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
	R = aX
P:
	eB = m.G1
	if eB == 0 {
		goto Q
	}
	aY = R
	f = C
R:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	aa = aY
T:
	eG = m.G1
	if eG == 0 {
		goto U
	}
	g = aa
	an = z
V:
	eI = m.G1
	if eI == 0 {
		goto W
	}
	ao = an
X:
	eK = m.G1
	if eK == 0 {
		goto Y
	}
	ap = ao
	J = x
Z:
	ct = 1
	eL = m.G1
	if eL|ap == 0 {
		G = base.I32_wrap_i64(J)<<(uint(ct)%32) | ct
		goto aa
	}
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	cu = ap
ac:
	G = cu
aa:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 8) != 0 {
		goto ad
	}
	aZ = v
ae:
	eS = m.G1
	if eS == 0 {
		goto af
	}
	a0 = aZ
	H = G
	K = J
ag:
	eU = m.G1
	if eU == 0 {
		goto ah
	}
	a1 = a0
	a2 = H
	aE = K
ai:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(e == 9) != 0 {
		goto aj
	}
	cx = a1
ak:
	aq = a2
	aF = aE
	ar = cx
al:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(e == 10) != 0 {
		goto am
	}
	cy = ar
an:
	e3 = m.G1
	if e3 == 0 {
		goto ao
	}
	cA = cy
ap:
	a3 = cA
	a4 = aq
	db = aF
aq:
	e4 = m.G1
	if e4 == 0 {
		goto ar
	}
	a5 = s
	aG = db
as:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(e == 11) != 0 {
		goto at
	}
	a6 = a5
au:
	e8 = m.G1
	if e8 == 0 {
		w = a6
		goto b
	}
	S = a6
	cD = a3
	ab = a4
	dc = aG
av:
	e9 = m.G1
	if e9 == 0 {
		goto aw
	}
	as = cD
	L = dc
ax:
	cE = 1
	fa = m.G1
	if fa|as == 0 {
		at = base.I32_wrap_i64(L)<<(uint(cE)%32) | cE
		goto ay
	}
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 12) != 0 {
		goto az
	}
	cF = as
aA:
	at = cF
ay:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(e == 13) != 0 {
		goto aB
	}
	cG = at
aC:
	fh = m.G1
	if fh == 0 {
		goto aD
	}
	cI = cG
aE:
	cJ = S
	a7 = cI
	a8 = ab
	de = L
aF:
	fi = m.G1
	if fi == 0 {
		goto aG
	}
	a9 = cJ
	ba = c
	aH = de
aH:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(e == 14) != 0 {
		goto aI
	}
	bb = a9
aJ:
	fm = m.G1
	if fm == 0 {
		w = bb
		goto b
	}
	T = bb
	I = ba
	cM = a7
	ac = a8
	bQ = aH
aK:
	fn = m.G1
	if fn == 0 {
		goto aL
	}
	ad = cM
	U = t
aM:
	fo = m.G1
	if fo == 0 {
		goto aN
	}
	aI = bQ
aO:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(e == 15) != 0 {
		goto aP
	}
	cP = ad
aQ:
	aJ = aI
	av = cP
aR:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(e == 16) != 0 {
		goto aS
	}
	cQ = av
aT:
	fv = m.G1
	if fv == 0 {
		goto aU
	}
	cS = cQ
aV:
	cT = T
	cU = I
	bc = cS
	bd = U
	be = ac
	df = aJ
aW:
	fw = m.G1
	if fw == 0 {
		goto aX
	}
	bf = cT
	bg = cU
	aK = df
aY:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(e == 17) != 0 {
		goto aZ
	}
	bh = bf
a0:
	fC = m.G1
	if fC == 0 {
		w = bh
		goto b
	}
	af = bh
	aw = bg
	cX = bc
	cY = bd
	ax = be
	bR = aK
a1:
	fD = m.G1
	if fD == 0 {
		goto a2
	}
	ag = cX
	ah = cY
a3:
	fG = m.G1
	if fG == 0 {
		goto a4
	}
	aL = bR
a5:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(e == 18) != 0 {
		goto a6
	}
	c0 = ag
a7:
	bS = aL
	ay = c0
a8:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(e == 19) != 0 {
		goto a9
	}
ba:
	bj = af
	A = aw
	bk = ay
	bl = ah
	bm = ax
	bT = bS
bb:
	fN = m.G1
	if fN == 0 {
		goto bc
	}
	aB = bj
bd:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(e == 20) != 0 {
		goto be
	}
bf:
	f2 = m.G1
	if f2 == 0 {
		goto bg
	}
	bt = aB
	bu = A
	bv = bk
	bw = bl
	bx = bm
	aM = bT
bh:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(e == 21) != 0 {
		goto bi
	}
	by = bt
bj:
	f6 = m.G1
	if f6 == 0 {
		w = by
		goto b
	}
	aC = by
	bz = bu
	bA = bv
	bB = g
	bC = bw
	bD = bx
	bE = d
	bF = f
	bU = aM
bk:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(e == 22) != 0 {
		goto bl
	}
bm:
	f9 = m.G1
	if f9 == 0 {
		goto bn
	}
	bG = aC
	bH = bz
	bI = bA
	bJ = bB
	bK = bC
	bL = bD
	bM = bE
	bN = bF
	bV = bU
e:
	ga = m.G1
	if ga == 0 {
		goto bo
	}
	bO = bG
	bX = bV
bp:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(e == 23) != 0 {
		goto bq
	}
	c9 = bO
br:
	w = c9
b:
	ge = m.G1
	if ge == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 44
	dk = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(y)))
	dm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gp = *(*int64)(unsafe.Add(a, uint32(y)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(y)+20))
	do = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dq = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dr = *(*int32)(unsafe.Add(a, uint32(y)+36))
	ds = *(*int32)(unsafe.Add(a, uint32(y)+40))
	dt = *(*int32)(unsafe.Add(a, uint32(y)+4))
	V = dl
	W = dt
	bY = dm
	N = dn
	F = do
	z = dp
	D = dq
	C = dr
	bZ = ds
	x = gp
	goto l
a:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = q
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = Y
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 44
	m.StepsLeft = b
	return 0
m:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	e = dA
	goto n
o:
	dC = m.G0
	b0 = dC - 16
	m.G0 = b0
	X = base.B2i32(2 <= uint32(V))
	Y = b0
	goto p
q:
	if X != 0 {
		aC = V
		bz = W
		bA = X
		bB = N
		bC = F
		bD = z
		bE = D
		bF = C
		bU = x
		goto bk
	}
	ak = base.B2i32(V != 1)
	goto r
s:
	if ak != 0 {
		aR = ak
		b8 = W
		aS = X
		goto x
	}
	b1 = 2
	u = *(*int32)(unsafe.Add(a, uint32(W)))
	if u&255 == 14 {
		goto bt
	}
	dF = base.B2i32(u == 0)
	if u == 0 {
		aN = dF
		aO = u
		goto f
	}
	b2 = u & 3
	if b2 != 0 {
		aN = b2
		aO = u
		goto f
	}
	dG = *(*int32)(unsafe.Add(a, uint32(u)))
	if dG&31 == 20 {
		goto bu
	}
	b3 = 2
	b4 = *(*int32)(unsafe.Add(a, uint32(u)))
	b5 = base.B2i32(b4&31 == 8)
	if b4&31 == 8 {
		s = u
		c = b3
		Z = b5
		goto c
	}
	aN = b3
	aO = b5
f:
	dH = *(*int32)(unsafe.Add(a, _consts[34]))
	al = dH
	aP = aN
	aQ = aO
	goto t
bt:
	s = b1
	c = u
	Z = u
	goto c
bu:
	s = b1
	c = u
	Z = u
	goto c
u:
	b7 = 0
	m.StepsLeft = b - 1
	Fn3987(m, al, 16845271, b7)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		h = al
		i = aP
		j = aQ
		k = N
		l = F
		n = z
		o = D
		p = C
		r = x
		q = b7
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aT = b8
	goto z
A:
	b9 = 0
	dN = m.G1
	if dN == 2 {
		goto bv
	}
	ca = b9
bw:
	dU = m.G1
	if dU == 2 {
		goto bx
	}
	cb = b9
by:
	d1 = m.G1
	if d1 == 0 {
		goto bz
	}
	am = ca
bA:
	d3 = m.G1
	cc = 0
	if base.B2i32(d3 == cc)|base.B2i32(cb == cc) != 0 {
		goto bB
	}
	aU = am
bC:
	d6 = m.G1
	if d6 == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cf = 1
	eh = m.G1
	if eh == cf {
		h = aR
		i = aT
		j = aS
		k = N
		l = F
		n = z
		o = D
		p = C
		r = x
		q = cf
		goto a
	}
	cg = ce
	goto B
bv:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	ca = dT
	goto bw
bE:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = 0
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	cd = 4
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + cd
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = am
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + cd
	ce = 0
	goto g
bx:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	cb = d0
	goto by
bz:
	d2 = *(*int32)(unsafe.Add(a, _consts[3]))
	am = d2
	goto bA
bB:
	m.StepsLeft = b - 1
	d4 = Fn4457(m, am, 8, 40)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		goto bE
	}
	aU = d4
	goto bC
bD:
	*(*int64)(unsafe.Add(a, uint32(aU+12))) = 2
	ce = aU
	goto g
C:
	m.StepsLeft = b - 1
	ej = Fn7933(m, 16805988, 28)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		h = s
		i = c
		j = Z
		k = N
		l = F
		n = z
		o = D
		p = C
		r = x
		q = 2
		goto a
	}
	O = ej
	goto D
E:
	em = base.B2i32(O&1 == 0)
	if O&1 == 0 {
		goto bF
	}
	ch = O<<8 | 14
bG:
	v = ch
	aV = em
	goto F
bF:
	m.StepsLeft = b - 1
	en = Fn7939(m, O)
	a = m.M
	b = m.StepsLeft
	ch = en
	goto bG
G:
	m.StepsLeft = b - 1
	ep = Fn7933(m, 16808635, 21)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		h = s
		i = c
		j = v
		k = aV
		l = F
		n = z
		o = D
		p = C
		r = x
		q = 3
		goto a
	}
	P = ep
	goto H
I:
	if P&1 != 0 {
		goto bH
	}
	m.StepsLeft = b - 1
	es = Fn7939(m, P)
	a = m.M
	b = m.StepsLeft
	cj = P
	ck = es
bI:
	aW = cj
	t = ck
	goto J
bH:
	ci = P << 8
	cj = ci
	ck = ci | 14
	goto bI
K:
	m.StepsLeft = b - 1
	eu = Fn7933(m, 16868480, 17)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		h = s
		i = c
		j = v
		k = aW
		l = t
		n = z
		o = D
		p = C
		r = x
		q = 4
		goto a
	}
	Q = eu
	goto L
M:
	if Q&1 != 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	ex = Fn7939(m, Q)
	a = m.M
	b = m.StepsLeft
	cm = Q
	cn = ex
bK:
	aX = cm
	d = cn
	goto N
bJ:
	cl = Q << 8
	cm = cl
	cn = cl | 14
	goto bK
O:
	m.StepsLeft = b - 1
	ez = Fn7933(m, 16895162, 13)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		h = s
		i = c
		j = v
		k = aX
		l = t
		n = z
		o = d
		p = C
		r = x
		q = 5
		goto a
	}
	R = ez
	goto P
Q:
	if R&1 != 0 {
		goto bL
	}
	m.StepsLeft = b - 1
	eC = Fn7939(m, R)
	a = m.M
	b = m.StepsLeft
	cp = R
	cq = eC
bM:
	aY = cp
	f = cq
	goto R
bL:
	co = R << 8
	cp = co
	cq = co | 14
	goto bM
S:
	m.StepsLeft = b - 1
	eE = Fn7933(m, 16863999, 16)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		h = s
		i = c
		j = v
		k = aY
		l = t
		n = z
		o = d
		p = f
		r = x
		q = 6
		goto a
	}
	aa = eE
	goto T
U:
	if aa&1 != 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	eH = Fn7939(m, aa)
	a = m.M
	b = m.StepsLeft
	cr = eH
bO:
	g = cr
	an = base.B2i32(c != v)
	goto V
bN:
	cr = aa<<8 | 14
	goto bO
W:
	if an != 0 {
		ao = base.B2i32(s == 2)
		goto X
	}
	aD = *(*int64)(unsafe.Add(a, _consts[105]))
	eJ = base.B2i32(1073741823 < uint64(aD))
	if 1073741823 < uint64(aD) {
		bt = eJ
		bu = c
		bv = v
		bw = t
		bx = an
		aM = aD
		goto bh
	}
	cs = 1
	w = base.I32_wrap_i64(aD)<<(uint(cs)%32) | cs
	goto b
Y:
	if ao != 0 {
		a0 = v
		H = ao
		K = x
		goto ag
	}
	da = *(*int64)(unsafe.Add(a, _consts[105]))
	ap = base.B2i32(1073741823 < uint64(da))
	J = da
	goto Z
ab:
	m.StepsLeft = b - 1
	eN = Fn3282(m, J)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		h = s
		i = c
		j = v
		k = g
		l = t
		n = ap
		o = d
		p = f
		r = J
		q = 7
		goto a
	}
	cu = eN
	goto ac
ad:
	m.StepsLeft = b - 1
	eQ = Fn4769(m, s, v, G)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		h = s
		i = c
		j = v
		k = g
		l = t
		n = G
		o = d
		p = f
		r = J
		q = 8
		goto a
	}
	aZ = eQ
	goto ae
af:
	if c == t {
		bG = s
		bH = c
		bI = aZ
		bJ = g
		bK = t
		bL = G
		bM = d
		bN = f
		bV = J
		goto e
	}
	aj = *(*int64)(unsafe.Add(a, _consts[106]))
	eT = base.B2i32(1073741823 < uint64(aj))
	if 1073741823 < uint64(aj) {
		a1 = eT
		a2 = G
		aE = aj
		goto ai
	}
	cv = 1
	aq = G
	aF = aj
	ar = base.I32_wrap_i64(aj)<<(uint(cv)%32) | cv
	goto al
ah:
	if c == t {
		bG = s
		bH = c
		bI = a0
		bJ = g
		bK = t
		bL = H
		bM = d
		bN = f
		bV = K
		goto e
	}
	eV = base.B2i32(c == d)
	if c == d {
		a3 = eV
		a4 = H
		db = K
		goto aq
	}
	eW = base.B2i32(c == f)
	if c == f {
		cJ = s
		a7 = eW
		a8 = H
		de = K
		goto aF
	}
	cw = base.B2i32(c == g)
	if c == g {
		cT = s
		cU = c
		bc = cw
		bd = t
		be = H
		df = K
		goto aW
	}
	bj = s
	A = c
	bk = cw
	bl = t
	bm = H
	bT = K
	goto bb
aj:
	m.StepsLeft = b - 1
	eY = Fn3282(m, aE)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		h = s
		i = c
		j = a1
		k = g
		l = t
		n = a2
		o = d
		p = f
		r = aE
		q = 9
		goto a
	}
	cx = eY
	goto ak
am:
	m.StepsLeft = b - 1
	e1 = Fn4769(m, s, t, ar)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		h = s
		i = c
		j = ar
		k = g
		l = t
		n = aq
		o = d
		p = f
		r = aF
		q = 10
		goto a
	}
	cy = e1
	goto an
ao:
	cz = base.B2i32(c != d)
	if c != d {
		S = s
		cD = cz
		ab = aq
		dc = aF
		goto av
	}
	cA = cz
	goto ap
ar:
	bP = *(*int64)(unsafe.Add(a, _consts[107]))
	cB = base.B2i32(1073741823 < uint64(bP))
	if cB != 0 {
		a5 = cB
		aG = bP
		goto as
	}
	cC = 1
	w = base.I32_wrap_i64(bP)<<(uint(cC)%32) | cC
	goto b
at:
	m.StepsLeft = b - 1
	e6 = Fn3282(m, aG)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		h = a5
		i = c
		j = a3
		k = g
		l = t
		n = a4
		o = d
		p = f
		r = aG
		q = 11
		goto a
	}
	a6 = e6
	goto au
aw:
	dd = *(*int64)(unsafe.Add(a, _consts[107]))
	as = base.B2i32(1073741823 < uint64(dd))
	L = dd
	goto ax
az:
	m.StepsLeft = b - 1
	fc = Fn3282(m, L)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		h = S
		i = c
		j = as
		k = g
		l = t
		n = ab
		o = d
		p = f
		r = L
		q = 12
		goto a
	}
	cF = fc
	goto aA
aB:
	m.StepsLeft = b - 1
	ff = Fn4769(m, S, d, at)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		h = S
		i = c
		j = at
		k = g
		l = t
		n = ab
		o = d
		p = f
		r = L
		q = 13
		goto a
	}
	cG = ff
	goto aC
aD:
	cH = base.B2i32(c != f)
	if c != f {
		T = S
		I = c
		cM = cH
		ac = ab
		bQ = L
		goto aK
	}
	cI = cH
	goto aE
aG:
	au = *(*int32)(unsafe.Add(a, _consts[108]))
	cK = base.B2i32(1073741823 < uint32(au))
	if cK != 0 {
		a9 = au
		ba = cK
		aH = base.I64_extend_i32_u(au)
		goto aH
	}
	cL = 1
	w = au<<(uint(cL)%32) | cL
	goto b
aI:
	m.StepsLeft = b - 1
	fk = Fn3282(m, aH)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		h = a9
		i = ba
		j = a7
		k = g
		l = t
		n = a8
		o = d
		p = f
		r = aH
		q = 14
		goto a
	}
	bb = fk
	goto aJ
aL:
	cN = *(*int32)(unsafe.Add(a, _consts[108]))
	ad = cN
	U = base.B2i32(1073741823 < uint32(cN))
	goto aM
aN:
	cO = 1
	if U == 0 {
		aJ = bQ
		av = ad<<(uint(cO)%32) | cO
		goto aR
	}
	aI = base.I64_extend_i32_u(ad)
	goto aO
aP:
	m.StepsLeft = b - 1
	fq = Fn3282(m, aI)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		h = T
		i = I
		j = ad
		k = g
		l = U
		n = ac
		o = d
		p = f
		r = aI
		q = 15
		goto a
	}
	cP = fq
	goto aQ
aS:
	m.StepsLeft = b - 1
	ft = Fn4769(m, T, f, av)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		h = T
		i = I
		j = av
		k = g
		l = U
		n = ac
		o = d
		p = f
		r = aJ
		q = 16
		goto a
	}
	cQ = ft
	goto aT
aU:
	cR = base.B2i32(I != g)
	if I != g {
		af = T
		aw = I
		cX = cR
		cY = U
		ax = ac
		bR = aJ
		goto a1
	}
	cS = cR
	goto aV
aX:
	fx = *(*int32)(unsafe.Add(a, _consts[109]))
	fy = *(*int32)(unsafe.Add(a, _consts[110]))
	if fy != 0 {
		goto bP
	}
	ae = 0
bQ:
	cV = base.B2i32(1073741823 < uint32(ae))
	if cV == 0 {
		goto bR
	}
	bf = ae
	bg = cV
	aK = base.I64_extend_i32_u(ae)
	goto aY
bP:
	ae = fx
	goto bQ
bR:
	cW = 1
	w = ae<<(uint(cW)%32) | cW
	goto b
aZ:
	m.StepsLeft = b - 1
	fA = Fn3282(m, aK)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		h = bf
		i = bg
		j = bc
		k = g
		l = bd
		n = be
		o = d
		p = f
		r = aK
		q = 17
		goto a
	}
	bh = fA
	goto a0
a2:
	fE = *(*int32)(unsafe.Add(a, _consts[109]))
	fF = *(*int32)(unsafe.Add(a, _consts[110]))
	if fF != 0 {
		goto bS
	}
	bi = 0
bT:
	ag = bi
	ah = base.B2i32(1073741823 < uint32(bi))
	goto a3
bS:
	bi = fE
	goto bT
a4:
	cZ = 1
	if ah == 0 {
		bS = bR
		ay = ag<<(uint(cZ)%32) | cZ
		goto a8
	}
	aL = base.I64_extend_i32_u(ag)
	goto a5
a6:
	m.StepsLeft = b - 1
	fI = Fn3282(m, aL)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		h = af
		i = aw
		j = ag
		k = g
		l = ah
		n = ax
		o = d
		p = f
		r = aL
		q = 18
		goto a
	}
	c0 = fI
	goto a7
a9:
	m.StepsLeft = b - 1
	fL = Fn4769(m, af, g, ay)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		h = af
		i = aw
		j = ay
		k = g
		l = ah
		n = ax
		o = d
		p = f
		r = bS
		q = 19
		goto a
	}
	goto ba
bc:
	if A == 2 {
		w = bj
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = 0
	fP = m.G0
	bn = fP - 16
	if A == ai {
		goto d
	}
	if A&3 != 0 {
		goto d
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if fQ&31 != 20 {
		goto d
	}
	fR = *(*int32)(unsafe.Add(a, uint32(A+16)))
	bs = fR
h:
	*(*int32)(unsafe.Add(a, uint32(Y))) = bs
	aB = fO
	goto bd
d:
	if 44799 < uint32(A) {
		goto bU
	}
	c1 = 8
bV:
	az = int32(uint32(A) >> (uint(c1) % 32))
	if az == 0 {
		br = ai
		goto i
	}
	fS = *(*int32)(unsafe.Add(a, _consts[84]))
	if uint32(fS) <= uint32(az) {
		br = ai
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = bo
	c2 = bo + 20
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(bo+16))))
	if fT&1 == 0 {
		goto bW
	}
	bp = c2
bX:
	c3 = int32(uint32(az) >> 9)
	fV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if uint32(fV) <= uint32(c3) {
		aA = ai
		goto j
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	bq = *(*int32)(unsafe.Add(a, uint32(fW+c3<<2)))
	if bq == 0 {
		aA = ai
		goto j
	}
	c4 = bq + 20
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(bq+16))))
	if fX&1 != 0 {
		goto bY
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = fY
bZ:
	aA = c5 + az&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = bn + 12
	if aA == 0 {
		goto b0
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	br = fZ
i:
	bs = br
	goto h
bU:
	c1 = 12
	goto bV
bW:
	fU = *(*int32)(unsafe.Add(a, uint32(c2)))
	bp = fU
	goto bX
bY:
	c5 = c4
	goto bZ
b0:
	bs = 0
	goto h
be:
	m.StepsLeft = b - 1
	Fn3987(m, aB, 16995255, Y)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		h = aB
		i = A
		j = bk
		k = g
		l = bl
		n = bm
		o = d
		p = f
		r = bT
		q = 20
		goto a
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	m.StepsLeft = b - 1
	f4 = Fn3282(m, aM)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		h = bt
		i = bu
		j = bv
		k = g
		l = bw
		n = bx
		o = d
		p = f
		r = aM
		q = 21
		goto a
	}
	by = f4
	goto bj
bl:
	c6 = 1
	m.StepsLeft = b - 1
	Fn8595(m, aC, 0, c6)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == c6 {
		h = aC
		i = bz
		j = bA
		k = bB
		l = bC
		n = bD
		o = bE
		p = bF
		r = bU
		q = 22
		goto a
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	bW = *(*int64)(unsafe.Add(a, _consts[106]))
	c7 = base.B2i32(1073741823 < uint64(bW))
	if c7 != 0 {
		bO = c7
		bX = bW
		goto bp
	}
	c8 = 1
	w = base.I32_wrap_i64(bW)<<(uint(c8)%32) | c8
	goto b
bq:
	m.StepsLeft = b - 1
	gc = Fn3282(m, bX)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		h = bO
		i = bH
		j = bI
		k = bJ
		l = bK
		n = bL
		o = bM
		p = bN
		r = bX
		q = 23
		goto a
	}
	c9 = gc
	goto br
bs:
	m.G0 = Y + 16
	m.StepsLeft = b
	return w
}
func Fn9394(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var A, dN, dO, dP, dQ, dR, q, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var b, f, bY, bZ, b0, b1, b2, ar, J, d1, d2, d3, d4, d5, d6, d7 int32
	var n, d8, d9, b3, b4, b5, E, ba, e, c, ea, b6, K, X, eb, as int32
	var b7, ec, bb, bc, b8, at, g, h, bd, ed, ee, ef, L, au, eg, b9 int32
	var eh, av, aw, ei, ca, ej, ek, be, el, Y, cb, em, cc, cd, Z, ax int32
	var en, eo, bf, bg, bh, ep, eq, er, es, et, eu, ev, ew, ce, ex, cf int32
	var cg, ey, ez, ch, eA, eB, ci, eC, eD, cj, ck, eE, eF, eG, bi, eH int32
	var cl, eI, eJ, eK, eL, eM, eN, eO, aa, cm, eP, cn, N, bj, ay, eQ int32
	var co, cp, bk, cq, bl, eR, eS, cr, eT, az, bm, eU, ab, eV, eW, eX int32
	var eY, eZ, aA, e0, e1, e2, e3, ac, F, cs, ct, e4, e5, e6, e7, e8 int32
	var e9, fa, cu, fb, cv, cw, aB, cx, cy, fc, fd, cz, O, fe, bn, cA int32
	var cB, aC, bo, bp, ff, cC, fg, fh, cD, B, fi, cE, cF, fj, fk, fl int32
	var fm, fn, fo, aD, fp, fq, fr, fs, ft, bq, br, bs, bt, fu, cG, i int32
	var ad, cH, cI, cJ, fv, ae, cK, cL, bu, cM, aE, o, j, bv, k, fw int32
	var fx, fy, P, aF, fz, cN, fA, aG, aH, fB, fC, fD, bw, fE, af, cO int32
	var fF, cP, cQ, ag, aI, fG, fH, bx, by, fI, fJ, fK, fL, fM, fN, fO int32
	var fP, cR, fQ, cS, cT, fR, fS, cU, fT, fU, cV, fV, fW, cW, cX, fX int32
	var fY, fZ, bz, f0, cY, f1, f2, f3, f4, f5, f6, f7, ah, f8, cZ, ai int32
	var aJ, f9, ga, c0, c1, G, gb, aK, C, gc, c2, c3, c4, c5, aj, aL int32
	var ak, gd, ge, c6, gf, aM, bA, gg, al, gh, gi, gj, gk, gl, aN, gm int32
	var gn, gp, gq, am, H, c7, c8, gr, gs, gt, gu, gv, gw, gx, c9, gy int32
	var da, db, aO, dc, dd, gz, gA, de, Q, gB, bB, df, dg, aP, bC, bD int32
	var gC, dh, gD, gE, di, D, gF, dj, dk, gG, gH, gI, gJ, gK, gL, aQ int32
	var gM, gN, gO, gP, gQ, aR, aS, aT, aU, gR, dl, R, dm, dn, aV, aW int32
	var aX, gS, gT, do, gU, dp, dq, an, bE, aY, gV, dr, ds, S, gW, T int32
	var ao, ap, I, dt, bF, bG, bH, bI, bJ, aZ, bK, bL, bM, bN, gX, gY int32
	var gZ, du, bO, bP, p, a0, a1, a2, g0, dv, g1, dw, dx, dy, dz, U int32
	var a3, a4, V, g2, dA, a5, g3, g4, g5, dB, g6, dC, dD, bQ, a6, g7 int32
	var dE, dF, aq, bR, bS, W, g8, bT, g9, ha, hb, dG, hc, dH, dI, bU int32
	var a7, hd, bV, dJ, he, dK, dL, bW, hf, dM, l, hg, r, s, t, u int32
	var v, w, x, y, hh, hi, hj, hk, hl, hm, z, hn, ho, hp int32
	var a8, hq, hr, hs, ht, hu, hv, hw, hx, a9, hy, hz, hA, hB, hC, hD int64
	var hE, hF, bX, hG, hH int64
	A = 0
	dN = m.G1
	if dN == 2 {
		goto z
	}
	b = l0
	f = l1
	bY = A
	bZ = A
	b0 = A
	b1 = A
	b2 = A
	ar = A
	J = A
A:
	d1 = m.G1
	if d1 == 2 {
		goto B
	}
	n = A
C:
	d8 = m.G1
	if d8 == 0 {
		goto D
	}
	E = bY
	ba = bZ
	e = b0
	c = b1
E:
	ea = m.G1
	if ea == 0 {
		goto F
	}
	K = ba
	X = b2
G:
	eb = m.G1
	if eb == 0 {
		goto H
	}
	at = E
	g = K
	h = X
	bd = ar
I:
	ed = m.G1
	if ed == 0 {
		goto J
	}
	L = at
	au = bd
K:
	eg = m.G1
	if eg == 0 {
		goto L
	}
	av = L
	aw = au
M:
	ei = m.G1
	ca = 0
	if base.B2i32(ei == ca)|base.B2i32(n == ca) != 0 {
		goto N
	}
	be = av
O:
	el = m.G1
	if el == 0 {
		N = be
		bj = g
		ay = aw
		goto l
	}
	Y = be
	cb = aw
P:
	em = m.G1
	if em == 0 {
		goto Q
	}
	cd = cb
R:
	Z = Y
	ax = cd
S:
	en = m.G1
	if en == 0 {
		goto T
	}
	bg = Z
	bh = ax
U:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(n == 1) != 0 {
		goto V
	}
	cn = bg
W:
	N = cn
	bj = g
	ay = bh
l:
	eQ = m.G1
	if eQ == 0 {
		goto X
	}
	cp = bj
Y:
	bk = N
	cq = cp
	bl = ay
Z:
	eR = m.G1
	if eR == 0 {
		goto aa
	}
	az = f
	bm = cq
ab:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(n == 2) != 0 {
		goto ac
	}
ad:
	ft = m.G1
	if ft == 0 {
		goto ae
	}
	bq = az
	br = bk
	bs = bm
	bt = bl
m:
	fu = m.G1
	if fu == 0 {
		goto af
	}
	i = bq
	ad = br
	cH = bs
	cI = h
	cJ = bt
ag:
	fv = m.G1
	if fv == 0 {
		goto ah
	}
	aE = ad
	o = cH
	j = cI
	bv = cJ
	k = J
ai:
	fw = m.G1
	if fw == 0 {
		goto aj
	}
	P = aE
	aF = bv
ak:
	fz = m.G1
	if fz == 0 {
		goto al
	}
	aG = P
	aH = aF
am:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(n == 3) != 0 {
		goto an
	}
	bw = aG
ao:
	fE = m.G1
	if fE == 0 {
		ai = bw
		aJ = aH
		goto n
	}
	af = bw
	cO = aH
ap:
	fF = m.G1
	if fF == 0 {
		goto aq
	}
	cQ = cO
ar:
	ag = af
	aI = cQ
as:
	fG = m.G1
	if fG == 0 {
		goto at
	}
	bx = ag
	by = aI
au:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(n == 4) != 0 {
		goto av
	}
	cZ = bx
aw:
	ai = cZ
	aJ = by
n:
	f9 = m.G1
	if f9 == 0 {
		goto ax
	}
	c0 = aJ
ay:
	c1 = ai
	G = c0
az:
	gb = m.G1
	if gb == 0 {
		goto aA
	}
	c4 = c1
	c5 = o
aB:
	aj = c4
	aL = c5
	ak = G
e:
	gd = m.G1
	if gd == 0 {
		goto aC
	}
	aM = i
	bA = aL
aD:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(n == 5) != 0 {
		goto aE
	}
aF:
	gQ = m.G1
	if gQ == 0 {
		goto aG
	}
	aR = aM
	aS = aj
	aT = bA
	aU = ak
f:
	gR = m.G1
	if gR == 0 {
		goto aH
	}
	R = aR
	dm = aS
	dn = aT
	aV = j
	aW = aU
	aX = k
aI:
	gS = m.G1
	if gS == 0 {
		goto aJ
	}
	an = dm
	bE = dn
	aY = e
aK:
	gV = m.G1
	if gV == 0 {
		goto aL
	}
	bJ = an
	aZ = bE
	bK = aY
	bL = aV
	bM = aW
	bN = aX
aM:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(n == 6) != 0 {
		goto aN
	}
	du = bK
aO:
	bO = bJ
	bP = aZ
	p = du
	a0 = bL
	a1 = bM
	a2 = bN
o:
	g0 = m.G1
	if g0 == 0 {
		goto aP
	}
	U = R
	a3 = bO
	a4 = bP
	V = p
aQ:
	g2 = m.G1
	if g2 == 0 {
		goto aR
	}
	a5 = a4
aS:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(n == 7) != 0 {
		goto aT
	}
aU:
	g5 = m.G1
	if g5 == 0 {
		goto aV
	}
	dC = a5
	dD = V
aW:
	bQ = dC
	a6 = dD
p:
	g7 = m.G1
	if g7 == 0 {
		goto aX
	}
	aq = U
	bR = a3
	bS = bQ
	W = a6
aY:
	g8 = m.G1
	if g8 == 0 {
		goto aZ
	}
	bT = bS
a0:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(n == 8) != 0 {
		goto a1
	}
a2:
	hb = m.G1
	if hb == 0 {
		goto a3
	}
	dH = b
	dI = W
a4:
	bU = dH
	a7 = dI
q:
	hd = m.G1
	if hd == 0 {
		goto a5
	}
	bV = bU
	dJ = a7
a6:
	he = m.G1
	if he == 0 {
		goto a7
	}
	dL = bV
a8:
	bW = dL
r:
	hf = m.G1
	if hf != 0 {
		goto a9
	}
	dM = 0
ba:
	l = dM
a:
	hg = m.G1
	if hg == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 36
	dR = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(q)))
	dT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(q)+20))
	dX = *(*int32)(unsafe.Add(a, uint32(q)+24))
	dY = *(*int32)(unsafe.Add(a, uint32(q)+28))
	dZ = *(*int32)(unsafe.Add(a, uint32(q)+32))
	d0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b = dS
	f = d0
	bY = dT
	bZ = dU
	b0 = dV
	b1 = dW
	b2 = dY
	ar = dX
	J = dZ
	goto A
b:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = y
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(z))) = b
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = x
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 36
	m.StepsLeft = d
	return 0
B:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	n = d7
	goto C
D:
	d9 = m.G0
	b3 = d9 - 160
	m.G0 = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b+176)))
	b5 = f + 1
	E = b4
	ba = base.B2i32(uint32(b5) < uint32(b4))
	e = b5
	c = b3
	goto E
F:
	if ba != 0 {
		b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		K = b6
		X = base.B2i32(b6 == 36)
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b+204))) = e
	l = 154
	goto a
H:
	if X != 0 {
		i = f
		ad = E
		cH = K
		cI = X
		cJ = ar
		goto ag
	}
	if K == 123 {
		R = f
		dm = E
		dn = K
		aV = X
		aW = ar
		aX = J
		goto aI
	}
	if K != 64 {
		bV = b
		dJ = e
		goto a6
	}
	as = f + 2
	if uint32(E) <= uint32(as) {
		goto bc
	}
	b7 = f + 3
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if ec == 64 {
		goto bd
	}
	bb = as
be:
	if uint32(b7) < uint32(E) {
		goto bf
	}
	bc = as
bg:
	b8 = E - bc
	at = base.B2i32(b8 <= 0)
	g = bc
	h = b8
	bd = bb
	goto I
bc:
	*(*int32)(unsafe.Add(a, uint32(b+204))) = e
	l = 154
	goto a
bd:
	bb = b7
	goto be
bf:
	bc = bb
	goto bg
J:
	if at != 0 {
		bq = f
		br = at
		bs = g
		bt = bd
		goto m
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b+486))))
	ef = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	L = ef
	au = base.B2i32(ee != 1)
	goto K
L:
	if au != 0 {
		Y = L
		cb = au
		goto P
	}
	b9 = base.B2i32(0 <= L)
	if 0 <= L {
		Z = L
		ax = b9
		goto S
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b+336)))
	av = eh
	aw = b9
	goto M
N:
	m.StepsLeft = d - 1
	ej = Fn9231(m, av, g, h)
	a = m.M
	d = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		r = f
		s = av
		t = g
		u = e
		v = h
		w = aw
		x = J
		y = 0
		goto b
	}
	be = ej
	goto O
Q:
	cc = base.B2i32(Y < 0)
	if Y < 0 {
		bg = Y
		bh = cc
		goto U
	}
	cd = cc
	goto R
T:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[111]))))
	bf = eo & 1
	if bf != 0 {
		bk = Z
		cq = bf
		bl = ax
		goto Z
	}
	N = base.B2i32(Z == 95)
	bj = bf
	ay = ax
	goto l
V:
	eq = m.G1
	if eq == 2 {
		goto bh
	}
	ce = 0
bi:
	ex = m.G1
	cf = 0
	if base.B2i32(ex == cf)&base.B2i32(cf <= h) != 0 {
		goto bj
	}
	eH = m.G1
	cl = 0
	if base.B2i32(eH == cl)|base.B2i32(ce == cl) != 0 {
		goto bk
	}
bl:
	eJ = m.G1
	if eJ == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cm = 1
	eP = m.G1
	if eP == cm {
		r = f
		s = bg
		t = g
		u = e
		v = h
		w = bh
		x = J
		y = cm
		goto b
	}
	cn = aa
	goto W
bn:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = 0
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	aa = 0
	goto c
bh:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ce = ew
	goto bi
bj:
	cg = 0
	if h == cg {
		bi = cg
		goto s
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+uint32(_consts[112]))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+uint32(_consts[113]))))
	if ch == 0 {
		goto bo
	}
	if h == 1 {
		goto g
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+uint32(_consts[112]))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(eB+ch<<4)+uint32(_consts[113]))))
	if ci == 0 {
		goto bp
	}
	if h == 2 {
		goto g
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(eC)+uint32(_consts[112]))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(eD+ci<<4)+uint32(_consts[113]))))
	if cj == 0 {
		goto bq
	}
	if h == 3 {
		goto g
	}
	ck = 4
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[112]))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(eF+cj<<(uint(ck)%32))+uint32(_consts[113]))))
	if eG == 0 {
		bi = ck
		goto s
	}
g:
	bi = 0
s:
	aa = bi
	goto c
bo:
	aa = 1
	goto c
bp:
	aa = 2
	goto c
bq:
	aa = 3
	goto c
bk:
	m.StepsLeft = d - 1
	Fn9747(m, 16950852, 16908640, 365, 16856196)
	a = m.M
	d = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		goto bn
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	co = base.B2i32(N == 0)
	if N == 0 {
		bq = f
		br = N
		bs = co
		bt = ay
		goto m
	}
	cp = co
	goto Y
aa:
	eS = *(*int32)(unsafe.Add(a, uint32(b+200)))
	cr = base.B2i32(uint32(f) <= uint32(eS))
	if cr != 0 {
		a8 = 0
		*(*int64)(unsafe.Add(a, uint32(c)+128)) = a8
		*(*int32)(unsafe.Add(a, uint32(c)+124)) = 2
		*(*int64)(unsafe.Add(a, uint32(c)+136)) = a8
		*(*int64)(unsafe.Add(a, uint32(c)+144)) = a8
		*(*int64)(unsafe.Add(a, uint32(c)+152)) = a8
		hq = *(*int64)(unsafe.Add(a, uint32(c)+124))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = hq
		hr = *(*int64)(unsafe.Add(a, uint32(c)+132))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = hr
		hs = *(*int64)(unsafe.Add(a, uint32(c)+140))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = hs
		ht = *(*int64)(unsafe.Add(a, uint32(c)+148))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ht
		eT = *(*int32)(unsafe.Add(a, uint32(c)+156))
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = eT
		az = c + 8
		bm = cr
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b+204))) = f
	l = 154
	goto a
ac:
	ab = 0
	eV = m.G1
	if eV == 2 {
		goto br
	}
	ac = b
	F = az
	cs = ab
	ct = ab
bs:
	e4 = m.G1
	if e4 == 2 {
		goto bt
	}
	cu = ab
bu:
	fb = m.G1
	if fb == 0 {
		goto bv
	}
	aB = cs
	cx = ab
	cy = ab
bw:
	fc = m.G1
	if fc == 0 {
		goto bx
	}
	bo = aB
	bp = ct
by:
	ff = m.G1
	cC = 0
	if base.B2i32(ff == cC)|base.B2i32(cu == cC) != 0 {
		goto bz
	}
	cD = bo
bA:
	B = cD
t:
	fi = m.G1
	if fi == 0 {
		goto bB
	}
u:
	fs = m.G1
	if fs == 1 {
		r = az
		s = bk
		t = bm
		u = e
		v = h
		w = bl
		x = J
		y = 2
		goto b
	}
	goto ad
br:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 16
	eZ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ac = e0
	F = e3
	cs = e1
	ct = e2
	goto bs
bC:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = 0
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = ac
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bp
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 16
	goto u
bt:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	cu = fa
	goto bu
bv:
	cv = ac + 152
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aB = cw
	cx = cv
	cy = base.B2i32(cw == 0)
	goto bw
bx:
	if cy == 0 {
		goto bD
	}
	cz = ac + 16
	O = *(*int32)(unsafe.Add(a, uint32(cz)))
	if O == 0 {
		goto h
	}
	fe = *(*int32)(unsafe.Add(a, uint32(O+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(O+8)))
	cA = fe - bn
	cB = O + bn
	aC = (-12 - cB) & 3
	if uint32(cA) < uint32(aC) {
		goto h
	}
	if uint32(cA-aC) < 36 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(O+8))) = aC + bn + 36
	B = aC + (cB + 12)
	goto t
bD:
	fd = *(*int32)(unsafe.Add(a, uint32(aB+32)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = fd
	B = aB
	goto t
h:
	bo = O
	bp = cz
	goto by
bz:
	m.StepsLeft = d - 1
	fg = Fn9176(m, bp, 36, 4)
	a = m.M
	d = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto bC
	}
	cD = fg
	goto bA
bB:
	cE = ac + 112
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	hu = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(B))) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = hx
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = cF
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = cF
	*(*int32)(unsafe.Add(a, uint32(cE))) = B
	goto u
ae:
	*(*int32)(unsafe.Add(a, uint32(b+204))) = e
	l = 53
	goto a
af:
	cG = b + 204
	*(*int32)(unsafe.Add(a, uint32(cG))) = e
	bW = cG
	goto r
ah:
	ae = i + 2
	if uint32(ad) <= uint32(ae) {
		goto bE
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cK != 45 {
		bu = ae
		goto v
	}
	cL = i + 3
	if uint32(cL) < uint32(ad) {
		bu = cL
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+204))) = ae
	l = 154
	goto a
bE:
	*(*int32)(unsafe.Add(a, uint32(b+204))) = e
	l = 154
	goto a
v:
	cM = ad - bu
	aE = base.B2i32(cM <= 0)
	o = ae
	j = bu
	bv = cK
	k = cM
	goto ai
aj:
	if aE != 0 {
		c1 = aE
		G = bv
		goto az
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(b+486))))
	fy = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	P = fy
	aF = base.B2i32(fx != 1)
	goto ak
al:
	if aF != 0 {
		af = P
		cO = aF
		goto ap
	}
	cN = base.B2i32(0 <= P)
	if 0 <= P {
		ag = P
		aI = cN
		goto as
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b+336)))
	aG = fA
	aH = cN
	goto am
an:
	m.StepsLeft = d - 1
	fC = Fn9231(m, aG, j, k)
	a = m.M
	d = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		r = i
		s = aG
		t = o
		u = e
		v = j
		w = aH
		x = k
		y = 3
		goto b
	}
	bw = fC
	goto ao
aq:
	cP = base.B2i32(af < 0)
	if af < 0 {
		bx = af
		by = cP
		goto au
	}
	cQ = cP
	goto ar
at:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[111]))))
	if fH&1 != 0 {
		aj = ag
		aL = o
		ak = aI
		goto e
	}
	ai = base.B2i32(ag == 95)
	aJ = aI
	goto n
av:
	fJ = m.G1
	if fJ == 2 {
		goto bF
	}
	cR = 0
bG:
	fQ = m.G1
	cS = 0
	if base.B2i32(fQ == cS)&base.B2i32(cS <= k) != 0 {
		goto bH
	}
	f0 = m.G1
	cY = 0
	if base.B2i32(f0 == cY)|base.B2i32(cR == cY) != 0 {
		goto bI
	}
bJ:
	f2 = m.G1
	if f2 == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f8 = m.G1
	if f8 == 1 {
		r = i
		s = bx
		t = o
		u = e
		v = j
		w = by
		x = k
		y = 4
		goto b
	}
	cZ = ah
	goto aw
bL:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = 0
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	ah = 0
	goto d
bF:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	cR = fP
	goto bG
bH:
	cT = 0
	if k == cT {
		bz = cT
		goto w
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+uint32(_consts[112]))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+uint32(_consts[113]))))
	if cU == 0 {
		goto bM
	}
	if k == 1 {
		goto i
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+uint32(_consts[112]))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(fU+cU<<4)+uint32(_consts[113]))))
	if cV == 0 {
		goto bN
	}
	if k == 2 {
		goto i
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV)+uint32(_consts[112]))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(fW+cV<<4)+uint32(_consts[113]))))
	if cW == 0 {
		goto bO
	}
	if k == 3 {
		goto i
	}
	cX = 4
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX)+uint32(_consts[112]))))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY+cW<<(uint(cX)%32))+uint32(_consts[113]))))
	if fZ == 0 {
		bz = cX
		goto w
	}
i:
	bz = 0
w:
	ah = bz
	goto d
bM:
	ah = 1
	goto d
bN:
	ah = 2
	goto d
bO:
	ah = 3
	goto d
bI:
	m.StepsLeft = d - 1
	Fn9747(m, 16950852, 16908640, 365, 16856196)
	a = m.M
	d = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		goto bL
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	if ai != 0 {
		aj = ai
		aL = o
		ak = aJ
		goto e
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	c0 = ga
	goto ay
aA:
	aK = G & 255
	if aK == 45 {
		aR = i
		aS = aK
		aT = o
		aU = G
		goto f
	}
	if uint32((aK-48)&255) < 10 {
		aj = aK
		aL = o
		ak = G
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	gc = base.B2i32(uint32((C-127)&255) < 162)
	if uint32((C-127)&255) < 162 {
		aR = i
		aS = C
		aT = gc
		aU = G
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C-32)>>3)&536870908)+uint32(_consts[114])))
	c3 = base.B2i32(int32(uint32(c2)>>(uint(C)%32))&1 == 0)
	if int32(uint32(c2)>>(uint(C)%32))&1 == 0 {
		aR = i
		aS = C
		aT = c3
		aU = G
		goto f
	}
	c4 = C
	c5 = c3
	goto aB
aC:
	ge = *(*int32)(unsafe.Add(a, uint32(b+200)))
	c6 = base.B2i32(uint32(i) <= uint32(ge))
	if c6 != 0 {
		a9 = 0
		*(*int64)(unsafe.Add(a, uint32(c)+92)) = a9
		*(*int32)(unsafe.Add(a, uint32(c)+88)) = 2
		*(*int64)(unsafe.Add(a, uint32(c)+100)) = a9
		*(*int64)(unsafe.Add(a, uint32(c)+108)) = a9
		*(*int64)(unsafe.Add(a, uint32(c)+116)) = a9
		hy = *(*int64)(unsafe.Add(a, uint32(c)+88))
		*(*int64)(unsafe.Add(a, uint32(c)+48)) = hy
		hz = *(*int64)(unsafe.Add(a, uint32(c)+96))
		*(*int64)(unsafe.Add(a, uint32(c)+56)) = hz
		hA = *(*int64)(unsafe.Add(a, uint32(c)+104))
		*(*int64)(unsafe.Add(a, uint32(c)+64)) = hA
		hB = *(*int64)(unsafe.Add(a, uint32(c)+112))
		*(*int64)(unsafe.Add(a, uint32(c)+72)) = hB
		gf = *(*int32)(unsafe.Add(a, uint32(c)+120))
		*(*int32)(unsafe.Add(a, uint32(c)+80)) = gf
		aM = c + 48
		bA = c6
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b+204))) = i
	l = 154
	goto a
aE:
	al = 0
	gh = m.G1
	if gh == 2 {
		goto bP
	}
	am = b
	H = aM
	c7 = al
	c8 = al
bQ:
	gr = m.G1
	if gr == 2 {
		goto bR
	}
	c9 = al
bS:
	gy = m.G1
	if gy == 0 {
		goto bT
	}
	aO = c7
	dc = al
	dd = al
bU:
	gz = m.G1
	if gz == 0 {
		goto bV
	}
	bC = aO
	bD = c8
bW:
	gC = m.G1
	dh = 0
	if base.B2i32(gC == dh)|base.B2i32(c9 == dh) != 0 {
		goto bX
	}
	di = bC
bY:
	D = di
x:
	gF = m.G1
	if gF == 0 {
		goto bZ
	}
y:
	gP = m.G1
	if gP == 1 {
		r = aM
		s = aj
		t = bA
		u = e
		v = j
		w = ak
		x = k
		y = 5
		goto b
	}
	goto aF
bP:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 16
	gl = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(aN)))
	gn = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	am = gm
	H = gq
	c7 = gn
	c8 = gp
	goto bQ
b0:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = am
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = bD
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 16
	goto y
bR:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	c9 = gx
	goto bS
bT:
	da = am + 152
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	aO = db
	dc = da
	dd = base.B2i32(db == 0)
	goto bU
bV:
	if dd == 0 {
		goto b1
	}
	de = am + 16
	Q = *(*int32)(unsafe.Add(a, uint32(de)))
	if Q == 0 {
		goto j
	}
	gB = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	df = gB - bB
	dg = Q + bB
	aP = (-12 - dg) & 3
	if uint32(df) < uint32(aP) {
		goto j
	}
	if uint32(df-aP) < 36 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = aP + bB + 36
	D = aP + (dg + 12)
	goto x
b1:
	gA = *(*int32)(unsafe.Add(a, uint32(aO+32)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = gA
	D = aO
	goto x
j:
	bC = Q
	bD = de
	goto bW
bX:
	m.StepsLeft = d - 1
	gD = Fn9176(m, bD, 36, 4)
	a = m.M
	d = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		goto b0
	}
	di = gD
	goto bY
bZ:
	dj = am + 112
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	hC = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(D))) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = hF
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = dk
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = dk
	*(*int32)(unsafe.Add(a, uint32(dj))) = D
	goto y
aG:
	*(*int32)(unsafe.Add(a, uint32(b+204))) = e
	l = 53
	goto a
aH:
	dl = b + 204
	*(*int32)(unsafe.Add(a, uint32(dl))) = e
	bW = dl
	goto r
aJ:
	gT = *(*int32)(unsafe.Add(a, uint32(b+200)))
	if !(uint32(gT) < uint32(R)) {
		do = b + 48
		gU = *(*int32)(unsafe.Add(a, uint32(do)))
		*(*int32)(unsafe.Add(a, uint32(do))) = gU + 1
		dp = b + 152
		dq = *(*int32)(unsafe.Add(a, uint32(dp)))
		an = dp
		bE = base.B2i32(dq == 0)
		aY = dq
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b+204))) = R
	l = 154
	goto a
aL:
	if bE == 0 {
		goto b2
	}
	ds = b + 16
	S = *(*int32)(unsafe.Add(a, uint32(ds)))
	if S == 0 {
		bF = an
		bG = aV
		bH = aW
		bI = aX
		goto k
	}
	gW = *(*int32)(unsafe.Add(a, uint32(S+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+8)))
	ao = gW - T
	ap = S + T
	I = (-12 - ap) & 3
	if uint32(ao) < uint32(I) {
		bF = I
		bG = T
		bH = ao
		bI = ap
		goto k
	}
	if uint32(ao-I) < 36 {
		bF = I
		bG = T
		bH = ao
		bI = ap
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(S+8))) = I + T + 36
	dt = ap + 12
	bO = I
	bP = dt
	p = I + dt
	a0 = T
	a1 = ao
	a2 = ap
	goto o
b2:
	dr = *(*int32)(unsafe.Add(a, uint32(aY+32)))
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	bO = an
	bP = dr
	p = aY
	a0 = aV
	a1 = aW
	a2 = aX
	goto o
k:
	bJ = bF
	aZ = ds
	bK = S
	bL = bG
	bM = bH
	bN = bI
	goto aM
aN:
	m.StepsLeft = d - 1
	gY = Fn9176(m, aZ, 36, 4)
	a = m.M
	d = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		r = R
		s = bJ
		t = aZ
		u = bK
		v = bL
		w = bM
		x = bN
		y = 6
		goto b
	}
	du = gY
	goto aO
aP:
	dv = b + 112
	g1 = *(*int32)(unsafe.Add(a, uint32(dv)))
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = bX
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = bX
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = bX
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = dw
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = g1
	dx = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = dx
	*(*uint8)(unsafe.Add(a, uint32(b+481))) = uint8(dx)
	*(*int32)(unsafe.Add(a, uint32(dv))) = p
	*(*int32)(unsafe.Add(a, uint32(b+204))) = R + 2
	dy = b + 72
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	U = b - -64
	a3 = dy
	a4 = base.B2i32(dz == dw)
	V = dz
	goto aQ
aR:
	if a4 != 0 {
		bQ = a4
		a6 = V
		goto p
	}
	dA = V & 63
	if dA != 0 {
		bQ = dA
		a6 = V
		goto p
	}
	a5 = b + 16
	goto aS
aT:
	m.StepsLeft = d - 1
	Fn9359(m, a5, U)
	a = m.M
	d = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		r = U
		s = a3
		t = a5
		u = V
		v = a0
		w = a1
		x = a2
		y = 7
		goto b
	}
	goto aU
aV:
	dB = b + 72
	g6 = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = dB
	dD = g6
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(a3))) = a6 + 1
	hG = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(U))) = hG << 1
	dE = b + 96
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	aq = b + 88
	bR = dE
	bS = base.B2i32(dF == 0)
	W = dF
	goto aY
aZ:
	if bS != 0 {
		bU = b
		a7 = W
		goto q
	}
	if W&63 != 0 {
		bU = b
		a7 = W
		goto q
	}
	bT = b + 16
	goto a0
a1:
	m.StepsLeft = d - 1
	Fn9359(m, bT, aq)
	a = m.M
	d = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		r = aq
		s = bR
		t = bT
		u = W
		v = a0
		w = a1
		x = a2
		y = 8
		goto b
	}
	goto a2
a3:
	dG = b + 96
	hc = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = dG
	dI = hc
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(bR))) = a7 + 1
	hH = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = hH << 1
	l = 52
	goto a
a7:
	dK = bV + 204
	*(*int32)(unsafe.Add(a, uint32(dK))) = dJ
	dL = dK
	goto a8
a9:
	dM = bW
	goto ba
bb:
	m.G0 = c + 160
	m.StepsLeft = d
	return l
}
func Fn9474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var z, cV, cW, cX, cY, cZ, g, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, N, c, x, f, B, bR, bS, aw, ax, ay int32
	var az, bT, C, D, E, df, dg, dh, di, dj, dk, dl, i, dm, dn, G int32
	var bU, b, aA, bk, do, dp, aB, dq, dr, ds, dt, du, ac, aC, aD, aE int32
	var aF, dv, bV, bW, dw, dx, dy, dz, dA, bX, dB, dC, aG, aH, dD, dE int32
	var dF, dG, dH, dI, dJ, bY, dK, dL, bZ, b0, dM, b1, dN, dO, dP, b2 int32
	var dQ, b3, dR, dS, dT, dU, dV, dW, b4, dX, dY, dZ, d0, d1, aI, aJ int32
	var aK, aL, aM, d2, b5, d3, bl, ad, ae, af, ag, d4, d5, d6, ah, d7 int32
	var b6, d8, d9, ea, b7, ai, aj, S, T, eb, ak, ec, b8, ed, ee, b9 int32
	var ef, eg, U, eh, ca, ei, ej, O, ek, el, em, en, aN, aO, aP, aQ int32
	var eo, ep, bm, F, bn, bo, bp, bq, br, eq, er, cb, es, cc, et, cd int32
	var ce, aR, aS, aT, aU, aV, H, I, J, K, eu, ev, ew, e, ex, cf int32
	var cg, ch, ey, al, V, P, am, ez, eA, eB, eC, eD, bs, an, eE, ci int32
	var bt, cj, ck, cl, eF, cm, eG, cn, co, eH, bu, bv, bw, aW, eI, cp int32
	var eJ, ao, aX, aY, eK, eL, eM, cq, eN, cr, eO, eP, aZ, a0, a1, a2 int32
	var a3, eQ, bx, eR, eS, eT, eU, eV, W, eW, eX, eY, eZ, e0, e1, a4 int32
	var by, bz, bA, bB, cs, e2, e3, e4, e5, e6, e7, e8, ct, e9, cu, Q int32
	var cv, fa, fb, bC, cw, cx, a5, fc, cy, fd, fe, cz, R, ff, fg, fh int32
	var fi, fj, fk, fl, fm, X, fn, fo, fp, cA, fq, cB, cC, a6, a7, a8 int32
	var bD, fr, fs, ft, cD, fu, fv, Y, a9, ba, fw, fx, fy, fz, fA, fB int32
	var bb, fC, fD, fE, fF, bc, bE, bF, bG, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, cE, fO, fP, cF, fQ, fR, fS, fT, fU, fV, fW, bd, fX, fY, fZ int32
	var cG, f0, bH, f1, f2, A, ap, f3, be, f4, L, f5, f6, cH, f7, f8 int32
	var f9, bf, bg, bh, ga, gb, aq, ar, as, gc, bi, at, bj, gd, ge, bI int32
	var cI, cJ, au, Z, av, gf, cK, cL, cM, gg, cN, cO, cP, gh, bJ, bK int32
	var bL, bM, bN, bO, bP, gi, cQ, gj, gk, gl, gm, gn, gp, gq, cR, gr int32
	var gs, gt, gu, gv, gw, gx, cS, gy, gz, aa, bQ, gA, cT, gB, gC, gD int32
	var gE, gF, gG, gH, gI, cU, gJ, gK, gL, gM, gN, gO, gP, j, k, l int32
	var n, o, p, q, r, s, t, u, v, w, gQ, gR, gS, gT, gU, gV int32
	var h, gW, gX, gY int32
	var ab, gZ, y, g0, g1, g2, g3, g4, g5 int64
	_ = gB
	z = 0
	cV = m.G1
	if cV == 2 {
		goto l
	}
	N = l0
	c = l1
	x = l2
	f = l3
	B = l4
	bR = z
	bS = z
	aw = z
	ax = z
	ay = z
	az = z
	bT = z
	C = z
	D = z
	E = z
m:
	df = m.G1
	if df == 2 {
		goto n
	}
	i = z
o:
	dm = m.G1
	if dm == 0 {
		goto p
	}
	b = bR
	aA = bS
	bk = bT
q:
	do = m.G1
	if do == 0 {
		goto r
	}
	aB = aA
s:
	dq = m.G1
	if dq == 0 {
		goto t
	}
	ac = aB
	aC = aw
	aD = ax
	aE = ay
	aF = az
u:
	dv = m.G1
	bV = 0
	if base.B2i32(dv == bV)|base.B2i32(i == bV) != 0 {
		goto v
	}
w:
	d1 = m.G1
	if d1 == 0 {
		goto x
	}
	aI = ac
	aJ = aC
	aK = aD
	aL = aE
	aM = aF
y:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
A:
	bl = aI
	ad = aJ
	ae = aK
	af = aL
	ag = aM
B:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
D:
	d6 = m.G1
	if d6 != 0 {
		goto E
	}
	ah = b + 80
F:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
H:
	d9 = m.G1
	if d9 == 0 {
		goto I
	}
	b7 = ah
	ai = ad
	aj = ae
	S = af
	T = ag
J:
	eb = m.G1
	if eb != 0 {
		goto K
	}
	ak = b + 80
L:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
	b9 = B
N:
	ef = m.G1
	if ef == 0 {
		goto O
	}
	U = b9
P:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(i == 5) != 0 {
		goto Q
	}
	O = x
R:
	ek = m.G1
	if ek == 0 {
		goto S
	}
	aN = O
	aO = ak
	aP = ai
	aQ = aj
T:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(i == 6) != 0 {
		goto U
	}
V:
	bm = aN
	F = U
	bn = aO
	bo = aP
	bp = aQ
	bq = S
	br = T
e:
	eq = m.G1
	if eq == 0 {
		goto W
	}
	aR = bm
	aS = bn
	aT = bo
	aU = bp
	aV = bq
	H = br
	I = C
	J = D
	K = E
X:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(i == 7) != 0 {
		goto Y
	}
	e = aR
Z:
	ex = m.G1
	if ex == 0 {
		goto aa
	}
	al = aS
	V = aT
	P = aU
	am = aV
ab:
	ez = m.G1
	if ez == 0 {
		goto ac
	}
	bu = F
	bv = al
	bw = V
	aW = am
ad:
	eI = m.G1
	if eI == 0 {
		goto ae
	}
	ao = bu
	aX = bv
	aY = bw
af:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(i == 8) != 0 {
		goto ag
	}
ah:
	eM = m.G1
	if eM == 0 {
		goto ai
	}
	aZ = ao
	a0 = aX
	a1 = aY
	a2 = P
	a3 = aW
aj:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(i == 9) != 0 {
		goto ak
	}
	cB = aZ
al:
	cC = a0
	a6 = a1
	a7 = a2
	a8 = a3
	bD = cB
am:
	fr = m.G1
	if fr == 0 {
		goto an
	}
	Y = f
	a9 = bD
	ba = cC
ao:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(i == 10) != 0 {
		goto ap
	}
	bH = ba
aq:
	f1 = m.G1
	if f1 == 0 {
		goto ar
	}
	A = a9
	ap = bH
as:
	f3 = m.G1
	if f3 == 0 {
		goto at
	}
	be = ap
au:
	f4 = m.G1
	if f4 == 0 {
		goto av
	}
	bf = c
	bg = A
	bh = be
aw:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(i == 11) != 0 {
		goto ax
	}
ay:
	aq = bf
	ar = bg
	as = bh
c:
	gc = m.G1
	if gc == 0 {
		goto az
	}
	bi = aq
	at = ar
	bj = as
aA:
	gd = m.G1
	if gd == 0 {
		goto aB
	}
	au = bi
	Z = at
	av = bj
b:
	gf = m.G1
	if gf == 0 {
		goto aC
	}
aD:
	cK = au
	cL = Z
	cM = av
aE:
	gg = m.G1
	if gg == 0 {
		goto aF
	}
aG:
	cN = cK
	cO = cL
	cP = cM
aH:
	gh = m.G1
	if gh == 0 {
		goto aI
	}
	bJ = cN
	bK = Y
	bL = cO
	bM = cP
	bN = a6
	bO = a7
	bP = a8
f:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(i == 12) != 0 {
		goto aJ
	}
aK:
	gP = m.G1
	if gP == 0 {
		goto aL
	}
	m.StepsLeft = d
	return
l:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 60
	cZ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	da = *(*int32)(unsafe.Add(a, uint32(g)+44))
	db = *(*int32)(unsafe.Add(a, uint32(g)+48))
	dc = *(*int32)(unsafe.Add(a, uint32(g)+52))
	dd = *(*int32)(unsafe.Add(a, uint32(g)+56))
	de = *(*int32)(unsafe.Add(a, uint32(g)+4))
	N = c0
	c = de
	x = c1
	f = c2
	B = c3
	bR = c4
	bS = c5
	aw = c6
	ax = c7
	ay = c8
	az = c9
	bT = da
	C = db
	D = dc
	E = dd
	goto m
a:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = w
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = bk
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = v
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 60
	m.StepsLeft = d
	return
n:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	i = dl
	goto o
p:
	dn = m.G0
	G = dn - 176
	m.G0 = G
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(G)+120)) = ab
	*(*int64)(unsafe.Add(a, uint32(G)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(G)+104)) = ab
	*(*int64)(unsafe.Add(a, uint32(G)+96)) = ab
	*(*int64)(unsafe.Add(a, uint32(G)+88)) = ab
	*(*int64)(unsafe.Add(a, uint32(G)+80)) = ab
	bU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = G
	aA = base.B2i32(bU != 4)
	bk = bU
	goto q
r:
	if aA != 0 {
		b7 = aA
		ai = aw
		aj = ax
		S = ay
		T = az
		goto J
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c+472)))
	aB = base.B2i32(2 < uint32(dp))
	goto s
t:
	if aB != 0 {
		bl = aB
		ad = aw
		ae = ax
		af = ay
		ag = az
		goto B
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c+172)))
	ds = *(*int32)(unsafe.Add(a, uint32(c+204)))
	dt = *(*int32)(unsafe.Add(a, uint32(c+196)))
	du = *(*int32)(unsafe.Add(a, uint32(c+200)))
	ac = du
	aC = dr
	aD = ds
	aE = b + 168
	aF = dt
	goto u
v:
	bW = 0
	dw = m.G1
	if dw == 2 {
		goto aM
	}
	aG = aE
	aH = aF
aN:
	dD = m.G1
	if dD == 2 {
		goto aO
	}
	bY = bW
aP:
	dK = m.G1
	dL = m.G1
	if dL != 0 {
		goto aQ
	}
	bZ = base.B2i32(4294967125 < uint32(aH-171))
aR:
	if bZ != 0 {
		goto aS
	}
	b0 = 1
aT:
	if b0 != 0 {
		goto aU
	}
aV:
	dP = m.G1
	if dP == 0 {
		goto aW
	}
g:
	d0 = m.G1
	if d0 == 1 {
		j = c
		k = x
		l = f
		n = B
		o = ac
		p = aC
		q = aD
		r = aE
		s = aF
		t = C
		u = D
		v = E
		w = 0
		goto a
	}
	goto w
aM:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 8
	dA = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(bX)))
	dC = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	aG = dB
	aH = dC
	goto aN
aX:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aG
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = aH
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 8
	goto g
aO:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bY = dJ
	goto aP
aQ:
	bZ = bW
	goto aR
aS:
	b0 = dK
	goto aT
aU:
	dM = m.G1
	b1 = 0
	if base.B2i32(dM == b1)|base.B2i32(bY == b1) != 0 {
		goto aY
	}
aZ:
	dO = m.G1
	if dO == 0 {
		goto a0
	}
	goto aV
aY:
	m.StepsLeft = d - 1
	Fn9747(m, 16981904, 16908343, 723, 16859300)
	a = m.M
	d = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aX
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	b2 = aH << 1
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(b2)+uint32(_consts[115]))))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b2)+uint32(_consts[116]))))
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = dQ - b3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b3 + 18106256
	goto g
x:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gZ
	aI = aD - ac
	aJ = ac - aC
	aK = b + 72
	aL = c + 4
	aM = c + 276
	goto y
z:
	m.StepsLeft = d - 1
	Fn9225(m, aL, aM, aJ, aI, 108, aK)
	a = m.M
	d = m.StepsLeft
	b5 = 1
	d3 = m.G1
	if d3 == b5 {
		j = c
		k = x
		l = f
		n = B
		o = aI
		p = aJ
		q = aK
		r = aL
		s = aM
		t = C
		u = D
		v = E
		w = b5
		goto a
	}
	goto A
C:
	m.StepsLeft = d - 1
	Fn9365(m, c)
	a = m.M
	d = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		j = c
		k = x
		l = f
		n = B
		o = bl
		p = ad
		q = ae
		r = af
		s = ag
		t = C
		u = D
		v = E
		w = 2
		goto a
	}
	goto D
E:
	ah = bl
	goto F
G:
	b6 = 1
	m.StepsLeft = d - 1
	Fn9515(m, c, ah, b6, 0, B)
	a = m.M
	d = m.StepsLeft
	d8 = m.G1
	if d8 == b6 {
		j = c
		k = x
		l = f
		n = B
		o = ah
		p = ad
		q = ae
		r = af
		s = ag
		t = C
		u = D
		v = E
		w = 3
		goto a
	}
	goto H
I:
	ea = *(*int32)(unsafe.Add(a, uint32(x)))
	bm = x
	F = ea
	bn = ah
	bo = ad
	bp = ae
	bq = af
	br = ag
	goto e
K:
	ak = b7
	goto L
M:
	b8 = 0
	m.StepsLeft = d - 1
	ed = Fn9418(m, c, ak, b8, b8, B)
	a = m.M
	d = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		j = c
		k = x
		l = f
		n = B
		o = ak
		p = ai
		q = aj
		r = S
		s = T
		t = C
		u = D
		v = E
		w = 4
		goto a
	}
	b9 = ed
	goto N
O:
	eg = *(*int32)(unsafe.Add(a, uint32(x)))
	U = eg
	goto P
Q:
	ca = 1
	m.StepsLeft = d - 1
	ei = Fn9456(m, c, U, ca)
	a = m.M
	d = m.StepsLeft
	ej = m.G1
	if ej == ca {
		j = c
		k = x
		l = f
		n = U
		o = ak
		p = ai
		q = aj
		r = S
		s = T
		t = C
		u = D
		v = E
		w = 5
		goto a
	}
	O = ei
	goto R
S:
	el = base.B2i32(O == 0)
	if O == 0 {
		bm = O
		F = U
		bn = el
		bo = ai
		bp = aj
		bq = S
		br = T
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(O+8)))
	en = *(*int32)(unsafe.Add(a, uint32(O+12)))
	aN = en
	aO = c + 4
	aP = c + 276
	aQ = em
	goto T
U:
	m.StepsLeft = d - 1
	Fn9221(m, aO, aP, aQ, aN, 295)
	a = m.M
	d = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		j = c
		k = aN
		l = f
		n = U
		o = aO
		p = aP
		q = aQ
		r = S
		s = T
		t = C
		u = D
		v = E
		w = 6
		goto a
	}
	goto V
W:
	er = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	cb = c + 28
	es = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = es + 1
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	cd = 32
	if er == 134 {
		goto a1
	}
	ce = 0
a2:
	aR = ce
	aS = cc
	aT = et
	aU = b - -64
	aV = b + 56
	H = b + 48
	I = b + 40
	J = b + cd
	K = b + 24
	goto X
a1:
	ce = cd
	goto a2
Y:
	m.StepsLeft = d - 1
	ev = Fn9261(m, aT, aS, aR, aU, aV, H, I, J, K)
	a = m.M
	d = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		j = c
		k = aR
		l = f
		n = F
		o = aS
		p = aT
		q = aU
		r = aV
		s = H
		t = I
		u = J
		v = K
		w = 7
		goto a
	}
	e = ev
	goto Z
aa:
	cf = 8
	cg = *(*int32)(unsafe.Add(a, uint32(F+cf)))
	*(*int32)(unsafe.Add(a, uint32(e+cf))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+112))
	al = ey
	V = ch
	P = cg
	am = base.B2i32(ch == 0)
	goto ab
ac:
	if am == 0 {
		goto a3
	}
	if al != 0 {
		goto a4
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eD == 0 {
		goto a5
	}
	an = b + 96
d:
	eE = *(*int32)(unsafe.Add(a, uint32(an+4)))
	cj = an
	ck = eE
a6:
	cl = e + 16
	*(*int32)(unsafe.Add(a, uint32(cl))) = F
	eF = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = eF + (ck - P)
	cm = e + 20
	eG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	cn = *(*int32)(unsafe.Add(a, uint32(f+4)))
	co = *(*int32)(unsafe.Add(a, uint32(c+172)))
	*(*int64)(unsafe.Add(a, uint32(cm))) = base.I64_extend_i32_u(eG-cn)<<32 | base.I64_extend_i32_u(cn-co)
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(e+40))) = g0
	eH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bu = eH
	bv = cm
	bw = co
	aW = cl
	goto ad
a5:
	ci = b + 80
	bt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bt == 0 {
		bJ = c
		bK = f
		bL = F
		bM = ci
		bN = bt
		bO = P
		bP = am
		goto f
	}
	cj = ci
	ck = bt
	goto a6
h:
	bs = V + 8
	if bs == 0 {
		bJ = c
		bK = f
		bL = F
		bM = bs
		bN = V
		bO = P
		bP = am
		goto f
	}
	an = bs
	goto d
a3:
	if al == 0 {
		goto h
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eB = *(*int32)(unsafe.Add(a, uint32(V+12)))
	eC = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if uint32(eA+al) <= uint32(eB+eC) {
		goto h
	}
	an = b + 108
	goto d
a4:
	an = b + 108
	goto d
ae:
	cp = 0
	if bu == cp {
		cC = bv
		a6 = bw
		a7 = P
		a8 = aW
		bD = cp
		goto am
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = b + 88
	aX = c + 156
	aY = eJ
	goto af
ag:
	m.StepsLeft = d - 1
	Fn9251(m, aX, aY, ao)
	a = m.M
	d = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		j = c
		k = e
		l = f
		n = ao
		o = aX
		p = aY
		q = P
		r = aW
		s = H
		t = I
		u = J
		v = K
		w = 8
		goto a
	}
	goto ah
ai:
	cq = c + 28
	eN = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = eN + 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g2
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+104)))
	aZ = eP
	a0 = cr
	a1 = eO
	a2 = b + 16
	a3 = b + 8
	goto aj
ak:
	bx = 0
	eR = m.G1
	if eR == 2 {
		goto a7
	}
	a4 = a1
	by = a0
	bz = aZ
	bA = a2
	bB = a3
	cs = bx
a8:
	e2 = m.G1
	if e2 == 2 {
		goto a9
	}
	ct = bx
ba:
	e9 = m.G1
	if e9 == 0 {
		goto bb
	}
	Q = cs
	cv = bx
bc:
	fa = m.G1
	if fa == 0 {
		goto bd
	}
be:
	fc = m.G1
	cy = 0
	if base.B2i32(fc == cy)|base.B2i32(ct == cy) != 0 {
		goto bf
	}
	cz = Q
bg:
	R = cz
bh:
	ff = m.G1
	if ff == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fq = m.G1
	if fq == 1 {
		j = c
		k = e
		l = f
		n = aZ
		o = a0
		p = a1
		q = a2
		r = a3
		s = H
		t = I
		u = J
		v = K
		w = 9
		goto a
	}
	cB = cA
	goto al
a7:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 24
	eV = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(W)))
	eX = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(W)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(W)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	e1 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a4 = eW
	by = e1
	bz = eX
	bA = eY
	bB = eZ
	cs = e0
	goto a8
bj:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = 0
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(X))) = a4
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = Q
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 24
	cA = 0
	goto i
a9:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	ct = e8
	goto ba
bb:
	cu = *(*int32)(unsafe.Add(a, uint32(a4)))
	Q = cu
	cv = base.B2i32(cu == 0)
	goto bc
bd:
	if cv != 0 {
		goto j
	}
	fb = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	bC = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	cw = fb - bC
	cx = Q + bC
	a5 = (-12 - cx) & 3
	if uint32(cw) < uint32(a5) {
		goto j
	}
	if !(uint32(cw-a5) < 24) {
		*(*int32)(unsafe.Add(a, uint32(Q+8))) = a5 + bC + 24
		R = a5 + (cx + 12)
		goto bh
	}
j:
	goto be
bf:
	m.StepsLeft = d - 1
	fd = Fn9176(m, a4, 24, 4)
	a = m.M
	d = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		goto bj
	}
	cz = fd
	goto bg
bi:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = by
	*(*uint16)(unsafe.Add(a, uint32(R)+2)) = uint16(bz)
	fg = 5
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(fg)
	g3 = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = g4
	cA = R
	goto i
an:
	*(*int32)(unsafe.Add(a, uint32(e+48))) = bD
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(e+52))) = g5
	fs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(e+68))) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(f)))
	if ft == 23 {
		goto bk
	}
bl:
	Y = c + 4
	a9 = e + 28
	ba = c + 364
	goto ao
bk:
	cD = e + 2
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(cD))))
	fv = fu | 4
	*(*uint16)(unsafe.Add(a, uint32(cD))) = uint16(fv)
	goto bl
ap:
	fx = m.G1
	if fx == 2 {
		goto bm
	}
	bc = Y
	bE = ba
	bF = 16849571
	bG = 4
bn:
	fG = m.G1
	fH = m.G1
	if fH == 2 {
		goto bo
	}
	cE = 0
bp:
	if base.B2i32(fG == 0)|base.B2i32(cE == 0) != 0 {
		goto bq
	}
	cF = bc
br:
	fQ = m.G1
	if fQ == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f0 = m.G1
	if f0 == 1 {
		j = c
		k = e
		l = Y
		n = a9
		o = ba
		p = a6
		q = a7
		r = a8
		s = H
		t = I
		u = J
		v = K
		w = 10
		goto a
	}
	bH = cG
	goto aq
bm:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 16
	fB = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(bb)))
	fD = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bc = fC
	bE = fD
	bF = fE
	bG = fF
	goto bn
bt:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = 0
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = bG
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 16
	cG = 0
	goto k
bo:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	cE = fN
	goto bp
bq:
	m.StepsLeft = d - 1
	fO = Fn9215(m, bc, bE, bF, bG, 2)
	a = m.M
	d = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		goto bt
	}
	cF = fO
	goto br
bs:
	cG = cF
	goto k
ar:
	*(*int32)(unsafe.Add(a, uint32(a9))) = bH
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	A = f2
	ap = bk - 4
	goto as
at:
	switch ap {
	case 0:
	case 1:
		bi = c
		at = A
		bj = ap
		goto aA
	default:
		au = c
		Z = A
		av = ap
		goto b
	}
	be = base.B2i32(A == 0)
	goto au
av:
	if be != 0 {
		aq = c
		ar = A
		as = be
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if L == 0 {
		au = c
		Z = A
		av = L
		goto b
	}
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if f5 != 14 {
		au = c
		Z = A
		av = L
		goto b
	}
	f6 = base.B2i32(A != 3)
	if A != 3 {
		aq = c
		ar = f6
		as = L
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c+472)))
	f7 = base.B2i32(3 < uint32(cH))
	if 3 < uint32(cH) {
		aq = c
		ar = f7
		as = L
		goto c
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(L+8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(L+12)))
	bf = c + 276
	bg = f8
	bh = f9
	goto aw
ax:
	m.StepsLeft = d - 1
	Fn9221(m, Y, bf, bg, bh, 24)
	a = m.M
	d = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		j = bf
		k = e
		l = Y
		n = bg
		o = bh
		p = a6
		q = a7
		r = a8
		s = H
		t = I
		u = J
		v = K
		w = 11
		goto a
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 4
	cK = aq
	cL = ar
	cM = as
	goto aE
aB:
	if at != 0 {
		au = bi
		Z = at
		av = bj
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	ge = *(*int32)(unsafe.Add(a, uint32(bi+196)))
	bI = *(*int32)(unsafe.Add(a, uint32(ge*12)+uint32(_consts[117])))
	if 8 < uint32(bI) {
		goto bu
	}
	cI = 0
bv:
	if bI == 50 {
		goto bw
	}
	cJ = cI
bx:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cJ
	cN = bI
	cO = at
	cP = bj
	goto aH
bu:
	cI = 2
	goto bv
bw:
	cJ = 5
	goto bx
aC:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = Z
	goto aD
aF:
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	goto aG
aI:
	m.G0 = b + 176
	m.StepsLeft = d
	return
aJ:
	cQ = 0
	gj = m.G1
	if gj == 2 {
		goto by
	}
	cR = cQ
bz:
	gr = m.G1
	if gr == 2 {
		goto bA
	}
	cS = cQ
bB:
	gy = m.G1
	if gy == 0 {
		goto bC
	}
	bQ = cR
bD:
	gA = m.G1
	cT = 0
	if base.B2i32(gA == cT)|base.B2i32(cS == cT) != 0 {
		goto bE
	}
bF:
	gD = m.G1
	if gD == 0 {
		goto bG
	}
bH:
	gO = m.G1
	if gO == 1 {
		j = bJ
		k = e
		l = bK
		n = bL
		o = bM
		p = bN
		q = bO
		r = bP
		s = H
		t = I
		u = J
		v = K
		w = 12
		goto a
	}
	goto aK
by:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	cR = gq
	goto bz
bI:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = 0
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	cU = 4
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + cU
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = bQ
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + cU
	goto bH
bA:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	cS = gx
	goto bB
bC:
	gz = m.G0
	aa = gz - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 3217
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 16870761
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 16908559
	*(*int32)(unsafe.Add(a, uint32(aa))) = 16981923
	bQ = aa
	goto bD
bE:
	m.StepsLeft = d - 1
	gB = Fn9803(m, 18692832, 17010756, bQ)
	a = m.M
	d = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		goto bI
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	base.Wasm_trap_unreachable()
	for {
	}
}
