package p81

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p71"
	"math"
	"unsafe"
)

func Fn324(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, f4, f5, f6, f7, f8, L, f9, ga, gb, gc, gd, ge, gf, gg, gh int32
	var gi, gj, gk, gl, gm, dy, aC, V, W, X, dz, ae, af, Y, al, ag int32
	var ah, Z, aa, gn, gp, gq, gr, gs, gt, gu, t, gv, gw, a7, a8, r int32
	var gx, dA, b7, gy, gz, gA, gB, gC, dB, gD, gE, a9, dC, gF, gG, gH int32
	var gI, gJ, gK, gL, dD, gM, dE, ai, dF, gN, gO, gP, dG, gQ, gR, b8 int32
	var gS, dH, gT, gU, gV, gW, gX, gY, gZ, dI, g0, g1, g2, dJ, g3, dK int32
	var g4, g5, ba, g6, dL, g7, g8, g9, ha, hb, dM, hc, hd, bb, dN, he int32
	var b9, hf, hg, hh, hi, hj, hk, hl, hm, dO, hn, ho, ca, hp, dP, hq int32
	var hr, cb, hs, ht, hu, hv, hw, hx, dQ, hy, hz, hA, dR, dS, hB, aj int32
	var hC, hD, bc, hE, hF, cc, hG, cd, i, hH, dT, hI, hJ, hK, hL, hM int32
	var dU, hN, hO, bd, dV, hP, ce, hQ, hR, hS, hT, hU, hV, hW, hX, dW int32
	var hY, hZ, cf, h0, dX, h1, h2, cg, h3, h4, h5, h6, h7, h8, dY, h9 int32
	var ia, ib, dZ, ic, u, id, aD, d0, ch, d1, ci, aE, aF, cj, ie, ig int32
	var d2, d3, d4, be, bf, ih, ii, ij, d5, ck, d6, cl, aG, aH, cm, ik int32
	var il, d7, d8, d9, bg, bh, im, in, io, ea, eb, ec, ed, ip, iq, ee int32
	var bi, cn, g, h, v, ir, co, ef, eg, eh, K, ei, j, bj, e, bk int32
	var d, bl, is, it, bm, iu, bn, cp, c, aI, aJ, f, iv, iw, ej, cq int32
	var cr, cs, ct, cu, ek, bo, cv, am, an, ix, cw, el, bp, cx, em, cy int32
	var cz, en, eo, bq, cA, ep, iy, iz, eq, iA, br, er, es, cB, bs, iB int32
	var et, eu, cC, bt, iC, ev, ew, cD, bu, iD, ex, ey, aK, aL, cE, ez int32
	var cF, eA, bv, cG, ao, ap, iE, cH, eB, bw, cI, eC, cJ, cK, eD, eE int32
	var bx, aq, iF, iG, eF, iH, cL, S, aM, P, iI, eG, iJ, aN, iK, iL int32
	var iM, iN, iO, aO, iP, iQ, iR, iS, iT, by, eH, eI, eJ, eK, iU, iV int32
	var iW, iX, iY, iZ, i0, bz, i1, i2, eL, eM, eN, cM, i3, i4, aP, aQ int32
	var aR, bA, i5, eO, bB, i6, eP, i7, i8, aS, i9, eQ, ar, eR, ja, eS int32
	var bC, jb, jc, eT, jd, as, je, cN, jf, bD, jg, jh, cO, ji, jj, eU int32
	var jk, cP, cQ, cR, cS, jl, jm, jn, jo, jp, jq, aT, jr, js, jt, eV int32
	var ju, eW, Q, jv, bE, jw, jx, jy, cT, jz, eX, jA, aU, bF, at, jB int32
	var jC, jD, aV, jE, jF, jG, cU, jH, eY, bG, bH, jI, bI, jJ, eZ, jK int32
	var jL, cV, jM, e0, e1, e2, e3, e4, e5, jN, e6, e7, au, T, ab, ac int32
	var U, ak, jO, aW, jP, e8, jQ, aX, jR, jS, jT, jU, jV, aY, jW, jX int32
	var jY, jZ, j0, bJ, e9, fa, fb, fc, j1, j2, j3, j4, j5, j6, j7, bK int32
	var j8, j9, fd, fe, ff, cW, ka, kb, aZ, a0, a1, bL, kc, fg, bM, kd int32
	var fh, ke, kf, a2, kg, fi, av, fj, kh, fk, bN, ki, kj, fl, kk, aw int32
	var kl, cX, km, bO, kn, ko, cY, kp, kq, fm, kr, cZ, c0, c1, c2, ks int32
	var kt, ku, kv, kw, kx, a3, ky, kz, kA, fn, kB, fo, ax, kC, bP, kD int32
	var kE, kF, fp, kG, bQ, kH, fq, kI, kJ, fr, c3, bR, c4, c5, c6, c7 int32
	var kK, fs, s, k, l, n, o, p, q, kL, bS, ft, fu, fv, fw, c8 int32
	var ay, R, az, ad, aA, kM, kN, bT, aB, kO, kP, kQ, c9, kR, fx, kS int32
	var kT, kU, kV, kW, fy, kX, kY, bU, fz, kZ, da, k0, k1, k2, k3, k4 int32
	var k5, k6, k7, fA, k8, k9, db, la, fB, lb, lc, dc, ld, le, lf, lg int32
	var lh, li, fC, lj, lk, ll, fD, lm, bV, ln, lo, lp, lq, lr, ls, fE int32
	var lt, lu, a4, a5, lv, lw, lx, ly, lz, lA, lB, dd, lC, fF, lD, fG int32
	var fH, lE, lF, de, lG, bW, lH, lI, df, lJ, lK, fI, lL, fJ, lM, fK int32
	var fL, fM, lN, lO, lP, lQ, lR, lS, fN, lT, lU, lV, dg, lW, fO, lX int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, lY, fP, lZ, l2, l3, l4, l5, fQ int32
	var l6, l7, a6, fR, l8, l9, ma, mb, mc, md, me, fS, mf, mg, dh, mh int32
	var fT, mi, mj, fU, mk, ml, mm, mn, mo, mp, mq, fV, mr, ms, mt, fW int32
	var mu, di, mv, dj, dk, dl, b5, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var mw, dv, mx, my, mz, mA, mB, mC, fX, mD, mE, b6, dw, mF, mG, mH int32
	var mI, mJ, mK, mL, mM, fY, fZ, mN, mO, f0, mP, mQ, mR, mS, mT, mU int32
	var mV, f1, mW, mX, mY, f2, mZ, f3, dx, m0, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, m1, m2, m3, m4, m5, m6, N, m7 int32
	var m8, m9 int32
	O = 0
	f4 = m.G1
	if f4 == 2 {
		goto I
	}
	dy = l0
	aC = l1
	V = O
	W = O
	X = O
	dz = O
	ae = O
	af = O
	Y = O
	al = O
	ag = O
	ah = O
	Z = O
	aa = O
J:
	gn = m.G1
	if gn == 2 {
		goto K
	}
	t = O
L:
	gv = m.G1
	if gv == 0 {
		goto M
	}
	a8 = dy
	r = dz
N:
	gx = m.G1
	dA = 0
	if base.B2i32(gx == dA)|base.B2i32(t == dA) != 0 {
		goto O
	}
	dK = a8
P:
	g4 = m.G1
	if g4 == 0 {
		goto Q
	}
	ba = dK
R:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(t == 1) != 0 {
		goto S
	}
	aj = aC
T:
	hC = m.G1
	if hC == 0 {
		goto U
	}
	bc = ba
V:
	hE = m.G1
	if hE == 0 {
		goto W
	}
	cd = bc
	i = al
X:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(t == 2) != 0 {
		goto Y
	}
	u = ag
Z:
	id = m.G1
	if id == 0 {
		goto aa
	}
	bi = cd
	cn = aj
	g = ae
	h = af
	v = ah
ab:
	ir = m.G1
	if ir == 0 {
		goto ac
	}
	ef = cn
	eg = W
	eh = Y
	K = aa
ad:
	ei = bi
	j = ef
	bj = V
	e = eg
	bk = X
	d = eh
	bl = Z
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = m.G1
	if is == 0 {
		goto af
	}
	bm = ei
ag:
	iu = m.G1
	if iu == 0 {
		goto ah
	}
	c = bm
	aI = bj
	aJ = bk
	f = bl
ai:
	iv = m.G1
	if iv == 0 {
		goto aj
	}
	S = j
	aM = aI
	P = aJ
ak:
	iI = m.G1
	if e != 0 {
		goto al
	}
	eG = 1
am:
	if eG != 0 {
		goto an
	}
	Q = e
ao:
	jv = m.G1
	if jv != 0 {
		goto ap
	}
	bE = g + d
aq:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(t == 4) != 0 {
		goto ar
	}
	cT = bE
as:
	jz = m.G1
	if jz == 0 {
		goto at
	}
	aU = cT
	bF = aM
	at = d
au:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(t == 5) != 0 {
		goto av
	}
	aV = bF
aw:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(t == 6) != 0 {
		goto ax
	}
	cU = aU
ay:
	jH = m.G1
	if jH == 0 {
		c3 = cU
		bR = S
		c4 = aV
		c5 = Q
		c6 = P
		c7 = at
		goto i
	}
	eY = cU
	bG = aV
	bH = at
az:
	jI = m.G1
	if jI == 0 {
		goto aA
	}
	bI = eY
aB:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(t == 7) != 0 {
		goto aC
	}
	cV = bI
aD:
	jM = m.G1
	if jM == 0 {
		c3 = cV
		bR = S
		c4 = bG
		c5 = Q
		c6 = P
		c7 = bH
		goto i
	}
	e0 = cV
	e1 = S
	e2 = bG
	e3 = Q
	e4 = P
	e5 = bH
aE:
	jN = m.G1
	if jN != 0 {
		goto aF
	}
	e6 = 4
	e7 = 38
aG:
	au = e1
	T = e6
	ab = e3
	ac = e4
	U = e5
	ak = e7
c:
	jO = m.G1
	if jO == 0 {
		goto aH
	}
	aW = au
aI:
	jP = m.G1
	if ab != 0 {
		goto aJ
	}
	e8 = 1
aK:
	if e8 != 0 {
		goto aL
	}
	ax = ab
aM:
	kC = m.G1
	if kC != 0 {
		goto aN
	}
	bP = g + U
aO:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(t == 9) != 0 {
		goto aP
	}
	fp = bP
aQ:
	kG = m.G1
	if kG != 0 {
		goto aR
	}
	bQ = r + 17
aS:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(t == 10) != 0 {
		goto aT
	}
	fr = bQ
aU:
	c3 = fr
	bR = aW
	c4 = T
	c5 = ax
	c6 = ac
	c7 = U
i:
	kK = m.G1
	if kK != 0 {
		goto aV
	}
	fs = bR + 1
aW:
	s = c3
	k = bR
	l = c4
	n = c5
	o = c6
	p = fs
	q = f
a:
	kL = m.G1
	if kL == 0 {
		goto aX
	}
	fu = s
	fv = k
aY:
	fw = fu
	c8 = fv
	ay = l
	R = n
	az = o
	ad = p
	aA = q
aZ:
	kM = m.G1
	if kM == 0 {
		goto a0
	}
	bT = fw
	aB = c8
a1:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(t == 11) != 0 {
		goto a2
	}
	c9 = bT
a3:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(t == 12) != 0 {
		goto a4
	}
	bV = c9
a5:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(t == 13) != 0 {
		goto a6
	}
	fO = bV
a7:
	lX = m.G1
	if lX == 0 {
		dx = R
		goto j
	}
	bX = fO
	bY = aB
	bZ = ay
	b0 = R
	b1 = az
	b2 = ad
	b3 = aA
	b4 = K
k:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(t == 14) != 0 {
		goto a8
	}
	di = b0
a9:
	mv = m.G1
	if mv == 0 {
		dx = di
		goto j
	}
	dj = bX
	dk = bY
	dl = bZ
	b5 = di
	dm = b1
	dn = g
	do = h
	dp = b2
	dq = i
	dr = u
	ds = v
	dt = b3
	du = b4
l:
	mw = m.G1
	if mw != 0 {
		goto ba
	}
	dv = r + 12
bb:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(t == 15) != 0 {
		goto bc
	}
	f3 = b5
bd:
	dx = f3
j:
	m0 = m.G1
	if m0 == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 56
	f8 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ga = *(*int32)(unsafe.Add(a, uint32(L)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(L)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(L)+20))
	ge = *(*int32)(unsafe.Add(a, uint32(L)+24))
	gf = *(*int32)(unsafe.Add(a, uint32(L)+28))
	gg = *(*int32)(unsafe.Add(a, uint32(L)+32))
	gh = *(*int32)(unsafe.Add(a, uint32(L)+36))
	gi = *(*int32)(unsafe.Add(a, uint32(L)+40))
	gj = *(*int32)(unsafe.Add(a, uint32(L)+44))
	gk = *(*int32)(unsafe.Add(a, uint32(L)+48))
	gl = *(*int32)(unsafe.Add(a, uint32(L)+52))
	gm = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dy = f9
	aC = gm
	V = ga
	W = ge
	X = gb
	dz = gc
	ae = gd
	af = gf
	Y = gg
	al = gh
	ag = gi
	ah = gj
	Z = gk
	aa = gl
	goto J
b:
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = J
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 4
	m6 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(N))) = w
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(N)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(N)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(N)+52)) = I
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 + 56
	m.StepsLeft = b
	return 0
K:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	t = gu
	goto L
M:
	gw = m.G0
	a7 = gw - 32
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = aC
	a8 = a7 + 12
	r = a7
	goto N
O:
	b7 = 0
	gy = m.G1
	if gy == 2 {
		goto bf
	}
	a9 = a8
	dC = b7
bg:
	gF = m.G1
	if gF == 2 {
		goto bh
	}
	dD = b7
bi:
	gM = m.G1
	if gM == 0 {
		goto bj
	}
	ai = dC
	dF = b7
bk:
	gN = m.G1
	if gN == 0 {
		goto bl
	}
bm:
	gP = m.G1
	dG = 0
	if base.B2i32(gP == dG)|base.B2i32(dD == dG) != 0 {
		goto bn
	}
	b8 = ai
bo:
	gS = m.G1
	if gS == 0 {
		goto bp
	}
bq:
	dH = b8
br:
	gT = m.G1
	if gT == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g3 = m.G1
	if g3 == 1 {
		w = a8
		x = aC
		y = V
		z = W
		A = X
		B = ae
		C = af
		D = Y
		E = al
		F = ag
		G = ah
		H = Z
		I = aa
		J = 0
		goto b
	}
	dK = dJ
	goto P
bf:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 8
	gC = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(dB)))
	gE = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	a9 = gD
	dC = gE
	goto bg
bt:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = 0
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = a9
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = ai
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 8
	dJ = 0
	goto m
bh:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	dD = gL
	goto bi
bj:
	dE = *(*int32)(unsafe.Add(a, uint32(a9)))
	ai = dE
	dF = base.B2i32(dE == 0)
	goto bk
bl:
	if dF != 0 {
		goto n
	}
	if ai&3 != 0 {
		goto n
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if gO&31 == 5 {
		dH = ai
		goto br
	}
n:
	goto bm
bn:
	m.StepsLeft = b - 1
	gQ = Fn7669(m, ai, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		goto bt
	}
	b8 = gQ
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(a9))) = b8
	goto bq
bs:
	dJ = dH
	goto m
Q:
	g5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ba = g5
	goto R
S:
	dL = 0
	g7 = m.G1
	if g7 == 2 {
		goto bu
	}
	bb = ba
	dN = dL
bv:
	he = m.G1
	if he != 0 {
		goto bw
	}
	b9 = 0
bx:
	hf = m.G1
	hg = m.G1
	if hg == 2 {
		goto by
	}
	dO = dL
bz:
	if base.B2i32(hf == 0)|base.B2i32(dO == 0) != 0 {
		goto bA
	}
	ca = bb
bB:
	hp = m.G1
	if hp == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dS = 1
	hB = m.G1
	if hB == dS {
		w = ba
		x = aC
		y = V
		z = W
		A = X
		B = ae
		C = af
		D = Y
		E = al
		F = ag
		G = ah
		H = Z
		I = aa
		J = dS
		goto b
	}
	aj = dR
	goto T
bD:
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = 0
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 4
	hx = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bb
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = b9
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 8
	dR = 0
	goto o
bu:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 8
	hb = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(dM)))
	hd = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	bb = hc
	dN = hd
	goto bv
bw:
	b9 = dN
	goto bx
by:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	dO = hm
	goto bz
bA:
	m.StepsLeft = b - 1
	hn = Fn4608(m, bb)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		goto bD
	}
	ca = hn
	goto bB
bC:
	if ca < 0 {
		cb = b9
		goto p
	}
	dP = ca & 16777215
	hq = *(*int32)(unsafe.Add(a, _consts[0]))
	if hq <= dP {
		cb = 0
		goto p
	}
	hr = *(*int32)(unsafe.Add(a, uint32(dP<<4)+uint32(_consts[1])))
	cb = hr
p:
	dR = cb
	goto o
U:
	hD = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	bc = base.B2i32(hD != 1)
	goto V
W:
	if bc != 0 {
		dj = bc
		dk = aj
		dl = V
		b5 = W
		dm = X
		dn = ae
		do = af
		dp = Y
		dq = al
		dr = ag
		ds = ah
		dt = Z
		du = aa
		goto l
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(aj+71))))
	cc = hF & 1
	if cc != 0 {
		dj = cc
		dk = aj
		dl = V
		b5 = W
		dm = X
		dn = ae
		do = af
		dp = Y
		dq = al
		dr = ag
		ds = ah
		dt = Z
		du = aa
		goto l
	}
	hG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cd = cc
	i = hG
	goto X
Y:
	dT = 0
	hI = m.G1
	if hI == 2 {
		goto bE
	}
	bd = i
	dV = dT
bF:
	hP = m.G1
	if hP != 0 {
		goto bG
	}
	ce = 0
bH:
	hQ = m.G1
	hR = m.G1
	if hR == 2 {
		goto bI
	}
	dW = dT
bJ:
	if base.B2i32(hQ == 0)|base.B2i32(dW == 0) != 0 {
		goto bK
	}
	cf = bd
bL:
	h0 = m.G1
	if h0 == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ic = m.G1
	if ic == 1 {
		w = cd
		x = aj
		y = V
		z = W
		A = X
		B = ae
		C = af
		D = Y
		E = i
		F = ag
		G = ah
		H = Z
		I = aa
		J = 2
		goto b
	}
	u = dZ
	goto Z
bN:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = 0
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 4
	h8 = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bd
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = ce
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 8
	dZ = 0
	goto q
bE:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 8
	hM = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(hM)))
	hN = *(*int32)(unsafe.Add(a, uint32(dU)))
	hO = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	bd = hN
	dV = hO
	goto bF
bG:
	ce = dV
	goto bH
bI:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	dW = hX
	goto bJ
bK:
	m.StepsLeft = b - 1
	hY = Fn4608(m, bd)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		goto bN
	}
	cf = hY
	goto bL
bM:
	if cf < 0 {
		cg = ce
		goto r
	}
	dX = cf & 16777215
	h1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if h1 <= dX {
		cg = 0
		goto r
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(dX<<4)+uint32(_consts[1])))
	cg = h2
r:
	dZ = cg
	goto q
aa:
	aD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d0 = 25337428
	ch = 0
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if d1 == ch {
		be = d0
		bf = ch
		goto d
	}
	ci = aD + 1
	aE = d0
	aF = d1
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if cj == 0 {
		goto bP
	}
	if aF == cj {
		goto s
	}
	m.StepsLeft = b - 1
	ie = Fn12717(m, aF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ig = Fn12717(m, cj)
	a = m.M
	b = m.StepsLeft
	if ie == ig {
		goto s
	}
	be = aE
	bf = aF
d:
	m.StepsLeft = b - 1
	ih = Fn12717(m, bf)
	a = m.M
	b = m.StepsLeft
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	m.StepsLeft = b - 1
	ij = Fn12717(m, ii)
	a = m.M
	b = m.StepsLeft
	if ih-ij != 0 {
		goto bQ
	}
	eb = 1114111
bR:
	ec = i + 16
	ed = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ip&32 != 0 {
		goto bS
	}
	ee = ec
bT:
	bi = base.B2i32(ed <= 0)
	cn = aD
	g = ee
	h = ed
	v = eb
	goto ab
bU:
	be = d3
	bf = ch
	goto d
bP:
	be = aE
	bf = aF
	goto d
s:
	d2 = 1
	d3 = aE + d2
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if d4 != 0 {
		ci = ci + d2
		aE = d3
		aF = d4
		goto bO
	}
	goto bU
bQ:
	d5 = 25340728
	ck = 0
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if d6 == ck {
		bg = d5
		bh = ck
		goto e
	}
	cl = aD + 1
	aG = d5
	aH = d6
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if cm == 0 {
		goto bW
	}
	if aH == cm {
		goto t
	}
	m.StepsLeft = b - 1
	ik = Fn12717(m, aH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	il = Fn12717(m, cm)
	a = m.M
	b = m.StepsLeft
	if ik == il {
		goto t
	}
	bg = aG
	bh = aH
e:
	m.StepsLeft = b - 1
	im = Fn12717(m, bh)
	a = m.M
	b = m.StepsLeft
	in = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	m.StepsLeft = b - 1
	io = Fn12717(m, in)
	a = m.M
	b = m.StepsLeft
	if im-io != 0 {
		goto bX
	}
	ea = 256
bY:
	eb = ea
	goto bR
bZ:
	bg = d8
	bh = ck
	goto e
bW:
	bg = aG
	bh = aH
	goto e
t:
	d7 = 1
	d8 = aG + d7
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if d9 != 0 {
		cl = cl + d7
		aG = d8
		aH = d9
		goto bV
	}
	goto bZ
bX:
	ea = 128
	goto bY
bS:
	iq = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = iq
	goto bT
ac:
	if bi != 0 {
		bX = bi
		bY = cn
		bZ = V
		b0 = W
		b1 = X
		b2 = Y
		b3 = Z
		b4 = aa
		goto k
	}
	co = 0
	ef = co
	eg = co
	eh = co
	K = base.B2i32(uint32(v) < 257)
	goto ad
af:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(j+g))))
	bm = base.B2i32(it != 38)
	goto ag
ah:
	if bm != 0 {
		s = bm
		k = j
		l = bj
		n = e
		o = bk
		p = d
		q = bl
		goto a
	}
	bn = j + 1
	if h <= bn {
		fw = bn
		c8 = j
		ay = bj
		R = e
		az = bk
		ad = d
		aA = bl
		goto aZ
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(bn+g))))
	*(*uint8)(unsafe.Add(a, uint32(r)+17)) = uint8(cp)
	c = bn
	aI = cp
	aJ = cp - 97
	f = j - d
	goto ai
aj:
	switch aJ {
	case 0:
		goto b0
	case 1, 2, 3, 4, 5, 7, 8, 9, 10, 12, 13, 14, 15:
		s = c
		k = j
		l = aI
		n = e
		o = aJ
		p = d
		q = f
		goto a
	case 6:
		goto b1
	case 11:
		goto b2
	case 16:
		goto b3
	default:
	}
	iw = base.B2i32(aI != 35)
	if aI != 35 {
		s = c
		k = j
		l = iw
		n = e
		o = aJ
		p = d
		q = f
		goto a
	}
	ej = 2
	cq = j + ej
	cr = g + cq
	cs = int32(*(*int8)(unsafe.Add(a, uint32(cr))))
	ct = h - cq
	if ct < ej {
		goto u
	}
	if uint32(cs-58) < 4294967286 {
		goto u
	}
	cu = 10
	ek = r + 24
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(ek))) = bo
	if ct != 0 {
		goto b4
	}
	en = bo
	eo = bo
b5:
	*(*int32)(unsafe.Add(a, uint32(r+28))) = eo
	bx = cq
	aq = en
b6:
	iF = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if iF != 0 {
		goto b7
	}
	if uint32(v) <= uint32(aq) {
		goto b8
	}
	iG = *(*int32)(unsafe.Add(a, uint32(r)+28))
	eF = bx + iG
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(g+eF))))
	cL = base.B2i32(iH == 59)
	if cL == 0 {
		goto b9
	}
	S = eF
	aM = cL
	P = aq
	goto ak
u:
	ey = base.B2i32(cs&255|32 == 120)
	if ey == 0 {
		goto ca
	}
	aK = j + 3
	aL = h - aK
	if aL < 2 {
		goto cb
	}
	cE = aK + g
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if 4294967285 < uint32(base.I32_extend8_s(ez)-58) {
		goto v
	}
	switch ez&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto v
	default:
		s = c
		k = c
		l = aK
		n = e
		o = aL
		p = d
		q = f
		goto a
	}
b2:
	ew = 2
	cD = j + ew
	bu = base.B2i32(ew <= h-cD)
	if bu == 0 {
		goto cc
	}
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(cD+g))))
	ex = base.B2i32(iD == 15220)
	if ex == 0 {
		goto cd
	}
	au = j
	T = 3
	ab = e
	ac = bu
	U = d
	ak = 60
	goto c
b1:
	eu = 2
	cC = j + eu
	bt = base.B2i32(eu <= h-cC)
	if bt == 0 {
		goto ce
	}
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(cC+g))))
	ev = base.B2i32(iC == 15220)
	if ev == 0 {
		goto cf
	}
	au = j
	T = 3
	ab = e
	ac = bt
	U = d
	ak = 62
	goto c
b3:
	cB = j + 2
	bs = base.B2i32(4 <= h-cB)
	if bs == 0 {
		goto cg
	}
	iB = *(*int32)(unsafe.Add(a, uint32(cB+g)))
	et = base.B2i32(iB == 997486453)
	if et == 0 {
		goto ch
	}
	au = j
	T = 5
	ab = e
	ac = bs
	U = d
	ak = 34
	goto c
b0:
	bq = j + 2
	cA = h - bq
	if 4 <= cA {
		goto ci
	}
	iz = base.B2i32(cA == 3)
	if cA == 3 {
		goto w
	}
	s = c
	k = c
	l = bq
	n = e
	o = iz
	p = d
	q = f
	goto a
b4:
	cv = ct
	am = cr
	an = bo
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	cw = int32(*(*int8)(unsafe.Add(a, uint32(ix)+uint32(_consts[2]))))
	if cw == -1 {
		goto cj
	}
	if cu <= cw {
		goto ck
	}
	el = cu * an
	bp = el + cw
	if base.B2i32(int64(uint64(base.I64_extend_i32_u(cu)*base.I64_extend_i32_u(an))>>32) == 0)&base.B2i32(uint32(el) <= uint32(bp)) == 0 {
		goto cl
	}
cm:
	cx = am + 1
	if cv < 0 {
		am = cx
		an = bp
		goto x
	}
	em = cv - 1
	if em != 0 {
		cv = em
		am = cx
		an = bp
		goto x
	}
	cy = bp
	cz = cx
y:
	en = cy
	eo = cz - cr
	goto b5
cj:
	cy = an
	cz = am
	goto y
ck:
	cy = an
	cz = am
	goto y
cl:
	*(*int32)(unsafe.Add(a, uint32(ek))) = 1
	goto cm
w:
	eq = bq + g
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(eq))))
	br = iA ^ 28781
	er = int32(*(*uint8)(unsafe.Add(a, uint32(eq+2))))
	es = base.B2i32((br|(er^59))&65535 == 0)
	if (br|(er^59))&65535 == 0 {
		e0 = c
		e1 = j
		e2 = es
		e3 = e
		e4 = br
		e5 = d
		goto aE
	}
	s = c
	k = c
	l = es
	n = e
	o = br
	p = d
	q = f
	goto a
ci:
	ep = *(*int32)(unsafe.Add(a, uint32(bq+g)))
	iy = base.B2i32(ep != 997420912)
	if ep != 997420912 {
		goto w
	}
	au = j
	T = 5
	ab = e
	ac = iy
	U = d
	ak = 39
	goto c
cg:
	s = c
	k = c
	l = cB
	n = e
	o = bs
	p = d
	q = f
	goto a
ch:
	s = c
	k = c
	l = et
	n = e
	o = bs
	p = d
	q = f
	goto a
ce:
	s = c
	k = c
	l = cC
	n = e
	o = bt
	p = d
	q = f
	goto a
cf:
	s = c
	k = c
	l = ev
	n = e
	o = bt
	p = d
	q = f
	goto a
cc:
	s = c
	k = c
	l = cD
	n = e
	o = bu
	p = d
	q = f
	goto a
cd:
	s = c
	k = c
	l = ex
	n = e
	o = bu
	p = d
	q = f
	goto a
ca:
	s = c
	k = c
	l = ey
	n = e
	o = cs
	p = d
	q = f
	goto a
cb:
	s = c
	k = c
	l = aK
	n = e
	o = aL
	p = d
	q = f
	goto a
v:
	cF = 16
	eA = r + 24
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(eA))) = bv
	if aL != 0 {
		goto cn
	}
	eD = bv
	eE = bv
co:
	*(*int32)(unsafe.Add(a, uint32(r+28))) = eE
	bx = aK
	aq = eD
	goto b6
cn:
	cG = aL
	ao = cE
	ap = bv
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	cH = int32(*(*int8)(unsafe.Add(a, uint32(iE)+uint32(_consts[2]))))
	if cH == -1 {
		goto cp
	}
	if cF <= cH {
		goto cq
	}
	eB = cF * ap
	bw = eB + cH
	if base.B2i32(int64(uint64(base.I64_extend_i32_u(cF)*base.I64_extend_i32_u(ap))>>32) == 0)&base.B2i32(uint32(eB) <= uint32(bw)) == 0 {
		goto cr
	}
cs:
	cI = ao + 1
	if cG < 0 {
		ao = cI
		ap = bw
		goto z
	}
	eC = cG - 1
	if eC != 0 {
		cG = eC
		ao = cI
		ap = bw
		goto z
	}
	cJ = bw
	cK = cI
A:
	eD = cJ
	eE = cK - cE
	goto co
cp:
	cJ = ap
	cK = ao
	goto A
cq:
	cJ = ap
	cK = ao
	goto A
cr:
	*(*int32)(unsafe.Add(a, uint32(eA))) = 1
	goto cs
b7:
	s = c
	k = c
	l = bx
	n = e
	o = aq
	p = d
	q = f
	goto a
b8:
	s = c
	k = c
	l = bx
	n = e
	o = aq
	p = d
	q = f
	goto a
b9:
	s = c
	k = c
	l = cL
	n = e
	o = aq
	p = d
	q = f
	goto a
al:
	eG = iI
	goto am
an:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(t == 3) != 0 {
		goto ct
	}
	eW = e
cu:
	Q = eW
	goto ao
ct:
	aN = 0
	iK = m.G1
	if iK == 2 {
		goto cv
	}
	by = h
	eH = aN
	eI = aN
	eJ = aN
	eK = aN
cw:
	iU = m.G1
	if iU == 2 {
		goto cx
	}
	bz = aN
cy:
	i1 = m.G1
	if i1 == 0 {
		goto cz
	}
	aP = eH
	aQ = eI
	aR = eJ
	bA = eK
cA:
	i5 = m.G1
	if i5 == 0 {
		goto cB
	}
	bB = by
cC:
	i6 = m.G1
	eP = 0
	if base.B2i32(i6 == eP)|base.B2i32(bz == eP) != 0 {
		goto cD
	}
	aS = aP
cE:
	i9 = m.G1
	if i9 == 0 {
		goto cF
	}
	ar = bB
	eR = aS
cG:
	ja = m.G1
	if ja == 0 {
		goto cH
	}
	bC = eR
cI:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(bz == 1) != 0 {
		goto cJ
	}
	as = bC
cK:
	je = m.G1
	if je == 0 {
		goto cL
	}
	cN = aQ
cM:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(bz == 2) != 0 {
		goto cN
	}
	cO = ar
cO:
	ji = m.G1
	if ji == 0 {
		goto cP
	}
cQ:
	eU = as
cR:
	jk = m.G1
	if jk == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ju = m.G1
	if ju == 1 {
		w = c
		x = S
		y = aM
		z = e
		A = P
		B = g
		C = h
		D = d
		E = i
		F = u
		G = v
		H = f
		I = K
		J = 3
		goto b
	}
	eW = eV
	goto cu
cv:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 20
	iO = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(iO)))
	iP = *(*int32)(unsafe.Add(a, uint32(aO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	iS = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	iT = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	by = iP
	eH = iT
	eI = iQ
	eJ = iR
	eK = iS
	goto cw
f:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = cS
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cP
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = bA
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 20
	eV = 0
	goto B
cx:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 4
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	bz = i0
	goto cy
cz:
	i2 = m.G0
	eL = i2 - 16
	m.G0 = eL
	eM = by + 17
	eN = 24
	if uint32(eN) < uint32(eM) {
		goto cT
	}
	cM = eN
cU:
	m.StepsLeft = b - 1
	i3 = Fn5802(m, cM)
	a = m.M
	b = m.StepsLeft
	i4 = *(*int32)(unsafe.Add(a, _consts[3]))
	aP = base.B2i32(i3 == 0)
	aQ = cM
	aR = eL
	bA = i4
	goto cA
cT:
	cM = eM
	goto cU
cB:
	if aP != 0 {
		ar = by
		eR = aP
		goto cG
	}
	m.StepsLeft = b - 1
	eO = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = eO
	bB = eO
	goto cC
cD:
	m.StepsLeft = b - 1
	i7 = Fn5648(m, bB, bA, 5, aQ)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		cP = bB
		cQ = aP
		cR = aQ
		cS = 0
		goto f
	}
	aS = i7
	goto cE
cF:
	eQ = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+16))) = uint8(eQ)
	*(*int32)(unsafe.Add(a, uint32(aS+12))) = eQ
	eU = aS
	goto cR
cH:
	m.StepsLeft = b - 1
	eS = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = eS
	bC = eS
	goto cI
cJ:
	m.StepsLeft = b - 1
	jc = Fn5648(m, bC, bA, 8197, 24)
	a = m.M
	b = m.StepsLeft
	eT = 1
	jd = m.G1
	if jd == eT {
		cP = ar
		cQ = bC
		cR = aQ
		cS = eT
		goto f
	}
	as = jc
	goto cK
cL:
	*(*int32)(unsafe.Add(a, uint32(as+20))) = ar
	*(*int64)(unsafe.Add(a, uint32(as+12))) = 0
	cN = as + 16
	goto cM
cN:
	bD = 1
	m.StepsLeft = b - 1
	jg = Fn5850(m, bD, ar, bD, bD)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == bD {
		cP = ar
		cQ = as
		cR = cN
		cS = 2
		goto f
	}
	cO = jg
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	jj = 0
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(jj)
	goto cQ
cS:
	m.G0 = aR + 16
	eV = eU
	goto B
ap:
	bE = c
	goto aq
ar:
	m.StepsLeft = b - 1
	jx = Fn9569(m, Q, bE, f)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		w = bE
		x = S
		y = aM
		z = Q
		A = P
		B = g
		C = h
		D = d
		E = i
		F = u
		G = v
		H = f
		I = K
		J = 4
		goto b
	}
	cT = jx
	goto as
at:
	if K != 0 {
		eY = cT
		bG = aM
		bH = d
		goto az
	}
	eX = r + 18
	jA = *(*int32)(unsafe.Add(a, uint32(u)+28))
	aU = eX
	bF = eX
	at = jA
	goto au
av:
	m.StepsLeft = b - 1
	jC = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, P, bF, u)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		w = aU
		x = S
		y = bF
		z = Q
		A = P
		B = g
		C = h
		D = at
		E = i
		F = u
		G = v
		H = f
		I = K
		J = 5
		goto b
	}
	aV = jC
	goto aw
ax:
	m.StepsLeft = b - 1
	jF = Fn9569(m, Q, aU, aV)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		w = aU
		x = S
		y = aV
		z = Q
		A = P
		B = g
		C = h
		D = at
		E = i
		F = u
		G = v
		H = f
		I = K
		J = 6
		goto b
	}
	cU = jF
	goto ay
aA:
	*(*uint8)(unsafe.Add(a, uint32(r)+17)) = uint8(P)
	bI = r + 17
	goto aB
aC:
	eZ = 1
	m.StepsLeft = b - 1
	jK = Fn9569(m, Q, bI, eZ)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == eZ {
		w = bI
		x = S
		y = bG
		z = Q
		A = P
		B = g
		C = h
		D = bH
		E = i
		F = u
		G = v
		H = f
		I = K
		J = 7
		goto b
	}
	cV = jK
	goto aD
aF:
	e6 = e2
	e7 = e0
	goto aG
aH:
	*(*uint8)(unsafe.Add(a, uint32(r)+17)) = uint8(ak)
	aW = au + T
	goto aI
aJ:
	e8 = jP
	goto aK
aL:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(t == 8) != 0 {
		goto cV
	}
	fo = ab
cW:
	ax = fo
	goto aM
cV:
	aX = 0
	jR = m.G1
	if jR == 2 {
		goto cX
	}
	bJ = h
	e9 = aX
	fa = aX
	fb = aX
	fc = aX
cY:
	j1 = m.G1
	if j1 == 2 {
		goto cZ
	}
	bK = aX
c0:
	j8 = m.G1
	if j8 == 0 {
		goto c1
	}
	aZ = e9
	a0 = fa
	a1 = fb
	bL = fc
c2:
	kc = m.G1
	if kc == 0 {
		goto c3
	}
	bM = bJ
c4:
	kd = m.G1
	fh = 0
	if base.B2i32(kd == fh)|base.B2i32(bK == fh) != 0 {
		goto c5
	}
	a2 = aZ
c6:
	kg = m.G1
	if kg == 0 {
		goto c7
	}
	av = bM
	fj = a2
c8:
	kh = m.G1
	if kh == 0 {
		goto c9
	}
	bN = fj
da:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(bK == 1) != 0 {
		goto db
	}
	aw = bN
dc:
	kl = m.G1
	if kl == 0 {
		goto dd
	}
	cX = a0
de:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(bK == 2) != 0 {
		goto df
	}
	cY = av
dg:
	kp = m.G1
	if kp == 0 {
		goto dh
	}
di:
	fm = aw
dj:
	kr = m.G1
	if kr == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	kB = m.G1
	if kB == 1 {
		w = ak
		x = aW
		y = T
		z = ab
		A = ac
		B = g
		C = h
		D = U
		E = i
		F = u
		G = v
		H = f
		I = K
		J = 8
		goto b
	}
	fo = fn
	goto cW
cX:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 20
	jV = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(aY)))
	jX = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	j0 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	bJ = jW
	e9 = j0
	fa = jX
	fb = jY
	fc = jZ
	goto cY
g:
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = c2
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 4
	kx = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cZ
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = bL
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 20
	fn = 0
	goto C
cZ:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	bK = j7
	goto c0
c1:
	j9 = m.G0
	fd = j9 - 16
	m.G0 = fd
	fe = bJ + 17
	ff = 24
	if uint32(ff) < uint32(fe) {
		goto dl
	}
	cW = ff
dm:
	m.StepsLeft = b - 1
	ka = Fn5802(m, cW)
	a = m.M
	b = m.StepsLeft
	kb = *(*int32)(unsafe.Add(a, _consts[3]))
	aZ = base.B2i32(ka == 0)
	a0 = cW
	a1 = fd
	bL = kb
	goto c2
dl:
	cW = fe
	goto dm
c3:
	if aZ != 0 {
		av = bJ
		fj = aZ
		goto c8
	}
	m.StepsLeft = b - 1
	fg = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = fg
	bM = fg
	goto c4
c5:
	m.StepsLeft = b - 1
	ke = Fn5648(m, bM, bL, 5, a0)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		cZ = bM
		c0 = aZ
		c1 = a0
		c2 = 0
		goto g
	}
	a2 = ke
	goto c6
c7:
	fi = 0
	*(*uint8)(unsafe.Add(a, uint32(a2+16))) = uint8(fi)
	*(*int32)(unsafe.Add(a, uint32(a2+12))) = fi
	fm = a2
	goto dj
c9:
	m.StepsLeft = b - 1
	fk = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = fk
	bN = fk
	goto da
db:
	m.StepsLeft = b - 1
	kj = Fn5648(m, bN, bL, 8197, 24)
	a = m.M
	b = m.StepsLeft
	fl = 1
	kk = m.G1
	if kk == fl {
		cZ = av
		c0 = bN
		c1 = a0
		c2 = fl
		goto g
	}
	aw = kj
	goto dc
dd:
	*(*int32)(unsafe.Add(a, uint32(aw+20))) = av
	*(*int64)(unsafe.Add(a, uint32(aw+12))) = 0
	cX = aw + 16
	goto de
df:
	bO = 1
	m.StepsLeft = b - 1
	kn = Fn5850(m, bO, av, bO, bO)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == bO {
		cZ = av
		c0 = aw
		c1 = cX
		c2 = 2
		goto g
	}
	cY = kn
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(cX))) = cY
	kq = 0
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(kq)
	goto di
dk:
	m.G0 = a1 + 16
	fn = fm
	goto C
aN:
	bP = ak
	goto aO
aP:
	m.StepsLeft = b - 1
	kE = Fn9569(m, ax, bP, f)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		w = bP
		x = aW
		y = T
		z = ax
		A = ac
		B = g
		C = h
		D = U
		E = i
		F = u
		G = v
		H = f
		I = K
		J = 9
		goto b
	}
	fp = kE
	goto aQ
aR:
	bQ = fp
	goto aS
aT:
	fq = 1
	m.StepsLeft = b - 1
	kI = Fn9569(m, ax, bQ, fq)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == fq {
		w = bQ
		x = aW
		y = T
		z = ax
		A = ac
		B = g
		C = h
		D = U
		E = i
		F = u
		G = v
		H = f
		I = K
		J = 10
		goto b
	}
	fr = kI
	goto aU
aV:
	fs = c7
	goto aW
aX:
	bS = k + 1
	ft = base.B2i32(bS < h)
	if bS < h {
		ei = ft
		j = bS
		bj = l
		e = n
		bk = o
		d = p
		bl = q
		goto ae
	}
	fu = ft
	fv = bS
	goto aY
a0:
	kN = base.B2i32(R == 0)
	if R == 0 {
		bX = kN
		bY = c8
		bZ = ay
		b0 = R
		b1 = az
		b2 = ad
		b3 = aA
		b4 = K
		goto k
	}
	bT = g + ad
	aB = h - ad
	goto a1
a2:
	m.StepsLeft = b - 1
	kP = Fn9569(m, R, bT, aB)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		w = bT
		x = aB
		y = ay
		z = R
		A = az
		B = g
		C = h
		D = ad
		E = i
		F = u
		G = v
		H = aA
		I = K
		J = 11
		goto b
	}
	c9 = kP
	goto a3
a4:
	fx = 0
	kS = m.G1
	if kS == 2 {
		goto dn
	}
	bU = i
	fz = fx
do:
	kZ = m.G1
	if kZ != 0 {
		goto dp
	}
	da = 0
dq:
	k0 = m.G1
	k1 = m.G1
	if k1 == 2 {
		goto dr
	}
	fA = fx
ds:
	if base.B2i32(k0 == 0)|base.B2i32(fA == 0) != 0 {
		goto dt
	}
	db = bU
du:
	la = m.G1
	if la == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	lm = m.G1
	if lm == 1 {
		w = c9
		x = aB
		y = ay
		z = R
		A = az
		B = g
		C = h
		D = ad
		E = i
		F = u
		G = v
		H = aA
		I = K
		J = 12
		goto b
	}
	bV = fD
	goto a5
dw:
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(le))) = 0
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 4
	li = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = bU
	*(*int32)(unsafe.Add(a, uint32(fC)+4)) = da
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 8
	fD = 0
	goto D
dn:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 8
	kW = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(kW)))
	kX = *(*int32)(unsafe.Add(a, uint32(fy)))
	kY = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	bU = kX
	fz = kY
	goto do
dp:
	da = fz
	goto dq
dr:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 4
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	fA = k7
	goto ds
dt:
	m.StepsLeft = b - 1
	k8 = Fn4608(m, bU)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		goto dw
	}
	db = k8
	goto du
dv:
	if db < 0 {
		dc = da
		goto E
	}
	fB = db & 16777215
	lb = *(*int32)(unsafe.Add(a, _consts[0]))
	if lb <= fB {
		dc = 0
		goto E
	}
	lc = *(*int32)(unsafe.Add(a, uint32(fB<<4)+uint32(_consts[1])))
	dc = lc
E:
	fD = dc
	goto D
a6:
	lo = m.G1
	if lo == 2 {
		goto dx
	}
	a4 = R
	a5 = bV
dy:
	lv = m.G1
	if lv == 2 {
		goto dz
	}
	dd = 0
dA:
	lC = m.G1
	if a5 != 0 {
		goto dB
	}
	fF = 1
dC:
	if fF != 0 {
		goto dD
	}
	bW = a4
dE:
	lH = m.G1
	if lH == 0 {
		goto dF
	}
	df = a5
dG:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(dd == 1) != 0 {
		goto dH
	}
	fJ = bW
dI:
	lM = m.G1
	if lM == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	lW = m.G1
	if lW == 1 {
		w = bV
		x = aB
		y = ay
		z = R
		A = az
		B = g
		C = h
		D = ad
		E = i
		F = u
		G = v
		H = aA
		I = K
		J = 13
		goto b
	}
	fO = dg
	goto a7
dx:
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr - 8
	ls = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(ls)))
	lt = *(*int32)(unsafe.Add(a, uint32(fE)))
	lu = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	a4 = lt
	a5 = lu
	goto dy
F:
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = fM
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 4
	lS = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fK
	*(*int32)(unsafe.Add(a, uint32(fN)+4)) = fL
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 8
	dg = 0
	goto h
dz:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 4
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	dd = lB
	goto dA
dB:
	fF = lC
	goto dC
dD:
	lD = m.G1
	fG = 0
	if base.B2i32(lD == fG)|base.B2i32(dd == fG) != 0 {
		goto dK
	}
	de = a4
dL:
	lG = m.G1
	if lG == 0 {
		goto dM
	}
	bW = de
	goto dE
dK:
	fH = 0
	m.StepsLeft = b - 1
	lE = Fn4640(m, a4, fH)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		fK = a4
		fL = a5
		fM = fH
		goto F
	}
	de = lE
	goto dL
dM:
	dg = de
	goto h
dF:
	lI = *(*int32)(unsafe.Add(a, uint32(a5+68)))
	df = lI & 16777215
	goto dG
dH:
	m.StepsLeft = b - 1
	lK = Fn4640(m, bW, df)
	a = m.M
	b = m.StepsLeft
	fI = 1
	lL = m.G1
	if lL == fI {
		fK = bW
		fL = df
		fM = fI
		goto F
	}
	fJ = lK
	goto dI
dJ:
	dg = fJ
	goto h
a8:
	fP = 0
	lZ = m.G1
	if lZ == 2 {
		goto dN
	}
	a6 = i
	fR = fP
dO:
	l8 = m.G1
	if l8 == 2 {
		goto dP
	}
	fS = fP
dQ:
	mf = m.G1
	if mf == 0 {
		goto dR
	}
	dh = fR
dS:
	mh = m.G1
	fT = 0
	if base.B2i32(mh == fT)|base.B2i32(fS == fT) != 0 {
		goto dT
	}
	fU = a6
dU:
	mk = m.G1
	if mk == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	mu = m.G1
	if mu == 1 {
		w = bX
		x = bY
		y = bZ
		z = b0
		A = b1
		B = g
		C = h
		D = b2
		E = i
		F = u
		G = v
		H = b3
		I = b4
		J = 14
		goto b
	}
	di = fW
	goto a9
dN:
	l2 = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l4 - 8
	l5 = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(l5)))
	l6 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	l7 = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	a6 = l6
	fR = l7
	goto dO
dW:
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = 0
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 4
	mq = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = a6
	*(*int32)(unsafe.Add(a, uint32(fV)+4)) = dh
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + 8
	fW = 0
	goto G
dP:
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb - 4
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	fS = me
	goto dQ
dR:
	m.StepsLeft = b - 1
	mg = Fn7626(m, a6)
	a = m.M
	b = m.StepsLeft
	dh = mg
	goto dS
dT:
	m.StepsLeft = b - 1
	mi = Fn9561(m, dh, a6)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == 1 {
		goto dW
	}
	fU = mi
	goto dU
dV:
	fW = fU
	goto G
ba:
	dv = dj
	goto bb
bc:
	my = m.G1
	if my == 2 {
		goto dX
	}
	b6 = 1
	dw = dv
dY:
	mF = m.G1
	mG = m.G1
	if mG == 2 {
		goto dZ
	}
	fY = 0
d0:
	if base.B2i32(mF == 0)|base.B2i32(fY == 0) != 0 {
		goto d1
	}
	f0 = b6
d2:
	mP = m.G1
	if mP == 0 {
		goto d3
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	mZ = m.G1
	if mZ == 1 {
		w = dv
		x = dk
		y = dl
		z = b5
		A = dm
		B = dn
		C = do
		D = dp
		E = dq
		F = dr
		G = ds
		H = dt
		I = du
		J = 15
		goto b
	}
	f3 = f2
	goto bd
dX:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 8
	mC = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(mC)))
	mD = *(*int32)(unsafe.Add(a, uint32(fX)))
	mE = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	b6 = mD
	dw = mE
	goto dY
d4:
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = fZ
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU + 4
	mV = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = b6
	*(*int32)(unsafe.Add(a, uint32(f1)+4)) = dw
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY + 8
	f2 = 0
	goto H
dZ:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 4
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	fY = mM
	goto d0
d1:
	fZ = 0
	m.StepsLeft = b - 1
	mN = Fn10987(m, b6, dw, fZ)
	a = m.M
	b = m.StepsLeft
	mO = m.G1
	if mO == 1 {
		goto d4
	}
	f0 = mN
	goto d2
d3:
	f2 = f0
	goto H
be:
	m.G0 = r + 32
	m.StepsLeft = b
	return dx
}
func Fn498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bO = float64(0)
	r = Y
	bZ = Y
	q = Y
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
	bX = au
	bL = aS
	bM = G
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
	cY = bX
	cU = bL
	cV = bM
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
	bO = iH
	r = c7
	bZ = c8
	q = c9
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
		p = bO
		l = r
		n = q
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
	iI = *(*float64)(unsafe.Add(a, uint32(aV)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(aV)+4))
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
	Fn5145(m, s, 25187828)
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
	iK = Fn4280(m, s)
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
	iL = Fn7692(m, s)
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
	Fn5145(m, s, 25187828)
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
	dR = Fn7669(m, s, ca, 25187828, 3505)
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
	ad = 25289449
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
		p = d
		l = r
		n = q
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
	eq = Fn11027(m)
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
	eu = Fn11149(m, ax)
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
	ez = Fn5091(m, 0, ay, az, ad, P)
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
	eF = Fn11004(m, a4, a5, ck, a6)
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
		bX = d
		bL = r
		bM = q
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
	eY = Fn9997(m, 25285091, co)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		h = e
		i = c
		j = f
		k = af
		p = d
		l = r
		n = q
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
	e2 = Fn10005(m, be)
	a = m.M
	b = m.StepsLeft
	aB = e2
	goto N
O:
	m.StepsLeft = b - 1
	e4 = Fn6021(m, c, aB)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		h = e
		i = c
		j = f
		k = aB
		p = d
		l = r
		n = q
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
	fb = Fn9997(m, 25170112, cq)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		h = e
		i = c
		j = f
		k = ag
		p = d
		l = r
		n = q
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
	ff = Fn10005(m, bh)
	a = m.M
	b = m.StepsLeft
	aD = ff
	goto Z
aa:
	m.StepsLeft = b - 1
	fh = Fn6021(m, c, aD)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		h = e
		i = c
		j = f
		k = aD
		p = d
		l = r
		n = q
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
	fo = Fn9997(m, 25221200, 4)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		h = e
		i = c
		j = f
		k = ah
		p = d
		l = r
		n = q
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
	fs = Fn10005(m, bj)
	a = m.M
	b = m.StepsLeft
	aF = fs
	goto aj
ak:
	m.StepsLeft = b - 1
	fu = Fn6021(m, c, aF)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		h = e
		i = c
		j = f
		k = aF
		p = d
		l = r
		n = q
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
	fB = Fn9997(m, 25228048, 3)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		h = e
		i = c
		j = f
		k = ai
		p = d
		l = r
		n = q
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
	fF = Fn10005(m, bl)
	a = m.M
	b = m.StepsLeft
	aH = fF
	goto at
au:
	m.StepsLeft = b - 1
	fH = Fn6021(m, c, aH)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		h = e
		i = c
		j = f
		k = aH
		p = d
		l = r
		n = q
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
	fO = Fn9997(m, 25170189, 4)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		h = e
		i = c
		j = f
		k = aj
		p = d
		l = r
		n = q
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
	fS = Fn10005(m, bn)
	a = m.M
	b = m.StepsLeft
	aJ = fS
	goto aD
aE:
	m.StepsLeft = b - 1
	fU = Fn6021(m, c, aJ)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		h = e
		i = c
		j = f
		k = aJ
		p = d
		l = r
		n = q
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
	f1 = Fn9997(m, 25221200, 4)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		h = e
		i = c
		j = f
		k = ak
		p = d
		l = r
		n = q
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
	f5 = Fn10005(m, bp)
	a = m.M
	b = m.StepsLeft
	aL = f5
	goto aN
aO:
	m.StepsLeft = b - 1
	f7 = Fn6021(m, c, aL)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		h = e
		i = c
		j = f
		k = aL
		p = d
		l = r
		n = q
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
	gd = Fn9997(m, 25228048, 3)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		h = e
		i = c
		j = f
		k = al
		p = d
		l = v
		n = q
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
	gh = Fn10005(m, br)
	a = m.M
	b = m.StepsLeft
	aM = gh
	goto aX
aY:
	m.StepsLeft = b - 1
	gj = Fn6021(m, c, aM)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		h = e
		i = c
		j = f
		k = aM
		p = d
		l = v
		n = q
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
	gq = Fn9997(m, 25170189, 4)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		h = e
		i = c
		j = f
		k = am
		p = d
		l = v
		n = F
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
	gu = Fn10005(m, bt)
	a = m.M
	b = m.StepsLeft
	Q = gu
	goto a7
a8:
	m.StepsLeft = b - 1
	gw = Fn6021(m, c, Q)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		h = e
		i = c
		j = f
		k = Q
		p = d
		l = v
		n = F
		o = 17
		goto a
	}
	aN = gw
	goto a9
ba:
	m.StepsLeft = b - 1
	gz = Fn537(m, v, F, aN, f)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		h = e
		i = aN
		j = f
		k = Q
		p = d
		l = v
		n = F
		o = 18
		goto a
	}
	bu = gz
	goto bb
bd:
	m.StepsLeft = b - 1
	gD = Fn538(m, B)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		h = e
		i = B
		j = f
		k = w
		p = d
		l = x
		n = y
		o = 19
		goto a
	}
	aO = gD
	goto be
bf:
	m.StepsLeft = b - 1
	gG = Fn539(m, e, aO)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		h = e
		i = aO
		j = f
		k = w
		p = d
		l = x
		n = y
		o = 20
		goto a
	}
	aP = gG
	goto bg
bh:
	m.StepsLeft = b - 1
	gJ = Fn540(m, aP, f)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		h = e
		i = aP
		j = f
		k = w
		p = d
		l = x
		n = y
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
		cY = d
		cU = bw
		cV = G
		goto bF
	}
	aQ = E + 12
	S = E + 8
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn495(m, R, aQ, S)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		h = e
		i = R
		j = f
		k = aQ
		p = d
		l = S
		n = G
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
		p = d
		l = S
		n = G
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
	iN = *(*float64)(unsafe.Add(a, uint32(bx)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(bx)+4))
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
	Fn5145(m, t, 25187828)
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
	iP = Fn4280(m, t)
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
	iQ = Fn7692(m, t)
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
	Fn5145(m, t, 25187828)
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
	hp = Fn7669(m, t, cF, 25187828, 3505)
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
	aR = 25603396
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
		p = au
		l = S
		n = G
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
	m.StepsLeft = b - 1
	cK = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = cK
	hW = *(*int32)(unsafe.Add(a, uint32(cK+28)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW+12)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX+328)))
	bF = hY
	bG = bE
	goto dM
dN:
	m.StepsLeft = b - 1
	h0 = Fn5660(m, bF, bC, bD, aR)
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
	Fn5653(m, H, ar)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		h = H
		i = ar
		j = J
		k = T
		p = au
		l = aS
		n = G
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
	Fn5083(m, aT, 25261340, 0)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		h = aT
		i = bI
		j = bJ
		k = bK
		p = bX
		l = bL
		n = bM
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
	Fn5083(m, bN, 25261340, 0)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		h = bN
		i = cR
		j = cS
		k = cT
		p = cY
		l = cU
		n = cV
		o = 27
		goto a
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn506(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var L, hz, hA, hB, hC, hD, y, hE, hF, hG, hH, hI, hJ, hK, b, bm int32
	var cU, bn, N, w, u, hL, hM, hN, hO, hP, hQ, hR, e, hS, hT, cV int32
	var d, hU, cW, hV, hW, I, hX, hY, aq, hZ, cX, h0, cY, h1, h2, h3 int32
	var h4, h5, h6, aE, h7, cZ, h8, h9, ia, bo, ib, ic, c0, c1, bp, c2 int32
	var ar, aF, as, id, bq, ie, O, br, ig, ih, ii, c3, c4, bs, c5, bt int32
	var c6, c7, c8, c9, da, db, dc, bu, ij, ik, dd, de, df, il, dg, im int32
	var in, dh, io, di, ip, dj, bv, bw, iq, aG, ir, is, it, iu, iv, aH int32
	var iw, ix, iy, o, dk, dl, iz, iA, iB, iC, iD, iE, iF, dm, iG, iH int32
	var dn, do, aI, dp, z, iI, iJ, iK, bx, dq, dr, at, ds, dt, by, du int32
	var dv, iL, dw, dx, bz, iM, dy, iN, iO, dz, iP, iQ, iR, iS, iT, iU int32
	var iV, iW, iX, iY, iZ, i0, aJ, i1, i2, i3, i4, i5, i6, dA, P, bA int32
	var bB, X, i7, i8, v, aK, i9, bC, ja, Q, bD, jb, jc, jd, dB, dC int32
	var bE, dD, bF, dE, dF, dG, dH, dI, dJ, dK, bG, je, jf, dL, dM, dN int32
	var jg, dO, jh, ji, dP, jj, dQ, jk, dR, bH, bI, jl, aL, jm, jn, jo int32
	var jp, jq, aM, jr, js, jt, p, dS, dT, ju, jv, jw, jx, jy, jz, jA int32
	var dU, jB, jC, dV, dW, aN, dX, A, jD, jE, jF, bJ, dY, dZ, au, d0 int32
	var d1, bK, d2, d3, jG, d4, d5, bL, jH, d6, jI, jJ, d7, jK, jL, jM int32
	var jN, jO, jP, jQ, jR, jS, jT, jU, jV, aO, jW, jX, jY, jZ, j0, j1 int32
	var d8, Y, bM, bN, bO, j2, d9, av, aw, Z, j3, ea, j4, R, j5, j6 int32
	var j7, eb, bP, ec, ed, bQ, ee, ef, eg, eh, ei, ej, ek, bR, j8, j9 int32
	var el, em, en, ka, eo, kb, kc, kd, ep, ke, eq, bS, kf, aP, kg, kh int32
	var ki, kj, kk, aQ, kl, km, kn, q, er, es, ko, kp, kq, kr, ks, kt int32
	var ku, et, kv, kw, eu, ev, aR, ew, B, kx, ky, kz, bT, ex, ey, ax int32
	var ez, eA, bU, eB, eC, kA, eD, eE, bV, kB, eF, kC, kD, eG, kE, kF int32
	var kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, aS, kQ, kR, kS, kT, kU int32
	var kV, eH, bW, aT, bX, kW, kX, kY, kZ, eI, eJ, k0, bY, aU, aa, ab int32
	var J, k1, k2, aV, eK, k3, k4, k5, k6, bZ, k7, eL, ay, aW, k8, b0 int32
	var k9, S, b1, la, lb, lc, eM, eN, b2, eO, b3, eP, eQ, eR, eS, eT int32
	var eU, eV, b4, ld, le, eW, eX, eY, lf, eZ, lg, lh, e0, li, e1, lj int32
	var e2, b5, b6, lk, aX, ll, lm, ln, lo, lp, aY, lq, lr, ls, r, e3 int32
	var e4, lt, lu, lv, lw, lx, ly, lz, e5, lA, lB, e6, e7, aZ, e8, C int32
	var lC, lD, lE, b7, e9, fa, az, fb, fc, b8, fd, fe, lF, ff, fg, b9 int32
	var lG, fh, lH, lI, fi, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT int32
	var lU, a0, lV, lW, lX, lY, lZ, l1, fj, T, ca, cb, ac, l2, l3, a1 int32
	var ad, l4, cc, l5, U, cd, l6, l7, l8, fk, fl, ce, fm, cf, fn, fo int32
	var fp, fq, fr, fs, ft, cg, l9, ma, fu, fv, fw, mb, fx, mc, md, fy int32
	var me, fz, mf, fA, ch, ci, mg, a2, mh, mi, mj, mk, ml, a3, mm, mn int32
	var mo, s, fB, fC, mp, mq, mr, ms, mt, mu, mv, fD, mw, mx, fE, fF int32
	var a4, fG, D, my, mz, mA, cj, fH, fI, aA, fJ, fK, ck, fL, fM, mB int32
	var fN, fO, cl, mC, fP, mD, mE, fQ, mF, mG, mH, mI, mJ, mK, mL, mM int32
	var mN, mO, mP, mQ, a5, mR, mS, mT, mU, mV, mW, fR, ae, cm, cn, co int32
	var mX, fS, aB, a6, a7, mY, mZ, V, m0, m1, m2, fT, fU, fV, fW, cp int32
	var fX, fY, fZ, f0, f1, f2, f3, cq, m3, m4, f4, f5, f6, m5, f7, m6 int32
	var m7, m8, m9, f8, f9, na, a8, nb, nc, nd, ne, nf, a9, ng, nh, ni int32
	var t, ga, gb, nj, nk, nl, nm, nn, no, np, gc, nq, nr, gd, ge, ba int32
	var gf, E, ns, nt, nu, cr, gg, gh, aC, gi, gj, cs, gk, gl, nv, gm int32
	var gn, ct, nw, gp, nx, ny, gq, nz, nA, nB, nC, nD, nE, nF, nG, nH int32
	var nI, nJ, nK, bb, nL, nM, nN, nO, nP, nQ, gr, bc, nR, nS, cu, nT int32
	var gs, nU, F, cv, bd, nV, nW, be, nX, nY, cw, gt, gu, gv, gw, nZ int32
	var gx, cx, n0, f, g, h, i, j, k, n1, n2, n3, n4, n5, n6, G int32
	var n7, n8, n9 int32
	var oa, af, gy, x, ob, gz, K, l float32
	var oc, aD, od, cy, cz, oe, gA, H, of, ag, bf, gB, gC, gD, gE, gF float64
	var gG, cA, gH, gI, cB, og, cC, oh, gJ, ah, oi, ai, bg, gK, gL, gM float64
	var gN, gO, gP, cD, gQ, gR, cE, oj, cF, ok, gS, aj, ol, ak, bh, gT float64
	var gU, gV, gW, gX, gY, cG, gZ, g0, cH, om, cI, on, g1, cJ, W, oo float64
	var al, bi, g2, g3, g4, g5, g6, g7, cK, g8, g9, cL, op, cM, oq, ha float64
	var am, or, an, bj, hb, hc, hd, he, hf, hg, cN, hh, hi, cO, os, cP float64
	var ot, hj, ao, ou, ap, bk, hk, hl, hm, hn, ho, hp, cQ, hq, hr, cR float64
	var ov, cS, ow, hs, cT, bl, n float64
	var ht, hu, hv, hw, hx, hy int64
	L = 0
	hz = m.G1
	if hz == 2 {
		goto A
	}
	b = l0
	bm = L
	cU = L
	bn = L
	aD = float64(0)
	N = L
	w = L
	u = L
	af = float32(0)
B:
	hL = m.G1
	if hL == 2 {
		goto C
	}
	e = L
D:
	hS = m.G1
	if hS == 0 {
		goto E
	}
	d = cU
F:
	hU = m.G1
	cW = 0
	if base.B2i32(hU == cW)|base.B2i32(e == cW) != 0 {
		goto G
	}
	I = bn
H:
	hX = m.G1
	if hX == 0 {
		goto I
	}
	aq = bm
J:
	hZ = m.G1
	if aq != 0 {
		goto K
	}
	cX = 1
L:
	if cX != 0 {
		goto M
	}
	cz = aD
N:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(e == 2) != 0 {
		goto O
	}
	gA = cz
P:
	H = gA
Q:
	h5 = m.G1
	if h5 == 0 {
		goto R
	}
	aE = aq
S:
	h7 = m.G1
	if aE != 0 {
		goto T
	}
	cZ = 1
U:
	if cZ != 0 {
		goto V
	}
W:
	ia = m.G1
	if ia == 0 {
		goto X
	}
	bo = aE
	x = af
Y:
	ib = m.G1
	if ib == 0 {
		goto Z
	}
	ar = bo
	aF = I
	as = N
aa:
	id = m.G1
	if id == 0 {
		goto ab
	}
	O = ar
	br = aF
ac:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(e == 4) != 0 {
		goto ad
	}
	ag = H
ae:
	ii = m.G1
	if ii == 0 {
		goto af
	}
	bv = O
	bw = br
	cB = ag
ag:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(e == 5) != 0 {
		goto ah
	}
ai:
	i5 = m.G1
	if i5 == 0 {
		goto aj
	}
	dA = bv
ak:
	P = dA
	bA = bw
	ah = cB
	bB = as
	X = w
b:
	i7 = m.G1
	if i7 == 0 {
		goto al
	}
	v = bA
	aK = bB
am:
	i9 = m.G1
	if i9 == 0 {
		goto an
	}
	Q = P
	bD = aK
ao:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(e == 6) != 0 {
		goto ap
	}
	ai = ah
aq:
	jd = m.G1
	if jd == 0 {
		goto ar
	}
	bH = Q
	cE = ai
	bI = bD
as:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(e == 7) != 0 {
		goto at
	}
au:
	j0 = m.G1
	if j0 == 0 {
		goto av
	}
	d8 = bH
aw:
	Y = d8
	aj = cE
	bM = bI
	bN = X
	bO = u
c:
	j2 = m.G1
	if j2 == 0 {
		goto ax
	}
	av = bM
	aw = bN
	Z = bO
ay:
	j3 = m.G1
	if j3 == 0 {
		goto az
	}
	R = Y
aA:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(e == 8) != 0 {
		goto aB
	}
	ak = aj
aC:
	j7 = m.G1
	if j7 == 0 {
		goto aD
	}
	bS = R
	cH = ak
aE:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(e == 9) != 0 {
		goto aF
	}
aG:
	kU = m.G1
	if kU == 0 {
		goto aH
	}
	eH = av
aI:
	bW = bS
	cJ = cH
	aT = eH
	bX = Z
d:
	kW = m.G1
	if kW == 0 {
		goto aJ
	}
	bY = bW
	aU = v
	W = cJ
	aa = aT
	ab = aw
	J = bX
aK:
	k1 = m.G1
	k2 = m.G1
	if k2 != 0 {
		goto aL
	}
	aV = base.B2i32(bY&128 == 0)
aM:
	if aV != 0 {
		goto aN
	}
	eK = 1
aO:
	if eK != 0 {
		goto aP
	}
	K = x
aQ:
	k6 = m.G1
	if k6 != 0 {
		goto aR
	}
	bZ = base.F32_ne(K, math.Float32frombits(uint32(0x7f800000)))
aS:
	k7 = m.G1
	if k7 == 0 {
		goto aT
	}
	ay = bZ
	aW = aU
aU:
	k8 = m.G1
	if k8 == 0 {
		goto aV
	}
	S = ay
	b1 = aW
aW:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(e == 11) != 0 {
		goto aX
	}
	al = W
aY:
	lc = m.G1
	if lc == 0 {
		goto aZ
	}
	b5 = S
	b6 = b1
	cL = al
a0:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(e == 12) != 0 {
		goto a1
	}
a2:
	lZ = m.G1
	if lZ == 0 {
		goto a3
	}
	fj = b5
a4:
	T = fj
	ca = b6
	am = cL
	cb = aa
	ac = ab
e:
	l2 = m.G1
	if l2 == 0 {
		goto a5
	}
	a1 = ca
	ad = cb
a6:
	l4 = m.G1
	if l4 == 0 {
		goto a7
	}
	U = T
	cd = a1
a8:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(e == 13) != 0 {
		goto a9
	}
	an = am
ba:
	l8 = m.G1
	if l8 == 0 {
		goto bb
	}
	ch = U
	ci = cd
	cO = an
bc:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(e == 14) != 0 {
		goto bd
	}
be:
	mV = m.G1
	if mV == 0 {
		goto bf
	}
	fR = ch
bg:
	ae = fR
	cm = ci
	ao = cO
	cn = ac
	co = J
f:
	mX = m.G1
	if mX == 0 {
		goto bh
	}
	aB = cm
	a6 = cn
	a7 = co
bi:
	mY = m.G1
	if mY == 0 {
		goto bj
	}
	V = ae
bk:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(e == 15) != 0 {
		goto bl
	}
	ap = ao
bm:
	m2 = m.G1
	if m2 == 0 {
		goto bn
	}
	f9 = V
	cR = ap
bo:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(e == 16) != 0 {
		goto bp
	}
bq:
	nP = m.G1
	if nP == 0 {
		goto br
	}
	gr = aB
bs:
	bc = gr
	cT = cR
g:
	nR = m.G1
	if nR == 0 {
		goto bt
	}
	cu = bc
	bl = cT
bu:
	nT = m.G1
	if nT != 0 {
		goto bv
	}
	gs = d + 12
	nU = m.G0
	F = nU - 32
	m.G0 = F
	m.StepsLeft = c - 1
	Fn508(m, cu, bl, gs, F+20, F+16)
	a = m.M
	c = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(gs)))
	if base.F64_ne(bl, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto bw
	}
	be = cv - 1
	if be < 0 {
		goto bx
	}
	nY = base.I32_div_u_s(be, int32(100))
	cw = nY
by:
	gt = be * 1461
	gu = 2
	if be < 0 {
		goto bz
	}
	gv = int32(uint32(gt) >> (uint(gu) % 32))
bA:
	gw = gv - cw + cw>>2 + 1721426
bB:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = cu - gw + 1
	m.G0 = F + 32
	nZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gx = nZ
bC:
	cx = gx
h:
	n0 = m.G1
	if n0 == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 40
	hD = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(y)))
	hF = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	hH = *(*int32)(unsafe.Add(a, uint32(y)+24))
	hI = *(*int32)(unsafe.Add(a, uint32(y)+28))
	hJ = *(*int32)(unsafe.Add(a, uint32(y)+32))
	oa = *(*float32)(unsafe.Add(a, uint32(y)+36))
	oc = *(*float64)(unsafe.Add(a, uint32(y)+16))
	hK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b = hE
	bm = hK
	cU = hF
	bn = hG
	aD = oc
	N = hH
	w = hI
	u = hJ
	af = oa
	goto B
a:
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = k
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 + 4
	n6 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(G))) = b
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = g
	*(*float64)(unsafe.Add(a, uint32(G)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = j
	*(*float32)(unsafe.Add(a, uint32(G)+36)) = l
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + 40
	m.StepsLeft = c
	return 0
C:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	e = hR
	goto D
E:
	hT = m.G0
	cV = hT - 16
	m.G0 = cV
	d = cV
	goto F
G:
	m.StepsLeft = c - 1
	hV = Fn503(m, b)
	a = m.M
	c = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		f = bm
		g = bn
		n = aD
		h = N
		i = w
		j = u
		l = af
		k = 0
		goto a
	}
	I = hV
	goto H
I:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aq = hY & 128
	goto J
K:
	cX = hZ
	goto L
M:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(e == 1) != 0 {
		goto bE
	}
	cy = aD
bF:
	h2 = m.G1
	if h2 == 0 {
		H = cy
		goto Q
	}
	cz = cy
	goto N
bE:
	m.StepsLeft = c - 1
	od = Fn507(m, b)
	a = m.M
	c = m.StepsLeft
	cY = 1
	h1 = m.G1
	if h1 == cY {
		f = aq
		g = I
		n = aD
		h = N
		i = w
		j = u
		l = af
		k = cY
		goto a
	}
	cy = od
	goto bF
O:
	m.StepsLeft = c - 1
	oe = Fn510(m, b)
	a = m.M
	c = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		f = aq
		g = I
		n = cz
		h = N
		i = w
		j = u
		l = af
		k = 2
		goto a
	}
	gA = oe
	goto P
R:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aE = base.B2i32(h6&128 == 0)
	goto S
T:
	cZ = h7
	goto U
V:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(e == 3) != 0 {
		goto bG
	}
bH:
	goto W
bG:
	m.StepsLeft = c - 1
	Fn513(m, b)
	a = m.M
	c = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		f = aE
		g = I
		n = H
		h = N
		i = w
		j = u
		l = af
		k = 3
		goto a
	}
	goto bH
X:
	gy = *(*float32)(unsafe.Add(a, uint32(b)+12))
	bo = base.F32_ne(gy, math.Float32frombits(uint32(0xff800000)))
	x = gy
	goto Y
Z:
	if bo == 0 {
		goto bI
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)))
	c1 = base.B2i32(base.F64_gt(base.F64_sub(base.F64_convert_i32_s(I), H), float64(366)) == 0)
	if base.F64_gt(base.F64_sub(base.F64_convert_i32_s(I), H), float64(366)) == 0 {
		bY = c0
		aU = I
		W = H
		aa = c1
		ab = w
		J = u
		goto aK
	}
	bp = c0
	c2 = c1
bJ:
	ar = bp
	aF = bp & 128
	as = c2
	goto aa
bI:
	ic = *(*int32)(unsafe.Add(a, uint32(b)))
	bp = ic
	c2 = N
	goto bJ
ab:
	if aF != 0 {
		bv = ar
		bw = aF
		cB = H
		goto ag
	}
	bq = ar & 4
	if bq != 0 {
		P = ar
		bA = bq
		ah = H
		bB = as
		X = w
		goto b
	}
	ie = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = ie
	br = bq
	goto ac
ad:
	m.StepsLeft = c - 1
	of = Fn507(m, b)
	a = m.M
	c = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		f = O
		g = br
		n = H
		h = as
		i = w
		j = u
		l = x
		k = 4
		goto a
	}
	ag = of
	goto ae
af:
	c3 = d + 12
	c4 = d + 8
	bs = d + 4
	bf = base.F64_convert_i32_s(O)
	if uint32(O-538000001) < 3392967295 {
		goto i
	}
	if base.B2i32(base.F64_le(ag, bf) == 0)&base.F64_ne(ag, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto i
	}
	c5 = O << 2
	bt = c5 - 6884477
	if bt < 0 {
		goto bK
	}
	c9 = 146097
	da = base.I32_div_u_s(bt, c9)
	db = bt - da*c9
	dc = da
bL:
	ht = base.I64_extend_i32_u(db|3) * 2939745
	bu = base.I32_wrap_i64(ht)
	ij = base.B2i32(3598247879 < uint32(bu))
	*(*int32)(unsafe.Add(a, uint32(c3))) = base.I32_wrap_i64(int64(uint64(ht)>>32)) + dc*100 + ij
	ik = base.I32_div_u_s(bu, int32(11758980))
	dd = ik*2141 + 197913
	de = int32(uint32(dd) >> 16)
	if 3598247879 < uint32(bu) {
		goto bM
	}
	df = de
bN:
	*(*int32)(unsafe.Add(a, uint32(c4))) = df
	il = base.I32_div_u_s(dd&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(bs))) = il + 1
bO:
	im = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = im
	in = *(*int32)(unsafe.Add(a, uint32(b)))
	dh = in | 4
	*(*int32)(unsafe.Add(a, uint32(b))) = dh
	io = *(*int32)(unsafe.Add(a, uint32(d)+8))
	di = io << 22
	ip = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = di | ip<<17
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dj
	P = dh
	bA = dj
	ah = ag
	bB = di
	X = bs
	goto b
i:
	if base.F64_gt(ag, bf) == 0 {
		goto bP
	}
	gC = bf
bQ:
	gD = base.F64_add(gC, float64(1524))
	gE = float64(365.25)
	gF = base.F64_floor(base.F64_div(base.F64_add(gD, float64(-122.1)), gE))
	gG = base.F64_sub(gD, base.F64_floor(base.F64_mul(gF, gE)))
	cA = base.F64_floor(base.F64_div(gG, float64(30.6001)))
	dg = base.F64_le(cA, float64(13))
	if dg != 0 {
		goto bR
	}
	gH = float64(-4715)
bS:
	*(*int32)(unsafe.Add(a, uint32(c3))) = base.I32_trunc_sat_f64_s(base.F64_add(gF, gH))
	if dg != 0 {
		goto bT
	}
	gI = float64(-13)
bU:
	*(*int32)(unsafe.Add(a, uint32(c4))) = base.I32_trunc_sat_f64_s(base.F64_add(cA, gI))
	*(*int32)(unsafe.Add(a, uint32(bs))) = base.I32_trunc_sat_f64_s(base.F64_sub(gG, base.F64_floor(base.F64_mul(cA, float64(30.6001)))))
	goto bO
bK:
	c6 = 6884476 - c5
	c7 = 146097
	c8 = base.I32_div_u_s(c6, c7)
	db = c8*c7 - c6 + 146096
	dc = c8 ^ -1
	goto bL
bM:
	df = de - 12
	goto bN
bP:
	gB = base.F64_floor(base.F64_div(base.F64_add(bf, float64(-1.86721625e+06)), float64(36524.25)))
	gC = base.F64_sub(base.F64_add(gB, base.F64_convert_i32_s(O+1)), base.F64_floor(base.F64_mul(gB, float64(0.25))))
	goto bQ
bR:
	gH = float64(-4716)
	goto bS
bT:
	gI = float64(-1)
	goto bU
ah:
	aG = 0
	ir = m.G1
	if ir == 2 {
		goto bV
	}
	o = b
	dk = aG
	dl = aG
	cC = float64(0)
bW:
	iz = m.G1
	if iz == 2 {
		goto bX
	}
	dm = aG
bY:
	iG = m.G1
	if iG == 0 {
		goto bZ
	}
	aI = dk
	dp = aG
	z = dl
b0:
	iI = m.G1
	if iI == 0 {
		goto b1
	}
	bz = aI
b2:
	iM = m.G1
	dy = 0
	if base.B2i32(iM == dy)|base.B2i32(dm == dy) != 0 {
		goto b3
	}
	gJ = cC
b4:
	iO = m.G1
	if iO == 0 {
		goto b5
	}
j:
	iU = m.G1
	if iU == 0 {
		goto b6
	}
k:
	i4 = m.G1
	if i4 == 1 {
		f = bv
		g = bw
		n = cB
		h = as
		i = w
		j = u
		l = x
		k = 5
		goto a
	}
	goto ai
bV:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 20
	iv = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = *(*int32)(unsafe.Add(a, uint32(aH)))
	ix = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	og = *(*float64)(unsafe.Add(a, uint32(aH)+12))
	iy = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	o = iw
	dk = iy
	dl = ix
	cC = og
	goto bW
b7:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = 0
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = o
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(aJ)+12)) = cC
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 20
	goto k
bX:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 4
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	dm = iF
	goto bY
bZ:
	iH = m.G0
	dn = iH - 16
	m.G0 = dn
	do = *(*int32)(unsafe.Add(a, uint32(o)))
	aI = do
	dp = do & 4
	z = dn
	goto b0
b1:
	if dp != 0 {
		goto j
	}
	if aI&2 != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aI | 2
	bx = *(*int32)(unsafe.Add(a, uint32(o)+20))
	dq = 63
	dr = *(*int32)(unsafe.Add(a, uint32(o)+28))
	at = bx&dq - dr + int32(uint32(bx)>>12)&31*3600 + int32(uint32(bx)>>6)&dq*60
	ds = 86400
	if 86399 < uint32(at) {
		goto b9
	}
	dt = at
ca:
	if at < 0 {
		goto cb
	}
	by = dt
cc:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = by
	du = by
	dv = dr
cd:
	iL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dw = du + dv
	if dw < 0 {
		goto ce
	}
	dx = base.B2i32(86399 < uint32(dw))
cf:
	bz = iL + dx
	goto b2
b8:
	iJ = *(*int32)(unsafe.Add(a, uint32(o)+28))
	iK = *(*int32)(unsafe.Add(a, uint32(o)+24))
	du = iK
	dv = iJ
	goto cd
b9:
	dt = at - ds
	goto ca
cb:
	by = at + ds
	goto cc
ce:
	dx = -1
	goto cf
b3:
	m.StepsLeft = c - 1
	oh = Fn510(m, o)
	a = m.M
	c = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		goto b7
	}
	gJ = oh
	goto b4
b5:
	dz = 4
	m.StepsLeft = c - 1
	Fn508(m, bz, gJ, z+12, z+8, z+dz)
	a = m.M
	c = m.StepsLeft
	iP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = iQ | dz
	iR = *(*int32)(unsafe.Add(a, uint32(o)+20))
	iS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = iR&131071 | iS<<22 | iT<<17
	goto j
b6:
	m.G0 = z + 16
	goto k
aj:
	i6 = *(*int32)(unsafe.Add(a, uint32(b)))
	dA = i6
	goto ak
al:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = i8
	aK = P & 128
	goto am
an:
	if aK != 0 {
		bH = P
		cE = ah
		bI = aK
		goto as
	}
	bC = P & 4
	if bC != 0 {
		Y = P
		aj = ah
		bM = bC
		bN = X
		bO = u
		goto c
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = ja
	bD = bC
	goto ao
ap:
	m.StepsLeft = c - 1
	oi = Fn507(m, b)
	a = m.M
	c = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		f = Q
		g = v
		n = ah
		h = bD
		i = X
		j = u
		l = x
		k = 6
		goto a
	}
	ai = oi
	goto aq
ar:
	dB = d + 12
	dC = d + 8
	bE = d + 4
	bg = base.F64_convert_i32_s(Q)
	if uint32(Q-538000001) < 3392967295 {
		goto l
	}
	if base.B2i32(base.F64_le(ai, bg) == 0)&base.F64_ne(ai, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto l
	}
	dD = Q << 2
	bF = dD - 6884477
	if bF < 0 {
		goto cg
	}
	dH = 146097
	dI = base.I32_div_u_s(bF, dH)
	dJ = bF - dI*dH
	dK = dI
ch:
	hu = base.I64_extend_i32_u(dJ|3) * 2939745
	bG = base.I32_wrap_i64(hu)
	je = base.B2i32(3598247879 < uint32(bG))
	*(*int32)(unsafe.Add(a, uint32(dB))) = base.I32_wrap_i64(int64(uint64(hu)>>32)) + dK*100 + je
	jf = base.I32_div_u_s(bG, int32(11758980))
	dL = jf*2141 + 197913
	dM = int32(uint32(dL) >> 16)
	if 3598247879 < uint32(bG) {
		goto ci
	}
	dN = dM
cj:
	*(*int32)(unsafe.Add(a, uint32(dC))) = dN
	jg = base.I32_div_u_s(dL&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(bE))) = jg + 1
ck:
	jh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(b)))
	dP = ji | 4
	*(*int32)(unsafe.Add(a, uint32(b))) = dP
	jj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dQ = jj << 22
	jk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dR = dQ | jk<<17
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dR
	Y = dP
	aj = ai
	bM = dR
	bN = dQ
	bO = bE
	goto c
l:
	if base.F64_gt(ai, bg) == 0 {
		goto cl
	}
	gL = bg
cm:
	gM = base.F64_add(gL, float64(1524))
	gN = float64(365.25)
	gO = base.F64_floor(base.F64_div(base.F64_add(gM, float64(-122.1)), gN))
	gP = base.F64_sub(gM, base.F64_floor(base.F64_mul(gO, gN)))
	cD = base.F64_floor(base.F64_div(gP, float64(30.6001)))
	dO = base.F64_le(cD, float64(13))
	if dO != 0 {
		goto cn
	}
	gQ = float64(-4715)
co:
	*(*int32)(unsafe.Add(a, uint32(dB))) = base.I32_trunc_sat_f64_s(base.F64_add(gO, gQ))
	if dO != 0 {
		goto cp
	}
	gR = float64(-13)
cq:
	*(*int32)(unsafe.Add(a, uint32(dC))) = base.I32_trunc_sat_f64_s(base.F64_add(cD, gR))
	*(*int32)(unsafe.Add(a, uint32(bE))) = base.I32_trunc_sat_f64_s(base.F64_sub(gP, base.F64_floor(base.F64_mul(cD, float64(30.6001)))))
	goto ck
cg:
	dE = 6884476 - dD
	dF = 146097
	dG = base.I32_div_u_s(dE, dF)
	dJ = dG*dF - dE + 146096
	dK = dG ^ -1
	goto ch
ci:
	dN = dM - 12
	goto cj
cl:
	gK = base.F64_floor(base.F64_div(base.F64_add(bg, float64(-1.86721625e+06)), float64(36524.25)))
	gL = base.F64_sub(base.F64_add(gK, base.F64_convert_i32_s(Q+1)), base.F64_floor(base.F64_mul(gK, float64(0.25))))
	goto cm
cn:
	gQ = float64(-4716)
	goto co
cp:
	gR = float64(-1)
	goto cq
at:
	aL = 0
	jm = m.G1
	if jm == 2 {
		goto cr
	}
	p = b
	dS = aL
	dT = aL
	cF = float64(0)
cs:
	ju = m.G1
	if ju == 2 {
		goto ct
	}
	dU = aL
cu:
	jB = m.G1
	if jB == 0 {
		goto cv
	}
	aN = dS
	dX = aL
	A = dT
cw:
	jD = m.G1
	if jD == 0 {
		goto cx
	}
	bL = aN
cy:
	jH = m.G1
	d6 = 0
	if base.B2i32(jH == d6)|base.B2i32(dU == d6) != 0 {
		goto cz
	}
	gS = cF
cA:
	jJ = m.G1
	if jJ == 0 {
		goto cB
	}
m:
	jP = m.G1
	if jP == 0 {
		goto cC
	}
n:
	jZ = m.G1
	if jZ == 1 {
		f = bH
		g = v
		n = cE
		h = bI
		i = X
		j = u
		l = x
		k = 7
		goto a
	}
	goto au
cr:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 20
	jq = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(jq)))
	jr = *(*int32)(unsafe.Add(a, uint32(aM)))
	js = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	oj = *(*float64)(unsafe.Add(a, uint32(aM)+12))
	jt = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	p = jr
	dS = jt
	dT = js
	cF = oj
	goto cs
cD:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = 0
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = p
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(aO)+12)) = cF
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 20
	goto n
ct:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	dU = jA
	goto cu
cv:
	jC = m.G0
	dV = jC - 16
	m.G0 = dV
	dW = *(*int32)(unsafe.Add(a, uint32(p)))
	aN = dW
	dX = dW & 4
	A = dV
	goto cw
cx:
	if dX != 0 {
		goto m
	}
	if aN&2 != 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aN | 2
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+20))
	dY = 63
	dZ = *(*int32)(unsafe.Add(a, uint32(p)+28))
	au = bJ&dY - dZ + int32(uint32(bJ)>>12)&31*3600 + int32(uint32(bJ)>>6)&dY*60
	d0 = 86400
	if 86399 < uint32(au) {
		goto cF
	}
	d1 = au
cG:
	if au < 0 {
		goto cH
	}
	bK = d1
cI:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = bK
	d2 = bK
	d3 = dZ
cJ:
	jG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d4 = d2 + d3
	if d4 < 0 {
		goto cK
	}
	d5 = base.B2i32(86399 < uint32(d4))
cL:
	bL = jG + d5
	goto cy
cE:
	jE = *(*int32)(unsafe.Add(a, uint32(p)+28))
	jF = *(*int32)(unsafe.Add(a, uint32(p)+24))
	d2 = jF
	d3 = jE
	goto cJ
cF:
	d1 = au - d0
	goto cG
cH:
	bK = au + d0
	goto cI
cK:
	d5 = -1
	goto cL
cz:
	m.StepsLeft = c - 1
	ok = Fn510(m, p)
	a = m.M
	c = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		goto cD
	}
	gS = ok
	goto cA
cB:
	d7 = 4
	m.StepsLeft = c - 1
	Fn508(m, bL, gS, A+12, A+8, A+d7)
	a = m.M
	c = m.StepsLeft
	jK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = jL | d7
	jM = *(*int32)(unsafe.Add(a, uint32(p)+20))
	jN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	jO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = jM&131071 | jN<<22 | jO<<17
	goto m
cC:
	m.G0 = A + 16
	goto n
av:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)))
	d8 = j1
	goto aw
ax:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	av = d9
	aw = int32(uint32(d9) >> 22)
	Z = Y & 128
	goto ay
az:
	if Z != 0 {
		bS = Y
		cH = aj
		goto aE
	}
	ea = Y & 4
	if ea != 0 {
		bW = ea
		cJ = aj
		aT = av
		bX = Z
		goto d
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = j4
	goto aA
aB:
	m.StepsLeft = c - 1
	ol = Fn507(m, b)
	a = m.M
	c = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		f = R
		g = v
		n = aj
		h = av
		i = aw
		j = Z
		l = x
		k = 8
		goto a
	}
	ak = ol
	goto aC
aD:
	eb = d + 12
	bP = d + 8
	ec = d + 4
	bh = base.F64_convert_i32_s(R)
	if uint32(R-538000001) < 3392967295 {
		goto o
	}
	if base.B2i32(base.F64_le(ak, bh) == 0)&base.F64_ne(ak, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto o
	}
	ed = R << 2
	bQ = ed - 6884477
	if bQ < 0 {
		goto cM
	}
	eh = 146097
	ei = base.I32_div_u_s(bQ, eh)
	ej = bQ - ei*eh
	ek = ei
cN:
	hv = base.I64_extend_i32_u(ej|3) * 2939745
	bR = base.I32_wrap_i64(hv)
	j8 = base.B2i32(3598247879 < uint32(bR))
	*(*int32)(unsafe.Add(a, uint32(eb))) = base.I32_wrap_i64(int64(uint64(hv)>>32)) + ek*100 + j8
	j9 = base.I32_div_u_s(bR, int32(11758980))
	el = j9*2141 + 197913
	em = int32(uint32(el) >> 16)
	if 3598247879 < uint32(bR) {
		goto cO
	}
	en = em
cP:
	*(*int32)(unsafe.Add(a, uint32(bP))) = en
	ka = base.I32_div_u_s(el&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ka + 1
cQ:
	kb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = kc | 4
	kd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ep = kd << 17
	ke = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eq = ep | ke<<22
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eq
	bW = ep
	cJ = ak
	aT = eq
	bX = bP
	goto d
o:
	if base.F64_gt(ak, bh) == 0 {
		goto cR
	}
	gU = bh
cS:
	gV = base.F64_add(gU, float64(1524))
	gW = float64(365.25)
	gX = base.F64_floor(base.F64_div(base.F64_add(gV, float64(-122.1)), gW))
	gY = base.F64_sub(gV, base.F64_floor(base.F64_mul(gX, gW)))
	cG = base.F64_floor(base.F64_div(gY, float64(30.6001)))
	eo = base.F64_le(cG, float64(13))
	if eo != 0 {
		goto cT
	}
	gZ = float64(-4715)
cU:
	*(*int32)(unsafe.Add(a, uint32(eb))) = base.I32_trunc_sat_f64_s(base.F64_add(gX, gZ))
	if eo != 0 {
		goto cV
	}
	g0 = float64(-13)
cW:
	*(*int32)(unsafe.Add(a, uint32(bP))) = base.I32_trunc_sat_f64_s(base.F64_add(cG, g0))
	*(*int32)(unsafe.Add(a, uint32(ec))) = base.I32_trunc_sat_f64_s(base.F64_sub(gY, base.F64_floor(base.F64_mul(cG, float64(30.6001)))))
	goto cQ
cM:
	ee = 6884476 - ed
	ef = 146097
	eg = base.I32_div_u_s(ee, ef)
	ej = eg*ef - ee + 146096
	ek = eg ^ -1
	goto cN
cO:
	en = em - 12
	goto cP
cR:
	gT = base.F64_floor(base.F64_div(base.F64_add(bh, float64(-1.86721625e+06)), float64(36524.25)))
	gU = base.F64_sub(base.F64_add(gT, base.F64_convert_i32_s(R+1)), base.F64_floor(base.F64_mul(gT, float64(0.25))))
	goto cS
cT:
	gZ = float64(-4716)
	goto cU
cV:
	g0 = float64(-1)
	goto cW
aF:
	aP = 0
	kg = m.G1
	if kg == 2 {
		goto cX
	}
	q = b
	er = aP
	es = aP
	cI = float64(0)
cY:
	ko = m.G1
	if ko == 2 {
		goto cZ
	}
	et = aP
c0:
	kv = m.G1
	if kv == 0 {
		goto c1
	}
	aR = er
	ew = aP
	B = es
c2:
	kx = m.G1
	if kx == 0 {
		goto c3
	}
	bV = aR
c4:
	kB = m.G1
	eF = 0
	if base.B2i32(kB == eF)|base.B2i32(et == eF) != 0 {
		goto c5
	}
	g1 = cI
c6:
	kD = m.G1
	if kD == 0 {
		goto c7
	}
p:
	kJ = m.G1
	if kJ == 0 {
		goto c8
	}
q:
	kT = m.G1
	if kT == 1 {
		f = bS
		g = v
		n = cH
		h = av
		i = aw
		j = Z
		l = x
		k = 9
		goto a
	}
	goto aG
cX:
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj - 20
	kk = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(kk)))
	kl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	km = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	om = *(*float64)(unsafe.Add(a, uint32(aQ)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	q = kl
	er = kn
	es = km
	cI = om
	goto cY
c9:
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = 0
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO + 4
	kP = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = q
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(aS)+12)) = cI
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 20
	goto q
cZ:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 4
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	et = ku
	goto c0
c1:
	kw = m.G0
	eu = kw - 16
	m.G0 = eu
	ev = *(*int32)(unsafe.Add(a, uint32(q)))
	aR = ev
	ew = ev & 4
	B = eu
	goto c2
c3:
	if ew != 0 {
		goto p
	}
	if aR&2 != 0 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aR | 2
	bT = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ex = 63
	ey = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ax = bT&ex - ey + int32(uint32(bT)>>12)&31*3600 + int32(uint32(bT)>>6)&ex*60
	ez = 86400
	if 86399 < uint32(ax) {
		goto db
	}
	eA = ax
dc:
	if ax < 0 {
		goto dd
	}
	bU = eA
de:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = bU
	eB = bU
	eC = ey
df:
	kA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eD = eB + eC
	if eD < 0 {
		goto dg
	}
	eE = base.B2i32(86399 < uint32(eD))
dh:
	bV = kA + eE
	goto c4
da:
	ky = *(*int32)(unsafe.Add(a, uint32(q)+28))
	kz = *(*int32)(unsafe.Add(a, uint32(q)+24))
	eB = kz
	eC = ky
	goto df
db:
	eA = ax - ez
	goto dc
dd:
	bU = ax + ez
	goto de
dg:
	eE = -1
	goto dh
c5:
	m.StepsLeft = c - 1
	on = Fn510(m, q)
	a = m.M
	c = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		goto c9
	}
	g1 = on
	goto c6
c7:
	eG = 4
	m.StepsLeft = c - 1
	Fn508(m, bV, g1, B+12, B+8, B+eG)
	a = m.M
	c = m.StepsLeft
	kE = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = kF | eG
	kG = *(*int32)(unsafe.Add(a, uint32(q)+20))
	kH = *(*int32)(unsafe.Add(a, uint32(B)+8))
	kI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = kG&131071 | kH<<22 | kI<<17
	goto p
c8:
	m.G0 = B + 16
	goto q
aH:
	kV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eH = kV
	goto aI
aJ:
	kX = base.I32_rem_s(v, int32(100))
	if v&3 == 0 {
		goto di
	}
dj:
	if v < 0 {
		goto dk
	}
	kZ = base.I32_rem_u_s(v, int32(400))
	eI = kZ
dl:
	eJ = base.B2i32(eI == 0)
dm:
	k0 = *(*int32)(unsafe.Add(a, uint32(eJ*52+aw&15<<2)+uint32(_consts[15])))
	cx = int32(uint32(aT)>>17)&31 + k0
	goto h
di:
	if kX != 0 {
		eJ = 1
		goto dm
	}
	goto dj
dk:
	kY = base.I32_rem_u_s(v^-1, int32(400))
	eI = 399 - kY
	goto dl
aL:
	aV = bY
	goto aM
aN:
	eK = k1
	goto aO
aP:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(e == 10) != 0 {
		goto dn
	}
do:
	k5 = m.G1
	if k5 != 0 {
		goto dp
	}
	ob = *(*float32)(unsafe.Add(a, uint32(b)+12))
	gz = ob
dq:
	K = gz
	goto aQ
dn:
	m.StepsLeft = c - 1
	Fn513(m, b)
	a = m.M
	c = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		f = aV
		g = aU
		n = W
		h = aa
		i = ab
		j = J
		l = x
		k = 10
		goto a
	}
	goto do
dp:
	gz = x
	goto dq
aR:
	bZ = aV
	goto aS
aT:
	if bZ != 0 {
		cu = aU
		bl = W
		goto bu
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = eL
	aW = eL & 128
	goto aU
aV:
	if aW != 0 {
		b5 = ay
		b6 = aW
		cL = W
		goto a0
	}
	b0 = ay & 4
	if b0 != 0 {
		T = ay
		ca = b0
		am = W
		cb = aa
		ac = ab
		goto e
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = k9
	b1 = b0
	goto aW
aX:
	m.StepsLeft = c - 1
	oo = Fn507(m, b)
	a = m.M
	c = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		f = S
		g = b1
		n = W
		h = aa
		i = ab
		j = J
		l = K
		k = 11
		goto a
	}
	al = oo
	goto aY
aZ:
	eM = d + 12
	eN = d + 8
	b2 = d + 4
	bi = base.F64_convert_i32_s(S)
	if uint32(S-538000001) < 3392967295 {
		goto r
	}
	if base.B2i32(base.F64_le(al, bi) == 0)&base.F64_ne(al, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto r
	}
	eO = S << 2
	b3 = eO - 6884477
	if b3 < 0 {
		goto dr
	}
	eS = 146097
	eT = base.I32_div_u_s(b3, eS)
	eU = b3 - eT*eS
	eV = eT
ds:
	hw = base.I64_extend_i32_u(eU|3) * 2939745
	b4 = base.I32_wrap_i64(hw)
	ld = base.B2i32(3598247879 < uint32(b4))
	*(*int32)(unsafe.Add(a, uint32(eM))) = base.I32_wrap_i64(int64(uint64(hw)>>32)) + eV*100 + ld
	le = base.I32_div_u_s(b4, int32(11758980))
	eW = le*2141 + 197913
	eX = int32(uint32(eW) >> 16)
	if 3598247879 < uint32(b4) {
		goto dt
	}
	eY = eX
du:
	*(*int32)(unsafe.Add(a, uint32(eN))) = eY
	lf = base.I32_div_u_s(eW&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(b2))) = lf + 1
dv:
	lg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(b)))
	e0 = lh | 4
	*(*int32)(unsafe.Add(a, uint32(b))) = e0
	li = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e1 = li << 22
	lj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e2 = e1 | lj<<17
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e2
	T = e0
	ca = e2
	am = al
	cb = e1
	ac = b2
	goto e
r:
	if base.F64_gt(al, bi) == 0 {
		goto dw
	}
	g3 = bi
dx:
	g4 = base.F64_add(g3, float64(1524))
	g5 = float64(365.25)
	g6 = base.F64_floor(base.F64_div(base.F64_add(g4, float64(-122.1)), g5))
	g7 = base.F64_sub(g4, base.F64_floor(base.F64_mul(g6, g5)))
	cK = base.F64_floor(base.F64_div(g7, float64(30.6001)))
	eZ = base.F64_le(cK, float64(13))
	if eZ != 0 {
		goto dy
	}
	g8 = float64(-4715)
dz:
	*(*int32)(unsafe.Add(a, uint32(eM))) = base.I32_trunc_sat_f64_s(base.F64_add(g6, g8))
	if eZ != 0 {
		goto dA
	}
	g9 = float64(-13)
dB:
	*(*int32)(unsafe.Add(a, uint32(eN))) = base.I32_trunc_sat_f64_s(base.F64_add(cK, g9))
	*(*int32)(unsafe.Add(a, uint32(b2))) = base.I32_trunc_sat_f64_s(base.F64_sub(g7, base.F64_floor(base.F64_mul(cK, float64(30.6001)))))
	goto dv
dr:
	eP = 6884476 - eO
	eQ = 146097
	eR = base.I32_div_u_s(eP, eQ)
	eU = eR*eQ - eP + 146096
	eV = eR ^ -1
	goto ds
dt:
	eY = eX - 12
	goto du
dw:
	g2 = base.F64_floor(base.F64_div(base.F64_add(bi, float64(-1.86721625e+06)), float64(36524.25)))
	g3 = base.F64_sub(base.F64_add(g2, base.F64_convert_i32_s(S+1)), base.F64_floor(base.F64_mul(g2, float64(0.25))))
	goto dx
dy:
	g8 = float64(-4716)
	goto dz
dA:
	g9 = float64(-1)
	goto dB
a1:
	aX = 0
	ll = m.G1
	if ll == 2 {
		goto dC
	}
	r = b
	e3 = aX
	e4 = aX
	cM = float64(0)
dD:
	lt = m.G1
	if lt == 2 {
		goto dE
	}
	e5 = aX
dF:
	lA = m.G1
	if lA == 0 {
		goto dG
	}
	aZ = e3
	e8 = aX
	C = e4
dH:
	lC = m.G1
	if lC == 0 {
		goto dI
	}
	b9 = aZ
dJ:
	lG = m.G1
	fh = 0
	if base.B2i32(lG == fh)|base.B2i32(e5 == fh) != 0 {
		goto dK
	}
	ha = cM
dL:
	lI = m.G1
	if lI == 0 {
		goto dM
	}
s:
	lO = m.G1
	if lO == 0 {
		goto dN
	}
t:
	lY = m.G1
	if lY == 1 {
		f = b5
		g = b6
		n = cL
		h = aa
		i = ab
		j = J
		l = K
		k = 12
		goto a
	}
	goto a2
dC:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 20
	lp = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(lp)))
	lq = *(*int32)(unsafe.Add(a, uint32(aY)))
	lr = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	op = *(*float64)(unsafe.Add(a, uint32(aY)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	r = lq
	e3 = ls
	e4 = lr
	cM = op
	goto dD
dO:
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = 0
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 4
	lU = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = r
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(a0)+12)) = cM
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 20
	goto t
dE:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 4
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	e5 = lz
	goto dF
dG:
	lB = m.G0
	e6 = lB - 16
	m.G0 = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(r)))
	aZ = e7
	e8 = e7 & 4
	C = e6
	goto dH
dI:
	if e8 != 0 {
		goto s
	}
	if aZ&2 != 0 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ | 2
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	e9 = 63
	fa = *(*int32)(unsafe.Add(a, uint32(r)+28))
	az = b7&e9 - fa + int32(uint32(b7)>>12)&31*3600 + int32(uint32(b7)>>6)&e9*60
	fb = 86400
	if 86399 < uint32(az) {
		goto dQ
	}
	fc = az
dR:
	if az < 0 {
		goto dS
	}
	b8 = fc
dT:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = b8
	fd = b8
	fe = fa
dU:
	lF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ff = fd + fe
	if ff < 0 {
		goto dV
	}
	fg = base.B2i32(86399 < uint32(ff))
dW:
	b9 = lF + fg
	goto dJ
dP:
	lD = *(*int32)(unsafe.Add(a, uint32(r)+28))
	lE = *(*int32)(unsafe.Add(a, uint32(r)+24))
	fd = lE
	fe = lD
	goto dU
dQ:
	fc = az - fb
	goto dR
dS:
	b8 = az + fb
	goto dT
dV:
	fg = -1
	goto dW
dK:
	m.StepsLeft = c - 1
	oq = Fn510(m, r)
	a = m.M
	c = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		goto dO
	}
	ha = oq
	goto dL
dM:
	fi = 4
	m.StepsLeft = c - 1
	Fn508(m, b9, ha, C+12, C+8, C+fi)
	a = m.M
	c = m.StepsLeft
	lJ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = lK | fi
	lL = *(*int32)(unsafe.Add(a, uint32(r)+20))
	lM = *(*int32)(unsafe.Add(a, uint32(C)+8))
	lN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = lL&131071 | lM<<22 | lN<<17
	goto s
dN:
	m.G0 = C + 16
	goto t
a3:
	l1 = *(*int32)(unsafe.Add(a, uint32(b)))
	fj = l1
	goto a4
a5:
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a1 = T & 128
	ad = l3
	goto a6
a7:
	if a1 != 0 {
		ch = T
		ci = a1
		cO = am
		goto bc
	}
	cc = T & 4
	if cc != 0 {
		ae = T
		cm = cc
		ao = am
		cn = ac
		co = J
		goto f
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = l5
	cd = cc
	goto a8
a9:
	m.StepsLeft = c - 1
	or = Fn507(m, b)
	a = m.M
	c = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		f = U
		g = cd
		n = am
		h = ad
		i = ac
		j = J
		l = K
		k = 13
		goto a
	}
	an = or
	goto ba
bb:
	fk = d + 12
	fl = d + 8
	ce = d + 4
	bj = base.F64_convert_i32_s(U)
	if uint32(U-538000001) < 3392967295 {
		goto u
	}
	if base.B2i32(base.F64_le(an, bj) == 0)&base.F64_ne(an, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto u
	}
	fm = U << 2
	cf = fm - 6884477
	if cf < 0 {
		goto dX
	}
	fq = 146097
	fr = base.I32_div_u_s(cf, fq)
	fs = cf - fr*fq
	ft = fr
dY:
	hx = base.I64_extend_i32_u(fs|3) * 2939745
	cg = base.I32_wrap_i64(hx)
	l9 = base.B2i32(3598247879 < uint32(cg))
	*(*int32)(unsafe.Add(a, uint32(fk))) = base.I32_wrap_i64(int64(uint64(hx)>>32)) + ft*100 + l9
	ma = base.I32_div_u_s(cg, int32(11758980))
	fu = ma*2141 + 197913
	fv = int32(uint32(fu) >> 16)
	if 3598247879 < uint32(cg) {
		goto dZ
	}
	fw = fv
d0:
	*(*int32)(unsafe.Add(a, uint32(fl))) = fw
	mb = base.I32_div_u_s(fu&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(ce))) = mb + 1
d1:
	mc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = mc
	md = *(*int32)(unsafe.Add(a, uint32(b)))
	fy = md | 4
	*(*int32)(unsafe.Add(a, uint32(b))) = fy
	me = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fz = me << 22
	mf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fA = fz | mf<<17
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fA
	ae = fy
	cm = fA
	ao = an
	cn = fz
	co = ce
	goto f
u:
	if base.F64_gt(an, bj) == 0 {
		goto d2
	}
	hc = bj
d3:
	hd = base.F64_add(hc, float64(1524))
	he = float64(365.25)
	hf = base.F64_floor(base.F64_div(base.F64_add(hd, float64(-122.1)), he))
	hg = base.F64_sub(hd, base.F64_floor(base.F64_mul(hf, he)))
	cN = base.F64_floor(base.F64_div(hg, float64(30.6001)))
	fx = base.F64_le(cN, float64(13))
	if fx != 0 {
		goto d4
	}
	hh = float64(-4715)
d5:
	*(*int32)(unsafe.Add(a, uint32(fk))) = base.I32_trunc_sat_f64_s(base.F64_add(hf, hh))
	if fx != 0 {
		goto d6
	}
	hi = float64(-13)
d7:
	*(*int32)(unsafe.Add(a, uint32(fl))) = base.I32_trunc_sat_f64_s(base.F64_add(cN, hi))
	*(*int32)(unsafe.Add(a, uint32(ce))) = base.I32_trunc_sat_f64_s(base.F64_sub(hg, base.F64_floor(base.F64_mul(cN, float64(30.6001)))))
	goto d1
dX:
	fn = 6884476 - fm
	fo = 146097
	fp = base.I32_div_u_s(fn, fo)
	fs = fp*fo - fn + 146096
	ft = fp ^ -1
	goto dY
dZ:
	fw = fv - 12
	goto d0
d2:
	hb = base.F64_floor(base.F64_div(base.F64_add(bj, float64(-1.86721625e+06)), float64(36524.25)))
	hc = base.F64_sub(base.F64_add(hb, base.F64_convert_i32_s(U+1)), base.F64_floor(base.F64_mul(hb, float64(0.25))))
	goto d3
d4:
	hh = float64(-4716)
	goto d5
d6:
	hi = float64(-1)
	goto d7
bd:
	a2 = 0
	mh = m.G1
	if mh == 2 {
		goto d8
	}
	s = b
	fB = a2
	fC = a2
	cP = float64(0)
d9:
	mp = m.G1
	if mp == 2 {
		goto ea
	}
	fD = a2
eb:
	mw = m.G1
	if mw == 0 {
		goto ec
	}
	a4 = fB
	fG = a2
	D = fC
ed:
	my = m.G1
	if my == 0 {
		goto ee
	}
	cl = a4
ef:
	mC = m.G1
	fP = 0
	if base.B2i32(mC == fP)|base.B2i32(fD == fP) != 0 {
		goto eg
	}
	hj = cP
eh:
	mE = m.G1
	if mE == 0 {
		goto ei
	}
v:
	mK = m.G1
	if mK == 0 {
		goto ej
	}
w:
	mU = m.G1
	if mU == 1 {
		f = ch
		g = ci
		n = cO
		h = ad
		i = ac
		j = J
		l = K
		k = 14
		goto a
	}
	goto be
d8:
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk - 20
	ml = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(ml)))
	mm = *(*int32)(unsafe.Add(a, uint32(a3)))
	mn = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	os = *(*float64)(unsafe.Add(a, uint32(a3)+12))
	mo = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	s = mm
	fB = mo
	fC = mn
	cP = os
	goto d9
ek:
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = 0
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP + 4
	mQ = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = s
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = D
	*(*float64)(unsafe.Add(a, uint32(a5)+12)) = cP
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT + 20
	goto w
ea:
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms - 4
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	fD = mv
	goto eb
ec:
	mx = m.G0
	fE = mx - 16
	m.G0 = fE
	fF = *(*int32)(unsafe.Add(a, uint32(s)))
	a4 = fF
	fG = fF & 4
	D = fE
	goto ed
ee:
	if fG != 0 {
		goto v
	}
	if a4&2 != 0 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a4 | 2
	cj = *(*int32)(unsafe.Add(a, uint32(s)+20))
	fH = 63
	fI = *(*int32)(unsafe.Add(a, uint32(s)+28))
	aA = cj&fH - fI + int32(uint32(cj)>>12)&31*3600 + int32(uint32(cj)>>6)&fH*60
	fJ = 86400
	if 86399 < uint32(aA) {
		goto em
	}
	fK = aA
en:
	if aA < 0 {
		goto eo
	}
	ck = fK
ep:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = ck
	fL = ck
	fM = fI
eq:
	mB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fN = fL + fM
	if fN < 0 {
		goto er
	}
	fO = base.B2i32(86399 < uint32(fN))
es:
	cl = mB + fO
	goto ef
el:
	mz = *(*int32)(unsafe.Add(a, uint32(s)+28))
	mA = *(*int32)(unsafe.Add(a, uint32(s)+24))
	fL = mA
	fM = mz
	goto eq
em:
	fK = aA - fJ
	goto en
eo:
	ck = aA + fJ
	goto ep
er:
	fO = -1
	goto es
eg:
	m.StepsLeft = c - 1
	ot = Fn510(m, s)
	a = m.M
	c = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		goto ek
	}
	hj = ot
	goto eh
ei:
	fQ = 4
	m.StepsLeft = c - 1
	Fn508(m, cl, hj, D+12, D+8, D+fQ)
	a = m.M
	c = m.StepsLeft
	mF = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = mG | fQ
	mH = *(*int32)(unsafe.Add(a, uint32(s)+20))
	mI = *(*int32)(unsafe.Add(a, uint32(D)+8))
	mJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = mH&131071 | mI<<22 | mJ<<17
	goto v
ej:
	m.G0 = D + 16
	goto w
bf:
	mW = *(*int32)(unsafe.Add(a, uint32(b)))
	fR = mW
	goto bg
bh:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = fS
	a6 = int32(uint32(fS)>>22) & 15
	a7 = ae & 128
	goto bi
bj:
	if a7 != 0 {
		f9 = ae
		cR = ao
		goto bo
	}
	if ae&4 != 0 {
		bc = aB
		cT = ao
		goto g
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = mZ
	goto bk
bl:
	m.StepsLeft = c - 1
	ou = Fn507(m, b)
	a = m.M
	c = m.StepsLeft
	m1 = m.G1
	if m1 == 1 {
		f = V
		g = aB
		n = ao
		h = ad
		i = a6
		j = a7
		l = K
		k = 15
		goto a
	}
	ap = ou
	goto bm
bn:
	fT = d + 12
	fU = d + 8
	fV = d + 4
	bk = base.F64_convert_i32_s(V)
	if uint32(V-538000001) < 3392967295 {
		goto x
	}
	if base.B2i32(base.F64_le(ap, bk) == 0)&base.F64_ne(ap, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto x
	}
	fW = V << 2
	cp = fW - 6884477
	if cp < 0 {
		goto et
	}
	f0 = 146097
	f1 = base.I32_div_u_s(cp, f0)
	f2 = cp - f1*f0
	f3 = f1
eu:
	hy = base.I64_extend_i32_u(f2|3) * 2939745
	cq = base.I32_wrap_i64(hy)
	m3 = base.B2i32(3598247879 < uint32(cq))
	*(*int32)(unsafe.Add(a, uint32(fT))) = base.I32_wrap_i64(int64(uint64(hy)>>32)) + f3*100 + m3
	m4 = base.I32_div_u_s(cq, int32(11758980))
	f4 = m4*2141 + 197913
	f5 = int32(uint32(f4) >> 16)
	if 3598247879 < uint32(cq) {
		goto ev
	}
	f6 = f5
ew:
	*(*int32)(unsafe.Add(a, uint32(fU))) = f6
	m5 = base.I32_div_u_s(f4&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(fV))) = m5 + 1
ex:
	m6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = m7 | 4
	m8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f8 = m8<<17 | m9<<22
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f8
	bc = f8
	cT = ap
	goto g
x:
	if base.F64_gt(ap, bk) == 0 {
		goto ey
	}
	hl = bk
ez:
	hm = base.F64_add(hl, float64(1524))
	hn = float64(365.25)
	ho = base.F64_floor(base.F64_div(base.F64_add(hm, float64(-122.1)), hn))
	hp = base.F64_sub(hm, base.F64_floor(base.F64_mul(ho, hn)))
	cQ = base.F64_floor(base.F64_div(hp, float64(30.6001)))
	f7 = base.F64_le(cQ, float64(13))
	if f7 != 0 {
		goto eA
	}
	hq = float64(-4715)
eB:
	*(*int32)(unsafe.Add(a, uint32(fT))) = base.I32_trunc_sat_f64_s(base.F64_add(ho, hq))
	if f7 != 0 {
		goto eC
	}
	hr = float64(-13)
eD:
	*(*int32)(unsafe.Add(a, uint32(fU))) = base.I32_trunc_sat_f64_s(base.F64_add(cQ, hr))
	*(*int32)(unsafe.Add(a, uint32(fV))) = base.I32_trunc_sat_f64_s(base.F64_sub(hp, base.F64_floor(base.F64_mul(cQ, float64(30.6001)))))
	goto ex
et:
	fX = 6884476 - fW
	fY = 146097
	fZ = base.I32_div_u_s(fX, fY)
	f2 = fZ*fY - fX + 146096
	f3 = fZ ^ -1
	goto eu
ev:
	f6 = f5 - 12
	goto ew
ey:
	hk = base.F64_floor(base.F64_div(base.F64_add(bk, float64(-1.86721625e+06)), float64(36524.25)))
	hl = base.F64_sub(base.F64_add(hk, base.F64_convert_i32_s(V+1)), base.F64_floor(base.F64_mul(hk, float64(0.25))))
	goto ez
eA:
	hq = float64(-4716)
	goto eB
eC:
	hr = float64(-1)
	goto eD
bp:
	a8 = 0
	nb = m.G1
	if nb == 2 {
		goto eE
	}
	t = b
	ga = a8
	gb = a8
	cS = float64(0)
eF:
	nj = m.G1
	if nj == 2 {
		goto eG
	}
	gc = a8
eH:
	nq = m.G1
	if nq == 0 {
		goto eI
	}
	ba = ga
	gf = a8
	E = gb
eJ:
	ns = m.G1
	if ns == 0 {
		goto eK
	}
	ct = ba
eL:
	nw = m.G1
	gp = 0
	if base.B2i32(nw == gp)|base.B2i32(gc == gp) != 0 {
		goto eM
	}
	hs = cS
eN:
	ny = m.G1
	if ny == 0 {
		goto eO
	}
y:
	nE = m.G1
	if nE == 0 {
		goto eP
	}
z:
	nO = m.G1
	if nO == 1 {
		f = f9
		g = aB
		n = cR
		h = ad
		i = a6
		j = a7
		l = K
		k = 16
		goto a
	}
	goto bq
eE:
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne - 20
	nf = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(nf)))
	ng = *(*int32)(unsafe.Add(a, uint32(a9)))
	nh = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	ov = *(*float64)(unsafe.Add(a, uint32(a9)+12))
	ni = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	t = ng
	ga = ni
	gb = nh
	cS = ov
	goto eF
eQ:
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = 0
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ + 4
	nK = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = t
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = E
	*(*float64)(unsafe.Add(a, uint32(bb)+12)) = cS
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN + 20
	goto z
eG:
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm - 4
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	gc = np
	goto eH
eI:
	nr = m.G0
	gd = nr - 16
	m.G0 = gd
	ge = *(*int32)(unsafe.Add(a, uint32(t)))
	ba = ge
	gf = ge & 4
	E = gd
	goto eJ
eK:
	if gf != 0 {
		goto y
	}
	if ba&2 != 0 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ba | 2
	cr = *(*int32)(unsafe.Add(a, uint32(t)+20))
	gg = 63
	gh = *(*int32)(unsafe.Add(a, uint32(t)+28))
	aC = cr&gg - gh + int32(uint32(cr)>>12)&31*3600 + int32(uint32(cr)>>6)&gg*60
	gi = 86400
	if 86399 < uint32(aC) {
		goto eS
	}
	gj = aC
eT:
	if aC < 0 {
		goto eU
	}
	cs = gj
eV:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = cs
	gk = cs
	gl = gh
eW:
	nv = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gm = gk + gl
	if gm < 0 {
		goto eX
	}
	gn = base.B2i32(86399 < uint32(gm))
eY:
	ct = nv + gn
	goto eL
eR:
	nt = *(*int32)(unsafe.Add(a, uint32(t)+28))
	nu = *(*int32)(unsafe.Add(a, uint32(t)+24))
	gk = nu
	gl = nt
	goto eW
eS:
	gj = aC - gi
	goto eT
eU:
	cs = aC + gi
	goto eV
eX:
	gn = -1
	goto eY
eM:
	m.StepsLeft = c - 1
	ow = Fn510(m, t)
	a = m.M
	c = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		goto eQ
	}
	hs = ow
	goto eN
eO:
	gq = 4
	m.StepsLeft = c - 1
	Fn508(m, ct, hs, E+12, E+8, E+gq)
	a = m.M
	c = m.StepsLeft
	nz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = nA | gq
	nB = *(*int32)(unsafe.Add(a, uint32(t)+20))
	nC = *(*int32)(unsafe.Add(a, uint32(E)+8))
	nD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = nB&131071 | nC<<22 | nD<<17
	goto y
eP:
	m.G0 = E + 16
	goto z
br:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gr = nQ
	goto bs
bt:
	nS = *(*int32)(unsafe.Add(a, uint32(base.B2i32(ad&3 == 0)*52+a6<<2)+uint32(_consts[15])))
	cx = nS + int32(uint32(bc)>>17)&31
	goto h
bv:
	gx = b
	goto bC
bw:
	bd = 1
eZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m.StepsLeft = c - 1
	nV = Fn532(m, cv, 1, bd, bl, F+28, F+24, F+12, F+8)
	a = m.M
	c = m.StepsLeft
	if nV == 0 {
		goto e0
	}
e1:
	nW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gw = nW
	goto bB
e0:
	if bd != 30 {
		bd = bd + 1
		goto eZ
	}
	goto e1
bx:
	nX = base.I32_div_u_s(0-cv, int32(100))
	cw = nX ^ -1
	goto by
bz:
	gv = gt >> (uint(gu) % 32)
	goto bA
bD:
	m.G0 = d + 16
	m.StepsLeft = c
	return cx
}
func Fn608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, b5, b6, b7, b8, b9, s, ca, cb, cc, cd, ce, cf, cg, ch, t int32
	var q, Z, D, n, aa, bk, aJ, ci, cj, ck, cl, cm, cn, co, d, cp int32
	var cq, bl, l, cr, bm, cs, ct, c, cu, cv, E, cw, bn, cx, cy, bo int32
	var cz, aK, cA, aL, cB, cC, ab, x, cD, cE, cF, aM, cG, aN, cH, o int32
	var cI, F, ac, cJ, bp, cK, cL, cM, cN, cO, ad, cP, cQ, cR, cS, ae int32
	var aO, aP, bq, cT, cU, cV, cW, cX, cY, cZ, br, c0, c1, aQ, c2, bs int32
	var c3, c4, bt, c5, c6, c7, c8, c9, da, db, af, dc, dd, de, bu, df int32
	var G, dg, dh, H, di, bv, dj, dk, dl, aR, dm, ag, dn, do, ah, dp int32
	var dq, dr, bw, aS, bx, I, ds, dt, J, du, by, dv, dw, dx, aT, dy int32
	var ai, dz, dA, aj, dB, aU, dC, dD, dE, dF, dG, ak, dH, dI, dJ, dK int32
	var aV, aW, bz, bA, dL, dM, dN, dO, dP, dQ, dR, bB, dS, dT, K, al int32
	var am, aX, dU, bC, dV, dW, bD, dX, dY, aY, bE, dZ, d0, d1, d2, d3 int32
	var d4, an, d5, d6, d7, bF, d8, k, d9, L, ea, eb, N, ec, bG, ed int32
	var ee, ef, aZ, eg, ao, eh, ei, ap, ej, ek, el, u, em, O, en, eo int32
	var P, ep, bH, eq, er, es, a0, et, a1, eu, ev, aq, y, ew, bI, ex int32
	var ey, a2, ez, ar, eA, bJ, eB, eC, as, eD, eE, eF, bK, a3, Q, eG int32
	var eH, R, eI, bL, eJ, eK, eL, a4, eM, at, eN, eO, au, eP, eQ, eR int32
	var p, eS, bM, eT, a5, S, eU, bN, eV, eW, eX, a6, eY, a7, eZ, e0 int32
	var av, z, e1, bO, e2, e3, a8, e4, aw, e5, bP, e6, e7, ax, e8, e9 int32
	var fa, bQ, ay, v, A, fb, fc, T, fd, bR, fe, ff, fg, a9, fh, az int32
	var fi, fj, aA, fk, ba, fl, fm, fn, fo, fp, aB, fq, fr, fs, ft, bb int32
	var bc, bS, bT, fu, fv, fw, fx, fy, fz, fA, bU, fB, fC, U, aC, aD int32
	var bd, fD, bV, fE, fF, bW, fG, fH, be, bX, fI, fJ, fK, fL, fM, fN int32
	var aE, fO, fP, fQ, bY, fR, r, fS, aF, fT, fU, V, fV, bZ, fW, fX int32
	var fY, bf, fZ, aG, f0, f1, aH, f2, f3, f4, B, f5, C, f6, b0, f7 int32
	var f8, W, f9, ga, X, gb, b1, gc, gd, ge, bg, gf, bh, gg, gh, Y int32
	var gi, b2, gj, gk, bi, gl, gm, gn, bj, gp, b3, b4, gq, e, f, g int32
	var h, i, j, gr, gs, gt, gu, gv, gw, w, gx, gy, gz int32
	_ = gm
	aI = 0
	b5 = m.G1
	if b5 == 2 {
		goto g
	}
	t = l0
	q = l1
	Z = l2
	D = l3
	n = l4
	aa = l5
	bk = aI
	aJ = aI
h:
	ci = m.G1
	if ci == 2 {
		goto i
	}
	d = aI
j:
	cp = m.G1
	if cp == 0 {
		goto k
	}
	l = bk
l:
	cr = m.G1
	bm = 0
	if base.B2i32(cr == bm)|base.B2i32(d == bm) != 0 {
		goto m
	}
	c = aJ
n:
	cu = m.G1
	if cu == 0 {
		goto o
	}
	E = Z
p:
	cw = m.G1
	if E != 0 {
		goto q
	}
	bn = 1
r:
	if bn != 0 {
		goto s
	}
	aL = E
t:
	cB = m.G1
	if cB == 0 {
		goto u
	}
	ab = aL
	x = D
v:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
	aM = ab
x:
	cG = m.G1
	if cG != 0 {
		goto y
	}
	aN = base.B2i32(aM != 2)
z:
	cH = m.G1
	if cH == 0 {
		goto A
	}
	o = aN
B:
	cI = m.G1
	if cI == 0 {
		goto C
	}
	F = t
	ac = q
D:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	G = x
F:
	dg = m.G1
	if dg == 0 {
		goto G
	}
	H = ac
H:
	di = m.G1
	if H != 0 {
		goto I
	}
	bv = 1
J:
	if bv != 0 {
		goto K
	}
	ag = H
L:
	dn = m.G1
	if dn == 0 {
		goto M
	}
	ah = F
N:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(d == 5) != 0 {
		goto O
	}
	bw = ah
P:
	aS = bw
	bx = ag
	I = G
Q:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	J = bx
S:
	du = m.G1
	if J != 0 {
		goto T
	}
	by = 1
U:
	if by != 0 {
		goto V
	}
	ai = J
W:
	dz = m.G1
	if dz == 0 {
		goto X
	}
	aj = aS
Y:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(d == 7) != 0 {
		goto Z
	}
	k = ai
aa:
	d9 = m.G1
	if d9 != 0 {
		goto ab
	}
	L = base.B2i32(k == 2)
ac:
	ea = m.G1
	if ea == 0 {
		goto ad
	}
	N = I
ae:
	ec = m.G1
	if N != 0 {
		goto af
	}
	bG = 1
ag:
	if bG != 0 {
		goto ah
	}
	ao = N
ai:
	eh = m.G1
	if eh == 0 {
		goto aj
	}
	ap = L
ak:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(d == 9) != 0 {
		goto al
	}
	u = ao
am:
	em = m.G1
	if em != 0 {
		goto an
	}
	O = base.B2i32(u == 2)
ao:
	en = m.G1
	if en == 0 {
		goto ap
	}
	P = o
aq:
	ep = m.G1
	if P != 0 {
		goto ar
	}
	bH = 1
as:
	if bH != 0 {
		goto at
	}
	a1 = P
au:
	eu = m.G1
	if eu == 0 {
		goto av
	}
	aq = O
	y = a1
aw:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(d == 11) != 0 {
		goto ax
	}
	a2 = aq
ay:
	ez = m.G1
	if ez == 0 {
		goto az
	}
	ar = a2
aA:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(d == 12) != 0 {
		goto aB
	}
	as = ar
aC:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(d == 13) != 0 {
		goto aD
	}
	bK = as
aE:
	a3 = bK
	Q = y
aF:
	eG = m.G1
	if eG == 0 {
		goto aG
	}
	R = u
aH:
	eI = m.G1
	if R != 0 {
		goto aI
	}
	bL = 1
aJ:
	if bL != 0 {
		goto aK
	}
	at = R
aL:
	eN = m.G1
	if eN == 0 {
		goto aM
	}
	au = a3
aN:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(d == 15) != 0 {
		goto aO
	}
	p = at
aP:
	eS = m.G1
	if eS == 0 {
		goto aQ
	}
	a5 = au
	S = Q
aR:
	eU = m.G1
	if S != 0 {
		goto aS
	}
	bN = 1
aT:
	if bN != 0 {
		goto aU
	}
	a7 = S
aV:
	eZ = m.G1
	if eZ == 0 {
		goto aW
	}
	av = a5
	z = a7
aX:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(d == 17) != 0 {
		goto aY
	}
	a8 = av
aZ:
	e4 = m.G1
	if e4 == 0 {
		goto a0
	}
	aw = a8
a1:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(d == 18) != 0 {
		goto a2
	}
	ax = aw
a3:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(d == 19) != 0 {
		goto a4
	}
	bQ = ax
a5:
	ay = bQ
	v = z
	A = p
b:
	fb = m.G1
	if fb == 0 {
		goto a6
	}
	T = k
a7:
	fd = m.G1
	if T != 0 {
		goto a8
	}
	bR = 1
a9:
	if bR != 0 {
		goto ba
	}
	az = T
bb:
	fi = m.G1
	if fi == 0 {
		goto bc
	}
	aA = ay
bd:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(d == 21) != 0 {
		goto be
	}
	r = az
bf:
	fS = m.G1
	if fS != 0 {
		goto bg
	}
	aF = base.B2i32(r == 2)
bh:
	fT = m.G1
	if fT == 0 {
		goto bi
	}
	V = A
bj:
	fV = m.G1
	if V != 0 {
		goto bk
	}
	bZ = 1
bl:
	if bZ != 0 {
		goto bm
	}
	aG = V
bn:
	f0 = m.G1
	if f0 == 0 {
		goto bo
	}
	aH = aF
bp:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(d == 23) != 0 {
		goto bq
	}
	B = aG
br:
	f5 = m.G1
	if f5 == 0 {
		goto bs
	}
	C = aH
bt:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(d == 24) != 0 {
		goto bu
	}
	W = v
bv:
	f9 = m.G1
	if f9 == 0 {
		goto bw
	}
	X = B
bx:
	gb = m.G1
	if X != 0 {
		goto by
	}
	b1 = 1
bz:
	if b1 != 0 {
		goto bA
	}
	bh = X
bB:
	gg = m.G1
	if gg == 0 {
		goto bC
	}
	Y = bh
bD:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(d == 26) != 0 {
		goto bE
	}
	bi = C
bF:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(d == 27) != 0 {
		goto bG
	}
bH:
	bj = Y
c:
	gp = m.G1
	if gp != 0 {
		goto bI
	}
	b3 = n
bJ:
	b4 = b3
bK:
	gq = m.G1
	if gq == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 32
	b9 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	cb = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(s)+28))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = ca
	q = ch
	Z = cb
	D = cc
	n = cd
	aa = ce
	bk = cf
	aJ = cg
	goto h
a:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = j
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = i
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 32
	m.StepsLeft = b
	return 0
i:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	d = co
	goto j
k:
	cq = m.G0
	bl = cq - 96
	m.G0 = bl
	l = bl
	goto l
m:
	m.StepsLeft = b - 1
	cs = Fn609(m, t, q, Z, D, n, aa)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		e = t
		f = q
		g = Z
		h = D
		i = aJ
		j = 0
		goto a
	}
	c = cs
	goto n
o:
	cv = *(*int32)(unsafe.Add(a, _consts[16]))
	E = cv
	goto p
q:
	bn = cw
	goto r
s:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 1) != 0 {
		goto bM
	}
	aK = E
bN:
	cA = m.G1
	if cA == 0 {
		goto bO
	}
bP:
	aL = aK
	goto t
bM:
	m.StepsLeft = b - 1
	cy = Fn9997(m, 25240410, 5)
	a = m.M
	b = m.StepsLeft
	bo = 1
	cz = m.G1
	if cz == bo {
		e = t
		f = q
		g = E
		h = D
		i = c
		j = bo
		goto a
	}
	aK = cy
	goto bN
bO:
	*(*int32)(unsafe.Add(a, _consts[16])) = aK
	goto bP
u:
	m.StepsLeft = b - 1
	cC = Fn10005(m, aL)
	a = m.M
	b = m.StepsLeft
	ab = cC
	x = 2
	goto v
w:
	m.StepsLeft = b - 1
	cE = Fn6021(m, n, ab)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		e = t
		f = q
		g = ab
		h = x
		i = c
		j = 2
		goto a
	}
	aM = cE
	goto x
y:
	aN = aM
	goto z
A:
	if aN != 0 {
		b4 = x
		goto bK
	}
	o = base.B2i32(uint32(q) <= uint32(c))
	goto B
C:
	if o != 0 {
		aS = t
		bx = q
		I = x
		goto Q
	}
	F = t + c
	ac = q - c
	goto D
E:
	bp = 0
	cK = m.G1
	if cK == 2 {
		goto bQ
	}
	ae = F
	aO = ac
	aP = aa
	bq = bp
bR:
	cT = m.G1
	if cT == 2 {
		goto bS
	}
	br = bp
bT:
	c0 = m.G1
	if c0 == 0 {
		goto bU
	}
	aQ = bq
bV:
	c2 = m.G1
	bs = 0
	if base.B2i32(c2 == bs)|base.B2i32(br == bs) != 0 {
		goto bW
	}
	bt = ae
bX:
	c5 = m.G1
	if c5 == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	df = m.G1
	if df == 1 {
		e = F
		f = ac
		g = o
		h = x
		i = c
		j = 3
		goto a
	}
	G = bu
	goto F
bQ:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(ad)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = cP
	aO = cQ
	aP = cR
	bq = cS
	goto bR
bZ:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aQ
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 16
	bu = 0
	goto d
bS:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	br = cZ
	goto bT
bU:
	c1 = *(*int32)(unsafe.Add(a, _consts[3]))
	aQ = c1
	goto bV
bW:
	m.StepsLeft = b - 1
	c3 = Fn9524(m, aQ, ae, aO, aP)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto bZ
	}
	bt = c3
	goto bX
bY:
	bu = bt
	goto d
G:
	dh = *(*int32)(unsafe.Add(a, _consts[17]))
	H = dh
	goto H
I:
	bv = di
	goto J
K:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(d == 4) != 0 {
		goto b0
	}
	aR = H
b1:
	dm = m.G1
	if dm == 0 {
		goto b2
	}
b3:
	ag = aR
	goto L
b0:
	m.StepsLeft = b - 1
	dk = Fn9997(m, 25215053, 8)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		e = F
		f = H
		g = o
		h = G
		i = c
		j = 4
		goto a
	}
	aR = dk
	goto b1
b2:
	*(*int32)(unsafe.Add(a, _consts[17])) = aR
	goto b3
M:
	m.StepsLeft = b - 1
	do = Fn10005(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = do
	goto N
O:
	m.StepsLeft = b - 1
	dq = Fn6037(m, n, ah, G)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		e = ah
		f = ag
		g = o
		h = G
		i = c
		j = 5
		goto a
	}
	bw = dq
	goto P
R:
	dt = *(*int32)(unsafe.Add(a, _consts[18]))
	J = dt
	goto S
T:
	by = du
	goto U
V:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(d == 6) != 0 {
		goto b4
	}
	aT = J
b5:
	dy = m.G1
	if dy == 0 {
		goto b6
	}
b7:
	ai = aT
	goto W
b4:
	m.StepsLeft = b - 1
	dw = Fn9997(m, 25182217, 5)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		e = aS
		f = J
		g = o
		h = I
		i = c
		j = 6
		goto a
	}
	aT = dw
	goto b5
b6:
	*(*int32)(unsafe.Add(a, _consts[18])) = aT
	goto b7
X:
	m.StepsLeft = b - 1
	dA = Fn10005(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = dA
	goto Y
Z:
	aU = 0
	dC = m.G1
	if dC == 2 {
		goto b8
	}
	aV = n
	aW = aj
	bz = aU
	bA = aU
b9:
	dL = m.G1
	if dL == 2 {
		goto ca
	}
	bB = aU
cb:
	dS = m.G1
	if dS == 0 {
		goto cc
	}
	al = aW
	am = bz
	aX = bA
cd:
	dU = m.G1
	bC = 0
	if base.B2i32(dU == bC)|base.B2i32(bB == bC) != 0 {
		goto ce
	}
	bD = al
cf:
	dX = m.G1
	if dX == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d8 = m.G1
	if d8 == 1 {
		e = aj
		f = ai
		g = o
		h = I
		i = c
		j = 7
		goto a
	}
	k = bF
	goto aa
b8:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 16
	dG = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(ak)))
	dI = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	aV = dH
	aW = dI
	bz = dJ
	bA = dK
	goto b9
ch:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aV
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aX
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
	bF = 0
	goto e
ca:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bB = dR
	goto cb
cc:
	dT = m.G0
	K = dT - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aW
	al = K + 12
	am = K
	aX = K + 8
	goto cd
ce:
	m.StepsLeft = b - 1
	dV = Fn6028(m, aV, al, aX)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto ch
	}
	bD = dV
	goto cf
cg:
	dY = *(*int32)(unsafe.Add(a, uint32(am)+8))
	m.G0 = am + 16
	if bD != 0 {
		goto ci
	}
	aY = 10
cj:
	if aY == 10 {
		goto ck
	}
	bE = aY
cl:
	bF = bE
	goto e
ci:
	aY = dY
	goto cj
ck:
	bE = 2
	goto cl
ab:
	L = aj
	goto ac
ad:
	if L != 0 {
		ay = L
		v = o
		A = I
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, _consts[19]))
	N = eb
	goto ae
af:
	bG = ec
	goto ag
ah:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(d == 8) != 0 {
		goto cm
	}
	aZ = N
cn:
	eg = m.G1
	if eg == 0 {
		goto co
	}
cp:
	ao = aZ
	goto ai
cm:
	m.StepsLeft = b - 1
	ee = Fn9997(m, 25221178, 6)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		e = L
		f = k
		g = o
		h = N
		i = c
		j = 8
		goto a
	}
	aZ = ee
	goto cn
co:
	*(*int32)(unsafe.Add(a, _consts[19])) = aZ
	goto cp
aj:
	m.StepsLeft = b - 1
	ei = Fn10005(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = ei
	goto ak
al:
	m.StepsLeft = b - 1
	ek = Fn6021(m, n, ap)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		e = ap
		f = k
		g = o
		h = ao
		i = c
		j = 9
		goto a
	}
	u = ek
	goto am
an:
	O = ap
	goto ao
ap:
	if O != 0 {
		a3 = O
		Q = o
		goto aF
	}
	eo = *(*int32)(unsafe.Add(a, _consts[20]))
	P = eo
	goto aq
ar:
	bH = ep
	goto as
at:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(d == 10) != 0 {
		goto cq
	}
	a0 = P
cr:
	et = m.G1
	if et == 0 {
		goto cs
	}
ct:
	a1 = a0
	goto au
cq:
	m.StepsLeft = b - 1
	er = Fn9997(m, 25221178, 6)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		e = O
		f = k
		g = P
		h = u
		i = c
		j = 10
		goto a
	}
	a0 = er
	goto cr
cs:
	*(*int32)(unsafe.Add(a, _consts[20])) = a0
	goto ct
av:
	m.StepsLeft = b - 1
	ev = Fn10005(m, a1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = 201
	aq = l + 80
	y = ev
	goto aw
ax:
	bI = 1
	m.StepsLeft = b - 1
	ex = Fn10885(m, k, 42, bI, aq)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == bI {
		e = aq
		f = k
		g = y
		h = u
		i = c
		j = 11
		goto a
	}
	a2 = ex
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = a2
	ar = l - -64
	goto aA
aB:
	bJ = 1
	m.StepsLeft = b - 1
	eB = Fn10885(m, u, 43, bJ, ar)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bJ {
		e = ar
		f = k
		g = y
		h = u
		i = c
		j = 12
		goto a
	}
	as = eB
	goto aC
aD:
	m.StepsLeft = b - 1
	eE = Fn6037(m, n, y, as)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		e = as
		f = k
		g = y
		h = u
		i = c
		j = 13
		goto a
	}
	bK = eE
	goto aE
aG:
	eH = *(*int32)(unsafe.Add(a, _consts[21]))
	R = eH
	goto aH
aI:
	bL = eI
	goto aJ
aK:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(d == 14) != 0 {
		goto cu
	}
	a4 = R
cv:
	eM = m.G1
	if eM == 0 {
		goto cw
	}
cx:
	at = a4
	goto aL
cu:
	m.StepsLeft = b - 1
	eK = Fn9997(m, 25221200, 4)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		e = a3
		f = k
		g = Q
		h = R
		i = c
		j = 14
		goto a
	}
	a4 = eK
	goto cv
cw:
	*(*int32)(unsafe.Add(a, _consts[21])) = a4
	goto cx
aM:
	m.StepsLeft = b - 1
	eO = Fn10005(m, at)
	a = m.M
	b = m.StepsLeft
	au = eO
	goto aN
aO:
	m.StepsLeft = b - 1
	eQ = Fn6021(m, n, au)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		e = au
		f = k
		g = Q
		h = at
		i = c
		j = 15
		goto a
	}
	p = eQ
	goto aP
aQ:
	bM = base.B2i32(p == 2)
	if p == 2 {
		ay = bM
		v = Q
		A = p
		goto b
	}
	eT = *(*int32)(unsafe.Add(a, _consts[22]))
	a5 = bM
	S = eT
	goto aR
aS:
	bN = eU
	goto aT
aU:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(d == 16) != 0 {
		goto cy
	}
	a6 = S
cz:
	eY = m.G1
	if eY == 0 {
		goto cA
	}
cB:
	a7 = a6
	goto aV
cy:
	m.StepsLeft = b - 1
	eW = Fn9997(m, 25221200, 4)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		e = a5
		f = k
		g = S
		h = p
		i = c
		j = 16
		goto a
	}
	a6 = eW
	goto cz
cA:
	*(*int32)(unsafe.Add(a, _consts[22])) = a6
	goto cB
aW:
	m.StepsLeft = b - 1
	e0 = Fn10005(m, a7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = 201
	av = l + 48
	z = e0
	goto aX
aY:
	bO = 1
	m.StepsLeft = b - 1
	e2 = Fn10885(m, k, 42, bO, av)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == bO {
		e = av
		f = k
		g = z
		h = p
		i = c
		j = 17
		goto a
	}
	a8 = e2
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = a8
	aw = l + 32
	goto a1
a2:
	bP = 1
	m.StepsLeft = b - 1
	e6 = Fn10885(m, p, 43, bP, aw)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == bP {
		e = aw
		f = k
		g = z
		h = p
		i = c
		j = 18
		goto a
	}
	ax = e6
	goto a3
a4:
	m.StepsLeft = b - 1
	e9 = Fn6037(m, n, z, ax)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		e = ax
		f = k
		g = z
		h = p
		i = c
		j = 19
		goto a
	}
	bQ = e9
	goto a5
a6:
	fc = *(*int32)(unsafe.Add(a, _consts[23]))
	T = fc
	goto a7
a8:
	bR = fd
	goto a9
ba:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(d == 20) != 0 {
		goto cC
	}
	a9 = T
cD:
	fh = m.G1
	if fh == 0 {
		goto cE
	}
cF:
	az = a9
	goto bb
cC:
	m.StepsLeft = b - 1
	ff = Fn9997(m, 25285336, 6)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		e = ay
		f = T
		g = v
		h = A
		i = c
		j = 20
		goto a
	}
	a9 = ff
	goto cD
cE:
	*(*int32)(unsafe.Add(a, _consts[23])) = a9
	goto cF
bc:
	m.StepsLeft = b - 1
	fj = Fn10005(m, az)
	a = m.M
	b = m.StepsLeft
	aA = fj
	goto bd
be:
	ba = 0
	fl = m.G1
	if fl == 2 {
		goto cG
	}
	bb = n
	bc = aA
	bS = ba
	bT = ba
cH:
	fu = m.G1
	if fu == 2 {
		goto cI
	}
	bU = ba
cJ:
	fB = m.G1
	if fB == 0 {
		goto cK
	}
	aC = bc
	aD = bS
	bd = bT
cL:
	fD = m.G1
	bV = 0
	if base.B2i32(fD == bV)|base.B2i32(bU == bV) != 0 {
		goto cM
	}
	bW = aC
cN:
	fG = m.G1
	if fG == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fR = m.G1
	if fR == 1 {
		e = aA
		f = az
		g = v
		h = A
		i = c
		j = 21
		goto a
	}
	r = bY
	goto bf
cG:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 16
	fp = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(aB)))
	fr = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	bb = fq
	bc = fr
	bS = fs
	bT = ft
	goto cH
cP:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = 0
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bb
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bd
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 16
	bY = 0
	goto f
cI:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	bU = fA
	goto cJ
cK:
	fC = m.G0
	U = fC - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bc
	aC = U + 12
	aD = U
	bd = U + 8
	goto cL
cM:
	m.StepsLeft = b - 1
	fE = Fn6028(m, bb, aC, bd)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		goto cP
	}
	bW = fE
	goto cN
cO:
	fH = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	m.G0 = aD + 16
	if bW != 0 {
		goto cQ
	}
	be = 10
cR:
	if be == 10 {
		goto cS
	}
	bX = be
cT:
	bY = bX
	goto f
cQ:
	be = fH
	goto cR
cS:
	bX = 2
	goto cT
bg:
	aF = aA
	goto bh
bi:
	if aF != 0 {
		bj = A
		goto c
	}
	fU = *(*int32)(unsafe.Add(a, _consts[24]))
	V = fU
	goto bj
bk:
	bZ = fV
	goto bl
bm:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(d == 22) != 0 {
		goto cU
	}
	bf = V
cV:
	fZ = m.G1
	if fZ == 0 {
		goto cW
	}
cX:
	aG = bf
	goto bn
cU:
	m.StepsLeft = b - 1
	fX = Fn9997(m, 25209486, 4)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		e = aF
		f = r
		g = v
		h = V
		i = c
		j = 22
		goto a
	}
	bf = fX
	goto cV
cW:
	*(*int32)(unsafe.Add(a, _consts[24])) = bf
	goto cX
bo:
	m.StepsLeft = b - 1
	f1 = Fn10005(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = f1
	goto bp
bq:
	m.StepsLeft = b - 1
	f3 = Fn6021(m, n, aH)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		e = aH
		f = r
		g = v
		h = aG
		i = c
		j = 23
		goto a
	}
	B = f3
	goto br
bs:
	if B == 2 {
		bj = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 25
	C = l + 16
	goto bt
bu:
	b0 = 1
	m.StepsLeft = b - 1
	f7 = Fn10885(m, B, 37, b0, C)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == b0 {
		e = C
		f = r
		g = v
		h = B
		i = c
		j = 24
		goto a
	}
	W = f7
	goto bv
bw:
	ga = *(*int32)(unsafe.Add(a, _consts[25]))
	X = ga
	goto bx
by:
	b1 = gb
	goto bz
bA:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(d == 25) != 0 {
		goto cY
	}
	bg = X
cZ:
	gf = m.G1
	if gf == 0 {
		goto c0
	}
c1:
	bh = bg
	goto bB
cY:
	m.StepsLeft = b - 1
	gd = Fn9997(m, 25209486, 4)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		e = C
		f = r
		g = W
		h = X
		i = c
		j = 25
		goto a
	}
	bg = gd
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, _consts[25])) = bg
	goto c1
bC:
	m.StepsLeft = b - 1
	gh = Fn10005(m, bh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	Y = gh
	goto bD
bE:
	b2 = 1
	m.StepsLeft = b - 1
	gj = Fn10885(m, W, 43, b2, l)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == b2 {
		e = C
		f = r
		g = W
		h = Y
		i = c
		j = 26
		goto a
	}
	bi = gj
	goto bF
bG:
	m.StepsLeft = b - 1
	gm = Fn6037(m, n, Y, bi)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		e = bi
		f = r
		g = W
		h = Y
		i = c
		j = 27
		goto a
	}
	goto bH
bI:
	b3 = bj
	goto bJ
bL:
	m.G0 = l + 96
	m.StepsLeft = b
	return b4
}
func Fn998(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var an, ao, ap, aq, ar, as, at, au, aY, c, F, av, aw, d, ax, ay int32
	var e, az, f, aA, aB, g, h, aC, i, j, aD, k, l, aE, n, o int32
	var aF, G, H, aG, aH, p, b, aZ, q, a0, I, aI, r, aJ, s, aK int32
	var t, aL, u, v, w, x, y, z, A, B, C, D, E, aM, aN, a1 int32
	var aO, J, aP, K, aQ, L, aR, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aS, aa, aT, ab, aU, ac, aV, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, aW, aX int32
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aw = 7
	d = base.I32_rotl(aq+(aY+(c&(F^av)^av))-680876936, aw) + c
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = 12
	e = base.I32_rotl(at+av+((c^F)&d^F)-389564586, ay) + d
	az = 17
	f = base.I32_rotl(F+ax+(e&(d^c)^c)+606105819, az) + e
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = 22
	g = base.I32_rotl(c+aA+((d^e)&f^d)-1044525330, aB) + f
	h = base.I32_rotl(an+d+((f^e)&g^e)-176418897, aw) + g
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	i = base.I32_rotl(e+au+((g^f)&h^f)+1200080426, ay) + h
	j = base.I32_rotl(aC+f+(i&(g^h)^g)-1473231341, az) + i
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	k = base.I32_rotl(aD+g+((i^h)&j^h)-45705983, aB) + j
	l = base.I32_rotl(ao+h+((j^i)&k^i)+1770035416, aw) + k
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	n = base.I32_rotl(i+ar+((k^j)&l^j)-1958414417, ay) + l
	o = base.I32_rotl(aE+j+(n&(k^l)^k)-42063, az) + n
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	G = base.I32_rotl(aF+k+((n^l)&o^l)-1990404162, aB) + o
	H = base.I32_rotl(ap+l+((o^n)&G^n)+1804603682, aw) + G
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	p = base.I32_rotl(n+as+((G^o)&H^o)-40341101, ay) + H
	b = -1
	aZ = p ^ b
	q = base.I32_rotl(aH+o+(p&H|G&aZ)-1502002290, az) + p
	a0 = q ^ b
	I = base.I32_rotl(aG+G+(q&p|H&a0)+1236535329, aB) + q
	aI = 5
	r = base.I32_rotl(at+H+(I&p|q&aZ)-165796510, aI) + I
	aJ = 9
	s = base.I32_rotl(p+aC+(q&r|I&a0)-1069501632, aJ) + r
	aK = 14
	t = base.I32_rotl(q+aF+((s^r)&I^r)+643717713, aK) + s
	aL = 20
	u = base.I32_rotl(I+aq+((t^s)&r^s)-373897302, aL) + t
	v = base.I32_rotl(au+r+((u^t)&s^t)-701558691, aI) + u
	w = base.I32_rotl(s+aE+((u^v)&t^u)+38016083, aJ) + v
	x = base.I32_rotl(t+aG+((w^v)&u^v)-660478335, aK) + w
	y = base.I32_rotl(u+an+((x^w)&v^w)-405537848, aL) + x
	z = base.I32_rotl(ar+v+((y^x)&w^x)+568446438, aI) + y
	A = base.I32_rotl(w+aH+((y^z)&x^y)-1019803690, aJ) + z
	B = base.I32_rotl(x+aA+((A^z)&y^z)-187363961, aK) + A
	C = base.I32_rotl(y+ao+((B^A)&z^A)+1163531501, aL) + B
	D = base.I32_rotl(as+z+((C^B)&A^B)-1444681467, aI) + C
	E = base.I32_rotl(A+ax+((C^D)&B^C)-51403784, aJ) + D
	aM = base.I32_rotl(B+aD+((E^D)&C^D)+1735328473, aK) + E
	aN = base.I32_rotl(C+ap+((aM^E)&D^E)-1926607734, aL) + aM
	a1 = aN ^ aM
	aO = 4
	J = base.I32_rotl(au+D+(a1^E)-378558, aO) + aN
	aP = 11
	K = base.I32_rotl(E+ao+(J^a1)-2022574463, aP) + J
	aQ = 16
	L = base.I32_rotl(aM+aF+(K^(J^aN))+1839030562, aQ) + K
	aR = 23
	N = base.I32_rotl(aN+aH+(K^J^L)-35309556, aR) + L
	O = base.I32_rotl(at+J+(L^K^N)-1530992060, aO) + N
	P = base.I32_rotl(K+an+(N^L^O)+1272893353, aP) + O
	Q = base.I32_rotl(L+aD+(P^(N^O))-155497632, aQ) + P
	R = base.I32_rotl(N+aE+(P^O^Q)-1094730640, aR) + Q
	S = base.I32_rotl(as+O+(Q^P^R)+681279174, aO) + R
	T = base.I32_rotl(P+aq+(R^Q^S)-358537222, aP) + S
	U = base.I32_rotl(Q+aA+(T^(R^S))-722521979, aQ) + T
	V = base.I32_rotl(R+aC+(T^S^U)+76029189, aR) + U
	W = base.I32_rotl(ar+S+(U^T^V)-640364487, aO) + V
	X = base.I32_rotl(T+ap+(V^U^W)-421815835, aP) + W
	Y = base.I32_rotl(U+aG+(V^W^X)+530742520, aQ) + X
	Z = base.I32_rotl(V+ax+(X^W^Y)-995338651, aR) + Y
	aS = 6
	aa = base.I32_rotl(aq+W+(Z|(X^b)^Y)-198630844, aS) + Z
	aT = 10
	ab = base.I32_rotl(X+aD+(aa|(Y^b)^Z)+1126891415, aT) + aa
	aU = 15
	ac = base.I32_rotl(Y+aH+(ab|(Z^b)^aa)-1416354905, aU) + ab
	aV = 21
	ad = base.I32_rotl(Z+au+(ac|(aa^b)^ab)-57434055, aV) + ac
	ae = base.I32_rotl(ap+aa+(ad|(ab^b)^ac)+1700485571, aS) + ad
	af = base.I32_rotl(ab+aA+(ae|(ac^b)^ad)-1894986606, aT) + ae
	ag = base.I32_rotl(ac+aE+(af|(ad^b)^ae)-1051523, aU) + af
	ah = base.I32_rotl(ad+at+(ag|(ae^b)^af)-2054922799, aV) + ag
	ai = base.I32_rotl(ao+ae+(ah|(af^b)^ag)+1873313359, aS) + ah
	aj = base.I32_rotl(af+aG+(ai|(ag^b)^ah)-30611744, aT) + ai
	ak = base.I32_rotl(ag+aC+(aj|(ah^b)^ai)-1560198380, aU) + aj
	al = base.I32_rotl(ah+as+(ak|(ai^b)^aj)+1309151649, aV) + ak
	am = base.I32_rotl(an+ai+(al|(aj^b)^ak)-145523070, aS) + al
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am + aY
	aW = base.I32_rotl(aj+aF+(am|(ak^b)^al)-1120210379, aT) + am
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = av + aW
	aX = base.I32_rotl(ak+ax+(aW|(al^b)^am)+718787259, aU) + aW
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F + aX
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aX + c + base.I32_rotl(al+ar+(aX|(am^b)^aW)-343485551, aV)
	return
}
func Fn1216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ek, el, em, en, eo, E, ep, eq, er, es, et, eu, ev, c, d int32
	var f, g, cp, cq, cr, ew, ex, ey, ez, eA, eB, eC, j, eD, eE, cs int32
	var aq, w, y, eF, eG, ct, eH, cu, v, cv, B, eI, eJ, cw, cx, ar int32
	var eK, cy, eL, eM, as, eN, cz, O, cA, P, at, au, eO, cB, bg, eP int32
	var eQ, eR, eS, eT, Q, eU, eV, eW, eX, eY, av, aw, R, cC, bh, eZ int32
	var e0, e1, e2, e3, e4, e5, ax, e6, e7, bi, S, e8, cD, e9, fa, ay int32
	var fb, fc, fd, T, az, fe, cE, ff, fg, cF, fh, bj, fi, bk, fj, fk int32
	var cG, fl, fm, fn, bl, bm, bn, bo, fo, fp, fq, fr, fs, ft, U, fu int32
	var fv, fw, fx, fy, e, H, z, fz, aA, fA, fB, fC, fD, fE, bp, fF int32
	var fG, fH, bq, V, cH, fI, fJ, fK, fL, fM, fN, fO, cI, fP, fQ, cJ int32
	var cK, cL, cM, br, W, cN, cO, fR, fS, cP, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, bs, f1, f2, f3, cQ, cR, f4, aB, f5, cS, bt, cT, f6, bu int32
	var cU, f7, cV, bv, cW, f8, bw, cX, f9, cY, bx, aC, ga, cZ, by, gb int32
	var aD, X, c0, gc, bz, c1, gd, c2, c3, ge, bA, c4, gf, c5, bB, gg int32
	var c6, c7, gh, gi, bC, aE, bD, bE, gj, c8, c9, bF, bG, bH, aF, da int32
	var gk, db, gl, gm, Y, Z, dc, gn, bI, dd, gp, de, df, dg, gq, bJ int32
	var dh, gr, di, bK, I, bL, gs, gt, bM, gu, gv, aG, gw, gx, gy, k int32
	var gz, dj, gA, gB, A, bN, aa, gC, bO, bP, gD, dk, dl, bQ, bR, bS int32
	var aH, dm, gE, dn, gF, gG, ab, ac, do, gH, bT, dp, gI, dq, dr, ds int32
	var gJ, bU, dt, gK, du, bV, J, bW, gL, gM, ad, bX, aI, gN, gO, aJ int32
	var gP, gQ, gR, l, gS, dv, gT, gU, aK, dw, dx, gV, aL, gW, ae, aM int32
	var aN, gX, aO, gY, bY, af, gZ, bZ, dy, g0, g1, b0, dz, g2, g3, b1 int32
	var dA, g4, g5, dB, aP, g6, b2, b3, aQ, g7, b4, g8, g9, ha, hb, hc int32
	var ag, hd, he, hf, hg, hh, aR, aS, ah, dC, b5, hi, hj, hk, hl, hm int32
	var hn, ho, aT, hp, hq, b6, ai, hr, dD, hs, ht, aU, hu, hv, hw, aj int32
	var aV, hx, dE, hy, hz, dF, hA, b7, hB, b8, hC, hD, dG, hE, hF, hG int32
	var b9, ca, cb, cc, hH, hI, hJ, hK, hL, hM, ak, hN, hO, hP, hQ, hR int32
	var aW, dH, cd, hS, hT, aX, hU, hV, hW, n, hX, dI, hY, hZ, aY, dJ int32
	var ce, h0, h1, aZ, h2, h3, h4, o, h5, dK, h6, h7, a0, dL, a1, h8 int32
	var h9, a2, ia, ib, ic, i, id, dM, ie, ig, a3, dN, cf, ih, ii, a4 int32
	var ij, ik, il, p, im, dO, in, io, dP, dQ, dR, ip, dS, C, h, D int32
	var iq, ir, is, a5, it, a6, iu, dT, a7, iv, cg, K, dU, dV, dW, dX int32
	var ch, dY, dZ, d0, ci, d1, d2, iw, al, d3, ix, a8, a9, am, iy, d4 int32
	var iz, iA, iB, iC, iD, ba, iE, iF, iG, iH, bb, cj, ck, d5, iI, iJ int32
	var iK, iL, iM, iN, iO, d6, iP, iQ, cl, iR, d7, iS, iT, d8, iU, iV int32
	var iW, iX, iY, iZ, i0, bc, i1, i2, i3, d9, i4, cm, i5, i6, i7, bd int32
	var be, bf, i8, i9, ja, cn, jb, jc, ea, eb, an, ao, L, ap, jd, je int32
	var co, jf, jg, jh, x, ji, ec, jj, jk, F, jl, q, r, s, t, u int32
	var jm, jn, jo, jp, jq, jr, G, js, jt, ju int32
	var ed, jv, jw, ee, jx, jy, ef, jz, jA, eg, jB, jC, eh, jD, jE, ei int64
	var jF, jG, ej, jH, jI int64
	_, _ = fl, hE
	N = 0
	ek = m.G1
	if ek == 2 {
		goto I
	}
	c = l0
	d = l1
	f = l2
	g = l3
	cp = N
	cq = N
	cr = N
J:
	ew = m.G1
	if ew == 2 {
		goto K
	}
	j = N
L:
	eD = m.G1
	if eD == 0 {
		goto M
	}
	aq = cp
	w = cq
	y = cr
N:
	eF = m.G1
	if eF == 0 {
		goto O
	}
	v = aq
	cv = N
	B = w
P:
	eI = m.G1
	if eI == 0 {
		goto Q
	}
	cx = cv
	ar = B
R:
	eK = m.G1
	if eK == 0 {
		goto S
	}
	as = ar
T:
	eN = m.G1
	if eN == 0 {
		goto U
	}
	P = d
	at = v
	au = as
V:
	eO = m.G1
	cB = 0
	if base.B2i32(eO == cB)|base.B2i32(j == cB) != 0 {
		goto W
	}
X:
	fy = m.G1
	if fy == 0 {
		an = P
		ao = f
		L = at
		ap = au
		goto d
	}
	e = P
	H = at
	z = au
e:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(j == 1) != 0 {
		goto Y
	}
	aB = H
Z:
	f5 = m.G1
	if f5 == 0 {
		goto aa
	}
	aC = aB
ab:
	ga = m.G1
	if ga == 0 {
		goto ac
	}
	bL = aC
ad:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(j == 2) != 0 {
		goto ae
	}
af:
	bM = bL
q:
	gu = m.G1
	if gu == 0 {
		goto ag
	}
	aG = bM
ah:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(j == 3) != 0 {
		goto ai
	}
	k = aG
aj:
	gz = m.G1
	if gz == 0 {
		goto ak
	}
	A = e
	bN = k
	aa = z
r:
	gC = m.G1
	if gC == 0 {
		goto al
	}
	bW = bN
am:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(j == 4) != 0 {
		goto an
	}
ao:
	ad = A
	bX = bW
	aI = aa
s:
	gN = m.G1
	if gN == 0 {
		goto ap
	}
	aJ = bX
aq:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(j == 5) != 0 {
		goto ar
	}
	l = aJ
as:
	gS = m.G1
	if gS == 0 {
		goto at
	}
	aK = ad
	dw = l
	dx = aI
au:
	gV = m.G1
	if gV == 0 {
		goto av
	}
	ae = aK
	aM = dw
	aN = dx
aw:
	gX = m.G1
	if gX == 0 {
		goto ax
	}
	aQ = ae
ay:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(j == 6) != 0 {
		goto az
	}
aA:
	hR = m.G1
	if hR == 0 {
		an = aQ
		ao = f
		L = aM
		ap = aN
		goto d
	}
	aW = aQ
	dH = aM
	cd = aN
aB:
	hS = m.G1
	if hS == 0 {
		goto aC
	}
	aX = dH
aD:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(j == 7) != 0 {
		goto aE
	}
	n = aX
aF:
	hX = m.G1
	if hX == 0 {
		goto aG
	}
	aY = aW
	dJ = n
	ce = cd
aH:
	h0 = m.G1
	if h0 == 0 {
		goto aI
	}
	aZ = dJ
aJ:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(j == 8) != 0 {
		goto aK
	}
	o = aZ
aL:
	h5 = m.G1
	if h5 == 0 {
		goto aM
	}
	a0 = aY
	dL = o
	a1 = ce
aN:
	h8 = m.G1
	if h8 == 0 {
		goto aO
	}
	a2 = dL
aP:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(j == 9) != 0 {
		goto aQ
	}
	i = a2
aR:
	id = m.G1
	if id == 0 {
		goto aS
	}
	a3 = a0
	dN = i
	cf = a1
aT:
	ih = m.G1
	if ih == 0 {
		goto aU
	}
	a4 = dN
aV:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(j == 10) != 0 {
		goto aW
	}
	p = a4
aX:
	im = m.G1
	if im == 0 {
		goto aY
	}
	dP = a3
	dQ = p
	dR = cf
aZ:
	ip = m.G1
	if ip != 0 {
		goto a0
	}
	dS = 25240214
a1:
	C = dP
	h = dS
	D = dR
b:
	iq = m.G1
	if iq == 0 {
		goto a2
	}
	a8 = C
	a9 = f
	am = D
a3:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(j == 11) != 0 {
		goto a4
	}
	cm = h
a5:
	i5 = m.G1
	if i5 == 0 {
		goto a6
	}
	bd = a8
	be = a9
	bf = cm
a7:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(j == 12) != 0 {
		goto a8
	}
	cn = bd
a9:
	jb = m.G1
	if jb == 0 {
		goto ba
	}
	eb = cn
bb:
	an = eb
	ao = be
	L = bf
	ap = am
d:
	jd = m.G1
	if jd == 0 {
		goto bc
	}
	co = an
bd:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(j == 13) != 0 {
		goto be
	}
	x = L
bf:
	ji = m.G1
	if ji == 0 {
		goto bg
	}
bh:
	F = x
c:
	jl = m.G1
	if jl == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 28
	eo = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(E)))
	eq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	er = *(*int32)(unsafe.Add(a, uint32(E)+8))
	es = *(*int32)(unsafe.Add(a, uint32(E)+12))
	et = *(*int32)(unsafe.Add(a, uint32(E)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(E)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(E)+24))
	c = ep
	d = eq
	f = er
	g = es
	cp = et
	cq = eu
	cr = ev
	goto J
a:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = u
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = y
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 28
	m.StepsLeft = b
	return 0
K:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	j = eC
	goto L
M:
	eE = m.G0
	cs = eE - 48
	m.G0 = cs
	aq = 25253562
	w = d - 288
	y = cs
	goto N
O:
	switch w {
	case 0:
		C = d
		h = aq
		D = w
		goto b
	case 1:
		dP = d
		dQ = aq
		dR = w
		goto aZ
	case 2:
		goto bj
	case 3:
		goto bk
	case 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto bl
	case 16:
		goto bm
	case 17:
		goto bn
	case 18:
		goto bo
	default:
	}
	eG = base.B2i32(d == 0)
	if d == 0 {
		an = d
		ao = f
		L = eG
		ap = w
		goto d
	}
bl:
	ct = d & 14
	eH = base.B2i32(174 < uint32(d))
	if 174 < uint32(d) {
		goto bp
	}
	cu = -1
bq:
	v = ct
	cv = eH
	B = cu
	goto P
bo:
	C = d
	h = 25303326
	D = w
	goto b
bm:
	C = d
	h = 25303412
	D = w
	goto b
bn:
	C = d
	h = 25303501
	D = w
	goto b
bk:
	C = d
	h = 25263007
	D = w
	goto b
bj:
	C = d
	h = 25256715
	D = w
	goto b
bp:
	cu = int32(uint32(ct) >> 1)
	goto bq
Q:
	switch B {
	case 0:
	case 1:
		aY = d
		dJ = v
		ce = B
		goto aH
	default:
		ae = d
		aM = v
		aN = B
		goto aw
	case 3:
		aW = d
		dH = v
		cd = B
		goto aB
	case 5:
		aK = d
		dw = v
		dx = B
		goto au
	case 6:
		a3 = d
		dN = v
		cf = B
		goto aT
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cw = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	cx = base.B2i32(uint32(cw) < 2)
	ar = cw
	goto R
S:
	if cx != 0 {
		A = d
		bN = v
		aa = ar
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	eL = base.B2i32(cy == 0)
	if cy == 0 {
		A = d
		bN = v
		aa = eL
		goto r
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+216))
	as = base.B2i32(eM <= 0)
	goto T
U:
	if as != 0 {
		e = d
		H = v
		z = as
		goto e
	}
	cz = base.B2i32(uint32(d) < 3904)
	if uint32(d) < 3904 {
		e = d
		H = v
		z = cz
		goto e
	}
	if v != 0 {
		e = d
		H = v
		z = cz
		goto e
	}
	O = int32(uint32(d)>>4) - 243
	cA = base.B2i32(9 < uint32(O))
	if 9 < uint32(O) {
		e = d
		H = O
		z = cA
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = O
	P = y + 16
	at = O
	au = cA
	goto V
W:
	bg = 0
	eP = m.G1
	if eP == 2 {
		goto br
	}
	av = c
	aw = 25294741
	R = P
	cC = bg
	bh = bg
bs:
	eZ = m.G1
	if eZ == 2 {
		goto bt
	}
	ax = bg
bu:
	e6 = m.G1
	if e6 == 0 {
		goto bv
	}
	S = cC
bw:
	e8 = m.G1
	cD = 0
	if base.B2i32(e8 == cD)|base.B2i32(ax == cD) != 0 {
		goto bx
	}
	ay = aw
by:
	fb = m.G1
	if fb == 0 {
		goto bz
	}
	T = R
	az = bh
bA:
	fe = m.G1
	if T != 0 {
		goto bB
	}
	cE = 1
bC:
	if cE != 0 {
		goto bD
	}
	bk = T
bE:
	fj = m.G1
	if fj == 0 {
		goto bF
	}
bG:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(ax == 2) != 0 {
		goto bH
	}
bI:
	fn = m.G1
	if fn == 0 {
		goto bJ
	}
t:
	fx = m.G1
	if fx == 1 {
		q = P
		r = f
		s = at
		t = au
		u = 0
		goto a
	}
	goto X
br:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 20
	eT = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(Q)))
	eV = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	eY = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	av = eU
	aw = eY
	R = eV
	cC = eW
	bh = eX
	goto bs
h:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = bo
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(U))) = av
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = bn
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 20
	goto t
bt:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	ax = e5
	goto bu
bv:
	e7 = m.G0
	bi = e7 - 16
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = R
	S = bi
	goto bw
bx:
	m.StepsLeft = b - 1
	e9 = Fn9416(m, aw, R)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		bl = aw
		bm = R
		bn = bh
		bo = 0
		goto h
	}
	ay = e9
	goto by
bz:
	m.StepsLeft = b - 1
	fc = Fn1368(m, av)
	a = m.M
	b = m.StepsLeft
	fd = *(*int32)(unsafe.Add(a, _consts[26]))
	T = fd
	az = fc
	goto bA
bB:
	cE = fe
	goto bC
bD:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(ax == 1) != 0 {
		goto bK
	}
	bj = T
bL:
	fi = m.G1
	if fi == 0 {
		goto bM
	}
bN:
	bk = bj
	goto bE
bK:
	m.StepsLeft = b - 1
	fg = Fn9997(m, 25213286, 13)
	a = m.M
	b = m.StepsLeft
	cF = 1
	fh = m.G1
	if fh == cF {
		bl = ay
		bm = T
		bn = az
		bo = cF
		goto h
	}
	bj = fg
	goto bL
bM:
	*(*int32)(unsafe.Add(a, _consts[26])) = bj
	goto bN
bF:
	*(*int32)(unsafe.Add(a, uint32(S))) = ay
	goto bG
bH:
	cG = 1
	m.StepsLeft = b - 1
	fl = Fn10885(m, az, bk, cG, S)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == cG {
		bl = ay
		bm = bk
		bn = az
		bo = 2
		goto h
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn1319(m, av)
	a = m.M
	b = m.StepsLeft
	m.G0 = S + 16
	goto t
Y:
	aA = 0
	fA = m.G1
	if fA == 2 {
		goto bO
	}
	bq = c
	V = e
	cH = aA
bP:
	fI = m.G1
	if fI == 2 {
		goto bQ
	}
	cI = aA
bR:
	fP = m.G1
	if fP == 0 {
		goto bS
	}
	br = V
	W = cH
	cN = aA
	cO = aA
bT:
	fR = m.G1
	if fR == 0 {
		goto bU
	}
bV:
	fS = m.G1
	cP = 0
	if base.B2i32(fS == cP)|base.B2i32(cI == cP) != 0 {
		goto bW
	}
u:
	fU = m.G1
	if fU == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cR = 1
	f4 = m.G1
	if f4 == cR {
		q = e
		r = f
		s = H
		t = z
		u = cR
		goto a
	}
	aB = cQ
	goto Z
bO:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 12
	fE = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(bp)))
	fG = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	bq = fF
	V = fG
	cH = fH
	goto bP
bY:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bq
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = W
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 12
	cQ = 0
	goto v
bQ:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	cI = fO
	goto bR
bS:
	fQ = m.G0
	cJ = fQ - 16
	m.G0 = cJ
	cK = 0
	cL = int32(uint32(V)>>4) - 243
	cM = base.B2i32(V&14 == cK) & base.B2i32(3903 < uint32(V)) & base.B2i32(uint32(cL) < 10)
	br = cM
	W = cJ
	cN = base.B2i32(cM == cK)
	cO = cL
	goto bT
bU:
	if cN != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cO
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn1420(m, bq, 25216733, W)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto bY
	}
	goto u
bX:
	m.G0 = W + 16
	cQ = br
	goto v
aa:
	if aB != 0 {
		an = e
		ao = f
		L = aB
		ap = z
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bt = *(*int32)(unsafe.Add(a, uint32(cS)))
	if uint32(bt) < 2 {
		goto w
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if cT <= 0 {
		goto w
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = f6
	cU = cT
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if e == f7 {
		goto b0
	}
	cV = cU - 1
	if cV != 0 {
		bu = bu + 4
		cU = cV
		goto bZ
	}
w:
	bv = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if uint32(bv) < 2 {
		goto x
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if cW <= 0 {
		goto x
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = f8
	cX = cW
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if e == f9 {
		goto b2
	}
	cY = cX - 1
	if cY != 0 {
		bw = bw + 4
		cX = cY
		goto b1
	}
x:
	bx = 0
y:
	aC = bx
	goto ab
b0:
	bx = 1
	goto y
b2:
	bx = 1
	goto y
ac:
	if aC != 0 {
		bM = aC
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+128)))
	by = *(*int32)(unsafe.Add(a, uint32(cZ+4)))
	if 2 <= uint32(by) {
		goto b3
	}
	c6 = by
b4:
	c7 = 0
	if c6 != 1 {
		bC = c7
		goto i
	}
	if uint32(e) < 3904 {
		goto z
	}
	if e&14 != 0 {
		goto z
	}
	if 4294967285 < uint32(int32(uint32(e)>>4)-253) {
		bC = c7
		goto i
	}
z:
	gh = *(*int32)(unsafe.Add(a, uint32(c+236)))
	m.StepsLeft = b - 1
	gi = Fn6803(m, e, gh)
	a = m.M
	b = m.StepsLeft
	aE = gi
A:
	if aE != 0 {
		bM = aE
		goto q
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, uint32(c)+128))
	gj = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(bE)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if c9 == bD {
		goto b5
	}
	bF = c8
	bG = gj
	bH = c9
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	if 2 <= uint32(aF) {
		goto b7
	}
	if aF != 1 {
		Y = bF
		Z = bH
		goto j
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+236))
	m.StepsLeft = b - 1
	gm = Fn8011(m, c, e, gl)
	a = m.M
	b = m.StepsLeft
	I = gm
k:
	if I != 0 {
		ad = e
		bX = I
		aI = z
		goto s
	}
	bL = I
	goto ad
i:
	aE = bC
	goto A
b8:
	bC = 1
	goto i
b3:
	gb = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aD = by
	X = gb
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(X) < 2 {
		goto B
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if c0 <= 0 {
		goto B
	}
	gc = *(*int32)(unsafe.Add(a, uint32(X)))
	bz = gc
	c1 = c0
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bz)))
	if e == gd {
		goto cb
	}
	c2 = c1 - 1
	if c2 != 0 {
		bz = bz + 4
		c1 = c2
		goto ca
	}
B:
	c3 = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	if 0 < c3 {
		goto cc
	}
cd:
	bB = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	gg = *(*int32)(unsafe.Add(a, uint32(X+12)))
	if 1 < uint32(bB) {
		aD = bB
		X = gg
		goto b9
	}
	c6 = bB
	goto b4
cb:
	aE = 1
	goto A
cc:
	ge = *(*int32)(unsafe.Add(a, uint32(aD)))
	bA = 0
	c4 = c3
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bA+ge)))
	if gf == e {
		goto b8
	}
	c5 = c4 - 1
	if c5 != 0 {
		bA = bA + 4
		c4 = c5
		goto ce
	}
	goto cd
j:
	if uint32(Y) < 2 {
		goto C
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if dc <= 0 {
		goto C
	}
	gn = *(*int32)(unsafe.Add(a, uint32(Y)))
	bI = gn
	dd = dc
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bI)))
	if e == gp {
		goto cg
	}
	de = dd - 1
	if de != 0 {
		bI = bI + 4
		dd = de
		goto cf
	}
C:
	df = 0
	if uint32(Z) < 2 {
		bK = df
		goto l
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if dg <= 0 {
		bK = df
		goto l
	}
	gq = *(*int32)(unsafe.Add(a, uint32(Z)))
	bJ = 0
	dh = dg
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bJ+gq)))
	if gr == e {
		goto ci
	}
	di = dh - 1
	if di != 0 {
		bJ = bJ + 4
		dh = di
		goto ch
	}
	I = 0
	goto k
b5:
	Y = c8
	Z = bD
	goto j
b7:
	da = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	if bG != 0 {
		goto cj
	}
	db = 0
ck:
	if aF != 0 {
		bF = da
		bG = db
		bH = aF
		goto b6
	}
	Y = da
	Z = bD
	goto j
cj:
	gk = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	db = gk
	goto ck
cg:
	I = 1
	goto k
l:
	I = bK
	goto k
ci:
	bK = 1
	goto l
ae:
	m.StepsLeft = b - 1
	Fn1325(m, c, e)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		q = e
		r = f
		s = bL
		t = z
		u = 2
		goto a
	}
	goto af
ag:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+204))
	aG = gv
	goto ah
ai:
	m.StepsLeft = b - 1
	gx = Fn7413(m, aG, 26, 32, 4)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		q = e
		r = f
		s = aG
		t = z
		u = 3
		goto a
	}
	k = gx
	goto aj
ak:
	ed = 0
	*(*int64)(unsafe.Add(a, uint32(k+4))) = ed
	*(*int64)(unsafe.Add(a, uint32(k+12))) = ed
	*(*int32)(unsafe.Add(a, uint32(k+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = 6656
	jv = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = jw
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = e
	dj = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = dj
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = dj + 1
	gA = *(*int32)(unsafe.Add(a, uint32(k)))
	gB = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(k))) = gA&32767 | gB<<15
	F = k
	goto c
al:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, uint32(c)+128))
	gD = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(bP)))
	dl = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if dl == bO {
		goto cl
	}
	bQ = dk
	bR = gD
	bS = dl
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if 2 <= uint32(aH) {
		goto cn
	}
	if aH != 1 {
		ab = bQ
		ac = bS
		goto m
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c)+236))
	m.StepsLeft = b - 1
	gG = Fn8011(m, c, A, gF)
	a = m.M
	b = m.StepsLeft
	J = gG
n:
	if J != 0 {
		ad = A
		bX = J
		aI = aa
		goto s
	}
	bW = J
	goto am
m:
	if uint32(ab) < 2 {
		goto D
	}
	do = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if do <= 0 {
		goto D
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ab)))
	bT = gH
	dp = do
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bT)))
	if A == gI {
		goto cp
	}
	dq = dp - 1
	if dq != 0 {
		bT = bT + 4
		dp = dq
		goto co
	}
D:
	dr = 0
	if uint32(ac) < 2 {
		bV = dr
		goto o
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ds <= 0 {
		bV = dr
		goto o
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	bU = 0
	dt = ds
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bU+gJ)))
	if gK == A {
		goto cr
	}
	du = dt - 1
	if du != 0 {
		bU = bU + 4
		dt = du
		goto cq
	}
	J = 0
	goto n
cl:
	ab = dk
	ac = bO
	goto m
cn:
	dm = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	if bR != 0 {
		goto cs
	}
	dn = 0
ct:
	if aH != 0 {
		bQ = dm
		bR = dn
		bS = aH
		goto cm
	}
	ab = dm
	ac = bO
	goto m
cs:
	gE = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	dn = gE
	goto ct
cp:
	J = 1
	goto n
o:
	J = bV
	goto n
cr:
	bV = 1
	goto o
an:
	m.StepsLeft = b - 1
	Fn1325(m, c, A)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		q = A
		r = f
		s = bW
		t = aa
		u = 4
		goto a
	}
	goto ao
ap:
	gO = *(*int32)(unsafe.Add(a, uint32(c)+204))
	aJ = gO
	goto aq
ar:
	m.StepsLeft = b - 1
	gQ = Fn7413(m, aJ, 25, 32, 4)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		q = ad
		r = f
		s = aJ
		t = aI
		u = 5
		goto a
	}
	l = gQ
	goto as
at:
	ee = 0
	*(*int64)(unsafe.Add(a, uint32(l+4))) = ee
	*(*int64)(unsafe.Add(a, uint32(l+12))) = ee
	*(*int32)(unsafe.Add(a, uint32(l+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(l))) = 6400
	jx = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = jy
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ad
	dv = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = dv
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = dv + 1
	gT = *(*int32)(unsafe.Add(a, uint32(l)))
	gU = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l))) = gT&32767 | gU<<15
	F = l
	goto c
av:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+224))
	gW = base.B2i32(aL&8 == 0)
	if aL&8 == 0 {
		a0 = aK
		dL = gW
		a1 = aL
		goto aN
	}
	C = aK
	h = 25180083
	D = aL
	goto b
ax:
	aO = 0
	gY = m.G0
	bY = gY - 16
	if 174 < uint32(ae) {
		goto cu
	}
	af = ae
cv:
	if af == 0 {
		b2 = aO
		goto E
	}
	gZ = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(gZ) <= uint32(af) {
		b2 = aO
		goto E
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = bZ
	dy = bZ + 20
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+16))))
	if g0&1 == 0 {
		goto cw
	}
	b0 = dy
cx:
	dz = int32(uint32(af) >> 9)
	g2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if uint32(g2) <= uint32(dz) {
		aP = aO
		goto F
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(g3+dz<<2)))
	if b1 == 0 {
		aP = aO
		goto F
	}
	dA = b1 + 20
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+16))))
	if g4&1 == 0 {
		goto cy
	}
	dB = dA
cz:
	aP = dB + af&511<<3 + 8
F:
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = bY + 12
	if aP == 0 {
		goto cA
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	b2 = g6
E:
	b3 = b2
cB:
	*(*int32)(unsafe.Add(a, uint32(y))) = b3
	aQ = b3
	goto ay
cu:
	af = int32(uint32(ae) >> 4)
	goto cv
cw:
	g1 = *(*int32)(unsafe.Add(a, uint32(dy)))
	b0 = g1
	goto cx
cy:
	g5 = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = g5
	goto cz
cA:
	b3 = 0
	goto cB
az:
	b4 = 0
	g8 = m.G1
	if g8 == 2 {
		goto cC
	}
	aR = c
	aS = 25185195
	ah = y
	dC = b4
	b5 = b4
cD:
	hi = m.G1
	if hi == 2 {
		goto cE
	}
	aT = b4
cF:
	hp = m.G1
	if hp == 0 {
		goto cG
	}
	ai = dC
cH:
	hr = m.G1
	dD = 0
	if base.B2i32(hr == dD)|base.B2i32(aT == dD) != 0 {
		goto cI
	}
	aU = aS
cJ:
	hu = m.G1
	if hu == 0 {
		goto cK
	}
	aj = ah
	aV = b5
cL:
	hx = m.G1
	if aj != 0 {
		goto cM
	}
	dE = 1
cN:
	if dE != 0 {
		goto cO
	}
	b8 = aj
cP:
	hC = m.G1
	if hC == 0 {
		goto cQ
	}
cR:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(aT == 2) != 0 {
		goto cS
	}
cT:
	hG = m.G1
	if hG == 0 {
		goto cU
	}
G:
	hQ = m.G1
	if hQ == 1 {
		q = aQ
		r = f
		s = aM
		t = aN
		u = 6
		goto a
	}
	goto aA
cC:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 20
	hc = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(ag)))
	he = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	hh = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aR = hd
	aS = hh
	ah = he
	dC = hf
	b5 = hg
	goto cD
p:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = cc
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	hM = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aR
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = cb
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 20
	goto G
cE:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	aT = ho
	goto cF
cG:
	hq = m.G0
	b6 = hq - 16
	m.G0 = b6
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = ah
	ai = b6
	goto cH
cI:
	m.StepsLeft = b - 1
	hs = Fn9416(m, aS, ah)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		b9 = aS
		ca = ah
		cb = b5
		cc = 0
		goto p
	}
	aU = hs
	goto cJ
cK:
	m.StepsLeft = b - 1
	hv = Fn1368(m, aR)
	a = m.M
	b = m.StepsLeft
	hw = *(*int32)(unsafe.Add(a, _consts[26]))
	aj = hw
	aV = hv
	goto cL
cM:
	dE = hx
	goto cN
cO:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(aT == 1) != 0 {
		goto cV
	}
	b7 = aj
cW:
	hB = m.G1
	if hB == 0 {
		goto cX
	}
cY:
	b8 = b7
	goto cP
cV:
	m.StepsLeft = b - 1
	hz = Fn9997(m, 25213286, 13)
	a = m.M
	b = m.StepsLeft
	dF = 1
	hA = m.G1
	if hA == dF {
		b9 = aU
		ca = aj
		cb = aV
		cc = dF
		goto p
	}
	b7 = hz
	goto cW
cX:
	*(*int32)(unsafe.Add(a, _consts[26])) = b7
	goto cY
cQ:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aU
	goto cR
cS:
	dG = 1
	m.StepsLeft = b - 1
	hE = Fn10885(m, aV, b8, dG, ai)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == dG {
		b9 = aU
		ca = b8
		cb = aV
		cc = 2
		goto p
	}
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn1319(m, aR)
	a = m.M
	b = m.StepsLeft
	m.G0 = ai + 16
	goto G
aC:
	hT = *(*int32)(unsafe.Add(a, uint32(c)+204))
	aX = hT
	goto aD
aE:
	m.StepsLeft = b - 1
	hV = Fn7413(m, aX, 27, 32, 4)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		q = aW
		r = f
		s = aX
		t = cd
		u = 7
		goto a
	}
	n = hV
	goto aF
aG:
	ef = 0
	*(*int64)(unsafe.Add(a, uint32(n+4))) = ef
	*(*int64)(unsafe.Add(a, uint32(n+12))) = ef
	*(*int32)(unsafe.Add(a, uint32(n+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(n))) = 6912
	jz = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = jA
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aW
	dI = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = dI
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = dI + 1
	hY = *(*int32)(unsafe.Add(a, uint32(n)))
	hZ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(n))) = hY&32767 | hZ<<15
	F = n
	goto c
aI:
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	aZ = h1
	goto aJ
aK:
	m.StepsLeft = b - 1
	h3 = Fn7413(m, aZ, 28, 32, 4)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		q = aY
		r = f
		s = aZ
		t = ce
		u = 8
		goto a
	}
	o = h3
	goto aL
aM:
	eg = 0
	*(*int64)(unsafe.Add(a, uint32(o+4))) = eg
	*(*int64)(unsafe.Add(a, uint32(o+12))) = eg
	*(*int32)(unsafe.Add(a, uint32(o+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(o))) = 7168
	jB = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = jC
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aY
	dK = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = dK
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = dK + 1
	h6 = *(*int32)(unsafe.Add(a, uint32(o)))
	h7 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(o))) = h6&32767 | h7<<15
	F = o
	goto c
aO:
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	a2 = h9
	goto aP
aQ:
	m.StepsLeft = b - 1
	ib = Fn7413(m, a2, 29, 40, 4)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		q = a0
		r = f
		s = a2
		t = a1
		u = 9
		goto a
	}
	i = ib
	goto aR
aS:
	eh = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = eh
	*(*int64)(unsafe.Add(a, uint32(i+12))) = eh
	*(*int32)(unsafe.Add(a, uint32(i+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = 7424
	jD = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = jE
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = int32(uint32(a1)>>6) & 3
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = a0
	dM = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = dM
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = dM + 1
	ie = *(*int32)(unsafe.Add(a, uint32(i)))
	ig = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ie&32767 | ig<<15
	F = i
	goto c
aU:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+204))
	a4 = ii
	goto aV
aW:
	m.StepsLeft = b - 1
	ik = Fn7413(m, a4, 30, 32, 4)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		q = a3
		r = f
		s = a4
		t = cf
		u = 10
		goto a
	}
	p = ik
	goto aX
aY:
	ei = 0
	*(*int64)(unsafe.Add(a, uint32(p+4))) = ei
	*(*int64)(unsafe.Add(a, uint32(p+12))) = ei
	*(*int32)(unsafe.Add(a, uint32(p+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(p))) = 7680
	jF = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = jG
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = a3
	dO = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = dO
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = dO + 1
	in = *(*int32)(unsafe.Add(a, uint32(p)))
	io = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(p))) = in&32767 | io<<15
	F = p
	goto c
a0:
	dS = dQ
	goto a1
a2:
	ir = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if h&3 == 0 {
		K = h
		goto f
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if is == 0 {
		goto cZ
	}
	a5 = h + 1
	if a5&3 == 0 {
		K = a5
		goto f
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if it == 0 {
		al = a5
		goto g
	}
	a6 = h + 2
	if a6&3 == 0 {
		K = a6
		goto f
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if iu == 0 {
		al = a6
		goto g
	}
	dT = 3
	a7 = h + dT
	if a7&dT == 0 {
		K = a7
		goto f
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if iv == 0 {
		al = a7
		goto g
	}
	cg = h + 4
	if cg&3 != 0 {
		al = cg
		goto g
	}
	K = cg
f:
	dU = K - 5
	dV = K - 4
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = 4
	dX = dU + dW
	ch = dV + dW
	dY = *(*int32)(unsafe.Add(a, uint32(ch)))
	dZ = -2139062144
	if (16843008-dY|dY)&dZ == dZ {
		dU = dX
		dV = ch
		goto c0
	}
	d0 = dX
	ci = ch
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = 1
	d2 = d0 + d1
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if iw != 0 {
		d0 = d2
		ci = ci + d1
		goto c1
	}
	al = d2
g:
	d3 = al - h
c2:
	ix = *(*int32)(unsafe.Add(a, uint32(c)+156))
	a8 = ir
	a9 = d3
	am = ix
	goto a3
cZ:
	d3 = 0
	goto c2
a4:
	d4 = 0
	iz = m.G1
	if iz == 2 {
		goto c3
	}
	bb = h
	cj = a9
	ck = am
	d5 = d4
c4:
	iI = m.G1
	if iI == 2 {
		goto c5
	}
	d6 = d4
c6:
	iP = m.G1
	if iP == 0 {
		goto c7
	}
	cl = d5
c8:
	iR = m.G1
	d7 = 0
	if base.B2i32(iR == d7)|base.B2i32(d6 == d7) != 0 {
		goto c9
	}
	d8 = bb
da:
	iU = m.G1
	if iU == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	i4 = m.G1
	if i4 == 1 {
		q = a8
		r = a9
		s = h
		t = am
		u = 11
		goto a
	}
	cm = d9
	goto a5
c3:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 16
	iD = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(ba)))
	iF = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = iE
	cj = iF
	ck = iG
	d5 = iH
	goto c4
dc:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = 0
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = cl
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 16
	d9 = 0
	goto H
c5:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 4
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	d6 = iO
	goto c6
c7:
	iQ = *(*int32)(unsafe.Add(a, _consts[3]))
	cl = iQ
	goto c8
c9:
	m.StepsLeft = b - 1
	iS = Fn9524(m, cl, bb, cj, ck)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		goto dc
	}
	d8 = iS
	goto da
db:
	d9 = d8
	goto H
a6:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = a8
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = cm
	i7 = *(*int32)(unsafe.Add(a, _consts[29]))
	bd = i7
	be = i6
	bf = y + 32
	goto a7
a8:
	m.StepsLeft = b - 1
	i9 = Fn10885(m, be, bd, 2, bf)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		q = bd
		r = be
		s = bf
		t = am
		u = 12
		goto a
	}
	cn = i9
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = cn
	jc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	ea = jc | 4096
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(ea)
	eb = ea
	goto bb
bc:
	je = *(*int32)(unsafe.Add(a, uint32(c)+204))
	co = je
	goto bd
be:
	m.StepsLeft = b - 1
	jg = Fn7413(m, co, 108, 24, 4)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		q = co
		r = ao
		s = L
		t = ap
		u = 13
		goto a
	}
	x = jg
	goto bf
bg:
	ej = 0
	*(*int64)(unsafe.Add(a, uint32(x+4))) = ej
	*(*int64)(unsafe.Add(a, uint32(x+12))) = ej
	*(*int32)(unsafe.Add(a, uint32(x+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(x))) = 27648
	jH = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = jI
	ec = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ec
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = ec + 1
	jj = *(*int32)(unsafe.Add(a, uint32(x)))
	jk = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(x))) = jj&32767 | jk<<15
	goto bh
bi:
	m.G0 = y + 48
	m.StepsLeft = b
	return F
}
func Fn1252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, d4, d5, d6, d7, d8, u, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, el, em, d, x, C, V, G, cd, be, bf, ce, bg, K int32
	var L, W, X, en, eo, ep, eq, er, es, et, f, eu, ev, cf, ew, ay int32
	var e, ex, cg, ey, ez, c, eA, ch, ci, eB, cj, eC, bh, Y, bi, eD int32
	var eE, bj, ck, Z, aa, az, eF, cl, eG, bk, eH, eI, eJ, eK, eL, eM int32
	var eN, bl, eO, eP, eQ, eR, eS, eT, eU, cm, eV, cn, co, eW, cp, cq int32
	var eX, cr, aA, eY, cs, eZ, e0, ct, e1, e2, e3, e4, e5, e6, cu, e7 int32
	var e8, e9, fa, fb, cv, cw, fc, h, fd, fe, bm, cx, ff, fg, fh, fi int32
	var bn, cy, N, aB, D, g, fj, aC, fk, fl, cz, fm, cA, ab, aD, fn int32
	var aE, fo, fp, fq, fr, bo, fs, cB, cC, bp, ft, fu, cD, cE, cF, cG int32
	var ac, S, cH, ad, cI, cJ, fv, cK, fw, cL, bq, aF, H, fx, cM, aG int32
	var fy, br, bs, fz, bt, fA, fB, fC, fD, fE, cN, fF, fG, cO, cP, fH int32
	var fI, fJ, fK, fL, fM, fN, cQ, fO, fP, cR, fQ, aH, ae, fR, fS, cS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, cT, f2, f3, f4, cU, f5, cV int32
	var aI, aJ, f6, aK, f7, bu, f8, f9, ga, gb, gc, af, gd, ge, gf, gg int32
	var gh, aL, aM, ag, cW, bv, gi, gj, gk, gl, gm, gn, gp, aN, gq, gr int32
	var bw, ah, gs, cX, gt, gu, aO, gv, gw, gx, ai, aP, gy, cY, gz, gA int32
	var cZ, gB, bx, gC, by, gD, gE, c0, gF, gG, gH, bz, bA, bB, bC, gI int32
	var gJ, gK, gL, gM, gN, aj, gO, gP, gQ, gR, gS, c1, bD, bE, gT, c2 int32
	var aQ, c3, bF, c4, c5, c6, c7, E, F, c8, c9, I, da, db, gU, dc int32
	var gV, dd, de, aR, bG, ak, O, gW, df, aS, gX, bH, bI, gY, bJ, gZ int32
	var g0, g1, g2, g3, dg, g4, g5, dh, di, g6, g7, g8, g9, ha, hb, hc int32
	var dj, hd, he, dk, hf, aT, al, hg, hh, dl, hi, hj, hk, hl, hm, hn int32
	var ho, hp, hq, dm, hr, hs, ht, dn, hu, do, aU, aV, hv, aW, hw, bK int32
	var hx, hy, hz, hA, hB, am, hC, hD, hE, hF, hG, aX, aY, an, dp, bL int32
	var hH, hI, hJ, hK, hL, hM, hN, aZ, hO, hP, bM, ao, hQ, dq, hR, hS int32
	var a0, hT, hU, hV, ap, a1, hW, dr, hX, hY, ds, hZ, bN, h0, bO, h1 int32
	var h2, dt, h3, h4, h5, bP, bQ, bR, bS, h6, h7, h8, h9, ia, ib, aq int32
	var ic, id, ie, ig, ih, du, ii, dv, dw, dx, bT, bU, B, ij, dy, y int32
	var a2, ik, a3, T, il, im, bV, in, io, ip, iq, ir, dz, is, it, dA int32
	var dB, iu, iv, iw, ix, iy, iz, iA, dC, iB, iC, dD, iD, a4, ar, iE int32
	var iF, dE, iG, iH, iI, iJ, iK, iL, iM, iN, iO, dF, iP, iQ, iR, dG int32
	var iS, dH, U, iT, iU, bW, iV, iW, iX, iY, iZ, as, i0, i1, i2, i3 int32
	var i4, a5, a6, at, dI, bX, i5, i6, i7, i8, i9, ja, jb, a7, jc, jd int32
	var bY, au, je, dJ, jf, jg, a8, jh, ji, jj, av, a9, jk, dK, jl, jm int32
	var dL, jn, bZ, jo, b0, jp, jq, dM, jr, js, jt, b1, b2, b3, b4, ju int32
	var jv, jw, jx, jy, jz, aw, jA, jB, jC, jD, jE, b5, ba, jF, dN, jG int32
	var b6, b7, jH, dO, dP, P, J, Q, R, jI, b8, b9, jJ, jK, jL, jM int32
	var bb, dQ, jN, jO, jP, jQ, bc, dR, jR, jS, jT, jU, bd, jV, jW, jX int32
	var w, jY, dS, jZ, j0, dT, ca, dU, dV, cb, dW, dX, dY, dZ, j1, j2 int32
	var cc, j3, j4, j5, z, j6, d0, j7, j8, j9, i, j, k, l, n, o int32
	var p, q, r, s, t, ka, kb, kc, kd, ke, kf, v, kg, kh, ki int32
	var d1, kj, kk, ax, d2, kl, km, d3, kn, ko int64
	_, _, _ = gF, h3, jr
	A = 0
	d4 = m.G1
	if d4 == 2 {
		goto q
	}
	d = l0
	x = l1
	C = l2
	V = l3
	G = l4
	cd = A
	be = A
	bf = A
	ce = A
	bg = A
	K = A
	L = A
	W = A
	X = A
r:
	en = m.G1
	if en == 2 {
		goto s
	}
	f = A
t:
	eu = m.G1
	if eu == 0 {
		goto u
	}
	ay = cd
	e = ce
v:
	ex = m.G1
	cg = 0
	if base.B2i32(ex == cg)|base.B2i32(f == cg) != 0 {
		goto w
	}
	c = bf
x:
	eA = m.G1
	if eA == 0 {
		goto y
	}
	bh = ay
	Y = be
	bi = bg
z:
	eD = m.G1
	if eD == 0 {
		goto A
	}
	Z = V
	aa = bh
	az = bi
B:
	eF = m.G1
	if aa != 0 {
		goto C
	}
	cl = 1
D:
	if cl != 0 {
		goto E
	}
	dT = x
	ca = Z
	dU = aa
	dV = Y
	cb = az
	dW = K
	dX = L
	dY = W
	dZ = X
F:
	j1 = m.G1
	if j1 == 0 {
		goto G
	}
	cc = dT
H:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(f == 14) != 0 {
		goto I
	}
	z = ca
J:
	j6 = m.G1
	if j6 == 0 {
		goto K
	}
b:
	j9 = m.G1
	if j9 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 56
	d8 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(u)))
	ea = *(*int32)(unsafe.Add(a, uint32(u)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ee = *(*int32)(unsafe.Add(a, uint32(u)+24))
	ef = *(*int32)(unsafe.Add(a, uint32(u)+28))
	eg = *(*int32)(unsafe.Add(a, uint32(u)+32))
	eh = *(*int32)(unsafe.Add(a, uint32(u)+36))
	ei = *(*int32)(unsafe.Add(a, uint32(u)+40))
	ej = *(*int32)(unsafe.Add(a, uint32(u)+44))
	ek = *(*int32)(unsafe.Add(a, uint32(u)+48))
	el = *(*int32)(unsafe.Add(a, uint32(u)+52))
	em = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = d9
	x = em
	C = ea
	V = eb
	G = ec
	cd = ed
	be = ee
	bf = ef
	ce = eg
	bg = eh
	K = ei
	L = ej
	W = ek
	X = el
	goto r
a:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = t
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = s
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 56
	m.StepsLeft = b
	return 0
s:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	f = et
	goto t
u:
	ev = m.G0
	cf = ev - 80
	m.G0 = cf
	ew = *(*int32)(unsafe.Add(a, uint32(d)+204))
	ay = ew
	e = cf
	goto v
w:
	m.StepsLeft = b - 1
	ey = Fn7413(m, ay, 71, 68, 4)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		i = x
		j = V
		k = ay
		l = be
		n = bf
		o = bg
		p = K
		q = L
		r = W
		s = X
		t = 0
		goto a
	}
	c = ey
	goto x
y:
	d1 = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = d1
	*(*int64)(unsafe.Add(a, uint32(c+12))) = d1
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 18176
	kj = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = kj
	kk = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = kk
	ch = 1
	ci = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = ci + ch
	eB = *(*int32)(unsafe.Add(a, uint32(c)))
	cj = eB & 32767
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ci
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ax
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ax
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ax
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ax
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+241)))
	bh = eC & 16
	Y = cj
	bi = ch
	goto z
A:
	if bh != 0 {
		goto b
	}
	if V == 3777 {
		goto M
	}
	bj = V
	ck = bi
N:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bj
	Z = bj
	aa = base.B2i32(x == 0)
	az = ck
	goto B
M:
	eE = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(eE)
	bj = 0
	ck = 3
	goto N
C:
	cl = eF
	goto D
E:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(f == 1) != 0 {
		goto O
	}
	h = X
P:
	fd = m.G1
	if fd == 0 {
		goto Q
	}
	N = Z
	aB = aa
	D = az
	g = W
R:
	fj = m.G1
	if fj == 0 {
		goto S
	}
	aC = aB
T:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 2) != 0 {
		goto U
	}
V:
	cz = aC
W:
	fm = m.G1
	if fm == 0 {
		goto X
	}
	ab = cz
	aD = Y
Y:
	fn = m.G1
	if fn == 0 {
		goto Z
	}
	aE = N
aa:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(f == 3) != 0 {
		goto ab
	}
ac:
	fq = m.G1
	if fq == 0 {
		goto ad
	}
	bo = aE
ae:
	fs = m.G1
	if fs == 0 {
		goto af
	}
	cC = bo
ag:
	bp = cC
ah:
	ft = m.G1
	if ft == 0 {
		goto ai
	}
	cE = bp
	cF = ab
	cG = D
aj:
	ac = cE
	S = cF
	cH = aD
	ad = cG
	cI = K
	cJ = L
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = m.G1
	if fv == 0 {
		goto al
	}
	bq = cH
	aF = cI
	H = cJ
am:
	fx = m.G1
	if fx == 0 {
		goto an
	}
	br = bq
	bs = aF
ao:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(f == 4) != 0 {
		goto ap
	}
	cV = br
aq:
	aI = cV
	aJ = bs
f:
	f6 = m.G1
	if f6 == 0 {
		goto ar
	}
	aK = aI
as:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(f == 5) != 0 {
		goto at
	}
au:
	gS = m.G1
	if gS != 0 {
		goto av
	}
	c1 = 0
aw:
	bD = aJ
	bE = c1
ax:
	gT = m.G1
	if gT == 0 {
		goto ay
	}
	c4 = ac
	c5 = S
	c6 = bE
	c7 = ad
az:
	E = x
	F = c4
	c8 = c5
	c9 = c6
	I = c7
	da = bD
	db = H
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = m.G1
	if gU == 0 {
		goto aB
	}
	aR = c8
	bG = c9
	ak = da
	O = db
aC:
	gW = m.G1
	if gW == 0 {
		goto aD
	}
	bH = aR
	bI = bG
aE:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(f == 6) != 0 {
		goto aF
	}
	do = bH
aG:
	aU = do
	aV = bI
g:
	hv = m.G1
	if hv == 0 {
		goto aH
	}
	aW = aU
aI:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(f == 7) != 0 {
		goto aJ
	}
aK:
	ih = m.G1
	if ih == 0 {
		goto aL
	}
	dv = aW
	dw = aV
	dx = O
aM:
	bT = dv
	bU = dw
	B = dx
aN:
	ij = m.G1
	if ij == 0 {
		goto aO
	}
	y = bU
	a2 = ak
aP:
	ik = m.G1
	if ik == 0 {
		goto aQ
	}
	a3 = bT
	T = a2
aR:
	il = m.G1
	if il == 0 {
		goto aS
	}
aT:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(f == 8) != 0 {
		goto aU
	}
	dH = a3
aV:
	U = dH
h:
	iT = m.G1
	if iT == 0 {
		goto aW
	}
aX:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(f == 9) != 0 {
		goto aY
	}
aZ:
	jE = m.G1
	if jE == 0 {
		b6 = U
		b7 = T
		goto i
	}
	b5 = U
	ba = T
a0:
	jF = m.G1
	if jF == 0 {
		goto a1
	}
	b6 = b5
	b7 = ba
i:
	jH = m.G1
	if jH == 0 {
		goto a2
	}
	dO = F
	dP = b6
a3:
	P = dO
	J = dP
	Q = I
	R = b7
a4:
	jI = m.G1
	if jI == 0 {
		goto a5
	}
	b9 = E
a6:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(f == 10) != 0 {
		goto a7
	}
a8:
	jL = m.G1
	jM = m.G1
	if jM != 0 {
		goto a9
	}
	bb = base.B2i32(C == 0)
ba:
	if bb != 0 {
		goto bb
	}
	dQ = 1
bc:
	if dQ != 0 {
		goto bd
	}
be:
	jP = m.G1
	jQ = m.G1
	if jQ != 0 {
		goto bf
	}
	bc = base.B2i32(g == 0)
bg:
	if bc != 0 {
		goto bh
	}
	dR = 1
bi:
	if dR != 0 {
		goto bj
	}
bk:
	jT = m.G1
	if jT == 0 {
		goto bl
	}
	bd = bc
bm:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(f == 13) != 0 {
		goto bn
	}
	w = P
bo:
	jY = m.G1
	if jY == 0 {
		goto bp
	}
	dT = bd
	ca = w
	dU = J
	dV = y
	cb = Q
	dW = R
	dX = B
	dY = g
	dZ = h
	goto F
O:
	bk = 0
	eH = m.G1
	if eH == 2 {
		goto bq
	}
	bl = d
br:
	eO = m.G1
	if eO == 2 {
		goto bs
	}
	cm = bk
bt:
	eV = m.G1
	if eV == 0 {
		goto bu
	}
	aA = bl
bv:
	eY = m.G1
	cs = 0
	if base.B2i32(eY == cs)|base.B2i32(cm == cs) != 0 {
		goto bw
	}
	ct = aA
bx:
	e1 = m.G1
	if e1 == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cw = 1
	fc = m.G1
	if fc == cw {
		i = x
		j = Z
		k = aa
		l = Y
		n = c
		o = az
		p = K
		q = L
		r = W
		s = X
		t = cw
		goto a
	}
	h = cv
	goto P
bq:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	bl = eN
	goto br
bz:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	cu = 4
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + cu
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = aA
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + cu
	cv = 0
	goto j
bs:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	cm = eU
	goto bt
bu:
	cn = *(*int32)(unsafe.Add(a, uint32(bl+128)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 2 <= uint32(co) {
		goto bA
	}
	cp = bk
bB:
	cq = *(*int32)(unsafe.Add(a, uint32(cn+4)))
	if 2 <= uint32(cq) {
		goto bC
	}
	cr = bk
bD:
	aA = cp + cr
	goto bv
bA:
	eW = *(*int32)(unsafe.Add(a, uint32(co+4)))
	cp = eW
	goto bB
bC:
	eX = *(*int32)(unsafe.Add(a, uint32(cq+4)))
	cr = eX
	goto bD
bw:
	m.StepsLeft = b - 1
	eZ = Fn10009(m, aA)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto bz
	}
	ct = eZ
	goto bx
by:
	cv = ct
	goto j
Q:
	fe = *(*int32)(unsafe.Add(a, uint32(d)+128))
	bm = *(*int32)(unsafe.Add(a, uint32(fe)))
	cx = 0
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(d)+241)))
	if Z != 0 {
		goto bE
	}
	bn = cx
bF:
	cy = 0
	N = base.B2i32(bn != cy) + base.B2i32(C != cy)
	aB = base.B2i32(ff&1 == cx)
	D = bm
	g = bn
	goto R
bE:
	fg = *(*int32)(unsafe.Add(a, uint32(bm)))
	fh = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(fg+fh<<2-4)))
	bn = fi
	goto bF
S:
	if aB != 0 {
		cz = aB
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 25197034
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 14964
	aC = e - -64
	goto T
U:
	m.StepsLeft = b - 1
	Fn7802(m, d, 25397131, aC)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		i = x
		j = N
		k = aC
		l = Y
		n = c
		o = D
		p = K
		q = L
		r = g
		s = h
		t = 2
		goto a
	}
	goto V
X:
	cA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ab = cA
	aD = base.B2i32(N <= cA)
	goto Y
Z:
	if aD != 0 {
		bo = N
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ab
	aE = e + 48
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn7989(m, d, 25360960, aE)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		i = x
		j = aE
		k = ab
		l = aD
		n = c
		o = D
		p = K
		q = L
		r = g
		s = h
		t = 3
		goto a
	}
	goto ac
ad:
	fr = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bp = fr
	goto ah
af:
	cB = ab - bo
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cB
	cC = cB
	goto ag
ai:
	fu = *(*int32)(unsafe.Add(a, uint32(D)))
	cD = fu + bp<<2
	cE = cD
	cF = x
	cG = cD
	goto aj
al:
	cK = *(*int32)(unsafe.Add(a, uint32(S)+24))
	fw = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = int32(uint32(fw)>>8) & 127
	bq = cK
	aF = cL - 24
	H = cL
	goto am
an:
	switch aF {
	case 0, 1, 2, 3, 4, 5, 6:
		goto bG
	default:
	}
	cM = 25313373
	aG = H - 113
	switch aG {
	case 0:
		aI = cM
		aJ = aG
		goto f
	case 1:
		goto bH
	default:
	}
	br = cM
	bs = aG
	goto ao
bH:
	aI = 25308801
	aJ = aG
	goto f
bG:
	fy = *(*int32)(unsafe.Add(a, uint32(bq)+28))
	bD = aF
	bE = fy
	goto ax
ap:
	bt = 0
	fA = m.G1
	if fA == 2 {
		goto bI
	}
	cO = bt
	cP = bt
bJ:
	fH = m.G1
	if fH == 2 {
		goto bK
	}
	cQ = bt
bL:
	fO = m.G1
	if fO == 0 {
		goto bM
	}
	aH = cO
	ae = cP
bN:
	fR = m.G1
	if fR == 0 {
		goto bO
	}
bP:
	fS = m.G1
	cS = 0
	if base.B2i32(fS == cS)|base.B2i32(cQ == cS) != 0 {
		goto bQ
	}
bR:
	fU = m.G1
	if fU == 0 {
		goto bS
	}
bT:
	fV = m.G1
	if fV == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f5 = m.G1
	if f5 == 1 {
		i = x
		j = ac
		k = S
		l = br
		n = c
		o = ad
		p = bs
		q = H
		r = g
		s = h
		t = 4
		goto a
	}
	cV = cU
	goto aq
bI:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 8
	fE = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(cN)))
	fG = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	cO = fG
	cP = fF
	goto bJ
bV:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = 0
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = ae
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = aH
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 8
	cU = 0
	goto k
bK:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	cQ = fN
	goto bL
bM:
	fP = m.G0
	cR = fP - 16
	m.G0 = cR
	m.StepsLeft = b - 1
	fQ = Fn7411(m, H)
	a = m.M
	b = m.StepsLeft
	aH = fQ
	ae = cR
	goto bN
bO:
	if aH != 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = H
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn5113(m, 25297502, ae)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto bV
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	m.G0 = ae + 16
	cU = aH
	goto k
ar:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aI
	aK = e + 32
	goto as
at:
	bu = 0
	f8 = m.G1
	if f8 == 2 {
		goto bW
	}
	aL = d
	aM = 25207382
	ag = aK
	cW = bu
	bv = bu
bX:
	gi = m.G1
	if gi == 2 {
		goto bY
	}
	aN = bu
bZ:
	gq = m.G1
	if gq == 0 {
		goto b0
	}
	ah = cW
b1:
	gs = m.G1
	cX = 0
	if base.B2i32(gs == cX)|base.B2i32(aN == cX) != 0 {
		goto b2
	}
	aO = aM
b3:
	gv = m.G1
	if gv == 0 {
		goto b4
	}
	ai = ag
	aP = bv
b5:
	gy = m.G1
	if ai != 0 {
		goto b6
	}
	cY = 1
b7:
	if cY != 0 {
		goto b8
	}
	by = ai
b9:
	gD = m.G1
	if gD == 0 {
		goto ca
	}
cb:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(aN == 2) != 0 {
		goto cc
	}
cd:
	gH = m.G1
	if gH == 0 {
		goto ce
	}
l:
	gR = m.G1
	if gR == 1 {
		i = x
		j = ac
		k = S
		l = aK
		n = c
		o = ad
		p = aJ
		q = H
		r = g
		s = h
		t = 5
		goto a
	}
	goto au
bW:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 20
	gc = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(af)))
	ge = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(af)+16))
	gh = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aL = gd
	aM = gh
	ag = ge
	cW = gf
	bv = gg
	goto bX
c:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = bC
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = bB
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 20
	goto l
bY:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	aN = gp
	goto bZ
b0:
	gr = m.G0
	bw = gr - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = ag
	ah = bw
	goto b1
b2:
	m.StepsLeft = b - 1
	gt = Fn9416(m, aM, ag)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		bz = aM
		bA = ag
		bB = bv
		bC = 0
		goto c
	}
	aO = gt
	goto b3
b4:
	m.StepsLeft = b - 1
	gw = Fn1368(m, aL)
	a = m.M
	b = m.StepsLeft
	gx = *(*int32)(unsafe.Add(a, _consts[26]))
	ai = gx
	aP = gw
	goto b5
b6:
	cY = gy
	goto b7
b8:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(aN == 1) != 0 {
		goto cf
	}
	bx = ai
cg:
	gC = m.G1
	if gC == 0 {
		goto ch
	}
ci:
	by = bx
	goto b9
cf:
	m.StepsLeft = b - 1
	gA = Fn9997(m, 25213286, 13)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	gB = m.G1
	if gB == cZ {
		bz = aO
		bA = ai
		bB = aP
		bC = cZ
		goto c
	}
	bx = gA
	goto cg
ch:
	*(*int32)(unsafe.Add(a, _consts[26])) = bx
	goto ci
ca:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aO
	goto cb
cc:
	c0 = 1
	m.StepsLeft = b - 1
	gF = Fn10885(m, aP, by, c0, ah)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == c0 {
		bz = aO
		bA = by
		bB = aP
		bC = 2
		goto c
	}
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn1319(m, aL)
	a = m.M
	b = m.StepsLeft
	m.G0 = ah + 16
	goto l
av:
	c1 = aK
	goto aw
ay:
	c2 = ad - 4
	if bE != -1 {
		goto cj
	}
	aQ = 0
ck:
	c3 = aQ + ac
	bF = *(*int32)(unsafe.Add(a, uint32(S)+28))
	if bF != 0 {
		ac = c3
		S = bF
		cH = aQ
		ad = c2
		cI = bD
		cJ = H
		goto ak
	}
	c4 = c3
	c5 = bF
	c6 = aQ
	c7 = c2
	goto az
cj:
	aQ = -4
	goto ck
aB:
	dc = *(*int32)(unsafe.Add(a, uint32(E)+24))
	gV = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = int32(uint32(gV) >> 8)
	de = dd & 127
	aR = dc
	bG = dd
	ak = de - 25
	O = de
	goto aC
aD:
	switch ak {
	case 0, 1, 2, 3, 4, 5:
		goto cl
	default:
	}
	df = 25313373
	aS = O - 113
	switch aS {
	case 0:
		aU = df
		aV = aS
		goto g
	case 1:
		goto cm
	default:
	}
	bH = df
	bI = aS
	goto aE
cm:
	aU = 25308801
	aV = aS
	goto g
cl:
	gX = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	bT = aR
	bU = bG
	B = gX
	goto aN
aF:
	bJ = 0
	gZ = m.G1
	if gZ == 2 {
		goto cn
	}
	dh = bJ
	di = bJ
co:
	g6 = m.G1
	if g6 == 2 {
		goto cp
	}
	dj = bJ
cq:
	hd = m.G1
	if hd == 0 {
		goto cr
	}
	aT = dh
	al = di
cs:
	hg = m.G1
	if hg == 0 {
		goto ct
	}
cu:
	hh = m.G1
	dl = 0
	if base.B2i32(hh == dl)|base.B2i32(dj == dl) != 0 {
		goto cv
	}
cw:
	hj = m.G1
	if hj == 0 {
		goto cx
	}
cy:
	hk = m.G1
	if hk == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hu = m.G1
	if hu == 1 {
		i = E
		j = F
		k = bH
		l = bI
		n = c
		o = I
		p = ak
		q = O
		r = g
		s = h
		t = 6
		goto a
	}
	do = dn
	goto aG
cn:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 8
	g3 = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(dg)))
	g5 = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	dh = g5
	di = g4
	goto co
cA:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = 0
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = al
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = aT
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 8
	dn = 0
	goto m
cp:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	dj = hc
	goto cq
cr:
	he = m.G0
	dk = he - 16
	m.G0 = dk
	m.StepsLeft = b - 1
	hf = Fn7411(m, O)
	a = m.M
	b = m.StepsLeft
	aT = hf
	al = dk
	goto cs
ct:
	if aT != 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = O
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn5113(m, 25297502, al)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		goto cA
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	m.G0 = al + 16
	dn = aT
	goto m
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aU
	aW = e + 16
	goto aI
aJ:
	bK = 0
	hx = m.G1
	if hx == 2 {
		goto cB
	}
	aX = d
	aY = 25207416
	an = aW
	dp = bK
	bL = bK
cC:
	hH = m.G1
	if hH == 2 {
		goto cD
	}
	aZ = bK
cE:
	hO = m.G1
	if hO == 0 {
		goto cF
	}
	ao = dp
cG:
	hQ = m.G1
	dq = 0
	if base.B2i32(hQ == dq)|base.B2i32(aZ == dq) != 0 {
		goto cH
	}
	a0 = aY
cI:
	hT = m.G1
	if hT == 0 {
		goto cJ
	}
	ap = an
	a1 = bL
cK:
	hW = m.G1
	if ap != 0 {
		goto cL
	}
	dr = 1
cM:
	if dr != 0 {
		goto cN
	}
	bO = ap
cO:
	h1 = m.G1
	if h1 == 0 {
		goto cP
	}
cQ:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(aZ == 2) != 0 {
		goto cR
	}
cS:
	h5 = m.G1
	if h5 == 0 {
		goto cT
	}
n:
	ig = m.G1
	if ig == 1 {
		i = E
		j = F
		k = aW
		l = aV
		n = c
		o = I
		p = ak
		q = O
		r = g
		s = h
		t = 7
		goto a
	}
	goto aK
cB:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 20
	hB = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = *(*int32)(unsafe.Add(a, uint32(am)))
	hD = *(*int32)(unsafe.Add(a, uint32(am)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(am)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(am)+16))
	hG = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aX = hC
	aY = hG
	an = hD
	dp = hE
	bL = hF
	goto cC
d:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = bS
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aX
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = bR
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 20
	goto n
cD:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	aZ = hN
	goto cE
cF:
	hP = m.G0
	bM = hP - 16
	m.G0 = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = an
	ao = bM
	goto cG
cH:
	m.StepsLeft = b - 1
	hR = Fn9416(m, aY, an)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		bP = aY
		bQ = an
		bR = bL
		bS = 0
		goto d
	}
	a0 = hR
	goto cI
cJ:
	m.StepsLeft = b - 1
	hU = Fn1368(m, aX)
	a = m.M
	b = m.StepsLeft
	hV = *(*int32)(unsafe.Add(a, _consts[26]))
	ap = hV
	a1 = hU
	goto cK
cL:
	dr = hW
	goto cM
cN:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(aZ == 1) != 0 {
		goto cU
	}
	bN = ap
cV:
	h0 = m.G1
	if h0 == 0 {
		goto cW
	}
cX:
	bO = bN
	goto cO
cU:
	m.StepsLeft = b - 1
	hY = Fn9997(m, 25213286, 13)
	a = m.M
	b = m.StepsLeft
	ds = 1
	hZ = m.G1
	if hZ == ds {
		bP = a0
		bQ = ap
		bR = a1
		bS = ds
		goto d
	}
	bN = hY
	goto cV
cW:
	*(*int32)(unsafe.Add(a, _consts[26])) = bN
	goto cX
cP:
	*(*int32)(unsafe.Add(a, uint32(ao))) = a0
	goto cQ
cR:
	dt = 1
	m.StepsLeft = b - 1
	h3 = Fn10885(m, a1, bO, dt, ao)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == dt {
		bP = a0
		bQ = bO
		bR = a1
		bS = 2
		goto d
	}
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn1319(m, aX)
	a = m.M
	b = m.StepsLeft
	m.G0 = ao + 16
	goto n
aL:
	du = *(*int32)(unsafe.Add(a, uint32(E)+24))
	ii = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = du
	dw = int32(uint32(ii) >> 8)
	dx = 0
	goto aM
aO:
	dy = bU & 127
	y = dy
	a2 = base.B2i32(uint32(dy-24) < 7)
	goto aP
aQ:
	if a2 != 0 {
		b5 = bT
		ba = a2
		goto a0
	}
	a3 = 25313373
	T = y - 113
	goto aR
aS:
	switch T {
	case 0:
		U = a3
		goto h
	case 1:
		goto cY
	default:
	}
	goto aT
cY:
	U = 25308801
	goto h
aU:
	bV = 0
	in = m.G1
	if in == 2 {
		goto cZ
	}
	dA = bV
	dB = bV
c0:
	iu = m.G1
	if iu == 2 {
		goto c1
	}
	dC = bV
c2:
	iB = m.G1
	if iB == 0 {
		goto c3
	}
	a4 = dA
	ar = dB
c4:
	iE = m.G1
	if iE == 0 {
		goto c5
	}
c6:
	iF = m.G1
	dE = 0
	if base.B2i32(iF == dE)|base.B2i32(dC == dE) != 0 {
		goto c7
	}
c8:
	iH = m.G1
	if iH == 0 {
		goto c9
	}
da:
	iI = m.G1
	if iI == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iS = m.G1
	if iS == 1 {
		i = E
		j = F
		k = a3
		l = y
		n = c
		o = I
		p = T
		q = B
		r = g
		s = h
		t = 8
		goto a
	}
	dH = dG
	goto aV
cZ:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 8
	ir = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(ir)))
	is = *(*int32)(unsafe.Add(a, uint32(dz)))
	it = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	dA = it
	dB = is
	goto c0
dc:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = 0
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = ar
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = a4
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 8
	dG = 0
	goto o
c1:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	dC = iA
	goto c2
c3:
	iC = m.G0
	dD = iC - 16
	m.G0 = dD
	m.StepsLeft = b - 1
	iD = Fn7411(m, y)
	a = m.M
	b = m.StepsLeft
	a4 = iD
	ar = dD
	goto c4
c5:
	if a4 != 0 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = y
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn5113(m, 25297502, ar)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		goto dc
	}
	goto c8
c9:
	base.Wasm_trap_unreachable()
	for {
	}
db:
	m.G0 = ar + 16
	dG = a4
	goto o
aW:
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	goto aX
aY:
	bW = 0
	iV = m.G1
	if iV == 2 {
		goto dd
	}
	a5 = d
	a6 = 25207382
	at = e
	dI = bW
	bX = bW
de:
	i5 = m.G1
	if i5 == 2 {
		goto df
	}
	a7 = bW
dg:
	jc = m.G1
	if jc == 0 {
		goto dh
	}
	au = dI
di:
	je = m.G1
	dJ = 0
	if base.B2i32(je == dJ)|base.B2i32(a7 == dJ) != 0 {
		goto dj
	}
	a8 = a6
dk:
	jh = m.G1
	if jh == 0 {
		goto dl
	}
	av = at
	a9 = bX
dm:
	jk = m.G1
	if av != 0 {
		goto dn
	}
	dK = 1
do:
	if dK != 0 {
		goto dp
	}
	b0 = av
dq:
	jp = m.G1
	if jp == 0 {
		goto dr
	}
ds:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(a7 == 2) != 0 {
		goto dt
	}
du:
	jt = m.G1
	if jt == 0 {
		goto dv
	}
p:
	jD = m.G1
	if jD == 1 {
		i = E
		j = F
		k = U
		l = y
		n = c
		o = I
		p = T
		q = B
		r = g
		s = h
		t = 9
		goto a
	}
	goto aZ
dd:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 20
	iZ = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i0 = *(*int32)(unsafe.Add(a, uint32(as)))
	i1 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	i3 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	i4 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	a5 = i0
	a6 = i4
	at = i1
	dI = i2
	bX = i3
	goto de
e:
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = b4
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 4
	jz = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = b3
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 20
	goto p
df:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 4
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	a7 = jb
	goto dg
dh:
	jd = m.G0
	bY = jd - 16
	m.G0 = bY
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = at
	au = bY
	goto di
dj:
	m.StepsLeft = b - 1
	jf = Fn9416(m, a6, at)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		b1 = a6
		b2 = at
		b3 = bX
		b4 = 0
		goto e
	}
	a8 = jf
	goto dk
dl:
	m.StepsLeft = b - 1
	ji = Fn1368(m, a5)
	a = m.M
	b = m.StepsLeft
	jj = *(*int32)(unsafe.Add(a, _consts[26]))
	av = jj
	a9 = ji
	goto dm
dn:
	dK = jk
	goto do
dp:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(a7 == 1) != 0 {
		goto dw
	}
	bZ = av
dx:
	jo = m.G1
	if jo == 0 {
		goto dy
	}
dz:
	b0 = bZ
	goto dq
dw:
	m.StepsLeft = b - 1
	jm = Fn9997(m, 25213286, 13)
	a = m.M
	b = m.StepsLeft
	dL = 1
	jn = m.G1
	if jn == dL {
		b1 = a8
		b2 = av
		b3 = a9
		b4 = dL
		goto e
	}
	bZ = jm
	goto dx
dy:
	*(*int32)(unsafe.Add(a, _consts[26])) = bZ
	goto dz
dr:
	*(*int32)(unsafe.Add(a, uint32(au))) = a8
	goto ds
dt:
	dM = 1
	m.StepsLeft = b - 1
	jr = Fn10885(m, a9, b0, dM, au)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == dM {
		b1 = a8
		b2 = b0
		b3 = a9
		b4 = 2
		goto e
	}
	goto du
dv:
	m.StepsLeft = b - 1
	Fn1319(m, a5)
	a = m.M
	b = m.StepsLeft
	m.G0 = au + 16
	goto p
a1:
	dN = *(*int32)(unsafe.Add(a, uint32(b5)+28))
	jG = base.B2i32(dN != -1)
	if dN != -1 {
		b6 = jG
		b7 = ba
		goto i
	}
	P = F
	J = I
	Q = I + 4
	R = ba
	goto a4
a2:
	dO = F + 4
	dP = F
	goto a3
a5:
	*(*int32)(unsafe.Add(a, uint32(J))) = B
	b8 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if b8 != 0 {
		E = b8
		F = P
		c8 = J
		c9 = y
		I = Q
		da = R
		db = B
		goto aA
	}
	b9 = b8
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn1312(m, d, h)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		i = b9
		j = P
		k = J
		l = y
		n = c
		o = Q
		p = R
		q = B
		r = g
		s = h
		t = 10
		goto a
	}
	goto a8
a9:
	bb = b9
	goto ba
bb:
	dQ = jL
	goto bc
bd:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(f == 11) != 0 {
		goto dA
	}
dB:
	goto be
dA:
	m.StepsLeft = b - 1
	Fn1312(m, d, C)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		i = bb
		j = P
		k = J
		l = y
		n = c
		o = Q
		p = R
		q = B
		r = g
		s = h
		t = 11
		goto a
	}
	goto dB
bf:
	bc = bb
	goto bg
bh:
	dR = jP
	goto bi
bj:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(f == 12) != 0 {
		goto dC
	}
dD:
	goto bk
dC:
	m.StepsLeft = b - 1
	Fn1312(m, d, g)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		i = bc
		j = P
		k = J
		l = y
		n = c
		o = Q
		p = R
		q = B
		r = g
		s = h
		t = 12
		goto a
	}
	goto dD
bl:
	jU = *(*int32)(unsafe.Add(a, uint32(d)+204))
	bd = jU
	goto bm
bn:
	m.StepsLeft = b - 1
	jW = Fn7413(m, bd, 49, 28, 4)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		i = bd
		j = P
		k = J
		l = y
		n = c
		o = Q
		p = R
		q = B
		r = g
		s = h
		t = 13
		goto a
	}
	w = jW
	goto bo
bp:
	d2 = 0
	*(*int64)(unsafe.Add(a, uint32(w+4))) = d2
	*(*int64)(unsafe.Add(a, uint32(w+12))) = d2
	*(*int32)(unsafe.Add(a, uint32(w+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(w))) = 12544
	kl = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = km
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	dS = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = dS
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = dS + 1
	jZ = *(*int32)(unsafe.Add(a, uint32(w)))
	j0 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(w))) = jZ&32767 | j0<<15
	goto b
G:
	if C == 0 {
		goto b
	}
	if C != 3777 {
		j2 = *(*int32)(unsafe.Add(a, uint32(d)+204))
		cc = j2
		goto H
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(cb)
	goto b
I:
	m.StepsLeft = b - 1
	j4 = Fn7413(m, cc, 49, 28, 4)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		i = cc
		j = ca
		k = dU
		l = dV
		n = c
		o = cb
		p = dW
		q = dX
		r = dY
		s = dZ
		t = 14
		goto a
	}
	z = j4
	goto J
K:
	d3 = 0
	*(*int64)(unsafe.Add(a, uint32(z+4))) = d3
	*(*int64)(unsafe.Add(a, uint32(z+12))) = d3
	*(*int32)(unsafe.Add(a, uint32(z+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(z))) = 12544
	kn = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = ko
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = z
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = d0
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = d0 + 1
	j7 = *(*int32)(unsafe.Add(a, uint32(z)))
	j8 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j7&32767 | j8<<15
	goto b
L:
	m.G0 = e + 80
	m.StepsLeft = b
	return c
}
func Fn2114(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, em, en, eo, ep, eq, B, er, es, et, eu, ev, ew, ex, ey, c int32
	var Y, bm, bn, aH, cv, Z, aa, ez, eA, eB, eC, eD, eE, eF, f, eG int32
	var eH, P, eI, cw, ab, aI, eJ, cx, cy, cz, eK, eL, cA, ac, eM, eN int32
	var eO, eP, eQ, ad, eR, eS, eT, eU, eV, g, cB, cC, cD, cE, eW, eX int32
	var eY, eZ, e0, e1, e2, bo, e3, aJ, aK, J, bp, cF, e4, cG, bq, e5 int32
	var ae, aL, af, Q, e6, br, bs, ag, e7, cH, e8, e9, ah, fa, cI, cJ int32
	var cK, aM, fb, cL, bt, fc, fd, cM, fe, bu, ff, cN, cO, cP, cQ, fg int32
	var fh, fi, fj, fk, fl, ai, fm, fn, fo, bv, fp, cR, cS, cT, bw, fq int32
	var bx, by, aN, fr, fs, cU, ft, aO, fu, fv, aP, cV, aQ, cW, aj, aR int32
	var ak, al, aS, fw, aT, fx, fy, aU, fz, aV, aW, fA, cX, fB, fC, aX int32
	var fD, R, cY, cZ, fE, C, fF, aY, fG, fH, c0, bz, fI, bA, fJ, fK int32
	var fL, fM, bB, bC, bD, bE, bF, bG, fN, c1, fO, fP, fQ, fR, fS, c2 int32
	var fT, fU, bH, aZ, fV, fW, fX, fY, fZ, f0, f1, c3, f2, f3, c4, f4 int32
	var c5, f5, f6, f7, f8, f9, ga, gb, gc, c6, gd, ge, gf, gg, gh, c7 int32
	var c8, c9, da, db, dc, y, bI, dd, de, s, df, t, gi, dg, dh, di int32
	var gj, e, h, am, K, gk, dj, dk, gl, gm, i, a0, gn, gp, dl, dm int32
	var gq, gr, S, gs, bJ, gt, gu, gv, gw, gx, bK, gy, gz, gA, bL, dn int32
	var bM, gB, gC, gD, gE, gF, gG, gH, a1, gI, gJ, an, a2, bN, gK, do int32
	var dp, gL, gM, ao, gN, a3, gO, bO, bP, gP, dq, gQ, gR, L, gS, gT int32
	var gU, gV, gW, bQ, gX, bR, bS, bT, gY, gZ, g0, g1, g2, g3, bU, g4 int32
	var g5, g6, dr, g7, a4, g8, g9, ap, ha, hb, hc, bV, hd, N, aq, ar int32
	var he, hf, hg, as, at, hh, hi, hj, bW, hk, au, bX, bY, hl, bZ, hm int32
	var ds, hn, ho, a5, hp, T, dt, du, hq, D, hr, a6, hs, ht, dv, b0 int32
	var hu, b1, hv, hw, hx, hy, b2, b3, b4, b5, b6, hz, dw, hA, hB, hC int32
	var hD, hE, dx, hF, hG, b7, a7, hH, hI, hJ, hK, hL, hM, hN, dy, hO int32
	var hP, dz, hQ, dA, hR, hS, hT, hU, hV, hW, hX, hY, dB, hZ, h0, h1 int32
	var h2, h3, b8, a8, dC, dD, b9, ca, cb, h4, h5, h6, a9, ba, h7, h8 int32
	var h9, dE, u, E, av, aw, v, w, z, ia, bb, ib, cc, ic, id, ax int32
	var ay, U, ie, dF, ig, ih, ii, dG, cd, ij, ik, dH, O, il, dI, az int32
	var dJ, im, dK, in, io, bc, ip, V, dL, dM, iq, F, ir, bd, is, it int32
	var dN, ce, iu, cf, iv, iw, ix, iy, cg, ch, ci, cj, ck, cl, iz, dO int32
	var iA, iB, iC, iD, iE, dP, iF, iG, cm, be, iH, iI, iJ, iK, iL, iM int32
	var iN, dQ, iO, iP, dR, iQ, dS, iR, iS, iT, iU, iV, iW, iX, iY, dT int32
	var iZ, i0, i1, i2, i3, W, X, cn, bf, bg, bh, i4, dU, dV, dW, dX int32
	var dY, dZ, d0, d1, i5, aA, bi, bj, aB, aC, aD, aE, i6, i7, i8, aF int32
	var i9, d2, d3, co, d4, x, cp, cq, d5, d6, ja, bk, jb, d7, jc, jd int32
	var cr, je, d8, aG, d9, A, jf, cs, jg, ea, jh, ct, ji, jj, jk, jl int32
	var eb, ec, ed, ee, ef, jm, eg, jn, jo, jp, jq, jr, eh, js, jt, cu int32
	var bl, ju, jv, jw, jx, jy, jz, jA, ei, jB, jC, ej, jD, ek, jE, jF int32
	var jG, jH, jI, jJ, jK, jL, el, jM, jN, jO, jP, jQ, d, jR, G, jS int32
	var j, k, l, n, o, p, q, r, jT, jU, jV, jW, jX, jY, H, jZ int32
	var j0, j1 int32
	var j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg int64
	_, _, _, _, _, _, _, _ = fB, fI, hn, hu, in, iu, jc, jh
	I = 0
	em = m.G1
	if em == 2 {
		goto n
	}
	c = l0
	Y = l1
	bm = I
	bn = I
	aH = I
	cv = I
	Z = I
	aa = I
o:
	ez = m.G1
	if ez == 2 {
		goto p
	}
	f = I
q:
	eG = m.G1
	if eG == 0 {
		goto r
	}
	P = cv
s:
	eI = m.G1
	if eI == 0 {
		goto t
	}
	ab = bm
	aI = bn
u:
	eJ = m.G1
	if eJ|aI == 0 {
		goto v
	}
	eL = m.G1
	cA = 0
	if base.B2i32(eL == cA)|base.B2i32(f == cA) != 0 {
		goto w
	}
	cR = ab
x:
	cS = aI
	cT = aH
	bw = cR
y:
	fq = m.G1
	if fq == 0 {
		goto z
	}
A:
	bx = bw
	by = cS
	aN = cT
B:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	aO = by
D:
	fu = m.G1
	fv = m.G1
	if fv != 0 {
		goto E
	}
	aP = base.B2i32(aO < 0)
F:
	if aP != 0 {
		goto G
	}
	cV = 1
H:
	if cV != 0 {
		goto I
	}
	co = Y
	d4 = aP
	x = aO
	cp = aN
	cq = P
	d5 = Z
	d6 = aa
J:
	ja = m.G1
	if ja == 0 {
		goto K
	}
	eb = co
	ec = d4
	ed = cp
	ee = cq
	ef = d5
L:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(f == 11) != 0 {
		goto M
	}
N:
	jQ = m.G1
	if jQ == 0 {
		goto O
	}
	d = x
a:
	jR = m.G1
	if jR == 0 {
		goto P
	}
	G = d
c:
	jS = m.G1
	if jS == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 32
	eq = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	es = *(*int32)(unsafe.Add(a, uint32(B)+8))
	et = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(B)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(B)+24))
	ex = *(*int32)(unsafe.Add(a, uint32(B)+28))
	ey = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = er
	Y = ey
	bm = es
	bn = et
	aH = eu
	cv = ev
	Z = ew
	aa = ex
	goto o
b:
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = r
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 4
	jY = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = q
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 32
	m.StepsLeft = b
	return 0
p:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	f = eF
	goto q
r:
	eH = *(*int32)(unsafe.Add(a, uint32(c)+92))
	P = eH
	goto s
t:
	if P != 0 {
		bx = bm
		by = bn
		aN = aH
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 128
	cw = *(*int32)(unsafe.Add(a, _consts[32]))
	ab = cw
	aI = base.B2i32(cw == 0)
	goto u
v:
	cx = base.I32_ctz(ab)
	cy = base.I32_rotl(int32(-2), cx)
	*(*int32)(unsafe.Add(a, _consts[32])) = cy & ab
	cz = cx << 12
	eK = *(*int32)(unsafe.Add(a, _consts[33]))
	cS = cz
	cT = cy
	bw = cz + eK
	goto y
w:
	ac = 0
	eM = m.G1
	if eM == 2 {
		goto R
	}
	g = 28484596
	cB = ac
	cC = ac
	cD = ac
	cE = ac
S:
	eW = m.G1
	if eW == 2 {
		goto T
	}
	bo = ac
U:
	e3 = m.G1
	if e3 == 0 {
		goto V
	}
	ae = cB
	aL = cC
	af = cD
	Q = cE
W:
	e6 = m.G1
	if e6 == 0 {
		goto X
	}
	bs = ae
	ag = aL
Y:
	e7 = m.G1
	cH = 0
	if base.B2i32(e7 == cH)|base.B2i32(bo == cH) != 0 {
		goto Z
	}
	ah = bs
aa:
	fa = m.G1
	if fa == 0 {
		goto ab
	}
	cI = af
ac:
	cJ = ah
	cK = ag
	aM = cI
ad:
	fb = m.G1
	if fb == 0 {
		goto ae
	}
	bt = cJ
af:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(bo == 1) != 0 {
		goto ag
	}
	bu = bt
ah:
	ff = m.G1
	if ff == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fp = m.G1
	if fp == 1 {
		j = Y
		k = ab
		l = aI
		n = aH
		o = P
		p = Z
		q = aa
		r = 0
		goto b
	}
	cR = bv
	goto x
R:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 20
	eQ = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(ad)))
	eS = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	g = eR
	cB = eV
	cC = eS
	cD = eT
	cE = eU
	goto S
h:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = cQ
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = g
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = Q
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 20
	bv = 0
	goto f
T:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	bo = e2
	goto U
V:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aJ != aK {
		goto aj
	}
	bq = aJ
ak:
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ae = bq
	aL = base.B2i32(e5 != bq)
	af = aK
	Q = aJ
	goto W
aj:
	J = aJ
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if bp != 0 {
		goto am
	}
	cG = J + 8
	if aK != cG {
		J = cG
		goto al
	}
	bq = aK
	goto ak
am:
	cF = base.I32_ctz(bp)
	*(*int32)(unsafe.Add(a, uint32(J))) = base.I32_rotl(int32(-2), cF) & bp
	e4 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	j2 = *(*int64)(unsafe.Add(a, uint32(g)))
	j3 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(g))) = j3
	*(*int64)(unsafe.Add(a, uint32(J))) = j2
	bv = e4 + cF<<12
	goto f
X:
	if aL != 0 {
		cJ = ae
		cK = aL
		aM = af
		goto ad
	}
	if ae == Q {
		goto an
	}
	br = int32(uint32(ae-Q) >> 2)
ao:
	bs = br
	ag = br << 3
	goto Y
an:
	br = 8
	goto ao
Z:
	m.StepsLeft = b - 1
	e8 = Fn5844(m, Q, ag)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		cN = bs
		cO = ag
		cP = af
		cQ = 0
		goto h
	}
	ah = e8
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ah + ag
	cI = af - Q + ah
	goto ac
ae:
	cL = aM + 8
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cL
	j4 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = j4
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967294
	bt = cL
	goto af
ag:
	m.StepsLeft = b - 1
	fd = Fn5822(m, 131072)
	a = m.M
	b = m.StepsLeft
	cM = 1
	fe = m.G1
	if fe == cM {
		cN = bt
		cO = cK
		cP = aM
		cQ = cM
		goto h
	}
	bu = fd
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bu
	bv = bu
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bw
	goto A
C:
	m.StepsLeft = b - 1
	fs = Fn2115(m, c)
	a = m.M
	b = m.StepsLeft
	cU = 1
	ft = m.G1
	if ft == cU {
		j = Y
		k = bx
		l = by
		n = aN
		o = P
		p = Z
		q = aa
		r = cU
		goto b
	}
	aO = fs
	goto D
E:
	aP = bx
	goto F
G:
	cV = fu
	goto H
I:
	aQ = Y
	cW = aP
	aj = aO
	aR = aN
	ak = P
	al = Z
	aS = aa
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = m.G1
	if fw != 0 {
		goto aq
	}
	aT = base.B2i32(aj == 1)
ar:
	fx = m.G1
	if fx == 0 {
		goto as
	}
	aU = aT
at:
	fz = m.G1
	if fz == 0 {
		goto au
	}
	bB = aQ
	bC = aU
	bD = aj
	bE = aR
	bF = ak
	bG = al
av:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 2) != 0 {
		goto aw
	}
ax:
	gh = m.G1
	if gh == 0 {
		goto ay
	}
	c7 = bB
	c8 = bC
	c9 = bD
	da = bE
	db = bF
	dc = bG
az:
	y = c7
	bI = c8
	dd = c9
	de = da
	s = db
	df = dc
	t = aS
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = m.G1
	if gi == 0 {
		goto aB
	}
	e = bI
	h = dd
	am = de
	K = df
aC:
	gk = m.G1
	if gk == 0 {
		goto aD
	}
	i = am
	a0 = K
aE:
	gn = m.G1
	if gn == 0 {
		goto aF
	}
	S = a0
aG:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(f == 3) != 0 {
		goto aH
	}
	a4 = i
aI:
	g8 = m.G1
	if g8 == 0 {
		goto aJ
	}
	ap = t
aK:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(f == 4) != 0 {
		goto aL
	}
	bV = a4
aM:
	hd = m.G1
	if hd == 0 {
		goto aN
	}
	N = bV
	aq = S
	ar = ap
d:
	he = m.G1
	if he == 0 {
		goto aO
	}
	as = aq
	at = ar
aP:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(f == 5) != 0 {
		goto aQ
	}
	bW = N
aR:
	hk = m.G1
	if hk == 0 {
		goto aS
	}
	au = bW
	bX = as
	bY = at
aT:
	hl = m.G1
	if hl == 0 {
		goto aU
	}
	b2 = y
	b3 = e
	b4 = h
	b5 = s
	b6 = bX
aV:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(f == 6) != 0 {
		goto aW
	}
aX:
	h3 = m.G1
	if h3 == 0 {
		goto aY
	}
	b8 = b2
	a8 = b3
	dC = b4
	dD = au
	b9 = b5
	ca = b6
	cb = bY
aZ:
	h4 = m.G1
	if h4 == 0 {
		goto a0
	}
	a9 = dC
	ba = dD
a1:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(f == 7) != 0 {
		goto a2
	}
	dE = a9
a3:
	u = b8
	E = a8
	av = dE
	aw = ba
	v = b9
	w = ca
	z = cb
e:
	ia = m.G1
	if ia == 0 {
		goto a4
	}
	ax = E
	ay = av
	U = aw
a5:
	ie = m.G1
	if ay != 0 {
		goto a6
	}
	dF = 1
a7:
	if dF != 0 {
		goto a8
	}
	cd = ay
a9:
	ij = m.G1
	if ij == 0 {
		goto ba
	}
	O = ax
bb:
	il = m.G1
	if il == 0 {
		goto bc
	}
	cg = u
	ch = O
	ci = cd
	cj = U
	ck = v
	cl = w
bd:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(f == 9) != 0 {
		goto be
	}
bf:
	i3 = m.G1
	if i3 == 0 {
		goto bg
	}
	W = cg
	X = ch
	cn = ci
	bf = cj
	bg = ck
	bh = cl
i:
	i4 = m.G1
	if i4 == 0 {
		goto bh
	}
	dV = cn
bi:
	dW = W
	dX = X
	dY = dV
	dZ = bf
	d0 = bg
	d1 = bh
bj:
	i5 = m.G1
	if i5 == 0 {
		goto bk
	}
	aA = dW
	bi = dX
	bj = dY
	aB = dZ
	aC = d0
	aD = d1
	aE = z
j:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(f == 10) != 0 {
		goto bl
	}
	aF = bj
bm:
	i9 = m.G1
	if i9 == 0 {
		goto bn
	}
	d3 = bi
bo:
	co = aA
	d4 = d3
	x = aF
	cp = aB
	cq = aC
	d5 = aD
	d6 = aE
	goto J
aq:
	aT = cW
	goto ar
as:
	if aT != 0 {
		aA = aQ
		bi = aT
		bj = aj
		aB = aR
		aC = ak
		aD = al
		aE = aS
		goto j
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aU = fy
	goto at
au:
	if aU != 0 {
		c7 = aQ
		c8 = aU
		c9 = aj
		da = aR
		db = ak
		dc = al
		goto az
	}
	aV = 0
	if ak != 0 {
		G = aV
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if aW == 0 {
		G = aV
		goto c
	}
	fA = *(*int32)(unsafe.Add(a, _consts[33]))
	cX = aW - fA
	if uint32(cX) <= 131071 {
		goto bp
	}
	aX = *(*int32)(unsafe.Add(a, _consts[34]))
	fD = *(*int32)(unsafe.Add(a, _consts[35]))
	R = fD
	cY = aV
	cZ = al
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = base.B2i32(R == aX)
	if R == aX {
		goto br
	}
	C = R - 8
	fF = *(*int32)(unsafe.Add(a, uint32(R-4)))
	aY = aW - fF
	fG = base.B2i32(131071 < uint32(aY))
	if 131071 < uint32(aY) {
		R = C
		cY = aY
		cZ = fG
		goto bq
	}
	fH = *(*int32)(unsafe.Add(a, uint32(C)))
	c0 = int32(int64(fH) | int64(int32(1)<<(uint(int32(uint32(aY)>>12))%32)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c0
	bz = 0
	if aX == C {
		d = bz
		goto a
	}
	if c0 != -1 {
		d = bz
		goto a
	}
	fI = 28484596
	bA = *(*int32)(unsafe.Add(a, _consts[34]))
	fJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if fJ == -1 {
		goto bs
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(bA)))
	j7 = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(bA))) = j7
	*(*int64)(unsafe.Add(a, uint32(C))) = j6
bt:
	d = bz
	goto a
bp:
	fB = 28484596
	fC = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = int32(int64(fC) | int64(int32(1)<<(uint(int32(uint32(cX)>>12))%32)))
	d = aV
	goto a
br:
	bB = aW
	bC = R
	bD = cY
	bE = aX
	bF = fE
	bG = cZ
	goto av
bs:
	fK = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = fK - 8
	fL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	Fn5750(m, fL)
	a = m.M
	b = m.StepsLeft
	fM = *(*int32)(unsafe.Add(a, _consts[35]))
	j5 = *(*int64)(unsafe.Add(a, uint32(fM)))
	*(*int64)(unsafe.Add(a, uint32(C))) = j5
	goto bt
aw:
	c1 = 0
	fO = m.G1
	if fO == 2 {
		goto bu
	}
	bH = 25330095
	aZ = c1
bv:
	fV = m.G1
	if fV == 2 {
		goto bw
	}
	c3 = c1
bx:
	f2 = m.G1
	if f2 == 0 {
		goto by
	}
bz:
	f4 = m.G1
	c5 = 0
	if base.B2i32(f4 == c5)|base.B2i32(c3 == c5) != 0 {
		goto bA
	}
bB:
	f6 = m.G1
	if f6 == 0 {
		goto bC
	}
bD:
	gg = m.G1
	if gg == 1 {
		j = bB
		k = bC
		l = bD
		n = bE
		o = bF
		p = bG
		q = aS
		r = 2
		goto b
	}
	goto ax
bu:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 8
	fS = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(c2)))
	fU = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	bH = fT
	aZ = fU
	goto bv
bE:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = 0
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = bH
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = aZ
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 8
	goto bD
bw:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	c3 = f1
	goto bx
by:
	f3 = m.G0
	c4 = f3 - 16
	m.G0 = c4
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = aZ
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn5111(m, bH, aZ)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		goto bE
	}
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dh = dg + bI<<4
	di = dh - 12
	gj = *(*int32)(unsafe.Add(a, uint32(di)))
	e = dh
	h = di
	am = dg
	K = gj
	goto aC
aD:
	switch K {
	case 0:
		b8 = y
		a8 = e
		dC = h
		dD = am
		b9 = s
		ca = K
		cb = t
		goto aZ
	case 1:
		goto bF
	case 2:
	case 3:
		au = am
		bX = K
		bY = t
		goto aT
	default:
		u = y
		E = e
		av = h
		aw = am
		v = s
		w = K
		z = t
		goto e
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
	gm = *(*int32)(unsafe.Add(a, uint32(e-4)))
	i = gm
	a0 = base.B2i32(gl&2 == 0)
	goto aE
bF:
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	dj = e - 4
	dk = *(*int32)(unsafe.Add(a, uint32(c)+356))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	u = y
	E = e
	av = dj
	aw = dk
	v = s
	w = K
	z = t
	goto e
aF:
	if a0 != 0 {
		N = i
		aq = a0
		ar = t
		goto d
	}
	gp = base.B2i32(i == 0)
	if i == 0 {
		N = i
		aq = gp
		ar = t
		goto d
	}
	dl = i & 3
	if dl != 0 {
		N = i
		aq = dl
		ar = t
		goto d
	}
	dm = *(*int32)(unsafe.Add(a, uint32(i)))
	gq = base.B2i32(dm&31 != 5)
	if dm&31 != 5 {
		N = i
		aq = gq
		ar = t
		goto d
	}
	gr = *(*int32)(unsafe.Add(a, uint32(e-8)))
	S = gr
	goto aG
aH:
	bJ = 0
	gt = m.G1
	if gt == 2 {
		goto bG
	}
	bL = i
	dn = bJ
	bM = bJ
bH:
	gB = m.G1
	if gB == 2 {
		goto bI
	}
	a1 = bJ
bJ:
	gI = m.G1
	if gI == 0 {
		goto bK
	}
	a2 = bL
	bN = dn
bL:
	gK = m.G1
	do = 0
	if base.B2i32(gK == do)|base.B2i32(a1 == do) != 0 {
		goto bM
	}
	ao = a2
bN:
	gN = m.G1
	if gN != 0 {
		goto bO
	}
	a3 = base.B2i32(ao&1 == 0)
bP:
	gO = m.G1
	if gO == 0 {
		goto bQ
	}
	bP = ao
bR:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(a1 == 1) != 0 {
		goto bS
	}
bT:
	gR = m.G1
	if gR == 0 {
		goto bU
	}
	L = bP
bV:
	gS = m.G1
	if gS == 0 {
		goto bW
	}
bX:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(a1 == 2) != 0 {
		goto bY
	}
bZ:
	gW = m.G1
	if gW == 0 {
		goto b0
	}
	bQ = L
k:
	gX = m.G1
	if gX == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g7 = m.G1
	if g7 == 1 {
		j = y
		k = e
		l = h
		n = i
		o = s
		p = S
		q = t
		r = 3
		goto b
	}
	a4 = dr
	goto aI
bG:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 12
	gx = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(bK)))
	gz = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	bL = gy
	dn = gA
	bM = gz
	goto bH
g:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = bT
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bR
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bS
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 12
	dr = 0
	goto l
bI:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	a1 = gH
	goto bJ
bK:
	gJ = m.G0
	an = gJ - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	a2 = an + 8 | 1
	bN = an
	goto bL
bM:
	dp = 1
	m.StepsLeft = b - 1
	gL = Fn9502(m, 28477080, a2, dp)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == dp {
		bR = a2
		bS = bM
		bT = 0
		goto g
	}
	ao = gL
	goto bN
bO:
	a3 = bM
	goto bP
bQ:
	if a3 != 0 {
		L = ao
		goto bV
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ao&-2)))
	if bO&255 == 14 {
		bQ = bO
		goto k
	}
	bP = bO
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn5113(m, 25237102, 0)
	a = m.M
	b = m.StepsLeft
	dq = 1
	gQ = m.G1
	if gQ == dq {
		bR = bP
		bS = a3
		bT = dq
		goto g
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	if L == 0 {
		goto m
	}
	if L&2 != 0 {
		goto m
	}
	gT = *(*int32)(unsafe.Add(a, uint32(L)))
	if gT&31 == 20 {
		bQ = L
		goto k
	}
m:
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn5113(m, 25237102, 0)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		bR = L
		bS = a3
		bT = 2
		goto g
	}
	goto bZ
b0:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	m.G0 = bN + 16
	dr = bQ
	goto l
aJ:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	ap = g9
	goto aK
aL:
	m.StepsLeft = b - 1
	hb = Fn6037(m, S, a4, ap)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		j = y
		k = e
		l = h
		n = a4
		o = s
		p = S
		q = ap
		r = 4
		goto b
	}
	bV = hb
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	u = y
	E = e
	av = h
	aw = bV
	v = s
	w = S
	z = ap
	goto e
aO:
	hf = *(*int32)(unsafe.Add(a, uint32(c)+356))
	hg = *(*int32)(unsafe.Add(a, uint32(e-8)))
	as = hg
	at = hf
	goto aP
aQ:
	m.StepsLeft = b - 1
	hi = Fn6037(m, as, N, at)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		j = y
		k = e
		l = h
		n = N
		o = s
		p = as
		q = at
		r = 5
		goto b
	}
	bW = hi
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	u = y
	E = e
	av = h
	aw = bW
	v = s
	w = as
	z = at
	goto e
aU:
	bZ = 0
	if s != 0 {
		G = bZ
		goto c
	}
	hm = *(*int32)(unsafe.Add(a, _consts[33]))
	ds = au - hm
	if uint32(ds) <= 131071 {
		goto b2
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[34]))
	hp = *(*int32)(unsafe.Add(a, _consts[35]))
	T = hp
	dt = bZ
	du = bX
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = base.B2i32(T == a5)
	if T == a5 {
		goto b4
	}
	D = T - 8
	hr = *(*int32)(unsafe.Add(a, uint32(T-4)))
	a6 = au - hr
	hs = base.B2i32(131071 < uint32(a6))
	if 131071 < uint32(a6) {
		T = D
		dt = a6
		du = hs
		goto b3
	}
	ht = *(*int32)(unsafe.Add(a, uint32(D)))
	dv = int32(int64(ht) | int64(int32(1)<<(uint(int32(uint32(a6)>>12))%32)))
	*(*int32)(unsafe.Add(a, uint32(D))) = dv
	b0 = 0
	if D == a5 {
		d = b0
		goto a
	}
	if dv != -1 {
		d = b0
		goto a
	}
	hu = 28484596
	b1 = *(*int32)(unsafe.Add(a, _consts[34]))
	hv = *(*int32)(unsafe.Add(a, uint32(b1)))
	if hv == -1 {
		goto b5
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(b1)))
	ka = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b1))) = ka
	*(*int64)(unsafe.Add(a, uint32(D))) = j9
b6:
	d = b0
	goto a
b2:
	hn = 28484596
	ho = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = int32(int64(ho) | int64(int32(1)<<(uint(int32(uint32(ds)>>12))%32)))
	d = bZ
	goto a
b4:
	b2 = hq
	b3 = T
	b4 = dt
	b5 = a5
	b6 = du
	goto aV
b5:
	hw = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = hw - 8
	hx = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.StepsLeft = b - 1
	Fn5750(m, hx)
	a = m.M
	b = m.StepsLeft
	hy = *(*int32)(unsafe.Add(a, _consts[35]))
	j8 = *(*int64)(unsafe.Add(a, uint32(hy)))
	*(*int64)(unsafe.Add(a, uint32(D))) = j8
	goto b6
aW:
	dw = 0
	hA = m.G1
	if hA == 2 {
		goto b7
	}
	b7 = 25330095
	a7 = dw
b8:
	hH = m.G1
	if hH == 2 {
		goto b9
	}
	dy = dw
ca:
	hO = m.G1
	if hO == 0 {
		goto cb
	}
cc:
	hQ = m.G1
	dA = 0
	if base.B2i32(hQ == dA)|base.B2i32(dy == dA) != 0 {
		goto cd
	}
ce:
	hS = m.G1
	if hS == 0 {
		goto cf
	}
cg:
	h2 = m.G1
	if h2 == 1 {
		j = b2
		k = b3
		l = b4
		n = au
		o = b5
		p = b6
		q = bY
		r = 6
		goto b
	}
	goto aX
b7:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 8
	hE = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(dx)))
	hG = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	b7 = hF
	a7 = hG
	goto b8
ch:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = 0
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = b7
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = a7
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 8
	goto cg
b9:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	dy = hN
	goto ca
cb:
	hP = m.G0
	dz = hP - 16
	m.G0 = dz
	*(*int32)(unsafe.Add(a, uint32(dz)+12)) = a7
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn5111(m, b7, a7)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		goto ch
	}
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	h6 = *(*int32)(unsafe.Add(a, uint32(a8-8)))
	a9 = h6
	ba = h5
	goto a1
a2:
	m.StepsLeft = b - 1
	h8 = Fn4031(m, a9, ba)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		j = b8
		k = a8
		l = a9
		n = ba
		o = b9
		p = ca
		q = cb
		r = 7
		goto b
	}
	dE = h8
	goto a3
a4:
	bb = E - 16
	ib = *(*int32)(unsafe.Add(a, uint32(bb)))
	cc = ib - 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = cc
	if cc != 0 {
		aA = u
		bi = E
		bj = cc
		aB = bb
		aC = v
		aD = w
		aE = z
		goto j
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
	id = *(*int32)(unsafe.Add(a, uint32(E-8)))
	ax = id
	ay = base.B2i32(ic&4 == 0)
	U = bb
	goto a5
a6:
	dF = ie
	goto a7
a8:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(f == 8) != 0 {
		goto ci
	}
	dG = ay
cj:
	cd = dG
	goto a9
ci:
	m.StepsLeft = b - 1
	ih = Fn7649(m, ax)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		j = u
		k = ax
		l = ay
		n = U
		o = v
		p = w
		q = z
		r = 8
		goto b
	}
	dG = ih
	goto cj
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = ax
	ik = *(*int32)(unsafe.Add(a, uint32(c)+80))
	dH = ik - 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dH
	O = dH
	goto bb
bc:
	if v != 0 {
		W = u
		X = O
		cn = cd
		bf = U
		bg = v
		bh = w
		goto i
	}
	dI = base.B2i32(uint32(u) < uint32(O))
	if uint32(u) < uint32(O) {
		W = u
		X = O
		cn = dI
		bf = U
		bg = v
		bh = w
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if az == 0 {
		dW = az
		dX = O
		dY = dI
		dZ = U
		d0 = v
		d1 = w
		goto bj
	}
	dJ = 0
	im = *(*int32)(unsafe.Add(a, _consts[33]))
	dK = az - im
	if uint32(dK) <= 131071 {
		goto ck
	}
	bc = *(*int32)(unsafe.Add(a, _consts[34]))
	ip = *(*int32)(unsafe.Add(a, _consts[35]))
	V = ip
	dL = dJ
	dM = w
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = base.B2i32(V == bc)
	if V == bc {
		goto cm
	}
	F = V - 8
	ir = *(*int32)(unsafe.Add(a, uint32(V-4)))
	bd = az - ir
	is = base.B2i32(131071 < uint32(bd))
	if 131071 < uint32(bd) {
		V = F
		dL = bd
		dM = is
		goto cl
	}
	it = *(*int32)(unsafe.Add(a, uint32(F)))
	dN = int32(int64(it) | int64(int32(1)<<(uint(int32(uint32(bd)>>12))%32)))
	*(*int32)(unsafe.Add(a, uint32(F))) = dN
	ce = 0
	if bc == F {
		d = ce
		goto a
	}
	if dN != -1 {
		d = ce
		goto a
	}
	iu = 28484596
	cf = *(*int32)(unsafe.Add(a, _consts[34]))
	iv = *(*int32)(unsafe.Add(a, uint32(cf)))
	if iv == -1 {
		goto cn
	}
	kc = *(*int64)(unsafe.Add(a, uint32(cf)))
	kd = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(cf))) = kd
	*(*int64)(unsafe.Add(a, uint32(F))) = kc
co:
	d = ce
	goto a
ck:
	in = 28484596
	io = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = int32(int64(io) | int64(int32(1)<<(uint(int32(uint32(dK)>>12))%32)))
	d = dJ
	goto a
cm:
	cg = az
	ch = V
	ci = dL
	cj = bc
	ck = iq
	cl = dM
	goto bd
cn:
	iw = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = iw - 8
	ix = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.StepsLeft = b - 1
	Fn5750(m, ix)
	a = m.M
	b = m.StepsLeft
	iy = *(*int32)(unsafe.Add(a, _consts[35]))
	kb = *(*int64)(unsafe.Add(a, uint32(iy)))
	*(*int64)(unsafe.Add(a, uint32(F))) = kb
	goto co
be:
	dO = 0
	iA = m.G1
	if iA == 2 {
		goto cp
	}
	cm = 25330095
	be = dO
cq:
	iH = m.G1
	if iH == 2 {
		goto cr
	}
	dQ = dO
cs:
	iO = m.G1
	if iO == 0 {
		goto ct
	}
cu:
	iQ = m.G1
	dS = 0
	if base.B2i32(iQ == dS)|base.B2i32(dQ == dS) != 0 {
		goto cv
	}
cw:
	iS = m.G1
	if iS == 0 {
		goto cx
	}
cy:
	i2 = m.G1
	if i2 == 1 {
		j = cg
		k = ch
		l = ci
		n = cj
		o = ck
		p = cl
		q = z
		r = 9
		goto b
	}
	goto bf
cp:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 8
	iE = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(iE)))
	iF = *(*int32)(unsafe.Add(a, uint32(dP)))
	iG = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	cm = iF
	be = iG
	goto cq
cz:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = 0
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = cm
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = be
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 8
	goto cy
cr:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	dQ = iN
	goto cs
ct:
	iP = m.G0
	dR = iP - 16
	m.G0 = dR
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = be
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn5111(m, cm, be)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		goto cz
	}
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	dU = base.B2i32(uint32(W) < uint32(X))
	if uint32(W) < uint32(X) {
		y = W
		bI = X
		dd = dU
		de = bf
		s = bg
		df = bh
		t = z
		goto aA
	}
	dV = dU
	goto bi
bk:
	G = 0
	goto c
bl:
	m.StepsLeft = b - 1
	i7 = Fn2115(m, c)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		j = aA
		k = bi
		l = bj
		n = aB
		o = aC
		p = aD
		q = aE
		r = 10
		goto b
	}
	aF = i7
	goto bm
bn:
	d2 = base.B2i32(0 <= aF)
	if 0 <= aF {
		aQ = aA
		cW = d2
		aj = aF
		aR = aB
		ak = aC
		al = aD
		aS = aE
		goto ap
	}
	d3 = d2
	goto bo
K:
	if cq != 0 {
		G = x
		goto c
	}
	if x == -1 {
		G = x
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if bk == 0 {
		G = x
		goto c
	}
	jb = *(*int32)(unsafe.Add(a, _consts[33]))
	d7 = bk - jb
	if uint32(d7) <= 131071 {
		goto cA
	}
	cr = *(*int32)(unsafe.Add(a, _consts[34]))
	je = *(*int32)(unsafe.Add(a, _consts[35]))
	d8 = co
	aG = je
	d9 = cp
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == cr {
		goto cC
	}
	A = aG - 8
	jf = *(*int32)(unsafe.Add(a, uint32(aG-4)))
	cs = bk - jf
	if 131071 < uint32(cs) {
		d8 = cs
		aG = A
		d9 = A
		goto cB
	}
	jg = *(*int32)(unsafe.Add(a, uint32(A)))
	ea = int32(int64(jg) | int64(int32(1)<<(uint(int32(uint32(cs)>>12))%32)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ea
	if A == cr {
		d = x
		goto a
	}
	if ea != -1 {
		d = x
		goto a
	}
	jh = 28484596
	ct = *(*int32)(unsafe.Add(a, _consts[34]))
	ji = *(*int32)(unsafe.Add(a, uint32(ct)))
	if ji == -1 {
		goto cD
	}
	kf = *(*int64)(unsafe.Add(a, uint32(ct)))
	kg = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(ct))) = kg
	*(*int64)(unsafe.Add(a, uint32(A))) = kf
cE:
	d = x
	goto a
cA:
	jc = 28484596
	jd = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = int32(int64(jd) | int64(int32(1)<<(uint(int32(uint32(d7)>>12))%32)))
	d = x
	goto a
cC:
	eb = d8
	ec = aG
	ed = d9
	ee = bk
	ef = cr
	goto L
cD:
	jj = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = jj - 8
	jk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	Fn5750(m, jk)
	a = m.M
	b = m.StepsLeft
	jl = *(*int32)(unsafe.Add(a, _consts[35]))
	ke = *(*int64)(unsafe.Add(a, uint32(jl)))
	*(*int64)(unsafe.Add(a, uint32(A))) = ke
	goto cE
M:
	eg = 0
	jn = m.G1
	if jn == 2 {
		goto cF
	}
	cu = 25330095
	bl = eg
cG:
	ju = m.G1
	if ju == 2 {
		goto cH
	}
	ei = eg
cI:
	jB = m.G1
	if jB == 0 {
		goto cJ
	}
cK:
	jD = m.G1
	ek = 0
	if base.B2i32(jD == ek)|base.B2i32(ei == ek) != 0 {
		goto cL
	}
cM:
	jF = m.G1
	if jF == 0 {
		goto cN
	}
cO:
	jP = m.G1
	if jP == 1 {
		j = eb
		k = ec
		l = x
		n = ed
		o = ee
		p = ef
		q = d6
		r = 11
		goto b
	}
	goto N
cF:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 8
	jr = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = *(*int32)(unsafe.Add(a, uint32(eh)))
	jt = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	cu = js
	bl = jt
	goto cG
cP:
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = 0
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 4
	jL = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(el))) = cu
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = bl
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 8
	goto cO
cH:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	ei = jA
	goto cI
cJ:
	jC = m.G0
	ej = jC - 16
	m.G0 = ej
	*(*int32)(unsafe.Add(a, uint32(ej)+12)) = bl
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn5111(m, cu, bl)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		goto cP
	}
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	m.StepsLeft = b
	return d
Q:
	m.StepsLeft = b
	return G
}
func Fn2266(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, gZ, g0, g1, g2, g3, C, g4, g5, g6, g7, g8, g9, ha, w, e int32
	var aQ, dp, aC, ch, dq, hb, hc, hd, he, hf, hg, hh, f, hi, hj, dr int32
	var ci, aD, hk, ds, hl, hm, aR, aS, cj, dt, aT, D, c, aE, d, hn int32
	var du, ho, dv, aU, hp, hq, hr, hs, ht, aV, hu, hv, hw, hx, aF, aW int32
	var ck, dw, hy, hz, hA, hB, hC, hD, hE, dx, hF, hG, dy, N, dz, hH int32
	var aX, hI, dA, O, cl, hJ, dB, hK, hL, hM, hN, cm, dC, hO, dD, dE int32
	var dF, cn, hP, hQ, hR, hS, hT, hU, hV, aY, hW, hX, hY, dG, hZ, P int32
	var dH, h0, E, h1, h2, dI, h3, h4, h5, h6, h7, dJ, h8, h9, aZ, dK int32
	var ia, ib, ic, id, ie, ig, ih, dL, ii, ij, a0, ik, dM, co, il, im int32
	var Q, in, dN, io, dO, ip, iq, ir, is, it, iu, dP, iv, iw, ix, dQ int32
	var dR, iy, dS, a1, iz, iA, iB, dT, iC, dU, cp, R, cq, iD, dV, a2 int32
	var iE, iF, iG, iH, iI, a3, iJ, iK, iL, iM, aG, a4, cr, dW, iN, iO int32
	var iP, iQ, iR, iS, iT, dX, iU, iV, dY, S, dZ, iW, a5, iX, d0, T int32
	var cs, iY, d1, iZ, i0, i1, i2, ct, d2, i3, d3, d4, d5, cu, i4, i5 int32
	var i6, i7, i8, i9, ja, a6, jb, jc, jd, d6, je, U, d7, jf, F, jg int32
	var jh, d8, ji, jj, jk, jl, jm, d9, jn, jo, a7, ea, jp, jq, jr, js int32
	var jt, ju, jv, eb, jw, jx, a8, jy, ec, cv, jz, jA, V, jB, ed, jC int32
	var ee, jD, jE, jF, jG, jH, jI, ef, jJ, jK, jL, eg, jM, eh, a9, jN int32
	var jO, jP, ei, jQ, ej, cw, W, cx, jR, ba, jS, jT, jU, jV, jW, bb int32
	var jX, jY, jZ, j0, aH, bc, cy, ek, j1, j2, j3, j4, j5, j6, j7, el int32
	var j8, j9, em, X, en, ka, bd, kb, eo, Y, cz, kc, ep, kd, ke, kf int32
	var kg, cA, eq, kh, er, es, et, cB, ki, kj, kk, kl, km, kn, ko, be int32
	var kp, kq, kr, eu, ks, Z, ev, kt, G, ku, kv, ew, kw, kx, ky, kz int32
	var kA, ex, kB, kC, bf, ey, kD, kE, kF, kG, kH, kI, kJ, ez, kK, kL int32
	var bg, kM, eA, cC, kN, kO, aa, kP, eB, kQ, eC, kR, kS, kT, kU, kV int32
	var kW, eD, kX, kY, kZ, eE, k0, eF, bh, k1, k2, k3, eG, k4, eH, cD int32
	var ab, cE, k5, bi, k6, k7, k8, k9, la, bj, lb, lc, ld, le, aI, bk int32
	var cF, eI, lf, lg, lh, li, lj, lk, ll, eJ, lm, ln, eK, ac, eL, lo int32
	var bl, lp, eM, ad, cG, lq, eN, lr, ls, lt, lu, cH, eO, lv, eP, eQ int32
	var eR, cI, lw, lx, ly, lz, lA, lB, lC, bm, lD, lE, lF, eS, lG, ae int32
	var eT, lH, H, lI, lJ, eU, lK, lL, lM, lN, lO, eV, lP, lQ, bn, eW int32
	var lR, lS, lT, lU, lV, lW, lX, eX, lY, lZ, bo, l2, eY, cJ, l3, l4 int32
	var af, l5, eZ, l6, e0, l7, l8, l9, ma, mb, mc, e1, md, me, mf, e2 int32
	var mg, e3, bp, mh, mi, mj, e4, mk, e5, cK, ag, cL, ml, bq, mm, mn int32
	var mo, mp, mq, br, mr, ms, mt, mu, aJ, bs, cM, e6, mv, mw, mx, my int32
	var mz, mA, mB, e7, mC, mD, e8, ah, e9, mE, bt, mF, fa, ai, cN, mG int32
	var fb, mH, mI, mJ, mK, cO, fc, mL, fd, fe, ff, cP, mM, mN, mO, mP int32
	var mQ, mR, mS, bu, mT, mU, mV, fg, mW, aj, fh, mX, I, mY, mZ, fi int32
	var m0, m1, m2, m3, m4, fj, m5, m6, bv, fk, m7, m8, m9, na, nb, nc int32
	var nd, fl, ne, nf, bw, ng, fm, cQ, nh, ni, ak, nj, fn, nk, fo, nl int32
	var nm, nn, no, np, nq, fp, nr, ns, nt, fq, nu, fr, bx, nv, nw, nx int32
	var fs, ny, ft, cR, al, cS, nz, by, nA, nB, nC, nD, nE, bz, nF, nG int32
	var nH, nI, aK, bA, cT, fu, nJ, nK, nL, nM, nN, nO, nP, fv, nQ, nR int32
	var fw, am, fx, nS, bB, nT, fy, an, cU, nU, fz, nV, nW, nX, nY, cV int32
	var fA, nZ, fB, fC, fD, cW, n0, n1, n2, n3, n4, n5, n6, bC, n7, n8 int32
	var n9, fE, oa, ao, fF, ob, v, oc, od, fG, oe, of, og, oh, oi, fH int32
	var oj, ok, bD, fI, ol, om, on, oo, op, oq, or, fJ, os, ot, bE, ou int32
	var fK, cX, ov, ow, ap, ox, fL, oy, fM, oz, oA, oB, oC, oD, oE, fN int32
	var oF, oG, oH, fO, oI, fP, bF, oJ, oK, oL, fQ, oM, fR, cY, aq, cZ int32
	var oN, bG, oO, oP, oQ, oR, oS, bH, oT, oU, oV, oW, aL, bI, c0, fS int32
	var oX, oY, oZ, o0, o1, o2, o3, fT, o4, o5, fU, ar, fV, o6, bJ, o7 int32
	var fW, as, c1, o8, fX, o9, pa, pb, pc, c2, fY, pd, fZ, f0, f1, c3 int32
	var pe, pf, pg, ph, pi, pj, pk, bK, pl, pm, pn, f2, po, at, pp, pq int32
	var f3, pr, f4, ps, pt, pu, pv, pw, f5, px, py, bL, f6, pz, pA, pB int32
	var pC, pD, pE, pF, f7, pG, pH, bM, pI, f8, c4, pJ, pK, au, pL, f9 int32
	var pM, ga, pN, pO, pP, pQ, pR, pS, gb, pT, pU, pV, gc, pW, gd, ge int32
	var bN, pX, pY, pZ, gf, p0, gg, c5, av, J, p1, bO, p2, p3, p4, p5 int32
	var p6, bP, p7, p8, p9, qa, aM, bQ, c6, gh, qb, qc, qd, qe, qf, qg int32
	var qh, gi, qi, qj, gj, aw, gk, qk, bR, ql, gl, ax, c7, qm, gm, qn int32
	var qo, qp, qq, c8, gn, qr, gp, gq, gr, c9, qs, qt, qu, qv, qw, qx int32
	var qy, bS, qz, qA, qB, gs, qC, ay, qD, qE, gt, qF, gu, qG, qH, qI int32
	var qJ, qK, gv, qL, qM, bT, gw, qN, qO, qP, qQ, qR, qS, qT, gx, qU int32
	var qV, bU, qW, gy, da, qX, qY, az, qZ, gz, q0, gA, q1, q2, q3, q4 int32
	var q5, q6, gB, q7, q8, q9, gC, ra, gD, gE, aN, rb, rc, rd, db, re int32
	var bV, bW, bX, bY, rf, rg, dc, bZ, b0, b1, b2, b3, rh, ri, b4, rj int32
	var rk, rl, gF, y, z, q, A, B, rm, rn, ro, rp, rq, rr, gG, rs int32
	var dd, de, b5, x, b6, b7, rt, ru, aO, rv, df, rw, rx, gH, b8, ry int32
	var dg, gI, rz, rA, dh, gJ, rB, rC, di, gK, rD, rE, gL, b9, rF, dj int32
	var ca, cb, dk, rG, rH, rI, o, p, r, s, t, u, rJ, cc, rK, rL int32
	var rM, rN, rO, cd, rP, rQ, rR, rS, aP, ce, dl, gM, rT, rU, rV, rW int32
	var rX, rY, rZ, gN, r0, r1, gO, aA, gP, r2, cf, r3, gQ, aB, dm, r4 int32
	var gR, r5, r6, r7, r8, dn, gS, r9, gT, gU, gV, do, sa, sb, sc, sd int32
	var se, sf, sg, cg, sh, si, sj, gW, sk, gX, gY, sl, g, h, i, j int32
	var k, l, n, sm, sn, so, sp, sq, sr, K, ss, st, su int32
	L = 0
	gZ = m.G1
	if gZ == 2 {
		goto K
	}
	w = l0
	e = l1
	aQ = L
	dp = L
	aC = L
	ch = L
	dq = L
L:
	hb = m.G1
	if hb == 2 {
		goto M
	}
	f = L
N:
	hi = m.G1
	if hi == 0 {
		goto O
	}
	ci = dp
	aD = dq
P:
	hk = m.G1
	if hk == 0 {
		goto Q
	}
	aT = w
	D = aQ
	c = ci
	aE = aC
	d = ch
R:
	hn = m.G1
	if aE != 0 {
		goto S
	}
	du = 1
T:
	if du != 0 {
		goto U
	}
	bV = aT
	bW = e
	bX = D
	bY = aE
V:
	rf = m.G1
	if rf == 0 {
		goto W
	}
	dc = bV
	bZ = bW
	b0 = bX
	b1 = c
	b2 = bY
	b3 = d
d:
	rh = m.G1
	if rh == 0 {
		goto X
	}
	b4 = dc
Y:
	rj = m.G1
	if base.B2i32(rj == 0)|base.B2i32(f == 24) != 0 {
		goto Z
	}
aa:
	rl = m.G1
	if rl == 0 {
		goto ab
	}
	gF = b4
	y = bZ
	z = b0
	q = b1
	A = b2
	B = b3
ac:
	rm = m.G1
	if rm == 0 {
		goto ad
	}
	dd = gF
	de = y
	b5 = z
	x = q
	b6 = A
	b7 = B
e:
	rt = m.G1
	if rt == 0 {
		goto ae
	}
	cb = dd
	dk = de
af:
	rG = m.G1
	if base.B2i32(rG == 0)|base.B2i32(f == 25) != 0 {
		goto ag
	}
ah:
	rI = m.G1
	if rI == 0 {
		goto ai
	}
	o = cb
	p = dk
	r = b5
	s = x
	t = b6
	u = b7
b:
	rJ = m.G1
	if base.B2i32(rJ == 0)|base.B2i32(f == 26) != 0 {
		goto aj
	}
	gX = o
ak:
	gY = gX
al:
	sl = m.G1
	if sl == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 28
	g3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(C)))
	g5 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	g8 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	g9 = *(*int32)(unsafe.Add(a, uint32(C)+24))
	ha = *(*int32)(unsafe.Add(a, uint32(C)+4))
	w = g4
	e = ha
	aQ = g5
	dp = g6
	aC = g7
	ch = g8
	dq = g9
	goto L
a:
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = n
	so = m.G2
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(so))) = sq + 4
	sr = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(K))) = g
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = aD
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = su + 28
	m.StepsLeft = b
	return 0
M:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	f = hh
	goto N
O:
	hj = m.G0
	dr = hj - 16
	m.G0 = dr
	ci = base.B2i32(w == 0)
	aD = dr
	goto P
Q:
	if ci != 0 {
		goto f
	}
	if w&3 != 0 {
		goto f
	}
	ds = 2
	hl = *(*int32)(unsafe.Add(a, uint32(w)))
	switch hl&31 - 8 {
	case 0:
		aR = ds
		aS = w
	default:
		dc = w
		bZ = e
		b0 = aQ
		b1 = ds
		b2 = aC
		b3 = w
		goto d
	case 12:
		goto g
	}
an:
	cj = *(*int32)(unsafe.Add(a, _consts[38]))
	if cj == aR {
		goto ao
	}
	dt = 2
	aT = dt
	D = cj
	c = aR
	aE = base.B2i32(aS == dt)
	d = aS
	goto R
g:
	aR = w
	aS = 2
	goto an
f:
	hm = base.B2i32(w&255 != 14)
	if w&255 != 14 {
		dc = w
		bZ = e
		b0 = aQ
		b1 = hm
		b2 = aC
		b3 = ch
		goto d
	}
	goto g
ao:
	o = 1
	p = e
	r = cj
	s = aR
	t = aC
	u = aS
	goto b
S:
	du = hn
	goto T
U:
	ho = m.G1
	dv = 0
	if base.B2i32(ho == dv)|base.B2i32(f == dv) != 0 {
		goto ap
	}
	P = aT
aq:
	dH = 1
	h0 = m.G1
	if h0 != 0 {
		goto ar
	}
	E = base.B2i32(1073741823 < uint32(P))
as:
	h1 = m.G1
	if E|h1 == 0 {
		a1 = P<<(uint(dH)%32) | dH
		goto at
	}
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(f == 1) != 0 {
		goto au
	}
	dS = P
av:
	a1 = dS
at:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(f == 2) != 0 {
		goto aw
	}
	dT = a1
ax:
	iC = m.G1
	if iC == 0 {
		goto ay
	}
	R = dT
	cq = D
az:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(f == 3) != 0 {
		goto aA
	}
	U = cq
aB:
	d7 = 1
	jf = m.G1
	if jf != 0 {
		goto aC
	}
	F = base.B2i32(1073741823 < uint32(U))
aD:
	jg = m.G1
	if F|jg == 0 {
		a9 = U<<(uint(d7)%32) | d7
		goto aE
	}
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(f == 4) != 0 {
		goto aF
	}
	eh = U
aG:
	a9 = eh
aE:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(f == 5) != 0 {
		goto aH
	}
	ei = R
aI:
	jQ = m.G1
	if jQ == 0 {
		goto aJ
	}
	W = ei
	cx = a9
aK:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(f == 6) != 0 {
		goto aL
	}
	Z = cx
aM:
	ev = 1
	kt = m.G1
	if kt != 0 {
		goto aN
	}
	G = base.B2i32(1073741823 < uint32(Z))
aO:
	ku = m.G1
	if G|ku == 0 {
		bh = Z<<(uint(ev)%32) | ev
		goto aP
	}
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(f == 7) != 0 {
		goto aQ
	}
	eF = Z
aR:
	bh = eF
aP:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(f == 8) != 0 {
		goto aS
	}
	eG = W
aT:
	k4 = m.G1
	if k4 == 0 {
		goto aU
	}
	ab = eG
	cE = bh
aV:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(f == 9) != 0 {
		goto aW
	}
	ae = cE
aX:
	eT = 1
	lH = m.G1
	if lH != 0 {
		goto aY
	}
	H = base.B2i32(1073741823 < uint32(ae))
aZ:
	lI = m.G1
	if H|lI == 0 {
		bp = ae<<(uint(eT)%32) | eT
		goto a0
	}
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(f == 10) != 0 {
		goto a1
	}
	e3 = ae
a2:
	bp = e3
a0:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(f == 11) != 0 {
		goto a3
	}
	e4 = ab
a4:
	mk = m.G1
	if mk == 0 {
		goto a5
	}
	ag = e4
	cL = bp
a6:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(f == 12) != 0 {
		goto a7
	}
	aj = cL
a8:
	fh = 1
	mX = m.G1
	if mX != 0 {
		goto a9
	}
	I = base.B2i32(1073741823 < uint32(aj))
ba:
	mY = m.G1
	if I|mY == 0 {
		bx = aj<<(uint(fh)%32) | fh
		goto bb
	}
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(f == 13) != 0 {
		goto bc
	}
	fr = aj
bd:
	bx = fr
bb:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(f == 14) != 0 {
		goto be
	}
	fs = ag
bf:
	ny = m.G1
	if ny == 0 {
		goto bg
	}
	al = fs
	cS = bx
bh:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(f == 15) != 0 {
		goto bi
	}
	ao = cS
bj:
	fF = 1
	ob = m.G1
	if ob != 0 {
		goto bk
	}
	v = base.B2i32(1073741823 < uint32(ao))
bl:
	oc = m.G1
	if v|oc == 0 {
		bF = ao<<(uint(fF)%32) | fF
		goto bm
	}
	od = m.G1
	if base.B2i32(od == 0)|base.B2i32(f == 16) != 0 {
		goto bn
	}
	fP = ao
bo:
	bF = fP
bm:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(f == 17) != 0 {
		goto bp
	}
	fQ = al
bq:
	oM = m.G1
	if oM == 0 {
		goto br
	}
	aq = fQ
	cZ = bF
bs:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(f == 18) != 0 {
		goto bt
	}
	at = cZ
bu:
	pp = m.G1
	pq = m.G1
	if pq != 0 {
		goto bv
	}
	f3 = base.B2i32(1073741823 < uint32(at))
bw:
	if pp|f3 != 0 {
		goto bx
	}
	ge = 1
	bN = at<<(uint(ge)%32) | ge
by:
	pX = m.G1
	if base.B2i32(pX == 0)|base.B2i32(f == 20) != 0 {
		goto bz
	}
	gf = aq
bA:
	p0 = m.G1
	if p0 == 0 {
		goto bB
	}
	av = gf
	J = bN
bC:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(f == 21) != 0 {
		goto bD
	}
	ay = e
bE:
	qD = m.G1
	qE = m.G1
	if qE != 0 {
		goto bF
	}
	gt = base.B2i32(1073741823 < uint32(ay))
bG:
	if qD|gt != 0 {
		goto bH
	}
	gE = 1
	aN = ay<<(uint(gE)%32) | gE
bI:
	rb = m.G1
	if base.B2i32(rb == 0)|base.B2i32(f == 23) != 0 {
		goto bJ
	}
	db = av
bK:
	re = m.G1
	if re == 0 {
		dd = db
		de = aN
		b5 = J
		x = c
		b6 = v
		b7 = d
		goto e
	}
	bV = db
	bW = aN
	bX = J
	bY = v
	goto V
ap:
	aU = 0
	hp = m.G1
	if hp == 2 {
		goto bL
	}
	aF = e
	aW = 1
	ck = aU
	dw = aU
bM:
	hy = m.G1
	if hy == 2 {
		goto bN
	}
	dx = aU
bO:
	hF = m.G1
	if hF == 0 {
		goto bP
	}
	N = dw
	dz = aU
bQ:
	hH = m.G1
	if hH == 0 {
		goto bR
	}
	O = aW
	cl = ck
bS:
	hJ = m.G1
	dB = 0
	if base.B2i32(hJ == dB)|base.B2i32(dx == dB) != 0 {
		goto bT
	}
bU:
	hL = m.G1
	if hL == 0 {
		goto bV
	}
	cm = O
	dC = cl
bW:
	hO = m.G1
	if hO == 0 {
		goto bX
	}
	dF = cm
bY:
	cn = dF
h:
	hP = m.G1
	if hP == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hZ = m.G1
	if hZ == 1 {
		g = aT
		h = e
		i = D
		j = c
		k = aE
		l = d
		n = 0
		goto a
	}
	P = dG
	goto aq
bL:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 16
	ht = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(aV)))
	hv = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aF = hu
	aW = hv
	ck = hw
	dw = hx
	goto bM
b0:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = 0
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aF
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = N
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 16
	dG = 0
	goto i
bN:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	dx = hE
	goto bO
bP:
	hG = m.G0
	dy = hG - 16
	m.G0 = dy
	N = dy
	dz = base.B2i32(aW != 99)
	goto bQ
bR:
	if dz != 0 {
		cm = aW
		dC = ck
		goto bW
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aF)))
	hI = *(*int32)(unsafe.Add(a, uint32(aX)+376))
	*(*int32)(unsafe.Add(a, uint32(aX)+380)) = hI
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 0
	dA = N + 12
	*(*int32)(unsafe.Add(a, uint32(aX)+552)) = dA
	O = aX
	cl = dA
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn2273(m, aF)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		goto b0
	}
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(O)+552)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(O)+384))
	*(*int32)(unsafe.Add(a, uint32(O)+380)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cn = hN
	goto h
bX:
	dD = cm<<2 + aF + 164
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	if dC == 0 {
		cn = dE
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dF = dE
	goto bY
bZ:
	m.G0 = N + 16
	dG = cn
	goto i
ar:
	E = aE
	goto as
au:
	dI = 0
	h3 = m.G1
	if h3 == 2 {
		goto b1
	}
	aZ = P
	dK = dI
b2:
	ia = m.G1
	if ia == 2 {
		goto b3
	}
	dL = dI
b4:
	ii = m.G1
	if ii == 0 {
		goto b5
	}
	a0 = dK
b6:
	ik = m.G1
	dM = 0
	if base.B2i32(ik == dM)|base.B2i32(dL == dM) != 0 {
		goto b7
	}
	Q = a0
b8:
	in = m.G1
	if in == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dR = 1
	iy = m.G1
	if iy == dR {
		g = P
		h = e
		i = D
		j = c
		k = E
		l = d
		n = dR
		goto a
	}
	dS = dQ
	goto av
b1:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 8
	h7 = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(h7)))
	h8 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	h9 = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	aZ = h8
	dK = h9
	goto b2
ca:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = 0
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 4
	iu = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = aZ
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = a0
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 8
	dQ = 0
	goto j
b3:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 4
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	dL = ih
	goto b4
b5:
	ij = *(*int32)(unsafe.Add(a, _consts[39]))
	a0 = ij
	goto b6
b7:
	co = 1
	m.StepsLeft = b - 1
	il = Fn4221(m, a0, co, co)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == co {
		goto ca
	}
	Q = il
	goto b8
b9:
	dN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if dN&16384 != 0 {
		goto cb
	}
	io = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	*(*int32)(unsafe.Add(a, uint32(io))) = aZ
	dO = 1
cc:
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = dO
	dQ = Q
	goto j
cb:
	*(*int32)(unsafe.Add(a, uint32(Q))) = dN&-16744449 | 32768
	dO = aZ
	goto cc
aw:
	m.StepsLeft = b - 1
	iA = Fn6037(m, d, D, a1)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		g = a1
		h = e
		i = D
		j = c
		k = E
		l = d
		n = 2
		goto a
	}
	dT = iA
	goto ax
ay:
	dU = *(*int32)(unsafe.Add(a, _consts[40]))
	cp = base.B2i32(c != dU)
	if cp != 0 {
		R = dU
		cq = cp
		goto az
	}
	o = 2
	p = e
	r = cp
	s = c
	t = E
	u = d
	goto b
aA:
	dV = 2
	a2 = 0
	iE = m.G1
	if iE == dV {
		goto cd
	}
	aG = e
	a4 = dV
	cr = a2
	dW = a2
ce:
	iN = m.G1
	if iN == 2 {
		goto cf
	}
	dX = a2
cg:
	iU = m.G1
	if iU == 0 {
		goto ch
	}
	S = dW
	dZ = a2
ci:
	iW = m.G1
	if iW == 0 {
		goto cj
	}
	T = a4
	cs = cr
ck:
	iY = m.G1
	d1 = 0
	if base.B2i32(iY == d1)|base.B2i32(dX == d1) != 0 {
		goto cl
	}
cm:
	i0 = m.G1
	if i0 == 0 {
		goto cn
	}
	ct = T
	d2 = cs
co:
	i3 = m.G1
	if i3 == 0 {
		goto cp
	}
	d5 = ct
cq:
	cu = d5
k:
	i4 = m.G1
	if i4 == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	je = m.G1
	if je == 1 {
		g = R
		h = e
		i = cq
		j = c
		k = E
		l = d
		n = 3
		goto a
	}
	U = d6
	goto aB
cd:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 16
	iI = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(iI)))
	iJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	iK = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	aG = iJ
	a4 = iK
	cr = iL
	dW = iM
	goto ce
cs:
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = 0
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 4
	ja = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = aG
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = S
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 16
	d6 = 0
	goto l
cf:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 4
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	dX = iT
	goto cg
ch:
	iV = m.G0
	dY = iV - 16
	m.G0 = dY
	S = dY
	dZ = base.B2i32(a4 != 99)
	goto ci
cj:
	if dZ != 0 {
		ct = a4
		d2 = cr
		goto co
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	iX = *(*int32)(unsafe.Add(a, uint32(a5)+376))
	*(*int32)(unsafe.Add(a, uint32(a5)+380)) = iX
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 0
	d0 = S + 12
	*(*int32)(unsafe.Add(a, uint32(a5)+552)) = d0
	T = a5
	cs = d0
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn2273(m, aG)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		goto cs
	}
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(T)+552)) = 0
	i1 = *(*int32)(unsafe.Add(a, uint32(T)+384))
	*(*int32)(unsafe.Add(a, uint32(T)+380)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cu = i2
	goto k
cp:
	d3 = ct<<2 + aG + 164
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if d2 == 0 {
		cu = d4
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d5 = d4
	goto cq
cr:
	m.G0 = S + 16
	d6 = cu
	goto l
aC:
	F = E
	goto aD
aF:
	d8 = 0
	ji = m.G1
	if ji == 2 {
		goto ct
	}
	a7 = U
	ea = d8
cu:
	jp = m.G1
	if jp == 2 {
		goto cv
	}
	eb = d8
cw:
	jw = m.G1
	if jw == 0 {
		goto cx
	}
	a8 = ea
cy:
	jy = m.G1
	ec = 0
	if base.B2i32(jy == ec)|base.B2i32(eb == ec) != 0 {
		goto cz
	}
	V = a8
cA:
	jB = m.G1
	if jB == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	jM = m.G1
	if jM == 1 {
		g = R
		h = e
		i = U
		j = c
		k = F
		l = d
		n = 4
		goto a
	}
	eh = eg
	goto aG
ct:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 8
	jm = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(jm)))
	jn = *(*int32)(unsafe.Add(a, uint32(d9)))
	jo = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	a7 = jn
	ea = jo
	goto cu
cC:
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = 0
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 4
	jI = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = a7
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = a8
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 8
	eg = 0
	goto m
cv:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 4
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	eb = jv
	goto cw
cx:
	jx = *(*int32)(unsafe.Add(a, _consts[39]))
	a8 = jx
	goto cy
cz:
	cv = 1
	m.StepsLeft = b - 1
	jz = Fn4221(m, a8, cv, cv)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == cv {
		goto cC
	}
	V = jz
	goto cA
cB:
	ed = *(*int32)(unsafe.Add(a, uint32(V)))
	if ed&16384 != 0 {
		goto cD
	}
	jC = *(*int32)(unsafe.Add(a, uint32(V+16)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = a7
	ee = 1
cE:
	*(*int32)(unsafe.Add(a, uint32(V+12))) = ee
	eg = V
	goto m
cD:
	*(*int32)(unsafe.Add(a, uint32(V))) = ed&-16744449 | 32768
	ee = a7
	goto cE
aH:
	m.StepsLeft = b - 1
	jO = Fn6037(m, d, R, a9)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		g = R
		h = e
		i = a9
		j = c
		k = F
		l = d
		n = 5
		goto a
	}
	ei = jO
	goto aI
aJ:
	ej = *(*int32)(unsafe.Add(a, _consts[37]))
	cw = base.B2i32(c != ej)
	if cw != 0 {
		W = ej
		cx = cw
		goto aK
	}
	o = 3
	p = e
	r = cw
	s = c
	t = F
	u = d
	goto b
aL:
	ba = 0
	jS = m.G1
	if jS == 2 {
		goto cF
	}
	aH = e
	bc = 3
	cy = ba
	ek = ba
cG:
	j1 = m.G1
	if j1 == 2 {
		goto cH
	}
	el = ba
cI:
	j8 = m.G1
	if j8 == 0 {
		goto cJ
	}
	X = ek
	en = ba
cK:
	ka = m.G1
	if ka == 0 {
		goto cL
	}
	Y = bc
	cz = cy
cM:
	kc = m.G1
	ep = 0
	if base.B2i32(kc == ep)|base.B2i32(el == ep) != 0 {
		goto cN
	}
cO:
	ke = m.G1
	if ke == 0 {
		goto cP
	}
	cA = Y
	eq = cz
cQ:
	kh = m.G1
	if kh == 0 {
		goto cR
	}
	et = cA
cS:
	cB = et
n:
	ki = m.G1
	if ki == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ks = m.G1
	if ks == 1 {
		g = W
		h = e
		i = cx
		j = c
		k = F
		l = d
		n = 6
		goto a
	}
	Z = eu
	goto aM
cF:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 16
	jW = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(jW)))
	jX = *(*int32)(unsafe.Add(a, uint32(bb)))
	jY = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	j0 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	aH = jX
	bc = jY
	cy = jZ
	ek = j0
	goto cG
cU:
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = 0
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 4
	ko = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(be))) = aH
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = X
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 16
	eu = 0
	goto o
cH:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	el = j7
	goto cI
cJ:
	j9 = m.G0
	em = j9 - 16
	m.G0 = em
	X = em
	en = base.B2i32(bc != 99)
	goto cK
cL:
	if en != 0 {
		cA = bc
		eq = cy
		goto cQ
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aH)))
	kb = *(*int32)(unsafe.Add(a, uint32(bd)+376))
	*(*int32)(unsafe.Add(a, uint32(bd)+380)) = kb
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 0
	eo = X + 12
	*(*int32)(unsafe.Add(a, uint32(bd)+552)) = eo
	Y = bd
	cz = eo
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn2273(m, aH)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		goto cU
	}
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(Y)+552)) = 0
	kf = *(*int32)(unsafe.Add(a, uint32(Y)+384))
	*(*int32)(unsafe.Add(a, uint32(Y)+380)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cB = kg
	goto n
cR:
	er = cA<<2 + aH + 164
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	if eq == 0 {
		cB = es
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	et = es
	goto cS
cT:
	m.G0 = X + 16
	eu = cB
	goto o
aN:
	G = F
	goto aO
aQ:
	ew = 0
	kw = m.G1
	if kw == 2 {
		goto cV
	}
	bf = Z
	ey = ew
cW:
	kD = m.G1
	if kD == 2 {
		goto cX
	}
	ez = ew
cY:
	kK = m.G1
	if kK == 0 {
		goto cZ
	}
	bg = ey
c0:
	kM = m.G1
	eA = 0
	if base.B2i32(kM == eA)|base.B2i32(ez == eA) != 0 {
		goto c1
	}
	aa = bg
c2:
	kP = m.G1
	if kP == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	k0 = m.G1
	if k0 == 1 {
		g = W
		h = e
		i = Z
		j = c
		k = G
		l = d
		n = 7
		goto a
	}
	eF = eE
	goto aR
cV:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 8
	kA = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(kA)))
	kB = *(*int32)(unsafe.Add(a, uint32(ex)))
	kC = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	bf = kB
	ey = kC
	goto cW
c4:
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = 0
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 4
	kW = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = bf
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = bg
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + 8
	eE = 0
	goto p
cX:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	ez = kJ
	goto cY
cZ:
	kL = *(*int32)(unsafe.Add(a, _consts[39]))
	bg = kL
	goto c0
c1:
	cC = 1
	m.StepsLeft = b - 1
	kN = Fn4221(m, bg, cC, cC)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == cC {
		goto c4
	}
	aa = kN
	goto c2
c3:
	eB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if eB&16384 != 0 {
		goto c5
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = bf
	eC = 1
c6:
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = eC
	eE = aa
	goto p
c5:
	*(*int32)(unsafe.Add(a, uint32(aa))) = eB&-16744449 | 32768
	eC = bf
	goto c6
aS:
	m.StepsLeft = b - 1
	k2 = Fn6037(m, d, W, bh)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		g = W
		h = e
		i = bh
		j = c
		k = G
		l = d
		n = 8
		goto a
	}
	eG = k2
	goto aT
aU:
	eH = *(*int32)(unsafe.Add(a, _consts[41]))
	cD = base.B2i32(c != eH)
	if cD != 0 {
		ab = eH
		cE = cD
		goto aV
	}
	o = 4
	p = e
	r = cD
	s = c
	t = G
	u = d
	goto b
aW:
	bi = 0
	k6 = m.G1
	if k6 == 2 {
		goto c7
	}
	aI = e
	bk = 4
	cF = bi
	eI = bi
c8:
	lf = m.G1
	if lf == 2 {
		goto c9
	}
	eJ = bi
da:
	lm = m.G1
	if lm == 0 {
		goto db
	}
	ac = eI
	eL = bi
dc:
	lo = m.G1
	if lo == 0 {
		goto dd
	}
	ad = bk
	cG = cF
de:
	lq = m.G1
	eN = 0
	if base.B2i32(lq == eN)|base.B2i32(eJ == eN) != 0 {
		goto df
	}
dg:
	ls = m.G1
	if ls == 0 {
		goto dh
	}
	cH = ad
	eO = cG
di:
	lv = m.G1
	if lv == 0 {
		goto dj
	}
	eR = cH
dk:
	cI = eR
q:
	lw = m.G1
	if lw == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	lG = m.G1
	if lG == 1 {
		g = ab
		h = e
		i = cE
		j = c
		k = G
		l = d
		n = 9
		goto a
	}
	ae = eS
	goto aX
c7:
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 - 16
	la = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(la)))
	lb = *(*int32)(unsafe.Add(a, uint32(bj)))
	lc = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	ld = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	le = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	aI = lb
	bk = lc
	cF = ld
	eI = le
	goto c8
dm:
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = 0
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 4
	lC = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = aI
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = ac
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 16
	eS = 0
	goto r
c9:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 4
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	eJ = ll
	goto da
db:
	ln = m.G0
	eK = ln - 16
	m.G0 = eK
	ac = eK
	eL = base.B2i32(bk != 99)
	goto dc
dd:
	if eL != 0 {
		cH = bk
		eO = cF
		goto di
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aI)))
	lp = *(*int32)(unsafe.Add(a, uint32(bl)+376))
	*(*int32)(unsafe.Add(a, uint32(bl)+380)) = lp
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 0
	eM = ac + 12
	*(*int32)(unsafe.Add(a, uint32(bl)+552)) = eM
	ad = bl
	cG = eM
	goto de
df:
	m.StepsLeft = b - 1
	Fn2273(m, aI)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		goto dm
	}
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(ad)+552)) = 0
	lt = *(*int32)(unsafe.Add(a, uint32(ad)+384))
	*(*int32)(unsafe.Add(a, uint32(ad)+380)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	cI = lu
	goto q
dj:
	eP = cH<<2 + aI + 164
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	if eO == 0 {
		cI = eQ
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = 0
	eR = eQ
	goto dk
dl:
	m.G0 = ac + 16
	eS = cI
	goto r
aY:
	H = G
	goto aZ
a1:
	eU = 0
	lK = m.G1
	if lK == 2 {
		goto dn
	}
	bn = ae
	eW = eU
do:
	lR = m.G1
	if lR == 2 {
		goto dp
	}
	eX = eU
dq:
	lY = m.G1
	if lY == 0 {
		goto dr
	}
	bo = eW
ds:
	l2 = m.G1
	eY = 0
	if base.B2i32(l2 == eY)|base.B2i32(eX == eY) != 0 {
		goto dt
	}
	af = bo
du:
	l5 = m.G1
	if l5 == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	mg = m.G1
	if mg == 1 {
		g = ab
		h = e
		i = ae
		j = c
		k = H
		l = d
		n = 10
		goto a
	}
	e3 = e2
	goto a2
dn:
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN - 8
	lO = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(lO)))
	lP = *(*int32)(unsafe.Add(a, uint32(eV)))
	lQ = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	bn = lP
	eW = lQ
	goto do
dw:
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = 0
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb + 4
	mc = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = bn
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = bo
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf + 8
	e2 = 0
	goto s
dp:
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU - 4
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	eX = lX
	goto dq
dr:
	lZ = *(*int32)(unsafe.Add(a, _consts[39]))
	bo = lZ
	goto ds
dt:
	cJ = 1
	m.StepsLeft = b - 1
	l3 = Fn4221(m, bo, cJ, cJ)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == cJ {
		goto dw
	}
	af = l3
	goto du
dv:
	eZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if eZ&16384 != 0 {
		goto dx
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(af+16)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bn
	e0 = 1
dy:
	*(*int32)(unsafe.Add(a, uint32(af+12))) = e0
	e2 = af
	goto s
dx:
	*(*int32)(unsafe.Add(a, uint32(af))) = eZ&-16744449 | 32768
	e0 = bn
	goto dy
a3:
	m.StepsLeft = b - 1
	mi = Fn6037(m, d, ab, bp)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == 1 {
		g = ab
		h = e
		i = bp
		j = c
		k = H
		l = d
		n = 11
		goto a
	}
	e4 = mi
	goto a4
a5:
	e5 = *(*int32)(unsafe.Add(a, _consts[42]))
	cK = base.B2i32(c != e5)
	if cK != 0 {
		ag = e5
		cL = cK
		goto a6
	}
	o = 5
	p = e
	r = cK
	s = c
	t = H
	u = d
	goto b
a7:
	bq = 0
	mm = m.G1
	if mm == 2 {
		goto dz
	}
	aJ = e
	bs = 5
	cM = bq
	e6 = bq
dA:
	mv = m.G1
	if mv == 2 {
		goto dB
	}
	e7 = bq
dC:
	mC = m.G1
	if mC == 0 {
		goto dD
	}
	ah = e6
	e9 = bq
dE:
	mE = m.G1
	if mE == 0 {
		goto dF
	}
	ai = bs
	cN = cM
dG:
	mG = m.G1
	fb = 0
	if base.B2i32(mG == fb)|base.B2i32(e7 == fb) != 0 {
		goto dH
	}
dI:
	mI = m.G1
	if mI == 0 {
		goto dJ
	}
	cO = ai
	fc = cN
dK:
	mL = m.G1
	if mL == 0 {
		goto dL
	}
	ff = cO
dM:
	cP = ff
t:
	mM = m.G1
	if mM == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	mW = m.G1
	if mW == 1 {
		g = ag
		h = e
		i = cL
		j = c
		k = H
		l = d
		n = 12
		goto a
	}
	aj = fg
	goto a8
dz:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 16
	mq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(mq)))
	mr = *(*int32)(unsafe.Add(a, uint32(br)))
	ms = *(*int32)(unsafe.Add(a, uint32(br)+4))
	mt = *(*int32)(unsafe.Add(a, uint32(br)+8))
	mu = *(*int32)(unsafe.Add(a, uint32(br)+12))
	aJ = mr
	bs = ms
	cM = mt
	e6 = mu
	goto dA
dO:
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = 0
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 4
	mS = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aJ
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = ah
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 16
	fg = 0
	goto u
dB:
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my - 4
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	e7 = mB
	goto dC
dD:
	mD = m.G0
	e8 = mD - 16
	m.G0 = e8
	ah = e8
	e9 = base.B2i32(bs != 99)
	goto dE
dF:
	if e9 != 0 {
		cO = bs
		fc = cM
		goto dK
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	mF = *(*int32)(unsafe.Add(a, uint32(bt)+376))
	*(*int32)(unsafe.Add(a, uint32(bt)+380)) = mF
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = 0
	fa = ah + 12
	*(*int32)(unsafe.Add(a, uint32(bt)+552)) = fa
	ai = bt
	cN = fa
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn2273(m, aJ)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		goto dO
	}
	goto dI
dJ:
	*(*int32)(unsafe.Add(a, uint32(ai)+552)) = 0
	mJ = *(*int32)(unsafe.Add(a, uint32(ai)+384))
	*(*int32)(unsafe.Add(a, uint32(ai)+380)) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	cP = mK
	goto t
dL:
	fd = cO<<2 + aJ + 164
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	if fc == 0 {
		cP = fe
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = 0
	ff = fe
	goto dM
dN:
	m.G0 = ah + 16
	fg = cP
	goto u
a9:
	I = H
	goto ba
bc:
	fi = 0
	m0 = m.G1
	if m0 == 2 {
		goto dP
	}
	bv = aj
	fk = fi
dQ:
	m7 = m.G1
	if m7 == 2 {
		goto dR
	}
	fl = fi
dS:
	ne = m.G1
	if ne == 0 {
		goto dT
	}
	bw = fk
dU:
	ng = m.G1
	fm = 0
	if base.B2i32(ng == fm)|base.B2i32(fl == fm) != 0 {
		goto dV
	}
	ak = bw
dW:
	nj = m.G1
	if nj == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	nu = m.G1
	if nu == 1 {
		g = ag
		h = e
		i = aj
		j = c
		k = I
		l = d
		n = 13
		goto a
	}
	fr = fq
	goto bd
dP:
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 - 8
	m4 = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(m4)))
	m5 = *(*int32)(unsafe.Add(a, uint32(fj)))
	m6 = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	bv = m5
	fk = m6
	goto dQ
dY:
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = 0
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 4
	nq = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = bv
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = bw
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt + 8
	fq = 0
	goto v
dR:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 4
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	fl = nd
	goto dS
dT:
	nf = *(*int32)(unsafe.Add(a, _consts[39]))
	bw = nf
	goto dU
dV:
	cQ = 1
	m.StepsLeft = b - 1
	nh = Fn4221(m, bw, cQ, cQ)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == cQ {
		goto dY
	}
	ak = nh
	goto dW
dX:
	fn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if fn&16384 != 0 {
		goto dZ
	}
	nk = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = bv
	fo = 1
d0:
	*(*int32)(unsafe.Add(a, uint32(ak+12))) = fo
	fq = ak
	goto v
dZ:
	*(*int32)(unsafe.Add(a, uint32(ak))) = fn&-16744449 | 32768
	fo = bv
	goto d0
be:
	m.StepsLeft = b - 1
	nw = Fn6037(m, d, ag, bx)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		g = ag
		h = e
		i = bx
		j = c
		k = I
		l = d
		n = 14
		goto a
	}
	fs = nw
	goto bf
bg:
	ft = *(*int32)(unsafe.Add(a, _consts[43]))
	cR = base.B2i32(c != ft)
	if cR != 0 {
		al = ft
		cS = cR
		goto bh
	}
	o = 6
	p = e
	r = cR
	s = c
	t = I
	u = d
	goto b
bi:
	by = 0
	nA = m.G1
	if nA == 2 {
		goto d1
	}
	aK = e
	bA = 6
	cT = by
	fu = by
d2:
	nJ = m.G1
	if nJ == 2 {
		goto d3
	}
	fv = by
d4:
	nQ = m.G1
	if nQ == 0 {
		goto d5
	}
	am = fu
	fx = by
d6:
	nS = m.G1
	if nS == 0 {
		goto d7
	}
	an = bA
	cU = cT
d8:
	nU = m.G1
	fz = 0
	if base.B2i32(nU == fz)|base.B2i32(fv == fz) != 0 {
		goto d9
	}
ea:
	nW = m.G1
	if nW == 0 {
		goto eb
	}
	cV = an
	fA = cU
ec:
	nZ = m.G1
	if nZ == 0 {
		goto ed
	}
	fD = cV
ee:
	cW = fD
w:
	n0 = m.G1
	if n0 == 0 {
		goto ef
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	oa = m.G1
	if oa == 1 {
		g = al
		h = e
		i = cS
		j = c
		k = I
		l = d
		n = 15
		goto a
	}
	ao = fE
	goto bj
d1:
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD - 16
	nE = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(nE)))
	nF = *(*int32)(unsafe.Add(a, uint32(bz)))
	nG = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	nI = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aK = nF
	bA = nG
	cT = nH
	fu = nI
	goto d2
eg:
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = 0
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 + 4
	n6 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = aK
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = am
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + 16
	fE = 0
	goto x
d3:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 4
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	fv = nP
	goto d4
d5:
	nR = m.G0
	fw = nR - 16
	m.G0 = fw
	am = fw
	fx = base.B2i32(bA != 99)
	goto d6
d7:
	if fx != 0 {
		cV = bA
		fA = cT
		goto ec
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aK)))
	nT = *(*int32)(unsafe.Add(a, uint32(bB)+376))
	*(*int32)(unsafe.Add(a, uint32(bB)+380)) = nT
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = 0
	fy = am + 12
	*(*int32)(unsafe.Add(a, uint32(bB)+552)) = fy
	an = bB
	cU = fy
	goto d8
d9:
	m.StepsLeft = b - 1
	Fn2273(m, aK)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		goto eg
	}
	goto ea
eb:
	*(*int32)(unsafe.Add(a, uint32(an)+552)) = 0
	nX = *(*int32)(unsafe.Add(a, uint32(an)+384))
	*(*int32)(unsafe.Add(a, uint32(an)+380)) = nX
	nY = *(*int32)(unsafe.Add(a, uint32(am)+12))
	cW = nY
	goto w
ed:
	fB = cV<<2 + aK + 164
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if fA == 0 {
		cW = fC
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	fD = fC
	goto ee
ef:
	m.G0 = am + 16
	fE = cW
	goto x
bk:
	v = I
	goto bl
bn:
	fG = 0
	oe = m.G1
	if oe == 2 {
		goto eh
	}
	bD = ao
	fI = fG
ei:
	ol = m.G1
	if ol == 2 {
		goto ej
	}
	fJ = fG
ek:
	os = m.G1
	if os == 0 {
		goto el
	}
	bE = fI
em:
	ou = m.G1
	fK = 0
	if base.B2i32(ou == fK)|base.B2i32(fJ == fK) != 0 {
		goto en
	}
	ap = bE
eo:
	ox = m.G1
	if ox == 0 {
		goto ep
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	oI = m.G1
	if oI == 1 {
		g = al
		h = e
		i = ao
		j = c
		k = v
		l = d
		n = 16
		goto a
	}
	fP = fO
	goto bo
eh:
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh - 8
	oi = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(oi)))
	oj = *(*int32)(unsafe.Add(a, uint32(fH)))
	ok = *(*int32)(unsafe.Add(a, uint32(fH)+4))
	bD = oj
	fI = ok
	goto ei
eq:
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = 0
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 4
	oE = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = bD
	*(*int32)(unsafe.Add(a, uint32(fN)+4)) = bE
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + 8
	fO = 0
	goto y
ej:
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo - 4
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	fJ = or
	goto ek
el:
	ot = *(*int32)(unsafe.Add(a, _consts[39]))
	bE = ot
	goto em
en:
	cX = 1
	m.StepsLeft = b - 1
	ov = Fn4221(m, bE, cX, cX)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == cX {
		goto eq
	}
	ap = ov
	goto eo
ep:
	fL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if fL&16384 != 0 {
		goto er
	}
	oy = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = bD
	fM = 1
es:
	*(*int32)(unsafe.Add(a, uint32(ap+12))) = fM
	fO = ap
	goto y
er:
	*(*int32)(unsafe.Add(a, uint32(ap))) = fL&-16744449 | 32768
	fM = bD
	goto es
bp:
	m.StepsLeft = b - 1
	oK = Fn6037(m, d, al, bF)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		g = al
		h = e
		i = bF
		j = c
		k = v
		l = d
		n = 17
		goto a
	}
	fQ = oK
	goto bq
br:
	fR = *(*int32)(unsafe.Add(a, _consts[44]))
	cY = base.B2i32(c != fR)
	if cY != 0 {
		aq = fR
		cZ = cY
		goto bs
	}
	o = 7
	p = e
	r = cY
	s = c
	t = v
	u = d
	goto b
bt:
	bG = 0
	oO = m.G1
	if oO == 2 {
		goto et
	}
	aL = e
	bI = 7
	c0 = bG
	fS = bG
eu:
	oX = m.G1
	if oX == 2 {
		goto ev
	}
	fT = bG
ew:
	o4 = m.G1
	if o4 == 0 {
		goto ex
	}
	ar = fS
	fV = bG
ey:
	o6 = m.G1
	if o6 == 0 {
		goto ez
	}
	as = bI
	c1 = c0
eA:
	o8 = m.G1
	fX = 0
	if base.B2i32(o8 == fX)|base.B2i32(fT == fX) != 0 {
		goto eB
	}
eC:
	pa = m.G1
	if pa == 0 {
		goto eD
	}
	c2 = as
	fY = c1
eE:
	pd = m.G1
	if pd == 0 {
		goto eF
	}
	f1 = c2
eG:
	c3 = f1
z:
	pe = m.G1
	if pe == 0 {
		goto eH
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	po = m.G1
	if po == 1 {
		g = aq
		h = e
		i = cZ
		j = c
		k = v
		l = d
		n = 18
		goto a
	}
	at = f2
	goto bu
et:
	oP = m.G2
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oR - 16
	oS = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(oS)))
	oT = *(*int32)(unsafe.Add(a, uint32(bH)))
	oU = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	oV = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	oW = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aL = oT
	bI = oU
	c0 = oV
	fS = oW
	goto eu
eI:
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = 0
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj + 4
	pk = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aL
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = ar
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn + 16
	f2 = 0
	goto A
ev:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 4
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	fT = o3
	goto ew
ex:
	o5 = m.G0
	fU = o5 - 16
	m.G0 = fU
	ar = fU
	fV = base.B2i32(bI != 99)
	goto ey
ez:
	if fV != 0 {
		c2 = bI
		fY = c0
		goto eE
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	o7 = *(*int32)(unsafe.Add(a, uint32(bJ)+376))
	*(*int32)(unsafe.Add(a, uint32(bJ)+380)) = o7
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = 0
	fW = ar + 12
	*(*int32)(unsafe.Add(a, uint32(bJ)+552)) = fW
	as = bJ
	c1 = fW
	goto eA
eB:
	m.StepsLeft = b - 1
	Fn2273(m, aL)
	a = m.M
	b = m.StepsLeft
	o9 = m.G1
	if o9 == 1 {
		goto eI
	}
	goto eC
eD:
	*(*int32)(unsafe.Add(a, uint32(as)+552)) = 0
	pb = *(*int32)(unsafe.Add(a, uint32(as)+384))
	*(*int32)(unsafe.Add(a, uint32(as)+380)) = pb
	pc = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	c3 = pc
	goto z
eF:
	fZ = c2<<2 + aL + 164
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if fY == 0 {
		c3 = f0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = 0
	f1 = f0
	goto eG
eH:
	m.G0 = ar + 16
	f2 = c3
	goto A
bv:
	f3 = v
	goto bw
bx:
	pr = m.G1
	if base.B2i32(pr == 0)|base.B2i32(f == 19) != 0 {
		goto eJ
	}
	gd = at
eK:
	bN = gd
	goto by
eJ:
	f4 = 0
	ps = m.G1
	if ps == 2 {
		goto eL
	}
	bL = at
	f6 = f4
eM:
	pz = m.G1
	if pz == 2 {
		goto eN
	}
	f7 = f4
eO:
	pG = m.G1
	if pG == 0 {
		goto eP
	}
	bM = f6
eQ:
	pI = m.G1
	f8 = 0
	if base.B2i32(pI == f8)|base.B2i32(f7 == f8) != 0 {
		goto eR
	}
	au = bM
eS:
	pL = m.G1
	if pL == 0 {
		goto eT
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	pW = m.G1
	if pW == 1 {
		g = aq
		h = e
		i = at
		j = c
		k = v
		l = d
		n = 19
		goto a
	}
	gd = gc
	goto eK
eL:
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv - 8
	pw = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(pw)))
	px = *(*int32)(unsafe.Add(a, uint32(f5)))
	py = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	bL = px
	f6 = py
	goto eM
eU:
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = 0
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR + 4
	pS = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = bL
	*(*int32)(unsafe.Add(a, uint32(gb)+4)) = bM
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV + 8
	gc = 0
	goto B
eN:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 4
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	f7 = pF
	goto eO
eP:
	pH = *(*int32)(unsafe.Add(a, _consts[39]))
	bM = pH
	goto eQ
eR:
	c4 = 1
	m.StepsLeft = b - 1
	pJ = Fn4221(m, bM, c4, c4)
	a = m.M
	b = m.StepsLeft
	pK = m.G1
	if pK == c4 {
		goto eU
	}
	au = pJ
	goto eS
eT:
	f9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if f9&16384 != 0 {
		goto eV
	}
	pM = *(*int32)(unsafe.Add(a, uint32(au+16)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = bL
	ga = 1
eW:
	*(*int32)(unsafe.Add(a, uint32(au+12))) = ga
	gc = au
	goto B
eV:
	*(*int32)(unsafe.Add(a, uint32(au))) = f9&-16744449 | 32768
	ga = bL
	goto eW
bz:
	m.StepsLeft = b - 1
	pY = Fn6037(m, d, aq, bN)
	a = m.M
	b = m.StepsLeft
	pZ = m.G1
	if pZ == 1 {
		g = aq
		h = e
		i = bN
		j = c
		k = v
		l = d
		n = 20
		goto a
	}
	gf = pY
	goto bA
bB:
	gg = *(*int32)(unsafe.Add(a, _consts[45]))
	c5 = base.B2i32(c != gg)
	if c5 != 0 {
		av = gg
		J = c5
		goto bC
	}
	o = 8
	p = e
	r = c5
	s = c
	t = v
	u = d
	goto b
bD:
	bO = 0
	p2 = m.G1
	if p2 == 2 {
		goto eX
	}
	aM = e
	bQ = 8
	c6 = bO
	gh = bO
eY:
	qb = m.G1
	if qb == 2 {
		goto eZ
	}
	gi = bO
e0:
	qi = m.G1
	if qi == 0 {
		goto e1
	}
	aw = gh
	gk = bO
e2:
	qk = m.G1
	if qk == 0 {
		goto e3
	}
	ax = bQ
	c7 = c6
e4:
	qm = m.G1
	gm = 0
	if base.B2i32(qm == gm)|base.B2i32(gi == gm) != 0 {
		goto e5
	}
e6:
	qo = m.G1
	if qo == 0 {
		goto e7
	}
	c8 = ax
	gn = c7
e8:
	qr = m.G1
	if qr == 0 {
		goto e9
	}
	gr = c8
fa:
	c9 = gr
C:
	qs = m.G1
	if qs == 0 {
		goto fb
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	qC = m.G1
	if qC == 1 {
		g = av
		h = e
		i = J
		j = c
		k = v
		l = d
		n = 21
		goto a
	}
	ay = gs
	goto bE
eX:
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 - 16
	p6 = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(p6)))
	p7 = *(*int32)(unsafe.Add(a, uint32(bP)))
	p8 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	p9 = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	qa = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aM = p7
	bQ = p8
	c6 = p9
	gh = qa
	goto eY
fc:
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = 0
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx + 4
	qy = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aM
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = aw
	qz = m.G2
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = qB + 16
	gs = 0
	goto D
eZ:
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe - 4
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	gi = qh
	goto e0
e1:
	qj = m.G0
	gj = qj - 16
	m.G0 = gj
	aw = gj
	gk = base.B2i32(bQ != 99)
	goto e2
e3:
	if gk != 0 {
		c8 = bQ
		gn = c6
		goto e8
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aM)))
	ql = *(*int32)(unsafe.Add(a, uint32(bR)+376))
	*(*int32)(unsafe.Add(a, uint32(bR)+380)) = ql
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = 0
	gl = aw + 12
	*(*int32)(unsafe.Add(a, uint32(bR)+552)) = gl
	ax = bR
	c7 = gl
	goto e4
e5:
	m.StepsLeft = b - 1
	Fn2273(m, aM)
	a = m.M
	b = m.StepsLeft
	qn = m.G1
	if qn == 1 {
		goto fc
	}
	goto e6
e7:
	*(*int32)(unsafe.Add(a, uint32(ax)+552)) = 0
	qp = *(*int32)(unsafe.Add(a, uint32(ax)+384))
	*(*int32)(unsafe.Add(a, uint32(ax)+380)) = qp
	qq = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	c9 = qq
	goto C
e9:
	gp = c8<<2 + aM + 164
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	if gn == 0 {
		c9 = gq
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = 0
	gr = gq
	goto fa
fb:
	m.G0 = aw + 16
	gs = c9
	goto D
bF:
	gt = J
	goto bG
bH:
	qF = m.G1
	if base.B2i32(qF == 0)|base.B2i32(f == 22) != 0 {
		goto fd
	}
	gD = ay
fe:
	aN = gD
	goto bI
fd:
	gu = 0
	qG = m.G1
	if qG == 2 {
		goto ff
	}
	bT = ay
	gw = gu
fg:
	qN = m.G1
	if qN == 2 {
		goto fh
	}
	gx = gu
fi:
	qU = m.G1
	if qU == 0 {
		goto fj
	}
	bU = gw
fk:
	qW = m.G1
	gy = 0
	if base.B2i32(qW == gy)|base.B2i32(gx == gy) != 0 {
		goto fl
	}
	az = bU
fm:
	qZ = m.G1
	if qZ == 0 {
		goto fn
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ra = m.G1
	if ra == 1 {
		g = av
		h = ay
		i = J
		j = c
		k = v
		l = d
		n = 22
		goto a
	}
	gD = gC
	goto fe
ff:
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ - 8
	qK = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(qK)))
	qL = *(*int32)(unsafe.Add(a, uint32(gv)))
	qM = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	bT = qL
	gw = qM
	goto fg
fo:
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = 0
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 + 4
	q6 = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = bT
	*(*int32)(unsafe.Add(a, uint32(gB)+4)) = bU
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 + 8
	gC = 0
	goto E
fh:
	qO = m.G2
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qQ - 4
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	gx = qT
	goto fi
fj:
	qV = *(*int32)(unsafe.Add(a, _consts[39]))
	bU = qV
	goto fk
fl:
	da = 1
	m.StepsLeft = b - 1
	qX = Fn4221(m, bU, da, da)
	a = m.M
	b = m.StepsLeft
	qY = m.G1
	if qY == da {
		goto fo
	}
	az = qX
	goto fm
fn:
	gz = *(*int32)(unsafe.Add(a, uint32(az)))
	if gz&16384 != 0 {
		goto fp
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(az+16)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = bT
	gA = 1
fq:
	*(*int32)(unsafe.Add(a, uint32(az+12))) = gA
	gC = az
	goto E
fp:
	*(*int32)(unsafe.Add(a, uint32(az))) = gz&-16744449 | 32768
	gA = bT
	goto fq
bJ:
	m.StepsLeft = b - 1
	rc = Fn6037(m, d, av, aN)
	a = m.M
	b = m.StepsLeft
	rd = m.G1
	if rd == 1 {
		g = av
		h = aN
		i = J
		j = c
		k = v
		l = d
		n = 23
		goto a
	}
	db = rc
	goto bK
W:
	rg = *(*int32)(unsafe.Add(a, _consts[40]))
	if rg != c {
		gF = bV
		y = bW
		z = bX
		q = c
		A = bY
		B = d
		goto ac
	}
	o = bV
	p = bW
	r = bX
	s = c
	t = bY
	u = d
	goto b
X:
	ri = *(*int32)(unsafe.Add(a, _consts[36]))
	b4 = ri
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5083(m, b4, 25179362, 0)
	a = m.M
	b = m.StepsLeft
	rk = m.G1
	if rk == 1 {
		g = b4
		h = bZ
		i = b0
		j = b1
		k = b2
		l = b3
		n = 24
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	rn = *(*int32)(unsafe.Add(a, _consts[37]))
	if rn == q {
		goto fr
	}
	ro = *(*int32)(unsafe.Add(a, _consts[41]))
	if ro == q {
		goto fs
	}
	rp = *(*int32)(unsafe.Add(a, _consts[42]))
	if rp == q {
		goto ft
	}
	rq = *(*int32)(unsafe.Add(a, _consts[43]))
	if rq == q {
		goto fu
	}
	rr = *(*int32)(unsafe.Add(a, _consts[44]))
	if rr == q {
		goto fv
	}
	gG = *(*int32)(unsafe.Add(a, _consts[45]))
	rs = base.B2i32(q != gG)
	if q != gG {
		dd = rs
		de = y
		b5 = z
		x = q
		b6 = A
		b7 = B
		goto e
	}
	o = 8
	p = y
	r = z
	s = q
	t = A
	u = B
	goto b
fr:
	o = 3
	p = y
	r = z
	s = q
	t = A
	u = B
	goto b
fs:
	o = 4
	p = y
	r = z
	s = q
	t = A
	u = B
	goto b
ft:
	o = 5
	p = y
	r = z
	s = q
	t = A
	u = B
	goto b
fu:
	o = 6
	p = y
	r = z
	s = q
	t = A
	u = B
	goto b
fv:
	o = 7
	p = y
	r = z
	s = q
	t = A
	u = B
	goto b
ae:
	if x == 2 {
		gY = 0
		goto al
	}
	ru = *(*int32)(unsafe.Add(a, _consts[46]))
	aO = 0
	rv = m.G0
	df = rv - 16
	if x == aO {
		goto c
	}
	if x&3 != 0 {
		goto c
	}
	rw = *(*int32)(unsafe.Add(a, uint32(x)))
	if rw&31 != 20 {
		goto c
	}
	rx = *(*int32)(unsafe.Add(a, uint32(x+16)))
	ca = rx
F:
	*(*int32)(unsafe.Add(a, uint32(aD))) = ca
	cb = ru
	dk = ca
	goto af
c:
	if 44799 < uint32(x) {
		goto fw
	}
	gH = 8
fx:
	b8 = int32(uint32(x) >> (uint(gH) % 32))
	if b8 == 0 {
		dj = aO
		goto G
	}
	ry = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(ry) <= uint32(b8) {
		dj = aO
		goto G
	}
	dg = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = dg
	gI = dg + 20
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(dg+16))))
	if rz&1 == 0 {
		goto fy
	}
	dh = gI
fz:
	gJ = int32(uint32(b8) >> 9)
	rB = *(*int32)(unsafe.Add(a, uint32(dh)))
	if uint32(rB) <= uint32(gJ) {
		b9 = aO
		goto H
	}
	rC = *(*int32)(unsafe.Add(a, uint32(dh+4)))
	di = *(*int32)(unsafe.Add(a, uint32(rC+gJ<<2)))
	if di == 0 {
		b9 = aO
		goto H
	}
	gK = di + 20
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(di+16))))
	if rD&1 == 0 {
		goto fA
	}
	gL = gK
fB:
	b9 = gL + b8&511<<3 + 8
H:
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = df + 12
	if b9 == 0 {
		goto fC
	}
	rF = *(*int32)(unsafe.Add(a, uint32(b9+4)))
	dj = rF
G:
	ca = dj
	goto F
fw:
	gH = 12
	goto fx
fy:
	rA = *(*int32)(unsafe.Add(a, uint32(gI)))
	dh = rA
	goto fz
fA:
	rE = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = rE
	goto fB
fC:
	ca = 0
	goto F
ag:
	m.StepsLeft = b - 1
	Fn5083(m, cb, 25387186, aD)
	a = m.M
	b = m.StepsLeft
	rH = m.G1
	if rH == 1 {
		g = cb
		h = dk
		i = b5
		j = x
		k = b6
		l = b7
		n = 25
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cc = 0
	rK = m.G1
	if rK == 2 {
		goto fD
	}
	aP = p
	ce = o
	dl = cc
	gM = cc
fE:
	rT = m.G1
	if rT == 2 {
		goto fF
	}
	gN = cc
fG:
	r0 = m.G1
	if r0 == 0 {
		goto fH
	}
	aA = gM
	gP = cc
fI:
	r2 = m.G1
	if r2 == 0 {
		goto fJ
	}
	aB = ce
	dm = dl
fK:
	r4 = m.G1
	gR = 0
	if base.B2i32(r4 == gR)|base.B2i32(gN == gR) != 0 {
		goto fL
	}
fM:
	r6 = m.G1
	if r6 == 0 {
		goto fN
	}
	dn = aB
	gS = dm
fO:
	r9 = m.G1
	if r9 == 0 {
		goto fP
	}
	gV = dn
fQ:
	do = gV
I:
	sa = m.G1
	if sa == 0 {
		goto fR
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	sk = m.G1
	if sk == 1 {
		g = o
		h = p
		i = r
		j = s
		k = t
		l = u
		n = 26
		goto a
	}
	gX = gW
	goto ak
fD:
	rL = m.G2
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = rN - 16
	rO = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(rO)))
	rP = *(*int32)(unsafe.Add(a, uint32(cd)))
	rQ = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	rR = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	rS = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aP = rP
	ce = rQ
	dl = rR
	gM = rS
	goto fE
fS:
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = 0
	sd = m.G2
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = sf + 4
	sg = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aP
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = aA
	sh = m.G2
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = sj + 16
	gW = 0
	goto J
fF:
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW - 4
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	gN = rZ
	goto fG
fH:
	r1 = m.G0
	gO = r1 - 16
	m.G0 = gO
	aA = gO
	gP = base.B2i32(ce != 99)
	goto fI
fJ:
	if gP != 0 {
		dn = ce
		gS = dl
		goto fO
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aP)))
	r3 = *(*int32)(unsafe.Add(a, uint32(cf)+376))
	*(*int32)(unsafe.Add(a, uint32(cf)+380)) = r3
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = 0
	gQ = aA + 12
	*(*int32)(unsafe.Add(a, uint32(cf)+552)) = gQ
	aB = cf
	dm = gQ
	goto fK
fL:
	m.StepsLeft = b - 1
	Fn2273(m, aP)
	a = m.M
	b = m.StepsLeft
	r5 = m.G1
	if r5 == 1 {
		goto fS
	}
	goto fM
fN:
	*(*int32)(unsafe.Add(a, uint32(aB)+552)) = 0
	r7 = *(*int32)(unsafe.Add(a, uint32(aB)+384))
	*(*int32)(unsafe.Add(a, uint32(aB)+380)) = r7
	r8 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	do = r8
	goto I
fP:
	gT = dn<<2 + aP + 164
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	if gS == 0 {
		do = gU
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = 0
	gV = gU
	goto fQ
fR:
	m.G0 = aA + 16
	gW = do
	goto J
am:
	m.G0 = aD + 16
	m.StepsLeft = b
	return gY
}
func Fn2848(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, c2, c3, c4, c5, c6, e, c7, c8, c9, da, db, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, G, a8, bN, bO, bP, bQ, bR, al, am int32
	var bS, bT, bU, bV, N, bW, o, dn, do, dp, dq, dr, ds, dt, p, du int32
	var dv, bX, bY, bZ, b0, dw, b1, dx, b2, b3, aw, b, a9, I, k, h int32
	var i, l, n, an, dy, dz, dA, b4, b5, ba, ax, J, dB, ay, az, dC int32
	var b6, dD, dE, aA, O, dF, dG, bb, dH, dI, b7, aB, d, K, dJ, aC int32
	var aD, dK, b8, dL, dM, ao, W, dN, bc, aE, b9, ca, cb, dO, cc, bd int32
	var aF, r, ap, dP, aG, aH, dQ, dR, dS, aI, aq, dT, dU, dV, cd, aJ int32
	var s, P, dW, aK, dX, aL, aM, dY, dZ, d0, be, bf, d1, ce, d2, d3 int32
	var cf, cg, X, aN, bg, d4, aO, aP, d5, d6, d7, bh, bi, d8, bj, ch int32
	var ci, bk, cj, ck, cl, bl, bm, cm, Y, aQ, d9, cn, co, aR, aS, bn int32
	var bo, ea, eb, ec, ar, Q, R, bp, bq, S, as, ed, br, bs, cp, at int32
	var ee, ef, aT, cq, bt, cr, eg, cs, bu, Z, aa, ab, ac, j, ad, ae int32
	var H, af, eh, ei, ct, ej, cu, cv, ag, cw, cx, ah, bv, au, av, cy int32
	var cz, cA, ai, aU, ek, cB, el, cC, bw, T, aV, em, aW, aX, en, eo int32
	var ep, aj, aY, eq, er, aZ, U, es, et, eu, L, ev, cD, V, a0, ew int32
	var a1, a2, ex, ey, ez, bx, a3, eA, cE, by, eB, cF, cG, cH, bz, cI int32
	var bA, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, eC int32
	var eD, a4, bB, bC, ak, bD, bE, bF, bG, bH, bI, bJ, bK, eE, cX, eF int32
	var cY, eG, bL, bM, a5, eH, a6, eI, eJ, eK, cZ, eL, a7, c0, eM, c1 int32
	var q, eN, t, u, v, w, x, y, z, A, B, C, D, E, F, eO int32
	var eP, eQ, eR, eS, eT, f, eU, eV, eW int32
	g = 0
	c2 = m.G1
	if c2 == 2 {
		goto f
	}
	G = l0
	a8 = l1
	bN = g
	bO = g
	bP = g
	bQ = g
	bR = g
	al = g
	am = g
	bS = g
	bT = g
	bU = g
	bV = g
	N = g
	bW = g
	o = g
g:
	dn = m.G1
	if dn == 2 {
		goto h
	}
	p = g
i:
	du = m.G1
	if du == 0 {
		goto j
	}
	aw = a8
	b = bN
	a9 = bO
	I = bP
	k = bQ
	h = bR
	i = bS
	l = bT
	n = bU
	an = bW
k:
	dy = m.G1
	if dy == 0 {
		goto l
	}
	ba = aw
	ax = a9
	J = bV
m:
	dB = m.G1
	if dB == 0 {
		goto n
	}
	ay = G
	az = ba
o:
	dC = m.G1
	b6 = 0
	if base.B2i32(dC == b6)|base.B2i32(p == b6) != 0 {
		goto p
	}
q:
	dE = m.G1
	if dE == 0 {
		q = az
		goto a
	}
	aA = ay
	O = az
r:
	dF = m.G1
	if dF == 0 {
		goto s
	}
	aB = ax
	d = al
	K = am
t:
	dJ = m.G1
	if dJ == 0 {
		goto u
	}
	aC = aA
	aD = O
v:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(p == 1) != 0 {
		goto w
	}
x:
	dM = m.G1
	if dM == 0 {
		q = aD
		goto a
	}
	ao = aC
	W = aD
y:
	dN = m.G1
	if dN == 0 {
		goto z
	}
	bd = aB
	aF = I
	r = J
	ap = N
A:
	dP = m.G1
	if dP == 0 {
		goto B
	}
	aG = ao
	aH = W
C:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(p == 2) != 0 {
		goto D
	}
E:
	dS = m.G1
	if dS == 0 {
		q = aH
		goto a
	}
	aI = aG
	aq = aH
F:
	dT = m.G1
	if dT == 0 {
		goto G
	}
	aJ = bd
	s = aF
	P = K
H:
	dW = m.G1
	if dW == 0 {
		goto I
	}
	aK = aJ
J:
	dX = m.G1
	if dX == 0 {
		goto K
	}
	aL = aI
	aM = aq
L:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(p == 3) != 0 {
		goto M
	}
N:
	d0 = m.G1
	if d0 == 0 {
		q = aM
		goto a
	}
	be = aL
	bf = aM
O:
	d1 = m.G1
	if d1 == 0 {
		goto P
	}
	X = aK
	aN = h
	bg = ap
Q:
	d4 = m.G1
	if d4 == 0 {
		goto R
	}
	aO = be
	aP = bf
S:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(p == 4) != 0 {
		goto T
	}
U:
	d7 = m.G1
	if d7 == 0 {
		q = aP
		goto a
	}
	bh = aO
	bi = aP
V:
	d8 = m.G1
	if d8 == 0 {
		goto W
	}
	bl = bh
	bm = bi
	cm = X
	Y = aN
	aQ = bg
X:
	d9 = m.G1
	if d9 == 0 {
		goto Y
	}
	aR = bl
	aS = bm
	bn = cm
	bo = s
Z:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(p == 5) != 0 {
		goto aa
	}
ab:
	ec = m.G1
	if ec == 0 {
		q = aS
		goto a
	}
	ar = aR
	Q = aS
	R = bn
	bp = bo
	bq = Y
	S = P
	as = aQ
d:
	ed = m.G1
	if ed == 0 {
		goto ac
	}
	Z = ar
	aa = Q
	ab = R
	ac = bp
	j = bq
	ad = d
	ae = S
	H = r
	af = as
c:
	eh = m.G1
	if eh == 0 {
		goto ad
	}
	cv = aa
	ag = ab
	cw = ac
	cx = ad
	ah = af
ae:
	bv = Z
	au = cv
	av = cw
	cy = k
	cz = cx
	cA = ae
	ai = n
	aU = o
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ek = m.G1
	if ek == 0 {
		goto ag
	}
	bw = cy
	T = cz
	aV = cA
ah:
	em = m.G1
	if em == 0 {
		goto ai
	}
	aW = bv
	aX = au
aj:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(p == 6) != 0 {
		goto ak
	}
al:
	ep = m.G1
	if ep == 0 {
		q = aX
		goto a
	}
	aj = aW
	aY = aX
am:
	eq = m.G1
	if eq == 0 {
		goto an
	}
	aZ = bw
	U = aV
ao:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(p == 7) != 0 {
		goto ap
	}
	L = aZ
aq:
	ev = m.G1
	if ev == 0 {
		goto ar
	}
	V = av
	a0 = aU
as:
	ew = m.G1
	if ew == 0 {
		goto at
	}
	a1 = aj
	a2 = aY
au:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(p == 8) != 0 {
		goto av
	}
aw:
	ez = m.G1
	if ez == 0 {
		q = a2
		goto a
	}
	bx = a1
	a3 = a2
ax:
	eA = m.G1
	if eA == 0 {
		goto ay
	}
	cJ = a3
	cK = T
	cL = ai
	cM = a0
az:
	cN = bx
	cO = cJ
	cP = ag
	cQ = V
	cR = L
	cS = cK
	cT = U
	cU = cL
	cV = ah
	cW = cM
aA:
	eC = m.G1
	if eC == 0 {
		goto aB
	}
aC:
	a4 = cN
	bB = cO
	bC = cP
	ak = cQ
	bD = cR
	bE = j
	bF = cS
	bG = cT
	bH = cU
	bI = H
	bJ = cV
	bK = cW
e:
	eE = m.G1
	if eE == 0 {
		goto aD
	}
	bL = a4
	bM = bB
	a5 = bD
aE:
	eH = m.G1
	if eH == 0 {
		goto aF
	}
	a6 = bM
aG:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(p == 9) != 0 {
		goto aH
	}
aI:
	eK = m.G1
	if eK == 0 {
		q = a6
		goto a
	}
	cZ = a6
aJ:
	eL = m.G1
	if eL == 0 {
		goto aK
	}
	c1 = cZ
aL:
	q = c1
a:
	eN = m.G1
	if eN == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + -64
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
	dj = *(*int32)(unsafe.Add(a, uint32(e)+52))
	dk = *(*int32)(unsafe.Add(a, uint32(e)+56))
	dl = *(*int32)(unsafe.Add(a, uint32(e)+60))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = c7
	a8 = dm
	bN = c8
	bO = c9
	bP = da
	bQ = db
	bR = dc
	al = de
	am = dd
	bS = df
	bT = dg
	bU = dh
	bV = di
	N = dj
	bW = dk
	o = dl
	goto g
b:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = F
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = E
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - -64
	m.StepsLeft = c
	return 0
h:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	p = dt
	goto i
j:
	dv = m.G0
	bX = dv - 144
	m.G0 = bX
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(G)+18)))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(G)+24)))
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+52))
	dw = *(*int32)(unsafe.Add(a, uint32(b0)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(G)+56))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	b2 = b1 + dx
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+7)))
	aw = base.B2i32(b3 <= a8)
	b = bX
	a9 = b3
	I = b0
	k = bY
	h = dw
	i = b1
	l = b2
	n = bZ
	an = bY + bZ<<1
	goto k
l:
	if aw != 0 {
		dz = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
		dA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
		b4 = dz | dA<<8
		b5 = h - 4
		ba = b4
		ax = base.B2i32(b4 <= b5)
		J = b5
		goto m
	}
	Z = G
	aa = aw
	ab = a9
	ac = I
	j = h
	ad = al
	ae = am
	H = h - 4
	af = N
	goto c
n:
	if ax != 0 {
		aA = G
		O = ba
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 75806
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25228170
	ay = b + 48
	az = 11
	goto o
p:
	m.StepsLeft = c - 1
	Fn2269(m, 11, 25303602, ay)
	a = m.M
	c = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		t = ay
		u = az
		v = ax
		w = I
		x = k
		y = h
		z = al
		A = am
		B = n
		C = J
		D = N
		E = o
		F = 0
		goto b
	}
	goto q
s:
	dG = base.B2i32(O == 0)
	if O == 0 {
		Z = aA
		aa = O
		ab = dG
		ac = I
		j = h
		ad = al
		ae = am
		H = J
		af = N
		goto c
	}
	bb = O + i
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+1)))
	b7 = dH<<8 | dI
	aB = base.B2i32(uint32(b7) <= uint32(J))
	d = b7
	K = bb
	goto t
u:
	if aB != 0 {
		ao = aA
		W = O
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 75809
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25228170
	aC = b - -64
	aD = 11
	goto v
w:
	m.StepsLeft = c - 1
	Fn2269(m, 11, 25303602, aC)
	a = m.M
	c = m.StepsLeft
	b8 = 1
	dL = m.G1
	if dL == b8 {
		t = aC
		u = aD
		v = aB
		w = I
		x = k
		y = h
		z = d
		A = K
		B = n
		C = J
		D = N
		E = o
		F = b8
		goto b
	}
	goto x
z:
	if d != 0 {
		goto aN
	}
	ca = N
aO:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	cc = cb | dO<<8
	bd = cb
	aF = base.B2i32(uint32(cc) < uint32(W))
	r = cc
	ap = ca
	goto A
aN:
	bc = d + i
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if aE != 0 {
		Z = ao
		aa = W
		ab = bc
		ac = I
		j = h
		ad = d
		ae = K
		H = J
		af = aE
		goto c
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+1)))
	if b9 != 0 {
		Z = ao
		aa = W
		ab = b9
		ac = I
		j = h
		ad = d
		ae = K
		H = J
		af = aE
		goto c
	}
	ca = aE
	goto aO
B:
	if aF != 0 {
		aI = ao
		aq = W
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 75817
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 25228170
	aG = b + 128
	aH = 11
	goto C
D:
	m.StepsLeft = c - 1
	Fn2269(m, 11, 25303602, aG)
	a = m.M
	c = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		t = aG
		u = aH
		v = bd
		w = aF
		x = k
		y = h
		z = d
		A = K
		B = n
		C = r
		D = ap
		E = o
		F = 2
		goto b
	}
	goto E
G:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(K)+3)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	cd = dU | dV<<8
	aJ = base.B2i32(d == 0)
	s = cd + aq
	P = cd
	goto H
I:
	if aJ != 0 {
		bl = aI
		bm = aq
		cm = aJ
		Y = h
		aQ = ap
		goto X
	}
	aK = base.B2i32(uint32(s) <= uint32(d))
	goto J
K:
	if aK != 0 {
		be = aI
		bf = aq
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 75820
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25228170
	aL = b + 96
	aM = 11
	goto L
M:
	m.StepsLeft = c - 1
	Fn2269(m, 11, 25303602, aL)
	a = m.M
	c = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		t = aL
		u = aM
		v = aK
		w = s
		x = k
		y = h
		z = d
		A = P
		B = n
		C = r
		D = ap
		E = o
		F = 3
		goto b
	}
	goto N
P:
	ce = d + i
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+2)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+3)))
	cf = d2<<8 | d3
	cg = d + cf
	X = cf
	aN = base.B2i32(cg <= h)
	bg = cg
	goto Q
R:
	if aN != 0 {
		bh = be
		bi = bf
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 75822
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25228170
	aO = b + 112
	aP = 11
	goto S
T:
	m.StepsLeft = c - 1
	Fn2269(m, 11, 25303602, aO)
	a = m.M
	c = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		t = aO
		u = aP
		v = X
		w = s
		x = k
		y = aN
		z = d
		A = P
		B = n
		C = r
		D = bg
		E = o
		F = 4
		goto b
	}
	goto U
W:
	bj = d - s
	ch = 0
	ci = base.B2i32(bj == ch)
	if ci == ch {
		goto aP
	}
	ck = s
	cl = ci
aQ:
	ar = bh
	Q = bi
	R = X
	bp = ck
	bq = bj
	S = X + P
	as = cl
	goto d
aP:
	bk = s + i
	cj = X + bk
	base.MemoryCopy(m, cj, bk, bj)
	ck = bk
	cl = cj
	goto aQ
Y:
	cn = 0
	co = base.B2i32(s <= Y)
	if s <= Y {
		ar = bl
		Q = bm
		R = cn
		bp = co
		bq = Y
		S = P
		as = aQ
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 75826
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25228170
	aR = b + 80
	aS = 11
	bn = cn
	bo = co
	goto Z
aa:
	m.StepsLeft = c - 1
	Fn2269(m, 11, 25303602, aR)
	a = m.M
	c = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		t = aR
		u = aS
		v = bn
		w = bo
		x = k
		y = Y
		z = d
		A = P
		B = n
		C = r
		D = aQ
		E = o
		F = 5
		goto b
	}
	goto ab
ac:
	br = S + r
	bs = Q - r
	if bs != 0 {
		goto aR
	}
aS:
	if n == 0 {
		a4 = ar
		bB = Q
		bC = R
		ak = br
		bD = k
		bE = bs
		bF = d
		bG = S
		bH = n
		bI = r
		bJ = as
		bK = o
		goto e
	}
	cp = i + an
	at = k + i
aT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(at+1))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	aT = ee | ef<<8
	if uint32(Q) <= uint32(aT) {
		goto aU
	}
	cq = S
aV:
	bt = aT + cq
	cr = 8
	eg = bt<<(uint(cr)%32) | int32(uint32(bt&65280)>>(uint(cr)%32))
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(eg)
	cs = bt
aW:
	bu = at + 2
	if uint32(bu) < uint32(cp) {
		at = bu
		goto aT
	}
	a4 = ar
	bB = Q
	bC = R
	ak = br
	bD = bu
	bE = aT
	bF = d
	bG = S
	bH = cs
	bI = cp
	bJ = as
	bK = o
	goto e
aR:
	base.MemoryCopy(m, br+i, i+r, bs)
	goto aS
aU:
	if uint32(d) <= uint32(aT) {
		cs = R
		goto aW
	}
	cq = R
	goto aV
ad:
	if n == 0 {
		goto aX
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	ej = *(*int32)(unsafe.Add(a, uint32(ac)))
	cu = *(*int32)(unsafe.Add(a, uint32(ej)+224))
	if j != 0 {
		goto aY
	}
aZ:
	cv = k + i
	ag = cu
	cw = j
	cx = ct
	ah = ei<<8 | ct
	goto ae
aX:
	cN = Z
	cO = aa
	cP = ab
	cQ = j
	cR = k
	cS = ad
	cT = ae
	cU = n
	cV = af
	cW = o
	goto aA
aY:
	base.MemoryCopy(m, cu, i, j)
	goto aZ
ag:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(au+1))))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	cC = cB | el<<8
	bw = cB
	T = cC
	aV = base.B2i32(cC <= H)
	goto ah
ai:
	if aV != 0 {
		aj = bv
		aY = au
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75859
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25228170
	aW = b + 16
	aX = 11
	goto aj
ak:
	m.StepsLeft = c - 1
	Fn2269(m, 11, 25303602, aW)
	a = m.M
	c = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		t = aW
		u = aX
		v = ag
		w = av
		x = bw
		y = j
		z = T
		A = aV
		B = ai
		C = H
		D = ah
		E = aU
		F = 6
		goto b
	}
	goto al
an:
	er = *(*int32)(unsafe.Add(a, uint32(aj)+76))
	aZ = er
	U = ag + T
	goto ao
ap:
	m.StepsLeft = c - 1
	et = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, aj, U)
	a = m.M
	c = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		t = aj
		u = aY
		v = ag
		w = av
		x = aZ
		y = j
		z = T
		A = U
		B = ai
		C = H
		D = ah
		E = aU
		F = 7
		goto b
	}
	L = et
	goto aq
ar:
	cD = av - L
	V = cD
	a0 = base.B2i32(cD < ah)
	goto as
at:
	if base.B2i32(a0 == 0)&base.B2i32(L+T <= j) != 0 {
		bx = aj
		a3 = aY
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 75865
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25228170
	a1 = b + 32
	a2 = 11
	goto au
av:
	m.StepsLeft = c - 1
	Fn2269(m, 11, 25303602, a1)
	a = m.M
	c = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		t = a1
		u = a2
		v = ag
		w = V
		x = L
		y = j
		z = T
		A = U
		B = ai
		C = H
		D = ah
		E = a0
		F = 8
		goto b
	}
	goto aw
ay:
	cE = 8
	by = int32(uint32(V&65280) >> (uint(cE) % 32))
	eB = by | V<<(uint(cE)%32)
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(eB)
	cF = 0
	cG = base.B2i32(L == cF)
	if cG == cF {
		goto a0
	}
	bz = cG
a1:
	cI = a3 + 2
	bA = ai - 1
	if bA != 0 {
		bv = bx
		au = cI
		av = V
		cy = L
		cz = bz
		cA = U
		ai = bA
		aU = by
		goto af
	}
	cJ = cI
	cK = bz
	cL = bA
	cM = by
	goto az
a0:
	cH = V + i
	base.MemoryCopy(m, cH, U, L)
	bz = cH
	goto a1
aB:
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+7)) = uint8(eD)
	goto aC
aD:
	cX = ak - an
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+7)))
	cY = cX + eF
	eG = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	bL = base.B2i32(cY == eG)
	bM = cY
	a5 = cX
	goto aE
aF:
	if bL != 0 {
		cZ = bM
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 75879
	*(*int32)(unsafe.Add(a, uint32(b))) = 25228170
	a6 = 11
	goto aG
aH:
	m.StepsLeft = c - 1
	Fn2269(m, 11, 25303602, b)
	a = m.M
	c = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		t = bL
		u = a6
		v = bC
		w = ak
		x = a5
		y = bE
		z = bF
		A = bG
		B = bH
		C = bI
		D = bJ
		E = bK
		F = 9
		goto b
	}
	goto aI
aK:
	a7 = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+1)) = uint16(a7)
	c0 = 8
	eM = ak<<(uint(c0)%32) | int32(uint32(ak&65280)>>(uint(c0)%32))
	*(*uint16)(unsafe.Add(a, uint32(l)+5)) = uint16(eM)
	if a5 == a7 {
		q = a7
		goto a
	}
	base.MemoryFill(m, i+an, int32(0), a5)
	c1 = a7
	goto aL
aM:
	m.G0 = b + 144
	m.StepsLeft = c
	return q
}
func Fn2923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, dI, dJ, dK, dL, dM, w, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var d, b0, b1, y, z, bi, K, b2, D, dW, dX, dY, dZ, d0, d1, d2 int32
	var e, d3, d4, b3, d5, d6, am, c, E, d7, b4, d8, d9, b5, ea, b6 int32
	var b7, L, an, eb, ec, ao, ed, ee, ap, ef, eg, b8, eh, bj, ei, ej int32
	var b9, ek, el, ca, cb, cc, cd, bk, em, en, aq, eo, ep, ce, aa, eq int32
	var cf, cg, N, ar, er, es, as, et, eu, at, ev, ew, ex, bl, ey, ez int32
	var ch, eA, eB, ci, cj, ck, cl, bm, eC, eD, au, eE, eF, cm, bn, eG int32
	var cn, av, eH, eI, eJ, eK, co, cp, cq, cr, ab, O, P, cs, bo, eL int32
	var ct, A, aw, eM, cu, cv, ax, ay, eN, cw, cx, eO, bp, bq, br, bs int32
	var eP, cy, eQ, eR, cz, cA, ac, Q, eS, cB, az, aA, eT, eU, eV, ad int32
	var eW, R, S, T, eX, cC, cD, cE, bt, cF, cG, cH, eY, eZ, cI, cJ int32
	var cK, cL, aB, bu, U, r, u, e0, bv, e1, e2, aC, e3, e4, e5, e6 int32
	var e7, e8, aD, e9, fa, fb, H, bw, aE, fc, fd, fe, ff, fg, fh, fi int32
	var fj, fk, cM, fl, fm, ae, fn, cN, fo, fp, fq, fr, fs, ft, fu, fv int32
	var fw, aF, fx, fy, fz, fA, fB, cO, aG, aH, fC, aI, aJ, fD, cP, fE int32
	var fF, fG, fH, fI, aK, fJ, fK, fL, fM, bx, by, aL, cQ, fN, fO, fP int32
	var fQ, fR, fS, fT, cR, fU, fV, bz, bA, fW, cS, fX, fY, fZ, f0, f1 int32
	var f2, f3, f4, aM, f5, f6, f7, f8, cT, cU, f9, ga, cV, bB, p, gb int32
	var V, gc, aN, gd, aO, ge, cW, aP, gf, bC, W, cX, cY, cZ, c0, bD int32
	var c1, c2, c3, bE, c4, c5, gg, af, c6, B, bF, gh, gi, gj, c7, c8 int32
	var c9, da, gk, db, dc, aQ, aR, bG, gl, gm, gn, gp, gq, gr, aS, gs int32
	var gt, gu, I, bH, aT, gv, gw, gx, gy, gz, gA, gB, gC, gD, dd, gE int32
	var gF, ag, gG, de, gH, gI, gJ, gK, gL, gM, gN, gO, gP, aU, gQ, gR int32
	var gS, gT, ah, X, s, gU, df, aV, aW, gV, aX, aY, gW, dg, gX, gY int32
	var gZ, g0, g1, aZ, g2, g3, g4, g5, bI, bJ, a0, dh, g6, g7, g8, g9 int32
	var ha, hb, hc, di, hd, he, bK, bL, hf, dj, hg, hh, hi, hj, hk, hl int32
	var hm, hn, a1, ho, hp, hq, hr, dk, bM, hs, dl, a2, J, ht, hu, bN int32
	var dm, hv, hw, dn, ai, hx, bO, hy, hz, hA, hB, hC, a3, hD, hE, hF int32
	var q, do, dp, hG, hH, hI, hJ, hK, hL, hM, a4, hN, dq, aj, a5, hO int32
	var dr, hP, ds, hQ, hR, bP, hS, bQ, hT, hU, dt, hV, du, F, hW, hX int32
	var hY, dv, hZ, h0, h1, h2, h3, dw, dx, h4, h5, h6, bR, bS, h7, h8 int32
	var h9, ia, ib, ic, a6, id, ie, ig, bT, ih, bU, ii, a7, a8, ij, ik int32
	var dy, dz, v, il, im, a9, ba, in, dA, io, ip, C, iq, ir, bb, is int32
	var it, bc, iu, iv, iw, bV, ix, iy, iz, iA, iB, dB, dC, dD, ak, iC int32
	var iD, bd, iE, iF, iG, al, iH, iI, be, iJ, iK, iL, bf, iM, iN, iO int32
	var iP, bW, iQ, bX, iR, iS, iT, dE, bg, iU, f, g, h, i, j, k int32
	var l, n, iV, iW, iX, iY, iZ, i0, x, i1, i2, i3 int32
	var i4, G, i5, Y, t, i6, dF, bY, i7, dG, bZ, i8, dH, i9, bh, o int64
	_, _, _, _, _, _ = ej, ek, ez, eA, iy, iA
	Z = 0
	dI = m.G1
	if dI == 2 {
		goto o
	}
	d = l0
	b0 = l1
	b1 = l2
	y = l3
	z = l4
	bi = Z
	K = Z
	b2 = Z
	D = Z
	G = 0
p:
	dW = m.G1
	if dW == 2 {
		goto q
	}
	e = Z
r:
	d3 = m.G1
	if d3 == 0 {
		goto s
	}
	am = b0
	c = b1
	E = b2
t:
	d7 = m.G1
	b4 = 0
	if base.B2i32(d7 == b4)|base.B2i32(e == b4) != 0 {
		goto u
	}
	b5 = am
v:
	ea = m.G1
	if ea == 0 {
		goto w
	}
	L = b5
	an = bi
x:
	eb = m.G1
	if eb == 0 {
		goto y
	}
	ao = an
z:
	ed = m.G1
	if ed == 0 {
		goto A
	}
	ap = ao
B:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	bj = ap
D:
	ei = m.G1
	if ei == 0 {
		goto E
	}
	cb = bj
	cc = K
F:
	cd = cb
	bk = cc
G:
	em = m.G1
	if em == 0 {
		goto H
	}
	aq = cd
I:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
K:
	ce = aq
	aa = bk
L:
	eq = m.G1
	if eq == 0 {
		goto M
	}
	N = L
	ar = ce
N:
	er = m.G1
	if er == 0 {
		goto O
	}
	as = ar
P:
	et = m.G1
	if et == 0 {
		goto Q
	}
	at = as
R:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
	bl = at
T:
	ey = m.G1
	if ey == 0 {
		goto U
	}
	cj = bl
	ck = aa
V:
	cl = cj
	bm = ck
W:
	eC = m.G1
	if eC == 0 {
		goto X
	}
	au = cl
Y:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(e == 4) != 0 {
		goto Z
	}
aa:
	cm = au
	bn = bm
ab:
	eG = m.G1
	if eG == 0 {
		goto ac
	}
	av = N
ad:
	eH = m.G1
	if eH == 0 {
		goto ae
	}
	cp = av
	cq = cm
	Y = G
af:
	cr = cp
	ab = y
	O = z
	P = cq
	cs = bn
	bo = D
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = m.G1
	if eL == 0 {
		goto ah
	}
	A = cr
	aw = cs
ai:
	eM = m.G1
	if eM == 0 {
		goto aj
	}
	ax = aw
	ay = bo
ak:
	eN = m.G1
	if eN == 0 {
		goto al
	}
	br = ax
	bs = ay
am:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 5) != 0 {
		goto an
	}
	cz = A
ao:
	cA = br
	ac = bs
	Q = cz
ap:
	eS = m.G1
	if eS == 0 {
		goto aq
	}
	az = Q
	aA = cA
ar:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 6) != 0 {
		goto as
	}
	ad = az
at:
	eW = m.G1
	if eW == 0 {
		goto au
	}
	R = ad
	S = aA
	T = ac
b:
	eX = m.G1
	if eX == 0 {
		goto av
	}
	cF = ab
	cG = O
	cH = P
aw:
	eY = m.G1
	if eY != 0 {
		goto ax
	}
	eZ = base.B2i32(Y == 0)
	if Y == 0 {
		goto ay
	}
	cI = 25201028
az:
	cJ = eZ
	cK = cI
aA:
	cL = cJ
	aB = cF
	bu = cG
	U = S
	r = T
	t = Y
	u = cK
aB:
	e0 = m.G1
	if e0 == 0 {
		goto aC
	}
	aC = cL
aD:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(e == 7) != 0 {
		goto aE
	}
aF:
	fB = m.G1
	if fB == 0 {
		goto aG
	}
	aG = aC
	aH = bu
aH:
	fC = m.G1
	if fC == 0 {
		goto aI
	}
	aI = aG
	aJ = aB
aJ:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(e == 8) != 0 {
		goto aK
	}
aL:
	cT = aI
	cU = aJ
aM:
	f9 = m.G1
	if f9 == 0 {
		goto aN
	}
	bB = cT
	p = aH
aO:
	gb = m.G1
	if gb == 0 {
		goto aP
	}
	aQ = bB
	aR = cU
	bG = U
aQ:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(e == 9) != 0 {
		goto aR
	}
aS:
	ah = aQ
	X = aR
	s = bG
c:
	gU = m.G1
	if gU == 0 {
		goto aT
	}
	aV = ah
	aW = p
aU:
	gV = m.G1
	if gV == 0 {
		goto aV
	}
	aX = aV
	aY = X
aW:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(e == 10) != 0 {
		goto aX
	}
aY:
	dk = aX
	bM = aY
aZ:
	hs = m.G1
	if hs == 0 {
		goto a0
	}
	a2 = dk
	J = aW
a1:
	ht = m.G1
	if ht == 0 {
		goto a2
	}
	ai = a2
a3:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(e == 11) != 0 {
		goto a4
	}
	bU = J
a5:
	ii = m.G1
	if ii == 0 {
		dz = ai
		v = bU
		goto a6
	}
	a7 = ai
	a8 = bU
f:
	ij = m.G1
	if ij == 0 {
		goto a7
	}
	dy = a8
a8:
	dz = a7
	v = dy
a6:
	il = m.G1
	if il == 0 {
		goto a9
	}
	a9 = dz
	ba = bM
ba:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(e == 12) != 0 {
		goto bb
	}
	C = a9
bc:
	iq = m.G1
	if iq == 0 {
		goto bd
	}
	bb = ba
be:
	is = m.G1
	if is == 0 {
		goto bf
	}
	bc = bb
bg:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(e == 13) != 0 {
		goto bh
	}
	bV = u
bi:
	ix = m.G1
	if ix == 0 {
		goto bj
	}
	dC = bc
bk:
	dD = dC
	ak = bV
bl:
	iC = m.G1
	if iC == 0 {
		goto bm
	}
	bd = dD
bn:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(e == 14) != 0 {
		goto bo
	}
bp:
	iG = m.G1
	if iG != 0 {
		goto bq
	}
	al = base.B2i32(C == 0)
br:
	iH = m.G1
	if iH == 0 {
		goto bs
	}
	be = d
bt:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(e == 15) != 0 {
		goto bu
	}
	bf = be
bv:
	iM = m.G1
	if iM == 0 {
		goto bw
	}
bx:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(e == 16) != 0 {
		goto by
	}
	bW = bf
bz:
	iQ = m.G1
	if iQ == 0 {
		goto bA
	}
	bX = bW
bB:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(e == 17) != 0 {
		goto bC
	}
	dE = C
bD:
	bg = dE
g:
	iU = m.G1
	if iU == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 44
	dM = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(w)))
	dO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(w)+24))
	dT = *(*int32)(unsafe.Add(a, uint32(w)+28))
	dU = *(*int32)(unsafe.Add(a, uint32(w)+32))
	i4 = *(*int64)(unsafe.Add(a, uint32(w)+36))
	dV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = dN
	b0 = dV
	b1 = dO
	y = dP
	z = dQ
	bi = dR
	K = dS
	b2 = dT
	D = dU
	G = i4
	goto p
a:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = n
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(x)+36)) = o
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 44
	m.StepsLeft = b
	return 0
q:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	e = d2
	goto r
s:
	d4 = m.G0
	b3 = d4 - 80
	m.G0 = b3
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = d6
	c = b3
	E = d5
	goto t
u:
	m.StepsLeft = b - 1
	d8 = Fn2341(m, am)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		f = d
		g = am
		h = y
		i = z
		j = bi
		k = K
		l = D
		o = G
		n = 0
		goto a
	}
	b5 = d8
	goto v
w:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = b7
	an = base.B2i32(b7 == b6)
	goto x
y:
	if an != 0 {
		ce = an
		aa = K
		goto L
	}
	ec = *(*int32)(unsafe.Add(a, _consts[47]))
	ao = base.B2i32(ec == 0)
	goto z
A:
	if ao != 0 {
		cd = ao
		bk = K
		goto G
	}
	ee = *(*int32)(unsafe.Add(a, _consts[48]))
	ap = ee
	goto B
C:
	m.StepsLeft = b - 1
	eg = m.T0[ap].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	eh = m.G1
	if eh == b8 {
		f = d
		g = L
		h = y
		i = z
		j = ap
		k = K
		l = D
		o = G
		n = b8
		goto a
	}
	bj = eg
	goto D
E:
	ej = 28484856
	b9 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = b9 - bj
	ek = 28484892
	el = *(*int32)(unsafe.Add(a, _consts[50]))
	ca = el - 1
	*(*int32)(unsafe.Add(a, _consts[50])) = ca
	cb = ca
	cc = b9
	goto F
H:
	en = *(*int32)(unsafe.Add(a, _consts[51]))
	aq = en
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		f = d
		g = L
		h = y
		i = z
		j = aq
		k = bk
		l = D
		o = G
		n = 2
		goto a
	}
	goto K
M:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	N = cg
	ar = base.B2i32(cg == cf)
	goto N
O:
	if ar != 0 {
		cm = ar
		bn = aa
		goto ab
	}
	es = *(*int32)(unsafe.Add(a, _consts[47]))
	as = base.B2i32(es == 0)
	goto P
Q:
	if as != 0 {
		cl = as
		bm = aa
		goto W
	}
	eu = *(*int32)(unsafe.Add(a, _consts[48]))
	at = eu
	goto R
S:
	m.StepsLeft = b - 1
	ew = m.T0[at].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		f = d
		g = N
		h = y
		i = z
		j = at
		k = aa
		l = D
		o = G
		n = 3
		goto a
	}
	bl = ew
	goto T
U:
	ez = 28484856
	ch = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = ch - bl
	eA = 28484892
	eB = *(*int32)(unsafe.Add(a, _consts[50]))
	ci = eB - 1
	*(*int32)(unsafe.Add(a, _consts[50])) = ci
	cj = ci
	ck = ch
	goto V
X:
	eD = *(*int32)(unsafe.Add(a, _consts[51]))
	au = eD
	goto Y
Z:
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		f = d
		g = N
		h = y
		i = z
		j = au
		k = bm
		l = D
		o = G
		n = 4
		goto a
	}
	goto aa
ac:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cn
	av = base.B2i32(cn < y)
	goto ad
ae:
	if av == 0 {
		cL = av
		aB = y
		bu = z
		U = bn
		r = D
		t = G
		u = 25312814
		goto aB
	}
	eI = *(*int32)(unsafe.Add(a, uint32(z)))
	i5 = int64(*(*uint16)(unsafe.Add(a, uint32(eI)+16)))
	eJ = *(*int32)(unsafe.Add(a, uint32(E)+16))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+5)))
	co = base.B2i32(eK&32 == 0)<<2 + d
	cp = co
	cq = co + 16
	Y = int64(1) << (uint(i5) % 64) & 6147507316352636240
	goto af
ah:
	ct = *(*int32)(unsafe.Add(a, uint32(O)))
	A = ct
	aw = base.B2i32(ct == 0)
	goto ai
aj:
	if aw != 0 {
		R = A
		S = aw
		T = bo
		goto b
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	cv = 514
	ax = cu
	ay = base.B2i32(cu&cv != cv)
	goto ak
al:
	if ay != 0 {
		bp = ay
		goto j
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(A)+18)))
	cx = base.B2i32(cw != 1)
	if cw != 1 {
		bp = cx
		goto j
	}
	eO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cA = ax
	ac = cx
	Q = eO
	goto ap
j:
	bq = ax & 1
	if bq != 0 {
		R = A
		S = bq
		T = bp
		goto b
	}
	br = bq
	bs = bp
	goto am
an:
	cy = 1
	m.StepsLeft = b - 1
	eQ = Fn2296(m, A, cy)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == cy {
		f = d
		g = A
		h = ab
		i = O
		j = P
		k = br
		l = bs
		o = Y
		n = 5
		goto a
	}
	cz = eQ
	goto ao
aq:
	cB = base.B2i32(Q == 0)
	if Q == 0 {
		R = Q
		S = cB
		T = ac
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q
	az = c + 48
	aA = cB
	goto ar
as:
	m.StepsLeft = b - 1
	eU = Fn2308(m, 25208853, az)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		f = d
		g = az
		h = ab
		i = O
		j = P
		k = aA
		l = ac
		o = Y
		n = 6
		goto a
	}
	ad = eU
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(P))) = ad
	if ad != 0 {
		R = ad
		S = aA
		T = ac
		goto b
	}
	bg = 7
	goto g
av:
	cC = 4
	cD = P + cC
	cE = O + cC
	bt = ab - 1
	if bt != 0 {
		cr = R
		ab = bt
		O = cE
		P = cD
		cs = S
		bo = T
		goto ag
	}
	cF = bt
	cG = cE
	cH = cD
	goto aw
ax:
	cJ = R
	cK = cH
	goto aA
ay:
	cI = 25312814
	goto az
aC:
	bv = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(bv)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bv
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bv
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+132))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e2
	aC = c + 56
	goto aD
aE:
	e4 = m.G1
	if e4 == 2 {
		goto bF
	}
	H = aC
	bw = 25379471
	aE = 7
	dF = 0
bG:
	fc = m.G1
	if fc != 0 {
		goto bH
	}
	bY = base.I64_extend_i32_s(aE)
bI:
	fd = m.G1
	fe = m.G1
	if fe == 2 {
		goto bJ
	}
	cM = 0
bK:
	if base.B2i32(fd == 0)|base.B2i32(cM == 0) != 0 {
		goto bL
	}
	ae = aE
bM:
	fn = m.G1
	cN = 0
	if base.B2i32(fn == cN)&base.B2i32(cN < ae) != 0 {
		goto bN
	}
k:
	fA = m.G1
	if fA == 1 {
		f = d
		g = aC
		h = aB
		i = bu
		j = u
		k = U
		l = r
		o = t
		n = 7
		goto a
	}
	goto aF
bF:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 20
	e8 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	fa = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	i6 = *(*int64)(unsafe.Add(a, uint32(aD)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	H = e9
	bw = fb
	aE = fa
	dF = i6
	goto bG
bO:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = H
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(aF)+12)) = bY
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 20
	goto k
bH:
	bY = dF
	goto bI
bJ:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	cM = fk
	goto bK
bL:
	m.StepsLeft = b - 1
	fl = Fn2297(m, H, bY)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		goto bO
	}
	ae = fl
	goto bM
bN:
	if ae != 0 {
		goto bP
	}
bQ:
	fq = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ae + fq
	goto k
bP:
	fo = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(H)+16))
	base.MemoryCopy(m, fo+fp, bw, ae)
	goto bQ
aG:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aG = base.B2i32(cO == 0)
	aH = cO
	goto aH
aI:
	if aG != 0 {
		cT = aG
		cU = aB
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aH
	aI = c + 56
	aJ = c + 32
	goto aJ
aK:
	cP = 0
	fE = m.G1
	if fE == 2 {
		goto bR
	}
	bx = aI
	by = 25348397
	aL = aJ
	cQ = cP
bS:
	fN = m.G1
	if fN == 2 {
		goto bT
	}
	cR = cP
bU:
	fU = m.G1
	if fU == 0 {
		goto bV
	}
	bA = cQ
bW:
	fW = m.G1
	cS = 0
	if base.B2i32(fW == cS)|base.B2i32(cR == cS) != 0 {
		goto bX
	}
bY:
	fY = m.G1
	if fY == 0 {
		goto bZ
	}
l:
	f8 = m.G1
	if f8 == 1 {
		f = d
		g = aI
		h = aJ
		i = aH
		j = u
		k = U
		l = r
		o = t
		n = 8
		goto a
	}
	goto aL
bR:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 16
	fI = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	fK = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	bx = fJ
	by = fK
	aL = fL
	cQ = fM
	goto bS
b0:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = 0
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bx
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bA
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 16
	goto l
bT:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	cR = fT
	goto bU
bV:
	fV = m.G0
	bz = fV - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = aL
	bA = bz
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn2292(m, bx, by, aL)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		goto b0
	}
	goto bY
bZ:
	m.G0 = bA + 16
	goto l
aN:
	ga = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(ga)))
	bB = base.B2i32(cV == 0)
	p = cV
	goto aO
aP:
	if bB == 0 {
		goto b1
	}
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	da = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gk = base.B2i32(uint32(c9) < uint32(da))
	if uint32(c9) < uint32(da) {
		ah = c8
		X = gk
		s = U
		goto c
	}
	db = c8
	dc = U
b2:
	aQ = db
	aR = c + 56
	bG = dc
	goto aQ
b1:
	V = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if p&3 == 0 {
		W = p
		goto d
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if gc == 0 {
		goto b3
	}
	aN = p + 1
	if aN&3 == 0 {
		W = aN
		goto d
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if gd == 0 {
		af = aN
		goto e
	}
	aO = p + 2
	if aO&3 == 0 {
		W = aO
		goto d
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if ge == 0 {
		af = aO
		goto e
	}
	cW = 3
	aP = p + cW
	if aP&cW == 0 {
		W = aP
		goto d
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if gf == 0 {
		af = aP
		goto e
	}
	bC = p + 4
	if bC&3 != 0 {
		af = bC
		goto e
	}
	W = bC
d:
	cX = W - 5
	cY = W - 4
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = 4
	c0 = cX + cZ
	bD = cY + cZ
	c1 = *(*int32)(unsafe.Add(a, uint32(bD)))
	c2 = -2139062144
	if (16843008-c1|c1)&c2 == c2 {
		cX = c0
		cY = bD
		goto b4
	}
	c3 = c0
	bE = bD
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = 1
	c5 = c3 + c4
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if gg != 0 {
		c3 = c5
		bE = bE + c4
		goto b5
	}
	af = c5
e:
	c6 = af - p
b6:
	B = c6 & 1073741823
	bF = V + B
	gh = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if uint32(gh) <= uint32(bF) {
		db = B
		dc = V
		goto b2
	}
	if B == 0 {
		ah = B
		X = bF
		s = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bF
	gi = base.B2i32(B == 0)
	if B == 0 {
		ah = B
		X = gi
		s = V
		goto c
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	c7 = V + gj
	base.MemoryCopy(m, c7, p, B)
	ah = B
	X = c7
	s = V
	goto c
b3:
	c6 = 0
	goto b6
aR:
	gm = m.G1
	if gm == 2 {
		goto b7
	}
	I = aR
	bH = p
	aT = aQ
	dG = 0
b8:
	gv = m.G1
	if gv != 0 {
		goto b9
	}
	bZ = base.I64_extend_i32_s(aT)
ca:
	gw = m.G1
	gx = m.G1
	if gx == 2 {
		goto cb
	}
	dd = 0
cc:
	if base.B2i32(gw == 0)|base.B2i32(dd == 0) != 0 {
		goto cd
	}
	ag = aT
ce:
	gG = m.G1
	de = 0
	if base.B2i32(gG == de)&base.B2i32(de < ag) != 0 {
		goto cf
	}
m:
	gT = m.G1
	if gT == 1 {
		f = d
		g = aQ
		h = aR
		i = p
		j = u
		k = bG
		l = r
		o = t
		n = 9
		goto a
	}
	goto aS
b7:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 20
	gr = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = *(*int32)(unsafe.Add(a, uint32(aS)))
	gt = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	i7 = *(*int64)(unsafe.Add(a, uint32(aS)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	I = gs
	bH = gu
	aT = gt
	dG = i7
	goto b8
cg:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = 0
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = I
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(aU)+12)) = bZ
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 20
	goto m
b9:
	bZ = dG
	goto ca
cb:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	dd = gD
	goto cc
cd:
	m.StepsLeft = b - 1
	gE = Fn2297(m, I, bZ)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		goto cg
	}
	ag = gE
	goto ce
cf:
	if ag != 0 {
		goto ch
	}
ci:
	gJ = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ag + gJ
	goto m
ch:
	gH = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(I)+16))
	base.MemoryCopy(m, gH+gI, bH, ag)
	goto ci
aT:
	df = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aV = base.B2i32(df == 0)
	aW = df
	goto aU
aV:
	if aV != 0 {
		dk = aV
		bM = X
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aW
	aX = c + 56
	aY = c + 16
	goto aW
aX:
	dg = 0
	gX = m.G1
	if gX == 2 {
		goto cj
	}
	bI = aX
	bJ = u
	a0 = aY
	dh = dg
ck:
	g6 = m.G1
	if g6 == 2 {
		goto cl
	}
	di = dg
cm:
	hd = m.G1
	if hd == 0 {
		goto cn
	}
	bL = dh
co:
	hf = m.G1
	dj = 0
	if base.B2i32(hf == dj)|base.B2i32(di == dj) != 0 {
		goto cp
	}
cq:
	hh = m.G1
	if hh == 0 {
		goto cr
	}
n:
	hr = m.G1
	if hr == 1 {
		f = d
		g = aX
		h = aY
		i = aW
		j = u
		k = s
		l = r
		o = t
		n = 10
		goto a
	}
	goto aY
cj:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 16
	g1 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	g3 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	bI = g2
	bJ = g3
	a0 = g4
	dh = g5
	goto ck
cs:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = 0
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = bI
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = bL
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 16
	goto n
cl:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	di = hc
	goto cm
cn:
	he = m.G0
	bK = he - 16
	m.G0 = bK
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = a0
	bL = bK
	goto co
cp:
	m.StepsLeft = b - 1
	Fn2292(m, bI, bJ, a0)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		goto cs
	}
	goto cq
cr:
	m.G0 = bL + 16
	goto n
a0:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a2 = base.B2i32(dl == 0)
	J = dl
	goto a1
a2:
	if a2 != 0 {
		a7 = a2
		a8 = J
		goto f
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(J+hu))) = uint8(bN)
	dm = *(*int32)(unsafe.Add(a, uint32(c)+68))
	hv = base.B2i32(dm == bN)
	if dm == bN {
		a7 = hv
		a8 = J
		goto f
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+77)))
	dn = hw & 4
	if dn != 0 {
		a7 = dn
		a8 = J
		goto f
	}
	ai = c + 56
	goto a3
a4:
	bO = 0
	hy = m.G1
	if hy == 2 {
		goto ct
	}
	q = ai
	do = bO
	dp = bO
	dH = 0
cu:
	hG = m.G1
	if hG == 2 {
		goto cv
	}
	a4 = bO
cw:
	hN = m.G1
	if hN == 0 {
		goto cx
	}
	aj = do
	a5 = dp
	bh = dH
cy:
	hO = m.G1
	if a5 != 0 {
		goto cz
	}
	dr = 1
cA:
	if dr != 0 {
		goto cB
	}
	bQ = aj
cC:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(a4 == 1) != 0 {
		goto cD
	}
	du = bQ
cE:
	F = du
cF:
	hW = m.G1
	hX = m.G1
	if hX != 0 {
		goto cG
	}
	if F != 0 {
		goto cH
	}
	h2 = 7
	*(*uint8)(unsafe.Add(a, uint32(q)+20)) = uint8(h2)
	h3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dw = base.B2i32(h3 == 0)
cI:
	if dw != 0 {
		goto cJ
	}
	dx = 1
cK:
	if dx != 0 {
		goto cL
	}
cM:
	h6 = m.G1
	if h6 == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ih = m.G1
	if ih == 1 {
		f = d
		g = ai
		h = bM
		i = J
		j = u
		k = s
		l = r
		o = t
		n = 11
		goto a
	}
	bU = bT
	goto a5
ct:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 20
	hC = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(hC)))
	hD = *(*int32)(unsafe.Add(a, uint32(a3)))
	hE = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	i8 = *(*int64)(unsafe.Add(a, uint32(a3)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	q = hD
	do = hF
	dp = hE
	dH = i8
	goto cu
i:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = bS
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = q
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(a6)+12)) = bh
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 20
	bT = 0
	goto h
cv:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	a4 = hM
	goto cw
cx:
	i9 = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	dq = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = dq
	a5 = base.B2i32(dq == 0)
	bh = i9 + 1
	goto cy
cz:
	dr = hO
	goto cA
cB:
	hP = m.G1
	ds = 0
	if base.B2i32(hP == ds)|base.B2i32(a4 == ds) != 0 {
		goto cO
	}
	bP = aj
cP:
	hS = m.G1
	if hS == 0 {
		F = bP
		goto cF
	}
	bQ = bP
	goto cC
cO:
	m.StepsLeft = b - 1
	hQ = Fn2303(m, aj, bh)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		bR = aj
		bS = 0
		goto i
	}
	bP = hQ
	goto cP
cD:
	m.StepsLeft = b - 1
	hU = Fn2287(m, bh)
	a = m.M
	b = m.StepsLeft
	dt = 1
	hV = m.G1
	if hV == dt {
		bR = bQ
		bS = dt
		goto i
	}
	du = hU
	goto cE
cG:
	dw = a5
	goto cI
cH:
	hY = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dv = hY + 1
	if dv != 0 {
		goto cQ
	}
cR:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+21)))
	h1 = h0 | 4
	*(*uint8)(unsafe.Add(a, uint32(q)+21)) = uint8(h1)
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = F
	bT = F
	goto h
cQ:
	hZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	base.MemoryCopy(m, F, hZ, dv)
	goto cR
cJ:
	dx = hW
	goto cK
cL:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(a4 == 2) != 0 {
		goto cS
	}
cT:
	goto cM
cS:
	m.StepsLeft = b - 1
	Fn2299(m, q)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		bR = F
		bS = 2
		goto i
	}
	goto cT
cN:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = F
	bT = F
	goto h
a7:
	ik = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dy = ik
	goto a8
a9:
	if v != 0 {
		im = *(*int32)(unsafe.Add(a, uint32(E)+12))
		a9 = im
		ba = d + 4
		goto ba
	}
	bg = 7
	goto g
bb:
	dA = 0
	m.StepsLeft = b - 1
	io = Fn2334(m, a9, v, -1, 128, dA, ba, dA)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		f = d
		g = a9
		h = ba
		i = v
		j = u
		k = s
		l = r
		o = t
		n = 12
		goto a
	}
	C = io
	goto bc
bd:
	ir = *(*int32)(unsafe.Add(a, _consts[47]))
	bb = base.B2i32(ir == 0)
	goto be
bf:
	if bb != 0 {
		dD = bb
		ak = u
		goto bl
	}
	it = *(*int32)(unsafe.Add(a, _consts[48]))
	bc = it
	goto bg
bh:
	m.StepsLeft = b - 1
	iv = m.T0[bc].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		f = d
		g = C
		h = bc
		i = v
		j = u
		k = s
		l = r
		o = t
		n = 13
		goto a
	}
	bV = iv
	goto bi
bj:
	iy = 28484856
	iz = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = iz - bV
	iA = 28484892
	iB = *(*int32)(unsafe.Add(a, _consts[50]))
	dB = iB - 1
	*(*int32)(unsafe.Add(a, _consts[50])) = dB
	dC = dB
	goto bk
bm:
	iD = *(*int32)(unsafe.Add(a, _consts[51]))
	bd = iD
	goto bn
bo:
	m.StepsLeft = b - 1
	m.T0[bd].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		f = d
		g = C
		h = bd
		i = v
		j = ak
		k = s
		l = r
		o = t
		n = 14
		goto a
	}
	goto bp
bq:
	al = bd
	goto br
bs:
	if al != 0 {
		bX = d
		goto bB
	}
	iI = *(*int32)(unsafe.Add(a, uint32(E)+12))
	be = iI
	goto bt
bu:
	m.StepsLeft = b - 1
	iK = Fn2358(m, be)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		f = be
		g = C
		h = al
		i = v
		j = ak
		k = s
		l = r
		o = t
		n = 15
		goto a
	}
	bf = iK
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	goto bx
by:
	m.StepsLeft = b - 1
	iO = Fn2308(m, 25208853, c)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		f = bf
		g = C
		h = al
		i = v
		j = ak
		k = s
		l = r
		o = t
		n = 16
		goto a
	}
	bW = iO
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bW
	bg = C
	goto g
bC:
	m.StepsLeft = b - 1
	iS = Fn2924(m, bX)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		f = bX
		g = C
		h = al
		i = v
		j = ak
		k = s
		l = r
		o = t
		n = 17
		goto a
	}
	dE = iS
	goto bD
bE:
	m.G0 = c + 80
	m.StepsLeft = b
	return bg
}
func Fn3470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ah, fP, fQ, fR, fS, fT, t, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int32
	var f3, b, g, h, x, ca, T, cb, U, cc, ai, f4, f5, f6, f7, f8 int32
	var f9, ga, f, gb, aS, gc, db, dc, gd, aj, ak, al, ge, dd, gf, de int32
	var gg, gh, gi, gj, gk, aT, gl, gm, gn, B, cd, aU, gp, gq, gr, gs int32
	var gt, gu, gv, gw, gx, df, gy, gz, am, gA, dg, gB, gC, gD, gE, gF int32
	var gG, gH, gI, gJ, aV, gK, gL, gM, gN, gO, gP, gQ, ce, gR, dh, di int32
	var dj, cf, aW, aX, gS, aY, gT, cg, aZ, dk, dl, a0, a1, a2, gU, gV int32
	var gW, gX, gY, gZ, a3, g0, g1, g2, C, ch, a4, g3, g4, g5, g6, g7 int32
	var g8, g9, ha, hb, dm, hc, hd, an, he, dn, hf, hg, hh, hi, hj, hk int32
	var hl, hm, hn, a5, ho, hp, hq, do, hr, hs, a6, a7, a8, ht, ci, cj int32
	var dp, hu, dq, dr, hv, ds, dt, ck, cl, cm, hw, hx, du, cn, co, cp int32
	var hy, hz, hA, dv, d, V, hB, a9, hC, ba, hD, dw, bb, hE, cq, W int32
	var dx, dy, dz, dA, cr, dB, dC, dD, cs, dE, dF, hF, ao, dG, u, ap int32
	var dH, hG, ct, hH, hI, dI, bc, bd, dJ, dK, dL, dM, dN, dO, dP, be int32
	var bf, cu, cv, cw, hJ, hK, hL, hM, hN, hO, bg, hP, hQ, hR, D, cx int32
	var bh, hS, hT, hU, hV, hW, hX, hY, hZ, h0, dQ, h1, h2, aq, h3, dR int32
	var h4, h5, h6, h7, h8, h9, ia, ib, ic, bi, id, ie, ig, ih, ar, X int32
	var as, Y, Z, ii, dS, dT, dU, dV, dW, v, dX, aa, dY, dZ, at, d0 int32
	var ij, d1, d2, ik, au, av, bj, il, d3, im, in, io, ip, iq, ir, bk int32
	var is, it, iu, E, cy, bl, iv, iw, ix, iy, iz, iA, iB, iC, iD, d4 int32
	var iE, iF, aw, iG, d5, iH, iI, iJ, iK, iL, iM, iN, iO, iP, bm, iQ int32
	var iR, iS, iT, iU, iV, d6, d7, iW, d8, d9, ea, eb, iX, iY, ec, cz int32
	var cA, cB, iZ, i0, i1, ed, e, ee, i2, bn, i3, bo, i4, ef, bp, i5 int32
	var cC, ab, eg, eh, ei, ej, cD, ek, el, em, cE, en, eo, i6, ax, ep int32
	var y, bq, i7, i8, i9, eq, br, er, es, et, eu, ev, ew, bs, bt, cF int32
	var ja, jb, jc, jd, je, jf, bu, jg, jh, ji, F, cG, bv, jj, jk, jl int32
	var jm, jn, jo, jp, jq, jr, ex, js, jt, ay, ju, ey, jv, jw, jx, jy int32
	var jz, jA, jB, jC, jD, bw, jE, jF, jG, jH, G, r, s, jI, ez, cH int32
	var cI, A, jJ, jK, eA, eB, jL, az, bx, by, jM, eC, jN, jO, jP, jQ int32
	var jR, jS, bz, jT, jU, jV, H, cJ, bA, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, j4, eD, j5, j6, aA, j7, eE, j8, j9, ka, kb, kc, kd, ke, kf int32
	var kg, bB, kh, ki, kj, kk, kl, km, kn, eF, ko, eG, eH, kp, eI, eJ int32
	var kq, aB, aC, bC, kr, eK, ks, kt, ku, kv, kw, kx, bD, ky, kz, kA int32
	var I, cK, bE, kB, kC, kD, kE, kF, kG, kH, kI, kJ, eL, kK, kL, aD int32
	var kM, eM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, bF, kW, kX, kY, kZ int32
	var k0, k1, k2, eN, eO, eP, eQ, eR, eS, k3, eT, eU, k4, aE, ac, ad int32
	var k5, eV, k6, k7, k8, k9, la, lb, bG, lc, ld, le, J, cL, bH, lf int32
	var lg, lh, li, lj, lk, ll, lm, ln, eW, lo, lp, aF, lq, eX, lr, ls int32
	var lt, lu, lv, lw, lx, ly, lz, bI, lA, lB, lC, lD, lE, lF, lG, eY int32
	var lH, bJ, bK, bL, ae, z, af, ag, lI, bM, cM, lJ, eZ, lK, e0, lL int32
	var cN, cO, cP, lM, lN, lO, lP, lQ, lR, bN, lS, lT, lU, K, cQ, bO int32
	var lV, lW, lX, lY, lZ, l6, l7, l8, l9, e1, ma, mb, aG, mc, e2, md int32
	var me, mf, mg, mh, mi, mj, mk, ml, bP, mm, mn, mo, mp, mq, bQ, bR int32
	var bS, aH, L, N, O, mr, e3, e4, ms, aI, bT, bU, mt, e5, mu, mv int32
	var mw, mx, my, mz, bV, mA, mB, mC, P, cR, bW, mD, mE, mF, mG, mH int32
	var mI, mJ, mK, mL, e6, mM, mN, aJ, mO, e7, mP, mQ, mR, mS, mT, mU int32
	var mV, mW, mX, bX, mY, mZ, m0, m1, m2, m3, m4, e8, m5, e9, fa, m6 int32
	var m7, fb, fc, fd, fe, aK, ff, m8, fg, fh, m9, aL, bY, bZ, na, fi int32
	var nb, nc, nd, ne, nf, ng, b0, nh, ni, nj, Q, cS, b1, nk, nl, nm int32
	var nn, no, np, nq, nr, ns, fj, nt, nu, aM, nv, fk, nw, nx, ny, nz int32
	var nA, nB, nC, nD, nE, b2, nF, nG, nH, nI, nJ, nK, nL, fl, nM, fm int32
	var fn, nN, fo, fp, nO, aN, aO, aP, nP, fq, nQ, nR, nS, nT, nU, nV int32
	var b3, nW, nX, nY, R, cT, b4, nZ, n0, n1, n2, n3, n4, n5, n6, n7 int32
	var fr, n8, n9, aQ, oa, fs, ob, oc, od, oe, of, og, oh, oi, oj, b5 int32
	var ok, ol, om, on, oo, op, oq, ft, or, fu, b6, os, cU, fv, ot, ou int32
	var fw, fx, ov, cV, cW, fy, fz, ow, ox, oy, oz, oA, oB, b7, oC, oD int32
	var oE, S, cX, b8, oF, oG, oH, oI, oJ, oK, oL, oM, oN, fA, oO, oP int32
	var aR, oQ, fB, oR, oS, oT, oU, oV, oW, oX, oY, oZ, b9, o0, o1, o2 int32
	var o3, o4, o5, o6, o7, i, j, k, l, n, o, p, q, o8, o9, pa int32
	var pb, pc, pd, w, pe, pf, pg int32
	var ph, fC, cY, pi, fD, cZ, pj, fE, c0, pk, fF, c1, pl, fG, c2, pm int64
	var fH, c3, pn, fI, c4, po, fJ, c5, pp, fK, c6, pq, fL, c7, pr, fM int64
	var c8, ps, fN, c9, pt, fO, da int64
	ah = 0
	fP = m.G1
	if fP == 2 {
		goto D
	}
	b = l0
	g = l1
	h = l2
	x = l3
	ca = l4
	T = l5
	cb = ah
	U = ah
	cc = ah
	ai = ah
E:
	f4 = m.G1
	if f4 == 2 {
		goto F
	}
	f = ah
G:
	gb = m.G1
	if gb != 0 {
		goto H
	}
	aS = base.B2i32(ca == 0)
I:
	gc = m.G1
	if gc == 0 {
		goto J
	}
	aj = aS
	ak = cb
	al = cc
K:
	ge = m.G1
	if al != 0 {
		goto L
	}
	dd = 1
M:
	if dd != 0 {
		goto N
	}
O:
	gP = m.G1
	if gP == 0 {
		goto P
	}
	di = aj
	dj = ak
Q:
	cf = di
	aW = dj
	aX = al
k:
	gS = m.G1
	if gS != 0 {
		goto R
	}
	aY = base.B2i32(uint32(h) < 2)
S:
	gT = m.G1
	if gT == 0 {
		goto T
	}
	a0 = aY
	a1 = aW
	a2 = aX
U:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(f == 1) != 0 {
		goto V
	}
W:
	hs = m.G1
	if hs == 0 {
		ck = a0
		cl = a1
		cm = a2
		goto l
	}
	a6 = a0
	a7 = a1
	a8 = a2
X:
	ht = m.G1
	if ht == 0 {
		goto Y
	}
	ci = a6
	cj = a7
	dp = a8
Z:
	hu = m.G1
	if hu == 0 {
		goto aa
	}
	ds = ci
	dt = cj
ab:
	ck = ds
	cl = dt
	cm = dp
l:
	hw = m.G1
	if hw == 0 {
		goto ac
	}
	cn = ck
	co = cl
	cp = cm
ad:
	hy = m.G1
	if hy == 0 {
		goto ae
	}
	be = cn
	bf = co
	cu = U
	cv = cp
	cw = ai
af:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(f == 2) != 0 {
		goto ag
	}
ah:
	ar = be
	X = bf
	as = cu
	Y = cv
	Z = cw
c:
	ii = m.G1
	if ii == 0 {
		goto ai
	}
	dV = x
	dW = ar
	v = as
	dX = Y
aj:
	aa = dV
	dY = dW
	dZ = X
	at = dX
	d0 = Z
ak:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ij = m.G1
	if ij == 0 {
		goto al
	}
	au = dY
	av = dZ
	bj = d0
am:
	il = m.G1
	if bj != 0 {
		goto an
	}
	d3 = 1
ao:
	if d3 != 0 {
		goto ap
	}
aq:
	iV = m.G1
	if iV == 0 {
		goto ar
	}
	d8 = au
	d9 = av
as:
	ea = d8
	eb = d9
at:
	iX = m.G1
	if iX == 0 {
		goto au
	}
	cz = ea
	cA = eb
	cB = bj
av:
	iZ = m.G1
	if iZ == 0 {
		goto aw
	}
	bs = cz
	bt = cA
	cF = cB
ax:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(f == 4) != 0 {
		goto ay
	}
az:
	G = bs
	r = bt
	s = cF
d:
	jI = m.G1
	if jI == 0 {
		goto aA
	}
	cI = aa
	A = at
aB:
	jJ = m.G1
	if jJ == 0 {
		goto aC
	}
	az = g
	bx = cI
	by = G
aD:
	jM = m.G1
	if az != 0 {
		goto aE
	}
	eC = 1
aF:
	if eC != 0 {
		goto aG
	}
aH:
	km = m.G1
	if km == 0 {
		goto aI
	}
	eG = az
aJ:
	eH = eG
aK:
	kp = m.G1
	if kp == 0 {
		goto aL
	}
	aB = eH
	aC = bx
	bC = by
aM:
	kr = m.G1
	if aB != 0 {
		goto aN
	}
	eK = 1
aO:
	if eK != 0 {
		goto aP
	}
aQ:
	k1 = m.G1
	if k1 == 0 {
		goto aR
	}
	eP = aB
	eQ = aC
aS:
	eR = eP
	eS = eQ
aT:
	k3 = m.G1
	if k3 == 0 {
		goto aU
	}
	aE = eR
	ac = eS
	ad = bC
aV:
	k5 = m.G1
	if aE != 0 {
		goto aW
	}
	eV = 1
aX:
	if eV != 0 {
		goto aY
	}
aZ:
	lF = m.G1
	if lF == 0 {
		goto a0
	}
	bJ = aE
	bK = ac
	bL = ad
	ae = r
	z = v
	af = A
	ag = s
i:
	lI = m.G1
	if lI == 0 {
		goto a1
	}
	cN = bJ
	cO = bK
	cP = bL
a2:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(f == 8) != 0 {
		goto a3
	}
a4:
	mq = m.G1
	if z&base.B2i32(mq == 0) != 0 {
		goto b
	}
	bQ = cN
	bR = cO
	bS = cP
	aH = ae
	L = z
	N = af
	O = ag
j:
	mr = m.G1
	if mr == 0 {
		goto a5
	}
	aI = bQ
	bT = bR
	bU = bS
a6:
	mt = m.G1
	if aI != 0 {
		goto a7
	}
	e5 = 1
a8:
	if e5 != 0 {
		goto a9
	}
ba:
	m3 = m.G1
	if m3 == 0 {
		goto bb
	}
	e9 = aI
bc:
	fa = e9
bd:
	m6 = m.G1
	if m6 == 0 {
		goto be
	}
	fb = fa
	fc = bU
bf:
	fd = fb
	fe = bT
	aK = fc
	ff = aH
bg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m8 = m.G1
	if m8 == 0 {
		goto bh
	}
	aL = fd
	bY = fe
	bZ = ff
bi:
	na = m.G1
	if aL != 0 {
		goto bj
	}
	fi = 1
bk:
	if fi != 0 {
		goto bl
	}
bm:
	nK = m.G1
	if nK == 0 {
		goto bn
	}
	fm = aL
bo:
	fn = fm
bp:
	nN = m.G1
	if nN == 0 {
		goto bq
	}
	aN = fn
	aO = bY
	aP = bZ
br:
	nP = m.G1
	if aN != 0 {
		goto bs
	}
	fq = 1
bt:
	if fq != 0 {
		goto bu
	}
bv:
	op = m.G1
	if op == 0 {
		goto bw
	}
	fu = aN
bx:
	b6 = fu
by:
	os = m.G1
	if os == 0 {
		goto bz
	}
	fv = aK
bA:
	ot = m.G1
	ou = m.G1
	if ou != 0 {
		goto bB
	}
	if uint32(h) < 2 {
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fx = fw + 1
	ov = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cV = fx
	cW = fw
	fy = base.B2i32(uint32(fx) < uint32(ov))
bC:
	if fy != 0 {
		goto bD
	}
	fz = 1
bE:
	if fz != 0 {
		goto bF
	}
bG:
	o5 = m.G1
	if o5 == 0 {
		goto bH
	}
b:
	m.StepsLeft = c
	return
D:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 40
	fT = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(t)))
	fV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(t)+16))
	fZ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	f0 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	f1 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	f2 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	f3 = *(*int32)(unsafe.Add(a, uint32(t)+36))
	b = fU
	g = fV
	h = fW
	x = fX
	ca = fY
	T = fZ
	cb = f0
	U = f3
	cc = f1
	ai = f2
	goto E
a:
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = q
	pa = m.G2
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = pc + 4
	pd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(w))) = b
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = n
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg + 40
	m.StepsLeft = c
	return
F:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	f = ga
	goto G
H:
	aS = ca
	goto I
J:
	if aS != 0 {
		cf = aS
		aW = cb
		aX = cc
		goto k
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dc = db + 5
	gd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = db
	ak = dc
	al = base.B2i32(uint32(dc) < uint32(gd))
	goto K
L:
	dd = ge
	goto M
N:
	gf = m.G1
	de = 0
	if base.B2i32(gf == de)|base.B2i32(f == de) != 0 {
		goto bI
	}
bJ:
	gO = m.G1
	if gO == 0 {
		cf = aj
		aW = ak
		aX = al
		goto k
	}
	goto O
bI:
	gg = m.G1
	if gg == 2 {
		goto bK
	}
	B = b
	cd = 25379453
	aU = 5
	fC = 0
bL:
	gp = m.G1
	if gp != 0 {
		goto bM
	}
	cY = base.I64_extend_i32_s(aU)
bN:
	gq = m.G1
	gr = m.G1
	if gr == 2 {
		goto bO
	}
	df = 0
bP:
	if base.B2i32(gq == 0)|base.B2i32(df == 0) != 0 {
		goto bQ
	}
	am = aU
bR:
	gA = m.G1
	dg = 0
	if base.B2i32(gA == dg)&base.B2i32(dg < am) != 0 {
		goto bS
	}
m:
	gN = m.G1
	if gN == 1 {
		i = g
		j = x
		k = aj
		l = ak
		n = U
		o = al
		p = ai
		q = 0
		goto a
	}
	goto bJ
bK:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 20
	gk = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(aT)))
	gm = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	ph = *(*int64)(unsafe.Add(a, uint32(aT)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	B = gl
	cd = gn
	aU = gm
	fC = ph
	goto bL
bT:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = 0
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = B
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(aV)+12)) = cY
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 20
	goto m
bM:
	cY = fC
	goto bN
bO:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	df = gx
	goto bP
bQ:
	m.StepsLeft = c - 1
	gy = Fn2297(m, B, cY)
	a = m.M
	c = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		goto bT
	}
	am = gy
	goto bR
bS:
	if am != 0 {
		goto bU
	}
bV:
	gD = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = am + gD
	goto m
bU:
	gB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(B)+16))
	base.MemoryCopy(m, gB+gC, cd, am)
	goto bV
P:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ce = gQ + aj
	gR = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	*(*uint8)(unsafe.Add(a, uint32(ce)+4)) = uint8(gR)
	dh = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(ce))) = dh
	di = ce
	dj = dh
	goto Q
R:
	aY = cf
	goto S
T:
	if aY != 0 {
		a6 = aY
		a7 = aW
		a8 = aX
		goto X
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aZ = cg + 1
	dk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dl = base.B2i32(uint32(aZ) < uint32(dk))
	if uint32(aZ) < uint32(dk) {
		ci = cg
		cj = aZ
		dp = dl
		goto Z
	}
	a0 = cg
	a1 = aZ
	a2 = dl
	goto U
V:
	gV = m.G1
	if gV == 2 {
		goto bW
	}
	C = b
	ch = 25367699
	a4 = 1
	fD = 0
bX:
	g3 = m.G1
	if g3 != 0 {
		goto bY
	}
	cZ = base.I64_extend_i32_s(a4)
bZ:
	g4 = m.G1
	g5 = m.G1
	if g5 == 2 {
		goto b0
	}
	dm = 0
b1:
	if base.B2i32(g4 == 0)|base.B2i32(dm == 0) != 0 {
		goto b2
	}
	an = a4
b3:
	he = m.G1
	dn = 0
	if base.B2i32(he == dn)&base.B2i32(dn < an) != 0 {
		goto b4
	}
n:
	do = 1
	hr = m.G1
	if hr == do {
		i = g
		j = x
		k = a0
		l = a1
		n = U
		o = a2
		p = ai
		q = do
		goto a
	}
	goto W
bW:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 20
	gZ = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(a3)))
	g1 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	pi = *(*int64)(unsafe.Add(a, uint32(a3)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	C = g0
	ch = g2
	a4 = g1
	fD = pi
	goto bX
b5:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = 0
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = C
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(a5)+12)) = cZ
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 20
	goto n
bY:
	cZ = fD
	goto bZ
b0:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	dm = hb
	goto b1
b2:
	m.StepsLeft = c - 1
	hc = Fn2297(m, C, cZ)
	a = m.M
	c = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		goto b5
	}
	an = hc
	goto b3
b4:
	if an != 0 {
		goto b6
	}
b7:
	hh = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = an + hh
	goto n
b6:
	hf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(C)+16))
	base.MemoryCopy(m, hf+hg, ch, an)
	goto b7
Y:
	if h != 0 {
		ck = a6
		cl = a7
		cm = a8
		goto l
	}
	bJ = g
	bK = x
	bL = a6
	ae = a7
	z = 1
	af = a8
	ag = ai
	goto i
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cj
	dq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dr = dq + ci
	hv = 40
	*(*uint8)(unsafe.Add(a, uint32(dr))) = uint8(hv)
	ds = dr
	dt = dq
	goto ab
ac:
	hx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	du = int32(*(*uint16)(unsafe.Add(a, uint32(hx+x<<1))))
	cn = 25331745
	co = du
	cp = du - 65534
	goto ad
ae:
	switch cp {
	case 0:
		d = cn
		goto o
	case 1:
		goto b8
	default:
	}
	hz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(hA+base.I32_extend16_s(co)*12)))
	if dv == 0 {
		goto b9
	}
	d = dv
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d&3 == 0 {
		W = d
		goto e
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if hB == 0 {
		goto ca
	}
	a9 = d + 1
	if a9&3 == 0 {
		W = a9
		goto e
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if hC == 0 {
		ao = a9
		goto f
	}
	ba = d + 2
	if ba&3 == 0 {
		W = ba
		goto e
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if hD == 0 {
		ao = ba
		goto f
	}
	dw = 3
	bb = d + dw
	if bb&dw == 0 {
		W = bb
		goto e
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if hE == 0 {
		ao = bb
		goto f
	}
	cq = d + 4
	if cq&3 != 0 {
		ao = cq
		goto f
	}
	W = cq
e:
	dx = W - 5
	dy = W - 4
cb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dz = 4
	dA = dx + dz
	cr = dy + dz
	dB = *(*int32)(unsafe.Add(a, uint32(cr)))
	dC = -2139062144
	if (16843008-dB|dB)&dC == dC {
		dx = dA
		dy = cr
		goto cb
	}
	dD = dA
	cs = cr
cc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dE = 1
	dF = dD + dE
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if hF != 0 {
		dD = dF
		cs = cs + dE
		goto cc
	}
	ao = dF
f:
	dG = ao - d
cd:
	u = dG & 1073741823
	ap = V + u
	dH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hG = base.B2i32(uint32(dH) <= uint32(ap))
	if uint32(dH) <= uint32(ap) {
		dL = d
		dM = u
		dN = hG
		dO = ap
		dP = V
		goto p
	}
	ct = base.B2i32(u == 0)
	if u == 0 {
		ar = d
		X = u
		as = ct
		Y = ap
		Z = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	hH = base.B2i32(u == 0)
	if u == 0 {
		ar = d
		X = u
		as = ct
		Y = hH
		Z = V
		goto c
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dI = V + hI
	base.MemoryCopy(m, dI, d, u)
	ar = d
	X = u
	as = ct
	Y = dI
	Z = V
	goto c
p:
	be = dL
	bf = dM
	cu = dN
	cv = dO
	cw = dP
	goto af
b9:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dK = base.B2i32(uint32(dJ) < uint32(bd))
	if uint32(dJ) < uint32(bd) {
		ar = bc
		X = bc
		as = U
		Y = dK
		Z = bd
		goto c
	}
	dL = bc
	dM = bc
	dN = U
	dO = dK
	dP = bd
	goto p
b8:
	d = 25285194
	goto o
ca:
	dG = 0
	goto cd
ag:
	hK = m.G1
	if hK == 2 {
		goto ce
	}
	D = b
	cx = be
	bh = bf
	fE = 0
cf:
	hS = m.G1
	if hS != 0 {
		goto cg
	}
	c0 = base.I64_extend_i32_s(bh)
ch:
	hT = m.G1
	hU = m.G1
	if hU == 2 {
		goto ci
	}
	dQ = 0
cj:
	if base.B2i32(hT == 0)|base.B2i32(dQ == 0) != 0 {
		goto ck
	}
	aq = bh
cl:
	h3 = m.G1
	dR = 0
	if base.B2i32(h3 == dR)&base.B2i32(dR < aq) != 0 {
		goto cm
	}
q:
	ih = m.G1
	if ih == 1 {
		i = g
		j = x
		k = be
		l = bf
		n = cu
		o = cv
		p = cw
		q = 2
		goto a
	}
	goto ah
ce:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 20
	hO = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(bg)))
	hQ = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	pj = *(*int64)(unsafe.Add(a, uint32(bg)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	D = hP
	cx = hR
	bh = hQ
	fE = pj
	goto cf
cn:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = 0
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = D
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(bi)+12)) = c0
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 20
	goto q
cg:
	c0 = fE
	goto ch
ci:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	dQ = h0
	goto cj
ck:
	m.StepsLeft = c - 1
	h1 = Fn2297(m, D, c0)
	a = m.M
	c = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		goto cn
	}
	aq = h1
	goto cl
cm:
	if aq != 0 {
		goto co
	}
cp:
	h6 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aq + h6
	goto q
co:
	h4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	base.MemoryCopy(m, h4+h5, cx, aq)
	goto cp
ai:
	dS = 0
	dT = base.B2i32(h == 1)
	if h == 1 {
		bJ = g
		bK = x
		bL = dT
		ae = X
		z = dS
		af = Y
		ag = Z
		goto i
	}
	dU = 1
	dV = x<<(uint(dU)%32) + 2
	dW = dT
	v = dS
	dX = h - dU
	goto aj
al:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d2 = d1 + 1
	ik = *(*int32)(unsafe.Add(a, uint32(b)+8))
	au = d1
	av = d2
	bj = base.B2i32(uint32(d2) < uint32(ik))
	goto am
an:
	d3 = il
	goto ao
ap:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(f == 3) != 0 {
		goto cq
	}
cr:
	iU = m.G1
	if iU == 0 {
		ea = au
		eb = av
		goto at
	}
	goto aq
cq:
	in = m.G1
	if in == 2 {
		goto cs
	}
	E = b
	cy = 25349483
	bl = 1
	fF = 0
ct:
	iv = m.G1
	if iv != 0 {
		goto cu
	}
	c1 = base.I64_extend_i32_s(bl)
cv:
	iw = m.G1
	ix = m.G1
	if ix == 2 {
		goto cw
	}
	d4 = 0
cx:
	if base.B2i32(iw == 0)|base.B2i32(d4 == 0) != 0 {
		goto cy
	}
	aw = bl
cz:
	iG = m.G1
	d5 = 0
	if base.B2i32(iG == d5)&base.B2i32(d5 < aw) != 0 {
		goto cA
	}
r:
	iT = m.G1
	if iT == 1 {
		i = g
		j = aa
		k = au
		l = av
		n = v
		o = at
		p = bj
		q = 3
		goto a
	}
	goto cr
cs:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 20
	ir = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(ir)))
	is = *(*int32)(unsafe.Add(a, uint32(bk)))
	it = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	pk = *(*int64)(unsafe.Add(a, uint32(bk)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	E = is
	cy = iu
	bl = it
	fF = pk
	goto ct
cB:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = 0
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = E
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(bm)+12)) = c1
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 20
	goto r
cu:
	c1 = fF
	goto cv
cw:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	d4 = iD
	goto cx
cy:
	m.StepsLeft = c - 1
	iE = Fn2297(m, E, c1)
	a = m.M
	c = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		goto cB
	}
	aw = iE
	goto cz
cA:
	if aw != 0 {
		goto cC
	}
cD:
	iJ = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aw + iJ
	goto r
cC:
	iH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(E)+16))
	base.MemoryCopy(m, iH+iI, cy, aw)
	goto cD
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d7 = d6 + au
	iW = 44
	*(*uint8)(unsafe.Add(a, uint32(d7))) = uint8(iW)
	d8 = d7
	d9 = d6
	goto as
au:
	iY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(iY+aa))))
	cz = 25331745
	cA = ec
	cB = ec - 65534
	goto av
aw:
	switch cB {
	case 0:
		e = cz
		goto s
	case 1:
		goto cE
	default:
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(i1+base.I32_extend16_s(cA)*12)))
	if ed == 0 {
		goto cF
	}
	e = ed
s:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e&3 == 0 {
		ab = e
		goto g
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i2 == 0 {
		goto cG
	}
	bn = e + 1
	if bn&3 == 0 {
		ab = bn
		goto g
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if i3 == 0 {
		ax = bn
		goto h
	}
	bo = e + 2
	if bo&3 == 0 {
		ab = bo
		goto g
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if i4 == 0 {
		ax = bo
		goto h
	}
	ef = 3
	bp = e + ef
	if bp&ef == 0 {
		ab = bp
		goto g
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if i5 == 0 {
		ax = bp
		goto h
	}
	cC = e + 4
	if cC&3 != 0 {
		ax = cC
		goto h
	}
	ab = cC
g:
	eg = ab - 5
	eh = ab - 4
cH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ei = 4
	ej = eg + ei
	cD = eh + ei
	ek = *(*int32)(unsafe.Add(a, uint32(cD)))
	el = -2139062144
	if (16843008-ek|ek)&el == el {
		eg = ej
		eh = cD
		goto cH
	}
	em = ej
	cE = cD
cI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	en = 1
	eo = em + en
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if i6 != 0 {
		em = eo
		cE = cE + en
		goto cI
	}
	ax = eo
h:
	ep = ax - e
cJ:
	y = ep & 1073741823
	bq = ee + y
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(i7) <= uint32(bq) {
		eu = e
		ev = y
		ew = bq
		goto t
	}
	if y == 0 {
		G = e
		r = y
		s = bq
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bq
	i8 = base.B2i32(y == 0)
	if y == 0 {
		G = e
		r = y
		s = i8
		goto d
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eq = ee + i9
	base.MemoryCopy(m, eq, e, y)
	G = e
	r = y
	s = eq
	goto d
t:
	bs = eu
	bt = ev
	cF = ew
	goto ax
cF:
	br = 0
	er = *(*int32)(unsafe.Add(a, uint32(b)+16))
	es = *(*int32)(unsafe.Add(a, uint32(b)+8))
	et = base.B2i32(uint32(er) < uint32(es))
	if uint32(er) < uint32(es) {
		G = br
		r = br
		s = et
		goto d
	}
	eu = br
	ev = br
	ew = et
	goto t
cE:
	e = 25285194
	goto s
cG:
	ep = 0
	goto cJ
ay:
	jb = m.G1
	if jb == 2 {
		goto cK
	}
	F = b
	cG = bs
	bv = bt
	fG = 0
cL:
	jj = m.G1
	if jj != 0 {
		goto cM
	}
	c2 = base.I64_extend_i32_s(bv)
cN:
	jk = m.G1
	jl = m.G1
	if jl == 2 {
		goto cO
	}
	ex = 0
cP:
	if base.B2i32(jk == 0)|base.B2i32(ex == 0) != 0 {
		goto cQ
	}
	ay = bv
cR:
	ju = m.G1
	ey = 0
	if base.B2i32(ju == ey)&base.B2i32(ey < ay) != 0 {
		goto cS
	}
u:
	jH = m.G1
	if jH == 1 {
		i = g
		j = aa
		k = bs
		l = bt
		n = v
		o = at
		p = cF
		q = 4
		goto a
	}
	goto az
cK:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 20
	jf = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(jf)))
	jg = *(*int32)(unsafe.Add(a, uint32(bu)))
	jh = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	pl = *(*int64)(unsafe.Add(a, uint32(bu)+12))
	ji = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	F = jg
	cG = ji
	bv = jh
	fG = pl
	goto cL
cT:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = 0
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = F
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(bw)+12)) = c2
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 20
	goto u
cM:
	c2 = fG
	goto cN
cO:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	ex = jr
	goto cP
cQ:
	m.StepsLeft = c - 1
	js = Fn2297(m, F, c2)
	a = m.M
	c = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		goto cT
	}
	ay = js
	goto cR
cS:
	if ay != 0 {
		goto cU
	}
cV:
	jx = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ay + jx
	goto u
cU:
	jv = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(F)+16))
	base.MemoryCopy(m, jv+jw, cG, ay)
	goto cV
aA:
	ez = aa + 2
	cH = at - 1
	if cH != 0 {
		aa = ez
		dY = G
		dZ = r
		at = cH
		d0 = s
		goto ak
	}
	cI = ez
	A = cH
	goto aB
aC:
	jK = base.B2i32(uint32(h) < 2)
	if uint32(h) < 2 {
		bJ = jK
		bK = cI
		bL = G
		ae = r
		z = v
		af = A
		ag = s
		goto i
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eB = eA + 1
	jL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = base.B2i32(uint32(eB) < uint32(jL))
	bx = eB
	by = eA
	goto aD
aE:
	eC = jM
	goto aF
aG:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(f == 5) != 0 {
		goto cW
	}
cX:
	kl = m.G1
	if kl == 0 {
		eH = az
		goto aK
	}
	goto aH
cW:
	jO = m.G1
	if jO == 2 {
		goto cY
	}
	H = b
	cJ = 25367613
	bA = 1
	fH = 0
cZ:
	jW = m.G1
	if jW != 0 {
		goto c0
	}
	c3 = base.I64_extend_i32_s(bA)
c1:
	jX = m.G1
	jY = m.G1
	if jY == 2 {
		goto c2
	}
	eD = 0
c3:
	if base.B2i32(jX == 0)|base.B2i32(eD == 0) != 0 {
		goto c4
	}
	aA = bA
c5:
	j7 = m.G1
	eE = 0
	if base.B2i32(j7 == eE)&base.B2i32(eE < aA) != 0 {
		goto c6
	}
v:
	kk = m.G1
	if kk == 1 {
		i = az
		j = bx
		k = by
		l = r
		n = v
		o = A
		p = s
		q = 5
		goto a
	}
	goto cX
cY:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 20
	jS = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = *(*int32)(unsafe.Add(a, uint32(bz)))
	jU = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	pm = *(*int64)(unsafe.Add(a, uint32(bz)+12))
	jV = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	H = jT
	cJ = jV
	bA = jU
	fH = pm
	goto cZ
c7:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = 0
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 4
	kg = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = H
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(bB)+12)) = c3
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 20
	goto v
c0:
	c3 = fH
	goto c1
c2:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 4
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	eD = j4
	goto c3
c4:
	m.StepsLeft = c - 1
	j5 = Fn2297(m, H, c3)
	a = m.M
	c = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		goto c7
	}
	aA = j5
	goto c5
c6:
	if aA != 0 {
		goto c8
	}
c9:
	ka = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aA + ka
	goto v
c8:
	j8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	base.MemoryCopy(m, j8+j9, cJ, aA)
	goto c9
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bx
	kn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eF = by + kn
	ko = 41
	*(*uint8)(unsafe.Add(a, uint32(eF))) = uint8(ko)
	eG = eF
	goto aJ
aL:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eJ = eI + 1
	kq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = base.B2i32(uint32(eJ) < uint32(kq))
	aC = eJ
	bC = eI
	goto aM
aN:
	eK = kr
	goto aO
aP:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(f == 6) != 0 {
		goto da
	}
db:
	k0 = m.G1
	if k0 == 0 {
		eR = aB
		eS = aC
		goto aT
	}
	goto aQ
da:
	kt = m.G1
	if kt == 2 {
		goto dc
	}
	I = b
	cK = T
	bE = 1
	fI = 0
dd:
	kB = m.G1
	if kB != 0 {
		goto de
	}
	c4 = base.I64_extend_i32_s(bE)
df:
	kC = m.G1
	kD = m.G1
	if kD == 2 {
		goto dg
	}
	eL = 0
dh:
	if base.B2i32(kC == 0)|base.B2i32(eL == 0) != 0 {
		goto di
	}
	aD = bE
dj:
	kM = m.G1
	eM = 0
	if base.B2i32(kM == eM)&base.B2i32(eM < aD) != 0 {
		goto dk
	}
w:
	kZ = m.G1
	if kZ == 1 {
		i = aB
		j = aC
		k = bC
		l = r
		n = v
		o = A
		p = s
		q = 6
		goto a
	}
	goto db
dc:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 20
	kx = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(kx)))
	ky = *(*int32)(unsafe.Add(a, uint32(bD)))
	kz = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	pn = *(*int64)(unsafe.Add(a, uint32(bD)+12))
	kA = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	I = ky
	cK = kA
	bE = kz
	fI = pn
	goto dd
dl:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = 0
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 4
	kV = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = I
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(bF)+12)) = c4
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 20
	goto w
de:
	c4 = fI
	goto df
dg:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	eL = kJ
	goto dh
di:
	m.StepsLeft = c - 1
	kK = Fn2297(m, I, c4)
	a = m.M
	c = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		goto dl
	}
	aD = kK
	goto dj
dk:
	if aD != 0 {
		goto dm
	}
dn:
	kP = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aD + kP
	goto w
dm:
	kN = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(I)+16))
	base.MemoryCopy(m, kN+kO, cK, aD)
	goto dn
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eN = bC + k2
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(eN))) = uint8(eO)
	eP = eN
	eQ = eO
	goto aS
aU:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eU = eT + 1
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aE = base.B2i32(uint32(eU) < uint32(k4))
	ac = eU
	ad = eT
	goto aV
aW:
	eV = k5
	goto aX
aY:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(f == 7) != 0 {
		goto do
	}
dp:
	lE = m.G1
	if lE == 0 {
		bQ = aE
		bR = ac
		bS = ad
		aH = r
		L = v
		N = A
		O = s
		goto j
	}
	goto aZ
do:
	k7 = m.G1
	if k7 == 2 {
		goto dq
	}
	J = b
	cL = 25367699
	bH = 1
	fJ = 0
dr:
	lf = m.G1
	if lf != 0 {
		goto ds
	}
	c5 = base.I64_extend_i32_s(bH)
dt:
	lg = m.G1
	lh = m.G1
	if lh == 2 {
		goto du
	}
	eW = 0
dv:
	if base.B2i32(lg == 0)|base.B2i32(eW == 0) != 0 {
		goto dw
	}
	aF = bH
dx:
	lq = m.G1
	eX = 0
	if base.B2i32(lq == eX)&base.B2i32(eX < aF) != 0 {
		goto dy
	}
x:
	lD = m.G1
	if lD == 1 {
		i = aE
		j = ac
		k = ad
		l = r
		n = v
		o = A
		p = s
		q = 7
		goto a
	}
	goto dp
dq:
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la - 20
	lb = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(lb)))
	lc = *(*int32)(unsafe.Add(a, uint32(bG)))
	ld = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	po = *(*int64)(unsafe.Add(a, uint32(bG)+12))
	le = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	J = lc
	cL = le
	bH = ld
	fJ = po
	goto dr
dz:
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = 0
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 4
	lz = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = J
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(bI)+12)) = c5
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 20
	goto x
ds:
	c5 = fJ
	goto dt
du:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 4
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	eW = ln
	goto dv
dw:
	m.StepsLeft = c - 1
	lo = Fn2297(m, J, c5)
	a = m.M
	c = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		goto dz
	}
	aF = lo
	goto dx
dy:
	if aF != 0 {
		goto dA
	}
dB:
	lt = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aF + lt
	goto x
dA:
	lr = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ls = *(*int32)(unsafe.Add(a, uint32(J)+16))
	base.MemoryCopy(m, lr+ls, cL, aF)
	goto dB
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	lG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eY = ad + lG
	lH = 40
	*(*uint8)(unsafe.Add(a, uint32(eY))) = uint8(lH)
	bQ = eY
	bR = ac
	bS = ad
	aH = r
	L = v
	N = A
	O = s
	goto j
a1:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cM = bM + 1
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eZ = base.B2i32(uint32(lJ) <= uint32(cM))
	if eZ != 0 {
		cN = eZ
		cO = cM
		cP = bM
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cM
	lK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(bM+lK))) = uint8(e0)
	lL = base.B2i32(z == 0)
	if z == 0 {
		bQ = lL
		bR = e0
		bS = bM
		aH = ae
		L = z
		N = af
		O = ag
		goto j
	}
	goto b
a3:
	lN = m.G1
	if lN == 2 {
		goto dC
	}
	K = b
	cQ = T
	bO = 1
	fK = 0
dD:
	lV = m.G1
	if lV != 0 {
		goto dE
	}
	c6 = base.I64_extend_i32_s(bO)
dF:
	lW = m.G1
	lX = m.G1
	if lX == 2 {
		goto dG
	}
	e1 = 0
dH:
	if base.B2i32(lW == 0)|base.B2i32(e1 == 0) != 0 {
		goto dI
	}
	aG = bO
dJ:
	mc = m.G1
	e2 = 0
	if base.B2i32(mc == e2)&base.B2i32(e2 < aG) != 0 {
		goto dK
	}
y:
	mp = m.G1
	if mp == 1 {
		i = cN
		j = cO
		k = cP
		l = ae
		n = z
		o = af
		p = ag
		q = 8
		goto a
	}
	goto a4
dC:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 20
	lR = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(lR)))
	lS = *(*int32)(unsafe.Add(a, uint32(bN)))
	lT = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	pp = *(*int64)(unsafe.Add(a, uint32(bN)+12))
	lU = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	K = lS
	cQ = lU
	bO = lT
	fK = pp
	goto dD
dL:
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = 0
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 4
	ml = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = K
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(bP)+12)) = c6
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 20
	goto y
dE:
	c6 = fK
	goto dF
dG:
	lY = m.G2
	lZ = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l6 - 4
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	e1 = l9
	goto dH
dI:
	m.StepsLeft = c - 1
	ma = Fn2297(m, K, c6)
	a = m.M
	c = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		goto dL
	}
	aG = ma
	goto dJ
dK:
	if aG != 0 {
		goto dM
	}
dN:
	mf = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aG + mf
	goto y
dM:
	md = *(*int32)(unsafe.Add(a, uint32(K)+4))
	me = *(*int32)(unsafe.Add(a, uint32(K)+16))
	base.MemoryCopy(m, md+me, cQ, aG)
	goto dN
a5:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e4 = e3 + 1
	ms = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aI = base.B2i32(uint32(e4) < uint32(ms))
	bT = e4
	bU = e3
	goto a6
a7:
	e5 = mt
	goto a8
a9:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(f == 9) != 0 {
		goto dO
	}
dP:
	m2 = m.G1
	if m2 == 0 {
		fa = aI
		goto bd
	}
	goto ba
dO:
	mv = m.G1
	if mv == 2 {
		goto dQ
	}
	P = b
	cR = 25331571
	bW = 1
	fL = 0
dR:
	mD = m.G1
	if mD != 0 {
		goto dS
	}
	c7 = base.I64_extend_i32_s(bW)
dT:
	mE = m.G1
	mF = m.G1
	if mF == 2 {
		goto dU
	}
	e6 = 0
dV:
	if base.B2i32(mE == 0)|base.B2i32(e6 == 0) != 0 {
		goto dW
	}
	aJ = bW
dX:
	mO = m.G1
	e7 = 0
	if base.B2i32(mO == e7)&base.B2i32(e7 < aJ) != 0 {
		goto dY
	}
z:
	m1 = m.G1
	if m1 == 1 {
		i = aI
		j = bT
		k = bU
		l = aH
		n = L
		o = N
		p = O
		q = 9
		goto a
	}
	goto dP
dQ:
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my - 20
	mz = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(mz)))
	mA = *(*int32)(unsafe.Add(a, uint32(bV)))
	mB = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	pq = *(*int64)(unsafe.Add(a, uint32(bV)+12))
	mC = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	P = mA
	cR = mC
	bW = mB
	fL = pq
	goto dR
dZ:
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = 0
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 4
	mX = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = P
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = bW
	*(*int64)(unsafe.Add(a, uint32(bX)+12)) = c7
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 20
	goto z
dS:
	c7 = fL
	goto dT
dU:
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI - 4
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	e6 = mL
	goto dV
dW:
	m.StepsLeft = c - 1
	mM = Fn2297(m, P, c7)
	a = m.M
	c = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		goto dZ
	}
	aJ = mM
	goto dX
dY:
	if aJ != 0 {
		goto d0
	}
d1:
	mR = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aJ + mR
	goto z
d0:
	mP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	mQ = *(*int32)(unsafe.Add(a, uint32(P)+16))
	base.MemoryCopy(m, mP+mQ, cR, aJ)
	goto d1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e8 = bU + m4
	m5 = 63
	*(*uint8)(unsafe.Add(a, uint32(e8))) = uint8(m5)
	e9 = e8
	goto bc
be:
	m7 = base.B2i32(h == 1)
	if h == 1 {
		goto b
	}
	fb = m7
	fc = h - 1
	goto bf
bh:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fh = fg + 1
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aL = base.B2i32(uint32(fh) < uint32(m9))
	bY = fg
	bZ = fh
	goto bi
bj:
	fi = na
	goto bk
bl:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(f == 10) != 0 {
		goto d2
	}
d3:
	nJ = m.G1
	if nJ == 0 {
		fn = aL
		goto bp
	}
	goto bm
d2:
	nc = m.G1
	if nc == 2 {
		goto d4
	}
	Q = b
	cS = 25349483
	b1 = 1
	fM = 0
d5:
	nk = m.G1
	if nk != 0 {
		goto d6
	}
	c8 = base.I64_extend_i32_s(b1)
d7:
	nl = m.G1
	nm = m.G1
	if nm == 2 {
		goto d8
	}
	fj = 0
d9:
	if base.B2i32(nl == 0)|base.B2i32(fj == 0) != 0 {
		goto ea
	}
	aM = b1
eb:
	nv = m.G1
	fk = 0
	if base.B2i32(nv == fk)&base.B2i32(fk < aM) != 0 {
		goto ec
	}
A:
	nI = m.G1
	if nI == 1 {
		i = aL
		j = bY
		k = aK
		l = bZ
		n = L
		o = N
		p = O
		q = 10
		goto a
	}
	goto d3
d4:
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf - 20
	ng = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(ng)))
	nh = *(*int32)(unsafe.Add(a, uint32(b0)))
	ni = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	pr = *(*int64)(unsafe.Add(a, uint32(b0)+12))
	nj = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	Q = nh
	cS = nj
	b1 = ni
	fM = pr
	goto d5
ed:
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = 0
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD + 4
	nE = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = Q
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = b1
	*(*int64)(unsafe.Add(a, uint32(b2)+12)) = c8
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH + 20
	goto A
d6:
	c8 = fM
	goto d7
d8:
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np - 4
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	fj = ns
	goto d9
ea:
	m.StepsLeft = c - 1
	nt = Fn2297(m, Q, c8)
	a = m.M
	c = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		goto ed
	}
	aM = nt
	goto eb
ec:
	if aM != 0 {
		goto ee
	}
ef:
	ny = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aM + ny
	goto A
ee:
	nw = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	base.MemoryCopy(m, nw+nx, cS, aM)
	goto ef
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bZ
	nL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fl = bY + nL
	nM = 44
	*(*uint8)(unsafe.Add(a, uint32(fl))) = uint8(nM)
	fm = fl
	goto bo
bq:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fp = fo + 1
	nO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = base.B2i32(uint32(fp) < uint32(nO))
	aO = fo
	aP = fp
	goto br
bs:
	fq = nP
	goto bt
bu:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(f == 11) != 0 {
		goto eg
	}
eh:
	oo = m.G1
	if oo == 0 {
		b6 = aN
		goto by
	}
	goto bv
eg:
	nR = m.G1
	if nR == 2 {
		goto ei
	}
	R = b
	cT = 25331571
	b4 = 1
	fN = 0
ej:
	nZ = m.G1
	if nZ != 0 {
		goto ek
	}
	c9 = base.I64_extend_i32_s(b4)
el:
	n0 = m.G1
	n1 = m.G1
	if n1 == 2 {
		goto em
	}
	fr = 0
en:
	if base.B2i32(n0 == 0)|base.B2i32(fr == 0) != 0 {
		goto eo
	}
	aQ = b4
ep:
	oa = m.G1
	fs = 0
	if base.B2i32(oa == fs)&base.B2i32(fs < aQ) != 0 {
		goto eq
	}
B:
	on = m.G1
	if on == 1 {
		i = aN
		j = aO
		k = aK
		l = aP
		n = L
		o = N
		p = O
		q = 11
		goto a
	}
	goto eh
ei:
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU - 20
	nV = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(nV)))
	nW = *(*int32)(unsafe.Add(a, uint32(b3)))
	nX = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	ps = *(*int64)(unsafe.Add(a, uint32(b3)+12))
	nY = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	R = nW
	cT = nY
	b4 = nX
	fN = ps
	goto ej
er:
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(of))) = 0
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi + 4
	oj = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = R
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b4
	*(*int64)(unsafe.Add(a, uint32(b5)+12)) = c9
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om + 20
	goto B
ek:
	c9 = fN
	goto el
em:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 4
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	fr = n7
	goto en
eo:
	m.StepsLeft = c - 1
	n8 = Fn2297(m, R, c9)
	a = m.M
	c = m.StepsLeft
	n9 = m.G1
	if n9 == 1 {
		goto er
	}
	aQ = n8
	goto ep
eq:
	if aQ != 0 {
		goto es
	}
et:
	od = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aQ + od
	goto B
es:
	ob = *(*int32)(unsafe.Add(a, uint32(R)+4))
	oc = *(*int32)(unsafe.Add(a, uint32(R)+16))
	base.MemoryCopy(m, ob+oc, cT, aQ)
	goto et
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	oq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ft = aO + oq
	or = 63
	*(*uint8)(unsafe.Add(a, uint32(ft))) = uint8(or)
	fu = ft
	goto bx
bz:
	cU = aK - 1
	if cU != 0 {
		fd = b6
		fe = aO
		aK = cU
		ff = aP
		goto bg
	}
	fv = cU
	goto bA
bB:
	cV = aO
	cW = fv
	fy = b6
	goto bC
bD:
	fz = ot
	goto bE
bF:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(f == 12) != 0 {
		goto eu
	}
ev:
	o4 = m.G1
	if o4 == 0 {
		goto ew
	}
	goto bG
eu:
	ox = m.G1
	if ox == 2 {
		goto ex
	}
	S = b
	cX = 25367613
	b8 = 1
	fO = 0
ey:
	oF = m.G1
	if oF != 0 {
		goto ez
	}
	da = base.I64_extend_i32_s(b8)
eA:
	oG = m.G1
	oH = m.G1
	if oH == 2 {
		goto eB
	}
	fA = 0
eC:
	if base.B2i32(oG == 0)|base.B2i32(fA == 0) != 0 {
		goto eD
	}
	aR = b8
eE:
	oQ = m.G1
	fB = 0
	if base.B2i32(oQ == fB)&base.B2i32(fB < aR) != 0 {
		goto eF
	}
C:
	o3 = m.G1
	if o3 == 1 {
		i = b6
		j = cV
		k = cW
		l = aP
		n = L
		o = N
		p = O
		q = 12
		goto a
	}
	goto ev
ex:
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA - 20
	oB = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(oB)))
	oC = *(*int32)(unsafe.Add(a, uint32(b7)))
	oD = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	pt = *(*int64)(unsafe.Add(a, uint32(b7)+12))
	oE = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	S = oC
	cX = oE
	b8 = oD
	fO = pt
	goto ey
eG:
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = 0
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 4
	oZ = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = S
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = b8
	*(*int64)(unsafe.Add(a, uint32(b9)+12)) = da
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 + 20
	goto C
ez:
	da = fO
	goto eA
eB:
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK - 4
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	fA = oN
	goto eC
eD:
	m.StepsLeft = c - 1
	oO = Fn2297(m, S, da)
	a = m.M
	c = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		goto eG
	}
	aR = oO
	goto eE
eF:
	if aR != 0 {
		goto eH
	}
eI:
	oT = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aR + oT
	goto C
eH:
	oR = *(*int32)(unsafe.Add(a, uint32(S)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(S)+16))
	base.MemoryCopy(m, oR+oS, cX, aR)
	goto eI
ew:
	m.StepsLeft = c
	return
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cV
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o7 = 41
	*(*uint8)(unsafe.Add(a, uint32(cW+o6))) = uint8(o7)
	goto b
}
func Fn3542(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, eC, eD, eE, eF, eG, f, eH, eI, eJ, eK, eL, eM, eN, eO, l int32
	var q, d, cD, cE, cF, cG, cH, eP, eQ, eR, eS, eT, eU, eV, u, eW int32
	var eX, eY, cI, B, v, cJ, cK, cL, C, eZ, cM, cN, e0, cO, ai, e1 int32
	var e2, e3, e4, D, E, e5, bp, e, bq, aj, ak, e6, cP, F, br, e7 int32
	var cQ, e8, e9, cR, al, cS, cT, cU, bs, bt, bu, fa, cV, fb, fc, fd int32
	var fe, ff, cW, fg, fh, aP, aQ, fi, fj, fk, fl, fm, fn, fo, fp, cX int32
	var fq, fr, cY, fs, ft, fu, fv, fw, fx, fy, fz, cZ, fA, fB, fC, bv int32
	var fD, c0, G, aR, H, r, fE, fF, fG, aS, fH, am, fI, fJ, fK, fL int32
	var fM, an, fN, fO, fP, fQ, fR, c, c1, c2, bw, aT, fS, fT, fU, fV int32
	var fW, fX, fY, bx, fZ, c3, w, aU, f0, f1, X, aV, f2, by, f3, c4 int32
	var c5, c6, aW, aX, f4, c7, c8, f5, f6, bz, f7, c9, f8, f9, ga, gb int32
	var da, gc, db, dc, aY, aZ, bA, bB, gd, ge, gf, a0, dd, de, bC, gg int32
	var df, gh, gi, gj, bD, gk, gl, dg, dh, gm, di, dj, dk, dl, dm, gn int32
	var gp, gq, gr, gs, gt, ao, gu, gv, gw, Y, dn, gx, a1, gy, do, x int32
	var dp, bE, gz, dq, dr, a2, a3, gA, ds, dt, gB, du, dv, bF, bG, gC int32
	var dw, gD, gE, dx, dy, bH, y, gF, bI, gG, a4, gH, bJ, dz, dA, dB int32
	var gI, dC, bK, dD, bL, a5, dE, bM, bN, bO, bP, gJ, dF, dG, ap, g int32
	var Z, n, gK, h, aq, gL, gM, dH, ar, gN, gO, gP, gQ, gR, gS, bQ int32
	var as, a6, aa, gT, gU, dI, gV, bR, gW, dJ, a7, dK, gX, dL, dM, dN int32
	var gY, a8, bS, bT, gZ, dO, g0, g1, dP, g2, bU, bV, bW, g3, at, dQ int32
	var bX, g4, a9, g5, dR, dS, bY, o, i, g6, dT, g7, g8, dU, g9, dV int32
	var dW, bZ, b0, b1, ha, hb, hc, hd, he, hf, dX, hg, hh, ba, bb, hi int32
	var hj, hk, hl, hm, hn, ho, hp, dY, hq, hr, dZ, hs, ht, hu, hv, hw int32
	var hx, hy, hz, d0, hA, hB, hC, b2, hD, d1, au, ab, hE, ac, av, hF int32
	var hG, d2, d3, d4, hH, bc, aw, ax, ay, az, hI, d5, d6, d7, b3, d8 int32
	var b4, b5, hJ, aA, bd, d9, ea, hK, eb, b6, ec, hL, ed, b7, hM, ee int32
	var ef, eg, ad, be, aB, bf, s, aC, hN, aD, b8, eh, b9, hO, ca, hP int32
	var bg, cb, ei, cc, cd, ce, hQ, ej, hR, hS, cf, ek, el, cg, ch, em int32
	var hT, en, ci, cj, hU, hV, I, J, K, L, N, O, P, Q, hW, hX int32
	var hY, hZ, h0, h1, j, h2, h3, h4 int32
	var ck, h5, h6, h7, eo, ep, t, h8, eq, h9, R, er, k, aE, ia, ib int64
	var bh, es, et, aF, aG, p, aH, ic, eu, ev, aI, cl, cm, z, A, bi int64
	var cn, co, cp, cq, ae, cr, bj, bk, ew, aJ, cs, ct, cu, cv, ex, bl int64
	var af, aK, aL, ag, ey, bm, S, cw, aM, cx, ez, eA, aN, ah, aO, bn int64
	var cy, bo, cz, cA, eB, T, U, V int64
	var cB, cC float64
	_, _ = e4, gQ
	W = 0
	ck = 0
	eC = m.G1
	if eC == 2 {
		goto u
	}
	l = l0
	q = l1
	d = l2
	cD = W
	cE = W
	eo = ck
	cF = W
	ep = ck
	cG = W
	t = ck
	cH = W
v:
	eP = m.G1
	if eP == 2 {
		goto w
	}
	u = W
x:
	eW = m.G1
	if eW == 0 {
		goto y
	}
	bp = cD
	e = cE
	k = eo
	bq = cF
	aE = ep
	aj = cG
	ak = cH
z:
	e6 = m.G1
	if e6 == 0 {
		goto A
	}
	F = bp
	br = bq
B:
	e7 = m.G1
	if e7 == 0 {
		goto C
	}
	bt = F
	bu = br
D:
	fa = m.G1
	cV = 0
	if base.B2i32(fa == cV)|base.B2i32(u == cV) != 0 {
		goto E
	}
	c0 = aj
F:
	G = bt
	aR = e
	H = bu
	r = c0
h:
	fE = m.G1
	if fE == 0 {
		goto G
	}
	aS = aR
H:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(u == 1) != 0 {
		goto I
	}
	a1 = aS
J:
	gy = m.G1
	if gy == 0 {
		goto K
	}
	do = G
	x = a1
	dp = H
	bE = r
L:
	gz = m.G1
	if gz == 0 {
		goto M
	}
	a2 = do
	a3 = dp
N:
	gA = m.G1
	if gA == 0 {
		goto O
	}
	bF = a2
	bG = a3
P:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(u == 2) != 0 {
		goto Q
	}
	dx = x
R:
	dy = bF
	bH = bG
	y = dx
S:
	gF = m.G1
	if gF == 0 {
		goto T
	}
	bM = dy
	bN = y
	bO = bH
	bP = bE
n:
	gJ = m.G1
	if gJ == 0 {
		goto U
	}
	dF = bN
	dG = bP
V:
	ap = bM
	g = dF
	Z = bO
	n = dG
e:
	gK = m.G1
	if gK == 0 {
		goto W
	}
	a6 = ap
	aa = Z
	p = aE
	aH = t
X:
	gT = m.G1
	if gT == 0 {
		goto Y
	}
	a8 = l
	bS = q
	bT = a6
	cs = k
	ct = p
	cu = aH
Z:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(u == 3) != 0 {
		goto aa
	}
	dP = a8
ab:
	g2 = m.G1
	if g2 == 0 {
		goto ac
	}
	bU = dP
	bV = bS
	bW = bT
	cv = cs
	ex = ct
	bl = cu
ad:
	g3 = m.G1
	if g3 == 0 {
		goto ae
	}
	at = bU
	dQ = bV
	bX = bW
	af = cv
	aK = ex
	aL = bl
af:
	g4 = m.G1
	if g4 != 0 {
		goto ag
	}
	a9 = base.B2i32(af < 8)
ah:
	g5 = m.G1
	if g5 == 0 {
		goto ai
	}
	bY = a9
	o = d
	i = aa
aj:
	g6 = m.G1
	if g6 == 0 {
		goto ak
	}
	b0 = bY
	b1 = bX
al:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(u == 4) != 0 {
		goto am
	}
	d1 = b1
an:
	au = b0
	ab = d1
f:
	hE = m.G1
	if hE == 0 {
		goto ao
	}
	bc = au
	aw = o
	ax = ab
	ay = g
	S = af
	az = i
i:
	hI = m.G1
	if hI == 0 {
		goto ap
	}
	d6 = bc
aq:
	d7 = d6
	b3 = aw
	d8 = ax
	b4 = ay
	cw = S
	b5 = az
ar:
	hJ = m.G1
	if hJ == 0 {
		goto as
	}
	ee = d7
	ef = d8
	eg = b4
	eA = cw
at:
	ad = at
	be = ee
	aB = b3
	bf = ef
	s = eg
	aN = eA
	aC = b5
	ah = aK
	aO = aL
j:
	hN = m.G1
	if hN == 0 {
		goto au
	}
	cc = be
	cd = bf
	ce = aC
	bo = ah
av:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(u == 5) != 0 {
		goto aw
	}
ax:
	hS = m.G1
	if hS == 0 {
		goto ay
	}
	cf = ad
	ek = cc
	el = aB
	cg = cd
	ch = s
	cz = aN
	em = ce
	cA = bo
	eB = aO
az:
	hT = m.G1
	if hT == 0 {
		goto aA
	}
	ci = ek
	cj = el
aB:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(u == 6) != 0 {
		goto aC
	}
a:
	m.StepsLeft = b
	return
u:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 56
	eG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(f)))
	eI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h5 = *(*int64)(unsafe.Add(a, uint32(f)+20))
	eL = *(*int32)(unsafe.Add(a, uint32(f)+28))
	h6 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	eM = *(*int32)(unsafe.Add(a, uint32(f)+40))
	h7 = *(*int64)(unsafe.Add(a, uint32(f)+44))
	eN = *(*int32)(unsafe.Add(a, uint32(f)+52))
	eO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = eH
	q = eO
	d = eI
	cD = eJ
	cE = eK
	eo = h5
	cF = eL
	ep = h6
	cG = eM
	t = h7
	cH = eN
	goto v
b:
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = Q
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 4
	h1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = O
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(j)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = ak
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 56
	m.StepsLeft = b
	return
w:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	u = eV
	goto x
y:
	eX = *(*int32)(unsafe.Add(a, uint32(d)))
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(eX)+16)))
	cI = eY & 63
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(B)+16)))
	cJ = 0
	cK = base.B2i32(v&36 == cJ)
	if cK == cJ {
		goto aD
	}
	cL = 0
	C = base.B2i32(v&8 == cL)
	if C == cL {
		goto aE
	}
	eq = 0
	eZ = base.B2i32(v&18 == 0)
	if v&18 == 0 {
		R = eq
		D = eZ
		E = C
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cN = base.B2i32(cM == 0)
	if cM == 0 {
		R = eq
		D = cN
		E = C
		goto c
	}
	e0 = m.G0
	cO = 16
	ai = e0 - cO
	m.G0 = ai
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+18)))
	m.StepsLeft = b - 1
	e4 = Fn2496(m, e1, ai+8, e2, e3)
	a = m.M
	b = m.StepsLeft
	h9 = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	m.G0 = ai + cO
	R = h9
	D = cN
	E = C
c:
	er = int64(1) << (uint(base.I64_extend_i32_u(cI)) % 64) & 281474976776193
	e5 = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = cI
	e = e5
	k = R
	bq = D
	aE = er
	aj = E
	ak = base.B2i32(er == 0)
	goto z
aD:
	h8 = *(*int64)(unsafe.Add(a, uint32(B)))
	R = h8
	D = v
	E = cK
	goto c
aE:
	cB = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(cB, float64(-9.223372036854775e+18)) != 0 {
		goto aF
	}
	if base.F64_gt(cB, float64(9.223372036854775e+18)) != 0 {
		goto aG
	}
	R = base.I64_trunc_sat_f64_s(cB)
	D = v
	E = C
	goto c
aF:
	R = int64(-9223372036854775807 - 1)
	D = v
	E = C
	goto c
aG:
	R = 9223372036854775807
	D = v
	E = C
	goto c
A:
	if ak != 0 {
		do = bp
		x = e
		dp = bq
		bE = aj
		goto L
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	F = cP
	br = base.B2i32(cP&2 == 0)
	goto B
C:
	if br != 0 {
		goto aH
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	e8 = base.B2i32(cQ != 1)
	if cQ == 1 {
		e9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
		G = F
		aR = e
		H = e8
		r = e9
		goto h
	}
aH:
	cR = 0
	al = base.B2i32(F&16 == cR)
	if al == cR {
		goto aI
	}
	bs = F & 1
	if bs != 0 {
		bM = bs
		bN = e
		bO = al
		bP = aj
		goto n
	}
	bt = bs
	bu = al
	goto D
aI:
	cS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cT = base.B2i32(F&1024 == 0)
	if F&1024 == 0 {
		G = cT
		aR = e
		H = al
		r = cS
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	G = cT
	aR = cU
	H = al
	r = cS + cU
	goto h
E:
	fb = m.G1
	if fb == 2 {
		goto aJ
	}
	aP = e
	aQ = 1
aK:
	fi = m.G1
	fj = m.G1
	if fj == 2 {
		goto aL
	}
	cX = 0
aM:
	if base.B2i32(fi == 0)|base.B2i32(cX == 0) != 0 {
		goto aN
	}
	cY = aQ
aO:
	fs = m.G1
	if fs == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fD = m.G1
	if fD == 1 {
		I = l
		J = q
		K = d
		L = bt
		N = e
		T = k
		O = bu
		U = aE
		P = aj
		V = t
		Q = 0
		goto b
	}
	c0 = bv
	goto F
aJ:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 8
	ff = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(cW)))
	fh = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	aP = fg
	aQ = fh
	goto aK
aQ:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aP
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = aQ
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 8
	bv = 0
	goto k
aL:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	cX = fp
	goto aM
aN:
	m.StepsLeft = b - 1
	fq = Fn2296(m, aP, aQ)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		goto aQ
	}
	cY = fq
	goto aO
aP:
	if cY != 0 {
		ft = *(*int32)(unsafe.Add(a, uint32(aP)+12))
		bv = ft
		goto k
	}
	bv = 0
	goto k
G:
	fF = base.B2i32(r == 0)
	if r == 0 {
		bM = G
		bN = fF
		bO = H
		bP = r
		goto n
	}
	fG = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = fG
	goto H
I:
	am = 0
	fI = m.G1
	if fI == 2 {
		goto aR
	}
	c = aS
	c1 = am
	c2 = am
	bw = am
	aT = am
aS:
	fS = m.G1
	if fS == 2 {
		goto aT
	}
	bx = am
aU:
	fZ = m.G1
	if fZ == 0 {
		goto aV
	}
	w = c1
	aU = c2
aW:
	f0 = m.G1
	if f0 == 0 {
		goto aX
	}
	X = aU
	aV = bw
aY:
	f2 = m.G1
	if f2 == 0 {
		goto aZ
	}
	aW = aV
	aX = aT
a0:
	f4 = m.G1
	c7 = 0
	if base.B2i32(f4 == c7)|base.B2i32(bx == c7) != 0 {
		goto a1
	}
	bz = w
a2:
	f7 = m.G1
	if f7 == 0 {
		goto a3
	}
	db = bz
	dc = X
a4:
	aY = db
	aZ = dc
	bA = aW
	bB = aX
o:
	gd = m.G1
	if gd == 0 {
		goto a5
	}
	a0 = aY
	dd = aZ
	de = bA
	bC = bB
a6:
	gg = m.G1
	if gg == 0 {
		goto a7
	}
a8:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(bx == 1) != 0 {
		goto a9
	}
	dg = bC
ba:
	dh = dg
bb:
	gm = m.G1
	if gm == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dn = 1
	gx = m.G1
	if gx == dn {
		I = l
		J = q
		K = d
		L = G
		N = aS
		T = k
		O = H
		U = aE
		P = r
		V = t
		Q = dn
		goto b
	}
	a1 = Y
	goto J
aR:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 20
	fM = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(an)))
	fO = *(*int32)(unsafe.Add(a, uint32(an)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(an)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(an)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(an)+4))
	c = fN
	c1 = fR
	c2 = fO
	bw = fP
	aT = fQ
	goto aS
p:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = dm
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = c
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = dj
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = dk
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = dl
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 20
	Y = 0
	goto d
aT:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	bx = fY
	goto aU
aV:
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	w = c3
	aU = base.B2i32(c3&18 == 0)
	goto aW
aX:
	if aU != 0 {
		a0 = w
		dd = aU
		de = bw
		bC = aT
		goto a6
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = f1
	aV = base.B2i32(w&1024 == 0)
	goto aY
aZ:
	if aV != 0 {
		aY = w
		aZ = X
		bA = aV
		bB = aT
		goto o
	}
	by = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(c)))
	c4 = f3 + X
	if c4 <= by {
		goto bd
	}
	c6 = c4
be:
	aW = c6
	aX = by
	goto a0
bd:
	c5 = 1
	if w&16 == 0 {
		aY = w
		aZ = X
		bA = c5
		bB = by
		goto o
	}
	c6 = c5
	goto be
a1:
	c8 = 1
	m.StepsLeft = b - 1
	f5 = Fn2348(m, c, aW, c8)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == c8 {
		di = w
		dj = X
		dk = aW
		dl = aX
		dm = 0
		goto p
	}
	bz = f5
	goto a2
a3:
	if bz != 0 {
		dh = aX
		goto bb
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c9 != 0 {
		goto bf
	}
bg:
	ga = *(*int32)(unsafe.Add(a, uint32(c)))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	da = ga + gb
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = da
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	db = gc & -1537
	dc = da
	goto a4
bf:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, f8+f9, int32(0), c9)
	goto bg
a5:
	ge = aY | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ge)
	if aZ != 0 {
		gf = *(*int32)(unsafe.Add(a, uint32(c)+8))
		Y = gf
		goto d
	}
	Y = 0
	goto d
a7:
	df = 514
	if a0&df != df {
		goto bh
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if gh == 1 {
		gi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		Y = gi
		goto d
	}
bh:
	if a0&1 == 0 {
		goto a8
	}
	Y = 0
	goto d
a9:
	bD = 1
	m.StepsLeft = b - 1
	gk = Fn2296(m, c, bD)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == bD {
		di = a0
		dj = dd
		dk = de
		dl = bC
		dm = bD
		goto p
	}
	dg = gk
	goto ba
bc:
	Y = dh
	goto d
K:
	if a1 != 0 {
		ap = G
		g = a1
		Z = H
		n = r
		goto e
	}
	goto a
M:
	if x == 0 {
		goto a
	}
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	dr = 514
	a2 = dq
	a3 = base.B2i32(dq&dr != dr)
	goto N
O:
	if a3 != 0 {
		du = a3
		goto q
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(x)+18)))
	dt = base.B2i32(ds != 1)
	if ds != 1 {
		du = dt
		goto q
	}
	gB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dy = a2
	bH = dt
	y = gB
	goto S
q:
	dv = a2 & 1
	if dv != 0 {
		goto a
	}
	bF = dv
	bG = du
	goto P
Q:
	dw = 1
	m.StepsLeft = b - 1
	gD = Fn2296(m, x, dw)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == dw {
		I = l
		J = q
		K = d
		L = bF
		N = x
		T = k
		O = bG
		U = aE
		P = bE
		V = t
		Q = 2
		goto b
	}
	dx = gD
	goto R
T:
	if y == 0 {
		goto a
	}
	bI = 0
	gG = base.B2i32(0 <= k)
	if 0 <= k {
		ap = gG
		g = y
		Z = bH
		n = bI
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	gH = base.B2i32(a4 == 0)
	if a4 == 0 {
		ap = gH
		g = y
		Z = a4
		n = bI
		goto e
	}
	bJ = y
	dz = a4
	dA = bI
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dz&255) < 192 {
		goto bj
	}
	dC = bJ
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = dC + 1
	dD = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	if dD < -64 {
		dC = bK
		goto bk
	}
	bL = bK
	a5 = dD
bl:
	dE = dA + 1
	if a5&255 != 0 {
		bJ = bL
		dz = a5
		dA = dE
		goto bi
	}
	ap = bL
	g = y
	Z = a5
	n = dE
	goto e
bj:
	dB = bJ + 1
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	bL = dB
	a5 = gI
	goto bl
U:
	dF = 25404709
	dG = 0
	goto V
W:
	if q != 3 {
		as = Z
		aF = 9223372036854775807
		aG = t
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if aq&36 != 0 {
		goto bm
	}
	if aq&8 != 0 {
		goto bn
	}
	if aq&18 == 0 {
		bQ = aq
		goto r
	}
	gL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gL == 0 {
		bQ = aq
		goto r
	}
	gM = m.G0
	dH = 16
	ar = gM - dH
	m.G0 = ar
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 0
	gN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	m.StepsLeft = b - 1
	gQ = Fn2496(m, gN, ar+8, gO, gP)
	a = m.M
	b = m.StepsLeft
	ib = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	m.G0 = ar + dH
	bh = ib
s:
	if bh != 0 {
		as = h
		aF = bh
		aG = t
		goto g
	}
	gR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(gR)+16)))
	bQ = gS
r:
	es = 0
	et = int64(1) << (uint(base.I64_extend_i32_u(bQ)) % 64) & -6148914691236517206
	if et != es {
		goto a
	}
	as = h
	aF = es
	aG = et
g:
	a6 = base.B2i32(k != 0)
	aa = as
	p = aF
	aH = aG
	goto X
bm:
	ia = *(*int64)(unsafe.Add(a, uint32(h)))
	bh = ia
	goto s
bn:
	cC = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(cC, float64(-9.223372036854775e+18)) != 0 {
		as = h
		aF = int64(-9223372036854775807 - 1)
		aG = t
		goto g
	}
	if base.F64_gt(cC, float64(9.223372036854775e+18)) != 0 {
		as = h
		aF = 9223372036854775807
		aG = t
		goto g
	}
	bh = base.I64_trunc_sat_f64_s(cC)
	goto s
Y:
	if a6 == 0 {
		goto bo
	}
	dI = base.B2i32(0 <= k)
	if dI == 0 {
		goto bp
	}
	a7 = dI
	z = k - 1
	A = p
	bi = aH
l:
	dK = base.B2i32(0 <= A)
	if dK == 0 {
		goto bq
	}
	dL = dK
	cp = z
	cq = A
br:
	if ak != 0 {
		at = l
		dQ = dL
		bX = a7
		af = cp
		aK = cq
		aL = bi
		goto af
	}
	ae = cp
	cr = cq
	bj = base.I64_extend_i32_s(n)
bs:
	bk = bj - ae
	if cr < bk {
		goto bt
	}
	ew = bk
bu:
	dM = base.B2i32(ae < bj)
	if ae < bj {
		goto bv
	}
	aJ = 0
bw:
	dN = base.B2i32(uint64(aJ) < 2147483648)
	if uint64(aJ) < 2147483648 {
		cf = l
		ek = dN
		el = d
		cg = dM
		ch = g
		cz = ae
		em = aa
		cA = aJ
		eB = bk
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 18
	gY = *(*int32)(unsafe.Add(a, uint32(l)))
	a8 = gY
	bS = dN
	bT = dM
	cs = ae
	ct = aJ
	cu = bk
	goto Z
bo:
	gU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ic = int64(*(*uint16)(unsafe.Add(a, uint32(gU)+16)))
	if int64(1)<<(uint(ic)%64)&-6148914691236517206 != 0 {
		goto a
	}
	eu = 0
	a7 = a6
	z = eu
	A = p - base.I64_extend_i32_u(base.B2i32(eu < p))
	bi = aH
	goto l
bp:
	ev = base.I64_extend_i32_s(n)
	aI = ev + k
	gV = base.B2i32(0 <= aI)
	if 0 <= aI {
		a7 = gV
		z = aI
		A = p
		bi = aH
		goto l
	}
	cl = 0
	bR = base.B2i32(p < cl)
	if bR == 0 {
		goto bx
	}
	dJ = q
	cm = cl
by:
	if ak != 0 {
		bU = l
		bV = dJ
		bW = bR
		cv = aI
		ex = p
		bl = cm
		goto ad
	}
	ae = 0
	cr = cm
	bj = ev
	goto bs
bz:
	a7 = bR
	z = 0
	A = aI + p
	bi = cl
	goto l
bx:
	gW = base.B2i32(q == 3)
	if q == 3 {
		goto bz
	}
	dJ = gW
	cm = p
	goto by
bq:
	cn = 0
	gX = base.B2i32(A < cn-z)
	if A < cn-z {
		goto bA
	}
	co = cn - A
bB:
	dL = gX
	cp = z - co
	cq = co
	goto br
bA:
	co = z
	goto bB
bt:
	ew = cr
	goto bu
bv:
	aJ = ew
	goto bw
aa:
	dO = 1
	m.StepsLeft = b - 1
	g0 = Fn2351(m, a8, 25252884, -1, dO, 0)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == dO {
		I = a8
		J = bS
		K = d
		L = bT
		N = g
		T = cs
		O = aa
		U = ct
		P = n
		V = cu
		Q = 3
		goto b
	}
	dP = g0
	goto ab
ac:
	m.StepsLeft = b
	return
ae:
	ad = bU
	be = bV
	aB = d
	bf = bW
	s = g
	aN = cv
	aC = aa
	ah = bl
	aO = bl
	goto j
ag:
	a9 = dQ
	goto ah
ai:
	if a9 != 0 {
		bc = a9
		aw = d
		ax = bX
		ay = g
		S = af
		az = aa
		goto i
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(dR)+16)))
	bY = base.B2i32(dS&2 == 0)
	o = dS
	i = dR
	goto aj
ak:
	if bY != 0 {
		goto bC
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	g7 = base.B2i32(dT != 1)
	if dT == 1 {
		g8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
		au = g7
		ab = g8
		goto f
	}
bC:
	if o&16 != 0 {
		goto bD
	}
	dW = 0
	bZ = o & 1
	if bZ != 0 {
		au = bZ
		ab = dW
		goto f
	}
	b0 = bZ
	b1 = dW
	goto al
bD:
	dU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	g9 = base.B2i32(o&1024 == 0)
	if o&1024 == 0 {
		au = g9
		ab = dU
		goto f
	}
	dV = *(*int32)(unsafe.Add(a, uint32(i)))
	au = dV
	ab = dU + dV
	goto f
am:
	hb = m.G1
	if hb == 2 {
		goto bE
	}
	ba = i
	bb = 1
bF:
	hi = m.G1
	hj = m.G1
	if hj == 2 {
		goto bG
	}
	dY = 0
bH:
	if base.B2i32(hi == 0)|base.B2i32(dY == 0) != 0 {
		goto bI
	}
	dZ = bb
bJ:
	hs = m.G1
	if hs == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hD = m.G1
	if hD == 1 {
		I = at
		J = b0
		K = o
		L = b1
		N = g
		T = af
		O = i
		U = aK
		P = n
		V = aL
		Q = 4
		goto b
	}
	d1 = b2
	goto an
bE:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 8
	hf = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(dX)))
	hh = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	ba = hg
	bb = hh
	goto bF
bL:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = 0
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = ba
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = bb
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 8
	b2 = 0
	goto m
bG:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	dY = hp
	goto bH
bI:
	m.StepsLeft = b - 1
	hq = Fn2296(m, ba, bb)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		goto bL
	}
	dZ = hq
	goto bJ
bK:
	if dZ != 0 {
		ht = *(*int32)(unsafe.Add(a, uint32(ba)+12))
		b2 = ht
		goto m
	}
	b2 = 0
	goto m
ao:
	ac = ab
	av = g
	ag = af
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = base.B2i32(uint64(ag) < 8)
	if uint64(ag) < 8 {
		bc = hF
		aw = o
		ax = ac
		ay = av
		S = ag
		az = i
		goto i
	}
	hG = base.B2i32(ac < 8)
	if ac < 8 {
		bc = hG
		aw = o
		ax = ac
		ay = av
		S = ag
		az = i
		goto i
	}
	d2 = 8
	d3 = ac - d2
	ey = ag - 8
	bm = *(*int64)(unsafe.Add(a, uint32(av)))
	d4 = av + d2
	hH = base.B2i32((bm|(bm-72340172838076673))&-9187201950435737472 == 0)
	if (bm|(bm-72340172838076673))&-9187201950435737472 == 0 {
		ac = d3
		av = d4
		ag = ey
		goto bM
	}
	d7 = hH
	b3 = o
	d8 = d3
	b4 = d4 - 8
	cw = ey + 8
	b5 = i
	goto ar
ap:
	d5 = base.B2i32(S <= 0)
	if S <= 0 {
		ad = at
		be = d5
		aB = aw
		bf = ax
		s = ay
		aN = S
		aC = az
		ah = aK
		aO = aL
		goto j
	}
	d6 = d5
	goto aq
as:
	aA = b4
	aM = cw
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	d9 = 0
	ea = base.B2i32(bd <= d9)
	if ea == d9 {
		goto bO
	}
	hK = base.B2i32(bd == 0)
	if bd == 0 {
		ad = at
		be = hK
		aB = b3
		bf = bd
		s = aA
		aN = aM
		aC = b5
		ah = aK
		aO = aL
		goto j
	}
	eb = aA
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = eb + 1
	ec = int32(*(*int8)(unsafe.Add(a, uint32(b6))))
	hL = base.B2i32(ec < -64)
	if ec < -64 {
		eb = b6
		goto bP
	}
	ed = hL
	b7 = b6
bQ:
	cx = 1
	hM = base.B2i32(cx < aM)
	ez = aM - cx
	if cx < aM {
		aA = b7
		aM = ez
		goto bN
	}
	ee = ed
	ef = hM
	eg = b7
	eA = ez
	goto at
bO:
	ed = ea
	b7 = aA + 1
	goto bQ
au:
	if ah <= 0 {
		bg = s
		cb = aC
		goto t
	}
	aD = s
	bn = ah
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	if 0 < b8 {
		goto bS
	}
	if b8 == 0 {
		bg = aD
		cb = b8
		goto t
	}
	eh = aD
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = eh + 1
	hO = int32(*(*int8)(unsafe.Add(a, uint32(b9))))
	if hO < -64 {
		eh = b9
		goto bT
	}
	ca = b9
bU:
	cy = 1
	hP = base.B2i32(cy < bn)
	if cy < bn {
		aD = ca
		bn = bn - cy
		goto bR
	}
	bg = ca
	cb = hP
t:
	ei = bg - s
	cc = ei
	cd = bg
	ce = cb
	bo = base.I64_extend_i32_s(ei)
	goto av
bS:
	ca = aD + 1
	goto bU
aw:
	ej = 1
	m.StepsLeft = b - 1
	Fn2445(m, ad, s, bo, -1, ej)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == ej {
		I = ad
		J = cc
		K = aB
		L = cd
		N = s
		T = aN
		O = ce
		U = bo
		P = n
		V = aO
		Q = 5
		goto b
	}
	goto ax
ay:
	m.StepsLeft = b
	return
aA:
	if cg != 0 {
		goto bV
	}
	en = 0
bW:
	ci = ch + en
	cj = base.I32_wrap_i64(cA)
	goto aB
bV:
	en = base.I32_wrap_i64(cz)
	goto bW
aC:
	m.StepsLeft = b - 1
	Fn2436(m, cf, ci, cj, 0, -1)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		I = cf
		J = ci
		K = cj
		L = cg
		N = ch
		T = cz
		O = em
		U = cA
		P = n
		V = eB
		Q = 6
		goto b
	}
	goto a
	goto a
}
func Fn4527(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, cU, cV, cW, cX, cY, D, cZ, c0, c1, c2, c3, c4, d, p, bF int32
	var K, L, bG, c5, c6, c7, c8, c9, da, db, c, dc, dd, bH, al, v int32
	var de, bI, bJ, df, bK, bL, dg, r, am, N, dh, bM, O, di, an, dj int32
	var bN, bO, dk, dl, dm, dn, do, a2, dp, dq, dr, P, a3, bP, ds, dt int32
	var du, dv, dw, dx, dy, bQ, dz, Q, dA, bR, bS, dB, dC, ao, dD, bT int32
	var dE, dF, ap, dG, dH, dI, dJ, dK, dL, a4, dM, dN, dO, a5, dP, aq int32
	var dQ, bU, a6, dR, ar, dS, a7, dT, dU, bV, n, bW, bX, dV, bY, dW int32
	var bZ, R, as, s, dX, b0, S, dY, at, dZ, b1, d0, d1, d2, d3, d4 int32
	var a8, d5, d6, d7, T, a9, b2, d8, d9, ea, eb, ec, ed, ee, b3, ef int32
	var U, eg, b4, b5, eh, ei, au, ej, b6, ek, el, av, em, en, eo, ep int32
	var eq, er, ba, es, et, eu, bb, ev, aw, ew, b7, bc, ex, ax, ey, b8 int32
	var ez, eA, b9, ca, B, t, eB, cb, cc, V, W, eC, bd, X, eD, cd int32
	var eE, eF, eG, be, eH, Y, eI, eJ, ay, ce, eK, eL, eM, bf, eN, Z int32
	var eO, eP, az, eQ, cf, eR, eS, eT, bg, eU, aa, eV, eW, eX, ab, aA int32
	var eY, eZ, e0, aB, e1, e2, e3, bh, e4, l, e, aC, y, z, e5, e6 int32
	var aD, e7, e8, e9, bi, fa, aE, fb, cg, aF, fc, ch, fd, aG, bj, fe int32
	var bk, ff, fg, fh, fi, fj, ci, fk, fl, bl, cj, fm, fn, fo, fp, fq int32
	var fr, fs, ck, ft, A, cl, fu, fv, fw, E, aH, cm, fx, F, cn, fy int32
	var fz, bm, bn, fA, co, cp, fB, fC, cq, fD, cr, bo, fE, fF, fG, fH int32
	var fI, fJ, fK, cs, fL, fM, fN, ac, fO, aI, fP, ct, aJ, fQ, fR, aK int32
	var fS, cu, fT, fU, aL, fV, cv, aM, fW, cw, fX, fY, fZ, f0, f1, aN int32
	var f2, f3, f4, f5, bp, bq, br, cx, f6, f7, f8, f9, ga, gb, gc, bs int32
	var gd, ge, G, aO, aP, C, gf, cy, cz, gg, gh, gi, gj, bt, gk, bu int32
	var gl, gm, cA, gn, cB, cC, gp, gq, gr, gs, gt, gu, aQ, gv, gw, gx int32
	var cD, gy, bv, gz, w, ad, gA, cE, ae, gB, gC, u, aR, q, gD, cF int32
	var af, gE, aS, gF, cG, gG, gH, gI, gJ, gK, bw, gL, gM, gN, ag, bx int32
	var cH, gO, gP, gQ, gR, gS, gT, gU, cI, gV, ah, gW, cJ, cK, gX, gY int32
	var aT, gZ, cL, g0, g1, aU, g2, g3, g4, g5, g6, g7, by, g8, g9, ha int32
	var bz, hb, aV, hc, cM, bA, hd, he, cN, hf, hg, cO, o, H, hh, cP int32
	var hi, bB, ai, hj, cQ, hk, hl, hm, bC, hn, aj, ho, hp, aW, cR, hq int32
	var hr, hs, bD, ht, ak, hu, hv, aX, hw, cS, hx, hy, hz, bE, hA, aY int32
	var hB, hC, hD, aZ, a0, hE, hF, hG, a1, hH, hI, hJ, cT, x, hK, f int32
	var g, h, i, j, k, hL, hM, hN, hO, hP, hQ, I, hR, hS, hT int32
	var hU float64
	J = 0
	cU = m.G1
	if cU == 2 {
		goto D
	}
	d = l0
	p = l1
	bF = J
	K = J
	L = J
	bG = J
E:
	c5 = m.G1
	if c5 == 2 {
		goto F
	}
	c = J
G:
	dc = m.G1
	if dc == 0 {
		goto H
	}
	al = bF
	v = bG
I:
	de = m.G1
	if de == 0 {
		goto J
	}
	r = al
	am = K
	N = L
K:
	dh = m.G1
	if dh == 0 {
		goto L
	}
	an = am
M:
	dj = m.G1
	bN = 0
	if base.B2i32(dj == bN)|base.B2i32(c == bN) != 0 {
		goto N
	}
	aq = an
O:
	dQ = m.G1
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
	dR = m.G1
	if dR == 0 {
		goto T
	}
	ar = N
U:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(c == 1) != 0 {
		goto V
	}
	bV = r
W:
	n = bV
	bW = a6
	bX = ar
R:
	dV = m.G1
	if dV == 0 {
		goto X
	}
	R = p
	as = bW
	s = bX
Y:
	dX = m.G1
	if dX == 0 {
		goto Z
	}
	at = as
aa:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(c == 2) != 0 {
		goto ab
	}
	aw = at
ac:
	ew = m.G1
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
	ex = m.G1
	if ex == 0 {
		goto ah
	}
	ax = R
ai:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(c == 3) != 0 {
		goto aj
	}
	b9 = s
ak:
	ca = ax
	B = bc
	t = b9
af:
	eB = m.G1
	if eB == 0 {
		goto al
	}
	bd = d
	X = ca
am:
	eD = m.G1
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
	eI = m.G1
	eJ = m.G1
	if eJ != 0 {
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
	eO = m.G1
	if eO == 0 {
		goto ax
	}
	az = ay
ay:
	eQ = m.G1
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
	eV = m.G1
	if eV == 0 {
		goto aD
	}
	ab = az
	aA = n
aE:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(c == 7) != 0 {
		goto aF
	}
	aB = aA
aG:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(c == 8) != 0 {
		goto aH
	}
	bh = aa
aI:
	e4 = m.G1
	if e4 == 0 {
		x = bh
		goto b
	}
	l = ab
	e = bh
	aC = aB
	y = B
	z = t
j:
	e5 = m.G1
	if e5 == 0 {
		goto aJ
	}
	aD = aC
aK:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(c == 9) != 0 {
		goto aL
	}
	bi = aD
aM:
	fa = m.G1
	if fa != 0 {
		goto aN
	}
	aE = base.B2i32(bi == 0)
aO:
	fb = m.G1
	if fb == 0 {
		goto aP
	}
	aF = aE
aQ:
	fc = m.G1
	if fc == 0 {
		goto aR
	}
	bj = aF
aS:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(c == 10) != 0 {
		goto aT
	}
	aI = bj
aU:
	fP = m.G1
	if fP == 0 {
		goto aV
	}
	aJ = aI
k:
	fQ = m.G1
	if fQ == 0 {
		goto aW
	}
	aK = aJ
aX:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(c == 11) != 0 {
		goto aY
	}
	aL = aK
aZ:
	fV = m.G1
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
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(c == 12) != 0 {
		goto a2
	}
	bv = e
a3:
	gz = m.G1
	if gz == 0 {
		x = bv
		goto b
	}
	w = bv
	ad = aM
d:
	gA = m.G1
	if gA == 0 {
		goto a4
	}
	u = ad
	aR = y
	q = z
a5:
	gD = m.G1
	if gD == 0 {
		goto a6
	}
	aS = aR
a7:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(c == 13) != 0 {
		goto a8
	}
	aV = aS
a9:
	hc = m.G1
	if aV != 0 {
		goto ba
	}
	cM = 1
bb:
	if cM == 0 {
		o = u
		H = aV
		goto bc
	}
	bA = aV
bd:
	hd = m.G1
	if hd == 0 {
		goto be
	}
bf:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(c == 14) != 0 {
		goto bg
	}
	cO = u
bh:
	o = cO
	H = bA
bc:
	hh = m.G1
	if hh == 0 {
		goto bi
	}
	bB = l
	ai = w
bj:
	hj = m.G1
	if o != 0 {
		goto bk
	}
	cQ = 1
bl:
	if cQ != 0 {
		goto bm
	}
	aj = ai
bn:
	ho = m.G1
	hp = m.G1
	if hp != 0 {
		goto bo
	}
	aW = base.B2i32(o&3 == 0)
bp:
	if aW != 0 {
		goto bq
	}
	cR = 1
br:
	if cR != 0 {
		goto bs
	}
	ak = aj
bt:
	hu = m.G1
	if hu == 0 {
		goto bu
	}
	aX = aW
bv:
	hw = m.G1
	if aX != 0 {
		goto bw
	}
	cS = 1
bx:
	if cS != 0 {
		goto by
	}
	aY = ak
bz:
	hB = m.G1
	if hB == 0 {
		goto bA
	}
	aZ = aX
	a0 = o
bB:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(c == 18) != 0 {
		goto bC
	}
	a1 = aY
bD:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(c == 19) != 0 {
		goto bE
	}
	cT = a1
bF:
	x = cT
b:
	hK = m.G1
	if hK == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 24
	cY = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(D)))
	c0 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = cZ
	p = c4
	bF = c0
	K = c1
	L = c2
	bG = c3
	goto E
a:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = k
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = v
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 24
	m.StepsLeft = b
	return 0
F:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	c = db
	goto G
H:
	dd = m.G0
	bH = dd - 48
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
	df = base.B2i32(bJ&31 != 14)
	if bJ&31 != 14 {
		l = d
		e = p
		aC = df
		y = K
		z = L
		goto j
	}
	bK = 12
	bL = *(*int32)(unsafe.Add(a, uint32(p+bK)))
	dg = *(*int32)(unsafe.Add(a, uint32(d+bK)))
	r = dg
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
	di = *(*int32)(unsafe.Add(a, uint32(O)))
	an = di
	goto M
s:
	switch r {
	case 0:
		O = 28510708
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
	bM = 28512220
bK:
	O = bM
	goto e
bI:
	O = 28510704
	goto e
bH:
	O = 28510700
	goto e
bJ:
	bM = 28510636
	goto bK
N:
	bO = 0
	dk = m.G1
	if dk == 2 {
		goto bL
	}
	P = an
	a3 = 45
	bP = bO
bM:
	ds = m.G1
	if ds == 2 {
		goto bN
	}
	bQ = bO
bO:
	dz = m.G1
	if dz == 0 {
		goto bP
	}
	Q = bP
bQ:
	dA = m.G1
	bR = 0
	if base.B2i32(dA == bR)|base.B2i32(bQ == bR) != 0 {
		goto bR
	}
	ao = P
bS:
	dD = m.G1
	if dD == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dP = m.G1
	if dP == 1 {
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
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 12
	do = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(a2)))
	dq = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	P = dp
	a3 = dq
	bP = dr
	goto bM
bU:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bS
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = P
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = Q
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	a5 = 0
	goto l
bN:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bQ = dy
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
	dB = Fn10876(m, P, a3, bS)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto bU
	}
	ao = dB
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
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if dE&15 == 7 {
		ap = Q
		goto m
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = int32(uint32(dF)>>20) & 1
m:
	a5 = ap
	goto l
P:
	bU = dQ
	goto Q
T:
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = N
	ar = v + 32
	goto U
V:
	a7 = 1
	m.StepsLeft = b - 1
	dT = Fn10885(m, r, 45, a7, ar)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == a7 {
		f = d
		g = p
		h = r
		i = a6
		j = ar
		k = a7
		goto a
	}
	bV = dT
	goto W
X:
	bY = 16
	dW = *(*int32)(unsafe.Add(a, uint32(d+bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(p+bY)))
	R = bZ
	as = base.B2i32(bZ != 1)
	s = dW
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
	dY = *(*int32)(unsafe.Add(a, uint32(S)))
	at = dY
	goto aa
t:
	switch s {
	case 0:
		S = 28510708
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
	b0 = 28512220
bY:
	S = b0
	goto f
bW:
	S = 28510704
	goto f
bV:
	S = 28510700
	goto f
bX:
	b0 = 28510636
	goto bY
ab:
	b1 = 0
	d0 = m.G1
	if d0 == 2 {
		goto bZ
	}
	T = at
	a9 = 45
	b2 = b1
b0:
	d8 = m.G1
	if d8 == 2 {
		goto b1
	}
	b3 = b1
b2:
	ef = m.G1
	if ef == 0 {
		goto b3
	}
	U = b2
b4:
	eg = m.G1
	b4 = 0
	if base.B2i32(eg == b4)|base.B2i32(b3 == b4) != 0 {
		goto b5
	}
	au = T
b6:
	ej = m.G1
	if ej == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ev = m.G1
	if ev == 1 {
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
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 12
	d4 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	d6 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	T = d5
	a9 = d6
	b2 = d7
	goto b0
b8:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = b5
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = T
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = U
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 12
	bb = 0
	goto n
b1:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	b3 = ee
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
	eh = Fn10876(m, T, a9, b5)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto b8
	}
	au = eh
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
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if ek&15 == 7 {
		av = U
		goto o
	}
	el = *(*int32)(unsafe.Add(a, uint32(au)))
	av = int32(uint32(el)>>20) & 1
o:
	bb = av
	goto n
ad:
	b7 = ew
	goto ae
ah:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = R
	ax = v + 16
	goto ai
aj:
	b8 = 1
	m.StepsLeft = b - 1
	ez = Fn10885(m, s, 45, b8, ax)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == b8 {
		f = d
		g = ax
		h = n
		i = bc
		j = s
		k = 3
		goto a
	}
	b9 = ez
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
	eC = *(*int32)(unsafe.Add(a, uint32(W)))
	bd = V
	X = eC
	goto am
u:
	switch d {
	case 0:
		V = d
		W = 28510708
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
	cc = 28512220
cc:
	V = cb
	W = cc
	goto g
ca:
	V = d
	W = 28510704
	goto g
b9:
	V = d
	W = 28510700
	goto g
cb:
	cc = 28510636
	goto cc
an:
	cd = eD
	goto ao
ap:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(c == 4) != 0 {
		goto cd
	}
	be = X
ce:
	eH = m.G1
	if eH == 0 {
		x = be
		goto b
	}
	Y = be
	goto aq
cd:
	m.StepsLeft = b - 1
	eF = Fn4516(m, X, n, t)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		f = bd
		g = X
		h = n
		i = B
		j = t
		k = 4
		goto a
	}
	be = eF
	goto ce
ar:
	ay = bd
	goto as
at:
	ce = eI
	goto au
av:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(c == 5) != 0 {
		goto cf
	}
	bf = Y
cg:
	eN = m.G1
	if eN == 0 {
		x = bf
		goto b
	}
	Z = bf
	goto aw
cf:
	m.StepsLeft = b - 1
	eL = Fn4516(m, Y, n, t)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		f = ay
		g = Y
		h = n
		i = B
		j = t
		k = 5
		goto a
	}
	bf = eL
	goto cg
ax:
	eP = *(*int32)(unsafe.Add(a, uint32(n)))
	az = base.B2i32(eP&31 == 14)
	goto ay
az:
	cf = eQ
	goto aA
aB:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(c == 6) != 0 {
		goto ch
	}
	bg = Z
ci:
	eU = m.G1
	if eU == 0 {
		x = bg
		goto b
	}
	aa = bg
	goto aC
ch:
	m.StepsLeft = b - 1
	eS = Fn4516(m, Z, n, t)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		f = az
		g = Z
		h = n
		i = B
		j = t
		k = 6
		goto a
	}
	bg = eS
	goto ci
aD:
	eW = *(*int32)(unsafe.Add(a, uint32(n+12)))
	eX = *(*int32)(unsafe.Add(a, uint32(n+16)))
	ab = eW
	aA = eX
	goto aE
aF:
	m.StepsLeft = b - 1
	eZ = Fn4522(m, aA, t)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		f = ab
		g = aa
		h = aA
		i = B
		j = t
		k = 7
		goto a
	}
	aB = eZ
	goto aG
aH:
	m.StepsLeft = b - 1
	e2 = Fn4516(m, aa, ab, aB)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		f = ab
		g = aa
		h = aB
		i = B
		j = t
		k = 8
		goto a
	}
	bh = e2
	goto aI
aJ:
	e6 = *(*int32)(unsafe.Add(a, _consts[54]))
	aD = e6
	goto aK
aL:
	m.StepsLeft = b - 1
	e8 = Fn7645(m, e, aD)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		f = l
		g = e
		h = aD
		i = y
		j = z
		k = 9
		goto a
	}
	bi = e8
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
	fd = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = fd&31 - 4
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
	ff = m.G1
	if ff == 2 {
		goto cj
	}
	bl = e
	cj = bk
ck:
	fm = m.G1
	if fm == 2 {
		goto cl
	}
	ck = bk
cm:
	ft = m.G1
	if ft == 0 {
		goto cn
	}
	E = bl
	aH = cj
	cm = bk
co:
	fx = m.G1
	if fx == 0 {
		goto cp
	}
	bn = aH
cq:
	fA = m.G1
	co = 0
	if base.B2i32(fA == co)|base.B2i32(ck == co) != 0 {
		goto cr
	}
	cq = E
cs:
	fD = m.G1
	if fD != 0 {
		goto ct
	}
	cr = base.B2i32(cq != 0)
cu:
	bo = cr
v:
	fE = m.G1
	if fE == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fO = m.G1
	if fO == 1 {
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
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 8
	fj = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(ci)))
	fl = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	bl = fk
	cj = fl
	goto ck
cw:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = 0
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = E
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = bn
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 8
	ac = 0
	goto c
cl:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ck = fs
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
	fu = *(*int32)(unsafe.Add(a, uint32(A)))
	switch fu&31 - 4 {
	case 0:
		goto cx
	default:
	case 6:
		goto w
	case 11:
		goto cy
	}
x:
	fw = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	E = A
	aH = fw & 32
	cm = cl
	goto co
cy:
	fv = *(*int32)(unsafe.Add(a, uint32(A+12)))
	ac = base.B2i32(fv == 1)
	goto c
cx:
	hU = *(*float64)(unsafe.Add(a, uint32(A+12)))
	ac = base.F64_eq(hU, float64(0))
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
	fy = *(*int32)(unsafe.Add(a, _consts[3]))
	if cn == fy {
		bm = F
		goto y
	}
	fz = *(*int32)(unsafe.Add(a, _consts[56]))
	if fz == cn {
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
	fB = Fn10883(m, E, cp)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == cp {
		goto cw
	}
	cq = fB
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
	fR = *(*int32)(unsafe.Add(a, _consts[57]))
	aK = fR
	goto aX
aY:
	cu = 0
	m.StepsLeft = b - 1
	fT = Fn10885(m, e, aK, cu, cu)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		f = l
		g = e
		h = aK
		i = y
		j = z
		k = 11
		goto a
	}
	aL = fT
	goto aZ
a0:
	cv = fV
	goto a1
a2:
	cw = 0
	fX = m.G1
	if fX == 2 {
		goto cz
	}
	bp = l
	bq = e
	br = 45
	cx = cw
cA:
	f6 = m.G1
	if f6 == 2 {
		goto cB
	}
	bs = cw
cC:
	gd = m.G1
	if gd == 0 {
		goto cD
	}
	aO = bp
	aP = bq
	C = cx
cE:
	gf = m.G1
	cy = 0
	if base.B2i32(gf == cy)|base.B2i32(bs == cy) != 0 {
		goto cF
	}
cG:
	gh = m.G1
	if gh == 0 {
		goto cH
	}
	bt = aO
cI:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(bs == 1) != 0 {
		goto cJ
	}
	cA = aP
cK:
	gn = m.G1
	if gn == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	gy = m.G1
	if gy == 1 {
		f = l
		g = e
		h = aM
		i = y
		j = z
		k = 12
		goto a
	}
	bv = cD
	goto a3
cz:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 16
	f1 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(aN)))
	f3 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	bp = f2
	bq = f3
	br = f4
	cx = f5
	goto cA
A:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = cC
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cB
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = C
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 16
	cD = 0
	goto z
cB:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	bs = gc
	goto cC
cD:
	ge = m.G0
	G = ge - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bp
	aO = G + 12
	aP = G + 8
	C = G
	goto cE
cF:
	cz = 1
	m.StepsLeft = b - 1
	Fn7433(m, aO, aP, cz)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == cz {
		cB = aO
		cC = 0
		goto A
	}
	goto cG
cH:
	gi = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bt = gj
	goto cI
cJ:
	bu = 1
	m.StepsLeft = b - 1
	gl = Fn10885(m, bt, br, bu, C)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == bu {
		cB = bt
		cC = bu
		goto A
	}
	cA = gl
	goto cK
cL:
	m.G0 = C + 16
	cD = cA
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
	gB = *(*int32)(unsafe.Add(a, uint32(ae)))
	gC = *(*int32)(unsafe.Add(a, uint32(l+12)))
	u = gC
	aR = base.B2i32(w != 1)
	q = gB
	goto a5
B:
	switch l {
	case 0:
		ae = 28510708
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
	cE = 28512220
cP:
	ae = cE
	goto h
cN:
	ae = 28510704
	goto h
cM:
	ae = 28510700
	goto h
cO:
	cE = 28510636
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
	gE = *(*int32)(unsafe.Add(a, uint32(af)))
	aS = gE
	goto a7
C:
	switch u {
	case 0:
		af = 28510708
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
	cF = 28512220
cT:
	af = cF
	goto i
cR:
	af = 28510704
	goto i
cQ:
	af = 28510700
	goto i
cS:
	cF = 28510636
	goto cT
a8:
	cG = 0
	gG = m.G1
	if gG == 2 {
		goto cU
	}
	ag = aS
	bx = 45
	cH = cG
cV:
	gO = m.G1
	if gO == 2 {
		goto cW
	}
	cI = cG
cX:
	gV = m.G1
	if gV == 0 {
		goto cY
	}
	ah = cH
cZ:
	gW = m.G1
	cJ = 0
	if base.B2i32(gW == cJ)|base.B2i32(cI == cJ) != 0 {
		goto c0
	}
	aT = ag
c1:
	gZ = m.G1
	if gZ == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hb = m.G1
	if hb == 1 {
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
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 12
	gK = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(bw)))
	gM = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	ag = gL
	bx = gM
	cH = gN
	goto cV
c3:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = cK
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(by))) = ag
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = ah
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 12
	bz = 0
	goto p
cW:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	cI = gU
	goto cX
cY:
	if ag != 0 {
		ah = 0
		goto cZ
	}
	bz = 1
	goto p
c0:
	cK = 0
	m.StepsLeft = b - 1
	gX = Fn10876(m, ag, bx, cK)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		goto c3
	}
	aT = gX
	goto c1
c2:
	if aT == 0 {
		aU = ah
		goto q
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	if cL == 0 {
		aU = ah
		goto q
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if g0&15 == 7 {
		aU = ah
		goto q
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = int32(uint32(g1)>>20) & 1
q:
	bz = aU
	goto p
ba:
	cM = hc
	goto bb
be:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	goto bf
bg:
	cN = 1
	m.StepsLeft = b - 1
	hf = Fn10885(m, u, 45, cN, v)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == cN {
		f = l
		g = w
		h = u
		i = bA
		j = q
		k = 14
		goto a
	}
	cO = hf
	goto bh
bi:
	cP = l + 16
	hi = *(*int32)(unsafe.Add(a, uint32(cP)))
	bB = cP
	ai = hi
	goto bj
bk:
	cQ = hj
	goto bl
bm:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(c == 15) != 0 {
		goto c4
	}
	bC = ai
c5:
	hn = m.G1
	if hn == 0 {
		x = bC
		goto b
	}
	aj = bC
	goto bn
c4:
	m.StepsLeft = b - 1
	hl = Fn4516(m, q, o, ai)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		f = bB
		g = ai
		h = o
		i = H
		j = q
		k = 15
		goto a
	}
	bC = hl
	goto c5
bo:
	aW = bB
	goto bp
bq:
	cR = ho
	goto br
bs:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(c == 16) != 0 {
		goto c6
	}
	bD = aj
c7:
	ht = m.G1
	if ht == 0 {
		x = bD
		goto b
	}
	ak = bD
	goto bt
c6:
	m.StepsLeft = b - 1
	hr = Fn4516(m, q, o, aj)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		f = aW
		g = aj
		h = o
		i = H
		j = q
		k = 16
		goto a
	}
	bD = hr
	goto c7
bu:
	hv = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = base.B2i32(hv&31 == 14)
	goto bv
bw:
	cS = hw
	goto bx
by:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(c == 17) != 0 {
		goto c8
	}
	bE = ak
c9:
	hA = m.G1
	if hA == 0 {
		x = bE
		goto b
	}
	aY = bE
	goto bz
c8:
	m.StepsLeft = b - 1
	hy = Fn4516(m, q, o, ak)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		f = aX
		g = ak
		h = o
		i = H
		j = q
		k = 17
		goto a
	}
	bE = hy
	goto c9
bA:
	hC = *(*int32)(unsafe.Add(a, uint32(o+12)))
	hD = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aZ = hC
	a0 = hD
	goto bB
bC:
	m.StepsLeft = b - 1
	hF = Fn4522(m, a0, aY)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		f = aZ
		g = aY
		h = a0
		i = H
		j = q
		k = 18
		goto a
	}
	a1 = hF
	goto bD
bE:
	m.StepsLeft = b - 1
	hI = Fn4516(m, q, aZ, a1)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		f = aZ
		g = a1
		h = a0
		i = H
		j = q
		k = 19
		goto a
	}
	cT = hI
	goto bF
bG:
	m.G0 = v + 48
	m.StepsLeft = b
	return x
}
func Fn5484(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, gi, gj, gk, gl, gm, E, gn, gp, gq, gr, gs, gt, gu, gv, gw int32
	var gx, gy, H, y, cb, dz, O, cc, dA, cd, p, P, u, gz, gA, gB int32
	var gC, gD, gE, gF, c, gG, dB, dC, ce, q, gH, dD, ba, gI, gJ, gK int32
	var gL, gM, cf, gN, gO, gP, av, dE, dF, gQ, gR, gS, gT, gU, gV, gW int32
	var aw, gX, gY, dG, dH, Y, dI, ax, gZ, g0, g1, dJ, g2, g3, cg, g4 int32
	var bb, g5, ay, g6, g7, dK, g8, bc, g9, dL, ha, bd, hb, hc, hd, ch int32
	var he, ci, hf, hg, hh, be, bf, bg, hi, hj, hk, hl, hm, hn, cj, ho int32
	var hp, hq, dM, hr, S, hs, ht, ck, hu, dN, hv, z, az, I, hw, hx int32
	var hy, bh, hz, bi, hA, hB, hC, hD, hE, bj, hF, hG, hH, hI, bk, cl int32
	var dO, dP, hJ, hK, hL, hM, hN, hO, hP, dQ, hQ, hR, hS, cm, cn, hT int32
	var dR, hU, hV, dS, hW, hX, hY, hZ, h0, h1, h2, bl, h3, h4, h5, dT int32
	var dU, h6, aA, h7, dV, dW, h8, h9, bm, ia, aB, dX, ib, dY, ic, dZ int32
	var d0, d1, d2, bn, d3, id, ie, bo, ig, bp, ih, ii, ij, ik, il, bq int32
	var im, in, io, ip, br, co, d4, d5, iq, ir, is, it, iu, iv, iw, d6 int32
	var ix, iy, iz, cp, cq, iA, d7, iB, iC, d8, iD, iE, iF, iG, iH, iI int32
	var iJ, bs, iK, iL, iM, d9, iN, bt, iO, ea, iP, iQ, eb, A, ec, iR int32
	var ed, iS, ee, ef, T, eg, Z, cr, bu, U, V, iT, eh, iU, iV, iW int32
	var iX, iY, cs, iZ, i0, i1, ct, aC, cu, i2, i3, i4, i5, i6, i7, i8 int32
	var cv, i9, ja, bv, jb, ei, ej, jc, jd, bw, je, jf, cw, jg, jh, ek int32
	var ji, el, jj, em, en, eo, jk, jl, jm, jn, jo, jp, cx, jq, jr, js int32
	var ep, jt, eq, ju, er, jv, jw, es, cy, ah, jx, jy, jz, cz, jA, bx int32
	var jB, jC, by, jD, et, jE, jF, jG, jH, jI, cA, jJ, jK, jL, B, aa int32
	var cB, jM, jN, jO, jP, jQ, jR, jS, ai, jT, eu, jU, jV, cC, jW, jX int32
	var bz, jY, jZ, ev, j0, ew, j1, j2, bA, j3, j4, j5, ex, j6, cD, aD int32
	var bB, j7, j8, j9, ka, cE, kb, kc, kd, ke, kf, aE, aF, aG, kg, kh int32
	var ki, kj, kk, kl, cF, km, kn, ko, ey, kp, cG, kq, bC, kr, ks, kt int32
	var ez, cH, eA, eB, eC, eD, ku, J, bD, cI, W, aH, ab, aj, kv, bE int32
	var kw, cJ, kx, ky, kz, kA, kB, cK, kC, kD, kE, bF, cL, cM, kF, kG int32
	var kH, kI, kJ, kK, kL, cN, kM, eE, kN, kO, bG, kP, kQ, eF, kR, eG int32
	var kS, kT, eH, eI, kU, kV, kW, kX, kY, kZ, cO, k0, k1, k2, eJ, k3 int32
	var Q, k4, k5, bH, k6, eK, k7, k8, k9, la, lb, eL, lc, ld, aI, eM int32
	var le, lf, lg, lh, li, lj, lk, eN, ll, lm, cP, ln, eO, lo, lp, eP int32
	var lq, lr, ls, lt, lu, lv, lw, eQ, lx, ly, lz, eR, lA, o, lB, eS int32
	var lC, cQ, r, lD, lE, lF, t, lG, lH, aJ, lI, eT, lJ, lK, lL, lM int32
	var lN, eU, lO, lP, bI, eV, lQ, lR, lS, lT, lU, lV, lW, eW, lX, lY int32
	var cR, lZ, eX, cS, l2, l3, eY, l4, l5, l6, l7, l8, l9, ma, eZ, mb int32
	var mc, md, e0, me, ak, mf, mg, mh, mi, e1, mj, e2, cT, bJ, mk, e3 int32
	var cU, cV, bK, cW, cX, v, ml, e4, mm, mn, mo, mp, mq, cY, mr, ms int32
	var mt, cZ, aK, c0, mu, mv, mw, mx, my, mz, mA, c1, mB, mC, bL, mD int32
	var e5, e6, mE, mF, bM, mG, mH, c2, mI, mJ, e7, mK, e8, mL, e9, fa int32
	var fb, mM, mN, mO, mP, mQ, mR, c3, mS, mT, mU, fc, mV, fd, mW, fe int32
	var ff, fg, C, X, s, fh, w, mX, c4, fi, mY, mZ, m0, fj, fk, R int32
	var c5, m1, fl, m2, m3, aL, m4, fm, m5, m6, m7, c6, m8, aM, m9, c7 int32
	var na, nb, nc, nd, ne, aN, nf, ng, nh, ni, nj, bN, c8, c9, da, db int32
	var nk, nl, nm, nn, no, np, nq, nr, fn, fo, ns, nt, fp, nu, nv, nw int32
	var nx, ny, nz, nA, aO, nB, nC, nD, fq, nE, dc, nF, bO, nG, dd, nH int32
	var nI, nJ, nK, nL, fr, nM, nN, bP, fs, nO, nP, nQ, nR, nS, nT, nU int32
	var ft, nV, fu, ac, fv, nW, nX, nY, fw, nZ, n0, de, n1, fx, n2, n3 int32
	var n4, n5, n6, n7, n8, fy, n9, oa, ob, fz, oc, fA, od, oe, fB, bQ int32
	var df, of, bR, og, oh, oi, oj, ok, bS, ol, om, on, oo, x, fC, fD int32
	var aP, op, oq, or, os, ot, ou, ov, al, ow, ox, fE, fF, bT, dg, oy int32
	var fG, dh, oz, fH, oA, oB, K, oC, bU, oD, bV, fI, fJ, aQ, di, oE int32
	var oF, fK, oG, aR, oH, oI, oJ, bW, bX, oK, oL, oM, fL, ad, am, an int32
	var ao, oN, oO, oP, bY, oQ, oR, oS, fM, oT, aS, aT, aU, aV, aW, oU int32
	var oV, oW, oX, oY, oZ, bZ, o0, o1, o2, fN, o3, ap, o4, o5, b0, o6 int32
	var o7, L, o8, fO, o9, pa, pb, pc, pd, aX, pe, pf, pg, ph, pi, aY int32
	var N, ae, dj, fP, pj, pk, pl, pm, pn, po, pp, aq, pq, fQ, pr, ps int32
	var fR, b1, pt, fS, fT, dk, pu, fU, dl, pv, pw, fV, px, ar, fW, py int32
	var pz, as, pA, fX, pB, pC, pD, pE, b2, pF, pG, pH, fY, fZ, pI, f0 int32
	var pJ, pK, pL, pM, pN, aZ, a0, a1, a2, pO, pP, pQ, pR, pS, pT, a3 int32
	var pU, pV, pW, pX, pY, f1, pZ, p0, f2, b3, p1, p2, p3, b4, p4, f3 int32
	var p5, b5, dm, p6, f4, p7, p8, p9, qa, qb, dn, qc, qd, qe, D, af int32
	var do, qf, qg, qh, qi, qj, qk, ql, at, qm, f5, qn, qo, dp, qp, qq int32
	var b6, qr, qs, f6, qt, f7, qu, qv, b7, qw, qx, qy, f8, qz, dq, a4 int32
	var b8, qA, qB, qC, qD, dr, qE, qF, qG, qH, qI, a5, a6, a7, qJ, qK int32
	var qL, qM, qN, qO, ds, qP, qQ, qR, f9, qS, dt, qT, b9, du, ca, qU int32
	var qV, au, a8, a9, qW, qX, qY, dv, dw, ga, gb, qZ, q0, gc, gd, ge int32
	var gf, gg, dx, gh, q1, dy, q2, q3, q4, q5, ag, q6, d, e, f, g int32
	var h, i, j, k, l, n, q7, q8, q9, ra, rb, rc, F, rd, re, rf int32
	_, _, _ = pJ, pM, q3
	G = 0
	gi = m.G1
	if gi == 2 {
		goto J
	}
	H = l0
	y = l1
	cb = G
	dz = G
	O = G
	cc = G
	dA = G
	cd = G
	p = G
	P = G
	u = G
K:
	gz = m.G1
	if gz == 2 {
		goto L
	}
	c = G
M:
	gG = m.G1
	if gG == 0 {
		goto N
	}
	ce = dz
	q = dA
O:
	gH = m.G1
	dD = 0
	if base.B2i32(gH == dD)|base.B2i32(c == dD) != 0 {
		goto P
	}
	S = cb
Q:
	hs = m.G1
	if hs == 0 {
		goto R
	}
	ck = ce
S:
	hu = m.G1
	if hu == 0 {
		goto T
	}
	z = ck
	az = cc
	I = cd
U:
	hw = m.G1
	if hw == 0 {
		goto V
	}
	bh = az
W:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(c == 1) != 0 {
		goto X
	}
	aA = bh
Y:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(c == 2) != 0 {
		goto Z
	}
	bm = S
aa:
	ia = m.G1
	if ia == 0 {
		goto ab
	}
	aB = bm
	dX = aA
ac:
	ib = m.G1
	if ib == 0 {
		goto ad
	}
	d2 = dX
ae:
	bn = aB
	d3 = d2
af:
	id = m.G1
	if id == 0 {
		goto ag
	}
	bo = d3
ah:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(c == 3) != 0 {
		goto ai
	}
	bt = bo
aj:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(c == 4) != 0 {
		goto ak
	}
	eb = bn
al:
	A = eb
	ec = bt
am:
	iR = m.G1
	if iR == 0 {
		goto an
	}
	ee = z
	ef = O
	T = ec
	eg = I
	Z = P
ao:
	cr = y
	bu = ee
	U = ef
	V = eg
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(c == 5) != 0 {
		goto aq
	}
	eq = cr
ar:
	ju = m.G1
	if ju == 0 {
		goto as
	}
	cy = eq
	ah = bu
at:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(c == 6) != 0 {
		goto au
	}
	cz = cy
av:
	jA = m.G1
	if jA != 0 {
		goto aw
	}
	bx = base.B2i32(cz == 0)
ax:
	jB = m.G1
	if jB == 0 {
		goto ay
	}
	by = bx
az:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(c == 7) != 0 {
		goto aA
	}
	cG = by
aB:
	kq = m.G1
	if kq == 0 {
		goto aC
	}
	bC = cG
aD:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(c == 8) != 0 {
		goto aE
	}
aF:
	kt = m.G1
	if kt == 0 {
		goto aG
	}
	eB = ah
	eC = U
	eD = V
aH:
	ku = m.G1
	if ku == 0 {
		goto aI
	}
	J = bC
	bD = A
	cI = eB
	W = eC
	aH = T
	ab = eD
	aj = Z
n:
	kv = m.G1
	if kv != 0 {
		goto aJ
	}
	bE = q + 8
aK:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(c == 9) != 0 {
		goto aL
	}
	Q = bD
aM:
	k4 = m.G1
	if k4 == 0 {
		goto aN
	}
	bH = bE
aO:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(c == 10) != 0 {
		goto aP
	}
	o = aH
aQ:
	lB = m.G1
	if lB == 0 {
		goto aR
	}
	cQ = bH
	r = u
aS:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(c == 11) != 0 {
		goto aT
	}
	t = aj
aU:
	lG = m.G1
	if lG == 0 {
		goto aV
	}
	aJ = cQ
aW:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(c == 12) != 0 {
		goto aX
	}
	ak = ab
aY:
	mf = m.G1
	if mf == 0 {
		goto aZ
	}
a0:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(c == 13) != 0 {
		goto a1
	}
	e1 = aJ
a2:
	mj = m.G1
	if mj == 0 {
		goto a3
	}
	cT = e1
	bJ = W
a4:
	mk = m.G1
	if mk == 0 {
		goto a5
	}
	e3 = p
a6:
	cU = J
	cV = Q
	bK = cT
	cW = bJ
	cX = ak
	v = e3
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(c == 14) != 0 {
		goto a8
	}
	fd = bK
a9:
	mW = m.G1
	if mW == 0 {
		goto ba
	}
	ff = fd
	fg = cX
bb:
	C = cU
	X = cV
	s = ff
	fh = cW
	w = fg
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mX = m.G1
	if mX == 0 {
		goto bd
	}
	R = X
	c5 = fh
be:
	m1 = m.G1
	if m1 == 0 {
		goto bf
	}
	aL = c5
bg:
	m4 = m.G1
	if aL != 0 {
		goto bh
	}
	fm = 1
bi:
	if fm != 0 {
		goto bj
	}
	aM = aL
bk:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(c == 16) != 0 {
		goto bl
	}
	dc = R
bm:
	nF = m.G1
	if nF == 0 {
		goto bn
	}
	bO = dc
bo:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(c == 17) != 0 {
		goto bp
	}
	fA = bO
bq:
	od = m.G1
	if od == 0 {
		goto br
	}
	fB = fA
bs:
	bQ = fB
	df = aM
bt:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(c == 18) != 0 {
		goto bu
	}
	ap = df
bv:
	o4 = m.G1
	if o4 == 0 {
		goto bw
	}
	b0 = bQ
bx:
	o6 = m.G1
	if o6 == 0 {
		goto by
	}
	L = b0
bz:
	o8 = m.G1
	if base.B2i32(o8 == 0)|base.B2i32(c == 19) != 0 {
		goto bA
	}
bB:
	pY = m.G1
	if pY == 0 {
		goto bC
	}
	b3 = ap
bD:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(c == 20) != 0 {
		goto bE
	}
	b4 = b3
bF:
	p4 = m.G1
	if p4 == 0 {
		goto bG
	}
	b5 = C
	dm = b4
bH:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(c == 21) != 0 {
		goto bI
	}
	dt = b5
bJ:
	qT = m.G1
	if qT == 0 {
		goto bK
	}
	b9 = dt
	du = L
	ca = dm
o:
	qU = m.G1
	if qU == 0 {
		goto bL
	}
	au = b9
	a8 = du
	a9 = ca
p:
	qW = m.G1
	if base.B2i32(qW == 0)|base.B2i32(c == 22) != 0 {
		goto bM
	}
bN:
	qY = m.G1
	if qY == 0 {
		goto bO
	}
	ga = s
	gb = v
bP:
	qZ = m.G1
	if qZ == 0 {
		goto bQ
	}
	gc = w
bR:
	gd = au
	ge = a8
	gf = ga
	gg = a9
	dx = gc
	gh = gb
bS:
	q1 = m.G1
	if q1 != 0 {
		goto bT
	}
	dy = 0
bU:
	q2 = m.G1
	if base.B2i32(q2 == 0)|base.B2i32(c == 23) != 0 {
		goto bV
	}
bW:
	q5 = m.G1
	if q5 == 0 {
		goto bX
	}
bY:
	ag = dy
b:
	q6 = m.G1
	if q6 == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 44
	gm = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(E)))
	gp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(E)+16))
	gs = *(*int32)(unsafe.Add(a, uint32(E)+20))
	gt = *(*int32)(unsafe.Add(a, uint32(E)+24))
	gu = *(*int32)(unsafe.Add(a, uint32(E)+28))
	gv = *(*int32)(unsafe.Add(a, uint32(E)+32))
	gw = *(*int32)(unsafe.Add(a, uint32(E)+36))
	gx = *(*int32)(unsafe.Add(a, uint32(E)+40))
	gy = *(*int32)(unsafe.Add(a, uint32(E)+4))
	H = gn
	y = gy
	cb = gp
	dz = gq
	O = gr
	cc = gs
	dA = gt
	cd = gu
	p = gv
	P = gw
	u = gx
	goto K
a:
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = n
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb + 4
	rc = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = l
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf + 44
	m.StepsLeft = b
	return 0
L:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	c = gF
	goto M
N:
	dB = m.G0
	dC = dB - 16
	m.G0 = dC
	ce = dB
	q = dC
	goto O
P:
	ba = 0
	gI = m.G1
	if gI == 2 {
		goto b0
	}
	av = H
	dE = ba
	dF = ba
b1:
	gQ = m.G1
	if gQ == 2 {
		goto b2
	}
	aw = ba
b3:
	gX = m.G1
	if gX == 0 {
		goto b4
	}
	Y = dE
	dI = ba
	ax = dF
b5:
	gZ = m.G1
	if gZ == 0 {
		goto b6
	}
b7:
	g1 = m.G1
	dJ = 0
	if base.B2i32(g1 == dJ)|base.B2i32(aw == dJ) != 0 {
		goto b8
	}
	cg = Y
b9:
	g4 = m.G1
	if g4 == 0 {
		goto ca
	}
cb:
	bb = cg
cc:
	g5 = m.G1
	if g5 != 0 {
		goto cd
	}
	ay = ax + 12
ce:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(aw == 1) != 0 {
		goto cf
	}
	bc = bb
cg:
	g9 = m.G1
	if g9 == 0 {
		goto ch
	}
	bd = bc
ci:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(aw == 2) != 0 {
		goto cj
	}
ck:
	hd = m.G1
	if hd == 0 {
		goto cl
	}
	ch = bd
cm:
	he = m.G1
	if he == 0 {
		goto cn
	}
	ci = ch
co:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(aw == 3) != 0 {
		goto cp
	}
cq:
	hh = m.G1
	if hh == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hr = m.G1
	if hr == 1 {
		d = y
		e = cb
		f = ce
		g = O
		h = cc
		i = cd
		j = p
		k = P
		l = u
		n = 0
		goto a
	}
	S = dM
	goto Q
b0:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 12
	gM = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(cf)))
	gO = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	av = gN
	dE = gO
	dF = gP
	goto b1
g:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = bg
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = be
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = ax
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 12
	dM = 0
	goto q
b2:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 4
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	aw = gW
	goto b3
b4:
	gY = m.G0
	dG = gY - 16
	m.G0 = dG
	dH = *(*int32)(unsafe.Add(a, uint32(av)))
	Y = dH
	dI = base.B2i32(dH == 0)
	ax = dG
	goto b5
b6:
	if dI != 0 {
		goto r
	}
	if Y&3 != 0 {
		goto r
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if g0&31 == 5 {
		bb = Y
		goto cc
	}
r:
	goto b7
b8:
	m.StepsLeft = b - 1
	g2 = Fn7669(m, Y, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		be = av
		bf = Y
		bg = 0
		goto g
	}
	cg = g2
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(av))) = cg
	goto cb
cd:
	ay = av
	goto ce
cf:
	m.StepsLeft = b - 1
	g7 = Fn9629(m, bb, ay)
	a = m.M
	b = m.StepsLeft
	dK = 1
	g8 = m.G1
	if g8 == dK {
		be = ay
		bf = bb
		bg = dK
		goto g
	}
	bc = g7
	goto cg
ch:
	if bc != 0 {
		ch = bc
		goto cm
	}
	dL = *(*int32)(unsafe.Add(a, _consts[46]))
	ha = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if ha != 0 {
		ci = dL
		goto co
	}
	bd = dL
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn5083(m, bd, 25258182, 0)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		be = ay
		bf = bd
		bg = 2
		goto g
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	m.G0 = ax + 16
	dM = ch
	goto q
cp:
	m.StepsLeft = b - 1
	Fn5083(m, ci, 25221152, 0)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		be = ay
		bf = ci
		bg = 3
		goto g
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ht = *(*int32)(unsafe.Add(a, uint32(y)))
	ck = ht
	goto S
T:
	if ck != 0 {
		dN = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
		hv = *(*int32)(unsafe.Add(a, uint32(H)))
		z = hv
		az = dN - 46
		I = dN
		goto U
	}
	ag = 0
	goto b
V:
	switch az {
	case 0:
		aB = S
		dX = az
		goto ac
	case 1:
		bn = S
		d3 = az
		goto af
	default:
	}
	hx = base.B2i32(I != 126)
	if I != 126 {
		J = y
		bD = S
		cI = z
		W = O
		aH = hx
		ab = I
		aj = P
		goto n
	}
	hy = *(*int32)(unsafe.Add(a, uint32(z+12)))
	bh = hy + 3
	goto W
X:
	bi = 0
	hA = m.G1
	if hA == 2 {
		goto cs
	}
	bk = bi
	cl = bh
	dO = bi
	dP = bi
ct:
	hJ = m.G1
	if hJ == 2 {
		goto cu
	}
	dQ = bi
cv:
	hQ = m.G1
	if hQ == 0 {
		goto cw
	}
	cm = dO
	cn = dP
cx:
	hT = m.G1
	dR = 0
	if base.B2i32(hT == dR)|base.B2i32(dQ == dR) != 0 {
		goto cy
	}
	dS = bk
cz:
	hW = m.G1
	if hW == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dU = 1
	h6 = m.G1
	if h6 == dU {
		d = y
		e = S
		f = z
		g = O
		h = bh
		i = I
		j = p
		k = P
		l = u
		n = dU
		goto a
	}
	aA = dT
	goto Y
cs:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 16
	hE = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(bj)))
	hG = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bk = hF
	cl = hG
	dO = hI
	dP = hH
	goto ct
cB:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = 0
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	h2 = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = cm
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 16
	dT = 0
	goto s
cu:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	dQ = hP
	goto cv
cw:
	hR = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	hS = Fn4660(m)
	a = m.M
	b = m.StepsLeft
	cm = hR
	cn = hS
	goto cx
cy:
	m.StepsLeft = b - 1
	hU = Fn9524(m, cm, bk, cl, cn)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		goto cB
	}
	dS = hU
	goto cz
cA:
	dT = dS
	goto s
Z:
	dV = 2
	dW = 0
	m.StepsLeft = b - 1
	h8 = Fn5465(m, z, dV, dW, dW, aA)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		d = y
		e = S
		f = z
		g = O
		h = aA
		i = I
		j = p
		k = P
		l = u
		n = dV
		goto a
	}
	bm = h8
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	A = bm
	ec = aA
	goto am
ad:
	dY = 1
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(aB+dY))))
	if ic == 46 {
		goto cC
	}
	dZ = dY
cD:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ+aB))))
	d1 = base.B2i32(d0 != 47)
	if d0 != 47 {
		J = y
		bD = aB
		cI = z
		W = O
		aH = d1
		ab = I
		aj = P
		goto n
	}
	d2 = d1
	goto ae
cC:
	dZ = 2
	goto cD
ag:
	ie = *(*int32)(unsafe.Add(a, uint32(z+12)))
	bo = ie + 3
	goto ah
ai:
	bp = 0
	ih = m.G1
	if ih == 2 {
		goto cE
	}
	br = bp
	co = bo
	d4 = bp
	d5 = bp
cF:
	iq = m.G1
	if iq == 2 {
		goto cG
	}
	d6 = bp
cH:
	ix = m.G1
	if ix == 0 {
		goto cI
	}
	cp = d4
	cq = d5
cJ:
	iA = m.G1
	d7 = 0
	if base.B2i32(iA == d7)|base.B2i32(d6 == d7) != 0 {
		goto cK
	}
	d8 = br
cL:
	iD = m.G1
	if iD == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iN = m.G1
	if iN == 1 {
		d = y
		e = bn
		f = z
		g = O
		h = bo
		i = I
		j = p
		k = P
		l = u
		n = 3
		goto a
	}
	bt = d9
	goto aj
cE:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 16
	il = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(bq)))
	in = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	io = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	br = im
	co = in
	d4 = ip
	d5 = io
	goto cF
cN:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = 0
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = br
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = cp
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 16
	d9 = 0
	goto t
cG:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	d6 = iw
	goto cH
cI:
	iy = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	iz = Fn4660(m)
	a = m.M
	b = m.StepsLeft
	cp = iy
	cq = iz
	goto cJ
cK:
	m.StepsLeft = b - 1
	iB = Fn9524(m, cp, br, co, cq)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		goto cN
	}
	d8 = iB
	goto cL
cM:
	d9 = d8
	goto t
ak:
	ea = 0
	m.StepsLeft = b - 1
	iP = Fn5465(m, z, 2, ea, ea, bt)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		d = y
		e = bn
		f = z
		g = O
		h = bt
		i = I
		j = p
		k = P
		l = u
		n = 4
		goto a
	}
	eb = iP
	goto al
an:
	ed = *(*int32)(unsafe.Add(a, uint32(y)))
	if ed != 0 {
		iS = *(*int32)(unsafe.Add(a, uint32(A+12)))
		ee = ed
		ef = 1
		T = A + 16
		eg = y + 4
		Z = iS
		goto ao
	}
	ag = 0
	goto b
aq:
	eh = 0
	iU = m.G1
	if iU == 2 {
		goto cO
	}
	ct = A
	aC = bu
	cu = eh
cP:
	i2 = m.G1
	if i2 == 2 {
		goto cQ
	}
	cv = eh
cR:
	i9 = m.G1
	if i9 == 0 {
		goto cS
	}
	bv = ct
cT:
	jb = m.G1
	ei = 0
	if base.B2i32(jb == ei)|base.B2i32(cv == ei) != 0 {
		goto cU
	}
cV:
	jd = m.G1
	if jd == 0 {
		goto cW
	}
	bw = bv
cX:
	je = m.G1
	if je == 0 {
		goto cY
	}
	cw = cu
cZ:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(cv == 1) != 0 {
		goto c0
	}
	el = bw
c1:
	jj = m.G1
	if jj == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jt = m.G1
	if jt == 1 {
		d = cr
		e = A
		f = bu
		g = U
		h = T
		i = V
		j = p
		k = Z
		l = u
		n = 5
		goto a
	}
	eq = ep
	goto ar
cO:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 12
	iY = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(cs)))
	i0 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	ct = iZ
	aC = i0
	cu = i1
	goto cP
v:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = eo
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	jp = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = em
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = en
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 12
	ep = 0
	goto u
cQ:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 4
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	cv = i8
	goto cR
cS:
	if aC != 0 {
		bw = ct
		goto cX
	}
	ja = *(*int32)(unsafe.Add(a, _consts[46]))
	bv = ja
	goto cT
cU:
	ej = 0
	m.StepsLeft = b - 1
	Fn5083(m, bv, 25235409, ej)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		em = bv
		en = cu
		eo = ej
		goto v
	}
	goto cV
cW:
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	m.StepsLeft = b - 1
	jf = Fn12728(m, aC)
	a = m.M
	b = m.StepsLeft
	cw = jf
	goto cZ
c0:
	m.StepsLeft = b - 1
	jh = Fn9569(m, bw, aC, cw)
	a = m.M
	b = m.StepsLeft
	ek = 1
	ji = m.G1
	if ji == ek {
		em = bw
		en = cw
		eo = ek
		goto v
	}
	el = jh
	goto c1
c2:
	ep = el
	goto u
as:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	jv = base.B2i32(er&32 == 0)
	if er&32 == 0 {
		goto c3
	}
	jw = *(*int32)(unsafe.Add(a, uint32(T)))
	es = jw
c4:
	cy = jv
	ah = es
	goto at
c3:
	es = T
	goto c4
au:
	m.StepsLeft = b - 1
	jy = Fn5483(m, ah)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		d = cy
		e = A
		f = ah
		g = U
		h = T
		i = V
		j = p
		k = Z
		l = u
		n = 6
		goto a
	}
	cz = jy
	goto av
aw:
	bx = cz
	goto ax
ay:
	if bx != 0 {
		bC = bx
		goto aD
	}
	jC = *(*int32)(unsafe.Add(a, uint32(H)))
	by = jC
	goto az
aA:
	et = 0
	jE = m.G1
	if jE == 2 {
		goto c5
	}
	B = A
	aa = by
	cB = et
c6:
	jM = m.G1
	if jM == 2 {
		goto c7
	}
	ai = et
c8:
	jT = m.G1
	eu = 0
	if base.B2i32(jT == eu)|base.B2i32(ai == eu) != 0 {
		goto c9
	}
	cC = cB
da:
	jW = m.G1
	if jW|cC&-3 == 0 {
		goto db
	}
	bz = cC
dc:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(ai == 1) != 0 {
		goto dd
	}
	ew = bz
de:
	j1 = m.G1
	if j1 == 0 {
		goto df
	}
	bA = ew
dg:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(ai == 2) != 0 {
		goto dh
	}
	ex = bA
di:
	j6 = m.G1
	if j6 == 0 {
		goto dj
	}
	aD = aa
	bB = ex
dk:
	j7 = m.G1
	if j7 == 0 {
		goto dl
	}
dm:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(ai == 3) != 0 {
		goto dn
	}
k:
	ka = m.G1
	if ka != 0 {
		goto do
	}
	cE = base.B2i32(B == 0)
dp:
	kb = m.G1
	if kb == 0 {
		goto dq
	}
dr:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(ai == 4) != 0 {
		goto ds
	}
h:
	kf = m.G1
	if kf == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kp = m.G1
	if kp == 1 {
		d = by
		e = A
		f = ah
		g = U
		h = T
		i = V
		j = p
		k = Z
		l = u
		n = 7
		goto a
	}
	cG = ey
	goto aB
c5:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 12
	jI = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(jI)))
	jJ = *(*int32)(unsafe.Add(a, uint32(cA)))
	jK = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	jL = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	B = jJ
	aa = jL
	cB = jK
	goto c6
c:
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = aG
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 4
	kl = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = B
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = aF
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 12
	ey = 0
	goto w
c7:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 4
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	ai = jS
	goto c8
c9:
	m.StepsLeft = b - 1
	jU = Fn4608(m, aa)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		aE = aa
		aF = cB
		aG = 0
		goto c
	}
	cC = jU
	goto da
db:
	m.StepsLeft = b - 1
	jX = Fn4664(m)
	a = m.M
	b = m.StepsLeft
	bz = jX
	goto dc
dd:
	m.StepsLeft = b - 1
	jZ = Fn4640(m, B, bz)
	a = m.M
	b = m.StepsLeft
	ev = 1
	j0 = m.G1
	if j0 == ev {
		aE = aa
		aF = bz
		aG = ev
		goto c
	}
	ew = jZ
	goto de
df:
	j2 = *(*int32)(unsafe.Add(a, uint32(B+12)))
	bA = j2
	goto dg
dh:
	m.StepsLeft = b - 1
	j4 = Fn9527(m, B, bA)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		aE = aa
		aF = bA
		aG = 2
		goto c
	}
	ex = j4
	goto di
dj:
	m.StepsLeft = b - 1
	cD = Fn7626(m, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B+4))) = cD
	aD = cD
	bB = base.B2i32(cD == 0)
	goto dk
dl:
	if bB != 0 {
		goto k
	}
	if aD&3 != 0 {
		goto k
	}
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn5653(m, B, aD)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		aE = aD
		aF = bB
		aG = 3
		goto c
	}
	goto k
do:
	cE = aD
	goto dp
dq:
	if cE != 0 {
		goto h
	}
	if B&3 != 0 {
		goto h
	}
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if kc&8 != 0 {
		goto h
	}
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn10611(m, B)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		aE = cE
		aF = bB
		aG = 4
		goto c
	}
	goto h
dt:
	ey = B
	goto w
aC:
	*(*int32)(unsafe.Add(a, uint32(H))) = cG
	ag = U
	goto b
aE:
	m.StepsLeft = b - 1
	Fn9565(m, A, Z)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		d = bC
		e = A
		f = ah
		g = U
		h = T
		i = V
		j = p
		k = Z
		l = u
		n = 8
		goto a
	}
	goto aF
aG:
	ez = U + 1
	cH = *(*int32)(unsafe.Add(a, uint32(V)))
	eA = V + 4
	if cH != 0 {
		cr = bC
		bu = cH
		U = ez
		V = eA
		goto ap
	}
	eB = cH
	eC = ez
	eD = eA
	goto aH
aI:
	ag = 0
	goto b
aJ:
	bE = cI
	goto aK
aL:
	cJ = 0
	kx = m.G1
	if kx == 2 {
		goto du
	}
	bF = bE
	cL = cJ
	cM = cJ
dv:
	kF = m.G1
	if kF == 2 {
		goto dw
	}
	cN = cJ
dx:
	kM = m.G1
	eE = 0
	if base.B2i32(kM == eE)|base.B2i32(cN == eE) != 0 {
		goto dy
	}
	bG = cL
dz:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(cN == 1) != 0 {
		goto dA
	}
	eG = cM
dB:
	kS = m.G1
	if kS == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	k3 = m.G1
	if k3 == 1 {
		d = J
		e = bD
		f = bE
		g = W
		h = aH
		i = ab
		j = p
		k = aj
		l = u
		n = 9
		goto a
	}
	Q = eJ
	goto aM
du:
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA - 12
	kB = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(kB)))
	kC = *(*int32)(unsafe.Add(a, uint32(cK)))
	kD = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	kE = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	bF = kC
	cL = kE
	cM = kD
	goto dv
y:
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = eI
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 4
	kZ = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = bF
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = eH
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = cM
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 12
	eJ = 0
	goto x
dw:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 4
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	cN = kL
	goto dx
dy:
	m.StepsLeft = b - 1
	kN = Fn4349(m)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		eH = cL
		eI = 0
		goto y
	}
	bG = kN
	goto dz
dA:
	m.StepsLeft = b - 1
	kQ = Fn7239(m, bG)
	a = m.M
	b = m.StepsLeft
	eF = 1
	kR = m.G1
	if kR == eF {
		eH = bG
		eI = eF
		goto y
	}
	eG = kQ
	goto dB
dC:
	if bF != 0 {
		goto dD
	}
dE:
	eJ = eG
	goto x
dD:
	kT = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = kT
	goto dE
aN:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Q
	if Q != 0 {
		k5 = *(*int32)(unsafe.Add(a, uint32(H)))
		bH = k5
		goto aO
	}
	ag = 0
	goto b
aP:
	eK = 0
	k7 = m.G1
	if k7 == 2 {
		goto dF
	}
	aI = bH
	eM = eK
dG:
	le = m.G1
	if le == 2 {
		goto dH
	}
	eN = eK
dI:
	ll = m.G1
	if ll == 0 {
		goto dJ
	}
	cP = eM
dK:
	ln = m.G1
	eO = 0
	if base.B2i32(ln == eO)|base.B2i32(eN == eO) != 0 {
		goto dL
	}
	eP = aI
dM:
	lq = m.G1
	if lq == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lA = m.G1
	if lA == 1 {
		d = J
		e = Q
		f = bH
		g = W
		h = aH
		i = ab
		j = p
		k = aj
		l = u
		n = 10
		goto a
	}
	o = eR
	goto aQ
dF:
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la - 8
	lb = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(lb)))
	lc = *(*int32)(unsafe.Add(a, uint32(eL)))
	ld = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	aI = lc
	eM = ld
	goto dG
dO:
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = 0
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 4
	lw = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = aI
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = cP
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + 8
	eR = 0
	goto z
dH:
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh - 4
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	eN = lk
	goto dI
dJ:
	m.StepsLeft = b - 1
	lm = Fn7626(m, aI)
	a = m.M
	b = m.StepsLeft
	cP = lm
	goto dK
dL:
	m.StepsLeft = b - 1
	lo = Fn9561(m, cP, aI)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		goto dO
	}
	eP = lo
	goto dM
dN:
	eR = eP
	goto z
aR:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 0
	eS = o + 12
	lC = *(*int32)(unsafe.Add(a, uint32(eS)))
	cQ = eS
	r = lC
	goto aS
aT:
	m.StepsLeft = b - 1
	lE = Fn5486(m, o)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		d = J
		e = Q
		f = cQ
		g = W
		h = o
		i = ab
		j = p
		k = aj
		l = r
		n = 11
		goto a
	}
	t = lE
	goto aU
aV:
	lH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aJ = r + lH + 2
	goto aW
aX:
	eT = 0
	lJ = m.G1
	if lJ == 2 {
		goto dP
	}
	bI = aJ
	eV = eT
dQ:
	lQ = m.G1
	if lQ == 2 {
		goto dR
	}
	eW = eT
dS:
	lX = m.G1
	if lX == 0 {
		goto dT
	}
	cR = eV
dU:
	lZ = m.G1
	eX = 0
	if base.B2i32(lZ == eX)|base.B2i32(eW == eX) != 0 {
		goto dV
	}
	eY = bI
dW:
	l4 = m.G1
	if l4 == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	me = m.G1
	if me == 1 {
		d = J
		e = Q
		f = aJ
		g = W
		h = o
		i = ab
		j = p
		k = t
		l = r
		n = 12
		goto a
	}
	ak = e0
	goto aY
dP:
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM - 8
	lN = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(lN)))
	lO = *(*int32)(unsafe.Add(a, uint32(eU)))
	lP = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	bI = lO
	eV = lP
	goto dQ
dY:
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = cS
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 4
	ma = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bI
	*(*int32)(unsafe.Add(a, uint32(eZ)+4)) = cR
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 8
	e0 = 0
	goto A
dR:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 4
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	eW = lW
	goto dS
dT:
	m.StepsLeft = b - 1
	lY = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	cR = lY
	goto dU
dV:
	cS = 0
	m.StepsLeft = b - 1
	l2 = Fn9524(m, cS, cS, bI, cR)
	a = m.M
	b = m.StepsLeft
	l3 = m.G1
	if l3 == 1 {
		goto dY
	}
	eY = l2
	goto dW
dX:
	e0 = eY
	goto A
aZ:
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	goto a0
a1:
	m.StepsLeft = b - 1
	mh = Fn4640(m, ak, 2)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		d = J
		e = Q
		f = aJ
		g = W
		h = o
		i = ak
		j = p
		k = t
		l = r
		n = 13
		goto a
	}
	e1 = mh
	goto a2
a3:
	e2 = *(*int32)(unsafe.Add(a, uint32(J)))
	cT = e2
	bJ = base.B2i32(e2 == 0)
	goto a4
a5:
	if bJ != 0 {
		gd = J
		ge = Q
		gf = cT
		gg = bJ
		dx = ak
		gh = p
		goto bS
	}
	e3 = 0
	goto a6
a8:
	e4 = 0
	mm = m.G1
	if mm == 2 {
		goto dZ
	}
	cZ = o
	aK = bK
	c0 = e4
d0:
	mu = m.G1
	if mu == 2 {
		goto d1
	}
	c1 = e4
d2:
	mB = m.G1
	if mB == 0 {
		goto d3
	}
	bL = cZ
d4:
	mD = m.G1
	e5 = 0
	if base.B2i32(mD == e5)|base.B2i32(c1 == e5) != 0 {
		goto d5
	}
d6:
	mF = m.G1
	if mF == 0 {
		goto d7
	}
	bM = bL
d8:
	mG = m.G1
	if mG == 0 {
		goto d9
	}
	c2 = c0
ea:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(c1 == 1) != 0 {
		goto eb
	}
	e8 = bM
ec:
	mL = m.G1
	if mL == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	mV = m.G1
	if mV == 1 {
		d = cU
		e = cV
		f = bK
		g = cW
		h = o
		i = cX
		j = v
		k = t
		l = r
		n = 14
		goto a
	}
	fd = fc
	goto a9
dZ:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 12
	mq = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(mq)))
	mr = *(*int32)(unsafe.Add(a, uint32(cY)))
	ms = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	mt = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	cZ = mr
	aK = ms
	c0 = mt
	goto d0
C:
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = fb
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ + 4
	mR = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = e9
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = fa
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU + 12
	fc = 0
	goto B
d1:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 4
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	c1 = mA
	goto d2
d3:
	if aK != 0 {
		bM = cZ
		goto d8
	}
	mC = *(*int32)(unsafe.Add(a, _consts[46]))
	bL = mC
	goto d4
d5:
	e6 = 0
	m.StepsLeft = b - 1
	Fn5083(m, bL, 25235409, e6)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == 1 {
		e9 = bL
		fa = c0
		fb = e6
		goto C
	}
	goto d6
d7:
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	m.StepsLeft = b - 1
	mH = Fn12728(m, aK)
	a = m.M
	b = m.StepsLeft
	c2 = mH
	goto ea
eb:
	m.StepsLeft = b - 1
	mJ = Fn9569(m, bM, aK, c2)
	a = m.M
	b = m.StepsLeft
	e7 = 1
	mK = m.G1
	if mK == e7 {
		e9 = bM
		fa = c2
		fb = e7
		goto C
	}
	e8 = mJ
	goto ec
ed:
	fc = e8
	goto B
ba:
	fe = 0
	ff = fe
	fg = fe
	goto bb
bd:
	c4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if c4&8192 == 0 {
		goto ee
	}
	m0 = base.B2i32(uint32(int32(uint32(c4)>>15)&127) <= uint32(s))
	if uint32(int32(uint32(c4)>>15)&127) <= uint32(s) {
		au = C
		a8 = X
		a9 = m0
		goto p
	}
	fj = X + 12
ef:
	fk = *(*int32)(unsafe.Add(a, uint32(fj+w)))
	R = fk
	c5 = base.B2i32(fk == 0)
	goto be
ee:
	fi = *(*int32)(unsafe.Add(a, uint32(X+12)))
	mY = base.B2i32(fi <= s)
	if fi <= s {
		au = C
		a8 = X
		a9 = mY
		goto p
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(X+20)))
	fj = mZ
	goto ef
bf:
	if c5 != 0 {
		goto D
	}
	if R&3 != 0 {
		goto D
	}
	fl = *(*int32)(unsafe.Add(a, uint32(R)))
	m2 = base.B2i32(fl&31 == 5)
	if fl&31 == 5 {
		bQ = R
		df = m2
		goto bt
	}
D:
	m3 = *(*int32)(unsafe.Add(a, _consts[58]))
	aL = m3
	goto bg
bh:
	fm = m4
	goto bi
bj:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(c == 15) != 0 {
		goto eg
	}
	c6 = aL
eh:
	m8 = m.G1
	if m8 == 0 {
		goto ei
	}
ej:
	aM = c6
	goto bk
eg:
	m.StepsLeft = b - 1
	m6 = Fn9997(m, 25246681, 7)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		d = C
		e = R
		f = s
		g = aL
		h = o
		i = w
		j = v
		k = t
		l = r
		n = 15
		goto a
	}
	c6 = m6
	goto eh
ei:
	*(*int32)(unsafe.Add(a, _consts[58])) = c6
	goto ej
bl:
	c7 = 0
	na = m.G1
	if na == 2 {
		goto ek
	}
	bN = R
	c8 = aM
	c9 = c7
	da = c7
	db = R
el:
	nk = m.G1
	nl = m.G1
	if nl == 2 {
		goto em
	}
	fn = c7
en:
	if base.B2i32(nk == 0)|base.B2i32(fn == 0) != 0 {
		goto eo
	}
	fp = bN
ep:
	nu = m.G1
	if nu == 0 {
		goto eq
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	nE = m.G1
	if nE == 1 {
		d = C
		e = R
		f = s
		g = aM
		h = o
		i = w
		j = v
		k = t
		l = r
		n = 16
		goto a
	}
	dc = fq
	goto bm
ek:
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd - 20
	ne = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(ne)))
	nf = *(*int32)(unsafe.Add(a, uint32(aN)))
	ng = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	nh = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ni = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	nj = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	bN = nf
	c8 = ng
	c9 = nh
	da = ni
	db = nj
	goto el
er:
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = fo
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + 4
	nA = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bN
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = da
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = db
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD + 20
	fq = 0
	goto E
em:
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no - 4
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	fn = nr
	goto en
eo:
	fo = 0
	m.StepsLeft = b - 1
	ns = Fn10900(m, bN, c8, c9, da, db, fo)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == 1 {
		goto er
	}
	fp = ns
	goto ep
eq:
	fq = fp
	goto E
bn:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = dc
	bO = q + 12
	goto bo
bp:
	dd = 0
	nH = m.G1
	if nH == 2 {
		goto es
	}
	bP = bO
	fs = dd
et:
	nO = m.G1
	if nO == 2 {
		goto eu
	}
	ft = dd
ev:
	nV = m.G1
	if nV == 0 {
		goto ew
	}
	ac = fs
	fv = dd
ex:
	nW = m.G1
	if nW == 0 {
		goto ey
	}
ez:
	nY = m.G1
	fw = 0
	if base.B2i32(nY == fw)|base.B2i32(ft == fw) != 0 {
		goto eA
	}
	de = ac
eB:
	n1 = m.G1
	if n1 == 0 {
		goto eC
	}
eD:
	fx = de
eE:
	n2 = m.G1
	if n2 == 0 {
		goto eF
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	oc = m.G1
	if oc == 1 {
		d = C
		e = bO
		f = s
		g = aM
		h = o
		i = w
		j = v
		k = t
		l = r
		n = 17
		goto a
	}
	fA = fz
	goto bq
es:
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK - 8
	nL = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(nL)))
	nM = *(*int32)(unsafe.Add(a, uint32(fr)))
	nN = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	bP = nM
	fs = nN
	goto et
eG:
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = 0
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 + 4
	n8 = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = bP
	*(*int32)(unsafe.Add(a, uint32(fy)+4)) = ac
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob + 8
	fz = 0
	goto F
eu:
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR - 4
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	ft = nU
	goto ev
ew:
	fu = *(*int32)(unsafe.Add(a, uint32(bP)))
	ac = fu
	fv = base.B2i32(fu == 0)
	goto ex
ey:
	if fv != 0 {
		goto G
	}
	if ac&3 != 0 {
		goto G
	}
	nX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if nX&31 == 5 {
		fx = ac
		goto eE
	}
G:
	goto ez
eA:
	m.StepsLeft = b - 1
	nZ = Fn7669(m, ac, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		goto eG
	}
	de = nZ
	goto eB
eC:
	*(*int32)(unsafe.Add(a, uint32(bP))) = de
	goto eD
eF:
	fz = fx
	goto F
br:
	oe = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fB = oe
	goto bs
bu:
	bR = 0
	og = m.G1
	if og == 2 {
		goto eH
	}
	x = bQ
	fC = bR
	fD = bR
	aP = bR
eI:
	op = m.G1
	if op == 2 {
		goto eJ
	}
	al = bR
eK:
	ow = m.G1
	if ow == 0 {
		goto eL
	}
	bT = fC
	dg = fD
eM:
	oy = m.G1
	if bT != 0 {
		goto eN
	}
	fG = 1
eO:
	dh = 0
	oz = m.G1
	if base.B2i32(oz == dh)|base.B2i32(al == dh) != 0 {
		goto eP
	}
	fH = dh
eQ:
	if fH != 0 {
		goto eR
	}
	K = dg
eS:
	oC = m.G1
	if oC != 0 {
		goto eT
	}
	bU = base.B2i32(K&-3 == 0)
eU:
	oD = m.G1
	if oD == 0 {
		goto eV
	}
	aQ = bU
	di = aP
eW:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(al == 1) != 0 {
		goto eX
	}
	aR = di
eY:
	oH = m.G1
	if oH == 0 {
		goto eZ
	}
	bW = aQ
	bX = K
e0:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(al == 2) != 0 {
		goto e1
	}
	fL = x
e2:
	ad = fL
	am = bW
	an = bX
	ao = aR
i:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(al == 3) != 0 {
		goto e3
	}
	bY = ad
e4:
	oQ = m.G1
	if base.B2i32(oQ == 0)|base.B2i32(al == 4) != 0 {
		goto e5
	}
	fM = bY
e6:
	oT = m.G1
	if oT == 0 {
		goto e7
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	o3 = m.G1
	if o3 == 1 {
		d = C
		e = bQ
		f = s
		g = df
		h = o
		i = w
		j = v
		k = t
		l = r
		n = 18
		goto a
	}
	ap = fN
	goto bv
eH:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 16
	ok = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(ok)))
	ol = *(*int32)(unsafe.Add(a, uint32(bS)))
	om = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	on = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	oo = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	x = ol
	fC = oo
	fD = on
	aP = om
	goto eI
d:
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = aW
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 4
	oZ = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aS
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = aV
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 + 16
	fN = 0
	goto H
eJ:
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os - 4
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	al = ov
	goto eK
eL:
	ox = *(*int32)(unsafe.Add(a, uint32(x)))
	fE = 127
	fF = int32(uint32(ox)>>22) & fE
	bT = base.B2i32(fF != fE)
	dg = fF
	goto eM
eN:
	fG = oy
	goto eO
eP:
	fH = fG
	goto eQ
eR:
	m.StepsLeft = b - 1
	oA = Fn4608(m, x)
	a = m.M
	b = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		aS = x
		aT = bT
		aU = dg
		aV = aP
		aW = 0
		goto d
	}
	K = oA
	goto eS
eT:
	bU = bT
	goto eU
eV:
	if bU != 0 {
		ad = x
		am = bU
		an = K
		ao = aP
		goto i
	}
	m.StepsLeft = b - 1
	bV = Fn4664(m)
	a = m.M
	b = m.StepsLeft
	if bV == K {
		ad = x
		am = bV
		an = K
		ao = aP
		goto i
	}
	m.StepsLeft = b - 1
	fI = Fn4670(m)
	a = m.M
	b = m.StepsLeft
	fJ = base.B2i32(fI == 0)
	if fI == 0 {
		ad = x
		am = bV
		an = K
		ao = fJ
		goto i
	}
	aQ = bV
	di = fJ
	goto eW
eX:
	m.StepsLeft = b - 1
	oF = Fn9545(m, x)
	a = m.M
	b = m.StepsLeft
	fK = 1
	oG = m.G1
	if oG == fK {
		aS = x
		aT = aQ
		aU = K
		aV = di
		aW = fK
		goto d
	}
	aR = oF
	goto eY
eZ:
	if aR != 0 {
		ad = x
		am = aQ
		an = K
		ao = aR
		goto i
	}
	m.StepsLeft = b - 1
	oI = Fn4615(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	oJ = Fn4615(m, aQ)
	a = m.M
	b = m.StepsLeft
	bW = oJ
	bX = oI
	goto e0
e1:
	m.StepsLeft = b - 1
	oL = Fn9570(m, x, bX, bW)
	a = m.M
	b = m.StepsLeft
	oM = m.G1
	if oM == 1 {
		aS = x
		aT = bW
		aU = bX
		aV = aR
		aW = 2
		goto d
	}
	fL = oL
	goto e2
e3:
	m.StepsLeft = b - 1
	oO = Fn5445(m, ad)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		aS = ad
		aT = am
		aU = an
		aV = ao
		aW = 3
		goto d
	}
	bY = oO
	goto e4
e5:
	m.StepsLeft = b - 1
	oR = Fn9578(m, bY)
	a = m.M
	b = m.StepsLeft
	oS = m.G1
	if oS == 1 {
		aS = bY
		aT = am
		aU = an
		aV = ao
		aW = 4
		goto d
	}
	fM = oR
	goto e6
e7:
	fN = fM
	goto H
bw:
	o5 = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	b0 = base.B2i32(o5 == 0)
	goto bx
by:
	if b0 != 0 {
		b9 = C
		du = b0
		ca = ap
		goto o
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(q)))
	L = o7
	goto bz
bA:
	fO = 0
	o9 = m.G1
	if o9 == 2 {
		goto e8
	}
	aY = o
	N = ap
	ae = L
	dj = t
	fP = fO
e9:
	pj = m.G1
	if pj == 2 {
		goto fa
	}
	aq = fO
fb:
	pq = m.G1
	if pq == 0 {
		goto fc
	}
	b1 = fP
fd:
	pt = m.G1
	if pt|dj == 0 {
		goto fe
	}
	dk = dj
ff:
	pu = m.G1
	fU = 0
	if base.B2i32(pu == fU)|base.B2i32(aq == fU) != 0 {
		goto fg
	}
	fV = aY
fh:
	px = m.G1
	if px == 0 {
		goto l
	}
	ar = fV
	fW = dk
fi:
	py = m.G1
	if py == 0 {
		goto fj
	}
	as = fW
fk:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(aq == 1) != 0 {
		goto fl
	}
fm:
	pC = m.G1
	if base.B2i32(pC == 0)|base.B2i32(aq == 2) != 0 {
		goto fn
	}
	b2 = N
fo:
	pF = m.G1
	pG = m.G1
	if pG != 0 {
		goto fp
	}
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(as+b1-1))))
	fY = base.B2i32(pH == 47)
fq:
	if fY != 0 {
		goto fr
	}
	fZ = 1
fs:
	if fZ != 0 {
		goto ft
	}
fu:
	pL = m.G1
	if base.B2i32(pL == 0)|base.B2i32(aq == 4) != 0 {
		goto fv
	}
l:
	pX = m.G1
	if pX == 1 {
		d = C
		e = L
		f = s
		g = ap
		h = o
		i = w
		j = v
		k = t
		l = r
		n = 19
		goto a
	}
	goto bB
e8:
	pa = m.G2
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = pc - 20
	pd = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(pd)))
	pe = *(*int32)(unsafe.Add(a, uint32(aX)))
	pf = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	pg = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ph = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	pi = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	aY = pe
	N = pi
	ae = pf
	dj = pg
	fP = ph
	goto e9
e:
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = a2
	pQ = m.G2
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pS + 4
	pT = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = aZ
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = b1
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW + 20
	goto l
fa:
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm - 4
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	aq = pp
	goto fb
fc:
	fQ = N + 16
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if pr&32 != 0 {
		goto fw
	}
	fR = fQ
fx:
	b1 = fR
	goto fd
fw:
	ps = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = ps
	goto fx
fe:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	fT = base.B2i32(fS != 126)
	if fS != 126 {
		ar = aY
		fW = fT
		goto fi
	}
	dk = fT
	goto ff
fg:
	dl = 0
	m.StepsLeft = b - 1
	pv = Fn5465(m, aY, N, dl, dl, ae)
	a = m.M
	b = m.StepsLeft
	pw = m.G1
	if pw == 1 {
		aZ = aY
		a0 = N
		a1 = dk
		a2 = dl
		goto e
	}
	fV = pv
	goto fh
fj:
	pz = *(*int32)(unsafe.Add(a, uint32(N+12)))
	as = pz
	goto fk
fl:
	m.StepsLeft = b - 1
	Fn9565(m, ae, 0)
	a = m.M
	b = m.StepsLeft
	fX = 1
	pB = m.G1
	if pB == fX {
		aZ = ar
		a0 = N
		a1 = as
		a2 = fX
		goto e
	}
	goto fm
fn:
	m.StepsLeft = b - 1
	pD = Fn9660(m, ae, N)
	a = m.M
	b = m.StepsLeft
	pE = m.G1
	if pE == 1 {
		aZ = ar
		a0 = N
		a1 = as
		a2 = 2
		goto e
	}
	b2 = pD
	goto fo
fp:
	fY = b2
	goto fq
fr:
	fZ = pF
	goto fs
ft:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(aq == 3) != 0 {
		goto fy
	}
fz:
	goto fu
fy:
	f0 = 1
	m.StepsLeft = b - 1
	pJ = Fn9569(m, ae, 25343769, f0)
	a = m.M
	b = m.StepsLeft
	pK = m.G1
	if pK == f0 {
		aZ = ar
		a0 = b2
		a1 = as
		a2 = 3
		goto e
	}
	goto fz
fv:
	m.StepsLeft = b - 1
	pM = Fn9660(m, ae, ar)
	a = m.M
	b = m.StepsLeft
	pN = m.G1
	if pN == 1 {
		aZ = ar
		a0 = b2
		a1 = as
		a2 = 4
		goto e
	}
	goto l
bC:
	f1 = L + 16
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if pZ&32 != 0 {
		goto fA
	}
	f2 = f1
fB:
	b3 = f2
	goto bD
fA:
	p0 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = p0
	goto fB
bE:
	m.StepsLeft = b - 1
	p2 = Fn5483(m, b3)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == 1 {
		d = C
		e = L
		f = s
		g = b3
		h = o
		i = w
		j = v
		k = t
		l = r
		n = 20
		goto a
	}
	b4 = p2
	goto bF
bG:
	f3 = base.B2i32(b4 == 0)
	if b4 == 0 {
		b9 = C
		du = L
		ca = f3
		goto o
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(H)))
	b5 = p5
	dm = f3
	goto bH
bI:
	f4 = 0
	p7 = m.G1
	if p7 == 2 {
		goto fC
	}
	D = L
	af = b5
	do = f4
fD:
	qf = m.G1
	if qf == 2 {
		goto fE
	}
	at = f4
fF:
	qm = m.G1
	f5 = 0
	if base.B2i32(qm == f5)|base.B2i32(at == f5) != 0 {
		goto fG
	}
	dp = do
fH:
	qp = m.G1
	if qp|dp&-3 == 0 {
		goto fI
	}
	b6 = dp
fJ:
	qr = m.G1
	if base.B2i32(qr == 0)|base.B2i32(at == 1) != 0 {
		goto fK
	}
	f7 = b6
fL:
	qu = m.G1
	if qu == 0 {
		goto fM
	}
	b7 = f7
fN:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(at == 2) != 0 {
		goto fO
	}
	f8 = b7
fP:
	qz = m.G1
	if qz == 0 {
		goto fQ
	}
	a4 = af
	b8 = f8
fR:
	qA = m.G1
	if qA == 0 {
		goto fS
	}
fT:
	qB = m.G1
	if base.B2i32(qB == 0)|base.B2i32(at == 3) != 0 {
		goto fU
	}
m:
	qD = m.G1
	if qD != 0 {
		goto fV
	}
	dr = base.B2i32(D == 0)
fW:
	qE = m.G1
	if qE == 0 {
		goto fX
	}
fY:
	qG = m.G1
	if base.B2i32(qG == 0)|base.B2i32(at == 4) != 0 {
		goto fZ
	}
j:
	qI = m.G1
	if qI == 0 {
		goto f0
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	qS = m.G1
	if qS == 1 {
		d = b5
		e = L
		f = s
		g = dm
		h = o
		i = w
		j = v
		k = t
		l = r
		n = 21
		goto a
	}
	dt = f9
	goto bJ
fC:
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa - 12
	qb = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(qb)))
	qc = *(*int32)(unsafe.Add(a, uint32(dn)))
	qd = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	qe = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	D = qc
	af = qe
	do = qd
	goto fD
f:
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = a7
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN + 4
	qO = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = D
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(ds)+8)) = a6
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 12
	f9 = 0
	goto I
fE:
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi - 4
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	at = ql
	goto fF
fG:
	m.StepsLeft = b - 1
	qn = Fn4608(m, af)
	a = m.M
	b = m.StepsLeft
	qo = m.G1
	if qo == 1 {
		a5 = af
		a6 = do
		a7 = 0
		goto f
	}
	dp = qn
	goto fH
fI:
	m.StepsLeft = b - 1
	qq = Fn4664(m)
	a = m.M
	b = m.StepsLeft
	b6 = qq
	goto fJ
fK:
	m.StepsLeft = b - 1
	qs = Fn4640(m, D, b6)
	a = m.M
	b = m.StepsLeft
	f6 = 1
	qt = m.G1
	if qt == f6 {
		a5 = af
		a6 = b6
		a7 = f6
		goto f
	}
	f7 = qs
	goto fL
fM:
	qv = *(*int32)(unsafe.Add(a, uint32(D+12)))
	b7 = qv
	goto fN
fO:
	m.StepsLeft = b - 1
	qx = Fn9527(m, D, b7)
	a = m.M
	b = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		a5 = af
		a6 = b7
		a7 = 2
		goto f
	}
	f8 = qx
	goto fP
fQ:
	m.StepsLeft = b - 1
	dq = Fn7626(m, af)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D+4))) = dq
	a4 = dq
	b8 = base.B2i32(dq == 0)
	goto fR
fS:
	if b8 != 0 {
		goto m
	}
	if a4&3 != 0 {
		goto m
	}
	goto fT
fU:
	m.StepsLeft = b - 1
	Fn5653(m, D, a4)
	a = m.M
	b = m.StepsLeft
	qC = m.G1
	if qC == 1 {
		a5 = a4
		a6 = b8
		a7 = 3
		goto f
	}
	goto m
fV:
	dr = a4
	goto fW
fX:
	if dr != 0 {
		goto j
	}
	if D&3 != 0 {
		goto j
	}
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if qF&8 != 0 {
		goto j
	}
	goto fY
fZ:
	m.StepsLeft = b - 1
	Fn10611(m, D)
	a = m.M
	b = m.StepsLeft
	qH = m.G1
	if qH == 1 {
		a5 = dr
		a6 = b8
		a7 = 4
		goto f
	}
	goto j
f0:
	f9 = D
	goto I
bK:
	*(*int32)(unsafe.Add(a, uint32(H))) = dt
	ag = v + 1
	goto b
bL:
	qV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	C = b9
	X = qV
	s = s + 1
	fh = ca
	w = w + 4
	goto bc
bM:
	m.StepsLeft = b - 1
	Fn9565(m, o, r)
	a = m.M
	b = m.StepsLeft
	qX = m.G1
	if qX == 1 {
		d = au
		e = a8
		f = s
		g = a9
		h = o
		i = w
		j = v
		k = t
		l = r
		n = 22
		goto a
	}
	goto bN
bO:
	dv = v + 1
	dw = *(*int32)(unsafe.Add(a, uint32(dv<<2+au)))
	if dw != 0 {
		cU = au
		cV = a8
		bK = dw
		cW = a9
		cX = w
		v = dv
		goto a7
	}
	ga = dw
	gb = dv
	goto bP
bQ:
	q0 = *(*int32)(unsafe.Add(a, uint32(q)))
	gc = q0
	goto bR
bT:
	dy = gg
	goto bU
bV:
	m.StepsLeft = b - 1
	q3 = Fn9527(m, dx, 0)
	a = m.M
	b = m.StepsLeft
	q4 = m.G1
	if q4 == 1 {
		d = gd
		e = ge
		f = gf
		g = dy
		h = o
		i = dx
		j = gh
		k = t
		l = r
		n = 23
		goto a
	}
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = q + 4
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = q
	goto bY
bZ:
	m.G0 = q + 16
	m.StepsLeft = b
	return ag
}
func Fn5762(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, a7, a8, a9, ba, bb, p, bc, bd, be, bf, bg, bh, g, at, c int32
	var d, e, au, bi, bj, bk, bl, bm, bn, bo, f, bp, bq, R, br, bs int32
	var bt, G, S, bu, bv, v, bw, av, bx, aw, by, bz, T, bA, U, bB int32
	var bC, w, bD, ax, bE, bF, ay, bG, V, bH, W, bI, bJ, x, bK, az int32
	var bL, bM, bN, X, bO, Y, bP, bQ, y, bR, aA, bS, bT, bU, Z, bV int32
	var aa, bW, bX, z, bY, aB, bZ, b0, b1, ab, b2, ac, b3, b4, A, b5 int32
	var aC, b6, b7, b8, ad, b9, ae, ca, cb, B, cc, aD, cd, aE, ce, cf int32
	var af, cg, ag, ch, ci, C, cj, aF, ck, cl, cm, ah, cn, ai, co, cp int32
	var D, cq, aG, cr, cs, ct, aj, cu, ak, cv, cw, E, cx, aH, cy, aI int32
	var cz, cA, al, cB, am, cC, aJ, cD, n, cE, H, aK, aL, q, I, cF int32
	var cG, J, aM, cH, aN, aO, aP, cI, F, cJ, aQ, r, aR, cK, K, aS int32
	var cL, aT, cM, L, cN, aU, cO, N, aV, cP, aW, cQ, O, cR, aX, cS int32
	var P, cT, aY, cU, aZ, a0, a1, cV, a2, an, s, ao, ap, a3, cW, aq int32
	var cX, ar, as, cY, cZ, c0, a4, c1, a5, t, c2, c3, a6, c4, Q, h int32
	var i, j, k, l, c5, c6, c7, c8, c9, da, u, db, dc, dd int32
	var de int64
	o = 0
	a7 = m.G1
	if a7 == 2 {
		goto d
	}
	g = l0
	at = o
	c = o
	d = o
	e = o
	au = o
e:
	bi = m.G1
	if bi == 2 {
		goto f
	}
	f = o
g:
	bp = m.G1
	if bp == 0 {
		goto h
	}
	G = at
	S = au
i:
	bu = m.G1
	if bu == 0 {
		goto j
	}
	v = G
k:
	bw = m.G1
	if v != 0 {
		goto l
	}
	av = 1
m:
	if av != 0 {
		goto n
	}
	U = v
o:
	bB = m.G1
	if bB == 0 {
		goto p
	}
	w = U
q:
	bD = m.G1
	if w != 0 {
		goto r
	}
	ax = 1
s:
	if ax != 0 {
		goto t
	}
	W = w
u:
	bI = m.G1
	if bI == 0 {
		goto v
	}
	x = W
w:
	bK = m.G1
	if x != 0 {
		goto x
	}
	az = 1
y:
	if az != 0 {
		goto z
	}
	Y = x
A:
	bP = m.G1
	if bP == 0 {
		goto B
	}
	y = Y
C:
	bR = m.G1
	if y != 0 {
		goto D
	}
	aA = 1
E:
	if aA != 0 {
		goto F
	}
	aa = y
G:
	bW = m.G1
	if bW == 0 {
		goto H
	}
	z = aa
I:
	bY = m.G1
	if z != 0 {
		goto J
	}
	aB = 1
K:
	if aB != 0 {
		goto L
	}
	ac = z
M:
	b3 = m.G1
	if b3 == 0 {
		goto N
	}
	A = ac
O:
	b5 = m.G1
	if A != 0 {
		goto P
	}
	aC = 1
Q:
	if aC != 0 {
		goto R
	}
	ae = A
S:
	ca = m.G1
	if ca == 0 {
		goto T
	}
	B = ae
U:
	cc = m.G1
	if B != 0 {
		goto V
	}
	aD = 1
W:
	if aD != 0 {
		goto X
	}
	ag = B
Y:
	ch = m.G1
	if ch == 0 {
		goto Z
	}
	C = ag
aa:
	cj = m.G1
	if C != 0 {
		goto ab
	}
	aF = 1
ac:
	if aF != 0 {
		goto ad
	}
	ai = C
ae:
	co = m.G1
	if co == 0 {
		goto af
	}
	D = ai
ag:
	cq = m.G1
	if D != 0 {
		goto ah
	}
	aG = 1
ai:
	if aG != 0 {
		goto aj
	}
	ak = D
ak:
	cv = m.G1
	if cv == 0 {
		goto al
	}
	E = ak
am:
	cx = m.G1
	if E != 0 {
		goto an
	}
	aH = 1
ao:
	if aH != 0 {
		goto ap
	}
	am = E
aq:
	cC = m.G1
	if cC == 0 {
		goto ar
	}
as:
	aJ = am
at:
	cD = m.G1
	if cD == 0 {
		goto au
	}
	s = aJ
	ao = c
	ap = d
	a3 = e
av:
	cW = m.G1
	if cW == 0 {
		goto aw
	}
	ar = ao
	as = a3
ax:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 10) != 0 {
		goto ay
	}
	a4 = as
az:
	c1 = m.G1
	if c1 == 0 {
		goto aA
	}
	a5 = s
aB:
	t = a5
aC:
	c2 = m.G1
	if c2 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 24
	bb = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	be = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = bc
	at = bh
	c = bd
	d = be
	e = bf
	au = bg
	goto e
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = l
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = S
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 24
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
	f = bo
	goto g
h:
	bq = m.G0
	R = bq - 16
	m.G0 = R
	br = *(*int32)(unsafe.Add(a, _consts[59]))
	if br == 0 {
		goto aE
	}
aF:
	bt = *(*int32)(unsafe.Add(a, _consts[61]))
	G = bt
	S = R
	goto i
aE:
	bs = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bs
	goto aF
j:
	if G != 0 {
		aJ = G
		goto at
	}
	bv = *(*int32)(unsafe.Add(a, _consts[71]))
	v = bv
	goto k
l:
	av = bw
	goto m
n:
	bx = m.G1
	aw = 0
	if base.B2i32(bx == aw)|base.B2i32(f == aw) != 0 {
		goto aG
	}
	T = v
aH:
	bA = m.G1
	if bA == 0 {
		goto aI
	}
aJ:
	U = T
	goto o
aG:
	m.StepsLeft = b - 1
	by = Fn9997(m, 25287850, 12)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		h = v
		i = c
		j = d
		k = e
		l = 0
		goto a
	}
	T = by
	goto aH
aI:
	*(*int32)(unsafe.Add(a, _consts[71])) = T
	goto aJ
p:
	*(*int32)(unsafe.Add(a, _consts[63])) = U
	bC = *(*int32)(unsafe.Add(a, _consts[72]))
	w = bC
	goto q
r:
	ax = bD
	goto s
t:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(f == 1) != 0 {
		goto aK
	}
	V = w
aL:
	bH = m.G1
	if bH == 0 {
		goto aM
	}
aN:
	W = V
	goto u
aK:
	m.StepsLeft = b - 1
	bF = Fn9997(m, 25275147, 3)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bG = m.G1
	if bG == ay {
		h = w
		i = c
		j = d
		k = e
		l = ay
		goto a
	}
	V = bF
	goto aL
aM:
	*(*int32)(unsafe.Add(a, _consts[72])) = V
	goto aN
v:
	*(*int32)(unsafe.Add(a, _consts[65])) = W
	bJ = *(*int32)(unsafe.Add(a, _consts[73]))
	x = bJ
	goto w
x:
	az = bK
	goto y
z:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(f == 2) != 0 {
		goto aO
	}
	X = x
aP:
	bO = m.G1
	if bO == 0 {
		goto aQ
	}
aR:
	Y = X
	goto A
aO:
	m.StepsLeft = b - 1
	bM = Fn9997(m, 25283847, 3)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		h = x
		i = c
		j = d
		k = e
		l = 2
		goto a
	}
	X = bM
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, _consts[73])) = X
	goto aR
B:
	*(*int32)(unsafe.Add(a, _consts[66])) = Y
	bQ = *(*int32)(unsafe.Add(a, _consts[74]))
	y = bQ
	goto C
D:
	aA = bR
	goto E
F:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 3) != 0 {
		goto aS
	}
	Z = y
aT:
	bV = m.G1
	if bV == 0 {
		goto aU
	}
aV:
	aa = Z
	goto G
aS:
	m.StepsLeft = b - 1
	bT = Fn9997(m, 25270318, 13)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		h = y
		i = c
		j = d
		k = e
		l = 3
		goto a
	}
	Z = bT
	goto aT
aU:
	*(*int32)(unsafe.Add(a, _consts[74])) = Z
	goto aV
H:
	*(*int32)(unsafe.Add(a, _consts[67])) = aa
	bX = *(*int32)(unsafe.Add(a, _consts[75]))
	z = bX
	goto I
J:
	aB = bY
	goto K
L:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 4) != 0 {
		goto aW
	}
	ab = z
aX:
	b2 = m.G1
	if b2 == 0 {
		goto aY
	}
aZ:
	ac = ab
	goto M
aW:
	m.StepsLeft = b - 1
	b0 = Fn9997(m, 25251238, 7)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		h = z
		i = c
		j = d
		k = e
		l = 4
		goto a
	}
	ab = b0
	goto aX
aY:
	*(*int32)(unsafe.Add(a, _consts[75])) = ab
	goto aZ
N:
	*(*int32)(unsafe.Add(a, _consts[68])) = ac
	b4 = *(*int32)(unsafe.Add(a, _consts[76]))
	A = b4
	goto O
P:
	aC = b5
	goto Q
R:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 5) != 0 {
		goto a0
	}
	ad = A
a1:
	b9 = m.G1
	if b9 == 0 {
		goto a2
	}
a3:
	ae = ad
	goto S
a0:
	m.StepsLeft = b - 1
	b7 = Fn9997(m, 25291796, 6)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		h = A
		i = c
		j = d
		k = e
		l = 5
		goto a
	}
	ad = b7
	goto a1
a2:
	*(*int32)(unsafe.Add(a, _consts[76])) = ad
	goto a3
T:
	*(*int32)(unsafe.Add(a, _consts[61])) = ae
	cb = *(*int32)(unsafe.Add(a, _consts[77]))
	B = cb
	goto U
V:
	aD = cc
	goto W
X:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 6) != 0 {
		goto a4
	}
	af = B
a5:
	cg = m.G1
	if cg == 0 {
		goto a6
	}
a7:
	ag = af
	goto Y
a4:
	aE = 6
	m.StepsLeft = b - 1
	ce = Fn9997(m, 25290869, aE)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		h = B
		i = c
		j = d
		k = e
		l = aE
		goto a
	}
	af = ce
	goto a5
a6:
	*(*int32)(unsafe.Add(a, _consts[77])) = af
	goto a7
Z:
	*(*int32)(unsafe.Add(a, _consts[69])) = ag
	ci = *(*int32)(unsafe.Add(a, _consts[78]))
	C = ci
	goto aa
ab:
	aF = cj
	goto ac
ad:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 7) != 0 {
		goto a8
	}
	ah = C
a9:
	cn = m.G1
	if cn == 0 {
		goto ba
	}
bb:
	ai = ah
	goto ae
a8:
	m.StepsLeft = b - 1
	cl = Fn9997(m, 25290534, 10)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		h = C
		i = c
		j = d
		k = e
		l = 7
		goto a
	}
	ah = cl
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[78])) = ah
	goto bb
af:
	*(*int32)(unsafe.Add(a, _consts[70])) = ai
	cp = *(*int32)(unsafe.Add(a, _consts[79]))
	D = cp
	goto ag
ah:
	aG = cq
	goto ai
aj:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(f == 8) != 0 {
		goto bc
	}
	aj = D
bd:
	cu = m.G1
	if cu == 0 {
		goto be
	}
bf:
	ak = aj
	goto ak
bc:
	m.StepsLeft = b - 1
	cs = Fn9997(m, 25285731, 9)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		h = D
		i = c
		j = d
		k = e
		l = 8
		goto a
	}
	aj = cs
	goto bd
be:
	*(*int32)(unsafe.Add(a, _consts[79])) = aj
	goto bf
al:
	*(*int32)(unsafe.Add(a, _consts[80])) = ak
	cw = *(*int32)(unsafe.Add(a, _consts[81]))
	E = cw
	goto am
an:
	aH = cx
	goto ao
ap:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 9) != 0 {
		goto bg
	}
	al = E
bh:
	cB = m.G1
	if cB == 0 {
		goto bi
	}
bj:
	am = al
	goto aq
bg:
	aI = 9
	m.StepsLeft = b - 1
	cz = Fn9997(m, 25273101, aI)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		h = E
		i = c
		j = d
		k = e
		l = aI
		goto a
	}
	al = cz
	goto bh
bi:
	*(*int32)(unsafe.Add(a, _consts[81])) = al
	goto bj
ar:
	*(*int32)(unsafe.Add(a, _consts[82])) = am
	goto as
au:
	n = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	de = *(*int64)(unsafe.Add(a, uint32(n+8)))
	cE = *(*int32)(unsafe.Add(a, uint32(n+4)))
	H = base.I32_wrap_i64(int64(uint64(de*base.I64_extend_i32_u(g-cE)) >> 48))
	aK = H & 31
	aL = 0
	q = int32(1) << (uint(H) % 32)
	I = int32(uint32(H) >> 5)
	cF = *(*int32)(unsafe.Add(a, uint32(n+I<<2+60)))
	if q&cF == aL {
		goto bk
	}
	J = aL
bl:
	aM = J << 3
	cH = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[64]))) = cH
	aN = n + 2108
	aO = 2
	aP = int32(uint32(H) >> (uint(aO) % 32))
	cI = *(*int32)(unsafe.Add(a, uint32(aN+(aP|4)&16380)))
	F = 1
	cJ = *(*int32)(unsafe.Add(a, uint32(aN+aP&16376)))
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[62]))) = (int32(uint32(cI)>>(uint(aK)%32))<<(uint(F)%32)&aO|int32(uint32(cJ)>>(uint(aK)%32))&F)<<(uint(F)%32) | F
	aQ = J + F
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r&32 != 0 {
		goto bm
	}
	K = aQ
bn:
	aS = n + I<<2
	cL = *(*int32)(unsafe.Add(a, uint32(aS+572)))
	if q&cL != 0 {
		goto bo
	}
	L = K
bp:
	cN = *(*int32)(unsafe.Add(a, uint32(aS+828)))
	if q&cN != 0 {
		goto bq
	}
	N = L
br:
	aV = n + I<<2
	cP = *(*int32)(unsafe.Add(a, uint32(aV+316)))
	if q&cP != 0 {
		goto bs
	}
	O = N
bt:
	cR = *(*int32)(unsafe.Add(a, uint32(aV+1852)))
	if q&cR != 0 {
		goto bu
	}
	P = O
bv:
	cT = *(*int32)(unsafe.Add(a, uint32(n+I<<2+1084)))
	if q&cT != 0 {
		goto bw
	}
	aZ = P
bx:
	a0 = g & 3
	if g == 0 {
		goto b
	}
	if a0 != 0 {
		goto b
	}
	if r&127007 == 53274 {
		an = r & 131072
		goto by
	}
	if r&31 != 26 {
		goto b
	}
	if r&127002 == 53274 {
		goto b
	}
	if r&131072 != 0 {
		goto bz
	}
	a1 = 1610612736
bA:
	a2 = a1
bB:
	an = a2 & 268435456
by:
	s = aZ
	ao = base.B2i32(an == 0)
	ap = a0
	a3 = an
	goto av
bk:
	*(*int32)(unsafe.Add(a, _consts[62])) = 6
	cG = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[64])) = cG
	J = 1
	goto bl
bm:
	aR = aQ << 3
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[62]))) = 6
	cK = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[64]))) = cK
	K = J | 2
	goto bn
bo:
	aT = K << 3
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[62]))) = 6
	cM = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[64]))) = cM
	L = K + 1
	goto bp
bq:
	aU = L << 3
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[62]))) = 6
	cO = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[64]))) = cO
	N = L + 1
	goto br
bs:
	aW = N << 3
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[62]))) = 6
	cQ = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[64]))) = cQ
	O = N + 1
	goto bt
bu:
	aX = O << 3
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[62]))) = 6
	cS = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[64]))) = cS
	P = O + 1
	goto bv
bw:
	aY = P << 3
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[62]))) = 6
	cU = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[64]))) = cU
	aZ = P + 1
	goto bx
b:
	cV = *(*int32)(unsafe.Add(a, uint32(g+8)))
	a2 = cV
	goto bB
bz:
	a1 = 1879048193
	goto bA
aw:
	if ao != 0 {
		t = s
		goto aC
	}
	aq = s << 3
	cX = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[64]))) = cX
	ar = aq + 28506484
	as = aq
	goto ax
ay:
	m.StepsLeft = b - 1
	cZ = Fn5673(m, g)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		h = s
		i = ar
		j = ap
		k = as
		l = 10
		goto a
	}
	a4 = cZ
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(ar))) = a4
	a5 = s + 1
	goto aB
aD:
	if g == 0 {
		Q = t
		goto c
	}
	if ap != 0 {
		Q = t
		goto c
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if c3&1 == 0 {
		Q = t
		goto c
	}
	a6 = t << 3
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[62]))) = 6
	c4 = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[64]))) = c4
	Q = t + 1
c:
	*(*int64)(unsafe.Add(a, uint32(Q<<3)+uint32(_consts[64]))) = 0
	m.G0 = S + 16
	m.StepsLeft = b
	return 28506480
}
func Fn5871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, cT, cU, cV, cW, cX, s, cY, cZ, c0, c1, c2, c3, bh, t, n int32
	var V, bi, p, c4, c5, c6, c7, c8, c9, da, e, db, dc, bj, W, u int32
	var dd, bk, aK, de, bl, bm, df, dg, dh, di, dj, dk, dl, bn, dm, dn int32
	var do, dp, dq, dr, ds, bo, dt, du, X, dv, bp, dw, dx, aL, dy, dz int32
	var dA, dB, dC, dD, bq, dE, dF, dG, dH, dI, br, dJ, c, dK, Y, dL int32
	var bs, dM, dN, Z, dO, bt, dP, dQ, bu, dR, aa, dS, dT, bv, dU, bw int32
	var dV, dW, ab, dX, dY, dZ, bx, d0, d1, ac, d2, d3, d4, D, d5, aM int32
	var by, ad, d6, aN, bz, d7, ae, aO, d8, af, aP, d9, ea, bA, eb, ec int32
	var ed, ee, bB, ef, bC, eg, bD, bE, d, v, l, eh, ei, q, ej, bF int32
	var ek, el, E, em, en, bG, bH, eo, bI, ep, eq, er, es, et, eu, ev int32
	var bJ, ew, ex, ey, ez, eA, eB, eC, bK, eD, eE, ag, eF, bL, eG, eH int32
	var aQ, eI, eJ, eK, eL, eM, eN, bM, eO, eP, eQ, eR, eS, bN, eT, ah int32
	var eU, bO, eV, eW, F, eX, eY, eZ, aR, e0, e1, e2, G, e3, e4, w int32
	var bP, e5, bQ, e6, e7, e8, e9, fa, fb, fc, bR, fd, fe, ff, fg, fh int32
	var fi, fj, bS, fk, fl, ai, fm, bT, fn, fo, aS, fp, fq, fr, fs, ft int32
	var fu, bU, fv, fw, fx, fy, fz, bV, fA, aj, fB, fC, fD, bW, H, bX int32
	var fE, ak, fF, fG, fH, aT, fI, fJ, fK, I, fL, fM, x, bY, fN, bZ int32
	var fO, fP, fQ, fR, fS, fT, fU, b0, fV, fW, fX, fY, fZ, f0, f1, b1 int32
	var f2, f3, al, f4, b2, f5, f6, aU, f7, f8, f9, ga, gb, gc, b3, gd int32
	var ge, gf, gg, gh, b4, gi, am, gj, gk, gl, b5, J, b6, gm, an, gn int32
	var gp, gq, aV, gr, gs, gt, K, gu, gv, y, b7, gw, b8, gx, gy, gz int32
	var gA, gB, gC, gD, b9, gE, gF, gG, gH, gI, gJ, gK, ca, gL, gM, ao int32
	var gN, cb, gO, gP, aW, gQ, gR, gS, gT, gU, gV, cc, gW, gX, gY, gZ int32
	var g0, cd, g1, ap, g2, g3, g4, ce, L, cf, g5, aq, g6, g7, g8, aX int32
	var g9, ha, hb, N, hc, hd, z, cg, he, ch, hf, hg, hh, hi, hj, hk int32
	var hl, ci, hm, hn, ho, hp, hq, hr, hs, cj, ht, hu, ar, hv, ck, hw int32
	var hx, aY, hy, hz, hA, hB, hC, hD, cl, hE, hF, hG, hH, hI, cm, hJ int32
	var as, hK, hL, hM, cn, O, co, hN, P, hO, hP, hQ, cp, hR, o, cq int32
	var Q, hS, R, hT, at, hU, au, r, hV, hW, aZ, S, hX, hY, hZ, a0 int32
	var h0, av, aw, h1, cr, h2, h3, h4, h5, h6, cs, h7, h8, a1, ax, h9 int32
	var ia, ib, ic, id, ie, ig, ct, ih, ii, cu, ij, cv, ik, il, im, in int32
	var io, ip, iq, ir, cw, is, it, iu, iv, iw, a2, a3, a4, ix, cx, iy int32
	var iz, iA, iB, iC, cy, iD, iE, a5, ay, iF, iG, iH, iI, iJ, iK, iL int32
	var cz, iM, iN, cA, iO, cB, iP, iQ, iR, iS, iT, iU, iV, iW, cC, iX int32
	var iY, iZ, i0, i1, A, a6, T, i2, az, i3, i4, i5, cD, B, aA, aB int32
	var i6, aC, aD, aE, i7, cE, i8, i9, ja, jb, jc, cF, jd, je, a7, aF int32
	var jf, jg, jh, ji, jj, jk, jl, cG, jm, jn, cH, jo, cI, jp, jq, jr int32
	var js, jt, ju, jv, jw, cJ, jx, jy, jz, jA, jB, cK, a8, a9, jC, jD int32
	var aG, jE, jF, jG, cL, cM, cN, jH, jI, U, jJ, ba, jK, jL, cO, aH int32
	var jM, bb, cP, jN, jO, bc, cQ, jP, jQ, bd, cR, jR, jS, cS, aI, jT int32
	var be, bf, bg, jU, jV, jW, f, g, h, i, j, k, jX, jY, jZ, j0 int32
	var j1, j2, C, j3, j4, j5 int32
	_ = eV
	aJ = 0
	cT = m.G1
	if cT == 2 {
		goto t
	}
	bh = l0
	t = l1
	n = l2
	V = l3
	bi = aJ
	p = aJ
u:
	c4 = m.G1
	if c4 == 2 {
		goto v
	}
	e = aJ
w:
	db = m.G1
	if db == 0 {
		goto x
	}
	W = bh
	u = bi
y:
	dd = m.G1
	if W != 0 {
		goto z
	}
	bk = 1
A:
	aK = 0
	de = m.G1
	if base.B2i32(de == aK)|base.B2i32(e == aK) != 0 {
		goto B
	}
	bl = aK
C:
	if bl != 0 {
		goto D
	}
	c = V
E:
	dK = m.G1
	if dK != 0 {
		goto F
	}
	Y = base.B2i32(n != 2)
G:
	dL = m.G1
	if dL == 0 {
		goto H
	}
	Z = Y
I:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(e == 1) != 0 {
		goto J
	}
K:
	dQ = m.G1
	if dQ == 0 {
		goto L
	}
	bu = Z
M:
	dR = m.G1
	if dR != 0 {
		goto N
	}
	aa = base.B2i32(n&1 == 0)
O:
	dS = m.G1
	if dS == 0 {
		goto P
	}
	ab = aa
Q:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(e == 2) != 0 {
		goto R
	}
S:
	dZ = m.G1
	if dZ == 0 {
		goto T
	}
	bx = ab
U:
	d0 = m.G1
	if d0 == 0 {
		goto V
	}
	ac = bx
W:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(e == 3) != 0 {
		goto X
	}
Y:
	d4 = m.G1
	if d4 == 0 {
		goto Z
	}
	D = ac
b:
	d5 = m.G1
	if d5 == 0 {
		goto aa
	}
	d = D
	v = t
	l = p
ab:
	eh = m.G1
	if eh == 0 {
		goto ac
	}
	q = v
ad:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 4) != 0 {
		goto ae
	}
	E = n
af:
	em = m.G1
	en = m.G1
	if en != 0 {
		goto ag
	}
	bG = base.B2i32(E != 2)
ah:
	if bG != 0 {
		goto ai
	}
	bH = 1
aj:
	if bH != 0 {
		goto ak
	}
	F = E
al:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(e == 7) != 0 {
		goto am
	}
	aR = q
an:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(e == 8) != 0 {
		goto ao
	}
	G = F
ap:
	e3 = m.G1
	e4 = m.G1
	if e4 != 0 {
		goto aq
	}
	w = base.B2i32(G != 2)
ar:
	if w != 0 {
		goto as
	}
	bP = 1
at:
	if bP != 0 {
		goto au
	}
	H = G
	bX = w
av:
	fE = m.G1
	if fE != 0 {
		goto aw
	}
	ak = d + 112
ax:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(e == 11) != 0 {
		goto ay
	}
	aT = ak
az:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(e == 12) != 0 {
		goto aA
	}
	I = H
aB:
	fL = m.G1
	fM = m.G1
	if fM != 0 {
		goto aC
	}
	x = base.B2i32(I != 2)
aD:
	if x != 0 {
		goto aE
	}
	bY = 1
aF:
	if bY != 0 {
		goto aG
	}
	J = I
	b6 = x
aH:
	gm = m.G1
	if gm != 0 {
		goto aI
	}
	an = d + 200
aJ:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(e == 15) != 0 {
		goto aK
	}
	aV = an
aL:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(e == 16) != 0 {
		goto aM
	}
	K = J
aN:
	gu = m.G1
	gv = m.G1
	if gv != 0 {
		goto aO
	}
	y = base.B2i32(K != 2)
aP:
	if y != 0 {
		goto aQ
	}
	b7 = 1
aR:
	if b7 != 0 {
		goto aS
	}
	L = K
	cf = y
aT:
	g5 = m.G1
	if g5 != 0 {
		goto aU
	}
	aq = d + 288
aV:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(e == 19) != 0 {
		goto aW
	}
	aX = aq
aX:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(e == 20) != 0 {
		goto aY
	}
	N = L
aZ:
	hc = m.G1
	hd = m.G1
	if hd != 0 {
		goto a0
	}
	z = base.B2i32(N != 2)
a1:
	if z != 0 {
		goto a2
	}
	cg = 1
a3:
	if cg != 0 {
		goto a4
	}
	O = N
	co = z
a5:
	hN = m.G1
	if hN != 0 {
		goto a6
	}
	P = d + 376
a7:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(e == 23) != 0 {
		goto a8
	}
	cp = d
a9:
	hR = m.G1
	if hR == 0 {
		goto ba
	}
	o = cp
	cq = P
	Q = O
bb:
	hS = m.G1
	if hS != 0 {
		goto bc
	}
	R = base.B2i32(Q&1 == 0)
bd:
	hT = m.G1
	if hT == 0 {
		goto be
	}
	au = R
	r = Q
bf:
	hV = m.G1
	if hV == 0 {
		goto bg
	}
	S = au
bh:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(e == 24) != 0 {
		goto bi
	}
	a0 = o
bj:
	h0 = m.G1
	if h0 == 0 {
		B = a0
		aA = S
		aB = r
		goto d
	}
	av = a0
	aw = S
e:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(e == 25) != 0 {
		goto bk
	}
bl:
	iw = m.G1
	if iw == 0 {
		goto bm
	}
	a2 = av
	a3 = aw
	a4 = r
bn:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(e == 26) != 0 {
		goto bo
	}
bp:
	i1 = m.G1
	if i1 == 0 {
		goto bq
	}
	A = a2
	a6 = a3
	T = a4
f:
	i2 = m.G1
	if i2 == 0 {
		goto br
	}
	az = a6
bs:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(e == 27) != 0 {
		goto bt
	}
	cD = A
bu:
	B = cD
	aA = az
	aB = T
d:
	i6 = m.G1
	if i6 == 0 {
		goto bv
	}
	aC = B
	aD = aA
	aE = aB
g:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(e == 28) != 0 {
		goto bw
	}
bx:
	jB = m.G1
	if jB == 0 {
		goto by
	}
	cK = aC
	a8 = aD
	a9 = aE
bz:
	jC = m.G1
	if jC == 0 {
		goto bA
	}
	aG = cK
bB:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(e == 29) != 0 {
		goto bC
	}
bD:
	jG = m.G1
	if jG == 0 {
		goto bE
	}
	cL = aG
	cM = a8
	cN = a9
bF:
	jH = m.G1
	if jH == 0 {
		goto bG
	}
	bg = cL
bH:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(e == 30) != 0 {
		goto bI
	}
bJ:
	jW = m.G1
	if jW == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 24
	cX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bh = cY
	t = c3
	n = cZ
	V = c0
	bi = c1
	p = c2
	goto u
a:
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = k
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 4
	j2 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = j
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 24
	m.StepsLeft = b
	return 0
v:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	e = da
	goto w
x:
	dc = m.G0
	bj = dc - 16
	m.G0 = bj
	W = base.B2i32(V != 2)
	u = bj
	goto y
z:
	bk = dd
	goto A
B:
	bl = bk
	goto C
D:
	bm = 0
	df = m.G1
	if df == 2 {
		goto bL
	}
	bn = bm
bM:
	dm = m.G1
	if dm == 2 {
		goto bN
	}
	bo = bm
bO:
	dt = m.G1
	if dt == 0 {
		goto bP
	}
	X = bn
bQ:
	dv = m.G1
	bp = 0
	if base.B2i32(dv == bp)|base.B2i32(bo == bp) != 0 {
		goto bR
	}
	aL = X
bS:
	dy = m.G1
	if dy == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dJ = m.G1
	if dJ == 1 {
		f = W
		g = t
		h = n
		i = V
		j = p
		k = 0
		goto a
	}
	c = br
	goto E
bL:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bn = dl
	goto bM
bU:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bq = 4
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + bq
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = X
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + bq
	br = 0
	goto h
bN:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bo = ds
	goto bO
bP:
	du = *(*int32)(unsafe.Add(a, _consts[83]))
	X = du
	goto bQ
bR:
	m.StepsLeft = b - 1
	dw = Fn5649(m, X, 8, 40)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		goto bU
	}
	aL = dw
	goto bS
bT:
	*(*int64)(unsafe.Add(a, uint32(aL+12))) = 2
	br = aL
	goto h
F:
	Y = W
	goto G
H:
	if Y != 0 {
		bu = Y
		goto M
	}
	if c == 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	dM = base.B2i32(bs&31 == 8)
	if bs&31 == 8 {
		D = dM
		goto b
	}
i:
	dN = *(*int32)(unsafe.Add(a, _consts[36]))
	Z = dN
	goto I
J:
	m.StepsLeft = b - 1
	Fn5083(m, Z, 25235559, 0)
	a = m.M
	b = m.StepsLeft
	bt = 1
	dP = m.G1
	if dP == bt {
		f = Z
		g = t
		h = n
		i = c
		j = p
		k = bt
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aa = bu
	goto O
P:
	if aa != 0 {
		bx = aa
		goto U
	}
	dT = base.B2i32(c&255 == 14)
	if c&255 == 14 {
		D = dT
		goto b
	}
	if c == 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	dU = base.B2i32(bv&31 == 20)
	if bv&31 == 20 {
		D = dU
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	dV = base.B2i32(bw&31 == 8)
	if bw&31 == 8 {
		D = dV
		goto b
	}
j:
	dW = *(*int32)(unsafe.Add(a, _consts[36]))
	ab = dW
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5083(m, ab, 25235461, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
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
	d1 = *(*int32)(unsafe.Add(a, _consts[36]))
	ac = d1
	goto W
X:
	m.StepsLeft = b - 1
	Fn5083(m, ac, 25218890, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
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
	aM = 0
	by = *(*int32)(unsafe.Add(a, _consts[59]))
	if by == aM {
		goto bV
	}
	ae = by
	aO = p
bW:
	if ae != 0 {
		goto bX
	}
bY:
	af = ae
	aP = aO
k:
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if d9 == 1 {
		goto bZ
	}
b0:
	if af == 0 {
		goto b1
	}
	bB = af + 328
b2:
	ef = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = ef
b3:
	bD = aP
	bE = bC
b4:
	d = bE
	v = base.B2i32(n != 2)
	l = bD
	goto ab
b5:
	eg = *(*int32)(unsafe.Add(a, uint32(ae+328)))
	bD = aO
	bE = eg
	goto b4
bV:
	ad = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ad
	d6 = base.B2i32(ad == 0)
	if ad == 0 {
		af = aM
		aP = d6
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	bz = base.B2i32(aN == 0)
	if aN == 0 {
		af = aM
		aP = bz
		goto k
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	ae = d7
	aO = bz
	goto bW
bX:
	d8 = *(*int32)(unsafe.Add(a, _consts[85]))
	if d8 == 0 {
		goto b5
	}
	goto bY
bZ:
	ea = *(*int32)(unsafe.Add(a, _consts[86]))
	bA = ea + 616
	eb = *(*int32)(unsafe.Add(a, uint32(bA)))
	if eb != 0 {
		bB = bA
		goto b2
	}
	goto b0
b1:
	ec = *(*int32)(unsafe.Add(a, _consts[86]))
	ed = *(*int32)(unsafe.Add(a, uint32(ec+32)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed+328)))
	bC = ee
	goto b3
ac:
	if v != 0 {
		o = d
		cq = v
		Q = n
		goto bb
	}
	if c&3 != 0 {
		aC = d
		aD = v
		aE = n
		goto g
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	if ei&31 != 8 {
		aC = d
		aD = v
		aE = n
		goto g
	}
	q = d + 24
	goto ad
ae:
	bF = 1
	m.StepsLeft = b - 1
	ek = Fn6021(m, c, bF)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == bF {
		f = d
		g = q
		h = n
		i = c
		j = l
		k = 4
		goto a
	}
	E = ek
	goto af
ag:
	bG = l
	goto ah
ai:
	bH = em
	goto aj
ak:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 5) != 0 {
		goto b6
	}
	ah = E
b7:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(e == 6) != 0 {
		goto b8
	}
b9:
	F = ah
	goto al
b6:
	bI = 0
	ep = m.G1
	if ep == 2 {
		goto ca
	}
	bJ = bI
cb:
	ew = m.G1
	if ew == 2 {
		goto cc
	}
	bK = bI
cd:
	eD = m.G1
	if eD == 0 {
		goto ce
	}
	ag = bJ
cf:
	eF = m.G1
	bL = 0
	if base.B2i32(eF == bL)|base.B2i32(bK == bL) != 0 {
		goto cg
	}
	aQ = ag
ch:
	eI = m.G1
	if eI == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eT = m.G1
	if eT == 1 {
		f = d
		g = q
		h = E
		i = c
		j = l
		k = 5
		goto a
	}
	ah = bN
	goto b7
ca:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bJ = ev
	goto cb
cj:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = 0
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	bM = 4
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + bM
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = ag
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + bM
	bN = 0
	goto l
cc:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bK = eC
	goto cd
ce:
	eE = *(*int32)(unsafe.Add(a, _consts[83]))
	ag = eE
	goto cf
cg:
	m.StepsLeft = b - 1
	eG = Fn5649(m, ag, 8, 40)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		goto cj
	}
	aQ = eG
	goto ch
ci:
	*(*int64)(unsafe.Add(a, uint32(aQ+12))) = 2
	bN = aQ
	goto l
b8:
	bO = 1
	m.StepsLeft = b - 1
	eV = Fn6037(m, c, bO, ah)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == bO {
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
	eY = Fn5872(m, d, q, F, 2)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		f = d
		g = q
		h = F
		i = c
		j = l
		k = 7
		goto a
	}
	aR = eY
	goto an
ao:
	m.StepsLeft = b - 1
	e1 = Fn6021(m, c, 3)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		f = d
		g = aR
		h = F
		i = c
		j = l
		k = 8
		goto a
	}
	G = e1
	goto ap
aq:
	w = aR
	goto ar
as:
	bP = e3
	goto at
au:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(e == 9) != 0 {
		goto ck
	}
	aj = G
cl:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(e == 10) != 0 {
		goto cm
	}
	bW = w
cn:
	H = aj
	bX = bW
	goto av
ck:
	bQ = 0
	e6 = m.G1
	if e6 == 2 {
		goto co
	}
	bR = bQ
cp:
	fd = m.G1
	if fd == 2 {
		goto cq
	}
	bS = bQ
cr:
	fk = m.G1
	if fk == 0 {
		goto cs
	}
	ai = bR
ct:
	fm = m.G1
	bT = 0
	if base.B2i32(fm == bT)|base.B2i32(bS == bT) != 0 {
		goto cu
	}
	aS = ai
cv:
	fp = m.G1
	if fp == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fA = m.G1
	if fA == 1 {
		f = d
		g = w
		h = G
		i = c
		j = l
		k = 9
		goto a
	}
	aj = bV
	goto cl
co:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bR = fc
	goto cp
cx:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = 0
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	bU = 4
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + bU
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = ai
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + bU
	bV = 0
	goto m
cq:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	bS = fj
	goto cr
cs:
	fl = *(*int32)(unsafe.Add(a, _consts[83]))
	ai = fl
	goto ct
cu:
	m.StepsLeft = b - 1
	fn = Fn5649(m, ai, 8, 40)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		goto cx
	}
	aS = fn
	goto cv
cw:
	*(*int64)(unsafe.Add(a, uint32(aS+12))) = 2
	bV = aS
	goto m
cm:
	m.StepsLeft = b - 1
	fC = Fn6037(m, c, 3, aj)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		f = d
		g = w
		h = aj
		i = c
		j = l
		k = 10
		goto a
	}
	bW = fC
	goto cn
aw:
	ak = bX
	goto ax
ay:
	m.StepsLeft = b - 1
	fG = Fn5872(m, d, ak, H, 2)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		f = d
		g = ak
		h = H
		i = c
		j = l
		k = 11
		goto a
	}
	aT = fG
	goto az
aA:
	m.StepsLeft = b - 1
	fJ = Fn6021(m, c, 5)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		f = d
		g = aT
		h = H
		i = c
		j = l
		k = 12
		goto a
	}
	I = fJ
	goto aB
aC:
	x = aT
	goto aD
aE:
	bY = fL
	goto aF
aG:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(e == 13) != 0 {
		goto cy
	}
	am = I
cz:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(e == 14) != 0 {
		goto cA
	}
	b5 = x
cB:
	J = am
	b6 = b5
	goto aH
cy:
	bZ = 0
	fO = m.G1
	if fO == 2 {
		goto cC
	}
	b0 = bZ
cD:
	fV = m.G1
	if fV == 2 {
		goto cE
	}
	b1 = bZ
cF:
	f2 = m.G1
	if f2 == 0 {
		goto cG
	}
	al = b0
cH:
	f4 = m.G1
	b2 = 0
	if base.B2i32(f4 == b2)|base.B2i32(b1 == b2) != 0 {
		goto cI
	}
	aU = al
cJ:
	f7 = m.G1
	if f7 == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gi = m.G1
	if gi == 1 {
		f = d
		g = x
		h = I
		i = c
		j = l
		k = 13
		goto a
	}
	am = b4
	goto cz
cC:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	b0 = fU
	goto cD
cL:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = 0
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	b3 = 4
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + b3
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = al
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + b3
	b4 = 0
	goto n
cE:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	b1 = f1
	goto cF
cG:
	f3 = *(*int32)(unsafe.Add(a, _consts[83]))
	al = f3
	goto cH
cI:
	m.StepsLeft = b - 1
	f5 = Fn5649(m, al, 8, 40)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto cL
	}
	aU = f5
	goto cJ
cK:
	*(*int64)(unsafe.Add(a, uint32(aU+12))) = 2
	b4 = aU
	goto n
cA:
	m.StepsLeft = b - 1
	gk = Fn6037(m, c, 5, am)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		f = d
		g = x
		h = am
		i = c
		j = l
		k = 14
		goto a
	}
	b5 = gk
	goto cB
aI:
	an = b6
	goto aJ
aK:
	m.StepsLeft = b - 1
	gp = Fn5872(m, d, an, J, 2)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		f = d
		g = an
		h = J
		i = c
		j = l
		k = 15
		goto a
	}
	aV = gp
	goto aL
aM:
	m.StepsLeft = b - 1
	gs = Fn6021(m, c, 7)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		f = d
		g = aV
		h = J
		i = c
		j = l
		k = 16
		goto a
	}
	K = gs
	goto aN
aO:
	y = aV
	goto aP
aQ:
	b7 = gu
	goto aR
aS:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(e == 17) != 0 {
		goto cM
	}
	ap = K
cN:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(e == 18) != 0 {
		goto cO
	}
	ce = y
cP:
	L = ap
	cf = ce
	goto aT
cM:
	b8 = 0
	gx = m.G1
	if gx == 2 {
		goto cQ
	}
	b9 = b8
cR:
	gE = m.G1
	if gE == 2 {
		goto cS
	}
	ca = b8
cT:
	gL = m.G1
	if gL == 0 {
		goto cU
	}
	ao = b9
cV:
	gN = m.G1
	cb = 0
	if base.B2i32(gN == cb)|base.B2i32(ca == cb) != 0 {
		goto cW
	}
	aW = ao
cX:
	gQ = m.G1
	if gQ == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g1 = m.G1
	if g1 == 1 {
		f = d
		g = y
		h = K
		i = c
		j = l
		k = 17
		goto a
	}
	ap = cd
	goto cN
cQ:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	b9 = gD
	goto cR
cZ:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = 0
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	cc = 4
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + cc
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = ao
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + cc
	cd = 0
	goto o
cS:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	ca = gK
	goto cT
cU:
	gM = *(*int32)(unsafe.Add(a, _consts[83]))
	ao = gM
	goto cV
cW:
	m.StepsLeft = b - 1
	gO = Fn5649(m, ao, 8, 40)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		goto cZ
	}
	aW = gO
	goto cX
cY:
	*(*int64)(unsafe.Add(a, uint32(aW+12))) = 2
	cd = aW
	goto o
cO:
	m.StepsLeft = b - 1
	g3 = Fn6037(m, c, 7, ap)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		f = d
		g = y
		h = ap
		i = c
		j = l
		k = 18
		goto a
	}
	ce = g3
	goto cP
aU:
	aq = cf
	goto aV
aW:
	m.StepsLeft = b - 1
	g7 = Fn5872(m, d, aq, L, 2)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		f = d
		g = aq
		h = L
		i = c
		j = l
		k = 19
		goto a
	}
	aX = g7
	goto aX
aY:
	m.StepsLeft = b - 1
	ha = Fn6021(m, c, 9)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		f = d
		g = aX
		h = L
		i = c
		j = l
		k = 20
		goto a
	}
	N = ha
	goto aZ
a0:
	z = aX
	goto a1
a2:
	cg = hc
	goto a3
a4:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(e == 21) != 0 {
		goto c0
	}
	as = N
c1:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(e == 22) != 0 {
		goto c2
	}
	cn = z
c3:
	O = as
	co = cn
	goto a5
c0:
	ch = 0
	hf = m.G1
	if hf == 2 {
		goto c4
	}
	ci = ch
c5:
	hm = m.G1
	if hm == 2 {
		goto c6
	}
	cj = ch
c7:
	ht = m.G1
	if ht == 0 {
		goto c8
	}
	ar = ci
c9:
	hv = m.G1
	ck = 0
	if base.B2i32(hv == ck)|base.B2i32(cj == ck) != 0 {
		goto da
	}
	aY = ar
db:
	hy = m.G1
	if hy == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hJ = m.G1
	if hJ == 1 {
		f = d
		g = z
		h = N
		i = c
		j = l
		k = 21
		goto a
	}
	as = cm
	goto c1
c4:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	ci = hl
	goto c5
dd:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = 0
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	cl = 4
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + cl
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = ar
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + cl
	cm = 0
	goto p
c6:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	cj = hs
	goto c7
c8:
	hu = *(*int32)(unsafe.Add(a, _consts[83]))
	ar = hu
	goto c9
da:
	m.StepsLeft = b - 1
	hw = Fn5649(m, ar, 8, 40)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		goto dd
	}
	aY = hw
	goto db
dc:
	*(*int64)(unsafe.Add(a, uint32(aY+12))) = 2
	cm = aY
	goto p
c2:
	m.StepsLeft = b - 1
	hL = Fn6037(m, c, 9, as)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		f = d
		g = z
		h = as
		i = c
		j = l
		k = 22
		goto a
	}
	cn = hL
	goto c3
a6:
	P = co
	goto a7
a8:
	m.StepsLeft = b - 1
	hP = Fn5872(m, d, P, O, 2)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		f = d
		g = P
		h = O
		i = c
		j = l
		k = 23
		goto a
	}
	cp = hP
	goto a9
ba:
	B = c
	aA = P
	aB = O
	goto d
bc:
	R = cq
	goto bd
be:
	if R != 0 {
		a2 = o
		a3 = R
		a4 = Q
		goto bn
	}
	at = Q >> 1
	if 5 <= uint32(at) {
		cK = o
		a8 = R
		a9 = at
		goto bz
	}
	hU = base.B2i32(c&255 == 14)
	if c&255 == 14 {
		A = o
		a6 = hU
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
	hW = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = hW&31 - 8
	switch aZ {
	case 0:
	default:
		av = o
		aw = aZ
		goto e
	case 12:
		A = o
		a6 = aZ
		T = r
		goto f
	}
	S = r*88 + o + 24
	goto bh
bi:
	m.StepsLeft = b - 1
	hY = Fn5872(m, o, S, c, 2)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		f = o
		g = S
		h = r
		i = c
		j = l
		k = 24
		goto a
	}
	a0 = hY
	goto bj
bk:
	cr = 0
	h2 = m.G1
	if h2 == 2 {
		goto de
	}
	a1 = 25235461
	ax = cr
df:
	h9 = m.G1
	if h9 == 2 {
		goto dg
	}
	ct = cr
dh:
	ih = m.G1
	if ih == 0 {
		goto di
	}
dj:
	ij = m.G1
	cv = 0
	if base.B2i32(ij == cv)|base.B2i32(ct == cv) != 0 {
		goto dk
	}
dl:
	il = m.G1
	if il == 0 {
		goto dm
	}
dn:
	iv = m.G1
	if iv == 1 {
		f = av
		g = aw
		h = r
		i = c
		j = l
		k = 25
		goto a
	}
	goto bl
de:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 8
	h6 = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(cs)))
	h8 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	a1 = h7
	ax = h8
	goto df
do:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = 0
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	ir = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = a1
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = ax
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 8
	goto dn
dg:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 4
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ct = ig
	goto dh
di:
	ii = m.G0
	cu = ii - 16
	m.G0 = cu
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = ax
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn5111(m, a1, ax)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		goto do
	}
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	cx = 0
	iy = m.G1
	if iy == 2 {
		goto dp
	}
	a5 = 25218890
	ay = cx
dq:
	iF = m.G1
	if iF == 2 {
		goto dr
	}
	cz = cx
ds:
	iM = m.G1
	if iM == 0 {
		goto dt
	}
du:
	iO = m.G1
	cB = 0
	if base.B2i32(iO == cB)|base.B2i32(cz == cB) != 0 {
		goto dv
	}
dw:
	iQ = m.G1
	if iQ == 0 {
		goto dx
	}
dy:
	i0 = m.G1
	if i0 == 1 {
		f = a2
		g = a3
		h = a4
		i = c
		j = l
		k = 26
		goto a
	}
	goto bp
dp:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 8
	iC = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(iC)))
	iD = *(*int32)(unsafe.Add(a, uint32(cy)))
	iE = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	a5 = iD
	ay = iE
	goto dq
dz:
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = 0
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 4
	iW = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = a5
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = ay
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 8
	goto dy
dr:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 4
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	cz = iL
	goto ds
dt:
	iN = m.G0
	cA = iN - 16
	m.G0 = cA
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = ay
	goto du
dv:
	m.StepsLeft = b - 1
	Fn5111(m, a5, ay)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		goto dz
	}
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	az = T*88 + A + 24
	goto bs
bt:
	m.StepsLeft = b - 1
	i4 = Fn5872(m, A, az, 2, c)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		f = A
		g = az
		h = T
		i = c
		j = l
		k = 27
		goto a
	}
	cD = i4
	goto bu
bv:
	if B == 10 {
		cL = B
		cM = aA
		cN = aB
		goto bF
	}
	m.G0 = u + 16
	m.StepsLeft = b
	return B
bw:
	cE = 0
	i8 = m.G1
	if i8 == 2 {
		goto dA
	}
	a7 = 25235559
	aF = cE
dB:
	jf = m.G1
	if jf == 2 {
		goto dC
	}
	cG = cE
dD:
	jm = m.G1
	if jm == 0 {
		goto dE
	}
dF:
	jo = m.G1
	cI = 0
	if base.B2i32(jo == cI)|base.B2i32(cG == cI) != 0 {
		goto dG
	}
dH:
	jq = m.G1
	if jq == 0 {
		goto dI
	}
dJ:
	jA = m.G1
	if jA == 1 {
		f = aC
		g = aD
		h = aE
		i = c
		j = l
		k = 28
		goto a
	}
	goto bx
dA:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 8
	jc = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(jc)))
	jd = *(*int32)(unsafe.Add(a, uint32(cF)))
	je = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	a7 = jd
	aF = je
	goto dB
dK:
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(js))) = 0
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 4
	jw = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a7
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = aF
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 8
	goto dJ
dC:
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji - 4
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	cG = jl
	goto dD
dE:
	jn = m.G0
	cH = jn - 16
	m.G0 = cH
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = aF
	goto dF
dG:
	m.StepsLeft = b - 1
	Fn5111(m, a7, aF)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		goto dK
	}
	goto dH
dI:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
by:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	jD = *(*int32)(unsafe.Add(a, _consts[46]))
	aG = jD
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn5083(m, aG, 25274245, 0)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		f = aG
		g = a8
		h = a9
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
	jI = *(*int32)(unsafe.Add(a, _consts[46]))
	U = 0
	jJ = m.G0
	ba = jJ - 16
	if c == U {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	jK = *(*int32)(unsafe.Add(a, uint32(c)))
	if jK&31 != 20 {
		goto c
	}
	jL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bf = jL
q:
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	bg = jI
	goto bH
c:
	if 44799 < uint32(c) {
		goto dL
	}
	cO = 8
dM:
	aH = int32(uint32(c) >> (uint(cO) % 32))
	if aH == 0 {
		be = U
		goto r
	}
	jM = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(jM) <= uint32(aH) {
		be = U
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = bb
	cP = bb + 20
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(bb+16))))
	if jN&1 == 0 {
		goto dN
	}
	bc = cP
dO:
	cQ = int32(uint32(aH) >> 9)
	jP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(jP) <= uint32(cQ) {
		aI = U
		goto s
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(jQ+cQ<<2)))
	if bd == 0 {
		aI = U
		goto s
	}
	cR = bd + 20
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(bd+16))))
	if jR&1 == 0 {
		goto dP
	}
	cS = cR
dQ:
	aI = cS + aH&511<<3 + 8
s:
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = ba + 12
	if aI == 0 {
		goto dR
	}
	jT = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	be = jT
r:
	bf = be
	goto q
dL:
	cO = 12
	goto dM
dN:
	jO = *(*int32)(unsafe.Add(a, uint32(cP)))
	bc = jO
	goto dO
dP:
	jS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = jS
	goto dQ
dR:
	bf = 0
	goto q
bI:
	m.StepsLeft = b - 1
	Fn5083(m, bg, 25387186, u)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		f = bg
		g = cM
		h = cN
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
func Fn6340(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ff, fg, fh, fi, fj, z, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, c, c9, aV, aE, aF, da, aG, aH, bJ, aI, aJ int32
	var aK, aL, aM, fy, fz, fA, fB, fC, fD, fE, e, fF, fG, db, fH, bK int32
	var w, fI, dc, fJ, dd, fK, bL, aW, fL, de, bM, fM, df, bN, fN, fO int32
	var fP, fQ, fR, dg, fS, fT, dh, di, fU, fV, fW, fX, fY, fZ, f0, dj int32
	var f1, f2, aX, f3, bO, dk, f4, f5, bP, bQ, aY, f6, dl, f7, f8, bR int32
	var f9, dm, ga, gb, dn, aZ, gc, gd, ge, gf, gg, gh, gi, do, gj, gk int32
	var gl, bS, gm, B, gn, dp, gp, bT, a0, gq, dq, gr, gs, C, D, E int32
	var G, H, dr, ds, bU, bV, bW, bX, gt, dt, bY, a1, gu, gv, du, I int32
	var dv, dw, a2, aa, T, gw, dx, X, a3, gx, gy, dy, dz, a4, bZ, dA int32
	var dB, dC, dD, dE, a5, dF, dG, dH, dI, J, gz, gA, gB, a6, gC, dJ int32
	var dK, b0, dL, gD, gE, a7, dM, aN, b1, gF, gG, gH, a8, gI, dN, dO int32
	var b2, dP, gJ, dQ, gK, gL, dR, dS, dT, b3, dU, dV, b4, a9, gM, aO int32
	var aw, ax, b5, ba, gN, gO, b6, dW, gP, dX, dY, bb, b7, b8, dZ, d0 int32
	var d1, d2, d3, d4, b9, ca, ay, az, aA, aB, gQ, gR, gS, U, gT, d5 int32
	var d6, cb, gU, gV, gW, gX, gY, gZ, g0, g1, cc, g2, g3, g4, g5, g6 int32
	var g7, g8, g9, d7, ha, hb, hc, hd, he, hf, hg, d8, hh, hi, hj, hk int32
	var hl, hm, hn, d9, ea, bc, bd, be, bf, bg, bh, bi, bj, f, g, ho int32
	var eb, hp, cd, aP, hq, ec, hr, ce, hs, ht, hu, hv, hw, ed, hx, hy int32
	var ee, ef, hz, hA, hB, hC, hD, hE, hF, eg, hG, hH, bk, hI, cf, eh int32
	var hJ, hK, cg, ch, bl, hL, ei, hM, hN, ci, hO, ej, hP, hQ, ek, bm int32
	var hR, hS, hT, hU, hV, hW, hX, el, hY, hZ, h0, cj, h1, em, bn, h2 int32
	var h3, bo, h4, V, K, L, W, aQ, en, eo, ck, cl, cm, cn, h5, h6 int32
	var co, h7, F, cp, cq, ep, eq, er, aR, h8, aS, h9, es, et, Y, eu int32
	var ev, ia, ew, ex, ey, aT, ez, cr, eA, eB, ib, ic, bp, bq, cs, ct int32
	var cu, cv, cw, id, ie, ig, ih, ii, ij, cx, ik, il, im, br, cy, cz int32
	var in, io, ip, iq, ir, is, it, cA, iu, eC, iv, iw, cB, ix, eD, iy int32
	var iz, eE, eF, iA, iB, iC, iD, iE, iF, cC, iG, iH, iI, iJ, iK, ab int32
	var eG, ac, ad, ae, af, ag, iL, iM, aU, iN, eH, iO, iP, iQ, bs, iR int32
	var eI, bt, iS, cD, iT, iU, iV, iW, iX, eJ, iY, iZ, eK, eL, i0, i1 int32
	var i2, i3, i4, i5, i6, eM, i7, i8, cE, eN, cF, cG, i9, eO, ja, jb int32
	var jc, jd, je, jf, jg, jh, eP, ji, jj, jk, jl, jm, jn, bu, jo, jp int32
	var jq, d, eQ, ah, eR, N, Z, O, P, Q, R, S, bv, cH, jr, js int32
	var jt, x, ju, bw, jv, jw, jx, bx, jy, eS, eT, jz, eU, jA, aC, aD int32
	var jB, jC, eV, cI, cJ, eW, by, jD, eX, jE, eY, eZ, jF, bz, bA, bB int32
	var jG, jH, jI, jJ, jK, jL, cK, jM, jN, jO, bC, cL, cM, jP, jQ, jR int32
	var jS, jT, jU, jV, jW, e0, e1, jX, jY, e2, jZ, j0, j1, j2, j3, j4 int32
	var j5, cN, j6, j7, j8, e3, j9, cO, ka, cP, cQ, bD, kb, cR, kc, kd int32
	var ke, kf, kg, bE, kh, ki, kj, kk, bF, cS, e4, e5, kl, km, kn, ko int32
	var kp, kq, kr, e6, ks, kt, ku, cT, cU, kv, e7, kw, kx, e8, ky, kz int32
	var kA, kB, kC, kD, kE, bG, kF, kG, kH, e9, kI, ai, kJ, fa, kK, kL int32
	var fb, kM, bH, bI, kN, kO, kP, fc, kQ, fd, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, kR, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, kS, kT, c8, kU, kV, kW, h, i, j, k, l int32
	var n, o, p, q, r, s, t, u, v, kX, kY, kZ, k0, k1, k2, A int32
	var k3, k4, k5 int32
	var fe, k6 int64
	y = 0
	ff = m.G1
	if ff == 2 {
		goto l
	}
	c = l0
	c9 = y
	aV = y
	aE = y
	aF = y
	da = y
	aG = y
	aH = y
	bJ = y
	aI = y
	aJ = y
	aK = y
	aL = y
	aM = y
m:
	fy = m.G1
	if fy == 2 {
		goto n
	}
	e = y
o:
	fF = m.G1
	if fF == 0 {
		goto p
	}
	bK = c9
	w = da
q:
	fI = m.G1
	if fI == 0 {
		goto r
	}
	bL = bK
	aW = bJ
s:
	fL = m.G1
	if aW != 0 {
		goto t
	}
	de = 1
u:
	bM = 0
	fM = m.G1
	if base.B2i32(fM == bM)|base.B2i32(e == bM) != 0 {
		goto v
	}
	df = bM
w:
	if df != 0 {
		goto x
	}
	B = aW
y:
	gn = m.G1
	if gn == 0 {
		goto z
	}
	bT = bL
	a0 = aV
A:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
C:
	gs = m.G1
	if gs == 0 {
		goto D
	}
	C = aI
	D = aJ
	E = aK
	G = aL
	H = aM
E:
	dr = bT
	ds = a0
	bU = aE
	bV = aF
	bW = aG
	bX = aH
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = m.G1
	if gt == 0 {
		goto G
	}
	bY = dr
	a1 = ds
H:
	gu = m.G1
	if gu == 0 {
		goto I
	}
	du = bX
J:
	I = bY
	dv = a1
	dw = bU
	a2 = bV
	aa = bW
	T = du
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = m.G1
	if gw == 0 {
		goto L
	}
	X = dv
	a3 = dw
M:
	gx = m.G1
	if gx == 0 {
		goto N
	}
	J = a3
O:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(e == 2) != 0 {
		goto P
	}
	a6 = a2
Q:
	gC = m.G1
	if gC == 0 {
		goto R
	}
	dK = a6
S:
	b0 = X
	dL = dK
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = m.G1
	if gD == 0 {
		goto U
	}
	aN = b0
	b1 = dL
V:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(e == 3) != 0 {
		goto W
	}
	a8 = b1
X:
	gI = m.G1
	if gI == 0 {
		goto Y
	}
	dO = a8
Z:
	b2 = aN
	dP = dO
aa:
	gJ = m.G1
	if gJ != 0 {
		goto ab
	}
	dQ = J - b2
	*(*int32)(unsafe.Add(a, uint32(w))) = dQ
	gK = *(*int32)(unsafe.Add(a, uint32(D)))
	gL = *(*int32)(unsafe.Add(a, uint32(C)))
	dR = dQ
	dS = gK
	dT = gL
ac:
	b3 = dR
	dU = dP
	dV = aa
	b4 = dS
	a9 = dT
ad:
	gM = m.G1
	if gM == 0 {
		goto ae
	}
	dZ = I
	d0 = a9
	d1 = b3
	d2 = dU
	d3 = dV
	d4 = b4
af:
	b9 = dZ
	ca = d0
	ay = d1
	az = d2
	aA = d3
	aB = d4
ag:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(e == 4) != 0 {
		goto ah
	}
	U = ca
ai:
	gT = m.G1
	if gT == 0 {
		goto aj
	}
	cb = b9
ak:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(e == 5) != 0 {
		goto al
	}
am:
	hn = m.G1
	if hn == 0 {
		goto an
	}
	d9 = cb
	ea = U
	bc = ay
	bd = az
	be = aA
	bf = aB
	bg = B
	bh = C
	bi = D
	bj = E
	f = G
	g = H
ao:
	ho = m.G1
	if ho == 0 {
		goto ap
	}
	cd = d9
	aP = ea
aq:
	hq = m.G1
	if aP != 0 {
		goto ar
	}
	ec = 1
as:
	if ec != 0 {
		goto at
	}
	bn = aP
au:
	h2 = m.G1
	if h2 == 0 {
		goto av
	}
	bo = cd
aw:
	h4 = m.G1
	if h4 == 0 {
		goto ax
	}
	V = bd
	K = bf
	L = bh
	W = bj
ay:
	aQ = c
	en = bo
	eo = bn
	ck = bc
	cl = be
	cm = bg
	cn = bi
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h5 = m.G1
	if h5 == 0 {
		goto aA
	}
	co = en
aB:
	h7 = m.G1
	if h7 == 0 {
		goto aC
	}
	bp = aQ
	bq = co
	cs = eo
	ct = ck
	cu = cl
	cv = cm
	cw = cn
aD:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(e == 7) != 0 {
		goto aE
	}
aF:
	iK = m.G1
	if iK == 0 {
		goto aG
	}
	ab = bp
	eG = bq
	ac = cs
	ad = ct
	ae = cu
	af = cv
	ag = cw
aH:
	iL = m.G1
	if iL == 0 {
		goto aI
	}
	aU = eG
aJ:
	iN = m.G1
	if aU != 0 {
		goto aK
	}
	eH = 1
aL:
	if eH != 0 {
		goto aM
	}
	bt = aU
aN:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(e == 9) != 0 {
		goto aO
	}
aP:
	jm = m.G1
	if jm == 0 {
		goto aQ
	}
	bu = ab
aR:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(e == 10) != 0 {
		goto aS
	}
aT:
	jq = m.G1
	if jq == 0 {
		goto aU
	}
	d = bu
	eQ = bt
	ah = ac
	eR = ad
	N = V
	Z = ae
	O = K
	P = af
	Q = L
	R = ag
	S = W
aV:
	bv = eQ
	cH = eR
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(e == 11) != 0 {
		goto aX
	}
	x = cH
aY:
	ju = m.G1
	if ju == 0 {
		goto aZ
	}
	bw = bv
a0:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(e == 12) != 0 {
		goto a1
	}
	bx = bw
a2:
	jy = m.G1
	if jy == 0 {
		goto a3
	}
	eT = bx
a4:
	jz = m.G1
	if jz == 0 {
		goto a5
	}
	aC = eT
	aD = ah
a6:
	jB = m.G1
	if jB == 0 {
		goto a7
	}
	bz = aC
	bA = aD
	bB = Z
a8:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(e == 13) != 0 {
		goto a9
	}
	cO = bz
ba:
	ka = m.G1
	if ka == 0 {
		goto bb
	}
bc:
	cP = cO
	cQ = bA
	bD = bB
bd:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(e == 14) != 0 {
		goto be
	}
	ai = cQ
bf:
	kJ = m.G1
	if kJ == 0 {
		goto bg
	}
	bH = cP
	bI = x
bh:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(e == 15) != 0 {
		goto bi
	}
bj:
	kP = m.G1
	if kP == 0 {
		goto bk
	}
	fd = d
bl:
	aj = fd
	ak = bH
	al = ai
	am = bI
	an = N
	ao = bD
	ap = O
	aq = P
	ar = Q
	as = R
	at = S
	au = f
	av = g
b:
	kR = m.G1
	if kR == 0 {
		goto bm
	}
	cV = aj
	cW = ak
	cX = al
	cY = am
	cZ = an
	c0 = ao
	c1 = ap
	c2 = aq
	c3 = ar
	c4 = as
	c5 = at
	c6 = au
	c7 = av
g:
	kS = m.G1
	if kS == 0 {
		goto bn
	}
	c8 = cV
bo:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(e == 16) != 0 {
		goto bp
	}
bq:
	kW = m.G1
	if kW == 0 {
		goto br
	}
	m.StepsLeft = b
	return
l:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 56
	fj = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(z)))
	fl = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(z)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(z)+24))
	fp = *(*int32)(unsafe.Add(a, uint32(z)+28))
	fq = *(*int32)(unsafe.Add(a, uint32(z)+32))
	fr = *(*int32)(unsafe.Add(a, uint32(z)+36))
	fs = *(*int32)(unsafe.Add(a, uint32(z)+40))
	ft = *(*int32)(unsafe.Add(a, uint32(z)+44))
	fu = *(*int32)(unsafe.Add(a, uint32(z)+48))
	fv = *(*int32)(unsafe.Add(a, uint32(z)+52))
	fw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = fk
	c9 = fw
	aV = fx
	aE = fl
	aF = fn
	da = fm
	aG = fo
	aH = fp
	bJ = fq
	aI = fr
	aJ = fs
	aK = ft
	aL = fu
	aM = fv
	goto m
a:
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = v
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 4
	k2 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = u
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 56
	m.StepsLeft = b
	return
n:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	e = fE
	goto o
p:
	fG = m.G0
	db = fG - 16
	m.G0 = db
	fH = *(*int32)(unsafe.Add(a, uint32(c+72)))
	bK = fH
	w = db
	goto q
r:
	if bK == 0 {
		goto bs
	}
bt:
	dd = c + 68
	fK = *(*int32)(unsafe.Add(a, uint32(dd)))
	bL = dd
	aW = fK
	goto s
bs:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	fJ = base.B2i32(dc&16 == 0)
	if dc&16 == 0 {
		d9 = fJ
		ea = aV
		bc = aE
		bd = aF
		be = aG
		bf = aH
		bg = bJ
		bh = aI
		bi = aJ
		bj = aK
		f = aL
		g = aM
		goto ao
	}
	goto bt
t:
	de = fL
	goto u
v:
	df = de
	goto w
x:
	bN = 0
	fN = m.G1
	if fN == 2 {
		goto bu
	}
	dh = bN
	di = bN
bv:
	fU = m.G1
	if fU == 2 {
		goto bw
	}
	dj = bN
bx:
	f1 = m.G1
	if f1 == 0 {
		goto by
	}
	aX = di
bz:
	f3 = m.G1
	if f3 == 0 {
		goto bA
	}
	bQ = dh
	aY = aX
bB:
	f6 = m.G1
	dl = 0
	if base.B2i32(f6 == dl)|base.B2i32(dj == dl) != 0 {
		goto bC
	}
	bR = bQ
bD:
	f9 = m.G1
	if f9 == 0 {
		goto bE
	}
	dn = aY
bF:
	aZ = dn
c:
	gc = m.G1
	if gc == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	gm = m.G1
	if gm == 1 {
		h = c
		i = bL
		j = aV
		k = aE
		l = aF
		n = aG
		o = aH
		p = aW
		q = aI
		r = aJ
		s = aK
		t = aL
		u = aM
		v = 0
		goto a
	}
	B = bS
	goto y
bu:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 8
	fR = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(dg)))
	fT = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	dh = fT
	di = fS
	goto bv
bH:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = 0
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(do))) = aY
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = bQ
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 8
	bS = 0
	goto d
bw:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	dj = f0
	goto bx
by:
	f2 = *(*int32)(unsafe.Add(a, _consts[87]))
	aX = f2
	goto bz
bA:
	if aX != 0 {
		aZ = aX
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, _consts[88]))
	if !(0 <= bO) {
		bQ = bO
		aY = 0
		goto bB
	}
	dk = bO & 16777215
	f4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if dk < f4 {
		goto bI
	}
	bP = 0
bJ:
	*(*int32)(unsafe.Add(a, _consts[87])) = bP
	bS = bP
	goto d
bI:
	f5 = *(*int32)(unsafe.Add(a, uint32(dk<<4)+uint32(_consts[1])))
	bP = f5
	goto bJ
bC:
	m.StepsLeft = b - 1
	f7 = Fn4662(m)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		goto bH
	}
	bR = f7
	goto bD
bE:
	if bR < 0 {
		aZ = aY
		goto c
	}
	dm = bR & 16777215
	ga = *(*int32)(unsafe.Add(a, _consts[0]))
	if ga <= dm {
		aZ = 0
		goto c
	}
	gb = *(*int32)(unsafe.Add(a, uint32(dm<<4)+uint32(_consts[1])))
	dn = gb
	goto bF
bG:
	bS = aZ
	goto d
z:
	dp = B + 12
	gp = *(*int32)(unsafe.Add(a, uint32(dp)))
	bT = dp
	a0 = gp
	goto A
B:
	m.StepsLeft = b - 1
	Fn6341(m, c, 0)
	a = m.M
	b = m.StepsLeft
	dq = 1
	gr = m.G1
	if gr == dq {
		h = c
		i = bT
		j = a0
		k = aE
		l = aF
		n = aG
		o = aH
		p = B
		q = aI
		r = aJ
		s = aK
		t = aL
		u = aM
		v = dq
		goto a
	}
	goto C
D:
	C = c + 96
	D = c + 92
	E = c + 88
	G = base.B2i32(a0 != 1)
	H = c + 100
	goto E
G:
	dt = *(*int32)(unsafe.Add(a, uint32(C)))
	bY = dt
	a1 = base.B2i32(dt == 0)
	goto H
I:
	if a1 != 0 {
		b9 = bY
		ca = a1
		ay = bU
		az = bV
		aA = bW
		aB = bX
		goto ag
	}
	gv = *(*int32)(unsafe.Add(a, uint32(D)))
	du = gv
	goto J
L:
	dx = *(*int32)(unsafe.Add(a, uint32(E)))
	X = T + dx
	a3 = dx
	goto M
N:
	if G != 0 {
		J = I + X
		goto O
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if gy != 10 {
		aj = c
		ak = I
		al = X
		am = a3
		an = a2
		ao = aa
		ap = T
		aq = B
		ar = C
		as = D
		at = E
		au = G
		av = H
		goto b
	}
	dy = 1
	dz = a3 + T
	a4 = I - dy
	bZ = dz + dy
	dA = dz
	dB = aa
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	dC = 0
	if a4 == dC {
		dG = dA
		dH = dB
		dI = dC
		goto bL
	}
	dD = 1
	dE = a4 - dD
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	dF = base.B2i32(a5 == 10)
	if a5 == 10 {
		a4 = dE
		bZ = bZ + dD
		dA = dF
		dB = a5
		goto bK
	}
	dG = dF
	dH = a5
	dI = dE + 1
bL:
	b3 = dI
	dU = dG
	dV = dH
	b4 = T
	a9 = I
	goto ad
P:
	m.StepsLeft = b - 1
	gA = Fn4653(m, X, J, w, B)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		h = c
		i = I
		j = X
		k = J
		l = a2
		n = aa
		o = T
		p = B
		q = C
		r = D
		s = E
		t = G
		u = H
		v = 2
		goto a
	}
	a6 = gA
	goto Q
R:
	dJ = base.B2i32(a6 != 10)
	if a6 != 10 {
		aj = c
		ak = I
		al = X
		am = J
		an = dJ
		ao = aa
		ap = T
		aq = B
		ar = C
		as = D
		at = E
		au = G
		av = H
		goto b
	}
	dK = dJ
	goto S
U:
	gE = *(*int32)(unsafe.Add(a, uint32(w)))
	a7 = gE + b0
	dM = base.B2i32(uint32(J) <= uint32(a7))
	if uint32(J) <= uint32(a7) {
		b2 = a7
		dP = dM
		goto aa
	}
	aN = a7
	b1 = dM
	goto V
W:
	m.StepsLeft = b - 1
	gG = Fn4653(m, aN, J, w, B)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		h = c
		i = I
		j = aN
		k = J
		l = b1
		n = aa
		o = T
		p = B
		q = C
		r = D
		s = E
		t = G
		u = H
		v = 3
		goto a
	}
	a8 = gG
	goto X
Y:
	dN = base.B2i32(a8 == 10)
	if a8 == 10 {
		b0 = aN
		dL = dN
		goto T
	}
	dO = dN
	goto Z
ab:
	dR = J
	dS = T
	dT = b2
	goto ac
ae:
	aO = I - b3
	aw = a9 - aO
	*(*int32)(unsafe.Add(a, uint32(C))) = aw
	ax = aO + b4
	*(*int32)(unsafe.Add(a, uint32(D))) = ax
	b5 = 0
	ba = base.B2i32(a9 == aO)
	if ba == b5 {
		goto bM
	}
	dX = b5
	dY = ba
bN:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	bb = dX
	b7 = dY
	b8 = b5
bO:
	if bb != 0 {
		I = bb
		dv = b7
		dw = aO
		a2 = aw
		aa = ax
		T = b8
		goto K
	}
	dZ = bb
	d0 = b7
	d1 = aO
	d2 = aw
	d3 = ax
	d4 = b8
	goto af
bM:
	gN = *(*int32)(unsafe.Add(a, uint32(H)))
	gO = base.I32_div_s(gN, int32(2))
	if ax <= gO {
		goto bP
	}
	if aw != 0 {
		goto bQ
	}
	dW = ba
bR:
	gP = *(*int32)(unsafe.Add(a, uint32(C)))
	dX = gP
	dY = dW
	goto bN
bP:
	bb = aw
	b7 = ba
	b8 = ax
	goto bO
bQ:
	b6 = *(*int32)(unsafe.Add(a, uint32(E)))
	base.MemoryCopy(m, b6, ax+b6, aw)
	dW = b6
	goto bR
ah:
	m.StepsLeft = b - 1
	gR = Fn6328(m, c, 262144)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		h = c
		i = b9
		j = ca
		k = ay
		l = az
		n = aA
		o = aB
		p = B
		q = C
		r = D
		s = E
		t = G
		u = H
		v = 4
		goto a
	}
	U = gR
	goto ai
aj:
	d5 = base.B2i32(U&-5 != 2)
	if d5 != 0 {
		cb = d5
		goto ak
	}
	d6 = base.B2i32(U != 2)
	if U != 2 {
		dr = d6
		ds = U
		bU = ay
		bV = az
		bW = aA
		bX = aB
		goto F
	}
	aj = c
	ak = d6
	al = U
	am = ay
	an = az
	ao = aA
	ap = aB
	aq = B
	ar = C
	as = D
	at = E
	au = G
	av = H
	goto b
al:
	gV = m.G1
	if gV == 2 {
		goto bS
	}
	cc = U
bT:
	g2 = m.G1
	g3 = m.G1
	if g3 == 2 {
		goto bU
	}
	d7 = 0
bV:
	if base.B2i32(g2 == 0)|base.B2i32(d7 == 0) != 0 {
		goto bW
	}
bX:
	hb = m.G1
	if hb == 0 {
		goto bY
	}
bZ:
	hm = m.G1
	if hm == 1 {
		h = c
		i = cb
		j = U
		k = ay
		l = az
		n = aA
		o = aB
		p = B
		q = C
		r = D
		s = E
		t = G
		u = H
		v = 5
		goto a
	}
	goto am
bS:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	cc = g1
	goto bT
b0:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = 0
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	d8 = 4
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + d8
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = cc
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + d8
	goto bZ
bU:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	d7 = g9
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn5281(m, cc, 6, 10)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		goto b0
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	eb = c + 68
	hp = *(*int32)(unsafe.Add(a, uint32(eb)))
	cd = eb
	aP = hp
	goto aq
ar:
	ec = hq
	goto as
at:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(e == 6) != 0 {
		goto b1
	}
	em = aP
b2:
	bn = em
	goto au
b1:
	ce = 0
	hs = m.G1
	if hs == 2 {
		goto b3
	}
	ee = ce
	ef = ce
b4:
	hz = m.G1
	if hz == 2 {
		goto b5
	}
	eg = ce
b6:
	hG = m.G1
	if hG == 0 {
		goto b7
	}
	bk = ef
b8:
	hI = m.G1
	if hI == 0 {
		goto b9
	}
	ch = ee
	bl = bk
ca:
	hL = m.G1
	ei = 0
	if base.B2i32(hL == ei)|base.B2i32(eg == ei) != 0 {
		goto cb
	}
	ci = ch
cc:
	hO = m.G1
	if hO == 0 {
		goto cd
	}
	ek = bl
ce:
	bm = ek
e:
	hR = m.G1
	if hR == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h1 = m.G1
	if h1 == 1 {
		h = c
		i = cd
		j = aP
		k = bc
		l = bd
		n = be
		o = bf
		p = bg
		q = bh
		r = bi
		s = bj
		t = f
		u = g
		v = 6
		goto a
	}
	em = cj
	goto b2
b3:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 8
	hw = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(hw)))
	hx = *(*int32)(unsafe.Add(a, uint32(ed)))
	hy = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	ee = hy
	ef = hx
	goto b4
cg:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = 0
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(el))) = bl
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = ch
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 8
	cj = 0
	goto f
b5:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	eg = hF
	goto b6
b7:
	hH = *(*int32)(unsafe.Add(a, _consts[87]))
	bk = hH
	goto b8
b9:
	if bk != 0 {
		bm = bk
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, _consts[88]))
	if !(0 <= cf) {
		ch = cf
		bl = 0
		goto ca
	}
	eh = cf & 16777215
	hJ = *(*int32)(unsafe.Add(a, _consts[0]))
	if eh < hJ {
		goto ch
	}
	cg = 0
ci:
	*(*int32)(unsafe.Add(a, _consts[87])) = cg
	cj = cg
	goto f
ch:
	hK = *(*int32)(unsafe.Add(a, uint32(eh<<4)+uint32(_consts[1])))
	cg = hK
	goto ci
cb:
	m.StepsLeft = b - 1
	hM = Fn4662(m)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		goto cg
	}
	ci = hM
	goto cc
cd:
	if ci < 0 {
		bm = bl
		goto e
	}
	ej = ci & 16777215
	hP = *(*int32)(unsafe.Add(a, _consts[0]))
	if hP <= ej {
		bm = 0
		goto e
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(ej<<4)+uint32(_consts[1])))
	ek = hQ
	goto ce
cf:
	cj = bm
	goto f
av:
	h3 = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	bo = base.B2i32(h3 != 1)
	goto aw
ax:
	if bo != 0 {
		d = c
		eQ = bo
		ah = bn
		eR = bc
		N = bd
		Z = be
		O = bf
		P = bg
		Q = bh
		R = bi
		S = bj
		goto aV
	}
	V = c + 48
	K = c + 52
	L = c + 56
	W = c + 8
	goto ay
aA:
	h6 = *(*int32)(unsafe.Add(a, uint32(L)))
	co = h6
	goto aB
aC:
	F = co
	cp = ck
	cq = cl
	ep = cm
	eq = cn
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = base.B2i32(F == 0)
	if F == 0 {
		ab = aQ
		eG = F
		ac = er
		ad = cp
		ae = cq
		af = ep
		ag = eq
		goto aH
	}
	aR = *(*int32)(unsafe.Add(a, uint32(K)))
	h8 = *(*int32)(unsafe.Add(a, uint32(V)))
	aS = aR + h8
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if h9 != 10 {
		aj = aQ
		ak = F
		al = er
		am = cp
		an = V
		ao = cq
		ap = K
		aq = aS
		ar = L
		as = aR
		at = W
		au = f
		av = g
		goto b
	}
	es = 1024
	if uint32(es) <= uint32(F) {
		goto ck
	}
	et = F
cl:
	Y = 1
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = base.B2i32(et == Y)
	if eu == 0 {
		goto cn
	}
	ew = eu
co:
	ex = 0
	ey = base.B2i32(F <= ex)
	if ey == ex {
		goto cp
	}
	eA = ew
	eB = ey
cq:
	ib = *(*int32)(unsafe.Add(a, _consts[89]))
	ic = *(*int32)(unsafe.Add(a, uint32(aQ+24)))
	bp = ic
	bq = ib
	cs = Y
	ct = eA
	cu = eB
	cv = aS
	cw = aR
	goto aD
ck:
	et = es
	goto cl
cn:
	ev = Y + 1
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(Y+aS))))
	if ia == 10 {
		Y = ev
		goto cm
	}
	ew = ev
	goto co
cp:
	if F < Y {
		goto cr
	}
	aT = Y
cs:
	ez = F - aT
	*(*int32)(unsafe.Add(a, uint32(L))) = ez
	cr = aT + aR
	*(*int32)(unsafe.Add(a, uint32(K))) = cr
	if Y != 0 {
		F = ez
		cp = aT
		cq = cr
		ep = aS
		eq = aR
		goto cj
	}
	eA = aT
	eB = cr
	goto cq
cr:
	aT = F
	goto cs
aE:
	ie = m.G1
	if ie == 2 {
		goto ct
	}
	br = 25171942
	cy = bq
	cz = bp
cu:
	in = m.G1
	if in == 2 {
		goto cv
	}
	cA = 0
cw:
	iu = m.G1
	eC = 0
	if base.B2i32(iu == eC)|base.B2i32(cA == eC) != 0 {
		goto cx
	}
	cB = br
cy:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(cA == 1) != 0 {
		goto cz
	}
cA:
	iz = m.G1
	if iz == 0 {
		goto cB
	}
cC:
	iJ = m.G1
	if iJ == 1 {
		h = bp
		i = bq
		j = cs
		k = ct
		l = V
		n = cu
		o = K
		p = cv
		q = L
		r = cw
		s = W
		t = f
		u = g
		v = 7
		goto a
	}
	goto aF
ct:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 12
	ij = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(ij)))
	ik = *(*int32)(unsafe.Add(a, uint32(cx)))
	il = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	im = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	br = ik
	cy = il
	cz = im
	goto cu
h:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = eF
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = eE
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = cz
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 12
	goto cC
cv:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 4
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	cA = it
	goto cw
cx:
	m.StepsLeft = b - 1
	iv = Fn5219(m, br, cy, cz)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		eE = br
		eF = 0
		goto h
	}
	cB = iv
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn5257(m, cB)
	a = m.M
	b = m.StepsLeft
	eD = 1
	iy = m.G1
	if iy == eD {
		eE = cB
		eF = eD
		goto h
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	iM = *(*int32)(unsafe.Add(a, uint32(W)))
	aU = base.B2i32(iM < 0)
	goto aJ
aK:
	eH = iN
	goto aL
aM:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(e == 8) != 0 {
		goto cD
	}
	bs = aU
cE:
	iR = m.G1
	if iR == 0 {
		goto cF
	}
	bt = bs
	goto aN
cD:
	m.StepsLeft = b - 1
	iP = Fn6327(m, ab)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		h = ab
		i = aU
		j = ac
		k = ad
		l = V
		n = ae
		o = K
		p = af
		q = L
		r = ag
		s = W
		t = f
		u = g
		v = 8
		goto a
	}
	bs = iP
	goto cE
cF:
	eI = base.B2i32(bs == 0)
	if bs == 0 {
		aQ = ab
		en = eI
		eo = ac
		ck = ad
		cl = ae
		cm = af
		cn = ag
		goto az
	}
	aj = ab
	ak = eI
	al = ac
	am = ad
	an = V
	ao = ae
	ap = K
	aq = af
	ar = L
	as = ag
	at = W
	au = f
	av = g
	goto b
aO:
	cD = 0
	iT = m.G1
	if iT == 2 {
		goto cG
	}
	eK = cD
	eL = cD
cH:
	i0 = m.G1
	if i0 == 2 {
		goto cI
	}
	eM = cD
cJ:
	i7 = m.G1
	if i7 == 0 {
		goto cK
	}
	cF = eK
	cG = eL
cL:
	i9 = m.G1
	eO = 0
	if base.B2i32(i9 == eO)|base.B2i32(eM == eO) != 0 {
		goto cM
	}
cN:
	jb = m.G1
	if jb == 0 {
		goto cO
	}
i:
	jl = m.G1
	if jl == 1 {
		h = ab
		i = bt
		j = ac
		k = ad
		l = V
		n = ae
		o = K
		p = af
		q = L
		r = ag
		s = W
		t = f
		u = g
		v = 9
		goto a
	}
	goto aP
cG:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 8
	iX = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(iX)))
	iY = *(*int32)(unsafe.Add(a, uint32(eJ)))
	iZ = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	eK = iZ
	eL = iY
	goto cH
cP:
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = 0
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 4
	jh = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = cG
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = cF
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 8
	goto i
cI:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 4
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	eM = i6
	goto cJ
cK:
	i8 = m.G0
	cE = i8 - 16
	m.G0 = cE
	m.StepsLeft = b - 1
	eN = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = eN
	cF = eN
	cG = cE
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn10196(m, cF)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		goto cP
	}
	goto cN
cO:
	m.G0 = cG + 16
	goto i
aQ:
	jn = *(*int32)(unsafe.Add(a, _consts[90]))
	bu = jn
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5083(m, bu, 27754704, 0)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		h = bu
		i = bt
		j = ac
		k = ad
		l = V
		n = ae
		o = K
		p = af
		q = L
		r = ag
		s = W
		t = f
		u = g
		v = 10
		goto a
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.StepsLeft = b - 1
	js = Fn6342(m, d, ah, w)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		h = d
		i = bv
		j = ah
		k = cH
		l = N
		n = Z
		o = O
		p = P
		q = Q
		r = R
		s = S
		t = f
		u = g
		v = 11
		goto a
	}
	x = js
	goto aY
aZ:
	if x <= 0 {
		aj = d
		ak = bv
		al = ah
		am = x
		an = N
		ao = Z
		ap = O
		aq = P
		ar = Q
		as = R
		at = S
		au = f
		av = g
		goto b
	}
	bw = x + w
	goto a0
a1:
	m.StepsLeft = b - 1
	jw = Fn4653(m, w, bw, 0, ah)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		h = d
		i = bw
		j = ah
		k = x
		l = N
		n = Z
		o = O
		p = P
		q = Q
		r = R
		s = S
		t = f
		u = g
		v = 12
		goto a
	}
	bx = jw
	goto a2
a3:
	eS = base.B2i32(bx == 10)
	if bx == 10 {
		bv = eS
		cH = x
		goto aW
	}
	eT = eS
	goto a4
a5:
	eU = *(*int32)(unsafe.Add(a, uint32(d+60)))
	jA = *(*int32)(unsafe.Add(a, uint32(d+56)))
	aC = base.B2i32(x <= eU-jA)
	aD = eU
	goto a6
a7:
	if aC != 0 {
		cP = aC
		cQ = aD
		bD = Z
		goto bd
	}
	if x^2147483647 < aD {
		cV = d
		cW = aC
		cX = aD
		cY = x
		cZ = N
		c0 = Z
		c1 = O
		c2 = P
		c3 = Q
		c4 = R
		c5 = S
		c6 = f
		c7 = g
		goto g
	}
	jC = *(*int32)(unsafe.Add(a, _consts[86]))
	fe = *(*int64)(unsafe.Add(a, uint32(jC+192)))
	eV = d + 152
	k6 = *(*int64)(unsafe.Add(a, uint32(eV)))
	if fe != k6 {
		goto cQ
	}
cR:
	cJ = d + 132
	eW = cJ
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(eW)))
	if cJ != by {
		goto cT
	}
cU:
	if by != cJ {
		cV = d
		cW = aC
		cX = aD
		cY = x
		cZ = N
		c0 = Z
		c1 = O
		c2 = P
		c3 = Q
		c4 = R
		c5 = S
		c6 = f
		c7 = g
		goto g
	}
	eX = d + 60
	jE = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = x + jE
	*(*int32)(unsafe.Add(a, uint32(eX))) = eY
	eZ = d + 48
	jF = *(*int32)(unsafe.Add(a, uint32(eZ)))
	bz = jF
	bA = eZ
	bB = eY
	goto a8
cQ:
	*(*int64)(unsafe.Add(a, uint32(eV))) = fe
	cI = d + 132
	*(*int32)(unsafe.Add(a, uint32(d+136))) = cI
	*(*int32)(unsafe.Add(a, uint32(cI))) = cI
	goto cR
cT:
	jD = *(*int32)(unsafe.Add(a, uint32(by+16)))
	if jD == 2 {
		eW = by
		goto cS
	}
	goto cU
a9:
	jH = m.G1
	if jH == 2 {
		goto cV
	}
	bC = bz
	cL = bB
	cM = 1
cW:
	jP = m.G1
	jQ = m.G1
	if jQ == 2 {
		goto cX
	}
	e0 = 0
cY:
	if base.B2i32(jP == 0)|base.B2i32(e0 == 0) != 0 {
		goto cZ
	}
	e2 = bC
c0:
	jZ = m.G1
	if jZ == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j9 = m.G1
	if j9 == 1 {
		h = d
		i = bz
		j = bA
		k = x
		l = N
		n = bB
		o = O
		p = P
		q = Q
		r = R
		s = S
		t = f
		u = g
		v = 13
		goto a
	}
	cO = e3
	goto ba
cV:
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK - 12
	jL = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(jL)))
	jM = *(*int32)(unsafe.Add(a, uint32(cK)))
	jN = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	bC = jM
	cL = jN
	cM = jO
	goto cW
c2:
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = e1
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 4
	j5 = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = bC
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = cM
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 12
	e3 = 0
	goto j
cX:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 4
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	e0 = jW
	goto cY
cZ:
	e1 = 0
	m.StepsLeft = b - 1
	jX = Fn5845(m, bC, cL, cM, e1)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		goto c2
	}
	e2 = jX
	goto c0
c1:
	e3 = e2
	goto j
bb:
	*(*int32)(unsafe.Add(a, uint32(bA))) = cO
	goto bc
be:
	cR = 0
	kc = m.G1
	if kc == 2 {
		goto c3
	}
	bF = w
	cS = x
	e4 = cR
	e5 = cR
c4:
	kl = m.G1
	if kl == 2 {
		goto c5
	}
	e6 = cR
c6:
	ks = m.G1
	if ks == 0 {
		goto c7
	}
	cT = e4
	cU = e5
c8:
	kv = m.G1
	e7 = 0
	if base.B2i32(kv == e7)|base.B2i32(e6 == e7) != 0 {
		goto c9
	}
	e8 = bF
da:
	ky = m.G1
	if ky == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	kI = m.G1
	if kI == 1 {
		h = d
		i = cP
		j = cQ
		k = x
		l = N
		n = bD
		o = O
		p = P
		q = Q
		r = R
		s = S
		t = f
		u = g
		v = 14
		goto a
	}
	ai = e9
	goto bf
c3:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 16
	kg = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(bE)))
	ki = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	kk = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = kh
	cS = ki
	e4 = kk
	e5 = kj
	goto c4
dc:
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = 0
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 4
	kE = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = cT
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 16
	e9 = 0
	goto k
c5:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	e6 = kr
	goto c6
c7:
	kt = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	ku = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	cT = kt
	cU = ku
	goto c8
c9:
	m.StepsLeft = b - 1
	kw = Fn9524(m, cT, bF, cS, cU)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		goto dc
	}
	e8 = kw
	goto da
db:
	e9 = e8
	goto k
bg:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ai
	fa = ai + 16
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	if kK&32 != 0 {
		goto dd
	}
	fb = fa
de:
	kM = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	bH = kM
	bI = fb
	goto bh
dd:
	kL = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = kL
	goto de
bi:
	m.StepsLeft = b - 1
	Fn6347(m, bI, bH, d)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		h = d
		i = bH
		j = ai
		k = bI
		l = N
		n = bD
		o = O
		p = P
		q = Q
		r = R
		s = S
		t = f
		u = g
		v = 15
		goto a
	}
	goto bj
bk:
	fc = w + 12
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = fc
	kQ = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = kQ
	goto bl
bm:
	m.G0 = w + 16
	m.StepsLeft = b
	return
bn:
	kT = *(*int32)(unsafe.Add(a, _consts[90]))
	c8 = kT
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn5083(m, c8, 25291544, 0)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		h = c8
		i = cW
		j = cX
		k = cY
		l = cZ
		n = c0
		o = c1
		p = c2
		q = c3
		r = c4
		s = c5
		t = c6
		u = c7
		v = 16
		goto a
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h7 = *(*int32)(unsafe.Add(a, _consts[46]))
	bd = h7
	goto bD
bE:
	ex = 0
	m.StepsLeft = b - 1
	Fn5083(m, bd, 25357308, ex)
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
	ey = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = ey
	be = ey
	goto bJ
bK:
	ez = 0
	m.StepsLeft = b - 1
	id = Fn5645(m, be, ez, 32794, 1610612736, ez, 16)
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
	Fn5655(m, ag)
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
	ij = Fn5822(m, aF)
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
	iW = *(*int32)(unsafe.Add(a, _consts[46]))
	bp = iW
	goto bZ
b0:
	eN = 0
	m.StepsLeft = b - 1
	Fn5083(m, bp, 25357308, eN)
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
	eO = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = eO
	bq = eO
	goto b5
b6:
	eP = 0
	m.StepsLeft = b - 1
	i2 = Fn5645(m, bq, eP, 32794, 1610612736, eP, 16)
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
	Fn5655(m, ak)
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
	i7 = Fn5822(m, aI)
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
	jI = Fn10885(m, T, 3473, cE, cE)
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
	jO = Fn7642(m, T)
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
	j3 = Fn6608(m, bt, d, bu)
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
	Fn10611(m, F)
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
	ke = Fn9585(m, F, ax, bw, bx, by)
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
	ft = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = ft
	cP = ft
	cQ = cO
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn10196(m, cP)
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
	k9 = *(*int32)(unsafe.Add(a, _consts[46]))
	c7 = k9
	c8 = bE
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn5083(m, c7, 25350481, c8)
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
	lF = *(*int32)(unsafe.Add(a, _consts[46]))
	dm = lF
	dn = bG
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn5083(m, dm, 25350481, dn)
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
	l4 = Fn5746(m, 8192, gd)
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
	mp = *(*int32)(unsafe.Add(a, _consts[91]))
	dK = mp
	goto di
dj:
	m.StepsLeft = b - 1
	mr = Fn5659(m, dK, 24, 27869888)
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
	mX = Fn5128(m, aS, 27869888)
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
	if dQ == 27869888 {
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
	Fn5123(m, bP, 27869888)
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
	Fn5124(m, V, 25171224)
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
	gL = Fn11144(m)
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
	if dX == 27869888 {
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
	Fn5123(m, bV, 27869888)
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
	Fn5124(m, W, 25171224)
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
	oA = Fn10130(m, aZ, 3330, a0)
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
	oF = Fn6609(m, b2)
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
	Fn5847(m, oL, oK)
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
	Fn9584(m, ei, ej)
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
	Fn5847(m, pm, pl)
	a = m.M
	b = m.StepsLeft
B:
	goto A
	goto A
}
func Fn6808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, a8, a9, ba, bb, bc, g, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var b, aj, F, ak, al, am, an, ao, ap, bm, bn, bo, bp, bq, br, bs int32
	var i, bt, bu, aq, ar, U, as, bv, at, V, bw, W, au, av, bx, aw int32
	var ax, ay, k, az, w, X, G, x, d, l, aA, by, H, bz, aB, bA int32
	var bB, aC, bC, bD, aD, aE, bE, aF, aG, aH, u, e, aI, bF, I, bG int32
	var aJ, bH, J, Y, bI, Z, bJ, bK, aK, bL, aL, aM, aN, y, j, aa int32
	var bM, aO, bN, bO, K, z, A, L, bP, bQ, bR, ab, bS, N, ac, aP int32
	var aQ, bT, bU, bV, aR, aS, aT, B, O, C, D, ad, bW, bX, E, bY int32
	var aU, bZ, b0, b1, b2, P, b3, b4, aV, aW, ae, af, ag, b5, b6, Q int32
	var R, b7, b8, aX, b9, ca, cb, cc, cd, aY, ce, cf, S, aZ, cg, ch int32
	var ci, cj, ck, cl, cm, a0, cn, co, T, cp, a1, ah, cq, cr, v, cs int32
	var a2, ct, a3, cu, cv, cw, cx, cy, cz, a4, cA, cB, cC, a5, cD, a6 int32
	var a7, ai, cE, cF, cG, cH, n, o, p, q, r, s, t, cI, cJ, cK int32
	var cL, cM, cN, h, cO, cP, cQ int32
	_, _ = bZ, cF
	f = 0
	a8 = m.G1
	if a8 == 2 {
		goto e
	}
	b = l0
	aj = l1
	F = l2
	ak = f
	al = f
	am = f
	an = f
	ao = f
	ap = f
f:
	bm = m.G1
	if bm == 2 {
		goto g
	}
	i = f
h:
	bt = m.G1
	if bt == 0 {
		goto i
	}
	k = aj
	az = f
	w = ak
	X = al
	G = am
	x = an
	d = ao
	l = ap
	aA = f
j:
	by = m.G1
	if by == 0 {
		goto k
	}
	H = X
l:
	bz = m.G1
	aB = 0
	if base.B2i32(bz == aB)|base.B2i32(i == aB) != 0 {
		goto m
	}
	aC = w
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	aF = aC
	aG = H
	aH = x
p:
	u = aF
	e = aG
	aI = aH
q:
	bF = m.G1
	if bF != 0 {
		goto r
	}
	I = base.B2i32(l == 0)
s:
	bG = m.G1
	if bG == 0 {
		goto t
	}
	J = k
	Y = I
u:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	aK = J
w:
	bL = m.G1
	if bL == 0 {
		goto x
	}
	K = b
	z = aK
	A = u
	L = Y
y:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
	ab = K
A:
	bS = m.G1
	if bS == 0 {
		aV = ab
		aW = z
		ae = A
		af = L
		ag = l
		goto B
	}
	N = ab
	ac = z
	aP = A
	aQ = L
C:
	bT = m.G1
	if bT != 0 {
		goto D
	}
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	bV = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if bV != 0 {
		goto E
	}
	aR = -128
F:
	aS = int32(uint32(bU)>>5) & 64
	aT = aR | ac
G:
	B = N
	O = ac
	C = aP
	D = aS
	ad = aT
H:
	bW = m.G1
	if bW == 0 {
		goto I
	}
	E = ad
J:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
L:
	b1 = m.G1
	if b1 == 0 {
		goto M
	}
	P = O
N:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(i == 4) != 0 {
		goto O
	}
P:
	aV = B
	aW = P
	ae = C
	af = E
	ag = D
B:
	b5 = m.G1
	if b5 == 0 {
		goto Q
	}
	Q = aV
	R = aW
R:
	b7 = m.G1
	if b7|R != 0 {
		goto S
	}
	a7 = 1
	ai = e<<(uint(a7)%32) | a7
T:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 6) != 0 {
		goto U
	}
V:
	cH = m.G1
	if cH == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 36
	bc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b = bd
	aj = be
	F = bf
	ak = bh
	al = bg
	am = bl
	an = bi
	ao = bj
	ap = bk
	goto f
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = t
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = G
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 36
	m.StepsLeft = c
	return 0
g:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	i = bs
	goto h
i:
	bu = m.G0
	aq = bu - 16
	m.G0 = aq
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	U = 0
	as = base.B2i32(b == U) | base.B2i32(b&3 != U)
	if as == U {
		goto X
	}
	at = 1
	V = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(V) <= 5)&(int32(base.Ui32(int32(43))>>(uint(V)%32))&at) == 0 {
		W = b&at | 20
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[92])))
	W = bw
c:
	au = 12
	av = ar + au
	bx = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(bx)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+au)))
	ay = ax & 3
	k = W
	az = base.B2i32(ay == 0)
	w = aw
	X = ax
	G = ar
	x = av
	d = aq
	l = as
	aA = ay
	goto j
X:
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	W = bv & 31
	goto c
k:
	if az != 0 {
		u = w
		e = X
		aI = x
		goto q
	}
	H = 4 - aA
	goto l
m:
	m.StepsLeft = c - 1
	bA = Fn9569(m, w, 27755383, H)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		n = b
		o = k
		p = w
		q = H
		r = x
		s = l
		t = 0
		goto a
	}
	aC = bA
	goto n
o:
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	aD = *(*int32)(unsafe.Add(a, uint32(bD)))
	aE = aD + 12
	bE = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = aD
	aG = bE
	aH = aE
	goto p
r:
	I = aI
	goto s
t:
	if I != 0 {
		N = b
		ac = k
		aP = u
		aQ = I
		goto C
	}
	aJ = base.B2i32(b&255 != 14)
	if aJ != 0 {
		bH = k | 224
		*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(bH)
		J = d + 9
		Y = aJ
		goto u
	}
	B = b
	O = k
	C = u
	D = 64
	ad = k
	goto H
v:
	Z = 1
	m.StepsLeft = c - 1
	bJ = Fn9569(m, u, J, Z)
	a = m.M
	c = m.StepsLeft
	bK = m.G1
	if bK == Z {
		n = b
		o = J
		p = u
		q = e
		r = Y
		s = l
		t = Z
		goto a
	}
	aK = bJ
	goto w
x:
	if uint32(b) < 128 {
		y = b
		j = 0
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(b)
	aL = int32(uint32(b) >> 8)
	if uint32(b) < 16384 {
		goto Y
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(aL)
	aM = int32(uint32(b) >> 16)
	if uint32(b) < 2097152 {
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aM)
	aN = int32(uint32(b) >> 24)
	if uint32(b) < 268435456 {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(aN)
	y = 0
	j = 4
b:
	aa = 1
	bM = (y<<(uint(aa)%32) | aa) << (uint(j) % 32)
	*(*uint8)(unsafe.Add(a, uint32(d-j+14))) = uint8(bM)
	aO = j ^ -1
	bN = *(*int32)(unsafe.Add(a, uint32(G+12)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	K = bO
	z = aO + d + 15
	A = j + aa
	L = aO
	goto y
Y:
	y = aL
	j = 1
	goto b
Z:
	y = aM
	j = 2
	goto b
aa:
	y = aN
	j = 3
	goto b
z:
	m.StepsLeft = c - 1
	bQ = Fn9569(m, K, z, A)
	a = m.M
	c = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		n = K
		o = z
		p = A
		q = e
		r = L
		s = l
		t = 2
		goto a
	}
	ab = bQ
	goto A
D:
	aS = l
	aT = aQ
	goto G
E:
	aR = 0
	goto F
I:
	bX = ad | D
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(bX)
	E = d + 15
	goto J
K:
	aU = 1
	m.StepsLeft = c - 1
	bZ = Fn9569(m, C, E, aU)
	a = m.M
	c = m.StepsLeft
	b0 = m.G1
	if b0 == aU {
		n = B
		o = O
		p = C
		q = e
		r = E
		s = D
		t = 3
		goto a
	}
	goto L
M:
	b2 = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[93])))
	P = b2
	goto N
O:
	m.StepsLeft = c - 1
	m.T0[P].(func(*base.Module, int32, int32))(m, G, B)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		n = B
		o = P
		p = C
		q = e
		r = E
		s = D
		t = 4
		goto a
	}
	goto P
Q:
	b6 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	Q = b6
	R = base.B2i32(1073741823 < uint32(e))
	goto R
S:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(i == 5) != 0 {
		goto ab
	}
	a6 = e
ac:
	ai = a6
	goto T
ab:
	aX = 0
	b9 = m.G1
	if b9 == 2 {
		goto ad
	}
	S = e
	aZ = aX
ae:
	cg = m.G1
	if cg == 2 {
		goto af
	}
	a0 = aX
ag:
	cn = m.G1
	if cn == 0 {
		goto ah
	}
	T = aZ
ai:
	cp = m.G1
	a1 = 0
	if base.B2i32(cp == a1)|base.B2i32(a0 == a1) != 0 {
		goto aj
	}
	v = T
ak:
	cs = m.G1
	if cs == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cD = m.G1
	if cD == 1 {
		n = Q
		o = R
		p = ae
		q = e
		r = af
		s = ag
		t = 5
		goto a
	}
	a6 = a5
	goto ac
ad:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aY)))
	cf = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	S = ce
	aZ = cf
	goto ae
am:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = S
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = T
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	a5 = 0
	goto d
af:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	a0 = cm
	goto ag
ah:
	co = *(*int32)(unsafe.Add(a, _consts[39]))
	T = co
	goto ai
aj:
	ah = 1
	m.StepsLeft = c - 1
	cq = Fn4221(m, T, ah, ah)
	a = m.M
	c = m.StepsLeft
	cr = m.G1
	if cr == ah {
		goto am
	}
	v = cq
	goto ak
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a2&16384 != 0 {
		goto an
	}
	ct = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = S
	a3 = 1
ao:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = a3
	a5 = v
	goto d
an:
	*(*int32)(unsafe.Add(a, uint32(v))) = a2&-16744449 | 32768
	a3 = S
	goto ao
U:
	m.StepsLeft = c - 1
	cF = Fn4031(m, Q, ai)
	a = m.M
	c = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		n = Q
		o = R
		p = ae
		q = ai
		r = af
		s = ag
		t = 6
		goto a
	}
	goto V
W:
	m.G0 = d + 16
	m.StepsLeft = c
	return 0
}
func Fn6878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bN, bO, bP, bQ, bR, n, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, f, k, d, j, U, H, at, aT, au, aU int32
	var av, aV, I, aW, F, b7, b8, b9, ca, cb, cc, cd, l, ce, cf, aX int32
	var aY, cg, ch, aw, V, W, ax, D, ci, aZ, cj, ck, g, cl, ay, cm int32
	var a0, a1, a2, az, a3, cn, a4, a5, co, cp, a6, aA, X, aB, aC, J int32
	var cq, cr, a7, cs, h, ct, cu, a8, a9, ba, aD, bb, cv, cw, aE, bc int32
	var cx, cy, bd, aF, Y, aG, cz, cA, cB, e, cC, cD, be, bf, bg, bh int32
	var cE, cF, cG, bi, cH, Z, aa, aH, i, cI, bj, cJ, cK, K, cL, bk int32
	var aI, bl, cM, cN, ab, c, ac, aJ, cO, bm, cP, cQ, L, cR, bn, cS int32
	var cT, ad, ae, B, cU, bo, cV, cW, N, cX, bp, cY, cZ, af, ag, c0 int32
	var bq, c1, c2, O, c3, br, c4, c5, ah, ai, c6, bs, c7, c8, P, c9 int32
	var bt, bu, da, aj, aK, db, dc, dd, de, df, ak, al, dg, bv, dh, di int32
	var Q, dj, aL, dk, am, G, dl, aM, dm, dn, aN, R, do, dp, dq, bw int32
	var dr, ds, an, ao, ap, dt, bx, du, dv, E, dw, aO, by, aP, aq, dx int32
	var dy, dz, ar, as, dA, bz, dB, dC, S, dD, aQ, bA, bB, bC, bD, bE int32
	var dE, dF, dG, aR, aS, dH, bF, dI, dJ, T, dK, bG, bH, bI, bJ, dL int32
	var o, p, q, r, s, t, u, v, w, x, y, z, dM, dN, dO, dP int32
	var dQ, dR, A, dS, dT, dU int32
	var bK, bL, bM int64
	C = 0
	bN = m.G1
	if bN == 2 {
		goto b
	}
	f = l0
	k = l1
	d = l2
	j = l3
	U = l4
	H = l5
	at = C
	aT = C
	au = C
	aU = C
	av = C
	aV = C
	I = C
	aW = C
	F = C
c:
	b7 = m.G1
	if b7 == 2 {
		goto d
	}
	l = C
e:
	ce = m.G1
	if ce == 0 {
		goto f
	}
	V = aT
	W = aU
	ax = aV
	D = aW
g:
	ci = m.G1
	aZ = 0
	if base.B2i32(ci == aZ)|base.B2i32(l == aZ) != 0 {
		goto h
	}
	g = av
i:
	cl = m.G1
	if cl == 0 {
		goto j
	}
	aA = at
	X = V
	aB = au
	aC = W
	J = ax
k:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
	h = aC
m:
	ct = m.G1
	if ct == 0 {
		goto n
	}
	aF = aA
	Y = X
	aG = aB
o:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(l == 2) != 0 {
		goto p
	}
	e = J
q:
	cC = m.G1
	if cC == 0 {
		goto r
	}
	Z = aF
	aa = Y
	aH = aG
	i = I
s:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(l == 3) != 0 {
		goto t
	}
	K = Z
u:
	cL = m.G1
	if cL == 0 {
		goto v
	}
	ab = K
	c = aa
	ac = aH
	aJ = F
w:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(l == 4) != 0 {
		goto x
	}
	L = ab
y:
	cR = m.G1
	if cR == 0 {
		goto z
	}
	ad = L
	ae = ac
	B = aJ
A:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(l == 5) != 0 {
		goto B
	}
	N = ad
C:
	cX = m.G1
	if cX == 0 {
		goto D
	}
	af = N
	ag = ae
E:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(l == 6) != 0 {
		goto F
	}
	O = af
G:
	c3 = m.G1
	if c3 == 0 {
		goto H
	}
	ah = O
	ai = ag
I:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(l == 7) != 0 {
		goto J
	}
	P = ah
K:
	c9 = m.G1
	if c9 == 0 {
		goto L
	}
	aj = P
	aK = ai
M:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(l == 8) != 0 {
		goto N
	}
O:
	dd = m.G1
	if dd == 0 {
		goto P
	}
	ak = aj
	al = aK
Q:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(l == 9) != 0 {
		goto R
	}
	Q = ak
S:
	dj = m.G1
	if dj == 0 {
		goto T
	}
	am = Q
	G = al
U:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(l == 10) != 0 {
		goto V
	}
W:
	dn = m.G1
	if dn == 0 {
		goto X
	}
	R = am
Y:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(l == 11) != 0 {
		goto Z
	}
aa:
	dq = m.G1
	if dq == 0 {
		goto ab
	}
	an = k
	ao = h
	ap = g
ac:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(l == 12) != 0 {
		goto ad
	}
	E = ap
ae:
	dw = m.G1
	if dw == 0 {
		goto af
	}
	aP = an
	aq = ao
ag:
	dx = m.G1
	if dx == 0 {
		goto ah
	}
	ar = aP
	as = j
ai:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(l == 13) != 0 {
		goto aj
	}
	S = E
ak:
	dD = m.G1
	if dD == 0 {
		goto al
	}
	bA = aq
am:
	bB = ar
	bC = as
	bD = bA
	bE = S
an:
	dE = m.G1
	if dE == 0 {
		goto ao
	}
	aR = d
	aS = bE
ap:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(l == 14) != 0 {
		goto aq
	}
	T = f
ar:
	dK = m.G1
	if dK == 0 {
		goto as
	}
at:
	m.StepsLeft = b
	return
b:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 60
	bR = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+40))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+44))
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+48))
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+52))
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+56))
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = bS
	k = b6
	d = bT
	j = bU
	U = bV
	H = bW
	at = bX
	aT = bY
	au = bZ
	aU = b0
	av = b1
	aV = b2
	I = b3
	aW = b4
	F = b5
	goto c
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = z
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = y
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 60
	m.StepsLeft = b
	return
d:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	l = cd
	goto e
f:
	cf = m.G0
	aX = cf - 48
	m.G0 = aX
	aY = 0
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if cg&16 != 0 {
		goto au
	}
	aw = aY
av:
	V = aY
	W = aw + 44
	ax = aw
	D = aX
	goto g
au:
	ch = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aw = ch
	goto av
h:
	m.StepsLeft = b - 1
	cj = Fn6784(m, W, 36)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		o = k
		p = d
		q = j
		r = at
		s = V
		t = au
		u = W
		v = av
		w = ax
		x = I
		y = F
		z = 0
		goto a
	}
	g = cj
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(g))) = 1
	ay = f + 8
	cm = *(*int32)(unsafe.Add(a, uint32(ay)))
	a0 = cm + 68
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2
	bK = 4294967295
	*(*int64)(unsafe.Add(a, uint32(g+24))) = bK
	az = 16
	*(*int64)(unsafe.Add(a, uint32(g+az))) = bK
	*(*int32)(unsafe.Add(a, uint32(g+12))) = a1
	a3 = g + 32
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a4 = cn & 192
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(a4)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	co = base.B2i32(a5&az == 0)
	if a5&az == 0 {
		goto aw
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ay)))
	a6 = cp
ax:
	aA = a4
	X = a6 + 44
	aB = a2
	aC = co
	J = ay
	goto k
aw:
	a6 = V
	goto ax
l:
	m.StepsLeft = b - 1
	cr = Fn6784(m, X, 36)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cs = m.G1
	if cs == a7 {
		o = k
		p = d
		q = j
		r = aA
		s = X
		t = aB
		u = aC
		v = g
		w = J
		x = I
		y = F
		z = a7
		goto a
	}
	h = cr
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(h))) = 1
	cu = *(*int32)(unsafe.Add(a, uint32(J)))
	a8 = cu + 68
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba
	bL = 4294967295
	*(*int64)(unsafe.Add(a, uint32(h+24))) = bL
	aD = 16
	*(*int64)(unsafe.Add(a, uint32(h+aD))) = bL
	*(*int32)(unsafe.Add(a, uint32(h+12))) = a9
	bb = h + 32
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	cw = cv & 192
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(cw)
	aE = 0
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	cx = base.B2i32(bc&aD == aE)
	if bc&aD == aE {
		goto ay
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bd = cy
az:
	aF = cx
	Y = bd + 44
	aG = ba
	goto o
ay:
	bd = aE
	goto az
p:
	m.StepsLeft = b - 1
	cA = Fn6784(m, Y, 36)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		o = k
		p = d
		q = j
		r = aF
		s = Y
		t = aG
		u = h
		v = g
		w = J
		x = I
		y = F
		z = 2
		goto a
	}
	e = cA
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	cD = *(*int32)(unsafe.Add(a, uint32(f+8)))
	be = cD + 68
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = bf + 1
	*(*int32)(unsafe.Add(a, uint32(be))) = bg
	bh = e + 32
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	cF = cE & 192
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(cF)
	bM = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = bM
	*(*int64)(unsafe.Add(a, uint32(e+16))) = bM
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bf
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = d + 4
	cH = *(*int32)(unsafe.Add(a, uint32(bi)))
	Z = cH
	aa = cG
	aH = bg
	i = bi
	goto s
t:
	bj = 0
	m.StepsLeft = b - 1
	cJ = Fn6780(m, f, aa, Z, 14, bj, bj)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		o = k
		p = d
		q = j
		r = Z
		s = aa
		t = aH
		u = h
		v = g
		w = e
		x = i
		y = F
		z = 3
		goto a
	}
	K = cJ
	goto u
v:
	bk = K + 8
	aI = j + 12
	bl = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	*(*int32)(unsafe.Add(a, uint32(aI))) = K
	*(*int32)(unsafe.Add(a, uint32(bl+4))) = K
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = cN
	c = aI
	ac = cM
	aJ = bk
	goto w
x:
	bm = 0
	m.StepsLeft = b - 1
	cP = Fn6780(m, f, ab, ac, 14, bm, bm)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		o = k
		p = d
		q = j
		r = ab
		s = c
		t = ac
		u = h
		v = g
		w = e
		x = i
		y = aJ
		z = 4
		goto a
	}
	L = cP
	goto y
z:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = bn
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(bn+4))) = L
	cS = *(*int32)(unsafe.Add(a, uint32(i)))
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = 0
	ad = cS
	ae = cT
	B = D + 32
	goto A
B:
	bo = 1
	m.StepsLeft = b - 1
	cV = Fn6783(m, f, ae, ad, 7, bo, B)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == bo {
		o = k
		p = d
		q = j
		r = ad
		s = c
		t = ae
		u = h
		v = g
		w = e
		x = i
		y = B
		z = 5
		goto a
	}
	N = cV
	goto C
D:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = bp
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	*(*int32)(unsafe.Add(a, uint32(bp+4))) = N
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	af = cZ
	ag = cY
	goto E
F:
	bq = 0
	m.StepsLeft = b - 1
	c1 = Fn6780(m, f, af, ag, 14, bq, bq)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		o = k
		p = d
		q = j
		r = af
		s = c
		t = ag
		u = h
		v = g
		w = e
		x = i
		y = B
		z = 6
		goto a
	}
	O = c1
	goto G
H:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(O+8))) = br
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	*(*int32)(unsafe.Add(a, uint32(br+4))) = O
	c4 = *(*int32)(unsafe.Add(a, uint32(i)))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = c5
	ai = c4
	goto I
J:
	bs = 0
	m.StepsLeft = b - 1
	c7 = Fn6780(m, f, ah, ai, 14, bs, bs)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		o = k
		p = d
		q = j
		r = ah
		s = c
		t = ai
		u = h
		v = g
		w = e
		x = i
		y = B
		z = 7
		goto a
	}
	P = c7
	goto K
L:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(P+8))) = bt
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	bu = bt + 4
	*(*int32)(unsafe.Add(a, uint32(bu))) = P
	da = *(*int32)(unsafe.Add(a, uint32(k+16)))
	aj = da
	aK = bu
	goto M
N:
	m.StepsLeft = b - 1
	Fn6828(m, f, aj, j, 0, H)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		o = k
		p = d
		q = j
		r = aj
		s = c
		t = aK
		u = h
		v = g
		w = e
		x = i
		y = B
		z = 8
		goto a
	}
	goto O
P:
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = df
	al = de
	goto Q
R:
	bv = 0
	m.StepsLeft = b - 1
	dh = Fn6780(m, f, ak, al, 18, bv, bv)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		o = k
		p = d
		q = j
		r = ak
		s = c
		t = al
		u = h
		v = g
		w = e
		x = i
		y = B
		z = 9
		goto a
	}
	Q = dh
	goto S
T:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = aL
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	*(*int32)(unsafe.Add(a, uint32(aL+4))) = Q
	dk = *(*int32)(unsafe.Add(a, uint32(k+20)))
	am = dk
	G = aL
	goto U
V:
	aM = 1
	m.StepsLeft = b - 1
	Fn6877(m, f, H, am, j, g, h, aM, aM, 2)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == aM {
		o = k
		p = d
		q = j
		r = am
		s = c
		t = G
		u = h
		v = g
		w = e
		x = i
		y = B
		z = 10
		goto a
	}
	goto W
X:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(h+8))) = aN
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(aN+4))) = h
	R = aN
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn7069(m, f, H, k, j, e, U)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		o = k
		p = d
		q = j
		r = R
		s = c
		t = G
		u = h
		v = g
		w = e
		x = i
		y = B
		z = 11
		goto a
	}
	goto aa
ab:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(g+8))) = bw
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(bw+4))) = g
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 13
	an = D + 16
	ao = ds
	ap = dr
	goto ac
ad:
	bx = 1
	m.StepsLeft = b - 1
	du = Fn6783(m, f, ao, ap, 61, bx, an)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == bx {
		o = an
		p = d
		q = j
		r = R
		s = c
		t = G
		u = ao
		v = ap
		w = e
		x = i
		y = B
		z = 12
		goto a
	}
	E = du
	goto ae
af:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = aO
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	by = aO + 4
	*(*int32)(unsafe.Add(a, uint32(by))) = E
	aP = by
	aq = aO
	goto ag
ah:
	if U != 0 {
		bB = aP
		bC = j
		bD = aq
		bE = E
		goto an
	}
	dy = *(*int32)(unsafe.Add(a, uint32(i)))
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = dz
	as = dy
	goto ai
aj:
	bz = 0
	m.StepsLeft = b - 1
	dB = Fn6780(m, f, ar, as, 14, bz, bz)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		o = ar
		p = d
		q = as
		r = R
		s = c
		t = G
		u = aq
		v = E
		w = e
		x = i
		y = B
		z = 13
		goto a
	}
	S = dB
	goto ak
al:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = aQ
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	*(*int32)(unsafe.Add(a, uint32(aQ+4))) = S
	bA = aQ
	goto am
ao:
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	dG = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	aR = dG
	aS = dF
	goto ap
aq:
	bF = 1
	m.StepsLeft = b - 1
	dI = Fn6783(m, f, aR, aS, 23, bF, D)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == bF {
		o = bB
		p = aR
		q = bC
		r = R
		s = c
		t = G
		u = bD
		v = aS
		w = e
		x = i
		y = B
		z = 14
		goto a
	}
	T = dI
	goto ar
as:
	bG = 8
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(T+bG))) = bH
	bI = 4
	*(*int32)(unsafe.Add(a, uint32(bH+bI))) = T
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(e+bG))) = T
	bJ = e + 28
	dL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dL + 1
	*(*int32)(unsafe.Add(a, uint32(T+bI))) = e
	m.G0 = D + 48
	goto at
}
func Fn6928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c4, c5, c6, c7, c8, k, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, d, af, e, h, bJ, bK, ay, bL, bM int32
	var a8, bN, ag, a9, az, bO, ah, dp, dq, dr, ds, dt, du, dv, o, dw int32
	var dx, R, dy, bP, dz, bQ, aA, ba, f, S, ai, aB, dA, bR, dB, dC int32
	var j, dD, aC, bb, dE, dF, bS, aD, bc, bd, dG, dH, bT, dI, c, dJ int32
	var bU, dK, bV, bW, bX, bY, dL, bZ, aE, be, bf, l, dM, b0, G, b1 int32
	var bg, aF, g, E, aG, aH, dN, b2, dO, bh, b3, dP, dQ, b4, aI, bi int32
	var dR, dS, dT, i, dU, dV, b5, b6, b7, b8, dW, dX, b9, ca, cb, bj int32
	var dY, aJ, T, J, F, dZ, d0, d1, d2, aj, d3, d4, cc, d5, d6, cd int32
	var aK, d7, ce, d8, d9, U, ea, cf, cg, ch, aL, eb, ak, ec, ed, ee int32
	var aM, ef, ci, cj, bk, bl, bm, eg, eh, ei, aN, aO, aP, ej, ck, ek int32
	var el, al, em, cl, bn, en, cm, eo, O, bo, am, ep, eq, aQ, aR, er int32
	var P, es, et, eu, ev, ew, H, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var an, aS, bp, ao, cn, co, cp, cq, cr, eG, eH, eI, eJ, eK, eL, eM int32
	var aT, eN, eO, bq, cs, eP, br, eQ, ct, bs, bt, aU, bu, bv, eR, cu int32
	var cv, eS, eT, K, eU, eV, aV, eW, eX, cw, eY, eZ, e0, e1, e2, e3 int32
	var e4, bw, bx, by, e5, e6, e7, e8, e9, fa, I, fb, fc, fd, fe, ff int32
	var ap, cx, fg, aq, fh, cy, fi, fj, bz, fk, cz, bA, bB, cA, cB, cC int32
	var L, cD, V, W, ar, X, Y, Z, fl, fm, as, fn, fo, fp, fq, cE int32
	var cF, fr, cG, fs, cH, cI, aW, aX, ft, cJ, fu, fv, aa, fw, bC, bD int32
	var Q, at, cK, cL, au, N, ab, av, aw, fx, fy, ac, ad, fz, fA, fB int32
	var fC, fD, aY, fE, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, fF, ax int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, fG, cW, fH, bE, bF, bG, bH, fI int32
	var cX, fJ, fK, ae, fL, cY, cZ, c0, fM, c1, fN, fO, bI, a7, fP, p int32
	var q, r, s, t, u, v, w, x, y, z, A, B, C, fQ, fR, fS int32
	var fT, fU, fV, n, fW, fX, fY int32
	var c2, c3 int64
	D = 0
	c4 = m.G1
	if c4 == 2 {
		goto i
	}
	d = l0
	af = l1
	e = l2
	h = l3
	bJ = D
	bK = D
	ay = D
	bL = D
	bM = D
	a8 = D
	bN = D
	ag = D
	a9 = D
	az = D
	bO = D
	ah = D
j:
	dp = m.G1
	if dp == 2 {
		goto k
	}
	o = D
l:
	dw = m.G1
	if dw == 0 {
		goto m
	}
	aA = bJ
	ba = bK
	f = bL
	S = bM
	ai = bN
	aB = bO
n:
	dA = m.G1
	bR = 0
	if base.B2i32(dA == bR)|base.B2i32(o == bR) != 0 {
		goto o
	}
	j = a9
p:
	dD = m.G1
	if dD == 0 {
		goto q
	}
	aD = aA
	bc = ba
	bd = a8
r:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
	c = bd
t:
	dJ = m.G1
	if dJ == 0 {
		goto u
	}
	aE = aD
	be = bc
	bf = ay
	l = az
v:
	dM = m.G1
	if dM == 0 {
		goto w
	}
	b0 = ai
x:
	G = af
	b1 = aE
	bg = be
	aF = bf
	g = S
	E = b0
	aG = ag
	aH = ah
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = m.G1
	if dN == 0 {
		goto z
	}
	aI = b1
	bi = bg
A:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
	i = aI
C:
	dU = m.G1
	if dU == 0 {
		goto D
	}
	aJ = bi
	T = aF
	J = aG
	F = aH
E:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(o == 3) != 0 {
		goto F
	}
G:
	d1 = m.G1
	if d1 == 0 {
		goto H
	}
	aj = aJ
I:
	d3 = m.G1
	if d3 == 0 {
		goto J
	}
	aK = aj
K:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(o == 4) != 0 {
		goto L
	}
	U = aK
M:
	ea = m.G1
	if ea == 0 {
		goto N
	}
	aL = U
O:
	eb = m.G1
	if eb != 0 {
		goto P
	}
	ak = f + 32
Q:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(o == 5) != 0 {
		goto R
	}
	aM = aL
S:
	ef = m.G1
	if ef == 0 {
		goto T
	}
	cj = aM
U:
	bk = cj
	bl = ak
	bm = J
g:
	eg = m.G1
	if eg == 0 {
		goto V
	}
	aN = bk
	aO = bl
	aP = bm
W:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(o == 6) != 0 {
		goto X
	}
	al = aN
Y:
	em = m.G1
	if em == 0 {
		goto Z
	}
	O = al
	bo = aO
	am = aP
aa:
	ep = m.G1
	if ep == 0 {
		goto ab
	}
	aQ = G
	aR = bo
ac:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(o == 7) != 0 {
		goto ad
	}
ae:
	ff = m.G1
	if ff == 0 {
		a7 = aR
		goto b
	}
	ap = aQ
	cx = aR
af:
	fg = m.G1
	if fg != 0 {
		goto ag
	}
	aq = 0
ah:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(o == 8) != 0 {
		goto ai
	}
	bz = i
aj:
	fk = m.G1
	if fk == 0 {
		goto ak
	}
	cA = bz
	cB = g
	cC = E
al:
	L = ap
	cD = cA
	V = O
	W = aq
	ar = cB
	X = cC
	Y = am
	Z = F
am:
	fl = m.G1
	if fl == 0 {
		goto an
	}
	as = cD
ao:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(o == 9) != 0 {
		goto ap
	}
aq:
	fp = m.G1
	if fp == 0 {
		goto ar
	}
	aW = h
	aX = as
as:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(o == 10) != 0 {
		goto at
	}
	aa = aX
au:
	fw = m.G1
	if fw == 0 {
		goto av
	}
	Q = L
	at = aW
	cK = aa
	cL = V
	au = W
	N = ar
	ab = X
	av = Y
	aw = Z
aw:
	fx = m.G1
	if fx == 0 {
		goto ax
	}
	ac = cK
	ad = cL
ay:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(o == 11) != 0 {
		goto az
	}
aA:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(o == 12) != 0 {
		goto aB
	}
	aY = at
aC:
	fE = m.G1
	if aY != 0 {
		goto aD
	}
	cM = 1
aE:
	if cM == 0 {
		ax = Q
		aZ = aY
		a0 = ac
		a1 = ad
		a2 = au
		a3 = N
		a4 = ab
		a5 = av
		a6 = aw
		goto c
	}
	cN = Q
	cO = aY
	cP = ac
	cQ = ad
	cR = au
	cS = N
	cT = ab
	cU = av
	cV = aw
aF:
	fF = m.G1
	if fF == 0 {
		goto aG
	}
	ax = cN
	aZ = cO
	a0 = cP
	a1 = cQ
	a2 = cR
	a3 = cS
	a4 = cT
	a5 = cU
	a6 = cV
c:
	fG = m.G1
	if fG == 0 {
		goto aH
	}
	bE = e
	bF = a0
	bG = a2
	bH = a3
aI:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(o == 13) != 0 {
		goto aJ
	}
	ae = bF
aK:
	fL = m.G1
	if fL == 0 {
		goto aL
	}
aM:
	a7 = bG
b:
	fP = m.G1
	if fP == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + -64
	c8 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)))
	da = *(*int32)(unsafe.Add(a, uint32(k)+8))
	db = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(k)+20))
	de = *(*int32)(unsafe.Add(a, uint32(k)+24))
	df = *(*int32)(unsafe.Add(a, uint32(k)+28))
	dg = *(*int32)(unsafe.Add(a, uint32(k)+32))
	dh = *(*int32)(unsafe.Add(a, uint32(k)+36))
	di = *(*int32)(unsafe.Add(a, uint32(k)+40))
	dj = *(*int32)(unsafe.Add(a, uint32(k)+44))
	dk = *(*int32)(unsafe.Add(a, uint32(k)+48))
	dl = *(*int32)(unsafe.Add(a, uint32(k)+52))
	dm = *(*int32)(unsafe.Add(a, uint32(k)+56))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+60))
	do = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = c9
	af = do
	e = da
	h = db
	bJ = dc
	bK = dd
	ay = de
	bL = df
	bM = dg
	a8 = dh
	bN = di
	ag = dj
	a9 = dk
	az = dl
	bO = dm
	ah = dn
	goto j
a:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = C
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = aB
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = B
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - -64
	m.StepsLeft = b
	return 0
k:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	o = dv
	goto l
m:
	dx = m.G0
	R = dx - 48
	m.G0 = R
	dy = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = bP
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(e+20)))
	bQ = R + 32
	*(*int32)(unsafe.Add(a, uint32(R)+44)) = bQ
	aA = dz
	ba = bQ
	f = R
	S = dy
	ai = bP
	aB = e + 4
	goto n
o:
	m.StepsLeft = b - 1
	dB = Fn6980(m, d, aA, aB, 25263650)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		p = af
		q = e
		r = h
		s = aA
		t = ba
		u = ay
		v = S
		w = a8
		x = ai
		y = ag
		z = a9
		A = az
		B = ah
		C = 0
		goto a
	}
	j = dB
	goto p
q:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aC
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = f + 32
	dE = base.B2i32(bb&16 == aC)
	if bb&16 == aC {
		goto aO
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bS = dF
aP:
	aD = bS + 44
	bc = dE
	bd = bb
	goto r
aO:
	bS = aC
	goto aP
s:
	m.StepsLeft = b - 1
	dH = Fn6784(m, aD, 36)
	a = m.M
	b = m.StepsLeft
	bT = 1
	dI = m.G1
	if dI == bT {
		p = af
		q = e
		r = h
		s = aD
		t = bc
		u = ay
		v = S
		w = bd
		x = ai
		y = ag
		z = j
		A = az
		B = ah
		C = bT
		goto a
	}
	c = dH
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	bU = d + 8
	dK = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = dK + 68
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX
	c2 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c+24))) = c2
	*(*int64)(unsafe.Add(a, uint32(c+16))) = c2
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bW
	bY = c + 32
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	bZ = dL & 192
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(bZ)
	aE = base.B2i32(S == 0)
	be = bZ
	bf = bX
	l = bU
	goto v
w:
	if aE != 0 {
		L = af
		cD = aE
		V = be
		W = bf
		ar = S
		X = ai
		Y = ag
		Z = ah
		goto am
	}
	b0 = 0
	goto x
z:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	dO = base.B2i32(b2&32512 != 1792)
	if b2&32512 != 1792 {
		Q = G
		at = h
		cK = dO
		cL = bg
		au = aF
		N = g
		ab = E
		av = aG
		aw = aH
		goto aw
	}
	bh = 0
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	dP = base.B2i32(b3&16 == bh)
	if b3&16 == bh {
		goto aQ
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l)))
	b4 = dQ
aR:
	aI = b4 + 44
	bi = dP
	goto A
aQ:
	b4 = bh
	goto aR
B:
	m.StepsLeft = b - 1
	dS = Fn6784(m, aI, 36)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		p = G
		q = e
		r = h
		s = aI
		t = bi
		u = aF
		v = g
		w = c
		x = E
		y = aG
		z = j
		A = l
		B = aH
		C = 2
		goto a
	}
	i = dS
	goto C
D:
	*(*int64)(unsafe.Add(a, uint32(i))) = 1
	dV = *(*int32)(unsafe.Add(a, uint32(l)))
	b5 = dV + 68
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6 + 1
	b7 = 32
	b8 = i + b7
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	dX = dW & 192
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(dX)
	c3 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(i+24))) = c3
	*(*int64)(unsafe.Add(a, uint32(i+16))) = c3
	*(*int32)(unsafe.Add(a, uint32(i+12))) = b6
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = b9
	*(*int32)(unsafe.Add(a, uint32(b9+4))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = i
	ca = g + 28
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if cb != 0 {
		goto aS
	}
	bj = g
aT:
	dY = *(*int32)(unsafe.Add(a, uint32(bj+20)))
	aJ = ca
	T = dY
	J = f + b7
	F = bj + 4
	goto E
aS:
	bj = cb
	goto aT
F:
	m.StepsLeft = b - 1
	Fn6981(m, d, J, F, T, E, 25236888, j)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		p = G
		q = e
		r = h
		s = i
		t = aJ
		u = T
		v = g
		w = c
		x = E
		y = J
		z = j
		A = l
		B = F
		C = 3
		goto a
	}
	goto G
H:
	d2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aj = d2
	goto I
J:
	if aj != 0 {
		aL = aj
		goto O
	}
	if h != 0 {
		bk = aj
		bl = T
		bm = J
		goto g
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l)))
	cc = *(*int32)(unsafe.Add(a, uint32(d4 - -64)))
	if cc != 0 {
		goto aU
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5+36)))
	cd = d6
aV:
	aK = cd
	goto K
aU:
	cd = cc
	goto aV
L:
	ce = 0
	m.StepsLeft = b - 1
	d8 = Fn6780(m, d, aK, -1, 14, ce, ce)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		p = G
		q = e
		r = h
		s = i
		t = aK
		u = T
		v = g
		w = c
		x = E
		y = J
		z = j
		A = l
		B = F
		C = 4
		goto a
	}
	U = d8
	goto M
N:
	cf = U + 8
	cg = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	ch = cg + 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = U
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = U
	bk = U
	bl = ch
	bm = cf
	goto g
P:
	ak = T
	goto Q
R:
	m.StepsLeft = b - 1
	ed = Fn6790(m, d, ak, aL, h)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		p = G
		q = e
		r = h
		s = i
		t = aL
		u = ak
		v = g
		w = c
		x = E
		y = J
		z = j
		A = l
		B = F
		C = 5
		goto a
	}
	aM = ed
	goto S
T:
	ci = base.B2i32(aM == 0)
	if aM == 0 {
		cN = G
		cO = h
		cP = i
		cQ = ci
		cR = ak
		cS = g
		cT = E
		cU = J
		cV = F
		goto aF
	}
	cj = ci
	goto U
V:
	eh = *(*int32)(unsafe.Add(a, uint32(g)))
	ei = *(*int32)(unsafe.Add(a, uint32(g+20)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	aN = eh >> 15
	aO = ei
	aP = f + 16
	goto W
X:
	ck = 1
	m.StepsLeft = b - 1
	ek = Fn6783(m, d, aN, aO, 23, ck, aP)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == ck {
		p = G
		q = e
		r = h
		s = i
		t = aN
		u = aO
		v = g
		w = c
		x = E
		y = aP
		z = j
		A = l
		B = F
		C = 6
		goto a
	}
	al = ek
	goto Y
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(al+8))) = cl
	*(*int32)(unsafe.Add(a, uint32(cl+4))) = al
	bn = c + 28
	en = *(*int32)(unsafe.Add(a, uint32(bn)))
	cm = en + 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = cm
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = al
	eo = *(*int32)(unsafe.Add(a, uint32(g+24)))
	O = eo
	bo = bn
	am = cm
	goto aa
ab:
	if O != 0 {
		ap = G
		cx = bo
		goto af
	}
	eq = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = eq >> 15
	aR = 0
	goto ac
ad:
	P = 0
	es = m.G1
	if es == 2 {
		goto aW
	}
	an = d
	aS = aQ
	bp = 25342426
	ao = P
	cn = P
	co = P
	cp = P
	cq = P
	cr = P
aX:
	eG = m.G1
	if eG == 2 {
		goto aY
	}
	aT = P
aZ:
	eN = m.G1
	if eN == 0 {
		goto a0
	}
	bs = cn
	bt = co
	aU = cp
	bu = cq
	bv = cr
a1:
	eR = m.G1
	cu = 0
	if base.B2i32(eR == cu)|base.B2i32(aT == cu) != 0 {
		goto a2
	}
	K = ao
a3:
	eU = m.G1
	if eU == 0 {
		goto a4
	}
	aV = aS
a5:
	eW = m.G1
	if eW == 0 {
		goto a6
	}
a7:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(aT == 1) != 0 {
		goto a8
	}
d:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(aT == 2) != 0 {
		goto a9
	}
ba:
	e1 = m.G1
	if e1 == 0 {
		goto e
	}
bb:
	e2 = m.G1
	if e2 == 0 {
		goto bc
	}
e:
	e4 = m.G1
	if e4 == 0 {
		goto bd
	}
h:
	fe = m.G1
	if fe == 1 {
		p = aQ
		q = e
		r = h
		s = i
		t = O
		u = aR
		v = g
		w = c
		x = E
		y = am
		z = j
		A = l
		B = F
		C = 7
		goto a
	}
	goto ae
aW:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 36
	ew = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(H)))
	ey = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(H)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(H)+20))
	eC = *(*int32)(unsafe.Add(a, uint32(H)+24))
	eD = *(*int32)(unsafe.Add(a, uint32(H)+28))
	eE = *(*int32)(unsafe.Add(a, uint32(H)+32))
	eF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	an = ex
	aS = eF
	bp = ey
	ao = ez
	cn = eA
	co = eB
	cp = eC
	cq = eD
	cr = eE
	goto aX
f:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = by
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(I))) = an
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bs
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bt
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = bu
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = bv
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 36
	goto h
aY:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	aT = eM
	goto aZ
a0:
	eO = m.G0
	bq = eO - 16
	m.G0 = bq
	cs = an + 8
	eP = *(*int32)(unsafe.Add(a, uint32(cs)))
	br = *(*int32)(unsafe.Add(a, uint32(eP)))
	m.StepsLeft = b - 1
	eQ = Fn7156(m, an)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = ao
	if br != 6 {
		goto be
	}
	ct = 0
bf:
	bs = br
	bt = bq
	aU = cs
	bu = ct
	bv = eQ
	goto a1
be:
	ct = br
	goto bf
a2:
	cv = 0
	m.StepsLeft = b - 1
	eS = Fn5082(m, bu, bv, aS, -1, cv, bp, ao)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		bw = aS
		bx = ao
		by = cv
		goto f
	}
	K = eS
	goto a3
a4:
	switch bs {
	case 0:
		goto bb
	default:
		goto e
	case 2:
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = K
	aV = base.B2i32(K == 0)
	goto a5
a6:
	if aV != 0 {
		goto d
	}
	if K&3 != 0 {
		goto d
	}
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5653(m, an, K)
	a = m.M
	b = m.StepsLeft
	cw = 1
	eY = m.G1
	if eY == cw {
		bw = aV
		bx = K
		by = cw
		goto f
	}
	goto d
a9:
	m.StepsLeft = b - 1
	Fn5315(m, K)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		bw = aV
		bx = K
		by = 2
		goto f
	}
	goto ba
bc:
	e3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 6
	goto e
bd:
	m.G0 = bt + 16
	goto h
ag:
	aq = cx
	goto ah
ai:
	cy = 1
	m.StepsLeft = b - 1
	fi = Fn6982(m, d, ap, O, i, cy, 0)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == cy {
		p = ap
		q = e
		r = h
		s = i
		t = O
		u = aq
		v = g
		w = c
		x = E
		y = am
		z = j
		A = l
		B = F
		C = 8
		goto a
	}
	bz = fi
	goto aj
ak:
	if bz == 0 {
		a7 = aq
		goto b
	}
	cz = E + 1
	bA = g + 32
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bB != 0 {
		G = ap
		b1 = bA
		bg = O
		aF = aq
		g = bB
		E = cz
		aG = am
		aH = F
		goto y
	}
	cA = bA
	cB = bB
	cC = cz
	goto al
an:
	fm = *(*int32)(unsafe.Add(a, uint32(e+20)))
	as = fm
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn6981(m, d, L, aB, as, X, 25262856, j)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		p = L
		q = e
		r = h
		s = as
		t = V
		u = W
		v = ar
		w = c
		x = X
		y = Y
		z = j
		A = l
		B = Z
		C = 9
		goto a
	}
	goto aq
ar:
	if h != 0 {
		ax = L
		aZ = h
		a0 = as
		a1 = V
		a2 = W
		a3 = ar
		a4 = X
		a5 = Y
		a6 = Z
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cE = fq - -64
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if cF != 0 {
		goto bg
	}
	fr = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cG = fr + 36
	fs = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = cG
	cI = fs
bh:
	aW = cH
	aX = cI
	goto as
bg:
	cH = cE
	cI = cF
	goto bh
at:
	cJ = 0
	m.StepsLeft = b - 1
	fu = Fn6780(m, d, aX, -1, 14, cJ, cJ)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		p = L
		q = e
		r = aW
		s = aX
		t = V
		u = W
		v = ar
		w = c
		x = X
		y = Y
		z = j
		A = l
		B = Z
		C = 10
		goto a
	}
	aa = fu
	goto au
av:
	bC = L + 12
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = bD
	*(*int32)(unsafe.Add(a, uint32(bC))) = aa
	*(*int32)(unsafe.Add(a, uint32(bD+4))) = aa
	ax = L
	aZ = aW
	a0 = aa
	a1 = V
	a2 = W
	a3 = bC
	a4 = bD
	a5 = Y
	a6 = Z
	goto c
ax:
	fy = *(*int32)(unsafe.Add(a, uint32(N+20)))
	ac = N + 4
	ad = fy
	goto ay
az:
	m.StepsLeft = b - 1
	Fn6981(m, d, Q, ac, ad, ab, 25262856, j)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		p = Q
		q = e
		r = at
		s = ac
		t = ad
		u = au
		v = N
		w = c
		x = ab
		y = av
		z = j
		A = l
		B = aw
		C = 11
		goto a
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	fC = Fn6790(m, d, Q, N, at)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		p = Q
		q = e
		r = at
		s = ac
		t = ad
		u = au
		v = N
		w = c
		x = ab
		y = av
		z = j
		A = l
		B = aw
		C = 12
		goto a
	}
	aY = fC
	goto aC
aD:
	cM = fE
	goto aE
aG:
	a7 = 0
	goto b
aH:
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	fH = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	bE = cW >> 15
	bF = cW
	bG = 1
	bH = fH
	goto aI
aJ:
	cX = 1
	m.StepsLeft = b - 1
	fJ = Fn6783(m, d, bE, bH, 23, cX, f)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == cX {
		p = ax
		q = bE
		r = aZ
		s = bF
		t = a1
		u = bG
		v = bH
		w = c
		x = a4
		y = a5
		z = j
		A = l
		B = a6
		C = 13
		goto a
	}
	ae = fJ
	goto aK
aL:
	cY = ax + 12
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ+4))) = ae
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = cZ
	c0 = c + 28
	fM = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = fM + 1
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if c1 != 0 {
		goto bi
	}
	bI = ae
bj:
	*(*int32)(unsafe.Add(a, uint32(bI+4))) = c
	*(*int32)(unsafe.Add(a, uint32(c+8))) = bI
	*(*int32)(unsafe.Add(a, uint32(cY))) = c
	goto aM
bi:
	*(*int32)(unsafe.Add(a, uint32(ae+4))) = c1
	fN = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(fN+8))) = ae
	fO = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bI = fO
	goto bj
aN:
	m.G0 = f + 48
	m.StepsLeft = b
	return a7
}
func Fn6950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cq, cr, cs, ct, cu, t, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var cE, cF, c, f, d, K, h, a8, a9, aw, ax, w, ba, cG, cH, cI int32
	var cJ, cK, cL, cM, g, cN, cO, bb, cP, cQ, ay, P, az, u, cR, bc int32
	var cS, cT, e, cU, cV, bd, be, bf, aA, cW, cX, Q, aB, R, cY, aC int32
	var bg, cZ, bh, L, S, A, c0, bi, bj, c1, c2, c3, T, c4, bk, c5 int32
	var c6, bl, U, aD, c7, c8, c9, y, da, db, bm, bn, bo, aE, dc, bp int32
	var bq, br, bs, bt, B, bu, bv, dd, de, df, V, W, X, dg, bw, dh int32
	var di, N, dj, bx, aF, aG, dk, by, aH, aI, Y, Z, dl, dm, dn, aJ int32
	var aa, aK, do, dp, dq, z, dr, ds, bz, bA, bB, aL, dt, bC, bD, bE int32
	var bF, bG, i, bH, ab, du, bI, dv, aM, C, dw, dx, bJ, dy, dz, bK int32
	var ac, dA, bL, dB, dC, D, dD, bM, aN, bN, bO, dE, ad, dF, dG, dH int32
	var ae, dI, dJ, bP, aO, aP, af, dK, dL, dM, ag, ah, dN, bQ, dO, dP int32
	var O, dQ, bR, aQ, bS, bT, bU, bV, bW, bX, dR, dS, bY, dT, bZ, b0 int32
	var ai, aj, ak, E, dU, b1, dV, dW, F, dX, aR, b2, aS, dY, aT, al int32
	var dZ, d0, d1, am, an, d2, b3, b4, d3, d4, G, d5, b5, ao, ap, b6 int32
	var aU, aV, d6, b7, b8, d7, b9, d8, ca, cb, aW, aX, H, aq, ar, aY int32
	var d9, cc, ea, eb, I, ec, cd, ce, aZ, as, at, J, cf, ed, a0, cg int32
	var ch, ci, a1, a2, au, a3, a4, cj, ee, ef, eg, ck, eh, ei, cl, a5 int32
	var a6, av, ej, cm, a7, ek, j, k, l, n, o, p, q, r, s, el int32
	var em, en, eo, ep, eq, v, er, es, et int32
	var cn, co, cp int64
	x = 0
	cq = m.G1
	if cq == 2 {
		goto e
	}
	c = l0
	f = l1
	d = l2
	K = l3
	h = l4
	a8 = x
	a9 = x
	aw = x
	ax = x
	w = x
	ba = x
f:
	cG = m.G1
	if cG == 2 {
		goto g
	}
	g = x
h:
	cN = m.G1
	if cN == 0 {
		goto i
	}
	P = a8
	az = a9
	u = ba
j:
	cR = m.G1
	bc = 0
	if base.B2i32(cR == bc)|base.B2i32(g == bc) != 0 {
		goto k
	}
	e = ax
l:
	cU = m.G1
	if cU == 0 {
		goto m
	}
	Q = P
	aB = az
	R = aw
n:
	cY = m.G1
	if cY == 0 {
		goto o
	}
	L = Q
	S = aB
	A = R
p:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	c2 = m.G1
	if c2 == 0 {
		goto s
	}
	T = S
t:
	c4 = m.G1
	if c4 == 0 {
		goto u
	}
	U = L
	aD = T
v:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
	y = aD
x:
	da = m.G1
	if da == 0 {
		goto y
	}
	bq = U
	br = A
	bs = w
z:
	bt = bq
	B = y
	bu = br
	bv = bs
A:
	dd = m.G1
	if dd == 0 {
		goto B
	}
	V = bt
	W = bu
	X = bv
C:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	N = V
E:
	dj = m.G1
	if dj == 0 {
		goto F
	}
	aH = N
	aI = B
	Y = W
	Z = X
b:
	dl = m.G1
	if dl == 0 {
		goto G
	}
	aa = aH
	aK = aI
H:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
	z = aK
J:
	dr = m.G1
	if dr == 0 {
		goto K
	}
	bD = aa
	bE = Y
	bF = Z
L:
	bG = bD
	i = z
	bH = bE
	ab = bF
M:
	du = m.G1
	if du == 0 {
		goto N
	}
	aM = bG
	C = bH
O:
	dw = m.G1
	if dw == 0 {
		goto P
	}
	ac = aM
Q:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
	D = ac
S:
	dD = m.G1
	if dD == 0 {
		goto T
	}
	bO = D
U:
	dE = m.G1
	if dE != 0 {
		goto V
	}
	ad = 0
W:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(g == 6) != 0 {
		goto X
	}
	ae = C
Y:
	dI = m.G1
	if dI == 0 {
		goto Z
	}
	bP = ae
aa:
	aO = ad
	aP = bP
	af = ab
ab:
	dK = m.G1
	if dK == 0 {
		goto ac
	}
	ag = aO
	ah = aP
ad:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(g == 7) != 0 {
		goto ae
	}
	O = ag
af:
	dQ = m.G1
	if dQ == 0 {
		goto ag
	}
	bT = ah
	bU = af
ah:
	bV = O
	bW = bT
	bX = bU
ai:
	dR = m.G1
	if dR == 0 {
		goto aj
	}
	ai = h
	aj = bV
	ak = bW
	E = bX
ak:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(g == 8) != 0 {
		goto al
	}
	F = aj
am:
	dX = m.G1
	if dX == 0 {
		goto an
	}
	aT = ai
	al = ak
ao:
	dZ = m.G1
	if dZ == 0 {
		goto ap
	}
	am = aT
	an = F
aq:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 9) != 0 {
		goto ar
	}
	G = an
as:
	d5 = m.G1
	if d5 == 0 {
		goto at
	}
	aW = f
	aX = d
	H = am
	aq = G
	ar = i
	aY = al
au:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(g == 10) != 0 {
		goto av
	}
	I = ar
aw:
	ec = m.G1
	if ec == 0 {
		goto ax
	}
	ce = aW
	aZ = aX
	as = H
	at = aq
	J = I
	cf = aY
ay:
	ed = m.G1
	if ed == 0 {
		goto az
	}
	ch = aZ
	ci = at
aA:
	a1 = ce
	a2 = ch
	au = as
	a3 = ci
	a4 = J
	cj = cf
aB:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(g == 11) != 0 {
		goto aC
	}
	ck = c
aD:
	eh = m.G1
	if eh == 0 {
		goto aE
	}
	cl = a4
aF:
	a5 = au
	a6 = a3
	av = cl
c:
	ej = m.G1
	if ej == 0 {
		goto aG
	}
	cm = a6
aH:
	a7 = cm
d:
	ek = m.G1
	if ek == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 44
	cu = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(t)))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cC = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(t)+36))
	cE = *(*int32)(unsafe.Add(a, uint32(t)+40))
	cF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = cv
	f = cF
	d = cw
	K = cx
	h = cy
	a8 = cz
	a9 = cA
	aw = cB
	ax = cC
	w = cD
	ba = cE
	goto f
a:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = s
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = u
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 44
	m.StepsLeft = b
	return 0
g:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	g = cM
	goto h
i:
	cO = m.G0
	bb = cO - 32
	m.G0 = bb
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cP&16 != 0 {
		goto aJ
	}
	ay = 0
aK:
	P = ay + 44
	az = ay
	u = bb
	goto j
aJ:
	cQ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ay = cQ
	goto aK
k:
	m.StepsLeft = b - 1
	cS = Fn6784(m, P, 36)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		j = f
		k = d
		l = h
		n = P
		o = az
		p = aw
		q = ax
		r = w
		s = 0
		goto a
	}
	e = cS
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	cV = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bd = cV + 68
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = be + 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf
	cn = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = cn
	*(*int64)(unsafe.Add(a, uint32(e+16))) = cn
	*(*int32)(unsafe.Add(a, uint32(e+12))) = be
	aA = e + 32
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	cX = cW & 192
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(cX)
	Q = base.B2i32(h != 34)
	aB = aA
	R = bf
	goto n
o:
	if Q != 0 {
		aH = Q
		aI = aB
		Y = R
		Z = w
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d+24)))
	bg = *(*int32)(unsafe.Add(a, uint32(aC)))
	cZ = base.B2i32(bg&32512 == 13056)
	if bg&32512 == 13056 {
		aH = cZ
		aI = aC
		Y = R
		Z = w
		goto b
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = bh
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = e
	L = bh
	S = aC
	A = u + 24
	goto p
q:
	bi = 0
	m.StepsLeft = b - 1
	Fn6991(m, c, f, S, A, bi, bi)
	a = m.M
	b = m.StepsLeft
	bj = 1
	c1 = m.G1
	if c1 == bj {
		j = f
		k = d
		l = h
		n = L
		o = S
		p = A
		q = e
		r = w
		s = bj
		goto a
	}
	goto r
s:
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	T = c3
	goto t
u:
	if T != 0 {
		bt = L
		B = T
		bu = A
		bv = w
		goto A
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	c5 = base.B2i32(bk&16 == 0)
	if bk&16 == 0 {
		goto aL
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bl = c6
aM:
	U = bl + 44
	aD = c5
	goto v
aL:
	bl = L
	goto aM
w:
	m.StepsLeft = b - 1
	c8 = Fn6784(m, U, 36)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		j = f
		k = d
		l = h
		n = U
		o = aD
		p = A
		q = e
		r = w
		s = 2
		goto a
	}
	y = c8
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(y))) = 1
	db = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bm = db + 68
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = bn + 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo
	co = 4294967295
	*(*int64)(unsafe.Add(a, uint32(y+24))) = co
	*(*int64)(unsafe.Add(a, uint32(y+16))) = co
	*(*int32)(unsafe.Add(a, uint32(y+12))) = bn
	aE = y + 32
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bp = dc & 192
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bp)
	bq = aE
	br = bp
	bs = bo
	goto z
B:
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	df = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = B
	V = de >> 15
	W = df
	X = u + 16
	goto C
D:
	bw = 1
	m.StepsLeft = b - 1
	dh = Fn6783(m, c, V, W, 15, bw, X)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == bw {
		j = f
		k = d
		l = h
		n = V
		o = B
		p = W
		q = e
		r = X
		s = 3
		goto a
	}
	N = dh
	goto E
F:
	bx = f + 12
	aF = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = aF
	*(*int32)(unsafe.Add(a, uint32(bx))) = N
	*(*int32)(unsafe.Add(a, uint32(aF+4))) = N
	aG = B + 28
	dk = *(*int32)(unsafe.Add(a, uint32(aG)))
	by = dk + 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = by
	bG = aG
	i = B
	bH = by
	ab = aF
	goto M
G:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if dm&16 != 0 {
		goto aN
	}
	aJ = 0
aO:
	aa = aJ + 44
	aK = aJ
	goto H
aN:
	dn = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aJ = dn
	goto aO
I:
	m.StepsLeft = b - 1
	dp = Fn6784(m, aa, 36)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		j = f
		k = d
		l = h
		n = aa
		o = aK
		p = Y
		q = e
		r = Z
		s = 4
		goto a
	}
	z = dp
	goto J
K:
	*(*int64)(unsafe.Add(a, uint32(z))) = 1
	ds = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bz = ds + 68
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = bA + 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB
	cp = 4294967295
	*(*int64)(unsafe.Add(a, uint32(z+24))) = cp
	*(*int64)(unsafe.Add(a, uint32(z+16))) = cp
	*(*int32)(unsafe.Add(a, uint32(z+12))) = bA
	aL = z + 32
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	bC = dt & 192
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(bC)
	bD = aL
	bE = bC
	bF = bB
	goto L
N:
	bI = d + 24
	dv = *(*int32)(unsafe.Add(a, uint32(bI)))
	aM = bI
	C = dv
	goto O
P:
	if C != 0 {
		bO = aM
		goto U
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bJ = *(*int32)(unsafe.Add(a, uint32(dx - -64)))
	if bJ != 0 {
		goto aP
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+36)))
	bK = dz
aQ:
	ac = bK
	goto Q
aP:
	bK = bJ
	goto aQ
R:
	bL = 0
	m.StepsLeft = b - 1
	dB = Fn6780(m, c, ac, -1, 14, bL, bL)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		j = f
		k = d
		l = h
		n = ac
		o = i
		p = C
		q = e
		r = ab
		s = 5
		goto a
	}
	D = dB
	goto S
T:
	bM = f + 12
	aN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = aN
	*(*int32)(unsafe.Add(a, uint32(bM))) = D
	bN = aN + 4
	*(*int32)(unsafe.Add(a, uint32(bN))) = D
	aO = D
	aP = bN
	af = aN
	goto ab
V:
	ad = bO
	goto W
X:
	m.StepsLeft = b - 1
	dG = Fn6790(m, c, f, C, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		j = f
		k = d
		l = h
		n = ad
		o = i
		p = C
		q = e
		r = ab
		s = 6
		goto a
	}
	ae = dG
	goto Y
Z:
	dJ = base.B2i32(ae == 0)
	if ae == 0 {
		a7 = ad
		goto d
	}
	bP = dJ
	goto aa
ac:
	if K != 0 {
		bV = aO
		bW = aP
		bX = af
		goto ai
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d+20)))
	dM = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = dM >> 15
	ah = dL
	goto ad
ae:
	bQ = 0
	m.StepsLeft = b - 1
	dO = Fn6780(m, c, ag, ah, 18, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		j = f
		k = d
		l = h
		n = ag
		o = i
		p = ah
		q = e
		r = af
		s = 7
		goto a
	}
	O = dO
	goto af
ag:
	bR = f + 12
	aQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(O+8))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bR))) = O
	bS = aQ + 4
	*(*int32)(unsafe.Add(a, uint32(bS))) = O
	bT = bS
	bU = aQ
	goto ah
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(d)))
	bY = d + 20
	dT = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	bZ = 15
	if h == 33 {
		goto aR
	}
	b0 = 21
aS:
	ai = b0
	aj = dS >> (uint(bZ) % 32)
	ak = dT
	E = bY
	goto ak
aR:
	b0 = bZ
	goto aS
al:
	b1 = 1
	m.StepsLeft = b - 1
	dV = Fn6783(m, c, aj, ak, ai, b1, u)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == b1 {
		j = f
		k = d
		l = ai
		n = aj
		o = i
		p = ak
		q = e
		r = E
		s = 8
		goto a
	}
	F = dV
	goto am
an:
	aR = f + 12
	b2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = b2
	*(*int32)(unsafe.Add(a, uint32(aR))) = F
	*(*int32)(unsafe.Add(a, uint32(b2+4))) = F
	aS = e + 28
	dY = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = dY + 1
	aT = aR
	al = aS
	goto ao
ap:
	if K != 0 {
		ce = f
		aZ = d
		as = aT
		at = F
		J = i
		cf = al
		goto ay
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(E)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)))
	am = d1 >> 15
	an = d0
	goto aq
ar:
	b3 = 9
	b4 = 0
	m.StepsLeft = b - 1
	d3 = Fn6780(m, c, am, an, b3, b4, b4)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		j = f
		k = d
		l = am
		n = an
		o = i
		p = al
		q = e
		r = E
		s = b3
		goto a
	}
	G = d3
	goto as
at:
	b5 = 8
	ao = f + 12
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(G+b5))) = ap
	b6 = 4
	*(*int32)(unsafe.Add(a, uint32(ap+b6))) = G
	*(*int32)(unsafe.Add(a, uint32(ao))) = i
	*(*int32)(unsafe.Add(a, uint32(i+b5))) = G
	aU = G + b6
	*(*int32)(unsafe.Add(a, uint32(aU))) = i
	aV = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if aV != 0 {
		a1 = f
		a2 = aV
		au = ao
		a3 = aU
		a4 = i
		cj = ap
		goto aB
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	b7 = d6 - -64
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b8 != 0 {
		goto aT
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b9 = d7 + 36
	d8 = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = b9
	cb = d8
aU:
	aW = ca
	aX = aV
	H = ao
	aq = aU
	ar = cb
	aY = ap
	goto au
aT:
	ca = b7
	cb = b8
	goto aU
av:
	cc = 0
	m.StepsLeft = b - 1
	ea = Fn6780(m, c, ar, -1, 14, cc, cc)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		j = aW
		k = aX
		l = H
		n = aq
		o = ar
		p = aY
		q = e
		r = E
		s = 10
		goto a
	}
	I = ea
	goto aw
ax:
	cd = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = cd
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	*(*int32)(unsafe.Add(a, uint32(cd+4))) = I
	a5 = H
	a6 = aq
	av = I
	goto c
az:
	*(*int32)(unsafe.Add(a, uint32(at+4))) = J
	*(*int32)(unsafe.Add(a, uint32(J+8))) = at
	*(*int32)(unsafe.Add(a, uint32(as))) = J
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+28)))
	cg = base.B2i32(a0 == 0)
	if a0 == 0 {
		a5 = as
		a6 = cg
		av = J
		goto c
	}
	ch = a0
	ci = cg
	goto aA
aC:
	m.StepsLeft = b - 1
	ef = Fn6790(m, c, a1, a2, K)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		j = a1
		k = a2
		l = au
		n = a3
		o = a4
		p = cj
		q = e
		r = E
		s = 11
		goto a
	}
	ck = ef
	goto aD
aE:
	if ck != 0 {
		ei = *(*int32)(unsafe.Add(a, uint32(au)))
		cl = ei
		goto aF
	}
	a7 = 0
	goto d
aG:
	*(*int32)(unsafe.Add(a, uint32(a5))) = e
	*(*int32)(unsafe.Add(a, uint32(av+4))) = e
	*(*int32)(unsafe.Add(a, uint32(e+8))) = av
	cm = 1
	goto aH
aI:
	m.G0 = u + 32
	m.StepsLeft = b
	return a7
}
func Fn7010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, bE, bF, bG, bH, bI, x, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, g, H, d, B, y, w, aR, aS, aT, aC, aD, U, bV int32
	var bW, bX, bY, bZ, b0, b1, i, b2, b3, aU, aE, aV, b4, b5, aW, aF int32
	var V, h, b6, aX, b7, b8, f, b9, ca, aY, aZ, a0, cb, cc, cd, a1 int32
	var a2, ce, W, X, e, cf, a3, cg, a4, ch, I, ci, aG, a5, cj, ck int32
	var Y, Z, b, aa, cl, a6, cm, cn, J, co, a7, a8, cp, cq, cr, ab int32
	var ac, v, cs, a9, ct, cu, K, cv, ba, cw, cx, ad, ae, af, cy, bb int32
	var cz, cA, L, cB, bc, cC, cD, ag, ah, ai, cE, bd, cF, cG, C, cH int32
	var be, cI, cJ, aj, ak, cK, bf, cL, cM, D, cN, bg, cO, cP, al, am int32
	var cQ, aH, bh, cR, cS, N, cT, bi, cU, cV, an, ao, ap, cW, bj, cX int32
	var cY, E, cZ, aI, c0, c1, aq, ar, aJ, c2, bk, bl, bm, c3, c4, O int32
	var c5, bn, c6, bo, bp, as, at, aK, F, au, c7, bq, c8, c9, P, da int32
	var br, db, bs, av, Q, aL, aw, dc, bt, dd, de, R, df, bu, dg, bv int32
	var ax, ay, az, dh, bw, di, dj, G, dk, aM, dl, dm, aA, aB, aN, dn int32
	var bx, do, dp, S, dq, aO, dr, ds, aP, aQ, by, dt, bz, du, dv, T int32
	var dw, bA, bB, bC, j, k, l, n, o, p, q, r, s, t, u, dx int32
	var dy, dz, dA, dB, dC, z, dD, dE, dF int32
	var bD int64
	A = 0
	bE = m.G1
	if bE == 2 {
		goto b
	}
	g = l0
	H = l1
	d = l2
	B = l3
	y = l4
	w = l5
	aR = A
	aS = A
	aT = A
	aC = A
	aD = A
	U = A
c:
	bV = m.G1
	if bV == 2 {
		goto d
	}
	i = A
e:
	b2 = m.G1
	if b2 == 0 {
		goto f
	}
	aF = aR
	V = aS
	h = aT
g:
	b6 = m.G1
	aX = 0
	if base.B2i32(b6 == aX)|base.B2i32(i == aX) != 0 {
		goto h
	}
	f = aD
i:
	b9 = m.G1
	if b9 == 0 {
		goto j
	}
	W = aF
	X = V
	e = aC
k:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(i == 1) != 0 {
		goto l
	}
	I = W
m:
	ci = m.G1
	if ci == 0 {
		goto n
	}
	Y = H
	Z = I
	b = X
	aa = U
o:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(i == 2) != 0 {
		goto p
	}
	J = Z
q:
	co = m.G1
	if co == 0 {
		goto r
	}
	ab = Y
	ac = J
	v = aa
s:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(i == 3) != 0 {
		goto t
	}
	K = ac
u:
	cv = m.G1
	if cv == 0 {
		goto v
	}
	ad = ab
	ae = B
	af = K
w:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 4) != 0 {
		goto x
	}
	L = af
y:
	cB = m.G1
	if cB == 0 {
		goto z
	}
	ag = ad
	ah = ae
	ai = L
A:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 5) != 0 {
		goto B
	}
	C = ai
C:
	cH = m.G1
	if cH == 0 {
		goto D
	}
	aj = ag
	ak = ah
E:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 6) != 0 {
		goto F
	}
	D = C
G:
	cN = m.G1
	if cN == 0 {
		goto H
	}
	al = aj
	am = ak
I:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(i == 7) != 0 {
		goto J
	}
	N = D
K:
	cT = m.G1
	if cT == 0 {
		goto L
	}
	an = al
	ao = am
	ap = N
M:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(i == 8) != 0 {
		goto N
	}
	E = ap
O:
	cZ = m.G1
	if cZ == 0 {
		goto P
	}
	aq = an
	ar = ao
	aJ = y
Q:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(i == 9) != 0 {
		goto R
	}
	O = E
S:
	c5 = m.G1
	if c5 == 0 {
		goto T
	}
	as = aq
	at = ar
	aK = aJ
	F = w
	au = O
U:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(i == 10) != 0 {
		goto V
	}
	P = au
W:
	da = m.G1
	if da == 0 {
		goto X
	}
	av = as
	Q = at
	aL = aK
	aw = P
Y:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(i == 11) != 0 {
		goto Z
	}
	R = aw
aa:
	df = m.G1
	if df == 0 {
		goto ab
	}
	ax = av
	ay = aL
	az = R
ac:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(i == 12) != 0 {
		goto ad
	}
	G = az
ae:
	dk = m.G1
	if dk == 0 {
		goto af
	}
	aA = ax
	aB = Q
	aN = F
ag:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(i == 13) != 0 {
		goto ah
	}
	S = G
ai:
	dq = m.G1
	if dq == 0 {
		goto aj
	}
	aP = aA
	aQ = d
	by = aN
ak:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(i == 14) != 0 {
		goto al
	}
	T = g
am:
	dw = m.G1
	if dw == 0 {
		goto an
	}
ao:
	m.StepsLeft = c
	return
b:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 48
	bI = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	bK = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(x)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(x)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+36))
	bS = *(*int32)(unsafe.Add(a, uint32(x)+40))
	bT = *(*int32)(unsafe.Add(a, uint32(x)+44))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g = bJ
	H = bU
	d = bK
	B = bL
	y = bM
	w = bN
	aR = bO
	aS = bP
	aT = bQ
	aC = bR
	aD = bS
	U = bT
	goto c
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = u
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = t
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 48
	m.StepsLeft = c
	return
d:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	i = b1
	goto e
f:
	b3 = m.G0
	aU = b3 - 128
	m.G0 = aU
	aE = 0
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	b4 = base.B2i32(aV&16 == aE)
	if aV&16 == aE {
		goto ap
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aW = b5
aq:
	aF = b4
	V = aW + 44
	h = aU
	goto g
ap:
	aW = aE
	goto aq
h:
	m.StepsLeft = c - 1
	b7 = Fn6784(m, V, 36)
	a = m.M
	c = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		j = H
		k = d
		l = B
		n = y
		o = w
		p = aF
		q = V
		r = aC
		s = aD
		t = U
		u = 0
		goto a
	}
	f = b7
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	ca = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aY = ca + 68
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ + 1
	bD = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f+24))) = bD
	*(*int64)(unsafe.Add(a, uint32(f+16))) = bD
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aZ
	a0 = f + 32
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	cc = cb & 192
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(cc)
	if d != 0 {
		goto ar
	}
	a1 = -1
as:
	a2 = d + 20
	ce = *(*int32)(unsafe.Add(a, uint32(a2)))
	W = ce
	X = a1
	e = a2
	goto k
ar:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = cd >> 15
	goto as
l:
	a3 = 0
	m.StepsLeft = c - 1
	cg = Fn6780(m, g, X, W, 18, a3, a3)
	a = m.M
	c = m.StepsLeft
	a4 = 1
	ch = m.G1
	if ch == a4 {
		j = H
		k = d
		l = B
		n = y
		o = w
		p = W
		q = X
		r = e
		s = f
		t = U
		u = a4
		goto a
	}
	I = cg
	goto m
n:
	aG = H + 12
	a5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = a5
	*(*int32)(unsafe.Add(a, uint32(aG))) = I
	*(*int32)(unsafe.Add(a, uint32(a5+4))) = I
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = f
	Y = ck >> 15
	Z = cj
	b = aG
	aa = h + 112
	goto o
p:
	a6 = 1
	m.StepsLeft = c - 1
	cm = Fn6783(m, g, Y, Z, 21, a6, aa)
	a = m.M
	c = m.StepsLeft
	cn = m.G1
	if cn == a6 {
		j = Y
		k = d
		l = B
		n = y
		o = w
		p = Z
		q = b
		r = e
		s = f
		t = aa
		u = 2
		goto a
	}
	J = cm
	goto q
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = a7
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	*(*int32)(unsafe.Add(a, uint32(a7+4))) = J
	a8 = f + 28
	cp = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cp + 1
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = 3
	ab = cr >> 15
	ac = cq
	v = h + 96
	goto s
t:
	a9 = 1
	m.StepsLeft = c - 1
	ct = Fn6783(m, g, ab, ac, 16, a9, v)
	a = m.M
	c = m.StepsLeft
	cu = m.G1
	if cu == a9 {
		j = ab
		k = d
		l = B
		n = y
		o = w
		p = ac
		q = b
		r = e
		s = f
		t = v
		u = 3
		goto a
	}
	K = ct
	goto u
v:
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(K+8))) = ba
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	*(*int32)(unsafe.Add(a, uint32(ba+4))) = K
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = B
	ad = cx >> 15
	ae = h + 80
	af = cw
	goto w
x:
	bb = 1
	m.StepsLeft = c - 1
	cz = Fn6783(m, g, ad, af, 7, bb, ae)
	a = m.M
	c = m.StepsLeft
	cA = m.G1
	if cA == bb {
		j = ad
		k = d
		l = ae
		n = y
		o = w
		p = af
		q = b
		r = e
		s = f
		t = v
		u = 4
		goto a
	}
	L = cz
	goto y
z:
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = bc
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	*(*int32)(unsafe.Add(a, uint32(bc+4))) = L
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = 7
	ag = cD >> 15
	ah = h - -64
	ai = cC
	goto A
B:
	bd = 1
	m.StepsLeft = c - 1
	cF = Fn6783(m, g, ag, ai, 59, bd, ah)
	a = m.M
	c = m.StepsLeft
	cG = m.G1
	if cG == bd {
		j = ag
		k = d
		l = ah
		n = y
		o = w
		p = ai
		q = b
		r = e
		s = f
		t = v
		u = 5
		goto a
	}
	C = cF
	goto C
D:
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = be
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	*(*int32)(unsafe.Add(a, uint32(be+4))) = C
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = cJ >> 15
	ak = cI
	goto E
F:
	bf = 0
	m.StepsLeft = c - 1
	cL = Fn6780(m, g, aj, ak, 18, bf, bf)
	a = m.M
	c = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		j = aj
		k = d
		l = ak
		n = y
		o = w
		p = C
		q = b
		r = e
		s = f
		t = v
		u = 6
		goto a
	}
	D = cL
	goto G
H:
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = bg
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	*(*int32)(unsafe.Add(a, uint32(bg+4))) = D
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	al = cP >> 15
	am = cO
	goto I
J:
	aH = 1
	bh = 0
	m.StepsLeft = c - 1
	cR = Fn6847(m, g, al, am, 3089, aH, bh, aH, bh)
	a = m.M
	c = m.StepsLeft
	cS = m.G1
	if cS == aH {
		j = al
		k = d
		l = am
		n = y
		o = w
		p = D
		q = b
		r = e
		s = f
		t = v
		u = 7
		goto a
	}
	N = cR
	goto K
L:
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = bi
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	*(*int32)(unsafe.Add(a, uint32(bi+4))) = N
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = y
	an = cV >> 15
	ao = h + 48
	ap = cU
	goto M
N:
	bj = 1
	m.StepsLeft = c - 1
	cX = Fn6783(m, g, an, ap, 7, bj, ao)
	a = m.M
	c = m.StepsLeft
	cY = m.G1
	if cY == bj {
		j = an
		k = d
		l = ao
		n = y
		o = w
		p = ap
		q = b
		r = e
		s = f
		t = v
		u = 8
		goto a
	}
	E = cX
	goto O
P:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = aI
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	*(*int32)(unsafe.Add(a, uint32(aI+4))) = E
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = c1 >> 15
	ar = c0
	aJ = aI
	goto Q
R:
	bk = 9
	bl = 0
	bm = 1
	m.StepsLeft = c - 1
	c3 = Fn6847(m, g, aq, ar, 173, bk, bl, bm, bl)
	a = m.M
	c = m.StepsLeft
	c4 = m.G1
	if c4 == bm {
		j = aq
		k = d
		l = ar
		n = aJ
		o = w
		p = E
		q = b
		r = e
		s = f
		t = v
		u = bk
		goto a
	}
	O = c3
	goto S
T:
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(O+8))) = bn
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	*(*int32)(unsafe.Add(a, uint32(bn+4))) = O
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = w << 1
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bp + 5
	as = bo >> 15
	at = h + 32
	aK = bo
	F = bp
	au = c6
	goto U
V:
	bq = 1
	m.StepsLeft = c - 1
	c8 = Fn6783(m, g, as, au, 60, bq, at)
	a = m.M
	c = m.StepsLeft
	c9 = m.G1
	if c9 == bq {
		j = as
		k = d
		l = at
		n = aK
		o = F
		p = au
		q = b
		r = e
		s = f
		t = v
		u = 10
		goto a
	}
	P = c8
	goto W
X:
	br = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(P+8))) = br
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	*(*int32)(unsafe.Add(a, uint32(br+4))) = P
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	av = bs >> 15
	Q = h + 16
	aL = bs
	aw = db
	goto Y
Z:
	bt = 1
	m.StepsLeft = c - 1
	dd = Fn6783(m, g, av, aw, 7, bt, Q)
	a = m.M
	c = m.StepsLeft
	de = m.G1
	if de == bt {
		j = av
		k = d
		l = Q
		n = aL
		o = F
		p = aw
		q = b
		r = e
		s = f
		t = v
		u = 11
		goto a
	}
	R = dd
	goto aa
ab:
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(R+8))) = bu
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	*(*int32)(unsafe.Add(a, uint32(bu+4))) = R
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 9
	ax = bv >> 15
	ay = bv
	az = dg
	goto ac
ad:
	bw = 1
	m.StepsLeft = c - 1
	di = Fn6783(m, g, ax, az, 60, bw, h)
	a = m.M
	c = m.StepsLeft
	dj = m.G1
	if dj == bw {
		j = ax
		k = d
		l = Q
		n = ay
		o = F
		p = az
		q = b
		r = e
		s = f
		t = v
		u = 12
		goto a
	}
	G = di
	goto ae
af:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(G+8))) = aM
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(aM+4))) = G
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = dm >> 15
	aB = dl
	aN = aM
	goto ag
ah:
	bx = 0
	m.StepsLeft = c - 1
	do = Fn6780(m, g, aA, aB, 9, bx, bx)
	a = m.M
	c = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		j = aA
		k = d
		l = aB
		n = ay
		o = aN
		p = G
		q = b
		r = e
		s = f
		t = v
		u = 13
		goto a
	}
	S = do
	goto ai
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = aO
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	*(*int32)(unsafe.Add(a, uint32(aO+4))) = S
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	ds = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = dr >> 15
	aQ = ds
	by = aO
	goto ak
al:
	bz = 0
	m.StepsLeft = c - 1
	du = Fn6780(m, g, aP, aQ, 9, bz, bz)
	a = m.M
	c = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		j = aP
		k = aQ
		l = aB
		n = ay
		o = by
		p = S
		q = b
		r = e
		s = f
		t = v
		u = 14
		goto a
	}
	T = du
	goto am
an:
	bA = 8
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(T+bA))) = bB
	bC = 4
	*(*int32)(unsafe.Add(a, uint32(bB+bC))) = T
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(f+bA))) = T
	*(*int32)(unsafe.Add(a, uint32(T+bC))) = f
	m.G0 = h + 128
	goto ao
}
func Fn8075(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ds, dt, du, dv, dw, al, dx, dy, dz, d, a9, ba, dA, dB, dC int32
	var dD, dE, dF, dG, am, dH, dI, bb, dJ, bc, z, bd, o, dK, f, dL int32
	var A, dM, B, dN, be, C, dO, an, j, bf, bg, bh, bi, ao, bj, bk int32
	var bl, ap, bm, bn, dP, p, q, bo, bp, aq, D, E, dQ, dR, dS, dT int32
	var ar, as, bq, br, bs, at, bt, dU, bu, bv, bw, e, au, i, dV, F int32
	var dW, G, dX, bx, H, dY, av, k, by, bz, bA, bB, aw, bC, bD, bE int32
	var ax, bF, bG, dZ, r, s, bH, bI, ay, I, J, d0, d1, d2, d3, az int32
	var aA, bJ, bK, bL, aB, bM, d4, bN, bO, bP, g, d5, K, d6, L, d7 int32
	var bQ, N, d8, aC, l, bR, bS, bT, bU, aD, bV, bW, bX, aE, bY, bZ int32
	var d9, t, u, b0, b1, aF, O, P, ea, eb, ec, ed, aG, aH, b2, b3 int32
	var b4, aI, b5, ee, b6, b7, b8, h, ef, Q, eg, R, eh, b9, S, ei int32
	var aJ, n, ca, cb, cc, cd, aK, ce, cf, cg, aL, ch, ci, ej, v, w int32
	var cj, ck, aM, T, U, ek, el, em, en, aN, aO, cl, cm, cn, aP, co int32
	var eo, cp, cq, cr, cs, V, ct, cu, cv, aQ, W, X, ep, eq, er, es int32
	var aR, aS, cw, cx, cy, aT, cz, et, cA, cB, cC, cD, Y, cE, cF, cG int32
	var aU, Z, aa, eu, ev, ew, ex, aV, aW, cH, cI, cJ, aX, cK, ey, cL int32
	var cM, cN, cO, ab, cP, cQ, cR, aY, ac, ad, ez, eA, eB, eC, aZ, a0 int32
	var cS, cT, cU, a1, cV, eD, cW, cX, cY, eE, cZ, ae, c0, c1, c2, a2 int32
	var af, ag, eF, eG, eH, eI, a3, a4, c3, c4, c5, a5, c6, eJ, c7, c8 int32
	var c9, eK, eL, da, a6, eM, eN, eO, eP, eQ, db, eR, eS, dc, dd, eT int32
	var eU, eV, eW, eX, eY, eZ, de, e0, e1, df, e2, ah, x, e3, e4, dg int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, dh, fe, ff, fg, di, fh, ai int32
	var fi, fj, fk, fl, fm, fn, fo, dj, fp, fq, a7, aj, fr, fs, ft, fu int32
	var fv, fw, fx, dk, fy, fz, dl, fA, dm, fB, fC, fD, fE, fF, fG, fH int32
	var fI, dn, fJ, fK, fL, do, fM, fN, ak, fO, dp, c, fP, dq, dr, fQ int32
	var fR, fS, fT, fU, fV, a8, fW, fX, fY int32
	y = 0
	ds = m.G1
	if ds == 2 {
		goto m
	}
	d = l0
	a9 = y
	ba = y
n:
	dA = m.G1
	if dA == 2 {
		goto o
	}
	am = y
p:
	dH = m.G1
	if dH == 0 {
		goto q
	}
	z = a9
	bd = y
	o = ba
r:
	dK = m.G1
	if dK == 0 {
		goto s
	}
t:
	eL = m.G1
	da = 0
	if base.B2i32(eL == da)|base.B2i32(am == da) != 0 {
		goto u
	}
	ai = d
v:
	fi = m.G1
	if fi == 0 {
		goto w
	}
x:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(am == 1) != 0 {
		goto y
	}
z:
	fN = m.G1
	if fN == 0 {
		goto A
	}
	ak = ai
j:
	fO = m.G1
	if fO != 0 {
		goto B
	}
	dp = 177621
C:
	c = dp
a:
	fP = m.G1
	if fP == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 12
	dw = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(al)))
	dy = *(*int32)(unsafe.Add(a, uint32(al)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(al)+4))
	d = dx
	a9 = dz
	ba = dy
	goto n
k:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = dr
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = dq
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = o
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 12
	m.StepsLeft = b
	return 0
o:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	am = dG
	goto p
q:
	dI = m.G0
	bb = dI - 16
	m.G0 = bb
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = int32(uint32(dJ)>>8) & 127
	z = bc
	bd = bc - 59
	o = bb
	goto r
s:
	switch bd {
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
	eK = *(*int32)(unsafe.Add(a, uint32(d+24)))
	c = eK
	goto a
M:
	cZ = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ae = *(*int32)(unsafe.Add(a, uint32(cZ+8)))
	if ae == 0 {
		goto O
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ+12)))
	c1 = ae & 3
	if uint32(ae) < 4 {
		goto P
	}
	c2 = 5381
	a2 = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 33
	ag = a2 + c0
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(ag+3))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(ag+2))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ag+1))))
	a3 = eG + (eH+((c2*af+eF)*af+eI)*af)*af
	a4 = a2 + 4
	if ae&-4 != a4 {
		c2 = a3
		a2 = a4
		goto Q
	}
	if c1 == 0 {
		c = a3
		goto a
	}
	c3 = a3
	c4 = a4
R:
	c5 = c3
	a5 = c4 + c0
	c6 = c1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	c7 = eJ + c5*33
	c8 = 1
	c9 = c6 - c8
	if c9 != 0 {
		c5 = c7
		a5 = a5 + c8
		c6 = c9
		goto S
	}
	c = c7
	goto a
L:
	eE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	c = eE
	goto a
J:
	cO = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ab = *(*int32)(unsafe.Add(a, uint32(cO+8)))
	if ab == 0 {
		goto T
	}
	cP = *(*int32)(unsafe.Add(a, uint32(cO+12)))
	cQ = ab & 3
	if uint32(ab) < 4 {
		goto U
	}
	cR = 5381
	aY = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 33
	ad = aY + cP
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ad+3))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ad+2))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ad+1))))
	aZ = eA + (eB+((cR*ac+ez)*ac+eC)*ac)*ac
	a0 = aY + 4
	if ab&-4 != a0 {
		cR = aZ
		aY = a0
		goto V
	}
	if cQ == 0 {
		c = aZ
		goto a
	}
	cS = aZ
	cT = a0
W:
	cU = cS
	a1 = cT + cP
	cV = cQ
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	cW = eD + cU*33
	cX = 1
	cY = cV - cX
	if cY != 0 {
		cU = cW
		a1 = a1 + cX
		cV = cY
		goto X
	}
	c = cW
	goto a
K:
	cD = *(*int32)(unsafe.Add(a, uint32(d+24)))
	Y = *(*int32)(unsafe.Add(a, uint32(cD+8)))
	if Y == 0 {
		goto Y
	}
	cE = *(*int32)(unsafe.Add(a, uint32(cD+12)))
	cF = Y & 3
	if uint32(Y) < 4 {
		goto Z
	}
	cG = 5381
	aU = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 33
	aa = aU + cE
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aa+3))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(aa+2))))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aa+1))))
	aV = ev + (ew+((cG*Z+eu)*Z+ex)*Z)*Z
	aW = aU + 4
	if Y&-4 != aW {
		cG = aV
		aU = aW
		goto aa
	}
	if cF == 0 {
		c = aV
		goto a
	}
	cH = aV
	cI = aW
ab:
	cJ = cH
	aX = cI + cE
	cK = cF
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	cL = ey + cJ*33
	cM = 1
	cN = cK - cM
	if cN != 0 {
		cJ = cL
		aX = aX + cM
		cK = cN
		goto ac
	}
	c = cL
	goto a
I:
	cs = *(*int32)(unsafe.Add(a, uint32(d+24)))
	V = *(*int32)(unsafe.Add(a, uint32(cs+8)))
	if V == 0 {
		goto ad
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cs+12)))
	cu = V & 3
	if uint32(V) < 4 {
		goto ae
	}
	cv = 5381
	aQ = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 33
	X = aQ + ct
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(X+3))))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(X+2))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(X+1))))
	aR = eq + (er+((cv*W+ep)*W+es)*W)*W
	aS = aQ + 4
	if V&-4 != aS {
		cv = aR
		aQ = aS
		goto af
	}
	if cu == 0 {
		c = aR
		goto a
	}
	cw = aR
	cx = aS
ag:
	cy = cw
	aT = cx + ct
	cz = cu
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	cA = et + cy*33
	cB = 1
	cC = cz - cB
	if cC != 0 {
		cy = cA
		aT = aT + cB
		cz = cC
		goto ah
	}
	c = cA
	goto a
H:
	h = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if h&3 == 0 {
		n = h
		goto b
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ef == 0 {
		goto ai
	}
	Q = h + 1
	if Q&3 == 0 {
		n = Q
		goto b
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if eg == 0 {
		v = Q
		goto c
	}
	R = h + 2
	if R&3 == 0 {
		n = R
		goto b
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if eh == 0 {
		v = R
		goto c
	}
	b9 = 3
	S = h + b9
	if S&b9 == 0 {
		n = S
		goto b
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ei == 0 {
		v = S
		goto c
	}
	aJ = h + 4
	if aJ&3 != 0 {
		v = aJ
		goto c
	}
	n = aJ
b:
	ca = n - 5
	cb = n - 4
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = 4
	cd = ca + cc
	aK = cb + cc
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	cf = -2139062144
	if (16843008-ce|ce)&cf == cf {
		ca = cd
		cb = aK
		goto aj
	}
	cg = cd
	aL = aK
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = 1
	ci = cg + ch
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if ej != 0 {
		cg = ci
		aL = aL + ch
		goto ak
	}
	v = ci
c:
	w = v - h
al:
	if w == 0 {
		goto am
	}
	cj = w & 3
	if uint32(w) < 4 {
		goto an
	}
	ck = 5381
	aM = 0
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 33
	U = aM + h
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(U+3))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(U+2))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(U+1))))
	aN = el + (em+((ck*T+ek)*T+en)*T)*T
	aO = aM + 4
	if w&-4 != aO {
		ck = aN
		aM = aO
		goto ao
	}
	if cj == 0 {
		c = aN
		goto a
	}
	cl = aN
	cm = aO
ap:
	cn = cl
	aP = cm + h
	co = cj
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	cp = eo + cn*33
	cq = 1
	cr = co - cq
	if cr != 0 {
		cn = cp
		aP = aP + cq
		co = cr
		goto aq
	}
	c = cp
	goto a
G:
	g = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if g&3 == 0 {
		l = g
		goto d
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if d5 == 0 {
		goto ar
	}
	K = g + 1
	if K&3 == 0 {
		l = K
		goto d
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if d6 == 0 {
		t = K
		goto e
	}
	L = g + 2
	if L&3 == 0 {
		l = L
		goto d
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if d7 == 0 {
		t = L
		goto e
	}
	bQ = 3
	N = g + bQ
	if N&bQ == 0 {
		l = N
		goto d
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if d8 == 0 {
		t = N
		goto e
	}
	aC = g + 4
	if aC&3 != 0 {
		t = aC
		goto e
	}
	l = aC
d:
	bR = l - 5
	bS = l - 4
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = 4
	bU = bR + bT
	aD = bS + bT
	bV = *(*int32)(unsafe.Add(a, uint32(aD)))
	bW = -2139062144
	if (16843008-bV|bV)&bW == bW {
		bR = bU
		bS = aD
		goto as
	}
	bX = bU
	aE = aD
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = 1
	bZ = bX + bY
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if d9 != 0 {
		bX = bZ
		aE = aE + bY
		goto at
	}
	t = bZ
e:
	u = t - g
au:
	if u == 0 {
		goto av
	}
	b0 = u & 3
	if uint32(u) < 4 {
		goto aw
	}
	b1 = 5381
	aF = 0
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 33
	P = aF + g
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(P+3))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(P+2))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(P+1))))
	aG = eb + (ec+((b1*O+ea)*O+ed)*O)*O
	aH = aF + 4
	if u&-4 != aH {
		b1 = aG
		aF = aH
		goto ax
	}
	if b0 == 0 {
		c = aG
		goto a
	}
	b2 = aG
	b3 = aH
ay:
	b4 = b2
	aI = b3 + g
	b5 = b0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	b6 = ee + b4*33
	b7 = 1
	b8 = b5 - b7
	if b8 != 0 {
		b4 = b6
		aI = aI + b7
		b5 = b8
		goto az
	}
	c = b6
	goto a
F:
	e = *(*int32)(unsafe.Add(a, uint32(d+24)))
	au = e
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if i == 0 {
		ak = i
		goto j
	}
	if i == 69 {
		ak = i
		goto j
	}
	if i == 101 {
		ak = i
		goto j
	}
	if 8 < uint32((i-49)&255) {
		au = au + 1
		goto aA
	}
	if e&3 == 0 {
		k = e
		goto f
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dV == 0 {
		goto aB
	}
	F = e + 1
	if F&3 == 0 {
		k = F
		goto f
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if dW == 0 {
		r = F
		goto g
	}
	G = e + 2
	if G&3 == 0 {
		k = G
		goto f
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if dX == 0 {
		r = G
		goto g
	}
	bx = 3
	H = e + bx
	if H&bx == 0 {
		k = H
		goto f
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if dY == 0 {
		r = H
		goto g
	}
	av = e + 4
	if av&3 != 0 {
		r = av
		goto g
	}
	k = av
f:
	by = k - 5
	bz = k - 4
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = 4
	bB = by + bA
	aw = bz + bA
	bC = *(*int32)(unsafe.Add(a, uint32(aw)))
	bD = -2139062144
	if (16843008-bC|bC)&bD == bD {
		by = bB
		bz = aw
		goto aC
	}
	bE = bB
	ax = aw
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = 1
	bG = bE + bF
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if dZ != 0 {
		bE = bG
		ax = ax + bF
		goto aD
	}
	r = bG
g:
	s = r - e
aE:
	if s == 0 {
		goto aF
	}
	bH = s & 3
	if uint32(s) < 4 {
		goto aG
	}
	bI = 5381
	ay = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 33
	J = ay + e
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(J+3))))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(J+2))))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(J+1))))
	az = d1 + (d2+((bI*I+d0)*I+d3)*I)*I
	aA = ay + 4
	if s&-4 != aA {
		bI = az
		ay = aA
		goto aH
	}
	if bH == 0 {
		c = az
		goto a
	}
	bJ = az
	bK = aA
aI:
	bL = bJ
	aB = bK + e
	bM = bH
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bN = d4 + bL*33
	bO = 1
	bP = bM - bO
	if bP != 0 {
		bL = bN
		aB = aB + bO
		bM = bP
		goto aJ
	}
	c = bN
	goto a
E:
	f = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if f&3 == 0 {
		j = f
		goto h
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dL == 0 {
		goto aK
	}
	A = f + 1
	if A&3 == 0 {
		j = A
		goto h
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if dM == 0 {
		p = A
		goto i
	}
	B = f + 2
	if B&3 == 0 {
		j = B
		goto h
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if dN == 0 {
		p = B
		goto i
	}
	be = 3
	C = f + be
	if C&be == 0 {
		j = C
		goto h
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if dO == 0 {
		p = C
		goto i
	}
	an = f + 4
	if an&3 != 0 {
		p = an
		goto i
	}
	j = an
h:
	bf = j - 5
	bg = j - 4
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = 4
	bi = bf + bh
	ao = bg + bh
	bj = *(*int32)(unsafe.Add(a, uint32(ao)))
	bk = -2139062144
	if (16843008-bj|bj)&bk == bk {
		bf = bi
		bg = ao
		goto aL
	}
	bl = bi
	ap = ao
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = 1
	bn = bl + bm
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if dP != 0 {
		bl = bn
		ap = ap + bm
		goto aM
	}
	p = bn
i:
	q = p - f
aN:
	if q == 0 {
		goto aO
	}
	bo = q & 3
	if uint32(q) < 4 {
		goto aP
	}
	bp = 5381
	aq = 0
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 33
	E = aq + f
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	ar = dR + (dS+((bp*D+dQ)*D+dT)*D)*D
	as = aq + 4
	if q&-4 != as {
		bp = ar
		aq = as
		goto aQ
	}
	if bo == 0 {
		c = ar
		goto a
	}
	bq = ar
	br = as
aR:
	bs = bq
	at = br + f
	bt = bo
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bu = dU + bs*33
	bv = 1
	bw = bt - bv
	if bw != 0 {
		bs = bu
		at = at + bv
		bt = bw
		goto aS
	}
	c = bu
	goto a
aK:
	q = 0
	goto aN
aO:
	c = 5381
	goto a
aP:
	bq = 5381
	br = 0
	goto aR
aB:
	s = 0
	goto aE
aF:
	c = 5381
	goto a
aG:
	bJ = 5381
	bK = 0
	goto aI
ar:
	u = 0
	goto au
av:
	c = 5381
	goto a
aw:
	b2 = 5381
	b3 = 0
	goto ay
ai:
	w = 0
	goto al
am:
	c = 5381
	goto a
an:
	cl = 5381
	cm = 0
	goto ap
ad:
	c = 5381
	goto a
ae:
	cw = 5381
	cx = 0
	goto ag
Y:
	c = 5381
	goto a
Z:
	cH = 5381
	cI = 0
	goto ab
T:
	c = 5381
	goto a
U:
	cS = 5381
	cT = 0
	goto W
O:
	c = 5381
	goto a
P:
	c3 = 5381
	c4 = 0
	goto R
u:
	a6 = 0
	eM = m.G1
	if eM == 2 {
		goto aT
	}
	dc = a6
	dd = a6
aU:
	eT = m.G1
	if eT == 2 {
		goto aV
	}
	de = a6
aW:
	e0 = m.G1
	if e0 == 0 {
		goto aX
	}
	ah = dc
	x = dd
aY:
	e3 = m.G1
	if e3 == 0 {
		goto aZ
	}
a0:
	e4 = m.G1
	dg = 0
	if base.B2i32(e4 == dg)|base.B2i32(de == dg) != 0 {
		goto a1
	}
a2:
	e6 = m.G1
	if e6 == 0 {
		goto a3
	}
a4:
	e7 = m.G1
	if e7 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fh = m.G1
	if fh == 1 {
		dq = d
		dr = 0
		goto k
	}
	ai = di
	goto v
aT:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 8
	eQ = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(db)))
	eS = *(*int32)(unsafe.Add(a, uint32(db)+4))
	dc = eS
	dd = eR
	goto aU
a6:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = x
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = ah
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 8
	di = 0
	goto l
aV:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	de = eZ
	goto aW
aX:
	e1 = m.G0
	df = e1 - 16
	m.G0 = df
	m.StepsLeft = b - 1
	e2 = Fn7411(m, z)
	a = m.M
	b = m.StepsLeft
	ah = e2
	x = df
	goto aY
aZ:
	if ah != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = z
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn5113(m, 25297502, x)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		goto a6
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	m.G0 = x + 16
	di = ah
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	goto x
y:
	fk = m.G1
	if fk == 2 {
		goto a7
	}
	a7 = 25207428
	aj = o
a8:
	fr = m.G1
	if fr == 2 {
		goto a9
	}
	dk = 0
ba:
	fy = m.G1
	if fy == 0 {
		goto bb
	}
bc:
	fA = m.G1
	dm = 0
	if base.B2i32(fA == dm)|base.B2i32(dk == dm) != 0 {
		goto bd
	}
be:
	fC = m.G1
	if fC == 0 {
		goto bf
	}
bg:
	do = 1
	fM = m.G1
	if fM == do {
		dq = ai
		dr = do
		goto k
	}
	goto z
a7:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 8
	fo = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(dj)))
	fq = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	a7 = fp
	aj = fq
	goto a8
bh:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = 0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = a7
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = aj
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 8
	goto bg
a9:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	dk = fx
	goto ba
bb:
	fz = m.G0
	dl = fz - 16
	m.G0 = dl
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = aj
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn5111(m, a7, aj)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		goto bh
	}
	goto be
bf:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dp = ak
	goto C
D:
	m.G0 = o + 16
	m.StepsLeft = b
	return c
}
func Fn9058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, dk, dl, dm, dn, do, e, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, aA, ap, d, i, aq, g, L int32
	var b2, b3, b4, b5, b6, T, b7, aa, U, V, W, dH, dI, dJ, dK, dL int32
	var dM, dN, k, dO, b8, b9, ar, bt, ca, h, l, I, dP, cb, cc, cd int32
	var dQ, ce, bu, aB, aC, c, dR, dS, dT, aD, dU, cf, dV, dW, cg, dX int32
	var dY, ch, as, J, dZ, d0, aE, d1, ci, d2, d3, cj, d4, ck, bv, d5 int32
	var d6, X, aF, d7, d8, d9, bw, ea, aG, eb, ec, cl, cm, ed, bx, by int32
	var bz, bA, bB, N, o, ee, Y, O, P, Q, aH, cn, co, R, bC, ef int32
	var eg, p, aI, eh, ei, ej, aJ, ek, el, em, cp, en, eo, cq, q, at int32
	var ep, eq, aK, er, cr, es, et, eu, cs, bD, ev, bE, ct, cu, bF, cv int32
	var ab, aL, ew, cw, ex, aM, ey, ez, eA, aN, eB, eC, cx, bG, eD, cy int32
	var cz, ac, j, aO, au, aP, bH, aQ, aR, aS, eE, cA, cB, aT, bI, ad int32
	var eF, cC, cD, ae, cE, ah, ai, aj, cF, bJ, af, S, bK, eG, eH, bL int32
	var eI, eJ, eK, aU, eL, eM, eN, cG, eO, eP, cH, ag, av, eQ, eR, aV int32
	var eS, cI, eT, eU, eV, cJ, aw, eW, eX, aW, eY, eZ, e0, bM, e1, cK int32
	var e2, bN, cL, aX, cM, cN, ak, cO, cP, e3, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, e4, aY, aZ, a0, ax, a1, a2, a3, a4, bO, a5 int32
	var a6, a7, e5, e6, a8, e7, e8, e9, a9, c1, fa, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, fb, c2, bP, r, c3, c4, c5 int32
	var c6, bo, c7, bQ, bR, bS, bT, bU, al, fc, c8, c9, bp, bq, ay, K int32
	var da, bV, bW, fd, fe, br, ff, fg, fh, bs, fi, fj, fk, db, fl, fm int32
	var dc, bX, am, az, fn, fo, fp, dd, de, fq, fr, fs, df, bY, ft, Z int32
	var fu, dg, dh, fv, bZ, b0, di, fw, dj, an, ao, fx, fy, b1, fz, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, fA int32
	var fB, fC, fD, fE, fF, f, fG, fH, fI int32
	n = 0
	dk = m.G1
	if dk == 2 {
		goto i
	}
	aA = l0
	ap = l1
	d = l2
	i = l3
	aq = l4
	g = l5
	L = l6
	b2 = n
	b3 = n
	b4 = n
	b5 = n
	b6 = n
	T = n
	b7 = n
	aa = n
	U = n
	V = n
	W = n
j:
	dH = m.G1
	if dH == 2 {
		goto k
	}
	k = n
l:
	dO = m.G1
	if dO == 0 {
		goto m
	}
	bt = aA
	ca = b2
	h = b5
	l = b6
	I = b7
n:
	dP = m.G1
	if dP == 0 {
		goto o
	}
	bu = bt
	aB = ca
	aC = b3
	c = b4
p:
	dR = m.G1
	if dR == 0 {
		goto q
	}
	aD = bu
r:
	dU = m.G1
	cf = 0
	if base.B2i32(dU == cf)|base.B2i32(k == cf) != 0 {
		goto s
	}
	cg = aB
t:
	dX = m.G1
	if dX == 0 {
		goto u
	}
	ch = aD
v:
	as = ch
	J = cg
w:
	dZ = m.G1
	if dZ == 0 {
		goto x
	}
	aE = aC
y:
	d1 = m.G1
	if aE != 0 {
		goto z
	}
	ci = 1
A:
	if ci != 0 {
		goto B
	}
	bv = as
C:
	d5 = m.G1
	if d5 == 0 {
		goto D
	}
	X = bv
	aF = aE
E:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
	bw = aF
G:
	ea = m.G1
	if ea != 0 {
		goto H
	}
	aG = base.B2i32(bw == 0)
I:
	eb = m.G1
	if eb == 0 {
		goto J
	}
	bA = L
	bB = aG
	N = l
	o = aa
K:
	ee = m.G1
	if ee == 0 {
		goto L
	}
	Y = I
	O = U
	P = V
	Q = W
M:
	aH = X
	cn = bA
	co = J
	R = bB
	bC = T
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = m.G1
	if ef == 0 {
		goto O
	}
	p = cn
	aI = co
P:
	eh = m.G1
	if eh == 0 {
		goto Q
	}
	aJ = aH
R:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(k == 3) != 0 {
		goto S
	}
	cp = aI
T:
	en = m.G1
	if en != 0 {
		goto U
	}
	eo = *(*int32)(unsafe.Add(a, uint32(Y)))
	cq = eo
V:
	q = cp
	at = cq
W:
	ep = m.G1
	if ep == 0 {
		goto X
	}
	aK = bC
Y:
	er = m.G1
	if aK != 0 {
		goto Z
	}
	cr = 1
aa:
	if cr != 0 {
		goto ab
	}
	bD = at
ac:
	ev = m.G1
	if ev == 0 {
		goto ad
	}
	ab = bD
	aL = aK
ae:
	ew = m.G1
	if ew == 0 {
		goto af
	}
	aM = R
ag:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(k == 5) != 0 {
		goto ah
	}
	aN = aM
ai:
	eB = m.G1
	if eB != 0 {
		goto aj
	}
	eC = base.B2i32(aN == 0)
	if aN == 0 {
		aY = ab
		aZ = d
		a0 = p
		ax = q
		a1 = eC
		a2 = h
		a3 = N
		a4 = aL
		bO = Y
		a5 = O
		a6 = P
		a7 = Q
		goto ak
	}
	cx = 1
al:
	bG = cx
am:
	eD = m.G1
	if eD == 0 {
		goto an
	}
	cz = aL
ao:
	ac = ab
	j = p
	aO = q
	au = bG
	aP = cz
	bH = Y
	aQ = O
	aR = P
	aS = Q
e:
	eE = m.G1
	if eE == 0 {
		goto ap
	}
	aT = d
	bI = aO
	ad = bH
aq:
	eF = m.G1
	if eF == 0 {
		goto ar
	}
	cD = aT
	ae = au
	cE = h
	ah = aQ
	ai = aR
	aj = aS
as:
	cF = cD
	bJ = bI
	af = cE
	S = N
	bK = aP
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = m.G1
	if eG == 0 {
		goto au
	}
	bL = cF
av:
	eI = m.G1
	if eI == 0 {
		goto aw
	}
	aU = bL
ax:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(k == 6) != 0 {
		goto ay
	}
	cG = aU
az:
	eO = m.G1
	if eO != 0 {
		goto aA
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ae)))
	cH = eP
aB:
	ag = cG
	av = cH
aC:
	eQ = m.G1
	if eQ == 0 {
		goto aD
	}
	aV = bK
aE:
	eS = m.G1
	if aV != 0 {
		goto aF
	}
	cI = 1
aG:
	if cI != 0 {
		goto aH
	}
	aw = av
aI:
	eW = m.G1
	if eW == 0 {
		goto aJ
	}
	aW = aV
aK:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(k == 8) != 0 {
		goto aL
	}
	bM = aW
aM:
	e1 = m.G1
	if bM != 0 {
		goto aN
	}
	cK = 1
aO:
	if cK == 0 {
		goto aP
	}
	cN = ag
	ak = af
	cO = S
	cP = bM
aQ:
	e3 = m.G1
	if e3 == 0 {
		goto aR
	}
	cR = cN
aS:
	cS = cR
	cT = aw
	cU = ae
	cV = ak
	cW = cO
	cX = cP
	cY = ah
	cZ = ai
	c0 = aj
aT:
	e4 = m.G1
	if e4 == 0 {
		goto aU
	}
	aY = ac
	aZ = cS
	a0 = j
	ax = cT
	a1 = cU
	a2 = cV
	a3 = cW
	a4 = cX
	bO = ad
	a5 = cY
	a6 = cZ
	a7 = c0
ak:
	e5 = m.G1
	if e5 == 0 {
		goto aV
	}
	a8 = i
aW:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(k == 9) != 0 {
		goto aX
	}
	a9 = a8
aY:
	if a9 != 0 {
		goto aZ
	}
	c1 = -216
a0:
	fa = m.G1
	if fa == 0 {
		bP = aY
		r = aZ
		c3 = a9
		c4 = a0
		c5 = ax
		c6 = a1
		bo = a2
		c7 = a3
		bQ = a4
		bR = o
		bS = a5
		bT = a6
		bU = a7
		al = c1
		goto a1
	}
	ba = aY
	bb = aZ
	bc = a9
	bd = a0
	be = ax
	bf = a1
	bg = a2
	bh = a3
	bi = a4
	bj = bO
	bk = o
	bl = a5
	bm = a6
	bn = a7
d:
	fb = m.G1
	if fb != 0 {
		goto a2
	}
	c2 = -215
a3:
	bP = ba
	r = bb
	c3 = bc
	c4 = bd
	c5 = be
	c6 = bf
	bo = bg
	c7 = bh
	bQ = bi
	bR = bk
	bS = bl
	bT = bm
	bU = bn
	al = c2
a1:
	fc = m.G1
	if fc == 0 {
		goto a4
	}
	c9 = c3
	bp = g
	bq = c6
	ay = c7
a5:
	K = bP
	da = c9
	bV = c4
	bW = c5
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = m.G1
	if fd == 0 {
		goto a7
	}
	br = da
a8:
	ff = m.G1
	if ff == 0 {
		goto a9
	}
	bs = br
ba:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(k == 10) != 0 {
		goto bb
	}
	db = bV
bc:
	fl = m.G1
	if fl != 0 {
		goto bd
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ay)))
	dc = fm
be:
	bX = bs
	am = db
	az = dc
bf:
	fn = m.G1
	fo = m.G1
	if fo != 0 {
		goto bg
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bq)))
	dd = base.B2i32(az == fp)
bh:
	if dd != 0 {
		goto bi
	}
	de = 1
bj:
	if de != 0 {
		goto bk
	}
	bY = az
bl:
	ft = m.G1
	if ft == 0 {
		goto bm
	}
	dg = K
	dh = bY
bn:
	fv = m.G1
	if fv == 0 {
		goto bo
	}
	bZ = dg
	b0 = dh
f:
	if uint32(b0) < uint32(r) {
		goto bp
	}
	di = r
bq:
	fw = m.G1
	if fw != 0 {
		goto br
	}
	dj = di
bs:
	an = dj
	ao = al
b:
	fx = m.G1
	if fx == 0 {
		goto bt
	}
bu:
	b1 = ao
g:
	fz = m.G1
	if fz == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 72
	do = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	dq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(e)+20))
	du = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dx = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dy = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dz = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dA = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dB = *(*int32)(unsafe.Add(a, uint32(e)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(e)+56))
	dD = *(*int32)(unsafe.Add(a, uint32(e)+60))
	dE = *(*int32)(unsafe.Add(a, uint32(e)+64))
	dF = *(*int32)(unsafe.Add(a, uint32(e)+68))
	dG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = dp
	ap = dG
	d = dq
	i = dr
	aq = ds
	g = dt
	L = du
	b2 = dv
	b3 = dw
	b4 = dx
	b5 = dy
	b6 = dz
	T = dA
	b7 = dB
	aa = dC
	U = dD
	V = dE
	W = dF
	goto j
a:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = H
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = G
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 72
	m.StepsLeft = b
	return 0
k:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	k = dN
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	b9 = aA - 39
	switch b9 {
	case 0:
		goto bw
	case 1:
		goto bx
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		goto by
	case 21:
		ar = 62
		goto c
	default:
	}
	if aA == 123 {
		goto bz
	}
by:
	ar = 0
c:
	bt = base.B2i32(uint32(d) <= uint32(b8))
	ca = b9
	h = ar
	l = b8
	I = -214
	goto n
bz:
	ar = 125
	goto c
bx:
	ar = 41
	goto c
bw:
	ar = 39
	goto c
o:
	if bt != 0 {
		b1 = I
		goto g
	}
	cb = 8
	cc = *(*int32)(unsafe.Add(a, uint32(aq+cb)))
	cd = cc + cb
	dQ = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = 1
	bu = ce
	aB = base.B2i32(dQ != ce)
	aC = cd
	c = cc
	goto p
q:
	if aB != 0 {
		dT = *(*int32)(unsafe.Add(a, uint32(c+20)))
		aD = dT
		goto r
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	as = bu
	J = dS
	goto w
s:
	m.StepsLeft = b - 1
	dV = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, l, d, c)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		s = aD
		t = d
		u = i
		v = g
		w = L
		x = aB
		y = aC
		z = h
		A = l
		B = T
		C = I
		D = aa
		E = U
		F = V
		G = W
		H = 0
		goto a
	}
	cg = dV
	goto t
u:
	dY = *(*int32)(unsafe.Add(a, uint32(aC)))
	ch = dY
	goto v
x:
	d0 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aE = base.B2i32(d0 == as)
	goto y
z:
	ci = d1
	goto A
B:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(k == 1) != 0 {
		goto bA
	}
	ck = as
bB:
	bv = ck
	goto C
bA:
	m.StepsLeft = b - 1
	d3 = Fn8958(m, l, d, c)
	a = m.M
	b = m.StepsLeft
	cj = 1
	d4 = m.G1
	if d4 == cj {
		s = as
		t = d
		u = i
		v = g
		w = L
		x = J
		y = aE
		z = h
		A = l
		B = T
		C = I
		D = aa
		E = U
		F = V
		G = W
		H = cj
		goto a
	}
	ck = d3
	goto bB
D:
	if J == h {
		b1 = I
		goto g
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	X = bv + l
	aF = d6
	goto E
F:
	m.StepsLeft = b - 1
	d8 = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, J, 4, c)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		s = X
		t = d
		u = i
		v = g
		w = L
		x = J
		y = aF
		z = h
		A = l
		B = T
		C = I
		D = aa
		E = U
		F = V
		G = W
		H = 2
		goto a
	}
	bw = d8
	goto G
H:
	aG = bw
	goto I
J:
	if aG == 0 {
		goto bC
	}
	cm = base.B2i32(J == 45)
	if cm == 0 {
		goto bD
	}
	ed = base.B2i32(L == 0)
	if L == 0 {
		ba = X
		bb = d
		bc = i
		bd = ed
		be = J
		bf = cm
		bg = h
		bh = l
		bi = T
		bj = I
		bk = aa
		bl = U
		bm = V
		bn = W
		goto d
	}
	bx = X
	by = -1
	bz = 2
h:
	bA = base.B2i32(uint32(X) < uint32(d))
	bB = bz
	N = bx
	o = by
	goto K
bC:
	ec = base.B2i32(L == 0)
	if L == 0 {
		ba = X
		bb = d
		bc = i
		bd = ec
		be = J
		bf = aG
		bg = h
		bh = l
		bi = T
		bj = I
		bk = aa
		bl = U
		bm = V
		bn = W
		goto d
	}
	cl = 1
	bx = l
	by = cl
	bz = cl
	goto h
bD:
	bx = l
	by = 1
	bz = 0
	goto h
L:
	if bA != 0 {
		Y = c + 8
		O = c + 12
		P = c + 48
		Q = c + 20
		goto M
	}
	ac = X
	j = d
	aO = J
	au = bB
	aP = T
	bH = I
	aQ = U
	aR = V
	aS = W
	goto e
O:
	eg = *(*int32)(unsafe.Add(a, uint32(Y)))
	p = aH
	aI = base.B2i32(eg != 1)
	goto P
Q:
	if aI != 0 {
		ej = *(*int32)(unsafe.Add(a, uint32(Q)))
		aJ = ej
		goto R
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	q = ei
	at = 1
	goto W
S:
	m.StepsLeft = b - 1
	el = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, p, d, c)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		s = aJ
		t = d
		u = i
		v = g
		w = p
		x = aI
		y = R
		z = h
		A = N
		B = bC
		C = Y
		D = o
		E = O
		F = P
		G = Q
		H = 3
		goto a
	}
	cp = el
	goto T
U:
	cq = aJ
	goto V
X:
	eq = *(*int32)(unsafe.Add(a, uint32(O)))
	aK = base.B2i32(eq == at)
	goto Y
Z:
	cr = er
	goto aa
ab:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(k == 4) != 0 {
		goto bE
	}
	cs = at
bF:
	bD = cs
	goto ac
bE:
	m.StepsLeft = b - 1
	et = Fn8958(m, p, d, c)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		s = at
		t = d
		u = i
		v = g
		w = p
		x = q
		y = R
		z = h
		A = N
		B = aK
		C = Y
		D = o
		E = O
		F = P
		G = Q
		H = 4
		goto a
	}
	cs = et
	goto bF
ad:
	bE = bD + p
	ct = base.B2i32(q == h)
	if ct == 0 {
		goto bG
	}
	bF = ct
bH:
	cv = base.B2i32(R != 2)
	if R != 2 {
		ac = bE
		j = p
		aO = q
		au = R
		aP = bF
		bH = cv
		aQ = O
		aR = P
		aS = Q
		goto e
	}
	ba = bE
	bb = d
	bc = i
	bd = p
	be = q
	bf = R
	bg = h
	bh = N
	bi = bF
	bj = cv
	bk = o
	bl = O
	bm = P
	bn = Q
	goto d
bI:
	ab = bE
	aL = cu
	goto ae
bG:
	cu = base.B2i32(q != 41)
	if q != 41 {
		goto bI
	}
	bF = cu
	goto bH
af:
	cw = 0
	if R == cw {
		bG = cw
		goto am
	}
	ex = *(*int32)(unsafe.Add(a, uint32(P)))
	aM = ex
	goto ag
ah:
	m.StepsLeft = b - 1
	ez = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, q, 4, c)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		s = ab
		t = d
		u = i
		v = g
		w = p
		x = q
		y = aM
		z = h
		A = N
		B = aL
		C = Y
		D = o
		E = O
		F = P
		G = Q
		H = 5
		goto a
	}
	aN = ez
	goto ai
aj:
	cx = aN
	goto al
an:
	cy = base.B2i32(uint32(ab) < uint32(d))
	if uint32(ab) < uint32(d) {
		aH = ab
		cn = p
		co = q
		R = bG
		bC = cy
		goto N
	}
	cz = cy
	goto ao
ap:
	cA = -215
	cB = base.B2i32(aO == h)
	if cB != 0 {
		aT = base.B2i32(au == 0)
		bI = cB
		ad = cA
		goto aq
	}
	an = d
	ao = cA
	goto b
ar:
	if aT != 0 {
		cS = aT
		cT = bI
		cU = au
		cV = h
		cW = N
		cX = aP
		cY = aQ
		cZ = aR
		c0 = aS
		goto aT
	}
	cC = base.B2i32(uint32(N) < uint32(j))
	if cC != 0 {
		cD = cC
		ae = c + 8
		cE = 0
		ah = c + 12
		ai = c + 48
		aj = c + 20
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	an = j
	ao = ad
	goto b
au:
	eH = *(*int32)(unsafe.Add(a, uint32(ae)))
	bL = base.B2i32(eH != 1)
	goto av
aw:
	if bL != 0 {
		eK = *(*int32)(unsafe.Add(a, uint32(aj)))
		aU = eK
		goto ax
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	ag = eJ
	av = 1
	goto aC
ay:
	m.StepsLeft = b - 1
	eM = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, S, j, c)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		s = ac
		t = aU
		u = i
		v = g
		w = j
		x = bJ
		y = ae
		z = af
		A = S
		B = bK
		C = ad
		D = o
		E = ah
		F = ai
		G = aj
		H = 6
		goto a
	}
	cG = eM
	goto az
aA:
	cH = bJ
	goto aB
aD:
	eR = *(*int32)(unsafe.Add(a, uint32(ah)))
	aV = base.B2i32(eR == av)
	goto aE
aF:
	cI = eS
	goto aG
aH:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(k == 7) != 0 {
		goto bJ
	}
	cJ = av
bK:
	aw = cJ
	goto aI
bJ:
	m.StepsLeft = b - 1
	eU = Fn8958(m, S, j, c)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		s = ac
		t = ag
		u = i
		v = g
		w = j
		x = av
		y = ae
		z = af
		A = S
		B = aV
		C = ad
		D = o
		E = ah
		F = ai
		G = aj
		H = 7
		goto a
	}
	cJ = eU
	goto bK
aJ:
	eX = *(*int32)(unsafe.Add(a, uint32(ai)))
	aW = eX
	goto aK
aL:
	m.StepsLeft = b - 1
	eZ = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, ag, 4, c)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		s = ac
		t = ag
		u = i
		v = g
		w = j
		x = aw
		y = ae
		z = af
		A = S
		B = aW
		C = ad
		D = o
		E = ah
		F = ai
		G = aj
		H = 8
		goto a
	}
	bM = eZ
	goto aM
aN:
	cK = e1
	goto aO
aP:
	e2 = base.I32_div_u_s(-2147483601-ag, int32(10))
	bN = base.B2i32(uint32(af) <= uint32(e2))
	if bN == 0 {
		goto bL
	}
	cL = af*10 + ag - 48
	aX = aw + S
	cM = base.B2i32(uint32(aX) < uint32(j))
	if uint32(aX) < uint32(j) {
		cF = cM
		bJ = aw
		af = cL
		S = aX
		bK = bN
		goto at
	}
	cN = cM
	ak = cL
	cO = aX
	cP = bN
	goto aQ
bL:
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	m.StepsLeft = b
	return -200
aR:
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak < 0 {
		goto bM
	}
	if ak == 0 {
		an = j
		ao = ad
		goto b
	}
	cQ = ak * o
	*(*int32)(unsafe.Add(a, uint32(g))) = cQ
	cR = cQ
	goto aS
bM:
	m.StepsLeft = b
	return -200
aU:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(ap))) = ac
	m.StepsLeft = b
	return 0
aV:
	e6 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	a8 = e6
	goto aW
aX:
	m.StepsLeft = b - 1
	e8 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, ax, 12, c)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		s = aY
		t = aZ
		u = a8
		v = g
		w = a0
		x = ax
		y = a1
		z = a2
		A = a3
		B = a4
		C = bO
		D = o
		E = a5
		F = a6
		G = a7
		H = 9
		goto a
	}
	a9 = e8
	goto aY
aZ:
	c1 = -215
	goto a0
a2:
	c2 = bj
	goto a3
a4:
	c8 = base.B2i32(uint32(bP) < uint32(r))
	if c8 != 0 {
		c9 = c8
		bp = c + 20
		bq = c + 12
		ay = c + 8
		goto a5
	}
	an = r
	ao = al
	goto b
a7:
	fe = *(*int32)(unsafe.Add(a, uint32(ay)))
	br = base.B2i32(fe != 1)
	goto a8
a9:
	if br != 0 {
		fh = *(*int32)(unsafe.Add(a, uint32(bp)))
		bs = fh
		goto ba
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bX = br
	am = fg
	az = 1
	goto bf
bb:
	m.StepsLeft = b - 1
	fj = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, K, r, c)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		s = K
		t = r
		u = bs
		v = bp
		w = bV
		x = bW
		y = bq
		z = bo
		A = ay
		B = bQ
		C = al
		D = bR
		E = bS
		F = bT
		G = bU
		H = 10
		goto a
	}
	db = fj
	goto bc
bd:
	dc = bW
	goto be
bg:
	dd = bX
	goto bh
bi:
	de = fn
	goto bj
bk:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(k == 11) != 0 {
		goto bN
	}
	df = az
bO:
	bY = df
	goto bl
bN:
	m.StepsLeft = b - 1
	fr = Fn8958(m, K, r, c)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		s = K
		t = r
		u = bX
		v = bp
		w = am
		x = az
		y = bq
		z = bo
		A = ay
		B = bQ
		C = al
		D = bR
		E = bS
		F = bT
		G = bU
		H = 11
		goto a
	}
	df = fr
	goto bO
bm:
	Z = K + bY
	if am == bo {
		bZ = K
		b0 = Z
		goto f
	}
	if am == 41 {
		bZ = K
		b0 = Z
		goto f
	}
	fu = base.B2i32(uint32(Z) < uint32(r))
	if uint32(Z) < uint32(r) {
		K = Z
		da = fu
		bV = am
		bW = Z
		goto a6
	}
	dg = Z
	dh = Z
	goto bn
bo:
	an = r
	ao = al
	goto b
bp:
	di = bZ
	goto bq
br:
	dj = am
	goto bs
bt:
	fy = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq+44))) = an
	*(*int32)(unsafe.Add(a, uint32(aq+40))) = fy
	goto bu
bv:
	m.StepsLeft = b
	return b1
}
func Fn9693(m *base.Module, l0 int32) int32 {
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
	er = Fn4608(m, G)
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
	eu = *(*int32)(unsafe.Add(a, _consts[0]))
	if eu <= cw {
		ao = 0
		goto k
	}
	ev = *(*int32)(unsafe.Add(a, uint32(cw<<4)+uint32(_consts[1])))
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
	eM = Fn4652(m, n, H, e)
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
	eW = *(*int32)(unsafe.Add(a, _consts[94]))
	aY = eW
	goto V
W:
	m.StepsLeft = b - 1
	Fn5083(m, aY, 25252790, 0)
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
	e1 = *(*int32)(unsafe.Add(a, _consts[3]))
	e2 = *(*int32)(unsafe.Add(a, _consts[95]))
	a1 = e1
	aF = e2
	goto aa
ab:
	m.StepsLeft = b - 1
	e4 = Fn9524(m, a1, 0, aj, aF)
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
	fx = Fn4652(m, d, t, e)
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
	dc = 25165932
bq:
	a7 = dc
	aH = Y - h
	aI = Z + 32
	goto av
bp:
	dc = 25306218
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
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 4464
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
	f3 = Fn9411(m, bY, bW, a9)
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
	b6 = 25306232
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
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 4464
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
	gP = Fn9411(m, b8, b6, bk)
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
	cm = 27868448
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
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 4464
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
	hC = Fn9411(m, co, cm, bq)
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
	hU = Fn4640(m, s, cp)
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
func Fn9749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, eJ, eK, eL, eM, eN, C, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, ab, K, G, cX, bK, cY, bL, aA, ac, aV, ad, eZ, e0, e1 int32
	var e2, e3, e4, e5, k, e6, e7, cZ, aW, g, e8, c0, e9, fa, c1, bM int32
	var c2, fb, fc, aB, aC, aD, fd, fe, c3, bN, ff, fg, fh, fi, fj, c4 int32
	var fk, fl, ar, c5, fm, fn, fo, fp, fq, fr, fs, bO, ft, c6, aX, c7 int32
	var fu, aY, fv, c8, fw, fx, bP, fy, aE, c9, fz, fA, bQ, fB, fC, da int32
	var fD, db, fE, dc, dd, de, fF, fG, fH, fI, fJ, fK, df, fL, fM, fN int32
	var bR, fO, aZ, fP, dg, E, c, fQ, dh, fR, as, bS, fS, bT, a0, fT int32
	var fU, ai, aF, bU, d, e, fV, di, fW, fX, dj, fY, bV, fZ, dk, f0 int32
	var ae, a1, f1, dl, f2, f3, dm, f4, dn, aG, a2, h, f5, do, f6, bW int32
	var f7, f8, f9, ga, gb, a3, gc, gd, ge, gf, at, a4, dp, dq, gg, gh int32
	var gi, gj, gk, gl, gm, bX, gn, gp, dr, aH, aj, gq, gr, ds, gs, gt int32
	var dt, a5, gu, du, gv, gw, bY, bZ, gx, dv, gy, gz, dw, dx, dy, dz int32
	var gA, gB, gC, gD, gE, gF, a6, gG, gH, gI, dA, gJ, b0, gK, dB, b1 int32
	var B, gL, gM, gN, O, gO, P, gP, dC, dD, dE, a7, b2, b3, gQ, gR int32
	var gS, dF, dG, dH, gT, dI, af, dJ, i, l, gU, a8, gV, gW, a9, gX int32
	var gY, gZ, b4, g0, aI, g1, g2, ba, bb, ag, g3, g4, g5, dK, g6, dL int32
	var bc, bd, g7, be, g8, g9, ha, dM, hb, dN, ak, bf, hc, bg, hd, he int32
	var hf, hg, dO, hh, dP, dQ, dR, bh, hi, dS, hj, aJ, dT, bi, aK, hk int32
	var aL, hl, dU, hm, hn, dV, dW, dX, b5, bj, bk, ho, dY, b6, bl, aM int32
	var aN, hp, hq, hr, dZ, d0, d1, d2, d3, hs, b7, b8, aO, aP, ht, d4 int32
	var d5, hu, hv, al, b9, ah, au, d6, ca, am, av, I, d7, d8, d9, ea int32
	var aw, ax, cb, eb, ec, ed, hw, cc, ee, cd, ef, eg, hx, eh, ei, ej int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, hy, hz, hA, ek, Q, R, S int32
	var T, U, V, W, X, L, hB, bm, cn, co, cp, cq, cr, cs, ct, cu int32
	var hC, hD, hE, el, cv, cw, cx, cy, cz, cA, cB, cC, hF, hG, bn, hH int32
	var hI, hJ, aQ, bo, bp, bq, br, bs, bt, bu, bv, bw, hK, hL, hM, hN int32
	var hO, hP, cD, hQ, hR, hS, bx, cE, cF, hT, hU, hV, hW, hX, hY, hZ int32
	var cG, h0, em, h1, h2, cH, h3, en, h4, h5, eo, ep, h6, h7, h8, h9 int32
	var ia, ib, cI, ic, id, ie, ig, ih, n, o, p, q, r, s, t, u int32
	var v, w, x, ii, ij, ik, il, im, in, D, io, ip, iq int32
	var cJ, ir, is, it, f, H, j, an, by, iu, eq, J, bz, er, bA, es int64
	var et, eu, ev, bB, ew, aR, ex, bC, cK, bD, ey, ez, eA, ay, eB, eC int64
	var cL, aS, cM, ao, cN, iv, bE, eD, aT, cO, cP, eE, eF, bF, F, az int64
	var eG, aU, eH, ap, eI, iw, aq, bG, cQ, Y, Z, aa, cR, cS, cT, cU int64
	var cV, cW, bH, bI, bJ, y, z, A int64
	N = 0
	cJ = 0
	eJ = m.G1
	if eJ == 2 {
		goto m
	}
	ab = l0
	K = l1
	G = l2
	f = cJ
	cX = N
	bK = N
	cY = N
	H = cJ
	j = cJ
	bL = N
	aA = N
	ac = N
	aV = N
	ad = N
n:
	eZ = m.G1
	if eZ == 2 {
		goto o
	}
	k = N
p:
	e6 = m.G1
	if e6 == 0 {
		goto q
	}
	aW = cX
	g = cY
r:
	e8 = m.G1
	if e8 == 0 {
		goto s
	}
	aB = aW
	aC = bK
	aD = bL
t:
	fd = m.G1
	if fd|aC == 0 {
		goto u
	}
	fe = m.G1
	c3 = 0
	if base.B2i32(fe == c3)|base.B2i32(k == c3) != 0 {
		goto v
	}
	aZ = aV
w:
	fP = m.G1
	if fP == 0 {
		goto x
	}
	E = ab
	c = aZ
e:
	fQ = m.G1
	if fQ == 0 {
		goto y
	}
	ai = K
	aF = aB
	bU = aC
	d = aD
	e = aA
z:
	fV = m.G1
	if aF != 0 {
		goto A
	}
	di = 1
B:
	if di != 0 {
		goto C
	}
	dk = aF
D:
	f0 = m.G1
	if f0 == 0 {
		goto E
	}
	ae = dk
	a1 = bU
F:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(k == 2) != 0 {
		goto G
	}
	dm = a1
H:
	f4 = m.G1
	if f4 == 0 {
		goto I
	}
	aG = dm
	a2 = ac
	h = ad
J:
	f5 = m.G1
	if h != 0 {
		goto K
	}
	do = 1
L:
	if do != 0 {
		goto M
	}
	b1 = aG
	B = a2
N:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(k == 4) != 0 {
		goto O
	}
	O = ai
P:
	gO = m.G1
	if gO != 0 {
		goto Q
	}
	P = O - 1
R:
	gP = m.G1
	if gP == 0 {
		goto S
	}
	a7 = E
	b2 = O
	b3 = G
T:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(k == 5) != 0 {
		goto U
	}
V:
	gS = m.G1
	if gS == 0 {
		goto W
	}
	dF = a7
	dG = b2
	dH = b3
X:
	gT = m.G1
	if gT != 0 {
		goto Y
	}
	dI = 0
Z:
	af = dF
	dJ = dG
	i = dH
	l = dI
aa:
	gU = m.G1
	if gU == 0 {
		goto ab
	}
	a8 = dJ
	an = H
ac:
	gV = m.G1
	if gV == 0 {
		goto ad
	}
	a9 = a8
ae:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(k == 6) != 0 {
		goto af
	}
	b4 = a9
ag:
	g0 = m.G1
	if g0 != 0 {
		goto ah
	}
	aI = base.B2i32(b4 == 0)
ai:
	g1 = m.G1
	if g1 == 0 {
		goto aj
	}
	ba = af
	bb = aI
	ag = P
ak:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(k == 7) != 0 {
		goto al
	}
	dK = ba
am:
	g6 = m.G1
	if g6 == 0 {
		goto an
	}
	bc = dK
	bd = bb
	by = an
ao:
	g7 = m.G1
	if g7 == 0 {
		goto ap
	}
	be = bd
aq:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(k == 8) != 0 {
		goto ar
	}
as:
	ha = m.G1
	if ha == 0 {
		goto at
	}
	eq = by
au:
	dM = be
	J = eq
av:
	hb = m.G1
	if hb == 0 {
		goto aw
	}
	ak = bc
	bf = dM
	bz = j
ax:
	hc = m.G1
	if hc == 0 {
		goto ay
	}
	bg = bf
az:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(k == 9) != 0 {
		goto aA
	}
aB:
	hf = m.G1
	if hf == 0 {
		goto aC
	}
	dP = bg
	et = f
	eu = bz
	dQ = d
aD:
	dR = dP
	ev = et
	bB = eu
	bh = dQ
aE:
	hi = m.G1
	if hi == 0 {
		goto aF
	}
	aJ = ak
	dT = dR
	bC = ev
	bi = ag
	cK = J
	bD = bB
	aK = bh
aG:
	hk = m.G1
	if hk != 0 {
		goto aH
	}
	aL = g + 16
aI:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(k == 10) != 0 {
		goto aJ
	}
aK:
	hn = m.G1
	if hn == 0 {
		goto aL
	}
	dW = aJ
	ez = cK
aM:
	dX = dW
	b5 = aL
	eA = bC
	bj = bi
	ay = ez
	eB = bD
	bk = aK
aN:
	ho = m.G1
	if ho == 0 {
		goto aO
	}
	b6 = dX
	bl = b5
	cM = eA
	aM = bj
	ao = ay
	cN = eB
	aN = bk
aP:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(k == 11) != 0 {
		goto aQ
	}
	bE = cN
aR:
	hr = m.G1
	if hr == 0 {
		goto aS
	}
	d0 = b6
	d1 = bl
	cO = cM
	d2 = aM
	cP = ao
	eE = bE
	d3 = aN
aT:
	hs = m.G1
	if hs != 0 {
		goto aU
	}
	eF = cO - cP
aV:
	b7 = d0
	b8 = d1
	bF = cO
	aO = d2
	F = cP
	az = eF
	aP = d3
f:
	ht = m.G1
	if ht == 0 {
		goto aW
	}
	ce = b7
	cf = b8
	cg = i
	bG = bF
	ch = l
	ci = aO
	cQ = az
	cj = aP
	ck = e
	cl = c
	cm = h
aX:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(k == 12) != 0 {
		goto aY
	}
	ek = cf
aZ:
	Q = ce
	R = cg
	Y = bG
	S = ch
	T = ci
	Z = F
	aa = cQ
	U = cj
	V = ck
	W = cl
	X = cm
	L = ek
b:
	hB = m.G1
	if hB == 0 {
		goto a0
	}
	bm = Q
	cn = L
	co = R
	cR = Y
	cp = S
	cq = T
	cS = Z
	cT = aa
	cr = U
	cs = V
	ct = W
	cu = X
a1:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(k == 13) != 0 {
		goto a2
	}
a3:
	hE = m.G1
	if hE == 0 {
		goto a4
	}
	el = bm
	cv = cn
	cw = co
	cU = cR
	cx = cp
	cy = cq
	cV = cS
	cW = cT
	cz = cr
	cA = cs
	cB = ct
	cC = cu
a5:
	hF = m.G1
	if hF == 0 {
		goto a6
	}
	bn = el
a7:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(k == 14) != 0 {
		goto a8
	}
a9:
	hJ = m.G1
	if hJ == 0 {
		goto ba
	}
	aQ = bn
	bo = cv
	bp = cw
	bH = cU
	bq = cx
	br = cy
	bI = cV
	bJ = cW
	bs = cz
	bt = cA
	bu = B
	bv = cB
	bw = cC
c:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(k == 15) != 0 {
		goto bb
	}
bc:
	ih = m.G1
	if ih == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 68
	eN = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(C)))
	eP = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ir = *(*int64)(unsafe.Add(a, uint32(C)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(C)+20))
	eR = *(*int32)(unsafe.Add(a, uint32(C)+24))
	eS = *(*int32)(unsafe.Add(a, uint32(C)+28))
	is = *(*int64)(unsafe.Add(a, uint32(C)+32))
	it = *(*int64)(unsafe.Add(a, uint32(C)+40))
	eT = *(*int32)(unsafe.Add(a, uint32(C)+48))
	eU = *(*int32)(unsafe.Add(a, uint32(C)+52))
	eV = *(*int32)(unsafe.Add(a, uint32(C)+56))
	eW = *(*int32)(unsafe.Add(a, uint32(C)+60))
	eX = *(*int32)(unsafe.Add(a, uint32(C)+64))
	eY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ab = eO
	K = eY
	G = eP
	f = ir
	cX = eQ
	bK = eR
	cY = eS
	H = is
	j = it
	bL = eT
	aA = eU
	ac = eV
	aV = eW
	ad = eX
	goto n
a:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = x
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(D))) = n
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = w
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 68
	m.StepsLeft = b
	return 0
o:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	k = e5
	goto p
q:
	e7 = m.G0
	cZ = e7 - 48
	m.G0 = cZ
	aW = base.B2i32(ab <= 0)
	g = cZ
	goto r
s:
	if aW != 0 {
		aQ = ab
		bo = K
		bp = G
		bH = f
		bq = aW
		br = bK
		bI = H
		bJ = j
		bs = bL
		bt = aA
		bu = ac
		bv = aV
		bw = ad
		goto c
	}
	c0 = 2
	e9 = *(*int32)(unsafe.Add(a, uint32(ab<<(uint(c0)%32)+K-4)))
	fa = m.G0
	c1 = 16
	bM = fa - c1
	m.G0 = bM
	m.StepsLeft = b - 1
	c2 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = c2
	fb = *(*int32)(unsafe.Add(a, uint32(c2+8)))
	m.StepsLeft = b - 1
	fc = Fn10831(m, fb)
	a = m.M
	b = m.StepsLeft
	m.G0 = bM + c1
	aB = e9
	aC = fc
	aD = c0
	goto t
u:
	E = ab
	c = 2
	goto e
v:
	bN = 0
	ff = m.G1
	if ff == 2 {
		goto be
	}
	ar = aB
	c5 = bN
bf:
	fm = m.G1
	if fm == 2 {
		goto bg
	}
	bO = bN
bh:
	ft = m.G1
	if ft == 0 {
		goto bi
	}
	aX = c5
	c7 = bN
bj:
	fu = m.G1
	if fu == 0 {
		goto bk
	}
	aY = aX
bl:
	fv = m.G1
	c8 = 0
	if base.B2i32(fv == c8)|base.B2i32(bO == c8) != 0 {
		goto bm
	}
	bP = ar
bn:
	fy = m.G1
	if fy == 0 {
		goto bo
	}
	aE = bP
	c9 = aY
bp:
	fz = m.G1
	if fz == 0 {
		goto bq
	}
	bQ = c9
br:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(bO == 1) != 0 {
		goto bs
	}
	db = aE
bt:
	fE = m.G1
	if fE == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fO = m.G1
	if fO == 1 {
		n = ab
		o = K
		p = G
		y = f
		q = aB
		r = aC
		z = H
		A = j
		s = aD
		t = aA
		u = ac
		v = aV
		w = ad
		x = 0
		goto a
	}
	aZ = bR
	goto w
be:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 8
	fj = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(c4)))
	fl = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	ar = fk
	c5 = fl
	goto bf
g:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = de
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dc
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = dd
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 8
	bR = 0
	goto d
bg:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	bO = fs
	goto bh
bi:
	c6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	aX = c6
	c7 = c6 & 32768
	goto bj
bk:
	if c7 != 0 {
		aE = ar
		c9 = aX
		goto bp
	}
	aY = int32(uint32(aX)>>16) & 15
	goto bl
bm:
	m.StepsLeft = b - 1
	fw = Fn6003(m, ar, aY)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		dc = ar
		dd = aY
		de = 0
		goto g
	}
	bP = fw
	goto bn
bo:
	bR = bP
	goto d
bq:
	fA = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	bQ = fA
	goto br
bs:
	m.StepsLeft = b - 1
	fC = Fn6003(m, aE, bQ)
	a = m.M
	b = m.StepsLeft
	da = 1
	fD = m.G1
	if fD == da {
		dc = aE
		dd = bQ
		de = da
		goto g
	}
	db = fC
	goto bt
bu:
	bR = db
	goto d
x:
	dg = ab - 1
	if dg != 0 {
		E = dg
		c = aZ
		goto e
	}
	aQ = 0
	bo = K
	bp = G
	bH = f
	bq = aB
	br = aC
	bI = H
	bJ = j
	bs = aD
	bt = aA
	bu = ac
	bv = aZ
	bw = ad
	goto c
y:
	dh = 2
	if uint32(dh) <= uint32(E) {
		goto bv
	}
	as = 1
	bS = aD
bw:
	if uint32(E) <= uint32(as) {
		bT = dh
		a0 = as
		goto bx
	}
	fS = *(*int32)(unsafe.Add(a, uint32(as<<2+K)))
	bT = fS
	a0 = as + 1
bx:
	if a0 != E {
		aQ = E
		bo = K
		bp = G
		bH = f
		bq = as
		br = a0
		bI = H
		bJ = j
		bs = bS
		bt = bT
		bu = ac
		bv = c
		bw = ad
		goto c
	}
	fT = *(*int32)(unsafe.Add(a, _consts[96]))
	fU = *(*int32)(unsafe.Add(a, uint32(K)))
	ai = fU
	aF = fT
	bU = a0
	d = bS
	e = bT
	goto z
bv:
	fR = *(*int32)(unsafe.Add(a, uint32(K+4)))
	as = 2
	bS = fR
	goto bw
A:
	di = fV
	goto B
C:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(k == 1) != 0 {
		goto by
	}
	bV = aF
bz:
	fZ = m.G1
	if fZ == 0 {
		goto bA
	}
bB:
	dk = bV
	goto D
by:
	m.StepsLeft = b - 1
	fX = Fn9997(m, 25174788, 9)
	a = m.M
	b = m.StepsLeft
	dj = 1
	fY = m.G1
	if fY == dj {
		n = E
		o = ai
		p = G
		y = f
		q = aF
		r = bU
		z = H
		A = j
		s = d
		t = e
		u = ac
		v = c
		w = ad
		x = dj
		goto a
	}
	bV = fX
	goto bz
bA:
	*(*int32)(unsafe.Add(a, _consts[96])) = bV
	goto bB
E:
	ae = 1
	a1 = g + 16
	goto F
G:
	dl = 1
	m.StepsLeft = b - 1
	f2 = Fn4499(m, c, 28512228, 0, dl, a1)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == dl {
		n = E
		o = ai
		p = G
		y = f
		q = ae
		r = a1
		z = H
		A = j
		s = d
		t = e
		u = ac
		v = c
		w = ad
		x = 2
		goto a
	}
	dm = f2
	goto H
I:
	dn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aG = dn
	a2 = 1
	h = base.B2i32(dn == 10)
	goto J
K:
	do = f5
	goto L
M:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(k == 3) != 0 {
		goto bC
	}
	b0 = aG
bD:
	gK = m.G1
	if gK != 0 {
		goto bE
	}
	dB = base.B2i32(b0 != 0)
bF:
	b1 = b0
	B = dB
	goto N
bC:
	bW = 0
	f7 = m.G1
	if f7 == 2 {
		goto bG
	}
	at = aG
	a4 = 25174788
	dp = bW
	dq = bW
bH:
	gg = m.G1
	if gg == 2 {
		goto bI
	}
	bX = bW
bJ:
	gn = m.G1
	if gn == 0 {
		goto bK
	}
	aH = dp
	aj = dq
bL:
	gq = m.G1
	if gq == 0 {
		goto bM
	}
	gr = m.G1
	ds = 0
	if base.B2i32(gr == ds)|base.B2i32(bX == ds) != 0 {
		goto bN
	}
bO:
	gt = m.G1
	if gt != 0 {
		goto bP
	}
	dt = base.B2i32(at != 2)
bQ:
	a5 = dt
h:
	gu = m.G1
	if gu == 0 {
		goto bR
	}
	du = a5
bS:
	gv = m.G1
	if gv == 0 {
		goto bT
	}
	bY = at
	bZ = a4
bU:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(bX == 1) != 0 {
		goto bV
	}
bW:
	gz = m.G1
	if gz == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gJ = m.G1
	if gJ == 1 {
		n = E
		o = ai
		p = G
		y = f
		q = ae
		r = aG
		z = H
		A = j
		s = d
		t = e
		u = a2
		v = c
		w = h
		x = 3
		goto a
	}
	b0 = dA
	goto bD
bG:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 16
	gb = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(a3)))
	gd = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	at = gc
	a4 = gd
	dp = gf
	dq = ge
	goto bH
j:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = dz
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = dw
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = dx
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = dy
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 16
	dA = 0
	goto i
bI:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	bX = gm
	goto bJ
bK:
	gp = m.G0
	dr = gp - 32
	m.G0 = dr
	aH = 1
	aj = dr
	goto bL
bM:
	switch at {
	case 0:
		goto bY
	default:
	case 6:
		a5 = aH
		goto h
	}
	du = aH
	goto bS
bY:
	a5 = 0
	goto h
bN:
	m.StepsLeft = b - 1
	Fn5101(m, 27762816, aj)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		dw = at
		dx = a4
		dy = aH
		dz = 0
		goto j
	}
	goto bO
bP:
	dt = aH
	goto bQ
bR:
	m.G0 = aj + 32
	dA = a5
	goto i
bT:
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = at
	gw = *(*int32)(unsafe.Add(a, _consts[46]))
	bY = gw
	bZ = aj + 16
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn5083(m, bY, 27762816, bZ)
	a = m.M
	b = m.StepsLeft
	dv = 1
	gy = m.G1
	if gy == dv {
		dw = bY
		dx = bZ
		dy = du
		dz = dv
		goto j
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	dB = a2
	goto bF
O:
	m.StepsLeft = b - 1
	gM = Fn7674(m, ai)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		n = E
		o = ai
		p = G
		y = f
		q = ae
		r = b1
		z = H
		A = j
		s = d
		t = e
		u = B
		v = c
		w = h
		x = 4
		goto a
	}
	O = gM
	goto P
Q:
	P = b1
	goto R
S:
	switch P {
	case 0:
		af = E
		dJ = O
		i = G
		l = ae
		goto aa
	default:
	case 2:
		dF = E
		dG = O
		dH = G
		goto X
	}
	dC = *(*int32)(unsafe.Add(a, _consts[46]))
	dD = base.B2i32(O&1 == 0)
	if O&1 == 0 {
		bm = dC
		cn = O
		co = dD
		cR = f
		cp = ae
		cq = P
		cS = H
		cT = j
		cr = d
		cs = e
		ct = c
		cu = h
		goto a1
	}
	dE = O >> 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dE
	a7 = dC
	b2 = dE
	b3 = dD
	goto T
U:
	m.StepsLeft = b - 1
	Fn5083(m, a7, 25284908, g)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		n = a7
		o = b2
		p = b3
		y = f
		q = ae
		r = P
		z = H
		A = j
		s = d
		t = e
		u = B
		v = c
		w = h
		x = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	dI = ae
	goto Z
ab:
	a8 = base.B2i32(uint32(af) < 2)
	an = 0
	goto ac
ad:
	if a8 != 0 {
		dX = af
		b5 = a8
		eA = f
		bj = P
		ay = an
		eB = j
		bk = d
		goto aN
	}
	gW = *(*int32)(unsafe.Add(a, _consts[97]))
	a9 = gW
	goto ae
af:
	m.StepsLeft = b - 1
	gY = Fn7645(m, d, a9)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		n = af
		o = a9
		p = i
		y = f
		q = l
		r = P
		z = an
		A = j
		s = d
		t = e
		u = B
		v = c
		w = h
		x = 6
		goto a
	}
	b4 = gY
	goto ag
ah:
	aI = b4
	goto ai
aj:
	if aI != 0 {
		aJ = af
		dT = aI
		bC = f
		bi = P
		cK = an
		bD = j
		aK = d
		goto aG
	}
	g2 = base.B2i32(af == 3)
	if af == 3 {
		el = g2
		cv = aI
		cw = i
		cU = f
		cx = l
		cy = P
		cV = an
		cW = j
		cz = d
		cA = e
		cB = c
		cC = h
		goto a5
	}
	ba = g + 36
	bb = g + 40
	ag = g + 44
	goto ak
al:
	m.StepsLeft = b - 1
	g4 = Fn8605(m, d, ag, bb, ba)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		n = ba
		o = bb
		p = i
		y = f
		q = l
		r = ag
		z = an
		A = j
		s = d
		t = e
		u = B
		v = c
		w = h
		x = 7
		goto a
	}
	dK = g4
	goto am
an:
	dL = *(*int32)(unsafe.Add(a, uint32(g)+44))
	bc = dL
	bd = base.B2i32(dL == 2)
	by = 0
	goto ao
ap:
	if bd != 0 {
		dM = bd
		J = by
		goto av
	}
	be = g + 16
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn9861(m, be, bc, d)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		n = bc
		o = be
		p = i
		y = f
		q = l
		r = ag
		z = by
		A = j
		s = d
		t = e
		u = B
		v = c
		w = h
		x = 8
		goto a
	}
	goto as
at:
	iu = *(*int64)(unsafe.Add(a, uint32(g)+16))
	eq = iu
	goto au
aw:
	dN = *(*int32)(unsafe.Add(a, uint32(g)+40))
	ak = dN
	bf = base.B2i32(dN == 2)
	bz = J
	goto ax
ay:
	if bf != 0 {
		dR = bf
		ev = f
		bB = bz
		bh = d
		goto aE
	}
	bg = g + 16
	goto az
aA:
	m.StepsLeft = b - 1
	Fn9861(m, bg, ak, d)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		n = ak
		o = bg
		p = i
		y = f
		q = l
		r = ag
		z = J
		A = bz
		s = d
		t = e
		u = B
		v = c
		w = h
		x = 9
		goto a
	}
	goto aB
aC:
	hg = *(*int32)(unsafe.Add(a, uint32(g)+36))
	dO = base.B2i32(hg == 0)
	er = *(*int64)(unsafe.Add(a, uint32(g)+16))
	bA = er + base.I64_extend_i32_u(dO&base.B2i32(er != -1))
	hh = base.B2i32(uint64(J) < uint64(bA))
	if uint64(J) < uint64(bA) {
		goto bZ
	}
	es = J
b0:
	dP = hh
	et = bA
	eu = es
	dQ = dO
	goto aD
bZ:
	es = bA
	goto b0
aF:
	dS = 2
	ew = int64(*(*int32)(unsafe.Add(a, uint32(i+12))))
	if ew < 0 {
		goto b1
	}
	aR = ew << 3
b2:
	if uint64(aR) < uint64(J) {
		Q = ak
		R = i
		Y = aR
		S = l
		T = ag
		Z = J
		aa = bB
		U = bh
		V = e
		W = c
		X = h
		L = dS
		goto b
	}
	hj = base.B2i32(ak == 2)
	if ak == 2 {
		goto b3
	}
	ex = bB
b4:
	b7 = hj
	b8 = dS
	bF = aR
	aO = ag
	F = J
	az = ex - J
	aP = bh
	goto f
b1:
	aR = -1
	goto b2
b3:
	ex = aR
	goto b4
aH:
	aL = dT
	goto aI
aJ:
	dU = 10
	m.StepsLeft = b - 1
	Fn9861(m, aL, aK, dU)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		n = aJ
		o = aL
		p = i
		y = bC
		q = l
		r = bi
		z = cK
		A = bD
		s = aK
		t = e
		u = B
		v = c
		w = h
		x = dU
		goto a
	}
	goto aK
aL:
	ey = *(*int64)(unsafe.Add(a, uint32(g)+16))
	dV = base.B2i32(aJ == 3)
	if aJ == 3 {
		b6 = dV
		bl = aL
		cM = bC
		aM = bi
		ao = ey
		cN = bD
		aN = aK
		goto aP
	}
	dW = dV
	ez = ey
	goto aM
aO:
	eC = int64(*(*int32)(unsafe.Add(a, uint32(i+12))))
	cL = eC << 3
	if eC < 0 {
		goto b5
	}
	aS = cL
b6:
	dY = base.B2i32(uint64(ay) < uint64(aS))
	if uint64(ay) < uint64(aS) {
		d0 = dY
		d1 = b5
		cO = aS
		d2 = bj
		cP = ay
		eE = cL
		d3 = bk
		goto aT
	}
	Q = dY
	R = i
	Y = aS
	S = l
	T = bj
	Z = ay
	aa = cL
	U = bk
	V = e
	W = c
	X = h
	L = 2
	goto b
b5:
	aS = -1
	goto b6
aQ:
	m.StepsLeft = b - 1
	iv = Fn9862(m, e)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		n = b6
		o = bl
		p = i
		y = cM
		q = l
		r = aM
		z = ao
		A = cN
		s = aN
		t = e
		u = B
		v = c
		w = h
		x = 11
		goto a
	}
	bE = iv
	goto aR
aS:
	eD = int64(*(*int32)(unsafe.Add(a, uint32(i+12))))
	if eD < 0 {
		goto b7
	}
	aT = eD << 3
b8:
	dZ = base.B2i32(uint64(ao) < uint64(aT))
	if uint64(ao) < uint64(aT) {
		b7 = dZ
		b8 = bl
		bF = aT
		aO = aM
		F = ao
		az = bE
		aP = aN
		goto f
	}
	Q = dZ
	R = i
	Y = aT
	S = l
	T = aM
	Z = ao
	aa = bE
	U = aN
	V = e
	W = c
	X = h
	L = 2
	goto b
b7:
	aT = -1
	goto b8
aU:
	eF = eE
	goto aV
aW:
	eG = bF - F
	if uint64(az) < uint64(eG) {
		goto b9
	}
	aU = eG
ca:
	d4 = base.B2i32(aU != 0)
	if d4 == 0 {
		Q = d4
		R = i
		Y = aU
		S = l
		T = aO
		Z = F
		aa = az
		U = aP
		V = e
		W = c
		X = h
		L = 2
		goto b
	}
	d5 = i + 16
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if hu&32 != 0 {
		goto cb
	}
	al = d5
cc:
	eH = 3
	b9 = base.I32_wrap_i64(int64(uint64(F) >> (uint(eH) % 64)))
	ap = aU + F - 1
	ah = base.I32_wrap_i64(int64(uint64(ap) >> (uint(eH) % 64)))
	if ah < b9 {
		Q = b9
		R = i
		Y = aU
		S = l
		T = aO
		Z = F
		aa = ap
		U = aP
		V = al
		W = ah
		X = h
		L = 2
		goto b
	}
	eI = 0 - base.I64_extend_i32_u(l)
	if l != 0 {
		goto cd
	}
	au = 0
ce:
	d6 = 7
	ca = b9
	am = base.I32_wrap_i64(F) & d6
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = ca + al
	I = 0 - ca
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = ah + I
	if am != 0 {
		aw = av
		ax = I
		goto k
	}
	if d7 < 8 {
		aw = av
		ax = I
		goto k
	}
	d8 = 8
	d9 = av + d8
	ea = I - d8
	iw = *(*int64)(unsafe.Add(a, uint32(av)))
	if iw == eI {
		av = d9
		I = ea
		goto cg
	}
	aw = d9
	ax = ea
k:
	if d7 != 0 {
		goto ch
	}
	cb = base.I32_wrap_i64(ap) & d6
ci:
	if B != 0 {
		goto cj
	}
	ec = 255
	ed = ec << (uint(cb^7) % 32) & int32(uint32(ec)>>(uint(am)%32))
ck:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	cc = ed & (au ^ hw)
	if cc != 0 {
		goto cl
	}
	ee = 0
	cd = 1 - I
	if cd <= ah {
		ca = cd
		am = ee
		goto cf
	}
	Q = cd
	R = I
	Y = eI
	S = aw
	T = ee
	Z = F
	aa = ap
	U = ax
	V = al
	W = ah
	X = au
	L = 2
	goto b
b9:
	aU = az
	goto ca
cb:
	hv = *(*int32)(unsafe.Add(a, uint32(d5)))
	al = hv
	goto cc
cd:
	au = 255
	goto ce
cl:
	ef = 2
	if B != 0 {
		goto cm
	}
	eg = 7 - (base.I32_clz(cc) ^ 31)
cn:
	aq = base.I64_extend_i32_u(eg) + base.I64_extend_i32_s(0-I)<<3
	hx = base.B2i32(aq == -1)
	if aq == -1 {
		Q = hx
		R = I
		Y = aq
		S = aw
		T = am
		Z = F
		aa = ap
		U = ax
		V = al
		W = ah
		X = au
		L = ef
		goto b
	}
	eh = base.B2i32(1073741823 < uint64(aq))
	if eh == 0 {
		goto co
	}
	ce = eh
	cf = ef
	cg = I
	bG = aq
	ch = aw
	ci = am
	cQ = ap
	cj = ax
	ck = al
	cl = ah
	cm = au
	goto aX
ch:
	cb = 7
	goto ci
cj:
	eb = 255
	ed = eb << (uint(am) % 32) & int32(uint32(eb)>>(uint(cb^7)%32))
	goto ck
cm:
	eg = base.I32_ctz(cc)
	goto cn
co:
	ei = 1
	ej = base.I32_wrap_i64(aq) << (uint(ei) % 32)
	Q = ej
	R = I
	Y = aq
	S = aw
	T = am
	Z = F
	aa = ap
	U = ax
	V = al
	W = ah
	X = au
	L = ej | ei
	goto b
aY:
	m.StepsLeft = b - 1
	hz = Fn4264(m, bG)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		n = ce
		o = cf
		p = cg
		y = bG
		q = ch
		r = ci
		z = F
		A = cQ
		s = cj
		t = ck
		u = B
		v = cl
		w = cm
		x = 12
		goto a
	}
	ek = hz
	goto aZ
a0:
	m.G0 = g + 48
	m.StepsLeft = b
	return L
a2:
	m.StepsLeft = b - 1
	Fn5083(m, bm, 25183588, 0)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		n = bm
		o = cn
		p = co
		y = cR
		q = cp
		r = cq
		z = cS
		A = cT
		s = cr
		t = cs
		u = B
		v = ct
		w = cu
		x = 13
		goto a
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	hG = *(*int32)(unsafe.Add(a, _consts[46]))
	bn = hG
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5083(m, bn, 25274816, 0)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		n = bn
		o = cv
		p = cw
		y = cU
		q = cx
		r = cy
		z = cV
		A = cW
		s = cz
		t = cA
		u = B
		v = cB
		w = cC
		x = 14
		goto a
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	hL = m.G1
	if hL == 2 {
		goto cp
	}
	bx = aQ
	cE = 1
	cF = 3
cq:
	hT = m.G1
	if hT == 2 {
		goto cr
	}
	cG = 0
cs:
	h0 = m.G1
	em = 0
	if base.B2i32(h0 == em)|base.B2i32(cG == em) != 0 {
		goto ct
	}
	cH = bx
cu:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(cG == 1) != 0 {
		goto cv
	}
cw:
	h5 = m.G1
	if h5 == 0 {
		goto cx
	}
cy:
	ig = m.G1
	if ig == 1 {
		n = aQ
		o = bo
		p = bp
		y = bH
		q = bq
		r = br
		z = bI
		A = bJ
		s = bs
		t = bt
		u = bu
		v = bv
		w = bw
		x = 15
		goto a
	}
	goto bc
cp:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 12
	hP = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(cD)))
	hR = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	bx = hQ
	cE = hR
	cF = hS
	goto cq
l:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = ep
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = eo
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = cF
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 12
	goto cy
cr:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	cG = hZ
	goto cs
ct:
	m.StepsLeft = b - 1
	h1 = Fn10851(m, bx, cE, cF)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		eo = bx
		ep = 0
		goto l
	}
	cH = h1
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn5257(m, cH)
	a = m.M
	b = m.StepsLeft
	en = 1
	h4 = m.G1
	if h4 == en {
		eo = cH
		ep = en
		goto l
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10380(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Z, c5, c6, c7, c8, c9, C, da, db, dc, dd, de, df, O, n, bx int32
	var by, bz, e, dg, dh, di, dj, dk, dl, dm, d, dn, do, H, b, ao int32
	var v, dp, bA, dq, dr, aW, ds, aa, dt, ap, du, bB, dv, dw, ab, dx int32
	var dy, dz, dA, aq, dB, ar, dC, dD, dE, p, dF, ac, dG, dH, bC, dI int32
	var dJ, dK, dL, dM, aX, dN, bD, dO, dP, dQ, dR, dS, dT, dU, bE, dV int32
	var bF, dW, as, dX, bG, bH, dY, dZ, w, d0, bI, bJ, bK, d1, bL, d2 int32
	var d3, d4, d5, d6, d7, d8, aY, d9, ea, eb, aZ, ec, r, ed, a0, ee int32
	var ef, bM, eg, eh, o, bN, bO, ei, bP, bQ, bR, q, a1, ej, a2, ek int32
	var el, em, en, eo, a3, ep, eq, er, at, P, bS, es, et, eu, ev, ew int32
	var ex, ey, bT, ez, eA, bU, Q, eB, bV, eC, eD, D, eE, bW, bX, eF int32
	var eG, a4, bY, au, a5, ad, a6, bZ, b0, eH, a7, eI, b1, a8, eJ, eK int32
	var eL, eM, eN, eO, a9, eP, eQ, eR, b2, eS, av, eT, eU, aw, eV, b3 int32
	var eW, eX, R, eY, I, b4, eZ, b5, u, x, y, e0, S, T, U, e1 int32
	var ax, ay, V, e2, e3, e4, az, ae, e5, e6, e7, ba, e8, aA, e9, aB int32
	var aC, aD, fa, fb, fc, af, ag, ah, fd, fe, ff, aE, fg, fh, fi, bb int32
	var b6, b7, b8, fj, aF, ai, W, X, fk, fl, fm, aG, fn, b9, ca, bc int32
	var fo, cb, fp, fq, fr, fs, ft, bd, fu, cc, fv, fw, fx, fy, fz, fA int32
	var fB, cd, fC, ce, fD, aH, fE, cf, cg, fF, fG, z, fH, ch, ci, cj int32
	var fI, ck, fJ, fK, fL, fM, fN, fO, fP, be, fQ, fR, fS, bf, fT, bg int32
	var fU, cl, fV, cm, aj, fW, aI, fX, aJ, fY, fZ, cn, f0, f1, co, aK int32
	var aL, cp, f2, f3, bh, f4, f5, f6, f7, f8, bi, f9, ga, gb, ak, cq int32
	var cr, gc, gd, ge, gf, gg, gh, gi, cs, gj, ct, gk, aM, aN, gl, cu int32
	var bj, gm, gn, J, gp, bk, cv, gq, cw, cx, gr, gs, gt, gu, gv, gw int32
	var bl, gx, gy, gz, cy, gA, cz, cA, gB, cB, gC, cC, gD, cD, gE, gF int32
	var gG, gH, gI, gJ, cE, gK, gL, gM, gN, al, gO, f, g, h, i, j int32
	var gP, gQ, gR, gS, gT, gU, E, gV, gW, gX int32
	var cF, gY, gZ, cG, Y, cH, cI, aO, cJ, bm, aP, cK, bn, cL, cM, cN int64
	var s, t, cO, g0, g1, K, cP, cQ, F, am, aQ, cR, aR, cS, A, cT int64
	var B, cU, g2, cV, aS, cW, g3, cX, bo, bp, g4, cY, bq, br, bs, cZ int64
	var bt, c0, bu, g5, c1, L, aT, aU, an, g6, g7, N, c2, c3, G, bv int64
	var aV, g8, c4, bw, k, l int64
	Z = 0
	cF = 0
	c5 = m.G1
	if c5 == 2 {
		goto l
	}
	O = l0
	n = l1
	bx = Z
	by = Z
	bz = Z
	cG = cF
	e = Z
	Y = cF
m:
	dg = m.G1
	if dg == 2 {
		goto n
	}
	d = Z
o:
	dn = m.G1
	if dn == 0 {
		goto p
	}
	b = bx
	ao = by
	v = bz
	aO = cG
q:
	dp = m.G1
	bA = 0
	if base.B2i32(dp == bA)|base.B2i32(d == bA) != 0 {
		goto r
	}
	aW = ao
s:
	ds = m.G1
	if ds != 0 {
		goto t
	}
	aa = base.B2i32(0 <= aW)
u:
	dt = m.G1
	if dt == 0 {
		goto v
	}
	ap = O
	bm = aO
w:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
y:
	dw = m.G1
	if dw == 0 {
		al = n
		goto d
	}
	ab = ap
	aP = bm
z:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
B:
	dz = m.G1
	if dz == 0 {
		goto C
	}
	aq = aa
D:
	dB = m.G1
	if dB == 0 {
		goto E
	}
	ar = ab
	bn = aP
F:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
H:
	dE = m.G1
	if dE == 0 {
		al = n
		goto d
	}
	p = ar
	cL = bn
I:
	dF = m.G1
	if dF == 0 {
		goto J
	}
	ac = aq
	s = cL
	t = Y
K:
	dG = m.G1
	if dG|ac == 0 {
		goto L
	}
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(d == 4) != 0 {
		goto M
	}
	r = ac
N:
	ed = m.G1
	if ed != 0 {
		goto O
	}
	a0 = base.B2i32(r == 0)
P:
	ee = m.G1
	if ee == 0 {
		goto Q
	}
	q = r
	a1 = a0
R:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(d == 5) != 0 {
		goto S
	}
	av = a1
T:
	eT = m.G1
	if eT == 0 {
		goto U
	}
	aw = av
	am = s
V:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(d == 6) != 0 {
		goto W
	}
	R = aw
X:
	eY = m.G1
	if eY == 0 {
		goto Y
	}
	u = q
	x = R
	A = am
	y = e
b:
	e0 = m.G1
	if e0 != 0 {
		goto Z
	}
	cT = base.I64_extend_i32_u(u)
aa:
	S = u
	T = x
	B = cT
	U = y
c:
	e1 = m.G1
	if e1 == 0 {
		goto ab
	}
	ax = S
	ay = T
	V = U
ac:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(d == 7) != 0 {
		goto ad
	}
ae:
	e4 = m.G1
	if e4 == 0 {
		goto af
	}
	az = ax
	ae = ay
	aS = B
ag:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(d == 8) != 0 {
		goto ah
	}
	ba = az
ai:
	e8 = m.G1
	if e8 != 0 {
		goto aj
	}
	aA = base.B2i32(0 <= ba)
ak:
	e9 = m.G1
	if e9 == 0 {
		goto al
	}
	aB = aA
	aC = ae
	bp = aS
	aD = V
am:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(d == 9) != 0 {
		goto an
	}
ao:
	fc = m.G1
	if fc == 0 {
		goto ap
	}
	af = aB
	ag = aC
	bq = bp
	ah = aD
aq:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(d == 10) != 0 {
		goto ar
	}
as:
	ff = m.G1
	if ff == 0 {
		goto at
	}
	aE = p
	bs = bq
au:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(d == 11) != 0 {
		goto av
	}
aw:
	fi = m.G1
	if fi == 0 {
		al = n
		goto d
	}
	bb = aE
	b6 = af
	b7 = ag
	cZ = bs
	b8 = ah
ax:
	fj = m.G1
	if fj == 0 {
		goto ay
	}
	aF = bb
	ai = b6
	W = b7
	bu = cZ
	X = b8
az:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(d == 12) != 0 {
		goto aA
	}
aB:
	fm = m.G1
	if fm == 0 {
		goto aC
	}
	aG = aF
	L = bu
	aT = t
aD:
	fn = m.G1
	if fn == 0 {
		goto aE
	}
	bc = aG
	an = aT
aF:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(d == 13) != 0 {
		goto aG
	}
	bg = bc
aH:
	fU = m.G1
	if fU == 0 {
		aj = bg
		aV = an
		goto h
	}
	cl = bg
	bv = an
aI:
	fV = m.G1
	if fV != 0 {
		goto aJ
	}
	cm = base.I32_wrap_i64(bv)
aK:
	aj = cm
	aV = bv
h:
	fW = m.G1
	if fW != 0 {
		goto aL
	}
	aI = base.B2i32(L&1 == 0)
aM:
	fX = m.G1
	if fX == 0 {
		goto aN
	}
	aJ = aI
aO:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(d == 14) != 0 {
		goto aP
	}
	c4 = L
aQ:
	cn = aJ
	bw = c4
aR:
	f0 = m.G1
	if f0 == 0 {
		goto aS
	}
	aK = cn
	aL = W
aT:
	cp = 1
	f2 = m.G1
	if f2|aK == 0 {
		cA = aL<<(uint(cp)%32) | cp
		goto aU
	}
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(d == 15) != 0 {
		goto aV
	}
	cz = aK
aW:
	cA = cz
aU:
	gB = m.G1
	if gB == 0 {
		goto aX
	}
aY:
	al = n
d:
	gO = m.G1
	if gO == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 40
	c9 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(C)))
	db = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(C)+16))
	gY = *(*int64)(unsafe.Add(a, uint32(C)+20))
	de = *(*int32)(unsafe.Add(a, uint32(C)+28))
	gZ = *(*int64)(unsafe.Add(a, uint32(C)+32))
	df = *(*int32)(unsafe.Add(a, uint32(C)+4))
	O = da
	n = df
	bx = db
	by = dc
	bz = dd
	cG = gY
	e = de
	Y = gZ
	goto m
a:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = j
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(E)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = l
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 40
	m.StepsLeft = c
	return 0
n:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	d = dm
	goto o
p:
	do = m.G0
	H = do - 224
	m.G0 = H
	cH = 1
	*(*int64)(unsafe.Add(a, uint32(H)+144)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(H)+120)) = cI
	*(*int64)(unsafe.Add(a, uint32(H)+112)) = cH
	b = H
	ao = H + 120
	v = H + 112
	aO = cI
	goto q
r:
	m.StepsLeft = c - 1
	dq = Fn10452(m, ao, v)
	a = m.M
	c = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		f = O
		g = ao
		h = v
		k = aO
		i = e
		l = Y
		j = 0
		goto a
	}
	aW = dq
	goto s
t:
	aa = aW
	goto u
v:
	if aa != 0 {
		ab = O
		aP = aO
		goto z
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cJ
	ap = b + 8
	bm = cJ
	goto w
x:
	m.StepsLeft = c - 1
	Fn10479(m, ap, n)
	a = m.M
	c = m.StepsLeft
	bB = 1
	dv = m.G1
	if dv == bB {
		f = ap
		g = aa
		h = v
		k = bm
		i = e
		l = Y
		j = bB
		goto a
	}
	goto y
A:
	m.StepsLeft = c - 1
	Fn10480(m)
	a = m.M
	c = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		f = ab
		g = aa
		h = v
		k = aP
		i = e
		l = Y
		j = 2
		goto a
	}
	goto B
C:
	dA = *(*int32)(unsafe.Add(a, _consts[98]))
	aq = dA
	goto D
E:
	if aq != 0 {
		p = ab
		cL = aP
		goto I
	}
	cK = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cK
	ar = b + 16
	bn = cK
	goto F
G:
	m.StepsLeft = c - 1
	Fn10479(m, ar, n)
	a = m.M
	c = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		f = ar
		g = aq
		h = v
		k = bn
		i = e
		l = Y
		j = 3
		goto a
	}
	goto H
J:
	cM = *(*int64)(unsafe.Add(a, _consts[99]))
	cN = cM - -4611686018427387904
	ac = base.B2i32(cN < 0)
	s = cM
	t = cN
	goto K
L:
	cO = 1
	S = ac
	T = v
	B = s<<(uint(cO)%64) | cO
	U = e
	goto c
M:
	bC = 0
	dI = m.G1
	if dI == 2 {
		goto a0
	}
	K = s
	bD = bC
	cP = 0
a1:
	dO = m.G1
	if dO == 2 {
		goto a2
	}
	bE = bC
a3:
	dV = m.G1
	if dV == 0 {
		goto a4
	}
	as = bD
	F = cP
a5:
	dX = m.G1
	bG = 0
	if base.B2i32(dX == bG)|base.B2i32(bE == bG) != 0 {
		goto a6
	}
	w = as
a7:
	d0 = m.G1
	if d0 == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ec = m.G1
	if ec == 1 {
		f = p
		g = ac
		h = v
		k = s
		i = e
		l = t
		j = 4
		goto a
	}
	r = aZ
	goto N
a0:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 20
	dM = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dM)))
	g0 = *(*int64)(unsafe.Add(a, uint32(aX)))
	g1 = *(*int64)(unsafe.Add(a, uint32(aX)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	K = g0
	bD = dN
	cP = g1
	goto a1
a9:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int64)(unsafe.Add(a, uint32(aY))) = K
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(aY)+12)) = F
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 20
	aZ = 0
	goto e
a2:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bE = dU
	goto a3
a4:
	if !(uint64(K+1073741824) <= 2147483647) {
		cQ = K >> 63
		dW = *(*int32)(unsafe.Add(a, _consts[39]))
		as = dW
		F = cQ ^ K - cQ
		goto a5
	}
	bF = 1
	aZ = base.I32_wrap_i64(K)<<(uint(bF)%32) | bF
	goto e
a6:
	bH = 1
	m.StepsLeft = c - 1
	dY = Fn4221(m, as, 2, bH)
	a = m.M
	c = m.StepsLeft
	dZ = m.G1
	if dZ == bH {
		goto a9
	}
	w = dY
	goto a7
a8:
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	if bI&16384 != 0 {
		goto ba
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int64)(unsafe.Add(a, uint32(d1))) = F
	if 4294967296 <= uint64(F) {
		goto bb
	}
	bL = base.B2i32(base.I32_wrap_i64(F) != 0)
bc:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = bL
bd:
	if K < 0 {
		goto be
	}
bf:
	aZ = w
	goto e
ba:
	*(*int64)(unsafe.Add(a, uint32(w+12))) = F
	if base.I32_wrap_i64(F) != 0 {
		goto bg
	}
	bJ = 0
bh:
	if 4294967296 <= uint64(F) {
		goto bi
	}
	bK = bJ
bj:
	*(*int32)(unsafe.Add(a, uint32(w))) = bI&-16744449 | bK
	goto bd
bg:
	bJ = 32768
	goto bh
bi:
	bK = 65536
	goto bj
bb:
	bL = 2
	goto bc
be:
	d2 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d2 & -8193
	goto bf
O:
	a0 = v
	goto P
Q:
	if a0 != 0 {
		o = r
		goto f
	}
	if r&3 != 0 {
		o = r
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(r)))
	if ef&31 != 15 {
		o = r
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r+16)))
	eg = base.B2i32(bM != 3)
	if bM != 3 {
		u = r
		x = eg
		A = s
		y = e
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(r+12)))
	o = eh
f:
	bN = 0
	bO = base.B2i32(o&1 == bN)
	if bO == bN {
		goto bk
	}
	ei = base.B2i32(o == 0)
	if o == 0 {
		u = o
		x = ei
		A = s
		y = e
		goto b
	}
	bP = o & 2
	if bP != 0 {
		u = o
		x = bP
		A = s
		y = e
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	bR = base.B2i32(bQ&31 != 10)
	if bQ&31 != 10 {
		u = o
		x = bR
		A = s
		y = e
		goto b
	}
	q = o
	a1 = bR
	goto R
bk:
	S = o
	T = bO
	B = base.I64_extend_i32_s(o)
	U = e
	goto c
S:
	a2 = 0
	ek = m.G1
	if ek == 2 {
		goto bl
	}
	at = q
	P = a2
	bS = a2
bm:
	es = m.G1
	if es == 2 {
		goto bn
	}
	bT = a2
bo:
	ez = m.G1
	if ez == 0 {
		goto bp
	}
	Q = bS
bq:
	eB = m.G1
	bV = 0
	if base.B2i32(eB == bV)|base.B2i32(bT == bV) != 0 {
		goto br
	}
	D = at
bs:
	eE = m.G1
	if eE == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eS = m.G1
	if eS == 1 {
		f = p
		g = q
		h = a1
		k = s
		i = e
		l = t
		j = 5
		goto a
	}
	av = b2
	goto T
bl:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 12
	eo = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(a3)))
	eq = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	er = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	at = ep
	P = er
	bS = eq
	goto bm
bu:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = 0
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = at
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = Q
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 12
	b2 = 0
	goto i
bn:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bT = ey
	goto bo
bp:
	eA = m.G0
	bU = eA - 16
	m.G0 = bU
	Q = bU
	goto bq
br:
	m.StepsLeft = c - 1
	eC = Fn7674(m, at)
	a = m.M
	c = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto bu
	}
	D = eC
	goto bs
bt:
	if D&1 != 0 {
		goto bv
	}
	bX = *(*int32)(unsafe.Add(a, uint32(D)))
	if bX&16384 == 0 {
		goto bw
	}
	a4 = D + 12
	bY = int32(uint32(bX)>>15) & 511
bx:
	au = a4
	a5 = bY<<2 + a4
by:
	ad = a5
	a6 = au - a5
bz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ad) <= uint32(au) {
		goto bA
	}
	bZ = 4
	b0 = ad - bZ
	eH = *(*int32)(unsafe.Add(a, uint32(b0)))
	if eH == 0 {
		ad = b0
		a6 = a6 + bZ
		goto bz
	}
bA:
	if ad == au {
		goto bB
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ad-4)))
	b1 = base.I32_clz(eI)
	if P != 0 {
		goto bC
	}
bD:
	a8 = 0 - (a6 + int32(uint32(b1)>>3))
j:
	m.G0 = Q + 16
	b2 = a8
	goto i
bv:
	bW = D >> 31
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = D>>1 ^ bW - bW
	au = Q + 12
	a5 = Q + 16
	goto by
bw:
	eF = *(*int32)(unsafe.Add(a, uint32(D+16)))
	eG = *(*int32)(unsafe.Add(a, uint32(D+12)))
	a4 = eF
	bY = eG
	goto bx
bB:
	a7 = 0
	if P == a7 {
		a8 = a7
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	a8 = a7
	goto j
bC:
	*(*int32)(unsafe.Add(a, uint32(P))) = b1 & 7
	goto bD
U:
	eU = base.B2i32(8 < uint32(av))
	if 8 < uint32(av) {
		u = q
		x = eU
		A = s
		y = e
		goto b
	}
	aw = b + 152
	am = 1
	goto V
W:
	b3 = 1
	m.StepsLeft = c - 1
	eW = Fn4246(m, q, aw, b3, 8, 0, 64)
	a = m.M
	c = m.StepsLeft
	eX = m.G1
	if eX == b3 {
		f = p
		g = q
		h = aw
		k = am
		i = e
		l = t
		j = 6
		goto a
	}
	R = eW
	goto X
Y:
	I = R + 1
	switch I {
	case 0:
		goto bE
	case 1:
		S = q
		T = R
		B = am
		U = I
		goto c
	default:
	}
	eZ = base.B2i32(R != 1)
	if R != 1 {
		u = q
		x = eZ
		A = am
		y = I
		goto b
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+152))
	b5 = base.B2i32(4611686018427387903 < uint64(aR))
	if 4611686018427387903 < uint64(aR) {
		u = q
		x = b5
		A = aR
		y = I
		goto b
	}
	cS = 1
	S = q
	T = b5
	B = aR<<(uint(cS)%64) | cS
	U = I
	goto c
bE:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	b4 = base.B2i32(4611686018427387904 < uint64(aQ))
	if 4611686018427387904 < uint64(aQ) {
		u = q
		x = b4
		A = aQ
		y = I
		goto b
	}
	cR = 1
	S = q
	T = b4
	B = cR - aQ<<(uint(cR)%64)
	U = I
	goto c
Z:
	cT = A
	goto aa
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	cU = 2000000001
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cU
	ax = b + 136
	ay = b + 104
	V = b + 96
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn10369(m, ax, ay, V)
	a = m.M
	c = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		f = p
		g = ax
		h = ay
		k = B
		i = V
		l = t
		j = 7
		goto a
	}
	goto ae
af:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g2
	cV = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	az = b + 88
	ae = b + 80
	aS = cV
	goto ag
ah:
	m.StepsLeft = c - 1
	e6 = Fn10452(m, az, ae)
	a = m.M
	c = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		f = p
		g = az
		h = ae
		k = aS
		i = V
		l = t
		j = 8
		goto a
	}
	ba = e6
	goto ai
aj:
	aA = ba
	goto ak
al:
	if aA != 0 {
		bb = p
		b6 = aA
		b7 = ae
		cZ = aS
		b8 = V
		goto ax
	}
	cW = 2000000001
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cW
	g3 = int64(*(*int32)(unsafe.Add(a, _consts[98])))
	cX = 1
	bo = g3<<(uint(cX)%64) | cX
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	aB = b + 128
	aC = b + 56
	bp = bo
	aD = b + 48
	goto am
an:
	m.StepsLeft = c - 1
	Fn10369(m, aB, aC, aD)
	a = m.M
	c = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		f = p
		g = aB
		h = aC
		k = bp
		i = aD
		l = t
		j = 9
		goto a
	}
	goto ao
ap:
	g4 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g4
	cY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cY
	af = b + 152
	ag = b + 40
	bq = cY
	ah = b + 32
	goto aq
ar:
	m.StepsLeft = c - 1
	Fn10394(m, af, ag, ah)
	a = m.M
	c = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		f = p
		g = af
		h = ag
		k = bq
		i = ah
		l = t
		j = 10
		goto a
	}
	goto as
at:
	br = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(p))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	aE = b + 24
	bs = br
	goto au
av:
	m.StepsLeft = c - 1
	Fn10479(m, aE, n)
	a = m.M
	c = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		f = aE
		g = af
		h = ag
		k = bs
		i = ah
		l = t
		j = 11
		goto a
	}
	goto aw
ay:
	bt = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bt
	c0 = 2000000001
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c0
	aF = b + 72
	ai = b - -64
	W = b + 152
	bu = bt
	X = b + 216
	goto az
aA:
	m.StepsLeft = c - 1
	Fn10381(m, aF, ai, W, X)
	a = m.M
	c = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		f = aF
		g = ai
		h = W
		k = bu
		i = X
		l = t
		j = 12
		goto a
	}
	goto aB
aC:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	aG = base.B2i32(c1&1 == 0)
	L = g5
	aT = c1
	goto aD
aE:
	if aG != 0 {
		cl = aG
		bv = aT
		goto aI
	}
	aU = aT >> 1
	b9 = base.B2i32(2147483647 < uint64(aU+1073741824))
	if b9 != 0 {
		bc = b9
		an = aU
		goto aF
	}
	ca = 1
	aj = base.I32_wrap_i64(aU)<<(uint(ca)%32) | ca
	aV = aU
	goto h
aG:
	cb = 0
	fp = m.G1
	if fp == 2 {
		goto bF
	}
	N = an
	cc = cb
	c2 = 0
bG:
	fv = m.G1
	if fv == 2 {
		goto bH
	}
	cd = cb
bI:
	fC = m.G1
	if fC == 0 {
		goto bJ
	}
	aH = cc
	G = c2
bK:
	fE = m.G1
	cf = 0
	if base.B2i32(fE == cf)|base.B2i32(cd == cf) != 0 {
		goto bL
	}
	z = aH
bM:
	fH = m.G1
	if fH == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fT = m.G1
	if fT == 1 {
		f = bc
		g = ai
		h = W
		k = L
		i = X
		l = an
		j = 13
		goto a
	}
	bg = bf
	goto aH
bF:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 20
	ft = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(ft)))
	g6 = *(*int64)(unsafe.Add(a, uint32(bd)))
	g7 = *(*int64)(unsafe.Add(a, uint32(bd)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	N = g6
	cc = fu
	c2 = g7
	goto bG
bO:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int64)(unsafe.Add(a, uint32(be))) = N
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(be)+12)) = G
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 20
	bf = 0
	goto g
bH:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	cd = fB
	goto bI
bJ:
	if !(uint64(N+1073741824) <= 2147483647) {
		c3 = N >> 63
		fD = *(*int32)(unsafe.Add(a, _consts[39]))
		aH = fD
		G = c3 ^ N - c3
		goto bK
	}
	ce = 1
	bf = base.I32_wrap_i64(N)<<(uint(ce)%32) | ce
	goto g
bL:
	cg = 1
	m.StepsLeft = c - 1
	fF = Fn4221(m, aH, 2, cg)
	a = m.M
	c = m.StepsLeft
	fG = m.G1
	if fG == cg {
		goto bO
	}
	z = fF
	goto bM
bN:
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if ch&16384 != 0 {
		goto bP
	}
	fI = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int64)(unsafe.Add(a, uint32(fI))) = G
	if 4294967296 <= uint64(G) {
		goto bQ
	}
	ck = base.B2i32(base.I32_wrap_i64(G) != 0)
bR:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = ck
bS:
	if N < 0 {
		goto bT
	}
bU:
	bf = z
	goto g
bP:
	*(*int64)(unsafe.Add(a, uint32(z+12))) = G
	if base.I32_wrap_i64(G) != 0 {
		goto bV
	}
	ci = 0
bW:
	if 4294967296 <= uint64(G) {
		goto bX
	}
	cj = ci
bY:
	*(*int32)(unsafe.Add(a, uint32(z))) = ch&-16744449 | cj
	goto bS
bV:
	ci = 32768
	goto bW
bX:
	cj = 65536
	goto bY
bQ:
	ck = 2
	goto bR
bT:
	fJ = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = fJ & -8193
	goto bU
aJ:
	cm = cl
	goto aK
aL:
	aI = ai
	goto aM
aN:
	if aI == 0 {
		cn = aI
		bw = L >> 1
		goto aR
	}
	aJ = base.I32_wrap_i64(L)
	goto aO
aP:
	m.StepsLeft = c - 1
	g8 = Fn7482(m, aJ)
	a = m.M
	c = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		f = aj
		g = aJ
		h = W
		k = L
		i = X
		l = aV
		j = 14
		goto a
	}
	c4 = g8
	goto aQ
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bw
	m.StepsLeft = c - 1
	f1 = Fn10481(m, b+216, b+152)
	a = m.M
	c = m.StepsLeft
	if f1 != 0 {
		co = *(*int32)(unsafe.Add(a, uint32(b)+172))
		aK = base.B2i32(co+1073743724 < 0)
		aL = co + 1900
		goto aT
	}
	al = 0
	goto d
aV:
	bh = 0
	f4 = m.G1
	if f4 == 2 {
		goto bZ
	}
	ak = aL
	cq = bh
	cr = bh
b0:
	gc = m.G1
	if gc == 2 {
		goto b1
	}
	cs = bh
b2:
	gj = m.G1
	if gj == 0 {
		goto b3
	}
	aM = cq
	aN = cr
b4:
	gl = m.G1
	cu = 0
	if base.B2i32(gl == cu)|base.B2i32(cs == cu) != 0 {
		goto b5
	}
	J = aM
b6:
	gp = m.G1
	if gp == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gA = m.G1
	if gA == 1 {
		f = aj
		g = aK
		h = aL
		k = bw
		i = X
		l = aV
		j = 15
		goto a
	}
	cz = cy
	goto aW
bZ:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 12
	f8 = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(bi)))
	ga = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	ak = f9
	cq = ga
	cr = gb
	goto b0
b8:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = 0
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ak
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = aN
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 12
	cy = 0
	goto k
b1:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	cs = gi
	goto b2
b3:
	ct = ak >> 31
	gk = *(*int32)(unsafe.Add(a, _consts[39]))
	aM = gk
	aN = ct ^ ak - ct
	goto b4
b5:
	bj = 1
	m.StepsLeft = c - 1
	gm = Fn4221(m, aM, bj, bj)
	a = m.M
	c = m.StepsLeft
	gn = m.G1
	if gn == bj {
		goto b8
	}
	J = gm
	goto b6
b7:
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if bk&16384 != 0 {
		goto b9
	}
	gq = *(*int32)(unsafe.Add(a, uint32(J+16)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = aN
	cw = bk
	cx = 1
ca:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = cx
	if ak < 0 {
		goto cb
	}
cc:
	cy = J
	goto k
b9:
	cv = bk&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(J))) = cv
	cw = cv
	cx = aN
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(J))) = cw & -8193
	goto cc
aX:
	*(*int32)(unsafe.Add(a, uint32(n))) = cA
	cB = 1
	*(*int32)(unsafe.Add(a, uint32(n+8))) = cB
	*(*int32)(unsafe.Add(a, uint32(n+4))) = aj
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+184)))
	cC = 9
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+176)))
	cD = n + 20
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(cD))))
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+152)))
	gG = gC<<(uint(cC)%32)&1536 | (gD<<6&448 | (gE&63488 | gF&63))
	*(*uint16)(unsafe.Add(a, uint32(cD))) = uint16(gG)
	gH = *(*int32)(unsafe.Add(a, uint32(b)+160))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	cE = n + 16
	gK = *(*int32)(unsafe.Add(a, uint32(cE)))
	gL = *(*int32)(unsafe.Add(a, uint32(b)+180))
	gM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(cE))) = (gL+cB)&511 | (gM<<23&528482304 | (gH<<18&8126464 | (gI<<13&253952 | ((gJ<<(uint(cC)%32)+512)&7680 | gK&-536870912))))
	gN = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = gN
	goto aY
aZ:
	m.G0 = b + 224
	m.StepsLeft = c
	return al
}
func Fn10746(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var dI, cu, ph, dJ, pi, pj, a3, pk, pl, gB, pm, pn, po, pp, pq, pr int32
	var ps, gC, gD, gE, pt, pu, pv, pw, px, py, a4, pz, pA, pB, pC, pD int32
	var e, f, g, h, i, j, k, l, n, o, pE, pF, pG, pH, pI, pJ int32
	var L, pK, pL, pM int32
	var pN, pO, pP, pQ, pR, pS, pT int64
	_, _, _, _, _ = pi, pj, pl, po, pq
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
	pD = m.G1
	if pD == 0 {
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
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = o
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI + 4
	pJ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(pJ)))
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
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM + 44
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
	hp = *(*int32)(unsafe.Add(a, _consts[101]))
	a6 = hp
	a7 = dX
	goto bZ
b0:
	if a6 == 0 {
		goto b6
	}
	hr = *(*int32)(unsafe.Add(a, _consts[102]))
	if hr == 0 {
		cz = a6
		goto s
	}
	m.StepsLeft = b - 1
	dY = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = dY
	a8 = dY
	goto b1
b6:
	cz = 28494832
	goto s
b2:
	m.StepsLeft = b - 1
	ht = Fn11198(m, a8)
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
	hO = Fn9434(m, aJ, bb, aK)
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
	ik = Fn10744(m, bm, bn)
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
	ir = Fn5128(m, U, 27874024)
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
	iw = Fn5128(m, bq, 27874088)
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
	pN = *(*int64)(unsafe.Add(a, uint32(ap+8)))
	iz = *(*int32)(unsafe.Add(a, _consts[86]))
	pO = *(*int64)(unsafe.Add(a, uint32(iz+192)))
	if pN == pO {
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
	iB = Fn10122(m, br)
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
	Fn5653(m, x, s)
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
	bz = *(*int32)(unsafe.Add(a, _consts[60]))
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
	jm = Fn11427(m, bC)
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
	jr = Fn7156(m, jq)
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
	Fn5653(m, x, N)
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
	az = 27874024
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
	Fn5123(m, bK, az)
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
	Fn5124(m, aj, cX)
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
	aB = 27874088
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
	Fn5123(m, bS, aB)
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
	Fn5124(m, ak, c0)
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
	pP = *(*int64)(unsafe.Add(a, uint32(G+8)))
	k6 = *(*int32)(unsafe.Add(a, _consts[86]))
	pQ = *(*int64)(unsafe.Add(a, uint32(k6+192)))
	if pP == pQ {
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
	k9 = *(*int32)(unsafe.Add(a, _consts[103]))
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
	lu = Fn6028(m, c4, b0, c6)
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
	Fn5653(m, p, z)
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
	Fn5653(m, p, y)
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
	Fn5653(m, p, B)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[60]))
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
	mq = Fn11427(m, cb)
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
	mv = Fn7156(m, mu)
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
	Fn5653(m, p, O)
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
	m5 = *(*int32)(unsafe.Add(a, _consts[101]))
	cg = m5
	ch = fX
	goto et
eu:
	if cg == 0 {
		goto eA
	}
	m7 = *(*int32)(unsafe.Add(a, _consts[102]))
	if m7 == 0 {
		dn = cg
		goto H
	}
	m.StepsLeft = b - 1
	fY = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = fY
	ci = fY
	goto ev
eA:
	dn = 28494832
	goto H
ew:
	m.StepsLeft = b - 1
	m9 = Fn11198(m, ci)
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
	np = Fn10677(m, p, am)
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
	nu = Fn5661(m, f6, f7)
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
	Fn10041(m, du, dw, dv)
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
	Fn5653(m, p, C)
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
	cm = *(*int32)(unsafe.Add(a, _consts[60]))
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
	ov = Fn11427(m, cp)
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
	oA = Fn7156(m, oz)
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
	Fn5653(m, p, Z)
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
	pn = m.G1
	if pn == 0 {
		goto fs
	}
e:
	pr = m.G1
	if pr == 0 {
		goto ft
	}
M:
	pC = m.G1
	if pC == 1 {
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
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = gE
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px + 4
	py = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = aH
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = gC
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = gD
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = a2
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB + 20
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
	o9 = *(*int32)(unsafe.Add(a, _consts[86]))
	pa = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn11487(m, ct)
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
	pg = Fn10039(m, gA, aH, as+12)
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
	pi = 28513744
	pR = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, _consts[104])) = pR + 1
	m.StepsLeft = b - 1
	pj = Fn10042(m, cu, aH)
	a = m.M
	b = m.StepsLeft
	goto e
fq:
	m.StepsLeft = b - 1
	pl = Fn9490(m, a3, 5025, 0)
	a = m.M
	b = m.StepsLeft
	gB = 1
	pm = m.G1
	if pm == gB {
		gC = a3
		gD = cu
		gE = gB
		goto N
	}
	goto fr
fs:
	po = 28513744
	pS = *(*int64)(unsafe.Add(a, _consts[104]))
	pT = int64(*(*uint32)(unsafe.Add(a, uint32(a3+12))))
	*(*int64)(unsafe.Add(a, _consts[104])) = pS + pT
	pp = *(*int32)(unsafe.Add(a, uint32(a2+736)))
	if pp == aH {
		goto e
	}
	m.StepsLeft = b - 1
	pq = Fn10042(m, cu, aH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9479(m, a3)
	a = m.M
	b = m.StepsLeft
	goto e
ft:
	ps = *(*int32)(unsafe.Add(a, _consts[59]))
	if ps == 0 {
		goto fu
	}
fv:
	m.G0 = as + 16
	goto M
fu:
	m.StepsLeft = b - 1
	Fn11491(m, as+8)
	a = m.M
	b = m.StepsLeft
	goto fv
bP:
	m.G0 = S + 16
	goto bQ
}
func Fn10987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ei, ej, ek, el, em, i, en, eo, ep, eq, er, es, et, eu, ev int32
	var ew, ex, ey, d, e, X, cj, ck, cl, cm, cn, co, cp, cq, cr, ez int32
	var eA, eB, eC, eD, eE, eF, h, eG, eH, br, aF, aG, cs, L, bs, bt int32
	var ct, eI, bu, cu, cv, bv, eJ, Y, aH, bw, bx, cw, eK, eL, by, eM int32
	var cx, ai, aj, eN, eO, bz, aI, cy, eP, cz, Z, aa, bA, aJ, c, ab int32
	var B, ac, bB, N, ak, eQ, eR, cA, eS, aK, x, f, eT, bC, cB, bD int32
	var eU, cC, bE, eV, eW, eX, eY, eZ, cD, e0, e1, cE, cF, e2, e3, e4 int32
	var e5, e6, e7, e8, cG, e9, fa, cH, fb, aL, aM, fc, fd, cI, aN, fe int32
	var cJ, ff, fg, cK, bF, fh, fi, fj, fk, fl, fm, fn, cL, fo, fp, fq int32
	var cM, fr, C, fs, ft, cN, cO, fu, aO, ad, fv, aP, fw, fx, aQ, al int32
	var am, fy, fz, cP, fA, aR, fB, cQ, fC, cR, cS, aS, ae, aT, aU, cT int32
	var fD, cU, bG, aV, an, O, aW, fE, cV, fF, aX, j, fG, bH, cW, bI int32
	var fH, bJ, fI, fJ, fK, fL, fM, cX, fN, fO, cY, cZ, fP, fQ, fR, fS int32
	var fT, fU, fV, c0, fW, fX, c1, fY, aY, aZ, fZ, f0, c2, a0, f1, c3 int32
	var f2, f3, c4, bK, f4, f5, f6, f7, f8, f9, ga, c5, gb, gc, gd, c6 int32
	var ge, D, gf, gg, c7, c8, gh, a1, af, gi, a2, gj, gk, a3, ao, ap int32
	var gl, gm, gn, a4, gp, c9, gq, da, db, a5, ag, a6, a7, gr, dc, dd int32
	var de, df, bL, bM, y, z, P, gs, gt, gu, dg, aq, I, ar, gv, dh int32
	var gw, gx, gy, A, gz, gA, Q, gB, gC, a8, R, S, T, gD, gE, gF int32
	var bN, gG, di, J, dj, E, gH, dk, a9, F, gI, dl, dm, dn, bO, gJ int32
	var do, gK, gL, gM, gN, gO, dp, gP, gQ, ba, dq, gR, gS, gT, gU, gV int32
	var gW, gX, bP, gY, gZ, as, g0, dr, g1, ds, g2, g3, bQ, g4, bR, g5 int32
	var g6, dt, g7, du, g8, dv, dw, g9, ha, hb, hc, hd, he, dx, hf, hg int32
	var hh, dy, hi, dz, bb, g, hj, hk, dA, dB, dC, bS, hl, hm, hn, bc int32
	var ho, dD, dE, at, K, au, G, hp, bT, av, aw, hq, hr, hs, bd, be int32
	var bf, ht, bU, hu, hv, hw, hx, hy, U, hz, hA, hB, hC, hD, hE, hF int32
	var ax, ay, ah, H, bV, dF, bW, hG, hH, hI, hJ, hK, hL, hM, az, hN int32
	var hO, hP, bg, hQ, dG, hR, hS, V, hT, hU, aA, hV, hW, dH, hX, bh int32
	var hY, hZ, dI, dJ, h0, h1, h2, bX, h3, bY, h4, h5, h6, h7, h8, dK int32
	var dL, h9, bi, bj, bk, bl, bm, ia, ib, ic, id, ie, ig, W, ih, ii int32
	var ij, dM, ik, dN, il, im, in, dO, dP, aB, aC, bn, aD, bZ, io, dQ int32
	var b0, dR, aE, bo, b1, b2, ip, iq, ir, dS, dT, dU, dV, b3, dW, dX int32
	var dY, is, b4, b5, b6, b7, b8, b9, ca, cb, cc, it, dZ, iu, iv, iw int32
	var ix, iy, d0, iz, iA, cd, bp, iB, iC, iD, iE, iF, iG, iH, d1, iI int32
	var iJ, d2, iK, d3, iL, iM, iN, iO, iP, iQ, iR, iS, d4, iT, iU, iV int32
	var iW, iX, d5, d6, d7, d8, ce, d9, ea, cf, eb, iY, cg, iZ, i0, i1 int32
	var i2, i3, ec, i4, i5, ed, ee, i6, i7, i8, i9, ja, jb, jc, ef, jd int32
	var je, bq, jf, jg, ch, ci, jh, eg, ji, jj, jk, jl, jm, jn, jo, jp int32
	var eh, jq, jr, js, jt, ju, k, l, n, o, p, q, r, s, t, u int32
	var jv, jw, jx, jy, jz, jA, v, jB, jC, jD int32
	w = 0
	ei = m.G1
	if ei == 2 {
		goto v
	}
	d = l0
	e = l1
	X = l2
	cj = w
	ck = w
	cl = w
	cm = w
	cn = w
	co = w
	cp = w
	cq = w
	cr = w
w:
	ez = m.G1
	if ez == 2 {
		goto x
	}
	h = w
y:
	eG = m.G1
	if eG == 0 {
		goto z
	}
	bA = cj
	aJ = ck
	c = cl
	ab = cm
	B = cn
	ac = co
	bB = cp
	N = cq
	ak = cr
A:
	eQ = m.G1
	if eQ == 0 {
		goto B
	}
	aK = bA
	x = aJ
	f = bB
C:
	eT = m.G1
	if eT == 0 {
		goto D
	}
	bD = aK
E:
	eU = m.G1
	cC = 0
	if base.B2i32(eU == cC)|base.B2i32(h == cC) != 0 {
		goto F
	}
	C = ac
G:
	fs = m.G1
	if fs == 0 {
		goto H
	}
	aO = bD
	ad = ab
I:
	fv = m.G1
	if fv == 0 {
		goto J
	}
	aQ = aO
	al = C
	am = N
K:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(h == 1) != 0 {
		goto L
	}
	aR = aQ
M:
	fB = m.G1
	if fB == 0 {
		goto N
	}
	cR = aR
	cS = ad
O:
	aS = cR
	ae = cS
	aT = al
	aU = am
g:
	if ae != 0 {
		goto P
	}
	cT = x + 16
Q:
	fD = m.G1
	if fD != 0 {
		goto R
	}
	cU = cT
S:
	bG = aS
	aV = ae
	an = aT
	O = aU
	aW = cU
j:
	fE = m.G1
	if fE == 0 {
		goto T
	}
	aX = bG
	j = aW
U:
	fG = m.G1
	if fG == 0 {
		goto V
	}
	bI = aX
W:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(h == 2) != 0 {
		goto X
	}
	D = an
Y:
	gf = m.G1
	if gf == 0 {
		goto Z
	}
	a1 = bI
	af = aV
aa:
	gi = m.G1
	if gi == 0 {
		goto ab
	}
	a3 = a1
	ao = D
	ap = O
ac:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(h == 3) != 0 {
		goto ad
	}
	a4 = a3
ae:
	gp = m.G1
	if gp == 0 {
		goto af
	}
	da = a4
	db = af
ag:
	a5 = da
	ag = db
	a6 = ao
	a7 = ap
h:
	gr = m.G1
	if gr != 0 {
		goto ah
	}
	dc = j + 16
	if ag != 0 {
		goto ai
	}
	dd = dc
aj:
	de = dc
	df = dd
ak:
	bL = a5
	bM = de
	y = a6
	z = a7
	P = df
k:
	gs = m.G1
	if gs == 0 {
		goto al
	}
	aq = bL
	I = bM
	ar = B
am:
	gv = m.G1
	if aq != 0 {
		goto an
	}
	dh = 1
ao:
	if dh == 0 {
		R = aq
		S = P
		T = ar
		goto c
	}
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(h == 4) != 0 {
		goto ap
	}
	A = ar
aq:
	gz = m.G1
	if gz == 0 {
		goto ar
	}
	R = aq
	S = P
	T = A
c:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(h == 5) != 0 {
		goto as
	}
	bN = I
at:
	gG = m.G1
	if gG == 0 {
		dT = d
		dU = e
		dV = R
		b3 = bN
		dW = S
		dX = T
		dY = y
		goto au
	}
	di = R
	J = bN
	dj = S
	E = T
av:
	gH = m.G1
	if gH == 0 {
		goto aw
	}
	a9 = di
	F = dj
ax:
	gI = m.G1
	if gI == 0 {
		goto ay
	}
	bO = a9
az:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(h == 6) != 0 {
		goto aA
	}
	dz = F
aB:
	bb = bO
	g = dz
i:
	hj = m.G1
	if hj == 0 {
		goto aC
	}
	bS = bb
aD:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(h == 7) != 0 {
		goto aE
	}
	bc = bS
aF:
	ho = m.G1
	if ho == 0 {
		goto aG
	}
	dE = bc
aH:
	at = dE
	K = J
	au = g
	G = E
d:
	hp = m.G1
	if hp == 0 {
		goto aI
	}
	av = at
	aw = au
aJ:
	hq = m.G1
	if hq == 0 {
		goto aK
	}
	bd = d
	be = av
	bf = G
aL:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(h == 8) != 0 {
		goto aM
	}
	dN = e
aN:
	il = m.G1
	if il == 0 {
		goto aO
	}
	dO = bd
	dP = aw
aP:
	aB = dO
	aC = dN
	bn = be
	aD = dP
	bZ = bf
l:
	io = m.G1
	if io == 0 {
		goto aQ
	}
	bo = aB
	b1 = bZ
	b2 = y
aR:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(h == 9) != 0 {
		goto aS
	}
	dS = K
aT:
	dT = bo
	dU = aC
	dV = bn
	b3 = dS
	dW = aD
	dX = b1
	dY = b2
au:
	is = m.G1
	if is == 0 {
		goto aU
	}
	b4 = dT
	b5 = dU
	b6 = dV
	b7 = b3
	b8 = dW
	b9 = dX
	ca = dY
	cb = f
	cc = z
aV:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(h == 10) != 0 {
		goto aW
	}
aX:
	iX = m.G1
	if iX == 0 {
		goto aY
	}
	d5 = b4
	d6 = b5
	d7 = b6
	d8 = b7
	ce = b8
	d9 = b9
	ea = ca
	cf = cb
	eb = cc
aZ:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(h == 11) != 0 {
		goto a0
	}
a1:
	ju = m.G1
	if ju == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 48
	em = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(i)))
	eo = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	er = *(*int32)(unsafe.Add(a, uint32(i)+20))
	es = *(*int32)(unsafe.Add(a, uint32(i)+24))
	et = *(*int32)(unsafe.Add(a, uint32(i)+28))
	eu = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ev = *(*int32)(unsafe.Add(a, uint32(i)+36))
	ew = *(*int32)(unsafe.Add(a, uint32(i)+40))
	ex = *(*int32)(unsafe.Add(a, uint32(i)+44))
	ey = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = en
	e = ey
	X = eo
	cj = ep
	ck = eq
	cl = er
	cm = es
	cn = et
	co = eu
	cp = ev
	cq = ew
	cr = ex
	goto w
a:
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = u
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 4
	jA = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = ak
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 48
	m.StepsLeft = b
	return 0
x:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	h = eF
	goto y
z:
	eH = m.G0
	br = eH - 112
	m.G0 = br
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(br)+40)) = aG
	cs = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	L = *(*int32)(unsafe.Add(a, uint32(cs+16)))
	bs = *(*int32)(unsafe.Add(a, uint32(L)))
	bt = bs & 2147418113
	if bt == 858980353 {
		Y = aF
		goto e
	}
	if bt == 1145307137 {
		Y = aF
		goto e
	}
	if bs&2 == 0 {
		goto a3
	}
	cv = L
	bv = bt
a4:
	if bv == 858980353 {
		Y = aF
		goto e
	}
	if bv == 1145307137 {
		Y = aF
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(cv-4)))
	Y = eJ
e:
	*(*int32)(unsafe.Add(a, uint32(aG+80))) = Y
	aH = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aH | 2048
	if aH&2 == 0 {
		goto a5
	}
	cx = L
a6:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(cx-8)))
	eN = base.B2i32(aj == ai)
	if aj == ai {
		Z = eN
		aa = ai
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aj)))
	bz = int32(uint32(eO)>>12)&31 - 2
	switch bz {
	case 0:
		goto a7
	default:
		Z = bz
		aa = ai
	case 4:
		goto a8
	}
b:
	bA = Z
	aJ = base.B2i32(aH&128 == 0)
	c = br
	ab = Y
	B = aa
	ac = cs
	bB = aH
	N = bs
	ak = aG
	goto A
a3:
	ct = L
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ct-4)))
	bu = eI & -4
	cu = *(*int32)(unsafe.Add(a, uint32(bu)))
	if cu&2 == 0 {
		ct = bu
		goto a9
	}
	cv = bu
	bv = cu & 2147418113
	goto a4
a5:
	bw = L
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw-8)))
	if bx != 0 {
		goto bb
	}
bc:
	eL = *(*int32)(unsafe.Add(a, uint32(bw-4)))
	by = eL & -4
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if eM&2 == 0 {
		bw = by
		goto ba
	}
	cx = by
	goto a6
bb:
	cw = *(*int32)(unsafe.Add(a, uint32(bx)))
	eK = base.B2i32(cw&126976 == 24576)
	if cw&126976 == 24576 {
		Z = eK
		aa = bx
		goto b
	}
	goto bc
a7:
	aI = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	cy = base.B2i32(aI == 0)
	if aI == 0 {
		Z = cy
		aa = ai
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if eP&126976 == 24576 {
		goto bd
	}
	cz = 0
be:
	Z = cy
	aa = cz
	goto b
a8:
	Z = bz
	aa = aj
	goto b
bd:
	cz = aI
	goto be
B:
	if aJ != 0 {
		b4 = d
		b5 = e
		b6 = bA
		b7 = aJ
		b8 = ab
		b9 = B
		ca = ac
		cb = bB
		cc = N
		goto aV
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	cA = *(*int32)(unsafe.Add(a, uint32(B+4)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+2)))
	aK = base.B2i32(eS&1 == 0)
	x = cA
	f = eR
	goto C
D:
	if aK == 0 {
		goto bf
	}
	cB = aK
bg:
	bG = cB
	aV = ab
	an = ac
	O = N
	aW = x + 16
	goto j
bh:
	bD = bC
	goto E
bf:
	bC = *(*int32)(unsafe.Add(a, uint32(x+96)))
	if bC != 0 {
		goto bh
	}
	cB = bC
	goto bg
F:
	bE = 0
	eV = m.G1
	if eV == 2 {
		goto bi
	}
	cE = bE
	cF = bE
bj:
	e2 = m.G1
	if e2 == 2 {
		goto bk
	}
	cG = bE
bl:
	e9 = m.G1
	if e9 == 0 {
		goto bm
	}
	aL = cE
	aM = cF
bn:
	fc = m.G1
	if fc == 0 {
		goto bo
	}
	aN = aL
bp:
	fe = m.G1
	cJ = 0
	if base.B2i32(fe == cJ)|base.B2i32(cG == cJ) != 0 {
		goto bq
	}
	cK = aN
br:
	bF = cK
m:
	fh = m.G1
	if fh == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fr = m.G1
	if fr == 1 {
		k = d
		l = e
		n = bD
		o = x
		p = ab
		q = B
		r = ac
		s = f
		t = N
		u = 0
		goto a
	}
	C = cM
	goto G
bi:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 8
	eZ = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(cD)))
	e1 = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	cE = e0
	cF = e1
	goto bj
bt:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aN
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = aM
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 8
	cM = 0
	goto n
bk:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	cG = e8
	goto bl
bm:
	fa = m.G0
	cH = fa - 16
	m.G0 = cH
	fb = *(*int32)(unsafe.Add(a, _consts[101]))
	aL = fb
	aM = cH
	goto bn
bo:
	if aL == 0 {
		goto bu
	}
	fd = *(*int32)(unsafe.Add(a, _consts[102]))
	if fd == 0 {
		bF = aL
		goto m
	}
	m.StepsLeft = b - 1
	cI = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = cI
	aN = cI
	goto bp
bu:
	bF = 28494832
	goto m
bq:
	m.StepsLeft = b - 1
	ff = Fn11198(m, aN)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		goto bt
	}
	cK = ff
	goto br
bs:
	m.G0 = aM + 16
	cM = bF
	goto n
H:
	if C == 0 {
		goto o
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(C+72))))
	if ft != 0 {
		goto o
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(C+73))))
	if cN == 0 {
		bG = cN
		aV = ab
		an = C
		O = N
		aW = x + 16
		goto j
	}
o:
	cO = 0
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	aO = base.B2i32(fu&1 == cO)
	ad = cO
	goto I
J:
	if aO != 0 {
		aS = aO
		ae = ad
		aT = C
		aU = N
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x+96)))
	fw = base.B2i32(aP == 0)
	if aP == 0 {
		aS = fw
		ae = ad
		aT = C
		aU = aP
		goto g
	}
	fx = *(*int32)(unsafe.Add(a, uint32(C)))
	aQ = c + 40
	al = fx
	am = aP
	goto K
L:
	m.StepsLeft = b - 1
	fz = Fn9434(m, am, al, aQ)
	a = m.M
	b = m.StepsLeft
	cP = 1
	fA = m.G1
	if fA == cP {
		k = d
		l = e
		n = aQ
		o = x
		p = ad
		q = B
		r = al
		s = f
		t = am
		u = cP
		goto a
	}
	aR = fz
	goto M
N:
	cQ = base.B2i32(aR == 0)
	if aR == 0 {
		aS = cQ
		ae = ad
		aT = al
		aU = am
		goto g
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cR = cQ
	cS = fC
	goto O
P:
	cT = ae
	goto Q
R:
	cU = x
	goto S
T:
	cV = *(*int32)(unsafe.Add(a, uint32(aW+44)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+2)))
	aX = base.B2i32(fF&1 == 0)
	j = cV
	goto U
V:
	if aX == 0 {
		goto bv
	}
	cW = aX
bw:
	bL = cW
	bM = j
	y = an
	z = O
	P = j + 16
	goto k
bx:
	bI = bH
	goto W
bv:
	bH = *(*int32)(unsafe.Add(a, uint32(j+96)))
	if bH != 0 {
		goto bx
	}
	cW = bH
	goto bw
X:
	bJ = 0
	fI = m.G1
	if fI == 2 {
		goto by
	}
	cY = bJ
	cZ = bJ
bz:
	fP = m.G1
	if fP == 2 {
		goto bA
	}
	c0 = bJ
bB:
	fW = m.G1
	if fW == 0 {
		goto bC
	}
	aY = cY
	aZ = cZ
bD:
	fZ = m.G1
	if fZ == 0 {
		goto bE
	}
	a0 = aY
bF:
	f1 = m.G1
	c3 = 0
	if base.B2i32(f1 == c3)|base.B2i32(c0 == c3) != 0 {
		goto bG
	}
	c4 = a0
bH:
	bK = c4
p:
	f4 = m.G1
	if f4 == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ge = m.G1
	if ge == 1 {
		k = d
		l = e
		n = bI
		o = j
		p = aV
		q = B
		r = an
		s = f
		t = O
		u = 2
		goto a
	}
	D = c6
	goto Y
by:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 8
	fM = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(cX)))
	fO = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	cY = fN
	cZ = fO
	goto bz
bJ:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = 0
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = a0
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = aZ
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 8
	c6 = 0
	goto q
bA:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	c0 = fV
	goto bB
bC:
	fX = m.G0
	c1 = fX - 16
	m.G0 = c1
	fY = *(*int32)(unsafe.Add(a, _consts[101]))
	aY = fY
	aZ = c1
	goto bD
bE:
	if aY == 0 {
		goto bK
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[102]))
	if f0 == 0 {
		bK = aY
		goto p
	}
	m.StepsLeft = b - 1
	c2 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = c2
	a0 = c2
	goto bF
bK:
	bK = 28494832
	goto p
bG:
	m.StepsLeft = b - 1
	f2 = Fn11198(m, a0)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		goto bJ
	}
	c4 = f2
	goto bH
bI:
	m.G0 = aZ + 16
	c6 = bK
	goto q
Z:
	if D == 0 {
		goto r
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(D+72))))
	if gg != 0 {
		goto r
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(D+73))))
	if c7 == 0 {
		bL = c7
		bM = j
		y = D
		z = O
		P = j + 16
		goto k
	}
r:
	c8 = 0
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	a1 = base.B2i32(gh&1 == c8)
	af = c8
	goto aa
ab:
	if a1 != 0 {
		a5 = a1
		ag = af
		a6 = D
		a7 = O
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+96)))
	gj = base.B2i32(a2 == 0)
	if a2 == 0 {
		a5 = gj
		ag = af
		a6 = D
		a7 = a2
		goto h
	}
	gk = *(*int32)(unsafe.Add(a, uint32(D)))
	a3 = c + 40
	ao = gk
	ap = a2
	goto ac
ad:
	m.StepsLeft = b - 1
	gm = Fn9434(m, ap, ao, a3)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		k = d
		l = e
		n = a3
		o = j
		p = af
		q = B
		r = ao
		s = f
		t = ap
		u = 3
		goto a
	}
	a4 = gm
	goto ae
af:
	c9 = base.B2i32(a4 == 0)
	if a4 == 0 {
		a5 = c9
		ag = af
		a6 = ao
		a7 = ap
		goto h
	}
	gq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	da = c9
	db = gq
	goto ag
ah:
	de = j
	df = ag
	goto ak
ai:
	dd = ag
	goto aj
al:
	gt = *(*int32)(unsafe.Add(a, uint32(B+8)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt+32)))
	dg = *(*int32)(unsafe.Add(a, uint32(P+4)))
	aq = base.B2i32(dg == 0)
	I = gu
	ar = dg
	goto am
an:
	dh = gv
	goto ao
ap:
	m.StepsLeft = b - 1
	gx = Fn10876(m, ar, I, 0)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		k = d
		l = e
		n = aq
		o = I
		p = P
		q = ar
		r = y
		s = f
		t = z
		u = 4
		goto a
	}
	A = gx
	goto aq
ar:
	gA = base.B2i32(A == 0)
	if A == 0 {
		R = gA
		S = P
		T = A
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(A+8)))
	gB = base.B2i32(Q == 0)
	if Q == 0 {
		R = gB
		S = Q
		T = A
		goto c
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	a8 = gC&15 - 7
	switch a8 {
	case 0:
		R = a8
		S = Q
		T = A
		goto c
	default:
		di = a8
		J = I
		dj = Q
		E = A
		goto av
	case 4:
		at = a8
		K = I
		au = Q
		G = A
		goto d
	}
as:
	m.StepsLeft = b - 1
	gE = Fn10988(m, ak, f, I, d, e, 16, X)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		k = d
		l = e
		n = R
		o = I
		p = S
		q = T
		r = y
		s = f
		t = z
		u = 5
		goto a
	}
	bN = gE
	goto at
aw:
	dk = *(*int32)(unsafe.Add(a, uint32(E+16)))
	a9 = base.B2i32(dk == 0)
	F = dk
	goto ax
ay:
	if a9 != 0 {
		bb = a9
		g = F
		goto i
	}
	dl = F & 3
	if dl != 0 {
		bb = dl
		g = F
		goto i
	}
	dm = *(*int32)(unsafe.Add(a, uint32(F)))
	dn = base.B2i32(dm&8223 != 8195)
	if dm&8223 != 8195 {
		bb = dn
		g = F
		goto i
	}
	bO = dn
	goto az
aA:
	do = 0
	gK = m.G1
	if gK == 2 {
		goto bL
	}
	ba = F
	dq = do
bM:
	gR = m.G1
	if gR == 2 {
		goto bN
	}
	bP = do
bO:
	gY = m.G1
	if gY == 0 {
		goto bP
	}
	as = dq
bQ:
	g0 = m.G1
	if as != 0 {
		goto bR
	}
	dr = 1
bS:
	if dr != 0 {
		goto bT
	}
	bR = as
bU:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(bP == 1) != 0 {
		goto bV
	}
	du = ba
bW:
	g8 = m.G1
	if g8 == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hi = m.G1
	if hi == 1 {
		k = d
		l = e
		n = bO
		o = J
		p = F
		q = E
		r = y
		s = f
		t = z
		u = 6
		goto a
	}
	dz = dy
	goto aB
bL:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 8
	gO = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(dp)))
	gQ = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	ba = gP
	dq = gQ
	goto bM
t:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = dw
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = ba
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = dv
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 8
	dy = 0
	goto s
bN:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	bP = gX
	goto bO
bP:
	gZ = *(*int32)(unsafe.Add(a, _consts[105]))
	as = gZ
	goto bQ
bR:
	dr = g0
	goto bS
bT:
	g1 = m.G1
	ds = 0
	if base.B2i32(g1 == ds)|base.B2i32(bP == ds) != 0 {
		goto bY
	}
	bQ = as
bZ:
	g4 = m.G1
	if g4 == 0 {
		goto b0
	}
b1:
	bR = bQ
	goto bU
bY:
	m.StepsLeft = b - 1
	g2 = Fn9997(m, 25303091, 17)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		dv = as
		dw = 0
		goto t
	}
	bQ = g2
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, _consts[105])) = bQ
	goto b1
bV:
	m.StepsLeft = b - 1
	g6 = Fn10697(m, ba, bR)
	a = m.M
	b = m.StepsLeft
	dt = 1
	g7 = m.G1
	if g7 == dt {
		dv = bR
		dw = dt
		goto t
	}
	du = g6
	goto bW
bX:
	dy = du
	goto s
aC:
	hk = base.B2i32(g == 0)
	if g == 0 {
		at = hk
		K = J
		au = g
		G = E
		goto d
	}
	dA = g & 3
	if dA != 0 {
		at = dA
		K = J
		au = g
		G = E
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)))
	dC = base.B2i32(dB&31 != 2)
	if dB&31 != 2 {
		at = dC
		K = J
		au = g
		G = E
		goto d
	}
	bS = dC
	goto aD
aE:
	m.StepsLeft = b - 1
	hm = Fn7645(m, f, g)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		k = d
		l = e
		n = bS
		o = J
		p = g
		q = E
		r = y
		s = f
		t = z
		u = 7
		goto a
	}
	bc = hm
	goto aF
aG:
	dD = base.B2i32(bc == 0)
	if bc == 0 {
		d5 = d
		d6 = e
		d7 = dD
		d8 = J
		ce = g
		d9 = E
		ea = y
		cf = f
		eb = z
		goto aZ
	}
	dE = dD
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 5008
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 42962300954
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = G
	if X != 0 {
		goto b2
	}
	bT = 256
b3:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bT
	av = base.B2i32(d < 129)
	aw = bT
	goto aJ
b2:
	bT = 320
	goto b3
aK:
	if av != 0 {
		aB = d
		aC = e
		bn = av
		aD = aw
		bZ = G
		goto l
	}
	hr = *(*int32)(unsafe.Add(a, uint32(G+8)))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	if hs&15 != 0 {
		aB = d
		aC = e
		bn = av
		aD = aw
		bZ = G
		goto l
	}
	bd = c + 108
	be = c + 68
	bf = c + 76
	goto aL
aM:
	bU = 0
	hu = m.G1
	if hu == 2 {
		goto b4
	}
	ax = be
	ay = e
	ah = bf
	H = bd
	bV = X
	dF = bU
	bW = bU
b5:
	hG = m.G1
	if hG == 2 {
		goto b6
	}
	az = bU
b7:
	hN = m.G1
	if hN == 0 {
		goto b8
	}
	bg = dF
b9:
	hQ = m.G1
	dG = 0
	if base.B2i32(hQ == dG)|base.B2i32(az == dG) != 0 {
		goto ca
	}
	V = bg
cb:
	hT = m.G1
	if hT == 0 {
		goto cc
	}
	aA = bW
cd:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(az == 1) != 0 {
		goto ce
	}
	bh = ay
cf:
	hY = m.G1
	hZ = m.G1
	if hZ != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = V
	*(*int32)(unsafe.Add(a, uint32(H))) = 2
	dI = base.B2i32(bV == 0)
ch:
	if dI != 0 {
		goto ci
	}
	dJ = 1
cj:
	if dJ != 0 {
		goto ck
	}
	bY = H
cl:
	h4 = m.G1
	if h4 == 0 {
		goto cm
	}
cn:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(az == 3) != 0 {
		goto co
	}
	dK = bY
cp:
	dL = dK
cq:
	h9 = m.G1
	if h9 == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ik = m.G1
	if ik == 1 {
		k = bd
		l = e
		n = be
		o = K
		p = aw
		q = bf
		r = y
		s = f
		t = z
		u = 8
		goto a
	}
	dN = dM
	goto aN
b4:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 28
	hy = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(U)))
	hA = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(U)+12))
	hC = *(*int32)(unsafe.Add(a, uint32(U)+16))
	hD = *(*int32)(unsafe.Add(a, uint32(U)+20))
	hE = *(*int32)(unsafe.Add(a, uint32(U)+24))
	hF = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ax = hz
	ay = hF
	ah = hA
	H = hB
	bV = hC
	dF = hD
	bW = hE
	goto b5
f:
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = bm
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 4
	ig = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(W))) = ax
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bV
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = bk
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = bl
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 28
	dM = 0
	goto u
b6:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	az = hM
	goto b7
b8:
	hO = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = hO | 1
	hP = *(*int32)(unsafe.Add(a, uint32(H)))
	bg = hP
	goto b9
ca:
	m.StepsLeft = b - 1
	hR = Fn4018(m, bg)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		bi = ay
		bj = H
		bk = bg
		bl = bW
		bm = 0
		goto f
	}
	V = hR
	goto cb
cc:
	hU = *(*int32)(unsafe.Add(a, uint32(H)))
	aA = hU
	goto cd
ce:
	m.StepsLeft = b - 1
	hW = Fn4033(m, V, ay, aA)
	a = m.M
	b = m.StepsLeft
	dH = 1
	hX = m.G1
	if hX == dH {
		bi = ay
		bj = H
		bk = V
		bl = aA
		bm = dH
		goto f
	}
	bh = hW
	goto cf
cg:
	dI = bh
	goto ch
ci:
	dJ = hY
	goto cj
ck:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(az == 2) != 0 {
		goto cs
	}
	bX = H
ct:
	h3 = m.G1
	if h3 == 0 {
		dL = bX
		goto cq
	}
	bY = bX
	goto cl
cs:
	m.StepsLeft = b - 1
	h1 = Fn4034(m, V)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		bi = bh
		bj = H
		bk = V
		bl = aA
		bm = 2
		goto f
	}
	bX = h1
	goto ct
cm:
	h5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = h5 | 64
	goto cn
co:
	m.StepsLeft = b - 1
	h7 = Fn6000(m)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		bi = bh
		bj = bY
		bk = V
		bl = aA
		bm = 3
		goto f
	}
	dK = h7
	goto cp
cr:
	*(*int32)(unsafe.Add(a, uint32(ax+4))) = dL
	dM = ax
	goto u
aO:
	im = *(*int32)(unsafe.Add(a, uint32(c)+76))
	in = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dO = in
	dP = im
	goto aP
aQ:
	dQ = 80
	b0 = ak + dQ
	dR = *(*int32)(unsafe.Add(a, uint32(b0)))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b0))) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 303130
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(base.B2i32(X != aE))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dR
	*(*int32)(unsafe.Add(a, uint32(c)+61)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + dQ
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 32
	bo = c + 40
	b1 = b0
	b2 = dR
	goto aR
aS:
	m.StepsLeft = b - 1
	iq = Fn10990(m, ak, bo, aC)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		k = bo
		l = aC
		n = bn
		o = K
		p = aD
		q = b1
		r = b2
		s = f
		t = z
		u = 9
		goto a
	}
	dS = iq
	goto aT
aU:
	m.G0 = c + 112
	m.StepsLeft = b
	return b3
aW:
	dZ = 0
	iu = m.G1
	if iu == 2 {
		goto cu
	}
	cd = 25293061
	bp = dZ
cv:
	iB = m.G1
	if iB == 2 {
		goto cw
	}
	d1 = dZ
cx:
	iI = m.G1
	if iI == 0 {
		goto cy
	}
cz:
	iK = m.G1
	d3 = 0
	if base.B2i32(iK == d3)|base.B2i32(d1 == d3) != 0 {
		goto cA
	}
cB:
	iM = m.G1
	if iM == 0 {
		goto cC
	}
cD:
	iW = m.G1
	if iW == 1 {
		k = b4
		l = b5
		n = b6
		o = b7
		p = b8
		q = b9
		r = ca
		s = cb
		t = cc
		u = 10
		goto a
	}
	goto aX
cu:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 8
	iy = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(iy)))
	iz = *(*int32)(unsafe.Add(a, uint32(d0)))
	iA = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	cd = iz
	bp = iA
	goto cv
cE:
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = 0
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 4
	iS = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = cd
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = bp
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 8
	goto cD
cw:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 4
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	d1 = iH
	goto cx
cy:
	iJ = m.G0
	d2 = iJ - 16
	m.G0 = d2
	*(*int32)(unsafe.Add(a, uint32(d2)+12)) = bp
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn5111(m, cd, bp)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		goto cE
	}
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	cg = 0
	iZ = m.G1
	if iZ == 2 {
		goto cF
	}
	ed = cg
	ee = cg
cG:
	i6 = m.G1
	if i6 == 2 {
		goto cH
	}
	ef = cg
cI:
	jd = m.G1
	if jd == 0 {
		goto cJ
	}
	ch = ed
	ci = ee
cK:
	jh = m.G1
	eg = 0
	if base.B2i32(jh == eg)|base.B2i32(ef == eg) != 0 {
		goto cL
	}
cM:
	jj = m.G1
	if jj == 0 {
		goto cN
	}
cO:
	jt = m.G1
	if jt == 1 {
		k = d5
		l = d6
		n = d7
		o = d8
		p = ce
		q = d9
		r = ea
		s = cf
		t = eb
		u = 11
		goto a
	}
	goto a1
cF:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 8
	i3 = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(i3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(ec)))
	i5 = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	ed = i5
	ee = i4
	goto cG
cP:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = 0
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	jp = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ci
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = ch
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 8
	goto cO
cH:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 4
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	ef = jc
	goto cI
cJ:
	je = m.G0
	bq = je - 16
	m.G0 = bq
	jf = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	jg = Fn7626(m, cf)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(bq))) = jg
	ch = jf
	ci = bq
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn5083(m, ch, 25367508, ci)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		goto cP
	}
	goto cM
cN:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12350(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, fu, fv, fw, fx, fy, F, fz, fA, fB, fC, fD, fE, fF, fG, fH int32
	var fI, fJ, fK, fL, S, I, bi, de, X, Y, Z, df, aa, ab, ac, at int32
	var ad, fM, fN, fO, fP, fQ, fR, fS, ae, fT, fU, dg, am, af, fV, au int32
	var dh, di, fW, dj, dk, av, cm, ai, fX, dl, cn, fY, fZ, f0, f1, f2 int32
	var bj, f3, f4, f5, f6, bk, an, co, dm, f7, f8, f9, ga, gb, gc, gd int32
	var dn, ge, cp, gf, cq, gg, do, gh, gi, dp, gj, gk, gl, gm, gn, gp int32
	var gq, gr, bl, gs, gt, gu, dq, gv, bm, gw, bn, gx, dr, d, g, aw int32
	var ds, dt, z, J, h, c, A, B, f, i, D, gy, du, j, cr, gz int32
	var dv, gA, gB, bo, gC, gD, dw, gE, bp, gF, dx, gG, ax, bq, gH, dy int32
	var gI, gJ, gK, cs, gL, br, gM, gN, gO, gP, gQ, gR, dz, gS, gT, bs int32
	var ct, gU, gV, gW, gX, gY, gZ, g0, g1, dA, g2, g3, dB, g4, g5, g6 int32
	var g7, g8, g9, ha, dC, hb, hc, hd, dD, he, e, hf, hg, dE, dF, hh int32
	var hi, ay, hj, dG, hk, hl, hm, cu, hn, ao, ho, hp, hq, hr, hs, ht int32
	var dH, hu, hv, bt, cv, hw, hx, hy, hz, hA, hB, hC, hD, dI, hE, hF int32
	var dJ, hG, hH, hI, hJ, hK, hL, hM, dK, hN, hO, hP, dL, hQ, C, hR int32
	var hS, dM, az, hT, hU, cw, bu, T, cx, hV, dN, dO, U, dP, ap, ag int32
	var hW, V, dQ, hX, dR, dS, dT, dU, aA, cy, hY, hZ, h0, L, h1, h2 int32
	var dV, h3, dW, h4, dX, bv, dY, aB, aC, bw, dZ, bx, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, h5, eb, ec, N, ed, by, bz, bA, ee int32
	var aj, h6, cz, h7, ef, h8, cA, K, W, h9, eg, ia, ib, ic, id, ie int32
	var cB, ig, ih, ii, aD, aE, eh, ij, ik, il, im, in, io, ip, cC, iq int32
	var ir, bB, ei, is, ej, it, iu, iv, iw, ek, ix, el, iy, iz, em, iA int32
	var iB, iC, iD, iE, iF, cD, iG, iH, iI, iJ, iK, iL, en, bC, aF, eo int32
	var ep, bD, iM, eq, E, bE, iN, iO, er, es, et, cE, iP, eu, aG, bF int32
	var iQ, ev, cF, iR, ew, ex, bG, bH, cG, iS, iT, iU, aq, ar, cH, iV int32
	var iW, ak, iX, iY, iZ, aH, i0, bI, i1, cI, aI, i2, cJ, ey, i3, i4 int32
	var cK, ez, i5, i6, cL, eA, i7, i8, eB, bJ, i9, cM, bK, eC, ja, jb int32
	var bL, jc, bM, eD, cN, cO, cP, jd, bN, bO, aJ, O, aK, aL, aM, aN int32
	var aO, je, jf, eE, aP, bP, jg, eF, cQ, jh, eG, eH, bQ, bR, ji, jj int32
	var jk, bS, bT, aQ, aR, aS, P, aT, aU, aV, jl, jm, eI, aW, bU, jn int32
	var eJ, cR, jo, eK, eL, bV, bW, jp, jq, jr, bX, Q, aX, aY, bY, aZ int32
	var a0, a1, a2, js, jt, eM, a3, bZ, ju, eN, cS, jv, eO, eP, b0, b1 int32
	var jw, jx, jy, eQ, b2, cT, cU, cV, cW, cX, cY, cZ, jz, jA, b3, b4 int32
	var jB, jC, jD, eR, c0, eS, ah, c1, c2, c3, c4, c5, c6, jE, jF, eT int32
	var a4, b5, jG, eU, c7, jH, eV, eW, b6, b7, jI, jJ, jK, b8, b9, ca int32
	var c8, cb, cc, cd, ce, cf, cg, a5, as, a6, jL, jM, ch, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, c9, e8, e9, fa, fb, fc, jN, ci int32
	var R, cj, a7, a8, a9, ba, bb, al, bc, bd, be, bf, bg, jO, jP, fd int32
	var bh, ck, jQ, fe, da, jR, ff, db, dc, cl, jS, jT, jU, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, jV, jW, dd, jX, jY int32
	var jZ, k, l, n, o, p, q, r, s, t, u, v, w, x, y, j0 int32
	var j1, j2, j3, j4, j5, G, j6, j7, j8 int32
	H = 0
	fu = m.G1
	if fu == 2 {
		goto E
	}
	S = l0
	I = l1
	bi = H
	de = H
	X = H
	Y = H
	Z = H
	df = H
	aa = H
	ab = H
	ac = H
	at = H
	ad = H
F:
	fM = m.G1
	if fM == 2 {
		goto G
	}
	ae = H
H:
	fT = m.G1
	if fT == 0 {
		goto I
	}
	am = de
	af = df
J:
	fV = m.G1
	if fV == 0 {
		goto K
	}
	av = bi
	cm = am
	ai = at
L:
	fX = m.G1
	dl = 0
	if base.B2i32(fX == dl)|base.B2i32(ae == dl) != 0 {
		goto M
	}
	bm = cm
N:
	gw = m.G1
	if gw == 0 {
		goto O
	}
	bn = bm
P:
	gx = m.G1
	if gx == 0 {
		goto Q
	}
	dr = ac
R:
	d = S
	g = I
	aw = av
	ds = bn
	dt = X
	z = Y
	J = Z
	h = ae
	c = af
	A = aa
	B = ab
	f = dr
	i = ai
	D = ad
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = m.G1
	if gy == 0 {
		goto T
	}
	j = ds
	cr = dt
U:
	gz = m.G1
	if gz == 0 {
		goto V
	}
	bo = cr
W:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(h == 1) != 0 {
		goto X
	}
	bp = bo
Y:
	gF = m.G1
	if gF == 0 {
		goto Z
	}
	ax = aw
	bq = bp
aa:
	gH = m.G1
	if ax != 0 {
		goto ab
	}
	dy = 1
ac:
	if dy != 0 {
		goto ad
	}
	br = ax
ae:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(h == 3) != 0 {
		goto af
	}
	e = bq
ag:
	hf = m.G1
	if hf == 0 {
		goto ah
	}
	ay = br
ai:
	hj = m.G1
	if ay != 0 {
		goto aj
	}
	dG = 1
ak:
	if dG != 0 {
		goto al
	}
	ao = ay
am:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(h == 5) != 0 {
		goto an
	}
	C = J
ao:
	hR = m.G1
	if hR == 0 {
		goto ap
	}
	bu = ao
	T = j
	cx = D
aq:
	hV = m.G1
	if hV == 0 {
		goto ar
	}
	dN = z
as:
	dO = bu
	U = dN
	dP = A
	ap = B
	ag = cx
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = m.G1
	if hW == 0 {
		goto au
	}
	aA = dO
	cy = dP
av:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(h == 6) != 0 {
		goto aw
	}
	L = cy
ax:
	h1 = m.G1
	if h1 == 0 {
		goto ay
	}
	d1 = aA
	d2 = U
	d3 = L
	d4 = ap
	d5 = ag
az:
	d6 = d1
	d7 = d2
	d8 = d3
	d9 = d4
	ea = d5
aA:
	h5 = m.G1
	if h5 != 0 {
		goto aB
	}
	eb = e
aC:
	ec = d6
	N = eb
	ed = e
	by = d7
	bz = C
	bA = d8
	ee = d9
	aj = ea
aD:
	h6 = m.G1
	if h6 == 0 {
		goto aE
	}
	cA = ec
	K = ed
	W = ee
aF:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(h == 7) != 0 {
		goto aG
	}
aH:
	iK = m.G1
	if iK == 0 {
		goto aI
	}
	en = cA
aJ:
	bC = d
	aF = en
	eo = by
	ep = bz
	bD = bA
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iM = m.G1
	if iM == 0 {
		goto aL
	}
	E = eo
	bE = ep
aM:
	iN = m.G1
	if iN == 0 {
		goto aN
	}
	bG = bC
	bH = aF
	cG = bE
aO:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(h == 8) != 0 {
		goto aP
	}
aQ:
	iU = m.G1
	if iU == 0 {
		goto aR
	}
	aq = bG
	ar = bH
	cH = cG
m:
	iV = m.G1
	if iV == 0 {
		goto aS
	}
	ak = cH
aT:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(h == 9) != 0 {
		goto aU
	}
	aH = E
aV:
	i0 = m.G1
	if i0 == 0 {
		goto aW
	}
	cN = ar
	cO = aH
	cP = bD
aX:
	jd = m.G1
	if jd == 0 {
		b8 = aq
		b9 = g
		ca = cN
		c8 = N
		cb = K
		cc = cO
		cd = ak
		ce = h
		cf = c
		cg = cP
		a5 = W
		as = i
		a6 = aj
		goto n
	}
	bN = aq
	bO = cN
	aJ = N
	O = K
	aK = cO
	aL = ak
	aM = cP
	aN = W
	aO = aj
h:
	je = m.G1
	if je == 0 {
		goto aY
	}
	bQ = bN
	bR = bO
aZ:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(h == 10) != 0 {
		goto a0
	}
a1:
	jk = m.G1
	if jk == 0 {
		goto a2
	}
	bS = bQ
	bT = bR
	aQ = aJ
	aR = O
	aS = aK
	P = aL
	aT = aM
	aU = aN
	aV = aO
i:
	jl = m.G1
	if jl == 0 {
		goto a3
	}
	bV = bS
	bW = bT
a4:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(h == 11) != 0 {
		goto a5
	}
a6:
	jr = m.G1
	if jr == 0 {
		goto a7
	}
	bX = bV
	Q = bW
	aX = aQ
	aY = aR
	bY = aS
	aZ = P
	a0 = aT
	a1 = aU
	a2 = aV
j:
	js = m.G1
	if js == 0 {
		goto a8
	}
	b0 = bX
	b1 = bY
a9:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(h == 12) != 0 {
		goto ba
	}
bb:
	jy = m.G1
	if jy == 0 {
		goto bc
	}
	eQ = b0
	b2 = Q
	cT = aX
	cU = aY
	cV = b1
	cW = aZ
	cX = a0
	cY = a1
	cZ = a2
bd:
	jz = m.G1
	if jz == 0 {
		goto be
	}
	b3 = eQ
	b4 = g
bf:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(h == 13) != 0 {
		goto bg
	}
bh:
	jD = m.G1
	if jD == 0 {
		goto bi
	}
	eR = b3
	c0 = b4
	eS = b2
	ah = cT
	c1 = cU
	c2 = cV
	c3 = cW
	c4 = cX
	c5 = cY
	c6 = cZ
bj:
	jE = m.G1
	if jE == 0 {
		goto bk
	}
	b6 = eR
	b7 = eS
bl:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(h == 14) != 0 {
		goto bm
	}
bn:
	jK = m.G1
	if jK == 0 {
		goto bo
	}
	b8 = b6
	b9 = c0
	ca = b7
	c8 = ah
	cb = c1
	cc = c2
	cd = c3
	ce = h
	cf = c
	cg = c4
	a5 = c5
	as = i
	a6 = c6
n:
	jL = m.G1
	if jL == 0 {
		goto bp
	}
	eY = c8
	eZ = f
bq:
	e0 = b8
	e1 = b9
	e2 = ca
	e3 = eY
	e4 = cb
	e5 = cc
	e6 = cd
	e7 = ce
	c9 = cf
	e8 = cg
	e9 = a5
	fa = eZ
	fb = as
	fc = a6
br:
	jN = m.G1
	if jN == 0 {
		goto bs
	}
	ci = e0
	R = e1
	cj = e2
	a7 = e3
	a8 = e4
	a9 = e5
	ba = e6
	bb = e7
	al = c9
	bc = e8
	bd = e9
	be = fa
	bf = fb
	bg = fc
k:
	jO = m.G1
	if jO == 0 {
		goto bt
	}
	dc = ci
	cl = cj
bu:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(bb == 15) != 0 {
		goto bv
	}
bw:
	jU = m.G1
	if jU == 0 {
		goto bx
	}
	fg = dc
	fh = R
	fi = cl
	fj = a7
	fk = a8
	fl = a9
	fm = ba
	fn = bb
	fo = al
	fp = bc
	fq = bd
	fr = be
	fs = bf
	ft = bg
by:
	jV = m.G1
	if jV == 0 {
		goto bz
	}
	dd = fg
bA:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(fn == 16) != 0 {
		goto bB
	}
bC:
	jZ = m.G1
	if jZ == 0 {
		goto bD
	}
	m.StepsLeft = b
	return
E:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 52
	fy = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(F)))
	fA = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(F)+16))
	fD = *(*int32)(unsafe.Add(a, uint32(F)+20))
	fE = *(*int32)(unsafe.Add(a, uint32(F)+24))
	fF = *(*int32)(unsafe.Add(a, uint32(F)+28))
	fG = *(*int32)(unsafe.Add(a, uint32(F)+32))
	fH = *(*int32)(unsafe.Add(a, uint32(F)+36))
	fI = *(*int32)(unsafe.Add(a, uint32(F)+40))
	fJ = *(*int32)(unsafe.Add(a, uint32(F)+44))
	fK = *(*int32)(unsafe.Add(a, uint32(F)+48))
	fL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	S = fz
	I = fL
	bi = fA
	de = fB
	X = fC
	Y = fD
	Z = fF
	df = fE
	aa = fG
	ab = fH
	ac = fI
	at = fJ
	ad = fK
	goto F
a:
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = y
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 4
	j5 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = x
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 52
	m.StepsLeft = b
	return
G:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	ae = fS
	goto H
I:
	fU = m.G0
	dg = fU - 112
	m.G0 = dg
	am = base.B2i32(I == 0)
	af = dg
	goto J
K:
	if am != 0 {
		ci = S
		R = I
		cj = bi
		a7 = am
		a8 = X
		a9 = Y
		ba = Z
		bb = ae
		al = af
		bc = aa
		bd = ab
		be = ac
		bf = at
		bg = ad
		goto k
	}
	if I&3 != 0 {
		ci = S
		R = I
		cj = bi
		a7 = am
		a8 = X
		a9 = Y
		ba = Z
		bb = ae
		al = af
		bc = aa
		bd = ab
		be = ac
		bf = at
		bg = ad
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	if au&31 != 7 {
		ci = S
		R = I
		cj = au
		a7 = am
		a8 = X
		a9 = Y
		ba = Z
		bb = ae
		al = af
		bc = aa
		bd = ab
		be = ac
		bf = at
		bg = ad
		goto k
	}
	if au&8192 != 0 {
		goto bE
	}
	di = I + 12
	fW = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = di
	dk = fW
bF:
	av = au
	cm = dj
	ai = dk
	goto L
bE:
	dh = int32(uint32(au) >> 15)
	dj = dh
	dk = dh & 127
	goto bF
M:
	cn = 0
	fY = m.G1
	if fY == 2 {
		goto bG
	}
	bk = S
	an = ai
	co = cn
	dm = cn
bH:
	f7 = m.G1
	if f7 == 2 {
		goto bI
	}
	dn = cn
bJ:
	ge = m.G1
	if ge != 0 {
		goto bK
	}
	cp = base.B2i32(357913941 < uint32(an))
bL:
	gf = m.G1
	if gf == 0 {
		goto bM
	}
	cq = cp
bN:
	gg = m.G1
	do = 0
	if base.B2i32(gg == do)|base.B2i32(dn == do) != 0 {
		goto bO
	}
	dp = co
bP:
	gj = m.G1
	if gj == 0 {
		goto bQ
	}
o:
	gk = m.G1
	if gk == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gv = m.G1
	if gv == 1 {
		k = S
		l = I
		n = av
		o = cm
		p = X
		q = Y
		r = Z
		s = af
		t = aa
		u = ab
		v = ac
		w = ai
		x = ad
		y = 0
		goto a
	}
	bm = dq
	goto N
bG:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 16
	f2 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	f4 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bk = f3
	an = f4
	co = f6
	dm = f5
	goto bH
bS:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = 0
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = co
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 16
	dq = 0
	goto p
bI:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	dn = gd
	goto bJ
bK:
	cp = dm
	goto bL
bM:
	if cp != 0 {
		goto o
	}
	cq = bk + 36
	goto bN
bO:
	m.StepsLeft = b - 1
	gh = Fn5661(m, an, 12)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		goto bS
	}
	dp = gh
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(cq))) = dp
	*(*int32)(unsafe.Add(a, uint32(bk+32))) = an
	goto o
bR:
	dq = base.B2i32(uint32(an) < 357913942)
	goto p
O:
	if bm == 0 {
		fg = S
		fh = I
		fi = av
		fj = bm
		fk = X
		fl = Y
		fm = Z
		fn = ae
		fo = af
		fp = aa
		fq = ab
		fr = ac
		fs = ai
		ft = ad
		goto by
	}
	bn = base.B2i32(ai == 0)
	goto P
Q:
	if bn != 0 {
		e0 = S
		e1 = I
		e2 = av
		e3 = bn
		e4 = X
		e5 = Y
		e6 = Z
		e7 = ae
		c9 = af
		e8 = aa
		e9 = ab
		fa = ac
		fb = ai
		fc = ad
		goto br
	}
	dr = 0
	goto R
T:
	m.StepsLeft = b - 1
	du = Fn4041(m, g, f)
	a = m.M
	b = m.StepsLeft
	j = du
	cr = base.B2i32(du == 0)
	goto U
V:
	if cr != 0 {
		goto q
	}
	if j&3 != 0 {
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(j)))
	gA = base.B2i32(dv&31 != 7)
	if dv&31 == 7 {
		ec = aw
		N = j
		ed = gA
		by = z
		bz = J
		bA = A
		ee = B
		aj = 0
		goto aD
	}
q:
	gB = *(*int32)(unsafe.Add(a, _consts[106]))
	bo = gB
	goto W
X:
	m.StepsLeft = b - 1
	gD = Fn7645(m, j, bo)
	a = m.M
	b = m.StepsLeft
	dw = 1
	gE = m.G1
	if gE == dw {
		k = d
		l = g
		n = aw
		o = j
		p = bo
		q = z
		r = J
		s = c
		t = A
		u = B
		v = f
		w = i
		x = D
		y = dw
		goto a
	}
	bp = gD
	goto Y
Z:
	dx = base.B2i32(bp == 0)
	if bp == 0 {
		eR = d
		c0 = g
		eS = aw
		ah = j
		c1 = dx
		c2 = z
		c3 = J
		c4 = A
		c5 = B
		c6 = D
		goto bj
	}
	gG = *(*int32)(unsafe.Add(a, _consts[107]))
	ax = gG
	bq = dx
	goto aa
ab:
	dy = gH
	goto ac
ad:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(h == 2) != 0 {
		goto bT
	}
	cs = ax
bU:
	gL = m.G1
	if gL == 0 {
		goto bV
	}
bW:
	br = cs
	goto ae
bT:
	m.StepsLeft = b - 1
	gJ = Fn9997(m, 25196599, 7)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		k = d
		l = g
		n = ax
		o = j
		p = bq
		q = z
		r = J
		s = c
		t = A
		u = B
		v = f
		w = i
		x = D
		y = 2
		goto a
	}
	cs = gJ
	goto bU
bV:
	*(*int32)(unsafe.Add(a, _consts[107])) = cs
	goto bW
af:
	gN = m.G1
	if gN == 2 {
		goto bX
	}
	bs = j
	ct = br
bY:
	gU = m.G1
	gV = m.G1
	if gV == 2 {
		goto bZ
	}
	dA = 0
b0:
	if base.B2i32(gU == 0)|base.B2i32(dA == 0) != 0 {
		goto b1
	}
	dB = bs
b2:
	g4 = m.G1
	if g4 == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	he = m.G1
	if he == 1 {
		k = d
		l = g
		n = br
		o = j
		p = bq
		q = z
		r = J
		s = c
		t = A
		u = B
		v = f
		w = i
		x = D
		y = 3
		goto a
	}
	e = dD
	goto ag
bX:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 8
	gR = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(dz)))
	gT = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	bs = gS
	ct = gT
	goto bY
b4:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = bs
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = ct
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 8
	dD = 0
	goto r
bZ:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	dA = g1
	goto b0
b1:
	m.StepsLeft = b - 1
	g2 = Fn10693(m, bs, ct, 2)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		goto b4
	}
	dB = g2
	goto b2
b3:
	dD = dB
	goto r
ah:
	hg = base.B2i32(e == 0)
	if e == 0 {
		bN = d
		bO = hg
		aJ = j
		O = e
		aK = z
		aL = J
		aM = A
		aN = B
		aO = D
		goto h
	}
	dE = e & 3
	if dE != 0 {
		bN = d
		bO = dE
		aJ = j
		O = e
		aK = z
		aL = J
		aM = A
		aN = B
		aO = D
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	hh = base.B2i32(dF&31 != 7)
	if dF&31 != 7 {
		bN = d
		bO = hh
		aJ = j
		O = e
		aK = z
		aL = J
		aM = A
		aN = B
		aO = D
		goto h
	}
	hi = *(*int32)(unsafe.Add(a, _consts[108]))
	ay = hi
	goto ai
aj:
	dG = hj
	goto ak
al:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(h == 4) != 0 {
		goto b5
	}
	cu = ay
b6:
	hn = m.G1
	if hn == 0 {
		goto b7
	}
b8:
	ao = cu
	goto am
b5:
	m.StepsLeft = b - 1
	hl = Fn9997(m, 25251332, 11)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		k = d
		l = g
		n = ay
		o = j
		p = e
		q = z
		r = J
		s = c
		t = A
		u = B
		v = f
		w = i
		x = D
		y = 4
		goto a
	}
	cu = hl
	goto b6
b7:
	*(*int32)(unsafe.Add(a, _consts[108])) = cu
	goto b8
an:
	hp = m.G1
	if hp == 2 {
		goto b9
	}
	bt = j
	cv = ao
ca:
	hw = m.G1
	hx = m.G1
	if hx == 2 {
		goto cb
	}
	dI = 0
cc:
	if base.B2i32(hw == 0)|base.B2i32(dI == 0) != 0 {
		goto cd
	}
	dJ = bt
ce:
	hG = m.G1
	if hG == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hQ = m.G1
	if hQ == 1 {
		k = d
		l = g
		n = ao
		o = j
		p = e
		q = z
		r = J
		s = c
		t = A
		u = B
		v = f
		w = i
		x = D
		y = 5
		goto a
	}
	C = dL
	goto ao
b9:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 8
	ht = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(dH)))
	hv = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	bt = hu
	cv = hv
	goto ca
cg:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = 0
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	hM = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = bt
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = cv
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 8
	dL = 0
	goto s
cb:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	dI = hD
	goto cc
cd:
	m.StepsLeft = b - 1
	hE = Fn10693(m, bt, cv, 2)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		goto cg
	}
	dJ = hE
	goto ce
cf:
	dL = dJ
	goto s
ap:
	hS = base.B2i32(C == 0)
	if C == 0 {
		bS = d
		bT = ao
		aQ = hS
		aR = e
		aS = z
		P = C
		aT = A
		aU = B
		aV = D
		goto i
	}
	dM = C & 3
	if dM != 0 {
		bS = d
		bT = ao
		aQ = dM
		aR = e
		aS = z
		P = C
		aT = A
		aU = B
		aV = D
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	hT = base.B2i32(az&31 != 7)
	if az&31 != 7 {
		bS = d
		bT = az
		aQ = hT
		aR = e
		aS = z
		P = C
		aT = A
		aU = B
		aV = D
		goto i
	}
	if az&8192 != 0 {
		goto ch
	}
	hU = *(*int32)(unsafe.Add(a, uint32(C+12)))
	cw = hU
ci:
	bu = base.B2i32(cw == 0)
	T = cw
	cx = 0
	goto aq
ch:
	cw = int32(uint32(az)>>15) & 127
	goto ci
ar:
	if bu != 0 {
		d6 = bu
		d7 = z
		d8 = A
		d9 = B
		ea = cx
		goto aA
	}
	dN = 0
	goto as
au:
	m.StepsLeft = b - 1
	V = Fn4041(m, C, U)
	a = m.M
	b = m.StepsLeft
	dQ = base.B2i32(V&255 == 14)
	if dQ == 0 {
		goto cj
	}
	dU = dQ
ck:
	aA = V
	cy = dU
	goto av
cj:
	hX = base.B2i32(V == 0)
	if V == 0 {
		bX = d
		Q = V
		aX = T
		aY = e
		bY = U
		aZ = C
		a0 = hX
		a1 = ap
		a2 = ag
		goto j
	}
	dR = V & 3
	if dR != 0 {
		bX = d
		Q = V
		aX = T
		aY = e
		bY = U
		aZ = C
		a0 = dR
		a1 = ap
		a2 = ag
		goto j
	}
	dS = *(*int32)(unsafe.Add(a, uint32(V)))
	dT = base.B2i32(dS&31 != 20)
	if dS&31 != 20 {
		bX = d
		Q = V
		aX = T
		aY = e
		bY = U
		aZ = C
		a0 = dT
		a1 = ap
		a2 = ag
		goto j
	}
	dU = dT
	goto ck
aw:
	m.StepsLeft = b - 1
	hZ = Fn9987(m, aA)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		k = d
		l = g
		n = aA
		o = T
		p = e
		q = U
		r = C
		s = c
		t = cy
		u = ap
		v = f
		w = i
		x = ag
		y = 6
		goto a
	}
	L = hZ
	goto ax
ay:
	h2 = *(*int32)(unsafe.Add(a, _consts[109]))
	dV = base.B2i32(h2 != L)
	if dV == 0 {
		aB = L
		aC = dV
		bw = 1
		goto l
	}
	h3 = *(*int32)(unsafe.Add(a, _consts[110]))
	dW = base.B2i32(h3 != L)
	if dW == 0 {
		aB = L
		aC = dW
		bw = 2
		goto l
	}
	h4 = *(*int32)(unsafe.Add(a, _consts[111]))
	dX = base.B2i32(h4 != L)
	if dX == 0 {
		aB = L
		aC = dX
		bw = 4
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, _consts[112]))
	dY = base.B2i32(bv != L)
	if bv != L {
		eQ = d
		b2 = aA
		cT = T
		cU = e
		cV = U
		cW = C
		cX = dY
		cY = bv
		cZ = ag
		goto bd
	}
	aB = dY
	aC = bv
	bw = 8
l:
	dZ = bw | ag
	bx = U + 1
	d0 = base.B2i32(bx != T)
	if bx != T {
		dO = d0
		U = bx
		dP = aB
		ap = aC
		ag = dZ
		goto at
	}
	d1 = d0
	d2 = bx
	d3 = aB
	d4 = aC
	d5 = dZ
	goto az
aB:
	eb = T
	goto aC
aE:
	cz = *(*int32)(unsafe.Add(a, uint32(N)))
	if cz&8192 != 0 {
		goto cl
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(N+12)))
	ef = h7
cm:
	h8 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	cA = cz
	K = ef
	W = h8 + f*12
	goto aF
cl:
	ef = int32(uint32(cz)>>15) & 127
	goto cm
aG:
	eg = 0
	ia = m.G1
	if ia == 2 {
		goto cn
	}
	aD = W
	aE = K
	eh = eg
co:
	ij = m.G1
	if ij == 2 {
		goto cp
	}
	cC = eg
cq:
	iq = m.G1
	ir = m.G1
	if ir != 0 {
		goto cr
	}
	bB = base.B2i32(uint32(aE) < 536870912)
cs:
	if bB != 0 {
		goto ct
	}
	ei = 1
cu:
	if ei != 0 {
		goto cv
	}
cw:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(cC == 1) != 0 {
		goto cx
	}
	el = bB
cy:
	iy = m.G1
	if iy == 0 {
		goto cz
	}
t:
	iJ = m.G1
	if iJ == 1 {
		k = d
		l = g
		n = cA
		o = N
		p = K
		q = by
		r = bz
		s = c
		t = bA
		u = W
		v = f
		w = i
		x = aj
		y = 7
		goto a
	}
	goto aH
cn:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 12
	ie = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(cB)))
	ih = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	aD = ig
	aE = ih
	eh = ii
	goto co
u:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = em
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aD
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = bB
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 12
	goto t
cp:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	cC = ip
	goto cq
cr:
	bB = eh
	goto cs
ct:
	ei = iq
	goto cu
cv:
	is = m.G1
	ej = 0
	if base.B2i32(is == ej)|base.B2i32(cC == ej) != 0 {
		goto cA
	}
cB:
	iu = m.G1
	if iu == 0 {
		goto cC
	}
	goto cw
cA:
	m.StepsLeft = b - 1
	Fn11901(m)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		em = 0
		goto u
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	m.StepsLeft = b - 1
	iw = Fn5661(m, aE, 8)
	a = m.M
	b = m.StepsLeft
	ek = 1
	ix = m.G1
	if ix == ek {
		em = ek
		goto u
	}
	el = iw
	goto cy
cz:
	iz = 0
	*(*uint8)(unsafe.Add(a, uint32(aD+8))) = uint8(iz)
	*(*int32)(unsafe.Add(a, uint32(aD+4))) = el
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	goto t
aI:
	iL = base.B2i32(K == 0)
	if K == 0 {
		b8 = d
		b9 = g
		ca = iL
		c8 = N
		cb = K
		cc = by
		cd = bz
		ce = h
		cf = c
		cg = bA
		a5 = W
		as = i
		a6 = aj
		goto n
	}
	en = 0
	goto aJ
aL:
	m.StepsLeft = b - 1
	eq = Fn4041(m, N, aF)
	a = m.M
	b = m.StepsLeft
	E = eq
	bE = base.B2i32(eq&255 == 14)
	goto aM
aN:
	if bE != 0 {
		aq = bC
		ar = aF
		cH = bE
		goto m
	}
	iO = base.B2i32(E == 0)
	if E == 0 {
		cE = iO
		goto v
	}
	er = E & 3
	if er != 0 {
		cE = er
		goto v
	}
	es = *(*int32)(unsafe.Add(a, uint32(E)))
	et = base.B2i32(es&31 == 20)
	if es&31 == 20 {
		aq = bC
		ar = aF
		cH = et
		goto m
	}
	cE = et
v:
	iP = *(*int32)(unsafe.Add(a, _consts[36]))
	if E == 0 {
		goto w
	}
	if E&3 != 0 {
		goto w
	}
	aG = E + 4
b:
	bF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bF == 0 {
		goto cD
	}
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	if iQ&8220 != 0 {
		goto cE
	}
	ew = bF
cF:
	ex = ew
cG:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ex
	bG = c - -64
	bH = iP
	cG = cE
	goto aO
w:
	switch E {
	case 0:
		aG = 28510708
		goto b
	default:
	case 2:
		goto cH
	case 6:
		goto cI
	}
	if E&1 != 0 {
		goto cJ
	}
	eu = 28512220
cK:
	aG = eu
	goto b
cI:
	aG = 28510704
	goto b
cH:
	aG = 28510700
	goto b
cJ:
	eu = 28510636
	goto cK
cD:
	ex = 0
	goto cG
cE:
	ev = bF
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ev+20)))
	iR = int32(*(*uint16)(unsafe.Add(a, uint32(cF))))
	if iR&8220 != 0 {
		ev = cF
		goto cL
	}
	ew = cF
	goto cF
aP:
	m.StepsLeft = b - 1
	Fn5083(m, bH, 25356065, bG)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		k = bG
		l = g
		n = bH
		o = N
		p = K
		q = E
		r = cG
		s = c
		t = bD
		u = W
		v = f
		w = i
		x = aj
		y = 8
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	iW = *(*int32)(unsafe.Add(a, uint32(W+4)))
	ak = iW + ar<<3
	goto aT
aU:
	m.StepsLeft = b - 1
	iY = Fn9987(m, E)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		k = aq
		l = g
		n = ar
		o = N
		p = K
		q = E
		r = ak
		s = c
		t = bD
		u = W
		v = f
		w = i
		x = aj
		y = 9
		goto a
	}
	aH = iY
	goto aV
aW:
	bI = 0
	i1 = m.G0
	cI = i1 - 16
	if 174 < uint32(aH) {
		goto cM
	}
	aI = aH
cN:
	if aI == 0 {
		cM = bI
		goto x
	}
	i2 = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(i2) <= uint32(aI) {
		cM = bI
		goto x
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = cJ
	ey = cJ + 20
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+16))))
	if i3&1 == 0 {
		goto cO
	}
	cK = ey
cP:
	ez = int32(uint32(aI) >> 9)
	i5 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if uint32(i5) <= uint32(ez) {
		bJ = bI
		goto y
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cK+4)))
	cL = *(*int32)(unsafe.Add(a, uint32(i6+ez<<2)))
	if cL == 0 {
		bJ = bI
		goto y
	}
	eA = cL + 20
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(cL+16))))
	if i7&1 == 0 {
		goto cQ
	}
	eB = eA
cR:
	bJ = eB + aI&511<<3 + 8
y:
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = cI + 12
	if bJ == 0 {
		goto cS
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	cM = i9
x:
	bK = cM
cT:
	eC = bK + 16
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+1)))
	if ja&32 != 0 {
		goto cU
	}
	bL = eC
cV:
	jc = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = jc
	*(*int32)(unsafe.Add(a, uint32(ak))) = bL
	bM = ar + 1
	eD = base.B2i32(K != bM)
	if K != bM {
		bC = aq
		aF = bM
		eo = eD
		ep = ak
		bD = bL
		goto aK
	}
	cN = bM
	cO = eD
	cP = bL
	goto aX
cM:
	aI = int32(uint32(aH) >> 4)
	goto cN
cO:
	i4 = *(*int32)(unsafe.Add(a, uint32(ey)))
	cK = i4
	goto cP
cQ:
	i8 = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = i8
	goto cR
cS:
	bK = 0
	goto cT
cU:
	jb = *(*int32)(unsafe.Add(a, uint32(eC)))
	bL = jb
	goto cV
aY:
	jf = *(*int32)(unsafe.Add(a, _consts[36]))
	if O == 0 {
		goto z
	}
	if O&3 != 0 {
		goto z
	}
	aP = O + 4
c:
	bP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if bP == 0 {
		goto cW
	}
	jg = int32(*(*uint16)(unsafe.Add(a, uint32(bP))))
	if jg&8220 != 0 {
		goto cX
	}
	eG = bP
cY:
	eH = eG
cZ:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eH
	bQ = c + 32
	bR = jf
	goto aZ
z:
	switch O {
	case 0:
		aP = 28510708
		goto c
	default:
	case 2:
		goto c0
	case 6:
		goto c1
	}
	if O&1 != 0 {
		goto c2
	}
	eE = 28512220
c3:
	aP = eE
	goto c
c1:
	aP = 28510704
	goto c
c0:
	aP = 28510700
	goto c
c2:
	eE = 28510636
	goto c3
cW:
	eH = 0
	goto cZ
cX:
	eF = bP
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(eF+20)))
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(cQ))))
	if jh&8220 != 0 {
		eF = cQ
		goto c4
	}
	eG = cQ
	goto cY
a0:
	m.StepsLeft = b - 1
	Fn5083(m, bR, 25350074, bQ)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		k = bQ
		l = g
		n = bR
		o = aJ
		p = O
		q = aK
		r = aL
		s = c
		t = aM
		u = aN
		v = f
		w = i
		x = aO
		y = 10
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	jm = *(*int32)(unsafe.Add(a, _consts[36]))
	if P == 0 {
		goto A
	}
	if P&3 != 0 {
		goto A
	}
	aW = P + 4
d:
	bU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if bU == 0 {
		goto c5
	}
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(bU))))
	if jn&8220 != 0 {
		goto c6
	}
	eK = bU
c7:
	eL = eK
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eL
	bV = c + 48
	bW = jm
	goto a4
A:
	switch P {
	case 0:
		aW = 28510708
		goto d
	default:
	case 2:
		goto c9
	case 6:
		goto da
	}
	if P&1 != 0 {
		goto db
	}
	eI = 28512220
dc:
	aW = eI
	goto d
da:
	aW = 28510704
	goto d
c9:
	aW = 28510700
	goto d
db:
	eI = 28510636
	goto dc
c5:
	eL = 0
	goto c8
c6:
	eJ = bU
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int32)(unsafe.Add(a, uint32(eJ+20)))
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(cR))))
	if jo&8220 != 0 {
		eJ = cR
		goto dd
	}
	eK = cR
	goto c7
a5:
	m.StepsLeft = b - 1
	Fn5083(m, bW, 25350074, bV)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		k = bV
		l = g
		n = bW
		o = aQ
		p = aR
		q = aS
		r = P
		s = c
		t = aT
		u = aU
		v = f
		w = i
		x = aV
		y = 11
		goto a
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	jt = *(*int32)(unsafe.Add(a, _consts[36]))
	if Q == 0 {
		goto B
	}
	if Q&3 != 0 {
		goto B
	}
	a3 = Q + 4
e:
	bZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if bZ == 0 {
		goto de
	}
	ju = int32(*(*uint16)(unsafe.Add(a, uint32(bZ))))
	if ju&8220 != 0 {
		goto df
	}
	eO = bZ
dg:
	eP = eO
dh:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = eP
	b0 = c + 96
	b1 = jt
	goto a9
B:
	switch Q {
	case 0:
		a3 = 28510708
		goto e
	default:
	case 2:
		goto di
	case 6:
		goto dj
	}
	if Q&1 != 0 {
		goto dk
	}
	eM = 28512220
dl:
	a3 = eM
	goto e
dj:
	a3 = 28510704
	goto e
di:
	a3 = 28510700
	goto e
dk:
	eM = 28510636
	goto dl
de:
	eP = 0
	goto dh
df:
	eN = bZ
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = *(*int32)(unsafe.Add(a, uint32(eN+20)))
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(cS))))
	if jv&8220 != 0 {
		eN = cS
		goto dm
	}
	eO = cS
	goto dg
ba:
	m.StepsLeft = b - 1
	Fn5083(m, b1, 25356065, b0)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		k = b0
		l = g
		n = Q
		o = aX
		p = aY
		q = b1
		r = aZ
		s = c
		t = a0
		u = a1
		v = f
		w = i
		x = a2
		y = 12
		goto a
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = b2
	jA = *(*int32)(unsafe.Add(a, _consts[46]))
	b3 = jA
	b4 = c + 80
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn5083(m, b3, 25387930, b4)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		k = b3
		l = b4
		n = b2
		o = cT
		p = cU
		q = cV
		r = cW
		s = c
		t = cX
		u = cY
		v = f
		w = i
		x = cZ
		y = 13
		goto a
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	jF = *(*int32)(unsafe.Add(a, _consts[36]))
	if ah == 0 {
		goto C
	}
	if ah&3 != 0 {
		goto C
	}
	a4 = ah + 4
f:
	b5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if b5 == 0 {
		goto dn
	}
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	if jG&8220 != 0 {
		goto do
	}
	eV = b5
dp:
	eW = eV
dq:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eW
	b6 = c + 16
	b7 = jF
	goto bl
C:
	switch ah {
	case 0:
		a4 = 28510708
		goto f
	default:
	case 2:
		goto dr
	case 6:
		goto ds
	}
	if ah&1 != 0 {
		goto dt
	}
	eT = 28512220
du:
	a4 = eT
	goto f
ds:
	a4 = 28510704
	goto f
dr:
	a4 = 28510700
	goto f
dt:
	eT = 28510636
	goto du
dn:
	eW = 0
	goto dq
do:
	eU = b5
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(eU+20)))
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(c7))))
	if jH&8220 != 0 {
		eU = c7
		goto dv
	}
	eV = c7
	goto dp
bm:
	m.StepsLeft = b - 1
	Fn5083(m, b7, 25357939, b6)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		k = b6
		l = c0
		n = b7
		o = ah
		p = c1
		q = c2
		r = c3
		s = c
		t = c4
		u = c5
		v = f
		w = i
		x = c6
		y = 14
		goto a
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	jM = a6 & 255
	*(*uint8)(unsafe.Add(a, uint32(a5+8))) = uint8(jM)
	ch = f + 1
	eX = base.B2i32(as != ch)
	if as != ch {
		d = b8
		g = b9
		aw = ca
		ds = eX
		dt = cb
		z = cc
		J = cd
		h = ce
		c = cf
		A = cg
		B = a5
		f = ch
		i = as
		D = a6
		goto S
	}
	eY = eX
	eZ = ch
	goto bq
bs:
	m.G0 = c9 + 112
	m.StepsLeft = b
	return
bt:
	jP = *(*int32)(unsafe.Add(a, _consts[36]))
	if R == 0 {
		goto D
	}
	if R&3 != 0 {
		goto D
	}
	bh = R + 4
g:
	ck = *(*int32)(unsafe.Add(a, uint32(bh)))
	if ck == 0 {
		goto dw
	}
	jQ = int32(*(*uint16)(unsafe.Add(a, uint32(ck))))
	if jQ&8220 != 0 {
		goto dx
	}
	ff = ck
dy:
	db = ff
dz:
	*(*int32)(unsafe.Add(a, uint32(al))) = db
	dc = db
	cl = jP
	goto bu
D:
	switch R {
	case 0:
		bh = 28510708
		goto g
	default:
	case 2:
		goto dA
	case 6:
		goto dB
	}
	if R&1 != 0 {
		goto dC
	}
	fd = 28512220
dD:
	bh = fd
	goto g
dB:
	bh = 28510704
	goto g
dA:
	bh = 28510700
	goto g
dC:
	fd = 28510636
	goto dD
dw:
	db = 0
	goto dz
dx:
	fe = ck
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = *(*int32)(unsafe.Add(a, uint32(fe+20)))
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	if jR&8220 != 0 {
		fe = da
		goto dE
	}
	ff = da
	goto dy
bv:
	m.StepsLeft = b - 1
	Fn5083(m, cl, 25350074, al)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		k = dc
		l = R
		n = cl
		o = a7
		p = a8
		q = a9
		r = ba
		s = al
		t = bc
		u = bd
		v = be
		w = bf
		x = bg
		y = 15
		goto a
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	jW = *(*int32)(unsafe.Add(a, _consts[113]))
	dd = jW
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn5083(m, dd, 25167778, 0)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		k = dd
		l = fh
		n = fi
		o = fj
		p = fk
		q = fl
		r = fm
		s = fo
		t = fp
		u = fq
		v = fr
		w = fs
		x = ft
		y = 16
		goto a
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
}
